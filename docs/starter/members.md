# 租户成员与 Manager

成员资格定义 tenant/owner 数据硬上限，不单独授权业务操作。业务还需本地角色 permission keys。
成员管理要求有效账号/member/current-generation binding、members.read/manage、固定行政 profile 及独立 Manager grant。
平台角色、普通 business role 或外部 Keycloak role 都不能默默获得 Manager；详情见 [角色](roles.md)。

首日由根 README 的有限离线 access-check/apply 计划显式 bootstrap。
普通 `grant -tenant ... -subject ... -read own -write own` 只改已初始化租户的 membership，不增加 role 或 Manager。
none/none 表示 CLI 撤销；零数据行政成员需 enabled=true 的显式 access 计划，不靠 CLI 猜测。

Manager 交接先离线授新、用新账号验证成员 API，再撤旧：

```bash
/tmp/starterctl member-manager-grant -driver pgsql -tenant example -subject gva:REVIEWED_NEW_MANAGER_UUID
# 新账号还需有效member/行政role/profile，真实调用成员列表与受限写入后，才能撤旧。
/tmp/starterctl member-manager-revoke -driver pgsql -tenant example -subject gva:REVIEWED_OLD_MANAGER_UUID
```

所有 CLI/HTTP 写都在 Namespace 锁后重读资格/最后管理员。最后合格行政管理员或 Manager 不能被撤尽；
授予 Manager 本身不会创建角色或数据权，旧 binding/generation 不会借此恢复。审计与变更同事务。

## UI 与 API

静态成员页 `/#/starter/members` 根据最终 capabilities 显示；零数据 Manager 可管理而无业务入口。
输入可信的已开户账号标识，选择 enabled、读取/写入上限，并确认影响全部业务模块。
首次 create/re-enable 不要求目标写前已有 enabled member，仍须 live 唯一账号、精确 tenant、post-image ceiling 和新增有效权限检查。
不能给自己扩展范围，不能用成员编辑绕过角色与委派。

| 方法 | 路径 | 输入 |
| --- | --- | --- |
| GET | /starter/tenants/:tenantID/members | limit 1..100、offset 0..100000；只本租户 |
| POST | 同上 | subject、enabled、readScope、writeScope、ackSharedPolicy=true |
| PATCH | 同上/:subject | enabled、readScope、writeScope、version、ackSharedPolicy=true |
| DELETE | 同上/:subject | version、ackSharedPolicy=true |

读取/写入上限均 none/own/tenant。未知/重复字段、body tenant/owner/role、尾随JSON拒绝；失效版本409。
停用递增 generation，历史 binding 保留并失效；重新启用不会复活，角色页需显式重新审批。
可撤销 disabled/deleted 目标，不豁免 actor 权限、委派、version、审计与最后管理员保护。

tenant 与 platform access 及 members 使用统一不可变管理凭据策略：本地必须 x-token（GET也拒绝环境Cookie），
OIDC外部Cookie每次 introspection/live-account，写操作精确 Origin，无效外部Cookie不回退本地JWT。
业务开发组保留本地Cookie只读策略；它不会传入管理组。

验证包括首次create、dormant role合法编辑、重新启用旧binding不活、单profile ceiling/跨tenant/self-raise/stale/审计回滚，
以及双管理员审批、Manager授新→验新→撤旧和PG并发最后管理员。浏览器用 `STARTER_E2E_MEMBERS=1` 与 `STARTER_E2E_ROLES=1`。
