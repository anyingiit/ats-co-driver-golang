/**
 * ATS Co-Driver — Web UI 域接口定义（P2-W2b；P2-W2j 按 REQ-UIAPI/ADR-006/007 更新；P2-gate task-58 改为 protocol.ts 权威再导出）
 * =============================================
 *
 * 状态：P2 草案（2026-12-03，web agent；P2-W2j 基于 REQ-UIAPI（66 REQ）+ ADR-006/007；
 *       P2-gate task-58 按 INTERFACE-MAP-PROTOCOL §4.1 把 94 个协议/设置/WS/API 类型改为
 *       protocol.ts 权威 re-export，消除 protocol↔web 重复声明；web 仅保留行为/渲染/Capability 接口）。
 *       依据 REQ-WEB.md（90 REQ）、REQ-UIAPI.md（66 REQ）、INTERFACE-MAP-PROTOCOL 与 P1-WP8/WP7 测试。
 *
 * 目的：
 *   1. 把 Web 仪表盘 100% 的可观察行为抽象为语言中立接口；
 *   2. P2 当前语言（TS）重实现的依据；
 *   3. P3/P4 Go 实现的依据（Go 接口与本文一一对应，映射见 INTERFACE-MAP-WEB.md）；
 *   4. P5/P7 UI 行为对照的检查表（DOM/网络/像素断言）。
 *
 * 范围：浏览器端（web/app.js、widgets.js、demo.js、index.html、connect.html、setup.html、
 *       manifest.webmanifest、app.css）的外部可观察行为；服务端 HTTP/WS 的权威 schema 属
 *       REQ-UIAPI（已定稿草案，66 REQ；本文为客户端消费视图，仅未决字段标 @pending）。
 *
 * 语言中立规则（P4 Go 翻译必须机械可对应）：
 *   - 不使用任何 DOM/浏览器特定类型（无 HTMLElement/Event/WebSocket/MapLibre 类型）；
 *     所有浏览器能力以 capability 接口注入（Clock/Timers/FrameLoop/KeyValueStore/...）。
 *   - 数据用 interface/type + JsonValue；方法只收发本文定义的中立类型。
 *   - 每个方法/字段用 JSDoc 标注：@req（REQ-WEB 编号）、@source（原实现行号）、@units、
 *     @pending（仅保留仍待 REQ-TEL/REQ-MAP/app-server 确认的字段）、@default（默认值）、@go（Go 对应名）。
 *   - 语义约束（可见性/时序/优先级）写在注释中，不只写类型。
 *
 * Go 机械翻译约定：
 *   | TS 形式                      | Go 形式                                                   |
 *   |------------------------------|-----------------------------------------------------------|
 *   | interface (数据)             | struct（字段按声明顺序，JSON tag 由 @json 注释给出）      |
 *   | interface (行为)             | interface（方法一一对应，命名按 @go）                     |
 *   | type A = 'a' | 'b'          | type A string; const A_A A = "a"; ...                     |
 *   | T | null                     | *T（或 T + bool，若 null 与零值语义不同；见注释）         |
 *   | readonly T[]                 | []T（调用方只读约定）                                     |
 *   | Record<K, V>                 | map[K]V                                                   |
 *   | number（整数/毫秒/角度）     | int64（毫秒/游戏分钟）/ float64（角度/米/mps/zoom）       |
 *   | () => void / (x) => void     | func() / func(x)                                          |
 *   | Promise<T>                   | (T, error)（Go 无 Promise；异步语义按注释的“立即返回/回调”拆分）|
 *   | JsonValue                    | json.RawMessage（或 any，按注释的 @json 约束）            |
 *   | ? 可选成员                   | 指针字段或 (value, ok)；@optional 注释说明                |
 *
 * 命名：TS 接口 FooBar → Go 接口 FooBar；实现由 P4 决定（Go 侧不重写浏览器 UI，
 *       但 P6 跨平台若需无头/桌面壳，可用该接口 + 前端适配层实现；见 master plan D2）。
 *
 * 关联：REQ-WEB.md（需求全文）、TRACEABILITY-WEB.md（测试映射）、
 *       REQ-UIAPI.md（HTTP/WS/持久化服务端契约，66 REQ）、TRACEABILITY-UIAPI.md（服务端测试映射）、
 *       ADR-006/ADR-007（本次更新依据）、README.md（接口规范）。
 */

// ============================================================================
// 协议权威再导出（protocol.ts = 线上/持久化 schema 唯一声明点；P2-gate task-58）
//   依据 INTERFACE-MAP-PROTOCOL §4.1：web.ts 删除 94 个与 protocol.ts 重复的声明，
//   仅保留受控白名单 re-export；行为/渲染/Capability/ClientProtocol 接口仍由本文件定义。
//   ConnectionState 保留为 WsConnectionState 的 web 兼容别名（不新增重复名）。
// ============================================================================
import type {
  EpochMillis, Fraction, Id, Metres, Millis, Mps, Percent, Seconds, ZoomLevel,
  HttpRequestSpec, ActionPromptSettings, AppSettings, CameraSettings, CarControlMix,
  CardWidgetId, ControlWidgetId, DamageSettings, DeepPartial,
  DeliverySettings, EtaSettings, FuelPreference, FuelSettings, GaugeWidgetId,
  JunctionSettings, LayoutKey, MapDlcMode, PlainButtonWidgetId, RestPreference,
  RestSettings, RouteMode, SettingsPatch, SpeedingSettings, StoredLayouts, SuggestionMode,
  ThemeMode, Units, VoiceOutput, VoiceSettings, WidgetId, WidgetZone, ZoneLayouts,
  ChannelValue, DamageInfo, DashboardState, DeliveryTiming, FacilityIcon, GameInfo,
  JobInfo, JobProgress, LaneInfo, NavState, PlaceInfo, PositionMessage, RestPlan,
  RestPlanType, RouteStep, RouteStop, RouteViewModel, StopKind, SuggestedStop, Suggestion,
  SuggestionKind, SuggestionStop, TelemetryChannels, TelemetryEvent, TimeZoneInfo,
  TripPlan, TripPlanStop, TruckLimits, WsActionMessage, WsArrivedMessage, WsClientMessage,
  WsHelloMessage, WsMapDataMessage, WsNoticeMessage, WsPosMessage, WsPressMessage,
  WsRefuelMessage, WsRouteMessage, WsSayMessage, WsServerMessage, WsSettingsMessage,
  WsStateMessage, WsSuggestionMessage, ApiErrorResponse, CityLabel, ConnectInfo, Favourite,
  MapDlcInfo, MapMeta, PickedPoint, RouteRequestMode, SearchResult, WsConnectionState
} from './protocol';
export type {
  EpochMillis, Fraction, Id, Metres, Millis, Mps, Percent, Seconds, ZoomLevel,
  HttpRequestSpec, ActionPromptSettings, AppSettings, CameraSettings, CarControlMix,
  CardWidgetId, ControlWidgetId, DamageSettings, DeepPartial,
  DeliverySettings, EtaSettings, FuelPreference, FuelSettings, GaugeWidgetId,
  JunctionSettings, LayoutKey, MapDlcMode, PlainButtonWidgetId, RestPreference,
  RestSettings, RouteMode, SettingsPatch, SpeedingSettings, StoredLayouts, SuggestionMode,
  ThemeMode, Units, VoiceOutput, VoiceSettings, WidgetId, WidgetZone, ZoneLayouts,
  ChannelValue, DamageInfo, DashboardState, DeliveryTiming, FacilityIcon, GameInfo,
  JobInfo, JobProgress, LaneInfo, NavState, PlaceInfo, PositionMessage, RestPlan,
  RestPlanType, RouteStep, RouteStop, RouteViewModel, StopKind, SuggestedStop, Suggestion,
  SuggestionKind, SuggestionStop, TelemetryChannels, TelemetryEvent, TimeZoneInfo,
  TripPlan, TripPlanStop, TruckLimits, WsActionMessage, WsArrivedMessage, WsClientMessage,
  WsHelloMessage, WsMapDataMessage, WsNoticeMessage, WsPosMessage, WsPressMessage,
  WsRefuelMessage, WsRouteMessage, WsSayMessage, WsServerMessage, WsSettingsMessage,
  WsStateMessage, WsSuggestionMessage, ApiErrorResponse, CityLabel, ConnectInfo, Favourite,
  MapDlcInfo, MapMeta, PickedPoint, RouteRequestMode, SearchResult
} from './protocol';
export { DEFAULT_SETTINGS } from './protocol';

// ============================================================================
// 基础类型权威再导出（libs.ts = 基础类型/单位唯一声明点；ADR-008；P2-gate task-107 C2 收敛）
//   Degrees/GameMinutes/LngLat/Nullable/JsonValue/JsonObject 改为 import + re-export，
//   web 不再重复声明（原副本与 libs 完全同义）。
// ============================================================================
import type {
  Degrees,
  GameMinutes,
  JsonObject,
  JsonValue,
  LngLat,
  Nullable,
} from './libs';
export type { Degrees, GameMinutes, JsonObject, JsonValue, LngLat, Nullable };

/** WS 连接状态（protocol 权威名 WsConnectionState 的 web 兼容别名）。@req REQ-WEB-090 */
export type ConnectionState = WsConnectionState;

/**
 * REQ-WEB 覆盖索引（90/90；P2-gate task-58 自动校验锚点；权威定义见 REQ-WEB.md）。
 * @req REQ-WEB-001
 * @req REQ-WEB-002
 * @req REQ-WEB-003
 * @req REQ-WEB-004
 * @req REQ-WEB-005
 * @req REQ-WEB-006
 * @req REQ-WEB-007
 * @req REQ-WEB-008
 * @req REQ-WEB-010
 * @req REQ-WEB-011
 * @req REQ-WEB-012
 * @req REQ-WEB-013
 * @req REQ-WEB-014
 * @req REQ-WEB-015
 * @req REQ-WEB-016
 * @req REQ-WEB-017
 * @req REQ-WEB-020
 * @req REQ-WEB-021
 * @req REQ-WEB-022
 * @req REQ-WEB-023
 * @req REQ-WEB-024
 * @req REQ-WEB-025
 * @req REQ-WEB-026
 * @req REQ-WEB-027
 * @req REQ-WEB-030
 * @req REQ-WEB-031
 * @req REQ-WEB-032
 * @req REQ-WEB-033
 * @req REQ-WEB-034
 * @req REQ-WEB-035
 * @req REQ-WEB-036
 * @req REQ-WEB-037
 * @req REQ-WEB-038
 * @req REQ-WEB-039
 * @req REQ-WEB-040
 * @req REQ-WEB-041
 * @req REQ-WEB-042
 * @req REQ-WEB-043
 * @req REQ-WEB-044
 * @req REQ-WEB-045
 * @req REQ-WEB-046
 * @req REQ-WEB-047
 * @req REQ-WEB-050
 * @req REQ-WEB-051
 * @req REQ-WEB-052
 * @req REQ-WEB-053
 * @req REQ-WEB-054
 * @req REQ-WEB-055
 * @req REQ-WEB-056
 * @req REQ-WEB-057
 * @req REQ-WEB-058
 * @req REQ-WEB-059
 * @req REQ-WEB-060
 * @req REQ-WEB-061
 * @req REQ-WEB-062
 * @req REQ-WEB-063
 * @req REQ-WEB-064
 * @req REQ-WEB-065
 * @req REQ-WEB-066
 * @req REQ-WEB-067
 * @req REQ-WEB-068
 * @req REQ-WEB-069
 * @req REQ-WEB-070
 * @req REQ-WEB-071
 * @req REQ-WEB-072
 * @req REQ-WEB-073
 * @req REQ-WEB-074
 * @req REQ-WEB-075
 * @req REQ-WEB-076
 * @req REQ-WEB-077
 * @req REQ-WEB-078
 * @req REQ-WEB-079
 * @req REQ-WEB-080
 * @req REQ-WEB-081
 * @req REQ-WEB-082
 * @req REQ-WEB-090
 * @req REQ-WEB-091
 * @req REQ-WEB-092
 * @req REQ-WEB-093
 * @req REQ-WEB-094
 * @req REQ-WEB-095
 * @req REQ-WEB-096
 * @req REQ-WEB-097
 * @req REQ-WEB-100
 * @req REQ-WEB-101
 * @req REQ-WEB-102
 * @req REQ-WEB-110
 * @req REQ-WEB-120
 * @req REQ-WEB-121
 * @req REQ-WEB-122
 */



// ============================================================================
// 0. 基础类型（所有接口共用；单位/坐标系在字段注释中给出）
//    - Millis/EpochMillis/Seconds/Metres/Mps/Percent/Fraction/Id/ZoomLevel：re-export protocol.ts；
//    - Degrees/GameMinutes/LngLat/Nullable/JsonValue/JsonObject：re-export libs.ts（ADR-008；task-107）；
//    - 本段仅保留 web 自有中立类型（VoidHandler/Handler/...）。
// ============================================================================

/** 无返回值回调。 */
export type VoidHandler = () => void;
/** 通用事件回调。 */
export type Handler<T> = (arg: T) => void;

/** 可取消的定时器句柄（不透明）。 */
  /** 定时器句柄（不透明；仅用于 clear*）。@units ms（实现相关句柄） */
export type TimerId = number;
/** 取消函数（不透明）。 */
export type Unsubscribe = () => void;

// ============================================================================
// 1. 浏览器能力注入（测试/P5 可替换实现；Go 侧由宿主壳提供）
// ============================================================================

/** 单调时钟。@req REQ-WEB-021、REQ-WEB-022 @source AJ:412-468 @go Clock */
export interface Clock {
  /** 单调递增毫秒（performance.now 语义；不受系统时间调整影响）。 @pure @units ms */
  nowMs(): Millis;
  /** 纪元毫秒（Date.now 语义；用于振动/提示去抖等墙钟逻辑）。 @pure @units ms */
  epochMs(): EpochMillis;
}

/** 定时器能力（测试用 fake timers 驱动；Go 用 time.AfterFunc / Ticker）。@go Timers */
export interface Timers {
  /** @stateful @units 见参数/返回值注释 */
  setTimeout(callback: VoidHandler, delayMs: number): TimerId;
  /** @stateful */
  clearTimeout(id: TimerId): void;
  /** @stateful @units 见参数/返回值注释 */
  setInterval(callback: VoidHandler, periodMs: number): TimerId;
  /** @stateful */
  clearInterval(id: TimerId): void;
}

/** 动画帧循环（相机每帧更新；实现必须持续调度直到 stop）。@req REQ-WEB-022 @source AJ:430-468 @go FrameLoop */
export interface FrameLoop {
  /** 启动循环：每帧回调一次 nowMs（单调毫秒）。重复 start 视为幂等。 @stateful @units ms */
  start(onFrame: Handler<Millis>): void;
  /** 停止循环（幂等）。 @stateful */
  stop(): void;
}

/** 设备本地键值存储（localStorage 语义；读写异常必须静默降级）。@req REQ-WEB-035 @source AJ:5-8 @go DeviceStore */
export interface DeviceStore {
  /** 读取并 JSON.parse；异常/缺失→fallback。@default fallback @stateful */
  getJson<T>(key: DeviceStoreKey, fallback: T): T;
  /** JSON.stringify 后写入；异常（私有模式/配额）静默忽略。 @stateful */
  setJson(key: DeviceStoreKey, value: JsonValue): void;
}

/** 设备持久化键（前缀 dl. 由实现添加；这里只给逻辑键）。@req REQ-WEB-035、REQ-WEB-078、REQ-WEB-081 */
export type DeviceStoreKey =
  | 'headingUp'
  | 'mapButtonsFolded'
  | 'panelHidden'
  | 'winL'
  | 'winR'
  | 'radioOn'
  | 'speakHere';

/** 页面可见性（document.visibilityState 语义）。@req REQ-WEB-079 @go VisibilityState */
export type VisibilityState = 'visible' | 'hidden' | 'prerender';

/** 视口尺寸（CSS px）。@units css-px */
export interface ViewportSize {
  readonly width: number;
  readonly height: number;
}

/** 屏幕尺寸（CSS px；layoutKey 用短边判断 tablet）。@units css-px @req REQ-WEB-061 @source WJ:509-512 */
export interface ScreenSize {
  readonly width: number;
  readonly height: number;
}

/** 振动能力（不支持时静默）。@req REQ-WEB-051/056/069 等 @source AJ 各 vibrate @go Vibration */
export interface Vibration {
  /** pattern 为毫秒时长序列（如 [80,60,80]）；不可用时无操作。 @stateful @units rate(-10..10) */
  vibrate(pattern: readonly number[]): void;
}

/** Web Speech 合成能力。@req REQ-WEB-078 @source AJ:1205-1215 @go SpeechSynthesis */
export interface SpeechSynthesisCapability {
  readonly available: boolean;
  /** 当前可用 voice 列表（浏览器可能异步加载；空数组合法）。 @stateful */
  listVoices(): readonly SpeechVoice[];
  /** 朗读（实现负责 lang/rate/volume 设置与 voice 选择）。 @stateful */
  speak(utterance: SpeechUtterance): void;
  /** 取消当前队列（urgent）。 @stateful */
  cancel(): void;
}

/** 语音 voice 描述（语言 + 名称；选择规则见 REQ-WEB-078）。 */
export interface SpeechVoice {
  /** BCP-47 语言标签，如 'en-US'。 */
  readonly lang: string;
  /** voice 名称（用于 natural/google/neural 正则匹配）。 */
  readonly name: string;
}

/** 一次朗读请求（实现按 REQ-WEB-078 映射到 SpeechSynthesisUtterance）。 */
export interface SpeechUtterance {
  readonly text: string;
  /** 语言固定 'en-US'（REQ-WEB-007/078）。 */
  readonly lang: string;
  /** 0.5..2（=clamp(0.5,2,1+rate/10)），由调用方或实现按注释计算。 */
  readonly rate: number;
  /** 0..1（=clamp(0,1,volume/100)）。 */
  readonly volume: number;
  /** 是否 urgent（true 时先 cancel）。 */
  readonly urgent: boolean;
}

/** 屏幕常亮能力（Screen Wake Lock + video 回退）。@req REQ-WEB-079 @source AJ:1217-1257 @go WakeLockController */
export interface WakeLockController {
  /** 请求保持唤醒（visible + settings.keepAwake 时）。可重复调用，实现自行去重。 @stateful */
  keepAwake(): Promise<void>;
  /** 释放唤醒（隐藏/关闭设置/页面卸载）。 @stateful */
  release(): void;
  /** 当前是否持有 wake lock（用于测试/诊断）。 @stateful */
  isHeld(): boolean;
}

/** 全屏能力（可选；不支持时调用无操作）。@req REQ-WEB-036 @source AJ:360 @go Fullscreen */
export interface FullscreenCapability {
  readonly supported: boolean;
  /** 当前是否处于全屏。 @stateful */
  isFullscreen(): boolean;
  /** 进入全屏（需要用户手势；实现失败可静默）。 @stateful */
  request(): void;
  /** 退出全屏。 @stateful */
  exit(): void;
}

/** 浏览器/运行环境能力集合（由宿主注入；测试与 P5 用桩替换）。@go BrowserCapabilities */
export interface BrowserCapabilities {
  readonly clock: Clock;
  readonly timers: Timers;
  readonly frames: FrameLoop;
  readonly store: DeviceStore;
  readonly vibration: Vibration;
  readonly speech: SpeechSynthesisCapability;
  readonly wakeLock: WakeLockController;
  readonly fullscreen: FullscreenCapability;
  /** 页面源（'http://host:port'；用于组装 /tiles、/sprites 绝对 URL）。@req REQ-WEB-014 @source AJ:229-232 */
  readonly origin: string;
  /** document.location.host（WS URL 用）。@req REQ-WEB-090 @source AJ:1168 */
  readonly host: string;
  /** 是否安全上下文（wakeLock 前置条件）。@req REQ-WEB-079 @source AJ:1242 */
  readonly isSecureContext: boolean;
  /** 页面可见性（可查询；变化通过 UiShell.onVisibilityChange 通知）。 */
  readonly visibility: VisibilityState;
  readonly screen: ScreenSize;
  readonly viewport: ViewportSize;
  /** fetch 能力（同源 JSON；由 ClientProtocol 校准实现使用；失败降级不阻塞 UI，见 REQ-WEB-006）。@req REQ-WEB-006、REQ-WEB-093 @source AJ:1160-1165 @stateful */
  fetchJson(request: HttpRequestSpec): Promise<HttpJsonResult>;
  /** WebSocket 工厂（协议层使用；测试注入假实现）。@req REQ-WEB-090 @source AJ:1167-1187 @stateful */
  openWebSocket(url: string, handlers: WebSocketHandlers): SocketConnection;
}


// ============================================================================
// 2. 设置契约（SettingsStore 的数据模型；服务端 DEFAULT_SETTINGS 的客户端视图）
//    权威 schema：REQ-UIAPI §2.2；P2-gate 后 AppSettings/DEFAULT_SETTINGS/settings 子类型全部
//    re-export protocol.ts（32 个符号）。本段仅保留 web 自有常量（ZONE_LABELS/THEME_CYCLE 等）。
// ============================================================================


/** 区域显示名（编辑模式标签）。@source WJ:117 */
export const ZONE_LABELS: Readonly<Record<WidgetZone, string>> = {
  quick: 'Map shortcuts',
  cluster: 'Instrument cluster',
  side: 'Side panel',
  dock: 'Dock',
};


/** settings 读取（顶层 path 查询，如 'fuel.thresholdPct'）。@req REQ-WEB-071 @source AJ:1143 */
export type SettingsPathGet = <T = JsonValue>(settings: AppSettings | null, path: string) => T | undefined;

/** 设置选择/循环顺序（地图主题按钮）。@req REQ-WEB-076 @source AJ:369 */
export const THEME_CYCLE: readonly ThemeMode[] = ['auto', 'day', 'night'];

// ============================================================================
// 3. 遥测/仪表盘状态契约（WS state/pos 的客户端消费视图）
//    P2-gate：DashboardState/PositionMessage/JobInfo/RouteViewModel/... 等 28 个视图模型已
//    re-export protocol.ts；本段仅保留 TelemetryChannelKey（REQ-TEL 未定稿，web 客户端键集合）。
// ============================================================================


/** 客户端已知的 telemetry channel 键（开放 map；服务端可发更多）。@req REQ-WEB-064、REQ-UIAPI-103 @pending 语义/取值属 REQ-TEL（未定稿） */
export type TelemetryChannelKey =
  | 'truck.speed'
  | 'truck.engine.rpm'
  | 'truck.displayed.gear'
  | 'truck.engine.enabled'
  | 'truck.electric.enabled'
  | 'truck.light.beam.low'
  | 'truck.light.beam.high'
  | 'truck.light.beacon'
  | 'truck.hazard.warning'
  | 'truck.lblinker'
  | 'truck.rblinker'
  | 'truck.brake.parking'
  | 'truck.cruise_control'
  | 'truck.wipers'
  | 'truck.fuel.warning'
  | 'truck.fuel.range'
  | 'truck.navigation.speed.limit'
  | 'truck.navigation.distance'
  | 'rest.stop'
  | 'game.time'
  | 'truck.world.placement';


// ============================================================================
// 4. 页面/静态资源/PWA 契约（UiShell）
// ============================================================================

/** 页面标识。@req REQ-WEB-001、REQ-WEB-100、REQ-WEB-101 @go PageId */
export type PageId = 'index' | 'connect' | 'setup';

/** 页面路由（Co-Driver server 静态映射）。@req REQ-WEB-004 @source SB:2726-2735 */
export const STATIC_ROUTE_TO_FILE: Readonly<Record<string, string>> = {
  '/': 'index.html',
  '/connect': 'connect.html',
};

/** 静态资源响应契约。@req REQ-WEB-004 @source SB:2406-2427 */
export interface AssetResponse {
  /** HTTP 状态：200/204/304/400/403/404/500。 */
  readonly status: number;
  /** Content-Type；见 MIME 表。 */
  readonly contentType: string;
  /** Cache-Control 头；静态资源固定 'no-cache'。 */
  readonly cacheControl: string;
  /** 瓦片 ETag（仅 /tiles/*；304 判定用）。@optional */
  readonly etag?: string;
  /** 响应体字节（204/304 为空）。 */
  readonly body?: Uint8Array;
  /** 纯文本错误体（404 'not found' 等）。@optional */
  readonly text?: string;
}

/** Co-Driver server 静态资源接口（P4 Go 实现必须满足；web 域只消费）。@req REQ-WEB-004 @go StaticAssetServer */
export interface StaticAssetServer {
  /** MIME 表：.html→text/html; charset=utf-8、.js→text/javascript; charset=utf-8、.css→text/css、.json→application/json、.webmanifest→application/manifest+json、.svg→image/svg+xml、.png→image/png，其它 application/octet-stream。@source SB:2406-2414 @stateful */
  mimeType(path: string): string;
  /** GET 静态文件（/、/connect、APP_DIR 其它路径、/maplibre/*、/sprites[@2x].json|png）。路径含 '..' → 403。@source SB:2718-2735 @stateful */
  serveStatic(path: string): AssetResponse;
  /** GET /tiles/:z/:x/:y.pbf：If-None-Match 命中→304+ETag；无瓦片→204；否则 200 application/x-protobuf + ETag + no-cache。@source SB:2489-2511 @stateful @units 见参数/返回值注释 */
  serveTile(z: number, x: number, y: number, ifNoneMatch?: string): AssetResponse;
  /** GET /api/qr.svg?u=<url>：URL 必须匹配 http://<IPv4>:<port>/?；否则 400；成功 image/svg+xml + no-cache。@source SB:2527-2549 @stateful */
  serveQrCode(targetUrl: string): AssetResponse;
}

/** PWA manifest 字段契约（静态资产）。@req REQ-WEB-005 @source MAN:1-12 @go Manifest */
export interface ManifestContract {
  readonly name: string;
  readonly shortName: string;
  readonly startUrl: string;
  readonly display: 'fullscreen' | 'standalone' | 'minimal-ui' | 'browser';
  readonly orientation: string;
  readonly backgroundColor: string;
  readonly themeColor: string;
  readonly icons: readonly ManifestIcon[];
}

/** manifest 图标。 */
export interface ManifestIcon {
  readonly src: string;
  readonly sizes: string;
  readonly type: string;
  readonly purpose: string;
}

/** 页面 head 必需元数据（外部可观察的 DOM 契约）。@req REQ-WEB-001、REQ-WEB-007 @source IDX:1-14 */
export interface DocumentHeadContract {
  readonly charset: string;
  readonly lang: string;
  readonly translateDisabled: boolean;
  readonly viewport: string;
  readonly themeColorMeta: string;
  readonly mobileWebAppCapable: boolean;
  readonly appleMobileWebAppCapable: boolean;
  readonly notranslate: boolean;
  readonly manifestHref: string;
  readonly title: string;
  /** 初始 body data-theme 属性值。@source IDX:15 */
  readonly initialBodyTheme: ThemeMode;
}

/** 脚本加载顺序（经典脚本；顺序不可变；条件 demo 加载对应 REQ-WEB-003）。@req REQ-WEB-002、REQ-WEB-003、REQ-WEB-008 @source IDX:156-160 */
export type ScriptLoadStep =
  | { readonly kind: 'vendor'; readonly src: 'maplibre/maplibre-gl.js' }
  | { readonly kind: 'conditional-demo'; readonly src: 'demo.js'; readonly condition: 'query-has-demo' }
  | { readonly kind: 'widgets'; readonly src: 'widgets.js' }
  | { readonly kind: 'app'; readonly src: 'app.js' };

/** 页面脚本顺序。@req REQ-WEB-002 */
export const SCRIPT_LOAD_ORDER: readonly ScriptLoadStep[] = [
  { kind: 'vendor', src: 'maplibre/maplibre-gl.js' },
  { kind: 'conditional-demo', src: 'demo.js', condition: 'query-has-demo' },
  { kind: 'widgets', src: 'widgets.js' },
  { kind: 'app', src: 'app.js' },
];

/** index.html 必需元素 id（缺一则启动失败）。@req REQ-WEB-002 @source IDX:23-154 */
export type RequiredElementId =
  | 'app' | 'mapWrap' | 'map' | 'console'
  | 'zone-quick' | 'zone-cluster' | 'zone-side' | 'zone-dock'
  | 'navBanner' | 'navArrow' | 'navDist' | 'navWhat' | 'navThen' | 'navThenArrow' | 'laneStrip' | 'navProgress' | 'navProgressBar'
  | 'searchBox' | 'searchInput' | 'searchResults'
  | 'mapButtons' | 'btnFold' | 'btnRecenter' | 'btnOrient' | 'btnSearch' | 'btnTheme' | 'btnEdit' | 'btnSettings'
  | 'actionPrompt' | 'apIcon' | 'apTitle' | 'apSub' | 'apInfo' | 'apGo' | 'apClose'
  | 'connBadge' | 'btnPanel'
  | 'editBar' | 'editAdd' | 'editReset' | 'editDone'
  | 'drawer' | 'drawerList'
  | 'pointMenu' | 'pointTitle' | 'pmNavigate' | 'pmReplace' | 'pmFavourite' | 'pmCancel'
  | 'stopMenu' | 'stopTitle' | 'smRemove' | 'smCancel'
  | 'suggestion' | 'sugReason' | 'sugStop' | 'sugInfo' | 'sugDetail' | 'sugGo' | 'sugLater'
  | 'jobSheet' | 'jobEmpty' | 'jobCard' | 'jobCargo' | 'jobFrom' | 'jobTo' | 'jobIncome' | 'jobPlanned'
  | 'jobEarliest' | 'jobDue' | 'jobLeft' | 'jobEta' | 'jobSpareLabel' | 'jobSpare' | 'btnSetEarliest'
  | 'favSheet' | 'favList'
  | 'camSheet' | 'camView' | 'camMsg'
  | 'settingsSheet' | 'setSaved' | 'settingsForm'
  | 'toast';

/** 必需元素清单（REQ-WEB §2.1；P4 资源可据此校验）。@req REQ-WEB-002 @source IDX:23-154 */
export declare const REQUIRED_ELEMENT_IDS: readonly RequiredElementId[];

/** 通用关闭按钮契约（[data-close]）。@req REQ-WEB-046 */
export interface CloseButtonSpec {
  /** 目标元素 id。 */
  readonly closeTarget: string;
}

/** 通用按键契约（[data-press]）。@req REQ-WEB-080、REQ-WEB-092 */
export interface PressButtonSpec {
  /** 插件 input mix 名（如 'parking_cams'）。 */
  readonly press: string;
}

/** 可隐藏的 sheet id。@req REQ-WEB-046 @source AJ:366 */
export type SheetId = 'jobSheet' | 'favSheet' | 'camSheet' | 'settingsSheet' | 'pointMenu' | 'stopMenu';

/** body 上的语义 class（JS 切换、CSS 消费）。@req REQ-WEB-037、REQ-WEB-062、REQ-WEB-076、REQ-WEB-035 @source §2.8 */
export type BodyFlag = 'editing' | 'navigating' | 'panelHidden' | 'hideOffTelltales';

/** 页面外壳（UiShell）：DOM 契约、视图切换、overlay 模型与全局 UI 状态。 */
export interface UiShell {
  /** 当前页面 id。@req REQ-WEB-002 @stateful */
  currentPage(): PageId;
  /** 断言/校验必需元素存在（启动期；缺失→错误）。@req REQ-WEB-002 @stateful */
  requireElements(): void;
  /** 设置 body 语义 class。@req REQ-WEB-037/062/076/035 @stateful */
  setBodyFlag(flag: BodyFlag, on: boolean): void;
  /** 设置标题/名称（如 'ATS Co-Driver'）。@req REQ-WEB-001 @stateful */
  setDocumentTitle(title: string): void;
  /** 更新 #connBadge（ok 状态 + 文案）。@req REQ-WEB-096 @stateful */
  setConnectionBadge(badge: ConnectionBadge): void;
  /** toast 显示/隐藏（3 s 自动隐藏由实现用 Timers 调度）。@req REQ-WEB-095 @stateful */
  showToast(text: string): void;
  /** 打开 sheet（先关闭其它 sheet；settingsSheet 先渲染设置表单）。@req REQ-WEB-046 @stateful */
  openSheet(id: SheetId): void;
  /** 关闭全部 sheet。@req REQ-WEB-046 @stateful */
  closeSheets(): void;
  /** 面板显隐（body.panelHidden + 延迟 map.resize）。@req REQ-WEB-035 @stateful */
  setPanelHidden(hidden: boolean): void;
  /** 地图按钮折叠（#mapButtons.folded）。@req REQ-WEB-035 @stateful */
  setMapButtonsFolded(folded: boolean): void;
  /** 地图朝向按钮文案（'N'=北朝上 / '↑'=车头朝上）。@req REQ-WEB-034 @stateful */
  setOrientButtonLabel(northUp: boolean): void;
  /** 复位按钮 on 状态。@req REQ-WEB-034 @stateful */
  setRecenterActive(on: boolean): void;
  /** 搜索框显隐/聚焦。@req REQ-WEB-042 @stateful */
  setSearchBox(visible: boolean, focusInput: boolean): void;
  /** 搜索输入清空。@req REQ-WEB-042 @stateful */
  clearSearchInput(): void;
  /** 搜索建议列表（空数组→隐藏）。@req REQ-WEB-042 @stateful */
  setSearchResults(items: readonly SearchResult[]): void;
  /** 编辑工具栏/抽屉显隐。@req REQ-WEB-037/038 @stateful */
  setEditUi(editing: boolean, drawerOpen: boolean): void;
  /** 设置页保存闪烁（'✓ Saved' 1.4 s）。@req REQ-WEB-073 @stateful */
  flashSettingsSaved(): void;
}

/** 连接徽标状态。@req REQ-WEB-096 @source AJ:669-671 */
export interface ConnectionBadge {
  /** ok 样式（connected && lngLat）。 */
  readonly ok: boolean;
  /** 文案（'Game not running (waiting for the ATS Co-Driver plugin)' / 'Game paused' / 'Waiting for position…' / 'Connecting…' / 'Reconnecting to PC…'）。 */
  readonly text: string;
}

// ============================================================================
// 5. 地图渲染（MapView）与 MapLibre 适配层
// ============================================================================

/** MapLibre layer 类型（客户端使用的子集）。@req REQ-WEB-011 */
export type MapLayerType = 'background' | 'fill' | 'line' | 'symbol';

/** MapLibre source 类型。@req REQ-WEB-011 */
export type MapSourceType = 'vector' | 'geojson';

/** 矢量瓦片 source 规格。@req REQ-WEB-011、REQ-WEB-014 @source AJ:231 @pending source/layer 字段与瓦片 source-layer 待 REQ-MAP（未定稿） */
export interface VectorSourceSpec {
  readonly type: 'vector';
  /** 绝对 URL 模板，含 {z}/{x}/{y}。 */
  readonly tiles: readonly string[];
  readonly minzoom: number;
  readonly maxzoom: number;
}

/** GeoJSON source 规格（route）。@req REQ-WEB-011、REQ-WEB-053 @source AJ:232 */
export interface GeoJsonSourceSpec {
  readonly type: 'geojson';
  /** FeatureCollection 数据。 */
  readonly data: JsonObject;
}

export type MapSourceSpec = VectorSourceSpec | GeoJsonSourceSpec;

/** MapLibre layer 规格（layout/paint 为表达式 JSON）。@req REQ-WEB-011、REQ-WEB-012 @json StyleLayer @pending style layer/source 字段待 REQ-MAP（未定稿） */
export interface MapLayerSpec {
  readonly id: string;
  readonly type: MapLayerType;
  /** 绑定的 source id（background 无）。@optional */
  readonly source?: string;
  /** 矢量 source 的 source-layer。@optional */
  readonly sourceLayer?: string;
  /** 最小 zoom。@optional */
  readonly minzoom?: ZoomLevel;
  /** 过滤表达式。@optional */
  readonly filter?: JsonValue;
  /** 布局属性表达式。@optional */
  readonly layout?: JsonObject;
  /** 绘制属性表达式。@optional */
  readonly paint?: JsonObject;
}

/** 地图样式（version 8）。@req REQ-WEB-011 @source AJ:193-251 @json MapStyle @pending 层/source 全覆盖字段待 REQ-MAP（未定稿） */
export interface MapStyleSpec {
  readonly version: 8;
  /** sprite 绝对 URL（origin + '/sprites'）。@req REQ-WEB-014 */
  readonly sprite: string;
  readonly sources: { readonly game: VectorSourceSpec; readonly route: GeoJsonSourceSpec };
  /** 层顺序即渲染顺序（land/mapAreas/prefabs/roads-case/roads/ferries/route-casing/route/road-shields/company-icons/facility-icons）。@req REQ-WEB-011 */
  readonly layers: readonly MapLayerSpec[];
}

/** 相机状态（MapLibre 可观察量）。@req REQ-WEB-022 @go CameraState */
export interface MapCamera {
  readonly center: LngLat;
  readonly zoom: ZoomLevel;
  /** @units deg */
  readonly bearing: Degrees;
  /** @units deg */
  readonly pitch: Degrees;
}

/** jumpTo/easeTo 参数（MapLibre 语义；padding 单位 CSS px）。@req REQ-WEB-022、REQ-WEB-027 */
export interface MapCameraMove {
  readonly center: LngLat;
  readonly zoom: ZoomLevel;
  /** @units deg */
  readonly bearing: Degrees;
  /** @units deg */
  readonly pitch: Degrees;
  /** padding（top/bottom/left/right）。@units css-px */
  readonly padding: MapPadding;
}

/** 地图内边距。@req REQ-WEB-022 @source AJ:464 */
export interface MapPadding {
  readonly top: number;
  readonly bottom: number;
  readonly left: number;
  readonly right: number;
}

/** 地图事件名（客户端注册的全部）。@req REQ-WEB-010、REQ-WEB-030、REQ-WEB-031、REQ-WEB-032、REQ-WEB-047 @source AJ:267,305,314-317,505-512,651 */
export type MapEventName =
  | 'style.load'
  | 'zoomend'
  | 'dragstart'
  | 'rotatestart'
  | 'zoomstart'
  | 'touchstart'
  | 'touchmove'
  | 'touchend'
  | 'touchcancel'
  | 'mousedown'
  | 'mousemove'
  | 'mouseup'
  | 'contextmenu'
  | 'click';

/** 地图事件负载（MapLibre 事件的中立视图）。@req REQ-WEB-030/031/032/047 */
export interface MapEvent {
  /** 用户直接触发（非程序性）。 */
  readonly originalEvent: boolean;
  /** 屏幕点 CSS px（mousedown/mousemove/touch 等有值）。@optional */
  readonly point?: { readonly x: number; readonly y: number };
  /** 地理坐标。@optional */
  readonly lngLat?: LngLat;
  /** 触摸点数（touch* 事件）。@optional */
  readonly touchCount?: number;
  /** 鼠标按键（mousedown）。@optional */
  readonly button?: number;
}

/** MapLibre 适配层（唯一允许接触 MapLibre 的接口；实现可在浏览器或桩中）。@req REQ-WEB-010 @go MapEngine */
export interface MapEngine {
  /** 创建地图实例（构造参数见 MapInitOptions）。@source AJ:253-267 @stateful */
  create(options: MapInitOptions): void;
  /** 设置样式（主题切换/mapdata 重建）。@req REQ-WEB-016、REQ-WEB-017 @stateful */
  setStyle(style: MapStyleSpec): void;
  /** 立即移动相机。@req REQ-WEB-022 @stateful */
  jumpTo(move: MapCameraMove): void;
  /** 平滑移动（停止跟随时归北）。@req REQ-WEB-030 @stateful @units ms */
  easeTo(move: Partial<MapCameraMove> & { readonly durationMs?: Millis }): void;
  /** 飞行到点（搜索选中）。@req REQ-WEB-042 @stateful @coords [lng,lat] */
  flyTo(move: { readonly center: LngLat; readonly zoom: ZoomLevel }): void;
  /** 当前相机。@req REQ-WEB-027、REQ-WEB-017 @stateful */
  getCamera(): MapCamera;
  /** 地图容器高度（padding 计算用）。@units css-px @req REQ-WEB-022 @source AJ:455,464 @stateful */
  getContainerHeight(): number;
  /** 触发 resize（布局变化后）。@req REQ-WEB-027 @stateful */
  resize(): void;
  /** 取 geojson source 并 setData（route 线）。@req REQ-WEB-053 @stateful */
  setSourceData(sourceId: string, data: JsonObject): void;
  /** 图层是否存在（applyIconSizes 前置）。@req REQ-WEB-013 @source AJ:188 @stateful */
  hasLayer(layerId: string): boolean;
  /** 设置布局属性（icon-size）。@req REQ-WEB-013 @source AJ:189-190 @stateful */
  setLayoutProperty(layerId: string, property: string, value: JsonValue): void;
  /** 注册事件（多次调用累加）。@req REQ-WEB-010 @stateful */
  on(event: MapEventName, handler: Handler<MapEvent>): Unsubscribe;
  /** 注册一次性事件（style.load 后恢复相机）。@req REQ-WEB-016、REQ-WEB-017 @stateful */
  once(event: MapEventName, handler: Handler<MapEvent>): void;
}

/** 地图初始化参数。@req REQ-WEB-010 @source AJ:253-263 */
export interface MapInitOptions {
  /** 容器元素 id（固定 'map'）。 */
  readonly containerId: 'map';
  readonly style: MapStyleSpec;
  readonly center: LngLat;
  readonly zoom: ZoomLevel;
  readonly minZoom: ZoomLevel;
  readonly maxZoom: ZoomLevel;
  /** @default false */
  readonly attributionControl: boolean;
  /** @default true */
  readonly dragRotate: boolean;
  /** @default 60 @units deg */
  readonly maxPitch: Degrees;
}

/** 图标尺寸归一化结果（spriteNorm）。@req REQ-WEB-013 @source AJ:163-191 @go SpriteNormalization */
export interface SpriteNormalization {
  /** company 的 match 表达式，或 1（无需归一）。 */
  readonly company: JsonValue | 1;
  readonly facility: JsonValue | 1;
}

/** sprite 原始尺寸。@req REQ-WEB-013 @source AJ:172-186 */
export interface SpriteSize {
  readonly width: number;
  readonly height: number;
}

/** sprite 归一化算法（纯函数；公式见 REQ-WEB §4.2 REQ-WEB-013）。@req REQ-WEB-013 */
export interface SpriteNormalizer {
  /** c=min(2,max(0.8,sqrt((128*32)/(w*h))))；|c-1|>0.05 才列入 match，值取 2 位小数。 @pure */
  normalize(sprites: Readonly<Record<string, SpriteSize>>): SpriteNormalization;
  /** icon-size 表达式（ICON_ZOOM 表 + norm）。@source AJ:164-171 @pure */
  iconSizeExpression(kind: 'company' | 'facility', norm: SpriteNormalization): JsonValue;
}


/** 城市标签可见性规则（纯函数；zoom/rank 阈值）。@req REQ-WEB-015 @source AJ:298-304 */
export interface CityLabelVisibility {
  /** @pure @units zoom-level */
  isVisible(label: CityLabel, zoom: ZoomLevel): boolean;
}

/** 地图渲染接口（主题/图标/城市标签/路线线/卡车 marker）。@req REQ-WEB-010..017 */
export interface MapView {
  /** 初始化地图与事件注册（style=night、camera 初始值）。@req REQ-WEB-010 @stateful */
  init(night: boolean): void;
  /** 应用主题样式并保持相机。@req REQ-WEB-016 @param night true=夜间 @stateful */
  applyTheme(night: boolean, camera: MapCamera): void;
  /** 当前样式（用于测试/调试）。@req REQ-WEB-011 @stateful */
  currentStyle(): MapStyleSpec;
  /** sprite 加载后应用 icon-size。@req REQ-WEB-013 @stateful */
  applySpriteNormalization(norm: SpriteNormalization): void;
  /** 设置/清空路线显示线（平滑后；null=清空）。@req REQ-WEB-053 @stateful @coords [lng,lat] */
  setRouteLine(displayLine: readonly LngLat[] | null): void;
  /** 城市标签集合（替换旧的）。@req REQ-WEB-015 @stateful */
  setCityLabels(labels: readonly CityLabel[]): void;
  /** 按 zoom 更新标签显隐。@req REQ-WEB-015 @stateful @units zoom-level */
  updateCityLabelVisibility(zoom: ZoomLevel): void;
  /** 移动相机（每帧）。@req REQ-WEB-022 @stateful */
  moveCamera(move: MapCameraMove): void;
  /** 停止跟随：若 bearing 非 0 → easeTo 归北（400 ms）。@req REQ-WEB-030 @stateful */
  stopFollowing(): void;
  /** 重新加载地图数据：保存相机、setStyle、style.load 后恢复、重载城市标签。@req REQ-WEB-017 @stateful */
  reloadMapData(): void;
  /** 地图尺寸变化。@req REQ-WEB-027 @stateful */
  resize(): void;
}

/** 路线线平滑（纯函数；DP 90 m + Chaikin×2）。@req REQ-WEB-053 @source AJ:620-650 */
export interface RouteLineSmoother {
  /** line.length<3 → 原样返回；否则平滑。 @pure @coords [lng,lat] */
  smooth(line: readonly LngLat[]): readonly LngLat[];
}

/** 卡车位置标记。@req REQ-WEB-024、REQ-WEB-025 @go TruckMarker */
export interface TruckMarker {
  /** 创建（element/rotationAlignment/pitchAlignment，且 **subpixelPositioning: true**，REQ-BUG-1/REQ-WEB-025）。 @stateful */
  create(options: TruckMarkerOptions): void;
  /** 首次有位置时上图。@req REQ-WEB-021 @stateful */
  attach(): void;
  /** 每帧位置/旋转。@req REQ-WEB-022、REQ-BUG-2（bearing 取 ADR-006 真北值；marker rotation = cam.bearing） @stateful @coords [lng,lat] */
  setPose(position: LngLat, bearing: Degrees): void;
}

/** 卡车 marker 选项。@req REQ-WEB-024、REQ-WEB-025 @source AJ:270-273（当前实现缺 subpixelPositioning，缺陷） */
export interface TruckMarkerOptions {
  readonly rotationAlignment: 'map';
  readonly pitchAlignment: 'map';
  /** 必须为 true（修复 REQ-BUG-1 的 1 CSS px 抖动）。@req REQ-WEB-025 */
  readonly subpixelPositioning: true;
  /** marker 内 SVG（44×44 viewBox 箭头）。@req REQ-WEB-024 */
  readonly svg: string;
}

// ============================================================================
// 6. 相机控制器（平滑跟随）
// ============================================================================

/** 相机内部状态快照（测试/P5 可观察；不参与渲染契约）。@req REQ-WEB-021/022 @go CameraSnapshot */
export interface CameraSnapshot {
  readonly position: LngLat | null;
  /** @units deg */
  readonly bearing: Degrees;
  readonly zoom: ZoomLevel | null;
  /** @units deg */
  readonly pitch: Degrees;
  /** 平滑后速度。@units m/s */
  readonly speed: Mps;
  readonly baseZoom: ZoomLevel;
  /** 用户缩放偏移（zoom levels，±4）。 */
  readonly userOffset: number;
  readonly gesture: boolean;
  readonly snap: boolean;
}

/** 位置修正（pos 消息；REQ-BUG-2 后 h 为真北 bearing 语义）。@req REQ-WEB-021 @source AJ:412-429 */
export interface CameraFix {
  readonly position: LngLat;
  /** 真北 bearing（ADR-006/REQ-WEB-026：客户端直接消费 pos.b / state.posBearing，不再做 (1-h)*360 换算）。@units deg */
  readonly bearing: Degrees;
  /** @units m/s */
  readonly speed: Mps;
}

/** 速度→zoom 表（[m/s, zoom] 单调数列）。@req REQ-WEB-020 @source AJ:396 */
export const SPEED_ZOOM_TABLE: readonly (readonly [Mps, ZoomLevel])[] = [
  [0, 15.0], [6, 14.5], [12, 13.4], [18, 12.4], [24, 11.7], [30, 11.1], [40, 10.5],
];

/** MapLibre zoom0 米/像素（512 px tile，赤道）。@req REQ-WEB-051 @source AJ:112 */
export const GEO_METRES_PER_PIXEL_AT_ZOOM_0 = 78271.517;

/** 相机控制器（跟随即手势缩放）。@req REQ-WEB-020..027 @go CameraController */
export interface CameraController {
  /** 收到位置修正（高频）。@req REQ-WEB-021 @stateful */
  onFix(fix: CameraFix): void;
  /** 每帧推进（预测/平滑/写 map）。@req REQ-WEB-022 @stateful @units ms */
  onFrame(nowMs: Millis): void;
  /** 重设/保持跟随（force 时 snap）。@req REQ-WEB-023 @stateful */
  followTruck(force: boolean): void;
  /** 手势开始（双指/滚轮）。@req REQ-WEB-023 @stateful */
  beginGesture(): void;
  /** 手势结束（保留用户缩放偏移）。@req REQ-WEB-023 @stateful */
  endGesture(): void;
  /** 用户拖拽/旋转 → 停止跟随并归北。@req REQ-WEB-030 @stateful */
  onUserPanOrRotate(): void;
  /** 手势缩放开始且 junction 自动缩放中 → 转为手动。@req REQ-WEB-031 @stateful */
  onUserZoomStart(inJunction: boolean): void;
  /** 速度→zoom（纯函数）。@req REQ-WEB-020 @pure @units m/s */
  speedZoom(speed: Mps, hasRoute: boolean): ZoomLevel;
  /** 两点距离（Haversine 近似，R=6371000）。@units m @req REQ-WEB-051 @source AJ:113-116 @stateful */
  geoMetres(a: LngLat, b: LngLat): Metres;
  /** 当前状态（测试/P5 断言）。@req REQ-WEB-021/022 @stateful */
  snapshot(): CameraSnapshot;
}


// ============================================================================
// 7. 地图交互控制器（点选菜单/停靠点菜单/搜索/收藏/按钮/手势/编辑拖拽）
// ============================================================================


/** 长按/点选识别（500 ms，移动 >10 px 取消）。@req REQ-WEB-032、REQ-WEB-047 @source AJ:492-513 */
export interface LongPressTracker {
  /** 收到地图事件（实现维护 pressStart/timer/menuOpenedAt 状态）。 @stateful */
  handle(event: MapEvent): void;
  /** 长按/右键触发回调注册。 @stateful */
  onPointPicked(listener: Handler<PickedPoint>): Unsubscribe;
  /** 菜单打开时间（普通点击 600 ms 内不关闭）。@source AJ:512 @stateful @units ms */
  menuOpenedAtMs(): Millis;
}

/** 点选菜单模型。@req REQ-WEB-033 @source AJ:515-523 */
export interface PointMenuModel {
  readonly visible: boolean;
  /** 标题（#pointTitle）。 */
  readonly title: string;
  /** 导航按钮文案（route 存在时 '＋ Add as stop'，否则 'Navigate here'）。 */
  readonly navigateLabel: string;
  /** 是否显示“替换路线”按钮（仅 route 存在）。 */
  readonly replaceVisible: boolean;
}

/** 点选菜单控制器。@req REQ-WEB-033 */
export interface PointMenuController {
  /** 打开菜单（隐藏 suggestion/stopMenu）。@req REQ-WEB-032/033 @stateful */
  open(picked: PickedPoint, hasRoute: boolean): void;
  /** 关闭菜单。 @stateful */
  close(): void;
  /** 当前模型（测试/P5 断言）。 @stateful */
  model(): PointMenuModel | null;
  /** 导航（mode=add）→ POST /api/route。@req REQ-WEB-033 @stateful */
  navigateHere(): Promise<void>;
  /** 替换路线（mode=replace）→ POST /api/route。@req REQ-WEB-033 @stateful */
  replaceRoute(): Promise<void>;
  /** 保存收藏（prompt 名称→POST /api/favourites）。@req REQ-WEB-043 @stateful */
  saveFavourite(name: string | null): Promise<void>;
}

/** 停靠点菜单模型。@req REQ-WEB-044 @source AJ:564-570 */
export interface StopMenuModel {
  readonly visible: boolean;
  readonly title: string;
  readonly removeLabel: string;
}

/** 停靠点菜单控制器。@req REQ-WEB-044 */
export interface StopMenuController {
  /** @stateful */
  open(stop: RouteStop): void;
  /** @stateful */
  close(): void;
  /** @stateful */
  model(): StopMenuModel | null;
  /** DELETE /api/route/stop/:id，并按 kind 选择 toast 文案。@req REQ-WEB-044 @stateful */
  remove(): Promise<void>;
}

/** 停靠点 marker 控制器（地图 pin/flag）。@req REQ-WEB-044、REQ-WEB-054 @source AJ:537-562 */
export interface StopMarkerController {
  /** 重建全部 marker（null=清空）。@req REQ-WEB-054 @stateful */
  renderStops(route: RouteViewModel | null, hasRoute: boolean): void;
  /** marker 被长按→打开停靠点菜单。@req REQ-WEB-044 @stateful */
  onHold(stop: RouteStop): void;
  /** marker 被点击→toast 名称提示。@req REQ-WEB-044 @stateful */
  onTap(stop: RouteStop): void;
}

/** 地图按钮初始状态（从 DeviceStore 读取）。@req REQ-WEB-034/035 @source AJ:318-337 */
export interface MapButtonsState {
  /** @default true @source AJ:15 */
  readonly headingUp: boolean;
  /** @default false @source AJ:320 */
  readonly mapButtonsFolded: boolean;
  /** @default false @source AJ:324 */
  readonly panelHidden: boolean;
  readonly following: boolean;
}

/** 地图按钮控制器。@req REQ-WEB-034、REQ-WEB-035、REQ-WEB-036 @source AJ:318-353 */
export interface MapButtonsController {
  /** 初始化按钮图标/文案/初始 class，并读取持久化状态。 @stateful */
  init(state: MapButtonsState): void;
  /** 折叠/展开按钮组（持久化 mapButtonsFolded）。 @stateful */
  onFold(): void;
  /** 隐藏/显示面板（持久化 panelHidden + 延迟 resize）。 @stateful */
  onPanel(): void;
  /** 复位跟随（follow=true、按钮 on、有位置则 snap）。 @stateful */
  onRecenter(lastState: DashboardState | null): void;
  /** 朝向切换（headingUp 取反 + 持久化；north-up 时 easeTo bearing 0）。 @stateful */
  onOrient(): void;
  /** 打开/关闭搜索。@req REQ-WEB-042 @stateful */
  onSearch(): void;
  /** 循环主题。@req REQ-WEB-076 @stateful */
  onTheme(): void;
  /** 进入/退出编辑模式。@req REQ-WEB-037 @stateful */
  onEdit(): void;
  /** 打开设置。@req REQ-WEB-046 @stateful */
  onSettings(): void;
  /** 全屏切换。@req REQ-WEB-036 @stateful */
  onFullscreen(): void;
}

/** 搜索控制器（防抖 250 ms、>=2 字符、结果渲染/选择）。@req REQ-WEB-042 @source AJ:587-607 */
export interface SearchController {
  /** 输入变化（实现去抖 250 ms 后查询）。 @stateful */
  onQueryChanged(rawQuery: string): void;
  /** 选择一条结果（隐藏搜索、flyTo zoom13、打开点选菜单、停止跟随）。 @stateful */
  select(result: SearchResult): void;
  /** 显示/隐藏搜索（btnSearch/toggle）。 @stateful */
  toggle(show?: boolean): void;
}

/** 收藏控制器。@req REQ-WEB-043 @source AJ:912-951 */
export interface FavouritesController {
  /** 启动加载 GET /api/favourites。 @stateful */
  load(): Promise<void>;
  /** 渲染列表（空态/普通列表/卡片行）。 @stateful */
  render(list: readonly Favourite[] | null): void;
  /** 列表项 Go：无路线→计算路线；有路线→打开点选菜单。 @stateful */
  go(favourite: Favourite, hasRoute: boolean): Promise<void>;
  /** 删除 DELETE /api/favourites/:id 并用响应重渲染。 @stateful */
  remove(id: Id): Promise<void>;
}

/** 建议弹窗模型。@req REQ-WEB-045 @source AJ:955-971 */
export interface SuggestionModel {
  readonly visible: boolean;
  readonly reasonText: string;
  readonly stopName: string;
  readonly infoText: string;
  readonly detailText: string;
  readonly detailVisible: boolean;
  readonly goLabel: string;
}

/** 建议弹窗控制器。@req REQ-WEB-045 */
export interface SuggestionController {
  /** 显示/隐藏（null=隐藏）。 @stateful */
  show(suggestion: Suggestion | null, context: SuggestionContext): void;
  /** 接受 POST /api/suggestion/accept。 @stateful */
  accept(): Promise<void>;
  /** 忽略 POST /api/suggestion/dismiss。 @stateful */
  dismiss(): Promise<void>;
  /** @stateful */
  model(): SuggestionModel | null;
}

/** 建议渲染上下文（rest allowance/detour 需要）。@req REQ-WEB-045 */
export interface SuggestionContext {
  readonly hasRoute: boolean;
  readonly timing: DeliveryTiming | null;
  readonly settings: AppSettings | null;
}

/** 编辑模式控制器（Customize：布局 DOM、抽屉、拖拽、保存）。@req REQ-WEB-037..040、REQ-WEB-067 @go EditModeController */
export interface EditModeController {
  /** 当前是否编辑。 @stateful */
  isEditing(): boolean;
  /** 进入/退出（进入：关 sheet+刷新抽屉；退出：隐藏抽屉+保存布局+resize）。@req REQ-WEB-037 @stateful */
  setEditing(on: boolean): void;
  /** 由 DOM 读取当前布局。@req REQ-WEB-067 @stateful */
  layoutFromDom(): ZoneLayouts;
  /** 保存布局 PUT /api/settings {layouts:{[layoutKey]:L}}。@req REQ-WEB-067 @stateful */
  saveLayout(): Promise<void>;
  /** 添加 widget 到 zone（含 justAdded/toast/resize）。@req REQ-WEB-038 @stateful */
  addWidget(id: WidgetId, zone: WidgetZone): void;
  /** 抽屉模型（卡片/分组/used/pick/预览）。@req REQ-WEB-038 @stateful */
  drawerModel(): DrawerModel;
  /** 标记可放置/不可放置区域。@req REQ-WEB-038 @stateful */
  markZones(def: WidgetDefinition | null): void;
  /** 开始拖拽（srcEl 为空=从抽屉拖新 widget）。@req REQ-WEB-039 @stateful */
  beginDrag(input: DragInput, id: WidgetId): void;
  /** 拖拽移动（按 pointer 坐标与 zone 命中更新 placeholder）。@req REQ-WEB-039 @stateful */
  moveDrag(input: DragMoveInput): void;
  /** 结束拖拽（落点/恢复/丢弃/重开抽屉）。@req REQ-WEB-039 @stateful */
  endDrag(): void;
  /** 编辑模式指针按下（zone tap 添加/卡片 tap/hold/滑动阈值）。@req REQ-WEB-040 @stateful */
  onPointerDown(target: EditPointerTarget): void;
  /** @stateful */
  onPointerMove(input: DragMoveInput): void;
  /** @stateful */
  onPointerUp(input: DragMoveInput): void;
  /** @stateful */
  onPointerCancel(): void;
  /** 从抽屉卡片发起 hold-drag 的计时（350 ms）。@req REQ-WEB-040 @stateful */
  scheduleDrawerHold(id: WidgetId): void;
}

/** 拖拽输入（中立化 DOM 坐标）。@req REQ-WEB-039/040 */
export interface DragInput {
  readonly clientX: number;
  readonly clientY: number;
  /** 从已有 widget 拖出时的 id（null=从抽屉拖新 widget）。 */
  readonly sourceWidgetId: WidgetId | null;
}

/** 拖拽移动输入。 */
export interface DragMoveInput {
  readonly clientX: number;
  readonly clientY: number;
}

/** 编辑模式指针目标（由适配层把 DOM target 归一化）。@req REQ-WEB-040 */
export interface EditPointerTarget {
  readonly kind: 'remove-button' | 'widget' | 'zone' | 'drawer-card' | 'drawer-zone-button' | 'other';
  /** kind=widget 时的 widget id。@optional */
  readonly widgetId?: WidgetId;
  /** kind=zone 时的 zone。@optional */
  readonly zone?: WidgetZone;
  /** kind=drawer-card/drawer-zone-button 时卡片 id。@optional */
  readonly cardWidgetId?: WidgetId;
  /** 目标 zone（drawer-zone-button）。@optional */
  readonly targetZone?: WidgetZone;
  readonly clientX: number;
  readonly clientY: number;
}

/** 抽屉卡片模型。@req REQ-WEB-038 @source WJ:618-645 */
export interface DrawerCardModel {
  readonly widgetId: WidgetId;
  readonly name: string;
  /** 已在屏幕上（used）。 */
  readonly used: boolean;
  /** 被选中高亮（pick）。 */
  readonly picked: boolean;
  /** 可放置区按钮（按 ZONE_PREF 顺序）。 */
  readonly zones: readonly WidgetZone[];
}

/** 抽屉模型。 */
export interface DrawerModel {
  readonly open: boolean;
  readonly cards: readonly DrawerCardModel[];
}

/** 页面级手势拦截策略（纯函数）。@req REQ-WEB-041 @source AJ:1192-1200 */
export interface PageGesturePolicy {
  /** target 为表单元素时不阻止 contextmenu/selectstart/dragstart。 @stateful */
  isFormField(target: UiTargetKind): boolean;
  /** 是否阻止 contextmenu（非表单）。 @stateful */
  shouldBlockContextMenu(target: UiTargetKind): boolean;
  /** 是否阻止 selectstart（非表单）。 @stateful */
  shouldBlockSelectStart(target: UiTargetKind): boolean;
  /** 是否阻止 dragstart（非表单且非地图 canvas）。 @stateful */
  shouldBlockDragStart(target: UiTargetKind): boolean;
  /** 是否阻止触摸滚动（多指且不在 #map 内）。 @stateful @units count */
  shouldBlockMultiTouchMove(touchCount: number, target: UiTargetKind): boolean;
  /** 是否阻止 gesturestart（总是）。 @stateful */
  shouldBlockGestureStart(): boolean;
}

/** 被归一化的目标种类（适配层由 DOM element 计算）。@req REQ-WEB-041 */
export type UiTargetKind = 'form-field' | 'map-canvas' | 'other';

// ============================================================================
// 8. 导航视图（banner/junction/lane/route markers/行程卡片可见性）
// ============================================================================

/** 导航 banner 模型。@req REQ-WEB-050 @source AJ:687-695 */
export interface NavBannerModel {
  readonly visible: boolean;
  readonly offRoute: boolean;
  /** 箭头字形（DIR 表/⟲）。 */
  readonly arrow: string;
  /** 距离文本（Recalculating… 或 fmtDist）。 */
  readonly distanceText: string;
  /** 说明文本（'You left the route' 或 dirText · banner）。 */
  readonly whatText: string;
  /** “then” 提示。@optional */
  readonly then?: { readonly visible: boolean; readonly arrow: string };
}

/** 导航 banner 视图接口。@req REQ-WEB-050 */
export interface NavBannerView {
  /** @stateful */
  render(model: NavBannerModel): void;
}

/** junction 判定结果（纯函数 junctionInfo）。@req REQ-WEB-051 @source AJ:96-107 */
export interface JunctionInfo {
  /** 繁忙路口（车道>=3 / 连续 maneuver / 环岛）。 */
  readonly busy: boolean;
  /** 紧随其后的 maneuver（<600 m 且非直行）。 */
  readonly chained: boolean;
}

/** junction 更新输入（每 state）。@req REQ-WEB-051 */
export interface JunctionInput {
  readonly nav: NavState;
  readonly position: LngLat | null;
  /** @units m/s */
  readonly speed: Mps;
  /** @units css-px */
  readonly containerHeight: number;
  readonly settings: JunctionSettings;
  /** 相机当前自动缩放（cam.baseZoom）。 */
  readonly baseZoom: ZoomLevel;
  /** 当前 step（jx.step；-1 初始）。 */
  readonly step: number;
  /** 手动缩放标记（jx.manual）。 */
  readonly manualStep: number;
  /** 已振动 step（jx.buzzed）。 */
  readonly buzzedStep: number;
}

/** junction 更新输出（驱动 banner/进度/振动/车道/then）。@req REQ-WEB-051 */
export interface JunctionOutput {
  readonly step: number;
  readonly manualStep: number;
  readonly buzzedStep: number;
  readonly active: boolean;
  /** 自动缩放目标（null=无）。 */
  readonly targetZoom: ZoomLevel | null;
  readonly banner: {
    readonly near: boolean;
    readonly now: boolean;
    /** 0..100 的进度条宽度（整数）。@units % */
    readonly progressPct: number;
  };
  /** 是否应触觉提醒（[80,60,80]）。 */
  readonly vibrate: boolean;
  /** 车道条（null=隐藏）。 */
  readonly lanes: LaneStripModel | null;
  readonly then: {
    readonly visible: boolean;
    readonly arrow: string;
  };
}

/** junction 视图接口（纯计算，便于 P5 黄金对照）。@req REQ-WEB-051 @go JunctionView */
export interface JunctionView {
  /** 触发阈值判定。 @pure */
  classify(nav: NavState | null, offRoute: boolean): JunctionInfo | null;
  /** 更新（返回状态与所有显示决策）。 @pure */
  update(input: JunctionInput): JunctionOutput;
}

/** 车道条模型。@req REQ-WEB-052 @source AJ:80-90 */
export interface LaneStripModel {
  readonly visible: boolean;
  /** 重建缓存 key（JSON.stringify(lanes)）。@req REQ-WEB-121 */
  readonly cacheKey: string;
  readonly lanes: readonly LaneViewModel[];
}

/** 单条车道（箭头 SVG 由 LaneSvgRenderer 渲染）。@req REQ-WEB-052 */
export interface LaneViewModel {
  readonly branches: readonly number[];
  readonly active?: number;
}

/** 单条 branch 的 SVG 几何。@req REQ-WEB-052 @source AJ:56-67 */
export interface BranchPath {
  /** SVG path d。 */
  readonly d: string;
  /** 箭头 end 点（viewBox 32×40 坐标）。@units px */
  readonly end: readonly [number, number];
  /** 方向单位向量。 */
  readonly dir: readonly [number, number];
}

/** 车道 SVG 渲染器（纯函数）。@req REQ-WEB-052 */
export interface LaneSvgRenderer {
  /** BRANCH_ANGLE 映射：0/-1:0、1:-45、2:-90、3:-135、4:-180、11:45、12:90、13:135、14:180。@source AJ:55 @pure @units deg */
  branchAngle(branch: number): Degrees;
  /** @pure @units 方向编码 */
  pathForBranch(branch: number): BranchPath;
  /** 整条车道 SVG（viewBox '0 0 32 40'，含 path+polygon）。@source AJ:68-79 @pure */
  laneSvg(lanes: LaneViewModel): string;
}

/** 行程卡模型（Route & ETA widget 的输入/可见性规则；停靠点 chips 用 key 缓存不重建，REQ-WEB-121）。@req REQ-WEB-055、REQ-WEB-065、REQ-WEB-121 @source WJ:259-303 */
export interface TripCardModel {
  readonly visible: boolean;
  readonly empty: boolean;
  /** 标题（如 '2 stops → Delivery'）。 */
  readonly kindText: string;
  /** 最终目的地。 */
  readonly destinationText: string;
  /** ETA 文本（fmtDur；无路线为空）。 */
  readonly etaText: string;
  readonly distanceText: string;
  /** 到达时刻（'· arr HH:MM TZ' 或空）。 */
  readonly arrivalText: string;
  /** 进度 0..1；null=隐藏进度条。 */
  readonly progress: Fraction | null;
  /** End/Clear stops 文案。 */
  readonly endLabel: string;
  /** End 按钮可见。 */
  readonly endVisible: boolean;
  /** Route to job 按钮可见。 */
  readonly routeToJobVisible: boolean;
  /** 中间停靠点 chips。 */
  readonly stopChips: readonly { readonly n: number; readonly name: string }[];
}

/** 交付状态判定（优先级：early > late/overdue > ok > none）。@req REQ-WEB-055 @source WJ:361-369 */
export type DeliveryStatusKind = 'none' | 'early' | 'late' | 'ok' | 'overdue';

/** 交付显式状态模型。@req REQ-WEB-055 */
export interface DeliveryStatusModel {
  readonly kind: DeliveryStatusKind;
  readonly title: string;
  readonly sub: string;
}

/** 时间轴模型（0..100 百分比位置；刻度用 key 缓存，REQ-WEB-121）。@req REQ-WEB-055、REQ-WEB-121 @source WJ:371-399 */
export interface DeliveryTimelineModel {
  /** 窗口开始位置。@units % */
  readonly windowStartPct: number;
  /** 窗口宽度。@units % */
  readonly windowWidthPct: number;
  /** 截止位置。@units % */
  readonly deadlinePct: number;
  /** ETA 位置（null=无）。@units % */
  readonly etaPct: number | null;
  /** 当前时刻位置（用于隐藏 now）。 */
  readonly nowPct: number;
  /** 沿途停靠点刻度。 */
  readonly ticks: readonly { readonly n: number; readonly kind: StopKind; readonly pct: number; readonly name: string }[];
}

/** 时间去向（why）模型。@req REQ-WEB-055 @source WJ:411-421 */
export interface DeliveryWhyModel {
  readonly driveText: string;
  readonly stopsText: string | null;
  readonly lightsText: string | null;
}

/** 货损等级。@req REQ-WEB-055 @source WJ:423-430 */
export type CargoDamageLevel = 'ok' | 'warn' | 'bad';

/** 交付卡模型（Delivery widget）。@req REQ-WEB-055、REQ-WEB-065 */
export interface DeliveryCardModel {
  readonly visible: boolean;
  readonly empty: boolean;
  readonly cargoText: string;
  readonly massText: string;
  readonly payText: string;
  readonly fromText: string;
  readonly toText: string;
  readonly status: DeliveryStatusModel;
  readonly timeline: DeliveryTimelineModel | null;
  /** 到达/窗口/截止三个数字。 */
  readonly arriveText: string;
  readonly arriveInText: string;
  readonly windowText: string;
  readonly windowSetText: string;
  readonly windowSetHidden: boolean;
  readonly dueText: string;
  readonly leftText: string;
  readonly why: DeliveryWhyModel | null;
  readonly cargoDamageLevel: CargoDamageLevel | null;
  readonly cargoDamageText: string;
  /** 进度 0..1；null=隐藏。 */
  readonly progress: Fraction | null;
  readonly progressLeftText: string;
}

/** 卡片呈现器（纯函数；WidgetSystem 调用）。@req REQ-WEB-055、REQ-WEB-065 */
export interface CardPresenters {
  /** @pure */
  trip(state: DashboardState, route: RouteViewModel | null): TripCardModel;
  /** @pure */
  delivery(state: DashboardState): DeliveryCardModel;
}

/** 导航视图工厂（banner/junction/车道/停靠点/卡片模型的组合入口）。@req REQ-WEB-050..059 @go NavView */
export interface NavView {
  readonly banner: NavBannerView;
  readonly junction: JunctionView;
  readonly lanes: LaneSvgRenderer;
  readonly stops: StopMarkerController;
  readonly cards: CardPresenters;
  /** 渲染一次 state 的导航相关部分（banner/junction/车道/到站提示）。@req REQ-WEB-091 @stateful */
  render(state: DashboardState, route: RouteViewModel | null): void;
}


// ============================================================================
// 9. Widget 体系（目录/布局/渲染输入/仪表模型）
// ============================================================================


/** widget 分组（抽屉分组顺序见 REQ-WEB §1.4）。@req REQ-WEB-060 @source WJ:624 */
export type WidgetGroup = 'Instruments' | 'Navigation' | 'Stops' | 'Delivery' | 'Car controls' | 'Camera' | 'Display';

/** widget 类别（决定 zone 允许集合与渲染模型）。@req REQ-WEB-060 */
export type WidgetCategory = 'gauge' | 'card' | 'button' | 'control';

/** widget 定义元数据（DOM/CSS 资产由实现提供；这里固定可观察元数据）。@req REQ-WEB-060 @json WidgetDefinition */
export interface WidgetDefinition {
  readonly id: WidgetId;
  /** 显示名（抽屉/新增 toast）。 */
  readonly name: string;
  readonly group: WidgetGroup;
  /** 图标名（ICONS 键）。@req REQ-WEB-070 */
  readonly icon: string;
  /** 允许放置的区域（顺序=ZONE_PREF 过滤顺序）。 */
  readonly zones: readonly WidgetZone[];
  readonly category: WidgetCategory;
}

/** 图标名（48 个 ICONS 键；未知→dot）。@req REQ-WEB-070 @source WJ:10-59 */
export type IconName =
  | 'power' | 'battery' | 'lowbeam' | 'highbeam' | 'left' | 'right' | 'hazard' | 'wipers' | 'park'
  | 'cruise' | 'cruisePlus' | 'cruiseMinus' | 'horn' | 'beacon' | 'bulb' | 'camera' | 'video' | 'radio'
  | 'windowL' | 'windowR' | 'mirror' | 'shot' | 'fuel' | 'bed' | 'star' | 'search' | 'box' | 'clock'
  | 'flag' | 'route' | 'list' | 'sliders' | 'widgets' | 'locate' | 'full' | 'sun' | 'moon' | 'auto'
  | 'speedo' | 'gearbox' | 'sign' | 'lights' | 'wrench' | 'volUp' | 'volDown' | 'prev' | 'next' | 'dot';

/** widget 目录（52 项；值见 REQ-WEB §4.6 与 widgets.js W/BTN/CTL 表）。@req REQ-WEB-060 @source WJ:143-505 */
export declare const WIDGET_CATALOG: readonly WidgetDefinition[];

/** 区域允许集合（常量）。@req REQ-WEB-061 @source WJ:118-120 */
export const BUTTON_ZONES: readonly WidgetZone[] = ['dock', 'quick', 'side'];
export const GAUGE_ZONES: readonly WidgetZone[] = ['cluster', 'side', 'quick'];
export const CARD_ZONES: readonly WidgetZone[] = ['side'];

/** 抽屉卡片可放置区的偏好顺序。@req REQ-WEB-038 @source WJ:610 */
export const ZONE_PREFERENCE: readonly WidgetZone[] = ['dock', 'side', 'cluster', 'quick'];


/** widget 渲染输入（每次 state 的完整输入；WidgetSystem 据此更新全部 widget）。@req REQ-WEB-063、REQ-WEB-091 */
export interface WidgetRenderInput {
  readonly state: DashboardState;
  readonly settings: AppSettings | null;
  readonly route: RouteViewModel | null;
  /** 最近一次 timing（renderPlace/restAllowance 用）。@optional */
  readonly lastTiming?: DeliveryTiming | null;
  readonly editing: boolean;
  readonly theme: ThemeMode;
}

/** 速度表模型。@req REQ-WEB-064 @source WJ:153-167 */
export interface SpeedGaugeModel {
  /** 速度文本（无数据 '–'）。 */
  readonly valueText: string;
  readonly unitText: string;
  /** 圆弧 dashoffset（含 'px' 由实现加）。@units px */
  readonly dashOffset: number;
  /** 限速标记可见。 */
  readonly limitVisible: boolean;
  /** 限速标记位置（SVG viewBox 136×112 坐标）。 */
  readonly limitLine: readonly [number, number, number, number] | null;
  /** 'CC N' 或空。 */
  readonly cruiseText: string;
  readonly speeding: boolean;
}

/** 转速/档位模型。@req REQ-WEB-064 @source WJ:175-184 */
export interface RevsGaugeModel {
  readonly gearText: string;
  readonly rpmText: string;
  readonly dashOffset: number;
  readonly redline: boolean;
  readonly reversing: boolean;
}

/** 条形仪表模型（fuel/rest/damage 共用 10 段）。@req REQ-WEB-064 @source WJ:189-225 */
export interface BarGaugeModel {
  /** 主值文本。 */
  readonly valueText: string;
  readonly subText: string;
  /** 10 段点亮状态（长度 10）。 */
  readonly segments: readonly boolean[];
  readonly low: boolean;
  readonly critical: boolean;
  /** tooltip（damage 部件明细）。@optional */
  readonly title?: string;
}

/** 时钟 widget 模型。@req REQ-WEB-064 @source WJ:230-233 */
export interface ClockGaugeModel {
  readonly dayText: string;
  readonly timeText: string;
}

/** 限速牌模型。@req REQ-WEB-064 @source WJ:238-244 */
export interface LimitGaugeModel {
  readonly valueText: string;
  readonly metricRound: boolean;
  readonly hidden: boolean;
  readonly speeding: boolean;
}

/** 警告灯模型。@req REQ-WEB-068 @source WJ:246-255 */
export interface TelltaleModel {
  readonly id: string;
  readonly name: string;
  readonly icon: IconName;
  readonly color: 'green' | 'amber' | 'red' | 'blue';
  readonly blink: boolean;
  readonly on: boolean;
}

/** 仪表呈现器（纯函数；WidgetSystem 调用）。@req REQ-WEB-064、REQ-WEB-068 */
export interface GaugePresenters {
  /** @pure */
  speed(state: DashboardState, settings: AppSettings | null): SpeedGaugeModel;
  /** @pure */
  revs(state: DashboardState): RevsGaugeModel;
  /** @pure */
  fuel(state: DashboardState, settings: AppSettings | null): BarGaugeModel;
  /** @pure */
  rest(state: DashboardState, settings: AppSettings | null): BarGaugeModel;
  /** @pure */
  damage(state: DashboardState, settings: AppSettings | null): BarGaugeModel;
  /** @pure */
  clock(state: DashboardState): ClockGaugeModel;
  /** @pure */
  limit(state: DashboardState, settings: AppSettings | null): LimitGaugeModel;
  /** @pure */
  telltales(state: DashboardState, settings: AppSettings | null): readonly TelltaleModel[];
}

/** 休息计划卡片模型。@req REQ-WEB-058 @source WJ:304-316 */
export interface RestPlanCardModel {
  readonly empty: boolean;
  readonly required: boolean;
  readonly valueText: string;
  readonly detailText: string;
}

/** 事件列表卡片模型。@req REQ-WEB-059 @source WJ:433-442 */
export interface EventsCardModel {
  /** 缓存 key（JSON.stringify(events)）。@req REQ-WEB-121 */
  readonly cacheKey: string;
  readonly items: readonly { readonly text: string }[];
}

/** 收藏卡片模型。@req REQ-WEB-043、REQ-WEB-065 */
export interface FavouritesCardModel {
  readonly empty: boolean;
  readonly names: readonly string[];
}

/** 倒车影像卡片模型。@req REQ-WEB-080 @source WJ:448-452 */
export interface CameraCardModel {
  readonly text: string;
}

/** 余下卡片呈现器。@req REQ-WEB-058/059/060/080 */
export interface OtherCardPresenters {
  /** @pure */
  restPlan(state: DashboardState): RestPlanCardModel;
  /** @pure */
  events(state: DashboardState): EventsCardModel;
  /** @pure */
  favourites(list: readonly Favourite[]): FavouritesCardModel;
  /** @pure */
  camera(): CameraCardModel;
}

/** 布局管理器（纯函数 + 持久化）。@req REQ-WEB-061、REQ-WEB-067 @source WJ:507-527,595-605 @go LayoutManager */
export interface LayoutManager {
  /** device+orientation 键。 @pure */
  layoutKey(screen: ScreenSize, viewport: ViewportSize): LayoutKey;
  /** 默认布局（按 settings.buttons 过滤）。 @pure */
  defaultLayout(settings: AppSettings | null): ZoneLayouts;
  /** 当前布局（已保存优先，否则默认）。 @stateful */
  currentLayout(settings: AppSettings | null, key: LayoutKey): ZoneLayouts;
  /** 从渲染模型的 zone 列表得到布局。 @pure */
  layoutFromZones(zones: Readonly<Partial<Record<WidgetZone, readonly WidgetId[]>>>): ZoneLayouts;
  /** 保存布局（PUT /api/settings，返回服务端回写 settings）。@req REQ-WEB-067 @stateful */
  save(key: LayoutKey, layout: ZoneLayouts): Promise<AppSettings | null>;
}

/** Widget 系统（目录解析/挂载/更新/编辑操作）。@req REQ-WEB-060..067 @go WidgetSystem */
export interface WidgetSystem {
  readonly layouts: LayoutManager;
  /** 解析 widget 定义（未知 id→null）。 @stateful */
  definition(id: string): WidgetDefinition | null;
  /** 全部 52 个 id（W→BTN→CTL 顺序）。 @stateful */
  allWidgetIds(): readonly WidgetId[];
  /** 挂载布局（settings 空→无操作；重复挂载幂等）。@req REQ-WEB-062 @stateful */
  mount(settings: AppSettings | null, key: LayoutKey): void;
  /** 用最新 state 更新全部 widget（单个失败隔离）。@req REQ-WEB-063 @stateful */
  update(input: WidgetRenderInput): void;
  /** 添加 widget（编辑模式/抽屉）。@req REQ-WEB-038 @stateful */
  add(id: WidgetId, zone: WidgetZone): void;
  /** 删除 widget（✕）。@req REQ-WEB-040 @stateful */
  remove(id: WidgetId): void;
  /** 当前区域内的 widget。@req REQ-WEB-067 @stateful */
  zoneWidgets(): Readonly<Partial<Record<WidgetZone, readonly WidgetId[]>>>;
}

// ============================================================================
// 10. 格式化（单位/时间/方向/金额；纯函数）
// ============================================================================

/** 速度/距离/时长/金额格式化。@req REQ-WEB-077、REQ-WEB-007 @source AJ:19-43 @go UnitFormatter */
export interface UnitFormatter {
  /** 绝对值并取整（mph=2.23694×，km/h=3.6×）。 @pure @units m/s */
  speed(mps: Mps, units: Units): string;
  /** 'mph' 或 'km/h'。 @pure */
  speedUnit(units: Units): string;
  /** 距离（imperial：<0.2 mi→50 ft 档；<10 mi→1 位小数；否则整数 mi。metric：<1 km→10 m 档；否则 km 1 位/0 位）。 @pure */
  distance(metres: Metres | null, units: Units): string;
  /** 'H h M min' / 'M min'；null/非有限→'–'。@units s @pure */
  duration(seconds: Seconds | null): string;
  /** 'Hh Mm' / 'Mm'。@units s @pure */
  durationShort(seconds: Seconds | null): string;
  /** '$' + toLocaleString；null→'–'。 @pure @units 见参数/返回值注释 */
  money(value: number | null): string;
}

/** 时间格式化。@req REQ-WEB-057 @source AJ:754-769 @go TimeFormatter */
export interface TimeFormatter {
  /** 游戏时钟 'Ddd HH:MM'（周一 00:00 起）。@units game-minutes @pure */
  clock(gameMinutes: GameMinutes): string;
  /** 目的地时间（含时区 shift/abbr）。@param withDay 是否含 Ddd @pure @units game-minutes */
  destinationTime(timing: DeliveryTiming | null, gameMinutes: GameMinutes | null, withDay: boolean): string;
  /** 当前位置时间（state.clockTz.shift）。 @pure @units game-minutes */
  hereTime(clockTz: TimeZoneInfo | null, gameMinutes: GameMinutes | null): string;
  /** 富余时间（'+1h 24m'/'−10m' + good/bad class）。@units game-minutes @pure */
  spare(minutes: GameMinutes | null): SpareTimeText;
}

/** 富余时间文本。@req REQ-WEB-057 */
export interface SpareTimeText {
  readonly text: string;
  readonly className: '' | 'good' | 'bad';
}

/** 方向箭头/文本格式化。@req REQ-WEB-050 @source AJ:47-50 @go DirectionFormatter */
export interface DirectionFormatter {
  /** DIR 表；21..28→'⟳'；未知→'↑'。 @pure @units 方向编码 */
  arrow(direction: number | string): string;
  /** 21..28→'Roundabout, take exit N'；否则 DIR_TEXT[d] ?? 'Continue'。 @pure @units 方向编码 */
  text(direction: number | string, exit?: number): string;
  /** 地点 'company, city' → 'city · company'（无城市则仅 company）。@req REQ-WEB-055 @source WJ:346 @pure */
  placeLabel(value: string | null | undefined): string;
}

/** 休息富余文案（Enter helper/建议）。@req REQ-WEB-045、REQ-WEB-081 @source AJ:731-739 */
export interface RestAllowanceFormatter {
  /** 无 timing/timing 无 eta 或 spare 时的固定文案；否则按时长规则生成。 @pure */
  format(timing: DeliveryTiming | null, settings: AppSettings | null): string;
}

/** 事件/名字转义（HTML 注入防护）。@req REQ-WEB-042、REQ-WEB-059 @source AJ:607 @go EscapeHtml */
export interface EscapeHtml {
  /** & < > " → 实体。 @pure */
  escape(value: string): string;
}

/** 全部格式化器集合（注入点）。@go Formatters */
export interface Formatters {
  readonly units: UnitFormatter;
  readonly time: TimeFormatter;
  readonly direction: DirectionFormatter;
  readonly restAllowance: RestAllowanceFormatter;
  readonly escape: EscapeHtml;
}

// ============================================================================
// 11. 设置存储/设置页 UI/主题
// ============================================================================


/** 设置存储（服务端 settings + 客户端状态 + 广播）。@req REQ-WEB-071、REQ-WEB-074 @go SettingsStore */
export interface SettingsStore {
  /** 当前 settings；null=尚未收到 hello。 @stateful */
  current(): AppSettings | null;
  /** 应用整对象（来自 hello/settings 消息/PUT 响应）。@req REQ-WEB-074 @stateful */
  apply(settings: AppSettings): void;
  /** 保存 patch（PUT /api/settings；返回服务端回写的完整 settings 或 null）。@req REQ-WEB-074 @stateful */
  save(patch: SettingsPatch): Promise<AppSettings | null>;
  /** 订阅变化（含服务端广播）。@req REQ-WEB-074 @stateful */
  subscribe(listener: Handler<AppSettings>): Unsubscribe;
  /** 按 path 读取（如 'fuel.thresholdPct'）。@req REQ-WEB-071 @stateful */
  get<T = JsonValue>(path: string): T | undefined;
}

/** 设置页 tab id（7 个）。@req REQ-WEB-072 @source AJ:990-1088 */
export type SettingsTabId = 'display' | 'nav' | 'stops' | 'voice' | 'eta' | 'map' | 'camera';

/** 设置控件类型。@req REQ-WEB-073 @source AJ:984-987 */
export type SettingsControlKind = 'switch' | 'segment' | 'step' | 'button' | 'select' | 'checkbox-list';

/** 设置行模型（渲染 settingsForm 的数据）。@req REQ-WEB-072、REQ-WEB-073 */
export interface SettingsRowModel {
  readonly title: string;
  readonly description: string;
  readonly control: SettingsControlKind;
  /** settings path（data-path/data-seg/data-step）。@optional */
  readonly path?: string;
  /** switch 当前值。@optional */
  readonly checked?: boolean;
  /** segment 选项。@optional */
  readonly options?: readonly { readonly value: string; readonly label: string; readonly selected: boolean }[];
  /** step 参数。@optional */
  readonly step?: { readonly min: number; readonly max: number; readonly step: number; readonly value: number; readonly unit: string };
  /** 依赖开关 path（关闭时置灰）。@optional */
  readonly dependsOn?: string;
  /** 行是否置灰（依赖未满足）。@optional */
  readonly dimmed?: boolean;
}

/** 设置 tab 模型。@req REQ-WEB-072 */
export interface SettingsTabModel {
  readonly id: SettingsTabId;
  readonly icon: IconName;
  readonly title: string;
  readonly intro: string;
  readonly groups: readonly { readonly title: string; readonly rows: readonly SettingsRowModel[] }[];
}

/** 设置页 UI（渲染/交互/保存防抖）。@req REQ-WEB-072..075 @go SettingsUi */
export interface SettingsUi {
  /** 渲染当前 tab 表单（settings 空→无操作）。@req REQ-WEB-072 @stateful */
  render(settings: AppSettings | null): void;
  /** 切换 tab（scrollTop 归零并重渲染；重渲染保留 .setBody scrollTop，REQ-WEB-121）。@req REQ-WEB-072、REQ-WEB-121 @stateful */
  selectTab(id: SettingsTabId): void;
  /** 当前 tab。 @stateful */
  currentTab(): SettingsTabId;
  /** 生成 tab 模型（含依赖置灰与当前值）。@req REQ-WEB-072/073 @stateful */
  model(settings: AppSettings): SettingsTabModel;
  /** switch/segment/checkbox-list 直接保存。@req REQ-WEB-073 @stateful */
  saveSwitch(path: string, value: boolean): Promise<void>;
  /** @stateful */
  saveSegment(path: string, value: string): Promise<void>;
  /** step 按钮（clamp+取整+450 ms 防抖）。@req REQ-WEB-073 @stateful @units 见参数/返回值注释 */
  stepBy(path: string, delta: -1 | 1, debounceMs?: number): void;
  /** 保存时闪烁 '✓ Saved'（1.4 s）。@req REQ-WEB-073 @stateful */
  flashSaved(): void;
  /** 语音 tab 动态数据：mapDlc 文案 / voices 选项。@req REQ-WEB-075 @stateful */
  loadMapDlcInfo(): Promise<{ readonly detected: boolean; readonly owned: readonly string[] } | null>;
  /** @stateful */
  loadVoiceOptions(): Promise<readonly string[]>;
}

/** 主题解析（纯函数）。@req REQ-WEB-016、REQ-WEB-076 @source AJ:369-376,826-837 @go ThemeResolver */
export interface ThemeResolver {
  /** themeIcon：auto/sun/moon。 @pure */
  iconName(theme: ThemeMode | undefined): IconName;
  /** 下一个主题（auto→day→night→auto）。 @pure */
  next(current: ThemeMode | undefined): ThemeMode;
  /** cycleTheme toast 文案。 @pure */
  toastText(theme: ThemeMode): string;
  /** auto 模式夜晚判定：gameTime%1440 < 360 或 >= 1200；显式 day/night 忽略时钟。 @pure @units game-minutes */
  isNight(settings: AppSettings | null, gameTime: GameMinutes | null, currentNight: boolean | null): boolean;
  /** meta theme-color：night '#06080b' / day '#dfe4ea'。 @pure */
  themeColor(isNight: boolean): string;
}


// ============================================================================
// 12. 客户端协议（WS 消息 / 发送消息 / HTTP 调用清单）
//    权威 schema 属 REQ-UIAPI（66 REQ）与 REQ-TEL；P2-gate 后 WS 消息（15）/API 模型（9）/HTTP
//    请求规格等已 re-export protocol.ts；本段保留 ApiResult/HttpJsonResult/ClientProtocol/HTTP 客户端
//    行为接口，以及 @pending 的 REQ-TEL/REQ-MAP/app-server 未决项（清单见 INTERFACE-MAP-WEB §4.2）。
// ============================================================================


/** HTTP JSON 结果（客户端 api() 语义：网络失败→network-error，不检查 HTTP 状态）。@req REQ-WEB-093 @source AJ:1160-1165 */
export interface HttpJsonResult {
  readonly status: 'ok' | 'http-error' | 'network-error';
  /** 解析后的 JSON（network-error 时为 null）。 */
  readonly json: JsonValue | null;
  /** 网络错误 toast 文案（'Server not reachable'）或空。 */
  readonly errorText: string | null;
}

/** 通用 API 结果（业务错误由响应 JSON 的 error 字段表达）。@req REQ-WEB-093 @go ApiResult */
export type ApiResult<T> =
  | { readonly status: 'ok'; readonly value: T }
  | { readonly status: 'http-error'; readonly errorText: string }
  | { readonly status: 'network-error'; readonly errorText: string };


/** HTTP 调用清单（21 项 = 客户端使用 19 项 + 契约补齐 2 项：getMeta、suggestStop；字段级 schema 以 REQ-UIAPI §4.1 为准）。@req REQ-WEB-094、REQ-UIAPI-001..030 @go DashboardHttpClient */
export interface DashboardHttpClient {
  /** 1. GET /api/cities → CityLabel[]（启动期，失败静默）。@req REQ-WEB-015、REQ-UIAPI-004 @stateful */
  getCities(): Promise<ApiResult<readonly CityLabel[]>>;
  /** 2. GET /api/favourites（启动期，失败静默）。@req REQ-WEB-043、REQ-UIAPI-010 @stateful */
  getFavourites(): Promise<ApiResult<readonly Favourite[]>>;
  /** 3. POST /api/favourites {name,lngLat} → 列表（name 缺省 'Favourite'/截断 60；服务端输入校验策略待 REQ-UIAPI §7-5）。@req REQ-WEB-043、REQ-UIAPI-011 @stateful @coords [lng,lat] */
  createFavourite(name: string, lngLat: LngLat): Promise<ApiResult<readonly Favourite[]>>;
  /** 4. DELETE /api/favourites/:id → 列表。@req REQ-WEB-043、REQ-UIAPI-012 @stateful */
  deleteFavourite(id: Id): Promise<ApiResult<readonly Favourite[]>>;
  /** 5. GET /api/search?q= → SearchResult[]（q<2 字符返回空；收藏优先/最多 40）。@req REQ-WEB-042、REQ-UIAPI-013 @stateful */
  search(query: string): Promise<ApiResult<readonly SearchResult[]>>;
  /** 6. POST /api/route {lngLat,name,kind,mode} → route；400 无路/409 规划失败。ADR-007：并发请求服务端串行排队，不返回旧/空 route。@req REQ-WEB-033、REQ-UIAPI-016/028 @stateful */
  requestRoute(picked: PickedPoint, mode: RouteRequestMode): Promise<ApiResult<RouteViewModel | null>>;
  /** 7. POST /api/route/job → route；404 无活动 job/409 规划失败。@req REQ-WEB-065、REQ-UIAPI-019 @stateful */
  requestJobRoute(): Promise<ApiResult<RouteViewModel | null>>;
  /** 8. DELETE /api/route（可带 all）→ route|null；409 规划失败。@req REQ-WEB-065、REQ-UIAPI-017 @stateful */
  clearRoute(): Promise<ApiResult<RouteViewModel | null>>;
  /** 9. DELETE /api/route/stop/:id → route；409 规划失败。@req REQ-WEB-044、REQ-UIAPI-018 @stateful */
  removeRouteStop(id: Id): Promise<ApiResult<RouteViewModel | null>>;
  /** 10. POST /api/suggestion/accept → {}（副作用：加入 waypoint+replan+广播）。@req REQ-WEB-045、REQ-UIAPI-020 @stateful */
  acceptSuggestion(): Promise<ApiResult<JsonValue>>;
  /** 11. POST /api/suggestion/dismiss → {}（该 kind 15 min 不再建议）。@req REQ-WEB-045、REQ-UIAPI-021 @stateful */
  dismissSuggestion(): Promise<ApiResult<JsonValue>>;
  /** 12. GET /api/mapdlc → info（owned/detected/mode 已定稿）。@req REQ-WEB-075、REQ-UIAPI-007 @stateful */
  getMapDlcInfo(): Promise<ApiResult<MapDlcInfo>>;
  /** 13. GET /api/voices → string[]（Piper/系统混合列表）。@req REQ-WEB-075、REQ-UIAPI-008 @pending 列表格式待 REQ-PLAT 确认（REQ-UIAPI §7-9） @stateful */
  getVoices(): Promise<ApiResult<readonly string[]>>;
  /** 14. POST /api/voice/test → {}（临时 PC 朗读，不广播/不持久化）。@req REQ-WEB-075、REQ-UIAPI-009 @stateful */
  testVoice(): Promise<ApiResult<JsonValue>>;
  /** 15. PUT /api/settings patch → 完整 AppSettings（服务端合并+持久化+广播；字段校验策略待 REQ-UIAPI §7-5）。@req REQ-WEB-074、REQ-UIAPI-006 @stateful */
  putSettings(patch: SettingsPatch): Promise<ApiResult<AppSettings>>;
  /** 16. PUT /api/job/earliest {earliest} → {earliest}；409 无活动 job。@req REQ-WEB-057、REQ-UIAPI-014 @stateful @units game-minutes */
  putJobEarliest(earliest: GameMinutes | null): Promise<ApiResult<JsonValue>>;
  /** 17. GET /sprites.json → sprite 尺寸表（失败→静默）。@req REQ-WEB-013、REQ-UIAPI-024 @stateful */
  getSprites(): Promise<ApiResult<Readonly<Record<string, SpriteSize>>>>;
  /** 18. GET /api/settings（仅 demo 模式；真实模式下由 hello 提供）。@req REQ-WEB-110、REQ-UIAPI-005 @stateful */
  getSettingsForDemo(): Promise<ApiResult<AppSettings>>;
  /** 19. GET /api/connect → 连接页信息。@req REQ-WEB-100、REQ-UIAPI-002 @stateful */
  getConnectInfo(): Promise<ApiResult<ConnectInfo>>;
  /** 20. GET /api/meta → 地图范围/比例常量（客户端当前不消费；P5/第三方契约补齐）。@req REQ-UIAPI-001 @go GetMeta @stateful */
  getMeta(): Promise<ApiResult<MapMeta>>;
  /** 21. POST /api/suggest {kind} → SuggestedStop（stop:fuel/rest/service 按钮使用；服务端同时广播 suggestion）。@req REQ-UIAPI-022 @go SuggestStop @stateful */
  suggestStop(kind: SuggestionKind): Promise<ApiResult<SuggestedStop>>;
}


// ---- WebSocket ----


/** WebSocket 回调（低层）。@req REQ-WEB-090 */
export interface WebSocketHandlers {
  /** @stateful */
  onMessage(rawJson: string): void;
  /** @stateful */
  onClose(): void;
  onOpen?: VoidHandler;
  onError?: Handler<string>;
}

/** WebSocket 连接句柄（readyState===OPEN 才发送）。@req REQ-WEB-090/092 */
export interface SocketConnection {
  /** @stateful */
  send(rawJson: string): void;
  /** @stateful */
  close(): void;
  /** @stateful */
  isOpen(): boolean;
}

/** 协议层（连接/重连/消息解析/发送）。@req REQ-WEB-090..092 @go ClientProtocol */
export interface ClientProtocol {
  /** 连接 ws://{host}/ws；收到消息回调解析后的联合类型（未知类型→null）；断线后按 reconnectDelayMs 自动重连（REQ-WEB-006/090）。@req REQ-WEB-006、REQ-WEB-090 @stateful */
  connect(host: string, onMessage: Handler<WsServerMessage | null>, onState: Handler<ConnectionState>): void;
  /** 发送（仅 OPEN；否则静默丢弃）。 @stateful */
  send(message: WsClientMessage): void;
  /** 当前状态。 @pure */
  state(): ConnectionState;
  /** 解析原始 JSON（非法 JSON→null）。 @pure */
  parse(rawJson: string): WsServerMessage | null;
}

/** 协议常量。@req REQ-WEB-090/092 @source AJ:1186,850 @go ProtocolConstants */
export interface ProtocolConstants {
  /** WS 路径。@source AJ:1168 */
  readonly wsPath: '/ws';
  /** 重连延迟。@units ms @source AJ:1186 */
  readonly reconnectDelayMs: 1500;
  /** 发送前置 readyState 值。@source AJ:850 */
  readonly openReadyState: 1;
  /** 单次 hold 上限。@units ms @source SB:2843-2866 */
  readonly maxHoldMs: 6000;
}

// ============================================================================
// 13. 语音输出 / 屏幕常亮 / 车辆控制 / Enter helper
// ============================================================================

/** 设备端语音输出控制器（speakHere 规则）。@req REQ-WEB-078 @source AJ:1202-1215 @go SpeechOutputController */
export interface SpeechOutputController {
  /** 设备是否允许朗读（DeviceStore 'speakHere'，默认 true）。 @stateful */
  isEnabledOnDevice(): boolean;
  /** 设置设备开关（设置页复选框）。@req REQ-WEB-075 @stateful */
  setEnabledOnDevice(enabled: boolean): void;
  /** 朗读：未启用/无 speechSynthesis → 静默；rate=clamp(0.5,2,1+rate/10)、volume=clamp(0,1,volume/100)；
   *  voice 选择：en + (natural|google|neural) 优先，否则任意 en；urgent→先 cancel。
   *  @param rate 服务端/设置传入 -10..10（缺省 0 → 1.0）
   * @stateful @units % 
   *  @param volume 0..100（缺省 90） */
  speak(text: string, urgent: boolean, rate?: number, volume?: Percent): void;
  /** voiceTest 按钮的固定示例句（设备端输出时）。@req REQ-WEB-075 @source AJ:1137 @stateful @units % */
  speakTestPhrase(rate: number, volume: Percent): void;
}

/** 屏幕常亮控制器（wake lock + video 回退规则）。@req REQ-WEB-079 @source AJ:1217-1257 @go KeepAwakeController */
export interface KeepAwakeController {
  /** 页面加载/pointerdown/visible 时调用。@param settings null=视为开启 @stateful */
  onActivity(settings: AppSettings | null): Promise<void>;
  /** 页面隐藏/关闭设置时调用。 @stateful */
  onHidden(): void;
  /** 当前是否保持（wakeLock 或 video 播放中）。 @stateful */
  isHeld(): boolean;
}

/** 特殊控制 id（有专用行为，而非单纯 press mix）。@req REQ-WEB-081 @source AJ:869-897 */
export type SpecialControlId = 'engine' | 'radiotoggle' | 'wipers' | 'lwinopen' | 'rwinopen';

/** 车辆控制快照（本地维护状态）。@req REQ-WEB-081 */
export interface VehicleControlsSnapshot {
  /** @default false */
  readonly radioOn: boolean;
  /** 0..3。@default 0 */
  readonly wiperLevel: number;
  /** @default false */
  readonly windowLeftOpen: boolean;
  /** @default false */
  readonly windowRightOpen: boolean;
}

/** Enter helper 模型。@req REQ-WEB-081 @source AJ:708-728 */
export interface ActionPromptModel {
  readonly visible: boolean;
  readonly kind: StopKind;
  readonly icon: IconName;
  readonly title: string;
  readonly sub: string;
  /** 信息行（休息富余；空=隐藏）。 */
  readonly info: string;
  readonly infoVisible: boolean;
  readonly goLabel: string;
  /** 需要先熄火（样式 class engine）。 */
  readonly engineFirst: boolean;
}

/** Enter helper 控制器。@req REQ-WEB-081 */
export interface ActionPromptController {
  /** 依据 state.here/timing/settings/refuelActive 生成模型；hiddenName 匹配时隐藏。 @stateful */
  model(state: DashboardState, refuelActive: boolean, hiddenPlaceName: string | null): ActionPromptModel;
  /** 主按钮动作（熄火/加油/Enter）；返回是否发送了动作。 @stateful */
  go(state: DashboardState): boolean;
  /** 关闭（记录 hiddenPlaceName）。 @stateful */
  close(placeName: string | null): void;
}

/** 车辆控制（WS 发送 + 特殊控件本地状态）。@req REQ-WEB-081、REQ-WEB-092 @go VehicleControls */
export interface VehicleControls {
  /** 单键/长按（hold 会按 5.5 s 分段，单条 <=6 s）。@req REQ-WEB-081 @stateful @units ms */
  press(mix: CarControlMix | string, holdMs?: Millis): void;
  /** 高层动作（engine/refuel）。@req REQ-WEB-081 @stateful */
  action(action: 'engine' | 'refuel', want?: 'on' | 'off'): void;
  /** 特殊控件当前 label（按钮文案/LED）。@req REQ-WEB-066/081 @stateful */
  specialLabel(id: SpecialControlId, state: DashboardState | null): string;
  /** 执行特殊控件。@req REQ-WEB-081 @stateful */
  runSpecial(id: SpecialControlId): void;
  /** 雨刷遥测同步（稳定 1.2 s 且按压 3 s 后才跟随）。@req REQ-WEB-082 @stateful */
  syncWipers(reportedOn: boolean | null): void;
  /** 当前本地状态。@req REQ-WEB-081 @stateful */
  snapshot(): VehicleControlsSnapshot;
}

// ============================================================================
// 14. 渲染编排 / 仪表盘根接口
// ============================================================================

/** 一次性渲染输入（WS state 或 demo state）。@req REQ-WEB-091、REQ-WEB-097 */
export interface RenderInput {
  readonly state: DashboardState;
  readonly settings: AppSettings | null;
  readonly route: RouteViewModel | null;
}

/** 仪表盘渲染器（render(state) 的领域编排）。@req REQ-WEB-091、REQ-WEB-097 @go DashboardRenderer */
export interface DashboardRenderer {
  /** 全量渲染：连接徽标/速度告警/junction/相机回退/导航 banner/job/place/主题/倒车/卡片。@req REQ-WEB-091 @stateful */
  render(input: RenderInput): void;
  /** 主题自动切换（每次 render 调用；必要时重建地图样式并保持相机）。@req REQ-WEB-076 @stateful */
  autoTheme(state: DashboardState, settings: AppSettings | null): void;
  /** 倒车自动打开/关闭摄像头 sheet。@req REQ-WEB-080 @stateful @units 档位 */
  autoReverseCamera(gear: number | null, settings: AppSettings | null, editing: boolean): void;
  /** 刷新 job 卡片文案（timing 变化时）。@req REQ-WEB-057 @stateful */
  renderJob(job: JobInfo | null, timing: DeliveryTiming | null): void;
  /** 刷新 Enter helper。@req REQ-WEB-081 @stateful */
  renderPlace(state: DashboardState, refuelActive: boolean): void;
  /** 渲染后发送本地振动/告警副作用（超速提示 15 s 去抖）。@req REQ-WEB-064 @stateful */
  speedingAlert(state: DashboardState, settings: AppSettings | null): void;
}

/** 仪表盘组合根（app.js 的接口化；所有依赖注入）。@req REQ-WEB-097 @go WebDashboard */
export interface WebDashboard {
  /** 启动接线：DOM 就绪后初始化 map/事件/请求/WS/keepAwake；立即返回。@req REQ-WEB-097 @stateful */
  start(): Promise<void>;
  /** 当前渲染器。 @stateful */
  renderer(): DashboardRenderer;
  /** 依赖（测试/P5 可替换）。 @stateful */
  dependencies(): WebDashboardDependencies;
}

/** 组合根依赖（DI 容器的最小集合）。@go WebDashboardDependencies */
export interface WebDashboardDependencies {
  readonly browser: BrowserCapabilities;
  readonly shell: UiShell;
  readonly map: MapView;
  readonly camera: CameraController;
  readonly nav: NavView;
  readonly widgets: WidgetSystem;
  readonly settings: SettingsStore;
  readonly settingsUi: SettingsUi;
  readonly theme: ThemeResolver;
  readonly formatters: Formatters;
  readonly protocol: ClientProtocol;
  readonly http: DashboardHttpClient;
  readonly speech: SpeechOutputController;
  readonly keepAwake: KeepAwakeController;
  readonly controls: VehicleControls;
  readonly actionPrompt: ActionPromptController;
  readonly gestures: PageGesturePolicy;
  readonly edit: EditModeController;
  readonly search: SearchController;
  readonly favourites: FavouritesController;
  readonly suggestions: SuggestionController;
  readonly pointMenu: PointMenuController;
  readonly stopMenu: StopMenuController;
  readonly mapButtons: MapButtonsController;
  readonly longPress: LongPressTracker;
  readonly marker: TruckMarker;
  readonly cards: CardPresenters;
  readonly gauges: GaugePresenters;
  readonly otherCards: OtherCardPresenters;
}


// ============================================================================
// 15. demo 模式（?demo 的假 server/假 WS）
// ============================================================================

/** demo 查询参数（?theme/?drive/?here/&engine/?early）。@req REQ-WEB-110 @source DJ:15-16,104-122 */
export interface DemoQuery {
  /** ?theme=auto|day|night（缺省 night）。@optional */
  readonly theme?: ThemeMode;
  /** ?drive 存在时 state.lngLat 随时间移动。 */
  readonly drive: boolean;
  /** ?here=company|service|fuel|rest。@optional */
  readonly here?: 'company' | 'service' | 'fuel' | 'rest';
  /** &engine 存在时 fuel/rest 地点显示 engineOn=true。 */
  readonly engine: boolean;
  /** ?early=1 时 timing.early=14。 */
  readonly early: boolean;
}

/** demo 假 API 结果（passthrough=交给真实 fetch）。@req REQ-WEB-110 */
export type DemoFetchOutcome =
  | { readonly kind: 'json'; readonly value: JsonValue }
  | { readonly kind: 'passthrough' };

/** demo 后端（demo.js 的接口化）。@req REQ-WEB-110 @go DemoBackend */
export interface DemoBackend {
  /** 解析 location.search。 @stateful */
  parseQuery(search: string): DemoQuery;
  /** 初始/当前 demo settings（PUT 后变化；layouts 持久化到 localStorage demoLayouts）。 @stateful */
  settings(): AppSettings;
  /** 当前 demo 路线（own 停靠点全排列 → job）。 @stateful */
  route(): RouteViewModel;
  /** 生成第 t 秒的确定性 state（t 每 200 ms +0.2）。 @stateful @units s */
  stateAt(elapsedSeconds: Seconds): DashboardState;
  /** 处理假 API（覆盖 /api/settings、/api/favourites、/api/cities、/api/route*、/api/suggest*；其它 /api/*→{error:'Demo mode'}，/sprites*→{}，其余 passthrough）。 @stateful */
  handleFetch(request: HttpRequestSpec): Promise<DemoFetchOutcome>;
  /** 创建假 WebSocket（50 ms 后 hello，之后每 200 ms state）。 @stateful */
  createWebSocket(handlers: WebSocketHandlers): SocketConnection;
  /** 停靠点全排列排序（欧氏距离，从 car 依次经过各停靠点再回 job）。 @stateful @coords [lng,lat] */
  orderStops(stops: readonly RouteStop[], carPosition: LngLat, jobPosition: LngLat): readonly RouteStop[];
  /** 查询参数。 @stateful */
  query(): DemoQuery;
}

/** demo 常量。@req REQ-WEB-110 @source DJ:74-86 */
export interface DemoConstants {
  /** hello 延迟。@units ms */
  readonly helloDelayMs: 50;
  /** state 推送间隔。@units ms */
  readonly stateIntervalMs: 200;
  /** 每次推送的时间增量。@units s */
  readonly tickSeconds: 0.2;
  /** localStorage 键。 */
  readonly layoutsStorageKey: 'demoLayouts';
  /** 假路线固定值。@units m / s */
  readonly routeDistanceM: 180000;
  readonly routeDurationS: 9000;
}

// ============================================================================
// 16. 连接页 / setup 页（独立页面内联脚本；不在 P1 coverage-scope）
// ============================================================================

/** 连接页模型（connect.html）。@req REQ-WEB-100 @source CON:66-86 */
export interface ConnectPageModel {
  /** 主地址（urls[0]；空则 location.origin）。 */
  readonly primaryUrl: string;
  /** 其它地址文案（'Other addresses of this PC: ...'；空字符串=不显示）。 */
  readonly otherAddressesText: string;
  /** 端口文案（':8080' 回退）。 */
  readonly portText: string;
  /** 二维码图片 URL（'api/qr.svg?u='+encodeURIComponent(primaryUrl)）。 */
  readonly qrUrl: string;
  /** 游戏是否已连接（绿点）。 */
  readonly gameConnected: boolean;
  /** 游戏状态文案（'Game connected' / 'Waiting for the game, start American Truck Simulator'）。 */
  readonly gameText: string;
}

/** 连接页控制器。@req REQ-WEB-100 @source CON:66-86 @go ConnectPage */
export interface ConnectPage {
  /** 拉取 api/connect 并刷新 DOM（失败静默保留上次值）。 @stateful */
  refresh(): Promise<void>;
  /** 当前模型（测试/P5 断言）。 @stateful */
  model(): ConnectPageModel | null;
}

/** setup 步骤状态。@req REQ-WEB-101 @source SET:47 @go SetupStepState */
export type SetupStepState = 'wait' | 'run' | 'ok' | 'skip' | 'warn' | 'fail';

/** setup 步骤模型。@req REQ-WEB-101 @source LAUNCH:600-620 */
export interface SetupStepModel {
  /** 步骤 id（如 'game'/'plugin'/'map'/'voice'/'server'）。 */
  readonly id: string;
  readonly label: string;
  readonly detail: string;
  readonly state: SetupStepState;
  /** 进度 0..1（state==='run' 时显示进度条）。@optional */
  readonly progress?: Fraction;
}

/** setup 页面模型。@req REQ-WEB-101 @source SET:48-63 */
export interface SetupPageModel {
  readonly steps: readonly SetupStepModel[];
  /** 需要用户选择游戏目录（game 步骤显示输入框+按钮）。 */
  readonly needGameDir: boolean;
  /** 错误文本（空=无错误）。 */
  readonly error: string;
  /** 报告链接（缺省 GitHub issues URL）。 */
  readonly reportUrl: string;
}

/** setup tick 结果：渲染新模型或跳转连接页。@req REQ-WEB-101、REQ-WEB-102 */
export type SetupTickResult =
  | { readonly kind: 'rendered'; readonly model: SetupPageModel }
  | { readonly kind: 'redirect'; readonly page: PageId };

/** setup 页控制器。@req REQ-WEB-101 @source SET:66-81 @go SetupPage */
export interface SetupPage {
  /** 拉取 /setup/status 并渲染（错误时探测 /api/connect，成功→redirect /connect）。 @stateful */
  tick(): Promise<SetupTickResult>;
  /** 当前模型。 @stateful */
  model(): SetupPageModel | null;
  /** 提交游戏目录（POST /setup/game-dir；非 2xx→提示文案）。 @stateful */
  chooseGameDirectory(dir: string): Promise<boolean>;
  /** POST /setup/retry。 @stateful */
  retry(): Promise<void>;
  /** POST /setup/open-logs。 @stateful */
  openLogs(): Promise<void>;
  /** 当前是否应避免重渲染（用户正在输入目录）。 @stateful */
  shouldPreserveInput(focusedElementId: string | null): boolean;
}

// ============================================================================
// 17. 常量附录（公式/阈值；P4 Go 必须逐值一致）
// ============================================================================

/** 交互阈值常量。@req REQ-WEB-032/040/042/046/090/095 @source 见各字段注释 @go InteractionConstants */
export interface InteractionConstants {
  /** 地图/停靠点长按。@units ms @source AJ:492 */
  readonly longPressMs: 500;
  /** 长按移动取消阈值。@units px @source AJ:492 */
  readonly longPressMovePx: 10;
  /** 长按释放后普通点击不关闭菜单的窗口。@units ms @source AJ:512 */
  readonly menuClickCloseDebounceMs: 600;
  /** toast 显示时长。@units ms @source AJ:1190 */
  readonly toastMs: 3000;
  /** 搜索防抖。@units ms @source AJ:605 */
  readonly searchDebounceMs: 250;
  /** 搜索最少字符。@source AJ:595 */
  readonly searchMinChars: 2;
  /** WS 重连延迟。@units ms @source AJ:1186 */
  readonly wsReconnectMs: 1500;
  /** step 保存防抖。@units ms @source AJ:1116 */
  readonly settingsStepDebounceMs: 450;
  /** 保存成功闪烁。@units ms @source AJ:1101 */
  readonly settingsSavedFlashMs: 1400;
  /** widget 添加高亮。@units ms @source WJ:656 */
  readonly widgetJustAddedMs: 1800;
  /** 抽屉卡片 hold-drag。@units ms @source WJ:757 */
  readonly drawerHoldMs: 350;
  /** 抽屉卡片滑动取消阈值。@units px @source WJ:758 */
  readonly drawerSwipeCancelPx: 8;
  /** 手势结束（触摸）。@units ms @source AJ:485 */
  readonly gestureEndTouchMs: 150;
  /** 手势结束（滚轮）。@units ms @source AJ:486 */
  readonly gestureEndWheelMs: 400;
  /** 停止跟随时归北动画时长。@units ms @source AJ:312 */
  readonly stopFollowEaseMs: 400;
}

/** 相机常量。@req REQ-WEB-020/021/022/023 @source AJ:390-486 @go CameraConstants */
export interface CameraConstants {
  readonly speedZoomTable: readonly (readonly [Mps, ZoomLevel])[];
  /** 无路线时 zoom 修正。@source AJ:403 */
  readonly noRouteZoomOffset: -0.6;
  /** 速度 EMA 新值权重。@source AJ:427 */
  readonly speedEmaAlpha: 0.15;
  /** 速度 EMA 旧值权重。@source AJ:427 */
  readonly speedEmaBeta: 0.85;
  /** 速度窗口。@units ms @source AJ:419 */
  readonly historyWindowMs: 120;
  /** 有效 dt 下界。@units s @source AJ:421 */
  readonly minVelocityDt: 0.04;
  /** 有效 dt 上界。@units s @source AJ:421 */
  readonly maxVelocityDt: 1.5;
  /** 传送判定距离。@units m @source AJ:417 */
  readonly teleportDistanceM: 400;
  /** 速度平滑权重。@source AJ:422-423 */
  readonly velocitySmoothing: 0.5;
  /** 位置平滑系数分母。@source AJ:438 */
  readonly positionSmoothingRate: 14;
  /** bearing 平滑系数。@source AJ:440 */
  readonly bearingSmoothingRate: 8;
  /** 每帧 dt 上限。@units s @source AJ:433 */
  readonly maxFrameDt: 0.1;
  /** 预测提前上限。@units s @source AJ:436 */
  readonly maxPredictionAheadSec: 0.35;
  /** zoom 变化速率。@source AJ:449 */
  readonly zoomRatePerSec: 1.1;
  /** zoom 平滑系数。@source AJ:450 */
  readonly zoomSmoothingRate: 2.5;
  /** 用户缩放偏移上限（±）。@units zoom-levels @source AJ:480 */
  readonly userOffsetLimit: 4;
  /** 有路线时顶部 padding 比例。@source AJ:464 */
  readonly routePaddingTopFraction: 0.44;
}

/** junction 常量。@req REQ-WEB-051/052 @source AJ:52-154 @go JunctionConstants */
export interface JunctionConstants {
  /** 提前秒数缺省。@units s @default 15 @source AJ:119 */
  readonly defaultLeadSec: 15;
  /** 繁忙路口提前量倍数。@source AJ:124 */
  readonly busyLeadFactor: 1.4;
  /** 强制接近距离。@units m @source AJ:125 */
  readonly nearDistanceM: 80;
  /** banner now 阈值。@units s @source AJ:145 */
  readonly nowSecs: 6;
  /** banner near 阈值。@units s @source AJ:144 */
  readonly nearSecs: 6;
  /** 振动阈值。@units s @source AJ:147 */
  readonly vibrateSecs: 7;
  /** 振动最低速度。@units m/s @source AJ:147 */
  readonly vibrateMinSpeedMps: 3;
  /** 车道显示距离。@units m @source AJ:148 */
  readonly laneShowDistanceM: 1500;
  /** then 距离阈值。@units m @source AJ:151 */
  readonly thenDistanceM: 500;
  /** chained 距离阈值。@units m @source AJ:103 */
  readonly chainedDistanceM: 600;
  /** 自动缩放基准偏移。@source AJ:139 */
  readonly targetBaseOffset: 0.4;
  /** 自动缩放上限偏移。@source AJ:139 */
  readonly targetMaxOffset: 1.3;
  /** 自动缩放绝对上限。@source AJ:139 */
  readonly targetAbsoluteMaxZoom: 16.5;
  /** junction 目标计算的地图比例（fit 到屏幕 60%）。@source AJ:136-139 */
  readonly fitScreenFraction: 0.6;
  /** 最小拟合距离。@units m @source AJ:133 */
  readonly minFitDistanceM: 6;
}

/** 路线平滑常量。@req REQ-WEB-053 @source AJ:620 @go RouteConstants */
export interface RouteConstants {
  /** Douglas–Peucker 阈值。@units m */
  readonly smoothingToleranceM: 90;
  /** Chaikin 迭代次数。 */
  readonly chaikinIterations: 2;
  /** 纬度换算系数。@source AJ:623 */
  readonly metresPerDegLat: 110540;
  /** 经度换算基数。@source AJ:623 */
  readonly metresPerDegLngBase: 111320;
}

/** 地图 paint 常量。@req REQ-WEB-012/014 @source AJ:193-251 @go MapPaintConstants */
export interface MapPaintConstants {
  /** M2PX 分母。@source AJ:213 */
  readonly metresToPixelsDivisor: 62500;
  /** 路线显示宽（地图米）。@source AJ:224 */
  readonly routeWidthM: 135;
  /** 路线 casing 倍数。@source AJ:226 */
  readonly routeCaseFactor: 1.35;
  /** 道路默认宽（地图米）。@source AJ:214 */
  readonly defaultRoadWidthM: 300;
  /** 缩略图/瓦片 minzoom/maxzoom。@source AJ:231 */
  readonly tileMinzoom: 0;
  readonly tileMaxzoom: 15;
  /** 初始中心/缩放。@source AJ:256-258 */
  readonly initialCenter: LngLat;
  readonly initialZoom: ZoomLevel;
  readonly minZoom: ZoomLevel;
  readonly maxZoom: ZoomLevel;
  readonly maxPitch: Degrees;
}

/** 地图颜色板（light/dark）。@req REQ-WEB-011/012 @source AJ:195-204 @go MapStylePalette */
export interface MapStylePalette {
  readonly land: { readonly light: string; readonly dark: string };
  readonly road: {
    readonly light: { readonly freeway: readonly [string, string]; readonly divided: readonly [string, string]; readonly local: readonly [string, string] };
    readonly dark: { readonly freeway: readonly [string, string]; readonly divided: readonly [string, string]; readonly local: readonly [string, string] };
  };
  /** area color 索引 0..8。@source AJ:202-204 */
  readonly area: { readonly light: readonly string[]; readonly dark: readonly string[] };
  /** 路线填充/casing 颜色。@source AJ:241-242 */
  readonly routeFill: string;
  readonly routeCasing: string;
  readonly ferry: string;
}

/** ICON_ZOOM 表。@req REQ-WEB-013 @source AJ:164-167 */
export const ICON_ZOOM_TABLE: Readonly<Record<'company' | 'facility', readonly (readonly [ZoomLevel, number])[]>> = {
  company: [[5, 0.7], [9, 1.15], [14, 1.8], [16, 2.1]],
  facility: [[4, 0.85], [8, 1.2], [12, 1.5], [15, 1.8]],
};

/** BRANCH_ANGLE 表。@req REQ-WEB-052 @source AJ:55 */
export const BRANCH_ANGLE_TABLE: Readonly<Record<string, Degrees>> = {
  '0': 0, '-1': 0, '1': -45, '2': -90, '3': -135, '4': -180,
  '11': 45, '12': 90, '13': 135, '14': 180,
};

/** DIR 箭头表。@req REQ-WEB-050 @source AJ:47 */
export const DIR_ARROW_TABLE: Readonly<Record<string, string>> = {
  '0': '↑', '1': '↗', '2': '←', '3': '↙', '4': '↶', '11': '↗', '12': '→', '13': '↘', '14': '↷',
  '29': '↗', '-1': '⤴', '-2': '↑', '-3': '🏁', '-4': '⛴',
};

/** DIR_TEXT 表。@req REQ-WEB-050 @source AJ:48 */
export const DIR_TEXT_TABLE: Readonly<Record<string, string>> = {
  '0': 'Continue', '1': 'Keep left', '2': 'Turn left', '3': 'Sharp left', '4': 'U-turn',
  '11': 'Keep right', '12': 'Turn right', '13': 'Sharp right', '14': 'U-turn',
  '29': 'Exit the roundabout', '-1': 'Merge', '-2': 'Start', '-3': 'Arrive', '-4': 'Take the ferry',
};

/** 振动模式。@req REQ-WEB-051/056/064/069/081 @source AJ:147,499,678,727,850,970,1181 */
export interface VibrationPatterns {
  readonly longPress: readonly number[];      // [30]
  readonly junction: readonly number[];       // [80,60,80]
  readonly speeding: readonly number[];       // [120,80,120]
  readonly suggestion: readonly number[];     // [200,100,200]
  readonly arrived: readonly number[];        // [300,100,300]
  readonly actionPrompt: readonly number[];   // [40]
  readonly buttonPress: readonly number[];    // [20]
}

/** 语音常量。@req REQ-WEB-078 @source AJ:1205-1215 @go SpeechConstants */
export interface SpeechConstants {
  readonly lang: 'en-US';
  /** rate 下/上界。 */
  readonly minRate: 0.5;
  readonly maxRate: 2;
  /** rate 变换：baseRate = 1 + rate/10。 */
  readonly rateDivisor: 10;
  /** volume 下/上界（0..1）。 */
  readonly minVolume: 0;
  readonly maxVolume: 1;
  /** volume 变换：volume/100。@source AJ:1210 */
  readonly volumeDivisor: 100;
  /** voice 名称匹配正则。@source AJ:1211 */
  readonly preferredVoicePattern: 'natural|google|neural';
}

/** 常亮常量。@req REQ-WEB-079 @source AJ:1217-1257 @go WakeConstants */
export interface WakeConstants {
  /** 回退 video 画布边长。@units px */
  readonly canvasSize: 16;
  /** 画布帧间隔。@units ms */
  readonly canvasFrameMs: 1000;
  /** 回退 video 显示边长。@units px */
  readonly videoSize: 64;
  /** video 不透明度。 */
  readonly videoOpacity: 0.01;
}

/** 车辆控制常量。@req REQ-WEB-081/082 @source AJ:857-909 @go ControlConstants */
export interface ControlConstants {
  readonly windowOpenMs: 4000;
  readonly windowCloseMs: 9000;
  /** 插件单次 hold 上限。@units ms */
  readonly maxSingleHoldMs: 6000;
  /** holdFor 分段间隔。@units ms @source AJ:863 */
  readonly holdSegmentMs: 5500;
  /** 雨刷按压后忽略遥测窗口。@units ms @source AJ:906 */
  readonly wiperPressIgnoreMs: 3000;
  /** 雨刷状态稳定窗口。@units ms @source AJ:906 */
  readonly wiperSettleMs: 1200;
  /** 雨刷降档序列间隔。@units ms @source AJ:885 */
  readonly wiperDownStepMs: 300;
  /** 雨刷降档期间额外忽略。@units ms @source AJ:886 */
  readonly wiperDownExtraMs: 1200;
}

/** 单位常量。@req REQ-WEB-077 @source AJ:19-43 @go UnitConstants */
export interface UnitConstants {
  readonly mphFactor: 2.23694;
  readonly kmhFactor: 3.6;
  readonly metresPerMile: 1609.34;
  readonly feetPerMetre: 3.28084;
  /** 公制超速容差换算。@source WJ:573 */
  readonly metricToleranceFactor: 1.609;
  /** 英尺档位步长。@units ft */
  readonly feetStep: 50;
  /** 公制距离档位步长。@units m */
  readonly metricDistanceStep: 10;
}

/** 星期名（游戏时钟）。@req REQ-WEB-057 @source AJ:755 */
export const WEEKDAY_NAMES: readonly string[] = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

/** 地图颜色板实值。@req REQ-WEB-011/012 @source AJ:195-204,241-242 */
export declare const MAP_STYLE_PALETTE: MapStylePalette;

/** 全部常量集合（Go: constants.go 对应）。@go WebConstants */
export interface WebConstants {
  readonly interaction: InteractionConstants;
  readonly camera: CameraConstants;
  readonly junction: JunctionConstants;
  readonly route: RouteConstants;
  readonly mapPaint: MapPaintConstants;
  readonly palette: MapStylePalette;
  readonly vibration: VibrationPatterns;
  readonly speech: SpeechConstants;
  readonly wake: WakeConstants;
  readonly controls: ControlConstants;
  readonly units: UnitConstants;
}

/** 默认常量值（REQ-WEB §1 与各接口注释；P4 实现必须逐值一致）。 */
export declare const WEB_CONSTANTS: WebConstants;

// ============================================================================
// 17b. 清理候选与测量伪影（不建模为接口；P2 评审记录）
// ============================================================================

/**
 * 清理候选（WP8 发现；是否纳入需求/删除由 P2 评审决定）。
 * @req REQ-WEB-120
 * 候选：
 *   1) widgets.js endDrag 的“placeholder 不在任何 zone 且 origin 存在→放回原位”分支正常交互不可达；
 *   2) settings step 的 unit 回退（out.querySelector('small') 为空时的 ''）不可达；
 *   3) drawer placeDrawer 的 ?? 80（#zone-dock 始终存在）不可达；
 *   4) fmtDur 与 fmtDurShort 逻辑重复；settings save 与 saveSettings 两条保存路径；
 *   5) damage widget tap 在 parts 缺失时 Object.entries(undefined) 抛错（未 catch）；
 *   6) demo.js localStorage JSON.parse 无 try/catch（私有模式/损坏值中断 demo）；
 *   7) renderSettings 每次渲染重复请求 /api/mapdlc 与 /api/voices（无缓存）；
 *   8) QR 正则只接受 IPv4（IPv6/主机名不生成 QR）。
 * P4 处理建议：按“不可达/防御性”记录，不进入 Go 接口；需要的行为修复走 REQ-BUG/REQ-CLEANUP 评审。
 */
export interface CleanupCandidateNote {
  readonly id: string;
  readonly description: string;
  /** 'unreachable' | 'duplicate' | 'defensive-gap' | 'inefficiency' */
  readonly category: string;
  readonly decision: 'pending-review';
}

/**
 * V8 覆盖率观测伪影（非行为；P1 已按行/分支豁免）。
 * @req REQ-WEB-122
 * V8（Node 23.9.0）对 async 函数 try/catch 内 await 之后的代码段计数恒为 0，
 * 与是否执行无关（node:inspector 最小复现）。该限制不影响本接口定义与 Go 实现。
 */
export type CoverageArtifactNote = 'v8-async-await-post-range-uncounted';

// ============================================================================
// 18. 变更记录 / 待办
// ============================================================================
/**
 * 版本：P2-gate-1（2026-12-03；在 P2-W2j-1 基础上执行 P2-gate task-58：protocol re-export + C4/C5 补全）。
 * 本次更新（P2-gate task-58）：
 *   - 94 个协议/设置/WS/API 类型改为 protocol.ts 权威 re-export（§0 单位 9、HttpRequestSpec 1、
 *     §4 设置 32、§5 视图模型 28、§6 WS 消息 15、§7 API 模型 9）；ConnectionState 保留为
 *     WsConnectionState 的 web 别名；消除 protocol↔web 71 个重复声明（web 导出 296→202）。
 *   - 补 @req：REQ-WEB 90/90（文件内逐条 @req 锚点，C4 100%）。
 *   - 补 C5 标注：281/281 方法 @pure/@stateful；数值方法 @units、坐标方法 @coords（C5 web 全 0 缺失）。
 *   - 去除 web 内已迁移类型的 @pending；待确认项随定义转移至 protocol.ts（protocol owner 跟踪）。
 * 上一版本（P2-W2j-1）更新：
 *   - 清除已定稿 @pending：HTTP 19 项响应、12 类 WS 消息、settings schema/默认值、
 *     state/job/timing/tripPlan/restPlan/here/damage/nav/route/suggestion/search/connect/mapdlc 字段名与单位
 *     （REQ-UIAPI 为权威）。
 *   - ADR-006：PositionMessage 新增 b（真北 bearing 度，2 位小数）；DashboardState 新增 posBearing?
 *     （无位置时省略，不用 null）；h 保留旧语义；CameraFix/TruckMarker 直接消费真北值。
 *   - ADR-007：route 相关 HTTP 端点注释注明“服务端串行排队，禁止 200 + 旧/空 route”（REQ-UIAPI-028）。
 *   - 新增 DashboardHttpClient.getMeta / suggestStop、MapMeta、SuggestedStop（REQ-UIAPI-001/022 契约补齐）。
 * 剩余 @pending（web.ts 内仅 5 处；其余随定义迁移至 protocol.ts）：
 *   - TelemetryChannelKey：ch 键语义/取值待 REQ-TEL（web 客户端键集合，REQ-TEL 定稿后迁移）；
 *   - MapStyleSpec / MapSourceSpec / MapLayerSpec：style layer/source 字段与瓦片 source-layer 待 REQ-MAP；
 *   - DashboardHttpClient.getVoices：voice 列表格式待 REQ-PLAT（REQ-UIAPI §7-9）。
 * 随定义迁移至 protocol.ts 的待确认项（protocol owner 跟踪，不在 web 重复标注）：
 *   - TruckLimits/GameInfo/TelemetryEvent/TelemetryChannels：语义/取值/事件 attr schema 待 REQ-TEL；
 *   - RouteStep.distance/duration、SuggestionStop.detour 单位：待 app-server 确认（REQ-UIAPI §7-3/§7-4）。
 * 已由 ADR 定稿、不再 pending：pos.b / state.posBearing（ADR-006）、route 并发语义（ADR-007，服务端行为；
 *   客户端接口形状不变）。
 * 待办：
 *   - P3/P4：把 TBD-WEB-xxx 测试映射回填 INTERFACE-MAP-WEB.md；
 *   - P5：按 ADR-006 做箭头对齐回归、按 ADR-007 做并发 route 的“有意差异”回归；
 *   - P3/后续：protocol.ts companion 文档（INTERFACE-MAP-PROTOCOL）owner 接续维护协议 schema 变更。
 */

/**
 * REQ-UIAPI（66 REQ）→ WB 接口锚点索引（P2-gate 更新依据；权威定义见 REQ-UIAPI.md）。
 * @req REQ-UIAPI-001..141
 *   001 MapMeta/getMeta；002 ConnectInfo/getConnectInfo；003 StaticAssetServer.serveQrCode；
 *   004 CityLabel/getCities；005/006 AppSettings/SettingsStore/putSettings；007 MapDlcInfo/getMapDlcInfo；
 *   008 getVoices；009 testVoice；010/011/012 Favourite 与 getFavourites/createFavourite/deleteFavourite；
 *   013 SearchResult/search；014 putJobEarliest；015..019 RouteViewModel/requestRoute/requestJobRoute/
 *   clearRoute/removeRouteStop；020/021 acceptSuggestion/dismissSuggestion；022 SuggestedStop/suggestStop；
 *   023..026 MapEngine/MapStyleSpec/StaticAssetServer；027 ApiResult/ApiErrorResponse；
 *   028 requestRoute 注释（ADR-007 串行排队）；029 getConnectInfo；030 BrowserCapabilities.origin/host；
 *   101 ClientProtocol.connect；102 WsHelloMessage；103 WsStateMessage/DashboardState；
 *   104 WsPosMessage/PositionMessage；105 WsRouteMessage；106 WsSuggestionMessage；107 WsSettingsMessage；
 *   108 WsArrivedMessage；109 WsNoticeMessage；110 WsMapDataMessage；111 WsSayMessage；112 WsRefuelMessage；
 *   113 WsPressMessage；114/115 WsActionMessage；116 ClientProtocol/ConnectionState；117 HttpJsonResult/parse；
 *   118 DashboardState.connected/ConnectionState；119 WsSayMessage/SpeechOutputController；
 *   120 PositionMessage.b/DashboardState.posBearing（ADR-006）；
 *   121..125 SettingsPatch/AppSettings/持久化 schema（REQ-UIAPI §2.10/§4.3）；
 *   131 StaticAssetServer（路径安全）；132 JsonValue/ApiErrorResponse；133 各单位注解；
 *   134 MapView.reloadMapData/WsMapDataMessage；135 ClientProtocol/state 频率注释；
 *   136 WsSuggestionMessage/SuggestionController；137 WsArrivedMessage；138 WsSayMessage；
 *   139 RouteViewModel/DeliveryTiming/TripPlan；140 MapEngine 瓦片注释；
 *   141 InteractionConstants/名称截断注释。
 * 66 条锚点（逐条，供自动校验）：REQ-UIAPI-001、REQ-UIAPI-002、REQ-UIAPI-003、REQ-UIAPI-004、REQ-UIAPI-005、REQ-UIAPI-006、REQ-UIAPI-007、REQ-UIAPI-008、REQ-UIAPI-009、REQ-UIAPI-010、REQ-UIAPI-011、REQ-UIAPI-012、REQ-UIAPI-013、REQ-UIAPI-014、REQ-UIAPI-015、REQ-UIAPI-016、REQ-UIAPI-017、REQ-UIAPI-018、REQ-UIAPI-019、REQ-UIAPI-020、REQ-UIAPI-021、REQ-UIAPI-022、REQ-UIAPI-023、REQ-UIAPI-024、REQ-UIAPI-025、REQ-UIAPI-026、REQ-UIAPI-027、REQ-UIAPI-028、REQ-UIAPI-029、REQ-UIAPI-030、REQ-UIAPI-101、REQ-UIAPI-102、REQ-UIAPI-103、REQ-UIAPI-104、REQ-UIAPI-105、REQ-UIAPI-106、REQ-UIAPI-107、REQ-UIAPI-108、REQ-UIAPI-109、REQ-UIAPI-110、REQ-UIAPI-111、REQ-UIAPI-112、REQ-UIAPI-113、REQ-UIAPI-114、REQ-UIAPI-115、REQ-UIAPI-116、REQ-UIAPI-117、REQ-UIAPI-118、REQ-UIAPI-119、REQ-UIAPI-120、REQ-UIAPI-121、REQ-UIAPI-122、REQ-UIAPI-123、REQ-UIAPI-124、REQ-UIAPI-125、REQ-UIAPI-131、REQ-UIAPI-132、REQ-UIAPI-133、REQ-UIAPI-134、REQ-UIAPI-135、REQ-UIAPI-136、REQ-UIAPI-137、REQ-UIAPI-138、REQ-UIAPI-139、REQ-UIAPI-140、REQ-UIAPI-141。
 */
