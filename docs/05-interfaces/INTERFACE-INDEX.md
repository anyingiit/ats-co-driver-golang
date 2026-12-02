# INTERFACE-INDEX — P2 接口索引、跨域去重与统一约定

| 项目 | 值 |
|---|---|
| 状态 | 快照刷新（2026-12-03T04:10，nav agent；任务 task-53） |
| 作用 | P2 接口层总索引：文件/域职责/权威类型/重复冲突/依赖方向/统一约定/门禁 G1-G15/问题清单 |
| 输入 | docs/refactor/05-interfaces/*.ts（13 个接口文件）、INTERFACE-MAP-*.md（13 个追踪文档）、README.md、API-SURFACE.generated.md、ADR-001..012、REQ-* 需求文档 |
| 方法 | 脚本扫描导出声明/@req/注释标签/import 链 + 全量 tsc + scripts/interface-gate.mjs（C1-C6）+ 人工核对高风险同名定义 |
| 门禁命令 | <code>cd src && node scripts/interface-gate.mjs --report-only</code>（本轮输出摘要见 §6/§8） |
| 写作用域 | 仅本文件；不修改任何接口文件，问题见 §7 由 lead 分配 |

## 1. 文件总表（快照 2026-12-03T04:10）

| 文件 | 域 | 行数 | 导出声明 | @req 域计数 | 注释标签族 | companion doc | 跨文件 import（权威方向） |
|---|---|---|---|---|---|---|---|
| libs.ts | 基础库（基础类型权威） | 1206 | 112 | LIB13 / GEN14 / MAP7 / PARSER8 / CLEANUP4 / NAV3 / NFR1 | A + @json/@go | INTERFACE-MAP-LIBS.md | 无（不依赖任何域） |
| map-data.ts | map/parser JSON 数据 schema（唯一权威） | 983 | 88 | 0（ADR-009 数据 schema 豁免 @req） | units/json | INTERFACE-MAP-MAPDATA.md | 无 |
| platform.ts | 平台差异 | 1215 | 81 | PLAT166 / LAUNCH21 | A（含 units/coords/pure/stateful） | INTERFACE-MAP-PLAT.md | ./libs |
| navigation.ts | 导航域 | 1991 | 214 | NAV207 / MAP34 | A | INTERFACE-MAP-NAV.md | ./libs、./map-data（均 import + re-export） |
| map.ts | 地图/瓦片域 | 1364 | 177 | MAP160 / NAV2 | A + json/pending | INTERFACE-MAP-MAP.md | ./navigation（54 名 + re-export 55 名） |
| protocol.ts | HTTP/WS/插件传输协议（线格式权威） | 1397 | 175 | UIAPI47 / WEB17 / LAUNCH9 / NAV8 / PLUG5 / TEL2 / SUG1 | A + json/go/pending | INTERFACE-MAP-PROTOCOL.md | ./libs |
| web.ts | Web UI 客户端（渲染/交互；线格式迁移中） | 3054 | 296 | WEB396 / UIAPI5 | B（缺 @pure/@stateful） | INTERFACE-MAP-WEB.md | 无（应 import protocol/navigation/map/libs） |
| plugin.ts | SCS 插件域（C++ 契约） | 2142 | 165 | 0（仅 @thread/@ownership/@contract） | 自定义 | INTERFACE-MAP-PLUG.md | 无（应 import libs/platform/protocol） |
| launcher.ts | 启动器 | 1383 | 134 | LAUNCH251 / PLAT1 | A（含纯/状态/单位） | INTERFACE-MAP-LAUNCH.md | ./libs、./platform |
| parser.ts | 打图 parser | 1904 | 151 | PARSER282（gate C4 100%） | A + json/pending | INTERFACE-MAP-PARSER.md | ./map-data（import + re-export） |
| generator.ts | 打图 generator | 1810 | 287 | GEN274 / MAP33 / BUG4 | A | INTERFACE-MAP-GEN.md | 无（应 import libs/map-data/nav/map） |
| build.ts | 构建/打包 | 1028 | 102 | BUILD108 | A + go/default | INTERFACE-MAP-BUILD.md | 无（应 import libs/platform） |
| server.ts | server 组合接口 | 804 | 53 | UIAPI52 / TEL11 / SUG7 / NAV6 / PLUG5 / MAP4 / PLAT2 / NFR1 | A + json/pending | INTERFACE-MAP-SERVER.md | ./libs、./navigation、./map、./platform、./plugin、./web、./map-data（re-export 4 域） |
| **合计** | 13 域 | **20281** | **2035** | — | — | 13/13 | 15 条 import 边（无环，gate C0） |

缺失接口文件：无（libs/map-data/protocol/server 均已补齐；REQ-BUILD 的 TRACEABILITY-BUILD.md 缺失见 C6，不属接口文件）。
注释标签族：A（标准 @req/@units/@coords/@pure/@stateful 等）11 个文件；B（缺纯度/状态语义）web.ts；自定义 plugin.ts（无标准 @req/@units/@coords/@pure）。

## 2. 域职责与权威类型表

### 2.1 领域职责（P2 边界）

| 域 | 职责 | 文件 | 主要 REQ |
|---|---|---|---|
| 基础库 | 基础类型权威（Position/LineString/XZ/LngLat/NodeUid/单位/Json/Bytes/FileSource/错误模型/日志/io 读写） | libs.ts | REQ-LIB（13）/交叉 |
| 数据 schema | map/parser JSON 数据唯一权威（Node/Road/Prefab/City/Country/Ferry/POI/枚举/MapData/DefData/编码规则） | map-data.ts | REQ-PARSER OUT/DEF/SEC + REQ-MAP-003..019/021 |
| 平台差异 | 文件系统/进程/HTTP server/浏览器/语音/Piper/时钟/游戏目录/安装器 | platform.ts | REQ-PLAT |
| 导航 | 路由键/路线生成/步骤/maneuver/搜索/导航会话/ETA/语音/junction/事件状态机 | navigation.ts | REQ-NAV-001..055 |
| 地图/瓦片 | 产物/构建/瓦片/DLC/尺度/MapLibre/地图 HTTP API/启动加载 | map.ts | REQ-MAP-001..052 |
| 协议 | HTTP/WS/插件传输线格式（客户端↔server、server↔plugin） | protocol.ts | REQ-UIAPI-101..120/REQ-PLUG |
| Web UI | 渲染/交互/客户端模型（线格式应引用 protocol.ts，当前仍重声明） | web.ts | REQ-WEB-001..090 |
| 插件 | C++ 插件生命周期/遥测/输入/日志（TS 侧契约） | plugin.ts | REQ-PLUG-001..054 |
| 启动器 | 启动窗口/流程/构建阶段/版本/插件更新/setup 状态/错误分类 | launcher.ts | REQ-LAUNCH-001..074 |
| parser | .scs/SII/PMG/PPD/DDS/def/sector/装配/输出；数据 schema 已 re-export map-data | parser.ts | REQ-PARSER-001..273 |
| generator | 12 子命令/图构建/GeoJSON/roundabouts/spritesheet | generator.ts | REQ-GEN-001..105 |
| 构建 | esbuild/Bun/产物矩阵/许可/版本/安装/CI | build.ts | REQ-BUILD |
| server 组合 | 启动/插件桥/遥测 ingest/路线/建议/语音/仪表盘/控制/持久化 | server.ts | REQ-UIAPI 66 + REQ-TEL 61 + REQ-SUG 61 + 交叉 |

### 2.2 权威类型表（现状与迁移状态）

| 类型组 | 权威文件 | 消费/re-export 现状 | 剩余迁移 |
|---|---|---|---|
| 基础类型（单位/坐标/几何/NodeUid/Json/Bytes/FileSource/错误模型） | libs.ts | navigation.ts 已 re-export；platform.ts import；protocol.ts import；launcher.ts import | web/plugin/builder/generator/parser 仍部分重声明（见 §3） |
| map/parser JSON 数据 schema（Node/Road/.../枚举/MapData/DefData） | map-data.ts | navigation.ts re-export 27 类型；parser.ts import + re-export | generator.ts 仍声明 41+6+2 个（IF-IDX-27） |
| 导航模型/服务（NavigationRoute/RouteStep/Maneuver/Junction 等） | navigation.ts | server.ts re-export；protocol/web 仍有 16 个重复（IF-IDX-26） | web/protocol 应 import navigation 或迁 protocol 的 wire 类型 |
| 地图产物/瓦片/DLC/HTTP/style | map.ts | server.ts re-export；navigation?（无） | — |
| HTTP/WS 线格式（AppSettings/DashboardState/WsServerMessage/...） | protocol.ts（新） | server.ts re-export protocol? 当前 server 从 web re-export（IF-IDX-28 迁移中） | web.ts 71 个重复（IF-IDX-26） |
| 仪表盘客户端模型/渲染 | web.ts | server.ts re-export 客户端类型 | web 应引用 protocol/navigation/map/libs |
| 平台能力 | platform.ts | launcher.ts import | generator/build/plugin 仍重声明部分（IF-IDX-07/13） |
| 插件协议/帧/按键盘 | plugin.ts | protocol.ts 仍重声明 Http 4 个（IF-IDX-08/28） | plugin 应引用 protocol/libs/platform |
| 启动器状态 | launcher.ts | — | — |
| parser 内部算法 | parser.ts | re-export map-data | 3 个 POI 重声明（IF-IDX-17） |
| generator 内部算法 | generator.ts | — | 41+ 个 map-data 重声明（IF-IDX-27） |
| 构建/打包 | build.ts | — | Clock/ExitCode/VersionInfo 等（IF-IDX-09/23） |
| server 组合 | server.ts | 引用各域 | — |

原则：一个类型只有一个声明点；跨域只允许“权威 → import/re-export → 消费方”单向依赖；re-export 兼容只允许指向权威文件。

## 3. 重复/冲突清单（快照：191 个同名声明，34 个文件组合）

> 检测口径：同一导出名在 ≥2 个接口文件被声明（interface/type/enum/const/function/class）。import/re-export 不计。由 interface-gate.mjs C2 复核（duplicateNames=191 fileCombos=34 allowed=0）。

### 3.1 全量分组表

| 文件组合 | 数量 | 名称 |
|---|---|---|
| protocol + web | 71 | ActionPromptSettings, ApiErrorResponse, AppSettings, CameraSettings, CarControlMix, CardWidgetId, ChannelValue, CityLabel, ConnectInfo, ControlWidgetId, DEFAULT_SETTINGS, DamageInfo, DamageSettings, DashboardState, DeepPartial, DeliverySettings, EpochMillis, Favourite, FuelPreference, FuelSettings, GameInfo, GaugeWidgetId, HttpRequestSpec, Id, JobInfo, JobProgress, LaneInfo, LayoutKey, MapDlcInfo, MapMeta, Millis, Mps, NavState, PickedPoint, PlaceInfo, PlainButtonWidgetId, PositionMessage, RestPreference, RouteMode, RouteRequestMode, RouteStop, RouteViewModel, SettingsPatch, SpeedingSettings, StopKind, StoredLayouts, SuggestedStop, Suggestion, SuggestionKind, SuggestionMode, SuggestionStop, TruckLimits, WidgetId, WidgetZone, WsActionMessage, WsArrivedMessage, WsClientMessage, WsHelloMessage, WsMapDataMessage, WsNoticeMessage, WsPosMessage, WsPressMessage, WsRefuelMessage, WsRouteMessage, WsSayMessage, WsServerMessage, WsSettingsMessage, WsStateMessage, WsSuggestionMessage, ZoneLayouts, ZoomLevel |
| generator + map-data | 41 | Achievement, Building, Cargo, City, CityArea, CompanyItem, Country, Curve, Cutscene, DlcGuard, Ferry, FerryConnection, FerryItem, ItemType, LaneSpeedClass, MapArea, MapAreaColor, MapData, MapOverlayType, MapPoint, MileageTarget, Model, ModelDescription, NavCurve, Node, PolygonMapPoint, Prefab, PrefabDescription, Road, RoadLook, RoadMapPoint, RoadType, Route, Sign, SignDescription, SpawnPointType, TrafficSemaphoreType, TrajectoryItem, Trigger, WithPath, WithToken |
| navigation + protocol + web | 16 | DeliveryTiming, EtaSettings, JunctionSettings, RestPlan, RestPlanType, RestSettings, RouteStep, SearchResult, TelemetryChannels, ThemeMode, TimeZoneInfo, TripPlan, TripPlanStop, Units, VoiceOutput, VoiceSettings |
| generator + navigation | 9 | Direction, DlcGuardCatalog, GraphData, MPH_TO_MPS, Neighbor, Neighbors, RoundaboutDesc, RoundaboutExit, ServiceArea |
| generator + libs + map-data | 6 | GameMeters, ItemUid, MapDataKey, MapKind, NodeUid, Radians |
| launcher + protocol | 6 | ByteStream, HttpFetchOptions, HttpFetchResponse, HttpFetcher, HttpHeaders, HttpMethod |
| generator + libs | 5 | FileSource, FocusOptions, ForceSecretOverride, GeoJsonFeatureCollection, MappedData |
| plugin + protocol | 4 | HTTP_STATUS, HttpHeader, HttpRequest, HttpResponse |
| map-data + parser | 3 | BasePoi, FacilityPoi, RoadPoi |
| generator + map | 2 | MapGeoJsonConverter, SPRITE_PIXEL_RATIO |
| generator + map-data + parser | 2 | LabeledPoi, Poi |
| libs + parser | 2 | PhysicalMeters, RealSeconds |
| libs + map-data | 2 | MapMeters, UnitHeading |
| platform + protocol + web | 2 | Fraction, Percent |
| build + libs + map + parser + plugin | 1 | Bytes |
| build + generator | 1 | ExitCode |
| build + platform + web | 1 | Clock |
| build + parser | 1 | VersionInfo |
| generator + libs + web | 1 | LngLat |
| generator + libs + map-data + web | 1 | Degrees |
| generator + map-data + parser + protocol + web | 1 | FacilityIcon |
| generator + libs + map-data + map + web | 1 | JsonValue |
| generator + libs + map-data + map | 1 | JsonPrimitive |
| generator + platform + plugin | 1 | FileSystemPort |
| generator + platform | 1 | ProcessRunner |
| generator + plugin + protocol + web | 1 | Seconds |
| libs + parser + plugin + web | 1 | GameMinutes |
| libs + map-data + map + web | 1 | JsonObject |
| libs + web | 1 | Nullable |
| navigation + web | 1 | JunctionInfo |
| plugin + protocol + web | 1 | Metres |
| protocol + server + web | 1 | TelemetryEvent |
| server + web | 1 | SuggestionContext |

### 3.2 分类与处置建议

| 类 | 名称（示例） | 性质 | 建议处置 |
|---|---|---|---|
| A. 线格式（protocol 权威，web 待迁移） | protocol+web 71 个（AppSettings/DashboardState/WsServerMessage/RouteViewModel/...） | 同义重复（protocol.ts 新权威） | web.ts 改为 import/re-export protocol.ts（IF-IDX-26）；server.ts 同步改从 protocol re-export（IF-IDX-28） |
| B. 数据 schema（map-data 权威，generator 待迁移） | generator+map-data 41 + generator+map-data+parser 2 + map-data+parser 3 | 同义重复 | generator.ts 改 re-export map-data（IF-IDX-27）；parser 再清 3 POI（IF-IDX-17） |
| C. 导航/协议 wire 类型 | navigation+protocol+web 16（TripPlan/RestPlan/RouteStep/...） | 命名重叠（protocol 定义 wire 视图；navigation 定义领域模型） | protocol 的 wire 视图改为 Pick/引用 navigation；web 引用 protocol/navigation（IF-IDX-26） |
| D. 基础类型（libs 权威） | Bytes/JsonValue/JsonObject/JsonPrimitive/Degrees/GameMeters/NodeUid/MapKind/MapDataKey/MapPoint 单位/LngLat/MapMeters/UnitHeading/GameMinutes/PhysicalMeters/RealSeconds/Seconds/Nullable/Fraction/Percent/Metres | 同义重复 | 各消费文件 import libs（IF-IDX-24；nav 已清零） |
| E. 地图/graph 类型（nav/map 权威） | generator+navigation 9（Direction/Neighbor/GraphData/ServiceArea/...）；generator+map 2；generator+libs 5 | 同义/消费视图 | generator 改 import nav/map/map-data（IF-IDX-27） |
| F. 平台能力 | FileSystemPort、ProcessRunner、Clock、ExitCode、VersionInfo | 语义重叠/同名不同义 | platform.ts 权威 + 分层（ProcessRunner→ToolRunner）；Clock/ExitCode/VersionInfo 改名或归一（IF-IDX-07/09/23） |
| G. HTTP 协议消息 | launcher+protocol 6、plugin+protocol 4 | 已建 protocol 权威，消费方待迁移 | launcher/plugin 改 import protocol（IF-IDX-08/28） |
| H. 命名不一致 | Metres vs Meters、Millis vs Milliseconds、VoicePrefs vs VoiceSettings、CommandRunner/ProcessRunner/ToolRunner | 拼写/语义不统一 | §5.2 命名规范统一（IF-IDX-15） |

### 3.3 高风险“同名不同义”核对

| 名称 | 定义 A | 定义 B | 结论/建议 |
|---|---|---|---|
| AppSettings/WsServerMessage/DashboardState（71 个） | protocol.ts 线格式权威 | web.ts 客户端重复声明 | **同义重复**；web 迁移到 protocol（IF-IDX-26） |
| map-data Node/Road/Prefab/...（41 个） | map-data.ts schema 权威 | generator.ts 生成器消费视图重复声明 | **同义重复**；generator re-export map-data（IF-IDX-27） |
| TripPlan/RestPlan/RouteStep 等 16 个 | navigation.ts 领域模型 | protocol/web wire 视图 | 需区分“领域模型 vs 线格式”并用 Pick/引用；不得双份完整声明（IF-IDX-26） |
| HttpRequest/HttpResponse | plugin.ts 插件 HTTP 原始请求 | protocol.ts 统一 HTTP 消息 | protocol 权威；plugin import（IF-IDX-08/28） |
| Clock | platform.ts nowMillis/monotonic/setTimeout | build.ts nowIso8601；web.ts nowMs/epochMs | 不同视图；platform.Clock 权威 + 适配器/改名（IF-IDX-09） |
| ExitCode / VersionInfo | build.ts 构建退出码/版本信息 | generator.ts 生成器退出码；parser.ts 解析版本信息 | 不同域语义；改名 BuildExitCode/GeneratorExitCode、BuildVersionInfo/ParserVersionInfo（IF-IDX-23） |
| JsonValue/Bytes/Degrees 等基础类型 | libs.ts 权威 | 多文件重声明 | libs 权威；消费方 import（IF-IDX-24） |
| Metres / Millis / Seconds | libs/navigation 单位别名 | plugin/web/protocol 重复 | libs 统一；拼写规范（IF-IDX-15） |

## 4. 跨域引用方向与 re-export 规则

### 4.1 现状（快照：15 条 import 边，无环——gate C0 PASS）

| 消费文件 | 权威来源（现状） | 说明 |
|---|---|---|
| navigation.ts | ./libs、./map-data | 基础类型 19 + map-data 27 类型 import + re-export（task-36/48 完成） |
| map.ts | ./navigation | 54 名 import + 55 名 export type re-export（W2e） |
| parser.ts | ./map-data | import + re-export（task-39 完成；剩 3 POI 重复） |
| platform.ts | ./libs | 平台原语引用 libs |
| launcher.ts | ./libs、./platform | platform 能力 + libs 基础类型 |
| protocol.ts | ./libs | 线格式基础类型 |
| server.ts | ./libs、./navigation、./map、./platform、./plugin、./web、./map-data | 组合接口；re-export navigation/map/web/map-data（web→protocol 迁移中） |
| map-data.ts / libs.ts / web.ts / plugin.ts / generator.ts / build.ts | 无 import | 待迁移消费方（见 §3.2/§4.4） |

### 4.2 目标依赖图（DAG）

<pre>
libs.ts（基础类型/单位/Json/Bytes/FileSource/错误模型）
  ↑
map-data.ts（map/parser JSON schema 权威）
  ↑
platform.ts ← libs
protocol.ts ← libs（线格式）；protocol 的 wire 视图可引用 navigation 领域类型（Pick）
navigation.ts ← libs + map-data
map.ts ← navigation（经 nav re-export map-data）
parser.ts ← map-data（生产者视图 re-export）
launcher.ts ← libs + platform + protocol（Http 消息）
build.ts ← libs + platform
generator.ts ← libs + map-data + navigation + map
web.ts ← libs + protocol + navigation + map + platform
plugin.ts ← libs + platform + protocol
server.ts ← 所有域（组合根；只组合不定义领域类型）
</pre>

### 4.3 方向规则

1. 单一权威：一个类型只在一个文件声明；其余 import（可 re-export 兼容，但源必须指向权威）。
2. 禁止反向依赖：libs 不 import 任何域；map-data 不 import 服务接口；protocol 不 import server。
3. 禁止同名 re-declare：同名先查 §2.2；不同语义必须改名（§5.2）。
4. re-export 仅用于兼容/聚合：map.ts 的 55 名、navigation 的 libs/map-data 聚合、parser 的 map-data 聚合、server 的域聚合均属此类。
5. protocol.ts/server.ts 只做线格式与组合：线格式在 protocol，server 不定义领域类型。
6. 依赖图变更需在 §4 与 companion doc 登记；interface-gate C0 每次运行校验无环。

### 4.4 待执行的 import 迁移（按文件 owner）

| 消费文件 | 应 import 的权威 | 删除的重复（见 §3.1） |
|---|---|---|
| generator.ts | libs + map-data + navigation + map | 41（map-data）+ 9（navigation）+ 6（libs/map-data）+ 5（libs）+ 2（map）+ 2（map-data/parser POI）等（IF-IDX-27） |
| web.ts | libs + protocol + navigation + map + platform | 71（protocol）+ 17（navigation/protocol 重声明）（IF-IDX-26） |
| plugin.ts | libs + platform + protocol | FileSystemPort/Bytes/Http*/Metres/Seconds 等（IF-IDX-13） |
| launcher.ts | protocol（Http 消息） | 6 个 Http 类型（IF-IDX-08） |
| build.ts | libs + platform | Clock/ExitCode/VersionInfo/Bytes（IF-IDX-09/23/24） |
| server.ts | protocol（线格式）替代 web re-export | 与 web 的线格式重复；server+web SuggestionContext/TelemetryEvent（IF-IDX-28） |
| parser.ts | libs（单位） | PhysicalMeters/RealSeconds/GameMinutes + 3 POI（IF-IDX-17） |
| protocol.ts | navigation（wire 视图引用） | 16 个导航 wire 类型（IF-IDX-26） |

## 5. 统一约定（P2 接口规范 v1）

### 5.1 注释标签必需集（gate C5 现状）

| 级别 | 标签 | 当前缺口（gate C5） |
|---|---|---|
| 必需 | @req | exportsWithReq 1317/2035（65%）；plugin 0/165、map-data 0（ADR-009 豁免）；parser 已 100% |
| 必需 | @pure 或 @stateful（每方法） | purityMissing 576/1097：web 281、plugin 101、parser 53、build 42、generator 37、server 25、map 20、libs 17；nav/protocol 0 |
| 必需（数值） | @units | unitsMissing 121（plugin 24、web 33、parser 11、map 7、server 5、protocol 3 等；build/map-data 豁免） |
| 必需（坐标） | @coords | coordsMissing 23（web 6、nav 9、map 2、generator 2 等） |
| 按需 | @async/@threadsafe/@cached/@errors/@pending/@json | 多数域已有；server/protocol 已带 @pending |
| 可选补充 | @go/@source/@default/@optional/@thread/@ownership/@contract | 保留，不替代必需集 |

现状：launcher/platform 已补齐纯度/单位（较上快照改善）；web/plugin 仍为最大缺口（IF-IDX-03/12/30）。
豁免（gate 内登记）：build.ts 数值单位/坐标（构建域）；map-data.ts 方法必需集（ADR-009 数据 schema，字段按 @units/@json）。

### 5.2 命名规范（P2 评审状态）

| 项 | 规则 | 当前状态 |
|---|---|---|
| 单位拼写 | Meters/Milliseconds；GameMeters/MapMeters/PhysicalMeters 前缀 | Metres/Millis/Seconds 仍多文件（IF-IDX-15 OPEN） |
| 能力接口后缀 | *Port/*Service；ProcessRunner→ToolRunner 分层 | FileSystemPort/ProcessRunner/Clock 仍重复（IF-IDX-07/09） |
| 同名不同义 | 必须改名 | protocol↔web、generator↔map-data 属迁移中；Clock/ExitCode/VersionInfo OPEN |
| 事件/消息 | *Event/*Message；协议消息统一 protocol.ts | protocol.ts 已建；web/launcher/plugin 迁移中 |
| REQ ID 格式 | **允许分层 ID**（REQ-<DOMAIN>-<组>-<num>）；interface-gate C4 已支持 token 范围展开（NNN..NNN/AAA/BBB..CCC） | ✅ 方案 A 已由 gate 工具实现（IF-IDX-11 RESOLVED） |
| W2 编号 | 每文件唯一 | build/map 仍同写 W2e（IF-IDX-14 OPEN，待 owner 核对） |

### 5.3 文件头模板/错误模型/Go 翻译要求

- 文件头模板：目的/覆盖/边界/约定/校验五段式（各文件已基本遵循；server/protocol 采用相同模板）。
- 错误模型：platform.PlatformError、libs 断言/错误码、build.BuildError、protocol.ApiErrorResponse（HTTP 线格式）已存在；业务域统一 DomainError 仍建议（G10 ⚠️）。
- Go 翻译要求：每域 companion doc 含翻译表/单位/状态线程/JSON/错误/P3 TBD（13 域文档已具备；server/protocol/mapdata 新增文档已含）。

### 5.4 companion 文档

- 命名 INTERFACE-MAP-<DOMAIN>.md；现状 **13/13 存在**（BUILD/GEN/LAUNCH/LIBS/MAP/MAPDATA/NAV/PARSER/PLAT/PLUG/PROTOCOL/SERVER/WEB）。
- gate C3 仍 FAIL 的原因不是缺文档，而是 **interface-gate.mjs 的 INTERFACE_DOMAINS 注册表未登记 protocol/server**（IF-IDX-28）。

## 6. P2 接口门禁 checklist（gate C1-C6 + G1-G15）

> 门禁工具：<code>cd src && node scripts/interface-gate.mjs --report-only</code>（2026-12-02T20:10Z 输出：C1 PASS；C2/C3/C4/C5/C6 FAIL；C0 无环 PASS）。

| # | 检查项 | 通过标准 | 当前状态 | 证据 |
|---|---|---|---|---|
| G1 | REQ 域覆盖 | 每 REQ 域有 .ts+doc | ⚠️ | 13 文件含 server/protocol；C3 注册表待补（IF-IDX-28） |
| G2 | companion 文档 | 每个 .ts 有 doc | ⚠️ | 13/13 文档存在；C3 因 registry 未登记 2 文件 FAIL |
| G3 | 全文件编译 | 全量 tsc 0 error | ✅ | gate C1 PASS（13 文件/0 errors/637ms） |
| G4 | 无重复声明 | 跨文件同名=0 | ❌ | gate C2 FAIL：191 names/34 combos；protocol+web 71、generator+map-data 41 为主 |
| G5 | @req 覆盖 | 每导出/方法有 @req | ❌ | gate C4 FAIL（6/11 映射文件）：nav/map/generator/parser 100%；build 88.2%、web 93.3%、libs 86.1%、launcher 77%、platform 64.2%、plugin 0%；map-data EXEMPT |
| G6 | 状态语义 | 每方法 @pure/@stateful | ❌ | gate C5：purityMissing 576/1097（web 281、plugin 101、parser 53、build 42、generator 37、server 25、map 20、libs 17） |
| G7 | 单位/坐标 | @units/@coords 覆盖 | ❌ | gate C5：unitsMissing 121、coordsMissing 23（build/map-data 豁免） |
| G8 | Go 翻译表 | 每 companion 有翻译表 | ✅ | 13/13 文档含翻译章节（server/protocol/mapdata 新增） |
| G9 | JSON/编码规则 | bigint hex/精度/Map-Set 规则 | ✅ | libs/map/navigation/map-data/protocol 已写明 |
| G10 | 错误模型 | 统一错误类型/码+HTTP 错误体 | ⚠️ | protocol.ApiErrorResponse 已建；业务域 DomainError 待统一 |
| G11 | 依赖方向 | DAG 无环、无反向声明 | ✅ | gate C0 无环；15 条 import 边（§4.1） |
| G12 | 权威类型表 | type→authority→consumer | ✅ | 本文件 §2.2 |
| G13 | REQ 覆盖声明 | 每域 100% 可复核 | ❌ | 同 G5（gate C4 逐域百分比） |
| G14 | 开放问题/P3 handoff | 每域记录 @pending/TBD | ✅ | 13 文档均有开放问题；server 12 条 @pending |
| G15 | 索引维护 | INDEX 与文件一致 | ✅ | 本文件（快照 04:10） |

## 7. 问题清单（状态刷新；本索引不修改他人文件）

> 严重度：P0=阻断门禁；P1=跨域一致性/去重；P2=规范/清理。✅=已解决；⚠️=部分；OPEN=仍待处理。

| ID | 严重度 | 状态 | 范围 | 问题 | 建议动作/owner |
|---|---|---|---|---|---|
| IF-IDX-01 | P0 | ✅ RESOLVED | parser tsc | 旧快照 tsc 3 error | gate C1 PASS（parser agent 已修） |
| IF-IDX-02 | P0 | ✅ RESOLVED | docs | PARSER/LIBS/MAPDATA/SERVER/PROTOCOL 文档缺失 | 13/13 文档存在 |
| IF-IDX-03 | P0 | OPEN | plugin.ts | 无 @req/@units/@coords/@pure（0/54 REQ，purity 101 缺失） | plugin agent（gate C4/C5） |
| IF-IDX-04 | P1 | OPEN | 全部 | 191 个同名声明/34 组合（旧 125） | 见 26/27/24；lead 排期 |
| IF-IDX-05 | P1 | ✅ RESOLVED | 文件缺失 | 缺 libs/map-data/protocol/server | 13 文件齐全 |
| IF-IDX-06 | P1 | ✅ RESOLVED | map/launcher | MapBuildProgress/Result 同名不同义 | dup 表中已消失（launcher 规范化） |
| IF-IDX-07 | P1 | ⚠️ PARTIAL | 能力接口 | FileSystemPort/ProcessRunner/Clock 仍重复 | platform + owner（IF-IDX-09） |
| IF-IDX-08 | P1 | ⚠️ PARTIAL | Http 类型 | protocol.ts 已建；launcher 6/plugin 4 个 Http 类型待迁移 | launcher/plugin import protocol |
| IF-IDX-09 | P1 | OPEN | Clock | build+platform+web 三份 | platform.Clock 权威 + 适配器 |
| IF-IDX-10 | P1 | OPEN | MapGeoJsonConverter | map+generator 两版 | generator import map（随 27） |
| IF-IDX-11 | P1 | ✅ RESOLVED | REQ ID 格式 | 分层 ID 与规范不一致 | gate C4 已支持范围展开；保留分层 ID |
| IF-IDX-12 | P1 | ⚠️ PARTIAL | 纯度标注 | launcher/platform 已补；web 281/plugin 101 仍缺 | web/plugin agent |
| IF-IDX-13 | P1 | OPEN | plugin.ts | FileSystemPort/Bytes/Http*/Metres 等重复 | plugin import libs/platform/protocol |
| IF-IDX-14 | P2 | OPEN | W2 编号 | build/map 仍同写 W2e（需复核最新文件头） | build/map agent |
| IF-IDX-15 | P2 | OPEN | 单位命名 | Metres/Millis/Seconds 多文件 | libs 定名 + 各 owner |
| IF-IDX-16 | P2 | OPEN | generator.ts | 与 map-data/libs/nav/map 重复（41+9+6+5+2+...） | generator 迁移（=IF-IDX-27） |
| IF-IDX-17 | P2 | ⚠️ PARTIAL | parser.ts | map-data re-export 已做；@req 已 100%（gate C4）；剩 3 POI + 单位/purity 标注 | parser agent |
| IF-IDX-18 | P2 | OPEN | web.ts | 71+17 线格式/导航重复 | web 迁移（=IF-IDX-26） |
| IF-IDX-19 | P2 | ✅ RESOLVED | 门禁工具 | 无 interface-gate | scripts/interface-gate.mjs 已存在（C1-C6） |
| IF-IDX-20 | P2 | OPEN | README | README 骨架未按新规范更新 | lead 以本文件 §5 更新 |
| IF-IDX-21 | P1 | ✅ RESOLVED | libs/navigation | libs→nav 反向依赖 + 7 个基础类型重复 | nav 已 re-export libs/map-data；nav dup 仅剩外部 26 |
| IF-IDX-22 | P1 | ⚠️ PARTIAL | parser/generator | parser 已 re-export map-data；generator 未迁移 | generator（=IF-IDX-27） |
| IF-IDX-23 | P2 | OPEN | build/parser/generator | VersionInfo/ExitCode 同名不同义 | 改名 BuildVersionInfo/ParserVersionInfo/BuildExitCode/GeneratorExitCode |
| IF-IDX-24 | P1 | ⚠️ PARTIAL | 基础类型 | nav 已清零；Bytes/JsonValue/units/Clock 仍多文件 | 各消费方 import libs（owner 按 §4.4） |
| IF-IDX-25 | P2 | ✅ RESOLVED | libs 文档 | INTERFACE-MAP-LIBS.md 缺失 | 已存在 |
| IF-IDX-26 | P1 | OPEN（新） | protocol/web/navigation | protocol↔web 71 + navigation↔protocol/web 16 = 线格式迁移 | web 改为 re-export protocol；protocol 的 wire 视图引用 navigation（web/protocol agent） |
| IF-IDX-27 | P1 | OPEN（新） | generator | 与 map-data 41 + nav 9 + libs/map-data 6 + libs 5 + map 2 等重复 | generator import/re-export 权威；保留算法类型（generator agent） |
| IF-IDX-28 | P1 | OPEN（新） | interface-gate registry | protocol/server 未登记 INTERFACE_DOMAINS；C3 expected-missing/C4 mapping 未含 server 的 TEL/SUG/UIAPI | gate owner 登记两文件并更新 expected-missing（lead/gate） |
| IF-IDX-29 | P2 | OPEN（新） | 文档 | gate C6：TRACEABILITY-BUILD.md 缺失 | build agent 补 |
| IF-IDX-30 | P2 | OPEN（新） | server/protocol | gate C5：server purity 25 缺失；protocol units 3 缺失、exports-without-@req 65 | server/protocol owner 补标注 |
| IF-IDX-31 | P2 | OPEN（新） | web/plugin 等 | gate C5/C4 大缺口（web purity 281、plugin 101、parser @req 6.3% 等） | 各域 owner（IF-IDX-03/12/16/17/18） |

## 8. 统计与验证（快照 2026-12-03T04:10）

| 指标 | 值 |
|---|---|
| 接口文件 | 13（libs/map-data/protocol/server/navigation/map/web/plugin/launcher/parser/generator/build） |
| 总行数 | 20281（快照脚本 split 口径；parser 迁移中从 1780→1904） |
| 导出声明 | 2035 |
| 重名声明 | 191（34 文件组合；gate C2 duplicateNames=191 combos=34） |
| 跨文件 import | 15 条边（无环，gate C0 PASS） |
| companion 文档 | 13/13 |
| 全量 tsc | ✅ gate C1 PASS（0 errors，637ms） |
| interface-gate | 1 PASS / 5 FAIL（C1 PASS；C2/C3/C4/C5/C6 FAIL）；C4 failing=6（parser 已 100%） |
| @req 覆盖 | exportsWithReq 1317/2035（65%）；gapless 域：navigation 100%、map 100%、generator 100%、parser 100%；map-data EXEMPT |
| 注释缺口 | purityMissing 576/1097、unitsMissing 121、coordsMissing 23（gate C5） |

验证命令：

<pre>
cd src && node scripts/interface-gate.mjs --report-only
cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext \
  --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/*.ts
</pre>

重名扫描（与 gate C2 同口径）：

<pre>
node -e "const fs=require('fs');const d='docs/refactor/05-interfaces';const files=fs.readdirSync(d).filter(f=>f.endsWith('.ts'));const by={};for(const f of files){const t=fs.readFileSync(d+'/'+f,'utf8');for(const m of t.matchAll(/^export\s+(?:declare\s+)?(?:abstract\s+)?(interface|type|enum|const|function|class)\s+([A-Za-z0-9_$]+)/gm)){(by[m[2]]=by[m[2]]||new Set()).add(f);}}const dup=Object.entries(by).filter(([,s])=>s.size>1);console.log('duplicates:',dup.length);for(const [n,s] of dup)console.log(n,[...s].join(','));"
</pre>

## 9. 维护规则

1. 本文件是 P2 接口层唯一索引：新增/重命名/删除接口文件、改变权威归属或 re-export 方向时必须更新 §1/§2/§4，并在提交信息注明“INTERFACE-INDEX 同步”。
2. 每个接口文件提交前自检：companion doc 存在、@req/@pure/@stateful 覆盖、无新增同名声明、全量 tsc 通过；建议直接跑 interface-gate。
3. 权威类型变更（如 protocol 线格式迁移）必须先改本文件 §2.2，再改文件；禁止先改代码后补索引。
4. 问题清单（§7）由 lead 分配后，处理者在对应行标注 resolved（本文件只读；由 lead 或指定维护者更新）。
5. interface-gate 报告（C1-C6）是门禁唯一机器判定；本文件 §6 的“当前状态”列应按最近一次 gate 输出更新。
6. 快照与并行编辑：本文档统计基于 2026-12-03T04:10 文件快照；正式 P2 门禁前必须重跑 §8 命令并更新 §1/§8 数字。
