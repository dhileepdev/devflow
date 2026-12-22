#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

cd "$ROOT"

echo "Checking dependency integrity"
go mod verify

echo "Checking formatting"

UNFORMATTED="$(gofmt -l cmd internal)"

if [[ -n "$UNFORMATTED" ]]; then
  printf '%s\n' "$UNFORMATTED"
  exit 1
fi

echo "Running static analysis"
go vet ./...

echo "Running unit tests"
go test -count=1 ./...

echo "Running race detection"
go test -race ./...

echo "Checking OPA policies"

command -v opa >/dev/null

opa check --strict policies/shipguard/
opa test policies/shipguard/ -v

echo "Building application"
make build

echo "Checking integration prerequisites"

for script in \
  scripts/ci/verify-policy-reporting.sh \
  scripts/ci/verify-pipeline.sh
do
  if [[ ! -f "$script" ]]; then
    echo "Required integration test missing: $script" >&2
    exit 2
  fi

  bash "$script"
done

echo "Checking Git integrity"

git diff --check

if [[ -n "$(git ls-files -u)" ]]; then
  echo "Unresolved merge entries found" >&2
  exit 1
fi

echo "Quality gate passed"
