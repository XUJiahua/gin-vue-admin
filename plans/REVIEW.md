# 前端应用复用设计独立审查

日期：2026-12-06。Reviewer：subagent `/root/frontend_plan_review`。
方式：只读审查设计与基线源码；未实现、未运行测试。

## v1 结论：request changes，尚不可直接实施

原方案快照：[001-starter-frontend-application.v1.md](001-starter-frontend-application.v1.md)。以下行号指该快照。

| 编号 | 级别 | 独立发现与证据 | v2处置 |
| --- | --- | --- | --- |
| R1 | P1 | 151/169/180–185混用会话与租户generation，同凭据旧tenant迟到401可能被忽略；projects.vue93–100仅比较tenant不能防A→B→A | 拆sessionEpoch/viewEpoch/requestSeq；明确同session401跨tenant有效、旧session副作用无效；AC07 |
| R2 | P1 | 162–169未隔离既有拦截器；utils/request.js167–169直接写new-token，204–214回调清凭据跳转，182–188可能弹错且resolve业务失败 | 独占响应实例共享凭据Interface；所有相关登录/会话/退出请求纳入epoch控制；AC08 |
| R3 | P1 | 175–189等未定义URL/query/history/标签的原子提交，tabs/index.vue213–235先splice再等待跳转；取消后可能不一致 | 单一proposed→dirty→router确认→commit入口，拒绝不修改tenant/tabs/storage；AC11 |
| R4 | P2 | 39/61/66–86/268/312等把无人使用的旧工作台与布局兼容提升为前置；实际耦合集中在菜单来源、用户动作、首页 | 取消永久双adapter/全量旧布局前置；一个应用导航；旧链只暂留清单、后端权限不混用 |
| R5 | P2 | 13/218–224等“必要配置”不够明确；config/starter.go88–91，cmd/starterd/config.go83，runtime-grants.sql18/22，starter-app.py19都有真实安装点 | 枚举必要安装点与diff，PR1即用真实starterd+最小PG证明 |
| R6 | P2 | 212/239/270等强制PageContainer并固定七文件；generator45–76不生成模块descriptor，verifier292–306仅isolatedHTTP harness | 页面容器为默认；descriptor明确生成第8文件，bundle/gen v2，CRUD输入v1领域28项保持；UI安装独立验收 |

Reviewer建议保留：一个应用导航、服务器确认身份、业务/平台独立授权、本地静态页面、独立读写/manager能力、写不重放、请求代数、精确HTTP分类。
建议缩小：全局tenant为本标签默认、无缓存仅业务视图首版、技术scope不强制展示、PageContainer默认可替换。
建议删除：旧链长期兼容目标、全量旧布局复刻前置、按组件名字判断页面合规。

## v2 定向复审

当前方案：[001-starter-frontend-application.md](001-starter-frontend-application.md)。
独立Reviewer已完成v2定向复审：**Ready，可进入实施；六项主要问题均已实质处置，无新的P1阻塞。** 审查对象为最后三项文字补充前的289行v2。

Reviewer最后提出的三项P2建议已补入当前文档：

1. sessionEpoch无法阻止浏览器自动应用Set-Cookie。补同窗口login/logout/换账号串行、延迟logout测试，以及跨窗口Cookie竞争的明确限制；不改OIDC协议。
2. 生成CRUD descriptor默认entry明确any(dataReadable,dataCreatable)，自定义需要读取的业务可要求dataReadable。
3. AC20“无schema”限定为公共底座不新增业务schema、不改历史迁移；验证模块允许显式追加migration/grant。

未为这些定向文字补充再开启无限审查轮次。设计Ready不代表实现通过或零风险；实际风险重点是认证副作用、原子导航、生成产物安装与最小数据库权限。
本记录中的“处置”指设计文本修订，不代表实现修复、回归通过或方案已获实施授权。
