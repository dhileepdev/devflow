package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type testStage struct {
	name   string
	result StageResult
	err    error
}

func (s testStage) Name() string {
	return s.name
}

func (s testStage) Run(
	context.Context,
) (StageResult, error) {
	return s.result, s.err
}

func testEvidence() Evidence {
	return Evidence{
		ArtifactSHA256: strings.Repeat("a", 64),
		PolicySHA256:   strings.Repeat("b", 64),
	}
}

func passingStage(name string) Stage {
	return testStage{
		name: name,
		result: StageResult{
			Status: StatusPass,
		},
	}
}

func failingStage(name string) Stage {
	return testStage{
		name: name,
		result: StageResult{
			Status: StatusFail,
			Findings: []Finding{
				{
					RuleID:   "TEST001",
					Severity: "error",
					Message:  "Validation failed",
					Subject:  "Deployment/default/api",
				},
			},
		},
	}
}

func TestRunnerOutcomes(t *testing.T) {
	requirements := []Requirement{
		{Name: "resources", Required: true},
		{Name: "policy", Required: true},
		{Name: "quota", Required: false},
	}

	tests := []struct {
		name     string
		stages   []Stage
		status   Status
		complete bool
		exitCode int
	}{
		{
			name: "all required stages pass",
			stages: []Stage{
				passingStage("resources"),
				passingStage("policy"),
			},
			status:   StatusPass,
			complete: true,
			exitCode: 0,
		},
		{
			name: "required stage missing",
			stages: []Stage{
				passingStage("resources"),
			},
			status:   StatusUnknown,
			complete: false,
			exitCode: 2,
		},
		{
			name: "confirmed violation",
			stages: []Stage{
				passingStage("resources"),
				failingStage("policy"),
			},
			status:   StatusFail,
			complete: true,
			exitCode: 1,
		},
		{
			name: "violation plus missing stage",
			stages: []Stage{
				failingStage("resources"),
			},
			status:   StatusFail,
			complete: false,
			exitCode: 1,
		},
		{
			name: "optional stage violation",
			stages: []Stage{
				passingStage("resources"),
				passingStage("policy"),
				failingStage("quota"),
			},
			status:   StatusFail,
			complete: true,
			exitCode: 1,
		},
		{
			name: "required execution error",
			stages: []Stage{
				passingStage("resources"),
				testStage{
					name: "policy",
					err: errors.New(
						"sensitive internal error",
					),
				},
			},
			status:   StatusUnknown,
			complete: false,
			exitCode: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner, err := NewRunner(
				requirements,
				tt.stages,
			)

			if err != nil {
				t.Fatal(err)
			}

			result, err := runner.Run(
				context.Background(),
				testEvidence(),
			)

			if err != nil {
				t.Fatal(err)
			}

			if result.Status != tt.status ||
				result.Complete != tt.complete ||
				result.ExitCode() != tt.exitCode {

				t.Fatalf(
					"unexpected result: %+v",
					result,
				)
			}

			data, _ := json.Marshal(result)

			if strings.Contains(
				string(data),
				"sensitive internal error",
			) {
				t.Fatal("internal error leaked")
			}
		})
	}
}

func TestDuplicateStageRejected(t *testing.T) {
	_, err := NewRunner(
		[]Requirement{
			{Name: "policy", Required: true},
		},
		[]Stage{
			passingStage("policy"),
			passingStage("policy"),
		},
	)

	if err == nil {
		t.Fatal("duplicate stage accepted")
	}
}

func TestNoRequiredStagesRejected(t *testing.T) {
	_, err := NewRunner(
		[]Requirement{
			{Name: "policy", Required: false},
		},
		nil,
	)

	if err == nil {
		t.Fatal("empty mandatory gate accepted")
	}
}

func TestInconsistentPassRejected(t *testing.T) {
	stage := testStage{
		name: "policy",
		result: StageResult{
			Status: StatusPass,
			Findings: []Finding{
				{
					RuleID:   "POL001",
					Severity: "error",
					Message:  "Invalid registry",
					Subject:  "Deployment/default/api",
				},
			},
		},
	}

	runner, err := NewRunner(
		[]Requirement{
			{Name: "policy", Required: true},
		},
		[]Stage{stage},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := runner.Run(
		context.Background(),
		testEvidence(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.ExitCode() != 2 {
		t.Fatal("inconsistent evidence accepted")
	}
}

func TestCancelledExecution(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	runner, err := NewRunner(
		[]Requirement{
			{Name: "policy", Required: true},
		},
		[]Stage{
			passingStage("policy"),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := runner.Run(
		ctx,
		testEvidence(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Complete ||
		result.ExitCode() != 2 {

		t.Fatal("cancelled execution passed")
	}
}

func TestPlanIsolation(t *testing.T) {
	requirements := []Requirement{
		{Name: "policy", Required: true},
	}

	runner, err := NewRunner(
		requirements,
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	requirements[0].Required = false

	result, err := runner.Run(
		context.Background(),
		testEvidence(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.ExitCode() != 2 {
		t.Fatal("execution plan was mutated")
	}
}

func TestInvalidDigestRejected(t *testing.T) {
	runner, err := NewRunner(
		[]Requirement{
			{Name: "policy", Required: true},
		},
		[]Stage{
			passingStage("policy"),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = runner.Run(
		context.Background(),
		Evidence{
			ArtifactSHA256: "invalid",
		},
	)

	if err == nil {
		t.Fatal("invalid provenance accepted")
	}
}

func TestDeterministicOutput(t *testing.T) {
	runner, err := NewRunner(
		[]Requirement{
			{Name: "resources", Required: true},
			{Name: "policy", Required: true},
		},
		[]Stage{
			failingStage("policy"),
			passingStage("resources"),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	first, err := runner.Run(
		context.Background(),
		testEvidence(),
	)

	if err != nil {
		t.Fatal(err)
	}

	expected, _ := json.Marshal(first)

	for i := 0; i < 100; i++ {
		next, err := runner.Run(
			context.Background(),
			testEvidence(),
		)

		if err != nil {
			t.Fatal(err)
		}

		actual, _ := json.Marshal(next)

		if string(actual) != string(expected) {
			t.Fatal("nondeterministic result")
		}
	}
}
