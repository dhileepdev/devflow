package engine

import (
	"context"
	"errors"
	"testing"
)

func ptr(n int64) *int64 { return &n }
func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input []Resource
		count int
		bad   bool
	}{
		{"pass", []Resource{{Name: "api", RequestMilliCPU: ptr(100), LimitMilliCPU: ptr(200)}}, 0, false},
		{"fail", []Resource{{Name: "api", RequestMilliCPU: ptr(300), LimitMilliCPU: ptr(200), RequestMiB: ptr(300), LimitMiB: ptr(200)}}, 2, false},
		{"negative", []Resource{{Name: "api", RequestMiB: ptr(-1)}}, 0, true},
		{"duplicate", []Resource{{Name: "api"}, {Name: "api"}}, 0, true},
		{"empty", nil, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, e := Check(tc.input)
			if (e != nil) != tc.bad || len(r.Findings) != tc.count {
				t.Fatalf("report=%+v err=%v", r, e)
			}
		})
	}
}

func TestEngineWarningDoesNotBlock(t *testing.T) {
	registry := NewRegistry()

	rule := fakeRule{
		meta: Metadata{
			ID:       "TEST001",
			Name:     "Warning rule",
			Severity: SeverityWarning,
		},
		findings: []Finding{
			{
				RuleID:   "TEST001",
				Resource: "payments-api",
				Severity: SeverityWarning,
				Message:  "Example warning",
			},
		},
	}

	if err := registry.Register(rule); err != nil {
		t.Fatal(err)
	}

	validator, err := New(registry)
	if err != nil {
		t.Fatal(err)
	}

	report, err := validator.Validate(
		context.Background(),
		[]Resource{{Name: "payments-api"}},
	)

	if err != nil {
		t.Fatal(err)
	}

	if report.HasErrors() {
		t.Fatal("warning must not block deployment")
	}

	if report.Count(SeverityWarning) != 1 {
		t.Fatal("expected one warning")
	}
}

func TestEngineRuleExecutionFailure(t *testing.T) {
	registry := NewRegistry()

	expected := errors.New("evidence unavailable")

	rule := fakeRule{
		meta: Metadata{
			ID:       "TEST002",
			Name:     "Failing rule",
			Severity: SeverityError,
		},
		err: expected,
	}

	if err := registry.Register(rule); err != nil {
		t.Fatal(err)
	}

	validator, err := New(registry)
	if err != nil {
		t.Fatal(err)
	}

	_, err = validator.Validate(
		context.Background(),
		[]Resource{{Name: "payments-api"}},
	)

	if !errors.Is(err, expected) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEngineCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	_, err := CheckContext(
		ctx,
		[]Resource{{Name: "payments-api"}},
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestEngineEmptyRegistry(t *testing.T) {
	_, err := New(NewRegistry())

	if err == nil {
		t.Fatal("expected empty registry error")
	}
}
