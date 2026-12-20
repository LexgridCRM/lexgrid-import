#!/usr/bin/env bash
set -euo pipefail

src=${1:?usage: scripts/sync-from-server.sh <path to the lexgrid server repo>}
cd "$(dirname "$0")/.."
mod=$(go list -m)

for f in "$src"/pkg/importer/*.go; do
  case $(basename "$f") in convert*.go) continue ;; esac
  sed "s#\"lexgrid/models\"#\"$mod/internal/models\"#" "$f" > "internal/importer/$(basename "$f")"
done

go run . columns > skills/lexgrid-import/COLUMNS.md
gofmt -l . | (! grep .)
go vet ./...
go test ./...
git status --short
