package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"example.com/devflow/internal/shipguard/engine"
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

func TestRulesCommandRegistered(t *testing.T) {
	var stdout, stderr bytes.Buffer

	root := NewRoot(&stdout, &stderr)

	cmd, _, err := root.Find([]string{"rules"})

	if err != nil {
		t.Fatalf("rules command not registered: %v", err)
	}

	if cmd.Name() != "rules" {
		t.Fatalf(
			"expected rules command, got %s",
			cmd.Name(),
		)
	}
}

func TestRulesList(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := Execute(
		context.Background(),
		[]string{"rules", "list"},
		&stdout,
		&stderr,
	)

	if code != 0 {
		t.Fatalf(
			"expected exit 0, got %d: %s",
			code, stderr.String(),
		)
	}

	var rules []engine.Metadata

	if err := json.Unmarshal(stdout.Bytes(), &rules); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	if len(rules) < 2 {
		t.Fatalf("expected at least 2 rules, got %d", len(rules))
	}

	if rules[0].ID != "SG001" {
		t.Fatalf("expected SG001, got %s", rules[0].ID)
	}
}

func TestRulesDescribe(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := Execute(
		context.Background(),
		[]string{"rules", "describe", "SG001"},
		&stdout,
		&stderr,
	)

	if code != 0 {
		t.Fatalf(
			"expected exit 0, got %d: %s",
			code, stderr.String(),
		)
	}

	var metadata engine.Metadata

	if err := json.Unmarshal(stdout.Bytes(), &metadata); err != nil {
		t.Fatal(err)
	}

	if metadata.ID != "SG001" {
		t.Fatalf("unexpected rule ID: %s", metadata.ID)
	}

	if metadata.Severity != engine.SeverityError {
		t.Fatalf("unexpected severity: %s", metadata.Severity)
	}
}

func TestRulesDescribeUnknown(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := Execute(
		context.Background(),
		[]string{"rules", "describe", "SG999"},
		&stdout,
		&stderr,
	)

	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}
