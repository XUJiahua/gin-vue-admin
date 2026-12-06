# 安全断言迁移映射

固定基线91a0feaf；测试迁移与产品退役分别审核。未以固定hash取代catalog证明。

| 原断言 | 当前独立入口/断言 | 语义 |
| --- | --- | --- |
| middleware/starter_identity_test.go HTTP认证/伪造tenant owner/外租户/版本/JWT/disabled/deleted | localauth/boundary_test.go TestStarterAuthenticatedHTTPBoundary | 原HTTP请求与断言保留，构造注入认证 |
| utils/jwt_test.go HS256/issuer/audience/expiry | localauth/auth_test.go TestSignedCredentialAndLiveAccount | 独立签名负例，额外检查zero ID/UUID、持久撤销 |
| middleware/starter_redaction_test.go recovery凭据保护 | runtime/redaction_test.go TestRecoveryDoesNotDiscloseCredentials | 新runtime不转储请求，真实panic携带query/headers，response与log均无secret |
| initialize/starter_accounts_test.go | runtime/starter_accounts_test.go（四个同名Test） | 无角色开户/独立membership、external-only拒绝、用户名歧义、策略故障不回退 |
| initialize/starter_members_test.go | runtime/starter_members_test.go（同名Test与矩阵） | Manager、tenant、共享policy确认、version/audit、readonly；当前统一管理组加强为Cookie所有方法401，本地header读与OIDC流程保留 |
| initialize/starter_attachments_test.go | runtime/starter_attachments_test.go（同名Test与32项矩阵） | 私有bytes、tenant/owner、version/audit、forged字段、manager不隐式数据权 |
| initialize/starter_customers_test.go | runtime/starter_customers_test.go（同名Test与20项矩阵） | tenant/owner、version/tombstone、审计、live账号、环境禁用 |
| initialize/starter_operations_test.go | runtime/starter_operations_test.go（两个同名Test） | 持久logout与audit rollback；生成模块请求关联 |
| initialize/starter_legacy_schema_test.go | runtime/starter_legacy_schema_test.go（当前Test） | 当前startup只读、缺ledger/缺表/错索引拒绝；历史不静默接管且数据保留 |
| initialize管理/插件/文件/在线工具开关与授权链 | runtime/runtime_test.go TestOnlyStarterRoutesRegistered + web/tests/admin-boundary.spec.js | 旧handler不再存在；检查真实engine.Routes只允许Starter与显式公共路由，匿名/业务/operator HTTP均404，不仅删除test |
| 原平台admin-grant/revoke与plugin metadata seed CLI | cmd/starterctl/admin_test.go + legacy_schema_test.go | 旧命令在打开DB前拒绝；当前bootstrap/hash、CLI grant不赋role、last-admin/Manager/audit实际断言 |
| acceptance固定28项 | acceptance/crud.go + workorders_test.go；verify-generated.sh | 分母固定，真实HTTP/签名/live账号/DB；缺陷owner对照必须拒绝 |
| externalauth与Keycloak | 原externalauth测试与web/tests/oidc.spec.js | 精确issuer/sub、无email绑定、逐次introspection、撤权、外Cookie失败不回退 |
| 历史模型SQL生成一致性 | legacyschema/models_test.go + migrate/catalog.go + access/*test.go + runtime/starter_legacy_schema_test.go | 历史hash仅保护字节；无兼容授权后退役历史33表/adopt实现，当前catalog/复合索引/CHECK/FK/漂移/新安装与恢复独立检查 |
| 唯一当前schema | migrate/lineage_test.go + 原migrate测试 | 空库显式安装/非空拒绝/篡改账本拒绝/历史表不隐式接管或drop；PG与SQLite两方言 |
| 最小PG权限/备份恢复 | verify-delivery.py | 18种实际SQL拒绝、低权限业务及角色/binding写/审计回滚、备份前后23 store全行摘要（最终命令结果以台账为准）、真实嵌入UI浏览器、跨副本撤销 |

以上路径相对server/internal/starter，明确注明web/scripts/cmd者除外。完整运行结果由台账和CI提供；映射不是全部验证已经通过的声明。

## 003当前RBAC迁移补充（尚非最终全量验收）

固定28项仍逐项运行，初始化改为显式当前schema+角色；17_no_admin_bypass既保留签名888，又给无tenant主体实际平台行政绑定，仍403。owner/tenant、server ownership、mass assignment、read-only、version、live account/revocation和audit rollback未删。新audit详情FK使DROP审计表不再是合法故障夹具，改注入真实audit Create存储错误并仍独立检查领域无变更。
独立acceptance.RoleChecks在membership tenant/tenant上测试角色自身范围/缺key，含服务直调；28/28+role12/12与valid-receipt owner/read-dependency/role mutants的原始结果见003-m2-*。漏role变异体仍满足28却role0/12，说明不是用原分母掩盖新授权缺口。
policytest/leaks_test.go对customers.phone与attachments.metadata的无read、双向role/membership范围、stale和audit错误，分别真实service及签名JWT HTTP检查，确认无泄露/副作用/成功audit，blob/version保持。access/snapshot_test.go与verify-snapshot-mutant.py使用PG两个连接+barrier验证复合key同快照及拆查询mutant拒绝。
仍待完成的管理/CLI/OIDC/当前下游安全替代不得据上述局部通过提前标记完成；最终按新HEAD完整verify/PG/浏览器/delivery/evolution补充本表。

## 003管理与当前格式源码映射（设计closed不是源码独立review）

| 强制反例 | 独立实现/测试入口 |
| --- | --- |
| A/B混合快照 | access/snapshot_test.go PG两连接barrier；verify-snapshot-mutant.py行为失败证据003-m4-snapshot-* |
| customer phone/attachment metadata及漏read | policytest/leaks_test.go service+签名HTTP；无read/双向role与M范围/无副作用与审计回滚；生成有效receipt漏read mutant |
| 缺role/跨module/故障fail closed | acceptance/roles.go独立14；原28不变，module14无借其他模块范围，role-store失败503不回退；有效receipt role/owner mutants |
| 普通CRUD、共享role间接自增权、第二管理员 | accesshttp/http_test.go TestRoleCRUDAndSecondAdministratorApproval + roles.spec.js |
| changed binding、混合来源/dormant逐字保持、单profile、stale hash | accesshttp/http_test.go TestMixedBindingSourcesAndSingleProfileBatch；显式reauthorize而非重复启用偷换generation |
| member首次create/re-enable/dormant、资格时点/ceiling/cross/self/stale/audit | access/access_test.go + accesshttp/http_test.go TestMemberLifecycleDormantHoldersAndAuditRollbackHTTP / TestMemberTargetsCeilingsSelfRaiseAndDisabledRevocation |
| last-admin竞争/Manager交接/全CLI入口锁 | accesshttp/concurrency_test.go PG两连接barrier；http_test Manager授新验新撤旧；cmd/starterctl/admin_test.go真实CLI run入口 |
| password/OIDC同Principal/role/撤权/Origin/live | web/tests/oidc.spec.js真实Keycloak5项；accesshttp invalidCookie+JWT、只读管理Cookie拒绝；runtime/members组全部方法header策略 |
| SQLite非只测试连接启FK | dbopen/sqlite_test.go、cmd/starterdev/sqlite_test.go、e2e/sqlite_test.go当前schema真入口/连接回收/事务孤儿 |
| 当前schema/role恢复、新key/业务迭代 | verify-delivery.py全23表+实际受限HTTP管理/恢复撤权；verify-fresh-{application,runtime}.py；verify-evolution.py两当前应用 |
| 无隐式授权与开户入口一致 | accountprovision/CLI/真实provisioning浏览器：无member/role403、member-only403、精确role计划后CRUD；5..64用户名与既有密码登录一致 |

当前无生产兼容承诺，已退役测试路径的安全目的与替代详见003-REVIEW；不以旧自洽hash称完整schema证明。
全量结果仍按各SHA/命令在LEDGER记录；尚未通过的脚本不能据此映射表宣称成功。
