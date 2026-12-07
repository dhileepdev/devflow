# ADR-005: Configurable workload resource policies

## Status
Accepted

## Context

Different environments and workloads require
different resource enforcement policies.

Hardcoded requirements would reduce adoption
and create unnecessary deployment failures.

## Decision

Inject resource policy into validation rules.

Implement SG003 for required resource requests
and SG004 for required resource limits.

Support error, warning and informational severity.

Allow exact workload-scoped exemptions for
organizational resource requirements.

Keep CPU limits optional by default.

## Security

Production policies must originate from
a trusted platform-controlled source.

Developer-controlled rule selection must not
override mandatory production validation.

## Consequences

Policies can evolve independently of the CLI.

Legacy JSON input does not participate in
required-resource checks.

Exception expiry, approval verification and
effective admission defaults remain future work.
