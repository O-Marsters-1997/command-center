default:
    @just --list

build: assets
    go build -o bin/cc ./cmd/cc

wire:
    go tool tygo generate

log_view := "{ command -v hl >/dev/null && hl -P || cat; }"

run *args: assets
    set -o pipefail; go run ./cmd/cc {{args}} 2>&1 | {{log_view}}

# Start the Postgres the app and the tests connect to.
up:
    docker compose up -d --wait

down:
    docker compose down

test-db-down:
    docker rm -f cc-cctest-v1

db_url := env_var_or_default("CC_DATABASE_URL", "postgres://cc:cc@localhost:5432/cc?sslmode=disable")
goose := "go run github.com/pressly/goose/v3/cmd/goose@v3.27.3 -dir internal/store/migrations postgres"

migrate-status:
    {{goose}} "{{db_url}}" status

migrate-up:
    {{goose}} "{{db_url}}" up

migrate-create name:
    go run github.com/pressly/goose/v3/cmd/goose@v3.27.3 -dir internal/store/migrations create {{name}} sql

# There is no goose Down for 0001_init.sql, so a hard reset drops the volume and replays Up.
migrate-reset:
    docker compose down -v
    just up
    just migrate-up

test:
    go test -shuffle=on ./...
    cd web && bun install --frozen-lockfile && bun run test

test-e2e:
    go test -tags=e2e ./e2e/...

golangci_version := trim(read(".golangci-version"))

lint:
    ! grep -nE '^[[:space:]]*exec[[:space:]]+sleep([[:space:]]|$)' e2e/tests/*.txtar
    docker run --rm \
        -v "$(pwd):/app" \
        -v command-center-golangci-lint-cache:/root/.cache \
        -v command-center-go-mod-cache:/root/go/pkg/mod \
        -w /app \
        golangci/golangci-lint:{{golangci_version}} \
        golangci-lint run ./...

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
    cd web && bun install --frozen-lockfile && bun run build

# Regenerate the committed internal/store/ccdb from internal/store/queries and the schema.
sqlc:
    go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate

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
    golangci-lint run ./...
    just test
    just test-e2e

web-dev:
    cd web && bun install --frozen-lockfile && bun scripts/web-dev.ts

storybook:
    cd web && bun install --frozen-lockfile && bun scripts/storybook.ts

storybook-test:
    cd web && bun install --frozen-lockfile && bunx vitest run --project=storybook

route-check route="/":
    cd web && bun scripts/route-check.ts {{route}}

design-shots:
    cd web && bun scripts/design-shots.ts

tokens:
    cd web && bun scripts/tokens.ts

components:
    cd web && bun scripts/components.ts

demo *args: assets
    set -o pipefail; go run -tags=demo ./cmd/cc demo {{args}} 2>&1 | {{log_view}}
