package helm

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"example.com/devflow/internal/platform/executil"
)

var dnsLabel = regexp.MustCompile(
	`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`,
)

type Options struct {
	ChartPath   string
	ValuesFiles []string
	ReleaseName string
	Namespace   string
	KubeVersion string
}

type Renderer struct {
	Runner executil.Runner
}

func (r Renderer) Render(
	ctx context.Context,
	opts Options,
) ([]byte, error) {
	if r.Runner == nil {
		return nil, fmt.Errorf(
			"command runner is required",
		)
	}

	if opts.ChartPath == "" {
		return nil, fmt.Errorf(
			"chart path is required",
		)
	}

	if opts.ReleaseName == "" {
		opts.ReleaseName = "shipguard"
	}

	if opts.Namespace == "" {
		opts.Namespace = "default"
	}

	if len(opts.ReleaseName) > 53 ||
		!dnsLabel.MatchString(opts.ReleaseName) {
		return nil, fmt.Errorf(
			"invalid release name",
		)
	}

	if len(opts.Namespace) > 63 ||
		!dnsLabel.MatchString(opts.Namespace) {
		return nil, fmt.Errorf(
			"invalid namespace",
		)
	}

	chart, err := filepath.Abs(opts.ChartPath)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(chart)
	if err != nil {
		return nil, fmt.Errorf(
			"chart path: %w", err,
		)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf(
			"chart must be a local directory",
		)
	}

	chartInfo, err := os.Stat(
		filepath.Join(chart, "Chart.yaml"),
	)
	if err != nil || !chartInfo.Mode().IsRegular() {
		return nil, fmt.Errorf(
			"chart directory requires Chart.yaml",
		)
	}

	args := []string{
		"template",
		opts.ReleaseName,
		chart,
		"--namespace", opts.Namespace,
		"--include-crds",
	}

	if opts.KubeVersion != "" {
		args = append(
			args,
			"--kube-version",
			opts.KubeVersion,
		)
	}

	for _, path := range opts.ValuesFiles {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}

		info, err := os.Stat(absolute)
		if err != nil {
			return nil, fmt.Errorf(
				"values file: %w", err,
			)
		}

		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf(
				"values must be a regular file",
			)
		}

		args = append(
			args,
			"--values",
			absolute,
		)
	}

	result, err := r.Runner.Run(
		ctx,
		executil.Request{
			Name:    "helm",
			Args:    args,
			Timeout: 30 * time.Second,
		},
	)

	if err != nil {
		return nil, fmt.Errorf(
			"render Helm chart: %w", err,
		)
	}

	if result.ExitCode != 0 {
		return nil, fmt.Errorf(
			"Helm rendering failed (exit %d)",
			result.ExitCode,
		)
	}

	if len(result.Stdout) == 0 {
		return nil, fmt.Errorf(
			"Helm rendered no manifests",
		)
	}

	return result.Stdout, nil
}
