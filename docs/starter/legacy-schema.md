# legacy SQL 基线与显式接管（P3-B2b1）

当前 core/example、自动关联、Casbin、auto/announcement 插件共 **33表、289列、32个显式索引**，
以 PostgreSQL / SQLite 两套已审阅 SQL 与结构合同提交在
`server/internal/starter/legacyschema/`。包括插件 JSON 字段、关联表复合主键和 Casbin 唯一索引。
遵循上游配置，不新增 legacy 外键；角色表另有重复其主键的 UNIQUE 约束。
这是 legacy schema 基线，不给旧业务数据补 tenant/owner，也不改变 legacy 管理域权限。

## 三种离线操作

| 命令 | 作用与权限 |
| --- | --- |
| legacy-schema-check | catalog只读预检；检查已知列/PK/类型长度/null/default/自动键/必要索引；无需写库权限 |
| legacy-schema-apply | 仅在基线表全部不存在时创建固定 SQL；适用于空库或只有 Starter/自定义表的库；需建表权限 |
| legacy-schema-adopt | 仅接管已兼容的现有结构；必须提交刚审阅的 snapshotSha256；只写独立 ledger |

三者不接受远程 SQL、模型名、表名或 schema 片段；没有 HTTP 写入口。
`starter_legacy_schema_migrations` 记录版本、SQL+合同 SHA-256、接管/创建方式、当时物理快照 SHA 和时间。
业务 `migrate/check` 仍使用独立 ledger；0001–0006不变，legacy基线不占用业务migration编号。
不创建或授予用户、角色、菜单、Casbin 策略、tenant membership或平台权限。
SQL保留上游表默认值（如authority_id=888），这不代表已创建该角色或授予任何权限。

### 新库

先备份并选定隔离演练库，使用独立 operator 凭据。数据库本身须事先建立；CLI不建database、不回写配置。

```bash
cd server
go build -o /tmp/starterctl ./cmd/starterctl
# 用 secret manager 或安全终端设置 STARTER_DATABASE_DSN，绝不提交实际凭据。
/tmp/starterctl legacy-schema-apply -driver pgsql
/tmp/starterctl legacy-schema-check -driver pgsql
/tmp/starterctl migrate -driver pgsql
/tmp/starterctl check -driver pgsql
```

SQLite把driver改为sqlite，DSN必须为目标绝对文件路径。当前只支持默认表名；不支持prefix/singular配置。
PG使用current_schema/search_path定位目标schema，操作员必须固定正确的database/schema。
空结构的check输出诊断JSON并非零退出；它不会顺便建表。
任一基线表或同名view已存在时apply拒绝，不跳过它继续建其余表。
已有受管基线重放apply是no-op；未知/篡改/空ledger拒绝，不自动修复历史。

此步骤完成schema，不创建账号。已有GVA库保留原账号；全新应用使用后续[离线业务账号计划](account-provision.md)
显式开户并独立授权。上游legacy基础数据初始化仍仅在隔离development/bootstrap中可用，生产不开放该HTTP入口。
不把DDL完成解释为默认管理员已可登录。

### 已有库：先检查，再确认接管

```bash
/tmp/starterctl legacy-schema-check -driver pgsql > /secure/legacy-schema-report.json
# 审阅 status、issues、tables、extraObjects、baselineSha256、snapshotSha256。
# 只有 compatible=true 的 unmanaged 库可首次接管；差异须另行审阅修复并重跑check。
/tmp/starterctl legacy-schema-adopt -driver pgsql \
  -snapshot-sha256 '<exact-current-snapshotSha256-from-reviewed-report>'
/tmp/starterctl legacy-schema-check -driver pgsql
```

check的status：empty（无基线表）、unmanaged（结构兼容但无ledger）、managed（结构和ledger均有效）、
drift（缺表、差异、错误对象类型或未知/篡改ledger）。empty/drift时CLI输出诊断JSON并非零退出；
unmanaged/managed为零。运行时只接受managed。输出为单个JSON，不附加“操作完成”文本。

接管会在事务中再次检查结构与快照哈希；即使新增的是允许的扩展列/索引，旧哈希也被拒绝。
相同物理快照重复接管为no-op；源表/账号/策略/业务记录/主键与序列当前值不改写。
快照不读取行值，也不冻结业务数据；SHA用于绑定所审阅的结构，不是数据库身份或数据备份证明。
PG快照包含namespace；相同结构的不同SQLite库可能得到相同SHA，操作员仍须核对目标DSN。

check返回目标33表的实际列、索引及结构信息，也列出额外对象名称；不会删除扩展表、列、索引或已有约束。
“兼容”表示已知基线合同满足，不表示所有自定义约束/触发器/RLS/扩展列都适合应用写入。
例如扩展NOT NULL无默认列或额外UNIQUE可能限制插入，应在审阅报告和业务演练时另行验证。
现有FK/check/trigger的完整语义、数据库roles/grants、数据约束满足性、序列当前值、view定义、RLS和扩展表内容
不属于本次合同验证；不能把绿色check当作完整数据库安全审计或任意历史版本的自动升级保证。
无自动ALTER、删列、重写、索引补齐或未知版本猜测。部分旧库可能需要先走独立的修复migration PR。

## 启动校验与一致性

迁移或接管后，在完整应用配置中启用：

```yaml
starter:
  legacy-schema-check: true
system:
  db-type: pgsql
  disable-auto-migrate: true
```

应用在注册路由前只读检查结构和ledger；未迁移/未接管/漂移时拒绝启动。该开关为兼容旧部署默认false，
新部署及完成接管的部署应显式开启。启用时拒绝非PG/SQLite、prefix/singular和自动迁移配置。
关闭它不会关闭现有业务migration检查或其他权限边界，但也不会获得legacy结构保证。

PG离线写命令用事务advisory lock串行操作，并以SHARE ROW EXCLUSIVE锁住已存在目标表，临时阻止其写入和DDL。
在维护窗口执行，避免阻塞业务请求；不提供包含全部数据的备份快照。
SQLite要求单operator、停止其他schema写入。只读check不锁全库，在线并发DDL可能改变报告；apply/adopt会重验。
DDL、全部索引与ledger同事务，任何失败整批回滚；同名索引冲突不会变成部分成功。

回退时先回退应用配置/版本，保留基线表及ledger；没有自动down migration。恢复演练应包含全部legacy/Starter数据、
两个migration ledger、角色/策略及附件的一致性备份。不要手工删除/篡改ledger绕过漂移检查。
未来模型变化需追加migration并更新当前合同；已发布SQL基线不能重写。

## 验证

模型清单仅在`models_test.go`中用于DryRun构建与已提交SQL逐字节比较，不进入生产schema执行路径；
同时检查core/auto模型别名一致，并用AST核对core注册表与已安装插件Gorm注册中的模型；新增注册模型遗漏会使CI失败。
新表或注册表清单变化需要更新显式清单并审阅；不自动推断用户生成表。
测试覆盖新库/已存在库、只读DB、接管/重复执行、各类schema漂移、扩展哈希变化、索引冲突、ledger故障和真实JSON模型读写。
真实Routers在禁止写入的SQLite/PG下启动（含legacy管理域），缺ledger/缺表/错误索引拒绝启动且写尝试为0。
所有六组浏览器fixture使用本基线SQL和启动check，保留真实GVA/Keycloak/成员/附件/工单验收；PG16重跑集成测试。

本阶段没有对实际用户数据库执行建表、接管或数据迁移。其余旧业务显式tenant backfill、高风险legacy功能裁剪及
其余legacy基础数据配置与凭据生命周期流程仍待后续实现；P3-B2整体尚未完成。
