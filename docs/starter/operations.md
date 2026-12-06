# 操作手册

工具链 Go1.26.10+、Node24、corepack/pnpm10.34.8、Python3、Playwright Chromium。
从根 README 的全新临时 SQLite 流程开始；生产是嵌入UI的starterd，见 [生产交付](production-delivery.md)。

## 当前 schema 与明确授权

仅对本任务/本应用专用空库安装，operator凭据与HTTP app凭据分离：

```bash
(cd server && go build -o /tmp/starterctl ./cmd/starterctl)
# 显式设置 STARTER_DATABASE_DSN 指向专用空库；开发验证不提供生产连接。
/tmp/starterctl install -driver pgsql
/tmp/starterctl check -driver pgsql
```

已有当前库后续用 migrate 追加，历史SQL/checksum不能改；启动只检查、不建表或seed。
不支持旧产品schema接管、双lineage互通或授权回填，不自动drop。历史文件仅保留字节证明；一次性旧fixture明确重建。
完整备份恢复到独立目标验证后才审阅切换，无自动down迁移。详见 [schema](schema-lineage.md)。

1. account-check/apply 使用精确UUID/username/mode与原文件SHA；新密码只从显式环境变量读取。
2. external-only 再用 issuer/sub 精确 bind；不按email绑定，不信任外部roles。
3. 首位授权仅显式 access-check/apply bootstrap；根 README 中两个有限JSON示例列出全部member、role、profile、binding、Manager。
4. 静态“角色与授权”入口在线管理业务role矩阵/用户分配，行政profile只读；[委派与双管理员流程](roles.md)。
5. grant/seed 只变更已初始化租户的member上限，不授role。Manager另行离线授新→验证→撤旧。

同作用域多角色逐key并集再交membership/动作依赖；无默认超级管理员/active-role/deny。
更新/删除必须同时read，scope交集同快照；授权/审计/version写同事务，最后管理员/自我提升保护在CLI与HTTP一致执行。
客户/附件离线导入保留显式tenant/owner、哈希、幂等证明和审计，不重建旧管理后台。

## 累计验证

```bash
(cd web && corepack pnpm install --frozen-lockfile && corepack pnpm exec playwright install chromium)
bash scripts/verify.sh
```

该脚本含backend全Go vet/race/build、state/lint/Vue build、Starter/应用/角色/五模块/退役API/开户浏览器、
当前生成精确重放、固定28+独立14角色断言、有效receipt owner/漏read/漏role变异体。
报告必须在仓库外，生成验收要求clean tracked源码；候选代码不是恶意代码沙箱。

PostgreSQL专用一次性集群中，账号需CREATE SCHEMA，各例创建/删除独立schema：

```bash
(cd server && go test -race -count=1 ./internal/starter/... ./cmd/starterctl ./cmd/starterd ./cmd/starterdev)
python3 scripts/verify-snapshot-mutant.py --out /absolute/new-external-report-directory
```

执行前显式设置STARTER_TEST_POSTGRES_DSN；PG双连接barrier无sleep，验证单快照与split-key mutant，
以及last-admin竞争。未设DSN不能用SQLite结果宣称PG通过。SQLite真入口还验证每连接FK、连接回收/事务孤儿拒绝。

浏览器后端精确命令 `cd ../server && go run -tags=starter_e2e ./internal/starter/e2e`，127.0.0.1:18888/health；
前端 `corepack pnpm exec vite --host 127.0.0.1 --port PORT --strictPort --mode test`，探测 http://127.0.0.1:PORT/。
默认PORT18080，可设置STARTER_E2E_WEB_PORT选择空闲端口；不结束别的workspace服务、不复用未知fixture。
`STARTER_E2E_APPLICATION=1` 验共享布局/响应式/unknown-auth；`STARTER_E2E_ROLES=1` 验角色真实UI。
真实Keycloak按CI相同fixture启动，discovery200后设置STARTER_E2E_KEYCLOAK_ISSUER执行浏览器：同Principal本地role、撤权、Origin、live账号/introspection，不实现外部同步。

README全新副本用verify-readme.py；当前下游用verify-fresh-application.py与verify-fresh-runtime.py；
真实嵌入最小PG/整库备份恢复用verify-delivery.py；当前两应用业务/permission/追加schema迭代用verify-evolution.py。
具体一次性资源/参数见脚本 --help 与维护文档。dependencies门禁保留完整扫描，不用skip/阈值放宽换绿。

最终同一HEAD完整CI/starter-gate必须通过全部jobs，仍需独立源码review；不自动合并或部署。
