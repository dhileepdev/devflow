package backend

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"example.com/devflow/internal/devdoctor/protocol"
)

func TestPythonIntegration(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}

	python, err = filepath.Abs(python)
	if err != nil {
		t.Fatal(err)
	}

	adapter, err := filepath.Abs(
		filepath.Join(
			"..", "..", "..",
			"adapters",
			"devdoctor",
			"demo_backend.py",
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	process := Process{
		Executable: python,
		Args: []string{
			"-I",
			adapter,
		},
		Timeout: 5 * time.Second,
	}

	response, err := process.Diagnose(
		context.Background(),
		processRequest(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if response.Status != protocol.StatusInconclusive {
		t.Fatal("unexpected diagnostic status")
	}

	if response.Complete {
		t.Fatal("demo backend claimed completeness")
	}

	if response.ExitCode() != 2 {
		t.Fatal("unexpected diagnostic exit code")
	}
}
