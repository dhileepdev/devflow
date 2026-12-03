# Architecture
Status: proposed

```mermaid
flowchart TD
 A[Developer or CI] --> B[CLI adapter]
 B --> C[Input normalization]
 C --> D[Validation engine]
 D --> E[Findings]
 E --> F[Report and exit code]
 E --> G[Optional redaction and AI advisor]
 G --> F
 H[Read-only Kubernetes collector] --> C
```

## Boundaries
cmd/shipguard: CLI, file I/O and process exit. internal/shipguard/engine: typed inputs and deterministic rules. Future collectors: Kubernetes and Helm adapters; reporting: terminal, JSON, SARIF; policy: versioned bundles; AI: provider abstraction.

## Execution
Validate input before invoking rules; preserve stable order; collect independent findings; render report; return status. Future collectors use context cancellation, bounded concurrency and timeouts. Do not report success when required evidence is missing.

## Evolution
DevDoctor may reuse evidence and reporting contracts; DevLaunch adds a separate write-capable controller and API with its own identity. No shared database or backend until a real requirement emerges.
