# Technical design
Status: proposed

ShipGuard is a read-only CLI. Normalize inputs into a typed model, run pure validators, aggregate findings, render results, derive exit status. Keep infrastructure I/O outside rules. Use Go standard library for bootstrap; adopt Cobra when subcommands and flags expand, subject to dependency availability.

## Input and validation
Bootstrap accepts JSON resource pairs in millicores and MiB. Later adapters normalize Kubernetes quantities using Kubernetes libraries, preserve resource identity and distinguish omitted values from zero. Validate request <= limit when both specified. Never infer that low resource requests are safe for workload performance.

## Live checks
Use explicit kube context and namespace. Quota assessment must include existing usage, desired replicas, rollout surge, terminating pods where observable, quota scopes and other quota dimensions. Treat prediction as an estimate, not an admission guarantee. Server-side dry-run is optional and may require additional permissions; do not grant them by default.

## AI
Optional provider interface accepts redacted structured findings; output is advisory, cannot alter severity or exit code. Timeouts and provider failures must not invalidate deterministic results.

## Tradeoffs
CLI-first avoids service operations and persistence. No generic plugin loading or shared microservices until actual reuse exists. Future modules may share collectors and reporting contracts.
