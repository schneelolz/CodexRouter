## 2026-11-07 故障诊断与认证恢复（0.9.0-test-diagnostics-auth1）

最终10项检查通过，统一脚本前9项与最后真实Go联调的补验分别保留。前端24单测、22E2E、2真实Go联调通过，Go全量/vet/race通过。30分钟合成持续测试1639请求、4985日志、零缺失/写盘失败，结束连接/活动请求归零。EXE冒烟6/6。完整命令、失败修正与源码边界见[本轮记录](故障诊断与认证恢复验收-20261107.md)。

## 2026-11-06 界面与续期（0.6.0-test-layout-auth1）

统一10项全部通过，原始记录`artifacts/verification/20261106-103214-943/results.json`（19前端单测、17E2E、1真实Go/生产页面联调、Go全量/race与vet等）；最后固定错误说明补充后19单测及明细专项、类型构建通过。启动冒烟5/5，记录`artifacts/verification/release-smoke-20261106-103630-521`。延迟EOF测试复现并修复残留写截止引发unexpected EOF；对照原始输出为`artifacts/verification/layout-auth-final-20261106/forward-timing.txt`。

[完整记录及限制](界面与续期验收-20261106.md)。独立构建`artifacts/build/layout-auth-delivery-20261106`，API1.7/schema2；未替换现用程序。前序证据保留在下方。

## 2026-11-06 请求语义与用量（0.5.0-test-usage1）

[本轮完整验收](用量明细验收-20261106.md)包含命令、结果、截图、已知限制与首次安装锁定的处理记录。统一10项在独立干净依赖副本通过（15 E2E、13单测、1真实Go联调），最终诊断修正后router race和真实Go联调再次通过，手机滑动与明细弹窗补验通过，最终独立exe启动冒烟5/5通过。旧版本证据不作为本轮真实账号验收。

- 统一结果：`artifacts/verification/usage-clean-20261106/artifacts/verification/20261106-010128-409/results.json`。
- 最终启动结果：`artifacts/verification/release-smoke-20261106-010822-117`。
- 交付目录：`artifacts/build/usage-ui-delivery-20261106`。API1.6/schema2，未替换现用程序。
- 真实官方/公司、已登录桌面、子代理兼容仍未验证；子代理实被SESSION_ID_CONFLICT阻断。

## 最终补验与交付（0.4.0-test-history1，2026-11-05）

- 整合脚本十项通过的原始记录仍为`artifacts/verification/20261105-220727-776/results.json`；其后增加会话索引故障降级和清除失败弹窗反馈，并禁止请求查询过程中发起清理、清理确认期间自动轮询。最终`npm --prefix frontend run test:e2e`为13/13通过，日志`artifacts/verification/history-ui-final-20261105/e2e-with-clear-failure.txt`。
- 最终静态产物`npm --prefix frontend run test:integration`为1/1通过，日志同目录`integration-delivery.txt`；最终构建再次执行前端typecheck/build通过。补充空对象/null/小数天数回归的`go test ./internal/router -run TestHistory -count=1`通过。测试包脚本Parser语法通过，未实际执行打包。
- `node scripts/drain-smoke.mjs --exe artifacts/build/history-ui-verified-20261105/codexrouter.exe`通过：活动流546ms后完整退出、未完成流5007ms后取消，两者各1次合成上游请求。记录`artifacts/verification/drain-2026-11-05T14-16-05-224Z/results.json`。
- 最终交付是`artifacts/build/history-ui-delivery-20261105`。其exe与已做五项release-smoke及排空烟测的开发阶段exe逐字节SHA256一致：`ac64a0561194d1f14dff512de87473cecc78a459a0e4216970379ac015a31d44`。前端以delivery目录最终文件为准，未沿用旧静态构建。前序隔离构建全部保留；没有ZIP、Git写入或现用实例替换。
- 最终截图位于`artifacts/verification/history-ui-final-20261105/screenshots`：18张六页三视口截图，以及模型/日常预览和真实Go管理页截图。主代理实际查看图片，核对宽度、中文换行、表格内部滚动、长ID、弹窗与关键操作。手机表格显示左右滑动提示；极长合成ID换行，完整ID仍可复制。
- 本地合成预览`http://127.0.0.1:18789/`已启动并用Playwright确认显示合成演示数据和请求历史页面。此预览不连接现用Go管理API；终端会话结束后可能停止。
- 主代理自行审查了权威绑定与投影写入顺序、锁顺序、查询参数白名单/认证/CSRF、SQL参数化、快照游标、删除范围、异常降级、凭据不回传、页面草稿与托盘GDI资源释放；没有遗留阻断项。子代理因SESSION_ID_CONFLICT未执行，不能称独立代理审查。
- 仍未完成真实托盘菜单截图/跨屏DPI/完整Explorer重启，以及真实官方/中转与日常Codex重开验收；未做物理断电和真实磁盘耗尽，既有WS/compact/子代理/真实断网缺口保留。新依赖增加exe体积，最终exe约12.4MiB。

## 表格与历史候选版（0.4.0-test-history1，2026-11-05）

本轮为现有未提交工作区的增量实现，没有替换日常实例、修改当前 Codex 连接、清除真实数据或覆盖旧测试包。

`pwsh -NoProfile -File scripts/verify.ps1` 十项全部退出 0，证据：`artifacts/verification/20261105-220727-776/results.json`。包含29操作契约、Go vet、普通/race、npm ci、前端类型、9单测、生产构建、12浏览器用例和1真实Go页面联调。此后仅补充更严格的空/null天数输入用例、会话索引故障降级用例和截图滚动复位；补验结果见本节后续补充，不把先前12项写成13项。

新增存储验证：50,000条请求的有界SQL分页及索引计划、相同时间排序、翻页插入快照、清理并发、UTC时间边界、策略与删除事务回滚、损坏拒绝、待登记重启恢复和幂等绑定投影。路由验证：清理后原供应商不变、索引故障不回滚JSON成功绑定、待登记落盘失败不自动选线。没有进行真实磁盘耗尽或物理断电注入；事务失败由数据库触发器/关闭连接及损坏临时文件模拟。

托盘：`CODEXROUTER_TRAY_PROBE=1` 下 `go test ./internal/platform -run 'TestIsolatedTrayWindowLifecycle|TestBrand' -count=1 -v -timeout 20s` 退出0。原生资源验证16/20/24/32像素；隔离窗口打开回调、定向TaskbarCreated、取消和释放通过。没有停止Explorer或现用路由器。托盘实际截图与多屏DPI切换、完整Explorer重启仍待实机验收，不能用像素资源测试代替。

独立CGO=0构建：`artifacts/build/history-ui-delivery-20261105`。`scripts/release-smoke.ps1` 五项退出0，记录：`artifacts/verification/release-smoke-20261105-221230-357/results.json`。此构建是独立开发验收目录，不是安装替换或正式发布ZIP。测试包脚本只做语法检查，未执行打包。

界面覆盖1440×900、2552×1274、390×844的六个页面、模型及供应商弹窗；最终截图需结合补验记录。首轮浏览器9/12通过，发现重复提示、弹窗选择器歧义和手机会话页隐藏标签定位溢出；已修正，原失败证据保留在`artifacts/verification/history-ui-first-pass`。不以最终通过抹去失败记录。

真实官方/中转生成、日常重开与恢复、WebSocket、compact、子代理及真实断网不在本轮已验证范围。自动化只使用临时目录、合成身份及本机合成上游。

# 验证记录

## 侧边聊天与透传候选（0.4.0-test-sidechat1，2026-11-05）

在 history1 未提交工作区上修正已知正文长度、官方协议头与响应 turn-state 丢失，并将客户端正文读取期限与响应头等待分开。针对性回归、路由完整测试、Go vet、后端完整普通/race、CLI 0.166.0 隔离集成与协议探针均通过；独立候选的五项启动检查与两项活动流排空检查通过。race 首次因进程环境 CGO_ENABLED=0 被工具拒绝，改用仓库既有固定 LLVM-MinGW 和仅本进程 CGO_ENABLED=1 后通过。

候选目录为 `artifacts/build/sidechat-fix-20261105-230645-304`；日志与脱敏证据在 `artifacts/verification/sidechat-fix-20261105-225220-699`。独立只读审查无遗留阻断项；本轮没有改动前端交互，候选静态文件重新执行类型检查和生产构建。

真实桌面侧边协议、thread/session 分离、warm/ephemeral fork、409 的 Unknown error 和用户截图 502 的实际根因仍未验证；不能以合成通过替代真实桌面。现用 PID 121624、18788 监听与安装文件哈希前后相同，未替换实例。详情见 [侧边聊天验收边界](sidechat-verification.md)，后续任务见 [Pi 隔离验收文案](sidechat-pi-acceptance.md)。

## 日常接入、请求证据与CLI控制台（0.3.0-test-daily1，2026-11-05）

保留原CODEX_HOME/登录/历史/项目，新增仅修改openai_base_url的日常预览/应用/恢复；旧专用环境移至独立测试。后台固定127.0.0.1，不改环境变量，不自动停止日常桌面或共享daemon，Pi保持直连。此次实现及自动化没有应用用户真实日常配置，真实重开留待本人保存工作后进行。

最终 `scripts/verify.ps1` 十项均退出0：`artifacts/verification/20261105-171439-715/results.json`（24操作契约、Go vet/普通/race、npm ci、vue-tsc、9unit、build、10E2E、1真实Go生产页面联调）。前序完整通过记录 `20261105-164357-221`、`20261105-170517-933` 保留；最终新增首次写入前崩溃日志重试用例后又完整通过。首轮 `daily-check-1` 的失败是新增夹具用绝对请求URL导致预期409实际400，修正夹具为相对HTTP入口后通过，未修改产品拒绝绝对目标的规则。

日常单测覆盖CRLF/注释/原引号和外部新增设置保留、原字段缺失/存在恢复、合成认证与历史哨兵不变、单次token/CAS、跨实例冲突、端口变更、错误配置/供应商/profile拒绝、journal替换前及替换后的识别恢复。通过本机真实ReplaceFileW路径，不宣称与任意外部写入者无竞态；最后摘要比对与原子替换之间仍有短窗口。字段备份和journal不含整份config或认证，位于原home的.codexrouter-routing，歧义时拒绝猜测覆盖。

真实CLI可见控制台缺陷：CONOUT只写句柄导致GetConsoleScreenBufferInfo失败。GUI子系统回归修复前exit9；CONIN/OUT改O_RDWR后通过，仍先挂起/Job归属再恢复。`CODEXROUTER_REAL_TUI_PROBE=1 go test ./internal/clients -run '^TestRealVisibleTUIProbe$' -ldflags '-H windowsgui' -count=1 -v` 通过1.601s：真实CLI在新空认证目录渲染登录选择画面，之后按本次Job关闭；未复用日常认证、未真实登录或生成。探针输出只记录固定分类，不留屏幕文字。

独立代码审查无阻断。初轮像素复核指出恢复后通用提示易误解，已分开接入/恢复标题、按钮和成功文案；最终scout实际读取桌面1440x900与手机390x844截图，确认长路径换行不溢出、无重叠、预览与动作对应。主代理不具图像能力，不冒充亲自看图。截图包含合成状态、空认证探针不能等同真实上游。最后主动LSP核心7文件无错误；早期新文件监听滞后误报在真实编译通过后复核消失，Vue无主服务由vue-tsc/浏览器补足。

待本人实机：从原快捷方式重开桌面后的登录/历史/项目、真实官方/中转新建与原会话继续、客户端取消/恢复、恢复原连接后生效。若WS426无法回退需要实测后补协议，当前仍未实现WS；compact、子代理、实际断网未验证。旧zstd-fix1的真实生成不继承到daily1。本轮没有Git写操作、没有替换正在运行的已安装版本。

## 官方/中转界面与模型列表（0.2.0-test-relay-ui1，2026-11-05）

首页收敛为官方、中转两种模式，中转选择API密钥供应商；公司保留旧标识、凭据与会话绑定，作为普通中转供应商。新增统一保存接口与模型列表弹窗（管理API 1.3，20个操作），配套网站图标、手机导航与状态文字对比度调整。

完整 `scripts/verify.ps1` 十项全部退出0，记录为 `artifacts/verification/20261105-130901-451/results.json`。最终视觉微调只涉及前端，补跑类型、9项unit、生产build、8项E2E和1项真实Go页面联调，记录为 `artifacts/verification/relay-ui-final-frontend/results.json`。真实Go联调使用专用19962端口和合成凭据/模型接收器，覆盖草稿查询、选择回填、统一保存及同址复用存储密钥；不接触已有18788服务。

后端覆盖统一保存成功/失败补偿/补偿失败、重启加载、原址密钥复用、改址须重输密钥（包括旧PUT入口）、认证与CSRF、模型白名单/去重排序/响应上限/重定向拒绝/查询并发。独立代码审查已完成，发现的旧PUT改址旁路已修复并加回归。

保留失败证据：第一轮race的100次故障恢复在第30轮遇到超时；第二轮普通测试TLS分类被100ms测试期限抢先取消。仅调整这两个测试的专用连接/写入与错误分类等待预算，未改产品默认值，仍断言100次循环、200次物理请求、无重放与资源回落。第三轮九项通过、联调因已有18788被占用未启动；增加独立测试端口后完整十项通过。原记录为 `20261105-125055-014`、`20261105-130150-282`、`20261105-130421-484`，不覆盖失败。

桌面1440×900、手机390×844交互与截图已复核，最终截图经具备图像能力的独立代理实际读取；修正手机导航断行、删除操作间距、绿色标签对比及长页截图滚动位置。主代理未冒充亲自看图。焦点选择/关闭后回到触发按钮、保存失败保留输入、未配中转禁止应用、favicon可达均由浏览器断言覆盖。LSP六文件确认无错误，Vue两文件无可用主语言服务，以vue-tsc及生产构建补足。

本轮没有使用真实API Key或官方认证，未验证真实中转模型目录与生成、专用桌面登录后生成、WebSocket、compact、子代理或真实断网。没有Git写操作，没有修改日常Codex、全局代理或已有运行实例。凭据与状态文件的统一保存使用失败补偿，并非跨存储崩溃事务；补偿失败要求重新录入密钥。

记录日期：2026-11-03～2026-11-04。系统为 Microsoft Windows 11 专业版 10.0.26200（Build 26200）。前期自动化章节使用合成身份和上游；本次真实官方验收单独记录于下方，不把合成成功写成真实成功。命令记录位于 `artifacts/verification`。

## 一键启动与桌面隔离（0.2.0-test-launcher1）

本轮在多供应商基础上实现双击托盘启动、API1.2的固定客户端动作、独立profile及专用环境直连恢复。没有修改日常配置或全局代理，没有Git写操作。真实官方/公司生成历史仅属于zstd-fix1，不追溯为本轮生成通过。

实测GUI launch（显式独立目录/19930，工作目录不在程序目录）：相邻ui加载成功，healthz/页面200，owned托盘窗口找到；重复启动签名重开原实例后退出0，原服务可用；关闭本次托盘窗口后原进程退出0。证据：`artifacts/verification/one-click-2026-11-04T07-55-38-740Z`。

桌面26.1029.7803.0：环境变量单独不足以隔离Owl原生宿主，必须同时加--user-data-dir；launcher4首次验证独立profile与路由app-server。随后发现客户端会改写专用config，使用go-toml结构化校验接入字段并保留新增项目设置后，launcher9再次通过：独立Local State、带本机覆盖的app-server、原日常PID及时间不变、owned停止、专用配置可继续管理。探针无真实认证、无真实生成。伪造USERPROFILE会使当前宿主失败，最终不伪造，系统服务与听写锁仍共享，不操作听写或沙箱。早期失败/误启动副作用已如实记在研究文档，不自动删除Roaming下Crashpad/BrowserMetrics。

已运行且通过：18操作契约、Go vet、全量测试及固定Clang race、前端typecheck、9 unit、build、6 mock E2E（含新客户端面板桌面/手机模式切换与启动禁用）、1真实Go生产页联调。新增单测覆盖签名假端口/重定向/防重放、相邻ui解析、固定动作拒绝/CSRF、托管配置端口更新/冲突/新增TOML保留、Job挂起归属后恢复和owned关闭。截图由具备图像能力的独立代理实际查看，无水平溢出或控件遮挡；手机导航长标签换行属非阻断外观问题。主动LSP核心main/server/config/process确认无错误，固定exec调用经独立审查判误报并记录理由。

真实CLI及桌面登录后新建、多轮、恢复、fork、取消和供应商固定线路仍等待用户本人在新专用环境登录。本轮暂不实现WS转发，若真实桌面无法回退会记录错误，再按实测需求补协议兼容，不宣称已完整兼容。安装器放在免安装流程和真实验收稳定后，不能安装时静默接管日常配置。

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

以上为原发布前检查，彼时真实官方登录、公司、桌面、子代理、模型目录与压缩均未验收，产品未实现 WS 转发。

## zstd 修复与真实官方验收（2026-11-04）

原包 `0.1.0-test+5b93abded80d` 的五项 SHA256 匹配，用户在独立 CODEX_HOME 完成 ChatGPT 登录。真实 `/models` 返回 200；但 CLI 默认 zstd 正文被当作 JSON 检查，全新会话返回 409 SESSION_REGISTRATION_REQUIRED。三次观察执行和一次直连路由器复核均失败；原失败证据保留在 `artifacts/verification/real-windows-2026-11-04T01-53-37-185Z`。

用户授权后增加仅用于首次证据的有界 zstd 解码，并保留转发请求及响应的 Content-Encoding 和原始字节。固定纯 Go 依赖 `github.com/klauspost/compress v1.20.3`。以下检查均实际通过：

| 检查 | 结果 |
|---|---|
| `go test ./internal/router -run 'Test(DecodeRequestEvidence\|CompressedNew\|UnprovenCompressed\|EncodedResponse)' -count=1 -v` | 正常、损坏、截断、校验失败、历史、编码及16MiB边界通过 |
| `go vet ./...` | 退出0 |
| `go test ./... -count=1 -timeout 120s` | 退出0 |
| `go test -race ./... -count=1 -timeout 120s` | 固定Clang、进程作用域CGO=1，退出0 |
| 显式CLI合成集成五阶段 | 退出0，每阶段只到预期合成线路；不算真实公司通过 |
| 独立CGO=0构建 | `0.1.0-test-zstd-fix1`，保留原包；未提交工作区测试构建 |

新包真实官方结果：CLI新建和不经观察层的直接新建均退出0；专用app-server A/B/A/B四轮均completed；退出专用客户端后CLI resume保持原ID并成功；fork元数据标识已绑定父线程并继承official；旧路由器PID105356退出0后新PID86404启动，resume原ID和绑定保持且成功。确认真实文字正在流出后执行turn/interrupt，状态interrupted，随后同线程新请求completed，无需重启。额外一轮明确记录到SSE response.completed标记和CLI turn.completed。模型为真实目录选出的gpt-6.1-sol，供应商始终openai；WS426后客户端自行回退，不支持WS转发。

详细版本、脱敏命令、线程ID、绑定依据、清理和逐项状态见 `artifacts/verification/real-windows-zstd-fix-2026-11-04T02-29-20-858Z/验收记录.md`。真实上游断网恢复未注入，因未确认仅影响专用进程的方式；该官方阶段尚未取得公司参数；桌面安装包26.1029.7803.0的独立数据/认证和实例隔离未经确认，停止该部分。未修改整机网络、日常Codex或Pi，未提交Git。

## 真实公司与混合线路验收（2026-11-04）

用户提供 `http://192.168.188.245:3001/` 和 `gpt-6.1-sol`，本人通过设置页录入公司密钥。在新的独立router-data/work目录使用原修复二进制，沿用隔离CODEX_HOME，不复制日常认证。真实根路径/responses生成成功，无需自行加/v1，供应商保持openai，思考强度未覆盖。

先在官方默认下建立基线，再通过设置页切公司：公司新建与客户端恢复成功，原官方resume仍为official。同客户端多轮首次第二轮出现502 UPSTREAM_TIMEOUT（默认30秒头等待），外层55秒工具限时中断；该异常保留。专用客户端复核两轮均completed。路由器PID112000退出0后新PID82096启动，公司原ID和绑定恢复成功。切回官方默认后公司旧会话仍company。原阶段已知官方历史ID接入本阶段新数据目录，先409待登记；在设置页确认official，再由客户端重试成功，没有删除或篡改绑定。

公司超时故障只把本实例响应头超时临时改100ms，未更改全局网络。观察层记录30个客户端生成POST均502 UPSTREAM_TIMEOUT，管理诊断对应30条company；另5个/models超时对应5条official，是固定官方目录查询。154组healthz与设置页入口探测均200，管理页仍可操作并读取诊断。恢复30000ms后同company会话成功，PID82096不变，不需要重启。该结果仅覆盖响应头超时，不代替真实断网。缺少公司上游物理计数，不重放仍未验证；不能把客户端多次POST写成路由器重放。

证据与逐项清理见 `artifacts/verification/real-company-2026-11-04T02-56-17-168Z/验收记录.md`。本阶段无程序实现变更，未重复跑与无代码变更不相关的全套自动化，也未覆盖先前交付ZIP。默认已恢复official、响应头超时30000，专用进程和19890/19891/19892端口均已停止；独立认证与Credential Manager条目保留，清理方式见报告。

## 待用户环境验收

真实断网及恢复、真实公司物理不重放、桌面可靠隔离及实际生成、子代理及 `/responses/compact` 仍未验证。公司首次多轮自然超时需要后续结合公司上游日志排查稳定性。独立维护入口继续保持直连，不能把当前Pi会话接到待测路由器。

已知限制与逐项状态见 [验收矩阵](acceptance-matrix.md)。

## 多供应商与模型覆盖（2026-11-04）

本轮在保留 zstd 修复与既有文档改动的前提下实现多供应商管理，未执行正式发布脚本，未产生 Git 写操作。`scripts/verify.ps1` 的 10 项整合检查全部退出 0，记录为 `artifacts/verification/20261104-123706-276/results.json`：

| 命令或检查 | 结果 |
|---|---|
| 管理契约及生成一致性（OpenAPI 1.1.0、16 个操作） | 通过 |
| `go vet ./cmd/... ./internal/...` | 通过 |
| `go test ./cmd/... ./internal/... -count=1` | 通过 |
| `go test -race ./cmd/... ./internal/... -count=1` | 通过 |
| `npm --prefix frontend ci` | 通过 |
| `npm --prefix frontend run typecheck` | 通过 |
| `npm --prefix frontend run test` | 通过，9 项单元测试 |
| `npm --prefix frontend run build` | 通过 |
| `npm --prefix frontend run test:e2e` | 通过，5 项 mock 浏览器测试 |
| `npm --prefix frontend run test:integration` | 通过，1 项真实 Go 管理 API 与生产静态页面联调 |

Go 包范围固定为源码目录：`artifacts/` 下保留了历史验收复制的 Go 源码，`go vet ./...` 会把这些副本当作本模块包并因符号过期失败；交付源码目录不含 `artifacts/`。

新增或改写的自动化覆盖：

- 版本 1→2 状态迁移：旧 `official_url`/`company_url`/`default_route`、旧 `route` 绑定、旧 `company` 凭据名称全部保留；迁移写失败阻止启动且不改原文件。
- 供应商校验与增删：名称/基址/模型/认证方式边界、8 个上限、内置官方不可删、默认与有绑定供应商不可删、默认供应商不能清空基址（否则重启校验会拒绝状态）、删除先快照并清理凭据、写盘失败时恢复原密钥（补偿失败返回 `CREDENTIAL_RESTORE_FAILED`）、标识不复用。
- 会话规则：新会话使用当前默认供应商、已知 fork 继承父供应商、未知历史待登记、绑定后默认切换不迁移、并发登记唯一绑定。
- 模型覆盖：顶层 `model` 改写、未知字段与字符串值保留、identity 与单层 zstd、未知/叠加编码与非 JSON/超限拒绝、失败不产生上游请求、绑定会话保持原供应商、API 密钥供应商凭据与身份头隔离。
- 凭据：按供应商读写删、官方供应商拒绝密钥、读取失败返回 503 而不是谎报未配置、密钥不进入状态文件或响应。
- 契约：实际管理响应按新路径（含 `/providers/{providerId}`、`/credentials/{providerId}`）逐项校验 OpenAPI。

浏览器验收：`1440×900` 桌面总览、`390×844` 手机总览与供应商设置、断连状态、真实 Go 生产页设置页均已生成并实际查看，确认无水平溢出、文字截断、控件重叠；覆盖保存失败、认证失效、版本不兼容、首次登记、密钥不回显与后台锁定后保留未保存草稿。截图位于 `frontend/test-results/` 与 `frontend/test-results-integration/real-backend-settings.png`，测试包内副本位于 `docs/screenshots/`。

未验证项：真实官方/公司账号未参与本轮，模型覆盖后的上游接受度未实测；`/responses/compact`、子代理、真实断网、Codex 桌面版仍未验证；未执行 `scripts/release.ps1`（要求干净 HEAD，且本轮不做 Git 写操作），交付的是独立测试包。

## 多供应商阻断修复与 multiprovider3（2026-11-04）

独立审查发现以下阻断项并已修复，改动均在工作区，未执行 Git 写操作：

1. `validateDisk` 原先只检查绑定指向已存在的供应商，不检查其基址。现在已绑定供应商基址为空会拒绝启动；版本 1 迁移中“公司/官方绑定 + 空基址”两个负例同样被拒绝且不写盘。
2. 删除供应商原先先删凭据再写状态，写盘失败会丢失密钥。现改为先快照待删密钥，写盘失败时用快照 `Set` 补偿；补偿也失败时返回新错误码 `CREDENTIAL_RESTORE_FAILED`，明确要求重新录入，不再谎称原配置完全有效。
3. `setProviderKey`/`deleteProviderKey` 现在与“供应商是否存在”检查持有同一把状态锁，避免并发删除供应商后写出孤立凭据。
4. 删除接口的返回视图按实际 `bindingCounts` 生成锁定状态，不再把所有剩余供应商都报成未锁定。
5. 新增/更新/删除供应商都在写盘前生成响应视图；凭据读取失败时直接失败且不落盘，避免写盘成功后再因视图读取失败把成功变更报成失败。
6. 保护来源认证：`ProviderCreateKind` 契约枚举只含 `api_key`，新增供应商只接受独立密钥；`official` 仅属于内置官方供应商，非内置 `official` 状态在启动校验时拒绝。前端“添加供应商”不再提供官方身份选项。
7. 前端补充 `src/vite-env.d.ts`（vite client 引用与 `*.vue` 声明），修复原生 TypeScript 检查的 TS2307；`vue-tsc` 仍使用真实 SFC 类型。

新增回归测试覆盖：v1/v2 绑定供应商缺基址、非内置官方身份、删除写盘失败恢复、补偿失败新错误码、凭据读取失败不写盘（新增/更新/删除）、删除返回锁定、并发密钥写入与供应商删除后无孤立凭据，并发用例在 race 下运行。

`scripts/verify.ps1` 10 项整合检查全部退出 0，记录为 `artifacts/verification/20261104-125527-873/results.json`：契约及生成一致性（16 个操作）、`go vet`、`go test`、`go test -race`、`npm ci`、类型检查、9 项 unit、生产构建、5 项 mock E2E、1 项真实 Go 管理 API 与生产页面联调。另执行 `npx tsc --noEmit -p frontend/tsconfig.json` 退出 0，确认原生 TypeScript 不再报 `TS2307`。

浏览器截图重新生成并实际查看：`1440×900` 桌面总览、`390×844` 手机总览与供应商设置（新增表单已无官方身份下拉）、真实 Go 生产页设置页；无水平溢出、控件重叠或文字截断，密钥输入仍不回显。

同一源码构建 `0.1.0-test-multiprovider3`（`artifacts/backend-multiprovider3/codexrouter.exe`）的 5 项发布启动烟测全部通过，记录为 `artifacts/verification/release-smoke-20261104-125726-122/results.json`：无开发工具 PATH 的干净目录 API-only 启动与认证、第二实例拒绝、端口冲突拒绝、独立静态托管及运行时页面替换、前台 `quit` 限时退出。

版本界限：`0.1.0-test-zstd-fix1` 的真实官方与公司验收结论只属于那个单/双线路构建；`multiprovider3` 使用不同的管理契约、版本 2 状态和多供应商路由，未使用真实官方/公司账号，不能沿用历史真实公司验收作为本版本通过依据。本轮同样未验证模型覆盖被真实上游接受、`/responses/compact`、子代理、真实断网与 Codex 桌面版。

### 交付包 multiprovider3

`scripts/package-test-build.ps1 -Version 0.1.0-test-multiprovider3 -VerificationRecord artifacts/verification/20261104-125527-873/results.json` 生成新目录 `artifacts/acceptance-build/multi-provider-20261104-125817-206` 与归档 `CodexRouter-0.1.0-test-multiprovider3-windows-amd64.zip`。脚本拒绝已存在的输出目录和归档名，未覆盖 `multiprovider1/2` 或 zstd 修复包；`acceptance-build/SHA256SUMS.txt` 同时保留 multiprovider2 与 multiprovider3 两行摘要。

| 检查 | 结果 |
|---|---|
| 包内 `SHA256SUMS.txt` 逐文件复核 | 0 项不符（20 个 zip 条目） |
| `build-info.json` 与可执行文件 SHA256 | 一致，`550f1f2050583ba00b1262b4562d0277ab74870b7851a3b4048757c8808ef37f` |
| 归档 SHA256 | `49d663abd67c63b297efadf91cdc0931f57aef7f556f5f16abc3a52cc1852f22`，与 `acceptance-build/SHA256SUMS.txt` 一致 |
| 禁止项扫描 | 无 `state.json`、`.instance.lock`、`auth.json`、`.env` 或日志 |
| 包内文档与截图 | 含本轮文档、5 张桌面/手机/真实后端截图及更新后的契约 |

打包后在包内可执行文件上重跑 `scripts/release-smoke.ps1`，5 项全部通过，记录为 `artifacts/verification/release-smoke-20261104-125828-309/results.json`。随包 `docs/` 是打包时快照，不包含这条打包后烟测记录；仓库内文档为准。

## 第二版直接客户端补验（2026-11-05）

候选版本 `0.4.0-test-sidechat2`，目录 `artifacts/build/sidechat-fix2-20261105-233905-860`。同版本 CLI/app-server 0.166.0 使用独立 CODEX_HOME、router-data、工作目录、19900 测试端口和本地合成 SSE 上游。直接调用真实 `thread/fork`，明确观察到独立子 thread ID、相同语义的 thread/session ID、`history_initialization=warm_fork` 和指向已绑定父线程的 `forked_from_thread_id`。

第一版候选拒绝该 warm fork，返回 409；客户端自行请求 6 次，上游请求 0 次。第二版允许有明确已绑定父线程的 `warm_fork` 继承，子线程仍单独持久化。修复后父新建、父第二轮、子新建、子第二轮共 4 项 completed，每轮路由请求 1 次、上游请求 1 次并完整结束 SSE。合成回归覆盖默认切换、32 并发唯一落盘、落盘失败不发布绑定、重启和未知父线程待登记。没有改变 state/SQLite schema、thread/session 一致性或错误 envelope。

ephemeral/prediction fork 被 app-server RPC 自身拒绝（-32600），未观察到 `ephemeral_fork` 推理请求，仍不启用。失败 409 的 app-server 错误可识别状态码且未显示 Unknown error；这不代表桌面呈现已验证。

桌面 26.1029.7803.0 的独立 user-data-dir 启动检查通过，确认独立路由 app-server、原日常 PID/启动时间及 managed config 不变，测试进程已关闭。没有登录、生成或操作侧边聊天 UI，因此桌面侧边协议、用户截图 502 根因、真实上游、thread/session 分离和 Pi 验收仍未验证。可执行 codexhost 已在 `D:\App\Apps\codexhost\bin\codexhost.exe` 找到，但当前进程缺 Host runtime endpoint/token，harness 返回 RUNTIME_UNREACHABLE，未运行 Pi；此前只查 PATH 得到“找不到 CLI”的判断不完整。

证据位于 `artifacts/verification/direct-client-20261105-233147-763`，保留修复前失败、直连观察及 post-fix 结果；ID 均为稳定 SHA256，未保存正文或认证。第二版重新通过路由完整测试、go vet、完整后端测试、race、5 项启动烟测及 2 项流关闭烟测。UI 未改动，复用第一版静态目录并逐文件核对摘要。
