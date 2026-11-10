# Pi 隔离验收任务

请只验收以下候选，不修改源码、提交 Git、替换安装目录或连接 127.0.0.1:18788。

候选版本：`0.4.0-test-sidechat2`。候选目录：

```text
D:\Projects\Other\CodexRouter\artifacts\build\sidechat-fix2-20261105-233905-860
```

本轮已修正可复现的正文长度、官方协议头/turn-state 丢失及客户端读期限覆盖响应头等待的问题；真实 app-server warm_fork 已复现 409 并修复，父子各两轮通过；没有证实 thread/session 分离、ephemeral_fork 或桌面 Unknown error 根因。不要把 CLI fork 当成桌面侧边聊天证据。

使用独立 router-data、独立 CODEX_HOME、独立桌面 user-data-dir、确认空闲的 199xx 端口和本地合成上游。仅使用合成认证与合成聊天，不复制日常登录、历史或配置。使用与日常相同版本的 CLI/app-server/桌面，记录实际版本及 SHA256；无法安全隔离启动桌面时，明确记录未验证。

先记录现用 CodexRouter 的 PID、路径、文件 SHA256 和 18788 监听状态；全程不得停止、重启或覆盖它。只能停止本轮创建并确认可执行路径与数据目录的测试进程，不能按程序名批量结束进程或接管共享 daemon。

验证：

1. 核验候选 `SHA256SUMS.txt`、build-info.json；记录测试 PID、端口和数据目录。
2. 普通新建、多轮、恢复、客户端重连；分别验证 identity/zstd，已知 Content-Length 不变，官方协议头与多值 X-Codex-Turn-State 往返保留，SSE 到 response.completed 完整结束。
3. 打开真实桌面侧边聊天，记录 thread_id、session_id、明确父线程、会话树根、history_initialization 和 request_kind 的关系。真实 ID 只保存稳定哈希；元数据未知字段只记录名称。无法观察字段时记录缺失，不能猜测。
4. 已绑定父线程的 cold_fork / warm_fork 应继承父供应商，子线程用自己的 thread_id 独立持久化；默认供应商切换后父、子均不改线，重启独立测试路由器后保持绑定。
5. ephemeral_fork 及 thread/session 分离在本候选中仍保守拒绝/待登记；warm_fork 只有明确已绑定父线程才能继承。如果真实桌面使用尚未支持的协议，请保留脱敏关系及稳定来源证据，报告为候选未支持，不手动放宽源码或状态。
6. 未知父线程、缺父线程、身份冲突和持久化失败必须待登记或拒绝，不能套用当前默认供应商；会话树根和 session_id 不能代替子线程绑定键。
7. 分别观察 409 的稳定 code/message 与桌面是否仍显示 Unknown error；不要伪造成功、改变状态码或自动重放。
8. 复核用户反馈的 502：记录网络错误码和可见 message。用合成上游区分响应头等待超时、无响应头断开、SSE 中途断开、客户端取消及正常完成。每个路由器调用只产生一次上游请求；客户端自行重试单独计数。
9. 在读期限短于响应头期限的独立配置下，完整上传后延迟响应头应在响应头期限内成功；真实慢上传仍须超时释放。API Key 线路只用自身凭据，不携带 Cookie、官方账号、thread/session/window 或官方请求 ID。
10. 结束时只停止本轮测试进程，再次确认现用 PID、18788 监听、安装路径及可执行 SHA256 与开始时一致。

报告构建版本、SHA256、测试端口、测试 PID、脱敏字段关系、请求次数、预期/实际结果和清理结果。不要保存 Authorization、Cookie、API Key、聊天正文、完整请求或完整响应。

结果分开列出自动化结果、Pi 隔离客户端结果、真实桌面协议结果及未验证项。无法隔离复现的桌面项目不能写成“日常桌面已通过”。当前环境没有运行 Pi，此文案是可执行的后续验收任务，不是 Pi 已通过的报告。
