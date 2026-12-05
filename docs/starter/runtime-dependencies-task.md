# 运行依赖安全收敛

在P0–P5完成后，收尾audit发现上游生产依赖树43项（7 high/36 moderate），完整树原记录65项。
范围：对照实际import去除未使用npm应用依赖；修复可兼容升级的生产high链（Axios/表单编辑器等），
追加可重放依赖gate及对比证据。不运行audit fix --force、不强制跨主版本重构旧管理UI、不将隐藏路由视为消除告警。

| AC | 验收 |
| --- | --- |
| DEP-01 | 使用当前npm audit JSON保留前后计数和依赖路径；不以omit/allowlist隐藏生产high |
| DEP-02 | 未使用依赖删除有import证据；依赖锁文件可npm ci重放，记录版本/变更边界 |
| DEP-03 | 生产high/critical清零或明确记录无兼容修复的真实阻塞；不自动降级到旧主版本 |
| DEP-04 | Starter lint/build、原八组浏览器、production只读容器恢复演练、两应用升级等原gate保持全绿 |
| DEP-05 | 固定production audit gate加入starter-gate，报告保留；moderate/dev历史告警不冒充全部清零 |

权限：只改当前worktree的前端依赖/CI/必要兼容适配，不改账户/tenant/DBschema与生产数据，不部署/merge。
Schema无变化。验证：npm ci、npm audit --omit=dev --audit-level=high、npm run lint:starter/build、完整CI。

兼容修复当前结果：Axios 1.8.2→1.22.0；确认无应用import后删除npm/install/path依赖（Node内置path继续可用）。
生产audit从43（7 high/36 moderate）降到24（4 high/20 moderate），详见evidence/npm-production-audit-2026-12-05.json。
尚未完成DEP-03清零及DEP-05全量high门禁：剩余旧WangEditor组件链与vue3-sfc-loader的PostCSS7链，
直接parent最新版仍有依赖。npm建议的0.9.1是降级且涉及Vue2/3加载能力，不自动接受。
已向用户询问是否移除旧在线设计器/动态预览，或另做替代；决定前不强行删除旧功能、不添加伪全绿audit门禁。

另确认Vue CLI 5个包和babel-plugin-import无脚本/import使用（项目已用Vite，babel.config为空），
移除陈旧开发工具依赖链。升级演练改为每个应用按自己的锁独立npm ci，防止当前依赖升级污染历史基线构建。

用户已明确授权：移除两项旧在线工具，保留离线生成器与业务模块。
实现：保留原菜单组件路径作为静态退役说明，移除执行/设计代码与对应依赖（含无独立引用的form-create/element-ui）；
不移除离线startergen/starterverify或原受开发边界保护的其他工具。加入无例外的生产high/critical audit门禁，完整树moderate继续报告。

最终本地audit：生产14 moderate，high=0/critical=0；完整18 moderate，high=0/critical=0（基线65含14 high/2 critical）。DEP-03本地已满足；DEP-05无例外门禁已接入dependencies/starter-gate，等待完整CI。

为验证本轮依赖升级真实传播，evolution CI显式传当前PR完整head SHA，运行P3→当前底座；默认固定P3→P4演练保留。两个应用按自身旧/新锁分别npm ci，升级报告记录完整target SHA与锁摘要。
