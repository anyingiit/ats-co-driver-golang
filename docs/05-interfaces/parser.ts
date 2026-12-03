/**
 * 05-interfaces/parser.ts — 打图 parser 域接口定义（P2-W2h 草案）
 *
 * 目的
 * ----
 * 用语言中立的 TypeScript 声明表达 ATS Co-Driver「打图 parser」的全部可观察功能面：
 * CLI 契约、.scs hashfs v2 读取、SII 文本/JSON 转换/schema 校验、原生 addon 端口、
 * PMG/PPD/DDS/TOBJ 二进制解析、图标管线、def 管线、sector 解析、地图装配、
 * 输出 JSON/PNG 契约、错误/降级模型、日志/进度/确定性。
 * 作为 P2 TS 重实现与 P3/P4 Go 实现的契约；Go 侧接口必须能由本文件机械翻译
 * （翻译表见 INTERFACE-MAP-PARSER.md §3）。
 *
 * 覆盖
 * ----
 * - REQ-PARSER-001..273 全部 273 条（逐条映射见 INTERFACE-MAP-PARSER §2；CLI 15 /
 *   SCS 26 / SII 14 / JSON 12 / SCH 21 / BIN 25 / DEF 32 / SEC 27 / ASM 25 / OUT 27 /
 *   ADDON 6 / ERR 18 / LOG 7 / CLEANUP 18）。
 * - 权威需求：docs/refactor/04-requirements/REQ-PARSER.md；字节布局/offset 表见其 §2/§6/§8。
 * - 输出 schema 边界：本文件 §12 的 ParserMapData / ParserDefData 是 parser 生产者视图；
 *   REQ-MAP 的消费者 schema 见 05-interfaces/map.ts 与 REQ-MAP §3.6（互链见 §15 与
 *   INTERFACE-MAP-PARSER §5）。P2 合并窗口建议抽取共享 map-data.ts（见未决问题 Q-IF-01）。
 *
 * 约定（全文件）
 * -------------
 * - @req REQ-PARSER-xxx     对应需求（方法级尽量标注；接口级列出主要聚合 REQ）
 * - @units                  单位：bytes/B、gameMeters、physicalMeters、mapMeters、
 *                           miles、gameMinutes、realSeconds/ms、degrees、radians、
 *                           unitHeading(0..1)、mps、px、percent、fraction
 * - @coords                 ats/ets2、gameXZ、lcc、lngLat、wgs84
 * - @pure / @stateful / @mutates / @async / @cached / @errors / @threadsafe / @pending
 * - @json                   序列化约束（bigint=小写十六进制字符串、undefined 省略、
 *                           2 空格缩进、无尾随换行等）
 * - 语言中立：不出现 Node/Buffer/fs/EventEmitter；字节=Uint8Array（Go=[]byte）；
 *   大整数=bigint（Go=uint64，JSON=hex 字符串）；错误=ParserResult/ParserError
 *   （Go=(T, error) 或 (T, []Diagnostic)）；时间=注入 ParserClock（Go=time 函数）；
 *   枚举=数字/字符串常量（Go=typed const）；ReadonlyMap/ReadonlySet → Go map/set。
 * - 所有异步面当前实现均为同步（parser CLI 单进程），接口保留 Promise 仅用于
 *   I/O 抽象的可替换性（Go 可直接同步；P4 评审允许以同步签名替换并记录）。
 *
 * 校验
 * ----
 * cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext
 *   --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/parser.ts
 * （本文件无外部 import，可独立编译；与其他域文件的类型边界见 §15。）
 */

// ---------------------------------------------------------------------------
// @req 数据契约 / 泛型接口覆盖（C4 补全）：以下 REQ 由本文件的 re-export 或通用
// 接口面承载、无独立导出声明；映射明细见 INTERFACE-MAP-PARSER §0.5/§2。
// @req REQ-PARSER-CLI-012
// @req REQ-PARSER-SEC-010
// @req REQ-PARSER-SEC-024
// @req REQ-PARSER-OUT-001
// @req REQ-PARSER-OUT-002
// @req REQ-PARSER-OUT-004
// @req REQ-PARSER-OUT-005
// @req REQ-PARSER-OUT-006
// @req REQ-PARSER-OUT-007
// @req REQ-PARSER-OUT-008
// @req REQ-PARSER-OUT-009
// @req REQ-PARSER-OUT-010
// @req REQ-PARSER-OUT-011
// @req REQ-PARSER-OUT-012
// @req REQ-PARSER-OUT-013
// @req REQ-PARSER-OUT-014
// @req REQ-PARSER-OUT-015
// @req REQ-PARSER-OUT-016
// @req REQ-PARSER-OUT-017
// @req REQ-PARSER-OUT-019
// @req REQ-PARSER-OUT-020
// @req REQ-PARSER-OUT-021
// @req REQ-PARSER-OUT-022
// @req REQ-PARSER-OUT-023
// @req REQ-PARSER-OUT-026
// @req REQ-PARSER-OUT-027
// 清理项（REQ-PARSER-CLEANUP；非产品需求，interface-gate C4 不要求；登记供 P2 决策）：
// @req REQ-PARSER-CLEANUP-001
// @req REQ-PARSER-CLEANUP-002
// @req REQ-PARSER-CLEANUP-003
// @req REQ-PARSER-CLEANUP-004
// @req REQ-PARSER-CLEANUP-005
// @req REQ-PARSER-CLEANUP-006
// @req REQ-PARSER-CLEANUP-007
// @req REQ-PARSER-CLEANUP-008
// @req REQ-PARSER-CLEANUP-009
// @req REQ-PARSER-CLEANUP-010
// @req REQ-PARSER-CLEANUP-011
// @req REQ-PARSER-CLEANUP-012
// @req REQ-PARSER-CLEANUP-013
// @req REQ-PARSER-CLEANUP-014
// @req REQ-PARSER-CLEANUP-015
// @req REQ-PARSER-CLEANUP-016
// @req REQ-PARSER-CLEANUP-017
// @req REQ-PARSER-CLEANUP-018
// ---------------------------------------------------------------------------
// ============================================================================
// 数据契约 re-export（ADR-009 / Q-IF-01 迁移）
// ----------------------------------------------------------------------------
// map/parser JSON 数据 schema 唯一权威 = ./map-data.ts。
// 本文件不再重复声明这些类型，改为 import（内部使用）+ re-export（公开符号兼容）；
// 公开符号名保持不变（ParserMapData/ParserDefData 为 map-data 的兼容别名）。
// 例外（本文件保留）：FacilityIcon 扩展、SectorItem 别名，以及 parser 内部
// Hashfs/SII/schema/def 中间态/CLI/输出 writer 等接口（见 §0/§12）。
// ============================================================================

import type { GameMinutes, PhysicalMeters, RealSeconds } from './libs';

import type {
  JsonPrimitive,
  JsonValue,
  JsonObject,
  MapKind,
  Token,
  ItemUid,
  NodeUid,
  DlcGuardValue,
  UnitHeading,
  Radians,
  Degrees,
  GameMeters,
  MapMeters,
  LaneSpeedClass,
  ItemType,
  MapAreaColor,
  MapOverlayType,
  SpawnPointType,
  TrafficSemaphoreType,
  WithToken,
  WithPath,
  Node,
  CityArea,
  City,
  Country,
  SpeedLimitEntry,
  Company,
  CompanyItem,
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
  PrefabDescription,
  PrefabDescNode,
  NavCurve,
  PrefabNavNode,
  PrefabSignNode,
  PrefabSemaphoreNode,
  RoadMapPoint,
  PolygonMapPoint,
  MapPoint,
  Road,
  Prefab,
  MapArea,
  MapOverlay,
  Building,
  Curve,
  Terrain,
  TrajectoryItem,
  Trigger,
  Sign,
  Model,
  Cutscene,
  ParserMapData,
  ParserDefData,
  MapDataKey,
  DefDataKey,
  MapItem,
} from './map-data';

export type {
  JsonPrimitive,
  JsonValue,
  JsonObject,
  MapKind,
  Token,
  ItemUid,
  NodeUid,
  DlcGuardValue,
  UnitHeading,
  Radians,
  Degrees,
  GameMeters,
  MapMeters,
  LaneSpeedClass,
  ItemType,
  MapAreaColor,
  MapOverlayType,
  SpawnPointType,
  TrafficSemaphoreType,
  WithToken,
  WithPath,
  Node,
  CityArea,
  City,
  Country,
  SpeedLimitEntry,
  Company,
  CompanyItem,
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
  PrefabDescription,
  PrefabDescNode,
  NavCurve,
  PrefabNavNode,
  PrefabSignNode,
  PrefabSemaphoreNode,
  RoadMapPoint,
  PolygonMapPoint,
  MapPoint,
  Road,
  Prefab,
  MapArea,
  MapOverlay,
  Building,
  Curve,
  Terrain,
  TrajectoryItem,
  Trigger,
  Sign,
  Model,
  Cutscene,
  ParserMapData,
  ParserDefData,
  MapDataKey,
  DefDataKey,
} from './map-data';

export { MAP_DATA_KEYS, DEF_DATA_KEYS } from './map-data';


// ============================================================================
// 0. 原语 / 单位 / 枚举常量（机械翻译：见 INTERFACE-MAP-PARSER §3）
// ----------------------------------------------------------------------------
// 数据契约（ItemType/MapData/元素类型/枚举等）已迁移到 map-data.ts（ADR-009）；
// 本文件只保留 parser 内部/服务接口所需的原语与常量；顶部 re-export 保持符号兼容。
// ============================================================================

/** 字节序列（Go=[]byte）。@units bytes */
export type Bytes = Uint8Array;

/** 游戏/系统标识（map-data 不含；parser CLI/def 使用）。 */
export type GameApplication = 'ats' | 'eut2';

// 基础单位别名 -> libs.ts 权威（ADR-008；task-80 C2 收敛 libs+parser 组）。 @units @coords
export type { GameMinutes, PhysicalMeters, RealSeconds };

/** 压缩类型（hashfs PlainMeta 的 4 位 compression 字段；REQ-PARSER-SCS-013）。 */
// @req REQ-PARSER-SCS-012 @req REQ-PARSER-SCS-013
export enum Compression {
  NONE = 0,
  ZLIB = 1,
  ZLIB_HEADERLESS = 2,
  GDEFLATE = 3,
  ZSTD = 4,
}

/** hashfs v2 metadata 类型（REQ-PARSER-SCS-007）。 */
// @req REQ-PARSER-SCS-007 @req REQ-PARSER-SCS-017
export enum MetadataType {
  IMG = 1,
  SAMPLE = 2,
  MIP_PROXY = 3,
  INLINE_DIRECTORY = 4,
  PMA_INFO = 5,
  PMG_INFO = 6,
  PLAIN = 128,
  DIRECTORY = 129,
  MIP_0 = 130,
  MIP_1 = 131,
  MIP_TAIL = 132,
}

/** hashfs v2 常量（REQ-PARSER-SCS-002/005/008/009/010/015/018）。@pure */
export const HASHFS_V2 = {
  magic: 'SCS#',
  hashMethod: 'CITY',
  version: 2,
  headerSize: 53,
  entryHeaderSize: 16,
  metadataHeaderSize: 4,
  plainMetaSize: 16,
  imageMetaSize: 8,
  sampleMetaSize: 4,
  pmaInfoSize: 32,
  pmgInfoSize: 8,
  tileStreamHeaderSize: 12,
  tileSizeBytes: 65536,
} as const;

/** 二进制格式常量（REQ-PARSER-BIN）。@pure */
// @req REQ-PARSER-SCS-019
export const BINARY_FORMATS = {
  pmgVersion: 21,
  pmgMagic: 'gmP',
  ppdVersion: 25,
  ddsMagic: 'DDS ',
  ddsHeaderSize: 124,
  tobjFormats: { bc3Dxt5: 78, bgra8: 91, bgrx8: 88 },
  ddsFourCcDxt5: 'DXT5',
} as const;

/** CLI 必需 .scs basename 集合（REQ-PARSER-CLI-008）。@pure */
// @req REQ-PARSER-CLI-008
export const REQUIRED_SCS_BASENAMES = [
  'base.scs',
  'base_map.scs',
  'base_share.scs',
  'core.scs',
  'def.scs',
  'locale.scs',
  'version.scs',
] as const;

/** 图标目录/键常量（REQ-PARSER-BIN-022..024）。@pure */
export const ICON_PIPELINE = {
  roadMatDir: 'material/ui/map/road',
  companyMatDir: 'material/ui/company/small',
  mapMatDir: 'material/ui/map',
  roadFilePrefix: 'road_',
  matSuffix: '.mat',
  tobjSuffix: '.tobj',
  mapImageKeys: ['map0', 'map1', 'map2', 'map3'] as const,
  map4kSuffix: 'map4k',
  pngSuffix: '.png',
  defaultSdfAuxRows: 5,
  defaultSdfAuxCols: 4,
} as const;


/** SII 词法 token 类型（18 种；REQ-PARSER-SII-004）。 */
export type SiiTokenType =
  | 'SiiNunit'
  | 'LCurly'
  | 'RCurly'
  | 'LSquare'
  | 'RSquare'
  | 'LParen'
  | 'RParen'
  | 'Comma'
  | 'Colon'
  | 'AtInclude'
  | 'Nil'
  | 'String'
  | 'NumberLiteral'
  | 'BinaryFloat'
  | 'HexLiteral'
  | 'Property'
  | 'WhiteSpace'
  | 'Comment';

/** SII schema 名（21+1 个；REQ-PARSER-SCH）。 */
export type SiiSchemaName =
  | 'version'
  | 'any'
  | 'route'
  | 'oversizeOffer'
  | 'achievements'
  | 'iconMat'
  | 'localization'
  | 'ferry'
  | 'company'
  | 'country'
  | 'city'
  | 'mileageTargets'
  | 'viewpoints'
  | 'ferryConnection'
  | 'prefab'
  | 'model'
  | 'sign'
  | 'roadLook'
  | 'speedLimits'
  | 'cityCompany'
  | 'cargoDef'
  | 'cargoData';

// ============================================================================
// 1. 错误 / 日志 / 进度 / 运行时（REQ-PARSER-ERR、LOG、CLI）
// ============================================================================

/** 错误来源组件（用于分级与 P5 对照）。 */
export type ParserComponent =
  | 'cli'
  | 'archive'
  | 'sii'
  | 'json'
  | 'schema'
  | 'binary'
  | 'def'
  | 'sector'
  | 'assembly'
  | 'icons'
  | 'output'
  | 'native';

/** 错误码（稳定可映射到 Go error sentinel；消息文本不构成契约）。 */
// @req REQ-PARSER-SCS-026 @req REQ-PARSER-ERR-018
export type ParserErrorCode =
  | 'invalid-archive'
  | 'invalid-header'
  | 'missing-file'
  | 'missing-directory'
  | 'unsupported-compression'
  | 'unknown-compression-value'
  | 'unknown-metadata-type'
  | 'skipped-metadata'
  | 'gdeflate-failed'
  | 'unknown-image-format'
  | 'sii-lex-error'
  | 'sii-parse-error'
  | 'sii-schema-error'
  | 'sii-missing-file'
  | 'json-unexpected-value'
  | 'json-bad-number'
  | 'json-bad-binary-float'
  | 'pmg-version'
  | 'pmg-magic'
  | 'ppd-version'
  | 'dds-magic'
  | 'dds-header-size'
  | 'dds-pixel-format'
  | 'def-missing-dir'
  | 'def-multi-entry'
  | 'def-unknown-dlc'
  | 'def-missing-asset'
  | 'def-assertion'
  | 'sector-trailing-bytes'
  | 'sector-unknown-tag'
  | 'sector-decode'
  | 'assembly-unreachable'
  | 'assembly-missing-reference'
  | 'icons-map4k-collision'
  | 'icons-non-square'
  | 'output-io'
  | 'native-load';

/** 严重度（REQ-PARSER-ERR-001）：fatal=进程失败；warning=继续；skip=丢弃当前项继续。 */
// @req REQ-PARSER-ERR-001 @req REQ-PARSER-ERR-017
export type ParserSeverity = 'fatal' | 'warning' | 'skip';

/** 统一错误/诊断结构。 */
// @req REQ-PARSER-SCS-025 @req REQ-PARSER-BIN-025 @req REQ-PARSER-DEF-032 @req REQ-PARSER-SEC-026 @req REQ-PARSER-ASM-025 @req REQ-PARSER-ERR-002 @req REQ-PARSER-ERR-003 @req REQ-PARSER-ERR-004 @req REQ-PARSER-ERR-005 @req REQ-PARSER-ERR-006 @req REQ-PARSER-ERR-007 @req REQ-PARSER-ERR-008 @req REQ-PARSER-ERR-009 @req REQ-PARSER-ERR-014 @req REQ-PARSER-ERR-015
export interface ParserError {
  readonly component: ParserComponent;
  readonly code: ParserErrorCode;
  readonly severity: ParserSeverity;
  /** 人类可读消息（不构成逐字契约；Go 版应提供等价可读信息）。 */
  readonly message: string;
  /** 输入路径（归档/文件）或输出路径。 */
  readonly path?: string;
  /** SII 行/列（1-based）或二进制偏移。 */
  readonly line?: number;
  readonly column?: number;
  readonly offset?: number;
  /** 附加结构化上下文（不得包含用户隐私）。 */
  readonly detail?: JsonValue;
}

/** 成功/失败结果（Go=(T,error)；错误可为多个 fatal）。 */
// @req REQ-PARSER-ERR-011 @req REQ-PARSER-ERR-013
export type ParserResult<T> =
  | {
      readonly ok: true;
      readonly value: T;
      /** 允许成功同时带 warning（降级行为）。 */
      readonly warnings?: readonly ParserError[];
    }
  | {
      readonly ok: false;
      readonly errors: readonly ParserError[];
    };

/** 成功 + warnings 的显式形态（用于“有损但可继续”的接口）。 */
export interface ParserOutcome<T> {
  readonly value: T;
  readonly warnings: readonly ParserError[];
}

/** 日志端口（consola 等价；级别默认 info；NODE_ENV=test 降级语义见 REQ-PARSER-LOG-002）。 */
// @req REQ-PARSER-CLI-015 @req REQ-PARSER-ERR-016 @req REQ-PARSER-LOG-001 @req REQ-PARSER-LOG-002
export interface ParserLogger {
  /** @pure @units @coords */
  debug(message: string, fields?: Readonly<Record<string, JsonValue>>): void;
  /** @pure @units @coords */
  info(message: string, fields?: Readonly<Record<string, JsonValue>>): void;
  /** @pure @units @coords */
  warn(message: string, fields?: Readonly<Record<string, JsonValue>>): void;
  /** @pure @units @coords */
  error(message: string, fields?: Readonly<Record<string, JsonValue>>): void;
  /** @pure @units @coords */
  success(message: string, fields?: Readonly<Record<string, JsonValue>>): void;
}

/** 进度条端口（cli-progress 等价；REQ-PARSER-CLI-014）。 */
// @req REQ-PARSER-CLI-014 @req REQ-PARSER-LOG-003
export interface ParserProgressReporter {
  /** @stateful @units @coords */
  start(total: number, label: string): void;
  /** 一次 increment，可带 {filename} 或 {key} 字段（不同阶段格式不同）。 @stateful @units @coords */
  increment(fields?: Readonly<Record<string, string | number>>): void;
  /** @stateful @units @coords */
  stop(): void;
}

/** 时钟端口（便于测试确定性；Go=时间函数）。 */
export interface ParserClock {
  /** 单调毫秒（用于耗时统计/进度；不得用于业务时间）。 @pure @units @coords */
  nowMs(): number;
}

/** 目录项 stat（语言中立；Go=os.FileInfo 子集）。 */
export interface ParserStat {
  readonly sizeBytes: number;
  readonly isFile: boolean;
  readonly isDirectory: boolean;
}

/** 文件系统端口（parser 只读输入 + 写输出；Go=os 包函数集合）。 */
// @req REQ-PARSER-CLI-013 @req REQ-PARSER-LOG-007
export interface ParserFileSystem {
  /** @errors 不存在为 false，不抛错。 @pure @units @coords */
  exists(path: string): boolean;
  /** @errors 读取失败 → fatal（io）。@units bytes @pure */
  readFile(path: string): ParserResult<Bytes>;
  /** 目录项名称（不排序，顺序由实现保留为 readdir 原始顺序；REQ-PARSER-CLI-007）。 @pure @units @coords */
  readdir(path: string): ParserResult<readonly string[]>;
  /** @pure @units @coords */
  stat(path: string): ParserResult<ParserStat>;
  /** 递归创建目录（等价 mkdir -p）。 @pure @units @coords */
  mkdirp(path: string): ParserResult<void>;
  /** 写文本（UTF-8）或字节；写失败 fatal。 @pure @units @coords */
  writeFile(path: string, contents: Bytes | string): ParserResult<void>;
}

/** DLC 守卫解析（从 .scs basename 查表；REQ-PARSER-DEF-003/012）。 */
// @req REQ-PARSER-DEF-003
export interface DlcGuardResolver {
  /**
   * @pure
   * @returns 守卫编号；未知归档 → undefined（调用方 warn + 0）。
   * ATS 表 = AtsScsSourceToDlcGuard，ETS2 表 = Ets2ScsSourceToDlcGuard。
   * @units @coords
   */
  resolve(application: GameApplication, scsBasename: string): DlcGuardValue | undefined;
  /** @pure 表快照（供 P3 逐项校验；Go=map[string]uint8 常量）。 */
  readonly atsTable: ReadonlyMap<string, DlcGuardValue>;
  readonly ets2Table: ReadonlyMap<string, DlcGuardValue>;
}

/** parser 运行时依赖注入包（CLI/管线共用；Go=结构体 + 构造函数注入）。 */
export interface ParserRuntime {
  readonly fs: ParserFileSystem;
  readonly logger: ParserLogger;
  readonly progress: ParserProgressReporter;
  readonly clock: ParserClock;
  readonly native: NativeAddonPort;
  readonly dlcGuards: DlcGuardResolver;
}

// ============================================================================
// 2. CLI（REQ-PARSER-CLI-001..015）
// ============================================================================

/** 输出模式（REQ-PARSER-CLI-004）。 */
export type ParserMode = 'defs' | 'icons' | 'all';

/** CLI 参数（--help/--version 由 CLI 自身处理，不在 options 内）。 */
// @req REQ-PARSER-CLI-002 @req REQ-PARSER-CLI-003 @req REQ-PARSER-CLI-004 @req REQ-PARSER-CLI-005
export interface ParserCliOptions {
  /** -i, --inputDir（必填；已展开 ~）。@req REQ-PARSER-CLI-001/006 */
  readonly inputDir: string;
  /** -o, --outputDir（必填；已展开 ~）。@req REQ-PARSER-CLI-002/006 */
  readonly outputDir: string;
  /** --includeDlc（默认 true）。@req REQ-PARSER-CLI-003 */
  readonly includeDlc: boolean;
  /** -m, --mode（默认 all）。@req REQ-PARSER-CLI-004 */
  readonly mode: ParserMode;
  /** --dryRun（默认 false；不写任何输出）。@req REQ-PARSER-CLI-005 */
  readonly dryRun: boolean;
}

/** 选项解析结果（参数/choices 校验失败时为 errors，不抛异常）。 */
export type ParserCliOptionsResult = ParserResult<ParserCliOptions>;

/** CLI 退出码（0=成功；1=参数/解析/IO 失败；无其他码）。@req REQ-PARSER-CLI-010 */
// @req REQ-PARSER-CLI-010 @req REQ-PARSER-ERR-012
export type ParserExitCode = 0 | 1;

/** CLI 一次运行的完整结果（含已解析选项与输出文件列表，便于测试断言）。 */
export interface ParserCliRunResult {
  readonly exitCode: ParserExitCode;
  /** 解析成功的选项；参数错误时 undefined。 */
  readonly options?: ParserCliOptions;
  readonly errors: readonly ParserError[];
  /** 实际产出的文件路径（dryRun 时为空；顺序 = 写入顺序）。 */
  readonly writtenFiles?: readonly string[];
  /** 解析结果（供进程内集成测试；与 CLI 输出等价）。 */
  readonly result?: ParserMapFilesResult;
}

/** CLI 入口（yargs 等价）。@req REQ-PARSER-CLI-001..015 */
// @req REQ-PARSER-CLI-001 @req REQ-PARSER-CLI-006 @req REQ-PARSER-CLI-011
export interface ParserCli {
  /**
   * @errors 参数缺失/非法 → exitCode=1 且 errors；解析/IO 失败 → exitCode=1。
   * @mutates 写 outputDir（dryRun=true 除外）；stdout 输出日志/进度。
   * @stateful @units @coords
   */
  run(argv: readonly string[]): ParserCliRunResult;
  /** --help 文本（usage: parser -i <dir> -o <dir> …；文本非契约）。@req REQ-PARSER-CLI-011 @pure @units @coords */
  usage(): string;
  /** --version 字符串（单源版本；见 INTERFACE-MAP-PARSER §7 Q-IF-07）。 @pure @units @coords */
  version(): string;
  /** @pure 仅解析参数（不触碰 fs；供单测）。 @units @coords */
  parseOptions(argv: readonly string[]): ParserCliOptionsResult;
}

/** 归档发现规则（CLI 与 MapFilesParser 共用；REQ-PARSER-CLI-007/008）。 */
// @req REQ-PARSER-CLI-007
export interface ParserArchiveSelector {
  /**
   * @pure
   * 输入：inputDir 的文件名列表（原始顺序）。
   * 输出：被选中的 .scs 路径（未排序，保持输入顺序）；非 .scs/目录被过滤。
   * 过滤规则：required basenames ∪ (includeDlc ? basename.startsWith('dlc') : ∅)。
   * @units @coords
   */
  select(inputDir: string, fileNames: readonly string[], includeDlc: boolean): readonly string[];
}

// ============================================================================
// 3. .scs / hashfs v2（REQ-PARSER-SCS-001..026）
// ============================================================================

/** hashfs 文件头（53B；REQ-PARSER-SCS-002）。@json 未使用字段可任意值 */
// @req REQ-PARSER-SCS-002 @req REQ-PARSER-SCS-003 @req REQ-PARSER-SCS-004
export interface HashfsHeader {
  readonly magic: string;
  readonly version: number;
  readonly salt: number;
  readonly hashMethod: string;
  readonly entryTableCount: number;
  readonly entryTableCompressedSize: number;
  readonly metadataTableSize: number;
  readonly metadataTableCompressedSize: number;
  readonly entryTableOffset: bigint;
  readonly metadataTableOffset: bigint;
  readonly securityDescriptorOffset: bigint;
  readonly hashfsV2Platform: number;
}

/** entry 表项（16B；REQ-PARSER-SCS-005）。 */
// @req REQ-PARSER-SCS-005
export interface HashfsEntryHeader {
  readonly hash: bigint;
  /** metadata 表 header 槽位索引（字节偏移 = 4 * metadataIndex）。 */
  readonly metadataIndex: number;
  readonly metadataCount: number;
  readonly isDirectory: boolean;
  readonly someByte: number;
}

/** metadata 表头（4B；REQ-PARSER-SCS-006）。 */
// @req REQ-PARSER-SCS-006
export interface HashfsMetadataHeader {
  /** 描述符数据偏移（单位 4 字节）。 */
  readonly index: number;
  readonly type: MetadataType;
}

/** PlainMeta（16B；REQ-PARSER-SCS-008）。 */
// @req REQ-PARSER-SCS-008
export interface HashfsPlainMeta {
  readonly compression: Compression;
  readonly compressedSize: number;
  readonly uncompressedSize: number;
  /** 数据偏移（单位 16 字节；实际字节偏移 = offsetUnits × 16）。 */
  readonly offsetUnits: number;
}

/** ImageMeta（8B；REQ-PARSER-SCS-009）。 */
// @req REQ-PARSER-SCS-009
export interface HashfsImageMeta {
  readonly width: number;
  readonly height: number;
  readonly mipmapCount: number;
  readonly imageFormat: number;
  readonly isCube: boolean;
  readonly count: number;
  readonly pitchAlignment: number;
  readonly imageAlignment: number;
}

/** SampleMeta（4B；REQ-PARSER-SCS-010）。 */
// @req REQ-PARSER-SCS-010
export interface HashfsSampleMeta {
  readonly magFilter: number;
  readonly minFilter: number;
  readonly mipFilter: number;
  readonly addrU: number;
  readonly addrV: number;
  readonly addrW: number;
}

/** PMA_INFO（32B）/ PMG_INFO（8B）描述符（解析但输出不使用；REQ-PARSER-SCS-011）。 */
// @req REQ-PARSER-SCS-011
export interface HashfsPmaInfoMeta {
  readonly flag: number;
  readonly animationLength: number;
  readonly skeletonHash: bigint;
  readonly bSphereRad: number;
  readonly bSphereOrgX: number;
  readonly bSphereOrgY: number;
  readonly bSphereOrgZ: number;
}
export interface HashfsPmgInfoMeta {
  readonly skeletonHash: bigint;
}

/** GDEFLATE tile 流头（12B；REQ-PARSER-SCS-015）。 */
export interface HashfsTileStreamHeader {
  readonly id: number;
  readonly magic: number;
  readonly numTiles: number;
  readonly tileSizeIdx: number;
  readonly lastTileSize: number;
}

/** 顶层归档读写句柄（一个 .scs 文件；REQ-PARSER-SCS-022/023）。 */
// @req REQ-PARSER-SCS-001 @req REQ-PARSER-SCS-014 @req REQ-PARSER-SCS-023
export interface ScsArchiveHandle {
  readonly path: string;
  /** scsSource = 归档 basename（用于 DLC guard / 诊断）。 */
  readonly scsSource: string;
  /** @pure 头/哈希方法/版本是否合法（SCS-001）。 @units @coords */
  isValid(): boolean;
  /**
   * @stateful @cached 首次解析后缓存并返回同一对象（SCS-023）。
   * @errors 无效归档 → fatal(Preconditions.checkState 等价)。
   * @units @coords
   */
  parseEntries(): ParserResult<ParserEntries>;
  /** @mutates 关闭 fd；dispose 后 read → fatal(EBADF 等价)。 @stateful @units @coords */
  dispose(): void;
}

/** 打开归档的工厂（生产实现用 bindings/CODRIVER_NATIVE_DIR 加载 addon；SCS-024）。 */
// @req REQ-PARSER-SCS-022
export interface ScsArchiveReader {
  /** @errors 文件不可读 → fatal；非法归档仍返回句柄（isValid=false）。 @stateful @units @coords */
  open(path: string, scsSource: string): ScsArchiveHandle;
}

/** 归档内文件条目（逻辑路径已由调用方拼接；read 返回原始字节）。 */
export interface ParserFileEntry {
  readonly type: 'file';
  readonly hash: bigint;
  readonly scsSource: string;
  /** @errors 读取/解压失败 → fatal。@units bytes @pure */
  read(): ParserResult<Bytes>;
}

/** 归档内目录条目（files/subdirectories 顺序 = 目录内容顺序；SCS-016）。 */
// @req REQ-PARSER-SCS-016
export interface ParserDirectoryEntry {
  readonly type: 'directory';
  readonly hash: bigint;
  readonly scsSource: string;
  readonly files: readonly string[];
  readonly subdirectories: readonly string[];
}

/** 多归档合成后的 Entries 视图（逻辑路径查找；SCS-020/021）。 */
export interface ParserEntries {
  /** 未命中 → undefined（不抛错）。 @pure @units @coords */
  getFile(logicalPath: string): ParserFileEntry | undefined;
  /** @pure @units @coords */
  getDirectory(logicalPath: string): ParserDirectoryEntry | undefined;
}

/** 多归档合成工厂（CombinedEntries；SCS-021）。 */
// @req REQ-PARSER-SCS-021
export interface CombinedEntriesFactory {
  /**
   * @pure（等待 I/O 的句柄已打开）
   * 无效归档被忽略并 warn；目录 = 并集保序；同名文件取最后归档（most recent）。
   * @units @coords
   */
  combine(archives: readonly ScsArchiveHandle[]): ParserEntries;
}

/** 二进制层自检接口（P3 可直接验证 offset/字段语义；REQ-PARSER-SCS-002..019）。 */
export interface HashfsInspector {
  /** @pure @units @coords */
  readHeader(bytes: Bytes): ParserResult<HashfsHeader>;
  /** @pure @units @coords */
  readEntryHeaders(bytes: Bytes, header: HashfsHeader): ParserResult<readonly HashfsEntryHeader[]>;
  /** @pure @units @coords */
  readMetadataHeaders(bytes: Bytes, header: HashfsHeader): ParserResult<readonly HashfsMetadataHeader[]>;
  /** @pure @units @coords */
  readPlainMeta(bytes: Bytes, absoluteOffset: number): ParserResult<HashfsPlainMeta>;
  /** @pure @units @coords */
  readImageMeta(bytes: Bytes, absoluteOffset: number): ParserResult<HashfsImageMeta>;
  /** @pure @units @coords */
  readSampleMeta(bytes: Bytes, absoluteOffset: number): ParserResult<HashfsSampleMeta>;
  /** @pure @units @coords */
  readTileStreamHeader(bytes: Bytes, absoluteOffset: number): ParserResult<HashfsTileStreamHeader>;
  /** 目录内容（numStrings u32 + 每项 u8 长度 + UTF-8 字符串；SCS-016）。 @pure @units @coords */
  readDirectoryListing(bytes: Bytes): ParserResult<{ readonly files: readonly string[]; readonly subdirectories: readonly string[] }>;
  /** TOBJ：由 IMG/SAMPLE/MIP_TAIL 描述符生成完整 DDS（含 124B 头；SCS-018/019）。 @pure @units @coords */
  readTobjAsDds(image: HashfsImageMeta, sample: HashfsSampleMeta, uncompressedSize: number, data: Bytes): ParserResult<Bytes>;
}

// ============================================================================
// 4. 原生 addon 端口（REQ-PARSER-ADDON-001..006）
// ============================================================================

/** libdeflate gdeflate 解压返回码（0=成功；1/2/3=错误；REQ-PARSER-ADDON-002）。 */
export type GDeflateResultCode = number;
export const GDEFLATE_RESULT = {
  success: 0,
  badData: 1,
  shortOutput: 2,
  insufficientSpace: 3,
} as const;

/** 原生能力端口（Go 版需提供纯 Go/cgo 等价实现；REQ-PARSER-ADDON-006）。 */
// @req REQ-PARSER-SCS-015 @req REQ-PARSER-SCS-020 @req REQ-PARSER-ADDON-001 @req REQ-PARSER-ADDON-002 @req REQ-PARSER-ADDON-006
export interface NativeAddonPort {
  /**
   * CityHash64(utf8 bytes) → bigint（uint64）。
   * @pure @errors 非字符串/参数错 → 抛错等价（Go 返回 error/panic 禁止）。
   * @units @coords
   */
  cityHash64(utf8Path: string): bigint;
  /**
   * 解压一个 GDEFLATE page 到 output（必须恰好 64 KiB 容量）。
   * @pure 结果码见 GDEFLATE_RESULT；非 0 时调用方 fatal(gdeflate-failed)。
   * @units @coords
   */
  gdeflateDecompress(page: Bytes, output: Bytes): GDeflateResultCode;
}

/** addon 加载端口（CODRIVER_NATIVE_DIR 优先，否则 bindings；SCS-024/ADDON-004）。 */
// @req REQ-PARSER-SCS-024 @req REQ-PARSER-ADDON-003 @req REQ-PARSER-ADDON-004
export interface NativeAddonLoader {
  /** @errors 加载失败 → fatal(native-load)。 @stateful @units @coords */
  load(): ParserResult<NativeAddonPort>;
}


// ============================================================================
// 5. SII 文本解析（REQ-PARSER-SII-001..014、JSON-001..012）
// ============================================================================

/** SII 词法 token（offset/line 均 1-based；REQ-PARSER-SII-004）。 */
// @req REQ-PARSER-SII-004
export interface SiiToken {
  readonly type: SiiTokenType;
  /** token 原文（含引号/前缀；用于 P3 词法断言）。 */
  readonly image: string;
  /** 字符偏移（0-based，Utf-16 code unit 计数；Go 用 byte offset，P3 需按 rune 定义）。 */
  readonly startOffset: number;
  readonly endOffset: number;
  readonly startLine: number;
  readonly startColumn: number;
  readonly endLine: number;
  readonly endColumn: number;
}

/** 词法错误（Chevrotain lexer error 等价；不抛异常）。 */
export interface SiiLexError {
  readonly message: string;
  readonly line: number;
  readonly column: number;
  readonly offset: number;
  readonly tokenImage?: string;
}

/** 语法错误（含上下文 token 行；REQ-PARSER-SII-009）。 */
// @req REQ-PARSER-SII-009
export interface SiiParseError {
  readonly message: string;
  readonly line: number;
  readonly column: number;
  readonly offset: number;
  readonly ruleStack: readonly string[];
  readonly tokenImage?: string;
}

/** SII 语法树（中立 AST，是原 Chevrotain CST 的语义等价抽象；REQ-PARSER-SII-005）。 */
// @req REQ-PARSER-SII-005 @req REQ-PARSER-SII-006
export interface SiiSyntaxTree {
  readonly kind: 'wrapped' | 'unwrapped' | 'empty';
  readonly entries: readonly SiiEntry[];
}

export type SiiEntry = SiiObjectEntry | SiiPropertyEntry | SiiIncludeEntry;

/** 对象条目：head 形如 "city.data : city.data"（左右 token 可为 property/string）。 */
export interface SiiObjectEntry {
  readonly kind: 'object';
  readonly headLeft: string;
  readonly headRight: string;
  readonly entries: readonly SiiEntry[];
}

/** 属性条目：key[:index] value?（可重复、可带索引）。 */
export interface SiiPropertyEntry {
  readonly kind: 'property';
  readonly key: string;
  /** 方括号索引：[] → null；[n] → n；无索引 → undefined。 */
  readonly index?: number | null;
  readonly value?: SiiPropertyValue;
}

/** @include 条目（basePath 由调用方传入；REQ-PARSER-SII-007）。 */
export interface SiiIncludeEntry {
  readonly kind: 'include';
  /** 原始 include 路径（未解析 @ 前缀）。 */
  readonly path: string;
}

/** 属性值（保留原始 shape 供 JSON 转换器按 REQ-PARSER-JSON 规则处理）。 */
// @req REQ-PARSER-SII-010 @req REQ-PARSER-SII-011 @req REQ-PARSER-SII-012 @req REQ-PARSER-SII-013 @req REQ-PARSER-SII-014
export type SiiPropertyValue =
  | { readonly kind: 'nil' }
  | { readonly kind: 'string'; readonly value: string }
  | { readonly kind: 'token'; readonly value: string; readonly rawText: string }
  | { readonly kind: 'number'; readonly rawText: string; readonly value: number }
  | { readonly kind: 'bigint'; readonly rawText: string; readonly value: bigint }
  | { readonly kind: 'binaryFloat'; readonly rawText: string; readonly bits: number }
  | { readonly kind: 'numberTuple'; readonly items: readonly (number | null)[] }
  | { readonly kind: 'numberAuxTuple'; readonly items: readonly number[] };

/** SII 词法结果（test fixture 可直接断言 token 流）。 */
export interface SiiLexResult {
  readonly tokens: readonly SiiToken[];
  readonly errors: readonly SiiLexError[];
}

/** SII 解析结果（lex+parse 聚合；ok = 无 lex/parse error 且 tree 非空）。 */
export interface SiiParseResult {
  readonly ok: boolean;
  readonly tree: SiiSyntaxTree | null;
  readonly tokens: readonly SiiToken[];
  readonly lexErrors: readonly SiiLexError[];
  readonly parseErrors: readonly SiiParseError[];
}

/** 3nk 解密参数（REQ-PARSER-SII-002；3nk = 3 字节 magic + 文件内容 XOR key）。 */
// @req REQ-PARSER-SII-002
export interface SiiThreeNkInfo {
  readonly encrypted: boolean;
  /** 解密 key（与文件前 3 字节等长，逐字节循环 XOR）。 */
  readonly xorKey: Bytes;
}

/** SII 文本解析器（词法+语法；不读文件、不校验 schema）。 */
// @req REQ-PARSER-SII-003 @req REQ-PARSER-SII-008
export interface SiiTextParser {
  /** @pure @errors 词法错误入 errors，不抛异常。 @units @coords */
  lex(text: string): SiiLexResult;
  /** @pure @errors lex/parse 错误入结果；tree 仅在 ok=true 时非 null。 @units @coords */
  parse(text: string): SiiParseResult;
  /**
   * @pure 解析原始文件字节：处理 3nk 解密（若提供 info）→ UTF-8 → parse。
   * @errors 解密失败/UTF-8 非法 → fatal(sii-parse-error)。
   * @units @coords
   */
  parseBytes(bytes: Bytes, threeNk?: SiiThreeNkInfo): SiiParseResult;
}

/** SII include 收集器（返回去重/保序的绝对路径逻辑列表；REQ-PARSER-SII-007）。 */
// @req REQ-PARSER-SII-007 @req REQ-PARSER-DEF-004
export interface SiiIncludeCollector {
  /** @pure 不读文件；basePath 用于拼接相对路径。 @units @coords */
  collectIncludes(tree: SiiSyntaxTree, basePath: string): readonly string[];
}

/** SII → JSON 转换器（snake→camel、数组、元组、bigint 阈值、binary float；JSON-001..012）。 */
// @req REQ-PARSER-JSON-001 @req REQ-PARSER-JSON-002 @req REQ-PARSER-JSON-003 @req REQ-PARSER-JSON-004 @req REQ-PARSER-JSON-005 @req REQ-PARSER-JSON-006 @req REQ-PARSER-JSON-007 @req REQ-PARSER-JSON-008 @req REQ-PARSER-JSON-009 @req REQ-PARSER-JSON-010 @req REQ-PARSER-JSON-011 @req REQ-PARSER-JSON-012
export interface SiiJsonConverter {
  /**
   * @pure @json
   * 输出对象键顺序 = 输入出现顺序；重复 key 聚合为数组；bigint 在内存保持 bigint
   * （序列化时 hex）；binary float 0x7f7fffff → null；数值越界见 JSON-008。
   * @errors 遇到不支持的 shape → fatal(json-unexpected-value)。
   * @units @coords
   */
  convert(tree: SiiSyntaxTree): ParserResult<JsonValue>;
}

/** 单个 SII 文件的读取上下文（schema 校验 + 3nk + include 展开后的合并结果）。 */
export interface SiiFileReadRequest {
  readonly logicalPath: string;
  readonly schema: SiiSchemaName;
  /** 3nk 解密信息（locale 等文件；普通文件 undefined）。 */
  readonly threeNk?: SiiThreeNkInfo;
  /** 是否要求文件存在（必需文件 → fatal；可选 → skip/warn）。 */
  readonly required: boolean;
}

/** 文件级 SII 读取器（entries 查找 + 解密 + 解析 + include + 转换 + 校验）。 */
// @req REQ-PARSER-SII-001
export interface SiiFileReader {
  /**
   * @errors 文件缺失且 required → fatal(sii-missing-file)；解析/校验失败 → fatal。
   * @returns 已通过 schema 校验的 JSON（键名/默认值已按 schema 处理）。
   * @pure @units @coords
   */
  read(entries: ParserEntries, request: SiiFileReadRequest): ParserResult<JsonValue>;
  /** @pure 批量收集 include（用于 @include 根文件缺失检测；DEF-004）。 @units @coords */
  collectIncludes(tree: SiiSyntaxTree, basePath: string): readonly string[];
}

// ============================================================================
// 6. SII schema 校验（REQ-PARSER-SCH-001..021）
// ============================================================================

/** JSON schema（不透明；实现为 ajv 等价引擎；Go 版可用手写校验器）。 */
export interface SiiJsonSchema {
  readonly id: string;
  /** 原始 schema 对象（调试/黄金对照用，不参与契约）。 */
  readonly document: JsonObject;
}

/** schema 校验错误（路径 + 消息；REQ-PARSER-SCH-002）。 */
export interface SiiValidationError {
  /** JSON Pointer（如 /cities/0/token）。 */
  readonly path: string;
  readonly message: string;
  /** schema 关键字（required/pattern/type/…）。 */
  readonly keyword: string;
}

/** 校验结果（值已应用 defaults；未通过时 errors 非空）。 */
export type SiiValidationResult<T = JsonValue> = ParserResult<T>;

/** 校验器（每个 schema 一个编译后实例；Go=结构体方法）。 */
export interface SiiValidator<T = JsonValue> {
  readonly schema: SiiJsonSchema;
  /**
   * @pure @errors 校验失败 → ok=false（不抛异常）。
   * @json 应用 defaults（useDefaults）、token 小写、数值/数组长度等规则见 SCH-001..021。
   * @units @coords
   */
  validate(value: JsonValue): SiiValidationResult<T>;
}

/** schema 目录（按名取校验器；REQ-PARSER-SCH-001）。 */
// @req REQ-PARSER-SCH-001
export interface SiiSchemaCatalog {
  /** @errors 未知 schema 名 → fatal（编程错误）。 @pure @units @coords */
  get<T = JsonValue>(name: SiiSchemaName): SiiValidator<T>;
  /** @pure schema 清单（顺序 = 文档顺序）。 */
  readonly names: readonly SiiSchemaName[];
}

/** 版本文件 schema（REQ-PARSER-SCH-003）。 */
// @req REQ-PARSER-SCH-003
export interface VersionSiiData {
  readonly application: GameApplication;
  readonly version: string;
}

/** 任意 SII（schema=any；不校验键；REQ-PARSER-SCH-004）。 */
// @req REQ-PARSER-SCH-004
export type AnySiiData = JsonObject;

/** route 定义（route.sii；REQ-PARSER-SCH-005）。 */
export interface RouteSiiEntry {
  readonly route: {
    readonly from: string;
    readonly to: string;
    readonly cargoes?: readonly string[];
    readonly oversizeCargo?: string;
  };
}
// @req REQ-PARSER-SCH-005
export type RouteSiiData = JsonObject & { readonly routes?: readonly RouteSiiEntry[] };

/** 超限运输定义（oversize_offer.sii；SCH-006）。 */
// @req REQ-PARSER-SCH-006
export interface OversizeOfferSiiData {
  readonly oversize_offers?: readonly {
    readonly token?: string;
    readonly route?: string;
    readonly cargo?: string;
  }[];
}

/** 成就定义（achievements.sii；SCH-007..010）。 */
// @req REQ-PARSER-SCH-007 @req REQ-PARSER-SCH-008 @req REQ-PARSER-SCH-009 @req REQ-PARSER-SCH-010
export type AchievementsSiiData = JsonObject & {
  readonly achievement?: readonly JsonObject[];
};

/** .mat 文件（图标材质；SCH-011）。 */
// @req REQ-PARSER-SCH-011
export interface IconMatSiiData {
  readonly effect: string;
  readonly material?: {
    readonly texture?: string;
    readonly shader?: string;
    readonly [key: string]: JsonValue | undefined;
  };
}

/** 本地化文件（locale/*.sii；键=字符串 id，值=本地化文本；SCH-012）。 */
// @req REQ-PARSER-SCH-012
export interface LocalizationSiiData {
  readonly [key: string]: string | undefined;
}

/** 渡轮定义（ferry.sii；SCH-013/017）。 */
// @req REQ-PARSER-SCH-013
export interface FerrySiiData {
  readonly ferry?: {
    readonly token: string;
    readonly train?: boolean;
    readonly name?: string;
    readonly connections?: readonly string[];
  };
  readonly connection?: readonly {
    readonly token: string;
    readonly name?: string;
    readonly ferry?: string;
    readonly nodes?: readonly string[];
    readonly price?: number;
    readonly time?: number;
    readonly distance?: number;
    readonly intermediate_points?: readonly string[];
  }[];
}

/** 公司定义（company/*.sii；SCH-014）。 */
// @req REQ-PARSER-SCH-014
export interface CompanySiiData {
  readonly company?: {
    readonly token?: string;
    readonly name?: string;
    readonly city?: string;
    readonly cargo_in?: readonly string[];
    readonly cargo_out?: readonly string[];
  };
  readonly company_def?: readonly JsonObject[];
}

/** 国家/州（country/*.sii + climate；SCH-015）。 */
// @req REQ-PARSER-SCH-015
export interface CountrySiiData {
  readonly country?: {
    readonly token: string;
    readonly name: string;
    readonly code: string;
    readonly fuel_price: number;
    readonly timezone: string;
    readonly secondary_timezones?: readonly JsonObject[];
  };
  readonly country_data?: readonly {
    readonly token?: string;
    readonly name?: string;
    readonly population?: number;
    readonly x?: number;
    readonly y?: number;
  }[];
}

/** 城市（city/*.sii；SCH-015/016）。 */
// @req REQ-PARSER-SCH-016
export interface CitySiiData {
  readonly city?: {
    readonly token: string;
    readonly name: string;
    readonly country: string;
    readonly population?: number;
  };
  readonly city_data?: readonly {
    readonly token?: string;
    readonly name?: string;
    readonly x?: number;
    readonly y?: number;
  }[];
}

/** 里程牌（mileage_targets.sii；SCH-017）。 */
// @req REQ-PARSER-SCH-017
export interface MileageTargetsSiiData {
  readonly mileage_target?: readonly {
    readonly token: string;
    readonly editor_name?: string;
    readonly default_name?: string;
    readonly name_variants?: readonly string[];
    readonly distance_offset?: number;
    readonly node?: string;
    readonly x?: number;
    readonly y?: number;
    readonly search_radius?: number;
  }[];
}

/** 观景点（viewpoints.sii；SCH-018）。 */
// @req REQ-PARSER-SCH-018
export interface ViewpointsSiiData {
  readonly viewpoint?: readonly {
    readonly token: string;
    readonly name?: string;
    readonly city?: string;
    readonly node?: string;
  }[];
}

/** 渡轮连接定义（ferry_connections/*.sii；SCH-017）。 */
export type FerryConnectionSiiData = JsonObject & {
  readonly connections?: readonly string[];
};

/** 预制件定义（prefab/*.sii；SCH-019）。 */
// @req REQ-PARSER-SCH-019
export interface PrefabSiiData {
  readonly prefab?: {
    readonly token: string;
    readonly ppd?: string;
    readonly instances?: readonly string[];
  };
  readonly prefab_data?: readonly JsonObject[];
}

/** 模型定义（model/*.sii；SCH-019）。 */
export interface ModelSiiData {
  readonly model?: {
    readonly token?: string;
    readonly pmg?: string;
    readonly pmd?: string;
    readonly prefab?: string;
    readonly prefab_desc?: string;
  };
  readonly model_data?: readonly {
    readonly token?: string;
    readonly pmg?: string;
    readonly pmd?: string;
    readonly path?: string;
  }[];
}

/** 标志牌定义（sign/*.sii；SCH-020）。 */
// @req REQ-PARSER-SCH-020
export interface SignSiiData {
  readonly sign?: {
    readonly token?: string;
    readonly name?: string;
    readonly model_desc?: string;
    readonly category?: string;
    readonly editable?: boolean;
  };
  readonly signs?: readonly JsonObject[];
}

/** 道路 look（road_look*.sii；SCH-020/021）。 */
export interface RoadLookSiiData {
  readonly road_look?: {
    readonly token?: string;
    readonly lanes_left?: readonly string[] | string;
    readonly lanes_right?: readonly string[] | string;
    readonly offset?: number;
    readonly lane_offset?: number;
    readonly shoulder_space_left?: number;
    readonly shoulder_space_right?: number;
  };
  readonly road_looks?: readonly JsonObject[];
}

/** 限速（speed_limits*.sii；SCH-021）。 */
// @req REQ-PARSER-SCH-021
export interface SpeedLimitsSiiData {
  readonly speed_limit?: readonly {
    readonly country?: string;
    readonly truck?: readonly { readonly limit: number; readonly urban?: number; readonly max?: number }[] | number;
  }[];
  readonly speed_limits?: readonly JsonObject[];
}

/** 城市-公司关联（city_company.sii；SCH-021）。 */
export type CityCompanySiiData = JsonObject & {
  readonly companies?: readonly string[];
};

/** 货物定义（cargo_def/*.sii；SCH-021）。 */
export interface CargoDefSiiData {
  readonly cargo?: {
    readonly token?: string;
    readonly name?: string;
    readonly fragility?: number;
    readonly volume?: number;
    readonly mass?: number;
    readonly unit_reward_per_km?: number;
    readonly unit_load_time?: number;
    readonly body_types?: readonly string[];
    readonly overweight?: boolean;
    readonly valuable?: boolean;
    readonly group?: readonly string[];
  };
  readonly cargo_def?: readonly JsonObject[];
}

/** 货物数据（cargo/*.sii；SCH-021）。 */
export type CargoDataSiiData = JsonObject & {
  readonly cargo?: readonly JsonObject[];
};

/** 各 schema 的静态类型表（字符串键 → JSON schema 校验后的数据形状）。 */
export interface SiiSchemaTypeMap {
  readonly version: VersionSiiData;
  readonly any: AnySiiData;
  readonly route: RouteSiiData;
  readonly oversizeOffer: OversizeOfferSiiData;
  readonly achievements: AchievementsSiiData;
  readonly iconMat: IconMatSiiData;
  readonly localization: LocalizationSiiData;
  readonly ferry: FerrySiiData;
  readonly company: CompanySiiData;
  readonly country: CountrySiiData;
  readonly city: CitySiiData;
  readonly mileageTargets: MileageTargetsSiiData;
  readonly viewpoints: ViewpointsSiiData;
  readonly ferryConnection: FerryConnectionSiiData;
  readonly prefab: PrefabSiiData;
  readonly model: ModelSiiData;
  readonly sign: SignSiiData;
  readonly roadLook: RoadLookSiiData;
  readonly speedLimits: SpeedLimitsSiiData;
  readonly cityCompany: CityCompanySiiData;
  readonly cargoDef: CargoDefSiiData;
  readonly cargoData: CargoDataSiiData;
}

/** 键模式常量（P3 可直接断言；REQ-PARSER-SCH-001/002）。 */
export const SII_SCHEMA_PATTERNS = {
  token: '^[0-9a-z_]{1,12}$',
  unitName: '^[a-z0-9_]+$',
  stringKey: '^[^\s{}]+$',
  cityToken: '^[a-z0-9_]+$',
  countryCode: '^[a-z]{2,3}$',
  versionValue: '^\\d+\\.\\d+(\.\\d+)?$',
} as const;

/** schema 默认值/转换规则（P3 断言；不以 JSON Schema 引擎为契约）。 */
// @req REQ-PARSER-SCH-002
export interface SiiSchemaRules {
  /** useDefaults：缺失字段的默认值（如 fragile=0；population=0；category=''）。 */
  readonly defaults: Readonly<Record<string, JsonValue>>;
  /** token 值统一小写（SCH-002）。 */
  readonly lowerCaseTokens: boolean;
  /** 未知字段处理：strip（忽略）而非报错。 */
  readonly additionalProperties: 'strip' | 'allow' | 'error';
}

// ============================================================================
// 7. 二进制格式解析（REQ-PARSER-BIN-001..021）
// ============================================================================

/** PMG（模型几何）解析器（REQ-PARSER-BIN-001/002）。 */
// @req REQ-PARSER-BIN-001 @req REQ-PARSER-BIN-002
export interface PmgParser {
  /**
   * @pure @errors magic!=gmP 或 version!=21 → fatal(pmg-magic/pmg-version)。
   * @units 输出 bbox 坐标为游戏米（gameMeters；REQ BIN-002 的 ±/8 缩放）。
   */
  parse(bytes: Bytes): ParserResult<ModelDescription>;
}

/** PPD（预制件）解析器（REQ-PARSER-BIN-003..016）。 */
// @req REQ-PARSER-BIN-003 @req REQ-PARSER-BIN-004 @req REQ-PARSER-BIN-005 @req REQ-PARSER-BIN-006 @req REQ-PARSER-BIN-007 @req REQ-PARSER-BIN-008 @req REQ-PARSER-BIN-009 @req REQ-PARSER-BIN-010 @req REQ-PARSER-BIN-011 @req REQ-PARSER-BIN-012 @req REQ-PARSER-BIN-013 @req REQ-PARSER-BIN-014 @req REQ-PARSER-BIN-015 @req REQ-PARSER-BIN-016
export interface PpdParser {
  /**
   * @pure @errors version!=25 → fatal(ppd-version)；空数组指针 0（NULL）按 P5 决策（G-05）。
   * @coords 输出坐标/旋转为游戏平面坐标（gameXZ + radians）。
   */
  parse(bytes: Bytes): ParserResult<PrefabDescription>;
}

/** DDS 解码器 → PNG 字节（BGRA/DXT5/SDF 平滑；REQ-PARSER-BIN-017..021）。 */
// @req REQ-PARSER-BIN-017 @req REQ-PARSER-BIN-018 @req REQ-PARSER-BIN-020 @req REQ-PARSER-BIN-021
export interface DdsParser {
  /**
   * @pure @errors magic/size/fourCc 错 → fatal(dds-*）。
   * @units 输出 PNG 字节（Uint8Array；PNG 编码器由实现提供，P3 断言解码后像素）。
   * sdfAux：SDF 平滑参数（默认 5×4，alpha 通道平滑；EVEN 尺寸假设）。
   */
  parseDds(bytes: Bytes, sdfAux?: readonly (readonly number[])[]): ParserResult<Bytes>;
}

/** TOBJ → DDS 字节（三 metadata 合成；REQ-PARSER-BIN-022/SCS-018）。 */
// @req REQ-PARSER-SCS-018 @req REQ-PARSER-BIN-019
export interface TobjImageReader {
  /**
   * @pure @errors IMG/SAMPLE 缺失或格式未知 → fatal(unknown-image-format)。
   * @returns 完整 DDS 字节（124B 头 + mip 数据；BGRA pitch 修补见 BIN-019）。
   * @units @coords
   */
  readDds(entry: ParserFileEntry): ParserResult<Bytes>;
}

// ============================================================================
// 8. 图标管线（REQ-PARSER-BIN-022..025、OUT-024）
// ============================================================================

/** 材质目录扫描规格（REQ-PARSER-BIN-022）。 */
// @req REQ-PARSER-BIN-023
export interface IconMatScanSpec {
  /** 归档内逻辑目录（末尾无 /）。 */
  readonly dir: string;
  /** 文件名前缀（road_ 等）；无则空串。 */
  readonly filePrefix: string;
  readonly fileSuffix: string;
  /** 需要从 icon key 删除的正则源（例如 _ico$；字符串非 RegExp 以保中立）。 */
  readonly deletePattern: string;
}

/** 图标 key → PNG 字节（PNG 由 DDS 解码或 map4k 拼接产生）。 */
export type IconMap = ReadonlyMap<string, Bytes>;

/** 图标管线（三组 material 目录 + map0-3/map4k；REQ-PARSER-BIN-022..024）。 */
// @req REQ-PARSER-BIN-022 @req REQ-PARSER-BIN-024 @req REQ-PARSER-OUT-024
export interface IconPipeline {
  /**
   * @pure @errors material 目录缺失 → fatal(icons-*)；单条目失败 warn+skip。
   * @json key 规则：删除 deletePattern 后；company 加原前缀；road 去 road_；map 图按 usa-/europe- 前缀。
   * @units @coords
   */
  parseMaterialIcons(entries: ParserEntries, map: MapKind): ParserOutcome<IconMap>;
  /**
   * @pure @errors 非方形 map 图 → fatal(icons-non-square)；四象限冲突同 key → fatal(icons-map4k-collision)。
   * @units 输出 2×2 拼接后的 map4k PNG（每象限为 map0..map3）。
   */
  parseMapImages(entries: ParserEntries, map: MapKind): ParserOutcome<IconMap>;
}

/** 地图拼图器（map0-3 → map4k；REQ-PARSER-BIN-024）。 */
export interface MapImageStitcher {
  /**
   * @pure @units px
   * @errors 四张图尺寸不一致/非方形 → fatal。
   */
  stitch(mapImages: readonly Bytes[], outputKey: string): ParserResult<Bytes>;
}

// ============================================================================
// 9. def 管线（REQ-PARSER-DEF-001..032）
// ============================================================================

/** 版本信息（version.sii；REQ-PARSER-DEF-001）。 */
export interface VersionInfo {
  readonly application: GameApplication;
  readonly version: string;
}

/** 本地化子目录（locale/<lang>/<file>.sii → key→value）。 */
export type LocaleMap = ReadonlyMap<string, string>;
/** 本地化文件集合（子目录名 → LocaleMap；REQ-PARSER-DEF-002）。 */
export type LocaleFiles = ReadonlyMap<string, LocaleMap>;

/** 解析后的城市（def city.sii + city_data；REQ-PARSER-DEF-006）。 */
export interface ParsedCity {
  readonly token: string;
  readonly name: string;
  readonly nameLocalized?: string;
  readonly countryToken: string;
  readonly population: number;
}

/** 解析后的国家/州（REQ-PARSER-DEF-007/008）。 */
export interface ParsedCountry {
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

/** 解析后的公司（REQ-PARSER-DEF-009/010）。 */
export interface ParsedCompany {
  readonly token: string;
  readonly name: string;
  readonly cityTokens: readonly string[];
  readonly cargoInTokens: readonly string[];
  readonly cargoOutTokens: readonly string[];
  readonly dlcGuard: DlcGuardValue;
}

/** 解析后的货物（REQ-PARSER-DEF-011）。 */
export interface ParsedCargo {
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

/** 解析后的渡轮连接（REQ-PARSER-DEF-012）。 */
export interface ParsedFerryConnection {
  readonly token: string;
  readonly name: string;
  readonly nameLocalized?: string;
  readonly nodeUid?: bigint;
  readonly x?: number;
  readonly y?: number;
  readonly price?: number;
  readonly time?: number;
  readonly distance?: number;
  readonly intermediatePoints?: readonly { readonly x: number; readonly y: number; readonly rotation: Radians }[];
  readonly dlcGuard: DlcGuardValue;
}

/** 解析后的渡轮（REQ-PARSER-DEF-012）。 */
export interface ParsedFerry {
  readonly token: string;
  readonly train: boolean;
  readonly name: string;
  readonly nameLocalized?: string;
  readonly connections: readonly ParsedFerryConnection[];
}

/** 解析后的预制件（ppd 内容 + token/path；REQ-PARSER-DEF-013/014）。 */
export interface ParsedPrefab {
  readonly token: string;
  readonly path: string;
  readonly description: PrefabDescription;
}

/** 解析后的模型（pmd 内容 + token/path；REQ-PARSER-DEF-015）。 */
export interface ParsedModel {
  readonly token: string;
  readonly path: string;
  readonly description: ModelDescription;
}

/** 解析后的道路 look（含运行期 name 字段；REQ-PARSER-DEF-017）。 */
export interface ParsedRoadLook extends RoadLook {
  readonly token: string;
  readonly name: string;
}

/** 解析后的标志牌定义（REQ-PARSER-DEF-016）。 */
export interface ParsedSignDescription extends SignDescription {
  readonly token: string;
}

/** def 管线的中间结果（全部以 token 为键；顺序语义见各 REQ）。 */
export interface ParsedDefData {
  readonly cities: ReadonlyMap<string, ParsedCity>;
  readonly countries: ReadonlyMap<string, ParsedCountry>;
  readonly companies: ReadonlyMap<string, ParsedCompany>;
  readonly cargoes: ReadonlyMap<string, ParsedCargo>;
  readonly ferries: ReadonlyMap<string, ParsedFerry>;
  readonly prefabs: ReadonlyMap<string, ParsedPrefab>;
  readonly models: ReadonlyMap<string, ParsedModel>;
  readonly roadLooks: ReadonlyMap<string, ParsedRoadLook>;
  readonly signs: ReadonlyMap<string, ParsedSignDescription>;
  readonly achievements: ReadonlyMap<string, Achievement>;
  readonly routes: ReadonlyMap<string, Route>;
  readonly mileageTargets: ReadonlyMap<string, MileageTarget>;
  /** vegetation 模型 token（用于 POI/model 过滤；REQ-PARSER-DEF-015）。 */
  readonly vegetation: ReadonlySet<string>;
  /** viewpoint token → 名称（REQ-PARSER-DEF-016/POI）。 */
  readonly viewpoints: ReadonlyMap<bigint, string>;
}

/** def 管线（遍历 def/world 目录 + include + 语义解析；REQ-PARSER-DEF-001..032）。 */
// @req REQ-PARSER-DEF-005 @req REQ-PARSER-DEF-006 @req REQ-PARSER-DEF-007 @req REQ-PARSER-DEF-008 @req REQ-PARSER-DEF-009 @req REQ-PARSER-DEF-010 @req REQ-PARSER-DEF-011 @req REQ-PARSER-DEF-012 @req REQ-PARSER-DEF-013 @req REQ-PARSER-DEF-014 @req REQ-PARSER-DEF-015 @req REQ-PARSER-DEF-016 @req REQ-PARSER-DEF-017 @req REQ-PARSER-DEF-018 @req REQ-PARSER-DEF-019 @req REQ-PARSER-DEF-020 @req REQ-PARSER-DEF-021 @req REQ-PARSER-DEF-022 @req REQ-PARSER-DEF-023 @req REQ-PARSER-DEF-024 @req REQ-PARSER-DEF-025 @req REQ-PARSER-DEF-026 @req REQ-PARSER-DEF-027 @req REQ-PARSER-DEF-028 @req REQ-PARSER-DEF-029 @req REQ-PARSER-DEF-030 @req REQ-PARSER-DEF-031
export interface DefPipeline {
  /**
   * @stateful（读取 entries；纯逻辑除 I/O）
   * @errors 必需目录缺失/多条目/未知前缀 → fatal；单条资产缺失 → warn+skip。
   * @pure 除 entries.read 外无副作用；结果顺序 = 文件遍历顺序（P5 对照）。
   * @units @coords
   */
  parseDefFiles(entries: ParserEntries, application: GameApplication): ParserResult<ParsedDefData>;
}

/** 版本文件读取器（version.sii；REQ-PARSER-DEF-001）。 */
// @req REQ-PARSER-DEF-001
export interface VersionParser {
  /** @pure @units @coords */
  parseVersion(entries: ParserEntries): ParserResult<VersionInfo>;
}

/** 本地化读取器（locale/<lang>；REQ-PARSER-DEF-002）。 */
// @req REQ-PARSER-DEF-002
export interface LocaleParser {
  /** @errors locale.scs 缺失 → fatal；缺失语言/条目 warn。 @pure @units @coords */
  parseLocales(entries: ParserEntries): ParserResult<LocaleFiles>;
}

// ============================================================================
// 10. sector 解析（REQ-PARSER-SEC-001..027）
// ============================================================================

/** 单个 sector 文件的解析结果（items 顺序 = 文件内顺序；nodes 顺序 = 文件内顺序）。 */
export interface SectorParseResult {
  readonly items: readonly SectorItem[];
  readonly nodes: readonly Node[];
  /** sector 版本（当前 907；未知版本首次 warn）。 */
  readonly version: number;
}

/**
 * sector 解析器（.base/.aux 二进制；REQ-PARSER-SEC）。
 * @coords 输出 x=gameX pos，y=gameZ pos（定点 /256），z=Y。
 * @json uid 为 bigint（hex 输出由 encoder 处理）。
 * @req REQ-PARSER-SEC-001 @req REQ-PARSER-SEC-002 @req REQ-PARSER-SEC-003 @req REQ-PARSER-SEC-004 @req REQ-PARSER-SEC-005 @req REQ-PARSER-SEC-006 @req REQ-PARSER-SEC-007 @req REQ-PARSER-SEC-008 @req REQ-PARSER-SEC-009 @req REQ-PARSER-SEC-011 @req REQ-PARSER-SEC-012 @req REQ-PARSER-SEC-013 @req REQ-PARSER-SEC-014 @req REQ-PARSER-SEC-015 @req REQ-PARSER-SEC-016 @req REQ-PARSER-SEC-017 @req REQ-PARSER-SEC-018 @req REQ-PARSER-SEC-019 @req REQ-PARSER-SEC-020 @req REQ-PARSER-SEC-021 @req REQ-PARSER-SEC-022 @req REQ-PARSER-SEC-023 @req REQ-PARSER-SEC-025 @req REQ-PARSER-SEC-027
 */
export interface SectorParser {
  /**
   * @pure @errors 截断/尾随字节 → fatal；未知 tag/子版本 → fatal(adapter 抛错等价)。
   * ignoreNodeUids：父 sector 已登记的节点不重复输出（SEC-008）。
   * @units @coords
   */
  parseSector(bytes: Bytes, ignoreNodeUids: ReadonlySet<bigint>): ParserResult<SectorParseResult>;
}

/** sector 批量解析结果（按文件路径排序后交给装配器；REQ-PARSER-ASM-003）。 */
export interface ParsedSectorFiles {
  readonly map: MapKind;
  /** 按 sector 相对路径（如 sector/base/sec+0000+0000.base）索引。 */
  readonly sectors: ReadonlyMap<string, SectorParseResult>;
}

// ============================================================================
// 11. 地图装配与顶层管线（REQ-PARSER-ASM-001..025、CLI-001..015）
// ============================================================================

/** 装配输入（def+sector+icons+locale；REQ-PARSER-ASM-002）。 */
export interface AssemblyInput {
  readonly map: MapKind;
  readonly defData: ParsedDefData;
  readonly sectors: ParsedSectorFiles;
  readonly icons: IconMap;
  readonly locales: LocaleFiles;
}

/** postProcess 装配结果（MapData，25 个 key；REQ-PARSER-OUT-001）。 */
export interface AssemblyResult {
  readonly map: MapKind;
  readonly mapData: ParserMapData;
}

/** 地图装配器（引用解析/POI/海拔/dividers/过滤；REQ-PARSER-ASM）。 */
// @req REQ-PARSER-ASM-001 @req REQ-PARSER-ASM-002 @req REQ-PARSER-ASM-003 @req REQ-PARSER-ASM-004 @req REQ-PARSER-ASM-005 @req REQ-PARSER-ASM-006 @req REQ-PARSER-ASM-007 @req REQ-PARSER-ASM-008 @req REQ-PARSER-ASM-009 @req REQ-PARSER-ASM-010 @req REQ-PARSER-ASM-011 @req REQ-PARSER-ASM-013 @req REQ-PARSER-ASM-014 @req REQ-PARSER-ASM-015 @req REQ-PARSER-ASM-016 @req REQ-PARSER-ASM-017 @req REQ-PARSER-ASM-018 @req REQ-PARSER-ASM-019 @req REQ-PARSER-ASM-020 @req REQ-PARSER-ASM-021 @req REQ-PARSER-ASM-022 @req REQ-PARSER-ASM-023 @req REQ-PARSER-ASM-024
export interface PostProcessAssembler {
  /**
   * @pure @errors 引用缺失/不可达分支 → fatal；单条记录问题 warn+skip（ERR-007）。
   * @json 输出数组顺序 = sector 遍历顺序 + 各算法排序规则（ASM-018/019）。
   * @units @coords
   */
  postProcess(input: AssemblyInput): ParserOutcome<AssemblyResult>;
}

/** 顶层 parseMapFiles 选项（与 CLI 一致但不可含路径）。 */
export interface MapFilesOptions {
  readonly includeDlc: boolean;
  readonly mode: ParserMode;
}

/** 顶层请求（scsFilePaths 已由 ParserArchiveSelector 过滤且保持输入顺序）。 */
export interface MapFilesRequest {
  readonly scsFilePaths: readonly string[];
  readonly options: MapFilesOptions;
}

/** 三种模式的产物（REQ-PARSER-OUT-001/002/024/025）。 */
export type ParserMapFilesResult =
  | {
      readonly mode: 'all';
      readonly map: MapKind;
      readonly version: string;
      readonly data: ParserMapData;
      readonly icons: IconMap;
    }
  | {
      readonly mode: 'defs';
      readonly map: MapKind;
      readonly version: string;
      readonly data: ParserDefData;
    }
  | {
      readonly mode: 'icons';
      readonly map: MapKind;
      readonly version: string;
      readonly icons: IconMap;
    };

/**
 * 顶层管线（readEntries → version/defs/sectors/icons → postProcess；REQ-PARSER-CLI）。
 * @stateful 保持归档 fd 直到 dispose；dryRun 时不写输出（写由 ParserOutputWriter 负责）。
 * @req REQ-PARSER-CLI-009
 */
export interface MapFilesParser {
  /** @errors 任一 fatal 阶段失败 → 整体失败（不产生半套输出；REQ ERR-010）。 @pure @units @coords */
  parseMapFiles(request: MapFilesRequest): ParserResult<ParserMapFilesResult>;
}

/** 可测试的分阶段流水线（实现 MapFilesParser 时可组合这些步骤；REQ-PARSER ERR/LOG）。 */
export interface MapFilesPipeline {
  /** @pure @units @coords */
  readEntries(scsFilePaths: readonly string[]): ParserResult<ParserEntries>;
  /** @pure @units @coords */
  readVersion(entries: ParserEntries): ParserResult<VersionInfo>;
  /** @pure @units @coords */
  readLocales(entries: ParserEntries): ParserResult<LocaleFiles>;
  /** @pure @units @coords */
  parseDefs(entries: ParserEntries, application: GameApplication): ParserResult<ParsedDefData>;
  /** @pending ignoreNodeUids 由各 sector 父节点集合决定（SEC-008）。 @pure @units @coords */
  parseSectors(entries: ParserEntries, application: GameApplication): ParserResult<ParsedSectorFiles>;
  /** @pure @units @coords */
  parseIcons(entries: ParserEntries, map: MapKind): ParserOutcome<IconMap>;
  /** @pure @units @coords */
  assemble(input: AssemblyInput): ParserOutcome<AssemblyResult>;
}

// ============================================================================
// 12. 输出数据模型（消费者视图；权威声明 = map-data.ts，ADR-009）
// ----------------------------------------------------------------------------
// 25 MapData / 10 DefData 类型已迁移到 map-data.ts 并在文件顶部 re-export。
// 本节只保留 map-data.ts 未覆盖的 parser 补充类型：
// - FacilityIcon：parser 扩展图标集（含 port_overlay/train_ico/photo_sight_captured/
//   viewpoint；map-data 的 FacilityIcon 为基础 7 个设施图标）。
// - Poi 家族：task-80 起改为 re-export map-data 的 BasePoi/FacilityPoi/RoadPoi/LabeledPoi/
//   Poi（schema 权威 ADR-009；map-data 的 BasePoi.icon 为 FacilityIcon | string，可兼容
//   parser 扩展图标）；parser 不再重复声明。
// - SectorItem：sector 解析 item 联合，等价 map-data.MapItem（保留旧公开符号）。
// ============================================================================

/** POI 设施图标（parser 扩展；含 map-data 的 7 个基础图标 + 地图/交通图标）。 */
export type FacilityIcon =
  | 'gas_ico' | 'service_ico' | 'weigh_station_ico' | 'dealer_ico'
  | 'garage_large_ico' | 'recruitment_ico' | 'parking_ico'
  | 'port_overlay' | 'train_ico' | 'photo_sight_captured' | 'viewpoint'
  | string;

/**
 * POI 家族（REQ-PARSER OUT-018）：re-export map-data 权威声明（task-80，ADR-009）。
 * @req REQ-PARSER-ASM-012 @req REQ-PARSER-OUT-018
 */
export type { BasePoi, FacilityPoi, LabeledPoi, Poi, RoadPoi } from './map-data';

/** sector item 联合（等价 map-data.MapItem；REQ-PARSER SEC/OUT）。 */
export type SectorItem = MapItem;


// ============================================================================
// 13. 输出写入 / JSON 编码（REQ-PARSER-OUT-001..027、ERR-010、SER-01..06）
// ============================================================================

/** JSON 编码器（JSON.stringify(...,null,2) 等价；bigint→小写 hex 字符串）。 */
// @req REQ-PARSER-OUT-003
export interface ParserJsonEncoder {
  /**
   * @pure @json
   * - bigint → 十进制? 否：小写十六进制字符串（无 0x；REQ-PARSER OUT-003 SER-02）。
   * - undefined 对象字段省略；数组元素 undefined → null。
   * - 2 空格缩进；UTF-8；无尾随换行；键顺序 = 对象插入顺序。
   * @units @coords
   */
  encode(value: JsonValue): string;
}

/** 输出文件布局（文件名规则；REQ-PARSER OUT-001/002/024/025）。 */
// @req REQ-PARSER-OUT-025
export interface ParserOutputLayout {
  /** <map>-<key>.json（25 个 MapData key）。 @pure @units @coords */
  mapJsonFilename(map: MapKind, key: MapDataKey): string;
  /** <map>-<key>.json（10 个 DefData key）。 @pure @units @coords */
  defJsonFilename(map: MapKind, key: DefDataKey): string;
  /** icons/<key>.png。 @pure @units @coords */
  iconFilename(key: string): string;
  /** <map>-version.txt（内容 = 版本字符串，无换行）。 @pure @units @coords */
  versionFilename(map: MapKind): string;
  /** icons 子目录名。 */
  readonly iconsDirName: string;
}

/** 默认输出布局（与 REQ-PARSER OUT-001/024/025 一致）。 */
export const DEFAULT_OUTPUT_LAYOUT: ParserOutputLayout = {
  mapJsonFilename: (map, key) => map + '-' + key + '.json',
  defJsonFilename: (map, key) => map + '-' + key + '.json',
  iconFilename: key => 'icons/' + key + '.png',
  versionFilename: map => map + '-version.txt',
  iconsDirName: 'icons',
};

/** 输出写入器（原子性/部分输出语义见 REQ-PARSER ERR-010）。 */
// @req REQ-PARSER-ERR-010
export interface ParserOutputWriter {
  /**
   * @mutates 写 25 个 JSON 文件 + 返回写入路径（相对 outputDir）。
   * @errors 写入失败 → fatal(output-io)；已写文件保留（无原子事务）。
   * @pure @units @coords
   */
  writeMapData(outputDir: string, map: MapKind, data: ParserMapData): ParserResult<readonly string[]>;
  /** @mutates 写 10 个 JSON（defs 模式；cargoes 本地化已由装配完成）。 @pure @units @coords */
  writeDefData(outputDir: string, map: MapKind, data: ParserDefData): ParserResult<readonly string[]>;
  /** @mutates 写 icons/<key>.png。 @pure @units @coords */
  writeIcons(outputDir: string, icons: IconMap): ParserResult<readonly string[]>;
  /** @mutates 写 <map>-version.txt（无换行）。 @pure @units @coords */
  writeVersion(outputDir: string, map: MapKind, version: string): ParserResult<readonly string[]>;
}

// ============================================================================
// 14. 非功能契约（确定性/性能/线程/安全；REQ-PARSER-LOG-001..007、ERR-017）
// ============================================================================

/**
 * 确定性契约：
 * - 同输入（同一批归档 + 同一目录遍历顺序）→ 同输出字节（浮点原样；无时间戳/随机数）。
 * - 输出依赖归档顺序与 readdir 顺序（不额外排序）；P5 用同 fixture 断言字节一致。
 * @req REQ-PARSER-LOG-005
 * @req REQ-PARSER-LOG-005
 */
export interface ParserDeterminismContract {
  readonly deterministic: true;
  /** 排序规则说明（P5 对照表用；不参与运行时）。 */
  readonly orderingNotes: readonly string[];
}

/**
 * 性能/资源契约（P1 基线；REQ-PARSER-LOG-004）：
 * - 全量 341 MB map 数据可在单进程完成；归档 fd 常开、sector 逐文件读、tobj 每次解码。
 * - Go 版目标：不劣化 P1 基线（P5 记录）；内存/耗时预算见 REQ-NFR。
 * @req REQ-PARSER-LOG-004
 */
export interface ParserResourceContract {
  /** 归档 fd 生命周期（parseMapFiles 结束 dispose）。 */
  readonly archiveFdPolicy: 'open-until-dispose';
  /** 单线程（parser 无并发要求；Go 可并行但必须保序）。 */
  readonly concurrency: 'single-threaded-semantics';
}

/**
 * 安全/只读契约（REQ-PARSER-LOG-006）：
 * - 只读输入目录与已打开归档；只写 outputDir（dryRun 不写）；不联网；不读用户目录其他路径。
 * @req REQ-PARSER-ADDON-005 @req REQ-PARSER-LOG-006
 */
export interface ParserSecurityContract {
  readonly network: 'none';
  readonly writes: 'outputDir-only';
  readonly reads: 'inputDir-and-scs-only';
}

// ============================================================================
// 15. 跨域边界与待办（P2 合并窗口）
// ============================================================================
//
// 1) 输出 schema 边界
//    - 本文件 §12 ParserMapData/ParserDefData 是**生产者视图**（字段来自 REQ-PARSER OUT 表）。
//    - REQ-MAP 的消费者 schema 在 05-interfaces/map.ts / navigation.ts（MapDataLoader、
//      NavigationMappedData、Node/Road/... 消费视图）；generator.ts §3 也有一份消费侧等价声明。
//    - 三份声明当前重复；P2 合并建议：新建 map-data.ts 作为唯一 schema，parser.ts/map.ts/
//      generator.ts 改为 re-export（不改变签名）。见 INTERFACE-MAP-PARSER §5、Q-IF-01。
//    - JSON 值格式契约（bigint hex、字段省略、数组顺序）以 REQ-PARSER OUT-003 为准。
//
// 2) 与 REQ-NAV/REQ-MAP 的共享类型
//    - Node/Road/Prefab/PrefabDescription/Poi/Ferry/RoadLook 等在本文件与 navigation.ts 均声明；
//      字段以 REQ-PARSER OUT 为准（生产者），消费者可窄化。
//    - 坐标为游戏坐标（gameX/Y/Z，x=gameX、y=gameZ；sector 定点 /256），投影换算归 REQ-MAP
//      （GLOSSARY §2）。parser 只做字节→游戏坐标，不做 WGS84 投影。
//
// 3) 与 generator.ts 的边界
//    - generator 只消费 parser 输出 JSON（REQ-GEN-008..013）；不调用 parser 内部接口。
//    - 本文件不声明 generator 命令/产物接口（见 generator.ts）。
//
// 4) 与 launcher/platform 的边界
//    - 文件系统/进程/环境由 platform.ts 提供；本文件的 ParserFileSystem 是 parser 最小端口，
//      launcher 负责把 CLI 作为子进程调用（stdio/退出码）。
//
// 5) 待定（P3 前必须定稿）
//    - Q-IF-01 共享 map-data.ts 合并；Q-IF-02 SII AST 是否作为 P3 公共测试面；
//      Q-IF-03 ParserFileSystem 是否复用 platform.ts 的 FileStore；Q-IF-04 异步签名是否全部同步化；
//      Q-IF-05 错误消息文本是否作为 P5 对照契约；Q-IF-06 RegExp/编码细节（UTF-16 offset vs Go byte offset）；
//      Q-IF-07 版本号单源（parser --version）。
//
// 本文件为**声明草案**：无实现、无运行时代码（除常量对象）；P2 TS 重实现必须满足这些声明，
// P3 Go 接口按 INTERFACE-MAP-PARSER §3 机械翻译。
