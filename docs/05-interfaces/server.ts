/**
 * 05-interfaces/server.ts — 服务端组合接口权威（P2-W2q 草案）
 *
 * 目的
 * ----
 * 把 apps/codriver/server.ts 的“组合/编排”职责抽象为语言中立接口：服务启动、
 * 平台/插件桥、遥测 ingest、地图运行期、路线编排、建议编排、语音调度、仪表盘
 * HTTP/WS、输入控制、设置/收藏持久化、运行时状态与错误。
 *
 * 边界（权威分工，不重复声明）
 * ----------------------------
 * - 领域数据类型/纯算法：见 navigation.ts / map.ts / map-data.ts / libs.ts。
 * - 平台能力（文件系统/进程/时钟/voice/Piper/游戏目录）：platform.ts。
 * - 插件侧协议/帧/按键盘：plugin.ts。
 * - 仪表盘客户端线格式（AppSettings/WsServerMessage/DashboardState/...）：web.ts。
 * - REQ-UIAPI 的 HTTP/WS/持久化：本文件定义服务端组合接口，但消息负载引用 web.ts。
 * - 行为权威仍是 P1-WP7 的 server 测试（apps/codriver/tests/server/*）；本接口在
 *   app-server 完成 P1 后由其 review 并回填 @pending（见 INTERFACE-MAP-SERVER §6）。
 *
 * 约定（与其它接口文件一致）
 * --------------------------
 * - @req <REQ ID>：REQ-UIAPI-xxx / REQ-TEL-xxx / REQ-SUG-xxx / REQ-NAV-xxx /
 *   REQ-MAP-xxx / REQ-PLUG-xxx / REQ-PLAT-xxx
 * - @units/@coords：单位与坐标系（沿用 navigation.ts / web.ts 的别名）
 * - @pure / @stateful / @mutates / @async / @threadsafe / @cached / @errors / @pending
 * - 语言中立：无 Node/浏览器专有类型；平台能力全部经 platform.ts 接口注入。
 *
 * 校验
 * ----
 * cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext
 *   --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/server.ts
 */

// ---------------------------------------------------------------------------
// 0. 共享类型：import + re-export（权威在各自域接口文件）
// ---------------------------------------------------------------------------

import type {
  Bytes, FileSource, JsonObject, JsonValue, Logger,
} from './libs';
import type {
  ActiveRoute, ActiveRouteStep, DeliveryTiming, Destination, DestinationKind,
  Direction, JobState, Mode, NavigationDomain, NavigationSession,
  NavStatePayload, RestPlan, RouteClientPayload, RouteProgress, TripPlan,
  TruckTelemetry,
} from './navigation';
import type {
  GraphAndMapData, MapAssetService, MapDataLoader, MapDlcRuntime, MapDomain,
  MapHttpApi, MapLibreStyleProvider, MapMetaResponse, MapScaleService,
  MapTileService, ProjectionService,
} from './map';
import type {
  GameLocator, Host, Log, Path, PcVoice, PiperEngine, PlatformPaths,
  ProcessRunner, UserDataLayout, VoiceSelector, Clock, FileSystemPort,
} from './platform';
import type {
  ClientFrameDecodeResult, InboundPressCommand, PluginRuntimeStatus,
  PluginState, PressPolicy, PressScheduler, TelemetryChannelName,
  WebSocketFrameCodec, WallClockTime,
} from './plugin';
import type {
  AppSettings, CityLabel, ConnectInfo, DashboardState, DamageInfo, Favourite,
  GameInfo, JobInfo, MapDlcInfo, MapMeta, PickedPoint, PlaceInfo,
  RouteRequestMode, RouteViewModel, SettingsPatch, SpriteSize, Suggestion,
  SuggestedStop, SuggestionKind, TimeZoneInfo, WsClientMessage, WsServerMessage,
} from './web';
import type { MapDataKey } from './map-data';

export type {
  ActiveRoute, ActiveRouteStep, DeliveryTiming, Destination, DestinationKind,
  Direction, JobState, Mode, NavStatePayload, RestPlan, RouteClientPayload,
  RouteProgress, TripPlan, TruckTelemetry,
} from './navigation';
export type {
  GraphAndMapData, MapAssetService, MapDataLoader, MapDlcRuntime, MapDomain,
  MapHttpApi, MapLibreStyleProvider, MapMetaResponse, MapScaleService,
  MapTileService, ProjectionService,
} from './map';
export type {
  AppSettings, CityLabel, ConnectInfo, DashboardState, DamageInfo, Favourite,
  GameInfo, JobInfo, MapDlcInfo, MapMeta, PickedPoint, PlaceInfo,
  RouteRequestMode, RouteViewModel, SettingsPatch, SpriteSize, Suggestion,
  SuggestedStop, SuggestionKind, TimeZoneInfo, WsClientMessage, WsServerMessage,
} from './web';
export type { MapDataKey } from './map-data';

// ============================================================================
// 1. 服务配置、启动相位与运行时
// ============================================================================

/** 服务端运行配置（由 launcher 传入；路径均来自 platform.UserDataLayout）。 @req REQ-UIAPI-001 */
export interface ServerConfig {
  /** 程序目录（只读：web 资产、生成器脚本、Piper）。 */ readonly programDir: Path;
  /** 用户数据根（map/data/settings/voice）。 */ readonly home: Path;
  readonly dataDir: Path;
  readonly mapDir: Path;
  readonly geojsonPath: Path;
  readonly spritesDir: Path;
  readonly appDir: Path;
  /** 仪表盘 HTTP 监听。 */ readonly http: Readonly<{
    readonly host: string;
    readonly port: number;
  }>;
  /** 插件 WS 地址（ws://127.0.0.1:25555/ws）。 */ readonly pluginUrl: string;
  /** 进度/初始化日志级别覆盖（默认 info）。 */ readonly logLevel?: string;
}

/** 启动相位（顺序执行；失败记录在 ServerStartupResult）。 @req REQ-UIAPI-131 */
export enum StartupPhase {
  LOAD_MAP = 0,
  BUILD_TILES = 1,
  CONNECT_PLUGIN = 2,
  LISTEN_HTTP = 3,
  READY = 4,
}

/** 启动依赖注入（platform.ts 能力 + 各领域接口）。 @req REQ-UIAPI-131/REQ-PLAT-001 */
export interface ServerDependencies {
  readonly host: Host;
  readonly paths: PlatformPaths;
  readonly layout: UserDataLayout;
  readonly fs: FileSystemPort;
  readonly clock: Clock;
  readonly logger: Logger;
  readonly processRunner: ProcessRunner;
  readonly gameLocator: GameLocator;
  readonly voiceSelector: VoiceSelector;
  readonly piper: PiperEngine;
  /** 已有领域接口（实现由 P4 注入）。 */
  readonly navigation: NavigationDomain;
  readonly map: MapDomain;
}

/** 启动失败分类（给 launcher/仪表盘展示原因）。 @req REQ-UIAPI-132 */
export type ServerFailureKind =
  | 'map-load-failed'
  | 'tile-build-failed'
  | 'plugin-unreachable'
  | 'http-listen-failed'
  | 'settings-corrupt'
  | 'internal';

/** 启动失败信息。 @req REQ-UIAPI-132 */
export interface ServerFailure {
  readonly kind: ServerFailureKind;
  readonly phase: StartupPhase;
  /** 面向用户的简短原因。 */ readonly reason: string;
  readonly cause?: unknown;
}

/** 启动结果（失败不抛出而是返回 failure；调用方决定退出码）。 @req REQ-UIAPI-131/132 */
export interface ServerStartupResult {
  readonly ok: boolean;
  readonly runtime?: ServerRuntime;
  readonly failure?: ServerFailure;
  /** 各相位耗时（ms）。 */ readonly phaseMillis: Readonly<Partial<Record<StartupPhase, number>>>;
  /** 可降级项（如 roundabouts 缺失、插件暂不可达）。 */ readonly degradations: readonly string[];
}

/** 服务运行状态快照（/api/status、日志用）。 @req REQ-UIAPI-133 */
export interface ServerStatusSnapshot {
  readonly phase: StartupPhase;
  readonly pluginConnected: boolean;
  readonly mapReady: boolean;
  readonly tilesReady: boolean;
  readonly activeClients: number;
  readonly activeRoute: boolean;
  readonly uptimeMillis: number;
  readonly degradations: readonly string[];
}

/**
 * 服务运行时（组合根产物）：启动/关闭 + 各编排器句柄。
 * @req REQ-UIAPI-131..134 @stateful（生命周期）@threadsafe（查询只读）
 */
export interface ServerRuntime {
  readonly config: ServerConfig;
  readonly services: ServerServices;
  /** 初始化（幂等；失败返回 ServerStartupResult.failure）。 @stateful @async @errors */
  start(): Promise<ServerStartupResult>;
  /** 优雅关闭（停止监听/WS/插件轮询/语音）。 @stateful @async @errors */
  stop(): Promise<void>;
  /** 当前状态快照。 @pure @threadsafe */
  status(): ServerStatusSnapshot;
}

/** 服务组合（每个字段一个可替换实现面）。 @req REQ-UIAPI-131 @stateful */
export interface ServerServices {
  readonly platform: ServerPlatform;
  readonly plugin: PluginBridge;
  readonly telemetry: TelemetryIngest;
  readonly mapRuntime: MapRuntime;
  readonly routes: RouteOrchestrator;
  readonly suggestions: SuggestionOrchestrator;
  readonly voice: VoiceDirector;
  readonly dashboard: DashboardService;
  readonly controls: ControlsService;
  readonly persistence: PersistenceService;
  readonly settings: SettingsService;
}

/** 服务端平台能力视图（组合 platform.ts 的 provider；不新增能力）。 @req REQ-PLAT-001 @stateful */
export interface ServerPlatform {
  readonly host: Host;
  readonly paths: PlatformPaths;
  readonly layout: UserDataLayout;
  readonly fs: FileSystemPort;
  readonly clock: Clock;
  readonly logger: Logger;
  readonly processRunner: ProcessRunner;
  readonly gameLocator: GameLocator;
  readonly voiceSelector: VoiceSelector;
  readonly piper: PiperEngine;
}

// ============================================================================
// 2. 插件桥（server <-> 游戏内 Co-Driver 插件）
// ============================================================================

/** 插件连接状态。 @req REQ-PLUG-001 @req REQ-TEL-001 */
export enum PluginConnectionState {
  DISCONNECTED = 0,
  CONNECTING = 1,
  CONNECTED = 2,
  RECONNECTING = 3,
}

/** 插件桥配置。 @req REQ-TEL-001/007 @req REQ-PLUG-001 */
export interface PluginBridgeConfig {
  readonly url: string;
  /** 断线重连间隔（ms）。 @units milliseconds */ readonly reconnectIntervalMillis: number;
  /** 按键盘策略（plugin.ts PressPolicy）。 */ readonly pressPolicy: PressPolicy;
}

/**
 * 插件桥：连接、收帧、解码、分发遥测/事件；下发按键/语音/动作。
 * @req REQ-TEL-001..009 @req REQ-PLUG-001..010 @stateful @async
 */
export interface PluginBridge {
  readonly state: PluginConnectionState;
  /** 建立连接并开始接收帧（失败不抛错，进入重连）。 @stateful @async @errors */
  connect(): Promise<void>;
  /** 断开并停止重连。 @stateful */
  disconnect(): void;
  /** 注册帧监听（按解码顺序回调）。 @stateful 返回取消订阅。 */
  onFrame(listener: (frame: PluginFrame) => void): () => void;
  /** 注册插件状态/错误事件。 @stateful */
  onStatus(listener: (status: PluginRuntimeStatus) => void): () => void;
  /** 发送按键输入（经 plugin.ts frame codec）。 @stateful @errors @req REQ-TEL-080..085 */
  press(command: InboundPressCommand): Promise<void>;
  /** 当前插件状态快照。 @pure @threadsafe */
  pluginState(): PluginState | undefined;
}

/** server 侧收到的插件帧（解码后）。 @req REQ-TEL-002/003 @json 线上为插件 WS JSON 文本 */
export interface PluginFrame {
  readonly receivedAt: WallClockTime;
  /** 原始文本（调试/指标；@stateful 解析前）。 */ readonly raw: string;
  /** 解码结果（成功含 tel/事件；失败含错误）。 */ readonly decoded: ClientFrameDecodeResult;
}

// ============================================================================
// 3. 遥测 ingest（插件帧 -> 派生状态 -> 10Hz 仪表盘快照）
// ============================================================================

import type { PositionMessage } from './web';

/** 遥测管线阶段（固定顺序；见 REQ-TEL-004）。 @req REQ-TEL-004 */
export enum TelemetryStage {
  DECODE = 0,
  VALIDATE = 1,
  DERIVE = 2,
  THROTTLE = 3,
  SNAPSHOT = 4,
  BROADCAST = 5,
}

/** 管线阶段耗时（指标/日志）。 @units milliseconds @req REQ-TEL-004 */
export interface TelemetryPipelineTiming {
  readonly stage: TelemetryStage;
  readonly millis: number;
}

/** 遥测事件（server 内部事件流；WS 由 DashboardService 消费）。 @req REQ-TEL-007/027 */
export type TelemetryEvent =
  | Readonly<{ type: 'frame'; receivedAt: number }>
  | Readonly<{ type: 'stale'; millisSinceFrame: number }>
  | Readonly<{ type: 'reconnected'; droppedFrames: number }>;

/** 派生状态（TEL 相关运行时模型；Web 快照字段见 web.DashboardState）。 @req REQ-TEL-002/027 */
export interface TelemetryDerivedState {
  readonly gameState: Readonly<{
    paused: boolean;
    /** 游戏时钟（ms）。 @units milliseconds */ readonly gameTimeMillis: number;
    /** 速度（m/s）。 @units mps */ readonly speedMps: number;
    readonly gear: number;
  }> | undefined;
  readonly jobState: JobState | undefined;
  readonly map: 'usa' | 'europe';
  readonly themeMode: 'light' | 'dark';
  readonly pluginState: PluginState | undefined;
}

/** 10Hz 快照缓存条目。 @req REQ-TEL-027 */
export interface TelemetrySnapshot {
  /** 快照生成时刻（client clock，ms）。 @units milliseconds */ readonly atMillis: number;
  /** 最近一帧接收时刻。 */ readonly frameReceivedAtMillis: number | undefined;
  readonly derived: TelemetryDerivedState;
  /** 丢帧计数（自上次连接）。 */ readonly droppedFrames: number;
  /** 当前帧率（Hz）。 @units hertz */ readonly rateHz: number;
}

/**
 * 遥测 ingest：唯一 ingest 通道（不使用插件 HTTP /state），负责解码后每帧管线、
 * 派生状态、10Hz snapshot、pos 消息与事件分发。
 * @req REQ-TEL-001..010/027 @stateful @threadsafe
 */
export interface TelemetryIngest {
  /** 每帧入口（由 PluginBridge.onFrame 调用；内部按阶段顺序处理）。 @stateful @mutates @req REQ-TEL-010..022 */
  ingest(frame: PluginFrame): void;
  /** 最近帧（无则 undefined）。 @pure @threadsafe */
  latestFrame(): PluginFrame | undefined;
  /** 当前派生状态。 @pure @threadsafe @req REQ-TEL-055..064 */
  derivedState(): TelemetryDerivedState;
  /** 10Hz 快照（未到采样时刻返回上次结果）。 @stateful @cached @req REQ-TEL-030..039 */
  snapshot(): TelemetrySnapshot | undefined;
  /** 仪表盘 WS state 消息负载（web.DashboardState）。 @stateful @cached @req REQ-TEL-045..049 */
  dashboardState(): DashboardState | undefined;
  /** 仪表盘 WS pos 消息（位置/heading/速度）。 @stateful @cached @req REQ-TEL-045..049 @coords lngLat */
  positionMessage(): PositionMessage | undefined;
  /** 管线耗时采样（最近 N 帧）。 @pure @req REQ-TEL-030..039 */
  pipelineTimings(): readonly TelemetryPipelineTiming[];
  /** 订阅 TEL 事件（stale/reconnected）。 @stateful @req REQ-TEL-070..077 返回取消订阅。 */
  onEvent(listener: (event: TelemetryEvent) => void): () => void;
  /** 插件断线时保留/降级状态。 @stateful @req REQ-TEL-005 */
  markDisconnected(): void;
}

// ============================================================================
// 4. 地图运行期（加载/瓦片/DLC/MapLibre 资产）
// ============================================================================

/** 地图就绪状态。 @req REQ-MAP-022 @req REQ-UIAPI-001 */
export interface MapReadiness {
  readonly graphAndMapDataLoaded: boolean;
  readonly tilesReady: boolean;
  readonly dlcDetected: boolean;
  readonly spriteReady: boolean;
}

/** 地图运行期配置（路径来自 ServerConfig）。 @req REQ-MAP-002 */
export interface MapRuntimeConfig {
  readonly mapDir: Path;
  readonly geojsonPath: Path;
  readonly spritesDir: Path;
}

/**
 * 地图运行期：启动加载 parser JSON/GeoJSON、构建瓦片索引、DLC 守卫/热更新、
 * MapLibre 资产与地图 HTTP API 的 provider 汇总。
 * @req REQ-MAP-022/031/026/029/039/042 @stateful @async
 */
export interface MapRuntime {
  /** 启动加载（失败返回 MapReadiness 全 false + degradations）。 @stateful @async @errors */
  initialize(config: MapRuntimeConfig): Promise<MapReadiness>;
  readonly loader: MapDataLoader;
  readonly tiles: MapTileService;
  readonly dlc: MapDlcRuntime;
  readonly assets: MapAssetService;
  readonly style: MapLibreStyleProvider;
  readonly scale: MapScaleService;
  /** 按地图取投影（ATS/ETS2）。 @pure */
  projection(map: 'usa' | 'europe'): ProjectionService;
  /** 当前完整数据（未加载则 undefined）。 @pure @threadsafe */
  graphAndMapData(): GraphAndMapData | undefined;
  /** 当前可用路网节点（DLC 过滤后）。 @pure */
  usableNodes(): ReadonlySet<bigint>;
  /** DLC 变化后重建瓦片/路由数据并广播 mapdata。 @stateful @async @req REQ-MAP-029/030 */
  applyOwnedDlcs(): Promise<void>;
  /** 订阅地图数据变更（含 tile 重建完成）。 @stateful */
  onMapDataChanged(listener: () => void): () => void;
  /** 地图 HTTP API（/api/meta/cities/search/mapdlc）。 @pure */
  httpApi(): MapHttpApi;
}

// ============================================================================
// 5. 路线编排（请求/任务/进度/偏航/重规划）
// ============================================================================

/** 路线规划错误分类（映射 HTTP 400/404/409/500）。 @req REQ-UIAPI-016..019/028 */
export type RoutePlanErrorKind =
  | 'no-pick'
  | 'no-job'
  | 'no-route'
  | 'planning-failed'
  | 'not-ready'
  | 'internal';

/** 路线请求（POST /api/route）。 @req REQ-UIAPI-016 */
export interface RoutePlanRequest {
  readonly picked: PickedPoint;
  readonly mode: RouteRequestMode;
}

/** 路线规划结果。 @req REQ-UIAPI-016/018/019 */
export interface RoutePlanResult {
  readonly ok: boolean;
  /** 客户端视图（web.RouteViewModel；null=已清空）。 */ readonly route: RouteViewModel | null;
  /** 服务端内部路线（ActiveRoute；供后续 replan/进度）。 */ readonly activeRoute?: ActiveRoute | null;
  readonly error?: RoutePlanErrorKind;
}

/** 偏航/重规划触发原因。 @req REQ-NAV-040 */
export type RouteReplanTrigger =
  | 'off-route'
  | 'job-changed'
  | 'waypoint-added'
  | 'waypoint-removed'
  | 'mode-changed'
  | 'map-data-changed';

/**
 * 路线编排：把 HTTP/WS 命令翻译成 NavigationSession 操作，维护 ActiveRoute 与
 * 客户端 route 视图；处理进度、off-route 与 replan；广播 WS route/progress。
 * @req REQ-NAV-031..042 @req REQ-UIAPI-016..019 @stateful @async
 */
export interface RouteOrchestrator {
  /** 请求到用户选点/收藏的路线。 @stateful @async @errors */
  requestRoute(request: RoutePlanRequest): Promise<RoutePlanResult>;
  /** 请求到当前任务目的地的路线（404=无 job）。 @stateful @async @errors */
  requestJobRoute(): Promise<RoutePlanResult>;
  /** 清空路线（all=true 连任务路线；返回清空后的视图）。 @stateful @async @errors */
  clearRoute(all: boolean): Promise<RoutePlanResult>;
  /** 删除停靠点/路点。 @stateful @async @errors */
  removeStop(id: string): Promise<RoutePlanResult>;
  /** 插入路点（建议接受等）。 @stateful @async @errors @coords lngLat */
  addWaypoint(lngLat: Readonly<[number, number]>, name?: string): Promise<RoutePlanResult>;
  /** 路线模式切换（fastest/shortest/smallRoads）并重规划。 @stateful @async */
  setMode(mode: Mode): Promise<RoutePlanResult>;
  /** 显式重规划（原因用于 WS/日志）。 @stateful @async @errors */
  replan(trigger: RouteReplanTrigger): Promise<RoutePlanResult>;
  /** 当前内部路线。 @pure @threadsafe */
  activeRoute(): ActiveRoute | null;
  /** 当前客户端路线视图（null=无路线）。 @pure @threadsafe */
  routeView(): RouteViewModel | null;
  /** 路线进度（物理米）；未激活返回 null。 @pure @cached */
  progress(): RouteProgress | null;
  /** 行程计划（ETA）；未激活返回 null。 @pure */
  tripPlan(): TripPlan | null;
  /** 交付时刻；无 job/时间返回 null。 @pure */
  deliveryTiming(): DeliveryTiming | null;
  /** 休息计划；无候选返回 null。 @pure */
  restPlan(): RestPlan | null;
  /** 目的地面板/停靠点文本。 @pure */
  destination(): Destination | null;
  /** 订阅路线变更/进度/到达/segmentComplete 事件。 @stateful */
  onRouteEvent(listener: (event: RouteEvent) => void): () => void;
}

/** 路线事件（server 内部；WS 消息由 DashboardService 映射为 web.WsServerMessage）。 @req REQ-NAV-043/054 */
export type RouteEvent =
  | Readonly<{ type: 'route'; route: RouteViewModel | null }>
  | Readonly<{ type: 'progress'; progress: RouteProgress }>
  | Readonly<{ type: 'arrived'; name: string; stop: boolean }>
  | Readonly<{ type: 'notice'; text: string }>;

// ============================================================================
// 6. 建议编排（需求检测/bestStop/接受/忽略/动作提示）
// ============================================================================

/** 建议上下文（检测输入）。 @req REQ-SUG-002/010 */
export interface SuggestionContext {
  readonly derived: TelemetryDerivedState;
  readonly progress: RouteProgress | null;
  readonly deliveryTiming: DeliveryTiming | null;
  readonly restPlan: RestPlan | null;
  readonly settings: AppSettings;
}

/** 建议判定结果（含动作提示）。 @req REQ-SUG-002/203 */
export interface SuggestionDecision {
  /** 命中的需求类别（按 REQ-SUG-002 顺序；空=无需求）。 */ readonly needs: readonly SuggestionKind[];
  /** bestStop 结果（无候选 undefined）。 */ readonly best?: SuggestedStop;
  /** Enter 动作提示（REQ-SUG-007/009；无则 undefined）。 */ readonly prompt?: ActionPrompt;
}

/** Enter 动作提示（进入公司/加油/维修点）。 @req REQ-SUG-007/009 */
export interface ActionPrompt {
  readonly kind: 'enter' | 'refuel' | 'service' | 'engine';
  readonly stop?: SuggestedStop;
  /** 面向用户的提示文本（本地化由 web 层决定）。 */ readonly reason: string;
}

/**
 * 建议编排：需求检测、候选生成（route-aware/off-route）、建议生命周期、
 * action prompt；状态变化时广播 WS suggestion。
 * @req REQ-SUG-001..010/203 @stateful @async
 */
export interface SuggestionOrchestrator {
  /** 重新检测需求（门控/顺序/节流在实现内）。 @stateful @async @req REQ-SUG-030..036 @req REQ-SUG-070..073 @req REQ-SUG-080..086 */
  check(context: SuggestionContext): Promise<SuggestionDecision>;
  /** 生成 bestStop（fuel/rest/service）。 @stateful @async @errors @req REQ-SUG-011..018 @req REQ-SUG-050..054 */
  bestStop(kind: SuggestionKind): Promise<SuggestedStop | undefined>;
  /** 当前建议（已 accept/dismiss 则 undefined）。 @pure @req REQ-SUG-020..025 */
  current(): Suggestion | undefined;
  /** 接受建议（副作用：加入 waypoint + replan + 广播）。 @stateful @async @errors @req REQ-SUG-060..064 */
  accept(): Promise<void>;
  /** 忽略建议（同 kind 在节流窗口内不再建议）。 @stateful @req REQ-SUG-020..025 */
  dismiss(): void;
  /** 当前 action prompt。 @pure @req REQ-SUG-040..044 */
  prompt(): ActionPrompt | undefined;
  /** 订阅建议/提示变更。 @stateful @req REQ-SUG-020..025 */
  onSuggestion(listener: (decision: SuggestionDecision) => void): () => void;
  /** 清空生命周期状态（路线清空/地图重载）。 @stateful @req REQ-SUG-090..095 */
  reset(): void;
}

// ============================================================================
// 7. 语音导演（spoken 短语选择/时机/输出 sink）
// ============================================================================

import type { SearchResult } from './navigation';

/** 语音动作类别（决定优先/打断策略）。 @req REQ-NAV-038 @req REQ-UIAPI-009 */
export enum VoiceCueKind {
  TURN = 0,
  DISTANCE = 1,
  LANE = 2,
  ARRIVED = 3,
  SUGGESTION = 4,
  NOTICE = 5,
}

/** 一条待播报语音。 @req REQ-NAV-038 */
export interface VoiceUtterance {
  readonly kind: VoiceCueKind;
  readonly text: string;
  /** 打断当前播报。 */ readonly urgent: boolean;
  /** 语音引擎偏好（null=用当前 settings）。 */ readonly voice?: string | null;
}

/** 语音输出 sink（PC TTS 或设备/插件播报；实现见 platform.ts/plugin.ts）。 @req REQ-PLAT-050 @stateful */
export interface VoiceOutputSink {
  /** @stateful @async @errors 引擎不可用时静默降级并记录。 */
  speak(utterance: VoiceUtterance): Promise<void>;
  /** 立即停止当前播报。 @stateful */
  stop(): void;
  /** 可用语音列表（/api/voices）。 @pure @async */
  voices(): Promise<readonly string[]>;
}

/**
 * 语音导演：按导航进度/建议/通知选择短语与时机，交给输出 sink；
 * 维护播报去重/间隔状态（与 NavigationSession 的语音语义一致）。
 * @req REQ-NAV-037/038/039 @req REQ-UIAPI-009 @stateful
 */
export interface VoiceDirector {
  /** 处理进度帧（时机判断/去重；返回实际播报的动作，空=未播报）。 @stateful */
  onProgress(progress: RouteProgress, settings: AppSettings): readonly VoiceUtterance[];
  /** 主动播报（通知/测试/建议）。 @stateful @async */
  say(utterance: VoiceUtterance): Promise<void>;
  /** /api/voice/test：临时朗读（不广播/不持久化）。 @stateful @async @req REQ-UIAPI-009 */
  testVoice(text: string): Promise<void>;
  /** /api/voices。 @pure @async */
  voices(): Promise<readonly string[]>;
  /** 路线切换/清空时重置去重状态。 @stateful */
  reset(): void;
  /** 语音开关（settings.voice.output/guidance/stops）。 @stateful */
  setSettings(settings: AppSettings['voice']): void;
}

// ============================================================================
// 8. 仪表盘 HTTP API（REQ-UIAPI-001..030）
// ============================================================================

/** HTTP 响应包装（状态码语义见 REQ-UIAPI §5.1）。 @req REQ-UIAPI-131/141 */
export interface HttpApiResult<T> {
  readonly status: number;
  readonly body: T | Readonly<{ error: string }>;
}

/**
 * 仪表盘 HTTP API（服务端视图；与 web.DashboardHttpClient 21 个方法一一对应）。
 * 每个方法必须按其 @req 的 UIAPI 条目实现状态码/字段/输入校验。
 * @req REQ-UIAPI-001..030 @stateful @async
 */
export interface DashboardHttpApi {
  /** GET /api/meta（地图范围/常量）。 @req REQ-UIAPI-001 @async @stateful */
  getMeta(): Promise<HttpApiResult<MapMeta>>;
  /** GET /api/connect（连接页信息）。 @req REQ-UIAPI-002 @async @stateful */
  getConnectInfo(): Promise<HttpApiResult<ConnectInfo>>;
  /** GET /api/qr.svg（配对二维码）。 @req REQ-UIAPI-003 @async @stateful */
  getQrSvg(): Promise<HttpApiResult<string>>;
  /** GET /api/cities（城市标签；未拥有州过滤）。 @req REQ-UIAPI-004 @async @stateful */
  getCities(): Promise<HttpApiResult<readonly CityLabel[]>>;
  /** GET /api/settings（demo 模式）。 @req REQ-UIAPI-005 @async @stateful */
  getSettings(): Promise<HttpApiResult<AppSettings>>;
  /** PUT /api/settings（mergeDeep + 持久化 + 广播）。 @req REQ-UIAPI-006 @async @stateful */
  putSettings(patch: SettingsPatch): Promise<HttpApiResult<AppSettings>>;
  /** GET /api/mapdlc。 @req REQ-UIAPI-007 @async @stateful */
  getMapDlc(): Promise<HttpApiResult<MapDlcInfo>>;
  /** GET /api/voices。 @req REQ-UIAPI-008 @async @stateful */
  getVoices(): Promise<HttpApiResult<readonly string[]>>;
  /** POST /api/voice/test。 @req REQ-UIAPI-009 @async @stateful */
  testVoice(): Promise<HttpApiResult<JsonObject>>;
  /** GET /api/favourites。 @req REQ-UIAPI-010 @async @stateful */
  getFavourites(): Promise<HttpApiResult<readonly Favourite[]>>;
  /** POST /api/favourites。 @req REQ-UIAPI-011 @coords lngLat @async @stateful */
  createFavourite(name: string, lngLat: Readonly<[number, number]>): Promise<HttpApiResult<readonly Favourite[]>>;
  /** DELETE /api/favourites/:id。 @req REQ-UIAPI-012 @async @stateful */
  deleteFavourite(id: string): Promise<HttpApiResult<readonly Favourite[]>>;
  /** GET /api/search?q=。 @req REQ-UIAPI-013 @async @stateful */
  search(query: string): Promise<HttpApiResult<readonly SearchResult[]>>;
  /** PUT /api/job/earliest。 @req REQ-UIAPI-014 @units gameMinutes @async @stateful */
  putJobEarliest(earliest: number | null): Promise<HttpApiResult<JsonObject>>;
  /** GET /api/route。 @req REQ-UIAPI-015 @async @stateful */
  getRoute(): Promise<HttpApiResult<RouteViewModel | null>>;
  /** POST /api/route。 @req REQ-UIAPI-016 @async @stateful */
  createRoute(picked: PickedPoint, mode: RouteRequestMode): Promise<HttpApiResult<RouteViewModel | null>>;
  /** DELETE /api/route（可带 all）。 @req REQ-UIAPI-017 @async @stateful */
  clearRoute(all: boolean): Promise<HttpApiResult<RouteViewModel | null>>;
  /** DELETE /api/route/stop/:id。 @req REQ-UIAPI-018 @async @stateful */
  removeRouteStop(id: string): Promise<HttpApiResult<RouteViewModel | null>>;
  /** POST /api/route/job。 @req REQ-UIAPI-019 @async @stateful */
  requestJobRoute(): Promise<HttpApiResult<RouteViewModel | null>>;
  /** POST /api/suggestion/accept。 @req REQ-UIAPI-020 @async @stateful */
  acceptSuggestion(): Promise<HttpApiResult<JsonObject>>;
  /** POST /api/suggestion/dismiss。 @req REQ-UIAPI-021 @async @stateful */
  dismissSuggestion(): Promise<HttpApiResult<JsonObject>>;
  /** POST /api/suggest。 @req REQ-UIAPI-022 @async @stateful */
  suggestStop(kind: SuggestionKind): Promise<HttpApiResult<SuggestedStop>>;
  /** GET /sprites.json。 @req REQ-UIAPI-024 @async @stateful */
  getSprites(): Promise<HttpApiResult<Readonly<Record<string, SpriteSize>>>>;
}

/** WebSocket 连接句柄。 @req REQ-UIAPI-101 @stateful */
export interface DashboardWsClient {
  readonly id: string;
  /** 连接来源（IP/UA，用于日志/限制）。 */ readonly remote: string;
  /** 发送一条消息（帧编码由实现负责）。 @stateful @errors */
  send(message: WsServerMessage): void;
  /** 关闭连接。 @stateful */
  close(): void;
}

/**
 * 仪表盘 WS hub：hello/state(10Hz)/pos/route/suggestion/settings/voices/arrived/
 * notice/mapdata/say/refuel 的广播与客户端消息（press/action）分发。
 * @req REQ-UIAPI-101..120 @stateful @async
 */
export interface DashboardWsHub {
  /** 新连接：发送 hello（当前状态快照）。 @stateful @async */
  register(client: DashboardWsClient): Promise<void>;
  /** 客户端消息（press/action/hello 响应）。 @stateful @mutates */
  onClientMessage(clientId: string, message: WsClientMessage): void;
  /** 广播给全部客户端。 @stateful */
  broadcast(message: WsServerMessage): void;
  /** 单播。 @stateful */
  send(clientId: string, message: WsServerMessage): void;
  /** 当前连接数。 @pure @units count */
  clientCount(): number;
  /** 关闭全部连接。 @stateful */
  closeAll(): void;
}

/** 静态资源/瓦片服务契约（GET /、/connect、/maplibre/*、/sprites*、/tiles/*）。 @req REQ-UIAPI-023/024/025 @stateful */
export interface DashboardStaticService {
  /** @error 404/403 由实现以 HttpApiResult 表达。 @stateful */
  get(pathname: string): Promise<HttpApiResult<JsonValue | Uint8Array>>;
}

/** 仪表盘服务聚合（HTTP/WS/静态资源）。 @req REQ-UIAPI-001..030/101..120 @stateful */
export interface DashboardService {
  readonly http: DashboardHttpApi;
  readonly ws: DashboardWsHub;
  readonly static: DashboardStaticService;
  /** 启动 10Hz 快照广播（幂等）。 @stateful */
  startBroadcast(): void;
  /** 停止广播。 @stateful */
  stopBroadcast(): void;
}

// ============================================================================
// 9. 输入控制（enter/refuel/engine 状态机 + 插件按键）
// ============================================================================

/** 可执行的控制动作（来自仪表盘/键盘/建议提示）。 @req REQ-SUG-010/012 @req REQ-PLUG-040 */
export type ControlAction =
  | 'enter'
  | 'refuel'
  | 'engine-on'
  | 'engine-off'
  | 'accept-suggestion'
  | 'dismiss-suggestion';

/** 控制动作结果（状态机拒绝时 ok=false）。 @req REQ-SUG-012 */
export interface ControlActionResult {
  readonly ok: boolean;
  readonly reason?: string;
}

/**
 * 输入控制：把控制动作翻译成插件按键/输入，维护 enter/refuel/engine 的
 * 状态机与节流；向仪表盘广播状态变化。
 * @req REQ-SUG-010/012 @req REQ-PLUG-040/041 @stateful @async
 */
export interface ControlsService {
  /** 执行动作（校验状态机后可重试/忽略）。 @stateful @async @errors */
  perform(action: ControlAction): Promise<ControlActionResult>;
  /** 当前是否可 enter。 @pure */
  canEnter(): boolean;
  /** 当前是否可 refuel。 @pure */
  canRefuel(): boolean;
  /** 引擎状态。 @pure */
  engineState(): 'on' | 'off' | 'unknown';
  /** 订阅状态变化（广播 WS refuel/notice）。 @stateful */
  onStateChanged(listener: () => void): () => void;
}

// ============================================================================
// 10. 持久化与服务设置
// ============================================================================

/** 持久化文件访问（settings/favourites/job-windows；原子写）。 @req REQ-UIAPI-121..125 @stateful */
export interface PersistenceService {
  /** 读取 JSON；缺失/损坏返回 fallback 并记录降级。 @stateful @errors */
  readJson<T>(fileName: string, fallback: T): T;
  /** 原子写入 JSON（临时文件 + rename）。 @stateful @async @errors */
  writeJson(fileName: string, value: unknown): Promise<void>;
  /** settings.json。 @stateful @async @errors */
  loadSettings(): Promise<AppSettings>;
  /** @stateful @async @errors */
  saveSettings(settings: AppSettings): Promise<void>;
  /** favourites.json。 @stateful @async @errors */
  loadFavourites(): Promise<readonly Favourite[]>;
  /** @stateful @async @errors */
  saveFavourites(favourites: readonly Favourite[]): Promise<void>;
}

/** 设置服务（默认值/合并/持久化/广播）。 @req REQ-UIAPI-005/006/121 @stateful */
export interface SettingsService {
  /** 默认 settings（REQ-UIAPI-006 默认值表）。 @pure */
  defaults(): AppSettings;
  /** 当前 settings（内存）。 @pure */
  current(): AppSettings;
  /** mergeDeep 补丁 + 持久化 + 广播 settings。 @stateful @async @errors */
  patch(patch: SettingsPatch): Promise<AppSettings>;
  /** 订阅设置变更。 @stateful */
  onChange(listener: (settings: AppSettings) => void): () => void;
}

// ============================================================================
// 11. 运行时错误/指标与组合根
// ============================================================================

/** 服务端错误分类（日志/HTTP 500/启动失败共用）。 @req REQ-UIAPI-135..141 */
export type ServerErrorKind =
  | 'plugin-disconnected'
  | 'map-not-ready'
  | 'route-planning-failed'
  | 'suggestion-unavailable'
  | 'voice-unavailable'
  | 'persistence-failed'
  | 'internal';

/** 服务端错误。 @req REQ-UIAPI-141 */
export interface ServerError {
  readonly kind: ServerErrorKind;
  readonly message: string;
  readonly cause?: unknown;
}

/** 指标 sink（计数/直方图；实现可为插件 metrics 或 no-op）。 @req REQ-NFR-003 @stateful */
export interface ServerMetricsSink {
  /** 计数 +1。 @stateful */
  increment(name: string): void;
  /** 观测一个数值。 @stateful @units metricValue */
  observe(name: string, value: number): void;
}

/**
 * 组合根：按依赖注入创建 ServerRuntime（唯一 new 失败点；不抛未捕获异常）。
 * @req REQ-UIAPI-131 @async @errors
 */
export interface ServerFactory {
  /** @pure @async 创建 runtime（未 start）。 */
  create(config: ServerConfig, deps: ServerDependencies): Promise<ServerRuntime>;
}

/** 服务端域聚合（P4 依赖注入入口；字段均为现有域接口的组合）。 @req REQ-UIAPI-131 */
export interface ServerDomain {
  readonly factory: ServerFactory;
  readonly map: MapDomain;
  readonly navigation: NavigationDomain;
  readonly pluginBridge: PluginBridge;
  readonly dashboard: DashboardService;
  readonly routes: RouteOrchestrator;
  readonly suggestions: SuggestionOrchestrator;
  readonly voice: VoiceDirector;
  readonly controls: ControlsService;
  readonly telemetry: TelemetryIngest;
  readonly mapRuntime: MapRuntime;
  readonly persistence: PersistenceService;
  readonly settings: SettingsService;
}
