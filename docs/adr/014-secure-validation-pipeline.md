# ADR-014: Unified fail-closed validation pipeline

## Status

Proposed

## Context

ShipGuard contains independently implemented
validation components.

Successful individual checks do not establish
that every mandatory validation was executed.

## Decision

Introduce a unified validation orchestrator.

Maintain a required-stage execution plan
independent of registered validators.

Represent compliance and execution completeness
as separate dimensions.

Block deployment when required validation
cannot be completed.

Preserve confirmed violations even when
other required checks are unavailable.

Capture artifact bytes once and calculate
their SHA-256 identity.

Use adapters to integrate existing validators.

Keep remediation outside the enforcement path.

## Security

Required-stage classification must originate
from trusted configuration.

Policy digests establish identity, not trust.

Never accept missing mandatory validation
as a successful deployment check.

Never treat laboratory fixtures as proof
of production workload compliance.

## Consequences

Existing validation logic remains reusable.

Missing validators are visible and fail closed.

The initial execution model is sequential.

No database or external orchestration
service is required.
