# ADR-013: Optional AI remediation advisor

## Status

Proposed

## Context

Deterministic deployment findings identify policy
violations but may require platform-team assistance
to interpret and resolve.

## Decision

Provide curated remediation guidance for recognized
validation rules.

Introduce a provider-neutral advisory interface.

AI integration is disabled by default.

Send only explicitly approved rule identifiers
to external providers.

Validate provider responses before presenting them.

Retain deterministic guidance during provider
timeouts, errors and invalid responses.

Keep remediation output separate from deployment
validation decisions.

## Security

Never send credentials, secrets, raw manifests,
workload identities or unrestricted finding messages
through the initial provider interface.

Never execute AI-generated commands.

Never allow AI to suppress findings or modify
deployment exit codes.

Require human review and deterministic revalidation.

## Consequences

The system works without an AI subscription,
network connection or external provider.

Provider integrations can be added independently.

Initial AI guidance has limited workload context.

No database is required.
