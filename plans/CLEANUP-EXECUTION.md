# Starter独立化：当前执行契约（003已批准实施版）

状态：**已交付：PR #20 已于2026-12-06合并；main基线 b1fe4e6f28c833450c38dcab9b7f9512b0cf4eaa 的实际CI 14/14成功。**
[当前交接](../docs/starter/handoff.md)记录最新能力、证据边界与待办；[main CI](https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47656515587)是该基线的运行结果。
以下scope/排除与AC保留原实施契约；其中“不合并/部署”等约束描述当时任务授权，不能据此推断PR20仍待审或待合并。真实部署仍未执行。
用户已明确代码未投入使用，无需兼容。
[003单一RBAC设计](003-starter-roles-and-oidc.md)是已批准的当前实施契约；[003-REVIEW](003-REVIEW.md)记录原设计REVISE及逐项处置。
7c85ed30复杂版已被替代，不再作为实施要求；002留历史。PR20已合并，不再处于Draft。
基线仍PR19最终91a0feaf7b27d1903191d465f8c974183c8aa792，不改PR19原分支/worktree。

## 当前scope/排除与首日路径

单一最终RBAC：静态导航中的动态业务role CRUD/矩阵/用户分配；开发固定permission keys与服务检查点。
五模块/生成器/README全部执行新RBAC。逐key范围并集再交membership上限；复合keys一次SQL一致快照求交，不跨动作/模块放大。
platform/tenant隔离，无默认superadmin/active-role；tenant-owner硬边界和独立Manager不变。
operator创建固定行政role/profile，HTTP不能编辑行政权限/profile，仅在有限keys/range/tenant/行政UUID内委派；普通role动态CRUD实际影响业务。
本地/OIDC统一Principal和本地DB角色，新管理group真实Cookie/Origin/introspection/live-account、不回退验证。
首日：空库install → 精确账号/绑定计划 → 一组access-check/apply显式bootstrap（行政/业务/成员/Manager分开列明）→ 静态管理UI。
正常成员流程：先开户，合格Manager首次create或re-enable member时不要求目标写前enabled；目标live唯一账号、精确tenant及post-image ceiling/新增有效权限另查，角色须显式当前generation绑定。离职dormant holder不锁死共享role编辑。
后续自升业务权须第二合格管理员审批；Manager授新/验证/撤旧；单管理员限制明确，不增加HTTP兜底。

排除并删除复杂版承诺：membership-v1/三模式/资格snapshot/adopt/激活、旧role导入/manager-only适配、legacy/v2互通/数据回填、
旧Module零diff、历史receipt/lock兼容读取/冻结verifier和历史版本调度。一次性测试DB/fixture可明确重建；不能自动drop。
外部Keycloak role同步非本轮；不恢复global旧产品、动态菜单、角色切换或完整IAM。
禁止改历史SQL字节/checksum、生产操作、删必要版权品牌、替换Go module/Vue栈、skip适用安全断言换绿、合并main/部署。

## 当前权限矩阵/数据依赖

| Actor/动作 | 必须满足 |
| --- | --- |
| anonymous/invalid Cookie | 拒绝且不回退JWT |
| list/get/download | module.read × 有效membership.read；tenant/owner先于分页 |
| create/upload | module.create(own) × membership.write；只自身新记录，无冲突对象泄露 |
| update/delete/rename/自定义mutation | 一次AuthorizeAll(read + 对应mutation)的交集 × 独立read/write上限；查行/写均同一Decision |
| tenant管理actor | 写前enabled member（可零数据）+管理keys+固定profile，全部changed项在单profile内 |
| platform管理 | 仅platform keys/profile，不推导tenant/owner/Manager |
| members管理actor | 写前enabled member+members.read/manage+独立Manager；写再查ceiling/共享scope放大；不是对目标写前member资格的要求 |
| operator | 离线明确计划/精确SHA/锁/版本/审计；HTTP不能冒充 |

role变更检查该完整role+全部holders；dormant holder参与raw潜在权限/自提升报告，但不因缺失/停用membership或旧generation本身阻塞合法编辑，旧绑定不激活。binding hash防丢更新，授权仅检查changed bindings，未改混合来源项保留。
目标资格按操作分时点：新增/启用tenant binding须live唯一账号+enabled member+当前generation；member create/re-enable须live账号+精确tenant+post-image ceiling/新增E(p)，不要求写前enabled，重启用不改旧binding generation；撤销可处理disabled账号/停用member但仍校验原授权/版本/最后管理员。具体表见003§3。
禁止给自己新增/重新启用binding及共享role/成员变更间接升权；最后管理员统一live唯一账号、当前generation/keys/完整委派，Manager另查；CLI/HTTP锁后重读。

## 当前schema与格式

实施阶段：一个当前安装manifest/ledger，已append-only新增0010_access_roles；历史SQL原字节未改。
不自动legacy接管/分派/回填。历史SQL原位保留但不是产品入口，不改字节/checksum，不自动drop旧表。
新增Namespace bootstrap布尔/role/permission/binding/固定operator profile/audit detail；membership仅enabled+generation撤权机制，不同时批量禁用binding。
唯一当前生成策略/receipt/base-lock完整校验，无旧版本读取；文件数量不是安全不变量。
同步最小PG grants/readiness、当前catalog/漂移、备份恢复；不要求legacy/v2升级互通。

## 当前编号AC（对应003第8节）

1. 首日空库/账号/bootstrap/静态业务角色CRUD矩阵分配可执行；行政与业务分离、单/双管理员正常流程明确，无兼容模式。
2. 五模块/生成/自定义命令服务和HTTP实际检查keys，原28安全断言保留并重建角色fixture，tenant/owner/输入边界不削弱。
3. 逐key范围无交叉放大，AuthorizeAll一致快照；PG双连接barrier混合状态反例与SQLite/服务直调/HTTP无foreign副作用。
4. CRUD逐动作read依赖、无read/own-tenant反向组合、phone/metadata无泄露、拒绝无成功审计/审计失败回滚；漏read/漏role/owner mutants拒绝。
5. 有限独立委派；行政role HTTP不可改，超key/range/tenant/行政UUID、自绑定/共享role或membership间接升权拒绝，普通role不产生Manager。
6. role完整影响检查，binding仅changed项；混合来源保留/合法增删、越界变更拒绝、stale hash409与batch单profile覆盖通过。service+HTTP首次create member、re-enable不活旧绑定、含dormant holder角色合法编辑；超ceiling/跨tenant/self-raise拒绝、stale409与审计全回滚。
7. generation防复活，所有CLI/HTTP锁后重读，last-admin并发/Manager交接/版本与预览竞争/审计失败无半成功。
8. 密码/OIDC同本地权，真实OIDC角色管理/撤权，Origin/invalid Cookie/no fallback/live账号/IdP故障/external-only与realm-admin负例通过。
9. 单一当前schema/格式，历史字节/新PG与SQLite独立catalog/漂移/最小grants/恢复、当前生成下游真实迭代与显式新key检查通过。
10. capabilities/context最终动作投影、零数据member/platform入口/fingerprint与原UI安全体验保持；README全新副本、新head完整CI/starter-gate和独立diff review完成。

## 验证与交付

具体命令按003第8节：verify.sh、临时PG全部受影响包race、Role/OIDC真实浏览器、28+新负例与mutants、README/fresh/delivery/当前evolution、依赖测量。
当前Role suites、真实PG barrier和有效receipt mutants均已实施并运行；按source SHA记录的命令/结果见CLEANUP-LEDGER及evidence/003-m5-evidence-index.json。旧兼容测试退役原因及有效安全断言替代逐项见003-REVIEW。
P1-1/P1-2/P2-3/P2-4均在设计层closed，接替Reviewer e843e0da对7809df56 APPROVE；现执行五里程碑，最终源码/运行证据仍待独立review。
父决定当前worktree/分支累计同一个Draft PR20，不另开叠加PR或workspace，不合并；旧ade74662绿CI与历史本地证据仅归对应旧scope/source SHA。

---

## 历史：002/PR20 cleanup执行契约（角色整体退役授权已被新steering覆盖）

基线：worktree 从 origin/main 创建，快进纳入 PR19 head 91a0feaf7b27d1903191d465f8c974183c8aa792；不修改原PR19分支。最终PR明确此依赖，不合并main。

## 范围与排除
按002方案四批收敛唯一Starter：文档→前端→后端runtime/auth→新库schema与依赖。002是调查快照，以下用户确认的边界优先。
删除旧动态菜单配置后台/导航/平台角色切换、旧在线生成器及其插件/MCP、纯演示页面、宣传和过时文档。提取共享布局、主题、认证、开户和运行能力后再删除旧依赖闭包。
账号管理、字典、邮件、上传增强逐项列保留/提取/退役证据；有明确Starter消费者的能力保留，无消费者且仅旧产品使用可退役，不能靠目录名称判断。无需新增这些能力的替代管理界面。保留当前五个Starter模块、离线工具与生成验收。
排除：合并main、真实环境部署、生产数据库操作、自动删除已有数据、历史迁移/校验和修改、框架与Go module替换、删除必要版权/署名/品牌。不因清理削弱授权、审计、OIDC与验证门禁。

## 权限矩阵
未认证仅允许显式登录/验证码/OIDC/健康/静态资源；已认证无membership无业务数据权限；read own/tenant只读相应范围；write独立检查范围且不可伪造tenant/owner；manager仅独立委派租户成员管理、不隐含业务权限；operator仅离线开户/授权/迁移/导入，不能HTTP暴露。旧平台角色不转换为tenant权限。所有检查使用live enabled account与数据库授权。

## Schema影响
前三批不做DDL。第四批新安装最小schema必须通过独立版本/lineage和追加式契约实现，历史SQL字节、checksum、账本和显式接管证明保留；已有库不自动drop，不伪造迁移成功。开户/导入/恢复/最小PG运行权限保持验证。

## 编号验收
1. 根README可在全新副本逐行完成本地启动、显式开户授权及项目操作；无旧平台启动说明。
2. 一个主应用、一套静态导航；旧菜单/角色切换/管理页面/动态扫描不进入构建，保留品牌、主题、响应式和键盘导航。
3. 登录/退出/未知认证恢复/OIDC不回退、live账号检查和租户切换迟到响应回归通过。
4. starterd及开发入口脱离旧initialize/global/service/router/api/plugin闭包；旧管理/生成/MCP入口退役，必要runtime/auth提取保留。
5. 五模块、生成模板、固定独立验收、真实下游安装及嵌入生产UI仍可用；不删除或跳过适用测试换绿。
6. 历史升级fixture仍可验证；旧库账本与数据保留，新库仅要求当前必要schema；最小PG权限、备份恢复、显式导入通过。
7. 删除清单同时消除引用、依赖、配置、脚本与文档入口；保留项有实际消费者或不可变历史依据。
8. 有构建前后依赖/资源/包体测量，不先宣称收益；完整CI与starter-gate通过，独立Reviewer检查累计diff。

## 验证命令与交付
bash scripts/verify.sh；使用临时本地PG设置STARTER_TEST_POSTGRES_DSN运行相关go test -race；pnpm状态/应用浏览器测试、lint/build；仓库Keycloak、generated、fresh downstream、delivery、evolution和依赖门禁按最终入口运行。删除旧命令时提供等价新命令和断言对应关系，不移除仍有效安全断言。
Worker先完善分批文件/命令与能力决策表，记录基线测量，按里程碑提交；最终累计Draft PR，报告SHA、CI、命令结果、未覆盖项和风险，供父协调独立review。不得仅交付文档或一批后自行终止。
