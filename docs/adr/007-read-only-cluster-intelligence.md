# ADR-007: Read-only Kubernetes cluster intelligence

## Status
Proposed

## Context

Static Kubernetes validation cannot determine
the current namespace resource constraints.

Live evidence is required for quota-aware
deployment preflight checks.

## Decision

Use Kubernetes client-go with explicit context
and namespace selection.

Collect ResourceQuota and LimitRange objects
through namespace-scoped list operations.

Normalize collected evidence into a versioned
JSON snapshot.

Keep collection separate from rule evaluation.

Reject incomplete collections instead of
returning partial success.

## Security

Require trusted kubeconfig files.

Reject insecure Kubernetes TLS configuration.

Grant only list permissions for the resources
required by the collector.

Do not collect Secrets, credentials or
unnecessary workload metadata.

## Consequences

Live validation requires cluster connectivity
and appropriate authorization.

Offline snapshots support reproducible testing.

Snapshots are advisory evidence, not capacity
reservations or proof of admission success.

No persistent database is required.
