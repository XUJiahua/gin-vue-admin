# 合成库存预留实验

2026-12-05：冻结oracle ba9160c7f7c19c1f95d16ec412069ef11e18dcbb。
仅库存批次/预留两表、Vue3/ElementPlus单页；普通production starterd静态注册。
read/write独立；预留与关联lot双owner检查；事务扣减/终态CAS及恰一条审计。
离线建账、不增加线上库存写接口；409需显式刷新，保留旧行。
范围、编号AC、权限、schema与操作命令见 docs/starter/stock-reservation.md。
本分支首候选提交后交Lead执行80-case PG/embedded UI与独立review，不push/merge。

Round1：按Lead精确例外在starter_admin.go显式匹配五类业务路由并跳过模块名CRUD；
UI关联lot owner查询独立于展示分页，刷新/切租户失效；服务scope与schema不变。
首候选80-case=3pass/77fail；修复后实际PG/embedded验收仍交Lead。
