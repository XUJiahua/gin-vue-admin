# 002 清理路径与引用清单

Planned-at `8114d4d270c4a5482abe8a863c20da77a94ae639`。本表是002正文的执行附件；仅只读静态调查。路径由git ls-files展开，入链只提取相对Markdown链接及选定工具路径；没有入链不等于无消费者，AGENT文字路径、模板、运行时注册另见正文。所有“替换后删”均有前置门禁，不授权直接rm整树。

## 文档逐项

| 文件与内容证据 | 判定 | 已发现本地链接消费者（最多6项） |
| --- | --- | --- |
| `CONTRIBUTING.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `README-en.md:1` | 删除/并入中文README或architecture，声明保留 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `README.md:1` | 重写/合并当前Starter职责，保留必要索引 | `README-en.md:14` |
| `aiDoc/README.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/README.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/backend/README.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/backend/api-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/backend/enter-go-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/backend/model-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/backend/plugin-go-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/backend/request-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/backend/router-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/backend/service-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/frontend/README.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/frontend/api-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/frontend/pinia-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/frontend/utils-usage-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/frontend/view-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/plugin/README.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/examples/plugin/full-plugin-example.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/frontend-backend/README.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/frontend-backend/boundary.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/frontend-backend/frontend-rules.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/frontend-backend/frontend-utils.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/frontend-backend/starter-contract.md:1` | 必要保留稳定规则 | `aiDoc/frontend-backend/boundary.md:6`; `aiDoc/modules/starter-boundary.md:31`; `docs/starter/README.md:38` |
| `aiDoc/memory/README.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/memory/business/README.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/memory/business/TEMPLATE.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/memory/business/active/README.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/memory/business/active/starter-frontend-application.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | `aiDoc/memory/business/demand-index.md:5` |
| `aiDoc/memory/business/active/starter-handoff-followup.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | `aiDoc/memory/business/demand-index.md:7` |
| `aiDoc/memory/business/demand-index.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/memory/business/done/README.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/memory/long-term/README.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/memory/long-term/collaboration-patterns.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/memory/long-term/user-preferences.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/memory/project-memory.md:1` | 规则消费者仍在；结项去重复正文/保留稳定偏好 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/modules/README.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/modules/backend-layer-rules.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/modules/module-index.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/modules/plugin-development.md:1` | 改AGENT读取规则后删legacy教学 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/modules/starter-boundary.md:1` | 必要保留稳定规则 | `aiDoc/modules/backend-layer-rules.md:7`; `docs/starter/README.md:38` |
| `aiDoc/relations/README.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/relations/development-workflow.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/relations/licensing-and-branding.md:1` | 必要保留稳定规则 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/relations/repo-profile.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `aiDoc/relations/system-map.md:1` | 重写/合并当前Starter职责，保留必要索引 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `deploy/README.md:1` | 重写/合并当前Starter职责，保留必要索引 | `README-en.md:12`; `README.md:5`; `docs/starter/production-delivery.md:7` |
| `docs/starter/README.md:1` | 必要保留/重写，见正文 | `README.md:3` |
| `docs/starter/account-provision-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/account-provision.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:49`; `docs/starter/legacy-schema.md:43`; `docs/starter/oidc.md:13`; `docs/starter/operations.md:6` |
| `docs/starter/admin-boundary-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/admin-boundary.md:1` | 批3功能退出后删，升级告知合入operations | `docs/starter/README.md:42`; `docs/starter/oidc.md:5`; `docs/starter/operations.md:7` |
| `docs/starter/architecture.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:37` |
| `docs/starter/attachments-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/attachments.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:47`; `docs/starter/admin-boundary.md:5`; `docs/starter/operations.md:95` |
| `docs/starter/customers-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/customers.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:44`; `docs/starter/legacy-tool-trim.md:25`; `docs/starter/operations.md:96` |
| `docs/starter/evidence/npm-production-audit-2026-12-05.json:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/evidence/pnpm-migration-2026-12-05.json:1` | 迁有效合同/摘链接后删；Git历史可追溯 | `docs/starter/runtime-dependencies.md:18` |
| `docs/starter/evolution-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/evolution.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:51` |
| `docs/starter/frontend-application-task.md:1` | PR19结项+合同迁移后删，当前不删 | `docs/starter/frontend-application.md:47` |
| `docs/starter/frontend-application.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:36` |
| `docs/starter/generator-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/generator.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:41`; `docs/starter/operations.md:91` |
| `docs/starter/handoff-fixes-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | `aiDoc/memory/business/active/starter-handoff-followup.md:7`; `docs/starter/handoff-review-2026-12-05.md:86` |
| `docs/starter/handoff-review-2026-12-05.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/legacy-data-inventory.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:45`; `docs/starter/operations.md:96` |
| `docs/starter/legacy-schema-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/legacy-schema.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:48`; `docs/starter/admin-boundary.md:6`; `docs/starter/architecture.md:40`; `docs/starter/operations.md:6`; `docs/starter/operations.md:97` |
| `docs/starter/legacy-tool-trim-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/legacy-tool-trim.md:1` | 批3功能退出后删，升级告知合入operations | `docs/starter/README.md:43`; `docs/starter/admin-boundary.md:3` |
| `docs/starter/members-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/members.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:46`; `docs/starter/admin-boundary.md:5`; `docs/starter/architecture.md:50`; `docs/starter/operations.md:93` |
| `docs/starter/oidc-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/oidc.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:40`; `docs/starter/architecture.md:11`; `docs/starter/operations.md:38` |
| `docs/starter/operations.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:39` |
| `docs/starter/pnpm-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | `docs/starter/runtime-dependencies.md:13` |
| `docs/starter/production-delivery-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/production-delivery.md:1` | 必要保留/重写，见正文 | `deploy/README.md:14`; `docs/starter/README.md:52`; `docs/starter/architecture.md:55`; `docs/starter/operations.md:54`; `scripts/build-starter-release.sh:31` |
| `docs/starter/roadmap.md:1` | 重写为支持/非目标，不作历史路线账本 | `docs/starter/README.md:53` |
| `docs/starter/runtime-dependencies-task.md:1` | 迁有效合同/摘链接后删；Git历史可追溯 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `docs/starter/runtime-dependencies.md:1` | 必要保留/重写，见正文 | `docs/starter/README.md:50` |
| `server/README.md:1` | 删除/并入中文README或architecture，声明保留 | 无Markdown入链；须同时查AGENT文字路径/工具 |
| `web/README.md:1` | 删除/并入中文README或architecture，声明保留 | 无Markdown入链；须同时查AGENT文字路径/工具 |

## 前端整组退役精确成员

共同证据：`web/src/router/index.js:18,28`静态旧入口；`web/src/utils/asyncRouter.js:1`全view/plugin glob；`web/src/pinia/modules/router.js:158`旧菜单装配；`web/vitePlugin/componentName/index.js:39`递归扫描。实际消费者为旧路由/页面/组件相互引用和扫描器，先摘组外边再删除。组工作量M、风险MED、置信度HIGH；组件资产细项仍MED。保留Starter目录和下列共享chrome，不允许删整个view/layout。

```text
web/src/plugin/announcement/api/info.js
web/src/plugin/announcement/form/info.vue
web/src/plugin/announcement/view/info.vue
web/src/plugin/auto/api/autoCode.js
web/src/plugin/auto/api/skills.js
web/src/plugin/auto/view/aiWorkflow/index.vue
web/src/plugin/auto/view/autoCode/index.vue
web/src/plugin/auto/view/autoCode/mcp.vue
web/src/plugin/auto/view/autoCode/mcpTest.vue
web/src/plugin/auto/view/autoCodeAdmin/index.vue
web/src/plugin/auto/view/autoPkg/autoPkg.vue
web/src/plugin/auto/view/installPlugin/index.vue
web/src/plugin/auto/view/pubPlug/pubPlug.vue
web/src/plugin/auto/view/skills/index.vue
web/src/plugin/email/api/email.js
web/src/plugin/email/view/index.vue
web/src/view/about/index.vue
web/src/view/dashboard/components/banner.vue
web/src/view/dashboard/components/card.vue
web/src/view/dashboard/components/charts-content-numbers.vue
web/src/view/dashboard/components/charts-people-numbers.vue
web/src/view/dashboard/components/charts.vue
web/src/view/dashboard/components/index.js
web/src/view/dashboard/components/notice.vue
web/src/view/dashboard/components/pluginTable.vue
web/src/view/dashboard/components/quickLinks.vue
web/src/view/dashboard/components/table.vue
web/src/view/dashboard/components/wiki.vue
web/src/view/dashboard/index.vue
web/src/view/example/breakpoint/breakpoint.vue
web/src/view/example/customer/customer.vue
web/src/view/example/index.vue
web/src/view/example/upload/scanUpload.vue
web/src/view/example/upload/upload.vue
web/src/view/init/index.vue
web/src/view/layout/aside/asideComponent/asyncSubmenu.vue
web/src/view/layout/aside/asideComponent/index.vue
web/src/view/layout/aside/asideComponent/menuItem.vue
web/src/view/layout/aside/combinationMode.vue
web/src/view/layout/aside/headMode.vue
web/src/view/layout/aside/index.vue
web/src/view/layout/aside/normalMode.vue
web/src/view/layout/aside/sidebarMode.vue
web/src/view/layout/header/index.vue
web/src/view/layout/header/tools.vue
web/src/view/layout/iframe.vue
web/src/view/layout/index.vue
web/src/view/layout/screenfull/index.vue
web/src/view/layout/search/search.vue
web/src/view/layout/setting/components/layoutModeCard.vue
web/src/view/layout/setting/components/settingItem.vue
web/src/view/layout/setting/components/themeColorPicker.vue
web/src/view/layout/setting/components/themeModeSelector.vue
web/src/view/layout/setting/index.vue
web/src/view/layout/setting/modules/appearance/index.vue
web/src/view/layout/setting/modules/general/index.vue
web/src/view/layout/setting/modules/layout/index.vue
web/src/view/layout/tabs/index.vue
web/src/view/person/person.vue
web/src/view/routerHolder.vue
web/src/view/superAdmin/api/api.vue
web/src/view/superAdmin/authority/authority.vue
web/src/view/superAdmin/authority/components/apis.vue
web/src/view/superAdmin/authority/components/datas.vue
web/src/view/superAdmin/authority/components/menus.vue
web/src/view/superAdmin/dictionary/sysDictionary.vue
web/src/view/superAdmin/dictionary/sysDictionaryDetail.vue
web/src/view/superAdmin/index.vue
web/src/view/superAdmin/menu/components/components-cascader.vue
web/src/view/superAdmin/menu/icon.vue
web/src/view/superAdmin/menu/menu.vue
web/src/view/superAdmin/operation/sysOperationRecord.vue
web/src/view/superAdmin/params/sysParams.vue
web/src/view/superAdmin/user/user.vue
web/src/view/systemTools/aiWrokflow/index.vue
web/src/view/systemTools/apiToken/index.vue
web/src/view/systemTools/autoCode/component/fieldDialog.vue
web/src/view/systemTools/autoCode/component/previewCodeDialog.vue
web/src/view/systemTools/autoCode/index.vue
web/src/view/systemTools/autoCode/mcp.vue
web/src/view/systemTools/autoCode/mcpTest.vue
web/src/view/systemTools/autoCode/picture.vue
web/src/view/systemTools/autoCodeAdmin/index.vue
web/src/view/systemTools/autoPkg/autoPkg.vue
web/src/view/systemTools/exportTemplate/code.js
web/src/view/systemTools/exportTemplate/exportTemplate.vue
web/src/view/systemTools/formCreate/index.vue
web/src/view/systemTools/index.vue
web/src/view/systemTools/installPlugin/index.vue
web/src/view/systemTools/loginLog/index.vue
web/src/view/systemTools/pubPlug/pubPlug.vue
web/src/view/systemTools/skills/index.vue
web/src/view/systemTools/sysError/sysError.vue
web/src/view/systemTools/system/system.vue
web/src/view/systemTools/version/version.vue
```

## 前端组件待解耦后删除候选

共同证据：`web/src/view/layout/application.vue:37`给出当前共享组件；`server/internal/starter/generator/templates/view.vue.tmpl:44`给出生成页隐式消费者。以下需按正文组外入边检查，非无条件死代码。M/MED/MED。

```text
web/src/components/arrayCtrl/arrayCtrl.vue
web/src/components/charts/index.vue
web/src/components/commandMenu/index.vue
web/src/components/customPic/index.vue
web/src/components/exportExcel/exportExcel.vue
web/src/components/exportExcel/exportTemplate.vue
web/src/components/exportExcel/importExcel.vue
web/src/components/office/docx.vue
web/src/components/office/excel.vue
web/src/components/office/index.vue
web/src/components/office/pdf.vue
web/src/components/richtext/rich-edit.vue
web/src/components/richtext/rich-view.vue
web/src/components/selectFile/selectFile.vue
web/src/components/selectImage/selectComponent.vue
web/src/components/selectImage/selectImage.vue
web/src/components/upload/QR-code.vue
web/src/components/upload/common.vue
web/src/components/upload/cropper.vue
web/src/components/upload/image.vue
```

## 资源：保留/删除待消费者逐项验证

不能因没有同名字符串而删除。`web/src/core/global.js:19`、`web/vite.config.js:33,84`、`web/src/style/main.scss:1`和logo/footer/index.html是隐式消费者。此表全标“待验证”，不是推荐全删。M/MED/MED。

```text
web/public/favicon.ico
web/public/logo.png
web/src/assets/404.png
web/src/assets/background.svg
web/src/assets/banner.jpg
web/src/assets/banner2.jpg
web/src/assets/dashboard.png
web/src/assets/docs.png
web/src/assets/flipped-aurora.png
web/src/assets/github.png
web/src/assets/icons/ai-gva.svg
web/src/assets/icons/close.svg
web/src/assets/icons/customer-gva.svg
web/src/assets/icons/idea.svg
web/src/assets/icons/lock.svg
web/src/assets/icons/server.svg
web/src/assets/icons/warn.svg
web/src/assets/kefu.png
web/src/assets/login_background.jpg
web/src/assets/login_background.svg
web/src/assets/login_left.svg
web/src/assets/login_right_banner.jpg
web/src/assets/logo.jpg
web/src/assets/logo.png
web/src/assets/logo_login.png
web/src/assets/nav_logo.png
web/src/assets/noBody.png
web/src/assets/notFound.png
web/src/assets/qm.png
web/src/assets/video.png
web/src/style/element/index.scss
web/src/style/element_visiable.scss
web/src/style/iconfont.css
web/src/style/main.scss
web/src/style/reset.scss
web/src/style/transition.scss
```

## 后端按包退役精确目录清单

共同证据：`server/cmd/starterd/main.go:72`→`server/initialize/router.go:15,20,83,120,149`；`server/main.go:39`开发装配。先迁正文所列auth/identity/runtime/fixture必需符号，再删；不允许按此表提前rm。L/HIGH/HIGH。以下目录下tracked文件均是范围，新增runtime和auth小包不在删除范围。

| 目录 | tracked文件数 |
| --- | ---: |
| `server/core/**` | 7 |
| `server/initialize/**` | 40 |
| `server/router/**` | 28 |
| `server/api/**` | 35 |
| `server/service/**` | 48 |
| `server/model/**` | 69 |
| `server/plugin/**` | 50 |
| `server/mcp/**` | 26 |
| `server/cmd/mcp/**` | 4 |
| `server/resource/**` | 37 |
| `server/docs/**` | 3 |
| `server/global/**` | 3 |
| `server/config/**` | 32 |
| `server/utils/**` | 69 |
| `server/source/**` | 11 |
| `server/task/**` | 1 |

`server/main.go`单文件在新starterdev可用后删。`server/internal/starter/`只退役正文明确列出的adminaccess/legacytools/legacyseed，其他包不得按命名中的legacy批删。特别保留legacyschema SQL/contract和migrate历史。

## 如何补齐运行证据

每批保存：Go实际tag包图、Vite产物文件表与字节、浏览器network旧API零请求、固定generated28项+mutant拒绝、fresh v2生产安装、两应用升级报告。文档链接图只证明入链，不证明这些测试已跑。实施前对比PR19最终head；新增消费者应先迁移，不能据本快照覆盖Worker修改。
