#!/usr/bin/env bash
set -euo pipefail
since=${1:-2026-12-02T15:25:18Z}
for base in main feat/modular-monolith; do
  gh pr list --state merged --base "$base" --search "merged:>$since" --limit 1000 --json number,files
done | jq -s --argjson n 1411 '
  def keep: select(test("^docs/|\\.md$|^internal/store/ccdb/|/sqlc/|^web/src/wire/") | not);
  def base5: if test("^internal/(plan|loop|store|web|adapter)/") then capture("^internal/(?<t>[a-z]+)/").t else empty end;
  def svc: if test("^internal/services/[^/]+/") then capture("^(?<t>internal/services/[^/]+)/").t else base5 end;
  [.[][] | select(.number != $n) | {number, f: [.files[].path | keep]}] as $all
  | [$all[] | select(.f != [])
     | {number, b: ([.f[] | base5] | unique | length), s: ([.f[] | svc] | unique | length)}] as $p
  | {prs: ($p | length),
     excluded_docs_or_generated_only: [$all[] | select(.f == []) | .number],
     baseline: {three_plus: ($p | map(select(.b >= 3)) | length), all_five: ($p | map(select(.b == 5)) | length)},
     with_services: {three_plus: ($p | map(select(.s >= 3)) | length), five_plus: ($p | map(select(.s >= 5)) | length)}}'
