package remediation

var catalog = map[string]Guidance{
	"SG001": {
		RuleID:      "SG001",
		Explanation: "The CPU request exceeds the CPU limit.",
		Actions: []string{
			"Review observed CPU consumption.",
			"Choose a request and limit consistent with workload requirements.",
			"Ensure the CPU request does not exceed the CPU limit.",
		},
		Verification: "Run ShipGuard validation again.",
	},

	"SG002": {
		RuleID:      "SG002",
		Explanation: "The memory request exceeds the memory limit.",
		Actions: []string{
			"Review observed memory consumption.",
			"Account for memory spikes and application overhead.",
			"Ensure the memory request does not exceed the memory limit.",
		},
		Verification: "Run ShipGuard validation again.",
	},

	"SG003": {
		RuleID:      "SG003",
		Explanation: "A required resource request is missing.",
		Actions: []string{
			"Inspect resources.requests for the affected container.",
			"Use measured workload consumption to establish requests.",
			"Check namespace quota and LimitRange constraints.",
		},
		Verification: "Repeat resource and namespace validation.",
	},

	"SG004": {
		RuleID:      "SG004",
		Explanation: "A resource limit required by policy is missing.",
		Actions: []string{
			"Identify the missing limit.",
			"Review workload behavior and applicable policy.",
			"Set an appropriate limit without introducing resource starvation.",
		},
		Verification: "Repeat resource and policy validation.",
	},

	"POL001": {
		RuleID:      "POL001",
		Explanation: "The image registry is not approved.",
		Actions: []string{
			"Review the approved registry policy.",
			"Publish or mirror the image through an approved process.",
			"Update the workload image reference.",
		},
		Verification: "Repeat registry policy validation.",
	},

	"POL002": {
		RuleID:      "POL002",
		Explanation: "Privileged container execution is prohibited.",
		Actions: []string{
			"Identify why privileged execution was requested.",
			"Remove privileged execution where possible.",
			"Review narrowly scoped alternatives with the security team.",
		},
		Verification: "Repeat container security policy validation.",
	},

	"POL003": {
		RuleID:      "POL003",
		Explanation: "Required workload ownership metadata is missing.",
		Actions: []string{
			"Identify the responsible service owner.",
			"Add the required ownership label.",
			"Verify the owner against the approved service inventory.",
		},
		Verification: "Repeat workload metadata validation.",
	},

	"POL004": {
		RuleID:      "POL004",
		Explanation: "A required CPU or memory request is missing.",
		Actions: []string{
			"Identify the missing resource property.",
			"Determine an appropriate request from workload measurements.",
			"Check namespace capacity before deploying.",
		},
		Verification: "Repeat resource request policy validation.",
	},

	"POL005": {
		RuleID:      "POL005",
		Explanation: "A production resource limit required by policy is missing.",
		Actions: []string{
			"Identify the missing CPU or memory limit.",
			"Review workload behavior and production policy.",
			"Configure a suitable limit and evaluate its runtime impact.",
		},
		Verification: "Repeat production resource policy validation.",
	},

	"POL006": {
		RuleID:      "POL006",
		Explanation: "The workload does not satisfy the non-root policy.",
		Actions: []string{
			"Review the image user and effective security context.",
			"Ensure application files are accessible to a non-root user.",
			"Configure non-root execution and test application startup.",
		},
		Verification: "Repeat security policy and application startup tests.",
	},

	"POL007": {
		RuleID:      "POL007",
		Explanation: "The container image is not pinned to an immutable digest.",
		Actions: []string{
			"Identify the approved image artifact.",
			"Obtain its digest from the trusted registry.",
			"Replace the mutable tag-only reference with a digest reference.",
		},
		Verification: "Repeat image provenance and policy validation.",
	},
}

func Lookup(ruleID string) (Guidance, bool) {
	guidance, exists := catalog[ruleID]

	if !exists {
		return Guidance{}, false
	}

	// Avoid exposing mutable catalog slice storage.
	guidance.Actions = append(
		[]string(nil),
		guidance.Actions...,
	)

	return guidance, true
}
