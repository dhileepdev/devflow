#!/usr/bin/env bash

set -euo pipefail

ROOT="$(git rev-parse --show-toplevel)"

cd "$ROOT"

present=0
missing=0

check_path() {
    local label="$1"
    local path="$2"

    if [ -e "$path" ]; then
        printf 'PRESENT | %-24s | %s\n' \
            "$label" "$path"

        present=$((present + 1))
    else
        printf 'MISSING | %-24s | %s\n' \
            "$label" "$path"

        missing=$((missing + 1))
    fi
}

printf '\n=== ShipGuard inventory ===\n'

check_path "CLI" \
    "internal/shipguard/cli"

check_path "Validation engine" \
    "internal/shipguard/engine"

check_path "Manifest parsing" \
    "internal/shipguard/manifest"

check_path "Helm" \
    "internal/shipguard/helm"

check_path "Schema" \
    "internal/shipguard/schema"

check_path "Cluster collectors" \
    "internal/shipguard/cluster"

check_path "Quota" \
    "internal/shipguard/quota"

check_path "Rollout" \
    "internal/shipguard/rollout"

check_path "Policy" \
    "internal/shipguard/policy"

check_path "Git diff" \
    "internal/platform/gitdiff"

check_path "Impact analysis" \
    "internal/shipguard/impact"

check_path "Reporting" \
    "internal/shipguard/reporting"

check_path "Remediation" \
    "internal/shipguard/remediation"

check_path "Release quality gate" \
    "scripts/release/quality-gate.sh"

printf '\n=== DevDoctor inventory ===\n'

check_path "CLI" \
    "cmd/devdoctor"

check_path "Protocol" \
    "internal/devdoctor/protocol"

check_path "Fixture backend" \
    "internal/devdoctor/backend/fixture.go"

check_path "Process backend" \
    "internal/devdoctor/backend/process.go"

check_path "Python demo adapter" \
    "adapters/devdoctor/demo_backend.py"

printf '\nPresent: %s\nMissing: %s\n' \
    "$present" "$missing"

printf '%s\n' \
    "Inventory only: presence does not prove correctness."
