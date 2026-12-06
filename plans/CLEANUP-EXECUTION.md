# Starter独立化：当前修订执行契约（003）

状态：**设计待独立review；未授权提前写RBAC源码**。最新用户角色/OIDC steering优先。主设计为[003-starter-roles-and-oidc.md](003-starter-roles-and-oidc.md)，只读盘点见CLEANUP-ROLE-IMPACT.md。
2026-12-06。PR20保持Draft，不合并或宣告最终交付。恢复基线91a0feaf7b27d1903191d465f8c974183c8aa792不变。

## 当前scope与排除

必须交付运行时角色CRUD、逐permission矩阵、用户-角色分配和统一静态入口；真实五Module/生成Module使用服务端角色检查。
开发定义稳定permission keys/检查点，运行时同Namespace多角色允许项并集；逐key范围与membership硬上限相交，不能跨action/Module拼范围。
platform与tenant角色分开，委派资格独立并受key/range/目标tenant/行政角色白名单约束；禁止自我/间接提升和删光管理员。
保留manager独立grant；新增角色不推导membership或manager。默认本地DB角色为权威，密码/OIDC统一Principal后执行相同检查。
必须真实验证OIDC用户管理本地角色、Cookie/Origin/introspection/live-account及invalid-cookie不回退。

首版建议采用operator审阅的独立行政角色委派模板、runtime受限分配；具体规则按003经review确定。
Keycloak client-role同步不在本轮实现范围，只单列支持边界/来源冲突/撤销时效方案；不自动信任realm-admin/邮箱。
不恢复旧global整套管理产品、不在线菜单配置、不做active-role、角色继承/deny规则/完整IAM同步。
禁止生产操作、自动drop、改历史SQL/checksum、替换Go module/Vue栈、删必要版权品牌、skip测试换绿、合并main或部署。

## 当前权限矩阵

- 未认证/无效外Cookie：管理与业务拒绝；无效外Cookie不回退本地JWT。
- 普通tenant用户：live account + 有效membership + 对应角色key；逐key×scope且先tenant/owner后分页。
- 平台管理员：仅其platform keys/委派，不自动获得tenant/member-manager权力。
- tenant授权管理员：有效member + 管理key + 独立模板；校验所有holder影响、自我提升、版本、最后管理员。
- Manager：roles-v1还需members key和有效member；写入另查模板ceiling及共享membership放大影响，不由普通role产生。
- operator：只有离线精确SHA bootstrap/adopt/模板计划；原grant继续只改membership，不能HTTP冒充operator。

## 当前schema影响

设计阶段不执行新DDL。实施建议追加0011_access_roles，legacy/v2共同分派；保留所有旧表/历史SQL/ledger。
新增Namespace、role/permission/binding、operator-only委派模板、授权变更audit详情，membership追加enabled/generation。
旧tenant显式登记兼容资格；新tenant初始化后强制roles，旧role/Casbin/platform grant不自动转换；不复活authority_id作active-role指针。
须同步最小PG grants/readiness、恢复演练和两lineage证明；设计中的具体状态转换/前后权限预览见003。

## 当前编号AC（与003第12节一致）

1. 静态统一入口中的角色CRUD、矩阵、用户分配真实可用，无DB菜单/active-role。
2. 五Module及自定义命令的服务/HTTP实际检查角色，完整member无role仍拒绝。
3. 逐key范围合并无交叉放大，membership/tenant/owner始终硬上限。
4. platform/tenant隔离，跨tenant/同tenant他人/非member分配/伪造输入负例通过。
5. 委派不等于持有permission；无模板/超keys/range/tenant/行政白名单拒绝，普通role不产生Manager。
6. 自绑定/自身scope提升/共享role间接提升/共享membership放大拒绝；版本/影响预览冲突409。
7. 所有holder影响、停用/撤销、最后管理员并发与审计失败全回滚通过。
8. 旧tenant兼容、新tenant强制roles、显式adopt与manager-only零数据衔接通过；无旧平台权限自动转换。
9. 密码/OIDC同权，OIDC真实管理、CSRF/不回退/live账号/会话内本地撤权通过。
10. 新生成策略注册并使用keys；固定28项及独立Role suite、owner/跳过role mutants通过。
11. 两lineage追加迁移/历史字节/最小PG权限/备份恢复及恢复后授权行为通过。
12. README新副本明确bootstrap/角色步骤；fresh与历史/显式Role升级分开证明；新head完整starter-gate和独立review。

## 当前验证与交付顺序

先父协调独立设计review，再明确继续实施；不自行创建reviewer。
按003列出的实际命令运行verify.sh、PG全包race、roles与Role-OIDC浏览器、生成/缺陷对照、README/fresh/delivery/evolution及依赖门禁。
不存在的新Role suite命令是实施后验收要求，当前没有伪称运行。
建议PR20作为未合并基础，叠加角色实现Draft PR审阅；两者累计满足新scope前PR20不能独立先合并。
CI绿色ade74662和已完成本地验证仅记录旧scope/对应source SHA，不是本契约完成证明。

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
