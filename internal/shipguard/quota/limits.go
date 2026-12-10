package quota

import (
	"fmt"

	"example.com/devflow/internal/shipguard/cluster"

	corev1 "k8s.io/api/core/v1"
)

func unknown(
	object string,
	message string,
) Finding {
	return Finding{
		RuleID:  "SG009",
		Status:  StatusUnknown,
		Object:  object,
		Message: message,
	}
}

func mergeDefaults(
	target corev1.ResourceList,
	source corev1.ResourceList,
) error {
	for name, quantity := range source {
		existing, found := target[name]

		if found && existing.Cmp(quantity) != 0 {
			return fmt.Errorf(
				"conflicting defaults for %s",
				name,
			)
		}

		target[name] = quantity.DeepCopy()
	}

	return nil
}

func EffectivePodSpec(
	input corev1.PodSpec,
	limits []cluster.Limit,
) (corev1.PodSpec, []Finding) {
	spec := input.DeepCopy()

	findings := make([]Finding, 0)

	defaultRequests := make(corev1.ResourceList)
	defaultLimits := make(corev1.ResourceList)

	for _, limit := range limits {
		for _, item := range limit.Items {
			if item.Type != corev1.LimitTypeContainer {
				findings = append(findings, unknown(
					limit.Name,
					"non-container LimitRange is unsupported",
				))

				continue
			}

			if len(item.MaxLimitRequestRatio) > 0 {
				findings = append(findings, unknown(
					limit.Name,
					"limit/request ratio evaluation unsupported",
				))
			}

			if err := mergeDefaults(
				defaultRequests,
				item.DefaultRequest,
			); err != nil {
				findings = append(findings, unknown(
					limit.Name,
					err.Error(),
				))
			}

			if err := mergeDefaults(
				defaultLimits,
				item.Default,
			); err != nil {
				findings = append(findings, unknown(
					limit.Name,
					err.Error(),
				))
			}
		}
	}

	// Do not calculate from ambiguous admission defaults.
	if len(findings) > 0 {
		return *spec, findings
	}

	for i := range spec.Containers {
		container := &spec.Containers[i]

		if container.Resources.Requests == nil {
			container.Resources.Requests =
				make(corev1.ResourceList)
		}

		if container.Resources.Limits == nil {
			container.Resources.Limits =
				make(corev1.ResourceList)
		}

		// Model requests derived from explicitly supplied limits.
		for name, quantity := range container.Resources.Limits {

			if _, exists :=
				container.Resources.Requests[name]; !exists {

				container.Resources.Requests[name] =
					quantity.DeepCopy()
			}
		}

		for name, quantity := range defaultLimits {
			if _, exists :=
				container.Resources.Limits[name]; !exists {

				container.Resources.Limits[name] =
					quantity.DeepCopy()
			}
		}

		for name, quantity := range defaultRequests {
			if _, exists :=
				container.Resources.Requests[name]; !exists {

				container.Resources.Requests[name] =
					quantity.DeepCopy()
			}
		}

		// A defaulted limit without a corresponding request
		// can depend on admission/defaulting behavior.
		for name := range container.Resources.Limits {
			if _, exists :=
				container.Resources.Requests[name]; !exists {

				findings = append(findings, unknown(
					container.Name,
					fmt.Sprintf(
						"effective request uncertain for %s",
						name,
					),
				))
			}
		}

		for name, request := range container.Resources.Requests {

			if limit, exists :=
				container.Resources.Limits[name]; exists &&
				request.Cmp(limit) > 0 {

				findings = append(findings, Finding{
					RuleID:    "SG007",
					Status:    StatusFail,
					Object:    "PodSpec",
					Container: container.Name,
					Resource:  string(name),
					Message:   "request exceeds limit",
					Requested: request.String(),
					Hard:      limit.String(),
				})
			}
		}
	}

	return *spec, findings
}

func ValidateLimits(
	spec corev1.PodSpec,
	limits []cluster.Limit,
) []Finding {
	findings := make([]Finding, 0)

	for _, limit := range limits {
		for _, item := range limit.Items {
			if item.Type != corev1.LimitTypeContainer {
				continue
			}

			for _, container := range spec.Containers {
				for name, minimum := range item.Min {
					request, exists :=
						container.Resources.Requests[name]

					if !exists ||
						request.Cmp(minimum) < 0 {

						findings = append(findings, Finding{
							RuleID:    "SG007",
							Status:    StatusFail,
							Object:    limit.Name,
							Container: container.Name,
							Resource:  string(name),
							Message:   "request below minimum or missing",
							Hard:      minimum.String(),
							Requested: request.String(),
						})
					}
				}

				for name, maximum := range item.Max {
					value, exists :=
						container.Resources.Limits[name]

					if !exists ||
						value.Cmp(maximum) > 0 {

						findings = append(findings, Finding{
							RuleID:    "SG007",
							Status:    StatusFail,
							Object:    limit.Name,
							Container: container.Name,
							Resource:  string(name),
							Message:   "limit above maximum or missing",
							Hard:      maximum.String(),
							Requested: value.String(),
						})
					}
				}
			}
		}
	}

	return findings
}
