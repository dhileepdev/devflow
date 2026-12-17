package remediation

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

type providerFunc func(
	context.Context,
	ProviderRequest,
) (ProviderResponse, error)

func (f providerFunc) Suggest(
	ctx context.Context,
	request ProviderRequest,
) (ProviderResponse, error) {
	return f(ctx, request)
}

func sampleFindings() []Finding {
	return []Finding{
		{
			RuleID:   "POL005",
			Severity: "error",
			Subject:  "private/payments/api",
		},
		{
			RuleID:   "SG001",
			Severity: "error",
			Subject:  "private/payments/api",
		},
		{
			RuleID:   "POL005",
			Severity: "error",
			Subject:  "private/payments/worker",
		},
	}
}

func validResponse(
	request ProviderRequest,
) ProviderResponse {
	response := ProviderResponse{
		SchemaVersion: 1,
		Suggestions:   make([]Guidance, 0),
	}

	for _, ruleID := range request.RuleIDs {
		guidance, _ := Lookup(ruleID)

		response.Suggestions = append(
			response.Suggestions,
			guidance,
		)
	}

	return response
}

func TestDisabledProvider(t *testing.T) {
	called := false

	advisor := Advisor{
		Enabled: false,
		Provider: providerFunc(
			func(
				ctx context.Context,
				request ProviderRequest,
			) (ProviderResponse, error) {
				called = true
				return validResponse(request), nil
			},
		),
	}

	result, err := advisor.Advise(
		context.Background(),
		sampleFindings(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if called {
		t.Fatal("disabled provider was invoked")
	}

	if result.ProviderStatus != "disabled" {
		t.Fatal("unexpected provider status")
	}

	if len(result.Advice) != 2 {
		t.Fatal("findings were not deduplicated")
	}
}

func TestEvidenceMinimization(t *testing.T) {
	advisor := Advisor{
		Enabled: true,
		Provider: providerFunc(
			func(
				ctx context.Context,
				request ProviderRequest,
			) (ProviderResponse, error) {
				expected := []string{
					"POL005",
					"SG001",
				}

				if !reflect.DeepEqual(
					request.RuleIDs,
					expected,
				) {
					t.Fatalf(
						"unexpected request: %+v",
						request,
					)
				}

				data, err := json.Marshal(request)
				if err != nil {
					t.Fatal(err)
				}

				if strings.Contains(
					string(data),
					"private/payments",
				) {
					t.Fatal("workload identity leaked")
				}

				return validResponse(request), nil
			},
		),
	}

	result, err := advisor.Advise(
		context.Background(),
		sampleFindings(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.ProviderStatus != "completed" {
		t.Fatal("provider did not complete")
	}

	if len(result.Advice) != 4 {
		t.Fatal("catalog or AI guidance missing")
	}
}

func TestProviderFailureFallback(t *testing.T) {
	advisor := Advisor{
		Enabled: true,
		Provider: providerFunc(
			func(
				context.Context,
				ProviderRequest,
			) (ProviderResponse, error) {
				return ProviderResponse{},
					errors.New("sensitive provider error")
			},
		),
	}

	result, err := advisor.Advise(
		context.Background(),
		sampleFindings(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.ProviderStatus != "unavailable" {
		t.Fatal("unexpected fallback status")
	}

	if len(result.Advice) != 2 {
		t.Fatal("deterministic guidance was lost")
	}

	data, _ := json.Marshal(result)

	if strings.Contains(
		string(data),
		"sensitive provider error",
	) {
		t.Fatal("raw provider error leaked")
	}
}

func TestProviderTimeout(t *testing.T) {
	advisor := Advisor{
		Enabled: true,
		Timeout: 20 * time.Millisecond,
		Provider: providerFunc(
			func(
				ctx context.Context,
				request ProviderRequest,
			) (ProviderResponse, error) {
				<-ctx.Done()

				return ProviderResponse{},
					ctx.Err()
			},
		),
	}

	result, err := advisor.Advise(
		context.Background(),
		sampleFindings(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.ProviderStatus != "cancelled-or-timeout" {
		t.Fatal("timeout not recognized")
	}

	if len(result.Advice) != 2 {
		t.Fatal("catalog fallback unavailable")
	}
}

func TestHallucinatedRuleRejected(t *testing.T) {
	advisor := Advisor{
		Enabled: true,
		Provider: providerFunc(
			func(
				ctx context.Context,
				request ProviderRequest,
			) (ProviderResponse, error) {
				response := validResponse(request)

				response.Suggestions[0].RuleID =
					"POL999"

				return response, nil
			},
		),
	}

	result, err := advisor.Advise(
		context.Background(),
		sampleFindings(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.ProviderStatus != "invalid-response" {
		t.Fatal("hallucinated rule was accepted")
	}

	for _, advice := range result.Advice {
		if advice.Source == SourceAI {
			t.Fatal("invalid AI advice retained")
		}
	}
}

func TestUnknownRuleNotSentToProvider(t *testing.T) {
	called := false

	advisor := Advisor{
		Enabled: true,
		Provider: providerFunc(
			func(
				context.Context,
				ProviderRequest,
			) (ProviderResponse, error) {
				called = true

				return ProviderResponse{}, nil
			},
		),
	}

	result, err := advisor.Advise(
		context.Background(),
		[]Finding{
			{
				RuleID:   "CUSTOM999",
				Severity: "error",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if called {
		t.Fatal("unknown rule sent externally")
	}

	if len(result.Advice) != 1 {
		t.Fatal("generic fallback missing")
	}
}

func TestCatalogIsolation(t *testing.T) {
	first, _ := Lookup("SG001")
	first.Actions[0] = "modified"

	second, _ := Lookup("SG001")

	if second.Actions[0] == "modified" {
		t.Fatal("catalog mutated through returned slice")
	}
}

func TestInvalidResponse(t *testing.T) {
	request := ProviderRequest{
		SchemaVersion: 1,
		RuleIDs:       []string{"SG001"},
	}

	tests := []struct {
		name   string
		mutate func(*ProviderResponse)
	}{
		{
			name: "wrong schema",
			mutate: func(r *ProviderResponse) {
				r.SchemaVersion = 2
			},
		},
		{
			name: "missing suggestions",
			mutate: func(r *ProviderResponse) {
				r.Suggestions = nil
			},
		},
		{
			name: "oversized explanation",
			mutate: func(r *ProviderResponse) {
				r.Suggestions[0].Explanation =
					strings.Repeat("x", 1501)
			},
		},
		{
			name: "terminal control sequence",
			mutate: func(r *ProviderResponse) {
				r.Suggestions[0].Explanation =
					"\x1b[31munsafe"
			},
		},
		{
			name: "empty actions",
			mutate: func(r *ProviderResponse) {
				r.Suggestions[0].Actions = nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := validResponse(request)

			tt.mutate(&response)

			if err := ValidateResponse(
				request,
				response,
			); err == nil {
				t.Fatal("invalid response accepted")
			}
		})
	}
}

func TestDecodeResponse(t *testing.T) {
	inputs := []string{
		`{"schemaVersion":1,"unexpected":true}`,
		`{"schemaVersion":1} {"schemaVersion":1}`,
		strings.Repeat("x", MaxResponseBytes+1),
	}

	for _, input := range inputs {
		_, err := DecodeResponse(
			strings.NewReader(input),
		)

		if err == nil {
			t.Fatal("invalid response accepted")
		}
	}
}

func TestDeterministicFallback(t *testing.T) {
	advisor := Advisor{}

	first, err := advisor.Advise(
		context.Background(),
		sampleFindings(),
	)

	if err != nil {
		t.Fatal(err)
	}

	expected, _ := json.Marshal(first)

	for i := 0; i < 100; i++ {
		next, err := advisor.Advise(
			context.Background(),
			sampleFindings(),
		)

		if err != nil {
			t.Fatal(err)
		}

		actual, _ := json.Marshal(next)

		if string(actual) != string(expected) {
			t.Fatal("nondeterministic fallback")
		}
	}
}

func BenchmarkCatalogAdvisor(b *testing.B) {
	advisor := Advisor{}
	findings := sampleFindings()

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := advisor.Advise(
			context.Background(),
			findings,
		)

		if err != nil {
			b.Fatal(err)
		}
	}
}
