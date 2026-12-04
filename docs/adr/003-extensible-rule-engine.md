# ADR-003: Extensible validation engine

## Status
Accepted

## Context
Hardcoded validation logic prevents independent
rule development and increases maintenance cost.

## Decision
Implement a common Go Rule interface, explicit
rule registry and deterministic execution engine.

Rules return structured findings and execution
errors separately.

Error findings block deployment. Warning and
informational findings do not.

## Alternatives
- Hardcoded validation functions
- Dynamic Go plugins
- External policy engine for every rule

## Consequences
Rules can be independently implemented and tested.

New compiled rules require registration and
a binary rebuild.

External policy support will be introduced later.

AI-generated recommendations remain advisory.
