# Data and persistence
Status: proposed

## MVP
No database. Inputs are repository files or ephemeral cluster evidence. Reports go to stdout or a user-selected CI artifact. Do not persist raw logs, credentials or LLM prompts by default.

## Logical entities
- ResourceInput: name, requestMilliCPU, limitMilliCPU, requestMiB, limitMiB (nullable quantities).
- Finding: ruleId, resource, severity, message.
- Report: schemaVersion, findings.
- Future: EvidenceRef (source, observedAt, digest), ValidationRun (id, repository, commit, environment, status), PolicyBundle (version, digest).

## Future persistence proposal
Only if centralized history is required: PostgreSQL tables for repositories, validation_runs, findings and policy_bundles; foreign keys from findings to runs, tenant-scoped repository identity, index on repository and created_at. Store redacted evidence references, not secrets. Proposed retention 30 days configurable; define deletion and tenant isolation before launch. No migration or database dependency in bootstrap.
