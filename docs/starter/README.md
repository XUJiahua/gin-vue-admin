# Agent-native Enterprise Starter

独立 Go/Gin/GORM + Vue 3/Element Plus Starter，源自 gin-vue-admin，保留其版权、品牌与 Go module。
提供项目、工单、客户、私有附件与成员管理，使用一套代码声明导航。账号、membership 与 manager 委派仍在数据库实时管理。

从仓库根 [README](../../README.md) 的临时本地启动流程开始。

| 能力 | 维护文档 |
| --- | --- |
| 认证、租户/owner与事务审计 | [架构](architecture.md)、[OIDC](oidc.md) |
| 开户/授权/迁移 | [操作](operations.md)、[账号计划](account-provision.md)、[新旧schema lineage](schema-lineage.md) |
| 静态应用与五模块 | [前端应用](frontend-application.md)、[成员](members.md)、[客户](customers.md)、[附件](attachments.md) |
| 离线生成与固定28项验收 | [生成](generator.md) |
| 历史数据与已有库 | [SQL基线](legacy-schema.md)、[数据归属](legacy-data-inventory.md) |
| 独立下游与底座升级 | [演进](evolution.md) |
| 嵌入交付、最小PG权限、备份恢复 | [生产交付](production-delivery.md) |
| 依赖门禁 | [运行依赖](runtime-dependencies.md) |

旧管理控制台、平台角色/Casbin、插件、在线菜单/生成器与旧MCP均已退役。旧库数据与历史SQL/ledger保留，
升级不会自动drop；历史平台角色不转换成租户授权。能力不自动开放；开户、绑定、membership和manager分别显式授权。
