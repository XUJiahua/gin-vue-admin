# Independent applicable-gate evidence review

Showing 1 of 44 activities (limited to 1)

---

**accept evidence（仅适用 gate 覆盖裁决）**。未发现假通过或覆盖遗漏。

- 104 项交付哈希、聚合引用的 42 个文件哈希均匹配；聚合 SHA 为 `cb942634…`。Lead 决定与实际 R11 输入字节一致，绑定最终候选 `d11dcc41…`。
- 原 verify 两次整轮执行仍保留 **exit 1 / fail**。最终 SHA 下，原 backend、安装、lint、build、七种浏览器模式合计 **24/24**、原 generated 命令均有实际成功记录，未重复累计失败轮次的通过数。
- attachments 证据成立：同 Chromium 的纯 Blob 对照中，POSIX/C 的中文文件名失败、C.UTF-8 成功；原 HTTP200 的 UTF-8 下载头正确；仅修正 locale 后，原 attachments 模式 **4/4**。没有用 CI 替代未解决的本地失败。
- PG、Keycloak、delivery、dependencies、Python 对应最终 SHA 的 CI 步骤实际成功。固定 foundation 的 **112/112** 符合冻结前已公开的适用性例外。
- GitHub **12/14**、evolution/starter-gate 失败、原 runner 中断均明确保留；裁决没有声称整轮 verify 或 GitHub 门禁绿色。

这支持 Lead 的“恢复后适用组件覆盖满足”裁决。**最终 80-case 与后续 R12 尚未纳入本次核查，实验整体通过仍待其实际结果。** 全程只读，未操作服务或数据库。
