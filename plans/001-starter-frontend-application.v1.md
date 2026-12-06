# Starter 前端应用复用设计与实施方案

状态：设计提案，未实现、未运行本方案验收。2026-12-06。
设计基线：`12779c4e232f8fb4a732ef59607e8bf438cf8b3f`（origin/main）。
工作分支：`design/starter-frontend-shell`；本方案不授权合并、部署或修改历史实验结果。
优先级 P1；工作量 L（分四个可交付 PR）；风险 MED，后端路由分类变更需专项审查。

## 1. 目标与完成定义

新增普通业务模块后，用户无需单独访问裸页面，也无需 legacy 管理权限，就能在同一应用中完成登录、发现模块、选择租户、浏览、操作、查看反馈和退出。
Agent 实现业务内容并声明模块；底座承担布局、导航、应用上下文和通用交互。沿用 Vue 3、Element Plus、Pinia、Vue Router、pnpm 和 Go 内嵌前端交付。保留模块名、版权、品牌与许可声明。

完成定义：在一个全新的下游应用中安装一个含自定义操作的模块，正常接入过程只新增模块目录、各端一个静态注册项和必要配置；不修改公共 Layout、公共路由守卫、中央侧栏、用户菜单或中央 HTTP 路由例外名单。模块仍需明确声明自身 HTTP 路由、DTO、事务权限和迁移。

## 2. 当前事实与问题定位

| 源码位置 | 当前行为 | 本方案的直接处理 |
| --- | --- | --- |
| `web/src/router/index.js` | Starter 页面是独立顶级路由 | 挂到统一 `/starter` Layout，保留原完整路径 |
| `web/src/permission.js` | starterBusiness 分支绕过 legacy 菜单加载；存在 token 即放前端导航 | 在 Starter 会话控制器完成服务器上下文确认，保留认证域分离 |
| `web/src/view/layout/index.vue` | 已有 header/aside/tabs/主题/响应式 | 抽取展示结构，作为两种 adapter 共享的实现 |
| `web/src/view/layout/aside/normalMode.vue` | 直接读取 legacy routerStore.asyncRouters | 侧栏改为接收导航模型，移除展示层的菜单服务依赖 |
| `web/src/view/layout/header/index.vue` | 读取 legacy authority，调用角色切换与个人中心 | 将角色/管理操作留在 legacy adapter，Starter 注入自己的用户信息和退出操作 |
| `web/src/view/layout/tabs/index.vue` | 默认首页依赖 authority.defaultRouter；历史状态未按业务租户隔离 | 由 adapter 提供首页、标签和关闭操作；Starter 自己管理会话/租户作用域 |
| `web/src/view/starter/projects.vue` | 页面手写跳转链接、租户状态、退出、loading/error/pagination | 移到公共应用和页面模块，页面只剩业务 |
| `server/internal/starter/generator/templates/view.vue.tmpl` | 重复裸页面结构；write-only 创建后仍读列表 | 模板使用统一页面容器及独立 read/write 能力 |
| `server/initialize/starter.go` | me/capabilities 分散，模块启用信息不完整 | 新增只读聚合 app-context，不把旧 booleans 当成权限 |
| `server/middleware/starter_admin.go` | 与模块独立枚举/推测 CRUD 路由 | 从后端静态路由声明派生精确分类 |

库存实验提供实际证据：业务 80/80 与可运行缺陷对照成立，但验收没有要求应用导航和页面标准；自定义路由漏入中央分类导致首轮大量 404。不能把这份历史业务验收解释为前端复用完成。

## 3. 范围、排除项与术语

### 本轮范围

- 公共应用布局、侧栏导航、面包屑、轻量标签页、主题与移动导航。
- Starter 会话、服务器确认的用户上下文、租户选择和刷新、统一请求反馈。
- 静态模块描述、页面标准组件、普通 CRUD 模板和独立 UI 验收。
- 现有五个 Starter 页面迁移；legacy 布局使用同一展示实现的 adapter。
- 后端静态精确路由分类和新 app-context 查询。
- foundation/application CI 的明确适用性及示例迁移号问题作为交付前置独立修复。

### 排除项

- 不引入新前端框架、运行时插件加载、数据库驱动动态页面或低代码 DSL。
- 不新增模块级授权模型、字段级授权、租户业务角色、组织树、租户名称表或在线授权机制。
- 不改变身份校验、OIDC introspection、scope 语义、事务审计、迁移安全规则。
- 不把库存业务合入 Starter；使用另一个临时下游应用验证接入。
- 不在本轮抽取整个公共后端授权框架，也不重写所有 legacy 页面。
- 首版不要求关闭标签后恢复表单，不做跨账号/跨租户数据缓存或离线业务数据。
- 专用 Starter 构建瘦身另立测量型任务，复用设计不以更换构建系统为前置。

### 固定术语

- 应用布局：共享的 header、sidebar、tabs、content、footer 展示结构。
- 导航项：到本地已注册页面的链接，不是授权凭证。
- 模块：静态安装的业务实现，具有稳定 moduleId、页面入口和后端 HTTP 注册。
- 应用上下文：服务器确认的本人身份、membership、manager 能力、启用模块快照。
- 页面上下文：当前 subject、tenant、模块、独立读写范围与本地请求代数。
- 展示能力：UI 控制是否显示/可点击的提示；每次实际操作仍由服务独立授权。
- Adapter：legacy 与 Starter 各自的数据来源、身份动作、首页规则；共享展示实现。

## 4. 总体结构及复用策略

```text
legacy 菜单/角色服务 ── LegacyLayoutAdapter ──┐
                                         ├─ AppFrame + HeaderBar + SidebarNavigation + NavigationTabs
app-context + 本地模块表 ─ StarterLayoutAdapter┘                      │
                                                              PageContainer
                                                                   │
                                                     业务筛选 / 表格 / 表单 / 操作
```

公共展示组件只能依赖 props、slots、emits、通用主题与尺寸；不能导入 legacy user/router store、Casbin API、Starter membership 服务。数据与动作从 adapter 注入。

| 既有能力 | 处理方式 |
| --- | --- |
| 布局定位、侧栏尺寸、折叠样式 | 从既有 Layout/aside 提取共用，沿用已有视觉语言 |
| Element Plus、主题变量、图标、Logo、BottomInfo | 复用；不改品牌/许可；只按实际使用导入图标 |
| 用户头像和名称区域 | 抽展示组件；Starter 显示当前用户，不显示伪造的管理角色 |
| 面包屑 | 由本地 route meta 生成，保留跳转关系；详情页可提供已校验展示标题 |
| 标签页 | 复用样式和交互，移除 authority/defaultRouter/store 耦合 |
| legacy 角色切换、管理工具、个人中心 | 仅 legacy adapter 负责，原服务规则不变 |
| 模块菜单、租户选择、会话反馈 | Starter adapter 负责，公共 Layout 无业务知识 |

初版 Starter 采用左侧栏 + 顶栏。移动端以有焦点管理的抽屉展示同一导航模型；legacy 其它布局模式保留原入口与行为，不要求 Starter 暴露其全部设置。避免一个组件累积大量 legacy/starter 布尔开关：差异使用两种 adapter 和 slots。

公共 Interface（示意命名，不要求新增 TypeScript 工具链）：

- AppFrame 接收 navigation、activeRoute、breadcrumbs、tabs，以及 brand/user/context slots。
- SidebarNavigation 接收 links 与 collapsed，发出 navigation/collapse 动作；不自行请求菜单。
- NavigationTabs 接收受控 items、active、homeRoute，发出 activate/close；不读取 localStorage。
- StarterLayoutAdapter 负责将应用上下文投影成以上模型，承载单一 RouterView。

## 5. 应用上下文、HTTP 与授权矩阵

### 新增 GET /api/starter/app-context

经既有 StarterAuthentication 和启用账号检查后响应；由新应用上下文模块构建，不在业务模块中读取 global。initialize 只做依赖注入和配置投影。只读，无请求体、无 tenant 参数、无数据库写入；Cache-Control: no-store。

保持 `{code,data,msg}`。以下为设计数据形状，不包含真实用户数据：

```json
{
  "code": 0,
  "data": {
    "schemaVersion": 1,
    "principal": {"subject": "gva:UUID"},
    "user": {"displayName": "当前用户"},
    "memberships": [
      {"tenantId": "alpha", "readScope": "tenant", "writeScope": "own", "version": 2}
    ],
    "managedTenants": ["alpha"],
    "enabledModules": ["projects", "workorders", "customers", "attachments", "members"]
  },
  "msg": "success"
}
```

- displayName 来自已校验本地账号的 nickname，缺省显示 subject；外部身份仍映射本地账号。
- enabledModules 从实际运行配置/静态注册表产生；是启用状态，不是本人授权。
- memberships/managedTenants 只返回本人。无成员也可以成功登录，显示无可用业务页，而不自动授权。
- 不额外承诺跨查询线性一致；这是页面呈现快照。每个业务请求仍实时查账号和授权。
- 401 表示会话失效；503 表示认证依赖暂不可用，500 表示其他查询失败。响应不泄露内部错误。异常时不展示旧数据、不推断为 none，更不授予权限。
- 旧 `/me` 与 `/capabilities` 暂保留原响应和现有消费者。两条旧链与新聚合共享底层查询，待页面迁移后另审删除，不顺便变更旧 HTTP 契约。
- `app-context` 在精确 business-route 分类中注册，不使用 `/starter/*` 宽泛例外。

### 权限矩阵（对当前租户）

| 状态 | 导航与页面 | 读取请求 | 创建 | 行级变更 |
| --- | --- | --- | --- | --- |
| 未认证 | 登录页 | 不发业务请求 | 禁止 | 禁止 |
| 无 membership，非 manager | 无授权提示；不显示数据模块 | 不发 | 禁止 | 禁止 |
| read none / write none | 对应数据模块隐藏；深链显示无权限 | 不发 | 禁止 | 禁止 |
| read own / write none | 展示本人可读业务 | 服务 own 范围 | 禁止 | 禁止 |
| read tenant / write none | 展示租户可读业务 | 服务 tenant 范围 | 禁止 | 禁止 |
| read none / write own 或 tenant | 显示具备创建入口的模块及“仅可提交，无法浏览记录” | 不发列表/详情 | 允许 | 不因可写而伪造可读记录 |
| read own 或 tenant / write own | 展示可读业务 | 独立读范围 | 创建自己的资源 | 仅本人资源；复合资源仍检查全部约束 |
| read own 或 tenant / write tenant | 展示可读业务 | 独立读范围 | 创建自己的资源 | 服务按 tenant 范围检查；UI 可见性不扩大读取 |
| 仅 manager，无数据 membership | 显示该租户成员管理 | 只请求 manager API | 按 manager API | 不隐含数据模块权限 |
| 模块关闭或前后端版本不匹配 | 不显示可操作入口；深链明确不可用 | 不发 | 禁止 | 禁止 |

UI rule 使用有限内置谓词（例如 dataReadable、dataCreatable、memberManager），以及显式 any/all 组合。首版不开放任意字符串脚本，不引入新授权表。members 的 manager 判断与数据 scope 分离。

可见导航集合 = 本地已打包页面 ∩ 服务器启用模块 ∩ 当前租户满足该页要求。详情页可不出现在菜单，但必须在同一模块声明自己的入口要求；不能仅继承父菜单的显示标记。

write-only 只对已有合法 create/upload 能力的页面提供提交入口；需要读取目标后才能执行的库存预留页面可要求 dataReadable，不暗示所有业务都支持盲写。

## 6. 登录、会话与请求模块

新 `useStarterSession` 管理 unknown/loading/ready/expired/unavailable 状态、contextGeneration、本人上下文与去重的初始化 Promise。

- 首次进入 `/starter` 或任何子页，先确认 app-context；本地 token 的存在不等于确认成功。
- 登录页复用现有表单、Logo、captcha 和服务认证。增加显式 Starter 登录完成入口：沿用既有 token 存储层，成功后调用 ensureContext，再进入获准的 Starter returnTo 或 `/starter`。不调用 legacy SetAsyncRouter/GetUserInfo。
- 共享登录界面只调整完成动作的 adapter，不复制一份账号密码表单。默认业务入口登录支持无 redirect 的情形；legacy 明确入口仍走原规则。
- returnTo 仅接受 router.resolve 后确认属于本地 Starter 路由的站内目标；不保留任意外部 URL。
- 外部 Cookie 优先及“存在但无效不得 fallback 到 GVA”由既有服务器链保证；前端收到 401 后清空本地业务上下文，不在后台重试另一种身份。显式切换账号才开启新的登录流程。
- OIDC 登录回调后走同一 ensureContext，不在侧栏自行 introspection 或解析外部 token。
- 用户主动退出先执行 dirty 确认；确认后必须调用既有 Starter logout/本地会话吊销，成功后清除会话、标签、数据和待处理请求。会话强制失效时直接清数据与锁定，不用 dirty 确认阻止失效。失败时锁定业务界面并允许重试，不能显示已退出而会话仍有效。
- 页面进入、用户显式刷新、窗口重新聚焦（去重）时刷新上下文。无后台无限轮询。业务 403 立即使相关快照失效并重新确认；错误不自动重试业务写入。

新 `web/src/api/starter/client.js`：在既有 Axios 与凭据存储上构建 Starter adapter，减少每页重复配置；不复制 auth 引擎，也不改变 legacy 客户端行为。

- 所有请求可取消，设置明确超时，业务页 loading 局部显示；不会因列表请求显示全屏错误遮罩。
- 保留 HTTP 状态及结构化 error，成功必须验证 code=0；业务失败 Promise reject，不把 HTTP200/code非0当成功。
- 401 一次会话事件、清空/锁定与回登录，避免并发多弹窗。
- 403 显示无权限并刷新上下文；404 显示记录不可用；409 保留用户输入/旧行并提供显式刷新；500/503 可重试读取，展示 requestId 便于排查。
- 不自动重放任何创建、释放、出库、更新或删除。网络断开导致写结果未知时提示刷新确认。
- 所有 401 统一交给 session controller；业务页面不得自行清凭据或重试其他身份。收到当前 generation 的 401 立即锁定并清空业务视图，按统一流程重新登录。迟到的旧 generation 响应不能使新会话退出或覆盖数据。

## 7. 统一租户与状态生命周期

当前租户由一个应用级 `useStarterContext` 维护。选择范围是有效数据 membership 与 managedTenants 的并集；模块再筛选各自可用性，管理专属租户不得推断为数据授权。首版没有 tenant 名称表，明确以 tenantId 显示。

选择优先级：URL 中显式且在本人范围内的 tenant → 当前账号/当前标签页 sessionStorage 中有效选择 → 排序后的第一个可用租户 → 无租户状态。URL 与存储都是选择提示，不作为授权来源。同步只改当前浏览器标签，不跨标签页强制切仓。

切换顺序固定：

1. 若存在未提交表单，统一确认“放弃当前修改并切换租户”；取消则一切不变。
2. 成功确认后递增 generation，取消旧读取，关旧弹窗/表单，清空记录与 owner 提示、分页、选择项和页内筛选值。
3. 更新租户与路由 query；当前模块不适用则跳到 `/starter` 工作台，明确提示。
4. 重新确认上下文，以 `subject + tenant + generation` 键重新挂载业务内容，再发起新请求。
5. 任何旧读取、写入完成回调只允许记录结果，不得更新新租户视图；旧写入不能被浏览器取消视作服务回滚。

提供 `captureContext()` / `isCurrent(snapshot)` 和 `useTenantTask` 隐藏重复控制逻辑。它们负责代数与生命周期，不替业务决定是否刷新、如何处理版本冲突。

标签页首版只保存路由/安全 query/标题等导航信息，缓存组件关闭。历史按 subject 隔离，切租户清除业务标签后保留当前有效入口；退出或账号变化全部清除。未来若启用 keep-alive，必须以 subject/tenant/module/route 隔离并补充撤权测试。

无权限或查询失败时应移除旧数据 DOM；不能只禁用按钮后继续展示先前租户数据。撤权实时性以业务 API 为准，前端快照不能宣称绝对即时。用户主动换页/关当前标签/退出的 dirty 检查与切租户共享一次确认；同一次动作不重复弹窗。

## 8. 静态模块 Interface：Agent 应当写什么

前端新增 `web/src/starter/modules/<moduleId>/index.js`，由 `modules/index.js` 显式导入。示例：

```js
export default defineStarterModule({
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

这是待实现的 Interface 示意，不是当前已有函数。单一前端声明生成 Router children、侧栏、工作台入口、面包屑、文档标题、标签标题；不再修改 projects 页链接列表或中央侧栏。

所有 component loader 是本地静态 import；后端不返回 Vue 路径、脚本或任意菜单 URL。构建时拒绝重复 moduleId/route name/path、未知 icon/entry、路径逃逸和缺少标题/页面容器。disabled module 不出导航；启用模块缺少本地实现时应暴露构建/版本一致性错误，不能静默猜测组件。

前端 enabledModules 是 UI 可用性；编译可包含关闭模块的代码但不能调用其 API。后续瘦身可减少关闭模块产物，首版不把 bundle 存在误认为已授权。

### 后端路由单一声明

`server/internal/starter/modules/registry.go` 及集成适配层引入静态 BusinessRoute 描述：精确 method、relative pattern、handler 和受审查的业务中间件 profile。由同一份描述同时注册 Gin 和构建 engine business 分类。新增模块内部只声明一次 HTTP 操作。

认证始终安装在统一 Starter group；服务继续从 context 取 Principal。读写 profile 保留目前 Cookie Origin 校验职责；metadata 不是 grant，也不能跳过 service membership/owner 条件。legacy/public/business 分类保留显式枚举。

initialize 先用依赖/已启用配置组装一次静态路由集合，在创建 Engine 及注册任何路由前由同一集合生成 boundary；随后从该集合注册 handlers，避免 boundary 先构建却看不到后来模块的顺序问题。

组装后检查 Gin 注册路由与分类一致；缺失/冲突/未知 profile 使启动或集成验证失败。明确 HEAD/OPTIONS 的处理，不隐式为业务写路由扩展 method。禁止为方便加宽泛前缀例外。前后端不合并成运行时 manifest，而是两端各自静态声明、通过 moduleId 和安装集成测试对齐。

## 9. 页面标准与小型组件集

| 组件/组合函数 | 底座责任 | 业务责任 |
| --- | --- | --- |
| PageContainer | 标题、说明、actions、工具栏区域、页面间距 | 业务标题、动作与内容 slots |
| ResourceList | loading/empty/error/no-read/no-access/conflict 状态；局部可滚动区 | 行数据、列与排序需求 |
| OffsetPagination | limit/offset、翻页按钮、当前页，跟随租户重置 | 发起实际读取；无 total 不显示虚构总页数 |
| EntityId | 短显示、可访问的完整值、显式复制、复制失败提示 | 指定是否需要显示；主列优先业务名称/编号 |
| StatusTag | 显式文本+颜色、统一尺寸；未知值显示“未知状态” | 提供该业务枚举的中文映射 |
| useTenantTask | 取消/代数校验/加载状态 | loader 与结果处理 |
| useMutationFeedback | 提交中/成功/失败/结果未知/409统一行为 | 实际 mutation 和成功后的业务刷新策略 |
| useUnsavedChanges | 路由离开、租户/标签切换、浏览器离开保护 | 注册 dirty 状态，成功提交后解除 |

组件数量按以上真实重复点控制；不做全能表格配置器、工作流编辑器、动态表单 schema 或通用业务命令引擎。复杂领域页面可使用普通 Vue/原生语义表格，但必须经过公共 Layout/PageContainer 和状态契约。

视觉基线：沿用既有主题变量，正文默认14–16px、页面标题24px、区块标题18px，常规24px页面间距（窄屏16px）。标题不能被全局 reset 变成普通正文。优先业务名称/SKU，完整 UUID 放详情或辅助操作。未知状态不能当成功。只读/own/tenant 显示自然语言提示，row owner hints 仅为 UI 提示。

中文为首版业务默认语言，不强制新增国际化依赖。合法 write-only 在创建成功后显示确认，不自动读取列表；不会把成功结果清掉后报无权限。403、空数据、模块未启用、无成员与临时不可用有不同页面状态。

## 10. 导航路径与无障碍

保留 hash 路由和现有 `/#/starter/projects` 等地址。新增 `/starter` 作为 Layout 父路由，其 index 为工作台；`/` 的业务构建入口跳到 `/starter`。现有工作台书签继续有效。已知受限路由显示403/不可用页；未知路径404，均可回工作台，不能无限跳转。

```text
登录 → Starter工作台 → 侧栏业务模块 → 列表/创建/详情 → 返回或切模块
                  └─ 当前租户切换 → 上下文清理 → 新租户工作台/当前模块
```

工作台只显示可进入模块卡片和当前上下文；首版不为装饰请求所有模块统计。用户菜单包含名称、退出；不会展示不存在的个人中心或角色切换。页面入口可来自侧栏、工作台、深链、刷新、后退和标签，全部使用同一上下文校验。

使用一个可见 main 和一个页面 h1；子区块 h2。侧栏包在具名 nav 中，页面入口为真实 RouterLink，支持复制链接和浏览器链接行为。当前项以 aria-current=page 及非仅颜色的样式标记。跳过导航链接到页面标题；路由完成后标题更新并管理键盘焦点，不在同页刷新抢焦点。

移动端抽屉有明确按钮名、展开状态、关闭按钮、Escape、关闭后回触发按钮、背景不可交互和可滚动导航。首版复用 Element Plus Drawer 已有实现与fallback，验证最终 DOM 和焦点行为；不引入额外 popover/手势动画依赖。复杂效果不作为通过前提。

桌面1440/1280、390与320 CSS px、200%文字放大、浅深主题均须检查。全页不得横向溢出，表格可在自己的容器横向滚动；所有行操作和最后内容必须可达。表单保持可见 label，图标按钮有名称，状态反馈可由辅助技术读取。截图须等待字体、数据和动画稳定。

## 11. Schema、安全及兼容影响

Schema：无新增业务表、无修改既有 migration、无授权 backfill。app-context 读取已有账号/membership/manager/config；若实施者发现必须新增表或 grant，先更新设计和矩阵，不能靠伪造默认角色解决。

安全：保留服务层实时 scope、复合资源 owner、严格 DTO、version、事务审计；UI 导航权限不能作为服务的身份来源。APP/CLI owner 凭据继续隔离，HTTP 启动不建表或 seed。module descriptor 不允许动态导入用户指定代码。

兼容：旧路由和旧接口保持；共享展示组件抽取必须先由 legacy adapter 复现原工作台能力，再接 Starter。默认 legacy-admin 仍关闭，业务 Cookie 不得调用 legacy 管理域。一个主体可在两个 adapter 下访问，但权限与菜单不可混用。

模板：生成输出和精确重放一起更新，通过固定 verifier 的独立断言后再建立新的 canonical workorders 七文件基线。不得在业务接入时手改生成文件，不删除现有安全断言以迁就新模板。

历史实验：原 Oracle/80case/两轮修复/PR18 完整保留。新版 UI 验收另起版本；若 DOM 变更使旧 R10 不兼容，明确记录失配，不重写历史报告。原 HTTP/SQL 领域规则保留，新的前端验收需由独立 reviewer 维护。

## 12. 文件落点（均为提议）

```text
web/src/components/application/
  AppFrame.vue  HeaderBar.vue  SidebarNavigation.vue  NavigationTabs.vue
web/src/components/starter/
  PageContainer.vue  ResourceList.vue  OffsetPagination.vue
  EntityId.vue  StatusTag.vue
web/src/starter/
  layout/StarterLayout.vue
  session/{store,bootstrap}.js
  context/{store,tasks}.js
  navigation/{model,validation}.js
  modules/index.js
  modules/<id>/index.js
  composables/{useUnsavedChanges,useMutationFeedback}.js
web/src/api/starter/{client,context}.js
web/src/view/starter/{home,unavailable}.vue
server/internal/starter/appcontext/{service,http}.go
server/internal/starter/modules/registry.go
server/initialize/starter.go
server/middleware/starter_admin.go
```

现有 layout 下的 index/header/aside/tabs 改为 legacy adapter 或共享展示组件的薄包装；样式按最小必要移动。不引入把 legacy store 伪装成 Starter store 的全局注入。最初保留 pages 原文件路径，避免路由和生成器一口气搬迁。

还会修改 router/index.js、permission.js、login 完成回调、必要的现有凭据 adapter、五个 Starter API/view、generator templates、generated workorders、web lint 配置范围、自动化测试、文档与 aiDoc 业务记忆/索引。新增目录必须纳入 lint:starter；不能把新基础模块落在检查范围之外。

## 13. 实施顺序与每阶段退出条件

### 前置 A：修好可用于业务应用的验证入口（独立小任务）

1. 用显式可审阅的 foundation/application 模式拆分 gate；Starter 默认foundation，下游 create 记录 application 模式。矩阵要求必需 job 全成功，不以存在任意文件就静默跳过。
2. uninstalled inventory 验收 fixture 在临时目录基于 tracked maximum 分配下一个迁移序号；不改已应用 SQL，不任意预留区间，不削弱 append verifier。
3. 覆盖模式选错、未知模式、缺失必要 job、下游新增0010/0011迁移的负例。

退出：已有13项Python工具回归及新负例通过；main foundation gate 保持完整；一个真实下游 application gate 能正确验证自身而非冒充新foundation。

### PR1：公共布局抽取与 legacy adapter

从现有 Layout/header/aside/tabs 提取共享展示，保持 legacy 菜单/角色服务和路由不变。先提供 fixture 驱动的共用展示测试，再检查 legacy 登录、菜单进入、折叠、主题、标签关闭和退出。版权与品牌不变。

退出：共享展示组件无 legacy/Starter 服务导入；现有业务与显式启用的 legacy 管理浏览器检查均通过；桌面/窄屏无布局回归。

### PR2：Starter上下文、静态模块与统一入口

实现 app-context、会话/租户状态、Starter adapter、路由嵌套、登录完成动作和 Starter请求adapter；迁移 projects 做纵向切片。将精确后端 route descriptor 纳入同一阶段，先以 projects + 一个测试动作验证全引擎注册，不立即迁移所有业务逻辑。

退出：普通无legacy权限账号从无redirect登录到工作台，可进入projects；anonymous/expired/invalid external cookie/manager-only/write-only/tenant切换均符合矩阵；深链刷新返回与撤权反馈正确；其他页面可通过暂时的兼容入口进入但不能出现两套会话。

### PR3：统一页面组件、参考页和模板

迁移 customers、attachments、members、workorders，去除页面独立 tenant/logout/header 链接；补齐 UI 独立读写范围。模板基于 PageContainer/contextInterface 生成；更新canonical七文件并保留精确重放和两个28项验收，按需要增加UI交互断言。

退出：每个已启用模块出现在导航；无硬编码模块链接；五页均使用公共上下文；write-only无非法GET；生成候选无需修改公共Layout就能导航进入。

### PR4：独立新下游接入、浏览器验收与交付记录

从新foundation SHA用真实starter-app CLI创建独立应用，在其worktree接入自定义领域操作模块。可参考已完成库存模块，但不改动旧实验分支。实现者不能更改独立验收断言；先冻结新的前端复用验收。

退出：完成下表全部AC、真实PG、嵌入式UI、OIDC及现有完整CI；提交修复轮次、首次结果、最终结果、截图、成本记录与diff审查证据。应用和foundation CI结果分别报告，不用组件组合结果冒充绿gate。

PR1与前置A可独立完成；PR2依赖PR1，PR3依赖PR2，PR4依赖A及PR3。不得用“大重构一次切换”掩盖哪层出了问题。

## 14. 编号验收标准

| AC | 可检验条件 | 主要证据 |
| --- | --- | --- |
| 01 | 普通账号无legacy平台授权也能看到完整header/sidebar/content/footer | 嵌入式浏览器截图、未调用legacy菜单API的请求记录 |
| 02 | 新测试模块只新增模块目录/各端注册项/显式配置就出现在菜单与工作台 | fresh downstream安装diff allowlist、真实浏览器点击 |
| 03 | 侧栏、工作台、面包屑、标签标题来自同一前端模块声明 | descriptor单元检查、浏览器一致性 |
| 04 | 原五个Starter地址深链/刷新/后退可达；未知页404，无权限页可返回 | 浏览器路由矩阵 |
| 05 | 首次上下文未确认或失败时不显示残留数据、不擅自授权 | 401/503/网络失败与恢复检查 |
| 06 | local/外部认证均可进入；invalid external cookie不fallback | disposable Keycloak +HTTP/browser负例 |
| 07 | readonly/write-only/own/tenant/none/manager-only完整矩阵成立 | 真实HTTP+浏览器；write-only创建后无列表GET |
| 08 | 切租户清除旧行、表单、选择、分页与owner hints；慢响应不可覆盖 | 控制响应顺序的浏览器与fixture SQL检查 |
| 09 | 跨账号、退出、撤权、窗口聚焦刷新不会复用旧数据或标签 | 状态隔离/并发401/撤权E2E |
| 10 | dirty确认覆盖切租户、换页、关闭当前标签、退出，取消后不丢输入 | 实际点击与键盘 |
| 11 | 409保留用户输入，有显式刷新；重复或网络不明写入不自动重放 | browser请求计数、HTTP/SQL/audit断言 |
| 12 | UUID辅助显示可复制完整值，中文状态/标题/空态清晰且未知值安全 | 组件测试、截图及人工审查 |
| 13 | 桌面1440/1280、390/320、200%文字、浅深主题操作可达 | 独立浏览器截图与overflow检查 |
| 14 | 键盘可完成导航、租户选择、表单/抽屉关闭；焦点合理 | 键盘E2E和可访问性人工检查；axe如引入须显式锁依赖 |
| 15 | 自定义HTTP操作能通过全Engine认证到达；未声明路由仍拒绝 | 完整Engine集成，包含foreign/revoked/anonymous负例 |
| 16 | 两个adapter共用展示实现；legacy管理权限没有扩大 | legacy smoke + 默认关闭/独立grant回归 |
| 17 | 模板和canonical七文件精确重放；原领域/隔离断言仍通过 | 原generated验证与新增UI规范验证 |
| 18 | Go嵌入式发布包实际带公共Layout；生产无Vite/Nginx依赖 | make build、delivery原镜像检查、生产浏览器 |
| 19 | foundation与新下游application各自适用CI全成功 | 两种mode实际CI链接与job必需项校验 |
| 20 | 无schema/授权语义变更，无历史迁移或旧实验改写 | diff allowlist、checksum、审查与审计回归 |

“页面能完成操作”不足以验收AC01–03、12–14。自动检查负责确定性要求，视觉层级、密度、文案和任务清晰度必须由人/独立Reviewer检查稳定截图与实际操作。不能靠hasCSS/某个class存在宣称UI一致。

## 15. 验证命令与证据

以下已有命令须保持可用；本方案当前没有运行它们，也没有实现新测试。

```bash
# 在隔离worktree，Go1.26.10+ / Node24 / pnpm10.34.8
(cd web && pnpm install --frozen-lockfile && pnpm exec playwright install chromium)
bash scripts/verify.sh
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/tests -v
(cd server && go test ./initialize ./middleware ./internal/starter/... ./cmd/starterd ./config)
(cd web && pnpm run lint:starter && pnpm run build)
make build
```

PG、Keycloak、delivery、evolution须按 operations.md 与现有CI用disposable fixture执行；不在计划中填真实DSN/secret。原验证使用的18080/18888若被占用，使用独立网络环境或参数化测试环境，不能停止无关服务。

实施PR需新增确定性命令（名称可在PR1具体落实，但必须写入scripts/verify.sh/CI并运行）：

- 模块元数据/路由重复/未知entry和启用集兼容检查。
- 公共展示组件依赖检查，防止反向导入legacy角色服务。
- 新导航/会话/租户/页面规范browser suite，并确认lint覆盖所有新增目录。
- fresh downstream安装diff与全Engine自定义路由检查。

每个PR报告SHA、命令/exit结果、所用fixture、CI链接、未覆盖AC、截图、风险。domain rules继续保留HTTP+SQL证据；不把框架内单元测试替代嵌入生产页面。

## 16. 回退、维护与停止条件

本次无DB变更，运行版本可通过前一已验收前端+Go发布包回退。保持旧路由/接口，迁移期间以原子发布整个dist+Go包，避免前后端分别部署。若模块集与context schema不兼容，明确阻止业务而不回退到legacy菜单。不得以运行时开关长期维护两套Starter UI；兼容adapter在迁移后删除。

若实施时需要改scope/身份优先级、引入新授权表、放宽路由为前缀豁免、旧接口变更、修改历史migration/实验Oracle，应停止相关依赖步骤并更新设计。发现source drift需先比较本方案事实，不机械套用文件行号。测试失败应定位，不以屏蔽测试、旧缓存/CI成功覆盖新失败。

维护规则落入 AGENTS.md、aiDoc/frontend-backend、generator文档和业务记忆：新增业务必须使用公共应用入口/上下文；新增route/page声明须在独立规范验收中覆盖；不能由页面私自复制导航、身份引擎或tenant store。对于不能复用公共容器的特殊页面，在任务中记录具体交互原因与替代验收，不凭外观偏好绕开。

## 17. 取舍与后续任务

采纳：共享展示实现 + 两种adapter；本地静态模块表；服务器聚合本人上下文；有限能力谓词；普通Vue领域页面 + 小型通用组件。

不采纳：把legacy管理员菜单直接当业务权限；伪造authority/defaultRouter；独立复制整套Starter header/sidebar；把所有UI写成通用JSON DSL；从数据库下发组件路径；一次重写全部legacy或改前端框架。

后续可测量：专用Starter入口减少legacy chunk、静态资源immutable缓存/304、公共后端授权审计提取、真实租户展示名称和模块细权限。均不作为本轮导航复用的理由或必做前置。

## 18. 本次参考依据

- 当前源码、架构/操作/身份与管理域契约，基线12779c4e。
- 历史实验最终报告：协调分支a13a9b32，80/80与R12、真实CI12/14均保留。
- modern-web-guidance 的 navbar/navigation-drawer/accessibility，用于设计导航语义、焦点、标题和移动操作验收；仅设计未落地，未引入原生popover或额外polyfill。
