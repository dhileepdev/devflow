#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

cd "$ROOT"

WORK="$(mktemp -d /tmp/shipguard-pipeline.XXXXXX)"

trap 'rm -rf "$WORK"' EXIT

go build -trimpath \
  -o "$WORK/pipeline-lab" \
  ./cmd/pipeline-lab

run_case() {
  local name="$1"
  local input="$2"
  local profile="$3"
  local expected_rc="$4"
  local expected_status="$5"
  local expected_complete="$6"

  local rc=0
  local output="$WORK/$name.json"

  "$WORK/pipeline-lab" \
    --file "$input" \
    --profile "$profile" \
    > "$output" || rc=$?

  if [[ "$rc" -ne "$expected_rc" ]]; then
    echo "FAIL $name: unexpected exit $rc"
    exit 1
  fi

  jq -e \
    --arg status "$expected_status" \
    --argjson complete "$expected_complete" \
    '.status == $status and .complete == $complete' \
    "$output" >/dev/null

  echo "PASS $name"
}

run_case \
  policy-pass \
  examples/policy/pass.json \
  policy-only \
  0 PASS true

run_case \
  policy-fail \
  examples/policy/fail.json \
  policy-only \
  1 FAIL true

run_case \
  incomplete-full \
  examples/policy/pass.json \
  full \
  2 UNKNOWN false

run_case \
  failing-incomplete-full \
  examples/policy/fail.json \
  full \
  1 FAIL false

echo "Pipeline integration tests passed"
