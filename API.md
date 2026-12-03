# Interfaces and API
Status: proposed

## Implemented bootstrap CLI
`shipguard check --file <path>` emits JSON. Input is an array of resource objects (see examples). Quantities are nonnegative integers in millicores and MiB; omitted values are unknown/unset. Unknown fields and trailing JSON are rejected. Names must be nonempty and unique.

Exit codes: 0 = pass, 1 = validation finding, 2 = invalid input or execution error. Errors go to stderr. Report schema version 1 has `schemaVersion` and `findings`; findings have `ruleId`, `resource`, `severity`, `message`.

## Proposed CLI
`shipguard check --env staging --format json`; `shipguard validate --chart ./helm`; `shipguard explain --report report.json`. These are not implemented. Future output must include check status and evidence references, with backward-compatible schema changes.

## Proposed interfaces
Collector: context + target -> evidence or error. Validator: normalized evidence -> findings. Advisor: redacted findings -> suggestions or error. Reporter: report -> output. Keep rule evaluation pure.

## Future REST API (not MVP)
POST /v1/validation-runs (authenticated, idempotency key); GET /v1/validation-runs/{id}; GET /v1/policy-bundles/{version}. Define OpenAPI, tenant authorization, pagination and async job semantics before implementation.
