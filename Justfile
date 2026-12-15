default:
    @just --list

build: assets
    moon run cc:build

wire:
    moon run cc:wire-lint

log_view := "{ command -v hl >/dev/null && hl -P || cat; }"

run *args: assets
    set -o pipefail; go run ./cmd/ccx serve {{args}} 2>&1 | {{log_view}}

install:
    #!/usr/bin/env bash
    set -euo pipefail
    src=$(mktemp -d)
    trap 'git worktree remove --force "$src/cc" 2>/dev/null; rm -rf "$src"' EXIT
    git fetch origin main
    git worktree add --detach "$src/cc" origin/main
    (cd "$src/cc" && bun install --frozen-lockfile && just assets && go build -o "$src/ccx" ./cmd/ccx)
    mkdir -p ~/.local/bin
    rm -f ~/.local/bin/ccx
    cp "$src/ccx" ~/.local/bin/ccx
    if ~/.local/bin/ccx service installed; then ~/.local/bin/ccx service restart; fi

# Start the Postgres the app and the tests connect to.
up:
    docker compose up -d --wait

down:
    docker compose down

test-db-down:
    docker rm -f cc-cctest-v1

db_url := env_var_or_default("CC_DATABASE_URL", "postgres://cc:cc@localhost:5432/cc?sslmode=disable")
goose := "go run github.com/pressly/goose/v3/cmd/goose@v3.27.3 -dir apps/server/internal/db/migrations postgres"

migrate-status:
    {{goose}} "{{db_url}}" status

migrate-up:
    {{goose}} "{{db_url}}" up

migrate-create name:
    go run github.com/pressly/goose/v3/cmd/goose@v3.27.3 -dir apps/server/internal/db/migrations create {{name}} sql

# There is no goose Down for 0001_init.sql, so a hard reset drops the volume and replays Up.
migrate-reset:
    docker compose down -v
    just up
    just migrate-up

test:
    moon run cc:test web:test ui:test

test-e2e:
    moon run e2e:test

test-e2e-browser:
    moon run e2e-browser:test

golangci_version := trim(read(".golangci-version"))

lint:
    moon run cc:lint

lint-changed base="":
    #!/usr/bin/env bash
    set -euo pipefail
    ! grep -nE '^[[:space:]]*exec[[:space:]]+sleep([[:space:]]|$)' e2e/tests/*.txtar
    want="{{golangci_version}}"
    have="v$(golangci-lint version --short)"
    if [ "${have%.*}" != "${want%.*}" ]; then
        echo "error: golangci-lint $have does not match .golangci-version $want" >&2
        exit 1
    fi
    base="{{base}}"
    [ -n "$base" ] || base=$(git rev-parse --abbrev-ref --symbolic-full-name '@{upstream}' 2>/dev/null || echo origin/main)
    from=$(git merge-base "$base" HEAD)
    pkgs=$({
        git diff --name-only --diff-filter=d "$from"
        git ls-files --others --exclude-standard
    } | grep '\.go$' | xargs -n1 dirname | sort -u | sed 's|^|./|' || true)
    [ -n "$pkgs" ] || exit 0
    golangci-lint run --allow-parallel-runners --new-from-rev="$from" $pkgs

fmt:
    go fmt ./...

tidy:
    go mod tidy

assets:
    moon run cc:assets

# Regenerate every service's committed sqlc package from its queries and the schema.
sqlc:
    moon run cc:sqlc

clean:
    rm -rf bin

check-conflicts:
    #!/usr/bin/env bash
    branch=$(git rev-parse --abbrev-ref HEAD)
    if [ "$branch" = "main" ]; then exit 0; fi
    if ! git fetch -q origin main; then
        echo "error: could not fetch origin main" >&2
        exit 1
    fi
    out=$(git merge-tree --write-tree --name-only origin/main HEAD)
    status=$?
    if [ "$status" -eq 0 ]; then exit 0; fi
    if [ "$status" -ne 1 ]; then exit "$status"; fi
    echo "error: branch has conflicts with origin/main:" >&2
    echo "$out" | tail -n +2 | awk '/^$/{exit} {print}' >&2
    exit 1

ci:
    just check-conflicts
    just build
    moon run cc:lint cc:test web:test web:lint ui:test ui:lint e2e:test e2e-browser:typecheck e2e-browser:test

web-dev:
    bun install --frozen-lockfile && cd apps/web && bun scripts/web-dev.ts

storybook:
    bun install --frozen-lockfile && cd packages/ui && bun scripts/storybook.ts

storybook-test:
    moon run ui:storybook-test

route-check route="/":
    cd apps/web && bun scripts/route-check.ts {{route}}

parity-check pair="":
    parity check {{ if pair == "" { "" } else { "--pair " + pair } }}

parity-walk base *args:
    cd apps/web && bun scripts/parity-walk.ts {{base}} {{args}}

parity-shots:
    parity shots

parity-serve: assets
    go run -tags=demo ./cmd/ccx demo --seed 1 --warm 8m --port 7790

parity-direction:
    parity direction

parity-tokens:
    parity tokens

preview-capture:
    cd apps/web && bun scripts/preview-capture.ts

prototype_source := env("CC_PROTOTYPE_SOURCE", home_directory() / "Documents/coding/designs/command-center")

prototype-link:
    #!/usr/bin/env bash
    set -euo pipefail
    src="{{prototype_source}}"
    if [ ! -d "$src" ]; then
        echo "prototype-link: $src is missing; set CC_PROTOTYPE_SOURCE" >&2
        exit 1
    fi
    if [ -e design/prototype ] && [ ! -L design/prototype ]; then
        echo "prototype-link: design/prototype is a real path, not a link; move it aside" >&2
        exit 1
    fi
    ln -sfn "$src" design/prototype
    echo "design/prototype -> $src"

prototype-diff *args: _prototype-clean
    git -C design/prototype --no-pager log --oneline "$(cat design/prototype-ref)..HEAD" -- .
    git -C design/prototype --no-pager diff {{args}} "$(cat design/prototype-ref)" HEAD -- .

prototype-done: _prototype-clean
    git -C design/prototype rev-parse HEAD > design/prototype-ref
    @echo "design/prototype-ref -> $(cat design/prototype-ref)"

prototype-capture:
    cd apps/web && bun scripts/prototype-capture.ts

_prototype-clean:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ ! -L design/prototype ]; then
        echo "design/prototype is not linked; run just prototype-link" >&2
        exit 1
    fi
    if [ -n "$(git -C design/prototype status --porcelain -- .)" ]; then
        echo "the prototype has uncommitted changes; commit them in $(readlink design/prototype) first" >&2
        exit 1
    fi

tokens:
    cd packages/ui && bun scripts/tokens.ts

tokens-check:
    cd packages/ui && bun scripts/tokens.ts --check

components:
    cd packages/ui && bun scripts/components.ts

demo *args: assets
    set -o pipefail; go run -tags=demo ./cmd/ccx demo {{args}} 2>&1 | {{log_view}}
