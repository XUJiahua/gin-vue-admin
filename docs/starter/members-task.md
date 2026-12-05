# P3-B1：可委派的租户成员管理

实施前范围：从 origin/main 新建 worktree，快进到 PR #4，独立 stacked PR。
完成成员管理 API/UI、离线 manager 授权、乐观版本与事务审计、GVA/OIDC 和 SQLite/PostgreSQL 验收。
不包含 legacy 全量 DDL、旧业务 tenant backfill、业务附件、全局用户目录、用户创建/邀请、管理权限在线委派或生产部署。

| AC | 验收标准 |
| --- | --- |
| MB-01 | member-management 默认 false；启用需 projects；无启动 migration/seed |
| MB-02 | 成员管理员由离线 CLI 单独、逐租户授予；tenant data scope、GVA role、platform grant 均不隐含授权 |
| MB-03 | capabilities 仅返回本人管理的租户；列表在 SQL 按租户过滤后分页，无跨租户用户目录 |
| MB-04 | 新成员必须为精确、唯一、启用的本地账号标识；主体/租户不可通过未知 DTO 字段覆盖 |
| MB-05 | 创建/更新/撤销显式确认共享策略，影响该租户所有 Starter 业务模块；不能在线授予 manager/platform 权限 |
| MB-06 | 更新/撤销要求当前 version；保留 none/none 撤权记录以避免删除/重建的 ABA；CLI grant 同步推进版本 |
| MB-07 | 变更与 actor 审计同事务；审计失败回滚；撤权后下一业务请求拒绝；不承诺并发 fencing |
| MB-08 | GVA 与 OIDC Principal 共用业务域；外部 Cookie 写请求沿用 Origin 验证，GVA 写入必须带显式 x-token，拒绝环境 Cookie 授权，失效账号/绑定仍拒绝 |
| MB-09 | 静态 Vue/Element Plus 成员页：能力发现、租户选择、添加、编辑、撤销/恢复、冲突反馈，无默认授权 |
| MB-10 | schema 0005 追加，旧 migration 与工单生成文件不改；已有 membership 自动获得 version=1，scope 保持 |
| MB-11 | 权限/事务/迁移/CLI 测试 + PostgreSQL + 真实路由成员浏览器 + 原 GVA/OIDC/工单/管理域回归 + 生成重放共同通过 gate |

权限：匿名不能读能力/成员；普通成员、只读/tenant scope、平台管理员没有独立 manager grant 时不能管理。
manager 仅对被明确授权的租户管理 membership，可授予 none/own/tenant（读写分别设置），
包括明确授予自己的数据权限；这是 manager 能力的预期范围，默认不开启。
manager 不自动拥有业务数据读写，也不能授予/撤销其他 manager 或平台身份。
撤销 membership 不撤销独立 manager 身份；离线 manager-revoke 才能撤销成员管理能力。

Schema：0005_membership_management.sql 为 starter_memberships 加 version 并创建 starter_membership_managers。
已有数据 scope/owner 不改变；撤权保留行且递增版本。库存候选 migration 顺延到 0006。
CLI：member-manager-grant/member-manager-revoke，带 tenant/subject；变更同事务审计。
验证命令：verify-backend.sh、verify-generated.sh、npm lint/build、原四组浏览器 + members suite；PG job 全覆盖。
