# 验收与后续路线

第一阶段以可运行的 Starter 基础和参考业务模块为交付范围。完整企业底座仍有后续工作。

| AC | 验收 | 自动证据 |
| --- | --- | --- |
| 01 | 生产无生成器、Skills、Swagger、bootstrap 写入口或远程配置入口 | initialize/starter_test.go，含 /api 前缀 |
| 02 | 显式开发下旧公开工具必须认证 | TestFormerlyPublicToolsRequireAuthentication |
| 03 | token 方法/issuer/audience/expiry 正确且账号有效 | TestStarterAuthenticatedHTTPBoundary |
| 04 | 跨租户与同租户其他 owner 不可读/写 | TestTenantAndOwnerIsolation + HTTP 测试 |
| 05 | 只读拒绝写入；撤权后下次操作拒绝 | TestTenantAndOwnerIsolation |
| 06 | DTO 禁止 owner/tenant 注入；分页有界 | HTTP boundary + TestValidationAndPagination |
| 07 | 修改/删除版本冲突；审计失败回滚 | TestCRUDVersionAndAtomicAudit |
| 08 | 迁移可重放、校验篡改、失败无部分 DDL | migrate 测试；SQLite + PostgreSQL |
| 09 | 浏览器 CRUD、租户切换、只读按钮、匿名跳转 | web/tests/starter.spec.js |
| 10 | 仓库可重复验证，不被生成器测试改写 | 全量 Go test/race/vet/build、CI git diff |

上游测试修复属于基础设施范围：AST 注入/回滚改用临时副本并补齐缺失插件 fixture；
MCP client 改用 httptest 协议服务；生成器的未初始化数据库示例改为隔离的来源生成测试；
JSON 测试错误报告兼容当前 go vet。没有跳过这些测试或依赖外部服务来得到绿灯。

| 后续阶段 | 内容 | 完成条件 |
| --- | --- | --- |
| P1 外部身份 | 已实现：Code/PKCE、显式绑定、多 issuer、加密会话及逐次 introspection | 见 oidc-task.md、oidc.md 与 keycloak CI job |
| P2 生成闭环 | 已实现：独立 CLI、manifest、隔离输出、迁移/seed、工单与库存候选、故障注入 | 见 generator-task.md、generator.md 与 generated CI；工单生成源码手改 0 |
| P3-A 管理域门禁 | 已实现：默认关闭、独立平台授权、原公开/附件门禁、插件离线 metadata seed、启动禁止写库验证 | 见 admin-boundary-task.md、admin-boundary.md 与 admin-boundary CI |
| P3-B1 成员管理 | 已实现：离线逐租户委派、实时管理能力、成员 UI/API、版本/审计/共享范围确认 | 见 members-task.md、members.md 与 members CI |
| P3-B2a 业务附件 | 已实现：私有附件 API/UI、同库内容/metadata/审计、显式计划导入旧本地附件 | 见 attachments-task.md、attachments.md 与 attachments / keycloak / postgres CI |
| P3-B2b1 legacy schema | 已实现：33表PG/SQLite SQL基线、离线预检/创建/显式接管、只读启动检查 | 见 legacy-schema-task.md、legacy-schema.md 与 backend/postgres/六组浏览器CI |
| P3-B2b2a 业务账号配置 | 已实现：显式计划/审阅SHA、本地密码或external-only、无默认grant、首次登录/独立授权闭环 | 见 account-provision-task.md、account-provision.md、provisioning与Keycloak/PG CI |
| P3-B2b2b legacy数据工具 | 已实现：六个高风险namespace生产不注册，Engine防漏；仅显式开发工具域可用 | 见 legacy-tool-trim-task.md、legacy-tool-trim.md 与 PG/admin-boundary CI |
| P3-B2c 客户数据迁移 | 已实现：客户tenant/owner UI/API、源hash扫描/显式映射、原子导入及重放；固定33表归属清单 | 见 customers-task.md、customers.md、legacy-data-inventory.md 与 customers/PG/Keycloak CI |
| P4 生产交付 | 已实现专用starterd/嵌入前端、PG角色隔离、readiness/metrics/请求审计关联、离线审计、隔离备份恢复 | 见 production-delivery-task.md/production-delivery.md 与 delivery CI；真实staging、容量/高可用、外部告警仍待部署验证 |
| P5 Starter 演进 | 已实现兼容契约/base lock、本地复制、升级预检与显式Git merge；两个独立应用/业务模块的真实P3→P4演练 | 见 evolution-task.md/evolution.md 与 evolution CI；112项矩阵、业务文件零变化、独立库保留与全量编译；真实产品/未来升级需各自重新验收 |

后续任务同样走 worktree/PR/CI/review。不要将上游生成器有 MCP 接口等同于生产 Agent
有受控执行能力；也不要将新业务模块的权限保证外推为所有 legacy 路由的保证。

收尾依赖整改：Axios兼容升级、未使用npm/Vue CLI工具链移除；经用户授权退役旧在线表单设计/动态Vue预览，
保留离线生成/验收与业务模块。dependencies job要求生产high/critical=0、无例外，完整audit持续输出；见runtime-dependencies.md。
