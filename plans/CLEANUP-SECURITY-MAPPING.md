# 安全断言迁移映射

固定基线91a0feaf；测试迁移与产品退役分别审核。未以固定hash取代catalog证明。

| 原断言 | 当前独立入口/断言 | 语义 |
| --- | --- | --- |
| middleware/starter_identity_test.go HTTP认证/伪造tenant owner/外租户/版本/JWT/disabled/deleted | localauth/boundary_test.go TestStarterAuthenticatedHTTPBoundary | 原HTTP请求与断言保留，构造注入认证 |
| utils/jwt_test.go HS256/issuer/audience/expiry | localauth/auth_test.go TestSignedCredentialAndLiveAccount | 独立签名负例，额外检查zero ID/UUID、持久撤销 |
| middleware/starter_redaction_test.go recovery凭据保护 | runtime/redaction_test.go TestRecoveryDoesNotDiscloseCredentials | 新runtime不转储请求，真实panic携带query/headers，response与log均无secret |
| initialize/starter_accounts_test.go | runtime/starter_accounts_test.go（四个同名Test） | 无角色开户/独立membership、external-only拒绝、用户名歧义、策略故障不回退 |
| initialize/starter_members_test.go | runtime/starter_members_test.go（同名Test与矩阵） | manager、tenant、共享policy确认、version/audit、readonly与Cookie读/写保护 |
| initialize/starter_attachments_test.go | runtime/starter_attachments_test.go（同名Test与32项矩阵） | 私有bytes、tenant/owner、version/audit、forged字段、manager不隐式数据权 |
| initialize/starter_customers_test.go | runtime/starter_customers_test.go（同名Test与20项矩阵） | tenant/owner、version/tombstone、审计、live账号、环境禁用 |
| initialize/starter_operations_test.go | runtime/starter_operations_test.go（两个同名Test） | 持久logout与audit rollback；生成模块请求关联 |
| initialize/starter_legacy_schema_test.go | runtime/starter_legacy_schema_test.go（同名Test） | 启动不写库，缺ledger/缺表/错索引拒绝；历史库检查保留 |
| initialize管理/插件/文件/在线工具开关与授权链 | runtime/runtime_test.go TestOnlyStarterRoutesRegistered + web/tests/admin-boundary.spec.js | 旧handler不再存在；检查真实engine.Routes只允许Starter与显式公共路由，匿名/业务/operator HTTP均404，不仅删除test |
| 原平台admin-grant/revoke与plugin metadata seed CLI | cmd/starterctl/admin_test.go | 旧命令非零拒绝，manager grant/revoke实际DB断言仍保留 |
| acceptance固定28项 | acceptance/crud.go + workorders_test.go；verify-generated.sh | 分母固定，真实HTTP/签名/live账号/DB；缺陷owner对照必须拒绝 |
| externalauth与Keycloak | 原externalauth测试与web/tests/oidc.spec.js | 精确issuer/sub、无email绑定、逐次introspection、撤权、外Cookie失败不回退 |
| 历史模型SQL生成一致性 | legacyschema/models_test.go + schema_test.go | 模型已退役；固定hash仅保护不可变SQL/contracts字节；实际33表catalog、索引/约束漂移、adopt snapshot与数据/JSON roundtrip独立执行 |
| 新空库/lineage分派 | migrate/lineage_test.go + 原migrate测试 | 空库显式安装/非空拒绝/篡改账本拒绝/旧库不drop；PG与SQLite两方言 |
| 最小PG权限/备份恢复 | verify-delivery.py | 11种实际SQL拒绝、低权限CRUD/审计回滚、备份前后13 store行摘要、真实嵌入UI浏览器、跨副本撤销 |

以上路径相对server/internal/starter，明确注明web/scripts/cmd者除外。完整运行结果由台账和CI提供；映射不是全部验证已经通过的声明。

## 003当前RBAC迁移补充（尚非最终全量验收）

固定28项仍逐项运行，初始化改为显式当前schema+角色；17_no_admin_bypass既保留签名888，又给无tenant主体实际平台行政绑定，仍403。owner/tenant、server ownership、mass assignment、read-only、version、live account/revocation和audit rollback未删。新audit详情FK使DROP审计表不再是合法故障夹具，改注入真实audit Create存储错误并仍独立检查领域无变更。
独立acceptance.RoleChecks在membership tenant/tenant上测试角色自身范围/缺key，含服务直调；28/28+role12/12与valid-receipt owner/read-dependency/role mutants的原始结果见003-m2-*。漏role变异体仍满足28却role0/12，说明不是用原分母掩盖新授权缺口。
policytest/leaks_test.go对customers.phone与attachments.metadata的无read、双向role/membership范围、stale和audit错误，分别真实service及签名JWT HTTP检查，确认无泄露/副作用/成功audit，blob/version保持。access/snapshot_test.go与verify-snapshot-mutant.py使用PG两个连接+barrier验证复合key同快照及拆查询mutant拒绝。
仍待完成的管理/CLI/OIDC/当前下游安全替代不得据上述局部通过提前标记完成；最终按新HEAD完整verify/PG/浏览器/delivery/evolution补充本表。
