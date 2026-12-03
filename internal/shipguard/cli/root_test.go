package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := Execute(
		context.Background(),
		[]string{"version"},
		&stdout,
		&stderr,
	)

	if code != 0 {
		t.Fatalf("exit=%d: %s", code, stderr.String())
	}

	if !json.Valid(stdout.Bytes()) {
		t.Fatal("version output is not valid JSON")
	}
}

func TestMissingFileFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := Execute(
		context.Background(),
		[]string{"check"},
		&stdout,
		&stderr,
	)

	if code != 2 {
		t.Fatalf("got %d, want 2", code)
	}
}

func TestCheckExitCodes(t *testing.T) {
	t.Setenv("SHIPGUARD_ENV", "dev")
	t.Setenv("SHIPGUARD_LOG_LEVEL", "debug")

	configPath := filepath.Join(
		"..", "..", "..", "configs", "shipguard.yaml",
	)

	tests := []struct {
		file string
		want int
	}{
		{"pass.json", 0},
		{"fail.json", 1},
		{"missing.json", 2},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			path := filepath.Join(
				"..", "..", "..",
				"examples", "payments-api", tt.file,
			)

			code := Execute(
				context.Background(),
				[]string{
					"check",
					"--config", configPath,
					"--file", path,
				},
				&stdout,
				&stderr,
			)

			if code != tt.want {
				t.Fatalf(
					"got %d, want %d: %s",
					code, tt.want, stderr.String(),
				)
			}

			if code != 2 && !json.Valid(stdout.Bytes()) {
				t.Fatal("stdout contains invalid JSON")
			}
		})
	}
}

func TestUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := Execute(
		context.Background(),
		[]string{"unknown"},
		&stdout,
		&stderr,
	)

	if code != 2 {
		t.Fatalf("got %d, want 2", code)
	}
}
