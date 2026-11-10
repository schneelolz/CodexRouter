# 侧边聊天与透传候选构建验收

本轮是 `0.4.0-test-history1` 未提交工作区的增量候选，未替换日常安装。真实桌面侧边聊天及用户截图中那次 502 的根因仍未证实；本轮不能表述为“桌面故障已修复”。

## 第二版直接客户端补验（2026-11-05）

候选版本 `0.4.0-test-sidechat2`，目录 `artifacts/build/sidechat-fix2-20261105-233905-860`。同版本 CLI/app-server 0.166.0 使用独立 CODEX_HOME、router-data、工作目录、19900 测试端口和本地合成 SSE 上游。直接调用真实 `thread/fork`，明确观察到独立子 thread ID、相同语义的 thread/session ID、`history_initialization=warm_fork` 和指向已绑定父线程的 `forked_from_thread_id`。

第一版候选拒绝该 warm fork，返回 409；客户端自行请求 6 次，上游请求 0 次。第二版允许有明确已绑定父线程的 `warm_fork` 继承，子线程仍单独持久化。修复后父新建、父第二轮、子新建、子第二轮共 4 项 completed，每轮路由请求 1 次、上游请求 1 次并完整结束 SSE。合成回归覆盖默认切换、32 并发唯一落盘、落盘失败不发布绑定、重启和未知父线程待登记。没有改变 state/SQLite schema、thread/session 一致性或错误 envelope。

ephemeral/prediction fork 被 app-server RPC 自身拒绝（-32600），未观察到 `ephemeral_fork` 推理请求，仍不启用。失败 409 的 app-server 错误可识别状态码且未显示 Unknown error；这不代表桌面呈现已验证。

桌面 26.1029.7803.0 的独立 user-data-dir 启动检查通过，确认独立路由 app-server、原日常 PID/启动时间及 managed config 不变，测试进程已关闭。没有登录、生成或操作侧边聊天 UI，因此桌面侧边协议、用户截图 502 根因、真实上游、thread/session 分离和 Pi 验收仍未验证。可执行 codexhost 已在 `D:\App\Apps\codexhost\bin\codexhost.exe` 找到，但当前进程缺 Host runtime endpoint/token，harness 返回 RUNTIME_UNREACHABLE，未运行 Pi；此前只查 PATH 得到“找不到 CLI”的判断不完整。

证据位于 `artifacts/verification/direct-client-20261105-233147-763`，保留修复前失败、直连观察及 post-fix 结果；ID 均为稳定 SHA256，未保存正文或认证。第二版重新通过路由完整测试、go vet、完整后端测试、race、5 项启动烟测及 2 项流关闭烟测。UI 未改动，复用第一版静态目录并逐文件核对摘要。

## 第一版已确认的缺陷与改动

- 合成回归复现了正文长度变化：首次读取证据和后续直接转发都会把已知 `Content-Length` 改为未知长度，导致 HTTP/1.1 改用 chunked。现在保留原请求长度，缓冲正文使用实际字节长度，模型覆盖继续使用重写后长度；未知长度流仍允许流式发送。
- 官方请求会丢失实测协议头 `X-Client-Request-Id`、`X-Codex-Window-Id`、`X-Openai-Internal-Codex-Responses-Lite`，并把客户端 `User-Agent` 改写成旧版本路由器名称。现在在官方线路白名单中保留这些字段和多值语义，并回传官方 `X-Codex-Turn-State`。API Key 线路继续使用独立凭据，不携带上述官方身份字段。
- 已读完客户端正文后，原来的读截止时间仍覆盖等待上游响应头阶段。当读期限比响应头期限短时可能误取消请求。现在仅在实际读取客户端正文期间设置/清除期限；首轮缓冲、模型覆盖及后续流式正文均有回归验证。
- 502 的固定脱敏消息现在包含稳定错误码及分类原因。增加 `UPSTREAM_CONNECTION_CLOSED` 分类，区分无响应头断开、DNS、TLS、超时和取消；流阶段可确认的取消/关闭分别记为 `REQUEST_CANCELED` / `ROUTER_SHUTDOWN`。不输出原始网络错误、URL、认证或正文。
- 元数据按语义分别解析 thread/session 来源，拒绝已知字段的重复、大小写别名、null、错误类型和自父关系，保留未知字段兼容。没有证实合法的 thread/session 分离，因此仍拒绝两者不同。
- fork 继承继续仅允许已实测的 `cold_fork` 与明确、已绑定的父线程。新增子线程并发首次绑定、落盘失败、默认切换、重启和后续标记不改线的回归；`session_id` 不作为路由绑定键或供应商来源。

管理 API 与推理错误的 `{error:{code,message}}` 结构未变；409 保留。未取得隔离桌面 409/Unknown error 的复现证据，因此没有猜测性增加错误 envelope 字段。

## 协议与验证边界

同版本 CLI/app-server 使用独立临时 CODEX_HOME、工作目录、空闲端口与本地合成上游。当前 `scripts/protocol-probe.mjs` 校验 CLI 版本，记录 CLI SHA256、PID、端口和稳定哈希 ID，输出新的证据文件。普通新建、恢复、cold_fork、交错多轮、接收器重连和 SSE 完成与原协议规则一致。

探针的合成 WebSocket 接收成功仅验证客户端协议，不代表路由器实现了 WebSocket。路由器依然返回 426，由已验证客户端自行使用 HTTP/SSE。CLI fork、独立 app-server 和合成请求均不替代真实桌面侧边聊天验收；第一版没有启用 `warm_fork` / `ephemeral_fork`；第二版已按上方真实 app-server 证据支持 `warm_fork`。

用户提供的诊断截图显示历史 `STREAM_INTERRUPTED` / `REQUEST_CANCELED` 和多次 HTTP_200；未展示与首张 502 唯一对应的网络错误码。现用配置响应头等待 30000ms、流空闲 120000ms，本轮未更改其配置，不能把上述读期限缺陷直接认定为该截图根因。

## 验证命令

按下列顺序执行，具体结果与日志见候选包 `verification/`。不使用会包含历史复制源码的 `go test ./...`。

```powershell
go test ./internal/router -count=1 -timeout 180s
go vet ./cmd/... ./internal/...
go test ./cmd/... ./internal/... -count=1 -timeout 180s
go test -race ./cmd/... ./internal/... -count=1 -timeout 180s
```

额外验证包含针对性透传/超时回归、独立 CLI/app-server 协议、独立候选构建和启动烟测。实际执行结果以本轮交付记录为准，不继承此前版本的真实账号验收结论。

开发阶段曾发现测试夹具未消费上游请求体而无法感知断连，导致夹具关闭超时，已修正；超时回归随后暴露产品读取期限误取消，已修正。还曾使用低于配置下限的 50ms 测试输入，已改为合法 100ms。探针初次把 `--no-daemon` 放在 exec 后导致 CLI 参数拒绝，已移为全局参数；失败记录保留，不以最终复核覆盖原失败。

## 剩余验收

第一版未启动桌面客户端；第二版已补做独立桌面启动和真实 app-server warm fork 验证，见顶部补验记录。Pi 独立客户端结果、真实桌面侧边协议及生成、真实上游与桌面 Unknown error 仍未验证。可复制任务见 `sidechat-pi-acceptance.md`。

当前使用的安装路径、PID、18788 监听与可执行文件哈希由 `running-instance-before.json` / `running-instance-after.json` 对照。测试只创建独立目录和子进程；未修改日常 CODEX_HOME、安装目录或共享 daemon，未执行 Git 提交、分支、合并或推送。
