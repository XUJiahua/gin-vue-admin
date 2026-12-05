# P3-B2c：租户客户与显式旧客户迁移

实施前范围：origin/main新worktree快进PR #9；独立stacked PR。
新增默认关闭的客户name/phone CRUD UI/API，tenant/owner实时membership、版本/审计、删除tombstone；
旧exa_customers只读scan、逐项显式tenant/owner/source哈希计划、整批导入与幂等重放。
不包含：猜测真实tenant映射、改写旧表、在线SQL/导入、手机号验证服务、全量企业CRM、生产真实数据迁移。

| AC | 验收 |
| --- | --- |
| CU-01 | customers默认false且依赖projects，静态业务入口；旧/customer始终不作生产业务API |
| CU-02 | Principal+唯一启用账号+实时membership；tenant/owner先于分页；无admin/manager绕过 |
| CU-03 | 仅name/phone/version DTO，有界严格输入，服务端UUID/tenant/owner；手机号不进入URL/审计/SQL参数日志 |
| CU-04 | 创建/修改/软删除与审计同事务；version冲突；撤权/禁用下次请求拒绝；无恢复入口 |
| CU-05 | scan只读、有界游标，只返回ID、历史owner/role提示、源hash与valid，不输出姓名/电话 |
| CU-06 | 显式plan映射与精确raw plan SHA，源内容/历史owner字段/时间漂移拒绝；不按旧角色推断tenant |
| CU-07 | 目标owner须已有有效账号与读取membership；元数据/ledger/audit整批原子，源表不改 |
| CU-08 | 同映射重放幂等；改映射拒绝；保留业务编辑，不复活删除目标，源删除/变动及缺目标拒绝 |
| CU-09 | SQLite/PG权限/事务/输入/源/幂等矩阵，真实导入fixture及客户浏览器CRUD、只读、切租户、版本冲突 |
| CU-10 | 原浏览器、Keycloak客户权限、全量Go/lint/build/生成重放纳入gate |

权限沿用shared none/own/tenant；创建始终当前Principal；改tenant/owner无HTTP入口。
导入仅operator CLI，历史sys_user_id/sys_user_authority_id只是需审阅的提示，不授予权限。
Schema追加0008_customers.sql，既有0001–0007不改；库存候选顺延0009；工单生成源码不改。
