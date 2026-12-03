# INTERFACE-MAP-WEB — Web UI 接口 ↔ REQ-WEB ↔ P1-WP8 测试 ↔ P3/P5 验收

| 项目 | 值 |
|---|---|
| 状态 | P2 草案（2026-12-03，web agent；P2-W2b → P2-W2j（REQ-UIAPI/ADR-006/007）→ **P2-gate task-58（protocol.ts 权威再导出 + C4/C5 补全）**） |
| 接口定义 | docs/refactor/05-interfaces/web.ts（2553 行，202 个导出声明；其中 94 个协议/设置/WS/API 类型 re-export 自 protocol.ts） |
| 需求依据 | REQ-WEB.md（90 条 REQ）；REQ-UIAPI.md（66 条 REQ）；ADR-006（pos.b/state.posBearing）、ADR-007（route 串行排队）；**INTERFACE-MAP-PROTOCOL §4.1/§5（protocol.ts 权威边界，P2-gate 依据）** |
| 测试依据 | TRACEABILITY-WEB.md（P1-WP8：8 文件 137 用例，§3 的 P1 列取自该表）；TRACEABILITY-UIAPI.md（P1-WP7：14 文件 80 用例，§4.1 已定稿证据） |
| 覆盖校验 | npx tsc --noEmit --strict PASS；gate **C4 WEB 100%（90/90）**；**C5 WEB 0 缺失**（281/281 @pure/@stateful、units/coords 0）；**protocol↔web 重名 71→0**（C2 项目级剩余 74 属其它域，见 §7）；REQ-UIAPI 66/66 锚点保留；@pending web 侧 45→5（§4.2） |
| 规则 | 一个可观察行为面一个可替换接口；数据/行为分离；方法注释含 @req/@source/@units/@pending；Go 同名接口可机械翻译（§5） |

## 0. 阅读指南

- §1 行为接口（契约级，45 个）：P3/P4/P5 的检查单元；P5 断言列给出对照方式（DOM/网络/桩调用）。
- §2 数据契约：按 web.ts 章节分组的数据类型/常量（202 个导出声明，其中 94 类 re-export protocol.ts 不重复列出；基础原语类型不单独标注 REQ）。
- §3 全量矩阵：90 条 REQ 逐条列出接口锚点、P1 测试、P5 验收要点、状态（P1 列取自 TRACEABILITY-WEB §2）。
- §4 P2-W2j 更新：§4.1 已清除/定稿 @pending；§4.2 剩余未决 @pending（仅 12 项）；§4.3 本次接口变更明细；§4.4 后续任务。
- §5 Go 机械翻译计划；§6 P5 对照断言清单；§7 缺口/风险；§8 维护规则。

### 0.1 P2-W2j 更新摘要（依 REQ-UIAPI 与 ADR-006/007）

| 更新项 | 结果 |
|---|---|
| 已定稿 @pending 清除 | settings schema/默认值、HTTP 19 项响应、WS 12 类消息、state/job/timing/tripPlan/restPlan/here/damage/nav/route/suggestion/search/connect/mapdlc 字段与单位（REQ-UIAPI 权威） |
| ADR-006 bearing 契约 | PositionMessage 新增必填 b（真北 bearing 度，2 位小数）；DashboardState 新增可选 posBearing（无位置时**省略**，不用 null）；h 保留旧语义；CameraFix/TruckMarker 改为消费真北值、删除 (1-h)×360 换算说明 |
| ADR-007 并发 route | requestRoute/requestJobRoute/clearRoute/removeRouteStop 注释注明“服务端串行排队，禁止 200 + 旧/空 route”（REQ-UIAPI-028；P5 有意差异） |
| 接口补齐 | DashboardHttpClient 19→**21** 项（新增 getMeta、suggestStop）；新增 MapMeta、SuggestedStop；RouteStep 新增 duration?；RestPlan.lngLat 由可选改为必填 |
| REQ-UIAPI 锚点 | 66/66 REQ 在 web.ts 注释中有锚点（§4.3 与文件尾“REQ-UIAPI 对齐索引”） |
| @pending | P2-W2j：45→12；**P2-gate：12→5**（§4.2；REQ-TEL 1、REQ-MAP 3、REQ-PLAT 1；其余迁 protocol） |

### 0.2 P2-gate task-58 迁移摘要（protocol.ts 权威再导出 + C4/C5）

| 项 | 结果 |
|---|---|
| re-export 符号 | **94 个**：§0 单位别名 9（Millis/EpochMillis/Seconds/Metres/Mps/Percent/Fraction/Id/ZoomLevel）、HttpRequestSpec 1、§4 设置 32、§5 视图模型 28、§6 WS 消息 15、§7 API 模型 9 |
| 消除重复声明 | protocol↔web 重名 **71→0**；web 导出 296→**202**；ConnectionState 保留为 WsConnectionState 兼容别名 |
| @req（C4） | WEB 覆盖 **93.3%→100%（90/90）**：文件尾 90 条逐行 @req 锚点 |
| C5 标注 | 方法 **281/281** 带 @pure/@stateful；数值方法 @units、坐标方法/类型 @coords → web 缺失 **0** |
| tsc | --strict --target ES2022 --module ESNext --moduleResolution bundler **0 诊断** |
| @pending | 94 个类型迁移后，web 内仅剩 **5 处**（§4.2）；随类型迁移的待确认项由 protocol owner 跟踪 |
| 权威边界 | protocol.ts 负责线上可观察 schema；web 保留行为/渲染/Capability/ClientProtocol 接口（INTERFACE-MAP-PROTOCOL §5） |

## 1. 行为接口清单

| 接口 | 职责 | 覆盖 REQ（web.ts 自动提取） | P1-WP8 证据（代表性） | P5 断言方式（DOM/网络/桩） | Go 对应 |
|---|---|---|---|---|---|
| BrowserCapabilities | 浏览器能力注入（时钟/定时器/帧循环/存储/振动/语音/常亮/全屏/fetch/WS 工厂）；测试与 P5 用桩替换 | REQ-WEB-014, REQ-WEB-090, REQ-WEB-079, REQ-WEB-006, REQ-WEB-093 | app-pure::formatting helpers (1)；app-comms::websocket messages (1) 等 6 组 | 注入桩并断言调用序列；不依赖真实浏览器 API | BrowserCapabilities |
| UiShell | 页面外壳：DOM 契约、body 语义 class、连接徽标、toast、sheet、面板/按钮折叠、搜索框、设置保存闪烁 | REQ-WEB-002, REQ-WEB-037, REQ-WEB-001, REQ-WEB-096, REQ-WEB-095, REQ-WEB-046, REQ-WEB-035, REQ-WEB-034 …(+2) | smoke::smoke (1)；app-comms::private-mode storage and missed branches (1) 等 15 组 | DOM 断言：#connBadge 文案/class、#toast 3s、六张 sheet hidden、body.editing/panelHidden/navigating/hideOffTelltales、#setSaved.show | UiShell |
| StaticAssetServer | Co-Driver server 静态资源/MIME/缓存/瓦片 ETag/QR 契约 | REQ-WEB-004 | 无直接用例（见 §7 缺口） | HTTP 断言：status/content-type/cache-control/ETag/403/404/304 | StaticAssetServer |
| LongPressTracker | 地图长按/右键识别（500ms、10px、菜单关闭防抖） | REQ-WEB-032, REQ-WEB-047 | app-map::map interaction (1)；app-comms::private-mode storage and missed branches (1) 等 3 组 | DOM 事件断言：pointMenu.hidden、#pointTitle、600ms 内 click 不关闭 | LongPressTracker |
| PointMenuController | 点选菜单文案与导航/替换/收藏动作 | REQ-WEB-033, REQ-WEB-032, REQ-WEB-043 | app-edge::menu wiring (1)；app-map::map interaction (2) 等 6 组 | DOM 断言 + POST /api/route、POST /api/favourites 请求体 | PointMenuController |
| StopMenuController | 停靠点菜单与删除动作 | REQ-WEB-044 | app-comms::private-mode storage and missed branches (1)；app-edge::menu wiring (1) 等 3 组 | DOM 断言 + DELETE /api/route/stop/:id 与 toast 文案 | StopMenuController |
| StopMarkerController | 路线停靠点 pin/flag marker 与 hold/tap 行为 | REQ-WEB-044, REQ-WEB-054 | app-comms::private-mode storage and missed branches (1)；app-edge::menu wiring (1) 等 6 组 | DOM 断言：.stopPin 数量/class/innerHTML；hold 500ms 打开菜单 | StopMarkerController |
| MapButtonsController | 7 个地图按钮的初始状态与点击行为 | REQ-WEB-034, REQ-WEB-035, REQ-WEB-036, REQ-WEB-042, REQ-WEB-076, REQ-WEB-037, REQ-WEB-046 | app-edge::menu wiring (1)；app-map::page load data (1) 等 12 组 | DOM class/localStorage/WS/easeTo 调用断言 | MapButtonsController |
| SearchController | 搜索防抖、结果渲染、选择后 flyTo/点选菜单/停止跟随 | REQ-WEB-042 | app-comms::private-mode storage and missed branches (1)；app-pure::formatting helpers (1) 等 3 组 | DOM 断言 + GET /api/search 请求断言 + map.flyTo 参数 | SearchController |
| FavouritesController | 收藏列表/Go/删除/保存 | REQ-WEB-043 | app-comms::private-mode storage and missed branches (1)；app-ui::suggestions and favourites (2) | DOM 断言 + GET/POST/DELETE /api/favourites 断言 | FavouritesController |
| SuggestionController | 建议弹窗字段映射与接受/忽略 | REQ-WEB-045 | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1) 等 6 组 | DOM 断言 + POST /api/suggestion/{accept,dismiss} | SuggestionController |
| EditModeController | Customize 模式：布局 DOM、抽屉、拖拽、保存 | REQ-WEB-037, REQ-WEB-067, REQ-WEB-038, REQ-WEB-039, REQ-WEB-040 | app-comms::private-mode storage and missed branches (1)；app-edge::menu wiring (1) 等 9 组 | DOM 断言：body.editing、.wcard、zone.accept/deny、布局 PUT 请求体 | EditModeController |
| PageGesturePolicy | 页面级手势拦截（表单/地图例外） | REQ-WEB-041 | app-ui::display toggles and global handlers (1) | DOM 断言：dispatchEvent 后 defaultPrevented 值 | PageGesturePolicy |
| NavBannerView | 导航 banner 的可见性/文案（offRoute/then） | REQ-WEB-050 | app-map::junction view (1)；app-pure::formatting helpers (1) 等 3 组 | DOM 断言：#navBanner.hidden/.off/.near/.now、#navArrow/#navDist/#navWhat、#navThen | NavBannerView |
| JunctionView | junction 判定/自动缩放/banner/振动/车道/then 决策 | REQ-WEB-051 | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1) 等 5 组 | golden 输入→输出断言 + DOM（laneStrip/进度条/振动调用） | JunctionView |
| LaneSvgRenderer | 车道 SVG 几何与显示规则 | REQ-WEB-052 | app-map::junction view (2)；app-pure::formatting helpers (2) | DOM 断言：laneStrip innerHTML/path 坐标；缓存 key 不重建 | LaneSvgRenderer |
| NavView | 导航相关渲染聚合（banner/junction/车道/停靠点/卡片） | REQ-WEB-050, REQ-WEB-091 | app-map::junction view (1)；app-pure::formatting helpers (1) 等 7 组 | state→DOM 快照断言 | NavView |
| MapEngine | MapLibre 适配层（style/camera/source/layer/事件） | REQ-WEB-010, REQ-WEB-016, REQ-WEB-017, REQ-WEB-022, REQ-WEB-030, REQ-WEB-042, REQ-WEB-027, REQ-WEB-053 …(+1) | smoke::smoke (1)；app-map::route rendering (2) 等 14 组 | 桩断言：setStyle 层结构、jumpTo 参数、setLayoutProperty、事件注册 | MapEngine |
| MapView | 地图领域渲染（主题/图标/城市标签/路线线/相机写入） | REQ-WEB-010, REQ-WEB-016, REQ-WEB-011, REQ-WEB-013, REQ-WEB-053, REQ-WEB-015, REQ-WEB-022, REQ-WEB-030 …(+2) | smoke::smoke (1)；app-map::route rendering (2) 等 14 组 | DOM/桩断言：style 重建后相机保持、cityLabel marker 增删、route source setData | MapView |
| CameraController | 平滑跟随/预测/手势偏移/停止跟随 | REQ-WEB-020, REQ-WEB-021, REQ-WEB-022, REQ-WEB-023, REQ-WEB-030, REQ-WEB-031, REQ-WEB-051 | app-map::smooth camera (1)；app-pure::formatting helpers (1) 等 9 组 | 按帧调用序列断言 jumpTo(center/zoom/bearing/pitch/padding) golden；REQ-BUG-1 像素回归 | CameraController |
| TruckMarker | 卡车箭头 marker（含 subpixelPositioning） | REQ-WEB-024, REQ-WEB-025, REQ-WEB-021, REQ-WEB-022 | app-map::smooth camera (1)；app-comms::private-mode storage and missed branches (1) 等 4 组 | DOM 断言 marker 位置/旋转；REQ-BUG-1 translateY 无翻转 | TruckMarker |
| SpriteNormalizer | sprite 尺寸归一化与 icon-size 表达式 | REQ-WEB-013 | app-map::page load data (3)；app-pure::formatting helpers (1) | style layer icon-size 表达式逐项断言 | SpriteNormalizer |
| CityLabelVisibility | 城市标签 zoom/rank 显隐规则 | REQ-WEB-015 | app-map::page load data (2) | DOM 断言 marker addTo/remove 次数 | CityLabelVisibility |
| RouteLineSmoother | 路线显示线平滑（DP+Chaikin） | REQ-WEB-053 | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1) 等 3 组 | golden 折线输出断言 | RouteLineSmoother |
| WidgetSystem | 52 widget 目录/挂载/更新/增删 | REQ-WEB-060, REQ-WEB-062, REQ-WEB-063, REQ-WEB-038, REQ-WEB-040, REQ-WEB-067 | widgets::widget catalogue (1)；app-ui::settings screen (1) 等 9 组 | DOM 断言：.zone>.w 数量/class/文本；单 widget 抛错隔离 | WidgetSystem |
| LayoutManager | 布局键/默认布局/保存 | REQ-WEB-061, REQ-WEB-067 | widgets::layout and customize mode (3)；widgets::remaining defensive branches (2) 等 5 组 | layoutKey 四组合断言 + PUT /api/settings 请求体 | LayoutManager |
| GaugePresenters | 8 个仪表 widget 的模型（纯函数） | REQ-WEB-064, REQ-WEB-068 | app-pure::formatting helpers (1)；app-ui::live state rendering (1) 等 7 组 | 模型 golden + DOM 文本/class/dashoffset 断言 | GaugePresenters |
| CardPresenters | 行程/交付卡片模型（状态/时间轴/why/货损） | REQ-WEB-055, REQ-WEB-065 | app-ui::live state rendering (1)；widgets::widget catalogue (1) 等 5 组 | 模型 golden + DOM（状态/百分比/条宽）断言 | CardPresenters |
| OtherCardPresenters | 休息计划/事件/收藏/倒车卡模型 | REQ-WEB-058 | app-edge::defensive render branches (1)；app-pure::formatting helpers (1) 等 4 组 | 模型 + DOM 断言 | OtherCardPresenters |
| SettingsStore | settings 应用/保存/broadcast/路径读取 | REQ-WEB-071, REQ-WEB-074 | app-comms::private-mode storage and missed branches (1)；app-pure::formatting helpers (1) 等 3 组 | PUT /api/settings 请求体 + WS settings 广播后 DOM 更新 | SettingsStore |
| SettingsUi | 7 tab 设置页渲染与控件保存 | REQ-WEB-072, REQ-WEB-121, REQ-WEB-073, REQ-WEB-075 | app-ui::settings screen (1)；app-pure::formatting helpers (1) 等 5 组 | DOM 断言：7 tab/控件类型/step 防抖/PUT 请求体/scrollTop 保留 | SettingsUi |
| ThemeResolver | 主题图标/循环/auto 夜晚判定/meta 颜色 | REQ-WEB-016, REQ-WEB-076 | app-map::route rendering (2)；app-comms::websocket messages (1) 等 5 组 | 纯函数 golden + DOM body.dataset/meta content/style 重建 | ThemeResolver |
| Formatters | 单位/时间/方向/金额/休息文案/HTML 转义 | 见 §2/§3 | 无直接用例（见 §7 缺口） | 表驱动字符串 golden | Formatters |
| ClientProtocol | WS 连接/重连/12 类消息解析/3 类发送 | REQ-WEB-090, REQ-WEB-006 | app-comms::websocket messages (1)；app-map::page load data (1) | 网络断言：ws URL、重连 1500ms、send JSON 形状、未知 type 忽略 | ClientProtocol |
| DashboardHttpClient | 19 项 HTTP 调用的客户端语义 | REQ-WEB-094, REQ-WEB-015, REQ-WEB-043, REQ-WEB-042, REQ-WEB-033, REQ-WEB-065, REQ-WEB-044, REQ-WEB-045 …(+6) | app-map::page load data (1)；app-map::page load data (2) 等 23 组 | 网络断言：method/path/body/headers/错误 toast | DashboardHttpClient |
| SpeechOutputController | 设备端朗读（开关/clamp/voice/urgent） | REQ-WEB-078, REQ-WEB-075 | app-comms::websocket messages (1)；app-comms::voice output (2) 等 3 组 | 桩断言：utterance 字段/voice 选择/cancel 调用 | SpeechOutputController |
| KeepAwakeController | 屏幕常亮（wake lock/video 回退） | REQ-WEB-079 | app-comms::keep the screen awake (2) | 桩断言：request/release/video play/pause/visibility 行为 | KeepAwakeController |
| VehicleControls | 按键/长按/引擎/特殊控件/雨刷同步 | REQ-WEB-081, REQ-WEB-092, REQ-WEB-066, REQ-WEB-082 | app-comms::private-mode storage and missed branches (2)；app-edge::defensive render branches (2) 等 12 组 | WS send 断言 + 按钮 label/LED DOM；hold 分段时序 | VehicleControls |
| ActionPromptController | Enter helper 模型与主按钮动作 | REQ-WEB-081 | app-comms::private-mode storage and missed branches (2)；app-edge::defensive render branches (2) 等 7 组 | DOM 断言：#actionPrompt/#apTitle/#apGo + WS action | ActionPromptController |
| DashboardRenderer | render(state) 全量编排 | REQ-WEB-091, REQ-WEB-097, REQ-WEB-076, REQ-WEB-080, REQ-WEB-057, REQ-WEB-081, REQ-WEB-064 | app-comms::websocket messages (1)；app-edge::defensive render branches (1) 等 22 组 | state→DOM 快照 + 相机/marker/junction 调用序列 | DashboardRenderer |
| WebDashboard | 组合根/启动接线 | REQ-WEB-097 | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1) 等 5 组 | 启动后 DOM/WS/HTTP/keepAwake 调用断言 | WebDashboard |
| DemoBackend | ?demo 假 server/假 WS/确定性数据 | REQ-WEB-110 | demo::fake API (3)；demo::fake WebSocket (5) 等 3 组 | 假 fetch/WS 断言：hello/state 序列、API 全端点、query 参数 | DemoBackend |
| ConnectPage | 连接页轮询与 DOM 模型 | REQ-WEB-100 | 无直接用例（见 §7 缺口） | DOM 断言：URL/QR/状态点；3s 轮询 | ConnectPage |
| SetupPage | setup 页轮询/步骤/错误/目录选择/跳转 | REQ-WEB-101 | 无直接用例（见 §7 缺口） | DOM 断言：步骤图标/进度/错误/重试请求；失败后跳转 /connect | SetupPage |
| MapInitOptions | 地图初始化参数数据契约（center/zoom/style） | REQ-WEB-010 | smoke::smoke (1) | 构造参数断言（style 层/中心/zoom/limits） | MapInitOptions |

> §1 的 REQ 列由 web.ts 中该声明的 JSDoc/字段注释自动提取；P1 证据按 REQ 聚合（最多 2 组）。

## 2. 数据契约清单（按 web.ts 章节；protocol re-export 类型不重复列出）

| web.ts 章节 | 数据符号 | 数量 | 覆盖 REQ（前 10） | @pending 标注数 |
|---|---|---|---|---|
| (top) | ConnectionState | 1 | REQ-WEB-090 | — |
| 0. 基础类型（所有接口共用；单位/坐标系在字段注释中给出） | Degrees, GameMinutes, LngLat, Nullable, JsonValue, JsonObject, VoidHandler, Handler, TimerId, Unsubscribe | 10 | — | — |
| 1. 浏览器能力注入（测试/P5 可替换实现；Go 侧由宿主壳提供） | Clock, Timers, FrameLoop, DeviceStore, DeviceStoreKey, VisibilityState, ViewportSize, ScreenSize, Vibration, SpeechSynthesisCapability, SpeechVoice, SpeechUtterance, WakeLockController, FullscreenCapability, BrowserCapabilities | 15 | REQ-WEB-021, REQ-WEB-022, REQ-WEB-035, REQ-WEB-078, REQ-WEB-081, REQ-WEB-079, REQ-WEB-061, REQ-WEB-051, REQ-WEB-036 | — |
| 2. 设置契约（SettingsStore 的数据模型；服务端 DEFAULT_SETT… | ZONE_LABELS, SettingsPathGet, THEME_CYCLE | 3 | REQ-WEB-071, REQ-WEB-076 | — |
| 3. 遥测/仪表盘状态契约（WS state/pos 的客户端消费视图） | TelemetryChannelKey | 1 | REQ-WEB-064, REQ-UIAPI-103 | 1 |
| 4. 页面/静态资源/PWA 契约（UiShell） | PageId, STATIC_ROUTE_TO_FILE, AssetResponse, StaticAssetServer, ManifestContract, ManifestIcon, DocumentHeadContract, ScriptLoadStep, SCRIPT_LOAD_ORDER, RequiredElementId, REQUIRED_ELEMENT_IDS, CloseButtonSpec, PressButtonSpec, SheetId, BodyFlag, UiShell, ConnectionBadge | 17 | REQ-WEB-001, REQ-WEB-100, REQ-WEB-101, REQ-WEB-004, REQ-WEB-005, REQ-WEB-007, REQ-WEB-003, REQ-WEB-002, REQ-WEB-008, REQ-WEB-046 … | — |
| 5. 地图渲染（MapView）与 MapLibre 适配层 | MapLayerType, MapSourceType, VectorSourceSpec, GeoJsonSourceSpec, MapSourceSpec, MapLayerSpec, MapStyleSpec, MapCamera, MapCameraMove, MapPadding, MapEventName, MapEvent, MapEngine, MapInitOptions, SpriteNormalization, SpriteSize, SpriteNormalizer, CityLabelVisibility, MapView, RouteLineSmoother, TruckMarker, TruckMarkerOptions | 22 | REQ-WEB-011, REQ-WEB-014, REQ-WEB-053, REQ-WEB-012, REQ-WEB-022, REQ-WEB-027, REQ-WEB-010, REQ-WEB-030, REQ-WEB-031, REQ-WEB-032 … | 3 |
| 6. 相机控制器（平滑跟随） | CameraSnapshot, CameraFix, SPEED_ZOOM_TABLE, GEO_METRES_PER_PIXEL_AT_ZOOM_0, CameraController | 5 | REQ-WEB-021, REQ-WEB-020, REQ-WEB-051 | — |
| 7. 地图交互控制器（点选菜单/停靠点菜单/搜索/收藏/按钮/手势/编辑拖拽） | LongPressTracker, PointMenuModel, PointMenuController, StopMenuModel, StopMenuController, StopMarkerController, MapButtonsState, MapButtonsController, SearchController, FavouritesController, SuggestionModel, SuggestionController, SuggestionContext, EditModeController, DragInput, DragMoveInput, EditPointerTarget, DrawerCardModel, DrawerModel, PageGesturePolicy, UiTargetKind | 21 | REQ-WEB-032, REQ-WEB-047, REQ-WEB-033, REQ-WEB-044, REQ-WEB-054, REQ-WEB-034, REQ-WEB-035, REQ-WEB-036, REQ-WEB-042, REQ-WEB-043 … | — |
| 8. 导航视图（banner/junction/lane/route markers/行… | NavBannerModel, NavBannerView, JunctionInfo, JunctionInput, JunctionOutput, JunctionView, LaneStripModel, LaneViewModel, BranchPath, LaneSvgRenderer, TripCardModel, DeliveryStatusKind, DeliveryStatusModel, DeliveryTimelineModel, DeliveryWhyModel, CargoDamageLevel, DeliveryCardModel, CardPresenters, NavView | 19 | REQ-WEB-050, REQ-WEB-051, REQ-WEB-052, REQ-WEB-121, REQ-WEB-055, REQ-WEB-065 | — |
| 9. Widget 体系（目录/布局/渲染输入/仪表模型） | WidgetGroup, WidgetCategory, WidgetDefinition, IconName, WIDGET_CATALOG, BUTTON_ZONES, GAUGE_ZONES, CARD_ZONES, ZONE_PREFERENCE, WidgetRenderInput, SpeedGaugeModel, RevsGaugeModel, BarGaugeModel, ClockGaugeModel, LimitGaugeModel, TelltaleModel, GaugePresenters, RestPlanCardModel, EventsCardModel, FavouritesCardModel, CameraCardModel, OtherCardPresenters, LayoutManager, WidgetSystem | 24 | REQ-WEB-060, REQ-WEB-070, REQ-WEB-061, REQ-WEB-038, REQ-WEB-063, REQ-WEB-091, REQ-WEB-064, REQ-WEB-068, REQ-WEB-058, REQ-WEB-059 … | — |
| 10. 格式化（单位/时间/方向/金额；纯函数） | UnitFormatter, TimeFormatter, SpareTimeText, DirectionFormatter, RestAllowanceFormatter, EscapeHtml, Formatters | 7 | REQ-WEB-077, REQ-WEB-007, REQ-WEB-057, REQ-WEB-050, REQ-WEB-045, REQ-WEB-081, REQ-WEB-042, REQ-WEB-059 | — |
| 11. 设置存储/设置页 UI/主题 | SettingsStore, SettingsTabId, SettingsControlKind, SettingsRowModel, SettingsTabModel, SettingsUi, ThemeResolver | 7 | REQ-WEB-071, REQ-WEB-074, REQ-WEB-072, REQ-WEB-073, REQ-WEB-016, REQ-WEB-076 | — |
| 12. 客户端协议（WS 消息 / 发送消息 / HTTP 调用清单） | HttpJsonResult, ApiResult, DashboardHttpClient, WebSocketHandlers, SocketConnection, ClientProtocol, ProtocolConstants | 7 | REQ-WEB-093, REQ-WEB-094, REQ-UIAPI-001, REQ-WEB-090 | 2 |
| 13. 语音输出 / 屏幕常亮 / 车辆控制 / Enter helper | SpeechOutputController, KeepAwakeController, SpecialControlId, VehicleControlsSnapshot, ActionPromptModel, ActionPromptController, VehicleControls | 7 | REQ-WEB-078, REQ-WEB-079, REQ-WEB-081, REQ-WEB-092 | — |
| 14. 渲染编排 / 仪表盘根接口 | RenderInput, DashboardRenderer, WebDashboard, WebDashboardDependencies | 4 | REQ-WEB-091, REQ-WEB-097 | — |
| 15. demo 模式（?demo 的假 server/假 WS） | DemoQuery, DemoFetchOutcome, DemoBackend, DemoConstants | 4 | REQ-WEB-110 | — |
| 16. 连接页 / setup 页（独立页面内联脚本；不在 P1 coverage-sc… | ConnectPageModel, ConnectPage, SetupStepState, SetupStepModel, SetupPageModel, SetupTickResult, SetupPage | 7 | REQ-WEB-100, REQ-WEB-101, REQ-WEB-102 | — |
| 17. 常量附录（公式/阈值；P4 Go 必须逐值一致） | InteractionConstants, CameraConstants, JunctionConstants, RouteConstants, MapPaintConstants, MapStylePalette, ICON_ZOOM_TABLE, BRANCH_ANGLE_TABLE, DIR_ARROW_TABLE, DIR_TEXT_TABLE, VibrationPatterns, SpeechConstants, WakeConstants, ControlConstants, UnitConstants, WEEKDAY_NAMES, MAP_STYLE_PALETTE, WebConstants, WEB_CONSTANTS | 19 | REQ-WEB-032, REQ-WEB-020, REQ-WEB-051, REQ-WEB-053, REQ-WEB-012, REQ-WEB-011, REQ-WEB-013, REQ-WEB-052, REQ-WEB-050, REQ-WEB-078 … | — |
| 17b. 清理候选与测量伪影（不建模为接口；P2 评审记录） | CleanupCandidateNote, CoverageArtifactNote | 2 | REQ-WEB-120, REQ-WEB-122 | — |

> "待核对"以章节内 @pending 标注计数表示；类型级权威清单见 §4.2。

## 3. REQ ↔ 接口 ↔ P1 测试 ↔ P5 验收 全量矩阵

| REQ | 标题 | 接口锚点（web.ts） | P1-WP8 测试（TRACEABILITY-WEB §2） | P5 验收要点 | 状态 |
|---|---|---|---|---|---|
| REQ-WEB-001 | index 文档/视口/PWA 元数据 | PageId, DocumentHeadContract, UiShell | smoke::smoke (1) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-002 | 页面结构、DOM id 与脚本加载顺序 | ScriptLoadStep, SCRIPT_LOAD_ORDER, RequiredElementId, REQUIRED_ELEMENT_IDS …(5) | smoke::smoke (1) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-003 | ?demo 条件加载 demo.js | ScriptLoadStep | demo::fake API (1)；demo::demo mode with the real dashboard (1) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-004 | 静态资源与 MIME/缓存/403 契约（服务端） | STATIC_ROUTE_TO_FILE, AssetResponse, StaticAssetServer | 无 | DOM 契约/HTTP 静态断言 | ❌ |
| REQ-WEB-005 | PWA manifest 与安装体验 | ManifestContract | 无 | DOM 契约/HTTP 静态断言 | ❌ |
| REQ-WEB-006 | 无 Service Worker/离线降级 | BrowserCapabilities, ClientProtocol | app-map::page load data (1) | 能力桩调用序列断言 | ✅ |
| REQ-WEB-007 | 语言与本地化（English only） | SpeechUtterance, DocumentHeadContract, UnitFormatter | 无 | 能力桩调用序列断言 | ❌ |
| REQ-WEB-008 | 浏览器基线与经典脚本约束 | ScriptLoadStep | smoke::smoke (1) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-010 | MapLibre 初始化参数与交互禁用 | MapEventName, MapEngine, MapInitOptions, MapView | smoke::smoke (1) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-011 | 地图 style source/layer 契约 | MapLayerType, MapSourceType, VectorSourceSpec, GeoJsonSourceSpec …(9) | app-pure::formatting helpers (1) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-012 | 道路/区域/路线 paint 公式 | MapLayerSpec, MapPaintConstants | app-pure::formatting helpers (1) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-013 | sprite 图标尺寸归一化 | MapEngine, SpriteNormalization, SpriteSize, SpriteNormalizer …(7) | app-map::page load data (3)；app-pure::formatting helpers (1) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-014 | 瓦片与 sprite URL 契约 | BrowserCapabilities, VectorSourceSpec, MapStyleSpec | app-pure::formatting helpers (1) | 能力桩调用序列断言 | ✅ |
| REQ-WEB-015 | 城市标签 Marker 显示规则 | CityLabel, CityLabelVisibility, MapView, DashboardHttpClient | app-map::page load data (2) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-016 | 主题样式与 auto/day/night | ThemeMode, MapEngine, MapView, ThemeResolver | app-map::route rendering (2) | settings 对象/DOM/PUT 请求体断言 | ✅ |
| REQ-WEB-017 | mapdata 重建（style 重建+相机恢复） | MapEngine, MapView, WsMapDataMessage | app-comms::websocket messages (1)；app-map::page load data (1)；app-map::route rendering (1) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-020 | 相机状态模型与速度→zoom | SPEED_ZOOM_TABLE, CameraController, CameraConstants | app-map::smooth camera (1)；app-pure::formatting helpers (1) | jumpTo 调用序列/像素回归（REQ-BUG-1） | ✅ |
| REQ-WEB-021 | camFix 位置/速度测量 | Clock, PositionMessage, TruckMarker, CameraSnapshot …(6) | app-map::smooth camera (1) | 能力桩调用序列断言 | ✅ |
| REQ-WEB-022 | camFrame 预测/平滑/zoom/pitch/padding | Clock, FrameLoop, PositionMessage, MapCamera …(10) | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-map::sm… | 能力桩调用序列断言 | ✅ |
| REQ-WEB-023 | 跟随即手势缩放偏移 | CameraController | app-map::map interaction (1)；app-map::smooth camera (1) | jumpTo 调用序列/像素回归（REQ-BUG-1） | ✅ |
| REQ-WEB-024 | truck marker 定义与每帧更新 | TruckMarker, TruckMarkerOptions | app-map::smooth camera (1) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-025 | REQ-BUG-1 子像素定位修复 | TruckMarker, TruckMarkerOptions, CoverageArtifactNote | 无 | MapLibre style/图层/marker 断言 | ❌ |
| REQ-WEB-026 | REQ-BUG-2 客户端 bearing 契约 | PositionMessage, CameraFix | app-pure::formatting helpers (1) | state→DOM 快照断言 | ⚠ |
| REQ-WEB-027 | 地图尺寸变化与相机恢复 | MapCameraMove, MapEngine, MapView | app-map::smooth camera (1)；app-map::route rendering (1)；widgets::layout and customize mode (1) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-030 | 拖拽/旋转停止跟随 | MapEventName, MapEvent, MapEngine, MapView …(5) | app-map::map interaction (2) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-031 | 手势缩放→手动 junction | MapEventName, CameraController | app-map::map interaction (1) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-032 | 长按/右键点选菜单 | MapEventName, LongPressTracker, PointMenuController, InteractionConstants | app-map::map interaction (1) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-033 | 点选菜单动作与 routeToPicked | PickedPoint, RouteRequestMode, PointMenuModel, PointMenuController …(5) | app-edge::menu wiring (1)；app-map::map interaction (2)；app-ui::search (1) | DOM 事件 + 网络请求断言 | ✅ |
| REQ-WEB-034 | 地图按钮组 | UiShell, MapButtonsState, MapButtonsController | app-edge::menu wiring (1)；app-map::page load data (1)；app-map::map interaction (1)；app-ui::settings screen (1) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-035 | 面板/按钮折叠持久化 | DeviceStore, DeviceStoreKey, BodyFlag, UiShell …(5) | app-comms::private-mode storage and missed branches (2)；app-map::page load data (1)；app-pure::formatting he… | 能力桩调用序列断言 | ✅ |
| REQ-WEB-036 | 全屏切换 | FullscreenCapability, MapButtonsController | app-ui::display toggles and global handlers (1) | 能力桩调用序列断言 | ✅ |
| REQ-WEB-037 | 编辑模式进入/退出与布局保存 | BodyFlag, UiShell, MapButtonsController, EditModeController | app-comms::private-mode storage and missed branches (1)；app-edge::menu wiring (1)；app-map::map interaction … | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-038 | 自定义抽屉（卡片/预览/高亮） | EditModeController, DrawerCardModel, ZONE_PREFERENCE, WidgetSystem | widgets::layout and customize mode (2)；widgets::remaining defensive branches (2) | DOM 事件 + 网络请求断言 | ✅ |
| REQ-WEB-039 | 拖拽排序与落点 | EditModeController, DragInput | widgets::layout and customize mode (2)；widgets::remaining defensive branches (1)；widgets::last widget branc… | DOM 事件 + 网络请求断言 | ✅ |
| REQ-WEB-040 | 编辑模式指针手势（tap/hold/滑动） | EditModeController, EditPointerTarget, WidgetSystem | widgets::layout and customize mode (2)；widgets::remaining defensive branches (1)；widgets::last widget branc… | DOM 事件 + 网络请求断言 | ✅ |
| REQ-WEB-041 | 页面级手势拦截 | PageGesturePolicy, UiTargetKind | app-ui::display toggles and global handlers (1) | DOM 事件 + 网络请求断言 | ✅ |
| REQ-WEB-042 | 搜索交互 | UiShell, MapEngine, MapButtonsController, SearchController …(7) | app-comms::private-mode storage and missed branches (1)；app-pure::formatting helpers (1)；app-ui::search (2) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-043 | 收藏管理 | PointMenuController, FavouritesController, FavouritesCardModel, DashboardHttpClient …(5) | app-comms::private-mode storage and missed branches (1)；app-ui::suggestions and favourites (2) | DOM 事件 + 网络请求断言 | ✅ |
| REQ-WEB-044 | 停靠点 marker 与移除菜单 | StopKind, RouteStop, StopMenuModel, StopMenuController …(6) | app-comms::private-mode storage and missed branches (1)；app-edge::menu wiring (1)；app-map::map interaction (1) | state→DOM 快照断言 | ✅ |
| REQ-WEB-045 | 建议弹窗与接受/忽略 | SuggestionModel, SuggestionController, SuggestionContext, RestAllowanceFormatter …(9) | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1)；app-edge::defensi… | DOM 事件 + 网络请求断言 | ✅ |
| REQ-WEB-046 | sheet 管理与关闭 | CloseButtonSpec, SheetId, UiShell, MapButtonsController | app-map::map interaction (1)；app-ui::settings screen (1) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-047 | 长按取消事件全集 | MapEventName, LongPressTracker | app-comms::private-mode storage and missed branches (1)；app-map::map interaction (2) | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-050 | 导航 banner | RouteStep, NavState, NavBannerModel, NavBannerView …(8) | app-map::junction view (1)；app-pure::formatting helpers (1)；app-ui::live state rendering (2) | state→DOM 快照断言 | ✅ |
| REQ-WEB-051 | junction 触发与自动缩放 | Vibration, JunctionSettings, NavState, GEO_METRES_PER_PIXEL_AT_ZOOM_0 …(11) | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-map::ju… | 能力桩调用序列断言 | ✅ |
| REQ-WEB-052 | 车道 SVG 与显示规则 | LaneInfo, RouteStep, LaneStripModel, LaneViewModel …(7) | app-map::junction view (2)；app-pure::formatting helpers (2) | state→DOM 快照断言 | ✅ |
| REQ-WEB-053 | 路线线平滑与 style 重放 | GeoJsonSourceSpec, MapEngine, MapView, RouteLineSmoother …(5) | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-map::ro… | MapLibre style/图层/marker 断言 | ✅ |
| REQ-WEB-054 | showRoute 状态与停靠点 marker | RouteStop, RouteViewModel, StopMarkerController | app-comms::websocket messages (1)；app-map::route rendering (1)；widgets::widget catalogue (1) | state→DOM 快照断言 | ✅ |
| REQ-WEB-055 | 行程/交付卡片与进度 | JobInfo, TripPlanStop, TripPlan, JobProgress …(13) | app-ui::live state rendering (1)；widgets::widget catalogue (1)；widgets::remaining defensive branches (1) | state→DOM 快照断言 | ✅ |
| REQ-WEB-056 | 到达/过站提示 | WsArrivedMessage | app-comms::websocket messages (1) | WS/HTTP 网络断言（消息/请求体） | ✅ |
| REQ-WEB-057 | 时间/ETA/窗口输入 | DeliverySettings, TimeZoneInfo, JobInfo, DeliveryTiming …(9) | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-pure::f… | settings 对象/DOM/PUT 请求体断言 | ✅ |
| REQ-WEB-058 | 休息计划卡片 | RestPlanType, RestPlan, RestPlanCardModel, OtherCardPresenters | app-edge::defensive render branches (1)；app-pure::formatting helpers (1)；widgets::widget catalogue (1)；widg… | state→DOM 快照断言 | ✅ |
| REQ-WEB-059 | 事件列表 | TelemetryEvent, EventsCardModel, EscapeHtml | app-pure::formatting helpers (2)；widgets::widget catalogue (1)；widgets::remaining defensive branches (1) | state→DOM 快照断言 | ✅ |
| REQ-WEB-060 | Widget 模型与 52 个目录 | CarControlMix, WidgetId, WidgetGroup, WidgetCategory …(7) | widgets::widget catalogue (1) | DOM widget 节点/布局 PUT | ✅ |
| REQ-WEB-061 | 四区布局与默认布局 | ScreenSize, LayoutKey, WidgetZone, AppSettings …(7) | widgets::layout and customize mode (3)；widgets::remaining defensive branches (2) | 能力桩调用序列断言 | ✅ |
| REQ-WEB-062 | mountLayout 规则 | BodyFlag, WidgetSystem | app-ui::settings screen (1)；widgets::layout and customize mode (1)；widgets::remaining defensive branches (1) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-063 | createWidget/updateWidgets 契约 | WidgetRenderInput, WidgetSystem | widgets::widget catalogue (1)；widgets::remaining defensive branches (1) | DOM widget 节点/布局 PUT | ✅ |
| REQ-WEB-064 | 仪表类 widget 数据契约 | DamageSettings, TelemetryChannelKey, TruckLimits, DamageInfo …(12) | app-pure::formatting helpers (1)；app-ui::live state rendering (1)；widgets::widget catalogue (2)；widgets::re… | settings 对象/DOM/PUT 请求体断言 | ✅ |
| REQ-WEB-065 | 卡片类 widget 数据契约 | TripCardModel, DeliveryCardModel, CardPresenters, CardWidgetId …(6) | widgets::widget catalogue (4)；widgets::remaining defensive branches (1)；widgets::last widget branches (1) | DOM banner/lane/card + 几何 golden | ✅ |
| REQ-WEB-066 | 普通按钮与车辆控制 widget | CarControlMix, PlainButtonWidgetId, ControlWidgetId, VehicleControls | widgets::plain buttons and controls (2)；widgets::remaining defensive branches (1) | DOM widget 节点/布局 PUT | ✅ |
| REQ-WEB-067 | 布局持久化与回传 | StoredLayouts, EditModeController, LayoutManager, WidgetSystem | app-comms::private-mode storage and missed branches (1)；widgets::layout and customize mode (2)；widgets::rem… | settings 对象/DOM/PUT 请求体断言 | ✅ |
| REQ-WEB-068 | 警告灯（12 项） | DamageSettings, AppSettings, TelltaleModel, GaugePresenters | widgets::widget catalogue (2)；widgets::remaining defensive branches (1) | settings 对象/DOM/PUT 请求体断言 | ✅ |
| REQ-WEB-069 | 损坏详情 toast | DamageInfo | widgets::widget catalogue (1) | state→DOM 快照断言 | ✅ |
| REQ-WEB-070 | 图标库与 icon() 回退 | WidgetDefinition, IconName | widgets::widget catalogue (1) | DOM widget 节点/布局 PUT | ✅ |
| REQ-WEB-071 | settings schema 与客户端默认值 | RouteMode, SuggestionMode, MapDlcMode, FuelSettings …(9) | app-comms::private-mode storage and missed branches (1)；app-pure::formatting helpers (1)；app-ui::settings s… | settings 对象/DOM/PUT 请求体断言 | ✅ |
| REQ-WEB-072 | 设置页框架（7 tab） | SettingsTabId, SettingsRowModel, SettingsTabModel, SettingsUi | app-ui::settings screen (1) | 设置表单 DOM/PUT/meta/主题断言 | ✅ |
| REQ-WEB-073 | 设置控件类型与保存防抖 | UiShell, DeepPartial, SettingsControlKind, SettingsRowModel …(5) | app-edge::defensive render branches (1)；app-ui::settings screen (1) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-074 | settings 保存/应用/广播 | DeepPartial, SettingsStore, DashboardHttpClient | app-ui::settings screen (1) | 设置表单 DOM/PUT/meta/主题断言 | ✅ |
| REQ-WEB-075 | 设置页动态数据（mapdlc/voices/test） | SettingsUi, DashboardHttpClient, MapDlcInfo, SpeechOutputController | app-ui::settings screen (1) | 设置表单 DOM/PUT/meta/主题断言 | ✅ |
| REQ-WEB-076 | 主题切换（auto/day/night） | ThemeMode, THEME_CYCLE, BodyFlag, MapButtonsController …(6) | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1)；app-map::map inte… | settings 对象/DOM/PUT 请求体断言 | ✅ |
| REQ-WEB-077 | 单位换算与显示格式 | Units, SpeedingSettings, UnitFormatter, UnitConstants | app-pure::formatting helpers (5)；app-ui::live state rendering (1)；widgets::remaining defensive branches (1)… | settings 对象/DOM/PUT 请求体断言 | ✅ |
| REQ-WEB-078 | 语音（Web Speech） | DeviceStoreKey, SpeechSynthesisCapability, SpeechVoice, SpeechUtterance …(9) | app-comms::websocket messages (1)；app-comms::voice output (2)；app-ui::settings screen (1) | 能力桩调用序列断言 | ✅ |
| REQ-WEB-079 | 屏幕常亮（wake lock/video） | VisibilityState, WakeLockController, BrowserCapabilities, KeepAwakeController …(5) | app-comms::keep the screen awake (2) | 能力桩调用序列断言 | ✅ |
| REQ-WEB-080 | 倒车影像辅助 | CameraSettings, PressButtonSpec, CameraCardModel, DashboardRenderer | app-comms::websocket messages (1)；app-map::reverse camera (1)；app-ui::live state rendering (1)；app-ui::disp… | settings 对象/DOM/PUT 请求体断言 | ✅ |
| REQ-WEB-081 | 特殊控制（引擎/收音机/雨刷/车窗） | DeviceStoreKey, ActionPromptSettings, PlaceInfo, RestAllowanceFormatter …(12) | app-comms::private-mode storage and missed branches (2)；app-edge::defensive render branches (2)；app-pure::f… | 能力桩调用序列断言 | ✅ |
| REQ-WEB-082 | 雨刷状态同步 | VehicleControls | app-ui::display toggles and global handlers (1) | 语音/常亮桩调用 + WS send 断言 | ✅ |
| REQ-WEB-090 | WS 连接与重连 | BrowserCapabilities, ConnectionState, WebSocketHandlers, SocketConnection …(6) | app-comms::websocket messages (1) | 能力桩调用序列断言 | ✅ |
| REQ-WEB-091 | WS 12 类消息处理 | DashboardState, NavView, WidgetRenderInput, WsHelloMessage …(14) | app-comms::websocket messages (1)；app-edge::defensive render branches (1)；app-ui::live state rendering (1)；… | state→DOM 快照断言 | ✅ |
| REQ-WEB-092 | WS 发送消息形状 | PressButtonSpec, WsPressMessage, WsActionMessage, WsClientMessage …(5) | app-ui::live state rendering (1)；app-ui::suggestions and favourites (1)；app-ui::display toggles and global … | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-093 | api() 语义与错误降级 | BrowserCapabilities, HttpRequestSpec, HttpJsonResult, ApiResult …(5) | app-comms::websocket messages (1)；app-edge::server api edge cases (1)；app-map::map interaction (1) | 能力桩调用序列断言 | ✅ |
| REQ-WEB-094 | HTTP 调用清单与启动期请求 | HttpRequestSpec, DashboardHttpClient | app-map::page load data (1) | WS/HTTP 网络断言（消息/请求体） | ✅ |
| REQ-WEB-095 | toast 行为 | UiShell | app-comms::websocket messages (2)；app-ui::display toggles and global handlers (1) | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-096 | 连接徽标与状态文案 | UiShell, ConnectionBadge | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1)；app-edge::defensi… | DOM 契约/HTTP 静态断言 | ✅ |
| REQ-WEB-097 | 启动接线顺序与初始渲染 | DashboardState, RenderInput, DashboardRenderer, WebDashboard | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1)；app-map::page loa… | state→DOM 快照断言 | ✅ |
| REQ-WEB-100 | 连接页（connect.html） | PageId, DashboardHttpClient, ConnectInfo, ConnectPageModel …(5) | 无 | DOM 契约/HTTP 静态断言 | ❌ |
| REQ-WEB-101 | setup 页（setup.html） | PageId, SetupStepState, SetupStepModel, SetupPageModel …(6) | 无 | DOM 契约/HTTP 静态断言 | ❌ |
| REQ-WEB-102 | 页面跳转/端口交接 | SetupTickResult | 无 | 页面 DOM 轮询断言（P5 浏览器自动化） | ❌ |
| REQ-WEB-110 | demo 模式整体 | DashboardHttpClient, DemoQuery, DemoFetchOutcome, DemoBackend …(5) | demo::fake API (3)；demo::fake WebSocket (5)；demo::demo mode with the real dashboard (1) | WS/HTTP 网络断言（消息/请求体） | ✅ |
| REQ-WEB-120 | 清理候选（死代码/重复） | CleanupCandidateNote | app-edge::defensive render branches (1) | 见 §1 对应接口 | ✅ |
| REQ-WEB-121 | 渲染缓存 key 与更新效率契约 | LaneStripModel, TripCardModel, DeliveryTimelineModel, EventsCardModel …(5) | app-pure::formatting helpers (1)；app-ui::settings screen (1)；widgets::widget catalogue (2)；widgets::remaini… | DOM banner/lane/card + 几何 golden | ✅ |
| REQ-WEB-122 | V8 覆盖率观测伪影（非行为） | CoverageArtifactNote | app-edge::server api edge cases (1) | 见 §1 对应接口 | ✅ |

**统计**：90 条 REQ；接口锚点 90/90（自动校验）；P1 状态与 TRACEABILITY-WEB §2 一致（82 ✅ / 1 ⚠ / 7 ❌，见 §7）。

## 4. P2-W2j 更新：@pending 核对、剩余未决与接口变更

> 更新依据：REQ-UIAPI.md（66 REQ，已定稿草案）、ADR-006（pos.b / state.posBearing）、ADR-007（route 串行排队）。
> 结论：WB @pending 45 处 → **12 处**；本轮清除 19 项已定稿字段，新增 ADR-006 契约与 2 个 HTTP 方法。

### 4.0 P2-gate task-58 迁移结果

| 检查 | 迁移前 | 迁移后 | 证据 |
|---|---|---|---|
| protocol↔web 重复声明 | 71 个名字 | **0** | interface-gate C2（其余 web 相关 9 名为 libs/nav/server 权威，见 §7） |
| web 导出声明 | 296 | **202** | gate C5 统计 |
| C4 @req（REQ-WEB 90） | 84/90（93.3%，报告口径） | **90/90（100%）** | gate C4 行 |
| C5 方法纯度标注 | 0/281 | **281/281** | gate C5 行 |
| C5 units/coords 缺失 | 31 units / 6 coords | **0 / 0** | gate C5 行 |
| tsc --strict | PASS | **PASS** | 直接运行（协议依赖 protocol.ts 可解析） |
| web 内 @pending | 12 | **5**（§4.2） | grep 统计 |

**实现方式**：web.ts 顶部新增受控白名单（import type + export type from './protocol'）；删除 94 个重复声明及其 JSDoc；ConnectionState = WsConnectionState 兼容别名；文件尾保留 REQ-UIAPI 66 条锚点索引；新增 REQ-WEB 90 条逐行 @req 锚点块与 281 方法 C5 标注。

### 4.1 已清除/定稿的 @pending（WB §4 原 19 项）

| # | 原 WB @pending 项 | 结论（P2-W2j） | 权威依据 |
|---|---|---|---|
| 1 | AppSettings / DEFAULT_SETTINGS | **已定稿**：schema/默认值字段级固化；服务端类型校验策略仍待（非客户端接口，REQ-UIAPI §7-5） | REQ-UIAPI §2.2 |
| 2 | DashboardState / WsStateMessage | **已定稿**：state 全部字段/单位；ch/truck/game 语义仍 pending（见 §4.2） | REQ-UIAPI §2.4 |
| 3 | TelemetryChannels / TelemetryChannelKey | **保留 pending**：ch 键语义/取值/缺失处理待 REQ-TEL | REQ-TEL（未定稿） |
| 4 | TruckLimits / GameInfo | **保留 pending**：完整 shape/游戏信息字段待 REQ-TEL | REQ-TEL（未定稿） |
| 5 | JobInfo | **已定稿**：cargo/from/to/income/plannedKm/cargoDamage/cargoMass 等字段名/单位 | REQ-UIAPI §2.4 |
| 6 | DeliveryTiming | **已定稿**：now/due/dueIn/eta/etaSource/earliest/earliestGuessed/tz/spare/early 与公式 | REQ-UIAPI §2.4 |
| 7 | TripPlan / JobProgress | **已定稿**：stops/totalMin/driveMin/waitMin/stopMin/lights/signs/cal；value/leftM/plannedM | REQ-UIAPI §2.4 |
| 8 | RestPlan | **已定稿**：type/name/etaMin/detail；lngLat 由可选改为必填（服务端快照总会附带） | REQ-UIAPI §2.4 |
| 9 | PlaceInfo | **已定稿**：kind/name/action/needEngineOff/engineOn/jobPlace | REQ-UIAPI §2.4 |
| 10 | DamageInfo | **已定稿**：parts/worst/max（百分比口径） | REQ-UIAPI §2.4 |
| 11 | NavState / RouteStep / RouteViewModel | **字段名已定稿**（remaining/eta=game 单位、toNext=physical m）；**distance/duration 单位仍 pending**（§4.2） | REQ-UIAPI §2.4/2.5、§7-3 |
| 12 | Suggestion / SuggestionStop / FacilityIcon | **字段名已定稿**；**detour 单位仍 pending**（§4.2）；facilities 枚举待 REQ-MAP | REQ-UIAPI §2.6、§7-4 |
| 13 | SearchResult / MapDlcInfo / ConnectInfo | **已定稿** | REQ-UIAPI §4.1（004/007/013/002） |
| 14 | DashboardHttpClient（19 项） | **已定稿**；本次补 getMeta/suggestStop → **21 项** | REQ-UIAPI §4.1、§6.1 |
| 15 | WsSayMessage | **已定稿**：text/urgent/rate(-10..10)/volume(0..100) | REQ-UIAPI §2.7、REQ-UIAPI-111 |
| 16 | WsPressMessage / WsActionMessage | **已定稿**：press/hold 与 action engine/refuel 的字段/处理/截断 | REQ-UIAPI-113..115 |
| 17 | WsHelloMessage | **已定稿**：settings/route/suggestion（首帧） | REQ-UIAPI-102 |
| 18 | MapStyleSpec / MapSourceSpec / MapLayerSpec | **保留 pending**：style layer/source 字段与瓦片 source-layer 待 REQ-MAP | REQ-MAP（未定稿） |
| 19 | REQ-BUG-2 bearing 字段 | **已定稿（ADR-006）**：pos 新增 b（真北 bearing 度 2 位小数）、state 新增 posBearing（无位置省略、不用 null）、h 保留旧语义；客户端两路接入、不再做旧换算 | ADR-006、REQ-UIAPI §7-1/REQ-UIAPI-120 |

### 4.2 剩余未决 @pending（P2-gate 后：web 5 处 + protocol 迁移项）

**web.ts 内仍标 @pending 的 5 处**：

| # | 接口/字段 | @pending 内容 | 依赖 | 负责/后续 |
|---|---|---|---|---|
| 1 | TelemetryChannelKey | ch 键语义/取值（web 客户端键集合；REQ-TEL 定稿后随 schema 迁移 protocol） | REQ-TEL | app-server/REQ-TEL |
| 2 | VectorSourceSpec | 瓦片 source 字段/source-layer | REQ-MAP | REQ-MAP |
| 3 | MapLayerSpec | style layer 字段（layout/paint 表达式内部结构） | REQ-MAP | REQ-MAP |
| 4 | MapStyleSpec | 全量层/source 覆盖字段 | REQ-MAP | REQ-MAP |
| 5 | DashboardHttpClient.getVoices | voice 列表格式（Piper:/系统语音）稳定性；REQ-UIAPI §7-9 | REQ-PLAT | REQ-PLAT |

**随 94 个类型迁移至 protocol.ts 的待确认项**（protocol owner 跟踪，web 不重复标注）：

| 项 | 内容 | 依赖 |
|---|---|---|
| TruckLimits / GameInfo / TelemetryEvent / TelemetryChannels | 车辆/游戏/事件 attr/ch 语义 | REQ-TEL |
| RouteStep.distance / RouteStep.duration | 单位（physical vs game）；REQ-UIAPI §7-3 | app-server + REQ-NAV |
| SuggestionStop.detour | 单位（game second vs physical）与 90 阈值；REQ-UIAPI §7-4 | app-server + REQ-SUG |

> ADR-006（pos.b/posBearing）与 ADR-007（route 串行排队）已定稿，不计 pending；protocol.ts 的 @pending/待确认标注由 INTERFACE-MAP-PROTOCOL owner 维护。

### 4.3 本次接口变更明细（web.ts）

| 变更 | 位置 | 内容 | REQ/ADR |
|---|---|---|---|
| 新增字段 | PositionMessage | 必填 b: Degrees（真北 bearing，2 位小数）；h 注释改为“旧语义、保留兼容” | ADR-006、REQ-UIAPI-104/120 |
| 新增字段 | DashboardState | 可选 posBearing?: Degrees（无位置时省略，不用 null） | ADR-006、REQ-UIAPI-120 |
| 消费契约更新 | CameraFix / TruckMarker.setPose | 直接消费 pos.b/state.posBearing；删除 (1-h)×360 旧换算说明 | ADR-006 |
| 新增方法 | DashboardHttpClient | getMeta(): Promise<ApiResult<MapMeta>>（第 20 项） | REQ-UIAPI-001 |
| 新增方法 | DashboardHttpClient | suggestStop(kind): Promise<ApiResult<SuggestedStop>>（第 21 项；POST /api/suggest） | REQ-UIAPI-022 |
| 新增类型 | MapMeta / SuggestedStop | /api/meta 响应；/api/suggest 成功响应（= SuggestionStop 去 nodeUid） | REQ-UIAPI-001/022 |
| 类型收紧 | DashboardHttpClient 路由方法 | 返回 ApiResult<RouteViewModel 或 null>（原 JsonValue）；注释 ADR-007 串行排队 | ADR-007、REQ-UIAPI-016..019 |
| 新增字段 | RouteStep | duration?: Seconds（单位 pending §4.2） | REQ-UIAPI §2.5 |
| 必填化 | RestPlan.lngLat | 由可选改为必填（服务端快照总会附带） | REQ-UIAPI §2.4 |
| 注释对齐 | 全部数据/协议类型 | 清除已定稿 @pending、补 REQ-UIAPI 锚点；文件尾新增“REQ-UIAPI 66 条锚点索引” | REQ-UIAPI |

| 再导出 94 类 | web.ts 顶部 import/export 白名单 | protocol.ts 权威；删除重复声明；ConnectionState=WsConnectionState alias | INTERFACE-MAP-PROTOCOL §4.1、task-58 |
| C5 标注 | 281 方法 + 数值/坐标类型 | @pure/@stateful、@units/@coords 全量补齐 | INTERFACE-INDEX §5.1 |
| REQ 锚点 | 文件尾 REQ-WEB 90 条逐行块 | C4 WEB 93.3%→100% | task-58 |

### 4.4 后续任务

1. **protocol owner**：在 INTERFACE-MAP-PROTOCOL 中接续维护 REQ-TEL/app-server 未决项（§4.2 迁移表）；protocol.ts 变更时通知 web/plugin/launcher 同步 re-export。
2. **REQ-UIAPI §7-3/§7-4 定稿**（steps 单位、detour 单位）后，更新 protocol.ts 对应字段与 REQ-UIAPI 条目。
3. **REQ-TEL / REQ-MAP 定稿**后清除 web §4.2 第 1-4 行 @pending；**REQ-PLAT** 定稿后清除第 5 行（voices 格式）。
4. 项目级 C2 剩余 74 个重名属其它域（§7 行）；由 libs/nav/server/build owner 按 INTERFACE-INDEX IF-IDX 处理，web 侧无需再改。
5. P3/P4 按本文件 §5 Go 包布局与 REQ-UIAPI-### TBD 生成测试；P5 按 ADR-006/007 做回归。

## 5. Go 机械翻译计划

### 5.1 类型映射规则（与 web.ts 文件头一致）

| TS | Go | 备注 |
|---|---|---|
| interface（数据） | struct | 字段顺序按声明；@json 注释给出 JSON tag；可选字段用指针或 omitempty |
| interface（行为） | interface | 方法一一对应；命名按 @go 注解 |
| 字符串字面量联合 | type X string + const | 值表见 web.ts 常量/REQ-WEB |
| T 或 null | *T | null 与零值语义不同的字段在注释中说明 |
| readonly T[] | []T | 调用方只读约定 |
| Record<K,V> | map[K]V | 开放 map（ch）用 map[string]ChannelValue |
| number（整数/毫秒/游戏分钟） | int64 | 毫秒/游戏分钟/数量 |
| number（角度/米/mps/zoom/比例） | float64 | 单位见 @units |
| () => void | func() | 回调 |
| Promise<T> | (T, error) | Go 无 Promise；异步操作直接返回结果 |
| JsonValue | json.RawMessage 或 any | style 表达式/事件 attr |
| WebDashboardDependencies | struct | P4/P6 装配；测试用 fake |

### 5.2 Go 包布局建议（P4；Go 不重写浏览器 UI，接口用于行为契约/P5/P6 壳）

| Go 包 | web.ts 章节 | 主要接口/类型 |
|---|---|---|
| webui/contract/settings.go | 2, 11 | AppSettings, SettingsStore, SettingsUi, ThemeResolver |
| webui/contract/state.go | 3 | DashboardState, PositionMessage, JobInfo, DeliveryTiming, NavState, RouteViewModel |
| webui/contract/ui.go | 4 | UiShell, StaticAssetServer, ManifestContract, DocumentHeadContract |
| webui/contract/map.go | 5, 6 | MapEngine, MapView, MapStyleSpec, CameraController, TruckMarker |
| webui/contract/interact.go | 7 | PointMenuController, StopMenuController, MapButtonsController, SearchController, FavouritesController, EditModeController, PageGesturePolicy |
| webui/contract/nav.go | 8 | NavView, NavBannerView, JunctionView, LaneSvgRenderer, StopMarkerController |
| webui/contract/widgets.go | 9 | WidgetSystem, LayoutManager, GaugePresenters, CardPresenters, OtherCardPresenters |
| webui/contract/format.go | 10 | Formatters, UnitFormatter, TimeFormatter, DirectionFormatter |
| webui/contract/protocol.go | 12 | ClientProtocol, DashboardHttpClient, WsServerMessage, WsClientMessage |
| webui/contract/voice.go | 13 | SpeechOutputController, KeepAwakeController, VehicleControls, ActionPromptController |
| webui/contract/render.go | 14 | DashboardRenderer, WebDashboard, WebDashboardDependencies |
| webui/contract/demo.go | 15 | DemoBackend |
| webui/contract/pages.go | 16 | ConnectPage, SetupPage |
| webui/contract/constants.go | 1, 17 | WebConstants + 全部常量表（Interaction/Camera/Junction/Route/MapPaint/Palette/Vibration/Speech/Wake/Control/Unit） |

> P4 说明：master plan 决策 D2 决定浏览器 UI 保留为静态资产，Go 服务端提供同契约 HTTP/WS。因此 Go 侧不实现浏览器渲染部分；这些契约用于 (a) P5 行为对照基线，(b) 若 P6 需要桌面/无头壳，可用 Go 实现同一接口 + 前端适配层。

## 6. P5 UI 行为对照断言清单（按接口）

- **BrowserCapabilities**：注入桩并断言调用序列；不依赖真实浏览器 API。
- **UiShell**：DOM 断言：#connBadge 文案/class、#toast 3s、六张 sheet hidden、body.editing/panelHidden/navigating/hideOffTelltales、#setSaved.show。
- **StaticAssetServer**：HTTP 断言：status/content-type/cache-control/ETag/403/404/304。
- **LongPressTracker**：DOM 事件断言：pointMenu.hidden、#pointTitle、600ms 内 click 不关闭。
- **PointMenuController**：DOM 断言 + POST /api/route、POST /api/favourites 请求体。
- **StopMenuController**：DOM 断言 + DELETE /api/route/stop/:id 与 toast 文案。
- **StopMarkerController**：DOM 断言：.stopPin 数量/class/innerHTML；hold 500ms 打开菜单。
- **MapButtonsController**：DOM class/localStorage/WS/easeTo 调用断言。
- **SearchController**：DOM 断言 + GET /api/search 请求断言 + map.flyTo 参数。
- **FavouritesController**：DOM 断言 + GET/POST/DELETE /api/favourites 断言。
- **SuggestionController**：DOM 断言 + POST /api/suggestion/{accept,dismiss}。
- **EditModeController**：DOM 断言：body.editing、.wcard、zone.accept/deny、布局 PUT 请求体。
- **PageGesturePolicy**：DOM 断言：dispatchEvent 后 defaultPrevented 值。
- **NavBannerView**：DOM 断言：#navBanner.hidden/.off/.near/.now、#navArrow/#navDist/#navWhat、#navThen。
- **JunctionView**：golden 输入→输出断言 + DOM（laneStrip/进度条/振动调用）。
- **LaneSvgRenderer**：DOM 断言：laneStrip innerHTML/path 坐标；缓存 key 不重建。
- **NavView**：state→DOM 快照断言。
- **MapEngine**：桩断言：setStyle 层结构、jumpTo 参数、setLayoutProperty、事件注册。
- **MapView**：DOM/桩断言：style 重建后相机保持、cityLabel marker 增删、route source setData。
- **CameraController**：按帧调用序列断言 jumpTo(center/zoom/bearing/pitch/padding) golden；REQ-BUG-1 像素回归。
- **TruckMarker**：DOM 断言 marker 位置/旋转；REQ-BUG-1 translateY 无翻转。
- **SpriteNormalizer**：style layer icon-size 表达式逐项断言。
- **CityLabelVisibility**：DOM 断言 marker addTo/remove 次数。
- **RouteLineSmoother**：golden 折线输出断言。
- **WidgetSystem**：DOM 断言：.zone>.w 数量/class/文本；单 widget 抛错隔离。
- **LayoutManager**：layoutKey 四组合断言 + PUT /api/settings 请求体。
- **GaugePresenters**：模型 golden + DOM 文本/class/dashoffset 断言。
- **CardPresenters**：模型 golden + DOM（状态/百分比/条宽）断言。
- **OtherCardPresenters**：模型 + DOM 断言。
- **SettingsStore**：PUT /api/settings 请求体 + WS settings 广播后 DOM 更新。
- **SettingsUi**：DOM 断言：7 tab/控件类型/step 防抖/PUT 请求体/scrollTop 保留。
- **ThemeResolver**：纯函数 golden + DOM body.dataset/meta content/style 重建。
- **Formatters**：表驱动字符串 golden。
- **ClientProtocol**：网络断言：ws URL、重连 1500ms、send JSON 形状、未知 type 忽略。
- **DashboardHttpClient**：网络断言：method/path/body/headers/错误 toast。
- **SpeechOutputController**：桩断言：utterance 字段/voice 选择/cancel 调用。
- **KeepAwakeController**：桩断言：request/release/video play/pause/visibility 行为。
- **VehicleControls**：WS send 断言 + 按钮 label/LED DOM；hold 分段时序。
- **ActionPromptController**：DOM 断言：#actionPrompt/#apTitle/#apGo + WS action。
- **DashboardRenderer**：state→DOM 快照 + 相机/marker/junction 调用序列。
- **WebDashboard**：启动后 DOM/WS/HTTP/keepAwake 调用断言。
- **DemoBackend**：假 fetch/WS 断言：hello/state 序列、API 全端点、query 参数。
- **ConnectPage**：DOM 断言：URL/QR/状态点；3s 轮询。
- **SetupPage**：DOM 断言：步骤图标/进度/错误/重试请求；失败后跳转 /connect。
- **MapInitOptions**：构造参数断言（style 层/中心/zoom/limits）。
- **通用**：固定 viewport（如 1280×800 与 402×791 各一组）、locale=en-US、fake timers；网络断言捕获 method/path/body/headers；WS 断言帧序列；像素/布局断言用截图或 DOM rect。

## 7. 缺口与风险

| 项 | 说明 | 影响 | 负责 |
|---|---|---|---|
| REQ-WEB-004/005/007 无 P1 测试 | 静态服务/PWA/语言为资产或服务端契约 | P5 需补 HTTP/DOM 断言 | P2/P5 + WP7 |
| REQ-WEB-025/026（REQ-BUG-1/2） | 缺陷：subpixelPositioning 缺失、bearing 收敛角未修 | P5 必须做像素/角度回归 | P5 修复轮 |
| connect/setup 页（REQ-WEB-100..102） | HTML 内联脚本不在 coverage-scope，无 P1 测试 | 需浏览器自动化验证 | P2/P5 |
| REQ-UIAPI 已定稿（P2-W2j） | 66 条 REQ 已对齐；剩余 12 项 @pending 见 §4.2 | 未决 units/REQ-TEL/REQ-MAP/REQ-PLAT 影响接口细节 | app-server/REQ-TEL/REQ-MAP/REQ-PLAT |
| ADR-006 箭头对齐 | pos.b/posBearing 契约已定稿，服务端/客户端实现待 P4/P5 | P5 需按 BUG-2 样本做箭头对齐/像素回归 | P4/P5 |
| ADR-007 route 并发 | 串行排队为有意差异；P1 现状 200+旧 route | P5 按修复后行为验收，P4 需可确定性测试 | P4/P5 |
| C2 web 相关剩余 9 名（P2-gate 后） | Clock/Degrees/GameMinutes/JsonObject/JsonValue/JunctionInfo/LngLat/Nullable/SuggestionContext 属 libs/nav/server/build 权威（IF-IDX-21/24/18/05），非 protocol↔web | 项目级 C2 仍非 0，但不属本任务范围 | 各域 owner/lead |
| 浏览器专有路径（wake lock/video/fullscreen/vibrate） | P1 用桩覆盖，真实浏览器策略不同 | P5 用 Playwright 在真实浏览器复核 | P5 |
| WebSpeech voice 列表 | 依赖浏览器/系统语音，跨平台不同 | P5 允许 voice 名称差异，只断言选择规则与字段 | P5 |
| MapLibre 版本 | 网关 5.18.0；P6/P5 若升级需复核 style/表达式语义 | 接口以 JSON 契约表达，不绑定 API 细节 | P6 |

## 8. 维护规则

1. web.ts 与 REQ-WEB 同源：任何 REQ 行为变更必须同步接口注释与本文矩阵（同一提交）。
2. 新增接口遵循：一个可观察行为面一个接口；数据/行为分离；方法/字段注释含 @req/@source/@units/@pending；Go 名写 @go。
3. 本文 §2/§3 可由 web.ts 重新抽取（脚本逻辑：按 export 声明 + 紧邻 JSDoc 收集 REQ；P1 列取 TRACEABILITY-WEB §2）；§1/§4/§5 为人工维护。
4. P3 阶段把 TBD-WEB-xxx 计划测试名回填 §3；P4 完成后把 Go 包/接口路径回填 §5；剩余 12 项 @pending 按 §4.4 后续任务逐项清除（REQ-UIAPI §7-3/4、REQ-TEL、REQ-MAP、REQ-PLAT 定稿后）。
5. 抽查规则：随机 5 条 REQ → §3 能定位接口锚点与 P1 测试；随机 5 个行为接口 → 方法均带 @req 且能映射 REQ；随机 3 个数据接口 → §4 无遗留 @pending 或已登记。

## 9. 变更记录

| 版本 | 日期 | 变更 |
|---|---|---|
| P2-W2b-1 | 2026-12-03 | 初版：2993 行 / 294 导出声明，45 处 @pending；REQ-WEB 90/90 锚点 |
| **P2-W2j-1** | 2026-12-03 | 按 REQ-UIAPI（66 REQ）+ ADR-006/007 更新：清除 19 项已定稿 @pending；@pending 45→12；新增 pos.b/posBearing、getMeta/suggestStop、MapMeta/SuggestedStop、RouteStep.duration；RestPlan.lngLat 必填化；REQ-UIAPI 66/66 锚点；tsc --strict 通过 |
| **P2-gate-1** | 2026-12-03 | P2-gate task-58：94 个协议/设置/WS/API 类型 re-export protocol.ts（protocol↔web dup 71→0，导出 296→202）；C4 WEB 93.3%→100%；C5 web 281/281 @pure/@stateful、units/coords 0 缺失；@pending web 12→5；tsc --strict PASS |

---
生成记录：2026-12-03（P2-gate-1），依据 web.ts（2553 行 / 202 导出声明，其中 94 类 re-export protocol.ts）、REQ-WEB.md（90 REQ）、REQ-UIAPI.md（66 REQ）、INTERFACE-MAP-PROTOCOL §4.1、ADR-006/007、TRACEABILITY-WEB.md（137 用例）、TRACEABILITY-UIAPI.md（80 用例）；gate C4 WEB 100%、C5 WEB 0 缺失、protocol↔web 重名 0；npx tsc --noEmit --strict PASS；web 内 @pending 5 处（§4.2）。
