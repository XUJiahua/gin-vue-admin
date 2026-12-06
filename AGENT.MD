# Agent-native Enterprise Starter

本仓库交付 Go/Gin/GORM + Vue 3/Element Plus 的独立 Starter。保留上游
`github.com/flipped-aurora/gin-vue-admin/server` module、版权、许可证与品牌。

先读 `AGENTS.md`、`docs/starter/README.md`、`architecture.md`、`operations.md`。
认证变更还须读 `docs/starter/oidc.md`。业务参考实现是
`server/internal/starter/projects` 与 `web/src/view/starter`，生成使用离线 startergen。

- 在从 origin/main 创建的独立 worktree 开发，使用一次性数据库；禁止直接推 main。
- 实施前记录 scope、排除项、编号 AC、权限矩阵、schema 影响与验证命令。
- 业务服务接受 context，使用 identity.FromContext；只通过构造注入访问数据库。
- HTTP 适配器与 runtime 负责认证装配。禁止业务服务依赖 HTTP claims、global 或工具包。
- 身份必须经签名/会话验证和实时启用账号查询；租户选择不等于成员授权。
- tenant/owner 条件在分页前生效。DTO 显式列字段；owner/tenant 由服务赋值。
- update/delete 检查 version；业务写入与审计同事务。平台角色不绕过 tenant/owner 上限。
- schema 使用追加式、checksummed 离线迁移；生产启动不建表、不 seed。
- 导航与模块在代码声明；数据库管理账号、角色矩阵/绑定、实时 membership 和独立 Manager 委派。
- permission keys/动作依赖在代码声明；AuthorizeAll 一次快照返回交集 Decision，前读和写复用。
- 行政 profile 只由审阅的离线计划配置；HTTP 业务角色与 changed bindings 受委派上限、自我提权/最后管理员/代次约束。
- 保持生成模板精确重放与独立固定验收；不得跳过适用安全测试换绿。
- 响应遵循 `aiDoc/frontend-backend/starter-contract.md`；业务列表为 data 数组，使用 limit/offset。
- 不直接读取 node_modules 实现；查官方文档、锁文件或项目调用。
- 项目规则保持简短稳定；业务需求与决策按主题写入 aiDoc/memory 并更新索引。
- 运行 scripts/verify.sh 及 PostgreSQL/Keycloak/生成/delivery/evolution 门禁，提交证据与风险。
- 版权和品牌约束见 `aiDoc/relations/licensing-and-branding.md`，不得弱化许可义务。

旧动态管理产品、Casbin/active-role 切换和在线生成链已退役。当前 access 模块提供本地动态角色；密码/OIDC 同一本地 Principal 同权，不信任外部角色。只支持当前新安装和后续追加迁移；历史 SQL/contract 仅保留字节证明，不能伪造 ledger 或自动 drop 数据。
