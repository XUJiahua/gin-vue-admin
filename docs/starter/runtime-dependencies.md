# 依赖整改与旧在线工具退役

已将Axios 1.8.2精确升级至1.22.0；删除无应用import的npm/install/path、
无脚本/import引用的5个Vue CLI包及babel-plugin-import。项目继续使用Vite，Node脚本使用内置path。
用户明确选择移除旧在线表单设计器与动态Vue预览，故移除其执行/设计代码和
@form-create/designer、无独立引用的@form-create/element-ui、vue3-sfc-loader及传递链。
旧菜单组件路径保留静态退役说明；离线startergen/starterverify、业务模块和其他受开发边界保护的工具保留。

没有执行audit fix --force、降级依赖或主版本重构。当前audit计数：

| 范围 | 基线 | 当前 |
| --- | --- | --- |
| 生产依赖 | 43：7 high / 36 moderate | 14 moderate，high=0、critical=0 |
| 完整依赖树 | 65：2 critical / 14 high / 49 moderate | 18 moderate，high=0、critical=0 |

这些是npm包/传递告警条目，不是独立可利用漏洞数；不是“所有依赖问题已清零”的声明。
精确lock摘要、版本/删除项与中间剩余链见 evidence/npm-production-audit-2026-12-05.json。
剩余moderate包括旧图表/富文本等依赖，今后更新必须重新评估，当前不强行做无关主版本迁移。

`scripts/verify-dependencies.py --report-dir NEW_DIRECTORY` 同时保留production/full audit JSON，
生产存在任何high/critical、registry不可用或audit响应无效均失败；没有忽略清单或例外。
CI的dependencies job加入starter-gate。完整树moderate/dev计数持续呈现，不通过omit把它们冒充清零。

独立npm ci、Starter/退役页lint与production build验证兼容性；最终以完整CI为准。
两应用升级演练按各自package-lock独立npm ci，锁变化后重新安装，并记录前后SHA，
避免此处修复的当前依赖污染历史基线构建。CI显式传入当前PR完整head SHA，实际演练P3→当前底座，
包含本轮依赖更新与工具退役；不指定--target-commit时继续重放固定P3→P4样例。
本轮无schema、账户、tenant权限或真实部署变更；PR仍需review后按链条顺序合并。
