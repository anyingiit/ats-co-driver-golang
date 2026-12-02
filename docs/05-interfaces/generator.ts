/**
 * 05-interfaces/generator.ts — 打图 generator 域接口定义（P2-W2f 草案）
 *
 * 目的
 * ----
 * 用语言中立的 TypeScript 声明表达 ATS Co-Driver「打图 generator」全部可观察功能面，
 * 作为 P2 TS 重实现与 P3/P4 Go 实现的唯一接口契约。Go 侧接口必须能由本文件机械翻译
 * （一一对应，见 INTERFACE-MAP-GEN.md §5 翻译表）。
 *
 * 覆盖
 * ----
 * - REQ-GEN-001..105（全部打图需求；见 docs/refactor/04-requirements/REQ-GEN.md）
 * - 12 个 CLI 子命令：map / data-subset / prefab-curves / ets2-villages / extra-labels /
 *   footprints / contours / achievements / spritesheet / graph / roundabouts / search
 * - 图构建（generateGraph 全阶段）、GeoJSON 装配、roundabouts 分析、spritesheet 打包
 *
 * 域边界（互链，不重复声明）
 * --------------------------
 * - 产物 schema（{ats,ets2}.geojson 8 类 feature、{map}-graph.json、sprites）权威 =
 *   REQ-MAP-003..019；本文件 §8 声明生成器侧 Feature 输出类型，字段与 REQ-MAP 一致。
 * - parser 输入 JSON 的生成语义与文件清单权威 = REQ-PARSER；本文件 §3 声明 generator
 *   消费侧的中立数据模型（等价于 parser 输出结构；线上 hex bigint 格式见 §2.5）。
 * - graph 的消费/routing 语义权威 = REQ-NAV；本文件 §7 只声明生成侧边语义。
 * - libs/map 纯函数由 libs/map 接口域提供；本文件 §11 只声明 generator 依赖面签名。
 *
 * 约定（所有接口/方法/纯函数均按此标注）
 * --------------------------------
 * - @req <REQ ID>       需求条目（REQ-GEN-NNN，或引用 REQ-MAP/PARSER/NAV）
 * - @units <unit>       数值单位：gameMeters、lngLatDegrees、radians、mph、mps、seconds、pixels、count
 * - @coords <space>     坐标系：game（游戏平面 x,y，game unit）、lngLat（WGS84 [lng,lat] 度）
 * - @pure               纯函数：同输入同输出、无副作用、可并发
 * - @stateful           有内部状态：调用顺序影响结果（Go struct 方法 + 生命周期）
 * - @mutates            修改参数或内部集合（与 @stateful 同现或注明）
 * - @async              异步（Go 返回 (T, error) 且首参 context.Context）
 * - @threadsafe         Go 侧可并发调用；未标注则调用方串行化
 * - @deterministic      输出仅由输入决定（字节级）；时间/随机/环境不影响产物
 * - @errors              显式错误条件；其余按「非法输入=error、未找到=零值/空集合」
 * - @owning-req <...>   该类型/常量的权威需求域（避免重复定义）
 *
 * 类型映射（Go，详见 INTERFACE-MAP-GEN.md §5）
 * -------------------------------
 * - bigint（uid）        → uint64；JSON/文件线上为小写十六进制字符串（无 0x）
 * - ReadonlyMap<K,V>     → map[K]V（调用方约定只读）
 * - ReadonlySet<T>       → map[T]struct{}
 * - readonly T[]         → []T（调用方约定不修改）
 * - string 字面量联合     → type X string + 常量
 * - numeric enum         → int 常量（值即线上/文件值）
 * - Promise<T>           → (T, error)
 * - Result<T>（判别联合） → (T, error)；错误码用 CliError.code
 * - (a: A) => B          → func(A) B（无闭包状态时）
 * - undefined            → 零值/指针；区分「无」与「零值」处标注 optional（?）
 *
 * 不做的事情
 * ----------
 * - 不声明 parser 的 .scs/SII 解析（REQ-PARSER）；只消费其输出 JSON。
 * - 不声明服务端瓦片生成/HTTP/DLC mounted 检测（REQ-MAP/REQ-UIAPI）；只输出文件。
 * - 不声明 launcher 打图流水线编排（REQ-LAUNCH）；只声明命令级入口与退出码。
 * - 不引入 Node/浏览器专有类型（fs/child_process/Buffer/Jimp 均为中立端口抽象）。
 */

// ============================================================================
// 0a. 共享 map/parser JSON 数据契约 — ADR-009：map-data.ts 唯一权威（re-export，不重复声明）
// ----------------------------------------------------------------------------
// 依据：INTERFACE-MAP-MAPDATA.md（ADR-009/Q-IF-01；52 个 generator 重叠类型）、
//       INTERFACE-INDEX.md §4.4。generator 只保留自身算法/CLI/输出视图类型。
// 本块类型不重复标注 @req：字段需求由 map-data.ts 的 REQ-PARSER/REQ-MAP 标注；
// 本文件的 @req 仅覆盖 generator 特有行为（REQ-GEN-*）。
// ============================================================================

import {
  ItemType,
  MapAreaColor,
  MapOverlayType,
  SpawnPointType,
  TrafficSemaphoreType,
} from './map-data';
import type {
  JsonValue,
  MapKind,
  ItemUid,
  NodeUid,
  Radians,
  Degrees,
  GameMeters,
  LaneSpeedClass,
  RoadType,
  FacilityIcon,
  MapDataKey,
  MapDataSubset,
  WithToken,
  WithPath,
  CityArea,
  City,
  Country,
  Cargo,
  FerryConnection,
  Ferry,
  FerryItem,
  MileageTarget,
  RoadLook,
  SignDescription,
  ModelDescription,
  Route,
  Achievement,
  NavCurve,
  RoadMapPoint,
  PolygonMapPoint,
  MapPoint,
  PrefabDescription,
  Node,
  Road,
  Prefab,
  CompanyItem,
  Model,
  Sign,
  Trigger,
  Cutscene,
  MapArea,
  Building,
  Curve,
  TrajectoryItem,
  LabeledPoi,
  Poi,
  MapData,
  DlcGuard,
  Company as CompanyDef,
  ElevationSample as ElevationPoint,
} from './map-data';

export {
  ItemType,
  MapAreaColor,
  MapOverlayType,
  SpawnPointType,
  TrafficSemaphoreType,
} from './map-data';
export type {
  JsonValue,
  MapKind,
  ItemUid,
  NodeUid,
  Radians,
  Degrees,
  GameMeters,
  LaneSpeedClass,
  RoadType,
  FacilityIcon,
  MapDataKey,
  MapDataSubset,
  WithToken,
  WithPath,
  CityArea,
  City,
  Country,
  Cargo,
  FerryConnection,
  Ferry,
  FerryItem,
  MileageTarget,
  RoadLook,
  SignDescription,
  ModelDescription,
  Route,
  Achievement,
  NavCurve,
  RoadMapPoint,
  PolygonMapPoint,
  MapPoint,
  PrefabDescription,
  Node,
  Road,
  Prefab,
  CompanyItem,
  Model,
  Sign,
  Trigger,
  Cutscene,
  MapArea,
  Building,
  Curve,
  TrajectoryItem,
  LabeledPoi,
  Poi,
  MapData,
  DlcGuard,
  Company as CompanyDef,
  ElevationSample as ElevationPoint,
} from './map-data';

// ============================================================================
// 0c. 共享 graph/roundabouts 产物契约 — navigation.ts 唯一权威（re-export，不重复声明）
// ----------------------------------------------------------------------------
// 判定（IF-IDX-27 / task-68）：graph/roundabouts JSON schema（Neighbor/Neighbors/ServiceArea/
// GraphData/RoundaboutExit/RoundaboutDesc）由导航消费定义，权威在 navigation.ts（REQ-MAP-016..018/
// REQ-NAV-002/021）；Direction 为 RouteKey/Neighbor 共用线格式（REQ-NAV-001/REQ-MAP-017），
// MPH_TO_MPS 为 graph duration 换算常量（REQ-MAP-017），DlcGuardCatalog 为 DLC 过滤目录
// （REQ-MAP-026）——三者均由 navigation.ts 声明，generator 只消费。
// generator 保留的派生视图：DlcGuardCatalogView（方法视图，§14）。
// 本块类型不重复标注 @req：需求覆盖在 navigation.ts（REQ-NAV/REQ-MAP）；本文件 @req 只覆盖
// generator 特有行为（REQ-GEN-*）。
// ============================================================================

import type {
  Direction,
  Neighbor,
  Neighbors,
  ServiceArea,
  GraphData,
  RoundaboutExit,
  RoundaboutDesc,
} from './navigation';

export { MPH_TO_MPS } from './navigation';
export type {
  Direction,
  Neighbor,
  Neighbors,
  ServiceArea,
  GraphData,
  RoundaboutExit,
  RoundaboutDesc,
  DlcGuardCatalog,
} from './navigation';

// ============================================================================
// 0d. 共享基础/宿主/地图视图契约 — libs.ts/platform.ts/map.ts 权威（re-export 或改名视图）
// ----------------------------------------------------------------------------
// C2 收尾（task-72）：generator 原与 libs/map/platform/build/protocol 的 12 个重名处置：
// - libs 权威 re-export：FileSource/FocusOptions/ForceSecretOverride/MappedData/LngLat/Seconds
//   （Seconds = libs.RealSeconds 别名）、GeoJsonFeatureCollection（generator 的类型化集合改名
//   GeneratorGeoJsonFeatureCollection；公开符号 GeoJsonFeatureCollection 保留 libs 权威版本）
// - map 权威 re-export：SPRITE_PIXEL_RATIO（值）、MapGeoJsonConverter（GeoJSON 装配算法面）
// - platform 权威：FileSystemPort/ProcessRunner 语义不同（同步 vs 异步/方法集不同），generator
//   保留窄接口并改名 GeneratorFileSystemPort/GeneratorProcessRunner（适配器见 platform.ts）
// - map 权威 re-export：GeneratorExitCode（map.ts §5 GeneratorCliContract；REQ-MAP-020）——原本地枚举删除；
// 本块类型不重复标注 @req：需求覆盖在权威文件（REQ-LIB/REQ-PLAT/REQ-MAP）。
// ============================================================================

import type { FileSource, FocusOptions, ForceSecretOverride, MappedData, LngLat } from './libs';
import type { GeneratorExitCode, MapGeoJsonConverter } from './map';

export type { FileSource, FocusOptions, ForceSecretOverride, MappedData, LngLat } from './libs';
export type { RealSeconds as Seconds } from './libs';
export type { GeoJsonFeatureCollection } from './libs';
export type { GeneratorExitCode, MapGeoJsonConverter } from './map';
export { SPRITE_PIXEL_RATIO } from './map';

// ============================================================================
// 0b. 单位/坐标/标量别名（Go 侧 float64/uint64 + 参数名后缀）
// ============================================================================

/** WGS84 经纬度 [lng, lat]（度）。 @req REQ-GEN-016 @coords lngLat @units lngLatDegrees */
/** 游戏平面坐标 [x, y]（x=东，y=北；game unit）。 @req REQ-GEN-016 @coords game @units gameMeters */
export type GameXY = readonly [x: number, y: number];
/** 游戏平面点对象。 @req REQ-GEN-016 @coords game */
export interface GamePoint { readonly x: number; readonly y: number; }
/** 英里/小时。 @req REQ-GEN-034 @units mph */
export type MilesPerHour = number;
/** 米/秒。 @req REQ-GEN-034 @units mps */
export type MetersPerSecond = number;
/** 秒。 @req REQ-GEN-034 @units seconds */
/** 像素。 @req REQ-GEN-097 @units pixels */
export type Pixels = number;

// ============================================================================
// 1. 枚举与字面量（值即文件/外部契约；Go 用常量）
// ============================================================================


/** 地图物品类型（与 parser JSON / REQ-MAP 一致）。 @req REQ-MAP-003 */
/** 地图面颜色索引（zIndex 权重见 REQ-GEN-101）。 @req REQ-GEN-055 @req REQ-MAP-004 */



/** prefab spawn point 类型（设施/出入口相关值）。 @req REQ-GEN-031 */
/** map 面绘制类型。 @req REQ-MAP-004 */
/** 交通信号灯类型（parser 输出透传）。 */
/** 12 个子命令名（顺序即 CLI 注册顺序）。 @req REQ-GEN-001 */
export type CommandName =
  | 'map' | 'data-subset' | 'prefab-curves' | 'ets2-villages' | 'extra-labels'
  | 'footprints' | 'contours' | 'achievements' | 'spritesheet' | 'graph'
  | 'roundabouts' | 'search';
/** 子命令列表（含顺序）。 @req REQ-GEN-001 */
export declare const COMMANDS: readonly CommandName[];

/** graph 命令输出模式。 @req REQ-GEN-018 */
export type GraphOutputMode = 'graph' | 'demo';
/** graph debug 过滤类型。 @req REQ-GEN-018 @req REQ-GEN-049 */
export type DebugType = 'overview' | 'detail';
/** 输出文件类型（map/contours/footprints --type）。 @req REQ-GEN-017/022/023 */
export type MapOutputType = 'pmtiles' | 'geojson' | 'mbtiles';
/** 环岛 turning 方向诊断。 @req REQ-GEN-092 */
export type TurningDirection = -1 | 0 | 1;

/** 命令级错误类别（Go error 包装；不改变退出码语义）。 @req REQ-GEN-006 */
export type CliErrorKind =
  | 'invalid-arguments' | 'missing-input-files' | 'unknown-focus-city'
  | 'unsupported-map' | 'inconsistent-data' | 'external-tool-failed' | 'io-failure';

/** dryRun 语义矩阵键（REQ-GEN-005）：命令 → dryRun 行为。 @req REQ-GEN-005 */
export type DryRunPolicy = 'skip-writes' | 'debug-only' | 'ignored-defect';
/** 命令 dryRun 行为表（footprints=ignored-defect 为已知缺陷）。 @req REQ-GEN-005 */
export declare const DRY_RUN_POLICIES: Readonly<Record<CommandName, DryRunPolicy>>;

// ============================================================================
// 2. 契约常量（值即需求；Go 侧 const / var）
// ============================================================================

// ----- 2.1 全局/输入 -----
/** 地图扇区边长（game unit）。 @req REQ-GEN-032 @req REQ-GEN-085 @units gameMeters */
export declare const SECTOR_SIZE: 4000;
/** nodes focus 额外 padding。 @req REQ-GEN-010 @units gameMeters */
export declare const FOCUS_NODE_PADDING: 1000;
/** mapAreas focus 额外 padding。 @req REQ-GEN-010 @units gameMeters */
export declare const FOCUS_MAP_AREA_PADDING: 200;
/** 默认 focus 半径。 @req REQ-GEN-003 @units gameMeters */
export declare const DEFAULT_FOCUS_RADIUS: 5000;
/** data-subset version 文件名后缀。 @req REQ-GEN-026 */
export declare const VERSION_FILE_SUFFIX: '-version.txt';

// ----- 2.2 序列化/精度 -----
/** GeoJSON 坐标小数位。 @req REQ-GEN-016 */
export declare const GEOJSON_DECIMAL_POINTS: 4;
/** graph distance 序列化小数位。 @req REQ-GEN-015 */
export declare const GRAPH_DISTANCE_DECIMALS: 2;
/** hex 基数（BigInt toJSON）。 @req REQ-GEN-009 @req REQ-GEN-015 */
export declare const BIGINT_RADIX: 16;

// ----- 2.3 graph 构建 -----
/** ETS2 km/h→mph 系数。 @req REQ-GEN-034 */
export declare const ETS2_KMH_TO_MPH: 0.6213712;
/** 缺省限速（mph）。 @req REQ-GEN-034 */
export declare const DEFAULT_SPEED_LIMIT_MPH: 30;
/** country 回退 id。 @req REQ-GEN-034 */
export declare const FALLBACK_COUNTRY_ID: 1;
/** dead-end/coalesce 端点距离阈值。 @req REQ-GEN-038 @req REQ-GEN-058 @units gameMeters */
export declare const ENDPOINT_MATCH_DISTANCE: 2.5;
/** nudgeAdjacentEnds 距离阈值。 @req REQ-GEN-058 @units gameMeters */
export declare const NUDGE_DISTANCE: 1;
/** prefab road 类型推断 quadtree 半径。 @req REQ-GEN-062 @units gameMeters */
export declare const PREFAB_ROAD_SEARCH_RADIUS: 2;
/** prefab road 连接节点最大距离。 @req REQ-GEN-062 @units gameMeters */
export declare const PREFAB_ROAD_NODE_DISTANCE: 10;
/** augmentWithRoadContext 节点匹配阈值。 @req REQ-GEN-063 @units gameMeters */
export declare const PREFAB_CONTEXT_DISTANCE: 2;
/** augmentWithRoadContext offset 差异阈值。 @req REQ-GEN-063 @units gameMeters */
export declare const PREFAB_OFFSET_DELTA: 1;
/** Lamar, CO hack 固定 uid（usa）。 @req REQ-GEN-040 */
export declare const LAMAR_FROM_NODE_UID: bigint;
/** Lamar, CO hack 目标 uid。 @req REQ-GEN-040 */
export declare const LAMAR_TO_NODE_UID: bigint;
/** Lamar hack 距离（game unit）与 dlcGuard。 @req REQ-GEN-040 */
export declare const LAMAR_DISTANCE: 32;
export declare const LAMAR_DLC_GUARD: 13;

// ----- 2.4 roundabouts -----
/** 环岛初筛圆度阈值。 @req REQ-GEN-092 */
export declare const ROUNDABOUT_CIRCULARITY_THRESHOLD: 0.35;
/** 环岛 final turning 阈值。 @req REQ-GEN-092 */
export declare const ROUNDABOUT_TURNING_THRESHOLD: 0.79;
/** 环岛平均半径上限（game unit）。 @req REQ-GEN-092 @units gameMeters */
export declare const ROUNDABOUT_MAX_MEAN_RADIUS: 70;
/** 环岛 aspect 允许区间。 @req REQ-GEN-092 */
export declare const ROUNDABOUT_ASPECT_MIN: 0.7;
export declare const ROUNDABOUT_ASPECT_MAX: 1.3;
/** meanRadiusScore 阈值与衰减。 @req REQ-GEN-088 @units gameMeters */
export declare const MEAN_RADIUS_THRESHOLD: 70;
export declare const MEAN_RADIUS_DECAY: 10;
/** aspectRatioScore sigma。 @req REQ-GEN-088 */
export declare const ASPECT_RATIO_SIGMA: 0.1;
/** 环岛退出角偏移（弧度）。 @req REQ-GEN-091 @units radians */
export declare const ROUNDABOUT_EXIT_ANGLE_OFFSET: number;
/** composite cycle 长度范围。 @req REQ-GEN-094 */
export declare const COMPOSITE_CYCLE_MIN_LEN: 4;
export declare const COMPOSITE_CYCLE_MAX_LEN: 30;
/** composite 聚类半径 km 与阈值。 @req REQ-GEN-093/095 */
export declare const COMPOSITE_CLUSTER_RADIUS_KM: 4;
export declare const COMPOSITE_CIRCULARITY_THRESHOLD: 0.35;
export declare const COMPOSITE_SCORE_PASS_THRESHOLD: 0.55;
export declare const COMPOSITE_SCORE_SUSPECT_THRESHOLD: 0.65;
/** T/X 交叉 prefab 角度容差（radians）。 @req REQ-GEN-093 @units radians */
export declare const TX_BRANCH_TOLERANCE: number;

// ----- 2.5 map 转换 -----
/** 双车道拆分车道宽。 @req REQ-GEN-057 @units gameMeters */
export declare const LANE_WIDTH: 4.5;
/** coalescing 车道差容差。 @req REQ-GEN-059 */
export declare const COALESCE_LANE_TOLERANCE: 1;
/** 城市 NaturalEarth 回退 scaleRank。 @req REQ-GEN-065/066 */
export declare const DEFAULT_CITY_SCALE_RANK: 10;
/** ferry 名称分隔符。 @req REQ-GEN-069 */
export declare const FERRY_NAME_SEPARATOR: ' – ';
/** ferry 名称排序左上角坐标。 @req REQ-GEN-069 */
export declare const FERRY_UPPER_LEFT: GameXY;
/** ferry spline 特殊跳过点。 @req REQ-GEN-069 */
export declare const FERRY_TROUBLESOME_POINT: GameXY;
/** ATS 出口牌 side board 文本上限。 @req REQ-GEN-072 */
export declare const EXIT_TEXT_MAX_ITEMS_FOR_SIDE_BOARD: 3;

// ----- 2.6 spritesheet -----
/** road shield 最小尺寸（正方形）。 @req REQ-GEN-097 @units pixels */
export declare const SPRITE_SHIELD_MIN_SIZE: 64;
/** 缩小目标宽度。 @req REQ-GEN-097 @units pixels */
export declare const SPRITE_SHIELD_TARGET_WIDTH: 64;
/** 白底判定像素值（RGBA uint32）。 @req REQ-GEN-097 */
export declare const SPRITE_WHITE_PIXEL: 4294967295;
/** pixelRatio（@2x）。 @req REQ-GEN-098 */
/** spritesheet 固定资源文件名列表。 @req REQ-GEN-097 */
export declare const SPRITE_RESOURCE_FILES: readonly string[];

// ----- 2.7 输出文件名（REQ-GEN §14） -----
/** 输出文件名生成器（gamePrefix = usa→ats / europe→ets2）。 @req REQ-GEN §14 */
export interface OutputNames {
  /** @pure */ geojsonMapFilename(map: MapKind): string;
  /** @pure */ graphFilename(map: MapKind): string;
  /** @pure */ demoGraphFilename(map: MapKind): string;
  /** @pure */ graphDebugFilename(): string;
  /** @pure */ roundaboutsFilename(map: MapKind): string;
  /** @pure */ achievementsFilename(map: MapKind): string;
  /** @pure */ contoursFilename(map: MapKind): string;
  /** @pure */ footprintsFilename(map: MapKind): string;
  /** @pure */ prefabCurvesFilename(map: MapKind): string;
  /** @pure */ searchFilename(map: MapKind): string;
  /** @pure */ ets2VillagesFilename(): string;
  /** @pure */ extraLabelsGeojsonFilename(): string;
  /** @pure */ extraLabelsJsonFilename(): string;
  /** @pure */ spritesPngFilename(): string;
  /** @pure */ spritesJsonFilename(): string;
  /** @pure */ dataSubsetFilename(map: MapKind, key: string): string;
}
/** 文件名规则（固定；见 REQ-GEN §14）。 @req REQ-GEN §14 */
export declare const OUTPUT_NAMES: OutputNames;

// ============================================================================
// 3. generator 特有数据视图（parser JSON 类型已 re-export 自 map-data.ts；见文件头 §0）
// ============================================================================

/** prefab description + token/path（generator 消费视图；字段见 map-data.PrefabDescription）。 @req REQ-GEN-008 */
export type PrefabDescriptionWithMeta = WithToken<WithPath<PrefabDescription>>;

/** divider 联合。 */
export type DividerItem = Building | Curve;

/** 带 map 的内存数据（parser JSON → 只读 Map/数组）。 @req REQ-GEN-013 */


// ============================================================================
// 4. MappedDataLoader：输入读取/hex 转换/focus/过滤（REQ-GEN-008..013）
// ============================================================================

/** focus 选项（REQ-GEN-003/010）。 @req REQ-GEN-003 @units gameMeters */

/** forceSecret override（REQ-GEN-012）。 @req REQ-GEN-012 */


/** 输入读取选项。 @req REQ-GEN-008..012 */
export interface LoadOptions {
  /** 命令声明的 mapDataKeys；cities/companies 总会被额外读取。 @req REQ-GEN-008 */
  readonly mapDataKeys: readonly MapDataKey[];
  /** 是否纳入 hidden roads/prefabs（--includeHidden）。 @req REQ-GEN-011 */
  readonly includeHiddenRoadsAndPrefabs?: boolean;
  /** focus 过滤。 @req REQ-GEN-010 */
  readonly focus?: FocusOptions;
  /** 可选 forceSecret overrides JSON 文件路径。 @req REQ-GEN-012 */
  readonly dataOverridesPath?: string;
}

/** 文本文件源（dir/zip 的中立抽象）。 @req REQ-GEN-008 */


/** parser JSON 数组读取器（按 key 读 `<map>-<key>.json`）。 @req REQ-GEN-008 @errors io-failure */
export interface ParserJsonReader {
  /** @pure @errors io-failure */ readArray<T>(source: FileSource, filename: string): readonly T[];
}

/** hex bigint 编解码（纯函数；REQ-GEN-009）。 @req REQ-GEN-009 */
export interface HexCodec {
  /** @pure @errors invalid-arguments（非 /^[0-9a-f]+$/） */ decode(hex: string): bigint;
  /** @pure 小写 hex、无 0x 前缀 */ encode(value: bigint): string;
  /** @pure 递归转换约定字段（uid/*Uid/*Uids）为 bigint（parser JSON 读取用） */
  decodeJson(json: unknown): unknown;
}

/** 输入加载器（IO 副作用；确定性）。 @req REQ-GEN-008..013 @stateful @threadsafe(false) */
export interface MappedDataLoader {
  /** 读取 `<inputDir>/<map>-<key>.json` → bigint 转换 → focus 过滤 → 引用裁剪 → 公司一致性 → forceSecret；
   *  返回只读 MappedData。
   *  @req REQ-GEN-008..013
   *  @errors missing-input-files | unknown-focus-city | invalid-arguments | io-failure @stateful */
  load(inputDir: string, map: MapKind, options: LoadOptions): MappedData;
}

// ============================================================================
// 5. Serialization：输出格式与文件/进程端口（REQ-GEN-014..016、REQ-GEN-015）
// ============================================================================


/** GeoJSON 几何（generator 产出类型）。 @req REQ-MAP-003 */
export type GeoJsonGeometry =
  | { readonly type: 'Point'; readonly coordinates: LngLat }
  | { readonly type: 'LineString'; readonly coordinates: readonly LngLat[] }
  | { readonly type: 'MultiLineString'; readonly coordinates: readonly (readonly LngLat[])[] }
  | { readonly type: 'Polygon'; readonly coordinates: readonly (readonly LngLat[])[] }
  | { readonly type: 'MultiPolygon'; readonly coordinates: readonly (readonly (readonly LngLat[])[])[] };
/** GeoJSON feature。 @req REQ-MAP-003 */
export interface GeoJsonFeature<P = JsonValue> {
  readonly type: 'Feature';
  readonly id?: string | number;
  readonly properties: P;
  readonly geometry: GeoJsonGeometry;
}
/** GeoJSON FeatureCollection。 @req REQ-MAP-003 */
export interface GeneratorGeoJsonFeatureCollection<P = JsonValue> {
  readonly type: 'FeatureCollection';
  readonly features: readonly GeoJsonFeature<P>[];
}

/** 环岛文件数据（{map}-roundabouts.json）。 @req REQ-GEN-020/096 */
export interface RoundaboutsData {
  readonly prefabTokens: ReadonlySet<string>;
  readonly descs: readonly RoundaboutDesc[];
}

/** 序列化策略常量/函数（纯函数；Go 侧为 const + func）。 @req REQ-GEN-014..016 @deterministic */
export interface SerializationPolicy {
  /** @pure GeoJSON 坐标 → 4 位小数的 WGS84（按 map 投影）。 @req REQ-GEN-016 @units count */
  normalizeFeature(map: MapKind, feature: GeoJsonFeature, decimalPoints: number): GeoJsonFeature;
  /** @pure Neighbor.distance → Number(toFixed(2))。 @req REQ-GEN-015 @units gameMeters */
  roundDistance(distance: GameMeters): number;
  /** @pure bigint → 小写 hex（无 0x）；其余值保持中立 JSON 语义。 @req REQ-GEN-015 */
  toJsonValue(value: unknown): JsonValue;
}

/** 文本/字节文件系统端口（Node fs / Go os 的抽象；无平台分支）。 @req REQ-GEN-014 @errors io-failure */


/** 外部进程端口（tippecanoe）。 @req REQ-GEN-017/022/023 @errors external-tool-failed */


/** 日志端口（consola 语义：级别/hex bigint 渲染；文本非严格契约）。 @req REQ-GEN-007 */
export interface LogSink {
/** @stateful */
  debug(...args: readonly unknown[]): void;
/** @stateful */
  log(...args: readonly unknown[]): void;
/** @stateful */
  info(...args: readonly unknown[]): void;
/** @stateful */
  warn(...args: readonly unknown[]): void;
/** @stateful */
  error(...args: readonly unknown[]): void;
/** @stateful */
  success(...args: readonly unknown[]): void;
/** @stateful */
  start(...args: readonly unknown[]): void;
/** @stateful */
  fail(...args: readonly unknown[]): void;
  /** @pure */ successMessage(message: string): string;
}
/** 进度条端口（cli-progress 语义；非 TTY 必须降级不崩溃）。 @req REQ-GEN-007 */
export interface ProgressSink {
  /** @stateful 开始；total = 单位数 */ start(message: string, total: number): void;
  /** @stateful 递增 1 */ increment(): void;
  /** @stateful 停止/清理 */ stop(): void;
}

/** 生成器文件系统窄端口（同步；适配 platform.FileSystemPort，见 §0d）。 @req REQ-GEN-014 @errors io-failure */
export interface GeneratorFileSystemPort {
  /** @pure */ exists(path: string): boolean;
  /** @pure @errors io-failure */ readText(path: string): string;
  /** @pure @errors io-failure */ readBytes(path: string): Uint8Array;
  /** @stateful @errors io-failure（父目录不存在则失败；由命令先 mkdirp） */ writeText(path: string, text: string): void;
  /** @stateful @errors io-failure */ writeBytes(path: string, bytes: Uint8Array): void;
  /** @stateful @errors io-failure */ mkdirp(path: string): void;
  /** @stateful @errors io-failure */ copyFile(from: string, to: string): void;
  /** @stateful @errors io-failure */ rename(from: string, to: string): void;
  /** @stateful @errors io-failure */ remove(path: string): void;
  /** @pure 系统临时目录（os.tmpdir()/go os.TempDir()） */ tempDir(): string;
}

/** 外部进程窄端口（tippecanoe；适配 platform.ProcessRunner）。 @req REQ-GEN-017/022/023 @errors external-tool-failed */
export interface GeneratorProcessRunner {
  /** @stateful @units count @errors external-tool-failed（非零退出/不存在） */
  run(command: string, args: readonly string[]): { readonly exitCode: number; readonly stdout: string; readonly stderr: string };
}

/** 输出写盘器（REQ-GEN-014/015）。 @req REQ-GEN-014/015 @deterministic @errors io-failure */
export interface OutputWriter {
  /** GeoJSON 逐行格式（固定 5 行骨架 + 每 feature 一行）。 @req REQ-GEN-014 @stateful */
  writeFeatureCollection(path: string, collection: GeneratorGeoJsonFeatureCollection): void;
  /** JSON.stringify(array, null, 2)。 @req REQ-GEN-015 @stateful */
  writeArrayFile(path: string, values: readonly unknown[]): void;
  /** graph JSON（distance 2 位、Set→数组、Map→entries、bigint→hex）。 @req REQ-GEN-015 @stateful */
  writeGraphFile(path: string, data: GraphData): void;
  /** roundabouts JSON（同上规则）。 @req REQ-GEN-015 @stateful */
  writeRoundaboutsFile(path: string, data: RoundaboutsData): void;
}

// ============================================================================
// 6. GeneratorCli：12 子命令注册/参数模型/校验/退出码/端口（REQ-GEN-001..007、017..028）
// ============================================================================

/** CLI 错误（Go error 载体；code 决定退出码/诊断）。 @req REQ-GEN-006 */
export interface CliError {
  readonly kind: CliErrorKind;
  readonly message: string;
  /** 关联文件/参数（可选，用于诊断） */
  readonly paths?: readonly string[];
}
/** 参数解析结果（判别联合）。 @req REQ-GEN-006 */
export type ParseResult<T> = { readonly ok: true; readonly args: T } | { readonly ok: false; readonly error: CliError };
/** 命令执行结果。 @req REQ-GEN-006 */
export type RunResult = { readonly exitCode: GeneratorExitCode } | { readonly exitCode: GeneratorExitCode; readonly error: CliError };

/** 通用 CLI 参数（各命令共享部分；dashed key 与 yargs 选项一致）。 @req REQ-GEN-002 */
export interface CommonArgs {
  /** -i/--inputDir（untildify 后） */
  readonly inputDir: string;
  /** -o/--outputDir（untildify 后；extra-labels 可选） */
  readonly outputDir?: string;
  /** --dryRun */
  readonly dryRun?: boolean;
}
/** map/data-subset/prefab-curves 的 focus 参数。 @req REQ-GEN-003 @units gameMeters */
export interface FocusArgs {
  readonly focusCity?: string;
  readonly focusGameCoords?: string;
  readonly focusRadius: GameMeters;
}
/** 单值 map 参数。 @req REQ-GEN-004 */
export interface SingleMapArgs { readonly map: MapKind; }
/** 多值 map 参数。 @req REQ-GEN-004 */
export interface MultiMapArgs { readonly map: readonly MapKind[]; }

/** map 命令参数。 @req REQ-GEN-017 */
export interface MapCommandArgs extends CommonArgs, FocusArgs, SingleMapArgs {
  readonly includeHidden: boolean;
  readonly includeDebug: boolean;
  readonly skipCoalescing: boolean;
  readonly types: readonly MapOutputType[];
  readonly minAttrs: boolean;
  readonly dataOverridesPath?: string;
}
/** graph 命令参数。 @req REQ-GEN-018 */
export interface GraphCommandArgs extends CommonArgs, SingleMapArgs {
  readonly check: boolean;
  readonly demo: boolean;
  readonly debugType?: DebugType;
}
/** roundabouts 命令参数。 @req REQ-GEN-020 */
export interface RoundaboutsCommandArgs extends CommonArgs, SingleMapArgs {
  readonly graphDir: string;
  readonly debug: boolean;
}
/** extra-labels 命令参数。 @req REQ-GEN-021 */
export interface ExtraLabelsCommandArgs extends MultiMapArgs {
  readonly inputDir: string;
  readonly outputDir?: string;
  readonly metaPaths: readonly string[];
  readonly noMeta: boolean;
  readonly all: boolean;
  readonly json: boolean;
  readonly token?: string;
}
/** footprints 命令参数。 @req REQ-GEN-022 */
export interface FootprintsCommandArgs extends CommonArgs, MultiMapArgs {
  readonly types: readonly MapOutputType[];
}
/** contours 命令参数。 @req REQ-GEN-023 */
export interface ContoursCommandArgs extends CommonArgs, MultiMapArgs {
  readonly types: readonly MapOutputType[];
}
/** achievements 命令参数。 @req REQ-GEN-024 */
export interface AchievementsCommandArgs extends CommonArgs, MultiMapArgs {}
/** spritesheet 命令参数。 @req REQ-GEN-019 */
export interface SpritesheetCommandArgs extends CommonArgs, MultiMapArgs {}
/** search 命令参数。 @req REQ-GEN-025 */
export interface SearchCommandArgs extends CommonArgs, SingleMapArgs {
  readonly extraLabelsPath?: string;
}
/** data-subset 命令参数。 @req REQ-GEN-026 */
export interface DataSubsetCommandArgs extends CommonArgs, FocusArgs, SingleMapArgs {}
/** ets2-villages 命令参数。 @req REQ-GEN-027 */
export interface Ets2VillagesCommandArgs { readonly inputDir: string; readonly outputDir: string; }
/** prefab-curves 命令参数。 @req REQ-GEN-028 */
export interface PrefabCurvesCommandArgs extends CommonArgs, FocusArgs, SingleMapArgs {}

/** 命令参数联合（Go 侧为带类型判别的 args interface + 各 struct）。 */
export type CommandArgs =
  | { readonly command: 'map'; readonly args: MapCommandArgs }
  | { readonly command: 'graph'; readonly args: GraphCommandArgs }
  | { readonly command: 'roundabouts'; readonly args: RoundaboutsCommandArgs }
  | { readonly command: 'extra-labels'; readonly args: ExtraLabelsCommandArgs }
  | { readonly command: 'footprints'; readonly args: FootprintsCommandArgs }
  | { readonly command: 'contours'; readonly args: ContoursCommandArgs }
  | { readonly command: 'achievements'; readonly args: AchievementsCommandArgs }
  | { readonly command: 'spritesheet'; readonly args: SpritesheetCommandArgs }
  | { readonly command: 'search'; readonly args: SearchCommandArgs }
  | { readonly command: 'data-subset'; readonly args: DataSubsetCommandArgs }
  | { readonly command: 'ets2-villages'; readonly args: Ets2VillagesCommandArgs }
  | { readonly command: 'prefab-curves'; readonly args: PrefabCurvesCommandArgs };

/** 单个子命令（注册/帮助/参数校验/执行）。 @req REQ-GEN-001..007 */
export interface Command<A> {
  readonly name: CommandName;
  readonly describe: string;
  /** @pure @errors invalid-arguments */ parse(args: readonly string[]): ParseResult<A>;
  /** @async @errors 见各 REQ；返回退出码 @stateful */
  run(args: A, ctx: CliContext): RunResult | Promise<RunResult>;
}

/** 参考数据读取端口（resources/；REQ-GEN §15）。 @req REQ-GEN §15 @errors io-failure */
export interface ResourceProvider {
  /** @pure @errors io-failure */ villagesCsv(): string;
  /** @pure @errors io-failure */ populatedPlacesGeoJson(): string;
  /** @pure @errors io-failure 缺失 png */ spritePng(name: string): Uint8Array;
  /** @pure */ spriteResourceNames(): readonly string[];
}

/** CLI 运行时上下文（依赖注入；Go 用 struct 字段）。 @req REQ-GEN-001..007 */
export interface CliContext {
  readonly loader: MappedDataLoader;
  readonly writer: OutputWriter;
  readonly fileSystem: GeneratorFileSystemPort;
  readonly processRunner: GeneratorProcessRunner;
  readonly resources: ResourceProvider;
  readonly log: LogSink;
  readonly progress: ProgressSink;
  readonly names: OutputNames;
  readonly hex: HexCodec;
  readonly serialization: SerializationPolicy;
  /** @pure 当前工作目录（debug 文件写入处；REQ-GEN-OPEN-02） */
  cwd(): string;
}

/** CLI 聚合入口。 @req REQ-GEN-001..007 @stateful */
export interface GeneratorCli {
  /** @pure 12 命令按 COMMANDS 顺序 */
  commands(): readonly Command<unknown>[];
  /** 解析 argv（无命令/多命令/参数非法→error）。 @pure @errors invalid-arguments */
  parse(argv: readonly string[]): ParseResult<CommandArgs>;
  /** 执行命令；内部捕获业务错误并映射退出码。 @async @errors @stateful */
  run(argv: readonly string[], ctx: CliContext): Promise<RunResult>;
  /** @pure 帮助文本（--help 输出；exit 0） */
  helpText(): string;
}

// ============================================================================
// 7. GraphBuilder：generateGraph 全阶段（REQ-GEN-029..052）
// ============================================================================

/** graph 构建输入（MappedData 的 graph 子集；命令另加 companyDefs）。 @req REQ-GEN-029 */
export type GraphBuildInput = Pick<MappedData,
  | 'map' | 'nodes' | 'roads' | 'prefabs' | 'companies' | 'companyDefs'
  | 'countries' | 'cities' | 'ferries' | 'mapAreas' | 'pois' | 'cutscenes'
  | 'prefabDescriptions' | 'roadLooks'
>;

/** debug feature 属性（graph-debug.geojson；REQ-GEN-049）。 @req REQ-GEN-049 */
export interface GraphDebugProperties {
  readonly debugType: DebugType;
  readonly tag?:
    | 'gNID:Prefab:CompanyItem' | 'gNID:Prefab:Connection' | 'gNID:Company:PrefabNode'
    | 'island:company-to-closest' | 'island:closest-to-company'
    | 'edge:unknown-node' | 'graphNode' | 'facility:unreachable';
  /** overview 边颜色：双向强连通 #0c08 / 单向 #ca08 / 未知节点 #f00。 */
  readonly color?: '#0c08' | '#ca08' | '#f00';
  readonly id?: string;
  readonly from?: string; readonly to?: string;
  readonly unknownNodeUid?: string;
}
/** graph debug FeatureCollection。 @req REQ-GEN-049 */
export type GraphDebugCollection = GeneratorGeoJsonFeatureCollection<GraphDebugProperties>;

/** graph 构建告警（每次调用独立计数；P1 现实现为模块级累积→BUG-CAND-004）。 @req REQ-GEN-043/105 */
export interface GraphBuildWarnings {
  /** 跳过的不一致道路数（缺 DLC/map mod）。 @req REQ-GEN-043 */
  readonly inconsistentRoadLinks: number;
  /** 未知节点 uid 数（state 缺失）。 @req REQ-GEN-093 */
  readonly unknownNodeUids: number;
  /** 缺 description 被删除的 prefab 数。 @req REQ-GEN-030 */
  readonly droppedPrefabs: number;
  /** dead-end fudge 边数。 @req REQ-GEN-038 */
  readonly fudgedEdges: number;
  /** island company hack 边数。 @req REQ-GEN-039 */
  readonly islandCompanyEdges: number;
}

/** graph 构建结果。 @req REQ-GEN-029..052 */
export interface GraphBuildResult {
  readonly graphData: GraphData;
  readonly graphDebug: GraphDebugCollection;
  readonly warnings: GraphBuildWarnings;
}

/** 预处理阶段输出（内部阶段接口；供 P3/P4 拆分实现与单测）。 @req REQ-GEN-030..033 */
export interface PreprocessedGraphInput {
  readonly map: MapKind;
  readonly nodes: ReadonlyMap<NodeUid, Node>;
  readonly roads: ReadonlyMap<ItemUid, Road>;
  readonly prefabs: ReadonlyMap<ItemUid, Prefab>;
  readonly companies: ReadonlyMap<ItemUid, CompanyItem>;
  readonly companiesByPrefab: ReadonlyMap<ItemUid, CompanyItem>;
  readonly prefabsWithFacilities: ReadonlySet<Prefab>;
  readonly islandCompanyPrefabs: ReadonlySet<Prefab>;
  readonly islandFacilityPrefabs: ReadonlySet<Prefab>;
  readonly countriesById: ReadonlyMap<number, Country>;
  readonly roadQuadTree: PointIndex<{ readonly x: number; readonly y: number; readonly roadLookToken: string }>;
  readonly nodesBySector: ReadonlyMap<string, readonly Node[]>;
  readonly prefabLanes: ReadonlyMap<string, ReadonlyMap<number, readonly PrefabLane[]>>;
}
/** 二维点索引（rbush/quadtree 抽象；@pure 查询）。 @req REQ-GEN-032 @threadsafe */
export interface PointIndex<T extends GamePoint> {
  /** @pure 最近点（无半径限制；空索引→undefined） */ findClosest(x: number, y: number): T | undefined;
  /** @pure 半径内最近点（radius 可为 Infinity） */ findClosest(x: number, y: number, radius: number): T | undefined;
  /** @pure 查询 bbox（[minX,minY,maxX,maxY]） */ search(bbox: readonly [number, number, number, number]): readonly T[];
}

/** 邻接判定器（内部阶段；REQ-GEN-034..037）。 @req REQ-GEN-034..037 */
export interface NeighborResolver {
  /** 解析单节点单方向的 Neighbor；无 item/无车道→[]。 @pure（依赖只读上下文） */
  resolve(input: PreprocessedGraphInput, node: Node, direction: Direction): readonly Neighbor[];
}
/** ferry 边构建器（REQ-GEN-041/042）。 @req REQ-GEN-041/042 @mutates graph */
export interface FerryEdgeBuilder {
  /** 原地向 graph 添加 ferry 节点/边。 @stateful */
  addFerryEdges(input: PreprocessedGraphInput, graph: MutableGraph): void;
}
/** 后处理 hack 阶段（REQ-GEN-038..040）。 @req REQ-GEN-038..040 @mutates graph */
export interface GraphPostProcessor {
/** @stateful @units count */
  fudgeDeadEnds(nodes: ReadonlyMap<NodeUid, Node>, graph: MutableGraph): number;
/** @stateful @units count */
  connectIslandCompanies(input: PreprocessedGraphInput, graph: MutableGraph): number;
/** @stateful */
  applyLamarHack(map: MapKind, graph: MutableGraph): void;
}
/** 图检查/告警（REQ-GEN-048）。 @req REQ-GEN-048 @pure */
export interface GraphValidator {
  /** 找出无入边节点、不可达设施节点、未知边。 @pure */
  collectAnomalies(nodes: ReadonlyMap<NodeUid, Node>, graph: ReadonlyMap<NodeUid, Neighbors>, facilities: ReadonlyMap<NodeUid, ServiceArea>): GraphAnomalies;
}
/** 图异常集合。 @req REQ-GEN-048 */
export interface GraphAnomalies {
  readonly nodesWithoutEdgesTo: ReadonlySet<NodeUid>;
  readonly unreachableFacilityNodeUids: ReadonlySet<NodeUid>;
  readonly unknownNodeEdgeUids: ReadonlySet<NodeUid>;
}
/** 服务区/停车拓扑构建器（REQ-GEN-044..047）。 @req REQ-GEN-044..047 @mutates facilityNodes */
export interface ServiceAreaBuilder {
  /** 构建 facilityNodes（connected facility prefabs → island containing prefab → map area → parking POIs）。 @pure */
  build(input: PreprocessedGraphInput, graph: ReadonlyMap<NodeUid, Neighbors>): ReadonlyMap<NodeUid, ServiceArea>;
}

/** 可变图（构建期）。 @req REQ-GEN-029 @stateful */
export type MutableGraph = Map<NodeUid, { forward: Neighbor[]; backward: Neighbor[] }>;

/** 图构建器聚合入口（纯内存、无 IO、确定性；不写文件）。 @req REQ-GEN-029..052 @deterministic */
export interface GraphBuilder {
  /** @req REQ-GEN-029..052 @errors inconsistent-data @pure */
  build(input: GraphBuildInput): GraphBuildResult;
  /** 供单测/phased 实现使用（内部阶段）。 @pure */
  preprocess(input: GraphBuildInput): PreprocessedGraphInput;
  /** stage 分解（可观察结果必须与 build 一致）。 */
  readonly neighborResolver: NeighborResolver;
  readonly ferryEdges: FerryEdgeBuilder;
  readonly postProcessor: GraphPostProcessor;
  readonly serviceAreas: ServiceAreaBuilder;
  readonly validator: GraphValidator;
}

// ============================================================================
// 8. GeoJsonAssembler：各转换器的输入/输出与 feature 属性类型（REQ-GEN-053..087）
//
// feature schema 权威 = REQ-MAP §3.3 / REQ-MAP-003..015；本节声明生成器侧属性类型
// （字段与 schema 一致），转换算法见 REQ-GEN §7/§8。
// ============================================================================

/** 地图 GeoJSON feature 属性联合（8 类 + debug）。 @req REQ-MAP-003..015 */
export type MapFeatureProperties =
  | RoadFeatureProperties | PrefabFeatureProperties | MapAreaFeatureProperties
  | CityFeatureProperties | CountryFeatureProperties | PoiFeatureProperties
  | TrafficFeatureProperties | ExitFeatureProperties | FerryFeatureProperties
  | MapDebugFeatureProperties;

/** road feature properties。 @req REQ-MAP-006 @req REQ-GEN-056 */
export interface RoadFeatureProperties {
  readonly type: 'road';
  readonly roadType: RoadType;
  readonly leftLanes: number; readonly rightLanes: number;
  readonly laneOffset: number | undefined;
  readonly shoulderSpaceLeft?: number; readonly shoulderSpaceRight?: number;
  readonly hidden: boolean; readonly secret: boolean;
  readonly lookToken: string;
  readonly dlcGuard: DlcGuard;
  readonly startNodeUid: string; readonly endNodeUid: string;
  /** prefab road strings 专有（REQ-GEN-062） */
  readonly prefab?: string; readonly prefabPath?: string;
  readonly offset?: number;
}
/** prefab polygon feature properties。 @req REQ-MAP-005 @req REQ-GEN-061 */
export interface PrefabFeatureProperties {
  readonly type: 'prefab';
  readonly dlcGuard: DlcGuard;
  readonly secret: boolean;
  readonly zIndex: number;
  readonly color: MapAreaColor;
}
/** mapArea feature properties。 @req REQ-MAP-004 @req REQ-GEN-055 */
export interface MapAreaFeatureProperties {
  readonly type: 'mapArea';
  readonly dlcGuard: DlcGuard;
  readonly secret: boolean;
  readonly zIndex: number;
  readonly color: MapAreaColor;
}
/** city feature properties。 @req REQ-MAP-008 @req REQ-GEN-065..067 */
export interface CityFeatureProperties {
  readonly type: 'city';
  readonly name: string;
  readonly scaleRank: number;
  /** 0=非首都 1=Admin-1 capital 2=Admin-0 capital。 */
  readonly capital: number;
  readonly dlcGuard: DlcGuard;
}
/** country feature properties。 @req REQ-MAP-009 @req REQ-GEN-067 */
export interface CountryFeatureProperties {
  readonly type: 'country';
  readonly name: string;
}
/** poi feature properties。 @req REQ-MAP-010 @req REQ-GEN-070 */
export interface PoiFeatureProperties {
  readonly type: 'poi';
  readonly sprite: string;
  readonly poiType: string;
  readonly poiName: string | undefined;
  readonly dlcGuard: DlcGuard | undefined;
  readonly prefabUid: string | undefined;
  readonly secret: boolean;
}
/** traffic feature properties。 @req REQ-MAP-011 @req REQ-GEN-071 */
export interface TrafficFeatureProperties {
  readonly type: 'traffic';
  readonly secret: boolean;
  readonly sprite: 'roadwork' | 'railcrossing';
  readonly dlcGuard: DlcGuard;
}
/** exit feature properties。 @req REQ-MAP-012 @req REQ-GEN-072 */
export interface ExitFeatureProperties {
  readonly type: 'exit';
  readonly name: string;
}
/** ferry/train feature properties。 @req REQ-MAP-007 @req REQ-GEN-068/069 */
export interface FerryFeatureProperties {
  readonly type: 'ferry' | 'train';
  readonly name: string;
  readonly dlcGuard: DlcGuard;
}
/** map debug feature properties。 @req REQ-GEN-074 */
export interface MapDebugFeatureProperties {
  readonly type: 'debug';
  readonly name: string;
  readonly nodeUid?: string;
  readonly nodeForwardItemUid?: string;
  readonly nodeBackwardItemUid?: string;
}
/** map GeoJSON FeatureCollection。 @req REQ-MAP-003 */
export type MapGeoJsonCollection = GeneratorGeoJsonFeatureCollection<MapFeatureProperties>;

/** achievements 输入（MappedData 子集）。 @req REQ-GEN-075..079 */
export type AchievementsInput = Pick<MappedData,
  | 'map' | 'nodes' | 'achievements' | 'cities' | 'triggers' | 'cutscenes'
  | 'countries' | 'companies' | 'ferries' | 'pois' | 'routes' | 'trajectories'
>;
/** achievement feature properties。 @req REQ-GEN-075 */
export interface AchievementFeatureProperties { readonly name: string; readonly dlcGuard: DlcGuard; }

/** contours 输入。 @req REQ-GEN-085 */
export interface ContoursInput { readonly map: MapKind; readonly points: readonly ElevationPoint[]; }
/** contour feature properties。 @req REQ-GEN-085 */
export interface ContourFeatureProperties { /** 高程值。 @units gameMeters */ readonly elevation: number; }

/** footprints 输入。 @req REQ-GEN-087 */
export type FootprintsInput = Pick<MappedData, 'map' | 'nodes' | 'models' | 'modelDescriptions'>;
/** footprint feature properties。 @req REQ-GEN-087 */
export interface FootprintFeatureProperties { readonly type: 'footprint'; /** 高度（game unit，四舍五入）。 @units gameMeters */ readonly height: number; }

/** prefab-curves 输入。 @req REQ-GEN-086 */
export type PrefabCurvesInput = Pick<MappedData, 'map' | 'nodes' | 'prefabs' | 'prefabDescriptions'>;
/** prefab curve feature properties。 @req REQ-GEN-086 */
export interface PrefabCurveFeatureProperties {
  readonly type: 'debug'; readonly debugType: 'lanes';
  readonly prefabUid: string; readonly prefabToken: string;
}

// ----- 8.1 各命令的 MapDataKey 依赖（CLI/loader 契约；REQ-GEN §2/§5） -----
/** 命令 → 所需 MapDataKey（cities/companies 由 loader 额外读取）。 @req REQ-GEN-008 @req REQ-GEN §5 */
export interface MapDataKeySets {
  readonly map: readonly MapDataKey[];
  readonly graph: readonly MapDataKey[];
  readonly roundabouts: readonly MapDataKey[];
  readonly extraLabels: readonly MapDataKey[];
  readonly footprints: readonly MapDataKey[];
  readonly contours: readonly MapDataKey[];
  readonly achievements: readonly MapDataKey[];
  readonly spritesheet: readonly MapDataKey[];
  readonly search: readonly MapDataKey[];
  readonly dataSubset: readonly MapDataKey[];
  readonly ets2Villages: readonly MapDataKey[];
  readonly prefabCurves: readonly MapDataKey[];
}
/** 各命令 MapDataKey 依赖表（REQ-GEN §5/§14）。 @req REQ-GEN-008 */
export declare const MAP_DATA_KEYSETS: MapDataKeySets;
/** dlcGuard 索引输入 keys（nodes/roads/prefabs/cutscenes/pois）。 @req REQ-GEN-080 */
export declare const DLC_GUARD_MAP_DATA_KEYS: readonly MapDataKey[];

// ----- 8.2 转换器接口（REQ-GEN-053..087） -----
/** 地图 GeoJSON 转换器（REQ-GEN-053..074）。 @req REQ-GEN-053..074 @deterministic @errors inconsistent-data */

/** achievements 转换器（REQ-GEN-075..079）。 @req REQ-GEN-075..079 @deterministic */
export interface AchievementsConverter {
  /** @req REQ-GEN-075..079 @errors inconsistent-data @pure */
  convert(input: AchievementsInput): GeneratorGeoJsonFeatureCollection<AchievementFeatureProperties>;
}
/** 等高线转换器（REQ-GEN-085）。 @req REQ-GEN-085 @deterministic */
export interface ContoursConverter {
  /** @req REQ-GEN-085 @pure */
  convert(input: ContoursInput): GeneratorGeoJsonFeatureCollection<ContourFeatureProperties>;
}
/** footprints 转换器（REQ-GEN-087）。 @req REQ-GEN-087 @deterministic */
export interface FootprintsConverter {
  /** @req REQ-GEN-087 @errors inconsistent-data @pure */
  convert(input: FootprintsInput): GeneratorGeoJsonFeatureCollection<FootprintFeatureProperties>;
}
/** prefab-curves 转换器（REQ-GEN-086）。 @req REQ-GEN-086 @deterministic */
export interface PrefabCurvesConverter {
  /** @req REQ-GEN-086 @errors inconsistent-data @pure */
  convert(input: PrefabCurvesInput): GeneratorGeoJsonFeatureCollection<PrefabCurveFeatureProperties>;
}
/** extra-labels metadata 记录（LabelMeta；REQ-GEN-081/082）。 @req REQ-GEN-081/082 */
export interface LabelMeta {
  readonly token: string | undefined;
  readonly text: string | undefined;
  readonly country: string | undefined;
  readonly kind: string | undefined;
  readonly city: string | undefined;
  readonly show: boolean | undefined;
  readonly access: boolean | undefined;
  readonly remark: string | undefined;
  readonly easting: number | undefined; readonly southing: number | undefined;
  readonly [extra: string]: unknown;
}
/** label 分析结果（--token 调试输出）。 @req REQ-GEN-021/081 */
export interface LabelAnalysis {
  readonly countryCode: string | undefined;
  readonly country: Country | undefined;
  readonly city: City | undefined;
  readonly cityTokenEditorName: string | undefined;
  readonly tidyName: string;
  readonly exclusionReasons: readonly string[];
  readonly tooMuchDistance: boolean;
}
/** 一个地图标签（Label）。 @req REQ-GEN-081/082 */
export interface Label {
  readonly target: MileageTarget;
  readonly meta: LabelMeta;
  readonly analysis: LabelAnalysis;
  /** @pure */ isValid(): boolean;
  /** @pure @errors 缺少坐标 */ toGeoJsonFeature(): GeoJsonFeature<LabelMeta & { readonly text: string }>;
}
/** extra-labels 引擎（REQ-GEN-081/082）。 @req REQ-GEN-081/082 @deterministic */
export interface ExtraLabelsEngine {
  /** @pure 解析 metadata JSON。 @errors invalid-arguments */ parseMetas(jsonText: string): readonly LabelMeta[];
  /** @pure 默认 meta 文件名列表（REQ-GEN-021）。 */ defaultMetaFilenames(): readonly string[];
  /** @pure 生成 labels（mileageTargets → TargetLabel + 未匹配 metadata）。 @req REQ-GEN-081/082 */
  makeLabels(
    data: Pick<MappedData, 'map' | 'cities' | 'countries' | 'mileageTargets'>,
    metas: readonly LabelMeta[],
  ): readonly Label[];
  /** @pure JSON 输出排序（text → cmpLabelFineTuning → country；REQ-GEN-082）。 */
  sortMetasForJson(metas: readonly LabelMeta[]): readonly LabelMeta[];
  /** @pure GeoJSON 输出（--all 过滤规则；坐标 4 位小数）。 @req REQ-GEN-082 */
  toGeoJson(labels: readonly Label[], all: boolean): GeneratorGeoJsonFeatureCollection<LabelMeta & { readonly text: string }>;
}
/** ETS2 村庄 CSV 解析 + 输出（REQ-GEN-027/084）。 @req REQ-GEN-027/084 @deterministic */
export interface Ets2VillagesConverter {
  /** @pure @errors invalid-arguments（表头不符） */ parseCsv(csvText: string): { readonly villages: readonly Village[]; readonly ignoreCount: number };
  /** @pure @errors inconsistent-data（DLC 索引为空） */
  toGeoJson(villages: readonly Village[], dlcIndex: PointIndex<GamePoint & { readonly dlcGuard: DlcGuard }>): GeneratorGeoJsonFeatureCollection<VillageFeatureProperties>;
}
/** ETS2 村庄记录。 @req REQ-GEN-027 */
export interface Village { readonly name: string; readonly state: string; readonly x: number; readonly y: number; }
/** village feature properties。 @req REQ-GEN-027 */
export interface VillageFeatureProperties { readonly state: string; readonly name: string; readonly dlcGuard: DlcGuard; }

/** search 空间索引（构建期；REQ-GEN-083/084）。 @req REQ-GEN-083/084 */
export interface SearchSpatialIndices {
  readonly cityRTree: PointIndex<GamePoint & { readonly cityName: string; readonly stateCode: string }>;
  readonly cityPointRTree: PointIndex<GamePoint & { readonly name: string; readonly stateCode: string }>;
  readonly countryPointRTree: PointIndex<Node>;
}
/** search 场景城镇（scenery）记录。 @req REQ-GEN-084 */
export interface SceneryTown { readonly text: string; readonly country: string; readonly kind: string; readonly show: boolean; readonly x: number; readonly y: number; }
/** search 输入。 @req REQ-GEN-083/084 */
export type SearchInput = Pick<MappedData, 'map' | 'nodes' | 'pois' | 'cities' | 'countries'> & { readonly sceneryTowns: readonly SceneryTown[]; };
/** search feature 属性（company/landmark/viewpoint/ferry/train/dealer/city/scenery）。 @req REQ-GEN-083/084 */
export interface SearchFeatureProperties {
  readonly type: 'company' | 'landmark' | 'viewpoint' | 'ferry' | 'train' | 'dealer' | 'city' | 'scenery';
  readonly dlcGuard: DlcGuard;
  readonly stateName: string; readonly stateCode: string;
  readonly label: string;
  readonly tags: readonly string[];
  readonly sprite?: string;
  readonly city?: { readonly name: string; readonly stateCode: string; readonly distance: number };
}
/** search 转换器（REQ-GEN-083/084）。 @req REQ-GEN-083/084 @deterministic */
export interface SearchGeoJsonConverter {
  /** 构建空间索引。 @pure @req REQ-GEN-084 */
  createIndices(input: Pick<SearchInput, 'map' | 'cities' | 'countries' | 'nodes'> & { readonly sceneryTowns: readonly SceneryTown[] }): SearchSpatialIndices;
  /** usa scenery 输入来自 extra-labels GeoJSON；europe 来自 CSV。 @pure @req REQ-GEN-084 */
  buildSceneryUsa(extraLabels: unknown): readonly SceneryTown[];
  /** @pure @req REQ-GEN-084 */
  buildSceneryEts2(villages: readonly Village[]): readonly SceneryTown[];
  /** 公司同名分支去重（suffix 映射见 REQ-GEN-084）。 @pure @req REQ-GEN-084 */
  disambiguateCompanies(pois: readonly Poi[]): readonly Poi[];
  /** @req REQ-GEN-083/084 @errors inconsistent-data @pure */
  convert(input: SearchInput, indices: SearchSpatialIndices): GeneratorGeoJsonFeatureCollection<SearchFeatureProperties>;
}

/** data-subset 写出器（全部 25 类 key → JSON 数组；REQ-GEN-026）。 @req REQ-GEN-026 @errors io-failure */
export interface DataSubsetWriter {
/** @stateful */
  write(mapped: MappedData, outputDir: string): void;
}

/** GeoJSON 装配聚合（命令可使用子集；Go 侧为聚合 struct）。 @req REQ-GEN-053..087 */
export interface GeoJsonAssembler {
  readonly map: MapGeoJsonConverter;
  readonly achievements: AchievementsConverter;
  readonly contours: ContoursConverter;
  readonly footprints: FootprintsConverter;
  readonly prefabCurves: PrefabCurvesConverter;
  readonly extraLabels: ExtraLabelsEngine;
  readonly ets2Villages: Ets2VillagesConverter;
  readonly search: SearchGeoJsonConverter;
  readonly dataSubset: DataSubsetWriter;
}

// ============================================================================
// 9. RoundaboutAnalyzer：环岛分析（REQ-GEN-088..096）
// ============================================================================

/** 圆度评分结果。 @req REQ-GEN-088 */
export interface CircularityScore {
  readonly center: GamePoint;
  /** 平均半径（game unit）。 @units gameMeters */
  readonly meanRadius: number;
  /** 圆度分数（std/mean；越小越圆）。 */
  readonly score: number;
}
/** 转向一致性结果。 @req REQ-GEN-088 */
export interface TurningScore {
  /** 主方向比例（0..1）。 */
  readonly score: number;
  readonly direction: TurningDirection;
}
/** 环岛评分（scoring）。 @req REQ-GEN-088..092 */
export interface RoundaboutScoring {
  /** @pure @req REQ-GEN-088 */ circularityByRadius(coords: readonly GamePoint[]): CircularityScore;
  /** @pure @req REQ-GEN-088 */ turningConsistency(coords: readonly GamePoint[]): TurningScore;
  /** @pure @errors invalid-arguments（ratio<=0） @req REQ-GEN-088 */ aspectRatioScore(ratio: number): number;
  /** @pure @req REQ-GEN-088 */ meanRadiusScore(radius: GameMeters): number;
  /** @pure 环岛综合评分（turning.direction!==-1 时返回 0）。 @req REQ-GEN-095 @units gameMeters */
  compositeScore(score: {
    readonly meanRadius: GameMeters;
    readonly score: number;
    readonly aspect: number;
    readonly turning: TurningScore;
  }): number;
}

/** 邻接表（字符串 key：<nodeUid>-forward 或 <nodeUid>-backward）。 @req REQ-GEN-090 */
export type AdjacencyList = ReadonlyMap<string, ReadonlySet<string>>;
/** 图度数（字符串 key 邻接表）。 @req REQ-GEN-090 */
export interface GraphDegrees { readonly inDeg: ReadonlyMap<string, number>; readonly outDeg: ReadonlyMap<string, number>; }
/** 链压缩结果。 @req REQ-GEN-090 */
export interface CollapsedGraph {
  readonly graph: AdjacencyList;
  /** key=<a>-<b>，value=被压缩的中间 key 链。 */
  readonly collapsedEdges: ReadonlyMap<string, readonly (readonly string[])[]>;
}
/** 简单环查找（Johnson 式；REQ-GEN-089）。 @req REQ-GEN-089 @pure */
export interface CycleFinder {
  /** minLen/maxLen 语义见 REQ-GEN-089（maxLen 在展开前检查）。 @pure @units count */
  findAllSimpleCycles(adjacencyList: AdjacencyList, minLen: number, maxLen: number): readonly (readonly string[])[];
}
/** 环岛图工具（REQ-GEN-090/102）。 @req REQ-GEN-090 @pure */
export interface RoundaboutGraphOps {
  /** @mutates adjacencyList（补空 key） */ normalizeGraph(adjacencyList: AdjacencyList): void;
  /** @pure */ computeDegrees(adjacencyList: AdjacencyList): GraphDegrees;
  /** @pure */ collapseDirectedChains(adjacencyList: AdjacencyList): CollapsedGraph;
  /** @pure */ convertToAdjacencyList(graph: ReadonlyMap<NodeUid, Neighbors>): AdjacencyList;
  /** @pure @errors invalid-arguments */ keyToNodeUid(key: string): NodeUid;
}

/** lane-info 计算上下文。 @req REQ-GEN-091 */
export interface LaneInfoContext {
  readonly tsMapData: Pick<MappedData, 'nodes'>;
  readonly adjacencyList: AdjacencyList;
  readonly degrees: GraphDegrees;
}
/** 环岛出入口/路径描述计算（REQ-GEN-091）。 @req REQ-GEN-091 @pure @errors invalid-arguments */
export interface LaneInfoCalculator {
  /** cycle 首尾相同且长度>=3；返回 paths：入口 uid → 出口 uid → RoundaboutExit。 @pure */
  calculateLaneInfo(cycle: readonly string[], context: LaneInfoContext): RoundaboutDesc;
}

/** prefab 环岛检测输入。 @req REQ-GEN-092 */
export type PrefabRoundaboutInput = Pick<MappedData, 'prefabDescriptions'>;
/** prefab 环岛检测（REQ-GEN-092；阈值见 §2.4）。 @req REQ-GEN-092 @pure */
export interface PrefabRoundaboutDetector {
  /** @pure 返回命中的 prefab token 集合。 */
  detect(input: PrefabRoundaboutInput): ReadonlySet<string>;
}

/** composite 环岛 debug 输出端口（当前实现写进程 cwd，见 OPEN-02）。 @req REQ-GEN-094/095 */
export interface DebugFileSink {
  /** @errors io-failure */ writeGeoJson(filename: string, collection: GeneratorGeoJsonFeatureCollection): void;
  /** @errors io-failure */ writeJson(filename: string, value: JsonValue): void;
}
/** composite 检测选项。 @req REQ-GEN-093..095 */
export interface CompositeRoundaboutOptions {
  readonly writeDebugFiles: boolean;
  /** 可选 debug 端口；未提供时实现使用 cwd 文件系统直写（保持 P1 行为）。 */
  readonly debugSink?: DebugFileSink;
}
/** composite 环岛检测输入。 @req REQ-GEN-093 */
export type CompositeRoundaboutInput = Pick<MappedData,
  | 'map' | 'nodes' | 'roads' | 'prefabs' | 'companies' | 'companyDefs'
  | 'ferries' | 'roadLooks' | 'prefabDescriptions'
>;
/** composite 环岛检测（REQ-GEN-093..095；阈值见 §2.4）。 @req REQ-GEN-093..095 @deterministic */
export interface CompositeRoundaboutDetector {
  /** @errors inconsistent-data @stateful */
  detect(
    graph: ReadonlyMap<NodeUid, Neighbors>,
    input: CompositeRoundaboutInput,
    options: CompositeRoundaboutOptions,
  ): readonly RoundaboutDesc[];
  /** 单环过滤/评分（REQ-GEN-095）；通过阈值见 §2.4。 @pure */
  filterCycles(
    cycles: readonly (readonly string[])[],
    input: Pick<MappedData, 'map' | 'nodes' | 'roads' | 'prefabs' | 'companies' | 'ferries' | 'roadLooks' | 'prefabDescriptions' | 'trajectories'>,
    options: CompositeRoundaboutOptions,
  ): readonly (readonly string[])[];
}
/** 环岛分析聚合。 @req REQ-GEN-088..096 */
export interface RoundaboutAnalyzer {
  readonly scoring: RoundaboutScoring;
  readonly cycles: CycleFinder;
  readonly graphOps: RoundaboutGraphOps;
  readonly laneInfo: LaneInfoCalculator;
  readonly prefabDetector: PrefabRoundaboutDetector;
  readonly compositeDetector: CompositeRoundaboutDetector;
}

// ============================================================================
// 10. SpriteSheetPacker：图标预处理/打包（REQ-GEN-097/098）
// ============================================================================

/** 输入图片（png 字节；name=文件名）。 @req REQ-GEN-097 */
export interface SpriteImage { readonly name: string; readonly png: Uint8Array; }
/** 预处理结果。 @req REQ-GEN-097 */
export interface SpritePreprocessResult {
  /** 参与打包的图片（原图或临时处理后的 PNG；name 保留原文件名）。 */
  readonly images: readonly SpriteImage[];
  readonly shrank: readonly string[];
  readonly bordered: readonly string[];
  /** 需要清理的临时资源名（实现返回；命令负责删除）。 */
  readonly temporaryNames: readonly string[];
}
/** sprite 坐标记录。 @req REQ-GEN-098 */
export interface SpriteLocation {
  readonly x: Pixels; readonly y: Pixels;
  readonly width: Pixels; readonly height: Pixels;
  /** 固定 2（@2x）。 */
  readonly pixelRatio: number;
}
/** 打包结果。 @req REQ-GEN-098 */
export interface SpriteSheetResult {
  readonly png: Uint8Array;
  readonly coordinates: ReadonlyMap<string, SpriteLocation>;
}
/** 图标预处理/打包（REQ-GEN-097/098；常量见 §2.6）。 @req REQ-GEN-097/098 @deterministic */
export interface SpriteSheetPacker {
  /** @stateful 预处理（缩小/描边/autocrop）；同一输入确定性输出。 @errors io-failure */
  preprocess(inputs: readonly SpriteImage[]): SpritePreprocessResult;
  /** @pure bin-pack 打包；coordinates 以去掉扩展名的文件名为 key。 @errors io-failure */
  pack(images: readonly SpriteImage[]): SpriteSheetResult;
}

// ============================================================================
// 11. SharedDeps：generator 依赖的 libs/map 纯函数面（REQ-GEN-099..102）
//
// 权威实现/接口属 libs/map 接口域（REQ-MAP / WP2）；generator 只声明依赖签名。
// ============================================================================

/** prefab 局部坐标 → 游戏坐标（REQ-GEN-099）。 @req REQ-GEN-099 @pure @coords game */
export type ToMapPosition = (
  position: GameXY,
  prefab: Prefab,
  prefabDescription: PrefabDescription,
  nodes: ReadonlyMap<NodeUid, Node>,
) => GameXY;
/** prefab lane 分支（REQ-GEN-100）。 @req REQ-GEN-100 */
export interface PrefabLaneBranch {
  /** 局部坐标曲线点。 */
  readonly curvePoints: readonly GameXY[];
  readonly targetNodeIndex: number;
  /** 相对入口的出口角（弧度）。 @units radians */
  readonly angle: Radians;
  readonly semaphoresEncountered: readonly { readonly semaphoreId: number; readonly curveIndex: number }[];
  readonly trafficRulesEncountered: readonly { readonly rule: string; readonly curveIndex: number }[];
}
/** prefab lane。 @req REQ-GEN-100 */
export interface PrefabLane { readonly branches: readonly PrefabLaneBranch[]; }
/** lane-info 纯函数（REQ-GEN-100）。 @req REQ-GEN-100 @pure */
export type CalculateLaneInfo = (prefabDescription: PrefabDescription) => ReadonlyMap<number, readonly PrefabLane[]>;
/** 节点连接纯函数（REQ-GEN-100）。 @req REQ-GEN-100 @pure */
export type CalculateNodeConnections = (prefabDescription: PrefabDescription) => ReadonlyMap<number, readonly number[]>;

/** prefab 道路串（局部坐标）。 @req REQ-GEN-101 */
export interface RoadString {
  readonly points: readonly GameXY[];
  readonly offset: number;
  readonly lanesLeft: number;
  readonly lanesRight: number;
  readonly snc: number;
  readonly enc: number;
  readonly coordinates: readonly GameXY[];
}
/** prefab 多边形（局部坐标 + zIndex/color）。 @req REQ-GEN-101 */
export interface PrefabPolygon { readonly points: readonly GameXY[]; readonly zIndex: number; readonly color: MapAreaColor; }
/** toRoadStringsAndPolygons 结果。 @req REQ-GEN-101 */
export interface RoadStringsAndPolygons {
  readonly roadStrings: readonly RoadString[];
  readonly polygons: readonly PrefabPolygon[];
  readonly isVJunction: boolean;
  readonly connections: Readonly<Record<number, readonly number[]>>;
}
/** toRoadStringsAndPolygons 纯函数（REQ-GEN-101）。 @req REQ-GEN-101 @pure */
export type ToRoadStringsAndPolygons = (prefabDescription: PrefabDescription) => RoadStringsAndPolygons;

/** generator 依赖的 libs/map 纯函数集合（由 libs/map 接口域实现）。 @req REQ-GEN-099..101 @owning-req libs/map */
export interface SharedMapLibrary {
  /** @pure @req REQ-GEN-099 */ readonly toMapPosition: ToMapPosition;
  /** @pure @req REQ-GEN-100 */ readonly calculateLaneInfo: CalculateLaneInfo;
  /** @pure @req REQ-GEN-100 */ readonly calculateNodeConnections: CalculateNodeConnections;
  /** @pure @req REQ-GEN-101 */ readonly toRoadStringsAndPolygons: ToRoadStringsAndPolygons;
  /** @pure 道路类型（REQ-GEN-060）。 @req REQ-GEN-060 */ getRoadType(look: RoadLook): RoadType;
  /** @pure 速度等级（REQ-GEN-034）。 @req REQ-GEN-034 */ getLaneSpeedClass(look: RoadLook): LaneSpeedClass;
  /** @pure ATS 投影（REQ-GEN-016）。 @req REQ-GEN-016 */ fromAtsCoordsToWgs84(xy: GameXY): LngLat;
  /** @pure ETS2 投影（含 UK hack；REQ-GEN-016）。 @req REQ-GEN-016 */ fromEts2CoordsToWgs84(xy: GameXY): LngLat;
  /** @pure ATS 反投影（search scenery 用）。 @req REQ-GEN-084 */ fromWgs84ToAtsCoords(lngLat: LngLat): GameXY;
}

// ============================================================================
// 12. resources、聚合入口与确定性契约（REQ-GEN §14/§15、REQ-GEN-103..105）
// ============================================================================

/** resources 文件名（RES/；REQ-GEN §15）。 @req REQ-GEN §15 */
export interface ResourceFileNames {
  readonly populatedPlacesGeoJson: string;
  readonly villagesCsv: string;
  /** 固定 sprite 资源 png 列表（dot/dotdot/roadwork/...）。 */
  readonly spritePngs: readonly string[];
  /** extra-labels 默认 metadata 文件名（当前仓库缺失，见 REQ-GEN §15）。 */
  readonly defaultExtraLabelsMeta: string;
}
/** resources 常量表。 @req REQ-GEN §15 */
export declare const RESOURCE_FILE_NAMES: ResourceFileNames;

/** 确定性/幂等契约（REQ-GEN-103）。 @req REQ-GEN-103 @deterministic */
export interface DeterminismContract {
  /** 同输入+参数两次执行，输出字节一致。 */
  readonly outputsAreDeterministic: true;
  /** 重复执行覆盖写（不追加）。 */
  readonly idempotentOverwrite: true;
  /** 仅 check-graph 使用随机起点（输出仅日志）。 */
  readonly randomness: 'check-graph-origin-only';
  /** 时间仅用于日志/进度。 */
  readonly timestamps: 'logs-only';
}

/** generator 域聚合入口（依赖注入；CLI 是唯一外部入口）。 @req REQ-GEN-001..105 */
export interface GeneratorDomain {
  readonly cli: GeneratorCli;
  readonly loader: MappedDataLoader;
  readonly graph: GraphBuilder;
  readonly geoJson: GeoJsonAssembler;
  readonly roundabouts: RoundaboutAnalyzer;
  readonly spritesheet: SpriteSheetPacker;
  readonly shared: SharedMapLibrary;
  readonly writer: OutputWriter;
  readonly names: OutputNames;
  readonly hex: HexCodec;
  readonly serialization: SerializationPolicy;
  readonly determinism: DeterminismContract;
}

/** 工厂依赖。 @req REQ-GEN-001 */
export interface GeneratorDomainDeps {
  readonly fileSystem: GeneratorFileSystemPort;
  readonly processRunner: GeneratorProcessRunner;
  readonly resources: ResourceProvider;
  readonly log: LogSink;
  readonly progress: ProgressSink;
  readonly shared: SharedMapLibrary;
  readonly cwd: () => string;
}
/** 工厂：组装 GeneratorDomain（Go 侧为 NewGeneratorDomain(deps)）。 @req REQ-GEN-001 @errors io-failure */
export interface GeneratorDomainFactory {
/** @pure */
  create(deps: GeneratorDomainDeps): GeneratorDomain;
}

// ============================================================================
// 13. 已知缺陷/清理项在接口层的表达（REQ-GEN §13；P3/P4 不得把缺陷行为当作需求）
// ============================================================================

/** 缺陷/清理项。 @req REQ-GEN-013 */
export interface KnownIssues {
  /** footprints 忽略 dryRun（当前行为；修复后应改为 skip-writes）。 @req REQ-BUG-GEN-CAND-001 */
  readonly footprintsDryRun: 'ignored-defect';
  /** routesToPoints 字符串解构 bug（Go 按 REQ-GEN-076 修复语义实现）。 @req REQ-BUG-GEN-CAND-002 */
  readonly routesToPointsFilter: 'known-bug';
  /** eachDeliveryPoint guard 0 assert（Go 按 REQ-GEN-079 修复语义：size 0 返回 0）。 @req REQ-BUG-GEN-CAND-003 */
  readonly eachDeliveryPointBaseMap: 'known-bug';
  /** 全局 inconsistentRoadLinks 计数（Go 改为每次 build 局部 warnings）。 @req REQ-BUG-GEN-CAND-004 */
  readonly globalInconsistentRoadLinks: 'known-bug';
  /** roundabouts debug 文件写 cwd（OPEN-02）；Go 建议写 outputDir，P5 对照决策。 @req REQ-GEN-OPEN-02 */
  readonly roundaboutDebugCwd: 'open-question';
}
/** 已知问题表。 @req REQ-GEN §13 */
export declare const KNOWN_ISSUES: KnownIssues;

/** 接口版本（P2 草案标识；Go 侧 const InterfaceVersion）。 */
export declare const GENERATOR_INTERFACE_VERSION: '1';

// ============================================================================
// 14. 补充：DLC 守卫表、输入侧文件读取（REQ-GEN-080/102；由 REQ-MAP 常量提供）
// ============================================================================

/** DLC guard 目录视图（generator 派生视图；权威数据 DlcGuardCatalog 见 navigation.ts re-export）。
 *  导航权威目录含 map/guards/scsSourceToGuard/allGuards 字段；generator 仅需按 map 派生查询。
 *  @req REQ-GEN-030/080 @pure */
export interface DlcGuardCatalogView {
  /** 可选 DLC 对应的 guard 集合（用于过滤不可选内容）。 @pure @req REQ-GEN-030 */
  selectableGuards(map: MapKind): ReadonlySet<DlcGuard>;
  /** guard → DLC 集合（用于 ferry guard 超集匹配）。 @pure @req REQ-GEN-068 @units count */
  guardToDlcSet(map: MapKind, guard: DlcGuard): ReadonlySet<number>;
}
/** DLC guard 空间索引构建（REQ-GEN-054/080）。 @req REQ-GEN-080 @errors unsupported-map */
export interface DlcGuardIndexBuilder {
  /** 从 nodes/roads/prefabs/cutscenes/landmark pois 构建最近邻 guard 索引。 @pure */
  build(input: Pick<MappedData, 'map' | 'nodes' | 'roads' | 'prefabs' | 'cutscenes' | 'pois'>): PointIndex<GamePoint & { readonly dlcGuard: DlcGuard }>;
}
/** graph 文件读取（roundabouts 命令输入；REQ-GEN-102）。 @req REQ-GEN-102 @errors io-failure */
export interface GraphDataReader {
  /** 读 `<map>-graph.json`，bigint/Map/Set 反序列化。 @stateful */
  read(inputDir: string, map: MapKind): GraphData;
}
/** roundabouts 文件读取（server 消费；REQ-GEN-102）。 @req REQ-GEN-102 @errors io-failure */
export interface RoundaboutsDataReader {
  /** 读 `<map>-roundabouts.json` 并建立 descsIndex。 @stateful @units count */
  read(
    inputDir: string,
    map: MapKind,
  ): { readonly prefabTokens: ReadonlySet<string>; readonly descs: readonly RoundaboutDesc[]; readonly descsIndex: ReadonlyMap<NodeUid, number> };
}

// ============================================================================
// 15. 补充：graph check 与 demo graph（REQ-GEN-051/052）
// ============================================================================

/** 检查路由失败摘要（check-graph 输出；仅有日志，不写文件）。 @req REQ-GEN-051 */
export interface UnrouteableTripSummary {
  readonly numIters: number;
  readonly start: { readonly company: string; readonly nodeUid: NodeUid; readonly latLng: string };
  readonly end: { readonly company: string; readonly nodeUid: NodeUid; readonly latLng: string };
}
/** graph 自检服务（--check）：对合格公司两两双向寻路，仅日志/进度。 @req REQ-GEN-051 @async */
export interface GraphCheckService {
  /** routeContext 的 DLC 过滤/地图信息由实现注入；不写文件。 @errors inconsistent-data @stateful @units count */
  check(
    graph: ReadonlyMap<NodeUid, Neighbors>,
    mapData: Pick<MappedData, 'map' | 'nodes' | 'cities' | 'prefabs' | 'companies'>,
    log: LogSink,
    progress: ProgressSink,
  ): { readonly checkedRoutes: number; readonly unrouteable: readonly UnrouteableTripSummary[] };
}

/** demo neighbor（短键字段为 demo 前端契约）。 @req REQ-GEN-052 */
export interface DemoNeighbor {
  /** base36 node uid。 */ readonly n: string;
  /** 距离（取整）。 @units gameMeters */ readonly l: number;
  /** 时长（1 位小数）。 @units seconds */ readonly m: number;
  readonly o?: true;
  readonly d: 'f' | 'b';
  readonly g: DlcGuard;
}
/** demo neighbors。 @req REQ-GEN-052 */
export interface DemoNeighbors { readonly f?: readonly DemoNeighbor[]; readonly b?: readonly DemoNeighbor[]; }
/** demo company。 @req REQ-GEN-052 */
export interface DemoCompany { readonly n: string; readonly t: string; readonly c: string; }
/** demo company def。 @req REQ-GEN-052 */
export interface DemoCompanyDef { readonly t: string; readonly d: readonly string[]; }
/** demo graph 输出（`{map}-graph-demo.json`）。 @req REQ-GEN-052 */
export interface DemoGraphData {
  readonly demoGraph: readonly (readonly [string, DemoNeighbors])[];
  readonly demoNodes: readonly (readonly [string, GameXY])[];
  readonly demoCompanies: readonly DemoCompany[];
  readonly demoCompanyDefs: readonly DemoCompanyDef[];
}
/** demo graph 转换器（REQ-GEN-052）。 @req REQ-GEN-052 @deterministic @errors inconsistent-data */
export interface DemoGraphConverter {
/** @pure */
  convert(
    graph: ReadonlyMap<NodeUid, Neighbors>,
    mapData: Pick<MappedData, 'map' | 'nodes' | 'companies' | 'companyDefs'>,
  ): DemoGraphData;
}

