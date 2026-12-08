#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$root"

export DATABASE_URL="${DATABASE_URL:-postgres://booking:booking@127.0.0.1:54329/booking?sslmode=disable}"

(cd web && pnpm install --frozen-lockfile)
(cd tools/sdkgen && pnpm install --frozen-lockfile)

generated=$(mktemp -d)
trap 'rm -rf "$generated"' EXIT
(cd tools/sdkgen && pnpm exec tsp format --check ./*.tsp)
GEN_DIR="$generated" pnpm --dir tools/sdkgen run generate
for dir in api/gen web/src/gen; do
  if ! git diff --no-index --exit-code -- "$dir" "$generated/$dir"; then
    echo "Generated files in $dir differ from a clean 'mise run generate'." >&2
    exit 1
  fi
done
(cd api && golangci-lint fmt --diff && golangci-lint run)
(cd web && pnpm exec oxlint . && pnpm exec oxfmt --check . && pnpm test && pnpm build)

docker compose -f compose.yaml -f compose.check.yaml up -d --wait postgres
(cd api && go test -count=1 ./...)
pnpm --dir web exec playwright install chromium --only-shell
(cd api && go test -count=1 -tags browser -run '^TestBookingInBrowser$' ./internal/app)
