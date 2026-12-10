package rollout

import (
	"fmt"
	"sort"

	corev1 "k8s.io/api/core/v1"
)

const RuleDependency = "SG012"

type Reference struct {
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	Optional bool   `json:"optional"`
}

type DependencyState string

const (
	Present    DependencyState = "PRESENT"
	Absent     DependencyState = "ABSENT"
	Unverified DependencyState = "UNVERIFIED"
)

type DependencyInventory map[string]DependencyState

func dependencyKey(kind, name string) string {
	return kind + "/" + name
}

func isOptional(value *bool) bool {
	return value != nil && *value
}

func ExtractReferences(
	spec corev1.PodSpec,
) []Reference {
	refs := make(map[string]Reference)

	add := func(kind, name string, optional bool) {
		if name == "" {
			return
		}

		key := dependencyKey(kind, name)

		if existing, found := refs[key]; found {
			optional = existing.Optional && optional
		}

		refs[key] = Reference{
			Kind:     kind,
			Name:     name,
			Optional: optional,
		}
	}

	containers := make([]corev1.Container, 0,
		len(spec.Containers)+len(spec.InitContainers),
	)

	containers = append(containers, spec.Containers...)
	containers = append(containers, spec.InitContainers...)

	for _, container := range containers {
		for _, source := range container.EnvFrom {
			if source.ConfigMapRef != nil {
				add(
					"ConfigMap",
					source.ConfigMapRef.Name,
					isOptional(source.ConfigMapRef.Optional),
				)
			}

			if source.SecretRef != nil {
				add(
					"Secret",
					source.SecretRef.Name,
					isOptional(source.SecretRef.Optional),
				)
			}
		}

		for _, env := range container.Env {
			if env.ValueFrom == nil {
				continue
			}

			if ref := env.ValueFrom.ConfigMapKeyRef; ref != nil {
				add(
					"ConfigMap",
					ref.Name,
					isOptional(ref.Optional),
				)
			}

			if ref := env.ValueFrom.SecretKeyRef; ref != nil {
				add(
					"Secret",
					ref.Name,
					isOptional(ref.Optional),
				)
			}
		}
	}

	for _, volume := range spec.Volumes {
		if ref := volume.ConfigMap; ref != nil {
			add(
				"ConfigMap",
				ref.Name,
				isOptional(ref.Optional),
			)
		}

		if ref := volume.Secret; ref != nil {
			add(
				"Secret",
				ref.SecretName,
				isOptional(ref.Optional),
			)
		}

		if ref := volume.PersistentVolumeClaim; ref != nil {
			add(
				"PersistentVolumeClaim",
				ref.ClaimName,
				false,
			)
		}

		if volume.Projected != nil {
			for _, source := range volume.Projected.Sources {
				if ref := source.ConfigMap; ref != nil {
					add(
						"ConfigMap",
						ref.Name,
						isOptional(ref.Optional),
					)
				}

				if ref := source.Secret; ref != nil {
					add(
						"Secret",
						ref.Name,
						isOptional(ref.Optional),
					)
				}
			}
		}
	}

	for _, ref := range spec.ImagePullSecrets {
		add("Secret", ref.Name, false)
	}

	result := make([]Reference, 0, len(refs))

	for _, ref := range refs {
		result = append(result, ref)
	}

	sort.Slice(result, func(i, j int) bool {
		return dependencyKey(
			result[i].Kind,
			result[i].Name,
		) < dependencyKey(
			result[j].Kind,
			result[j].Name,
		)
	})

	return result
}

func ValidateDependencies(
	refs []Reference,
	inventory DependencyInventory,
) []Finding {
	findings := make([]Finding, 0)

	for _, ref := range refs {
		key := dependencyKey(ref.Kind, ref.Name)

		state, found := inventory[key]

		if !found {
			state = Unverified
		}

		switch state {
		case Present:
			continue

		case Absent:
			if ref.Optional {
				continue
			}

			findings = append(findings, Finding{
				RuleID: RuleDependency,
				Status: Fail,
				Message: fmt.Sprintf(
					"required dependency missing: %s",
					key,
				),
			})

		default:
			if ref.Optional {
				continue
			}

			findings = append(findings, Finding{
				RuleID: RuleDependency,
				Status: Unknown,
				Message: fmt.Sprintf(
					"dependency existence unverified: %s",
					key,
				),
			})
		}
	}

	sort.Slice(findings, func(i, j int) bool {
		return findings[i].Message < findings[j].Message
	})

	return findings
}
