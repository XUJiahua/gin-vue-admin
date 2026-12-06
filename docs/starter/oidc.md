# OIDC / Keycloak

企业登录使用Starter业务域，精确绑定本地账号与独立租户授权。平台管理域已退役；
不会信任外部角色或将外部token直接作为业务凭据。密码登录保留作恢复入口，external-only账号禁止密码回退。

## 身份与权限

`provider → 验证 ID token → 精确 issuer/sub 绑定 → 启用的本地 UUID → gva:<uuid> → 本地角色 + membership 上限`。
issuer 必须来自配置列表，邮箱、姓名与外部 admin 角色不参与绑定。多个 provider/issuer
可配置，同一个 sub 在不同 issuer 下是不同身份。无绑定不会自动开户或自动授予任何权限。
本地账号重复 UUID、禁用或软删除都会拒绝登录/会话。
新业务身份可通过[离线账号计划](account-provision.md)创建external-only账号，再单独bind、membership与本地角色分配；无本地密码回退。
业务与角色管理使用同一个绑定后的本地 Principal 和数据库角色；成员管理还需独立逐租户 Manager。
外部 Cookie 可进入当前 access 管理组，所有凭据均实时检查启用账号与本地角色；外部 Cookie 写操作检查精确 Origin。
本地登录进入该管理组必须显式 x-token，环境 GVA Cookie 连 GET 也不接受；无效外部 Cookie 不回退到有效本地 token。

使用成熟的 go-oidc + oauth2 完成 discovery、签名验证和授权码交换。应用额外检查 nonce、
精确 issuer、azp（存在时必须是本 client，多 audience 时必需）、iat、可选 at_hash。
使用 Authorization Code + S256 PKCE；state 必须与本浏览器 HttpOnly Cookie 一致，
服务端保存 5 分钟的一次性事务。每个浏览器同时支持一个待完成登录；重新开始会替换旧 flow。

外部 token 不进入浏览器存储，只有随机 opaque 会话 Cookie。数据库只存 Cookie SHA-256
和 AES-256-GCM 加密的 access token，密文绑定对应 Cookie hash。生产使用
`__Host-starter_session`（Secure、HttpOnly、SameSite=Lax、Path=/、无 Domain）。
会话长度是配置 TTL、ID token expiry 和 access token expiry 中的最小值；默认 TTL 15 分钟，
可设 60–3600 秒。不保存/使用 refresh token，不进行隐式续期。

每次业务请求都在线 introspection，检查 active/iss/sub/client_id/aud/exp，并读取实时绑定和
账号状态；不缓存 active 结果。Keycloak 禁用账号后，后续请求会被拒绝。上游故障返回 503，
无效/过期会话返回 401，均不会回退到请求中附带的有效 GVA JWT。已通过检查的并发请求
可能继续完成，没有跨 HTTP/数据库/IdP 的线性一致撤权 fencing。

OIDC 会话在 Starter 业务请求中优先于 GVA JWT。所有 Cookie 鉴权的写请求（包括退出）
要求 Origin 精确匹配 public-base-url 的 origin。没有 Cookie 时仍走原 JWT + live account。
本地密码登录成功会显式结束当前外部业务会话。登录与异常访问日志移除 query，recovery
请求转储移除 Authorization/Cookie/X-Token 等凭据。认证仓储关闭 GORM SQL 参数日志，
避免将短期 PKCE verifier 写入 SQL trace；错误仍按不含凭据的服务错误处理。

## 配置

先使用升级后的 `starterctl migrate` 应用 `0002_external_identity.sql`，然后合并到完整配置：

```yaml
starter:
  environment: production
  projects: true
  development-tools: false
  bootstrap: false
  oidc:
    public-base-url: https://app.example.com/api
    session-key-env: STARTER_SESSION_KEY
    session-ttl-seconds: 900
    providers:
      - id: corporate
        label: 企业统一身份
        issuer: https://sso.example.com/realms/company
        client-id: starter-web
        client-secret-env: STARTER_OIDC_SECRET
```

两个环境变量由部署系统提供：STARTER_SESSION_KEY 为随机 32 字节的标准 base64，
STARTER_OIDC_SECRET 为 Keycloak confidential client secret；不要写入 YAML/Git。
可用 `openssl rand -base64 32` 生成 session key。生产仍须配置私有 GVA JWT key、非空 issuer
和 `system.disable-auto-migrate: true`。轮换 session key 会使旧会话无法解密，需要重新登录。

public-base-url 是**浏览器可见的 API 基址**，不得带尾部斜线、userinfo、query 或 fragment。
应用可在反向代理后运行，例如浏览器 `/api` 被代理剥掉而 Go 的 router-prefix 为空。
Cookie 固定作用于同一 host，避免代理路径重写破坏 Cookie。完成登录固定返回同 origin 的
`/#/starter/projects`；没有用户控制的 return URL。其他前端子路径需后续扩展。
生产的 public URL、issuer 和 discovery endpoints 都必须 HTTPS；development 仅允许
loopback HTTP，始终不跳过 TLS 校验。provider 在启动时做 discovery，失败则启动失败。

Keycloak client 配置：

- Confidential，启用 Standard flow，禁用 Direct Access Grants。
- PKCE method=S256。
- 精确注册 redirect URI：`https://app.example.com/api/starter/auth/oidc/corporate/callback`。
- access token 的 audience 包含 `starter-web`：添加 Audience mapper，included client audience
  为 starter-web，access token / introspection claim 开启。服务端要求 introspection 返回
  active、iss、sub、client_id、aud、exp；不满足此 profile 的其他 IdP 不能直接使用。

本实现只接受 RS256 ID token；更换签名算法需要单独扩展和验证。服务器请求默认 5 秒超时，
禁止 token/introspection/discovery 请求跟随重定向，避免把 client secret 转发到另一目的地。

## 离线绑定与撤销

operator 使用独立部署凭据和同一数据库 DSN；先确认本地 GVA 账号已存在并启用。

```bash
cd server
go build -o /tmp/starterctl ./cmd/starterctl
# STARTER_DATABASE_DSN 通过部署环境提供。
/tmp/starterctl migrate -driver pgsql
/tmp/starterctl bind -driver pgsql \
  -issuer https://sso.example.com/realms/company \
  -external-subject REPLACE_WITH_OIDC_SUB \
  -subject gva:REPLACE_WITH_LOCAL_UUID
# membership 仍然单独授权：
/tmp/starterctl grant -driver pgsql -tenant example \
  -subject gva:REPLACE_WITH_LOCAL_UUID -read own -write own
/tmp/starterctl unbind -driver pgsql \
  -issuer https://sso.example.com/realms/company -external-subject REPLACE_WITH_OIDC_SUB
```

重复绑定同一启用账号是幂等操作。跨账号改绑必须显式 `bind -replace`。
解绑/改绑增加 generation，并删除该绑定的所有应用会话；绑定变更和审计同事务。
没有任何在线自动绑定/开户接口。外部 sub 应从受信任的 IdP 管理信息取得，不能用邮箱代替。

## 退出与运维

项目页“退出登录”删除本地应用会话并清除 Cookie；不注销 Keycloak 的全局 SSO 会话，
避免影响其他应用。再次点 SSO 可能由 Keycloak 现有登录直接完成；这是预期行为。
管理端禁用本地账号、解绑/改绑、修改租户成员权限，各有独立的即时后续请求检查。
过期会话和 flow 在后续成功登录/开始登录时清理；闲置部署可按 expires_at 定期清理。
回退应用可以保留新增表，不能篡改既有 migration。回退前应结束已建立的外部会话。

## 复现验证

全量 `scripts/verify.sh` 包含 fake IdP 签名/nonce/state/issuer/多 issuer/撤权测试和原浏览器回归。
`starter-gate` 还要求独立 keycloak job 成功：真实 Keycloak 26.8.2、页面密码登录、项目 CRUD、
CSRF、应用退出、匹配邮箱/外部管理员无绑定拒绝，以及 Keycloak 禁用账号。

本地可用 Docker 启动相同的**一次性测试环境**：

```bash
python3 scripts/render-test-keycloak.py /tmp/starter-keycloak-import
docker run --rm -d --name starter-keycloak-test \
  -p 127.0.0.1:18090:8080 \
  -e KC_BOOTSTRAP_ADMIN_USERNAME=starter-ci-admin \
  -e KC_BOOTSTRAP_ADMIN_PASSWORD=starter-ci-admin-password \
  -v /tmp/starter-keycloak-import:/opt/keycloak/data/import:ro \
  quay.io/keycloak/keycloak:26.8.2 start-dev --import-realm --hostname=http://127.0.0.1:18090
# 等待 discovery 可访问；安装 Playwright Chromium 后：
cd web
STARTER_E2E_KEYCLOAK_ISSUER=http://127.0.0.1:18090/realms/starter-test pnpm run test:e2e
# 完成后清理自己启动的测试容器：
docker rm -f starter-keycloak-test
```

fixtures 分为 realm/clients/users JSON，由脚本合成为 realm import。这里的公开账号/secret
只用于 test build tag、loopback 和一次性 CI，不能用于部署。业务 client 禁用 password grant；
测试中的 admin-cli password grant 仅用于一次性 Keycloak 管理测试，不属于应用登录实现。

参考：[Keycloak OIDC endpoints](https://www.keycloak.org/securing-apps/oidc-layers)、
[go-oidc](https://github.com/coreos/go-oidc)、[OAuth2 PKCE](https://pkg.go.dev/golang.org/x/oauth2#S256ChallengeOption)。

## 本地角色权威与外部角色边界

OIDC 认证不等于应用 RBAC。本轮只实现 OIDC/密码精确绑定到同一个本地 UUID 后同权，
行政 role/profile、业务角色、成员绑定和 Manager 的权威来源均为本地数据库。
本地撤销在下一请求的角色查询生效；每次管理请求仍逐次 introspection 与 live-account 检查。
不按 email/username 自动绑定、不信任 realm-admin/starter-admin、不从外部 roles 推导 member/Manager。
外部 client-role 同步未实现；introspection active 只证明 token/session 仍有效，不证明 IdP 角色变化已刷新。
若以后明确需要外部 role 映射，必须先设计 client/issuer 白名单、精确映射、来源冲突/撤销时效，
修订契约与真实 Keycloak 测试后实施；本轮无外部自动 grant 或完整 IAM 同步。
