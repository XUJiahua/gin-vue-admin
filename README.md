# Agent-native Enterprise Starter

基于 [gin-vue-admin](https://github.com/flipped-aurora/gin-vue-admin) 的独立企业应用 Starter，
使用 Go/Gin/GORM 与 Vue 3/Element Plus。提供项目、工单、客户、私有附件、成员管理五个模块，
统一工作台、代码声明导航、动态业务角色、实时租户边界和事务审计。

开发定义 permission keys 与服务端检查；运行时配置业务角色矩阵和用户角色。membership 限定 tenant/owner 上限，成员管理另需独立 Manager 委派。登录不会自动授权。
账号通过离线计划创建，模块通过 Git 和离线生成器交付。生产交付是嵌入 Vue 的 starterd；
本地开发是 starterdev + Vite。静态“角色与授权”入口统一管理平台与租户作用域；没有在线菜单配置、插件安装或在线代码生成后台。

## 本地启动

要求 Go 1.26.10+、Node 24、corepack/pnpm 10.34.8、Python 3。以下命令只操作新建的临时 SQLite 数据库。
克隆本仓库后，从仓库根目录使用 bash 执行：

```bash
cd web
corepack pnpm install --frozen-lockfile
cd ..
export STARTER_DEV_ROOT="$(mktemp -d)"
export STARTER_DATABASE_DSN="$STARTER_DEV_ROOT/starter.sqlite"
export STARTER_JWT_KEY="$(python3 -c 'import secrets; print(secrets.token_hex(32))')"
(cd server && go build -o "$STARTER_DEV_ROOT/starterctl" ./cmd/starterctl)
"$STARTER_DEV_ROOT/starterctl" install -driver sqlite
cat > "$STARTER_DEV_ROOT/first-account.json" <<'JSON'
{"format":"starter-account-provision/v1","uuid":"10000000-0000-4000-8000-000000000001","username":"firstuser","nickname":"First user","mode":"local-password"}
JSON
"$STARTER_DEV_ROOT/starterctl" account-check -driver sqlite -plan "$STARTER_DEV_ROOT/first-account.json"
```

检查输出的 subject、username、mode 与 planSha256，并阅读 contracts/access 下两个示例计划的完整角色/委派范围。
以下段落只用于此临时数据库的首日初始化，读取密码并按精确 SHA 显式应用三个计划：

```bash
read -r -s -p 'New account password (12..72 bytes): ' STARTER_ACCOUNT_PASSWORD
export STARTER_ACCOUNT_PASSWORD
plan_sha=$(sha256sum "$STARTER_DEV_ROOT/first-account.json" | cut -d ' ' -f 1)
"$STARTER_DEV_ROOT/starterctl" account-apply -driver sqlite -plan "$STARTER_DEV_ROOT/first-account.json" \
  -plan-sha256 "$plan_sha" -password-env STARTER_ACCOUNT_PASSWORD
unset STARTER_ACCOUNT_PASSWORD
# These finite example plans name the exact account, namespace, role keys and delegation ceilings.
cp contracts/access/local-example.json "$STARTER_DEV_ROOT/tenant-access.json"
cp contracts/access/platform-example.json "$STARTER_DEV_ROOT/platform-access.json"
for access_plan in "$STARTER_DEV_ROOT/tenant-access.json" "$STARTER_DEV_ROOT/platform-access.json"; do
  "$STARTER_DEV_ROOT/starterctl" access-check -driver sqlite -plan "$access_plan"
  access_sha=$(sha256sum "$access_plan" | cut -d ' ' -f 1)
  "$STARTER_DEV_ROOT/starterctl" access-apply -driver sqlite -plan "$access_plan" -plan-sha256 "$access_sha"
done
(cd server && go run ./cmd/starterdev)
```

保持该终端运行。在另一个终端从同一仓库启动前端：

```bash
cd web
corepack pnpm exec vite --host 127.0.0.1 --port 28080 --strictPort --mode development
```

打开 http://127.0.0.1:28080/#/starter，使用 firstuser 和刚设置的密码登录。选择 example 租户，
打开项目管理，新建、修改与删除；客户、工单和私有附件同样限本人数据。
角色与授权页可创建业务角色、编辑矩阵、预览持有人影响、分配给其他有效成员；成员管理可创建和停用成员。
此例由显式离线计划同时审批首位行政角色、Manager 与本人业务角色，不存在默认超级管理员。
管理员不能在线给自己新增业务权限；先向另一位有效账号明确分配行政角色，再由第二管理员审批。
平台角色不绕过 tenant membership，重新启用成员不会复活旧角色绑定；需显式重新审批。
不要将此临时开发配置用于生产。

## 开发与交付

- [操作手册](docs/starter/operations.md)：迁移、开户、授权及测试。
- [架构](docs/starter/architecture.md)与[OIDC](docs/starter/oidc.md)：认证与租户边界。
- [离线生成](docs/starter/generator.md)：manifest、精确重放和固定28项验收。
- [生产交付](docs/starter/production-delivery.md)：`make build`、最小 PostgreSQL 权限、备份恢复。
- [底座演进](docs/starter/evolution.md)：独立下游应用和升级验证。
- [贡献规则](CONTRIBUTING.md)与[Agent 规则](AGENTS.md)。

验证：`bash scripts/verify.sh`。PostgreSQL、Keycloak、下游安装、delivery 与 evolution 需要手册所列的一次性环境。

## 许可与上游

版权所有方：flipped-aurora 开源团队；版权持有公司：北京翻转极光科技有限责任公司。
本项目遵循 [Apache License 2.0](LICENSE)，使用、修改和分发时保留适用的版权、专利、商标与归属声明。
保留 gin-vue-admin 品牌；[软件著作权证书](https://www.gin-vue-admin.com/copyright.pdf)。
授权版功能或官方商业支持请通过[商业授权页面](https://plugin.gin-vue-admin.com/license)获取；
剔除授权标识需购买商用授权。本 Starter 的文档与离线工作流不构成上游授权版功能承诺。
