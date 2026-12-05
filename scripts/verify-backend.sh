#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../server"
files=$(gofmt -l internal/starter config/starter*.go middleware/starter*.go initialize/starter*.go cmd/starterctl cmd/startergen cmd/starterverify cmd/starterd)
if [[ -n "$files" ]]; then
  echo "Run gofmt on:"
  echo "$files"
  exit 1
fi
go vet ./...
go test -race -count=1 ./...
go build ./...
