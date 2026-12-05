# Agent-native Enterprise Starter

这是 XUJiahua/gin-vue-admin-v2 的企业应用 Starter，使用 Go/Gin/GORM、Vue 3/
Element Plus 与显式业务权限契约。历史代码基线为 `dcac232a`，现按本项目需求独立演进。

P0–P5、依赖整改、迁移锁完整性修复和 pnpm/嵌入式交付统一已集成到 main。
2026-12-05 的运行时验收基线为 `12779c4e232f8fb4a732ef59607e8bf438cf8b3f`，
通过累计 [PR #16](https://github.com/XUJiahua/gin-vue-admin-v2/pull/16) 一次合入，
15 个阶段 PR 的原始提交均保留为祖先。
[main CI](https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47526107640) 14/14 通过，
`starter-gate` 已设为 main 必需检查，管理员同样受约束。

新工作区直接从 `origin/main` 开始。工具链为 Go 1.26.10+、Node 24、pnpm 10.34.8；
开发使用 Vite + Go API，生产由 `starterd` 嵌入 Vue dist。旧 CentOS7/Nginx/分离部署模板已退役。
目前完成的是代码与隔离验收，真实业务试点和 staging 尚未执行；剩余工作见[后续路线](roadmap.md#当前待办)。

| 能力 | 当前状态与边界 |
| --- | --- |
| Principal | GVA JWT 验证后查询启用中的账号，生成 `gva:<uuid>`；业务服务只读 context |
| 租户与数据范围 | 新 `/starter` 模块使用实时 membership；读写分别为 none/own/tenant |
| 客户 | 默认关闭，tenant/owner CRUD、版本/tombstone审计、显式旧数据hash映射；见 customers.md |
| 业务参考模块 | 项目创建、列表、读取、修改、删除；所有者隔离、版本冲突、事务审计 |
| 业务账号配置 | 离线严格计划、审阅SHA、本地/仅外部身份两种模式；不自动授权；见 account-provision.md |
| legacy schema | 33表的PG/SQLite SQL基线、只读漂移检查、已有库显式哈希接管；见 legacy-schema.md |
| 依赖门禁 | 生产high/critical为0，无例外；完整audit保留，旧在线设计器/动态Vue预览已退役；见 runtime-dependencies.md |
| Starter演进 | 本地项目复制、精确base lock、只读升级预检、两个独立应用升级演练；见 evolution.md |
| 生产交付 | starterd嵌入前端、最小PG运行权限、健康/指标/审计关联与隔离备份恢复；见 production-delivery.md |
| 迁移与 seed | PostgreSQL / SQLite；离线 CLI、校验和、事务、重复执行安全 |
| 开发工具 | 默认关闭；开发显式启用；旧公开生成器入口改为 JWT + Casbin |
| MCP | 独立开发进程，显式开启，仅监听 loopback；不能作为生产 Agent 工具服务 |
| 验证 | 全量 Go test/race/vet/build；PostgreSQL 集成测试；新前端模块 lint/build；浏览器 E2E |
| Git-first | worktree → 生成/编辑 → migration/seed → verifier → PR → CI → review；见 AGENTS.md |
| 业务附件 | 默认关闭；小文件同库事务、tenant/owner隔离、强制下载；离线显式归属导入，见 attachments.md |
| 成员管理 | 默认关闭；离线委派逐租户 manager；静态 UI/API、共享策略确认、版本与事务审计 |
| 现有管理模块 | 默认关闭；危险数据工具仅显式development/tools/legacy-admin可用；显式开启后需 header JWT + 实时平台授权/角色/Casbin；仍不是多租户模块 |
| OIDC / Keycloak | 服务端授权码 + PKCE、显式绑定、加密短会话、逐次 introspection；仅 Starter 业务域 |
| Starter 生成器 | 离线 manifest → Go/Vue/SQL/seed；工单 0 手改重放，独立固定 28 项验收；见 generator.md |

业务入口：登录后打开 `/#/starter/projects`。此页面通过实时 membership 读取可访问租户，
不要求加载上游管理员菜单；API 始终执行身份、租户和数据范围验证。
没有 membership 的账号默认没有租户业务权限，即使其 GVA AuthorityId 为管理员。

- [架构与边界](architecture.md)
- [Starter 工程边界](../../aiDoc/modules/starter-boundary.md)与[接口契约维护](../../aiDoc/frontend-backend/starter-contract.md)
- [启动、迁移、授权及验证](operations.md)
- [OIDC / Keycloak 配置与会话策略](oidc.md)
- [Git-first 生成、验收与工单启用](generator.md)
- [管理域门禁与离线插件 seed](admin-boundary.md)
- [生产legacy数据工具裁剪](legacy-tool-trim.md)
- [客户模块与旧数据导入](customers.md)
- [legacy数据归属清单](legacy-data-inventory.md)
- [租户成员管理](members.md)
- [业务附件与 legacy 显式导入](attachments.md)
- [legacy SQL 基线与显式接管](legacy-schema.md)
- [离线业务账号与首次登录](account-provision.md)
- [依赖兼容修复与旧工具退役](runtime-dependencies.md)
- [项目复制与底座升级验证](evolution.md)
- [专用生产交付与隔离恢复演练](production-delivery.md)
- [验收与后续路线](roadmap.md)
