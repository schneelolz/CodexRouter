# 验证记录

记录日期：2026-11-03～2026-11-04。系统为 Microsoft Windows 11 专业版 10.0.26200（Build 26200）。全部身份、输入和上游均为合成数据；真实官方登录、公司服务和桌面版仍未验收。命令记录位于 `artifacts/verification`。

## 已实际执行

| 命令或检查 | 结果与证据 |
|---|---|
| `node --check scripts/protocol-probe.mjs` | 通过 |
| `node scripts/protocol-probe.mjs` | 退出 0；11 案例、8 条自动断言通过；见 `protocol-evidence.json` |
| `node scripts/contract-check.mjs` | 退出 0；OpenAPI 3.0.3、本地引用、12 个管理操作和生成一致性通过 |
| PowerShell Parser 检查构建/验证/故障循环/发布/烟测脚本 | 语法通过；不等于脚本全部实跑通过 |

协议探针使用合成身份、本地接收器和独立 CLI/app-server，不访问真实官方或公司推理上游。它确认 0.166.0 的地址覆盖、身份头、恢复、fork、多线程交错，以及 WS 426 后客户端自行回退 SSE。

## 整合自动化检查

`scripts/verify.ps1` 的 10 项整合检查均退出 0，记录为 `artifacts/verification/20261103-235328-153/results.json`：

| 命令或检查 | 结果 |
|---|---|
| 管理契约及生成一致性 | 通过；实际响应另由 Go 契约测试覆盖 |
| `go vet ./...` | 通过 |
| `go test ./...` | 通过；按开关跳过独立CLI及浏览器fixture，符号链接特权限制见下文 |
| `go test -race ./...` | 通过 |
| `npm --prefix frontend ci` | 通过 |
| `npm --prefix frontend run typecheck` | 通过 |
| `npm --prefix frontend run test` | 通过，9 项单元测试 |
| `npm --prefix frontend run build` | 通过，独立生产静态产物 |
| `npm --prefix frontend run test:e2e` | 通过，4 项 mock 浏览器测试 |
| `npm --prefix frontend run test:integration` | 通过，1 项真实 Go 管理 API 与生产静态页面联调 |

浏览器联调使用真实 Go HTTP 处理器与生产页面，持久化及凭据为内存 fixture；它不能代替 Windows Credential Manager 的端到端验收。Credential Manager 已由独立平台单测实际存取、删除合成凭据。

桌面 1440×900、手机 390×844 截图及真实 Go 设置页截图已由主代理实际查看；覆盖布局、保存失败、待登记、断连、认证失效与版本不兼容。代表图位于 `frontend/test-results`，真实页面图位于 `frontend/test-results-integration/real-backend-settings.png`。

上述整合检查之后，历史判定移除了“仅因 item 带 id 就拒绝新建”的限制，并增加上游响应头 64KiB 上限。最新源码已补跑 `go vet ./...` 与 `go test -race ./... -count=1 -timeout 120s`，全部通过。

前端随后修复轮询中的上游锁定状态同步及保留未保存草稿，类型检查、9 项 unit 和生产构建再次通过。最终重新执行浏览器测试，5 项 mock E2E及 1 项真实 Go 联调全部通过，覆盖首次绑定后立即锁定地址、保留未保存草稿，以及默认线路保存不会覆盖最新配置。

## 实际 CLI 经路由器的集成

显式启用 `CODEXROUTER_CODEX_INTEGRATION=1` 后，`TestIsolatedCodexCLIRoutesNewResumeForkAndRestart` 普通运行与 race 运行均通过。测试使用真实 CLI 0.166.0、真实 Go 路由核心、隔离 `CODEX_HOME`、合成身份与模拟上游；没有真实官方或公司推理调用。

| 阶段 | 官方物理请求 | 公司物理请求 |
|---|---:|---:|
| 官方默认下的新建 | 1 | 0 |
| 切换默认后恢复原官方会话 | 1 | 0 |
| 公司默认下的新建 | 0 | 1 |
| 从官方会话 fork | 1 | 0 |
| 路由状态重新加载后恢复原官方会话 | 1 | 0 |

最后一项重建、加载的是路由状态，不是重启独立 exe 进程。不要把测试函数名称中的 Restart 扩大为完整进程重启验收。协议探针另有接收器关闭后重新监听的恢复验证。

## 100 次故障恢复

`TestFaultRecovery100Cycles` 最终运行通过：100 次故障与恢复，200 次物理上游请求，本地健康检查和静态页面持续探测失败数为 0。每 20 次采样如下：

| 循环数 | HeapAlloc 字节 | goroutine | 活动转发 | 上游连接 |
|---|---:|---:|---:|---:|
| 20 | 1235744 | 14 | 0 | 1 |
| 40 | 1271232 | 14 | 0 | 1 |
| 60 | 1318696 | 11 | 0 | 1 |
| 80 | 1389616 | 14 | 0 | 1 |
| 100 | 1308208 | 15 | 0 | 1 |

批次之间的 1 条上游连接为池内连接。关闭空闲池后活动转发和上游连接均回落到 0，最终 HeapAlloc 为 1209976 字节（基线 616104），goroutine 为 8（基线 5），在测试定义的边界内。有限循环和这些样本支持本次资源边界检查，不证明长期运行绝无泄漏。

## 独立可执行文件和限时排空

后端已在无前端产物的条件下独立构建，生产构建 `CGO_ENABLED=0`。`scripts/release-smoke.ps1` 的 5 项实测通过；最新源码重建后再次通过，最新记录为 `artifacts/verification/release-smoke-20261103-235944-870/results.json`：干净目录和无开发工具 PATH 下 API-only 启动、无认证管理读取被拒绝、第二实例锁、端口冲突、独立静态托管及不重新编译的页面替换、前台正常退出。

`node scripts/drain-smoke.mjs --exe <本次构建的codexrouter.exe>` 已在独立后端产物和最新重建产物上实跑通过，最新记录为 `artifacts/verification/drain-2026-11-03T15-59-50-939Z/results.json`：

- 活动流收到首块后输入 `quit`，350ms 后释放模拟上游，555ms 后完整流结束，进程退出 0。
- 上游保持未完成时，5004ms 后取消连接，客户端明确截断而非伪造完成，上游连接关闭，进程退出 0。
- 两个场景各只有 1 次物理上游请求。测试创建的进程、临时目录和控制凭据均已清理。

这部分验证了实际 main 的活动流排空，而非仅验证空闲进程退出。

## 发布检查与限制

Windows 符号链接逃逸测试因创建符号链接需要特权（系统错误 1314）跳过；普通及编码路径穿越测试已执行，静态托管使用 `os.Root` 的约束也已审查。不能将符号链接场景写成实测通过。

已在干净提交上执行 `scripts/release.ps1`，生成 Windows ZIP、源码 ZIP、独立静态 ZIP、完整提交历史 Git bundle、build-info及 SHA256 清单。归档禁止项扫描、`git bundle verify`和全部五项摘要复核通过。源码仅含跟踪文件，装配包仅按清单包含可执行文件、静态目录、契约、文档和截图；不含本机凭据、配置、运行数据或开发依赖。具体提交和构建标识以随包 `build-info.json` 为准。

另将 `cmd`、`internal`、`contracts`、`go.mod` 复制到不含任何 `frontend` 源码或产物的隔离目录，`CGO_ENABLED=0 go build -trimpath ./cmd/codexrouter`通过，进一步验证后端独立构建边界。

真实官方登录、真实公司服务、桌面、子代理、模型目录与压缩均未验收，产品也未实现 WS 转发。

## 待用户环境验收

真实官方登录、真实公司地址/模型/密钥、Codex 桌面隔离方式尚缺，未执行相应验收。未关闭整机网络、未更改全局代理、未修改当前 Codex 认证或配置。真实验收必须继续使用独立维护入口和专用客户端，不能把当前会话接到待测路由器。

已知限制与逐项状态见 [验收矩阵](acceptance-matrix.md)。
