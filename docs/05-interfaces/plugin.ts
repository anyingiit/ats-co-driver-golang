/**
 * plugin.ts — ATS Co-Driver SCS 游戏插件域接口定义（P2，语言中立）
 *
 * 目标：把 REQ-PLUG（54 条功能 REQ + 8 条 CLEANUP/BUG 候选）抽象成可被
 *       “机械翻译”为 Go interface 的 TypeScript 声明；P4 的 Go 包应能逐符号对照本文件。
 *
 * 本文件只使用语言中立类型：number / string / boolean / 结构体 / 只读数组 / 联合类型 /
 * 回调类型 / Uint8Array（字节数组）。不使用 Node、DOM、浏览器、NodeJS 类型，不使用
 * 运行时 API（无 Buffer/process/setTimeout/console/fs/socket 类）。
 * 本文件不是可执行实现；除末尾的常量/数据表外不含逻辑。
 *
 * 命名与语义约定：
 *   - 每个方法在 JSDoc 中标注（缺一不可）：
 *       @thread    允许/必须运行的线程
 *       @units      数值单位（无单位者写 “无单位”）
 *       @ownership 参数/返回值的所有权：borrowed = 只读借用；copied = 调用方获得副本；
 *                  owned = 所有权转移；immutable = 不可变值
 *       @contract  类型无法表达但必须遵守的行为（错误/降级/顺序/上限）
 *   - 返回 null 表示“不可用/失败”，具体失败原因通过伴随的 *Outcome/*Result 结构表达；
 *     不用异常做控制流（Go 对照：返回 (T, error) 或 (T, ok)）。
 *   - 数值单位别名（Metres/Seconds/...）是文档性类型别名；Go 侧应定义为命名类型
 *     （type Metres float64 等）以便机械对照，见 §13。
 *
 * 依据：REQ-PLUG.md（需求）、TRACEABILITY-PLUG.md（REQ↔测试）、WP9（覆盖率）、
 *       codriver.cpp（只读原实现，行号见 REQ 依据列）。
 * 维护：接口变更必须同步 INTERFACE-MAP-PLUG.md 与 REQ-PLUG.md；禁止只改一方。
 */

/* ==========================================================================
 * 0. 基础类型别名与全局约定
 * ========================================================================== */

/* ==========================================================================
 * 0a. 线协议权威（IF-IDX-08）：HTTP/WS wire 类型统一来自 ./protocol
 *     本文件只保留插件 SDK/行为类型；原始 socket HTTP 类型使用 PluginHttp* 命名族。
 * ========================================================================== */

import { PLUGIN_PROTOCOL_LIMITS } from './protocol';
import type {
  HttpHeader,
  Metres,
  PluginHttpRequest,
  PluginHttpRequestHeaderBlock,
  PluginHttpResponse,
  Seconds,
} from './protocol';

export type {
  HttpHeader,
  Metres,
  PluginHttpRequest,
  PluginHttpRequestHeaderBlock,
  PluginHttpResponse,
  Seconds,
};
export { HTTP_STATUS } from './protocol';

/**
 * 紧凑 JSON 文本（UTF-8，无多余空白）。@units 无单位；Go: string
 * @req REQ-PLUG-022
 */
export type JsonText = string;

/**
 * 字节序列（网络/文件/加密）。Go: []byte。@ownership 由各方法标注
 * @req REQ-PLUG-022
 */
export type Bytes = Uint8Array;

/** 单调时钟毫秒。原点未定义（POSIX CLOCK_MONOTONIC / Windows GetTickCount64），仅可做差。
 * @req REQ-PLUG-050
 *  @units ms（单调）；**不是**游戏时间、不是 UTC。Go: int64 */
export type MonotonicMillis = number;

/**
 * 本地墙钟时间（仅用于插件日志时间戳前缀）。Go: time.Time（本地时区）。
 * @req REQ-PLUG-050
 */
export interface WallClockTime {
  readonly hour: number;        // 0..23，本地时区
  readonly minute: number;      // 0..59
  readonly second: number;      // 0..59
  readonly millisecond: number; // 0..999
}

// ---- 物理/游戏单位别名（全部为 number 的文档性别名；Go 侧建议命名类型） ----
/**
 * @req REQ-PLUG-022
 * @units 数值单位别名（与 protocol/libs 单位一致）
 */
export type MetresPerSecond = number;      // m/s
/**
 * @req REQ-PLUG-022
 * @units 数值单位别名（与 protocol/libs 单位一致）
 */
export type GameMinutes = number;          // 游戏内分钟（自首个游戏日 00:00 起）
/**
 * @req REQ-PLUG-022
 */
export type Kilometres = number;           // 公里
/**
 * @req REQ-PLUG-022
 */
export type Litres = number;               // 升
/**
 * @req REQ-PLUG-022
 */
export type LitresPerKilometre = number;   // 升/公里
/**
 * @req REQ-PLUG-022
 * @units 数值单位别名（与 protocol/libs 单位一致）
 */
export type DegreesCelsius = number;       // 摄氏度
/**
 * @req REQ-PLUG-022
 */
export type Volts = number;                // 伏特
/**
 * @req REQ-PLUG-022
 * @units 数值单位别名（与 protocol/libs 单位一致）
 */
export type Ratio = number;                // 比例 0..1
/**
 * @req REQ-PLUG-022
 * @units 数值单位别名（与 protocol/libs 单位一致）
 */
export type SignedRatio = number;          // 比例 -1..1
/**
 * @req REQ-PLUG-022
 */
export type EulerNormalised = number;      // 0..1 表示 0..360°（SDK euler 约定）
/**
 * @req REQ-PLUG-022
 */
export type PortNumber = number;           // 1..65535
/**
 * @req REQ-PLUG-022
 */
export type OsErrorCode = number;          // 平台错误码（POSIX errno / Windows WSA 码）
/**
 * @req REQ-PLUG-039
 */
export type JsonByteOffset = number;       // JSON/字节计数（Content-Length 等）

/**
 * SDK 透传 context（原实现传 &g_ch[i]）。语言中立：不透明。Go: uintptr 或 any（实现自定）。
 * @req REQ-PLUG-001
 */
export type ScsContext = unknown;

/**
 * 允许出现的操作系统。P1 仅 macOS 可执行；Windows/Linux 见 REQ-PLUG-062/063。
 * @req REQ-PLUG-061
 * @req REQ-PLUG-062
 */
export type OperatingSystem = 'windows' | 'macos' | 'linux';

/**
 * 平台差异的行为参数（REQ-PLUG-051/062/063；由平台适配层提供，不允许插件逻辑内散落 ifdef）。
 * @req REQ-PLUG-061
 * @req REQ-PLUG-062
 * @req REQ-PLUG-063
 */
export interface PlatformTraits {
  readonly os: OperatingSystem;
  /** 路径分隔符：POSIX '/'；Windows '\'。@units 无单位 */
  readonly pathSeparator: string;
  /** 用户数据根路径缓冲上限：POSIX 2048；Windows MAX_PATH=260。@units bytes */
  readonly rootPathCapacityBytes: number;
  /** accepted socket 是否支持 SO_NOSIGPIPE（macOS/BSD true；Windows/Linux 构建为 false）。 */
  readonly soNoSigPipeSupported: boolean;
  /** 监听 socket 是否支持 SO_RCVTIMEO（POSIX true；Windows false）。 */
  readonly listenerReceiveTimeoutSupported: boolean;
  /** 日志是否用 GetLocalTime（Windows）还是 clock_gettime+localtime_r（POSIX）。 */
  readonly wallClockSource: 'get-local-time' | 'clock-realtime-localtime';
}

/* ==========================================================================
 * 1. SCS SDK ABI（Telemetry 1.00/1.01 + Input 1.00）
 *    所有回调均由游戏引擎/主线程调用；插件不得阻塞回调线程。
 * ========================================================================== */

/**
 * Telemetry API 版本：SCS_MAKE_VERSION(1,0)=0x00010000、SCS_MAKE_VERSION(1,1)=0x00010001。
 * @req REQ-PLUG-001
 */
export type ScsTelemetryApiVersion = 0x00010000 | 0x00010001;

/**
 * Input API 版本：SCS_MAKE_VERSION(1,0)=0x00010000。
 * @req REQ-PLUG-001
 */
export type ScsInputApiVersion = 0x00010000;

/**
 * SDK 返回码（scssdk.h）。Go: int32 + const 组。
 * @req REQ-PLUG-007
 */
export type ScsResultCode = 0 | -1 | -2 | -3 | -4 | -5 | -6 | -7;

/**
 * SDK 返回码常量表（REQ-PLUG-001/002/004）。
 * @req REQ-PLUG-007
 */
export declare const SCS_RESULT: Readonly<{
  readonly ok: 0;
  readonly unsupported: -1;
  readonly invalidParameter: -2;
  readonly alreadyRegistered: -3;
  readonly notFound: -4;
  readonly unsupportedType: -5;
  readonly notNow: -6;
  readonly genericError: -7;
}>;

/**
 * 无索引标记：SCS_U32_NIL = 0xFFFFFFFF（SDK）。
 * @req REQ-PLUG-021
 */
export declare const SCS_U32_NIL: 0xFFFFFFFF;

/**
 * 游戏日志消息类型（scssdk.h）。
 * @req REQ-PLUG-006
 */
export type ScsLogType = 0 | 1 | 2;

/**
 * 游戏日志回调（scssdk.h scs_log_t）。@thread 游戏主线程（由 SDK 选择）
 * @req REQ-PLUG-006
 */
export type ScsLogFn = (type: ScsLogType, message: string) => void;

/**
 * scs_value_t 的类型标签（scssdk_value.h，REQ-PLUG-022 的输入侧）。
 * @req REQ-PLUG-022
 */
export type ScsValueType = 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13;

/**
 * @req REQ-PLUG-022
 */
export declare const SCS_VALUE_TYPE: Readonly<{
  readonly invalid: 0;
  readonly bool: 1;
  readonly s32: 2;
  readonly u32: 3;
  readonly u64: 4;
  readonly float: 5;
  readonly double: 6;
  readonly fvector: 7;
  readonly dvector: 8;
  readonly euler: 9;
  readonly fplacement: 10;
  readonly dplacement: 11;
  readonly string: 12;
  readonly s64: 13;
}>;

/**
 * @req REQ-PLUG-022
 */
export interface ScsBoolValue { readonly type: 1; /** @units 无单位 */ readonly value: boolean; }
/**
 * @req REQ-PLUG-022
 */
export interface ScsS32Value { readonly type: 2; /** @units 由 channel 决定 */ readonly value: number; }
/**
 * @req REQ-PLUG-022
 */
export interface ScsU32Value { readonly type: 3; /** @units 由 channel 决定 */ readonly value: number; }
/**
 * @req REQ-PLUG-022
 */
export interface ScsU64Value { readonly type: 4; /** @units 由 channel 决定 */ readonly value: number; }
/**
 * @req REQ-PLUG-022
 */
export interface ScsFloatValue { readonly type: 5; /** @units 由 channel 决定 */ readonly value: number; }
/**
 * @req REQ-PLUG-022
 */
export interface ScsDoubleValue { readonly type: 6; /** @units 由 channel 决定 */ readonly value: number; }
/**
 * @req REQ-PLUG-022
 */
export interface ScsFVectorValue {
  readonly type: 7;
  /** @units 由 channel 决定（vec 分量同单位） */
  readonly value: { readonly x: number; readonly y: number; readonly z: number };
}
/**
 * @req REQ-PLUG-022
 */
export interface ScsDVectorValue {
  readonly type: 8;
  readonly value: { readonly x: number; readonly y: number; readonly z: number };
}
/**
 * @req REQ-PLUG-022
 */
export interface ScsEulerValue {
  readonly type: 9;
  /** @units 归一化 0..1（0..360°） */
  readonly value: { readonly heading: EulerNormalised; readonly pitch: EulerNormalised; readonly roll: EulerNormalised };
}
/**
 * @req REQ-PLUG-022
 */
export interface ScsFPlacementValue {
  readonly type: 10;
  readonly value: {
    readonly position: { readonly x: number; readonly y: number; readonly z: number };
    readonly orientation: { readonly heading: EulerNormalised; readonly pitch: EulerNormalised; readonly roll: EulerNormalised };
  };
}
/**
 * @req REQ-PLUG-022
 */
export interface ScsDPlacementValue {
  readonly type: 11;
  readonly value: {
    readonly position: { readonly x: number; readonly y: number; readonly z: number };
    readonly orientation: { readonly heading: EulerNormalised; readonly pitch: EulerNormalised; readonly roll: EulerNormalised };
  };
}
/**
 * @req REQ-PLUG-022
 */
export interface ScsStringValue { readonly type: 12; readonly value: string; } // UTF-8
/**
 * @req REQ-PLUG-022
 */
export interface ScsS64Value { readonly type: 13; readonly value: number; }
/**
 * @req REQ-PLUG-022
 */
export interface ScsInvalidValue { readonly type: 0; } // 未知/无效类型；JSON 序列化为 null

/**
 * SDK 值联合（REQ-PLUG-021/022）。@ownership 值对象按 callsite 标注（通常 copied）。
 * @req REQ-PLUG-022
 */
export type ScsValue =
  | ScsInvalidValue
  | ScsBoolValue
  | ScsS32Value
  | ScsU32Value
  | ScsU64Value
  | ScsFloatValue
  | ScsDoubleValue
  | ScsFVectorValue
  | ScsDVectorValue
  | ScsEulerValue
  | ScsFPlacementValue
  | ScsDPlacementValue
  | ScsStringValue
  | ScsS64Value;

/** 具名属性（configuration/gameplay 的 attribute 数组元素；数组以 name===null 终止由 SDK 保证，
 * @req REQ-PLUG-021
 * @req REQ-PLUG-025
 *  本接口层已去掉终止项）。 */
export interface ScsNamedValue {
  /** 属性名（如 brand_id/fuel.capacity）。@ownership borrowed（SDK 内存，回调期间有效） */
  readonly name: string;
  /** 索引；SCS_U32_NIL 表示非索引属性。 */
  readonly index: number;
  readonly value: ScsValue;
}

/**
 * Telemetry event id（scssdk_telemetry_event.h）。插件只注册 3/4/5/6。
 * @req REQ-PLUG-023
 */
export type ScsTelemetryEventId = 3 | 4 | 5 | 6;

/**
 * @req REQ-PLUG-023
 */
export declare const SCS_TELEMETRY_EVENT: Readonly<{
  readonly paused: 3;
  readonly started: 4;
  readonly configuration: 5;
  readonly gameplay: 6;
}>;

/**
 * configuration 事件载荷（SCS_TELEMETRY_EVENT_configuration）。
 * @req REQ-PLUG-024
 */
export interface ScsConfigurationEvent {
  /** 配置 id，例如 substances/controls/hshifter/truck/trailer/trailer.0/job/bus_job/car_job。 */
  readonly id: string;
  /** 属性列表（已去掉 NULL 终止项）。@ownership borrowed（仅回调期间有效，需在回调内复制/渲染） */
  readonly attributes: readonly ScsNamedValue[];
}

/**
 * gameplay 事件载荷（SCS_TELEMETRY_EVENT_gameplay）。
 * @req REQ-PLUG-026
 */
export interface ScsGameplayEvent {
  /** 事件 id，例如 job.delivered/player.fined/player.tollgate.paid。 */
  readonly id: string;
  /** @ownership borrowed（仅回调期间有效） */
  readonly attributes: readonly ScsNamedValue[];
}

/** 事件回调（paused/started 的 info 为 null；configuration/gameplay 为对应结构）。
 * @req REQ-PLUG-023
 *  @thread 游戏主线程（SDK 契约）；实现必须快速返回，不得阻塞/长耗时。 */
export type ScsTelemetryEventCallback = (
  event: ScsTelemetryEventId,
  info: ScsConfigurationEvent | ScsGameplayEvent | null,
  context: ScsContext,
) => void;

/** channel 回调。value===null 表示“当前不可用”（注册了 FLAG_no_value 时才会收到）。
 *  @thread 游戏主线程；实现必须快速返回。
 * @req REQ-PLUG-021
 *  @ownership value 指向 SDK 临时内存，仅回调期间有效（必须复制）。 */
export type ScsChannelCallback = (
  name: string,
  index: number,
  value: ScsValue | null,
  context: ScsContext,
) => void;

/**
 * channel 注册 flags（scssdk_telemetry_channel.h）。插件固定使用 noValue(2)。
 * @req REQ-PLUG-021
 */
export type ScsChannelFlags = 0 | 1 | 2;

/**
 * @req REQ-PLUG-021
 */
export declare const SCS_TELEMETRY_CHANNEL_FLAGS: Readonly<{
  readonly none: 0;
  readonly eachFrame: 1;
  readonly noValue: 2;
}>;

/**
 * 输入设备类型（scssdk_input_device.h）。插件固定 semantical(2)。
 * @req REQ-PLUG-040
 */
export type ScsInputDeviceType = 0 | 1 | 2;

/**
 * @req REQ-PLUG-040
 */
export declare const SCS_INPUT_DEVICE_TYPE: Readonly<{
  readonly invalid: 0;
  readonly generic: 1;
  readonly semantical: 2;
}>;

/**
 * 输入事件回调 flags（scssdk_input_event.h 位掩码）。
 * @req REQ-PLUG-035
 */
export type ScsInputEventFlags = number;
/**
 * @req REQ-PLUG-035
 */
export declare const SCS_INPUT_EVENT_CALLBACK_FLAG: Readonly<{
  readonly firstInFrame: 1;
  readonly firstAfterActivation: 2;
}>;

/**
 * 单个输入描述（scssdk_input_device.h scs_input_device_input_t）。
 * @req REQ-PLUG-035
 */
export interface ScsInputDeviceInput {
  /** 配置文件名；只允许 [a-z0-9_]。 */
  readonly name: string;
  /** 显示名；只允许 [A-Za-z0-9_. ]（不得含 '-'，否则游戏禁用按钮）。 */
  readonly displayName: string;
  /** 插件只用 bool(1)。 */
  readonly valueType: 1 | 5;
}

/**
 * 输入事件（scssdk_input_event.h scs_input_event_t）。
 * @req REQ-PLUG-035
 */
export interface ScsInputEvent {
  /** 0-based mix 下标（= INPUT_MIXES 顺序）。 */
  readonly inputIndex: number;
  readonly valueBool: boolean;
}

/** 输入事件回调（scssdk_input_event.h scs_input_event_callback_t）。
 *  @thread 游戏主线程；每帧反复调用直到返回 notFound；不得返回其它错误码（会断开设备）。
 * @req REQ-PLUG-035
 *  @contract flags 位掩码：firstInFrame(1)、firstAfterActivation(2)。 */
export type ScsInputEventCallback = (
  event: ScsInputEvent,
  flags: ScsInputEventFlags,
  context: ScsContext,
) => ScsResultCode;

/**
 * 输入设备描述（注册给 SDK；REQ-PLUG-040）。
 * @req REQ-PLUG-040
 */
export interface ScsInputDeviceDescriptor {
  /** 固定 'ats_codriver'（[a-z0-9_]）。 */
  readonly name: string;
  /** 固定 'ATS Co Driver'（无 '-'）。 */
  readonly displayName: string;
  readonly type: ScsInputDeviceType;
  readonly inputCount: number;
  /** 53 项，顺序 = INPUT_MIXES。@ownership borrowed（注册调用期间由 SDK 读取） */
  readonly inputs: readonly ScsInputDeviceInput[];
  readonly callbackContext: ScsContext;
  /** 游戏主线程轮询回调。 */
  readonly inputEventCallback: ScsInputEventCallback;
}

/**
 * SDK 注册输入设备函数（scs_input_register_device_t）。@thread init 调用线程
 * @req REQ-PLUG-040
 * @req REQ-PLUG-043
 */
export type ScsRegisterDeviceFn = (device: ScsInputDeviceDescriptor) => ScsResultCode;

/**
 * 通用 init 参数（scssdk.h scs_sdk_init_params_v100_t）。
 * @req REQ-PLUG-006
 */
export interface ScsCommonInitParams {
  readonly gameName: string;
  readonly gameId: string;
  readonly gameVersion: number; // SCS_MAKE_VERSION(major, minor)
}

/**
 * Telemetry host：SDK 提供给插件的注册/日志函数（scs_telemetry_init_params_v100_t）。
 * @req REQ-PLUG-002
 * @req REQ-PLUG-003
 */
export interface ScsTelemetryHost {
  /** 游戏日志（REQ-PLUG-002 ready 消息 / CLEANUP-01）。@thread 任意 */
  readonly log: ScsLogFn;
  /**
   * @thread SDK 初始化/回调线程
   * @units 无单位
   * @ownership 参数借用（回调/context 由实现保存）
   * @contract 返回值为 SDK 结果码；event 只注册 3/4/5/6（REQ-PLUG-002）
   * @stateful
   * @req REQ-PLUG-002
   * @req REQ-PLUG-003
   */
  registerForEvent(event: ScsTelemetryEventId, callback: ScsTelemetryEventCallback, context: ScsContext): ScsResultCode;
  /**
   * @thread SDK 线程
   * @units 无单位
   * @ownership 无
   * @contract 返回 SDK 结果码；未注册时按 SDK 语义返回
   * @stateful
   * @req REQ-PLUG-002
   * @req REQ-PLUG-003
   */
  unregisterFromEvent(event: ScsTelemetryEventId): ScsResultCode;
  /**
   * @thread SDK 初始化线程
   * @units 无单位
   * @ownership callback/context 借用（实现保存）
   * @contract index 固定 SCS_U32_NIL；flags 固定 2(noValue)；返回结果码（失败仅记录，不阻断 init）
   * @stateful
   * @req REQ-PLUG-002
   * @req REQ-PLUG-003
   */
  registerForChannel(
    name: string,
    index: number,
    type: ScsValueType,
    flags: ScsChannelFlags,
    callback: ScsChannelCallback,
    context: ScsContext,
  ): ScsResultCode;
  /**
   * @thread SDK 线程
   * @units 无单位
   * @ownership 无
   * @contract 返回 SDK 结果码
   * @stateful
   * @req REQ-PLUG-002
   * @req REQ-PLUG-003
   */
  unregisterFromChannel(name: string, index: number, type: ScsValueType): ScsResultCode;
}

/**
 * Input host：SDK 提供的设备注册函数（scs_input_init_params_v100_t）。
 * @req REQ-PLUG-004
 */
export interface ScsInputHost {
  registerDevice: ScsRegisterDeviceFn;
}

/** 插件对 SDK 的 4 个导出入口（REQ-PLUG-001/002/003/004/005）。
 *  Go 侧对照：4 个 cgo 导出函数（或 C shim）分别调用该接口实现。
 * @req REQ-PLUG-001
 */
export interface ScsPlugin {
  /**
   * scs_telemetry_init 语义（REQ-PLUG-002）。
   * @thread SDK/游戏初始化线程（单线程）
   * @units 无单位
   * @ownership params/host 借用；实现可保存 host 引用（生命周期到 shutdown）
   * @contract 版本非 1.00/1.01 → 返回 SCS_RESULT.unsupported 且无副作用；
   *           成功返回 ok；server 启动失败不改变返回值（降级，见 PluginDegradation）。
   * @stateful
   * @req REQ-PLUG-001
   */
  telemetryInit(version: ScsTelemetryApiVersion, params: ScsCommonInitParams, host: ScsTelemetryHost): ScsResultCode;

  /**
   * scs_telemetry_shutdown 语义（REQ-PLUG-003）。
   * @thread SDK/游戏线程（单线程）
   * @units 无单位
   * @ownership 无
   * @contract 幂等；未 init 时安全；必须释放监听端口并排空 worker 线程（POSIX ≤1500ms）。
   * @stateful
   * @req REQ-PLUG-001
   */
  telemetryShutdown(): void;

  /**
   * scs_input_init 语义（REQ-PLUG-004）。
   * @thread SDK/游戏初始化线程（单线程）
   * @units 无单位
   * @ownership params/host 借用
   * @contract 版本非 1.00 → unsupported；registerDevice 失败 → genericError(-7)，无设备事件。
   * @stateful
   * @req REQ-PLUG-001
   */
  inputInit(version: ScsInputApiVersion, params: ScsCommonInitParams, host: ScsInputHost): ScsResultCode;

  /**
   * scs_input_shutdown 语义（REQ-PLUG-004）。
   * @thread SDK/游戏线程（单线程）
   * @units 无单位
   * @ownership 无
   * @contract 只记录日志；设备由 SDK 自动注销；幂等。
   * @stateful
   * @req REQ-PLUG-001
   */
  inputShutdown(): void;

  /**
   * 进程/库卸载语义（REQ-PLUG-005；POSIX destructor 或 Windows DllMain(DLL_PROCESS_DETACH)）。
   * @thread 进程退出/loader 线程（可能已无其它线程运行）
   * @units 无单位
   * @ownership 无
   * @contract 从未 init 时安全；关闭日志文件并写 'unloaded'；不得 kill 进程；可再次调用。
   * @stateful
   * @req REQ-PLUG-001
   */
  processDetach(): void;
}

/**
 * SDK 提供的外部服务（依赖注入端口；Go 侧可用 interface + 生产实现/测试替身）。
 * @req REQ-PLUG-001
 */
export interface ScsSdkPorts {
  readonly telemetryHost: ScsTelemetryHost | null;
  readonly inputHost: ScsInputHost | null;
}

/* ==========================================================================
 * 2. 平台/资源服务端口（把 OS 差异隔离在适配层；REQ-PLUG-050/051/060/062）
 * ========================================================================== */

/**
 * 单调时钟。@thread 任意线程（必须无阻塞）
 * @req REQ-PLUG-050
 */
export interface MonotonicClock {
  /**
   * @units ms（单调，原点未定义；只可做差/比较）
   * @thread 任意线程（必须无阻塞）
   * @ownership 无
   * @contract 只可做差/比较；不可与墙钟混用
   * @stateful
   * @req REQ-PLUG-050
   */
  nowMs(): MonotonicMillis;
}

/**
 * 本地墙钟（日志时间戳）。@thread 任意线程
 * @req REQ-PLUG-050
 */
export interface WallClock {
  /**
   * @units 本地时间分解；Go: time.Now().Local()
   * @thread 任意线程
   * @ownership 无
   * @contract 仅用于日志时间戳前缀
   * @stateful
   * @req REQ-PLUG-050
   */
  localNow(): WallClockTime;
}

/** 睡眠端口（避免直接依赖线程库；POSIX nanosleep 重试 EINTR / Windows Sleep）。
 * @req REQ-PLUG-009
 *  @thread 任意线程；@units ms */
export interface SleeperPort {
  /**
   * @thread 调用方线程
   * @units durationMs 为 ms
   * @ownership 无
   * @contract 至少睡 durationMs；允许被信号打断但需继续睡满（EINTR 重试）；Windows 用 Sleep
   * @stateful
   * @req REQ-PLUG-009
   */
  sleepMs(durationMs: number): void;
}

/** 文件读取器（静态文件服务用；REQ-PLUG-037）。
 *  @ownership 实例归调用方所有，用后必须 close()。
 *  @thread 由调用方决定；读取不保证线程安全（每客户端独占实例）。
 * @req REQ-PLUG-037
 */
export interface FileReaderPort {
  /**
   * 读取至多 maxBytes；返回 null 表示 EOF/错误。@units bytes
   * @thread 所属 worker 线程
   * @ownership 返回新 Bytes（copied）
   * @contract null = EOF/错误；不得阻塞超过 socket 超时
   * @stateful
   * @req REQ-PLUG-037
   */
  read(maxBytes: number): Bytes | null;
  /** 文件大小（字节）；未知返回 null。 */
  readonly sizeBytes: number | null;
  /**
   * @thread 所属 worker 线程
   * @units 无单位
   * @ownership 无
   * @contract 幂等；关闭后 read 返回 null
   * @stateful
   * @req REQ-PLUG-037
   */
  close(): void;
}

/** 日志文件写端口（REQ-PLUG-050；实现必须整行写入并 flush）。
 *  @thread 任意（实现需内部串行化或由调用方保证单线程：当前实现由多线程同时写 FILE*，
 *          依赖 stdio 内部锁；Go 实现应使用带锁 writer）。
 * @req REQ-PLUG-053
 *  @ownership 实例归插件所有，直到 processDetach。 */
export interface LogWritePort {
  /**
   * @units 文本（含换行由实现或调用方约定，见 LoggerContract）；返回 false 表示写失败。
   * @thread 任意（实现必须内部串行化）
   * @ownership line 借用
   * @contract 整行写入并 flush；返回 false = 写失败（调用方静默降级，REQ-PLUG-053）
   * @stateful
   * @req REQ-PLUG-053
   */
  write(line: string): boolean;
  /**
   * @thread 卸载线程
   * @units 无单位
   * @ownership 无
   * @contract 幂等；关闭后 write 返回 false
   * @stateful
   * @req REQ-PLUG-053
   */
  close(): void;
}

/**
 * 文件系统端口（只暴露插件需要的四个操作；REQ-PLUG-051/053/037）。
 * @req REQ-PLUG-051
 */
export interface FileSystemPort {
  /**
   * 递归创建目录（mkdir -p）。已存在返回 true。
   * @thread 任意（仅 init 阶段调用）
   * @units 路径（平台分隔符由 PlatformTraits 决定）
   * @ownership 参数借用；无副作用返回
   * @contract 已存在返回 true；失败返回 false（降级：日志可能不可用）
   * @stateful
   * @req REQ-PLUG-051
   */
  mkdirAll(path: string): boolean;

  /**
   * 以 "w" 打开（截断）日志文件。
   * @thread 仅 common_init（进程首次 init）调用
   * @ownership 返回实例归调用方所有
   * @contract 返回 null 表示不可写 → 之后全部日志 no-op（REQ-PLUG-053）。
   * @units path 为路径（无单位）
   * @stateful
   * @req REQ-PLUG-051
   */
  openLogFileTruncate(path: string): LogWritePort | null;

  /**
   * 以二进制只读打开文件（静态文件服务）。
   * @thread 任意（每请求一个实例）
   * @ownership 返回实例归调用方
   * @contract 返回 null 表示不存在/不可读 → HTTP 404。
   * @units path 为路径（无单位）
   * @stateful
   * @req REQ-PLUG-051
   */
  openReadFile(path: string): FileReaderPort | null;
}

/** 线程/任务创建端口（REQ-PLUG-009）。
 *  @thread 任意
 *  @ownership task 闭包由实现调用一次（分离线程；实现负责生命周期/计数）。
 * @req REQ-PLUG-009
 * @cleanup REQ-PLUG-CLEANUP-02
 */
export interface WorkerSpawnerPort {
  /**
   * 创建 detached worker 并开始执行 task。
   * @thread 任意
   * @units 无单位
   * @ownership task 转移到实现（只调用一次）
   * @contract 返回 false = 资源不足（pthread_create/CreateThread 失败）；实现必须回滚内部计数；
   *           不得阻塞调用方。
   * @stateful
   * @req REQ-PLUG-009
   */
  spawn(task: () => void): boolean;
}

/**
 * 存活 worker 计数（用于 shutdown 排空；REQ-PLUG-009/003）。
 * @req REQ-PLUG-009
 */
export interface WorkerCounterPort {
  /**
   * @thread 任意线程
   * @units 无单位（计数 +1）
   * @ownership 无
   * @contract 原子；不得为负
   * @stateful
   * @req REQ-PLUG-009
   */
  increment(): void;
  /**
   * @thread 任意线程
   * @units 无单位（计数 -1）
   * @ownership 无
   * @contract 原子；线程退出前调用
   * @stateful
   * @req REQ-PLUG-009
   */
  decrement(): void;
  /**
   * @units 个（当前存活线程数）
   * @thread 任意线程
   * @ownership 无
   * @contract 原子读
   * @stateful
   * @req REQ-PLUG-009
   */
  load(): number;
  /**
   * 轮询等待计数归零。
   * @thread 任意（仅 shutdown 调用）
   * @units timeoutMs/pollEveryMs 为 ms；返回是否在期限内归零
   * @contract 必须允许超时返回 false（当前实现 1500ms / 5ms 轮询）。
   * @ownership 无
   * @stateful
   * @req REQ-PLUG-009
   */
  waitForZero(timeoutMs: number, pollEveryMs: number): boolean;
}

/**
 * 进程环境变量读取（CODRIVER_HOME/HOME 解析；REQ-PLUG-051）。@thread 任意
 * @req REQ-PLUG-051
 */
export interface EnvironmentPort {
  /**
   * 未设置返回 undefined；空字符串按调用方规则处理（视为未设置）。
   * @thread 任意线程
   * @units 无单位
   * @ownership 返回新字符串或 undefined
   * @contract 未设置返回 undefined；空串调用方按未设置处理（REQ-PLUG-051）
   * @stateful
   * @req REQ-PLUG-051
   */
  getEnv(name: string): string | undefined;
}

/**
 * TCP 监听结果（REQ-PLUG-008 的 socket()/bind()/listen() 失败语义）。
 * @req REQ-PLUG-008
 */
export interface ListenOutcome {
  /** 成功时非 null。 */
  readonly listener: TcpListenerPort | null;
  /** 失败时非 null（socket/bind/listen 的 OS 错误码）。 */
  readonly osErrorCode: OsErrorCode | null;
}

/**
 * @req REQ-PLUG-008
 */
export interface TcpAcceptOutcome {
  /** 成功时非 null。 */
  readonly socket: ClientSocketPort | null;
  /** accept 失败时非 null（EINTR/EAGAIN/EMFILE/ECONNABORTED 等）。 */
  readonly osErrorCode: OsErrorCode | null;
}

/** 已接受 TCP 客户端 socket（HTTP/WS 共用；REQ-PLUG-010/059/060）。
 *  @ownership 实例归 accept 方/客户端 worker；用后 close()。
 *  @thread 每实例仅由单一 worker 线程使用（除 shutdownBoth() 可由 shutdown 线程调用）。
 * @req REQ-PLUG-010
 * @req REQ-PLUG-060
 * @cleanup REQ-PLUG-CLEANUP-07
 */
export interface ClientSocketPort {
  /**
   * 发送全部字节；失败（对端 RST/关闭/超时）返回 false。
   * @thread 所属 worker 线程
   * @units bytes（参数为字节数）
   * @ownership 参数借用（发送期间有效）
   * @contract 必须重试 EINTR；不得因 SIGPIPE 终止进程（平台层负责 SO_NOSIGPIPE/MSG_NOSIGNAL）。
   * @stateful
   * @req REQ-PLUG-010
   * @req REQ-PLUG-060
   */
  sendAll(bytes: Bytes): boolean;

  /**
   * 读取至多 maxBytes；阻塞至有数据/超时/EOF/错误。
   * @thread 所属 worker 线程
   * @units bytes
   * @ownership 返回新分配 Bytes（copied）
   * @contract 返回 null = EOF/错误/超时（调用方按断开处理）；EINTR 必须重试。
   * @stateful
   * @req REQ-PLUG-010
   * @req REQ-PLUG-060
   */
  recvSome(maxBytes: number): Bytes | null;

  /**
   * 精确读取 byteCount 字节；不足（EOF/超时/错误）返回 null。
   * @thread 所属 worker 线程
   * @units bytes
   * @ownership 返回新分配 Bytes（copied）
   * @contract 用于 WS 帧 header/payload 读取；超时由 socket 读超时保证（5000ms）。
   * @stateful
   * @req REQ-PLUG-010
   * @req REQ-PLUG-060
   */
  recvExact(byteCount: number): Bytes | null;

  /**
   * 设置 SO_NOSIGPIPE（若平台支持；不支持时是 no-op 且返回 false）。@thread accept 线程
   * @units 无单位
   * @ownership 无
   * @contract 平台不支持时 no-op 返回 false；不得失败影响后续收发
   * @stateful
   * @req REQ-PLUG-010
   * @req REQ-PLUG-060
   */
  setNoSigPipe(): boolean;

  /**
   * 设置收发超时（POSIX SO_RCVTIMEO/SO_SNDTIMEO；Windows no-op）。@thread accept 线程 @units ms
   * @ownership 无
   * @contract POSIX 设 SO_RCVTIMEO/SO_SNDTIMEO；Windows no-op
   * @stateful
   * @req REQ-PLUG-010
   * @req REQ-PLUG-060
   */
  setReadWriteTimeoutMs(timeoutMs: number): void;

  /**
   * shutdown(SHUT_RDWR) 唤醒阻塞中的 recv/send（REQ-PLUG-010）。@thread shutdown 线程
   * @units 无单位
   * @ownership 无
   * @contract shutdown(SHUT_RDWR) 唤醒阻塞中的 worker；不 close
   * @stateful
   * @req REQ-PLUG-010
   * @req REQ-PLUG-060
   */
  shutdownBoth(): void;

  /**
   * 关闭并释放。@thread 所属 worker 线程
   * @units 无单位
   * @ownership 无
   * @contract 幂等；关闭后不得再收发
   * @stateful
   * @req REQ-PLUG-010
   * @req REQ-PLUG-060
   */
  close(): void;
}

/**
 * TCP 监听器（REQ-PLUG-008）。@ownership 实例归 plugin server 所有。
 * @req REQ-PLUG-008
 * @req REQ-PLUG-060
 */
export interface TcpListenerPort {
  /**
   * 接受一个连接（阻塞，受 listen socket 的 accept 超时约束）。
   * @thread 单一 accept worker 线程
   * @units 无单位
   * @ownership 成功返回的 socket 归调用方
   * @contract 超时/被信号打断返回 osErrorCode；调用方据 running 标志决定退出或重试。
   * @stateful
   * @req REQ-PLUG-008
   * @req REQ-PLUG-060
   */
  accept(): TcpAcceptOutcome;
  /**
   * 关闭监听（端口释放）。@thread shutdown 线程/accept 线程（关闭后 accept 应返回错误）
   * @units 无单位
   * @ownership 无
   * @contract 关闭后端口可重新 bind；accept 返回错误
   * @stateful
   * @req REQ-PLUG-008
   * @req REQ-PLUG-060
   */
  close(): void;
}

/**
 * 网络运行时初始化/清理（Windows WSAStartup/WSACleanup；POSIX no-op）。@thread init/shutdown 线程
 * @req REQ-PLUG-008
 */
export interface NetworkRuntimePort {
  /**
   * @thread init 线程
   * @units 无单位
   * @ownership 无
   * @contract Windows WSAStartup；POSIX no-op；幂等
   * @stateful
   * @req REQ-PLUG-008
   */
  init(): void;
  /**
   * @thread shutdown 线程
   * @units 无单位
   * @ownership 无
   * @contract Windows WSACleanup；POSIX no-op；幂等
   * @stateful
   * @req REQ-PLUG-008
   */
  cleanup(): void;
}

/**
 * TCP 端口（组合工厂；平台适配层实现）。
 * @req REQ-PLUG-008
 */
export interface TcpListenerFactoryPort {
  /**
   * 创建并启动环回监听。
   * @thread init 线程
   * @units port 为端口号；backlogSize 为连接队列；acceptTimeoutMs 为 listen socket 的 accept 超时（POSIX 200ms，Windows 实现可忽略）
   * @ownership 成功时 listener 归调用方
   * @contract 必须只绑定 127.0.0.1（REQ-PLUG-090）；启用 SO_REUSEADDR；失败返回 osErrorCode。
   * @stateful
   * @req REQ-PLUG-008
   */
  listenLoopback(port: PortNumber, backlogSize: number, acceptTimeoutMs: number): ListenOutcome;
}

/** WebSocket 握手所需密码学原语（可注入，便于测试；P4 用平台标准库）。
 * @req REQ-PLUG-030
 *  @thread 任意；@ownership 纯函数，返回新分配 Bytes/string。 */
export interface WebSocketCryptoPort {
  /**
   * SHA-1(data) → 20 字节摘要。@units bytes
   * @thread 任意线程（纯函数）
   * @ownership 参数借用；返回新 Bytes
   * @contract 标准 SHA-1；RFC 6455 样例必须一致
   * @stateful
   * @req REQ-PLUG-030
   */
  sha1Digest(data: Bytes): Bytes;
  /**
   * 标准 Base64（A-Za-z0-9+/，'=' 填充）。
   * @thread 任意线程（纯函数）
   * @units data 为 bytes
   * @ownership 参数借用；返回新字符串
   * @contract 标准 Base64（A-Za-z0-9+/，'=' 填充）
   * @stateful
   * @req REQ-PLUG-030
   */
  base64Encode(data: Bytes): string;
}
/* ==========================================================================
 * 3. 遥测数据面（REQ-PLUG-020..029）
 * ========================================================================== */

/**
 * 值 JSON 序列化类别（决定 printf 精度/结构；REQ-PLUG-022/§2.4 表）。
 * @req REQ-PLUG-022
 */
export type ValueJsonKind =
  | 'bool'
  | 's32'
  | 'u32'
  | 'u64'
  | 's64'
  | 'float-4g'
  | 'double-6f'
  | 'fvector-4g'
  | 'dvector-3f'
  | 'euler-5f'
  | 'fplacement'
  | 'dplacement'
  | 'json-string'
  | 'null';

/**
 * 43 个 telemetry channel 的名称（顺序 = 注册顺序 = /state.ch 顺序；REQ-PLUG-020/§1.3）。
 * @req REQ-PLUG-020
 */
export type TelemetryChannelName =
  | 'game.time'
  | 'local.scale'
  | 'rest.stop'
  | 'truck.world.placement'
  | 'truck.speed'
  | 'truck.engine.rpm'
  | 'truck.engine.gear'
  | 'truck.displayed.gear'
  | 'truck.cruise_control'
  | 'truck.effective.throttle'
  | 'truck.effective.brake'
  | 'truck.effective.steering'
  | 'truck.brake.parking'
  | 'truck.fuel.amount'
  | 'truck.fuel.warning'
  | 'truck.fuel.consumption.average'
  | 'truck.fuel.range'
  | 'truck.oil.temperature'
  | 'truck.water.temperature'
  | 'truck.battery.voltage'
  | 'truck.electric.enabled'
  | 'truck.engine.enabled'
  | 'truck.lblinker'
  | 'truck.rblinker'
  | 'truck.hazard.warning'
  | 'truck.light.parking'
  | 'truck.light.beam.low'
  | 'truck.light.beam.high'
  | 'truck.light.beacon'
  | 'truck.light.brake'
  | 'truck.light.reverse'
  | 'truck.wipers'
  | 'truck.dashboard.backlight'
  | 'truck.wear.engine'
  | 'truck.wear.transmission'
  | 'truck.wear.cabin'
  | 'truck.wear.chassis'
  | 'truck.wear.wheels'
  | 'truck.odometer'
  | 'truck.navigation.distance'
  | 'truck.navigation.time'
  | 'truck.navigation.speed.limit'
  | 'job.cargo.damage';

/**
 * 单个 telemetry channel 的注册规格（P4 必须逐项复制）。
 * @req REQ-PLUG-020
 */
export interface TelemetryChannelSpec {
  readonly name: TelemetryChannelName;
  /** SDK 注册类型（SCS_VALUE_TYPE）。 */
  readonly scsType: ScsValueType;
  /** 单位/语义（人类可读，用于文档与回归断言）。 */
  readonly unit: string;
  /** JSON 序列化类别（见 ValueJsonKind）。 */
  readonly jsonKind: ValueJsonKind;
  /** 该值不可用时：插件不输出该键（FLAG_no_value 语义）。 */
  readonly absent: 'omitted';
}

/**
 * 43 个 channel 注册表（顺序即注册顺序；P4 照抄为 Go 变量/常量表）。
 * 依据：REQ-PLUG §1.3；原实现 g_ch[]。
 * @req REQ-PLUG-020
 */
export const TELEMETRY_CHANNELS: readonly TelemetryChannelSpec[] = [
  { name: 'game.time', scsType: 3, unit: '游戏内分钟（自第一个游戏日 00:00 起）', jsonKind: 'u32', absent: 'omitted' },
  { name: 'local.scale', scsType: 5, unit: '游戏秒/真实秒（地图时间缩放）', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'rest.stop', scsType: 2, unit: '游戏分钟（距下次休息点）', jsonKind: 's32', absent: 'omitted' },
  { name: 'truck.world.placement', scsType: 11, unit: '米 / euler 归一化(0..1)', jsonKind: 'dplacement', absent: 'omitted' },
  { name: 'truck.speed', scsType: 5, unit: 'm/s（负值=倒车）', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.engine.rpm', scsType: 5, unit: 'RPM', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.engine.gear', scsType: 2, unit: '档位（>0 前进 / 0 空档 / <0 倒档）', jsonKind: 's32', absent: 'omitted' },
  { name: 'truck.displayed.gear', scsType: 2, unit: '档位（仪表显示）', jsonKind: 's32', absent: 'omitted' },
  { name: 'truck.cruise_control', scsType: 5, unit: 'm/s（0=定速巡航关闭）', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.effective.throttle', scsType: 5, unit: '0..1', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.effective.brake', scsType: 5, unit: '0..1', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.effective.steering', scsType: 5, unit: '-1..1（逆时针为正）', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.brake.parking', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.fuel.amount', scsType: 5, unit: '升', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.fuel.warning', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.fuel.consumption.average', scsType: 5, unit: '升/公里', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.fuel.range', scsType: 5, unit: '公里', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.oil.temperature', scsType: 5, unit: '°C', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.water.temperature', scsType: 5, unit: '°C', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.battery.voltage', scsType: 5, unit: 'V', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.electric.enabled', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.engine.enabled', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.lblinker', scsType: 1, unit: 'bool（开关使能，非闪烁相位）', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.rblinker', scsType: 1, unit: 'bool（开关使能，非闪烁相位）', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.hazard.warning', scsType: 1, unit: 'bool（开关使能）', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.light.parking', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.light.beam.low', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.light.beam.high', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.light.beacon', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.light.brake', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.light.reverse', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.wipers', scsType: 1, unit: 'bool', jsonKind: 'bool', absent: 'omitted' },
  { name: 'truck.dashboard.backlight', scsType: 5, unit: '0..1', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.wear.engine', scsType: 5, unit: '0..1', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.wear.transmission', scsType: 5, unit: '0..1', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.wear.cabin', scsType: 5, unit: '0..1', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.wear.chassis', scsType: 5, unit: '0..1', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.wear.wheels', scsType: 5, unit: '0..1', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.odometer', scsType: 5, unit: '公里', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.navigation.distance', scsType: 5, unit: '米（游戏导航剩余距离）', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.navigation.time', scsType: 5, unit: '秒（游戏导航 ETA）', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'truck.navigation.speed.limit', scsType: 5, unit: 'm/s（游戏导航限速）', jsonKind: 'float-4g', absent: 'omitted' },
  { name: 'job.cargo.damage', scsType: 5, unit: '0..1（货物损伤比例）', jsonKind: 'float-4g', absent: 'omitted' },
];

/** 值 JSON 编码器（REQ-PLUG-022；§2.4 的 printf 精度/转义规则必须逐字节一致）。
 *  @thread 任意（纯函数/无共享状态）
 *  @ownership 入参借用；返回新字符串（copied）
 *  @contract 浮点用 C locale 的 printf 语义（%.4g 等）；字符串转义见 REQ-PLUG §6.2；
 *            未知类型 → 'null'；P4 Go 实现必须用固定黄金样本回归（REQ Q3/§6.3）。
 * @req REQ-PLUG-022
 */
export interface ScsValueJsonCodec {
  /**
   * @units 无单位（JSON 文本）
   * @thread 任意线程（纯函数）
   * @ownership 参数借用；返回新字符串
   * @contract §2.4 printf 精度规则逐字节一致；未知类型输出 null
   * @pure
   * @req REQ-PLUG-022
   */
  encodeValue(value: ScsValue): JsonText;
  /**
   * 渲染 {"name":value,...}；契约细节（indexed 过滤）在 ConfigurationRenderer 中。
   * @thread 游戏主线程（configuration 回调内）
   * @units 无单位（JSON 文本）
   * @ownership 入参借用；返回新字符串
   * @contract 输出 {name:value,...}；indexed 过滤由 ConfigurationRenderer 负责（本方法只渲染给出列表）
   * @pure
   * @req REQ-PLUG-022
   */
  encodeAttributes(attributes: readonly ScsNamedValue[]): JsonText;
  /**
   * 渲染 JSON 字符串字面量（含两侧引号）；见 REQ-PLUG §6.2 转义规则。
   * @thread 任意线程（纯函数）
   * @units 无单位（JSON 字符串字面量）
   * @ownership 参数借用；返回新字符串
   * @contract REQ-PLUG §6.2 转义规则；含两侧引号
   * @pure
   * @req REQ-PLUG-022
   */
  encodeString(value: string): JsonText;
}

/**
 * channel 值存储（REQ-PLUG-021/029；线程安全：内部锁）。
 * @req REQ-PLUG-021
 * @req REQ-PLUG-029
 */
export interface ChannelValueStore {
  /**
   * 应用一次 channel 回调值；value===null 表示不可用（清除 has 标记）。
   * @thread 游戏主线程（SDK callback）
   * @units 由 channel 决定
   * @ownership value 在调用内复制；实现不保留 SDK 指针
   * @contract 必须持内部锁更新；不得调用 SDK；不得阻塞（快速返回）。
   * @stateful
   * @req REQ-PLUG-021
   * @req REQ-PLUG-029
   */
  applyChannelValue(name: string, index: number, value: ScsValue | null): void;

  /**
   * 读取 channel 当前值。
   * @thread 任意（client worker / snapshot worker / state provider）
   * @units 由 channel 决定
   * @ownership 返回不可变副本（copied）
   * @contract 无值/不可用返回 null；读期间持有内部锁，禁止回调 SDK。
   * @stateful
   * @req REQ-PLUG-021
   * @req REQ-PLUG-029
   */
  readChannelValue(name: TelemetryChannelName): ScsValue | null;

  /**
   * 按注册顺序导出“有值”的 channel 列表（供 state 构建）。
   * @thread 任意
   * @ownership 返回新数组（entries copied；ScsValue 深拷贝或不可变）
   * @units 无单位
   * @contract 按 TELEMETRY_CHANNELS 顺序仅含 has=true 项
   * @stateful
   * @req REQ-PLUG-021
   * @req REQ-PLUG-029
   */
  readChannelEntries(): readonly ChannelStateEntry[];
}

/**
 * state 中单个 channel 的条目（已渲染 JSON，保证与 HTTP/WS 输出一致）。
 * @req REQ-PLUG-021
 * @req REQ-PLUG-028
 */
export interface ChannelStateEntry {
  readonly name: TelemetryChannelName;
  /** 值 JSON 文本（按 §2.4；例如 22.5、[1.000,2.000,3.000]、{"pos":[...],"rot":[...]}）。 */
  readonly valueJson: JsonText;
}

/** 事件接收侧（telemetry event → 状态更新；REQ-PLUG-023/024/026）。
 *  @thread 游戏主线程（SDK callback）；实现必须快速返回、持锁更新、不得调用 SDK。
 *  @ownership 事件结构/属性仅在回调期间有效（实现需立即渲染/复制）。
 * @req REQ-PLUG-023
 */
export interface TelemetryEventSink {
  /**
   * paused 事件（paused=true；REQ-PLUG-023）。
   * @thread 游戏主线程（SDK 回调；必须快速返回）
   * @units 无单位
   * @ownership 无
   * @contract 置 paused=true；记录日志 paused（REQ-PLUG-023）
   * @stateful
   * @req REQ-PLUG-023
   */
  onPaused(): void;
  /**
   * started 事件（paused=false）。
   * @thread 游戏主线程（SDK 回调；必须快速返回）
   * @units 无单位
   * @ownership 无
   * @contract 置 paused=false；记录日志 started
   * @stateful
   * @req REQ-PLUG-023
   */
  onStarted(): void;
  /**
   * configuration 事件（REQ-PLUG-024/025）。
   * @thread 游戏主线程（SDK 回调；必须快速返回）
   * @units 无单位
   * @ownership event 借用（回调内复制/渲染）
   * @contract 渲染 attributes 并写入 ConfigurationStore；记录 config 日志
   * @stateful
   * @req REQ-PLUG-023
   */
  onConfiguration(event: ScsConfigurationEvent): void;
  /**
   * gameplay 事件（REQ-PLUG-026）。
   * @thread 游戏主线程（SDK 回调；必须快速返回）
   * @units 无单位
   * @ownership event 借用（回调内复制/渲染）
   * @contract 追加 GameplayEventBuffer（20 上限重置）；记录 gameplay 日志
   * @stateful
   * @req REQ-PLUG-023
   */
  onGameplay(event: ScsGameplayEvent): void;
}

/**
 * configuration 渲染规则（REQ-PLUG-025；§2.5）。
 * @req REQ-PLUG-024
 * @req REQ-PLUG-025
 */
export interface ConfigurationRenderer {
  /**
   * 把 attributes 渲染为 JSON 对象文本。
   * @thread 游戏主线程（configuration 回调内）
   * @units 无单位（JSON 文本）
   * @ownership 入参借用；返回新字符串
   * @contract 跳过 index!==SCS_U32_NIL 且 index>0 的条目；name/字符串值按 §6.2 转义；
   *            未知值类型 → null；空数组 → '{}'；属性顺序 = SDK 提供顺序。
   * @stateful
   * @req REQ-PLUG-024
   * @req REQ-PLUG-025
   */
  renderAttributes(attributes: readonly ScsNamedValue[]): JsonText;
}

/**
 * configuration 存储（REQ-PLUG-024/025；容量 24；重复 id 覆盖并保持首次出现顺序）。
 * @req REQ-PLUG-024
 */
export interface ConfigurationStore {
  /**
   * 应用一个 configuration 事件。
   * @thread 游戏主线程
   * @units 无单位
   * @ownership attributes 借用（内部立即渲染为 JSON 字符串并保存副本）
   * @contract 新 id：追加（最多 24 个；第 25+ 个丢弃）；已存在 id：覆盖 JSON、位置不变；
   *            无论成功/丢弃都应由调用方记录日志（返回结果告知）。
   * @stateful
   * @req REQ-PLUG-024
   */
  applyConfiguration(id: string, attributes: readonly ScsNamedValue[]): ConfigurationApplyResult;

  /**
   * @units 无单位 @ownership 返回 JSON 文本副本（copied）；不存在返回 null。
   * @thread 任意线程
   * @contract 不存在返回 null
   * @stateful
   * @req REQ-PLUG-024
   */
  readConfigurationJson(id: string): JsonText | null;

  /**
   * 按首次出现顺序导出。@ownership 返回新数组（copied），用于 state 构建。
   * @thread 任意线程
   * @units 无单位
   * @contract 按首次出现顺序；数量 0..24
   * @stateful
   * @req REQ-PLUG-024
   */
  readOrderedEntries(): readonly ConfigurationStateEntry[];

  /**
   * @units 个（0..24）
   * @thread 任意线程
   * @ownership 无
   * @contract 原子读
   * @stateful
   * @req REQ-PLUG-024
   */
  count(): number;
}

/**
 * configuration 应用结果（供日志与断言）。
 * @req REQ-PLUG-024
 */
export interface ConfigurationApplyResult {
  readonly stored: boolean;
  /** 是否命中了已有 id（覆盖场景）。 */
  readonly replaced: boolean;
  /** 是否因容量上限被丢弃（REQ-PLUG-024 第 25+ 个）。 */
  readonly droppedByCapacity: boolean;
  /** 渲染后的 JSON（即使丢弃也用于日志 'config <id> <json>'；REQ-PLUG-052）。 */
  readonly renderedJson: JsonText;
}

/**
 * state 中单个 configuration 条目。
 * @req REQ-PLUG-024
 */
export interface ConfigurationStateEntry {
  readonly id: string;
  readonly attributesJson: JsonText;
}

/**
 * gameplay 事件环形缓冲（REQ-PLUG-026；容量 20，满后清空再追加）。
 * @req REQ-PLUG-026
 */
export interface GameplayEventBuffer {
  /**
   * 追加一个 gameplay 事件。
   * @thread 游戏主线程
   * @units timeMonotonicMs 为单调毫秒（调用方时钟）
   * @ownership id 借用；attributes 借用（内部立即渲染）
   * @contract 已有 20 条时先清空再追加（不是保留最近 20）；返回渲染后的 item 供日志。
   * @stateful
   * @req REQ-PLUG-026
   */
  append(id: string, attributes: readonly ScsNamedValue[], timeMonotonicMs: MonotonicMillis): GameplayEventStateEntry;

  /**
   * @thread 任意 @ownership 返回新数组（items 为不可变 JSON 字符串）
   * @units 无单位
   * @contract 按到达顺序；数量 0..20
   * @stateful
   * @req REQ-PLUG-026
   */
  readEntries(): readonly GameplayEventStateEntry[];

  /**
   * @units 个（0..20）
   * @thread 任意线程
   * @ownership 无
   * @contract 原子读
   * @stateful
   * @req REQ-PLUG-026
   */
  count(): number;
}

/**
 * state 中单个 gameplay 事件条目。
 * @req REQ-PLUG-026
 */
export interface GameplayEventStateEntry {
  readonly id: string;
  /** 单调毫秒时间戳（非游戏时间、非 UTC；REQ-PLUG-026）。 */
  readonly timeMonotonicMs: MonotonicMillis;
  /** 属性 JSON 对象文本。 */
  readonly attributesJson: JsonText;
}

/**
 * 结构化插件状态（state provider 的输出模型；顺序语义见 REQ-PLUG-028）。
 * @req REQ-PLUG-027
 * @req REQ-PLUG-028
 */
export interface PluginState {
  /** 形如 'ats 1.8'（game_id + ' ' + major.minor）；首次成功 init 前为 ''。 */
  readonly game: string;
  readonly paused: boolean;
  /** 按 TELEMETRY_CHANNELS 注册顺序；仅含有值的 channel。 */
  readonly channels: readonly ChannelStateEntry[];
  /** 按 configuration 首次出现顺序。 */
  readonly configurations: readonly ConfigurationStateEntry[];
  /** 按到达顺序（0..20）。 */
  readonly events: readonly GameplayEventStateEntry[];
}

/**
 * state JSON 编码器（REQ-PLUG-027/028；逐字节契约）。
 * @req REQ-PLUG-027
 * @req REQ-PLUG-028
 */
export interface StateJsonEncoder {
  /**
   * 完整 state JSON：{"game":...,"paused":...,"ch":{...},"cfg":{...},"events":[...]}。
   * @thread 任意（纯函数；调用方持有一致快照）
   * @units 无单位（紧凑 JSON 文本，无空格）
   * @ownership state 借用；返回新字符串
   * @contract 字段顺序固定；空对象/数组输出 {}/[]；数值格式见 §2.4。
   * @pure
   * @req REQ-PLUG-027
   * @req REQ-PLUG-028
   */
  encodeState(state: PluginState): JsonText;

  /**
   * 1 Hz snapshot 行内的 JSON：{"game":...,"paused":...,"ch":{...}}（**不含** cfg/events）。
   * @thread snapshot worker
   * @units 无单位
   * @ownership state 借用；返回新字符串
   * @contract 与完整 state 的 game/paused/ch 部分逐字节一致（对应原实现裁剪规则）。
   * @pure
   * @req REQ-PLUG-027
   * @req REQ-PLUG-028
   */
  encodeSnapshot(state: PluginState): JsonText;
}

/** 状态提供者（HTTP /state 与 WS 推流共用；REQ-PLUG-027/029）。
 *  @thread 任意（client worker / snapshot worker / HTTP worker）；实现内部持锁读取。
 *  @ownership 返回的结构/字符串均为调用方拥有的副本。
 * @req REQ-PLUG-028
 * @req REQ-PLUG-029
 */
export interface PluginStateProvider {
  /**
   * 读取一致快照。
   * @thread 任意
   * @units 无单位
   * @ownership copied（新对象树；JSON 字符串不可变）
   * @contract 读期间持内部锁；不得调用 SDK；不得返回半更新数据。
   * @stateful
   * @req REQ-PLUG-028
   * @req REQ-PLUG-029
   */
  readState(): PluginState;

  /**
   * 直接编码为完整 state JSON（与 readState+encodeState 等价，允许实现合并优化）。
   * @thread 任意
   * @units 无单位（紧凑 JSON 文本）
   * @ownership 返回新字符串
   * @contract 同一时刻的内部快照；Content-Length 以字节数计。
   * @pure
   * @req REQ-PLUG-028
   * @req REQ-PLUG-029
   */
  encodeStateJson(): JsonText;

  /**
   * 直接编码为 snapshot 行内 JSON（不含 cfg/events）。
   * @thread snapshot worker（每 1000ms 一次）
   * @units 无单位
   * @ownership 返回新字符串
   * @contract 与完整 state 的 game/paused/ch 部分逐字节一致；不含 cfg/events
   * @pure
   * @req REQ-PLUG-028
   * @req REQ-PLUG-029
   */
  encodeSnapshotJson(): JsonText;
}

/**
 * 游戏字符串格式化（REQ-PLUG-002/027：'<game_id> <major>.<minor>'，如 'ats 1.8'）。
 * @req REQ-PLUG-023
 */
export type GameStringFormatter = (gameId: string, gameVersion: number) => string;

/**
 * 遥测就绪报告策略（CLEANUP-01 决策点；REQ-PLUG-Q2）。
 * @req REQ-PLUG-001
 */
export type TelemetryReadyPolicy =
  /** 当前行为：init 末尾无条件通过 game.log 报 ready（即使监听失败）。 */
  | 'always-after-init'
  /** 建议行为：仅当监听确实建立（running 且 listener 有效）才报 ready。 */
  | 'only-when-listener-active';

/**
 * game.log 就绪消息发送端口（CLEANUP-01；REQ-PLUG-002）。
 * @req REQ-PLUG-001
 * @req REQ-PLUG-052
 * @cleanup REQ-PLUG-CLEANUP-01
 */
export interface TelemetryReadinessReporter {
  /**
   * 发送 '[ATS Co-Driver] telemetry ready (port 25555, this PC only)' 到游戏日志。
   * @thread telemetry init 线程
   * @units 无单位
   * @ownership 无
   * @contract 是否调用由 TelemetryReadyPolicy 决定；消息文本逐字固定。
   * @stateful
   * @req REQ-PLUG-001
   * @req REQ-PLUG-052
   */
  reportTelemetryReady(): void;
}

/* ==========================================================================
 * 4. 日志（REQ-PLUG-050..053；共 21 种日志行）
 * ========================================================================== */

/**
 * 插件日志事件（每 kind 对应一条固定格式日志行；完整消息表见 REQ-PLUG §2.9.2）。
 * 渲染规则：'<HH:MM:SS.mmm> <message>\n'，每行 flush。
 * @req REQ-PLUG-050
 * @req REQ-PLUG-052
 */
export type PluginLogEvent =
  | { readonly kind: 'loaded' }
  | { readonly kind: 'telemetry-init'; readonly game: string; readonly gameName: string }
  | { readonly kind: 'server-listening'; readonly port: PortNumber }
  | { readonly kind: 'server-socket-error'; readonly osErrorCode: OsErrorCode }
  | { readonly kind: 'server-listen-error'; readonly port: PortNumber; readonly osErrorCode: OsErrorCode }
  | { readonly kind: 'server-accept-thread-error' }
  | { readonly kind: 'server-snapshot-thread-error' }
  | { readonly kind: 'channel-unavailable'; readonly channel: string; readonly resultCode: ScsResultCode }
  | { readonly kind: 'paused' }
  | { readonly kind: 'started' }
  | { readonly kind: 'configuration'; readonly id: string; readonly attributesJson: JsonText }
  | { readonly kind: 'gameplay'; readonly eventJson: JsonText }
  | { readonly kind: 'press-mix'; readonly mix: string; readonly holdMs: number }
  | { readonly kind: 'press-unknown-mix'; readonly mix: string }
  | { readonly kind: 'ws-client-connected' }
  | { readonly kind: 'ws-client-disconnected' }
  | { readonly kind: 'snapshot'; readonly snapshotJson: JsonText }
  | { readonly kind: 'telemetry-shutdown' }
  | { readonly kind: 'input-device-register'; readonly resultCode: ScsResultCode }
  | { readonly kind: 'input-shutdown' }
  | { readonly kind: 'unloaded' };

/** 日志行格式化器（REQ-PLUG-050；时间戳前缀 + 固定消息模板）。
 * @req REQ-PLUG-050
 * @req REQ-PLUG-052
 *  @thread 任意；实现必须串行化写入（内部锁）或由调用方保证。 */
export interface LogLineFormatter {
  /**
   * 渲染一整行（不含换行符；由 sink 追加）。
   * @thread 任意
   * @units wallTime 为本地时间分解
   * @ownership 返回新字符串
   * @contract 前缀 '%02d:%02d:%02d.%03d '（3 位毫秒）；消息模板逐字固定（见 INTERFACE-MAP §2.7）。
   * @pure
   * @req REQ-PLUG-050
   * @req REQ-PLUG-052
   */
  format(wallTime: WallClockTime, event: PluginLogEvent): string;
}

/** 插件日志服务（REQ-PLUG-052/053）。
 *  @thread 任意（多线程调用；实现必须内部串行化）
 *  @ownership 事件对象借用（不保留）。
 * @req REQ-PLUG-050
 */
export interface PluginLogger {
  /**
   * 写一条日志事件（对应一行）。
   * @thread 任意
   * @units 无单位
   * @ownership event 借用
   * @contract sink 不可用（打开失败/已关闭）时静默 no-op（REQ-PLUG-053）；
   *           写失败也静默；不得抛异常/阻塞长时间。
   * @stateful
   * @req REQ-PLUG-050
   */
  log(event: PluginLogEvent): void;
}

/**
 * 日志 sink 生命周期（REQ-PLUG-006/053/005）。
 * @req REQ-PLUG-050
 * @req REQ-PLUG-052
 * @req REQ-PLUG-053
 */
export interface PluginLogServiceContract {
  /**
   * 进程内首次 init 时打开（截断）日志文件；返回可用 logger。
   * @thread 首次 init 线程
   * @units 无单位
   * @ownership 返回的 logger 归插件所有，直到 processDetach
   * @contract 同一进程只打开一次（重复 init 复用）；打开失败返回 no-op logger。
   * @stateful
   * @req REQ-PLUG-050
   * @req REQ-PLUG-052
   * @req REQ-PLUG-053
   */
  openOnce(rootDir: string, traits: PlatformTraits): PluginLogger;

  /**
   * @units 无单位
   * @ownership 无
   * @contract 幂等；关闭后所有日志 no-op；写 unloaded 由调用方顺序控制
   * @stateful
   * @req REQ-PLUG-050
   * @req REQ-PLUG-052
   * @req REQ-PLUG-053
   * 关闭日志（processDetach）；之后 log 为 no-op。@thread 卸载线程 */
  close(): void;
}
/* ==========================================================================
 * 5. 网络面：HTTP / WebSocket（REQ-PLUG-030..039、090..093）
 * ========================================================================== */




/**
 * 路由判定（REQ-PLUG-039；顺序固定：/ws+key → /state 前缀 → 静态 → 拒绝 403）。
 * @req REQ-PLUG-039
 */
export type RouterDecision =
  | { readonly kind: 'websocket'; readonly key: string }
  | { readonly kind: 'state' }
  | { readonly kind: 'static'; readonly path: string }
  | { readonly kind: 'reject'; readonly status: 403 };

/**
 * HTTP 路由（纯判定，不读写 socket；REQ-PLUG-030/036/037/039）。
 * @req REQ-PLUG-039
 */
export interface PluginHttpRouter {
  /**
   * 根据请求判定处理面。
   * @thread 客户端 worker
   * @units 无单位
   * @ownership request 借用；返回判定为值对象
   * @contract /ws 判定条件是“URL 前缀 /ws 且请求头文本含 'Sec-WebSocket-Key:'”；
   *            /state 判定条件“URL 前缀 /state”；其它走静态；'..' 子串由静态层返回 403。
   * @pure
   * @req REQ-PLUG-039
   */
  route(request: PluginHttpRequest): RouterDecision;
}

/**
 * MIME 类型解析（REQ-PLUG-038；大小写不敏感、取最后一个 '.' 后缀）。
 * @req REQ-PLUG-038
 */
export interface MimeResolver {
  /**
   * @thread 客户端 worker
   * @units 无单位
   * @ownership 参数借用；返回常量字符串（immutable）
   * @contract 未知/无后缀 → 'application/octet-stream'；注意 '; charset=utf-8' 后缀精确包含。
   * @pure
   * @req REQ-PLUG-038
   */
  contentTypeFor(path: string): string;
}

/**
 * 静态文件响应器（REQ-PLUG-037/038/039/092；web 根目录下的只读文件服务）。
 * @req REQ-PLUG-037
 * @req REQ-PLUG-092
 */
export interface StaticFileResponder {
  /**
   * 构造静态文件 HTTP 响应（200/403/404；精确 header/body 见 REQ-PLUG §2.6）。
   * @thread 客户端 worker
   * @units 无单位（body 为字节；Content-Length 自动为字节数）
   * @ownership 返回的 body Bytes 归调用方所有
   * @contract URL 含 '..' 子串 → 403 空 body；'/' → '/index.html'；
   *            读取失败/不存在 → 404 'not found'；成功 → 200 + MIME + Cache-Control: no-cache +
   *            Connection: close；URL 超过 250 字节时静默截断（CLEANUP-05）。
   * @stateful
   * @req REQ-PLUG-037
   * @req REQ-PLUG-092
   */
  respond(webRootDir: string, urlPath: string): PluginHttpResponse;
}


/**
 * HTTP 请求解析器（REQ-PLUG-039：最多读 maxBytes 直到 CRLFCRLF/EOF/缓冲满）。
 * @req REQ-PLUG-039
 */
export interface HttpRequestReader {
  /**
   * 从 socket 读取并解析请求头块。
   * @thread 客户端 worker
   * @units maxBytes 为字节上限
   * @ownership 返回新对象（copied）；失败/无可解析内容返回 null
   * @contract 非 GET 方法时 url 由实现回退为 '/'（按原实现语义）；请求行不完整仍尽力解析。
   * @stateful
   * @req REQ-PLUG-039
   */
  readHeaderBlock(socket: ClientSocketPort, maxBytes: number): PluginHttpRequestHeaderBlock | null;
}

/**
 * /state 与 WS 握手响应器（REQ-PLUG-036/030；精确响应字节见 REQ §2.6）。
 * @req REQ-PLUG-038
 * @req REQ-PLUG-039
 */
export interface PluginHttpResponder {
  /**
   * 构造 GET /state 响应（200 application/json + Content-Length + Connection: close）。
   * @thread 客户端 worker
   * @units 无单位
   * @ownership body 归调用方
   * @contract 精确 headers/status 见 REQ-PLUG §2.6；Content-Length 为字节数
   * @stateful
   * @req REQ-PLUG-038
   * @req REQ-PLUG-039
   */
  respondState(state: PluginStateProvider): PluginHttpResponse;

  /**
   * 构造 WS 101 响应（Upgrade/Connection/Sec-WebSocket-Accept；REQ-PLUG-030）。
   * @thread 客户端 worker
   * @units 无单位
   * @ownership 返回新响应
   * @contract accept = base64(SHA1(key + RFC6455 GUID))；逐字节固定格式。
   * @stateful
   * @req REQ-PLUG-038
   * @req REQ-PLUG-039
   */
  respondWebSocketHandshake(key: string): PluginHttpResponse;
}

/**
 * HTTP 服务器配置（REQ-PLUG-008/010/093 常量）。
 * @req REQ-PLUG-008
 * @req REQ-PLUG-036
 * @req REQ-PLUG-037
 */
export interface PluginHttpServerConfig {
  readonly port: PortNumber;                 // 固定 25555
  /** 静态文件根（<root>/web）。 */
  readonly webRootDir: string;
  /** listen socket accept 超时（POSIX 200ms；用于观察 running=false）。 @units ms */
  readonly acceptTimeoutMs: number;
  /** listen backlog（16）。 */
  readonly listenBacklog: number;
  /** accepted socket 读写超时（5000ms；Windows 实现可 no-op）。 @units ms */
  readonly clientReadWriteTimeoutMs: number;
  /** 请求头缓冲上限（4095 字节）。 @units bytes */
  readonly maxRequestHeaderBytes: number;
}

/**
 * HTTP 服务器启动结果（REQ-PLUG-007/008：失败不阻断 init，只记录降级）。
 * @req REQ-PLUG-008
 */
export interface HttpServerStartResult {
  readonly started: boolean;
  readonly osErrorCode: OsErrorCode | null;
  /** 失败原因分类；started=true 时为 null。 */
  readonly reason: 'socket-create-failed' | 'bind-failed' | 'listen-failed' | 'already-running' | null;
}

/** HTTP/WS 服务器生命周期（REQ-PLUG-003/008/009/010/031）。
 *  @ownership 服务器对象归插件所有（进程级单例）。
 * @req REQ-PLUG-008
 * @req REQ-PLUG-036
 * @req REQ-PLUG-037
 */
export interface PluginHttpServer {
  /**
   * 启动监听与 accept/snapshot worker（重复调用在 running 时 no-op 并返回 already-running）。
   * @thread telemetry init 线程
   * @units 见 config
   * @ownership config 借用（复制为内部状态）
   * @contract 失败必须释放已创建资源并保持 running=false；成功由 WorkerSpawner 创建 detached worker。
   * @stateful
   * @req REQ-PLUG-008
   * @req REQ-PLUG-036
   * @req REQ-PLUG-037
   */
  start(config: PluginHttpServerConfig, deps: PluginHttpServerDeps): HttpServerStartResult;

  /**
   * 停止：置 running=false →（POSIX）shutdown 所有已登记客户端 → close listener →
   * 等待 worker 归零（≤1500ms）。幂等。
   * @thread telemetry shutdown / processDetach 线程
   * @units 无单位
   * @ownership 无
   * @contract 必须释放端口（REQ-PLUG-003）；不得 kill 进程；再次 start 应成功。
   * @stateful
   * @req REQ-PLUG-008
   * @req REQ-PLUG-036
   * @req REQ-PLUG-037
   */
  stop(): void;

  /** @thread 任意 @units 无单位（bool 状态） */
  readonly running: boolean;
}

/**
 * HTTP 服务器依赖（组合根注入；便于 Go 对照与测试替身）。
 * @req REQ-PLUG-008
 * @req REQ-PLUG-037
 * @req REQ-PLUG-039
 */
export interface PluginHttpServerDeps {
  readonly sockets: TcpListenerFactoryPort;
  readonly network: NetworkRuntimePort;
  readonly spawner: WorkerSpawnerPort;
  readonly workers: WorkerCounterPort;
  readonly traits: PlatformTraits;
  readonly clock: MonotonicClock;
  readonly logger: PluginLogger;
  /** 每个 accepted 连接 spawn 一个 worker 后调用（路由 + 响应/推流）。 */
  readonly clientHandler: HttpConnectionHandler;
  /** 客户端登记/注销（POSIX shutdown 唤醒用；REQ-PLUG-010）。 */
  readonly clientRegistry: ClientRegistryPort;
}

/**
 * 单连接处理器（worker 内运行；REQ-PLUG-031/037/039）。
 * @req REQ-PLUG-030
 * @req REQ-PLUG-039
 */
export interface HttpConnectionHandler {
  /**
   * 处理一个已接受的客户端连接（读请求 → 路由 → 响应或升级 WS → 收尾）。
   * @thread 专属 worker 线程
   * @units 无单位
   * @ownership socket 归该 worker；处理结束必须 close
   * @contract 必须处理且仅处理一次请求（Connection: close）；WS 升级后进入推流循环。
   * @stateful
   * @req REQ-PLUG-030
   * @req REQ-PLUG-039
   */
  handleConnection(socket: ClientSocketPort): void;
}

/**
 * POSIX 客户端 socket 注册表（REQ-PLUG-010；上限 64）。
 * @req REQ-PLUG-010
 */
export interface ClientRegistryPort {
  /**
   * 登记 socket（超过容量时静默不登记；关闭时少唤醒一个 worker）。
   * @thread accept worker
   * @units 无单位
   * @ownership socket 仍归 worker
   * @contract 容量 64；超出静默不登记（仅影响 shutdown 唤醒，CLEANUP-06）
   * @stateful
   * @req REQ-PLUG-010
   */
  register(socket: ClientSocketPort): void;

  /**
   * 注销登记（worker 收尾时调用）。
   * @thread worker 线程
   * @units 无单位
   * @ownership 仅移除登记，不 close
   * @contract 未登记时 no-op
   * @stateful
   * @req REQ-PLUG-010
   */
  unregister(socket: ClientSocketPort): void;

  /**
   * 对所有登记 socket 调 shutdownBoth()（唤醒阻塞中的 worker）。
   * @thread shutdown 线程
   * @units 无单位
   * @ownership 不关闭 socket（worker 自己 close）
   * @contract 对每个登记 socket 调 shutdownBoth；不 close
   * @stateful
   * @req REQ-PLUG-010
   */
  shutdownAll(): void;
}

/**
 * WebSocket 握手编解码（REQ-PLUG-030）。
 * @req REQ-PLUG-030
 */
export interface WebSocketHandshakeCodec {
  /**
   * 计算 Sec-WebSocket-Accept。
   * @thread 客户端 worker
   * @units 无单位
   * @ownership key 借用；返回新字符串
   * @contract 必须与 RFC 6455 样例逐字节一致（key 'dGhlIHNhbXBsZSBub25jZQ==' → 's3pPLMBiTxaQ9kYGzzhZRbK+xOo='）。
   * @pure
   * @req REQ-PLUG-030
   */
  computeAcceptKey(key: string): string;

  /**
   * 从原始请求头文本提取 key（子串扫描；大小写敏感；跳过冒号后空格；最多 60 字节）。
   * @thread 客户端 worker
   * @units 无单位（返回的 key 最长 60 字节）
   * @ownership 返回新字符串或 null
   * @contract 子串扫描 "Sec-WebSocket-Key:"（大小写敏感）；无 key 返回 null
   * @pure
   * @req REQ-PLUG-030
   */
  parseKey(rawHeaderText: string): string | null;
}

/**
 * 客户端帧解码结果（REQ-PLUG-033 的穷举状态）。
 * @req REQ-PLUG-032
 * @req REQ-PLUG-033
 */
export type ClientFrameDecodeResult =
  | { readonly kind: 'text'; readonly payload: string }
  | { readonly kind: 'ping' }
  | { readonly kind: 'binary' }
  | { readonly kind: 'other'; readonly opcode: number }
  | { readonly kind: 'close' }
  | { readonly kind: 'invalid'; readonly reason: 'length-64-rejected' | 'too-large' | 'read-failed' };

/**
 * WS 帧编解码（REQ-PLUG-032/033）。
 * @req REQ-PLUG-031
 * @req REQ-PLUG-032
 * @req REQ-PLUG-033
 */
export interface WebSocketFrameCodec {
  /**
   * 编码服务端 text 帧（FIN=1、opcode=1、不 mask；长度分级 7/16/64-bit）。
   * @thread 客户端 worker
   * @units payload 为 JSON 字节（返回 Bytes）
   * @ownership payload 借用；返回新 Bytes
   * @contract FIN=1、opcode=1、不 mask；长度分级 <126/126/<65536/127
   * @pure
   * @req REQ-PLUG-031
   * @req REQ-PLUG-032
   * @req REQ-PLUG-033
   */
  encodeServerTextFrame(payload: JsonText): Bytes;

  /**
   * 阻塞解码一个客户端帧（读取 header/payload，含 mask 处理）。
   * @thread 客户端 worker
   * @units 无单位
   * @ownership socket 借用（该 worker 独占）；返回新对象
   * @contract len==127 → invalid('length-64-rejected')；len>4096 → invalid('too-large')；
   *            读取失败/超时 → invalid('read-failed')；opcode 8 → close；opcode 1 → text；
   *            其它 opcode → 对应 kind（连接保持）。
   * @pure
   * @req REQ-PLUG-031
   * @req REQ-PLUG-032
   * @req REQ-PLUG-033
   */
  decodeClientFrame(socket: ClientSocketPort): ClientFrameDecodeResult;
}

/**
 * 入站 press 命令（REQ-PLUG-034；来自 WS text 帧的非严格 JSON 子串解析）。
 * @req REQ-PLUG-034
 */
export interface InboundPressCommand {
  /** 提取出的 mix 文本（≤31 字节；可能为未知/大小写错误的名字）。 */
  readonly rawMixText: string;
  /** 'hold' 字段解析出的值（0 表示缺失/为 0/非数字；夹取由 PressScheduler 负责）。 @units ms */
  readonly requestedHoldMs: number;
}

/**
 * press 命令解析器（REQ-PLUG-034）。
 * @req REQ-PLUG-034
 */
export interface PressCommandParser {
  /**
   * 从 text payload 解析 press/hold。
   * @thread 客户端 worker
   * @units 无单位
   * @ownership payload 借用；返回新对象或 null（无 "press" 字段/无引号）
   * @contract 子串扫描而非 JSON 解析：'{"press":123}' → null；"hold" 无冒号 → 0；
   *            mix 逐字符复制到 31 字节截断；区分大小写。
   * @pure
   * @req REQ-PLUG-034
   */
  parse(payload: string): InboundPressCommand | null;
}

/**
 * WebSocket 客户端 worker（REQ-PLUG-031/033/034/060）。
 * @req REQ-PLUG-031
 * @req REQ-PLUG-033
 */
export interface WebSocketClientWorker {
  /**
   * 运行一个 WS 客户端直到断开/服务停止。
   * @thread 专属 worker 线程
   * @units 推流间隔见 deps.pushIntervalMs（16ms）
   * @ownership socket 归 worker（结束时 close）；deps 借用
   * @contract 每轮：poll 入站帧 → 若 press 命令交给 scheduler → 编码 state 帧 → 发送 →
   *            sleep(pushIntervalMs)；发送失败/close/invalid → 结束；服务 running=false → 结束。
   *            禁止无 sleep 忙循环；异常不得杀进程（SIGPIPE 安全由 socket 端口保证）。
   * @stateful
   * @req REQ-PLUG-031
   * @req REQ-PLUG-033
   */
  run(socket: ClientSocketPort, deps: WebSocketClientWorkerDeps): void;
}

/**
 * WS worker 依赖（组合根注入）。
 * @req REQ-PLUG-031
 * @req REQ-PLUG-033
 * @req REQ-PLUG-035
 */
export interface WebSocketClientWorkerDeps {
  readonly state: PluginStateProvider;
  readonly scheduler: PressScheduler;
  readonly frames: WebSocketFrameCodec;
  readonly parser: PressCommandParser;
  readonly logger: PluginLogger;
  readonly sleeper: SleeperPort;
  readonly clock: MonotonicClock;
  /** 推流间隔（16ms ≈ 62.5Hz 理论、实测 ~60Hz）。 @units ms */
  readonly pushIntervalMs: number;
}

/* ==========================================================================
 * 6. 输入面：semantical 设备、53 mix、press/hold 时序（REQ-PLUG-034/035/040..043）
 * ========================================================================== */

/**
 * 53 个 semantical mix 名称（顺序 = input_index；REQ-PLUG-041）。
 * @req REQ-PLUG-041
 */
export type InputMixName =
  | 'engine' | 'engineelect' | 'ignitionon' | 'ignitionoff' | 'ignitionstrt'
  | 'light' | 'lighton' | 'lightoff' | 'lightpark' | 'hblight'
  | 'lblinker' | 'rblinker' | 'flasher4way' | 'wipers' | 'wipersback'
  | 'wipers0' | 'wipers1' | 'wipers2' | 'wipers3' | 'wipers4'
  | 'cruiectrl' | 'cruiectrlinc' | 'cruiectrldec' | 'cruiectrlres'
  | 'parkingbrake' | 'handbrake' | 'horn' | 'airhorn' | 'beacon' | 'cabinlight'
  | 'parking_cams' | 'infotainment' | 'navmap'
  | 'cam1' | 'cam2' | 'cam3' | 'cam4' | 'cam5' | 'cam6' | 'camcycle'
  | 'radiotoggle' | 'radionext' | 'radioprev' | 'screenshot'
  | 'lwinopen' | 'lwinclose' | 'rwinopen' | 'rwinclose' | 'quickpark' | 'showmirrors'
  | 'activate' | 'radioup' | 'radiodown';

/**
 * mix 的按压行为类别（用于文档/测试；游戏实际语义由 controls.sii 绑定决定）。
 * @req REQ-PLUG-042
 */
export type InputMixHoldMode = 'toggle' | 'momentary' | 'cycle' | 'hold-to-activate' | 'unknown';

/**
 * 单个 mix 的规格。
 * @req REQ-PLUG-042
 */
export interface InputMixSpec {
  readonly name: InputMixName;
  /** 设备显示名（当前 = name，REQ-PLUG-040）。 */
  readonly displayName: string;
  /** 语义说明（中文；标 * 的条目待 P2 Q1 用真实 controls.sii/游戏内确认）。 */
  readonly semantics: string;
  readonly holdMode: InputMixHoldMode;
}

/**
 * 53 mix 表（顺序 = input_index；P4 照抄）。
 * @req REQ-PLUG-041
 * @req REQ-PLUG-042
 */
export const INPUT_MIXES: readonly InputMixSpec[] = [
  { name: 'engine', displayName: 'engine', semantics: '发动机开关', holdMode: 'toggle' },
  { name: 'engineelect', displayName: 'engineelect', semantics: '电路/电瓶开关', holdMode: 'toggle' },
  { name: 'ignitionon', displayName: 'ignitionon', semantics: '点火开关 on', holdMode: 'momentary' },
  { name: 'ignitionoff', displayName: 'ignitionoff', semantics: '点火开关 off', holdMode: 'momentary' },
  { name: 'ignitionstrt', displayName: 'ignitionstrt', semantics: '起动机（Start）', holdMode: 'hold-to-activate' },
  { name: 'light', displayName: 'light', semantics: '灯光模式/近光切换', holdMode: 'toggle' },
  { name: 'lighton', displayName: 'lighton', semantics: '近光灯开', holdMode: 'momentary' },
  { name: 'lightoff', displayName: 'lightoff', semantics: '近光灯关', holdMode: 'momentary' },
  { name: 'lightpark', displayName: 'lightpark', semantics: '驻车灯切换', holdMode: 'toggle' },
  { name: 'hblight', displayName: 'hblight', semantics: '远光灯切换', holdMode: 'toggle' },
  { name: 'lblinker', displayName: 'lblinker', semantics: '左转向灯切换', holdMode: 'toggle' },
  { name: 'rblinker', displayName: 'rblinker', semantics: '右转向灯切换', holdMode: 'toggle' },
  { name: 'flasher4way', displayName: 'flasher4way', semantics: '双闪切换', holdMode: 'toggle' },
  { name: 'wipers', displayName: 'wipers', semantics: '雨刷升档', holdMode: 'cycle' },
  { name: 'wipersback', displayName: 'wipersback', semantics: '雨刷降档', holdMode: 'cycle' },
  { name: 'wipers0', displayName: 'wipers0', semantics: '雨刷 0 档', holdMode: 'momentary' },
  { name: 'wipers1', displayName: 'wipers1', semantics: '雨刷 1 档', holdMode: 'momentary' },
  { name: 'wipers2', displayName: 'wipers2', semantics: '雨刷 2 档', holdMode: 'momentary' },
  { name: 'wipers3', displayName: 'wipers3', semantics: '雨刷 3 档', holdMode: 'momentary' },
  { name: 'wipers4', displayName: 'wipers4', semantics: '雨刷 4 档', holdMode: 'momentary' },
  { name: 'cruiectrl', displayName: 'cruiectrl', semantics: '定速巡航开关', holdMode: 'toggle' },
  { name: 'cruiectrlinc', displayName: 'cruiectrlinc', semantics: '巡航速度 +', holdMode: 'momentary' },
  { name: 'cruiectrldec', displayName: 'cruiectrldec', semantics: '巡航速度 −', holdMode: 'momentary' },
  { name: 'cruiectrlres', displayName: 'cruiectrlres', semantics: '巡航恢复', holdMode: 'momentary' },
  { name: 'parkingbrake', displayName: 'parkingbrake', semantics: '驻车制动切换', holdMode: 'toggle' },
  { name: 'handbrake', displayName: 'handbrake', semantics: '手刹/挂车制动 (*)', holdMode: 'toggle' },
  { name: 'horn', displayName: 'horn', semantics: '喇叭', holdMode: 'momentary' },
  { name: 'airhorn', displayName: 'airhorn', semantics: '气喇叭', holdMode: 'momentary' },
  { name: 'beacon', displayName: 'beacon', semantics: '警示灯切换', holdMode: 'toggle' },
  { name: 'cabinlight', displayName: 'cabinlight', semantics: '驾驶室灯 (*)', holdMode: 'toggle' },
  { name: 'parking_cams', displayName: 'parking_cams', semantics: '驻车摄像头 (*)', holdMode: 'toggle' },
  { name: 'infotainment', displayName: 'infotainment', semantics: '信息娱乐屏 (*)', holdMode: 'toggle' },
  { name: 'navmap', displayName: 'navmap', semantics: '导航地图 (*)', holdMode: 'toggle' },
  { name: 'cam1', displayName: 'cam1', semantics: '相机 1', holdMode: 'momentary' },
  { name: 'cam2', displayName: 'cam2', semantics: '相机 2', holdMode: 'momentary' },
  { name: 'cam3', displayName: 'cam3', semantics: '相机 3', holdMode: 'momentary' },
  { name: 'cam4', displayName: 'cam4', semantics: '相机 4', holdMode: 'momentary' },
  { name: 'cam5', displayName: 'cam5', semantics: '相机 5', holdMode: 'momentary' },
  { name: 'cam6', displayName: 'cam6', semantics: '相机 6', holdMode: 'momentary' },
  { name: 'camcycle', displayName: 'camcycle', semantics: '循环切换相机', holdMode: 'momentary' },
  { name: 'radiotoggle', displayName: 'radiotoggle', semantics: '收音机开关', holdMode: 'toggle' },
  { name: 'radionext', displayName: 'radionext', semantics: '下一电台', holdMode: 'momentary' },
  { name: 'radioprev', displayName: 'radioprev', semantics: '上一电台', holdMode: 'momentary' },
  { name: 'screenshot', displayName: 'screenshot', semantics: '截图', holdMode: 'momentary' },
  { name: 'lwinopen', displayName: 'lwinopen', semantics: '左车窗开（按住）', holdMode: 'hold-to-activate' },
  { name: 'lwinclose', displayName: 'lwinclose', semantics: '左车窗关（按住）', holdMode: 'hold-to-activate' },
  { name: 'rwinopen', displayName: 'rwinopen', semantics: '右车窗开（按住）', holdMode: 'hold-to-activate' },
  { name: 'rwinclose', displayName: 'rwinclose', semantics: '右车窗关（按住）', holdMode: 'hold-to-activate' },
  { name: 'quickpark', displayName: 'quickpark', semantics: '快速驻车 (*)', holdMode: 'momentary' },
  { name: 'showmirrors', displayName: 'showmirrors', semantics: '显示后视镜', holdMode: 'momentary' },
  { name: 'activate', displayName: 'activate', semantics: '游戏 Enter 交互（交付/加油/修理/睡觉）', holdMode: 'hold-to-activate' },
  { name: 'radioup', displayName: 'radioup', semantics: '音量 +', holdMode: 'momentary' },
  { name: 'radiodown', displayName: 'radiodown', semantics: '音量 −', holdMode: 'momentary' },
];

/**
 * press 夹取策略（REQ-PLUG-034/042）。
 * @req REQ-PLUG-042
 */
export interface PressPolicy {
  /** hold 缺失/0 时使用的时长（120ms）。 @units ms */
  readonly defaultHoldMs: number;
  /** hold 上限（6000ms）。 @units ms */
  readonly maxHoldMs: number;
  /** 入站 mix 文本最大字节数（31）。 @units bytes */
  readonly mixNameMaxBytes: number;
}

/**
 * @req REQ-PLUG-042
 */
export declare const PRESS_POLICY: Readonly<PressPolicy>;

/**
 * press 队列结果（供断言与日志；REQ-PLUG-034）。
 * @req REQ-PLUG-034
 */
export interface PressQueueOutcome {
  /** 是否命中 53 mix 名称（区分大小写精确匹配）。 */
  readonly accepted: boolean;
  /** 命中时的 input_index（0..52）；未命中 null。 */
  readonly mixIndex: number | null;
  /** 实际生效的 hold（夹取后；未命中时为 0）。 @units ms */
  readonly effectiveHoldMs: number;
}

/**
 * press 调度器（REQ-PLUG-034/035；线程安全：原子写 hold-until 表）。
 * @req REQ-PLUG-034
 * @req REQ-PLUG-035
 */
export interface PressScheduler {
  /**
   * 处理一个 press/hold 命令。
   * @thread 客户端 worker（任意多个并发）
   * @units requestedHoldMs 为 ms
   * @ownership 参数借用；返回结果值
   * @contract hold 0/缺失 → 120；>6000 → 6000；命中 mix → 原子设置该 mix 到期时刻
   *            （nowMonotonicMs + 有效 hold），重复 press 覆盖到期时刻；未命中只返回 accepted=false
   *            （调用方负责日志 press-unknown-mix）；不得阻塞。
   * @stateful
   * @req REQ-PLUG-034
   * @req REQ-PLUG-035
   */
  queuePress(rawMixText: string, requestedHoldMs: number): PressQueueOutcome;
}

/**
 * 输入轮询结果（REQ-PLUG-035）。
 * @req REQ-PLUG-035
 */
export type InputPollOutcome =
  | { readonly kind: 'event'; readonly inputIndex: number; readonly valueBool: boolean }
  | { readonly kind: 'not-found' };

/**
 * semantical 输入设备（REQ-PLUG-040..043；与 SDK 的接口面）。
 * @req REQ-PLUG-040
 * @req REQ-PLUG-043
 * @req REQ-PLUG-081
 */
export interface SemanticalInputDevice {
  /**
   * 生成注册描述（name='ats_codriver'、displayName='ATS Co Driver'、type=semantical、53 bool inputs）。
   * @thread input init 线程
   * @units 无单位
   * @ownership 返回新对象（inputs 为 INPUT_MIXES 顺序）
   * @contract name='ats_codriver'、displayName='ATS Co Driver'、type=semantical、53 bool inputs；displayName 不含 '-'
   * @pure
   * @req REQ-PLUG-040
   * @req REQ-PLUG-043
   * @req REQ-PLUG-081
   */
  describeDevice(): ScsInputDeviceDescriptor;

  /**
   * 轮询本帧输入事件（SDK 会反复调用直到 not-found）。
   * @thread 游戏主线程（SDK callback；必须快速）
   * @units frameFlags 为位掩码；nowMonotonicMs 为单调毫秒
   * @ownership 返回纯值对象
   * @contract firstInFrame 置位时从 index 0 重新扫描；down = holdUntil > now（严格大于）；
   *            状态变化或 firstAfterActivation 时返回一个事件（升序扫描），否则 not-found。
   * @stateful
   * @req REQ-PLUG-040
   * @req REQ-PLUG-043
   * @req REQ-PLUG-081
   */
  poll(frameFlags: ScsInputEventFlags, nowMonotonicMs: MonotonicMillis): InputPollOutcome;

  /**
   * 查询某 mix 的下次到期时刻（测试/调试用；生产可不用）。
   * @thread 任意
   * @units 返回单调毫秒；0 表示未按下
   * @ownership 无
   * @contract down = holdUntil > now（严格大于）；mixIndex 0..52，越界返回 0
   * @stateful
   * @req REQ-PLUG-040
   * @req REQ-PLUG-043
   * @req REQ-PLUG-081
   */
  holdUntil(mixIndex: number): MonotonicMillis;
}

/* ==========================================================================
 * 7. 错误模型与降级（REQ-PLUG-007/053/091 与全部错误路径）
 * ========================================================================== */

/**
 * 插件内部错误码（用于日志/测试断言；与 SDK 返回码区分）。
 * @req REQ-PLUG-007
 * @req REQ-PLUG-053
 */
export type PluginErrorCode =
  | 'unsupported-telemetry-version'
  | 'unsupported-input-version'
  | 'log-open-failed'
  | 'server-socket-create-failed'
  | 'server-bind-failed'
  | 'server-listen-failed'
  | 'server-accept-thread-spawn-failed'
  | 'server-snapshot-thread-spawn-failed'
  | 'client-thread-spawn-failed'
  | 'channel-register-failed'
  | 'event-register-failed'
  | 'input-device-register-failed'
  | 'static-file-not-found'
  | 'path-traversal-rejected'
  | 'client-frame-length-64-rejected'
  | 'client-frame-too-large'
  | 'client-frame-read-failed'
  | 'press-mix-unknown'
  | 'press-mix-parse-missing'
  | 'port-already-in-use'
  | 'client-registry-full'
  | 'config-capacity-exceeded'
  | 'log-write-failed';

/**
 * 错误对象（语言中立；Go: error 实现/结构体）。
 * @req REQ-PLUG-007
 */
export interface PluginError {
  readonly code: PluginErrorCode;
  /** 人类可读消息（英文或日文? 统一英文短句，不进入线上协议）。 */
  readonly message: string;
  /** 平台错误码（若来自 socket/bind/accept）。 */
  readonly osErrorCode: OsErrorCode | null;
  /** 附加数据（如 channel 名、mix 名）。 */
  readonly detail: string | null;
}

/**
 * 初始化期降级（init 仍返回 ok，但功能受限；REQ-PLUG-007）。
 * @req REQ-PLUG-007
 * @req REQ-PLUG-053
 */
export type PluginDegradation =
  | { readonly kind: 'server-socket-create-failed'; readonly osErrorCode: OsErrorCode }
  | { readonly kind: 'server-bind-failed'; readonly osErrorCode: OsErrorCode }
  | { readonly kind: 'server-accept-thread-spawn-failed' }
  | { readonly kind: 'server-snapshot-thread-spawn-failed' }
  | { readonly kind: 'channel-register-failed'; readonly channel: TelemetryChannelName; readonly resultCode: ScsResultCode }
  | { readonly kind: 'log-open-failed' }
  | { readonly kind: 'input-device-register-failed'; readonly resultCode: ScsResultCode };

/**
 * 运行时状态（可观测性/测试；REQ-PLUG-007/093）。
 * @req REQ-PLUG-007
 * @req REQ-PLUG-053
 */
export interface PluginRuntimeStatus {
  readonly telemetryInitialized: boolean;
  readonly inputInitialized: boolean;
  readonly serverRunning: boolean;
  /** 当前登记客户端数（POSIX 注册表口径；0..64）。 */
  readonly registeredClients: number;
  readonly degradations: readonly PluginDegradation[];
}

/**
 * 运行时状态提供者（供 harness/诊断/测试断言；非线上协议）。
 * @req REQ-PLUG-007
 * @req REQ-PLUG-053
 */
export interface PluginRuntimeStatusProvider {
  /**
   * @thread 任意 @units 无单位 @ownership 返回新对象（copied）
   * @contract 反映当前 init/running/registeredClients/degradations 快照
   * @stateful
   * @req REQ-PLUG-007
   * @req REQ-PLUG-053
   */
  status(): PluginRuntimeStatus;
}

/* ==========================================================================
 * 8. 插件组合根（把上面各面组合成一个可实例化对象；P4 的 Go struct 对照）
 * ========================================================================== */

/**
 * 插件实例依赖（全部由平台适配层/测试替身提供）。
 * @req REQ-PLUG-001
 */
export interface CodriverPluginDeps {
  readonly traits: PlatformTraits;
  readonly clock: MonotonicClock;
  readonly wallClock: WallClock;
  readonly sleeper: SleeperPort;
  readonly env: EnvironmentPort;
  readonly fs: FileSystemPort;
  readonly sockets: TcpListenerFactoryPort;
  readonly network: NetworkRuntimePort;
  readonly spawner: WorkerSpawnerPort;
  readonly workers: WorkerCounterPort;
  readonly crypto: WebSocketCryptoPort;
  /** SDK 端口（init 时注入；未 init 时为 null）。 */
  readonly sdk: ScsSdkPorts;
}

/** 插件组合接口（一个实现同时提供 SDK 入口、state、HTTP/WS、输入、日志、状态）。
 *  Go 侧建议：一个 struct 实现全部接口（或按面拆分 interface + 组合 struct）。
 * @req REQ-PLUG-001
 * @req REQ-PLUG-005
 */
export interface CodriverPlugin
  extends ScsPlugin,
    PluginStateProvider,
    TelemetryEventSink,
    PressScheduler,
    SemanticalInputDevice,
    PluginRuntimeStatusProvider,
    PluginLogServiceContract {
  /** 进程级单例的日志服务（打开时机 REQ-PLUG-006）。 */
  readonly logger: PluginLogger;
  /** HTTP/WS 服务器生命周期。 */
  readonly httpServer: PluginHttpServer;
}

/* ==========================================================================
 * 9. 边界接口：构建/安装/消费方契约（REQ-PLUG-070..082）
 *    这些接口不由插件运行时实现；由 launcher/platform/server/web 侧实现/消费。
 *    保留在 plugin.ts 是为了让 P4/P6 能机械对照插件域的全部外部契约。
 * ========================================================================== */

/**
 * 插件产物名（REQ-PLUG-070/072）。
 * @req REQ-PLUG-063
 * @req REQ-PLUG-070
 * @req REQ-PLUG-071
 */
export type PluginArtifactName = 'ats_codriver.dll' | 'ats_codriver.dylib';

/**
 * 插件产物规格（构建/打包侧实现）。
 * @req REQ-PLUG-070
 * @req REQ-PLUG-071
 */
export interface PluginArtifactSpec {
  /**
   * @thread 构建/安装线程 @units 无单位
   * @ownership 返回常量字符串
   * @contract Windows 'ats_codriver.dll'；macOS 'ats_codriver.dylib'（REQ-PLUG-070/072）
   * @stateful
   * @req REQ-PLUG-070
   * @req REQ-PLUG-071
   */
  artifactName(os: OperatingSystem): PluginArtifactName;
  /**
   * @units 路径 @ownership 返回新字符串
   * @thread 构建/安装线程
   * @contract Windows <gameDir>/bin/win_x64/plugins；macOS <gameDir>/American Truck Simulator.app/Contents/MacOS/plugins
   * @stateful
   * @req REQ-PLUG-070
   * @req REQ-PLUG-071
   */
  installDir(gameDir: string, os: OperatingSystem): string;
  /**
   * @units 路径 @ownership 返回新字符串
   * @thread 构建/安装线程
   * @contract installDir + artifactName
   * @stateful
   * @req REQ-PLUG-070
   * @req REQ-PLUG-071
   */
  installPath(gameDir: string, os: OperatingSystem): string;
  /** 必须导出的符号（顺序无关）：4 个 SDK 入口。 */
  readonly requiredExports: readonly string[];
}

/**
 * 安装结果分类（REQ-PLUG-072/073）。
 * @req REQ-PLUG-072
 * @req REQ-PLUG-073
 * @req REQ-PLUG-074
 */
export type InstallOutcomeKind =
  | 'installed'
  | 'already-installed'
  | 'game-running'
  | 'permission-denied'
  | 'failed';

/**
 * @req REQ-PLUG-072
 * @req REQ-PLUG-073
 * @req REQ-PLUG-074
 */
export interface InstallOutcome {
  readonly kind: InstallOutcomeKind;
  /** 安装/目标路径（失败时可能为 null）。 */
  readonly installedPath: string | null;
  /** 失败/提示消息（用户可见文案，属于 launcher 域）。 */
  readonly message: string | null;
}

/**
 * 插件安装后处理（launcher/platform 实现；REQ-PLUG-071/072/073/074）。
 * @req REQ-PLUG-051
 * @req REQ-PLUG-072
 * @req REQ-PLUG-073
 * @req REQ-PLUG-074
 */
export interface PluginInstallerPort {
  /**
   * 安装插件（hash 相同则 already-installed；不同则覆盖）。
   * @thread launcher 主流程线程
   * @units 无单位
   * @ownership 参数借用；返回结果值
   * @contract macOS：复制后 xattr 去 quarantine + codesign -f -s -（best-effort）；
   *            记录到 plugin-paths.txt（去重、大小写不敏感）；错误分类见 InstallOutcomeKind。
   * @stateful
   * @req REQ-PLUG-051
   * @req REQ-PLUG-072
   * @req REQ-PLUG-073
   * @req REQ-PLUG-074
   */
  install(sourcePluginPath: string, gameDir: string, os: OperatingSystem): InstallOutcome;

  /**
   * 对安装副本做平台后处理（macOS quarantine/codesign；Windows no-op）。
   * @thread 安装线程
   * @units 无单位
   * @ownership 无
   * @contract macOS xattr 去 quarantine + codesign -f -s -（best-effort）；Windows no-op
   * @stateful
   * @req REQ-PLUG-051
   * @req REQ-PLUG-072
   * @req REQ-PLUG-073
   * @req REQ-PLUG-074
   */
  finalizeInstalledCopy(installedPath: string, os: OperatingSystem): void;

  /**
   * 把安装路径追加到 plugin-paths.txt（去重）。
   * @thread 安装线程
   * @units 路径（换行符由 os 决定）
   * @ownership 无
   * @contract 追加到 plugin-paths.txt；去重且大小写不敏感；POSIX LF / Windows CRLF
   * @stateful
   * @req REQ-PLUG-051
   * @req REQ-PLUG-072
   * @req REQ-PLUG-073
   * @req REQ-PLUG-074
   */
  recordInstalledPath(path: string, os: OperatingSystem): boolean;
}

/**
 * controls.sii semantical 绑定修补（launcher/platform 实现；REQ-PLUG-081）。
 * @req REQ-PLUG-081
 */
export interface ControlsSemanticalPatcherPort {
  /**
   * 确保给定 controls 文件里 53 个 mix 的绑定含 'semantical.<mix>?0'。
   * @thread launcher 主流程线程（游戏关闭时）
   * @units 无单位（返回修补条数）
   * @ownership 文件内容由实现读写；调用方持有路径
   * @contract 首次修改前备份 '<file>.codriver-backup'；非 SiiNunit 文本跳过；游戏运行中跳过。
   * @stateful
   * @req REQ-PLUG-081
   */
  ensureSemanticalBindings(controlsFilePath: string): SemanticalPatchResult;
}

/**
 * @req REQ-PLUG-081
 */
export interface SemanticalPatchResult {
  readonly changedBindings: number;
  readonly skippedReason: 'file-missing' | 'not-sii-text' | 'game-running' | null;
}

/**
 * Co-Driver server 侧对插件的客户端契约（SRV 实现；REQ-PLUG-080）。
 * @req REQ-PLUG-080
 */
export interface ServerPluginClientPort {
  /**
   * 连接 ws://127.0.0.1:25555/ws（无自定义 header/Origin）。
   * @thread SRV 事件循环
   * @units 无单位
   * @ownership 无
   * @contract 断开后 2000ms 重连；解析失败的消息忽略。
   * @stateful
   * @req REQ-PLUG-080
   */
  connect(): void;

  /**
   * 收到一条 state 文本帧。
   * @thread WS 回调线程
   * @units 无单位（JSON 文本）
   * @ownership 文本借用（实现需自行复制所需字段）
   * @contract 解析失败静默忽略；字段读取规则见 REQ-PLUG-080。
   * @stateful
   * @req REQ-PLUG-080
   */
  onStateText(jsonText: JsonText): void;

  /**
   * 发送 press 命令（hold 0/缺失时省略字段）。
   * @thread SRV 事件循环
   * @units holdMs 为 ms（SRV 侧夹取 0..6000）
   * @ownership 无；未连接返回 false
   * @contract 未连接返回 false；hold=0 时序列化省略该字段
   * @stateful
   * @req REQ-PLUG-080
   */
  sendPress(command: InboundPressCommand): boolean;
}

/** WEB 仪表盘 → SRV 的 press/action 转发契约（WEB/SRV 实现；REQ-PLUG-082）。
 * @req REQ-PLUG-082
 * @cleanup REQ-PLUG-CLEANUP-08
 *  注意：插件没有 HTTP /input 端点（CLEANUP-08）；press 只经 SRV WS 转发到插件 WS。 */
export interface WebPressRelayPort {
  /**
   * 处理一条仪表盘消息（{"press","hold"} 或 {"action":"engine"|"refuel"}）。
   * @thread SRV WS 回调线程
   * @units hold 为 ms
   * @ownership 文本借用
   * @contract 非对象/无 press/action 消息忽略；press 转发为插件帧。
   * @stateful
   * @req REQ-PLUG-082
   */
  handleDashboardText(jsonText: JsonText): void;
}

/* ==========================================================================
 * 10. 全局常量表（REQ-PLUG §1；P4 逐项复制为 Go 常量）
 * ========================================================================== */

/**
 * 插件运行期常量（全部为不可变数值；单位见注释）。
 * @req REQ-PLUG-001
 * @req REQ-PLUG-090
 * @req REQ-PLUG-091
 * @req REQ-PLUG-093
 */
export declare const PLUGIN_CONSTANTS: Readonly<{
  /** 固定监听端口（以 protocol.PLUGIN_PROTOCOL_LIMITS 为准）。 */
  readonly port: typeof PLUGIN_PROTOCOL_LIMITS.port;
  /** 仅环回地址（以 protocol.PLUGIN_PROTOCOL_LIMITS 为准）。 */
  readonly bindAddress: typeof PLUGIN_PROTOCOL_LIMITS.bindAddress;
  /** listen backlog。 */
  readonly listenBacklog: 16;
  /** 服务端推流间隔。@units ms */
  readonly wsPushIntervalMs: typeof PLUGIN_PROTOCOL_LIMITS.wsPushIntervalMs;
  /** 1Hz snapshot 周期。@units ms */
  readonly snapshotIntervalMs: typeof PLUGIN_PROTOCOL_LIMITS.snapshotIntervalMs;
  /** snapshot 线程睡眠切片。@units ms */
  readonly snapshotSliceMs: 100;
  /** press 缺省 hold。@units ms */
  readonly defaultHoldMs: 120;
  /** press 最大 hold。@units ms */
  readonly maxHoldMs: 6000;
  /** configuration 存储槽位。 */
  readonly maxConfigurations: 24;
  /** configuration id 最大字节。@units bytes */
  readonly configIdMaxBytes: 63;
  /** gameplay 事件上限。 */
  readonly maxGameplayEvents: 20;
  /** 入站 WS 帧最大字节。@units bytes */
  readonly maxClientFrameBytes: typeof PLUGIN_PROTOCOL_LIMITS.wsInboundMaxPayloadBytes;
  /** 入站 mix 文本最大字节。@units bytes */
  readonly mixNameMaxBytes: 31;
  /** POSIX 客户端注册表容量。 */
  readonly clientRegistryCapacity: 64;
  /** shutdown worker 排空上限。@units ms */
  readonly shutdownDrainMs: 1500;
  /** accepted socket 读写超时（POSIX）。@units ms */
  readonly socketReadWriteTimeoutMs: 5000;
  /** listen socket accept 超时（POSIX）。@units ms */
  readonly acceptTimeoutMs: 200;
  /** WS key 最大字节。@units bytes */
  readonly wsKeyMaxBytes: typeof PLUGIN_PROTOCOL_LIMITS.wsKeyMaxBytes;
  /** HTTP 请求头缓冲。@units bytes */
  readonly requestHeaderMaxBytes: typeof PLUGIN_PROTOCOL_LIMITS.requestHeaderMaxBytes;
  /** HTTP URL 解析上限。@units bytes */
  readonly urlMaxBytes: typeof PLUGIN_PROTOCOL_LIMITS.urlMaxBytes;
  /** 静态路径缓冲上限（超长静默截断，CLEANUP-05）。@units bytes */
  readonly staticPathMaxBytes: typeof PLUGIN_PROTOCOL_LIMITS.staticPathMaxBytes;
  /** 静态文件读取块。@units bytes */
  readonly staticChunkBytes: typeof PLUGIN_PROTOCOL_LIMITS.staticChunkBytes;
  /** POSIX 用户数据根缓冲。@units bytes */
  readonly logRootCapPosix: 2048;
  /** Windows 用户数据根缓冲。@units bytes */
  readonly logRootCapWindows: 260;
  /** WS 握手 GUID（RFC 6455）。 */
  readonly websocketGuid: '258EAFA5-E914-47DA-95CA-C5AB0DC85B11';
  /** WS accept 样例（P3 黄金断言）。 */
  readonly websocketSampleKey: 'dGhlIHNhbXBsZSBub25jZQ==';
  readonly websocketSampleAccept: 's3pPLMBiTxaQ9kYGzzhZRbK+xOo=';
}>;


/* ==========================================================================
 * 11. 策略钩子：CLEANUP 决策点（当前行为 vs 候选修复；P2 评审后固化）
 * ========================================================================== */

/**
 * WebSocket 严格度（CLEANUP-04 决策点；REQ-PLUG-Q4）。
 * @req REQ-PLUG-033
 * @cleanup REQ-PLUG-CLEANUP-04
 */
export type WebSocketStrictnessPolicy =
  /** 当前行为：接受未 mask 客户端帧；不校验 Origin/Version；超大帧直接断开。 */
  | 'legacy-lenient'
  /** 候选：强制 mask/Origin/Version 校验并按 RFC 回 close 帧。 */
  | 'rfc6455-strict';

/**
 * configuration/事件属性大小策略（CLEANUP-03 决策点；REQ-PLUG-Q3）。
 * @req REQ-PLUG-025
 * @cleanup REQ-PLUG-CLEANUP-03
 */
export type ConfigSizePolicy =
  /** 当前行为：不限制（可能放大 state 帧/锁持有时间）。 */
  | { readonly kind: 'unlimited' }
  /** 候选：限制单属性/单帧字节数（P2 建议值）。 */
  | { readonly kind: 'capped'; readonly maxAttributeBytes: number; readonly maxStateFrameBytes: number };

/**
 * 静态文件 URL 长度策略（CLEANUP-05 决策点）。
 * @req REQ-PLUG-037
 * @req REQ-PLUG-092
 * @cleanup REQ-PLUG-CLEANUP-05
 */
export type StaticPathPolicy =
  /** 当前行为：超过 250 字节静默截断。 */
  | { readonly kind: 'truncate-at-250' }
  /** 候选：返回 400/414。 */
  | { readonly kind: 'reject-too-long'; readonly maxBytes: number };

/**
 * 客户端容量策略（CLEANUP-06 决策点）。
 * @req REQ-PLUG-093
 * @cleanup REQ-PLUG-CLEANUP-06
 */
export type ClientCapacityPolicy =
  /** 当前行为：注册表 64（仅影响 shutdown 唤醒，不限制连接数）。 */
  | { readonly kind: 'registry-cap-64' }
  /** 候选：显式连接上限/worker 池。 */
  | { readonly kind: 'max-connections'; readonly limit: number };

/**
 * 输入传输命名（CLEANUP-08）：press 走 WS 文本帧，不存在 HTTP /input。
 * @req REQ-PLUG-034
 * @req REQ-PLUG-082
 */
export type PressCommandTransport = 'websocket-text-frame';

/* ==========================================================================
 * 12. 引用/证据
 * ========================================================================== */

/*
 * - 需求与精确协议：docs/refactor/04-requirements/REQ-PLUG.md（§2 数据契约、§6 算法/格式）。
 * - 测试映射：docs/refactor/04-requirements/TRACEABILITY-PLUG.md（P1 harness 断言/P3 计划 ID）。
 * - 覆盖率证据：docs/refactor/reports/wp-9-plugin.md（行 100%、函数 100%；Windows 64 行 P6 CI 豁免）。
 * - 接口↔REQ↔P1↔P3 映射：docs/refactor/05-interfaces/INTERFACE-MAP-PLUG.md。
 * - 原实现（只读，行号见 REQ 依据列）：src/plugin/codriver.cpp。
 */

/* ==========================================================================
 * 13. Go 机械翻译规则（P4 必须逐条遵守；INTERFACE-MAP §6 给出检查清单）
 * ========================================================================== */

/*
 * 1) 接口 → Go interface：
 *      TypeScript interface X { m(a: A): R }  →  type X interface { M(a A) R }
 *    可选属性/可选返回（T | null）→ (T, bool) 或指针 + 注释；生产接口建议 (T, error) 用于失败路径。
 * 2) readonly 属性 → Go 方法（getter）或导出只读语义字段：
 *      readonly running: boolean  →  Running() bool
 *    结构体字段用不可导出字段 + getter，避免外部改状态（对应 readonly 语义）。
 * 3) 字符串字面量联合（TelemetryChannelName/InputMixName/PluginLogEvent.kind 等）
 *      → 命名类型 + 常量集合 + 校验函数/白名单表：
 *        type TelemetryChannelName string
 *        const ChannelGameTime TelemetryChannelName = "game.time"
 *        func (n TelemetryChannelName) Valid() bool
 * 4) 可辨识联合（ScsValue/ClientFrameDecodeResult/PluginLogEvent/PluginDegradation）
 *      → Go 接口 + 未导出 marker 方法 + 具体 struct（sealed interface 模式）：
 *        type ScsValue interface { isScsValue() }
 *        type ScsBoolValue struct { Value bool }; func (ScsBoolValue) isScsValue() {}
 *    或 “kind 字段 + oneof 结构体”（更简单，P4 选择后必须写进 Go 侧 build tag 说明）。
 * 5) 只读数组 → []T（约定调用方只读；需要防御时拷贝）。
 * 6) Uint8Array → []byte；JsonText → string。
 * 7) 单位别名 → 命名类型（type Metres float64; type GameMinutes float64 ...），
 *    用于机械对照与编译器防混用；接口方法签名使用命名类型。
 * 8) 回调类型 → Go func 类型（ScsChannelCallback 等）；@thread 注释转为 Go doc comment。
 * 9) 常量表（TELEMETRY_CHANNELS/INPUT_MIXES/PLUGIN_CONSTANTS/PRESS_POLICY）
 *      → Go var/const 表，字段逐项对应；禁止手抄少项（P4 用脚本比对数量 43/53/…）。
 * 10) 错误模型：
 *      PluginErrorCode → 命名 string 类型 + const；PluginError → struct（error 实现）。
 *      SDK 返回码保持 int32 常量（SCS_RESULT）。
 * 11) 数据表以本文件为唯一来源：P4 Go 常量表的数量/顺序必须与 TELEMETRY_CHANNELS(43)、
 *      INPUT_MIXES(53) 完全一致（INTERFACE-MAP §6 的自动检查项）。
 * 12) 线程语义：每个方法注释的 @thread 必须原样进入 Go doc；不得引入隐式 goroutine。
 * 13) 生命周期：ScsPlugin 的五个方法在 Go 中通过 cgo 导出（或 C shim）绑定到 SDK ABI；
 *      其余接口内部使用；禁止在导出函数内阻塞/panic 跨越 cgo 边界。
 */
