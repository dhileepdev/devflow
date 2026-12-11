package policy

import (
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

func registryOf(image string) string {
	parts := strings.SplitN(image, "/", 2)

	if len(parts) == 1 {
		return "docker.io"
	}

	first := strings.ToLower(parts[0])

	if strings.Contains(first, ".") ||
		strings.Contains(first, ":") ||
		first == "localhost" {

		return first
	}

	return "docker.io"
}

func digestPinned(image string) bool {
	parts := strings.Split(image, "@sha256:")

	if len(parts) != 2 || len(parts[1]) != 64 {
		return false
	}

	if parts[0] == "" {
		return false
	}

	for _, ch := range parts[1] {
		if !strings.ContainsRune(
			"0123456789abcdef",
			ch,
		) {
			return false
		}
	}

	return true
}

func resourceStrings(
	resources corev1.ResourceList,
) map[string]string {
	result := make(map[string]string)

	for name, quantity := range resources {
		result[string(name)] = quantity.String()
	}

	return result
}

func effectiveNonRoot(
	pod *corev1.PodSecurityContext,
	container *corev1.SecurityContext,
) bool {
	var nonRoot *bool
	var uid *int64

	if pod != nil {
		nonRoot = pod.RunAsNonRoot
		uid = pod.RunAsUser
	}

	if container != nil {
		if container.RunAsNonRoot != nil {
			nonRoot = container.RunAsNonRoot
		}

		if container.RunAsUser != nil {
			uid = container.RunAsUser
		}
	}

	if uid != nil && *uid == 0 {
		return false
	}

	return nonRoot != nil && *nonRoot
}

func normalizeContainer(
	pod corev1.PodSpec,
	container corev1.Container,
) Container {
	privileged := false

	if container.SecurityContext != nil &&
		container.SecurityContext.Privileged != nil {

		privileged = *container.SecurityContext.Privileged
	}

	return Container{
		Name:         container.Name,
		Image:        container.Image,
		Registry:     registryOf(container.Image),
		DigestPinned: digestPinned(container.Image),
		Privileged:   privileged,

		RunAsNonRoot: effectiveNonRoot(
			pod.SecurityContext,
			container.SecurityContext,
		),

		Requests: resourceStrings(
			container.Resources.Requests,
		),

		Limits: resourceStrings(
			container.Resources.Limits,
		),
	}
}

func Normalize(
	environment Environment,
	kind string,
	name string,
	namespace string,
	labels map[string]string,
	spec corev1.PodSpec,
) (Input, error) {
	if len(spec.EphemeralContainers) > 0 {
		return Input{}, fmt.Errorf(
			"ephemeral containers are unsupported",
		)
	}

	copiedLabels := make(map[string]string)

	for key, value := range labels {
		copiedLabels[key] = value
	}

	workload := Workload{
		Kind:       kind,
		Name:       name,
		Namespace:  namespace,
		Labels:     copiedLabels,
		Containers: make([]Container, 0),
	}

	for _, container := range spec.Containers {
		workload.Containers = append(
			workload.Containers,
			normalizeContainer(spec, container),
		)
	}

	for _, container := range spec.InitContainers {
		workload.Containers = append(
			workload.Containers,
			normalizeContainer(spec, container),
		)
	}

	return Input{
		Environment: environment,
		Workload:    workload,
	}, nil
}
