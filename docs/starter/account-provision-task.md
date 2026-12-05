# P3-B2b2a：离线业务账号配置与首次登录

实施前范围：origin/main 新 worktree 快进到 PR #7，独立 stacked PR。
增加单账号显式计划 account-check/account-apply、精确plan SHA确认、local-password/external-only模式、
创建凭据与审计/证明同事务、首次账号无任何默认授权、真实生产profile浏览器配置到登录/显式授权/CRUD闭环。
外部身份继续显式bind，不按email或role自动开户。拒绝歧义密码用户名。
不包含：账号管理UI/自注册HTTP、密码重置/恢复、自动角色/tenant/manager/platform seed、实际用户开户、
其余旧业务tenant backfill、高风险legacy功能裁剪、生产部署与数据恢复。

| AC | 验收 |
| --- | --- |
| AP-01 | 有界严格JSON计划，显式UUID/用户名/昵称/模式；check只读、不读取密码，不猜测/接管已有账号 |
| AP-02 | apply要求原始plan SHA；本地密码仅从显式环境变量传入、12..72 UTF8字节，不截断、不记日志/报告 |
| AP-03 | external-only存空密码，不能本地登录；仍需独立显式OIDC绑定，真实Keycloak能登录 |
| AP-04 | 仅创建启用的业务账号，authority_id显式0；不造role/menu/policy或租户/管理授权；拒绝被占用的0角色/策略与孤儿预授权 |
| AP-05 | 大小写碰撞/重复用户名、UUID、软删除/禁用旧账号不被猜测接管；密码登录遇到重名时拒绝 |
| AP-06 | sys_users、不可变provision ledger、actor审计同事务；任一失败无部分数据，PG部署锁/SQLite单operator |
| AP-07 | 相同语义计划重放幂等；修改映射拒绝；不覆盖密码/昵称/后续授权，不恢复禁用/已删除/本地密码已撤销账号 |
| AP-08 | 无账号创建HTTP或启动seed；必须先完成legacy+Starter迁移，生产无需上游bootstrap入口 |
| AP-09 | 生产profile真实浏览器：空业务库→CLI check/apply→首次登录无权限→独立CLI grant→业务CRUD；external-only拒绝密码 |
| AP-10 | SQLite/PG16校验、真实认证/权限/故障验收、Keycloak与其余浏览器、全量Go/lint/build/生成重放进入gate |

权限：仅operator CLI创建账号；新账号无membership、manager或platform grant，不继承旧管理员角色。
使用保留authority_id=0，仅提供业务URL登录，不配置legacy菜单；显式grant/bind/manager委派用现有独立命令。
Schema：追加0007_account_provisions.sql（无legacy FK/索引变更），0001–0006不改；库存候选顺延0008，工单7文件不改。
并发：停止其他legacy账号写入；PG命令锁定sys_users并串行自身部署，不能替代旧表的全局唯一性治理。
验证命令：verify-backend.sh、PG suites、npm lint/build、七组浏览器、verify-generated.sh；仅disposable数据。
