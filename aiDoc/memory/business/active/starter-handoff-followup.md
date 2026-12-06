# Starter 交接后续

- 来源：用户要求同步交接资料，并质疑再建“对话平台”的复杂度。
- 更新：2026-12-06（Asia/Shanghai）；本条记录当前阶段，不代表新业务/平台建设已启动。
- 当前代码基线：b1fe4e6f28c833450c38dcab9b7f9512b0cf4eaa；#19统一业务应用、#20独立运行时/受限本地RBAC均已合并。
- 该main实际CI：14/14成功；代码与隔离验收已交付，真实业务/部署/容量仍待验证。
- 单一交接入口：[当前交接](../../../../docs/starter/handoff.md)；
  协调记录：[Issue #14](https://github.com/XUJiahua/gin-vue-admin-v2/issues/14)。
- 当前约束：Go/Gin/GORM + Vue/Element Plus，保留上游module/版权/品牌；独立worktree、普通源码、PR/review/CI；不直接推main。
- 当前格式：v3 bundle/base lock、tenant-permissions-v1；生成8文件、28+14角色断言，两当前下游共84项；历史112/112与旧npm计数不作为现状。
- 已有共享access/audit、动态业务角色/矩阵/绑定、固定行政profile、显式Manager；旧“公共授权/审计待抽取”不再是准确待办。
- 建议而非已批准实施：先用现有对话/Coding Agent、Git/PR/CI与交付脚本完成真实业务试点，技术人员负责审阅/部署；
  根据实际重复步骤补薄自动化，完整对话平台不作为Starter前置。
- 用户本轮授权为资料同步；不合并/部署、不关闭旧PR、不新增Agent控制面。
- 独立库存实验#18仍Draft/DO NOT MERGE：领域80/80经两次修复通过，整体CI12/14失败，未合入当前main。

## 历史上下文

早期d358e38b基线的接手修复、#1–#13阶段链、pnpm统一与嵌入式交付已集成；不再逐阶段重做。
只支持当前安装与追加迁移，不恢复历史产品/旧role/旧receipt兼容；旧SQL字节与原始证据保留。
真实staging仍需目标/secret引用/备份责任人；不猜测部署环境。
