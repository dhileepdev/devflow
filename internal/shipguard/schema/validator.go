package schema

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"example.com/devflow/internal/platform/executil"
)

type ResourceResult struct {
	Filename string `json:"filename"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Status   string `json:"status"`
	Msg      string `json:"msg"`
}

type Summary struct {
	Valid   int `json:"valid"`
	Invalid int `json:"invalid"`
	Errors  int `json:"errors"`
	Skipped int `json:"skipped"`
}

type Report struct {
	Resources []ResourceResult `json:"resources"`
	Summary   *Summary         `json:"summary"`
}

type Options struct {
	KubeVersion    string
	SchemaLocation string
}

type Validator struct {
	Runner executil.Runner
}

func (v Validator) Validate(
	ctx context.Context,
	manifest []byte,
	opts Options,
) (Report, error) {
	var report Report

	if v.Runner == nil {
		return report, fmt.Errorf(
			"command runner is required",
		)
	}

	if len(manifest) == 0 {
		return report, fmt.Errorf(
			"manifest is empty",
		)
	}

	if opts.KubeVersion == "" {
		return report, fmt.Errorf(
			"Kubernetes version is required",
		)
	}

	args := []string{
		"-strict",
		"-summary",
		"-output", "json",
		"-kubernetes-version", opts.KubeVersion,
	}

	if opts.SchemaLocation != "" {
		args = append(
			args,
			"-schema-location",
			opts.SchemaLocation,
		)
	}

	args = append(args, "-")

	result, err := v.Runner.Run(
		ctx,
		executil.Request{
			Name:    "kubeconform",
			Args:    args,
			Stdin:   manifest,
			Timeout: 45 * time.Second,
		},
	)

	if err != nil {
		return report, fmt.Errorf(
			"schema validator: %w", err,
		)
	}

	if err := json.Unmarshal(
		result.Stdout,
		&report,
	); err != nil {
		return report, fmt.Errorf(
			"decode schema report: %w", err,
		)
	}

	if report.Summary == nil {
		return report, fmt.Errorf(
			"schema validator returned no summary",
		)
	}

	summary := report.Summary

	if summary.Errors > 0 ||
		summary.Skipped > 0 {
		return report, fmt.Errorf(
			"schema validation incomplete: errors=%d skipped=%d",
			summary.Errors,
			summary.Skipped,
		)
	}

	if summary.Valid+summary.Invalid == 0 {
		return report, fmt.Errorf(
			"schema validator checked no resources",
		)
	}

	if result.ExitCode != 0 &&
		summary.Invalid == 0 {
		return report, fmt.Errorf(
			"unexpected schema validator exit: %d",
			result.ExitCode,
		)
	}

	return report, nil
}

func (r Report) HasViolations() bool {
	return r.Summary != nil &&
		r.Summary.Invalid > 0
}
