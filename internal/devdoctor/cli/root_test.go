package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"example.com/devflow/internal/devdoctor/protocol"
)

func TestDiagnoseCommand(t *testing.T) {
	tests := []struct {
		fixture string
		status  protocol.Status
		exit    int
	}{
		{
			"oom.json",
			protocol.StatusDiagnosed,
			0,
		},
		{
			"inconclusive.json",
			protocol.StatusInconclusive,
			2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			root := NewRootCommand()

			var output bytes.Buffer

			root.SetOut(&output)
			root.SetErr(&output)

			root.SetArgs([]string{
				"diagnose",
				"--context", "development",
				"--namespace", "payments",
				"--workload", "deployment/payments-api",
				"--fixture", filepath.Join(
					"..", "..", "..",
					"examples", "devdoctor",
					tt.fixture,
				),
			})

			err := root.Execute()

			if tt.exit == 0 && err != nil {
				t.Fatal(err)
			}

			if tt.exit != 0 {
				var exitError *ExitError

				if !errors.As(err, &exitError) ||
					exitError.Code != tt.exit {

					t.Fatalf("unexpected error: %v", err)
				}
			}

			var response protocol.Response

			if err := json.Unmarshal(
				output.Bytes(),
				&response,
			); err != nil {
				t.Fatal(err)
			}

			if response.Status != tt.status {
				t.Fatal("unexpected diagnostic status")
			}
		})
	}
}

func TestMissingRequiredFlags(t *testing.T) {
	root := NewRootCommand()

	root.SetArgs([]string{"diagnose"})

	if err := root.Execute(); err == nil {
		t.Fatal("missing flags accepted")
	}
}
