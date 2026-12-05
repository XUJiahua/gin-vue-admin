# P3-B2b1：legacy 完整 schema 基线与显式接管

实施前范围：origin/main 新 worktree 快进到 PR #6，独立 stacked PR。
为仓库已有 core/example/关联/Casbin/已安装 auto+announcement 表提交 PostgreSQL/SQLite SQL 基线，
离线 legacy-schema-check/apply/adopt，已有库先只读报告再原始报告哈希确认接管；可选启动只读校验；
全套浏览器 fixture 使用真实 SQL 基线，不再 AutoMigrate。
不包含：自动 ALTER/修复任意旧库差异、任何默认用户/角色/权限 seed、其他旧业务 tenant backfill、
新 HTTP 迁移入口、实际生产数据迁移、其余数据库方言、用户自定义生成表。

| AC | 验收 |
| --- | --- |
| LS-01 | SQL/manifest 为已提交审阅的按方言版本化文件，独立 checksummed ledger；无生产 AutoMigrate |
| LS-02 | 空库 apply 创建完整基线及 ledger，整批原子、重放安全、未知/篡改版本拒绝 |
| LS-03 | 任意已存在基线对象时 apply 拒绝且不留部分表；已有库走单独 adopt，不自动 ALTER |
| LS-04 | check 严格只读，返回各表缺失/结构差异、schema 状态、可审阅 snapshot SHA；错误不含连接秘密 |
| LS-05 | adopt 要求精确当前 snapshot SHA 和匹配基线；只写 ledger，不改 legacy schema、数据或权限 |
| LS-06 | PK、列类型/长度、nullable/default、必要索引/唯一性纳入合同；扩展表/列/索引不被删除或误称已迁移 |
| LS-07 | SQL/manifest覆盖 core/example/自动关联/Casbin/已装插件，模型变化触发测试失败，不静默失配 |
| LS-08 | opt-in 启动校验不写库，缺 ledger/缺表/漂移拒绝启动，生产自动迁移仍禁止 |
| LS-09 | PG advisory lock / SQLite 单 operator；DDL/ledger故障无部分成功，篡改/并发变更拒绝 |
| LS-10 | SQLite/PG16真实测试；全浏览器从 SQL 基线启动、业务隔离和 Keycloak 回归、生成重放、gate 全绿 |

权限：只供 operator CLI；无 HTTP schema 写入口；check 允许只读凭据；apply/adopt 需部署凭据。
应用不授予租户权限/平台权限/角色，也不创建默认账号。已有记录数据/软删除/主键/序列不得重写。
Schema：独立 starter_legacy_schema_migrations ledger，business migrations 0001–0006 保持不变。
验证：scripts/verify-backend.sh；PostgreSQL suites；npm lint/build、全部六组 E2E；verify-generated.sh。
