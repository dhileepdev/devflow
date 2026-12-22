#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

VERSION="${1:-v0.1.0-alpha.1}"

if [[ ! "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.-]+)?$ ]]; then
  echo "Invalid release version" >&2
  exit 2
fi

DIST="$ROOT/dist/$VERSION"

cd "$DIST"

shasum -a 256 -c SHA256SUMS

for target in \
  linux_amd64 \
  linux_arm64 \
  darwin_amd64 \
  darwin_arm64
do
  archive="shipguard_${VERSION}_${target}.tar.gz"

  if [[ ! -s "$archive" ]]; then
    echo "Missing archive: $archive" >&2
    exit 1
  fi

  tar -tzf "$archive" | grep -x './shipguard' >/dev/null

  echo "Verified: $archive"
done

echo "Release archive verification passed"
