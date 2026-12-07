package manifest

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"example.com/devflow/internal/shipguard/engine"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/yaml"
)

const (
	MaxInputSize  = 4 << 20
	MaxDocuments  = 1000
	MaxContainers = 10000
)

func Parse(
	ctx context.Context,
	reader io.Reader,
) ([]engine.Resource, error) {
	data, err := io.ReadAll(
		io.LimitReader(reader, MaxInputSize+1),
	)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}

	if len(data) > MaxInputSize {
		return nil, fmt.Errorf("manifest exceeds 4 MiB")
	}

	decoder := yaml.NewYAMLOrJSONDecoder(
		bytes.NewReader(data),
		4096,
	)

	result := make([]engine.Resource, 0)

	for index := 1; ; index++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var object map[string]interface{}

		err := decoder.Decode(&object)

		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf(
				"document %d: %w", index, err,
			)
		}

		if index > MaxDocuments {
			return nil, fmt.Errorf(
				"document limit exceeded",
			)
		}

		if len(object) == 0 {
			continue
		}

		obj := &unstructured.Unstructured{
			Object: object,
		}

		if obj.GetAPIVersion() == "" ||
			obj.GetKind() == "" {
			return nil, fmt.Errorf(
				"document %d: missing apiVersion or kind",
				index,
			)
		}

		resources, err := extractWorkload(obj)
		if err != nil {
			return nil, fmt.Errorf(
				"document %d: %w", index, err,
			)
		}

		result = append(result, resources...)

		if len(result) > MaxContainers {
			return nil, fmt.Errorf(
				"container limit exceeded",
			)
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf(
			"no supported workload containers found",
		)
	}

	return result, nil
}

func podSpecPath(kind string) []string {
	switch kind {
	case "Pod":
		return []string{"spec"}

	case "Deployment", "StatefulSet",
		"DaemonSet", "Job":
		return []string{
			"spec", "template", "spec",
		}

	case "CronJob":
		return []string{
			"spec", "jobTemplate", "spec",
			"template", "spec",
		}

	default:
		return nil
	}
}

func extractWorkload(
	obj *unstructured.Unstructured,
) ([]engine.Resource, error) {
	path := podSpecPath(obj.GetKind())

	if path == nil {
		if obj.GetKind() == "List" {
			return nil, fmt.Errorf(
				"Kubernetes List objects are not supported",
			)
		}
		return nil, nil
	}

	if obj.GetName() == "" {
		return nil, fmt.Errorf(
			"%s has no metadata.name",
			obj.GetKind(),
		)
	}

	spec, found, err := unstructured.NestedMap(
		obj.Object, path...,
	)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf(
			"missing pod specification",
		)
	}

	result := make([]engine.Resource, 0)

	for _, containerType := range []string{
		"containers",
		"initContainers",
	} {
		containers, found, err :=
			unstructured.NestedSlice(
				spec, containerType,
			)

		if err != nil {
			return nil, err
		}
		if !found {
			if containerType == "containers" {
				return nil, fmt.Errorf(
					"missing containers",
				)
			}
			continue
		}

		if containerType == "containers" &&
			len(containers) == 0 {
			return nil, fmt.Errorf(
				"containers must not be empty",
			)
		}

		for _, raw := range containers {
			container, ok :=
				raw.(map[string]interface{})

			if !ok {
				return nil, fmt.Errorf(
					"invalid container object",
				)
			}

			item, err := extractContainer(
				obj,
				container,
				containerType,
			)
			if err != nil {
				return nil, err
			}

			result = append(result, item)
		}
	}

	return result, nil
}

func extractContainer(
	obj *unstructured.Unstructured,
	container map[string]interface{},
	containerType string,
) (engine.Resource, error) {
	name, found, err :=
		unstructured.NestedString(
			container, "name",
		)

	if err != nil || !found || name == "" {
		return engine.Resource{}, fmt.Errorf(
			"invalid container name",
		)
	}

	namespace := obj.GetNamespace()

	if namespace == "" {
		namespace = "<unspecified>"
	}

	result := engine.Resource{
		Name: fmt.Sprintf(
			"%s/%s/%s/%s/%s",
			namespace,
			obj.GetKind(),
			obj.GetName(),
			containerType,
			name,
		),
		Kind:           obj.GetKind(),
		Namespace:      namespace,
		WorkloadName:   obj.GetName(),
		ContainerName:  name,
		ContainerType:  containerType,
		NativeManifest: true,
	}

	fields := []struct {
		group string
		name  string
		dest  **string
	}{
		{"requests", "cpu", &result.CPURequestQuantity},
		{"limits", "cpu", &result.CPULimitQuantity},
		{"requests", "memory", &result.MemoryRequestQuantity},
		{"limits", "memory", &result.MemoryLimitQuantity},
	}

	for _, field := range fields {
		value, err := readQuantity(
			container,
			field.group,
			field.name,
		)

		if err != nil {
			return engine.Resource{}, fmt.Errorf(
				"container %s: %w", name, err,
			)
		}

		*field.dest = value
	}

	return result, nil
}

func readQuantity(
	container map[string]interface{},
	group string,
	name string,
) (*string, error) {
	value, found, err :=
		unstructured.NestedFieldNoCopy(
			container,
			"resources",
			group,
			name,
		)

	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}

	var raw string

	switch v := value.(type) {
	case string:
		raw = v
	case int64, int, float64:
		raw = fmt.Sprint(v)
	default:
		return nil, fmt.Errorf(
			"invalid quantity type for %s.%s",
			group, name,
		)
	}

	normalized, err := NormalizeQuantity(raw)
	if err != nil {
		return nil, err
	}

	return &normalized, nil
}
