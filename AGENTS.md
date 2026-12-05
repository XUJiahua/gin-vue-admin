# Agent-native Enterprise Starter

`AGENT.MD` defines repository-wide rules and their legacy/Starter scope. This file
adds the Starter delivery and security contract; see also
`aiDoc/modules/starter-boundary.md` and `aiDoc/frontend-backend/starter-contract.md`.

Read `docs/starter/README.md`, `architecture.md` and `operations.md` before changing this fork.
Keep the upstream Go module name and upstream copyright/branding intact. The stack is
Go/Gin/GORM + Vue 3/Element Plus; do not introduce a replacement frontend framework.

## Delivery contract

- Branch from `origin/main` in an isolated Git worktree. Never push directly to `main`.
- Before implementation, record scope, exclusions, numbered acceptance criteria, permission
  matrix, schema impact and verification commands in the task/PR. Update them if scope changes.
- Generate only in that worktree, with a disposable development database. Commit generated
  sources, migration files and explicit seed commands. Never point development tooling at production.
- Use `server/internal/starter/projects` and `web/src/view/starter` as the business example.
  The offline startergen templates and fixed verifier implement the Starter contract;
  upstream templates remain legacy and do not automatically supply these safeguards.
- Run `bash scripts/verify.sh` (Go 1.26.10+, Node 24, pnpm 10.34.8, Playwright Chromium installed).
  Run PostgreSQL tests via `STARTER_TEST_POSTGRES_DSN` as described in operations.md.
- Report commit SHA, commands/results, CI links, uncovered criteria and risks. A green
  `starter-gate` is necessary; a reviewer must still inspect the diff before merge.

## Business invariants

- A business service accepts context and obtains identity with `identity.FromContext`.
  Identity is attached only after token validation and a live enabled-account lookup.
  Never derive identity, tenant membership or scopes from query/body/header hints.
- Tenant identifiers select a resource; membership is verified independently from the database.
  No implicit admin bypass. Apply tenant + owner scope to list/get/update/delete, before pagination.
- DTOs explicitly list allowed fields. Tenant and owner are assigned by the service.
- Mutations and audit writes share a transaction. Require version checks for update/delete.
- Migrations are append-only and checksummed. Use the offline migrator, never AutoMigrate,
  schema creation or seed mutation in production HTTP handlers or startup.
- New business code must not import global configuration/database handles, HTTP auth claims,
  or generator/MCP packages. HTTP adapters and startup wiring are the integration boundary.
- Do not treat legacy admin routes or existing generated modules as tenant-isolated.
  Migrating each one requires its own permission and data-backfill acceptance criteria.

## Review evidence

Check success, unauthenticated access, foreign tenant IDs, same-tenant foreign owners,
read-only writes, revocation, forged owner/tenant inputs, stale versions and audit rollback.
Keep verification fixtures disposable and local. No external credentials are needed by CI.
For legacy routes/plugins, read docs/starter/admin-boundary.md: register the engine-wide
boundary before all routes, keep public/business exceptions explicit, never seed in Register,
and verify live platform grants + current DB role + Casbin independently of tenant membership.
For identity changes, also read docs/starter/oidc.md and run the disposable Keycloak job.
Never automatically bind on email/username, trust external roles, accept direct external tokens
on business APIs, skip introspection, or fall back to GVA when an external cookie is invalid.
