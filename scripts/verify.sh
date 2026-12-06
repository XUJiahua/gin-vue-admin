#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash scripts/verify-backend.sh
(
  cd web
  pnpm install --frozen-lockfile
  pnpm run test:state
  pnpm run lint:starter
  pnpm run build
  pnpm run test:e2e
  STARTER_E2E_APPLICATION=1 pnpm run test:e2e
  STARTER_E2E_ROLES=1 pnpm run test:e2e
  STARTER_E2E_MODULE=workorders pnpm run test:e2e
  STARTER_E2E_ADMIN_BOUNDARY=1 pnpm run test:e2e
  STARTER_E2E_MEMBERS=1 pnpm run test:e2e
  STARTER_E2E_ATTACHMENTS=1 pnpm run test:e2e
  STARTER_E2E_PROVISIONING=1 pnpm run test:e2e
  STARTER_E2E_CUSTOMERS=1 pnpm run test:e2e
)
bash scripts/verify-generated.sh
