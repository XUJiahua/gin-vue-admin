# 离线业务账号配置（P3-B2b2a）

完成schema不等于已经创建管理员。现在可从生产profile的空业务库，经过显式账号计划、独立授权，
进入Starter业务页面；无需开放上游bootstrap或legacy管理入口。
命令仅用于operator CLI，不提供HTTP开户、自注册、密码重置或自动角色/租户授权。

## 准备与计划

先用部署凭据完成legacy SQL创建/接管、Starter迁移：

```bash
cd server
go build -o /tmp/starterctl ./cmd/starterctl
# 安全设置 STARTER_DATABASE_DSN，确认目标库；先在隔离环境演练。
/tmp/starterctl legacy-schema-apply -driver pgsql
# 已有库改走 legacy-schema-check/adopt，不自动接管或修复。
/tmp/starterctl migrate -driver pgsql
```

单账号计划最多16 KiB，必须是普通文件；严格JSON、精确字段名，拒绝未知/重复字段。
示意值须替换为审阅过的UUID和姓名，不能把密码或授权写进计划：

```json
{
  "format": "starter-account-provision/v1",
  "uuid": "REPLACE_WITH_EXPLICIT_CANONICAL_UUID",
  "username": "firstuser",
  "nickname": "First business user",
  "mode": "local-password"
}
```

UUID必须规范、非nil；用户名为小写ASCII，字母开头，后续字母/数字/点/下划线/连字符，总长3..64；
昵称1..100 Unicode字符，拒绝首尾空白及控制字符。计划是显式身份分配，工具不按email/name/role猜测、接管旧账号。
已存在同用户名/UUID（包括大小写碰撞、禁用和软删除）必须走已有账号的授权/绑定流程；不通过本命令覆盖。

| mode | 创建行为 |
| --- | --- |
| local-password | 新密码仅从显式环境变量传入；bcrypt保存；不接受JSON或命令行明文密码 |
| external-only | 存空密码，密码登录始终失败；需要后续单独issuer/sub绑定；不自动赋予外部身份 |

## 本地密码账号

```bash
/tmp/starterctl account-check -driver pgsql -plan /secure/first-account.json
# 审阅report的subject、username、mode、status和planSha256。
# 由secret manager注入，或在安全终端读取（不要把真实密码写进命令历史/仓库）：
read -r -s -p 'New account password: ' STARTER_ACCOUNT_PASSWORD
export STARTER_ACCOUNT_PASSWORD
/tmp/starterctl account-apply -driver pgsql -plan /secure/first-account.json \
  -plan-sha256 '<exact-planSha256-from-reviewed-check>' \
  -password-env STARTER_ACCOUNT_PASSWORD
unset STARTER_ACCOUNT_PASSWORD
```

密码为12..72个有效UTF-8字节，禁止控制字符；按字节限制，超过bcrypt边界直接拒绝，不截断或trim。
check不读取密码环境变量且不写库，可使用只读凭据。apply要求精确原始文件SHA，连空白改变也需重新审阅。
CLI只输出单个JSON report；失败非零退出。report、proof和audit不保存明文或密码hash；SQL参数日志在该路径关闭。
数据库的sys_users.password是唯一保存bcrypt hash的位置；外部身份模式该列为空。
操作员仍须保护进程环境、终端/CI secret与数据库备份；没有自动密码恢复或重置命令。

默认只创建启用账号：`authority_id=0`、不关联legacy role，不生成menu/Casbin/tenant/manager/platform授权，
也不使用上游默认外部头像URL。角色0是中性占位，创建前若该角色或相应策略已被占用会拒绝。
目标UUID已有孤儿membership/manager/platform/binding也拒绝，避免开户意外激活预授权；新自增ID已有旧角色关联时回滚。
这些检查不替代清理任意旧表数据或数据库全局唯一性约束。

## 独立授予业务访问

创建后用 `/#/starter/projects` 作为业务入口（不依赖legacy菜单或根路径的管理员首页）。
账号能够通过密码验证，但没有membership时不能访问租户业务。

```bash
/tmp/starterctl grant -driver pgsql -tenant alpha \
  -subject 'gva:REPLACE_WITH_THE_REVIEWED_UUID' -read own -write own
```

随后刷新业务页面。read/write范围由同一份共享membership影响项目、工单、附件等Starter模块，必须独立审阅。
需要成员管理能力时另行显式执行member-manager-grant；需要平台管理时另行审阅独立platform grant与legacy角色/策略。
开户本身不授予这些能力，0占位不能代替配置legacy管理角色。

## 仅外部身份账号

将计划mode设为external-only，check后不传password-env：

```bash
/tmp/starterctl account-apply -driver pgsql -plan /secure/external-account.json \
  -plan-sha256 '<exact-reviewed-planSha256>'
/tmp/starterctl bind -driver pgsql -issuer 'https://REPLACE_WITH_EXACT_ISSUER' \
  -external-subject 'REPLACE_WITH_EXACT_SUB' -subject 'gva:REPLACE_WITH_REVIEWED_UUID'
```

issuer/sub与本地UUID必须单独明确，不按邮箱自动绑定；绑定也不授予租户数据权限。
之后按OIDC文档配置provider及必要的业务membership。真实Keycloak验收现在使用由此工具创建的external-only Alice，
验证其本地密码失败、显式绑定后的OIDC登录与业务流程成功。
启用Starter业务或legacy管理域的部署中，密码认证也读取proof模式；即使旧管理入口意外重置了密码，
external-only仍拒绝本地登录。策略存储故障也拒绝，不回退。若该账号后来出现本地密码，重放会报告credential mode漂移，
不覆盖/清除它来掩盖变化。

## 幂等性、事务与运维边界

业务migration追加`0007_account_provisions.sql`。ledger记录UUID、username、本地ID、模式、语义计划hash、
首次审阅的原始plan hash和时间；全局操作员审计使用tenant_id空串、actor=operator:starterctl、action=account.provision，
resource为gva:UUID，没有密码、昵称或正文。
sys_users创建、ledger和审计在同一事务，故障整批回滚。PG序列递增不回滚，因此失败可能留下ID空隙。

相同语义计划重新审阅后可重放，不再创建/审计；已提交的不同身份或昵称/mode映射拒绝。
已有账号的后续密码、昵称和独立授权不被重放覆盖；不恢复已删除/禁用账号，也不恢复被移除的本地密码。
本地模式重复执行无需新密码；即使传入另一个密码也不会重置。不要把apply当作密码恢复工具。
status为ready、provisioned、already_provisioned、already_disabled或already_deleted；硬删除/身份歧义/证明漂移会拒绝。
现有匹配账号没有本工具proof时也不自动“领养”。

PG与legacy schema共用事务部署锁，并在最终碰撞检查/插入期间锁sys_users及中性角色相关表；
SQLite仅允许单operator。两者均应在维护窗口停止其他legacy账号/授权写入。
旧sys_users没有本次新增的全局unique约束，部署锁不能修复已有歧义，也不能阻止未来不受控的legacy或手工SQL写入。
密码登录现在遇到同用户名的多个未软删除账号会整体拒绝，不再任取第一行。
业务认证仍独立逐次验证有效账号、UUID和tenant范围；没有增加管理员绕过。

回退应用应保留账号、provision ledger、业务审计和migration ledger；不得删proof后重新开户或手工改proof来绕过碰撞。
新库如不需要本地密码，优先显式选择external-only，再独立绑定SSO。
本阶段未对实际用户开户或修改凭据；其他旧业务数据归属、高风险legacy功能裁剪和生产密码生命周期治理仍待后续工作。

## 验收

core/CLI/真实Routers测试覆盖只读check、plan/password边界、各种身份碰撞与孤儿授权、精确SHA、
无默认grant、密码/删除/禁用后的幂等重放、audit/ledger故障回滚、external-only和歧义密码登录；PG16重跑。
新增provisioning浏览器job启动空的生产profile业务库，使用独立CLI进程配置账号，再登录、验证无授权、独立grant并完成CRUD。
Keycloak实际外部身份流程和原六组浏览器继续回归。全量Go、lint/build、生成重放和provisioning均进入starter-gate。
