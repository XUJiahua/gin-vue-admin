# 独立schema lineage

Starter foundation major2提供显式 `starterctl install`，只用于空数据库或空schema。
新库的 `starter_v2_schema_migrations` 独立于原legacy与业务ledger；新增accounts SQL按PG/SQLite方言分派，
五模块、会话和证明迁移复用原SQL字节，排除0004平台管理员/插件seed表。

sys_users与jwt_blacklists名称保留，以维持稳定本地账号UUID与subject语义；它们不引入平台角色。
账号只保留离线开户、显示名、密码/启用/软删除与时间戳所需字段，authority_id强制0。
附件/客户导入proof和审计保留，源legacy业务表不会在新库创建。不开在线用户、字典、邮件或增强上传后台。

已有库不运行install，不重写旧ledger，也不自动drop已存在的表/数据。按原33表SQL基线检查/精确snapshot接管后，
继续migrate；旧0004仍作为历史已安装迁移保留，平台授权不转换成membership或manager。
运行时与operator根据显式v2 ledger存在与完整checksum检查分派；未知/修改/pending条目均拒绝。

新安装与旧升级须分别验证PG与SQLite。固定历史hash仅证明字节不可变；独立catalog、索引/约束漂移、
接管snapshot、保留数据和JSON roundtrip测试仍执行。最小PG角色使用runtime-grants.sql按lineage授予ledger读取，
不授予迁移/开户/委派权限；delivery演练验证11种SQL拒绝及整行摘要备份恢复。

升级前必须备份，恢复到独立目标验收后再切换。没有自动down迁移或隐式清理旧数据。
