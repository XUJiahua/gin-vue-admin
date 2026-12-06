# 离线模块生成与独立验收

生产只编译普通Go/Vue源码，不读取manifest、不运行生成器。离线startergen/starterverify使用
starter-crud/v1 manifest、tenant-permissions-v1、startergen/v3与starter-bundle/v3；只读写一种当前格式。
支持1–12个必填受限string/enum/integer/boolean字段；指针DTO区分null/缺失和0/false，未知/重复/尾随JSON拒绝。

每候选生成9个普通文件：Go service.go/http.go/permissions.go、追加SQL、Vue API/view/静态module descriptor、规范manifest、显式seed计划。
permissions.go声明Spec：CRUD key、read/update/delete依赖。服务用身份context与单SQL AuthorizeAll/单Decision，
tenant/owner在分页前；update/delete前读和写相同交集、version与事务审计。无平台/角色/manager隐式绕过。

```bash
(cd web && corepack pnpm install --frozen-lockfile)
(cd server && go build -o /tmp/startergen ./cmd/startergen && go build -o /tmp/starterverify ./cmd/starterverify)
# 输出必须不存在；候选和报告位于源码外，source须clean tracked。
/tmp/startergen -manifest contracts/modules/workorders.json -out /tmp/reviewed-workorders-candidate
/tmp/starterverify -repo "$PWD" -candidate /tmp/reviewed-workorders-candidate -report /tmp/reviewed-workorders-report.json
```

bundle含完整文件清单和SHA，输出确定性、无时间戳；拒绝额外/缺失/符号链接/公共覆盖，重复生成逐字相同。
verifier独立定义allowlist/import边界，复制tracked源码到隔离scratch，不能导入global/claims/generator/MCP到业务。
新迁移必须追加，已有文件只允许精确相同；已演进模块按普通Git diff修改，不能重新生成覆盖业务代码。
历史SQL字节/checksum保留；九文件数量本身不是安全证明。

固定28项硬上限之外，独立14项role suite检查逐模块/key、无role、read依赖双向交集、跨role并集、撤权、DB故障fail closed。
真实签名JWT/live账号/member/roles/HTTP/审计参与，未运行/skip/编译失败不能通过。
有效receipt的owner/漏read/漏role变异体必须由行为断言拒绝；transport hash完整不等于安全。
PG另外运行两连接barrier混合快照反例和split-key mutant，无sleep或READ COMMITTED假设。
前端经独立SFC编译/lint，再由真实应用构建/浏览器验证。

安装审阅候选后显式提交并接线：

1. Go modules/registry.go的Routes与Catalog同时注册Spec，config接受新模块，starterd真实模块列表显式启用。
2. 前端modules/index.js导入静态descriptor，复用Layout/导航/上下文，不加全局auth例外。
3. 追加SQL并明确新表runtime PG grant；离线迁移，不在HTTP startup写schema。
4. access计划列出新key与显式role分配；默认新key无权，membership/grant/seed本身不赋模块权限。
5. 业务自定义动作在Spec列全部requiredKeys；一次AuthorizeAll返回交集Decision约束前读和写，UI用最终actions。

如新增activate读取旧对象，定义NAME.activate(write)与read+activate依赖；不可先Get再另取宽写权限拼接。
当前下游演练真实验证缺新key403→审阅role更新→成功、foreign-owner404、stale409与审计故障回滚。
不接受历史receipt或冻结旧工具伪装新验证；当前manifest/receipt仍需完整hash校验。

`seed`保留有限离线membership变更（ack-shared-policy）；只变租户数据上限，不创建role、Manager或账号，
要求租户已显式bootstrap、目标live账号，适用最后管理员保护。权限来源与管理员流程见 [角色](roles.md)。
