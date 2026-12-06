# Starter 接口契约维护

适用于 `/starter` 业务 API、对应 Vue 页面/接口封装与离线生成模板。
legacy 接口继续遵循既有分页和 Swagger 规范；本规则不改变现有 HTTP 行为。

## 已实现的公共协议

- 路由可带 router-prefix，专用 starterd 固定 `/api`；示例路径省略该前缀。
- JSON 响应沿用 `{ code, data, msg }`；成功 code=0，列表的 data 直接为数组，不包含 total/page/pageSize。
- 列表使用 limit（默认20，1–100）、offset（默认0，0–100000），SQL scope 在分页前生效。
- 服务端指派 tenant/owner；请求显式 DTO，拒绝未知字段与多段 JSON。各模块的重复键、大小、类型和校验要求以其 adapter/契约为准。
- 更新/删除必须带 version；冲突使用 HTTP 409，权限与数据错误使用真实 HTTP 状态码。
- 本地凭据、外部 Cookie、Origin、注销等规则见 `docs/starter/oidc.md` 与 `production-delivery.md`；
  专用 starterd 本地认证为显式 x-token，不以 legacy role 替代业务 membership。

## 文档来源与变更要求

Starter 当前不以 legacy Swagger 扫描结果作为业务接口目录，不要求为匿名 adapter 机械补充无法生成定义的注释。
当前审阅依据为以下版本化文档、manifest 和实际 HTTP 验收：

| 模块 | 接口/安全说明 | 自动化证据 |
| --- | --- | --- |
| projects 与 /me | docs/starter/operations.md、architecture.md | internal/starter/runtime/starter_test.go、internal/starter/localauth/boundary_test.go、projects/service_test.go、web/tests/starter.spec.js |
| 生成工单 | docs/starter/generator.md、contracts/modules/workorders.json | acceptance/workorders_test.go、verifier、web/tests/generated.spec.js |
| 成员与 capabilities | docs/starter/members.md | internal/starter/runtime/starter_members_test.go、web/tests/members.spec.js |
| 客户 | docs/starter/customers.md | internal/starter/runtime/starter_customers_test.go、web/tests/customers.spec.js |
| 附件 | docs/starter/attachments.md | internal/starter/runtime/starter_attachments_test.go、web/tests/attachments.spec.js |
| 外部认证 | docs/starter/oidc.md | externalauth/auth_test.go、web/tests/oidc.spec.js |

变更 API 的 PR 必须同步说明：功能、HTTP 方法/路径、路径/查询/body 参数及类型、响应与错误码、身份来源、
tenant/owner 或 manager 权限、Cookie 写操作 Origin、版本冲突、大小限制和迁移/兼容影响。
生成模块还须更新 manifest（仅含实际支持字段）、模板、精确重放与独立验收，不以生成器自身测试代替权限测试。
文档与实现不一致必须在 PR 中解决，不能仅更新前端调用方式。

上述文档和 manifest 不是 OpenAPI schema，不能声称已能自动生成客户端。
机器可读取的 OpenAPI 定义仍是后续独立交付：需覆盖真实 DTO、认证、错误码与前缀，并增加 schema/HTTP 一致性检查；
生产不开放 Swagger UI 不影响将来离线发布定义。


## 当前 Starter application v3

`/starter/me` 与 `/starter/capabilities` 返回 `Cache-Control: no-store`。后者追加
`enabledModules: string[]`（实际静态启用的模块 ID）；保留 memberManagement/managedTenants/
attachments/customers 字段。两条请求均成功后才提交上下文；它们不是权限凭证或线性一致快照。
Starter 客户端独立于 legacy Axios 副作用；sessionEpoch 裁决凭据/401，viewEpoch 裁决业务视图。
静态 descriptor 和模块显式安装不改变服务实时 tenant/owner/manager 授权。

capabilities format=starter-capabilities/v3，namespaces包含permissions、动作依赖交集actions、profile、membership与Manager资格。
客户端按最终E与fingerprint投影，不从membership/旧authority推断role；静态导航不授权。
role/binding使用版本、Namespace revision、预览hash/集合hash；unchanged项保持，旧代次启用须显式reauthorize。
管理本地凭据只header，OIDC外Cookie遵循Origin/逐次introspection/live-account，不回退。
