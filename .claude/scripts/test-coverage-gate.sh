#!/bin/bash
# Tests for the two coverage checks in .ckeletin/scripts. They live here, and not
# beside those scripts, so a framework update that brings the old checker back
# fails `task check` instead of silently running every test twice again (#527).
#
# These use throwaway Git repositories and tiny profiles so the real checker is
# exercised without running VaultMind's test suite. Keep this script Bash 3.2
# compatible: it runs on the same macOS machines as the framework.

set -euo pipefail

# A git hook exports GIT_DIR and friends. Without this, the git commands below
# would act on the real repository instead of the throwaway ones.
# shellcheck disable=SC2046
unset $(git rev-parse --local-env-vars)
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_SCRIPT="${PROJECT_SCRIPT:-${SCRIPT_DIR}/../../.ckeletin/scripts/check-coverage-project.sh}"
PATCH_SCRIPT="${PATCH_SCRIPT:-${SCRIPT_DIR}/../../.ckeletin/scripts/check-coverage-patch.sh}"
ORIGINAL_PATH="$PATH"
ROOT="$(mktemp -d "${TMPDIR:-/tmp}/vaultmind-coverage-test.XXXXXX")"
trap 'rm -rf "$ROOT"' EXIT

XDG_DATA_HOME="$ROOT/xdg-data"
XDG_STATE_HOME="$ROOT/xdg-state"
mkdir -p "$XDG_DATA_HOME" "$XDG_STATE_HOME"
export XDG_DATA_HOME XDG_STATE_HOME

FAKE_BIN="$ROOT/fake-bin"
mkdir "$FAKE_BIN"
printf '#!/bin/sh\necho "fake go must not run" >&2\nexit 99\n' > "$FAKE_BIN/go"
chmod +x "$FAKE_BIN/go"

failures=0

fail() {
    printf 'FAIL: %b\n' "$1" >&2
    failures=$((failures + 1))
}

contains() {
    case "$1" in
        *"$2"*) return 0 ;;
        *) return 1 ;;
    esac
}

expect_project() {
    local name="$1"
    local want_status="$2"
    local repo="$3"
    local profile="$4"
    local minimum="${5:-}"
    local output
    local status
    shift 5

    set +e
    if [ -n "$minimum" ]; then
        output=$(cd "$repo" && env COVERAGE_FILE="$profile" MIN_COVERAGE="$minimum" PATH="$FAKE_BIN:$ORIGINAL_PATH" bash "$PROJECT_SCRIPT" 2>&1)
    else
        output=$(cd "$repo" && env COVERAGE_FILE="$profile" PATH="$FAKE_BIN:$ORIGINAL_PATH" bash "$PROJECT_SCRIPT" 2>&1)
    fi
    status=$?
    set -e

    if [ "$status" -ne "$want_status" ]; then
        fail "$name: exit $status, want $want_status\n$output"
        return
    fi

    for expected in "$@"; do
        if ! contains "$output" "$expected"; then
            fail "$name: output lacks '$expected'\n$output"
            return
        fi
    done
    echo "ok: $name"
}

new_repo() {
    repo="$ROOT/$1"
    mkdir -p "$repo"
    (
        cd "$repo"
        git init -q
        git config user.email test@example.invalid
        git config user.name coverage-test
        printf 'package fixture\n\nfunc covered() {}\n' > tracked.go
        git add tracked.go
        git commit -qm initial
    )
    printf '%s\n' "$repo"
}

profile_for() {
    repo="$1"
    profile="$repo/coverage.txt"
    shift
    {
        printf 'mode: atomic\n'
        for line in "$@"; do
            printf '%s\n' "$line"
        done
    } > "$profile"
    printf '%s\n' "$profile"
}

project="$(new_repo project)"
profile="$(profile_for "$project" \
    'example/tracked.go:1.0,1.1 1 0' \
    'example/tracked.go:1.0,1.1 1 1' \
    'example/tracked.go:2.0,2.1 1 0')"
expect_project "duplicate blocks keep the best hit" 0 "$project" "$profile" "50.0" "Project Coverage: 50.0%"

profile="$(profile_for "$project" \
    'example/tracked.go:1.0,1.1 1 1' \
    'example/view_tui.go:1.0,1.1 1 0' \
    'example/demo/demo.go:1.0,1.1 1 0' \
    'example/internal/check/executor.go:1.0,1.1 1 0' \
    'example/internal/check/summary.go:1.0,1.1 1 0')"
expect_project "coverage exclusions are preserved" 0 "$project" "$profile" "100.0" "Project Coverage: 100.0%"

profile="$ROOT/threshold.txt"
{
    printf 'mode: atomic\n'
    i=1
    while [ "$i" -le 125 ]; do
        if [ "$i" -le 107 ]; then hits=1; else hits=0; fi
        printf 'example/tracked.go:%s.0,%s.1 1 %s\n' "$i" "$i" "$hits"
        i=$((i + 1))
    done
} > "$profile"
expect_project "coverage at 85.6 passes the default" 0 "$project" "$profile" "" "Minimum Required: 85.6%"

{
    printf 'mode: atomic\n'
    i=1
    while [ "$i" -le 125 ]; do
        if [ "$i" -le 106 ]; then hits=1; else hits=0; fi
        printf 'example/tracked.go:%s.0,%s.1 1 %s\n' "$i" "$i" "$hits"
        i=$((i + 1))
    done
} > "$profile"
expect_project "coverage just below 85.6 fails" 1 "$project" "$profile" "" "Minimum Required: 85.6%"
low_output=$(cd "$project" && COVERAGE_FILE="$profile" bash "$PROJECT_SCRIPT" 2>&1) || true
if contains "$low_output" "unparsable"; then
    fail "low coverage must not be reported as a broken profile"
else
    echo "ok: low coverage is not reported as a broken profile"
fi

missing="$ROOT/missing.txt"
expect_project "missing profile is refused" 1 "$project" "$missing" "" "Run 'task test' first"
: > "$profile"
expect_project "empty profile is refused" 1 "$project" "$profile" "" "Run 'task test' first"
printf 'not a coverage profile\n' > "$profile"
expect_project "garbage profile is refused" 1 "$project" "$profile" "" "Run 'task test' first"
printf 'mode: atomic\nexample/tracked.go:1.0,1.1 0 0\n' > "$profile"
expect_project "zero-statement profile is refused" 1 "$project" "$profile" "" "Run 'task test' first"

printf 'mode: atomic\nexample/tracked.go:1.0,1.1 1 1\n' > "$profile"
printf 'package ignored\n' > "$project/ignored.go"
printf 'ignored.go\n' >> "$project/.gitignore"
touch "$project/ignored.go"
expect_project "ignored Go files do not make a fresh profile stale" 0 "$project" "$profile" "" "Coverage check passed"

printf 'package untracked\n' > "$project/untracked.go"
touch -t 200001010000 "$profile"
expect_project "tracked or untracked newer Go code refuses a stale profile" 1 "$project" "$profile" "" "older than the code" "Run 'task test' first"

if grep -Eq 'go[[:space:]]+test([[:space:]]|$)' "$PROJECT_SCRIPT"; then
    fail "project checker must not run go test"
else
    echo "ok: project checker has no go test fallback"
fi

# `task check` runs the tests only through ckeletin:check. If a framework update
# drops this step, no test would run there at all.
if awk '/^  check:$/{on=1;next} /^  [a-z]/{on=0} on' "${SCRIPT_DIR}/../../.ckeletin/Taskfile.yml" \
    | grep -q '^      - task: test:coverage:project$'; then
    echo "ok: ckeletin:check still runs the tests and the coverage gate"
else
    fail "ckeletin:check no longer runs test:coverage:project, so task check runs no tests"
fi

# Exercise the BASE_BRANCH value used by Taskfile.yml: an old local main would
# include the already-graded upstream line, while origin/main grades only the
# new uncovered line.
patch_repo="$ROOT/patch-repo"
mkdir -p "$patch_repo"
(
    cd "$patch_repo"
    git init -q
    git config user.email test@example.invalid
    git config user.name coverage-test
    git branch -M main
    printf 'package fixture\n\nfunc covered() {\n\t_ = 1\n}\n' > tracked.go
    git add tracked.go && git commit -qm old-main
    git checkout -qb upstream
    printf 'package fixture\n\nfunc covered() {\n\t_ = 1\n\t_ = 2\n}\n' > tracked.go
    git add tracked.go && git commit -qm origin-main
    git update-ref refs/remotes/origin/main HEAD
    git checkout -qb feature
    printf 'package fixture\n\nfunc covered() {\n\t_ = 1\n\t_ = 2\n\t_ = 3\n}\n' > tracked.go
    git add tracked.go && git commit -qm new-line
    printf 'mode: atomic\nexample/tracked.go:4.0,4.1 1 1\nexample/tracked.go:5.0,5.1 1 1\nexample/tracked.go:6.0,6.1 1 0\n' > coverage.txt
)
set +e
patch_output=$(cd "$patch_repo" && COVERAGE_FILE=coverage.txt BASE_BRANCH=origin/main MIN_PATCH_COVERAGE=80.0 PATH="$FAKE_BIN:$ORIGINAL_PATH" bash "$PATCH_SCRIPT" 2>&1)
patch_status=$?
set -e
if [ "$patch_status" -eq 1 ] && contains "$patch_output" "0/1 changed lines"; then
    echo "ok: BASE_BRANCH=origin/main grades only the new uncovered line"
else
    fail "BASE_BRANCH=origin/main did not reject the uncovered new line\n$patch_output"
fi

# A shallow clone can have both commits and no shared one.
(cd "$patch_repo" && git checkout -q --orphan unrelated && git commit -qm unrelated)
set +e
patch_output=$(cd "$patch_repo" && COVERAGE_FILE=coverage.txt BASE_BRANCH=origin/main bash "$PATCH_SCRIPT" 2>&1)
patch_status=$?
set -e
if [ "$patch_status" -eq 1 ] && contains "$patch_output" "share no commit"; then
    echo "ok: no shared commit fails instead of skipping the patch check"
else
    fail "a branch without a shared commit must not pass\n$patch_output"
fi

if [ "$failures" -gt 0 ]; then
    echo "$failures case(s) failed" >&2
    exit 1
fi
echo "all coverage checker cases passed"
