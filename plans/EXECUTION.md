# Starter 前端应用实施任务

用户于2026-12-06明确要求开始实施已独立review的v2方案。实施worktree从origin/main12779c4e分支，设计SHA256 e7aa4cb9d48a7035995c05d4369b7d192eae3a863276217d51848bf38150de97。

范围/排除/权限矩阵/schema/20项AC与验证命令以001-starter-frontend-application.md为具体契约。只允许计划列出的前端、Starter HTTP装配/config、生成/验收/CI脚本和相应测试/文档。公共底座不新增业务schema；测试/下游可追加显式migration/grant，历史migration和旧实验不改。

执行拆分（用户此前要求避免逐阶段重复等待CI）：
1. 生产纵切：复用现有布局、静态导航、会话/视图状态、精确路由装配、projects真实starterd+最小PG。
2. 现有五页与模板迁移，生成descriptor/bundle v2与独立验证。
3. fresh downstream安装、CI适用性、浏览器/PG/Keycloak/delivery/evolution完整验证、独立review与累计PR。

同一实施分支分逻辑提交；默认一个累计Draft PR，无需每阶段新PR/全量CI。能用有意义的局部验证完成反馈时先局部验证。最终累计提交必须完整CI和独立审查；不得合并main或部署到真实环境。

工程记录：实施者在改源码前创建docs/starter/frontend-application-task.md及aiDoc业务记忆/索引，精确列scope与允许变更、permission matrix、schema、编号AC、commands。各阶段结果/失败和未覆盖项持久记录；方案中必要的技术调整先记理由与测试，不按微小实现差异反复请示用户。

工具链：当前host global Go1.25.7/pnpm11.11.0不代表项目版本；server目录以GOTOOLCHAIN自动下载/选go1.26.10；web以corepack pnpm选packageManager10.34.8，Node24。不能更改项目版本来迎合global。

外部：仓库显式XUJiahua/gin-vue-admin-v2。只使用独立disposable数据库和唯一容器/端口；host18080有无关服务，不得停止。原库存演示19112及其PG也不改。必要时用独立network namespace/无冲突端口完成既有测试。GitHub API可逐命令清代理变量，不全局更改网络。不得读取node_modules源码。

审查：源码由一个Worker改，完成后由父协调者派fresh Reviewer核对完整diff/契约/测试；原Worker最多两轮review修复，不能改独立验收消除失败。不要复用出错的旧对话agent。授权普通开发和防御性回归，不运行历史实验缺陷变体或生产工具到公网。

交付：完成三个里程碑的实际代码/逻辑commits、可审阅Draft PR、最终SHA/命令结果/CI链接/截图、真实下游fixture和未覆盖AC/风险。仅“已启动”不算Worker完成；无须人为决策时持续到实际交付。父协调者维护plans索引，Worker不更新README状态；允许commit本次seed plans以便自包含。
