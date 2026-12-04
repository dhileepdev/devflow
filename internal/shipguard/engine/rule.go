package engine

import "context"

type Metadata struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    Category `json:"category"`
	Severity    Severity `json:"severity"`
}

type Rule interface {
	Metadata() Metadata

	Evaluate(
		ctx context.Context,
		resource Resource,
	) ([]Finding, error)
}
