# ADR-006: Helm and Kubernetes schema validation

## Status
Proposed

## Context

Developers deploy Kubernetes workloads through
Helm charts and environment-specific values.

Raw template validation cannot reliably identify
the final workload configuration.

## Decision

Use the local Helm executable to render charts.

Use Kubeconform for optional strict schema
validation of rendered Kubernetes manifests.

Share a bounded and cancellable command runner.

Keep organizational resource policies in the
existing deterministic validation engine.

## Security

Do not invoke commands through a shell.

Do not log complete rendered manifests.

Restrict the initial Helm integration to local
charts and local values files.

Treat unavailable schemas as incomplete validation.

## Consequences

Helm and Kubeconform are external dependencies.

Tool versions and schemas must be controlled
for reproducible production validation.

Local rendering does not guarantee successful
Kubernetes admission or scheduling.

Unified schema and policy reporting remains
future work.
