# 当前唯一 schema

新库以 `starterctl install` 安装唯一当前 manifest，拒绝已有用户表/数据的数据库。
物理 ledger 名 `starter_v2_schema_migrations` 和 accounts SQL 的 v2 文件路径是保留的历史命名，
不是运行模式或双 lineage 分派。runtime/CLI 均只接受当前 manifest 的完整已知 checksum。
后续 schema 变化使用 `migrate` 离线追加；启动仅 Check，不建表、seed、修复或接管。

0010_access_roles 追加成员 enabled/generation 与角色、逐 key grants、绑定、固定行政 profile、Namespace revision、审计 detail。
当前安装排除已退役0004平台管理员产品表；sys_users.authority_id 仍强制0，不能作为 active-role 指针。
角色来源只有本地 access 模块，不导入旧 Casbin/role、外部 roles、历史平台 grant 或 tenant 资格 snapshot。

历史 SQL/contract 文件逐字保留并有固定 hash；它们只证明字节不可变，不宣称完整 schema 语义。
当前独立 catalog/关键复合索引/唯一与CHECK/FK测试、startup漂移/只读检查和真实 PG 最小权限/恢复提供独立证据。
SQLite driver DSN 在每个连接启用 foreign_keys，starterdev/e2e 的当前 schema 真入口均测试连接回收与事务孤儿拒绝。
生产 starterd 使用 PostgreSQL 池，无此 SQLite 单连接设置。

用户确认产品尚未投入使用，因此旧一次性测试库明确重建，不提供历史升级互通、adopt或旧授权回填。
不会自动 drop/清数据，不覆写历史 checksum/ledger。离线客户/附件导入仍须显式审阅 tenant/owner 映射。
每次迁移前备份；恢复到独立目标后检查完整 ledger、全部表内容及实际角色/业务行为，再审阅切换。
