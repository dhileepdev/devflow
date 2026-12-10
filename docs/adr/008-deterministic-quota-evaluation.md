# ADR-008: Deterministic namespace quota evaluation

## Status

Proposed

## Context

Static resource validation does not account for
namespace quota usage or admission defaults.

## Decision

Introduce a pure quota evaluation package that
consumes typed workload and cluster evidence.

Use Kubernetes resource.Quantity for arithmetic.

Evaluate applicable ResourceQuota objects independently.

Return PASS, FAIL or UNKNOWN.

Do not interpret unsupported Kubernetes semantics
or incomplete evidence as successful validation.

## Scope

The initial implementation models new Deployments
with ordinary application containers.

Existing workload replacement, rollout surge,
scoped quotas and advanced Pod resource accounting
require additional implementation.

## Security

Production enforcement requires fresh evidence
collected by a trusted read-only identity.

Offline snapshots are advisory and replayable.

AI cannot override deterministic evaluation.

## Consequences

Validation becomes independently testable and
reproducible without a live Kubernetes cluster.

Kubernetes admission remains authoritative.

No database is required.
