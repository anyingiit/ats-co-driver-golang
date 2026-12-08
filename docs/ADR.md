# 决策记录（ADR）

> 每条 ADR 由 lead 在 P2/P3 决策点记录；影响需求/接口/实现的行为变更必须在此登记，并在 P5 回归的"有意差异"清单中引用。

## ADR-001 平台支持矩阵：P4/P5 保真 Windows+macOS，Linux 属 P6 必达

- 决策：P4 Go 重实现与 P5 回归以**原实现存在的行为**为准（Windows/macOS 双平台，macOS 为本机验证平台，Windows 由 CI/交叉验证）。**Linux 是 P6 的必须支持目标**，在 P6 架构中作为一等平台实现（XDG 目录、Steam Linux 路径、xdg-open、TTS 降级、SIGPIPE 防护等），不沿用"Windows 回退"的移植实现。
- 影响：platform/launcher 接口中 Linux 语义允许在 P2 阶段标注"P6 定义"；P4 不要求 Linux 行为与原实现一致（原实现无 Linux 支持）。
- 依据：用户决策（7 阶段计划）要求 P6 跨平台（Windows/Golang/Linux）；REQ-PLAT Q-PLAT-01、REQ-LAUNCH Q-LAUNCH-13。

## ADR-002 线上契约冻结：HTTP/WS/CLI/文件布局必须与原实现逐字节一致；接口标识符可规范化

- 决策：P4/P5 中所有**外部可观察**契约——HTTP 路径与方法、WS 消息类型与字段、插件 /state 与 /ws 协议、CLI 参数、用户数据目录与文件布局、map/parser 输出 JSON——必须与原实现完全一致（P5 逐项对照门禁）。**内部接口名/方法名/Go 包名**可按 Go 惯例规范化，不要求与 TS 名称一致。
- 影响：REQ-UIAPI/REQ-TEL/REQ-PARSER/REQ-GEN 的字段级契约是权威；接口定义中的规范化命名不构成契约变更。setup 端点命名差异（如 /setup/state vs /setup/status）按原实现实际路径冻结，接口层可另命名但 wire 名必须一致。
- 依据：P5/P7 行为 100% 一致要求；REQ-PLAT/LAUNCH §0.2 命名差异记录。

## ADR-003 采纳 BUG-LAUNCH-001 修正语义为正式需求（有意差异）

- 决策：POST /setup/game-dir 非法 JSON 当前会挂起请求并产生 unhandledRejection；Go 实现必须按 SetupCorrectedSemantics 返回 400 {"ok":false,"error":"invalid-json"}、内部异常 500、请求体上限 64KiB，不挂起。此行为与原实现**有意不同**，登记为 P5 回归的"有意差异"（修复清单），并在 REQ-BUG 中正式化。
- 影响：REQ-BUG/REQ-LAUNCH/05-interfaces/launcher.ts 已含修正契约；P5 对照时该项按"修复后行为"验收。
- 依据：P1-WP6 报告缺陷；用户决定"重构后修复 session-172 提到的两个问题"之外的缺陷是否也修 → 本项属同意的低风险修复（lead 决策）。

## ADR-004 覆盖率门禁细则：不可达代码用行/分支级豁免，必须附静态不可达证据

- 决策：P1 覆盖率门禁要求 100%（statements/lines/functions/branches）。仅当代码**静态不可达/死代码**或**本机平台不可执行**时豁免：优先 ignoreLines/ignoreBranches 精确坐标 + reason + executedIn；metric 阈值豁免仅用于并发 raced 分支等无法行级隔离的情况，且需 lead 单独批准。所有豁免条目进入 P2 REQ-CLEANUP（Go 实现不携带死代码）。
- 依据：P1 实践（generator/plugin/server 豁免审核）。

## ADR-005 P2-W3（TS 按接口重实现）执行形态：镜像树 + 测试同步 + alias

- 决策：P2-W3 在 src/src-next/packages/... 建与 src/packages/... **同路径结构**的重实现（不复制原实现代码，只按 REQ+接口编写）。P1 测试与 fixture 由 src/scripts/sync-next-tests.mjs 同步到 src-next 对应 tests/ 目录（相对 import 自然指向新实现）；package 级 import（@truckermudgeon/*）由 src/vitest.next.config.ts 的 resolve.alias 指向 src-next/packages/*。覆盖门禁用同一 coverage-gate.mjs（--coverage-file 支持已有）对 src-next 的 coverage-final.json 检查。
- 判定：IMPL=next npx vitest run --config vitest.next.config.ts --coverage 全绿 + gate 100%，即证明"接口+需求+测试"足以表达原行为（P3 的前提）。
- 依据：P2 目标；避免修改 P1 测试语义的机械同步方案。
## ADR-006 REQ-BUG-2 bearing 字段契约：pos.b + state.posBearing，h 保留

- 决策：pos 消息新增 b（真北 bearing，度，2 位小数，= gridHeading + γ，γ=n·(lng−(−96))°，n=0.6304776973154274 ATS / 0.785270637178798 ETS2(lng0=15)）；state 消息新增 posBearing（无位置时省略，不输出 null）；原 h（插件原始格网 heading）保留不改语义。客户端两处接入（10Hz 回退、60Hz pos）。
- 影响：REQ-BUG-2/REQ-UIAPI §7-1/REQ-WEB-026/05-interfaces/navigation.ts BearingCorrection 已一致；web.ts @pending 按此更新。
- 依据：evidence/bug2-bearing-samples.json 验证（直行 Δ=−14.99°±0.68°，修正后残差 0.009°±0.325°）；ADR-002 线上契约为新版本契约（Go 实现同时改服务端+客户端，无跨版本兼容需求）。

## ADR-007 并发 route 请求语义：串行排队，禁止 200 返回旧/空 route

- 决策：并发 route/replan 请求必须串行化（后到请求等待当前计算完成后基于最新状态重算并返回一致结果）；禁止现状“200 + 旧/空 route”。这是与原实现的有意差异（REQ-BUG-CAND/REQ-UIAPI-028 修复），登记 P5 有意差异清单。
- 影响：server.ts 的 replan/routing_busy/replanQueued 队列语义需在 Go 实现中可确定性测试（P3 用同步/可控等待接口）；P5 对照时该项按修复后语义验收。
- 依据：P1-WP7 报告并发缺陷；REQ-UIAPI §7-2。
## ADR-008 基础库契约决策（Q-LIBS）

- 类型权威与依赖方向：libs.ts 是**基础类型权威**（Position/Point/LineString/XZ/LngLat/NodeUid/ItemUid/JsonValue/Bytes 等）；navigation.ts/map.ts/generator.ts/web.ts/plugin.ts 改为 re-export，禁止反向声明。GraphData/RoundaboutData 的 schema 权威在 REQ-MAP/REQ-GEN（Go 包映射：readGraphData 等落入 internal/mapdata，而 base/io 包不反向依赖 mapdata，避免环）。
- Q-LIBS-02 process.exit：原实现 readMapData 直接 process.exit(1/2) 的契约在 Go 实现改为返回错误，CLI 层映射退出码（缺文件→1、未知 focus city→2，P1 已固化消息文本）；P2 TS 重实现允许保留 exit 以通过 P1 测试。
- Q-LIBS-03 BigInt.toJSON 全局补丁：Go 不移植该全局钩子，改用显式 UID codec（小写 hex）；P5 以 JSON 文本对照（hex 字符串）验证一致。
- Q-LIBS-04 logger 目标态：P4/P5 按**原实现行为**（consola reporter：warn/error 经 _logger.log 走 stdout；NODE_ENV=test 默认 warn；默认 info）保真；NFR-OBS-003 的 error→stderr/CODRIVER_LOG_LEVEL 修正列为 P6 改进（有意差异，P5 不要求）。
- Q-LIBS-08 toFixed(2)/数字格式化：Go 必须实现 ECMA-262 Number.prototype.toFixed 语义（0.125→"0.13" 等），P2 建立黄金向量表（Q-LIBS-08 向量集）供 P3/P4 锁定；不得直接用 strconv.FormatFloat。
- 依据：05-interfaces/INTERFACE-MAP-LIBS.md §4/§10；P1 WP1/WP7 实测；ADR-002。
## ADR-009 接口分层决策（parser Q-IF 与 map-data 权威）

- Q-IF-01：新建 05-interfaces/map-data.ts 作为 **map/parser JSON 数据 schema 的唯一权威**（Node/Road/Prefab/Company/City/Country/Ferry/Route/RoadLook/MapArea/POI/Traffic/Exit 等），parser.ts 为**生产者**视图、navigation.ts/map.ts/generator.ts 为**消费者**视图并 re-export；字段以 parser 实际输出为准（REQ-PARSER OUT + REQ-MAP §3.6）。
- Q-IF-02：SII 中立 AST 不作为 P3 公共测试面；P3 以端到端 + token 流断言为主。
- Q-IF-03：parser 保留最小文件系统端口，不复用 platform FileStore（分层避免 parser 依赖 app 域）。
- Q-IF-04：接口保持同步签名（Go 直接同步；并行化如需另立 ADR）。
- Q-IF-05：错误消息文本**不是** P5 契约；契约=错误码/严重度/退出码/组件。P1 已固化的消息文本仅在 P1 回归中保持。
- Q-IF-06：SII offset 在 P3 统一为 code point + 1-based 行列（TS UTF-16 offset 不作契约）。
- Q-IF-07：版本单源采用 REQ-BUILD D1 方案（VERSION 文件为唯一来源，构建脚本/installer/plist 派生）。
- Q-IF-09：HashfsInspector 保留为 P3 公共测试接口（字节 offset 断言刚需）。
- 依据：parser.ts/INTERFACE-MAP-PARSER §7、libs.ts 去重台账、REQ-BUILD/REQ-PARSER/REQ-MAP。
## ADR-010 P2-W3 重实现范围：TS 产品逻辑重实现；Web 静态资产与 C++ 插件不做 TS 重写

- 决策：P2-W3 在同语言（TypeScript）下重实现的产品逻辑范围 = libs/base、libs/io、libs/map、apis/navigation、clis/parser、clis/generator、apps/codriver 的 platform/launcher/server 逻辑（即 P1 89 个 unit 文件中除 web/ 3 个浏览器脚本外的 86 个），以同步后的 P1 测试全绿 + coverage-gate（coverage-scope-next.json）100% 为完成判据。
- 排除项与理由：
  - web/（app.js/widgets.js/demo.js）是浏览器表现层静态资产；Go 成品按 D2 原样提供这些资产（行为契约已由 REQ-WEB/05-interfaces/web.ts/P1 WP8 测试锁定），用 TS 重写一份 UI 对 Go 迁移无验证增益，且 P5 会用真实浏览器回归覆盖。
  - C++ 插件不适用 TS 重实现；其契约由 REQ-PLUG/plugin.ts/P1 harness 锁定，P3 直接用 Go 重写。
- 影响：P2 门禁的「TS 重实现通过 P1 测试」按 86 文件口径执行（P1 的 web 3 文件继续由 legacy 测试提供回归证据）；P3 clean-room 仍以需求+接口+P1 测试为唯一依据（包含 REQ-WEB 的 UI 契约，Go 仅提供服务端与静态资产）。
- 依据：ADR-002/D2；P2-W3 harness 报告与测试成本；P5 UI 回归计划。
## ADR-011 P2-W3 验收测试 carve-out：范围外 infra 依赖的 legacy 测试不纳入

- 决策：P2-W3 的验收测试 = P1 测试中只依赖 W3 重实现范围（86 产品文件 + libs）的测试。若某 legacy 测试额外 import 产品可达范围外的 infra 模块（navigation infra/metrics、routing/search service、lookups loader、session-actor 等），该测试不纳入 W3 验收；对应 in-scope 行为由 P1 中直接针对该文件的测试（如 wp3-*）覆盖。
- 具体首例（navigation）：detect-route-events.test.ts / generate-routes.test.ts / search.test.ts / route-step-builder.test.ts 依赖 infra/* 与 domain/session-actor.ts，超出 W3c 10 文件范围 → carve-out。
- 影响：W3c 验收 10 个产品文件 100% 覆盖 + 不依赖 infra 的测试子集全绿；P2 门禁说明中登记该 carve-out。P3 Go 测试不使用这些 TS infra 测试，仅依据 REQ/接口。
- 依据：ADR-010、coverage-scope-next.json（86 文件）、server 产品实际依赖面（generate-routes + graph-and-map）。
## ADR-012 P2-W3 覆盖率口径：防御性分支可用 v8 ignore 注释，但必须登记并留 P3/P5 验证

- 决策：W3 重实现（src-next）的门禁为「同步 P1 测试全绿 + coverage-scope-next 100%」。若某防御/真实数据可达分支无法由 P1 测试触发（P1 fixture 不足、真实游戏数据才可达），允许在 src-next 实现中加 `/* v8 ignore next */` 精确标注，但必须：①只用于防御/真实数据路径，禁止用于正常可测逻辑；②在对应 W3 报告逐类列表（文件/行/理由/P5/P3 验证方式）；③P3 Go 测试与 P5 回归必须覆盖或明确不携带（REQ-CLEANUP）。
- 首个案例：W3d parser 约 120 处（sector 未构造 item 变体、scs addon fallback、DDS/SII 错误恢复、CLI 防御、SDF 平滑未实现等），见 reports/p2-w3-parser.md §3.1。
- 理由：P1 的阶段一豁免机制用于 legacy 代码；W3 是验证「接口+需求+测试」表达力的步骤，P1 测试是唯一断言权威；强制为每个防御分支补 P1 测试会反向改造 P1（超出阶段边界）。P3/P5 用独立 Go 测试与真实数据补齐。
- 若后续 P2 评审要求更严格，可把这些 ignore 迁移到 coverage-exemptions-next.json（gate 已支持自定义 scope/文件），当前接受注释形式并保持 100% 门禁。
## ADR-013 Go 成品形态与 CLI/生命周期契约（批准 P4 设计 D1-D13 大部分）

- 批准：**单二进制 ats-co-driver + 子命令**（默认=launcher；server / tools parser / tools generator / version / help）；插件保持独立 .dll/.dylib/.so（形态待 ADR-015/task-70）。
- 批准：web(208KB)+maplibre+generator resources(8.4MB) 用 go:embed；Piper 与插件外置；保留 CODRIVER_WEB_DIR/MAPLIBRE_DIR/RESOURCES_DIR 覆盖（供 P5 修复/未修复资产对照）。
- 批准：保持 P1 契约（无参启动行为/setup 端点/HOME 布局/日志路径/server env/退出码传播）；新增 dev/test 标志仅显式使用生效，需 REQ-LAUNCH-CLI 增补由 P2 需求 owner 执行；在 P5 有意差异清单列明。
- 批准：就绪契约 = server 监听后 stdout 打印 ready: open <url> + GET /api/meta 200；不新增 /health（ADR-002）。
- 批准：SIGTERM/SIGINT 优雅退出（server <=5s exit 0；launcher 停子进程并传播退出码；Windows Job Object）与单实例 lock+端口绑定属**有意差异**（修复 CLEANUP-LAUNCH-007/008），P5 按修复后验收。
- 批准：CODRIVER_PLUGIN_WS 注入契约 + CODRIVER_TEST_MODE=1 门槛（非 loopback 必须）；--port 0 在 TEST_MODE 下打印实际端口；--home/--data-dir/--web-dir/--maplibre-dir/--game-docs/--log-level 可用。默认 25555 不变（ADR-002）。
- 批准：generator 全 12 子命令在 P4 全量实现（方案 A），禁止静默 not-implemented。
- 批准：P5 TBD-P5-01/02 依上述契约关闭；P5 harness 命令 = <bin> server --home ... --port ... --web-dir ... --maplibre-dir ... --plugin-ws ...，等待 /api/meta 200（30s/60s），SIGTERM 5s 内 exit 0 + 端口释放。
- 依据：docs/refactor/06-go-design/cli-lifecycle.md；P5 计划 TBD；REQ-LAUNCH/PLAT；ADR-002/003/006/007。

## ADR-014 P5 回归计划批准（UI/平台/构建三份计划）

- 批准：UI 回归用 Playwright @playwright/test（锁版本）；三层 L1/L2/L3；设备矩阵；REQ-BUG-1 负向对照（未修复资产 >=100 翻转）列为 P5 必过门禁；REQ-BUG-2 用 357 直行样本 + 同帧一致性 + 视觉 <=1 度。
- 批准：CODRIVER_PLUGIN_WS 测试覆盖（ADR-013）用于 L2 并行；真实地图 341MB 用 self-hosted/nightly，PR 用 D0/D1 合成/裁剪夹具；无 GPU 用 Chromium SwiftShader。
- 批准：视觉基线仅 P5 owner/lead 可更新；截图按 OS/browser 归档；地图 canvas 不纳入像素基线。
- 批准：构建回归按 P5 build plan（DB-01..14）——同 commit 重建 Node/Go 产物对照；不去签名比内容+codesign verify；zip/Inno 只比解包树；macOS 批次先行，Windows VM（P5B-DEC-01）为最大资源阻塞，P5 启动前需用户确认 VM 资源。
- 批准：平台/启动器回归按 P5 platform plan（临时 HOME/假工具矩阵；setup 端点含 BUG-LAUNCH-001 400 断言；Windows 证据优先 VM，不可得时以 P6 CI 替代并登记）。
- 依据：docs/refactor/reports/p5-{ui-regression,build-regression,platform-launcher-regression}-plan.md。
## ADR-015 插件 Go 化架构：最小 C++ ABI shim + Go sidecar（B2）为推荐；A（纯 Go c-shared）为备选待用户裁决

- 事实（spike 实测，见 reports/p3-plugin-go-spike-plan.md）：Go -buildmode=c-shared 可导出 SCS SDK 4 个符号、C host dlopen/dlsym 调用成功、Go net/http 在游戏进程内可用、C++/Go ABI 布局一致（32/64/40/48/56/28 等 size/offset 已核对）；但 **go c-shared 无法安全卸载**：dlopen→init→shutdown→dlclose 5 轮中一次 Abort trap:6（runtime.bgscavenge/gcenable），属已知 Go issue #11100 类不可修复限制。
- 决策（推荐 B2）：插件 = **最小 C++ ABI shim**（仅 SCS SDK 导出入口、telemetry/event/config 回调注册与转发、53 input mix 注册与执行、IPC client；约数百行）+ **Go sidecar 进程**（全部插件逻辑：43 channel 注册表/状态与 /state JSON/HTTP+WS 25555/帧率/日志/错误处理）。理由：卸载安全（游戏退出/重载不崩溃）、Go 目标最大化（逻辑 100% Go）、Windows/macOS/Linux 统一架构；代价：IPC 延迟（60Hz 遥测转发，本机 loopback/共享内存可控）、多一个进程。
- 备选 A（纯 Go c-shared）：行为差异（dlclose 崩溃风险）= 退出期崩溃，需用户接受方可采用；备选 C（保留 C++ 插件）仅在 A/B 失败时采用并登记为 100% Go 目标的例外。
- 约束（B2/A 共通）：Windows 工具链 mingw-w64/msys2（cgo 不支持 MSVC；MSVC 仅可用于纯 C++ shim）；目标架构 x86_64（与游戏一致，SDK 头文件 arm64 直接 #error）；WS 手写 RFC6455 或 vendor；插件 HTTP/WS 端口/协议与 REQ-PLUG 完全一致（ADR-002）。
- 需用户裁决：D1 卸载语义（推荐进程生命周期 + B2）、D8 100% Go 偏差容忍度（B2 的 C++ shim 是否接受）。在用户裁决前，P3/P4 采用 B2 方案设计（可逆）。
- 依据：p3-plugin-go-spike-plan.md（S1-S7 spike 清单、16 风险）；REQ-PLUG；master plan 风险表（最小 C++ shim 预案）。
## ADR-016 P3 clean-room 仓库组成与 sealed assets（批准 BS-DEC-01）

- 仓库：`~/Workspace/ats-co-driver-golang`（独立 git，P3/P4 唯一工作区）。**只**包含：
  1) `docs/`：需求文档（04-requirements 全部定稿版）、接口定义（05-interfaces 全部 + 编译基线）、ADR、GLOSSARY、回归/证据（evidence/ 遥测样本、P1 测试映射清单、契约黄金数据）；
  2) `assets/`：sealed 资产（web 静态资产、maplibre、generator resources、plugin SDK 头文件、图标）——由 `asset-manifest.json` 记录 path+sha256+来源+许可，脚本校验；
  3) `tests/`（P3 编写）：Go 测试（从 REQ/接口/P1 行为证据编写，不读取原 TS 源码）；
  4) `go/`：Go 实现（P4）。
- 禁止：原 `src/packages/**` 产品源码、原 P1 测试源码、原 build 脚本（可作为“行为证据摘录”以文本形式在 docs/evidence 中存在，但不得逐文件拷贝实现代码）。
- 理由：落实「P3 不再查看原代码」的 clean-room；静态资产不属于实现代码且 P4 必须原样使用（ADR-010/D2），通过 sealed manifest 传递；SDK 头文件为第三方 ABI 必需。
- 执行：`src/scripts/setup-cleanroom.mjs` 生成/校验该仓库；`docs/refactor/07-cleanroom.md` 记录组成与校验命令；P3 门禁前必须通过资产 sha256 校验。
- 依据：master plan §4 clean-room；build-system.md BS-06；ADR-005/010。
## ADR-017 单位/坐标术语唯一链（裁决 P2 评审 P0-001/002）

- 目的：消除 REQ-MAP/REQ-LIB/REQ-GEN/REQ-NAV/GLOSSARY 对 game unit / 地图米 / 现实米 的矛盾表述。以下为**唯一权威术语链**，所有需求文档必须按此改写：
  1. **game unit（游戏单位）**：ATS/ETS2 原始世界坐标 X/Z 的单位（SCS SDK placement）。
  2. **map metre（投影米）**：game unit 经 LCC 投影到 WGS84 后的真实地球米。每轴换算由 `libs/map/projections.ts` 定义：`metres = units × mapFactor × lengthOfDegree`，其中 lengthOfDegree = 6,370,997·π/180 = 111,194.874…；ATS 每轴系数（精算，lengthOfDegree = 111,194.874285）：东向 0.000176689948 → **19.647017 m/unit**，北向 −0.00017706234 → **19.688425 m/unit**（符号仅表示游戏 Z 轴与北向相反）；文档中可四舍五入为 19.6470/19.6884。**不再使用“1 游戏单位≈19.7553 米”作为统一定义**（该数字是特定路线/坐标差实测平均，允许在黄金对照中作为样例，不作定义）。
  3. **physical metre（现实米）**= map metre（投影后即真实世界米；世界相对现实被压缩约 1:20 是设计比例，不改变单位定义）。禁止写“1 游戏单位≈1/20 现实米”的反向表述。
  4. **MAP_SCALE=20**：产品用于把物理米换算为**游戏世界里程/ETA**的标称比例（server `remaining × MAP_SCALE`），用于显示“game miles”/游戏分钟；**不是坐标投影系数**，不得用于几何换算。
  5. **lngLat metre（经纬度平面米）**：仪表盘 MapLibre 地图上的平面近似距离（用于进度/线评分），与 map metre 的差异因纬度/投影而异，属显示层近似，需求须注明“近似”。
  6. **game minute**：游戏时钟分钟（game.time / local.scale 语义）；**real second**：真实秒（ETA/倒计时等待/交通灯）；**game mile**：游戏内显示里程（= 物理里程/1609.344 或引擎 job 距离口径，以 REQ-MAP-046..050 + P1 遥测实测为准，须给样例）。
- 归口：单位链权威 = REQ-MAP §1 + GLOSSARY §2；REQ-LIB/REQ-GEN/REQ-NAV 只能引用，不得重新定义；需要实测的黄金样例由 P5 evidence 补充。
- 要求修复：REQ-MAP §1/§017/§048、GLOSSARY §2.3、REQ-LIB-002、REQ-GEN §1 按上述改写；owner 列表见 p2-requirements-review.md P0-001/002。
- 依据：p2-requirements-review.md；libs/map/projections.ts；server MAP_SCALE 用法；session-172 证据。
## ADR-018 P3/P4 Go 工具链：升级到 Go 1.27.4（macOS 新版本兼容）

- 事实：本机 Go 1.22（/usr/local/go）生成的独立可执行文件在 macOS 27.2 上无法启动（dyld missing LC_UUID / abort）；Go c-shared dylib 可加载。已通过 Homebrew 安装 **Go 1.27.4**（/opt/homebrew/bin/go）并实测：独立二进制构建运行 OK（go-ok 1.27，exit 0）、c-shared dylib 构建 OK。
- 决策：P3/P4/P5 统一使用 Go >= 1.27 工具链；go.mod 加 `toolchain go1.27.4`，构建脚本/CI 显式使用 /opt/homebrew/bin/go（或 PATH 前置）；clean-room setup 脚本与 CI 文档须声明最低版本（>=1.23，推荐 1.27.x LTS 线）。旧 /usr/local/go 1.22 仅保留系统原有内容，不用于本项目。
- 影响：P3 的 Go 测试/实现、B2 sidecar 延迟复测（plugin 原型用 Python 代替的测量点）改用 Go 1.27 重跑；构建产物 dyld 兼容性问题消除。
- 依据：p3-plugin-b2-prototype.md 环境发现；本机实测 /tmp/gotest；plugin spike D3。
## ADR-019 P4 技术决策（parser/generator D-PG 批准）

- 批准 D-PG-02/03：纯 Go GDeflate 解码端口（Apache-2.0 NOTICE）与 vendor CityHash64 端口（MIT，pin 1.0.2，P1 addon 向量 + 真实归档全量校验）；P4-M1 hashfs spike 为硬门禁。
- 批准 D-PG-04/05/06/07/09/10/12：contours 默认自研（候选 polygol 仅在必需时）；jsonx 自研（bigint hex/ECMAScript 数字格式/确定性）；spritesheet 坐标表字节一致 + 像素容差 ≤2/255；roundabouts debug 写 outputDir（P5 登记差异）；性能预算按 P5 非回归门禁（wall ≤P1×1.05、RSS ≤P1×1.15）；不支持二进制 SII（REQ 无需求）；12 子命令全量实现。
- D-PG-01 目录：`internal/tools/parser`、`internal/tools/generator`（与 cli-lifecycle §6 的 cmd/internal 分层一致），共享 `internal/mapdata`、`internal/libs`、`internal/tools/cli`；如与 cli-lifecycle 细节冲突以本 ADR 为准并回写该文档。
- **D-PG-08 数据附录为 P4-M0 硬前置**：clean-room 不能读原 src，需把以下表从原实现提取为需求附录（REQ-MAP/REQ-GEN 附录或 map-data.ts 常量）：ATS 70 guard DLC 名+20 scsSource 映射、ETS2 26 guard+映射、AtsCountryIdToDlcGuard、LaneSpeedClass 默认限速表、company 分支后缀表、dealer 品牌表、usa-labels-meta 缺失策略、ferry 名称/特殊点/服务表、sector/PPD/PMG/DDS 版本矩阵、sprite .mat 白名单。任务 task-91。
- 依据：docs/refactor/06-go-design/parser-generator.md；REQ-MAP/GEN；plugin/building 设计。
## ADR-020 P3 启动决策（phase-3-plan D1-D6 批准）

- D1 批准：clean-room 仓库根允许 `go.mod`/`go.sum`（单 module `ats-co-driver`，go/ 实现与 tests/ 同 module 以便 import internal）；ADR-016 的“禁止产品源码”不涵盖 clean-room 自己编写的 Go 代码。
- D2 批准：P3-T2 fixture seal 范围 = 最小合成 map fixture（≤2MB）+ plugin.log 449 直行样本（已有 bug2 evidence 692 样本可裁剪）+ 小型 route/tile 黄金（总 ≤5MB），随 golden v1（task-97）生成并 seal 入 clean-room `assets/fixtures/`；其余真实数据场景列 P5。
- D3 批准：插件按 ADR-015 **B2**（最小 C++ shim + Go sidecar）排期；A/B2 最终裁决保留给用户，B2 设计可逆。
- D4 批准：P3 采用 4-6 个并行 agent、4 波次，wall-clock 3-4 天；写作用域按 WP 划分（每 agent 一个 WP 目录）。
- D5 批准：TBD 分类规则（P3 退出要求 0 未分类/0 blocked；P5/P6 清单由 lead 批准）；约 1,100 TBD token 由 tests/trace 工具登记。
- D6 批准：CI 放主仓库 GitHub Actions，checkout clean-room 仓库执行 P3/P4 门禁（不改 ADR-016 的 clean-room 结构）。
- 依据：docs/refactor/phase-3-plan.md §9；ADR-015/016/018；W3 acceptance；golden v1 task。
## ADR-021 插件 P3 测试规格批准（D1-D6 + sidecar env）

- D1 批准：fake SCS SDK host 直接复用并扩展 P1 `src/plugin/test/harness.cpp`（164 断言 oracle），仅加 sidecar 启动/端口注入/JSONL 控制/卸载循环。
- D2/D3 批准：覆盖率双口径——shim C line ≥95%/branch ≥85%（Windows 行由 Windows CI 统计）；Go sidecar statements/lines/functions 100%/branch ≥95%；P4 门禁 Go 全包 100% 行/函数。
- D4 批准：30min soak / 200 轮卸载走 nightly，PR 跑 smoke；Windows runner 不可用时登记 SKIP（P6 CI 必过）。
- D5 批准：CLEANUP-01..08 条件测试在 P2 决策前 skip；CLEANUP-01（插件 server 启动失败仍报 telemetry ready）判定为**修复**（低风险，P4 按修复后验收，P5 有意差异）；其余在 P3 TBD 决策时逐条处理。
- D6 批准 sidecar 测试注入 env（加入 ADR-013 测试 env 表）：`CODRIVER_PLUGIN_IPC`（sidecar IPC 端点/path）、`CODRIVER_PLUGIN_SIDECAR`（sidecar 可执行路径）、`CODRIVER_PLUGIN_HOME`（插件用户数据根，可选）；均需 `CODRIVER_TEST_MODE=1`（非 loopback 必须）；产品默认不设置。
- 依据：docs/refactor/phase-3-plugin-tests.md；ADR-013/015；REQ-PLUG。
## ADR-022 P4 启动决策（phase-4-plan D-P4-01..12 批准）

- **D-P4-01 包布局**（W0 一次定稿，写 go/README）：`internal/libs/{base,geom,proj,rtree,jsonx,ioutil}` + `internal/{mapdata,nav,parser,generator,platform,launcher,protocol,app/server,server/*,plugin,build,cli,version,logging,assets}`；cmd/ats-co-driver 为唯一入口。与 06-go-design 文档包名冲突处以本 ADR 为准，W0 回写 go/README。
- **D-P4-04 依赖**：stdlib 优先；仅 ADR-019 已批准端口（CityHash/GDeflate vendored + NOTICE）与逐项批准的第三方库；W0 建依赖 allowlist 检查。
- **D-P4-05 覆盖率**：internal+cmd statements/lines/functions **100%**；branch 用 Go cover block 近似 **≥95%** + 豁免清单（path/reason/ADR/executedIn，仅平台/CI 不可执行项）；不接受包级指标豁免。
- **D-P4-02/08 变更控制**：P3 测试即规格；P4 只能把 Require*Impl/marker 换成真实断言、可加 case/helper，**不得删/弱化 case 或静默 skip**；clean-room docs/assets 只读，变更走主仓库流程 + setup-cleanroom 重生成 + 重建 P3 红基线（lead 批准）。
- **D-P4-12 平台**：P4 本机 darwin/arm64 全绿；Windows/Linux 只要求交叉编译/build tag 编译通过，原生验收归 P6 CI；平台豁免登记 JSON。
- 门禁：G1 构建静态 / G2 全绿 / G3 -race / G4 覆盖率 / G5 golden+资产 / G6 接口完整 / G7 P5 黑盒交接 / G8 报告+tag；新增 gate-p4.sh（含 cl-verify/cl-wp/gate-coverage/gate-fixtures/gate-handoff）。P4 完成 = P3 测试全绿 + 覆盖/接口/golden 达标 + P5 可黑盒启动；tag p4-complete。
- 启动条件：P3 gate PASS + tag p3-complete。W0 由 lead/P4 owner 完成后再并行 W1/W3/W5。
- 依据：docs/refactor/phase-4-plan.md；ADR-018/019/020/021；phase-3-plan；W3 acceptance。
## ADR-023 RawRoute.distance/duration 语义裁定（P4），golden G-03 v1.1 重生成，P5 有意差异

- 事实（p4-spike-libs.md §2 实测）：G-03 sealed golden 的 payload distance/duration = route[] 全部边求和 **减去最后一条边**（P1 `reconstructPath` 差一错误：终点入边未计入）；route[] 元素本身与 graph 边一致，score 为全边加权和（正确）。
- 裁定：**RawRoute.distance/duration = 整条路线全量总计**（route[1..n-1] 所有边求和）；单位 distance=**game unit**、duration=**real second**、score=mode 加权和；不得用 map metre/物理米定义（ADR-017）。P4-W2 step totals 按全量总计实现，ARRIVE 步 0/0 不改变合计。
- golden v1.1（P4 前置）：G-03 重生成——payload distance/duration 改为全量总计（fastest 300/10、shortest 200/20、smallRoads 200/20、guard allowed 42/1），每 case 带 per-case 上下文（enabledDlcGuards/图变体），修 tie-break case 7（缺边/自相矛盾），可选输出 distanceEdgesSum/durationEdgesSum。G-03 golden sha 将变化，旧 golden 不再作为 P4 断言。
- P5 影响：P1 的“少最后一条边”修正后显示里程/ETA 会变长（一条 graph 边，约 100–1000 game unit，折合 2–20 km map metre 量级）→ 登记为**有意差异**（缺陷修复），不属于回归；P5 对照按新契约或标注差异。
- 需求文本冲突：REQ-NAV 行 141/790 的 “distance=物理米（=map metre）” 与 IFACE gameMeters/REQ-MAP-017/ADR-017 冲突 → 以本裁定为准，主仓库 REQ-NAV 由 lead 修订（P2-fix 补充），clean-room docs 随下次 refresh 同步。
- 依据：docs/refactor/reports/p4-spike-libs.md §2；navigation.ts RawRouteSuccess；REQ-MAP-017；ADR-017；G-03 数据。
## ADR-024 第三方依赖批准：go-winio（Windows named pipe）

- 批准 `github.com/Microsoft/go-winio v0.6.2`（MIT）及其间接依赖 `golang.org/x/sys v0.10.0`（BSD-3-Clause），仅用于 Windows 插件 IPC 的 named pipe（`internal/plugin/ipc_windows.go`，`//go:build windows`）；非 Windows 构建不引入。
- 依据：ADR-021 D6 / ADR-015 B2 要求 Windows IPC；W7b 已用 go-winio 实现 Go 侧 owner-only ACL pipe 并通过 GOOS=windows build/vet。
- 要求：go.mod/go.sum 固定版本、tests/scripts/deps-allowlist.txt 登记、THIRD-PARTY-NOTICES 增补 MIT/BSD 文本、许可证报告（P4-W9b notices 测试）纳入；C++ shim 侧 Windows named-pipe 客户端在 P4-W7c 实现并仅 Windows 编译。
- 依据：docs/refactor/reports/p4-wp7b-plugin-hardening.md §6；ADR-019 依赖政策（stdlib 优先、逐项批准）。
## ADR-025 P4 门禁口径补充（G2/G3/G4/G6）

- **G4 覆盖范围**：P4 G4 = Go `internal/**` + `cmd/**` statements/lines/functions 100%、branch block ≥95%+豁免（ADR-022）；**C/C++ shim 覆盖率不属于 P4 G4**，按 ADR-021 D2 目标（line≥95%/branch≥85%）由 P6 CI 的 llvm-cov（macOS）+ Windows CI 统计并门禁；P4 记录实测值（当前 line 84.8%/branch 62.4%，见 p4-wp7c-plugin-final.md）作为 P6 起点，不视为 P4 未达标。
- **G2 skip 政策**：允许 **env-gated 环境依赖测试** skip（如 TestParserRealArchiveStreaming 需要真实 ATS 目录、real-map server smoke）；必须登记在 tests/reports/p4-skip-registry.json（test ID/reason/env），gate 只接受 registry 内 skip，其余 skip=FAIL。
- **G3 race**：PR/常规门禁跑 product 测试 `-race`（排除 30min soak 等 slow 用例）；nightly 跑全量含 slow。
- **G6 接口口径**：使用 implementable/design-only 政策（docs/refactor/reports/p4-interface-policy.md）：implementable 215 目标 100%；design-only 1661 按 ADR 理由豁免，不进入分母。
- **G1 依赖 allowlist**：go-winio v0.6.2 + golang.org/x/sys v0.10.0（ADR-024）已批准；其他第三方须逐项 ADR。
- 依据：docs/refactor/reports/p4-completion-audit.md（v2）、p4-interface-policy.md、p4-wp7c-plugin-final.md、W5b/W6f-1 覆盖率口径。

## ADR-036 自托管 CI 的贡献者边界与作弊风险控制

- 背景/用户裁决（2026-12-04）：自托管 runner 可以保留，但（1）只有自己的代码更改才能走这条渠道，不能为其他贡献者负担；（2）CI 仍在必要时跑 macOS CI，同时准许贡献者使用 GitHub 免费 CI 或自己的 CI，任选其一通过即可；执行前必须检查第三方贡献者作弊风险。
- 现状核查：仓库协作者 1 人、无 Actions secrets、默认 workflow token 为 read、自托管 runner 为**仓库级**、两个 self-hosted workflow 均无 `pull_request` 触发；fork PR 审批策略已提升为 `all_external_contributors`；master 已启用分支保护（1 人 review + CODEOWNERS 强制 + 必需状态检查）。
- 作弊风险（pwn request）：若自托管 workflow 存在 `pull_request` 触发，外部 PR 可在维护者机器上执行任意代码。当前不可利用（无该触发器；即使改了 workflow 也需先合并，而合并需 CODEOWNERS 审批）。
- 三道纵深防御：1) workflow 运行时安检——self-hosted job 首步拒绝 `pull_request`/`pull_request_target` 事件、非本仓库、非 `refs/heads/master`；2) fork PR 全量人工批准；3) CODEOWNERS + 分支保护，`.github/`、`tests/scripts/`、`tests/coverage-exemptions.json`、`plugin-shim/`、`tests/plugin/` 的改动必须维护者审批。
- 贡献者三条路径任选其一：A) `contributor-ci.yml`（全托管 ubuntu/windows/macos，PR 自动跑，不碰自托管）；B) 贡献者本机跑同一套命令并贴结果；C) 维护者自托管 macOS（仅自己的提交/master 验证）。
- 关键设计：门禁脚本都在仓库内，判定逻辑只有一份，谁执行都一样，因此「贡献者用自己 CI 通过」不等于降低标准。
- 成本边界：自托管 runner 只服务 `@anyingiit` 的提交与 master 验证；外部 PR 走全托管，永不占用自托管机器。
- 后果：保留 macOS 真机 + 真实游戏数据两条必须自托管的车道（ADR-033/034）；贡献者不会因等待自托管资源卡住，也不会给维护者带来机器负担；作弊面被三层封住。
- 依据：docs/ADR-036-self-hosted-ci-policy.md；实测命令见第 9 节。

## ADR-037 产品形态：headless supervisor + 单一开关；发行 = macOS Homebrew 标准二进制 / Windows console+portable / Linux tar.gz

- **决策（产品形态）**：产品对用户的契约收敛为**一个二进制 + 一个开关**——「安装一次，启动一个东西；关掉它，一切结束」。唯一前台进程是 headless supervisor（`internal/supervisor`），它拥有整条启动链：preflight（单实例 OS 文件锁 + 清理上次异常退出的残留 + 预留 loopback 端口 + 写会话记录）→ 隐藏启动插件 sidecar（显式 `-ipc`/`-http`，等 `/stats` 就绪 ≤5s）→ 首次检查（仅在插件/地图过期时：找游戏目录、安装/更新插件、可续建地构建地图、准备语音）→ 启动 dashboard server 子进程（等 `ready: open` 与 `GET /api/meta` 200）→ ready（打开控制页，1s 探针，崩溃子进程按 0.5/1/2/4/8s 退避重启，5 分钟窗口 5 次后进入 `failed` 等人工重试）→ 关闭（逆序 server 再 sidecar，各 5s 宽限后进程组/Job Object 强杀，清锁与 run 记录，SIGINT/SIGTERM 退出 0）。用户看不到 sidecar、server、顺序和端口。**单一开关入口就是无参启动**：`ats-co-driver`（等价显式 `ats-co-driver supervise`）即启动整条链，brew wrapper、Windows 便携说明、Linux `install.sh` 都指向它。`internal/cli` 的解析契约不变（无参仍解析为 `launcher`），由 `launcher` 处理器默认转交 supervisor；`--legacy-launcher`/`CODRIVER_LEGACY_LAUNCHER=1` 与 `--headless`/`CODRIVER_HEADLESS=1` 是排障/P5 回归逃生门（ADR-013 的单二进制/CLI 契约不变，`launcher`/`server`/`tools`/`version`/`help` 保留）。
- **决策（顺序无关）**：插件 shim 每 300ms 重连、server 的插件桥每 2s 重连，因此「先开游戏还是先开应用」永不失败；**唯一例外**是首次插件安装/更新必须关闭游戏（游戏不热重载 dylib），UI 只说「关闭游戏后点重试」，**绝不主动杀游戏进程**。
- **决策（关闭语义四层）**：L1 正常关闭（Ctrl+C、关闭控制台窗口、退出终端、SIGTERM）全部汇入同一个 Shutdown；L2 父死保护——子进程持 stdin lifeline（EOF→优雅退出），Unix 另有进程组（`Setpgid` + `kill(-pid)`）、Linux `Pdeathsig`、Windows Job Object（`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`）；L3 下次启动 janitor 清理残留（陈旧 run/lock 记录、UDS、`*.part`），只删本产品拥有且能证明已死的对象、从不杀无法证明属于本产品的进程；L4 测试断言无遗留 PID/端口/锁。**诚实边界**：正常退出 100% 干净，异常退出有两道安全网，最坏情况是下次启动自清理——不是数学保证，文档不得夸大。
- **决策（控制面）**：supervisor 在**自己的 loopback 端口**（默认 8081，`--control-port`/`CODRIVER_CONTROL_PORT`，被占用回退临时端口）提供冻结的控制 API：`GET /`（内嵌健康页）、`GET /api/health`（state/每子进程状态·pid·uptime·restarts·lastError/端口）、`GET /api/events`（SSE 状态迁移）、`POST /api/restart/<sidecar|server>`、`POST /api/shutdown`、`POST /api/retry`（离开 `failed`）。它**不得**给 dashboard server 增加任何端点（ADR-002/ADR-013 冻结的 server 契约保持一字不改，尤其没有 `/health`）。二次启动：锁被活进程持有且控制 API 应答时，新进程只打开已运行实例的控制页并退出 0，**不 spawn 任何东西**。
- **决策（发行形态）**：macOS = **自定义 tap `anyingiit/homebrew-codriver` 的 Homebrew 标准二进制**（每架构 release tarball + 预编译 bottle；formula 装进 `libexec` 并写 `bin/ats-co-driver` wrapper 导出 `CODRIVER_PROGRAM_DIR`，使既有 `<ProgramDir>/plugin/ats_codriver.dylib` 查找成立；caveats 讲清单一开关与升级前先退出；**无 `.app`、无 codesign、无公证、无 `brew services`**）；Windows = **console-subsystem exe + 便携 zip 为主产物**（console 窗口就是开关；supervisor 以无额外可见窗口方式启动 sidecar/server 并重定向输出；便携 zip 无需管理员，可选 Inno 安装器保留；Authenticode 签名推荐但不要求）；Linux = 与 macOS 同形的 **tar.gz**（bin/、plugin/、licenses、desktop 项与 `install.sh` 安装用户级 wrapper，无系统安装器）。三平台都：应用**从不自更新**、更新由 brew/用户替换负责、用户数据（地图/语音/设置）不随卸载删除。
- **决策（发布 CI）**：tag 触发的托管 runner 三平台矩阵构建二进制 + shim、按平台打包、发布 sha256、并从 release tarball 的 sha256 渲染 brew formula；不需要证书/secrets（不签名）。
- **决策（测试政策）**：状态机是纯 Go，注入进程/探针/时钟/锁/准备/浏览器端口；用 ready/crash/hang/ignore-SIGTERM/exit-on-stdin-EOF 的 fake-child 二进制定型进程集成测试；不做 GUI/WebView 测试、不做像素测试；默认 `go test ./...` 只增加几秒；`internal/supervisor` 与 `internal/**` 同受 100% statements 门禁。
- **影响**：ADR-013 的「server 子进程退出 → launcher 记录并按退出码退出」不再是默认用户路径——server 退出现在是**崩溃**，supervisor 退避重启并在预算耗尽后进入 `failed`；`launcher.lock` + `/api/connect` 形状探测（ADR-013 有意差异 #3）升级为 OS 文件锁 + run 记录 + 控制页导航；setup 页 + 1800ms 固定交接（REQ-LAUNCH-SERVER-001）被 supervisor 的握手就绪与常驻控制页取代（`server` 子命令直跑时仍保持旧交接语义，供 harness/排障）；`run/` 是新增的内部运行时目录（不属于 P1 用户可见契约）。这些须在 REQ-LAUNCH §19.3 有意差异清单增补，P7 之后的回归按本 ADR 验收。
- **有意差异（相对 ADR-013/REQ-LAUNCH 旧契约，均须在 P5/P7 差异清单登记）**：1) launcher 不再把 server 退出当进程退出，改为崩溃重启（单一开关要求「我关才停」）；2) 新增 supervisor 控制 API 与常驻健康页，但 server 契约纹丝不动（没有 `/health`）；3) 首次准备从 setup 页 + 固定等待改为状态机阶段 + 握手就绪；4) 单实例判定改为 OS 文件锁（进程死亡内核释放，不会被 stale pid 误判）；5) 安装产物从 `.app`+zip+Inno 变为 brew 标准二进制 / console+portable / tar.gz。
- **明确非目标**：不做 `.app` 或 cask 壳（未来若做只能是复用同一 supervisor 的外壳，另立 ADR）；不做 brew services、不做开机自启/登录项、不做托盘/菜单栏常驻；**不承诺普通 macOS 用户能双击运行**（Homebrew 是开发者工具，macOS 13+ 写游戏 `.app` 还会触发 App Management 授权，这两条摩擦必须写进 README）；不做应用内自动更新；不做系统级安装器（Linux 的 deb/rpm/systemd）。
- **依赖变更**：`golang.org/x/sys` 由间接依赖提升为**直接依赖**（仍为 v0.34.0，BSD-3-Clause，ADR-024 已批准的同一模块），原因仅限 Windows 的 `LockFileEx`/`CreateJobObject`/`JobObjectExtendedLimitInformation`（`internal/sys/lock_windows.go`、`internal/sys/job_windows.go`）；非 Windows 构建不引入该用法。ADR-024 记录的 v0.10.0 为其时点版本，模块与许可证不变，不构成新增第三方依赖。
- **依据**：docs/06-go-design/supervisor.md（状态机/探针/关闭/控制 API/测试）、docs/06-go-design/distribution.md（产物/布局/formula/CI/摩擦）、REQ-BUILD §0.6、REQ-LAUNCH §19（GO-001..GO-012，其中 SERVER-005/GO-002/GO-007 的默认入口语义按本 ADR 变更）、REQ-PLUG（固定 25555 与 `/stats`）、REQ-UIAPI（`/api/meta` 就绪）、ADR-002/013/026/036、`internal/supervisor`、`internal/sys`、`internal/build`（macOS 打包/Windows portable/Inno）、`internal/ci`（`package-linux`/构建矩阵）、`.github/workflows/*.yml`。