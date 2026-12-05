package engine

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/resource"
)

// --------------------------------------------------
// SG001: CPU request must not exceed CPU limit.
// --------------------------------------------------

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
	item Resource,
) ([]Finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Native Kubernetes YAML validation.
	if item.NativeManifest {
		return evaluateNativeQuantity(
			ctx,
			r.Metadata(),
			item,
			item.CPURequestQuantity,
			item.CPULimitQuantity,
			"resources.requests.cpu",
		)
	}

	if item.RequestMilliCPU == nil ||
		item.LimitMilliCPU == nil {
		return nil, nil
	}

	request := *item.RequestMilliCPU
	limit := *item.LimitMilliCPU

	if request <= limit {
		return nil, nil
	}

	return []Finding{
		{
			RuleID:   r.Metadata().ID,
			Resource: item.Name,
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

			Remediation: "Review CPU requirements and correct the request or limit.",
		},
	}, nil
}

// --------------------------------------------------
// SG002: Memory request must not exceed memory limit.
// --------------------------------------------------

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
	item Resource,
) ([]Finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Native Kubernetes YAML validation.
	if item.NativeManifest {
		return evaluateNativeQuantity(
			ctx,
			r.Metadata(),
			item,
			item.MemoryRequestQuantity,
			item.MemoryLimitQuantity,
			"resources.requests.memory",
		)
	}

	if item.RequestMiB == nil ||
		item.LimitMiB == nil {
		return nil, nil
	}

	request := *item.RequestMiB
	limit := *item.LimitMiB

	if request <= limit {
		return nil, nil
	}

	return []Finding{
		{
			RuleID:   r.Metadata().ID,
			Resource: item.Name,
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

			Remediation: "Review memory requirements and correct the request or limit.",
		},
	}, nil
}

// --------------------------------------------------
// Shared Kubernetes quantity comparison.
// --------------------------------------------------

func evaluateNativeQuantity(
	ctx context.Context,
	meta Metadata,
	item Resource,
	request *string,
	limit *string,
	field string,
) ([]Finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Missing requests and limits will be handled
	// by independent policy rules in Day 5.
	if request == nil || limit == nil {
		return nil, nil
	}

	req, err := resource.ParseQuantity(*request)
	if err != nil {
		return nil, fmt.Errorf(
			"invalid request: %w",
			err,
		)
	}

	lim, err := resource.ParseQuantity(*limit)
	if err != nil {
		return nil, fmt.Errorf(
			"invalid limit: %w",
			err,
		)
	}

	if req.Sign() < 0 || lim.Sign() < 0 {
		return nil, fmt.Errorf(
			"negative resource quantity",
		)
	}

	// Cmp returns:
	// -1: request < limit
	//  0: request == limit
	//  1: request > limit
	if req.Cmp(lim) <= 0 {
		return nil, nil
	}

	return []Finding{
		{
			RuleID:   meta.ID,
			Resource: item.Name,
			Severity: meta.Severity,

			Message: fmt.Sprintf(
				"request %s exceeds limit %s",
				req.String(),
				lim.String(),
			),

			Evidence: &Evidence{
				Field:            field,
				ActualQuantity:   req.String(),
				ExpectedQuantity: lim.String(),
				Operator:         "<=",
			},

			Remediation: "Review workload resource requirements and correct the request or limit.",
		},
	}, nil
}
