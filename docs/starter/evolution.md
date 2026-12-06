# 当前下游创建与演进

只有当前foundation/receipt/lock格式（v3，tenant-permissions-v1），不承诺旧未使用产品兼容。
没有membership-v1/adopt/历史生成器/旧receipt-reader/历史零业务diff升级实验。
保留普通Git共同历史、版权与Go module；复制不会自动开户、赋权、改schema或部署。

```bash
python3 scripts/starter-app.py create --source "$PWD" --commit FULL_REVIEWED_40_CHAR_SHA \
  --name your-app --out /absolute/new-directory
cd /absolute/new-directory
git add starter.base.json
git commit -m 'Pin reviewed current Starter base'
```

source必须clean（含untracked），输出父目录普通且目标不存在。锁记录精确commit、当前策略和核心迁移SHA；
它是可信源码下的审阅元数据，不是签名/恶意代码防护。只支持当前一种格式，缺失/篡改/未知版本拒绝。
新生成业务按 [生成](generator.md) 同时注册Catalog/Routes/静态descriptor/配置/PG ACL，额外key需明确授role。
修改业务与DDL用普通diff和追加式迁移；不要为重放旧receipt重新覆盖业务代码。

目标底座仍须人工选择完整SHA，工具只读给出差异/共享集成/迁移冲突，不能自动merge或修改DB：

```bash
git fetch starter
python3 /path/to/starter/scripts/starter-app.py upgrade-check --repo "$PWD" --target FULL_REVIEWED_SHA
# 在独立开发worktree显式审阅并merge目标；冲突人工解决，不用ours/theirs吞掉业务变化。
# 备份、离线迁移、权限/业务与CI验证后，再记录已验证基线。
python3 /path/to/starter/scripts/starter-app.py record-base --repo "$PWD" --target FULL_REVIEWED_SHA
```

任何历史SQL/核心checksum修改、编号冲突、未合并target或待审共享文件变更都不能记录为已验证。
当前schema只追加；回退在独立数据库恢复备份验证，没有自动down/drop或历史库互通。

## 可复现演练

`STARTER_EVOLUTION_REPORT_DIR=/absolute/new-reports python3 scripts/verify-evolution.py --target-commit FULL_CURRENT_SHA`
创建仓储/服务两个当前下游，使用当前生成器/唯一完整receipt，各跑固定28+独立14（共84）。
每个下游显式初始化账户/角色，真实创建自身及peer数据，再普通业务diff新增activate权限/单Decision服务与追加列。
缺新key403，审阅role赋新key后成功；read-own/activate-tenant不能越owner，审计失败全回滚，stale409。
保留既有行、所有旧审计、旧迁移checksum，做显式Git更新/lock记录，再跑全部Go vet/race/build与当前pnpm Vue build。

底座更新fixture只增加说明文档，用于验证共同Git链/差异审阅/record流程；真实业务迭代包含代码/key/schema。
这是两个一次性当前应用的证明，不宣称任意上游兼容、历史零diff、生产部署或未实现外部角色同步。
另用verify-fresh-application.py与verify-fresh-runtime.py验证当前新下游的静态导航、自定义命令、
真实嵌入starterd、最小PG ACL、缺config/注册/grant负例和浏览器。交付恢复见 [生产交付](production-delivery.md)。
