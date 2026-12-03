# ADR 0001: CLI-first, deterministic validation
Status: proposed

Avoid backend and database until centralized workflows are required. AI is advisory only. Bootstrap uses standard library flags and normalized JSON to avoid dependency setup; Cobra and native manifests follow. Consequence: initial feature coverage is intentionally narrow and not a Kubernetes admission simulator.
