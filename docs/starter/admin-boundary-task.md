# P3-A：管理域隔离与离线插件 seed

范围在实施前记录。基于 PR #3 的独立 stacked PR；从 origin/main 新建 worktree 后快进到 #3。
本轮交付默认关闭的 legacy 管理面、独立平台管理员授权、旧公开/静态路径统一鉴权、
插件启动不写 schema/metadata、显式且事务化的离线 metadata seed、SQLite/PostgreSQL 和真实浏览器回归。
不包含完整 P3：legacy 全量 DDL 导出/历史数据 backfill、成员管理 UI、业务附件系统、生产部署。
不更改已安装工单生成源码或其 manifest；库存候选迁移顺延至 0005，避开新平台迁移；不迁移 legacy 记录为 tenant 记录。

| AC | 验收标准 |
| --- | --- |
| P3A-01 | legacy-admin 默认 false；关闭时只注册业务、认证、健康和必要 checkdb 路由，旧管理/附件路径 404 |
| P3A-02 | 开启旧管理域后，所有旧路由（含插件/静态/原公开/未来自定义路由）先经过统一门禁 |
| P3A-03 | 门禁要求显式 x-token、有效 GVA JWT、实时启用账号、独立平台管理员表及原 Casbin；无租户/admin role 隐式提升 |
| P3A-04 | cookie/外部会话/伪造 header/失效账号/撤销管理员均不得访问；下次请求撤销立即生效 |
| P3A-05 | 管理员 grant/revoke 仅离线 CLI；授予目标必须为启用账号（撤销不依赖目标启用状态），变更与审计同事务，审计失败回滚 |
| P3A-06 | 原公开接口移入统一鉴权；静态附件无匿名读取、列目录、路径逃逸或目录外符号链接 |
| P3A-07 | 已安装插件 Register 只注册路由并登记纯内存工具目录；不执行 AutoMigrate 或菜单/API/dictionary seed；用禁止写入的 DB 验证真实 Routers 启动 |
| P3A-08 | 插件 metadata 为显式版本化离线 seed；动态解析菜单父项，无固定 DB ID；事务、幂等、校验和、失败回滚；不自动授权角色 |
| P3A-09 | 新 migration 追加且旧文件不改；升级保留已有数据和权限，CLI/grant 有实际回放验证 |
| P3A-10 | 独立路由矩阵、SQLite/PostgreSQL、GVA/OIDC/工单浏览器与生成重放共同通过 CI gate |

权限矩阵：匿名仅访问必要公开认证/health/checkdb；普通 GVA 用户与 tenant 管理员仅能按实时
membership 访问 Starter；平台管理员需离线单独授予，还必须通过旧 Casbin，才能进入明确启用的 legacy 域。
平台身份不授予任何 tenant membership。外部 OIDC 业务会话不作为 legacy 凭证；legacy API 只接受 x-token，
防止 cookie 自动携带至具有副作用的旧 GET/写请求。旧静态链接需使用带 header 的受控请求，不能匿名内嵌。

Schema：追加 0004_platform_admin.sql（平台管理员及离线 seed ledger）；不对 legacy 业务表加 tenant 列。
CLI 不创建旧 core schema；新部署仍须在隔离环境初始化上游 schema，之后离线迁移与 seed。
验证：scripts/verify-backend.sh、scripts/verify-generated.sh、npm lint/build、三组 Playwright、
STARTER_TEST_POSTGRES_DSN 集成验证；CI 汇总 starter-gate。
