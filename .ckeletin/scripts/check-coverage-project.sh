#!/bin/bash
# Check if project coverage meets the minimum threshold.
#
# The profile is produced by `task test`; this checker only validates and
# grades that profile. It must not produce a second test run.
#
# Excludes from coverage calculation:
# - _tui.go files (TUI code requires interactive testing)
# - /demo/ directories (demo code is for documentation)
# - internal/check/executor.go and internal/check/summary.go (TUI helpers)

set -eo pipefail

COVERAGE_FILE="${COVERAGE_FILE:-coverage.txt}"
# This was 85.0 when a second test run counted only each package's own tests.
# This profile also counts code tested from other packages, which measured 0.6
# points higher on the same commit, so the minimum rose by the same amount.
MIN_COVERAGE="${MIN_COVERAGE:-85.6}"

fail_profile() {
    echo "❌ Coverage profile is missing, empty, or unparsable: $COVERAGE_FILE"
    echo "   Run 'task test' first to generate a valid coverage profile"
    exit 1
}

if [ ! -f "$COVERAGE_FILE" ] || [ ! -s "$COVERAGE_FILE" ]; then
    fail_profile
fi

if ! awk -v min="$MIN_COVERAGE" 'BEGIN { exit !(min ~ /^[0-9]+([.][0-9]+)?$/) }'; then
    echo "❌ MIN_COVERAGE must be a percentage"
    exit 1
fi

# A profile from an earlier run can omit new code and make the gate pass, so
# refuse one older than any Go file. This compares file times only.
if ! go_files=$(git ls-files -co --exclude-standard -- '*.go' 2>/dev/null); then
    echo "❌ Cannot inspect tracked and untracked Go files for profile freshness"
    echo "   Run 'task test' first from a Git worktree"
    exit 1
fi
while IFS= read -r go_file; do
    [ -n "$go_file" ] || continue
    [ -f "$go_file" ] || continue
    if [ "$go_file" -nt "$COVERAGE_FILE" ]; then
        echo "❌ Coverage profile is older than the code it grades"
        echo "   profile: $COVERAGE_FILE"
        echo "   newer:   $go_file"
        echo ""
        echo "   Run 'task test' first to regenerate coverage.txt"
        exit 1
    fi
done <<EOF
$go_files
EOF

# Go coverage format is:
#   file:start.line,end.line numStatements numHits
# With -coverpkg, the same block may occur more than once. Keep the maximum
# hit count for each block, then calculate the percentage in this one awk pass.
set +e
coverage_output=$(awk -v min="$MIN_COVERAGE" '
    NR == 1 {
        if ($0 !~ /^mode: (set|count|atomic)$/) {
            invalid = 1
        }
        next
    }

    NF != 3 || $1 !~ /^[^:]+:[0-9]+\.[0-9]+,[0-9]+\.[0-9]+$/ || \
        $2 !~ /^[0-9]+$/ || $3 !~ /^[0-9]+$/ {
        invalid = 1
        next
    }

    {
        file = $1
        sub(/:[0-9]+\.[0-9]+,[0-9]+\.[0-9]+$/, "", file)
        # Keep the exclusions aligned with the coverage gate documentation.
        if (file ~ /_tui\.go$/ || file ~ /\/demo\// ||
            file ~ /internal\/check\/(executor|summary)\.go$/) {
            next
        }
        key = $1 SUBSEP $2
        if (key in block_hits) {
            if ($3 > block_hits[key]) {
                block_hits[key] = $3
            }
        } else {
            block_hits[key] = $3
        }
        block_statements[key] = $2
    }

    END {
        if (invalid) {
            print "invalid coverage profile" > "/dev/stderr"
            exit 1
        }
        for (key in block_statements) {
            total += block_statements[key]
            if (block_hits[key] > 0) {
                covered += block_statements[key]
            }
        }
        if (total == 0) {
            print "coverage profile has zero statements" > "/dev/stderr"
            exit 1
        }

        coverage = 100 * covered / total
        printf "📊 Project Coverage: %.1f%% (%d/%d statements)\n", coverage, covered, total
        printf "🎯 Minimum Required: %s%%\n", min
        if (100 * covered >= min * total) {
            print "✅ Coverage check passed!"
        } else {
            print "❌ Coverage check failed!"
            printf "   Need %.2f%% more coverage to reach %s%%\n", min - coverage, min
            exit 2
        }
    }
' "$COVERAGE_FILE" 2>&1)
awk_status=$?
set -e

if [ -n "$coverage_output" ]; then
    printf '%s\n' "$coverage_output"
fi

case "$awk_status" in
    0) ;;
    2) exit 1 ;; # a good profile with too little coverage; already reported
    *) fail_profile ;;
esac
