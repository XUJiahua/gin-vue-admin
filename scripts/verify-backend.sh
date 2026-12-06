#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../server"
files=$(gofmt -l internal/starter config cmd)
if [[ -n "$files" ]]; then
  echo "Run gofmt on:"
  echo "$files"
  exit 1
fi
go vet ./...
go test -race -count=1 ./...
# The real fixture entry is build-tagged; keep its connection-recycling and
# transactional foreign-key assertions in the same required backend gate.
go test -race -count=1 -tags=starter_e2e ./internal/starter/e2e
go build ./...
