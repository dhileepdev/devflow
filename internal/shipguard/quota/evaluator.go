package quota

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/devflow/internal/shipguard/cluster"

	corev1 "k8s.io/api/core/v1"
)

func quotaResource(
	name corev1.ResourceName,
) (corev1.ResourceName, string, bool) {
	switch name {
	case corev1.ResourceCPU,
		corev1.ResourceRequestsCPU:

		return corev1.ResourceRequestsCPU,
			"SG005", true

	case corev1.ResourceLimitsCPU:
		return name, "SG005", true

	case corev1.ResourceMemory,
		corev1.ResourceRequestsMemory:

		return corev1.ResourceRequestsMemory,
			"SG006", true

	case corev1.ResourceLimitsMemory:
		return name, "SG006", true

	case corev1.ResourcePods:
		return name, "SG008", true

	default:
		return name, "", false
	}
}

func validateEvidence(
	workload Workload,
	snapshot cluster.Snapshot,
	opts Options,
) error {
	if err := snapshot.Validate(); err != nil {
		return err
	}

	if workload.Namespace != snapshot.Namespace {
		return fmt.Errorf(
			"workload namespace %q differs from snapshot %q",
			workload.Namespace,
			snapshot.Namespace,
		)
	}

	if opts.Now.IsZero() || opts.MaxAge <= 0 {
		return fmt.Errorf(
			"explicit clock and positive maximum age required",
		)
	}

	if snapshot.CompletedAt.After(
		opts.Now.Add(5 * time.Second),
	) {
		return fmt.Errorf(
			"snapshot timestamp is in the future",
		)
	}

	if opts.Now.Sub(snapshot.StartedAt) > opts.MaxAge {
		return fmt.Errorf(
			"snapshot exceeds maximum age",
		)
	}

	return nil
}

func allContainersDeclare(
	spec corev1.PodSpec,
	name corev1.ResourceName,
) bool {
	if name == corev1.ResourcePods {
		return true
	}

	kind, raw, ok := strings.Cut(
		string(name),
		".",
	)

	if !ok {
		return false
	}

	resourceName := corev1.ResourceName(raw)

	for _, container := range spec.Containers {
		var values corev1.ResourceList

		switch kind {
		case "requests":
			values = container.Resources.Requests
		case "limits":
			values = container.Resources.Limits
		default:
			return false
		}

		if _, exists := values[resourceName]; !exists {
			return false
		}
	}

	return true
}

func Evaluate(
	workload Workload,
	snapshot cluster.Snapshot,
	opts Options,
) Report {
	report := Report{
		Workload:  workload.Name,
		Namespace: workload.Namespace,
		Demand:    make(corev1.ResourceList),
		Findings:  make([]Finding, 0),
	}

	defer func() {
		// Finalization is handled explicitly by finish().
	}()

	if err := validateEvidence(
		workload,
		snapshot,
		opts,
	); err != nil {
		report.Findings = append(
			report.Findings,
			unknown("snapshot", err.Error()),
		)

		return finish(report)
	}

	spec, findings := EffectivePodSpec(
		workload.PodSpec,
		snapshot.Limits,
	)

	report.Findings = append(
		report.Findings,
		findings...,
	)

	for _, finding := range findings {
		if finding.Status == StatusUnknown {
			return finish(report)
		}
	}

	demand, err := CalculateDemand(
		spec,
		workload.Replicas,
	)

	if err != nil {
		report.Findings = append(
			report.Findings,
			unknown(workload.Name, err.Error()),
		)

		return finish(report)
	}

	report.Demand = demand

	if workload.Replicas > 0 {
		report.Findings = append(
			report.Findings,
			ValidateLimits(spec, snapshot.Limits)...,
		)
	}

	for _, q := range snapshot.Quotas {
		if len(q.Scopes) > 0 ||
			q.ScopeSelector != nil {

			report.Findings = append(
				report.Findings,
				unknown(
					q.Name,
					"scoped quota applicability unsupported",
				),
			)

			continue
		}

		if len(q.SpecHard) != len(q.Hard) {
			report.Findings = append(
				report.Findings,
				unknown(
					q.Name,
					"quota status not reconciled",
				),
			)

			continue
		}

		for name, desired := range q.SpecHard {
			hard, exists := q.Hard[name]

			if !exists || hard.Cmp(desired) != 0 {
				report.Findings = append(
					report.Findings,
					unknown(
						q.Name,
						fmt.Sprintf(
							"quota status differs for %s",
							name,
						),
					),
				)

				continue
			}

			used, exists := q.Used[name]

			if !exists ||
				hard.Sign() < 0 ||
				used.Sign() < 0 {

				report.Findings = append(
					report.Findings,
					unknown(
						q.Name,
						fmt.Sprintf(
							"invalid or missing usage for %s",
							name,
						),
					),
				)

				continue
			}

			demandKey, ruleID, supported :=
				quotaResource(name)

			if !supported {
				report.Findings = append(
					report.Findings,
					unknown(
						q.Name,
						fmt.Sprintf(
							"unsupported quota resource %s",
							name,
						),
					),
				)

				continue
			}

			if workload.Replicas > 0 &&
				!allContainersDeclare(spec, demandKey) {

				report.Findings = append(
					report.Findings,
					Finding{
						RuleID:   ruleID,
						Status:   StatusFail,
						Object:   q.Name,
						Resource: string(name),
						Message:  "required resource declaration missing",
					},
				)

				continue
			}

			requested := demand[demandKey]

			projected := used.DeepCopy()
			projected.Add(requested)

			if requested.Sign() == 0 ||
				projected.Cmp(hard) <= 0 {
				continue
			}

			deficit := projected.DeepCopy()
			deficit.Sub(hard)

			report.Findings = append(
				report.Findings,
				Finding{
					RuleID:    ruleID,
					Status:    StatusFail,
					Object:    q.Name,
					Resource:  string(name),
					Message:   "projected quota exceeded",
					Hard:      hard.String(),
					Used:      used.String(),
					Requested: requested.String(),
					Projected: projected.String(),
					Deficit:   deficit.String(),
				},
			)
		}
	}

	return finish(report)
}

func finish(report Report) Report {
	sort.SliceStable(
		report.Findings,
		func(i, j int) bool {
			a := report.Findings[i]
			b := report.Findings[j]

			if a.RuleID != b.RuleID {
				return a.RuleID < b.RuleID
			}

			if a.Object != b.Object {
				return a.Object < b.Object
			}

			if a.Container != b.Container {
				return a.Container < b.Container
			}

			if a.Resource != b.Resource {
				return a.Resource < b.Resource
			}

			return a.Message < b.Message
		},
	)

	report.Finalize()

	return report
}
