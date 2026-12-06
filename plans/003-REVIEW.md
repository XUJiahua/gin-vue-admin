# 003 设计审查记录

本文件记录**设计审查**，不是源码实现/安全验收。原审查对象：
`7c85ed3035dbc07ccb480fd811f267c42fefe0e5`。
父指定 Reviewer `720bde79-899c-4912-9ab2-6993f3c55d86` 阶段结论：**REVISE，2 P1 + 1 P2**。
父已转达用户最高优先级新约束：“目前代码没有真正投入使用，不用考虑兼容性问题”。
因此第1轮修订整体替换复杂稿，不继续叠兼容分支。新稿待父送原 Reviewer 完整复审；Worker不能宣布通过。

## 必修项与处置

| 发现 | 第1轮设计处置 | 实施后独立证明 |
| --- | --- | --- |
| P1-1 复合key多次读取在READ COMMITTED可能混合从未存在的授权：A activate=tenant/read=own，B activate=own/read=tenant | 003§2只公开AuthorizeAll，一条SQL/同一一致快照读全部keys、账号、membership/generation、bindings/role权限；返回一个依赖交集Decision；查行/写均施加它。事务本身不当作充分证明；不以in-flight例外解释混合状态 | PG两独立连接barrier原子切A/B，foreign-owner读/写永远不成功；SQLite依赖交集；service直调+HTTP；故意拆成两次查询的mixed-snapshot mutant必须失败 |
| P1-2 读取/回传原记录的CRUD漏read依赖；customer DELETE泄露phone，attachment DELETE泄露metadata | 003§2逐动作表：所有既有对象update/delete/rename及自定义命令需read+对应mutation，单次求交集；create仅own新行，不能泄露冲突对象。不选blind mutation分支 | 无read则403；read-own/delete或update-tenant及反向组合对foreign-known-ID/version为404；customer phone/attachment metadata不出现在响应，领域无副作用/无成功审计；service与HTTP均测，审计失败回滚；独立“漏read依赖”有效receipt mutant拒绝 |
| P2-3 binding-set完整post-image含糊导致必须掌握别人授予的全部role，常规修改自锁 | 003§3分开对象：role变更覆盖该完整role和全部holders；binding集合hash仅防并发，授权只检查changed binding对应完整role/行政UUID/profile与目标，未改项原样保持；batch单profile覆盖全部changed项 | actor只能委派projects，目标已有别人授customers：增/撤projects成功且customers原样；动customers拒绝并全回滚；越范围/跨tenant/self/行政UUID拒绝；stale集合hash409 |

负例不能被“14+28都通过”替代：保留原28项安全断言，新增上述实际反例与独立mutants；具体套件数量不是安全证明。
barrier测试必须控制真实两个PG连接的提交/读取次序，不靠sleep/放宽超时；assert旧行、审计计数与无泄露字段。一次SQL设计与测试缺一不可。

## 简化建议的采纳

- **单一当前模型：采纳。** 删除membership-v1、三模式、资格snapshot、adopt/激活、manager-only适配、旧角色导入、旧Module零diff、历史receipt/lock读取。一次性fixture明确重建，五Module/README/生成器全部新RBAC。
- **固定行政role/profile：采纳。** HTTP只动态配置business role；行政内容operator-only，有限keys/ranges、canEditRoles/canBindRoles、members ceiling、精确可分配行政UUID。无通用目标表达式/递归模板比较；tenant目标始终有效member。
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

003与CLEANUP-EXECUTION当前scope/10AC一致，旧002仅历史；本文件三项必修逐项有规则和验收。
提交固定新SHA后通知父送原Reviewer复审；父明确继续前不写实现/DDL，不自行宣告通过。
