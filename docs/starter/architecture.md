# 架构与约束

开发 Agent 通过 Git worktree 操作普通 Go/Vue 代码。生产服务器仅运行应用能力；生成器、
在线插件安装、Skills 文件编辑、MCP 管理和 Swagger 都属于显式开启的开发工具。
这不是托管 Coding Agent 的控制平面，亦不在生产进程内运行代码生成。

身份链：GVA JWT → JWTAuth（HS256、issuer、GVA audience、必需 exp、黑名单）→
StarterIdentity（账号 ID + UUID、启用状态、软删除过滤）→ context Principal → membership → 数据范围。
Principal 只有稳定 subject。OIDC adapter 验证 issuer/audience/signature/expiry/nonce，
将外部 `(issuer, sub)` 显式绑定本地启用账号；API 只接受 opaque 会话，不接受客户端直接提交
的外部 ID/access token。Cookie 会话写请求检查 Origin，每次请求在线 introspection；见 [OIDC](oidc.md)。

GVA 的 Casbin 管理角色与租户业务授权分别管理。新业务 API 不继承管理员自动越权能力。
`/starter/me` 返回本人 subject 和 membership；客户端选择 tenant 只是资源定位信息。
服务端每次操作按 `(tenant_id, subject)` 读取 membership，读写分别授权：

| Scope | 读取 | 写入 |
| --- | --- | --- |
| none | 拒绝 | 拒绝 |
| own | 仅当前 subject 创建的项目 | 创建自己的项目；仅修改/删除自己的项目 |
| tenant | 当前租户所有项目 | 创建自己的项目；修改/删除当前租户项目 |

没有 membership 返回 403；已有成员访问范围外的项目返回 404。空列表返回 `[]`。
列表在 SQL 中先施加租户/所有者条件，再分页（limit 1–100，offset 0–100000）。
创建 DTO 仅 title；更新仅 title/version；删除仅 version；未知字段和多段 JSON 被拒绝，
请求体上限 4 KiB。服务端赋值租户、所有者和 UUID。

更新/删除要求当前版本，并在同一事务中检查范围、锁定记录、写入及追加审计。
审计保存 actor/action/resource/tenant/time 与服务端 request/trace/span ID，不保存 token 或项目正文。
审计失败会回滚业务写入；授权 seed 与审计也同事务。成员撤权在下一次操作检查时生效；
已经完成授权检查的并发请求可能继续完成，当前没有为撤权提供线性一致的 fencing。

迁移是嵌入到 operator CLI 的追加式 SQL 文件。PostgreSQL 在同一事务内持有 advisory lock；
SQLite 使用单独 migrator 进程。ledger 记录文件名、SHA-256、时间，拒绝篡改与未知版本。
应用只检查 schema ledger；不会自动迁移。Check 不是全库 DDL 漂移检测。
本阶段支持 PostgreSQL 和 SQLite；不声称支持其余上游数据库方言。

已安装 auto/announcement 插件不再于 Register 中执行 DDL 或 API/menu/dictionary seed。
插件 metadata 使用显式、事务化的离线计划补齐，旧 Casbin adapter 同样禁止自动建表。
legacy core/example/已装插件schema现有独立PG/SQLite SQL基线、只读检查和显式接管，见 [legacy schema](legacy-schema.md)；不自动修复任意旧库差异。

legacy-admin 默认关闭。显式开启时，每个旧路由（含原 public 与静态附件）都需 header JWT、
实时账号与独立平台管理员授权、数据库当前角色和当前 Casbin 策略；没有租户/管理员角色隐式提升。
平台权限和 tenant membership 不相互授予，外部业务 Cookie 不能作为管理凭据。

生产 profile 在省略时默认生效，拒绝 development-tools/bootstrap、短 JWT key 和自动迁移。
仓库 config.yaml/config.docker.yaml 明确标为本地 development，不能直接用于生产。
配置变更需进程重启，不再热修改全局配置。生产不注册远程配置读取/写入/重载接口。
成员授权管理另用逐租户的独立 manager 能力，不由 membership scope、GVA role 或 platform grant 推断。
成员 UI/API 使用现有业务认证域，版本化条件写入与 actor 审计同事务，撤权保留版本记录；见 [成员管理](members.md)。

SQL/Excel导出导入、URL/分片旧文件、版本数据、旧API Token及未租户化客户路由只在显式development/tools/legacy-admin下注册；
Engine同样拒绝生产中的漏注册。Casbin角色分配等保留管理功能仍是高信任能力，不得作为租户业务功能开放。

专用生产入口、嵌入UI静态白名单、PG最小权限与运行/恢复边界见 [生产交付](production-delivery.md)。
