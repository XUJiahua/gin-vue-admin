# Starter 模块边界

Starter 基于现有 Go/Gin/GORM 与 Vue/Element Plus 栈，遵循 `AGENT.MD` 的范围定义、
`AGENTS.md` 的交付/安全约束及 `docs/starter/` 的阶段契约。

## 入口与依赖方向

- HTTP 注册和 DTO 解码在 `server/internal/starter/<module>/http.go`，服务在同包 `service.go`。
- 服务接受 context、通过 `identity.FromContext` 获取 Principal、构造注入数据库；不依赖 Gin、JWT claims 或 global。
- `server/internal/starter/runtime/starter.go` 负责认证 middleware 和服务组合，`modules/registry.go` 显式注册生成模块。
- 前端入口为 `web/src/view/starter/`，接口封装为 `web/src/api/starter/`，静态 descriptor 在 `web/src/starter/modules/` 显式注册，派生路由与公共应用导航；主入口 `/starter`。
- 生产入口 `cmd/starterd`；迁移/开户/授权等离线操作在 `cmd/starterctl`；生成与验收是独立开发工具。

这些入口替代 legacy 的 enter.go/ServiceGroupApp 组合方式，保留 HTTP adapter → Service → Model/DB
的职责分离。业务模型显式定义 UUID、tenant/owner、version，不继承 legacy global.GVA_MODEL。
禁止运行时建表/seed；migration 追加且带 checksum，新表权限必须显式变更。

## 认证与业务授权

HTTP adapter只在凭据验证/live启用账号后注入Principal。五Module服务复用access.Guard，
AuthorizeAll一次SQL获取全部requiredKeys一致快照，单Decision约束tenant/owner前读与写、分页前过滤。
角色逐key允许并集再交membership/read-write上限及动作依赖；平台角色不能绕过tenant，Manager另行授权。
当前access提供静态入口的动态业务role/矩阵/binding，行政profile离线固定，受限委派/自我提权/最后管理员/代次与事务审计。
密码/OIDC同一本地Principal同DB角色；外部role同步不在本轮。当前管理组本地只header，外Cookie逐次introspection/Origin/live-account，无效不回退。
共享审计在starter/audit，membership/Guard在starter/access，业务服务不依赖projects旧闭包。
非HTTP入口仍须明确可信Principal来源，服务独立live检查；禁止信任调用者字符串。

## 接口与验证

接口说明遵循 [Starter 接口契约](../frontend-backend/starter-contract.md)。以 projects 为参考，生成模块按
manifest → 离线 candidate → 独立 verifier → 普通源码 PR 交付；固定验收不替代真实领域规则。
参见 `docs/starter/architecture.md`、`generator.md`、`production-delivery.md` 和 `evolution.md`。
