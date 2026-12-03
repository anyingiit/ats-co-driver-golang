/**
 * 05-interfaces/libs.ts — 基础库域接口定义（P2-W2g）
 *
 * 目的
 * ----
 * 用语言中立的 TypeScript 声明表达 ATS Co-Driver「基础库域」的全部对外契约：
 * src/packages/libs/base/*（几何/数组/Map/断言/前置条件/集合/时序工具/日志）
 * 与 src/packages/libs/io/*（文件源、JSON 读写、graph/roundabouts/mapped-data
 * 读取、序列化、日志）。作为 P2 TS 重实现与 P3/P4 Go 实现的契约；Go 侧必须能
 * 由本文件机械翻译（模块→Go 包映射见 §13，逐条翻译表见
 * INTERFACE-MAP-LIBS.md §4）。
 *
 * 本文件也是「底层基础类型权威」（任务 P2-W2g）：
 * - Position/LineString/Extent/PositionLike 等几何基础类型；
 * - 单位/坐标别名（LngLat/XZ/GameXZ/GameMeters/PhysicalMeters/...）；
 * - NodeUid/ItemUid 与 JSON bigint=小写 hex 编解码契约；
 * - JsonValue/Bytes 等中立数据容器；
 * - 错误模型（断言语义/消息格式/可分类错误码）与日志级别契约。
 * 上述类型在 navigation.ts/map.ts/generator.ts/web.ts/plugin.ts 中当前存在
 * 重复声明；去重计划与逐项归属见 INTERFACE-MAP-LIBS.md §8（本文件为权威归属，
 * 其它接口文件应改为从本文件 re-export；改动由各文件 owner 执行，本任务不越权修改）。
 *
 * 覆盖（对照源实现与 P1 证据）
 * ----------------------------
 * - src/packages/libs/base/geom.ts      （23 exports：Position/Extent + 21 函数）
 * - src/packages/libs/base/array.ts     （rotateRight/rotateFromIndex）
 * - src/packages/libs/base/map.ts       （putIfAbsent/mapValues）
 * - src/packages/libs/base/assert.ts    （assertExists/assert）
 * - src/packages/libs/base/precon.ts    （UnreachableError/Preconditions）
 * - src/packages/libs/base/equals.ts    （areSetsEqual）
 * - src/packages/libs/base/throttle.ts  （throttle；产品可达 1 处）
 * - src/packages/libs/base/delay.ts     （delay；@notProductReachable）
 * - src/packages/libs/base/debounce.ts  （debounce；@notProductReachable）
 * - src/packages/libs/base/text.ts      （formatOrdinal；@notProductReachable）
 * - src/packages/libs/io/file-source.ts （FileSource/fromDir/fromZip）
 * - src/packages/libs/io/graph-data.ts  （readGraphData/FromZip + reviver）
 * - src/packages/libs/io/mapped-data.ts （MapDataKey/MappedData/readMapData/FromZip）
 * - src/packages/libs/io/roundabouts-data.ts（readRoundaboutsData/FromZip + reviver）
 * - src/packages/libs/io/write.ts       （writeArrayFile/GraphFile/RoundaboutsFile/GeojsonFile）
 * - src/packages/libs/io/logger.ts      （logger 实例与格式契约）
 * - src/packages/libs/io/index.ts       （模块公共面，无自身逻辑）
 *
 * 正式需求：REQ-LIB-001..079（04-requirements/REQ-LIB.md）；逐条追踪见
 * TRACEABILITY-LIB.md。本文件为 P2-W2k 定稿，按 ADR-008 处理 Q-LIBS 决策：
 * 类型权威=本文件；GraphData/RoundaboutData schema 权威=REQ-MAP/REQ-GEN 且 Go
 * 映射 internal/mapdata；process.exit→Go error；BigInt 显式 codec；logger 保原
 * 实现行为；toFixed 按 ECMA 语义（§11 黄金向量）。
 *
 * 约定（所有接口/函数必须标注）
 * ----------------------------
 * - @req <REQ ID>        对应需求条目（基础库无独立编号 REQ 时引用其被固化的
 *                        公式表/消费点；缺口见 INTERFACE-MAP-LIBS §10 Q-LIBS-01）
 * - @units <unit>        数值单位：gameMeters/physicalMeters/mapMeters/gameMiles/
 *                        gameMinutes/realSeconds/degrees/radians/unitHeading/mps/ms
 * - @coords <space>      ats/ets2（游戏平面 XZ）/lngLat（WGS84 [lng,lat]）/lcc
 * - @pure                纯函数：同输入同输出、无副作用、可并发
 * - @stateful            有内部状态（缓存/句柄/全局 level），调用顺序或生命周期影响结果
 * - @mutates             修改参数或进程级全局状态（须与 @stateful 同现或注明）
 * - @async               Go 侧返回 (T, error) 并接受 context.Context
 * - @threadsafe          实现可并发调用（未标注=调用方串行化）
 * - @throws              显式抛错条件（消息格式见 §1）
 * - @json                序列化契约（bigint=小写 hex、精度、键序、换行等）
 * - @legacyProcessExit   原实现直接在库内 process.exit；Go 版必须改为返回 error
 *                        （REQ-CLEANUP-P1-001 / REQ-CLEANUP-MAP-007），CLI 层映射退出码
 * - @notProductReachable 产品入口不可达（P1 覆盖清单外），Go 可选实现；语义仍须
 *                        与 TYPE 声明一致，以免 TS 重实现破坏行为
 * - @notExportedBySource 原实现模块私有；本文件将其契约化（P2 可公开或内部实现）
 * - @notPortable         TS/Node 特有实现细节；Go 用等价显式实现替代（禁止照搬）
 *
 * 不做的事情
 * ----------
 * - 不声明地图/导航域数据 schema（Node/Road/GraphData/RoundaboutData 等权威在
 *   REQ-MAP-016/017/018、REQ-GEN-102；Go 包 internal/mapdata）。本文件只声明
 *   读取器产出的容器形状（§9 的 *View 类型），且不 import 任何域接口文件
 *   （ADR-008：base/io 不反向依赖 mapdomain，避免 Go 包环）。
 * - 不声明 platform.ts 的宿主 FileSystem（通用文件系统能力）；本文件的 FileSource
 *   是面向「具名 JSON 文本」的窄只读抽象（目录或 zip），二者关系见 §8。
 * - 不声明 HTTP/WS/CLI 协议（server/launcher/parser/generator 域接口负责）。
 * - 不引入 Node/浏览器专有类型（无 Buffer/fs/AdmZip；用 string/Bytes/JsonValue）。
 *
 * 校验
 * ----
 * cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext
 *   --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/libs.ts
 */

// 无外部 import：基础库域自包含（ADR-008）。GraphData/RoundaboutData 的完整
// schema 权威见 REQ-MAP-016/017/018、REQ-GEN-102（Go: internal/mapdata）；
// 本文件只声明读取器产出的容器形状（§9）。

// ============================================================================
// 0. 基础类型与单位别名（权威；其它接口文件应 re-export 本组）
//    依据：src/packages/libs/base/geom.ts；
//    @req REQ-LIB-001..008（类型/单位/UID/JSON 容器契约；见 REQ-LIB.md §1）
//    去重台账见 INTERFACE-MAP-LIBS.md §8（ADR-008 已定稿归属）。
// ============================================================================

// ---- 0.1 数值单位别名（Go: float64/int64 + 参数名后缀） ----
//
// 术语/换算唯一链 = ADR-017（归口 REQ-MAP §1 + GLOSSARY §2；本文件只引用，不重新定义）：
// - game unit：ATS/ETS2 原始世界坐标（SCS SDK placement）的单位；game metre（游戏米）
//   是 game unit 的语义别名，不是投影换算系数。
// - map metre（投影米）：game unit 经 LCC 投影到 WGS84 后的真实地球米：
//     metres = units × mapFactor × lengthOfDegree
//   lengthOfDegree = 6,370,997·π/180 = 111,194.874285…；ATS 每轴系数（精算）：
//   东向 0.000176689948 → 19.647017 m/unit；北向 −0.00017706234 → 19.688425 m/unit
//   （符号仅表示游戏 Z 轴与北向相反；文档可四舍五入 19.6470/19.6884）。
//   禁止使用“1 游戏单位 ≈ 19.7553 米”作为定义（那只是特定路线实测均值，仅可作黄金样例）。
// - physical metre（现实米）= map metre：投影后即真实世界米；世界相对现实 1:20 压缩是
//   设计比例，不改变单位定义，也不得写成“1 游戏单位 ≈ 1/20 现实米”。
// - MAP_SCALE=20：仅用于物理米→游戏世界里程/ETA 显示换算（server remaining × MAP_SCALE），
//   不是坐标投影系数，不得用于几何换算。
// 拼写约定：抽象单位统一 metre/metres（英式）；代码标识符沿用 *Meters 后缀。

/** 现实米（physical metre；= map metre；司机/车辆尺度：倒计时、语音距离）。 @units physicalMeters */
export type PhysicalMeters = number;
/** 游戏米（game metre；game unit 的语义别名；坐标单位，不是投影系数）。 @units gameMeters */
export type GameMeters = number;
/** 投影米（map metre；LCC 投影后的真实地球米；换算链见 ADR-017）。 @units mapMeters */
export type MapMeters = number;
/** 游戏英里（UI 显示）。 @units gameMiles */
export type GameMiles = number;
/** 游戏时钟分钟（绝对游戏分钟）。 @units gameMinutes */
export type GameMinutes = number;
/** 真实秒（墙钟）。 @units realSeconds */
export type RealSeconds = number;
/** 毫秒（墙钟或定时器）。 @units ms */
export type Milliseconds = number;
/** 度。 @units degrees */
export type Degrees = number;
/** 弧度。 @units radians */
export type Radians = number;
/** 归一化朝向 0..1（ATS heading）。 @units unitHeading */
export type UnitHeading = number;
/** 方位角：度，0=北，顺时针。 @units degrees */
export type BearingDegrees = number;
/** 速度：米/秒。 @units mps */
export type SpeedMps = number;

// ---- 0.2 坐标/几何基础类型（geom.ts 的输入输出；JSON 中立） ----

/**
 * 二维位置 [x, y]（游戏平面坐标；x=东、y=北）。
 * @coords ats/ets2 @units gameMeters
 */
export type Position = readonly [x: number, y: number];

/** 点（Position 的语义别名；Go: struct{X,Y float64}）。 @coords ats/ets2 @units gameMeters */
export type Point = Position;

/**
 * 折线（点序列）。业务折线另按 JSON 契约编码：GeoJSON 为 LngLat[]，
 * mapbox/polyline 为 EncodedPolyline（navigation.ts）；本类型是中性内存形态。
 * @coords ats/ets2 @units gameMeters
 */
export type LineString = readonly Position[];

/**
 * 位置输入联合（原实现内部类型 PositionLike，此处提升为公开类型以便签名可读）：
 * - Position（[x,y] 或更长数字数组，实现只取前两维；数组长度 < 2 抛错）
 * - 任意 {x,y} 对象
 * Go: 无法表达联合 → 提供 PositionOf(v) 或两个重载函数（见 §13/INTERFACE-MAP-LIBS §4）。
 * @coords ats/ets2 @units gameMeters
 */
export type PositionLike =
  | Position
  | readonly number[]
  | Readonly<{ x: number; y: number }>;

/** 轴对齐包围盒 [minX, minY, maxX, maxY]（含边界）。 @coords ats/ets2 */
export type Extent = readonly [
  minX: number,
  minY: number,
  maxX: number,
  maxY: number,
];

/** 平面点对象 {x, y}（地图平面；与 Position 语义相同，历史命名）。 @coords ats/ets2 */
export interface XZ {
  readonly x: number;
  readonly y: number;
}

/** 游戏 XZ 平面坐标 [x, z]（插件/遥测空间的 x/z）。 @coords ats/ets2 */
export type GameXZ = readonly [x: number, z: number];

/** WGS84 经纬度 [lng, lat]（度）。 @coords lngLat @units degrees */
export type LngLat = readonly [lng: number, lat: number];

/** 插件三维位置（X/Y/Z：Y=高度）。 @coords ats/ets2 */
export interface GamePosition3 {
  readonly X: number;
  readonly Y: number;
  readonly Z: number;
}

/** 地图种类（usa=ATS / europe=ETS2）。 @req REQ-MAP-050 */
export type MapKind = 'usa' | 'europe';

// ---- 0.3 标识符与 JSON bigint 编解码（权威契约） ----

/**
 * SCS 对象 UID（内存为 bigint/uint64）。
 * @json JSON 一律小写十六进制字符串：无 0x、无前导零、0n 序列化为 "0"。
 * @req REQ-PARSER-OUT-003 @req REQ-GEN-009
 */
export type NodeUid = bigint;

/** 地图物品 UID（同上；区分语义用）。 @json 同 NodeUid */
export type ItemUid = bigint;

/** UID 的 JSON 字符串形态（小写十六进制，无 0x）。 */
export type UidHex = string;

/** UID 合法 hex 形态正则（严格小写；大写/0x 前缀/空串非法）。 */
export declare const UID_HEX_PATTERN: RegExp;

/**
 * UID 反序列化（内部函数 toBigInt 的契约化）。
 * @pure @throws invalid-hex：非 string 或不匹配 UID_HEX_PATTERN 时抛
 *          assertion-failed（原实现 assert 消息为 "assertion failed: undefined"）。
 * @json 0x 前缀不允许（"0x1a" 非法）；前导零允许（"00ff" -> 255n），
 *       序列化时不会产生前导零。
 * @notExportedBySource 原实现为模块私有；P2 重实现可作为内部函数或公共 codec，
 *       但行为必须一致（Go: 自定义 UnmarshalJSON/ParseUid）。
 * @req REQ-PARSER-OUT-003 @req REQ-GEN-009
 */
export declare function uidFromHex(hex: UidHex): NodeUid;

/**
 * UID 序列化（内部 toJSON 的契约化）。
 * @pure @json 255n -> "ff"；0n -> "0"；2^64-1 -> "ffffffffffffffff"（不截断/不丢精度）。
 * @notExportedBySource Go: 自定义 MarshalJSON；禁止全局篡改语言运行时（见 §11 副作用约定）。
 * @req REQ-PARSER-OUT-003
 */
export declare function uidToHex(uid: NodeUid): UidHex;

/**
 * 全局 BigInt JSON 序列化副作用（原实现 write.ts 模块加载时执行）：
 * BigInt.prototype.toJSON = function () { return this.toString(16); }
 * 该副作用使进程内所有 JSON.stringify 把 bigint 写为小写 hex；import 顺序敏感
 * （任何先于 write.ts 的 bigint JSON 序列化都会抛 TypeError）。
 * @stateful @mutates（进程级）@notPortable Go 版应改为显式 UID codec，不复制全局补丁。
 * @req REQ-PARSER-OUT-003 @req REQ-CLEANUP-P1-004
 */
export interface BigIntJsonSideEffect {
  /** 已安装时 true；用于诊断（原实现不可观测，属新接口建议）。 */
  readonly installed: boolean;
  /** 幂等安装（Go: no-op）。 @stateful @mutates（进程级） */
  install(): void;
}

// ---- 0.4 JSON/字节容器（中立；权威归属本文件） ----

/** JSON 原始值。 */
export type JsonPrimitive = string | number | boolean | null;
/** JSON 值（不透明 JSON 载体）。 */
export type JsonValue =
  | JsonPrimitive
  | JsonObject
  | readonly JsonValue[];
/** JSON 对象。 */
export interface JsonObject {
  readonly [key: string]: JsonValue;
}
/** 字节序列（Go: []byte）。 */
export type Bytes = Uint8Array;
/** 显式可空（Go: 指针/Valid 包装；区分缺失与零值）。 */
export type Nullable<T> = T | null;

// ============================================================================
// 1. 错误模型（权威）
//    原实现抛 JS Error（无分类）；本文件把「可分类错误」与「消息格式」显式化，
//    供 P2 TS 重实现（须保持 P1 断言消息）与 Go（error + 哨兵分类）共同遵守。
//    依据：wp-1 报告 §6；REQ-CLEANUP-P1-001..006；REQ-GEN-006/105。
//    @req REQ-LIB-034/035（错误消息黄金表 / 退出码契约；ADR-008 决策）
// ============================================================================

/**
 * 库错误分类（Go: 哨兵 error + errors.Is）。
 * - assertion-failed    不变量/数据假设失败（assert/assertExists/reviver hex 校验）
 * - precondition-failed 前置条件失败（Preconditions.checkArgument/checkState、几何入参校验）
 * - unreachable         不可达分支（UnreachableError；枚举/联合类型收窄失败）
 * - invalid-json        JSON 语法错误或根不是数组（readArrayFile）
 * - missing-file        目录/zip 中缺少所需文件（readMapData 缺文件）
 * - missing-zip-entry   zip 内缺少具名条目（FileSource.readUtf8）
 * - io-error            文件系统读写失败（透传宿主错误）
 * - unknown-focus-city  focus city 不存在（原实现 exit 2）
 * - unsupported-key     未知 mapDataKey / override type / focus type / poi 类型
 */
export type LibErrorCode =
  | 'assertion-failed'
  | 'precondition-failed'
  | 'unreachable'
  | 'invalid-json'
  | 'missing-file'
  | 'missing-zip-entry'
  | 'io-error'
  | 'unknown-focus-city'
  | 'unsupported-key';

/**
 * 库错误（TS 侧须为 Error 子类，保持 instanceof Error 与 message 兼容）。
 * @go 每种 code 一个哨兵 error；消息文本按下表生成（类型断言/日志兼容）。
 */
export interface LibError extends Error {
  readonly code: LibErrorCode;
  /** 结构化上下文（Go: fmt.Errorf 的 %w + 包装）。 */
  readonly detail?: Readonly<Record<string, string | number | boolean>>;
}

/**
 * 错误消息黄金表（P1 断言已固化；P2/P4/P5 必须保持）。
 * 注意 assert/Preconditions 在无 msg 时 new Error(undefined) => message 为空串，
 * 唯一例外是 assert：模板字符串把 undefined 渲染为字面量 "undefined"。
 */
export declare const ERROR_MESSAGES: Readonly<{
  /** "assertion failed: " + String(msg)；msg 缺省时为 "assertion failed: undefined"。 */
  assertFailed: (msg?: string) => string;
  /** 原样 msg（undefined => 空串）。 */
  preconditionFailed: (msg?: string) => string;
  /** "unreachable value " + JSON.stringify(value)（字符串值带引号）。 */
  unreachable: (value: unknown) => string;
  /** "zip " + zipPath + " has no entry named " + name。 */
  missingZipEntry: (zipPath: string, name: string) => string;
  /** 空串（readArrayFile：JSON 根不是数组时 throw new Error()）。 */
  emptyMessage: () => string;
}>;

/**
 * readMapData 的错误码与 CLI 退出码映射（原实现库内直接 process.exit）。
 * @legacyProcessExit 原实现：缺 JSON 文件 exit 1；focus city 不存在 exit 2。
 * Go 版：返回带 code 的 error；CLI 层按本表映射退出码（REQ-GEN-006）。
 */
export type MapDataExitCode = 1 | 2;

// ============================================================================
// 2. 断言 / 前置条件（base/assert.ts、base/precon.ts）
//    错误语义（P1 已固化，见 §1 ERROR_MESSAGES）：
//    - assert(cond, msg)：失败 -> Error("assertion failed: <msg>")
//    - assertExists(x, msg)：x == null（null/undefined）-> Error(<msg>)
//    - Preconditions.checkArgument/checkState(cond, msg)：失败 -> Error(<msg>)
//    - UnreachableError(x)：Error("unreachable value " + JSON.stringify(x))
//    Go：数据/输入错误一律返回 error（不得 exit/panic 进程）；
//    仅真正的程序不变量可用 panic（须在进程边界 recover 并转 error/退出码）。
//    @req REQ-PARSER-ERR-014 @req REQ-GEN-105 @req REQ-CLEANUP-P1-001
//    @req REQ-LIB-029..035
// ============================================================================

/**
 * 非空断言。
 * @pure @throws assertion-failed（x 为 null/undefined；错误消息 = msg 原样，缺省空串）
 * @go func AssertExists[T any](x *T, msg string) (T, error)；或值版本 + valid bool。
 */
export declare function assertExists<T>(x: T, msg?: string): NonNullable<T>;

/**
 * 条件断言（TypeScript 断言签名收窄类型；Go: no-op at type level）。
 * @pure @throws assertion-failed（消息固定前缀 "assertion failed: "）
 */
export declare function assert(
  condition: boolean,
  msg?: string,
): asserts condition;

/**
 * 前置条件组（原实现为 class + static 方法）。
 * @go package 级函数（CheckArgument/CheckState/CheckExists）。
 */
export declare class Preconditions {
  /** @throws precondition-failed（消息 = msg 原样，缺省空串） */
  static checkArgument(condition: boolean, msg?: string): asserts condition;
  /** @throws precondition-failed */
  static checkState(condition: boolean, msg?: string): asserts condition;
  /** @throws assertion-failed（委托 assertExists） */
  static checkExists<T>(x: T, msg?: string): NonNullable<T>;
}

/**
 * 不可达分支错误（switch/联合类型收窄失败）。
 * @throws unreachable（消息 = "unreachable value " + JSON.stringify(value)）
 * @go 保留为 error（不 panic）：数据驱动的不可达也按 error 返回，避免库内杀进程。
 */
export declare class UnreachableError extends Error {
  constructor(x: never);
}

// ============================================================================
// 3. 几何纯函数（base/geom.ts；23 exports）
//    公式权威：REQ-GEN §1.1 表（P3 必须逐条实现）；本文件给出精确签名/单位/边界。
//    全部 @pure（无副作用、可并发），除注明 @throws 外不抛错。
//    角度约定：数学平面逆时针为正；normalizeRadians 值域 (-PI, PI]。
//    @req REQ-LIB-009..022（每函数一条正式 REQ；追踪见 TRACEABILITY-LIB.md）
// ============================================================================

/** 平移：p + d。 @pure */
export declare function translate(p: Position, d: Position): Position;

/**
 * 多点求和（reduce 无初始值）。
 * @pure @throws TypeError：零参数调用时抛 TypeError（Reduce of empty array），
 *         这是 JS 运行期怪癖而非受控错误；产品调用点均传参（见 INTERFACE-MAP-LIBS §10）。
 */
export declare function add(...positions: Position[]): Position;

/** a - b（支持数组/对象两种 PositionLike）。 @pure @throws precondition-failed（数组长度<2） */
export declare function subtract(a: PositionLike, b: PositionLike): Position;

/** 以 o（缺省原点）为中心缩放 p。 @pure */
export declare function scale(
  p: Position,
  s: number,
  o?: Position,
): Position;

/** 以 o（缺省原点）为中心按 [sx,sy] 非等比缩放。 @pure */
export declare function nonUniformScale(
  p: Position,
  s: Position,
  o?: Position,
): Position;

/**
 * 绕 o（缺省原点）逆时针旋转 theta 弧度。
 * @pure
 * 公式：x' = cos(t)*(px-ox) - sin(t)*(py-oy) + ox；y' = sin(t)*(px-ox) + cos(t)*(py-oy) + oy。
 */
export declare function rotate(
  p: Position,
  theta: Radians,
  o?: Position,
): Position;

/**
 * 欧氏距离 sqrt((x2-x1)^2 + (y2-y1)^2)。
 * @pure @units gameMeters @throws precondition-failed（数组长度<2）
 */
export declare function distance(a: PositionLike, b: PositionLike): number;

/** 到原点距离（= distance(p,[0,0])）。 @pure */
export declare function magnitude(p: PositionLike): number;

/** 中点 [(x1+x2)/2, (y1+y2)/2]。 @pure */
export declare function midPoint(a: PositionLike, b: PositionLike): Position;

/** 点积 x1*x2 + y1*y2。 @pure */
export declare function dot(a: PositionLike, b: PositionLike): number;

/** Extent 中心。 @pure */
export declare function center(extent: Extent): Position;

/**
 * 点集算术平均（逐项 x/y 累加后 / count）。
 * @pure 接受 {x,y} 对象与 [x,y] 数组混排；空输入返回 [NaN, NaN]（不抛错）。
 */
export declare function centroid(
  items: Iterable<{ x: number; y: number } | readonly [number, number]>,
): Position;

/**
 * 两向量夹角（从原点看）。
 * @pure 实现：normalizeRadians(acos(dot/(|a|*|b|)))。
 * @returns 0..PI（源 JSDoc 写 [0,PI/2]，以实现为准；退化向量可能得 NaN）。
 */
export declare function angleBetweenPoints(
  a: PositionLike,
  b: PositionLike,
): number;

/**
 * 向量 B 相对向量 A 的有向夹角（A 的朝向为 0 基准）。
 * @pure @returns (-PI, PI]：-PI/2=B 相对 A 逆时针 90 度，0=同向，+PI/2=顺时针 90 度。
 * @coords ats/ets2
 */
export declare function angleBetweenVectors(
  A: readonly [PositionLike, PositionLike],
  B: readonly [PositionLike, PositionLike],
): number;

/** 三次 Hermite 样条控制点（位置 + 朝向弧度）。 */
export interface SplinePoint {
  readonly position: Position;
  readonly rotation: Radians;
}

/**
 * 三次 Hermite 插值生成样条点。
 * @pure @units gameMeters @throws precondition-failed（steps <= 0）
 * 公式：p(t)=p0(2t^3-3t^2+1)+m0(t^3-2t^2+t)+p1(-2t^3+3t^2)+m1(t^3-t^2)，
 *      m0/m1 = dist*(cos rot, sin rot)，t=i/steps，i=0..steps，返回 steps+1 点。
 * 默认 steps = min(8, floor(abs(tan(start.rotation - end.rotation)) * 20) + 1)。
 */
export declare function toSplinePoints(
  start: SplinePoint,
  end: SplinePoint,
  steps?: number,
): Position[];

/**
 * 点集包围盒 [minX,minY,maxX,maxY]（接受对象/数组混排）。
 * @pure @throws precondition-failed（空输入；原实现消息为空串）
 */
export declare function getExtent(
  items: Iterable<{ x: number; y: number } | readonly [number, number]>,
): Extent;

/** 点是否在包围盒内（各轴含边界）。 @pure */
export declare function contains(
  extent: Readonly<Extent>,
  position: PositionLike,
): boolean;

/** 向外扩张包围盒 delta（各方向）。 @pure @throws precondition-failed（delta < 0） */
export declare function grow(extent: Readonly<Extent>, delta: number): Extent;

/**
 * 角度归一化到 (-PI, PI]。
 * @pure 实现：((theta % 2PI) + 2PI) % 2PI，> PI 时减 2PI。
 * 样例：0->0；PI->PI；-PI->PI；3PI/2->-PI/2；-3PI/2->PI/2；2PI->0。
 * @req REQ-NAV-011 @req REQ-MAP-049（消费点：rotation 归一化）
 */
export declare function normalizeRadians(theta: number): Radians;

/** 度->弧度（经 normalizeRadians，故值域 (-PI,PI]；360 度 -> 0）。 @pure */
export declare function toRadians(deg: Degrees): Radians;

/** 弧度->度（经 normalizeRadians，故值域 (-180,180]；-PI -> 180）。 @pure */
export declare function toDegrees(rad: Radians): Degrees;

// ============================================================================
// 4. 数组工具（base/array.ts）
//    @req REQ-LIB-023/024/028
// ============================================================================

/**
 * 右旋数组 count 位（count=0 返回浅拷贝）。
 * @pure @throws precondition-failed：要求 0 <= count < arr.length（空数组/越界均抛错，消息空串）
 * 样例：[1,2,3],1 -> [3,1,2]；[1,2,3],2 -> [2,3,1]。
 */
export declare function rotateRight<T>(
  arr: readonly T[],
  count: number,
): T[];

/**
 * 以 index 为起点旋转（负数/越界按 ((index % len) + len) % len 归一化）。
 * @pure 空数组返回同一引用；非空返回新数组。
 * 样例：[1,2,3],-1 -> [3,1,2]；[1,2,3],4 -> [2,3,1]。
 */
export declare function rotateFromIndex<T>(arr: T[], index: number): T[];

// ============================================================================
// 5. Map / Set 工具（base/map.ts、base/equals.ts）
//    @req REQ-LIB-025..028
// ============================================================================

/**
 * key 不存在或值为 null/undefined 时写入并返回 defValue，否则返回现有值。
 * @stateful @mutates（修改传入 map；null 与 undefined 均视为缺失）
 * @go func PutIfAbsent[K comparable, V any](m map[K]V, k K, def V) V
 */
export declare function putIfAbsent<K, V>(
  key: K,
  defValue: V,
  map: Map<K, V>,
): V;

/** 对每个 value 应用 m，返回新 Map（保持 key 插入顺序）。 @pure */
export declare function mapValues<K, V, U>(
  map: ReadonlyMap<K, V>,
  m: (v: V) => U,
): Map<K, U>;

/** 集合相等（大小相同且逐个包含）。 @pure */
export declare function areSetsEqual<T>(a: Set<T>, b: Set<T>): boolean;

// ============================================================================
// 6. 时序工具（base/throttle.ts / delay.ts / debounce.ts / text.ts）
//    @req REQ-LIB-076（时序工具语义与 Go 实现范围）
//    产品可达性：throttle 被 detect-theme-mode-events 使用；其余当前不可达
//    （@notProductReachable）。Go 实现范围见 REQ-LIB-076（ADR-008：按原实现
//    行为保真；不可达工具可由 Go 侧裁剪，TS 重实现保留）。
// ============================================================================

/**
 * 节流：等待窗口内再次调用返回 undefined 且不执行回调。
 * @stateful（闭包 wait 标志）@notThreadsafe
 * @returns 命中的那次返回 callback 结果；被节流时返回 undefined。
 * @req REQ-NAV-051（主题模式事件消费点）
 */
export declare function throttle<T extends unknown[], U>(
  callback: (...args: T) => U,
  delayMs: Milliseconds,
): (...args: T) => U | undefined;

/**
 * 延迟指定毫秒 resolve。
 * @async @pure（除定时器副作用）@notProductReachable
 * 语义：ms=0 也经 setTimeout 异步（下一宏任务）。
 */
export declare function delay(ms: Milliseconds): Promise<void>;

/**
 * 防抖：每次调用重置计时器，静默 delay 毫秒后以最后一次参数调用回调。
 * @stateful @notThreadsafe @notProductReachable
 */
export declare function debounce<T extends unknown[]>(
  callback: (...args: T) => void,
  delayMs: Milliseconds,
): (...args: T) => void;

/**
 * 英文序数格式化（1st/2nd/3rd/4th/11th/21st...）。
 * @pure（依赖 Intl.PluralRules('en-US', {type:'ordinal'}) 的规则表）
 * @notProductReachable
 * Go 版必须显式实现英文序数规则（不依赖 locale 库）；规则：11/12/13 -> th，
 * 末位 1/2/3 -> st/nd/rd，其余 th。
 */
export declare function formatOrdinal(n: number): string;

// ============================================================================
// 7. 日志（io/logger.ts）
//    原实现：consola 双实例；导出 logger 自定义 reporter 做 bigint 格式化与
//    warn/error 紧凑前缀。格式非严格契约，但级别与 bigint 形态是契约。
//    @req REQ-GEN-007 @req REQ-PARSER-LOG-001/002/005 @req REQ-NFR-OBS-003
//    @req REQ-LIB-036..040（logger 保原实现行为；NFR 目标态归 P6，ADR-008）
// ============================================================================

/** consola LogLevels（值即级别；Go: const）。 */
export declare const LOG_LEVELS: Readonly<{
  fatal: 0;
  error: 0;
  warn: 1;
  log: 2;
  info: 3;
  success: 3;
  fail: 3;
  ready: 3;
  start: 3;
  box: 3;
  debug: 4;
  trace: 5;
}>;

/** 日志级别名。 */
export type LogLevelName =
  | 'fatal'
  | 'error'
  | 'warn'
  | 'log'
  | 'info'
  | 'success'
  | 'fail'
  | 'ready'
  | 'start'
  | 'box'
  | 'debug'
  | 'trace';

/** 数值级别（越小越严重；过滤规则：level <= logger.level 才输出）。 */
export type LogLevel = number;

/** 传递给 reporter 的日志对象（consola LogObject 的中立形态）。 */
export interface LogObject {
  readonly level: LogLevel;
  /** 已由自定义 reporter 归一化：bigint -> ANSI 着色后的 "0x<hex>" 字符串。 */
  readonly args: readonly unknown[];
  readonly date?: Date;
  readonly tag?: string;
}

/** 日志输出端（Go: interface 或 func；测试/CLI 可替换）。 */
export interface LogReporter {
  /** @stateful（实现负责输出；不得抛错中断业务） */
  log(logObj: LogObject): void;
}

/**
 * 日志器（导出实例 logger）。
 * @stateful（内部 level/可变配置；reporter 可增删）
 * @errors 不抛错（日志失败应吞掉或走 stderr，不中断业务）。
 * 级别契约：
 * - 默认 info(3)；NODE_ENV=test 时 consola 默认降为 warn(1)（P1 观察到）；
 *   CONSOLA_LEVEL 可覆盖（consola 行为）。
 * - Go 成品：默认 info；CODRIVER_LOG_LEVEL 覆盖（REQ-NFR-OBS-003）。
 * - 流：NFR 要求 error->stderr、info/warn->stdout；当前 TS 自定义 reporter 把
 *   warn/error 走 _logger.log(...)（log 级别），实际落 stdout——差异登记为
 *   INTERFACE-MAP-LIBS §10 Q-LIBS-04，P2 需决策。
 */
export interface Logger {
  level: LogLevel;
  /** @stateful */
  fatal(...args: unknown[]): void;
  /** @stateful */
  error(...args: unknown[]): void;
  /** @stateful */
  warn(...args: unknown[]): void;
  /** @stateful */
  log(...args: unknown[]): void;
  /** @stateful */
  info(...args: unknown[]): void;
  /** @stateful */
  success(...args: unknown[]): void;
  /** @stateful */
  fail(...args: unknown[]): void;
  /** @stateful */
  ready(...args: unknown[]): void;
  /** @stateful */
  start(...args: unknown[]): void;
  /** @stateful */
  box(...args: unknown[]): void;
  /** @stateful */
  debug(...args: unknown[]): void;
  /** @stateful */
  trace(...args: unknown[]): void;
  /** 追加 reporter（测试观察用；原实现 consola API）。 @stateful */
  addReporter(reporter: LogReporter): void;
  /** 移除 reporter（按对象同一性）。 @stateful */
  removeReporter(reporter: LogReporter): void;
}

/** 导出的共享日志器（模块单例）。 */
export declare const logger: Logger;

/**
 * 参数格式化契约（自定义 reporter 的行为）：
 * - bigint -> colors.yellow("0x" + arg.toString(16))（十六进制小写；ANSI 颜色，
 *   颜色禁用时无转义码）
 * - 非 bigint 原样透传
 * - warn 前缀 colors.yellow("⚠")，error 前缀 colors.red("✖")（经内层 logger 输出，
 *   不增加空行；颜色禁用时仅前缀字符）
 * @pure（不修改入参；返回新值）
 */
export declare function formatLogArg(arg: unknown): unknown;

// ============================================================================
// 8. 文件源（io/file-source.ts）
//    面向「具名 JSON 文本」的窄只读抽象；支持目录与 zip 两种实现。
//    与 platform.ts FileSystem 的关系：FileSource 只读、按 basename 取文件、
//    不做目录遍历/写；FileSystem 是通用宿主能力。二者不可互相替代（见 §8 注）。
//    @req REQ-GEN-008 @req REQ-GEN-102 @req REQ-MAP-022/023
//    @req REQ-LIB-041..045
// ============================================================================

/**
 * 只读具名文本文件源。
 * 名字必须是裸文件名（如 "usa-roads.json"）；实现负责在自己的存储中解析。
 * @go type FileSource interface { Has(name string) bool; ReadUTF8(name string) (string, error); Describe() string; Close() error }
 *     说明：Go 实现需显式释放 zip 句柄（Close）；TS 原实现无 Close（AdmZip 驻留内存）。
 */
export interface FileSource {
  /** 是否存在该具名文件（不抛错）。 @pure（相对底层存储） */
  has(name: string): boolean;
  /**
   * 读取 UTF-8 文本。
   * @stateful（IO 读取；目录实现每次访问宿主文件系统）
   * @throws missing-zip-entry（zip 实现缺条目：消息 "zip <zipPath> has no entry named <name>"）
   * @throws io-error（目录实现：宿主 fs 错误透传，如 ENOENT）
   */
  readUtf8(name: string): string;
  /** 人类可读标识（目录实现=原样目录字符串；zip 实现=原样 zip 路径），用于错误消息。 @pure */
  describe(): string;
}

/**
 * 目录文件源。
 * @pure（构造无 IO；每次调用都重新查文件系统）
 * @stateful（读取的是构造时所给目录的当前状态）
 * 语义：has = fs.existsSync(path.join(dir,name))；readUtf8 = fs.readFileSync(..., 'utf-8')；
 *       describe = dir（不做路径规范化/绝对化）。
 */
export declare function fromDir(dir: string): FileSource;

/**
 * zip 文件源。
 * @stateful（构造时立即解析整个归档并驻留内存；无显式 close）
 * @throws io-error（路径不存在/非 zip/损坏 -> AdmZip 构造异常）
 * 语义：
 * - 条目按 path.basename(entryName) 建索引（"subset/usa-roads.json" 可用
 *   "usa-roads.json" 读取）；目录条目跳过。
 * - 同名 basename 后写覆盖先写（Map.set 语义；登记为契约风险 Q-LIBS-05）。
 * - readUtf8 = entry.getData().toString('utf-8')；无效 UTF-8 由 Node 替换为
 *   U+FFFD（不抛错）。
 */
export declare function fromZip(zipPath: string): FileSource;

// ============================================================================
// 9. graph / roundabouts JSON 读取器（io/graph-data.ts、io/roundabouts-data.ts）
//    GraphData/RoundaboutData 的完整 schema 权威在 REQ-MAP-016/017/018 与
//    REQ-GEN-102（Go: internal/mapdata）。本文件不 import 地图域接口，只声明
//    读取器产出的容器形状（*View）；payload 由 mapdata 域类型特化（ADR-008）。
//    @req REQ-GEN-102 @req REQ-MAP-016/022 @req REQ-NAV-021 @req REQ-LIB-046..051
// ============================================================================

/**
 * 读取器产出的图数据容器（io 视图）。
 * @schema GraphData 字段级 schema 权威：REQ-MAP-016/017/018、REQ-GEN-102；
 *         Go 包 internal/mapdata.GraphData。
 * @json { graph: [[hexUid, neighbors], ...], serviceAreas: [[hexUid, area], ...] }
 *       （读取时转 Map<bigint, ...>）。
 */
export interface GraphDataView<Neighbors = unknown, ServiceArea = unknown> {
  readonly graph: ReadonlyMap<NodeUid, Neighbors>;
  readonly serviceAreas: ReadonlyMap<NodeUid, ServiceArea>;
}

/** 环岛出口（io 视图；schema 权威 REQ-GEN-096 / REQ-NAV-021）。 @units radians */
export interface RoundaboutExitView {
  /** 相对入口的出口序号（0-based；对外 +1）。 */
  readonly exitIndex: number;
  readonly rotateStartIndex: number;
  readonly numInnerNodes: number;
  /** 出口角度 [-PI, PI]（相对入口，正值 CW）。 */
  readonly angle: Radians;
}

/** 环岛描述（io 视图；入口 uid -> 出口 uid -> 出口信息）。 */
export interface RoundaboutDescView {
  /** 环内节点 uid（不含入口/出口；唯一）。 */
  readonly cycleNodeUids: readonly NodeUid[];
  readonly paths: ReadonlyMap<NodeUid, ReadonlyMap<NodeUid, RoundaboutExitView>>;
}

/** 环岛数据容器（io 视图；schema 权威 REQ-GEN-102/REQ-NAV-021）。 */
export interface RoundaboutDataView {
  readonly prefabTokens: ReadonlySet<string>;
  /** 入口节点 uid -> descs 下标（同 entrance 后出现的 desc 覆盖先出现的）。 */
  readonly descsIndex: ReadonlyMap<NodeUid, number>;
  readonly descs: readonly RoundaboutDescView[];
}

/**
 * 从目录或 FileSource 读取 <map>-graph.json。
 * @stateful（IO + 日志）@throws io-error/missing-zip-entry/invalid-json/assertion-failed
 * 行为：
 * 1) input 为 string 时 fromDir(input)，否则直接使用；
 * 2) readUtf8("<map>-graph.json") + JSON.parse(reviver)；
 * 3) 日志（非严格文本契约）："reading <map> graph data..."、graph 节点数、service area 数。
 * reviver 规则（顺序敏感，JSON.parse 自底向上）：
 * - key == "graph" 且值为 ["<hexUid>", neighbors][] -> Map<bigint, Neighbors>
 * - key == "serviceAreas" 且值为 ["<hexUid>", ServiceArea][] -> Map<bigint, ServiceArea>
 * - key == "facilities" 且值为数组 -> Set
 * - key == "uid" 或以 "Uid" 结尾 -> 小写 hex string -> bigint（非法即 assert 抛错）
 * - 其余原样；key 匹配但值形状不符（非数组/首元素非数组）时原样返回（宽松，
 *   非法数据由此进入类型谎言，P5 视为无效输入）。
 */
export declare function readGraphData<T extends MapKind>(
  input: string | FileSource,
  map: T,
): GraphDataView;

/** readGraphData(fromZip(zipPath), map) 的便捷函数。 @stateful（同步 IO，非 async） */
export declare function readGraphDataFromZip<T extends MapKind>(
  zipPath: string,
  map: T,
): GraphDataView;

/**
 * 从目录或 FileSource 读取 <map>-roundabouts.json。
 * @stateful（IO + 日志）@throws io-error/missing-zip-entry/invalid-json/assertion-failed
 * 行为：
 * 1) readUtf8("<map>-roundabouts.json") + JSON.parse(reviver)；
 * 2) 日志：reading...、prefab token 数、description 数；
 * 3) 构建 descsIndex：遍历 descs[i].paths 的每个 entrance uid -> i
 *    （后出现的 desc 覆盖先出现的同 entrance）。
 * reviver 规则：
 * - key == "prefabTokens" 且值为数组 -> Set
 * - key == "paths" 且值为 ["<hex>", ["<hex>", RoundaboutExit][]][] ->
 *   Map<bigint, Map<bigint, RoundaboutExit>>
 * - key == "cycleNodeUids" 且值为数组 -> bigint[]（非数组 assert 抛错；
 *   非法 hex -> assertion-failed）
 * - 其余原样。
 */
export declare function readRoundaboutsData<T extends MapKind>(
  input: string | FileSource,
  map: T,
): RoundaboutDataView;

/** readRoundaboutsData(fromZip(zipPath), map) 的便捷函数。 @stateful */
export declare function readRoundaboutsDataFromZip<T extends MapKind>(
  zipPath: string,
  map: T,
): RoundaboutDataView;

// ============================================================================
// 10. parser JSON 地图数据读取器（io/mapped-data.ts）
//     本域最复杂契约：25 个 key 的输入映射、focus 过滤、引用裁剪、
//     forceSecret override、bigint 转换、错误/退出码。
//     MapData 条目 schema 权威在 REQ-PARSER OUT-001/002 与 REQ-MAP §3.5
//     （Go: internal/mapdata 域类型）；本文件声明 key 清单/映射形状/读取语义
//     （Go 侧字段类型表见 INTERFACE-MAP-LIBS §4.3）。
//     @req REQ-GEN-008..013 @req REQ-GEN-102 @req REQ-MAP-022/023
//     @req REQ-CLEANUP-P1-001/005 @req REQ-CLEANUP-MAP-007
//     @req REQ-LIB-052..065（正式需求；焦点/裁剪/override/形状/顺序/错误）
// ============================================================================

/** parser/generator 的 25 个数据 key（与 REQ-GEN-008、REQ-PARSER OUT-001/002 一致）。 */
export type MapDataKey =
  | 'achievements'
  | 'cities'
  | 'companies'
  | 'companyDefs'
  | 'countries'
  | 'cutscenes'
  | 'dividers'
  | 'elevation'
  | 'ferries'
  | 'mapAreas'
  | 'mileageTargets'
  | 'modelDescriptions'
  | 'cargoes'
  | 'models'
  | 'nodes'
  | 'pois'
  | 'prefabDescriptions'
  | 'prefabs'
  | 'roadLooks'
  | 'roads'
  | 'routes'
  | 'trajectories'
  | 'triggers'
  | 'signDescriptions'
  | 'signs';

/** key 的映射类型：uid 类 -> bigint 键；token 类 -> string 键；array 保持数组。 */
export type MapDataKeyKind = 'uid' | 'token' | 'array';

/**
 * key -> 映射类型权威表（Go: const 表 + 生成 struct 字段）。
 * @json 文件名为 "<map>-<key>.json"（UTF-8 JSON 数组）。
 */
export declare const MAP_DATA_KEY_KINDS: Readonly<
  Record<MapDataKey, MapDataKeyKind>
>;

/**
 * 每 key 的元素类型记录。元素 schema 由 map 域提供
 * （REQ-MAP §3.5 + REQ-PARSER OUT-001..027；Go: internal/mapdata）；默认 unknown 表示本层不复制 schema。
 */
export interface MapDataItemTypes {
  readonly achievements: unknown;
  readonly cities: unknown;
  readonly companies: unknown;
  readonly companyDefs: unknown;
  readonly countries: unknown;
  readonly cutscenes: unknown;
  readonly dividers: unknown;
  readonly elevation: unknown;
  readonly ferries: unknown;
  readonly mapAreas: unknown;
  readonly mileageTargets: unknown;
  readonly modelDescriptions: unknown;
  readonly cargoes: unknown;
  readonly models: unknown;
  readonly nodes: unknown;
  readonly pois: unknown;
  readonly prefabDescriptions: unknown;
  readonly prefabs: unknown;
  readonly roadLooks: unknown;
  readonly roads: unknown;
  readonly routes: unknown;
  readonly trajectories: unknown;
  readonly triggers: unknown;
  readonly signDescriptions: unknown;
  readonly signs: unknown;
}

/** 某 key 在 MappedData 中的键类型（Go: map key 类型）。 */
export type MapDataMapKey<K extends MapDataKey> =
  K extends
    | 'achievements'
    | 'cities'
    | 'companyDefs'
    | 'countries'
    | 'ferries'
    | 'mileageTargets'
    | 'modelDescriptions'
    | 'cargoes'
    | 'prefabDescriptions'
    | 'roadLooks'
    | 'routes'
    | 'signDescriptions'
    ? string
    : bigint;

/**
 * 解析后的 mapData 形态：除 pois/elevation 为数组外，其余为只读 Map。
 * @json 键顺序 = 输入数组顺序（JSON 数组顺序）；重复 key 后者覆盖前者。
 * @go struct：MapKind + 每字段 map[<MapKey>]<Item>（pois []Poi、elevation [][3]float64）。
 */
export type MappedData<
  Items extends MapDataItemTypes = MapDataItemTypes,
> = {
  readonly map: MapKind;
} & {
  readonly [K in Exclude<MapDataKey, 'pois' | 'elevation'>]: ReadonlyMap<
    MapDataMapKey<K>,
    Items[K]
  >;
} & {
  readonly pois: readonly (Items['pois'])[];
  readonly elevation: readonly (Items['elevation'])[];
};

/** 只取请求的 key 的 MappedData 子集（Go: 具体 struct，避免动态字段）。 */
export type MappedDataForKeys<
  K extends readonly MapDataKey[],
  Items extends MapDataItemTypes = MapDataItemTypes,
> = Pick<MappedData<Items>, 'map' | K[number]>;

/** 读取请求的 key 集（@go []MapDataKey）。 */
export type MapDataKeys = MapDataKey[];

/** focus 选项：按城市或显式坐标 + 半径（game unit；术语链见 ADR-017）。 @req REQ-GEN-010 */
export type FocusOptions =
  | Readonly<{
      /** 按城市：name 大小写不敏感精确匹配优先，否则 token 前缀匹配。 */
      type: 'city';
      city: string;
      radiusMeters: GameMeters;
    }>
  | Readonly<{
      /** 显式游戏平面坐标 [x,y]。 @coords ats/ets2 */
      type: 'coords';
      coords: readonly [number, number];
      radiusMeters: GameMeters;
    }>;

/**
 * readMapData 选项。
 * @go ReadMapDataOptions[K] 或具体 struct。
 */
export interface ReadMapDataOptions<K extends MapDataKey = MapDataKey> {
  /** 请求的 key（非空；重复自动去重，顺序=处理顺序）。 @throws precondition-failed（空） */
  readonly mapDataKeys: readonly K[];
  /**
   * true=返回 hidden 的 roads/prefabs（仅当请求含 roads/prefabs 时有意义）。
   * 公司 prefab 即使 hidden 也始终返回（无关此开关）。
   */
  readonly includeHiddenRoadsAndPrefabs?: boolean;
  /** focus 过滤；缺省=全量。 */
  readonly focus?: FocusOptions;
  /** forceSecret override JSON 文件路径（见 MappedDataOverride）。 */
  readonly dataOverridesJsonPath?: string;
}

/**
 * forceSecret override 文件条目（JSON 数组元素）。
 * @json roadAndPrefabUids 为小写 hex 字符串数组，读取时经 bigintReviver 转 bigint[]。
 * @req REQ-GEN-012
 */
export interface ForceSecretOverride {
  readonly type: 'forceSecret';
  readonly comment: string;
  readonly roadAndPrefabUids: readonly NodeUid[];
}

/** override 联合（当前仅 forceSecret；未知 type -> UnreachableError）。 */
export type MappedDataOverride = ForceSecretOverride;

/**
 * 读取 parser JSON 地图数据（目录或 FileSource）。
 * @stateful（同步 IO + 日志；原实现错误时终止进程）
 * @throws precondition-failed（mapDataKeys 为空）
 * @throws io-error（目录/文件读失败）
 * @throws invalid-json（JSON 语法错）
 * @throws assertion-failed（非法 hex uid、非数组 *Uids）
 * @throws unsupported-key（未知 key/override type/focus type/poi 类型）
 * @legacyProcessExit（原实现）：
 *   - 缺少请求 key 的 JSON 文件 -> logger.error 后 process.exit(1)
 *     （消息：missing JSON files in <describe> + 缺失文件列表 + 重新导出提示）
 *   - focus city 不存在 -> logger.error("unknown focus city", city) 后 process.exit(2)
 *   Go 版改为返回 LibError（code=missing-file/unknown-focus-city），由 CLI 映射退出码。
 * 读取语义（完整规格见 INTERFACE-MAP-LIBS §5.2）：
 * 1) cities、companies 两个文件总是被读取（与 mapDataKeys 无关）；
 * 2) focus 解析后按 key 过滤（半径/补 padding 见 INTERFACE-MAP-LIBS §5.4 表）；
 * 3) 读完后按引用集合裁剪 nodes，并裁剪与 prefabs 不一致的 companies；
 * 4) 每个请求 key 输出条目数日志。
 */
export declare function readMapData<
  T extends MapKind,
  K extends MapDataKey,
  Items extends MapDataItemTypes = MapDataItemTypes,
>(
  input: string | FileSource,
  map: T,
  options: ReadMapDataOptions<K>,
): MappedDataForKeys<readonly K[], Items>;

/** readMapData(fromZip(zipPath), map, options) 的便捷函数。 @stateful */
export declare function readMapDataFromZip<
  T extends MapKind,
  K extends MapDataKey,
  Items extends MapDataItemTypes = MapDataItemTypes,
>(
  zipPath: string,
  map: T,
  options: ReadMapDataOptions<K>,
): MappedDataForKeys<readonly K[], Items>;

// ============================================================================
// 11. 序列化/写文件（io/write.ts）
//    确定性契约：同输入同输出；覆盖写（幂等）；非原子（失败可能留下部分文件）。
//    @req REQ-GEN-014/015/103 @req REQ-PARSER-OUT-003 @req REQ-MAP-003/016
//    @req REQ-LIB-066..073（4 种写出/舍入/确定性/编码）
// ============================================================================

/** GeoJSON 中立形状（写文件只需可 JSON 序列化；领域 schema 见 map.ts §4）。 */
export interface GeoJsonFeatureCollection {
  readonly type: 'FeatureCollection';
  readonly features: readonly unknown[];
}

/**
 * JSON.stringify(array, null, 2) 覆盖写（2 空格缩进，无尾随换行）。
 * @stateful @mutates（文件系统）@throws io-error
 * 注意：不传 replacer，故 Set/Map 会被序列化为 {}（契约：仅传数组）。
 * @json bigint -> 小写 hex（依赖 §0.3 全局副作用已安装）。
 */
export declare function writeArrayFile(
  array: readonly unknown[],
  outputFile: string,
): void;

/**
 * graph 文件序列化：JSON.stringify(graph, graphSerializer, 2)。
 * @stateful @mutates @throws io-error
 * replacer（任意深度，key 匹配即生效）：
 * - key == "distance" 且值为 number -> Number(value.toFixed(2))（ECMA-262
 *   Number.prototype.toFixed 语义；黄金向量见本节末尾 Q-LIBS-08 表与
 *   INTERFACE-MAP-LIBS §6.3；Go 不得直接 strconv.FormatFloat，ADR-008）
 * - Set -> [...values]（插入序）
 * - Map -> [...entries]（插入序；bigint 键经 §0.3 -> hex string）
 * - 其余原样
 * @json 顶层键固定 graph/serviceAreas；无尾随换行。
 */
export declare function writeGraphFile(
  graph: GraphDataView,
  outputFile: string,
): void;

/**
 * Q-LIBS-08 / REQ-LIB-071：writeGraphFile 的 distance 舍入黄金向量。
 * 契约 = ECMA-262 Number.prototype.toFixed(2) 后再 Number()（ADR-008：Go 必须
 * 实现 ECMA 语义，不得直接用 strconv.FormatFloat——0.125 向量是分歧点）。
 * 输入值 -> toFixed(2) 字符串 -> 最终 JSON 数值：
 *   1.23456          -> "1.23"          -> 1.23
 *   1.005            -> "1.00"          -> 1
 *   1.015            -> "1.01"          -> 1.01
 *   2.675            -> "2.67"          -> 2.67
 *   12.5             -> "12.50"         -> 12.5
 *   0.125            -> "0.13"          -> 0.13
 *   -1.005           -> "-1.00"         -> -1
 *   -0.125           -> "-0.13"         -> -0.13
 *   1e-7             -> "0.00"          -> 0
 *   123456789.98765  -> "123456789.99"  -> 123456789.99
 * 该向量表由 P3/P4 直接固化为测试；错误消息黄金表见 §1 ERROR_MESSAGES。
 * @notExportedBySource 规范表（无运行时符号）；P3 黄金测试数据来源。
 */
export declare const TO_FIXED_2_GOLDEN: readonly (readonly [
  value: number,
  fixed: string,
  json: number,
])[];

/**
 * roundabouts 文件序列化：JSON.stringify(roundabouts, serializer, 2)。
 * @stateful @mutates @throws io-error
 * serializer：Set -> 数组；Map -> entries；bigint -> hex（§0.3）；distance 不取整。
 * @json 输出 schema：{ prefabTokens: string[], descs: [{cycleNodeUids: hex[], paths: [[entranceHex, [[exitHex, RoundaboutExit]]]]}] }
 */
export declare function writeRoundaboutsFile(
  roundabouts: Readonly<{
    prefabTokens: ReadonlySet<string>;
    descs: readonly RoundaboutDescView[];
  }>,
  outputFile: string,
): void;

/**
 * GeoJSON 逐行流式写（手工格式，非 JSON.stringify(fc)）。
 * @stateful @mutates @throws io-error
 * @json 精确字节格式（UTF-8；行分隔符 = LF = 0x0A；每行含 LF 结尾，文件以
 *       "}" + LF 结束）：
 *   第 1 行 "{"
 *   第 2 行 双引号 type 冒号 空格 双引号 FeatureCollection 双引号 逗号
 *   第 3 行 双引号 features 双引号 冒号 左方括号
 *   随后每个 feature 一行 JSON.stringify(feature)（除最后一个外行尾加 ","）
 *   最后两行依次为 "]" 与 "}"（各带 LF）
 *   features 为空时第 3 行后直接 "]"
 * 已存在文件被覆盖（非追加）；不做几何/属性校验。
 * @req REQ-GEN-014 @req REQ-MAP-003 @req REQ-LIB-069/073
 */
export declare function writeGeojsonFile(
  path: string,
  data: GeoJsonFeatureCollection,
): void;

// ============================================================================
// 12. 模块公共面（io/index.ts；无自身逻辑）
//     对外 re-export（运行时）：
//       fromDir, fromZip, readGraphData, readGraphDataFromZip,
//       readMapData, readMapDataFromZip, readRoundaboutsData,
//       readRoundaboutsDataFromZip, writeArrayFile, writeGeojsonFile,
//       writeGraphFile, writeRoundaboutsFile
//     类型 re-export：FileSource, FocusOptions, MapDataKeys, MappedData,
//       MappedDataForKeys（运行时无类型符号）。
//     副作用：import 该模块会先装载 write.ts，从而安装 §0.3 的全局 BigInt
//     序列化补丁（import 顺序敏感）；Go 版无此副作用（显式 codec）。
//     @req REQ-GEN-008/009/014/015 @req REQ-PARSER-OUT-003 @req REQ-LIB-074
// ============================================================================

// ============================================================================
// 13. 模块 → Go 包映射（P4 机械翻译骨架；逐条对照见 INTERFACE-MAP-LIBS §4）
//     base/*（无依赖）:
//       libs/base/geom.ts     -> internal/base/geom        (纯函数)
//       libs/base/array.ts    -> internal/base/slice
//       libs/base/map.ts      -> internal/base/maps
//       libs/base/assert.ts   -> internal/base/assert
//       libs/base/precon.ts   -> internal/base/precon
//       libs/base/equals.ts   -> internal/base/sets
//       libs/base/throttle.ts -> internal/base/timing
//       libs/base/delay.ts    -> internal/base/timing
//       libs/base/debounce.ts -> internal/base/timing
//       libs/base/text.ts     -> internal/base/text
//     io/*（仅依赖 base；ADR-008：不依赖 mapdomain）:
//       libs/io/file-source.ts -> internal/io/source
//       libs/io/write.ts       -> internal/io/write
//       libs/io/logger.ts      -> internal/io/logging
//       libs/io/index.ts       -> (无包；聚合)
//     地图数据读取器（schema 权威 REQ-MAP/REQ-GEN；Go 包 internal/mapdata）:
//       libs/io/graph-data.ts       -> internal/mapdata (ReadGraphData)
//       libs/io/roundabouts-data.ts -> internal/mapdata (ReadRoundaboutsData)
//       libs/io/mapped-data.ts      -> internal/mapdata (ReadMapData)
//     @req REQ-LIB-075/078
//    @req REQ-LIB-077（性能基线）@req REQ-LIB-079（REQ↔接口↔测试追踪不变量）
//     注意：base <- mapdata；io(source/write/logging) <- base；mapdomain <- base。
//     base/io 包不 import mapdomain（ADR-008），本文件因此无外部 import。
// ============================================================================
