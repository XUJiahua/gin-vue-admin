# 租户成员管理（P3-B1）

本轮完成可委派的成员管理 UI/API。权限分为三件独立的事：业务数据的 membership、
成员管理员能力、legacy 平台管理员能力。它们不互相授予，也不根据 GVA/OIDC 角色自动推断。
后续已交付 legacy SQL 基线、显式客户/附件导入和专用生产运行时，见
[legacy schema](legacy-schema.md)、[附件](attachments.md)及[生产交付](production-delivery.md)。
真实旧数据归属、映射及 staging 切换仍需按实际需求执行。

## 启用与初始化

默认不开启，两个示例配置也保持关闭。先使用 PostgreSQL/SQLite、已有 GVA 账号及完整 Starter 迁移：

```yaml
starter:
  projects: true
  member-management: true
  legacy-admin: false
```

上面是合并到完整配置的覆盖片段，生产仍须满足 operations.md 的全部配置约束。
成员页不依赖 legacy 管理路由或管理员菜单，入口 `/#/starter/members`；项目页只为有能力的用户显示入口。

```bash
cd server
go build -o /tmp/starterctl ./cmd/starterctl
# STARTER_DATABASE_DSN 使用同一个已准备的数据库与 operator 凭据。
/tmp/starterctl migrate -driver pgsql
/tmp/starterctl check -driver pgsql
/tmp/starterctl member-manager-grant -driver pgsql -tenant example \
  -subject 'gva:REPLACE_WITH_EXISTING_ENABLED_USER_UUID'
/tmp/starterctl member-manager-revoke -driver pgsql -tenant example \
  -subject 'gva:REPLACE_WITH_EXISTING_USER_UUID'
```

没有默认成员管理员。grant 要求精确、唯一、启用且未删除的本地账号；revoke 不要求目标仍启用。
两者与审计同事务，审计失败回滚，并递增 manager 记录版本。管理能力不创建 tenant 数据 membership，
也不创建用户、GVA 角色、Casbin 策略或平台授权。授予者应理解这是该租户所有业务模块的成员授权权，
被委派者可以明确授予自己的 tenant 数据访问；只能通过离线 operator 改变谁是成员管理员。

## 使用流程

1. 登录后进入成员管理，列表只包含本人明确获准管理的租户。
2. 添加成员时输入可信来源的已有账号标识 `gva:<UUID>`。本轮不提供全局用户目录、邮箱自动匹配或邀请开户。
3. 分别选择读取/写入范围：无权、本人数据、本租户数据；默认读取本人、写入无权。
4. 确认变更影响该租户所有 Starter 业务模块，再保存。
5. 编辑可调整或恢复权限；撤销把读写都设为 none，记录保留以支持审计与安全的重新授权。

账号标识不是密码，但也不应把别的租户的用户目录暴露给普通用户。只有该租户的成员管理员才能
验证所提交的标识是否对应可授权账号。新增/重新授权要求目标仍启用且 UUID 唯一；禁用/删除后仍可撤销。

| 身份/能力 | 业务数据 | 成员管理 | 平台管理 |
| --- | --- | --- | --- |
| 普通/只读/tenant scope 成员 | 按 membership | 无独立 grant 时拒绝 | 无独立 grant 时拒绝 |
| 指定租户成员管理员 | 仍按独立 membership | 仅明确委派的租户 | 不自动授予 |
| 平台管理员 | 不自动授予 | 不自动授予 | 沿用 P3-A 实时平台/角色/Casbin 门禁 |
| OIDC 会话 | 同一 GVA Principal 的 membership | 同一独立 manager grant；写操作检查 Origin | Cookie 不能作为 legacy 管理凭据 |

成员管理页不能在线授予/撤销 manager 或 platform 身份，也不接受 role/owner/tenant 等额外字段。
撤销 membership 仅撤销业务数据权限；如果该账号另有 manager grant，需要单独离线 manager-revoke。
被撤销的管理员下次请求不能继续列出/变更成员，capabilities 同步移除该租户；不承诺并发请求 fencing。

## API 与版本约束

所有接口位于现有 authenticated Starter group，支持原 GVA JWT 与已绑定的 OIDC opaque 会话。
GVA 成员写入必须显式携带 x-token，拒绝仅凭自动携带的 GVA 登录 Cookie；OIDC 写入必须先通过 Origin 验证。
读取仍支持 GVA Cookie。这样即使存在同站点其他 origin，也不能靠环境 Cookie 发起成员授权。
业务服务始终从 context 读取 Principal，查询实时 manager 记录，不使用请求中的角色/租户 header 作为授权证据。
新增业务模块保留名 members/capabilities，生成器不能占用这些管理路由。

| 方法 | 路径 | 输入/输出 |
| --- | --- | --- |
| GET | /starter/capabilities | 本人 memberManagement 功能状态与 managedTenants；功能关闭时返回 false/[] |
| GET | /starter/tenants/:tenantID/members | limit 1–100、offset 0–100000；先按 tenant 过滤，按 subject 稳定分页 |
| POST | /starter/tenants/:tenantID/members | subject/readScope/writeScope/ackSharedPolicy=true；新记录 version=1 |
| PATCH | /starter/tenants/:tenantID/members/:subject | readScope/writeScope/version/ackSharedPolicy=true |
| DELETE | /starter/tenants/:tenantID/members/:subject | version/ackSharedPolicy=true；返回 none/none 及递增版本，保留记录 |

成功 `{code:0,data:...,msg:...}`；无身份 401、无管理能力 403、无当前租户记录 404、
版本冲突或重复创建 409、输入/账号不合规 400、内部失败 500。未知字段、重复 key、尾随 JSON 和大于 2 KiB 的 body 被拒绝。

更新/撤销需要当前 version，条件写入与 actor 审计同一事务；失败不会留下部分权限变更。
遇到 409 页面关闭旧表单并刷新，要求重新编辑，不自动覆盖或重试。
撤权保留记录，POST 不能重建/重置版本，恢复必须基于当前版本 PATCH，避免旧客户端命中同一版本的 ABA 问题。
原 starterctl grant/seed 同样递增 membership version，所以 operator 与 UI 的并行变更也会被发现。

这沿用 tenant-membership-v1 **跨模块共享**的权限策略。授权/撤销同时作用于当前及以后使用同一策略的
该租户 Starter 模块，不是模块专属 ACL。API 的确认字段是明确影响范围的约定，真正授权仍来自服务端 manager 记录。

## Schema、升级和回退

追加 `0005_membership_management.sql`：为现有 starter_memberships 加 version（默认 1），
创建 starter_membership_managers 及按 subject/enabled/tenant 的索引。0001–0004 不改变，
已有 read_scope/write_scope 保留，不自动把 tenant 或 platform 管理员转换为 manager。
迁移测试分别验证新库重放，以及从 0004 的已有 membership 升级后 scope 不变、version=1。

本次只改变 Starter 管理能力，不迁移任何 legacy 业务记录或附件。工单生成文件保持逐字节不变；
未安装库存候选顺延到 0006，仍通过独立生成验收。
先备份，再离线 migrate/check、明确授予 manager、启用配置、重启。HTTP 启动只检查 schema，无 AutoMigrate/seed。
回退先关闭 member-management，再回退兼容版本，保留新增表/列/ledger。旧二进制的 operator grant
不会推进新 version，因此不能和新 UI 并行运行；回退期间应暂停所有成员授权写入。

## 验证

- 28 项真实路由固定矩阵：身份/缺失中间件、独立管理能力、跨租户、能力发现、作用域分页、有效目标、
  严格 DTO/确认/枚举、版本/CLI 冲突、共享模块即时撤权、ABA、管理员撤权/禁用/删除/UUID 歧义、审计及回滚。
- 额外测试：feature 关闭、无效外部 Cookie 不回退、GVA 环境 Cookie 不能写入、manager CLI 授权/撤销/审计失败、旧库升级保留权限。
- members 浏览器套件：添加/编辑/撤销/恢复、共享模块真实访问变化、只读/平台管理员拒绝、过期编辑冲突；
  Keycloak 浏览器套件还执行 Cookie 会话的真实成员添加和恶意 Origin 拒绝。
- PostgreSQL job 运行同一矩阵；五组浏览器、全量 Go race/vet/build、前端 lint/build、生成重放都进入 starter-gate。

本地命令见 operations.md；新增浏览器可用 `STARTER_E2E_MEMBERS=1 pnpm run test:e2e`。
初始成员管理阶段的 65 项 npm 告警是历史快照；当前依赖审计见
[依赖说明](runtime-dependencies.md)。main 已要求 starter-gate，新仓库仍须独立配置分支保护。
