# Codex 协议实测记录

记录日期：2026-11-03。对象为本机 `codex-cli 0.166.0`；所有上游响应与身份均为合成数据。本记录证明本地协议可行性，不代表官方登录、公司服务或桌面版已经验收。

## 可重复验证

在仓库根目录运行：

```powershell
node scripts/protocol-probe.mjs
```

脚本依赖 Node.js，无额外 npm 包。默认 CLI 路径为 `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin\codex.exe`，可通过 `CODEX_PROBE_EXE` 覆盖。固定接收端口为 `127.0.0.1:19878`，冲突直接失败。每次建立独立临时 `CODEX_HOME` 和工作目录，使用合成 API Key；不读取、复制用户认证，不修改日常配置、不复用共享 daemon，不修改整机网络。命令运行结束只关闭自己创建的子进程和接收器，并清理本轮临时目录；Windows 短暂文件锁采用有界重试。

输出 `docs/protocol-evidence.json`，仅包含路径、头名称、身份和历史来源白名单、正文键名与条目数、事件类型、测试线程 ID、退出状态。认证值、请求输入正文和完整响应不写入证据。

## 已验证结果

| 项目 | 实测结果 |
|---|---|
| 保留供应商 ID | `model_provider="openai"`，未换自定义供应商 |
| 连接覆盖 | `openai_base_url="http://127.0.0.1:19878"` 生效，请求到达本地 `/responses` |
| 默认传输 | 先请求 WebSocket 升级；接收器返回 `426` 后，客户端自行请求 HTTP/SSE 并完成生成 |
| HTTP/SSE | 合成 Responses SSE 完整事件序列可被 CLI 和独立 app-server 接受 |
| WebSocket | 合成 `101` 接收器可完成 CLI 和 app-server 的生成；预热帧为 `response.create` 且 `generate=false` |
| 会话头 | `thread-id`、`session-id` 存在，均与 `x-codex-turn-metadata` 内对应 ID 一致 |
| 新线程 | `history_initialization="new"` |
| 进程重启后恢复 | `resume` 保持原 thread ID，历史来源为 `cold_resume` |
| fork 携带历史 | 新 thread ID，`history_initialization="cold_fork"` 且 `forked_from_thread_id` 明确父线程 |
| 多线程交错 | 独立 app-server 内启动 A/B，完成 A/B/A 三轮，HTTP/SSE 和 WS 均成功 |
| 接收器重启 | 关闭并重新监听同端口后，CLI 恢复原 thread ID 仍成功 |
| 辅助请求 | 本测试观察到 `GET /plugins/featured`，无会话身份，模拟返回 404 不妨碍生成 |
| 模型与压缩 | 本组未触发模型目录和压缩请求，不能以未观察到认定其不需要 |

管理端不应把“最近一次模拟成功”显示成真实上游健康。

## 识别规则与边界

HTTP 请求可依据以下组合识别会话，需拒绝重复、冲突或格式错误的身份头；不应从 TCP 连接、模型名或时间猜测：

```text
thread-id: <测试线程 UUID>
session-id: <同一测试线程 UUID>
x-codex-turn-metadata: {
  "thread_id": "<同一测试线程 UUID>",
  "session_id": "<同一测试线程 UUID>",
  "history_initialization": "new | cold_resume | cold_fork",
  "forked_from_thread_id": "<仅 fork 时出现的父线程 UUID>",
  "request_kind": "prewarm | turn",
  "thread_source": "user",
  "agent_name": "/root"
}
```

上面是字段示意，`thread_source` 在 CLI 中为 `user`，本次 app-server 中未出现。`new` 是本版本客户端提供的新建证据，不是任意调用者的安全认证。首次登记仍应由路由器执行规则判断、原子持久化成功后才转发。

`cold_resume` 不能当成新会话；找不到绑定时必须待登记。`cold_fork` 只有父线程存在且线路明确时才能继承；找不到父来源时应待登记，不能使用公司默认线路。已经绑定的线程在后续请求中仍可能带 `new`，必须优先查已有绑定。尤其不能只凭 `new` 自动分配尚未绑定的线程：路由器可能在首次请求之后才接入，这时同一线程会携带已有历史；需要结合请求的历史结构检查，包含 assistant、tool/function 输出或 `previous_response_id` 的未知线程必须待登记，不能套用公司默认线路。若结构仍无法确认真实新建，默认进入待登记。

本次 app-server 的 A/B 各使用独立 WS 连接，A 第二轮复用 A 的连接。每帧 `client_metadata.thread_id`、`session_id` 与 `client_metadata["x-codex-turn-metadata"]` 都携带身份，且与握手线程一致；未观察到跨线程复用同一连接。握手 metadata 为预热值，后续帧内 `request_kind` 会变为 `turn`，因此握手不能代表所有后续事件。该结果不证明桌面版和其他版本同样分配连接，也不支持无检查地按 WS 连接永久绑定线路。

首期若只提供 HTTP/SSE，可对 WS 返回与探针相同的 `426`；必须写明是本版本客户端自行回退，路由器未实现 WS 转发。客户端自己的 HTTP 重试与 WS 回退应单独计数，不能误称路由器自动重放。

## 内置供应商覆盖的实测限制

- `model_providers.openai.supports_websockets=false` 在本次命令中未阻止 WS 握手，不能宣称已关闭内置供应商的 WS。
- `model_providers.openai.request_max_retries=0` 在启动配置验证阶段失败，提示内置 `openai` ID 不能被覆盖，接收器收到零请求。因此不能把自定义供应商的重试配置写法直接套到内置 `openai`。
- 这些限制均记录于证据的预期失败案例和断言；脚本整体成功不表示每个子命令都应退出 0。

官方配置依据：[配置参考](https://learn.chatgpt.com/docs/config-file/config-reference)；WS 事件语义参考：[Responses WebSocket 模式](https://developers.openai.com/api/docs/guides/websocket-mode)。官方文档不替代上述客户端实测。

## 未验证项

- Codex 桌面版隔离启动、桌面版本与实际传输；本任务未操作正在使用的桌面进程。
- 官方 ChatGPT 登录身份与官方上游的真实访问。
- 公司地址、模型、密钥和协议的真实兼容性。
- 子代理生成、子代理父线程字段；不得把 CLI fork 的证据当成子代理证据。
- 模型目录、压缩、其他辅助路径，及其他 Codex 版本的身份字段。
- WS 取消、重连、网络故障以及跨线程多路复用；探针的极简 WS 接收器仅用于合成验证，不是生产 WS 实现。

正式结论应为“CLI 0.166.0 的隔离合成 HTTP/SSE 接入已验证，真实 CLI/桌面/官方/公司验收仍待完成”，不能写成“完整 Codex 兼容已通过”。
