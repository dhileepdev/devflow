package rollout

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestDependencyExtraction(t *testing.T) {
	optional := true

	spec := corev1.PodSpec{
		Containers: []corev1.Container{
			{
				Name: "api",

				EnvFrom: []corev1.EnvFromSource{
					{
						ConfigMapRef: &corev1.ConfigMapEnvSource{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: "payments-config",
							},
						},
					},
					{
						SecretRef: &corev1.SecretEnvSource{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: "optional-secret",
							},
							Optional: &optional,
						},
					},
				},
			},
		},
	}

	refs := ExtractReferences(spec)

	if len(refs) != 2 {
		t.Fatalf("unexpected references: %+v", refs)
	}

	if refs[0].Name != "payments-config" {
		t.Fatal("unexpected reference ordering")
	}

	if !refs[1].Optional {
		t.Fatal("optional reference not preserved")
	}
}

func TestMissingRequiredDependency(t *testing.T) {
	refs := []Reference{
		{
			Kind: "ConfigMap",
			Name: "payments-config",
		},
	}

	inventory := DependencyInventory{
		"ConfigMap/payments-config": Absent,
	}

	findings := ValidateDependencies(refs, inventory)

	if len(findings) != 1 ||
		findings[0].Status != Fail {

		t.Fatalf("expected failure: %+v", findings)
	}
}

func TestOptionalDependencyMissing(t *testing.T) {
	refs := []Reference{
		{
			Kind:     "Secret",
			Name:     "optional",
			Optional: true,
		},
	}

	inventory := DependencyInventory{
		"Secret/optional": Absent,
	}

	if len(ValidateDependencies(refs, inventory)) != 0 {
		t.Fatal("optional dependency should not block")
	}
}

func TestUnverifiedSecret(t *testing.T) {
	refs := []Reference{
		{
			Kind: "Secret",
			Name: "database-credentials",
		},
	}

	findings := ValidateDependencies(
		refs,
		DependencyInventory{},
	)

	if len(findings) != 1 ||
		findings[0].Status != Unknown {

		t.Fatalf("expected unknown: %+v", findings)
	}
}

func TestExistingDependency(t *testing.T) {
	refs := []Reference{
		{
			Kind: "PersistentVolumeClaim",
			Name: "data",
		},
	}

	inventory := DependencyInventory{
		"PersistentVolumeClaim/data": Present,
	}

	if len(ValidateDependencies(refs, inventory)) != 0 {
		t.Fatal("existing dependency should pass")
	}
}
