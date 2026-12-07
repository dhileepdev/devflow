package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/devflow/internal/platform/logging"
	"example.com/devflow/internal/shipguard/engine"
	"example.com/devflow/internal/shipguard/manifest"
	"github.com/spf13/cobra"
)

func newCheckCommand(opts *Options) *cobra.Command {
	var path string
	var ruleIDs []string
	var policyPath string

	cmd := &cobra.Command{
		Use:   "check",
		Short: "Validate deployment configuration",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := opts.Resolve(cmd)
			if err != nil {
				return err
			}

			logger, err := logging.New(
				cmd.ErrOrStderr(),
				cfg.LogLevel,
				cfg.LogFormat,
			)
			if err != nil {
				return err
			}

			timeout, err := time.ParseDuration(cfg.Timeout)
			if err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(
				cmd.Context(), timeout,
			)
			defer cancel()

			logger.Debug(
				"starting validation",
				"environment", cfg.Environment,
				"namespace", cfg.Namespace,
			)

			resources, err := readResources(ctx, path)
			if err != nil {
				return err
			}

			policy, err := loadResourcePolicy(policyPath)
			if err != nil {
				return fmt.Errorf("load resource policy: %w", err)
			}

			registry, err := engine.RegistryWithPolicy(policy)
			if err != nil {
				return err
			}

			registry, err = engine.SelectRegistry(
				registry,
				ruleIDs,
			)
			if err != nil {
				return err
			}

			validator, err := engine.New(registry)
			if err != nil {
				return err
			}

			report, err := validator.Validate(
				cmd.Context(),
				resources,
			)
			if err != nil {
				return err
			}

			if err := ctx.Err(); err != nil {
				return err
			}

			encoder := json.NewEncoder(cmd.OutOrStdout())
			encoder.SetIndent("", "  ")

			if err := encoder.Encode(report); err != nil {
				return fmt.Errorf("write report: %w", err)
			}

			logger.Debug(
				"validation completed",
				"findings", len(report.Findings),
				"errors", report.Count(engine.SeverityError),
				"warnings", report.Count(engine.SeverityWarning),
				"info", report.Count(engine.SeverityInfo),
			)

			if report.HasErrors() {
				return &ExitError{Code: 1}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(
		&path, "file", "",
		"Path to deployment JSON",
	)

	_ = cmd.MarkFlagRequired("file")

	cmd.Flags().StringSliceVar(
		&ruleIDs,
		"rules",
		nil,
		"Comma-separated validation rule IDs",
	)

	cmd.Flags().StringVar(
		&policyPath,
		"policy",
		"",
		"Path to resource policy YAML",
	)

	return cmd
}

func readLegacyResources(
	ctx context.Context,
	path string,
) ([]engine.Resource, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open input: %w", err)
	}
	defer f.Close()

	const maxSize = 1 << 20

	data, err := io.ReadAll(
		io.LimitReader(f, maxSize+1),
	)
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}

	if len(data) > maxSize {
		return nil, fmt.Errorf("input exceeds 1 MiB")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var resources []engine.Resource

	if err := decoder.Decode(&resources); err != nil {
		return nil, fmt.Errorf("decode input: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing input")
	}

	return resources, nil
}

func readResources(
	ctx context.Context,
	path string,
) ([]engine.Resource, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	extension := strings.ToLower(
		filepath.Ext(path),
	)

	switch extension {
	case ".yaml", ".yml":
		file, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf(
				"open Kubernetes manifest: %w",
				err,
			)
		}
		defer file.Close()

		return manifest.Parse(ctx, file)

	case ".json":
		return readLegacyResources(ctx, path)

	default:
		return nil, fmt.Errorf(
			"unsupported input format: %q",
			extension,
		)
	}
}
