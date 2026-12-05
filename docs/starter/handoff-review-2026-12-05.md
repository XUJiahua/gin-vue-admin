# Issue #14 接手前审查

日期：2026-12-05（Asia/Shanghai）。本次只审查并记录结果，没有实施修复、合并 PR、部署或迁移真实数据。

## 基线与背景

- 交接来源：https://github.com/XUJiahua/gin-vue-admin-v2/issues/14
- 基线 main：`dcac232afb56d17c167840f69864d2765c2ca512`。
- 累计实现：`d358e38b4c21277931133238e89efa94d371a59a`，分支 `fix/starter-runtime-dependencies`。
- 审查范围：`git diff dcac232afb56d17c167840f69864d2765c2ca512...d358e38b4c21277931133238e89efa94d371a59a`，257 个文件；重点追踪边界实现与验证机制，不声称逐行审计了全部代码。
- 已通过 GitHub API 核实 #1–#13 均 OPEN 且依次堆叠，main 仍为上述基线，`protected=false`。这里只记录现场状态，没有修改保护配置。
- 已核实 [CI 47516486637](https://github.com/XUJiahua/gin-vue-admin-v2/actions/runs/47516486637) 对应累计 SHA，14/14 jobs success。

目标是基于成熟 Go/Gin/GORM + Vue/Element Plus 构建 Agent 可通过普通源码、显式权限契约及 Git/PR/CI 交付的企业应用 Starter。不是生产 Agent 控制平面，也没有将所有 legacy 功能租户化。

## 设计判断

总体方向合理，可以沿现有设计继续，无需更换框架或重做底座。

1. 身份和权限分离：本地 JWT/OIDC 适配为 context Principal；业务 membership、逐租户 manager、legacy platform grant 各有独立授权来源。
2. 数据边界落实在服务和 SQL：参考业务及生成工单具有实时 membership、分页前 tenant/owner scope、版本条件更新和事务审计。
3. 生产与开发操作分开：`starterd` 固定生产配置；schema、开户、身份绑定和导入通过离线 CLI；运行角色与 owner 分离。
4. 生成结果是普通源码：verifier 不导入 generator，固定 28 项矩阵及 owner 故障注入真实存在；该工具执行已审阅候选代码，并不构成恶意代码沙箱。
5. 下游采用共同 Git 历史与精确 SHA 锁，避免自动覆盖业务代码；但锁更新仍有下述迁移完整性缺口。

已公开的范围取舍应保留：membership 跨模块共享；撤权没有并发 fencing；附件为 5 MiB 小文件同库；真实 TLS/PG/OIDC/反代、容量、告警和真实业务迁移仍待 staging 验证。不能用合成应用或 CI 成功替代真实产品验收。

## Standards

### S1 / P2：现有协作规则与 Starter 契约未统一

`AGENT.MD:47` 要求分页结构 `{ page, pageSize, total, list }`，`:50` 要求跨栈变更同步 `aiDoc/frontend-backend/`；但 `server/internal/starter/projects/http.go:28–44` 使用 limit/offset 并直接返回 data 数组，生成模板也采用该契约，累计 diff 未更新 aiDoc。

此外，既有分层与 enter.go 规则仍面向 legacy，Starter 已采用独立 internal 包和显式依赖注入。应正式记录适用边界和规则优先级，并更新索引；不宜机械恢复旧全局依赖或为了合规擅自改变已发布的 Starter 契约。

### S2 / P2：对外 API 定义未按现有规范维护

`aiDoc/modules/backend-layer-rules.md:63` 要求每个对外 API 有完整准确的 Swagger 注释。`server/internal/starter/projects/http.go:17` 及 `generator/templates/http.go.tmpl:18` 直接注册匿名处理器，未交付对应 Swagger 定义。Markdown 操作说明不能直接替代机器可消费的接口契约。

应明确 Starter 是否继续生成 Swagger/OpenAPI，或正式修改其适用规范。生产关闭 Swagger UI 与维护接口定义并不冲突。

### S3 / 设计风险：公共授权与审计依附参考业务，重复策略开始分化

projects/workorders 的 access 只查询 membership；attachments/customers 还查实时启用账号，members 又有独立 verified/access。多个模块还依赖 projects 包中的 Membership、AuditEvent 和校验函数。

目前 HTTP 认证适配层会检查实时账号，不能据此断言存在外部越权；这是策略维护和未来服务入口的风险。建议先明确认证适配层与业务服务各自的保证，再将稳定的授权/审计契约移出参考业务包。不要把整套 CRUD 泛化为运行时引擎。

Standards 共 2 项明确规范问题、1 项设计风险；最高 P2，优先统一治理契约。

## Spec

### F1 / P2：record-base 能接受缺失目标新增迁移的应用树

位置：`scripts/starter-app.py:150–158`、`:163–167`。

相关契约：`evolution-task.md` EV-02 的精确锁及所有 migration hash，EV-03 的迁移完整性检查；`evolution.md` 要求 record-base 前目标已合入且预检通过。

`check_upgrade` 比较旧 base 的 migration 与 target/HEAD，并检测新增编号碰撞；`record` 只额外检查 target 在 HEAD 祖先链中。若目标新增 migration 在合并后的应用提交中被删除，祖先关系仍成立，新文件又不属于旧 base，工具就会接受并按 target 写锁。

已在临时独立 Git fixture 复现，未修改真实仓库源码或数据库：

1. target 新增 `0002_second.sql`；应用合入 target。
2. 应用删除该文件并提交。
3. `record(repo, target)` 返回 `starter-record-report/v1`。
4. 提交新锁后，`read_lock` 接受新 base；应用实际不存在该 migration。
5. 再次 `check_upgrade` 才报 `existing migration changed or removed`。

修复应在写新锁前要求 target 的全部迁移路径/hash 与 HEAD 对应内容一致，同时保留下游新增迁移；补删除目标新迁移的负例。该问题不会由工具自动改变数据库，也不代表人工检查和全量 gate 一定无法发现；它是升级元数据门禁的确认缺口。

Spec 共 1 项确认缺口，最高 P2。真实部署、细粒度授权和任意版本自动兼容属于明确未交付范围，不计为实现缺陷。

## 验证证据与下一步

- 本地执行 `PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/tests -v`：7/7 通过；现有测试未覆盖 F1。
- F1 使用现有测试 fixture 在临时仓库独立复现：record 成功、read-lock 接受、迁移文件缺失、下一轮检查失败。
- 本地 `bash scripts/verify-backend.sh`：重试后退出码 0，gofmt 检查、全量 go vet、go test -race -count=1、go build 通过。首次因 Go module 下载 TLS handshake timeout 失败，重试后成功。日志位于 `/tmp/starter-handoff-backend-retry.log`（本机临时文件）。未设置 PostgreSQL 测试 DSN，该通过结果不包含真实 PG 集成。
- 当前 shell Go 为 1.25.7，但在 server 模块中自动选用 Go 1.26.10；Node 24.22.0、npm 11.19.1。
- 本次未重跑 PG、Keycloak、浏览器、delivery/evolution 全套环境；相关成功证据来自上述精确 SHA 的远端 CI。
- 旧仓库 gin-vue-admin 链接经 API 重定向至 gin-vue-admin-v2，属于命名漂移，当前不是运行阻断；后续宜统一文档和 starter remote 元数据。

建议先以独立修复 PR 关闭 F1，并明确 S1/S2 的 Starter 规则，再按依赖顺序审阅和集成 #1–#13。合并仍需明确授权并保留祖先链，设置必需 starter-gate 后在 main 重跑完整 CI。真实 staging 必须另有部署目标与 secret 引用，不能猜测基础设施或迁移归属。

## 后续整改记录

本报告以上内容保留为 d358e38b 的审查快照。用户随后要求按建议继续，范围与验收见
[接手整改任务](handoff-fixes-task.md)：F1 补目标迁移与 HEAD 一致性校验及负例；
S1/S2 通过明确 legacy/Starter 适用范围与接口说明维护规则处理，并不表示 OpenAPI 定义已生成。
S3 仍为后续设计风险，不在本轮重构权限。实现与最终验证以对应修复 PR 为准。
