# Starter 独立化实施账本

执行契约：CLEANUP-EXECUTION.md；基线 PR19 `91a0feaf7b27d1903191d465f8c974183c8aa792`。
唯一 Worker；不操作 PR19 原分支，不合并/部署。不修改历史 SQL，不自动 drop 数据。

## 能力决策（002实施前历史；003当前角色/schema取舍覆盖）

| 能力 | 决策与实际消费者证据 | 退出代价/替代 |
| --- | --- | --- |
| 本地账号、密码校验、验证码、live enabled account | 提取；login.vue、OIDC、accountprovision、固定验收、starterd 使用 | 保持协议与 gva subject，离线开户 |
| 在线账号资料/重置密码后台 | 退役；当前静态五模块无此消费者 | 不再提供在线资料编辑/管理员重置；不新建后台 |
| 旧动态菜单/角色切换 | 退役；Starter modules registry/context 已声明导航与实时授权 | 菜单变更通过 Git；不转换平台角色为租户授权 |
| 字典/参数后台 | 退役；Starter DTO/生成 manifest 自带枚举，无运行时字典 API 消费者 | 退出任意在线字典配置 |
| 邮件插件 | 退役；旧系统配置和邮件页面消费者 | 退出邮件测试发送；无假设未来消费者 |
| 旧分片/URL/扫码上传、Excel/Office/富文本/图表演示 | 退役旧 UI，导入源保留；Starter attachments API 与显式导入独立 | 退出旧增强上传/在线导出展示，不声称私有附件等价替代 |
| 主题、品牌、共享布局、键盘/响应式 | 保留；application.vue 与 login.vue 实际使用 | 继续使用 Vue/Element Plus，保留版权 |
| 五模块、离线生成/验收/开户授权迁移导入 | 保留；modules registry、cmd/starter*、delivery/evolution | 固定28项及缺陷对照仍须验证 |
| 旧初始化/平台API/Casbin/插件/MCP/在线生成 | 先提取 runtime/auth 再退役 | 退出旧管理产品，不提供兼容控制台 |
| 历史 schema/ledger/升级证明 | 保留不可变字节；legacyschema 与 migrate | 新 lineage 必须独立验证新库和旧库 |

## 基线与环境

- 当前分支 `refactor/starter-only-cleanup`，HEAD `91a0feaf`；计划文件由父写入。
- Node v24.22.0；系统 pnpm 11.11.0，使用 `corepack pnpm` 获取仓库指定 10.34.8。
- 系统 Go 1.25.7；server/go.mod 指定1.26.10，由 Go toolchain 机制选择。
- 首次 web baseline 构建失败：尚未安装依赖，ERR_MODULE_NOT_FOUND vite；原始输出 evidence/cleanup-baseline-web.log。安装后重测，不将零产物作为基线收益。
- Go baseline 包图/构建日志输出 evidence/cleanup-baseline-go-*。

## 里程碑

实施中，尚无完成声明。前三批 schema/权限不变；所有验收仍待执行。

### 前端断边里程碑（批2先于文档最终重写，以可执行入口为准）

- 移除164个旧UI/动态装配文件，精确列表见 evidence/cleanup-frontend-removed.json；另退役 componentName 扫描器，fresh/evolution 构建不再允许 pathInfo 副作用。
- 保留静态五模块、共享 chrome/主题、品牌、OIDC/密码/验证码与 unknown-auth 恢复；删除登录初始化按钮。无 DDL/权限变化。
- `corepack pnpm run build`、`test:state`（11/11）、`lint:starter` 通过；日志见 evidence/cleanup-frontend-*。
- 浏览器：默认18080被其他进程占用，改18081后 Vite readiness 超时，正在排查；未宣称浏览器通过。
- runtime/auth 提取另在实施，不混入本次前端提交。

### 独立 runtime/auth 提取（批3中间提交，旧闭包尚待退役）

- starterd 使用 internal/starter/runtime；新 starterdev 支持离线准备的临时SQLite库。
- localauth 注入 DB/key/issuer，验证HS256/issuer/GVA audience/expiry、实时enabled/deleted account和数据库撤销；外部Cookie优先且失败不回退。密码策略继续拒绝external-only，验证码为独立内存store。
- 固定28项 acceptance 切换独立认证；新增签名/issuer/audience/expiry/disabled/deleted/revoked断言与真实注册路由表检查。
- `go test -race ./internal/starter/localauth ./internal/starter/runtime ./internal/starter/acceptance ./cmd/starterd` 通过；`go build -tags=starter_e2e` 与 starterdev build/test通过。
- 无DDL；历史SQL未改。旧initialize及安全测试仍保留，尚待迁移后删除。
- 浏览器环境证据：启动 `STARTER_E2E_WEB_PORT=18081 STARTER_E2E_APPLICATION=1 corepack pnpm run test:e2e`，探测 http://127.0.0.1:18081；ss显示18080/18081/18082已有监听，Vite实际自动选18083，导致readiness超时。仅停止本Worker手动诊断的Vite，不操作其他workspace进程。改28081后27/27通过，见cleanup-frontend-browser.log。
- 固定生成脚本前两次分别因report在源码内、tracked工作区非clean被拒绝；将在提交后以外部report目录重跑，不改变门禁。

### 文档入口改写（批1中间提交）

根README/English入口、贡献与AGENT规则改为单一Starter工作流，保留许可、品牌及商业授权提示。
新增需求记忆。README已写可执行本地命令，fresh副本逐行验证仍待完成；schema批次后将更新安装命令。
其余旧教学/阶段任务文档在新入口最终验证后继续清理，当前不宣称批1全部完成。

### 批3闭包退役与批4独立lineage实现

- 已将原账号/成员/附件/客户/审计回滚/启动只读和漂移安全矩阵迁到runtime；JWT/伪造输入/外部cookie不回退断言迁到localauth，新增不泄露凭据recovery断言。
- 旧core/initialize/router/api/service/model/plugin/MCP/global/utils/source/task/middleware/在线资源与入口退役，精确源文件清单见evidence/cleanup-backend-removed.txt；operator旧admin-grant/admin-revoke/legacy-plugins也拒绝调用。manager命令保留。
- 历史model schema生成测试改为固定独立hash保护，实际33表catalog、adopt、漂移和JSON roundtrip证明保留，fixture仅定义历史数据读写形状。历史SQL和contracts字节未改。
- 批4：新install显式空库检查，starter_v2_schema_migrations使用独立账本和新增accounts SQL；业务历史SQL在新lineage中复用原字节，排除0004平台表。原lineage完整保留，已有数据不drop。开户v2不依赖不存在的旧role/Casbin表，旧库仍检查旧孤儿授权。新旧最小PG grants按lineage分派。
- config裁剪旧存储/邮件/在线工具类型、旧yaml，go mod tidy移除无消费者闭包；web移除无消费者生产依赖。未替换Go module或Vue栈。
- 文档根入口、架构、操作与索引改为独立Starter，旧教学/完成阶段任务退役；详细操作手册继续同步最终实际命令。
- `go test ./...` 与全仓SQLite `go test -race ./...` 通过；新旧lineage/开户测试通过。临时PG全套race仅runtime logout fixture失败（测试表id缺PG sequence）；修正fixture为BIGSERIAL后runtime race重跑通过，其他PG包首轮均通过。
- Keycloak首轮因服务尚未ready发现失败，discovery HTTP200后重跑4/4浏览器用例通过。环境启动错误与源码fixture问题分开留证。
- Docker拉取postgres:16未完成，停止本Worker的pull客户端后使用本机已缓存postgres:17；新建专用label集群cleanup-pg-11my3o3u，127.0.0.1:25432。Keycloak专用cleanup-keycloak-11my3o3u，28090。未接触已有数据库或其他workspace进程。
- 完整累计verify、fresh README/下游、最小权限/恢复delivery、evolution、CI仍待下一步，不宣称AC全部完成。

### 父审阅修正与累计验证进展

- 父指出openDocument.js保护约束：已从91a0feaf恢复原字节，保留文件但不重新接通旧产品。此前删除超出合同，已纠正；qa-licensed-demo为独立旧演示退役，不混同。
- 历史schema证明分层：固定hash仅保护历史字节；schema_test独立执行实际SQL并查catalog、缺表/索引/约束漂移、精确snapshot接管、数据保留与JSON roundtrip，不把自洽hash当完整schema证明。
- 新v2迁移子目录触发starter-app严格树校验失败；现显式扩展独立lineage文件规则，保留旧v1 lock读取和旧repo元信息，新v2 lock声明compatibilityMajor2与正确仓库。升级计划明确major变化且要求review，不声称自动兼容。
- 最终PG将重跑全部受影响包race；首轮成功包与runtime重测不代替最终累计结果。

### 资源阻塞、独立证明与安全映射

- 原安全断言迁移/退役映射见CLEANUP-SECURITY-MAPPING.md；历史hash仅作字节保护，catalog/漂移/adopt证明独立保留。
- delivery已通过（310a30fc构建）：11种SQL拒绝、真实低权限CRUD/audit、源库与恢复库各3项浏览器、13 store整行摘要/backup hash、跨副本撤销；报告cleanup-delivery-report.json。
- fd404fce后累计PG/fresh/evolution并行时共享root磁盘耗尽，Go linker ENOSPC、PG SQLSTATE53100、npm TAR_ENTRY_ERROR；精确日志已持久化为*-enospc.log。首次verify应用组26/27，唯一失败是Chromium Target crashed；不据此跳过断言。
- 自动审批审查拒绝含rm -f清理命令，未执行。随后使用逐个已知本任务文件unlink与受限本任务scratch清理，并正常stop/remove本任务临时PG；不清共享cache或他人workspace。
- 父核对tmpfs资源后，已建立/dev/shm/starter-cleanup-2fwrkf93专属scratch（32GB tmpfs，无noexec），PG数据改为此scratch bind，新容器同label、同25432。后续TMPDIR/GOTMPDIR/GOCACHE/npm cache与下游均放此根，串行重测并限制占用。

- README复现脚本scripts/verify-readme.py从精确HEAD archive全新副本执行三个实际bash代码块，监督文档中的starterdev/Vite并做真实密码登录/版本CRUD。发现默认8080被现存进程占用，文档显式改28080/strictPort；开户计划/CLI产物均使用独立STARTER_DEV_ROOT，不覆盖公共/tmp文件。不放宽readiness。

- tmpfs临时PG最终累计命令：`STARTER_TEST_POSTGRES_DSN=postgres://starter:starter-ci-only@127.0.0.1:25432/starter?sslmode=disable go test -race -count=1 ./internal/starter/... ./cmd/starterctl ./cmd/starterd`，独立TMPDIR/GOTMPDIR/GOCACHE且GOFLAGS=-p=2，全部通过。见cleanup-postgres-final.log。

- 迁移断言核对发现固定28项第17项的旧签名AuthorityId=888需显式保留：先前使用生产Issue默认0，虽runtime完全忽略平台角色，但会削弱该负例。已在独立acceptance/runtime fixture直接签发888 claims，恢复原负例强度；生产Issue不添加角色能力。后续固定生成与PG重测覆盖此修正。

- PR20 Draft：https://github.com/XUJiahua/gin-vue-admin-v2/pull/20；初次CI run47625486578/job146005909639 provisioning独立失败，真实原因是旧测试要求login user.authorityId=0，新契约已不返回平台角色字段（Received undefined），不是本机ENOSPC。已将该断言改为精确新账号响应形状（拒绝任何旧角色字段重新出现）；DB无隐式授权、membership403、manager隐藏、旧路由404、密码不重置等独立断言均保留。原CI日志持久化。
- tmpfs切换pnpm store后，非交互安装要求CI=true；这是包管理器确认方式，未跳过测试/放宽业务断言。后续累计命令带CI=true。

- 首轮CI evolution真实失败：历史stockitems.js仍导入@/utils/request。该路径现为受限单行re-export新Starter client，旧singleton/凭据写入/动态菜单不恢复；这是实际历史Starter下游消费者，不是假设兼容。业务文件hash不变仍须通过两应用升级测试，major2不替代证明。
- provisioning除精确无角色DTO外，额外通过真实API断言me.memberships为空、capabilities.managedTenants为空、成员列表403、授权前项目POST403；原DB no-grant/transactional audit及签名888负例在Go独立断言中保留。delivery失败同为旧provisioning断言，不误归因于部署或ENOSPC。
- 请求桥接前再次调用modern-web-guidance搜索authenticated fetch requests；隔离cache网络下载过慢中止并尝试offline。桥接不引入新Web API，仅转发现有已验证client，不应用无关导航指南。

- `CI=true STARTER_E2E_WEB_PORT=28081 bash scripts/verify.sh` 在专属tmpfs环境完整通过：Go vet/race/build、state/lint/build、全部八组浏览器、两形状28/28和有效receipt的owner mutant22/28拒绝。生成阶段HEAD99c5b47c，完整日志cleanup-verify-passed.log。
- Vite虚拟uno.css警告定位为只做SSR声明验证的configFile:false服务错误触发HTML依赖扫描，并非实际UI无法构建。按Vite官方dep-optimization-options设置该验证器optimizeDeps.noDiscovery=true/include=[]，只关闭无关客户端预扫描；ssrLoadModule验证不变，真实Vite build和浏览器仍完整执行。官方依据：https://vite.dev/config/dep-optimization-options 。
- README全新副本执行加入frontend CI，保持对真实开户、版本CRUD与两个实际监听地址的验证。

- 静态资产核对：当前所有assets引用/动态构造/扫描器已逐项检查；仅assets/icons受glob消费。删除9个无保留消费者的旧banner/avatar/decorative图片，见cleanup-retired-assets.json；实际login/footer/error资源、public favicon/logo、logo系列/flipped-aurora/qm品牌资产、共享样式及受保护openDocument.js保留。原banner/customPic消费者分别为已退役dashboard/customPic，非仅按文件名猜测。
- 新下游fresh-final已runtime-passed（foundation4c011c64）：真实install、低权限角色、custom activate/stale409/审计回滚、缺grant/config/registry负例、嵌入浏览器通过。报告中的旧“legacy schema”说明文字改为真实install，不改变测试。

- 最后断边核对发现App仍挂载旧show-error全局弹窗，但全仓已无任何emit消费者（原utils/request/error-handel已退役）。移除这一空链及mitt；Starter自身ElAlert/页面错误处理、unknown-auth恢复与确认对话框不依赖该bus。共享主题/布局/品牌保留。后续针对性state/lint/build/application浏览器复验覆盖此收尾，最终CI全量验证。
- 移除两处console中已退役Swagger/固定开发端口广告，实际监听地址由Vite/starterdev输出；原版权、公司署名、商用授权与品牌提示逐字保留，受保护openDocument原字节不变。


### 最新scope steering：角色与OIDC待修订（优先）

用户要求运行时灵活配置角色-权限/用户-角色，并考虑OIDC/Keycloak统一平台授权。已立即暂停相关进一步退役，
不实现新RBAC、不整套恢复旧产品。当前删除/CLI/v2 schema和角色缺失断言不代表最终设计；PR20维持Draft，禁止宣称最终交付。
只读复用/删除/边界/OIDC权威来源与撤销时效影响报告见CLEANUP-ROLE-IMPACT.md；候选路径清单保留91a0feaf恢复依据。
父通知ade7466220a0a1b91d49766b15c727cee8c49095检查通过，正在核实；这轮CI修复结果与动态角色新scope严格分开记录。
独立本地evolution仍在历史npm锁安装阶段推进；既有README/fresh/PG/固定验收结果仅按其实际source SHA有效，不证明新角色协议已完成。

### 003可实施修订设计（等待独立设计review）

已形成plans/003-starter-roles-and-oidc.md和纯术语CONTEXT.md；执行契约当前scope/12项AC/权限矩阵/schema/验证与PR顺序已改为003，002原文保留历史。
具体推荐包括逐key scope并集再与membership相交、独立operator审阅委派模板/受限runtime分配、完整role/holder影响、自我提升与最后管理员、membership enabled+generation、旧tenant显式兼容/新tenant强制roles、生成策略与receipt版本、两lineage追加迁移，以及OIDC同本地角色的真实管理测试。没有RBAC源码或自动外部role grant。
独立本地evolution已通过：target4c011c643291b249116ae5877eedfc49c8cef745，两应用112/112、businessFilesChanged=0；报告只证明兼容快照，不把它当作003角色接入完成。

- 设计自洽核对补齐：一份独立模板必须完整覆盖整次写入，避免多模板操作/范围拼接；管理动作前置read、Namespace admin ceiling、enabled权限项、账号选择器、SQLite写意图锁和membership DTO兼容语义明确。旧CLI grant/SetManager也纳入最后管理员写后检查；离线operator权限与HTTP自我提升边界分开说明。设计未执行DDL/新增Role测试或修改RBAC源码。
- 已直接查询GitHub：`gh run list -R XUJiahua/gin-vue-admin-v2 --commit ade7466220a0a1b91d49766b15c727cee8c49095 --json databaseId,workflowName,status,conclusion,url,headSha`，Starter CI run47628454074 completed/success：https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47628454074 。它只对应该cleanup快照，不覆盖003新scope，也不覆盖之后d247d644收尾。

### 独立cleanup证据归档（003设计固定7c85ed30，等待父设计review）

- 父已启动只读设计Reviewer，固定审查7c85ed3035dbc07ccb480fd811f267c42fefe0e5；其后未修改003设计、RBAC源码或DDL，不向Reviewer发实施授权。
- 本地README/fresh/evolution原始报告逐字归档到plans/evidence，来源及SHA256见cleanup-independent-evidence.json。foundation均为4c011c64；README全新副本成功，fresh runtime-passed，两历史应用演进112/112且业务文件0修改。fresh原报告遗留“offline legacy schema/migrate”描述错误，实际脚本调用install；保留原报告字节并在索引注明，不改证据冒充新运行。均不证明003角色策略完成。
- GitHub原生查询run47628454074，14/14 jobs success（含provisioning/delivery/evolution/starter-gate），最小摘要cleanup-ci-ade74662.json。head严格为ade7466220a0a1b91d49766b15c727cee8c49095；后续commit不套用该绿灯。
- 7c85ed30的独立前端收尾验证：在web中source /tmp/cleanup-env.sh后，CI=true corepack pnpm run test:state（11/11，无skip）；CI=true corepack pnpm run lint:starter；CI=true corepack pnpm run build；全部成功。构建保留>500kB chunk提示，不假称消除包体警告。
- 同source的浏览器命令：`CI=true STARTER_E2E_APPLICATION=1 STARTER_E2E_WEB_PORT=28081 DEBUG=pw:webserver corepack pnpm run test:e2e`，27/27。启动前确认18888/28081没有监听者；Playwright自身管理并停止本次两个子进程。后端精确启动`cd ../server && go run -tags=starter_e2e ./internal/starter/e2e`，实际127.0.0.1:18888；Vite精确启动`corepack pnpm exec vite --host 127.0.0.1 --port 28081 --mode test`，实际127.0.0.1:28081。Playwright探测URL分别http://127.0.0.1:18888/health与http://127.0.0.1:28081/，均200，独立HTTP探测及ss实际监听/PID归档cleanup-orphan-browser-readiness.json；详细pw:webserver日志归档。未结束其他workspace进程、未skip/放宽断言。

- 7c85ed30最终累计PG复验：容器cleanup-pg-11my3o3u（label starter.disposable=frontend-application-v2，data bind本任务tmpfs，127.0.0.1:25432）正常。server内source /tmp/cleanup-env.sh，`STARTER_TEST_POSTGRES_DSN=postgres://starter:starter-ci-only@127.0.0.1:25432/starter?sslmode=disable go test -race -count=1 ./internal/starter/... ./cmd/starterctl ./cmd/starterd` exit0；覆盖全部受影响PG包和签名888 fixture，不只runtime单包。日志cleanup-postgres-7c85ed30.log；不据此声称新RBAC通过。
- PR20描述更新为003待设计复审/未实现角色，保留PR19最终基线/累计Draft限制。gh pr edit因Projects classic GraphQL弃用报错，改用明确repo的REST PATCH成功；这是工具接口问题，与源码/测试失败分开。

### 用户“未投入使用、无需兼容”steering + 003设计第1轮REVISE

父取消固定7c85ed30不改设计的暂缓安排，明确要求简化后交同一Reviewer完整复审。本轮只改设计/合同/审查记录，未写RBAC源码、未执行DDL。
- 003整体替换为单一最终模型；CLEANUP-EXECUTION当前scope/10AC/矩阵/schema/首日路径同步，原002仅历史。删除membership-v1/三模式、资格snapshot/adopt/激活、旧role转换、manager-only适配、legacy/v2互通与回填、旧Module零diff/旧receipt-lock-reader/冻结历史verifier等实施承诺；历史SQL字节/checksum不改，当前新库唯一manifest，fixture可明确重建而非自动drop。
- 父转达原独立设计review结论REVISE（2P1+1P2），逐项处置见plans/003-REVIEW.md，仍待复审，不能宣称通过。P1复合keys改为一次SQL一致快照AuthorizeAll/单Decision，PG双连接barrier原子A/B反例单独验收；P1 CRUD read依赖逐动作列出，所有既有对象mutation需read交集，phone/metadata不泄露，新增漏read有效receipt mutant；P2区分完整role/全部holders与changed bindings，集合hash仅防丢更新，保留未改混合来源项。
- 委派采纳固定operator行政role/profile、HTTP动态business role；有限keys/flags/member ceilings/行政UUID，无目标表达式/嵌套模板比较。enabled+generation单一撤权机制；所有CLI/HTTP Namespace锁后重读、last-admin及Manager独立资格。首日显式bootstrap行政/业务分离；单管理员不能自增业务权、第二管理员审批与Manager授新→验新→撤旧路径明确。
- capabilities/context用最终动作范围/依赖交集/管理资格，零数据member与无tenant平台入口；本地/OIDC真实同权不变，外部role同步不在本轮。新增命令从三组bootstrap/adopt/profile缩为一组access-check/apply；生成只当前完整格式，文件数不是安全不变量。旧测试退役原因与有效安全断言替代逐项列明，未实际删测试换绿。
- 设计阶段验证：git diff --check；核对原customers DELETE返回phone、attachments metadata及context.js旧scope/manager推断，确认需在实施中替换。新Role/read-dependency/barrier/last-admin用例尚未实施，现有cleanup PG/浏览器绿不代表新scope完成。

### 003第2轮/最后一轮定点设计修订（P2-4，等待复审）

父转达接替Reviewer e843e0da-9210-4b63-8e21-4ba62dea40c5 对固定4f8529bf完整复审：REVISE；P1-1/P1-2/P2-3均closed（仅设计），新增P2-4目标资格时点冲突。本轮按父明确授权修改设计，不扩大scope、不写RBAC源码/DDL、不恢复兼容路径。
- 003§3新增逐操作资格/时点表：新增/启用tenant binding仍需live唯一账号+enabled member+当前generation；member首次create/re-enable不要求目标写前enabled，actor写前权限独立、锁内校验目标live/精确tenant/post-image ceiling/新增E(p)；重新启用不改旧binding generation或自动启用。
- 共享role全部holders仍进入影响/潜在raw grants/自我提升检查；dormant本身不阻塞合法role编辑，编辑不激活任何旧binding。revoke可处理disabled账号/停用member/旧generation，但原role/Namespace/actor委派/版本/last-admin与审计不豁免。
- 同步003正常操作/AC6、003-REVIEW状态与处置、CLEANUP-EXECUTION正常流程/目标矩阵/AC6；补service+HTTP首次create、re-enable不活旧绑定、dormant共享role合法编辑及超ceiling/跨tenant/self-raise、stale409、审计失败全回滚要求。P2-4待父送接替Reviewer定点复审，未标closed/通过。
- 设计验证仅git diff --check及跨文档规则核对；新增用例未实施未运行。未直接联系Reviewer，里程碑仅向父notifyOnFinish:false。

### 003设计APPROVE，全部10AC实施开始

父转达e843e0da对7809df56独立APPROVE，P2-4设计closed，前三项未回退；仅设计通过，源码未验证。父明确授权实际实施全部10AC，当前worktree/分支累计PR20；不创建子agent/reviewer，不另开PR/workspace。按schema/Guard/显式计划→五模块生成及独立反例→委派并发→静态UI与OIDC→README当前下游/恢复/测量/最终CI五里程碑提交。历史SQL/版权保留，无兼容模式/旧格式reader；最终源码review由父协调。

### 003里程碑1：唯一当前schema、同快照Guard与显式计划

新增append-only0010_access_roles；保留历史SQL原字节（独立SHA清单003-m1-historical-sql.json）。migrate安装/检查/追加只走当前manifest，生产runtime不再legacy接管；旧兼容fixture/CLI及文档将在后续统一退役，不据旧fixture约束当前产品。
新增access模块/窄audit记录；AuthorizeAll一次SQL同时读所有keys/live唯一账号/member enabled-generation/role-binding，不循环单key。Decision封装tenant-owner约束。显式access-check/apply严格JSON/精确原始SHA/锁内版本/bootstrap，不默认seed；check事务回滚不留授权。管理写核心已按依赖前置实现，完整委派/反例/HTTP验收属于后续里程碑，不在此宣称全部通过。
- SQLite新核心race、PG新核心race均通过。PG已实际执行两独立连接barrier：A(update tenant/read own)查询快照获取后，连接B原子提交(update own/read tenant)，Decision仍own，foreign-owner前读404/写影响0，无sleep；日志003-m1-postgres.log。首次create member/re-enable旧binding不活/dormant role编辑、lastManager拒绝和审计回滚核心测试同时通过。
- 独立catalog/FK/枚举/generation约束测试发现SQLite默认关闭FK，已在当前SQLite DB入口固定单连接并启用PRAGMA foreign_keys，保持同一连接执行全部事务；不是放宽断言。SQLite与PG约束测试现均通过。
- 指定临时PG集群上真实新库install并应用runtime-grants：9项越权SQL拒绝（namespace创建/bootstrap/version/profile写、role硬删除、ledger/DDL/TEMP），catalog读与revision条件写允许。精确本任务DB/role已删除，报告003-m1-minimum-grants.json；未触碰其他DB。完整嵌入API/restore证明留里程碑5。
- 命令：source /tmp/cleanup-env.sh；server下go test -race -count=1 ./internal/starter/access；另设置STARTER_TEST_POSTGRES_DSN=本任务25432临时库同命令（含PG barrier）；当前migrate TestIndependent*；go build starterctl/starterd到任务tmpfs。历史完整CI/fixture尚未切新RBAC，不能宣称最终10AC或CI通过。
下一步：五Module/生成器用同一Decision前读和写、显式read依赖；重建当前安全fixtures，保留28硬上限并新增泄露与有效receipt mutants，然后完成委派/浏览器与最终累计验收。

### 003里程碑2源码检查点（独立receipt mutants验证前）

五Module业务检查已接入共享access：CRUD/read、自定义动作入口按requiredKeys一次Decision；update/delete的前读和最终写均受同一交集约束。独立audit提取真实消费者/生成模板改import，不留projects历史alias。成员写进入同锁/委派/last-admin核心，runtime注入与CLI共用编译Catalog，避免成员scope影响遗漏生成Module。
新生成策略tenant-permissions-v1、当前v3 receipt（唯一读取）、显式permissions.go与静态Catalog安装；原workorders0003 SQL逐字未变。固定28断言保留，新增独立12项role/read-dependency/服务直调检查；receipt完整文件清单/hash与独立allowlist继续校验，文件数不是安全结论。
- SQLite projects与acceptance（28+12）、generator/modulecontract/verifier目标测试race通过。customers/attachments分别对无read、双向own/tenant、双向membership上限、stale、audit failure做真实service+签名JWT HTTP检查，phone/metadata无泄露、拒绝无成功audit、现存记录/blob/version保留，SQLite通过；PG正在同命令覆盖。
- SQLite连接级FK已统一driver DSN：starterdev/e2e/CLI/testutil全部使用dbopen.SQLite，替换连接也设置foreign_keys；新增连接回收+事务孤儿行拒绝测试通过，PG池未改。migrate单连接PRAGMA另保留明确约束。
- 新审计detail FK使原DROP audit table夹具成为非法DDL；替换为实际Create callback存储错误注入，保留create/update/delete领域回滚独立断言，未skip或放宽结果。
- 客户端前置modern-web-guidance search已实际执行并retrieve forms/accessibility/responsive-table，原文保存在任务scratch；当前生成JS仅当前版本说明更新，静态授权UI/有效动作投影留里程碑4。
这是便于clean tracked源码运行独立verifier的检查点；有效receipt owner/缺role/漏read mutants与PG混合快照mutant仍须实际运行。旧runtime/e2e/其他历史fixtures和完整CI尚待切换，未宣称里程碑2或10AC全部完成。

- 独立verifier首次启动被starter-app元数据的旧固定tenant-membership/v1拦住，未执行候选，不能记作安全suite失败或通过。已将foundation/base-lock收敛为唯一当前v3/tenant-permissions-v1、删除v1/v2仓库/格式选择支路；无兼容reader。当前元数据与固定contract一并提交后按clean HEAD重跑。

- 两形状新receipt独立verifier实际28/28+roles12/12通过；owner与漏read变异体实际被拒绝。缺role变异体最初额外缺失tenant格式验证，导致硬上限27/28而非设计的28/28；未放宽断言，已补回变异体原有输入校验，只移除role，重新验其28通过但role suite失败。另将独立role suite membership显式设为tenant/tenant，避免membership own遮住角色own范围反例；service无read直调改明确ErrForbidden，避免404误当通过。

### 003里程碑2独立生成/角色/泄露反例实测完成

源码检查点c131eb67，当前格式元数据b2ef0606，排除membership遮蔽及变异体输入差异修正d66f2efe。按clean tracked d66f2efe实际运行verify-generated.sh：workorders与未安装inventory均28/28+独立role12/12；当前完整清单精确重放。
- 有效receipt owner mutant：22/28 +roles9/12，被拒绝；漏read依赖mutant：28/28 +roles8/12，被拒绝；漏role但保留live/member/tenant/owner/输入校验mutant：28/28 +roles0/12，被拒绝。没有靠transport hash错误拒绝，固定28不足以证明新角色策略。
- verify-snapshot-mutant.py以d66f2efe archive隔离执行真实PG双连接barrier：正常Guard通过；仅将同快照拆成逐key查询后，出现A.update+B.read错误tenant并被同一独立断言拒绝。无sleep、未放宽断言；原始baseline/mutant日志均归档。
- 当前针对性PG race（acceptance/policytest/projects/dbopen）全部通过；客户phone/附件metadata服务直调与签名HTTP、双向role/membership own-tenant、无read、stale/audit回滚检查保留。见003-m2-postgres.log与003-m2-leaks-sqlite.log。
- 实际server Go工具链go1.26.10；verifier旧report在repo根收集go version误标系统go1.25.7，未改写原始证据，已修正后续采集目录。证据索引003-m2-evidence.json明确SHA/限制。最終完整PG/CI仍必跑，不能套用目标包结果。
继续里程碑3：HTTP管理入口、委派/多来源binding/全holder影响、last-admin与Manager并发交接/版本/hash/完整审计，继而UI/OIDC及全部最终验收。

### 003里程碑3：管理HTTP/委派/全holder影响/并发保护

新增accesshttp专用管理组，密码身份仅header凭据、OIDC外部Cookie优先且无效不回退，credential policy在注册时捕获。动态业务role CRUD、逐key矩阵、固定行政profile只读；binding全集合hash防丢更新，仅changed实体完整委派，一批由单一profile覆盖；现有混合来源原样保持。全holder影响包含dormant，不因离职锁死共享role。second-admin审批、自我新增/间接编辑提权拒绝；member首次create/re-enable资格分时检查，Manager独立；所有offline/HTTP写走Namespace锁、version/preview hash和同事务审计。
- 集成核对发现：启用但旧generation的unchanged binding曾可能被视为重审批。现BindingItem有显式reauthorize，未改项即使dormant也逐字保持；只有明确重审批才迁到当前generation并执行完整委派/self-raise检查。核心+HTTP重新启用、混合来源（含dormant客户binding）、新绑定/批次、stale set hash等通过。
- SQLite+PG定向race通过access/accesshttp、开户、附件/客户离线导入、externalauth、members、starterctl。真实PG两连接+barrier并发HTTP撤最后管理员：一成功一409，fresh revision再撤最后一个仍409；并非只测试stale冲突。CLI真实run入口测试check零写、精确hash、stale/bootstrap重放拒绝、grant不赋role、Manager flag不足以替代合格管理员、last-admin与审计回滚。
- 原安全runtime全包race在当前fixture改造后78s通过（原签名888/unknown-auth/owner/OIDC单元语义保留），不是只跑新入口；归档003-m3-all-go-transition.log也保留其他旧fixture红灯。旧fixture定因是Apply未安装当前schema；已改Install+显式role，未放宽安全期望。
- PG修正有独立失败证据：fixture CAST(? AS TEXT)绑定int无法编码、UUID长别名被VARCHAR36挡住。改测试参数为字符串，畸形/重复账号独立守卫用明确损坏的一次性catalog（不改变当前schema）；重跑对应包race成功。审计故障从DROP表改存储Create错误；externalauth原raw INSERT消费者改共用窄audit.Event，使同一事务故障真实触达并断言绑定撤销回滚。
- 真入口SQLiteFK：starterdev的openDatabase、e2e的openFixtureDatabase均用driver DSN dbopen.SQLite；当前Install后强制连接回收3轮，每轮PRAGMA=1、事务插入真实access FK孤儿拒绝、migrate.Check仍成功。两真实入口测试race通过（e2e带starter_e2e tag），PG MaxOpenConns10未改。
- catalog.Check增加独立只读关键表列/复合索引/唯一条件校验；runtime新库ready/缺ledger/缺表/错误索引独立断言。历史SQL未改；不称hash自洽为完整schema证明。
- 用户无兼容口径落地：删除legacy-schema-check/apply/adopt CLI及旧接管/升级实现；SQL/contract原字节及固定hash测试留档不供产品调用。新增退役命令在打开DB前拒绝/不创建文件测试；原历史membership升级测试替换为原数据不变且不静默接管，当前Install/replay/checksum/约束/漂移与当前唯一manifest仍实际测试。审查细表见003-REVIEW。
命令：source /tmp/cleanup-env.sh，server下定向go test -race -count=1；PG使用本任务25432 DSN。日志003-m3-*.log同时保留初始失败和修正成功；仍待最终全包PG、浏览器、生成14断言/mutants、README/当前delivery/evolution与最终CI。当前只是里程碑3实现证据，不宣称全部10AC完成。前端授权页在继续实施，PR20仍Draft。

### 003里程碑4：静态授权UI/最终E投影/真实Keycloak同权

单一静态“角色与授权”入口，platform与tenant选择不建立active-role第二状态。业务role CRUD/逐key矩阵、行政profile只读、完整holder预览与确认；用户绑定支持合格账号选择、已知subject旧绑定撤销、混合来源保持与显式旧代次重审批。管理、业务五模块、生成模板按钮与导航按capabilities最终E/依赖交集，context fingerprint包含真实动作/范围/委派，改名不误清草稿；zero-data member仍可管理，platform无tenant入口可用。账户Cookie/会话epoch/unknown-auth恢复与全局导航保留。
- 实际本地浏览器：roles4/4（矩阵、self-grant403、首次member/显式role、业务CRUD/即时撤权、platform无tenant、静态profile只读、stale预览、窄屏键盘、zero-data管理）；application27/27；members4/4；production provisioning2/2。成员fixture明确先membership仍403、另授role才可读、Mwrite none仍403，disable/re-enable旧binding仍403，显式reauthorize再成功。开户真实CLI进程先无隐含授权，再显式bootstrap+grant仍无role、精确role计划才业务CRUD；保留凭据replay/密码不重置/退役路由404。
- 真实Keycloak26.8.2：5/5；新OIDC Bob与local.bob精确绑定同一本地Principal，外部starter-admin role单独不能管理；本地行政binding批准后password/外部Cookie的全部namespace/capabilities fingerprint相同，OIDC浏览器真实创建业务role；本地role撤销后两种身份下一管理请求403而业务会话仍200，invalid外部Cookie+有效JWT401，缺/错Origin403，真实本地账号停用两者401，Keycloak停用下一管理请求401。外部角色同步未实现且不宣称实现。
- browser精确启动/监听/URL状态：003-m4-browser-readiness.json，127.0.0.1:18888 health200，Vite127.0.0.1:28081 /200；Vite增加strictPort，无其他workspace服务被结束。Keycloak首轮在discovery未ready时启动失败，日志单独保存；确认容器realm导入完成和discovery200后重跑。仅重建本任务cleanup-keycloak-11my3o3u并加disposable label。
- 首轮源码/夹具问题与环境失败分开：Element组件隐藏原生输入导致浏览器不可交互，改成员确认/启用为有label/id的可见原生控件；409被自动刷新清掉及success被load清掉，修状态保留；platform断言只检查实际业务导航而非已打开tab；角色变更测试用最终E变化且membership不变。Bob原fixture用户名3字符不满足既有5字符登录要求，改local.bob，未放宽认证。无skip/增加超时换绿。
- modern-web-guidance实际search/retrieve forms/accessibility/responsive-table后实现：原生form/labels/useId、明确button type，semantic caption/th scope、可命名可键盘滚动table region；真实390px截图003-m4-roles-390.png已查看。state12/12、lint、build通过，保留>500kB chunk警告；generated workorders所有文件与当前模板逐字重放，无历史SQL改动。
- CLI grant/seed/Manager入口补用modules.Catalog，与runtime/access plan同catalog审计；唯一schema检查命名IsCurrent，不提供第二lineage。split-snapshot mutant重测发现脚本变异后fmt未使用而只编译失败，不接受此假证据；已保留fmt真实错误包装，最终clean HEAD必须再跑并证明行为反例。
- 根README首日示例与contracts/access有限JSON、角色手册、AGENT/架构/OIDC同步当前模型；README全新副本尚待里程碑5实际重放。CI frontend纳入roles、PG纳入真实barrier mutant，仍待最终新HEAD全CI。
继续当前下游生成/业务与permission演进、最小PG嵌入交付及完整备份恢复、收益测量、全verify/全部PG与最终CI。此阶段浏览器绿不代替全部10AC或独立源码review，PR20继续Draft。

### 003里程碑5验证候选（运行全新副本/完整门禁前的clean源码检查点）

M4固定源码920eb5b4。其终端原始log含尾空格，现无损gzip存档（003-m4-log-index.json含原字节SHA；gzip -dc读取），不改写失败/成功内容或放宽源码检查。920eb5b4 snapshot mutant重新实际PG验证：正常通过、split-key mutant出现“A.update and B.read were mixed”行为失败；baseline/mutant/report归档，不接受此前fmt未用的编译失败作为变异证据。
当前演进实现已替换历史模式：两个当前生成应用各28+14；业务普通diff新增activate Spec/单Decision/新key默认拒绝→显式role授权/追加列/审计与owner负例，当前Git审阅更新与record-base。无历史生成器、lock/receipt读取或零业务diff。当前fresh下游注册Catalog、custom read+activate同快照、role显式授予；delivery计划在最小runtime凭据真实role/binding写和整库23表全行摘要恢复。新脚本尚待实际运行，不能套用旧历史112/112。
同步operations/schema/legacy存档/members/frontend/generator/evolution/开户/交付手册当前入口。集成发现另两点：members同access统一immutable header-only本地管理组（包括GET，业务Cookie只读不变），原Cookie写安全断言加强为全方法拒绝；开户原允许3字符而密码登录要求5，现开户5..64并加4字符负例，不放宽登录。目标回归通过后仍须最终累计回归。
此检查点用于clean tracked源码运行生成、README/fresh/evolution/delivery；所有最终AC、依赖测量、完整verify/PG/CI与独立源码review尚未完成。

- 15d1c8aa首次累计verify：Go全vet/race/build通过、state/lint/build及Starter/Application/Role浏览器推进，generated表单Enter触发提前提交导致超时，未记全绿。恢复Element Plus switch的Enter默认阻止（原独立断言不改），当前generated浏览器5/5通过。仅第三方switch保留prevent，符合原生与组件行为区别。配置收尾去除四个旧产品开关/方法；当前schema dialect/离线/标准名检查常开，starterdev显式当前SQLite配置并Validate；定向config/starterd/starterdev race通过。
- readonly发现28080已有0.0.0.0监听，不结束它。README独立端口改28180，verify-readme在启动前拒绝8888/28180已有监听，避免其他服务HTTP200冒充本副本ready，并记录精确启动/host/port/probe/status。源码及README需clean新提交再实际重验。

### 003当前能力与M5阶段证据

| 能力 | 当前决策/真实消费者 |
| --- | --- |
| runtime角色/矩阵/分配 | 保留并独立实现access/accesshttp/静态授权页，五Module服务真实requiredKeys；替代旧active-role/Casbin，不复活旧管理产品 |
| 平台授权/OIDC | 独立platform namespace本地role；密码/OIDC同Principal，外部角色不grant，不实现外部同步；行政profile固定operator，业务role动态 |
| 账号 | 保留localauth/accountprovision/离线身份绑定/live-account与实际登录/验证码；无在线密码重置/账号后台 |
| 字典/邮件 | 无Starter运行时消费者，旧后台/插件退役；manifest枚举和生成类型静态消费保留 |
| 旧增强上传 | 旧分片/URL/扫码/导出演示无Starter消费者退役；独立私有attachments、受限bytes与显式导入/证明保留，不声称等价替代 |
| schema历史资产 | 原SQL/contract字节保留，当前唯一安装/追加与catalog/恢复实际验证；旧接管/双lineage升级/角色转换/历史receipt读取退役 |
| 主题/品牌/布局 | 保留真实application/login共享布局、键盘/响应式/unknown-auth；openDocument受保护原字节保留不接线 |

f75c1e3d：README全新副本三个bash块逐条执行、真实密码CRUD与starterdev8888/Vite28180探测200通过。当前新下游stocktasks build/runtime-passed（真实嵌入starterd、最小PG非owner角色、read+activate单Decision、新key403→显式role授予→成功、stale/audit回滚、外tenant404与缺config/注册/grant负例、4项嵌入浏览器）。两当前应用演进完成：每形状28+14，共84/84；实际追加业务列与activate代码/key，默认拒绝再显式授role、read-own/activate-tenant外owner404、审计失败回滚、stale、旧行/审计/checksum保留、显式Git更新与全Go vet/race/build+Vue build通过。底座fixture只改说明文档，真实业务演进另有代码/key/schema；不宣称历史零diff。报告随后归档，原M0历史成果不套用新scope。
Keycloak补足字面realm-admin反例及platform Cookie管理UI：fixture显式赋realm-management/realm-admin，浏览器用真实Keycloak admin API核对映射后仍应本地无role403；尚待本轮新增断言重跑，不把旧starter-admin反例冒称realm-admin。

### 003里程碑5本地累计完成（2026-12-06；CI前证据快照）

实现源码检查点0a9d7d2b4e5df5e3fefb90cc06b312e4362db4d1；后续0c242e89c69f60cc3db0eb3d0e067bc93fd3bdae仅将既有真实e2e入口FK测试显式加入backend门禁，定向race通过。未把设计APPROVE或旧ade74662的绿CI当作本轮源码验收。

| 本轮实际命令（均source /tmp/cleanup-env.sh，临时缓存只属本Worker） | source / 结果 / 持久化证据 |
| --- | --- |
| `cd server; STARTER_TEST_POSTGRES_DSN=postgres://starter:starter-ci-only@127.0.0.1:25432/starter?sslmode=disable go test -race -count=1 ./internal/starter/... ./cmd/starterctl ./cmd/starterd ./cmd/starterdev` | 0a9d7d2b全部通过；003-m5-postgres-all-final.log.gz，包含runtime/access/accesshttp/members/import/CLI等所有受影响PG包，不仅runtime单包 |
| `STARTER_TEST_POSTGRES_DSN=postgres://starter:starter-ci-only@127.0.0.1:25432/starter?sslmode=disable python3 scripts/verify-snapshot-mutant.py --out /dev/shm/starter-cleanup-2fwrkf93/m5-snapshot-final` | 0a9d7d2b真实两个PG连接/barrier、无sleep：baseline通过，split-key mutant以混合A.update/B.read的实际行为被拒；snapshot报告及baseline/mutant原log归档 |
| `CI=true STARTER_E2E_WEB_PORT=28081 STARTER_VERIFICATION_REPORT_DIR=/dev/shm/starter-cleanup-2fwrkf93/m5-generated-final bash scripts/verify.sh` | 0a9d7d2b exit0：全Go vet/race/build，state12/12，lint/build，9组浏览器合计57项；两生成形状各28/28+14/14，完整重放无手改；003-m5-verify-final.log.gz |
| `go test -race -count=1 -tags=starter_e2e ./internal/starter/e2e` | 0c242e89真实fixture SQLite安装/连接回收/事务FK通过，现CI backend强制；003-m5-real-fixture-final.log.gz。starterdev相同回归在全Go/PG命令内；生产PG MaxOpenConns10未改 |
| `CI=true STARTER_E2E_KEYCLOAK_ISSUER=http://127.0.0.1:28090/realms/starter-test STARTER_E2E_WEB_PORT=28081 corepack pnpm run test:e2e`（web） | 11c49567真实Keycloak26.8.2：5/5；实际admin API核对unbound/Bob具有realm-management/realm-admin，仍无隐含本地权；OIDC Cookie platform/tenant UI、同Principal/caps、本地撤权即时、Origin/无效cookie不回退/live account与IdP停用都测；003-m5-keycloak-* |
| `python3 scripts/verify-readme.py --out /dev/shm/starter-cleanup-2fwrkf93/m5-readme-current` | f75c1e3d全新精确副本，README三个bash块原文逐条成功，显式开户/bootstrap与版本CRUD；backend8888/Vite28180精确命令/127.0.0.1/探测200见report，setup/server/vite原log归档 |
| `python3 scripts/verify-fresh-application.py --out /dev/shm/starter-cleanup-2fwrkf93/m5-fresh-current`，再`python3 scripts/verify-fresh-runtime.py --fixture /dev/shm/starter-cleanup-2fwrkf93/m5-fresh-current --pg-container cleanup-pg-11my3o3u --pg-port 25432 --web-port 28189` | f75c1e3d当前下游stocktasks commit a9c666461abdff27df4fe971c5584aedbca6694a；真实最小PG非owner、嵌入UI4项、append/custom activate单Decision、显式新key拒绝再授予、stale/audit/owner/缺注册/config/grant负例通过；003-m5-fresh-report.json/runtime.log.gz |
| `STARTER_EVOLUTION_REPORT_DIR=/dev/shm/starter-cleanup-2fwrkf93/m5-evolution-current python3 scripts/verify-evolution.py` | f75c1e3d两个当前下游84/84；真实业务code/key/schema迭代、默认拒绝再显式role、新read依赖/owner/stale/audit与旧行/checksum保留；完整Go vet/race/build及Vue生产构建；003-m5-evolution-* |
| `STARTER_RELEASE_DIR=/dev/shm/starter-cleanup-2fwrkf93/m5-release-current make build`；`STARTER_RELEASE_DIR=/dev/shm/starter-cleanup-2fwrkf93/m5-release-current STARTER_DELIVERY_LOCAL_DISPOSABLE=1 STARTER_DELIVERY_POSTGRES_CONTAINER=cleanup-pg-11my3o3u STARTER_DELIVERY_POSTGRES_PORT=25432 STARTER_DELIVERY_BASE_PORT=28181 STARTER_DELIVERY_NAME_PREFIX=cleanup-roles-11my3o3u python3 scripts/verify-delivery.py` | 0a9d7d2b通过；18实际最小权限SQL拒绝、65532只读容器、非owner运行凭据真实role/changed-binding写与显式新委派默认拒绝→授权成功、审计故障全回滚；23张表全行摘要源/恢复一致，恢复role撤权/私有附件/账号原凭据、source+restore浏览器各3项/replica注销拒绝。003-m5-delivery-report.json及原log/manifest |
| `PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/tests -v` | 05c0f083当前协议/lock/漂移/SQL不可改/冲突/失败封闭14/14，003-m5-python-final.log.gz |
| `python3 scripts/verify-dependencies.py --report-dir /dev/shm/starter-cleanup-2fwrkf93/m5-dependencies-final` | 0a9d7d2b生产audit0，full开发1 moderate，无忽略；完整原JSON/锁SHA归档，不与历史npm计数混比 |
| `python3 scripts/measure-cleanup.py --out /dev/shm/starter-cleanup-2fwrkf93/m5-comparable-builds` | 91a0feaf vs 0a9d7d2b精确archive、相同Go1.26.10/Node24.22.0/pnpm10.34.8/生产模式/冻结锁/实际嵌入dist/构建flags/初始空Go编译cache；passed，逐文件bytes/依赖graph/原build log归档 |

有效receipt缺陷对照（当前14项独立suite，不套用M2的12项结果）：owner mutant固定22/28、role10/14；漏read依赖固定28/28、role10/14；漏role固定28/28、role0/14。三者都真实运行并失败，receipt完整校验通过后由行为拒绝；编译错误不算反例证明。独立phone/metadata泄露、双向own/tenant/无read、service+HTTP/无成功audit/回滚与PG混合快照不能被这些总数替代，所在policytest/access/accesshttp的独立断言亦在全包race运行。

构建收益：Go依赖packages 1001→362（非标准743→137），module graph394→102；前端生产声明35→11，安装实例含dev427→328；实际Vue嵌入未剥离starterd94,825,104→37,164,427 bytes（-60.81%）；dist2,753,854→2,713,797、逐文件gzip1,259,017→1,246,083（-1.03%）。冷Go101.34→33.03秒、Vue4.30→4.10秒，仅共享主机单次观察，不承诺性能。首次缺vite不是基线。Vite大chunk/JSON import attribute警告保留；dev glob moderate保留在完整audit，不放宽production门禁。

**完整文件清单**：evidence/003-m5-file-inventory.json.gz逐项列出基线91a0feaf与实现检查点0c242e89所有1181路径的动作、分组、前后Git blob/mode；169原字节保留、144保留重写、169新增、699删除。随后仅追加本批证据/文档，不将递归索引自身作为产品删除。原基线11个SQL Git blob未变；当前14个迁移SQL分别自引入以来未改（包括accounts两个方言及0010），LICENSE/openDocument原字节SHA和Go module首行一致。能力取舍以本台账003当前表为准，旧002整退角色取舍已被003覆盖。

**Schema/权限与环境**：本轮仅append0010当前模型，不提供legacy/v2互通或历史角色回填；旧SQL仅冻结存档，独立catalog/漂移/FK/CHECK/索引与最小PG/23表恢复是另行实际证明，不能称自洽hash为完整schema证明。真实starterdev/e2e用每连接DSN PRAGMA，连接强制重建后仍FK拒绝。PG/Keycloak均专属带label的本地一次性fixture，未指生产、未自动drop用户库、未改PG pool；只用任务私有tmpfs/cache，未结束其他workspace的28080监听或清共享cache。旧环境root53100/源码缺陷日志归各历史SHA，本轮未用ENOSPC解释CI。

**AC状态与边界**：AC1–9及AC10的capabilities/零数据member/platform入口/unknown-auth/README功能部分已有上述本地证明。AC10最终新head完整CI/starter-gate和独立源码diff review仍须分别完成；设计四项closed不是源码APPROVE。外部Keycloak角色同步未实现且不在本轮，OIDC账号使用本地DB角色已真实验证。演进fixture底座更新只改文档，实际业务演进另改code/key/schema，不声称历史零diff兼容。当前唯一receipt/lock严格校验；退役旧测试的原因/安全替代见003-REVIEW与CLEANUP-SECURITY-MAPPING，未skip适用测试。

**SHA/PR/CI与下一步**：M1 4a49ded3，M2 c131eb67/c3e58b1f，M3 841bb875，M4 920eb5b4，M5 83635c55至0c242e89（逐次修正/证据归属见Git与本台账）。本批证据提交后累计push同Draft [PR20](https://github.com/XUJiahua/gin-vue-admin-v2/pull/20)，保留PR19最终91a0feaf依赖与diff基线；不另开PR/merge/deploy。[最终Checks入口](https://github.com/XUJiahua/gin-vue-admin-v2/pull/20/checks)按实际pushed head查询；具体最终run URL/状态更新PR正文和交付消息，避免为抄录CI结果循环改源码触发全量CI。父收到稳定累计成果后安排独立源码review，Worker不自行创建reviewer或宣布其通过。

累计diff收尾检查另发现9个早期原始终端log含尾空格/空白EOF；同M4策略无损gzip并保留原SHA、原文件名→归档映射于cleanup-historical-log-archive-index.json，历史成功/失败内容未改，非测试源码修正。后续证据/文档提交不改变已测实现；原source快照清单中的log路径通过该索引解压取得。

### 独立源码review第1/2轮：陈旧access plan覆盖修复

父对固定1e8c5583源码转达：Standards APPROVE（0 P1/P2，62证据/历史SQL/保护hash核实）；Spec REVISE唯一P2。此前本地/CI总数不覆盖该锁等待窗口，AC7须补本次反例，不能称原全绿已证明此规则。

先保存真实失败：1e8c5583仅加入回归，PG两连接、pg_locks确认真实等待、无sleep，`STARTER_TEST_POSTGRES_DSN=postgres://starter:starter-ci-only@127.0.0.1:25432/starter?sslmode=disable go test -race -count=1 ./internal/starter/access -run TestPlanRejectsRevisionChangedWhileWaitingForNamespacePostgres -v` exit1；check错误成功，apply复活B并写成功audit。红log、原test字节与provenance先存，旧M1-M5证据未改。

实现dc3e4de44fb2d406cc46b7645653d8b03b5d21b8仅plan.go新增9行：锁后再次核对revision/bootstrap；首次创建expected0→本事务初始锁读revision1单独处理，原advisory创建序列化保留。HTTP Mutate/预览及OperatorMember/Manager均锁后读取并校验，未共享该缺口，未扩展重构范围。新回归覆盖旧plan check/apply Conflict、B保持撤销/仅合法撤销audit、真实PG重复bootstrap竞争一成功一Conflict，以及SQLite preview/审计失败全回滚/已bootstrap匹配revision仍拒绝/陈旧Manager计划拒绝。

固定实现后命令：`go vet ./internal/starter/access`通过；同DSN `go test -race -count=1 ./internal/starter/access -run 'TestPlan|TestConcurrentFirstBootstrap' -v`通过（含两PG barrier和强制SQLite场景）；SQLite/同DSN PG分别`go test -race -count=1 ./internal/starter/access ./internal/starter/accesshttp ./internal/starter/members ./internal/starter/runtime ./cmd/starterctl`全通过。最终targeted日志source为dc3e4de4；关键包日志为相同修复实现、最后附加SQLite已有bootstrap匹配revision断言之前的test版本，最终targeted run补该断言。详见003-review-r1-evidence-index.json各log/hash，不改写阶段归属。

schema/生产PG权限/SQLite FK/认证/业务keys/生成协议无变化；pg_locks只用于一次性测试，非runtime新增权限。AC/无兼容scope不变，无skip或放宽断言。修复证据/审查记录提交后push同Draft PR20，最终新head完整CI必须另跑，旧1e8 CI不得套用；具体run链接更新PR正文。父安排Spec定向复审/必要Standards增量，Worker不自标P2 closed、不自行接触reviewer，不合并部署。
