# P5 Starter复制与升级验证

范围：新worktree从origin/main快进P4；独立stacked PR。
通过普通Git保留共同历史、精确SHA锁定和可审阅merge进行下游更新；提供离线项目复制工具、
版本化Starter契约与升级预检；使用两个独立Git应用/不同生成业务模块做P3→P4真实升级演练。
不创建外部repo、不自动merge/push、不覆盖人工业务改动、不自动解决冲突、无生产数据迁移或部署。

| AC | 验收 |
| --- | --- |
| EV-01 | 显式源码repo/已审阅完整commit SHA/应用名/新目录，复制保留版权和共同Git历史；输出base lock，无隐式账号/授权 |
| EV-02 | 契约版本固定，lock包含exact base SHA/contract/policy/upstream与所有migration hash；脏目录、路径/lock篡改与错误版本拒绝 |
| EV-03 | upgrade-check只读比较已锁base与显式target，验证祖先链/既有migration不改与编号冲突；列出shared集成文件和冲突候选，绝不自动写入 |
| EV-04 | 两个本地独立Git应用、不同生成业务模块与独立DB，先旧底座验证28/28，再merge真实P4；业务源码/migration hash保持不变，升级后再次28/28 |
| EV-05 | 真实业务DB升级0009保留旧行并写入新审计context；两个应用分别运行全量Go与前端构建，编译专用production入口 |
| EV-06 | 人工共享文件冲突、旧migration改写/新编号碰撞/错误lock/脏树负例明确拒绝；不自动掩盖冲突 |
| EV-07 | CI固定升级来源/target SHA，记录两个应用的before/after commit、业务hash、固定分母与差异；加入starter-gate |

权限：仅本地新目录与Git副本/临时SQLite；升级预检只读，不触碰任何DB或外部Git写入。
Schema：P5无额外核心migration；下游示例使用独立高编号新增migration，冲突需要显式新迁移方案。
验证：离线工具测试、升级演练脚本、全量backend/原CI/生产delivery；工具执行候选源码不是恶意代码沙箱。
