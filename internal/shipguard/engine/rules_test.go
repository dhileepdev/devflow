package engine

import (
	"context"
	"testing"
)

func quantityPtr(value int64) *int64 {
	return &value
}

func TestCPULimitRule(t *testing.T) {
	tests := []struct {
		name    string
		request *int64
		limit   *int64
		want    int
	}{
		{"below limit", quantityPtr(100), quantityPtr(500), 0},
		{"equal limit", quantityPtr(500), quantityPtr(500), 0},
		{"above limit", quantityPtr(800), quantityPtr(500), 1},
		{"zero request", quantityPtr(0), quantityPtr(500), 0},
		{"missing request", nil, quantityPtr(500), 0},
		{"missing limit", quantityPtr(500), nil, 0},
		{"both missing", nil, nil, 0},
		{"zero limit", quantityPtr(100), quantityPtr(0), 1},
	}

	rule := CPULimitRule{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource := Resource{
				Name:            "payments-api",
				RequestMilliCPU: tt.request,
				LimitMilliCPU:   tt.limit,
			}

			findings, err := rule.Evaluate(
				context.Background(),
				resource,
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

			if tt.want > 0 {
				finding := findings[0]

				if finding.RuleID != "SG001" {
					t.Fatal("unexpected rule ID")
				}

				if finding.Evidence == nil {
					t.Fatal("missing evidence")
				}

				if finding.Evidence.Actual != *tt.request {
					t.Fatal("incorrect actual quantity")
				}

				if finding.Evidence.Expected != *tt.limit {
					t.Fatal("incorrect expected quantity")
				}
			}
		})
	}
}

func TestMemoryLimitRule(t *testing.T) {
	tests := []struct {
		name    string
		request *int64
		limit   *int64
		want    int
	}{
		{"below limit", quantityPtr(128), quantityPtr(256), 0},
		{"equal limit", quantityPtr(256), quantityPtr(256), 0},
		{"above limit", quantityPtr(512), quantityPtr(256), 1},
		{"missing request", nil, quantityPtr(256), 0},
		{"missing limit", quantityPtr(512), nil, 0},
		{"both missing", nil, nil, 0},
		{"zero limit", quantityPtr(128), quantityPtr(0), 1},
	}

	rule := MemoryLimitRule{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource := Resource{
				Name:       "payments-api",
				RequestMiB: tt.request,
				LimitMiB:   tt.limit,
			}

			findings, err := rule.Evaluate(
				context.Background(),
				resource,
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
