# Starter frontend application v2

2026-12-06: authorized sole-worker implementation of reviewed v2, three sequential milestones in isolated feat/starter-application-shell. Reuse Vue/Element Plus application layout; central static navigation and context; session/view epochs; migrate five pages and generator bundle v2; fresh downstream embedded production verification. Preserve identity, tenant/owner/version/audit semantics and historical migrations. No permanent legacy adapter, merge, deployment or experimental changes.

Contract: plans/001-starter-frontend-application.md. Evidence: docs/starter/frontend-application-task.md.

2026-12-06 review repair round1/2: sole P2 is the real login page lacking recovery from auth-unknown after pre-login logout or password network failure. Add explicit server-confirmed logout recovery; failure stays locked, authentication remains serialized, no automatic replay or protocol/permission/schema change. UI regressions must assert real request ordering/counts; parent supplies directed re-review.

2026-12-06 repair round2/2: parent found §8/AC13 workorder status labels still raw English. Localize list/form presentation with explicit unknown fallback while retaining manifest/API/storage enums and exact eight-file replay. Use ordinary page-local Vue presentation; no domain DSL/global dictionary/schema/permission changes. Name-first/full-ID audit requires no refactor. Keep both prior evidence packages/external acceptance and running demos unchanged; final repair-head CI and directed review remain required.
