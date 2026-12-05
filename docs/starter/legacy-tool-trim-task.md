# P3-B2b2b：生产 legacy 数据工具裁剪

实施前范围：origin/main 新 worktree 快进到PR #8；独立stacked PR。
将SQL/Excel模板、URL/分片旧文件、附件分类、版本数据导入导出、旧Token签发、未租户化客户CRUD
限定到 development + development-tools + legacy-admin 三项显式开启；生产不可恢复这些HTTP入口。
同时在路由注册与Engine门禁做防漏；不删源代码/表/用户数据/既有自定义metadata，不增加生产开关。
业务附件、账号、成员、工单、项目及安全的legacy管理能力继续可用。

| AC | 验收 |
| --- | --- |
| LT-01 | 零值/production不注册六个危险namespace；开启legacy-admin也不恢复 |
| LT-02 | Engine对漏注册/后注册的同namespace路由同样404，即使平台授权+有效JWT+通配Casbin |
| LT-03 | 显式development+tools+legacy-admin才注册；依旧要求header JWT、实时平台授权、角色和Casbin |
| LT-04 | 空前缀与/api、多HTTP方法、匿名/cookie/header/平台admin均验证；拒绝无副作用 |
| LT-05 | 不改写已有schema/metadata/权限，不在启动做DDL/seed；安全平台管理与Starter业务未退化 |
| LT-06 | SQLite/PG真实路由、浏览器admin-boundary与其余套件、全量Go/lint/build/生成重放通过gate |

权限：危险namespace不再是生产平台管理员的能力；开发时三项配置与独立平台授权缺一不可。
Schema：无变化。数据：无修改；现有表可离线审阅/迁移；不能把旧客户/文件路由作为租户迁移后门。
后续继续实现客户tenant/owner模块与显式数据导入，不在本PR声称旧数据已完成归属迁移。
