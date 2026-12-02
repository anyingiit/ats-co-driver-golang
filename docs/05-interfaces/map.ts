/**
 * 05-interfaces/map.ts — 地图/瓦片/地图数据域接口定义（P2-W2e 草案）
 *
 * 目的
 * ----
 * 用语言中立的 TypeScript 声明表达 ATS Co-Driver「地图/瓦片/地图数据域」的
 * 全部可观察功能面：产物布局与构建流水线、parser JSON 输入、GeoJSON/graph/
 * sprites 产物 schema、矢量瓦片服务、DLC 守卫运行期、尺度换算、MapLibre
 * style/资源契约、地图 HTTP API、启动加载与失败语义。
 * 作为 P2 TS 重实现与 P3/P4 Go 实现的契约；Go 侧接口必须能由本文件机械翻译
 * （翻译表见 INTERFACE-MAP-MAP.md §3）。
 *
 * 覆盖
 * ----
 * - REQ-MAP-001..052（全部 52 条地图域需求，逐条映射见 INTERFACE-MAP-MAP §2）
 * - REQ-MAP 清理/缺陷候选 9 + 4 条（见 INTERFACE-MAP-MAP §5）
 * - 导航消费面已在 navigation.ts 声明（REQ-MAP-022/023/024/025/026/027/046/047/
 *   048/049/050）——本文件作为权威域文件 re-export，不重复声明（见 §0）。
 *
 * 与 navigation.ts 的边界
 * ----------------------
 * - navigation.ts 为“导航消费视图”：Node/Road/Prefab/GraphAndMapData/MapScale/
 *   DlcGuardPolicy/ProjectionService 等共享类型由它先声明（P2-W2c）。
 * - map.ts 为“地图域权威视图”：新增产物/构建/瓦片/DLC 运行期/HTTP/style 接口；
 *   并 re-export 上述共享类型（export type { ... } from './navigation'）。
 * - 两者不重复声明同名类型；P3 前如需调整归属只移动声明、不改变签名。
 * - Go 侧建议共享包布局：mapdata（共享数据/尺度/DLC） + mapsvc（瓦片/HTTP）。
 *
 * 约定（沿用 navigation.ts；所有接口/方法必须标注）
 * ------------------------------------------------
 * - @req <REQ-MAP-xxx>   对应需求
 * - @units gameMeters/physicalMeters/mapMeters/miles/gameMinutes/realSeconds/degrees/
 *          radians/unitHeading/mps/px/zoom
 * - @coords ats/ets2/lngLat/lcc/tile(xyz)
 * - @pure / @stateful / @mutates / @async / @threadsafe / @cached / @errors
 * - @pending  与 server 的 map 段（REQ-TEL/REQ-UIAPI 尚未定稿）待对齐的约定
 * - @json     序列化字段名/编码约束（bigint=十六进制字符串、distance=2 位小数等）
 * - 其余类型映射同 navigation.ts（Go：interface→interface、数据→struct、
 *   Promise→(T,error)、ReadonlyMap→map、bigint→uint64、可选→指针）。
 *
 * 校验
 * ----
 * cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext
 *   --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/map.ts
 */

// ---------------------------------------------------------------------------
// 0. 共享类型（来自 navigation.ts，本文件 re-export；地图域共享数据面）
// ---------------------------------------------------------------------------

import type {
  BoxSpatialIndex, City, CompanyItem, Country, DlcGuardCatalog, DlcGuardPolicy,
  DlcGuardValue, FacilityIcon, Ferry, GameMeters, GameXZ, GeoMath,
  GraphAndMapData, GraphData, GraphNodeIndexEntry, ItemType, LccProjectionParams,
  LngLat, MapAreaColor, MapDataKey, MapDataLoader, MapDataMessage, MapKind,
  MapMeters, MapScale, MountedDlcState, NavigationMappedData, Neighbor, Neighbors,
  Node, NodeUid, PhysicalMeters, Poi, PoiIndexEntry, PointSpatialIndex,
  Prefab, PrefabDescription, ProcessedSearchData, ProjectionService, Radians,
  RealSeconds, Road, RoadAndPrefabIndexEntry, RoadIndexEntry, RoadLook, RoadType,
  RoundaboutData, SearchIndices, ServiceArea, Sign, SignDescription,
  SignIndexEntry, Stop, XZ,
} from './navigation';

export type {
  BoxSpatialIndex, City, CompanyItem, Country, DlcGuardCatalog, DlcGuardPolicy,
  DlcGuardValue, FacilityIcon, Ferry, GameMeters, GameXZ, GeoMath,
  GraphAndMapData, GraphData, GraphNodeIndexEntry, ItemType, LccProjectionParams,
  LngLat, MapAreaColor, MapDataKey, MapDataLoader, MapDataMessage, MapKind,
  MapMeters, MapScale, MountedDlcState, NavigationMappedData, Neighbor, Neighbors,
  Node, NodeUid, PhysicalMeters, Poi, PoiIndexEntry, PointSpatialIndex,
  Prefab, PrefabDescription, ProcessedSearchData, ProjectionService, Radians,
  RealSeconds, Road, RoadAndPrefabIndexEntry, RoadIndexEntry, RoadLook, RoadType,
  RoundaboutData, SearchIndices, ServiceArea, Sign, SignDescription,
  SignIndexEntry, Stop, XZ,
};

/** 语言中立 JSON 值（MapLibre style 表达式、调试数据等不透明 JSON）。 */
export type JsonPrimitive = string | number | boolean | null;
export type JsonValue = JsonPrimitive | JsonObject | readonly JsonValue[];
export interface JsonObject { readonly [key: string]: JsonValue; }
/** 二进制资源（PNG/PBF 等；Go=[]byte）。 */
export type Bytes = Uint8Array;
/** 文件系统能力接口（由 REQ-PLAT 平台层实现；Go 为 os 包函数集合）。 */
export interface FileStore {
  /** @errors 不存在 → false（不抛错）。 @stateful */
  exists(path: string): boolean;
  /** @errors 读取失败 → error。 @stateful */
  readText(path: string): string;
  /** @errors 写入失败 → error。 @stateful */
  writeText(path: string, text: string): void;
  /** @errors @stateful */
  writeBytes(path: string, bytes: Bytes): void;
  /** @errors @stateful */
  mkdirp(path: string): void;
  /** @errors @stateful */
  removeDir(path: string): void;
  /** @errors @stateful */
  rename(from: string, to: string): void;
  /** @errors @stateful */
  copy(from: string, to: string): void;
  /** @errors @stateful @units milliseconds */
  statMtimeMs(path: string): number;
}

// ---------------------------------------------------------------------------
// 1. 地图域契约常量（新增；共享常量见 navigation.ts 常量表）
// ---------------------------------------------------------------------------

/** 地图产物根目录名（HOME/map）。 @req REQ-MAP-002 */
export declare const MAP_DIR_NAME: 'map';
/** parser JSON 子目录。 @req REQ-MAP-002 */
export declare const MAP_PARSER_DIR_NAME: 'parser';
/** GeoJSON/graph 产物子目录。 @req REQ-MAP-002 */
export declare const MAP_GEN_DIR_NAME: 'gen';
/** sprites 子目录。 @req REQ-MAP-002 */
export declare const MAP_SPRITES_DIR_NAME: 'sprites';
/** 构建进度文件。 @req REQ-MAP-001/002 */
export declare const MAP_PROGRESS_FILE_NAME: 'progress.json';
/** 构建就绪指纹文件。 @req REQ-MAP-001/002 */
export declare const MAP_STAMP_FILE_NAME: 'stamp.json';
/** server 读取的 GeoJSON 文件名。 @req REQ-MAP-002 */
export declare const MAP_GEOJSON_FILE_NAME: 'usa-map.geojson';
/** graph JSON 文件名（gen 与 parser 目录同名）。 @req REQ-MAP-002/016 */
export declare const MAP_GRAPH_FILE_NAME: 'usa-graph.json';
/** sprite 文件基名（sprites.json/png、sprites@2x.json/png）。 @req REQ-MAP-019 */
export declare const SPRITES_FILE_BASENAME: 'sprites';
/** 构建阶段 id。 @req REQ-MAP-001 */
export declare const MAP_BUILD_PHASES: readonly ['parse', 'graph', 'map', 'icons'];
/** 阶段进度权重（parse/graph/map/icons，仅 UI）。 @req REQ-MAP-001 */
export declare const MAP_BUILD_PHASE_SHARES: readonly [0.55, 0.2, 0.17, 0.08];
/** geojson-vt 参数。 @req REQ-MAP-033 */
export declare const TILE_INDEX_MAX_ZOOM: 15;
export declare const TILE_INDEX_INDEX_MAX_ZOOM: 4;
export declare const TILE_INDEX_BUFFER: 64;
/** geojson-vt 简化容差。 @req REQ-MAP-033 */
export declare const TILE_TOLERANCE_DEFAULT: 3;
export declare const TILE_TOLERANCE_ROADS_SIMPLE: 2;
export declare const TILE_TOLERANCE_ROADS_FAR: 3;
/** tile 缓存上限（超出整体清空）。 @req REQ-MAP-036 */
export declare const TILE_CACHE_MAX_ENTRIES: 4000;
/** tile HTTP 头。 @req REQ-MAP-037 */
export declare const TILE_CONTENT_TYPE: 'application/x-protobuf';
export declare const TILE_CACHE_CONTROL: 'no-cache';
/** zoom→layer 阈值。 @req REQ-MAP-034 */
export declare const TILE_ZOOM_AREAS_MIN: 8;
export declare const TILE_ZOOM_FULL_ROADS_MIN: 10;
export declare const TILE_ZOOM_POIS_MIN: 4;
/** 瓦片层名（MapLibre source-layer）。 @req REQ-MAP-034 */
export declare const TILE_LAYER_AREAS: 'areas';
export declare const TILE_LAYER_ROADS: 'roads';
export declare const TILE_LAYER_POIS: 'pois';
/** DLC 轮询间隔（ms）。 @req REQ-MAP-029 */
export declare const MAP_DLC_POLL_INTERVAL_MS: 30000;
/** /api/search 规则。 @req REQ-MAP-044 */
export declare const MAP_SEARCH_MIN_QUERY_LEN: 2;
export declare const MAP_SEARCH_COMPANY_SCAN_LIMIT: 60;
export declare const MAP_SEARCH_MAX_RESULTS: 40;
/** /api/cities 缺省值。 @req REQ-MAP-043 */
export declare const MAP_CITY_DEFAULT_RANK: 5;
export declare const MAP_CITY_DEFAULT_CAPITAL: 0;
/** 道路宽度 fallback 车道数（按 roadType）。 @req REQ-MAP-047 */
export declare const ROAD_WIDTH_FALLBACK_LANES: Readonly<Record<RoadType, number>>;
/** game.log mounted 行正则（字符串形式，Go=regexp；不作为 JSON 契约）。 @req REQ-MAP-026 */
export declare const GAME_LOG_MOUNTED_LINE_PATTERN: string;
/** 静态资源 MIME 表。 @req REQ-MAP-039 */
export declare const STATIC_ASSET_MIME: Readonly<Record<string, string>>;

// ---------------------------------------------------------------------------
// 2. 产物目录布局与构建流水线（REQ-MAP-001/002）
// ---------------------------------------------------------------------------

/** 产物根目录布局（HOME/map）。 @req REQ-MAP-002 */
export interface MapArtifactLayout {
  /** home = 平台用户目录。 */ readonly home: string;
  readonly mapDir: string;
  readonly parserDir: string;
  readonly genDir: string;
  readonly spritesDir: string;
  readonly progressFile: string;
  readonly stampFile: string;
  /** HOME/map/gen/usa-map.geojson。 */ readonly geoJsonFile: string;
  /** HOME/map/gen/usa-graph.json（生成产物）。 */ readonly graphJsonGenFile: string;
  /** HOME/map/parser/usa-graph.json（server 读取位置；由 launcher 复制）。 */ readonly graphJsonParserFile: string;
  readonly spritesJsonFile: string;
  readonly spritesPngFile: string;
  readonly sprites2xJsonFile: string;
  readonly sprites2xPngFile: string;
}

/** 构建阶段 id。 @req REQ-MAP-001 */
export type MapBuildPhaseId = 'parse' | 'graph' | 'map' | 'icons';

/** 构建阶段定义。 @req REQ-MAP-001 */
export interface MapBuildPhase {
  readonly id: MapBuildPhaseId;
  readonly label: string;
  /** UI 进度权重（0..1）。 */ readonly share: number;
  /** 子进程脚本名（parser.mjs / generator.mjs）。 */ readonly script: string;
  /** 子进程参数（含 -i/-o 与 generator 子命令）。 */ readonly args: readonly string[];
}

/** 游戏版本指纹+构建器版本（就绪判定键）。 @req REQ-MAP-001 */
export interface GameVersionFingerprint {
  readonly fingerprint: string;
  readonly builder: string;
}

/** stamp.json。 @req REQ-MAP-001/002 */
export interface MapBuildStamp extends GameVersionFingerprint { }
/** progress.json。 @req REQ-MAP-001 */
export interface MapBuildProgress {
  readonly fingerprint: string;
  readonly phases: readonly MapBuildPhaseId[];
}

/** 子进程执行能力（Node child_process 抽象；Go=exec.Cmd）。 @req REQ-MAP-001 */
export interface CommandRunner {
  /**
   * 运行脚本并逐行回调 stdout/stderr（用于进度百分比）。
   * @async @errors 非 0 退出由实现返回结果（不抛错）；spawn 失败 → error。
   * @pending 与 REQ-PLAT 进程能力对齐。
   @stateful */
  run(
    script: string,
    args: readonly string[],
    onLine: (line: string) => void,
  ): Promise<CommandResult>;
}
/** 子进程结果。 @req REQ-MAP-001 */
export interface CommandResult {
  readonly exitCode: number;
  readonly stdoutTail: string;
  readonly stderrTail: string;
}

/** 构建失败分类（面向用户的原因文本）。 @req REQ-MAP-001 */
export type MapBuildFailureKind =
  | 'outOfMemory' | 'diskFull' | 'fileLocked' | 'phaseError' | 'spawnError';

/** 构建失败详情（launcher 展示 + issue 报告）。 @req REQ-MAP-001 */
export interface MapBuildFailure {
  readonly kind: MapBuildFailureKind;
  readonly phase: MapBuildPhaseId | null;
  /** 面向用户的完整原因文本。 */ readonly reason: string;
  /** 可选的 issue 报告 URL。 */ readonly reportUrl?: string;
}

/** 一次构建结果。 @req REQ-MAP-001/002 */
export interface MapBuildResult {
  /** true=地图已就绪（本次构建成功或已是最新）。 */ readonly ok: boolean;
  /** true=无需重建（stamp 命中且产物齐全）。 */ readonly upToDate: boolean;
  readonly failure?: MapBuildFailure;
}

/** 构建进度/就绪状态存储。 @req REQ-MAP-001 */
export interface MapBuildStateStore {
  /** @pure @errors JSON 损坏/不存在 → null。 */
  loadStamp(store: FileStore, layout: MapArtifactLayout): MapBuildStamp | null;
  /** @pure @errors JSON 损坏/不存在 → null。 */
  loadProgress(store: FileStore, layout: MapArtifactLayout): MapBuildProgress | null;
  /** @stateful @errors */
  saveStamp(store: FileStore, layout: MapArtifactLayout, stamp: MapBuildStamp): void;
  /** @stateful @errors */
  saveProgress(store: FileStore, layout: MapArtifactLayout, progress: MapBuildProgress): void;
}

/** 就绪判定（stamp 命中 + geojson + parser graph 存在）。 @req REQ-MAP-001/002 */
export interface MapReadinessChecker {
  /** @pure（依赖 FileStore.exists） */
  isReady(store: FileStore, layout: MapArtifactLayout, want: GameVersionFingerprint): boolean;
}

/**
 * 地图构建流水线（launcher 调用；四阶段、断点续跑、失败分类）。
 * @req REQ-MAP-001 @stateful（写 progress/stamp/产物）@async
 */
export interface MapBuilder {
  /**
   * 构建/续跑；同指纹已完成阶段跳过；无同指纹记录时清空重建。
   * @stateful @mutates（FileStore 产物）@async @errors 以 MapBuildResult.failure 返回。
   */
  build(input: Readonly<{
    gameDir: string;
    layout: MapArtifactLayout;
    store: FileStore;
    runner: CommandRunner;
    version: string;
    onPhaseProgress?: (phase: MapBuildPhaseId, fraction: number) => void;
  }>): Promise<MapBuildResult>;
}

/** 生成器命令行契约（产品只调用三个命令）。 @req REQ-MAP-020 */
export type GeneratorCommandName = 'map' | 'graph' | 'spritesheet';

/** generator 子命令的参数构造（纯函数；产品固定参数）。 @req REQ-MAP-020 */
export interface GeneratorCommandBuilder {
  /** @pure map: ['map','-m','usa','-i',parserDir,'-o',genDir,'--type','geojson']。 */
  map(parserDir: string, genDir: string): Readonly<{ script: string; args: readonly string[] }>;
  /** @pure graph: ['graph','-m','usa','-i',parserDir,'-o',genDir]。 */
  graph(parserDir: string, genDir: string): Readonly<{ script: string; args: readonly string[] }>;
  /** @pure spritesheet: ['spritesheet','-m','usa','-i',parserDir,'-o',spritesDir]。 */
  spritesheet(parserDir: string, spritesDir: string): Readonly<{ script: string; args: readonly string[] }>;
}

// ---------------------------------------------------------------------------
// 3. parser JSON 输入与运行期映射（REQ-MAP-021/022/023/024/025）
// ---------------------------------------------------------------------------

/**
 * parser JSON 文件名集合（命名契约；<map> 为 usa/europe）。
 * @req REQ-MAP-002 @req REQ-MAP-021 @req REQ-MAP-023 @json 文件名为 "<map>-<key>.json"
 */
export interface ParserJsonFiles {
  readonly cities: string;
  readonly companies: string;
  readonly companyDefs: string;
  readonly countries: string;
  readonly nodes: string;
  readonly roads: string;
  readonly roadLooks: string;
  readonly prefabs: string;
  readonly prefabDescriptions: string;
  readonly ferries: string;
  readonly signs: string;
  readonly signDescriptions: string;
  readonly pois: string;
  /** graph 产物（由 launcher 从 gen 复制）。 */ readonly graph: string;
  /** 可选：缺失时回退空环岛数据。 */ readonly roundabouts: string;
}

/** 只读文件源（目录或 zip；Go=接口）。 @req REQ-MAP-022 */
export interface MapFileSource {
  /** @pure */
  has(name: string): boolean;
  /** @pure */
  readUtf8(name: string): string;
  /** @pure */
  describe(): string;
}

/**
 * 启动加载器（server 启动时读取 parser JSON + graph + roundabouts 并构建索引）。
 * 复用 navigation.ts 的 MapDataLoader 签名；此别名用于地图域表达与 @req 映射。
 * @req REQ-MAP-022 @req REQ-MAP-023 @req REQ-NAV-047
 */
export type MapStartupLoader = MapDataLoader;

/** 运行期地图查找表（cities/companyDefs/countries）。 @req REQ-MAP-024 @coords ats/ets2 */
export interface RuntimeMapTables {
  readonly cities: ReadonlyMap<string, Readonly<{ name: string; state: string; x: number; y: number; dlcGuard?: DlcGuardValue }>>;
  readonly companyNames: ReadonlyMap<string, string>;
  readonly countries: readonly Country[];
  readonly countryByToken: ReadonlyMap<string, Country>;
}

/** 运行期地图表构造（纯函数）。 @req REQ-MAP-024 @pure */
export interface RuntimeMapTableBuilder {
  /** @pure @errors countries JSON 非法 → error（原实现为启动 fatal）。 */
  build(mappedData: NavigationMappedData, countries: readonly Country[]): RuntimeMapTables;
}

/** 服务区停靠点索引构造（纯函数）。 @req REQ-MAP-025 @pure */
export interface StopsIndexBuilder {
  /** @pure 仅保留 usableNodes 中的节点；缺失节点跳过。 */
  build(
    serviceAreas: ReadonlyMap<NodeUid, ServiceArea>,
    nodes: ReadonlyMap<NodeUid, Node>,
    usableNodes: ReadonlySet<NodeUid>,
  ): readonly Stop[];
}

/**
 * 地图数据可用性过滤器（导航只读；地图域权威定义，navigation.ts re-export 消费）。
 * @req REQ-MAP-026/027/028 @pure
 */
export interface MapDlcFilter extends DlcGuardPolicy { }

/** 道路 coalescing 阈值（游戏坐标单位；约等于米）。 @req REQ-MAP-014 */
export declare const ROAD_COALESCE_NUDGE_MAX_GAME_UNITS: 1;
export declare const ROAD_COALESCE_JOIN_MAX_GAME_UNITS: 2.5;
export declare const ROAD_COALESCE_ENDPOINT_KEY_DECIMALS: 5;

// ---------------------------------------------------------------------------
// 4. GeoJSON 产物 schema（REQ-MAP-003..013）
// ---------------------------------------------------------------------------

/** GeoJSON geometry（语言中立；坐标 WGS84 [lng,lat]）。 @coords lngLat */
export interface PointGeometry { readonly type: 'Point'; readonly coordinates: LngLat; }
export interface LineStringGeometry { readonly type: 'LineString'; readonly coordinates: readonly LngLat[]; }
export interface PolygonGeometry { readonly type: 'Polygon'; readonly coordinates: readonly (readonly LngLat[])[]; }

/** GeoJSON feature 的 type 值（properties.type）。 @req REQ-MAP-003 */
export type MapGeoJsonFeatureType =
  | 'mapArea' | 'prefab' | 'road' | 'ferry' | 'train' | 'city' | 'country'
  | 'poi' | 'traffic' | 'exit' | 'debug';

/** 面颜色字段（0..8）。 @req REQ-MAP-004/005 */
export interface AreaStyleProperties {
  readonly type: 'mapArea' | 'prefab';
  readonly dlcGuard: DlcGuardValue;
  readonly secret: boolean;
  /** 叠放序号（mapArea 0/1；prefab roadOver?10:0 + colorZIndex）。 */ readonly zIndex: number;
  readonly color: MapAreaColor;
}

/** mapArea feature。 @req REQ-MAP-004 */
export interface MapAreaFeature {
  readonly type: 'Feature';
  /** 十六进制 uid。 */ readonly id: string;
  readonly properties: AreaStyleProperties & { readonly type: 'mapArea' };
  readonly geometry: PolygonGeometry;
}
/** prefab feature（非道路面）。 @req REQ-MAP-005 */
export interface PrefabFeature {
  readonly type: 'Feature';
  /** uid 十六进制 + 'poly' + 下标。 */ readonly id: string;
  readonly properties: AreaStyleProperties & { readonly type: 'prefab' };
  readonly geometry: PolygonGeometry;
}

/** 道路 look 属性（RoadLookProperties）。 @req REQ-MAP-006 */
export interface RoadLookProperties {
  readonly type: 'road';
  readonly roadType: RoadType;
  readonly leftLanes: number;
  readonly rightLanes: number;
  readonly hidden: boolean;
  readonly secret: boolean;
  readonly laneOffset?: number;
  readonly shoulderSpaceLeft?: number;
  readonly shoulderSpaceRight?: number;
}
/**
 * road feature（props 含 prefab 内道路额外字段；endpoint uid 为十六进制字符串）。
 * @req REQ-MAP-006 @json startNodeUid/endNodeUid 为小写十六进制字符串；可缺省
 */
export interface RoadFeature {
  readonly type: 'Feature';
  /** 十六进制 uid；预制件道路为 uid+'road'+i。 */ readonly id: string;
  readonly properties: RoadLookProperties & Readonly<{
    dlcGuard: DlcGuardValue;
    /** 预制件道路可能未连接入口节点 → 缺省。 */ readonly startNodeUid?: string;
    readonly endNodeUid?: string;
    /** 预制件内道路附加。 */ readonly prefab?: string;
    readonly prefabPath?: string;
    readonly offset?: number;
    readonly lookToken?: string;
  }>;
  readonly geometry: LineStringGeometry;
}

/** 渡轮/火车 feature。 @req REQ-MAP-007 */
export interface FerryFeature {
  readonly type: 'Feature';
  readonly properties: Readonly<{ type: 'ferry' | 'train'; name: string; dlcGuard: DlcGuardValue }>;
  readonly geometry: LineStringGeometry;
}

/** 城市 feature。 @req REQ-MAP-008 */
export interface CityFeature {
  readonly type: 'Feature';
  readonly properties: Readonly<{
    type: 'city';
    name: string;
    scaleRank: number;
    capital: 0 | 1 | 2;
    dlcGuard: DlcGuardValue;
  }>;
  readonly geometry: PointGeometry;
}

/** 州/国家 feature（当前无消费方；候选清理）。 @req REQ-MAP-009 */
export interface CountryFeature {
  readonly type: 'Feature';
  readonly properties: Readonly<{ type: 'country'; name: string }>;
  readonly geometry: PointGeometry;
}

/** POI feature。 @req REQ-MAP-010 @json prefabUid 为十六进制字符串 */
export interface PoiFeature {
  readonly type: 'Feature';
  readonly properties: Readonly<{
    type: 'poi';
    sprite: string;
    poiType: string;
    poiName?: string;
    dlcGuard?: DlcGuardValue;
    prefabUid?: string;
    secret: boolean;
  }>;
  readonly geometry: PointGeometry;
}

/** 交通设施 feature（roadwork / railcrossing）。 @req REQ-MAP-011 */
export interface TrafficFeature {
  readonly type: 'Feature';
  readonly properties: Readonly<{
    type: 'traffic';
    sprite: 'roadwork' | 'railcrossing';
    dlcGuard: DlcGuardValue;
    secret: boolean;
  }>;
  readonly geometry: PointGeometry;
}

/** 出口 feature（仅 ATS）。 @req REQ-MAP-012 */
export interface ExitFeature {
  readonly type: 'Feature';
  readonly properties: Readonly<{ type: 'exit'; name: string; dlcGuard?: DlcGuardValue }>;
  readonly geometry: PointGeometry;
}

/** 调试 feature（includeDebug=true 时；非产品契约）。 @req REQ-MAP-013 */
export interface DebugFeature {
  readonly type: 'Feature';
  readonly properties: Readonly<{ type: 'debug'; [key: string]: JsonValue }>;
  readonly geometry: PointGeometry | LineStringGeometry | PolygonGeometry;
}

/** 全部 feature 联合。 @req REQ-MAP-003 */
export type MapGeoJsonFeature =
  | MapAreaFeature | PrefabFeature | RoadFeature | FerryFeature | CityFeature
  | CountryFeature | PoiFeature | TrafficFeature | ExitFeature | DebugFeature;

/** GeoJSON 产物（usa-map.geojson）。 @req REQ-MAP-003 */
export interface MapGeoJson {
  readonly type: 'FeatureCollection';
  readonly features: readonly MapGeoJsonFeature[];
}

/**
 * GeoJSON 序列化（生成器写盘；格式必须与 P1 产物一致）。
 * 规则：合法 JSON；首行 {；随后 "type": "FeatureCollection",、"features":[；
 * 每行一个 feature（逗号分隔，末尾无尾随逗号）；坐标 WGS84 全精度；
 * properties 内 bigint 一律小写十六进制字符串；undefined 字段省略。
 * @req REQ-MAP-003 @pure
 */
export interface GeoJsonSerializer {
  /** @pure @json 见接口注释 */
  serialize(featureCollection: MapGeoJson): string;
}

/**
 * GeoJSON 装配器（generator 的 map 子命令纯算法面；产品流水线输出）。
 * @req REQ-MAP-003..013 @pure（除日志）@threadsafe
 */
export interface MapGeoJsonConverter {
  /**
   * 按固定顺序装配：debugCityAreas, mapAreas, prefabs, roads, cities,
   * countries, pois, traffic, exits, debugNodes, ferries；每条 normalize 到 WGS84。
   * v-junction 预制件不产出 polygon，而是把两条预制件道路熔接进相邻道路（失败保留原 road）。
   * includeHidden 由输入数据决定（产品默认 false）；includeDebug 控制 debug feature。
   * @pure @errors 节点/描述/参照缺失。
   * @req REQ-MAP-003/004/005/006/007/008/009/010/011/012/013
   */
  convert(mappedData: MapGeoJsonMappedData, options: MapGeoJsonConvertOptions): MapGeoJson;
}

/** converter 选项。 @req REQ-MAP-013 */
export interface MapGeoJsonConvertOptions {
  readonly includeDebug: boolean;
  readonly skipCoalescing: boolean;
}

/**
 * converter 输入数据（generator 从 parser JSON 读取的 maps；与 REQ-MAP-021 边界一致）。
 * @req REQ-MAP-003/021
 */
export interface MapGeoJsonMappedData {
  readonly map: MapKind;
  readonly nodes: ReadonlyMap<NodeUid, Node>;
  readonly roads: ReadonlyMap<NodeUid, Road>;
  readonly ferries: ReadonlyMap<string, Ferry>;
  readonly prefabs: ReadonlyMap<NodeUid, Prefab>;
  readonly prefabDescriptions: ReadonlyMap<string, PrefabDescription>;
  readonly roadLooks: ReadonlyMap<string, RoadLook>;
  readonly signs: ReadonlyMap<NodeUid, Sign>;
  readonly signDescriptions: ReadonlyMap<string, SignDescription>;
  /** mapAreas（面数据；字段见本文件 MapAreaInput）。 */ readonly mapAreas: ReadonlyMap<NodeUid, MapAreaInput>;
  /** dividers（当前未装配；候选清理）。 */ readonly dividers: ReadonlyMap<NodeUid, DividerInput>;
  readonly pois: readonly Poi[];
  readonly cities: ReadonlyMap<string, City>;
  readonly countries: ReadonlyMap<string, Country>;
  /** dlc guard 空间索引来源（REQ-MAP-015）。 */ readonly cutscenes: ReadonlyMap<NodeUid, CutsceneInput>;
}
/** mapArea 输入（parser JSON）。 @req REQ-MAP-004 */
export interface MapAreaInput {
  readonly uid: NodeUid;
  readonly nodeUids: readonly NodeUid[];
  readonly dlcGuard: DlcGuardValue;
  readonly secret?: boolean;
  readonly drawOver?: boolean;
  readonly color: MapAreaColor;
}
/** divider 输入（当前生成但未装配；候选清理）。 @req REQ-MAP-003 */
export interface DividerInput { readonly uid: NodeUid; readonly nodeUids: readonly NodeUid[]; readonly dlcGuard: DlcGuardValue; }
/** cutscene 输入（dlcGuard 空间索引来源）。 @req REQ-MAP-015 */
export interface CutsceneInput { readonly uid: NodeUid; readonly nodeUid: NodeUid; readonly dlcGuard: DlcGuardValue; }

/**
 * 道路合并（generator coalescing；纯函数）。
 * 规则：端点 nudge<1 游戏单位且 roadType 相同；链式连接距离<2.5、arePropsConnectable；
 * 输出属性取链首 feature（候选缺陷 BUG-CAND-001 见 INTERFACE-MAP-MAP §5）。
 * @req REQ-MAP-014 @pure @threadsafe
 */
export interface RoadCoalescingService {
  /** @pure @errors 空输入返回空（不抛错）；不变量：输出并集==输入。 */
  coalesce(features: readonly RoadFeature[]): readonly RoadFeature[];
  /** @pure 属性兼容判定（dlcGuard/secret/hidden/roadType/车道规则）。 */
  arePropsConnectable(a: RoadFeature['properties'], b: RoadFeature['properties']): boolean;
}

/** dlcGuard 空间索引点。 @req REQ-MAP-015 */
export interface DlcGuardPoint { readonly x: number; readonly y: number; readonly dlcGuard: DlcGuardValue; }
/** @coords ats/ets2 */
export type DlcGuardSpatialIndex = PointSpatialIndex<DlcGuardPoint>;

/**
 * feature dlcGuard 补全（纯函数；仅 poi/city/exit 缺省时按最近元素补）。
 * @req REQ-MAP-015 @pure
 */
export interface DlcGuardAssigner {
  /** @pure 索引来源：roads/prefabs/cutscenes/landmark pois 的节点坐标。 */
  buildSpatialIndex(mappedData: MapGeoJsonMappedData): DlcGuardSpatialIndex;
  /** @pure 已有 dlcGuard → 原样返回；否则 findClosest；无命中 → 原样。 */
  assign<T extends CityFeature | PoiFeature | ExitFeature>(feature: T, index: DlcGuardSpatialIndex): T;
}

// ---------------------------------------------------------------------------
// 5. graph 产物（REQ-MAP-016/017/018）
// ---------------------------------------------------------------------------

/** graph JSON 中的一条边。 @req REQ-MAP-016/017 @json nodeUid 为十六进制字符串；distance 保留 2 位小数 */
export interface GraphJsonNeighbor {
  readonly nodeUid: string;
  /** 游戏米（保留 2 位小数）。 @units gameMeters */ readonly distance: number;
  /** 真实秒（限速计算，全精度）。 @units realSeconds */ readonly duration: number;
  readonly direction: 'forward' | 'backward';
  readonly dlcGuard: DlcGuardValue;
  readonly isOneLaneRoad?: true;
  readonly isFerry?: true;
}
/** graph JSON 邻接表。 @req REQ-MAP-016 */
export interface GraphJsonNeighbors {
  readonly forward: readonly GraphJsonNeighbor[];
  readonly backward: readonly GraphJsonNeighbor[];
}
/** graph JSON 的 serviceArea。 @req REQ-MAP-018 */
export interface GraphJsonServiceArea {
  /** 设施图标名数组（Set 序列化）。 */ readonly facilities: readonly FacilityIcon[];
  /** 十六进制 uid。 */ readonly itemUid: string;
  readonly itemType: ItemType.Prefab | ItemType.MapArea;
  readonly description: string;
}
/** graph JSON 顶层（usa-graph.json；Map 序列化为 entries 数组）。 @req REQ-MAP-016 */
export interface GraphJson {
  /** [hexNodeUid, neighbors] 数组。 */
  readonly graph: readonly (readonly [string, GraphJsonNeighbors])[];
  /** [hexNodeUid, serviceArea] 数组。 */
  readonly serviceAreas: readonly (readonly [string, GraphJsonServiceArea])[];
}

/**
 * graph JSON 序列化（generator graph 子命令写盘）。
 * @json JSON.stringify(graphData, graphSerializer, 2)；Map→[...entries]；
 * Set→[...values]；distance 四舍五入 2 位小数；BigInt→小写十六进制；
 * 顶层僅 graph/serviceAreas。
 * @req REQ-MAP-016 @pure
 */
export interface GraphJsonSerializer {
  /** @pure @json 见接口注释 */
  serialize(graphData: GraphData): string;
}

/**
 * graph JSON 反序列化（server 启动读取）。
 * @json entries→Map；facilities 数组→Set；uid/*Uid→bigint；非法 JSON/结构 → error。
 * @req REQ-MAP-016/022 @pure
 */
export interface GraphJsonReader {
  /** @pure @errors */
  parse(text: string): GraphData;
}

/**
 * graph 产物构建的算法面（限速/时长/边/DLC guard 语义；算法属 REQ-GEN，契约在此）。
 * @req REQ-MAP-017
 */
export interface GraphSpeedRules {
  /** @pure 由 road look 车道 token 推速度等级。 */
  speedClassForLook(look: RoadLook): 'localRoad' | 'dividedRoad' | 'expressway' | 'motorway' | 'freeway' | 'slowRoad';
  /**
   * @pure 限速 mph = (country.truckSpeedLimits[speedClass].limit ?? localRoad.limit ?? 30)；
   * ETS2 额外 ×0.6213712。
   * @units mph
   */
  speedLimitMph(country: Country, speedClass: string): number;
  /** @pure duration = distance / (mph × 0.44704)。 @units gameMeters→realSeconds */
  durationSeconds(distance: GameMeters, mph: number): RealSeconds;
}

/** graph 构建输入（generator 侧；REQ-GEN 拥有算法）。 @req REQ-MAP-016/017/018 */
export interface GraphArtifactMappedData {
  readonly map: MapKind;
  readonly nodes: ReadonlyMap<NodeUid, Node>;
  readonly roads: ReadonlyMap<NodeUid, Road>;
  readonly roadLooks: ReadonlyMap<string, RoadLook>;
  readonly prefabs: ReadonlyMap<NodeUid, Prefab>;
  readonly prefabDescriptions: ReadonlyMap<string, PrefabDescription>;
  readonly companies: ReadonlyMap<NodeUid, CompanyItem>;
  readonly ferries: ReadonlyMap<string, Ferry>;
  readonly countries: ReadonlyMap<string, Country>;
  readonly pois: readonly Poi[];
  readonly mapAreas: ReadonlyMap<NodeUid, MapAreaInput>;
}

/** graph 构建结果（含告警计数）。 @req REQ-MAP-017 */
export interface GraphArtifactBuildResult {
  readonly graphData: GraphData;
  /** 因道路端点不一致（map mod/缺 DLC）跳过的边数。 */
  readonly inconsistentRoadLinks: number;
}

/** graph 产物构建器（generator 算法面；REQ-GEN 深度规范，本接口只固定产物契约）。 @req REQ-MAP-016/017/018 @pure（除日志） */
export interface GraphArtifactBuilder {
  /** @pure @errors 缺描述/引用缺失。 */
  build(mappedData: GraphArtifactMappedData, rules: GraphSpeedRules): GraphArtifactBuildResult;
  /** @pure serviceArea description/facilities 规则（REQ-MAP-018）。 */
  serviceAreaFor(prefab: Prefab, desc: PrefabDescription, map: MapKind): ServiceArea;
}

// ---------------------------------------------------------------------------
// 6. sprites 产物（REQ-MAP-019）
// ---------------------------------------------------------------------------

/** sprite 坐标表条目（pixelRatio 固定 2）。 @req REQ-MAP-019 */
export interface SpriteDefinition {
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
  readonly pixelRatio: 2;
}
/** sprites.json（name→坐标表）。 @req REQ-MAP-019 */
export type SpriteSheetJson = Readonly<Record<string, SpriteDefinition>>;
/** sprite 文件路径集合。 @req REQ-MAP-019 */
export interface SpriteSheetFiles {
  readonly json: string;
  readonly png: string;
  readonly json2x: string;
  readonly png2x: string;
}
/** sprite 产物（1x 与 2x 当前相同；候选缺陷 BUG-CAND-003）。 @req REQ-MAP-019 */
export interface SpriteSheetArtifact {
  readonly json: SpriteSheetJson;
  readonly png: Bytes;
  readonly json2x: SpriteSheetJson;
  readonly png2x: Bytes;
}

/** sprite 保留图标名（内置资源，顺序固定）。 @req REQ-MAP-019 */
export declare const SPRITE_RESERVED_NAMES: readonly [
  'dot', 'dotdot', 'roadwork', 'railcrossing', 'triangle', 'stopsign', 'trafficlight'
];
/** sprite 像素比（MapLibre pixelRatio）。 @req REQ-MAP-019 */
export declare const SPRITE_PIXEL_RATIO: 2;
/** 路牌类正方形图标最大边长（超过则缩到该值）。 @req REQ-MAP-019 */
export declare const SPRITE_MAX_SHIELD_SIZE: 64;

/** sprite 构建输入。 @req REQ-MAP-019 */
export interface SpriteSheetBuildInput {
  /** 内置资源目录（dot.png 等）。 */ readonly resourcesDir: string;
  /** parser icons 目录（<icon>.png）。 */ readonly iconsDir: string;
  /** 需要打包的 POI 图标名集合（来自 pois.icon）。 */ readonly iconNames: readonly string[];
}

/**
 * sprite sheet 构建（图片预处理/打包；算法面）。
 * @req REQ-MAP-019 @async @errors 缺失 png → error（原实现 logger.error+throw）。
 */
export interface SpriteSheetBuilder {
  /**
   * 预处理：>64 的正方形路牌缩到 64（triangle 除外）、白底路牌加边框、其余 autocrop；
   * bin-pack 后输出坐标表 + PNG；@2x 与 1x 当前相同。
   * @async @errors
   @stateful */
  build(input: SpriteSheetBuildInput): Promise<SpriteSheetArtifact>;
}

/** sprite 写盘。 @req REQ-MAP-019 @stateful @errors */
export interface SpriteSheetWriter {
  /** @stateful */
  write(store: FileStore, files: SpriteSheetFiles, artifact: SpriteSheetArtifact): void;
}

// ---------------------------------------------------------------------------
// 7. generator CLI 契约（REQ-MAP-020；完整算法属 REQ-GEN）
// ---------------------------------------------------------------------------

/** map 子命令选项（产品固定用法见 GeneratorCommandBuilder）。 @req REQ-MAP-020 */
export interface MapCommandOptions {
  readonly map: MapKind;
  readonly focusCity?: string;
  readonly focusGameCoords?: readonly [number, number];
  /** 默认 5000 米。 @units mapMeters */ readonly focusRadius: number;
  readonly includeHidden: boolean;
  readonly includeDebug: boolean;
  readonly skipCoalescing: boolean;
  readonly inputDir: string;
  readonly outputDir: string;
  readonly dataOverridesPath?: string;
  readonly types: readonly ('pmtiles' | 'geojson' | 'mbtiles')[];
  readonly minAttrs: boolean;
  readonly dryRun: boolean;
}
/** graph 子命令选项。 @req REQ-MAP-020 */
export interface GraphCommandOptions {
  readonly map: MapKind;
  readonly check: boolean;
  readonly demo: boolean;
  readonly dryRun: boolean;
  readonly debugType?: 'overview' | 'detail';
}
/** spritesheet 子命令选项。 @req REQ-MAP-020 */
export interface SpritesheetCommandOptions {
  readonly maps: readonly MapKind[];
  readonly inputDir: string;
  readonly outputDir: string;
  readonly dryRun: boolean;
}

/** generator 退出码语义（P1 可观察行为）。 @req REQ-MAP-020 */
export type GeneratorExitCode = 0 | 1 | 2;
/** 退出语义：0=成功；1=输入文件缺失等（readMapData process.exit(1)）；2=未知 focus city。 @req REQ-MAP-020 */
export interface GeneratorCliContract {
  /**
   * @pure @errors 多个子命令/非法 focusGameCoords/互斥选项 → error。
   * @req REQ-MAP-020
   */
  validate(command: GeneratorCommandName, options: JsonObject): readonly string[];
  /** @pure 产品固定调用（map/graph/spritesheet）。 @req REQ-MAP-020 */
  productInvocations(layout: MapArtifactLayout): readonly Readonly<{
    command: GeneratorCommandName;
    script: string;
    args: readonly string[];
    /** 产出的文件名（相对 outputDir）。 */ readonly outputs: readonly string[];
  }>[];
}

// ---------------------------------------------------------------------------
// 8. 矢量瓦片服务（REQ-MAP-031..041）
// ---------------------------------------------------------------------------

/** 瓦片坐标（XYZ slippy）。 @req REQ-MAP-038 @coords tile(xyz) */
export interface TileCoordinate {
  /** zoom（0..索引最大 zoom 15 有内容）。 @units zoom */ readonly z: number;
  readonly x: number;
  readonly y: number;
}

/** 瓦片层名（MapLibre source-layer）。 @req REQ-MAP-034 */
export type TileLayerName = 'areas' | 'roads' | 'pois';

/**
 * geojson-vt 的 tile 数据（不透明结构；Go=any/interface{}；编码由 TileEncoder 负责）。
 * @req REQ-MAP-033
 */
export type TileLayerData = unknown;

/** /tiles 请求。 @req REQ-MAP-037 */
export interface TileHttpRequest {
  readonly coordinate: TileCoordinate;
  /** If-None-Match 请求头（可选）。 */ readonly ifNoneMatch?: string;
}

/**
 * /tiles 响应（状态机契约）。
 * @req REQ-MAP-037 @pending 原实现没有 404 分支（非 .pbf 路径落静态文件）；
 * 越界坐标/超 zoom 的行为（204 vs 500）P3 需固定，见 INTERFACE-MAP-MAP §6。
 */
export type TileHttpResponse =
  | Readonly<{
      status: 200;
      payload: Bytes;
      etag: string;
      contentType: 'application/x-protobuf';
      cacheControl: 'no-cache';
    }>
  | Readonly<{ status: 204 }>
  | Readonly<{ status: 304; etag: string }>
  | Readonly<{ status: 404 }>
  | Readonly<{ status: 500; error: 'server error' }>;

/** zoom→layer 计划（纯函数；需求 REQ-MAP-034 的 5 段规则）。 @req REQ-MAP-034 @pure */
export interface TileLayerPlanner {
  /** @pure z<4: roadsFar；4≤z<5: roadsFar+pois；5≤z<8: roadsSimple+pois；8≤z<10: areas+roadsSimple+pois；z≥10: areas+roads+pois。 @units zoom */
  planLayers(z: number): readonly Readonly<{ name: TileLayerName; index: TileIndexName }>[];
}

/** 内部 tile 索引名（5 个 geojson-vt 索引）。 @req REQ-MAP-031/033 */
export type TileIndexName = 'areas' | 'roads' | 'roadsSimple' | 'roadsFar' | 'pois';

/** geojson-vt 参数。 @req REQ-MAP-033 */
export interface GeojsonVtOptions {
  readonly maxZoom: 15;
  readonly indexMaxZoom: 4;
  readonly buffer: 64;
  /** 简化容差（像素）。 */ readonly tolerance: number;
}

/** 单个 geojson-vt 索引。 @req REQ-MAP-033 @pure */
export interface TileIndex {
  /** @pure 无内容 → null。 */
  getTile(coordinate: TileCoordinate): TileLayerData | null;
}

/** 5 个索引集合（启动/重建时构建，之后只读）。 @req REQ-MAP-031 @threadsafe */
export interface TileIndexSet {
  readonly areas: TileIndex;
  readonly roads: TileIndex;
  readonly roadsSimple: TileIndex;
  readonly roadsFar: TileIndex;
  readonly pois: TileIndex;
}

/**
 * tile 索引构建（过滤 hidden/未拥有 DLC；注入道路宽度 w；道路合并）。
 * @req REQ-MAP-031/033 @pure（除日志）@threadsafe
 */
export interface TileIndexBuilder {
  /**
   * @pure @errors 非法 GeoJSON/几何缺失。
   * @param guardOk 已启用 DLC guard 判定（REQ-MAP-026/027）。
   @units pixel */
  build(
    featureCollection: MapGeoJson,
    guardOk: (guard: DlcGuardValue | undefined) => boolean,
    options: Readonly<{ roadWidth: (props: RoadFeature['properties']) => MapMeters }>,
  ): TileIndexSet;
}

/**
 * 服务端道路合并（mergeRoadPieces；低 zoom 保持道路可见）。
 * 规则：仅 LineString；分组 key=type|class|secret（class=freeway/other）；
 * 端点 key=(lng,lat) 保留 5 位小数；按链延伸/反转；props 取链首（候选缺陷 BUG-CAND-001）。
 * @req REQ-MAP-032 @pure @threadsafe
 */
export interface RoadMergeService {
  /** @pure 非 LineString feature 被跳过；输出顺序不保证。 */
  mergeRoadPieces(features: readonly MapGeoJsonFeature[]): readonly MapGeoJsonFeature[];
  /** @pure 端点 key（调试/测试用）。 @coords lngLat */
  endpointKey(lngLat: LngLat): string;
}

/** vt-pbf 编码器。 @req REQ-MAP-035 @pure */
export interface TileEncoder {
  /** @pure 无 layer → null（调用方回 204）；编码异常 → error（调用方回 500）。 */
  encode(layers: Readonly<Partial<Record<TileLayerName, TileLayerData>>>): Bytes | null;
}

/** tile 缓存。 @req REQ-MAP-036 @stateful @threadsafe */
export interface TileCache {
  /** @stateful @pure（读） */
  get(coordinate: TileCoordinate): Bytes | undefined;
  /** @stateful 超过 TILE_CACHE_MAX_ENTRIES 时整体清空后写入。 */
  set(coordinate: TileCoordinate, payload: Bytes): void;
  /** @stateful 地图重建时调用。 */
  clear(): void;
  /** @stateful */
  readonly size: number;
}

/**
 * 瓦片生成服务（getTile 语义；HTTP 层只做状态映射）。
 * @req REQ-MAP-031/035/036/037 @stateful @cached @threadsafe
 */
export interface MapTileService {
  /** @stateful @cached 无内容 → null。 */
  getTile(coordinate: TileCoordinate): Bytes | null;
  /** @pure ETag 当前值（形如 "tiles-<epochMs>"）。 */
  currentEtag(): string;
  /** @stateful 地图重建（DLC 变化）后调用：重建索引、清缓存、换 ETag。 */
  rebuild(featureCollection: MapGeoJson, guardOk: (guard: DlcGuardValue | undefined) => boolean): void;
  /** @stateful HTTP 语义封装（200/204/304/404/500）。 */
  handle(request: TileHttpRequest): TileHttpResponse;
}

/** 瓦片坐标换算/合法性（纯函数）。 @req REQ-MAP-038 @pure */
export interface TileCoordinateMath {
  /** @pure slippy：x=floor((lng+180)/360·2^z)，y=floor((1−ln(tanφ+secφ)/π)/2·2^z)。 @coords lngLat */
  lngLatToTile(lngLat: LngLat, z: number): Readonly<{ x: number; y: number }>;
  /** @pure x/y ∈ [0,2^z)；z 为整数且 ≥0。 */
  isValid(coordinate: TileCoordinate): boolean;
  /** @pure z>15 时的行为（overzoom 由客户端处理）；@pending P3 固定 204/500。 @units zoom */
  isIndexableZoom(z: number): boolean;
}

/** 瓦片 feature 属性契约（客户端依赖字段；server 透传全部属性）。 @req REQ-MAP-041 */
export interface TileFeatureProperties {
  readonly type: string;
  readonly roadType?: string;
  readonly secret?: boolean;
  /** server 注入的道路宽度（地图米）。 @units mapMeters */ readonly w?: MapMeters;
  readonly poiType?: string;
  readonly sprite?: string;
  readonly name?: string;
  readonly scaleRank?: number;
  readonly capital?: number;
  readonly color?: number;
  readonly zIndex?: number;
  readonly dlcGuard?: DlcGuardValue;
}

/** 瓦片属性策略（必需集合/注入规则）。 @req REQ-MAP-041 @pure */
export interface TilePropertyPolicy {
  /** @pure 客户端必需属性名集合（裁剪时不得移除）。 */
  requiredPropertyNames(): readonly (keyof TileFeatureProperties)[];
  /** @pure 为 road feature 注入 w（不修改输入；返回新 props）。 @units mapMeters */
  withRoadWidth<T extends RoadFeature['properties']>(props: T, width: MapMeters): T & Readonly<{ w: MapMeters }>;
}

// ---------------------------------------------------------------------------
// 9. MapLibre style / 静态资源契约（REQ-MAP-039/040）
// ---------------------------------------------------------------------------

/** MapLibre style 版本。 @req REQ-MAP-040 */
export type MapLibreStyleVersion = 8;

/** MapLibre vector source。 @req REQ-MAP-040 */
export interface MapLibreVectorSource {
  readonly type: 'vector';
  /** [/tiles/{z}/{x}/{y}.pbf]。 */ readonly tiles: readonly string[];
  /** 0。 @units zoom */ readonly minzoom: number;
  /** 15。 @units zoom */ readonly maxzoom: number;
}
/** MapLibre geojson source（路线等本地数据）。 @req REQ-MAP-040 */
export interface MapLibreGeoJsonSource {
  readonly type: 'geojson';
  readonly data: JsonValue;
}
export type MapLibreSource = MapLibreVectorSource | MapLibreGeoJsonSource;

/** MapLibre layer（filter/layout/paint 为不透明表达式 JSON）。 @req REQ-MAP-040 */
export interface MapLibreLayer {
  readonly id: string;
  readonly type: 'background' | 'fill' | 'line' | 'symbol' | 'circle';
  readonly source?: string;
  /** source-layer（areas/roads/pois）。 */ readonly 'source-layer'?: TileLayerName;
  readonly filter?: JsonValue;
  readonly layout?: JsonObject;
  readonly paint?: JsonObject;
  readonly minzoom?: number;
  readonly maxzoom?: number;
}

/** MapLibre style（与 web.ts 的渲染契约互链）。 @req REQ-MAP-040 */
export interface MapLibreStyle {
  readonly version: MapLibreStyleVersion;
  /** sprite URL（origin + '/sprites'）。 */ readonly sprite: string;
  readonly sources: Readonly<Record<string, MapLibreSource>>;
  readonly layers: readonly MapLibreLayer[];
  /** 无 glyphs（无 text 图层；城市标签由 HTML marker 渲染）。 */ readonly glyphs?: never;
}

/** style 构建输入。 @req REQ-MAP-040 */
export interface MapLibreStyleInput {
  /** 站点 origin（location.origin）。 */ readonly origin: string;
  readonly theme: 'light' | 'dark';
}

/** MapLibre style 提供者（纯函数；客户端使用）。 @req REQ-MAP-040 @pure */
export interface MapLibreStyleProvider {
  /** @pure 生成 version 8 style（sources/layers/URL 见需求 §3.8）。 */
  style(input: MapLibreStyleInput): MapLibreStyle;
}

/** style 契约常量（客户端依赖；不得随意改名）。 @req REQ-MAP-040 */
export declare const MAPLIBRE_STYLE_VERSION: 8;
export declare const MAPLIBRE_SPRITE_URL_PATH: '/sprites';
export declare const MAPLIBRE_TILES_URL_TEMPLATE: '/tiles/{z}/{x}/{y}.pbf';
export declare const MAPLIBRE_SOURCE_ID_GAME: 'game';
export declare const MAPLIBRE_SOURCE_LAYER_AREAS: 'areas';
export declare const MAPLIBRE_SOURCE_LAYER_ROADS: 'roads';
export declare const MAPLIBRE_SOURCE_LAYER_POIS: 'pois';
export declare const MAPLIBRE_LAYER_IDS: readonly [
  'land', 'mapAreas', 'prefabs', 'roads-case', 'roads', 'ferries',
  'route-casing', 'route', 'road-shields', 'company-icons', 'facility-icons'
];

/** 静态资源响应（/maplibre/*、/sprites*、web 资产）。 @req REQ-MAP-039 */
export type StaticAssetResponse =
  | Readonly<{ status: 200; payload: Bytes; contentType: string; cacheControl: 'no-cache' }>
  | Readonly<{ status: 404 }>
  | Readonly<{ status: 403 }>;

/** MapLibre/sprites 静态资源服务。 @req REQ-MAP-039 @stateful（只读文件系统缓存可选） */
export interface MapAssetService {
  /** /maplibre/<file>：仅 basename，防路径穿越；缺失 → 404。 @stateful */
  getMaplibreAsset(pathname: string): StaticAssetResponse;
  /** /sprites(@2x)?.json|png：来自 sprites 目录；缺失 → 404。 @stateful */
  getSpriteAsset(pathname: string): StaticAssetResponse;
  /** 通用静态文件（Web assets）；含 '..' 的路径 → 403；缺失 → 404。 @stateful */
  getStaticAsset(pathname: string): StaticAssetResponse;
}

// ---------------------------------------------------------------------------
// 10. DLC 守卫运行期（REQ-MAP-026/027/028/029/030/045/051）
// ---------------------------------------------------------------------------

/** 地图 DLC 模式（settings.mapDlc）。 @req REQ-MAP-028 */
export type MapDlcMode = 'owned' | 'all';

/**
 * game.log mounted DLC 检测（纯函数）。
 * @req REQ-MAP-026 @pure
 */
export interface GameLogDlcDetector {
  /**
   * 解析正则 GAME_LOG_MOUNTED_LINE_PATTERN；过滤掉不在 scsSourceToGuard 或 guard=0 的文件；
   * 去重排序；无 mounted 行 → null（保持旧状态）。
   * @pure @errors 读取失败由调用方处理（本方法只接收文本）。
   */
  detect(logText: string, catalog: DlcGuardCatalog): readonly string[] | null;
}

/** DLC 运行期状态。 @req REQ-MAP-026/027/028 @coords none */
export interface DlcRuntimeState {
  /** mounted 地图 DLC 文件名；null=未知（显示全部）。 */
  readonly mountedFiles: readonly string[] | null;
  /** 大写州码（/api/mapdlc owned）。 */ readonly ownedStateNames: readonly string[];
  readonly enabledGuards: ReadonlySet<DlcGuardValue>;
  readonly mode: MapDlcMode;
  /** 未知 guard 编号（catalog 中空集合的新 guard；仅告警）。 */ readonly unknownGuards: ReadonlySet<DlcGuardValue>;
}

/**
 * DLC 运行期服务（启动检测 + 热更新 + owned/all 切换）。
 * @req REQ-MAP-026/027/028/029/051 @stateful
 */
export interface MapDlcRuntime {
  /** @pure 当前状态快照（ownedStateNames 由检测结果派生）。 @req REQ-MAP-051 */
  state(): DlcRuntimeState;
  /**
   * 收到新的 game.log 文本（启动/轮询）：mounted 列表变化时重建 guard 集合并返回 true。
   * @stateful @mutates @errors 解析失败 → false（保持旧状态）。
   * @req REQ-MAP-026/029
   */
  onGameLogText(logText: string): boolean;
  /** @stateful 切换 owned/all；返回是否改变。 @req REQ-MAP-028 */
  setMode(mode: MapDlcMode): boolean;
  /** @stateful @pure 计算可用节点（依赖 graph）。 @req REQ-MAP-027 */
  usableNodes(graph: GraphData): ReadonlySet<NodeUid>;
}

/**
 * DLC 热更新轮询（30s + mtime 变化才解析；变化后 rebuild tile/routing 并广播 mapdata）。
 * @req REQ-MAP-029/030 @stateful @async
 */
export interface MapDlcHotReloader {
  /**
   * @stateful 返回是否触发重建（mtime 未变/读取失败/mounted 未变 → false）。
   * @async 回调顺序：tile 重建 → 广播 mapdata → replan（由上层注入）。
   @units milliseconds */
  poll(input: Readonly<{
    gameLogMtimeMs: number | undefined;
    readGameLogText: () => string | null;
    onChanged: (state: DlcRuntimeState) => Promise<void>;
  }>): Promise<boolean>;
}

/** 地图相关设置视图（settings 由 REQ-UIAPI 持久化；此处只读子集）。 @req REQ-MAP-028 */
export interface MapSettingsView {
  readonly mapDlc: MapDlcMode;
}

// ---------------------------------------------------------------------------
// 11. 尺度与道路宽度（REQ-MAP-046/047/048/049）
// ---------------------------------------------------------------------------

/**
 * 道路宽度计算（roadWidthMapM；纯函数）。
 * w = round((lanes×LANE_M + max(0,offset) + 0.5×(shL+shR)) × MAP_M_PER_GAME_M)；
 * lanes 为 0 时按 ROAD_WIDTH_FALLBACK_LANES[roadType] fallback。
 * @req REQ-MAP-047 @pure @threadsafe
 */
export interface RoadWidthCalculator {
  /** @pure @units mapMeters */
  roadWidthMapM(props: RoadFeature['properties']): MapMeters;
  /** @pure 车道数合并/fallback 规则。 @units count */
  laneCount(props: Pick<RoadFeature['properties'], 'leftLanes' | 'rightLanes' | 'roadType'>): number;
}

/** 地图尺度服务（导航复用 navigation.ts MapScale；本接口增加 lane 常量视图）。 @req REQ-MAP-046 @req REQ-MAP-047 @req REQ-MAP-048 @pure */
export interface MapScaleService extends MapScale {
  /** 车道宽（游戏米）。 @units gameMeters */ laneM(): MapMeters;
}

// ---------------------------------------------------------------------------
// 12. 地图 HTTP API（REQ-MAP-042/043/044/045；传输框架属 REQ-UIAPI）
// ---------------------------------------------------------------------------

/** /api/meta 响应。 @req REQ-MAP-042 @coords lngLat */
export interface MapMetaResponse {
  /** 城市点包围盒 [minLng,minLat,maxLng,maxLat]；无城市时 [180,90,-180,-90]。 */
  readonly bounds: readonly [number, number, number, number];
  /** 地图米/游戏单位（≈19.7553）。 @units mapMeters/@units gameMeters */ readonly mapMPerGameM: number;
  /** 车道宽（游戏米）。 @units gameMeters */ readonly laneM: number;
}

/** /api/cities 条目。 @req REQ-MAP-043 */
export interface MapCityEntry {
  readonly name: string;
  /** scaleRank（缺省 5）。 */ readonly rank: number;
  /** capital（0/1/2；缺省 0）。 */ readonly capital: number;
  /** @coords lngLat */ readonly lngLat: LngLat;
}

/** /api/search 条目（地图本地搜索）。 @req REQ-MAP-044 */
export interface MapSearchEntry {
  readonly kind: 'city' | 'company' | 'favourite';
  readonly name: string;
  /** city→state(countryToken)；company→city 名或 token；favourite→'Favourite'。 */
  readonly detail: string;
  /** @coords lngLat */ readonly lngLat: LngLat;
}

/** /api/mapdlc 响应。 @req REQ-MAP-045 */
export interface MapDlcResponse {
  readonly owned: readonly string[];
  readonly detected: boolean;
  readonly mode: MapDlcMode;
}

/**
 * 地图 HTTP API（仅 map 字段；HTTP 框架/auth/caching 属 REQ-UIAPI）。
 * @req REQ-MAP-042/043/044/045 @pending 与 REQ-UIAPI 对齐路由注册/错误格式（409/400 等）。
 */
export interface MapHttpApi {
  /** GET /api/meta。 @pure */
  meta(): MapMetaResponse;
  /** GET /api/cities（过滤未拥有州）。 @stateful */
  cities(): readonly MapCityEntry[];
  /** GET /api/search?q=（trim+lower；<2 字符→[]；收藏夹优先）。 @stateful */
  search(query: string): readonly MapSearchEntry[];
  /** GET /api/mapdlc。 @pure */
  mapDlc(): MapDlcResponse;
}

/** 静态资源服务合并视图（/api/meta 之外的地图静态面）。 @req REQ-MAP-039 */
export interface MapStaticHttpApi {
  /** @stateful */
  get(pathname: string): StaticAssetResponse;
}

// ---------------------------------------------------------------------------
// 13. 启动加载与数据完整性（REQ-MAP-022/052）
// ---------------------------------------------------------------------------

/** 启动失败/降级分类（见 INTERFACE-MAP-MAP §6 行为表）。 @req REQ-MAP-052 */
export type MapDataFailureKind =
  | 'missingParserJson'
  | 'corruptParserJson'
  | 'missingReference'
  | 'missingGeoJson'
  | 'corruptGeoJson'
  | 'missingSprites'
  | 'missingRoundabouts'
  | 'missingGameLog'
  | 'hotReloadFailure';

/** 地图数据失败/降级信息。 @req REQ-MAP-052 */
export interface MapDataFailure {
  readonly kind: MapDataFailureKind;
  readonly message: string;
  /** 相关文件（可选）。 */ readonly file?: string;
  /** true=致命（启动失败）；false=降级（继续运行）。 */ readonly fatal: boolean;
}

/** 启动加载结果（server 启动所需全部地图数据）。 @req REQ-MAP-022/023/024/025 */
export interface MapStartupData {
  readonly graphAndMapData: GraphAndMapData;
  readonly runtimeTables: RuntimeMapTables;
  readonly stops: readonly Stop[];
  readonly geoJson: MapGeoJson;
  /** GeoJSON 城市标签点（/api/cities 与 bounds 用）。 */ readonly cityLabels: readonly CityFeature[];
  /** 城市点包围盒。 @coords lngLat */ readonly cityBounds: readonly [number, number, number, number];
  /** 降级信息（例如 roundabouts 缺失、game.log 缺失）。 */ readonly degradations: readonly MapDataFailure[];
}

/**
 * 启动加载服务（顺序：parser JSON+graph+roundabouts → runtime tables → geoJSON → bounds）。
 * @req REQ-MAP-022/023/024/025 @stateful @async @errors 致命失败 → error（Go 版）；
 * 原 TS 实现部分场景 process.exit（REQ-CLEANUP-MAP-007）。
 */
export interface MapStartupService {
  /** @async @errors @mutates 无 @stateful */
  load(input: Readonly<{
    parserSource: MapFileSource;
    geoJsonPath: string;
    gameLogAvailable: boolean;
  }>): Promise<MapStartupData>;
}

// ---------------------------------------------------------------------------
// 14. 地图数据变更通知（REQ-MAP-030；传输属 REQ-UIAPI）
// ---------------------------------------------------------------------------

/** 地图数据变更 WS 通知（DLC 变化后广播）。 @req REQ-MAP-030 @req REQ-NAV-054 */
export type MapDataChangedMessage = MapDataMessage;

/** 地图数据变更事件（服务端内部事件）。 @req REQ-MAP-029/030 */
export interface MapDataChangedEvent {
  readonly type: 'mapDataChanged';
  readonly state: DlcRuntimeState;
  /** 变更后需重建的产物：tile/路由/停靠点。 */ readonly rebuild: readonly ('tiles' | 'routes' | 'stops')[];
}

// ---------------------------------------------------------------------------
// 15. 聚合入口（地图域依赖注入；Go 侧为结构体）
// ---------------------------------------------------------------------------

/**
 * 地图域聚合入口：每个可替换实现面一个 provider。
 * @req REQ-MAP-001..052 @pending 与 REQ-SERVER/REQ-UIAPI 的接线待其接口定稿
 */
export interface MapDomain {
  readonly artifactLayout: MapArtifactLayout;
  readonly buildStateStore: MapBuildStateStore;
  readonly readiness: MapReadinessChecker;
  readonly builder: MapBuilder;
  readonly commandBuilder: GeneratorCommandBuilder;
  readonly cli: GeneratorCliContract;
  readonly fileSourceFactory: (baseDir: string) => MapFileSource;
  readonly startup: MapStartupService;
  readonly runtimeTables: RuntimeMapTableBuilder;
  readonly stopsIndex: StopsIndexBuilder;
  readonly geoJsonConverter: MapGeoJsonConverter;
  readonly geoJsonSerializer: GeoJsonSerializer;
  readonly roadCoalescing: RoadCoalescingService;
  readonly dlcGuardAssigner: DlcGuardAssigner;
  readonly graphBuilder: GraphArtifactBuilder;
  readonly graphSerializer: GraphJsonSerializer;
  readonly graphReader: GraphJsonReader;
  readonly speedRules: GraphSpeedRules;
  readonly spriteBuilder: SpriteSheetBuilder;
  readonly spriteWriter: SpriteSheetWriter;
  readonly tileIndexBuilder: TileIndexBuilder;
  readonly roadMerge: RoadMergeService;
  readonly tileLayerPlanner: TileLayerPlanner;
  readonly tileEncoder: TileEncoder;
  readonly tilePropertyPolicy: TilePropertyPolicy;
  readonly tileCoordinates: TileCoordinateMath;
  readonly tileService: MapTileService;
  readonly styleProvider: MapLibreStyleProvider;
  readonly assetService: MapAssetService;
  /** 每个地图一个投影（ATS/ETS2；复用 navigation.ts）。 @req REQ-MAP-050 @pure */
  projection(map: MapKind): ProjectionService;
  /** 经纬度距离/方位（haversine；复用 navigation.ts）。 @req REQ-MAP-049 */
  readonly geo: GeoMath;
  readonly scale: MapScaleService;
  readonly roadWidth: RoadWidthCalculator;
  readonly dlcCatalog: (map: MapKind) => DlcGuardCatalog;
  readonly dlcRuntime: MapDlcRuntime;
  readonly dlcHotReloader: MapDlcHotReloader;
  readonly httpApi: MapHttpApi;
  readonly staticHttpApi: MapStaticHttpApi;
}
