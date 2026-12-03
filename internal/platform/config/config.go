package config

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Settings struct {
	LogLevel  string `yaml:"logLevel" json:"logLevel"`
	LogFormat string `yaml:"logFormat" json:"logFormat"`
	Namespace string `yaml:"namespace" json:"namespace"`
	Output    string `yaml:"output" json:"output"`
	Timeout   string `yaml:"timeout" json:"timeout"`
}

type File struct {
	SchemaVersion int                 `yaml:"schemaVersion"`
	Defaults      Settings            `yaml:"defaults"`
	Environments  map[string]Settings `yaml:"environments"`
}

type Resolved struct {
	Environment string `json:"environment"`
	Settings
}

type Options struct {
	Path        string
	Environment string
	Overrides   Settings
	LookupEnv   func(string) (string, bool)
}

func Defaults() Settings {
	return Settings{
		LogLevel:  "info",
		LogFormat: "text",
		Namespace: "default",
		Output:    "json",
		Timeout:   "30s",
	}
}

func merge(base, override Settings) Settings {
	if override.LogLevel != "" {
		base.LogLevel = override.LogLevel
	}
	if override.LogFormat != "" {
		base.LogFormat = override.LogFormat
	}
	if override.Namespace != "" {
		base.Namespace = override.Namespace
	}
	if override.Output != "" {
		base.Output = override.Output
	}
	if override.Timeout != "" {
		base.Timeout = override.Timeout
	}
	return base
}

func readFile(path string) (File, error) {
	var cfg File

	f, err := os.Open(path)
	if err != nil {
		return cfg, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()

	const maxSize = 1 << 20

	data, err := io.ReadAll(
		io.LimitReader(f, maxSize+1),
	)
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if len(data) > maxSize {
		return cfg, fmt.Errorf("config exceeds 1 MiB")
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("decode config: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return cfg, fmt.Errorf("unexpected trailing YAML document")
	}

	if cfg.SchemaVersion != 1 {
		return cfg, fmt.Errorf(
			"unsupported schema version: %d",
			cfg.SchemaVersion,
		)
	}

	return cfg, nil
}

func Resolve(opts Options) (Resolved, error) {
	lookup := opts.LookupEnv
	if lookup == nil {
		lookup = os.LookupEnv
	}

	env := opts.Environment
	if env == "" {
		env, _ = lookup("SHIPGUARD_ENV")
	}
	if env == "" {
		env = "dev"
	}

	settings := Defaults()

	if opts.Path != "" {
		cfg, err := readFile(opts.Path)
		if err != nil {
			return Resolved{}, err
		}

		settings = merge(settings, cfg.Defaults)

		profile, exists := cfg.Environments[env]
		if !exists {
			return Resolved{}, fmt.Errorf(
				"unknown environment: %s", env,
			)
		}

		settings = merge(settings, profile)
	} else if env != "dev" {
		return Resolved{}, fmt.Errorf(
			"environment %q requires a config file", env,
		)
	}

	envSettings := Settings{}

	bindings := map[string]*string{
		"SHIPGUARD_LOG_LEVEL":  &envSettings.LogLevel,
		"SHIPGUARD_LOG_FORMAT": &envSettings.LogFormat,
		"SHIPGUARD_NAMESPACE":  &envSettings.Namespace,
		"SHIPGUARD_OUTPUT":     &envSettings.Output,
		"SHIPGUARD_TIMEOUT":    &envSettings.Timeout,
	}

	for key, target := range bindings {
		if value, exists := lookup(key); exists {
			if strings.TrimSpace(value) == "" {
				return Resolved{}, fmt.Errorf(
					"%s must not be empty", key,
				)
			}
			*target = value
		}
	}

	settings = merge(settings, envSettings)
	settings = merge(settings, opts.Overrides)

	if err := settings.Validate(); err != nil {
		return Resolved{}, err
	}

	return Resolved{
		Environment: env,
		Settings:    settings,
	}, nil
}

func (s Settings) Validate() error {
	switch s.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid log level: %q", s.LogLevel)
	}

	switch s.LogFormat {
	case "text", "json":
	default:
		return fmt.Errorf("invalid log format: %q", s.LogFormat)
	}

	if s.Output != "json" {
		return fmt.Errorf("unsupported output: %q", s.Output)
	}

	if strings.TrimSpace(s.Namespace) == "" {
		return fmt.Errorf("namespace must not be empty")
	}

	duration, err := time.ParseDuration(s.Timeout)
	if err != nil || duration <= 0 {
		return fmt.Errorf("invalid timeout: %q", s.Timeout)
	}

	return nil
}
