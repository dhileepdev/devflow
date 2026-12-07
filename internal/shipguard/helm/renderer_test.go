package helm

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"example.com/devflow/internal/platform/executil"
)

type fakeRunner struct {
	request executil.Request
	result  executil.Result
	err     error
}

func (f *fakeRunner) Run(
	ctx context.Context,
	req executil.Request,
) (executil.Result, error) {
	f.request = req
	return f.result, f.err
}

func TestRender(t *testing.T) {
	dir := t.TempDir()

	err := os.WriteFile(
		filepath.Join(dir, "Chart.yaml"),
		[]byte("apiVersion: v2\nname: test\nversion: 0.1.0\n"),
		0600,
	)
	if err != nil {
		t.Fatal(err)
	}

	values := filepath.Join(dir, "values.yaml")

	if err := os.WriteFile(
		values,
		[]byte("replicas: 2\n"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	runner := &fakeRunner{
		result: executil.Result{
			ExitCode: 0,
			Stdout: []byte(
				"apiVersion: v1\nkind: Pod\n",
			),
		},
	}

	renderer := Renderer{
		Runner: runner,
	}

	output, err := renderer.Render(
		context.Background(),
		Options{
			ChartPath:   dir,
			ReleaseName: "payments",
			Namespace:   "production",
			ValuesFiles: []string{values},
			KubeVersion: "1.31.0",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(output) == 0 {
		t.Fatal("expected rendered manifests")
	}

	if runner.request.Name != "helm" {
		t.Fatal("incorrect executable")
	}

	want := []string{
		"template",
		"payments",
		dir,
		"--namespace", "production",
		"--include-crds",
		"--kube-version", "1.31.0",
		"--values", values,
	}

	if !slices.Equal(
		runner.request.Args,
		want,
	) {
		t.Fatalf(
			"unexpected args: %v",
			runner.request.Args,
		)
	}
}

func TestRemoteChartRejected(t *testing.T) {
	renderer := Renderer{
		Runner: &fakeRunner{},
	}

	_, err := renderer.Render(
		context.Background(),
		Options{
			ChartPath: "oci://example.com/chart",
		},
	)

	if err == nil {
		t.Fatal("expected local chart error")
	}
}

func TestInvalidReleaseName(t *testing.T) {
	renderer := Renderer{
		Runner: &fakeRunner{},
	}

	_, err := renderer.Render(
		context.Background(),
		Options{
			ChartPath:   t.TempDir(),
			ReleaseName: "--invalid",
		},
	)

	if err == nil {
		t.Fatal("expected invalid release error")
	}
}
