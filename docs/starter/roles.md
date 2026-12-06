# 角色、矩阵与受限委派

permission keys 和动作依赖由开发者在各模块的 Spec 定义，前后端共用服务端 capabilities 的最终动作范围。
用户在“角色与授权”静态入口配置业务角色、角色矩阵与用户分配；平台与 tenant 作用域分离。
没有 active-role 切换、deny、通配超级管理员或外部 role 自动 grant。

同作用域角色的每个 key 单独取最大允许范围。tenant 的 membership 是独立数据硬上限：
最终 E(key)=min(角色并集(key),membership 对应 read/write 上限)。
动作须同时具备所有 requiredKeys，范围取交集；例如 read=own/delete=tenant 只能删除自己的记录。
更新/删除会返回或依赖原记录，因此也要求 read；客户 phone、附件 metadata 不能从 blind mutation 泄露。
create 只建本人记录，可单独授权而不读取已有对象。platform role 不绕过 tenant/member/owner。

## 首次使用

根 README 给出可逐条执行的全新临时库流程。账户、tenant 行政角色/profile、Manager 与本人业务角色，
以及独立 platform 行政角色，均由两个有限 JSON 样例的 access-check/apply 显式初始化。
未初始化只表示尚无首位授权；不另设兼容/激活模式。现有一次性旧 fixture 明确重建，不自动改已有库。

- `access-check -plan ...` 回滚事务、不改变授权，输出原始计划 SHA、catalog、完整角色与全部持有人影响。
- 审阅精确 tenant/subject、raw permissions、行政 UUID 白名单、ceiling 和 holder 后，`access-apply -plan ... -plan-sha256 ...` 应用。
- bootstrap 只用于首次；后续计划须当前 Namespace revision、实体 version/绑定集合 hash，不能复用旧 bootstrap。
- 行政 role/profile 仅离线 operator 可创建/调整，HTTP 只读；业务角色可在线 CRUD。

## 正常操作

角色编辑预览完整 role 的原值/目标值和全部 holder（包括 dormant）。绑定编辑以 set hash 防丢更新，
只检查每个 changed binding 对应完整 role/profile/目标；其他来源未改项原样保留。
一批 changed 项必须由同一个有效行政 profile 覆盖，不能拼接多个 profile 的局部上限。
“拥有某权限”不等于可授予：profile 的显式 grants、canEditRoles/canBindRoles、member ceiling、行政 role UUID 才定义委派。
首版没有任意目标表达式、嵌套 profile 或在线编辑行政范围。

管理员不能给自己新增或重新启用绑定，也不能通过编辑自己持有的共享 role 增加 raw grants/profile。
单管理员不能自增业务权；先把精确允许的行政 role 分配给第二个有效成员，再由第二管理员审批业务提权。
role 的单纯改名不改变权限 fingerprint；权限/范围/委派实际变化会清除旧保护视图和草稿。

| 操作 | 目标资格与时点 |
| --- | --- |
| 新增/启用/重新审批 tenant binding | live 唯一账号、enabled member、当前 generation；锁内检查完整 role、单 profile、self-raise |
| 首次 create/re-enable member | actor 写前独立授权；目标 live 账号、精确 tenant、post-image ceiling/新增有效权限，不要求目标写前已有 enabled member |
| 共享 role 编辑 | 全部 holders 进入影响/raw grant/self-raise 检查；dormant 本身不阻塞，不激活旧 binding |
| revoke binding/member | 可处理停用/删除账号、停用 member 或旧代次；Namespace/委派/version/last-admin/审计仍生效 |

停用 member 递增 generation，所有旧绑定自然失效；不另批量停用 bindings。
重新启用不改旧 binding 的 generation。要恢复旧启用绑定，必须勾选“重新审批”并预览，才发送显式 reauthorize。
未修改的旧代次绑定保持原字节，不能借编辑其他来源绑定复活。

## Manager 与最后管理员

成员管理还要求独立 Manager grant + members.read/manage + 有效行政 profile，普通业务角色不能隐含获得 Manager。
Manager 交接：先离线授新、用新身份真实验证成员接口，再撤旧。member-manager-grant/revoke 也走同 Namespace 锁。
HTTP、access-apply、grant、seed、Manager 命令都在锁后重读 live account/member/generation/role/profile。
最后合格行政管理员以及最后可管理成员的 Manager 不能被并发撤尽；stale/最后管理员冲突返回409。
所有角色、绑定、成员、revision 与审计写入同事务，审计不可写时全部回滚。

## 凭据与验证

密码 x-token 与 OIDC 精确绑定的本地 Principal 使用同一本地角色来源；外部角色同步不在本轮。
access 管理组拒绝环境本地 Cookie，OIDC Cookie 每次 introspection/live-account，写操作校验 Origin。
无效外部 Cookie 即使同时带有效本地 JWT 也不回退。详见 [OIDC](oidc.md)。

`STARTER_E2E_ROLES=1 corepack pnpm run test:e2e` 在 web 运行真实矩阵/分配/撤权/零数据管理/platform 无 tenant。
Keycloak job 真实验证同 Principal 同权、realm role 不授权、本地角色立即撤销、Origin、逐次 introspection 与 live-account。
PG job 运行 barrier 混合快照与 last-admin 并发；固定生成28项之外另有14项角色断言与有效 receipt 变异体。
