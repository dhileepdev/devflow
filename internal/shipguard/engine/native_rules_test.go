package engine

import (
	"context"
	"testing"
)

func TestNativeQuantityRules(t *testing.T) {
	tests := []struct {
		name    string
		rule    Rule
		request string
		limit   string
		want    int
	}{
		{
			name:    "equivalent CPU quantities",
			rule:    CPULimitRule{},
			request: "0.5",
			limit:   "500m",
			want:    0,
		},
		{
			name:    "CPU request exceeds limit",
			rule:    CPULimitRule{},
			request: "800m",
			limit:   "500m",
			want:    1,
		},
		{
			name:    "equivalent memory quantities",
			rule:    MemoryLimitRule{},
			request: "0.5Gi",
			limit:   "512Mi",
			want:    0,
		},
		{
			name:    "memory request exceeds limit",
			rule:    MemoryLimitRule{},
			request: "768Mi",
			limit:   "512Mi",
			want:    1,
		},
		{
			name:    "sub MiB memory violation",
			rule:    MemoryLimitRule{},
			request: "513Ki",
			limit:   "512Ki",
			want:    1,
		},
		{
			name:    "explicit zero CPU limit",
			rule:    CPULimitRule{},
			request: "100m",
			limit:   "0",
			want:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := Resource{
				Name:           "payments-api",
				NativeManifest: true,
			}

			switch tt.rule.Metadata().ID {
			case "SG001":
				item.CPURequestQuantity = &tt.request
				item.CPULimitQuantity = &tt.limit

			case "SG002":
				item.MemoryRequestQuantity = &tt.request
				item.MemoryLimitQuantity = &tt.limit
			}

			findings, err := tt.rule.Evaluate(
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

func TestNativeMissingLimit(t *testing.T) {
	request := "500m"

	item := Resource{
		Name:               "payments-api",
		NativeManifest:     true,
		CPURequestQuantity: &request,
		CPULimitQuantity:   nil,
	}

	findings, err := CPULimitRule{}.Evaluate(
		context.Background(),
		item,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(findings) != 0 {
		t.Fatal("missing limit must not be treated as zero")
	}
}

func TestNativeInvalidQuantity(t *testing.T) {
	request := "invalid"
	limit := "500m"

	item := Resource{
		Name:               "payments-api",
		NativeManifest:     true,
		CPURequestQuantity: &request,
		CPULimitQuantity:   &limit,
	}

	_, err := CPULimitRule{}.Evaluate(
		context.Background(),
		item,
	)

	if err == nil {
		t.Fatal("expected invalid quantity error")
	}
}
