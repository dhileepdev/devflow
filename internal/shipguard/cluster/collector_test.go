package cluster

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"
)

func testQuota(
	name string,
	namespace string,
) *corev1.ResourceQuota {
	return &corev1.ResourceQuota{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		Spec: corev1.ResourceQuotaSpec{
			Hard: corev1.ResourceList{
				corev1.ResourceRequestsCPU: resource.MustParse("8"),
			},
		},
		Status: corev1.ResourceQuotaStatus{
			Hard: corev1.ResourceList{
				corev1.ResourceRequestsCPU: resource.MustParse("8"),
			},
			Used: corev1.ResourceList{
				corev1.ResourceRequestsCPU: resource.MustParse("6"),
			},
		},
	}
}

func TestCollect(t *testing.T) {
	client := fake.NewSimpleClientset(
		testQuota("z-quota", "payments"),
		testQuota("a-quota", "payments"),
		testQuota("other-quota", "another"),
		&corev1.LimitRange{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "container-defaults",
				Namespace: "payments",
			},
			Spec: corev1.LimitRangeSpec{
				Limits: []corev1.LimitRangeItem{
					{
						Type: corev1.LimitTypeContainer,
						DefaultRequest: corev1.ResourceList{
							corev1.ResourceCPU: resource.MustParse("100m"),
						},
					},
				},
			},
		},
	)

	fixed := time.Date(
		2026, 12, 8, 4, 0, 0, 0,
		time.UTC,
	)

	collector := Collector{
		Client: client,
		Now: func() time.Time {
			return fixed
		},
	}

	snapshot, err := collector.Collect(
		context.Background(),
		"test-context",
		"payments",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(snapshot.Quotas) != 2 {
		t.Fatalf(
			"expected 2 quotas, got %d",
			len(snapshot.Quotas),
		)
	}

	if snapshot.Quotas[0].Name != "a-quota" {
		t.Fatal("quotas not sorted")
	}

	if len(snapshot.Limits) != 1 {
		t.Fatal("expected one LimitRange")
	}

	if !snapshot.StartedAt.Equal(fixed) {
		t.Fatal("unexpected capture time")
	}

	used := snapshot.Quotas[0].Used[corev1.ResourceRequestsCPU]

	if used.Cmp(resource.MustParse("6")) != 0 {
		t.Fatal("incorrect quota usage")
	}

	for _, action := range client.Actions() {
		if action.GetVerb() != "list" {
			t.Fatalf(
				"unexpected API verb: %s",
				action.GetVerb(),
			)
		}

		if action.GetNamespace() != "payments" {
			t.Fatal("namespace boundary violated")
		}
	}
}

func TestCollectEmptyNamespace(t *testing.T) {
	collector := Collector{
		Client: fake.NewSimpleClientset(),
	}

	snapshot, err := collector.Collect(
		context.Background(),
		"test",
		"payments",
	)

	if err != nil {
		t.Fatal(err)
	}

	if snapshot.Quotas == nil ||
		snapshot.Limits == nil {
		t.Fatal("expected non-nil empty lists")
	}

	if len(snapshot.Quotas) != 0 ||
		len(snapshot.Limits) != 0 {
		t.Fatal("expected no resources")
	}
}

func TestCollectPartialFailure(t *testing.T) {
	client := fake.NewSimpleClientset(
		testQuota("quota", "payments"),
	)

	client.PrependReactor(
		"list",
		"limitranges",
		func(action ktesting.Action) (
			bool,
			runtime.Object,
			error,
		) {
			return true, nil,
				errors.New("access denied")
		},
	)

	collector := Collector{
		Client: client,
	}

	snapshot, err := collector.Collect(
		context.Background(),
		"test",
		"payments",
	)

	if err == nil {
		t.Fatal("expected collection error")
	}

	if snapshot.SchemaVersion != 0 {
		t.Fatal("partial snapshot must not escape")
	}
}

func TestCollectCancelled(t *testing.T) {
	client := fake.NewSimpleClientset()

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	collector := Collector{
		Client: client,
	}

	_, err := collector.Collect(
		ctx,
		"test",
		"payments",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected cancellation, got %v",
			err,
		)
	}

	if len(client.Actions()) != 0 {
		t.Fatal("cancelled collector made API calls")
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	collector := Collector{
		Client: fake.NewSimpleClientset(
			testQuota("quota", "payments"),
		),
	}

	original, err := collector.Collect(
		context.Background(),
		"test",
		"payments",
	)

	if err != nil {
		t.Fatal(err)
	}

	var buffer bytes.Buffer

	if err := WriteSnapshot(
		&buffer,
		original,
	); err != nil {
		t.Fatal(err)
	}

	decoded, err := ReadSnapshot(
		&buffer,
	)

	if err != nil {
		t.Fatal(err)
	}

	if decoded.Namespace != original.Namespace {
		t.Fatal("namespace changed")
	}

	if len(decoded.Quotas) != 1 {
		t.Fatal("quota missing after round trip")
	}

	used := decoded.Quotas[0].Used[corev1.ResourceRequestsCPU]

	if used.Cmp(resource.MustParse("6")) != 0 {
		t.Fatal("quantity changed after round trip")
	}
}

func TestIncompleteSnapshotRejected(t *testing.T) {
	now := time.Now()

	snapshot := Snapshot{
		SchemaVersion: SnapshotVersion,
		Context:       "test",
		Namespace:     "payments",
		StartedAt:     now,
		CompletedAt:   now,
	}

	if err := snapshot.Validate(); err == nil {
		t.Fatal("expected incomplete snapshot error")
	}
}
