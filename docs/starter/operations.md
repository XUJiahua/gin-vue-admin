# 操作手册

工具链：Go1.26.10+、Node24、pnpm10.34.8、Python3、Playwright Chromium。
从仓库根README完成临时SQLite首次启动。使用 `corepack pnpm`；仅维护pnpm-lock.yaml。
生产使用嵌入UI的starterd，见 [生产交付](production-delivery.md)。

## Schema与升级

新库使用operator凭据：

```bash
(cd server && go build -o /tmp/starterctl ./cmd/starterctl)
# STARTER_DATABASE_DSN指向专用空库；不向开发工具提供生产DSN。
/tmp/starterctl install -driver pgsql
/tmp/starterctl check -driver pgsql
```

install拒绝已有任何用户表的非空库。显式v2账本为starter_v2_schema_migrations。
已有库保留原lineage；先备份，在隔离副本执行legacy-schema-check，未接管库按
[历史SQL基线](legacy-schema.md)审阅精确snapshot后显式adopt，再执行migrate/check。
不修改历史SQL、checksum或账本，不自动drop，不把平台角色转换为租户授权。原管理API、插件、在线生成、
MCP、平台授权CLI已退役；现存旧数据仍可备份、检查、显式映射导入。

新旧库统一使用 `migrate` 追加其lineage中的迁移。每个账本只接受已知文件及精确checksum。
应用启动不建表、不修复、不seed。升级先备份与迁移，再启动；回退须兼容ledger或在独立库恢复后验收切换。

## 账号与授权

使用[离线账号计划](account-provision.md)，check后审阅SHA，apply只从环境变量读取新密码。
external-only账号不允许密码回退。绑定OIDC与授予membership是独立操作。

```bash
/tmp/starterctl grant -driver pgsql -tenant example \
  -subject 'gva:REPLACE_WITH_REVIEWED_USER_UUID' -read own -write own
```

read/write为none/own/tenant；撤销使用none/none，写入与审计同事务。
成员管理额外需要member-manager-grant；普通数据权限不授予manager。
账号/字典/邮件/旧增强上传管理界面主动退役；没有替代后台。客户和附件导入须显式tenant/owner映射。

## 验证

```bash
(cd web && corepack pnpm install --frozen-lockfile && corepack pnpm exec playwright install chromium)
bash scripts/verify.sh
```

浏览器使用starter_e2e标签的一次性SQLite服务，127.0.0.1:18888；Vite默认18080。
端口占用时用STARTER_E2E_WEB_PORT指定空闲端口；不得结束其他workspace进程或复用未知fixture。
`STARTER_E2E_APPLICATION=1`验证共享应用、键盘/响应式和unknown-auth；其他模块/Keycloak测试见CI配置。

PostgreSQL测试仅使用专用临时集群，测试账号需要CREATE SCHEMA，每例创建/删除独立schema：

```bash
(cd server && go test -race -count=1 ./internal/starter/... ./cmd/starterctl ./cmd/starterd)
```

该命令前设置STARTER_TEST_POSTGRES_DSN；未设置时PG断言不会运行，不能据SQLite结果宣称PG通过。
固定生成验收执行 `bash scripts/verify-generated.sh`，要求clean tracked源码，report目录必须在源码之外。
使用仓库CI的Keycloak job运行真实浏览器登录/撤权。生产交付和恢复使用verify-delivery.py，
真实下游用verify-fresh-application.py与verify-fresh-runtime.py，底座演进用verify-evolution.py。
所有参数和一次性资源约束见各脚本 `--help` 或对应维护手册。

starter-gate必须通过全部backend/postgres/frontend/keycloak/generated/admin-boundary（退役路由证明）/
五模块/delivery/evolution/dependencies检查；仍需独立diff review，不自动合并或部署。
