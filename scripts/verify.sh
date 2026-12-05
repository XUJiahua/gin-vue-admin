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
  STARTER_E2E_MODULE=workorders npm run test:e2e
  STARTER_E2E_ADMIN_BOUNDARY=1 npm run test:e2e
  STARTER_E2E_MEMBERS=1 npm run test:e2e
  STARTER_E2E_ATTACHMENTS=1 npm run test:e2e
  STARTER_E2E_PROVISIONING=1 npm run test:e2e
  STARTER_E2E_CUSTOMERS=1 npm run test:e2e
)
bash scripts/verify-generated.sh
