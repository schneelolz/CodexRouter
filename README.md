> 当前独立候选版 **0.10.0-test-desktop-context2** 修复桌面端页面上下文导致“新会话409待登记、登记后公司上游400”的兼容问题。仅严格识别的页面附件参与兼容，真正工具历史保护与官方透传保持。后端全量普通/race/vet、实际EXE专项及6项启动冒烟通过；真实公司现场仍待复验，未替换现用实例。API1.8/schema3不变，见[修复与验收记录](docs/桌面页面上下文兼容修复-20261110.md)。

> 本轮候选版 **0.9.0-test-diagnostics-auth1** 增加异步轮转诊断日志、管理页重新引导与多标签续期恢复、托盘双击去重。API1.8/schema3。验证进展及日志使用见[本轮记录](docs/故障诊断与认证恢复验收-20261107.md)。

> 当前独立候选版：**0.8.0-test-compact-ui1**。请求管理与会话管理采用两级菜单；请求八列表格实测64px行高，列表只滚动数据，设置页只滚动内容，标题与导航保持固定。API1.8/schema3与0.7相同；本轮未改后端或替换现用实例。逐页截图、行高数据及验证边界见[紧凑布局验收](docs/紧凑布局逐页验收-20261106.md)。

> 历史独立候选版：**0.6.0-test-layout-auth1**。固定导航与顶部栏，仅右侧内容区滚动；请求记录增加双色延迟柱、紧凑Token、页码跳转，历史管理单独成页。可见管理页自动续期；修复延迟EOF场景下残留写截止导致unexpected EOF。独立构建不替换现用程序，验收状态见[本轮记录](docs/界面与续期验收-20261106.md)。
>
> API1.7、SQLite仍schema2。新前端需配套新后端；旧记录没有协议完成时间或缓存桶时显示未知，不补造。下方为前序版本记录。

> 本轮独立候选版：**0.5.0-test-usage1**。请求记录新增“用量明细 / 错误请求 / 处理中 / 待确认”，采集Responses真实token、缓存、首字与总耗时，HTTP200内的生成失败单独归入错误。界面保留浅色，数字友好格式化并提供精确明细。统一10项检查、最终补验及5项启动冒烟已通过，详见[本轮交付记录](docs/用量明细验收-20261106.md)。
>
> 管理API为1.6，历史SQLite升级为schema2；旧HTTP正常记录保留为待确认，不补造历史用量。更新前正常停止并整体备份数据目录；若回滚旧程序，须恢复配套升级前数据副本。独立构建不替换现用程序。

> 当前源码候选版：**0.4.0-test-history1**。新增请求历史SQLite持久化与分页、保留天数和确认清理、供应商/会话表格、页面宽度优化和品牌托盘图标。独立验收构建位于`artifacts/build/history-ui-delivery-20261105`，尚未替换现用程序或生成新ZIP。
>
> JSON会话绑定继续保持权威；请求清理不删除绑定或待登记。历史默认不限期，可设置1～3650天；旧版仅内存请求不能追溯补录。SQLite运行时会有附属文件，备份请先正常停止对应实例并整体复制数据目录。真实账号与现用实例验收请按[独立AI测试文案](docs/给另一个AI的测试文案.md)执行。

# CodexRouter

CodexRouter 是 Windows 本机 Codex 请求路由器，后端为 Go，设置页面为独立的 Vue 3、TypeScript、Vite、Naive UI 静态产物。新会话选择默认供应商，已有绑定保持原供应商；未知历史来源先在页面登记。支持多个供应商，各自独立名称、上游基址、模型覆盖和 Windows Credential Manager 凭据。

当前候选测试包为 **`0.3.0-test-daily1`**：新增“日常使用”预览接入与按字段恢复，保留原登录、历史和项目目录；旧专用启动移到“独立测试”。首页显示实际入口请求，CLI控制台句柄权限已修复。日常桌面从原入口重开后的登录、历史和真实生成仍待本人验收，不把配置修改成功当作完整兼容通过。

上一界面测试包为 **`0.2.0-test-relay-ui1`**：首页只有官方/中转两种模式，供应商统一保存名称、BaseUrl、API Key 和可选默认模型，支持拉取模型弹窗与网站图标。公司作为普通中转供应商处理；旧绑定和凭据命名空间保留。该包的真实官方/中转及桌面登录后生成尚未复验。

当前为 **experimental 测试构建**。CLI 0.166.0 的自动化与合成上游测试已通过；修复真实客户端 zstd 压缩请求后，`0.1.0-test-zstd-fix1` 已通过隔离 ChatGPT 登录下的真实官方新建、多轮、交错、恢复、fork、完整路由器进程重启与取消后继续请求验收。真实公司线路也已完成新建、多轮复核、恢复、完整重启后恢复、默认切换固定绑定与未知历史登记验收。首次同客户端多轮曾出现上游响应头超时，复核两轮通过；公司超时故障恢复无需重启已验证，真实断网、上游物理不重放及 Codex 桌面版仍未验证。原 `0.1.0-test+5b93abded80d` 发布包保留为生成失败记录，修复包来自未提交工作区，不代表原包通过。WebSocket 转发尚未实现；客户端收到 426 后自行回退 HTTP/SSE。2026-11-04 的多供应商与管理页改造为独立测试构建 `0.1.0-test-multiprovider3`（前序 `multiprovider1/2` 保留，不覆盖）：仅完成本机合成测试、真实 Go 管理 API 联调与浏览器截图复核，未使用真实官方/公司账号，也未执行正式发布脚本。此前 `0.1.0-test-zstd-fix1` 的真实官方/公司验收只对应那个单/双线路构建，不能沿用到多供应商版本。完整状态见 [验收矩阵](docs/acceptance-matrix.md)。

## 运行

从 `0.2.0-test-launcher1` 起，普通用户无需输入命令：

1. 把整个文件夹解压到固定位置，保留主程序旁的 `ui` 文件夹。
2. 双击 `codexrouter.exe`，自动打开本机管理页面，托盘提示“运行成功”。重复双击会打开已运行实例，不创建第二个服务。
3. 在“线路总览”选择“官方模式”或“中转模式”。中转先在“供应商设置”填写名称、BaseUrl、API Key 和可选默认模型，一次保存；返回总览选择该供应商，点击“保存并应用”。公司线路也是普通中转供应商。
4. 日常使用：到“客户端与接入 → 日常使用”，点击“接入 CodexRouter”，核对预览后确认。保存工作，手动从原入口重开 Codex，不需要另建登录环境。独立测试入口仍保留，仅用于排查，不共享日常历史和登录。

“拉取模型”会打开可搜索、可选择的列表弹窗，无需先保存供应商；也可手动填写模型。列表成功不代表生成成功；留空模型沿用客户端设置。修改已有供应商的默认模型，会影响其已有会话后续请求。

关闭浏览器不会退出服务；右键托盘图标可打开后台、查看运行状态或退出。退出会停止本程序创建的专用测试客户端，但不关闭日常Codex。后台及代理固定仅监听127.0.0.1。专用配置位于数据目录下clients/cli与clients/desktop，程序负责接入参数；专用客户端关闭后可在页面点击“恢复测试环境直连”，下次启动生效。日常接入只备份和修改原 `CODEX_HOME/config.toml` 中的 `openai_base_url`，其余字节保留，不读取认证或历史；可预览恢复原连接值。路由器停止后日常客户端请求可能失败，不静默回退；恢复后需手动重开。原配置不可安全识别时禁用日常接入，路由与独立测试仍可用。

桌面版26.1029.7803.0已完成空认证隔离启动验证：独立用户数据、独立CODEX_HOME、独立app-server及本机地址覆盖，原日常PID不变；**真实登录后生成仍待本人参与验收**。系统沙箱服务和听写共享锁仍是系统级资源，测试不使用听写。当前只实现HTTP/SSE，不能承诺桌面WebSocket生成兼容。

默认数据目录 `%APPDATA%\\CodexRouter`，移动程序文件夹不会复制或迁移凭据。前台排查和自动化仍可使用PowerShell：

```powershell
.\codexrouter.exe serve --ui-dir .\ui --open
```

仅监听 `127.0.0.1:18788`，端口冲突会报错。运行不需要 Go、Node.js、Python 或 C 工具链。默认数据目录为 `%APPDATA%\CodexRouter`；测试时请显式设置独立目录：

```powershell
.\codexrouter.exe serve --ui-dir .\ui --data-dir .\runtime --port 18788 --open
```

浏览器通过一次性 fragment 引导认证，页面交接后立即清除。不要复制、分享该地址。引导失效或页面认证到期时，在程序前台输入 `open` 重新打开；输入 `quit` 或按 `Ctrl+C` 停止。退出最多排空 5 秒，再取消剩余请求。服务退出后页面也停止托管。

首次运行保留两条兼容供应商：「官方线路」转发客户端自身的官方身份（默认，基址为 ChatGPT Codex 端点），「公司线路」使用独立 API 密钥，地址初始为空。可新增最多 8 个供应商；每个 API 密钥供应商分别保存基址、模型覆盖与密钥，密钥名称就是供应商标识，旧数据目录中的 `company` 凭据命名空间继续有效。新增供应商只支持独立 API 密钥，转发客户端官方身份仅保留给内置「官方线路」；已绑定供应商必须保留上游基址，否则重启会拒绝该状态。请先确认供应商实际 Responses API 基址与模型兼容性，在页面填写地址与密钥，再设为新会话默认供应商。密钥和本地控制凭据只保存在 Windows Credential Manager，页面不会回显。HTTP 基址不提供传输加密，且仅允许内网或 loopback IP。

## 会话与故障行为

- 已绑定线程优先使用原供应商，切换默认值不改变已有绑定，也不迁移已有上下文。
- 未绑定线程必须有可靠的新建及无历史证据才使用当前默认供应商；仅 `history_initialization=new` 不足以忽略已有历史。
- 供应商模型覆盖不是“只保存配置”：设置后路由器会改写 `/responses` 与 `/responses/compact` 正文顶层的 `model` 字段，需要完整读取正文（上限 16 MiB），支持 identity 与单层 zstd，重写后以未压缩 JSON 转发并保留未知字段；无法解码、不是 JSON 对象或超限时返回明确错误且不转发。未设置覆盖时仍按原始字节流式转发。
- `cold_fork` 仅在父线程已绑定时继承；未知父来源、首次接入的恢复会话、携带历史的未知线程进入待登记。
- 待登记只保存 ID、时间和原因，不保存正文；页面确认后由 Codex 客户端重试，路由器不自动补发。
- 路由器不自动重放生成、不自动回退线路、不跟随上游重定向。客户端本身可能重试，应与路由器请求计数区分。
- 上游故障不影响本地健康检查和设置页；最近成功结果不等于当前连接正常。

某供应商产生绑定后，该供应商的上游基址与认证方式锁定（名称、模型覆盖和密钥仍可修改）。需要更换实际后端时，请新增供应商或使用独立数据目录，不能通过编辑状态文件迁移已有上下文。已有固定会话的供应商不能删除；未绑定的供应商需先切走默认值才能删除，删除时一并清除其系统凭据。保留原数据目录及同一 Windows 用户，才能继续使用其 Credential Manager 命名空间；复制目录不会复制密钥。

## 接入与恢复直连

本机连接基址为 `http://127.0.0.1:18788`，不附加 `/v1`。保持 `model_provider="openai"`，用 `openai_base_url` 覆盖。日常使用通过页面预览接入和恢复原字段，保留原 `CODEX_HOME`，不要求编辑文件或复制认证。桌面与CLI可能共用配置；不停止共享daemon、不自动关闭客户端。当前Pi链路不接入待测路由器。

真实登录需用户在隔离环境自行完成；本轮官方验收已由用户本人完成 ChatGPT 登录，没有复制日常认证。合成探针可直接运行，不需要登录：

```powershell
node scripts/protocol-probe.mjs
```

独立测试环境恢复直连仍使用测试页固定动作。日常环境使用“恢复接入前配置”，只恢复连接字段，不还原整份旧配置，外部字段改动继续保留。备份/异常退出记录在原 `CODEX_HOME/.codexrouter-routing`，不打包上传。桌面实际生成与原历史可见性仍需本人重开后验证，不能把CLI探针当作桌面通过。

## 独立开发与构建

后端没有前端产物时仍可构建、测试并提供 API：

```powershell
go test ./cmd/... ./internal/...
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
