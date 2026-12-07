package manifest

import (
	"context"
	"strings"
	"testing"

	"example.com/devflow/internal/shipguard/engine"
)

func TestParsePod(t *testing.T) {
	input := `
apiVersion: v1
kind: Pod
metadata:
  name: example
  namespace: staging
spec:
  containers:
    - name: app
      image: nginx
      resources:
        requests:
          cpu: "500m"
          memory: "512Mi"
        limits:
          cpu: "1"
          memory: "1Gi"
`

	items, err := Parse(
		context.Background(),
		strings.NewReader(input),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(items) != 1 {
		t.Fatalf("got %d resources", len(items))
	}

	item := items[0]

	if !item.NativeManifest {
		t.Fatal("expected native manifest")
	}

	if item.ContainerName != "app" {
		t.Fatal("unexpected container")
	}

	if item.CPURequestQuantity == nil {
		t.Fatal("missing CPU request")
	}

	if *item.CPURequestQuantity != "500m" {
		t.Fatal("incorrect CPU quantity")
	}
}

func TestMissingAndZeroQuantity(t *testing.T) {
	input := `
apiVersion: v1
kind: Pod
metadata:
  name: example
spec:
  containers:
    - name: app
      image: nginx
      resources:
        requests:
          cpu: "0"
`

	items, err := Parse(
		context.Background(),
		strings.NewReader(input),
	)
	if err != nil {
		t.Fatal(err)
	}

	item := items[0]

	if item.CPURequestQuantity == nil ||
		*item.CPURequestQuantity != "0" {
		t.Fatal("explicit zero was lost")
	}

	if item.CPULimitQuantity != nil {
		t.Fatal("missing limit must remain nil")
	}
}

func TestExactMemoryComparison(t *testing.T) {
	input := `
apiVersion: v1
kind: Pod
metadata:
  name: example
spec:
  containers:
    - name: app
      image: nginx
      resources:
        requests:
          memory: "513Ki"
        limits:
          memory: "512Ki"
`

	items, err := Parse(
		context.Background(),
		strings.NewReader(input),
	)
	if err != nil {
		t.Fatal(err)
	}

	registry := engine.NewRegistry()

	if err := registry.Register(
		engine.MemoryLimitRule{},
	); err != nil {
		t.Fatal(err)
	}

	validator, err := engine.New(registry)
	if err != nil {
		t.Fatal(err)
	}

	report, err := validator.Validate(
		context.Background(),
		items,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(report.Findings) != 1 {
		t.Fatalf(
			"expected one finding, got %d",
			len(report.Findings),
		)
	}

	if report.Findings[0].RuleID != "SG002" {
		t.Fatal("expected memory violation")
	}
}

func TestInvalidQuantity(t *testing.T) {
	input := `
apiVersion: v1
kind: Pod
metadata:
  name: example
spec:
  containers:
    - name: app
      resources:
        requests:
          cpu: "not-a-quantity"
`

	_, err := Parse(
		context.Background(),
		strings.NewReader(input),
	)

	if err == nil {
		t.Fatal("expected quantity error")
	}
}

func TestUnsupportedOnly(t *testing.T) {
	input := `
apiVersion: v1
kind: ConfigMap
metadata:
  name: example
`

	_, err := Parse(
		context.Background(),
		strings.NewReader(input),
	)

	if err == nil {
		t.Fatal("expected no workloads error")
	}
}

func TestInputSizeLimit(t *testing.T) {
	input := strings.Repeat("x", MaxInputSize+1)

	_, err := Parse(
		context.Background(),
		strings.NewReader(input),
	)

	if err == nil {
		t.Fatal("expected size limit error")
	}
}
