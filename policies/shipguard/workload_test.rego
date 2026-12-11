package shipguard.workload

import rego.v1

valid_container := {
	"name": "api",
	"image": "registry.company.internal/payments@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	"registry": "registry.company.internal",
	"digestPinned": true,
	"privileged": false,
	"runAsNonRoot": true,
	"requests": {
		"cpu": "500m",
		"memory": "512Mi",
	},
	"limits": {
		"cpu": "1",
		"memory": "1Gi",
	},
}

valid_input := {
	"environment": "production",
	"workload": {
		"kind": "Deployment",
		"name": "payments-api",
		"namespace": "payments",
		"labels": {
			"platform.company.io/owner": "payments-team",
		},
		"containers": [valid_container],
	},
}

test_compliant_workload if {
	result := deny with input as valid_input

	count(result) == 0
}

test_privileged_container if {
	container := object.union(
		valid_container,
		{"privileged": true},
	)

	workload := object.union(
		valid_input.workload,
		{"containers": [container]},
	)

	modified := object.union(
		valid_input,
		{"workload": workload},
	)

	result := deny with input as modified

	some violation in result
	violation.id == "POL002"
}

test_unapproved_registry if {
	container := object.union(
		valid_container,
		{"registry": "ghcr.io.unapproved.example"},
	)

	workload := object.union(
		valid_input.workload,
		{"containers": [container]},
	)

	modified := object.union(
		valid_input,
		{"workload": workload},
	)

	result := deny with input as modified

	some violation in result
	violation.id == "POL001"
}

test_production_requires_limits if {
	modified := json.patch(valid_input, [
		{
			"op": "replace",
			"path": "/workload/containers/0/limits",
			"value": {},
		},
	])

	# Verify that the fixture was actually modified.
	count(modified.workload.containers[0].limits) == 0

	result := deny with input as modified

	violations := {
	v |
		some v in result
		v.id == "POL005"
	}

	count(violations) == 2
}

test_development_allows_missing_limits if {
	modified := json.patch(valid_input, [
		{
			"op": "replace",
			"path": "/environment",
			"value": "development",
		},
		{
			"op": "replace",
			"path": "/workload/containers/0/limits",
			"value": {},
		},
	])

	modified.environment == "development"

	count(modified.workload.containers[0].limits) == 0

	result := deny with input as modified

	count(result) == 0
}

test_missing_owner if {
	modified := json.patch(valid_input, [
		{
			"op": "replace",
			"path": "/workload/labels",
			"value": {},
		},
	])

	count(modified.workload.labels) == 0

	result := deny with input as modified

	some violation in result
	violation.id == "POL003"
}

test_production_missing_cpu_limit if {
	modified := json.patch(valid_input, [
		{
			"op": "remove",
			"path": "/workload/containers/0/limits/cpu",
		},
	])

	result := deny with input as modified

	violations := {
	v |
		some v in result
		v.id == "POL005"
	}

	count(violations) == 1

	some violation in violations
	violation.message == "Production requires a cpu limit"
}

test_empty_owner_label if {
	modified := json.patch(valid_input, [
		{
			"op": "replace",
			"path": "/workload/labels/platform.company.io~1owner",
			"value": "",
		},
	])

	result := deny with input as modified

	some violation in result
	violation.id == "POL003"
}
