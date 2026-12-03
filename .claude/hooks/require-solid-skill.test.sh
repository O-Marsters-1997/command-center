#!/usr/bin/env bash
set -u
HOOK="$(cd "$(dirname "$0")" && pwd)/require-solid-skill.sh"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
fails=0

skill_call() { printf '{"message":{"role":"assistant","content":[{"type":"tool_use","name":"Skill","input":{"skill":"%s"}}]}}\n' "$1"; }
slash_cmd() { printf '{"message":{"role":"user","content":"<command-name>/%s</command-name>"}}\n' "$1"; }

: >"$TMP/none.jsonl"
printf '{"message":{"role":"user","content":"remember solid-app"}}\n' >"$TMP/mention.jsonl"
skill_call solid-app >"$TMP/loaded.jsonl"
slash_cmd solid-app >"$TMP/slash.jsonl"
skill_call go-idiomatic >"$TMP/other.jsonl"
mkdir -p "$TMP/parent/subagents"
skill_call solid-app >"$TMP/parent.jsonl"
: >"$TMP/parent/subagents/agent-bare.jsonl"
skill_call solid-app >"$TMP/parent/subagents/agent-loaded.jsonl"

payload() {
	jq -nc --arg f "$1" --arg t "$2" --arg a "${3:-}" \
		'{tool_name: "Edit", tool_input: {file_path: $f}, transcript_path: $t} + (if $a == "" then {} else {agent_id: $a} end)'
}

check() {
	local name=$1 want=$2 input=$3
	shift 3
	local err code
	err=$(env "$@" "$HOOK" <<<"$input" 2>&1 >/dev/null)
	code=$?
	if [ "$code" != "$want" ]; then
		printf 'FAIL %s: exit %s, want %s\n%s\n' "$name" "$code" "$want" "$err"
		fails=$((fails + 1))
	fi
}

SRC=/repo/apps/web/src/board.tsx
check "fresh session refused" 2 "$(payload $SRC "$TMP/none.jsonl")"
check "mention does not count" 2 "$(payload $SRC "$TMP/mention.jsonl")"
check "other skill does not count" 2 "$(payload $SRC "$TMP/other.jsonl")"
check "skill call allows" 0 "$(payload $SRC "$TMP/loaded.jsonl")"
check "slash command allows" 0 "$(payload $SRC "$TMP/slash.jsonl")"
check "pure ts under apps/web/src refused" 2 "$(payload /repo/apps/web/src/keys.ts "$TMP/none.jsonl")"
check "outside the app roots allowed" 0 "$(payload /repo/internal/web/x.go "$TMP/none.jsonl")"
check "app.css allowed" 0 "$(payload /repo/packages/ui/app.css "$TMP/none.jsonl")"
check "opt-out" 0 "$(payload $SRC "$TMP/none.jsonl")" CC_SOLID_SKILL_OFF=1
check "subagent without load refused" 2 "$(payload $SRC "$TMP/parent.jsonl" bare)"
check "subagent with load allowed" 0 "$(payload $SRC "$TMP/parent.jsonl" loaded)"
check "unreadable transcript allowed" 0 "$(payload $SRC "$TMP/missing.jsonl")"

[ "$fails" = 0 ] && echo ok
exit "$fails"
