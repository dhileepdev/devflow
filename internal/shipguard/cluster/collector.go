package cluster

import (
	"context"
	"fmt"
	"sort"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/kubernetes"
)

const MaxObjectsPerKind = 1000

type Collector struct {
	Client kubernetes.Interface
	Now    func() time.Time
}

func (c Collector) Collect(
	ctx context.Context,
	contextName string,
	namespace string,
) (Snapshot, error) {
	var snapshot Snapshot

	if c.Client == nil {
		return snapshot, fmt.Errorf(
			"Kubernetes client is required",
		)
	}

	if contextName == "" {
		return snapshot, fmt.Errorf(
			"context name is required",
		)
	}

	if problems := validation.IsDNS1123Label(
		namespace,
	); len(problems) > 0 {
		return snapshot, fmt.Errorf(
			"valid namespace is required",
		)
	}

	if err := ctx.Err(); err != nil {
		return snapshot, err
	}

	now := c.Now
	if now == nil {
		now = time.Now
	}

	snapshot = Snapshot{
		SchemaVersion: SnapshotVersion,
		Context:       contextName,
		Namespace:     namespace,
		StartedAt:     now().UTC(),
		Quotas:        make([]Quota, 0),
		Limits:        make([]Limit, 0),
	}

	core := c.Client.CoreV1()

	quotaList, err := core.
		ResourceQuotas(namespace).
		List(ctx, metav1.ListOptions{
			Limit: MaxObjectsPerKind,
		})

	if err != nil {
		return Snapshot{}, fmt.Errorf(
			"list resourcequotas in %s: %w",
			namespace,
			err,
		)
	}

	if quotaList.Continue != "" ||
		len(quotaList.Items) > MaxObjectsPerKind {
		return Snapshot{}, fmt.Errorf(
			"resourcequota collection exceeds object limit",
		)
	}

	snapshot.QuotaResourceVersion =
		quotaList.ResourceVersion

	for _, item := range quotaList.Items {
		snapshot.Quotas = append(
			snapshot.Quotas,
			Quota{
				Name:          item.Name,
				SpecHard:      item.Spec.Hard.DeepCopy(),
				Hard:          item.Status.Hard.DeepCopy(),
				Used:          item.Status.Used.DeepCopy(),
				Scopes:        item.DeepCopy().Spec.Scopes,
				ScopeSelector: item.Spec.ScopeSelector.DeepCopy(),
			},
		)
	}

	limitList, err := core.
		LimitRanges(namespace).
		List(ctx, metav1.ListOptions{
			Limit: MaxObjectsPerKind,
		})

	if err != nil {
		return Snapshot{}, fmt.Errorf(
			"list limitranges in %s: %w",
			namespace,
			err,
		)
	}

	if limitList.Continue != "" ||
		len(limitList.Items) > MaxObjectsPerKind {
		return Snapshot{}, fmt.Errorf(
			"limitrange collection exceeds object limit",
		)
	}

	snapshot.LimitResourceVersion =
		limitList.ResourceVersion

	for _, item := range limitList.Items {
		snapshot.Limits = append(
			snapshot.Limits,
			Limit{
				Name:  item.Name,
				Items: item.DeepCopy().Spec.Limits,
			},
		)
	}

	sort.Slice(
		snapshot.Quotas,
		func(i, j int) bool {
			return snapshot.Quotas[i].Name <
				snapshot.Quotas[j].Name
		},
	)

	sort.Slice(
		snapshot.Limits,
		func(i, j int) bool {
			return snapshot.Limits[i].Name <
				snapshot.Limits[j].Name
		},
	)

	snapshot.CompletedAt = now().UTC()

	return snapshot, nil
}
