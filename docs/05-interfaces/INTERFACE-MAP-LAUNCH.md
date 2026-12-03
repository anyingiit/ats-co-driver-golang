# INTERFACE-MAP-LAUNCH — 启动器域接口 ↔ REQ ↔ P1 ↔ P3 映射（task-108 @req 补齐后）

| 项目 | 值 |
|---|---|
| 状态 | P2 接口草案 → **P2-gate（task-61）protocol re-export / C4 补全 + task-108 GO @req** 后 |
| 对应接口 | `docs/refactor/05-interfaces/launcher.ts` — **129 个顶层声明 / 1362 行**（94 interface + 17 type + 17 const + 1 function，另有 6 条 protocol re-export），`tsc --noEmit --strict` 通过（gate C1） |
| 对应需求 | `docs/refactor/04-requirements/REQ-LAUNCH.md`（86 条 REQ = 74 legacy + §19 GO-001..012；**interface-gate C4 = 86/86 = 100%**） |
| P1 证据 | `src/packages/apps/codriver/tests/launcher/`（4 文件 / 30 用例），逐 REQ 映射见 `TRACEABILITY-LAUNCH.md` §2 |
| 生成方式 | 脚本解析 launcher.ts 的 JSDoc `@req` + REQ-LAUNCH.md 的 REQ 块 + TRACEABILITY-LAUNCH.md §2 行，机器生成（§7 可复跑） |
| 规则 | 每个 REQ ≥1 个接口声明；每个导出声明/方法有 `@req`；方法有 `@pure 或 @stateful`；数值有 `@units`；P3 计划 ID 沿用 `TBD-LAUNCH-*`；跨文件类型只 re-export 权威（protocol） |
| 配套 | `launcher.ts`、`REQ-LAUNCH.md`、`TRACEABILITY-LAUNCH.md`、`platform.ts`、`INTERFACE-MAP-PLAT.md`、`INTERFACE-MAP-PROTOCOL.md` |

## 0. 阅读指南与规范化摘要

### 0.1 结构

§1 覆盖摘要 → §2 接口声明清单（129 个）→ §3 REQ↔接口↔P1↔P3 全量矩阵（86 行）→ §4 结论与缺口 → §5 关键契约与待定决策 → §6 Go 翻译约定 → §7 维护方式 → **§8 P2-gate 记录（protocol re-export / C4/C5/C2 前后 + task-108 GO）**。

### 0.2 命名与权威决定（P2-W2n + P2-gate）

| 决定 | 旧/本地声明 | 权威来源（P2-gate 后） | 说明 |
|---|---|---|---|
| 语言中立 HTTP 传输 | `HttpMethod`、`InternalHttp*` 5 个本地声明 | **protocol.HttpMethod / HttpRequest / HttpResponse / HttpHandler / HttpListener / HttpServer** | 5 个 `InternalHttp*` 保留为 deprecated 别名（= protocol 类型），P3 清理；消除 launcher+protocol 同名 |
| 出站 HTTP | `HttpFetchResponse/HttpFetchOptions/HttpFetcher/ByteStream` 本地声明 | **protocol 同名 re-export** | 平台无关 wire 视图统一；launcher 保留下载进度/错误模型 |
| header 读取视图 | `HttpHeaders`（get 视图） | **`HttpHeadersView`（protocol）** | 改名并 re-export；`HttpHeaders`（Record 视图）仅 protocol 权威 |
| setup 方法子集 | — | 本地 `SetupMethod = 'GET'\|'POST'` | handler 实际只接受 GET/POST；protocol.HttpMethod 为全量方法集 |
| Setup 响应类型 | `Setup*Response extends InternalHttpResponse` | extends **protocol.HttpResponse**（经别名） | status 字面量（200/400）保留、tsc OK；EmptyOkResponse 保留说明与 protocol.EmptyJsonResponse 区别 |
| 基础类型 | 本地 EpochMillis/Millis/Fraction/Nullable/Uint8Array | libs `Bytes/Milliseconds/Nullable` + platform `Clock/EpochMilliseconds/Fraction/MapBuildPhaseLabel/Percent/Path` | 本文件不重复声明 |
| 坐标 | — | **@coords N/A** | 本域无坐标类型 |

### 0.3 setup 端点与 BUG-LAUNCH-001 修正契约（保留）

规范名：`GET /setup/status`、`POST /setup/open-logs`。`SetupHandlers.pickGameDir` 与 `SetupCorrectedSemantics` 定义修正契约：非法 JSON → `400 {"ok":false,"error":"invalid-json"}`；内部异常 → `500 {"ok":false,"error":"internal"}`；请求体上限 64KiB（413）；禁止 panic/挂起。P5 按修复后验收。

### 0.4 P1 证据口径

P1 launcher 测试把 `./platform` 与 `node:child_process` 作为外部边界 mock，真实 setup HTTP server + 状态轮询驱动；1800ms 交接等待由测试侧定时器替换。**P1 列直接引用 `TRACEABILITY-LAUNCH.md§2`**。

## 1. 覆盖摘要

> REQ-LAUNCH 86 条：**interface-gate C4 = 86/86 = 100%**；C5 方法/数值标注 0 缺口；launcher+protocol 同名 6→0。

| REQ 组 | REQ 数 | 已映射 | 承载声明数 |
|---|---|---|---|
| REQ-LAUNCH-FLOW | 7 | 7 | 18 |
| REQ-LAUNCH-HOME | 3 | 3 | 4 |
| REQ-LAUNCH-STATE | 4 | 4 | 12 |
| REQ-LAUNCH-SETUP | 7 | 7 | 24 |
| REQ-LAUNCH-PAGE | 5 | 5 | 7 |
| REQ-LAUNCH-GAME | 5 | 5 | 10 |
| REQ-LAUNCH-PLUGIN | 9 | 9 | 10 |
| REQ-LAUNCH-MAP | 12 | 12 | 25 |
| REQ-LAUNCH-ERR | 9 | 9 | 14 |
| REQ-LAUNCH-VOICE | 4 | 4 | 14 |
| REQ-LAUNCH-SERVER | 5 | 5 | 17 |
| REQ-LAUNCH-CLI | 4 | 4 | 1 |
| REQ-LAUNCH-GO | 12 | 12 | 9 |

## 2. 接口声明清单（129 个）

| # | 声明 | 类型 | 源码行 | Go 名 | 覆盖 REQ | 跨域 REQ 引用 |
|---|---|---|---|---|---|---|
| 1 | AppVersion | type | 104 | AppVersion | REQ-LAUNCH-FLOW-001、REQ-LAUNCH-GO-011 | — |
| 2 | LauncherCallback | type | 107 | LauncherCallback | REQ-LAUNCH-STATE-003 | — |
| 3 | LauncherVoidCallback | type | 110 | LauncherVoidCallback | REQ-LAUNCH-STATE-003 | — |
| 4 | LauncherUnsubscribe | type | 113 | LauncherUnsubscribe | REQ-LAUNCH-STATE-003 | — |
| 5 | LauncherConfig | interface | 116 | LauncherConfig | REQ-LAUNCH-FLOW-001、REQ-LAUNCH-GO-001、REQ-LAUNCH-GO-009、REQ-LAUNCH-FLOW-003、REQ-LAUNCH-FLOW-002、REQ-LAUNCH-PLUGIN-001、REQ-LAUNCH-GAME-004、REQ-LAUNCH-MAP-012 | 1 条 |
| 6 | DEFAULT_PORT | const | 140 | DefaultPort | REQ-LAUNCH-FLOW-002 | — |
| 7 | LauncherConfigLoader | interface | 143 | LoadConfig | REQ-LAUNCH-FLOW-002、REQ-LAUNCH-FLOW-001、REQ-LAUNCH-FLOW-003 | — |
| 8 | Delay | interface | 153 | Delay | REQ-LAUNCH-SERVER-001 | — |
| 9 | LauncherExit | interface | 159 | Exit | REQ-LAUNCH-SERVER-004、REQ-LAUNCH-SERVER-005、REQ-LAUNCH-GO-008 | — |
| 10 | StdoutWriter | interface | 165 | Stdout | REQ-LAUNCH-HOME-002 | — |
| 11 | LauncherPorts | interface | 171 | LauncherPorts | REQ-LAUNCH-FLOW-004、REQ-LAUNCH-STATE-001、REQ-LAUNCH-STATE-002、REQ-LAUNCH-STATE-003、REQ-LAUNCH-STATE-004 | — |
| 12 | StepId | type | 195 | StepID | REQ-LAUNCH-STATE-001 | — |
| 13 | StepState | type | 198 | StepState | REQ-LAUNCH-STATE-002 | — |
| 14 | StepDefinition | interface | 201 | StepDefinition | REQ-LAUNCH-STATE-001 | — |
| 15 | STEP_DEFINITIONS | const | 207 | StepDefinitions | REQ-LAUNCH-STATE-001 | — |
| 16 | StepStatus | interface | 210 | StepStatus | REQ-LAUNCH-STATE-001、REQ-LAUNCH-STATE-002 | — |
| 17 | LauncherStatusJson | interface | 231 | LauncherStatus | REQ-LAUNCH-STATE-003、REQ-LAUNCH-STATE-004 | — |
| 18 | StatusSource | interface | 245 | StatusSource | REQ-LAUNCH-STATE-003、REQ-LAUNCH-STATE-004 | — |
| 19 | StepUpdate | interface | 261 | StepUpdate | REQ-LAUNCH-STATE-002、REQ-LAUNCH-FLOW-001、REQ-LAUNCH-FLOW-002、REQ-LAUNCH-FLOW-003、REQ-LAUNCH-FLOW-004、REQ-LAUNCH-FLOW-005、REQ-LAUNCH-FLOW-006、REQ-LAUNCH-FLOW-007 | — |
| 20 | LauncherOutcome | type | 275 | LauncherOutcome | REQ-LAUNCH-FLOW-005、REQ-LAUNCH-ERR-008 | — |
| 21 | LauncherErrorCode | type | 282 | LauncherErrorCode | REQ-LAUNCH-ERR-008、REQ-LAUNCH-GAME-002、REQ-LAUNCH-SERVER-002、REQ-LAUNCH-ERR-007 | — |
| 22 | LauncherError | interface | 295 | LauncherError | REQ-LAUNCH-ERR-008 | — |
| 23 | Launcher | interface | 302 | Launcher | REQ-LAUNCH-FLOW-004、REQ-LAUNCH-FLOW-005、REQ-LAUNCH-FLOW-006 | — |
| 24 | LauncherFlow | interface | 318 | LauncherFlow | REQ-LAUNCH-FLOW-004 | — |
| 25 | LauncherContext | interface | 324 | LauncherContext | REQ-LAUNCH-FLOW-004、REQ-LAUNCH-HOME-001、REQ-LAUNCH-GAME-004 | — |
| 26 | ConnectProbe | interface | 342 | ConnectProbe | REQ-LAUNCH-FLOW-005、REQ-LAUNCH-GO-007 | — |
| 27 | ConnectProbeOptions | interface | 348 | ConnectProbeOptions | REQ-LAUNCH-FLOW-005 | — |
| 28 | GameStep | interface | 356 | GameStep | REQ-LAUNCH-GAME-001、REQ-LAUNCH-GAME-002、REQ-LAUNCH-GAME-003、REQ-LAUNCH-GAME-004、REQ-LAUNCH-GAME-005 | — |
| 29 | GameStepResult | interface | 367 | GameStepResult | REQ-LAUNCH-GAME-003、REQ-LAUNCH-GAME-005 | — |
| 30 | PluginStep | interface | 379 | PluginStep | REQ-LAUNCH-PLUGIN-001、REQ-LAUNCH-PLUGIN-002、REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005、REQ-LAUNCH-PLUGIN-006、REQ-LAUNCH-PLUGIN-007、REQ-LAUNCH-PLUGIN-008、REQ-LAUNCH-PLUGIN-009 | — |
| 31 | PluginStepResult | interface | 385 | PluginStepResult | REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005、REQ-LAUNCH-PLUGIN-006、REQ-LAUNCH-PLUGIN-007、REQ-LAUNCH-PLUGIN-008、REQ-LAUNCH-PLUGIN-009 | — |
| 32 | MapStep | interface | 395 | MapStep | REQ-LAUNCH-MAP-012 | — |
| 33 | MapStepResult | interface | 401 | MapStepResult | REQ-LAUNCH-MAP-012 | — |
| 34 | VoiceStep | interface | 407 | VoiceStep | REQ-LAUNCH-VOICE-001、REQ-LAUNCH-VOICE-002、REQ-LAUNCH-VOICE-003、REQ-LAUNCH-VOICE-004 | — |
| 35 | VoiceStepResult | interface | 413 | VoiceStepResult | REQ-LAUNCH-VOICE-001、REQ-LAUNCH-VOICE-002、REQ-LAUNCH-VOICE-003、REQ-LAUNCH-VOICE-004 | — |
| 36 | ServerStep | interface | 419 | ServerStep | REQ-LAUNCH-SERVER-001、REQ-LAUNCH-SERVER-002、REQ-LAUNCH-SERVER-003、REQ-LAUNCH-SERVER-004、REQ-LAUNCH-SERVER-005 | — |
| 37 | LauncherFactory | interface | 434 | LauncherFactory | REQ-LAUNCH-FLOW-004、REQ-LAUNCH-GO-012 | — |
| 38 | createLauncher | function | 440 | NewLauncher | REQ-LAUNCH-FLOW-004 | — |
| 39 | SetupMethod | type | 453 | SetupMethod | REQ-LAUNCH-SETUP-002 | — |
| 40 | InternalHttpRequest | type | 456 | InternalHTTPRequest | REQ-LAUNCH-SETUP-002 | — |
| 41 | InternalHttpResponse | type | 459 | InternalHTTPResponse | REQ-LAUNCH-SETUP-002 | — |
| 42 | InternalHttpHandler | type | 462 | InternalHTTPHandler | REQ-LAUNCH-SETUP-002 | — |
| 43 | InternalHttpListener | type | 465 | InternalHTTPListener | REQ-LAUNCH-SETUP-001 | — |
| 44 | InternalHttpServer | type | 468 | InternalHTTPServer | REQ-LAUNCH-SETUP-001 | — |
| 45 | SETUP_LISTEN_HOST | const | 484 | SetupListenHost | REQ-LAUNCH-SETUP-001 | — |
| 46 | SetupPaths | interface | 487 | SetupPaths | REQ-LAUNCH-SETUP-002、REQ-LAUNCH-SETUP-003、REQ-LAUNCH-SETUP-004、REQ-LAUNCH-SETUP-005 | — |
| 47 | SETUP_PATHS | const | 503 | SetupPathTable | REQ-LAUNCH-SETUP-002 | — |
| 48 | SetupStatusResponse | interface | 506 | SetupStatusResponse | REQ-LAUNCH-SETUP-002 | — |
| 49 | PickGameDirRequest | interface | 517 | PickGameDirRequest | REQ-LAUNCH-SETUP-003 | — |
| 50 | PickGameDirOkResponse | interface | 523 | PickGameDirOk | REQ-LAUNCH-SETUP-003 | — |
| 51 | PickGameDirErrorResponse | interface | 537 | PickGameDirError | REQ-LAUNCH-SETUP-003 | — |
| 52 | EmptyOkResponse | interface | 545 | EmptyOkResponse | REQ-LAUNCH-SETUP-004 | — |
| 53 | IconResponse | interface | 552 | IconResponse | REQ-LAUNCH-SETUP-002 | — |
| 54 | PageResponse | interface | 560 | PageResponse | REQ-LAUNCH-SETUP-002 | — |
| 55 | SetupHandlers | interface | 578 | SetupHandlers | REQ-LAUNCH-SETUP-002、REQ-LAUNCH-SETUP-003、REQ-LAUNCH-SETUP-004、REQ-LAUNCH-SETUP-005、REQ-LAUNCH-SETUP-006 | — |
| 56 | SetupServer | interface | 602 | SetupServer | REQ-LAUNCH-SETUP-007、REQ-LAUNCH-SETUP-001、REQ-LAUNCH-SERVER-001 | — |
| 57 | SetupServerConfig | interface | 612 | SetupServerConfig | REQ-LAUNCH-SETUP-001 | — |
| 58 | SetupServerFactory | interface | 619 | SetupServerFactory | REQ-LAUNCH-SETUP-001 | — |
| 59 | SetupCorrectedSemantics | interface | 635 | SetupCorrectedSemantics | REQ-LAUNCH-SETUP-003、REQ-LAUNCH-PAGE-001、REQ-LAUNCH-PAGE-002、REQ-LAUNCH-PAGE-003、REQ-LAUNCH-PAGE-004、REQ-LAUNCH-PAGE-005 | — |
| 60 | SetupPageProtocol | interface | 648 | SetupPageProtocol | REQ-LAUNCH-PAGE-001、REQ-LAUNCH-PAGE-004 | — |
| 61 | SETUP_PAGE_PROTOCOL | const | 662 | SETUP_PAGE_PROTOCOL | REQ-LAUNCH-PAGE-001、REQ-LAUNCH-PAGE-002、REQ-LAUNCH-PAGE-003、REQ-LAUNCH-PAGE-004、REQ-LAUNCH-PAGE-005 | — |
| 62 | SetupPageRenderModel | interface | 665 | SetupPageRenderModel | REQ-LAUNCH-PAGE-002 | — |
| 63 | SetupPageStepModel | interface | 675 | SetupPageStepModel | REQ-LAUNCH-PAGE-002 | — |
| 64 | SetupPageActions | interface | 685 | SetupPageActions | REQ-LAUNCH-PAGE-003 | — |
| 65 | PickGameDirResponseKind | type | 695 | PickGameDirResponseKind | REQ-LAUNCH-SETUP-003 | — |
| 66 | SetupPageController | interface | 705 | SetupPageController | REQ-LAUNCH-PAGE-001、REQ-LAUNCH-PAGE-002、REQ-LAUNCH-PAGE-003、REQ-LAUNCH-PAGE-004、REQ-LAUNCH-PAGE-005、REQ-LAUNCH-GAME-001、REQ-LAUNCH-GAME-002、REQ-LAUNCH-GAME-003、REQ-LAUNCH-GAME-004、REQ-LAUNCH-GAME-005 | — |
| 67 | LauncherSettings | interface | 717 | LauncherSettings | REQ-LAUNCH-GAME-001 | — |
| 68 | LauncherSettingsStore | interface | 723 | LauncherSettingsStore | REQ-LAUNCH-GAME-001、REQ-LAUNCH-SETUP-003 | — |
| 69 | GameDirSignal | interface | 737 | GameDirSignal | REQ-LAUNCH-GAME-003 | — |
| 70 | RetrySignal | interface | 749 | RetrySignal | REQ-LAUNCH-SETUP-004、REQ-LAUNCH-MAP-012 | — |
| 71 | RetryPolicy | interface | 757 | RetryPolicy | REQ-LAUNCH-MAP-012、REQ-LAUNCH-PLUGIN-001、REQ-LAUNCH-PLUGIN-002、REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005、REQ-LAUNCH-PLUGIN-006、REQ-LAUNCH-PLUGIN-007、REQ-LAUNCH-PLUGIN-008、REQ-LAUNCH-PLUGIN-009 | — |
| 72 | PluginMessageCatalog | interface | 771 | PluginMessageCatalog | REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005、REQ-LAUNCH-PLUGIN-006、REQ-LAUNCH-PLUGIN-002 | — |
| 73 | PluginDetailSuffixes | interface | 796 | PluginDetailSuffixes | REQ-LAUNCH-PLUGIN-008 | — |
| 74 | PLUGIN_MESSAGES | const | 804 | PLUGIN_MESSAGES | REQ-LAUNCH-PLUGIN-003 | — |
| 75 | PLUGIN_DETAIL_SUFFIXES | const | 806 | PLUGIN_DETAIL_SUFFIXES | REQ-LAUNCH-PLUGIN-008 | — |
| 76 | PluginStepOrchestrator | interface | 824 | PluginStepOrchestrator | REQ-LAUNCH-PLUGIN-001、REQ-LAUNCH-PLUGIN-002、REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005、REQ-LAUNCH-PLUGIN-006、REQ-LAUNCH-PLUGIN-007、REQ-LAUNCH-PLUGIN-008、REQ-LAUNCH-PLUGIN-009、REQ-LAUNCH-ERR-009、REQ-LAUNCH-MAP-001、REQ-LAUNCH-MAP-002、REQ-LAUNCH-MAP-003、REQ-LAUNCH-MAP-004、REQ-LAUNCH-MAP-005、REQ-LAUNCH-MAP-006、REQ-LAUNCH-MAP-007、REQ-LAUNCH-MAP-008、REQ-LAUNCH-MAP-009、REQ-LAUNCH-MAP-010、REQ-LAUNCH-MAP-011、REQ-LAUNCH-MAP-012、REQ-LAUNCH-ERR-001、REQ-LAUNCH-ERR-002、REQ-LAUNCH-ERR-003、REQ-LAUNCH-ERR-004、REQ-LAUNCH-ERR-005、REQ-LAUNCH-ERR-006 | — |
| 77 | GameFingerprint | type | 835 | GameFingerprint | REQ-LAUNCH-MAP-001 | — |
| 78 | MapPhaseSpec | interface | 846 | MapPhaseSpec | REQ-LAUNCH-MAP-006 | — |
| 79 | MAP_PHASES | const | 859 | MAP_PHASES | REQ-LAUNCH-MAP-006 | — |
| 80 | MAP_SHARE_TOTAL | const | 862 | MAP_SHARE_TOTAL | REQ-LAUNCH-MAP-006 | — |
| 81 | MapBuildContext | interface | 865 | MapBuildContext | REQ-LAUNCH-MAP-004、REQ-LAUNCH-MAP-005 | — |
| 82 | LaunchBuildProgress | interface | 873 | LaunchBuildProgress | REQ-LAUNCH-MAP-008 | — |
| 83 | LaunchBuildResult | interface | 884 | LaunchBuildResult | REQ-LAUNCH-MAP-003、REQ-LAUNCH-MAP-010 | — |
| 84 | MapFailureKind | type | 891 | MapFailureKind | REQ-LAUNCH-ERR-002 | — |
| 85 | MapFailureExplanation | interface | 894 | MapFailureExplanation | REQ-LAUNCH-ERR-002、REQ-LAUNCH-ERR-003、REQ-LAUNCH-ERR-004、REQ-LAUNCH-ERR-005、REQ-LAUNCH-ERR-006 | — |
| 86 | MapBuildPipeline | interface | 913 | MapBuildPipeline | REQ-LAUNCH-MAP-001、REQ-LAUNCH-MAP-002、REQ-LAUNCH-MAP-003、REQ-LAUNCH-MAP-004、REQ-LAUNCH-MAP-005、REQ-LAUNCH-MAP-006、REQ-LAUNCH-MAP-007、REQ-LAUNCH-MAP-008、REQ-LAUNCH-MAP-009、REQ-LAUNCH-MAP-010、REQ-LAUNCH-MAP-011、REQ-LAUNCH-ERR-001、REQ-LAUNCH-ERR-002、REQ-LAUNCH-ERR-003、REQ-LAUNCH-ERR-004、REQ-LAUNCH-ERR-005、REQ-LAUNCH-ERR-006 | — |
| 87 | MapToolInvocation | interface | 925 | MapToolInvocation | REQ-LAUNCH-MAP-007 | — |
| 88 | MapToolResult | interface | 939 | MapToolResult | REQ-LAUNCH-MAP-007 | — |
| 89 | MapToolRunner | interface | 951 | MapToolRunner | REQ-LAUNCH-MAP-007 | — |
| 90 | MapToolError | interface | 957 | MapToolError | REQ-LAUNCH-MAP-007 | — |
| 91 | LogTailReader | interface | 966 | LogTailReader | REQ-LAUNCH-ERR-001 | — |
| 92 | FailureClassifier | interface | 972 | FailureClassifier | REQ-LAUNCH-ERR-002 | — |
| 93 | FailureReportBuilder | interface | 985 | FailureReportBuilder | REQ-LAUNCH-ERR-003、REQ-LAUNCH-ERR-004、REQ-LAUNCH-ERR-005、REQ-LAUNCH-ERR-006 | — |
| 94 | FailureReportInput | interface | 991 | FailureReportInput | REQ-LAUNCH-ERR-005 | — |
| 95 | PHASE_DISPLAY_NAMES | const | 1006 | PhaseDisplayNames | REQ-LAUNCH-ERR-003 | — |
| 96 | MapArtifacts | interface | 1009 | MapArtifacts | REQ-LAUNCH-MAP-003、REQ-LAUNCH-MAP-006、REQ-LAUNCH-MAP-009 | — |
| 97 | MAP_ARTIFACTS | const | 1021 | MAP_ARTIFACTS | REQ-LAUNCH-MAP-006 | — |
| 98 | MapBuildController | interface | 1030 | MapBuildController | REQ-LAUNCH-MAP-012、REQ-LAUNCH-VOICE-001、REQ-LAUNCH-VOICE-002、REQ-LAUNCH-VOICE-003、REQ-LAUNCH-VOICE-004 | — |
| 99 | VoiceAssetSpec | interface | 1040 | VoiceAssetSpec | REQ-LAUNCH-VOICE-002、REQ-LAUNCH-VOICE-003、REQ-LAUNCH-VOICE-001 | — |
| 100 | DEFAULT_VOICE_ASSET | const | 1058 | DEFAULT_VOICE_ASSET | REQ-LAUNCH-VOICE-002、REQ-LAUNCH-VOICE-003 | — |
| 101 | VoiceEnsureResult | interface | 1061 | VoiceEnsureResult | REQ-LAUNCH-VOICE-001、REQ-LAUNCH-VOICE-004 | — |
| 102 | DownloadProgress | interface | 1070 | DownloadProgress | REQ-LAUNCH-VOICE-002、REQ-LAUNCH-VOICE-003 | — |
| 103 | AtomicDownloader | interface | 1090 | AtomicDownloader | REQ-LAUNCH-VOICE-003 | — |
| 104 | DownloadError | interface | 1096 | DownloadError | REQ-LAUNCH-VOICE-003 | — |
| 105 | VoiceCache | interface | 1103 | VoiceCache | REQ-LAUNCH-VOICE-001 | — |
| 106 | VoiceDownloader | interface | 1117 | VoiceDownloader | REQ-LAUNCH-VOICE-001、REQ-LAUNCH-VOICE-002、REQ-LAUNCH-VOICE-003、REQ-LAUNCH-VOICE-004 | — |
| 107 | VoiceMessageCatalog | interface | 1123 | VoiceMessageCatalog | REQ-LAUNCH-VOICE-004 | — |
| 108 | VOICE_MESSAGES | const | 1131 | VOICE_MESSAGES | REQ-LAUNCH-VOICE-004 | — |
| 109 | CONTENT_LENGTH_HEADER | const | 1134 | CONTENT_LENGTH_HEADER | REQ-LAUNCH-VOICE-003 | — |
| 110 | HandoffTiming | interface | 1141 | HandoffTiming | REQ-LAUNCH-SERVER-001、REQ-LAUNCH-SERVER-003 | — |
| 111 | HANDOFF_TIMING | const | 1149 | HANDOFF_TIMING | REQ-LAUNCH-SERVER-001 | — |
| 112 | ServerEnvironment | interface | 1152 | ServerEnvironment | REQ-LAUNCH-SERVER-002 | — |
| 113 | SERVER_ENV_KEYS | const | 1163 | SERVER_ENV_KEYS | REQ-LAUNCH-SERVER-002 | — |
| 114 | ServerSpawnSpec | interface | 1166 | ServerSpawnSpec | REQ-LAUNCH-SERVER-002 | — |
| 115 | ServerHandle | interface | 1179 | ServerHandle | REQ-LAUNCH-SERVER-003、REQ-LAUNCH-SERVER-004、REQ-LAUNCH-GO-006 | — |
| 116 | ServerReadyDetector | interface | 1189 | ServerReadyDetector | REQ-LAUNCH-SERVER-003 | — |
| 117 | OutputTee | interface | 1195 | OutputTee | REQ-LAUNCH-HOME-003、REQ-LAUNCH-SERVER-003 | — |
| 118 | ServerHandoff | interface | 1214 | ServerHandoff | REQ-LAUNCH-SERVER-001、REQ-LAUNCH-SERVER-002、REQ-LAUNCH-SERVER-003、REQ-LAUNCH-SERVER-004、REQ-LAUNCH-SERVER-005、REQ-LAUNCH-GO-005 | — |
| 119 | ServerHandoffInput | interface | 1220 | ServerHandoffInput | REQ-LAUNCH-SERVER-001 | — |
| 120 | ServerLauncher | interface | 1234 | ServerLauncher | REQ-LAUNCH-SERVER-002 | — |
| 121 | ErrorReporter | interface | 1248 | ErrorReporter | REQ-LAUNCH-ERR-007、REQ-LAUNCH-ERR-008 | — |
| 122 | ProcessErrorHooks | interface | 1256 | ProcessErrorHooks | REQ-LAUNCH-ERR-007 | — |
| 123 | LauncherCLI | interface | 1271 | LauncherCLI | REQ-LAUNCH-CLI-001、REQ-LAUNCH-CLI-002、REQ-LAUNCH-CLI-003、REQ-LAUNCH-CLI-004、REQ-LAUNCH-FLOW-007、REQ-LAUNCH-GO-002 | — |
| 124 | EnvironmentContract | interface | 1277 | EnvironmentContract | REQ-LAUNCH-FLOW-002、REQ-LAUNCH-GO-003、REQ-LAUNCH-GO-004、REQ-LAUNCH-GO-010、REQ-LAUNCH-MAP-007、REQ-LAUNCH-SERVER-002 | — |
| 125 | ENVIRONMENT_CONTRACT | const | 1297 | ENVIRONMENT_CONTRACT | REQ-LAUNCH-FLOW-002 | — |
| 126 | MapStamp | interface | 1300 | MapStamp | REQ-LAUNCH-MAP-010 | — |
| 127 | MapProgress | interface | 1307 | MapProgress | REQ-LAUNCH-MAP-009 | — |
| 128 | LauncherDataContracts | interface | 1318 | DataContracts | REQ-LAUNCH-HOME-001、REQ-LAUNCH-MAP-009、REQ-LAUNCH-MAP-010、REQ-LAUNCH-GAME-001、REQ-LAUNCH-PLUGIN-007 | — |
| 129 | LauncherAssembler | interface | 1335 | LauncherAssembler | REQ-LAUNCH-FLOW-004 | — |

## 3. REQ ↔ 接口 ↔ P1 ↔ P3 全量矩阵（86 条）

| REQ | 接口声明（Go 名） | P1-WP6 测试映射 | P3 计划 | 状态 |
|---|---|---|---|---|
| REQ-LAUNCH-FLOW-001 | AppVersion(Go:AppVersion)；LauncherConfig(Go:LauncherConfig)；LauncherConfigLoader(Go:LoadConfig)；StepUpdate(Go:StepUpdate) | 所有 setup 状态用例断言 `version `= `'1.0.4'` | TBD-LAUNCH-FLOW-001 | ✅ |
| REQ-LAUNCH-FLOW-002 | LauncherConfig(Go:LauncherConfig)；DEFAULT_PORT(Go:DefaultPort)；LauncherConfigLoader(Go:LoadConfig)；StepUpdate(Go:StepUpdate)；EnvironmentContract(Go:EnvironmentContract)；ENVIRONMENT_CONTRACT(Go:ENVIRONMENT_CONTRACT) | `launcher-flow.test.ts › defaults to port 8080 when CODRIVER_PORT is not set`、其余用例使用随机端口经环境变量注入 | TBD-LAUNCH-FLOW-002 | ✅ |
| REQ-LAUNCH-FLOW-003 | LauncherConfig(Go:LauncherConfig)；LauncherConfigLoader(Go:LoadConfig)；StepUpdate(Go:StepUpdate) | 起 server 与工具子进程的 spawn 参数断言（含 --max-old-space-size=12288） | TBD-LAUNCH-FLOW-003 | ✅ |
| REQ-LAUNCH-FLOW-004 | LauncherPorts(Go:LauncherPorts)；StepUpdate(Go:StepUpdate)；Launcher(Go:Launcher)；LauncherFlow(Go:LauncherFlow)；LauncherContext(Go:LauncherContext)；LauncherFactory(Go:LauncherFactory)；createLauncher(Go:NewLauncher)；LauncherAssembler(Go:LauncherAssembler) | `launcher-flow.test.ts › runs the five steps, serves the setup page and hands over to the server`、`uses an up-to-date map...`、`resumes a map build where it stopped` | TBD-LAUNCH-FLOW-004 | ✅ |
| REQ-LAUNCH-FLOW-005 | StepUpdate(Go:StepUpdate)；LauncherOutcome(Go:LauncherOutcome)；Launcher(Go:Launcher)；ConnectProbe(Go:ConnectProbe)；ConnectProbeOptions(Go:ConnectProbeOptions) | `launcher-flow.test.ts › opens the connect page when Co-Driver is already running`（200 时会打开 /connect 且只发一次 /api/connect）、`reports a setup-page port conflict...`（500 时继续启动） | TBD-LAUNCH-FLOW-005 | ✅ |
| REQ-LAUNCH-FLOW-006 | StepUpdate(Go:StepUpdate)；Launcher(Go:Launcher) | `reports a setup-page port conflict and survives an uncaught exception`、server 退出码用例（`runs the five steps...` 断言 exit 3 与 null→0） | TBD-LAUNCH-FLOW-006 | ✅ |
| REQ-LAUNCH-FLOW-007 | StepUpdate(Go:StepUpdate)；LauncherCLI(Go:LauncherCLI) | （无直接 P1 测试） | TBD-LAUNCH-FLOW-007 | ✅ |
| REQ-LAUNCH-HOME-001 | LauncherContext(Go:LauncherContext)；LauncherDataContracts(Go:DataContracts) | 所有 launcher 用例（以 os.tmpdir 作为 HOME 等价物验证目录创建与文件布局） | TBD-LAUNCH-HOME-001 | ✅ |
| REQ-LAUNCH-HOME-002 | StdoutWriter(Go:Stdout) | 以 `console.log` spy 断言 `controls check failed:...`、`ERROR ...` 等行（含时间前缀）出现 | TBD-LAUNCH-HOME-002 | ✅ |
| REQ-LAUNCH-HOME-003 | OutputTee(Go:OutputTee) | 地图/下载用例断言 map-<label>.log 写入并被失败分类读取 | TBD-LAUNCH-HOME-003 | ✅ |
| REQ-LAUNCH-STATE-001 | LauncherPorts(Go:LauncherPorts)；StepId(Go:StepID)；StepDefinition(Go:StepDefinition)；STEP_DEFINITIONS(Go:StepDefinitions)；StepStatus(Go:StepStatus) | `runs the five steps...` 断言状态 JSON 中 steps 的 id 顺序与 label 初值 | TBD-LAUNCH-STATE-001 | ✅ |
| REQ-LAUNCH-STATE-002 | LauncherPorts(Go:LauncherPorts)；StepState(Go:StepState)；StepStatus(Go:StepStatus)；StepUpdate(Go:StepUpdate) | 通过状态轮询断言各状态与 detail；日志行断言（`[game] ok ...` 等）在 P1 控制台捕获用例中覆盖 | TBD-LAUNCH-STATE-002 | ✅ |
| REQ-LAUNCH-STATE-003 | LauncherCallback(Go:LauncherCallback)；LauncherVoidCallback(Go:LauncherVoidCallback)；LauncherUnsubscribe(Go:LauncherUnsubscribe)；LauncherPorts(Go:LauncherPorts)；LauncherStatusJson(Go:LauncherStatus)；StatusSource(Go:StatusSource) | `launcher-setup.test.ts › waits for the player to pick a folder...`（needGameDir true→false）、`explains every kind of map failure and resumes on Try again`（error/reportUrl 出现与重置） | TBD-LAUNCH-STATE-003 | ✅ |
| REQ-LAUNCH-STATE-004 | LauncherPorts(Go:LauncherPorts)；LauncherStatusJson(Go:LauncherStatus)；StatusSource(Go:StatusSource) | `uses an up-to-date map...`（交接前轮询状态）、`runs the five steps...`（交接后服务关闭） | TBD-LAUNCH-STATE-004 | ✅ |
| REQ-LAUNCH-SETUP-001 | InternalHttpListener(Go:InternalHTTPListener)；InternalHttpServer(Go:InternalHTTPServer)；SETUP_LISTEN_HOST(Go:SetupListenHost)；SetupServer(Go:SetupServer)；SetupServerConfig(Go:SetupServerConfig)；SetupServerFactory(Go:SetupServerFactory) | `reports a setup-page port conflict and survives an uncaught exception`（EADDRINUSE）、所有页面对话用例（127.0.0.1 可达） | TBD-LAUNCH-SETUP-001 | ✅ |
| REQ-LAUNCH-SETUP-002 | SetupMethod(Go:SetupMethod)；InternalHttpRequest(Go:InternalHTTPRequest)；InternalHttpResponse(Go:InternalHTTPResponse)；InternalHttpHandler(Go:InternalHTTPHandler)；SetupPaths(Go:SetupPaths)；SETUP_PATHS(Go:SetupPathTable)；SetupStatusResponse(Go:SetupStatusResponse)；IconResponse(Go:IconResponse)；PageResponse(Go:PageResponse)；SetupHandlers(Go:SetupHandlers) | `launcher-flow.test.ts › runs the five steps...`（status/icon/未知路径/retry/open-logs）、`launcher-setup.test.ts › ...`（GET 落到 HTML、game-dir 400/200） | TBD-LAUNCH-SETUP-002 | ✅ |
| REQ-LAUNCH-SETUP-003 | SetupPaths(Go:SetupPaths)；PickGameDirRequest(Go:PickGameDirRequest)；PickGameDirOkResponse(Go:PickGameDirOk)；PickGameDirErrorResponse(Go:PickGameDirError)；SetupHandlers(Go:SetupHandlers)；SetupCorrectedSemantics(Go:SetupCorrectedSemantics)；PickGameDirResponseKind(Go:PickGameDirResponseKind)；LauncherSettingsStore(Go:LauncherSettingsStore) | `launcher-setup.test.ts › waits for the player to pick a folder, validates it and stores it`（空 body 400、带引号路径 200、文件写入） | TBD-LAUNCH-SETUP-003 | ✅ |
| REQ-LAUNCH-SETUP-004 | SetupPaths(Go:SetupPaths)；EmptyOkResponse(Go:EmptyOkResponse)；SetupHandlers(Go:SetupHandlers)；RetrySignal(Go:RetrySignal) | `explains every kind of map failure and resumes on Try again`（多次重试成功）、`runs the five steps...`（无失败时调用仍 200） | TBD-LAUNCH-SETUP-004 | ✅ |
| REQ-LAUNCH-SETUP-005 | SetupPaths(Go:SetupPaths)；SetupHandlers(Go:SetupHandlers) | `runs the five steps...`（openFolder 收到 logs 路径） | TBD-LAUNCH-SETUP-005 | ✅ |
| REQ-LAUNCH-SETUP-006 | SetupHandlers(Go:SetupHandlers) | `launcher-setup.test.ts › serves the page for a request without a URL (defensive req.url fallback)` | TBD-LAUNCH-SETUP-006 | ✅ |
| REQ-LAUNCH-SETUP-007 | SetupServer(Go:SetupServer) | 用例以 127.0.0.1 请求（隐含） | TBD-LAUNCH-SETUP-007 | ✅ |
| REQ-LAUNCH-PAGE-001 | SetupCorrectedSemantics(Go:SetupCorrectedSemantics)；SetupPageProtocol(Go:SetupPageProtocol)；SETUP_PAGE_PROTOCOL(Go:SETUP_PAGE_PROTOCOL)；SetupPageController(Go:SetupPageController) | （无直接 P1 测试） | TBD-LAUNCH-PAGE-001 | ✅ |
| REQ-LAUNCH-PAGE-002 | SetupCorrectedSemantics(Go:SetupCorrectedSemantics)；SETUP_PAGE_PROTOCOL(Go:SETUP_PAGE_PROTOCOL)；SetupPageRenderModel(Go:SetupPageRenderModel)；SetupPageStepModel(Go:SetupPageStepModel)；SetupPageController(Go:SetupPageController) | （无直接 P1 测试） | TBD-LAUNCH-PAGE-002 | ✅ |
| REQ-LAUNCH-PAGE-003 | SetupCorrectedSemantics(Go:SetupCorrectedSemantics)；SETUP_PAGE_PROTOCOL(Go:SETUP_PAGE_PROTOCOL)；SetupPageActions(Go:SetupPageActions)；SetupPageController(Go:SetupPageController) | （无直接 P1 测试） | TBD-LAUNCH-PAGE-003 | ✅ |
| REQ-LAUNCH-PAGE-004 | SetupCorrectedSemantics(Go:SetupCorrectedSemantics)；SetupPageProtocol(Go:SetupPageProtocol)；SETUP_PAGE_PROTOCOL(Go:SETUP_PAGE_PROTOCOL)；SetupPageController(Go:SetupPageController) | 模拟不了浏览器端（静态资产），但 P1 验证了 `/api/connect` 契约与交接时序 | TBD-LAUNCH-PAGE-004 | ✅ |
| REQ-LAUNCH-PAGE-005 | SetupCorrectedSemantics(Go:SetupCorrectedSemantics)；SETUP_PAGE_PROTOCOL(Go:SETUP_PAGE_PROTOCOL)；SetupPageController(Go:SetupPageController) | 断言 reportUrl 格式（`explains every kind of map failure...` 通过状态读取） | TBD-LAUNCH-PAGE-005 | ✅ |
| REQ-LAUNCH-GAME-001 | GameStep(Go:GameStep)；SetupPageController(Go:SetupPageController)；LauncherSettings(Go:LauncherSettings)；LauncherSettingsStore(Go:LauncherSettingsStore)；LauncherDataContracts(Go:DataContracts) | `launcher-flow.test.ts › uses an up-to-date map...`（预置 launcher.json 并断言 findGameDir 收到该值）、其余用例（文件不存在 → undefined） | TBD-LAUNCH-GAME-001 | ✅ |
| REQ-LAUNCH-GAME-002 | LauncherErrorCode(Go:LauncherErrorCode)；GameStep(Go:GameStep)；SetupPageController(Go:SetupPageController) | `launcher-setup.test.ts › waits for the player...`（findGameDir 收到 undefined + 日志函数） | TBD-LAUNCH-GAME-002 | ✅ |
| REQ-LAUNCH-GAME-003 | GameStep(Go:GameStep)；GameStepResult(Go:GameStepResult)；SetupPageController(Go:SetupPageController)；GameDirSignal(Go:GameDirSignal) | `launcher-setup.test.ts › waits for the player to pick a folder, validates it and stores it`（needGameDir true → POST 无效 400 仍等待 → 有效 200 唤醒并继续） | TBD-LAUNCH-GAME-003 | ✅ |
| REQ-LAUNCH-GAME-004 | LauncherConfig(Go:LauncherConfig)；LauncherContext(Go:LauncherContext)；GameStep(Go:GameStep)；SetupPageController(Go:SetupPageController) | `launcher-flow.test.ts › resumes a map build where it stopped`（CODRIVER_GAME_DOCS 透传 server env）、`runs the five steps...`（未设置 → defaultGameDocs 值） | TBD-LAUNCH-GAME-004 | ✅ |
| REQ-LAUNCH-GAME-005 | GameStep(Go:GameStep)；GameStepResult(Go:GameStepResult)；SetupPageController(Go:SetupPageController) | 所有成功流程用例（状态 detail = 目录） | TBD-LAUNCH-GAME-005 | ✅ |
| REQ-LAUNCH-PLUGIN-001 | LauncherConfig(Go:LauncherConfig)；PluginStep(Go:PluginStep)；RetryPolicy(Go:RetryPolicy)；PluginStepOrchestrator(Go:PluginStepOrchestrator) | 所有 `launcher-flow.test.ts` / `launcher-map-voice.test.ts` 用例（skip 状态） | TBD-LAUNCH-PLUGIN-001 | ✅ |
| REQ-LAUNCH-PLUGIN-002 | PluginStep(Go:PluginStep)；RetryPolicy(Go:RetryPolicy)；PluginMessageCatalog(Go:PluginMessageCatalog)；PluginStepOrchestrator(Go:PluginStepOrchestrator) | `launcher-plugin.test.ts › keeps an up-to-date plugin and warns that the game is running`（hash 一致 → Already installed，finalize 未调用） | TBD-LAUNCH-PLUGIN-002 | ✅ |
| REQ-LAUNCH-PLUGIN-003 | PluginStep(Go:PluginStep)；PluginStepResult(Go:PluginStepResult)；RetryPolicy(Go:RetryPolicy)；PluginMessageCatalog(Go:PluginMessageCatalog)；PLUGIN_MESSAGES(Go:PLUGIN_MESSAGES)；PluginStepOrchestrator(Go:PluginStepOrchestrator) | `copies the plugin and enables the dashboard buttons in every profile`（macOS 文案 + 文件复制 + finalize 调用 + plugin-paths）、`installs a fresh plugin on Windows with the Windows wording` | TBD-LAUNCH-PLUGIN-003 | ✅ |
| REQ-LAUNCH-PLUGIN-004 | PluginStep(Go:PluginStep)；PluginStepResult(Go:PluginStepResult)；RetryPolicy(Go:RetryPolicy)；PluginMessageCatalog(Go:PluginMessageCatalog)；PluginStepOrchestrator(Go:PluginStepOrchestrator) | `warns when the plugin file is busy because the game is running` | TBD-LAUNCH-PLUGIN-004 | ✅ |
| REQ-LAUNCH-PLUGIN-005 | PluginStep(Go:PluginStep)；PluginStepResult(Go:PluginStepResult)；RetryPolicy(Go:RetryPolicy)；PluginMessageCatalog(Go:PluginMessageCatalog)；PluginStepOrchestrator(Go:PluginStepOrchestrator) | `installs through an elevated PowerShell copy on Windows`（UAC 成功 + CRLF 路径记录）、`gives manual copy instructions when the elevated copy is declined`（UAC 失败 → Windows 文案含路径）、`explains a macOS permission failure and still patches the profiles`（macOS 文案） | TBD-LAUNCH-PLUGIN-005 | ✅ |
| REQ-LAUNCH-PLUGIN-006 | PluginStep(Go:PluginStep)；PluginStepResult(Go:PluginStepResult)；RetryPolicy(Go:RetryPolicy)；PluginMessageCatalog(Go:PluginMessageCatalog)；PluginStepOrchestrator(Go:PluginStepOrchestrator) | `reports an unexpected copy error with its message` | TBD-LAUNCH-PLUGIN-006 | ✅ |
| REQ-LAUNCH-PLUGIN-007 | PluginStep(Go:PluginStep)；PluginStepResult(Go:PluginStepResult)；RetryPolicy(Go:RetryPolicy)；PluginStepOrchestrator(Go:PluginStepOrchestrator)；LauncherDataContracts(Go:DataContracts) | `copies the plugin and enables...`（首次写入，LF）、`installs a fresh plugin on Windows...`（CRLF）、`keeps an up-to-date plugin...`（大小写不敏感去重，不重写） | TBD-LAUNCH-PLUGIN-007 | ✅ |
| REQ-LAUNCH-PLUGIN-008 | PluginStep(Go:PluginStep)；PluginStepResult(Go:PluginStepResult)；RetryPolicy(Go:RetryPolicy)；PluginDetailSuffixes(Go:PluginDetailSuffixes)；PLUGIN_DETAIL_SUFFIXES(Go:PLUGIN_DETAIL_SUFFIXES)；PluginStepOrchestrator(Go:PluginStepOrchestrator) | `copies the plugin and enables...`（fixed=3、2 profiles → 复数 s）、`keeps an up-to-date plugin and warns...`（skipped + ok → 关闭游戏提示）、`explains a macOS permission failure and still patches the profiles`（fail + fixed=1 → 单数 profile）、`logs a broken controls check instead of failing the start` | TBD-LAUNCH-PLUGIN-008 | ✅ |
| REQ-LAUNCH-PLUGIN-009 | PluginStep(Go:PluginStep)；PluginStepResult(Go:PluginStepResult)；RetryPolicy(Go:RetryPolicy)；PluginStepOrchestrator(Go:PluginStepOrchestrator) | `logs a broken controls check instead of failing the start`（随后仍完成 server 启动） | TBD-LAUNCH-PLUGIN-009 | ✅ |
| REQ-LAUNCH-MAP-001 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；GameFingerprint(Go:GameFingerprint)；MapBuildPipeline(Go:MapBuildPipeline) | 所有地图构建用例（fixtures 复算同指纹）、`rebuilds when the stamp and progress belong to a different game version` | TBD-LAUNCH-MAP-001 | ✅ |
| REQ-LAUNCH-MAP-002 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapBuildPipeline(Go:MapBuildPipeline) | `runs the five steps...`（无 stamp → 构建）、`uses an up-to-date map...`（stamp 命中 → 跳过） | TBD-LAUNCH-MAP-002 | ✅ |
| REQ-LAUNCH-MAP-003 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；LaunchBuildResult(Go:LaunchBuildResult)；MapBuildPipeline(Go:MapBuildPipeline)；MapArtifacts(Go:MapArtifacts) | `uses an up-to-date map and an already downloaded voice without rebuilding`（零工具 spawn）、`rebuilds when the map files are incomplete or the progress file is corrupt`（缺 geojson → 重建） | TBD-LAUNCH-MAP-003 | ✅ |
| REQ-LAUNCH-MAP-004 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapBuildContext(Go:MapBuildContext)；MapBuildPipeline(Go:MapBuildPipeline) | `resumes a map build where it stopped`（finished=['parse','graph'] 只跑 map/icons）、`rebuilds when the stamp and progress belong to a different game version` | TBD-LAUNCH-MAP-004 | ✅ |
| REQ-LAUNCH-MAP-005 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapBuildContext(Go:MapBuildContext)；MapBuildPipeline(Go:MapBuildPipeline) | 首次构建用例（目录由构建创建）、续建用例（保留既有产物） | TBD-LAUNCH-MAP-005 | ✅ |
| REQ-LAUNCH-MAP-006 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapPhaseSpec(Go:MapPhaseSpec)；MAP_PHASES(Go:MAP_PHASES)；MAP_SHARE_TOTAL(Go:MAP_SHARE_TOTAL)；MapBuildPipeline(Go:MapBuildPipeline)；MapArtifacts(Go:MapArtifacts)；MAP_ARTIFACTS(Go:MAP_ARTIFACTS) | `runs the five steps...`（4 次 spawn 的 script 顺序与参数）、`rebuilds when the map files are incomplete...`（工具序列表）、`resumes...`（只跑后两阶段） | TBD-LAUNCH-MAP-006 | ✅ |
| REQ-LAUNCH-MAP-007 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapBuildPipeline(Go:MapBuildPipeline)；MapToolInvocation(Go:MapToolInvocation)；MapToolResult(Go:MapToolResult)；MapToolRunner(Go:MapToolRunner)；MapToolError(Go:MapToolError)；EnvironmentContract(Go:EnvironmentContract) | 地图构建用例（spawn 参数/env、日志落盘被 explainFailure 读取）、失败用例（reject 属性 label/code/logFile） | TBD-LAUNCH-MAP-007 | ✅ |
| REQ-LAUNCH-MAP-008 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；LaunchBuildProgress(Go:LaunchBuildProgress)；MapBuildPipeline(Go:MapBuildPipeline) | `runs the five steps...`（注入 `10%`、`250%` 与无百分比行并轮询状态；250% 被截断到 100%） | TBD-LAUNCH-MAP-008 | ✅ |
| REQ-LAUNCH-MAP-009 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapBuildPipeline(Go:MapBuildPipeline)；MapArtifacts(Go:MapArtifacts)；MapProgress(Go:MapProgress)；LauncherDataContracts(Go:DataContracts) | `runs the five steps...`（graph 复制与 map 改名产物存在、progress 四阶段）、`resumes...`（map 阶段改名）、`rebuilds...` | TBD-LAUNCH-MAP-009 | ✅ |
| REQ-LAUNCH-MAP-010 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；LaunchBuildResult(Go:LaunchBuildResult)；MapBuildPipeline(Go:MapBuildPipeline)；MapStamp(Go:MapStamp)；LauncherDataContracts(Go:DataContracts) | `runs the five steps...`（stamp 内容、progress）、`rebuilds...`（stamp 更新） | TBD-LAUNCH-MAP-010 | ✅ |
| REQ-LAUNCH-MAP-011 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapBuildPipeline(Go:MapBuildPipeline) | `resumes a map build where it stopped`（仅 map/icons 两次 spawn） | TBD-LAUNCH-MAP-011 | ✅ |
| REQ-LAUNCH-MAP-012 | LauncherConfig(Go:LauncherConfig)；MapStep(Go:MapStep)；MapStepResult(Go:MapStepResult)；RetrySignal(Go:RetrySignal)；RetryPolicy(Go:RetryPolicy)；PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapBuildController(Go:MapBuildController) | `explains every kind of map failure and resumes on Try again`（9 次尝试/8 次重试）、`explains a map failure on Windows and retries into a successful build`、`logs a non-Error map failure through the fallback branch and recovers` | TBD-LAUNCH-MAP-012 | ✅ |
| REQ-LAUNCH-ERR-001 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapBuildPipeline(Go:MapBuildPipeline)；LogTailReader(Go:LogTailReader) | 各类地图失败（有 logFile → 分类基于 tail；无 logFile → 空 tail 走通用分支）、`logs a non-Error map failure...` | TBD-LAUNCH-ERR-001 | ✅ |
| REQ-LAUNCH-ERR-002 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapFailureKind(Go:MapFailureKind)；MapFailureExplanation(Go:MapFailureExplanation)；MapBuildPipeline(Go:MapBuildPipeline)；FailureClassifier(Go:FailureClassifier) | `explains every kind of map failure...` 覆盖全部 4 类（含 exit 134、OOM 文本、ENOSPC、EPERM、错误行、最后一行、空日志回退 err.message）、`explains a map failure on Windows...` | TBD-LAUNCH-ERR-002 | ✅ |
| REQ-LAUNCH-ERR-003 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapFailureExplanation(Go:MapFailureExplanation)；MapBuildPipeline(Go:MapBuildPipeline)；FailureReportBuilder(Go:FailureReportBuilder)；PHASE_DISPLAY_NAMES(Go:PhaseDisplayNames) | 各类失败文案断言 | TBD-LAUNCH-ERR-003 | ✅ |
| REQ-LAUNCH-ERR-004 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapFailureExplanation(Go:MapFailureExplanation)；MapBuildPipeline(Go:MapBuildPipeline)；FailureReportBuilder(Go:FailureReportBuilder) | 失败用例的报告 URL body 断言（含 DLC 数量/名字）、`neutral ending line` 用例（gameDir 被删 → DLC 读取失败路径） | TBD-LAUNCH-ERR-004 | ✅ |
| REQ-LAUNCH-ERR-005 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapFailureExplanation(Go:MapFailureExplanation)；MapBuildPipeline(Go:MapBuildPipeline)；FailureReportBuilder(Go:FailureReportBuilder)；FailureReportInput(Go:FailureReportInput) | 失败用例通过 status.reportUrl 解码断言正文关键片段（What happened / RAM / DLC / End of the log） | TBD-LAUNCH-ERR-005 | ✅ |
| REQ-LAUNCH-ERR-006 | PluginStepOrchestrator(Go:PluginStepOrchestrator)；MapFailureExplanation(Go:MapFailureExplanation)；MapBuildPipeline(Go:MapBuildPipeline)；FailureReportBuilder(Go:FailureReportBuilder) | 失败用例（reportUrl 存在且可解码） | TBD-LAUNCH-ERR-006 | ✅ |
| REQ-LAUNCH-ERR-007 | LauncherErrorCode(Go:LauncherErrorCode)；ErrorReporter(Go:ErrorReporter)；ProcessErrorHooks(Go:ProcessErrorHooks) | `reports a setup-page port conflict and survives an uncaught exception`（手工 emit uncaughtException 断言日志） | TBD-LAUNCH-ERR-007 | ✅ |
| REQ-LAUNCH-ERR-008 | LauncherOutcome(Go:LauncherOutcome)；LauncherErrorCode(Go:LauncherErrorCode)；LauncherError(Go:LauncherError)；ErrorReporter(Go:ErrorReporter) | `reports a setup-page port conflict and survives an uncaught exception`（EADDRINUSE 进入该分支） | TBD-LAUNCH-ERR-008 | ✅ |
| REQ-LAUNCH-ERR-009 | PluginStepOrchestrator(Go:PluginStepOrchestrator) | `logs a broken controls check instead of failing the start` | TBD-LAUNCH-ERR-009 | ✅ |
| REQ-LAUNCH-VOICE-001 | VoiceStep(Go:VoiceStep)；VoiceStepResult(Go:VoiceStepResult)；MapBuildController(Go:MapBuildController)；VoiceAssetSpec(Go:VoiceAssetSpec)；VoiceEnsureResult(Go:VoiceEnsureResult)；VoiceCache(Go:VoiceCache)；VoiceDownloader(Go:VoiceDownloader) | `uses an up-to-date map and an already downloaded voice...`（Amy is ready、无 fetch 下载）、`launcher-setup.test.ts` 用例 | TBD-LAUNCH-VOICE-001 | ✅ |
| REQ-LAUNCH-VOICE-002 | VoiceStep(Go:VoiceStep)；VoiceStepResult(Go:VoiceStepResult)；MapBuildController(Go:MapBuildController)；VoiceAssetSpec(Go:VoiceAssetSpec)；DEFAULT_VOICE_ASSET(Go:DEFAULT_VOICE_ASSET)；DownloadProgress(Go:DownloadProgress)；VoiceDownloader(Go:VoiceDownloader) | `downloads the voice with a progress percentage when the size is known`、`downloads the voice when the server sends no content length`、`runs the five steps...`（fetch URL 断言含 .onnx/.onnx.json） | TBD-LAUNCH-VOICE-002 | ✅ |
| REQ-LAUNCH-VOICE-003 | VoiceStep(Go:VoiceStep)；VoiceStepResult(Go:VoiceStepResult)；MapBuildController(Go:MapBuildController)；VoiceAssetSpec(Go:VoiceAssetSpec)；DEFAULT_VOICE_ASSET(Go:DEFAULT_VOICE_ASSET)；DownloadProgress(Go:DownloadProgress)；AtomicDownloader(Go:AtomicDownloader)；DownloadError(Go:DownloadError)；VoiceDownloader(Go:VoiceDownloader)；CONTENT_LENGTH_HEADER(Go:CONTENT_LENGTH_HEADER) | 5 个下载失败用例（HTTP 404、body 缺失、非 Error 抛出、写入中途 error+drain、end 关闭阶段 error）+ 2 个成功用例 | TBD-LAUNCH-VOICE-003 | ✅ |
| REQ-LAUNCH-VOICE-004 | VoiceStep(Go:VoiceStep)；VoiceStepResult(Go:VoiceStepResult)；MapBuildController(Go:MapBuildController)；VoiceEnsureResult(Go:VoiceEnsureResult)；VoiceDownloader(Go:VoiceDownloader)；VoiceMessageCatalog(Go:VoiceMessageCatalog)；VOICE_MESSAGES(Go:VOICE_MESSAGES) | 全部下载失败用例（warn detail 断言）、`runs the five steps...`（成功路径） | TBD-LAUNCH-VOICE-004 | ✅ |
| REQ-LAUNCH-SERVER-001 | Delay(Go:Delay)；ServerStep(Go:ServerStep)；SetupServer(Go:SetupServer)；HandoffTiming(Go:HandoffTiming)；HANDOFF_TIMING(Go:HANDOFF_TIMING)；ServerHandoff(Go:ServerHandoff)；ServerHandoffInput(Go:ServerHandoffInput) | `uses an up-to-date map...`（交接前轮询到状态；交接后 /setup/status 不可用）、`runs the five steps...`（1800ms 被测试缩短后服务关闭、server spawn） | TBD-LAUNCH-SERVER-001 | ✅ |
| REQ-LAUNCH-SERVER-002 | LauncherErrorCode(Go:LauncherErrorCode)；ServerStep(Go:ServerStep)；ServerEnvironment(Go:ServerEnvironment)；SERVER_ENV_KEYS(Go:SERVER_ENV_KEYS)；ServerSpawnSpec(Go:ServerSpawnSpec)；ServerHandoff(Go:ServerHandoff)；ServerLauncher(Go:ServerLauncher)；EnvironmentContract(Go:EnvironmentContract) | `runs the five steps...`（spawn 参数与 env 全断言）、`resumes...`（CODRIVER_GAME_DOCS 来自环境变量） | TBD-LAUNCH-SERVER-002 | ✅ |
| REQ-LAUNCH-SERVER-003 | ServerStep(Go:ServerStep)；HandoffTiming(Go:HandoffTiming)；ServerHandle(Go:ServerHandle)；ServerReadyDetector(Go:ServerReadyDetector)；OutputTee(Go:OutputTee)；ServerHandoff(Go:ServerHandoff) | `runs the five steps...`（`ready: open` 前后数据、状态 Running）、`uses an up-to-date map...` | TBD-LAUNCH-SERVER-003 | ✅ |
| REQ-LAUNCH-SERVER-004 | LauncherExit(Go:Exit)；ServerStep(Go:ServerStep)；ServerHandle(Go:ServerHandle)；ServerHandoff(Go:ServerHandoff) | `runs the five steps...`（分别 emit exit 3 与 exit null → process.exit(3)、process.exit(0) 调用记录） | TBD-LAUNCH-SERVER-004 | ✅ |
| REQ-LAUNCH-SERVER-005 | LauncherExit(Go:Exit)；ServerStep(Go:ServerStep)；ServerHandoff(Go:ServerHandoff) | （无直接 P1 测试） | TBD-LAUNCH-SERVER-005 | ✅ |
| REQ-LAUNCH-CLI-001 | LauncherCLI(Go:LauncherCLI) | （无直接 P1 测试） | TBD-LAUNCH-CLI-001 | ✅ |
| REQ-LAUNCH-CLI-002 | LauncherCLI(Go:LauncherCLI) | （无直接 P1 测试） | TBD-LAUNCH-CLI-002 | ✅ |
| REQ-LAUNCH-CLI-003 | LauncherCLI(Go:LauncherCLI) | （无直接 P1 测试） | TBD-LAUNCH-CLI-003 | ✅ |
| REQ-LAUNCH-CLI-004 | LauncherCLI(Go:LauncherCLI) | （无直接 P1 测试） | TBD-LAUNCH-CLI-004 | ✅ |
| REQ-LAUNCH-GO-001 | LauncherConfig(Go:LauncherConfig) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-001 | ✅ |
| REQ-LAUNCH-GO-012 | LauncherFactory(Go:LauncherFactory) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-012 | ✅ |
| REQ-LAUNCH-GO-002 | LauncherCLI(Go:LauncherCLI) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-002 | ✅ |
| REQ-LAUNCH-GO-003 | EnvironmentContract(Go:EnvironmentContract) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-003 | ✅ |
| REQ-LAUNCH-GO-004 | EnvironmentContract(Go:EnvironmentContract) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-004 | ✅ |
| REQ-LAUNCH-GO-005 | ServerHandoff(Go:ServerHandoff) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-005 | ✅ |
| REQ-LAUNCH-GO-006 | ServerHandle(Go:ServerHandle) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-006 | ✅ |
| REQ-LAUNCH-GO-007 | ConnectProbe(Go:ConnectProbe) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-007 | ✅ |
| REQ-LAUNCH-GO-008 | LauncherExit(Go:Exit) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-008 | ✅ |
| REQ-LAUNCH-GO-009 | LauncherConfig(Go:LauncherConfig) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-009 | ✅ |
| REQ-LAUNCH-GO-010 | EnvironmentContract(Go:EnvironmentContract) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-010 | ✅ |
| REQ-LAUNCH-GO-011 | AppVersion(Go:AppVersion) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-LAUNCH-GO-011 | ✅ |

## 4. 结论与已知缺口

- REQ-LAUNCH gate C4 **100%**（86/86）；C5 **0 缺口**（79/79 方法纯度、7/7 数值 @units、coords N/A）；C1 tsc PASS。
- 无 P1 直接测试的 REQ（接口已定义，P3/P5 必补）：
  | REQ | 内容 | 接口承载 | 覆盖方式 |
  |---|---|---|---|
  | FLOW-007 | 无 CLI 参数/无信号处理器（负向契约） | `LauncherCLI`、`Launcher.run` | P3 子进程黑盒；P5 信号观察 |
  | PAGE-001..005 | setup 页面轮询/渲染/跳转（静态资产） | `SetupPageProtocol`、`SetupPageRenderModel`、`SetupPageController` | P3 DOM 桩；P5 Playwright（资产已镜像到 src-next，见 P2-W3g） |
  | SERVER-005 | 无就绪超时（负向契约） | `ServerHandle.waitReady`、`ServerHandoff` | P3 断言无超时定时器 |
  | CLI-001..004 | 无参数/stdout/退出码/单实例 | `LauncherCLI`、`EnvironmentContract`、`ConnectProbe` | P3 子进程黑盒 |

## 5. 关键契约与待定决策

### 5.1 setup HTTP 端点总表（规范）

| 方法 | 路径 | 处理器 | 成功 | 失败/备注 |
|---|---|---|---|---|
| GET | `/setup/status` | `status` | 200 `LauncherStatusJson`（no-cache） | — |
| POST | `/setup/game-dir` | `pickGameDir` | 200 `{"ok":true}` | 400 `{"ok":false}` / 400 `{"ok":false,"error":"invalid-json"}` / 413 body-too-large / 500 internal |
| POST | `/setup/retry` | `retry` | 200 `{}` | 无等待者静默 |
| POST | `/setup/open-logs` | `openLogs` | 200 `{}` | 打开失败静默 |
| GET | `/icon.svg` | `icon` | 200 image/svg+xml | — |
| * | 其他 | `page` | 200 HTML | 不返回 404/405 |

### 5.2 状态 JSON、交接时序、失败分类、数据契约

- `LauncherStatusJson`：五步固定顺序；`error` 三态（''→原因→null）；`reportUrl` 初始缺失/失败有值/重试 null；`done` 恒 false（Q-LAUNCH-02）。
- `HANDOFF_TIMING.pageHandoffDelayMillis=1800` → closeAllConnections+close → spawn server → 匹配 `ready: open` → server ok；无就绪超时（SERVER-005）。
- `FailureClassifier` 优先级 memory→disk→locked→generic；`FailureReportBuilder` 输出 reason + GitHub issue URL。
- `EnvironmentContract`（读取 5 个 CODRIVER_*，注入工具/server 键）；`LauncherDataContracts`（launcher.json/stamp.json/progress.json/plugin-paths.txt/status JSON）。

### 5.3 待定决策（与 REQ-LAUNCH §16 对齐）

| # | 决策 | 接口影响 | 状态/建议 |
|---|---|---|---|
| Q-LAUNCH-01 | setup 非法 JSON 修正是否纳入需求 | `SetupCorrectedSemantics` | 采纳（ADR-003，P5 登记为有意差异） |
| Q-LAUNCH-02 | `done` 语义 | `LauncherStatusJson.done` | 删除或交接时置真；P2 定 |
| Q-LAUNCH-03 | 单槽回调并发 | `GameDirSignal/RetrySignal` | Go 用 channel；接口保留原语义 |
| Q-LAUNCH-05 | 1800ms 是否固化 | `HANDOFF_TIMING` | 保留常量；P2 决定是否事件驱动 |
| Q-LAUNCH-07 | 单实例锁 | `LauncherCLI`（无锁事实） | Go 版加锁文件 |

## 6. Go 机械翻译约定（P4 评审清单）

1. **命名**：接口/类型结构体同名 PascalCase；方法 PascalCase（§2 “Go 名”列为权威）。
2. **HTTP 类型**：全部映射 protocol 包（`HttpMethod/HttpRequest/HttpResponse/HttpHandler/HttpListener/HttpServer/HttpFetcher/HttpFetch*/ByteStream/HttpHeadersView`）；launcher 的 `InternalHttp*` 仅 deprecated 别名，P3 删除。
3. **数据 vs 行为**：`LauncherStatusJson/StepStatus/MapStamp/MapProgress/ServerEnvironment` → struct（@json）；`Launcher/LauncherFlow/SetupServer/MapBuildPipeline/VoiceDownloader/ServerHandoff/LauncherCLI` → interface。
4. **判别联合**：`LauncherOutcome/PluginMessageKey/VoiceEnsureResult/Setup*Response 的 status 字面量` → struct+Kind/常量；protocol.HttpStatus 为状态码权威。
5. **可空/三态**：`error/reportUrl` → `*string`；`progress` → `*float64`。
6. **回调/订阅**：`StatusSource.subscribe` → cancel func；`LauncherCallback<T>` → func(T)。
7. **异步/生命周期**：`Launcher.run` → `Run() (LauncherOutcome, error)`；server 路径最终 `os.Exit(code)`（`LauncherExit` 注入）；`Delay.sleep` → time.Sleep。
8. **HTTP 服务**：`HttpServer.listen` 的 handler 内 recover→500；路由精确匹配 + 默认页（REQ-LAUNCH-SETUP-002/修正语义）。
9. **错误**：`LauncherError{code,message,cause}` → error+哨兵；`MapFailureExplanation` 是数据非 error。
10. **单位**：`Milliseconds`→int64、`Fraction/Percent`→float64（libs/protocol 权威）；`Bytes`→[]byte。

## 7. 维护方式

1. §1/§2/§3 由脚本生成（同 INTERFACE-MAP-PLAT §7）；REQ 变更时先补/改 `@req/@pure 或 @stateful/@units` 再重跑。
2. **@req 多值必须写成多个 `@req` token**（gate C4 只识别单 token；`、` 连接会被判为 extras）。
3. 跨文件类型只可 re-export protocol 权威；新增同名声明会被 gate C2 拦截（INTERFACE-INDEX §4.3）。
4. P3 起替换 `TBD-LAUNCH-*`；P4 按 §6 核对。

## 8. P2-gate 记录（task-61 + task-108，2026-12-03）

### 8.1 C4 / C5 / C2 前后数字（launcher 域）

| 检查 | 前 | 后 | 说明 |
|---|---|---|---|
| C4 @req | **77%（57/74）** missing 17 | **100%（86/86）** missing 0 | 17 个缺失全部来自 `@req` 多 ID token（`、` 分隔）；已拆成独立 `@req` token 并补 `REQ-LAUNCH-ERR-009` 等引用 |
| C5 annotations | 0 缺口（79/79 purity、7/7 units、coords N/A） | **0 缺口**（同） | 保持；re-export 未移除任何带标注成员 |
| C2 duplicates（launcher 参与） | **6 个名字**（launcher+protocol）：HttpMethod、HttpHeaders、HttpFetchResponse、ByteStream、HttpFetchOptions、HttpFetcher | **0** | 全部改为 protocol re-export / 改名 `HttpHeadersView` |
| C1 tsc --strict（14 文件） | PASS | **PASS** | protocol 类型 + status 字面量迁移验证通过 |

全局变化（同一次 gate 快照，含其他域并行修改）：C2 duplicateNames **74→66**（-8 = launcher+protocol 6 + platform+protocol 2），fileCombos **27→25**；C4 文件级 remaining failures 从 5→3（build/protocol/server；launcher/platform 已 PASS）。

### 8.2 protocol re-export / 改名（launcher.ts）

| 旧本地声明 | P2-gate 后 | 备注 |
|---|---|---|
| `export type HttpMethod = 'GET' \| 'POST'` | `export type { HttpMethod } from './protocol'` + 本地 `SetupMethod` | protocol.HttpMethod 为全量方法集；setup 用子集 |
| `export interface InternalHttpRequest` | `export type InternalHttpRequest = protocol.HttpRequest`（deprecated） | 权威 protocol；内部保留旧名 |
| `export interface InternalHttpResponse` | `export type InternalHttpResponse = protocol.HttpResponse`（deprecated） | status 类型改为 protocol.HttpStatus |
| `export type InternalHttpHandler` | `export type InternalHttpHandler = (req: protocol.HttpRequest) => Promise<protocol.HttpResponse>` | |
| `export interface InternalHttpListener` | `export type InternalHttpListener = protocol.HttpListener` | |
| `export interface InternalHttpServer` | `export type InternalHttpServer = protocol.HttpServer` | |
| `export interface HttpHeaders`（get view） | `export type { HttpHeadersView } from './protocol'` | 改名；launcher 旧名删除 |
| `HttpFetchResponse/ByteStream/HttpFetchOptions/HttpFetcher` 本地声明 | protocol 同名 re-export | 5 个同名 → 0 重复 |
| `Setup*Response extends InternalHttpResponse` | 经别名 extends protocol.HttpResponse | status 200/400 字面量保留，tsc 通过 |

声明数 134→129（-11 本地声明 + 6 个新别名/re-export 净变化）；接口功能面不变。

### 8.3 校验命令

~~~bash
cd src
node scripts/interface-gate.mjs --report-only                 # C1 PASS；launcher C4 100%、C5 0 缺口
node scripts/interface-gate.mjs --json --report-only --only=C2,C4,C5
node_modules/.bin/tsc --noEmit --strict --skipLibCheck --target ES2022 \
  --module ESNext --moduleResolution bundler \
  ../docs/refactor/05-interfaces/launcher.ts ../docs/refactor/05-interfaces/platform.ts
~~~

### 8.4 结论

launcher 域已满足 P2 接口门禁属本域部分：C4 100%、C5 0 缺口、C1 PASS，与 protocol 的重复权威（6 个名字）清零。

### 8.5 跨域残留（交接，非本文件声明）

| 名字 | 文件 | 建议动作 |
|---|---|---|
| HttpRequest/HttpResponse | plugin.ts | 按 INTERFACE-MAP-PROTOCOL §4.2 改名 PluginHttpRequest/PluginHttpResponse 或 re-export protocol |
| Handler/Unsubscribe/VoidHandler | web.ts | libs 收敛通用回调前保持；与 launcher 的 LauncherCallback 族不冲突 |
| Clock | build.ts、web.ts | platform.Clock 权威；import 或改名 |
| FileSystemPort / ProcessRunner | generator.ts、plugin.ts、map.ts | import platform 权威 |

### 8.6 task-108 @req 补齐（REQ v0.2 新增 GO-001..012）

- **C4 前后**：前 required 86 / referenced 75 / missing 12（REQ-LAUNCH-GO-001..012，86%）→ 后 **86/86 = 100%**、missing 0。
- **标签落点**：
  | REQ | 承载声明 |
  |---|---|
  | GO-001 / GO-009 | LauncherConfig（产品形态/平台范围） |
  | GO-002 | LauncherCLI（子命令矩阵） |
  | GO-003 / GO-004 / GO-010 | EnvironmentContract（开发标志/env 权威/日志级别） |
  | GO-005 | ServerHandoff（同二进制 server 子进程与交接） |
  | GO-006 | ServerHandle（ready 契约） |
  | GO-007 | ConnectProbe（单实例锁/形状校验） |
  | GO-008 | LauncherExit（信号/退出码） |
  | GO-011 | AppVersion（版本单一源） |
  | GO-012 | LauncherFactory（启动入口） |
- **校验**：gate C1（tsc --strict，14 个接口文件）PASS；矩阵 86 行全部映射（0 未覆盖）；C5 保持 0 缺口。
- **追踪**：GO 系列无 P1 直接证据（P1 无 Go 形态）；P3/P4/P5 验收计划见 TRACEABILITY-LAUNCH §2.2。
- **备注**：修正单行 JSDoc 中加入 @req 时的闭合空格（避免解析器把声明吞入前序注释）。
