package engine

import (
	"fmt"
	"sort"
	"strings"
)

type Registry struct {
	rules map[string]Rule
}

func NewRegistry() *Registry {
	return &Registry{
		rules: make(map[string]Rule),
	}
}

func (r *Registry) Register(rule Rule) error {
	if rule == nil {
		return fmt.Errorf("rule must not be nil")
	}

	meta := rule.Metadata()

	if strings.TrimSpace(meta.ID) == "" {
		return fmt.Errorf("rule ID must not be empty")
	}

	if strings.TrimSpace(meta.Name) == "" {
		return fmt.Errorf(
			"rule %s has no name", meta.ID,
		)
	}

	if !meta.Severity.Valid() {
		return fmt.Errorf(
			"rule %s has invalid severity: %s",
			meta.ID,
			meta.Severity,
		)
	}

	if _, exists := r.rules[meta.ID]; exists {
		return fmt.Errorf(
			"duplicate rule ID: %s",
			meta.ID,
		)
	}

	r.rules[meta.ID] = rule

	return nil
}

func (r *Registry) Get(id string) (Rule, bool) {
	rule, exists := r.rules[id]
	return rule, exists
}

func (r *Registry) List() []Rule {
	ids := make([]string, 0, len(r.rules))

	for id := range r.rules {
		ids = append(ids, id)
	}

	sort.Strings(ids)

	rules := make([]Rule, 0, len(ids))

	for _, id := range ids {
		rules = append(rules, r.rules[id])
	}

	return rules
}

func (r *Registry) Metadata() []Metadata {
	rules := r.List()

	result := make([]Metadata, 0, len(rules))

	for _, rule := range rules {
		result = append(result, rule.Metadata())
	}

	return result
}
