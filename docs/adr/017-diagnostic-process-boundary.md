# ADR-017: Diagnostic subprocess boundary

## Status

Proposed

## Context

DevDoctor must reuse Sentinel AI without
duplicating deterministic diagnostic logic.

A cross-language integration introduces
process lifecycle and protocol risks.

## Decision

Use a local subprocess with versioned JSON.

Send requests through stdin.

Require exactly one response on stdout.

Keep operational diagnostics on stderr.

Bound retained stdout and stderr.

Enforce execution deadlines and cancellation.

Do not inherit the full parent environment.

Reject invalid and cross-target responses.

Keep the fixture backend available.

## Consequences

Go and Python can be tested independently.

No hosted service or database is required.

Backend execution introduces an additional
trust boundary.

The adapter is not an operating-system sandbox.

Actual Sentinel AI integration requires
verified model compatibility.
