package engine

import (
	"context"
	"testing"
)

type fakeRule struct {
	meta     Metadata
	findings []Finding
	err      error
}

func (r fakeRule) Metadata() Metadata {
	return r.meta
}

func (r fakeRule) Evaluate(
	ctx context.Context,
	resource Resource,
) ([]Finding, error) {
	return r.findings, r.err
}

func TestRegistryDuplicateRule(t *testing.T) {
	registry := NewRegistry()

	if err := registry.Register(CPULimitRule{}); err != nil {
		t.Fatal(err)
	}

	if err := registry.Register(CPULimitRule{}); err == nil {
		t.Fatal("expected duplicate rule error")
	}
}

func TestRegistryInvalidSeverity(t *testing.T) {
	registry := NewRegistry()

	rule := fakeRule{
		meta: Metadata{
			ID:       "TEST001",
			Name:     "Invalid severity",
			Severity: Severity("critical-invalid"),
		},
	}

	if err := registry.Register(rule); err == nil {
		t.Fatal("expected invalid severity error")
	}
}

func TestRegistryDeterministicOrder(t *testing.T) {
	registry := NewRegistry()

	if err := registry.Register(MemoryLimitRule{}); err != nil {
		t.Fatal(err)
	}

	if err := registry.Register(CPULimitRule{}); err != nil {
		t.Fatal(err)
	}

	rules := registry.List()

	if len(rules) != 2 {
		t.Fatalf("got %d rules, want 2", len(rules))
	}

	if rules[0].Metadata().ID != "SG001" {
		t.Fatal("SG001 should execute first")
	}

	if rules[1].Metadata().ID != "SG002" {
		t.Fatal("SG002 should execute second")
	}
}

func TestRegistryGet(t *testing.T) {
	registry, err := DefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}

	rule, exists := registry.Get("SG001")

	if !exists {
		t.Fatal("SG001 not found")
	}

	if rule.Metadata().ID != "SG001" {
		t.Fatal("unexpected rule")
	}

	if _, exists := registry.Get("UNKNOWN"); exists {
		t.Fatal("unexpected rule found")
	}
}
