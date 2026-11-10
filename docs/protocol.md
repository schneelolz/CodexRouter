# Codex 协议实测记录

原合成记录日期：2026-11-03。对象为本机 `codex-cli 0.166.0`；以下探针章节的上游响应与身份均为合成数据，只证明本地协议可行性。2026-11-04 的真实官方及公司补充验收单列于文末；桌面仍未验证。

## 可重复验证

在仓库根目录运行：

```powershell
node scripts/protocol-probe.mjs
```

脚本依赖 Node.js，无额外 npm 包。默认 CLI 路径为 `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin\codex.exe`，可通过 `CODEX_PROBE_EXE` 覆盖，但会实际检查版本为 `0.166.0`。接收器动态监听 `127.0.0.1:0` 分配的空闲端口；接收器重启场景只重用本轮端口。每次建立独立临时 `CODEX_HOME` 和工作目录，使用合成 API Key；不读取、复制用户认证，不修改日常配置，CLI 显式使用全局 `--no-daemon`，app-server 使用独立 stdio，不修改整机网络。命令运行结束只关闭自己创建的子进程和接收器，并清理本轮临时目录；Windows 短暂文件锁采用有界重试。

当前脚本默认输出到新的 `artifacts/verification/protocol-<UTC时间>/protocol-evidence.json`，也可通过 `CODEX_PROBE_OUTPUT` 指定新的记录文件；不会覆盖历史 `docs/protocol-evidence.json`。仅记录请求路径、头名称、身份与历史来源字段白名单、正文结构、事件类型、退出状态、测试端口/PID、CLI SHA256 和 HTTP/SSE 完成标记；thread/session/parent/turn ID 只保留稳定 SHA256，以便比对关系。认证值、请求输入正文和完整响应不写入证据。历史记录中的原始合成测试 ID 保留原样，不追溯宣称为本轮脱敏证据。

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

## 真实官方补充验收（2026-11-04）

隔离ChatGPT登录下，CLI0.166.0触发真实GET /models并返回200；生成使用gpt-6.1-sol和Content-Encoding:zstd。原发布包直接解析压缩字节，首次新建被误判为待登记409；修复包0.1.0-test-zstd-fix1仅在首次证据检查中有界解压，仍转发原始字节及编码头。损坏、未知/叠加编码或超过16MiB的解压输出不能自动绑定。

真实官方已验证新建、多轮、A/B/A/B交错、客户端退出后恢复、fork、完整路由器进程重启后恢复、生成中取消后继续，以及移除观察层的直接连接。WS握手返回426后客户端自行请求HTTP，观察到SSE response.completed并由CLI完成；不是WS转发支持。证据目录为 `artifacts/verification/real-windows-zstd-fix-2026-11-04T02-29-20-858Z`，原包失败记录另行保留。真实 `/responses/compact` 尚未触发，不能把zstd请求体压缩通过当成历史压缩功能通过。

## 真实公司补充验收（2026-11-04）

用户确认实际公司基址并本人在设置页录入密钥，模型明确为gpt-6.1-sol，未覆盖思考强度。真实公司POST /responses携带zstd并完成SSE；WS426后仍由客户端自行回退。预配置两条基址的新数据目录中，验证默认切换不改变官方/公司绑定、公司客户端恢复和完整路由器重启后恢复、未知官方历史先409登记再客户端重试。同客户端多轮首次第二轮自然响应头超时，复核两轮完成；原异常保留。缩短测试实例响应头等待制造超时后本地仍可用，恢复正常等待后无需重启。真实断网与上游物理不重放没有完整证据。详细记录在 `artifacts/verification/real-company-2026-11-04T02-56-17-168Z`。

## 未验证项

- Codex 桌面版登录后真实传输与生成；26.1029.7803.0已用原生--user-data-dir配合独立CODEX_HOME和CODEX_APP_SERVER_OPENAI_BASE_URL完成空认证启动隔离，独立app-server路由参数存在、原日常PID不变。该证据不证明已完成生成或WS回退；系统沙箱和听写锁仍共享。
- 真实公司上游物理不重放、真实断网恢复及长期稳定性；首次同客户端多轮曾自然响应头超时，不能以复核成功抹除。
- 子代理生成、子代理父线程字段；不得把 CLI fork 的证据当成子代理证据。
- `/responses/compact` 历史压缩与其他辅助路径，以及其他 Codex 版本的身份字段；模型目录及 zstd 请求体已在本版本真实官方验收。
- WS 取消、重连、网络故障以及跨线程多路复用；探针的极简 WS 接收器仅用于合成验证，不是生产 WS 实现。

正式结论为“CLI 0.166.0 的隔离合成协议及修复包的真实官方/公司 HTTP/SSE 已完成所列项目，保留公司自然超时异常；真实断网、上游物理不重放及桌面仍待验收”，不能写成“完整 Codex 兼容已通过”，也不能把修复包通过追溯为原发布包通过。

## 多供应商与模型覆盖（2026-11-04）

多供应商改造后，每条线程绑定的是供应商标识而非固定的 `official/company` 二选一；官方转发与 API 密钥供应商共用同一套会话证据规则。管理页面不再假设只有两条线路，供应商数量上限 8 个，标识由后端生成（`p` + 随机十六进制），因此删除后重建不会复用旧凭据命名空间。旧状态中的 `official`、`company` 及 `company` 凭据名称在版本 1→2 迁移中原样保留。

新增供应商只接受 `api_key` 认证方式；`official` 只属于内置官方供应商，非内置供应商即使状态文件被改成 `official` 也会在启动校验时拒绝。已绑定的供应商必须保留非空基址，版本 1 迁移与版本 2 启动校验都会拒绝“绑定指向空基址”的状态，避免重启后无法转发。删除供应商先快照密钥、再删除凭据并落盘；落盘失败会尝试恢复原密钥，恢复也失败时返回 `CREDENTIAL_RESTORE_FAILED` 并要求重新录入，不能报告为原配置仍然有效。

供应商模型覆盖是本轮新增的正文处理，与首次证据解码不同：

- 仅当供应商模型覆盖非空且请求为 POST 时启用；`/models` 与未设置覆盖的请求保持原始字节流式转发。
- 需要完整读取正文（原始与解压输出各限 16 MiB），支持 `identity`/无编码与单层 zstd；未知或叠加编码返回 `MODEL_OVERRIDE_ENCODING_UNSUPPORTED`，不尝试猜测。
- 只替换顶层 `model`，其余字段以原始 JSON 值保留；重写后以未压缩 JSON、精确 `Content-Length` 转发，并移除 `Content-Encoding`。键顺序与重复键会被 JSON 规范化，字符串值不做 HTML 转义。
- 无法解析为 JSON 对象返回 `MODEL_OVERRIDE_INVALID_BODY`；解码失败、超限或读取失败返回 400/413，且不产生上游请求。
- 身份隔离不变：官方供应商继续转发客户端身份头；API 密钥供应商只用自身凭据构造 `Authorization`，不携带官方账号头、Cookie 或会话头。

该行为已由 Go 单元与转发集成测试覆盖（正文重写、未知字段保留、zstd、失败不转发、绑定会话保持原供应商、凭据与身份隔离），但没有使用真实官方/公司账号再次实测模型覆盖后的上游接受度；真实环境的模型名有效性仍取决于供应商本身。

## 第二版直接客户端补验（2026-11-05）

候选版本 `0.4.0-test-sidechat2`，目录 `artifacts/build/sidechat-fix2-20261105-233905-860`。同版本 CLI/app-server 0.166.0 使用独立 CODEX_HOME、router-data、工作目录、19900 测试端口和本地合成 SSE 上游。直接调用真实 `thread/fork`，明确观察到独立子 thread ID、相同语义的 thread/session ID、`history_initialization=warm_fork` 和指向已绑定父线程的 `forked_from_thread_id`。

第一版候选拒绝该 warm fork，返回 409；客户端自行请求 6 次，上游请求 0 次。第二版允许有明确已绑定父线程的 `warm_fork` 继承，子线程仍单独持久化。修复后父新建、父第二轮、子新建、子第二轮共 4 项 completed，每轮路由请求 1 次、上游请求 1 次并完整结束 SSE。合成回归覆盖默认切换、32 并发唯一落盘、落盘失败不发布绑定、重启和未知父线程待登记。没有改变 state/SQLite schema、thread/session 一致性或错误 envelope。

ephemeral/prediction fork 被 app-server RPC 自身拒绝（-32600），未观察到 `ephemeral_fork` 推理请求，仍不启用。失败 409 的 app-server 错误可识别状态码且未显示 Unknown error；这不代表桌面呈现已验证。

桌面 26.1029.7803.0 的独立 user-data-dir 启动检查通过，确认独立路由 app-server、原日常 PID/启动时间及 managed config 不变，测试进程已关闭。没有登录、生成或操作侧边聊天 UI，因此桌面侧边协议、用户截图 502 根因、真实上游、thread/session 分离和 Pi 验收仍未验证。可执行 codexhost 已在 `D:\App\Apps\codexhost\bin\codexhost.exe` 找到，但当前进程缺 Host runtime endpoint/token，harness 返回 RUNTIME_UNREACHABLE，未运行 Pi；此前只查 PATH 得到“找不到 CLI”的判断不完整。

证据位于 `artifacts/verification/direct-client-20261105-233147-763`，保留修复前失败、直连观察及 post-fix 结果；ID 均为稳定 SHA256，未保存正文或认证。第二版重新通过路由完整测试、go vet、完整后端测试、race、5 项启动烟测及 2 项流关闭烟测。UI 未改动，复用第一版静态目录并逐文件核对摘要。
