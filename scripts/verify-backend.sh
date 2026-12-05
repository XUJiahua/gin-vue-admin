#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../server"
files=$(gofmt -l internal/starter config/starter.go config/starter_test.go middleware/starter_identity.go middleware/starter_identity_test.go initialize/starter.go initialize/starter_test.go cmd/starterctl)
if [[ -n "$files" ]]; then
  echo "Run gofmt on:"
  echo "$files"
  exit 1
fi
go vet ./...
go test -race -count=1 ./...
go build ./...
