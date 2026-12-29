#!/bin/bash
# Claude Code Stop hook: runs the linter and the race tests when Claude ends a turn.
#
# Exit codes: 0 lets Claude stop; 2 sends it back to work with stderr as the reason.
# Any other code means "the hook itself is broken" and lets Claude stop, so failed
# checks must end in exactly 2 (go test exits with 1).

max_attempts=3 # times Claude is sent back per turn before the hook gives up

input=$(cat)
field() { jq -r "$1 // empty" <<<"$input"; }

# Plan mode is read-only: Claude could not fix anything.
[ "$(field .permission_mode)" = plan ] && exit 0

cd "$CLAUDE_PROJECT_DIR" || exit 1

# The counter restarts with every turn; stop_hook_active is true only when Claude
# is already continuing because of a Stop hook.
counter="${TMPDIR:-/tmp}/bybit-hirokisan-client-on-stop-$(field .session_id)"
attempts=0
[ "$(field .stop_hook_active)" = true ] && attempts=$(cat "$counter" 2>/dev/null || echo 0)

failed=()
report=""

# Lines that say nothing about a failure: passed packages and the log of the test
# WebSocket server, which is long enough to push the real errors out of the tail.
noise='^ok[[:space:]]|\[no test files\]|^[0-9/]+ [0-9:]+ read: websocket: close '

# check NAME COMMAND...: runs the command and keeps the tail of its output on failure.
check() {
  local name=$1 output
  shift
  output=$("$@" 2>&1) && return
  failed+=("$name")
  report+="=== $name failed: $*"$'\n'
  report+=$(grep -Ev "$noise" <<<"$output" | tail -n 80 | tail -c 8000)$'\n\n'
}

# Not "make lint": it takes no flags. Serial runners: wait for a linter started by
# another session instead of failing. The linter also compiles the integration tests
# (build-tags in .golangci.yml), which go test skips: they need a key and place demo orders.
check lint golangci-lint run --allow-serial-runners
check tests env GORACE=atexit_sleep_ms=0 go test -race ./...

if [ ${#failed[@]} -eq 0 ]; then
  rm -f "$counter"
  exit 0
fi

if [ "$attempts" -ge "$max_attempts" ]; then
  rm -f "$counter"
  jq -n --arg checks "${failed[*]}" --arg n "$max_attempts" \
    '{systemMessage: "Stop hook gave up after \($n) attempts, still failing: \($checks)"}'
  exit 0
fi

echo $((attempts + 1)) >"$counter"
{
  printf '%s' "$report"
  echo "Fix the failures your changes caused. If a failure is not related to your changes,"
  echo "leave that code alone and tell the user what fails."
} >&2
echo "Checks failed: ${failed[*]}"
exit 2
