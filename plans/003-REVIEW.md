# 003 设计与源码审查记录

当前状态：固定7809df56独立设计APPROVE；固定1e8c5583独立源码Standards APPROVE（0 P1/P2）、Spec REVISE（唯一P2：plan锁后漏revision重校验）。第1轮修复dc3e4de4已完成红绿回归，待父安排Spec定向复审与修复后head完整CI；不自行标源码问题closed。以下设计修订保留当时结论。

以下原记录为**设计审查**，不是源码实现/安全验收；新增独立源码审查见文末。原设计审查对象：
`7c85ed3035dbc07ccb480fd811f267c42fefe0e5`。
父指定 Reviewer `720bde79-899c-4912-9ab2-6993f3c55d86` 阶段结论：**REVISE，2 P1 + 1 P2**。
父已转达用户最高优先级新约束：“目前代码没有真正投入使用，不用考虑兼容性问题”。
因此第1轮修订整体替换复杂稿，不继续叠兼容分支。原Reviewer已归档；父安排接替Reviewer `e843e0da-9210-4b63-8e21-4ba62dea40c5` 对固定 `4f8529bfddc75952225fb6519ef31a12993d90ce` 完整复审，结论 **REVISE：原P1-1/P1-2/P2-3均closed（仅设计），新增P2-4必修**。下面记录第2轮定点处置，待父送该接替Reviewer复审；不表示源码/测试通过。

## 首轮三项处置（接替Reviewer已在设计层closed）

| 发现 | 第1轮设计处置 | 实施后独立证明 |
| --- | --- | --- |
| P1-1 复合key多次读取在READ COMMITTED可能混合从未存在的授权：A activate=tenant/read=own，B activate=own/read=tenant | 003§2只公开AuthorizeAll，一条SQL/同一一致快照读全部keys、账号、membership/generation、bindings/role权限；返回一个依赖交集Decision；查行/写均施加它。事务本身不当作充分证明；不以in-flight例外解释混合状态 | PG两独立连接barrier原子切A/B，foreign-owner读/写永远不成功；SQLite依赖交集；service直调+HTTP；故意拆成两次查询的mixed-snapshot mutant必须失败 |
| P1-2 读取/回传原记录的CRUD漏read依赖；customer DELETE泄露phone，attachment DELETE泄露metadata | 003§2逐动作表：所有既有对象update/delete/rename及自定义命令需read+对应mutation，单次求交集；create仅own新行，不能泄露冲突对象。不选blind mutation分支 | 无read则403；read-own/delete或update-tenant及反向组合对foreign-known-ID/version为404；customer phone/attachment metadata不出现在响应，领域无副作用/无成功审计；service与HTTP均测，审计失败回滚；独立“漏read依赖”有效receipt mutant拒绝 |
| P2-3 binding-set完整post-image含糊导致必须掌握别人授予的全部role，常规修改自锁 | 003§3分开对象：role变更覆盖该完整role和全部holders；binding集合hash仅防并发，授权只检查changed binding对应完整role/行政UUID/profile与目标，未改项原样保持；batch单profile覆盖全部changed项 | actor只能委派projects，目标已有别人授customers：增/撤projects成功且customers原样；动customers拒绝并全回滚；越范围/跨tenant/self/行政UUID拒绝；stale集合hash409 |

负例不能被“14+28都通过”替代：保留原28项安全断言，新增上述实际反例与独立mutants；具体套件数量不是安全证明。
barrier测试必须控制真实两个PG连接的提交/读取次序，不靠sleep/放宽超时；assert旧行、审计计数与无泄露字段。一次SQL设计与测试缺一不可。

## 第2轮定点修订：P2-4目标资格/时点冲突

反例：已开户B无membership，若成员创建也要求目标已enabled，Manager不能首次创建或re-enable；C离职停member留下R的旧generation binding，若共享role检查对所有holders套用enabled目标门槛，R会被正常离职锁死。首次创建成员是当前产品需求，不是历史兼容。

处置落在003§1正常流程、§3操作资格/时点表、§4actor表述与§8 AC6；CLEANUP-EXECUTION同步正常流程/矩阵/AC6：

| 操作 | 定点规则 | 实施验收（service与HTTP） |
| --- | --- | --- |
| 新增/启用tenant binding | live唯一账号 + 精确tenant的enabled member + 当前generation仍为硬要求；actor写前独立授权 | 无member/停member、foreign tenant、越key/range或自绑定拒绝，不能顺带启用member |
| 首次create member | 不要求写前member；目标live唯一账号/精确tenant，actor须写前members依赖/Manager/profile；校验post-image ceiling和全部新增E(p)，不暗授role/Manager | B已开户无member，合法create成功；重复create409；超ceiling/跨tenant/self-raise拒绝，无半成功/成功审计 |
| re-enable member | 目标live唯一账号和现存停用membership，校验version/generation、post-image/新增E(p)；不要求写前enabled | 合法re-enable成功，旧generation binding不活、业务仍拒绝；只有后续合法显式重绑可恢复，stale version409 |
| 编辑role的dormant holders检查 | dormant账号/缺失或停用member/旧generation仍计入报告、潜在raw grants与自提升校验；不能仅因该状态拒编辑；不更新membership/binding资格 | R含离职C的旧binding，合格管理员合法编辑成功，C旧绑定仍不活；完整role超ceiling/跨namespace/共享role自提升仍拒绝 |
| revoke | 目标可disabled/不再member/旧generation；按已存对象定位，不用live账号/有效member门槛阻止撤权 | 合法撤回成功；原role/Namespace/actor委派、version/hash和last-admin保护不豁免 |

以上允许和拒绝路径均验证状态/绑定generation/成功审计数量；注入审计故障，member创建、重启用和共享role编辑均全事务回滚，stale409不覆盖他人写入。并发与单快照/changed-binding范围沿用已closed的三项设计，不在本轮另建授权机制。

当时状态：**P2-4已作设计修订，尚待e843e0da定点复审。** 该轮未恢复兼容路径、未写实现/DDL；后续7809df56批准与实施授权见下文。

## 简化建议的采纳

- **单一当前模型：采纳。** 删除membership-v1、三模式、资格snapshot、adopt/激活、manager-only适配、旧角色导入、旧Module零diff、历史receipt/lock读取。一次性fixture明确重建，五Module/README/生成器全部新RBAC。
- **固定行政role/profile：采纳。** HTTP只动态配置business role；行政内容operator-only，有限keys/ranges、canEditRoles/canBindRoles、members ceiling、精确可分配行政UUID。无通用目标表达式/递归模板比较；新增/启用tenant binding目标须有效member；成员创建/重新启用与dormant holders按第2轮操作资格表处理。
- **enabled+generation：采纳。** 撤成员只换generation，不再额外批量停所有binding，重新启用不自动恢复旧绑定。
- **last-admin统一资格与锁后重读：采纳。** live唯一账号、当前generation、tenant有效member、实际管理keys/完整有限委派；Manager另查。所有保留CLI/HTTP路径调用同一Module，不能留upsert旁路。
- **正常可用路径：采纳。** 003§1展示行政/业务分离、首日bootstrap显式最小业务权、第二管理员批准自身业务升权、单管理员的限制、Manager授新→验新→撤旧。不是以无限自授权修复可用性。
- **capabilities/context：采纳。** 最终E(p)、依赖交集、管理资格与enabled状态来自一致投影；零数据管理member、无tenant的平台入口；fingerprint只反映实际有效动作范围/管理资格，不能继续仅scope/manager推tenant。

## 已无产品要求的旧测试/资产及替代证据

以下是**实施安排**，本轮没有删测试/SQL或写RBAC源码。历史结果在台账按原SHA保留，不能改写成新模型验收。

| 旧项/位置 | 退役原因 | 保留或替代的有效断言 |
| --- | --- | --- |
| migrate的legacy/v2互通/接管与legacy-schema CLI专属测试，历史schema fixture入口 | 无生产库/用户，无双产品升级合同 | 历史SQL字节/checksum证明保留；当前新库独立catalog、索引/约束漂移、未知/篡改ledger、非空install拒绝、append-only检查、PG最小权限/恢复；不自动drop |
| contracts/upgrade-fixture.json及verify-evolution.py冻结旧generator/verifier、历史npm锁/零业务diff路径 | 未使用历史产品不作为当前兼容架构约束 | 当前格式生成两个独立消费者、真实业务迭代、可审查再生成/底座diff；tenant-owner/版本/审计与旧ledger记录不改；新增key默认拒绝再显式授权成功 |
| starter-app旧receipt/lock读取、major1/2调度、7/8/9文件数量断言 | 只维护一种当前完整协议 | 当前format/schema严格校验、完整文件manifest/hash、路径逃逸/遗漏/未知文件/SQL冲突拒绝，精确重放；不依赖固定文件数安全结论 |
| 旧生成模块request路径alias/旧模型类型alias | 无真实历史消费者需求 | 只使用当前guarded client、独立audit Module；生成当前应用生产构建+真实浏览器，不恢复旧singleton |
| 旧授权fixture的manager-only/无role但membership成功 | 原授权模型已被统一RBAC取代 | 全部重建显式roles；无role/membership拒绝、Manager独立、零数据member管理、generation撤权不复活、同tenant foreign-owner/跨tenant、审计失败/版本冲突原断言迁移 |
| 固定28项的旧初始化/当前provisioning期待membership即可访问 | fixture方式不是不可变产品合同 | 28项编号/tenant-owner/readonly/version/audit/签名888负例保留；显式角色fixture；provision账号仍无隐含role/member/manager，真实API403及DB无额外grant；另增Role/read依赖/mixed-snapshot suite |

原安全映射CLEANUP-SECURITY-MAPPING.md在实施时按新入口逐项更新；历史hash只保护字节，不能替代独立schema/catalog或授权证明。

## 复审交付条件

003与CLEANUP-EXECUTION当前scope/10AC一致，旧002仅历史。原三项仅设计closed，新P2-4按不同操作给资格/时点和验收，提交固定SHA后仅通知父安排e843e0da定点复审。
父明确继续前不写实现/DDL，不向Reviewer发消息，不订阅父完成，不自行宣告通过。

## 独立定点复审与实施授权

父明确转达接替Reviewer e843e0da-9210-4b63-8e21-4ba62dea40c5 对固定7809df56a34afed5b7ad1ab6abf019cdfbd2afb5：**APPROVE；P2-4 closed，P1-1/P1-2/P2-3未回退，无剩余设计阻塞**。这是设计批准，不是源码或运行验收。
父已明确授权执行全部10AC；继续当前worktree/分支，累计同一个Draft PR20，不另建叠加PR或workspace。五里程碑按当前契约实施，最终源码review由父安排。


## 实施期测试退役/替代记录（尚非源码独立验收）

| 无生产兼容要求后退役的路径 | 原有效安全目的与当前替代 |
|---|---|
| legacy-schema-* CLI、历史catalog/adopt实现/测试 | 不再有旧产品安装入口；CLI逐项断言unknown且不打开DB，历史SQL/contract hash保留。当前migrate/access/runtime独立catalog、CHECK/FK/唯一索引、checksum、只读startup漂移测试保留并运行。 |
| ExistingMembershipUpgradePreservesScopesAndAddsVersion | 不承诺历史lineage升级；替代为历史表/数据存在时Install/Apply/Check均拒绝且原数据原样，不隐式接管。当前manifest安装、重复迁移、tamper拒绝仍测试。 |
| 开户旧platform-admin/role0/Casbin/orphan numeric authority检测夹具 | 当前schema不存在这些授权表；替代当前access binding孤儿、member/Manager/OIDC绑定孤儿、独立身份碰撞/noimplicit-grant/审计原子性；旧未注册路由/CLI仍明确404/unknown。 |
| minimal sys_users + membership即业务权的fixture | 当前新安装真实账号列/CHECK/唯一性 + 显式审核角色计划；独立重复live账号断言仍用故意损坏的一次性catalog，不能以DB约束代替身份守卫。 |
| DROP audit表造成故障 | 当前detail FK不允许合法运行时DROP；真实写错误注入保持表/已有数据/约束，独立断言拒绝无成功审计、业务/绑定/version/revision完整回滚。 |

集成细化：unchanged binding即使持有旧generation也保持原字节；显式reauthorize才表示重新审批并触发资格/完整role委派/self-raise。此为落实已批准的“未改项保持”和“旧binding不复活”，未引入兼容模式/外部role同步。


实施收尾：退役Starter的LegacyAdmin/LegacySchemaCheck/DevelopmentTools/HTTP Bootstrap配置及无消费者的utils/request历史alias；明确首位access-plan bootstrap仍保留。原生产schema dialect/disable-auto-migrate/prefix/singular安全断言改为当前schema始终适用，旧工具/初始化安全目的仍由真实路由404/CLI不打开DB证明，未skip。Element Plus第三方switch的Enter默认行为会提交表单，恢复组件边界prevent并保留原Enter断言；原生输入不添加多余键盘处理。

## 五里程碑实现与独立反例的本地执行（CI前快照）

实现检查点0a9d7d2b的全PG包race与完整verify通过；0c242e89把真实build-tagged e2e SQLite入口测试加入backend，定向race通过。源码尚未被独立Reviewer验收，下面是Worker运行证据，不能把设计closed升级为源码APPROVE。

| 设计发现 / 关联安全要求 | 当前实际证明 |
| --- | --- |
| P1-1混合快照 | access/snapshot_test.go真实PG两连接barrier；003-m5-snapshot-report.json baseline通过/split-key行为mutant拒绝，无sleep |
| P1-2读取旧记录泄露 | policytest/leaks_test.go service+HTTP customer phone/attachment metadata、无read/双向own-tenant、无副作用及audit回滚；当前漏read有效receipt mutant固定28/28但独立role10/14而失败 |
| P2-3混合来源binding | accesshttp/http_test.go mixed来源unchanged原字节、changed项完整role/单profile batch、越界拒绝与stale409；namespace锁后的原子审计；有效role mutant固定28/28仍被role0/14拒绝 |
| P2-4资格时点 | access/access_test.go与accesshttp/http_test.go首次member/re-enable/旧generation不复活/dormant holder合法role编辑、ceiling/cross-tenant/self/stale/audit回滚；真实members浏览器re-enable→仍403→显式reauthorize成功 |
| last-admin/Manager | service+HTTP第二管理员批准/单管理员限制、全部CLI共用锁、PG两连接最后管理员并发；Manager独立grant→验新→撤旧，无role默升Manager |
| OIDC同权与CSRF | 003-m5-keycloak-final.log.gz真实5项，realm-admin由真实admin API核对；本地角色来源/platform与tenant UI/撤权/live account/Origin/invalid Cookie不回退；外部role同步未实现 |
| schema/当前下游/恢复 | 全部当前迁移自引入字节不变，独立catalog/漂移/FK/CHECK证明、非owner18SQL拒绝与23表恢复；fresh嵌入下游、两当前下游84/84和真实业务permission迭代，不恢复旧历史兼容 |

source逐项归属、原始log SHA和lossless gzip见evidence/003-m5-evidence-index.json。旧测试退役原因与安全替代仍适用；新模型并未只删测试或放宽超时。最终新head CI与源码独立审查由PR20 Checks/父安排的review继续记录。

## 最终源码独立审查，第1/2轮修复（父转达，2026-12-06）

固定审查范围91a0feaf→1e8c5583136688e9703213f48a6d2ebf4bf9fddb：Standards e25495b3-a0e7-4141-bcad-8f6391e5a4d1 **APPROVE，0 P1/P2**，核实62证据及历史SQL/保护文件hash；Spec/10AC 883c89bd-7b30-4e4a-aae9-09aef34829f6 **REVISE，唯一P2**。Worker未联系/创建reviewer，未将设计closed当源码批准。

P2反例：RunPlan在Namespace锁前读取revision R并检查ExpectedRevision；另一连接OperatorManager持锁撤销Manager B。旧计划等待锁，锁后读到R+1却继续应用，将B复活。SHA校验/last-admin均不能补该陈旧覆盖。`access-check`共用该路径，也会错误返回可应用。

先仅添加回归、未改实现，在1e8c5583真实PG两连接运行：`go test -race -count=1 ./internal/starter/access -run TestPlanRejectsRevisionChangedWhileWaitingForNamespacePostgres -v`。barrier要求writer先持Namespace行锁、reader通过preflight后实际等待，writer在同连接查询pg_locks确认reader有未授予锁再撤销/提交，**无sleep**。check错误成功；apply错误成功、B重新enabled，并多出revision/成功audit。原始失败log、当时完整test字节与source/命令/exit1/SHA在003-review-r1-*中先持久化，未改旧证据。

修复实现提交**dc3e4de44fb2d406cc46b7645653d8b03b5d21b8**：保留锁前快速拒绝，锁后再次比较ExpectedRevision及bootstrap状态，冲突整事务回滚。首次创建仅允许bootstrap+expected0，事务插入的初始row必须锁读revision1；不把expected0误当existing row revision。仍沿用现有PG创建advisory锁，不新增兼容状态/授权功能/DDL。

最终固定实现上`go vet ./internal/starter/access`及`STARTER_TEST_POSTGRES_DSN=... go test -race -count=1 ./internal/starter/access -run 'TestPlan|TestConcurrentFirstBootstrap' -v`通过：旧check/apply均Conflict、B仍撤销、无该计划成功audit/额外revision；真实两连接首次bootstrap竞争一成功一Conflict；SQLite preview/审计故障无残留Namespace/role/audit，重复bootstrap及匹配revision但已bootstrap也Conflict，过期Manager计划不覆盖。SQLite与PG的access/accesshttp/members/runtime/starterctl五包全race通过。原28/14及其他有效断言未删除或放宽。

同类路径只读核对：Mutate先space(lock)再检查ExpectedRevision并计算preview hash；OperatorMember/OperatorManager先锁Namespace再读取目标/version；成员HTTP最终调用Mutate。它们不共享RunPlan的锁前权威校验缺口，无须改动。RunPlan的check/apply共用修复，预览冲突时space内部revision写也整事务回滚。

源码变化仅plan.go锁后校验与新回归；schema/权限矩阵/最小runtime grants/认证/UI/生成协议不变，pg_locks只供本地一次性测试使用，不增生产权限。[原始红绿证据索引](evidence/003-review-r1-evidence-index.json)。修复后最终head须完整CI；旧1e8 CI仅归旧head，不套用。父收到固定修复head后交Spec reviewer定向复审，必要核Standards增量；当前P2处于**Worker已修复/待独立复审**，不自标closed。
