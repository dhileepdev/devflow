# ADR-010: Embedded OPA policy evaluation

## Status

Proposed

## Context

Organizational deployment requirements change
independently of ShipGuard application releases.

Hardcoded Go rules make these changes expensive
and difficult to delegate.

## Decision

Use embedded OPA for declarative organization
policies.

Keep Kubernetes resource calculations, evidence
collection and orchestration in Go.

Normalize workload evidence before evaluation.

Prepare policies once and reuse prepared queries.

Record policy content digests in decisions.

Return UNKNOWN for invalid or undefined decisions.

## Security

Only evaluate approved policy revisions.

Do not trust policy changes from the same
untrusted contribution being validated.

Restrict policy built-ins and network access.

Never include unnecessary Secret values.

Treat environment selection as trusted deployment
configuration.

## Consequences

Policy changes can be reviewed and tested
independently of application releases.

OPA increases dependency and binary size.

Policy execution introduces additional security
and resource-isolation requirements.

No database or AI dependency is introduced.
