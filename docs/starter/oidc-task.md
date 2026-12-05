# P1：OIDC / Keycloak 交付契约

依赖 PR #1，后续分支从 origin/main 建立 worktree 后快进到 PR #1 head。
PR #1 保持未合并；本轮用 stacked PR 单独审查身份增量。

范围：Go 服务端 Authorization Code + S256 PKCE + state/nonce；明确的 issuer/sub 绑定；
加密存储 access token 的短会话；每次业务请求在线 introspection；本地账号/租户权限继续生效；
Vue SSO 登录入口及本地恢复登录；真实 Keycloak CI。

不包含：自动开户/邮箱匹配、外部角色自动映射、OIDC 接管 legacy 管理域、自动 refresh、
全局 SSO logout、生成器升级或现有模块的数据迁移。

| AC | 验收 |
| --- | --- |
| P1-01 | 仅配置中的 issuer/provider 可用于登录；生产 URL 必须 HTTPS；secret/key 仅从环境读取 |
| P1-02 | state 绑定浏览器、一次性、有期限；code 使用 PKCE；ID token 验证签名/iss/aud/exp/nonce |
| P1-03 | issuer/sub 显式绑定启用中的 GVA 账号；邮箱/名称/外部角色不授予权限；改绑需显式 replace |
| P1-04 | HttpOnly/SameSite/Secure 会话；token 不交给浏览器；cookie 写请求检查 Origin |
| P1-05 | session 期限不超过 token；每次在线 introspection；失败不回退本地 JWT；provider 故障拒绝访问 |
| P1-06 | 账号禁用、解绑/改绑、成员撤权在后续请求被拒绝；logout 删除本地 session |
| P1-07 | 追加 migration；绑定/解绑和审计同事务；迁移可重放；原有 GVA 登录与 CRUD 回归通过 |
| P1-08 | 真 Keycloak 页面登录、租户 CRUD、未绑定账号拒绝和 Keycloak 账号禁用在 CI 验证 |

权限矩阵：GVA 用户保持原权限；OIDC 未绑定/无效会话拒绝；OIDC 已绑定且账号启用后，
以同一 `gva:<uuid>` Principal 应用本地 membership none/own/tenant。外部管理员无隐式绕过。

Schema：新增绑定、短期登录事务、加密会话三张 Starter 表；不修改 legacy 用户结构。
验证：全量 Go vet/race/build、SQLite/PostgreSQL 集成、原有浏览器 E2E、新 Keycloak job。
