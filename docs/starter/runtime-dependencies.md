# 依赖整改与旧在线工具退役

## 当前包管理器

当前交付统一固定 pnpm 10.34.8 与 pnpm-lock.yaml；CI/构建采用 frozen 安装。
`scripts/verify-dependencies.py` 执行 `pnpm audit --prod --json` 和完整 `pnpm audit --json`，
保存原始报告及 v2 摘要中的管理器/锁 SHA，生产 high/critical 或 registry/格式异常仍拒绝通过，无例外名单。
pnpm 的 advisory/路径计数与历史 npm 的包漏洞计数口径不同，不能用数字变化宣称漏洞增减；须审查实际 advisory 和路径。
`web/pnpm-workspace.yaml` 仅允许 esbuild 与 vue-demi 的依赖安装脚本；不是漏洞忽略名单。
生产仅支持专用 starterd 发布脚本：真实前端 dist 嵌入 Go 二进制。独立 Nginx 前端、旧二合一镜像和旧 Compose/Kubernetes 模板已退役。

选择背景：Starter 先前建立 npm 锁和 CI 后未统一 legacy Docker，接手审查发现后，
用户明确选择 pnpm。迁移范围与验收见 [pnpm-task.md](pnpm-task.md)。
采用官方 [import](https://pnpm.io/10.x/cli/import) 与 [frozen install](https://pnpm.io/10.x/cli/install)；
审计格式依据 [pnpm 10 audit](https://pnpm.io/10.x/cli/audit)。
导入检查确认全部 466 个唯一包版本及 integrity 保持一致；@popperjs/core 原本就是 @sxzz/popperjs-es 的 alias，
新锁只是明确真实包名。初始审计 high/critical 均为0，生产/完整树 moderate 分别为3/4；
见 [迁移快照](evidence/pnpm-migration-2026-12-05.json)，后续发布仍须重跑审计。

以上改动已随 [PR #16](https://github.com/XUJiahua/gin-vue-admin-v2/pull/16) 集成 main。
运行时基线 `12779c4e` 的 [main CI](https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47526107640)
14/14 通过，包含 dependencies、delivery 和两应用升级演练；当前主线无需再集成历史阶段分支。

## 历史 npm 整改证据

以下为 d358e38b 及此前阶段的 npm 运行快照，保留命令、计数和原始制品，不作为当前 pnpm audit 结果。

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
该历史整改未涉及 schema、账户、tenant 权限或真实部署；相关阶段现已集成，历史命令与计数保留作证据。
