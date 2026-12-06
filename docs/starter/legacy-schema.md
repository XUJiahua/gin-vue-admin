# 历史 SQL 字节存档

`server/internal/starter/legacyschema/sql` 与两个 contract JSON 保留原字节。
固定 SHA 测试只证明历史字节未修改；当前 schema 的 catalog/约束/漂移证明在 migrate/access/runtime 测试中独立执行。

本产品尚未投入使用，执行范围已经收敛为唯一当前安装。legacy-schema-check/apply/adopt 命令、
旧 schema 接管/快照升级实现与旧角色导入均退役；不是安装或恢复入口。
旧命令在打开数据库前明确拒绝，不能误建旧产品表。历史表存在时 install/migrate 不会静默接管或改变其数据。

当前安装见 [schema](schema-lineage.md) 与根 README；备份恢复见 [生产交付](production-delivery.md)。
需要导入独立的旧客户或附件源快照时，使用对应的显式映射计划；不恢复整套旧管理产品或隐含授权。
没有自动删表、数据清理、历史 SQL 覆写或 down migration。
