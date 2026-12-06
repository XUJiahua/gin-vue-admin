# Starter复制与升级（P5）

Starter沿用普通Git共同历史传播更新。`contracts/starter.json`声明独立Starter major=2（保留历史major1 lock读取与显式升级）、
`starter-crud/v1`与`tenant-membership-v1`；它不是独立Go库发布号，也不代表任意上游升级均兼容。
上游模块名/Apache版权保持，后续fork更新先进入此底座的隔离PR与全套gate，再由各应用审阅吸收。

## 创建应用

先在干净源码仓库选定经过审阅的完整SHA，不使用浮动main/tag作为锁。
复制工具仅本地clone已提交历史；不联网、不创建GitHub仓库、不推送、不开户/授权。

```bash
python3 scripts/starter-app.py create --source "$PWD" \
  --commit FULL_REVIEWED_40_CHAR_SHA --name your-app --out /absolute/new-directory
cd /absolute/new-directory
git add starter.base.json
git commit -m 'Pin reviewed Starter base'
# git remote starter 已指向此底座；自行配置应用的origin，再通过PR提交业务代码。
```

新目录不能已存在或经过符号链接；必须先创建普通父目录。source要求包含未跟踪文件在内均干净。
复制保留Git历史/版权，忽略文件与运行秘密不会被复制；已提交内容仍须审阅。
`starter.base.json`记录base SHA、兼容/策略版本与核心迁移哈希。它是Git审阅元数据，
不是签名证明或防恶意仓库的信任根；工具/源码/目标commit均为可信已审阅输入。

## 模块与边界

按generator.md生成普通业务源码，独立验收后提交7个文件、静态registry/config/router集成，
并补业务测试。公共认证/身份/审计/tenant策略应复用；业务代码与migration属于下游应用。
新模板引用公共AuditEvent，所以升级公共hook可传播request/trace关联，无需改模块业务代码。
旧模板已内联审计类型的下游模块，需经普通diff审查改为公共模型，不能自动覆盖业务演进。
不重新生成已手改模块，不替代真实业务验收、不把生成器receipt当安全沙箱。

自定义模块进入专用production入口还需显式修改starterd模块列表和最小PG ACL并增加HTTP/浏览器验收。
复制/merge不会隐式启用模块、授予tenant范围或给app新表权限。普通membership仍是所有Starter模块共享策略。
迁移编号是同一应用的全局序列；演练0100/0101只是合成分配，不是保证未来核心迁移永不占用的命名空间。

## 审阅升级

显式fetch目标后，先开worktree；工具不代替fetch/merge，也不修改工作树或数据库：

```bash
git fetch starter
python3 /path/to/starter/scripts/starter-app.py upgrade-check --repo "$PWD" --target FULL_REVIEWED_SHA
# 在独立worktree中按报告审阅diff与权限/迁移计划，显式执行目标SHA的git merge。
git merge --no-commit FULL_REVIEWED_SHA
# 若冲突：审阅、手动解决或git merge --abort；不使用自动ours/theirs掩盖业务变化。
# 备份/离线迁移/最小权限、业务验收、全套CI和review均通过后才接受新基线。
python3 /path/to/starter/scripts/starter-app.py record-base --repo "$PWD" --target FULL_REVIEWED_SHA
# 审阅并提交lock更新，按PR流程发布。
```

upgrade-check要求clean tree、已提交普通lock、完整SHA、base同时是应用和target的祖先，
检查核心旧migration在双方均原样保留、所有编号唯一、新core与下游迁移编号不冲突、契约/策略兼容。
报告列出target/downstream变更、共享集成文件与重叠候选。重叠是review提示，
不声称所有候选都会冲突或无重叠即可安全发布；真正的Git冲突由独立worktree的merge显式呈现。
修改/删除既有migration或编号冲突必须先设计新的迁移方案，不自动重编号已应用数据。
record-base要求target已在HEAD祖先链、预检仍通过，且工作树已干净；仅更新lock，不自动commit/push。
写锁前还逐一核对target全部核心migration在HEAD中的路径与SHA：即使目标已合入，
合并解决冲突或后续提交删除/修改目标新增migration也会拒绝，且不改原lock。
合法的下游独立编号migration继续保留。该检查只验证源码树，不连接数据库或代替迁移验收。

## 两应用演练与证据

```bash
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/tests -v
STARTER_EVOLUTION_REPORT_DIR=/absolute/new-report-directory python3 scripts/verify-evolution.py
```

upgrade-fixture.json固定P3与P4完整SHA。两个本地独立Git应用分别生成库存/工单型模块，
各有独立SQLite与显式external-only身份/alpha membership；真实Git merge前后各跑独立28项矩阵，
总计112项，并验证7个业务文件哈希不变、旧行/审计/ledger保留、新公共审计hook关联正确。
每个升级应用再运行全量Go vet/race/build和Vue生产构建，编译starterd。
安装器按各应用当前提交的唯一锁文件选择：历史 package-lock.json 使用 npm ci，
当前 pnpm-lock.yaml 使用固定 pnpm 的 frozen 安装。锁或管理器变化时清理临时应用的旧 node_modules 后重装，
不把当前底座依赖树复制给旧应用；报告同时记录前后锁文件名、管理器和 SHA。
生产自定义模块激活/PG新表权限仍须应用集成审阅；演练不声称已完成两个产品上线。
报告保留before/after/lock SHA、business哈希、升级计划与固定分母。
负例覆盖脏树/篡改lock/错误策略、旧migration改写/新编号冲突/unsafe路径；共享文件真实冲突必须人工处理。
CI在此之上保留PG、原浏览器与P4真实只读容器恢复演练，全部进入starter-gate。
任意未来upstream更新、任意业务改动的兼容性均需重新验证，不承诺自动无冲突升级。


## 历史生成模块的客户端边界

历史Starter生成器输出的业务API仍可能导入 `@/utils/request`。该路径现在仅re-export
`@/api/starter/client`，不保留旧request实现、user store、动态菜单或认证singleton。
历史业务文件可原字节保留，所有请求仍受同一session epoch、unknown-auth锁定及迟到响应判定约束。
旧管理API没有因该入口重新注册。它只维持真实历史Starter模块的导入接口，不承诺旧管理页面/任意上游插件兼容。
应用升级仍需显式审阅模块注册、导航和权限语义，major2本身不是升级验证结果。
