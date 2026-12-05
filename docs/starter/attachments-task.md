# P3-B2a：业务附件与显式 legacy 归属导入

实施前记录：origin/main 新 worktree 快进到 PR #5，独立 stacked PR。
范围：默认关闭的租户附件 API/UI（上传、列表、下载、重命名、撤销）、离线 legacy 本地附件映射导入、
内容/metadata/审计单事务、权限与故障矩阵、SQLite/PostgreSQL/真实浏览器/生成回归。
不包含 legacy 全量 DDL、任意业务记录自动 tenant backfill、S3/远程 URL 拉取、大文件/病毒扫描/预览、生产部署。

| AC | 验收标准 |
| --- | --- |
| AT-01 | attachments 默认 false，启用需 projects；无启动 seed/DDL，无公开静态或 bearer 下载链接 |
| AT-02 | Principal + 实时唯一启用账号 + membership；SQL 先 tenant/owner 再分页；admin/manager 无隐式数据权限 |
| AT-03 | 单文件 1 byte–5 MiB；只接受一个 file part，拒绝未知字段、路径名、控制字符、空/超限数据 |
| AT-04 | 服务端赋 UUID、tenant、owner、size、SHA；内容与 metadata/actor 审计同一 DB 事务，失败无孤儿数据 |
| AT-05 | 下载每次授权，校验内容 size/SHA 后记录访问审计；强制 attachment/octet-stream/nosniff/no-store，拒绝缓存/外部身份绕过 |
| AT-06 | 改名/撤销需当前 version；撤销清除 blob，保留 metadata tombstone，审计失败完全回滚 |
| AT-07 | 写入要求 GVA x-token 或通过 Origin 验证的 OIDC 会话；环境 GVA Cookie 不能写入 |
| AT-08 | legacy 行没有 tenant/owner，必须显式 plan：source+legacyID+key+tenant+owner+name+size+SHA；不按 URL/email/role 猜测 |
| AT-09 | check 只读；apply 要求原始 plan SHA；有界本地 root 读取、拒绝逃逸/非 regular/内容漂移；不 fetch URL |
| AT-10 | 整批 metadata/blob/import ledger/audit 原子；重复相同 entry 幂等；改映射拒绝；已撤销目标不被重放复活；源 DB/文件不改 |
| AT-11 | API/UI 与离线迁移真数据 fixture、权限/事务/输入/迁移验证经 PostgreSQL，原五组浏览器与新附件套件和生成重放入 gate |

权限：读 none/own/tenant、写 none/own/tenant 沿用共享 membership；只读可下载，不可上传/改名/撤销。
附件管理员不另造角色；platform/成员 manager 必须另外获得数据 membership。创建 owner 只能是当前 Principal。
导入仅 operator CLI，owner 必须为已有唯一启用 GVA 账号且在目标租户已有读取 membership；不自动开户/授权。

Schema：追加 0006_attachments.sql，metadata、BYTEA blob、显式 import ledger；单文件 5 MiB，单导入批次 25 MiB/100 项。
SQLite 支持 BYTEA 列存储 blob；PostgreSQL 使用原生 BYTEA。前 0001–0005 不改，工单生成源码不改，库存候选顺延 0007。
检查命令与报告约定在 attachments.md；所有验证只用 disposable DB/文件，不对实际用户数据执行导入。
