package shipguard.workload

import rego.v1

policy_version := "1"

approved_registries := {
	"registry.company.internal",
	"ghcr.io",
}

required_resources := {"cpu", "memory"}

deny contains violation if {
	some container in input.workload.containers

	not container.registry in approved_registries

	violation := {
		"id": "POL001",
		"severity": "error",
		"message": "Container registry is not approved",
		"container": container.name,
	}
}

deny contains violation if {
	some container in input.workload.containers

	container.privileged == true

	violation := {
		"id": "POL002",
		"severity": "error",
		"message": "Privileged containers are forbidden",
		"container": container.name,
	}
}

deny contains violation if {
	owner := object.get(
		input.workload.labels,
		"platform.company.io/owner",
		"",
	)

	trim_space(owner) == ""

	violation := {
		"id": "POL003",
		"severity": "error",
		"message": "Required ownership label is missing",
		"container": "",
	}
}

deny contains violation if {
	some container in input.workload.containers
	some resource in required_resources

	object.get(container.requests, resource, "") == ""

	violation := {
		"id": "POL004",
		"severity": "error",
		"message": sprintf(
			"Required %s request is missing",
			[resource],
		),
		"container": container.name,
	}
}

deny contains violation if {
	input.environment == "production"

	some container in input.workload.containers
	some resource in required_resources

	object.get(container.limits, resource, "") == ""

	violation := {
		"id": "POL005",
		"severity": "error",
		"message": sprintf(
			"Production requires a %s limit",
			[resource],
		),
		"container": container.name,
	}
}

deny contains violation if {
	input.environment == "production"

	some container in input.workload.containers

	container.runAsNonRoot != true

	violation := {
		"id": "POL006",
		"severity": "error",
		"message": "Production requires non-root execution",
		"container": container.name,
	}
}

deny contains violation if {
	input.environment == "production"

	some container in input.workload.containers

	container.digestPinned != true

	violation := {
		"id": "POL007",
		"severity": "error",
		"message": "Production image must be digest-pinned",
		"container": container.name,
	}
}

decision := {
	"version": policy_version,
	"violations": deny,
}
