package quota

import (
	"time"

	corev1 "k8s.io/api/core/v1"
)

type Status string

const (
	StatusPass    Status = "PASS"
	StatusFail    Status = "FAIL"
	StatusUnknown Status = "UNKNOWN"
)

type Workload struct {
	Name      string
	Namespace string
	Replicas  int32
	PodSpec   corev1.PodSpec
}

type Options struct {
	Now    time.Time
	MaxAge time.Duration
}

type Finding struct {
	RuleID    string `json:"ruleId"`
	Status    Status `json:"status"`
	Object    string `json:"object"`
	Container string `json:"container,omitempty"`
	Resource  string `json:"resource,omitempty"`
	Message   string `json:"message"`

	Hard      string `json:"hard,omitempty"`
	Used      string `json:"used,omitempty"`
	Requested string `json:"requested,omitempty"`
	Projected string `json:"projected,omitempty"`
	Deficit   string `json:"deficit,omitempty"`
}

type Report struct {
	Workload  string              `json:"workload"`
	Namespace string              `json:"namespace"`
	Status    Status              `json:"status"`
	Demand    corev1.ResourceList `json:"demand"`
	Findings  []Finding           `json:"findings"`
}

func (r *Report) Finalize() {
	r.Status = StatusPass

	for _, finding := range r.Findings {
		if finding.Status == StatusFail {
			r.Status = StatusFail
			return
		}

		if finding.Status == StatusUnknown {
			r.Status = StatusUnknown
		}
	}
}
