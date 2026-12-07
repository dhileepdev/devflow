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

	"example.com/devflow/internal/platform/executil"
	"example.com/devflow/internal/platform/logging"
	"example.com/devflow/internal/shipguard/engine"
	"example.com/devflow/internal/shipguard/manifest"
	"example.com/devflow/internal/shipguard/schema"
	"github.com/spf13/cobra"
)

func newCheckCommand(opts *Options) *cobra.Command {
	var path string
	var ruleIDs []string
	var policyPath string
	var chartPath string
	var valuesFiles []string
	var namespace string
	var releaseName string
	var kubeVersion string
	var enableSchema bool
	var schemaLocation string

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

			runner := executil.OSRunner{
				MaxOutputBytes: 4 << 20,
			}

			input, err := loadCheckInput(
				cmd.Context(),
				checkInputOptions{
					File:        path,
					Chart:       chartPath,
					Values:      valuesFiles,
					Namespace:   namespace,
					ReleaseName: releaseName,
					KubeVersion: kubeVersion,
				},
				runner,
			)

			if err != nil {
				return fmt.Errorf(
					"load validation input: %w",
					err,
				)
			}

			resources := input.Resources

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

			flagNamespace, err := cmd.Flags().GetString("namespace")

			if err != nil {
				return err
			}

			fmt.Fprintf(
				cmd.ErrOrStderr(),
				"DEBUG: flag=%q variable=%q changed=%t\n",
				flagNamespace,
				namespace,
				cmd.Flags().Changed("namespace"),
			)

			schemaFailed := false

			if enableSchema {
				if len(input.Rendered) == 0 {
					return fmt.Errorf(
						"schema validation requires native Kubernetes manifests",
					)
				}

				validator := schema.Validator{
					Runner: runner,
				}

				schemaReport, err := validator.Validate(
					cmd.Context(),
					input.Rendered,
					schema.Options{
						KubeVersion:    kubeVersion,
						SchemaLocation: schemaLocation,
					},
				)

				if err != nil {
					return err
				}

				schemaFailed = schemaReport.HasViolations()

				fmt.Fprintf(
					cmd.ErrOrStderr(),
					"Schema validation: valid=%d invalid=%d\n",
					schemaReport.Summary.Valid,
					schemaReport.Summary.Invalid,
				)

				for _, item := range schemaReport.Resources {
					if item.Status == "statusInvalid" {
						fmt.Fprintf(
							cmd.ErrOrStderr(),
							"Schema violation: %s/%s\n",
							item.Kind,
							item.Name,
						)
					}
				}
			}

			if report.HasErrors() || schemaFailed {
				return &ExitError{Code: 1}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(
		&path, "file", "",
		"Path to deployment JSON",
	)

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
	cmd.Flags().StringVar(
		&chartPath,
		"chart", "",
		"Path to a local Helm chart",
	)

	cmd.Flags().StringSliceVar(
		&valuesFiles,
		"values", nil,
		"Helm values files in precedence order",
	)

	cmd.Flags().StringVar(
		&namespace,
		"namespace", "default",
		"Target Kubernetes namespace",
	)

	cmd.Flags().StringVar(
		&releaseName,
		"release-name", "shipguard",
		"Helm release name for rendering",
	)

	cmd.Flags().StringVar(
		&kubeVersion,
		"kube-version", "1.31.0",
		"Target Kubernetes version",
	)

	cmd.Flags().BoolVar(
		&enableSchema,
		"schema", false,
		"Enable strict Kubernetes schema validation",
	)

	cmd.Flags().StringVar(
		&schemaLocation,
		"schema-location", "",
		"Trusted Kubernetes schema location",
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
