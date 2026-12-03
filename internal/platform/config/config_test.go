package config

import (
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")

	data := `
schemaVersion: 1
defaults:
  logLevel: info
  timeout: 30s
environments:
  dev:
    namespace: development
  staging:
    logLevel: warn
    namespace: staging
`

	if err := os.WriteFile(
		path, []byte(data), 0600,
	); err != nil {
		t.Fatal(err)
	}

	return path
}

func lookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, exists := values[key]
		return value, exists
	}
}

func TestResolvePrecedence(t *testing.T) {
	path := fixture(t)

	tests := []struct {
		name      string
		env       map[string]string
		overrides Settings
		want      string
	}{
		{
			name: "profile overrides defaults",
			want: "warn",
		},
		{
			name: "environment overrides profile",
			env: map[string]string{
				"SHIPGUARD_LOG_LEVEL": "error",
			},
			want: "error",
		},
		{
			name: "flags override environment",
			env: map[string]string{
				"SHIPGUARD_LOG_LEVEL": "error",
			},
			overrides: Settings{
				LogLevel: "debug",
			},
			want: "debug",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Resolve(Options{
				Path:        path,
				Environment: "staging",
				Overrides:   tt.overrides,
				LookupEnv:   lookup(tt.env),
			})

			if err != nil {
				t.Fatal(err)
			}

			if cfg.LogLevel != tt.want {
				t.Fatalf(
					"got %q, want %q",
					cfg.LogLevel, tt.want,
				)
			}

			if cfg.Namespace != "staging" {
				t.Fatalf("unexpected namespace")
			}
		})
	}
}

func TestUnknownEnvironment(t *testing.T) {
	_, err := Resolve(Options{
		Path:        fixture(t),
		Environment: "unknown",
		LookupEnv:   lookup(nil),
	})

	if err == nil {
		t.Fatal("expected unknown environment error")
	}
}

func TestInvalidTimeout(t *testing.T) {
	settings := Defaults()
	settings.Timeout = "-5s"

	if err := settings.Validate(); err == nil {
		t.Fatal("expected timeout validation error")
	}
}

func TestUnknownYAMLField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.yaml")

	data := `
schemaVersion: 1
defaults:
  logLevl: debug
`

	if err := os.WriteFile(
		path, []byte(data), 0600,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := readFile(path); err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestDefaultsWithoutConfig(t *testing.T) {
	cfg, err := Resolve(Options{
		LookupEnv: lookup(nil),
	})

	if err != nil {
		t.Fatal(err)
	}

	if cfg.LogLevel != "info" ||
		cfg.Namespace != "default" ||
		cfg.Environment != "dev" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}
