# 管理域隔离与离线插件初始化（P3-A）

生产legacy数据工具已进一步裁剪，见[legacy-tool-trim.md](legacy-tool-trim.md)。

后续能力：成员管理见[members.md](members.md)，私有业务附件见[attachments.md](attachments.md)，
完整legacy SQL基线/已有库显式接管见[legacy-schema.md](legacy-schema.md)。下文的待办描述为P3-A当时范围。

P3-A 关闭租户业务用户进入 legacy 管理面的路径，并停止已安装插件在路由注册时写库。
这一步不把上游管理表、公告或附件转换为多租户数据；成员管理 UI 和 legacy 全量 DDL/backfill
仍属于后续 P3 工作，生产部署/恢复/最小 DB roles 属于 P4。

## 两个独立的权限域

`starter.legacy-admin` 默认 false。关闭时不挂载旧管理路由、插件、示例上传、导出或本地静态附件。
只保留 Starter 业务/认证、health、GVA login/captcha 和前端初始化判断 checkdb。
已有 tenant membership、GVA 管理员角色或外部 SSO admin role 均不自动开启管理域。

| 身份 | Starter 业务域 | legacy 管理域 |
| --- | --- | --- |
| 匿名 | 认证入口与 health/checkdb | 拒绝 |
| GVA 用户/租户管理员 | 按实时 membership 与 owner scope | 无独立平台 grant 时拒绝，即使有宽泛 Casbin 策略 |
| 平台管理员 | 仍须单独的 tenant membership | 显式开启 legacy-admin + x-token + 启用账号 + 平台 grant + 当前角色 Casbin 策略 |
| OIDC 业务会话 | 绑定本地账号并逐次 introspection | Cookie 不能作为 legacy 凭证；管理入口要求独立 GVA header token |

HTTP Engine 在任何路由注册前安装统一门禁。它按 Gin 实际匹配的 method/route pattern
识别有限的公开和 Starter 路由，其余已注册路径（包括插件、自定义接口、旧 public 组和附件）都需要
平台权限。未分类新路由不会因为开发者把它放进 public group 就变成公开接口。
`/starter` 命名空间属于已认证的 Starter router，新增模块仍须按 AGENTS.md 做独立验收。

管理鉴权顺序：显式 x-token → JWT 校验 → 实时本地账号 → starter_platform_admins →
数据库当前角色 → 当前 Casbin role/path/method 策略。匹配规则保持上游的精确 role/method 与
keyMatch2(path)，平台门禁不使用旧的小时级 enforcer 缓存。数据库角色被同步到 controller 的
claims context，插件重复安装 JWT/Casbin 中间件也不能恢复 token 中的旧角色。
UUID 不唯一时拒绝平台鉴权。平台 grant、角色或策略撤销在下一请求生效；不提供并发请求的 fencing。

管理域只接受 header token，避免浏览器自动携带 Cookie 调用旧 GET 副作用或写接口。
`/api/freshCasbin`、`/sysError/createSysError`、公告公开读取和 token 导出等旧公开路径也经过门禁；
拥有 export token 不能绕过平台权限。授权失败 403，账号/凭证无效 401，授权存储故障 503；
关闭管理域或未知路由返回 404。handler 内部仍保留上游的部分 HTTP 200 错误信封行为。

本地附件仅作为平台管理员下载提供：需要 header 和匹配的 GET Casbin 策略，不支持匿名 img/iframe
或直接 window.open 下载。使用 os.Root 限制读取目录，拒绝目录列表和向目录外的符号链接；
响应强制 attachment + application/octet-stream + nosniff，不能作为同源活动 HTML/SVG 渲染。
反向代理不得另行公开 uploads 目录，否则会绕过 Go 门禁。业务附件系统仍待独立迁移。

## 升级与显式管理员授予

新表由 `0004_platform_admin.sql` 追加：starter_platform_admins、starter_legacy_seeds。
0001–0003 保持不变，已有业务与 legacy 记录/Casbin 策略不会被改写。平台授权初始为空，
**已有 GVA 管理员不会自动回填**，升级前需要安排独立的 operator 授权。
本阶段平台 schema 支持 PostgreSQL/SQLite；仓库保留的旧 MySQL 示例连接不能直接用于这个 Starter。
使用本地 development 配置时，也需要先将 system.db-type 及对应连接改为 pgsql 或 sqlite。

1. 备份数据库和附件，在隔离环境验证已有 GVA schema/账号；新库仍使用受控的上游初始化。
2. 用独立 operator 凭据执行迁移；不要向日常应用账号授予建表能力。
3. 如需要补齐已安装插件 metadata，显式执行下面的 legacy-plugins 命令。
4. 选定已有且启用的本地账号，离线授予平台身份；其 GVA 角色仍需相应 Casbin 策略。
5. 默认业务部署设置 legacy-admin: false；需要管理入口时才显式开启，并限制管理网络访问。
6. 重启并验证业务用户拒绝路径、实际管理员可访问路径和业务权限未变化。

```bash
cd server
go build -o /tmp/starterctl ./cmd/starterctl
# STARTER_DATABASE_DSN 使用同一个已准备的 GVA 数据库；不要提交实际凭据。
/tmp/starterctl migrate -driver pgsql
/tmp/starterctl check -driver pgsql
/tmp/starterctl legacy-plugins -driver pgsql -ack-legacy-metadata
/tmp/starterctl admin-grant -driver pgsql -subject 'gva:REPLACE_WITH_EXISTING_USER_UUID'
# 撤销不依赖目标账号仍然启用；不存在默认平台管理员。
/tmp/starterctl admin-revoke -driver pgsql -subject 'gva:REPLACE_WITH_EXISTING_USER_UUID'
```

grant/revoke 与审计同事务，审计失败回滚。每次操作递增版本；CLI 不自动授予 tenant membership、
GVA 角色或 Casbin 策略，也不创建用户。不提供平台授权 HTTP API。
若使用 development/bootstrap 初始化旧数据库，初始化后须离线迁移并重启，才能使用管理入口。

生产业务部署覆盖示意（合并到完整配置）：

```yaml
starter:
  environment: production
  legacy-admin: false
  development-tools: false
  bootstrap: false
  projects: true
  modules: [workorders]
system:
  db-type: pgsql
  disable-auto-migrate: true
```

需要保留 legacy 管理入口时，仅将 legacy-admin 显式设为 true；生产依然禁止 development tools 和 bootstrap。
本地开发样例同样默认关闭 legacy-admin/bootstrap。需要上游初始化时，只在隔离的 development 配置
中显式设置 legacy-admin: true、bootstrap: true 和 pgsql/sqlite 连接；初始化后离线迁移、授权并重启。
回退时先关闭 legacy-admin；保留新增表和 ledger。回退到 P3-A 之前的二进制会失去新门禁，
必须同时隔离旧管理路由，不能仅依赖新增表中管理员已被撤销。

## 插件 metadata 的离线计划

auto/announcement 的 Register 只注册路由并登记纯内存工具目录，不调用 API/menu/dictionary/Gorm 初始化。
旧插件查询/移除所需的 API/menu 内存目录仍然登记，不依赖 DB。
旧 helper 保留给上游开发兼容，不作为运行时初始化入口；旧 core DDL 仍需后续迁移。
Casbin 的旧 policy editor adapter 也关闭自动建表，且克隆 DB handle 后再配置，避免并发修改共享句柄。

显式 seed 源在 `server/internal/starter/legacyseed/installed-plugins-v1.json`，包含当期
57 个 API、15 个菜单。它不是生成器结果，也不从运行时插件代码动态取值。以后修改应追加新版本，
不能改写已经应用的计划及 checksum；未来插件更新需要单独审查并交付对应迁移/seed。
当前两个插件的 dictionary 为空，不创建默认字典/账号/权限。

seed 只补缺失记录：API 以 path+method、菜单以 name 查找；已有描述、component、父节点与自定义排序均保留。
新菜单用 parentName 查实际数据库 ID，公告父项为 plugin，自动化子菜单父项为 AutoRoot，无固定 ID=9。
缺少 parent 会整批回滚，要求已有 legacy schema/基础菜单先初始化；不在 seed 内偷偷造 core schema。
57/15 是源计划条目数，已有数据上的实际插入数可能更少。

整个 seed、checksum ledger 和审计在同一事务中；重复应用为 no-op；ledger checksum 不同拒绝。
PostgreSQL 使用事务 advisory lock 串行化，SQLite 只支持单 operator 离线执行。
不会创建或改写角色策略/菜单授权关系，不会自动授予所有用户菜单。

## 验证证据与剩余范围

`initialize/starter_admin_boundary_test.go` 用真实 JWT、账号、平台授权和 Casbin 数据验证：
默认关闭、可配置前缀、139 条旧路由拒绝、遗漏权限的新路由、实时撤权/角色/策略、cookie 拒绝、
controller 角色更新、重复 UUID、附件逃逸、授权存储故障。
测试将 DB 设置为禁止写入，并记录 Create/Update/Delete/Exec 尝试次数，要求真实 Routers 启动与授权均为 0 次。
PostgreSQL job 同时覆盖这些初始化测试、离线 seed、CLI 和 adapter；新库重放与已有 metadata 补齐分别验证。

所有浏览器 fixture 现在使用真实 initialize.Routers。admin-boundary 额外检查普通业务用户拒绝、
平台 header 成功且真实登录 Cookie 单独访问被拒绝；原 GVA、Keycloak 与生成工单用例继续回归。
新 job 与 backend/postgres/frontend/keycloak/generated 一起进入 starter-gate。

P3-A 仍不包含：完整 legacy SQL DDL 版本化、已有业务数据 tenant backfill、成员管理 UI、
安全的业务上传/下载、legacy SQL 导出/URL 导入能力的进一步裁剪、生产 DB roles/部署演练、依赖漏洞升级。
legacy 管理员依然是高信任角色，旧管理功能不能直接当成租户能力；此前的 65 项前端 dependency audit 告警仍需后续处理。
