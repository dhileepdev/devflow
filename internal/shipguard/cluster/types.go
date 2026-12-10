package cluster

import (
	"time"

	corev1 "k8s.io/api/core/v1"
)

const SnapshotVersion = 1

type Snapshot struct {
	SchemaVersion int       `json:"schemaVersion"`
	Context       string    `json:"context"`
	Namespace     string    `json:"namespace"`
	StartedAt     time.Time `json:"startedAt"`
	CompletedAt   time.Time `json:"completedAt"`

	QuotaResourceVersion string `json:"quotaResourceVersion"`
	LimitResourceVersion string `json:"limitResourceVersion"`

	Quotas []Quota `json:"quotas"`
	Limits []Limit `json:"limits"`
}

type Quota struct {
	Name string `json:"name"`

	SpecHard corev1.ResourceList `json:"specHard"`
	Hard     corev1.ResourceList `json:"hard"`
	Used     corev1.ResourceList `json:"used"`

	Scopes []corev1.ResourceQuotaScope `json:"scopes,omitempty"`

	ScopeSelector *corev1.ScopeSelector `json:"scopeSelector,omitempty"`
}

type Limit struct {
	Name  string                  `json:"name"`
	Items []corev1.LimitRangeItem `json:"items"`
}
