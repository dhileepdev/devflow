package manifest

import (
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"
)

func NormalizeQuantity(
	raw string,
) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", fmt.Errorf("quantity must not be empty")
	}

	q, err := resource.ParseQuantity(raw)
	if err != nil {
		return "", fmt.Errorf(
			"invalid quantity %q: %w",
			raw,
			err,
		)
	}

	if q.Sign() < 0 {
		return "", fmt.Errorf(
			"negative quantity: %q",
			raw,
		)
	}

	return q.String(), nil
}
