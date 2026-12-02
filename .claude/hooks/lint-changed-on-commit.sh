#!/usr/bin/env bash
command -v jq >/dev/null || exit 0
[ "${CC_LINT_COMMIT_OFF:-}" = 1 ] && exit 0

CMD=$(jq -r '.tool_input.command // empty')
grep -Eq '(^|[;&|[:space:]])git[[:space:]]([^;&|]*[[:space:]])?commit([[:space:]]|$)' <<<"$CMD" || exit 0

cd "${CLAUDE_PROJECT_DIR:-.}" || exit 0
if ! OUT=$(just lint-changed 2>&1); then
	printf 'just lint-changed failed; fix before committing (CC_LINT_COMMIT_OFF=1 skips this check):\n%s\n' "$OUT" >&2
	exit 2
fi
