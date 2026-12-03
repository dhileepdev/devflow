# Security design
Status: proposed

## Threats and controls
- Untrusted manifests: bounded input, strict parsing, no shell interpolation or execution of embedded instructions.
- Cluster access: explicit context and namespace; namespace-scoped get/list only for required resources; no secrets read, exec, mutation or cluster-admin by default.
- Secret leakage: never read secret values; redact evidence before AI; opt-in network calls; avoid raw prompt persistence.
- Prompt injection: treat logs/manifests as data; no AI tool execution; deterministic findings and exit codes remain authoritative.
- Supply chain: pin dependencies and CI actions, review updates, scan dependencies, produce SBOM and signed release artifacts in release phase.
- Resource abuse: input size cap, context timeouts and bounded concurrency for future collectors.

## Trust boundaries
Local repository, Kubernetes API, CI environment and external AI provider are distinct boundaries. No credentials in command arguments or examples. Future DevLaunch controller uses separate write identity and namespace isolation.

## Verification
Tests for malformed input, unknown fields, negative quantities, duplicate names and exit codes. Future integration tests verify least privilege and redaction. Report vulnerabilities privately through repository security reporting once configured.
