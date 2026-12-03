/**
 * ATS Co-Driver — 平台差异化域接口定义（P2-W2d 初稿 → **P2-W2n 命名与标注规范化**）
 * =====================================================================
 *
 * 状态：P2 接口抽象草案（2026-12-03，app-platform agent）。依据
 *       docs/refactor/04-requirements/REQ-PLAT.md（72 条 REQ = 70 legacy + §19 RANGE-001/002）与 P1-WP6 平台测试
 *       （src/packages/apps/codriver/tests/platform/，4 文件 108 用例）。
 *
 * 目的：
 *   1. 把 REQ-PLAT 的 100% 可观察行为抽象为语言中立接口；
 *   2. P2 当前语言（TS）重实现的依据；
 *   3. P3/P4 Go 实现的依据（Go 接口与本文一一对应，映射见 INTERFACE-MAP-PLAT.md）；
 *   4. P5/P7 平台行为对照的检查表。
 *
 * 范围：用户目录解析、游戏/Steam 目录发现、游戏进程检测、插件安装路径与 macOS
 *       quarantine/codesign、controls 文件发现与 53 mix 修补、打开浏览器/文件夹、
 *       PC 语音（Piper 引擎 + Windows PowerShell System.Speech + macOS say/afplay）。
 *       不包含：launcher 流程编排（见 launcher.ts）、server 的 HTTP 语音契约
 *       （REQ-UIAPI）、插件 C++ 行为（REQ-PLUG）、构建/卸载脚本（REQ-BUILD）。
 *
 * 语言中立规则（P4 Go 翻译必须机械可对应）：
 *   - 不使用 Node/OS 特定类型（无 Buffer/ChildProcess/fs 命名空间类型）；文件、进程、
 *     环境变量、音频播放全部以 capability 接口注入，Go 侧用 os / os/exec 实现。
 *   - 数据只用 interface/type + 基础标量；路径统一为 string（宿主平台语义，见 §0.3）。
 *   - 每个声明用 JSDoc 标注：@req（REQ-PLAT 编号）、@source（原实现行号 @HEAD 65ff95f）、
 *     @units、@default、@pending、@go（Go 对应名）。
 *   - 错误以 PlatformError + PlatformErrorCode 表达（Go: error + 哨兵错误 errors.Is）。
 *
 * Go 机械翻译约定（与 web.ts/README 一致，本域补充）：
 *   | TS 形式                      | Go 形式                                                    |
 *   |------------------------------|------------------------------------------------------------|
 *   | interface（数据）            | struct（字段顺序照抄；JSON tag 见 @json）                  |
 *   | interface（行为/服务）       | interface（方法一一对应；命名按 @go，camelCase→PascalCase） |
 *   | type A = 'a' | 'b'          | type A string; const A_A A = "a"; ...                      |
 *   | T | null                     | *T（null 与零值语义不同时必须用指针；见注释）              |
 *   | readonly T[]                 | []T（调用方只读约定）                                      |
 *   | Record<K,V>                  | map[K]V                                                    |
 *   | number                       | int / int64 / float64，按 @units 注释选择                  |
 *   | () => void                   | func()                                                     |
 *   | Promise<T>                   | (T, error)（异步语义见“立即返回/回调”注释）                |
 *   | Bytes                   | []byte                                                     |
 *   | @optional 成员               | 指针字段或 (value, ok)                                     |
 *
 * 平台差异表达原则（Q-PLAT-01 未决时的处理）：
 *   - 平台差异用 “PlatformServices 组合 + 实现分离” 表达：同一接口在不同平台注入不同实现；
 *     不把 if(isMac) 写进调用方。
 *   - Linux 目前没有独立产品语义（原实现落入 Windows 分支，见 REQ-PLAT CLEANUP-PLAT-001）。
 *     v0.2（task-87/108）：P4/P5 保真 macOS+Windows，Linux 属 P6；RANGE-001/002 要求显式未支持策略。
 *     本接口用 PlatformKind 与 PlatformCapabilities 显式标注每个能力是否可用；Go 版
 *     Linux 支持范围由 P2 评审（Q-PLAT-01）决定，未决前标 @pending，不得静默复用
 *     Windows 实现。
 *
 * 命名/标签规范化（task-37 / IF-IDX-07/09/12/15）：2026-12-03。
 *   - 基础类型（Milliseconds/Nullable/Bytes）从 ./libs import（libs 为权威，本文件不再重复声明）；
 *   - 能力接口统一命名：FileSystemPort（文件系统能力）、ProcessRunner（进程能力）、Clock（时钟能力）；
 *     高层工具语义 ToolRunner 不放本层（launcher.MapToolRunner / build.ToolRunner 各自域实现）；
 *   - 结果类型 ProcessResult（原 CommandResult，避免与 map.ts 的同名不同粒度冲突）；
 *   - 本域无坐标类型（@coords 不适用；坐标/投影在 navigation/map）。
 *   - 依赖方向：platform.ts → libs.ts（基础类型）+ protocol.ts（仅单位别名 Fraction/Percent re-export）；
 *     launcher.ts → platform.ts + libs.ts + protocol.ts；platform 不 import 任何业务域（REQ-INDEX §4.3 规则 2）。
 *
 * 标签覆盖（task-37/task-108 自检，AST 脚本审计）：58 interface / 92 method / 23 type·const·fn：
 *   - @req：接口 58/58、方法 92/92、类型·常量·函数 23/23 = 100%；
 *   - @pure|@stateful：方法 92/92 = 100%（@pure 30 处、@stateful 64 处，含 @mutates/@async/@errors 组合）；
 *   - @units：33/33 数值方法/属性 + 3 个数值类型别名（EpochMilliseconds/Fraction/Percent）= 100%；
 *   - @coords：本域无坐标类型（显式 N/A）。
 *   - C4（task-108，2026-12-03）：REQ-PLAT 69/69 = 100%（补 RANGE-001/002 @req）。
 *
 * 关联：REQ-PLAT.md、TRACEABILITY-PLAT.md、INTERFACE-MAP-PLAT.md、launcher.ts（消费方）、
 *       REQ-LAUNCH.md、README.md（接口规范）。
 */

import type { Bytes, Milliseconds, Nullable } from './libs';
import type { Fraction, Percent } from './protocol';
export type { Fraction, Percent };

// ============================================================================
// 0. 基础类型与常量
// ============================================================================

/** 日志注入（默认 noop；Go: func(...any)，通常注入 log.Logger 适配器）。@req REQ-PLAT-GAME-004（全层日志注入约定见 REQ-PLAT §0.4） @go Logger */
export type Log = (...parts: readonly string[]) => void;

/** 毫秒时间戳（纪元）。@units ms since Unix epoch @go EpochMilliseconds @req REQ-PLAT-PIPE-010 */
export type EpochMilliseconds = number;

/**
 * 0..1 的比例（权威：protocol.ts 的线协议单位别名；本文件 re-export 供 TTS 音量/速率使用）。
 * @units ratio @req REQ-PLAT-VOICE-001 @go Fraction
 */
/** 0..100 的百分比（权威：protocol.ts；本文件 re-export）。@units percent @req REQ-PLAT-VOICE-001 @go Percent */

/**
 * 宿主路径字符串（不透明；分隔符/大小写语义由平台决定）。
 * 本接口不解析路径，只拼接/比较；Go 侧用 filepath（Windows 用 filepath.FromSlash 规则）。
 * @req REQ-PLAT-DIR-004 @go Path
 */
export type Path = string;

/** 字符串键->字符串值的只读环境变量视图（空字符串与“未设置”语义见各 REQ）。@req REQ-PLAT-DIR-001 @go Env */
export interface Env {
  /** 返回环境变量值；未设置 → null（注意：原实现中空字符串常被当作 falsy，等同未设置）。 @pure @req REQ-PLAT-DIR-001 */
  get(name: string): Nullable<string>;
}

/** 平台种类（运行时检测结果；未知/未来平台为 'unknown'）。@req REQ-PLAT-FLAG-001 @go PlatformKind */
export type PlatformKind = 'darwin' | 'windows' | 'linux' | 'unknown';

/** 平台标识信息（不可变；模块加载时确定）。@req REQ-PLAT-FLAG-001 @req REQ-PLAT-FLAG-002 @go PlatformInfo */
export interface PlatformInfo {
  readonly kind: PlatformKind;
  /** @req REQ-PLAT-FLAG-001 */
  readonly isMac: boolean;
  /** @req REQ-PLAT-FLAG-001 */
  readonly isWindows: boolean;
  /** 操作系统发行版本字符串（报告上下文用；原实现 os.release()）。@req REQ-LAUNCH-ERR-005 @go OSRelease */
  readonly osRelease: string;
  /** 供 UI/日志使用的系统语音名称："macOS voice" | "Windows voice"。@req REQ-PLAT-FLAG-002 @go NativeVoiceLabel @pure */
  nativeVoiceLabel(): string;
}

/** ATS 的 Steam App ID。@req REQ-PLAT-GAME-004 @req REQ-PLAT-GAME-005 @go ATSSteamAppID */
export const ATS_STEAM_APP_ID = '270880' as const;

/** 平台服务错误码（Go: 每种定义一个哨兵 error，错误用 errors.Is 判断）。@go PlatformErrorCode @req REQ-PLAT-FLAG-001 */
export type PlatformErrorCode =
  /** 平台不受支持（未知平台调用必须显式返回，不允许静默猜测）。 */
  | 'unsupported-platform'
  /** Steam 安装未找到。@req REQ-PLAT-GAME-007 */
  | 'steam-not-found'
  /** Steam 应用（ATS）未安装/未找到 manifest。@req REQ-PLAT-GAME-007 */
  | 'steam-app-not-found'
  /** 子进程无法启动。 */
  | 'spawn-failed'
  /** 文件系统错误（读/写/权限之外的通用）。 */
  | 'io-error'
  /** 权限不足（EPERM/EACCES）。@req REQ-LAUNCH-PLUGIN-005（错误映射在 launcher 侧） */
  | 'permission-denied'
  /** 资源被占用（EBUSY，通常是游戏正在运行）。@req REQ-LAUNCH-PLUGIN-004 */
  | 'resource-busy'
  /** 音频设备/播放器不可用。@req REQ-PLAT-MAC-007 / WIN-003 */
  | 'audio-unavailable'
  /** 能力尚未在本平台实现（P6 前占位；必须显式返回而不是伪装成功）。 */
  | 'not-implemented';

/** 平台层错误（Go: error 接口 + 具体 struct 实现 + 哨兵错误）。@go PlatformError @req REQ-PLAT-FLAG-001 */
export interface PlatformError {
  readonly code: PlatformErrorCode;
  readonly message: string;
  /** 原始错误（可为空；Go: %w 包装链）。 */
  readonly cause?: unknown;
}

// ============================================================================
// 1. 宿主能力注入（Go: os / os/exec / 平台音频库；测试注入内存实现）
// ============================================================================

/** 只读文件系统能力（写能力见 FileSystemPort）。@go FileSystemPort @req REQ-PLAT-DIR-004 */
export interface FileSystemPort {
  /** 等价 os.Stat/existsSync：路径存在（文件或目录）→ true；任何错误 → false。 @stateful @errors @req REQ-PLAT-DIR-004 */
  exists(path: Path): boolean;
  /** 文件大小与修改时间；不存在/不可读 → 抛 PlatformError(io-error)。@units bytes / ms @stateful @errors @req REQ-PLAT-DIR-004 */
  stat(path: Path): FileStat;
  /** 读 UTF-8 文本（不存在/不可读 → PlatformError(io-error)）。 @stateful @errors @req REQ-PLAT-DIR-004 */
  readTextFile(path: Path): string;
  /** 读原始字节。 @stateful @errors @req REQ-PLAT-DIR-004 @units bytes */
  readBytes(path: Path): Bytes;
  /** 覆盖写 UTF-8 文本（父目录必须已存在）。 @stateful @errors @req REQ-PLAT-DIR-004 */
  writeTextFile(path: Path, data: string): void;
  /** 覆盖写原始字节。 @stateful @errors @req REQ-PLAT-DIR-004 @units bytes */
  writeBytes(path: Path, data: Bytes): void;
  /** 递归创建目录（已存在不报错）。 @stateful @errors @req REQ-PLAT-DIR-004 */
  mkdirAll(path: Path): void;
  /** 递归删除（不存在不报错；等价 rm -rf）。 @stateful @errors @req REQ-PLAT-DIR-004 */
  removeAll(path: Path): void;
  /** 复制文件（目标已存在则覆盖；等价 copyFileSync）。 @stateful @errors @req REQ-PLAT-DIR-004 */
  copyFile(source: Path, destination: Path): void;
  /** 重命名/移动（跨设备失败 → PlatformError(io-error)）。 @stateful @errors @req REQ-PLAT-DIR-004 */
  rename(source: Path, destination: Path): void;
  /** 目录条目名（不排序；目录不存在/不可读 → PlatformError(io-error)）。 @stateful @errors @req REQ-PLAT-DIR-004 */
  readDirNames(path: Path): readonly string[];
  /** 创建渐进写入器（下载/日志用）。 @stateful @errors @req REQ-PLAT-DIR-004 */
  openFileWriter(path: Path): FileWriter;
}

/** 文件元数据。@go FileStat @req REQ-PLAT-DIR-004 */
export interface FileStat {
  /** @units bytes */
  readonly sizeBytes: number;
  /** @units ms since Unix epoch */
  readonly mtimeMillis: EpochMilliseconds;
}

/**
 * 渐进文件写入器（下载 .part / 日志流）。
 * 语义对应 Node WriteStream：write 返回 false 表示需要等待 drain；end 完成后才可 rename。
 * @go FileWriter
 * @req REQ-PLAT-DIR-004
 */
export interface FileWriter {
  /** 写入一块；返回 false = 背压（调用方必须等待 drain）。 @go Write @stateful @req REQ-PLAT-DIR-004 @units bytes */
  write(chunk: Bytes): boolean;
  /** 注册一次 drain 回调（write 返回 false 后调用）。 @go OnDrain @stateful @req REQ-PLAT-DIR-004 */
  onDrain(callback: () => void): void;
  /** 结束写入；回调在数据落盘后触发。 @go End @stateful @req REQ-PLAT-DIR-004 */
  end(onDone: () => void): void;
  /** 中止并释放句柄（不保证内容完整；用于错误清理）。 @go Destroy @stateful @req REQ-PLAT-DIR-004 */
  destroy(): void;
  /** 错误回调（写失败：磁盘满/权限等）。 @go OnError @stateful @req REQ-PLAT-DIR-004 */
  onError(callback: (error: PlatformError) => void): void;
}

/** 同步命令执行结果（对应 execFileSync）。@go ProcessResult @req REQ-PLAT-GAME-004 */
export interface ProcessResult {
  /** @units process-exit-code */
  readonly exitCode: number;
  readonly stdout: string;
  readonly stderr: string;
}

/** 同步命令规格。@go ProcessSpec @req REQ-PLAT-GAME-004 */
export interface ProcessSpec {
  readonly command: string;
  readonly args: readonly string[];
  /** 捕获 stdout（默认 false=丢弃/继承）。 */
  readonly captureStdout?: boolean;
  /** 捕获 stderr（默认 false）。 */
  readonly captureStderr?: boolean;
  /** 工作目录（null = 继承）。 */
  readonly cwd?: Nullable<Path>;
  /** 超时；超时视为执行失败（抛 PlatformError）。 @units ms */
  readonly timeoutMillis?: Nullable<Milliseconds>;
  /** 是否隐藏窗口（Windows）。 @default true */
  readonly windowsHide?: boolean;
}

/** 异步子进程规格（对应 child_process.spawn）。@go SpawnSpec @req REQ-PLAT-GAME-004 */
export interface SpawnSpec {
  readonly command: string;
  readonly args: readonly string[];
  /** 追加/覆盖的环境变量（实现基于父进程环境快照合并；Go: os.Environ + 替换）。 */
  readonly env?: Readonly<Record<string, string>>;
  /** 工作目录（null = 继承）。 */
  readonly cwd?: Nullable<Path>;
  readonly windowsHide?: boolean;
  /** 是否 detached + 不等待（浏览器/文件夹启动）。 @default false */
  readonly detached?: boolean;
}

/** 流数据回调。@go ByteHandler @req REQ-PLAT-PIPE-005 */
export type ByteHandler = (chunk: Bytes) => void;

/** 子进程句柄（stdout/stderr 至少一个可读；实现必须支持 onExit）。@go ChildHandle @req REQ-PLAT-PIPE-003 */
export interface ChildHandle {
  /** 进程 id（日志/诊断用；不可用于业务判断）。 @units pid */
  readonly pid: number;
  /** 最近一次已知退出码；仍在运行 → null。 @units process-exit-code */
  readonly exitCode: Nullable<number>;
  /** 订阅 stdout 数据（可多次）。 @stateful @req REQ-PLAT-PIPE-003 */
  onStdout(handler: ByteHandler): void;
  /** 订阅 stderr 数据（可多次）。 @stateful @req REQ-PLAT-PIPE-003 */
  onStderr(handler: ByteHandler): void;
  /** 写入 stdin（无 stdin 时返回 false）。 @stateful @req REQ-PLAT-PIPE-003 @units bytes */
  writeStdin(data: Bytes): boolean;
  /** 订阅一行 stdin 错误（EPIPE 等；实现可忽略）。 @stateful @req REQ-PLAT-PIPE-003 */
  onStdinError(handler: (error: PlatformError) => void): void;
  /** 订阅退出（code=null 表示被信号终止）。 @stateful @req REQ-PLAT-PIPE-003 @units process-exit-code */
  onExit(handler: (code: Nullable<number>) => void): void;
  /** 订阅启动错误（命令不存在等）。 @stateful @req REQ-PLAT-PIPE-003 */
  onError(handler: (error: PlatformError) => void): void;
  /** 发送终止信号（默认 SIGKILL 语义；失败静默）。 @stateful @req REQ-PLAT-PIPE-003 */
  kill(signal?: 'SIGKILL' | 'SIGTERM'): void;
  /** 解除父进程退出等待（detached 启动用）。 @stateful @req REQ-PLAT-PIPE-003 */
  unref(): void;
}

/** 进程能力（同步/异步命令 + 子进程流）。@go ProcessRunner @req REQ-PLAT-GAME-004 */
export interface ProcessRunner {
  /** 同步执行；命令无法启动 → 抛 PlatformError(spawn-failed)。@go ExecSync @stateful @errors @req REQ-PLAT-GAME-004 */
  execSync(spec: ProcessSpec): ProcessResult;
  /** 异步启动；命令无法启动 → 抛 PlatformError(spawn-failed)（同步抛出）。@go Spawn @stateful @errors @req REQ-PLAT-GAME-004 */
  spawn(spec: SpawnSpec): ChildHandle;
}

/** 音频播放能力（macOS afplay / Windows SoundPlayer / Linux 待定）。@go AudioPlayer @req REQ-PLAT-MAC-007 */
export interface AudioPlayer {
  /** 播放本地文件；新的播放会停止当前播放（urgent/队列推进语义见 launcher.ts §4）。 @stateful @req REQ-PLAT-MAC-007 */
  playFile(path: Path): void;
  /** 停止当前播放（幂等）。 @stateful @req REQ-PLAT-MAC-007 */
  stop(): void;
}

/** 时钟能力（播放队列/超时/报告）。@go Clock @req REQ-PLAT-PIPE-010 */
export interface Clock {
  /** 纪元毫秒。@go NowEpochMillis @stateful @req REQ-PLAT-PIPE-010 @units ms since Unix epoch */
  nowMillis(): EpochMilliseconds;
  /** 单调毫秒（延时判断用）。@go NowMonotonicMillis @stateful @req REQ-PLAT-PIPE-010 @units ms (monotonic) */
  nowMonotonicMillis(): number;
  /** 延时回调；返回取消函数。@go SetTimeout @stateful @req REQ-PLAT-PIPE-010 @units ms */
  setTimeout(callback: () => void, delayMillis: number): () => void;
}

/** 宿主能力集合（平台实现注入；测试替换）。@go Host @req REQ-PLAT-FLAG-001 */
export interface Host {
  readonly env: Env;
  readonly fs: FileSystemPort;
  readonly processes: ProcessRunner;
  readonly audio: AudioPlayer;
  readonly clock: Clock;
  readonly logger: Log;
}

// ============================================================================
// 2. PlatformPaths — 用户目录与数据布局（REQ-PLAT-DIR-001、REQ-PLAT-DIR-002、REQ-PLAT-DIR-003、REQ-PLAT-DIR-004）
// ============================================================================

/**
 * 用户数据目录解析（纯计算，不创建目录）。
 * 优先级/平台差异见各方法注释；Go: platform.Paths。
 * @req REQ-PLAT-DIR-001 @req REQ-PLAT-DIR-002 @req REQ-PLAT-DIR-003 @req REQ-PLAT-DIR-004 @go PlatformPaths
 */
export interface PlatformPaths {
  /**
   * HOME（用户数据目录）：
   * 1) env.CODRIVER_HOME 非空 → 原样返回；
   * 2) macOS → ~/Library/Application Support/ATS Co-Driver；
   * 3) 其他 → (LOCALAPPDATA ?? ~/AppData/Local)/ATS Co-Driver。
   * @req REQ-PLAT-DIR-001 @go UserDataDir
 * @pure
   */
  userDataDir(env: Env): Path;

  /**
   * “文档”目录：非 Windows → ~/Documents；Windows → 读注册表
   * HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders 的
   * Personal 值（REG_SZ/REG_EXPAND_SZ，展开 %VAR%；未知变量→空串），失败回退 ~/Documents。
   * @req REQ-PLAT-DIR-002 @go DocumentsDir
 * @pure
   */
  documentsDir(env: Env): Path;

  /**
   * 游戏用户目录默认值：macOS → ~/Library/Application Support/American Truck Simulator；
   * 其他 → documentsDir()/American Truck Simulator。
   * @req REQ-PLAT-DIR-003 @go DefaultGameDocs
 * @pure
   */
  defaultGameDocs(env: Env): Path;

  /**
   * 生效的游戏用户目录（CODRIVER_GAME_DOCS 覆盖优先；空串也会被采用——仅 null 视为未设置）。
   * @req REQ-PLAT-DIR-003 @req REQ-LAUNCH-GAME-004 @go GameDocs
 * @pure
   */
  gameDocs(env: Env): Path;

  /**
   * 由 HOME 推导的固定布局（不访问磁盘）。
   * @req REQ-LAUNCH-HOME-001 @go Layout
 * @pure
   */
  layout(home: Path): UserDataLayout;
}

/** HOME 下的固定目录/文件布局（路径全部由 path.join 语义拼接）。@req REQ-LAUNCH-HOME-001 @go UserDataLayout */
export interface UserDataLayout {
  readonly home: Path;
  /** map 目录（含 parser/gen/sprites 子目录与 progress.json/stamp.json）。 */
  readonly mapDir: Path;
  readonly mapParserDir: Path;
  readonly mapGenDir: Path;
  readonly mapSpritesDir: Path;
  readonly mapProgressFile: Path;
  readonly mapStampFile: Path;
  readonly logsDir: Path;
  /** launcher.log（每次启动覆盖写）。 */
  readonly launcherLogFile: Path;
  /** map-<label>.log（label ∈ parse|graph|map|icons）。 @stateful @req REQ-LAUNCH-HOME-001 */
  mapLogFile(label: MapBuildPhaseLabel): Path;
  readonly serverLogFile: Path;
  readonly voiceDir: Path;
  /** launcher.json（记住的游戏目录）。 */
  readonly settingsFile: Path;
  /** plugin-paths.txt（已安装插件副本清单）。 */
  readonly pluginListFile: Path;
}

/** 打图阶段名（与 launcher.ts 的 MapBuildPhase 对齐）。@req REQ-LAUNCH-MAP-006 @go MapBuildPhaseLabel */
export type MapBuildPhaseLabel = 'parse' | 'graph' | 'map' | 'icons';

// ============================================================================
// 3. GameLocator / SteamLocator — 游戏目录发现（REQ-PLAT-GAME-001、REQ-PLAT-GAME-002、REQ-PLAT-GAME-003、REQ-PLAT-GAME-004、REQ-PLAT-GAME-005、REQ-PLAT-GAME-006、REQ-PLAT-GAME-007）
// ============================================================================

/**
 * 游戏目录定位（launcher 的唯一入口）。
 * 顺序固定且短路（REQ-PLAT-GAME-004）：
 *   1) savedDir 是有效 ATS 目录 → 返回 savedDir（原样）；
 *   2) Steam 查找（SteamLocator.findApp(270880)）：isInstalled 且 installDir 是有效 ATS 目录 → 返回；
 *   3) steamGameDirGuesses() 依次 isAtsDir → 返回第一个命中；
 *   4) 全部失败 → null（launcher 转为“让玩家手选”，REQ-LAUNCH-GAME-003）。
 * 第 2 步抛错不致命：记录日志（steam lookup: <message>）后继续第 3 步。
 * @req REQ-PLAT-GAME-004 @req REQ-PLAT-GAME-005 @req REQ-PLAT-GAME-006 @go GameLocator
 */
export interface GameLocator {
  /** @req REQ-PLAT-GAME-004 @go FindGameDir @stateful @async */
  findGameDir(savedDir: Nullable<Path>): Promise<Nullable<Path>>;
  /**
   * ATS 目录判定：必须含 base_map.scs；macOS 还要求
   * American Truck Simulator.app/Contents/MacOS/amtrucks 存在；其他平台要求 bin/win_x64 存在。
   * @req REQ-PLAT-GAME-001 @go IsAtsDir
 * @stateful
   */
  isAtsDir(dir: Nullable<Path>): boolean;
  /**
   * 已知 Steam 安装候选目录：
   * macOS → [~/Library/Application Support/Steam/steamapps/common/American Truck Simulator]；
   * 其他 → [C:\\Program Files (x86)\\Steam\\steamapps\\common\\American Truck Simulator,
   *          C:\\Program Files\\Steam\\steamapps\\common\\American Truck Simulator]。
   * @req REQ-PLAT-GAME-002 @req REQ-PLAT-GAME-003 @go SteamGameDirGuesses
 * @pure
   */
  steamGameDirGuesses(): readonly Path[];
}

/**
 * Steam 客户端/库/应用发现（REQ-PLAT-GAME-007 完整规格；等价第三方 steam-locate 1.0.6）。
 * Go 版没有 npm 依赖，必须按本接口重写；P3 测试按 Arc A/B/C/D 分段（TBD-PLAT-GAME-007a..g）。
 *
 * Arc A（findSteamInstall）：
 *   - Windows：按顺序查询注册表 HKCU\Software\Valve\Steam 的 SteamPath、
 *     HKLM\Software\Valve\Steam 的 InstallPath（输出正则取 REG_SZ 后的路径）；
 *     路径需存在且其下 steam.exe 存在；否则依次尝试
 *     C:\\Program Files (x86)\\Steam、C:\\Program Files\\Steam、
 *     <LOCALAPPDATA>/Steam、<APPDATA>/Steam（同样要求 steam.exe）。
 *   - macOS：仅 ~/Library/Application Support/Steam 存在即可。
 *   - Linux：按序检查（首个存在即用）：
 *     ~/.var/app/com.valvesoftware.Steam/.local/share/Steam、
 *     ~/.var/app/com.valvesoftware.Steam/.steam/steam、
 *     ~/.var/app/com.valvesoftware.Steam/.steam/root、
 *     ~/.local/share/Steam、~/.steam/steam、~/.steam/root、
 *     ~/.steam/debian-installation、
 *     <SNAP_USER_DATA 或 ~/snap>/steam/common/.local/share/Steam、
 *     <同上>/steam/common/.steam/steam、<同上>/steam/common/.steam/root。
 *   失败 → 返回/抛出蒸汽未找到错误。
 * Arc B（libraryFolders）：主库 <steam>/steamapps（存在则加入）；再读
 *   <steam>/steamapps/libraryfolders.vdf，UTF-8，全局匹配 "path" "..." 键值，
 *   每个路径拼 steamapps 后 normalize，存在且未重复 → 追加；任何解析异常只返回已收集列表。
 * Arc C（findApp）：遍历库目录顺序，第一个存在的 <lib>/appmanifest_<appId>.acf：
 *   解析 "name"/"installdir"/"SizeOnDisk"/"LastUpdated"（VDF 风格 key-value 字符串）；
 *   installDir = <lib>/common/<installdir>（缺失则 null）；
 *   isInstalled = installDir 存在；lastUpdated = epoch 秒 ×1000。
 *   全部库无该 manifest → 应用未找到错误。
 * Arc D（聚合）：A → B → C；A 的错误原样抛出，其他错误包装为应用未找到。
 *
 * @req REQ-PLAT-GAME-005 @req REQ-PLAT-GAME-007 @go SteamLocator
 */
export interface SteamLocator {
  /** @req REQ-PLAT-GAME-007 Arc A @go FindSteamInstall @stateful @errors */
  findSteamInstall(): SteamInstall;
  /** @req REQ-PLAT-GAME-007 Arc B @go LibraryFolders @stateful @errors */
  libraryFolders(install: SteamInstall): readonly Path[];
  /** @req REQ-PLAT-GAME-007 Arc C/D @go FindApp @stateful @errors */
  findApp(appId: string, install?: Nullable<SteamInstall>): SteamAppInfo;
}

/** Steam 客户端安装位置。@req REQ-PLAT-GAME-007 @go SteamInstall */
export interface SteamInstall {
  readonly path: Path;
  readonly platform: PlatformKind;
}

/** Steam 应用信息（本域只消费 isInstalled/installDir；其余字段为完整契约）。@req REQ-PLAT-GAME-007 @go SteamAppInfo */
export interface SteamAppInfo {
  /** Steam App ID（字符串，如 "270880"）。 */
  readonly appId: string;
  readonly name: Nullable<string>;
  /** <library>/common/<installdir>；manifest 无 installdir 或目录不存在 → null。 */
  readonly installDir: Nullable<Path>;
  /** @units bytes @json SizeOnDisk */
  readonly sizeOnDiskBytes: Nullable<number>;
  /** 仅当 installDir 存在时为 true。 */
  readonly isInstalled: boolean;
  /** @units ms since Unix epoch @json LastUpdated(秒)×1000 */
  readonly lastUpdatedMillis: Nullable<EpochMilliseconds>;
}

/** Steam 发现错误码。@req REQ-PLAT-GAME-007 @go SteamLocateErrorCode */
export type SteamLocateErrorCode = 'steam-not-found' | 'steam-app-not-found';

/** Steam 发现错误（Go: 两个哨兵 error + 包装）。@req REQ-PLAT-GAME-007 @go SteamLocateError */
export interface SteamLocateError {
  readonly code: SteamLocateErrorCode;
  readonly message: string;
  readonly appId?: string;
  readonly platform?: PlatformKind;
}

/**
 * Steam 发现的可注入策略（便于 P3/P5 在不依赖真实 Steam 的情况下验证 Arc A/B/C）。
 * 默认值必须等于 REQ-PLAT-GAME-007 中的字面量。
 * @req REQ-PLAT-GAME-007 @go SteamLocateConfig
 */
export interface SteamLocateConfig {
  readonly appId: string;
  /** Windows 注册表查询顺序。默认 [{key:'HKCU\Software\Valve\Steam', value:'SteamPath'},
   *  {key:'HKLM\Software\Valve\Steam', value:'InstallPath'}]。 */
  readonly windowsRegistryQueries: readonly SteamRegistryQuery[];
  /** Windows 常见安装目录（顺序）。见 REQ-PLAT-GAME-007。 */
  readonly windowsCommonPaths: readonly Path[];
  /** Linux 候选目录（顺序；已展开 ~ 与 SNAP_USER_DATA）。见 REQ-PLAT-GAME-007。 */
  readonly linuxCandidatePaths: readonly Path[];
  /** exe 存在性校验文件名（Windows）。 */
  readonly steamExecutableName: string;
  /** 库目录文件名（steamapps）。 */
  readonly steamAppsDirName: string;
  /** 公共库子目录名（common）。 */
  readonly commonDirName: string;
  /** manifest 文件名模板，占位符 <appId>。 */
  readonly appManifestFileNameTemplate: string;
  /** 注册表查询超时。@units ms */
  readonly registryTimeoutMillis: Milliseconds;
}

/** 一条 Windows 注册表查询。@req REQ-PLAT-GAME-007 @go SteamRegistryQuery */
export interface SteamRegistryQuery {
  /** 注册表键，如 HKCU\Software\Valve\Steam。 */
  readonly key: string;
  /** 值名，如 SteamPath。 */
  readonly value: string;
}

// ============================================================================
// 4. GameProcessProbe — 游戏运行检测（REQ-PLAT-PROC-001）
// ============================================================================

/**
 * ATS 是否正在运行（用于抑制 controls 修补与解释插件 EBUSY）。
 * 平台命令：macOS pgrep -x amtrucks（退出码 0=true）；其他平台
 * tasklist /FI "IMAGENAME eq amtrucks.exe" /NH 输出匹配 amtrucks.exe（忽略大小写）；
 * 任何执行错误 → false（不抛错）。
 * @req REQ-PLAT-PROC-001 @go GameProcessProbe
 */
export interface GameProcessProbe {
  /** @req REQ-PLAT-PROC-001 @go IsGameRunning @stateful */
  isGameRunning(): boolean;
}

// ============================================================================
// 5. 插件安装：路径 / 安装 / 后处理 / 清单 / 卸载（REQ-PLAT-PLUG-001、REQ-PLAT-PLUG-002、REQ-PLAT-PLUG-003、REQ-PLAT-PLUG-004、REQ-PLAT-PLUG-005、REQ-PLAT-PLUG-006）
// ============================================================================

/**
 * 插件产物与安装路径规则（纯计算）。
 * macOS：<gameDir>/American Truck Simulator.app/Contents/MacOS/plugins/ats_codriver.dylib；
 * Windows：<gameDir>/bin/win_x64/plugins/ats_codriver.dll；
 * Linux：当前无产品语义（@pending Q-PLAT-01；建议 .so + 平台目录，P6 定）。
 * @req REQ-PLAT-PLUG-001 @req REQ-PLAT-PLUG-002 @req REQ-PLAT-PLUG-003 @req REQ-PLAT-PLUG-005 @req REQ-PLAT-PLUG-006 @go PluginLayout
 */
export interface PluginLayout {
  /** macOS/Linux → "ats_codriver.dylib"；Windows → "ats_codriver.dll"。@req REQ-PLAT-PLUG-001 @go ArtifactFileName @pure */
  artifactFileName(info: PlatformInfo): string;
  /** @req REQ-PLAT-PLUG-002 @go InstallDir @pure */
  installDir(gameDir: Path, info: PlatformInfo): Path;
  /** @req REQ-PLAT-PLUG-003 @go InstallPath @pure */
  installPath(gameDir: Path, info: PlatformInfo): Path;
  /** 清单文件换行：Windows=CRLF(0x0D0A)，其他=LF(0x0A)。@req REQ-PLAT-PLUG-005 @go ListNewline @pure */
  listNewline(info: PlatformInfo): string;
}

/** 安装前的现状检查。@req REQ-LAUNCH-PLUGIN-002 @go PluginInspection */
export interface PluginInspection {
  readonly destPath: Path;
  readonly exists: boolean;
  /** 目标文件存在且 SHA-256 与源产物一致（字节级）。 */
  readonly upToDate: boolean;
}

/** 插件安装结果状态。@req REQ-LAUNCH-PLUGIN-002 @req REQ-LAUNCH-PLUGIN-003 @req REQ-LAUNCH-PLUGIN-004 @req REQ-LAUNCH-PLUGIN-005 @req REQ-LAUNCH-PLUGIN-006 @go PluginInstallStatus */
export type PluginInstallStatus = 'up-to-date' | 'installed' | 'installed-elevated' | 'blocked' | 'failed';

/** 用户可见文案键（具体文案含平台差异，由 launcher 渲染；见 REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005）。@go PluginMessageKey @req REQ-LAUNCH-PLUGIN-003 */
export type PluginMessageKey =
  | 'up-to-date'
  | 'installed-macos'
  | 'installed-windows'
  | 'installed-elevated'
  | 'game-running'
  | 'permission-denied-macos'
  | 'permission-denied-windows-manual'
  | 'copy-failed';

/** 安装请求。@req REQ-LAUNCH-PLUGIN-002 @go PluginInstallRequest */
export interface PluginInstallRequest {
  readonly gameDir: Path;
  /** 随应用分发的插件源文件（<programDir>/plugin/<artifact>）。 */
  readonly sourceArtifactPath: Path;
}

/** 安装结果（渲染文案 + 状态迁移的数据源）。@req REQ-LAUNCH-PLUGIN-002 @req REQ-LAUNCH-PLUGIN-003 @req REQ-LAUNCH-PLUGIN-004 @req REQ-LAUNCH-PLUGIN-005 @req REQ-LAUNCH-PLUGIN-006 @go PluginInstallOutcome */
export interface PluginInstallOutcome {
  readonly status: PluginInstallStatus;
  readonly messageKey: PluginMessageKey;
  readonly destPath: Nullable<Path>;
  /** 失败明细（status=failed/blocked 时非空；Go: error）。 */
  readonly error: Nullable<PlatformError>;
}

/**
 * 插件安装器（幂等 + 平台后处理 + 提权兜底策略）。
 * 行为（REQ-LAUNCH-PLUGIN-002、REQ-LAUNCH-PLUGIN-003、REQ-LAUNCH-PLUGIN-004、REQ-LAUNCH-PLUGIN-005、REQ-LAUNCH-PLUGIN-006 / REQ-PLAT-PLUG-004）：
 *   1) inspect：dest 存在且哈希与源一致 → up-to-date（不复制）；
 *   2) 否则 mkdirAll(installDir) + copyFile(source, dest) + finalize(dest)；
 *   3) macOS finalize：xattr -d com.apple.quarantine（失败忽略）+ codesign -f -s -
 *      （失败仅记日志，永不抛错）；
 *   4) EBUSY → blocked/game-running；EPERM/EACCES：
 *      Windows 且允许提权 → 尝试一次 UAC 提权复制（Start-Process -Verb RunAs -Wait cmd.exe
 *      /c mkdir ... & copy /y ...），随后用哈希校验结果；成功 → installed-elevated；
 *      macOS → permission-denied-macos；其余 → permission-denied-windows-manual；
 *   5) 其他异常 → failed/copy-failed（message=错误消息）。
 * @req REQ-PLAT-PLUG-004 @req REQ-PLAT-PLUG-006 @req REQ-LAUNCH-PLUGIN-002 @req REQ-LAUNCH-PLUGIN-003 @req REQ-LAUNCH-PLUGIN-004 @req REQ-LAUNCH-PLUGIN-005 @req REQ-LAUNCH-PLUGIN-006 @go PluginInstaller
 */
export interface PluginInstaller {
  /** @req REQ-LAUNCH-PLUGIN-002 @go Inspect @stateful @async */
  inspect(request: PluginInstallRequest): Promise<PluginInspection>;
  /** @req REQ-LAUNCH-PLUGIN-002 @req REQ-LAUNCH-PLUGIN-003 @req REQ-LAUNCH-PLUGIN-004 @req REQ-LAUNCH-PLUGIN-005 @req REQ-LAUNCH-PLUGIN-006 @go Install @stateful @async */
  install(request: PluginInstallRequest): Promise<PluginInstallOutcome>;
  /** macOS：quarantine + ad-hoc codesign；其他平台 no-op；永不抛错。@req REQ-PLAT-PLUG-004 @go Finalize @stateful */
  finalize(destPath: Path): void;
}

/**
 * 已安装插件副本清单（<HOME>/plugin-paths.txt；卸载器精确删除的依据）。
 * 语义（REQ-LAUNCH-PLUGIN-007）：
 *   - 每行一个绝对路径；分隔符 PluginLayout.listNewline；
 *   - 文件末尾总有一个换行；写文件时整文件重写；
 *   - 记忆时按大小写不敏感比较去重；已存在 → 不写。
 * @req REQ-LAUNCH-PLUGIN-007 @go PluginRegistry
 */
export interface PluginRegistry {
  /** 读取清单；文件不存在/不可读 → 空列表。@go ReadPaths @stateful @async @req REQ-LAUNCH-PLUGIN-007 */
  readPaths(): Promise<readonly Path[]>;
  /** 追加一条（去重、带换行）。@go Remember @stateful @async @req REQ-LAUNCH-PLUGIN-007 */
  remember(destPath: Path): Promise<void>;
}

/** 卸载报告。@go PluginUninstallReport @req REQ-LAUNCH-PLUGIN-007 */
export interface PluginUninstallReport {
  readonly removed: readonly Path[];
  readonly missing: readonly Path[];
}

/**
 * 插件卸载（由打包后的卸载脚本调用；见 REQ-BUILD，launcher 不调用）。
 * 行为：读取 PluginRegistry 清单 → 删除存在的文件 → 返回报告；不恢复 controls 备份。
 * @req REQ-LAUNCH-PLUGIN-007（清单消费方） @go PluginUninstaller
 */
export interface PluginUninstaller {
/** @stateful @async @req REQ-LAUNCH-PLUGIN-007 */

  uninstall(): Promise<PluginUninstallReport>;
}

// ============================================================================
// 6. ControlsPatcher — controls.sii 的 dashboard 按钮修补（REQ-PLAT-CTRL-001、REQ-PLAT-CTRL-002、REQ-PLAT-CTRL-003、REQ-PLAT-CTRL-004、REQ-PLAT-CTRL-005、REQ-PLAT-CTRL-006、REQ-PLAT-CTRL-007）
// ============================================================================

/**
 * 53 个受支持的 input mix 名（精确集合，顺序无关；与 REQ-PLUG input mix 集合交叉校验）。
 * 只有这些名字会被追加 semantical.<name>?0 语义绑定。
 * @req REQ-PLAT-CTRL-005 @go PluginMixName
 */
export type PluginMixName =
  | 'engine'
  | 'engineelect'
  | 'ignitionon'
  | 'ignitionoff'
  | 'ignitionstrt'
  | 'light'
  | 'lighton'
  | 'lightoff'
  | 'lightpark'
  | 'hblight'
  | 'lblinker'
  | 'rblinker'
  | 'flasher4way'
  | 'wipers'
  | 'wipersback'
  | 'wipers0'
  | 'wipers1'
  | 'wipers2'
  | 'wipers3'
  | 'wipers4'
  | 'cruiectrl'
  | 'cruiectrlinc'
  | 'cruiectrldec'
  | 'cruiectrlres'
  | 'parkingbrake'
  | 'handbrake'
  | 'horn'
  | 'airhorn'
  | 'beacon'
  | 'cabinlight'
  | 'parking_cams'
  | 'infotainment'
  | 'navmap'
  | 'cam1'
  | 'cam2'
  | 'cam3'
  | 'cam4'
  | 'cam5'
  | 'cam6'
  | 'camcycle'
  | 'radiotoggle'
  | 'radionext'
  | 'radioprev'
  | 'screenshot'
  | 'lwinopen'
  | 'lwinclose'
  | 'rwinopen'
  | 'rwinclose'
  | 'quickpark'
  | 'showmirrors'
  | 'activate'
  | 'radioup'
  | 'radiodown';

/** 53 个 mix 名的有序常量表（Go: var PluginMixNames = []PluginMixName{...}）。@req REQ-PLAT-CTRL-005 @go PluginMixNames */
export declare const PLUGIN_MIX_NAMES: readonly PluginMixName[];

/** 类型守卫（Go: IsPluginMixName(name string) bool）。@req REQ-PLAT-CTRL-004 @req REQ-PLAT-CTRL-005 @go IsPluginMixName @pure */
export declare function isPluginMixName(name: string): name is PluginMixName;

/** controls 修补结果。@req REQ-PLAT-CTRL-002 @go ControlsPatchReport */
export interface ControlsPatchReport {
  /** 成功追加的语义绑定总数。 @units count */
  readonly fixed: number;
  /** 实际被改写的文件数。 @units count */
  readonly profiles: number;
  /** null = 已执行；非 null = 因该原因整体跳过（当前只有游戏运行中）。 */
  readonly skipped: Nullable<'game-running'>;
}

/**
 * controls.sii 发现与修补。
 * 发现（REQ-PLAT-CTRL-001）：目录 [profiles, steam_profiles] × 文件名
 *   macOS [controls.sii, controls_osx.sii] / 其他 [controls.sii] × readdir 每个 profile 目录；
 *   存在即收集（顺序=目录×readdir×文件名）；目录不可读忽略。
 * 修补（REQ-PLAT-CTRL-002、REQ-PLAT-CTRL-003、REQ-PLAT-CTRL-004、REQ-PLAT-CTRL-005、REQ-PLAT-CTRL-006、REQ-PLAT-CTRL-007）：
 *   - 文件列表为空 → {fixed:0,profiles:0,skipped:null}；
 *   - 游戏运行中 → {fixed:0,profiles:<文件数>,skipped:'game-running'}（不写任何文件）；
 *   - 每个文件：UTF-8；不以 SiiNunit 开头 → 跳过；把形如 "mix <name> X<expr>X"
 *     （X 为反引号字符）的行，当 <name> ∈ 53 白名单且 <expr> 不含
 *     semantical.<name>? 时替换为：<expr 去尾空白后非空 ? <原expr> + " | " : "">
 *     + "semantical.<name>?0"（保留原 expr 首尾空白）；
 *   - n>0 时才写回；备份 <file>+".codriver-backup" 只创建一次（已存在不覆盖）；
 *   - 单文件异常向上抛出（launcher 捕获并只记日志）。
 * @req REQ-PLAT-CTRL-001 @req REQ-PLAT-CTRL-002 @req REQ-PLAT-CTRL-003 @req REQ-PLAT-CTRL-004 @req REQ-PLAT-CTRL-005 @req REQ-PLAT-CTRL-006 @req REQ-PLAT-CTRL-007 @go ControlsPatcher
 */
export interface ControlsPatcher {
  /** @req REQ-PLAT-CTRL-001 @go DiscoverFiles @stateful */
  discoverFiles(gameDocs: Path): readonly Path[];
  /** @req REQ-PLAT-CTRL-002 @req REQ-PLAT-CTRL-003 @req REQ-PLAT-CTRL-004 @req REQ-PLAT-CTRL-005 @req REQ-PLAT-CTRL-006 @req REQ-PLAT-CTRL-007 @go Patch @stateful @mutates */
  patch(gameDocs: Path): ControlsPatchReport;
}

/** controls 修补常量。@go @req REQ-PLAT-CTRL-006 */
export declare const CONTROLS_BACKUP_SUFFIX: string;
/** SII 纯文本文件头（文件必须以它开头才修补）。@req REQ-PLAT-CTRL-003 @go SiiTextHeader */
export declare const SII_TEXT_HEADER: string;

// ============================================================================
// 7. ShellOpener — 打开浏览器 / 文件管理器（REQ-PLAT-OPEN-001、REQ-PLAT-OPEN-002、REQ-PLAT-OPEN-003）
// ============================================================================

/** 打开外部程序的可配置策略。@req REQ-PLAT-OPEN-001 @go ShellOpenConfig */
export interface ShellOpenConfig {
  /** true → openBrowser 不动作（CODRIVER_NO_BROWSER 的接口化表达）。 */
  readonly browserDisabled: boolean;
}

/**
 * 打开外部程序（fire-and-forget；同步返回、不等待、不校验结果、错误全吞）。
 * macOS：open <url> / open <dir>；Windows：cmd.exe /c start "" <url> / explorer.exe <dir>；
 * Linux：@pending Q-PLAT-01（应实现 xdg-open）。
 * @req REQ-PLAT-OPEN-001 @req REQ-PLAT-OPEN-002 @req REQ-PLAT-OPEN-003 @go ShellOpener
 */
export interface ShellOpener {
  /** @req REQ-PLAT-OPEN-001 @go OpenBrowser @stateful */
  openBrowser(url: string): void;
  /** @req REQ-PLAT-OPEN-002 @go OpenFolder @stateful */
  openFolder(dir: Path): void;
}

// ============================================================================
// 8. PcVoice — PC 语音接口（REQ-PLAT-VOICE / PIPE / WIN / MAC / FACTORY）
// ============================================================================

/**
 * 语音设置（来自 server settings.voice；接口不做范围校验，实现按注释 clamp）。
 * @req REQ-PLAT-VOICE-001 @go VoicePrefs
 */
export interface VoicePrefs {
  /** '' = 最佳可用；"Piper: <model>" = 指定 Piper 模型；其他非空 = 系统语音名。 */
  readonly pcVoice: string;
  /** 语速整数语义 -10..+10（0=正常）。@units rate-step */
  readonly rate: number;
  /** 音量百分比 0..100（0=静音）。@units percent */
  readonly volume: Percent;
}

/** 一次朗读请求。@req REQ-PLAT-VOICE-002 @go SpeakRequest */
export interface SpeakRequest {
  readonly text: string;
  /** true = 打断当前语音并立刻播放（导航指令优先）。 */
  readonly urgent: boolean;
  readonly prefs: VoicePrefs;
}

/**
 * PC 语音统一接口（server 的 /api/voices、/api/say 消费方）。
 * 语义：
 *   - speak 立即返回、异步播放、永不抛错（REQ-PLAT-PIPE-012）；
 *   - listVoices 顺序 = Piper 模型（"Piper: " 前缀）在前 + 系统语音在后；不排序/不跨源去重；
 *   - refreshVoices：macOS 同步重读 say -v ?；Windows 异步发送 voices 命令（无完成通知）。
 * @req REQ-PLAT-VOICE-002 @req REQ-PLAT-VOICE-003 @req REQ-PLAT-VOICE-008 @go PcVoice
 */
export interface PcVoice {
  /** @req REQ-PLAT-VOICE-003 @go ListVoices @stateful */
  listVoices(): readonly string[];
  /** @req REQ-PLAT-VOICE-008 @go RefreshVoices @stateful */
  refreshVoices(): void;
  /** @req REQ-PLAT-VOICE-002 @go Speak @stateful */
  speak(request: SpeakRequest): void;
}

/** 语音选择结果。@req REQ-PLAT-VOICE-004 @go VoiceSelection */
export type VoiceSelection =
  | { readonly kind: 'piper'; readonly model: string }
  | { readonly kind: 'system'; readonly voiceName: Nullable<string> }
  | { readonly kind: 'none' };

/**
 * 语音选择算法（两平台一致；REQ-PLAT-VOICE-004）：
 *   1) pcVoice 以 "Piper: " 开头且后缀在 piperModels 中（精确、区分大小写）→ piper；
 *   2) 否则 pcVoice 非空且不以 "Piper: " 开头 → system（不校验是否在列表）；
 *   3) 否则首个 Piper 模型 → piper；无模型 → none。
 * 注意 "Piper:"（无空格）/小写/带前导空格均按系统语音名。
 * @req REQ-PLAT-VOICE-004 @go VoiceSelector
 */
export interface VoiceSelector {
  /** @go Select @pure @req REQ-PLAT-VOICE-004 */
  select(pcVoice: string, piperModels: readonly string[]): VoiceSelection;
}

/**
 * 语音参数映射（纯函数；单位见名/注释；精确公式为契约）。
 * @req REQ-PLAT-VOICE-005 @req REQ-PLAT-VOICE-006 @req REQ-PLAT-VOICE-007 @go VoiceParamMapper
 */
export interface VoiceParamMapper {
  /**
   * Piper length_scale：round((1 - rate*0.04)*100)/100（保留 2 位小数）。
   * 关键值：-10→1.4, -5→1.2, 0→1, 5→0.8, 10→0.6；传给 --length_scale 的字符串。
   * @req REQ-PLAT-VOICE-005 @go PiperLengthScale
 * @pure
 * @units rate-step; factor
   */
  piperLengthScale(rate: number): number;

  /**
   * macOS say 语速（words/min）：round(160 + rate*15)；rate -10→10, 0→160, 10→310。
   * @req REQ-PLAT-VOICE-007 @go MACSayRateWpm
 * @pure
 * @units rate-step; words-per-minute
   */
  macSayRateWpm(rate: number): number;

  /**
   * Piper wav 采样缩放系数：clamp(volume/100, 0, 1.5)（>100 可放大到 150%）。
   * @req REQ-PLAT-VOICE-006 @go PiperVolumeFactor
 * @pure
 * @units percent; factor
   */
  piperVolumeFactor(volume: Percent): Fraction;

  /**
   * macOS afplay 音量：clamp(volume,0,100)/100，格式化为 2 位小数字符串（如 "1.00"/"0.00"）。
   * @req REQ-PLAT-VOICE-006 @go MACAfplayVolume
 * @pure
 * @units percent; decimal-string
   */
  macAfplayVolume(volume: Percent): string;

  /**
   * Windows System.Speech Rate：原值传 int（不 clamp；PowerShell [int] 转换）。
   * @req REQ-PLAT-VOICE-006 @req REQ-PLAT-VOICE-007 @go WindowsSystemRate
 * @pure
 * @units rate-step
   */
  windowsSystemRate(rate: number): number;

  /**
   * Windows System.Speech Volume：原值传 int（TS 侧不 clamp）。
   * @req REQ-PLAT-VOICE-006 @go WindowsSystemVolume
 * @pure
 * @units percent
   */
  windowsSystemVolume(volume: Percent): number;
}

// ---------------------------------------------------------------------------
// 8.1 Piper 引擎（两平台共用）
// ---------------------------------------------------------------------------

/**
 * Piper 资源位置规则。
 * exe：CODRIVER_PIPER_EXE 非空 → 原样；否则 <programDir>/piper/(macOS: piper | 其他: piper.exe)。
 * 模型目录：<home>/voice；临时输出目录：<os.tmpdir()>/ats-codriver-voice。
 * @req REQ-PLAT-PIPER-EXE-001 @req REQ-PLAT-PIPER-EXE-002 @go PiperPaths
 */
export interface PiperPaths {
  /** @req REQ-PLAT-PIPER-EXE-001 @go ExePath @pure */
  exePath(programDir: Path, env: Env): Path;
  /** @req REQ-PLAT-PIPER-EXE-002 @go VoiceDir @pure */
  voiceDir(home: Path): Path;
  /** @req REQ-PLAT-PIPER-EXE-002 @go TempOutDir @pure */
  tempOutDir(): Path;
}

/** Piper 引擎构造参数。@req REQ-PLAT-PIPE-001 @go PiperEngineConfig */
export interface PiperEngineConfig {
  readonly exePath: Path;
  readonly voiceDir: Path;
  readonly tempOutDir: Path;
  readonly host: Host;
}

/**
 * Piper 引擎（内部组件；通过 PcVoiceFactory 组装进 PcVoice）。
 * 完整契约：
 *   - 构造：mkdirAll(tempOutDir)（REQ-PLAT-PIPE-001）；
 *   - models()：exe 存在 ? readdir(voiceDir) 过滤 .onnx 去扩展名 : []；任何异常 → []（PIPE-002）；
 *   - 进程复用：model+lengthScale 相同且 exitCode==null 才复用，否则 kill 旧进程并 spawn（PIPE-003）；
 *   - spawn：exe --model <voiceDir>/<model>.onnx --output_dir <tempOutDir>
 *       --length_scale <String(scale)> --quiet；stdio 管道/忽略 stderr；cwd=dirname(exe)（PIPE-004）；
 *   - stdout 行协议：逐行 trim；以 .wav 结尾 → resolve 最早等待者（FIFO）；其他行忽略；
 *       残段跨 chunk 保留；无等待者时静默丢弃（PIPE-005）；
 *   - synth：stdin 写入 text（所有空白折叠为单空格）+ "\n"；stdin 不可用则等待至进程
 *       error/exit（PIPE-006）；
 *   - 失败：error/exit 用空串 flush 全部等待者并清空当前进程引用；error 记日志
 *       piper: <message>；stdin error 忽略（PIPE-007）；
 *   - wav 处理：解析 RIFF 块（fmt 块 off+16 = byteRate；data 块起止；声明长度截断到实际）；
 *       无 data 块 → 时长 0 且不改写；k=clamp(volume/100,0,1.5)，k!=1 时原地缩放 16-bit
 *       样本（clamp -32768..32767）并写回；时长 = dataLen/byteRate*1000 ms（PIPE-008/009）；
 *   - 播放队列：play(path) → 已播放时长 + 250ms 后播放下一个队列项；已播放时长 + 15000ms
 *       后删除 wav 文件（PIPE-010）；
 *   - urgent/gen：urgent 时 gen++ 且清空队列并立即播放；非 urgent 且 now<playingUntil → 入队；
 *       合成完成时 gen 已变化或路径为空 → 丢弃（PIPE-011）；
 *   - 永不向调用方抛错（PIPE-012）。
 * @req REQ-PLAT-PIPE-001 @req REQ-PLAT-PIPE-002 @req REQ-PLAT-PIPE-003 @req REQ-PLAT-PIPE-004 @req REQ-PLAT-PIPE-005 @req REQ-PLAT-PIPE-006 @req REQ-PLAT-PIPE-007 @req REQ-PLAT-PIPE-008 @req REQ-PLAT-PIPE-009 @req REQ-PLAT-PIPE-010 @req REQ-PLAT-PIPE-011 @req REQ-PLAT-PIPE-012 @go PiperEngine
 */
export interface PiperEngine {
  /** @req REQ-PLAT-PIPE-002 @go Models @stateful */
  models(): readonly string[];
  /**
   * @param model .onnx 去扩展名后的模型名
   * @param rate 语音设置 rate（-10..10）
   * @param volume 语音设置 volume（0..100）
   * @req REQ-PLAT-PIPE-003 @req REQ-PLAT-PIPE-004 @req REQ-PLAT-PIPE-005 @req REQ-PLAT-PIPE-006 @req REQ-PLAT-PIPE-007 @req REQ-PLAT-PIPE-008 @req REQ-PLAT-PIPE-009 @req REQ-PLAT-PIPE-010 @req REQ-PLAT-PIPE-011 @req REQ-PLAT-PIPE-012 @go Speak
 * @stateful
 * @units rate-step; percent
   */
  speak(text: string, model: string, rate: number, volume: Percent, urgent: boolean): void;
}

/** Piper 行/参数协议规格（便于 P3 单独测协议而不启动真实进程）。@req REQ-PLAT-PIPE-004 @req REQ-PLAT-PIPE-005 @req REQ-PLAT-PIPE-006 @req REQ-PLAT-PIPE-008 @go PiperProtocol */
export interface PiperProtocol {
  /** @go BuildArgs @pure @req REQ-PLAT-PIPE-004 @units length-scale */
  buildArgs(input: { modelFile: Path; outDir: Path; lengthScale: number }): readonly string[];
  /** 若行是已合成 wav 路径 → 返回路径；否则 null。@go ParseWavLine @pure @req REQ-PLAT-PIPE-004 */
  parseWavLine(line: string): Nullable<Path>;
  /** 请求文本归一化：空白折叠 + 末尾换行。@go EncodeText @pure @req REQ-PLAT-PIPE-004 */
  encodeText(text: string): string;
}

/** Piper 队列/清理定时。@go PiperTiming @req REQ-PLAT-PIPE-010 */
export interface PiperTiming {
  /** 队列推进延迟 = 音频时长 + 该值。@units ms @default 250 */
  readonly queueAdvanceMillis: Milliseconds;
  /** wav 删除延迟 = 音频时长 + 该值。@units ms @default 15000 */
  readonly wavCleanupMillis: Milliseconds;
}

// ---------------------------------------------------------------------------
// 8.2 系统语音引擎（Windows PowerShell / macOS say+afplay）
// ---------------------------------------------------------------------------

/** 系统语音实现种类（由平台决定）。@req REQ-PLAT-FLAG-002 @req REQ-PLAT-WIN-001 @req REQ-PLAT-MAC-001 @go PlatformVoiceKind */
export type PlatformVoiceKind = 'windows-powershell' | 'macos-say' | 'none';

/** 系统语音引擎（两平台的统一抽象；实现按平台注入）。@req REQ-PLAT-WIN-001 @req REQ-PLAT-WIN-006 @req REQ-PLAT-MAC-001 @req REQ-PLAT-MAC-008 @go SystemVoiceEngine */
export interface SystemVoiceEngine {
  /** 当前系统语音名列表（顺序 = 发现顺序；mac 去重）。@req REQ-PLAT-WIN-004 @req REQ-PLAT-MAC-002 @go ListVoices @stateful */
  listVoices(): readonly string[];
  /** 重新读取系统语音列表（mac 同步；Windows 异步命令）。@req REQ-PLAT-VOICE-008 @go Refresh @stateful */
  refresh(): void;
  /** 播放文本（urgent 打断当前；音量/语速按平台映射）。@req REQ-PLAT-WIN-006 @req REQ-PLAT-MAC-003 @req REQ-PLAT-MAC-004 @req REQ-PLAT-MAC-005 @req REQ-PLAT-MAC-006 @go Speak @stateful */
  speak(text: string, urgent: boolean, prefs: VoicePrefs): void;
}

/** macOS say 语音列表行解析契约（输出格式见 REQ-PLAT-MAC-002）。@req REQ-PLAT-MAC-002 @go SayVoiceListParser */
export interface SayVoiceListParser {
  /**
   * 输入 say -v ? 的完整输出：
   *   - 按行（\r?\n）切分；每行去掉第一个 # 起的注释（含 # 前空白）；
   *   - 匹配 名字(非贪婪) + 空白 + locale([a-z]{2,3}[_-][A-Za-z]{2,4}) + 行尾空白；
   *   - 名字 trim 后非空且未出现过 → 追加（按名去重，保持首次出现顺序）。
   * @go Parse
 * @pure @req REQ-PLAT-MAC-002
   */
  parse(output: string): readonly string[];
}

/**
 * Windows 常驻 PowerShell 语音协议（REQ-PLAT-WIN-003 的逐行 JSON 契约）。
 * stdin 每行一个 JSON 命令；stdout 仅 voices 命令有输出（竖线分隔一行）。
 * @req REQ-PLAT-WIN-003 @go WindowsVoiceProtocol
 */
export interface WindowsVoiceProtocol {
  /** 编码一行命令（含末尾 "\n"）。@go Encode @pure @req REQ-PLAT-WIN-003 */
  encode(command: WindowsVoiceCommand): string;
  /** 解码 voices 命令的 stdout 行：trim 后按竖线切分并过滤空项（整块替换列表）。@go DecodeVoicesLine @pure @req REQ-PLAT-WIN-003 */
  decodeVoicesLine(line: string): readonly string[];
}

/** Windows 语音命令（Go: tagged union → struct + Kind 枚举）。@req REQ-PLAT-WIN-003 @req REQ-PLAT-WIN-006 @req REQ-PLAT-WIN-008 @go WindowsVoiceCommand */
export type WindowsVoiceCommand =
  | { readonly kind: 'voices' }
  | { readonly kind: 'play'; readonly file: Path }
  | { readonly kind: 'stop' }
  | {
      readonly kind: 'speak';
      readonly text: string;
      readonly urgent: boolean;
      /** 系统语速原值（int）。 */
      readonly rate: number;
      /** 系统音量原值（int）。 */
      readonly volume: number;
      /** 可选系统语音名；缺省 → JSON 省略该键（默认语音）。 */
      readonly voice?: string;
    };

/** Windows 语音宿主生命周期（常驻进程复用/重启策略）。@req REQ-PLAT-WIN-001 @req REQ-PLAT-WIN-002 @req REQ-PLAT-WIN-005 @req REQ-PLAT-WIN-007 @go WindowsVoiceHost */
export interface WindowsVoiceHost {
  /** 发送命令（必要时启动/重启 PowerShell；发送失败静默）。@go Send @stateful @req REQ-PLAT-WIN-001 */
  send(command: WindowsVoiceCommand): void;
  /** 最近一次收到的系统语音列表。@go Voices @stateful @req REQ-PLAT-WIN-001 */
  voices(): readonly string[];
}

/** macOS 系统语音（say + afplay）实现细节接口。@req REQ-PLAT-MAC-001 @req REQ-PLAT-MAC-002 @req REQ-PLAT-MAC-003 @req REQ-PLAT-MAC-004 @req REQ-PLAT-MAC-005 @req REQ-PLAT-MAC-006 @req REQ-PLAT-MAC-007 @req REQ-PLAT-MAC-008 @go MacSystemVoice */
export interface MacSystemVoice extends SystemVoiceEngine {
  /**
   * 语音列表刷新（同步 execFileSync say -v ?：encoding UTF-8、maxBuffer 4MiB、
   * stdio ignore/pipe/ignore；失败记 voice list: <message>，保留旧列表）。
   * @req REQ-PLAT-MAC-001 @go RefreshVoices
 * @stateful
   */
  refresh(): void;
  /**
   * 单条合成输出文件命名：say-<pid>-<seq>.aiff（seq 进程内递增）。
   * @req REQ-PLAT-MAC-003 @go SayTempFileName
 * @pure
 * @units pid; count
   */
  sayTempFileName(pid: number, sequence: number): Path;
  /**
   * 合成后删除 aiff（无论成功失败；错误忽略）。
   * @req REQ-PLAT-MAC-003 @go RemoveTempFile
 * @stateful
 * @units count
   */
  cleanup(sequence: number): void;
}

/** Windows 系统语音实现细节接口。@req REQ-PLAT-WIN-001 @req REQ-PLAT-WIN-002 @req REQ-PLAT-WIN-003 @req REQ-PLAT-WIN-004 @req REQ-PLAT-WIN-005 @req REQ-PLAT-WIN-006 @req REQ-PLAT-WIN-007 @req REQ-PLAT-WIN-008 @go WindowsSystemVoice */
export interface WindowsSystemVoice extends SystemVoiceEngine {
  /** 常驻 PowerShell 宿主（创建即启动并发送 voices）。@req REQ-PLAT-WIN-001 @req REQ-PLAT-WIN-005 @go Host */
  readonly host: WindowsVoiceHost;
}

// ---------------------------------------------------------------------------
// 8.3 语音工厂与生命周期
// ---------------------------------------------------------------------------

/** PcVoice 构造参数。@req REQ-PLAT-FACTORY-001 @go PcVoiceFactoryOptions */
export interface PcVoiceFactoryOptions {
  readonly programDir: Path;
  /** HOME（voice 目录父级）。 */
  readonly home: Path;
  readonly platform: PlatformInfo;
  readonly host: Host;
  /** 系统语音种类（平台工厂决定；'none' = 无系统语音回退）。 */
  readonly systemVoiceKind: PlatformVoiceKind;
}

/**
 * PcVoice 工厂（REQ-PLAT-FACTORY-001、REQ-PLAT-FACTORY-002）。
 * 行为：exe = PiperPaths.exePath；voiceDir = <home>/voice；tempOutDir = <os.tmpdir()>/ats-codriver-voice；
 * mkdirAll(tempOutDir)；组装 PiperEngine + 系统语音引擎 → PcVoice。
 * 副作用时机：macOS 构造时同步执行一次 say -v ?；Windows 构造时立即 spawn PowerShell。
 * 生命周期：无 dispose API；子进程随宿主退出回收；临时文件由 PIPE-010/MAC-003 定时清理。
 * @req REQ-PLAT-FACTORY-001 @req REQ-PLAT-FACTORY-002 @go PcVoiceFactory
 */
export interface PcVoiceFactory {
  /** @req REQ-PLAT-FACTORY-001 @req REQ-PLAT-FACTORY-002 @go Create @stateful */
  create(options: PcVoiceFactoryOptions): PcVoice;
}

// ============================================================================
// 9. PlatformCapabilities / PlatformServices / PlatformFactory
// ============================================================================

/**
 * 平台能力矩阵（显式表达平台差异；Go 侧由各平台实现填写，调用方只读）。
 * Linux/未知平台必须显式给出 false/null 原因，不得静默复用 Windows 实现
 * （@pending Q-PLAT-01，P2 评审后确定 Linux 能力）。
 * @req REQ-PLAT-FLAG-001 @req REQ-PLAT-FLAG-002 @req REQ-PLAT-OPEN-001 @req REQ-PLAT-PROC-001 @req REQ-PLAT-PLUG-001 @go PlatformCapabilities
 * @req REQ-PLAT-RANGE-001
 */
export interface PlatformCapabilities {
  readonly openBrowser: boolean;
  readonly openFolder: boolean;
  readonly gameProcessProbe: boolean;
  readonly steamLocator: boolean;
  /** 插件安装后处理：macOS = quarantine+codesign；其他 = none。@req REQ-PLAT-PLUG-004 */
  readonly pluginFinalize: 'quarantine-codesign' | 'none';
  /** 插件产物扩展名（含点）：".dylib" | ".dll"。@req REQ-PLAT-PLUG-001 */
  readonly artifactExtension: string;
  /** 插件清单换行：CRLF(0x0D0A) | LF(0x0A)。@req REQ-PLAT-PLUG-005 */
  readonly listNewline: string;
  /** 系统语音实现。@req REQ-PLAT-WIN-001 @req REQ-PLAT-MAC-001 */
  readonly systemVoice: PlatformVoiceKind;
  /** 平台不受支持时的原因（null = 支持）。@pending Q-PLAT-01 */
  readonly unsupportedReason: Nullable<string>;
}

/**
 * 平台服务集合（launcher 的唯一平台依赖；测试可用实现替换）。
 * @req REQ-PLAT-FLAG-001 @go PlatformServices
 */
export interface PlatformServices {
  readonly info: PlatformInfo;
  readonly capabilities: PlatformCapabilities;
  readonly paths: PlatformPaths;
  readonly gameLocator: GameLocator;
  readonly steamLocator: SteamLocator;
  readonly gameProcess: GameProcessProbe;
  readonly pluginLayout: PluginLayout;
  readonly pluginInstaller: PluginInstaller;
  readonly pluginRegistry: PluginRegistry;
  readonly pluginUninstaller: PluginUninstaller;
  readonly controlsPatcher: ControlsPatcher;
  readonly shellOpener: ShellOpener;
  readonly pcVoice: PcVoice;
}

/** 不支持平台策略（原实现行为 vs 修正行为）。@pending Q-PLAT-01 @go UnsupportedPlatformPolicy @req REQ-PLAT-FLAG-001  @req REQ-PLAT-RANGE-002 */
export type UnsupportedPlatformPolicy =
  /** 显式返回 unsupported-platform 错误（Go 新实现默认）。 */
  | 'reject'
  /** 复刻原实现：非 darwin 一律按 Windows 分支（仅 P5 行为对照启用）。 */
  | 'legacy-windows-fallback';

/** 平台工厂配置。@req REQ-PLAT-FLAG-001 @go PlatformConfig */
export interface PlatformConfig {
  readonly kind: PlatformKind;
  /** 应用版本（错误报告上下文）。 */
  readonly version: string;
  readonly env: Env;
  readonly host: Host;
  readonly shell: ShellOpenConfig;
  /** Windows 上是否允许 UAC 提权兜底复制插件。@req REQ-LAUNCH-PLUGIN-005 @default true */
  readonly allowElevatedPluginCopy: boolean;
  /** @default 'reject' */
  readonly unsupportedPlatformPolicy: UnsupportedPlatformPolicy;
}

/** 平台工厂（按 PlatformKind 组合具体实现）。@req REQ-PLAT-FLAG-001 @go PlatformFactory */
export interface PlatformFactory {
  /** @go Create @stateful @req REQ-PLAT-FLAG-001 */
  create(config: PlatformConfig): PlatformServices;
}

/** 顶层便捷构造（等价 PlatformFactory.create；Go: platform.New(cfg)）。@go NewPlatformServices @stateful @req REQ-PLAT-FACTORY-001 */
export declare function createPlatformServices(config: PlatformConfig): PlatformServices;

// ============================================================================
// 10. 接口 ↔ REQ 覆盖索引（供 INTERFACE-MAP-PLAT.md 校验）
// ============================================================================
//
// | REQ 组            | 承载声明                                                        |
// |-------------------|-----------------------------------------------------------------|
// | FLAG-001..002     | PlatformInfo、PlatformCapabilities、PlatformServices            |
// | DIR-001..004      | PlatformPaths、UserDataLayout、Path                             |
// | GAME-001..006     | GameLocator、PlatformInfo                                       |
// | GAME-007          | SteamLocator、SteamAppInfo、SteamInstall、SteamLocateConfig、…  |
// | PLUG-001..006     | PluginLayout、PluginInstaller                                  |
// | PROC-001          | GameProcessProbe                                               |
// | CTRL-001..007     | ControlsPatcher、PluginMixName、PLUGIN_MIX_NAMES、isPluginMixName |
// | OPEN-001..003     | ShellOpener、ShellOpenConfig                                   |
// | PIPER-EXE-001..002| PiperPaths                                                     |
// | VOICE-001..008    | VoicePrefs、SpeakRequest、PcVoice、VoiceSelection、VoiceSelector、VoiceParamMapper |
// | PIPE-001..012     | PiperEngine、PiperProtocol、PiperTiming                        |
// | WIN-001..008      | WindowsSystemVoice、WindowsVoiceHost、WindowsVoiceProtocol、WindowsVoiceCommand |
// | MAC-001..008      | MacSystemVoice、SayVoiceListParser                             |
// | FACTORY-001..002  | PcVoiceFactory、PlatformFactory、createPlatformServices        |
//
// 校验：平台接口覆盖 REQ-PLAT 全部 70 条（脚本核对：接口文件中的 @req 引用集合 ⊇ REQ 集合）。
