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
go build ./...
