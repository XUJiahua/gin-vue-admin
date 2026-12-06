# Starter 前端应用

主入口 `/#/starter`。业务账号无需旧菜单或平台 grant；身份及权限仍由服务端实时校验。
保留 `/starter/projects`、`workorders`、`customers`、`attachments`、`members` 深链。

## 接入方式

静态 `web/src/starter/modules/index.js` 显式导入本地 descriptor，一份声明派生路由、侧栏、工作台、标题。
已启用模块与本租户 entry 提示共同决定导航；entry 不授予任何服务权限。`dataAccessible`
是 `dataReadable OR dataCreatable`；读取目标的自定义命令使用 `dataReadable`。manager 独立于 membership。
普通页使用 PageContainer；复杂业务可以用普通 Vue 内容，复用相同应用上下文和生命周期。

生成器产物为 `starter-bundle/v2`、`startergen/v2`，原 manifest `starter-crud/v1` 不变。
新增第八文件 `web/src/starter/modules/<name>/index.js`。v1 bundle 必须重新生成；历史 v1 七文件
升级实验继续使用其固定基线工具，不能把历史证据称为当前 v2 安装验收。
安装需显式改中央 descriptor registry、Go registry/config、starterd 实际模块列表、追加 SQL 与最小 runtime grant。
构建执行静态注册校验；不要手改公共 Layout/guard 或增加中央 HTTP 例外。

## 生命周期

`session/controller.js` 是凭据写入口。Starter 请求独立于 legacy Axios；登录、验证码、SSO、退出均不经旧拦截器。
同 session 任意 view 的401触发整体失效；旧 session 响应不能写 token、退出或弹新会话错误。
非401迟到 view 响应被拒绝。页面本地 requestId 再裁决同视图读取先后。
同窗口认证变更互斥；退出超时进入未知态，必须重试退出，不能自动发替代认证。
HttpOnly Cookie 的浏览器处理不受 JavaScript epoch 控制；跨标签重新聚焦确认本人，未承诺跨标签并行换账号。

应用上下文以 `/me` 和 `/capabilities` 两条 no-store 请求共同提交，Promise 去重。
普通刷新不增加 epoch、不重挂载相同视图；临时503/网络失败保留草稿，锁定操作并提供重试。
确认账号/权限变化清除受保护视图；403重读权限；409保留输入，用户明确刷新后再确认版本。
mutation 不自动重放；响应丢失提示结果未知。

导航守卫是唯一提交点：tenant、侧栏、标签、query 和 history 先确认 dirty，再在成功后同步 URL/tenant/storage/tabs。
全局 tenant 只选资源；服务端仍查 membership。URL及本标签上次选择必须属于本人有效租户范围。
标签只保留入口，不缓存业务数据；关闭当前标签先完成下一次导航，再删除旧入口。

## 旧前端退役清单

| 保留代码 | 当前用途与后续删除条件 |
| --- | --- |
| `pinia/modules/router.js`、`utils/asyncRouter.js`、`api/menu.js` | 旧角色菜单链，已从主 permission/login 完成路径移除；删除前清点旧管理页面和插件引用 |
| `view/layout/index.vue`、旧 header/aside/tabs | 未注册为 Starter 主入口；共享 frame/header chrome 已被提取复用。未承诺旧管理产品兼容 |
| `utils/request.js`、legacy API/view/plugin 目录 | 未迁移旧页面的请求；Starter 不导入其 singleton。迟到401/token不再修改公共凭据；删除前逐项查引用 |
| user store 的 GetUserInfo/legacy display fields | 旧页面引用暂留；Starter 显示本人上下文，不给业务账号伪造 authority |
| 旧后端路由/表/平台授权/Casbin/audit | 本轮不退役；未来迁移或删除需独立权限、数据与引用验收 |

没有永久 LegacyLayoutAdapter。本轮不删除旧业务数据或改写历史迁移、冻结实验与验收 Oracle。
实现与验证台账见 [frontend-application-task.md](frontend-application-task.md)。
