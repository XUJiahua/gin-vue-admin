# 生产交付（P4）

本项目生产入口统一为内嵌真实 Vue dist 的 Go `starterd` 与单一 scratch 镜像。
不发布独立前端/Nginx镜像；CentOS7二合一、旧server镜像及其Compose/Kubernetes模板已退役。
`make build` 生成发布包，`make image`/`make images` 构建同一个Starter镜像，不创建外部部署。
开发使用 Vite 代理 Go API，无需 Nginx。生产 HTTPS 由部署平台的网关/负载均衡等入口终结，
不要求安装 Nginx；可信代理规则仍需按实际入口配置。详见 [部署入口](../../deploy/README.md)。

`starterd` 是独立的生产业务进程。固定 production、PG、/api、header-only本地JWT、
嵌入前端、所有Starter模块，不加载上游开发启动器、管理员工具、HTTP迁移或默认账号。
只读schema检查通过才监听；离线操作继续使用 `starterctl` 与独立owner凭据。

## 构建与运行

```bash
(cd web && pnpm install --frozen-lockfile)
bash scripts/build-starter-release.sh
(cd starter-release && docker build -t starter:review .)
# 用secret manager注入下列环境变量，不写入镜像、仓库、命令行或日志。
# STARTER_DATABASE_DSN: PostgreSQL URL，运行账号，sslmode=verify-full，必要时sslrootcert。
# STARTER_JWT_KEY: 独立随机32..256字节；STARTER_OBSERVE_TOKEN: 另一独立随机32..256字节。
# STARTER_PUBLIC_URL: https://实际域名，无尾斜杠；STARTER_LISTEN: 0.0.0.0:8080。
docker run --read-only --cap-drop=ALL --security-opt=no-new-privileges \
  --env STARTER_DATABASE_DSN --env STARTER_JWT_KEY --env STARTER_OBSERVE_TOKEN \
  --env STARTER_PUBLIC_URL --env STARTER_LISTEN -p 127.0.0.1:8080:8080 starter:review
```

TLS反向代理须覆盖全站，保持Host/Origin。默认不信任转发IP；仅在需要时以
`STARTER_TRUSTED_PROXIES` 指定可信代理CIDR，入口代理必须覆盖外部传入的转发头。
可选 `STARTER_OIDC_CONFIG` 是只读、<=32KiB的StarterOIDC JSON配置文件，
值仅包含issuer/client-id与secret环境变量名称；public-base-url由部署origin覆盖为/api。
CA文件可只读挂载；不需要可写uploads或本地数据库目录。
`STARTER_LOOPBACK_TEST=1` 仅容许listen/public/DB均loopback、HTTP+sslmode=disable的隔离CI；
不能用于对外部署。专用入口关闭JWT滑动续期，密钥轮换会使原本地会话失效。
单次会话最长1小时；退出写入DB黑名单，各实例下次请求实时查库，查库失败503。
登录验证码计数保存在单实例内存；公网入口还需部署侧限流，容量/DoS与高可用不在本阶段承诺内。

## 数据库与升级

使用独立owner与app角色，app必须NOSUPERUSER/NOCREATEDB/NOCREATEROLE/NOINHERIT/NOBYPASSRLS，
且不拥有数据库/schema/表、不属于owner角色。专用库public schema归owner，PUBLIC无CREATE。
新空库用owner执行 `starterctl install`；已有当前库仅追加migrate，不接管历史产品schema。执行必要的开户与授权后，再执行：

```bash
psql "$OWNER_DSN" -v ON_ERROR_STOP=1 -v app_role=your_app_role -f deploy/starter/runtime-grants.sql
```

这是专用库的固定权限清单，会撤销app在public现有表/sequence上的权限再重授。
owner由部署secret隔离；不注入HTTP容器。运行时可管理经manager委派的普通membership，
可在固定profile上限/精确行政role白名单内管理role/binding，不能修改profile/首位bootstrap/Manager grant、创建账号、绑定外部身份或修改migration/import/provision证明。
审计仅INSERT和关联列SELECT；全局审计读、备份由operator完成。
当前manifest保留历史SQL字节并追加0010角色/代次/审计detail。生成模板复用窄audit.Event。
最小权限同时覆盖普通业务和受限授权管理：app仅可更新Namespace revision，不可写bootstrap/version/profile或硬删role/binding。
整库恢复必须包括角色、逐key grants、profiles、bindings、generation和授权审计detail，不能只比行数。

先备份，再离线迁移/权限变更，再启动新版本。旧二进制拒绝未知migration；回退须使用
与当前ledger兼容的构建，或在独立目标恢复备份，经确认后切换；没有自动down/删表脚本。

## 运行接口

| 接口 | 行为 |
| --- | --- |
| / | 真实嵌入前端，默认业务登录，无自动授权 |
| /api/health | 独立liveness，不访问数据库 |
| /readyz | 2秒预算，DB/ledger/必需store与INSERT权限检查；失败只返回503 unavailable |
| /metrics | 独立X-Starter-Observe-Token；无业务JWT替代，代理不得公开注入此token |
| 所有请求 | 服务端X-Request-ID，合法traceparent关联；脱敏method/匹配route/status/时长JSON日志 |

指标标签只使用有界method、注册route pattern、status，无tenant/owner/URL参数。
traceparent仅作为关联信息，不参与身份/权限。请求ID不接受客户端覆盖。
指标是进程级counter/histogram，重启归零；不导出trace到外部collector。
所有未知静态路径返回404，不将任意路径重写成index；CSP限制同源脚本/连接与禁止嵌入。

```bash
# 明确选一个tenant或-global-audit，最多100条，按created_at/id游标读取。
STARTER_DATABASE_DSN="$AUDITOR_DSN" starterctl audit-read -tenant example -limit 100
STARTER_DATABASE_DSN="$AUDITOR_DSN" starterctl audit-read -global-audit -after-event UUID -limit 100
```

## 验证与恢复演练

必须检查：backend/postgres/frontend/keycloak/generated/admin-boundary/members/attachments/provisioning/customers/delivery与starter-gate全部通过。

`scripts/verify-delivery.py` 只在显式隔离CI容器执行：固定测试库/角色、真实release与
非root只读容器、最小权限拒绝、事务audit故障回滚、schema故障readiness、
pg_dump/pg_restore到另一测试库、原账号登录/附件字节/身份与授权/审计核对。
浏览器直接访问该生产构建，无Vite。制品保留manifest/SHA256SUMS、演练报告、合成备份与日志。
备份含账号hash和会话数据；真实环境须独立加密/访问控制/保留策略，不能照搬公开CI制品上传。
发布脚本固定SOURCE_DATE_EPOCH/trimpath/buildid；同一依赖/工具链/Linux架构可重放构建，
CA bundle随构建环境变化并在manifest明确哈希，不宣称跨操作系统完全一致。
CI验证不等于实际环境上线：仍需目标基础设施、域名/TLS、secret引用、真实映射、备份目的地、
资源/容量与运行责任人，以及人类review/合并。此阶段不创建这些资源、不发布到registry。
