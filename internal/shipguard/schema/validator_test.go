package schema

import (
	"context"
	"testing"

	"example.com/devflow/internal/platform/executil"
)

type fakeRunner struct {
	result executil.Result
}

func (f fakeRunner) Run(
	ctx context.Context,
	req executil.Request,
) (executil.Result, error) {
	return f.result, nil
}

func TestSchemaValidation(t *testing.T) {
	tests := []struct {
		name          string
		output        string
		exitCode      int
		wantError     bool
		wantViolation bool
	}{
		{
			name: "valid resource",
			output: `{
				"resources": [],
				"summary": {
					"valid": 1,
					"invalid": 0,
					"errors": 0,
					"skipped": 0
				}
			}`,
		},
		{
			name: "invalid resource",
			output: `{
				"resources": [],
				"summary": {
					"valid": 0,
					"invalid": 1,
					"errors": 0,
					"skipped": 0
				}
			}`,
			exitCode:      1,
			wantViolation: true,
		},
		{
			name: "missing schema",
			output: `{
				"resources": [],
				"summary": {
					"valid": 0,
					"invalid": 0,
					"errors": 1,
					"skipped": 0
				}
			}`,
			exitCode:  1,
			wantError: true,
		},
		{
			name:      "missing summary",
			output:    `{}`,
			wantError: true,
		},
		{
			name:      "malformed response",
			output:    `not-json`,
			wantError: true,
		},
		{
			name: "skipped resource",
			output: `{
				"summary": {
					"valid": 1,
					"skipped": 1
				}
			}`,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := Validator{
				Runner: fakeRunner{
					result: executil.Result{
						Stdout:   []byte(tt.output),
						ExitCode: tt.exitCode,
					},
				},
			}

			report, err := validator.Validate(
				context.Background(),
				[]byte("kind: Pod"),
				Options{
					KubeVersion: "1.31.0",
				},
			)

			if (err != nil) != tt.wantError {
				t.Fatalf("unexpected error: %v", err)
			}

			if err == nil &&
				report.HasViolations() != tt.wantViolation {
				t.Fatal("unexpected validation result")
			}
		})
	}
}
