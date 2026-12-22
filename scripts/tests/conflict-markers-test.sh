#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

CHECKER="$SCRIPT_DIR/../checks/conflict-markers.sh"

TEST_ROOT="$(mktemp -d)"

trap 'rm -rf "$TEST_ROOT"' EXIT

passed=0
failed=0

assert_exit() {
    local expected="$1"
    local description="$2"

    shift 2

    local actual=0

    "$@" > "$TEST_ROOT/output.log" 2>&1 \
        || actual=$?

    if [ "$actual" -eq "$expected" ]; then
        printf 'PASS: %s\n' "$description"
        passed=$((passed + 1))
    else
        printf 'FAIL: %s\n' "$description"
        printf '  Expected: %s\n' "$expected"
        printf '  Actual: %s\n' "$actual"

        cat "$TEST_ROOT/output.log"

        failed=$((failed + 1))
    fi
}

mkdir "$TEST_ROOT/repo"

cd "$TEST_ROOT/repo"

git init -q

git config user.name "DevFlow Test"
git config user.email "test@example.invalid"
git config commit.gpgsign false
git config core.hooksPath /dev/null

printf 'initial content\n' > app.txt

git add app.txt

git commit -qm "initial fixture"

assert_exit 0 \
    "clean staging area" \
    bash "$CHECKER"

printf 'normal change\n' >> app.txt

git add app.txt

assert_exit 0 \
    "normal staged content" \
    bash "$CHECKER"

git reset -q HEAD -- app.txt
git checkout -- app.txt

printf '%s\n' \
    '<<<<<<< HEAD' \
    'first version' \
    '=======' \
    'second version' \
    '>>>>>>> feature' \
    > app.txt

git add app.txt

assert_exit 1 \
    "standard merge conflict" \
    bash "$CHECKER"

git reset -q HEAD -- app.txt
git checkout -- app.txt

printf '%s\n' \
    '||||||| base' \
    > app.txt

git add app.txt

assert_exit 1 \
    "diff3 conflict marker" \
    bash "$CHECKER"

git reset -q HEAD -- app.txt
git checkout -- app.txt

printf '%s\n' \
    '<<<<<< short marker' \
    > app.txt

git add app.txt

assert_exit 0 \
    "short marker is not a conflict" \
    bash "$CHECKER"

git reset -q HEAD -- app.txt
git checkout -- app.txt

printf '%s\n' \
    '<<<<<<< HEAD' \
    > app.txt

assert_exit 0 \
    "unstaged changes ignored" \
    bash "$CHECKER"

git checkout -- app.txt

mkdir "$TEST_ROOT/outside"

cd "$TEST_ROOT/outside"

assert_exit 2 \
    "execution outside repository" \
    bash "$CHECKER"

printf '\nPassed: %s\nFailed: %s\n' \
    "$passed" "$failed"

if [ "$failed" -ne 0 ]; then
    exit 1
fi
