# 动态角色与OIDC：只读影响简报

状态：2026-12-06用户steering覆盖此前“整体退役平台角色”决定。角色设计/验收待修订，PR20保持Draft。
恢复与审计基线：`91a0feaf7b27d1903191d465f8c974183c8aa792`。本报告不实现RBAC、不自动恢复旧产品。

## 可复用事实与边界

| 基线能力 | 可复用部分 | 不能原样带入Starter |
| --- | --- | --- |
| SysAuthority / SysUserAuthority | 角色、用户多角色关联、管理页面列表/选择器概念 | 无tenant列；混入菜单/defaultRouter/DataAuthority关系；不能当tenant/owner授权 |
| sys_authority服务 | 创建/复制/删除、SetRoleUsers及层级检查经验 | global/service聚合依赖；UseStrictAuth=false时层级检查放开；缺Starter统一version+事务审计边界 |
| Casbin role/path/method策略 | 现成角色-权限编辑流程、策略去重经验；引擎可选而非必需 | URL/method与通配路径不是稳定业务permission key；不能由浏览器菜单/API元数据定义可授予权能 |
| adminaccess.Set/Authorize | context Principal、实时启用账号/DB当前角色/策略、独立平台gate、事务审计 | 仅单个active authority_id和旧路由授权模型；不能转换成membership或manager |
| 原角色/用户UI | Element Plus表格、角色选择、API权限矩阵交互可按需提取 | 菜单/按钮配置和角色切换旧链不能自动恢复；角色配置不要求恢复在线导航配置 |

建议职责切分（待设计批准）：开发定义permission key、服务端检查点、资源语义和最大可委派边界；
运行时管理员配置角色-权限、用户-角色。业务有效权限须同时满足live account、实际tenant membership、
角色允许动作及tenant/owner硬范围，列表仍在分页前限制。角色授予不创建membership；manager不因普通角色自动获得，
其管理/委派范围和最大可授予keys必须单独规定。多角色采用union还是active role、平台与tenant角色命名空间、
越权委派/自我提升约束与回填策略尚未决定。

## 当前已删除/保留的影响

- 已删除角色相关Go model/request/response、API/router/service与源码seed；middleware/casbin_rbac、starter_admin、
  utils/casbin_util及adminaccess；前端authority/casbin/authorityBtn API、superAdmin/authority矩阵与user角色分配UI。
  混合sys_user文件还含登录/资料功能：必要认证已提到localauth，不能整文件恢复而重接global。
- 已移除`admin-grant/admin-revoke`：原来授予的是独立platform gate，并非完整角色绑定CLI；
  `legacy-plugins`原来是插件API/menu/dictionary metadata seed，不等于角色管理本身。
  account/grant/member-manager等Starter离线命令仍保留。相关撤销决定现在冻结待修订。
- 原33表SQL/contract及业务0004 SQL字节与checksum均保留；已有库不drop。
  旧库仍有sys_authorities、sys_user_authority、casbin_rule、sys_data_authority_id、authority菜单/按钮表，
  0004仍保留starter_platform_admins/starter_legacy_seeds。
- 新v2安装当前不创建上述角色/平台表，并将sys_users.authority_id约束为0；这不是新scope的最终schema。
  若选复用旧active-role指针，该约束是明确接点；若使用独立role binding，也须设计追加迁移、授权/回填与证明。
  禁止改历史SQL或自动把旧Casbin/角色转换成tenant权限。
- 当前“所有旧角色路由不注册”、角色DTO缺字段/角色CLI拒绝、新库最小schema等验收只说明旧scope快照，
  不能据绿色CI宣称新的动态角色目标已完成。provisioning应检查真实无隐式访问，不以“角色功能必须消失”为前提。

精确基线角色候选路径见 `evidence/cleanup-role-baseline-files.txt`；完整删除/保留清单仍以累计diff为准。

## OIDC / Keycloak兼容

1. **目前不能进入平台角色管理**：当前PR没有这组路由。基线平台边界只接受本地header JWT，外部业务Cookie不够；
   当前oidc.md/AGENTS也明确外部roles不可信、OIDC仅业务域。新管理路由若允许Keycloak，必须显式修改设计/路由合同，
   在统一Principal后执行同一本地平台授权，不是放开旧路由或把IdP token直接交给API。
2. **同一本地角色来源是最小改动选项**：密码和OIDC精确绑定同一个本地账号后，统一查询其live role/binding。
   复用localauth.Authentication(external)的外Cookie优先/失败不回退、逐次introspection、绑定generation、live enabled account，
   对Cookie授权的管理写请求强制Origin；服务端另检查管理key、tenant/委派范围及version/audit。
   登录方式本身不赋予管理权限；禁用账号、撤销绑定或本地角色要有对应拒绝断言。
3. **外部client-role映射仅为可选设计**：若需要，精确按issuer+client-id+角色allowlist映射到本地应用角色，记录来源和映射版本；
   不默认信任realm-admin，不按邮箱绑定，不从外部角色推导tenant membership或member-manager。
   需要先确定本地与外部来源谁权威、冲突/deny优先级、是否允许本地撤销外部来源grant、映射撤销和禁用的处理；不能隐式union后重新授予。
4. **撤销时效不能混同**：当前代码只验证introspection active/iss/sub/client/aud/exp，未读取外部roles。
   active不等于角色变更已刷新。只用本地DB角色可在下一次实际授权检查读取撤销；已通过检查的并发请求仍可能完成。
   若加入外部映射，必须决定可信角色读取来源、缓存/刷新/TTL与故障时行为，并以真实Keycloak测试“旧会话仍active但角色已撤销”场景，
   不能把现有账号禁用4项浏览器测试当作外部角色实时撤销证明。
5. 现阶段不写外部role自动grant。先修订oidc.md、AGENTS/执行合同与测试矩阵，再实现选择的权限来源。

## 建议实施顺序（待父/用户决定）

1. 定permission key目录、平台/tenant角色范围、多角色规则、委派上限及manager边界；修订AC/权限矩阵和OIDC权威来源。
2. 审阅schema/旧数据映射，追加迁移并保留原ledger；先保留恢复依据，不整包恢复旧global管理系统。
3. 构造注入授权服务，统一Principal和实时DB检查；新角色/绑定写入要求version+同事务audit。
4. 提取角色矩阵与账号选择UI，代码声明导航；实现已批准的本地角色管理/受限operator命令。
5. 验证密码/OIDC同角色同结果、陌生tenant/owner拒绝、不能越权委派/自我提升、撤销/故障/审计回滚、旧库升级/最小PG权限。
   只有明确选择外部client-role映射时，再加真实Keycloak角色变化与来源冲突测试。
