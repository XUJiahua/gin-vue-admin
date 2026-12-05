# Git-first 模块生成与独立验收

P2 在原有项目模块之外新增离线 `startergen`、`starterverify` 和已生成的工单模块。
生产应用编译普通 Go/Vue 代码，不读取 manifest，不运行生成器。旧上游生成器继续保留，
它不会自动获得 Starter 权限保证。

## 模块输入与边界

`contracts/modules/workorders.json` 使用 `starter-crud/v1`，固定策略为
`tenant-membership-v1`。支持 1–12 个必填字段：有长度限制的 string、可选 string enum、
有上下界的 integer、boolean。创建与完整更新样例必须有效且不同。整数和布尔使用指针 DTO，
区分未提交/null 与合法的 0/false。未知字段、重复 JSON key、尾随 JSON 均拒绝。
暂不支持关系、可空字段、唯一业务键、附件、工作流和按字段/模块授权。

每个候选生成 7 个待提交文件：

| 文件 | 内容 |
| --- | --- |
| server/internal/starter/modules/NAME/service.go | 具体模型、输入验证、Principal、实时 membership、SQL scope、版本、事务审计 |
| server/internal/starter/modules/NAME/http.go | Gin CRUD、4 KiB 输入上限、严格 DTO、HTTP 错误映射 |
| server/internal/starter/migrate/sql/NNNN_NAME.sql | PostgreSQL/SQLite 追加迁移与索引 |
| web/src/api/starter/generated/NAME.js | 静态 API adapter |
| web/src/view/starter/generated/NAME.vue | 具体类型表单、分页、只读按钮与租户切换 |
| contracts/modules/NAME.json | 规范化 manifest |
| contracts/seeds/NAME.json | 显式共享权限 seed 计划，autoGrant=false |

输出另带 manifest.json 和 bundle.json：确定性的 SHA-256 清单，没有时间戳或随机内容。
输出目录必须不存在，祖先不能是符号链接。生成器没有数据库依赖，不修改应用源码或公共注册文件。
操作系统内并发恶意换链不在此开发工具的隔离保证内，候选目录应仅由开发者控制。

## 生成、验收、安装

从仓库根执行，先安装 web 依赖。候选和报告放到仓库外；不要提供生产凭据。

```bash
(cd web && pnpm install --frozen-lockfile)
(cd server && go build -o /tmp/startergen ./cmd/startergen && go build -o /tmp/starterverify ./cmd/starterverify)
# /tmp/workorders-candidate 必须不存在。
/tmp/startergen -manifest contracts/modules/workorders.json -out /tmp/workorders-candidate
# source 要求 tracked 文件无改动；未跟踪文件不参与临时副本。
/tmp/starterverify -repo "$PWD" -candidate /tmp/workorders-candidate -report /tmp/workorders-report.json
```

verifier 独立定义文件 allowlist，拒绝缺失/额外/篡改/符号链接及覆盖公共文件。
它还检查 Go imports：业务服务不依赖 HTTP adapter，候选不能导入全局句柄、认证 claims 或开发工具。
它复制 Git tracked 源码到临时目录，只允许候选覆盖完全相同的文件；新迁移必须追加在已有序号后。
候选代码变更必须使用未安装的模块或以明确的后续代码变更 PR 处理，不提供自动覆盖升级。
例如 `contracts/examples/inventory.json` 的库存模块只在临时副本生成验收，未安装进生产应用。

CLI 发出一个仅包含 import/注册的测试 harness，由独立 acceptance 包运行固定 **28 项**矩阵。
不使用候选自带测试，也不从 manifest 读取预期权限结果。每项用独立 SQLite 或 PostgreSQL schema，
走真实签名 JWT、启用账号、membership、HTTP、业务表与审计表；账号角色为管理员仍无绕过。
用例名称及代码在 `server/internal/starter/acceptance/crud.go`，编译失败/skip/未运行都不能通过。
之后用独立 SFC compiler + ESLint 验证 Vue/JS；完整应用 build 和浏览器由另外的 CI 检查。

报告包含 baseline commit、候选内容摘要、Go 版本、固定分母与每项 pass/fail/not_run。
报告 status 还要求前端检查通过；仅有 28/28 数字不代表整个 verifier 已通过。
报告以 O_EXCL 写入仓库/候选目录外，失败返回非零，临时源码和 DB 自动清理。
验证会执行候选 Go 代码，**不是安全沙箱**；只在无生产凭据的隔离开发/CI 环境运行已审查候选。
源仓库和 verifier 本身属于可信输入；本流程不提供恶意候选对测试进程的防篡改隔离。

通过后审查候选，再把 files 下的普通文件纳入 Git。公共集成步骤有意保留给代码审查：

1. 在 modules/registry.go 与 config/starter.go 中静态声明新模块和配置校验。
2. 在前端 router/index.js 中注册静态路由，标记 meta.starterBusiness。
3. 扩展独立固定验收的注册用例、测试 fixture、浏览器用例与 CI 重放清单。
4. 提交所有源码、迁移、manifest、seed 及验证证据；PR 审查后才发布。

不要用生成器重新覆盖已手工演进的模块，不自动修改 shared router/config；后续变更按普通 Git diff 审查。

## 工单启用与授权

工单模块已安装在 main，开发配置默认关闭。先备份并执行全部追加迁移，再配置：

```yaml
starter:
  projects: true
  modules: [workorders]
```

projects 提供共享 /starter/me 和 membership 发现；unknown/duplicate 模块或不启用 projects
都会在配置校验中拒绝。HTTP 启动仅检查 schema，不自动迁移或 seed。
入口 `/#/starter/workorders` 支持 GVA 登录或已有 OIDC 业务会话；SSO 回调仍落到项目页，
之后可直接打开工单入口。关闭 modules 并回退代码可以停用工单，但保留表和迁移 ledger。

```bash
cd server
go build -o /tmp/starterctl ./cmd/starterctl
# STARTER_DATABASE_DSN 指向明确选择的本地/部署数据库，operator 凭据只用于离线操作。
/tmp/starterctl migrate -driver pgsql
/tmp/starterctl check -driver pgsql
/tmp/starterctl seed -driver pgsql -plan ../contracts/seeds/workorders.json \
  -tenant example -subject 'gva:REPLACE_WITH_EXISTING_USER_UUID' \
  -read own -write own -ack-shared-policy
```

seed 必须声明 **all-starter-modules**，显式提供已有且启用的本地账号和租户，并确认共享策略。
它修改同一 membership，因此会同时影响项目、工单及以后使用此策略的模块。
启用工单后，已有 membership 也自然适用；不能把 seed plan 理解成模块专属授权。
无自动开户、自动授权、production HTTP seed 或隐式管理员权限。

## 重放和证据

```bash
bash scripts/verify-generated.sh
# 可选：把 JSON 报告保留在仓库外一个新的空目录。
STARTER_VERIFICATION_REPORT_DIR=/tmp/starter-reports bash scripts/verify-generated.sh
```

脚本双次生成并比较，逐字节比较已提交的 7 个工单文件；再对工单和未安装库存分别运行 28 项验收。
最后故意删除库存 owner scope 并重新计算 bundle 哈希，要求独立验收报告实际失败，不能只因哈希或文件冲突失败。
这证明该缺陷能被当前矩阵检出，不意味着任意错误都一定能检出。
PostgreSQL job 也执行同一个工单 28 项矩阵。generated job 保存三个 JSON 报告并运行工单浏览器 E2E；
它与其他验证 job 一起进入 starter-gate。当前 main 已要求此检查，复制到新仓库时须独立配置分支保护。

工单生成文件手工修改 **0**；模板之外的集成变更是静态 registry/config/startup、Vue 路由与登录守卫、
离线 seed 命令、测试 fixture/验收/CI。精确范围以 PR diff 为准。本文不将这些集成改动计为自动生成成果。
后续已完成 legacy 管理域治理、专用生产交付和依赖整改，见 [后续路线](roadmap.md)及
[当前依赖说明](runtime-dependencies.md)。初始生成阶段的 65 项 npm 告警属于历史快照。
