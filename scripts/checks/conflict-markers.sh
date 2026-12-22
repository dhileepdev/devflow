#!/usr/bin/env bash

set -euo pipefail

if ! git rev-parse --is-inside-work-tree \
    >/dev/null 2>&1; then
    printf '%s\n' \
        "ERROR: not inside a Git repository" >&2
    exit 2
fi

patch_file="$(mktemp)" || exit 2

trap 'rm -f "$patch_file"' EXIT

if ! git --no-pager diff \
    --cached \
    --no-ext-diff \
    --no-textconv \
    --no-color \
    --unified=0 \
    -- > "$patch_file"; then

    printf '%s\n' \
        "ERROR: unable to inspect staged changes" >&2
    exit 2
fi

result=0

LC_ALL=C awk '
    /^diff --git / {
        file = $0
        in_hunk = 0
        next
    }

    /^@@ / {
        in_hunk = 1
        next
    }

    in_hunk && /^\+/ {
        line = substr($0, 2)

        start_marker = (line ~ /^<<<<<<<+([[:space:]]|$)/)
        separator = (line ~ /^=======+[[:space:]]*$/)
        end_marker = (line ~ /^>>>>>>>+([[:space:]]|$)/)
        base_marker = (line ~ /^[|][|][|][|][|][|][|]+([[:space:]]|$)/)

        if (start_marker || separator || end_marker || base_marker) {
            print file
            print "  Possible conflict marker detected"
            found = 1
        }
    }

    END {
        if (found) {
            exit 10
        }
    }
' "$patch_file" || result=$?

case "$result" in
    0)
        printf '%s\n' \
            "PASS: no staged conflict markers"
        ;;
    10)
        printf '%s\n' \
            "FAIL: possible staged conflict markers" >&2
        exit 1
        ;;
    *)
        printf '%s\n' \
            "ERROR: conflict-marker inspection failed" >&2
        exit 2
        ;;
esac
