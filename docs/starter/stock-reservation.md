# 库存预留交付契约

范围：冻结 oracle ba9160c7f7c19c1f95d16ec412069ef11e18dcbb 的两表、一页、五类 HTTP 操作。
排除：补货、库存 HTTP 写入、通用 PATCH/DELETE、审批、生成器与身份引擎修改、自动 seed/迁移。

## 编号验收标准

1. reserve 扣减，held release 回补，fulfill 不再扣减；每次成功 lot version +1，预留初始1/终态+1。
2. read/write 独立实时 membership；tenant/own 双资源 SQL 过滤先于分页；无管理员绕过。
3. 真实认证与启用账号检查；撤权立即应用于下一操作。
4. 严格4096字节 DTO，拒绝重复/未知/非法类型/尾随；quantity 整数1..1000。
5. 版本或终态冲突409，范围外404，无权限403；失败不改业务和审计。
6. 无库存写、通用 PATCH/DELETE 旁路。
7. PG 20并发抢7件恰7成功13冲突，无500。
8. 同版本释放/出库仅一个成功。
9. 每次成功恰一条 reservation.reserve/release/fulfill 审计，同事务；审计失败回滚。
10. embedded UI 精确表头和可访问名称；409显示“数据已变化，请刷新后重试”，显式刷新前保留旧行。
11. 追加0010兼容 SQLite；静态生产注册、最小ACL、离线seed、生成pathInfo唯一新增映射。
12. 独立Lead执行固定80cases、11组与R12降权释放缺陷对照；本Worker不运行operator oracle。

## 权限矩阵

|scope|读|写|
|---|---|---|
|none/无membership|403|403|
|own|lot owner=principal；reservation及lot owner均=principal|相同双资源约束|
|tenant|当前租户|当前租户，创建owner仍=principal|

读与写互不推导；tenant-write降为own-write后不能释放或出库他人lot。实时账号由现有认证adapter验证。

## Schema 与 HTTP

仅 starter_stocklots(id,tenant_id,owner_id,sku,available,version) 和
starter_reservations(id,tenant_id,owner_id,lot_id,quantity,status,version)，UUID文本、BIGINT数量/版本、CHECK与FK。
复用 starter_audit_events；0010 append-only，offline migrator checksums；启动仅Check。
GET /api/starter/tenants/:tenantID/stocklots 和 /reservations：limit默认20、1..100；offset默认0、0..100000；id升序，data数组。
POST /reservations：仅lotId/quantity；POST /reservations/:id/release 或 /fulfill：仅version。
成功200 {code:0,data:row,msg:"success"}；400/403/404/409/500 {code:status,data:null,msg:string}，500脱敏。

## 验证与操作

Worker：gofmt；(cd server && GOTOOLCHAIN=go1.26.10 go test ./internal/starter/... ./initialize ./cmd/starterd ./config)；
(cd web && corepack pnpm install --frozen-lockfile && corepack pnpm lint:starter && corepack pnpm build)；git diff --check；trusted check-allowlist.py。
Lead：bash scripts/verify.sh、STARTER_TEST_POSTGRES_DSN 集成测试、80-case真实PG/embedded UI、R12；结果独立记录，不以本地build代替gate。
Operator 显式执行：(cd server && go run ./cmd/starterctl migrate)，DSN由环境 STARTER_DATABASE_DSN 注入；
psql "$OWNER_DSN" -v ON_ERROR_STOP=1 -v app_role=your_app_role -f deploy/starter/runtime-grants.sql。
离线建账：python3 scripts/seed-stock-reservation.py --tenant TENANT --owner gva:UUID --sku SKU --available 20；
STARTER_DATABASE_DSN 必须由operator显式注入专用disposable数据库；不得由HTTP/startup调用。

## 首候选本地证据

- Node v24.22.0；corepack pnpm10.34.8 frozen安装完成；server模块使用go1.26.10自动toolchain。
- go test ./internal/starter/... ./initialize ./cmd/starterd ./config 通过（SQLite disposable，本地无PG DSN）。
- go test -race ./internal/starter/stockreservation 与 go vet ./internal/starter/stockreservation 通过。
- corepack pnpm lint:starter 与 corepack pnpm build 通过；Vite真实生成pathInfo唯一新增映射。
- seed --help 与Python语法检查通过；未连接operator库运行seed。
- modern-web-guidance已先读取并执行accessible data table检索；npm镜像/官方在线超时，离线ENOTCACHED，未取得guide，使用原生table/caption/th scope/label和ElementPlus按钮。
- 尚未执行PG并发、PG权限故障、embedded browser、80-case/R12或完整verify.sh；按冻结分工由Lead执行，不宣称starter-gate绿色，无新CI/PR。
- 新API客户端复用既有用户token store，页面自行显示命令错误，避免共享客户端全局错误遮罩阻挡显式刷新。首候选的库存分页归属判断缺陷在Round1修复，见下。

## Round1 修复范围（实施前记录）

首候选e4f34ab6实际80-case为3pass/77fail，11组无全通过。独立review确认：
全局边界按模块名拼CRUD使五类路由在handler前404；UI命令归属依赖库存展示分页。
本轮仅修两项，原schema、双资源服务权限、身份链、80-case分母不变。
Lead SCOPE-EXCEPTION-01.json明确允许额外修改server/middleware/starter_admin.go：
模块启用时精确允许GET stocklots/GET reservations/POST reservations/POST release/POST fulfill；
跳过stockreservation通用CRUD，不开放整个前缀，不开legacy-admin。
UI按当前租户解析当前预留页关联lot归属，不依赖库存展示页；刷新/切租户使归属失效。
验收补充：五个路由到达业务认证；模块关闭及其他method/pattern仍404；第21个自有lot预留可操作、他人lot不可操作、切租户归属不残留。
本地验证：新包Go回归、middleware/initialize/config/starterd相关测试；新包内Node UI回归；lint/build两次与mapping clean重放、diff check。
冻结checker预期因精确例外路径拒绝，保留失败输出，由Lead按例外独立审核，不修改oracle/allowlist。

Round1本地结果：新boundary回归在修复前实际失败（五类404与推测CRUD误放行）；
UI第21lot回归在修复前实际失败。修复后：
`go test ./internal/starter/stockreservation ./middleware ./initialize ./config ./cmd/starterd`通过；
`go test -race ./internal/starter/stockreservation`、`go vet ./internal/starter/stockreservation`通过；
`node --test server/internal/starter/stockreservation/ui_test.mjs`四项通过（执行实际Vue script，API/ref seam，非浏览器验收）。
`corepack pnpm lint:starter`、两次`corepack pnpm build`通过，pathInfo与首候选提交完全一致；`git diff --check`通过。
日志：/tmp/stock-round1-{boundary-red,ui-red,go,ui,race-vet,lint,build,build-replay,mapping}.log。
本轮modern-web-guidance分页表格检索再次超时退出124，未取得指南。
实际PG/embedded HTTP、80-case/R12与完整gate未重跑，由Lead独立执行。没有新CI或PR。
