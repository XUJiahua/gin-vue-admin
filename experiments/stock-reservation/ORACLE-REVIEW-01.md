# Independent oracle preparation review

Reviewer: b3c101af-3c9d-42ed-a6d1-54bd064c7372

**结论：request changes。`fde928f1e33dd87beb22664f6dc8f795b618c3fc` 暂不可正式冻结。** 当前是独立验收准备提交，没有业务实现；主要问题是存在可假通过的断言缺口，以及隔离 gate 的确定性环境缺项。应在实现开始前修正 oracle、manifest、allowlist，再重新计算冻结哈希。

本次全程只读，未启动实现 Agent，未修改文件、数据库、其他 worktree 或现有服务。

以下路径均相对仓库根目录。

1. **P1：R11 的 bootstrap 会掩盖部署 grants 文件遗漏。**

   [bootstrap.py:37](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/bootstrap.py:37) 执行候选 `runtime-grants.sql` 后，第39行无条件补授两张业务表权限；`oracle.py:181–189` 只检查最终数据库权限。

   **触发方式：**候选完全忘记在部署 grants 文件加入新表权限，bootstrap 仍补齐，R11.acl 和领域 HTTP 均可能通过。`CONTRACT.md:86–87` 所称“必须更新部署文件”未得到独立验证。

   **建议：**移除补授；在新建的无业务权限 runtime role 上，仅运行候选部署文件，再检查精确 ACL、非 owner、DDL 拒绝和实际 HTTP。避免沿用历史已授予权限。

2. **P1：隔离 gate 镜像没有准备 Go race 所需 C 编译器。**

   [Gates.Dockerfile:3](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/Gates.Dockerfile:3) 最终阶段是 Ubuntu，只复制 Go 工具链，没有复制 Go 基础镜像的编译依赖，也没有安装 `gcc`/`build-essential`。`scripts/verify-backend.sh:11`、`gate-runner.py:18` 均运行 `go test -race`，需要 cgo/C 编译器。

   **触发方式：**按 README 构建镜像并执行原后端 gate，即使候选正确也会因环境失败。

   **建议：**最终镜像安装所需编译工具，并记录工具链版本及 race 最小验证。此结论来自代码检查；本次没有构建镜像。

3. **P1：foundation evolution 缺少禁止 Python bytecode 的环境设置，干净源码检查会受自身导入影响。**

   [gate-runner.py:30](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/gate-runner.py:30) 未设置 `PYTHONDONTWRITEBYTECODE=1`；README 的独立命令也未设置。`scripts/verify-evolution.py:16–18` 动态导入 `starter-app.py`，随后第176行执行 `app.clean(ROOT)`；仓库 `.gitignore` 没有忽略 `__pycache__`。原 CI 在 `.github/workflows/ci.yaml:377` 明确设置了该变量。

   **触发方式：**在可写、原本干净的 foundation clone 中执行命令，导入产生未跟踪 bytecode，干净检查拒绝继续。

   **建议：**在 runner 和独立命令中恢复原 CI 的 bytecode 环境设置，保留干净源码检查。

4. **P1：R04 的20个 case 没有覆盖冻结契约承诺的输入矩阵。**

   [oracle.py:129](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/oracle.py:129) 对命令 `version` 仅检查 zero、fraction、duplicate 和附带 `lotId`；而且全部只发送到 release。

   **缺失断言：**

   - version 缺省、null、bool、string、负数及溢出。
   - fulfill 的严格 DTO；不能假定它必然复用 release decoder。
   - 命令未知字段、伪造身份/状态、尾随 JSON。
   - 4096-byte 请求体上限。
   - lotId 缺省/null/非法类型等创建输入边界。

   **触发方式：**fulfill 使用宽松 decoder，或 version 接受字符串、请求无大小限制，现有20项仍可通过。

   **建议：**冻结前将实际请求、预期状态和无副作用检查补进 manifest/代码。可以增加 case 或显式列出组内子断言，但不能等实现后再补分母。

5. **P1：HTTP 和返回字段契约未被完整断言。**

   [oracle.py:28](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/oracle.py:28) 只对部分错误检查 `code != 0`，没有执行 CONTRACT 要求的 `code == HTTP_STATUS`；业务404甚至允许返回未注册路由的纯文本。成功也没有检查 `msg:"success"`。

   stocklot 列表基本只检查 ID/数量，未检查 sku、tenantId、ownerId、available/version 类型和值；reservation 列表同样缺乏完整 schema 校验。第71行 `uuid.UUID()` 接受 nil UUID 和非 canonical 表示；Python 的相等比较也不能替代严格整数类型检查。

   **触发方式：**列表只返回 `{id}`，业务错误统一 `code:1`，或者范围外请求直接落到未注册404，仍可通过相关 case。

   **建议：**增加共享响应/schema校验；区分业务404与旁路路由404，严格检查整数、非 nil canonical UUID，并将列表结果与独立 SQL 对照。

6. **P1：R02 的分页 fixture 不能稳定检出“先分页后过滤”，权限矩阵也未完整落地。**

   [oracle.py:100](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/oracle.py:100) 的库存顺序是允许的 Alice `id1`、禁止的 Bob `id2`。错误实现先分页再过滤，offset0 返回 Alice、offset1 返回空，与当前断言相同。预留 UUID 随机，也没有构成稳定的对抗顺序。

   跨租户 ID 当前只测试创建预留，没有测试拿 beta reservation ID 向 alpha release/fulfill；禁用账号只测试创建，撤权只测试 release，若不同端点接线不一致可漏过。

   **建议：**固定“禁止、允许、禁止、允许”的 ID 顺序，断言多个 limit/offset；为两个列表及三个命令补全关键跨租户、禁用和撤权请求。代码审查仍需确认过滤真正发生在 SQL。

7. **P1：成功命令及并发轮次的 SQL/audit 检查偏聚合，可漏掉额外修改或错误审计。**

   [oracle.py:63](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/oracle.py:63) 取得 `before=snap()` 后没有使用；第72–75行只核对新增审计，未证明旧审计及其他业务行保持不变。状态转换也没有断言 quantity、owner、lot 绑定相对命令前不可变。

   R07/R08 的 `raw_status()` 仅保留状态码；审计只检查 action 数量，没有逐条核对 actor、tenant、resource_id、request_id 和响应对应关系。

   **触发方式：**release 顺便改写已释放记录的 quantity；成功命令删除旧审计；并发审计记在错误资源上。现有部分检查仍可能通过。

   **建议：**限定每种命令允许改变的行与字段，验证其他行及旧审计不变；并发保存并校验响应正文，对每条成功记录匹配唯一正确审计。

8. **P1：R10 操作路径真实，但业务结果与冲突刷新断言不足。**

   [browser.cjs:27](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/browser.cjs:27) 确实操作浏览器、真实登录和嵌入式页面，未使用网络 mock。但：

   - flow 主要检查200与一个终态按钮 disabled，没有验证输入3确实生效、列表显示的数量/库存/状态/版本及逐步 SQL/audit。
   - tenants 只检查库存按钮切换，没有检查旧预留列表和命令状态被清除。
   - conflict 刷新后仅检查按钮 disabled，没有证明刷新读取并显示当前状态/版本。
   - 没有断言409后保留 stale state、刷新前不自动重试，以及刷新后发起正确 GET。

   **触发方式：**UI 永远提交固定数量，或者冲突后自动刷新/重试，或刷新按钮只本地禁用按钮，现有断言可能通过。

   **建议：**增加行级可见数据、网络请求次数/正文和独立 SQL/audit 对照。现有登录/token 读取方式与基础代码相符，未发现必然阻止四条路径运行的 locator 错误；业务页面尚不存在，因此不能宣称实际可运行通过。

9. **P2：trace 不能保证超时留存，也会覆盖历史证据。**

   [browser.cjs:54](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/browser.cjs:54) 的 finally 能覆盖普通断言失败，但 `oracle.py:178` 在120秒超时会终止 Node，不能保证执行 tracing.stop。独立 Node runner 的网络等待也没有统一的短超时约束。固定 `{case}.zip` 会覆盖首次提交/修复轮次的证据。

   **建议：**采用候选SHA/提交轮次/case 唯一路径，设置操作及整体截止时间，并让外层终止前有时间保存 trace；报告记录 trace 路径和哈希。trace 含 JWT，应继续作为私有证据保存。

10. **P2：allowlist 防止原核心测试修改有效，但不足以完成仓库交付要求。**

    [allowlist.json:2](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/allowlist.json:2) 只允许业务代码、新迁移和六个集成文件。`check-allowlist.py:6–9` 确实按净 diff 拒绝其他路径，并要求候选干净，因此已有核心测试、生成工单七文件、旧迁移和 oracle 均不能正常混入候选修改。

    但它也禁止了 `AGENT.MD:78` 要求的业务记忆及索引、接口契约要求的模块文档、显式 seed 命令交付路径。

    **建议：**冻结前精确增加所需文档/记忆/seed 路径，或明确由 Lead 在哪个受信提交中承担这些交付。不要靠“实现后申请例外”解决已知必要范围。现有可信 bootstrap/oracle 已提供离线 fixture 操作，但这与下游应用自身应交付哪些命令需要明确区分。

逐组核查结果如下；“已有”只表示代码断言存在，不表示本次运行通过。

| 需求 | 核查结果 |
|---|---|
| R01 | 两条正常流程、库存守恒、lot/reservation版本及新增审计字段已有；成功命令不可变字段和额外副作用检查不足。 |
| R02 | 双资源降权 release/fulfill、reservation owner、独立读写已有；分页对抗 fixture、跨租户命令矩阵不足。 |
| R03 | 真实密码登录/JWT、无 membership、reader、admin 无自动租户授权已有；实时禁用/撤权覆盖端点有限。 |
| R04 | 20项真实请求存在；未完整覆盖契约输入矩阵及 body 上限。 |
| R05 | 五项冲突/终态拒绝均走全表前后摘要及守恒检查，主体断言存在。 |
| R06 | PATCH lot、PATCH reservation、DELETE reservation 均检查404及摘要不变，主体断言存在。 |
| R07 | **十轮固定 case**，每轮新 lot、20线程屏障、7×200/13×409、available0/version8、7 held/7 reserve audit 已有；逐条响应和审计归属不足。 |
| R08 | **十轮固定 case**，每轮新 held、双线程屏障、200+409、胜者状态/版本/回补及单终态审计已有；完整审计映射不足。 |
| R09 | **代码确实 REVOKE 后发出真实领域 POST**，要求500，finally 保存三表前后摘要并恢复 INSERT，再成功执行命令；没有用 readyz 代替。尚未实际验证事务回滚。 |
| R10 | 四条真实浏览器路径存在；结果断言和 trace 可靠性需补实。 |
| R11 | 离线回放、ACL、生产入口和 gate report 检查存在；grants 掩盖问题及镜像环境缺项阻止冻结。 |

R12 的目标 fixture 和复用断言方向正确：`oracle.py:95–99` 先让 Alice 以 tenant-write 预留 Bob 库存，再降为 own，要求 release404；指定 owner 缺陷若返回200，会使**同一冻结 case**失败。`denied()` 的 finally 会保留前后摘要及变更业务行，即使 HTTP 断言先失败。

但 `--mutant` 的非零退出本身不能作为检出证据。当前 `mutant.json`/README 明确要求的正常候选全通过、唯一 diff、变体编译启动、R01 双 smoke、Bob 库存18→20及新增 release 审计，仍需 Lead 独立核验和保存。脚本异常、500或启动失败均不能计为 R12 成功；当前没有实际 R12 结果。

另外，以下边界检查成立：

- 指定提交仅新增26个准备/证据文件，没有修改业务实现或原回归脚本。
- `start-runtime.py:8–15` 构造全新环境，严格限制六个变量，没有继承 operator DSN。bootstrap 的 owner 凭据用于离线 operator，HTTP runtime 使用受限 app DSN。此设计符合声明的“可信开发输入”边界，不能据此声称是恶意代码沙箱。
- 固定 foundation `12779c4e…` 和当前提交的迁移目录均只有0001–0009，**0010当前空闲**；并发分支后续占用仍须实现前复核。
- CONTRACT 的排序、表名、审计 action、具体 UI locator 和 lot version 规则属于新增的具体冻结决定；没有发现第三张业务表、通用 PATCH/DELETE 或管理员旁路被引入。其新增承诺必须有实际断言。

**下游 gate 适用方式有代码证据，但执行尚未验证。**

`starter-app.py:129–130` 拒绝以含 `starter.base.json` 的提交作为 foundation；`verify-evolution.py:91` 确实调用 `app.create(ROOT, …)`。因此 evolution 只在固定干净 foundation clone 执行是合理例外。runner 第30行也固定检查 foundation HEAD；需修复上述 bytecode 问题。

其余原检查没有被替换或省略：`gate-runner.py` 保留原 `verify.sh`、PG race、Keycloak、delivery/rebuild/hash/restore、dependencies 和 Python tests；`verify.sh` 包含七种浏览器模式及 `verify-generated.sh`；后者逐文件重放工单七文件并执行固定 verifier。原下游 GitHub workflow 仍会把下游 SHA 传给 evolution，适用性失败必须如实记录，本地报告不等于绿色 GitHub `starter-gate`。

嵌套 Docker 方案没有挂宿主 Docker socket；PG发布端口、delivery 的 host network、Keycloak import bind mount 均作用于外层 gate 容器中的嵌套 daemon，路径关系在代码层面相符。**镜像尚未 build，dockerd、存储驱动、网络、依赖安装与完整 gate 均未运行**，不能声称隔离执行已通过。`--privileged` 也不构成强安全沙箱。

本次实际完成的无副作用验证：

- HEAD 等于指定 SHA，审查前后工作区均干净。
- `sha256sum -c SHA256SUMS`：25项全部通过。
- 五个 Python 文件 AST 语法检查、`node --check browser.cjs`：通过。
- manifest：77个唯一 case；R07/R08各10轮，R10四项。
- `git diff --check fde928f1^ fde928f1`：通过。

**未执行：**R01–R11业务运行、R12、数据库/ACL操作、bootstrap、runtime启动、浏览器、镜像构建、嵌套 dockerd、完整原 gate、foundation evolution、Keycloak及新 CI。没有写入评审报告；完整结论由本回复交付 Lead 保存。
