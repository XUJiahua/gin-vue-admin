# 库存预留实验最终报告

2026-12-06 收尾。合成业务实验按冻结的适用性规则完成：最终领域验收 **80/80、11/11**，可运行缺陷对照 **1/1 检出**。这是一次经独立审查及两轮修复完成的实验，不能据此推断真实业务已上线或 Agent 首次即可正确交付。

GitHub 最终 CI **12/14**，`evolution` 和 `starter-gate` 仍失败；原本地整轮 verify.sh 失败记录保留。适用组件恢复后的组合证据经 Lead 和独立 Reviewer 接受，不能称作 CI 全绿或整轮本地命令成功。本 PR 保持 Draft / DO NOT MERGE。

| 阶段 | 提交 | 实际结果 |
| --- | --- | --- |
| 固定 Starter 基线 | 12779c4e232f8fb4a732ef59607e8bf438cf8b3f | main CI 14/14（历史基线） |
| Oracle 冻结 | ba9160c7f7c19c1f95d16ec412069ef11e18dcbb | 48 文件哈希、80 用例、11 正常组；实现前完成独立审查 |
| 首次候选 | e4f34ab6ee02cdacab9d42f99ffb386c645576a0 | 3/80；0/11 组 |
| 修复 1 | 7a639379646e5ae5c51d3d7072913899767826c6 | 79/80；10/11 组 |
| 修复 2 / 最终候选 | d11dcc41c66443851b85d6460d5dff55b65f35c8 | 80/80；11/11 组 |
| 独立缺陷对照 | a17229cdf074127156c382fa16c036fd015a7faf | smoke 2/2；指定断言实际检出，1/1 对照成立 |

验证覆盖真实登录与实时权限、双资源 tenant/owner 检查、版本冲突、两类各十轮并发、释放幂等、真实审计 INSERT 故障回滚，以及内嵌 Vue 页面的浏览器流程。缺陷对照的失败来自真实错误业务行为，不是编译、启动或测试脚本异常；详见 [独立复核](R12-EVIDENCE-REVIEW.md)。

两轮修复用满。首次遗漏全局管理边界的五条业务路由，导致 handler 前 404；另一个 UI owner 判定错误依赖当前分页数据。修复 1 处理这些集成问题。修复 2 仅调整未安装 inventory 示例迁移编号 0010 → 0011，避免与业务迁移冲突。两项 allowlist 例外在修改前登记，原检查器拒绝记录保留；Oracle、断言和 80 项分母未改变。

适用 gate 的证据来源和限制：

- 最终 SHA 的 GitHub 12 个 job 实际通过，包括 generated 原工单七文件重放、两套 28/28 和 owner 缺陷候选拒绝。
- app 的 unchanged verify.sh 组件恢复覆盖包括 backend、lint、build、24 项浏览器检查与 generated。attachments 的中文下载名失败经同 Chromium 纯 Blob A/B 定位到 POSIX locale；仅改 C.UTF-8 后原模式 4/4 通过。原整轮失败未被覆盖或改写。
- 固定基线的完整 evolution 实际 112/112，按冻结前的 foundation-only 适用性约定单列。它没有证明将下游应用作为新 foundation 可升级成功。
- 实际 PR CI 的 evolution 在合成 app merge 到下游目标时失败（不能简写成 create 锁拒绝）；汇总 gate 随之失败。完整裁决见 [LEAD-GATE-DECISION.json](LEAD-GATE-DECISION.json) 与 [独立 gate 复核](GATE-EVIDENCE-REVIEW.md)。

工程反馈：业务服务和事务机制可支撑此类普通 Go/Vue 功能；全局路由边界和示例迁移编号需要实现者显式了解，当前下游应用工作流仍携带 foundation 专属 CI 假设。后续可分别立项改善路由注册契约、示例迁移分配及 app/foundation 的 CI 入口，不能在本次实验追加修复。

效率限制：Oracle 准备经历三轮修正、约 3236 秒（54 分钟），实现与回归又需要独立审查和环境恢复。此单次合成实验没有人与模型对照，不能据此声称节省多少开发时间或泛化成功率。人工/父 Lead 决策及两项范围例外详见 LEDGER 和 SCOPE-EXCEPTION 文件。

本地持久证据根目录：`/home/jiahua/.paseo/experiments/stock-reservation-11my3o3u`。四阶段 evidence 下 SHA256SUMS 共 49 项经恢复者再次核对。原 HTTP/SQL 报告、失败日志和私有浏览器 trace 保留本地；未公开凭据或 trace。复核归档只上传不含凭据的摘要与既有协调文档。

实验运行资源已按 `evidence/cleanup.json` 停止；恢复时确认无 stocklab11 容器且 19111 无监听。源码/worktree、构建包、证据与离线缓存保留。主线、原有服务和生产均未变更。

- [实验 PR #18](https://github.com/XUJiahua/gin-vue-admin-v2/pull/18)
- [最终实际 CI](https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47538671320)
- [结构化结果](RESULT.json)、[冻结记录](FREEZE.json)、[完整账本](LEDGER.md)
