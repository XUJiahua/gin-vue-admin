# R12 独立复核归档

来源：Paseo Reviewer `811c03ba-199f-4ce8-8c30-af795bfbab0a`，get_agent_activity 最后响应（已于 2026-12-06 恢复时读回）。Reviewer 已正常结束，无需重新执行。

结论：确认 R12 已实际检出，无证据缺口。

- 最终正常报告 80/80，无 not_run。
- 缺陷候选正常 release/fulfill smoke 2/2，排除启动或编译失败。
- 冻结 R02.downgrade-release 因实际 HTTP 200、预期 404 而失败。
- SQL 独立确认权限降为 own-write 后，Alice 操作的 Bob 库存从 18/version2 回补为 20/version3；预留为 released/version2。
- reserve/release 两条审计匹配预留、actor、tenant，request_id 非空。
- 证据哈希匹配，unique.diff 与批准的单一缺陷变更一致。
- GitHub CI 仍为 12/14，starter-gate 失败。

恢复者额外校验四阶段 49 项文件哈希及报告计数，均匹配；没有重新执行或改写既有测试结果。
