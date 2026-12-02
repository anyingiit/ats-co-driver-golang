# TRACEABILITY-TEL — REQ-TEL ↔ P1 测试 ↔ 接口锚点 ↔ P3 计划 映射

| 项目 | 值 |
|---|---|
| 状态 | 草案（P2 提前调研，2026-12-03，plugin agent）；**task-85 评审修订**：P0-006/P0-008/P1-017/018/019/020/021 状态见 §8 |
| 对应需求 | `docs/refactor/04-requirements/REQ-TEL.md`（61 条功能 REQ + 8 条 CLEANUP 候选 = 69 条） |
| 需求↔测试基线 | `docs/refactor/04-requirements/TRACEABILITY-PLUG.md`（插件侧 HARN 行号）；WP7 测试文件与报告（`reports/wp-7-app-server.md`） |
| 接口锚点 | `docs/refactor/05-interfaces/plugin.ts`（数据源/输入边界：ScsPlugin、PluginStateProvider、ServerPluginClientPort、WebPressRelayPort、TelemetryChannelName、PluginState、PRESS_POLICY 等）；server.ts 当前无 export，未来 server 接口见 §4（TBD） |
| 规则 | 每条 REQ 至少映射 1 个 P1 测试或说明证据缺口；每个 TEL 相关 WP7 用例都能映射到 REQ；P3 建立实际测试后回填 P3 列 |

## 0. 口径

- **WP7 测试**：`src/packages/apps/codriver/tests/server/*.test.ts`（集成测试：真实 server + fake plugin WS + fake dashboard；需真实 map，skipIf 守卫）。test 名称用「文件::用例标题」简写。
- **HARN**：P1-WP9 插件 harness 断言编号（见 TRACEABILITY-PLUG §1）：代表插件侧数据源契约，不是 server 行为本身。
- **P3**：`TBD-TEL-xxx` = 本文件新增的 P3 计划测试（clean-room Go server，用 fake plugin/dashboard 断言 REQ-TEL 行为）；P3 固化后替换为实际测试名。
- **接口锚点**：plugin.ts 现有符号可直接引用；server.ts 尚未抽出接口（WP7R 缺陷 1：无 export/close），未来 server 接口名在 §4 中以「未来」标注，待 P2 定稿（Q12）。
- **app-server 未确认项**：本文件 §6 汇总；对应 REQ 标注 @pending-app-server。

## 1. REQ → P1 测试 → 接口锚点 → P3 计划（69 条）

| REQ | 源码依据 | P1 测试证据 | 接口锚点 | P3 计划 |
|---|---|---|---|---|
| REQ-TEL-001 | SRV:66,618-646 | WP7 bootstrap-defaults「serves the web app…」；WP7 game-docs-default「reads the game folder…」；WP7 http-routes「serves /api/meta and /api/connect」 | ServerPluginClientPort（plugin.ts §9，边界）；未来 server 接口：PluginConnection（TBD） | TBD-TEL-001a |
| REQ-TEL-002 | SRV:628-636 | WP7 dlc-timers「ignores malformed plugin frames and keeps the last telemetry」；WP7 routing「feeds telemetry…」 | ServerTelemetryIngest.onFrame（未来 server 接口 TBD） | TBD-TEL-002a |
| REQ-TEL-003 | SRV:648-665,1329-1332,1860-1887,2297-2353 | WP7 routing「feeds telemetry…」；job-extra「reports missing delivery timing data…」；routing「handles telemetry without a speed channel…」 | TelemetryStateReader（未来）；PLUG 类型 TelemetryChannelName/PluginState | TBD-TEL-003a |
| REQ-TEL-004 | SRV:628-636,2214-2285,2354-2368 | WP7 routing/driving（间接，pos/arrived 时序） | 每帧管线（无独立接口） | TBD-TEL-004a |
| REQ-TEL-005 | SRV:617-646,2297-2353 | WP7 bootstrap-defaults（无插件启动）；WP7 http-routes「serves /api/meta and /api/connect」 | PluginConnectionState（未来）；state.connected | TBD-TEL-005a |
| REQ-TEL-006 | SRV:1747,1945,2214-2285 | WP7 suggestions「paused game … here null」 | GateConditions（未来）；state.here/paused | TBD-TEL-006a |
| REQ-TEL-007 | SRV:628-636,2290-2296,2351-2368 | WP7 http-routes「sends hello and 10 Hz state snapshots…」；WP7 routing（pos） | ingest/广播频率常量 | TBD-TEL-007a |
| REQ-TEL-008 | SRV:610-646 | 无直接（P1 无版本协商测试） | PluginProtocol（未来，PLUG/UIAPI 协同） | TBD-TEL-008a |
| REQ-TEL-009 | SRV:66,621-646 | 全部 WP7 遥测用例经 fake plugin WS；无 HTTP ingest 测试 | ServerPluginClientPort（plugin.ts §9） | TBD-TEL-009a |
| REQ-TEL-010 | SRV:610-617,2297-2353 | WP7 routing「feeds telemetry…」；WP7 http-routes（state.ch） | TELEMETRY_CHANNELS（plugin.ts）；TelemetryStateReader | TBD-TEL-010a |
| REQ-TEL-011 | SRV:648-660,2307,2356 | WP7 routing（lngLat/pos.h）；driving（位置驱动 reroute/arrive） | TruckPlacement（未来）；toLngLat（REQ-MAP） | TBD-TEL-011a |
| REQ-TEL-012 | SRV:654,1948,2161,2240,2263,2366,2823 | WP7 routing「handles telemetry without a speed channel…」；controls/driving 门控 | truckState.speed（未来） | TBD-TEL-012a |
| REQ-TEL-013 | SRV:1949-1950,2751-2793 | WP7 controls 引擎用例（4） | EngineState（未来） | TBD-TEL-013a |
| REQ-TEL-014 | SRV:661-665,1566-1567,2808-2825 | WP7 routing（fuelPct）；controls（加满/无容量/中止） | FuelState（未来） | TBD-TEL-014a |
| REQ-TEL-015 | SRV:1166-1183 | WP7 routing（damage）；job-extra（worst damage） | DamageInfo（未来）；PluginState.damage | TBD-TEL-015a |
| REQ-TEL-016 | SRV:1874-1877 | WP7 job-delivery（cargoDamage 12.3） | JobInfo.cargoDamage | TBD-TEL-016a |
| REQ-TEL-017 | SRV:1329-1332,1436-1448,1755 | WP7 job-delivery（timing）；job-extra（missing）；suggestions（rest timer） | ClockState（未来） | TBD-TEL-017a |
| REQ-TEL-018 | SRV:1133-1150,1333-1361,2386-2404 | WP7 job-delivery（ETA game/noNav）；job-extra（calibration）；dlc-timers（jobProgress GPS） | NavigationState（未来）；PluginState.nav/jobProgress | TBD-TEL-018a |
| REQ-TEL-019 | SRV:1403-1413 | WP7 job-delivery（rest/wait detail 部分） | LocalScale（未来） | TBD-TEL-019a |
| REQ-TEL-020 | SRV:1860-1887 | WP7 job-delivery「turns a job…」；job-extra「car_job market fallback」 | ConfigurationStore（plugin.ts）；JobInfo（未来） | TBD-TEL-020a |
| REQ-TEL-021 | SRV:1318-1324,2002-2032 | WP7 job-delivery「handles job updates…」 | JobIdentity（未来） | TBD-TEL-021a |
| REQ-TEL-022 | SRV:2335 | WP7 routing「events 6→5」 | PluginState.events；GameplayEventStateEntry（plugin.ts） | TBD-TEL-022a |
| REQ-TEL-030 | SRV:661-665,2308 | WP7 routing（fuelPct 40%/null）；suggestions（fuel low） | DerivedFuel（未来） | TBD-TEL-030a |
| REQ-TEL-031 | SRV:1166-1183,2309 | WP7 routing（25/engine）；job-extra（90/body） | DerivedDamage（未来） | TBD-TEL-031a |
| REQ-TEL-032 | SRV:1860-1887,2306 | WP7 job-delivery（job 字段）；job-extra（market） | DerivedJob（未来） | TBD-TEL-032a |
| REQ-TEL-033 | SRV:1318-1324,1327-1394,2336 | WP7 job-delivery（timing 全字段）；job-extra（null/窗口）；driving（clock zone） | DerivedTiming（未来） | TBD-TEL-033a |
| REQ-TEL-034 | SRV:309-358,2310-2315 | WP7 driving（AZ/NV/secondary 时区）；job-delivery（tz.here/dest） | TzResolver（未来）；REQ-MAP 数据 | TBD-TEL-034a |
| REQ-TEL-035 | SRV:2384-2404,2334 | WP7 job-delivery/job-extra/dlc-timers（jobProgress） | DerivedJobProgress（未来） | TBD-TEL-035a |
| REQ-TEL-036 | SRV:2370-2383,2331 | WP7 routing/driving（nav.progress 间接） | DerivedTripProgress（未来） | TBD-TEL-036a |
| REQ-TEL-037 | SRV:648-660 | WP7 routing「handles telemetry without a speed channel…」 | TruckState（未来） | TBD-TEL-037a |
| REQ-TEL-038 | SRV:1889-2000,2317 | WP7 suggestions「detects the Enter spots…」；needs-extra「moving/paused/standing」 | PlaceHere（未来）；REQ-MAP/PARSER 站点数据 | TBD-TEL-038a |
| REQ-TEL-039 | SRV:1132-1150,2280-2284 | WP7 job-delivery「learns ETA calibration…」；job-extra「skips off route & <5 min」 | EtaCalibration（未来） | TBD-TEL-039a |
| REQ-TEL-045 | SRV:2351,2297-2353 | WP7 http-routes「sends hello and 10 Hz state snapshots…」 | StatePublisher（未来）；REQ-UIAPI-103 | TBD-TEL-045a |
| REQ-TEL-046 | SRV:2354-2368 | WP7 routing（pos p/h/v、无 speed→0）；driving（位置驱动） | PositionPublisher（未来）；REQ-UIAPI-104 | TBD-TEL-046a |
| REQ-TEL-047 | SRV:1511,1741-1860,2280-2284 | WP7 needs-extra（5200 ms 后无建议）；suggestions 用例 | PeriodicChecks（未来）；REQ-UIAPI-136 | TBD-TEL-047a |
| REQ-TEL-048 | SRV:716-719,2214-2278 | WP7 driving（reroute 4 s/arrival 8 s）；routing（intermediate stop）；job-extra（arrival job） | ArrivalOffRouteTimers（未来）；REQ-NAV | TBD-TEL-048a |
| REQ-TEL-049 | SRV:2141-2210 | WP7 driving（early highway call）；voice-distances（final calls） | VoiceTimingInputs（未来）；REQ-NAV-037/038 | TBD-TEL-049a |
| REQ-TEL-055 | SRV:2297-2353 | WP7 http-routes/routing/job-delivery/driving/dlc-timers（state 字段） | PluginStateProvider（plugin.ts 对应）；REQ-UIAPI-103 | TBD-TEL-055a |
| REQ-TEL-056 | SRV:610-617,2302-2305,2335 | WP7 routing（ch/truck/game/events 透传） | PluginState/TelemetryStateReader | TBD-TEL-056a |
| REQ-TEL-057 | SRV:2297-2353 | WP7 routing（null 组合）；http-routes（首状态全 null） | PluginState（可空语义） | TBD-TEL-057a |
| REQ-TEL-058 | SRV:2832-2845,2297-2353 | WP7 http-routes（hello+state） | REQ-UIAPI-102/116 | TBD-TEL-058a |
| REQ-TEL-059 | SRV:2496-2560 | WP7 http-routes「serves /api/meta and /api/connect」 | REQ-UIAPI-001/002（无 server /state） | TBD-TEL-059a |
| REQ-TEL-060 | SRV:2741-2743,2843-2857 | WP7 controls「forwards raw dashboard button presses…」；http-routes「forwards dashboard presses…」 | WebPressRelayPort（plugin.ts §9）；REQ-UIAPI-113 | TBD-TEL-060a |
| REQ-TEL-061 | SRV:2751-2793,2859-2863 | WP7 controls 4 引擎用例 | REQ-UIAPI-114 | TBD-TEL-061a |
| REQ-TEL-062 | SRV:2791-2830,2865-2866 | WP7 controls 4 refuel + dlc-timers 2 计时用例 | REQ-UIAPI-115/112 | TBD-TEL-062a |
| REQ-TEL-063 | SRV:2741-2743,2757-2830,2844-2866 | WP7 bootstrap-defaults（无插件启动）；其余部分用例 | REQ-UIAPI-118/113 | TBD-TEL-063a |
| REQ-TEL-064 | SRV:2844-2866 | WP7 http-routes「tolerates malformed request bodies and WebSocket frames」 | REQ-UIAPI-113/131 | TBD-TEL-064a |
| REQ-TEL-070 | SRV:628-636 | WP7 dlc-timers「ignores malformed plugin frames…」 | TelemetryIngestFrame（未来）；PLUG §2.3 | TBD-TEL-070a |
| REQ-TEL-071 | SRV:628-636,2335,2356,2297-2353 | 无（P1 未覆盖，待 app-server 实测） | SchemaValidation（未来，CLEANUP-01） | TBD-TEL-071a |
| REQ-TEL-072 | SRV:621-646 | 无（P1 无重连测试） | ReconnectPolicy（未来） | TBD-TEL-072a |
| REQ-TEL-073 | SRV:2832,2844 | 无 | FrameLimits（未来） | TBD-TEL-073a |
| REQ-TEL-074 | SRV:617-646,2297-2353 | 无 | Watchdog（未来） | TBD-TEL-074a |
| REQ-TEL-075 | SRV:2297-2370,2289-2295 | WP7 全部用例稳定性（真实 map） | NFR 域 | TBD-TEL-075a |
| REQ-TEL-076 | SRV:66,2832-2834,2844-2866 | WP7 network/http-routes（无鉴权行为） | REQ-UIAPI-131/NFR | TBD-TEL-076a |
| REQ-TEL-077 | SRV:73-74,624-639,2228-2249,2273,2017,1761-1780,2825,2783 | WP7 controls/suggestions/job-delivery（日志文本） | REQ-NFR-OBS | TBD-TEL-077a |
| REQ-TEL-080 | PLUG §1.3/§2.3；SRV:610-665 | WP9 harness#11-16,17-39,49-72,85-100；WP7 各遥测用例 | plugin.ts（ScsPlugin/PluginStateProvider/ServerPluginClientPort） | TBD-TEL-080a |
| REQ-TEL-081 | UIAPI §2.4/§2.7/§0.3；SRV:2297-2353,2354-2368 | WP7 http-routes/routing/job-*/driving/dlc-timers | plugin.ts；REQ-UIAPI | TBD-TEL-081a |
| REQ-TEL-082 | NAV；SRV:2014-2285 | WP7 driving/job-delivery/suggestions/routing | REQ-NAV；建议逻辑 UIAPI-136 | TBD-TEL-082a |
| REQ-TEL-083 | BUG REQ-BUG-2-03/04/06；SRV:2354-2368,2297-2353 | 无（待修复） | plugin.ts ServerPluginClientPort（pos 扩展）；REQ-UIAPI-120 | TBD-TEL-083a/b |
| REQ-TEL-084 | SRV:56-65,309-358,1889-1942；REQ-MAP/PARSER | WP7 synthetic-map；game-docs-default | REQ-MAP/PARSER/PLAT | TBD-TEL-084a |
| REQ-TEL-085 | SRV 全文；WP7R | WP7 稳定性；WP7R 指标 — | REQ-NFR | TBD-TEL-085a |
| REQ-TEL-CLEANUP-01 | TEL-071；WP7R | 无（待 app-server 实测） | SchemaValidation/TelemetryIngestFrame | TBD-TEL-CL01 |
| REQ-TEL-CLEANUP-02 | TEL-074；WP7R | 无 | Watchdog/TelemetryFreshness | TBD-TEL-CL02 |
| REQ-TEL-CLEANUP-03 | TEL-073；SRV:2832 | 无 | FrameLimits | TBD-TEL-CL03 |
| REQ-TEL-CLEANUP-04 | TEL-072；SRV:640 | 无 | ReconnectPolicy | TBD-TEL-CL04 |
| REQ-TEL-CLEANUP-05 | TEL-056；SRV:2304-2305 | WP7 routing（当前透传行为） | state.ch/truck 裁剪策略（待决策） | TBD-TEL-CL05 |
| REQ-TEL-CLEANUP-06 | TEL-008；SRV:610-646 | 无 | PluginProtocol | TBD-TEL-CL06 |
| REQ-TEL-CLEANUP-07 | TEL-077；SRV:73-74 | WP7 日志文本部分 | TelemetryMetrics | TBD-TEL-CL07 |
| REQ-TEL-CLEANUP-08 | UIAPI-118；SRV:637-645,2297-2353 | WP7 bootstrap-defaults（无插件启动） | StaleRoutePolicy | TBD-TEL-CL08 |

## 2. WP7 测试文件 → REQ 映射

> 说明：WP7R 第 2 轮为 10 文件/60 用例；当前工作树已扩为 16 文件（grep it 约 80 条，含第 3 轮新增），最终以 WP7 报告为准。未列出的用例属其它域（UIAPI/NAV/PLAT/MAP），TEL 只在“遥测字段来源”范围内映射。

| 测试文件 | 用例数（当前树） | TEL 相关用例 → REQ-TEL | 其它归属 |
|---|---|---|---|
| bootstrap-defaults.test.ts | 1 | （无直接 TEL；无插件启动场景）REQ-TEL-005/063 证据 | REQ-PLAT/UIAPI-030 |
| controls.test.ts | 9 | 「forwards raw dashboard button presses with the hold clamp」→060/064；4 引擎用例→061/013；4 refuel 用例→062/014 | REQ-UIAPI-113/114/115 |
| dlc-timers.test.ts | 7 | 「ignores malformed plugin frames…」→070/002；refuel 计时 2 例→062；「job progress from GPS distance」→035/018 | REQ-MAP/UIAPI-134 |
| driving.test.ts | 4 | 「local game-clock zone…」→034；「reroutes after four seconds…」→048；「announces arrival…」→048；「early highway call…」→049 | REQ-NAV-037/038 |
| game-docs-default.test.ts | 1 | （无 TEL） | REQ-PLAT |
| http-routes.test.ts | 14 | 「sends hello and 10 Hz state snapshots…」→045/055/058；「forwards dashboard presses…」→060/064；「tolerates malformed…」→064/070；「serves /api/meta and /api/connect」→059 | REQ-UIAPI-001/002/102/103/104/113 |
| job-delivery.test.ts | 9 | 「turns a job into the destination…」→020/032/035；「computes delivery timing…」→033/034/039；「learns ETA calibration…」→039 | REQ-NAV-031/033/035/036 |
| job-extra.test.ts | 6 | 「missing delivery timing data…」→033；「car_job market fallback and worst damage…」→020/031；「skip ETA calibration…」→039 | REQ-NAV |
| needs-extra.test.ts | 6 | 「does not suggest anything while standing on an action spot」→006/038/047；「names stations…」→038 | REQ-UIAPI-136 |
| network.test.ts | 2 | （无 TEL） | REQ-UIAPI-029 |
| routing.test.ts | 11 | 「feeds telemetry…」→010-022/030-057；「handles telemetry without a speed channel…」→012/037/046；「intermediate stop reached」→048 | REQ-NAV-031/039 |
| suggestions.test.ts | 6 | fuel/rest/damage 建议用例 →030/031/017/038（输入）；paused here→006 | REQ-UIAPI-136/REQ-SUG |
| synthetic-map.test.ts | 2 | （无直接 TEL；map fixture） | REQ-MAP/GEN |
| voice-distances.test.ts | 2 | 「quarter/half/three-quarter mile final calls」「early highway call」→049（语音时机输入） | REQ-NAV-037 |

## 3. WP9 插件 harness 断言 → TEL 消费假设

| HARN 断言（主运行） | 插件侧保证 | TEL 对应 |
|---|---|---|
| #1-2 dlopen/exports | 4 个 SDK 入口可用 | 数据源存在性（REQ-TEL-009） |
| #7-8 版本协商 | 插件接受 1.00/1.01、input 1.00 | TEL 无版本协商（TEL-008） |
| #9-16 telemetry init/43 channel/4 event/类型/flags/18 值 | 43 channel 注册与值语义 | TEL-010/011-022 的输入矩阵 |
| #17-25 GET /state schema | 插件 state JSON 字段（game/paused/ch/cfg/events） | TEL-002/055/056/057（server 的输入结构） |
| #26-31 paused/cfg/gameplay events | event→JSON 规则 | TEL-006/020/022 |
| #34-39 全类型/config/事件上限 | JSON 序列化精度（%.4g 等） | TEL-003/015/031/033（数值精度契约） |
| #49-55 WS 握手/5 帧/64-bit 长度/≈60Hz/RST | 推流 ~60 Hz 全量 state；RST 安全 | TEL-001/007/045/046/058 |
| #56-72 入站帧边界 | 客户端帧解析限制（插件侧） | 与 TEL 无关（server 是客户端；方向相反） |
| #85-100 press/hold 时序 | 53 mix/hold 语义 | TEL-060/061/062/064（server 转发格式） |
| #101-108 re-init/端口释放 | 插件可重连/重初始化 | TEL-001/005（重连后的数据恢复） |
| mode home-fallback/home-unset | 插件用户根/日志 | 非 TEL（PLAT） |
| mode spawn-failure | 插件线程失败路径 | 非 TEL |

## 4. 接口锚点（plugin.ts 现有 + 未来 server 接口 TBD）

### 4.1 plugin.ts 现有锚点（可直接引用）

| 符号 | 用途（TEL） | 相关 REQ |
|---|---|---|
| ScsPlugin | 数据源生命周期（telemetry/input init/shutdown） | TEL-001/008/080 |
| PluginStateProvider / PluginState / ChannelStateEntry / ConfigurationStateEntry / GameplayEventStateEntry | 与 server 的 tel 结构/state 字段一一对应 | TEL-002/055/056 |
| TelemetryChannelName / TELEMETRY_CHANNELS | 43 channel 名称/类型/单位来源 | TEL-010/011-022 |
| ScsValue / ScsValueType | 插件 JSON 值的来源类型 | TEL-003 |
| WebSocketClientWorker / WebSocketFrameCodec / PressCommandParser / PressScheduler / PRESS_POLICY | 插件侧 WS 推流/入站 press 契约 | TEL-001/007/060/064 |
| ServerPluginClientPort（plugin.ts §9 边界） | server 侧连接/收帧/发 press 的契约占位 | TEL-001/005/009/060/063 |
| WebPressRelayPort（plugin.ts §9 边界） | dashboard→server press/action 转发契约占位 | TEL-060/061/062/064 |
| WebSocketStrictnessPolicy / ClientCapacityPolicy（策略钩子） | 与 TEL-CLEANUP/边界相关 | TEL-CLEANUP-03/05 |

### 4.2 未来 server 接口（待 P2 从 server.ts 抽出；Q12）

| 拟定接口 | 职责 | 相关 REQ |
|---|---|---|
| PluginConnection | WS 连接/重连/connected 状态 | TEL-001/005/072 |
| ServerTelemetryIngest | 收帧、替换 tel、schema 容错 | TEL-002/003/070/071 |
| TelemetryStateReader | 43 channel/config/events 读取 | TEL-010-022/080 |
| DerivedTelemetry | fuelPct/damage/job/timing/clockTz/jobProgress/tripProgress | TEL-030-039 |
| StatePublisher | 10 Hz state + 每帧 pos 广播 | TEL-045/046/055-059 |
| InputRelay | press/action→插件 WS；engine/refuel 状态机 | TEL-060-064 |
| TelemetryFreshness / Watchdog | stall/新鲜度/CLEANUP-02 | TEL-074/CL02 |

> server.ts 当前无 export/close（WP7R 缺陷 1），上述接口为 P2 建议命名；P2 定稿后更新本表并回填 plugin.ts 的 ServerPluginClientPort/WebPressRelayPort 关联说明。

## 5. 覆盖缺口与证据缺口

| 缺口 | 说明 | 处理 |
|---|---|---|
| WP7 覆盖率未达门禁 | WP7R 第 2 轮 lines 97.13%/branches 87.52%/functions 97.92%；第 3 轮进行中 | 以 WP7 最终轮数字与本映射为准（Q11） |
| 断线/重连场景 | WP7 无“插件断线后 state/pos/route 降级 + 重连恢复”用例 | TBD-TEL-005a/001a/072a；建议 WP7 第 3 轮补 |
| 合法 JSON 异常形状 | WP7 只测畸形 JSON 字符串（parse 失败）；未测合法但缺 ch/events/类型错 | TBD-TEL-071a；需 app-server 实测（Q1） |
| pos 去重/频率 | WP7 断言 pos 字段，未断言“相同 key 不重复发/停发” | TBD-TEL-046a |
| 10 Hz 节拍 | WP7 只断言“第二帧 3 s 内到达”，未断言 100 ms | TBD-TEL-045a |
| stall/watchdog | 无测试 | TBD-TEL-074a/CL02 |
| 入站帧大小/风暴 | 无测试 | TBD-TEL-073a/CL03 |
| 版本/协议协商 | 无实现无测试 | TBD-TEL-008a/CL06 |
| 输入 ack/失败反馈 | 无实现（UIAPI pending） | TBD-TEL-063a；Q10 |
| server 接口锚点 | server.ts 无 export；plugin.ts 的边界接口只是契约占位 | P2 抽接口（Q12）后回填 §4.2 |
| TEL 专属 P3 测试 | 当前 TBD-TEL-* 均未实现 | P3 按 §1 建 clean-room Go server 测试 |

## 6. 待 app-server 确认清单（对应 REQ-TEL §7 Q1-Q13）

| # | 待确认 | 影响的本文件条目 |
|---|---|---|
| Q1 | 合法 JSON 异常形状是否导致进程退出（最小复现） | TEL-071/CLEANUP-01；§5 |
| Q2 | state.game/paused 首帧前类型与省略语义 | TEL-055/056/057；UIAPI-103 |
| Q3 | pos.b/state.posBearing 字段名/缺失表示 | TEL-083；UIAPI-120 |
| Q4 | events 元素 schema 是否对外透传原样 | TEL-022/056 |
| Q5 | 断线后 route/nav 清空/stale | TEL-005/CLEANUP-08；UIAPI-118 |
| Q6 | server 无 HTTP /state 是否最终决定 | TEL-059 |
| Q7 | hello 是否加 protocolVersion | TEL-008/058；UIAPI-102 |
| Q8 | /api/connect.plugin 与 state.connected 一致性 | TEL-005/059 |
| Q9 | jobInfo 可选字段 undefined 省略是否可接受 | TEL-032/057 |
| Q10 | 输入 ack/失败反馈是否新增 | TEL-063；UIAPI-113-115 |
| Q11 | WP7 最终覆盖率数字与新增测试 | §1/§2 全部 P1 列 |
| Q12 | server.ts 是否改为可导出工厂/接口 | §4.2；plugin.ts 锚点 |
| Q13 | 建议选择逻辑归属（REQ-SUG vs UIAPI-136） | TEL-047/082 |

## 7. 维护规则

1. WP7 测试新增/重命名 → 更新 §2 与 §1 的 P1 列；WP7 最终覆盖率数字回填 §5。
2. app-server 对 Q1-Q13 的结论 → 更新 REQ-TEL 对应条目（去 @pending）与本文件 §6，并关闭 §5 缺口。
3. P3 建立 TBD-TEL-* 测试后 → §1 P3 列替换为实际测试名；新增接口契约测试同步 §4。
4. TEL 行为/公式变更 → 同步 REQ-TEL §2/§5 + 本文件 §1；只改测试不改需求视为不一致。
5. 与 UIAPI/NAV/PLUG 的边界变更 → 在 REQ 对应条目与 §4 双向链接更新。

## 8. P2 评审修订状态（task-85，2026-12-03）

| 评审 ID | 严重度 | 裁定/权威 | 本文件/REQ-TEL 处理 | 跨域 owner/剩余 |
|---|---|---|---|---|
| P0-006 pos.b/posBearing | P0 | ADR-006：pos.b 必填（真北 2 位小数）；posBearing 无位置省略（不输出 null）；h 保留 | REQ-TEL §2.7/§2.8、REQ-TEL-083、TRACE Q3 已改/关闭 | UIAPI-120/REQ-BUG-2 引用 ADR-006（UIAPI/BUG owner） |
| P0-008 state 字段权威 | P0 | REQ-UIAPI §2.4=wire 唯一权威；TEL 只记来源/生成；paused/game 首帧省略、truck 恒有 {}、game string、posBearing 省略、events schema=PLUG | REQ-TEL §0.5/§2.7/§2.8、TEL-055/056/057/081、TRACE Q2 已改/关闭 | UIAPI §2.4 回写（UIAPI owner） |
| P1-017 settings 双写 | P1 | settings schema/默认值权威=REQ-UIAPI §2.2；TEL 只读 | REQ-TEL §0.5/§2.1 引用声明 | WEB/UIAPI 删重复表（WEB/UIAPI owner） |
| P1-018 错误码/Go error 映射 | P1 | SDK 返回码=ABI；P4 Go 返回 error；CLI 退出码=ADR-013/REQ-BUILD | TEL 不定义退出码；仅 ingest 失败语义 | LAUNCH/PARSER/GEN/BUILD 汇总表（lead 定） |
| P1-019 插件端口测试例外 | P1 | 产品固定 25555；CODRIVER_PLUGIN_WS+TEST_MODE 为测试注入 | REQ-TEL §0.5：server 连接地址可注入（REQ-TEL-001 边界） | PLUG/NFR 登记（PLUG 已完成） |
| P1-020 events schema 权威 | P1 | 权威=REQ-PLUG §2.3 + REQ-PLUG-026（id/time/attr） | REQ-TEL §2.7 events 行、TEL-022/056、TRACE Q4 已改/关闭 | UIAPI §2.4 改引用（UIAPI owner） |
| P1-021 ready 行契约 | P1 | server stdout ready=REQ-LAUNCH/ADR-013；插件 game.log ready 是诊断（CLEANUP-01） | REQ-TEL §0.5：TEL 不定义 ready | LAUNCH/UIAPI 唯一 stdout 契约（LAUNCH owner） |

**仍待跨域**：UIAPI-120 引用 ADR-006、UIAPI §2.4 presence/type 回写、REQ-WEB settings 引用、ADR-013 退出码表进需求、REQ-NFR 测试例外登记。
