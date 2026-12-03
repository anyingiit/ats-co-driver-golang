# INTERFACE-MAP-BUILD — 构建/打包域接口 ↔ REQ ↔ 测试 ↔ Go 映射

| 项目 | 值 |
|---|---|
| 状态 | **草案（P2-W2e，2026-12-03；与 REQ-BUILD v0.1、build.ts v0.2 同步；task-62 门禁补全记录见 §9）** |
| 作者 | build-scripts agent（P1-WP10 owner） |
| 输入 | `04-requirements/REQ-BUILD.md`（127 REQ）、`05-interfaces/build.ts`（**1028 行、102 个导出、122 处 @req**；C4 build.ts **127/127**、C5 build.ts **0 missing**，2026-12-03 task-62）、P1-WP10 证据（`build/tests/`，9 cases / 549 断言 / JS 行覆盖 551/551=100%） |
| 目的 | 证明构建域接口 100% 覆盖 REQ；给出接口 ↔ REQ ↔ P1 证据 ↔ Go 机械翻译的四方映射；作为 P3 测试设计与 P4 的接口一致性评审清单 |

## 0. 方法与约定

1. **映射粒度**：本域的 10 个 `external` 文件都是 **CLI 脚本**（导出面为 0 个 TS 导出），因此接口映射的单位是“**可观察功能面**”，不是文件导出符号：每个功能面映射到 `build.ts` 的一个 interface/type/常量，并给出实现锚点（文件:行）与 P1 case。
2. **REQ 覆盖判定**：每一个 REQ-BUILD-* 必须至少出现在 §2 的“需求映射”列中一次；§3 用反向表统计，确保 127/127 覆盖，无悬空 REQ、无无主接口。
3. **测试 ID 规则**：P3 的 Go 测试 ID = `TBD-BUILD-&lt;DOMAIN&gt;-&lt;REQ 编号&gt;&lt;小写序号&gt;`（例：`REQ-BUILD-BUN-005` → `TBD-BUILD-BUN-005a``b`…）；P2-W4 汇总到 `TRACEABILITY-BUILD.md`。
4. **Go 映射**：`@go` 注解给出目标名；不限定具体 Go 版本特性（不使用泛型/泛型约束）；所有异步返回 `(T, error)`。
5. 本文件不重复 REQ 的正文（见 REQ-BUILD.md）；只给映射与翻译对照。

## 1. 十个 build 文件 → 接口映射（100% 覆盖 external 清单）

| # | 原文件（行数） | 可观察功能面（导出/CLI） | 接口/类型（build.ts） | 主要 REQ | P1 证据（WP10 case / 断言） |
|---|---|---|---|---|---|
| 1 | `build/build.mjs`（131） | CLI：`--deps/--node/--piper`；Windows 便携产物 | `BuildCLI`、`BuildPipeline`、`WindowsPackager`、`BuildFlags/BuildRequest`、`EntrySpec/BundleSpec`、`AssetRule`、`LicenseCollector`、`ArtifactSpec`、`BuildManifest` | ART-001..004、BUN-001..013、AST-001..010、LIC-001..009、PIPE-001..010 | `cases/build.mjs`（132 断言） |
| 2 | `build/build-macos.mjs`（424） | CLI：`--deps/--node/--piper/--out/--no-piper/--no-piper-build/--allow-missing-plugin/--no-zip/--keep-app`；macOS .app/zip/uninstaller/README | `BuildCLI`、`MacosPackager`、`PiperRuntimeResolver`、`SigningService`、`MacosInfoPlistSpec`、`MacosUninstallerSpec`、`VersionSource/TemplateRenderer`、`BuildWarning` | ART-005..013、BUN-001..012、AST-001..011、LIC-001..009、VER-004..007、RT-001..009、PIPE-003/005/006/008 | `cases/build-macos.mjs`（156 断言） |
| 3 | `build/installer.iss`（115） | Inno Setup 安装/卸载行为（编译由 ISCC 执行） | `WindowsInstallerSpec`、`InstallerAction`、`InstallerTask`、`InstallerIcon`、`FirewallRule` | IN-001..008、ART-013、SEC-003 | P6 `TBD-BUILD-CI-002`；P3 schema 断言（§2） |
| 4 | `build/macos/launcher.sh`（28） | Finder 启动：日志/校验/轮转/exec | `MacosLauncherSpec`（数据模型）+ IN-010 行为 REQ | IN-009/010、ART-008 | `cases/shell-launcher.mjs`（20 断言） |
| 5 | `build/macos/uninstall.command`（124） | 卸载：停进程/删插件/用户数据/Trash | `MacosUninstallerSpec` + IN-011..014 行为 REQ | IN-011/012/013/014 | `cases/shell-uninstall.mjs`（51 断言） |
| 6 | `build/macos/build-piper.sh`（125） | Piper 源码构建（下载/补丁/cmake/组装/签名） | `PiperRuntimeBuilder`、`ToolRunner`、`PiperValidator` | RT-003/004/005、PIPE-013/014、SEC-004 | `cases/shell-build-piper.mjs`（57 断言） |
| 7 | `build/serve.mjs`（20） | 静态预览服务器 | `PreviewServer`、`PREVIEW_MIME_TYPES` | DEV-001/002 | `cases/serve.mjs`（34 断言） |
| 8 | `build/showcase.mjs`（20） | bundle + 运行 showcase | `ShowcaseRunner`、`Bundler` | DEV-003、BUN-014 | `cases/showcase-site-scenes.mjs`（42 断言，合并 case） |
| 9 | `build/site-scenes.mjs`（21） | bundle + 运行场景提取 | `SceneExtractor`、`Bundler` | DEV-004、BUN-014 | 同上 |
| 10a | `build/site-shot.mjs`（58） | CDP 截图循环 | `CdpScreenshotter`、`ScreenshotRequest/Result` | DEV-005/006 | `cases/site-shot.mjs`（37 断言） |
| 10b | `build/stats.mjs`（11） | GitHub release 下载统计 | `ReleaseStatsReporter`、`STATS_COLUMN_WIDTHS` | DEV-007/008 | `cases/stats.mjs`（20 断言） |

> 覆盖结论：`src/coverage-scope.json` 的 external 10 个 build 文件全部有接口映射；合计 P1 证据 **9 case / 549 断言**（showcase+site-scenes 合并为 1 case）。

## 2. 接口 → REQ → 测试（正向映射）

### 2.1 目标/产物模型

| 接口/类型（build.ts） | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `BuildTarget` / `BuildPlatform` / `CpuArch` / `BuildVariant` | ART-001/005/014/015 | build.mjs、build-macos.mjs 命名/布局断言 | TBD-BUILD-ART-001a |
| `BuildArtifact` / `ArtifactSpec` / `ArtifactPlan` / `ArtifactKind` | ART-001..016、PIPE-011 | 两 case 全量布局断言 + manifest 新增 | TBD-BUILD-ART-015a、TBD-BUILD-PIPE-011b |
| `BuildManifest` / `BuildManifestInputs` | PIPE-011/012、VER-008、RT-012 | 新增（P4/P6） | TBD-BUILD-PIPE-011a..c |

### 2.2 构建请求与流水线

| 接口 | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `BuildFlags` | PIPE-001、RT-005/006、ART-010/012 | build-macos 各 flag case | TBD-BUILD-PIPE-001a |
| `BuildRequest` / `ResolvedPaths` | PIPE-002/003/004 | build.mjs/build-macos 默认参数 case | TBD-BUILD-PIPE-002a、003a |
| `BuildContext` | PIPE-010（依赖注入/输入不可变） | 结构要求（P3 新增） | TBD-BUILD-PIPE-010a |
| `BuildStage` / `StepReport` / `BuildLogger` | PIPE-005/006/009 | build-macos 步骤头/警告/report | TBD-BUILD-PIPE-005a |
| `BuildPipeline` / `BuildResult` | PIPE-005..010、ART-016 | 两 case 成功/失败矩阵 | TBD-BUILD-PIPE-007a |
| `BuildCLI` / `ExitCode` / `EXIT_OK/FAILED/USAGE` | PIPE-001/007 | 参数矩阵 + 退出码 | TBD-BUILD-PIPE-007b |
| `Clock` | PIPE-012（可复现性） | 新增 | TBD-BUILD-PIPE-012a |

### 2.3 打包引擎（esbuild）

| 接口 | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `EntryName` / `EntrySpec` / `ENTRY_SPECS` | BUN-002/005 | build.mjs entry order/nodePaths | TBD-BUILD-BUN-002a |
| `BundleSpec` | BUN-001/003/004/006/007/014 | 两 case esbuild 选项断言 | TBD-BUILD-BUN-003a |
| `BundleResult` | BUN-008/012 | bundled 包计数 + 大小日志 | TBD-BUILD-BUN-008a |
| `Bundler` | BUN-009/013 | esbuild 失败/缺 deps | TBD-BUILD-BUN-013a |
| `BundledPackage` / `BundledPackageScanner` | BUN-008、LIC-005 | bundled packages 排序/回退 | TBD-BUILD-BUN-008b |

### 2.4 资源复制

| 接口 | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `AssetRuleId` / `AssetRule` / `AssetReport` / `AssetCopier` | AST-001..012 | 两 case 复制/过滤/缺失断言 | TBD-BUILD-AST-001a |
| `BuildFileSystem` | AST-011、PIPE-010 | 权限/符号链接/输入不可变（P3 新增） | TBD-BUILD-AST-011a |

### 2.5 许可

| 接口 | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `LicenseSourceKind` / `LicenseSource` | LIC-002..005/008 | notices 条目/版本/顺序断言 | TBD-BUILD-LIC-002a |
| `LicenseEntry` / `LicenseNotices` | LIC-001/008/009 | 骨架/排序/幂等 | TBD-BUILD-LIC-001a |
| `LicenseTextResolver` / `LicenseCollector` | LIC-006/007 | 查找顺序/回退文案 | TBD-BUILD-LIC-006a |

### 2.6 版本单源

| 接口 | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `VersionInfo` / `VersionSource` | VER-001/002/007 | 新增（P1 记录旧回退行为） | TBD-BUILD-VER-001a、007a |
| `TemplateRenderer` | VER-004 | plist/readme 替换断言 | TBD-BUILD-VER-004a |
| `VersionNames` / `deriveVersionNames` | VER-003/004/005 | zip/installer 命名断言 | TBD-BUILD-VER-005a |

### 2.7 工具链与运行时

| 接口 | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `ToolRunner` / `RunOptions` / `ToolResult` | RT-004/007、PIPE-008 | 伪工具调用断言（sips/codesign/otool/file…） | TBD-BUILD-RT-007a |
| `ToolchainProbe` | RT-004/010 | file/otool 结果断言 | TBD-BUILD-RT-004a |
| `NodeRuntimeCheck` / `NodeRuntimeResolver` | RT-001/002/011 | node 缺失/非 arm64 警告 | TBD-BUILD-RT-001a |
| `PiperValidator` | RT-004 | 6 个 piperProblem 分支 | TBD-BUILD-RT-004b |
| `PiperOutcome` / `PiperRuntimeResolver` | RT-003/005 | 缓存/自动构建/失败降级 | TBD-BUILD-RT-003a |
| `PiperRuntimeBuilder` | RT-003、PIP、SEC-004 | shell-build-piper 57 断言 | TBD-BUILD-RT-003b |
| `SignReport` / `SigningService` | RT-007/008 | 签名次数/verify/失败路径 | TBD-BUILD-RT-007b |
| `PLACEHOLDER_PLUGIN_CONTENT` | RT-006 | 占位插件逐字节断言 | TBD-BUILD-RT-006a |

### 2.8 平台打包器

| 接口 | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `PlatformPackager` | C-01、ART/AST/LIC/VER/RT 全部平台无关部分 | 两 case 共享行为断言 | TBD-BUILD-ART-002a |
| `WindowsPackager` | ART-001..004/013、IN-001..008 | build.mjs 132 断言；Inno 由 CI | TBD-BUILD-ART-001a |
| `MacosPackager` + `MacosInfoPlistSpec` / `MacosUninstallerSpec` | ART-005..013、IN-009..014、RT-007 | build-macos 156 + shell 71 断言 | TBD-BUILD-ART-005a |
| `LinuxPackager` + `LinuxLauncherSpec` | ART-014 | 新增（P6 CI-004） | TBD-BUILD-ART-014a |

### 2.9 安装/卸载

| 接口 | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `WindowsInstallerSpec` / `InstallerAction` / `InstallerTask` / `InstallerIcon` / `FirewallRule` | IN-001..008、SEC-003 | P3 schema 断言 + P6 CI 安装验收 | TBD-BUILD-IN-001a |
| `MacosLauncherSpec` | IN-009/010、ART-008 | shell-launcher 20 断言 | TBD-BUILD-IN-010a |
| `MacosUninstallerSpec` | IN-011/012/013/014 | shell-uninstall 51 断言 | TBD-BUILD-IN-011a |

### 2.10 开发工具

| 接口 | REQ | P1 证据 | P3 测试 ID |
|---|---|---|---|
| `PreviewServer` / `PREVIEW_MIME_TYPES` | DEV-001/002 | serve.mjs 34 断言 | TBD-BUILD-DEV-001a |
| `DevToolRequest` / `ShowcaseRunner` / `SceneExtractor` | DEV-003/004、BUN-014 | showcase-site-scenes 42 断言 | TBD-BUILD-DEV-003a |
| `ScreenshotRequest/Result` / `CdpScreenshotter` | DEV-005/006 | site-shot 37 断言 | TBD-BUILD-DEV-005a |
| `ReleaseStatsReporter` / `STATS_COLUMN_WIDTHS` | DEV-007/008 | stats 20 断言 | TBD-BUILD-DEV-007a |

### 2.11 CI / 安全 / 常量

| 接口/常量 | REQ | P1/P6 证据 | P3 测试 ID |
|---|---|---|---|
| `CiMatrix` / `CiCell` / `ToolchainRequirement` / `defaultCiMatrix` | CI-001..010、SEC-001/002/003/005 | P6 CI（新增） | TBD-BUILD-CI-001a |
| `BuildWarning` / `BuildWarningCode` | PIPE-006、RT/LIC/ART 警告 | 两 case Warnings 汇总/无警告断言 | TBD-BUILD-PIPE-006a |
| `BuildError` / `BuildErrorCode` | PIPE-007/008 | 两 case 失败消息/退出码 | TBD-BUILD-PIPE-008a |
| `BuildConstants` / `defaultBuildConstants`` | BUN-003/007/008、LIC-006/008、ART-007 常量值 | 两 case 逐项断言 | TBD-BUILD-BUN-003b |

## 3. REQ → 接口覆盖完整性（反向核对）

| REQ 组 | REQ 数 | 覆盖接口（§2 小节） | 悬空 REQ |
|---|---:|---|---|
| ART（产物矩阵/文件清单） | 16 | 2.1、2.8、2.9 | 0 |
| BUN（esbuild） | 14 | 2.3、2.10、2.11 | 0 |
| AST（资源复制） | 12 | 2.4 | 0 |
| LIC（许可） | 10 | 2.5 | 0 |
| VER（版本单源） | 9 | 2.6 | 0 |
| RT（运行时/签名） | 12 | 2.7、2.8 | 0 |
| IN（安装/卸载） | 14 | 2.9 | 0 |
| PIPE（流程/CLI/日志/可复现性） | 15 | 2.2、2.11 | 0 |
| DEV（开发工具） | 10 | 2.10 | 0 |
| CI（矩阵） | 10 | 2.11 | 0 |
| SEC（安全） | 5 | 2.7（SEC-004）、2.11（SEC-001/002/003/005） | 0 |
| **合计** | **127** | — | **0** |

> 说明：CI 组中部分条目（CI-006 测试门禁、CI-009 可复现性）由接口 `CiMatrix`+`BuildManifest` 联合覆盖；其真正的执行验收在 P6 CI 流水线，P3 只验证矩阵数据/清单 schema。
>
> **逐条核对**：§8 附录给出 127 条 REQ 的逐条映射表（127 行，无重复/无遗漏），可直接用脚本核对 REQ 集合与本表的接口/P1 证据。

## 4. Go 机械翻译表（P4/P6）

### 4.1 类型/别名

| TS（build.ts） | Go | 包 | 备注 |
|---|---|---|---|
| `FilePath`/`Url`/`Glob`/`SemVer`/`Sha256Hex`/`Iso8601Utc` | `string` | — | 语义由类型别名/函数注释保证 |
| `Bytes`（Uint8Array） | `[]byte` | — | |
| `readonly T[]` | `[]T` | — | 文档约定调用方不修改 |
| `ReadonlyMap<K,V>` | `map[K]V` | — | |
| `Promise&lt;T&gt;` | `(T, error)` | — | 全部接受 `ctx context.Context` |
| 字符串字面量联合（BuildPlatform/BuildVariant/BuildStage/…） | `type X string` + 常量 | internal/build | 值固定 |
| `ExitCode` | `int` | — | 0/1/2 |
| `BuildError` | `struct{ Code ErrorCode; Message, Hint, Path string }` + `Error() string` | internal/build | 实现 `error` 接口 |

### 4.2 接口 → Go interface / struct

| TS 接口 | Go | 包（建议） | 实现文件（建议） |
|---|---|---|---|
| `BuildPipeline` | `Pipeline interface{ Run(ctx, BuildRequest) (BuildResult, error) }` | internal/build | pipeline.go |
| `BuildCLI` | `func Main(argv []string) int` | cmd/codriver-build | main.go |
| `PlatformPackager` | `Packager interface`（方法同 TS，全部返回 error） | internal/build | packager.go |
| `WindowsPackager` | `windows.Packager struct` | internal/packager/windows | packager.go、iss.go |
| `MacosPackager` | `macos.Packager struct` | internal/packager/macos | packager.go、bundle.go、zip.go、sign.go |
| `LinuxPackager` | `linux.Packager struct` | internal/packager/linux | packager.go、tar.go |
| `Bundler` | `Bundler interface{ Bundle(ctx, BundleSpec) (BundleResult, error) }` | internal/bundle | esbuild.go（P4 适配器）、gobundler.go（P6） |
| `BuildFileSystem` | `FS interface` | internal/fsx | osfs.go、memfs.go（测试） |
| `ToolRunner` | `Runner interface{ Run(ctx, cmd string, args []string, opts RunOptions) (ToolResult, error) }` | internal/tool | runner.go |
| `ToolchainProbe` | `Probe interface` | internal/tool | probe.go |
| `LicenseCollector` | `Collector interface` | internal/license | collector.go、render.go |
| `LicenseTextResolver` | `Resolver interface` | internal/license | text.go |
| `VersionSource` / `TemplateRenderer` | `Source interface{ Read() (SemVer, error) }` / `Renderer interface` | internal/version | source.go、template.go |
| `NodeRuntimeResolver` | `NodeRuntime interface` | internal/runtime | node.go |
| `PiperValidator` / `PiperRuntimeResolver` / `PiperRuntimeBuilder` | `PiperValidator interface` / `PiperResolver interface` / `PiperBuilder interface` | internal/piper | validator.go、resolver.go、builder.go |
| `SigningService` | `Signer interface` | internal/sign | macos.go、noop.go |
| `AssetCopier` | `Copier interface` | internal/assets | copier.go |
| `PreviewServer` / `ShowcaseRunner` / `SceneExtractor` / `CdpScreenshotter` / `ReleaseStatsReporter` | `devtools.Server/Runner/Extractor/Screenshotter/Stats` | internal/devtools（或 cmd/dev-*） | *.go |
| `CiMatrix` / `CiCell` / `ToolchainRequirement` | `ci.Matrix` 等 | internal/ci | matrix.go |
| `BuildManifest` / `BuildManifestInputs` | `build.Manifest` struct（JSON tag 固定） | internal/build | manifest.go |
| `BuildConstants` / `defaultBuildConstants` | `Constants` struct + `DefaultConstants()` | internal/build | constants.go |

### 4.3 PlatformPackager 方法级映射（P4 实现清单）

| TS 方法 | Go 方法 | 阶段（BuildStage） | 共享/差异 | REQ |
|---|---|---|---|---|
| `supports(target)` | `Supports(BuildTarget) bool` | prepare | 差异 | ART-001/005/014 |
| `artifactRoot(ctx)` | `ArtifactRoot(BuildContext) string` | prepare | 差异 | ART-016 |
| `bundleSpecs(ctx)` | `BundleSpecs(BuildContext) []BundleSpec` | bundle | 共享（ENTRY_SPECS + 平台 outfile 前缀） | BUN-002 |
| `assetRules(ctx)` | `AssetRules(BuildContext) []AssetRule` | copy-assets | 共享规则 + 差异运行时名 | AST-001..012 |
| `writeMetadata(ctx, bundled)` | `WriteMetadata(...) error` | metadata | 差异（cmd/plist/README/uninstaller/icon） | ART-004/007/008/009/011 |
| `writeLicenses(ctx, notices)` | `WriteLicenses(...) error` | licenses | 共享内容 + 差异路径 | LIC-001..009 |
| `sign(ctx)` | `Sign(...) (SignReport, error)` | sign | 差异（macOS only） | RT-007/008 |
| `package(ctx)` | `Package(...) ([]BuildArtifact, error)` | package | 差异（ditto/Inno/tar） | ART-010/013/014 |
| `verify(ctx, artifacts)` | `Verify(...) error` | verify | 共享 + 差异（plutil/codesign） | ART-005..012、PIPE-010 |

### 4.4 dev 工具 CLI → Go 命令

| 原脚本 | Go 命令（建议） | 退出码 | 备注 |
|---|---|---|---|
| `build/serve.mjs` | `cmd/dev/serve` | 0/1/2（DEV-009） | 需修复 DEV-002 |
| `build/showcase.mjs` | `cmd/dev/showcase` | 子进程透传 | 依赖 Bundler |
| `build/site-scenes.mjs` | `cmd/dev/scenes` | 子进程透传 | define 语义需等价 |
| `build/site-shot.mjs` | `cmd/dev/shot` | 0/1/2 | 需修复 DEV-006 |
| `build/stats.mjs` | `cmd/dev/stats` | 0/1/2 | 需修复 DEV-008 |

### 4.5 常量与字面量映射

| TS 常量 | Go | 值来源（REQ） |
|---|---|---|
| `ENTRY_SPECS` | `EntrySpecs` | REQ-BUILD-BUN §2.1 |
| `EXIT_OK/EXIT_BUILD_FAILED/EXIT_USAGE` | `ExitOK/ExitBuildFailed/ExitUsage` | PIPE-007 |
| `PREVIEW_MIME_TYPES` | `PreviewMimeTypes` | DEV-001 |
| `STATS_COLUMN_WIDTHS` | `StatsColumnWidths` | DEV-007 |
| `PLACEHOLDER_PLUGIN_CONTENT` | `PlaceholderPluginContent` | RT-006（逐字节） |
| `BuildConstants` / `defaultBuildConstants()` | `Constants` / `DefaultConstants()` | BUN-003/007、LIC-006/008、ART-007 |

## 5. 缺陷/未决问题对接口的影响

| 来源 | 接口影响 | 处理 |
|---|---|---|
| DEF-D1 版本多源 | `VersionSource` 必须成为唯一入口；`TemplateRenderer` 取代 build-macos 的正则+回退 | P4 实现；P3 TBD-BUILD-VER-* |
| DEF-D2 POSIX 崩溃 | `BuildRequest` 全部路径显式化；默认值解析移入 `resolveDefaults()`（PIPE-002） | P4；接口无需新增方法 |
| DEF-D3 70% 重复 | `PlatformPackager` 共享阶段 + 差异钩子（§4.3）；`Bundler`/`AssetCopier`/`LicenseCollector` 单实现 | P4 结构；P6 复用 |
| DEF-D4 serve 崩溃 | `PreviewServer.listen` 增加可注入 handler 错误策略（P3 断言 400/403） | P4；接口语义补 REQ DEV-002 |
| DEF-D5 stats 崩溃 | `ReleaseStatsReporter.fetch` 明确 E_REMOTE_SHAPE + 分页（DEV-008） | P4 |
| DEF-D6 site-shot | `CdpScreenshotter.capture` 增加 `options.browserPath` 与输出目录自动创建契约 | P4 |
| DEF-D7 Node 许可版本 | `LicenseSource.version` 由 `NodeRuntimeResolver` 提供打包版本；测试覆盖构建机≠打包版本 | P4 |
| DEF-D8 供应链 | `PiperRuntimeBuilder` 的下载校验责任（SEC-004） | P4/P6 |
| DEF-D9 demo.js | `AssetRule.include/exclude` 显式规则（AST-012） | P2 决策 |
| DEF-D10 shell 风险 | `MacosLauncherSpec`/`MacosUninstallerSpec` 数据模型 + IN 行为 REQ | P4 |
| Q-BUILD-01 版本来源形态 | `VersionSource` 实现二选一（VERSION/version.json） | P2 决策 |
| Q-BUILD-03/04 Linux 产物与插件 .so | `LinuxPackager`/`LinuxLauncherSpec` 需 P6 定稿 | P6 |
| Q-BUILD-09 manifest 位置 | `BuildManifest.artifacts` 内容随决策调整 | P6 |

## 6. 验证与机械翻译检查清单（P4/P6 评审用）

1. **接口完整性**：`docs/refactor/05-interfaces/build.ts` 中每个 `export` 在本文件 §2 有 REQ 映射；反向 §3 无悬空 REQ（127/127）。
2. **Go 一致性**：P4 的 Go 包中每个 interface 与 build.ts 同名/同方法集（或登记差异）；异步方法返回 `(T, error)` 并接受 `context.Context`。
3. **共享实现**：bundle/asset/license/version/manifest 逻辑只在 internal/build 出现一次；windows/macos/linux 包不含复制粘贴的公共逻辑（C-01/DEF-D3）。
4. **产物契约**：P4 构建器必须通过 P1 的 WP10 行为清单（转换为 Go 测试）+ P3 的 TBD-BUILD-*；P5 用 manifest + 逐文件 sha256 对照原实现产物。
5. **CLI 契约**：`cmd/codriver-build` 与 dev 工具的 `--help`/退出码/stdout-stderr 按 PIPE-007/DEV-009；P6 CI 直接调用这些命令。
6. **类型检查**：`docs/refactor/05-interfaces/build.ts` 可独立通过 TypeScript 检查（P2 已验证：`tsc --noEmit --strict` exit 0）。
7. **文档同步**：接口变更必须同 PR 更新 REQ-BUILD 与本文件；P2-W4 把 §2 扩为 REQ ↔ P1 ↔ 接口 ↔ P3 测试四方矩阵。

## 7. 变更记录

- v0.1（2026-12-03，build-scripts）：初版；基于 REQ-BUILD（127 REQ）与 build.ts（1025 行）；完成 10 个 external build 文件的接口映射、127/127 REQ 覆盖核对、Go 机械翻译表（含 PlatformPackager 方法级 + dev 工具命令级）与缺陷影响分析。
- 待 P2 评审：Q-BUILD-01/02/03/04/09 决策后更新 §1/§2/§4 对应行；P3 完成后回填 TBD-BUILD-* 的实际测试名。

## 8. 附录 — 127 条 REQ 的逐条映射（机器可核对）

> 本表由 REQ-BUILD.md 的 REQ 标题自动核对生成（127 行 = 127 REQ，无重复/无遗漏）；接口列对应 §2 的接口组，P1 证据列指向 §1/§15 的 WP10 case，P3 测试 ID 供 P3 阶段回填。

| REQ ID | 接口（build.ts） | P1 证据（WP10） | P3 测试 ID |
|---|---|---|---|
| REQ-BUILD-ART-001 | WindowsPackager / ArtifactSpec | build.mjs | TBD-BUILD-ART-001a |
| REQ-BUILD-ART-002 | WindowsPackager / ArtifactSpec | build.mjs | TBD-BUILD-ART-002a |
| REQ-BUILD-ART-003 | WindowsPackager / ArtifactSpec | build.mjs | TBD-BUILD-ART-003a |
| REQ-BUILD-ART-004 | WindowsPackager / ArtifactSpec | build.mjs | TBD-BUILD-ART-004a |
| REQ-BUILD-ART-005 | MacosPackager / ArtifactSpec | build-macos.mjs | TBD-BUILD-ART-005a |
| REQ-BUILD-ART-006 | MacosPackager / ArtifactSpec | build-macos.mjs | TBD-BUILD-ART-006a |
| REQ-BUILD-ART-007 | MacosPackager / ArtifactSpec | build-macos.mjs | TBD-BUILD-ART-007a |
| REQ-BUILD-ART-008 | MacosPackager / ArtifactSpec | build-macos.mjs | TBD-BUILD-ART-008a |
| REQ-BUILD-ART-009 | MacosPackager / ArtifactSpec | build-macos.mjs | TBD-BUILD-ART-009a |
| REQ-BUILD-ART-010 | MacosPackager / ArtifactSpec | build-macos.mjs | TBD-BUILD-ART-010a |
| REQ-BUILD-ART-011 | MacosPackager / ArtifactSpec | build-macos.mjs | TBD-BUILD-ART-011a |
| REQ-BUILD-ART-012 | MacosPackager / ArtifactSpec | build-macos.mjs | TBD-BUILD-ART-012a |
| REQ-BUILD-ART-013 | WindowsInstallerSpec | P6 TBD-BUILD-CI-002 | TBD-BUILD-ART-013a |
| REQ-BUILD-ART-014 | LinuxPackager / LinuxLauncherSpec | P6 TBD-BUILD-CI-004 | TBD-BUILD-ART-014a |
| REQ-BUILD-ART-015 | ArtifactSpec / BuildArtifact | build.mjs + build-macos.mjs | TBD-BUILD-ART-015a |
| REQ-BUILD-ART-016 | ArtifactSpec / BuildArtifact | build.mjs + build-macos.mjs | TBD-BUILD-ART-016a |
| REQ-BUILD-BUN-001 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-001a |
| REQ-BUILD-BUN-002 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-002a |
| REQ-BUILD-BUN-003 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-003a |
| REQ-BUILD-BUN-004 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-004a |
| REQ-BUILD-BUN-005 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-005a |
| REQ-BUILD-BUN-006 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-006a |
| REQ-BUILD-BUN-007 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-007a |
| REQ-BUILD-BUN-008 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-008a |
| REQ-BUILD-BUN-009 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-009a |
| REQ-BUILD-BUN-010 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-010a |
| REQ-BUILD-BUN-011 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-011a |
| REQ-BUILD-BUN-012 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-012a |
| REQ-BUILD-BUN-013 | EntrySpec / BundleSpec / Bundler / BundledPackage | build.mjs + build-macos.mjs | TBD-BUILD-BUN-013a |
| REQ-BUILD-BUN-014 | BundleSpec.define / SceneExtractor | showcase-site-scenes.mjs | TBD-BUILD-BUN-014a |
| REQ-BUILD-AST-001 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-001a |
| REQ-BUILD-AST-002 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-002a |
| REQ-BUILD-AST-003 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-003a |
| REQ-BUILD-AST-004 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-004a |
| REQ-BUILD-AST-005 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-005a |
| REQ-BUILD-AST-006 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-006a |
| REQ-BUILD-AST-007 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-007a |
| REQ-BUILD-AST-008 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-008a |
| REQ-BUILD-AST-009 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-009a |
| REQ-BUILD-AST-010 | AssetRule / AssetCopier / BuildFileSystem | build.mjs + build-macos.mjs | TBD-BUILD-AST-010a |
| REQ-BUILD-AST-011 | AssetRule / AssetCopier / BuildFileSystem | build-macos.mjs + shell-uninstall | TBD-BUILD-AST-011a |
| REQ-BUILD-AST-012 | AssetRule / AssetCopier / BuildFileSystem | build.mjs | TBD-BUILD-AST-012a |
| REQ-BUILD-LIC-001 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-001a |
| REQ-BUILD-LIC-002 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-002a |
| REQ-BUILD-LIC-003 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-003a |
| REQ-BUILD-LIC-004 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-004a |
| REQ-BUILD-LIC-005 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-005a |
| REQ-BUILD-LIC-006 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-006a |
| REQ-BUILD-LIC-007 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-007a |
| REQ-BUILD-LIC-008 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-008a |
| REQ-BUILD-LIC-009 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-009a |
| REQ-BUILD-LIC-010 | LicenseSource / LicenseCollector / LicenseTextResolver | build.mjs + build-macos.mjs | TBD-BUILD-LIC-010a |
| REQ-BUILD-VER-001 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | 新增（P3/P4） | TBD-BUILD-VER-001a |
| REQ-BUILD-VER-002 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | 新增（P3/P4） | TBD-BUILD-VER-002a |
| REQ-BUILD-VER-003 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | 新增（P3/P4） | TBD-BUILD-VER-003a |
| REQ-BUILD-VER-004 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | build-macos.mjs | TBD-BUILD-VER-004a |
| REQ-BUILD-VER-005 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | build-macos.mjs | TBD-BUILD-VER-005a |
| REQ-BUILD-VER-006 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | P4/P5（launcher 集成） | TBD-BUILD-VER-006a |
| REQ-BUILD-VER-007 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | build-macos.mjs（旧行为证据） | TBD-BUILD-VER-007a |
| REQ-BUILD-VER-008 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | 新增（P4/P6 CI-009） | TBD-BUILD-VER-008a |
| REQ-BUILD-VER-009 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | build-macos.mjs 改造 | TBD-BUILD-VER-009a |
| REQ-BUILD-RT-001 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | build-macos.mjs | TBD-BUILD-RT-001a |
| REQ-BUILD-RT-002 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | build.mjs + build-macos.mjs | TBD-BUILD-RT-002a |
| REQ-BUILD-RT-003 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | build-macos.mjs | TBD-BUILD-RT-003a |
| REQ-BUILD-RT-004 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | build-macos.mjs | TBD-BUILD-RT-004a |
| REQ-BUILD-RT-005 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | build-macos.mjs | TBD-BUILD-RT-005a |
| REQ-BUILD-RT-006 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | build.mjs + build-macos.mjs | TBD-BUILD-RT-006a |
| REQ-BUILD-RT-007 | SigningService | build-macos.mjs | TBD-BUILD-RT-007a |
| REQ-BUILD-RT-008 | SigningService | 补充（P6） | TBD-BUILD-RT-008a |
| REQ-BUILD-RT-009 | SigningService | build-macos.mjs | TBD-BUILD-RT-009a |
| REQ-BUILD-RT-010 | ToolchainProbe / BuildManifestInputs | P6 CI（插件构建） | TBD-BUILD-RT-010a |
| REQ-BUILD-RT-011 | NodeRuntimeResolver | P6 CI-004 | TBD-BUILD-RT-011a |
| REQ-BUILD-RT-012 | BuildManifestInputs | 新增（P4 manifest） | TBD-BUILD-RT-012a |
| REQ-BUILD-IN-001 | WindowsInstallerSpec / InstallerAction / FirewallRule | P3 schema + P6 CI-002 | TBD-BUILD-IN-001a |
| REQ-BUILD-IN-002 | WindowsInstallerSpec / InstallerAction / FirewallRule | P3 schema + P6 CI-002 | TBD-BUILD-IN-002a |
| REQ-BUILD-IN-003 | WindowsInstallerSpec / InstallerAction / FirewallRule | P3 schema + P6 CI-002 | TBD-BUILD-IN-003a |
| REQ-BUILD-IN-004 | WindowsInstallerSpec / InstallerAction / FirewallRule | P3 schema + P6 CI-002 | TBD-BUILD-IN-004a |
| REQ-BUILD-IN-005 | WindowsInstallerSpec / InstallerAction / FirewallRule | P3 schema + P6 CI-002 | TBD-BUILD-IN-005a |
| REQ-BUILD-IN-006 | WindowsInstallerSpec / InstallerAction / FirewallRule | P3 schema + P6 CI-002 | TBD-BUILD-IN-006a |
| REQ-BUILD-IN-007 | WindowsInstallerSpec / InstallerAction / FirewallRule | P3 schema + P6 CI-002 | TBD-BUILD-IN-007a |
| REQ-BUILD-IN-008 | WindowsInstallerSpec / InstallerAction / FirewallRule | P3 schema + P6 CI-002 | TBD-BUILD-IN-008a |
| REQ-BUILD-IN-009 | MacosLauncherSpec | build-macos.mjs + shell-launcher | TBD-BUILD-IN-009a |
| REQ-BUILD-IN-010 | MacosLauncherSpec | shell-uninstall | TBD-BUILD-IN-010a |
| REQ-BUILD-IN-011 | MacosUninstallerSpec | shell-uninstall | TBD-BUILD-IN-011a |
| REQ-BUILD-IN-012 | MacosUninstallerSpec | shell-uninstall | TBD-BUILD-IN-012a |
| REQ-BUILD-IN-013 | MacosUninstallerSpec / WindowsInstallerSpec | shell-uninstall + Inno 审核 | TBD-BUILD-IN-013a |
| REQ-BUILD-IN-014 | MacosUninstallerSpec / WindowsInstallerSpec | shell-uninstall + Inno 审核 | TBD-BUILD-IN-014a |
| REQ-BUILD-PIPE-001 | BuildCLI / BuildFlags / BuildRequest / ResolvedPaths | 两 case 参数矩阵 | TBD-BUILD-PIPE-001a |
| REQ-BUILD-PIPE-002 | BuildCLI / BuildFlags / BuildRequest / ResolvedPaths | build.mjs（旧崩溃证据） | TBD-BUILD-PIPE-002a |
| REQ-BUILD-PIPE-003 | BuildCLI / BuildFlags / BuildRequest / ResolvedPaths | 两 case 默认参数 | TBD-BUILD-PIPE-003a |
| REQ-BUILD-PIPE-004 | BuildCLI / BuildFlags / BuildRequest / ResolvedPaths | build.mjs | TBD-BUILD-PIPE-004a |
| REQ-BUILD-PIPE-005 | BuildLogger / StepReport / BuildResult / BuildError | build-macos.mjs | TBD-BUILD-PIPE-005a |
| REQ-BUILD-PIPE-006 | BuildLogger / StepReport / BuildResult / BuildError | build-macos.mjs | TBD-BUILD-PIPE-006a |
| REQ-BUILD-PIPE-007 | BuildLogger / StepReport / BuildResult / BuildError | 两 case | TBD-BUILD-PIPE-007a |
| REQ-BUILD-PIPE-008 | BuildLogger / StepReport / BuildResult / BuildError | 两 case 失败断言 | TBD-BUILD-PIPE-008a |
| REQ-BUILD-PIPE-009 | BuildLogger / StepReport / BuildResult / BuildError | 两 case | TBD-BUILD-PIPE-009a |
| REQ-BUILD-PIPE-010 | BuildContext / BuildFileSystem | C-04 结构检查 | TBD-BUILD-PIPE-010a |
| REQ-BUILD-PIPE-011 | BuildManifest | 新增（P4） | TBD-BUILD-PIPE-011a |
| REQ-BUILD-PIPE-012 | BuildManifest / BuildArtifact | P6 CI-009 | TBD-BUILD-PIPE-012a |
| REQ-BUILD-PIPE-013 | PiperRuntimeResolver | shell-build-piper | TBD-BUILD-PIPE-013a |
| REQ-BUILD-PIPE-014 | PiperRuntimeBuilder | shell-build-piper | TBD-BUILD-PIPE-014a |
| REQ-BUILD-PIPE-015 | PlatformPackager.supports | P6 CI | TBD-BUILD-PIPE-015a |
| REQ-BUILD-DEV-001 | PreviewServer / PREVIEW_MIME_TYPES | serve.mjs | TBD-BUILD-DEV-001a |
| REQ-BUILD-DEV-002 | PreviewServer / PREVIEW_MIME_TYPES | serve.mjs | TBD-BUILD-DEV-002a |
| REQ-BUILD-DEV-003 | ShowcaseRunner / Bundler | showcase-site-scenes.mjs | TBD-BUILD-DEV-003a |
| REQ-BUILD-DEV-004 | SceneExtractor / Bundler | showcase-site-scenes.mjs | TBD-BUILD-DEV-004a |
| REQ-BUILD-DEV-005 | ScreenshotRequest / CdpScreenshotter | site-shot.mjs | TBD-BUILD-DEV-005a |
| REQ-BUILD-DEV-006 | CdpScreenshotter | site-shot.mjs | TBD-BUILD-DEV-006a |
| REQ-BUILD-DEV-007 | ReleaseStatsReporter / STATS_COLUMN_WIDTHS | stats.mjs | TBD-BUILD-DEV-007a |
| REQ-BUILD-DEV-008 | ReleaseStatsReporter / STATS_COLUMN_WIDTHS | stats.mjs | TBD-BUILD-DEV-008a |
| REQ-BUILD-DEV-009 | ExitCode | 五工具退出码 | TBD-BUILD-DEV-009a |
| REQ-BUILD-DEV-010 | DevToolRequest | 五工具退出码 | TBD-BUILD-DEV-010a |
| REQ-BUILD-CI-001 | CiMatrix / defaultCiMatrix | P6 CI（TBD-BUILD-CI-001） | TBD-BUILD-CI-001a |
| REQ-BUILD-CI-002 | CiCell / ToolchainRequirement | P6 CI（TBD-BUILD-CI-002） | TBD-BUILD-CI-002a |
| REQ-BUILD-CI-003 | CiCell / ToolchainRequirement | P6 CI（TBD-BUILD-CI-003） | TBD-BUILD-CI-003a |
| REQ-BUILD-CI-004 | CiCell / ToolchainRequirement | P6 CI（TBD-BUILD-CI-004） | TBD-BUILD-CI-004a |
| REQ-BUILD-CI-005 | CiCell (artifacts) | P6 CI（TBD-BUILD-CI-005） | TBD-BUILD-CI-005a |
| REQ-BUILD-CI-006 | CiCell.tests | P6 CI（TBD-BUILD-CI-006） | TBD-BUILD-CI-006a |
| REQ-BUILD-CI-007 | ToolchainRequirement | P6 CI（TBD-BUILD-CI-007） | TBD-BUILD-CI-007a |
| REQ-BUILD-CI-008 | CiCell.signing / SigningService | P6 CI（TBD-BUILD-CI-008） | TBD-BUILD-CI-008a |
| REQ-BUILD-CI-009 | BuildManifest / defaultCiMatrix | P6 CI（TBD-BUILD-CI-009） | TBD-BUILD-CI-009a |
| REQ-BUILD-CI-010 | BuildResult (logs) | P6 CI（TBD-BUILD-CI-010） | TBD-BUILD-CI-010a |
| REQ-BUILD-SEC-001 | CiMatrix | P6 CI 网络策略 | TBD-BUILD-SEC-001a |
| REQ-BUILD-SEC-002 | BuildManifest.inputs | P6 CI-009 / P5 | TBD-BUILD-SEC-002a |
| REQ-BUILD-SEC-003 | WindowsInstallerSpec / FirewallRule | P6 CI-002 | TBD-BUILD-SEC-003a |
| REQ-BUILD-SEC-004 | PiperRuntimeBuilder | shell-build-piper（缺陷证据） | TBD-BUILD-SEC-004a |
| REQ-BUILD-SEC-005 | BuildLogger / BuildManifest | P6 CI 日志扫描 | TBD-BUILD-SEC-005a |

覆盖统计：ART 16 / BUN 14 / AST 12 / LIC 10 / VER 9 / RT 12 / IN 14 / PIPE 15 / DEV 10 / CI 10 / SEC 5；合计 127 条。

## 9. 门禁补全记录（task-62，2026-12-03）

> 本任务只改 docs/refactor/05-interfaces/build.ts 与本文；未改任何接口签名/类型结构（只补注解与文档），映射关系（§1–§8）保持有效。

### 9.1 前后对比（interface-gate --report-only --only=C4,C5）

| 检查项 | 指标 | 补全前 | 补全后 |
|---|---|---|---|
| C4 @req coverage（build.ts） | covered / total | 112/127（88.2%） | **127/127（100%）** |
| C4 @req coverage（build.ts） | missing | 15 | **0** |
| C4 token warnings（build.ts） | non-REQ / category-only | 存在（C-01、REQ-BUILD-AST、REQ-BUILD-BUN、category-only ×2） | **0**（build.ts 无任何 non-REQ/category-only 警告；全量计数随其它接口文件并行编辑变化，不属本任务指标） |
| C5 purity（build.ts） | purity-missing / methods | 42 / 57 | **0 / 57** |
| C5 units/coords（build.ts） | units-missing / coords-missing | 0 / 0（按 §5.1 豁免） | 0 / 0（豁免不变） |
| tsc --noEmit --strict（build.ts） | 编译 | PASS | **PASS** |

### 9.2 @req 补全明细（15 个缺失 REQ → 声明）

| 缺失 REQ | 补到的声明（build.ts） | 注解形式 |
|---|---|---|
| REQ-BUILD-BUN-011 | EntrySpec | @req REQ-BUILD-BUN-002/005/011 |
| REQ-BUILD-VER-006、VER-009 | VersionSource | @req REQ-BUILD-VER-001/002/006/007/009 |
| REQ-BUILD-RT-009 | PiperRuntimeResolver | @req REQ-BUILD-RT-003/005/009 |
| REQ-BUILD-PIPE-009 | BuildLogger（interface 文档） | @req REQ-BUILD-PIPE-009 |
| REQ-BUILD-PIPE-013..015 | BuildCLI | @req REQ-BUILD-PIPE-001/013..015 |
| REQ-BUILD-DEV-009、DEV-010 | DevToolRequest | @req REQ-BUILD-DEV-003/004/009/010 |
| REQ-BUILD-CI-010 | CiCell | @req REQ-BUILD-CI-001..010 |
| REQ-BUILD-SEC-001 | BuildRequest | @req REQ-BUILD-PIPE-001..004 + @req REQ-BUILD-SEC-001 |
| REQ-BUILD-SEC-002、SEC-005 | BuildManifest | @req REQ-BUILD-PIPE-011 + @req REQ-BUILD-SEC-002/005 |
| REQ-BUILD-SEC-003 | WindowsInstallerSpec | @req REQ-BUILD-IN-001..008 + @req REQ-BUILD-SEC-003 |

### 9.3 @req token 警告清理（build.ts → 0）

| 原 token | 问题 | 修复 |
|---|---|---|
| @req C-01（PlatformPackager） | non-REQ token（C-01 是跨域约定，不是 REQ） | 改为普通说明文字“单源构建器约定 C-01（见 REQ-BUILD §0.4）”，不再计为 REQ token；C4 覆盖率不受影响（PlatformPackager 已由 ART/PIPE 等覆盖） |
| @req REQ-BUILD-AST（PlatformPackager.assetRules） | category-only token | @req REQ-BUILD-AST-001..012 |
| @req REQ-BUILD-BUN（PlatformPackager.bundleSpecs） | category-only token | @req REQ-BUILD-BUN-001..014 |
| @req REQ-BUILD-ART/BUN/LIC（BuildConstants） | category-only token part | 拆为 REQ-BUILD-ART-001..016、REQ-BUILD-BUN-001..014、REQ-BUILD-LIC-001..010 |
| @req REQ-BUILD-BUN/LIC/ART（defaultBuildConstants） | category-only token part | 同上（顺序 BUN/LIC/ART） |

### 9.4 C5 @pure/@stateful 补全明细（42 个方法，build.ts 57/57 全覆盖）

| 接口 | 方法数 | 标签 | 方法 |
|---|---:|---|---|
| BuildLogger | 4 | @stateful | stage / note / warn / error（写 stdout/stderr 与 warnings 集合） |
| Bundler | 1 | @stateful | bundle（外部打包进程） |
| BuildFileSystem | 7 | @stateful | writeText / writeBytes / copyDirectory / copyFile / makeDirectory / remove / chmod |
| AssetCopier | 1 | @stateful | copy（复制文件系统） |
| LicenseCollector | 2 | @stateful | collect（读包目录）/ write（写 notices） |
| TemplateRenderer | 1 | @stateful | renderFile（写目标文件） |
| ToolRunner | 2 | @stateful | run / tryRun（外部命令） |
| PiperRuntimeResolver | 1 | @stateful | resolve（可能触发一次源码构建） |
| PiperRuntimeBuilder | 1 | @stateful | build（下载/编译） |
| SigningService | 1 | @stateful | signApp（codesign） |
| PlatformPackager | 5 | @stateful | writeMetadata / writeLicenses / sign / package / verify |
| BuildPipeline / BuildCLI | 2 | @stateful | run / main |
| PreviewServer | 1 | @stateful | listen |
| ShowcaseRunner / SceneExtractor | 2 | @stateful | run（spawn 子进程） |
| CdpScreenshotter | 1 | @stateful | capture（浏览器/文件） |
| ReleaseStatsReporter | 1 | @stateful | fetch（网络） |
| LicenseNotices | 1 | @pure | render（纯文本渲染） |
| VersionSource | 1 | @pure | read（只读来源） |
| ToolchainProbe | 2 | @pure | fileType / otoolRpathDependencies（只读探测） |
| NodeRuntimeResolver | 1 | @pure | resolve（只读校验） |
| PiperValidator | 1 | @pure | validate（只读校验） |
| PlatformPackager | 3 | @pure | artifactRoot / assetRules / bundleSpecs（纯计算） |

小计：**@stateful 33 + @pure 9 = 42 个新增**；另有 15 个方法在补全前已有标签（合计 57/57）。

### 9.5 复跑与验证命令

     cd src
     # build.ts 在 C4/C5 的目标指标：期望 "build.ts [BUILD] 100% (127/127)" 与 "purity-missing 0 units-missing 0 coords-missing 0"
     node scripts/interface-gate.mjs --report-only --only=C4,C5 --json
     node scripts/interface-gate.mjs --report-only --only=C4 --verbose | grep 'build.ts'
     node scripts/interface-gate.mjs --report-only --only=C5 --verbose | grep 'build.ts'

     # 类型检查（与 interface-gate C1 同参数）
     cd .. && ./src/node_modules/.bin/tsc --noEmit --strict --skipLibCheck --target es2022 --module esnext --moduleResolution bundler docs/refactor/05-interfaces/build.ts

实测结果（2026-12-03）：
- C4 build.ts：build.ts [BUILD] 100% (127/127)；token warnings 中不再出现 build.ts（build.ts 警告数 0；全量计数受其它接口文件并行编辑影响，不属本任务指标）。
- C5 build.ts：build.ts: methods 57 purity-missing 0 units-missing 0 coords-missing 0 ... [exempt units/coords]。
- tsc：TSC_OK（exit 0）。

### 9.6 全量门禁现状与边界（未改动其它文件）

- C4 全量仍 **FAIL**（failing=3，剩余为 launcher/map-data/protocol/server 等其它接口文件）；C5 全量仍 FAIL（purityMissing=57, unitsMissing=48, coordsMissing=12，均在 build.ts 之外）；C2/C3 状态不变。
- 本任务写作用域仅 build.ts 与本文；**未改** server/protocol/plugin/generator 等接口文件，也未改任何产品源码/测试。全量 gate 的其余缺口由对应 interface owner 处理（INTERFACE-INDEX §7 IF-IDX-03/12 等）。
- P3/P4 接口一致性：build.ts 的 @go 名称/方法集与 §4 翻译表不变；C5 仅补语义标签，不影响机械翻译。

### 9.7 变更记录

- v0.2（2026-12-03，build-scripts，task-62）：补 15 个缺失 REQ 的 @req（C4 build.ts 112→127）；补 42 个方法 @pure/@stateful（C5 build.ts 0 missing）；清理 build.ts 全部 @req token 警告；更新头部统计（1027 行/102 导出/122 处 @req）；tsc --strict 通过。

