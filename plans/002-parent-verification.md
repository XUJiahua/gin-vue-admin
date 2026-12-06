# 002 父协调者关键证据核对

2026-12-06；只读抽查8114d4d2分析快照，未执行清理。

已直接读取并确认：
- README.md 的上游文档/演示/旧clone与启动指引；Starter首页确应重写，不只加顶部提示。
- web/src/main.js全局auth/error导入、router/index.js静态/init与/scanUpload入口、utils/asyncRouter.js全view/plugin glob：旧前端并非已全部无引用。
- starterd/main.go仍设置global并调用initialize.Routers；initialize/router.go聚合router、Swagger、旧管理注册，运行时开关不等于源码包依赖删除。
- acceptance/crud.go依赖global/middleware/model/system/request/utils；verifier导入acceptance。不能在删旧认证后丢掉固定28项政策。
- accountprovision/provision.go查sys_authorities、casbin_rule、starter_platform_admins并锁旧表，需先迁移开户约束再去旧表要求。
- legacyschema/schema.go embed历史SQL/contract并固定ledger；models_test.go依赖旧model/plugin来比较历史schema。可替换测试实现但须保留校验语义。
- verify-fresh-application.py使用registry/config等文本替换；verify-evolution.py保留历史工具链。新runtime后要同步真实安装与Starter自身升级测试，不可将“不兼容上游”解释为取消底座下游升级。
- starter-app.py仓库标识确为旧fork地址，是历史metadata，不代表现在会访问上游。新格式更正与旧lock读取应分开定义。

范围修正：
1. 同意推荐单一Starter产品终态；MCP等指现存旧工具实现，不是永久禁止将来有明确需求的Starter开发工具。
2. schema v2是单独的架构/兼容契约变更，不作为README和前端清理前置。未知是否存在真实部署，不虚构必须迁移的生产实例。实际已有数据库无论是否生产，不得静默drop或重写ledger。
3. 方案6–12工程日和资源/bundle收益都是调查估计，未经构建/运行验证，不能承诺；目录清单不是立即rm授权。
4. PR19已漂移至7e2868da（本次只读head记录，非验收声明），8个web/template/tests/task路径改变，含新增web/src/view/starter/workorders.vue包装页及注册入口变化。清理实施前必须对比8114d4d2到当时PR19最终SHA，保留中文呈现与模板精确重放，不照旧文件数覆盖新源码。

未逐文件确认所有资源候选，也未执行build/DB/CI；静态方案本身的diff --check通过。002是可执行规划，不是清理完成报告。

## 功能价值与删除代价补充

用户要求说明被删代码的价值后，父明确收紧：目录组是候选范围，不是功能无价值证明。旧菜单/重复生成链/纯演示页面有明确退役理由；在线账号管理（资料/重置密码）、字典/参数、邮件、分片上传/Excel、富文本/图表/Office等存在独立价值。现有离线开户和Starter附件不等于完整替代。实施每组之前须列出『保留能力/主动退出能力/已有替代/无替代的代价』；有实际消费者先迁移，无消费者示例和依赖可移除。旧管理控制台可退出，但不据目录来源永久禁止这些能力。

后端initialize/global/runtime/auth并非冗余能力本身；目标是搬出必要认证/装配后消除旧依赖。schema历史与Starter自身下游升级仍保留。002正文的“完整退役”应按上述能力矩阵解释，不能扩大为一刀切删除所有可复用功能。
