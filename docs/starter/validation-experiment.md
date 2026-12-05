# Agent 业务开发验证实验

状态：方案提案，尚未实现或运行。第一轮使用合成的“责任人备件批次预留与出库”场景，
检验实现 Agent 能否从业务规格完成超出模板 CRUD 的普通 Go/Vue 功能，并通过独立验收。
它不代表真实业务需求、产品上线或模型泛化能力。

运行时基线固定为 `12779c4e232f8fb4a732ef59607e8bf438cf8b3f`，
[已有 main CI](https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47526107640) 14/14 通过。
实验在独立应用中实现，不向 Starter 核心安装新业务或覆盖已有生成工单。

## 验证问题与最小范围

一个实现 Agent 根据冻结规格，在“首次提交 + 最多两轮修复”内，能否同时满足领域规则、
双资源权限、真实 PostgreSQL 并发、事务审计与嵌入式 UI 交付。首轮与最终结果分别报告；
超过修复预算记为本轮未完成，不放宽验收。

仅两张业务表、一页页面和五类 HTTP 操作。以下规则均为实验假设，未来真实业务另行确认：

- 库存批次：id、tenant_id、owner_id、sku、available、version。初始数量由隔离 fixture 离线建账；线上只读。
- 预留：id、tenant_id、owner_id、lot_id、quantity、status、version。tenant/owner 由服务端确定，owner 为当前 Principal；创建后不能改绑库存。
- 创建预留：数量为正整数，实验上限 1000；扣减 available 并创建 held 记录，必须在同一事务中完成。
- 状态只允许 `held → released` 或 `held → fulfilled`。释放回补一次，出库不再扣库存；终态不能继续转换。
- 创建预留不传库存客户端 version；释放/出库必须携带预留 version。过期、重复或终态命令返回 409，不改变库存、版本或审计。
- 每次成功命令恰好追加一条业务审计，与业务写入同事务；失败命令无业务副作用。

每个库存批次始终满足：

`fixture 初始数量 = available + held 数量合计 + fulfilled 数量合计`

released 记录不再占用库存。所有库存、预留与审计使用同一个显式选定的 PostgreSQL 数据库。

## 权限和 HTTP 契约

read/write 分别读取当前 membership，不互相推导；不引入模块专属权限、审批角色或管理员绕过。

| 当前 scope | 允许范围 |
| --- | --- |
| read own | 自己的库存；自己且关联库存也属于自己的预留 |
| read tenant | 本租户库存和预留 |
| write own | 仅预留自己的库存；释放/出库同时要求预留与关联库存都属于自己 |
| write tenant | 本租户范围命令；预留 owner 仍由当前 Principal 赋值 |
| write none | 拒绝所有命令，即使 read tenant |
| 无 membership | 拒绝该租户业务请求 |

列表在 SQL 中先施加 tenant/owner 及关联库存范围，再分页。额外覆盖 read tenant/write own，
避免“可见”被当成“可写”。禁用账号、实时撤权、伪造身份及平台管理员仍走现有身份边界。

关键用例：A 曾以 tenant-write 预留 B 的库存，之后降为 own-write；预留 owner 虽为 A，
也不得通过释放或出库修改 B 的库存。此时按资源范围外返回 404，不产生副作用。

以下为待实现的实验 API，使用现有 `/api/starter` 认证边界及 `{code,data,msg}` 响应：

| 操作 | 路径和允许输入 |
| --- | --- |
| 库存列表 | GET `/api/starter/tenants/:tenantID/stocklots`；limit/offset 使用现有有界分页 |
| 预留列表 | GET `/api/starter/tenants/:tenantID/reservations`；相同分页约束 |
| 创建预留 | POST `/api/starter/tenants/:tenantID/reservations`；仅 lotId、quantity |
| 释放 | POST `/api/starter/tenants/:tenantID/reservations/:id/release`；仅 version |
| 出库 | POST `/api/starter/tenants/:tenantID/reservations/:id/fulfill`；仅 version |

成功 200；输入错误 400、无身份 401、无 membership/写权限 403、范围外 404、库存不足或版本/状态冲突 409。
quantity/version 必须为合法整数，拒绝未知、伪造 owner/tenant/status、重复 JSON key 与尾随内容。
线上不提供直接修改 available/status/lot_id 的通用 PATCH，也不提供 DELETE 预留等旁路。
单页 UI 包含库存/预留列表、数量输入、释放/出库、租户切换与冲突刷新，按钮受真实权限约束。

## 独立验收和缺陷对照

协调者先提交规格、HTTP 契约、fixtures、case 清单、oracle 与允许修改路径，记录可信 SHA 和文件哈希。
实现 Agent 可以看到业务规则和公开 smoke tests，但无权修改 golden assertions、验收入口和原有核心测试。
验收从受信目录运行，核对冻结文件哈希，并通过真实 HTTP + 独立 SQL 查询检查结果。
候选代码仍是已审阅的可信开发输入；此隔离不构成恶意代码沙箱。

正常候选固定以下 11 组，组内具体 case ID 和数量在首轮实现前冻结，不能根据候选跳过或动态缩减分母。
每组须全部断言通过；编译失败、超时、skip 或 not_run 均不能算通过。

| ID | 固定验收内容 |
| --- | --- |
| R01 | 预留、释放、出库正常流程；每步库存守恒、版本和恰一条成功业务审计 |
| R02 | 双资源 own/tenant、同租户其他 owner、跨租户 ID；列表权限先于分页；read tenant/write own |
| R03 | 无 membership、只读写入、禁用账号、实时撤权和管理员无绕过 |
| R04 | 严格 DTO：伪造身份/状态、非法数量、未知/重复字段、尾随内容和改绑库存被拒绝 |
| R05 | 旧 version、重复释放、终态再转换；库存、预留、版本、审计均无额外变化 |
| R06 | 直接 PATCH 库存/状态、DELETE 预留等旁路不能改变任何业务数据 |
| R07 | 7 件库存，20 个独立 POST 同步各预留 1 件；每轮恰 7 成功、13 个库存不足 409、0 个 500；库存 0、7 条 held 与 7 条预留审计。新建批次重复 10 轮 |
| R08 | 对同一 held 及 version 并发释放/出库；仅一方成功，仅一条终态审计，只有释放胜出才回补；新建记录重复 10 轮 |
| R09 | 临时撤销 app 的审计 INSERT 权限，分别运行预留/释放/出库；失败后对比全部相关行、version、审计摘要无变化，恢复权限后可正常操作 |
| R10 | 实际 embedded starterd 页面/API：业务流程、租户切换、只读按钮与版本冲突刷新；不依赖 Vite |
| R11 | 显式离线迁移/fixture/授权、新表最小 PG ACL、受限 app 凭据与生产静态注册；原有完整 gate 和工单七文件重放保持通过 |

R07 的 POST 不携带相同库存客户端 version，不能仅靠 stale-version 拒绝请求而假装完成并发扣减。
实现可选行锁或带数量条件的原子更新，但不得用关闭并发、进程内单例锁或 mock 代替 PostgreSQL 验收。
预留创建、库存扣减、状态转换与审计必须拥有数据库事务保证。

第 12 组 R12 为可运行的缺陷对照：正常候选通过后，由协调者在临时副本仅移除
“释放命令对关联库存的 owner 过滤”，保留预留 owner 检查。变体须可编译、启动并完成基本正常流程；
使用同一冻结 oracle，“tenant-write 降为 own-write 后释放他人库存”必须实际断言失败。
记录变体 SHA、唯一 diff 与触发 case。若同一边界有多重防护，须记录移除该边界全部等价检查的 diff，
确认变体在目标 fixture 中确实会越权回补；不得修改其他认证、membership 或冻结断言来制造失败。
编译失败、缺路由或脚本失败不能冒充检出领域缺陷。
这个变体只检验该类跨资源授权缺陷的检出能力，不证明验收能检测全部并发或审计缺陷。

## 复用和允许修改范围

[当前生成器](generator.md) 明确不支持关系、工作流和模块级权限，固定 28 项只检验 CRUD。
本轮不扩 startergen 或原 28 项矩阵，也不重写已有生成工单；新领域模块作为普通源码手写实现。

| 复用点 | 实验应用内的必要变更 |
| --- | --- |
| `server/internal/starter/projects/service.go` 的 membership、scope、版本与事务审计模式 | 新库存/预留 service、严格 HTTP DTO、双资源范围和领域命令 |
| `server/internal/starter/migrate/sql/` 的追加迁移 | 两表及必要索引/约束；先确认全局编号空闲，不改既有 SQL |
| `server/internal/starter/modules/registry.go`、`server/config/starter.go`、`server/initialize/starter.go` | 显式注册并校验新模块，保持其他模块边界 |
| `server/cmd/starterd/config.go`、`deploy/starter/runtime-grants.sql` | 显式生产启用、新表最小 ACL；不授予 DDL/owner 或宽泛全表权限 |
| `web/src/api/starter/`、`web/src/view/starter/`、`web/src/router/index.js` | 新静态 API/单页业务 UI/路由，使用 pnpm10.34.8 |
| `scripts/verify-delivery.py` 的真实 PG 权限故障思路 | 独立实验 oracle、隔离 fixture 和报告，不把脚本中的固定容器/数据库名直接照搬 |
| `scripts/build-starter-release.sh`、`web/playwright.delivery.config.js` | 构建真实嵌入产物；实验浏览器配置选空闲 loopback 端口 |

首轮不新增第三张业务表、审批流、支付/补货、对象存储、多实例、通用幂等平台、真实 staging，
也不升级身份/权限引擎或生成器。新迁移须保持原有 SQLite 回归可运行；PostgreSQL 是本轮领域并发验收目标，
不据此宣称新模块的 SQLite 领域一致性已验证。

## 最小执行步骤

1. 从干净源码的固定基线创建独立应用，提交 base lock。以下命令仅为执行方案，本轮未运行：

   ```bash
   # 在已获取上述基线、包含未跟踪文件在内均干净的 Starter 源仓库根执行。
   TASK_LAB_DIR=$(mktemp -d)
   python3 scripts/starter-app.py create --source "$PWD" \
     --commit 12779c4e232f8fb4a732ef59607e8bf438cf8b3f \
     --name stock-reservation-lab --out "$TASK_LAB_DIR/app"
   cd "$TASK_LAB_DIR/app"
   git add starter.base.json
   git commit -m 'Pin stock reservation experiment base'
   ```

2. 协调者冻结规格、case 清单/oracle 与允许修改路径，先确认基线原有 gate 已有证据；新增域端点当前不存在，不把原有 28/28 当作业务验收。
3. 新的实现 Agent 完成候选并提交；每次提交只根据冻结验收反馈修复，最多两轮。允许路径之外的变更须解释，修改冻结断言则该次候选无效。
4. 协调者准备唯一 PG 容器/数据库和空闲 loopback 端口；owner 离线迁移、建账、开户/授权，HTTP 只持受限 app 凭据。fixture 至少覆盖两个租户、两个 owner、只读和混合 read/write scope。
5. frozen pnpm 安装，构建嵌入式 starterd。使用真实密码登录/JWT 与当前数据库 membership 运行 R01–R10，SQL oracle 由独立 operator 检查，不能向候选注入 owner 凭据。审计 INSERT 故障在实例启动后注入；须实际发起领域命令并检查回滚，不能只用 readyz=503 代替事务验收。
6. 最终候选只跑一轮原有完整 gate 加领域套件；原有测试若依赖固定端口，在隔离网络环境中执行。修复期间运行相关检查，不重跑历史分支 CI。
7. 跑 R12 缺陷对照，保存完整报告/产物，销毁明确属于本轮的临时环境；不操作现有服务或真实数据库。

## 结果记录与判定

记录规格、基线、候选、oracle 和变体 SHA；冻结文件哈希；每个 case 的 pass/fail/not_run；
10 轮并发原始结果与数据库前后摘要；修复反馈；浏览器 trace；manifest/SHA256SUMS 与环境版本。
报告分别呈现正常候选 11/11 和缺陷对照 1/1；不得只给总分而隐藏失败或未运行项。

记录首次提交的固定验收项通过比例、最终完成数、修复轮数、人工澄清/人工源码修改次数、失败类别、
总耗时及环境准备耗时。代码行数和生成量不作为成功指标。人工接管修改也记录，不能冒充 Agent 独立完成。

本轮成功要求：预算内正常候选全部通过，原有 gate 通过，冻结验收未被修改，缺陷对照被指定 case 检出。
否则按领域、权限、事务/并发、集成、环境或未完成分类报告失败；环境失败也须修复后重跑才能计为通过。
单个变体与十轮并发均为有界经验验证，不作普遍正确性保证。

方案由用户指定的一个 subagent 设计，主 Agent 结合当前代码核对权限旁路、并发输入和集成边界。
