# ADR-012: Deterministic reporting and CI enforcement

## Status

Proposed

## Context

ShipGuard produces findings from native rules,
OPA policies and Kubernetes validation.

Developers require consistent feedback and CI
requires reliable enforcement semantics.

## Decision

Introduce a normalized reporting contract.

Support JSON and SARIF 2.1.0 output.

Generate stable finding identities using SHA-256.

Separate execution status from policy findings.

Return exit code 0 for completed passing checks.

Return exit code 1 for deterministic violations.

Return exit code 2 for incomplete or failed execution.

Preserve evidence before enforcing CI outcomes.

Use repository-relative source locations.

Never fabricate source line information.

## Security

Do not trust developer-supplied validation reports.

Do not expose secrets in finding messages.

Do not allow AI remediation to modify enforcement.

Use trusted policy and inventory sources.

Apply least-privilege CI permissions.

## Consequences

Reporting remains independent of validators.

External developer tooling can consume SARIF.

Engine adapters require explicit source mapping.

No database or AI dependency is introduced.

## Policy evaluator integration

The policy evaluator remains the authoritative
source of deterministic policy decisions.

A dedicated adapter translates policy decisions
into the normalized reporting contract.

PASS decisions must not contain violations.

FAIL decisions must contain blocking violations.

UNKNOWN decisions must produce a failed execution
status and must never permit deployment.

Distinct violated properties require distinct
semantic finding identities.

Source locations must not be fabricated.

The laboratory executable validates normalized
workload fixtures. It is not a production
deployment approval mechanism.

Production enforcement requires input derived
from immutable workload artifacts.
