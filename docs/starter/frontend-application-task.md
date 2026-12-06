# Starter frontend application — execution ledger

Baseline: `12779c4e232f8fb4a732ef59607e8bf438cf8b3f`; branch `feat/starter-application-shell`. Sole implementation worker; no merge or deployment authorized.

## Authorized contract

# Starter 前端应用复用方案 v2

2026-12-06；状态：修订设计，未实现。基线 `12779c4e232f8fb4a732ef59607e8bf438cf8b3f`。
工作分支 `design/starter-frontend-shell`。v1 保存在同目录 .v1.md；独立审查及问题处置见 REVIEW.md。

本次目标：一套主应用布局与导航，让新业务自动获得既有前端能力。复用既有 Vue/Element Plus 布局、组件和样式，不长期建设两套产品，不为上游兼容设前置工程。

## 1. 对 v1 的主要修正

1. 删除长期 LegacyLayoutAdapter 与“先完整复现旧工作台”的前置目标。保留业务/平台授权分离，不由此推出必须维护两套菜单。
2. 减少新基础设施：应用上下文先组合现有 /me 和 /capabilities；不新增第三个聚合 app-context HTTP 接口。
3. 将 sessionEpoch 与 viewEpoch 分开；跨租户迟到401仍可使同一会话失效，旧会话401不能清掉新登录。
4. Starter请求不能包装既有带副作用的Axios singleton；响应处理须先按epoch裁决，再修改凭据/界面。
5. 上下文重新读取不等于页面重挂载；网络暂不可用不等于撤权，避免无故丢表单。
6. PageContainer 是普通业务页默认，复杂页面复用应用布局/上下文即可；不强制万能表格或页面DSL。
7. 明确生产安装配置、最小PG权限与生成verifier接入，不把真正的生产wiring留到最后才发现。

## 2. 当前事实、术语与范围

“旧管理菜单”指 `web/src/pinia/modules/router.js:SetAsyncRouter` 调用 `asyncMenu()` 获取的角色菜单，再动态注册页面的链。它仍是现有实现；“legacy”只是架构命名，不是已有一套完整新菜单，也不是这些UI组件应废弃。

Starter页面当前在 `web/src/router/index.js` 作为顶级路由，绕开上述菜单加载；其自身只有页面内手写跳转，没有完整应用导航。

既有可复用能力：`view/layout/index.vue` 的结构；header/aside/tabs 的外观、折叠与交互；Logo/BottomInfo；Element Plus与主题。主要耦合点：aside读取asyncRouters、header读取authority并切角色、tabs依赖authority.defaultRouter。

当前生产starterd默认不开旧管理域；没有实际用户或旧部署兼容要求。新主入口以已交付Starter业务为准。旧管理前端代码可以暂留在未迁移目录，**不作为双产品兼容承诺**。本轮不擅自删除旧后端API、表、平台授权与审计链；代码退役需单独列清单、确认无引用后执行。

范围：统一布局/导航/登录完成路径；公共会话与租户状态；静态模块；五个现有Starter页面及模板；必要生产wiring；独立浏览器验收。
排除：更换框架、运行时插件、数据库下发组件路径、低代码DSL、新模块授权表、字段权限、跨租户业务工作流、旧数据迁移、高可用、完整后端授权重构。

术语：
- 页面声明：本地页面、路由、标题、图标、可进入提示，一处注册生成导航。
- 应用上下文：经服务器确认的本人身份、membership、manager、启用模块；用于呈现，不是授权凭证。
- sessionEpoch：当前凭据/会话代数，登录、凭据变化、账号变化、退出和会话失效时变化。
- viewEpoch：当前租户/业务视图代数，控制数据与表单更新；不能代替sessionEpoch。

## 3. 目标架构与复用界面

```text
本人 /me + /capabilities ─┐
                        ├─ 一个应用状态层 ─ 一份页面/导航模型
本地静态模块声明 ────────┘                │
                          复用并解耦现有Layout/Header/Aside/Tabs
                                         │
                              页面容器（默认） + 业务内容
```

公共展示组件接收导航/用户/面包屑/首页及操作回调，不导入legacy菜单服务或业务授权服务。通过小型props/slots传入必要差异，不新增一系列role/starter/legacy布尔开关。

主应用采用现有左侧导航+顶栏视觉。移动端复用Element Plus Drawer；主题、折叠、Logo、BottomInfo、版权品牌保留。旧布局其它模式不列为新应用必须全部支持的验收项。

标签页不是导航上线的前置：现有能力可保留，但首页与标签来源改为应用模型；默认不缓存业务组件。首个交付先验证侧栏/面包屑/进入和返回，标签的高级历史恢复另排。

若将来明确需要平台管理页面，可以加入同一导航模型的“平台管理”分区或独立管理入口，使用独立平台授权。不能让普通tenant membership变成平台权限；也不能为了显示侧栏给业务用户补造authority。**平台授权分离与菜单展示复用是两个问题。** 目前不新建无需求的platform adapter或角色配置平台。

## 4. 静态模块声明与新增业务的工作量

```js
// 设计Interface，尚未实现；沿用JavaScript，不要求引入TypeScript工具链。
export default defineModule({
  id: 'stockreservation',
  pages: [{
    name: 'StarterStockReservations',
    path: 'stock-reservations',
    title: '库存预留',
    icon: 'Box',
    order: 40,
    entry: 'dataReadable',
    component: () => import('./StockReservations.vue')
  }]
})
```

前端一份显式注册表派生Router children、侧栏、工作台入口、面包屑、标题。详情页可以隐藏于菜单，但须声明自身入口条件。所有组件是本地静态import，不接受服务器传脚本/组件路径。

导航可见 = 本地页面 ∩ 服务器启用模块 ∩ 当前租户满足页面entry提示。entry用有限已有能力谓词；它只约束UI，实际DTO、scope、复合资源owner、version及audit仍由服务独立检查。禁止把菜单显示本身视作grant。

普通接入不再修改公共Layout、侧栏、公共守卫或手写中央HTTP例外名单；但必须显式执行实际安装工作：

| 落点 | 具体工作 |
| --- | --- |
| 模块目录、前端静态注册表 | 新业务页/API/元数据和注册项 |
| 后端模块实现、registry | handler/service与精确路由集合，静态注册项 |
| `server/config/starter.go` | 启用模块的合法性校验；与静态catalog对齐 |
| `server/cmd/starterd/config.go` | 生产实际启用模块配置，不能只改开发路由 |
| migrate SQL、`deploy/starter/runtime-grants.sql` | append-only schema与最小app权限，不能缺grant或使用owner运行 |
| `scripts/starter-app.py` | 核对现有SHARED等接入点记录；若文件布局改变同步工具，不自动忽略业务差异 |
| 独立验收 | 真实starterd、最小权限PG和导航入口，包含模块关闭/缺配置负例 |

“必要配置”必须逐项列入安装diff allowlist，不作为可随意修改中央基础设施的口袋条款。构建拒绝重复ID/name/path、未知entry/icon、非法路径；新配置是否启用由实际生产装配验证。

后端同一精确BusinessRoute集合派生Gin注册与engine业务分类：先装配已启用模块路由集合，注册所有路由前安装boundary，再注册handlers并检查分类一致。模块不能声明自身为匿名public，也不能使用宽泛前缀例外；auth与写入Origin等profile受框架控制。HEAD/OPTIONS明确声明处理规则。

## 5. 服务器上下文：复用现有HTTP

前端单一应用store通过现有 `/starter/me` 与 `/starter/capabilities` 初始化，并为并发进入复用同一个进行中的初始化Promise。

- /me保留principal/memberships；如需显示已校验的账号昵称，可增加optional user.displayName，subject为fallback。不要为了昵称加载旧管理用户接口。
- /capabilities保留memberManagement/managedTenants/attachments/customers语义，增enabledModules（projects/workorders等实际启用列表）。这是配置提示，不是本人权限。
- 两条响应只含本人信息，no-store；不增加表、不发grant、不暴露账号/凭据清单。
- 两个请求都成功、schema可理解且subject有效，才提交新的上下文。任一失败不能用半份数据生成可写页面。首次失败显示重试状态。
- 不承诺两个响应为DB线性一致快照，业务API仍实时查权限。如果以后测量证明聚合有实质价值，再审新接口。
- 保持旧字段响应兼容，检查现有HTTP/JSON断言，不用删除断言处理加字段冲突。

矩阵（当前租户）：

| 权限状态 | UI与请求 |
| --- | --- |
| 未认证/会话失效 | 登录入口；清空业务视图，不发业务请求 |
| 无membership且非manager，或none/none | 无授权提示，隐藏数据模块；深链明确403 |
| own/tenant read + write none | 按读范围浏览，写按钮禁用 |
| read none + own/tenant write | 仅支持合法创建/upload的页可进入；不发list/detail，成功后只给确认 |
| read own/tenant + write own/tenant | 读写独立；UI行提示不扩大服务器范围 |
| 仅manager | 可进入该tenant成员管理；没有隐含数据权限 |
| 模块关闭/版本不兼容 | 明确不可用；不调用缺失API |

复合资源操作可能需要read与write等组合，应在具体页面声明；不能把所有业务强制解释成CRUD或盲写。成员管理grant仍与membership分开；不引入菜单角色映射新授权模型。

## 6. 会话、401与请求副作用

现有 `utils/request.js` 直接接受new-token、弹全局错误，并在回调中ClearStorage/router.push；不能从外面再包一层就声称已由应用控制器接管。

Starter使用独立响应处理的请求实例，共享同一凭据存取接口与HTTP库，而非调用原singleton。可提取没有UI副作用的Axios构建/认证头代码，但不得复制JWT/外部身份引擎。旧管理singleton不作为新应用请求路径；现有API文件逐个迁移。

初始化、业务请求、登录、captcha、外部会话探测/退出等相关链必须按明确策略接入；不能业务实例修好而登录还经旧拦截器污染状态。

每个请求捕获sessionEpoch和viewEpoch：

| 响应 | 裁决 |
| --- | --- |
| 任意租户的401，sessionEpoch仍相同 | 会话整体失效，清空业务状态；即使viewEpoch已因切租户变化也不可忽略 |
| 旧sessionEpoch的401或new-token | 不得退出当前新会话、写凭据、跳转或弹新会话错误 |
| 非401业务响应，viewEpoch已改变 | 不得更新新租户数据、按钮、表单或提示 |
| 同会话同视图正常响应 | 当前最新请求可以提交；读响应仍按requestSeq避免乱序 |

epoch只保护JavaScript可控的token/store/UI副作用，不能阻止浏览器在JS处理前应用HttpOnly Set-Cookie。OIDC callback设置Cookie、logout清Cookie沿用原协议。必须把同窗口login/logout/账号切换串行化：上一logout未完成前不发替代登录或跳新SSO；超时/取消不能当作服务端未执行，显示认证变更结果未知，不自动发替代认证。测试故意延迟logout再尝试登录的顺序。跨标签共享Cookie变化仍须在重新聚焦/请求时重新确认本人身份；本方案不以epoch宣称阻止跨窗口Cookie竞争，若产品要求跨标签并行换账号，须补同源协调契约与多页测试。

只有会话控制器可以改变凭据/登录状态；任何new-token也必须先验sessionEpoch和当前认证模式，生产starterd本身不滑动续期。并发401只触发一次失效。明确登录重试/换账号时先更改sessionEpoch，只有最后有效登录attempt可以保存结果。共享凭据层须约束所有写入口；若保留旧管理入口，禁止其迟到拦截器改当前Starter凭据。

外部Cookie存在且无效仍不能fallback。沿用现有服务器优先级、启用账号查询、Cookie写入Origin、introspection及黑名单。UI凭据存在不算已认证；初次进入须成功确认上下文。

本地/SSO登录复用现有表单与品牌，但完成动作进入当前应用初始化，不调用旧SetAsyncRouter。returnTo只允许router已知的站内页面。主动退出先dirty确认，然后调用服务器吊销；失败时锁定并允许重试，不能声称已退出。强制失效无需dirty确认即可清理受保护数据。

## 7. 生命周期、网络失败与租户切换

全局当前租户是普通单租户页面的默认便利，不是后端授权来源。范围为有效数据membership与managedTenants并集，模块另筛选可用性；无真实租户名称表时展示tenantId，不伪造名称。

选择优先级：范围内URL提示 → 同账号本标签页的有效上次选择 → 首个可用tenant → 无tenant。URL/存储都需校验；不强制其它浏览器标签同步切换tenant。

正常进入/显式刷新/窗口聚焦可刷新上下文（去重），**相同subject/tenant且权限未变时，不递增sessionEpoch/viewEpoch、不重挂载页面、不关闭编辑框**。只是一次查询，用requestSeq控制先后。确认权限减少时清掉不再可见的数据与表单；刷新取得不同subject时先隔离旧会话，再重新初始化。

### 统一导航提交入口

所有可能改变业务上下文的路径都经过 `requestNavigation(proposedLocation, action)`：侧栏、tenant选择器、标签点击/关闭、工作台、浏览器前进后退与同一路由query变更。tenant选择器不直接v-model修改已提交tenant；标签也不先splice历史再调用router。

顺序：
1. 解析proposed route、候选tenant与动作；验证有效性，但不改store、storage、tabs或清空数据。
2. 统一确认是否失去dirty编辑上下文。取消时当前URL、tenant、表单、tabs和storage均不变。浏览器history先改URL的场景通过router取消导航恢复已提交位置，不留URL/store分裂。
3. 以navigationSeq序列化确认，过时动作作废；等待router导航确认。所有拒绝条件在guard中完成；不在beforeRouteLeave之外漏掉同实例query更新。
4. 导航成功后的唯一commit步骤同步应用tenant、路由标签和storage。仅当上下文实际改变时递增viewEpoch并清旧行/表单/owner提示/页内状态；不能多个watcher抢先提交。
5. 当前模块不可用时在proposed阶段选择工作台及提示，再统一提交。读取新上下文失败则进入明确unavailable状态，不自动倒回曾获准tenant继续操作。关闭当前标签需下一路由成功后才删旧标签；非当前标签只有dirty受影响时才确认。

sessionEpoch不随普通导航改变；viewEpoch用于路由实例离开/租户切换，不能只比较tenant字符串。A→B→A也应使首次A响应过时。每次上下文读取另用requestSeq防乱序。旧mutation不能被浏览器取消视作服务回滚，结果不自动投影到新tenant。标签首版不保存业务数据；允许保留路由入口，但必须按新tenant重验。

错误分级：
- 已确认401、权限撤销、subject/tenant改变：清除不应再展示的数据和表单。
- 同subject/tenant的临时网络失败或503：保留草稿及已显示数据，标记暂不可用/数据可能过期，禁提交并给重试；不要伪装成撤权或静默授权。
- 业务403：刷新相关权限；不把单项命令拒绝直接解释为全会话失效。
- 409：保留输入与旧行，显式刷新/重新确认版本；不自动覆盖。
- mutation响应丢失：显示结果未知，刷新确认，禁止自动重放。

跨tenant报表/并行工作区是明确的后续业务需求，届时定义独立页面上下文与服务授权；不能为此解除普通页面的隔离默认，也不要求所有未来页面都只有一个tenant。

## 8. 哪些是硬要求、哪些可以变化

硬要求：身份和服务授权、租户数据隔离、版本/审计、单一凭据写入口、响应代数、正确无障碍语义、统一导航可发现性与基本错误状态。

默认可复用：页面标题/工具栏/间距、列表状态、分页、复制ID、状态标签、dirty提示、常规列表/表单；优先沿用Element Plus，不先造一套组件库。

允许变化：仪表盘、看板、地图、全屏编辑器等可使用普通Vue自定义布局；只需接同一应用导航、上下文和状态契约，不强制套ResourceList/PageContainer结构，也无需为普通视觉变体每次单独审批。安全/生命周期例外才需单列验收。

最小公共集：AppFrame/Sidebar导航投影、PageContainer（默认）、通用反馈与tenant task；EntityId/StatusTag有至少两个实际复用点再抽取。不要每个slot套一层wrapper。

保持现有业务HTTP envelope/offset，不虚构total；中文默认文案。业务名称/SKU优先，完整UUID辅助复制；未知状态有明确文字。只写成功不发非法GET。普通业务页面的间距/标题由公共样式控制，但大小token可按内容密度调整，不把固定像素当所有页面的验收标准。

dirty确认只在确有未保存修改且将失去编辑上下文时触发；成功提交解除。换tenant、关页、导航离开统一一次确认，窗口聚焦或数据刷新不得触发。浏览器退出使用浏览器支持的离开提醒，不宣称能阻止所有关闭/崩溃或自动保存。

## 9. 副作用、成本与控制

| 约束 | 代价 | 控制 |
| --- | --- | --- |
| 静态模块/菜单 | 排序、标题、安装变更通常需要发布，业务运营不能任意在线配菜单 | 当前无人使用，接受Git审核；有真实运营需求再增受控配置 |
| 统一租户 | 切租户会重读，跨租户并行任务不自然 | 本标签内默认；特殊业务另定义多上下文，不放宽服务器权限 |
| 公共布局 | 样式修改影响多页，共享模块回归面变大 | 纵切迁移、少量展示fixture、复杂页面可自定义内容 |
| 默认不缓存业务组件 | 标签间切换要重读，未保存表单需要确认 | 先正确再测量；按subject/tenant隔离缓存可后续引入 |
| 服务器上下文确认 | 初次进入多两次小请求，身份依赖失败影响进入 | Promise去重；刷新不重挂载；不再新增第三接口 |
| 严格响应生命周期 | 请求封装复杂，401与数据竞态很容易写错 | 两类epoch、集中副作用、确定性乱序测试 |
| 实际生产接入验收 | 首轮工作量高于只做页面 | 以最小纵切先验证，避免所有页写完才发现配置/grant缺失 |
| 无旧管理台兼容承诺 | 旧管理页面未来如要用于产品，需另行适配导航与平台能力 | 显式退役/迁移清单，不隐式删除后端权限与数据 |

## 10. 无障碍、路由与兼容

保留hash及原五个Starter地址；统一父路由 `/starter`，index是工作台，业务构建 `/` 进入此处。深链/刷新/返回/标签都走同一入口校验。已知无权限页403，未知页404，可回工作台。

导航使用真实链接和单一导航模型，当前页有aria-current及非仅颜色标记。一个main和页面h1，跳过导航、清晰表单label、键盘焦点与反馈可达。移动Drawer应有名称、Escape/关闭、焦点返回、背景不可交互。

验证1440/1280/390/320 CSS px、200%文字、浅深主题；表格可局部横向滚动，全页不溢出。截图等字体/布局稳定，检查实际任务链而非只存在CSS class。复用Element Plus已有行为，不新增复杂手势/polyfill。

无新增表或历史migration修改；保留现有OIDC/平台授权/成员授权/服务事务安全。旧前端路由迁移目标逐项记录；本轮承诺的是五个Starter业务地址，不把全部旧管理功能回归作为新应用前置。版权/品牌不变。

历史库存实验、冻结Oracle和两轮修复结果不改写；新UI验收独立版本，复用原HTTP/SQL规则并明确旧DOM断言的适用性变化。

## 11. 文件落点与实施分期

提议落点（名称可按仓库已有模块合并，不强制创建全目录）：
- `web/src/view/layout/`：复用并解耦现有Layout/Header/Aside/Tabs，清除主应用对旧角色菜单的直接依赖。
- `web/src/starter/modules/`：静态页面声明与显式注册。
- `web/src/starter/{session,context,navigation}/`：应用状态及纯导航投影；避免把每个函数各拆成一层。
- `web/src/api/starter/client.js`、已有projects/auth/members等API：副作用独立的请求、共享凭据，扩展me/capabilities。
- `web/src/components/starter/`：有实际复用点的页面容器/状态展示。
- `web/src/router/index.js`、`permission.js`、登录完成动作：统一入口。
- `server/initialize/starter.go`、静态registry/config/starterd/runtime-grants：精确生产wiring。
- generator/view模板、canonical workorders、verifier harness与独立浏览器：模板和验证接口一起维护。
- docs/aiDoc/AGENTS/业务记忆与索引：写清默认接入契约；新增目录必须纳入lint。

### PR1：一个可运行的应用纵切

复用现有布局外观，提供单一业务导航；先迁移projects、一个自定义操作测试模块。实现两条现有上下文接口扩展、会话/视图epoch与请求副作用隔离；真实starterd+最小权限PG必须跑通配置、registry、grant、登录和操作。无需先重建全部旧管理台。

先完成确定性epoch/拦截器验证再接页面，避免用目测验证竞态。退出：普通账号无legacy授权可导航；write-only/manager-only/失效/503/租户切换符合矩阵；安装diff明确且无中央Layout/边界例外手改。

### PR2：迁移现有业务页和模板

迁移customers/attachments/members/workorders，统一页内反馈与可选页面容器，删除重复tenant/logout/导航拼装。更新模板与canonical输出的精确重放；verifier保留原28项领域断言，增加新模块描述/完整装配检查，不能只编译Vue就宣称导航安装成功。

生成模块的前端descriptor明确为生成产物，不交给实施者手写：在原七文件外新增 `web/src/starter/modules/<name>/index.js`，使用manifest已有name/label、默认icon；CRUD入口明确为 `any(dataReadable, dataCreatable)`，以支持write-only。需要读取目标的自定义业务可以显式使用dataReadable。本轮不为菜单扩充领域字段DSL。手工安装只负责中央注册表导入和显式启用。

收据结构仍使用同样的format/generator/files字段，但格式明确升级为 `starter-bundle/v2`、生成器标识 `startergen/v2`；新verifier独立维护八路径allowlist、逐文件哈希、额外文件拒绝与新canonical重放。`starter-crud/v1`业务输入和28项HTTP/SQL政策保持。旧bundle给出明确需重新生成的拒绝消息，不偷偷接受或强行维护双bundle实现；历史七文件重放证据保留原基线。八也不是永恒不变量，后续按bundle版本解释路径集合。

`verifier.go`目前直接candidate.Register到独立harness；若HTTP注册Interface变化，harness须调用新入口，保留相同独立领域断言。编译/lint检查要覆盖descriptor，完整app安装E2E验证它能进入公共导航；isolated28项不能冒充整应用安装验收。

### PR3：全新下游验收、退役清单与收尾

真实starter-app CLI从新foundation创建独立应用，安装包含领域操作的模块；验证导航、权限、租户、嵌入式生产UI与全部适用CI。旧管理菜单链停止作为新主入口依赖，输出未迁移旧代码和可删除清单；没有真实需要就不创建永久legacy adapter。

验证工具的foundation/application模式与uninstalled inventory迁移号分配是独立基础修复；可与PR1并行，不阻塞普通布局设计，但PR3“下游CI全绿”前必须完成。不能通过豁免app迁移/安全检查达成。

## 12. 编号验收与验证命令

| AC | 必须成立 |
| --- | --- |
| 01 | 普通业务账号无需legacy菜单/平台grant即可进入完整布局；请求记录无管理菜单调用 |
| 02 | 同一页面声明生成侧栏、工作台、路由和标题；自定义模块无需改公共Layout/守卫/中央路由例外 |
| 03 | 最小生产PG账号下starterd真实启用模块并通过操作；配置/registry/grants缺一即失败 |
| 04 | 五个业务深链、刷新、返回和已知403/未知404正确，无循环跳转 |
| 05 | 只读、只写、own/tenant、none、manager-only矩阵；只写成功后无list GET |
| 06 | 切租户无旧行/旧表单/旧回调覆盖；不把取消HTTP当服务回滚 |
| 07 | 旧租户迟到401使同session失效；旧session401/new-token和旧bootstrap Promise不能改新登录；A→B→A拒绝旧A回调 |
| 08 | 401/登录/会话确认副作用不经旧拦截器绕过controller；并发失效只发生一次；延迟logout完成前不启动同窗口替代认证 |
| 09 | 窗口聚焦/上下文刷新不关闭dirty表单、不重挂载相同视图；503保留草稿并锁提交 |
| 10 | 确认撤权/账号变化清受保护数据；无效外部Cookie不fallback，OIDC原链不变 |
| 11 | tenant下拉、同路由query、浏览器返回、标签切换/关闭都先确认后提交；取消后URL/tenant/表单/tabs/storage一致不变；强制失效不能被dirty阻止 |
| 12 | 409保留输入显式刷新，mutation不自动重放，结果未知有确认路径 |
| 13 | 标题/空态/状态文案清晰、ID完整可复制；复杂页面仍可用普通Vue布局 |
| 14 | 桌面/390/320/大字/浅深主题操作可达，全页不溢出 |
| 15 | 键盘导航、Drawer开关、焦点返回、表单label/反馈可访问 |
| 16 | v2生成descriptor及全部八文件精确重放；v1 bundle明确拒绝；原领域28项及owner缺陷检出保持 |
| 17 | HTTP自定义路由全Engine到达；未声明/未启用路由拒绝，平台/tenant授权无混用 |
| 18 | 真实embedded生产UI验证，无Vite/Nginx运行依赖 |
| 19 | foundation与fresh downstream各自适用CI全成功，报告全部失败/不适用项 |
| 20 | 公共底座本次不新增业务schema、不改既有授权语义/历史migration/冻结实验；验证模块可显式追加migration与最小grant；旧代码去留有清单 |

新增回归按相邻现有Playwright与Go integration结构实现；需可控延迟而非真实随机网络制造竞态。自动测试验证行为，稳定截图与人工审查负责层级/密度和任务清晰度。

已有命令（本设计尚未执行实现验证）：
```bash
(cd web && pnpm install --frozen-lockfile && pnpm exec playwright install chromium)
bash scripts/verify.sh
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/tests -v
(cd server && go test ./initialize ./middleware ./internal/starter/... ./cmd/starterd ./config)
make build
```
PG/Keycloak/delivery/evolution按operations和CI使用disposable fixture；不在文档填实际凭据。新增UI/模块状态测试必须纳入scripts/verify.sh与CI；lint扩大到所有新增模块。fresh app安装diff与最小PG不能用isolated compile替代。

## 13. 风险、回退与维护

主要风险是请求/凭据状态迁移及生产接入遗漏；先纵切、后批量迁移。公共底座此次不新增业务schema；测试/下游模块允许显式追加migration与grant。底座回退为前一已验收的完整Go+dist发布包；前后端同包原子发布。任何模式/模块兼容错误明确阻止受影响操作，不回落到旧管理角色。

实现需要新增授权表、改变scope/OIDC身份优先级、放宽业务路由、修改历史SQL或验收Oracle时，先更新范围和矩阵。静态模块与框架Interface若有实际变化，在生成器与verifier中显式版本化；不根据局部编译通过推断生产可用。

长期维护约束仅固定共同的身份/上下文/生命周期/导航要求，不固定业务布局、表格结构或所有像素。专用Starter bundle瘦身、静态资源缓存、公共后端授权审计提取、运行时菜单配置按实际需求另排。


## Execution evidence

- Initial inspection: branch/worktree match; only plans seed untracked. Required repository and operations/OIDC documents read.
- Milestone 1: pending.
- Milestone 2: pending.
- Milestone 3: pending.
- CI/PR/reviewer: pending. No acceptance criterion reported passed yet.

### Implementation checkpoint (not a milestone acceptance)

- Isolated Starter Axios transport, session controller, static page registry, shared existing layout/header chrome, application context/navigation and initial five-page integration implemented.
- Generator bundle v2 descriptor and independent eight-path verifier implemented; generated historical SQL compared byte-for-byte before installation (unchanged).
- `node --test web/tests/unit/*.test.js`: 6/6 passed (epoch/auth serialization and module permission projections).
- `cd server && go test ./initialize ./middleware ./internal/starter/generator ./internal/starter/verifier ./internal/starter/routecontract`: passed (log `/tmp/starter-shell-go2.log`).
- `corepack pnpm install --frozen-lockfile`: passed using Node24/pnpm10.34.8; first lint failed because dependencies were absent, installed and reran.
- Initial production frontend build passed (`/tmp/starter-shell-build2.log`).
- Initial real SQLite browser owner CRUD/tenant switch/read-only/anonymous suite: 3/3 passed (`/tmp/starter-shell-e2e.log`).
- New application browser suite exposed a test interaction with a modal blocking the background tenant picker. Changed the test to exercise browser hash navigation while dirty; production modal behavior remains enforced. Revised suite pending.
- No full gate, PostgreSQL, Keycloak, fresh downstream, CI or PR success claimed. All AC remain pending full evidence. Remaining: auth/request race coverage, tabs, permission refresh errors, production custom module fixture and runtime grants, foundation/application gate modes and migration allocation, final audits and independent review.

- Foundation implementation checkpoint committed as `965dbf6e` (not milestone acceptance).
- New application browser regressions now 8/8 passed (`/tmp/starter-shell-application3.log`): real hash cancellation needed Element Plus `closeOnHashChange:false`; otherwise the confirmation auto-closed on the very history change it was guarding.
- Generator first local run failed because descriptor referenced nonexistent `Manifest.TypeName`; corrected to explicit `pageName` formatter, generator/verifier unit tests subsequently passed in `/tmp/starter-shell-go2.log`.
- Entry `dataAccessible` names the finite OR of dataReadable/dataCreatable. No scope semantics change. PageContainer is default; custom Vue content remains supported.
- Existing browser UI selectors are being migrated to one global tenant selector. Existing 409 domain checks now additionally require retaining edited input and explicit cancel/refresh before viewing the newer server row; the server newer-version assertions remain. No HTTP/SQL policy oracle removed.
- First new request race browser test exposed old-session 401 bypassing the stale-error branch. Fixed by rejecting old session before the 401 branch (`client.js`); same-session old-tenant401 retains session invalidation behavior. Rerun pending.
- First generated end-to-end verifier attempt replayed all 8 files, then failed its clean-source prerequisite because build updated component inventory; inventory committed in `0fee7763`, rerun in progress.
- v2 generator end-to-end passed (`/tmp/starter-shell-generated2.log`): exact eight-file replay, workorders 28/28, uninstalled inventory 28/28, expected broken-owner rejection 22/28. This is explicitly isolated domain evidence, not whole-application installation.
- Python tooling tests: 13/13 passed (`/tmp/starter-shell-python.log`).
- Migrated customers browser suite: 4/4 passed (`/tmp/starter-shell-customers.log`), including preserved 409 input and explicit newer-row refresh.
- Added a real `starter-app create` fixture installer with a generated + explicitly customized stocktasks activate command. Its finite install allowlist includes registry/config/starterd/runtime grants/central descriptor import and eight generated files; no layout/guard/boundary changes. Runtime proof remains pending.
- Tooling now explicitly identifies foundation/application from a validated tracked base lock. Both modes validate every migration sequence and preserve pinned core checksums; no security test is skipped. The uninstalled inventory verifier candidate uses the next free number in a temporary manifest, without rewriting any installed SQL or canonical historical manifest.
- PostgreSQL race suite passed with a newly created labelled disposable PostgreSQL16-alpine cluster on loopback54698 (`/tmp/starter-shell-postgres.log`); no existing database/container touched.
- Attachments migrated browser suite: 4/4 passed (`/tmp/starter-shell-attachments.log`).
- Fresh downstream built from foundation `4d4b8266`, application `dfe5e5da`: actual starter-app create, finite14-path install, production build, and least-privilege embedded starterd HTTP + 3 browser tasks passed (`/tmp/starter-shell-fresh-v2/report.json`, `runtime.log`, `/tmp/starter-shell-fresh-runtime.log`). No Vite/Nginx in that runtime. Missing grant returns500; undeclared command/foreign tenant/HEAD404; stale command409. Missing config/registry negative builds and final-head recheck remain pending.
- One parallel browser launch failed to bind18888 while another suite was running; rerun sequentially. This was a test runner scheduling error, not a product pass. Subsequent suites must run sequentially.
- First complete `scripts/verify.sh` run passed full Go vet/race/build, state tests, lint/build and original projects3/3, then stopped on new Drawer focus regressions (application9/12). This is a failed full run, not a green gate. Trace showed `close-auto-focus` has no Event parameter and background inertness was not released before focus restoration. The handler now explicitly commits drawer=false and restores focus after Vue flush; targeted390px regression passed (`/tmp/starter-shell-drawer-fix4.log`). Full rerun pending.
- Refined refresh invalidation to clear only confirmed reductions affecting the current tenant/module (or subject change), preserving drafts on unrelated membership/display/capability additions.
- New local credential rotation advances sessionEpoch while preserving viewEpoch; old credential requests cannot invalidate the rotated credential. starterd production itself still does not slide/renew sessions.
- Added `frontend-application.md` with default integration/lifecycle contract and a referenced old frontend retirement inventory. Main entry no longer imports SetAsyncRouter or the role-menu guard chain. No old backend API/schema/platform/audit data deleted.
- A later application test failure was a test-only request classifier: it counted Vite's JavaScript source import `/src/api/system/sysError.js` as a management HTTP call. Restricted the assertion to actual `/api/` request paths; management HTTP calls remain forbidden.
- Fresh final-build browser found the command insertion script silently missed its generated button after availability markup changed. Installation now asserts the exact insertion point exists before customizing; no isolated CRUD result is treated as command-UI proof. Rebuild/rerun pending.
- Current application browser suite: 12/12 passed (`/tmp/starter-shell-application6.log`), including request-generation races and 320px/200% dark Drawer focus restoration.
- Keycloak26.8.2 daemon pull stalled via proxy. Downloaded its public amd64 manifest/config/layers directly, verified each SHA256 and loaded exact26.8.2 image; server reports Keycloak26.8.2. Transfer archive cleaned after load to protect local disk; `/tmp/starter-shell-keycloak-pull.log` retains digest evidence. Actual Keycloak tests pending.
- Fresh v3 actual installation/runtime succeeded including all missing-installation negatives (`/tmp/starter-shell-fresh-v3/report.json`): production stocktasks UI button invokes real exact activate route; missing config not advertised+404, missing registry startup rejection, missing table grant500. Fixture includes generated pathInfo as an explicit15th install path and commits it so application-mode gates remain clean.
- Additional real browser suites passed: workorders3/3 (`/tmp/starter-shell-workorders.log`), admin boundary4/4 (`/tmp/starter-shell-admin.log`), members4/4 (`/tmp/starter-shell-members.log`). HTTP assertions retain platform/tenant separation, shared-grant versions and no overwritten grant.
- Provisioning browser2/2 and real Keycloak26.8.2 browser4/4 passed (`/tmp/starter-shell-provisioning.log`, `/tmp/starter-shell-keycloak.log`), including OIDC cookie/Origin, external-only local denial, unbound external administrator, live IdP revocation and attachments. Server OIDC authorization semantics unchanged.
- Delivery verifier gains explicit alternate loopback ports/container prefix and a local-disposable mode requiring the task's exact container label. CI defaults and every delivery assertion remain; this avoids occupied host18081/18082 and an unrelated host5432 database without pretending this host is GitHub Actions.
- Shared user-store token exposure is now a read-only projection of the controller credential layer, removing the legacy VueUse storage/cookie writer and stale same-window token cache.
- Additional deterministic browser coverage: browser Back + canceled tab-close preserve draft/URL/tabs; confirmed permission reduction clears draft while manager-only navigation does not grant projects; unknown mutation response retains input, locks submit and is not replayed on refresh. Delayed-auth test initially used an ambiguous unanchored login-button label when an SSO button exists; selector anchored before rerun.
- Production delivery passed (`/tmp/starter-shell-delivery.log`, `starter-release/verification/report.json`): deterministic release hash replay,11 SQL privilege denials, real low-privilege CRUD/blob/audit, audit rollback, readiness faults, original/restored embedded browser3+3,13-store pg_dump/restore digest match and cross-process logout revocation.
- Fresh application-mode generated gate passed (`/tmp/starter-shell-downstream-generated.log`): mode/application lock validated, canonical8 replay,28+28 independent cases, expected owner defect rejected. Fresh application full Go vet/race/test/build passed (`/tmp/starter-shell-downstream-backend.log`).
- SSO initiation now explicitly waits for server logout within the same authentication operation, clears the previous local credential only after that succeeds, and locks further authentication while redirecting. This closes a found credential-mode gap when starting SSO from a prior local account; no JWT or external identity verification is duplicated in the browser. Added deterministic controller coverage.
- Historical evolution attempt failed with npm ECONNRESET after mirrored-registry downloads (`/tmp/starter-shell-evolution2.log`). Rerun uses per-process direct official registry and npm's documented replace-registry-host=always; historical package-lock bytes/integrity remain unchanged. No package-manager downgrade, dependency replacement or security exemption.
- Delivery CI now runs fresh downstream full verify, PG race suite, dependency gate and disposable Keycloak in addition to embedded command/runtime negatives. Foundation/application modes preserve all migration/security assertions; historical evolution remains separately versioned evidence.
- Defensive audit found logout-unknown state was visually reported but could become interactable after the request spinner ended. The controller now rejects non-auth requests while auth-changing/unknown/redirecting/expired, and page availability includes controller readiness. Explicit logout retry remains available. Added the state assertion; final full verification rerun required after this fix.
- Direct-registry evolution reached a real registry conflict (`/tmp/starter-shell-evolution3.log`); inspected exact stages in a new disposable merge reproduction (`/tmp/starter-shell-evolution-conflicts.log`). The only unresolved path is modules/registry.go: old app declares Register(group), new framework collects exact Routes. Added a narrowly checked fixture-only resolution preserving the seven historical business files and collecting that old registrar's exact Gin handlers into the new route contract. Unknown conflict paths fail; raw conflict and resolution reports are retained. No product legacy layout/HTTP adapter is added; new modules still require v2 output and exact production registration.
- Invalid URL tenant hints are now canonicalized to the independently validated selection before navigation commits, preventing a foreign/array hint remaining in URL while a different authorized tenant is displayed. This follows the specified URL→validated prior selection→first selection priority and grants no server access.
- Evolution v4 passed the after-upgrade HTTP/SQL28/28, then the frozen v1 Go verifier invoked the upgraded repo's v2 web checker, which correctly requires the absent eighth descriptor. Kept both current v2 and baseline assertions unchanged: historical verification now explicitly selects the exact archived baseline web checker together with its already pinned Go verifier via a disposable command launcher. Reports record that baseline checker's SHA. The upgraded application files and current v2 verifier are not edited or made to accept v1 bundles. This is versioned historical evidence, not fresh v2 UI evidence.
- Header now visibly identifies the server-confirmed account (optional displayName, subject fallback), with wrapping instead of exposing legacy role fields. Added controlled old-bootstrap replacement-login race and a320px/200% actual business form task.
- Complete `STARTER_E2E_WEB_PORT=18187 bash scripts/verify.sh` invocation exited0 (`/tmp/starter-shell-verify-final.log`): full Go vet/race/build,8 state tests, lint/build, projects3, application16 at discovery, workorders3, admin4, members4, attachments4, provisioning2, customers4, v2 canonical8 +28/28+28/28 and expected22/28 owner rejection. Later added logout/bootstrap/mobile tests and account display receive targeted/current-CI verification; they were not part of that earlier16-test discovery.
- Final PG race invocation exited0 (`/tmp/starter-shell-postgres-final.log`). Python tooling14/14 passed (`/tmp/starter-shell-python-final.log`).
- Evolution v5 exposed that pinning the generator to the P3 application base produced pre-existing copied AuditEvent models, so the original P4 correlation assertion failed. Corrected the tool pin to the fixture's original P4 target (`46d219f4`), before any --target override: this is the historical seven-file generator originally used by that experiment (shared public audit alias), while applications still start at P3 `646fc236`. Kept the audit correlation assertion, historical fixture SHAs, SQL and all seven generated files unchanged. Reports now include historicalToolCommit explicitly.
- Current Keycloak4/4 passed after SSO ordering change (`/tmp/starter-shell-keycloak-final.log`). Production dependency audit passed with zero high/critical and no exceptions (`/tmp/starter-shell-dependencies-final/report.json`); full and production JSON retained. Initial audit invocation missed required --report-dir and exited2, corrected before actual run/CI wiring.
- CI artifacts now retain foundation and fresh UI screenshots, fresh independent verifier reports, full dependency JSON and embedded/browser traces even on successful runs. Fresh applicable gates do not rely on isolated28 cases alone.
- Current fresh downstream rebuilt from `623dfb4b` and passed embedded production runtime/browser + missing config/registry/grant negatives (`/tmp/starter-shell-fresh-current/report.json`). Added an explicit custom-command audit count and revoked-audit rollback assertion to the runtime verifier, retaining the existing generic28-policy and delivery rollback proofs.
- Evolution v6 succeeded: two historical apps,112/112 fixed policy checks, zero business file changes, preserved data/audits/ledger, new correlated audit and full Go + Vue build (`/tmp/starter-shell-evolution-v6/report.json`). Conflict reports and complete historical tool SHA are retained.
- Added shared success feedback including returned resource ID, so write-only creation visibly confirms success while continuing to issue no illegal list/detail GET. New write-only browser assertion requires that feedback; generator template/canonical updated together.
- Immutable application suite19/19 passed (`/tmp/starter-shell-application-immutable.log`); the prior run while shared Vue files were being edited had17/19 and was invalidated by hot reload. Final verification runs freeze client sources. Exact canonical v2 gate passed again (`/tmp/starter-shell-generated-final.log`, persistent reports `/tmp/starter-shell-verifier-final`).
- Removed the remaining members-page403 shortcut (including assignment to a computed tenant list). A single command refusal now reports error and refreshes context; only confirmed capability reduction clears protected state/draft. Added an actual foreign-URL canonicalization/no-foreign-request regression.
- Startup audit tightened the module-route guarantee from “same route factory called twice” to one assembled exact slice: Routers creates it before any route, boundary classification and Starter registration consume that slice, and startup checks every declared method/path was registered. No new route exceptions or auth semantics. Local initialize/middleware/routecontract/starterd tests passed (`/tmp/starter-shell-assembly.log`); updated PG/production/CI checks follow.
- Final20 full verify exited0 (`/tmp/starter-shell-final20-verify.log`), including all20 application cases and persistent v2 reports. Exact-route assembly update also passed its live PostgreSQL race subset (`/tmp/starter-shell-assembly-postgres.log`).
- Context schema checking now validates subject/module/tenant primitive types and existing boolean capability fields before committing either response; malformed context has a no-partial-context/no-business-request regression. This is presentation compatibility validation, not a new identity/grant mechanism.

### Acceptance evidence map (remote gate and independent visual review still required)

| AC | Implemented/local evidence |
| --- | --- |
|01–02|single descriptor/router/sidebar/home/title; zero admin API browser assertion; build validator; real fresh installation15-path allowlist|
|03|fresh embedded minimum-PG role; real activate; missing config/registry/grant negatives; current route assembly PG subset|
|04|five migrated browser suites; deep refresh, browser Back,403,404 and canonical tenant hint regression|
|05|independent backend/PG scope matrix; real reader/writer embedded flows; write-only no GET + success feedback|
|06–08|epoch unit tests and controlled browser401/old-session/new-token/A-B-A/old-bootstrap; delayed auth, SSO transition, failed logout lock|
|09–12|focus/503 draft retention; confirmed reduction; Keycloak revocation; dirty query/Back/tab cancellation;409 retained input; unknown mutation not replayed|
|13|shared PageContainer/feedback; full copyable EntityId with real reuse; arbitrary Vue module content supported|
|14–15|1440/1280/390/320 screenshots,200% actual form, dark theme, Drawer Escape/focus/inert background; human density/screen-reader review pending|
|16|v2 exact8 replay; v1 explicit rejection unit; independent28+28; owner mutant expected rejection22/28|
|17–18|same preassembled method/path slice, post-registration check, real embedded custom command + undeclared/HEAD404|
|19|local full verify/PG/Keycloak/delivery/evolution/dependencies and fresh build/runtime + application-mode generated/full-Go checks; cumulative remote starter-gate pending|
|20|no foundation business schema or historical SQL/license/module-name changes; disposable downstream explicit migration/grants; old frontend retirement inventory documented|

Remote CI will be recorded on the single cumulative Draft PR. Branch CI index:
https://github.com/XUJiahua/gin-vue-admin-v2/actions?query=branch%3Afeat%2Fstarter-application-shell
No main push, merge, production deployment, external credential fixture or additional implementation worker used.

### Cumulative review handoff

- Single Draft PR: https://github.com/XUJiahua/gin-vue-admin-v2/pull/19
- Authoritative current-head gate/CI links: https://github.com/XUJiahua/gin-vue-admin-v2/pull/19/checks
- Initial publication code SHA: `e86779f86e701f35269992d32b45f4399d11cc64`; schema/URL/write-only targeted3/3 passed (`/tmp/starter-shell-final-schema.log`). Subsequent handoff documentation does not change implementation.
- Initial push run47603031206 and initial PR run47603064816 are superseded by the handoff documentation push; redundant push runs are canceled to retain one cumulative PR validation rather than duplicate full pipelines. Final run status and artifact links are maintained in PR19 and the Worker report, not inferred from queued/running jobs.
- Latest fixture command: `python3 scripts/verify-fresh-application.py --out /tmp/starter-shell-fresh-release`, followed by the labelled local runtime verifier, full application-mode gates and current CI. This fixture uses the final application/route assembly/schema/feedback sources. Older fixture SHAs remain initial milestone evidence only.
- Independent reviewer is intentionally not spawned by the sole implementation Worker; parent coordinator supplies the fresh review. Human visual density/screen-reader inspection and reviewer approval remain prerequisites for merge. No merge or deployment performed.
- Final verifier boundary audit added `routecontract` to service-layer forbidden imports (it exposes HTTP/Gin types); the adapter import remains allowed only in HTTP code. Generator/verifier tests passed. This prevents an indirect HTTP dependency escaping the existing service import check; it does not change runtime authorization.
- Publication runs47603031206/47603161494 (redundant push) were canceled; superseded initial PR47603064816 completed before cancellation. PR19/checks remains the authoritative final-head result. Current production fixture runtime (including custom audit rollback) passed at `/tmp/starter-shell-fresh-release/report.json`; its application-mode full verify is running with source frozen.
- Static page declarations now also support the contracted hidden detail pages: validated relative/parameter paths remain registered and entry-checked, while the single shared navigation projection excludes hidden pages from sidebar/workbench. Equivalent parameterized path collisions are rejected. Added a pure route/projection regression; existing generated descriptors and all service authorization remain unchanged.
- Final combination regression reproduced a real issue: confirmed401 reached Login but left the previous dirty confirmation visible (`/tmp/starter-shell-forced-confirm-repro.log`). Navigation confirmations now have an explicit cancellation path; session/view invalidation dismisses them and old action confirmations cannot launch mutations in a replacement view. Fixed forced401, departed delete, auth ordering and rejected replacement-password browser cases passed4/4 (`/tmp/starter-shell-auth-confirm-fixed.log`).
- Confirmed server logout is committed immediately within the controller's current auth attempt, even if the replacement password is rejected; successful credential commit advances session generation. No old confirmation can clear a new login. Public auth/captcha and context reads do not accept rotation headers, and unconfirmed credentials permit only context confirmation before business requests. Captcha reads catch stale replies and use request sequence. State tests10/10 and targeted browser proof passed; no server identity/authorization semantics changed.
- A320px screenshot inspection caught the Drawer closing animation still being captured. Focus restoration now runs at `closed`, and tests await actual hidden state before screenshots. Desktop/mobile/dark/200% Drawer subset5/5 passed (`/tmp/starter-shell-stable-drawer.log`); stable shots in `/tmp/starter-shell-visuals-stable`.
- Current immutable application suite25/25 passed (`/tmp/starter-shell-application-final25b.log`); state suite10/10 passed. The preceding24/25 run attempted a test-only business request before server context confirmation; the race test now waits for the confirmed account before launching its delayed request, preserving the production ready-only request gate.
- Published checkpoint `4399effe` completed all14 GitHub jobs successfully, including starter-gate, delivery/fresh downstream and evolution: https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47603578084 . Authentication/confirmation lifecycle commit `f3b5fec6` and this test synchronization require a new final-head cumulative run; the checkpoint result is not claimed for those later changes.
- Immutable code checkpoint `0ba989d2` passed complete `bash scripts/verify.sh` (`/tmp/starter-shell-final25-verify.log`, exit0): Go vet/race/build,10 state tests, lint/build, all25 application cases and all migrated suites, exact8 replay,28+28 policies and expected22/28 owner-mutant rejection. Full live PostgreSQL race suite (`/tmp/starter-shell-final25-postgres.log`, exit0) and Python14/14 (`/tmp/starter-shell-final25-python.log`, exit0) passed.
- Actual fresh CLI checkpoint `0ba989d2` created application `db06a704cad4d91980125881c5b704b0047f1bc1` with the finite15-path installation and passed embedded minimum-PG runtime/browser, custom activate + transactional audit rollback, missing config/registry/grant and undeclared/HEAD negatives (`/tmp/starter-shell-fresh-final25/report.json`, runtime-passed). Cumulative final CI repeats full application-mode gates; the earlier full application-mode run is `/tmp/starter-shell-downstream-full-final.log` (exit0).
- Visual artifact review found the prior1440px shot captured bootstrap before the frame appeared. Desktop/mobile capture now waits for the workbench heading and confirmed account, desktop navigation visibility, fonts and disabled screenshot animations. Prior blank1440px artifact is invalid evidence; replacement screenshots and current-head CI results are retained in `starter-release/verification/frontend-application/` and PR19/checks. This final change affects test synchronization/documentation only; product source remains checkpoint `0ba989d2`.

### Independent review repair round1/2 — login auth-unknown recovery

Reviewer860c4690 returned REVISE with one P2 and no P1/scope violation. Baseline is `fcfb33f72b3b4d75717ae74960a0ee83befb8a3b`, whose14 CI jobs passed at https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47607417012 . Those results remain historical checkpoint evidence, not repair-head results.

Scope: expose an explicit login-page “重试结束会话” operation for unknown authentication, with controller serialization and regressions. Exclusions: no server protocol/new endpoint, identity or permission change, schema/migration, unrelated layout, historical report or experiment changes. The existing permission matrix is unchanged: unknown authentication permits only explicit logout recovery, never business access or replacement password/SSO before confirmed logout.

Repair acceptance:
1. Pre-login logout network failure presents a discoverable recovery action; unknown state blocks password/SSO.
2. Password-login network failure has the same recovery path. Successful recovery only ends the prior session and unlocks an explicit new choice; it never replays the failed password/SSO request.
3. Failed recovery remains locked (including server refusal); an in-flight recovery cannot overlap password/SSO or another recovery.
4. UI-driven browser assertions record exact request sequence/counts for both failure points, repeated recovery failure, delayed recovery and explicit subsequent password/SSO. Original25 browser and10 state assertions remain.

Verification commands: `cd web && pnpm run test:state`; `STARTER_E2E_WEB_PORT=18187 STARTER_E2E_APPLICATION=1 pnpm exec playwright test`; `pnpm run lint:starter`; `pnpm run build`; one final cumulative PR19 CI run at the repair SHA. Parent confirmed its review18888/18287 services stopped after PID/cwd/argv ownership checks, so the normal test harness may run; Worker does not stop any parent service. Results and failures follow below; independent re-review and manual screen-reader review remain pending.

- Reproduced before implementation: targeted UI case failed because “重试结束会话” was absent (`/tmp/starter-shell-review-r1-red.log`, exit1). The reviewer already identified the cause; a direct UI reproduction replaces speculative hypothesis/instrumentation work.
- Login now exposes an explicit, named native-button recovery action with alert/description and a separate success status. `recoverLogout` uses the existing controller mutex and logout endpoint, discards any operation return credentials, and only clears credentials/unlocks after successful server logout. Recovery errors, including HTTP503, retain auth-unknown. Password/SSO and Enter submission stay blocked during recovery; no queued replacement authentication or automatic replay.
- First fixed-browser attempt failed2/2 because the test expected the JSON body message for an HTTP503; Axios correctly exposes its transport status message on that path. Corrected the message assertion, retaining the failure/lock assertion (`/tmp/starter-shell-review-r1-targeted.log`). The two directed cases then passed2/2 (`/tmp/starter-shell-review-r1-targeted2.log`). Final cases also vary repeated recovery failure between network loss and HTTP503.
- Final local results with immutable product sources: state11/11 (original10 retained; `/tmp/starter-shell-review-r1-state.log`, exit0); application27/27 (original25 unchanged; `/tmp/starter-shell-review-r1-application.log`, exit0); `pnpm run lint:starter` (`/tmp/starter-shell-review-r1-lint-final.log`, exit0); `pnpm run build` (`/tmp/starter-shell-review-r1-build.log`, exit0); `git diff --check` exit0.
- Exact browser mutation sequences: pre-logout failure → failed recovery → delayed successful recovery → explicit password choice: `logout-1, logout-2, logout-3, logout-4, password-1`. Password-response failure → failed recovery → delayed successful recovery → explicit SSO choice: `logout-1, password-1, logout-2, logout-3, logout-4, sso-redirect`. Before the explicit new choice there is no password/SSO replay; pending recovery disables both choices and its own button, and Enter sends no authentication request. These assertions use actual intercepted page requests and real UI controls, never a test-only controller reset.
- Repair evidence is separate at `starter-release/verification/frontend-application-review-r1/`; prior92-file report/checksums are not rewritten. Final repair-head CI results/URL are recorded there and on PR19/checks after actual completion. Directed independent re-review remains for the parent; no screen-reader completion claimed.

### Directed repair round2/2 — AC13 workorder status presentation

Parent source audit found that the reviewed plan §8/AC13 was incomplete: workorder list status and select option labels displayed raw English API enums. Baseline `8114d4d270c4a5482abe8a863c20da77a94ae639` and its green14-job CI are historical evidence, not proof of this missing presentation requirement.

Scope: Chinese workorder status labels in both list and form, distinguishable unknown/empty-status fallback, corresponding real-business UI checks, and template/canonical replay consistency. Keep `open`/`in_progress`/`closed` storage and API values unchanged. No business schema/migration/seed, permission or identity change; no domain DSL extension, new bundle path/version, global universal status dictionary, unrelated layout refactor, historical report or running demo update.

Smallest maintainable choice: a normal page-local Vue wrapper supplies workorder captions through a generated view's optional presentation prop. The template emits static enum values from the unchanged manifest and handles unknown values; the application registry selects that ordinary wrapper for the existing workorder route. It does not alter shared navigation/guards or infer business captions inside the generic generator. The eight generated artifacts remain exact replay outputs; the wrapper is explicitly handwritten application presentation outside that bundle. Other modules can use ordinary Vue presentation rather than adding a domain-field language.

Repair acceptance:
1. Known workorder statuses render “待处理/处理中/已关闭” in list and form options; create/update HTTP payloads and stored responses retain the original enum strings.
2. Unknown values show “未知状态（原值）”; absent/empty values show “未知状态（空值）”. Opening an unknown row must not silently substitute a valid default; the user can explicitly select a known value.
3. Original27 application/11 state assertions and28-policy suites remain; canonical eight-file replay is exact. Add a real workorder CRUD/presentation regression with controlled response-only unknown-value injection, without changing server fixtures or acceptance policy.
4. Name/ID audit: projects.title, customers.name, attachments.name and generated workorders.title precede the auxiliary full-ID column. EntityId renders the full string and copies `props.value`; no truncation or replacement-primary-ID refactor is needed. Members has only the server-provided subject identifier, so no fabricated name is introduced.

Verification: `cd web && pnpm run test:state`; `STARTER_E2E_WEB_PORT=18187 STARTER_E2E_APPLICATION=1 pnpm exec playwright test`; `STARTER_E2E_WEB_PORT=18187 STARTER_E2E_MODULE=workorders pnpm exec playwright test`; `pnpm run lint:starter`; `pnpm run build`; `cd server && go test ./internal/starter/generator ./internal/starter/verifier`; `STARTER_VERIFICATION_REPORT_DIR=<new round2 evidence> bash scripts/verify-generated.sh`; one final cumulative repair-head CI on PR19. Results/failures follow below. Round2 evidence uses `starter-release/verification/frontend-application-review-r2/`; original two evidence packages and external final-acceptance are immutable. Independent directed review and manual visual/screen-reader portions remain pending.

- Scope clarification for affected production UI verification: add one focused workorder caption/unknown-value task to the existing fresh embedded browser harness (now4 tasks); it uses real login/create/update, response-only unknown injection and the same minimum-PG fixture. Run a newly named CLI fixture/runtime on an unused loopback port; do not replace the running demo or reuse its release/database. External Orca/public evidence at8114 remains historical and is not relabeled for the patch.
- Implemented a page-local workorder caption wrapper and optional generated enum presentation prop. Unchanged manifest drives allowed values; known caption labels never become API values. Unknown/empty edit values remain intact until explicit selection. Generated pathInfo includes the new handwritten wrapper; no extra generated bundle file.
- Visual review found a long unknown caption was ellipsized by the existing Select width. Added a full wrapping, described hint instead of widening/replacing the common control. Stable screenshots now show the complete unknown value; this is presentation feedback, not a new permission or validation mechanism.
- Local checks passed: workorder browser4/4 (`/tmp/starter-shell-review-r2-workorders-verified.log`, exit0), application27/27 (`/tmp/starter-shell-review-r2-application-verified.log`, exit0), state11/11 (`/tmp/starter-shell-review-r2-state.log`, exit0), lint/build (`/tmp/starter-shell-review-r2-lint-verified.log`, `/tmp/starter-shell-review-r2-build-verified.log`, exit0), generator/verifier Go tests (`/tmp/starter-shell-review-r2-generator-verified.log`, exit0), and diff whitespace check. Original application/state/policy assertions unchanged. Canonical regeneration confirms the other7 generated paths are byte-identical; full clean-checkout replay/28-policy gate and focused embedded runtime follow the implementation commit.
- Both original evidence checksum sets passed unchanged (`/tmp/starter-shell-review-r2-original-evidence-check.log`, `/tmp/starter-shell-review-r2-round1-evidence-check.log`). No old report or external final-acceptance file was written. No running Vite/starterd process used this worktree and test ports18888/18187 were free before the disposable harness started.
- Implementation checkpoint `f33024e795a338ca70164c482cdf64d6b69de886` passed the full clean `bash scripts/verify-generated.sh` (exit0; `/tmp/starter-shell-review-r2-generated.log`): exact8 replay, workorders28/28, independent inventory28/28 and expected owner mutant rejection22/28. No policy/oracle changes.
- Actual `starter-app create` fixture `/tmp/starter-shell-fresh-review-r2` built application `4735c177bd02548ca5477e1f5c9f513fde26c134` from that checkpoint. `python3 scripts/verify-fresh-runtime.py --fixture /tmp/starter-shell-fresh-review-r2 --pg-container starter-shell-v2-pg-local --pg-port 54698 --web-port 18389` exited0 (`/tmp/starter-shell-review-r2-fresh-runtime.log`; report status runtime-passed), including all4 real embedded browser tasks, workorder Chinese/unknown UI and raw enum persistence, minimum app role, custom command/audit rollback and missing-installation negatives. This uses a fresh uniquely named DB/role and release, not the old demo. Stable affected-UI screenshots are in the separate round2 package.
- Final local lint including the focused embedded case passed (`/tmp/starter-shell-review-r2-lint-complete.log`, exit0). Code changes are complete; this subsequent ledger-only commit records results before the single cumulative push/CI. Repair-head CI result/provenance goes in PR19/checks and the separate round2 report after actual completion. Parent directed review, manual visual/screen-reader acceptance and any new-SHA Orca/public acceptance remain unclaimed;8114 external evidence stays historical.
- Final DOM inspection caught an integration error introduced by this patch: Element Plus placed the Select attribute on its wrapper, so the actual combobox had no `aria-describedby` (`/tmp/starter-shell-review-r2-aria-dom.log`). The tightened UI assertion reproduced the missing native-control attribute (`/tmp/starter-shell-review-r2-aria-red.log`, exit1). Initial round2 CI47615686401 was canceled as superseded; it is not final acceptance. Earlier “code complete” statements above are checkpoint history, not the completed correction.
- Corrected the generated view with a small local Vue directive that attaches/removes the hint description on the public combobox role after rendering, without private component refs/classes or a global helper. Both dev and embedded tasks now assert the actual input's description while unknown and removal after explicit known selection. Workorder4/4, lint/build and generator/verifier tests passed again (`/tmp/starter-shell-review-r2-workorders-described.log`, `lint-described.log`, `build-described.log`, `generator-described.log`; exit0). Original manifest and other7 generated artifacts remain byte-identical; clean replay and a new embedded fixture are rerun for this correction before final cumulative CI.
- Corrected product checkpoint `669fec230ecd46487b939286cbdf7d9c78ae9c40` passed application27/27 and state11/11 again (`/tmp/starter-shell-review-r2-application-final.log`, `state-final.log`; exit0), full clean replay8/28+28/expected22 (`/tmp/starter-shell-review-r2-generated-final.log`, exit0), and new actual CLI build/runtime (`/tmp/starter-shell-review-r2-fresh-build-final.log`, `fresh-runtime-final.log`; exit0). New downstream commit `e63ec8a97fa375a160651845727146eb37b3591e` passed all4 embedded browser tasks including actual combobox description/removal, raw enum persistence and minimum-PG/installation negatives. This ledger-only commit records the correction results; subsequent final CI must match its head. The initial47615686401 run remains explicitly superseded.
- Library reference: [Element Plus Select API](https://element-plus.org/en-US/component/select.html) documents its supported accessibility properties; the actual rendered-control result was verified in browser rather than inferred from a wrapper attribute or documentation alone. Parent's8114 Orca/AT-SPI smoke remains valid historical evidence; affected new-caption/hint external acceptance is still for the parent. Neither previous evidence package nor external final-acceptance was modified.

### Explicitly authorized additional bounded repair — R3 (one extra round only)

User explicitly answered “允许”, authorizing exactly one additional bounded repair and directed re-review beyond the original2/2. Baseline is `b4d2c3b90e4995f56f867bf5dde3e58b67906ea8`. Reviewer860c4690 returned REVISE with one P2: fixed workorders-status-unknown duplicates when two instances of the same generated component coexist in one Vue application. Parent's copied-DOM reproduction and prior single-instance public/Orca passes are historical evidence, not the required two-real-instance regression. All original2/2 results remain unchanged above. If further issues remain after this extra round, parent handles them; Worker does not expand rounds or scope.

Scope: one per-component ID prefix plus field name, with the hint node and actual combobox description sharing the same value through updates/unmounts. Prefer existing Vue public useId API; no dependency/global state framework, domain DSL, extra bundle path/version, API/manifest/schema/permission or multi-workspace/session change. Template and canonical view must match, and the other7 generated paths remain identical. No production test switch, second-instance demo entry, cleanup or legacy/README deletion.

Additional acceptance:
1. Before fixing source, one test Vue app mounts two actual canonical generated components with the original server-confirmed application context. Different unknown values appear in both real forms. Red evidence proves duplicate IDs/incorrect document.getElementById association; no cloned DOM/fake inputs or two separate apps.
2. After correction, hint IDs are distinct and unique; each real combobox resolves its own description/text. Changing one to a known value removes only its association; the other remains correct. Component/context update, unmount and remount cannot create cross-instance or dangling references.
3. Existing Chinese/unknown/null/raw API enum/no-auto-submit regressions and original27 application/11 state assertions remain. Clean eight-file replay, fixed28+28, existing owner-defect rejection, related single-instance/embedded tests, lint/build/state and final exact-head14-job CI all pass with real evidence.
4. Test-only fixture lives under web/tests/fixtures, uses a single createApp call, imports the actual generated SFC and original refreshContext/chooseTenant/commitNavigation/client/session. It receives original /me+/capabilities via the disposable backend, not a fabricated principal/scope. Its lifecycle controls are absent from production routes/build inputs.

Reference: [Vue public useId documentation](https://vuejs.org/api/composition-api-helpers.html#useid) guarantees per-application uniqueness across component instances and warns against calling useId inside computed; call once in setup and append field names. Test within one app, without artificial per-app prefixes.

Verification commands: normal workorders browser (new real-instance case included), original application27 and state11, lint/build, generator/verifier Go tests, clean scripts/verify-generated.sh, new disposable embedded fixture and one final cumulative exact-head PR19 CI. Only test ports18888/18187 and a separately checked disposable embedded port may be used;19112/19113/19114, their PG/tunnels and `/home/jiahua/.paseo/previews/starter-application-b4d2c3b9` are untouched. Evidence goes to `starter-release/verification/frontend-application-review-r3/`; original92+65+104 and both external final-acceptance packages are immutable. Results/failures follow below; parent performs the single additional directed re-review.

- Genuine red: `STARTER_E2E_WEB_PORT=18187 STARTER_E2E_MODULE=workorders pnpm exec playwright test --grep 'two generated instances'` failed on duplicate actual combobox description IDs (`/tmp/starter-shell-review-r3-red-exact.log`, exit1). Both canonical instances made their own real list request (reads2), showed different unknown values, and opened their own generated dialogs. Initial JSON records occurrences2 and the second input resolving the first hint rather than its own. Trace, fixture code and raw JSON are retained in R3/red-exact; this is not the parent's cloned-DOM reproduction.
- Corrected only the instance/field ID derivation in template/canonical: setup calls Vue useId once and both hint :id and actual-input directive receive enumHintId(field). Other7 generated paths remain byte-identical. No artificial app ID prefixes, global ID state, dependencies or production fixture switches.
- The same genuine-instance browser case passed (`/tmp/starter-shell-review-r3-green.log`, exit0). It verifies unique own-target IDs, known-selection removal only in A, original-context refresh of both components, actual A unmount, A remount and final teardown. Lifecycle JSON records distinct initial v-0/v-1 IDs, remounted v-2, stable B association, reads5 and mutations0; tests assert relationships rather than those incidental prefix strings.
- Fixture details: its single createApp imports canonical GeneratedWorkorders.vue twice as normal Vue children and imports original refreshContext/chooseTenant/commitNavigation, which confirms identity/membership/capabilities through real /me and /capabilities. The test invokes each generated Edit button's own handler to coexist under modal backdrops; it never inserts/copies form nodes, forges native controls, exposes component internals or resets the session controller. Fixture buttons only drive Vue v-if lifecycle/context refresh. Production build marker scan confirms all fixture controls/entry are excluded (`/tmp/starter-shell-review-r3-build-exclusion.log`, exit0).
- Local full results: workorders5/5 (original Chinese/unknown/null/API/no-auto-submit case retained; `/tmp/starter-shell-review-r3-workorders.log`, exit0); application27/27 and state11/11 unchanged (`application.log`, `state.log` with the same /tmp/starter-shell-review-r3- prefix, exit0); lint/build and generator/verifier Go tests passed (`lint-final.log`, `build.log`, `generator.log`, exit0); diff check exit0. Initial test-fixture lint had a redundant global-document declaration; removed that annotation without weakening lint rules, then the full lint passed.
- Old92+65+104 checksum sets passed unchanged (`/tmp/starter-shell-review-r3-{original,r1,r2}-evidence-check.log`). External final-acceptance packages were not written. R3 creates its own labelled PostgreSQL container starter-shell-review-r3-pg on checked-free loopback54703 and will use a new release/database on checked-free18403; it does not connect to the parent's preview database or stop/replace any protected service. Clean eight-path replay/28 policies and new embedded runtime follow the implementation commit, then one cumulative final-head CI.
- Product checkpoint `5283dbc76272eb844456c794cc80c547432b9367` passed clean `scripts/verify-generated.sh` (exit0; `/tmp/starter-shell-review-r3-generated.log`): exact8, workorders28/28, inventory28/28 and expected owner defect rejection22/28. Manifest, other7 generated files, original27/11 sources, historical SQL/module/license remain byte-identical to b4d.
- Actual new CLI application `ef9cec1a838686df2487968400753d433ecbf1b1` (`/tmp/starter-shell-fresh-review-r3`) built from this checkpoint and passed the separately isolated minimum-PG/embedded runtime, all4 related single-instance browser tasks, custom command/rollback and installation negatives (`/tmp/starter-shell-review-r3-fresh-{build,runtime}.log`, exit0; report runtime-passed). Runtime command uses starter-shell-review-r3-pg/54703 and18403, never any preview database/service. Single-instance embedded evidence supplements but does not replace the genuine two-instance red/green proof.
- Source is fixed and local checks are complete. This ledger-only commit records results before one cumulative final-head push/CI. Exact final head/results/provenance will be recorded in the separate R3 report and PR19/checks after actual completion. Prior single-instance Orca/public results are not reattributed to this P2; parent will perform the one authorized additional directed re-review. No automatic merge/deploy or further self-authorized repair round.
