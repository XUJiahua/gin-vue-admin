# 002 — 收敛为唯一 Starter 产品，退出旧管理平台

- 状态：TODO，仅调查与实施方案；2026-12-06。
- Planned-at：`8114d4d270c4a5482abe8a863c20da77a94ae639`（PR19 已验证快照，尚未合并；main 背景为 12779c4e）。不得把本文当作 PR19 最终 head 的验证结果。
- 优先级 P1；总工作量 L（估计 6–12 工程日，含验收，不含部署）；风险 HIGH；置信度按清单分列。
- 依赖：001 的实际主应用交付与 PR19 最终差异核对，尤其原 Worker 正在补的 AC13 中文状态呈现。旧计划、v1 和 REVIEW 历史不改写。
- 本轮只写本计划、002 清单和 plans 索引；没有删除、源码/CI/lock 修改、安装、构建、全量测试、远端写入、commit/push/merge/deploy，无子 Agent。

## 结论与清理终点

推荐删除旧管理产品，而不是再维护一个隐藏管理入口。只保留 Go/Gin/GORM、Vue3/Element Plus 的 Starter：一个静态 descriptor 导航、一个会话控制器、五个能力模块、离线开户/授权/迁移/导入/生成/验收、独立生产 starterd 和开发 Go+Vite。平台菜单、角色管理、旧客户/上传 CRUD、公告/email 插件、在线生成/安装、MCP、Swagger 以及旧启动器全部退出当前产品。将来若需要平台管理，应作为有新需求和权限验收的新能力实现，不能成为本轮无限延期的保留理由。

**最小清理**是批次1+2：用户入口和前端只有 Starter，文档不再教用户启动旧平台。**最终推荐终态**是完成四批：生产入口不再导入旧 initialize/global/service/router/api/plugin，离线工具和 verifier 也脱离该闭包；数据库保留不可变历史，但新安装只要求当前 Starter schema。保留旧表的历史定义不等于维护第二产品，历史记录不暴露功能入口。

不更换 Go module，不移除 LICENSE、适用版权/作者/授权声明、既有品牌展示。去掉上游营销、演示、教学、菜单和工具不等于擦除这些声明。对 web/openDocument.js 这种带明确保护说明的实现不列入直接删除；法律/品牌实现原样保留，后续产品启动不应新增对外依赖。无需为普通清理另设审批流程。

## 范围、权限与 schema 合同

实施范围：附表所列文档/前端退役组；新 Starter runtime/auth 装配；旧后端退役组；账户模型最小化；离线工具/生成验收调用点；append-only schema v2、脚本/依赖/CI与对应测试。排除真实部署/业务库操作、生产凭据、源码历史重写、旧 migration 字节修改、自动 drop 既有表、变更业务授权协议、替换框架、PR19 并行 worktree。

| 身份 | 保留能力 | 明确不得获得 |
| --- | --- | --- |
| 未认证 | 登录/验证码、OIDC开始/回调与session协议、health、允许的静态资源 | 业务数据、离线命令、管理工具 |
| 已认证无membership | 本人/me、capabilities，按协议退出 | tenant数据；role/platform grant不提升 |
| read own/tenant、write none | 相应范围读 | 创建/更新/删除 |
| write own/tenant | 按服务条件创建/写及版本检查 | 查询范围外记录、伪造tenant/owner |
| member manager | 被委派租户的成员管理 | 隐含业务读写或委派其他manager |
| operator | CLI开户/授权/绑定/迁移/审计/显式导入 | HTTP控制面；默认账号/自动grant |
| 原平台角色/Casbin/grant | 旧HTTP入口退役后不再构成当前产品权限 | 转换为tenant权限 |

Schema：前3批无DDL；批4新增版本/契约，保留现存两个ledger及所有checksum和导入/provision/audit证明。旧表不自动删除；新建库简化需独立 schema lineage 与版本分派，不能偷改 0001_legacy 或 0001–0009。

## 调查方法、证据与边界

先读取 AGENT.MD、AGENTS.md、aiDoc/README.md、docs/starter/{README,architecture,operations,frontend-application}.md、plans/README.md、001方案，再按 improve 的实际 `## 5. Tech Debt & Architecture`、`## 7. DX & Tooling`、`## 8. Docs`、`## Finding format` 与 plan-template 调查。文档先清点，再查入口、反向import、glob、构建扫描、模板和fixture调用。附表是本快照路径集，不是仅凭字符串缺失得出的死代码证明。

本轮执行了 git status/rev-parse、rg --files/rg -n、带行号源码读取与 Python 静态统计；未执行 Go compiler/linker、Vite、浏览器、数据库或依赖审计。下述命令均为未来实施门禁，**未声称运行通过**。未审计全仓安全/性能，未访问生产或公网演示数据库，未读取 node_modules 或 env 正文。只列凭据位置/类型，不能将任何值复制进报告。

### 优先发现

| ID | 结论/影响 | Effort / 改动风险 / 置信度 | 核实证据 |
| --- | --- | --- | --- |
| D1 | 根README把用户带到另一套产品，重写收益最高 | S / LOW / HIGH | README.md:32、51、61、107、144、177；README-en.md:3；CONTRIBUTING.md:5 |
| F1 | 旧菜单不是Starter运行必需，但仍有全局链把旧API带入 | M / MED / HIGH | main.js:15、19；pinia/index.js:3；user.js:4；core/error-handel.js:1；utils/format.js:2 |
| B1 | 关闭功能开关没有切掉Go包依赖，必须拆装配包 | L / HIGH / HIGH | server/cmd/starterd/main.go:13、58、67、72；initialize/router.go:15、20、83、120、149 |
| S1 | 33表是当前启动和开户的真实依赖，不能直接删目录 | L / HIGH / HIGH | starterd/main.go:58；legacyschema/schema.go:21、24；accountprovision/provision.go:144、216；runtime-grants.sql:13 |
| T1 | 固定验收、下游安装、历史升级fixture有真实消费者，不能为删旧代码直接删门禁 | M / HIGH / HIGH | verifier/verifier.go:23；legacyschema/models_test.go:18；scripts/verify-evolution.py:86、113、222；ci.yaml:375、437 |

前端表内省略前缀的证据均在 web/src/。每个组的精确成员及文档入链见 `002-starter-cleanup-inventory.md`。

## 文档清点与判定

| 路径/类别 | 判定与消费者、影响 | 操作前置；工作量/风险/置信度 |
| --- | --- | --- |
| README.md、README-en.md | 重写中文主README；英文版建议删除并清引用，不维持失真双份。README.md:51外部文档、61演示、118上游clone、144Swagger和177多DB描述均不是当前交付；保留适用声明/署名/品牌的语义 | 根README完整骨架如下；S/LOW/HIGH |
| CONTRIBUTING.md；web/README.md；server/README.md | 重写贡献规则；删除web旧Vue CLI说明，server旧目录介绍合并到architecture。消费者是新开发者，不是运行时 | CONTRIBUTING.md:5仍引Element社区，web/README.md:7、19、25旧命令；S/LOW/HIGH |
| AGENT.MD、AGENTS.md、工具适配层 | AGENT.MD改为Starter默认，删除legacy enter.go/global/Swagger示例要求；AGENTS保留安全/交付合同，删除退役工具指引；适配层只链接总规则 | AGENT.MD:13、24、49起及aiDoc/README.md:20存在规则入链；先改规则再删除示例，不能悬空；M/MED/HIGH |
| aiDoc/examples/**、modules/plugin-development.md、backend-layer-rules.md | 删除legacy教学整组，不再给Agent提供错误脚手架；真正示例是projects和offline模板 | AGENT.MD示例读取约束、aiDoc/README.md:25、examples/README.md:15是消费者；同步摘入口；S/LOW/HIGH |
| aiDoc/relations/{repo-profile,development-workflow,system-map}.md；modules/module-index.md；frontend-backend/{boundary,frontend-rules,frontend-utils}.md | 重写或合并为Starter职责/契约索引，不保留平行规则副本；不再强制业务import大utils | aiDoc/README.md:20；format.js:2说明旧复用规则有反作用；M/LOW/HIGH |
| aiDoc/modules/starter-boundary.md、frontend-backend/starter-contract.md、relations/licensing-and-branding.md | 必要保留：分别由AGENTS:3和docs索引消费；边界/协议维护/品牌责任有效 | 小幅更新退役入口，不改变授权语义；S/LOW/HIGH |
| aiDoc/memory/** | 当前规则强制使用，不能当“无引用目录”直接删。保留稳定偏好，活动任务结项后把有效决定并入对应架构/操作文档，移除重复任务正文；若取消记忆制度需同步AGENT总规则 | AGENT.MD记忆规则、aiDoc/README.md:37和demand-index.md:3；M/MED/HIGH |
| docs/starter/{README,architecture,operations,frontend-application,generator,account-provision,oidc,members,attachments,customers,evolution,production-delivery}.md | 必要保留并删阶段台账语气，成为支持中的产品手册；production-delivery还被release脚本复制 | docs/starter/README.md链接；scripts/build-starter-release.sh:31；M/LOW/HIGH |
| docs/starter/{legacy-schema,legacy-data-inventory}.md | 重写成当前schema与已有库转换说明；源数据不可自动归属的边界仍有效 | starterctl/main.go:132、188；旧33表清单不是当前功能承诺；M/MED/HIGH |
| docs/starter/{admin-boundary,legacy-tool-trim}.md | 批3后删除当前功能使用说明；只把停止支持和升级注意事项并入operations/schema文档 | 当前AGENTS与README仍引用，直到路由退役前仍有消费者；S/MED/HIGH |
| docs/starter/runtime-dependencies.md | 重写为当前包管理器、安全门禁与复现方法，删除过时npm计数叙事 | :6当前脚本、:18/:38历史JSON引用；S/LOW/HIGH |
| docs/starter/*-task.md、handoff-review-2026-12-05.md、roadmap.md | 不做新用户入口；已结项且有效合同已迁移的task/handoff删；roadmap改成当前支持/非目标短表。未结项PR19的task不可提前删 | frontend-application.md:46与对应产品手册、aiDoc活动memory入链是真消费者，附表列逐项入链；S/MED/HIGH |
| docs/starter/evidence/*.json | 两份历史审计快照可在runtime-dependencies删旧数字后删除；脚本和CI生成当次报告才证明当前依赖。Git历史足够追溯，不新设archive | runtime-dependencies.md:18、38；未发现执行消费者（已查scripts/contracts/verifier）；S/LOW/MED |
| deploy/README.md | 必要保留短转接或并入production-delivery，别恢复已退役Compose/K8s/Nginx产品 | production-delivery.md:7有链接；S/LOW/HIGH |
| server/resource/package/readme.txt.tpl | 随在线生成器整个resource退役；不是startergen模板 | generator/generator.go:22实际只embed自己的templates；旧模板消费者是旧工具闭包；S/MED/HIGH |
| server/internal/starter/webui/assets/README.txt | 保留占位说明；release复制过滤不是产品文档 | build-starter-release.sh:18；不得删除embed目录导致普通构建失败；S/LOW/HIGH |
| plans/001*、REVIEW.md、EXECUTION.md | 本轮保留历史；不是公共产品入口，不复制进根README；001与PR19结项时更新索引状态即可 | plans/README.md:7有评审快照入链；S/LOW/HIGH |
| LICENSE、现有作者/版权/授权/品牌标识 | 仅需法律/仓库要求保留，不承担产品介绍；不因“不再联系上游”删除 | AGENTS.md:7；licensing-and-branding.md:14、20；core/gin-vue-admin.js:23；S/LOW/HIGH |

真正的审计消费者分三种：可执行CI/固定Oracle（必须留）、当前操作与故障恢复（留手册）、过去任务叙事（合同迁移后可删）。相互链接的task文档不能仅因有互链就永久保留；先摘仍有效条款，再整组移除入链。静态计数不证明过去漏洞已修复，历史Git对象则不需要再复制一份永久archive。

### 根 README 完整建议骨架

建议正文控制在约150–220行，中文唯一主入口。以下每节都写实用内容，不能以“见内部任务”代替用户操作：

1. **是什么**：Agent-native Enterprise Starter，Go/Gin/GORM + Vue3/Element Plus；一个主应用，五个参考能力；生产一个内嵌UI的starterd。保留来源/版权/品牌/许可证简短说明，链接LICENSE。
2. **非目标**：不提供旧GVA管理控制台、在线低代码/插件市场/MCP控制面；不自动推断tenant、授予权限、创建默认管理员；不支持任意DB方言或生产自动建表。
3. **环境与最短可复现启动**：Go1.26.10+、Node24、pnpm10.34.8、Git、开发SQLite；`corepack enable` → `(cd web && pnpm install --frozen-lockfile)` → `(cd server && go build -o /tmp/starterctl ./cmd/starterctl)`；新建绝对路径的disposable SQLite文件，按account-provision.md的完整JSON占位例执行`legacy-schema-apply`（批4前）/新schema-apply（批4后）、`migrate`、`account-check/apply`、`grant`。给固定合法示例UUID和tenant、密码环境变量名称，值由用户交互设置；启动开发Go入口及`(cd web && pnpm dev)`，打开本地/#/starter并创建项目。README必须提供真实可复制计划，不仅“先准备账号”。不放真实secret/default-password。
4. **生产embedded构建**：`make build`、`make image`；release目录、manifest/SHA；链接production-delivery。必要环境变量仅名称/作用；owner离线、runtime最小PG角色；不能用开发yaml生产运行。
5. **账号和权限**：本地密码/显式OIDC绑定、无membership行为、own/tenant读写、独立manager；离线开户与授权最小例；退出与实时撤权。subject保持gva:UUID以保护已有数据标识。
6. **生成与安装业务**：manifest→startergen v2八文件→starterverify固定28项→显式安装descriptor、Go registry/config、migration和PG grants→真实生产验收；链接generator与frontend-application。
7. **复制和升级**：本Starter底座的base lock、append-only迁移、upgrade-check与diff review；与GVA上游无运行或升级连接。更正starter-app.py中仓库标识，历史锁按版本读取，不改旧证据。
8. **验证**：`bash scripts/verify.sh`、Chromium与独立PG/Keycloak门禁、`starter-gate`，说明本地与CI边界；不宣称green等于上线完成。
9. **文档入口**：下面产品树；贡献入口CONTRIBUTING；Agent入口AGENT.MD/AGENTS.md。内部plan/task/handoff不进首页表格。
10. **来源与声明**：保留适用作者、许可证、品牌/商业授权语义及现有必要链接；删除与产品无关的营销主体内容，避免误导为上游官方产品。

最短开发命令本轮不冒充已验证：当前开发仍是`(cd server && go run .)`，依赖本地开发config；批3新增`cmd/starterdev`后README切换`go run ./cmd/starterdev`，同一runtime装配，SQLite/loopback且显式配置。实施验收必须在全新副本从README逐行执行到项目CRUD。

### 对外文档树（保留现有路径优先，不制造搬家成本）

```text
README.md                         # 唯一新用户入口
CONTRIBUTING.md                    # worktree、PR/验证、安全合同
LICENSE                           # 原文
AGENT.MD + AGENTS.md               # Agent规则入口
 docs/starter/README.md            # 能力/操作索引，非交付履历
 docs/starter/architecture.md      # runtime/auth/tenant/audit/schema边界
 docs/starter/operations.md        # 本地启动、升级/回退、配置表
 docs/starter/production-delivery.md
 docs/starter/account-provision.md
 docs/starter/oidc.md
 docs/starter/frontend-application.md
 docs/starter/generator.md
 docs/starter/{members,attachments,customers}.md
 docs/starter/evolution.md
 docs/starter/legacy-schema.md     # 改标题为schema与已有库转换，历史路径可留
 docs/starter/legacy-data-inventory.md # 显式导入源责任清单
 docs/starter/runtime-dependencies.md # 当前依赖政策
 aiDoc/README.md                   # 只索引稳定规则/源码示例
 aiDoc/modules/starter-boundary.md
 aiDoc/frontend-backend/starter-contract.md
 aiDoc/relations/licensing-and-branding.md
```

## 前端实际依赖与删除边界

```text
index.html → src/main.js → App.vue → components/application → errorPreview
                     ├→ core/gin-vue-admin → global → El icons / SVG glob / config
                     ├→ directive/auth → user store → api/user → utils/request
                     ├→ core/error-handel → api/system/sysError → utils/request
                     ├→ pinia/index → user + dictionary → legacy API → utils/request
                     └→ router + permission → starter/navigation/context/session
                            ├→ /login → starter auth + user store + initdb旧检查
                            ├→ /init → 旧初始化页
                            ├→ /scanUpload → 旧上传页
                            └→ /starter → application layout → 共享frame/header/logo/footer
                                           → descriptor本地dynamic import五模块
旧layout/commandMenu等 → router store → asyncRouter.js → view/plugin全目录glob
Vite → componentName插件递归src/view和src/plugin、写pathInfo.json
     → svgBuilder扫描src/plugin与assets/icons；publicDir复制public；UnoCSS扫描源码类名
```

证据：router/index.js:6、18、28，main.js:10–19，pinia/index.js:2–8，application.vue:34–49，login/index.vue:139–151，asyncRouter.js:1–2，router store:158–189，vite.config.js:33、58、84、86，vitePlugin/componentName/index.js:39–52。旧菜单组件虽无主路由，不代表其glob与全局副作用已经退出构建。

| 精确路径/符号组 | 判定、消费者与影响 | Effort/风险/置信度 |
| --- | --- | --- |
| view/starter/**、api/starter/**、starter/**、components/starter/** | 产品必要；descriptor、页面、生成模板消费者；不能删 | —/HIGH/HIGH |
| view/layout/{application,frame}.vue、header/frame.vue、aside/applicationNav.vue、tabs/applicationTabs.vue；components/{logo,bottomInfo} | 必须留共享chrome/品牌/主题；不是旧目录就全部删除 | application.vue:37–42；S/MED/HIGH |
| view/superAdmin/**、systemTools/**、dashboard/**、person/**、about/**、example/**、plugin/**、view/routerHolder.vue | 先移除/init与/scanUpload以及旧menu/全局链，再整组删；其中example/upload目前明确注册，不能称已死代码 | router/index.js:18、28及router store反向引用；M/MED/HIGH |
| view/layout/index.vue、旧aside模式、header/index.vue/tools.vue、tabs/index.vue、setting/**、search/**、screenfull/**、iframe.vue | 旧产品整组退役；同目录新共享chrome豁免；删除清单逐文件列附表 | asyncRouter/glob及commandMenu有静态引用；M/MED/HIGH |
| pinia/modules/router.js、utils/asyncRouter.js、api/menu.js、pathInfo.json、vitePlugin/componentName/** | 无Starter主导航消费者；旧页面彼此构成引用岛，删旧布局后整个移除，Vite先摘插件 | store:158、vitePlugin:39；S/MED/HIGH |
| view/error/index.vue、view/error/reload.vue | 当前catch-all还导入user store并按authority.defaultRouter返回（index.vue:25、37）；先将404返回改为静态/starter或/login，再删旧reload页与emitter依赖；不能漏掉错误页而直接删user store | S/MED/HIGH |
| pinia/modules/user.js:{GetUserInfo,NeedInit,ResetUserInfo,userInfo}；api/user.js；utils/request.js | 先将login纯会话操作收敛session，删auth directive旧authority展示/写控制；保留账号生命周期测试；最后删旧store/API/请求singleton | user.js:4、38、50、58；main.js:15；M/HIGH/HIGH |
| pinia/modules/dictionary.js；utils/format.js；utils/{dictionary,image}.js | 先把appStore真正使用的setBodyPrimaryColor抽到无API依赖主题工具；删聚合导出dictionary；再查保留页面和模板，无消费者后删旧组 | app.js:3；format.js:1–4；M/MED/HIGH |
| core/error-handel.js、components/{application,errorPreview}、api/system/sysError.js | 移除默认向旧管理错误接口上报；替换为有界本地错误呈现，勿把token/stack持久化 | main.js:19、App.vue:15；error-handel.js:1；S/MED/HIGH |
| components/{office,richtext,charts,upload,exportExcel,commandMenu,selectFile,selectImage,customPic,arrayCtrl} | 旧功能闭包候选，先完成上述全局与模板查验再删；不称单独已无引用 | 附表精确文件；生成模板view.vue.tmpl:44–49只消费Starter组件；M/MED/MED |
| assets/**、public/**、style/**、core/global.js | 逐资源判定；CSS url、SVG name注册、index favicon/public复制、Logo/footer品牌均算消费者。保留当前资源与Element/Uno主题；删旧截图/示例图须从附表映射消费者 | global.js:19–23；vite:33、84；style/main.scss:1–2；M/MED/MED |
| core/gin-vue-admin.js、core/config.js、vite banner、openDocument.js | 仅宣传文案可以整理；现有法律/品牌实现保留，不纳入批量删除；不能以bundle清理擦除署名 | gin-vue-admin.js:23–28；vite:85；openDocument.js:1；S/LOW/HIGH |

**动态/隐式消费者检查**：实施时静态图以 main、index.html、Vite/Uno配置和所有 .tmpl 为roots；import/export-from、import()、glob、CSS @use/url、Vue组件标签/全局icon与directive、public字面路径都要纳入。附表不把rg零命中等价于可删。删整组时允许内部互引，但组外入边必须归零；构建和浏览器必须确认无旧chunk/请求/控制台错误。现有global注册所有Element图标是可独立优化项，本轮不凭空承诺可树摇体积。

## 后端入口闭包与终态拆分

Go同包全部文件参与依赖解析，运行时false不是编译隔离。本轮脚本扫描所有非test .go import（包含不同build tags，故是保守上界）得到本地包目录闭包：starterd=78，starterctl=23，startergen=4，starterverify=41。这些不是linker存活代码或二进制大小。未来以`go list -deps`逐tag复核。

```text
starterd → initialize.Routers → router聚合 → api/v1聚合 → service聚合
         │                         └→ example/system、plugin、MCP/生成/upload等
         ├→ global/config/cache
         ├→ legacy schema 33表检查 + business migration检查 + 最小PG角色
         └→ base login/captcha → UserService.Login → preload role/menu → JWT/login log
starterctl → accountprovision/externalauth/members/projects + legacy schema/seed/admin + import
startergen → generator → modulecontract + embedded templates（不消费server/resource）
starterverify → verifier → acceptance → middleware/legacy auth依赖 + 固定验收
starter-app.py → Git本地复制/base lock/core migration清单/SHARED wiring → 两类真实下游验收
```

| 路径/符号 | 当前真实消费者；清理终点 | Effort/风险/置信度 |
| --- | --- | --- |
| server/main.go、core/**、initialize/** | main.go:39–49用于开发Viper/Gorm/Timer等；starterd:72仍调用Routers，不能现在删。新internal/starter/runtime组装，starterd/starterdev共用；再删旧main/core/initialize | L/HIGH/HIGH |
| server/router/**、api/**、service/**、plugin/**、mcp/**、cmd/mcp/**、resource/**、docs/** | router.go:15、20、83、120、149聚合真实依赖；批3替换auth/router后整组删。server/docs是Swagger产物，不是docs/starter；generator自己的templates留 | L/HIGH/HIGH |
| server/model/system/{sys_user,sys_jwt_blacklist,sys_login_log}.go及JWT claims/response | 账号/JWT/退出/日志真实依赖，先做最小显式账号DTO/store与auth契约，保留UUID/启用/软删除/password hash语义；不迁subject命名。其余role/menu GORM关系从认证链移除后删整个legacy model树 | middleware/starter_identity.go:28；service/system/sys_user.go:53、77；M/HIGH/HIGH |
| server/global/**、config/**、utils/**、source/**、task/**、initialize/internal/** | 全局注册把不相干功能拖进包；配置收敛Starter runtime/env，迁移JWT/bcrypt/校验/主题外工具的必需符号到小包；source/task旧seed与调度没有Starter产品用途，闭包断开后删 | starterd:67–70、main.go:45–49；L/HIGH/HIGH |
| server/middleware/{jwt,starter_identity,starter_authentication,starter_member_writes}.go及写Origin检查 | 当前必要语义，搬到Starter注入式auth/httpadapter；所有token→live account→Principal步骤留，logout blacklist DB实时性留。未知/漏注册路由默认拒绝，Origin/routecontract不削弱 | middleware/starter_admin.go:32、95、101；initialize/starter.go:39、88；L/HIGH/HIGH |
| middleware/starter_admin.go、internal/starter/{adminaccess,legacytools,legacyseed}、ctl admin-grant/revoke/legacy-plugins | 没有旧HTTP产品后移除平台grant/Casbin执行链和离线写命令；旧表记录保留。保留路由注册/关闭模块/伪public拒绝测试，用新边界替代旧管理员成功测试 | ctl/main.go:170；starter_admin.go:83；M/HIGH/HIGH |
| internal/starter/{projects,customers,attachments,members,modules,identity,httpinput,externalauth,requestmeta,runtimehttp,webui,routecontract} | 产品最小保留集，含tenant/owner/version/审计/下载限制/manager；externalauth live sys_users lookup需改注入，不能删introspection | initialize/starter.go:7–17、39–88；externalauth/bindings.go:57；M/HIGH/HIGH |
| internal/starter/{accountprovision,auditread,attachmentimport,customerimport,migrate,legacyschema}；cmd/starterctl | 离线必需保留；legacy导入是支持既有数据的离线通道，不是第二主产品；可留源表显式快照读取而无旧ORM/API依赖 | ctl:9–25、99、115、132、188；M/MED/HIGH |
| internal/starter/{generator,modulecontract,verifier,acceptance,testutil}；cmd/{startergen,starterverify}；contracts/** | 必需保留；acceptance去middleware旧auth依赖，固定28项与mutant拒绝不减；v2八文件契约保留 | verifier.go:23；cmd/starterverify/main.go:57、66；M/HIGH/HIGH |

Casbin不是租户安全内核，最终可去；**当前开户却真实查role 0、casbin_rule并锁表**（provision.go:144–163、216、296），不能先删查询或schema来凑绿。先停所有旧写入口，再在新schema契约分支中删除不再存在的角色概念，仍检查UUID/username冲突、已有membership/manager/binding/provision和事务审计。sys_users表名保留作为稳定身份存储最省风险，无需为“去上游”再搬一次身份数据。

## schema 与历史的明确决策

1. **默认不改历史**：`migrate/migrate.go:17、73–85`对每个旧SQL算checksum；`legacyschema/schema.go:21、24–25、93–100`固定0001_legacy SQL与contract。删除SQL/改字节/只更新contract会拒绝旧ledger，甚至使schema检查误报，不属于普通代码清理。
2. **批3退出功能但保留表**：停止所有旧HTTP、seed与平台授权写命令。旧33表、两个ledger、audit、import/provision证明原封不动。新旧账号标识不变。只用当前SQL snapshot/contract测历史，替换`legacyschema/models_test.go:18–34`对旧GORM模型/插件的依赖为“固定旧SQL创建→目录检查→篡改拒绝”测试；不是删除schema防漂移验收。
3. **推荐批4引入schema v2，而非重写v1**：新增独立、明确版本的schema lineage元信息和最小身份基线（sys_users、jwt_blacklists、sys_login_logs，加当前Starter业务/identity/session/manager/provision/import/audit/ledger结构）；记录每个新基线的checksum与origin。新库只走v2；已有v1库必须先验证旧ledger+物理contract，再执行显式转换计划，追加转换收据并切换当前检查契约。不能让一个“缺少v1表”的库被自动认作v2。
4. **v2转换不drop表**：对旧表仅停止要求/撤runtime权限，存量数据保留。历史checksum仍可检查，活动runtime readiness只查v2必需结构与最小授权。若以后operator要drop，另给清单、备份、导入核对和独立执行命令；不放HTTP/startup。新库不造33空表是终点，不要求删除已有库的33表才算清理。
5. **业务迁移不重新编号**：0001–0009和已安装下游编号保持不变；新模块继续从实际max+1分配。新基线记录覆盖的历史版本及精确hash，只有新库专用初始化器可声明其覆盖，不能给已有库伪造applied ledger。schema v2格式和starter-app compatibilityMajor/lock必须一起定义与验收；保留历史v1读取路径仅服务离线转换与fixture，不给运行时增加legacy产品开关。
6. **可选重建基线ADR**：若坚持完全删除v1 schema实现，必须先交付一个固定离线v1→v2转换工具和恢复说明，完成所有受支持已有安装迁移后再退出工具；不作为当前建议前提。历史Git不等于现有DB已升级。

## 依赖、配置、构建与门禁

- pnpm待删候选：@vue-office/{docx,excel,pdf}、@wangeditor-next/{editor,editor-for-vue}、ace-builds、vue3-ace-editor、echarts/vue-echarts、vform3-builds、spark-md5、vue-qr、vue-cropper、screenfull、sortablejs/vuedraggable、marked/marked-highlight/highlight.js。消费者集中office/richtext/charts、dashboard、systemTools、旧上传、旧布局；例如scanUpload.vue:83、dashboard/components/charts-people-numbers.vue:8、screenfull/index.vue:9、example/breakpoint/breakpoint.vue:53、systemTools/autoCodeAdmin/index.vue:328。这是**候选**，manifest/template/build扫描全清后才remove；不承诺每项可删。
- 保留Vue/Element/Pinia/router、Axios、@vueuse主题、UnoCSS/Sass、Playwright、nprogress和法律品牌构建实现；chokidar随componentName插件退出可能可减，gva-vite-svg/@iconify仍有global/SvgIcon消费者，不能直接删。
- Go待减候选：MCP、Swagger、各云对象存储、Excel、Oracle/MySQL/SQLServer/Mongo、Redis、cron、在线AST/plugin工具依赖；证据go.mod:6起、starterd包闭包含utils/upload、mcp、source/task。实际以所有保留cmd与test tag的`go list -deps`和`go mod tidy`差异为准；不手工删indirect。保留PG/SQLite、Gin/GORM、OIDC/OAuth、JWT/crypto/uuid、zap及验证必要依赖。
- 配置收敛为prod env + 小型显式开发配置；不读.env正文。现有web/.env.{development,test,production}逐键核对Vite/api/test消费者；去掉legacy-admin/bootstrap/development-tools、在线存储/邮件/多DB配置，不能删STARTER_DATABASE_DSN/OIDC/observe/public/proxy配置。配置和env例只写变量名/占位，若发现真实凭据列位置/类型并建议轮换，不复制值。
- Makefile:28 swagger目标随功能删；dev默认Go入口改starterdev；保留build/image。scripts/build-starter-release.sh:12/31产物与文档引用更新。web/package.json:11 lint列表里的systemTools退役页在删页后移除，不删Starter覆盖范围。
- CI admin-boundary成功用例可退出，但未知路由/旧路径拒绝、模块关闭、header/cookie隔离、token/账号撤销、tenant/owner、审计回滚、版本冲突必须移到当前runtime测试并继续gate。不得删除backend/postgres/keycloak/generated/delivery/fresh install/evolution/dependency gate来缩短清理。
- 历史fixture确有消费者：contracts/upgrade-fixture.json → scripts/verify-evolution.py:210、222 固定七文件工具链 → CI:437；保留其baseline SHA与Oracle语义。当前fresh v2：verify-fresh-application.py:26–33通过**字符串替换**真实装配文件，路径迁移必须同步脚本+负例，不能假定新runtime自动被安装。starter-app.py:19的SHARED清单、:94/:101严格base-lock也必须版本化更新；repository字符串目前仍为旧fork名称(:15)，应更正当前底座，upstreamCommit仅在新格式中从产品升级语义退出，旧lock不能直接改值。

## 四批实施：依赖、AC、命令与回退

实施者从origin/main另建worktree，先核对PR19最终head及本文漂移。所有生成/DB验证在disposable worktree/数据库；本计划无远端发布授权。每批一个可审阅PR，下一批以前一批可验证完成为条件，不自动merge。总AC如下，PR应复用编号，不用删除失败断言缩小合同。

### 批1：唯一文档入口（S–M；先行）

实施D1及文档表。先迁有效契约→改规则/索引→删无消费者task/示例/历史证据。正在补的frontend task不提前删；保留001历史。删除营销/演示/旧启动，不改变声明与品牌语义。

- AC1：根README完整覆盖十节；在全新disposable副本按文中命令完成开户、登录、项目CRUD，无默认授予。当前依赖33表要明确写，不虚构已完成schema v2。
- AC2：所有存活文档本地链接、AGENT适配入口存在，未引用删除教学；旧实验报告不作为首页操作入口。
- AC3：`git diff --name-only <base>..HEAD`只含本文文档清单及必要文档引用适配；`git diff --exit-code <base>..HEAD -- LICENSE`成功，原版权/署名/品牌语义人工diff核对。
- 验证：执行根README最短流程；对tracked markdown解析所有本地链接（忽略URL/anchor，对相对路径normalize，存在性应全通过）；`rg -n 'demo.gin-vue-admin|git clone https://github.com/flipped-aurora|swag init|npm run serve' README.md CONTRIBUTING.md docs/starter/README.md`预期零业务启动引导命中（必要法律链接不按域名全禁）。
- 回退：revert文档批commit，无DB动作。不要用重新复制旧README覆盖有效新合同。

### 批2：前端旧产品整组退出（M；依赖批1）

按前端表处理反向边：抽主题函数→去user/dictionary聚合、错误页authority返回、错误上报与init检查→删旧routes→去auth旧directive/旧router store/glob/plugin扫描→删附表旧view/plugin/component/API→最后资源/deps。保留Starter和共享chrome。公共模块与生成模板改动须同批重放workorders，不能只手改生成产物。

- AC4：Starter保留登录/SSO/退出未知态、sessionEpoch/viewEpoch、503草稿、dirty导航、readonly/manager行为，五模块深链与中文状态呈现全部通过。
- AC5：`rg -n 'SetAsyncRouter|asyncRouterHandle|pathInfo|import.meta.glob' web/src web/vitePlugin`预期旧菜单/页面glob零命中；global图标glob若保留须明确豁免；/init、/scanUpload无注册。
- AC6：构建扫描不要求src/plugin目录，pnpm frozen install与production build成功；构建chunk与浏览器请求无legacy api/menu/user/error/init/插件市场调用，保留商标资源不算旧产品chunk。
- 具体命令：`cd web && pnpm run test:state && pnpm run lint:starter && pnpm run build`；`STARTER_E2E_APPLICATION=1 pnpm run test:e2e`；`pnpm run test:e2e`；回仓库根执行`bash scripts/verify-generated.sh`。均预期exit0，固定验收28/28且owner mutant拒绝，生成重放无diff。
- 回退：revert整个前端批（含lock/模板/扫描器），不能只恢复页面而不恢复依赖。无DB变化。

### 批3：独立runtime/auth，删除旧后端（L；依赖批2）

先建internal/starter/runtime与身份/密码/JWT小包，用显式依赖注入实现当前base/login、captcha、logout、live identity、OIDC、me/capabilities、业务routecontract、静态/observe/readiness；保留当前路径形状以免无关协议迁移。新增starterdev共用同一装配，不运行迁移/seed。starterd切到新runtime后迁移现有测试，再删除后端退役表列整组。历史schema测试先脱离模型、verifier acceptance先脱离legacy middleware，再删model/global/config/utils。删平台CLI写功能，导入/开户/授权CLI保留。

- AC7：对每个保留cmd用`go list -deps ./cmd/starterd ./cmd/starterdev ./cmd/starterctl ./cmd/startergen ./cmd/starterverify`获取依赖；`rg 'server/(initialize|global|api|service|router|plugin|mcp)(/|$)'`预期0。测试tag `starter_e2e`与历史fixture分别构建，不能用正常tag冒充全部闭包。
- AC8：旧route集合（menus/users/authority/plugin/Swagger/autoCode/upload/init等）在生产和开发新入口均404或明确拒绝；普通membership、原platform角色、OIDC cookie都不能打开。新增`internal/starter/runtime/runtime_test.go`按原initialize测试迁移unknown route、未认证、foreign tenant/owner、readonly写、撤销、伪字段、stale version、audit rollback；不只测路由存在。
- AC9：最小PG角色下本地登录/退出黑名单、启用/软删即时生效、OIDC逐次introspection/显式绑定、五模块CRUD及审计/备份恢复均保持；源码没有HTTP/startup DDL或seed。
- 具体命令：`bash scripts/verify-backend.sh`、`bash scripts/verify-generated.sh`、`bash scripts/verify.sh`预期exit0；独立PG设置`STARTER_TEST_POSTGRES_DSN`后`(cd server && go test -race -count=1 ./internal/starter/... ./cmd/starterctl)`预期通过。CI保留Keycloak和delivery任务的实际命令，不用普通单测替代；`python3 scripts/verify-fresh-application.py --out /tmp/starter-fresh-cleanup-UNIQUE`，随后按CI delivery容器参数执行`verify-fresh-runtime.py`，预期真实内嵌生产UI和负例通过。
- AC10：`python3 scripts/verify-evolution.py --target-commit <本批完整SHA>`在已提交disposable CI副本执行，预期两独立应用旧数据可读、独立锁/历史Oracle保留，当前底座编译成功。脚本/SHARED路径变化必须显式处理，不得过滤冲突。
- 回退：代码批整体revert/redeploy同schema兼容版本（本方案不执行deploy）；未变DDL，ledger照旧。不能恢复部分旧路由使边界漏注册。

### 批4：新schema契约与依赖/门禁收口（L；依赖批3）

落实上节schema v2决策，新增schema文件/转换收据/检查器与测试；runtime不要求无功能表，开户不检查已退役role空间，runtime-grants和role检查同步精简。配置/env/Makefile/CI与依赖清理最后做。历史迁移与fixture工具原样保留；历史表不执行drop。

- AC11：空PG/SQLite新库初始化成功；v1→v2显式转换保持账号UUID、业务ID、版本、membership/manager、binding、审计、导入/provision证明不变；v1缺表/篡改checksum、伪v2声明、重复转换必须拒绝或安全幂等；当前runtime对新库无33表要求。新增migration/schema测试使用原schema_test.go与accountprovision/provision_test.go模式。
- AC12：`git diff --exit-code 8114d4d270c4a5482abe8a863c20da77a94ae639 -- 'server/internal/starter/migrate/sql/000[1-9]*' server/internal/starter/legacyschema/sql 'server/internal/starter/legacyschema/contract_*.json'`必须成功；既有checksum不变。新schema新路径，不覆盖旧文件。
- AC13：在执行worktree运行`(cd server && go mod tidy && git diff -- go.mod go.sum)`后审核只删无消费者包；`(cd web && pnpm install --frozen-lockfile)`成功（lock在该批依赖修改时正规生成）。`python3 scripts/verify-dependencies.py --report-dir /tmp/starter-cleanup-audit-UNIQUE`预期prod high/critical0且完整报告可读，无忽略名单。
- AC14：`bash scripts/verify.sh`、独立PG、Keycloak、generated、delivery、fresh v2安装、两应用evolution全部通过，`starter-gate`green且有review；CI链接和完整SHA写本批PR。禁止为凑绿删tenant/owner/audit/真实下游测试。
- 回退：新schema不提供自动down。新库/已转换库回退只能用支持v2的兼容构建，或备份恢复到隔离目标后核验切换；旧二进制不能盲启。代码revert不能撤回DB转换。记录备份点/转换收据/构建SHA，测试恢复演练后才发布。

### 可直接做的最小文档操作与不能直接删的界线

无需业务解耦即可做：重写根README/CONTRIBUTING，删README-en.md（同步README间语言链接并保留声明），删web/README.md旧Vue CLI说明并修入口；把旧徽章、演示截图、宣传/入门/部署指引从正文拿掉，必要署名/声明仍保留。文档内旧task/证据是“同批摘引用后删”，不是先建立archive。代码本轮没有依据足以将整个旧后端包标为无条件可直接删除：已确认的反向链正说明应先替换后删。这不是永久保留判断。

## 量化收益与核对方法

当前静态实数：docs/starter 36文件（34 Markdown+2 JSON），aiDoc 44文件，server/resource 37，web/src/view 94、plugin 16，server/router 28、api 35、service 48、model 69、plugin 50，web/public2、assets28。文件统计用Path.rglob.is_file，附表按tracked文件列路径；新增未跟踪文件将造成口径变化。目录组存在嵌套，不能相加宣称独立收益。

可验证目标：第二套路由/menu store、在线生成模板37文件、前端插件16文件、后端插件50文件退出当前产品；根入口由2份失真README收敛为1份；历史文档按附表移除，净文件数由实际diff统计。后端主要待退役组router/api/service/plugin约161文件（28+35+48+50，不含model/initialize/utils）；这是**范围上限，不是本轮已删数量**，抽取必要auth会新增文件。预计Go模块数和pnpm包数显著下降，但本轮未resolve/build，不能给MB或百分比承诺。

验收记录提交前后：`git diff --stat <base>..HEAD`、`git diff --numstat`；四个cmd的go list本地/外部包集合；pnpm direct dependency数与`pnpm list --prod --depth 0`；production dist总字节、JS/CSS/asset分项与gzip（同工具链/SOURCE_DATE_EPOCH）；release二进制字节；CI各job耗时。不得把“不被路由访问”直接换算为bundle减重。

## 待验证与停止条件

- 父 Agent 核对：PR19最终head是否仍为同一路径/符号；AC13中文状态修复、fixtures/README更新是否影响本表。若漂移先对比`git diff --stat 8114d4d..HEAD -- web server scripts contracts docs/starter`，再修计划，不在原Worker服务上试验。
- 静态78/23/4/41包闭包含不同build tags，必须用Go工具实测；尤其starterverify的acceptance链和legacyschema test-only model imports不可漏掉。
- 前端assets逐项最终删除需补CSS url、全局component/icon、public复制、template产物与Vite chunk证据；本表MED候选没有授权盲删。
- starter-app严格lock、verify-fresh脚本字符串替换和历史fixture merge很容易随新runtime路径失效；执行者须逐一更新并保留两种真实下游证据。
- 本轮未确认真实存量部署/第三方插件。发现当前用户依赖旧功能时，不恢复双产品默认承诺：列出具体数据/操作迁移需求，保留离线导出/转换，升级说明明确停止支持；不据此无限期维护旧UI/API。
- 若需要重写任何旧migration/checksum、静默放宽路由分类、跳过live account/introspection/audit、删除固定验收Oracle、触碰法律声明/品牌保护，停止该步骤并报告具体冲突；不要以清理任务自行扩大权限。

维护者评审重点：删的是产品能力和依赖边，不是删除安全证明；每批PR附AC、精确diff、命令结果、完整SHA、CI链接、未覆盖项和回退限制。本调查没有CI链接/运行通过证据，因为未实施，不能复用PR19 green作本清理通过证明。
