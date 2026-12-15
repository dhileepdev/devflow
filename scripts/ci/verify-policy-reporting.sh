#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

cd "$ROOT"

WORK="$(mktemp -d /tmp/shipguard-ci.XXXXXX)"

trap 'rm -rf "$WORK"' EXIT

BINARY="$WORK/policy-report-lab"

go build -trimpath \
  -o "$BINARY" \
  ./cmd/policy-report-lab

run_case() {
  local name="$1"
  local input="$2"
  local expected="$3"
  local source="$4"

  local output="$WORK/$name"
  local rc=0

  "$BINARY" \
    --file "$input" \
    --source "$source" \
    --output-dir "$output" || rc=$?

  if [[ "$rc" -ne "$expected" ]]; then
    printf \
      'FAIL %s: expected exit %s, got %s\n' \
      "$name" "$expected" "$rc"

    exit 1
  fi

  printf 'PASS %s: exit %s\n' "$name" "$rc"
}

run_case \
  passing \
  examples/policy/pass.json \
  0 \
  examples/policy/pass.json

run_case \
  violations \
  examples/policy/fail.json \
  1 \
  examples/policy/fail.json

jq '.environment = "unsupported"' \
  examples/policy/pass.json \
  > "$WORK/unknown.json"

run_case \
  unknown \
  "$WORK/unknown.json" \
  2 \
  examples/policy/pass.json

test -s "$WORK/passing/shipguard.json"
test -s "$WORK/passing/shipguard.sarif"

test -s "$WORK/violations/shipguard.json"
test -s "$WORK/violations/shipguard.sarif"

jq -e '
  .status == "complete" and
  (.findings | length == 0)
' "$WORK/passing/shipguard.json" >/dev/null

jq -e '
  .status == "complete" and
  any(.findings[]; .severity == "error")
' "$WORK/violations/shipguard.json" >/dev/null

jq -e '
  .version == "2.1.0" and
  (.runs[0].results | length > 0)
' "$WORK/violations/shipguard.sarif" >/dev/null

jq -e '
  [.findings[].fingerprint] as $ids |
  ($ids | length) == ($ids | unique | length)
' "$WORK/violations/shipguard.json" >/dev/null

mkdir -p reports/policy-integration

cp "$WORK/passing/shipguard.json" \
  reports/policy-integration/passing.json

cp "$WORK/violations/shipguard.json" \
  reports/policy-integration/violations.json

cp "$WORK/violations/shipguard.sarif" \
  reports/policy-integration/violations.sarif

echo "Policy reporting integration passed"
