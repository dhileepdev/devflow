# ADR-009: Conservative rollout capacity evaluation

## Status

Proposed

## Context

Steady-state quota validation cannot identify
all resource risks during rolling updates.

Existing workload usage must not be counted twice.

## Decision

Introduce a pure rollout capacity evaluator.

Use normalized, attributable workload evidence.

Resolve integer and percentage rollout settings
using Kubernetes native utilities.

Evaluate steady-state demand and a conservative
modeled peak independently.

Budget additional terminating Pods explicitly.

Validate required dependency existence using
trusted inventory evidence.

## Security

Do not grant broad Secret permissions.

Do not retrieve Secret values for validation.

Do not mutate Kubernetes workloads.

Return UNKNOWN when evidence is incomplete.

## Limitations

The modeled peak is not an exact simulation of
Deployment controller execution.

Concurrent changes and termination behavior
can invalidate capacity assumptions.

Scoped quotas and HPA behavior require
additional evidence normalization.

## Consequences

Developers can identify rollout capacity risks
before attempting deployment.

No database or AI dependency is introduced.
