# 统一 pnpm 交付链

用户在接手整改后明确选择统一回 pnpm，固定 `pnpm@10.34.8`。
独立 stacked PR 基于 #15 `133ccfa09de67fb05368f54a93ce24108a55dbcd`。

范围：导入并审阅 pnpm 锁；CI/本地验收/嵌入式 Go 发布入口/依赖审计/升级演练与当前操作文档统一；按用户后续明确指令退役旧部署形态；保留旧应用按旧 npm 锁安装的能力。
排除：框架升级、无关依赖升级、权限或 schema 变化、合并/部署/真实数据迁移。历史任务和审计证据不改写成 pnpm 运行结果。

| AC | 验收 |
| --- | --- |
| PN-01 | packageManager 精确固定 10.34.8，仅保留 pnpm-lock.yaml；install --frozen-lockfile 不改锁；审阅从 npm 导入的版本变化 |
| PN-02 | CI 缓存/安装/Playwright、Makefile、verify/build 脚本采用固定 pnpm；lint/build/业务浏览器与生成重放通过 |
| PN-03 | pnpm audit --prod 及完整 audit 原始报告保留；生产 high/critical 或 registry/格式错误拒绝，无忽略名单 |
| PN-04 | 旧 P3 应用按各自 npm 锁安装，合并当前目标后按 pnpm 锁重装；两个应用 112 项矩阵、业务文件与数据/审计保留、全量编译通过 |
| PN-05 | 当前 SHA 的全部 CI 包括真实 PG/Keycloak/生产恢复、真实嵌入前端的 Go 镜像验收与 starter-gate 通过；文档明确当前入口和历史边界 |

权限矩阵：仅开发安装和构建执行显式批准的依赖脚本；审计只读 registry；临时 Git/SQLite/PG/容器均隔离。无业务权限修改。
Schema：无 migration/seed/ledger 变化。历史 lock 与旧审计制品在 Git 原提交中保留。
验证：Python 工具测试、pnpm frozen 安装、`bash scripts/verify.sh`、依赖审计、完整 CI；真实环境部署不在范围内。

后续用户明确要求不再考虑上游兼容：生产统一嵌入式 starterd、开发 Vite+Go；删除 CentOS7 二合一、独立 Nginx 前端、legacy server Docker 以及依赖这些形态的旧 Compose/Kubernetes 模板。Makefile 的 build/image/images 统一调用当前 Starter 构建链，不创建真实环境资源。历史应用 npm→pnpm 验收属于本项目升级契约，继续保留。
