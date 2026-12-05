# Stock reservation experiment execution

The user explicitly authorized execution via Paseo agents in a new workspace/worktree.
This supersedes the proposal-only status in the copied design document, without changing
its business rules or acceptance criteria. Execute the experiment; do not stop at planning.

- Source issue: https://github.com/XUJiahua/gin-vue-admin-v2/issues/14
- Runtime foundation: `12779c4e232f8fb4a732ef59607e8bf438cf8b3f`.
- Specification: `docs/starter/validation-experiment.md`, copied verbatim from
  `3059b14aa97760b6405ceeda78bac17c9df020a6` (documentation PR #17).
- Foundation CI evidence: https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47526107640
  (14/14 passed). Do not rerun historical branch CI jobs.
- Coordination workspace: `wks_22cf0bedf72c6f39`.
- Coordination branch: `experiment/stock-reservation-lab` (branched from origin/main).
- Execution owner: Paseo Lead Agent, with one business implementation Worker and an
  independent Reviewer. Use configured profiles. First candidate plus at most two repairs.

## Execution contract

1. Read repository instructions and the complete design. Create a persistent, separate
   downstream application using the actual starter-app CLI and the pinned foundation.
   Keep this coordination worktree for trusted specification, oracle, evidence and ledger.
   Any independent writing task must have its own Paseo worktree. One business implementation
   agent only; oracle preparation is a separate task, not a second business implementation.
2. Freeze the concrete HTTP response/schema contract, fixture layout, permission matrix,
   allowed candidate paths, numbered case IDs and independent oracle before implementation.
   Record trusted commits and hashes. The business implementer must not modify golden
   assertions, oracle entry points or existing core tests. Keep credentials separated:
   candidate gets only runtime app credentials; independent SQL oracle uses operator access.
3. Resolve gate applicability before freezing: a real downstream app commits starter.base.json,
   while verify-evolution.py invokes starter-app create on its target and may reject another
   downstream app as a foundation. Inspect this behavior. Keep fixed-foundation evolution
   checks on the pinned foundation and run applicable existing regression checks plus the
   domain suite on the app. Document any foundation-only check and exact command explicitly;
   do not weaken assertions, silently skip checks or call local results GitHub CI success.
4. Execute R01-R11 against real PostgreSQL and the embedded frontend, including ten fresh
   concurrency rounds, rollback after revoking audit INSERT on a running app, real login/JWT,
   dual-resource scope downgrade and browser conflict refresh. Then execute R12 as the
   narrowly scoped runnable owner-filter mutant against the same frozen oracle.
5. Independent review precedes acceptance. Preserve first-submission results, every repair
   and frozen denominator. Report failures/not_run honestly; do not relax criteria to pass.
6. Keep business changes out of Starter main. No direct main push, auto merge, real deployment,
   production database, credentials or new external repository. A draft PR in the existing
   repository may expose the experimental diff for review; mark it experimental, do not merge.
   Run local CI-equivalent checks on the actual downstream app and record applicability;
   a foundation-only GitHub workflow failure must not be hidden or treated as an experiment pass.
7. Keep persistent evidence, test logs, browser trace, candidate/oracle/mutant SHAs, manifests,
   environment versions, elapsed/preparation time, human interventions and exact results.
   Update LEDGER.md with agent/workspace/branch/PR IDs, status, risks and next action.
   Clean up only resources explicitly created for this experiment; preserve review artifacts.

## Existing user decisions and environment

- pnpm 10.34.8; Node 24; Go 1.26.10+. Do not reconsider upstream parity.
- Production frontend is embedded in Go starterd; no Nginx or retired all-in-one image.
  Development may use Vite. Read modern-web-guidance skill before client-side implementation.
- Never inspect node_modules source. Never modify unrelated worktrees or running services.
- Host port 18080 is occupied by an unrelated service. Use free ports and uniquely named PG
  resources; existing fixed-port tests can run in a user/network namespace if necessary.
- Explicit GitHub repository is XUJiahua/gin-vue-admin-v2; do not rely on gh's inferred upstream.
- GitHub API works reliably with proxy variables cleared per-command; git fetch/push worked
  through the inherited proxy. Do not globally change networking or Git configuration.
- Do not ask the user routine implementation questions. Resolve reversible choices within
  this contract, proceed through preparation, implementation, review and actual experiment.
- Use Paseo completion notifications rather than polling other agents.
