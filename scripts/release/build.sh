#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

VERSION="${1:-v0.1.0-alpha.1}"

if [[ ! "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.-]+)?$ ]]; then
  echo "Invalid release version" >&2
  exit 2
fi

if [[ -n "$(git status --porcelain)" ]]; then
  echo "Release requires a clean working tree" >&2
  exit 2
fi

COMMIT="$(git rev-parse HEAD)"
BUILD_DATE="$(git show -s --format=%cI HEAD)"
MODULE="$(go list -m)"

DIST="$ROOT/dist/$VERSION"

if [[ -e "$DIST" ]]; then
  echo "Release output already exists: $DIST" >&2
  exit 2
fi

mkdir -p "$DIST"

WORK="$(mktemp -d)"

trap 'rm -rf "$WORK"' EXIT

LDFLAGS="-s -w"
LDFLAGS="$LDFLAGS -X $MODULE/internal/platform/buildinfo.Version=$VERSION"
LDFLAGS="$LDFLAGS -X $MODULE/internal/platform/buildinfo.Commit=$COMMIT"
LDFLAGS="$LDFLAGS -X $MODULE/internal/platform/buildinfo.BuildDate=$BUILD_DATE"

build_target() {
  local target_os="$1"
  local target_arch="$2"

  local name="shipguard_${VERSION}_${target_os}_${target_arch}"
  local stage="$WORK/$name"

  mkdir -p "$stage"

  echo "Building $target_os/$target_arch"

  CGO_ENABLED=0 \
  GOOS="$target_os" \
  GOARCH="$target_arch" \
    go build \
      -mod=readonly \
      -trimpath \
      -buildvcs=true \
      -ldflags="$LDFLAGS" \
      -o "$stage/shipguard" \
      ./cmd/shipguard

  cp README.md "$stage/"

  if [[ -f LICENSE ]]; then
    cp LICENSE "$stage/"
  fi

  if [[ -f docs/RELEASE_LIMITATIONS.md ]]; then
    cp docs/RELEASE_LIMITATIONS.md "$stage/"
  fi

  tar -czf "$DIST/$name.tar.gz" \
    -C "$stage" .
}

go mod verify

build_target linux amd64
build_target linux arm64
build_target darwin amd64
build_target darwin arm64

(
  cd "$DIST"
  shasum -a 256 ./*.tar.gz > SHA256SUMS
)

printf '%s\n' "$COMMIT" > "$DIST/COMMIT"
printf '%s\n' "$VERSION" > "$DIST/VERSION"

echo "Release candidate generated:"
echo "$DIST"
