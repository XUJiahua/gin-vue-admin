# 架构与边界

生产入口 `server/cmd/starterd`，本地开发入口 `cmd/starterdev`；二者通过
`internal/starter/runtime` 组合业务服务、认证和 HTTP。没有 initialize/global/系统服务聚合器。
离线操作由 starterctl、startergen、starterverify 执行，不能作为HTTP工具暴露。

本地认证在 localauth 验证 HS256、issuer、GVA audience、必需expiry、持久撤销和实时启用账号；
subject仍是 `gva:<uuid>`。生产只接受显式x-token，本地兼容读取Cookie时，Cookie不能授权业务写入。
外部会话由 externalauth 验证并逐请求 introspection，精确issuer/sub绑定本地启用账号；
存在外部Cookie时不回退到本地凭据。外部Cookie写请求检查Origin。详见 [OIDC](oidc.md)。

服务通过context读取Principal，构造注入DB。`/starter/me`读取实时membership；客户端tenant只是资源定位。
access 中编译的 permission keys/动作依赖决定服务端检查点，数据库业务角色提供每个 key 的允许范围。
同作用域多角色逐 key 取并集，再与 membership 上限、动作所需 keys 取交集；无 deny 或 active-role 切换。
AuthorizeAll 用一条 SQL 获取全部依赖的一致快照，单 Decision 约束前读、写入与返回；不能逐 key 查询拼快照。

| scope | 读取 | 写入 |
| --- | --- | --- |
| none | 拒绝 | 拒绝 |
| own | 仅当前subject所有记录 | 新建自己的记录；修改/删除自己的记录 |
| tenant | 当前租户所有记录 | 新建自己的记录；修改/删除当前租户记录 |

没有有效membership或动作所需角色权限返回403；范围外单条资源返回404。tenant/owner条件在分页前生效；空列表为data数组`[]`。
DTO显式列字段，未知/重复字段和尾随JSON拒绝。owner、tenant、UUID由服务赋值；update/delete检查version。
业务写入与审计同事务；审计故障回滚。审计包含actor、tenant、action及服务端关联ID，不保存token或正文。
manager是逐租户独立委派，不由数据scope、旧角色或外部角色推断。

新库通过显式 `starterctl install` 建立唯一当前 schema（物理 ledger 名 starter_v2_schema_migrations 保留），
包含账号、撤销、五模块、身份会话、access角色/绑定/profile/代次与必要证明。
历史SQL字节/checksum保留，不提供旧产品接管、旧角色导入或双lineage升级，不自动删已有表/数据。
所有迁移离线执行，PostgreSQL事务内advisory lock；SQLite只运行一个operator。启动只检查，不迁移或seed。

角色与成员管理写入同 Namespace 锁后重读、version/集合 hash/预览校验，审计与变更同事务。
固定行政 profile 与 Manager 由离线计划配置；HTTP 业务角色可 CRUD，绑定只对 changed 项检查完整 role/profile。
旧 generation 不复活，dormant holder 不单因离职阻塞共享 role 编辑；自我提升与最后合格管理员保护见 [角色](roles.md)。

撤权在下一次检查生效；已通过授权检查的并发请求可能完成，没有跨HTTP/数据库/IdP的线性一致fencing。
新非HTTP入口必须明确可信Principal来源和live账号检查，不能直接信任调用者字符串。

前端在 `web/src/starter/modules` 显式注册模块，派生路由、导航、工作台与标签；服务端capabilities决定可用能力。
主题、品牌、共享布局、键盘与响应式由共享chrome提供。服务端始终独立授权，隐藏导航不构成权限控制。
