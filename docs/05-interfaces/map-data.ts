/**
 * 05-interfaces/map-data.ts — map/parser JSON 数据契约唯一权威（P2-W2l，ADR-009）
 *
 * 决策
 * ----
 * ADR-009（Q-IF-01）：parser.ts §12（生产者视图）、navigation.ts 数据面、map.ts（加载/瓦片）、
 * generator.ts §3（生成器消费视图）中的 map/parser JSON 类型**统一以本文件为唯一权威**。
 * - 本文件只声明**数据 schema**（类型/字段/JSON 编码），不声明服务接口（服务接口仍在
 *   parser.ts / map.ts / navigation.ts / generator.ts）。
 * - 其他接口文件在后续 owner task 中改为 re-export 本文件类型（迁移清单见 §7 与本文件头注）；
 *   本次（task-35）只创建本文件与映射文档，**未修改**上述文件。
 * - 字段以 parser 实际输出为准（REQ-PARSER OUT-004..027 + REQ-MAP §3.6）；消费方只能窄化。
 *
 * REQ 覆盖
 * --------
 * - REQ-PARSER：OUT-001..027（输出文件/字段/JSON 编码）、ASM-006..023（POI/海拔/dividers）、
 *   DEF-006..032（def 数据形状）、SEC（item 形状）；共 27 条 OUT + 相关 DEF/SEC/ASM。
 * - REQ-MAP：003..019（GeoJSON/graph/sprites 中引用的共享数据/枚举）、021..025（parser JSON
 *   消费清单/读取规则）、§3.6（libs/map 数据契约与枚举）。
 * - 相关文档：INTERFACE-MAP-MAPDATA.md（类型↔REQ↔测试矩阵/字段表/重叠处理/迁移清单）。
 *
 * 约定（字段注释）
 * --------------
 * - @units：gameMeters（游戏米）/mapMeters（投影米）/radians/degrees/fraction/px/count/
 *   gameMinutes/realSeconds；未标注的 number 按字段语义由引用 REQ 定义。
 * - @json：hex（bigint→小写十六进制字符串）、omit（undefined 字段省略）、int、bool、array、order。
 * - ?：可空/可选字段（JSON 中缺失）；空数组恒输出（可为 []）。
 * - 坐标：parser 输出游戏坐标（x=gameX、y=gameZ、z=高度）；WGS84/LCC 投影由 REQ-MAP 消费层负责。
 * - 数组顺序：按 REQ-PARSER 各 OUT 条目（sector 遍历顺序/算法排序）；消费方不得依赖未定义顺序。
 *
 * 校验
 * ----
 * cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext
 *   --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/map-data.ts
 */

import type {
  Degrees,
  GameMeters,
  MapDataKey,
  MapKind,
  MapMeters,
  NodeUid,
  ItemUid,
  Radians,
  UnitHeading,
} from './libs';

// 基础类型权威 = libs.ts（ADR-008）。本文件 re-export 这些符号以保持 map-data 的公开
// API 兼容；自身不再重复声明（task-80 C2 收敛：libs+map-data 组 8 名 -> 0）。
// 依赖方向：libs.ts -> map-data.ts（无环）；map/parser JSON schema 权威仍在本文件（ADR-009）。
export type {
  Degrees,
  GameMeters,
  MapDataKey,
  MapKind,
  MapMeters,
  NodeUid,
  ItemUid,
  Radians,
  UnitHeading,
};

// ============================================================================
// 0. 原语 / 单位 / 枚举 / key 常量
// ============================================================================

/** 语言中立 JSON 值（bigint 仅内存；序列化为小写 hex）。 */
export type JsonPrimitive = string | number | boolean | null;
export type JsonValue = JsonPrimitive | bigint | readonly JsonValue[] | { readonly [key: string]: JsonValue };
export interface JsonObject { readonly [key: string]: JsonValue; }

// 地图名 / UID / 角度/距离单位别名由 libs.ts 声明并在文件头 re-export（ADR-008；task-80）。

/** SCS 字符串 token（[0-9a-z_]{1,12}；输出为小写）。 */
export type Token = string;

/** DLC 守卫编号（0=基础地图；ATS 0..69，ETS2 0..25）。 */
export type DlcGuardValue = number;

/** 地图元素类型（与 libs/map/constants.ts ItemType 一致；全值表）。 */
export enum ItemType {
  Terrain = 1,
  Building = 2,
  Road = 3,
  Prefab = 4,
  Model = 5,
  Company = 6,
  Service = 7,
  CutPlane = 8,
  Mover = 9,
  NoWeather = 11,
  City = 12,
  Hinge = 13,
  MapOverlay = 18,
  Ferry = 19,
  Sound = 21,
  Garage = 22,
  CameraPoint = 23,
  Trigger = 34,
  FuelPump = 35,
  Sign = 36,
  BusStop = 37,
  TrafficRule = 38,
  BezierPatch = 39,
  Compound = 40,
  TrajectoryItem = 41,
  MapArea = 42,
  FarModel = 43,
  Curve = 44,
  CameraPath = 45,
  Cutscene = 46,
  Hookup = 47,
  VisibilityArea = 48,
  Gate = 49,
}

/** 地图区域颜色（客户端 9 色数组索引）。 */
export enum MapAreaColor {
  Road = 0,
  Light = 1,
  Dark = 2,
  Green = 3,
  NavRed = 4,
  NavGreen = 5,
  NavBlue = 6,
  NavYellow = 7,
  NavPurple = 8,
}

/** 地图 overlay 类型（REQ-PARSER SEC-015）。 */
export enum MapOverlayType {
  Road = 0,
  Parking = 1,
  Landmark = 4,
}

/** spawn point 类型（PPD/POI；REQ-PARSER 附录 C）。 */
export enum SpawnPointType {
  None = 0,
  TrailerPos = 1,
  UnloadEasyPos = 2,
  GasPos = 3,
  ServicePos = 4,
  TruckStopPos = 5,
  WeightStationPos = 6,
  TruckDealerPos = 7,
  Hotel = 8,
  Custom = 9,
  Parking = 10,
  Task = 11,
  MeetPos = 12,
  CompanyPos = 13,
  GaragePos = 14,
  BuyPos = 15,
  RecruitmentPos = 16,
  CameraPoint = 17,
  BusStation = 18,
  UnloadMediumPos = 19,
  UnloadHardPos = 20,
  UnloadRigidPos = 21,
  WeightCatPos = 22,
  CompanyUnloadPos = 23,
  TrailerSpawn = 24,
  LongTrailerPos = 25,
}

/** 交通信号灯类型（PPD semaphores.type）。 */
export enum TrafficSemaphoreType {
  Profile = 0,
  ModelOnly = 1,
  TrafficLight = 2,
  TrafficLightMinor = 3,
  TrafficLightMajor = 4,
  BarrierManualTimed = 5,
  BarrierDistance = 6,
  TrafficLightBlockable = 7,
  BarrierGas = 8,
  TrafficLightVirtual = 9,
  BarrierAutomatic = 10,
}

/** 车道限速等级（graph 限速表键；REQ-MAP §3.6）。 */
export type LaneSpeedClass =
  | 'localRoad'
  | 'dividedRoad'
  | 'expressway'
  | 'motorway'
  | 'freeway'
  | 'slowRoad';

/** 道路种类（由 road look 推断；REQ-MAP §3.6，非 parser JSON 字段）。 */
export type RoadType =
  | 'freeway'
  | 'divided'
  | 'local'
  | 'train'
  | 'tram'
  | 'no_vehicles'
  | 'unknown';

/** POI 设施图标（REQ-MAP §3.6 / REQ-PARSER OUT-018）。 */
export type FacilityIcon =
  | 'parking_ico'
  | 'gas_ico'
  | 'service_ico'
  | 'weigh_station_ico'
  | 'dealer_ico'
  | 'garage_large_ico'
  | 'recruitment_ico';

/** 地图数据文件名 key（25 个；REQ-PARSER OUT-001）。 */
export const MAP_DATA_KEYS = [
  'nodes',
  'elevation',
  'roads',
  'ferries',
  'prefabs',
  'companies',
  'models',
  'mapAreas',
  'pois',
  'dividers',
  'trajectories',
  'triggers',
  'signs',
  'cutscenes',
  'cities',
  'countries',
  'companyDefs',
  'roadLooks',
  'prefabDescriptions',
  'modelDescriptions',
  'signDescriptions',
  'achievements',
  'routes',
  'mileageTargets',
  'cargoes',
] as const;

/** def 模式输出 key（10 个；REQ-PARSER OUT-002）。 */
export const DEF_DATA_KEYS = [
  'countries',
  'companyDefs',
  'roadLooks',
  'prefabDescriptions',
  'modelDescriptions',
  'signDescriptions',
  'achievements',
  'routes',
  'mileageTargets',
  'cargoes',
] as const;

// MapDataKey 由 libs.ts 声明并 re-export（与 MAP_DATA_KEYS 集合一致；task-80 已核对 25/25）。
export type DefDataKey = (typeof DEF_DATA_KEYS)[number];

/**
 * JSON 序列化规则（REQ-PARSER OUT-003 / SER-01..06）。
 * @json 本对象是规则声明，不是运行时配置；Go 实现必须等价。
 */
export const MAP_DATA_JSON_RULES = {
  /** 对象字段顺序 = 插入顺序；数组顺序见各数组字段。 */
  keyOrder: 'insertion',
  /** bigint → 小写 hex 字符串（无 0x、无补齐）。 */
  bigint: 'lowercase-hex',
  /** undefined 对象字段省略；数组元素 undefined → null。 */
  undefinedFields: 'omit',
  undefinedArrayItems: 'null',
  /** 缩进 2 空格；UTF-8；无尾随换行。 */
  indent: 2,
  eofNewline: false,
  /** 可选字段缺失 vs 0/false 必须可区分（消费方不得把缺失当 0）。 */
  optionalSemantics: 'absent-or-value',
} as const;

/** 带 token 的包装（REQ-PARSER OUT-003）。 */
export type WithToken<T> = T & { readonly token: string };
/** 带 path 的包装（REQ-PARSER OUT-003）。 */
export type WithPath<T> = T & { readonly path: string };

// ============================================================================
// 1. def 侧数据（10 个 DefData key 的元素；REQ-PARSER OUT-002/005..012/019..021）
// ============================================================================

/** 城市区域（REQ-PARSER OUT-005）。 */
export interface CityArea {
  readonly uid: ItemUid;
  readonly type: ItemType.City;
  readonly x: number;
  readonly y: number;
  readonly token: string;
  readonly hidden: boolean;
  readonly width: number;
  readonly height: number;
}

/** 城市（REQ-PARSER OUT-005）；nameLocalized 恒省略（本地化在 name 中）。 */
export interface City {
  readonly token: string;
  readonly name: string;
  readonly nameLocalized?: string;
  readonly countryToken: string;
  readonly population: number;
  readonly x: number;
  readonly y: number;
  readonly areas: readonly CityArea[];
  readonly dlcGuard: DlcGuardValue;
}

/** 车辆限速三元组（REQ-PARSER OUT-006/DEF-008）。 */
export interface SpeedLimitEntry {
  readonly limit: number;
  readonly urbanLimit: number;
  readonly maxLimit: number;
}

/** 国家/州（REQ-PARSER OUT-006）；timeZone 为分钟偏移。 */
export interface Country {
  readonly token: string;
  readonly name: string;
  readonly nameLocalized?: string;
  readonly id: number;
  readonly x: number;
  readonly y: number;
  readonly code: string;
  readonly fuelPrice: number;
  readonly timeZone: number;
  readonly timeZoneName: string;
  readonly secondaryTimeZones: readonly {
    readonly extent: readonly [number, number, number, number];
    readonly timeZone: number;
  }[];
  readonly truckSpeedLimits: Readonly<Partial<Record<LaneSpeedClass, SpeedLimitEntry>>>;
}

/** 公司定义（REQ-PARSER OUT-007）。 */
export interface Company {
  readonly token: string;
  readonly name: string;
  readonly cityTokens: readonly string[];
  readonly cargoInTokens: readonly string[];
  readonly cargoOutTokens: readonly string[];
  readonly dlcGuard: DlcGuardValue;
}

/** 货物（REQ-PARSER OUT-008）；defs 模式 nameLocalized 被移除，all 模式保留原文。 */
export interface Cargo {
  readonly token: string;
  readonly name: string;
  readonly nameLocalized?: string;
  readonly fragility: number;
  readonly volume: number;
  readonly mass: number;
  readonly unitRewardPerKm: number;
  readonly unitLoadTime: number;
  readonly bodyTypes: readonly string[];
  readonly overweight?: true;
  readonly valuable?: true;
  readonly group?: readonly string[];
  readonly dlcGuard: DlcGuardValue;
}

/** 渡轮连接（REQ-PARSER OUT-009）。 */
export interface FerryConnection {
  readonly token: string;
  readonly name: string;
  readonly nameLocalized?: string;
  readonly nodeUid: NodeUid;
  readonly x: number;
  readonly y: number;
  readonly price: number;
  readonly time: number;
  /** 单位未确认（REQ-BUG-CLEANUP-012 / G-17）；P5 校准，本契约暂不强制。 */
  readonly distance: number;
  readonly intermediatePoints: readonly {
    readonly x: number;
    readonly y: number;
    readonly rotation: Radians;
  }[];
  readonly dlcGuard: DlcGuardValue;
}

/** 渡轮（REQ-PARSER OUT-009）。 */
export interface Ferry {
  readonly token: string;
  readonly train: boolean;
  readonly name: string;
  readonly nameLocalized?: string;
  readonly nodeUid: NodeUid;
  readonly prefabUid: ItemUid;
  readonly x: number;
  readonly y: number;
  readonly connections: readonly FerryConnection[];
  readonly dlcGuard: DlcGuardValue;
}

/** 渡轮地图 item（REQ-PARSER OUT-009/SEC-014）。 */
export interface FerryItem extends Ferry {
  readonly uid: ItemUid;
  readonly type: ItemType.Ferry;
}

/** 里程牌（REQ-PARSER OUT-012）；x/y 缺省表示未定位。 */
export interface MileageTarget {
  readonly token: string;
  readonly editorName: string;
  readonly defaultName: string;
  readonly nameVariants: readonly string[];
  readonly distanceOffset: number;
  readonly nodeUid?: NodeUid;
  readonly x?: number;
  readonly y?: number;
  readonly searchRadius?: number;
}

/** 道路 look（输出；REQ-PARSER OUT-019）。name 为运行期额外字段（REQ-PARSER CLEANUP-016）。 */
export interface RoadLook {
  readonly token: string;
  readonly name?: string;
  readonly lanesLeft: readonly string[];
  readonly lanesRight: readonly string[];
  readonly offset?: number;
  readonly laneOffset?: number;
  readonly shoulderSpaceLeft?: number;
  readonly shoulderSpaceRight?: number;
}

/** 标志牌描述（REQ-PARSER OUT-021）。 */
export interface SignDescription {
  readonly name: string;
  readonly modelDesc: string;
  readonly category: string;
  readonly editable: boolean;
}

/** 模型描述（REQ-PARSER OUT-021）。 */
export interface ModelDescription {
  readonly center: { readonly x: number; readonly y: number };
  readonly start: { readonly x: number; readonly y: number };
  readonly end: { readonly x: number; readonly y: number };
  readonly height: number;
}

/** 特殊运输路线（REQ-PARSER OUT-011）。 */
export interface Route {
  readonly token: string;
  readonly fromCity: string;
  readonly toCity: string;
  readonly cargoTokens: readonly string[];
}

/** 成就（联合；REQ-PARSER OUT-010）。 */
export type Achievement =
  | { readonly type: 'visitCityData'; readonly cities: readonly string[]; readonly countryName?: string }
  | {
      readonly type: 'deliveryLogData';
      readonly locations: readonly (
        | { readonly type: 'company'; readonly company: string; readonly city: string }
        | { readonly type: 'city'; readonly city: string }
      )[];
      readonly cargos: readonly string[];
    }
  | {
      readonly type: 'delivery';
      readonly delivery:
        | {
            readonly type: 'company';
            readonly companies: readonly {
              readonly company: string;
              readonly locationType: 'city' | 'country';
              readonly locationToken: string;
            }[];
          }
        | { readonly type: 'city'; readonly cities: readonly { readonly cityToken: string }[] }
        | { readonly type: 'specialTransport' };
    }
  | {
      readonly type: 'eachCompanyData' | 'deliverCargoData';
      readonly role: 'source' | 'target';
      readonly companies: readonly { readonly company: string; readonly city: string }[];
    }
  | { readonly type: 'triggerData'; readonly param: string; readonly count: number }
  | { readonly type: 'eachDeliveryPoint'; readonly sources: readonly string[]; readonly targets: readonly string[] }
  | { readonly type: 'ferryData'; readonly ferryType: 'all' | 'ferry' | 'train'; readonly endpointA?: string; readonly endpointB?: string }
  | { readonly type: 'limitData'; readonly achievementName: string };

// ============================================================================
// 2. 预制件描述子结构（PrefabDescription；REQ-PARSER OUT-020 / BIN-003..016）
// ============================================================================

/** 预制件入口节点。 */
export interface PrefabDescNode {
  readonly x: number;
  readonly y: number;
  readonly z: number;
  readonly rotation: Radians;
  readonly rotationDir: readonly [number, number, number];
  readonly inputLanes: readonly number[];
  readonly outputLanes: readonly number[];
}

/** 导航曲线。 */
export interface NavCurve {
  readonly navNodeIndex: number;
  readonly start: Readonly<{ x: number; y: number; z: number; rotation: Radians; rotationQuat: readonly [number, number, number, number] }>;
  readonly end: Readonly<{ x: number; y: number; z: number; rotation: Radians; rotationQuat: readonly [number, number, number, number] }>;
  readonly nextLines: readonly number[];
  readonly prevLines: readonly number[];
  readonly semaphoreId?: number;
  readonly trafficRule?: string;
}

/** 预制件导航节点。 */
export interface PrefabNavNode {
  readonly type: 'physical' | 'ai';
  readonly endIndex: number;
  readonly connections: readonly {
    readonly targetNavNodeIndex: number;
    readonly curveIndices: readonly number[];
  }[];
}

/** 预制件标志节点。 */
export interface PrefabSignNode {
  readonly x: number;
  readonly y: number;
  readonly z: number;
  readonly rotation: Radians;
  readonly rotationQuat: readonly [number, number, number, number];
  readonly model: string;
  readonly part: string;
}

/** 预制件信号灯节点。 */
export interface PrefabSemaphoreNode {
  readonly x: number;
  readonly y: number;
  readonly z: number;
  readonly rotation: Radians;
  readonly rotationQuat: readonly [number, number, number, number];
  readonly type: TrafficSemaphoreType;
  readonly intervals: readonly number[];
  readonly cycle: number;
  readonly profile: string;
}

/** 预制件道路点。 */
export interface RoadMapPoint {
  readonly type: 'road';
  readonly x: number;
  readonly y: number;
  readonly neighbors: readonly number[];
  readonly lanesLeft: number | 'auto';
  readonly lanesRight: number | 'auto';
  readonly offset: number;
  readonly navNode: {
    readonly node0: number;
    readonly node1: number;
    readonly node2: number;
    readonly node3: number;
    readonly node4: number;
    readonly node5: number;
    readonly node6: number;
    readonly nodeCustom: number;
  };
  readonly navFlags: {
    readonly isStart: boolean;
    readonly isBase: boolean;
    readonly isExit: boolean;
  };
}

/** 预制件多边形点。 */
export interface PolygonMapPoint {
  readonly type: 'polygon';
  readonly x: number;
  readonly y: number;
  readonly neighbors: readonly number[];
  readonly color: MapAreaColor;
  readonly roadOver: boolean;
}

/** 预制件地图点联合。 */
export type MapPoint = RoadMapPoint | PolygonMapPoint;

/** 预制件描述（REQ-PARSER OUT-020）。 */
export interface PrefabDescription {
  readonly nodes: readonly PrefabDescNode[];
  readonly mapPoints: readonly MapPoint[];
  readonly spawnPoints: readonly { readonly x: number; readonly y: number; readonly type: SpawnPointType }[];
  readonly triggerPoints: readonly { readonly x: number; readonly y: number; readonly action: string }[];
  readonly navCurves: readonly NavCurve[];
  readonly navNodes: readonly PrefabNavNode[];
  readonly signs: readonly PrefabSignNode[];
  readonly semaphores: readonly PrefabSemaphoreNode[];
}


// ============================================================================
// 3. 地图 item 数据（MapData 元素；REQ-PARSER OUT-004/013..018、SEC）
// ============================================================================

/** 地图节点（REQ-PARSER OUT-004）。 */
export interface Node {
  readonly uid: NodeUid;
  readonly x: number;
  readonly y: number;
  /** 高度（米；sector Y /256）。 */
  readonly z: number;
  /** 偏航角（弧度；由四元数计算）。 */
  readonly rotation: Radians;
  readonly rotationQuat: readonly [number, number, number, number];
  readonly forwardItemUid: NodeUid;
  readonly backwardItemUid: NodeUid;
  readonly forwardCountryId: number;
  readonly backwardCountryId: number;
}

/** 道路（REQ-PARSER OUT-013）。 */
export interface Road {
  readonly uid: ItemUid;
  readonly type: ItemType.Road;
  readonly x: number;
  readonly y: number;
  readonly dlcGuard: DlcGuardValue;
  readonly hidden?: true;
  readonly secret?: true;
  readonly roadLookToken: string;
  readonly startNodeUid: NodeUid;
  readonly endNodeUid: NodeUid;
  /** 道路长度（游戏米）。 */
  readonly length: number;
  readonly maybeDivided?: true;
}

/** 预制件 item（REQ-PARSER OUT-014）。 */
export interface Prefab {
  readonly uid: ItemUid;
  readonly type: ItemType.Prefab;
  readonly x: number;
  readonly y: number;
  readonly dlcGuard: DlcGuardValue;
  readonly hidden?: true;
  readonly secret?: true;
  readonly tunnel?: true;
  readonly customSemaphores?: boolean;
  readonly showSemaphores?: boolean;
  readonly token: string;
  readonly nodeUids: readonly NodeUid[];
  readonly originNodeIndex: number;
  readonly ferryLinkUid?: NodeUid;
}

/** 公司实例（REQ-PARSER OUT-007/ASM）。 */
export interface CompanyItem {
  readonly uid: ItemUid;
  readonly type: ItemType.Company;
  readonly x: number;
  readonly y: number;
  readonly token: string;
  readonly cityToken: string;
  readonly prefabUid: ItemUid;
  readonly nodeUid: NodeUid;
}

/** 模型 item（REQ-PARSER OUT-017）。 */
export interface Model {
  readonly uid: ItemUid;
  readonly type: ItemType.Model;
  readonly x: number;
  readonly y: number;
  readonly token: string;
  readonly nodeUid: NodeUid;
  readonly scale: Readonly<{ x: number; y: number; z: number }>;
}

/** 标志牌（REQ-PARSER OUT-017）。 */
export interface Sign {
  readonly uid: ItemUid;
  readonly type: ItemType.Sign;
  readonly x: number;
  readonly y: number;
  readonly token: string;
  readonly nodeUid: NodeUid;
  readonly textItems: readonly string[];
}

/** 触发器（REQ-PARSER OUT-017）。 */
export interface Trigger {
  readonly uid: ItemUid;
  readonly type: ItemType.Trigger;
  readonly x: number;
  readonly y: number;
  readonly dlcGuard: DlcGuardValue;
  readonly secret?: true;
  readonly actions: readonly (readonly [string, readonly string[]])[];
  readonly nodeUids: readonly NodeUid[];
}

/** 过场动画（REQ-PARSER OUT-017）。 */
export interface Cutscene {
  readonly uid: ItemUid;
  readonly type: ItemType.Cutscene;
  readonly x: number;
  readonly y: number;
  readonly dlcGuard: DlcGuardValue;
  readonly secret?: true;
  readonly flags: number;
  readonly tags: readonly string[];
  readonly nodeUid: NodeUid;
  readonly actionStringParams: readonly string[];
}

/** 地图区域（REQ-PARSER OUT-015）。 */
export interface MapArea {
  readonly uid: ItemUid;
  readonly type: ItemType.MapArea;
  readonly x: number;
  readonly y: number;
  readonly dlcGuard: DlcGuardValue;
  readonly secret?: true;
  readonly drawOver?: boolean;
  readonly nodeUids: readonly NodeUid[];
  readonly color: MapAreaColor;
}

/** 地图 overlay（REQ-PARSER OUT-015）。 */
export interface MapOverlay {
  readonly uid: ItemUid;
  readonly type: ItemType.MapOverlay;
  readonly x: number;
  readonly y: number;
  readonly dlcGuard: DlcGuardValue;
  readonly secret?: true;
  readonly overlayType: MapOverlayType;
  readonly token: string;
  readonly nodeUid: NodeUid;
}

/** 建筑（dividers 元素；REQ-PARSER OUT-016）。 */
export interface Building {
  readonly uid: ItemUid;
  readonly type: ItemType.Building;
  readonly x: number;
  readonly y: number;
  readonly scheme?: string;
  readonly startNodeUid: NodeUid;
  readonly endNodeUid: NodeUid;
}

/** 曲线（dividers 元素；REQ-PARSER OUT-016）。 */
export interface Curve {
  readonly uid: ItemUid;
  readonly type: ItemType.Curve;
  readonly x: number;
  readonly y: number;
  readonly subcurves: readonly {
    readonly model: string;
    readonly look: string;
    readonly numBuildings: number;
  }[];
  readonly startNodeUid: NodeUid;
  readonly endNodeUid: NodeUid;
}

/**
 * 地形（sector 内部 item；REQ-PARSER OUT-016/027）。
 * @internal 不输出到 MapData JSON，仅装配过程用于海拔/道路分割。
 */
export interface Terrain {
  readonly uid: ItemUid;
  readonly type: ItemType.Terrain;
  readonly x: number;
  readonly y: number;
  readonly nodeUids: readonly NodeUid[];
}

/** 轨迹 item（REQ-PARSER OUT-017）。 */
export interface TrajectoryItem {
  readonly uid: ItemUid;
  readonly type: ItemType.TrajectoryItem;
  readonly x: number;
  readonly y: number;
  readonly nodeUids: readonly NodeUid[];
  readonly checkpoints: readonly { readonly route: string; readonly checkpoint: string }[];
}

/** sector item 联合（15 类；MapData 只输出其中一部分，Terrain 不输出）。 */
export type MapItem =
  | Road
  | Prefab
  | MapArea
  | CityArea
  | MapOverlay
  | FerryItem
  | CompanyItem
  | Cutscene
  | Trigger
  | Sign
  | Model
  | Terrain
  | Building
  | Curve
  | TrajectoryItem;

// ============================================================================
// 4. POI（REQ-PARSER OUT-018 / ASM-006..012）
// ============================================================================

/** POI 通用字段。 */
export interface BasePoi {
  readonly x: number;
  readonly y: number;
  readonly icon: FacilityIcon | string;
  readonly secret?: boolean;
}

/** 设施 POI（spawn/parking；icon 为 FacilityIcon 或 parking_ico）。 */
export interface FacilityPoi extends BasePoi {
  readonly type: 'facility';
  readonly dlcGuard?: DlcGuardValue;
  readonly prefabUid?: ItemUid;
  readonly prefabPath?: string;
  readonly itemNodeUids?: readonly bigint[];
  readonly fromItemType?: 'prefab' | 'trigger' | 'mapOverlay';
}

/** 道路 POI（road look / road sign）。 */
export interface RoadPoi extends BasePoi {
  readonly type: 'road';
  readonly dlcGuard: DlcGuardValue;
  readonly nodeUid: NodeUid;
}

/** 带标签 POI（landmark/viewpoint/company/ferry/train）。 */
export interface LabeledPoi extends BasePoi {
  readonly type: 'landmark' | 'viewpoint' | 'company' | 'ferry' | 'train';
  readonly label: string;
  readonly dlcGuard?: DlcGuardValue;
  readonly cityToken?: string;
}

/** POI 联合。 */
export type Poi = FacilityPoi | RoadPoi | LabeledPoi;

// ============================================================================
// 5. GeoJSON 共享属性（traffic/exit；与 map.ts §4 Feature 包装的边界）
// ----------------------------------------------------------------------------
// 本文件是这两类**属性数据**的唯一权威（ADR-009 明确列入 Traffic/Exit）；
// GeoJSON Feature/Geometry 包装仍归 map.ts §4（MapGeoJsonFeature/TrafficFeature/
// ExitFeature 的 properties 应改为引用本文件类型；本次未修改 map.ts）。
// ============================================================================

/** 交通设施 sprite（REQ-MAP-011）。 */
export type TrafficSprite = 'roadwork' | 'railcrossing';

/** 交通设施 feature 属性（REQ-MAP-011；真实数据 249 条）。 */
export interface TrafficProperties {
  readonly type: 'traffic';
  readonly sprite: TrafficSprite;
  readonly dlcGuard: DlcGuardValue;
  readonly secret: boolean;
}

/** 高速出口 feature 属性（REQ-MAP-012；真实数据 777 条；仅 ATS）。 */
export interface ExitProperties {
  readonly type: 'exit';
  readonly name: string;
  readonly dlcGuard?: DlcGuardValue;
}

/** traffic sprite 全集（P3 契约测试用）。 */
export const TRAFFIC_SPRITES: readonly TrafficSprite[] = ['roadwork', 'railcrossing'];

// ============================================================================
// 6. 容器 / key 映射 / 兼容别名（REQ-PARSER OUT-001/002/022/023）
// ============================================================================

/** 海拔采样：[x, y, z]（游戏米，四舍五入为整数；REQ-PARSER OUT-022）。 */
export type ElevationSample = readonly [x: number, y: number, z: number];

/** def 模式输出（10 个数组；REQ-PARSER OUT-002）。 */
export interface DefData {
  readonly countries: readonly Country[];
  readonly companyDefs: readonly Company[];
  readonly roadLooks: readonly WithToken<RoadLook>[];
  readonly prefabDescriptions: readonly WithToken<WithPath<PrefabDescription>>[];
  readonly modelDescriptions: readonly WithToken<ModelDescription>[];
  readonly signDescriptions: readonly WithToken<SignDescription>[];
  readonly achievements: readonly WithToken<Achievement>[];
  readonly routes: readonly WithToken<Route>[];
  readonly mileageTargets: readonly MileageTarget[];
  readonly cargoes: readonly Cargo[];
}

/** all 模式输出（25 个数组；REQ-PARSER OUT-001）。 */
export interface MapData extends DefData {
  readonly nodes: readonly Node[];
  readonly elevation: readonly ElevationSample[];
  readonly roads: readonly Road[];
  readonly ferries: readonly Ferry[];
  readonly prefabs: readonly Prefab[];
  readonly companies: readonly CompanyItem[];
  readonly models: readonly Model[];
  readonly mapAreas: readonly MapArea[];
  readonly pois: readonly Poi[];
  readonly dividers: readonly (Building | Curve)[];
  readonly trajectories: readonly TrajectoryItem[];
  readonly triggers: readonly Trigger[];
  readonly signs: readonly Sign[];
  readonly cutscenes: readonly Cutscene[];
  readonly cities: readonly City[];
}

/** MapData key → 元素类型（泛型 loader/序列化器用）。 */
export interface MapDataElementTypes {
  readonly nodes: Node;
  readonly elevation: ElevationSample;
  readonly roads: Road;
  readonly ferries: Ferry;
  readonly prefabs: Prefab;
  readonly companies: CompanyItem;
  readonly models: Model;
  readonly mapAreas: MapArea;
  readonly pois: Poi;
  readonly dividers: Building | Curve;
  readonly trajectories: TrajectoryItem;
  readonly triggers: Trigger;
  readonly signs: Sign;
  readonly cutscenes: Cutscene;
  readonly cities: City;
  readonly countries: Country;
  readonly companyDefs: Company;
  readonly roadLooks: WithToken<RoadLook>;
  readonly prefabDescriptions: WithToken<WithPath<PrefabDescription>>;
  readonly modelDescriptions: WithToken<ModelDescription>;
  readonly signDescriptions: WithToken<SignDescription>;
  readonly achievements: WithToken<Achievement>;
  readonly routes: WithToken<Route>;
  readonly mileageTargets: MileageTarget;
  readonly cargoes: Cargo;
}

/** DefData key → 元素类型。 */
export interface DefDataElementTypes {
  readonly countries: Country;
  readonly companyDefs: Company;
  readonly roadLooks: WithToken<RoadLook>;
  readonly prefabDescriptions: WithToken<WithPath<PrefabDescription>>;
  readonly modelDescriptions: WithToken<ModelDescription>;
  readonly signDescriptions: WithToken<SignDescription>;
  readonly achievements: WithToken<Achievement>;
  readonly routes: WithToken<Route>;
  readonly mileageTargets: MileageTarget;
  readonly cargoes: Cargo;
}

/** 取 MapData 某 key 的元素类型（K extends MapDataKey）。 */
export type MapDataElement<K extends MapDataKey> = MapDataElementTypes[K];
/** 取 DefData 某 key 的元素类型。 */
export type DefDataElement<K extends DefDataKey> = DefDataElementTypes[K];

/** 只取部分 MapData key 的窄视图（generator 消费子集用；REQ-GEN-008）。 */
export type MapDataSubset<K extends readonly MapDataKey[]> = Pick<MapData, K[number]>;
/** 只取部分 DefData key 的窄视图。 */
export type DefDataSubset<K extends readonly DefDataKey[]> = Pick<DefData, K[number]>;

/** DlcGuard 别名（generator/导航旧声明叫 DlcGuard；统一为 DlcGuardValue）。 */
export type DlcGuard = DlcGuardValue;

/**
 * 兼容别名（过渡期；供 parser.ts 等 re-export 前使用）。
 * - parser.ts 现声明 ParserMapData/ParserDefData；迁移后改为
 *   export type { MapData as ParserMapData, DefData as ParserDefData } from './map-data';
 * - generator.ts 现声明 MapData（15 key 子集）；迁移后改为
 *   export type { MapData as GeneratorMapData } 或 MapDataSubset<...>。
 */
export type ParserMapData = MapData;
export type ParserDefData = DefData;

// ============================================================================
// 7. 迁移清单（本文件不执行；由各 owner 后续 task 完成）
// ----------------------------------------------------------------------------
// | 文件 | 现状（重复声明） | 迁移后 | 备注 |
// | parser.ts §12 | Node/Road/.../MapData/DefData 全套 | re-export 本文件；ParserMapData=MapData | 生产者视图保留，字段以本文件为准 |
// | navigation.ts §4 | Node/Road/Prefab/PrefabDescription/Poi/Ferry/... 消费视图 | re-export 本文件；消费窄化用 Pick/自定义 | MapDataLoader 输入仍用 MappedDataForKeys |
// | map.ts §3 | ParserJsonFiles/MapFileSource（文件名/读取器）+ 部分共享类型 re-export | ParserJsonFiles 保留（文件名清单可扩展到 25 key）；数据字段用本文件 | GeoJSON/graph 产物 schema 仍归 map.ts §4/§5 |
// | generator.ts §3 | Node/Road/Prefab/Cargo/Achievement/MapData（15 key 子集） | re-export 本文件 + MapDataSubset<...> | 生成器 CLI 的 key 集合仍归 generator.ts §8 |
// | map.ts §4 | TrafficFeature/ExitFeature properties 内联 | properties 引用 TrafficProperties/ExitProperties | Feature/Geometry 包装仍归 map.ts |
// | 不迁移 | Hashfs*/Sii*/Ppd/Pmg/Dds/Def 中间类型、Hashfs 服务、graph/GeoJSON 包装 | 保持各自域 | 本文件只做数据 schema |
//
// 边界提醒：本文件不包含服务接口（ParserCli/ScsArchiveReader/MapDataLoader/瓦片服务等），
// 这些接口继续留在 parser.ts/map.ts/navigation.ts；它们的数据参数/返回值应引用本文件。

