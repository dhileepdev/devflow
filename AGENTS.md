# Coding agent instructions

Read PRD, DESIGN, ARCHITECTURE, API, DATABASE, SECURITY and IMPLEMENTATION before modifying code. Treat proposed features as unimplemented until tests prove otherwise.

- Use idiomatic Go, small packages, explicit errors and context for I/O.
- Keep deterministic rules pure; never let AI change pass/fail.
- No cluster mutations, secret reads, external AI calls or new dependencies without explicit scope and justification.
- Do not invent test results, benchmark numbers or implemented features.
- Add table-driven tests for new rules, malformed input and regressions.
- Preserve CLI exit codes and schema compatibility; document changes.
- Run gofmt, go vet ./..., go test -race ./... and go build ./cmd/shipguard before completion.
- Update relevant docs and implementation status; record material decisions in docs/adr.
- Never commit credentials, generated binaries or local kubeconfigs.


## Kubernetes integration constraints

- Require explicit Kubernetes context selection.
- Scope all collection to the requested namespace.
- Use the minimum required API verbs.
- Never add write operations to read-only collectors.
- Use fake Kubernetes clients for unit tests.
- Test authorization using an isolated local cluster.
- Treat incomplete evidence as an operational error.
- Do not log kubeconfig credentials or tokens.
- Do not send raw cluster snapshots to an LLM.
- Preserve resource quantities using Kubernetes types.

## Resource evaluation invariants

- Use resource.Quantity for resource arithmetic.
- Never silently ignore unsupported quota semantics.
- Never treat missing usage as zero usage.
- Do not mutate workload or snapshot inputs.
- Evaluate multiple ResourceQuotas independently.
- Require explicit namespace matching.
- Preserve deterministic finding ordering.
- Keep collection separate from evaluation.
- Never reduce resource requests automatically.
- AI-generated advice cannot override policy findings.
- Do not claim successful Kubernetes admission.

## Rollout evaluation invariants

- Use controller owner UIDs for workload attribution.
- Never infer ownership from labels alone.
- Never subtract desired replicas as actual usage.
- Use Kubernetes-native resource quantities.
- Resolve rollout percentage rounding correctly.
- Keep terminating Pod allowances explicit.
- Treat unsupported quota semantics as UNKNOWN.
- Never grant Secret read access merely for existence.
- Never automatically reduce availability settings.
- Never describe modeled capacity as reserved capacity.
- AI advice cannot override deterministic findings.

## Rego test fixture invariants

- Use json.patch for precise nested fixture mutations.
- Do not use object.union to clear nested objects.
- Assert fixture mutations before policy evaluation.
- Test both compliant and noncompliant workloads.
- Test missing, empty and invalid field values.
- Assert exact violation counts where appropriate.
- A passing test must exercise the intended condition.

## Policy evaluation invariants

- Use Rego v1 syntax.
- Preserve stable policy identifiers.
- Never treat undefined decisions as PASS.
- Never execute unreviewed policies with credentials.
- Derive policy input from actual workload manifests.
- Resolve environments from trusted configuration.
- Compare registry names exactly.
- Preserve deterministic finding order.
- Keep native resource calculations in Go.
- AI advice cannot override policy violations.
- Every policy change requires positive and negative tests.

## Reporting and CI invariants

- Keep deterministic validation separate from AI.
- Never treat incomplete execution as success.
- Preserve stable rule identifiers.
- Recompute finding fingerprints internally.
- Use distinct subjects for distinct violations.
- Reject conflicting finding identities.
- Sort findings before serialization.
- Never fabricate source locations.
- Never include raw credentials in reports.
- Preserve evidence before failing CI.
- Do not use untrusted reports as deployment approval.
- Do not enable selective enforcement until trusted
  inventory and dependency reconciliation are verified.
