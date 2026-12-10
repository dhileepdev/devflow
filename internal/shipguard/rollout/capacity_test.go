package rollout

import (
	"encoding/json"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/util/intstr"
)

var testNow = time.Date(
	2026, 12, 10, 4, 0, 0, 0, time.UTC,
)

func resources(
	values map[string]string,
) corev1.ResourceList {
	result := make(corev1.ResourceList)

	for name, value := range values {
		result[corev1.ResourceName(name)] =
			resource.MustParse(value)
	}

	return result
}

func fixture() Evidence {
	return Evidence{
		Namespace:        "payments",
		Workload:         "payments-api",
		CapturedAt:       testNow,
		Complete:         true,
		ExistingReplicas: 4,
		DesiredReplicas:  6,

		OldPerPod: resources(map[string]string{
			"requests.cpu":    "500m",
			"requests.memory": "512Mi",
		}),

		NewPerPod: resources(map[string]string{
			"requests.cpu":    "750m",
			"requests.memory": "768Mi",
		}),

		AttributedUsage: resources(map[string]string{
			"requests.cpu":    "2",
			"requests.memory": "2Gi",
			"pods":            "4",
		}),

		NamespaceUsed: resources(map[string]string{
			"requests.cpu":    "5",
			"requests.memory": "10Gi",
			"pods":            "14",
		}),

		NamespaceHard: resources(map[string]string{
			"requests.cpu":    "8",
			"requests.memory": "16Gi",
			"pods":            "20",
		}),

		Strategy: Strategy{
			MaxSurge:       intstr.FromString("25%"),
			MaxUnavailable: intstr.FromString("25%"),
		},
	}
}

func options() Options {
	return Options{
		Now:    testNow,
		MaxAge: 5 * time.Minute,
	}
}

func TestResolveStrategy(t *testing.T) {
	surge, unavailable, err := ResolveStrategy(
		fixture().Strategy,
		6,
	)

	if err != nil {
		t.Fatal(err)
	}

	if surge != 2 || unavailable != 1 {
		t.Fatalf(
			"unexpected strategy: %d/%d",
			surge,
			unavailable,
		)
	}
}

func TestSteadyPassPeakFail(t *testing.T) {
	report := Evaluate(fixture(), options())

	if report.Status != Fail {
		t.Fatalf("expected failure: %+v", report)
	}

	steady := report.Steady[corev1.ResourceRequestsCPU]
	peak := report.Peak[corev1.ResourceRequestsCPU]

	if steady.Cmp(resource.MustParse("7500m")) != 0 {
		t.Fatalf("unexpected steady CPU: %s", steady.String())
	}

	if peak.Cmp(resource.MustParse("9")) != 0 {
		t.Fatalf("unexpected peak CPU: %s", peak.String())
	}
}

func TestSufficientCapacity(t *testing.T) {
	e := fixture()

	e.NamespaceHard[corev1.ResourceRequestsCPU] =
		resource.MustParse("10")

	report := Evaluate(e, options())

	if report.Status != Pass {
		t.Fatalf("unexpected findings: %+v", report.Findings)
	}
}

func TestTerminationAllowance(t *testing.T) {
	e := fixture()
	e.TerminationAllowance = 2

	report := Evaluate(e, options())

	peak := report.Peak[corev1.ResourceRequestsCPU]

	if peak.Cmp(resource.MustParse("10")) != 0 {
		t.Fatalf("unexpected peak: %s", peak.String())
	}
}

func TestStaleEvidence(t *testing.T) {
	opts := options()
	opts.Now = testNow.Add(10 * time.Minute)

	report := Evaluate(fixture(), opts)

	if report.Status != Unknown {
		t.Fatal("stale evidence must not pass")
	}
}

func TestIncompleteEvidence(t *testing.T) {
	e := fixture()
	e.Complete = false

	if Evaluate(e, options()).Status != Unknown {
		t.Fatal("incomplete evidence must not pass")
	}
}

func TestInvalidAttribution(t *testing.T) {
	e := fixture()

	e.AttributedUsage[corev1.ResourceRequestsCPU] =
		resource.MustParse("20")

	report := Evaluate(e, options())

	if report.Status != Unknown {
		t.Fatalf("expected unknown: %+v", report)
	}
}

func TestMissingUsage(t *testing.T) {
	e := fixture()

	delete(e.NamespaceUsed, corev1.ResourceRequestsCPU)

	if Evaluate(e, options()).Status != Unknown {
		t.Fatal("missing usage must not pass")
	}
}

func TestNoMutation(t *testing.T) {
	e := fixture()

	before, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}

	Evaluate(e, options())

	after, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}

	if string(before) != string(after) {
		t.Fatal("evidence was mutated")
	}
}

func TestDeterministicOutput(t *testing.T) {
	e := fixture()

	expected, err := json.Marshal(
		Evaluate(e, options()),
	)

	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 100; i++ {
		actual, err := json.Marshal(
			Evaluate(e, options()),
		)

		if err != nil {
			t.Fatal(err)
		}

		if string(actual) != string(expected) {
			t.Fatal("non-deterministic output")
		}
	}
}

func BenchmarkEvaluate(b *testing.B) {
	e := fixture()
	opts := options()

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		Evaluate(e, opts)
	}
}
