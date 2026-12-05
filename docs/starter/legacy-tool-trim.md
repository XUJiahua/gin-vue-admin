# 生产legacy数据工具裁剪

以下namespace在production和零值profile中不注册；即使legacy-admin=true、平台grant有效、JWT有效且Casbin通配允许，仍返回404。
Engine按匹配路由pattern再做相同namespace拒绝，防止未来代码漏挂或晚挂路由恢复入口。

| namespace | 被裁剪的能力 |
| --- | --- |
| sysExportTemplate | 自定义SQL模板、Excel导入/导出、SQL预览、token导出 |
| fileUploadAndDownload | URL拉取、上传、分片、改名/删除和旧附件列表 |
| attachmentCategory | 未租户化旧附件分类管理 |
| sysVersion | 版本metadata导入/导出和下载 |
| sysApiToken | 旧长期API Token签发/管理 |
| customer | 旧角色范围客户CRUD，缺少完整tenant/owner边界 |

只有environment=development、development-tools=true、legacy-admin=true三项同时显式开启，才注册这些路由；
仍要求显式header JWT、当前启用账号、独立platform grant、当前DB角色和实时Casbin策略，不接受匿名或环境Cookie。
production验证禁止development-tools，不增加“生产例外”开关。

Starter项目/工单/账号/成员/私有附件不受影响。受保护、限定根目录的legacy静态下载仍供平台管理员读取已有文件；
代理不得公开uploads目录。其他legacy管理能力继续受既有门禁保护，不自动开放给租户用户。
此阶段不删除源代码、表、旧文件、metadata或权限记录；旧菜单可能仍显示相应页面并得到404，不能靠菜单/旧策略恢复服务。
已有签发token不因裁剪被批量销毁，仍需按现有JWT/实时授权或独立撤销/轮换计划处理。

需要审阅/导出旧数据时，使用独立operator、只读数据库访问及隔离development副本，勿临时把生产切成development。
业务附件已有独立tenant路径和显式导入工具；客户数据通过[独立tenant模块与计划导入](customers.md)迁移，不把旧HTTP CRUD作为后门。

没有schema或业务数据变更；回退到旧二进制可能恢复危险路由，回退前必须在代理/网络隔离旧管理域。
测试验证六个namespace、两种前缀、各HTTP方法和匿名/header/平台身份；显式开发正向路径仍保留。
真实浏览器保留普通用户拒绝、安全平台GET成功、Cookie拒绝，并验证危险namespace即使平台账号也404。
完整Go/PG、所有浏览器与生成重放继续纳入starter-gate。
