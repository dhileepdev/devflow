package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"example.com/devflow/internal/platform/executil"
	"example.com/devflow/internal/shipguard/engine"
	"example.com/devflow/internal/shipguard/helm"
	"example.com/devflow/internal/shipguard/manifest"
)

type checkInputOptions struct {
	File        string
	Chart       string
	Values      []string
	Namespace   string
	ReleaseName string
	KubeVersion string
}

type checkInput struct {
	Resources []engine.Resource
	Rendered  []byte
}

func loadCheckInput(
	ctx context.Context,
	opts checkInputOptions,
	runner executil.Runner,
) (checkInput, error) {
	var result checkInput

	if (opts.File == "") == (opts.Chart == "") {
		return result, fmt.Errorf(
			"specify exactly one of --file or --chart",
		)
	}

	if opts.Chart == "" && len(opts.Values) > 0 {
		return result, fmt.Errorf(
			"--values requires --chart",
		)
	}

	if opts.Chart != "" {
		renderer := helm.Renderer{
			Runner: runner,
		}

		rendered, err := renderer.Render(
			ctx,
			helm.Options{
				ChartPath:   opts.Chart,
				ValuesFiles: opts.Values,
				ReleaseName: opts.ReleaseName,
				Namespace:   opts.Namespace,
				KubeVersion: opts.KubeVersion,
			},
		)

		if err != nil {
			return result, err
		}

		result.Rendered = rendered

	} else {
		extension := strings.ToLower(
			filepath.Ext(opts.File),
		)

		switch extension {
		case ".json":
			resources, err := readResources(
				ctx,
				opts.File,
			)
			result.Resources = resources
			return result, err

		case ".yaml", ".yml":
			file, err := os.Open(opts.File)
			if err != nil {
				return result, err
			}
			defer file.Close()

			info, err := file.Stat()
			if err != nil {
				return result, err
			}

			if !info.Mode().IsRegular() {
				return result, fmt.Errorf(
					"manifest must be a regular file",
				)
			}

			result.Rendered, err = io.ReadAll(
				io.LimitReader(
					file,
					manifest.MaxInputSize+1,
				),
			)
			if err != nil {
				return result, err
			}

			if len(result.Rendered) >
				manifest.MaxInputSize {
				return result, fmt.Errorf(
					"manifest exceeds input limit",
				)
			}

		default:
			return result, fmt.Errorf(
				"unsupported input extension: %s",
				extension,
			)
		}
	}

	resources, err := manifest.Parse(
		ctx,
		bytes.NewReader(result.Rendered),
	)

	if err != nil {
		return result, err
	}

	for i := range resources {
		item := &resources[i]

		if item.Namespace != "<unspecified>" {
			continue
		}

		namespace := opts.Namespace

		if namespace == "" {
			namespace = "default"
		}

		item.Namespace = namespace

		item.Name = fmt.Sprintf(
			"%s/%s/%s/%s/%s",
			namespace,
			item.Kind,
			item.WorkloadName,
			item.ContainerType,
			item.ContainerName,
		)
	}

	result.Resources = resources

	return result, nil
}
