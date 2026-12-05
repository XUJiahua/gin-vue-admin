# Independent oracle preparation rereview

Reviewer: b3c101af-3c9d-42ed-a6d1-54bd064c7372

**结论：request changes。`c79e8da7b4ad7926365daafe5669fa5674d94f83` 尚不可冻结。**

前次10项问题的修正已落实到实际代码，可关闭；本次发现一个新的确定性 gate 阻塞，需要冻结前解决。业务实现及完整 gate 仍为 **not_run**。

本次全程只读，没有操作数据库/服务、修改文件、读取 node_modules 源码或启动实现 Agent。

**新增阻塞：P1，新增 Vue 文件必然改写受保护的 tracked 文件，原 gate 会因此失败。**

证据链：

- `allowlist.json:6` 允许新增 `web/src/view/starter/StockReservations.vue`，但整个 allowlist 没有允许 `web/src/pathInfo.json`。
- [Vite 插件第38行](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/web/vitePlugin/componentName/index.js:38) 扫描全部 `src/view` Vue 文件，第52行重写 pathInfo，第77–78行在每次 build 时执行。
- `web/src/pathInfo.json` 是已跟踪文件；固定基线尚无 `/src/view/starter/StockReservations.vue` 条目。
- `scripts/verify.sh:9` 先构建前端，第18行再运行原生成工单回归。
- `server/internal/starter/verifier/verifier.go:195` 检查 tracked source 干净；`scripts/verify-generated.sh:53` 也执行 `git diff --exit-code`。
- [gate-runner.py:32](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/gate-runner.py:32) 的 restore 位于整个 verify 之后，无法挽救已经失败退出的 runner。

**触发方式：**按允许路径添加规定业务页面，保持候选干净，然后运行原 `verify.sh`。构建生成新的 pathInfo 条目，工单 verifier/最终 diff 检查失败；候选又不能提交该修改，否则 allowlist 检查失败。

**修改建议：**冻结前精确允许并提交 `web/src/pathInfo.json` 的必要生成映射，审核其 diff 仅对应新增页面；保留原回归和 clean 检查。不要跳过检查，也不要把末尾 restore 当作解决方案。

前次10项逐项复审如下。“关闭”表示准备代码问题已修复，并非业务运行通过。

| 原问题 | 结论与代码证据 |
|---|---|
| 1. bootstrap 掩盖 grants 遗漏 | **关闭。** `bootstrap.py:37–43` 先撤销新表权限，仅重放候选部署文件，再检查 ACL；`oracle.py:215–218` 单独选择 R11.acl 时同样重放，没有补授。 |
| 2. 镜像缺 C 编译器 | **关闭。** `Gates.Dockerfile:7` 安装 build-essential；提交的 tools-race 日志包含 gcc 版本和实际 race smoke 成功。 |
| 3. evolution bytecode 污染 | **关闭。** Dockerfile第6行、runner第4行及 README第120行均设置禁止 bytecode；预检执行同类动态导入并检查前后 clean。 |
| 4. R04 输入矩阵不足 | **关闭。** 原20项保留，新增3个 case。`strict-inputs.json` 有30条 release/fulfill 坏请求、11条 lotId 请求、3条4097-byte请求；`oracle.py:146–153` 实际逐条发送并检查400及摘要不变。 |
| 5. HTTP/schema 校验不足 | **关闭。** `schema.py:19–39` 严格检查业务 envelope、类型及 SQL 字段一致性；canonical UUID、stocklot sku/available/version 等已进入实际校验。 |
| 6. 分页与权限 fixture 不充分 | **关闭。** `oracle.py:107–118` 使用固定交错 ID，覆盖五种分页组合及 tenant-read；第129–143行补跨租户命令、禁用及撤权端点矩阵。 |
| 7. 成功/并发副作用检查不足 | **关闭。** `schema.py:47–84` 限定允许变化的行/字段，保护旧审计，并匹配成功响应、SQL、actor/tenant/action/resource/requestId；R07/R08实际调用此检查。 |
| 8. UI 结果与刷新断言不足 | **关闭。** `browser.cjs:34–48、64–105` 增加列值、数量3、逐步 SQL/audit、切换清理和冲突刷新网络断言；`ui-proof.py:7–10` 使用共享 transition checker。 |
| 9. trace 覆盖及超时丢失 | **关闭准备缺陷。** 路径包含候选SHA/attempt/时间UUID；第110–121行实现内部截止、trace保存预算及证据哈希。提交日志支持一次预期超时后的 trace 留存；不代表所有浏览器异常均已实测。 |
| 10. 文档/记忆/seed 路径不足 | **关闭。** allowlist 精确补充模块文档、业务记忆、索引及显式 seed 文件；原测试、工单七文件、旧迁移和 oracle 仍未获修改许可。上述新增 pathInfo 冲突另计。 |

本次重点复核的结果：

- **分母正确：**80个唯一 case，原77项无删除；R04为23项，新增矩阵合计44条坏请求；R07/R08仍各十轮。
- **401没有被新 schema 误伤：**`schema.py:24–27` 保留三个既有 adapter envelope。我实际运行了无数据库的本地检查，三种401均接受。
- **404区分正确：**仅显式 `unregistered=True` 接受空404或 Gin文本；业务404必须 JSON、code404、data null。实际本地检查确认业务404拒绝空体、纯文本和错误 code。
- **ACL probe 隔离有效：**`acl-preflight.py:6–8` 检查独立 schema/role 不存在，第14行创建 probe 对象，第8行将搜索路径指向 probe，第16–19行分别检验精确、撤权和过宽授权，finally仅清理自己的对象。它验证 checker，而非候选部署文件；候选新表 ACL 重放仍为 not_run。本次没有重跑该 probe。
- **UI locator 与契约相符：**列定位兼容 Element Plus wrapper 和原生 table，使用明确表头及对应 cell；网络断言实际检查请求数量、正文、响应和显式刷新。未发现必然阻止其按契约运行的新错误，但业务页面尚不存在，不能声明四条 UI case 已通过。
- **R09保留真实 HTTP/rollback 验收：**撤销审计 INSERT 后实际 POST，保存前后摘要，finally恢复权限，再执行成功命令。
- **R12仍复用目标断言：**owner缺陷导致 release200 时，原 downgrade-release case失败并保留变更行与审计证据。仍必须核验变体唯一 diff、正常 smoke 和越权回补；任意非零退出不能计为检出。

Docker 预检与最终运行参数的核对结果：

- 实际成功 build 与 README 最终命令均使用缓存 Node24镜像、Go1.27.3 override，并清空同组 proxy build 参数；**不是默认官方 Go1.26.10 镜像构建通过的证据**。Go1.27.3符合约定的最低版本。
- 两者均使用 privileged 外层容器、独立 `/var/lib/docker` volume、只读 oracle bind mount、foundation/evidence mount，没有宿主 Docker socket。
- 预检直接启动 dockerd；最终 CMD 启动 dockerd 后运行 gate-runner。预检没有挂载或验证候选 `/app`，也未运行 Playwright依赖安装、完整回归、delivery host-network容器、Keycloak或 evolution。
- 日志支持嵌套 daemon、race smoke、内部 PG 发布端口连通性和 foundation 导入后 clean，不能扩大解释为完整 gate 成功。
- 原完整回归、工单七文件、PG、UI、Keycloak、delivery、dependencies 均仍保留。foundation evolution仍固定在干净 `12779c4e…`，本地证据不等于 GitHub `starter-gate` 成功。

本次实际执行并通过：

- SHA256SUMS全部 **45项**校验。
- 自包含 validator fault-injection selfcheck。
- 三种既有401、两种未注册404及严格业务404专项检查。
- Python AST、Node语法、两个 shell脚本语法检查。
- case保留/唯一性/分组数量检查及 `git diff --check`。
- 审查结束工作区仍干净。

**未执行：**任何数据库/服务操作、80个业务 case、真实 UI、R12、候选 grants 重放、镜像/预检重跑、完整原 gate、Keycloak、完整 evolution和新CI。

修复 pathInfo 交付冲突并更新冻结哈希后，应再确认该单项；当前不批准冻结。本回复即完整复审结果，未在 workspace 写报告。
