# Starter 前端应用

入口 `/#/starter`，五业务模块及 `/#/starter/access` 静态角色入口在同一Vue共享布局。
`web/src/starter/modules/index.js` 显式导入本地descriptor，一份声明派生路由、导航、工作台与标题。
代码声明不是授权：server capabilities 给出逐namespace最终 E(key)、依赖交集动作、委派profile和管理资格。
entry只投影最终动作；不从membership scope、旧authority、manager提示或角色名字猜权限。
零数据member仍可有管理入口，platform角色可无tenant；平台权限不会产生tenant数据入口。

唯一当前生成格式是starter-bundle/v3、startergen/v3、tenant-permissions-v1；没有旧reader/receipt兼容。
安装还需显式Go Catalog/registry/config、starterd模块列表与PG grant。权限不因生成或导航安装自动授予。
当前各CRUD页面分别按read/create/update/delete最终范围控制，不把可更新等同可删除。
角色编辑用逐key矩阵与完整holder预览，binding未改项保留，dormant重审批显式选择；行政profile只读。

session/controller是唯一凭据写入口；业务client独立于旧Axios singleton。外部Cookie无效不回退；
任何同session迟到401整体失效，旧session响应不能写token/清新会话，非401迟到view响应丢弃。
未知退出结果锁定请求并串行重试，不能自动发替代认证；保留原unknown-auth恢复流程。

/me与/capabilities共同提交。普通刷新/改名不重挂载；实际权限/动作范围/委派fingerprint变化清除保护视图。
503/网络失败保留草稿并锁定提交；409保留输入，用户刷新再预览。mutation不自动重放。
导航守卫在dirty确认后才共同提交URL/tenant/history/tabs/storage，tenant来自有效namespace动作投影。
角色页namespace选择同样经过导航守卫，无第二套active-role。标签保留入口，不缓存业务数据。

原动态菜单、active-role、旧插件/API页面及旧布局链已删除；共享frame/header/aside/tabs已提取到真实消费者。
必要品牌/版权和受保护web/openDocument.js保留；不为保留法律资产重连旧产品。
真实浏览器覆盖主题、320/390/1280/1440响应式、键盘、200%文本、迟到响应/unknown-auth和角色/成员/Keycloak。
