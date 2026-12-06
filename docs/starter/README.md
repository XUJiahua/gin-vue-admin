# Agent-native Enterprise Starter

独立 Go/Gin/GORM + Vue 3/Element Plus Starter，源自 gin-vue-admin，保留其版权、品牌与 Go module。
提供项目、工单、客户、私有附件与成员管理，使用一套代码声明导航。账号、业务角色/绑定、membership 与 Manager 委派在数据库实时管理。

从仓库根 [README](../../README.md) 的临时本地启动流程开始。
接手先读 [当前交接](handoff.md)：包含已合并基线、CI证据、验证限制和后续建议。

| 能力 | 维护文档 |
| --- | --- |
| 认证、租户/owner与事务审计 | [架构](architecture.md)、[OIDC](oidc.md) |
| 开户/授权/迁移 | [操作](operations.md)、[账号计划](account-provision.md)、[当前schema](schema-lineage.md) |
| 静态应用与五模块 | [前端应用](frontend-application.md)、[成员](members.md)、[客户](customers.md)、[附件](attachments.md) |
| 离线生成、固定28项与独立14项角色验收 | [生成](generator.md) |
| 历史字节证明与显式业务导入 | [SQL存档](legacy-schema.md)、[数据归属](legacy-data-inventory.md) |
| 角色、矩阵与受限委派 | [角色](roles.md) |
| 独立下游与底座升级 | [演进](evolution.md) |
| 嵌入交付、最小PG权限、备份恢复 | [生产交付](production-delivery.md) |
| 依赖门禁 | [运行依赖](runtime-dependencies.md) |

旧管理控制台、Casbin/active-role、插件、在线菜单/生成器与旧MCP退役；当前平台与租户角色统一在 access 管理。
只保留一个当前模型，新安装与后续追加迁移不读取历史兼容模式。历史SQL字节保留，不自动drop或导入旧授权。
开户、OIDC绑定、member、role/binding与Manager分别明确审批。
