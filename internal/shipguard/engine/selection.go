package engine

import (
	"fmt"
	"strings"
)

func SelectRegistry(
	source *Registry,
	ids []string,
) (*Registry, error) {
	if source == nil {
		return nil, fmt.Errorf(
			"source registry must not be nil",
		)
	}

	if len(ids) == 0 {
		return source, nil
	}

	selected := NewRegistry()
	seen := make(map[string]struct{})

	for _, raw := range ids {
		id := strings.TrimSpace(raw)

		if id == "" {
			return nil, fmt.Errorf(
				"rule ID must not be empty",
			)
		}

		if _, exists := seen[id]; exists {
			continue
		}

		rule, exists := source.Get(id)
		if !exists {
			return nil, fmt.Errorf(
				"unknown rule: %s",
				id,
			)
		}

		if err := selected.Register(rule); err != nil {
			return nil, err
		}

		seen[id] = struct{}{}
	}

	return selected, nil
}
