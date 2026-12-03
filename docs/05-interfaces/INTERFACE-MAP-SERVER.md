# INTERFACE-MAP-SERVER — server 组合接口索引与 REQ 追踪（P2-W2q 草案）

| 项目 | 值 |
|---|---|
| 状态 | 草案（2026-12-03，nav agent；任务 task-48） |
| 接口文件 | docs/refactor/05-interfaces/server.ts（805 行；57 个导出声明：42 interface + 11 type + 4 enum；108 方法；task-60 补全 @req/C5） |
| 需求依据 | REQ-UIAPI（66 条）、REQ-TEL（61 条）、REQ-SUG（61 条），交叉 REQ-NAV/REQ-MAP/REQ-PLUG/REQ-PLAT/REQ-NFR |
| 行为权威 | P1-WP7 server 测试（src/packages/apps/codriver/tests/server/*，task-8 in_progress） |
| 依赖接口 | navigation.ts（导航域）、map.ts（地图域）、map-data.ts（数据 schema）、libs.ts（基础/日志）、platform.ts（平台能力）、plugin.ts（插件协议）、web.ts（仪表盘线格式/AppSettings/WsServerMessage） |
| 校验 | cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/server.ts → 0 error；全部接口文件一起 0 error |
| 规则 | 不重复声明已有域类型：server.ts 只做 import/re-export + 组合接口；语言中立；每方法 @req 与 @pure/@stateful；可机械翻译 Go |

## 1. 接口索引（13 节）

| 节 | 内容 | 主要接口 | REQ |
|---|---|---|---|
| §0 | 共享类型 import/re-export（navigation/map/map-data/libs/platform/plugin/web） | — | 全局 |
| §1 | 服务配置/启动相位/运行时/依赖/状态 | ServerConfig、StartupPhase、ServerDependencies、ServerFailure、ServerStartupResult、ServerRuntime、ServerServices、ServerStatusSnapshot、ServerPlatform | UIAPI-131..134、PLAT-001 |
| §2 | 插件桥 | PluginConnectionState、PluginBridgeConfig、PluginBridge、PluginFrame | TEL-001..009、PLUG-001..010 |
| §3 | 遥测 ingest | TelemetryStage、TelemetryPipelineTiming、TelemetryEvent、TelemetryDerivedState、TelemetrySnapshot、TelemetryIngest | TEL-001..085、NFR-003 |
| §4 | 地图运行期 | MapReadiness、MapRuntimeConfig、MapRuntime | MAP-002/022/026/029/030/031/039/042 |
| §5 | 路线编排 | RoutePlanErrorKind、RoutePlanRequest、RoutePlanResult、RouteReplanTrigger、RouteOrchestrator、RouteEvent | NAV-031..042、UIAPI-015..019/028 |
| §6 | 建议编排 | SuggestionContext、SuggestionDecision、ActionPrompt、SuggestionOrchestrator | SUG-001..095、UIAPI-020..022 |
| §7 | 语音导演 | VoiceCueKind、VoiceUtterance、VoiceOutputSink、VoiceDirector | NAV-037/038/039、UIAPI-009、PLAT-050 |
| §8 | 仪表盘 HTTP/WS/静态 | HttpApiResult、DashboardHttpApi（23 方法）、DashboardWsClient、DashboardWsHub、DashboardStaticService、DashboardService | UIAPI-001..030/101..125、WEB 客户端契约 |
| §9 | 输入控制 | ControlAction、ControlActionResult、ControlsService | SUG-010/012、PLUG-040/041 |
| §10 | 持久化/设置 | PersistenceService、SettingsService | UIAPI-005/006/121..125 |
| §11 | 错误/指标/组合根 | ServerErrorKind、ServerError、ServerMetricsSink、ServerFactory、ServerDomain | UIAPI-131/141、NFR-003 |

## 2. REQ 覆盖矩阵

> **验证（task-60）**：SERVER 域必需 REQ 集 = REQ-UIAPI 66 + REQ-TEL 61 + REQ-SUG 62 = **189**；server.ts 引用 **189/189（interface-gate C4 100%）**；C5：方法 purity 109/109、@units 0 缺失、@coords 0 缺失（gate C5 server=0/0/0）。REQ-UIAPI-135..140（启动/横切组）标注在 ServerRuntime/ServerErrorKind 组。

### 2.1 REQ-UIAPI（66/66）

| REQ 范围 | 接口/方法 | 备注 |
|---|---|---|
| UIAPI-001..004 | DashboardHttpApi.getMeta/getConnectInfo/getQrSvg/getCities；MapRuntime.httpApi | /api/meta、/api/connect、/api/qr.svg、/api/cities |
| UIAPI-005..006 | SettingsService；DashboardHttpApi.getSettings/putSettings；PersistenceService | settings GET/PUT + mergeDeep + 持久化 + 广播 |
| UIAPI-007..009 | DashboardHttpApi.getMapDlc/getVoices/testVoice；MapRuntime.dlc；VoiceDirector | mapdlc/voices/voice-test |
| UIAPI-010..014 | DashboardHttpApi favourites/search/putJobEarliest；PersistenceService | favourites CRUD、/api/search、job/earliest |
| UIAPI-015..019 | RouteOrchestrator；DashboardHttpApi.getRoute/createRoute/clearRoute/removeRouteStop/requestJobRoute | route GET/POST/DELETE/job |
| UIAPI-020..022 | SuggestionOrchestrator；DashboardHttpApi acceptSuggestion/dismissSuggestion/suggestStop | 建议 HTTP |
| UIAPI-023..030 | DashboardStaticService；MapRuntime.tiles/assets/style | 静态/sprites/tiles/MapLibre/错误码横切 |
| UIAPI-101..120 | DashboardWsHub；WsServerMessage/WsClientMessage（web.ts） | 12 类 WS 消息 + hello/10Hz state/pos + 客户端 press/action |
| UIAPI-121..125 | PersistenceService；SettingsService | settings/favourites/job-windows 原子写 |
| UIAPI-131..141 | ServerConfig/StartupPhase/ServerFailure/ServerStartupResult/ServerErrorKind/ServerError/ServerMetricsSink | 启动失败/状态/错误/边界 |

验证：DashboardHttpApi 23 个方法与 REQ-UIAPI §6.1 的 21 个 DashboardHttpClient 方法对应（requestRoute 拆为 getRoute+createRoute，另加 getQrSvg 对应 UIAPI-003）。
WS：WsServerMessage 12 类、WsClientMessage 2 类引用 web.ts（server.ts 不重复声明线格式）；Server 只声明 hub/生命周期。

### 2.2 REQ-TEL（61/61）

| REQ 范围 | 接口/方法 | 说明 |
|---|---|---|
| TEL-001..009 | PluginBridge（connect/disconnect/onFrame/onStatus）、PluginFrame、TelemetryIngest.ingest/markDisconnected | 连接/重连、帧接收、容错、唯一 ingest 通道、断线降级、暂停门控、背压 |
| TEL-010..022 | PluginFrame.decoded -> TelemetryIngest；TelemetryDerivedState | 43 channel 消费矩阵、placement/speed/fuel/wear/job cargo 等 ingest |
| TEL-030..039 | TelemetryIngest.pipelineTimings/snapshot/onEvent | 管线阶段、周期工作、事件/指标 |
| TEL-045..049 | TelemetryIngest.dashboardState/positionMessage；DashboardWsHub | 10Hz state 快照/pos 线格式（web.ts 权威） |
| TEL-055..064 | TelemetryIngest.derivedState/dashboardState | 派生计算（ETA/时间/门控）委托 navigation.ts |
| TEL-070..077 | TelemetryIngest.onEvent；ServerRuntime.status | 输入回传/错误降级/边界 |
| TEL-080..085 | PluginBridge.press；ControlsService.perform | dashboard→server→plugin 输入回传 |

### 2.3 REQ-SUG（61/61）

| REQ 范围 | 接口/方法 | 说明 |
|---|---|---|
| SUG-001..008 | SuggestionOrchestrator.check/current；SettingsService | 模式 off/ask/auto、门控/顺序/节流、语音/事件开关 |
| SUG-010..018 | SuggestionOrchestrator.bestStop；SuggestionContext | 前置条件、候选池/设施过滤/DLC、route-aware/off-route 排序、可达性 |
| SUG-020..025 | SuggestionOrchestrator.accept/dismiss/onSuggestion | 建议生命周期状态机/广播 |
| SUG-030..036 | SuggestionOrchestrator.check；RouteOrchestrator | reason 文案/语音模板/route-aware restPlan |
| SUG-040..044 | SuggestionOrchestrator.prompt；ActionPrompt；ControlsService | Enter 动作提示/state.here |
| SUG-050..054 | SuggestionOrchestrator.bestStop；MapRuntime.usableNodes | 候选可达性/DLC 过滤边界 |
| SUG-060..064 | SuggestionOrchestrator.accept；RouteOrchestrator.addWaypoint | 接受建议副作用（加 waypoint+replan+广播） |
| SUG-070..073 | SuggestionOrchestrator.check | 需求优先级/节流状态 |
| SUG-080..086 | SuggestionOrchestrator.check/current | 休息计划/ETA 集成（navigation.ts） |
| SUG-090..095 | SuggestionOrchestrator.reset；DashboardWsHub | 清空/地图重载/边界 |

### 2.4 交叉域

| 域 | 覆盖 | 说明 |
|---|---|---|
| REQ-NAV | 031..042（RouteOrchestrator 委托 NavigationSession）、037/038/039（VoiceDirector）、040（replan 触发）、054（WS route 负载经 web/nav 类型） | 算法/状态机在 navigation.ts，本文件只做编排 |
| REQ-MAP | 002/022/026/029/030/031/039/042（MapRuntime 委托 map.MapDomain/MapTileService/MapDlcRuntime/MapHttpApi/MapAssetService） | 地图域实现不重复 |
| REQ-PLUG | 001..010（PluginBridge）、040/041（ControlsService press） | 帧编解码/按键在 plugin.ts |
| REQ-PLAT | 001（平台能力注入）、050（语音/Piper） | 能力 provider 在 platform.ts |
| REQ-WEB | 线格式：AppSettings/WsServerMessage/DashboardState/RouteViewModel/... 全部 re-export（web.ts 权威） | 本文件不定义线格式 |
| REQ-NFR | 003（指标 sink） | ServerMetricsSink |

## 3. 状态 / 线程 / 异步语义矩阵

| 接口 | 语义 | 并发 | 生命周期/说明 |
|---|---|---|---|
| ServerConfig / StartupPhase / ServerFailure / ServerStartupResult / ServerStatusSnapshot | 值对象 | 只读 | 启动后不可变；status 快照可随时读 |
| ServerRuntime | @stateful | 查询线程安全；start/stop 单写 | 由 factory 创建；start 幂等；stop 后不可重启 |
| ServerServices / ServerPlatform / ServerDomain | 组合（无自身状态） | 只读 | 依赖注入容器 |
| PluginBridge | @stateful @async | 单事件循环；send 串行 | connect/disconnect 幂等；重连策略见 REQ-TEL-001 |
| PluginFrame / PluginConnectionState | 值对象 | 只读 | 帧解码后不可变 |
| TelemetryIngest | @stateful @threadsafe | 读并发安全；ingest 单写 | 每帧串行处理；snapshot 10Hz 缓存；reset 由断线/重连触发 |
| TelemetryDerivedState / TelemetrySnapshot / TelemetryEvent | 值对象 | 只读 | 快照只读；事件回调不得阻塞 pipeline |
| MapRuntime | @stateful @async | initialize 单写；查询读并发 | 启动时 initialize；applyOwnedDlcs 串行；tile 重建期间旧数据可读 |
| MapReadiness / MapRuntimeConfig | 值对象 | 只读 | — |
| RouteOrchestrator | @stateful @async | 路线命令串行（ADR-007 排队）；查询读并发 | 持有 ActiveRoute；命令来自 HTTP/WS/建议；广播经 DashboardWsHub |
| RoutePlanResult / RouteEvent / RoutePlanRequest | 值对象 | 只读 | 错误分类映射 HTTP 状态 |
| SuggestionOrchestrator | @stateful @async | 单事件循环 | accept/dismiss 与路线/广播事务性；节流状态内部 |
| SuggestionContext / SuggestionDecision / ActionPrompt | 值对象 | 只读 | — |
| VoiceDirector | @stateful @async | 串行播报 | 去重/间隔状态；sink 可降级为 null |
| DashboardHttpApi | @stateful @async | 每请求独立；内部共享服务需线程安全 | 输入校验/状态码见 UIAPI §5.1 |
| DashboardWsHub | @stateful | 需锁（连接集合） | 广播顺序=注册顺序；关闭后忽略发送 |
| DashboardStaticService | @stateful @async | 读并发 | 路径穿越防护/404/403 语义 |
| DashboardService | @stateful | 组合 | startBroadcast 幂等 |
| ControlsService | @stateful @async | 串行状态机 | enter/refuel/engine 状态；按键经 PluginBridge |
| PersistenceService | @stateful @async | 单写（原子写） | settings/favourites/job-windows；读损坏降级 |
| SettingsService | @stateful @async | 串行 patch | 与 Persistence 一致；广播 settings 由 Dashboard 完成 |
| ServerError / ServerMetricsSink / ServerFactory | 值对象/能力 | 指标 sink 需线程安全；factory 无状态 | factory.create 不抛未捕获异常 |

## 4. Go 机械翻译规则（server 组合域补充）

| TS 声明 | Go 目标 | 备注 |
|---|---|---|
| ServerRuntime/ServerServices | struct + interface 字段 | 依赖注入；wire 在 main/launcher 装配 |
| ServerConfig/Dependencies/值对象 | struct | JSON tag 按需；路径用 string |
| StartupPhase / enum | int 常量 | 顺序值即相位 |
| @stateful 方法 | struct 方法 + sync.Mutex/单 goroutine | 明确生命周期；查询用 RWMutex |
| @async | 方法接受 context.Context，返回 (T, error) | 超时/取消贯穿 plugin/HTTP/voice |
| 事件广播（DashboardWsHub/onRouteEvent） | subscriber 列表 + channel/回调 | 顺序/背压语义见 §3；不得阻塞 pipeline |
| 10Hz tick | time.Ticker + snapshot 缓存 | 节拍对齐/丢帧计数 |
| plugin frame | 从 plugin 协议包解码（plugin.ts 对应 Go 包） | 不做交叉重复定义 |
| 线格式（WsServerMessage/DashboardState/AppSettings） | 引用 protocol/web 共享包（Go struct） | 本接口不重复定义；@pending protocol.ts 抽取 |
| HTTP 结果 | status int + body struct/error | 状态码映射 REQ-UIAPI §5.1（400/404/409/500） |
| 原子写 | 临时文件 + os.Rename | PersistenceService 语义 |
| 语音 sink | interface + Piper/PC 实现注入 | 失败静默降级并记录 |
| 指标 | 计数/直方图接口 | 可接 Prometheus；测试可用 no-op |
| 错误 | error 返回 + kind 分类 | 禁止 panic/process.exit（启动失败返回 ServerFailure） |

## 5. P1-WP7 行为权威、测试映射与 app-server 边界

### 5.1 行为权威

- P1-WP7（task-8，in_progress）的 server 测试是**行为唯一权威**：本接口的字段/状态码/时序若与测试不一致，以测试为准并由 app-server review 修正。
- 本接口为 P4 组合层抽象：领域算法/数据结构仍由 navigation.ts/map.ts 权威描述；server.ts 只编排。

### 5.2 P1 测试文件映射

| P1 测试文件（apps/codriver/tests/server/） | 覆盖接口 |
|---|---|
| bootstrap-defaults.test.ts | ServerRuntime/ServerConfig/StartupPhase/SettingsService.defaults |
| http-routes.test.ts | DashboardHttpApi、DashboardStaticService、MapRuntime.httpApi、DashboardWsHub |
| dlc-timers.test.ts | MapRuntime.applyOwnedDlcs/onMapDataChanged、DashboardWsHub(mapdata) |
| routing.test.ts | RouteOrchestrator.requestRoute/requestJobRoute/replan |
| driving.test.ts | TelemetryIngest、RouteOrchestrator.progress |
| job-delivery.test.ts / job-extra.test.ts | RouteOrchestrator.deliveryTiming/requestJobRoute、TelemetryIngest.jobState |
| suggestions.test.ts / needs-extra.test.ts | SuggestionOrchestrator（check/bestStop/accept/dismiss/prompt） |
| controls.test.ts | ControlsService、PluginBridge.press |
| voice-distances.test.ts | VoiceDirector（短语/时机）、VoiceOutputSink |
| network.test.ts | DashboardWsHub/StaticService/ConnectInfo |
| synthetic-map.test.ts | MapRuntime.initialize、MapReadiness |
| game-docs-default.test.ts | ServerPlatform（路径/游戏文档目录） |
| harness.ts / platform-mock.ts | 测试基础设施（fixture/平台 mock） |

### 5.3 与 app-server 的边界

1. 本接口由 nav agent 起草；app-server 完成 P1-WP7 后负责 review 并回填 @pending（见 §6 清单）。
2. 命名/字段若与 server 实现不符：以 P1 测试为准调整本接口，保持其它域接口引用不变。
3. app-server 不修改 navigation.ts/map.ts 等域接口；跨域调整走 INTERFACE-INDEX/lead。

## 6. @pending 与开放问题（需 app-server / lead 回填）

| # | 事项 | 说明 |
|---|---|---|
| 1 | protocol.ts 抽取 | 当前 WsServerMessage/DashboardState/AppSettings 引 web.ts；计划抽 protocol.ts 为 server/client 共享线格式权威（server.ts 用 re-export 兼容） |
| 2 | settings 校验策略 | REQ-UIAPI §7-5：PUT 字段校验/非法值处理未定；SettingsService.patch 语义待定 |
| 3 | voices 列表格式 | REQ-UIAPI §7-9 / REQ-PLAT：Piper+系统语音混合列表格式未定 |
| 4 | 路线命令并发 | ADR-007：HTTP 并发请求服务端串行排队；RouteOrchestrator 需明确队列/409 语义 |
| 5 | 10Hz tick 归属 | TelemetryIngest 还是 DashboardService 驱动 tick，需与 P1 WP7 实现对齐 |
| 6 | /api/status 等扩展端点 | 当前 P1 无该端点；ServerStatusSnapshot 为接口预留，是否暴露待 lead |
| 7 | 插件重连/按键盘语义 | PressPolicy/TEL-007 背压与丢失语义需 app-server 按测试确认 |
| 8 | 静态资源 MIME/缓存 | DashboardStaticService 的 Cache-Control/MIME/ETag 见 REQ-UIAPI-023/024；tiles 复用 map.ts |
| 9 | 配对码/鉴权 | REQ-UIAPI/REQ-PLUG 的 pairingCodeTtlMs/会话绑定；本接口暂以 ConnectInfo/ClientProtocol 引用 |
| 10 | 指标端点 | ServerMetricsSink 数据是否暴露 /metrics 未定（REQ-NFR-003） |
| 11 | demo 模式 | GET /api/settings 仅 demo 模式（UIAPI-005）；demo/真实模式切换归属待确认 |
| 12 | 持久化文件名/格式 | settings.json/favourites.json/job-windows 的字段与原子写细节；PersistenceService 已给方法签名 |

## 7. 统计与自检

- server.ts：**805 行**；57 个导出声明（42 interface + 11 type + 4 enum）；108 方法；@req 标签 107 处/91 个唯一 token；**SERVER 域覆盖 189/189（gate C4 100%）**（REQ-UIAPI 66 + REQ-TEL 61 + REQ-SUG 62；范围型 token 如 REQ-TEL-010..022/REQ-SUG-011..018 由 gate 展开）；C5：purity 109/109、units 0 缺失、coords 0 缺失。整体 gate 仍 FAIL 是因其它域（plugin/build/launcher/platform/libs/web）未达标，不属本文件。
- 校验：server.ts 单独 tsc --strict → 0 error；全部接口文件一起 → 0 error；无重复声明（本文件仅 import/re-export 已有域类型）。
- 自检：
  - [x] 只组合不重复：AppSettings/WsServerMessage/DashboardState/RouteViewModel 等全部 re-export web.ts；导航/地图/平台/插件类型全部 re-export 对应接口文件。
  - [x] 每方法有 @req 与 @pure/@stateful（状态机/生命周期语义见 §3）。
  - [x] 语言中立：无 Node/浏览器专有类型（HTTP/WS/文件/时钟/语音全部经 platform.ts 能力接口）。
  - [x] 可机械翻译：§4 给出 Go 组合层规则；线格式与域类型有唯一 Go 包映射。
  - [x] app-server 边界/回填清单见 §5.3/§6。
- 维护：app-server review 后回填 @pending；REQ-UIAPI/TEL/SUG 条目变更时同步 §2 矩阵；本文件纳入 INTERFACE-INDEX（由索引 owner 更新）。

---

**task-60 补全记录（2026-12-03）**：server.ts 增加 109 条归属 REQ 引用（范围型 token 覆盖 REQ-UIAPI/TEL/SUG 全量 189），补 DashboardHttpApi 23 个方法 + ServerMetricsSink 2 个方法的 @async/@stateful（C5 purity 25→0）、@units 5 处（job-earliest/clientCount/observe 等）、@coords 1 处（positionMessage；另 addWaypoint/createFavourite 同步补 @coords）；tsc --strict 0 error；interface-gate server.ts 行：C4 100% (189/189)、C5 purity/units/coords 0/0/0。行为权威仍为 P1-WP7 测试（§5.3）。
