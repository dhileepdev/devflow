package engine

import "testing"

func TestExactResourceExemption(t *testing.T) {
	policy := DefaultResourcePolicy()

	policy.Exemptions = []ResourceExemption{
		{
			Namespace:     "production",
			Kind:          "Deployment",
			Workload:      "payments-api",
			ContainerName: "telemetry-sidecar",
			RuleIDs:       []string{"SG004"},
			Reason:        "PLATFORM-142",
		},
	}

	if err := policy.Validate(); err != nil {
		t.Fatal(err)
	}

	item := Resource{
		Name:           "payments-api",
		NativeManifest: true,
		Namespace:      "production",
		Kind:           "Deployment",
		WorkloadName:   "payments-api",
		ContainerName:  "telemetry-sidecar",
		ContainerType:  "containers",
	}

	if policy.AppliesTo(item, "SG004") {
		t.Fatal("SG004 should be exempt")
	}

	if !policy.AppliesTo(item, "SG003") {
		t.Fatal("SG003 must remain enforced")
	}

	item.WorkloadName = "another-service"

	if !policy.AppliesTo(item, "SG004") {
		t.Fatal("exemption leaked to another workload")
	}
}

func TestInvalidExemption(t *testing.T) {
	policy := DefaultResourcePolicy()

	policy.Exemptions = []ResourceExemption{
		{
			ContainerName: "sidecar",
			RuleIDs:       []string{"SG004"},
		},
	}

	if err := policy.Validate(); err == nil {
		t.Fatal("expected invalid exemption error")
	}
}

func TestComparisonRuleCannotBeExempted(t *testing.T) {
	policy := DefaultResourcePolicy()

	policy.Exemptions = []ResourceExemption{
		{
			Namespace:     "production",
			Kind:          "Deployment",
			Workload:      "payments-api",
			ContainerName: "api",
			RuleIDs:       []string{"SG001"},
			Reason:        "invalid exemption",
		},
	}

	if err := policy.Validate(); err == nil {
		t.Fatal("SG001 exemption must be rejected")
	}
}
