#!/usr/bin/env bash
set -u
HOOK="$(cd "$(dirname "$0")" && pwd)/lint-changed-on-commit.sh"
STUB=$(mktemp -d)
trap 'rm -rf "$STUB"' EXIT
printf '#!/bin/sh\necho "stub lint failure" >&2\nexit 1\n' >"$STUB/just"
chmod +x "$STUB/just"

fail=0
check() {
	local want=$1 cmd=$2 got
	jq -n --arg c "$cmd" '{tool_input:{command:$c}}' | PATH="$STUB:$PATH" CLAUDE_PROJECT_DIR="$STUB" "$HOOK" 2>/dev/null
	got=$?
	if [ "$got" != "$want" ]; then
		echo "FAIL: '$cmd' exit $got, want $want"
		fail=1
	fi
}

check 2 'git commit -m x'
check 2 'git add . && git commit -m x'
check 2 'git -C /some/dir commit -m x'
check 0 'git commit-tree HEAD^{tree}'
check 0 'git status'
check 0 'ls'
jq -n '{tool_input:{command:"git commit -m x"}}' | CC_LINT_COMMIT_OFF=1 PATH="$STUB:$PATH" "$HOOK" 2>/dev/null || {
	echo "FAIL: opt-out ignored"
	fail=1
}
exit $fail
