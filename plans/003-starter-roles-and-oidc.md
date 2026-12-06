# 003 — Starter运行时角色、委派与OIDC修订设计

状态：**可实施设计草案，待父协调独立设计review；本文件不授权提前写RBAC源码。**
2026-12-06。PR20保持Draft。用户最新steering覆盖002及CLEANUP-EXECUTION历史版的角色整体退役结论。
恢复基线为PR19最终head `91a0feaf7b27d1903191d465f8c974183c8aa792`。
清理快照 `ade7466220a0a1b91d49766b15c727cee8c49095` CI绿色只证明旧scope，不是本设计完成证明。

## 1. 交付范围与非目标

本轮必须交付可操作的角色CRUD、permission矩阵、用户-角色分配、统一静态“授权管理”入口；
五个业务Module的真实请求必须使用角色授权。开发定义permission key、检查点及数据硬范围；运行时配置允许项与用户分配。
密码和OIDC进入同一本地授权模型，OIDC用户必须真实使用新授权管理界面并接受相同限制。

不恢复整套旧global/system/动态菜单产品；不做active-role切换、角色继承、通配permission、deny规则或完整IAM同步。
首版**不实现Keycloak角色同步/自动grant**；OIDC登录下的本地角色管理属于本轮，外部client-role映射是第10节明确分离的可选后续能力。
不自动转换旧Casbin/平台grant，不改历史SQL字节/checksum，不自动drop，不部署/合并main。

术语见根CONTEXT.md。下文的Module/Interface/Seam/Adapter按codebase-design词汇使用；Module内部隐藏授权合并、实时查询、版本、锁与审计，不向调用者分散这些规则。

## 2. 角色允许项：permission × data range，不能交叉相乘

Namespace为`platform`或精确`tenant:<tenantID>`。角色及binding只属于一个Namespace，不能跨Namespace引用。
无active-role状态；同Namespace的所有启用binding取允许项并集。角色没有一个可被所有动作共用的“宽数据范围”字段。

每个允许项是`(permissionKey, range)`。表中的read/write等斜线只是列举独立keys，不是通配key。tenant业务range为`own < tenant`，缺项为none。
管理动作range固定为其Namespace：platform或该tenant，不参与业务own/tenant合并。

第2–4节的强制规则适用于roles-v1；membership-v1的有限历史行为只按第5节处理，绝不放开新Access管理动作。

对单个业务key p：

```
R(p) = max(enabledRoleGrant[p].range for enabled roles and current-generation bindings in this exact namespace)
M(p) = membership.readScope  (read/list/get/download)
     = membership.writeScope (create/update/delete/domain mutation)
E(p) = min(R(p), M(p))
```

先验证Principal/live account与有效membership；没有允许项或E=none返回403。
SQL先固定tenant，E=own再固定owner=Principal.subject，之后才分页/查单条。范围外单条仍404。
角色只能缩小membership上限；platform角色完全不参与tenant业务R(p)。管理write动作还要求对应read；binding.write同时要求roles.read和bindings.read，members.manage要求members.read。依赖逐key求交，不自动向角色补权限。

| 当前角色允许项 | Membership上限 | 结果 |
| --- | --- | --- |
| A: projects.read=tenant；B: projects.update=own | read/write=tenant | read=tenant、update=own；绝不是update=tenant |
| A: customers.read=tenant；B: projects.read=own | read=tenant | customers=tenant、projects=own |
| projects.update=tenant | write=own | update=own |
| projects.update=tenant | write=none | 403 |
| platform授权管理员 | 无对应tenant membership | tenant业务403 |

create key只允许range=own：owner始终由服务赋值，membership.write=own/tenant均可在role允许create时创建自己的记录。
复合动作的目标范围取所需各key的**交集**。例stocktasks.activate需要activate(write上限)与read(read上限)，取两者min；
它不自动等同generic update。仅有update不能activate；仅有activate且无read不能读取目标后执行命令。

### 开发定义的首版permission目录

| keys | Namespace/range | 检查点 |
| --- | --- | --- |
| projects / workorders / customers 的 read、create、update、delete | tenant；read/update/delete own或tenant，create own | 服务的每个CRUD方法，list/get统一read |
| attachments.read / create / update / delete | tenant，同上 | GET列表/单条/content统一read，POST上传create，PATCH改名update，DELETE删除delete |
| members.read / members.manage | tenant固定范围 | list；创建/更新/撤销membership；仍额外要求Manager grant |
| access.platform.roles.read/write | platform固定范围 | 角色目录/矩阵；角色及允许项写入 |
| access.platform.bindings.read/write | platform固定范围 | 平台用户角色查看/分配 |
| access.tenant.roles.read/write | tenant固定范围 | 对应租户角色目录/矩阵及写入 |
| access.tenant.bindings.read/write | tenant固定范围 | 对应租户用户角色查看/分配 |
| 新Module及自定义命令的显式key | 代码声明的Namespace/范围/前置key | 服务检查，不只HTTP或按钮 |

key不能由菜单、URL、请求体或角色显示名定义。目录冲突/未知key/非法range拒绝；退休key保留标记且不可复用，不把新Module keys自动加入既有授权。
管理元数据不是业务数据，不能靠membership.read=tenant获得角色/用户目录。账号选择器只返回当前可分配范围内的稳定subject/显示名/状态，不恢复全局资料/重置密码后台。

## 3. 独立委派：首版选“离线配置授权模板，运行时受限分配”

**推荐的明确实现：** Grant authority模板由审阅的operator计划配置，附着到指定行政角色UUID；与该角色的permission允许项是独立数据。
HTTP角色矩阵不能创建/修改/复制这些模板。模板生效须其附属role/binding启用；仅持有一个管理permission而无模板时写入仍403。拥有`*.write`只满足执行动作的第一条件，不产生委派资格。
行政角色绑定的预览必须同时展示业务允许项和委派资格；普通角色无此模板。

模板包含精确Namespace、可授予key逐项max range、可编辑角色/可分配binding两个独立操作标志、目标subject选择规则、
允许再次分配的行政角色UUID白名单，以及membership read/write上限（若具备成员委派）。不允许未来keys通配、tenant通配或跨Namespace扩大。
同一actor可能持有多份模板；首版要求存在**一份**启用模板完整覆盖一次写入的key/range、操作标志、目标条件和行政角色白名单，不能把A模板的操作资格与B模板的宽范围拼接。多角色业务允许项仍按第2节并集；委派模板是独立约束，不适用业务并集。若要分开执行，逐次验证整项post-image，不能用分批写绕过完整覆盖。
行政binding的额外覆盖算法为：候选完整data grants、模板key×max range/操作标志、membership ceilings和可再分配行政role IDs，逐项都是actor模板的子集；目标选择条件不能更宽。允许白名单引用自身行政role UUID以便管理员增补其他管理员，但不给自己新增binding，也不引入角色继承。
platform模板的目标是明确允许的live本地账号；tenant模板只能指向同tenant的有效member。
新持有人获得行政角色属于显式授权分配，必须覆盖该角色的完整委派模板；不是“拥有一个permission即可授权”。

模板自身只由operator修改，runtime DB角色仅SELECT模板表。运行时管理员仍可创建/编辑普通角色、配置permissions、分配用户，
并在模板白名单允许时把已有行政角色分配给其他合格用户；不能通过复制角色或添加管理key制造新的委派上限。

### 写入的共同判定

所有检查使用**写入前**的actor授权，锁内重新读取，不使用前端预览/JWT角色作为权威。

1. live account、正确Namespace和相应管理key成立；tenant管理者还须有效membership（可为零业务数据范围）。
2. actor的Grant authority必须覆盖完整角色允许项的key×range，而不是只看当前membership截断后的有效权限。
   否则会把暂时被membership遮住的越权范围存入角色，等待以后放大。
3. 分配行政角色还须模板白名单及完整模板覆盖；绑定目标tenant/subject独立验证。普通角色永远不产生Manager grant。
4. 角色权限/启用状态变更对所有当前binding持有人执行影响检查，包含本地禁用账号的潜在复用权限；不能只查编辑者或新绑定用户。增加权限时覆盖完整post-image，撤销时也须覆盖被撤销的原角色/模板；失效generation的历史binding不能自行复活，纯撤销允许处理停用member。
5. 禁止给自己新增/重新启用binding。任何角色编辑、membership范围更新或模板计划造成actor自身raw允许项、有效范围或委派资格增加，都拒绝。
   自我撤销/缩小可允许，但要通过最后管理员检查。编辑自己持有的共享角色不能间接升权。
6. 删除/停用/撤销允许处理已禁用账号，但不能绕过Namespace/委派覆盖及最后管理员保护。

角色复制只复制actor可授予的允许项，绝不复制Grant authority模板。Namespace/role UUID/权限目录来源不可通过update更换。

### Membership写入的特殊放大检查

members.manage + Manager grant仍不等于能任意扩大全租户scope。
HTTP membership变更要求独立模板的read/write ceiling；如果上调membership会扩张目标现有角色的E(p)，
还必须逐key覆盖每一个新增有效范围。不能利用共享membership把不可委派的其他Module权限放大。
operator的既有`grant`仍是明确离线操作，只改membership，不暗中创建role/binding。

### 最后管理员

每个初始化计划记录有限的Namespace admin ceiling（keys/ranges、可再分配行政role IDs及成员委派上限），不是未来keys通配。platform ceiling只有platform管理keys，不含tenant数据。
platform激活后至少保留一个**本地启用账号 + 有效平台行政binding + 完整平台管理keys + 覆盖admin ceiling且可再次分配行政角色的模板**。
tenant激活要求至少一个同tenant、具有完整tenant管理keys且覆盖该tenant admin ceiling的授权管理员；成员管理启用时，还须至少一个具有有效membership、members.read/manage、Manager grant及成员委派上限的可用Manager。新Module/key不自动扩展该ceiling；启用前由operator审阅更新目录快照与模板。
角色/绑定/模板/成员撤销及将来的账号停用入口，都在同一Namespace锁下检验写后集合，不能并发删光。失败409并回滚审计和变更。
未初始化Namespace为零管理员，仅operator bootstrap可创建首位；没有默认管理员或HTTP兜底bootstrap。
profile由角色承载，撤销行政role/binding会立即撤销该持有人的委派资格；已经合法授给其他人的业务binding不因授予者离任自动消失，须显式撤销目标binding/role。profile在所有持有人间共享，operator变更也执行影响预览/自我提升/最后管理员检查，不能用模板更新间接绕过。

现有`members.SetManager`与CLI `grant`必须进入相同Namespace写事务/锁及写后管理员检查，不能保留绕过保护的旧upsert路径；离线身份不豁免最后管理员保护。operator恢复先增加合格替代管理员再撤销旧者，或以精确SHA计划把Namespace显式设为拒绝访问的uninitialized，不能生成无管理员但仍开放的roles-v1。尚无HTTP账号停用入口；本轮不新建账号后台。直接operator SQL或IdP全员停用属于受信任运维/外部故障边界，不能宣称被应用事务防住。
HTTP自我提升规则使用当前本地Principal；operator独立身份为`operator:starterctl`，bootstrap/profile/adopt计划必须显式列出全部本地受益subject并审计，不假装离线root authority是普通用户委派。用户自助HTTP没有operator冒充入口；operator计划也不能绕过最后管理员、目录、Namespace和数据不自动授权约束。

该保护保证本地授权配置可管理，不声称能事务化保证外部IdP可用性。IdP停用所有外部管理员时，由显式离线恢复计划处理；不回退认证。

## 4. Membership与Manager：补足撤销状态而非制造第二套active-role

现有membership只有read/write/version，none/none同时用于撤销；manager可独立存在且没有membership。
直接把“存在一行”当作有效member会让撤销记录继续承载角色，因此首版选追加`enabled`与`generation`：

- active数据member：enabled=true，read/write至少一个非none。
- 管理型零数据member：enabled=true，read/write均none，只能由明确计划/受限成员管理动作创建；不授予业务数据。
- 撤销：enabled=false、scopes=none/none、generation递增；相关binding必须匹配当前generation。
- 重新`grant`会启用membership，但旧generation的role绑定不自动复活；必须显式重绑。仅调整启用member的scope不换generation。
- membership新DTO可明确enabled=true配合none/none表达零数据成员；enabled=false只允许none/none。旧调用省略enabled时保留原规则：任一scope非none为启用，none/none为撤销。新版UI区分“收回数据scope”和“停用租户关系”；原Revoke始终停用并换generation，不因普通role分配而启用。
- 迁移不自动把旧manager变member。manager-only在membership-v1兼容模式维持原行为；切换roles-v1前，
  审阅计划可明确创建零数据membership、分配members keys与受限模板，保留原Manager grant，保证无数据访问提升。

roles-v1的members操作要求：有效membership + members key + 当前Manager grant；写入再检查独立委派模板及影响。
manager grant仍有单独来源/版本/审计，不能通过普通role获得。首版manager grant/revoke继续显式operator命令，
运行时用户-角色分配不操作它。无membership/禁用membership的角色绑定无效。

## 5. 渐进启用、CLI兼容与真实业务接入

Namespace模式为`uninitialized`、`membership-v1`、`roles-v1`，mode只能operator计划修改，HTTP无关闭角色校验的开关。
迁移记录legacy_compat_eligible与来源snapshot；只有迁移时已存在的tenant可处于membership-v1。角色启用后不能退回兼容模式；紧急离线停用只能进入拒绝访问的uninitialized后显式恢复，不以关闭RBAC恢复服务。

- 追加迁移把**迁移当时已存在**的tenant ID（memberships/managers集合）登记为membership-v1，不授予任何role。
  旧用户/CLI grant在这些tenant继续原scope行为，members读写继续原Manager guard（包括manager-only）；新Access管理动作始终要求本地角色/委派，不走兼容fallback。管理页面明确显示“兼容模式，角色尚未控制业务”。
- 新库没有预置tenant/admin。首次CLI grant对新tenant创建uninitialized Namespace及membership；业务请求在初始化前拒绝。
  新tenant必须经过显式tenant bootstrap计划进入roles-v1，不能默认落到兼容模式以绕过角色。
- `grant -tenant/-subject/-read/-write`参数保留，始终只改membership。roles-v1下grant不是角色分配；README/开户验证增加明确role计划步骤。
  legacy模式的旧grant回归仍保留；新模式另验证“只有membership仍403，显式role后才成功”。
- platform与新Access管理动作始终使用本地角色管理，没有membership-v1管理后门。首位平台授权必须`access-bootstrap-check/apply`的精确SHA计划和事务审计。
- `access-adopt-check/apply`先输出每个subject的前后允许项、membership版本/generation、管理型零数据member变更及catalog hash。
  审阅者显式指定角色和绑定；可生成基于membership的**提案**，但绝不在migration/startup自动apply。
- 默认采用“不丢失现有业务能力”的切换检查：每个启用member在所有已启用Module上，原允许项都被新role覆盖，且不超过membership。
  有意收权必须逐subject列出并显式ack；没有覆盖不能激活。首位平台计划引用已存在的精确本地subject，只赋予明确列出的平台管理keys与有限模板；不创建账号、不授予tenant数据或默认Manager。tenant初始化另列角色、bindings、必要零数据membership及Manager，不与平台bootstrap捆绑暗授。
旧Casbin/平台grant不参与推导。保留能力的默认提案把原read范围映射到各read key、write范围映射到update/delete、create固定own；自定义命令必须在代码Spec声明legacy read/write或复合等价，没有等价定义时阻止激活而非猜测。提案按原scope给raw范围，不偷偷存更宽tenant潜在范围。
- 激活前验证所有启用Module已经接入服务端Guard并注册keys。历史v1生成Module不能伪称已接入；需要显式、可审查的服务升级diff后才允许roles-v1。
  未升级Module在roles-v1下拒绝注册/请求，不降级回membership。历史业务文件零变化的evolution只证明兼容模式的数据/源码保留，不假称它已支持新RBAC。混有未接入的旧Module时，不能激活任何tenant的roles-v1；已存在roles-v1的应用启动发现此类Module则拒绝装配。新旧Module声明必须通过独立真实请求测试与review，声明本身不是安全证明。

### 生成器与固定验收

新策略名`tenant-permissions-v1`；字段形状仍可沿用starter-crud/v1，旧`tenant-membership-v1`只作为历史合同读取。第17项同时保留签名888负例并给无tenant membership的测试主体显式本地platform行政角色，验证真实平台授权仍不能越过数据上限。
foundation兼容major提升到3，base-lock/receipt按各自版本读历史1/2，不把已有lock重写成新格式。upgrade-check报告授权合同变化和Module接入清单；record-base不等于tenant激活。
新receipt版本明确增加permission定义输出（确定9文件：当前8个输出加permissions.go，验收测试仍由独立verifier持有而不由generator生成），不把7/8文件旧receipt改标签冒充新版本。
模块名派生标准CRUD keys，生成`permissions.go`与服务Guard检查；SQL模板保持原字节，已安装迁移不得重写。
静态descriptor声明页面/动作需要的keys；capabilities是展示投影，服务器每次仍查DB。新“授权管理”descriptor支持platform入口，不要求伪造tenant选择；tenant分区只显示实际member且拥有对应管理key的租户。
/me投影增加membership状态/generation，capabilities增加逐Namespace允许项；浏览器保持单一session/tenant状态，不储存active-role。
权限刷新按实际允许项fingerprint触发view lease失效，单纯角色改名/无效binding变化不丢业务草稿；403/503仍不自动重放写入。
自定义activate等命令必须注册独立key与读取前置条件并在服务中检查，不只在按钮或HTTP adapter检查。

固定28项tenant/owner/version/audit分母保留：在roles-v1 fixture中显式分配足够角色后仍跑同一28项硬上限断言；
另设独立Role policy suite覆盖无role、缺action、own/tenant交叉、撤销、委派、管理边界，不把额外项混算为28。
Role policy suite确定14项：无role的read/create/update/delete；role无member；不同action范围不交叉；不同Module范围不交叉；
只读role不能写；role own受owner限制；binding撤销；role停用；role存储故障拒绝且无membership回退；
仅注入可信Principal而没有HTTP role middleware仍受服务Guard限制；伪造role/permission header不能授权。
继续拒绝有效receipt的owner mutant；新增“跳过某action role检查但保留membership”的mutant必须被独立suite拒绝。
历史冻结verifier/旧receipt只在兼容模式演练，不能据其通过批准roles-v1。

## 6. Module Interface与文件落点

不新建全局authz singleton；DB及代码目录由构造传入。只做一个有深度的授权Module：

- `server/internal/starter/access/`：domain types、Catalog、Namespace模式、逐key求值、Role/binding写入、委派/自我提升/最后管理员、版本和审计。
- 数据Seam：`NewGuard(db, moduleSpec)`；`guard.On(tx).Authorize(ctx, tenant, key)`返回不可由调用者伪造的Decision，
  `Decision.Constrain(query)`施加tenant/owner。ModuleSpec是本Module编译期常量，不从请求或generator包读取。
  身份/live account、membership、binding generation、role/profile有效性在此集中查询；业务服务仍负责领域输入与version。相同subject若在旧账号表匹配多于一个live账号，Guard拒绝，不用用户名/邮箱挑选。
- 管理Interface：`New(db, compiledCatalog)`提供ReadRoles/ChangeRole、ReadBindings/ChangeBindings、PreviewImpact；
  operator计划使用同一锁/校验/审计implementation，但只有CLI Adapter能建立operator身份，不能HTTP传body切换。
  拟新增access-bootstrap-check/apply、access-adopt-check/apply、access-profile-check/apply，apply都要求精确plan SHA和状态前提；GET/POST HTTP没有bootstrap/profile写入口。
- `runtime`组装完整只读Catalog，检测重复/非法keys和Module authorization revision；Access HTTP Adapter显式注册精确路由。
  access不import projects等业务Module形成环；将现有AuditEvent及requestmeta hook移到窄`internal/starter/audit` Module，`projects.AuditEvent`保留type alias供真实历史生成消费者使用。原表/JSON/事务语义不变，不顺便改其他业务模型。
- 业务：projects、customers、attachments、members和modules/workorders的service方法接Guard；列表/单条/写入都使用Decision。
  生成模板与独立acceptance/verifier同时更新，不给服务增加“未注入则allow”的可选路径。
- 前端：`web/src/api/starter/access.js`、`view/starter/access/{index,roles,bindings}.vue`、`starter/modules/access/index.js`。
  一套代码声明导航“授权管理”，内部platform/tenant分区；可访问项来自实时投影，不加载DB菜单或提供active-role selector。
- 精确路由：`/starter/access/platform/{roles,bindings,permissions}`与
  `/starter/tenants/:tenantID/access/{roles,bindings,permissions}`。另提供各Namespace下只读`assignable-subjects`，要求binding读写keys、模板及所选role完整覆盖后，才按live account/有效member过滤并分页返回subject/显示名/状态；不提供全局手机号/邮箱目录或自动姓名绑定。旧`/authority`、`/casbin`管理产品不自动恢复。
  Role CRUD与允许项更改、binding集合替换使用真实HTTP 400/401/403/404/409/503和既有envelope。

业务Guard以单一SQL快照读取该key的membership/role/binding，避免跨查询混合不同版本的action和range。
写业务授权检查和领域写/audit处于同一DB事务；已通过检查的并发请求可能在撤销后完成，首版不承诺跨IdP/HTTP线性一致fencing。

### 事务、预览与并发

所有授权状态写先做只读资格预检，再在事务内重新授权并锁Namespace行；PG FOR UPDATE，SQLite以条件更新Namespace revision先获得数据库写意图锁，不能只依赖进程mutex。失败回滚revision，busy/版本冲突拒绝而不放行。多Namespace按platform→tenant排序锁；
角色、binding、membership版本仍条件更新。Role create使用Namespace内唯一的服务端canonical name key避免未知结果重试重复创建；UUID仍由服务赋值，删除后以新UUID重建且不继承模板/绑定。角色影响预览含Namespace revision、角色/绑定版本、membership generations、catalog hash；
提交时锁内重算，预览过期409，不把预览token当授权。批量binding替换要求binding-set hash防丢更新。
单次HTTP允许项最多256，受影响holder最多1000；超过时拒绝并要求显式operator批量计划，不后台悄悄分批半成功。
撤权不强制重新登录：下一次实际DB授权读取生效；请求内通过检查后完成的情况必须在测试/文档区分。

## 7. Append-only schema与最小权限

建议新增`0011_access_roles.sql`：避开已验证fresh下游的0010_stocktasks；对未知下游仍执行迁移序号冲突预检，冲突时拒绝，绝不重编号已安装文件。
该新增迁移由legacy与v2 lineage共同执行；DDL只增加对象/列，第一次SQL回填没有任何role/binding/profile授权。历史13个SQL/contract字节保持，v2的authority_id=0不复活为active-role指针。

| 追加对象 | 关键字段/约束 |
| --- | --- |
| starter_access_namespaces | kind(platform/tenant)、tenant_id、mode、legacy_compat_eligible/source snapshot、admin_ceiling/catalog快照、version、authz_revision；platform固定空tenant，tenant非空 |
| starter_access_roles | UUID、namespace、name/canonical_name_key/description、enabled、version/timestamps、deleted_at；Namespace内未删除名称唯一，Namespace不可update |
| starter_access_role_permissions | role_id、permission_key、range、enabled，复合唯一；矩阵移除禁用该项，Role整体version保护允许项集合，不依赖runtime DELETE；role的Namespace决定key类型合法性 |
| starter_access_bindings | namespace、subject、role_id、enabled、membership_generation、version/timestamps；同Namespace composite FK和唯一键 |
| starter_access_delegation_profiles + grants + administrative-role白名单 | role UUID、精确Namespace、key×max range、operation flags、subject条件、membership ceilings、可分配行政role IDs、version/catalog hash；operator-only写 |
| starter_access_change_details | audit_event_id、before/after权限/绑定/模板差异、impact/catalog hash；不含password/token/IdP payload |
| starter_memberships新增 | enabled、generation；原read/write/version保留；scope从none变为非none可启用member但不会改旧binding的generation；旧非none行启用、旧none/none行停用；兼容模式仍维持原manager语义 |

首次迁移只登记既有tenant兼容模式及membership状态，零role/零平台授权seed。
Namespace(kind,tenant_id)唯一；role引用Namespace，binding以(namespace,role_id)复合FK拒绝跨域；binding唯一(namespace,subject,role_id)，非零generation仅适用于tenant，platform固定不读取tenant membership。role/profile许可key必须在代码Catalog合法，DB另约束range枚举、正version及generation；不得只靠浏览器验证。无账号UUID外键自动级联删除历史授权：解析成唯一live Principal并在服务拒绝歧义，保留审计/历史数据。
Role/binding/权限/profile与关联AuditEvent同事务；role/binding删除为版本化tombstone，不自动drop旧平台表。
旧Role→新Role/key的显式导入计划输出未映射URL/通配/跨租户项，必须人工映射或明确排除，不能自动展开`/*`。

PG runtime继续非owner/无DDL/TEMP/超级用户/继承owner能力。
新增最小权限：Role/role-permission/binding及membership的必要SELECT/INSERT/条件UPDATE，Namespace仅更新revision，
委派profile/模式/bootstrap证明仅SELECT（operator写），audit/detail INSERT；不用任意表DELETE/TRUNCATE或写历史ledger。
按业务需要的列/sequence明确授予，修改runtimeRole/readiness中的operator-only与可写白名单。
SQLite依赖相同服务校验/事务，不能把PG权限测试结果直接外推。
备份恢复增加全部access表、membership状态/generation和模板差异摘要；新/旧lineage都验证，恢复后同角色行为一致。

## 8. 权限与操作矩阵

| Actor/情形 | 数据动作 | 角色定义/权限矩阵 | 用户-角色 | membership | 模板/首位授权 |
| --- | --- | --- | --- | --- | --- |
| 匿名/无效Cookie | 401/503，不回退 | 同左 | 同左 | 同左 | HTTP不存在 |
| 有member无role（roles-v1） | 403 | 403 | 403 | 403 | 无 |
| 普通业务role | 逐key×membership范围 | 无 | 无 | 无 | 无 |
| tenant角色只读管理key | 不附带数据权 | 仅同tenant读取 | 依独立read key | 无 | 无 |
| tenant角色写key但无Grant authority | 不附带数据权 | 写403 | 写403 | 无 | 无 |
| 有限定模板的tenant授权管理员 | 仅另行授予的数据key | 完整覆盖/holder影响/版本/自我提升/最后管理员 | active同tenant member且覆盖角色及行政模板 | 仍需Manager + members.manage +独立ceilings及影响检查 | 模板不能HTTP写 |
| platform授权管理员 | 不绕过tenant/owner | 仅platform namespace | 仅模板允许的live账号；tenant另授权 | 不隐含 | 首位/模板修改仅operator |
| Manager grant但无members role（roles-v1） | 不附带数据权 | 无 | 无 | 403 | 无 |
| members role但无Manager grant | 不附带数据权 | 无 | 无 | 403 | 无 |
| operator显式审阅计划 | 不作为HTTP凭据 | 离线审阅/审计 | 同左 | 保留grant命令 | 精确SHA bootstrap/模板/adopt |

## 9. OIDC平台管理是本轮交付

密码与OIDC都先得到相同`identity.Principal`；权限只来自当前本地DB的角色/绑定/profile和membership/manager。
Role/模板变更不要求OIDC重新登录才看到本地撤销结果。

- 新Access管理group显式支持外部opaque Cookie；复用绑定generation、逐次introspection、live enabled-account，
  有外Cookie时失败不回退到有效GVA header。Cookie写请求必须精确Origin；生产Secure/HttpOnly/SameSite策略不变。
- 管理group的本地凭据只接受显式header JWT，即使开发业务GET保留旧x-token Cookie读取也不能把它带入管理group。
  middleware按group绑定不可变credential policy，共享相同认证Module，不创建第二个认证singleton。
- 不接受直接外部ID/access token、不信任realm-admin/realm角色、不过邮箱/用户名自动绑定，不从外部roles推导tenant或Manager。
- 先改oidc.md/AGENTS中“仅业务域”的适用描述为显式Starter业务+新授权管理group；仍禁止向旧管理产品隐式开放Cookie。
- 真正验证：同一local-password账号精确绑定Keycloak后，两种登录具有同一权限；external-only账号仍拒绝密码；
  OIDC行政账号真实打开角色矩阵/分配界面并写入，错误Origin403，无本地role的realm-admin仍403；
  会话仍active时本地role撤销在下一检查403，账号/绑定撤销401，IdP故障503且不回退。

## 10. 可选Keycloak client-role映射：不在本轮实现清单

本轮权威来源唯一是本地角色分配，因此没有两个grant来源的合并/冲突，也不声称外部角色同步已兼容。
后续只有用户明确要求时才实现映射，输入必须限定issuer+client-id+外部角色allowlist及已绑定的本地subject；realm-admin不是默认映射。

两种明确选项：

1. **建议型映射（较小能力）**：IdP角色只产生待审阅本地变更提案，经有资格的本地管理员批准后成为本地grant；
   本地为唯一权威，外部角色撤销不会自动撤销已批准本地grant。必须如此标注，不能称自动同步/实时撤销。
2. **外部来源托管（若明确要求同步时推荐）**：按角色/绑定明确origin owner，外部来源记录与本地来源分开审计；
   本地可暂停外部来源binding，reconcile不得自行解除暂停。独立本地grant仍可能保留访问，UI必须展示来源及有效允许项，不能把“外部撤销”误称“全部访问撤销”。
   外部赋予的内容始终受本地映射/可授予范围上限和实际membership约束，不创建member/manager。

第二种必须另行决定可信角色读取渠道和最大陈旧时间；仅introspection active不够。
已有access token的角色信息可能仍是颁发时快照，不能把active当作Keycloak当前role集合。
要么明确采用重新认证/短TTL的有界延迟合同，要么使用受限可信读取/事件与对账并在过期时fail closed；
这些都增加凭据/同步/运维范围，需要独立设计与真实Keycloak“旧会话active、role已撤销/映射改动/本地暂停/多来源冲突”测试。
本轮不留自动grant的隐藏开关，也不扩大为完整IAM同步。

## 11. 可提取代码与禁止整包恢复

基线模型/交互：SysAuthority、SysUserAuthority与authority.vue/apis.vue、user角色选择器可提取列表/矩阵/多选经验；
不带回菜单配置、defaultRouter、DataAuthority作为业务scope、角色切换、全局ServiceGroupApp。
adminaccess的live DB读取、独立授权与事务审计思路可复用，Casbin引擎不是必需依赖；旧URL/method通配策略不作为新permission目录。
旧CheckAuthorityIDAuth受UseStrictAuth开关影响，不能直接承担新委派上限。

角色目录/编辑、用户分配、授权求值分别放到上述access Module内部；只公开小Interface，不让每个HTTP/业务调用者自行组合角色、membership和委派SQL。
新变更按需恢复/提取具体文件片段并保留作者/版权，不恢复整个旧system/user混合文件而重接其认证/菜单闭包。

## 12. 编号验收与负例

1. 角色CRUD、权限矩阵、用户-角色分配在统一静态导航中真实可用；无DB菜单/active-role状态。
2. 所有五Module的业务服务和HTTP都使用key；list/get/update/delete/create及自定义命令无遗漏，缺role的完整member仍403。
3. 逐key合并符合第2节：不同action/Module的更宽范围不能交叉；membership/tenant/owner始终硬上限。
4. 平台/tenant隔离；跨tenant角色ID/绑定、同tenant foreign owner、未member分配、伪造subject/tenant/key/range均拒绝。
5. 拥有permission不等于可授予；无模板、超key/范围/目标tenant/行政模板白名单的变更拒绝；不能用普通role获得Manager。
6. 禁止自绑定/启用、自身scope上调、编辑共享role间接提升自己，以及用membership放大不可委派的其他key；预览/版本竞争409。
7. Role编辑检查全部现有持有人与完整raw允许项；角色停用/删除/撤销、Manager/成员/模板变更遵守最后管理员与事务审计；审计故障无半成功。
8. 旧tenant兼容模式行为保持；新tenant默认不绕过roles；逐tenant显式adopt/激活和manager-only零数据迁移可验证；旧platform/Casbin不自动转换。
9. 密码与OIDC同Principal同本地role结果；OIDC用户真实管理角色；Origin/invalid-cookie no-fallback/live账号/绑定/IdP故障和会话内本地撤权通过。
10. 生成Module注册keys且服务使用；原28项全部保留并通过，独立Role suite通过，owner和缺action-role检查的有效receipt mutants都被拒绝。
11. legacy/v2追加迁移、历史字节、非空/未知/篡改ledger、最小PG权限、备份恢复与恢复后的角色/manager/data行为通过。
12. README全新副本含显式bootstrap/role步骤；fresh新策略下游和历史兼容/显式Role升级两条演进证明；最终新head完整starter-gate及独立diff review。

### 验证命令（实施后必须可执行；此设计阶段未宣称运行新Role suite）

```bash
bash scripts/verify.sh
(cd server && go test -race -count=1 ./internal/starter/access/... ./internal/starter/... ./cmd/starterctl ./cmd/starterd)
# 上例另在专用临时PG设置STARTER_TEST_POSTGRES_DSN后完整运行，不能用SQLite替代。
(cd web && STARTER_E2E_ROLES=1 corepack pnpm run test:e2e)
(cd web && STARTER_E2E_ROLE_OIDC=1 STARTER_E2E_KEYCLOAK_ISSUER=http://127.0.0.1:18090/realms/starter-test corepack pnpm run test:e2e)
STARTER_VERIFICATION_REPORT_DIR=/absolute/disposable/reports bash scripts/verify-generated.sh
python3 scripts/verify-readme.py --out /absolute/disposable/readme
make build
# 使用已标记且本任务专属的PG容器，按production-delivery手册设置现有环境变量：
python3 scripts/verify-delivery.py
python3 scripts/verify-fresh-application.py --out /absolute/disposable/fresh
python3 scripts/verify-fresh-runtime.py --fixture /absolute/disposable/fresh --pg-container TASK_CONTAINER --pg-port TASK_PORT
python3 scripts/verify-evolution.py --target-commit FULL_REVIEWED_HEAD
python3 scripts/verify-dependencies.py --report-dir /absolute/disposable/dependencies
```

新增Role E2E/Role-OIDC fixture显式运行operator计划，不使用测试专属allow/跳过Guard。CI新增roles组并扩充keycloak/generated/delivery/evolution；
聚合starter-gate必须纳入这些断言。roles-v1初始化/兼容激活、模板写入拒绝、last-admin并发、membership generation不复活等测试同时跑PG与SQLite。

## 13. 选择、建议与提交/PR顺序

| 分歧 | 选择A | 选择B | 本设计建议 |
| --- | --- | --- | --- |
| action与scope | role级宽scope跨动作套用 | 每key独立range并集再与membership相交 | B；A有明确交叉提权反例，不采用 |
| 委派资格 | operator配置独立行政角色模板，runtime只受限分配 | runtime管理逐subject可再委派链/深度/撤销传播 | A首版；满足运行时角色管理，避免引入完整IAM；B另行扩展 |
| 多份委派模板 | 跨模板拼接操作/范围/目标资格 | 一份模板完整覆盖整次写后状态 | B首版；业务角色仍逐key并集，委派避免跨模板放大 |
| 零数据管理者/撤销 | none/none行只要存在就可绑定 | 显式enabled+generation，区分零数据active与revoked | B；不让撤销记录承载权限，不自动把manager变member |
| 新旧启用 | 所有tenant默认兼容，角色可长期不参与业务 | 旧tenant显式兼容，新tenant初始化后强制roles | B；既兼容原用户又避免CRUD管理壳 |
| 最后管理员与IdP可用性 | 强制始终有本地密码break-glass管理员 | 保护本地授权配置，外部可用性由离线恢复处理 | B；不擅自强制密码账号，明确非线性可用性保证 |
| Keycloak | 默认本地DB角色；本轮不做同步 | 外部来源托管/对账 | A本轮；B只有明确新需求才实施，不宣传成已完成 |
| 已有major2合同 | 同号替换授权语义 | major3且历史lock按版本校验 | B；历史兼容模式与新策略接入分别验证，不改写已记录合同 |
| PR交付 | PR20后叠加角色实现PR，二者一起满足新scope后才可合并 | 全部揉入PR20 | 建议A，便于独立审阅；PR20不能先单独合并掉用户需要的角色能力 |

实施提交建议：①schema/身份管理group与Guard Interface；②五Module/生成器真正检查；③委派、bootstrap/adopt与审计；
④静态管理UI和OIDC真实交互；⑤两lineage/PG/生成/下游/恢复/CI证据。每阶段保持可编译且不部署。
角色实现分支从经审阅的PR20固定head建隔离worktree，Draft PR以PR20分支为base展示角色diff，并注明PR19依赖；
合并前检查累计head的新scope全部AC，不以旧ade74662绿色代替。

父协调独立设计review后再明确继续实施；本草案已有具体推荐规则，不以关键授权规则TODO代替决策。
