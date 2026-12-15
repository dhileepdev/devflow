package adapters

import (
	"testing"

	"example.com/devflow/internal/shipguard/policy"
	"example.com/devflow/internal/shipguard/reporting"
)

func sampleInput() policy.Input {
	return policy.Input{
		Environment: "production",
		Workload: policy.Workload{
			Kind:      "Deployment",
			Name:      "payments-api",
			Namespace: "payments",
			Containers: []policy.Container{
				{
					Name:  "api",
					Image: "ghcr.io/example/api:v1",
				},
			},
		},
	}
}

func sampleOptions() PolicyOptions {
	return PolicyOptions{
		ToolVersion: "0.1.0",
		SourcePath:  "examples/policy/fail.json",
	}
}

func TestPassingDecision(t *testing.T) {
	report, err := PolicyReport(
		sampleInput(),
		policy.Decision{
			Status: "PASS",
		},
		sampleOptions(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if report.ExitCode() != 0 {
		t.Fatal("passing decision blocked")
	}

	if len(report.Findings) != 0 {
		t.Fatal("unexpected findings")
	}
}

func TestFailedDecision(t *testing.T) {
	report, err := PolicyReport(
		sampleInput(),
		policy.Decision{
			Status: "FAIL",
			Violations: []policy.Violation{
				{
					ID:        "POL002",
					Severity:  "error",
					Message:   "Privileged container",
					Container: "api",
				},
			},
		},
		sampleOptions(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if report.ExitCode() != 1 {
		t.Fatal("policy violation did not block")
	}

	if report.Status != reporting.StatusComplete {
		t.Fatal("completed evaluation marked failed")
	}
}

func TestUnknownDecision(t *testing.T) {
	report, err := PolicyReport(
		sampleInput(),
		policy.Decision{
			Status: "UNKNOWN",
		},
		sampleOptions(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if report.ExitCode() != 2 {
		t.Fatal("unknown decision did not fail closed")
	}
}

func TestDistinctResourceViolations(t *testing.T) {
	report, err := PolicyReport(
		sampleInput(),
		policy.Decision{
			Status: "FAIL",
			Violations: []policy.Violation{
				{
					ID:        "POL005",
					Severity:  "error",
					Message:   "Production requires a cpu limit",
					Container: "api",
				},
				{
					ID:        "POL005",
					Severity:  "error",
					Message:   "Production requires a memory limit",
					Container: "api",
				},
			},
		},
		sampleOptions(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(report.Findings) != 2 {
		t.Fatal("resource violations were collapsed")
	}

	first := report.Findings[0]
	second := report.Findings[1]

	if first.Subject == second.Subject {
		t.Fatal("duplicate semantic identity")
	}

	if first.Fingerprint == second.Fingerprint {
		t.Fatal("duplicate finding fingerprint")
	}
}

func TestInconsistentDecisions(t *testing.T) {
	tests := []struct {
		name     string
		decision policy.Decision
	}{
		{
			name: "pass with violations",
			decision: policy.Decision{
				Status: "PASS",
				Violations: []policy.Violation{
					{
						ID:       "POL002",
						Severity: "error",
						Message:  "Privileged",
					},
				},
			},
		},
		{
			name: "fail without violations",
			decision: policy.Decision{
				Status: "FAIL",
			},
		},
		{
			name: "unsupported status",
			decision: policy.Decision{
				Status: "INVALID",
			},
		},
		{
			name: "unknown rule",
			decision: policy.Decision{
				Status: "FAIL",
				Violations: []policy.Violation{
					{
						ID:       "POL999",
						Severity: "error",
						Message:  "Unknown rule",
					},
				},
			},
		},
		{
			name: "unsupported severity",
			decision: policy.Decision{
				Status: "FAIL",
				Violations: []policy.Violation{
					{
						ID:       "POL002",
						Severity: "critical",
						Message:  "Invalid severity",
					},
				},
			},
		},
		{
			name: "ambiguous resource identity",
			decision: policy.Decision{
				Status: "FAIL",
				Violations: []policy.Violation{
					{
						ID:        "POL005",
						Severity:  "error",
						Message:   "Missing resource limits",
						Container: "api",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := PolicyReport(
				sampleInput(),
				tt.decision,
				sampleOptions(),
			)

			if err == nil {
				t.Fatal("invalid decision accepted")
			}
		})
	}
}

func TestUnknownContainer(t *testing.T) {
	_, err := PolicyReport(
		sampleInput(),
		policy.Decision{
			Status: "FAIL",
			Violations: []policy.Violation{
				{
					ID:        "POL002",
					Severity:  "error",
					Message:   "Privileged container",
					Container: "nonexistent",
				},
			},
		},
		sampleOptions(),
	)

	if err == nil {
		t.Fatal("unknown container accepted")
	}
}

func TestNoFabricatedSourceLine(t *testing.T) {
	report, err := PolicyReport(
		sampleInput(),
		policy.Decision{
			Status: "FAIL",
			Violations: []policy.Violation{
				{
					ID:        "POL002",
					Severity:  "error",
					Message:   "Privileged container",
					Container: "api",
				},
			},
		},
		sampleOptions(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if report.Findings[0].Location.Line != 0 {
		t.Fatal("source line was fabricated")
	}
}
