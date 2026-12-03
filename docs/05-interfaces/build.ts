/**
 * 05-interfaces/build.ts — 构建/打包域接口定义（P2-W2e 草案）
 *
 * 目的
 * ----
 * 用语言中立的 TypeScript 声明表达 ATS Co-Driver「构建/打包域」的全部可观察功能面，
 * 作为 P2 TS 重实现与 P3/P4 Go 实现的接口契约。Go 侧接口必须能由本文件机械翻译
 * （一一对应，见 INTERFACE-MAP-BUILD.md 的翻译表）。本文件不依赖 Node/浏览器类型。
 *
 * 覆盖
 * ----
 * - REQ-BUILD-ART-001..016  产物矩阵与文件清单（Windows/macOS/Linux）
 * - REQ-BUILD-BUN-001..014  esbuild/打包引擎规格
 * - REQ-BUILD-AST-001..012  资源复制规则
 * - REQ-BUILD-LIC-001..010  许可与 THIRD-PARTY-NOTICES
 * - REQ-BUILD-VER-001..009  版本号单源
 * - REQ-BUILD-RT-001..012   运行时载荷（Node/Piper/插件/签名）
 * - REQ-BUILD-IN-001..014   安装/卸载行为
 * - REQ-BUILD-PIPE-001..015 流程/CLI/日志/退出码/可复现性
 * - REQ-BUILD-DEV-001..010  构建仓库内开发工具
 * - REQ-BUILD-CI-001..010   三平台 CI
 * - REQ-BUILD-SEC-001..005  安全
 *
 * 约定（所有接口/方法均按此标注）
 * --------------------------------
 * - @req <REQ ID>         该方法/类型对应的需求条目
 * - @go <Go 名>           P4/P6 的 Go 接口/结构体/常量名（机械翻译目标）
 * - @pkg <go package>     Go 包路径建议（internal/build/...）
 * - @platform <list>      平台差异：windows / macos / linux / all
 * - @pure                 纯函数：同输入同输出，无副作用
 * - @stateful             有状态：调用顺序影响结果
 * - @async                异步（Go 侧返回 (T, error) 且接受 context.Context）
 * - @errors               显式错误条件；错误用 BuildError 携带 ErrorCode
 * - @observable           P5 可对照的外部可观察契约（文件/日志/退出码）
 *
 * 类型映射（Go）
 * -------------
 * - FilePath / Url / Glob / SemVer / Sha256Hex / Iso8601Utc → string
 * - Bytes（Uint8Array）                                    → []byte
 * - readonly T[]                                           → []T（调用方不修改）
 * - ReadonlyMap<K,V>                                       → map[K]V
 * - ReadonlySet<T>                                         → map[T]struct{}
 * - string 字面量联合类型                                   → type X string + 常量
 * - numeric enum                                           → int 常量（值即外部码）
 * - Promise<T>                                             → (T, error)；无结果 → error
 * - interface                                              → interface
 * - readonly struct                                        → struct（值语义）
 * - undefined（可选字段）                                   → 零值/指针；必要时 *T
 * - Uint8Array（二进制内容）                                → []byte
 *
 * 不做的事情
 * ----------
 * - 不声明 esbuild 的完整 API（只声明本产品用到的 BundleSpec 子集）；
 * - 不声明 Inno Setup 编译器/WiX/Apple 公证的厂商 API（只声明生成的数据模型）；
 * - 不声明产品运行期（launcher/server/web/plugin）的行为——见 REQ-LAUNCH/PLAT/WEB/PLUG；
 * - 不声明 dev 工具的网页/截图内容语义（只声明 CLI 与 CDP 交互契约）。
 *
 * 维护：接口变更必须同步 INTERFACE-MAP-BUILD.md 与 REQ-BUILD.md；禁止只改一方。
 */

// ============================================================================
// 0. 基础别名与枚举（Go: 基础类型 + 常量）
// ============================================================================

/** 文件系统路径（绝对路径；分隔符为平台原生）。@go string */
export type FilePath = string;
/** 二进制内容（少量场景，如占位插件/校验）。@go []byte */
export type Bytes = Uint8Array;
/** 十六进制小写 sha256（64 字符）。@go string */
export type Sha256Hex = string;
/** SemVer 版本字符串（MAJOR.MINOR.PATCH[+pre]）。@req REQ-BUILD-VER-002 @go string */
export type SemVer = string;
/** ISO8601 UTC 时间（如 2026-12-03T00:00:00Z）。@go string */
export type Iso8601Utc = string;
/** URL。@go string */
export type Url = string;
/** 简单 glob（* 匹配任意非分隔符字符；** 匹配任意层级；Go 用 path.Match 或自实现）。@go string */
export type Glob = string;
/** 进程退出码（0/1/2；语义见 REQ-BUILD-PIPE-007）。@go int */
export type ExitCode = number;

/** 目标平台。@go type Platform string */
export type BuildPlatform = 'windows' | 'macos' | 'linux';
/** CPU 架构。@go type Arch string */
export type CpuArch = 'x64' | 'arm64';
/** 产物变体。@go type Variant string */
export type BuildVariant =
  | 'windows-portable'
  | 'windows-installer'
  | 'macos-app'
  | 'macos-zip'
  | 'macos-uninstaller'
  | 'linux-portable';

/** 构建阶段（固定顺序；日志与失败定位使用）。@req REQ-BUILD-PIPE-005 @go type Stage string */
export type BuildStage =
  | 'prepare'
  | 'probe-tools'
  | 'bundle'
  | 'copy-assets'
  | 'metadata'
  | 'licenses'
  | 'sign'
  | 'package'
  | 'verify'
  | 'report';

/** 产物类型。@go type ArtifactKind string */
export type ArtifactKind = 'directory' | 'file' | 'zip' | 'app-bundle' | 'exe' | 'tar-gz' | 'command' | 'text' | 'manifest';

/** 警告码（不影响退出码；必须进入报告与 manifest）。@req REQ-BUILD-PIPE-006 */
export type BuildWarningCode =
  | 'W_NODE_NOT_ARM64'
  | 'W_PIPER_UNAVAILABLE'
  | 'W_PIPER_BUILD_FAILED'
  | 'W_PIPER_NOT_RUNNING'
  | 'W_PLUGIN_PLACEHOLDER'
  | 'W_ICON_MISSING'
  | 'W_LICENSE_FALLBACK'
  | 'W_MAYBE_MAPLIBRE_LICENSE';

/** 致命错误码（退出码 1；E_USAGE 为 2）。@req REQ-BUILD-PIPE-007/008 */
export type BuildErrorCode =
  | 'E_USAGE'
  | 'E_DEPS_MISSING'
  | 'E_ENTRY_MISSING'
  | 'E_BUNDLE_FAILED'
  | 'E_ASSET_MISSING'
  | 'E_NODE_RUNTIME_MISSING'
  | 'E_PLUGIN_MISSING'
  | 'E_PIPER_INVALID'
  | 'E_VERSION_MISSING'
  | 'E_VERSION_INVALID'
  | 'E_SIGNING_FAILED'
  | 'E_VERIFY_FAILED'
  | 'E_ZIP_FAILED'
  | 'E_TOOL_MISSING'
  | 'E_PLATFORM_UNSUPPORTED'
  | 'E_IO'
  | 'E_REMOTE_SHAPE';

/** 构建结果码常量（Go: const）。@req REQ-BUILD-PIPE-007 */
export declare const EXIT_OK: 0;
export declare const EXIT_BUILD_FAILED: 1;
export declare const EXIT_USAGE: 2;

/** 构建器内部使用的时间源（可注入以测试可复现性）。@go Clock */
export interface Clock {
  /** @pure */
  nowIso8601(): Iso8601Utc;
}

/** 日志接口（默认实现写 stdout/stderr；测试可注入内存实现）。@req REQ-BUILD-PIPE-009 @go Logger */
export interface BuildLogger {
  /** 阶段开始（stdout：空行 + "== <stage>"）。@req REQ-BUILD-PIPE-005 @stateful */
  stage(stage: BuildStage, message: string): void;
  /** 说明行（stdout，3 空格前缀）。 @stateful */
  note(message: string): void;
  /** 警告（stdout，3 空格 + "! " 前缀；同时进入 result.warnings）。@req REQ-BUILD-PIPE-006 @stateful */
  warn(warning: BuildWarning): void;
  /** 错误（stderr；构建失败前调用）。 @stateful */
  error(error: BuildError): void;
}

// ============================================================================
// 1. 目标与产物模型（REQ-BUILD-ART-*）
// ============================================================================

/**
 * 构建目标：平台 + 架构 + 产物变体。
 * @req REQ-BUILD-ART-001/005/014/015 @go BuildTarget
 */
export interface BuildTarget {
  readonly platform: BuildPlatform;
  readonly arch: CpuArch;
  readonly variant: BuildVariant;
}

/**
 * 单个产物描述（构建完成后由 pipeline 填充）。
 * @req REQ-BUILD-PIPE-011/012 @go Artifact
 */
export interface BuildArtifact {
  /** 稳定 id（如 "W1"、"M2"、"L1"；见 REQ-BUILD-ART 表）。@go ID */
  readonly id: string;
  readonly path: FilePath;
  readonly kind: ArtifactKind;
  readonly sizeBytes: number;
  readonly sha256: Sha256Hex;
  readonly required: boolean;
}

/**
 * 产物矩阵条目（数据表，供三平台 packager 共享；见 REQ-BUILD-ART 总表）。
 * @req REQ-BUILD-ART-015 @go ArtifactSpec
 */
export interface ArtifactSpec {
  readonly id: string;
  readonly platform: BuildPlatform;
  readonly variant: BuildVariant;
  readonly kind: ArtifactKind;
  /** 相对输出根的名称（含版本占位符 "<version>"，由 VersionSource 展开）。 */
  readonly nameTemplate: string;
  readonly required: boolean;
}

/**
 * 平台 packager 必须实现的产物矩阵（三平台共享逻辑 + 差异）。
 * @req REQ-BUILD-ART-001..016 @go PlatformPackager（见 §8）
 */
export interface ArtifactPlan {
  readonly target: BuildTarget;
  readonly artifacts: readonly ArtifactSpec[];
}

// ============================================================================
// 2. 构建请求与上下文（REQ-BUILD-PIPE-001..004）
// ============================================================================

/**
 * CLI 解析后的构建选项（与 REQ-BUILD-PIPE-001 一一对应）。
 * @req REQ-BUILD-PIPE-001 @go BuildFlags
 */
export interface BuildFlags {
  /** --clean：构建前删除输出根内由构建器管理的产物。@default false */
  readonly clean: boolean;
  /** --no-piper：不打包 Piper（Windows 目标忽略）。@req REQ-BUILD-RT-005 */
  readonly noPiper: boolean;
  /** --no-piper-build：禁止自动运行 Piper 源码构建。@req REQ-BUILD-RT-005 */
  readonly noPiperBuild: boolean;
  /** --allow-missing-plugin：缺失插件时写占位符。@req REQ-BUILD-RT-006 */
  readonly allowMissingPlugin: boolean;
  /** --no-zip（macOS）：跳过 .zip。@req REQ-BUILD-ART-010 */
  readonly noZip: boolean;
  /** --keep-app（macOS）：保留未打包 .app。@req REQ-BUILD-ART-012 */
  readonly keepApp: boolean;
  /** --verbose：输出更多调试信息（不改产物）。 */
  readonly verbose: boolean;
}

/**
 * 构建请求：一次构建的全部输入。所有路径为绝对路径或相对 cwd 的路径（实现负责 resolve）。
 * @req REQ-BUILD-PIPE-001..004 @req REQ-BUILD-SEC-001 @go BuildRequest
 */
export interface BuildRequest {
  readonly target: BuildTarget;
  /** 仓库根（含 build/、src/、dist/ 的相对基准）。@req REQ-BUILD-ART-016 */
  readonly repoRoot: FilePath;
  /** 源码根（默认 <repo>/src）。@req REQ-BUILD-BUN-004 */
  readonly sourceRoot: FilePath;
  /** 依赖根（--deps；默认见 REQ-BUILD-PIPE-003）。@req REQ-BUILD-BUN-010 */
  readonly depsRoot: FilePath;
  /** 输出根（--out；默认 <repo>/dist 或 <repo>/dist/ATS Co-Driver）。@req REQ-BUILD-PIPE-003/004 */
  readonly outputRoot: FilePath;
  /** 打包 Node.js 发行版目录（--node）。@req REQ-BUILD-RT-002 */
  readonly nodeRuntimeDir: FilePath;
  /** Piper 运行时目录（--piper；缺省时走解析逻辑）。@req REQ-BUILD-RT-003 */
  readonly piperRuntimeDir?: FilePath;
  /** 版本来源（值在读入时校验）。@req REQ-BUILD-VER-001 */
  readonly version: SemVer;
  readonly flags: BuildFlags;
}

/**
 * 构建上下文：packager 各阶段可用的依赖注入集合（便于 Go 侧测试替换）。
 * @req REQ-BUILD-PIPE-010 @go BuildContext
 */
export interface BuildContext {
  readonly request: BuildRequest;
  readonly files: BuildFileSystem;
  readonly bundler: Bundler;
  readonly tools: ToolRunner;
  readonly licenses: LicenseCollector;
  readonly version: VersionSource;
  readonly templates: TemplateRenderer;
  readonly signing: SigningService;
  readonly piper: PiperRuntimeResolver;
  readonly logger: BuildLogger;
  readonly clock: Clock;
}

/** 计划阶段（prepare）的默认值解析结果（供日志与 manifest 使用）。@req REQ-BUILD-PIPE-003 @go ResolvedPaths */
export interface ResolvedPaths {
  readonly repoRoot: FilePath;
  readonly sourceRoot: FilePath;
  readonly depsRoot: FilePath;
  readonly outputRoot: FilePath;
  readonly nodeRuntimeDir: FilePath;
  readonly piperRuntimeDir?: FilePath;
}

// ============================================================================
// 3. 打包引擎（REQ-BUILD-BUN-*）
// ============================================================================

/** 四个入口名（固定；Go: const 数组）。@req REQ-BUILD-BUN-002 @go EntryName */
export type EntryName = 'launcher' | 'server' | 'parser' | 'generator';

/**
 * 入口定义（数据表；见 REQ-BUILD-BUN §2.1）。
 * @req REQ-BUILD-BUN-002/005/011 @go EntrySpec
 */
export interface EntrySpec {
  readonly name: EntryName;
  /** 相对 <repo>/src 的入口源路径。 */
  readonly entryPoint: string;
  /** 相对 app/ 的输出文件名。 */
  readonly outfile: string;
  /** 额外 nodePaths（相对 <deps>/packages；例如 "apis/navigation"）。 */
  readonly extraNodePaths: readonly string[];
}

/** 四个入口的规范数据（P4 必须逐项一致）。@req REQ-BUILD-BUN-002 @go EntrySpecs */
export declare const ENTRY_SPECS: readonly EntrySpec[];

/**
 * 单次 bundle 规格（esbuild 选项子集；字段语义逐一如 REQ-BUILD-BUN）。
 * @req REQ-BUILD-BUN-001..009/014 @go BundleSpec
 */
export interface BundleSpec {
  readonly name: EntryName;
  readonly entryPoint: FilePath;
  readonly outfile: FilePath;
  readonly bundle: true;
  readonly platform: 'node';
  readonly format: 'esm';
  readonly target: 'node24';
  /** 4 个 workspace alias（绝对路径）。@req REQ-BUILD-BUN-004 */
  readonly alias: ReadonlyMap<string, FilePath>;
  /** nodePaths 顺序见 REQ-BUILD-BUN-005。 */
  readonly nodePaths: readonly FilePath[];
  readonly external: readonly string[];
  /** 固定 banner（逐字节见 REQ-BUILD-BUN-007）。 */
  readonly banner: string;
  readonly legalComments: 'none';
  readonly logLevel: 'warning';
  readonly metafile: true;
  readonly minify: false;
  readonly sourcemap: false;
  /** 仅 site-scenes 使用（REQ-BUILD-BUN-014）：define 映射。 */
  readonly define?: ReadonlyMap<string, string>;
}

/**
 * 单次 bundle 结果。
 * @req REQ-BUILD-BUN-008 @go BundleResult
 */
export interface BundleResult {
  /** metafile 中出现的全部输入文件路径（绝对或相对；实现负责规范化为绝对路径）。 */
  readonly metafileInputs: readonly FilePath[];
  /** 产物字节数（用于日志 "bundled <name>: <MB> MB"）。@req REQ-BUILD-BUN-012 */
  readonly outputBytes: number;
}

/**
 * 打包引擎抽象：仅允许两个实现（P4 外部 esbuild 适配器 / P6 内置 bundler）。
 * @req REQ-BUILD-BUN-013 @go Bundler
 */
export interface Bundler {
  /** 执行一次 bundle；失败必须返回携带 E_BUNDLE_FAILED 的 BuildError。@async @stateful */
  bundle(spec: BundleSpec): Promise<BundleResult>;
}

/** 从 metafile 提取的第三方包（供 LIC-005 与 "N bundled packages"）。@req REQ-BUILD-BUN-008 @go BundledPackage */
export interface BundledPackage {
  readonly name: string;
  readonly version?: string;
  readonly license?: string;
  readonly directory: FilePath;
}

/** 从 metafileInputs 提取第三方包（含 Windows 反斜杠路径归一化、scoped 包）。@req REQ-BUILD-BUN-008 @go BundledPackageScanner */
export interface BundledPackageScanner {
  /** @pure */
  scan(inputs: readonly FilePath[]): readonly BundledPackage[];
}


// ============================================================================
// 4. 资源复制（REQ-BUILD-AST-*）
// ============================================================================

/** 资源规则 id（与 REQ-BUILD-AST §3.1 表一一对应）。@req REQ-BUILD-AST-001..012 @go AssetRuleID */
export type AssetRuleId =
  | 'web'
  | 'resources'
  | 'maplibre'
  | 'native'
  | 'plugin-win'
  | 'plugin-mac'
  | 'piper'
  | 'node-win'
  | 'node-mac'
  | 'node-linux'
  | 'icon-win'
  | 'license';

/** 资源复制规则（来源 → 目标；是否必需；过滤）。@req REQ-BUILD-AST-001..012 @go AssetRule */
export interface AssetRule {
  readonly id: AssetRuleId;
  readonly kind: 'file' | 'directory';
  /** 来源绝对路径（由 packager 依平台/参数解析）。 */
  readonly from: FilePath;
  /** 目标绝对路径（产物内）。 */
  readonly to: FilePath;
  readonly required: boolean;
  /** 递归复制时排除（文件名/目录名精确匹配；简单 glob）。@req REQ-BUILD-AST-006 */
  readonly exclude?: readonly Glob[];
  /** 仅对这些相对路径做 include 过滤（如 maplibre 两个文件）；缺省 = 全部。 */
  readonly include?: readonly Glob[];
  /** 复制后 chmod（八进制，如 0o755）。@req REQ-BUILD-AST-007/011 */
  readonly mode?: number;
}

/** 资源复制结果（用于报告/manifest）。@req REQ-BUILD-AST-010 @go AssetReport */
export interface AssetReport {
  readonly copied: readonly { readonly rule: AssetRuleId; readonly bytes: number }[];
}

/**
 * 文件系统抽象（Go 侧为 os 封装；测试可注入内存 fs/fake fs）。
 * @req REQ-BUILD-PIPE-010 @go FileSystem
 */
export interface BuildFileSystem {
  /** @pure */
  exists(path: FilePath): boolean;
  /** @pure */
  isDirectory(path: FilePath): boolean;
  /** @pure */
  readText(path: FilePath): string;
  /** @pure */
  readBytes(path: FilePath): Bytes;
  /** @async @stateful */
  writeText(path: FilePath, content: string): Promise<void>;
  /** @async @stateful */
  writeBytes(path: FilePath, content: Bytes): Promise<void>;
  /** @async 递归复制目录（保留相对结构与文件内容）。 @stateful */
  copyDirectory(from: FilePath, to: FilePath, opts?: { readonly exclude?: readonly Glob[] }): Promise<void>;
  /** @async @stateful */
  copyFile(from: FilePath, to: FilePath): Promise<void>;
  /** @async @stateful */
  makeDirectory(path: FilePath): Promise<void>;
  /** @async 递归删除；不存在不报错。 @stateful */
  remove(path: FilePath): Promise<void>;
  /** @async @stateful */
  chmod(path: FilePath, mode: number): Promise<void>;
  /** @async 目录条目（用于 hash/遍历）。@pure 读取快照 */
  listDirectory(path: FilePath): readonly string[];
  /** @async 文件大小。@pure */
  size(path: FilePath): number;
}

/** 资源复制器：按规则表复制并返回报告；必需规则缺失 → E_ASSET_MISSING。@req REQ-BUILD-AST-010 @go AssetCopier */
export interface AssetCopier {
  /** @async @errors E_ASSET_MISSING/E_IO @stateful */
  copy(rules: readonly AssetRule[]): Promise<AssetReport>;
}

// ============================================================================
// 5. 许可收集（REQ-BUILD-LIC-*）
// ============================================================================

/** 许可来源种类（决定标题与文本来源）。@req REQ-BUILD-LIC-002..005 @go LicenseSourceKind */
export type LicenseSourceKind = 'node-runtime' | 'piper' | 'piper-phonemize' | 'espeak-ng' | 'onnxruntime' | 'maplibre' | 'bundled-package' | 'static-url';

/** 单个许可来源。@req REQ-BUILD-LIC-002..007 @go LicenseSource */
export interface LicenseSource {
  readonly kind: LicenseSourceKind;
  /** 条目名（如 "Node.js"、"left-pad"）。 */
  readonly name: string;
  /** 版本（Node 取打包运行时版本；包取 package.json version）。 */
  readonly version?: string;
  /** SPDX 或 package.json license 字段（对象则取 type）。 */
  readonly license?: string;
  /** 包/运行时目录（用于 LIC-006 查找许可文件）。 */
  readonly directory?: FilePath;
  /** 直接指定许可文本文件（覆盖目录查找）。 */
  readonly licenseFile?: FilePath;
  /** 许可文本最大字节（Node 为 4000）。@req REQ-BUILD-LIC-002 */
  readonly textMaxBytes?: number;
  /** 文本缺失时的回退 URL 文案（如 Piper 项目页）。@req REQ-BUILD-LIC-003 */
  readonly fallbackUrl?: Url;
}

/** 单个通知条目（生成后的结果，可逐字节断言）。@req REQ-BUILD-LIC-001 @go LicenseEntry */
export interface LicenseEntry {
  readonly title: string;
  readonly text: string;
}

/** 完整通知文档。@req REQ-BUILD-LIC-001/008 @go LicenseNotices */
export interface LicenseNotices {
  readonly title: string;
  readonly preamble: string;
  readonly entries: readonly LicenseEntry[];
  /** 渲染为最终文件文本（UTF-8，LF，末尾一个 \n）。@req REQ-BUILD-LIC-009 @pure */
  render(): string;
}

/** 许可文本解析：按 LIC-006 的顺序查找文件。@req REQ-BUILD-LIC-006 @go LicenseTextResolver */
export interface LicenseTextResolver {
  /** @pure 命中返回 trim 后文本；未命中返回 null。 */
  resolve(directory: FilePath): string | null;
}

/** 许可收集器。@req REQ-BUILD-LIC-001..010 @go LicenseCollector */
export interface LicenseCollector {
  /** 按固定顺序（LIC-008）组装通知文档。@async @errors E_IO @stateful */
  collect(sources: readonly LicenseSource[]): Promise<LicenseNotices>;
  /** 渲染并写入目标文件（LIC-001 路径由 packager 决定）。@async @stateful */
  write(notices: LicenseNotices, destination: FilePath): Promise<void>;
}

// ============================================================================
// 6. 版本单源（REQ-BUILD-VER-*）
// ============================================================================

/** 构建版本信息（来源值 + 可选构建元数据）。@req REQ-BUILD-VER-001/008 @go BuildBuildVersionInfo */
export interface BuildBuildVersionInfo {
  readonly version: SemVer;
  readonly commit?: string;
  readonly builtAt?: Iso8601Utc;
}

/** 版本来源：唯一真实的版本读取入口；缺失/非法必须返回 E_VERSION_*。@req REQ-BUILD-VER-001/002/006/007/009 @go VersionSource */
export interface VersionSource {
  /** @errors E_VERSION_MISSING/E_VERSION_INVALID @pure */
  read(): SemVer;
}

/** 模板渲染（唯一变量 __VERSION__；逐字节替换）。@req REQ-BUILD-VER-004 @go TemplateRenderer */
export interface TemplateRenderer {
  /** @pure */
  render(templateText: string, vars: ReadonlyMap<string, string>): string;
  /** @async 读取模板文件 → 替换 → 写入目标。@errors E_IO @stateful */
  renderFile(templatePath: FilePath, destination: FilePath, vars: ReadonlyMap<string, string>): Promise<void>;
}

/** 版本派生名称（纯函数；三层平台共用）。@req REQ-BUILD-VER-003/004/005 @go VersionNames */
export interface VersionNames {
  readonly windowsInstallerBaseFilename: string; // ATS-Co-Driver-Setup-<version>
  readonly macosZipFilename: string;             // ATS-Co-Driver-<version>-macOS.zip
  readonly macosStageDirName: string;            // ATS Co-Driver <version>
  readonly linuxArchiveFilename: string;         // ats-co-driver-<version>-linux-<arch>.tar.gz
}

/** @pure 由版本推导全部含版本名称。@req REQ-BUILD-VER-005 @go DeriveVersionNames */
export declare function deriveVersionNames(version: SemVer, arch: CpuArch): VersionNames;

// ============================================================================
// 7. 工具链与运行时（REQ-BUILD-RT-* / PIPE-*）
// ============================================================================

/** 外部命令执行结果。@go ToolResult */
export interface ToolResult {
  readonly status: number;
  readonly stdout: string;
  readonly stderr: string;
}

/** 外部命令执行选项。@go RunOptions */
export interface RunOptions {
  readonly cwd?: FilePath;
  readonly env?: ReadonlyMap<string, string>;
  readonly timeoutMs?: number;
  /** true 时把输出透传到进程 stdio（用于 Piper 源码构建）。 */
  readonly inheritStdio?: boolean;
}

/** 外部工具执行器（file/otool/sips/iconutil/codesign/ditto/plutil/npm 等）。@req REQ-BUILD-RT-004/007 @go ToolRunner */
export interface ToolRunner {
  /** 执行并要求退出码 0；否则抛 BuildError(E_TOOL_MISSING/E_IO 等)。@async @stateful */
  run(command: string, args: readonly string[], options?: RunOptions): Promise<ToolResult>;
  /** 执行但不要求退出码 0（用于探测）。@async @stateful */
  tryRun(command: string, args: readonly string[], options?: RunOptions): Promise<ToolResult>;
}

/** 工具链探测（版本/格式/依赖）。@req REQ-BUILD-RT-004/010 @go ToolchainProbe */
export interface ToolchainProbe {
  /** file -b 输出（trim）。@async @pure */
  fileType(path: FilePath): Promise<string>;
  /** otool -L 的 @rpath 依赖列表。@async @pure */
  otoolRpathDependencies(path: FilePath): Promise<readonly string[]>;
}

/** Node 运行时校验结果。@req REQ-BUILD-RT-001/002 @go NodeRuntimeCheck */
export interface NodeRuntimeCheck {
  readonly valid: boolean;
  readonly fileType: string;
  readonly warning?: BuildWarning;
}

/** Node 运行时解析/校验。@req REQ-BUILD-RT-001/002/011 @go NodeRuntimeResolver */
export interface NodeRuntimeResolver {
  /** @async @errors E_NODE_RUNTIME_MISSING @pure */
  resolve(dir: FilePath, platform: BuildPlatform, arch: CpuArch): Promise<NodeRuntimeCheck>;
}

/** Piper 可用性判定（返回第一个问题描述；null 表示可用）。@req REQ-BUILD-RT-004 @go PiperValidator */
export interface PiperValidator {
  /** @async 语法一一对应 piperProblem：无 exe / 无 espeak-ng-data / 非 Mach-O / 非 arm64 / otool 失败 / 缺 @rpath 依赖。 @pure */
  validate(dir: FilePath): Promise<string | null>;
}

/** Piper 解析结果。@req REQ-BUILD-RT-003/005 @go PiperOutcome */
export interface PiperOutcome {
  readonly state: 'none' | 'cached' | 'built' | 'unavailable';
  readonly directory?: FilePath;
  readonly warnings: readonly BuildWarning[];
}

/** Piper 解析器（缓存 → 自动构建一次 → 降级）。@req REQ-BUILD-RT-003/005/009 @go PiperRuntimeResolver */
export interface PiperRuntimeResolver {
  /** @async @stateful */
  resolve(options: {
    readonly explicitDir?: FilePath;
    readonly defaultDir: FilePath;
    readonly noPiper: boolean;
    readonly noPiperBuild: boolean;
    readonly buildScript: FilePath;
  }): Promise<PiperOutcome>;
}

/** Piper 源码构建器（PIP 脚本语义；供 P6 Go 实现替换 sh 脚本）。@req REQ-BUILD-RT-003/SEC-004 @go PiperRuntimeBuilder */
export interface PiperRuntimeBuilder {
  /** @async 返回退出码 + 输出；失败不抛出（由 resolver 降级）。 @stateful */
  build(options: { readonly script: FilePath; readonly repoRoot: FilePath }): Promise<ToolResult>;
}

/** 签名结果。@req REQ-BUILD-RT-007/008 @go SignReport */
export interface SignReport {
  readonly signedFiles: number;
  readonly bundleSigned: boolean;
  readonly verified: boolean;
  readonly identity: '-' | 'none';
}

/** macOS ad-hoc 签名服务（Windows/Linux 返回空报告）。@req REQ-BUILD-RT-007/008 @go SigningService */
export interface SigningService {
  /** @async @errors E_SIGNING_FAILED/E_VERIFY_FAILED @stateful */
  signApp(appPath: FilePath): Promise<SignReport>;
}

/** 占位插件内容（RT-006 逐字节要求）。@req REQ-BUILD-RT-006 @go PlaceholderPlugin */
export declare const PLACEHOLDER_PLUGIN_CONTENT: string;


// ============================================================================
// 8. 平台打包器与流水线（REQ-BUILD-ART / PIPE-*）
// ============================================================================

/** 单个阶段的诊断记录。@req REQ-BUILD-PIPE-005/010 @go StepReport */
export interface StepReport {
  readonly stage: BuildStage;
  readonly status: 'ok' | 'warn' | 'fail';
  readonly durationMs: number;
  readonly message?: string;
}

/** 构建结果（pipeline 返回值）。@req REQ-BUILD-PIPE-006/007/011 @go BuildResult */
export interface BuildResult {
  readonly exitCode: 0 | 1 | 2;
  readonly artifacts: readonly BuildArtifact[];
  readonly warnings: readonly BuildWarning[];
  readonly errors: readonly BuildError[];
  readonly steps: readonly StepReport[];
  readonly manifest?: BuildManifest;
  readonly elapsedMs: number;
}

/**
 * 平台打包器：三平台共享的流水线阶段 + 平台差异钩子。
 * 共享逻辑（bundle/资源/许可/版本/报告）必须由公共实现提供，平台实现只覆盖差异
 * （布局、运行时文件名、签名、zip/app 打包、安装器生成）。单源构建器约定 C-01（见 REQ-BUILD §0.4）@go PlatformPackager
 */
export interface PlatformPackager {
  /** @pure */
  supports(target: BuildTarget): boolean;
  /** 输出根内的目标产物根（如 Windows: <out>/ATS Co-Driver；macOS: <out>）。 @pure */
  artifactRoot(ctx: BuildContext): FilePath;
  /** 计算资源规则（来源→目标），含平台运行时文件名。@req REQ-BUILD-AST-001..012 @go AssetRules @pure */
  assetRules(ctx: BuildContext): readonly AssetRule[];
  /** 生成 bundle 规格列表（顺序 = ENTRY_SPECS）。@req REQ-BUILD-BUN-001..014 @pure */
  bundleSpecs(ctx: BuildContext): readonly BundleSpec[];
  /** 写平台元数据（Info.plist/PkgInfo/README/uninstaller/图标等）。@req REQ-BUILD-ART-005..013 @async @stateful */
  writeMetadata(ctx: BuildContext, bundled: readonly BundledPackage[]): Promise<void>;
  /** 写许可文件（路径平台相关）。@req REQ-BUILD-LIC-001 @async @stateful */
  writeLicenses(ctx: BuildContext, notices: LicenseNotices): Promise<void>;
  /** 签名（Windows/Linux 空实现）。@req REQ-BUILD-RT-007/008 @async @stateful */
  sign(ctx: BuildContext): Promise<SignReport>;
  /** 打包最终产物（zip/安装器/tar.gz）并返回 artifacts。@req REQ-BUILD-ART-010/013/014 @async @stateful */
  package(ctx: BuildContext): Promise<readonly BuildArtifact[]>;
  /** 校验产物（存在性/权限/plutil 等）。@req REQ-BUILD-ART/PIPE-010 @async @stateful */
  verify(ctx: BuildContext, artifacts: readonly BuildArtifact[]): Promise<void>;
}

/** Windows 打包器（含 Inno Setup 数据模型生成）。@req REQ-BUILD-ART-001..004/013/IN-001..008 @go WindowsPackager */
export interface WindowsPackager extends PlatformPackager {
  /** @pure 生成 Inno Setup 数据模型（模板替换后的 iss 语义）。@req REQ-BUILD-IN-001..008 */
  installerSpec(ctx: BuildContext): WindowsInstallerSpec;
}

/** macOS 打包器（.app/.zip/uninstaller/README/签名）。@req REQ-BUILD-ART-005..012/IN-009..014 @go MacosPackager */
export interface MacosPackager extends PlatformPackager {
  /** @pure */
  infoPlistSpec(ctx: BuildContext): MacosInfoPlistSpec;
  /** @pure */
  uninstallerSpec(ctx: BuildContext): MacosUninstallerSpec;
}

/** Linux 打包器（P6）。@req REQ-BUILD-ART-014 @go LinuxPackager */
export interface LinuxPackager extends PlatformPackager {
  /** @pure */
  launcherScriptSpec(ctx: BuildContext): LinuxLauncherSpec;
}

/**
 * 构建流水线：prepare → bundle → copy-assets → metadata → licenses → sign → package → verify → report。
 * @req REQ-BUILD-PIPE-005/010 @go Pipeline
 */
export interface BuildPipeline {
  /** 运行完整构建；不抛异常，失败封装为 BuildResult.EXIT_BUILD_FAILED。@async @observable @stateful */
  run(request: BuildRequest): Promise<BuildResult>;
}

/** 构建入口（CLI 层调用；等价 build.mjs / build-macos.mjs 主函数）。@req REQ-BUILD-PIPE-001/013..015 @go RunCLI */
export interface BuildCLI {
  /** 解析 argv 并执行；返回进程退出码。@async @observable @errors E_USAGE @stateful */
  main(argv: readonly string[]): Promise<ExitCode>;
}

// ============================================================================
// 9. 安装/卸载数据模型（REQ-BUILD-IN-*）
// ============================================================================

/** Inno Setup 任务（快捷方式等）。@req REQ-BUILD-IN-003 @go InstallerTask */
export interface InstallerTask {
  readonly name: string;
  readonly description: string;
  readonly groupDescription: string;
}

/** Inno Setup 图标/快捷方式。@req REQ-BUILD-IN-003 @go InstallerIcon */
export interface InstallerIcon {
  readonly name: string;
  readonly filename: string;
  readonly workingDir: string;
  readonly iconFilename: string;
  readonly comment?: string;
  readonly tasks?: string;
}

/** 防火墙规则（安装/卸载）。@req REQ-BUILD-IN-004 @go FirewallRule */
export interface FirewallRule {
  readonly name: string;
  readonly direction: 'in';
  readonly action: 'allow';
  readonly program: string;
  readonly enable: true;
  readonly profiles: 'private,public';
  readonly remoteIp: 'localsubnet';
}

/** 安装器/卸载器动作（Inno [Run]/[UninstallRun]/[Code] 的语义模型）。@req REQ-BUILD-IN-002..008 @go InstallerAction */
export type InstallerAction =
  | { readonly kind: 'copy-files'; readonly source: string; readonly destination: string; readonly flags: readonly string[] }
  | { readonly kind: 'netsh-add-firewall'; readonly rule: FirewallRule }
  | { readonly kind: 'netsh-delete-firewall'; readonly name: string }
  | { readonly kind: 'create-icons'; readonly icons: readonly InstallerIcon[] }
  | { readonly kind: 'stop-own-process'; readonly executablePattern: string }
  | { readonly kind: 'remove-game-plugins'; readonly pluginListFile: string; readonly pluginBasename: string }
  | { readonly kind: 'prompt-delete-user-data'; readonly directory: string; readonly defaultAnswer: 'no' }
  | { readonly kind: 'start-now'; readonly command: string; readonly description: string };

/** Windows 安装器完整规格（生成 installer.iss 的数据源）。@req REQ-BUILD-IN-001..008 @req REQ-BUILD-SEC-003 @go WindowsInstallerSpec */
export interface WindowsInstallerSpec {
  readonly appId: string;
  readonly appName: string;
  readonly appVersion: SemVer;
  readonly appPublisher: string;
  readonly appComments: string;
  readonly defaultDirName: string;
  readonly disableProgramGroupPage: boolean;
  readonly privilegesRequired: 'admin';
  readonly architecturesAllowed: 'x64compatible';
  readonly architecturesInstallIn64BitMode: 'x64compatible';
  readonly minWindowsVersion: string;
  readonly outputDir: string;
  readonly outputBaseFilename: string;
  readonly setupIconFile: string;
  readonly uninstallDisplayIcon: string;
  readonly uninstallDisplayName: string;
  readonly compression: 'lzma2/ultra64';
  readonly solidCompression: true;
  readonly wizardStyle: 'modern';
  readonly closeApplications: 'no';
  readonly tasks: readonly InstallerTask[];
  readonly files: readonly InstallerAction[];
  readonly icons: readonly InstallerIcon[];
  readonly run: readonly InstallerAction[];
  readonly uninstallRun: readonly InstallerAction[];
  readonly userDataDirectory: string;
  readonly pluginListFile: string;
}

/** macOS Info.plist 数据模型。@req REQ-BUILD-ART-007 @go MacosInfoPlistSpec */
export interface MacosInfoPlistSpec {
  readonly keys: ReadonlyMap<string, string>;
  readonly versionPlaceholder: '__VERSION__';
}

/** macOS 卸载器数据模型。@req REQ-BUILD-IN-011/012 @go MacosUninstallerSpec */
export interface MacosUninstallerSpec {
  readonly appCandidates: readonly FilePath[];
  readonly userDataDirectory: FilePath;
  readonly pluginBasenameWhitelist: readonly string[];
  readonly steamFallbackGlobs: readonly FilePath[];
  readonly logPath: FilePath;
}

/** macOS 启动脚本数据模型（launcher.sh 语义）。@req REQ-BUILD-IN-010 @go MacosLauncherSpec */
export interface MacosLauncherSpec {
  readonly resourcesAppDir: string;
  readonly bundledNode: string;
  readonly launcherModule: string;
  readonly logDirectory: string;
  readonly logFile: string;
  readonly incompleteMessage: string;
}

/** Linux 启动脚本数据模型（P6）。@req REQ-BUILD-ART-014 @go LinuxLauncherSpec */
export interface LinuxLauncherSpec {
  readonly scriptName: string;
  readonly bundledNode: string;
  readonly launcherModule: string;
  readonly stateDirectory: string;
}

// ============================================================================
// 10. 开发工具（REQ-BUILD-DEV-*）
// ============================================================================

/** 静态预览服务器句柄。@req REQ-BUILD-DEV-001/002 @go PreviewServer */
export interface PreviewServer {
  /** 启动并返回监听端口；端口 0 时由系统分配。@async @errors E_IO @stateful */
  listen(options: { readonly root: FilePath; readonly port: number }): Promise<{ readonly port: number; close(): Promise<void> }>;
}

/** MIME 映射表（固定 10 项 + 默认）。@req REQ-BUILD-DEV-001 @go MimeTable */
export declare const PREVIEW_MIME_TYPES: ReadonlyMap<string, string>;

/** 开发工具共享请求（bundle 输出到 <repo>/build/out）。@req REQ-BUILD-DEV-003/004/009/010 @go DevToolRequest */
export interface DevToolRequest {
  readonly repoRoot: FilePath;
  readonly depsRoot: FilePath;
  readonly argv: readonly string[];
}

/** showcase 运行器。@req REQ-BUILD-DEV-003 @go ShowcaseRunner */
export interface ShowcaseRunner {
  /** @async 返回子进程退出码。 @stateful */
  run(request: DevToolRequest): Promise<ExitCode>;
}

/** 场景提取运行器。@req REQ-BUILD-DEV-004 @go SceneExtractor */
export interface SceneExtractor {
  /** @async 返回子进程退出码。 @stateful */
  run(request: DevToolRequest): Promise<ExitCode>;
}

/** 截图请求。@req REQ-BUILD-DEV-005 @go ScreenshotRequest */
export interface ScreenshotRequest {
  readonly url: Url;
  readonly outputPrefix: FilePath;
  readonly width: number;   // 默认 1280
  readonly height: number;  // 默认 800
  readonly timesMs: readonly number[]; // 默认 [3000]
  readonly scale: number;   // 默认 1
  /** SHOT_PRE：时间点 + JS（按时间排序后与 times 合并）。 */
  readonly preSteps?: readonly { readonly timeMs: number; readonly script: string }[];
  /** SHOT_EVAL：最后执行的 JS。 */
  readonly evalScript?: string;
}

/** 截图结果。@req REQ-BUILD-DEV-005 @go ScreenshotResult */
export interface ScreenshotResult {
  readonly shots: readonly { readonly timeMs: number; readonly file: FilePath }[];
  readonly consoleLines: readonly string[];
  readonly pageErrors: readonly string[];
}

/** CDP 截图器。@req REQ-BUILD-DEV-005/006 @go CdpScreenshotter */
export interface CdpScreenshotter {
  /** @async @errors E_TOOL_MISSING（浏览器不可用）/E_IO @stateful */
  capture(request: ScreenshotRequest, options: { readonly browserPath?: FilePath }): Promise<ScreenshotResult>;
}

/** 发布统计。@req REQ-BUILD-DEV-007/008 @go ReleaseStatsReporter */
export interface ReleaseStatsReporter {
  /** @async @errors E_IO/E_REMOTE_SHAPE @stateful */
  fetch(repository: string): Promise<readonly { readonly tag: string; readonly name: string; readonly downloads: number }[]>;
}

/** 统计输出格式常量（列宽）。@req REQ-BUILD-DEV-007 @go StatsFormat */
export declare const STATS_COLUMN_WIDTHS: { readonly tag: 10; readonly name: 36; readonly count: 7; readonly totalIndent: 47 };

// ============================================================================
// 11. CI 矩阵（REQ-BUILD-CI-*）
// ============================================================================

/** 工具链需求。@req REQ-BUILD-CI-002..004/007 @go ToolchainRequirement */
export interface ToolchainRequirement {
  readonly name: string;
  readonly version: string;
  readonly purpose: string;
}

/** CI 矩阵单元。@req REQ-BUILD-CI-001..010 @go CiCell */
export interface CiCell {
  readonly platform: BuildPlatform;
  readonly arch: CpuArch;
  readonly runnerOs: string;
  readonly toolchain: readonly ToolchainRequirement[];
  readonly buildTargets: readonly BuildVariant[];
  readonly tests: readonly string[];
  readonly signing: 'none' | 'ad-hoc';
}

/** CI 矩阵。@req REQ-BUILD-CI-001 @go CiMatrix */
export interface CiMatrix {
  readonly cells: readonly CiCell[];
}

/** @pure 规范三平台 CI 矩阵（Windows x64 / macOS arm64 / Linux x64）。@req REQ-BUILD-CI-001 @go DefaultCiMatrix */
export declare function defaultCiMatrix(): CiMatrix;

// ============================================================================
// 12. 诊断、错误与构建清单（REQ-BUILD-PIPE-006/008/011）
// ============================================================================

/** 警告。@req REQ-BUILD-PIPE-006 @go BuildWarning */
export interface BuildWarning {
  readonly code: BuildWarningCode;
  readonly message: string;
}

/** 致命错误。@req REQ-BUILD-PIPE-008 @go BuildError */
export interface BuildError {
  readonly code: BuildErrorCode;
  readonly message: string;
  readonly hint?: string;
  /** 相关路径（用于日志与测试断言）。 */
  readonly path?: FilePath;
}

/** 构建清单（PIPE-011 schema 的 TS 视图）。@req REQ-BUILD-PIPE-011 @req REQ-BUILD-SEC-002/005 @go BuildManifest */
export interface BuildManifest {
  readonly schemaVersion: 1;
  readonly version: SemVer;
  readonly commit: string | null;
  readonly builtAt: Iso8601Utc;
  readonly target: { readonly platform: BuildPlatform; readonly arch: CpuArch };
  readonly artifacts: readonly { readonly id: string; readonly path: string; readonly kind: ArtifactKind; readonly sizeBytes: number; readonly sha256: Sha256Hex }[];
  readonly inputs: BuildManifestInputs;
  readonly toolchain: { readonly esbuild: string; readonly node: string; readonly os: string };
  readonly flags: BuildFlags;
  readonly warnings: readonly BuildWarning[];
}

/** manifest 的输入版本/哈希段。@req REQ-BUILD-RT-012 @go BuildManifestInputs */
export interface BuildManifestInputs {
  readonly node: { readonly version: string; readonly arch: CpuArch; readonly sha256: Sha256Hex };
  readonly piper: { readonly present: boolean; readonly version: string; readonly source: 'cached' | 'built' | 'none' };
  readonly plugin: { readonly sha256: Sha256Hex; readonly fileType: string };
  readonly nativeAddons: readonly { readonly name: string; readonly sha256: Sha256Hex }[];
  readonly maplibre: { readonly version: string };
}

/** 构建器常量的统一出口（Go: constants.go）。@req REQ-BUILD-ART-001..016 @req REQ-BUILD-BUN-001..014 @req REQ-BUILD-LIC-001..010 @go BuildConstants */
export interface BuildConstants {
  readonly entrySpecs: readonly EntrySpec[];
  readonly esmBanner: string;
  readonly externalModules: readonly string[];
  readonly noticeSeparatorLength: 78;
  readonly licenseFileCandidates: readonly string[];
  readonly piperVersionLabel: string;
  readonly onnxRuntimeVersion: string;
  readonly espeakNgVersion: string;
  readonly infoPlistKeys: ReadonlyMap<string, string>;
}

/** @pure 全部构建常量的规范值。@req REQ-BUILD-BUN-001..014 @req REQ-BUILD-LIC-001..010 @req REQ-BUILD-ART-001..016 @go DefaultBuildConstants */
export declare function defaultBuildConstants(): BuildConstants;

// ============================================================================
// 13. Go 机械翻译检查清单（P4/P6 评审用）
// ============================================================================
/**
 * 1. interface → Go interface；readonly T[] → []T；Promise<T> → (T, error)；
 *    Uint8Array → []byte；ReadonlyMap → map。
 * 2. 字符串字面量联合 → type X string + 常量（值固定，见 §0/§1 枚举）。
 * 3. 可选字段 → 指针或零值语义（Go 注释写明“未提供”与“零值”区别）。
 * 4. 错误统一为 BuildError（Go: struct + error 接口实现）；pipeline 不 panic。
 * 5. PlatformPackager 的共享阶段必须在 Go 公共包（internal/build）实现一次，
 *    Windows/macOS/Linux 包只实现差异钩子（C-01）。
 * 6. Bundler 允许外部 esbuild 适配器与纯 Go 实现；两者必须通过同一组 BUN-* 测试。
 * 7. CLI（BuildCLI）与 dev 工具 CLI 的退出码/输出流按 PIPE-007/DEV-009 固定。
 * 8. manifest 的 JSON 字段名/顺序/缩进按 PIPE-011 固定（P5 对照依赖）。
 */

// ============================================================================
// 14. 变更记录 / 待办
// ============================================================================
/**
 * 版本：P2-W2e-2（2026-12-03，task-62）：REQ 注解覆盖补全至 127/127（C4 100%）、57 个 interface 方法全部标注 @pure/@stateful（C5 build.ts 0 missing）、清理 token 警告（C-01 / AST / BUN / category-only），tsc --strict 通过。
 * 版本：P2-W2e-1（2026-12-03），基于 REQ-BUILD（127 REQ）与 P1-WP10 证据。
 * @pending 汇总（详见 INTERFACE-MAP-BUILD.md §5）：
 *   - Q-BUILD-01 版本来源形态（VERSION vs version.json）→ VersionSource 的具体实现；
 *   - Q-BUILD-03/04 Linux 产物形态与插件 .so 可行性 → LinuxPackager 需 P6 定稿；
 *   - Q-BUILD-09 manifest 位置（zip 内/外）→ artifact 列表需相应调整；
 *   - Q-BUILD-11 esbuild 版本固定策略 → BuildConstants/manifest.toolchain 字段值；
 *   - Q-BUILD-02 未知参数退出码 2 的迁移影响 → BuildCLI 需 P2 决策。
 * 待办：
 *   - P3：为每个 interface/method 生成 TBD-BUILD-* Go 测试 ID（见 INTERFACE-MAP-BUILD.md §3）；
 *   - P4：Go 侧 interface 与本文一一实现后，回填 @go 名称并做机械翻译评审；
 *   - P6：CI 矩阵实现（defaultCiMatrix）与三平台 packager 落地。
 */

