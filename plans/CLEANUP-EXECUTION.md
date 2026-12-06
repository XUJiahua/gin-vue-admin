# Starter 独立化清理执行契约

状态：**角色部分已暂停，scope/AC待修订**。2026-12-06最新用户steering优先于下文旧契约。

最新要求：开发定义稳定业务permission key与tenant/owner硬边界；运行时可配置角色-权限、用户-角色，委派范围/tenant归属/最大可授予权限须显式限制。
同时考虑OIDC/Keycloak统一本地Principal后的平台授权；外部roles不自动可信、不推导membership/manager。
暂停角色管理、用户角色关系、角色权限及相关CLI/schema进一步退役；不自行恢复整套旧产品或先行实现RBAC。
AC2/4/6/7及角色相关provisioning/路由不注册断言须重新审阅；本地/CI绿色仅证明旧scope快照，不能作为最新角色目标完成证据。
只读影响与建议顺序见CLEANUP-ROLE-IMPACT.md，恢复基线仍是91a0feaf。独立CI排障/非角色清理可继续。

以下为此前已授权实施的历史执行契约，角色退役结论不再作为当前授权：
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
