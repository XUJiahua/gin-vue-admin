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

HTTP adapter 只在凭据验证和实时启用账号检查后注入 Principal；服务每次操作独立查询实时 membership，
SQL 在分页前约束 tenant/owner，无平台管理员隐式绕过。mutation、条件版本写入与审计同事务。
外部会话与 manager 各自遵循独立授权契约，不能由普通 membership 推断。平台授权链已退役。

现有 projects/workorders 依赖 adapter 检查账号；attachments/customers/members 在服务中额外检查实时账号。
新增非 HTTP 入口必须明确可信 Principal 的建立和实时账号检查，不能直接将调用方字符串注入身份。
公共 Membership/AuditEvent 目前依附 projects，授权校验存在重复；后续提取公共边界应单独设计权限矩阵与回归，
不得在此次规范整理中重构业务权限，也不能宣称这些重复已消除。

## 接口与验证

接口说明遵循 [Starter 接口契约](../frontend-backend/starter-contract.md)。以 projects 为参考，生成模块按
manifest → 离线 candidate → 独立 verifier → 普通源码 PR 交付；固定验收不替代真实领域规则。
参见 `docs/starter/architecture.md`、`generator.md`、`production-delivery.md` 和 `evolution.md`。
