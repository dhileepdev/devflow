package quota

import (
	"encoding/json"
	"testing"
	"time"

	"example.com/devflow/internal/shipguard/cluster"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

var fixedNow = time.Date(
	2026, 12, 9, 4, 0, 0, 0, time.UTC,
)

func quantities(
	values map[string]string,
) corev1.ResourceList {
	result := make(corev1.ResourceList)

	for name, value := range values {
		result[corev1.ResourceName(name)] =
			resource.MustParse(value)
	}

	return result
}

func testWorkload() Workload {
	return Workload{
		Name:      "payments-api",
		Namespace: "payments",
		Replicas:  4,
		PodSpec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name: "api",
					Resources: corev1.ResourceRequirements{
						Requests: quantities(
							map[string]string{
								"cpu":    "750m",
								"memory": "512Mi",
							},
						),
						Limits: quantities(
							map[string]string{
								"cpu":    "1",
								"memory": "1Gi",
							},
						),
					},
				},
			},
		},
	}
}

func testSnapshot() cluster.Snapshot {
	hard := quantities(map[string]string{
		"requests.cpu":    "8",
		"requests.memory": "16Gi",
		"limits.memory":   "24Gi",
		"pods":            "20",
	})

	return cluster.Snapshot{
		SchemaVersion: cluster.SnapshotVersion,
		Context:       "kind-shipguard-lab",
		Namespace:     "payments",
		StartedAt:     fixedNow.Add(-time.Second),
		CompletedAt:   fixedNow,

		Quotas: []cluster.Quota{
			{
				Name:     "payments-budget",
				SpecHard: hard.DeepCopy(),
				Hard:     hard.DeepCopy(),
				Used: quantities(map[string]string{
					"requests.cpu":    "6",
					"requests.memory": "10Gi",
					"limits.memory":   "18Gi",
					"pods":            "17",
				}),
			},
		},

		Limits: make([]cluster.Limit, 0),
	}
}

func testOptions() Options {
	return Options{
		Now:    fixedNow,
		MaxAge: 5 * time.Minute,
	}
}

func TestQuotaExceeded(t *testing.T) {
	report := Evaluate(
		testWorkload(),
		testSnapshot(),
		testOptions(),
	)

	if report.Status != StatusFail {
		t.Fatalf("unexpected status: %s", report.Status)
	}

	if len(report.Findings) != 2 {
		t.Fatalf(
			"expected 2 findings, got %+v",
			report.Findings,
		)
	}

	if report.Findings[0].RuleID != "SG005" ||
		report.Findings[0].Deficit != "1" {

		t.Fatalf(
			"unexpected CPU finding: %+v",
			report.Findings[0],
		)
	}

	if report.Findings[1].RuleID != "SG008" {
		t.Fatal("expected Pod count violation")
	}
}

func TestExactQuotaBoundary(t *testing.T) {
	workload := testWorkload()
	workload.Replicas = 2

	report := Evaluate(
		workload,
		testSnapshot(),
		testOptions(),
	)

	if report.Status != StatusPass {
		t.Fatalf(
			"expected pass: %+v",
			report.Findings,
		)
	}
}

func TestStaleSnapshot(t *testing.T) {
	opts := testOptions()
	opts.Now = fixedNow.Add(10 * time.Minute)

	report := Evaluate(
		testWorkload(),
		testSnapshot(),
		opts,
	)

	if report.Status != StatusUnknown {
		t.Fatal("stale evidence must not pass")
	}
}

func TestMissingQuotaUsage(t *testing.T) {
	snapshot := testSnapshot()

	delete(
		snapshot.Quotas[0].Used,
		corev1.ResourceRequestsCPU,
	)

	workload := testWorkload()
	workload.Replicas = 1

	report := Evaluate(
		workload,
		snapshot,
		testOptions(),
	)

	if report.Status != StatusUnknown {
		t.Fatal("missing usage must not pass")
	}
}

func TestScopedQuota(t *testing.T) {
	snapshot := testSnapshot()

	snapshot.Quotas[0].Scopes =
		[]corev1.ResourceQuotaScope{
			corev1.ResourceQuotaScopeBestEffort,
		}

	report := Evaluate(
		testWorkload(),
		snapshot,
		testOptions(),
	)

	if report.Status != StatusUnknown {
		t.Fatal("unsupported scoped quota must not pass")
	}
}

func TestLimitRangeDefaults(t *testing.T) {
	workload := testWorkload()
	workload.Replicas = 1

	workload.PodSpec.Containers[0].Resources =
		corev1.ResourceRequirements{}

	snapshot := testSnapshot()

	snapshot.Limits = []cluster.Limit{
		{
			Name: "defaults",
			Items: []corev1.LimitRangeItem{
				{
					Type: corev1.LimitTypeContainer,
					DefaultRequest: quantities(
						map[string]string{
							"cpu":    "100m",
							"memory": "128Mi",
						},
					),
					Default: quantities(
						map[string]string{
							"memory": "512Mi",
						},
					),
				},
			},
		},
	}

	report := Evaluate(
		workload,
		snapshot,
		testOptions(),
	)

	if report.Status != StatusPass {
		t.Fatalf(
			"unexpected findings: %+v",
			report.Findings,
		)
	}

	cpu := report.Demand[corev1.ResourceRequestsCPU]

	if cpu.Cmp(resource.MustParse("100m")) != 0 {
		t.Fatal("CPU default was not applied")
	}

	if len(workload.PodSpec.Containers[0].
		Resources.Requests) != 0 {

		t.Fatal("original workload was mutated")
	}
}

func TestLimitRangeMinimum(t *testing.T) {
	snapshot := testSnapshot()

	snapshot.Limits = []cluster.Limit{
		{
			Name: "minimum",
			Items: []corev1.LimitRangeItem{
				{
					Type: corev1.LimitTypeContainer,
					Min: quantities(
						map[string]string{
							"cpu": "1",
						},
					),
				},
			},
		},
	}

	workload := testWorkload()
	workload.Replicas = 1

	report := Evaluate(
		workload,
		snapshot,
		testOptions(),
	)

	if report.Status != StatusFail ||
		report.Findings[0].RuleID != "SG007" {

		t.Fatalf(
			"expected LimitRange failure: %+v",
			report,
		)
	}
}

func TestInitContainersUnsupported(t *testing.T) {
	workload := testWorkload()

	workload.PodSpec.InitContainers =
		[]corev1.Container{
			{Name: "migration"},
		}

	report := Evaluate(
		workload,
		testSnapshot(),
		testOptions(),
	)

	if report.Status != StatusUnknown {
		t.Fatal("init containers must not be ignored")
	}
}

func TestDeterministicReport(t *testing.T) {
	workload := testWorkload()
	snapshot := testSnapshot()
	opts := testOptions()

	expected, err := json.Marshal(
		Evaluate(workload, snapshot, opts),
	)

	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 100; i++ {
		actual, err := json.Marshal(
			Evaluate(workload, snapshot, opts),
		)

		if err != nil {
			t.Fatal(err)
		}

		if string(actual) != string(expected) {
			t.Fatal("non-deterministic report")
		}
	}
}

func BenchmarkEvaluate(b *testing.B) {
	workload := testWorkload()
	snapshot := testSnapshot()
	opts := testOptions()

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		Evaluate(workload, snapshot, opts)
	}
}
