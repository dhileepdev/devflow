# Implementation plan

## Phase 0 — Bootstrap
- [x] Proposed product, architecture, API, data, security and agent documents.
- [x] Minimal CLI and pure resource validation engine.
- [x] Passing/failing example inputs and unit tests.
- [ ] Adopt Cobra and configure CI after dependency access is available.

## Phase 1 — Offline Kubernetes validation (2–3 sessions)
Parse multi-document YAML, normalize Kubernetes quantities, validate workloads and init containers, add Helm adapter and schema validation. Acceptance: fixture suite for Deployment, StatefulSet, Job and malformed input; deterministic JSON output.

## Phase 2 — Live quota and dependency checks (2–3 sessions)
Read namespace quotas and workload state with least privilege. Account for rollout surge, scopes, replicas and unknown evidence. Acceptance: Kind scenarios for quota fit, quota violation, denied RBAC and unavailable cluster. Document prediction limitations.

## Phase 3 — Policy and CI (2 sessions)
Versioned policy rules, severity configuration, GitHub Actions and SARIF. Acceptance: a failing PR is blocked and corrected PR passes; no credentials in reports.

## Phase 4 — AI advisor (2 sessions)
Provider abstraction, opt-in, redaction, structured suggestions, timeout and mock tests. Acceptance: AI disabled or unavailable yields identical deterministic status.

## Phase 5 — Release and measurement (1–2 sessions)
Cross-platform builds, SBOM, signed releases, demo recording and baseline measurement. No claimed productivity improvements without data.

## Later products
DevDoctor: reuse Sentinel AI evidence where compatible. DevLaunch: separate PRD and write-capable controller. Defer shared service/API/database until validated demand.

## Definition of done
Tests pass, docs match behavior, reproducible demo, explicit limitations, security review and no unresolved critical defects. Session estimates are provisional.
