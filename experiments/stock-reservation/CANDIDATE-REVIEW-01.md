# First business candidate independent review

Reviewer: 811c03ba-199f-4ce8-8c30-af795bfbab0a

结论：**request changes**。审查对象为首候选 `e4f34ab6ee02cdacab9d42f99ffb386c645576a0`，相对 seed `b860ccdb88ec422080fcc91d7885f9fe2f6ff43b`。

1. **P1：生产全局边界遗漏五个业务路由，整个功能不可达。**  
   [starter_admin.go:71](/home/jiahua/.paseo/worktrees/236zt2m8/stock-reservation-implementation/server/middleware/starter_admin.go:71) 将模块名 `stockreservation` 拼成通用 CRUD 路径，实际注册的两个列表 GET、创建预留 POST、释放 POST、出库 POST 均不匹配。生产 `legacy-admin=false` 时，第 93–95 行在业务 handler 前返回空 404。静态重现五个 pattern 均未命中，与 Lead 的实际 HTTP 观测一致；`/me`、readyz 正常不能证明业务路由可达。  
   **最小修复：**在该文件按模块启用状态显式加入这五个 method/pattern，并跳过该模块的通用 CRUD 拼接。保留全局 boundary、业务认证和写保护。该路径不在冻结 allowlist，须由 Lead 记录范围变更；不得放开整个 `/starter` 前缀或开启 legacy-admin 规避。

2. **P2：库存分页错误地禁用合法预留的释放/出库。**  
   [StockReservations.vue:77](/home/jiahua/.paseo/worktrees/236zt2m8/stock-reservation-implementation/web/src/view/starter/StockReservations.vue:77) 使用当前库存页的 `lots.some(...)` 判断关联库存 owner。  
   **复现：**own-read/own-write 用户有 21 个自有库存，当前预留页包含关联第 21 个库存的 held 预留，而库存停在第一页。双 owner 条件实际满足，但两个命令按钮被禁用；切换库存页才恢复。已用无依赖 JS 重现该判断为 false。  
   **建议：**关联库存归属检查应独立于展示分页，按当前租户获取必要归属信息，并在租户切换、刷新时失效；继续保留服务端双资源授权。文档披露此限制不能消除交互缺陷。

其余检查：服务层双资源 tenant/owner、实时 membership、read/write 独立、降级后二次授权、SQL 分页前过滤、严格 DTO、事务审计、PG 行锁及终态 CAS 未发现其他明确缺陷。0010 为追加迁移，ACL 声明符合冻结矩阵；原核心测试、旧迁移和工单源码未改动。

验证证据：18 文件 allowlist、生成映射字节约束、`git diff --check` 均通过；CONTRACT、allowlist、80 cases 和校验脚本与可信 oracle SHA `ba9160c…` 一致。

**未验证：**实际 PG 并发、权限故障回滚、HTTP/UI 80 cases、R12、完整 gate 和 CI，均留给 Lead；本次没有操作服务、数据库或写文件。非 TTY 依赖安装错误单列环境问题，不与上述候选集成缺陷合并。
