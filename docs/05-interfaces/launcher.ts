/**
 * ATS Co-Driver — 启动器域接口定义（P2-W2d 初稿 → **P2-W2n 命名与标注规范化**）
 * =====================================================================
 *
 * 状态：P2 接口抽象草案（2026-12-03，app-platform agent）。依据
 *       docs/refactor/04-requirements/REQ-LAUNCH.md（86 条 REQ = 74 legacy + §19 GO-001..012）与 P1-WP6 launcher 测试
 *       （src/packages/apps/codriver/tests/launcher/，4 文件 30 用例）。
 *
 * 目的：
 *   1. 把 REQ-LAUNCH 的 100% 可观察行为抽象为语言中立接口；
 *   2. P2 当前语言（TS）重实现的依据；
 *   3. P3/P4 Go 实现的依据（Go 接口与本文一一对应，映射见 INTERFACE-MAP-LAUNCH.md）；
 *   4. P5/P7 启动器行为对照的检查表（状态 JSON / HTTP 响应 / 进程与文件副作用）。
 *
 * 范围：启动流程编排（5 步状态机）、setup HTTP 服务与页面协议、游戏目录获取、插件安装与
 *       controls 修补触发、地图增量构建与失败重试/报告、语音包下载、server 子进程交接、
 *       错误处理与进程/退出码契约、环境变量与文件数据契约。
 *       不包含：平台动作本身（见 platform.ts）、server 的 HTTP/WS 契约（REQ-UIAPI）、
 *       parser/generator 工具内部行为（REQ-PARSER/REQ-GEN）、构建/安装包（REQ-BUILD）。
 *
 * 语言中立规则（P4 Go 翻译必须机械可对应）：
 *   - 不直接使用 Node 类型；进程/文件/HTTP/睡眠全部通过 capability 接口注入
 *     （Host/InternalHttpServer/HttpFetcher/Delay/LauncherExit 等），Go 侧用 os/exec/net/http 实现。
 *   - 平台差异不在此层用 if(platform) 表达：一律通过 platform.ts 的 PlatformServices /
 *     PlatformCapabilities 组合（Linux 未决策略见 Q-LAUNCH-13 / Q-PLAT-01，标 @pending）。
 *   - 每个声明用 JSDoc 标注：@req（REQ-LAUNCH 编号）、@source（原实现行号 @HEAD 65ff95f）、
 *     @units、@default、@pending、@go（Go 对应名）。
 *   - 错误以 LauncherError + LauncherErrorCode 表达（Go: error + 哨兵 errors.Is）。
 *
 * Go 机械翻译约定：见 platform.ts 文件头（同一套规则）。补充：
 *   | TS                                  | Go                                                       |
 *   |-------------------------------------|----------------------------------------------------------|
 *   | Promise<LauncherOutcome>            | (LauncherOutcome, error)；但“server 退出后进程结束”用 os.Exit |
 *   | 回调订阅 subscribe(fn): LauncherUnsubscribe | 返回 cancel func；或 Go 用 channel/context                   |
 *   | 事件/状态快照                        | struct + mutex + sync.Cond（或带缓冲 channel）              |
 *   | 判别联合 union（kind 字段）          | struct + Kind 枚举 + 可选字段（注释说明组合合法性）          |
 *
 * 并发/重入模型（原实现事实，P2 评审项）：
 *   - 单进程单次启动（无参数）；不做显式单实例锁（仅 /api/connect 探测，Q-LAUNCH-07）。
 *   - setup HTTP 服务与主流程并发：页面轮询状态、POST 触发回调；回调槽为**单槽**
 *     （gameDirPicked/retryRequested，Q-LAUNCH-03/CLEANUP-LAUNCH-004）。Go 版建议改 channel。
 *   - 主流程失败后（setup 已监听时）进程继续存活并让页面展示错误；不自动重试（地图步骤除外）。
 *
 * 命名/标签规范化（task-37 / IF-IDX-06/07/08/09/12/15）：2026-12-03。
 *   - 平台能力类型从 platform.ts import；基础类型（Milliseconds/Nullable/Bytes）从 libs.ts import（不重复声明）；
 *   - 与 map.ts 同名不同义的 UI 进度类型改名：LaunchBuildProgress / LaunchBuildResult（map.ts 保留 Map* 产物状态）；
 *   - 内部 HTTP 传输类型加 Internal* 前缀（避免与 plugin.ts 的 HttpRequest/Response 冲突；protocol.ts 建成后迁入）；
 *   - 与 build.ts 的 ToolRunner 区分：本文件的地图工具执行器命名 MapToolRunner；
 *   - 回调类型 LauncherCallback/LauncherVoidCallback/LauncherUnsubscribe（libs 收敛前临时命名）；
 *   - 本域无坐标类型（@coords 不适用）。
 *   - 依赖方向：launcher.ts → platform.ts（平台能力）+ libs.ts（Milliseconds/Nullable/Bytes）+
 *     protocol.ts（wire/HTTP 类型权威）；不 import 业务域（导航/地图/插件）。
 *
 * 标签覆盖（task-37/task-108 自检，AST 脚本审计）：103 interface / 85 method / 31 type·const·fn：
 *   - @req：接口 103/103、方法 85/85、类型·常量·函数 31/31 = 100%；
 *   - @pure|@stateful：方法 85/85 = 100%（@pure 24 处、@stateful 62 处）；
 *   - @units：47/47 数值方法/属性 = 100%（基础数值别名来自 platform/libs）；
 *   - @coords：本域无坐标类型（显式 N/A）。
 *   - C4（task-108，2026-12-03）：REQ-LAUNCH 86/86 = 100%（补 GO-001..012 @req）。
 *
 * 关联：REQ-LAUNCH.md、TRACEABILITY-LAUNCH.md、INTERFACE-MAP-LAUNCH.md、platform.ts（依赖）、
 *       README.md（接口规范）。
 */

import type { Bytes, Milliseconds, Nullable } from './libs';
import type {
  ByteStream,
  HttpFetcher,
  HttpFetchOptions,
  HttpFetchResponse,
  HttpHeadersView,
  HttpListener as ProtocolHttpListener,
  HttpMethod,
  HttpRequest as ProtocolHttpRequest,
  HttpResponse as ProtocolHttpResponse,
  HttpServer as ProtocolHttpServer,
} from './protocol';
import type {
  ChildHandle,
  Clock,
  ControlsPatchReport,
  Env,
  EpochMilliseconds,
  Fraction,
  Host,
  Log,
  MapBuildPhaseLabel,
  Path,
  Percent,
  PlatformInfo,
  PlatformServices,
  PluginInstallOutcome,
  ProcessRunner,
  ShellOpener,
  UserDataLayout,
  VoicePrefs,
} from './platform';

// ============================================================================
// 0. 基础类型、常量与配置
// ============================================================================

/** 应用版本（状态 JSON 与错误报告共用；单一来源，见 CLEANUP-LAUNCH-011）。@default "1.0.4" @req REQ-LAUNCH-FLOW-001 @go AppVersion  @req REQ-LAUNCH-GO-011 */
export type AppVersion = string;

/** 通用单参回调（launcher 内部；libs 收敛前临时命名，见 IF-IDX 跨域项）。@req REQ-LAUNCH-STATE-003 @go LauncherCallback */
export type LauncherCallback<T> = (arg: T) => void;

/** 无参回调。@req REQ-LAUNCH-STATE-003 @go LauncherVoidCallback */
export type LauncherVoidCallback = () => void;

/** 取消订阅函数（幂等）。@req REQ-LAUNCH-STATE-003 @go LauncherUnsubscribe */
export type LauncherUnsubscribe = LauncherVoidCallback;

/** 启动器配置（由安装布局与环境决定）。@go LauncherConfig @req REQ-LAUNCH-FLOW-001  @req REQ-LAUNCH-GO-001 @req REQ-LAUNCH-GO-009 */
export interface LauncherConfig {
  /** 应用版本（写入 /setup/status.version 与错误报告）。@req REQ-LAUNCH-FLOW-001 @default "1.0.4" */
  readonly version: AppVersion;
  /** 安装目录（server.mjs / tools/ / web/ / plugin/ 的父目录）。@req REQ-LAUNCH-FLOW-003 @go ProgramDir */
  readonly programDir: Path;
  /**
   * 端口：env.CODRIVER_PORT 可解析为非 0 数字 → 该值；否则 8080。
   * @req REQ-LAUNCH-FLOW-002 @default 8080 @go Port
 * @units tcp-port
   */
  readonly port: number;
  /** 环境变量视图（CODRIVER_* 与平台相关变量）。 */
  readonly env: Env;
  /** CODRIVER_NO_PLUGIN：true → 跳过插件安装与 controls 修补。@req REQ-LAUNCH-PLUGIN-001 */
  readonly skipPlugin: boolean;
  /** CODRIVER_NO_BROWSER：true → 不打开浏览器。@req REQ-PLAT-OPEN-001 */
  readonly noBrowser: boolean;
  /** CODRIVER_GAME_DOCS 覆盖；null = 用平台默认。@req REQ-LAUNCH-GAME-004 */
  readonly gameDocsOverride: Nullable<Path>;
  /** 单次运行无限重试地图（原实现行为）；映射 REQ-LAUNCH-MAP-012。 @units count */
  readonly maxMapRetries: Nullable<number>;
}

/** 默认端口（环境变量缺失/非法时的回退值）。@req REQ-LAUNCH-FLOW-002 @go DefaultPort */
export declare const DEFAULT_PORT: 8080;

/** 默认配置读取（从 env 构造 LauncherConfig 各字段的语义）。@go LoadConfig @req REQ-LAUNCH-FLOW-002 */
export interface LauncherConfigLoader {
  /** @req REQ-LAUNCH-FLOW-001 @req REQ-LAUNCH-FLOW-002 @req REQ-LAUNCH-FLOW-003 @go Load @pure */
  load(env: Env, programDir: Path, version: AppVersion): LauncherConfig;
}

/**
 * 延迟能力（1800ms 交接等待；Go: time.Sleep / <-time.After）。
 * 接口化以便 P3/P5 用假时钟驱动。
 * @req REQ-LAUNCH-SERVER-001 @go Delay
 */
export interface Delay {
  /** @units ms @go Sleep @async @stateful @req REQ-LAUNCH-SERVER-001 */
  sleep(millis: number): Promise<void>;
}

/** 进程退出能力（server 子进程退出 → 启动器以同码退出；Go: os.Exit）。@req REQ-LAUNCH-SERVER-004 @req REQ-LAUNCH-SERVER-005 @go Exit  @req REQ-LAUNCH-GO-008 */
export interface LauncherExit {
  /** 立即退出进程（不返回）。code=null → 0。@go Exit @stateful @req REQ-LAUNCH-SERVER-004 @units process-exit-code */
  exit(code: Nullable<number>): never;
}

/** 标准输出写能力（启动横幅与日志行；Go: os.Stdout）。@req REQ-LAUNCH-HOME-002 @go Stdout */
export interface StdoutWriter {
  /** 写一段 UTF-8 文本（实现追加换行由调用方决定）。@go Write @stateful @req REQ-LAUNCH-HOME-002 */
  write(text: string): void;
}

/** 启动器依赖注入集合（Go: main 中组装）。@go LauncherPorts @req REQ-LAUNCH-FLOW-004 */
export interface LauncherPorts {
  /** 宿主能力（env/fs/processes/audio/clock/logger）。 */
  readonly host: Host;
  /** 平台服务（platform.ts 的 PlatformServices）。 */
  readonly platform: PlatformServices;
  /** setup HTTP 传输能力（监听 127.0.0.1:port）。 */
  readonly http: InternalHttpServer;
  /** 出站 HTTP（/api/connect 探测 + 语音下载）。 */
  readonly fetcher: HttpFetcher;
  /** 打开浏览器/文件夹（与 platform.shellOpener 同实现，便于测试替换）。 */
  readonly shell: ShellOpener;
  /** 延迟（1800ms 交接等待）。 */
  readonly delay: Delay;
  /** 进程退出（server 退出传播）。 */
  readonly exit: LauncherExit;
  /** stdout（横幅/日志）。 */
  readonly stdout: StdoutWriter;
}

// ============================================================================
// 1. LauncherStatus — 状态模型（REQ-LAUNCH-STATE-001、REQ-LAUNCH-STATE-002、REQ-LAUNCH-STATE-003、REQ-LAUNCH-STATE-004）
// ============================================================================

/** 五个步骤 id（顺序固定）。@req REQ-LAUNCH-STATE-001 @go StepID */
export type StepId = 'game' | 'plugin' | 'map' | 'voice' | 'server';

/** 步骤状态。@req REQ-LAUNCH-STATE-002 @go StepState */
export type StepState = 'wait' | 'run' | 'ok' | 'skip' | 'warn' | 'fail';

/** 步骤定义（id + 页面文案；固定顺序/固定文案）。@req REQ-LAUNCH-STATE-001 @go StepDefinition */
export interface StepDefinition {
  readonly id: StepId;
  readonly label: string;
}

/** 五步定义常量（顺序 = 渲染顺序；label 为精确英文文案）。@req REQ-LAUNCH-STATE-001 @go StepDefinitions */
export declare const STEP_DEFINITIONS: readonly StepDefinition[];

/** 单步状态（setup 状态 JSON 的 steps 元素）。@req REQ-LAUNCH-STATE-001 @req REQ-LAUNCH-STATE-002 @go StepStatus */
export interface StepStatus {
  readonly id: StepId;
  readonly label: string;
  readonly state: StepState;
  /** 页面展示的细节文本（始终存在，默认 ""）。 */
  readonly detail: string;
  /** 仅当 setStep 传入数字时存在（0..1）；JSON 中缺省即省略。 @units ratio */
  readonly progress?: Fraction;
}

/**
 * setup 状态 JSON 根（GET /setup/status 的 body；语言中立数据契约）。
 * 字段语义：
 *   - version：LauncherConfig.version；
 *   - steps：五步，顺序固定；
 *   - error：初始 ""；地图失败 → 原因字符串；重试后 → null（字段存在、值 null）；
 *   - reportUrl：初始不存在；地图失败时新增 GitHub issue 预填 URL；重试后 → null；
 *   - done：原实现恒 false（Q-LAUNCH-02 待定）；
 *   - needGameDir：自动查找失败 → true；玩家选择成功 → false。
 * @req REQ-LAUNCH-STATE-003 @req REQ-LAUNCH-STATE-004 @json @go LauncherStatus
 */
export interface LauncherStatusJson {
  readonly version: AppVersion;
  readonly steps: readonly StepStatus[];
  readonly error: string | null;
  readonly reportUrl?: string | null;
  readonly done: boolean;
  readonly needGameDir: boolean;
}

/**
 * 状态源：主流程写、HTTP status 端点与页面协议读。
 * 订阅回调收到完整快照（实现需保证读取到一致快照；Go: mutex + copy）。
 * @req REQ-LAUNCH-STATE-003 @req REQ-LAUNCH-STATE-004 @go StatusSource
 */
export interface StatusSource {
  /** 当前快照（返回副本，调用方可持有）。@go Snapshot @stateful @mutates @req REQ-LAUNCH-STATE-003 */
  snapshot(): LauncherStatusJson;
  /** 订阅任何状态变化；返回取消函数。@go Subscribe @stateful @mutates @req REQ-LAUNCH-STATE-003 */
  subscribe(handler: LauncherCallback<LauncherStatusJson>): LauncherUnsubscribe;
  /** 更新某一步（内部使用；对应原实现 set(id,state,detail,progress?)）。@go SetStep @stateful @mutates @req REQ-LAUNCH-STATE-003 */
  setStep(update: StepUpdate): void;
  /** 设置错误与报告链接（地图失败时）。@go SetError @stateful @mutates @req REQ-LAUNCH-STATE-003 */
  setError(error: string, reportUrl: string): void;
  /** 清除错误与报告链接（重试后置 null）。@go ClearError @stateful @mutates @req REQ-LAUNCH-STATE-003 */
  clearError(): void;
  /** 设置 needGameDir。@go SetNeedGameDir @stateful @mutates @req REQ-LAUNCH-STATE-003 */
  setNeedGameDir(value: boolean): void;
}

/** 单步更新参数。@req REQ-LAUNCH-STATE-002 @go StepUpdate */
export interface StepUpdate {
  readonly id: StepId;
  readonly state: StepState;
  /** @default "" */
  readonly detail?: string;
  /** 缺省（undefined）表示 JSON 省略该字段（与原实现一致）。 @units ratio */
  readonly progress?: Fraction;
}

// ============================================================================
// 2. LauncherFlow — 五步状态机（REQ-LAUNCH-FLOW-001、REQ-LAUNCH-FLOW-002、REQ-LAUNCH-FLOW-003、REQ-LAUNCH-FLOW-004、REQ-LAUNCH-FLOW-005、REQ-LAUNCH-FLOW-006、REQ-LAUNCH-FLOW-007 + GAME/HOME 编排）
// ============================================================================

/** 启动器早期结果（run 正常只会返回 already-running；server 路径由 LauncherExit 结束进程）。@go LauncherOutcome @req REQ-LAUNCH-FLOW-005 */
export type LauncherOutcome =
  /** 已检测到本产品在运行：打开 /connect 后返回。@req REQ-LAUNCH-FLOW-005 */
  | { readonly kind: 'already-running' }
  /** setup 服务监听失败等早期失败（页面不存在；仅记录）。@req REQ-LAUNCH-ERR-008 */
  | { readonly kind: 'startup-failed'; readonly error: LauncherError };

/** 启动器错误码。@go LauncherErrorCode @req REQ-LAUNCH-ERR-008 */
export type LauncherErrorCode =
  /** GET /setup/status 之前失败（页面读取失败 / 端口占用）。@req REQ-LAUNCH-ERR-008 */
  | 'setup-failed'
  /** 游戏查找抛错（findGameDir 异常）。@req REQ-LAUNCH-GAME-002 */
  | 'game-lookup-failed'
  /** server 子进程启动失败。@req REQ-LAUNCH-SERVER-002 */
  | 'server-spawn-failed'
  /** 未捕获异常（全局处理器）。@req REQ-LAUNCH-ERR-007 */
  | 'uncaught-exception'
  /** 主流程 rejection。@req REQ-LAUNCH-ERR-008 */
  | 'main-rejected';

/** 启动器错误（Go: error + 哨兵错误）。@go LauncherError @req REQ-LAUNCH-ERR-008 */
export interface LauncherError {
  readonly code: LauncherErrorCode;
  readonly message: string;
  readonly cause?: unknown;
}

/** 启动器运行器（顶层入口；Go: cmd/launcher main）。@req REQ-LAUNCH-FLOW-004 @go Launcher */
export interface Launcher {
  /**
   * 运行一次启动流程（永远不重入；第二次调用返回错误或 panic，P4 定）。
   * 行为顺序：横幅 → alreadyRunning 探测 → setup 服务 → 打开页面 → 五步 → 交接 → 进程随 server 退出。
   * @req REQ-LAUNCH-FLOW-004 @req REQ-LAUNCH-FLOW-005 @req REQ-LAUNCH-FLOW-006 @go Run
 * @async @stateful
   */
  run(): Promise<LauncherOutcome>;
  /** 状态源（setup 服务与页面使用）。@go Status @pure @req REQ-LAUNCH-FLOW-004 */
  status(): StatusSource;
}

/**
 * 五步编排器（把各步骤拆成可替换的 step 实现，便于 P3 单测与 Go 分层）。
 * @req REQ-LAUNCH-FLOW-004 @go LauncherFlow
 */
export interface LauncherFlow {
  /** @req REQ-LAUNCH-FLOW-004 @go Run @async @stateful */
  run(): Promise<LauncherOutcome>;
}

/** 主流程上下文（单次运行内共享；不含可变状态——状态在 StatusSource）。@go LauncherContext @req REQ-LAUNCH-FLOW-004 */
export interface LauncherContext {
  readonly config: LauncherConfig;
  readonly ports: LauncherPorts;
  readonly status: StatusSource;
  /** 已确定的 HOME（platform.paths.userDataDir(env)）。@req REQ-LAUNCH-HOME-001 */
  readonly home: Path;
  /** HOME 布局（platform.paths.layout(home)）。@req REQ-LAUNCH-HOME-001 */
  readonly layout: UserDataLayout;
  /** 生效的游戏用户目录（CODRIVER_GAME_DOCS ?? 平台默认）。@req REQ-LAUNCH-GAME-004 */
  readonly gameDocs: Path;
}

/**
 * 单实例/已运行探测：GET http://127.0.0.1:<port>/api/connect，超时 1500ms；
 * 2xx → true；网络错误/超时/非 2xx → false。仅依赖 HTTP 状态（契约属 REQ-UIAPI）。
 * @req REQ-LAUNCH-FLOW-005 @go ConnectProbe
 * @req REQ-LAUNCH-GO-007
 */
export interface ConnectProbe {
  /** @req REQ-LAUNCH-FLOW-005 @go IsAlreadyRunning @async @stateful */
  isAlreadyRunning(): Promise<boolean>;
}

/** 已运行探测的常量。@go ConnectProbeOptions @req REQ-LAUNCH-FLOW-005 */
export interface ConnectProbeOptions {
  /** @default "/api/connect" */
  readonly path: string;
  /** @units ms @default 1500 */
  readonly timeoutMillis: Milliseconds;
}

/** 步骤接口：游戏查找 + 玩家手选（REQ-LAUNCH-GAME-001、REQ-LAUNCH-GAME-002、REQ-LAUNCH-GAME-003、REQ-LAUNCH-GAME-004、REQ-LAUNCH-GAME-005）。@go GameStep @req REQ-LAUNCH-GAME-001 */
export interface GameStep {
  /**
   * 行为：set game run → readLauncherSettings().gameDir → findGameDir → 失败则 needGameDir +
   * warn 文案并等待玩家选择（POST /setup/game-dir）→ set game ok <gameDir>。
   * @req REQ-LAUNCH-GAME-001 @req REQ-LAUNCH-GAME-002 @req REQ-LAUNCH-GAME-003 @req REQ-LAUNCH-GAME-004 @req REQ-LAUNCH-GAME-005 @go Run
 * @async @stateful
   */
  run(context: LauncherContext): Promise<GameStepResult>;
}

/** 游戏步骤结果。@req REQ-LAUNCH-GAME-003 @req REQ-LAUNCH-GAME-005 @go GameStepResult */
export interface GameStepResult {
  readonly gameDir: Path;
  /** 玩家手动选择（true）还是自动发现（false）。 */
  readonly pickedByUser: boolean;
}

/**
 * 插件步骤：安装 + 清单记忆 + controls 修补 + detail 追加（REQ-LAUNCH-PLUGIN-001、REQ-LAUNCH-PLUGIN-002、REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005、REQ-LAUNCH-PLUGIN-006、REQ-LAUNCH-PLUGIN-007、REQ-LAUNCH-PLUGIN-008、REQ-LAUNCH-PLUGIN-009）。
 * 失败/警告不阻断启动；skipPlugin=true 时 step=skip 且不调用平台安装器。
 * @go PluginStep
 * @req REQ-LAUNCH-PLUGIN-001
 */
export interface PluginStep {
  /** @req REQ-LAUNCH-PLUGIN-001 @req REQ-LAUNCH-PLUGIN-002 @req REQ-LAUNCH-PLUGIN-003 @req REQ-LAUNCH-PLUGIN-004 @req REQ-LAUNCH-PLUGIN-005 @req REQ-LAUNCH-PLUGIN-006 @req REQ-LAUNCH-PLUGIN-007 @req REQ-LAUNCH-PLUGIN-008 @req REQ-LAUNCH-PLUGIN-009 @go Run @async @stateful */
  run(context: LauncherContext, gameDir: Path): Promise<PluginStepResult>;
}

/** 插件步骤结果。@req REQ-LAUNCH-PLUGIN-003 @req REQ-LAUNCH-PLUGIN-004 @req REQ-LAUNCH-PLUGIN-005 @req REQ-LAUNCH-PLUGIN-006 @req REQ-LAUNCH-PLUGIN-007 @req REQ-LAUNCH-PLUGIN-008 @req REQ-LAUNCH-PLUGIN-009 @go PluginStepResult */
export interface PluginStepResult {
  /** 最终插件步骤状态与 detail（含平台文案与 controls 追加内容）。 */
  readonly step: { readonly state: StepState; readonly detail: string };
  /** 平台安装结果（skip 时为 null）。 */
  readonly install: Nullable<PluginInstallOutcome>;
  /** controls 修补报告（skip/异常时为 null）。 */
  readonly controls: Nullable<ControlsPatchReport>;
}

/** 地图步骤（含重试循环）由 MapBuildPipeline + 编排器实现。@req REQ-LAUNCH-MAP-012 @go MapStep */
export interface MapStep {
  /** @req REQ-LAUNCH-MAP-012 @go Run @async @stateful */
  run(context: LauncherContext, gameDir: Path): Promise<MapStepResult>;
}

/** 地图步骤结果。@req REQ-LAUNCH-MAP-012 @go MapStepResult */
export interface MapStepResult {
  /** up-to-date 或 built。 */
  readonly outcome: 'up-to-date' | 'built';
}

/** 语音步骤（下载/降级）。@req REQ-LAUNCH-VOICE-001 @req REQ-LAUNCH-VOICE-002 @req REQ-LAUNCH-VOICE-003 @req REQ-LAUNCH-VOICE-004 @go VoiceStep */
export interface VoiceStep {
  /** @req REQ-LAUNCH-VOICE-001 @req REQ-LAUNCH-VOICE-002 @req REQ-LAUNCH-VOICE-003 @req REQ-LAUNCH-VOICE-004 @go Run @async @stateful */
  run(context: LauncherContext): Promise<VoiceStepResult>;
}

/** 语音步骤结果。@req REQ-LAUNCH-VOICE-001 @req REQ-LAUNCH-VOICE-002 @req REQ-LAUNCH-VOICE-003 @req REQ-LAUNCH-VOICE-004 @go VoiceStepResult */
export interface VoiceStepResult {
  readonly state: 'ok' | 'warn';
  readonly detail: string;
}

/** server 交接步骤（永不返回：进程随 server 退出）。@req REQ-LAUNCH-SERVER-001 @req REQ-LAUNCH-SERVER-002 @req REQ-LAUNCH-SERVER-003 @req REQ-LAUNCH-SERVER-004 @req REQ-LAUNCH-SERVER-005 @go ServerStep */
export interface ServerStep {
  /**
   * 行为：set server run → sleep(1800) → 关闭 setup 服务 → spawn server →
   * 日志转发/就绪检测 → server 退出 → log + exit(code ?? 0)。
   * @req REQ-LAUNCH-SERVER-001 @req REQ-LAUNCH-SERVER-002 @req REQ-LAUNCH-SERVER-003 @req REQ-LAUNCH-SERVER-004 @req REQ-LAUNCH-SERVER-005 @go Run
 * @async @stateful
   */
  run(context: LauncherContext, gameDocs: Path): Promise<never>;
}

/**
 * 顶层启动器工厂（组装 LauncherFlow；Go: launcher.New）。
 * @req REQ-LAUNCH-FLOW-004 @go LauncherFactory
 * @req REQ-LAUNCH-GO-012
 */
export interface LauncherFactory {
  /** @go Create @pure @req REQ-LAUNCH-FLOW-004 */
  create(config: LauncherConfig, ports: LauncherPorts): Launcher;
}

/** 顶层便捷构造（等价 LauncherFactory.create）。@go NewLauncher @pure @req REQ-LAUNCH-FLOW-004 */
export declare function createLauncher(config: LauncherConfig, ports: LauncherPorts): Launcher;

// ============================================================================
// 3. 内部 HTTP 基础设施（Internal*）与 setup 服务契约（REQ-LAUNCH-SETUP-001、REQ-LAUNCH-SETUP-002、REQ-LAUNCH-SETUP-003、REQ-LAUNCH-SETUP-004、REQ-LAUNCH-SETUP-005、REQ-LAUNCH-SETUP-006、REQ-LAUNCH-SETUP-007）
// ============================================================================

// 权威：protocol.ts（IF-IDX-05/08）。下列 re-export 取代本文件旧声明；Internal* 别名为
// deprecated 兼容名（P3 清理），语义与 protocol.Http* 完全相同。

/** HTTP 方法（权威 protocol.HttpMethod；setup 路由实际只接受 GET/POST）。@req REQ-LAUNCH-SETUP-002 @go HTTPMethod */
export type { HttpMethod };

/** setup 路由实际接受的方法子集（handler 断言用）。@pure @req REQ-LAUNCH-SETUP-002 @go SetupMethod */
export type SetupMethod = 'GET' | 'POST';

/** @deprecated 用 protocol.HttpRequest；保留旧名以降低内部改动（P3 删除）。@req REQ-LAUNCH-SETUP-002 @go InternalHTTPRequest */
export type InternalHttpRequest = ProtocolHttpRequest;

/** @deprecated 用 protocol.HttpResponse；status 为 protocol.HttpStatus。@req REQ-LAUNCH-SETUP-002 @go InternalHTTPResponse */
export type InternalHttpResponse = ProtocolHttpResponse;

/** @deprecated 用 protocol.HttpHandler。@req REQ-LAUNCH-SETUP-002 @go InternalHTTPHandler */
export type InternalHttpHandler = (request: ProtocolHttpRequest) => Promise<ProtocolHttpResponse>;

/** @deprecated 用 protocol.HttpListener。@req REQ-LAUNCH-SETUP-001 @go InternalHTTPListener */
export type InternalHttpListener = ProtocolHttpListener;

/** @deprecated 用 protocol.HttpServer。@req REQ-LAUNCH-SETUP-001 @go InternalHTTPServer */
export type InternalHttpServer = ProtocolHttpServer;

// 出站 HTTP（下载/探测）与 header 视图：权威 protocol.ts（原 launcher 声明删除）。
// HttpHeaders 旧名（get 视图）改为 HttpHeadersView；其余 5 名同名 re-export。
/** @req REQ-LAUNCH-VOICE-003 @go HTTPHeadersView */
export type { HttpHeadersView };
/** @req REQ-LAUNCH-VOICE-003 @go HTTPFetchResponse */
export type { HttpFetchResponse };
/** @req REQ-LAUNCH-FLOW-005 @go HTTPFetchOptions */
export type { HttpFetchOptions };
/** @req REQ-LAUNCH-VOICE-003 @go HttpFetcher */
export type { HttpFetcher };
/** @req REQ-LAUNCH-VOICE-003 @go ByteStream */
export type { ByteStream };

/** setup 服务监听地址（仅本机回环）。@go SetupListenHost @req REQ-LAUNCH-SETUP-001 */
export declare const SETUP_LISTEN_HOST: '127.0.0.1';

/** setup 服务端点路径常量（精确匹配，大小写敏感；GET/POST 见注释）。@req REQ-LAUNCH-SETUP-002 @go SetupPaths */
export interface SetupPaths {
  /** GET → 状态 JSON。@req REQ-LAUNCH-SETUP-002 */
  readonly status: '/setup/status';
  /** POST → 选择游戏目录。@req REQ-LAUNCH-SETUP-003 */
  readonly gameDir: '/setup/game-dir';
  /** POST → 触发地图重试。@req REQ-LAUNCH-SETUP-004 */
  readonly retry: '/setup/retry';
  /** POST → 打开日志目录。@req REQ-LAUNCH-SETUP-005 */
  readonly openLogs: '/setup/open-logs';
  /** GET → setup 页图标。 */
  readonly icon: '/icon.svg';
  /** 默认页（GET / 与任何未匹配请求）。 */
  readonly page: '/';
}

/** 端点路径常量表。@req REQ-LAUNCH-SETUP-002 @go SetupPathTable */
export declare const SETUP_PATHS: SetupPaths;

/** GET /setup/status 响应（200）。@req REQ-LAUNCH-SETUP-002 @go SetupStatusResponse */
export interface SetupStatusResponse extends InternalHttpResponse {
  readonly status: 200;
  readonly headers: {
    readonly 'Content-Type': 'application/json; charset=utf-8';
    readonly 'Cache-Control': 'no-cache';
  };
  /** body = UTF-8(JSON.stringify(LauncherStatusJson))。 @units bytes */
  readonly body: Bytes;
}

/** POST /setup/game-dir 请求体（JSON）。@req REQ-LAUNCH-SETUP-003 @json @go PickGameDirRequest */
export interface PickGameDirRequest {
  /** 玩家输入/粘贴的游戏目录；允许外层双引号（实现只去首尾各一个双引号并 trim）。 */
  readonly dir: string;
}

/** POST /setup/game-dir 成功响应。@req REQ-LAUNCH-SETUP-003 @go PickGameDirOk */
export interface PickGameDirOkResponse extends InternalHttpResponse {
  readonly status: 200;
  readonly headers: { readonly 'Content-Type': 'application/json' };
  /** JSON {"ok":true} @units bytes */
  readonly body: Bytes;
}

/**
 * POST /setup/game-dir 失败响应：
 *   - 目录无效（不含 base_map.scs / 非 ATS 目录）→ {"ok":false}
 *   - **修正**：请求体不是合法 JSON（含空串按 {} 处理→dir 缺失属目录无效，不属此项）
 *     → {"ok":false,"error":"invalid-json"}（BUG-LAUNCH-001 修正契约）
 * @req REQ-LAUNCH-SETUP-003（修正语义见 SETUP_CORRECTED_SEMANTICS） @go PickGameDirError
 */
export interface PickGameDirErrorResponse extends InternalHttpResponse {
  readonly status: 400;
  readonly headers: { readonly 'Content-Type': 'application/json' };
  /** @units bytes */
  readonly body: Bytes;
}

/** 空成功响应（POST /setup/retry、/setup/open-logs）：200 + body "{}"，无 Content-Type。@go EmptyOkResponse @req REQ-LAUNCH-SETUP-004 */
export interface EmptyOkResponse extends InternalHttpResponse {
  readonly status: 200;
  /** @units bytes */
  readonly body: Bytes;
}

/** GET /icon.svg 响应。@go IconResponse @req REQ-LAUNCH-SETUP-002 */
export interface IconResponse extends InternalHttpResponse {
  readonly status: 200;
  readonly headers: { readonly 'Content-Type': 'image/svg+xml' };
  /** @units bytes */
  readonly body: Bytes;
}

/** 默认页面响应（GET / 以及任何未匹配的方法/路径 → 200 HTML，而不是 404/405）。@req REQ-LAUNCH-SETUP-002 @go PageResponse */
export interface PageResponse extends InternalHttpResponse {
  readonly status: 200;
  readonly headers: {
    readonly 'Content-Type': 'text/html; charset=utf-8';
    readonly 'Cache-Control': 'no-cache';
  };
  /** @units bytes */
  readonly body: Bytes;
}

/**
 * setup HTTP 端点处理器集合（launcher 提供实现；SetupServer 负责路由/传输）。
 * 路由行为（REQ-LAUNCH-SETUP-002）：
 *   - 精确 pathname 匹配；查询串忽略；
 *   - POST-only 端点遇到 GET → 落入 page()（返回 200 HTML）；
 *   - 未知路径/方法 → page()。
 * @req REQ-LAUNCH-SETUP-002 @req REQ-LAUNCH-SETUP-003 @req REQ-LAUNCH-SETUP-004 @req REQ-LAUNCH-SETUP-005 @req REQ-LAUNCH-SETUP-006 @go SetupHandlers
 */
export interface SetupHandlers {
  /** @req REQ-LAUNCH-SETUP-002 @go Status @stateful */
  status(): SetupStatusResponse;
  /**
   * @req REQ-LAUNCH-SETUP-003 @go PickGameDir
   * @throws 不允许抛出：非法 JSON → PickGameDirErrorResponse(error="invalid-json")；
   *         handler 内部异常 → 500 JSON（不挂起、不产生 unhandled rejection）。
 * @async @stateful @mutates
   */
  pickGameDir(request: PickGameDirRequest): Promise<PickGameDirOkResponse | PickGameDirErrorResponse>;
  /** @req REQ-LAUNCH-SETUP-004 @go Retry @stateful */
  retry(): EmptyOkResponse;
  /** @req REQ-LAUNCH-SETUP-005 @go OpenLogs @stateful */
  openLogs(): EmptyOkResponse;
  /** @req REQ-LAUNCH-SETUP-002 @go Icon @pure */
  icon(): IconResponse;
  /** @req REQ-LAUNCH-SETUP-002 @go Page @pure */
  page(): PageResponse;
}

/**
 * setup 服务（生命周期 + 路由；仅绑定 127.0.0.1、无认证/CORS——REQ-LAUNCH-SETUP-007）。
 * @req REQ-LAUNCH-SETUP-001 @req REQ-LAUNCH-SETUP-007 @go SetupServer
 */
export interface SetupServer {
  /** 开始监听 127.0.0.1:port；失败 → 抛 LauncherError(setup-failed)。@go Start @async @stateful @req REQ-LAUNCH-SETUP-001 */
  start(): Promise<void>;
  /** 交接前：立即断开所有连接。@req REQ-LAUNCH-SERVER-001 @go CloseAllConnections @stateful */
  closeAllConnections(): void;
  /** 停止监听并等待关闭。@req REQ-LAUNCH-SERVER-001 @go Close @async @stateful */
  close(): Promise<void>;
}

/** setup 服务构造配置。@go SetupServerConfig @req REQ-LAUNCH-SETUP-001 */
export interface SetupServerConfig {
  readonly host: typeof SETUP_LISTEN_HOST;
  /** @units tcp-port */
  readonly port: number;
}

/** setup 服务工厂（注入 handlers 与传输能力；P3/P5 可替换）。@go SetupServerFactory @req REQ-LAUNCH-SETUP-001 */
export interface SetupServerFactory {
  /** @go Create @pure @req REQ-LAUNCH-SETUP-001 */
  create(config: SetupServerConfig, handlers: SetupHandlers, transport: InternalHttpServer): SetupServer;
}

/**
 * BUG-LAUNCH-001 修正后的 setup 语义（与 REQ-LAUNCH-SETUP-003 的“原实现”差异清单）。
 * P4 Go 实现必须采用本表（P5 对照时作为**预期差异**登记）：
 *   1. POST /setup/game-dir 请求体非法 JSON → 400 {"ok":false,"error":"invalid-json"}，
 *      绝不抛出 handler、绝不挂起连接、绝不产生未处理 rejection；
 *   2. 空请求体按 {} 处理 → dir 缺失 → 400 {"ok":false}（与目录无效同形，保持兼容）；
 *   3. 任何未预期异常 → 500 JSON {"ok":false,"error":"internal"}（新契约，防止挂起）；
 *   4. 响应必须带 Content-Type: application/json；
 *   5. 请求体读取失败/超长 → 400/413（实现必须有上限，建议 64 KiB；原实现无上限）。
 * @req REQ-LAUNCH-SETUP-003 @pending Q-LAUNCH-01 @go SetupCorrectedSemantics
 */
export interface SetupCorrectedSemantics {
  readonly invalidJsonStatus: 400;
  readonly invalidJsonErrorCode: 'invalid-json';
  readonly internalErrorStatus: 500;
  /** @units bytes */
  readonly bodyLimitBytes: number;
}

// ---------------------------------------------------------------------------
// 3.1 setup 页面协议（客户端行为契约；REQ-LAUNCH-PAGE-001、REQ-LAUNCH-PAGE-002、REQ-LAUNCH-PAGE-003、REQ-LAUNCH-PAGE-004、REQ-LAUNCH-PAGE-005）
// ---------------------------------------------------------------------------

/** 页面轮询/跳转协议常量。@req REQ-LAUNCH-PAGE-001 @req REQ-LAUNCH-PAGE-004 @go SetupPageProtocol */
export interface SetupPageProtocol {
  /** 轮询间隔。@units ms @default 800 @req REQ-LAUNCH-PAGE-001 */
  readonly pollIntervalMillis: Milliseconds;
  /** 状态端点。@req REQ-LAUNCH-PAGE-001 */
  readonly statusPath: '/setup/status';
  /** 交接后探测端点（server 提供）。@req REQ-LAUNCH-PAGE-004 */
  readonly connectProbePath: '/api/connect';
  /** 探测成功后跳转的页面。@req REQ-LAUNCH-PAGE-004 */
  readonly connectPagePath: '/connect';
  /** 状态轮询请求的缓存策略（no-store）。 */
  readonly noStore: true;
}

/** 页面协议常量表。@req REQ-LAUNCH-PAGE-001 @req REQ-LAUNCH-PAGE-002 @req REQ-LAUNCH-PAGE-003 @req REQ-LAUNCH-PAGE-004 @req REQ-LAUNCH-PAGE-005 @go SETUP_PAGE_PROTOCOL */
export declare const SETUP_PAGE_PROTOCOL: SetupPageProtocol;

/** 页面渲染模型（DOM 无关；P3 可断言；REQ-WEB 负责实际 DOM）。@req REQ-LAUNCH-PAGE-002 @go SetupPageRenderModel */
export interface SetupPageRenderModel {
  readonly steps: readonly SetupPageStepModel[];
  readonly error: Nullable<string>;
  readonly reportUrl: Nullable<string>;
  readonly needGameDir: boolean;
  /** error 为空 → 显示提示行；非空 → 隐藏。 */
  readonly hintVisible: boolean;
}

/** 单步渲染模型。@req REQ-LAUNCH-PAGE-002 @go SetupPageStepModel */
export interface SetupPageStepModel {
  readonly id: StepId;
  readonly label: string;
  readonly state: StepState;
  readonly detail: string;
  /** 仅 state=run 且 progress 非空时显示进度条（宽度=round(progress*100)%）。 @units ratio */
  readonly progress: Nullable<Fraction>;
}

/** 页面动作（按钮/表单 → HTTP；实现用 HttpFetcher）。@req REQ-LAUNCH-PAGE-003 @go SetupPageActions */
export interface SetupPageActions {
  /** POST /setup/game-dir；非 2xx → 调用 onInvalidDir 提示（页面固定 alert 文案）。@go PickGameDir @async @stateful @req REQ-LAUNCH-PAGE-003 */
  pickGameDir(dir: string): Promise<PickGameDirResponseKind>;
  /** POST /setup/retry。@go Retry @async @stateful @req REQ-LAUNCH-PAGE-003 */
  retry(): Promise<void>;
  /** POST /setup/open-logs。@go OpenLogs @async @stateful @req REQ-LAUNCH-PAGE-003 */
  openLogs(): Promise<void>;
}

/** 页面选择目录的结果种类。@go PickGameDirResponseKind @req REQ-LAUNCH-SETUP-003 */
export type PickGameDirResponseKind = 'ok' | 'invalid-dir' | 'invalid-json' | 'error';

/**
 * setup 页面控制器（轮询/渲染/跳转；原实现为 setup.html 内联脚本）。
 * 行为：
 *   1) 立即 tick，之后每 pollIntervalMillis 轮询 status；
 *   2) 渲染 renderModel(snapshot)；若 needGameDir 且焦点在目录输入框 → 跳过本轮渲染；
 *   3) 状态请求失败（setup 已关闭）→ 探测 /api/connect；ok → 跳转 /connect；否则继续轮询。
 * @req REQ-LAUNCH-PAGE-001 @req REQ-LAUNCH-PAGE-002 @req REQ-LAUNCH-PAGE-003 @req REQ-LAUNCH-PAGE-004 @req REQ-LAUNCH-PAGE-005 @go SetupPageController
 */
export interface SetupPageController {
  /** 开始轮询（幂等）。@go Start @stateful @req REQ-LAUNCH-PAGE-001 */
  start(): void;
  /** 停止轮询。@go Stop @stateful @req REQ-LAUNCH-PAGE-001 */
  stop(): void;
}

// ============================================================================
// 4. 游戏目录获取：设置存储 + 单槽信号（REQ-LAUNCH-GAME-001、REQ-LAUNCH-GAME-002、REQ-LAUNCH-GAME-003、REQ-LAUNCH-GAME-004、REQ-LAUNCH-GAME-005、SETUP-003）
// ============================================================================

/** launcher.json 内容（记住的游戏目录）。@req REQ-LAUNCH-GAME-001 @json @go LauncherSettings */
export interface LauncherSettings {
  /** 玩家手选并验证通过的目录；缺省 = 未记住。 */
  readonly gameDir?: Path;
}

/** launcher.json 存储（无缩进、无尾随换行；读取失败 → {}）。@req REQ-LAUNCH-GAME-001 @req REQ-LAUNCH-SETUP-003 @go LauncherSettingsStore */
export interface LauncherSettingsStore {
  /** 读取并解析；文件缺失/JSON 非法/读失败 → {}（静默）。@go Read @stateful @req REQ-LAUNCH-GAME-001 */
  read(): LauncherSettings;
  /** 覆盖写 {"gameDir":"<dir>"}（无换行）。@go WriteGameDir @stateful @mutates @req REQ-LAUNCH-GAME-001 */
  writeGameDir(dir: Path): void;
}

/**
 * 玩家选目录信号（对应原实现 gameDirPicked 单槽回调；SETUP-003 → GAME-003）。
 * 原实现语义：模块级单槽；POST 校验通过 → 唤醒唯一等待者。
 * 修正建议（@pending CLEANUP-LAUNCH-004）：等待无超时；重复提交只保留最后一次唤醒；
 * Go 版建议用容量 1 的 channel 并在等待结束后关闭。
 * @req REQ-LAUNCH-GAME-003 @go GameDirSignal
 */
export interface GameDirSignal {
  /** 阻塞等待（无超时；Go: <-ch）。@go Wait @async @stateful @req REQ-LAUNCH-GAME-003 */
  wait(): Promise<Path>;
  /** 提交（校验由调用方完成）；无等待者 → 静默丢弃。@go Deliver @stateful @mutates @req REQ-LAUNCH-GAME-003 */
  deliver(dir: Path): void;
}

/**
 * 地图失败重试信号（对应原实现 retryRequested 单槽回调；SETUP-004 → MAP-012）。
 * 语义：失败时主流程等待；POST /setup/retry 唤醒；唤醒后主流程清除 error 并重新 buildMap。
 * @req REQ-LAUNCH-SETUP-004 @req REQ-LAUNCH-MAP-012 @go RetrySignal
 */
export interface RetrySignal {
  /** 等待一次重试（无超时）。@go Wait @async @stateful @req REQ-LAUNCH-SETUP-004 */
  wait(): Promise<void>;
  /** 触发重试；无等待者 → 静默忽略。@go Trigger @stateful @mutates @req REQ-LAUNCH-SETUP-004 */
  trigger(): void;
}

/** 重试选择策略常量（原实现：无限重试）。@req REQ-LAUNCH-MAP-012 @go RetryPolicy */
export interface RetryPolicy {
  /** null = 无限（原实现）。 @units count */
  readonly maxAttempts: Nullable<number>;
}

// ============================================================================
// 5. 插件步骤文案与 detail 追加（REQ-LAUNCH-PLUGIN-001、REQ-LAUNCH-PLUGIN-002、REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005、REQ-LAUNCH-PLUGIN-006、REQ-LAUNCH-PLUGIN-007、REQ-LAUNCH-PLUGIN-008、REQ-LAUNCH-PLUGIN-009 编排侧）
// ============================================================================

/**
 * 插件步骤的用户可见文案（精确字符串为契约；占位符用方法参数填充）。
 * 这些文案由 launcher 渲染（平台差异在 messageKey 选择时已决定）。
 * @req REQ-LAUNCH-PLUGIN-003 @req REQ-LAUNCH-PLUGIN-004 @req REQ-LAUNCH-PLUGIN-005 @req REQ-LAUNCH-PLUGIN-006 @go PluginMessageCatalog
 */
export interface PluginMessageCatalog {
  /** 已是最新。@req REQ-LAUNCH-PLUGIN-002 @go UpToDate @pure */
  upToDate(): string;
  /** macOS 安装成功（"If macOS asks ... choose Allow"）。@req REQ-LAUNCH-PLUGIN-003 @go InstalledMacOS @pure */
  installedMacOS(): string;
  /** Windows 安装成功（"advanced SDK features ... choose OK"）。@req REQ-LAUNCH-PLUGIN-003 @go InstalledWindows @pure */
  installedWindows(): string;
  /** Windows 提权安装成功。@req REQ-LAUNCH-PLUGIN-005 @go InstalledElevated @pure */
  installedElevated(): string;
  /** EBUSY/游戏运行中。@req REQ-LAUNCH-PLUGIN-004 @go GameRunning @pure */
  gameRunning(): string;
  /** macOS 权限失败。@req REQ-LAUNCH-PLUGIN-005 @go PermissionDeniedMacOS @pure */
  permissionDeniedMacOS(): string;
  /** Windows 权限失败手动复制提示（含源/目标目录）。@req REQ-LAUNCH-PLUGIN-005 @go PermissionDeniedWindowsManual @pure */
  permissionDeniedWindowsManual(sourceArtifactPath: Path, destDir: Path): string;
  /** 其他复制失败（detail = 原始错误消息，无前缀）。@req REQ-LAUNCH-PLUGIN-006 @go CopyFailed @pure */
  copyFailed(errorMessage: string): string;
}

/**
 * 插件步骤 detail 后缀（成功的安装文案之后追加；null=不追加）。
 * - 游戏运行中且插件步骤 ok：closeGame 后缀；
 * - controls 有修补：dashboardButtons 后缀（追加到任意 state，包括 fail/warn）。
 * @req REQ-LAUNCH-PLUGIN-008 @go PluginDetailSuffixes
 */
export interface PluginDetailSuffixes {
  /** ". Close the game and start Co-Driver again once, so all dashboard buttons work" @go CloseGameSuffix @pure @req REQ-LAUNCH-PLUGIN-008 */
  closeGame(): string;
  /** ". Dashboard buttons enabled for <fixed> controls (<profiles> profile[s])"（profiles>1 时复数）。@go DashboardButtonsSuffix @pure @req REQ-LAUNCH-PLUGIN-008 @units count */
  dashboardButtons(fixed: number, profiles: number): string;
}

/** 文案常量表。@go PLUGIN_MESSAGES @req REQ-LAUNCH-PLUGIN-003 */
export declare const PLUGIN_MESSAGES: PluginMessageCatalog;
/** detail 后缀常量表。@go PLUGIN_DETAIL_SUFFIXES @req REQ-LAUNCH-PLUGIN-008 */
export declare const PLUGIN_DETAIL_SUFFIXES: PluginDetailSuffixes;

/**
 * 插件步骤编排（流程级；平台安装细节在 platform.ts PluginInstaller）。
 * 行为（REQ-LAUNCH-PLUGIN-001、REQ-LAUNCH-PLUGIN-002、REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005、REQ-LAUNCH-PLUGIN-006、REQ-LAUNCH-PLUGIN-007、REQ-LAUNCH-PLUGIN-008、REQ-LAUNCH-PLUGIN-009）：
 *   1) skipPlugin → setStep(plugin, skip, "Skipped (test run)")，结束（不调用安装器）；
 *   2) setStep(plugin, run, "Checking…")；
 *   3) platform.pluginInstaller.install() → 结果映射为 step state/detail
 *      （up-to-date→ok；installed→ok；installed-elevated→ok；blocked→warn；failed→fail）；
 *   4) 成功路径 platform.pluginRegistry.remember(destPath)；
 *   5) 非 skip 时执行 platform.controlsPatcher.patch(gameDocs)：
 *      - skipped(game-running) 且 step ok → 追加 closeGame 后缀；
 *      - fixed>0 → 追加 dashboardButtons 后缀；
 *      - 异常 → 只记日志 "controls check failed: <err>"，不改变 step（REQ-LAUNCH-ERR-009）。
 * @go PluginStepOrchestrator
 * @req REQ-LAUNCH-PLUGIN-001
 * @req REQ-LAUNCH-ERR-009
 */
export interface PluginStepOrchestrator {
  /** @req REQ-LAUNCH-PLUGIN-001 @req REQ-LAUNCH-PLUGIN-002 @req REQ-LAUNCH-PLUGIN-003 @req REQ-LAUNCH-PLUGIN-004 @req REQ-LAUNCH-PLUGIN-005 @req REQ-LAUNCH-PLUGIN-006 @req REQ-LAUNCH-PLUGIN-007 @req REQ-LAUNCH-PLUGIN-008 @req REQ-LAUNCH-PLUGIN-009 @go Run @async @stateful */
  run(context: LauncherContext, gameDir: Path): Promise<PluginStepResult>;
}

// ============================================================================
// 6. MapBuildPipeline — 指纹/增量/工具调用/进度/失败分类与报告
//    （REQ-LAUNCH-MAP-001、REQ-LAUNCH-MAP-002、REQ-LAUNCH-MAP-003、REQ-LAUNCH-MAP-004、REQ-LAUNCH-MAP-005、REQ-LAUNCH-MAP-006、REQ-LAUNCH-MAP-007、REQ-LAUNCH-MAP-008、REQ-LAUNCH-MAP-009、REQ-LAUNCH-MAP-010、REQ-LAUNCH-MAP-011、REQ-LAUNCH-MAP-012、REQ-LAUNCH-ERR-001、REQ-LAUNCH-ERR-002、REQ-LAUNCH-ERR-003、REQ-LAUNCH-ERR-004、REQ-LAUNCH-ERR-005、REQ-LAUNCH-ERR-006）
// ============================================================================

/** 游戏指纹：sha256(每个匹配 scs 的 "<name>|<sizeBytes>|<mtimeMillis>\n") 的小写十六进制前 16 位。@req REQ-LAUNCH-MAP-001 @go GameFingerprint */
export type GameFingerprint = string;

/**
 * 阶段定义（顺序固定；share 用于进度累计；text 为进度文案前缀）。
 * args 生成规则（REQ-LAUNCH-MAP-006）：
 *   parse：["-i", gameDir, "-o", <home>/map/parser]
 *   graph：["graph", "-m", "usa", "-i", <parser>, "-o", <gen>]
 *   map：["map", "-m", "usa", "-i", <parser>, "-o", <gen>, "--type", "geojson"]
 *   icons：["spritesheet", "-m", "usa", "-i", <parser>, "-o", <sprites>]
 * @req REQ-LAUNCH-MAP-006 @go MapPhaseSpec
 */
export interface MapPhaseSpec {
  readonly label: MapBuildPhaseLabel;
  /** 进度权重（sum=1.0：0.55/0.20/0.17/0.08）。 @units ratio */
  readonly share: Fraction;
  /** 进度文案前缀（如 "Reading your game files (the longest part)"）。 */
  readonly text: string;
  /** 工具脚本文件名（"parser.mjs" | "generator.mjs"）。 */
  readonly script: string;
  /** 生成子进程参数（不含 node 与脚本路径）。 */
  readonly buildArgs: (ctx: MapBuildContext) => readonly string[];
}

/** 四个阶段定义常量（顺序固定）。@req REQ-LAUNCH-MAP-006 @go MAP_PHASES */
export declare const MAP_PHASES: readonly MapPhaseSpec[];

/** 进度权重和。@go MAP_SHARE_TOTAL @req REQ-LAUNCH-MAP-006 */
export declare const MAP_SHARE_TOTAL: 1;

/** 构建上下文。@req REQ-LAUNCH-MAP-004 @req REQ-LAUNCH-MAP-005 @go MapBuildContext */
export interface MapBuildContext {
  readonly config: LauncherConfig;
  readonly host: Host;
  readonly layout: UserDataLayout;
  readonly gameDir: Path;
}

/** 阶段进度事件（step('map') 的 detail/progress 组合）。@req REQ-LAUNCH-MAP-008 @go LaunchBuildProgress */
export interface LaunchBuildProgress {
  readonly phase: MapBuildPhaseLabel;
  /** 本阶段工具输出的百分比（0..1；无百分比行 → null）。 @units ratio */
  readonly percent: Nullable<Fraction>;
  /** step.detail 的精确格式："<phase.text>… (<mins> min so far, this happens only once)"。 */
  readonly detail: string;
  /** step.progress = 阶段前累计 share + 本阶段 share × percent（无百分比 → 保持上次值）。 @units ratio */
  readonly progress: Fraction;
}

/** 构建结果。@req REQ-LAUNCH-MAP-003 @req REQ-LAUNCH-MAP-010 @go LaunchBuildResult */
export interface LaunchBuildResult {
  readonly outcome: 'up-to-date' | 'built';
  /** built 时：((now - start)/60000).toFixed(1) 的分钟数。 @units minutes */
  readonly elapsedMinutes: number;
}

/** 失败大类（决定页面错误原因文案）。@req REQ-LAUNCH-ERR-002 @go MapFailureKind */
export type MapFailureKind = 'memory' | 'disk' | 'locked' | 'generic';

/** 失败说明（页面 error 文本 + 报告链接；reason/reportUrl 为精确契约）。@req REQ-LAUNCH-ERR-002 @req REQ-LAUNCH-ERR-003 @req REQ-LAUNCH-ERR-004 @req REQ-LAUNCH-ERR-005 @req REQ-LAUNCH-ERR-006 @go MapFailureExplanation */
export interface MapFailureExplanation {
  readonly kind: MapFailureKind;
  /** 页面展示原因（memory/disk/locked 为固定文案；generic 为 "<阶段名> failed: <行或err.message>"）。 */
  readonly reason: string;
  /** GitHub new issue 预填 URL（title/body 见 REQ-LAUNCH-ERR-005、REQ-LAUNCH-ERR-006）。 */
  readonly reportUrl: string;
  /** 失败的阶段（无 label 时为 null）。 */
  readonly phase: Nullable<string>;
}

/**
 * 地图构建管线。
 * isUpToDate：stamp.json.fingerprint === fingerprint(gameDir) 且
 *   <gen>/usa-map.geojson 与 <parser>/usa-graph.json 均存在；builder 字段不参与。
 * build：读 progress.json（fingerprint 匹配才续建；否则清空 parser/gen/sprites 目录）；
 *   逐阶段 spawn 工具、解析百分比、完成后 graph 复制 usa-graph.json 到 parser 目录、
 *   map 重命名 ats.geojson→usa-map.geojson、每阶段写 progress.json、最终写 stamp.json。
 * @req REQ-LAUNCH-MAP-001 @req REQ-LAUNCH-MAP-002 @req REQ-LAUNCH-MAP-003 @req REQ-LAUNCH-MAP-004 @req REQ-LAUNCH-MAP-005 @req REQ-LAUNCH-MAP-006 @req REQ-LAUNCH-MAP-007 @req REQ-LAUNCH-MAP-008 @req REQ-LAUNCH-MAP-009 @req REQ-LAUNCH-MAP-010 @req REQ-LAUNCH-MAP-011 @go MapBuildPipeline
 */
export interface MapBuildPipeline {
  /** @req REQ-LAUNCH-MAP-001 @go Fingerprint @stateful @errors */
  fingerprint(gameDir: Path): GameFingerprint;
  /** @req REQ-LAUNCH-MAP-003 @go IsUpToDate @stateful @errors */
  isUpToDate(context: MapBuildContext): Promise<boolean>;
  /** @req REQ-LAUNCH-MAP-004 @req REQ-LAUNCH-MAP-005 @req REQ-LAUNCH-MAP-006 @req REQ-LAUNCH-MAP-007 @req REQ-LAUNCH-MAP-008 @req REQ-LAUNCH-MAP-009 @req REQ-LAUNCH-MAP-010 @req REQ-LAUNCH-MAP-011 @go Build @stateful @errors */
  build(context: MapBuildContext, onProgress: LauncherCallback<LaunchBuildProgress>): Promise<LaunchBuildResult>;
  /** 失败分类 + 报告（REQ-LAUNCH-ERR-001、REQ-LAUNCH-ERR-002、REQ-LAUNCH-ERR-003、REQ-LAUNCH-ERR-004、REQ-LAUNCH-ERR-005、REQ-LAUNCH-ERR-006）。@go ExplainFailure @stateful @errors @req REQ-LAUNCH-MAP-001 */
  explainFailure(error: unknown, gameDir: Path): MapFailureExplanation;
}

/** 阶段工具调用参数。@req REQ-LAUNCH-MAP-007 @go MapToolInvocation */
export interface MapToolInvocation {
  readonly phase: MapBuildPhaseLabel;
  /** <programDir>/tools/<script> */
  readonly programPath: Path;
  readonly args: readonly string[];
  /** 子进程追加环境变量：CODRIVER_NATIVE_DIR/FORCE_COLOR=0/NO_COLOR=1（在父 env 上合并）。 */
  readonly env: Readonly<Record<string, string>>;
  /** 输出日志文件 <home>/logs/map-<label>.log。 */
  readonly logFile: Path;
  /** node 解释器前置参数：["--max-old-space-size=12288"]。 */
  readonly nodeArgs: readonly string[];
}

/** 工具执行结果。@req REQ-LAUNCH-MAP-007 @go MapToolResult */
export interface MapToolResult {
  /** @units process-exit-code */
  readonly exitCode: number;
  readonly logFile: Path;
}

/**
 * 阶段工具执行器（对应原实现 runNode）。
 * 行为：spawn(node, nodeArgs + [programPath] + args, env 合并)；stdout/stderr 写入 logFile，
 * 并按行（\r 或 \n 切分）回调非空 trim 行；退出码 0 → resolve，否则 → 抛 MapToolError。
 * @req REQ-LAUNCH-MAP-007 @go MapToolRunner
 */
export interface MapToolRunner {
  /** @go Run @async @stateful @req REQ-LAUNCH-MAP-007 */
  runTool(invocation: MapToolInvocation, onLine: LauncherCallback<string>): Promise<MapToolResult>;
}

/** 工具失败错误（携带阶段/退出码/日志路径，供分类器使用）。@req REQ-LAUNCH-MAP-007 @go MapToolError */
export interface MapToolError {
  readonly phase: MapBuildPhaseLabel;
  /** @units process-exit-code */
  readonly exitCode: number;
  readonly message: string;
  readonly logFile: Path;
}

/** 失败日志尾部读取（最后 N 个非空行，join "\n"；读取失败 → ""）。@req REQ-LAUNCH-ERR-001 @go LogTailReader */
export interface LogTailReader {
  /** @default maxLines=30 @go ReadTail @stateful @req REQ-LAUNCH-ERR-001 @units count */
  readTail(logFile: Path, maxLines: number): string;
}

/** 失败分类器（纯函数优先实现，便于 P3 用黄金输入断言）。@req REQ-LAUNCH-ERR-002 @go FailureClassifier */
export interface FailureClassifier {
  /**
   * 优先级：tail 匹配 /heap out of memory|Allocation failed|ENOMEM/i 或 code===134 → memory；
   * 否则 /ENOSPC|no space left/i → disk；否则 /EPERM|EACCES|EBUSY/i → locked；
   * 否则 generic。
   * @go Classify
 * @pure @req REQ-LAUNCH-ERR-002
 * @units process-exit-code
   */
  classify(tail: string, exitCode: Nullable<number>): MapFailureKind;
}

/** 报告构建器（reason/reportUrl 格式契约；REQ-LAUNCH-ERR-003、REQ-LAUNCH-ERR-004、REQ-LAUNCH-ERR-005、REQ-LAUNCH-ERR-006）。@req REQ-LAUNCH-ERR-005 @req REQ-LAUNCH-ERR-006 @go FailureReportBuilder */
export interface FailureReportBuilder {
  /** @go Build @pure @req REQ-LAUNCH-ERR-005 */
  build(input: FailureReportInput): MapFailureExplanation;
}

/** 报告构建输入。@req REQ-LAUNCH-ERR-005 @go FailureReportInput */
export interface FailureReportInput {
  readonly failureKind: MapFailureKind;
  readonly phase: Nullable<MapBuildPhaseLabel>;
  readonly errorMessage: string;
  /** 日志尾（最后 30 行；空串合法）。 */
  readonly logTail: string;
  readonly gameDir: Path;
  readonly platform: PlatformInfo;
  /** @units gibibytes */
  readonly totalRamGb: number;
  /** @units gibibytes */
  readonly freeRamGb: number;
}

/** 阶段显示名（generic 原因与报告标题用）。@req REQ-LAUNCH-ERR-003 @go PhaseDisplayNames */
export declare const PHASE_DISPLAY_NAMES: Readonly<Record<MapBuildPhaseLabel, string>>;

/** 地图产物/工具文件名常量。@req REQ-LAUNCH-MAP-003 @req REQ-LAUNCH-MAP-006 @req REQ-LAUNCH-MAP-009 @go MapArtifacts */
export interface MapArtifacts {
  readonly parserGraphFile: 'usa-graph.json';
  readonly generatedGraphFile: 'usa-graph.json';
  readonly generatedMapFile: 'ats.geojson';
  readonly finalMapFile: 'usa-map.geojson';
  readonly parserScript: 'parser.mjs';
  readonly generatorScript: 'generator.mjs';
  readonly nodeMemoryArg: '--max-old-space-size=12288';
  readonly nativeDirEnvKey: 'CODRIVER_NATIVE_DIR';
}

/** 产物常量表。@go MAP_ARTIFACTS @req REQ-LAUNCH-MAP-006 */
export declare const MAP_ARTIFACTS: MapArtifacts;

/**
 * 地图编排（重试循环；REQ-LAUNCH-MAP-012）：
 * loop { try build → set map ok（"Up to date" | "Built in <n> min"）；break }
 *      catch { explainFailure → status.setError → setStep(map, fail) → 等 RetrySignal →
 *              status.clearError → 继续 }（无限重试；错误期间页面显示错误块与报告链接）。
 * @req REQ-LAUNCH-MAP-012 @go MapBuildController
 */
export interface MapBuildController {
  /** @req REQ-LAUNCH-MAP-012 @go RunWithRetry @async @stateful */
  runWithRetry(context: MapBuildContext, retry: RetrySignal): Promise<LaunchBuildResult>;
}

// ============================================================================
// 7. VoiceDownloader — 语音包下载与降级（REQ-LAUNCH-VOICE-001、REQ-LAUNCH-VOICE-002、REQ-LAUNCH-VOICE-003、REQ-LAUNCH-VOICE-004）
// ============================================================================

/** 语音资源规格。@req REQ-LAUNCH-VOICE-002 @req REQ-LAUNCH-VOICE-003 @go VoiceAssetSpec */
export interface VoiceAssetSpec {
  /** 模型名（同时用作文件名前缀）："en_US-amy-medium"。 */
  readonly name: string;
  /** Piper 官方语音库基址（以 / 结尾）。 */
  readonly baseUrl: string;
  /** 模型文件：<name>.onnx。 */
  readonly modelFileName: string;
  /** 模型配置：<name>.onnx.json。 */
  readonly configFileName: string;
  /** 就绪文案："Amy is ready"。@req REQ-LAUNCH-VOICE-001 */
  readonly readyMessage: string;
  /** 下载中文案："Downloading from the Piper voice library (60 MB)…"。@req REQ-LAUNCH-VOICE-002 */
  readonly runMessage: string;
  /** 进度细节模板（替换 <pct>）："Downloading from the Piper voice library, <pct> %"。@req REQ-LAUNCH-VOICE-002 */
  readonly progressDetailTemplate: string;
}

/** 默认语音资源常量。@req REQ-LAUNCH-VOICE-002 @req REQ-LAUNCH-VOICE-003 @go DEFAULT_VOICE_ASSET */
export declare const DEFAULT_VOICE_ASSET: VoiceAssetSpec;

/** 语音步骤结果（ok|warn + detail；失败仅降级不阻断）。@req REQ-LAUNCH-VOICE-001 @req REQ-LAUNCH-VOICE-004 @go VoiceEnsureResult */
export interface VoiceEnsureResult {
  readonly state: 'ok' | 'warn';
  readonly detail: string;
}

// 出站 HTTP 类型全部 re-export protocol.ts（见 §3 顶部）；本地仅保留下载进度/错误模型。


/** 下载进度。@req REQ-LAUNCH-VOICE-002 @req REQ-LAUNCH-VOICE-003 @go DownloadProgress */
export interface DownloadProgress {
  /** @units bytes */
  readonly receivedBytes: number;
  /** content-length；缺失 → null。@units bytes */
  readonly totalBytes: Nullable<number>;
  /** totalBytes 存在时 = received/total（0..1），否则 null。 @units ratio */
  readonly fraction: Nullable<Fraction>;
}

/**
 * 原子下载器（原实现 download(url,to,onProgress) 的接口化）。
 * 精确行为（REQ-LAUNCH-VOICE-003）：
 *   1) fetch(url, redirect=follow)；
 *   2) !ok || body==null → 抛 DownloadError("download failed: HTTP <status>")；
 *   3) 写 <to>.part（渐进写；write 返回 false → 等 drain；流 error → 记录 failure）；
 *   4) 每块后若 content-length 存在 → onProgress；
 *   5) 完成后结束写入器；failure 出现（含关闭阶段）→ 抛出；否则 rename(<part>,<to>)（原子替换）；
 *   6) 任何异常 → destroy 写入器 + 删除 .part（忽略删除错误）+ 原样抛出。
 * @req REQ-LAUNCH-VOICE-003 @go AtomicDownloader
 */
export interface AtomicDownloader {
  /** @go Download @async @stateful @mutates @req REQ-LAUNCH-VOICE-003 */
  download(url: string, destination: Path, onProgress: LauncherCallback<DownloadProgress>): Promise<void>;
}

/** 下载错误（Go: error；消息格式为契约）。@req REQ-LAUNCH-VOICE-003 @go DownloadError */
export interface DownloadError {
  readonly message: string;
  /** @units http-status */
  readonly httpStatus: Nullable<number>;
}

/** 语音本地缓存检查。@req REQ-LAUNCH-VOICE-001 @go VoiceCache */
export interface VoiceCache {
  /** 模型与配置两文件都存在 → true（仅存在性，不校验内容；CLEANUP-LAUNCH-018）。@go IsReady @stateful @req REQ-LAUNCH-VOICE-001 */
  isReady(layout: UserDataLayout): boolean;
}

/**
 * 语音下载器（getVoice 的接口化）。
 * ensure：缓存就绪 → {state:'ok', detail:readyMessage}；
 * 否则 setStep(voice, run, runMessage, 0) → 下载 config（无进度回调）→ 下载 model
 * （进度回调更新 step.progress/detail）→ setStep(voice, ok, readyMessage, 1)；
 * 任何异常 → {state:'warn', detail: "Couldn't download (<message>), the <nativeVoiceLabel> is used for now"}
 * （<message> = Error.message 或 String(err)），不重试、不阻断。
 * @req REQ-LAUNCH-VOICE-001 @req REQ-LAUNCH-VOICE-002 @req REQ-LAUNCH-VOICE-003 @req REQ-LAUNCH-VOICE-004 @go VoiceDownloader
 */
export interface VoiceDownloader {
  /** @go Ensure @async @stateful @req REQ-LAUNCH-VOICE-001 */
  ensure(context: LauncherContext, status: StatusSource): Promise<VoiceEnsureResult>;
}

/** 语音降级文案格式化。@req REQ-LAUNCH-VOICE-004 @go VoiceMessageCatalog */
export interface VoiceMessageCatalog {
  /** "Couldn't download (<msg>), the <nativeVoiceLabel> is used for now"。@go CouldNotDownload @pure @req REQ-LAUNCH-VOICE-004 */
  couldNotDownload(message: string, nativeVoiceLabel: string): string;
  /** "download failed: HTTP <status>"。@go DownloadFailed @pure @req REQ-LAUNCH-VOICE-004 @units http-status */
  downloadFailed(httpStatus: number): string;
}

/** 语音文案常量表。@go VOICE_MESSAGES @req REQ-LAUNCH-VOICE-004 */
export declare const VOICE_MESSAGES: VoiceMessageCatalog;

/** 下载的 content-length 头名。@go CONTENT_LENGTH_HEADER @req REQ-LAUNCH-VOICE-003 */
export declare const CONTENT_LENGTH_HEADER: 'content-length';

// ============================================================================
// 8. ServerHandoff — server 子进程交接（REQ-LAUNCH-SERVER-001、REQ-LAUNCH-SERVER-002、REQ-LAUNCH-SERVER-003、REQ-LAUNCH-SERVER-004、REQ-LAUNCH-SERVER-005）
// ============================================================================

/** 交接时序常量。@req REQ-LAUNCH-SERVER-001 @req REQ-LAUNCH-SERVER-003 @go HandoffTiming */
export interface HandoffTiming {
  /** 1800ms 固定等待（让 setup 页在关闭前再轮询到最终状态）。@units ms @default 1800 */
  readonly pageHandoffDelayMillis: Milliseconds;
  /** setup 页面轮询间隔（与服务端等待的匹配依据）。@units ms @default 800 */
  readonly pagePollIntervalMillis: Milliseconds;
}

/** 交接时序常量表。@req REQ-LAUNCH-SERVER-001 @go HANDOFF_TIMING */
export declare const HANDOFF_TIMING: HandoffTiming;

/** server 子进程环境契约（launcher 显式注入/覆盖）。@req REQ-LAUNCH-SERVER-002 @go ServerEnvironment */
export interface ServerEnvironment {
  readonly CODRIVER_PROGRAM_DIR: Path;
  readonly CODRIVER_HOME: Path;
  readonly CODRIVER_WEB_DIR: Path;
  readonly CODRIVER_MAPLIBRE_DIR: Path;
  readonly CODRIVER_PIPER_EXE: Path;
  readonly CODRIVER_GAME_DOCS: Path;
  readonly CODRIVER_PORT: string;
}

/** server 环境变量键名常量。@req REQ-LAUNCH-SERVER-002 @go SERVER_ENV_KEYS */
export declare const SERVER_ENV_KEYS: Readonly<Record<keyof ServerEnvironment, string>>;

/** server spawn 规格。@req REQ-LAUNCH-SERVER-002 @go ServerSpawnSpec */
export interface ServerSpawnSpec {
  /** 解释器 = process.execPath（安装布局 <install>/node/node[.exe]）。 */
  readonly executable: Path;
  /** 前置参数 ["--max-old-space-size=12288"]。 */
  readonly nodeArgs: readonly string[];
  /** <programDir>/server.mjs。 */
  readonly scriptPath: Path;
  /** 合并后的环境（父 env + ServerEnvironment）。 */
  readonly env: Readonly<Record<string, string>>;
  readonly windowsHide: boolean;
}

/** server 句柄（就绪/退出/停止）。@req REQ-LAUNCH-SERVER-003 @req REQ-LAUNCH-SERVER-004 @go ServerHandle  @req REQ-LAUNCH-GO-006 */
export interface ServerHandle {
  /** 等待 stdout/stderr 出现 /ready: open/（无超时）。@req REQ-LAUNCH-SERVER-003 @go WaitReady @async @stateful */
  waitReady(): Promise<void>;
  /** 等待退出；code=null 表示被信号终止。@req REQ-LAUNCH-SERVER-004 @go WaitExit @async @stateful @units process-exit-code */
  waitExit(): Promise<Nullable<number>>;
  /** 请求停止（转发终止信号；原实现无显式停止）。@go Stop @stateful @req REQ-LAUNCH-SERVER-003 */
  stop(): void;
}

/** 就绪行检测器。@req REQ-LAUNCH-SERVER-003 @go ServerReadyDetector */
export interface ServerReadyDetector {
  /** 数据块解码文本中是否包含 "ready: open"。@go IsReadyChunk @pure @req REQ-LAUNCH-SERVER-003 */
  isReadyChunk(text: string): boolean;
}

/** 输出转发（原实现：同时写 server.log 与 launcher stdout；另见 map-<label>.log，REQ-LAUNCH-HOME-003）。@req REQ-LAUNCH-SERVER-003 @req REQ-LAUNCH-HOME-003 @go OutputTee */
export interface OutputTee {
  /** 写一块原始字节（文件）并转发到 stdout。@go Write @stateful @mutates @req REQ-LAUNCH-SERVER-003 @units bytes */
  write(chunk: Bytes): void;
  /** 关闭文件写流。@go Close @stateful @mutates @req REQ-LAUNCH-SERVER-003 */
  close(): void;
}

/**
 * server 交接编排（ServerStep 的实现契约）。
 * 顺序（REQ-LAUNCH-SERVER-001、REQ-LAUNCH-SERVER-002、REQ-LAUNCH-SERVER-003、REQ-LAUNCH-SERVER-004）：
 *   1) setStep(server, run, "Loading the map (about a minute)…")；
 *   2) await delay.sleep(1800)（让页面拿到最后状态）；
 *   3) setupServer.closeAllConnections(); await setupServer.close()；
 *   4) spawn server（ServerSpawnSpec）；stdout+stderr → OutputTee；匹配 ready → setStep(server, ok, "Running")；
 *   5) 子进程退出 → log("Co-Driver server stopped (exit <code>)") → exit(code ?? 0)。
 * 无就绪超时（REQ-LAUNCH-SERVER-005）：ready 前不推进/不报错。
 * @req REQ-LAUNCH-SERVER-001 @req REQ-LAUNCH-SERVER-002 @req REQ-LAUNCH-SERVER-003 @req REQ-LAUNCH-SERVER-004 @req REQ-LAUNCH-SERVER-005 @go ServerHandoff
 * @req REQ-LAUNCH-GO-005
 */
export interface ServerHandoff {
  /** @go Handoff @async @stateful @req REQ-LAUNCH-SERVER-001 */
  handoff(input: ServerHandoffInput): Promise<ServerHandle>;
}

/** 交接输入。@req REQ-LAUNCH-SERVER-001 @go ServerHandoffInput */
export interface ServerHandoffInput {
  readonly config: LauncherConfig;
  readonly layout: UserDataLayout;
  readonly gameDocs: Path;
  /** @units tcp-port */
  readonly port: number;
  readonly host: Host;
  readonly processes: ProcessRunner;
  readonly delay: Delay;
  readonly exit: LauncherExit;
  readonly stdout: StdoutWriter;
}

/** server 子进程启动能力（Go: os/exec；测试替换）。@go ServerLauncher @req REQ-LAUNCH-SERVER-002 */
export interface ServerLauncher {
  /** @go Spawn @stateful @req REQ-LAUNCH-SERVER-002 */
  spawn(spec: ServerSpawnSpec): ChildHandle;
}

// ============================================================================
// 9. 错误处理 / 进程契约 / 数据契约
// ============================================================================

/**
 * 全局错误处理器（原实现 process.on('uncaughtException') + main().catch 的接口化）。
 * 行为：设置 status.error = String(error)；记录 "ERROR <error>"；**不退出进程**。
 * @req REQ-LAUNCH-ERR-007 @req REQ-LAUNCH-ERR-008 @go ErrorReporter
 */
export interface ErrorReporter {
  /** @req REQ-LAUNCH-ERR-007 @go UncaughtException @stateful @mutates */
  uncaughtException(error: unknown): void;
  /** @req REQ-LAUNCH-ERR-008 @go MainRejected @stateful @mutates */
  mainRejected(error: unknown): void;
}

/** 进程级错误钩子接入能力（Go: recover + os/signal；测试可替换）。@go ProcessErrorHooks @req REQ-LAUNCH-ERR-007 */
export interface ProcessErrorHooks {
  /** 注册未捕获异常处理器（每个进程一次）。@go OnUncaughtException @stateful @req REQ-LAUNCH-ERR-007 */
  onUncaughtException(handler: LauncherCallback<unknown>): void;
}

/**
 * CLI/进程契约（原实现事实；负向契约见 REQ-LAUNCH-CLI-001、REQ-LAUNCH-CLI-002、REQ-LAUNCH-CLI-003、REQ-LAUNCH-CLI-004）。
 *   - 不接受命令行参数（忽略 argv[2..]）；@req REQ-LAUNCH-CLI-001
 *   - stdout = 启动横幅 + log 行 + server 输出转发；stderr 不主动写；@req REQ-LAUNCH-CLI-002
 *   - 退出码：正常路径 = server 退出码（null→0）；早期失败通常 0（无显式 exit）；@req REQ-LAUNCH-CLI-003
 *   - 单实例仅靠 /api/connect 探测，无锁（Q-LAUNCH-07）。@req REQ-LAUNCH-CLI-004
 *   - 无 CLI 参数、无 SIGINT/SIGTERM 处理器（REQ-LAUNCH-FLOW-007）@req REQ-LAUNCH-FLOW-007
 * @go LauncherCLI
 * @req REQ-LAUNCH-GO-002
 */
export interface LauncherCLI {
  /** @req REQ-LAUNCH-CLI-001 @req REQ-LAUNCH-CLI-002 @req REQ-LAUNCH-CLI-003 @req REQ-LAUNCH-CLI-004 @go Run @async @stateful */
  run(args: readonly string[]): Promise<void>;
}

/** 环境变量契约（launcher 读取 + 传给子进程的键名）。@req REQ-LAUNCH-FLOW-002 等 @go EnvironmentContract  @req REQ-LAUNCH-GO-003 @req REQ-LAUNCH-GO-004 @req REQ-LAUNCH-GO-010 */
export interface EnvironmentContract {
  /** launcher 读取的环境变量键。 */
  readonly readKeys: {
    readonly port: 'CODRIVER_PORT';
    readonly home: 'CODRIVER_HOME';
    readonly noPlugin: 'CODRIVER_NO_PLUGIN';
    readonly noBrowser: 'CODRIVER_NO_BROWSER';
    readonly gameDocs: 'CODRIVER_GAME_DOCS';
  };
  /** launcher 注入给工具子进程的键。@req REQ-LAUNCH-MAP-007 */
  readonly toolEnvKeys: {
    readonly nativeDir: 'CODRIVER_NATIVE_DIR';
    readonly forceColor: 'FORCE_COLOR';
    readonly noColor: 'NO_COLOR';
  };
  /** launcher 注入给 server 子进程的键。@req REQ-LAUNCH-SERVER-002 */
  readonly serverEnvKeys: typeof SERVER_ENV_KEYS;
}

/** 环境变量契约常量。@go ENVIRONMENT_CONTRACT @req REQ-LAUNCH-FLOW-002 */
export declare const ENVIRONMENT_CONTRACT: EnvironmentContract;

/** 地图构建戳（stamp.json）。@req REQ-LAUNCH-MAP-010 @json @go MapStamp */
export interface MapStamp {
  readonly fingerprint: GameFingerprint;
  /** 构建者版本（不参与就绪判定）。 */
  readonly builder: AppVersion;
}

/** 断点续建记录（progress.json）。@req REQ-LAUNCH-MAP-009 @json @go MapProgress */
export interface MapProgress {
  readonly fingerprint: GameFingerprint;
  /** 已完成阶段（顺序前缀）。 */
  readonly phases: readonly MapBuildPhaseLabel[];
}

/**
 * 数据契约汇总（文件路径/JSON schema 的权威索引；实现见 REQ-LAUNCH §11）。
 * @req REQ-LAUNCH-HOME-001 @req REQ-LAUNCH-MAP-009 @req REQ-LAUNCH-MAP-010 @req REQ-LAUNCH-GAME-001 @req REQ-LAUNCH-PLUGIN-007
 * @go DataContracts
 */
export interface LauncherDataContracts {
  /** <home>/launcher.json。 */
  readonly settings: LauncherSettings;
  /** <home>/map/stamp.json。 */
  readonly stamp: MapStamp;
  /** <home>/map/progress.json。 */
  readonly progress: MapProgress;
  /** <home>/plugin-paths.txt（每行路径，换行见平台）。 */
  readonly pluginListFile: Path;
  /** GET /setup/status body。 */
  readonly statusJson: LauncherStatusJson;
}

/**
 * 启动器工厂装配（P2 重实现与 Go main 的装配点）。
 * @req REQ-LAUNCH-FLOW-004 @go LauncherAssembler
 */
export interface LauncherAssembler {
  /** 组装 Launcher（构造 config/ports/各 step/诊断器，无副作用）。@go Assemble @pure @req REQ-LAUNCH-FLOW-004 */
  assemble(config: LauncherConfig, ports: LauncherPorts): Launcher;
}

// ============================================================================
// 10. 接口 ↔ REQ 覆盖索引（供 INTERFACE-MAP-LAUNCH.md 校验）
// ============================================================================
//
// | REQ 组            | 承载声明                                                             |
// |-------------------|----------------------------------------------------------------------|
// | FLOW-001..007     | LauncherConfig、Launcher、LauncherFlow、ConnectProbe、LauncherCLI     |
// | HOME-001..003     | LauncherContext.layout、UserDataLayout（platform.ts）、StdoutWriter    |
// | STATE-001..004    | StepId、StepState、StepDefinition、StepStatus、LauncherStatusJson、StatusSource |
// | SETUP-001..007    | InternalHttpServer、SetupHandlers、SetupServer、SETUP_PATHS、SetupCorrectedSemantics |
// | PAGE-001..005     | SetupPageProtocol、SetupPageRenderModel、SetupPageController          |
// | GAME-001..005     | LauncherSettings、LauncherSettingsStore、GameStep、GameDirSignal       |
// | PLUGIN-001..009   | PluginStep、PluginStepOrchestrator、PluginMessageCatalog、PluginDetailSuffixes |
// | MAP-001..012      | MapBuildPipeline、MapPhaseSpec、MAP_PHASES、MapToolRunner、MapBuildController |
// | ERR-001..009      | MapFailureExplanation、FailureClassifier、FailureReportBuilder、ErrorReporter |
// | VOICE-001..004    | VoiceDownloader、VoiceAssetSpec、AtomicDownloader、VoiceMessageCatalog |
// | SERVER-001..005   | ServerHandoff、ServerHandle、ServerSpawnSpec、ServerEnvironment、HANDOFF_TIMING |
// | CLI-001..004      | LauncherCLI、ExitCode 语义、EnvironmentContract                       |
//
// 校验：启动器接口覆盖 REQ-LAUNCH 全部 74 条（脚本核对：接口文件中的 @req 引用集合 ⊇ REQ 集合）。



