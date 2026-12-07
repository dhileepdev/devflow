package engine

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/resource"
)

type RequiredRequestsRule struct {
	Policy ResourcePolicy
}

type RequiredLimitsRule struct {
	Policy ResourcePolicy
}

var _ Rule = RequiredRequestsRule{}
var _ Rule = RequiredLimitsRule{}

func (r RequiredRequestsRule) Metadata() Metadata {
	return Metadata{
		ID:          "SG003",
		Name:        "Required resource requests",
		Description: "Required CPU and memory requests must be positive",
		Category:    CategoryResources,
		Severity:    r.Policy.RequestSeverity,
	}
}

func (r RequiredLimitsRule) Metadata() Metadata {
	return Metadata{
		ID:          "SG004",
		Name:        "Required resource limits",
		Description: "Required CPU and memory limits must be positive",
		Category:    CategoryResources,
		Severity:    r.Policy.LimitSeverity,
	}
}

type requiredQuantity struct {
	field    string
	value    *string
	required bool
}

func (r RequiredRequestsRule) Evaluate(
	ctx context.Context,
	item Resource,
) ([]Finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if !r.Policy.AppliesTo(item, "SG003") {
		return nil, nil
	}

	fields := []requiredQuantity{
		{
			field:    "resources.requests.cpu",
			value:    item.CPURequestQuantity,
			required: r.Policy.RequireCPURequest,
		},
		{
			field:    "resources.requests.memory",
			value:    item.MemoryRequestQuantity,
			required: r.Policy.RequireMemoryRequest,
		},
	}

	return evaluateRequiredQuantities(
		ctx,
		r.Metadata(),
		item,
		fields,
	)
}

func (r RequiredLimitsRule) Evaluate(
	ctx context.Context,
	item Resource,
) ([]Finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if !r.Policy.AppliesTo(item, "SG004") {
		return nil, nil
	}

	fields := []requiredQuantity{
		{
			field:    "resources.limits.cpu",
			value:    item.CPULimitQuantity,
			required: r.Policy.RequireCPULimit,
		},
		{
			field:    "resources.limits.memory",
			value:    item.MemoryLimitQuantity,
			required: r.Policy.RequireMemoryLimit,
		},
	}

	return evaluateRequiredQuantities(
		ctx,
		r.Metadata(),
		item,
		fields,
	)
}

func evaluateRequiredQuantities(
	ctx context.Context,
	meta Metadata,
	item Resource,
	fields []requiredQuantity,
) ([]Finding, error) {
	findings := make([]Finding, 0)

	for _, field := range fields {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if !field.required {
			continue
		}

		state := "missing"
		actualQuantity := ""

		if field.value != nil {
			q, err := resource.ParseQuantity(
				*field.value,
			)

			if err != nil {
				return nil, fmt.Errorf(
					"%s: %w",
					field.field,
					err,
				)
			}

			if q.Sign() < 0 {
				return nil, fmt.Errorf(
					"%s contains a negative quantity",
					field.field,
				)
			}

			if q.Sign() > 0 {
				continue
			}

			state = "non-positive"
			actualQuantity = q.String()
		}

		findings = append(findings, Finding{
			RuleID:   meta.ID,
			Resource: item.Name,
			Severity: meta.Severity,
			Message: fmt.Sprintf(
				"%s must contain a positive quantity",
				field.field,
			),
			Evidence: &Evidence{
				Field:          field.field,
				ActualState:    state,
				ActualQuantity: actualQuantity,
				ExpectedState:  "positive-quantity",
				Operator:       "required",
			},
			Remediation: "Configure a positive resource quantity based on workload profiling and platform policy.",
		})
	}

	return findings, nil
}
