/**
 * 05-interfaces/navigation.ts — 导航域接口定义（P2-W2c 草案）
 *
 * 目的
 * ----
 * 用语言中立的 TypeScript 声明表达 ATS Co-Driver「导航域」全部可观察功能面，
 * 作为 P2 TS 重实现与 P3/P4 Go 实现的唯一接口契约。Go 侧接口必须能由本文件
 * 机械翻译（一一对应，见 INTERFACE-MAP-NAV.md 的翻译表）。
 *
 * 覆盖
 * ----
 * - REQ-NAV-001..055（全部导航需求）
 * - REQ-MAP-022/023/024/025/026/027/046/047/048/049/050（导航消费的地图数据、
 *   尺度、投影、DLC 过滤面；瓦片/HTTP 静态资源不属导航域，见 INTERFACE-MAP-MAP 规划）
 *
 * 类型权威与去重（ADR-008/ADR-009）
 * --------------------------------
 * - 基础类型（单位/坐标别名/NodeUid/JsonValue/Bytes/MapDataKey/MapKind）：权威 = libs.ts；
 *   本文件 §0 只 import + re-export（task-36 去重，禁止再声明副本）。
 * - map/parser JSON 数据 schema（Node/Road/Prefab/City/... 27 个类型）：权威 = map-data.ts
 *   （ADR-009）；本文件已 import + re-export，不再重复声明。
 * - graph 产物/roundabouts schema 与导航模型 NavigationRoute：本文件权威（map-data 不含
 *   graph 产物 schema；导航 NavigationRoute 与 map-data 的 parser NavigationRoute 数据不同义，已改名）。
 * - 导航/路由模型（NavigationRoute/RouteStep/Maneuver/RouteKey/GraphData 等）：本文件权威；
 *   其它域（generator/web/map）应 import/re-export，不得重复声明（INTERFACE-INDEX §3）。
 *
 * 约定（所有接口/方法均按此标注）
 * --------------------------------
 * - @req <REQ ID>            该方法/类型对应的需求条目
 * - @units <unit>           数值单位：gameMeters（游戏米）、physicalMeters（物理米）、
 *                           mapMeters（投影后地图米）、miles、gameMinutes、realSeconds、
 *                           degrees、radians、unitHeading（0..1）、mps（m/s）
 * - @coords <space>         坐标系：ats（游戏 X/Z 平面，单位 game unit）、ets2、lngLat
 *                           （WGS84 [lng,lat]，度）、lcc（Lambert 等角圆锥投影坐标）
 * - @pure                   纯函数：同输入同输出，无副作用，可并发
 * - @stateful               有状态：内部可变状态，调用顺序影响结果
 * - @mutates                会修改参数或内部集合（与 @stateful 同时出现时才允许）
 * - @async                  异步（Go 侧返回 (T, error) 且接受 context.Context）
 * - @threadsafe             Go 侧可并发调用（否则调用方串行化）
 * - @cached                 结果有缓存（Go 实现必须保持相同可观察语义）
 * - @errors                 显式错误条件；其余按「非法输入=error，未找到=零值/近似」约定
 *
 * 类型映射（Go）
 * -------------
 * - bigint（NodeUid）        → uint64；JSON/WS 线上为小写十六进制字符串
 * - ReadonlyMap<K,V>         → map[K]V（对外只读：实现不修改已发布集合）
 * - ReadonlySet<T>           → map[T]struct{}
 * - readonly T[]             → []T（调用方约定不修改）
 * - string 字面量联合类型     → type X string + 常量
 * - numeric enum             → int 常量（值即线上值）
 * - Promise<T>               → (T, error)
 * - 不可变 struct             → struct（value 语义）；接口 → interface
 * - undefined                → 零值/指针；区分「无」与「零值」处标注 optional
 *
 * 不做的事情
 * ----------
 * - 不声明 HTTP/WS 传输框架（REQ-UIAPI）；仅声明导航消息负载类型。
 * - 不声明 Web UI 渲染（REQ-WEB）；仅声明 junction 阈值与导航数据。
 * - 不声明语音引擎（REQ-PLAT）；仅声明短语生成与输出 sink。
 * - 不引入 Node/浏览器专有类型。
 */

// ============================================================================
// 0. 基础类型（权威声明在 libs.ts；本文件只 import + re-export，禁止重复声明）
//    依据 ADR-008（libs.ts 基础类型权威）与 ADR-009（map-data.ts 为 map schema 权威）。
//    Go 侧：libs 包 <- mapdata 包 <- navigation 包（单向）。
// ============================================================================

import type {
  BearingDegrees, Degrees, GameMeters, GameMiles, GameMinutes, GamePosition3,
  GameXZ, LngLat, MapKind, MapMeters, MappedDataForKeys, NodeUid,
  PhysicalMeters, Radians, RealSeconds, SpeedMps, UnitHeading, XZ,
} from './libs';

export type {
  BearingDegrees, Degrees, GameMeters, GameMiles, GameMinutes, GamePosition3,
  GameXZ, LngLat, MapKind, MapMeters, MappedDataForKeys, NodeUid,
  PhysicalMeters, Radians, RealSeconds, SpeedMps, UnitHeading, XZ,
} from './libs';

// C2 收口：Units/RestPlanType 与 protocol 定义逐字相同（wire 别名），本文件 re-export。
import type { RestPlanType, Units } from './protocol';
export type { RestPlanType, Units } from './protocol';



/** @mapbox/polyline 编码的经纬度折线（精度 5）。 @coords lngLat */
export type EncodedPolyline = string;
/** 路线键：startNodeUid-endNodeUid-direction-mode-map（5 段十六进制/字面量）。 */
export type RouteKey = string;
/** 目的地/停靠点 id（服务端生成的短字符串）。 */
export type StopId = string;
// ============================================================================
// 1. 线上枚举与字面量（值即外部契约；Go 用 const 数值/字符串常量）
// ============================================================================

/** 路线策略模式（RouteKey 第 4 段）。 @req REQ-NAV-002 */
export type Mode = 'fastest' | 'shortest' | 'smallRoads';
/** 行驶方向（RouteKey 第 3 段）。 @req REQ-NAV-001 */
export type Direction = 'forward' | 'backward';
/** 游戏/地图种类。 @req REQ-NAV-011 @req REQ-MAP-050 */
/** MapKind 的权威声明在 libs.ts（见 §0 re-export）。 @req REQ-NAV-011 @req REQ-MAP-050 */
/** 单位设置（语音/距离显示）；权威声明见 protocol.ts（同义 wire 别名，本文件 re-export）。 @req REQ-NAV-037 */

/** POI 搜索类别。 @req REQ-NAV-028 */
export enum PoiType {
  COMPANY = 0,
  FUEL = 1,
  REST = 2,
  SERVICE = 3,
  DEALER = 4,
  RECRUITING = 5,
}

/** 搜索范围。 @req REQ-NAV-026 */
export enum ScopeType {
  NEARBY = 0,
  ROUTE = 1,
}

/**
 * maneuver 方向编码（线上为数字；WS steps.direction 为字符串形式的数字）。
 * @req REQ-NAV-020 @req REQ-NAV-025 @req REQ-NAV-052
 */
export enum BranchType {
  THROUGH = 0,
  SLIGHT_LEFT = 1,
  LEFT = 2,
  SHARP_LEFT = 3,
  U_TURN_LEFT = 4,
  SLIGHT_RIGHT = 11,
  RIGHT = 12,
  SHARP_RIGHT = 13,
  U_TURN_RIGHT = 14,
  ROUND_BR = 21,
  ROUND_R = 22,
  ROUND_TR = 23,
  ROUND_T = 24,
  ROUND_TL = 25,
  ROUND_L = 26,
  ROUND_BL = 27,
  ROUND_B = 28,
  ROUND_EXIT = 29,
  MERGE = -1,
  DEPART = -2,
  ARRIVE = -3,
  FERRY = -4,
}

/** 环岛分支子集（21..28；不含 ROUND_EXIT=29）。 @req REQ-NAV-052 */
export type RoundaboutBranchType =
  | BranchType.ROUND_BR | BranchType.ROUND_R | BranchType.ROUND_TR
  | BranchType.ROUND_T | BranchType.ROUND_TL | BranchType.ROUND_L
  | BranchType.ROUND_BL | BranchType.ROUND_B;
/** 非环岛分支。 @req REQ-NAV-052 */
export type NonRoundaboutBranchType = Exclude<BranchType, RoundaboutBranchType>;
/** 非起终点分支（不含 DEPART/ARRIVE）。 @req REQ-NAV-052 */
export type NonTerminalBranchType = Exclude<BranchType, BranchType.DEPART | BranchType.ARRIVE>;




// ============================================================================
// 2. 契约常量（值即需求；Go 侧为 const；@req 见各行）
// ============================================================================

/** 物理米→游戏米（世界压缩比）。 @req REQ-MAP-048 @req REQ-NAV-032 */
export declare const MAP_SCALE: 20;
/** 车道宽（SB: "game metres"；用于 roadWidthMapM）。 @req REQ-MAP-047 */
export declare const LANE_M: 4.5;
/** 游戏时钟基准（UTC-7，太平洋时间）。 @req REQ-NAV-034 */
export declare const BASE_TZ_MIN: -420;
/** 地图米/游戏单位（启动时投影实测 ≈19.75531804889954）。 @req REQ-MAP-046 */
export declare const MAP_M_PER_GAME_M: number;
/** 偏航判定半径（物理米）。 @req REQ-NAV-040 */
export declare const OFF_ROUTE_M: 40;
/** 偏航持续多久触发重规划（ms）。 @req REQ-NAV-040 */
export declare const REROUTE_AFTER_MS: 4000;
/** 两次自动重规划最小间隔（ms）。 @req REQ-NAV-040 */
export declare const REROUTE_COOLDOWN_MS: 15000;
/** 到达判定剩余距离（物理米）。 @req REQ-NAV-039 */
export declare const ARRIVAL_RADIUS_M: 40;
/** 过站判定距离（物理米）。 @req REQ-NAV-039 */
export declare const STOP_PASS_RADIUS_M: 80;
/** 到达需保持的时间（ms）。 @req REQ-NAV-039 */
export declare const ARRIVAL_SETTLE_MS: 8000;
/** 无遥测判绑定时效（ms）。 @req REQ-NAV-053 */
export declare const STALE_BINDING_TIMEOUT_MS: 10000;
/** 配对码有效期（ms）。 @req REQ-NAV-053 */
export declare const PAIRING_CODE_TTL_MS: 600000;
/** scoreLine 距离衰减（米）。 @req REQ-NAV-012 */
export declare const SCORE_LINE_DECAY_M: 20;
/** 路线缓存 TTL（ms）。 @req REQ-NAV-003 */
export declare const ROUTE_CACHE_TTL_MS: 600000;
/** 路线缓存容量（LRU）。 @req REQ-NAV-003 */
export declare const ROUTE_CACHE_LRU_SIZE: 1000;
/** 交叉口视图默认提前量（秒）。 @req REQ-NAV-041 */
export declare const JUNCTION_DEFAULT_LEAD_SEC: 15;
/** 交叉口视图 busy 系数。 @req REQ-NAV-041 */
export declare const JUNCTION_BUSY_LEAD_FACTOR: 1.4;
/** 交叉口视图低速地板（m/s）。 @req REQ-NAV-041 */
export declare const JUNCTION_SPEED_FLOOR_MPS: 4;
/** 交叉口视图近距强制阈值（物理米）。 @req REQ-NAV-041 */
export declare const JUNCTION_NEAR_M: 80;
/** 车道条显示阈值（物理米）。 @req REQ-NAV-041 */
export declare const JUNCTION_LANES_DISTANCE_M: 1500;
/** 震动阈值（秒/速度）。 @req REQ-NAV-041 */
export declare const JUNCTION_VIBRATE_SEC: 7;
export declare const JUNCTION_VIBRATE_SPEED_MPS: 3;
/** 语音默认早呼距离（物理米）。 @req REQ-NAV-038 */
export declare const VOICE_DEFAULT_EARLY_M: 2000;
/** 高速判定速度阈值（m/s）。 @req REQ-NAV-038 */
export declare const VOICE_HIGHWAY_SPEED_MPS: 18;
/** 语音高速最终提醒：max(120, speed×6) 物理米。 @req REQ-NAV-038 */
export declare const VOICE_FINAL_HIGHWAY_MIN_M: 120;
export declare const VOICE_FINAL_HIGHWAY_SPEED_SEC: 6;
/** 语音城镇最终提醒：max(50, speed×8) 物理米。 @req REQ-NAV-038 */
export declare const VOICE_FINAL_TOWN_MIN_M: 50;
export declare const VOICE_FINAL_TOWN_SPEED_SEC: 8;
/** 语音两段式（then）阈值：step.distance < 300 米。 @req REQ-NAV-038 */
export declare const VOICE_CHAINED_DISTANCE_M: 300;
/** 语音早呼与最终提醒的最小间隔（ms）。 @req REQ-NAV-038 */
export declare const VOICE_MIN_EARLY_GAP_MS: 5000;
/** ETA 校准边界与平滑系数。 @req REQ-NAV-033 */
export declare const ETA_CAL_RATIO_MIN: 0.4;
export declare const ETA_CAL_RATIO_MAX: 2.5;
export declare const ETA_CAL_SMOOTH_PREV: 0.9;
export declare const ETA_CAL_SMOOTH_NEW: 0.1;
export declare const ETA_CAL_MIN_OURS_GAME_MIN: 5;
/** 城市时间倍率（交通灯/停车标志等待→游戏分钟）。 @req REQ-NAV-033 */
export declare const CITY_TIME_SCALE: 3;
/** ETA 默认停留/等待参数（游戏分钟/真实秒）。 @req REQ-NAV-033 */
export declare const ETA_DEFAULTS: EtaDefaults;
/** 休息计划默认参数。 @req REQ-NAV-036 */
export declare const REST_DEFAULTS: RestDefaults;
/** 交付窗口默认长度（小时；0=不猜）。 @req REQ-NAV-035 */
export declare const DELIVERY_WINDOW_HOURS: 5;
/** graph duration 默认速度（mph，渡轮/兜底）。 @req REQ-MAP-017 */
export declare const GRAPH_DEFAULT_SPEED_MPH: 30;
/** mph→m/s 换算。 @req REQ-MAP-017 */
export declare const MPH_TO_MPS: 0.44704;
/** 球面距离半径（haversine，米）。 @req REQ-MAP-049 */
export declare const EARTH_RADIUS_M: 6371000;
/** 度→米（LCC 球半径 π/180）。 @req REQ-MAP-050 */
export declare const LENGTH_OF_DEGREE: number;

/**
 * ETA 默认参数（settings.eta 默认值；全部是契约默认值，可被用户设置覆盖）。
 * @req REQ-NAV-033
 */
export interface EtaDefaults {
  /** 加油停留（游戏分钟）。 */ readonly fuelStopMin: GameMinutes;
  /** 维修停留（游戏分钟）。 */ readonly serviceStopMin: GameMinutes;
  /** 自选点停留（游戏分钟）。 */ readonly pointStopMin: GameMinutes;
  /** 交通灯等待（真实秒）。 */ readonly lightWaitSec: RealSeconds;
  /** 停车标志等待（真实秒）。 */ readonly stopSignWaitSec: RealSeconds;
}

/**
 * 休息计划默认参数（settings.rest 默认值）。
 * @req REQ-NAV-036
 */
export interface RestDefaults {
  readonly enabled: boolean;
  /** 提前提醒分钟。 */ readonly thresholdMin: GameMinutes;
  readonly prefer: 'any' | 'withFuel';
  readonly planOnRoute: boolean;
  readonly useSpareTime: boolean;
  /** 一次休息时长（游戏分钟）。 */ readonly durationMin: GameMinutes;
}

// ============================================================================
// 3. 几何/投影/尺度接口（@req REQ-NAV-011/012/016；REQ-MAP-046/048/049/050）
// ============================================================================

/**
 * LCC（Lambert 等角圆锥）投影参数（来自 def/climate.sii）。
 * @req REQ-MAP-050
 */
export interface LccProjectionParams {
  readonly projection: 'lambert_conic';
  /** 标准纬线 1（度）。 */ readonly standardParallel1: Degrees;
  /** 标准纬线 2（度）。 */ readonly standardParallel2: Degrees;
  /** 原点纬度（度）。 */ readonly originLat: Degrees;
  /** 中央经线（度）。 */ readonly originLon: Degrees;
  /** mapFactor [yFactor, xFactor]（ATS/ETS2 各自的 def 值）。 */
  readonly mapFactor: readonly [number, number];
  /** ETS2 专用地图偏移（游戏单位）；ATS 为 [0,0]。 */
  readonly mapOffset: readonly [number, number];
  /** 球半径（米）。 */ readonly earthRadiusM: MapMeters;
  /** 度→米常数（R·π/180）。 */ readonly lengthOfDegree: MapMeters;
}

/**
 * 单地图投影服务（ATS 或 ETS2；两者算法不同但接口一致）。
 * @req REQ-NAV-011 @req REQ-MAP-050 @coords lcc/ats/ets2/lngLat
 */
export interface ProjectionService {
  readonly map: MapKind;
  readonly params: LccProjectionParams;
  /** @pure @coords ats/ets2→lngLat @units gameMeters→degrees */
  toLngLat(p: GameXZ): LngLat;
  /** @pure @coords lngLat→ats/ets2 @units degrees→gameMeters */
  toGameXZ(ll: LngLat): GameXZ;
}

/**
 * REQ-BUG-2 导航侧接口位：格网北→真北的收敛角修正。
 *
 * 游戏 heading 基于 LCC 格网北；MapLibre 使用真北。二者差为子午线收敛角 γ：
 *     γ(deg) = n × (lng − centralMeridian)，n ≈ 0.6304776973154274（ATS LCC 参数）
 *     trueBearing = normalize(gridBearing + γ)
 * 中央经线 -96° 处 γ=0；越西 γ<0（洛杉矶 ≈ −14.0°），越东 γ>0。
 * 该接口必须同时提供“公式法”与“数值法（两次 toLngLat 求方位差）”两条实现路径，
 * 二者在 P5 用真实遥测黄金样本校验（残差 |trueBearing-gridHeading-γ| < 1.5°）。
 *
 * @req REQ-BUG-2 @req REQ-NAV-055 @pure @threadsafe
 */
export interface BearingCorrection {
  /** 收敛角 γ（度）：γ = n·(lng − originLon)；@units degrees @coords lngLat @pure */
  meridianConvergenceDegrees(lngLat: LngLat): Degrees;
  /** 格网方位角→真方位角：normalizeDeg(gridBearing + γ)。 @pure @coords lngLat */
  gridBearingToTrueBearing(gridBearing: BearingDegrees, pos: LngLat): BearingDegrees;
  /** 插件 heading(0..1)→格网方位角（度）。 @pure @units degrees */
  unitHeadingToGridBearing(h: UnitHeading): BearingDegrees;
  /** 数值法：对 pos 与 pos+100 格网北两次投影求方位差，用于交叉验证公式法。 @pure @coords ats/ets2 */
  convergenceByProjection(pos: GameXZ, projection: ProjectionService): Degrees;
  /** ATS 的 n 值（= sin(standardParallel1) 等价的 LCC 常数）。 */
  /** LCC 常数 n（无量纲）。 @units dimensionless */ readonly atsN: number;
}

/**
 * 纯几何工具（导航域使用的统一数学函数；Go 为 package 级函数）。
 * @req REQ-NAV-011/012/016 @req REQ-MAP-049
 */
export interface GeoMath {
  /** haversine 球面距离（米）。 @pure @units mapMeters */
  distanceMeters(a: LngLat, b: LngLat): MapMeters;
  /** 游戏平面距离（game unit）。 @pure @coords ats/ets2 @units gameMeters */
  distanceGame(a: GameXZ, b: GameXZ): GameMeters;
  /** 大圆方位角（度，0 北，[-180,180]）。 @pure @coords lngLat */
  bearingDegrees(from: LngLat, to: LngLat): BearingDegrees;
  /** 归一化到 [-π,π)。 @pure @units radians */
  normalizeRadians(r: Radians): Radians;
  /** 度→弧度（带归一化）。 @pure @units degrees */
  toRadians(d: Degrees): Radians;
  /** 弧度→度（[-180,180]）。 @pure @units radians */
  toDegrees(r: Radians): Degrees;
  /** 中点。 @pure @coords ats/ets2 */
  midPoint(a: XZ, b: XZ): XZ;
  /** 包围盒 [minX,minY,maxX,maxY]。 @pure @coords ats/ets2 */
  getExtent(items: readonly XZ[]): readonly [number, number, number, number];
  /** 车辆坐标（游戏 X/Z + 朝向 unitHeading）。 @coords ats/ets2 @pure */
  toPosAndBearing(truck: TruckPose, map: MapKind): { position: LngLat; bearing: BearingDegrees };
  /** 从经纬度+方位角反推游戏坐标与 heading。 @coords lngLat→ats/ets2 @pure */
  fromPosAndBearing(lngLat: LngLat, headingDegrees: Degrees, map: MapKind): TruckPose;
}

/**
 * 尺度换算服务（物理米/游戏米/地图米/游戏英里/游戏分钟）。
 * @req REQ-MAP-046/047/048 @req REQ-NAV-032/037
 */
export interface MapScale {
  /** 地图米/游戏单位（≈19.7553；启动时投影实测）。 @units mapMeters/@units gameMeters */
  /** 地图米/游戏单位。 @units mapMeters per gameUnit */ readonly mapMPerGameM: number;
  /** 物理米→游戏米（×MAP_SCALE）。 @pure @units gameMeters */
  physicalToGame(m: PhysicalMeters): GameMeters;
  /** 游戏米→物理米（÷MAP_SCALE）。 @pure @units physicalMeters */
  gameToPhysical(m: GameMeters): PhysicalMeters;
  /** 游戏米→游戏英里。 @pure @units miles */
  gameMetersToMiles(m: GameMeters): GameMiles;
  /** 物理米→显示游戏英里（物理×20/1609.34）。 @pure @units miles */
  physicalMetersToDisplayMiles(m: PhysicalMeters): GameMiles;
  /** 游戏秒↔真实秒（×/÷MAP_SCALE）。 @pure @units realSeconds */
  realSecondsToGameSeconds(s: RealSeconds): RealSeconds;
}

/**
 * 车辆位姿（导航算法输入）。 @coords ats/ets2
 * @req REQ-NAV-011
 */
export interface TruckPose {
  readonly position: GamePosition3;
  readonly orientation: { readonly heading: UnitHeading };
}

// ============================================================================
// 4. 地图/路网数据契约（导航消费面；生成与装载见 REQ-MAP）
//    所有 bigint 字段在 JSON 中为小写十六进制字符串；读取时转 uint64。
//
// 去重台账（ADR-009）：以下 27 个 map/parser JSON 数据 schema 类型 hives
// 权威声明在 map-data.ts，本文件 import + re-export，不再重复声明：
// ItemType/MapAreaColor/RoadType/LaneSpeedClass/FacilityIcon/DlcGuardValue/Node/
// RoadLook/Road/Prefab/NavCurve/PrefabDescNode/RoadMapPoint/PolygonMapPoint/MapPoint/
// PrefabNavNode/PrefabDescription/CompanyItem/FerryConnection/Ferry/FerryItem/City/
// Country/Sign/SignDescription/Poi。
// 不迁入 map-data（本文件权威）：graph 产物 schema（Neighbor/Neighbors/ServiceArea/
// GraphData）与 roundabouts schema（RoundaboutExit/RoundaboutDesc/RoundaboutData）、
// 导航模型 NavigationRoute（与 map-data 的 parser NavigationRoute 数据不同义，刻意保留本文件声明）。


// ---- map-data.ts 权威数据类型：import + re-export（P2-W2q migration） ----
import { ItemType, MapAreaColor } from './map-data';
import type {
  City, CompanyItem, Country, DlcGuardValue, FacilityIcon, Ferry,
  FerryConnection, FerryItem, LaneSpeedClass, MapPoint, NavCurve, Node, Poi,
  PolygonMapPoint, Prefab, PrefabDescNode, PrefabDescription, PrefabNavNode,
  Road, RoadLook, RoadMapPoint, RoadType, Sign, SignDescription,
} from './map-data';
import type { MapDataKey, MapDataSubset } from './map-data';

export { ItemType, MapAreaColor } from './map-data';
export type {
  City, CompanyItem, Country, DlcGuardValue, FacilityIcon, Ferry,
  FerryConnection, FerryItem, LaneSpeedClass, MapPoint, NavCurve, Node, Poi,
  PolygonMapPoint, Prefab, PrefabDescNode, PrefabDescription, PrefabNavNode,
  Road, RoadLook, RoadMapPoint, RoadType, Sign, SignDescription,
} from './map-data';
export type { MapDataKey } from './map-data';

/**
 * 导航消费的 MapDataKey 子集（= map-data.MapDataKey 的 13 个键）。
 * @req REQ-MAP-021 @req REQ-MAP-023
 */
export type NavigationMapDataKey = Extract<
  MapDataKey,
  | 'nodes' | 'roads' | 'roadLooks' | 'prefabs' | 'prefabDescriptions'
  | 'companies' | 'companyDefs' | 'ferries' | 'cities' | 'countries'
  | 'signs' | 'signDescriptions' | 'pois'
>;

/** 导航数据子集视图（MapDataSubset 派生；保留 MappedDataForKeys 兼容）。 @req REQ-MAP-021/023 */
export type NavigationMapData = MapDataSubset<
  readonly [
    'nodes', 'roads', 'roadLooks', 'prefabs', 'prefabDescriptions',
    'companies', 'companyDefs', 'ferries', 'cities', 'countries',
    'signs', 'signDescriptions', 'pois',
  ]
>;

// ============================================================================

/** @req REQ-MAP-021 @req REQ-MAP-023 */
/** 全量 MapDataKey / MappedDataForKeys 权威见 libs.ts（§0 re-export）；导航子集见 NavigationMapDataKey。 */

















/** 路网邻居边（graph JSON；distance/duration 为游戏单位/秒）。 @req REQ-NAV-002 @req REQ-MAP-017  */
export interface Neighbor {
  readonly nodeUid: NodeUid;
  /** 游戏米（graph 生成时的游戏世界距离）。 @units gameMeters */
  readonly distance: GameMeters;
  /** 秒（由限速计算）。 @units realSeconds */
  readonly duration: RealSeconds;
  /** 到达该邻居后应使用的方向。 */
  readonly direction: Direction;
  readonly dlcGuard: DlcGuardValue;
  /** 该方向恰好一条车道（smallRoads 加权）。 @req REQ-NAV-002 */
  readonly isOneLaneRoad?: true;
  /** 渡轮边。 @req REQ-MAP-017 */
  readonly isFerry?: true;
}

/** 邻接表（graph JSON）。 @req REQ-NAV-002  */
export interface Neighbors {
  readonly forward: readonly Neighbor[];
  readonly backward: readonly Neighbor[];
}

/** 服务区（graph JSON serviceAreas）。 @req REQ-NAV-036 @req REQ-MAP-018  */
export interface ServiceArea {
  readonly facilities: ReadonlySet<FacilityIcon>;
  readonly itemUid: NodeUid;
  readonly itemType: ItemType.Prefab | ItemType.MapArea;
  /** 加油品牌/经销商名/空串。 */
  readonly description: string;
}

/** 路网图（graph JSON 顶层）。 @req REQ-NAV-002 @req REQ-MAP-016  */
export interface GraphData {
  readonly graph: ReadonlyMap<NodeUid, Neighbors>;
  /** key 同时存在于 graph。 */ readonly serviceAreas: ReadonlyMap<NodeUid, ServiceArea>;
}

/** 环岛出口（roundabouts JSON）。 @req REQ-NAV-021  */
export interface RoundaboutExit {
  /** 相对入口的出口序号（0-based；对外 +1）。 */
  readonly exitIndex: number;
  readonly rotateStartIndex: number;
  readonly numInnerNodes: number;
  /** 出口角度 [-π,π]（相对入口，正值 CW）。 @units radians */
  readonly angle: Radians;
}
/** 环岛描述（多预制件环岛）。 @req REQ-NAV-021  */
export interface RoundaboutDesc {
  /** 环内节点（不含入口/出口；唯一）。 */
  readonly cycleNodeUids: readonly NodeUid[];
  /** 入口 uid → 出口 uid → 出口信息。 */
  readonly paths: ReadonlyMap<NodeUid, ReadonlyMap<NodeUid, RoundaboutExit>>;
}
/** 环岛数据（roundabouts JSON）。 @req REQ-NAV-021  */
export interface RoundaboutData {
  readonly prefabTokens: ReadonlySet<string>;
  /** 入口节点→descs 下标。 */
  readonly descsIndex: ReadonlyMap<NodeUid, number>;
  readonly descs: readonly RoundaboutDesc[];
}

/** 只读点空间索引（导航只读；具体实现可为 rbush/Grid/KD-tree）。 @req REQ-MAP-015 @req REQ-NAV-046 */
export interface PointSpatialIndex<T extends { readonly x: number; readonly y: number }> {
  /** @pure @errors 无命中返回 undefined。 @units gameUnits */
  findClosest(x: number, y: number, opts?: Readonly<{ radius?: number; predicate?: (t: T) => boolean }>): T | undefined;
  /** @pure @units gameUnits */
  search(bbox: Readonly<{ minX: number; minY: number; maxX: number; maxY: number }>): readonly T[];
  /** @pure 全部条目（调试/测试用）。 */
  all(): readonly T[];
}

/** 只读矩形空间索引（roadAndPrefabRTree 等不一定是点索引）。 @req REQ-NAV-046 */
export interface BoxSpatialIndex<T> {
  /** @pure @units gameUnits */
  search(bbox: Readonly<{ minX: number; minY: number; maxX: number; maxY: number }>): readonly T[];
  /** @pure */
  all(): readonly T[];
}

/** 图节点空间索引条目。 @req REQ-NAV-006 @req REQ-NAV-042  @coords ats/ets2（坐标值见字段说明） */
export interface GraphNodeIndexEntry {
  readonly x: number;
  readonly y: number;
  readonly z: number;
  readonly node: Node;
}

/** 道路空间索引条目（道路两端各一条）。 @req REQ-NAV-017  @coords ats/ets2（坐标值见字段说明） */
export interface RoadIndexEntry {
  readonly x: number;
  readonly y: number;
  readonly nodeUid: NodeUid;
  readonly road: Road;
  readonly startPos: Readonly<{ x: number; y: number }>;
  readonly endPos: Readonly<{ x: number; y: number }>;
}

/** 标志牌空间索引条目（exit/name/roadNumber 由 REQ-NAV-048/REQ-MAP-048 解析规则生成）��� @req REQ-NAV-020 @req REQ-NAV-048  @coords ats/ets2（坐标值见字段说明） */
export interface SignIndexEntry {
  readonly x: number;
  readonly y: number;
  readonly sign: Sign;
  readonly type: 'exit' | 'name' | 'roadNumber';
}

/** 道路+预制件空间索引条目（bbox 游戏坐标；lines 为经纬度折线）。 @req REQ-NAV-046  @coords ats/ets2（坐标值见字段说明） */
export interface RoadAndPrefabIndexEntry {
  readonly minX: number;
  readonly minY: number;
  readonly maxX: number;
  readonly maxY: number;
  readonly item: Road | Prefab;
  /** @coords lngLat */ readonly lines: readonly (readonly LngLat[])[];
}

/** POI 空间索引条目（仅 type=road 且非特殊图标）。 @req REQ-NAV-036 @req REQ-NAV-049 */
export interface PoiIndexEntry {
  readonly x: number;
  readonly y: number;
  readonly lngLat: LngLat;
  readonly poi: Poi;
}

/**
 * 导航所需的全部地图索引与数据（readGraphAndMapData 的产物）。
 * Go 侧为只读结构体；所有索引线程安全（构建后不再变化）。
 * @req REQ-MAP-022/023 @req REQ-NAV-046
 */
export interface GraphAndMapData {
  readonly tsMapData: NavigationMappedData;
  readonly graphData: GraphData;
  readonly roundaboutData: RoundaboutData;
  readonly graphCompaniesByNodeUid: ReadonlyMap<NodeUid, CompanyItem>;
  readonly graphNodeRTree: PointSpatialIndex<GraphNodeIndexEntry>;
  readonly roadRTree: PointSpatialIndex<RoadIndexEntry>;
  readonly signRTree: PointSpatialIndex<SignIndexEntry>;
  /** 注意：条目 bbox 为游戏坐标，lines 为经纬度。 */
  readonly roadAndPrefabRTree: BoxSpatialIndex<RoadAndPrefabIndexEntry>;
  readonly poiRTree: PointSpatialIndex<PoiIndexEntry>;
}

/** 导航所需地图数据的具名访问面（避免 P 型泛型在 Go 侧不可表达）。 @req REQ-MAP-023 */
export interface NavigationMappedData {
  readonly map: MapKind;
  readonly nodes: ReadonlyMap<NodeUid, Node>;
  readonly roads: ReadonlyMap<NodeUid, Road>;
  readonly roadLooks: ReadonlyMap<string, RoadLook>;
  readonly prefabs: ReadonlyMap<NodeUid, Prefab>;
  readonly prefabDescriptions: ReadonlyMap<string, PrefabDescription>;
  readonly companies: ReadonlyMap<NodeUid, CompanyItem>;
  readonly companyDefs: ReadonlyMap<string, Readonly<{ token: string; name: string; cityTokens: readonly string[] }>>;
  readonly ferries: ReadonlyMap<string, Ferry>;
  readonly cities: ReadonlyMap<string, City>;
  readonly countries: ReadonlyMap<string, Country>;
  readonly signs: ReadonlyMap<NodeUid, Sign>;
  readonly signDescriptions: ReadonlyMap<string, SignDescription>;
  readonly pois: readonly Poi[];
}

/** 搜索处理后的空间索引（lookup-data）。 @req REQ-NAV-029 */
export interface SearchIndices {
  readonly cityRTree: BoxSpatialIndex<Readonly<{ cityName: string; stateCode: string }>>;
  readonly cityPointRTree: PointSpatialIndex<Readonly<{ x: number; y: number; cityName: string; stateCode: string }>>;
  readonly countryPointRTree: PointSpatialIndex<Readonly<{ x: number; y: number; node: Node }>>;
  readonly countriesById: ReadonlyMap<number, Country>;
  readonly searchDataLngLatRTreeJSON: unknown;
}

/** 搜索数据集（lookup-data）。 @req REQ-NAV-029 */
export interface ProcessedSearchData extends SearchIndices {
  readonly searchData: readonly (SearchResult & Readonly<{ description?: string }>)[];
}

/** 导航 lookup 服务（按地图取数据；实现可能缓存/懒加载）。 @req REQ-NAV-003 @req REQ-MAP-022 */
export interface LookupData {
  readonly graphAndMapData: GraphAndMapData;
  readonly searchData: ProcessedSearchData;
  readonly allDlcGuards: ReadonlySet<DlcGuardValue>;
}
export interface LookupService {
  /** @stateful @cached @threadsafe 按地图返回同一实例。 */
  getData(context: Readonly<{ map: MapKind }>): LookupData;
}

/**
 * 地图数据装载器（从 parser JSON 目录/归档读取并构建索引）。
 * @req REQ-MAP-022/023 @req REQ-NAV-047
 */
export interface MapDataLoader {
  /**
   * 读取并按需构建全部索引。
   * @stateful @async @threadsafe @errors 缺文件/损坏/字段缺失 → error（Go 版）；
   * 当前 TS 实现对缺文件进程退出（REQ-CLEANUP-MAP-007，Go 版必须改为 error）。
   */
  load(dataDir: string, map: MapKind): Promise<GraphAndMapData>;
}

// ============================================================================
// 5. DLC 守卫（地图数据可用性过滤；导航只读）
// ============================================================================

/** DLC guard 目录（ATS/ETS2 的 guard→DLC 名集合映射）。 @req REQ-MAP-026 */
export interface DlcGuardCatalog {
  readonly map: MapKind;
  /** guard → DLC 标识集合；空集合=base map/未知新 guard（恒可用）。 */
  readonly guards: ReadonlyMap<DlcGuardValue, ReadonlySet<string>>;
  /** mounted 的 .scs 文件名 → guard。 */
  readonly scsSourceToGuard: ReadonlyMap<string, DlcGuardValue>;
  /** 全部 guard（ATS 0..69 / ETS2 0..25）。 */
  readonly allGuards: ReadonlySet<DlcGuardValue>;
}

/** 已购 DLC 检测输入（game.log 的 mounted 文件列表）。 @req REQ-MAP-026 */
export interface MountedDlcState {
  /** mounted 的地图 DLC 文件名（如 dlc_tx.scs）；null=未知。 */
  readonly files: readonly string[] | null;
  readonly mode: 'owned' | 'all';
}

/** DLC 过滤策略（enabledGuards/usableNodes 计算）。 @req REQ-MAP-026/027/028 @req REQ-NAV-053 */
export interface DlcGuardPolicy {
  /** @pure 由 mounted 状态计算可用 guard 集合；owned+未知或 all → 全部。 */
  enabledGuards(catalog: DlcGuardCatalog, mounted: MountedDlcState): ReadonlySet<DlcGuardValue>;
  /** @pure guard 是否可用（非数字 guard 视为可用）。 */
  guardOk(enabled: ReadonlySet<DlcGuardValue>, guard: DlcGuardValue | undefined): boolean;
  /** @pure 节点可用 ⇔ 任一邻边 guard 可用。 @req REQ-MAP-027 */
  usableNodes(graph: GraphData, enabled: ReadonlySet<DlcGuardValue>): ReadonlySet<NodeUid>;
  /** @pure 由 mounted 文件名得州码（dlc_tx.scs→TX）。 @req REQ-MAP-051 */
  ownedStateNames(files: readonly string[] | null): readonly string[];
}

// ============================================================================
// 6. 路由键、路线搜索（fastest/shortest/smallRoads）
// ============================================================================

/** 解析后的路由键。 @req REQ-NAV-001 */
export interface ParsedRouteKey {
  readonly startNodeUid: NodeUid;
  readonly endNodeUid: NodeUid;
  readonly direction: Direction;
  readonly mode: Mode;
  readonly map: MapKind;
}

/**
 * 路由键编解码（纯函数；线上唯一路线标识）。
 * @req REQ-NAV-001
 */
export interface RouteKeyCodec {
  /** @pure @errors 任一字段非法 → error。 */
  create(start: NodeUid, end: NodeUid, direction: Direction, mode: Mode, map: MapKind): RouteKey;
  /** @pure @errors 非法格式 → error。 */
  assertValid(key: string): RouteKey;
  /** @pure @errors 非法格式 → error。 */
  parse(key: RouteKey): ParsedRouteKey;
}

/** 路由器上下文（GraphData + 节点坐标 + DLC 过滤）。 @req REQ-NAV-002 */
export interface RoutingContext {
  readonly nodeLUT: ReadonlyMap<NodeUid, XZ>;
  readonly graph: ReadonlyMap<NodeUid, Neighbors>;
  readonly enabledDlcGuards: ReadonlySet<DlcGuardValue>;
  readonly map: MapKind;
}

/** 路线搜索成功结果。 @req REQ-NAV-002 */
export interface RawRouteSuccess {
  readonly success: true;
  readonly key: RouteKey;
  readonly mode: Mode;
  /** route[0]=起点伪邻居（distance/duration=0）；末项=终点。 */
  readonly route: readonly Neighbor[];
  /** 游戏米。 @units gameMeters */ readonly distance: GameMeters;
  /** 真实秒。 @units realSeconds */ readonly duration: RealSeconds;
  /** 所选 mode 的代价（fastest=秒、shortest=米、smallRoads=加权米）。 */
  readonly score: number;
}
/** 路线搜索失败结果。 @req REQ-NAV-002 */
export interface RawRouteFailure {
  readonly success: false;
  readonly key: RouteKey;
  readonly mode: Mode;
  /** 迭代次数（=1 时 generateRoutes 会尝试反方向）。 @req REQ-NAV-006 */
  readonly numIters: number;
}
export type RawRoute = RawRouteSuccess | RawRouteFailure;

/**
 * 单模式代价模型（纯函数；Go 为函数字段或独立函数）。
 * @req REQ-NAV-002
 */
export interface RouteCostModel {
  /** 边代价（fastest=to.duration；shortest=to.distance；smallRoads=单车道?distance:distance×10）。 @pure @units cost */
  edgeCost(mode: Mode, to: Neighbor): number;
  /** 启发式（fastest=0；其余=直线距离）。 @pure @coords ats/ets2 */
  heuristic(mode: Mode, from: XZ, goal: XZ): number;
}

/**
 * 路线搜索服务：按 RouteKey 在 graph 上求最短路。
 * 实现语义：
 * - 同步内核（A-star/Dijkstra）+ 线程池（P1 原实现 4 worker/地图）+ 结果缓存（10 分钟/LRU 1000）。
 * - 方向状态机：扩展时只取 current.direction 对应 forward/backward；邻居 direction 决定后续。
 * - DLC guard 不在 enabledDlcGuards 的边被跳过。
 *
 * @req REQ-NAV-002/003 @async @threadsafe @cached
 */
export interface RouteSearchService {
  /**
   * @errors 起点或终点不在 graph；结果失败不抛错而是 success=false。
   * @stateful（缓存）@threadsafe
   */
  findRouteFromKey(key: RouteKey, context: RoutingContext): Promise<RawRoute>;
}

// ============================================================================
// 7. 路线/步骤模型（对外契约；WS/route 消息同构）
// ============================================================================

/** 路线节点 lookup（跨段连续性校验用）。 @req REQ-NAV-010 */
export interface RouteLookup {
  /** 每段的节点 uid 序列（非空）。 */ readonly nodeUids: readonly (readonly NodeUid[])[];
  readonly nodeUidsFlat: readonly NodeUid[];
  readonly nodeUidsSet: ReadonlySet<NodeUid>;
}

/** 车道提示。 @req REQ-NAV-020 @req REQ-NAV-025 */
export interface LaneHint {
  readonly lanes: readonly Readonly<{
    /** 该车道可行驶的方向编码。 */ readonly branches: readonly BranchType[];
    /** 本 maneuver 应使用的车道（未指定=该车道不参与本次 maneuver）。 */
    readonly activeBranch?: BranchType;
  }>[];
}

/** thenHint（下一个 maneuver 的预告）。 @req REQ-NAV-023 */
export interface ThenHint { readonly direction: BranchType; }

/** maneuver banner（出口号/路名/到达文案）。 @req REQ-NAV-020 @req REQ-NAV-005 */
export interface ManeuverBanner { readonly icon?: string; readonly text?: string; }

/** maneuver 基础字段。 @req REQ-NAV-025 */
export interface BaseStepManeuver {
  /** maneuver 点经纬度。 @coords lngLat */ readonly lonLat: LngLat;
  readonly banner?: ManeuverBanner;
  readonly thenHint?: ThenHint;
}
/** 非环岛 maneuver。 @req REQ-NAV-020 */
export interface NonRoundaboutStepManeuver extends BaseStepManeuver {
  readonly direction: NonRoundaboutBranchType;
  readonly laneHint?: LaneHint;
}
/** 环岛 maneuver（含出口编号）。 @req REQ-NAV-021 */
export interface RoundaboutStepManeuver extends BaseStepManeuver {
  readonly direction: RoundaboutBranchType;
  /** 1-based 出口序号。 */ readonly roundaboutExitNumber: number;
  readonly laneHint?: undefined;
}
export type StepManeuver = NonRoundaboutStepManeuver | RoundaboutStepManeuver;
/** 非起终点 maneuver（builder 输出类型）。 @req REQ-NAV-025 */
export type NonTerminalStepManeuver = StepManeuver & { readonly direction: NonTerminalBranchType };

/** 交通图标（stop sign / traffic light）。 @req REQ-NAV-022 */
export interface TrafficIcon { readonly type: 'stop' | 'trafficLight'; /** @coords lngLat */ readonly lonLat: LngLat; }

/** 路线步骤（对外契约；geometry 为 polyline）。 @req REQ-NAV-018/025 */
export interface RouteStep {
  readonly maneuver: StepManeuver;
  /** @coords lngLat @mapbox/polyline 精度 5 */ readonly geometry: EncodedPolyline;
  /** 物理米（到下一步）。 @units physicalMeters */ readonly distanceMeters: PhysicalMeters;
  /** 真实秒。 @units realSeconds */ readonly duration: RealSeconds;
  /** 不含下一步起点的节点数。 */ readonly nodesTraveled: number;
  /** 画箭头用的几何点数（仅预制件步骤）。 */ readonly arrowPoints?: number;
  readonly trafficIcons: readonly TrafficIcon[];
}

/** 路线段（一次路由结果）。 @req REQ-NAV-002/010 */
export interface RouteSegment {
  readonly key: RouteKey;
  readonly steps: readonly RouteStep[]; // 非空，末步为 ARRIVE（由生成器追加）
  readonly strategy: Mode;
  /** 物理米（步和）。 @units physicalMeters */ readonly distanceMeters: PhysicalMeters;
  /** 真实秒（步和）。 @units realSeconds */ readonly duration: RealSeconds;
  readonly score: number;
}

/** detour（addWaypoint 结果）。 @req REQ-NAV-008 */
export interface RouteDetour {
  /** 额外物理米（≥0）。 @units physicalMeters */ readonly distanceMeters: PhysicalMeters;
  /** 额外真实秒（≥0）。 @units realSeconds */ readonly duration: RealSeconds;
  /** 路点经纬度。 @coords lngLat */ readonly lngLat: LngLat;
}

/** 对外的路线对象。 @req REQ-NAV-004 @req REQ-NAV-054  */
export interface NavigationRoute {
  /** 非确定（实现用时间戳）；对外仅作 identity。 */ readonly id: string;
  readonly segments: readonly RouteSegment[];
  /** 物理米（段和）。 @units physicalMeters */ readonly distanceMeters: PhysicalMeters;
  /** 真实秒（段和）。 @units realSeconds */ readonly duration: RealSeconds;
  readonly detour?: RouteDetour;
}

/** 生成器内部路线（含 lookup 与 reroute 标记）。 @req REQ-NAV-004/007/010 */
export interface RouteWithLookup extends NavigationRoute {
  readonly lookup: RouteLookup;
  /** 仅 reroute() 产生的路线带此字段（去重用）。 @req REQ-NAV-007/040 */
  readonly rerouteInfo?: Readonly<{ fromNodeUid: NodeUid; direction: Direction }>;
}

/** 步骤构建成本（来自 graph Neighbor 的 distance/duration）。 @req REQ-NAV-019 */
export interface StepCost {
  /** 游戏米。 @units gameMeters */ readonly distance: GameMeters;
  /** 真实秒。 @units realSeconds */ readonly duration: RealSeconds;
}

/** 路线索引（路线节点数组下标→段/步/节点）。 @req REQ-NAV-032 @req REQ-NAV-045 */
export interface RouteIndex {
  readonly segmentIndex: number;
  readonly stepIndex: number;
  /** 段内节点下标，范围 [0, nodesTraveled)。 */
  readonly nodeIndex: number;
}

// ============================================================================
// 8. 起点方向判定 / 线评分（纯算法；REQ-NAV-011..017）
// ============================================================================

/** 域事件 sink（断言失败/重试提示等；Go 侧为回调接口）。 @req REQ-NAV-006/014/017 */
export interface DomainEventSink {
  /** @stateful 实现可丢弃/记录；调用不改变返回值。 */
  publish(event: DomainEvent): void;
}
export type DomainEvent =
  | Readonly<{ type: 'info'; where: string; data: Readonly<Record<string, unknown>> }>
  | Readonly<{ type: 'assertionFailed'; where: string; data: Readonly<Record<string, unknown>> }>
  | Readonly<{ type: 'error'; where: string; data: Readonly<Record<string, unknown>> }>;

/** calculateFromNodeAndDirection 的输出。 @req REQ-NAV-017 */
export interface StartDirectionResult {
  readonly fromNodeUid: NodeUid;
  readonly direction: Direction;
  /** 卡车在预制件内且起点不在 graph 时为 true（generateRoutes 会反方向重试）。 @req REQ-NAV-006 */
  readonly allowRetryInOppositeDirection: boolean;
}

/** 道路/预制件方向判定上下文。 @req REQ-NAV-017 */
export interface DirectionContext {
  readonly graphAndMapData: GraphAndMapData;
  readonly domainEventSink?: DomainEventSink;
}

/**
 * 线评分（scoreLine）：距离指数衰减 × 航向余弦。
 * score = cos(normalize(truckHeading − lineHeading)) × exp(−d/20)。
 * @req REQ-NAV-012 @pure @threadsafe
 */
export interface LineScoringService {
  /**
   * @returns [-1,1]；退化线/单点线/距离权重为 0 → 0。
   * @pure @coords lngLat @units mapMeters
   */
  scoreLine(line: Readonly<{ type: 'LineString'; coordinates: readonly LngLat[] }>, truck: TruckPose, map: MapKind): number;
}

/**
 * 起点/方向判定（纯算法 + 可选事件上报）。
 * @req REQ-NAV-013/014/015/016/017
 */
export interface StartDirectionService {
  /**
   * 完整流程：位置→道路/预制件→方向；预制件节点不在 graph 时回退最近 graph 节点并再次判定。
   * @pure（无 routing/网络；sink 仅上报）@mutates 内部去重标记（可观察上报次数）
   * @coords ats/ets2
   */
  calculateFromNodeAndDirection(truck: TruckPose, context: DirectionContext): StartDirectionResult;
  /** 道路方向：scoreLine >= 0 ? forward : backward。 @pure @req REQ-NAV-013 */
  getDirectionOnRoad(truck: TruckPose, road: Road, nodes: ReadonlyMap<NodeUid, Node>, map: MapKind): Direction;
  /**
   * 预制件方向：按每条输入 lane 的 branch 曲线评分排序，取最高分入口节点；
   * 无 lane 时回退“最近节点”并上报 assertionFailed（同一 token+uid 只上报一次）。
   * @pure（+可选上报）@req REQ-NAV-014
   */
  getDirectionOnPrefab(
    truck: TruckPose,
    prefab: Prefab,
    prefabDesc: PrefabDescription,
    nodes: ReadonlyMap<NodeUid, Node>,
    map: MapKind,
    domainEventSink?: DomainEventSink,
  ): Readonly<{ fromNodeUid: NodeUid; direction: Direction }>;
  /** 渡轮预制件方向（出口在身后→backward，否则 forward）。 @pure @req REQ-NAV-015 */
  getDirectionOnFerryPrefab(
    truck: TruckPose,
    prefab: Prefab,
    nodes: ReadonlyMap<NodeUid, Node>,
  ): Readonly<{ fromNodeUid: NodeUid; direction: Direction }>;
  /** 地图点相对卡车：点积<0→behind，否则 front。 @pure @req REQ-NAV-016 @coords ats/ets2 */
  getRelativePositionOfPoint(truck: TruckPose, node: XZ): 'front' | 'behind';
}

// ============================================================================
// 9. 路线生成服务（REQ-NAV-004..010）
// ============================================================================

/** generateRouteFromKeys 上下文。 @req REQ-NAV-004 */
export interface RouteGenerationContext {
  readonly graphAndMapData: GraphAndMapData;
  readonly routing: RouteSearchService;
}
/** generateRoutes/buildRoute 上下文（含卡车位姿与事件 sink）。 @req REQ-NAV-006/009 */
export interface TruckRouteContext extends RouteGenerationContext {
  readonly truck: TruckPose;
  readonly domainEventSink: DomainEventSink;
}
/** addWaypoint/reroute 上下文。 @req REQ-NAV-007/008 */
export interface RouteMutationContext extends TruckRouteContext {
  readonly routeIndex: RouteIndex;
}

/**
 * 路线生成服务（导航域主要入口）。
 * 所有方法 @async（内部调用 RouteSearchService，可能跨线程/进程边界）；
 * 除 routing 缓存外无跨调用状态（失败重试/上报为一次性副作用）。
 * @req REQ-NAV-004..010 @async
 */
export interface RouteGenerationService {
  /**
   * 由一组 RouteKey 生成一条路线：逐 key 路由→转 steps→合并；失败的 key 被忽略，
   * 全部失败 → error。末尾追加 ARRIVE 步：banner 依次取 companyDef.name /
   * serviceArea.description(空则 "Service Area") / "Waypoint"。
   * @errors key 非法/地图不一致/全部路由失败/节点缺失。
   * @req REQ-NAV-004/005/010
   * @async @stateful（routing 缓存与事件上报）
   */
  generateRouteFromKeys(segmentKeys: readonly RouteKey[], context: RouteGenerationContext): Promise<RouteWithLookup>;

  /**
   * 从卡车当前位置生成到目标节点的路线（每个 mode 一条，失败项过滤）。
   * 失败且 (allowRetryInOppositeDirection || numIters===1) → 发布 info 并反方向重试一次。
   * @errors modes 为空；全部失败时返回空数组并记录错误日志。
   * @req REQ-NAV-006
   * @async @stateful（routing 缓存与事件上报）
   */
  generateRoutes(toNodeUid: NodeUid, modes: readonly Mode[], context: TruckRouteContext): Promise<readonly RouteWithLookup[]>;

  /**
   * 由节点序列生成路线：先到终点，再逐个 waypoint 以 addWaypoint(...,'last') 插入。
   * @errors nodeUids 为空；到终点无路线。
   * @req REQ-NAV-009
   * @async @stateful（routing 缓存与事件上报）
   */
  buildRouteFromNodeUids(nodeUids: readonly NodeUid[], strategy: Mode, truck: TruckPose, context: TruckRouteContext): Promise<RouteWithLookup>;

  /**
   * 在现有路线中插入新路点：按 whichSegment 的 auto/last 逐段计算两条腿代价，
   * 取 added 最小的组合；结果带 detour。方向延续上一段到达方向（服务区单行时翻转）。
   * @errors whichSegment 非法（unreachable）。
   * @req REQ-NAV-008
   * @async @stateful（routing 缓存与事件上报）
   */
  addWaypoint(
    toNodeUid: NodeUid,
    activeRoute: RouteWithLookup,
    whichSegment: 'auto' | 'last',
    context: RouteMutationContext,
  ): Promise<RouteWithLookup>;

  /**
   * 重规划：从卡车当前位置生成到“当前段末节点”的新路线 + 保留剩余段；带 rerouteInfo。
   * @errors 下一路点缺失/无法生成路线。
   * @req REQ-NAV-007
   * @async @stateful（routing 缓存与事件上报）
   */
  reroute(activeRoute: RouteWithLookup, context: RouteMutationContext): Promise<RouteWithLookup>;
}

/**
 * 路线合并/切片/一致性（纯函数）。
 * @req REQ-NAV-010 @pure @threadsafe
 */
export interface RouteGeometryService {
  /** 合并多条路线；段/节点不一致 → error。 @pure @errors */
  combineRoutes(routes: readonly RouteWithLookup[]): RouteWithLookup;
  /** 从 segmentIndex 起切片为独立路线（index<0 或 >segments.length → error）。 @pure @errors @units index */
  sliceAndSpreadRoute(route: RouteWithLookup, segmentIndex: number): readonly RouteWithLookup[];
  /** 构造 lookup（空集合/空子数组 → error）。 @pure @errors */
  lookupFor(nodeUids: readonly (readonly NodeUid[])[]): RouteLookup;
  /** 段/节点连续性检查（纯断言函数，false 表示不一致）。 @pure */
  hasConsistentSegments(route: RouteWithLookup): boolean;
}

// ============================================================================
// 10. 步骤/maneuver 生成（REQ-NAV-018..025）
// ============================================================================

/** 步骤生成所需地图数据（guidance/route-step-builder 的 context）。 @req REQ-NAV-018/019 */
export interface StepMappedData {
  readonly map: MapKind;
  readonly nodes: ReadonlyMap<NodeUid, Node>;
  readonly roads: ReadonlyMap<NodeUid, Road>;
  readonly roadLooks: ReadonlyMap<string, RoadLook>;
  readonly prefabs: ReadonlyMap<NodeUid, Prefab>;
  readonly prefabDescriptions: ReadonlyMap<string, PrefabDescription>;
  readonly companies: ReadonlyMap<NodeUid, CompanyItem>;
  readonly ferries: ReadonlyMap<string, Ferry>;
}

/** 车道分支（calculateLaneInfo 的输出元素；预制件内部使用）。 @req REQ-NAV-020/022 */
export interface LaneBranch {
  /** 预制件空间曲线点（[x,y] game unit）。 @coords ats/ets2 */
  readonly curvePoints: readonly (readonly [number, number])[];
  /** 目标节点在 rotate 后 nodeUids 中的下标。 */ readonly targetNodeIndex: number;
  /** 出口相对入口角度 [-π,π]（正=CW）。 @units radians */ readonly angle: Radians;
  readonly semaphoresEncountered: readonly Readonly<{ semaphoreId: number; curveIndex: number }>[];
  readonly trafficRulesEncountered: readonly Readonly<{ rule: string; curveIndex: number }>[];
}
/** 入口节点的一条输入车道。 @req REQ-NAV-020 */
export interface Lane { readonly branches: readonly LaneBranch[]; }

/**
 * 步骤生成入口：Neighbor[] → RouteStep[]（不含 depart/arrive；由调用方补）。
 * @req REQ-NAV-018 @pure（仅日志副作用）@threadsafe
 */
export interface GuidanceService {
  /**
   * 跳过相邻重复节点；每步 geometry 用 polyline 编码。
   * @errors neighbors 为空；节点缺失。
   * @pure @coords ats/ets2→lngLat
   */
  calculateSteps(
    neighbors: readonly Neighbor[],
    context: StepMappedData,
    signRTree: PointSpatialIndex<SignIndexEntry>,
    roundaboutData: RoundaboutData,
  ): readonly RouteStep[];
}

/**
 * 有状态步骤构建器（builder pattern；非线程安全，单次路线内串行调用）。
 * 语义：按相邻节点 common item 类型合并/新起步骤、维护环岛 WIP、最后 build 输出。
 * @req REQ-NAV-019/021/024/025 @stateful
 */
export interface RouteStepBuilder {
  /**
   * 追加一段路线（startNode→endNode，cost 来自 Neighbor）。
   * @stateful @mutates 内部 steps/roundaboutWip
   * @errors 未知 item 类型、预制件描述缺失、环岛 flush 节点异常、渡轮节点异常。
   */
  add(startNode: Node, endNode: Node, cost: StepCost): void;
  /**
   * 输出步骤（flush 环岛 WIP、重置内部状态、几何转经纬度并做车道/thenHint 细化）。
   * @stateful @mutates（调用后内部 steps 清空）@pure 返回值
   */
  build(): readonly RouteStep[];
}

/** 步骤构建器工厂（每个路线一个实例）。 @req REQ-NAV-019 @stateful */
export interface RouteStepBuilderFactory {
  /** @stateful（每路线一个实例） */
  create(
    context: StepMappedData,
    signRTree: PointSpatialIndex<SignIndexEntry>,
    roundaboutData: RoundaboutData,
  ): RouteStepBuilder;
}

/**
 * 预制件 maneuver 计算（纯算法；从 lane/branch 几何、环岛集合、标志牌得出）。
 * @req REQ-NAV-020 @pure @threadsafe
 */
export interface PrefabManeuverCalculator {
  /**
   * @pure @errors 找不到入口 lane 对应的 branch、角度越界、描述缺失。
   * ferryLinkUid 预制件 → THROUGH。
   */
  calculateManeuver(
    startNode: Node,
    endNode: Node,
    prefab: Prefab,
    context: Readonly<{
      nodes: ReadonlyMap<NodeUid, Node>;
      prefabDescriptions: ReadonlyMap<string, PrefabDescription>;
      signRTree: PointSpatialIndex<SignIndexEntry>;
      roundabouts: RoundaboutData;
    }>,
  ): NonTerminalStepManeuver;
  /** 角度(rad)→非环岛 BranchType（±180° 外 → error）。 @pure @units radians */
  branchTypeFromAngle(angle: Radians): Exclude<NonTerminalBranchType, RoundaboutBranchType>;
  /** 角度(rad)→环岛 BranchType（±180° 外 → error）。 @pure @units radians */
  roundaboutBranchTypeFromAngle(angle: Radians): RoundaboutBranchType;
  /** 预制件交通图标（交通灯/停车标志；坐标游戏系）。 @pure @req REQ-NAV-022 @units gameUnits */
  trafficIcons(
    prefab: Prefab,
    startNode: Node,
    endNode: Node,
    prefabDesc: PrefabDescription,
    nodes: ReadonlyMap<NodeUid, Node>,
  ): readonly Readonly<{ type: 'stop' | 'trafficLight'; gameXZ: readonly [number, number] }>[];
}

/**
 * 车道引导细化 + thenHint（纯函数；build 内调用）。
 * @req REQ-NAV-023 @pure @threadsafe
 */
export interface LaneGuidanceRefiner {
  /** prev.distance<=300 时对齐 activeBranch；cur.direction!=THROUGH 时给 prev 加 thenHint。 @pure */
  refine(steps: readonly RouteStep[]): readonly RouteStep[];
}

// ============================================================================
// 11. 搜索（REQ-NAV-026..030）
// ============================================================================

/** 搜索请求。 @req REQ-NAV-026 */
export type SearchRequest =
  | Readonly<{ scope: ScopeType.NEARBY; poiType: PoiType; point: GameXZ }>
  | Readonly<{ scope: ScopeType.ROUTE; poiType: PoiType; point: GameXZ; route: NavigationRoute }>;

/** 搜索结果（对外）。 @req REQ-NAV-028/029 */
export interface SearchResult {
  readonly id: number;
  /** 十六进制节点 uid（线上字符串）。 */ readonly nodeUid: string;
  /** @coords lngLat */ readonly lonLat: LngLat;
  readonly facilityUrls: readonly string[];
  readonly tags: readonly string[];
  readonly dlcGuard: DlcGuardValue;
  readonly stateName: string;
  readonly stateCode: string;
  readonly label: string;
  readonly type: string;
  readonly city?: Readonly<{ name: string; stateCode: string; distance: MapMeters }>;
  readonly sprite?: string;
  readonly description?: string;
}
/** 搜索结果 + 相对卡车信息。 @req REQ-NAV-029 */
export interface SearchResultWithRelativeTruckInfo extends SearchResult {
  /** 米（游戏平面）。 @units gameMeters */ readonly distance: GameMeters;
  /** 度。 @units degrees */ readonly bearing: BearingDegrees;
}

/** 基础搜索属性（州/城市）。 @req REQ-NAV-029 */
export interface SearchBaseProperties {
  readonly dlcGuard: DlcGuardValue;
  readonly stateName: string;
  readonly stateCode: string;
  readonly city: Readonly<{ name: string; stateCode: string; distance: MapMeters }>;
}

/** 搜索 searcher/reducer 回调（服务端组合 Fuse/reducer；Go 侧为函数接口）。 @req REQ-NAV-027/028 */
/** bbox 坐标为游戏平面坐标（game unit）。 @coords ats/ets2 @units gameUnits */
export interface SearchSearcherOptions { readonly gameContext: Readonly<{ map: MapKind }>; readonly bbox: Readonly<{ minX: number; minY: number; maxX: number; maxY: number }>; }
export interface SearchReducerOptions {
  readonly gameContext: Readonly<{ map: MapKind }>;
  readonly truckLngLat: LngLat;
  readonly searchResults: readonly SearchResult[];
  readonly routeLine: Readonly<{ type: 'Feature'; properties: unknown; geometry: Readonly<{ type: 'LineString'; coordinates: readonly LngLat[] }> }>;
  /** km（地图真实距离）。 @units mapMeters */ readonly distanceKm: number;
}

/**
 * 搜索服务（文本搜索/POI 搜索/合成结果）。
 * @req REQ-NAV-027/028 @async（searcher/reducer 异步）@stateful（Fuse 索引）
 */
export interface SearchService {
  /**
   * 文本搜索：Fuse 多 token 匹配 + 任务目的地提升 + 可选沿线过滤/reducer。
   * @async @stateful @errors 无（game 为空→[]）。
   @units count */
  search(
    input: string,
    maxSearchResults: number,
    context: Readonly<{
      game: Readonly<{ map: MapKind }> | undefined;
      truckLngLat: LngLat | undefined;
      activeJob: JobState | undefined;
      activeRoute: RouteWithLookup | undefined;
    }>,
  ): Promise<readonly SearchResult[]>;
  /**
   * POI 搜索：NEARBY（6 km 半径/按距离排序）或 ROUTE（沿线分块 + reducer）。
   * @async @stateful @errors game 为空→[]；未知 scope/poiType → error。
   */
  searchPoi(request: SearchRequest, game: Readonly<{ map: MapKind }> | undefined): Promise<readonly SearchResult[]>;
  /** 把任意经纬度合成 serviceArea 结果（Waypoint）；@pure-ish（随机 id） @coords lngLat */
  synthesizeSearchResult(lngLat: LngLat, game: Readonly<{ map: MapKind }>): SearchResult;
}

/** 搜索请求构造（纯函数）。 @req REQ-NAV-026 @pure */
export interface SearchRequestFactory {
  /** @errors 无遥测/ROUTE 无路线/未知 scope。 @pure */
  createSearchRequest(
    scope: ScopeType,
    poiType: PoiType,
    io: Readonly<{ readTelemetry: () => TruckTelemetry | undefined; readActiveRoute: () => NavigationRoute | undefined }>,
  ): SearchRequest;
}

/** 相对卡车信息映射器工厂（纯函数）。 @req REQ-NAV-029 @pure */
export interface RelativeTruckInfoMapperFactory {
  /** @pure */
  create(map: MapKind, readTelemetry: () => TruckTelemetry | undefined): (result: SearchResult) => SearchResultWithRelativeTruckInfo;
}

/** 搜索结果基础属性（州/城市）计算（纯函数）。 @req REQ-NAV-029 @pure */
export interface SearchBasePropertiesCalculator {
  /** @pure @coords ats/ets2 */
  toBaseProperties(node: Node, indices: Omit<SearchIndices, 'searchDataLngLatRTreeJSON'>): SearchBaseProperties;
}

/** 搜索结果排序比较器（Fuse sortFn；纯函数）。 @req REQ-NAV-030 @pure */
export interface SearchRanking {
  /** Fuse 排序参数为不透明结构；Go 侧以两个结果 + 分数实现等价比较。 @pure @units score */
  compare(a: SearchSortable, b: SearchSortable): number;
}
export interface SearchSortable {
  readonly score: number;
  readonly label: string;
  readonly cityName?: string;
  readonly type: string;
  readonly tags: readonly string[];
}

/** 搜索数据提供者（按地图返回处理后的搜索数据与图节点索引）。 @req REQ-NAV-027/028 */
export interface SearchDataProvider {
  /** @stateful @cached @threadsafe */
  getLookup(game: Readonly<{ map: MapKind }>): Readonly<{
    processedSearchData: ProcessedSearchData;
    graphNodeRTree: PointSpatialIndex<GraphNodeIndexEntry>;
  }>;
}

// ============================================================================
// 12. 游戏状态/主题（REQ-NAV-011/050/051）
// ============================================================================

/** 游戏状态（对外 GameState；WS 事件/事件流用）。 @req REQ-NAV-050  @coords ats/ets2（坐标值见字段说明） */
export interface GameState {
  readonly paused: boolean;
  /** 游戏时间（毫秒）。 @units realSeconds */ readonly t: number;
  /** @coords ats/ets2 */ readonly position: Readonly<{ x: number; y: number; z: number }>;
  readonly heading: UnitHeading;
  /** m/s。 @units mps */ readonly speed: SpeedMps;
  readonly linearAccel: Readonly<{ x: number; y: number; z: number }>;
  readonly angularVelocity: Readonly<{ x: number; y: number; z: number }>;
  readonly angularAccel: Readonly<{ x: number; y: number; z: number }>;
  readonly game: 'ats' | 'ets2';
  readonly speedLimit: Readonly<{ mph: number; kph: number }>;
  readonly scale: number;
}

/** 主题模式（白天/黑夜）。 @req REQ-NAV-051 */
export type ThemeMode = 'light' | 'dark';

/** 游戏状态映射服务（遥测→GameState/ThemeMode；纯函数）。 @req REQ-NAV-050/051 @pure */
export interface GameStateMapper {
  /** 遥测→GameState（字段重排/取整）。 @pure */
  toGameState(telemetry: TruckTelemetry): GameState;
  /**
   * 按游戏时间/位置时区/suncalc 判定昼夜。
   * @pure @coords ats/ets2 @units gameMinutes
   * @errors 找不到最近图节点/国家、dawn>=sunset。
   */
  toThemeMode(
    telemetry: TruckTelemetry,
    countries: ReadonlyMap<string, Country>,
    graphNodeRTree: PointSpatialIndex<GraphNodeIndexEntry>,
  ): ThemeMode;
}

// ============================================================================
// 13. 路线事件状态机（REQ-NAV-043..046；域库行为）
// ============================================================================

/** 路线事件订阅者。 @req REQ-NAV-043 */
export interface RouteEventEmitter {
  /** @stateful 返回取消订阅函数。 @units index */
  on(event: 'update', listener: (route: NavigationRoute | undefined) => void): () => void;
  /** @stateful */
  on(event: 'progress', listener: (index: RouteIndex | undefined) => void): () => void;
  /** @stateful @units index */
  on(event: 'segmentComplete', listener: (segmentIndex: number) => void): () => void;
}

/** 路线事件检测器（工厂产物；stateful，单事件循环串行调用）。 @req REQ-NAV-043 */
export interface RouteEventDetector {
  /** 设置/清除活动路线（内部替换遥测监听器）。 @stateful @mutates */
  setActiveRoute(route: RouteWithLookup | undefined): void;
  /** @stateful（只读快照） */
  readActiveRoute(): RouteWithLookup | undefined;
  /** @stateful（只读快照） */
  readRouteIndex(): RouteIndex | undefined;
  readonly routeEventEmitter: RouteEventEmitter;
  /** 恢复因 segmentComplete 暂停的事件处理。 @stateful */
  unpauseRouteEvents(): void;
}

/** detectRouteEvents 工厂参数。 @req REQ-NAV-043 */
export interface RouteEventDetectorOptions {
  readonly telemetryEventEmitter: TelemetryEventSource;
  readonly getGraphAndMapData: (context: Readonly<{ map: MapKind }>) => GraphAndMapData;
  readonly routing: RouteSearchService;
  readonly domainEventSink: DomainEventSink;
}
export interface RouteEventDetectorFactory {
  /** @stateful */
  create(options: RouteEventDetectorOptions): RouteEventDetector;
}

/** 遥测事件源（插件帧事件；实现可为 EventEmitter/Go channel）。 @req REQ-NAV-043 */
export interface TelemetryEventSource {
  /** @stateful */
  on(event: 'telemetry', listener: (telemetry: TruckTelemetry) => void): void;
  /** @stateful */
  off(event: 'telemetry', listener: (telemetry: TruckTelemetry) => void): void;
}

/** 在途检测上下文（expectedItems 会被原地修改；注意 @mutates）。 @req REQ-NAV-044 */
export interface TruckOnRouteContext {
  readonly nodes: ReadonlyMap<NodeUid, Node>;
  readonly tsMapData: NavigationMappedData;
  readonly roadAndPrefabRTree: BoxSpatialIndex<RoadAndPrefabIndexEntry>;
  /** 期望 item 队列（Road/Prefab/dummy symbol）。 */ readonly expectedItems: ExpectedItem[];
}
/** 期望 item（dummy 表示重复节点/渡轮占位）。 @req REQ-NAV-044 */
export type ExpectedItem = Road | Prefab | 'dummy';

/** 在途检测/位置判定/索引映射（纯算法；状态机内部使用）。 @req REQ-NAV-044/045/046 */
export interface RouteEventAlgorithms {
  /** @pure @mutates context.expectedItems @coords ats/ets2 */
  isTruckOnRoute(truck: TruckPose, context: TruckOnRouteContext): boolean;
  /** 数组下标→RouteIndex（处理 degenerate/到达/出发步）。 @pure @errors 越界。 @units index */
  arrayIndexToRouteIndex(arrayIndex: number, route: NavigationRoute, curSegmentIndex: number): RouteIndex;
  /** 由 rtree 判定卡车所在 Road/Prefab（z 过滤 + 评分取最高）。 @pure @coords ats/ets2 */
  calculateLocation(
    truck: Pick<TruckPose, 'position' | 'orientation'>,
    nodes: ReadonlyMap<NodeUid, Node>,
    roadLooks: ReadonlyMap<string, RoadLook>,
    rtree: BoxSpatialIndex<RoadAndPrefabIndexEntry>,
    map: MapKind,
  ): Road | Prefab | undefined;
}

/** 遥测事件（导航事件流统一类型；WS/事件系统共用）。 @req REQ-NAV-054 */
export type ActorEvent =
  | Readonly<{ type: 'positionUpdate'; data: GameState }>
  | Readonly<{ type: 'mapUpdate'; data: MapKind }>
  | Readonly<{ type: 'routeUpdate'; data: NavigationRoute | undefined }>
  | Readonly<{ type: 'themeModeUpdate'; data: ThemeMode }>
  | Readonly<{ type: 'trailerUpdate'; data: TrailerState | undefined }>
  | Readonly<{ type: 'jobUpdate'; data: JobState | undefined }>
  | Readonly<{ type: 'routeProgress'; data: RouteIndex | undefined }>
  | Readonly<{ type: 'segmentComplete'; data: SegmentInfo }>
  | Readonly<{ type: 'staleBinding' }>;
export interface TrailerState { readonly attached: boolean; readonly position: readonly [lng: number, lat: number]; }
export interface SegmentInfo { readonly place: string; readonly placeInfo: string; readonly isFinal: boolean; }

// ============================================================================
// 14. 遥测/任务/停靠点输入（导航会话的输入契约）
// ============================================================================

/** 插件速度值。 @req REQ-NAV-032 */
export interface SpeedValue {
  /** m/s。 @units mps */ readonly value: SpeedMps;
  readonly kph: number;
  readonly mph: number;
}

/** 插件遥测（导航域使用的子集；完整 43 channel 见 REQ-TEL）。 @req REQ-NAV-032/033/035  @coords ats/ets2（坐标值见字段说明） */
export interface TruckTelemetry {
  readonly game: Readonly<{
    scale: number;
    paused: boolean;
    /** 游戏时钟分钟（绝对值）。 @units gameMinutes */ readonly time: Readonly<{ value: GameMinutes }>;
    /** 时间戳毫秒。 @units realSeconds */ readonly timestamp: Readonly<{ value: number }>;
    readonly game: Readonly<{ name: 'ats' | 'ets2' }>;
  }>;
  readonly truck: TruckPose & Readonly<{ speed: SpeedValue }>;
  readonly navigation: Readonly<{ speedLimit: SpeedValue; time?: SpeedValue; distance?: SpeedValue }>;
  readonly job?: JobState;
  /** 原始 channel 值（导航读取：game.time、rest.stop、local.scale、truck.world.placement、truck.navigation.time/distance）。 */
  readonly ch: TelemetryChannels;
}

/** channel 表（导航读取的 key；值为 plugin 原始类型）。 @req REQ-NAV-032/033 */
export interface TelemetryChannels {
  readonly 'game.time'?: GameMinutes;
  readonly 'rest.stop'?: GameMinutes;
  readonly 'local.scale'?: number;
  readonly 'truck.speed'?: SpeedMps;
  readonly 'truck.world.placement'?: Readonly<{ pos: readonly [x: number, y: number, z: number]; rot: readonly [heading: UnitHeading, pitch: number, roll: number] }>;
  readonly 'truck.navigation.time'?: RealSeconds;
  readonly 'truck.navigation.distance'?: GameMeters;
  readonly [channel: string]: unknown;
}

/** 任务位置（JobState.source/destination）。 @req REQ-NAV-035 */
export interface JobLocation { readonly city: Readonly<{ id: string; name: string }>; readonly company: Readonly<{ id: string; name: string }>; }
/** 当前任务（导航/交付窗口输入）。 @req REQ-NAV-035 */
export interface JobState {
  readonly source: JobLocation;
  readonly destination: JobLocation;
  /** 目标节点 uid（hex 字符串）。 */ readonly toNodeUid: string;
  readonly countryCode: string;
  readonly countryName: string;
  /** 交付截止（绝对游戏分钟）。 @units gameMinutes */ readonly deliveryTime?: GameMinutes;
  /** 任务计划里程（游戏米，game km×1000）。 @units gameMeters */ readonly plannedKm?: number;
  readonly companyId?: string;
  readonly cityId?: string;
}

/** 目的地类型（服务端计划）。 @req REQ-NAV-031 */
export type DestinationKind = 'point' | 'job' | 'fuel' | 'rest' | 'service' | 'favourite';
/** 计划中的停靠点/终点。 @req REQ-NAV-031 @coords lngLat */
export interface Destination {
  readonly id: StopId;
  readonly kind: DestinationKind;
  readonly name: string;
  readonly nodeUid: NodeUid;
  readonly lngLat: LngLat;
}

/** 地图服务区停靠点（建议/休息计划候选）。 @req REQ-NAV-025/036 @req REQ-MAP-025 @coords ats/ets2 */
export interface Stop {
  readonly nodeUid: NodeUid;
  readonly facilities: ReadonlySet<FacilityIcon>;
  readonly x: number;
  readonly y: number;
  readonly description: string;
}

// ============================================================================
// 15. 导航会话（服务端有状态协调；REQ-NAV-031..042）
// ============================================================================

/** 服务端活动路线（导航会话状态；line 为经纬度）。 @req REQ-NAV-031/032  @coords ats/ets2（坐标值见字段说明） */
export interface ActiveRoute {
  /** 驾驶顺序；最后一项为最终目的地。 */ readonly stops: readonly Destination[];
  /** 每段路线在 line 中的末端下标（停靠点的 on-road 点）。 */ readonly stopEnd: readonly number[];
  readonly traffic: readonly Readonly<{ idx: number; type: 'stop' | 'trafficLight' }>[];
  readonly destination: Destination;
  /** 完整路线折线。 @coords lngLat */ readonly line: readonly LngLat[];
  /** line 的经纬度米长度。 @units mapMeters */ readonly lineMetres: MapMeters;
  /** 每经纬度米的物理米（路线级校准）。 */ readonly physPerLine: number;
  /** 累计经纬度米。 @units mapMeters */ readonly cum: readonly MapMeters[];
  /** 路线沿线 150 物理米内的服务区（按路线顺序）。 */
  readonly onRoute: readonly Readonly<{ stop: Stop; index: number }>[];
  /** 每步在 line 中的起始下标。 */ readonly stepStart: readonly number[];
  readonly steps: readonly ActiveRouteStep[];
  /** 物理米（段和）。 @units physicalMeters */ readonly distance: PhysicalMeters;
  /** 真实秒。 @units realSeconds */ readonly duration: RealSeconds;
  /** 生成时刻（ms；用于缓存失效）。 */ readonly createdAt: number;
}

/** 服务端路线步骤（WS route 消息元素）。 @req REQ-NAV-041/054 */
export interface ActiveRouteStep {
  /** BranchType 数字字符串。 */ readonly direction: string;
  readonly banner?: string;
  /** @coords lngLat */ readonly lngLat: LngLat;
  /** 物理米。 @units physicalMeters */ readonly distance: PhysicalMeters;
  /** 真实秒。 @units realSeconds */ readonly duration: RealSeconds;
  readonly exit?: number;
  /** BranchType 数字字符串（thenHint）。 */ readonly then?: string;
  readonly lanes?: readonly Readonly<{ branches: readonly number[]; active?: number }>[];
}

/** 路线进度（投影结果）。 @req REQ-NAV-032  @coords ats/ets2（坐标值见字段说明） */
export interface RouteProgress {
  /** 物理米。 @units physicalMeters */ readonly offRouteMeters: PhysicalMeters;
  /** 物理米。 @units physicalMeters */ readonly remaining: PhysicalMeters;
  /** 真实秒（remaining×avg）。 @units realSeconds */ readonly eta: RealSeconds;
  /** 下一步下标。 */ readonly next: number;
  /** 到下一步起点的物理米。 @units physicalMeters */ readonly toNext: PhysicalMeters;
  /** 最近 line 段起点下标。 */ readonly nearestIndex: number;
}

/** 行程计划单点。 @req REQ-NAV-033 */
export interface TripPlanStop {
  readonly id: StopId;
  readonly name: string;
  readonly kind: DestinationKind;
  /** 1-based。 */ readonly n: number;
  /** 相对现在的游戏分钟。 @units gameMinutes */ readonly arriveMin: GameMinutes;
  /** 停留游戏分钟。 @units gameMinutes */ readonly stayMin: GameMinutes;
}
/** 行程计划（ETA/到达时刻）。 @req REQ-NAV-033 */
export interface TripPlan {
  readonly stops: readonly TripPlanStop[];
  /** 游戏分钟（不含终点停留）。 @units gameMinutes */ readonly totalMin: GameMinutes;
  /** 游戏分钟。 @units gameMinutes */ readonly driveMin: GameMinutes;
  /** 游戏分钟。 @units gameMinutes */ readonly waitMin: GameMinutes;
  /** 游戏分钟。 @units gameMinutes */ readonly stopMin: GameMinutes;
  readonly lights: number;
  readonly signs: number;
  /** 当前 ETA 校准系数（默认 1）。 */ readonly cal: number;
}

/** 时区信息。 @req REQ-NAV-034 */
export interface TimeZoneInfo {
  /** 相对 UTC 的分钟偏移（如 -420）。 */ readonly offset: number;
  readonly abbr: string;
}
/** 相对游戏时钟基准的位移。 @req REQ-NAV-034/035 */
export interface TimeZoneShift { readonly shift: number; readonly abbr: string; }

/** 交付时刻与窗口。 @req REQ-NAV-035 */
export interface DeliveryTiming {
  /** 当前游戏分钟。 @units gameMinutes */ readonly now: GameMinutes;
  /** 交付截止（绝对游戏分钟）。 @units gameMinutes */ readonly due: GameMinutes;
  /** 剩余分钟。 @units gameMinutes */ readonly dueIn: GameMinutes;
  /** 预计还需分钟。 @units gameMinutes */ readonly eta: GameMinutes | null;
  readonly etaSource: 'game' | 'dashlink' | null;
  /** 窗口起点（绝对游戏分钟）。 @units gameMinutes */ readonly earliest: GameMinutes | null;
  readonly earliestGuessed: boolean;
  readonly tz: Readonly<{ here: TimeZoneShift; dest: TimeZoneShift }>;
  /** dueIn−eta；>0=窗口关闭前有富余。 @units gameMinutes */
  readonly spare: GameMinutes | null;
  /** 窗口开启前提前量；>0=会早到。 @units gameMinutes */
  readonly early: GameMinutes | null;
}

/** 休息计划类型；权威声明见 protocol.ts（同义 wire 别名，本文件 re-export）。 @req REQ-NAV-036 */
/** 休息计划。 @req REQ-NAV-036 */
export interface RestPlan {
  readonly type: RestPlanType;
  readonly stop: Stop;
  /** 到该站点的游戏分钟。 @units gameMinutes */ readonly etaMin: GameMinutes;
  /** 英文可读说明（包含 fmtMin/realWaitText 输出）。 */ readonly detail: string;
}

/** 偏航/重规划原因。 @req REQ-NAV-040 */
export interface RerouteTrigger {
  readonly reason: 'offRoute' | 'jobChanged' | 'waypointAdded' | 'waypointRemoved' | 'modeChanged' | 'mapDataChanged';
  /** 触发时游戏分钟。 @units gameMinutes */ readonly atGameMinute?: GameMinutes;
}

/** 导航会话命令结果。 @req REQ-NAV-031 */
export interface NavigationCommandResult {
  readonly ok: boolean;
  /** 面向用户的错误文本（如 "No route found"）。 */ readonly error?: string;
}

/** 导航事件（供 WS/事件系统消费）。 @req REQ-NAV-054 */
export type NavigationEvent =
  | Readonly<{ type: 'routeChanged'; route: ActiveRoute | null }>
  | Readonly<{ type: 'arrived'; name: string; stop?: boolean }>
  | Readonly<{ type: 'notice'; text: string }>
  | Readonly<{ type: 'say'; text: string; urgent: boolean }>
  | Readonly<{ type: 'replanRequested'; trigger: RerouteTrigger }>
  | Readonly<{ type: 'mapDataChanged' }>;

/**
 * 导航会话（服务端有状态协调器；单线程事件循环串行调用，非线程安全）。
 * 负责：计划（waypoints/final/job）→ 排序 → 逐段规划 → ActiveRoute；
 * 遥测帧 → 进度/ETA/交付/休息/语音/偏航/到达/过站；命令 API。
 * @req REQ-NAV-031..042 @stateful
 */
export interface NavigationSession {
  // ---- 命令（HTTP 路由语义；返回 ok/error 由 API 层转 200/409） ----
  /** 添加目的地（add=中途停靠后重排；replace=替换最终目的地）。 @stateful @async @req REQ-NAV-031 */
  addDestination(dest: Destination, mode: 'add' | 'replace'): Promise<NavigationCommandResult>;
  /** 删除停靠点/自选终点（id='job' 表示关闭任务路线）。 @stateful @async */
  removeStop(id: StopId): Promise<NavigationCommandResult>;
  /** 清空路线（all=true 时连任务路线一起关闭）。 @stateful @async */
  clearRoute(all: boolean): Promise<NavigationCommandResult>;
  /** 设置/清除当前任务目的地。 @stateful */
  setJobDestination(destination: Destination | null): void;
  /** 设置路线模式并重规划。 @stateful @async */
  setRouteMode(mode: Mode): Promise<NavigationCommandResult>;
  /** 地图数据（DLC 集合）变化后重建（tiles 由地图域负责，本接口只重规划）。 @stateful @async @req REQ-NAV-029 */
  onMapDataChanged(): Promise<void>;

  // ---- 遥测驱动（每帧/定时调用） ----
  /** 处理一帧遥测：更新进度/校准 ETA/交付/休息/语音/偏航/到达。 @stateful @mutates @req REQ-NAV-032..040 */
  handleTelemetryFrame(telemetry: TruckTelemetry): void;

  // ---- 查询（只读快照） ----
  /** 当前活动路线（无则 null）。 @stateful */
  getActiveRoute(): ActiveRoute | null;
  /** 当前路线进度（无则 null）。 @stateful @cached（同一帧位置缓存） */
  getRouteProgress(): RouteProgress | null;
  /** 行程计划（无则 null）。 @stateful */
  getTripPlan(): TripPlan | null;
  /** 交付时刻（无任务/时间则 null）。 @stateful */
  getDeliveryTiming(): DeliveryTiming | null;
  /** 休息计划（无则 null）。 @stateful */
  getRestPlan(): RestPlan | null;

  // ---- 事件订阅 ----
  /** @stateful 返回取消订阅函数。 */
  subscribe(listener: (event: NavigationEvent) => void): () => void;
}

// ---- 导航算法的纯函数面（与 NavigationSession 解耦，便于 P3 单测/Go 移植） ----

/** 停靠点排序（纯函数；≤7 全排列，>7 最近邻+2-opt）。 @req REQ-NAV-031 @pure */
export interface StopOrdering {
  /** @pure @coords lngLat */
  orderStops(stops: readonly Destination[], final: Destination | null, from: LngLat | null): readonly Destination[];
}

/** 单腿规划（服务端语义：方向延续上一段到达方向，服务区单行翻转）。 @req REQ-NAV-031 @async */
export interface LegPlanner {
  /** @async @errors 无路线 → undefined。  @async @stateful（依赖 routing 缓存） */
  planLeg(previous: RouteWithLookup, toNodeUid: NodeUid, context: TruckRouteContext): Promise<RouteWithLookup | undefined>;
}

/** 路线进度计算（纯函数）。 @req REQ-NAV-032 @pure */
export interface ProgressCalculator {
  /** @pure @errors 路线 <2 点 → 零值进度。 @coords lngLat @units physicalMeters */
  computeProgress(route: ActiveRoute, truckLngLat: LngLat): RouteProgress;
}

/** 行程计划与 ETA 校准（纯函数；etaCal 由外部状态传入/返回）。 @req REQ-NAV-033 @pure */
export interface TripPlanner {
  /** @pure @units gameMinutes */
  tripPlan(
    route: ActiveRoute,
    progress: RouteProgress,
    eta: EtaSettings,
    restDurationMin: GameMinutes,
    etaCal: number,
  ): TripPlan;
  /**
   * 用游戏 GPS 时间校准 ETA（仅单停靠路线/未偏航/ours>=5 分钟/ratio∈(0.4,2.5)）。
   * @pure @returns 新 etaCal（未校准则返回原值）。
   @units realSeconds */
  calibrateEta(
    current: number,
    navTimeGameSeconds: RealSeconds,
    route: ActiveRoute,
    progress: RouteProgress,
    plan: TripPlan | null,
  ): number;
}

/** ETA 设置（导航相关子集）。 @req REQ-NAV-033 */
export interface EtaSettings extends EtaDefaults { }

/** 交付窗口计算（纯函数）。 @req REQ-NAV-035 @pure */
export interface DeliveryTimingCalculator {
  /** @pure @units gameMinutes @coords ats/ets2/lngLat
   *  @errors 无任务/无时间 → null。 */
  compute(input: Readonly<{
    job: JobState | null;
    nowGameMinutes: GameMinutes;
    navTimeGameSeconds: RealSeconds | undefined;
    navDistanceGameMeters: GameMeters | undefined;
    plan: TripPlan | null;
    route: ActiveRoute | null;
    windowHours: number;
    earliestByJobKey: GameMinutes | null;
    truckGameXZ: GameXZ | null;
    countries: ReadonlyMap<string, Country>;
    cities: ReadonlyMap<string, City>;
    companies: ReadonlyMap<NodeUid, CompanyItem>;
  }>): DeliveryTiming | null;
}

/** 休息计划计算（纯函数）。 @req REQ-NAV-036 @pure */
export interface RestPlanner {
  /** @pure @units gameMinutes @errors 无路线/无进度/无候选 → null。 */
  compute(input: Readonly<{
    settings: RestSettings;
    route: ActiveRoute | null;
    progress: RouteProgress | null;
    deliveryTiming: DeliveryTiming | null;
    restInGameMinutes: GameMinutes | undefined;
  }>): RestPlan | null;
  /** 游戏分钟→真实时间可读文本（local.scale 缺省 19）。 @pure @units gameMinutes */
  realWaitText(gameMin: GameMinutes, localScale: number | undefined): string;
  /** fmtMin：h=floor(m/60), mm=round(m%60) → '1 h 5 min' / '42 min'。 @pure @units gameMinutes */
  formatMinutes(m: GameMinutes): string;
}

/** 休息设置（导航相关子集）。 @req REQ-NAV-036 */
export interface RestSettings extends RestDefaults { }

/** 时区解析（纯函数）。 @req REQ-NAV-034 @pure */
export interface TimeZoneResolver {
  /** 最近城市→国家时区→secondary extents。 @pure @coords ats/ets2 */
  at(gameXZ: GameXZ, cities: ReadonlyMap<string, City>, countries: ReadonlyMap<string, Country>): TimeZoneInfo;
  /** offset−BASE_TZ_MIN。 @pure @coords ats/ets2 */
  localShift(gameXZ: GameXZ, cities: ReadonlyMap<string, City>, countries: ReadonlyMap<string, Country>): number;
}

/** 交叉口视图阈值与判定（纯函数；Go 版服务端只需提供数据，客户端可复用）。 @req REQ-NAV-041 @pure */
export interface JunctionViewCalculator {
  /** @pure 依据方向/车道/下一步距离判定是否值得放大与 busy。 */
  junctionInfo(nav: Readonly<{ next?: ActiveRouteStep; after?: ActiveRouteStep }> | null): JunctionInfo | null;
  /** @pure 依据速度/距离/阈值计算是否进入视图与目标 zoom。 */
  approach(input: Readonly<{
    info: JunctionInfo | null;
    toNextPhysicalM: PhysicalMeters;
    speedMps: SpeedMps;
    baseZoom: number;
    thresholds: JunctionSettings;
  }>): JunctionApproach | null;
}
/** junction 判定结果。 @req REQ-NAV-041 */
export interface JunctionInfo {
  readonly busy: boolean;
  readonly chained: boolean;
  /** 是否值得放大（junctionInfo 返回非 null 即 true 的细化）。 */ readonly actionable: boolean;
}
/** junction 触发结果。 @req REQ-NAV-041 */
export interface JunctionApproach {
  /** 到 maneuver 的秒数。 @units realSeconds */ readonly secs: RealSeconds;
  readonly approaching: boolean;
  /** 目标 zoom（未触发 → undefined）。 */ readonly targetZoom?: number;
  readonly vibrate: boolean;
  readonly showLanes: boolean;
  readonly banner: 'off' | 'near' | 'now';
  /** 进度条 0..1。 */ readonly progress: number;
}
/** junction 设置（导航相关子集）。 @req REQ-NAV-041 */
export interface JunctionSettings {
  readonly autoZoom: boolean;
  readonly leadSec: RealSeconds;
  readonly lanes: boolean;
  readonly vibrate: boolean;
}

/** 行程/交付进度条（纯函数）。 @req REQ-NAV-042 @pure */
export interface TripProgressCalculator {
  /** 行程进度 0..1（按最终目的地记忆总里程）。 @pure @units gameMeters */
  tripProgress(previous: Readonly<{ finalId: string; total: PhysicalMeters }> | null, destinationId: string, remainingPhysicalM: PhysicalMeters): Readonly<{ finalId: string; total: PhysicalMeters; value: number }>;
  /** 交付进度 0..1（计划里程 vs 剩余）。 @pure @units gameMeters */
  jobProgress(input: Readonly<{
    plannedGameKm: number | undefined;
    routeRemainingGameM: GameMeters | null;
    navDistanceGameM: GameMeters | undefined;
  }>): Readonly<{ value: number; leftM: GameMeters; plannedM: GameMeters }> | null;
}

// ============================================================================
// 16. 语音短语与时机（REQ-NAV-037/038/039）
// ============================================================================

/** 语音设置（导航相关子集）。 @req REQ-NAV-037/038 */
export interface VoiceSettings {
  readonly output: 'pc' | 'device' | 'off';
  readonly guidance: boolean;
  readonly stops: boolean;
  readonly suggestions: boolean;
  /** -10..10。 */ readonly rate: number;
  /** 0..100。 */ readonly volume: number;
  readonly pcVoice: string;
  /** 高速早呼距离（物理米）；默认 2000。 @units physicalMeters */ readonly earlyM: PhysicalMeters;
  readonly units: Units;
}

/** 语音输出 sink（PC TTS 或 WS say；实现见 REQ-PLAT/REQ-UIAPI）。 @req REQ-NAV-038 */
export interface VoiceOutput {
  /** @stateful 输出文本（urgent=打断当前播报）。 */
  speak(text: string, urgent: boolean): void;
}

/**
 * 短语生成（纯函数；结果为用户可听英文文本，P3 必须逐字匹配）。
 * @req REQ-NAV-037 @pure @threadsafe
 */
export interface SpokenPhraseGenerator {
  /** 距离短语（imperial/metric 分段规则）。 @pure @units physicalMeters */
  spokenDistance(m: PhysicalMeters, units: Units): string;
  /** 路名/路牌口语化（'I-5 N · Burlington' → 'I 5 North, Burlington'）。 @pure */
  spokenSign(text: string | undefined): string;
  /** 转向短语（含环岛第 N 出口；未知 → 'continue'）。 @pure @units exitIndex */
  spokenTurn(direction: BranchType, exit?: number): string;
  /** 车道短语（少于 2 条/无 active/全 active → ''）。 @pure @units lanes */
  spokenLanes(lanes: readonly Readonly<{ branches: readonly number[]; active?: number }>[] | undefined): string;
}

/** 语音动作（调度器输出）。 @req REQ-NAV-038 */
export interface VoiceCue {
  readonly text: string;
  readonly urgent: boolean;
}

/** 语音时机（有状态：去重/间隔/路线切换重置；返回 pure 的结果 + 新状态）。 @req REQ-NAV-038 @stateful */
export interface VoiceCueScheduler {
  /**
   * 依据进度/步骤/速度/设置决定本帧是否播报。
   * @stateful @mutates（spoken 集合/lastSpokenAt）@returns 需要播报的 cue（0..1 条）。
   */
  tick(input: Readonly<{
    progress: RouteProgress;
    route: ActiveRoute;
    speedMps: SpeedMps;
    offRoute: boolean;
    settings: VoiceSettings;
    phrases: SpokenPhraseGenerator;
  }>): VoiceCue | null;
  /** 路线切换时清空去重状态。 @stateful */
  reset(): void;
}

/** 语音编排（会话内使用；输出经 VoiceOutput）。 @req REQ-NAV-038/039 */
export interface VoiceGuidance {
  /** @stateful 处理一帧（内部调用 VoiceCueScheduler + 到达/过站语句）。 */
  onFrame(input: Readonly<{
    progress: RouteProgress;
    route: ActiveRoute;
    telemetry: TruckTelemetry;
    settings: VoiceSettings;
  }>): void;
  /** 立即播报（如 'Recalculating.'）。 @stateful */
  say(text: string, urgent: boolean): void;
}

// ============================================================================
// 17. 导航设置与聚合入口
// ============================================================================

/** 导航相关设置（默认值见常量/REQ；可被用户覆盖）。 @req REQ-NAV-031..041 */
export interface NavigationSettings {
  readonly units: Units;
  readonly routeMode: Mode;
  readonly autoRouteJob: boolean;
  readonly mapDlc: 'owned' | 'all';
  readonly rest: RestSettings;
  readonly eta: EtaSettings;
  readonly delivery: Readonly<{ windowHours: number }>;
  readonly junction: JunctionSettings;
  readonly voice: VoiceSettings;
}

/**
 * 导航域聚合入口：每个可替换实现面一个 provider。
 * Go 侧为结构体聚合（依赖注入）；P4 必须逐字段提供实现。
 * @req REQ-NAV-001..055 @req REQ-MAP-022..027/046..050
 */
export interface NavigationDomain {
  /** 按地图取投影（ATS/ETS2）。  @pure */
  projection(map: MapKind): ProjectionService;
  readonly geo: GeoMath;
  readonly scale: MapScale;
  readonly bearingCorrection: BearingCorrection;
  readonly mapLoader: MapDataLoader;
  readonly lookup: LookupService;
  readonly dlcGuard: DlcGuardPolicy;
  readonly routeKey: RouteKeyCodec;
  readonly routing: RouteSearchService;
  readonly costModel: RouteCostModel;
  readonly routes: RouteGenerationService;
  readonly routeGeometry: RouteGeometryService;
  readonly startDirection: StartDirectionService;
  readonly lineScoring: LineScoringService;
  readonly guidance: GuidanceService;
  readonly stepBuilderFactory: RouteStepBuilderFactory;
  readonly prefabManeuvers: PrefabManeuverCalculator;
  readonly laneGuidance: LaneGuidanceRefiner;
  readonly search: SearchService;
  readonly searchRequestFactory: SearchRequestFactory;
  readonly searchRanking: SearchRanking;
  readonly gameState: GameStateMapper;
  /** 每会话创建一个导航会话。  @stateful（每会话实例） */
  createSession(settings: NavigationSettings): NavigationSession;
  readonly routeEventDetectors: RouteEventDetectorFactory;
  readonly routeEventAlgorithms: RouteEventAlgorithms;
  readonly stopOrdering: StopOrdering;
  readonly progress: ProgressCalculator;
  readonly tripPlanner: TripPlanner;
  readonly deliveryTiming: DeliveryTimingCalculator;
  readonly restPlanner: RestPlanner;
  readonly timeZone: TimeZoneResolver;
  readonly junctionView: JunctionViewCalculator;
  readonly tripProgress: TripProgressCalculator;
  readonly phrases: SpokenPhraseGenerator;
  readonly voiceScheduler: VoiceCueScheduler;
}

// ============================================================================
// 18. 导航 WS 消息负载（与 REQ-NAV-054 对齐；HTTP 框架属 REQ-UIAPI）
// ============================================================================

/** WS state 导航子对象。 @req REQ-NAV-054 */
export interface NavStatePayload {
  /** 游戏米。 @units gameMeters */ readonly remaining: GameMeters;
  /** 游戏秒。 @units realSeconds */ readonly eta: RealSeconds;
  readonly next?: ActiveRouteStep;
  readonly after?: ActiveRouteStep;
  readonly nextIndex: number;
  /** 物理米。 @units physicalMeters */ readonly toNext: PhysicalMeters;
  readonly offRoute: boolean;
  readonly progressIndex: number;
  /** 0..1。 */ readonly progress: number;
}
/** WS state 消息（导航相关字段；其余字段见 REQ-UIAPI）。 @req REQ-NAV-054 */
export interface StateMessage {
  readonly type: 'state';
  /** 游戏时钟信息（tel.game 原样；含 scale/paused/time/timestamp/game.name）。 */
  readonly game: TruckTelemetry['game'];
  readonly paused: boolean;
  readonly lngLat: LngLat | null;
  readonly job: JobState | null;
  readonly clockTz: TimeZoneShift | null;
  readonly plan: TripPlan | null;
  readonly nav: NavStatePayload | null;
  readonly jobProgress: Readonly<{ value: number; leftM: GameMeters; plannedM: GameMeters }> | null;
  readonly timing: DeliveryTiming | null;
  readonly restPlan: (RestPlan & Readonly<{ lngLat: LngLat }>) | null;
}
/** WS pos 消息（每插件帧、内容变化时）。 @req REQ-NAV-054 */
export interface PosMessage {
  readonly type: 'pos';
  /** @coords lngLat */ readonly p: LngLat;
  /** 格网 heading（插件原始值，0..1）。 @units unitHeading */
  readonly h: UnitHeading;
  /** 修正后真方位角（REQ-BUG-2：gridBearing+γ；客户端 10Hz 回退/60Hz 路径使用）。可选以兼容旧消息。 */
  readonly trueBearing?: BearingDegrees;
  /** m/s。 @units mps */ readonly v: SpeedMps;
}
/** WS route 消息（routeForClient；null=清路）。 @req REQ-NAV-054 */
export interface RouteClientPayload {
  readonly destination: Readonly<{ id: StopId; kind: DestinationKind; name: string; lngLat: LngLat; n: number; final: boolean }>;
  readonly stops: readonly Readonly<{ id: StopId; kind: DestinationKind; name: string; lngLat: LngLat; n: number; final: boolean }>[];
  readonly hasJob: boolean;
  readonly finalIsJob: boolean;
  /** @coords lngLat */ readonly line: readonly LngLat[];
  readonly steps: readonly ActiveRouteStep[];
  /** 游戏米。 @units gameMeters */ readonly distance: GameMeters;
  /** 游戏秒。 @units realSeconds */ readonly duration: RealSeconds;
}
export interface RouteMessage { readonly type: 'route'; readonly route: RouteClientPayload | null; }
export interface ArrivedMessage { readonly type: 'arrived'; readonly name: string; readonly stop?: boolean; }
export interface SayMessage { readonly type: 'say'; readonly text: string; readonly urgent: boolean; readonly rate: number; readonly volume: number; }
export interface NoticeMessage { readonly type: 'notice'; readonly text: string; }
export interface MapDataMessage { readonly type: 'mapdata'; }

/** 导航相关 WS 消息联合。 @req REQ-NAV-054 */
export type NavigationServerMessage =
  | StateMessage | PosMessage | RouteMessage | ArrivedMessage | SayMessage | NoticeMessage | MapDataMessage;
