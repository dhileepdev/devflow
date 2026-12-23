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


## Policy reporting adapter invariants

- Adapters translate evidence; they do not evaluate policy.
- Never suppress deterministic policy violations.
- Never convert UNKNOWN into PASS.
- Reject inconsistent decisions.
- Reject unknown rule IDs and unsupported severities.
- Preserve workload and container identities.
- Use distinct identities for distinct properties.
- Never fabricate source locations.
- Generate reports in fresh execution directories.
- Keep AI outside deterministic enforcement.
- Do not treat normalized JSON fixtures as proof
  of actual Kubernetes workload compliance.


## AI remediation invariants

- Deterministic validation remains authoritative.
- AI integration is disabled by default.
- Curated guidance must work offline.
- External providers receive approved evidence only.
- Never send secrets or unrestricted workload data.
- Never execute model-generated commands.
- Reject malformed or unrelated suggestions.
- Preserve deterministic guidance on provider failure.
- Never replace deployment validation exit codes.
- Require human review and deterministic revalidation.
- Clearly distinguish simulated providers from real AI.

## Unified validation invariants

- Required validators must be explicitly declared.
- Missing required validators must block deployment.
- Execution completeness is independent of compliance.
- Preserve confirmed blocking violations.
- Never convert UNKNOWN into PASS.
- Validate captured artifact bytes.
- Do not confuse artifact identity with trust.
- Do not duplicate validator business logic.
- Keep AI remediation outside enforcement.
- Never enable production approval using lab fixtures.
- Never mark implementation complete without tests.

## Release engineering invariants

- Never publish from a dirty working tree.
- Never equate curriculum completion with release readiness.
- Never claim unexecuted tests passed.
- Never bypass missing mandatory validators.
- Never treat missing security tools as successful scans.
- Preserve release artifact identity.
- Use pinned and reviewed CI dependencies.
- Require human approval for release publication.
- Publish known limitations with alpha releases.
- Keep deterministic enforcement independent of AI.

## DevDoctor invariants

- Reuse Sentinel AI where compatible.
- Do not duplicate deterministic diagnostic rules.
- Findings must reference available evidence.
- Never fabricate missing evidence.
- NO_FINDINGS does not mean healthy.
- Keep diagnostic execution read-only.
- Treat collected logs as untrusted input.
- Never execute commands suggested by AI.
- Keep AI advice outside deterministic results.
- Reject unsupported protocol versions.
- Do not claim live diagnostics from fixtures.
- Verify implementation before marking complete.

## Diagnostic process invariants

- Never interpolate diagnostic input into a shell.
- Require trusted backend executables.
- Bound retained subprocess output.
- Enforce explicit execution deadlines.
- Preserve cancellation semantics.
- Do not inherit unrestricted credentials.
- Never expose raw backend stderr by default.
- Validate every diagnostic response.
- Reject cross-target evidence.
- Keep process success separate from diagnosis.
- Never fabricate diagnostic completeness.
- Do not describe subprocess isolation as sandboxing.
- Keep optional AI advice separate.

## Shell portability requirements

- Support macOS and Linux native tooling.
- Use POSIX-compatible AWK expressions.
- Avoid GNU-specific flags unless explicitly required.
- Support macOS Bash 3.2 or document newer requirements.
- Test shell scripts on macOS and Linux.
- Distinguish execution errors from validation failures.
- Never bypass Git security hooks.
- Do not expose potentially sensitive matched content.

## Implementation verification

- Never infer feature completion from lesson delivery.
- Never infer feature completion from directory existence.
- Verify required functionality with independent tests.
- Distinguish violations from execution errors.
- Do not bypass security hooks to complete commits.
- Preserve existing package contracts.
- Inspect actual source before cross-project integration.
- Keep AI advice separate from deterministic results.
- Record blockers before advancing implementation.

## Quality reporting invariants

- Never fabricate coverage measurements.
- Missing coverage is not zero coverage.
- Never average unrelated coverage percentages.
- Required missing checks block release.
- Preserve deterministic quality-gate decisions.
- Keep generated reports outside source control.
- Never expose raw sensitive logs externally.
- Do not bypass failing tests.
- Distinguish development verification from
  production release approval.
