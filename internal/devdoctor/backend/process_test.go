package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/devflow/internal/devdoctor/protocol"
)

func processRequest() protocol.Request {
	return protocol.Request{
		Version: protocol.Version,
		Target: protocol.Target{
			Context:   "development",
			Namespace: "payments",
			Kind:      "deployment",
			Name:      "payments-api",
		},
	}
}

func TestProcessHelper(t *testing.T) {
	args := os.Args

	mode := ""

	for i, arg := range args {
		if arg == "--" && i+1 < len(args) {
			mode = args[i+1]
			break
		}
	}

	if mode == "" {
		return
	}

	var request protocol.Request

	if err := json.NewDecoder(
		os.Stdin,
	).Decode(&request); err != nil {
		os.Exit(3)
	}

	switch mode {
	case "timeout":
		time.Sleep(30 * time.Second)

	case "overflow":
		fmt.Print(
			strings.Repeat(
				"x",
				MaxStdoutBytes+1,
			),
		)
		os.Exit(0)

	case "stderr-overflow":
		fmt.Fprint(
			os.Stderr,
			strings.Repeat(
				"x",
				MaxStderrBytes+1,
			),
		)
		os.Exit(0)

	case "invalid":
		fmt.Print("invalid JSON")
		os.Exit(0)

	case "failure":
		fmt.Fprintln(
			os.Stderr,
			"synthetic-sensitive-error",
		)
		os.Exit(1)

	case "environment":
		if os.Getenv(
			"DEVDOCTOR_TEST_SECRET",
		) != "" {
			os.Exit(4)
		}
	}

	response := protocol.Response{
		Version:  protocol.Version,
		Target:   request.Target,
		Status:   protocol.StatusNoFindings,
		Complete: true,
		Evidence: []protocol.Evidence{},
		Findings: []protocol.Finding{},
	}

	if mode == "mismatch" {
		response.Target.Namespace = "production"
	}

	if err := json.NewEncoder(
		os.Stdout,
	).Encode(response); err != nil {
		os.Exit(3)
	}

	if mode == "trailing" {
		fmt.Print("{}")
	}

	os.Exit(0)
}

func helperProcess(
	t *testing.T,
	mode string,
) Process {
	t.Helper()

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	return Process{
		Executable: executable,
		Args: []string{
			"-test.run=^TestProcessHelper$",
			"--",
			mode,
		},
		Timeout: 5 * time.Second,
	}
}

func TestProcessSuccess(t *testing.T) {
	process := helperProcess(t, "success")

	response, err := process.Diagnose(
		context.Background(),
		processRequest(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if response.ExitCode() != 0 {
		t.Fatal("unexpected exit code")
	}
}

func TestProcessFailures(t *testing.T) {
	tests := []struct {
		mode string
		want error
	}{
		{"overflow", ErrBackendOutput},
		{"stderr-overflow", ErrBackendOutput},
		{"invalid", ErrBackendProtocol},
		{"trailing", ErrBackendProtocol},
		{"mismatch", ErrBackendProtocol},
		{"failure", ErrBackendExecution},
	}

	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			process := helperProcess(
				t,
				tt.mode,
			)

			_, err := process.Diagnose(
				context.Background(),
				processRequest(),
			)

			if !errors.Is(err, tt.want) {
				t.Fatalf(
					"got %v; want %v",
					err,
					tt.want,
				)
			}

			if strings.Contains(
				err.Error(),
				"synthetic-sensitive-error",
			) {
				t.Fatal("backend stderr leaked")
			}
		})
	}
}

func TestProcessTimeout(t *testing.T) {
	process := helperProcess(t, "timeout")

	process.Timeout = 200 * time.Millisecond

	_, err := process.Diagnose(
		context.Background(),
		processRequest(),
	)

	if !errors.Is(err, ErrBackendTimeout) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProcessEnvironmentIsolation(t *testing.T) {
	t.Setenv(
		"DEVDOCTOR_TEST_SECRET",
		"synthetic-test-value",
	)

	process := helperProcess(t, "environment")

	_, err := process.Diagnose(
		context.Background(),
		processRequest(),
	)

	if err != nil {
		t.Fatal(err)
	}
}

func TestProcessCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	process := helperProcess(t, "success")

	_, err := process.Diagnose(
		ctx,
		processRequest(),
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRelativeExecutableRejected(t *testing.T) {
	process := Process{
		Executable: "python3",
	}

	_, err := process.Diagnose(
		context.Background(),
		processRequest(),
	)

	if err == nil {
		t.Fatal("relative executable accepted")
	}
}
