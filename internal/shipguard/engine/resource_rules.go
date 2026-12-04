package engine

import (
	"context"
	"fmt"
)

type CPULimitRule struct{}

var _ Rule = CPULimitRule{}

func (CPULimitRule) Metadata() Metadata {
	return Metadata{
		ID:          "SG001",
		Name:        "CPU request exceeds limit",
		Description: "CPU request must not exceed CPU limit",
		Category:    CategoryResources,
		Severity:    SeverityError,
	}
}

func (r CPULimitRule) Evaluate(
	ctx context.Context,
	resource Resource,
) ([]Finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if resource.RequestMilliCPU == nil ||
		resource.LimitMilliCPU == nil {
		return nil, nil
	}

	request := *resource.RequestMilliCPU
	limit := *resource.LimitMilliCPU

	if request <= limit {
		return nil, nil
	}

	return []Finding{
		{
			RuleID:   r.Metadata().ID,
			Resource: resource.Name,
			Severity: r.Metadata().Severity,
			Message: fmt.Sprintf(
				"request %d mCPU exceeds limit %d mCPU",
				request,
				limit,
			),
			Evidence: &Evidence{
				Field:    "resources.requests.cpu",
				Actual:   request,
				Expected: limit,
				Unit:     "mCPU",
				Operator: "<=",
			},
			Remediation: "Review CPU requests and limits.",
		},
	}, nil
}

type MemoryLimitRule struct{}

var _ Rule = MemoryLimitRule{}

func (MemoryLimitRule) Metadata() Metadata {
	return Metadata{
		ID:          "SG002",
		Name:        "Memory request exceeds limit",
		Description: "Memory request must not exceed memory limit",
		Category:    CategoryResources,
		Severity:    SeverityError,
	}
}

func (r MemoryLimitRule) Evaluate(
	ctx context.Context,
	resource Resource,
) ([]Finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if resource.RequestMiB == nil ||
		resource.LimitMiB == nil {
		return nil, nil
	}

	request := *resource.RequestMiB
	limit := *resource.LimitMiB

	if request <= limit {
		return nil, nil
	}

	return []Finding{
		{
			RuleID:   r.Metadata().ID,
			Resource: resource.Name,
			Severity: r.Metadata().Severity,
			Message: fmt.Sprintf(
				"request %d MiB exceeds limit %d MiB",
				request,
				limit,
			),
			Evidence: &Evidence{
				Field:    "resources.requests.memory",
				Actual:   request,
				Expected: limit,
				Unit:     "MiB",
				Operator: "<=",
			},
			Remediation: "Review memory requests and limits.",
		},
	}, nil
}
