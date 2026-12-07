package engine

import (
	"context"
	"testing"
)

func stringQuantityPtr(value string) *string {
	return &value
}

func TestRequiredRequestsRule(t *testing.T) {
	tests := []struct {
		name string
		cpu  *string
		mem  *string
		want int
	}{
		{
			name: "both configured",
			cpu:  stringQuantityPtr("250m"),
			mem:  stringQuantityPtr("256Mi"),
			want: 0,
		},
		{
			name: "missing CPU",
			mem:  stringQuantityPtr("256Mi"),
			want: 1,
		},
		{
			name: "missing memory",
			cpu:  stringQuantityPtr("250m"),
			want: 1,
		},
		{
			name: "both missing",
			want: 2,
		},
		{
			name: "explicit zero",
			cpu:  stringQuantityPtr("0"),
			mem:  stringQuantityPtr("0"),
			want: 2,
		},
	}

	rule := RequiredRequestsRule{
		Policy: DefaultResourcePolicy(),
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := Resource{
				Name:                  "payments-api",
				NativeManifest:        true,
				ContainerType:         "containers",
				CPURequestQuantity:    tt.cpu,
				MemoryRequestQuantity: tt.mem,
			}

			findings, err := rule.Evaluate(
				context.Background(),
				item,
			)

			if err != nil {
				t.Fatal(err)
			}

			if len(findings) != tt.want {
				t.Fatalf(
					"got %d findings, want %d",
					len(findings),
					tt.want,
				)
			}
		})
	}
}

func TestOptionalCPULimit(t *testing.T) {
	rule := RequiredLimitsRule{
		Policy: DefaultResourcePolicy(),
	}

	findings, err := rule.Evaluate(
		context.Background(),
		Resource{
			Name:                "payments-api",
			NativeManifest:      true,
			ContainerType:       "containers",
			MemoryLimitQuantity: stringQuantityPtr("512Mi"),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(findings) != 0 {
		t.Fatal("CPU limit should be optional")
	}
}

func TestRequiredRuleWarningSeverity(t *testing.T) {
	policy := DefaultResourcePolicy()
	policy.RequestSeverity = SeverityWarning

	rule := RequiredRequestsRule{
		Policy: policy,
	}

	findings, err := rule.Evaluate(
		context.Background(),
		Resource{
			Name:           "payments-api",
			NativeManifest: true,
			ContainerType:  "containers",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(findings) != 2 {
		t.Fatalf("got %d findings", len(findings))
	}

	for _, finding := range findings {
		if finding.Severity != SeverityWarning {
			t.Fatal("expected warning severity")
		}
	}
}

func TestLegacyResourceSkipped(t *testing.T) {
	rule := RequiredRequestsRule{
		Policy: DefaultResourcePolicy(),
	}

	findings, err := rule.Evaluate(
		context.Background(),
		Resource{
			Name: "legacy-resource",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(findings) != 0 {
		t.Fatal("legacy resources must be skipped")
	}
}

func TestInitContainerPolicy(t *testing.T) {
	policy := DefaultResourcePolicy()
	policy.IncludeInitContainers = false

	rule := RequiredRequestsRule{
		Policy: policy,
	}

	findings, err := rule.Evaluate(
		context.Background(),
		Resource{
			Name:           "bootstrap",
			NativeManifest: true,
			ContainerType:  "initContainers",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(findings) != 0 {
		t.Fatal("init container should be skipped")
	}
}
