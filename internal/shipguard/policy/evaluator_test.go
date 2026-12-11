package policy

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
)

func loadEvaluator(t testing.TB) *Evaluator {
	t.Helper()

	path := filepath.Join(
		"..",
		"..",
		"..",
		"policies",
		"shipguard",
		"workload.rego",
	)

	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	evaluator, err := NewEvaluator(
		context.Background(),
		source,
		5*time.Second,
	)

	if err != nil {
		t.Fatal(err)
	}

	return evaluator
}

func validInput() Input {
	return Input{
		Environment: Production,

		Workload: Workload{
			Kind:      "Deployment",
			Name:      "payments-api",
			Namespace: "payments",

			Labels: map[string]string{
				"platform.company.io/owner": "payments",
			},

			Containers: []Container{
				{
					Name: "api",

					Image: "ghcr.io/company/api@sha256:" +
						strings.Repeat("a", 64),

					Registry:     "ghcr.io",
					DigestPinned: true,
					RunAsNonRoot: true,

					Requests: map[string]string{
						"cpu":    "500m",
						"memory": "512Mi",
					},

					Limits: map[string]string{
						"cpu":    "1",
						"memory": "1Gi",
					},
				},
			},
		},
	}
}

func TestCompliantWorkload(t *testing.T) {
	evaluator := loadEvaluator(t)

	result := evaluator.Evaluate(
		context.Background(),
		validInput(),
	)

	if result.Status != Pass {
		t.Fatalf("expected PASS: %+v", result)
	}
}

func TestPrivilegedContainer(t *testing.T) {
	evaluator := loadEvaluator(t)
	input := validInput()

	input.Workload.Containers[0].Privileged = true

	result := evaluator.Evaluate(
		context.Background(),
		input,
	)

	if result.Status != Fail {
		t.Fatalf("expected FAIL: %+v", result)
	}

	if len(result.Violations) != 1 ||
		result.Violations[0].ID != "POL002" {

		t.Fatalf(
			"unexpected violations: %+v",
			result.Violations,
		)
	}
}

func TestRegistrySpoofing(t *testing.T) {
	evaluator := loadEvaluator(t)
	input := validInput()

	input.Workload.Containers[0].Image =
		"ghcr.io.unapproved.example/api@sha256:" +
			strings.Repeat("a", 64)

	input.Workload.Containers[0].Registry =
		"ghcr.io.unapproved.example"

	result := evaluator.Evaluate(
		context.Background(),
		input,
	)

	if result.Status != Fail {
		t.Fatalf("expected FAIL: %+v", result)
	}

	if result.Violations[0].ID != "POL001" {
		t.Fatal("registry violation missing")
	}
}

func TestInconsistentEvidence(t *testing.T) {
	evaluator := loadEvaluator(t)
	input := validInput()

	input.Workload.Containers[0].Registry =
		"registry.company.internal"

	result := evaluator.Evaluate(
		context.Background(),
		input,
	)

	if result.Status != Unknown {
		t.Fatal("inconsistent evidence must not pass")
	}
}

func TestUnknownEnvironment(t *testing.T) {
	evaluator := loadEvaluator(t)
	input := validInput()

	input.Environment = "prodution"

	result := evaluator.Evaluate(
		context.Background(),
		input,
	)

	if result.Status != Unknown {
		t.Fatal("invalid environment must not pass")
	}
}

func TestEmptyWorkload(t *testing.T) {
	evaluator := loadEvaluator(t)
	input := validInput()

	input.Workload.Containers = nil

	result := evaluator.Evaluate(
		context.Background(),
		input,
	)

	if result.Status != Unknown {
		t.Fatal("empty workload must not pass")
	}
}

func TestUndefinedDecision(t *testing.T) {
	source := []byte(`
package shipguard.workload

import rego.v1

unrelated := true
`)

	evaluator, err := NewEvaluator(
		context.Background(),
		source,
		time.Second,
	)

	if err != nil {
		t.Fatal(err)
	}

	result := evaluator.Evaluate(
		context.Background(),
		validInput(),
	)

	if result.Status != Unknown {
		t.Fatal("undefined decision must not pass")
	}
}

func TestBlockedNetworkBuiltin(t *testing.T) {
	source := []byte(`
package shipguard.workload

import rego.v1

decision := http.send({
    "method": "get",
    "url": "https://example.invalid",
})
`)

	_, err := NewEvaluator(
		context.Background(),
		source,
		time.Second,
	)

	if err == nil {
		t.Fatal("network builtin should be rejected")
	}
}

func TestDeterministicOutput(t *testing.T) {
	evaluator := loadEvaluator(t)
	input := validInput()

	input.Workload.Labels = map[string]string{}
	input.Workload.Containers[0].Limits =
		map[string]string{}

	expected, err := json.Marshal(
		evaluator.Evaluate(
			context.Background(),
			input,
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 100; i++ {
		actual, err := json.Marshal(
			evaluator.Evaluate(
				context.Background(),
				input,
			),
		)

		if err != nil {
			t.Fatal(err)
		}

		if string(expected) != string(actual) {
			t.Fatal("non-deterministic decision")
		}
	}
}

func TestContainerOverridesPodSecurity(t *testing.T) {
	yes := true
	no := false

	pod := &corev1.PodSecurityContext{
		RunAsNonRoot: &yes,
	}

	container := &corev1.SecurityContext{
		RunAsNonRoot: &no,
	}

	if effectiveNonRoot(pod, container) {
		t.Fatal("container override was ignored")
	}
}

func TestExplicitRootUID(t *testing.T) {
	yes := true
	root := int64(0)

	container := &corev1.SecurityContext{
		RunAsNonRoot: &yes,
		RunAsUser:    &root,
	}

	if effectiveNonRoot(nil, container) {
		t.Fatal("explicit root UID must not pass")
	}
}

func BenchmarkEvaluate(b *testing.B) {
	evaluator := loadEvaluator(b)
	input := validInput()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		evaluator.Evaluate(
			context.Background(),
			input,
		)
	}
}
