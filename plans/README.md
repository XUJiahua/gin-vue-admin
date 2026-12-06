# Starter 设计与实施记录

当前交付基线 `b1fe4e6f28c833450c38dcab9b7f9512b0cf4eaa`；2026-12-06。
统一业务应用已由 [PR #19](https://github.com/XUJiahua/gin-vue-admin-v2/pull/19)交付，
独立运行时/受限本地RBAC已由 [PR #20](https://github.com/XUJiahua/gin-vue-admin-v2/pull/20)交付；
[该main CI](https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47656515587)为14/14成功。
接手使用 [当前交接](../docs/starter/handoff.md)与docs/starter当前维护文档；以下方案与review保留设计过程，不代表尚未实现。

| 文档 | 状态 |
| --- | --- |
| [前端应用方案 v2](001-starter-frontend-application.md) | 历史设计；统一应用已交付，当前实现以frontend-application.md为准 |
| [v1 快照](001-starter-frontend-application.v1.md) | 保留独立审查行号，不作为实施版本 |
| [独立审查记录](REVIEW.md) | v1 request changes → v2 Ready；含剩余风险 |
| [独立运行时/RBAC方案](003-starter-roles-and-oidc.md) | 已交付设计；当前行为以architecture.md、roles.md为准 |
| [独立化执行与证据](CLEANUP-EXECUTION.md) | 五里程碑及验收记录；PR #20已合并 |

早期计划的纵切/页面模板/独立下游路径保留在设计文档；后续不再按旧拆分重复实施。
当前建议先做真实业务试点，复用现有对话/Coding Agent与Git/PR/CI，不预先建设完整对话平台。
