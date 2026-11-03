# 开发交接

更新时间：2026-11-04。当前架构以本文件和仓库实际代码为准；根目录旧交接文档保留为历史资料，其嵌入页面方案已失效。

## 工程边界

| 目录 | 职责 |
|---|---|
| `cmd/codexrouter` | Go 前台入口、参数、浏览器打开和限时退出 |
| `internal/router` | 管理 API、身份判断、固定线路、流式转发和安全策略 |
| `internal/store` | 版本化 JSON、原子替换和进程锁 |
| `internal/platform` | Windows Credential Manager、用户目录与浏览器接口 |
| `internal/api` | 从 OpenAPI 生成的 Go DTO |
| `frontend` | 可独立构建、mock、测试的 Vue 前端 |
| `contracts` | OpenAPI 3.0.3 管理契约 |
| `scripts` | 类型生成、验收、协议探针、构建与发布 |

Go 不导入前端源码、不嵌入构建资源、不使用 HTML 模板。管理接口传递业务 JSON；推理正文保持原始字节转发，只提取最少的历史与身份结构用于安全判定。公司请求从允许列表构造头，不携带官方 Authorization、账号头或 Cookie。配置与绑定写入失败时不转发、不静默清空损坏状态。

## 固定环境

| 工具 | 当前版本 |
|---|---|
| Go | 1.27.3 Windows amd64 |
| LLVM-MinGW | 20261020 UCRT x86_64，Clang 23.1.4，用于 Windows race |
| Node.js / npm | 24.16.0 / 11.13.0 |
| Codex CLI | 0.166.0 |
| 验收系统 | Microsoft Windows 11 专业版 10.0.26200，Build 26200 |
| 前端依赖 | 以 `frontend/package-lock.json` 为准；Vue 3.5.44、Vite 8.3.5、Naive UI 2.45.3、TypeScript 5.9.3 |

工具链安装于 `%LOCALAPPDATA%\CodexRouter\toolchains`。Go 的 `go\bin` 只补充用户 PATH，未覆盖原 PATH；已打开的终端可使用绝对路径。构建脚本优先此位置，找不到时使用 PATH 中的 Go。后端生产构建显式 `CGO_ENABLED=0`，race 仅在测试进程作用域启用 CGO 和固定 Clang。

| 下载 | SHA256 |
|---|---|
| [go1.27.3.windows-amd64.zip](https://go.dev/dl/go1.27.3.windows-amd64.zip) | `f26081f438319757f8a1b46d7d0b2c5ec7583d4038e485e0aa725cfde7885fff` |
| [llvm-mingw-20261020-ucrt-x86_64.zip](https://github.com/mstorsjo/llvm-mingw/releases/download/20261020/llvm-mingw-20261020-ucrt-x86_64.zip) | `fd5462b7f5d93b2ff981fcd3f9c7e427e47f3203c64ea91c27bcc444eebd74cd` |

Go 模块没有外部运行依赖。前端、生成器和浏览器测试依赖均锁定；更新契约先改 `contracts/openapi.json`，运行 `node scripts/generate-contract.mjs`，再运行 `node scripts/contract-check.mjs`。生成文件随源码提交。生成器故意只支持当前契约需要的 schema 子集，遇到未知类型失败。

## 持久化和凭据

默认用户数据目录 `%APPDATA%\CodexRouter`，也可显式 `--data-dir`。非敏感配置和固定会话绑定在版本化状态 JSON 中；进程锁在整个运行期间持有。Windows 原子替换和凭据适配独立于共用核心。

公司密钥和控制凭据分别命名 `company`、`control`，Windows Credential Manager target 由规范化数据目录 SHA256 隔离。没有明文回退。移到新目录后凭据命名空间变化，需要重新录入；不要把系统凭据或运行状态写入 Git。

新建 metadata 仅是一个信号：同一线程第二轮仍会带 `new`。已绑定优先；未知线程的 assistant、工具输出或 previous_response_id 等历史证据需要阻止套用新会话默认值。fork 只在已知父绑定时继承。真实子代理字段尚未验证，保守处理。

## 安全和运行边界

- 服务固定 loopback，默认 18788；Vite 固定 18789 且 strictPort。
- 管理读取需要 HttpOnly SameSiteStrict cookie，写入还需精确 Origin 和 CSRF。一次性引导仅通过 fragment，不输出到日志。
- 上游 URL 从受保护配置获取；产生绑定后锁定基址，不允许请求指定目标。
- `/models` 无线程时固定走官方，`/responses/compact` 使用会话规则；二者真实 Codex 行为尚待实测。
- 当前只转发 HTTP/SSE。对 WS 握手返回 426，0.166.0 合成客户端会自行回退；这不是 WS 转发支持。
- `quit`、`exit` 或 Ctrl+C 触发最多 5 秒排空，再取消剩余转发。

## 验收与发布

`scripts/verify.ps1` 顺序检查契约、Go vet、普通测试、race、前端安装/类型/单元测试/构建/mock E2E和真实 Go 管理 API 联调。10 项整合检查已全部通过，记录为 `artifacts/verification/20261103-235328-153/results.json`。前端为 9 项 unit、4 项 mock E2E、1 项真实 Go 生产页面联调；真实页面凭据仍是内存 fixture。Windows Credential Manager 另由平台单测实际合成存取、删除验证。

显式启用 `CODEXROUTER_CODEX_INTEGRATION=1` 的实际 CLI 集成，普通和 race 均通过，覆盖官方新建、默认切换后恢复、公司新建、官方 fork、状态重载后恢复；每阶段物理请求均只到预期线路。状态重载不能写成完整 exe 进程重启验收。子代理、真实模型目录/压缩仍待实测。

`scripts/fault-cycles.ps1` 先确认测试存在，再执行 100 次循环，避免零测试假通过。最终测试已通过：200 次物理请求，健康和静态页探测失败 0，5 批活动转发均为 0；关闭连接池后连接回落到 0。多批内存/goroutine样本详见 `verification.md`，不以有限测试宣称长期绝无泄漏。

独立 CGO=0 可执行文件已经完成无开发工具 PATH 的 5 项启动烟测；最新源码重建产物也已复验通过。`scripts/drain-smoke.mjs` 进一步验证实际 main：最新活动流在 `quit` 后完整排空，555ms 后退出；未完成上游在 5004ms 后取消且客户端明确截断，两场景进程均退出 0，各 1 次上游请求。Windows 符号链接逃逸测试因错误 1314 缺少创建特权而跳过，普通路径穿越已测，`os.Root` 约束已审查。

整合后追加的历史 item id 兼容修正和 64KiB 上游响应头上限，最新 vet 与非缓存全量 race 均已通过。前端随后追加轮询锁定状态同步和保留未保存草稿修复，类型检查、9 项 unit、构建及最终5项 mock E2E、1项真实Go联调均通过。

`scripts/build.ps1` 支持后端与前端独立构建；`scripts/release.ps1` 只在干净 HEAD 上生成时间戳新目录，源码来自 `git archive HEAD`，归档扫描排除认证、状态、日志和开发依赖。发布目录还包含全部本地阶段提交的 Git bundle，可离线克隆以恢复历史；bundle通过`git bundle verify`并列入摘要。最终提交后生成发布 ZIP、源码 ZIP、静态 ZIP、build-info及 SHA256。发布脚本不会做 Git 提交或推送。

分支约定为 `dev/windows-v1`；实际提交 SHA 以交付目录 `build-info.json` 为准。仅本地 Git，不创建远端。验收状态见 [验证记录](verification.md) 与 [验收矩阵](acceptance-matrix.md)；不得把 mock 或合成成功写成真实官方、公司或桌面成功。

## macOS 接续

复用 Go 核心、API 契约和前端；补充 Keychain、用户目录和浏览器启动的 macOS 实现。现有 non-Windows 凭据后端明确不支持，不会明文降级。需要在 Mac 分别验收 CLI、桌面、官方、公司、恢复、fork、取消和网络故障；Windows 结果不能代替 Mac 结果。

首期不做安装器、签名、常驻服务、自动更新。后续 WS 如需接入，应逐帧验证 `client_metadata` 身份、并发多路复用及连接生命周期，不能只用握手绑定。
