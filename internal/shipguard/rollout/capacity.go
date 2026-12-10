package rollout

import (
	"fmt"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

const (
	RuleCapacity = "SG010"
	RuleEvidence = "SG011"
)

func evidenceFinding(message string) Finding {
	return Finding{
		RuleID:  RuleEvidence,
		Status:  Unknown,
		Message: message,
	}
}

func supportedResource(
	name corev1.ResourceName,
) bool {
	switch name {
	case corev1.ResourceRequestsCPU,
		corev1.ResourceRequestsMemory,
		corev1.ResourceLimitsCPU,
		corev1.ResourceLimitsMemory,
		corev1.ResourcePods:

		return true

	default:
		return false
	}
}

func perPod(
	values corev1.ResourceList,
	name corev1.ResourceName,
) (resource.Quantity, bool) {
	if name == corev1.ResourcePods {
		return *resource.NewQuantity(
			1,
			resource.DecimalSI,
		), true
	}

	value, exists := values[name]

	return value.DeepCopy(), exists
}

func scaled(
	value resource.Quantity,
	count int32,
) (resource.Quantity, error) {
	result := value.DeepCopy()

	if !result.Mul(int64(count)) {
		return resource.Quantity{}, fmt.Errorf(
			"resource multiplication overflow",
		)
	}

	return result, nil
}

func validate(
	e Evidence,
	opts Options,
) error {
	switch {
	case !e.Complete:
		return fmt.Errorf("incomplete rollout evidence")

	case e.Namespace == "" || e.Workload == "":
		return fmt.Errorf("workload identity missing")

	case opts.Now.IsZero() || opts.MaxAge <= 0:
		return fmt.Errorf("invalid evaluation clock")

	case e.CapturedAt.IsZero():
		return fmt.Errorf("capture timestamp missing")

	case e.CapturedAt.After(
		opts.Now.Add(5 * time.Second),
	):
		return fmt.Errorf("future evidence timestamp")

	case opts.Now.Sub(e.CapturedAt) > opts.MaxAge:
		return fmt.Errorf("stale rollout evidence")

	case e.ExistingReplicas < 0 ||
		e.DesiredReplicas < 0 ||
		e.TerminationAllowance < 0:

		return fmt.Errorf("negative replica count")

	case e.NamespaceHard == nil:
		return fmt.Errorf("quota evidence missing")
	}

	return nil
}

func Evaluate(
	e Evidence,
	opts Options,
) Report {
	report := Report{
		Workload:  e.Workload,
		Namespace: e.Namespace,
		Steady:    make(corev1.ResourceList),
		Peak:      make(corev1.ResourceList),
		Findings:  make([]Finding, 0),
	}

	if err := validate(e, opts); err != nil {
		report.Findings = append(
			report.Findings,
			evidenceFinding(err.Error()),
		)

		report.Finalize()
		return report
	}

	surge, unavailable, err := ResolveStrategy(
		e.Strategy,
		e.DesiredReplicas,
	)

	if err != nil {
		report.Findings = append(
			report.Findings,
			evidenceFinding(err.Error()),
		)

		report.Finalize()
		return report
	}

	report.SurgePods = surge
	report.UnavailablePods = unavailable

	peakPods := e.DesiredReplicas + surge

	if e.ExistingReplicas > peakPods {
		peakPods = e.ExistingReplicas
	}

	report.NominalPeakPods = peakPods

	keys := make([]string, 0, len(e.NamespaceHard))

	for name := range e.NamespaceHard {
		keys = append(keys, string(name))
	}

	sort.Strings(keys)

	for _, key := range keys {
		name := corev1.ResourceName(key)

		if !supportedResource(name) {
			report.Findings = append(
				report.Findings,
				Finding{
					RuleID:   RuleEvidence,
					Status:   Unknown,
					Resource: key,
					Message:  "unsupported quota resource",
				},
			)

			continue
		}

		hard := e.NamespaceHard[name]

		used, hasUsed := e.NamespaceUsed[name]

		attributed, hasAttributed :=
			e.AttributedUsage[name]

		oldPod, hasOld := perPod(e.OldPerPod, name)
		newPod, hasNew := perPod(e.NewPerPod, name)

		if !hasUsed ||
			!hasAttributed ||
			!hasOld ||
			!hasNew ||
			hard.Sign() < 0 ||
			used.Sign() < 0 ||
			attributed.Sign() < 0 ||
			oldPod.Sign() < 0 ||
			newPod.Sign() < 0 ||
			attributed.Cmp(used) > 0 {

			report.Findings = append(
				report.Findings,
				Finding{
					RuleID:   RuleEvidence,
					Status:   Unknown,
					Resource: key,
					Message:  "missing or inconsistent resource evidence",
				},
			)

			continue
		}

		base := used.DeepCopy()
		base.Sub(attributed)

		steadyDemand, err := scaled(
			newPod,
			e.DesiredReplicas,
		)

		if err != nil {
			report.Findings = append(
				report.Findings,
				evidenceFinding(key+": "+err.Error()),
			)

			continue
		}

		steady := base.DeepCopy()
		steady.Add(steadyDemand)

		maxPod := newPod.DeepCopy()

		if oldPod.Cmp(newPod) > 0 {
			maxPod = oldPod.DeepCopy()
		}

		peakDemand, err := scaled(maxPod, peakPods)

		if err != nil {
			report.Findings = append(
				report.Findings,
				evidenceFinding(key+": "+err.Error()),
			)

			continue
		}

		terminationDemand, err := scaled(
			oldPod,
			e.TerminationAllowance,
		)

		if err != nil {
			report.Findings = append(
				report.Findings,
				evidenceFinding(key+": "+err.Error()),
			)

			continue
		}

		peak := base.DeepCopy()
		peak.Add(peakDemand)
		peak.Add(terminationDemand)

		report.Steady[name] = steady
		report.Peak[name] = peak

		if peak.Cmp(hard) <= 0 {
			continue
		}

		deficit := peak.DeepCopy()
		deficit.Sub(hard)

		message := "conservative rollout peak exceeds quota"

		if steady.Cmp(hard) > 0 {
			message = "steady-state demand exceeds quota"
		}

		report.Findings = append(
			report.Findings,
			Finding{
				RuleID:   RuleCapacity,
				Status:   Fail,
				Resource: key,
				Message:  message,
				Hard:     hard.String(),
				Steady:   steady.String(),
				Peak:     peak.String(),
				Deficit:  deficit.String(),
			},
		)
	}

	report.Finalize()

	return report
}
