package rollout

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

type Status string

const (
	Pass    Status = "PASS"
	Fail    Status = "FAIL"
	Unknown Status = "UNKNOWN"
)

type Strategy struct {
	MaxSurge       intstr.IntOrString `json:"maxSurge"`
	MaxUnavailable intstr.IntOrString `json:"maxUnavailable"`
}

type Evidence struct {
	Namespace string `json:"namespace"`
	Workload  string `json:"workload"`

	CapturedAt time.Time `json:"capturedAt"`

	Complete bool `json:"complete"`

	ExistingReplicas int32 `json:"existingReplicas"`
	DesiredReplicas  int32 `json:"desiredReplicas"`

	// Effective resources per old and new Pod.
	OldPerPod corev1.ResourceList `json:"oldPerPod"`
	NewPerPod corev1.ResourceList `json:"newPerPod"`

	// Existing workload usage already included in
	// namespace quota status.
	AttributedUsage corev1.ResourceList `json:"attributedUsage"`

	NamespaceUsed corev1.ResourceList `json:"namespaceUsed"`
	NamespaceHard corev1.ResourceList `json:"namespaceHard"`

	// Additional terminating Pods to budget for.
	TerminationAllowance int32 `json:"terminationAllowance"`

	Strategy Strategy `json:"strategy"`
}

type Options struct {
	Now    time.Time
	MaxAge time.Duration
}

type Finding struct {
	RuleID   string `json:"ruleId"`
	Status   Status `json:"status"`
	Resource string `json:"resource,omitempty"`
	Message  string `json:"message"`

	Hard    string `json:"hard,omitempty"`
	Steady  string `json:"steady,omitempty"`
	Peak    string `json:"peak,omitempty"`
	Deficit string `json:"deficit,omitempty"`
}

type Report struct {
	Workload  string `json:"workload"`
	Namespace string `json:"namespace"`

	Status Status `json:"status"`

	SurgePods       int32 `json:"surgePods"`
	UnavailablePods int32 `json:"unavailablePods"`
	NominalPeakPods int32 `json:"nominalPeakPods"`

	Steady corev1.ResourceList `json:"steady"`
	Peak   corev1.ResourceList `json:"peak"`

	Findings []Finding `json:"findings"`
}

func (r *Report) Finalize() {
	r.Status = Pass

	for _, finding := range r.Findings {
		switch finding.Status {
		case Fail:
			r.Status = Fail
			return

		case Unknown:
			r.Status = Unknown
		}
	}
}
