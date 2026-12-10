package rollout

import (
	"fmt"
	"math"

	"k8s.io/apimachinery/pkg/util/intstr"
)

func ResolveStrategy(
	strategy Strategy,
	replicas int32,
) (int32, int32, error) {
	if replicas < 0 {
		return 0, 0, fmt.Errorf(
			"replicas cannot be negative",
		)
	}

	surge, err := intstr.GetScaledValueFromIntOrPercent(
		&strategy.MaxSurge,
		int(replicas),
		true,
	)

	if err != nil {
		return 0, 0, fmt.Errorf(
			"invalid maxSurge: %w",
			err,
		)
	}

	unavailable, err :=
		intstr.GetScaledValueFromIntOrPercent(
			&strategy.MaxUnavailable,
			int(replicas),
			false,
		)

	if err != nil {
		return 0, 0, fmt.Errorf(
			"invalid maxUnavailable: %w",
			err,
		)
	}

	if surge < 0 || unavailable < 0 {
		return 0, 0, fmt.Errorf(
			"rollout strategy cannot be negative",
		)
	}

	if surge > math.MaxInt32-int(replicas) {
		return 0, 0, fmt.Errorf(
			"rollout replica count overflow",
		)
	}

	if unavailable > int(replicas) {
		unavailable = int(replicas)
	}

	if replicas > 0 &&
		surge == 0 &&
		unavailable == 0 {

		return 0, 0, fmt.Errorf(
			"zero resolved surge and unavailable: " +
				"controller fallback requires explicit handling",
		)
	}

	return int32(surge), int32(unavailable), nil
}
