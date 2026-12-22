#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

cd "$ROOT"

STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
OUTPUT="reports/benchmarks/$STAMP"

mkdir -p "$OUTPUT"

{
  go version
  git rev-parse HEAD
  uname -sm
  go env GOOS GOARCH
} > "$OUTPUT/environment.txt"

for package in \
  internal/shipguard/engine \
  internal/shipguard/policy \
  internal/shipguard/impact \
  internal/shipguard/pipeline \
  internal/shipguard/provenance
do
  if [[ ! -d "$package" ]]; then
    echo "Missing package: $package" >&2
    exit 2
  fi

  name="$(basename "$package")"

  go test \
    "./$package/..." \
    -run '^$' \
    -bench . \
    -benchmem \
    -count=5 \
    | tee "$OUTPUT/$name.txt"
done

echo "Benchmark reports: $OUTPUT"
