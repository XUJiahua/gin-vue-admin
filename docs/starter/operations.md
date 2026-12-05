# 启动与操作

工具链：Go 1.26.10、Node 24、pnpm 10.34.8。从仓库根目录执行文中的命令。
先执行 `corepack enable`；在 web/ 下 `pnpm --version` 应与 package.json 一致。
只维护 pnpm-lock.yaml；CI/部署安装使用 `pnpm install --frozen-lockfile`，不生成第二份 npm 锁。
先选择 pgsql/sqlite 连接，使用 [legacy SQL 基线](legacy-schema.md) 创建或显式接管结构，再用 [离线账号计划](account-provision.md) 显式准备业务身份与独立授权。
管理域和插件离线 seed 的切换步骤见 [管理域隔离](admin-boundary.md)。默认配置明确选择 development，
legacy-admin/bootstrap/development-tools 均默认 false。上游初始化仅在隔离的 development 配置
中显式开启 legacy-admin 与 bootstrap；初始化后离线迁移并授予选定的平台管理员。需要生成器时显式设为 true，
重启后按 JWT + Casbin 授权使用。原先公开的生成初始化调用现在也需要权限策略。

## 启用业务参考模块

1. 先准备同一个 PostgreSQL 或 SQLite 数据库；已有GVA用户直接使用，新用户用离线account-check/apply显式创建。
2. 用 operator 凭据执行迁移和授权，不要使用生产应用的日常凭据。
3. 设置 `starter.projects: true`，确认 `system.db-type` 是 pgsql 或 sqlite，重启应用。
4. 登录后访问 `/#/starter/projects`；空 membership 不会自动授权。

```bash
cd server
go build -o /tmp/starterctl ./cmd/starterctl
# 在终端或 secret manager 中设置 STARTER_DATABASE_DSN，勿提交实际凭据。
# PostgreSQL: postgres://.../your_database?sslmode=require
# SQLite: 必须使用与 GVA 配置相同的绝对数据库文件路径。
/tmp/starterctl migrate -driver pgsql
/tmp/starterctl check -driver pgsql
/tmp/starterctl grant -driver pgsql -tenant example \
  -subject 'gva:REPLACE_WITH_EXISTING_USER_UUID' -read own -write own
```

上例 UUID 是必须替换的占位符，CLI 会拒绝非法 UUID；不会创建默认管理员/默认业务授权。
`-read tenant -write none` 是租户只读；`-read tenant -write tenant` 是租户管理员。
修改同一成员的 scope 是 upsert；`-read none -write none` 撤销访问。授予、撤销都追加审计。
项目数据没有隐式跨租户转移或 owner 更改入口。禁止把 operator CLI 暴露为 HTTP 工具。

## API

所有路径前可加 `system.router-prefix`，认证使用现有 x-token/cookie，或 [OIDC 业务会话](oidc.md)。

| 方法 | 路径 | 输入 |
| --- | --- | --- |
| GET | /starter/me | 返回 principal 和 memberships |
| GET | /starter/tenants/:tenantID/projects | limit（默认20）、offset（默认0） |
| POST | /starter/tenants/:tenantID/projects | JSON title |
| GET | /starter/tenants/:tenantID/projects/:id | 无 |
| PATCH | /starter/tenants/:tenantID/projects/:id | JSON title、version |
| DELETE | /starter/tenants/:tenantID/projects/:id | JSON version |

成功沿用 `{code:0,data:...,msg:...}`；业务错误使用真实 HTTP 400/401/403/404/409/500。
版本冲突应刷新数据后重试，不能自动覆盖。服务端 500 不回传数据库细节。

## 生产切换

新部署优先使用 [专用starterd交付包](production-delivery.md)，其中固定生产边界、无配置文件secret、header-only本地JWT和最小PG角色检查。以下保留旧入口的兼容配置说明。

复制本地配置为未跟踪的 `server/config.production.local.yaml`，保留实际连接设置，修改：

```yaml
starter:
  environment: production
  legacy-schema-check: true
  legacy-admin: false
  development-tools: false
  bootstrap: false
  projects: true
system:
  db-type: pgsql
  disable-auto-migrate: true
jwt:
  signing-key: "<部署时替换成至少32字节随机私钥>"
```

此段是需要合并进完整配置的覆盖示意，不能直接替代完整 config.yaml。
先在隔离环境创建/显式接管 GVA legacy schema，再执行 Starter 迁移与必要授权，并显式开启 legacy-schema-check。
设定真正的高熵 JWT key；不在容器镜像/仓库中保存实际秘密。
通过 `go run . -c config.production.local.yaml` 或构建的 server 启动。
生产 UI 通过可信 TLS 反向代理发布；开发态 MCP/生成器不对公网提供服务。
MCP 独立配置显式声明 development/tools，并且仅监听 127.0.0.1。

Starter schema迁移不修改 legacy 数据；可选附件导入只新增已显式映射的业务附件，源表/文件不变。升级前备份；发布先迁移，再检查，再启用业务功能。
回退时先关闭 `starter.projects` 并回退应用，保留已迁移的新增表。没有自动 down migration；
删除表属于单独的数据销毁操作。迁移 ledger 不得手动篡改。

## 验证

```bash
cd web
pnpm install --frozen-lockfile
pnpm exec playwright install chromium
cd ..
bash scripts/verify.sh
```

浏览器测试使用 build tag `starter_e2e` 的临时数据库服务，仅监听 127.0.0.1:18888，
Vite 使用 18080。测试账号只存在于该显式测试构建，不包含于普通生产构建。
测试走真实 GVA 密码登录、JWT、启用账号查询、membership 和 SQLite，无外部登录服务。
可用 `PLAYWRIGHT_CHROMIUM_EXECUTABLE=/usr/bin/chromium` 指定已安装浏览器。

PostgreSQL 验证使用独立测试库，账号需要 CREATE SCHEMA 权限；每个用例创建并删除独立 schema：

```bash
cd server
# 设置 STARTER_TEST_POSTGRES_DSN 为专用测试库，绝不使用生产库。
go test -race -count=1 ./internal/starter/... ./middleware ./initialize ./cmd/starterctl ./utils
```

生成新模块与启用工单见 [Git-first 生成与验收](generator.md)。

成员管理启用与独立权限委派见 [租户成员管理](members.md)。

业务附件启用、限制与显式归属导入见 [私有附件](attachments.md)。
客户CRUD与旧数据映射见[客户模块](customers.md)，完整分类见[legacy数据清单](legacy-data-inventory.md)。
legacy离线建表、已有库接管和只读启动检查见 [schema基线](legacy-schema.md)。

CI 必须同时通过 backend / postgres / frontend / keycloak / generated / admin-boundary / members / attachments / provisioning / customers / delivery / evolution / dependencies，汇总检查名称为 `starter-gate`。
仓库管理员应把它设为 main 分支必需检查；工作流文件本身不等于已配置分支保护。
前端 lint 目前覆盖新 Starter 与浏览器测试文件，尚未清理整个上游前端历史 lint 问题。
