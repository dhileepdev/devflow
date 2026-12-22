# ADR-016: DevDoctor and Sentinel AI reuse

## Status

Proposed

## Context

DevFlow requires a developer-facing diagnostic
tool for Kubernetes application failures.

Sentinel AI already contains diagnostic
capabilities that should not be duplicated.

## Decision

Implement DevDoctor as a Go CLI.

Reuse Sentinel AI through a versioned JSON
protocol and a future Python adapter.

Begin with offline diagnostic fixtures.

Require diagnostic findings to reference
available evidence.

Keep execution completeness separate from
diagnostic status.

Keep AI advice outside deterministic diagnosis.

## Consequences

DevDoctor can be tested without Kubernetes.

Sentinel AI remains independently usable.

Cross-language compatibility requires
contract tests.

No database or hosted service is required.

Live integration remains conditional on
Sentinel AI verification.
