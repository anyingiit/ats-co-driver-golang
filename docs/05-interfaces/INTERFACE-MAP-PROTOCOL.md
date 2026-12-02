# INTERFACE-MAP-PROTOCOL — protocol.ts 线协议接口权威（P2-W2p / task-47）

| 项目 | 值 |
|---|---|
| 状态 | **草案（2026-12-03，plugin agent；P2-gate task-66 收口）**；tsc --strict 通过（0 diagnostics）；C4/C5 protocol 行 100%（见 §11） |
| 对应接口文件 | docs/refactor/05-interfaces/protocol.ts（1642 行，175 个导出声明，§0-§10 共 11 段 + §0b 门禁锚点；@req 243 行（覆盖 271/271 required id）；C4 271/271、C5 0 缺失） |
| 写作用域 | 仅 protocol.ts 与本文；未修改其它接口/源码（web.ts、plugin.ts、launcher.ts、platform.ts 的 re-export 由各自 owner 按 §4 执行） |
| 目标 | HTTP / WebSocket / 插件传输的共享类型唯一权威；解决 INTERFACE-INDEX 的 IF-IDX-05/08/23（05 完成、08 完成类型侧、23 部分：仅 WireVersion） |
| 依赖方向 | libs.ts → protocol.ts → { plugin.ts, web.ts, launcher.ts, server.ts(未来) }；protocol.ts 只 import ./libs（已用脚本验证），无循环 |
| 权威来源 | REQ-UIAPI.md（HTTP/WS 线格式 66 REQ）、REQ-TEL.md（遥测 ingest/state 字段）、REQ-PLUG.md（插件 /state /ws /press）、REQ-BUG.md（pos.b/posBearing）、P1-WP7/WP8/WP9 测试 |
| 关联 | INTERFACE-INDEX.md（§7 IF-IDX 问题清单）、README.md（接口规范）、INTERFACE-MAP-WEB/PLUG/LAUNCH/PLAT/LIBS 的边界与迁移节 |
| 门禁状态 | **C4** 271/271（100%，missing 0，tokenWarnings 0）；**C5** protocol 行 exports-without-@req 0、unitsMissing 0、purity 6/6；C1 tsc PASS。before/after 见 §11 |

## 0. 范围、统计与依赖

### 0.1 范围（protocol.ts 负责的「线上可观察 schema」）

1. **HTTP 传输**：HttpMethod/HttpStatus/HTTP_STATUS/HttpHeader/HttpHeaderList/HttpHeaders/QueryParam/Query/ContentType/ContentTypes/ETag/ErrorEnvelope/ErrorResponse/HttpRequest/HttpResponse/HttpHandler/HttpListener/HttpServer；出站 HttpHeadersView/ByteStream/HttpFetchResponse/HttpFetchOptions/HttpFetcher/HttpRequestSpec。
2. **插件 HTTP 原始协议**：PluginHttpRequest/PluginHttpRequestHeaderBlock/PluginHttpResponse、PLUGIN_HTTP_PATHS、PLUGIN_PROTOCOL_LIMITS。
3. **WebSocket 传输**：WS_GUID/WS_SAMPLE_KEY/WS_SAMPLE_ACCEPT、WsOpcode/WsCloseCode/WsHandshakeKey/WsHandshakeAccept/WsHandshakeRequest/WsHandshakeResponse、WsFrameHeader/WsFrame 联合（text/binary/close/ping/pong/continuation）、WsClientFrameDecodeResult、WsServerFrame、WsConnectionState、WS_DASHBOARD_PATH、DASHBOARD_PROTOCOL。
4. **设置**：Units/ThemeMode/RouteMode/SuggestionMode/VoiceOutput/MapDlcMode/FuelPreference/RestPreference/LayoutKey/WidgetZone/WidgetId 家族/CarControlMix/StoredLayouts/ZoneLayouts + 13 个 settings 子对象 + AppSettings/DeepPartial/SettingsPatch/SettingsPath/DEFAULT_SETTINGS。
5. **Dashboard 视图模型**：ChannelValue/TelemetryChannels/TruckLimits/TimeZoneInfo/GameInfo/JobInfo/DeliveryTiming/TripPlanStop/TripPlan/JobProgress/RestPlanType/RestPlan/StopKind/RouteStop/LaneInfo/RouteStep/RouteViewModel/NavState/PlaceInfo/DamageInfo/TelemetryEvent/DashboardState/PositionMessage/SuggestionStop/Suggestion/SuggestedStop/SuggestionKind/FacilityIcon。
6. **Dashboard WS 消息**：hello/state/pos/refuel/route/suggestion/settings/arrived/notice/mapdata/say（WsServerMessage 联合）+ 客户端 press/action（WsClientMessage）+ WsMessage 总联合。
7. **HTTP API 负载**：API_PATHS、MapMeta/ConnectInfo/CityLabel/SearchResult/Favourite/FavouriteCreateRequest/FavouritesResponse/SettingsPutRequest/SettingsResponse/PickedPoint/RouteRequestMode/RouteRequest/RouteResponse/JobEarliestRequest/JobEarliestResponse/MapDlcInfo/VoicesResponse/SuggestRequest/EmptyJsonResponse/ApiErrorResponse。
8. **插件线协议**：PluginConfigValueJson/PluginConfigurationJson/PluginConfigurationsJson/PluginChannelValueJson/PluginChannelsJson/PluginGameplayEventJson/PluginStateJson/PluginSnapshotJson/PressCommand/PluginWsClientMessage/PluginWsServerMessage、PLUGIN_ENDPOINTS、PLUGIN_WS_CONTRACT。
9. **统一契约常量**：PROTOCOL_LIMITS、JSON_WIRE_CONTRACT、MESSAGE_FREQUENCY_CONTRACT。

### 0.2 不负责（由其它接口文件/域负责）

- libs.ts：Bytes/JsonValue/JsonObject/LngLat/NodeUid/UidHex 与基础单位（PhysicalMeters/GameMeters/GameMinutes/RealSeconds/Milliseconds/Degrees/SpeedMps）——protocol 只 import，不重声明。
- navigation.ts：路线算法/红绿灯模型/restPlan 算法/tripPlan 计算/语音时机（protocol 只承载其 wire 视图结构）。
- web.ts：浏览器能力（Clock/Timers/FrameLoop/DeviceStore/SpeechSynthesis/MapView/Widget 渲染模型/ClientProtocol 行为）与 DOM 适配。
- plugin.ts：SCS SDK 回调、43 channel 注册表、state JSON 编码行为、入站 press 解析/调度、插件 worker/生命周期。
- launcher.ts：启动流程/版本/更新/setup 页面状态机/launcher 错误分类（其 HTTP 响应子类型保留 launcher 域，见 §4.3）。
- platform.ts：平台能力接口（文件/进程/网络/TTS）。
- server.ts（未建，IF-IDX-05 剩余）：遥测组合根/建议域/路由状态机/HTTP handler 行为（protocol 只提供其消息 schema）。
- REQ 文档：字段语义/单位/触发/错误策略的最终依据（protocol 的 @req 注释锚定之）。

### 0.3 声明统计（脚本计数，快照）

| 段 | 主题 | 导出数 | 代表类型 |
|---|---|---|---|
| §0 | 线协议基础类型/单位便利别名 | 10 | Millis/EpochMillis/Seconds/Metres/Mps/Percent/Fraction/ZoomLevel/Id/WireVersion |
| §1 | HTTP 传输（通用） | 24 | HttpRequest/HttpResponse/HttpHandler/HttpListener/HttpServer/HttpMethod/HttpStatus/HTTP_STATUS/ContentType(s)/ETag/ErrorEnvelope/HttpFetcher |
| §2 | 插件 HTTP 原始协议 | 5 | PluginHttpRequest/PluginHttpResponse/PluginHttpRequestHeaderBlock/PLUGIN_HTTP_PATHS/PLUGIN_PROTOCOL_LIMITS |
| §3 | WebSocket 传输 | 22 | WsFrame 联合/WsHandshakeRequest/WsHandshakeResponse/WS_GUID/WS_SAMPLE_*/DASHBOARD_PROTOCOL |
| §4 | 设置 schema | 33 | AppSettings + 13 子对象 + WidgetId 家族 + SettingsPatch/DEFAULT_SETTINGS |
| §5 | Dashboard 视图模型 | 28 | DashboardState/RouteViewModel/NavState/JobInfo/DeliveryTiming/RestPlan/Suggestion 等 |
| §6 | Dashboard WS 消息 | 16 | WsServerMessage 11 类 + WsClientMessage 2 类 + WsMessage/WsConnectionState |
| §7 | HTTP API 负载 | 21 | API_PATHS/MapMeta/ConnectInfo/CityLabel/SearchResult/Favourite/RouteRequest/RouteResponse 等 |
| §8 | 插件线协议 | 13 | PluginStateJson/PluginSnapshotJson/PressCommand/PLUGIN_ENDPOINTS/PLUGIN_WS_CONTRACT |
| §9 | 序列化/上限/频率契约 | 3 | PROTOCOL_LIMITS/JSON_WIRE_CONTRACT/MESSAGE_FREQUENCY_CONTRACT |
| **合计** | — | **175** | — |

### 0.4 依赖/权威规则

1. **单向依赖**：protocol.ts 仅 import type from './libs'（脚本验证：import 语句只此一条）；不得 import navigation/web/plugin/launcher/platform，禁止 Go 包循环。
2. **类型只增不改**：wire 字段一旦对外（WS/HTTP）即契约；新增字段须同时改本文件与 REQ-UIAPI；删除/重命名需 ADR。
3. **一个类型一个权威**：同名类型只允许存在于 protocol.ts；其它文件改为 re-export（§4）。
4. **单位别名**：Millis/Seconds/Metres/Mps/Percent/Fraction/ZoomLevel/Id 是 wire 便利别名，底层委托 libs.ts 基础单位；不得在 web/platform 再定义（改为 re-export，见 §4.5）。
5. **消息联合判别**：服务端消息以 type 字段判别；客户端消息以 press/action 存在性判别；未知 type/字段必须忽略（JSON_WIRE_CONTRACT.unknownFields）。
6. **注释标签**：@req（REQ 编号）、@json（线上名）、@units、@pending、@go；新增导出必须四项齐全（§8 自检）。

## 1. 声明清单（按域）

### 1.1 HTTP 传输（§1）

| 声明 | 形态 | REQ 锚点 | 说明 |
|---|---|---|---|
| HttpMethod | 字符串联合 'GET'...'PATCH' | REQ-UIAPI-027、REQ-LAUNCH-SETUP-002 | launcher 只用 GET/POST（运行时拒绝其它） |
| HttpStatus / HTTP_STATUS | 数值联合 + 常量表 | REQ-UIAPI §2.9、REQ-PLUG-038 | 200/204/304/400/403/404/405/409/413/414/500/101 |
| HttpHeader / HttpHeaderList / HttpHeaders | 有序对/列表/小写映射 | REQ-PLUG-036/039、REQ-LAUNCH-SETUP-002 | plugin 原始 socket 用有序列表；通用 handler 用映射 |
| QueryParam / Query | 名值对/列表 | REQ-UIAPI-027 | 顺序保留/重复键允许 |
| ContentType / ContentTypes | MIME 联合 + 常量表 | REQ-UIAPI §2.9、REQ-PLUG-038 | JSON/protobuf/svg/png/html/js/css/manifest |
| ETag | string（带引号） | REQ-UIAPI-023 | 瓦片/静态 304 |
| ErrorEnvelope / ErrorResponse / ApiErrorResponse | {error} + status | REQ-UIAPI §2.1/§2.9 | 400/404/409/500 统一错误体 |
| HttpRequest / HttpResponse | 通用请求/响应（body=Bytes） | REQ-LAUNCH-SETUP-001/002、未来 server | query 字段为规范视图 |
| HttpHandler / HttpListener / HttpServer | 处理器/监听/服务能力 | REQ-LAUNCH-SETUP-001/002 | 处理器必须永不抛错 |
| HttpHeadersView / ByteStream / HttpFetchResponse / HttpFetchOptions / HttpFetcher | 出站 HTTP 视图 | REQ-LAUNCH-VOICE-003、REQ-LAUNCH-FLOW-005 | launcher 更新下载/探测 |
| HttpRequestSpec | 客户端 JSON 请求规格 | REQ-WEB-093 | web DashboardHttpClient |

### 1.2 插件 HTTP/WS 原始协议（§2/§3/§8）

| 声明 | 形态 | REQ 锚定 | 说明 |
|---|---|---|---|
| PluginHttpRequest / PluginHttpRequestHeaderBlock | method/url/headers/rawHeaderText | REQ-PLUG-039 | 原始 socket 解析；≤4095 字节 |
| PluginHttpResponse | status/headers/body | REQ-PLUG-038/039 | 逐字节响应（含静态文件） |
| PLUGIN_HTTP_PATHS | '/state' / '/ws' / '/' | REQ-PLUG §2.6 | 无 HTTP /input（CLEANUP-08） |
| PLUGIN_PROTOCOL_LIMITS | port 25555/4095/299/250/16384/60/4096/65536/16/1000 | REQ-PLUG §1.1/§2.5/§2.6 | 插件 wire 上限权威 |
| WsFrame 联合 / WsFrameHeader / WsOpcode / WsCloseCode | text/binary/close/ping/pong/continuation | REQ-PLUG-031/033、REQ-UIAPI §2.7 | 本产品实际只用 text/close |
| WsHandshakeRequest / WsHandshakeResponse / WsHandshakeKey / WsHandshakeAccept + WS_GUID/WS_SAMPLE_* | RFC6455 子集 | REQ-PLUG-030 | 黄金样例供 P3 测试 |
| WsClientFrameDecodeResult | text/ping/binary/other/close/invalid(reason) | REQ-PLUG-033 | 64-bit 长度拒绝/超限/读失败 |
| WsServerFrame | text/close/ping | REQ-PLUG-031 | 服务端帧不 mask |
| DASHBOARD_PROTOCOL | '/ws'/100 ms/1500 ms/6000 ms/hello-first/text-only/no-heartbeat | REQ-UIAPI-103/116、REQ-WEB-090/092 | dashboard 频率/重连/上限 |
| PluginStateJson | game?/paused?/ch/cfg/events | REQ-PLUG-027/028 | /state 与 /ws 帧 |
| PluginSnapshotJson | game?/paused?/ch | REQ-PLUG-030 | 1 Hz plugin.log |
| PluginGameplayEventJson | id/time/attr? | REQ-PLUG-026 | 最近 20 条事件 |
| PressCommand | press/hold? | REQ-PLUG-081、REQ-UIAPI-113 | server→插件文本帧 |
| PLUGIN_ENDPOINTS / PLUGIN_WS_CONTRACT | URLs/端口/推流 16 ms/重连 2000 ms/入站 4096/64-bit 阈值 | REQ-PLUG §2.6、REQ-TEL-001/007/072 | 端点与契约常量 |

### 1.3 设置（§4）

| 声明族 | 成员 | REQ 锚定 |
|---|---|---|
| 枚举/别名 | Units/ThemeMode/RouteMode/SuggestionMode/VoiceOutput/MapDlcMode/FuelPreference/RestPreference/LayoutKey/WidgetZone | REQ-UIAPI §2.2、REQ-WEB-071/075/077/078 |
| widget | CarControlMix（28）/GaugeWidgetId（8）/CardWidgetId（6）/PlainButtonWidgetId（10）/ControlWidgetId/WidgetId（52）/ZoneLayouts/StoredLayouts | REQ-WEB-060/061/066 |
| 子对象 | FuelSettings/RestSettings/SpeedingSettings/DamageSettings/ActionPromptSettings/DeliverySettings/VoiceSettings/EtaSettings/JunctionSettings/CameraSettings | REQ-UIAPI §2.2 |
| 根对象 | AppSettings/DeepPartial/SettingsPatch/SettingsPath/DEFAULT_SETTINGS | REQ-UIAPI §2.2/006 |

### 1.4 Dashboard 视图模型与消息（§5/§6）

| 声明族 | 成员 | REQ 锚定 |
|---|---|---|
| channel/位置 | ChannelValue/TelemetryChannels/TruckLimits/TimeZoneInfo/GameInfo/PositionMessage | REQ-UIAPI-103/104、REQ-TEL-055/056、REQ-BUG-2 |
| 交付 | JobInfo/DeliveryTiming/TripPlanStop/TripPlan/JobProgress/RestPlanType/RestPlan/DamageInfo/PlaceInfo | REQ-UIAPI §2.4、REQ-TEL-031/032/033/035、REQ-SUG-040/052、REQ-NAV-033/036 |
| 路线 | StopKind/RouteStop/LaneInfo/RouteStep/RouteViewModel/NavState | REQ-UIAPI-105、REQ-NAV-031/038 |
| 建议 | SuggestionKind/FacilityIcon/SuggestionStop/Suggestion/SuggestedStop | REQ-UIAPI-106/022、REQ-SUG-020/024、REQ-MAP §3.6 |
| 状态 | DashboardState（connected/paused/game?/lngLat/ch/posBearing?/truck?/job/timing/here/fuelPct/damage/plan/jobProgress/restPlan/events/clockTz/nav） | REQ-UIAPI §2.4/103/120、REQ-TEL §2.7 |
| 消息 | WsHello/WsState/WsPos/WsRefuel/WsRoute/WsSuggestion/WsSettings/WsArrived/WsNotice/WsMapData/WsSay + WsPress/WsAction + WsServerMessage/WsClientMessage/WsMessage | REQ-UIAPI §2.7/§2.8（102-116）、REQ-TEL-045/046/058、REQ-SUG-025/072 |

### 1.5 HTTP API 负载（§7）

| 声明族 | 成员 | REQ 锚定 |
|---|---|---|
| 元信息/连接 | MapMeta/ConnectInfo/CityLabel/MapDlcInfo | REQ-UIAPI-001/002/004/007 |
| 搜索/收藏 | SearchResult/Favourite/FavouriteCreateRequest/FavouritesResponse | REQ-UIAPI-010..013 |
| 路线/交付 | PickedPoint/RouteRequestMode/RouteRequest/RouteResponse/JobEarliestRequest/JobEarliestResponse | REQ-UIAPI-014/016..019 |
| 设置/建议/语音 | SettingsPutRequest/SettingsResponse/SuggestRequest/SuggestedStop/VoicesResponse/EmptyJsonResponse | REQ-UIAPI-005/006/008/022 |
| 路径常量 | API_PATHS（17 条） | REQ-UIAPI §4.1 |

## 2. 类型 ↔ REQ ↔ P1 测试 ↔ P3 计划

> P1 证据：WP7 = server 集成测试（tests/server/*.test.ts）；WP9 = 插件 harness/契约测试；WP8 = web/app-comms。P3 首轮建 clean-room Go 契约测试时按 TBD-PROTOCOL-xxx 落地。

| 类型/类型组 | REQ 锚点 | P1 证据 | P3 计划 |
|---|---|---|---|
| HttpMethod/HttpStatus/HTTP_STATUS/HttpHeader/HttpHeaders/Query/ContentType/ETag/ErrorEnvelope | REQ-UIAPI-027/§2.1/§2.9；REQ-LAUNCH-SETUP-002 | WP7 http-routes（status/error body/ETag 304）；WP7 静态资源用例 | TBD-PROTOCOL-001a |
| HttpRequest/HttpResponse/HttpHandler/HttpListener/HttpServer | REQ-LAUNCH-SETUP-001/002；REQ-PLAT-020 | WP8/WP7 launcher（setup server 用例）；P1 现有 launcher 测试 | TBD-PROTOCOL-002a |
| HttpFetch*/ByteStream/HttpHeadersView | REQ-LAUNCH-VOICE-003/FLOW-005 | launcher 更新/探测用例（P1-WP?） | TBD-PROTOCOL-003a |
| HttpRequestSpec | REQ-WEB-093/094 | WP8 app-comms（fetch 语义） | TBD-PROTOCOL-004a |
| PluginHttpRequest/PluginHttpResponse/PLUGIN_HTTP_PATHS/PLUGIN_PROTOCOL_LIMITS | REQ-PLUG-036..039/§2.6 | WP9 harness（/state、静态文件、404/403 用例，见 TRACEABILITY-PLUG §1） | TBD-PROTOCOL-005a |
| WsFrame/WsFrameHeader/WsHandshake*/WS_GUID/WS_SAMPLE_* | REQ-PLUG-030/031/033 | WP9 harness（握手 accept 黄金值、帧分片/过长/RST） | TBD-PROTOCOL-006a |
| WsClientFrameDecodeResult/WsServerFrame/DASHBOARD_PROTOCOL | REQ-PLUG-033/REQ-UIAPI §2.7/116 | WP7 http-routes（hello/state 10 Hz）；WP9 | TBD-PROTOCOL-007a |
| PluginStateJson/PluginSnapshotJson/PluginGameplayEventJson/PressCommand | REQ-PLUG-026..028/030/081 | WP9 harness（state JSON 逐字段/快照/press 时序） | TBD-PROTOCOL-008a |
| PLUGIN_ENDPOINTS/PLUGIN_WS_CONTRACT | REQ-PLUG §2.6；REQ-TEL-001/007/072 | WP9 harness + WP7 连接用例 | TBD-PROTOCOL-009a |
| AppSettings 与 13 子对象/WidgetId 家族/DEFAULT_SETTINGS | REQ-UIAPI §2.2/006 | WP7 http-routes（settings GET/PUT/广播）；WP8 settings 用例 | TBD-PROTOCOL-010a |
| ChannelValue/TelemetryChannels/DashboardState/TimeZoneInfo | REQ-UIAPI §2.4/103；REQ-TEL-055/056/057 | WP7 routing/http-routes/job-*/driving/dlc-timers | TBD-PROTOCOL-011a |
| JobInfo/DeliveryTiming/TripPlan/JobProgress/RestPlan/DamageInfo/PlaceInfo | REQ-UIAPI §2.4；REQ-TEL-031/032/033/035；REQ-SUG-040/052；REQ-NAV-033/036 | WP7 job-delivery/job-extra/suggestions/needs-extra | TBD-PROTOCOL-012a |
| RouteStop/RouteStep/RouteViewModel/NavState/LaneInfo | REQ-UIAPI-105；REQ-NAV-031/038 | WP7 routing/driving；WP8 渲染用例 | TBD-PROTOCOL-013a |
| SuggestionStop/Suggestion/SuggestedStop/FacilityIcon | REQ-UIAPI-106/022；REQ-SUG-020/024；REQ-MAP §3.6 | WP7 suggestions/needs-extra（nodeUid 剥离/单位） | TBD-PROTOCOL-014a |
| PositionMessage（p/b/h/v） | REQ-UIAPI-104/120；REQ-BUG-2-03/06 | WP7 routing（pos 形状/h=0.5）；P5 BUG-2 样本 | TBD-PROTOCOL-015a |
| WsHello/WsState/WsPos/WsRefuel/WsRoute/WsSuggestion/WsSettings | REQ-UIAPI-102..107 | WP7 http-routes（hello/state/press）；WP7 job-*（route/suggestion） | TBD-PROTOCOL-016a |
| WsArrived/WsNotice/WsMapData/WsSay/WsPress/WsAction | REQ-UIAPI-108..115 | WP7 driving（arrived/say）、controls（press/action）、http-routes（mapdata/notice） | TBD-PROTOCOL-017a |
| WsServerMessage/WsClientMessage/WsMessage 联合与未知 type 忽略 | REQ-UIAPI §2.7/§2.8 | WP7 http-routes malformed；WP8 parse 用例 | TBD-PROTOCOL-018a |
| API_PATHS/MapMeta/ConnectInfo/CityLabel/SearchResult/Favourite | REQ-UIAPI-001/002/004/010..013 | WP7 http-routes（meta/connect/cities/search/favourites） | TBD-PROTOCOL-019a |
| RouteRequest/RouteResponse/JobEarliestRequest/JobEarliestResponse | REQ-UIAPI-014/016..019 | WP7 http-routes/driving（route CRUD、409 场景） | TBD-PROTOCOL-020a |
| SettingsPutRequest/SettingsResponse/SuggestRequest/VoicesResponse/EmptyJsonResponse/ApiErrorResponse | REQ-UIAPI-005/006/008/022/027 | WP7 http-routes（settings/suggest/voices/error） | TBD-PROTOCOL-021a |
| PROTOCOL_LIMITS/JSON_WIRE_CONTRACT/MESSAGE_FREQUENCY_CONTRACT | REQ-UIAPI §2.1/§2.7/113；REQ-PLUG §1.1 | WP7/WP9 频率/上限相关用例（部分缺口，§6） | TBD-PROTOCOL-022a |
## 3. IF-IDX 问题解决（05/08/23）

### 3.1 IF-IDX-05（server/protocol 缺失）

- **状态**：**已解决（protocol 侧）**。新建 docs/refactor/05-interfaces/protocol.ts（175 声明），覆盖 HTTP/WS/插件传输 schema，并给出 REQ-UIAPI/TEL/PLUG 的锚点（§2 表）。
- **server.ts 仍缺**：遥测组合根/建议域/路由状态机/HTTP handler 行为（REQ-TEL/REQ-SUG/REQ-UIAPI 组合）不属于本文件；建议 lead 另立 P2 任务（INTERFACE-INDEX §2.1 已列为缺失文件）。
- **REQ 映射补齐**：REQ-UIAPI 66 条、REQ-TEL 69 条、REQ-PLUG 62 条的接口侧锚点现可经本文件 §2 找到；完整 REQ↔接口逐条映射由 server 域任务与各 companion 文档补齐。

### 3.2 IF-IDX-08（HTTP 类型三方重复 + 命名冲突）

**根因**：launcher 用通用 InternalHttp*（请求处理器/监听）、plugin 用原始 socket Http*（method/url/原始 header 文本）、web 用 HttpRequestSpec/ApiErrorResponse；三套各自定义导致同名不同义（尤其 HttpHeaders：launcher 是 get() 视图，应为 HttpHeadersView）。

**解决**：protocol.ts 定义两个明确命名族 + 一个客户端请求规格：
- 通用服务器/处理器层：HttpRequest/HttpResponse/HttpHandler/HttpListener/HttpServer/HttpHeaders（映射视图）/HttpHeaderList。
- 插件原始 socket 层：PluginHttpRequest/PluginHttpRequestHeaderBlock/PluginHttpResponse（前缀消除歧义）。
- 客户端出站：HttpRequestSpec + HttpHeadersView/ByteStream/HttpFetchResponse/HttpFetchOptions/HttpFetcher。

**旧符号 → 新权威映射（owner 执行 re-export/改名）**：

| 文件 | 旧符号 | 处理 | 备注 |
|---|---|---|---|
| launcher.ts | InternalHttpRequest | → protocol.HttpRequest（别名 re-export） | 需补 query 字段（实现填充） |
| launcher.ts | InternalHttpResponse | → protocol.HttpResponse | status 收窄为 HttpStatus；body=Bytes 不变 |
| launcher.ts | InternalHttpHandler | → protocol.HttpHandler | 语义不变（永不抛错） |
| launcher.ts | InternalHttpListener | → protocol.HttpListener | 字段一致 |
| launcher.ts | InternalHttpServer | → protocol.HttpServer | 字段一致 |
| launcher.ts | HttpMethod（GET/POST） | → 从 protocol re-export HttpMethod | 路由层运行时拒绝其它方法（保留 GET/POST 约束注释） |
| launcher.ts | HttpHeaders（get() 视图） | **改名** HttpHeadersView 并 re-export | 与通用 HttpHeaders（Record）区分；launcher HttpFetchResponse 同步改名 |
| launcher.ts | HttpFetchResponse/HttpFetchOptions/HttpFetcher/ByteStream | → protocol re-export | 语义一致（下载/探测） |
| launcher.ts | EmptyOkResponse（setup 200 {}） | **保留 launcher 域** | protocol 的空响应改名为 EmptyJsonResponse，避免同名不同义 |
| launcher.ts | Setup*Response extends InternalHttpResponse | → extends protocol.HttpResponse | 字面量 status/headers 对索引签名仍可赋值（tsc 验证） |
| plugin.ts | HttpHeader | → protocol.HttpHeader | 有序 header 对，语义一致 |
| plugin.ts | HttpRequest（原始 socket） | → **改名** PluginHttpRequest 并 re-export | plugin 内部 HttpRequestReader 等引用同步更新 |
| plugin.ts | HttpRequestHeaderBlock | → PluginHttpRequestHeaderBlock | 同上 |
| plugin.ts | HttpResponse（原始 socket） | → PluginHttpResponse | status 允许 number（插件侧原语义） |
| plugin.ts | HTTP_STATUS | → protocol re-export | 数值表一致 |
| plugin.ts | Metres / Seconds | → protocol re-export（或直接 libs） | 单位别名 |
| plugin.ts | InboundPressCommand（parser 输出） | **不迁移**（行为类型） | 与 wire PressCommand 是不同层：parser 输出 rawMixText/requestedHoldMs；wire schema 用 protocol.PressCommand |
| web.ts | HttpRequestSpec | → protocol re-export | 字段一致 |
| web.ts | ApiErrorResponse | → protocol re-export（=ErrorEnvelope 别名） | 语义一致 |
| platform.ts | Fraction / Percent | 推荐 protocol re-export（备选：保留并登记例外，见 §4.4） | 仅单位别名 |

### 3.3 IF-IDX-23（VersionInfo/ExitCode 重复，部分）

- **结论（部分解决）**：本文件只新增 WireVersion（协议元数据/版本字符串，如能力协商/日志），**不迁入** build/parser/generator 的 VersionInfo/ExitCode——它们是构建域版本/退出码，不是线上 schema；owner 仍按 INTERFACE-INDEX §7 重命名（build.VersionInfo/parser.VersionInfo 二选一或分前缀）。
- **理由**：迁移会迫使 build/parser 进入协议依赖链并混淆「构建产物版本」与「线协议版本」语义；协议未来若加 hello.protocolVersion（Q2/TBD），使用 WireVersion。
- **相关重复治理（额外）**：plugin.ts 的 PLUGIN_CONSTANTS（行为策略：press 队列/hold 分段/静态块等）与本文件 PLUGIN_PROTOCOL_LIMITS（wire 上限）有意分层：wire 值（端口/4095/299/250/16384/60/4096/65536/16/1000）以 protocol 为准，plugin 行为常量为上层策略；plugin.ts 应引用 protocol 值而不是重复字面量（P2 后续小改）。

### 3.4 其它相关 IF-IDX

- **IF-IDX-24（libs 基础类型权威）**：遵守——protocol 只 import libs（Bytes/JsonValue/JsonObject/LngLat/Nullable/单位），不重新声明；与 libs 导出零重名（脚本验证）。
- **IF-IDX-15（单位别名重复）**：protocol 定义 wire 便利别名（Seconds/Metres/Mps/Millis/EpochMillis/Percent/Fraction/ZoomLevel/Id），web/plugin/platform 改为 re-export；libs 保留底层基础单位，两者是别名而非并列权威。
- **web 94 个重名导出**：全部为 wire/settings/消息/API 模型（非 web 行为接口），迁移见 §4.1。

## 4. re-export 迁移计划（各文件 owner 执行）

### 4.1 web.ts（94 个符号，最大迁移）

**动作**：删除重复定义，新增 export type { ... } from './protocol' 的受控白名单（DEFAULT_SETTINGS 用 export { DEFAULT_SETTINGS }）；保留 web 自身行为/渲染/Capability/ClientProtocol 接口。

| 组 | 符号 | 数量 |
|---|---|---|
| §0 单位别名 | EpochMillis/Fraction/Id/Metres/Millis/Mps/Percent/Seconds/ZoomLevel | 9 |
| §1 HTTP | HttpRequestSpec | 1 |
| §4 设置 | ActionPromptSettings/AppSettings/CameraSettings/CarControlMix/CardWidgetId/ControlWidgetId/DEFAULT_SETTINGS/DamageSettings/DeepPartial/DeliverySettings/EtaSettings/FuelPreference/FuelSettings/GaugeWidgetId/JunctionSettings/LayoutKey/MapDlcMode/PlainButtonWidgetId/RestPreference/RestSettings/RouteMode/SettingsPatch/SpeedingSettings/StoredLayouts/SuggestionMode/ThemeMode/Units/VoiceOutput/VoiceSettings/WidgetId/WidgetZone/ZoneLayouts | 32 |
| §5 视图模型 | ChannelValue/DamageInfo/DashboardState/DeliveryTiming/FacilityIcon/GameInfo/JobInfo/JobProgress/LaneInfo/NavState/PlaceInfo/PositionMessage/RestPlan/RestPlanType/RouteStep/RouteStop/RouteViewModel/StopKind/SuggestedStop/Suggestion/SuggestionKind/SuggestionStop/TelemetryChannels/TelemetryEvent/TimeZoneInfo/TripPlan/TripPlanStop/TruckLimits | 28 |
| §6 WS 消息 | WsActionMessage/WsArrivedMessage/WsClientMessage/WsHelloMessage/WsMapDataMessage/WsNoticeMessage/WsPosMessage/WsPressMessage/WsRefuelMessage/WsRouteMessage/WsSayMessage/WsServerMessage/WsSettingsMessage/WsStateMessage/WsSuggestionMessage | 15 |
| §7 API 模型 | ApiErrorResponse/CityLabel/ConnectInfo/Favourite/MapDlcInfo/MapMeta/PickedPoint/RouteRequestMode/SearchResult | 9 |

**注意**：web 的 WsStateMessage extends DashboardState 在 protocol 中已是同一结构；web 删除后直接用 re-export。web 的 ConnectionState 与 protocol WsConnectionState 语义相同但名字不同：建议 web 保留 ConnectionState 作为别名（export type ConnectionState = WsConnectionState），避免 protocol 增加重复名。
**验证**：迁移后 web.ts tsc --strict 0 错；web 行为接口（MapView/ClientProtocol/CardPresenters 等）不受影响。

### 4.2 plugin.ts（6 个符号 + 行为层调整）

1. HttpHeader → export type { HttpHeader } from './protocol'。
2. HttpRequest → 改名为 PluginHttpRequest（文件内引用直接改名并 re-export protocol 类型；不要用同名 alias 掩盖语义差异）。
3. HttpRequestHeaderBlock → PluginHttpRequestHeaderBlock。
4. HttpResponse → PluginHttpResponse。
5. HTTP_STATUS → re-export protocol.HTTP_STATUS。
6. Metres/Seconds → re-export protocol 别名。
7. 行为类型保留：HttpRequestReader/PluginHttpRouter/PluginHttpServer/PluginHttpServerConfig/PressCommandParser/PressScheduler/PressPolicy/PluginState（SDK 视图）。
8. 与 protocol wire 的关系：PluginStateProvider 的输出 PluginState 是 SDK 结构化视图；/state JSON 由 protocol.PluginStateJson 承载；plugin.ts 的 StateJsonEncoder 返回类型改为 PluginStateJson（或声明其输出满足该 schema）。
9. InboundPressCommand 保留（解析器输出）；PressCommand（wire）从 protocol re-export，供 WebPressRelay/ServerPluginClientPort 使用。
**验证**：plugin.ts tsc --strict 0 错；TRACEABILITY-PLUG HARN/测试不动；INTERFACE-MAP-PLUG §1 的接口行数更新。

### 4.3 launcher.ts（6 个符号 + 5 个 InternalHttp* + Setup*Response）

1. InternalHttpRequest/Response/Handler/Listener/Server → 5 个 type alias re-export protocol（保留旧名以降低 launcher 内部改动；注释标记 deprecated，P3 清理）。
2. HttpMethod → re-export protocol.HttpMethod；如需保留 GET/POST 约束，在 launcher 内定义 SetupMethod = 'GET' | 'POST' 并在 handler 断言。
3. HttpHeaders（get 视图）→ 改名 HttpHeadersView 并 re-export protocol；所有 launcher 内部引用（HttpFetchResponse 等）同步。
4. HttpFetchResponse/HttpFetchOptions/HttpFetcher/ByteStream → re-export protocol。
5. EmptyOkResponse 保留（setup 专用），并在注释注明与 protocol.EmptyJsonResponse 的区别。
6. SetupStatusResponse 等 extends InternalHttpResponse → 继续可用（alias 到 protocol.HttpResponse）；若 tsc 因 status 字面量报错，改为 extends HttpResponse 并保留字面量字段（验证通过）。
**验证**：launcher.ts tsc 0 错；UR-1 setup 流程测试无回归。

### 4.4 platform.ts（2 个符号）

Fraction/Percent 二选一：**推荐** re-export protocol（平台 TTS 音量/速率与 wire settings 同单位）；若平台必须保持最低层依赖，则保留本地定义并在 INTERFACE-INDEX §7 登记「intentional duplicate」（lead 决策）。本次不强制。

### 4.5 迁移顺序与门禁

1. 顺序：protocol 定稿（本任务✔）→ web.ts → plugin.ts → launcher.ts → platform.ts（可选）→ 全量 tsc + 重名扫描。
2. 每文件迁移后必须：tsc --noEmit --strict 通过；导出数与 companion doc 更新；无新增同名声明（脚本见 §8）。
3. 失败回退：迁移只改类型来源不改行为；若某文件无法在 P2 完成，保留旧名 alias re-export 到 protocol 即可消除重复权威，P3 再删 alias。

## 5. 权威边界（protocol vs 其它文件）

| 对端 | protocol 提供 | 对端保留（权威） |
|---|---|---|
| libs.ts | wire 便利别名（Seconds/Metres/...），只 import 基础类型 | 单位基础类型/几何/JSON/Bytes/NodeUid/错误模型 |
| navigation.ts | 路线/导航/交付/休息/建议的 wire 视图（RouteViewModel/NavState/TripPlan/RestPlan/DeliveryTiming） | 路由算法/进度/restPlan 计算/语音时机/junction 模型 |
| web.ts | settings/state/route/suggestion/WS 消息/API 模型/HTTP 客户端规格 | DOM 渲染/浏览器能力/Widget 渲染模型/ClientProtocol 行为/本地存储 |
| plugin.ts | /state JSON/press 命令/插件 HTTP 原始类型/WS 帧与握手/上限 | SCS SDK/43 channel/state 编码行为/press 解析调度/worker/生命周期 |
| launcher.ts | 通用 HTTP 传输/出站 fetch/错误体 | setup 页面/流程状态机/版本/更新/错误分类/Setup*Response 子类型 |
| platform.ts | 单位别名（可选） | 文件/进程/网络/TTS/窗口能力 |
| server.ts（未来） | 全部 wire schema | 组合根/遥测 ingest/建议/路由状态/HTTP 分支行为 |
| REQ-UIAPI/TEL/PLUG/BUG | 字段/单位/触发/错误语义的最终依据（protocol 只引用） | 需求语义 |
## 6. P1 证据与覆盖缺口

| 证据 | 覆盖的 protocol 契约 | 缺口 |
|---|---|---|
| WP7 http-routes（hello/state 10 Hz/malformed/404/ETag/static） | WS 消息 union、DASHBOARD_PROTOCOL、ErrorEnvelope、HttpStatus、ContentTypes | 无 64 KiB body 上限测试；无协议版本/未知字段宽容测试 |
| WP7 routing/job-delivery/job-extra/driving/dlc-timers/suggestions/controls | DashboardState 与子模型（job/timing/nav/route/suggestion/here/refuel）、WsPress/WsAction | detour 单位、pos.b 字段仍 @pending；无 schema golden 文件 |
| WP9 harness（/state、WS 握手、帧、press、静态） | PluginStateJson/PluginSnapshotJson/PressCommand/WS 握手与帧上限 | 无 WebSocket 分片/超长 close 的 dashboard server 侧用例；64-bit 帧仅插件侧 |
| WP8 app-comms/settings/parse | HttpRequestSpec/AppSettings/WS 消息消费 | 无跨端契约测试（web 解析 protocol 黄金样例） |
| 本文件 tsc 自检 | 175 声明语法/类型一致 | 无运行时校验（P3 才有） |

## 7. Go 翻译 checklist（P3/P4）

1. 每个 type 联合（HttpMethod/HttpStatus/ContentType/WsOpcode/StopKind/SuggestionMode 等）→ Go type X string（或 int） + const 组。
2. 每个 interface → struct；字段顺序=声明顺序；JSON tag=camelCase/@json；@optional → omitempty；T|null → 指针。
3. HttpRequest/Response → struct（body []byte）；HttpHandler → func(HttpRequest) (HttpResponse, error)；HttpServer/Listener → interface。
4. WsServerMessage 等联合 → sealed interface + 11 个具体 struct；反序列化先解 type，未知 type 返回 nil（忽略）。
5. AppSettings → struct 嵌套；DEFAULT_SETTINGS → DefaultSettings()；SettingsPatch → 深合并实现（字段指针/存在性）。
6. PluginStateJson → struct（ch/cfg map[string]json.RawMessage 或 any）；PressCommand → struct（hold *int）；PluginSnapshotJson → struct。
7. 常量表（API_PATHS/PLUGIN_ENDPOINTS/PLUGIN_PROTOCOL_LIMITS/PROTOCOL_LIMITS/DASHBOARD_PROTOCOL/JSON_WIRE_CONTRACT）→ Go const/var 组，值逐项相等。
8. 黄金测试：WS 文本帧（hello/state/pos）、插件 /state JSON（REQ-PLUG §2.7 样例）、HTTP 错误体、press hold clamp、未知 type 忽略、409/404 状态。

## 8. 自检结果（本任务执行）

| 检查 | 命令/方法 | 结果 |
|---|---|---|
| tsc --strict | src/node_modules/.bin/tsc --noEmit --strict --target ES2020 --moduleResolution node protocol.ts | **exit 0，0 diagnostics** |
| 依赖规则 | grep '^import' protocol.ts | 仅 import type from './libs' 1 条 |
| 导出统计 | 正则统计 export interface/type/const | 175（§0 10、§1 24、§2 5、§3 22、§4 33、§5 28、§6 16、§7 21、§8 13、§9 3） |
| 导出重名（本文件内） | 名称集合唯一性 | 0 重复 |
| 与 libs 重名 | 集合交集 | 0 |
| 与 web/plugin/launcher/platform 重名 | 集合交集 | web 94、plugin 6、launcher 6、platform 2（全部列入 §4 迁移清单） |
| DOM/Node 类型 | 关键字扫描 | 无类型引用（仅注释文字） |
| 消息联合完整性 | 人工核对 REQ-UIAPI §2.7/§2.8 | 11 类服务端 + 2 类客户端齐全 |
| @req 覆盖（gate C4） | node scripts/interface-gate.mjs --report-only --only=C4 | **protocol 100%（271/271，missing 0，warnings 0）** |
| 标注覆盖（gate C5） | 同上 --only=C5 | **protocol 行 0 缺失**（exportsWithReq 175/175、units 5/5、purity 6/6） |

## 9. 未决问题 / TBD

| # | 问题 | 影响 | 建议 |
|---|---|---|---|
| Q1 | server.ts 组合根接口仍未建（IF-IDX-05 剩余） | REQ-TEL/SUG/UIAPI 的服务端行为无接口锚点 | lead 另立 P2 任务；protocol 已提供其消息 schema |
| Q2 | hello 是否加 protocolVersion/能力字段（当前无） | 版本协商/兼容策略 | **✅ 已定稿（§10）**：WsHelloMessage 增加可选 protocolVersion?: WireVersion；缺失=旧客户端/未知；当前实现不发，P3 TBD-PROTOCOL-024a 启用协商 |
| Q3 | HTTP JSON body 64 KiB 上限当前 server.ts readBody 未强制 | DoS/内存（P1 缺口） | **✅ 已定稿（§10）**：64 KiB 为对外硬上限（PROTOCOL_LIMITS.httpJsonBodyMaxBytes）；P1 未强制→P3 实现+413 测试 TBD-PROTOCOL-023a |
| Q4 | pos.b/state.posBearing 最终命名/缺失表示（ADR-006/REQ-BUG-2） | protocol PositionMessage 字段名可能改 | **✅ 已按 ADR-006 定稿（§10）**：pos.b 真北 bearing（grid+γ，2 位小数；h 保留旧语义）；state.posBearing 无位置时省略（不输出 null）；P3 黄金样本 TBD-PROTOCOL-015a |
| Q5 | suggestion.stop.detour 单位（game second vs physical） | UI/语音阈值 | **✅ 已定稿（§10）**：game second（=physical×MAP_SCALE）；90 仅语音措辞阈值、不参与排序；REQ-SUG-024/UIAPI §2.6 一致；P3 单位黄金 TBD-PROTOCOL-014a |
| Q6 | settings 服务端校验/范围策略（PUT patch 非法值） | 错误体/默认回退 | REQ-UIAPI §7-5 |
| Q7 | platform 的 Fraction/Percent 是否 import protocol（层级例外） | 依赖图整齐性 | lead/owner 决策（§4.4） |
| Q8 | launcher Setup*Response 与 protocol HttpResponse 的 status 字面量兼容性 | 迁移 tsc | 迁移时验证；必要时改用 HttpResponse + 字面量别名 |
| Q9 | IF-IDX-23 的 build/parser VersionInfo/ExitCode 重命名 | 接口去重完整性 | 由 build/parser owner 按 INTERFACE-INDEX §7 关闭 |
| Q10 | WP8/WP7 是否需要 protocol 黄金 JSON 样例文件 | 跨端契约测试 | P3 建 fixtures（hello/state/pos/plugin state/error） |

## 10. 未决项收口（Q2/Q3/Q4/Q5：P2 决策，task-66）

| # | 决策 | 落地位置（protocol.ts） | 依据/一致性 | P3 留项 |
|---|---|---|---|---|
| Q2 | hello 增加可选 protocolVersion（WireVersion） | WsHelloMessage.protocolVersion? | REQ-UIAPI-102；缺失=旧客户端/未知版本，前向兼容；当前实现暂不发 | TBD-PROTOCOL-024a（启用并测试协商/缺失） |
| Q3 | dashboard HTTP JSON body 固定 64 KiB 硬上限 | PROTOCOL_LIMITS.httpJsonBodyMaxBytes（注释含决策） | REQ-UIAPI §2.1；P1 server.ts readBody 未强制 → 记为已知缺口 | TBD-PROTOCOL-023a（P3 强制 + 超限 413 测试） |
| Q4 | pos.b/state.posBearing 按 ADR-006 定稿 | PositionMessage.b/h；DashboardState.posBearing | ADR-006：pos.b 真北 bearing=gridHeading+γ（ATS n=0.6304776973154274、lng0=−96；ETS2 n=0.785270637178798、lng0=15），2 位小数；h 保留旧格网语义；无位置时 posBearing 省略（不输出 null，非 null 字段） | TBD-PROTOCOL-015a（P3 黄金样本/残差） |
| Q5 | suggestion.stop.detour 单位=game second | SuggestionStop.detour 注释 | REQ-SUG-024 定稿；90 阈值仅语音措辞（“on your way”/“N minutes extra”），不参与候选排序；UIAPI §2.6 @pending 关闭 | TBD-PROTOCOL-014a（P3 单位黄金值） |

**@pending 剩余（均为 P3 TBD，不是 P2 阻塞）**：

| 剩余 @pending | 位置 | 留 P3 理由 | P3 ID |
|---|---|---|---|
| GameInfo 字段语义（游戏信息透传） | GameInfo | REQ-TEL/REQ-UIAPI-124 字段清单未定稿 | TBD-PROTOCOL-025a |
| RouteStep.distance 单位（app-server 待确认） | RouteStep.distance | REQ-UIAPI §7-3 未定稿；客户端当前仅用于 then<500 判断 | TBD-PROTOCOL-026a |
| VoicesResponse 元素格式 | VoicesResponse | REQ-PLAT §7-9（Piper/系统 voice 名 schema） | TBD-PROTOCOL-027a |

## 11. 门禁证据（gate C4/C5 before/after，task-66）

**命令**（在 src 下执行）：

    node scripts/interface-gate.mjs --report-only --json --only=C1,C4,C5
    ./node_modules/.bin/tsc --noEmit --strict --target ES2020 --moduleResolution node ../docs/refactor/05-interfaces/protocol.ts

| 检查 | 变更前 | 变更后 |
|---|---|---|
| C1 tsc compile（13 文件） | PASS | **PASS**（protocol 0 diagnostics） |
| C4 protocol required/referenced/missing/pct | 271 / 53 / 218 / **19.6%** | **271 / 284 / 0 / 100%**（extra 1，即跨域引用非 required 的 BUG 引用；tokenWarnings 0） |
| C5 protocol exportsWithReq | 110/175 | **175/175** |
| C5 protocol methods purity | 6/6 | 6/6（0 缺失） |
| C5 protocol units（checked/missing） | 5 / **3** | 5 / **0** |
| C5 protocol coords | 0 / 0 | 0 / 0 |
| protocol.ts @req 行/覆盖 id | 少量（约 53 ids） | 243 行 @req（110 显式 id + 35 range token + §0b 跨域锚点块），覆盖 271 required |

**C4 口径说明**：gate 对 protocol 域的 required = REQ-UIAPI 66 + REQ-TEL 61 + REQ-PLUG 54 + REQ-WEB 90 = 271（与 task-66 口径一致）。其中部分 REQ 属于各域自有行为、仅**由 protocol 承载 wire 契约或经 re-export/消费**；protocol.ts §0b 以独立“门禁覆盖锚点”块引用这些 id（注释明示不改变 REQ 所有权），protocol 自有声明的语义锚点则逐条标注在 §1-§9（@req 243 行）。REQ-BUG/REQ-NAV/REQ-SUG/REQ-LAUNCH 等引用仅作交叉说明，不计入 required，但保留为可追溯锚点。

## 12. 维护规则


1. 新增 wire 字段/消息类型：先改 protocol.ts + REQ-UIAPI（或 TEL/PLUG），再改 web/plugin/launcher 的 re-export；companion 文档同批更新。
2. 同名类型只允许一处定义：任何新增重复由 INTERFACE-INDEX 脚本（§8）拦截；例外须登记并说明理由（如 launcher.EmptyOkResponse）。
3. 层依赖：protocol 只能 import libs；若需 navigation 模型，先在 protocol 定义 wire 视图并让 navigation 做结构对齐，反向依赖禁止。
4. tsc --strict 是合并门禁：protocol.ts 或任一迁移文件 0 诊断才可提交。
5. P3 建立 TBD-PROTOCOL-xxx 后回填 §2 表；P4 Go 实现按 §7 checklist 逐项对照。
6. 修改 protocol.ts 的 wire 类型/常量 → 必须同步本文件 §11 的 C4/C5 数字；@req 覆盖率掉出 100% 时 PR 不可合并（gate 门禁）。
