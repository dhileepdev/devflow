package manifest

import (
	"testing"

	"k8s.io/apimachinery/pkg/api/resource"
)

func TestNormalizeQuantity(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"0.5", "500m"},
		{"500m", "500m"},
		{"0.5Gi", "512Mi"},
		{"1024Mi", "1Gi"},
		{"0", "0"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := NormalizeQuantity(tt.input)
			if err != nil {
				t.Fatal(err)
			}

			actual := resource.MustParse(got)
			expected := resource.MustParse(tt.want)

			if actual.Cmp(expected) != 0 {
				t.Fatalf(
					"got %s, want %s",
					got, tt.want,
				)
			}
		})
	}
}

func TestInvalidQuantities(t *testing.T) {
	for _, input := range []string{
		"",
		"invalid",
		"-100m",
		"-512Mi",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := NormalizeQuantity(input); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
