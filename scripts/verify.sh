#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash scripts/verify-backend.sh
(
  cd web
  npm ci
  npm run lint:starter
  npm run build
  npm run test:e2e
)
