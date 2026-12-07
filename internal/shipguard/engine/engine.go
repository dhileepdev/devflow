package engine

import (
	"context"
	"fmt"
	"strings"
)

type Resource struct {
	// Legacy JSON resource representation.
	Name            string `json:"name"`
	RequestMilliCPU *int64 `json:"requestMilliCPU"`
	LimitMilliCPU   *int64 `json:"limitMilliCPU"`
	RequestMiB      *int64 `json:"requestMiB"`
	LimitMiB        *int64 `json:"limitMiB"`

	// Native Kubernetes resource quantities.
	CPURequestQuantity    *string `json:"-"`
	CPULimitQuantity      *string `json:"-"`
	MemoryRequestQuantity *string `json:"-"`
	MemoryLimitQuantity   *string `json:"-"`

	// Input source identifier.
	NativeManifest bool `json:"-"`

	// Kubernetes workload metadata.
	Kind          string `json:"-"`
	Namespace     string `json:"-"`
	ContainerName string `json:"-"`
	ContainerType string `json:"-"`
	WorkloadName  string `json:"-"`
}

type Engine struct {
	rules []Rule
}

func New(registry *Registry) (*Engine, error) {
	if registry == nil {
		return nil, fmt.Errorf("registry must not be nil")
	}

	rules := registry.List()

	if len(rules) == 0 {
		return nil, fmt.Errorf("no validation rules registered")
	}

	return &Engine{
		rules: rules,
	}, nil
}

func DefaultRegistry() (*Registry, error) {
	return RegistryWithPolicy(
		DefaultResourcePolicy(),
	)
}

func RegistryWithPolicy(
	policy ResourcePolicy,
) (*Registry, error) {
	if err := policy.Validate(); err != nil {
		return nil, fmt.Errorf(
			"invalid resource policy: %w",
			err,
		)
	}

	registry := NewRegistry()

	rules := []Rule{
		CPULimitRule{},
		MemoryLimitRule{},
		RequiredRequestsRule{
			Policy: policy,
		},
		RequiredLimitsRule{
			Policy: policy,
		},
	}

	for _, rule := range rules {
		if err := registry.Register(rule); err != nil {
			return nil, err
		}
	}

	return registry, nil
}

func (e *Engine) Validate(
	ctx context.Context,
	resources []Resource,
) (Report, error) {
	report := Report{
		SchemaVersion: 1,
		Findings:      make([]Finding, 0),
	}

	if err := ctx.Err(); err != nil {
		return Report{}, err
	}

	if len(resources) == 0 {
		return Report{}, fmt.Errorf(
			"no resources provided",
		)
	}

	// Track resource names across the entire input.
	seen := make(map[string]struct{}, len(resources))

	// Phase 1: Validate all input resources.
	for _, resource := range resources {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}

		if err := validateResource(resource); err != nil {
			return Report{}, err
		}

		if _, exists := seen[resource.Name]; exists {
			return Report{}, fmt.Errorf(
				"duplicate resource name: %s",
				resource.Name,
			)
		}

		seen[resource.Name] = struct{}{}
	}

	// Phase 2: Execute registered validation rules.
	for _, resource := range resources {
		for _, rule := range e.rules {
			if err := ctx.Err(); err != nil {
				return Report{}, err
			}

			findings, err := rule.Evaluate(
				ctx,
				resource,
			)

			if err != nil {
				return Report{}, fmt.Errorf(
					"rule %s failed for resource %s: %w",
					rule.Metadata().ID,
					resource.Name,
					err,
				)
			}

			report.Findings = append(
				report.Findings,
				findings...,
			)
		}
	}

	if err := ctx.Err(); err != nil {
		return Report{}, err
	}

	return report, nil
}

func validateResource(resource Resource) error {
	if strings.TrimSpace(resource.Name) == "" {
		return fmt.Errorf("resource name must not be empty")
	}

	quantities := []struct {
		name  string
		value *int64
	}{
		{"requestMilliCPU", resource.RequestMilliCPU},
		{"limitMilliCPU", resource.LimitMilliCPU},
		{"requestMiB", resource.RequestMiB},
		{"limitMiB", resource.LimitMiB},
	}

	for _, quantity := range quantities {
		if quantity.value != nil && *quantity.value < 0 {
			return fmt.Errorf(
				"resource %s contains negative quantity: %s",
				resource.Name,
				quantity.name,
			)
		}
	}

	return nil
}

// Backward-compatible entry point for Day 1 callers.
func Check(resources []Resource) (Report, error) {
	return CheckContext(
		context.Background(),
		resources,
	)
}

func CheckContext(
	ctx context.Context,
	resources []Resource,
) (Report, error) {
	registry, err := DefaultRegistry()
	if err != nil {
		return Report{}, err
	}

	validator, err := New(registry)
	if err != nil {
		return Report{}, err
	}

	return validator.Validate(ctx, resources)
}
