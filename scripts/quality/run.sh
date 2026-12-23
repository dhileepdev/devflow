#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"

cd "$ROOT"

umask 077

if ! command -v python3 >/dev/null 2>&1; then
    echo "ERROR: Python 3 is required" >&2
    exit 2
fi

python3 -c \
    'import sys; sys.exit(0 if sys.version_info >= (3, 10) else 1)' \
    || {
        echo "ERROR: Python 3.10+ required" >&2
        exit 2
    }

exec python3 scripts/quality/runner.py
