# INTERFACE-MAP-PLUG — 插件域 接口 ↔ REQ ↔ P1 测试 ↔ P3 计划 映射

| 项目 | 值 |
|---|---|
| 状态 | 草案（P2-W2a，2026-12-03，plugin agent） |
| 对应接口 | `docs/refactor/05-interfaces/plugin.ts`（2893 行；95 interfaces、52 type aliases、11 张常量/数据表、101 个方法（全部 @thread/@unit/@ownership/@contract + @req + @pure/@stateful + @units；详见 §10）、约 237 成员；从 `./protocol` re-export 7 个线协议类型（§9）；`tsc --strict --noEmit` 0 diagnostics） |
| 对应需求 | `docs/refactor/04-requirements/REQ-PLUG.md`（54 条功能 REQ + 8 条 CLEANUP/BUG 候选 = 62 条） |
| 测试证据 | P1-WP9 harness（默认 134 项 + 覆盖模式 10/10/9 项；coverage 运行时另加 1 项 destructor workaround）+ `src/plugin/test/coverage.sh`（codriver.cpp 行 100%、函数 100%，见 WP9） |
| 需求↔测试基线 | `docs/refactor/04-requirements/TRACEABILITY-PLUG.md`（main#N 断言行号、P3 计划 ID TBD-PLUG-xxx 均以其为准） |
| 规则 | 每条 REQ 至少映射一个接口符号；每个接口方法/属性有 REQ 或“基础设施端口/策略钩子”标注；P3 起的 Go 测试名回填 §3 的 P3 列（TBD-IF-PLUG-* 为接口契约测试，TBD-PLUG-* 为行为测试） |
| 门禁状态 | **C4/C5（plugin 文件）**：REQ 54/54（100%）、导出 @req 158/158、方法纯度 101/101、units 22/22（0 缺失）；gate C1 PASS（13 文件全量 tsc）；CLEANUP 8 条单列（@cleanup，不计 required）。命令/证据见 §10 |

## 0. 口径

1. **HARN 编号**：`main#N` = TRACEABILITY-PLUG §1.1 主运行第 N 条断言；`mode#N` = 对应独立进程模式断言；`COVR` = coverage 脚本的 llvm-cov 行/函数覆盖证据；`WP6/7/8` = 其它 WP 的既有测试（跨域契约）。
2. **P3 编号**：`TBD-PLUG-xxx` 来自 TRACEABILITY-PLUG §2 的行为测试计划 ID；`TBD-IF-PLUG-xx` 是本文件新增的“接口/类型/常量契约测试”（编译期形状、43/53 表逐项、无 Node 类型、Go interface 机械对照等，不是运行时行为）。
3. **线程/所有权/纯度**：plugin.ts 每个方法均有 `@thread / @units / @ownership / @contract / @pure|@stateful / @req` 注释（@unit 已统一为 gate 认的 @units）；每个导出声明有 `@req`；P4 Go 翻译必须把这些注释原样带入 Go doc（见 §6 检查清单与 §10 覆盖统计）。
4. **接口方法 vs 属性**：§2 映射以“可调用方法 + 关键只读属性”为行；纯数据字段（如 `PluginState.channels`、`HttpResponse.status`）随所属接口一并说明，不单列。
5. **反向覆盖**：§3 覆盖全部 62 条 REQ；§4 覆盖全部 P1 harness 断言组（细粒度行号引用 TRACEABILITY-PLUG §1）。

## 1. 接口清单（按功能面分组）

| 组 | 接口/类型（plugin.ts 符号） | 功能面 | 主要 REQ |
|---|---|---|---|
| A. SDK ABI 与生命周期 | `ScsPlugin`、`ScsTelemetryHost`、`ScsInputHost`、`ScsSdkPorts`、`ScsCommonInitParams` + ScsValue/事件/设备描述类型 | 4 个导出入口、版本协商、回调注册、卸载 | 001–005 |
| B. 平台/资源端口 | `PlatformTraits`、`MonotonicClock`、`WallClock`、`SleeperPort`、`FileSystemPort`（含 FileReaderPort/LogWritePort）、`WorkerSpawnerPort`、`WorkerCounterPort`、`EnvironmentPort`、`TcpListenerFactoryPort`（含 TcpListenerPort/ClientSocketPort/ListenOutcome/TcpAcceptOutcome）、`NetworkRuntimePort`、`WebSocketCryptoPort` | OS 差异隔离（路径/时钟/线程/socket/密码学） | 006,008–010,050–051,060–063,070 |
| C. 遥测与状态 | `TelemetryChannelName`/`TELEMETRY_CHANNELS`（43）、`ScsValueJsonCodec`、`ChannelValueStore`、`TelemetryEventSink`、`ConfigurationRenderer`、`ConfigurationStore`、`GameplayEventBuffer`、`PluginState`、`StateJsonEncoder`、`PluginStateProvider`、`GameStringFormatter`、`TelemetryReadinessReporter`（含 TelemetryReadyPolicy） | 43 channel/4 event/config/gameplay/state JSON | 020–029 |
| D. 日志 | `PluginLogEvent`（21 种行）、`LogLineFormatter`、`PluginLogger`、`PluginLogServiceContract` | 日志格式/路径/降级/行清单 | 050–053 |
| E. HTTP/WS | `PluginHttpRequest`/`PluginHttpResponse`/`HttpHeader`/`PluginHttpRequestHeaderBlock`（后四者为 `./protocol` re-export/改名；§9）、`PluginHttpRouter`/`RouterDecision`、`MimeResolver`、`StaticFileResponder`、`HttpRequestReader`、`PluginHttpResponder`、`PluginHttpServer`（+Config/Deps/StartResult）、`HttpConnectionHandler`、`ClientRegistryPort`、`WebSocketHandshakeCodec`、`WebSocketFrameCodec`/`ClientFrameDecodeResult`、`PressCommandParser`/`InboundPressCommand`、`WebSocketClientWorker`（+Deps） | state/静态文件/握手/推流/帧解析/press | 030–039,060,090–093 |
| F. 输入 | `InputMixName`/`INPUT_MIXES`（53）、`InputMixSpec`、`PressPolicy`/`PRESS_POLICY`、`PressScheduler`/`PressQueueOutcome`、`SemanticalInputDevice`/`InputPollOutcome` | 设备注册/53 mix/时序/hold | 034–035,040–043 |
| G. 错误/状态 | `PluginErrorCode`、`PluginError`、`PluginDegradation`、`PluginRuntimeStatus`、`PluginRuntimeStatusProvider` | 错误码/降级/可观测性 | 007,053,093 |
| H. 组合根 | `CodriverPlugin`、`CodriverPluginDeps` | 一个实例提供全部面 | 全部 |
| I. 边界接口 | `PluginArtifactSpec`、`PluginInstallerPort`、`ControlsSemanticalPatcherPort`、`ServerPluginClientPort`、`WebPressRelayPort` | 构建/安装/controls/SRV/WEB 契约（由其它域实现） | 070–082 |
| J. 策略钩子（CLEANUP 决策） | `TelemetryReadyPolicy`、`WebSocketStrictnessPolicy`、`ConfigSizePolicy`、`StaticPathPolicy`、`ClientCapacityPolicy`、`PressCommandTransport` | WP9 缺陷/风险的决策点（当前行为 vs 候选） | CLEANUP-01..08 |

## 2. 方法级映射（接口.方法 ↔ REQ ↔ P1 断言 ↔ P3 计划）

> 说明：`—` 表示该接口方法属于“基础设施端口/纯数据契约”，由覆盖率/编译期契约测试（TBD-IF-PLUG-*）与所属 REQ 间接覆盖，无直接 HARN 行。

### 2.1 SDK ABI 与生命周期（REQ-PLUG-001..005）

| 接口.方法/属性 | REQ | P1 断言 | P3 计划 |
|---|---|---|---|
| ScsPlugin.telemetryInit | REQ-PLUG-001,002,007 | main#3-6,7-9,103-107 | TBD-PLUG-001a, TBD-PLUG-002a |
| ScsPlugin.telemetryShutdown | REQ-PLUG-003,008 | main#101-108,114-115 | TBD-PLUG-003a |
| ScsPlugin.inputInit | REQ-PLUG-004,007 | main#77-84,116-120 | TBD-PLUG-004a |
| ScsPlugin.inputShutdown | REQ-PLUG-004 | main#101,116-118 | TBD-PLUG-004b |
| ScsPlugin.processDetach | REQ-PLUG-005 | main#121-122,135 | TBD-PLUG-005a |
| ScsTelemetryHost.registerForEvent/unregisterFromEvent | REQ-PLUG-002,020,023–026 | main#12,15 | TBD-PLUG-002b |
| ScsTelemetryHost.registerForChannel/unregisterFromChannel | REQ-PLUG-002,020 | main#3-6,11,13-14,111 | TBD-PLUG-020a |
| ScsTelemetryHost.log | REQ-PLUG-002, CLEANUP-01 | main#10,112-114 | TBD-PLUG-002c |
| ScsInputHost.registerDevice | REQ-PLUG-004,040,043 | main#77-84,119-120 | TBD-PLUG-040a |
| ScsSdkPorts.telemetryHost/inputHost | REQ-PLUG-001,004 | — | TBD-IF-PLUG-01（init 前后 null 语义） |

### 2.2 遥测与状态（REQ-PLUG-020..029）

| 接口.方法/属性 | REQ | P1 断言 | P3 计划 |
|---|---|---|---|
| TELEMETRY_CHANNELS（43 项数据表） | REQ-PLUG-020 | main#11,13-14,111；COVR | TBD-IF-PLUG-02（数量/顺序/类型表逐项） |
| ChannelValueStore.applyChannelValue | REQ-PLUG-021,029 | main#16,34-35 | TBD-PLUG-021a |
| ChannelValueStore.readChannelValue/readChannelEntries | REQ-PLUG-021,028 | main#20-25,34-35 | TBD-PLUG-021b |
| TelemetryEventSink.onPaused/onStarted | REQ-PLUG-023 | main#9-10,20,26-27 | TBD-PLUG-023a |
| TelemetryEventSink.onConfiguration | REQ-PLUG-024,025 | main#28-29,36-38,126 | TBD-PLUG-024a |
| TelemetryEventSink.onGameplay | REQ-PLUG-026 | main#30-31,39,127 | TBD-PLUG-026a |
| ConfigurationRenderer.renderAttributes | REQ-PLUG-025 | main#36-37 | TBD-PLUG-025a |
| ConfigurationStore.applyConfiguration/readConfigurationJson/readOrderedEntries/count | REQ-PLUG-024,025,028 | main#28-29,36-38 | TBD-PLUG-024b |
| GameplayEventBuffer.append/readEntries/count | REQ-PLUG-026 | main#30-31,39 | TBD-PLUG-026a |
| ScsValueJsonCodec.encodeValue/encodeAttributes/encodeString | REQ-PLUG-022 | main#22,24,36 | TBD-PLUG-022a |
| PluginState / ChannelStateEntry / ConfigurationStateEntry / GameplayEventStateEntry | REQ-PLUG-027,028 | main#17-39,123-135 | TBD-PLUG-027a |
| StateJsonEncoder.encodeState/encodeSnapshot | REQ-PLUG-027,028 | main#17-25,32-33,49-53,129 | TBD-PLUG-028a |
| PluginStateProvider.readState/encodeStateJson/encodeSnapshotJson | REQ-PLUG-027,028,029 | main#17-33,36-39,49-53,124-135 | TBD-PLUG-029a |
| GameStringFormatter | REQ-PLUG-002,027 | main#19 | TBD-PLUG-002d |
| TelemetryReadinessReporter.reportTelemetryReady / TelemetryReadyPolicy | REQ-PLUG-002, CLEANUP-01 | main#10,110-114（证据） | TBD-IF-PLUG-03（策略选择）/ TBD-PLUG-CL01 |

### 2.3 日志与状态可观测性（REQ-PLUG-050..053, 007, 093）

| 接口.方法/属性 | REQ | P1 断言 | P3 计划 |
|---|---|---|---|
| PluginLogEvent（21 种 kind 联合） | REQ-PLUG-052 | main#124-135 逐行；mode home-* | TBD-IF-PLUG-04（21 种行模板逐项） |
| LogLineFormatter.format | REQ-PLUG-050 | main#124-135；MACREP 样例 | TBD-PLUG-050a |
| PluginLogger.log | REQ-PLUG-052,053 | main#112-135 | TBD-PLUG-052a |
| PluginLogServiceContract.openOnce/close | REQ-PLUG-006,053,005 | main#121-135；mode home-fallback/unset#9-10 | TBD-PLUG-051a |
| PluginRuntimeStatus/PluginRuntimeStatusProvider.status | REQ-PLUG-007,093 | main#3-6,109-115；mode spawn-failure | TBD-IF-PLUG-05 |
| PluginErrorCode/PluginError/PluginDegradation | REQ-PLUG-007,053,093 | main#109-115；COVR | TBD-IF-PLUG-06 |

### 2.4 网络：HTTP 与 WebSocket（REQ-PLUG-030..039, 060, 090..093）

| 接口.方法/属性 | REQ | P1 断言 | P3 计划 |
|---|---|---|---|
| PluginHttpRouter.route / RouterDecision | REQ-PLUG-030,036,037,039 | main#40-48,73-74 | TBD-PLUG-039a |
| MimeResolver.contentTypeFor | REQ-PLUG-038 | main#44 | TBD-PLUG-038a |
| StaticFileResponder.respond | REQ-PLUG-037,038,092 | main#40-47 | TBD-PLUG-037a |
| HttpRequestReader.readHeaderBlock | REQ-PLUG-039 | main#73-74 | TBD-PLUG-039a |
| PluginHttpResponder.respondState | REQ-PLUG-036 | main#17-25,36-38,48 | TBD-PLUG-036a |
| PluginHttpResponder.respondWebSocketHandshake | REQ-PLUG-030 | main#49 | TBD-PLUG-030a |
| PluginHttpServer.start | REQ-PLUG-002,007,008 | main#3-6,103-108,109-115 | TBD-PLUG-008a |
| PluginHttpServer.stop | REQ-PLUG-003,008,010 | main#101-108,114-115 | TBD-PLUG-003a |
| PluginHttpServer.running | REQ-PLUG-003,008 | — | TBD-IF-PLUG-07 |
| HttpConnectionHandler.handleConnection | REQ-PLUG-031,037,039 | main#40-76 | TBD-PLUG-031a |
| ClientRegistryPort.register/unregister/shutdownAll | REQ-PLUG-010,060 | main#55,101-108 | TBD-PLUG-010a |
| WebSocketHandshakeCodec.computeAcceptKey/parseKey | REQ-PLUG-030 | main#47,49 | TBD-PLUG-030a |
| WebSocketFrameCodec.encodeServerTextFrame | REQ-PLUG-031,032 | main#33,52 | TBD-PLUG-032a |
| WebSocketFrameCodec.decodeClientFrame / ClientFrameDecodeResult | REQ-PLUG-033 | main#56-72 | TBD-PLUG-033a |
| PressCommandParser.parse / InboundPressCommand | REQ-PLUG-034 | main#63-64,85-100 | TBD-PLUG-034a |
| WebSocketClientWorker.run | REQ-PLUG-031,033,034,060 | main#49-72,85-100 | TBD-PLUG-031a |

### 2.5 输入（REQ-PLUG-034..035, 040..043）

| 接口.方法/属性 | REQ | P1 断言 | P3 计划 |
|---|---|---|---|
| INPUT_MIXES（53 项数据表） | REQ-PLUG-041,042 | main#82-84；COVR | TBD-IF-PLUG-08（数量/顺序/唯一性逐项） |
| PressPolicy/PRESS_POLICY | REQ-PLUG-034,042 | main#96-100,130-133 | TBD-IF-PLUG-09 |
| PressScheduler.queuePress / PressQueueOutcome | REQ-PLUG-034,042 | main#85-100,130-133 | TBD-PLUG-034a |
| SemanticalInputDevice.describeDevice | REQ-PLUG-040,041 | main#77-84 | TBD-PLUG-040a |
| SemanticalInputDevice.poll / InputPollOutcome | REQ-PLUG-035,043 | main#88-95,96-100 | TBD-PLUG-035a |
| SemanticalInputDevice.holdUntil（调试/断言用） | REQ-PLUG-035 | main#89-95 | TBD-IF-PLUG-10 |

### 2.6 平台/资源端口（REQ-PLUG-006, 008..010, 050..051, 060..063, 070）

| 接口.方法/属性 | REQ | P1 断言 | P3 计划 |
|---|---|---|---|
| PlatformTraits（os/分隔符/root 容量/SO_NOSIGPIPE 等） | REQ-PLUG-051,062,063 | mode home-*；COVR | TBD-IF-PLUG-11（POSIX/Windows 两套） |
| MonotonicClock.nowMs | REQ-PLUG-026,035,042 | main#89-95,96-100 | TBD-IF-PLUG-12 |
| WallClock.localNow | REQ-PLUG-050 | main#124-135 | TBD-IF-PLUG-12 |
| SleeperPort.sleepMs | REQ-PLUG-009,031 | main#54 | TBD-IF-PLUG-12 |
| FileSystemPort.mkdirAll/openLogFileTruncate/openReadFile | REQ-PLUG-051,053,037 | main#123；mode home-*#9-10 | TBD-PLUG-051a |
| WorkerSpawnerPort.spawn / WorkerCounterPort.* | REQ-PLUG-009,010 | main#101-108；mode spawn-failure#4-8 | TBD-PLUG-009a |
| EnvironmentPort.getEnv | REQ-PLUG-051 | mode home-fallback/unset | TBD-PLUG-051b |
| TcpListenerFactoryPort.listenLoopback / TcpListenerPort.accept/close | REQ-PLUG-008,070,090 | main#3-6,101-115 | TBD-PLUG-008a |
| ClientSocketPort.sendAll/recvSome/recvExact/setNoSigPipe/setReadWriteTimeoutMs/shutdownBoth/close | REQ-PLUG-010,033,060 | main#49-76,55 | TBD-PLUG-060a |
| NetworkRuntimePort.init/cleanup | REQ-PLUG-003,062 | — | TBD-IF-PLUG-13（Windows WSA） |
| WebSocketCryptoPort.sha1Digest/base64Encode | REQ-PLUG-030 | main#49 | TBD-PLUG-030a |

### 2.7 组合根与边界（REQ-PLUG-070..082；跨域）

| 接口.方法/属性 | REQ | P1 断言 | P3 计划 |
|---|---|---|---|
| CodriverPlugin / CodriverPluginDeps | 全部功能面 | HARN 全量 | TBD-IF-PLUG-14（组合/装配） |
| PluginArtifactSpec.artifactName/installDir/installPath/requiredExports | REQ-PLUG-070,072 | WP9 构建；MACREP | TBD-PLUG-070a |
| PluginInstallerPort.install/finalizeInstalledCopy/recordInstalledPath | REQ-PLUG-071..074 | WP6 launcher-plugin 测试 | TBD-PLUG-072a |
| ControlsSemanticalPatcherPort.ensureSemanticalBindings | REQ-PLUG-081 | WP6 launcher 测试 | TBD-PLUG-081a |
| ServerPluginClientPort.connect/onStateText/sendPress | REQ-PLUG-080,082 | WP7 server 测试；插件侧 main#49-55 | TBD-PLUG-080a |
| WebPressRelayPort.handleDashboardText | REQ-PLUG-082 | WP8 web / WP7 server | TBD-PLUG-082a |
| 策略钩子（J 组） | CLEANUP-01..08 | 证据见 WP9 §6 / main#38,52,57-72 | TBD-IF-PLUG-15（决策后固定） |


## 3. REQ → 接口覆盖矩阵（62/62）

> 覆盖标准：每条 REQ 至少映射一个接口符号；“策略钩子”列给出 CLEANUP 决策对应的类型。P1 列为 harness 断言/覆盖率/WP 证据；P3 列沿用 TRACEABILITY-PLUG 的计划 ID（TBD-IF-PLUG-* 为新增接口契约测试）。
>
> 本表由 plugin.ts 符号名 + REQ-PLUG/TRACEABILITY-PLUG 生成；接口改名必须同步本表。

| REQ | 接口符号 | P1 测试证据 | P3 计划 |
|---|---|---|---|
| REQ-PLUG-001 | ScsPlugin、ScsTelemetryHost、ScsInputHost、ScsSdkPorts、ScsTelemetryApiVersion、ScsInputApiVersion、ScsResultCode | main#1-2,7-8 | TBD-PLUG-001a/b |
| REQ-PLUG-002 | ScsPlugin.telemetryInit、ScsTelemetryHost、GameStringFormatter、TelemetryReadinessReporter | main#9-16,103-107 | TBD-PLUG-002a/c |
| REQ-PLUG-003 | ScsPlugin.telemetryShutdown、PluginHttpServer.stop | main#101-108 | TBD-PLUG-003a |
| REQ-PLUG-004 | ScsPlugin.inputInit/inputShutdown、ScsInputHost | main#77-84,116-120 | TBD-PLUG-004a/b |
| REQ-PLUG-005 | ScsPlugin.processDetach、PluginLogServiceContract.close | main#121-122,135 | TBD-PLUG-005a |
| REQ-PLUG-006 | PluginLogServiceContract.openOnce、FileSystemPort、EnvironmentPort、PlatformTraits | main#123；mode home-*#9-10 | TBD-PLUG-006a |
| REQ-PLUG-007 | PluginDegradation、PluginHttpServer.start（失败原因）、PluginRuntimeStatus | main#3-6,109-115；mode spawn-failure#4-6 | TBD-PLUG-007a |
| REQ-PLUG-008 | PluginHttpServer.start/stop/running、TcpListenerFactoryPort、TcpListenerPort、PluginHttpServerConfig | main#101-115,3-6 | TBD-PLUG-008a |
| REQ-PLUG-009 | WorkerSpawnerPort、WorkerCounterPort、PluginHttpServer（worker 生命周期） | main#101-108；mode spawn-failure#4-8 | TBD-PLUG-009a |
| REQ-PLUG-010 | ClientRegistryPort、ClientSocketPort、HttpConnectionHandler | main#49-66,101-108 | TBD-PLUG-010a |
| REQ-PLUG-020 | TELEMETRY_CHANNELS、TelemetryChannelSpec、ScsTelemetryHost.registerForChannel | main#11-16,111 | TBD-PLUG-020a |
| REQ-PLUG-021 | ChannelValueStore、ChannelStateEntry | main#16,34-35 | TBD-PLUG-021a |
| REQ-PLUG-022 | ScsValueJsonCodec、ValueJsonKind、ScsValue 联合 | main#22,24,36 | TBD-PLUG-022a |
| REQ-PLUG-023 | TelemetryEventSink.onPaused/onStarted | main#9-10,20,26-27 | TBD-PLUG-023a |
| REQ-PLUG-024 | TelemetryEventSink.onConfiguration、ConfigurationStore | main#28-29,36-38,126 | TBD-PLUG-024a/b |
| REQ-PLUG-025 | ConfigurationRenderer、ConfigurationStore、ScsNamedValue | main#36-37 | TBD-PLUG-025a |
| REQ-PLUG-026 | TelemetryEventSink.onGameplay、GameplayEventBuffer、GameplayEventStateEntry | main#30-31,39,127 | TBD-PLUG-026a |
| REQ-PLUG-027 | PluginState、StateJsonEncoder.encodeState、PluginStateProvider | main#17-25,32-33,49-53 | TBD-PLUG-027a |
| REQ-PLUG-028 | StateJsonEncoder、PluginStateProvider.readState、ChannelValueStore.readChannelEntries、ConfigurationStore.readOrderedEntries | main#20-25,28-29,39,124-135 | TBD-PLUG-028a |
| REQ-PLUG-029 | PluginStateProvider、ChannelValueStore、ConfigurationStore、GameplayEventBuffer（锁语义） | main#34-39,121-135 | TBD-PLUG-029a |
| REQ-PLUG-030 | WebSocketHandshakeCodec、WebSocketCryptoPort、PluginHttpResponder.respondWebSocketHandshake、RouterDecision | main#47,49 | TBD-PLUG-030a |
| REQ-PLUG-031 | WebSocketClientWorker.run、PluginHttpServer、WebSocketFrameCodec.encodeServerTextFrame | main#50-55 | TBD-PLUG-031a |
| REQ-PLUG-032 | WebSocketFrameCodec.encodeServerTextFrame | main#33,52 | TBD-PLUG-032a |
| REQ-PLUG-033 | WebSocketFrameCodec.decodeClientFrame、ClientFrameDecodeResult | main#57-72 | TBD-PLUG-033a/b |
| REQ-PLUG-034 | PressCommandParser、InboundPressCommand、PressScheduler、PressPolicy | main#63-64,85-100 | TBD-PLUG-034a/b |
| REQ-PLUG-035 | PressScheduler、SemanticalInputDevice.poll、InputPollOutcome、MonotonicClock | main#88-100 | TBD-PLUG-035a |
| REQ-PLUG-036 | PluginHttpResponder.respondState、PluginStateProvider、HttpResponse | main#17-25,36-38,48 | TBD-PLUG-036a |
| REQ-PLUG-037 | StaticFileResponder、MimeResolver、FileSystemPort.openReadFile、FileReaderPort | main#40-47 | TBD-PLUG-037a |
| REQ-PLUG-038 | MimeResolver | main#44 | TBD-PLUG-038a |
| REQ-PLUG-039 | PluginHttpRouter、RouterDecision、HttpRequestReader、HttpRequest/HttpRequestHeaderBlock | main#45,47,48,73-74 | TBD-PLUG-039a |
| REQ-PLUG-040 | ScsInputHost.registerDevice、ScsInputDeviceDescriptor、SemanticalInputDevice.describeDevice、INPUT_MIXES | main#77-84 | TBD-PLUG-040a |
| REQ-PLUG-041 | INPUT_MIXES、InputMixName、InputMixSpec | main#82-84 | TBD-PLUG-041a |
| REQ-PLUG-042 | INPUT_MIXES/InputMixSpec、PressPolicy、PressScheduler | main#89-100,130-133 | TBD-PLUG-042a |
| REQ-PLUG-043 | ScsInputHost、SemanticalInputDevice.poll、ScsInputEventFlags、ScsInputEventCallback | main#116-120 | TBD-PLUG-043a |
| REQ-PLUG-050 | LogLineFormatter、WallClock、WallClockTime、PluginLogEvent | main#123-135；MACREP | TBD-PLUG-050a |
| REQ-PLUG-051 | PluginLogServiceContract.openOnce、FileSystemPort、EnvironmentPort、PlatformTraits | main#123；mode home-fallback/unset#9-10 | TBD-PLUG-051a/b |
| REQ-PLUG-052 | PluginLogEvent、PluginLogger、LogLineFormatter | main#112-135 | TBD-PLUG-052a |
| REQ-PLUG-053 | PluginLogger.log（no-op 降级）、PluginLogServiceContract | COVR；main 无（region 缺口） | TBD-PLUG-053a |
| REQ-PLUG-060 | ClientSocketPort.setNoSigPipe/sendAll、TcpListenerFactoryPort | main#55 | TBD-PLUG-060a |
| REQ-PLUG-061 | 全部接口（POSIX 行为等价） | HARN 全量 135+29 | TBD-PLUG-061a |
| REQ-PLUG-062 | PlatformTraits、平台端口（POSIX/Windows 两套实现） | P1 无法执行（WP9 §5.1 豁免） | TBD-IF-PLUG-11（双平台） |
| REQ-PLUG-063 | PlatformTraits.soNoSigPipeSupported、ClientSocketPort.setNoSigPipe | 无（P6 CI） | TBD-IF-PLUG-11 |
| REQ-PLUG-070 | PluginArtifactSpec、PluginArtifactName、requiredExports、CodriverPlugin | WP9 构建（COVR）；MACREP nm/file | TBD-PLUG-070a |
| REQ-PLUG-071 | PluginInstallerPort.finalizeInstalledCopy、PluginArtifactSpec | WP6 launcher-plugin；MACREP codesign | TBD-PLUG-071a |
| REQ-PLUG-072 | PluginInstallerPort.install/recordInstalledPath、PluginArtifactSpec | WP6 launcher-plugin | TBD-PLUG-072a |
| REQ-PLUG-073 | PluginInstallerPort.install（hash 变更/升级）、InstallOutcomeKind | WP6 部分；P2 补 | TBD-PLUG-073a |
| REQ-PLUG-074 | PluginInstallerPort.recordInstalledPath；卸载器（外部） | WP6/WP10 | TBD-PLUG-074a |
| REQ-PLUG-080 | ServerPluginClientPort | WP7 server；插件侧 main#49-55 | TBD-PLUG-080a |
| REQ-PLUG-081 | ControlsSemanticalPatcherPort、SemanticalPatchResult | WP6 launcher | TBD-PLUG-081a |
| REQ-PLUG-082 | WebPressRelayPort、ServerPluginClientPort.sendPress | WP8 web / WP7 server；插件侧 main#85-100 | TBD-PLUG-082a |
| REQ-PLUG-090 | TcpListenerFactoryPort（环回绑定）、PlatformTraits | MACREP 观测；无进程内断言 | TBD-PLUG-090a |
| REQ-PLUG-091 | WebSocketHandshakeCodec（无 Origin 校验）、PluginHttpRouter | main#49（任意 key 接受） | TBD-PLUG-091a |
| REQ-PLUG-092 | StaticFileResponder、RouterDecision.reject、PluginHttpRouter | main#40-47 | TBD-PLUG-092a |
| REQ-PLUG-093 | PLUGIN_CONSTANTS、WorkerCounterPort、ClientRegistryPort、PluginHttpServerConfig | main#52,54,76；mode spawn-failure | TBD-PLUG-093a |
| REQ-PLUG-CLEANUP-01 | TelemetryReadyPolicy、TelemetryReadinessReporter | main#109-114（证据） | TBD-PLUG-CL01 |
| REQ-PLUG-CLEANUP-02 | PluginErrorCode(client-thread-spawn-failed)、PluginDegradation、PluginLogger | mode spawn-failure#6（证据） | TBD-PLUG-CL02 |
| REQ-PLUG-CLEANUP-03 | ConfigSizePolicy、ConfigurationStore、PluginState | main#38,52（证据） | TBD-PLUG-CL03 |
| REQ-PLUG-CLEANUP-04 | WebSocketStrictnessPolicy、WebSocketFrameCodec、ClientFrameDecodeResult | main#57-72 | TBD-PLUG-CL04 |
| REQ-PLUG-CLEANUP-05 | StaticPathPolicy、StaticFileResponder | 无 | TBD-PLUG-CL05 |
| REQ-PLUG-CLEANUP-06 | ClientCapacityPolicy、ClientRegistryPort | main#101-108（间接） | TBD-PLUG-CL06 |
| REQ-PLUG-CLEANUP-07 | PlatformTraits.soNoSigPipeSupported、ClientSocketPort.setNoSigPipe | 无（P6） | TBD-PLUG-CL07 |
| REQ-PLUG-CLEANUP-08 | PressCommandTransport、PressCommandParser（WS 文本帧，无 HTTP /input） | 无 | TBD-PLUG-CL08 |

**覆盖统计**：62/62 REQ 有接口映射；54 条功能 REQ 均有 P1/COVR/WP6-8/MACREP 证据，其中 REQ-PLUG-053（日志不可写分支）/062（Windows 64 行）/063（Linux）/090（bind 地址仅外部可观测）为间接/豁免证据（见 §7）。接口 J 组（策略钩子）覆盖 8 条 CLEANUP 候选，等待 P2 决策后在 plugin.ts 注释中固化（见 §7）。

## 4. P1 harness 断言 → 接口映射（分组）

> 完整逐条编号见 TRACEABILITY-PLUG §1；此处给出“断言组 ↔ 接口组”的对应关系，保证每个 harness 断言都能追到接口。

| HARN 断言组 | 断言内容概述 | 接口组 |
|---|---|---|
| main#1-6 | dlopen/exports/socket() 失败容忍/43 channel 仍注册 | ScsPlugin、ScsTelemetryHost、PluginHttpServer、PluginDegradation、TELEMETRY_CHANNELS |
| main#7-8 | 版本协商 unsupported | ScsPlugin、ScsTelemetryApiVersion、ScsInputApiVersion、SCS_RESULT |
| main#9-16 | telemetry init/4 events/43 channels/类型/flags/18 值 | ScsTelemetryHost、TELEMETRY_CHANNELS、ScsValueType、ChannelValueStore |
| main#17-25 | /state 200/长度/game/paused/ch 值 | PluginHttpResponder.respondState、PluginStateProvider、StateJsonEncoder、GameStringFormatter |
| main#26-31 | started 后 paused/cfg.truck/job/events | TelemetryEventSink、ConfigurationStore、GameplayEventBuffer |
| main#32-33 | 早期 WS 16-bit 长度帧 | WebSocketFrameCodec.encodeServerTextFrame、WebSocketClientWorker |
| main#34-35 | channel NULL（不可用）→ 从 ch 移除 | ChannelValueStore.applyChannelValue/readChannelEntries、PluginStateProvider |
| main#36-39 | 全类型/转义/indexed 跳过/重复 config/事件 20 上限 | ScsValueJsonCodec、ConfigurationRenderer、ConfigurationStore、GameplayEventBuffer |
| main#40-48 | 静态 index/403/404/MIME/query/大文件 | StaticFileResponder、MimeResolver、PluginHttpRouter、PluginHttpRequest（URL） |
| main#49-55 | WS 握手/5 帧/首帧/64-bit 帧/≈60Hz/RST 存活 | WebSocketHandshakeCodec、WebSocketClientWorker、ClientSocketPort.setNoSigPipe |
| main#56-72 | ping/binary/close/16-bit/64-bit 入站/>4096/部分请求 | WebSocketFrameCodec.decodeClientFrame、ClientFrameDecodeResult、HttpRequestReader |
| main#73-74 | 部分 HTTP 请求 EOF | HttpRequestReader.readHeaderBlock |
| main#75-76 | accept EMFILE 后服务存活 | PluginHttpServer、WorkerSpawnerPort、ClientRegistryPort |
| main#77-84 | input init/设备字段/53 mix/唯一/bool | ScsInputHost.registerDevice、ScsInputDeviceDescriptor、SemanticalInputDevice.describeDevice、INPUT_MIXES |
| main#85-95 | press/release 时序/hold 200ms/无多余事件 | PressScheduler、PressCommandParser、SemanticalInputDevice.poll、MonotonicClock |
| main#96-100 | 缺省 120/超长 6000 | PressPolicy、PressScheduler、PluginLogger（press 日志） |
| main#101-102 | input/telemetry shutdown/端口释放 | ScsPlugin.telemetryShutdown/inputShutdown、PluginHttpServer.stop |
| main#103-108 | re-init/SDK reload/重复 init no-op | ScsPlugin.telemetryInit、PluginHttpServer.start（already-running） |
| main#109-115 | bind 失败/通道注册失败/恢复/日志 | PluginHttpServer.start（bind-failed）、PluginDegradation、ScsTelemetryHost.registerForChannel、PluginLogger |
| main#116-120 | input re-init/register 失败映射 -7 | ScsPlugin.inputInit、ScsInputHost.registerDevice、ScsResultCode |
| main#121-122 | destructor body/dlclose | ScsPlugin.processDetach |
| main#123-135 | 日志逐行（load/init/config/gameplay/snap/press/unknown/shutdown/unloaded） | PluginLogEvent、LogLineFormatter、PluginLogger、PluginLogServiceContract |
| mode home-fallback#1-10 | $HOME 用户根 | PlatformTraits、FileSystemPort、PluginLogServiceContract、PluginStateProvider |
| mode home-unset#1-10 | HOME 未设置相对根 | 同上 + EnvironmentPort |
| mode spawn-failure#1-9 | 线程槽耗尽→client spawn 失败→自愈 | WorkerSpawnerPort、WorkerCounterPort、ClientRegistryPort、PluginHttpServer、PluginLogger |
| COVR（WP9） | codriver.cpp POSIX 行/函数 100% | 全部接口的覆盖证据（自杀式测试：每个接口方法都有执行路径） |

## 5. 边界接口与跨域分工

| 接口 | 声明位置 | 实现/消费方（其它域） | 契约要点 | 协调/追踪 |
|---|---|---|---|---|
| PluginArtifactSpec、PluginInstallerPort | plugin.ts §9 | REQ-LAUNCH / REQ-PLAT 的 launcher/platform | 产物名/安装目录/幂等 hash/quarantine+codesign/plugin-paths | REQ-PLUG-070..074；WP6 测试 |
| ControlsSemanticalPatcherPort | plugin.ts §9 | REQ-LAUNCH（launcher 修补 controls.sii） | 53 mix 追加 semantical 绑定/备份/游戏关闭时 | REQ-PLUG-081；WP6 |
| ServerPluginClientPort | plugin.ts §9 | REQ-TEL / REQ-UIAPI（server.ts） | ws 连接/2s 重连/state 解析/press 转发 | REQ-PLUG-080；WP7 |
| WebPressRelayPort | plugin.ts §9 | REQ-WEB / REQ-UIAPI | 浏览器 {press,hold}/{action} → 插件帧 | REQ-PLUG-082；WP8/WP7 |
| ScsTelemetryHost / ScsInputHost | plugin.ts §1 | 游戏引擎（第三方 SDK） | 只读契约；P4 通过 cgo 导出绑定 | REQ-PLUG-001/002/004 |

> 边界接口在 plugin.ts 中声明是为了让 REQ-PLUG 62 条“全部功能面”都有类型归属；实现责任在对应域的 P2 接口文件（如 05-interfaces/launcher.ts、server.ts）。跨域接口若与其它 W2 文件重名/冲突，以各域文件为准并在本表登记差异（§7）。

## 6. Go 机械翻译检查清单（P4 gate）

P4 的 Go 接口包必须能通过以下逐项检查（建议写成 CI 脚本）：

| # | 检查 | 方法/命令 |
|---|---|---|
| 1 | 无 Node/DOM 运行时类型 | 在 plugin.ts 搜索 Node/DOM 运行时符号（Buffer、process.、setTimeout、setInterval、console.、document.、window.、require() 调用）→ 应仅出现在“禁止使用”的说明性注释中，代码/类型中为 0 |
| 2 | TS 声明可编译 | cd src && ./node_modules/.bin/tsc --noEmit --strict --target ES2020 --module ESNext --moduleResolution bundler ../docs/refactor/05-interfaces/plugin.ts → 0 diagnostics |
| 3 | 43 channel 表 | TELEMETRY_CHANNELS 长度 43，name/scsType/jsonKind 与 REQ-PLUG §1.3 逐项一致（TBD-IF-PLUG-02） |
| 4 | 53 mix 表 | INPUT_MIXES 长度 53、顺序与 input_index 一致、name 唯一（TBD-IF-PLUG-08） |
| 5 | 常量表 | PLUGIN_CONSTANTS/PRESS_POLICY/HTTP_STATUS 的每个字段都在 Go 常量中存在且相等（TBD-IF-PLUG-09） |
| 6 | 接口一一对应 | 每个 plugin.ts interface 在 Go 包有同名或映射表登记的实现接口（INTERFACE-MAP §1/§2 中英文注释保留） |
| 7 | 方法签名 | Go interface 方法的参数/返回值（含单位命名类型、返回 (T, bool/error)）与本文件逐项对照；不允许新增隐式参数 |
| 8 | 线程注释 | 每个 Go 方法 doc 含 @thread/@unit/@ownership/@contract 对应信息（可从 TS JSDoc 复制后翻译） |
| 9 | 可辨识联合 | ScsValue/ClientFrameDecodeResult/PluginLogEvent/PluginDegradation 用 sealed interface 或 kind+oneof 实现，穷举 switch 有 default panic 保护（表驱动测试覆盖每 kind） |
| 10 | 单位类型 | Metres/GameMinutes/MonotonicMillis 等命名类型存在于 Go；接口签名使用它们（防单位混用） |
| 11 | 错误模型 | PluginErrorCode 常量全集、PluginError/PluginDegradation 结构字段一致；SDK 返回码保持 int32 |
| 12 | 生命周期 | 5 个 ScsPlugin 方法通过 cgo 导出；导出函数内不得 panic/阻塞（禁止 cgo 边界 panic 测试） |
| 13 | 数据表只读 | Go 侧导出的表不可被外部修改（数组拷贝/getter 或只读约定+测试） |
| 14 | 日志模板 | 21 种 PluginLogEvent.kind 每种有 Go 渲染函数；黄金样例与 P3 输出逐字节一致（TBD-IF-PLUG-04） |
| 15 | 跨域接口 | 边界接口在 Go 侧以同签名 interface 出现在 launcher/server/web 对应包（或本表登记的分工调整） |

## 7. 缺口与未决（与 REQ-PLUG §7 Q1–Q12 对应）

| # | 缺口 | 影响 | 处理建议 |
|---|---|---|---|
| G1 | 仅声明 PlatformTraits/平台端口，未提供 Windows 实现（P1 仅 POSIX 可验证） | P6 CI Windows 覆盖与三平台矩阵无法落地 | P6 提供 win 端口实现 + Windows 版 harness；TBD-IF-PLUG-11 双平台契约 |
| G2 | mix 语义注释（INPUT_MIXES.semantics）有 6 项标 (*)（handbrake/quickpark/…） | 语义可能有个别偏差；Go 实现注释/测试不能断言游戏内效果 | 对应 REQ Q1：P2 用真实 controls.sii/游戏内确认后更新注释 |
| G3 | 日志精确模板与数值格式化（%.4g 等）只在类型层声明 | 逐字节日志/JSON 断言需黄金样本 | P3 建立 TBD-IF-PLUG-04/09 的黄金样例；REQ Q3 |
| G4 | CLEANUP 策略钩子只定义了“当前 vs 候选”类型 | P2 决策前 Go 实现只能按当前行为 | REQ Q2/Q3/Q4；决策后把选中策略写死并更新 §3 J 组 |
| G5 | 边界接口（安装/controls/SRV/WEB）由其它 P2 WP 实现 | 若其它 W2 文件采用不同接口，会出现重复/冲突 | 由 lead 在 P2 接口索引统一去重；本表 §5 登记分工 |
| G6 | PluginInstallerPort 为同步契约，而 launcher 实际流程为异步 | 直接机械翻译可能阻塞 UI | launcher 域可在其上包 async 包装；接口方法语义按“单次调用完成”定义 |
| G7 | ScsContext 为不透明类型（原实现传 &g_ch[i]） | Go/cgo 指针传递规则需在 P4 决定 | 建议 Go 侧用 channel/mix 索引（uintptr）作 context，避免 cgo 指针违规 |
| G8 | TBD-IF-PLUG-01..15 为新增接口契约测试 | P3 计划尚未包含这些 ID | P3 作者把接口契约测试纳入计划并回填本表（纯编译期/表驱动，成本低） |
| G9 | 接口成员数 271（方法+属性）无自动 diff 工具 | P4 机械翻译可能漏符号 | P4 建议写脚本：TS AST 导出符号清单 vs Go 包符号清单 diff；本文件 §1 分组表可作为人工清单 |

## 8. 自检与维护

### 8.1 本文件生成/自检（2026-12-03 更新）

- plugin.ts 当前规模：**2893 行 / 95 interfaces / 52 type aliases / 11 张常量/数据表 / 101 个方法 / 约 237 成员**；全部方法含 @thread/@units/@ownership/@contract + @pure|@stateful + @req；全部导出含 @req。
- 线协议：从 `./protocol` re-export `HttpHeader`、`HTTP_STATUS`、`Metres`、`Seconds`；改名使用 `PluginHttpRequest`、`PluginHttpRequestHeaderBlock`、`PluginHttpResponse`（§9）；`PLUGIN_CONSTANTS` 的 9 个 wire 上限字段以 `protocol.PLUGIN_PROTOCOL_LIMITS` 类型为准。
- 覆盖：62/62 REQ（§3）；P1 断言 group 全覆盖（§4，细粒度可追 TRACEABILITY-PLUG §1 的 135+29 条）。
- 数据表计数（脚本核对）：TELEMETRY_CHANNELS=43、INPUT_MIXES=53、PluginLogEvent kinds=21、PluginErrorCode=23、PluginDegradation=7。
- @req/C5 覆盖见 §10；接口契约测试计划（TBD-IF-PLUG-01..15）保持不变。

### 8.2 维护规则

1. 修改 plugin.ts 的接口/方法/常量 → 必须同步更新本文件 §1/§2/§3（否则视为不完整）。
2. 修改 REQ-PLUG → 检查 §3 覆盖矩阵是否仍 62/62，并更新 §10 的 @req 覆盖计数（gate C4 要求 54/54 逐条引用）。
3. 修改线协议类型 → 以 protocol.ts 为准；plugin.ts 只允许 re-export/import，不得重新声明（§9）。
4. P2 决策 CLEANUP/Q1–Q12 → 更新 plugin.ts 的策略钩子注释（@cleanup 单列）+ 本文件 §7。
5. P3 建立接口契约测试后，把 §2/§3 的 TBD-IF-PLUG-* 替换为实际测试名（保留可追溯注释）。
6. P4 Go 接口完成后，在本文件 §2 增加 “Go 符号” 列或在 INTERFACE-MAP 主表（跨域汇总）登记；Go 与 TS 接口差异必须显式记录，不得静默兼容。

## 9. 线协议 re-export（IF-IDX-08 对齐，INTERFACE-MAP-PROTOCOL §4.2）

| 旧符号/定义（本次变更前） | 变更后 | 类型来源 | 备注 |
|---|---|---|---|
| `export interface HttpHeader` | `export type { HttpHeader } from './protocol'` | protocol.ts §1 | 有序 header 对；plugin 原始 socket 使用 |
| `export declare const HTTP_STATUS` | `export { HTTP_STATUS } from './protocol'` | protocol.ts §1 | 只保留 101/200/403/404（protocol 常量表子集） |
| `export type Metres` | `export type { Metres } from './protocol'` | protocol.ts §0 → libs.ts | 单位别名委托 libs 权威 |
| `export type Seconds` | `export type { Seconds } from './protocol'` | protocol.ts §0 → libs.ts | 同上 |
| `export interface HttpRequest` | `export type { PluginHttpRequest } from './protocol'`；内部引用全部改名 | protocol.ts §2 | `HttpRequestHeaderBlock`→`PluginHttpRequestHeaderBlock` 同理 |
| `export interface HttpResponse` | `export type { PluginHttpResponse } from './protocol'`；内部引用全部改名 | protocol.ts §2 | status 允许 number（插件原始 socket） |
| `PLUGIN_CONSTANTS` 的 wire 上限字段（port/wsPushIntervalMs/snapshotIntervalMs/maxClientFrameBytes/wsKeyMaxBytes/requestHeaderMaxBytes/urlMaxBytes/staticPathMaxBytes/staticChunkBytes；另 bindAddress） | 字段类型改为 `typeof PLUGIN_PROTOCOL_LIMITS.x` | protocol.ts §2/§8 | 行为策略常量（press 队列/分段/mix 语义等）仍留在 plugin.ts |
| 行为类型（`HttpRequestReader`、`PluginHttpRouter`、`PluginHttpServer*`、`PressCommandParser`、`PressScheduler`、`InboundPressCommand` 等） | **保留在 plugin.ts** | plugin.ts | 与 wire schema 分层：parser 输出 `InboundPressCommand` ≠ wire `PressCommand`（protocol §8） |

**验证**：plugin.ts 只新增 1 个 runtime import（`PLUGIN_PROTOCOL_LIMITS`）+ 1 个 type import 组；不声明任何已在 protocol.ts 定义的同名类型（gate C4 复核）；`tsc --strict` 0 错。
**仍待其它 owner**：web.ts 94 符号、launcher.ts 6 符号 + InternalHttp*/HttpHeadersView、platform.ts Fraction/Percent（INTERFACE-MAP-PROTOCOL §4.1/4.3/4.4）。

## 10. @req / C5 标注覆盖（gate C4/C5 证据）

### 10.1 统计

| 项 | 目标 | 结果 |
|---|---|---|
| @req REQ 覆盖（gate C4） | REQ-PLUG 产品 REQ 54/54 | **54/54（100%）**，missing 0，tokenWarnings 0（cleanup 用 @cleanup 不产生 @req 警告） |
| @req 导出覆盖（C5 info） | 每个导出 1+ @req | **158/158**（0 缺失） |
| @req 方法覆盖 | 每个方法继承所属接口 REQ | **101/101**；@req 行合计 378（多 ID 逐条） |
| 方法纯度（@pure/@stateful） | 101/101 | **101/101（0 缺失）**：16 @pure（解析/格式化/编码类）+ 85 @stateful（端口/生命周期/IO 类） |
| @units required-set | gate 计 22 项 | **22/22（0 缺失）**；全文 @units 148 处（原 @unit 统一改写为 @units） |
| @coords required-set | 0 项 | 0/0（plugin 无坐标签名） |
| CLEANUP 单列 | 8 条候选，不计 required | **8/8**：`@cleanup REQ-PLUG-CLEANUP-01..08` 挂在 TelemetryReadinessReporter/WorkerSpawnerPort/ConfigSizePolicy/WebSocketStrictnessPolicy/StaticPathPolicy/ClientCapacityPolicy/ClientSocketPort/WebPressRelayPort |

### 10.2 CLEANUP 单列表（§3 J 组）

| CLEANUP | 当前行为/决策点 | 标注接口/类型 | P3 计划 |
|---|---|---|---|
| 01 “telemetry ready”误报 | ready 消息 vs server 启动失败 | TelemetryReadinessReporter、TelemetryReadyPolicy | TBD-PLUG-CL01 |
| 02 client 线程 spawn 失败无日志 | logger 记录 + 降级 | WorkerSpawnerPort、PluginLogger | TBD-PLUG-CL02 |
| 03 configuration/事件属性/帧大小无上限 | 上限策略 | ConfigSizePolicy、ConfigurationStore | TBD-PLUG-CL03 |
| 04 WS 宽松解析与 4 KiB 上限 | 严格度策略 | WebSocketStrictnessPolicy、WebSocketFrameCodec | TBD-PLUG-CL04 |
| 05 静态 URL 250 字符静默截断 | 截断/拒绝策略 | StaticPathPolicy、StaticFileResponder | TBD-PLUG-CL05 |
| 06 POSIX 客户端注册表 64 上限 | 容量/拒绝策略 | ClientCapacityPolicy、ClientRegistryPort | TBD-PLUG-CL06 |
| 07 Linux 无 SO_NOSIGPIPE 的 SIGPIPE 风险 | 信号安全策略 | ClientSocketPort、PlatformTraits | TBD-PLUG-CL07 |
| 08 “HTTP /input”契约命名修正 | press 只经 SRV WS | WebPressRelayPort、PressCommandTransport | TBD-PLUG-CL08 |

### 10.3 门禁命令/结果（本轮实测）

```
cd /Users/user_laptop/Workspace/ats-co-driver/src
node scripts/interface-gate.mjs --report-only --only=C1,C4,C5
```

| 检查 | 结果（plugin 文件视角） |
|---|---|
| C1 tsc compile | **PASS**（13 个接口文件全量 tsc；plugin.ts 0 diagnostics） |
| C4 @req coverage | **plugin 100%**（54/54，missing 0）；全局仍 FAIL 因其它域（build/launcher/platform/web/server 等）本任务范围外 |
| C5 annotations | **plugin 行全 0 缺失**（purity 0、units 0、coords 0、exports-without-@req 0）；全局仍 FAIL 因 web 281/parser/build 等其它域 |

**结论**：IF-IDX-03（plugin 0 @req/@units/纯度）在 plugin 文件侧关闭；C4/C5 的 plugin 行达到 PASS 条件。剩余 IF-IDX-08 由 web/launcher/platform owner 按 INTERFACE-MAP-PROTOCOL §4 执行。
