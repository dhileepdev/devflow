#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

cd "$ROOT"

VERSION="${1:-v0.1.0-alpha.1}"

if [[ ! "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.-]+)?$ ]]; then
  echo "Invalid release version" >&2
  exit 2
fi

DIST="$ROOT/dist/$VERSION"

for tool in govulncheck syft grype
do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "Required security tool missing: $tool" >&2
    exit 2
  fi
done

if [[ ! -d "$DIST" ]]; then
  echo "Release artifacts missing" >&2
  exit 2
fi

mkdir -p "$DIST/security"

echo "Running Go vulnerability analysis"

govulncheck ./... \
  > "$DIST/security/govulncheck.txt"

echo "Generating release SBOMs"

WORK="$(mktemp -d)"

trap 'rm -rf "$WORK"' EXIT

for archive in "$DIST"/*.tar.gz
do
  name="$(basename "$archive" .tar.gz)"
  stage="$WORK/$name"

  mkdir -p "$stage"

  tar -xzf "$archive" -C "$stage"

  syft "dir:$stage" \
    -o "cyclonedx-json=$DIST/security/$name.sbom.json"

  grype "sbom:$DIST/security/$name.sbom.json" \
    --fail-on high \
    -o json \
    > "$DIST/security/$name.grype.json"

  echo "Scanned: $name"
done

echo "Security verification passed"
