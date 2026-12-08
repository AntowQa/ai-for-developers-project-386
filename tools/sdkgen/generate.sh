#!/bin/sh
set -eu

root=$(cd ../.. && pwd)
out=${GEN_DIR:-$root}
openapi="$out/api/gen/openapi"
schema="$out/web/src/gen/schema.ts"

tsp compile main.tsp --warn-as-error --emit @typespec/openapi3 \
  --option "@typespec/openapi3.emitter-output-dir=$openapi"
mkdir -p "$out/api/gen/server"
go -C "$root/api" run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 \
  -generate std-http -package server -o "$out/api/gen/server/server.gen.go" "$openapi/openapi.yaml"
mkdir -p "$(dirname "$schema")"
openapi-typescript "$openapi/openapi.yaml" -o "$schema"
sdk="$(dirname "$schema")/sdk.ts"
node operations.mjs "$openapi/openapi.yaml" "$sdk"
pnpm --dir "$root/web" exec oxfmt "$schema" "$sdk"
