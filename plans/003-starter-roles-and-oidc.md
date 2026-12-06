# 003 — 单一 Starter RBAC 与 OIDC 设计（第2轮定点修订）

状态：**独立设计APPROVE（固定7809df56，全部设计问题closed）；五里程碑实现及本地累计验证已完成，最终新head CI与独立源码review待完成。** 设计规则不因本地验证通过而视为源码独立验收。
用户已明确当前代码未投入使用，**无需兼容旧产品/旧授权/旧生成格式**。本版取代固定提交
`7c85ed3035dbc07ccb480fd811f267c42fefe0e5` 中的复杂版；旧稿仅作为 Git 历史，不是实施要求。
审查发现和处置见 [003-REVIEW.md](003-REVIEW.md)。PR20保持 Draft，不合并/部署。
清理恢复依据仍为 PR19 最终 head `91a0feaf7b27d1903191d465f8c974183c8aa792`。

## 1. 唯一产品路径与首日使用

开发定义稳定 permission keys、动作依赖和后端检查点；运行时提供普通业务角色 CRUD、角色-权限矩阵、
用户-角色分配和一个代码声明的“授权管理”导航。五个模块和当前生成模块均真实检查同一 RBAC。
本地密码与精确绑定 OIDC 身份得到同一本地 Principal，执行相同本地 DB 授权。
没有 active-role、deny、角色继承、动态菜单、默认超级管理员或外部角色自动同步。

只保留“尚未 bootstrap / 已 bootstrap”安全状态。每个 Namespace 为 platform 或精确 tenant ID；
未初始化时相关授权请求拒绝，只有显式离线 bootstrap 可建立首位授权。没有 membership-v1、兼容资格、adopt/切换开关。
平台初始化不授予 tenant 权限；tenant 初始化必须独立列出成员、角色和 Manager。

首日可审查路径：

1. 在专用空库执行 `starterctl install`；使用现有 account-check/account-apply 精确 SHA 计划创建本地账号，或 external-only 账号及精确 issuer/sub 绑定。
2. 新增一组 `starterctl access-check / access-apply` 命令；计划明确 Namespace、受益 subject、行政角色/profile、业务角色、bindings、membership 和独立 Manager grant。check 输出规范化差异、状态版本与 plan SHA；apply 要求该 SHA，并在锁内重算。无 HTTP bootstrap/profile 写入口。
3. platform bootstrap 建立有限平台管理授权；tenant bootstrap 可在**同一显式计划**为首位成员配置最低业务角色与独立行政角色，且逐项显示实际数据权。不是迁移 seed，也不自动授权所有账号。
4. 登录后进入静态“授权管理”，管理普通角色/矩阵/分配。行政角色/profile 的内容只能由 operator 计划修改，界面只读并明确来源；管理员可以在有限白名单内给他人分配已有行政角色。
5. 单管理员上线后不能给自己追加业务权或编辑自己持有的角色升权；必须由第二位有合适委派资格的管理员批准。无第二人时由显式离线审阅计划处理，不能 HTTP 切换成 operator。首次 bootstrap 已列明的最小业务授权不受普通 HTTP 自绑定流程冒充。
6. 新同事先显式开户；合格 Manager 可为其首次创建 membership，也可重新启用已停用 membership，无须目标写前已经是 member。随后由合格授权管理员显式分配当前 generation 的角色；重新启用不恢复旧 bindings。共享 role 的离职/停用 holders 保留在影响报告中，不因其 dormant 状态锁死正常角色编辑。
7. Manager 交接：离线显式授予新人 Manager → 分配所需 members keys/委派 → 验证其实际管理请求 → 撤旧。不得先撤最后一个可用 Manager。

现有 `grant` 和 member-manager-grant/revoke 如保留为便捷 CLI，仅调用同一写服务：grant 只改 membership，不产生 role；
不承诺旧参数/结果兼容，不保留旧授权模式。首日 README 只教 account + access 计划，避免必须组合多套授权命令。
所有一次性测试 DB/fixture 明确重建；不自动清库，不处理既有业务用户/数据回填。

## 2. 逐 key 数据范围与一次依赖求值

同 Namespace 启用角色允许项是 `(permissionKey, range)`，业务 range 为 own < tenant，缺项为 none。
同一 key 多角色取 max；不同 action/模块不拼范围。启用且 generation 匹配的 binding 才参与计算。
有效 membership 的 read/write scope 是独立数据硬上限：

```
R(p) = max(enabled role permissions for this exact p and Namespace)
M(p) = membership.readScope for reads, membership.writeScope for mutations
E(p) = min(R(p), M(p))
D(requiredKeys) = min(E(p) for every required p)
```

create 只允许 own，owner/tenant/UUID 由服务赋值。平台角色不进入 tenant 的 R(p)。
管理 keys 的 range 固定为本 Namespace；tenant 管理仍要求 enabled membership，可为零数据成员；不借 read/write scope 获得管理权。
任何缺 key 返回403；已取得 Decision 后找不到其 tenant/owner 范围内对象返回404。SQL 先 scope 后分页/读取/version 检查。

**唯一业务求值接口为 `AuthorizeAll(ctx, tenant, requiredKeys)`**，一次 SQL statement 读取所有依赖所需的
live 唯一账号、membership/generation、binding、role、permission，基于同一一致快照计算一个 Decision。
不能循环单 key Authorize、不能分开查询 read 与 mutation 再拼接；PG READ COMMITTED 下仅放在一个事务仍不够。
管理操作的锁内资格/profile/holder检查也须对同一已锁 Namespace 状态重读；不复用锁前预检结果。

Decision 隐藏构造，绑定 Principal/tenant/全部 required keys，统一 Constrain(query)。前置查行和最终写条件均使用此 Decision；
服务不能先宽范围读取再在响应阶段过滤。业务写和审计在同一事务，version 条件仍必须成立。
授权检查**全部依赖已一致通过后**的请求可能在随后撤权时完成；这不允许将两个授权状态混合成从未存在的许可。

例：A={activate:tenant, read:own}，B={activate:own, read:tenant}，两状态都只能 own。
两个 PG 连接用 barrier 原子切换 A/B 时，activate+read 的 Decision 也只能 own；任何 tenant 结果是安全失败，不是允许的 in-flight 完成。

### 每个动作的 requiredKeys（服务直调与 HTTP 一致）

| 模块/动作 | 必需 keys | 数据/响应约定 |
| --- | --- | --- |
| projects、workorders、customers：list/get | module.read | read 范围内原记录 |
| 上述三个模块：create | module.create | own；只返回新建自身记录及服务赋值字段，不查询并泄露既有记录 |
| 上述三个模块：update | module.read + module.update | 两者与 membership 上限的交集；可返回范围内更新后整行 |
| 上述三个模块：delete | module.read + module.delete | 同上；即使返回旧行也已具备 read；不做 blind delete |
| attachments：list/get/content | attachments.read | metadata 与文件下载均检查 read |
| attachments：upload | attachments.create | own 新记录；不得因去重/冲突返回他人 metadata/content |
| attachments：rename/delete | attachments.read + attachments.update/delete | 读取、改名/删 metadata 与审计全部同一交集；不泄露 foreign metadata |
| members：list | members.read | 固定 tenant 范围，另需独立 Manager grant |
| members：create/update/revoke | members.read + members.manage | 固定 tenant，另需 Manager + 有限委派及影响检查 |
| 新生成模块的 CRUD | 同上 module.read/create/update/delete | 模板服务真实调用 Guard；create 独立，update/delete 必须 read |
| 自定义 activate 等命令 | module.read + module.activate | Spec 声明完整依赖及读/写上限类型；单次 AuthorizeAll 取交集 |
| 角色写入 | access.scope.roles.read + roles.write | 固定 Namespace，再查独立委派 |
| binding 写入 | access.scope.roles.read + bindings.read + bindings.write | 固定 Namespace，再查 changed bindings 的独立委派 |

`scope` 仅代表代码中的 platform/tenant key 前缀；不是可传入通配 key。
首版选择所有读取既有对象的 mutation 都要求 read，保留现有整行响应形状；不增加 blind mutation 例外。
只读不能写、无 read 的 update/delete 403；read=own/write-key=tenant 对 foreign owner 404，反向组合也受 own 限制。
known ID/version、伪造 tenant/owner、service 直调均不能绕过。拒绝时无领域写、无成功审计；审计失败则领域写回滚。

## 3. 固定行政 profile 与动态业务角色

普通 business role 支持运行时 CRUD/矩阵，允许合法业务 keys；`access.*` 管理 keys 只能存在于 operator 创建的行政 role。members keys 可作为动态角色允许项，但始终不能替代独立 Manager grant。
行政 role 的 key 集合、profile、启用/删除由 operator 计划管理，HTTP 不编辑/复制这些内容。
行政 role 不携带普通 CRUD 数据 keys，数据权放单独 business role；可显式含 members keys，但仍需 Manager。
HTTP 可以受限分配/撤销行政 binding；不能创建一个带管理 key 的普通角色制造委派资格。

profile 固定附着一个行政 role UUID，只有这些显式字段：

- 精确 Namespace；有限 `permissionKey → max range`，无未来 key/tenant 通配。
- `canEditRoles`、`canBindRoles`；members 写另需明确 membership read/write ceiling。
- 精确可分配行政 role UUID 白名单（可含自身 UUID，供分配**别人**），不做递归继承/动态嵌套模板比较。
- 无通用目标表达式语言。新增/启用 platform binding 的目标为唯一 live 本地账号；新增/启用 tenant binding 另须该 tenant 的 enabled member 和当前 generation。member 写入、共享 role 的潜在 holders 与撤销按下表分别检查，不套用绑定新增的目标前提。

普通 business binding 比较完整 raw key/range ceiling；行政 binding 检查预设行政 UUID 白名单、合法且未被HTTP修改的固定role/profile和目标，不把另一份 profile 嵌套进入逐字段委派比较。
对行政 role 的分配，以 operator 预先审阅的 UUID 白名单为边界；profile 内容 HTTP 不可变，不需要每次递归比较模板。
operator 修改已分配行政 role/profile 时必须显示全部 holders 与完整委派差异，锁内检验最后管理员；目录/keys/profile 变更不自动扩展其他 profile。
拥有动作 permission 不等于拥有委派资格；一份启用 profile 必须覆盖**这次全部 changed 实体**的所需 key/range、操作与目标，不能跨 profile 拼资格。

### 写入与影响对象（避免整套绑定所有权自锁）

- **普通 role 变更**：检查该 role 完整 raw grants 的 post-image；收权/删除也须覆盖旧允许项。检查该 role 全部有效及潜在 holders（含 disabled 账号、缺失/停用 membership、陈旧 generation），用于影响报告、潜在 raw grants 和自我提升检查；不得仅因 holder 不再是 live/有效 member 而拒绝合法编辑。role 编辑不更改 holder 的 membership、binding enabled/generation，不会激活 dormant binding。未改变的其他 role 不纳入委派覆盖。
- **binding 集合变更**：客户端给绑定集合 hash 防丢更新；diff 明确 added/enabled/disabled/removed/repointed 项。只对每个 **changed binding** 的完整 role/profile 和目标检查授权；未改 binding 原样保持，不要求 actor 拥有它们的委派权。UUID/Namespace 不可原地改换；repoint 是撤旧+添新。
- 同一批可以要求单份 profile 覆盖全部 changed 项，不能跨模板拼一个 role。目标已有另一管理员授予的 customers role，不阻止只增删可委派的 projects binding；不得顺手改掉 customers 项。
- 所有 HTTP 判定用写前 actor 权限；禁给自己新增/重新启用 binding，禁角色编辑/成员变更增加自己的 raw/effective 权利。自撤/缩权仍受最后管理员保护。
- membership 上调还须逐 key 覆盖由此次变化放大的目标 E(p)，不能通过共享 writeScope 放大无权委派的其他模块；无变化的其他 binding 不因此要求整套所有权，但**此次扩大**的效果必须覆盖。
- 无 profile、超 keys/range/tenant/行政 UUID 均拒绝。只有新增/启用 tenant binding 要求目标有效 membership；不能把这一前提复用于 member create/re-enable 或 role 的 dormant holder。撤销按下表处理，但仍检查原角色、Namespace 和最后管理员。

### 按操作区分目标资格与检查时点（P2-4）

**actor 与 target 独立。** 每次操作先以 actor 写前权限判定，Namespace 锁内重读；不能使用本次给目标增加的 membership/role 来授权 actor 自己。下表目标校验同在锁内，member post-image/影响必须在实际写入前计算，再条件写入与审计。tenant 来自明确资源 Namespace，独立验证，不能借目标输入换租户。

| 操作 | 目标前提/时点 | 变更影响与不复活约束 |
| --- | --- | --- |
| 新增/启用 tenant binding（含重绑） | 写入时唯一 live 本地账号 + 该精确 tenant 的 enabled membership；绑定写入其当前 generation | 完整角色/profile/委派与禁自绑定仍检查；不能用重绑请求顺带启用 member。离线计划若先创建 member，绑定步骤也须满足已建立的目标状态，actor仍按计划写前身份授权 |
| 首次 create member | 目标为唯一 live 本地账号、精确 tenant；写前不存在 membership 是正常前提，不要求目标先有 enabled member | actor须 members.read/manage + Manager + 独立 profile；校验目标 post-image enabled/scopes、read/write ceiling、所有新增 E(p) 与自我提升。首次创建无角色/Manager暗授；已存在行409，不覆盖 |
| re-enable member | 目标为唯一 live 本地账号、该精确 tenant 已有停用 membership；读取其 version/generation，不要求写前 enabled | 校验与 create 同样的 post-image ceiling/新增有效权限；保持撤销后当前 generation，不能把旧 binding 改成该 generation或自动启用。需要角色时另走显式 binding 操作 |
| 更新 enabled member 的 scope | 目标唯一 live 账号 + 该 tenant 的现有 enabled member，版本匹配 | ceiling和本次新增 E(p) 逐 key 校验，禁止借 scope 变化自提升；不扩展别的绑定 |
| 编辑共享 role，检查 dormant holders | role与所有binding须属于同一 Namespace；holder 不要求 live/当前enabled member/generation匹配 | dormant holders仍计入潜在 raw grants/影响与自我提升检查；不因这一状态本身拒绝。完整role委派/全部holders影响规则不变，不更新或激活旧binding |
| revoke/disable binding 或 member | 精确 Namespace中已存在的subject/对象、匹配version/hash；无需目标仍是live账号/有效member或current-generation holder | 允许收回disabled账号、停用member/旧binding的授权；仍检查actor资格、被撤销原角色/范围、最后管理员与审计；缺行404，不创建新授权 |

本表不豁免超 ceiling/跨 tenant/自我提升/最后管理员保护。每个被拒绝的操作无状态改变和成功审计；stale409、审计写失败全事务回滚。

role 是独立对象，改共享 role 会影响所有 holders，预览必须如此显示。批量 hash 仅防并发丢更新，不是授权凭据。
首版 profile 只读与动态 business role 分开显示，解释为何某行政角色不可在线改。

## 4. Membership、Manager、last-admin 与并发

membership 保留 read/write 硬上限，追加 enabled + generation，**只用这一套不复活机制**：

- enabled=true + none/none 是显式零数据 member，可有管理 keys；HTTP DTO 明确 enabled，不做旧 none/none 推断兼容。
- 停用 membership：enabled=false、scopes=none/none、generation+1；tenant binding 必须匹配当前 generation。
- 再启用不会恢复旧 bindings；需要明确重新绑定当前 generation。不同时批量停用全部 bindings，避免双重撤权机制。
- Manager 是独立 DB grant。roles、membership scope 和外部 roles 都不能产生 Manager。
  members 请求的 **actor** 必须 enabled member + members keys + live Manager；写入另查 profile。没有 manager-only 旧行为适配。

每个已 bootstrap Namespace 至少保留一个可管理授权的管理员：唯一 live 账号、启用行政 role/current-generation binding、
完整本 Namespace 管理 keys，以及具备 canEditRoles/canBindRoles、白名单包含本行政 role UUID 的固定完整有限 profile。
tenant 还需有效 membership；members 模块启用时另保留一名满足 members keys/Manager/profile 的可用成员管理员。
可以是同一人。该资格保护能够继续任命同等授权管理员，不赋予未知/未来业务 key；新 key 只有operator显式扩展有限profile后才可被委派，不因Catalog增长自动grant或要求另建兼容状态。不存在必须有本地密码管理员的隐含要求；IdP 故障/全部禁用由离线明确恢复，不回退认证。

全部授权变更（HTTP、access-apply、保留的 grant/Manager CLI）锁 Namespace → 重读完整授权状态 → 条件版本写入 →
检查写后管理员 → audit/detail → commit。PG FOR UPDATE；SQLite 条件更新 revision 先获得写意图锁，不能依赖进程 mutex。
多 Namespace 按 platform→tenant ID 排序锁。所有业务 role/binding/membership/profile 有正 version，陈旧版本/hash 返回409。
预览绑定 Namespace revision、相关对象版本和 catalog hash，锁内重算；stale 不能以自动重试覆盖他人写入。
普通单批最多256 keys/1000受影响 holders；超限要求显式离线计划，不后台分批半成功。

所有 writer 使用同一 Module，不留旧 CLI upsert 旁路。离线 operator 为独立 `operator:starterctl`，计划明确全部受益 subject，
不伪装成普通 HTTP 用户；可做 bootstrap/受审阅恢复，不能省审计、删除最后管理员后仍保持 Namespace 开放。
目前无产品账号停用后台；将来若添加，必须加入相同 last-admin 锁协议。直接 owner SQL 和 IdP 外部停用不是应用可事务保护的入口。

## 5. 一个 Module、少量接口与静态导航

`server/internal/starter/access/` 隐藏 Catalog、求值、管理写、委派、版本/锁和审计：

- 业务 Interface：`NewGuard(db, compiledModuleSpec).On(tx).AuthorizeAll(ctx, tenant, requiredKeys)` → 单一 Decision。
  ModuleSpec 是代码声明；required keys 的声明不从请求获得。业务服务 list/get/create/update/delete/自定义方法均接 Guard，无 nil-allow fallback。
- 管理 Interface：ReadRoles、ChangeRole、ReadBindings、ChangeBindings、PreviewImpact；CLI Adapter 调用同一变更核心，只有离线入口构造 operator，不接受 HTTP body 身份覆盖。
- runtime Adapter 组合完整 Catalog 并拒绝重复/未知 key/非法 range。全部五模块、生成模板、固定 verifier 一起更新；不保留旧 Module 注册旁路。
- 把现有 AuditEvent/关联 ID hook 移到窄 `internal/starter/audit` Module；业务/importer/生成器统一改 import，不为旧生成消费者保留 projects alias。原审计 SQL/字段与事务语义保留。

前端新增 `api/starter/access.js`、`view/starter/access/{index,roles,bindings}.vue`、`starter/modules/access/index.js`；
改现有 context.js/descriptor/me/capabilities，不加第二套 session。路由为 `/starter/access/platform/{roles,bindings,permissions}` 与
`/starter/tenants/:tenantID/access/{roles,bindings,permissions}`；用于 binding 新增/启用的受限 assignable-subjects 只返回符合本次绑定资格的 subject/显示名/状态，不恢复全局账号资料后台。

capabilities 投影**最终 E(p)、动作依赖交集和管理资格**，不是 scope/manager 的旧快捷推断。
capabilities在单个Namespace的一致读取中带回enabled membership和可用动作；context不把并发me/capabilities的不同授权版本拼成新权限。
context.js 的 tenantRange 使用该投影的 enabled membership 及实际可用业务/管理动作，包含零数据管理 member；
platform 入口可在无任何 tenant 时访问。权限 fingerprint 来自实际有效动作范围和管理资格，role 改名不使业务草稿失效，实际收权必须使 view lease 失效。
导航/按钮隐藏不代替服务器检查；unknown-auth、迟到响应、403/503不自动重放写入、键盘/响应式/品牌主题保持。

基线可提取 authority.vue/apis.vue 矩阵/多选交互、user 角色选择经验与 adminaccess 的实时查询/审计思想；
不能恢复其 global/system 闭包、Casbin URL 通配、动态菜单、active authority_id 或角色切换。具体恢复片段保留作者/版权。

## 6. OIDC 本地同权；外部映射明确不实现

同一账号密码/OIDC 绑定结果是同一本地 Principal；本地 DB role/binding/profile 是唯一权威。
新管理 group 支持 opaque 外 Cookie、精确 Origin 写保护、逐请求 introspection、live account/binding generation；
无效 Cookie 不回退到有效本地 JWT。管理本地凭据仅显式 header JWT；业务开发 Cookie 兼容读取不能传入管理 group。
认证 Module 共享，group 使用不可变 credential policy，不建旧认证 singleton。

更新 oidc.md/AGENTS 中仅业务域的表述，显式纳入新授权管理；不开放旧管理路由，不按 email/username 绑定，
不接受直接外部 token，不把 realm-admin 转为本地管理员。验证 OIDC 账号真实打开矩阵并写入；无本地 role 的 realm-admin 仍403。
本地撤 role 在下一 DB 检查403；账号/绑定撤销401，IdP故障503，错误/缺 Origin 的 Cookie 写403；均不回退。

未来 client-role 映射两选：①只产生人工审阅提案，本地 grant 权威，外部撤销不自动撤本地；
②若明确要求同步，再设计 origin-owned bindings、本地暂停优先、独立本地 grants 不被覆盖，明确“撤外部来源不等于撤全部访问”。
后者必须另定可信当前角色读取/事件对账与最大陈旧时间、过期 fail-closed；introspection active 不表示 token 中角色已刷新。
本轮推荐**不实现两者**，只交付 OIDC 下本地角色管理的真实测试；不宣传外部 role 同步已兼容。

## 7. 单一 schema、生成格式与当前下游验证

当前产品只使用一套新安装 manifest/ledger（可沿用现有 `starter_v2_schema_migrations` 名称，名称不代表双产品模式）。
install 仅接受空库；migrate/check 仅服务当前清单的追加版本，不探测/接管 legacy ledger，不做旧 role/数据回填。
现存一次性 DB 可由操作者明确重建；禁止工具自动 drop。已记录历史 SQL 字节/checksum不改，保留历史文件作为非产品入口证明；当前contracts按新协议更新并明确唯一当前版本。

新增 `0010_access_roles.sql`（当前主目录最高0009）并纳入**唯一当前**manifest：
Namespace(唯一 kind+tenant、bootstrapped、version/revision)、Role(UUID/namespace/name/canonical-name/enabled/version/tombstone)、
RolePermission(role/key/range/enabled)、Binding(namespace/subject/role/enabled/membership_generation/version)、
operator-only Profile(固定字段与有限 key/range/行政 UUID 行)、ChangeDetail(audit关联及before/after/impact hash)，
membership 追加 enabled/generation。composite FK拒绝跨 Namespace binding，约束合法 range/正version，Namespace不能改换。
profile 不引入通用条件表达式表/继承图/兼容 snapshot。角色/绑定 soft revoke；不自动删旧表。
历史 SQL0004等不在当前安装清单；当前 schema catalog 断言不得包含旧平台/Casbin表。保留的历史字节证明与当前完整 schema 证明分开。

已有 SQL 放原位不增加自动兼容扫描；若需要移动/删历史文件才能简化 installer，先提供路径/校验和/清单影响给父审阅，绝不覆写字节。
新 fixture 从当前 manifest 分配下一迁移号，不为旧 stocktasks0010保留特殊序号；重建当前生成消费者，不把旧夹具决定产品结构。

PG runtime 非 owner，无 DDL/TEMP/ledger/profile/bootstrap 写权；必要 SELECT/INSERT/条件 UPDATE，Namespace 仅 revision 可写，
审计/detail INSERT。profile/初始化只 operator 写，具体 grants 同步 runtimeRole/readiness白名单。
新安装真实 PG + SQLite、独立 catalog/漂移/未知/篡改 ledger、最小权限拒绝及 pg_dump/restore 后角色/撤权/业务行为必须证明。
**不再要求 legacy/v2升级互通。** 当前 schema 后续仍 append-only/checksummed。

生成器只产一种当前策略 `tenant-permissions-v1`，一种完整校验 receipt/base-lock 格式；如需标版本可标当前 v3，
不叠历史读写器/receipt转换/major兼容调度。permissions.go 可独立产出；输出文件数不是安全不变量，必须完整列举并 hash 校验所有产物。
保留离线生成/精确重放/路径与迁移冲突检查、固定28项 tenant/owner/version/audit 断言，但重建充分显式角色 fixture。
新增独立角色/读取依赖/混合快照断言及有效 receipt 的 owner、缺 role、**漏 read 依赖** mutants；不能拿28或旧Role14替代新负例。

fresh/delivery/evolution 统一当前生成消费者：新建独立应用、显式角色与模块注册、业务数据+审计、一次真实业务变更/再生成可审阅diff、
同一当前格式的基础代码迭代和新权限缺项拒绝→显式授予→请求成功、ledger旧记录不改、低权限备份恢复。
不承诺历史 major1/2、冻结旧 verifier、旧 request alias、历史业务零文件变化或自动升级旧应用。
历史测试的具体退役和有效安全断言替代见003-REVIEW，实施逐项更新安全映射，不能删 test 换绿。

## 8. 权限矩阵与编号 AC（唯一验收）

| Actor | 数据 | 角色/分配 | 成员写/首位授权 |
| --- | --- | --- | --- |
| 匿名/无效外Cookie | 401/503，无fallback | 同左 | HTTP bootstrap不存在 |
| 完整 member 无 role | 403 | 403 | 403 |
| business role | requiredKeys交集×membership，tenant/owner硬上限 | 无隐含管理 | 无隐含Manager |
| 行政 key 无 profile | 无隐含数据 | 可按read key读，写403 | 不等于委派 |
| tenant admin/profile | 另授数据 | 同tenant changed实体/完整role/holders，限keys/range/行政UUID | 还需独立Manager及members依赖/ceiling |
| platform admin/profile | 不绕 tenant/owner | 仅platform Namespace | 不授tenant/Manager |
| operator明确计划 | 不作为HTTP凭据 | 固定计划、锁/版本/审计 | 显式bootstrap/profile/Manager；无默认grant |

1. 首日空库→精确账号/绑定→显式bootstrap→静态角色CRUD/矩阵/分配可用；无兼容模式/active-role；单管理员自提升限制与双管理员流程真实可执行。
2. 五模块/生成/自定义命令服务和HTTP均执行第2节 requiredKeys；原28安全断言保留；缺role/membership、foreign tenant/owner、输入伪造均拒绝。
3. 逐key scope不跨动作/模块放大；复合keys一次一致快照。PG双连接barrier的A/B混合反例、SQLite依赖交集、服务直调及HTTP全部无foreign副作用/泄露。
4. CRUD/read依赖覆盖完整表；无read、read-own/write-tenant及反向、phone/metadata不泄露、拒绝无成功审计；审计故障全回滚。有效receipt的漏read、漏role、owner mutants被独立拒绝。
5. 委派有限且独立；普通role不能承载access.*或profile/产生Manager，行政role HTTP不可编辑；超key/range/tenant/行政UUID、自绑定与共享role/成员间接提升拒绝。
6. role变更检查该完整role及全部holders；binding只查changed项，混合来源未改binding保留，越界增删拒绝、stale hash409；批量单profile完整覆盖。service与HTTP均验证首次创建member、re-enable不复活旧binding、含dormant holder的role合法编辑；同时超ceiling/跨tenant/self-raise拒绝、stale409和审计失败全回滚。
7. generation撤权不复活；所有CLI/HTTP路径Namespace锁后重读；双连接last-admin竞态、Manager交接、版本/preview冲突和审计失败均拒绝半成功。
8. 密码/OIDC同本地权，真实OIDC管理与会话内撤权；CSRF/invalid Cookie/no fallback/live账号/绑定/IdP故障通过；external-only无密码fallback，realm-admin无自动grant。
9. 唯一当前schema/格式：历史SQL字节保留，真实新PG/SQLite catalog/漂移/最小grants/备份恢复通过；当前生成重放/下游迭代/显式新key拒绝再授予有完整证据。
10. context/capabilities最终动作范围、零数据member/platform无tenant入口、fingerprint收权、unknown-auth/键盘响应式/品牌保持；README全新副本、累计新head完整CI/starter-gate与独立diff review完成。

### 实施后命令（设计批准后已实际执行，source归属与结果见CLEANUP-LEDGER）

```bash
bash scripts/verify.sh
# 专用临时PG设置STARTER_TEST_POSTGRES_DSN再完整重跑，不以SQLite替代：
(cd server && go test -race -count=1 ./internal/starter/... ./cmd/starterctl ./cmd/starterd)
(cd web && STARTER_E2E_ROLES=1 corepack pnpm run test:e2e)
(cd web && STARTER_E2E_ROLE_OIDC=1 STARTER_E2E_KEYCLOAK_ISSUER=http://127.0.0.1:18090/realms/starter-test corepack pnpm run test:e2e)
STARTER_VERIFICATION_REPORT_DIR=/absolute/disposable/generated bash scripts/verify-generated.sh
python3 scripts/verify-readme.py --out /absolute/disposable/readme
python3 scripts/verify-fresh-application.py --out /absolute/disposable/fresh
python3 scripts/verify-fresh-runtime.py --fixture /absolute/disposable/fresh --pg-container TASK_CONTAINER --pg-port TASK_PORT
# 使用本任务label的PG，按production-delivery设置环境：
python3 scripts/verify-delivery.py
python3 scripts/verify-evolution.py --target-commit FULL_REVIEWED_HEAD
python3 scripts/verify-dependencies.py --report-dir /absolute/disposable/dependencies
```

Role/Role-OIDC标志必须对应真实新套件；不允许未识别env却运行默认测试冒充通过。CI角色、PG混合快照、当前下游等新断言纳入starter-gate。
保存启动命令/实际监听host与port/Playwright URL与状态，不停其他workspace进程或改超时断言换绿。

## 9. 删掉的兼容项、选择与实施顺序

删除：membership-v1/三模式、兼容资格snapshot、逐tenant adopt/激活、旧role/Casbin导入、manager-only适配/自动旧权提案、
legacy/v2互通/回填、旧receipt/lock读取、旧Module零diff升级、历史冻结verifier/浏览器工具/旧request入口承诺、9文件数字作为验收。
对应旧方案只在Git历史查阅；不保留“未来也许有用”的旁路/命令/表。

| 决策 | 选择A | 选择B | 推荐 |
| --- | --- | --- | --- |
| scope表达 | 只逐key范围，删membership上限 | 逐key角色范围与独立membership上限相交 | B；多一硬上限有明确产品安全要求，无兼容状态 |
| 既有对象mutation | read+mutation交集且保留整行响应 | blind mutation只最小ack、再规定内部读与错误不泄露 | A；全模块同一规则，避免另一类端点 |
| 委派 | 固定operator行政role/profile，动态business角色 | 在线管理可再委派链/表达式/模板嵌套 | A首版；本轮不做完整IAM |
| 撤销 | enabled+generation一次写防复活 | 停用member并批量停所有bindings | A；不同时实现两种机制 |
| schema历史资产 | 原位保留字节，显式当前manifest | 另行审阅归档路径/删历史入口 | A；无需双lineage产品；B若确有简化收益先报审 |
| 外部roles | OIDC下本地角色权威 | 另立外部同步来源/撤权时效模型 | A本轮；不声称B完成 |

简化后新增核心 Module 仍只有 access；独立 audit 是消除真实依赖环的提取；前端一套静态入口。
授权状态少为bootstrap布尔、membership enabled/generation、role/binding enabled/version；无模式迁移、模板表达式或版本格式调度。
新operator命令仅 access-check/apply一组，不再新增bootstrap/adopt/profile三组命令。旧schema接管/旧role转换CLI退役；当前业务数据import保留明确tenant/owner映射、审计与无隐含grant，不删除仍有效的导入安全断言。

设计复审通过后再实施：①当前schema/Guard+AuthorizeAll/基础计划；②五模块/生成器与读取依赖独立断言；
③固定行政profile、委派/影响/last-admin和并发；④静态UI/capabilities/OIDC真实交互；⑤README/当前下游/恢复/CI证据。
父已决定当前独立worktree/分支累计同一个Draft PR20，保留PR19最终head依赖说明，不另建叠加PR/workspace。
无论拆分，PR20不能在用户需要的角色功能缺失时先合并；旧CI绿色不代表本设计验收。
