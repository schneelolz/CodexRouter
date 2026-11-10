## 当前增量：0.6.0-test-layout-auth1

API1.7/schema2保持。固定shell、顶部和侧栏，main为唯一纵向滚动内容区；四结果标签、双色延迟柱和Token图标；分页在底部并支持任意跳页；历史管理独立子页。新版输入主列为非缓存输入（三桶全部known才计算），原始总输入在详情。首字与总耗时独立阈值，6.49s/68s是上绿下黄。

auth/renew为同源Cookie+CSRF保护，可见页5分钟检查且不足1小时延到8小时；隐藏停止。RequestPage新增page/total_pages/snapshot，旧cursor保留。protocol_completed_ms在metrics JSON内，不改schema；展示耗时排除终止后的收尾等待，原elapsed_ms保留。

修复forward写截止在成功Flush后未清除导致延迟EOF unexpected EOF；发送先于统计，压缩观察器内部同步原始到达时间。详见[本轮验收](界面与续期验收-20261106.md)。不替换现用程序，子代理身份冲突仍未解决。

## 当前增量：请求语义与用量（0.5.0-test-usage1）

API1.6、历史schema2：HTTP状态与语义结果分开，失败200不能进入成功页。SSE/JSON有界观察不改转发，支持identity/gzip/zstd，超限或不支持的统计归待确认。输入含缓存子集；known_fields区分0与未报告；首字为非空输出delta，TPS用总耗时。旧数据仅HTTP200归待确认，旧错误与活动中断保留。

前端四标签采用后端分页，切换取消旧请求并清空旧分类；数字/耗时友好格式和键盘精确明细。沿用现有浅色设计，不增加费用和WebSocket。回退旧程序需要升级前整体备份，不能只降级可执行文件。

详情与验收：[交付记录](用量明细验收-20261106.md)、[sub2api对照](sub2api-对照审查-20261106.md)。

## 当前增量：表格与历史（0.4.0-test-history1）

新增`internal/history`，使用固定纯Go SQLite驱动及独立`history.sqlite`。现有`state.json`、供应商及凭据命名空间保留，绑定不迁移。SQLite会话索引从JSON幂等同步，待登记单独落盘；绑定JSON写入成功后即为权威，投影失败只报告降级并在后续查询重同步。

请求历史按开始时间与ID倒序键集分页，页大小20/50/100；请求游标带首屏ID上界，后续插入不挤占原查询。列表状态可因请求结束或清理实时变化，非全库MVCC快照。会话按时间/ID分页，待登记与绑定分别查询。

保留天数0不限期、1～3650滚动UTC天；保存策略和删除同事务，启动及每小时执行。只删已结束请求；全部清除还要求finished时间不晚于操作开始。清理不VACUUM、不删会话或JSON；磁盘空间复用，不保证文件立即变小。活动请求异常重启后标记PROCESS_INTERRUPTED。

单数据库连接、有界busy_timeout、WAL/FULL同步/自动checkpoint。历史失败不放宽路由判定或认证；正常运行期间历史故障保留其他管理功能，历史可能不完整并显示提示。启动损坏或未知版本拒绝启动，不重建。备份必须在实例停止后整体复制数据目录，运行中不能只复制SQLite主文件。

前端保留Vue/Naive UI体系，新增请求记录页面，供应商表格弹窗、会话分页与宽度调整。托盘使用现有品牌几何生成预乘透明位图，按系统DPI选择尺寸；不会自动处理已启动进程的跨屏DPI变化，实机复核待完成。

当前验证及限制以`verification.md`、`acceptance-matrix.md`顶部为准，以下为历史架构说明。

# 开发交接

更新时间：2026-11-04（多供应商与模型覆盖）。当前架构以本文件和仓库实际代码为准；根目录旧交接文档保留为历史资料，其嵌入页面方案已失效。

## 工程边界

| 目录 | 职责 |
|---|---|
| `cmd/codexrouter` | Go 前台入口、参数、浏览器打开和限时退出 |
| `internal/router` | 管理 API、身份判断、供应商与会话绑定、模型覆盖、流式转发和安全策略 |
| `internal/store` | 版本化 JSON、原子替换和进程锁 |
| `internal/clients` | 固定客户端检测、专用配置与模式切换、环境隔离和owned Job生命周期 |
| `internal/daily` | 原Codex单字段接入、备份恢复、预览令牌与崩溃日志，不操作日常进程 |
| `internal/instance` | 带时效nonce和双向HMAC的重复启动控制，仅能打开管理页面 |
| `internal/platform` | Windows Credential Manager、用户目录、原生托盘与浏览器接口 |
| `internal/api` | 从 OpenAPI 生成的 Go DTO |
| `frontend` | 可独立构建、mock、测试的 Vue 前端 |
| `contracts` | OpenAPI 3.0.3 管理契约 |
| `scripts` | 类型生成、验收、协议探针、构建与发布 |

Go 不导入前端源码、不嵌入构建资源、不使用 HTML 模板。管理接口传递业务 JSON；推理正文默认保持原始字节转发，只提取最少的历史与身份结构用于安全判定。API 密钥供应商的请求从允许列表构造头，不携带官方 Authorization、账号头或 Cookie。配置、供应商与绑定写入失败时不转发、不静默清空损坏状态。

供应商是独立资源：`providers` 保存标识、名称、认证方式、基址、模型覆盖与创建时间；页面可见的 `key_configured`、`upstream_locked` 由凭据和绑定实时计算，不落盘。供应商标识同时是 Windows 凭据名称，内置 `official`/`company` 沿用旧命名空间。配置只保存默认供应商与超时，保存默认值不会覆盖供应商资源，也不会改写已绑定会话。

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

Go 模块通过固定版本 `github.com/klauspost/compress v1.20.3` 解码 zstd 首次会话证据；`github.com/pelletier/go-toml/v2 v2.4.3`用于结构化合并专用客户端配置，保留客户端新增设置而校验接入字段。依赖记录于 go.mod/go.sum；纯 Go 静态编入 CGO=0 可执行文件，不需要额外运行组件。前端、生成器和浏览器测试依赖均锁定；更新契约先改 `contracts/openapi.json`，运行 `node scripts/generate-contract.mjs`，再运行 `node scripts/contract-check.mjs`。生成文件随源码提交。生成器故意只支持当前契约需要的 schema 子集，遇到未知类型失败。

## 持久化和凭据

默认用户数据目录 `%APPDATA%\CodexRouter`，也可显式 `--data-dir`。非敏感配置和固定会话绑定在版本化状态 JSON 中；进程锁在整个运行期间持有。Windows 原子替换和凭据适配独立于共用核心。

状态文件从版本 1 迁移到版本 2：旧 `official_url`/`company_url`/`default_route` 转为两条内置供应商，旧 `route` 绑定改为 `provider_id`，迁移结果在启动时原子写回。损坏、未知版本或迁移写失败都会阻止启动，不重建、不清空。供应商新增时标识由后端生成，删除时先清除对应系统凭据再落盘，避免留下无主密钥。

API 密钥供应商的凭据名称就是供应商标识，内置 `company` 继续使用旧名称，因此旧数据目录无需重新录入公司密钥；控制凭据仍为 `control`。Windows Credential Manager target 由规范化数据目录 SHA256 隔离。没有明文回退。移到新目录后凭据命名空间变化，需要重新录入；不要把系统凭据或运行状态写入 Git。

新建 metadata 仅是一个信号：同一线程第二轮仍会带 `new`。已绑定优先；未知线程的 assistant、工具输出或 previous_response_id 等历史证据需要阻止套用新会话默认值。fork 只在已知父绑定时继承。真实子代理字段尚未验证，保守处理。

## 安全和运行边界

- 服务固定 loopback，默认 18788；Vite 固定 18789 且 strictPort。
- 管理读取需要 HttpOnly SameSiteStrict cookie，写入还需精确 Origin 和 CSRF。一次性引导仅通过 fragment，不输出到日志。
- 上游 URL 只从受保护供应商状态获取，不接受请求指定目标；某供应商产生绑定后其基址与认证方式锁定。
- 供应商模型覆盖只在覆盖非空且 POST 时改写顶层 `model`：完整读取正文（上限 16 MiB），支持 identity 与单层 zstd，重写后按未压缩 JSON 转发并移除 `Content-Encoding`，保留未知字段；失败返回明确错误且不转发。未设置覆盖时保持原始字节流式转发。
- `/models` 无线程时固定走官方，已在真实 ChatGPT 登录下返回 200；`/responses/compact` 使用会话规则，真实压缩历史请求仍未触发验证（与 HTTP zstd 请求体压缩不同）。
- 首次新会话证据支持无压缩、identity、单层 zstd；原始体和解压输出各限 16 MiB，解码窗口限 16 MiB，解码并发为 1。损坏、超限或未知/叠加编码不能自动绑定。解压仅在内存检查，转发仍保留原始字节及 Content-Encoding；响应编码也原样保留。各并发请求分别分配缓冲，勿把输出上限当作总进程内存上限。
- 当前只转发 HTTP/SSE。对 WS 握手返回 426，0.166.0 合成及真实官方/公司客户端均已观察到自行回退并完成 SSE；这不是 WS 转发支持。
- `quit`、`exit` 或 Ctrl+C 触发最多 5 秒排空，再取消剩余转发。

## 验收与发布

`scripts/verify.ps1` 顺序检查契约、Go vet、普通测试、race、前端安装/类型/单元测试/构建/mock E2E和真实 Go 管理 API 联调。2026-11-03 的 10 项整合检查记录为 `artifacts/verification/20261103-235328-153/results.json`；多供应商改造后再次全部通过，记录为 `artifacts/verification/20261104-123706-276/results.json`。前端为 9 项 unit、5 项 mock E2E、1 项真实 Go 生产页面联调；真实页面凭据仍是内存 fixture。Windows Credential Manager 另由平台单测实际合成存取、删除验证。

显式启用 `CODEXROUTER_CODEX_INTEGRATION=1` 的实际 CLI 集成，普通和 race 均通过，覆盖官方新建、默认切换后恢复、公司新建、官方 fork、状态重载后恢复；每阶段物理请求均只到预期线路。状态重载不能写成完整 exe 进程重启验收。子代理、真实历史压缩入口仍待实测。

2026-11-04 真实官方验收先在原发布包发现 zstd 请求导致新建误判 409；用户授权修复后，`0.1.0-test-zstd-fix1` 独立包通过真实新建、多轮、A/B/A/B 交错、客户端退出后恢复、fork、完整 exe 进程重启后恢复、流中取消后继续及移除观察层的直接连接。证据见 `artifacts/verification/real-windows-zstd-fix-2026-11-04T02-29-20-858Z`。修复包为未提交工作区构建，未覆盖原发布包。真实上游断网恢复未注入，桌面未验证。公司基址在有绑定后也锁定，不能编辑旧绑定迁移。

随后用户提供实际公司地址和gpt-6.1-sol，并本人在页面录入密钥。在新router-data目录预设两基址，先建立官方基线再切换公司；公司新建、恢复、同客户端多轮复核、完整进程重启后恢复、切回官方默认后公司保持公司、原官方保持官方及未知旧官方历史登记后客户端重试均完成。首次多轮第二轮曾30秒响应头超时，外层测试55秒终止；复核两轮成功，不能抹去原异常或推断长期稳定性。仅在该实例将header_timeout_ms改100，30个客户端生成POST均502并对应30条company诊断；154组健康和设置页入口200。恢复30000后生成成功且PID不变，超时恢复无需重启。5个official超时诊断对应固定走官方的/models，不是公司生成回退。缺少公司物理请求日志，不重放仍无法独立判定。证据见 `artifacts/verification/real-company-2026-11-04T02-56-17-168Z`。本阶段未修改程序代码，未重新打包已交付ZIP，进程均已停止；默认恢复official，认证和凭据清理步骤在报告中。

`scripts/fault-cycles.ps1` 先确认测试存在，再执行 100 次循环，避免零测试假通过。最终测试已通过：200 次物理请求，健康和静态页探测失败 0，5 批活动转发均为 0；关闭连接池后连接回落到 0。多批内存/goroutine样本详见 `verification.md`，不以有限测试宣称长期绝无泄漏。

独立 CGO=0 可执行文件已经完成无开发工具 PATH 的 5 项启动烟测；最新源码重建产物也已复验通过。`scripts/drain-smoke.mjs` 进一步验证实际 main：最新活动流在 `quit` 后完整排空，555ms 后退出；未完成上游在 5004ms 后取消且客户端明确截断，两场景进程均退出 0，各 1 次上游请求。Windows 符号链接逃逸测试因错误 1314 缺少创建特权而跳过，普通路径穿越已测，`os.Root` 约束已审查。

整合后追加的历史 item id 兼容修正和 64KiB 上游响应头上限，最新 vet 与非缓存全量 race 均已通过。前端随后追加轮询锁定状态同步和保留未保存草稿修复，类型检查、9 项 unit、构建及最终5项 mock E2E、1项真实Go联调均通过。

`scripts/build.ps1` 支持后端与前端独立构建；`scripts/release.ps1` 只在干净 HEAD 上生成时间戳新目录，源码来自 `git archive HEAD`，归档扫描排除认证、状态、日志和开发依赖。发布目录还包含全部本地阶段提交的 Git bundle，可离线克隆以恢复历史；bundle通过`git bundle verify`并列入摘要。最终提交后生成发布 ZIP、源码 ZIP、静态 ZIP、build-info及 SHA256。发布脚本不会做 Git 提交或推送。

2026-11-04 多供应商改造新增供应商资源、版本 2 状态迁移和实际生效的模型覆盖。验收范围限定为本机：`go vet`、普通测试与非缓存 race、前端类型检查/9 项 unit/生产构建/5 项 mock E2E/1 项真实 Go 生产页面联调，以及独立测试包打包与截图复核。没有真实官方或公司账号参与本轮，未验证模型覆盖被真实上游接受的情况，未执行正式发布脚本（工作区含前序未提交修复，且不产生 Git 写操作）。

同一日期的独立审查进一步修复了多供应商阻断项：已绑定供应商缺基址的 v1/v2 状态拒绝启动；删除供应商写盘失败时用密钥快照补偿，补偿失败返回 `CREDENTIAL_RESTORE_FAILED` 并要求重新录入；密钥存在检查与凭据变更同锁；删除响应按实际绑定数锁定；新增/更新/删除在写盘前准备响应视图，凭据读取失败不落盘。新增供应商只接受 `ProviderCreateKind=api_key`，`official` 仅限内置官方供应商。前端补 `vite-env.d.ts` 后原生 `tsc --noEmit` 不再报 TS2307。复查记录为 `artifacts/verification/20261104-125527-873/results.json`，同源可执行文件 5 项发布烟测记录为 `artifacts/verification/release-smoke-20261104-125726-122/results.json`。版本界限：`0.1.0-test-zstd-fix1` 的真实官方/公司结论只属于该构建，不能套用到多供应商 `multiprovider3`。

注意 `artifacts/` 下有历史验收复制的 Go 源码，`go vet ./...` 会把它们当作本模块包并因符号过期失败；集成检查因此固定为 `./cmd/... ./internal/...`。交付源码目录不含 `artifacts/`。

分支约定为 `dev/windows-v1`；实际提交 SHA 以交付目录 `build-info.json` 为准。仅本地 Git，不创建远端。验收状态见 [验证记录](verification.md) 与 [验收矩阵](acceptance-matrix.md)；不得把 mock 或合成成功写成真实官方、公司或桌面成功。

## 日常接入与请求证据（0.3.0-test-daily1）

新增 `internal/daily`，固定目标为进程已有CODEX_HOME或默认家目录下config.toml。只通过固定动作预览和应用openai_base_url，不接收网页文件路径、任意命令或配置正文。已有供应商/profile/覆盖歧义保守拒绝；读文件上限1MiB，逐级拒绝reparse/symlink，URL凭据/query/fragment拒绝显示和备份。

使用固定go-toml v2.4.3 unstable AST定位字段原始字节，只替换value或增删本程序行；不使用Marshal重写日常文档。原连接字段（非整文件）和journal存原home下.codexrouter-routing，跨实例OS锁互斥，预览5分钟单次token及两次文件摘要检查，Windows ReplaceFileW保留ACL。journal先于配置替换，记录随后提交，异常后按前后hash识别；无法识别则拒绝覆盖。备份不得进入仓库、日志或交付包。外部编辑仍有最后比对与替换间竞态窗口，不能宣称可与任意不协作写入者完全事务化。

API1.4新增daily/preview/apply与activity。页面默认日常使用，独立测试入口保留。日常应用不会启动/停止Codex、daemon或改环境；必须用户保存工作后手动重开，CLI共享后台可能继续沿用旧地址。配置已接入不是实际请求证据；activity只留本进程100条入口记录及累计数，不含正文/认证，不可区分哪个客户端窗口，200不能证明SSE语义完成。

CLI控制台CONIN/CONOUT须O_RDWR，TUI需要GetConsoleScreenBufferInfo；修复前GUI子系统回归exit9，修复后通过。新真实空认证TUI探针只观察登录选择页并按Job回收，不能写成真实登录/生成通过。正式实机日常桌面仍待本人重开；若426不能回退必须补协议并复验，不降标准。

## 双击启动与专用客户端（0.2.0-test-launcher1，历史）

无参数启动为GUI子系统，ui从exe相邻目录读取，用户数据稳定存放APPDATA/CodexRouter；launch支持显式测试目录，serve保留stdin open/quit。托盘提供打开、运行状态、退出，Explorer重启后重新注册图标；所有服务固定tcp4 loopback。重复启动读取同目录instance.json端口，但必须使用Credential Manager control完成带时间窗和防重放的双向签名，拒绝假端口、Origin、重定向，不传出原始control。

管理API1.2增加clients状态和固定动作，复用认证/同源/CSRF，拒绝command/path字段。新进程环境清除CODEX/OPENAI/CHATGPT/PI及代理等覆盖，只使用固定官方安装目录CLI和MSIX查询出的桌面exe，不从网页接受程序路径。专用CLI由本exe的client-console子命令提供可见窗口；桌面直接CreateProcess，必须同时设置原生--user-data-dir、CODEX_ELECTRON_USER_DATA_PATH、CODEX_HOME和CODEX_APP_SERVER_OPENAI_BASE_URL。仅设置环境变量不足以隔离本机Owl宿主。

进程先挂起创建，加入KILL_ON_JOB_CLOSE的本次Job后恢复初始线程。只关闭持有的Job，不按进程名批量操作。专用配置由go-toml解析，仅保护model_provider/openai_base_url/认证存储/web_search及analytics/feedback.enabled，允许客户端新增项目信任等设置。变更前备份专用配置，模式切换活动客户端拒绝；路由器换端口时更新仍由本程序管理的地址，不误投旧端口。结构化保存可能改变排版与注释。该历史版本没有实现自动改写日常配置；0.3.0新增受预览确认保护的单字段接入，见上节。

桌面26.1029.7803.0空认证探针launcher9实测独立userData与路由app-server，原日常PID和启动时间不变，Job停止后进程退出，桌面新增配置不再误判冲突。USERPROFILE不能伪造（本机实测会使宿主失败），因此系统沙箱服务与homedir听写锁仍共享；不使用听写、不操作系统沙箱。真实登录和生成仍需用户本人参与，不将本探针当桌面兼容通过。早期失败探针曾在真实Roaming/Codex写入Crashpad/BrowserMetrics，无登录生成；未擅自删除这些文件，详见研究记录。

## macOS 接续

复用 Go 核心、API 契约和前端；补充 Keychain、用户目录和浏览器启动的 macOS 实现。现有 non-Windows 凭据后端明确不支持，不会明文降级。需要在 Mac 分别验收 CLI、桌面、官方、公司、恢复、fork、取消和网络故障；Windows 结果不能代替 Mac 结果。

首期不做安装器、签名、常驻服务、自动更新。后续 WS 如需接入，应逐帧验证 `client_metadata` 身份、并发多路复用及连接生命周期，不能只用握手绑定。
