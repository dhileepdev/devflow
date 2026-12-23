# ADR-018: Unified quality reporting

## Status

Proposed

## Context

DevFlow contains Go, Python, Rego and shell
components with independent verification tools.

Go statement coverage does not represent
repository-wide quality.

## Decision

Use a local Python standard-library runner.

Generate normalized JSON and static HTML.

Keep language-specific coverage separate.

Distinguish failures from unavailable checks.

Require explicit verification profiles.

Do not introduce persistent storage.

## Consequences

Developers have a single verification entry point.

CI can consume machine-readable results.

Missing verification remains visible.

Release security verification remains separate.
