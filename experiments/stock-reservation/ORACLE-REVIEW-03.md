# Independent oracle preparation mapping review

Reviewer: b3c101af-3c9d-42ed-a6d1-54bd064c7372

**结论：request changes。** `a25aabc45515f5f25caecb0e7ddaaacbf0fa400b` 的原 pathInfo 阻塞已解决，但“字节精确校验”存在一个可复现缺口，应修正后冻结。

**P2：Git 输出的文本解码会归一化换行，使非精确生成文件通过 checker。**

[check-allowlist.py:39](/home/jiahua/.paseo/worktrees/11my3o3u/stock-oracle/experiments/stock-reservation/check-allowlist.py:39) 使用 `subprocess.run(..., text=True)` 读取 Git blob。Python 会把 CRLF 转为 LF，因此第36行比较的是归一化字符串，无法保证“删除新增行后还原原 seed 字节”。

我运行了无文件写入的自包含检查，确认：

1. 将合法候选 mapping 全部换成 CRLF。
2. 经 checker 相同的 subprocess 文本解码后，`validate_mapping()` 接受它。
3. 实际候选字节与插件的 LF 输出不同；后续 build 会重写，仍可能触发原 clean gate。

**建议：**Git blob 使用二进制读取；需要解析时显式 UTF-8 decode，避免 universal-newline 转换。增加 CRLF 候选拒绝自检即可，无需重跑数据库或大型环境预检。

其余核对通过：

- 精确允许 pathInfo，并要求页面与 mapping 同时提交；允许原 seed 作为准备基线。
- 新增键和值、旧条目、顺序、格式、重复键和 mapping mode 均有实际检查；上述换行归一化是唯一发现的缺口。
- 我在内存中执行了**仓库实际 Vite 插件**，仅虚拟加入规定文件名、截获输出而不写文件：输出新增行正确，移除该行后确实恢复当前 seed。
- `gate-runner.py:32` 已改为纯 `git diff --exit-code`，不再 restore 掩盖漂移。
- 本次 diff 未修改原 verify、核心测试、生成器或业务 oracle。
- `cases.json` 与前一提交**字节完全相同**，仍为80项，SHA256为 `091c4b897aba409cbcec9960f4b461c606d01a119b8271fb5fb810a8311a19de`。
- `--self-test`、全部 SHA256SUMS、Python AST、Node及 shell语法、`git diff --check` 均通过；工作区保持干净。

实际业务、候选构建重放、R12及完整 gate 仍为 **not_run**，这些本身不是前置冻结阻塞。此次只需修正上述窄范围字节读取问题；未操作文件、数据库或服务，也未启动业务 Agent。
