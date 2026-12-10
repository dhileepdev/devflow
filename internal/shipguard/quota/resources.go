package quota

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

func addQuantity(
	list corev1.ResourceList,
	name corev1.ResourceName,
	value resource.Quantity,
) {
	current := list[name]

	current.Add(value)

	list[name] = current
}

func supportedPodSpec(
	spec corev1.PodSpec,
) error {
	switch {
	case len(spec.Containers) == 0:
		return fmt.Errorf("no application containers")

	case len(spec.InitContainers) > 0:
		return fmt.Errorf(
			"init containers require additional accounting",
		)

	case len(spec.EphemeralContainers) > 0:
		return fmt.Errorf(
			"ephemeral containers are unsupported",
		)

	case len(spec.Overhead) > 0:
		return fmt.Errorf(
			"Pod overhead is unsupported",
		)

	case spec.RuntimeClassName != nil:
		return fmt.Errorf(
			"RuntimeClass admission overhead is unknown",
		)
	}

	return nil
}

func CalculateDemand(
	spec corev1.PodSpec,
	replicas int32,
) (corev1.ResourceList, error) {
	if replicas < 0 {
		return nil, fmt.Errorf(
			"replicas cannot be negative",
		)
	}

	if err := supportedPodSpec(spec); err != nil {
		return nil, err
	}

	demand := make(corev1.ResourceList)

	for _, container := range spec.Containers {
		for name, quantity := range container.Resources.Requests {

			if quantity.Sign() < 0 {
				return nil, fmt.Errorf(
					"negative request: %s/%s",
					container.Name,
					name,
				)
			}

			key := corev1.ResourceName(
				"requests." + string(name),
			)

			addQuantity(demand, key, quantity)
		}

		for name, quantity := range container.Resources.Limits {

			if quantity.Sign() < 0 {
				return nil, fmt.Errorf(
					"negative limit: %s/%s",
					container.Name,
					name,
				)
			}

			key := corev1.ResourceName(
				"limits." + string(name),
			)

			addQuantity(demand, key, quantity)
		}
	}

	for name, quantity := range demand {
		if !quantity.Mul(int64(replicas)) {
			return nil, fmt.Errorf(
				"quantity multiplication overflow: %s",
				name,
			)
		}

		demand[name] = quantity
	}

	demand[corev1.ResourcePods] =
		*resource.NewQuantity(
			int64(replicas),
			resource.DecimalSI,
		)

	return demand, nil
}
