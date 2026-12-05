# P2：Git-first 生成与独立验收契约

基于 PR #2 的 stacked PR，前两个 PR 保持未合并。从 origin/main 创建隔离 worktree，
再快进至 #2 head。范围在实施前记录如下。

范围：版本化 module manifest；离线 Go CLI；新候选目录；普通 Go/Vue CRUD、追加 SQL、
显式 seed plan 一起生成；独立 verifier 在临时源码副本运行固定黑盒矩阵；工单示例和 CI 重放。
不包含：修改旧生成器、运行时元数据引擎、关系/流程建模、自动开户/授权、自动安装/发布。

| AC | 验收 |
| --- | --- |
| P2-01 | manifest 严格解析、字段/标识符/迁移/样例校验，拒绝重复键和未知字段 |
| P2-02 | 仅输出到不存在的目录，拒绝已有目标/路径穿越/符号链接；不接触 DB 或改写仓库 |
| P2-03 | 相同 manifest 确定性生成；bundle 覆盖全部输出的 SHA-256，检测修改/缺失/额外文件 |
| P2-04 | 原生 Go/GORM/Gin 与 Vue/Element Plus；强制 Principal、tenant/owner、版本、事务审计、严格 DTO |
| P2-05 | migration 与 seed plan 一起交付；seed 默认不授权，必须提供账号/租户并确认共享策略 |
| P2-06 | verifier 不导入 generator，不依赖生成的测试判定；固定黑盒分母，失败/未运行不得算通过 |
| P2-07 | 临时副本编译并运行真实 JWT/账号/权限/CRUD/回滚检查；前端 SFC 编译与 lint |
| P2-08 | 新工单模块从 manifest 生成，记录手改量、注册改动和来源；重复生成与 checked-in 文件一致 |
| P2-09 | PostgreSQL、原有 GVA/OIDC 回归、新工单浏览器测试及生成重放共同进入 starter-gate |

权限策略 v1：tenant-membership-v1。membership 的 none/own/tenant 读写范围共享于所有
Starter 业务模块；本轮不新增按模块授权。seed plan 必须明确此边界，不能声称仅授权一个模块。
生成器不是执行不可信代码的安全沙箱；verifier 会执行候选 Go 代码，仅用于已审查开发候选。

Schema：工单追加 0003_workorders.sql；0001/0002 不修改，无运行时 AutoMigrate/seed。
验收覆盖身份、越权、只读、撤权、注入、分页、版本冲突、输入验证及审计回滚。
