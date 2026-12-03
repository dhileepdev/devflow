# DevFlow — Product requirements
Status: proposed | First product: ShipGuard

## Problem and users
Application developers lose time waiting for CI failures and platform support. Platform engineers need centrally governed, reproducible checks. CI maintainers need stable machine-readable results.

## Goals
Detect preventable deployment errors before release; explain evidence and remediation; operate locally and in CI without write access. Future products: DevDoctor (diagnostics), DevLaunch (dependency provisioning).

## Requirements
- P0: offline validation of resource requests and limits; stable rule IDs, findings and exit codes.
- P0: JSON output, deterministic results, fixture tests and documented input contract.
- P1: Kubernetes YAML and Helm rendering, schema validation, namespace quota and rollout estimates, explicit unknown states.
- P1: CI integration and configurable policy severity.
- P2: optional AI explanations, SARIF, dependency checks and Git diff analysis.

## Acceptance
A valid fixture passes; an invalid fixture fails with evidence; malformed input returns execution error; identical inputs produce identical output. No cluster mutation or AI requirement. Later live checks must distinguish unavailable evidence from a successful check.

## Metrics
Measure median time to actionable feedback, preventable pipeline failures, support tickets and false-positive rate. Proposed pilot targets: feedback under 60 seconds for local checks and 40% fewer preventable failures; not measured outcomes.

## Non-goals
Production deployment, automatic remediation, generic chatbot, multi-cloud provisioning and full IDP in MVP.
