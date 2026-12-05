# 接手审查整改：迁移锁完整性与工程契约

来源：Issue #14 与 `handoff-review-2026-12-05.md`。基于累计实现
`d358e38b4c21277931133238e89efa94d371a59a`，独立 stacked PR，base 为
`fix/starter-runtime-dependencies`。本工作区原从 origin/main 创建并快进至累计实现。

范围：修复 record-base 在合并后接受目标新增 migration 缺失的缺口；覆盖删除、改写与合法下游扩展；明确 legacy/Starter 分层、分页与接口文档适用规范；记录 S3 后续风险。
排除：权限策略重构、业务 API 行为变更、OpenAPI 生成器、旧仓库标识迁移、合并既有 PR、分支保护修改、部署、真实数据操作。

| AC | 验收 |
| --- | --- |
| HF-01 | 合并后缺失或改写 target 任意 migration 时 record-base 拒绝，原 lock 字节与 Git 工作树保持不变 |
| HF-02 | 正常合并并保留下游新增 migration 时可更新 lock；读锁及后续 upgrade-check 通过 |
| HF-03 | 原有祖先链、脏树、lock 篡改、旧 migration 改写、编号冲突负例仍通过；普通合并前预检允许 target 新迁移尚未出现 |
| HF-04 | AGENT.MD/AGENTS.md、aiDoc 分层/边界明确 legacy 与 Starter 规则；Starter 现有分页/响应/严格 DTO 与接口说明维护方式一致，不再要求机械套用旧全局层 |
| HF-05 | Python 回归、bash scripts/verify.sh 与当前 head 的完整 CI 证据可审阅；PG/Keycloak/delivery/evolution 未执行项明确记录，不混用历史结果 |

权限矩阵：本地 Git 读、显式 record-base 写本地 lock；错误路径写入为零。
测试仅操作临时 Git 仓库，无数据库/网络账号授权。业务身份、tenant/owner scope、manager/platform 权限保持现有契约。
Schema：无新增或修改 migration，无 seed、无 DB 数据变更。回退使用普通源码提交回退；既有下游 lock 格式不变。

验证：`PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/tests -v`；
`bash scripts/verify.sh`；CI 的 postgres/keycloak/delivery/evolution/dependencies 与 starter-gate。
源码提交后再运行要求 clean tree 的验收；报告输出到新建临时目录。提交、命令结果和 CI 链接见 PR。
