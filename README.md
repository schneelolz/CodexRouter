# CodexRouter

CodexRouter 是 Windows 本机 Codex 请求路由器，后端为 Go，设置页面为独立的 Vue 3、TypeScript、Vite、Naive UI 静态产物。新会话选择默认线路，已有绑定保持原线路；未知历史来源先在页面登记。

当前为 **experimental 测试构建**。CLI 0.166.0 的隔离合成 HTTP/SSE 协议探针及实际 CLI 经 Go 路由核心的五阶段测试已通过，真实官方登录、公司服务及 Codex 桌面版仍待验收。WebSocket 转发尚未实现；本版本 CLI 在收到 426 后自行回退 HTTP/SSE。完整状态见 [验收矩阵](docs/acceptance-matrix.md)。

## 运行

解压 Windows 发布包，使用 PowerShell：

```powershell
.\codexrouter.exe serve --ui-dir .\ui --open
```

仅监听 `127.0.0.1:18788`，端口冲突会报错。运行不需要 Go、Node.js、Python 或 C 工具链。默认数据目录为 `%APPDATA%\CodexRouter`；测试时请显式设置独立目录：

```powershell
.\codexrouter.exe serve --ui-dir .\ui --data-dir .\runtime --port 18788 --open
```

浏览器通过一次性 fragment 引导认证，页面交接后立即清除。不要复制、分享该地址。引导失效或页面认证到期时，在程序前台输入 `open` 重新打开；输入 `quit` 或按 `Ctrl+C` 停止。退出最多排空 5 秒，再取消剩余请求。服务退出后页面也停止托管。

公司地址初始为空。请先确认公司实际 Responses API 基址、模型兼容性，在页面设置地址与密钥，再选择公司作为新会话默认线路。公司密钥和本地控制凭据只保存在 Windows Credential Manager，页面不会回显密钥。HTTP 公司地址不提供传输加密，应按实际网络条件判断是否使用。

## 会话与故障行为

- 已绑定线程优先使用原线路，切换默认值不改变已有绑定。
- 未绑定线程必须有可靠的新建及无历史证据才使用当前默认线路；仅 `history_initialization=new` 不足以忽略已有历史。
- `cold_fork` 仅在父线程已绑定时继承；未知父来源、首次接入的恢复会话、携带历史的未知线程进入待登记。
- 待登记只保存 ID、时间和原因，不保存正文；页面确认后由 Codex 客户端重试，路由器不自动补发。
- 路由器不自动重放生成、不自动回退线路、不跟随上游重定向。客户端本身可能重试，应与路由器请求计数区分。
- 上游故障不影响本地健康检查和设置页；最近成功结果不等于当前连接正常。

产生绑定后，上游基址锁定。需要更换实际后端时，请使用独立数据目录，不能通过编辑状态文件迁移已有上下文。密钥轮换和超时调整仍可进行。保留原数据目录及同一 Windows 用户，才能继续使用其 Credential Manager 命名空间；复制目录不会复制密钥。

## 接入与恢复直连

本机连接基址为 `http://127.0.0.1:18788`，不附加 `/v1`。保持 `model_provider="openai"`，用 `openai_base_url` 覆盖。请先在独立 `CODEX_HOME`、工作目录和新 CLI 进程中验证，不要修改正在使用的 Codex 会话、认证或共享 daemon。

真实登录尚需用户在隔离环境自行完成。合成探针可直接运行，不需要登录：

```powershell
node scripts/protocol-probe.mjs
```

恢复直连时，退出专用测试客户端，撤销其 `openai_base_url` 覆盖，恢复原 `CODEX_HOME`，新开客户端验证。日常 Codex 和独立维护入口始终保持直连，因此无需更改全局配置。桌面版隔离能力仍未验证，不要把 CLI 结果当作桌面验收结果。

## 独立开发与构建

后端没有前端产物时仍可构建、测试并提供 API：

```powershell
go test ./...
go build -trimpath -o artifacts\codexrouter.exe ./cmd/codexrouter
.\artifacts\codexrouter.exe serve --api-only --data-dir .\runtime
```

前端可在无后端时独立开发；mock 数据均为合成状态：

```powershell
npm --prefix frontend ci
npm --prefix frontend run dev:mock
```

联调时，先运行 `serve --api-only --dev-origin http://127.0.0.1:18789 --open`，再运行 `npm --prefix frontend run dev`；Vite 固定监听 `127.0.0.1:18789` 并代理 `/api/`。它不会放宽正式运行的 Host、Origin、认证和 CSRF 规则。

构建及验收脚本需要 PowerShell 7：

```powershell
.\scripts\build.ps1 -BackendOnly -OutputDir artifacts\backend-build
.\scripts\build.ps1 -FrontendOnly -OutputDir artifacts\frontend-build
.\scripts\verify.ps1 -InstallBrowser
.\scripts\fault-cycles.ps1
.\scripts\release-smoke.ps1 -Executable .\artifacts\backend-build\codexrouter.exe
node scripts/drain-smoke.mjs --exe artifacts/backend-build/codexrouter.exe
```

实际 CLI 集成默认跳过，需要本机 Codex CLI 0.166.0，显式启用后仍只使用隔离目录、合成身份与模拟上游：

```powershell
$previousIntegration = $env:CODEXROUTER_CODEX_INTEGRATION
try {
    $env:CODEXROUTER_CODEX_INTEGRATION = '1'
    go test ./internal/router -run '^TestIsolatedCodexCLIRoutesNewResumeForkAndRestart$' -count=1 -v
} finally {
    $env:CODEXROUTER_CODEX_INTEGRATION = $previousIntegration
}
```

`drain-smoke.mjs` 验证实际可执行文件收到 `quit` 后等待活动流完整结束，以及约 5 秒后的超时截断；测试结束清理本轮进程、数据和控制凭据。已执行结果见 [验证记录](docs/verification.md)。

省略独立构建开关可一次装配到 `artifacts/build/{codexrouter.exe,ui}`。前端输出目标若已有 `ui` 会停止，选择新 `OutputDir` 即可，避免旧资源混入。Go 和 LLVM-MinGW 的用户级安装位置及摘要见 [交接说明](docs/handoff.md)。

完成检查并提交本地源码后执行 `scripts/release.ps1`，生成 Windows ZIP、独立静态 ZIP、源码 ZIP、阶段提交的 Git bundle、构建信息及 SHA256 清单。发布要求干净 HEAD，不会创建远端或推送；ZIP 时间戳不保证逐字节可复现，源码和工具版本用于复建产物。离线保留提交历史可使用 `git clone <history.git.bundle> <新目录>`。

## 更新前端与其他静态宿主

将新前端构建资源部署到指定 `ui` 目录即可，无需重新编译 Go。建议停止服务后完整替换资源，避免新旧文件混用，再用原数据目录启动。请保留可回滚的旧静态目录。

也可由其他宿主提供前端，并同源代理 `/api/` 到 loopback Go；必须保持浏览器与后端认可的 Host、Origin 一致，不能只启用 CORS 或盲目信任转发头。当前内置启动器仅为默认同源托管和明确的 Vite 开发源提供浏览器引导；自定义宿主需要额外集成与安全验证。

接口规范在 [contracts/openapi.json](contracts/openapi.json)，维护约定见 [交接说明](docs/handoff.md)。首期不包含安装器、代码签名、常驻服务、自动更新或 macOS 凭据实现。
