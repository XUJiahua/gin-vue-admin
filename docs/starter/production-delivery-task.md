# P4：生产交付包与可复现演练

实施前范围：origin/main新worktree快进PR #10；独立stacked PR。
提供专用生产starterd入口（PG、无legacy/admin/tools/bootstrap）、嵌入前端的单二进制/非root只读容器，
环境secret引用、Root业务入口、readiness/request ID/trace关联/受保护聚合metrics、事务audit请求关联与离线检索，
独立owner/app权限脚本及PG真实发布包/低权限/故障/备份恢复/浏览器演练。
不包含：发布到用户主机或registry、创建云资源、真实账号/tenant数据配置、用户数据迁移、实际生产恢复/负载容量承诺。
没有目标基础设施/域名/secret引用前，仅生成可审阅的交付物和隔离CI演练，不猜测真实部署位置。

| AC | 验收 |
| --- | --- |
| PD-01 | starterd固定production安全profile，PG DSN/JWT/ops secret来自显式环境，校验HTTPS/TLS与loopback测试例外；不输出秘密 |
| PD-02 | 构建可复现bundle，嵌入真实dist；非root/scratch镜像、只读根FS、无外部可写uploads；Root进入业务页 |
| PD-03 | 无生产HTTP迁移/开户/legacy工具；启动只读schema检查，app凭据无DDL/账号/权限/ledger写能力 |
| PD-04 | readiness有超时，DB/迁移/必要业务store故障503且不泄密；liveness独立 |
| PD-05 | 服务端request ID、有效traceparent关联、结构化脱敏日志，指标只用route pattern等有界标签、独立ops token保护 |
| PD-06 | 业务audit通过context自动携带请求/trace关联，operator事件可空；离线audit-read只读、有界、明确tenant/global选择 |
| PD-07 | owner/app DB roles分离，运行时最小权限；真实PG拒绝app DDL/开户/授权/ledger写入，允许正常业务事务 |
| PD-08 | 实际构建二进制+dist+容器与生产HTTP/浏览器验证，包含只读根FS和无implicit grant，故障audit回滚 |
| PD-09 | pg_dump/pg_restore隔离演练核对migration/identity/grants/customer/blob/audit与实际下载/登录，保留恢复证据 |
| PD-10 | 原Go/PG/八组浏览器与生成重放继续通过；交付演练进入starter-gate，输出SHA/命令/报告/限制 |

权限：app仅所需legacy SELECT+登录日志INSERT、Starter业务/会话DML、proof/ledger SELECT；部署命令只用owner。
审计检索/备份使用独立operator/auditor，不提供业务用户跨tenant检索API；metrics token与业务JWT分离。
Schema：追加0009_audit_request_context.sql；已有0001–0008不变，库存候选0010，工单service按更新模板重新生成，复用公共AuditEvent及hook；生成源码无手改，其余6文件不变。
部署：真实环境最终需明确目标/域名/TLS/secret引用；PR/发布制品与临时CI可以先自主完成。

验证命令：`bash scripts/verify-backend.sh`、`npm run lint:starter`、
`bash scripts/verify-generated.sh`、`bash scripts/build-starter-release.sh`（两次SHA比对）、
`python3 scripts/verify-delivery.py`（显式GitHub隔离PG/Docker，包含两轮真实前端浏览器）。
CI继续运行原八组浏览器与PG测试，新增delivery并加入starter-gate。
真实staging、容量/高可用/外部collector/告警留到部署目标明确后；隔离CI不替代这些验收。

补充发现：旧模板内联AuditEvent不带请求关联，改为引用公共业务审计类型；verifier显式允许此纯业务依赖。交付CI实际断言工单audit.request_id，模板重放保持7/7、手改0。
