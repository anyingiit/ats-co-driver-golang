# TRACEABILITY-BUILD — REQ-BUILD 127 条 ↔ 源码 ↔ P1-WP10 测试 ↔ 接口 ↔ P3 映射

| 项目 | 值 |
|---|---|
| 状态 | v0.2（2026-12-03，build-scripts agent）：P0-004 Go 产物回写同步（ADR-013/015；REQ-BUILD §0.5/附录 C）；127 行矩阵保持完整，受影响行以（Go 修订：§12）标记 |
| 对应需求 | `docs/refactor/04-requirements/REQ-BUILD.md`（**127 条**：ART 16 / BUN 14 / AST 12 / LIC 10 / VER 9 / RT 12 / IN 14 / PIPE 15 / DEV 10 / CI 10 / SEC 5） |
| P1 证据源 | P1-WP10 `build/tests/`（runner + 9 cases + 3 fixtures；**549 断言**；7 个 .mjs 行覆盖 551/551=100%、函数 74/74；3 个 shell 近似 100%/98.6%）；报告 `reports/wp-10-build.md`；门禁 `src/scripts/phase1-gate.sh` step4（complete 模式 PASS 38s，见 `reports/p1-gate-validation.md`） |
| 接口锚点 | `docs/refactor/05-interfaces/build.ts`（1027 行 / 101 exports / 115 处 @req）；逐条权威映射见 `INTERFACE-MAP-BUILD.md` §2/§8（本表“接口锚点”列与其 §8 附录一致） |
| P3 计划 | TBD-BUILD-<DOM>-<NNN>（127 个，与 REQ 1:1；命名规则见 §7）；P3 起回填实际 Go 测试名，行数不变 |
| 门禁联动 | interface-gate **C6** 要求每个 `REQ-<DOMAIN>.md` 有 `TRACEABILITY-<DOMAIN>.md`（本文件补齐 BUILD 缺项）；P2-W4 汇总进全局 TRACEABILITY.md |
| 关联 | REQ-BUILD.md（行为权威；v0.2 Go 产物回写）、05-interfaces/build.ts、INTERFACE-MAP-BUILD.md、06-go-design/build-system.md（DIFF-GO-01..18）、06-go-design/cli-lifecycle.md、ADR-013/ADR-015、reports/p5-build-regression-plan.md v0.2、reports/wp-10-build.md、reports/p1-gate-validation.md、TRACEABILITY-NFR.md（构建性能/尺寸归 NFR，见 §8.4） |

## 0. 口径与可机器解析规则

| 列 | 含义 |
|---|---|
| REQ ID | `REQ-BUILD-<DOMAIN>-<NNN>`，与 REQ-BUILD.md 的 `- **REQ-BUILD-…**` 标题逐字一致（127 canonical ID） |
| 摘要 | REQ 标题（外部可观察行为摘要；完整正文见 REQ-BUILD.md） |
| 源码锚点 | REQ-BUILD「依据」中的原实现文件:行号（REQ-BUILD 头部路径缩写已展开为完整路径；跨域/P4/P6 项标 `—` 并注明原因） |
| P1-WP10 证据 | WP10 case（`build/tests/cases/*.mjs`）与代表性断言；无 P1 直接证据的项明确标注 P4/P6/旧行为原因 |
| 接口锚点 | build.ts 承载该行为的接口/类型/常量；与 INTERFACE-MAP-BUILD.md §8 一一对应 |
| P3 TBD | P3 clean-room Go 测试计划 ID（1:1，127 个）；P3 实施后替换为实际测试名 |
| 状态/缺口 | ✅ = P1 直接证据；P4 新增/修正；P6 CI = 待 P6 矩阵执行 |
| Go 修订标记 | 状态列含（Go 修订：§12）的行：行为以 REQ-BUILD §0.5/§12 与 ADR-013/015 为准（单二进制/embed/无 Node/插件 B2/防火墙与快捷方式指向 ats-co-driver.exe/Go notices 基线/VERSION+ldflags）；P1-WP10 证据与源码锚点仅作 legacy 对照，不是 Go 成品断言 |

**机器可解析约定**：§3 每个子表的行以 `| REQ-BUILD-<DOM>-<NNN> |` 开头；全文件此类行恰好 **127**，ID 唯一，且与 REQ-BUILD.md 的 ID 集合相等（校验命令见 §9）。

## 1. P1 证据源清单（WP10）

| # | 证据 | 内容/规模 |
|---|---|---|
| 1 | `build/tests/run-build-tests.mjs` | runner：case 列表、--filter/--coverage、汇总与退出码 |
| 2 | `cases/build.mjs` | 132 断言；映射 36 条 REQ（ART-001..004；AST-001..010；BUN-001..012；LIC-001,004..007；PIPE-005..006,008；RT-002,006） |
| 3 | `cases/build-macos.mjs` | 156 断言；映射 51 条 REQ（ART-005..012；AST-001..011；BUN-001..012；LIC-001,003..008；PIPE-003,005..006,008；RT-001..007,009；VER-004） |
| 4 | `cases/serve.mjs` | 34 断言；映射 1 条 REQ（DEV-001） |
| 5 | `cases/stats.mjs` | 20 断言；映射 1 条 REQ（DEV-007） |
| 6 | `cases/showcase-site-scenes.mjs` | 42 断言；映射 3 条 REQ（BUN-014；DEV-003..004） |
| 7 | `cases/site-shot.mjs` | 37 断言；映射 1 条 REQ（DEV-005） |
| 8 | `cases/shell-launcher.mjs` | 20 断言；映射 3 条 REQ（ART-008；IN-009..010） |
| 9 | `cases/shell-uninstall.mjs` | 51 断言；映射 3 条 REQ（IN-011..012,014） |
| 10 | `cases/shell-build-piper.mjs` | 57 断言；映射 3 条 REQ（RT-003..005） |
| 11 | `build/tests/fixtures/` | fake-esbuild / fake-edge(CDP) / fake-fetch-preload：外部边界 mock，无真实网络/浏览器/编译 |
| 12 | V8 coverage + shell trace | 7 个 .mjs：行 551/551=100%、函数 74/74；launcher 16/16、build-piper 78/78、uninstall 69/70（近似口径见 wp-10 报告 §2.2） |
| 13 | `docs/refactor/reports/wp-10-build.md` | 逐文件行为清单、DEF-D1..D10、未覆盖原因（真实打包/工具链未执行） |
| 14 | `docs/refactor/reports/p1-gate-validation.md` | phase1-gate complete step4 = 9/9 cases / 549 assertions PASS 38s；build 域独立全绿（整体 gate 的 2 个失败项均不属本域） |

## 2. 统计总览

| 域 | 名称 | REQ 数 | P1 直接证据 | P4 新增/修正 | P6 CI | 接口锚点组 | P3 TBD |
|---|---|---:|---:|---:|---:|---:|---:|
| ART | 产物矩阵与文件清单 | 16 | 14 | 0 | 2 | 5 | 16 |
| BUN | TypeScript 入口打包（esbuild） | 14 | 13 | 1 | 0 | 2 | 14 |
| AST | 资源与载荷复制 | 12 | 12 | 0 | 0 | 1 | 12 |
| LIC | 许可证与 THIRD-PARTY-NOTICES | 10 | 7 | 1 | 1 | 1 | 10 |
| VER | 版本号单源 | 9 | 1 | 4 | 2 | 1 | 9 |
| RT | 运行时载荷（Node/Piper/插件/签名） | 12 | 8 | 0 | 4 | 5 | 12 |
| IN | 安装与卸载行为 | 14 | 5 | 0 | 7 | 4 | 14 |
| PIPE | 流程 / CLI / 日志 / 可复现性 | 15 | 7 | 0 | 4 | 8 | 15 |
| DEV | 开发工具 | 10 | 6 | 2 | 0 | 8 | 10 |
| CI | 三平台 CI（P6） | 10 | 0 | 0 | 10 | 8 | 10 |
| SEC | 安全 | 5 | 0 | 0 | 5 | 5 | 5 |
| **合计** | — | **127** | **73** | **8** | **35** | **47** | **127** |

关键数字：REQ 总数 **127**；§3 逐条 **127 行**（0 悬空/0 重复/0 占位符）；P1-WP10 **9 cases / 549 断言**；源码锚点覆盖 **17** 个原实现文件；接口锚点 **47** 组。
证据分布：P1 直接证据 **73** 条（其中 **66** 条可归属到 §4 的单个/多个 case，**7** 条来自跨 case 的通用断言：ART-015..016；AST-012；DEV-009；PIPE-001,004,007）；无 P1 断言 **54** 条 = P4 新增/修正 8 + P6 CI 35 + P3/P5 11（逐条原因见 §8.3）。

> P0-004 同步说明：P1 证据/源码锚点列描述的是 P1 原实现（legacy）；Go 成品（ADR-013/015）的期望产物/许可/版本/安装行为以 REQ-BUILD §0.5/§4/§5 与 §12 为准。受影响行已加（Go 修订：§12）标记，P3 TBD 编号与 127 行结构不变。

## 3. REQ-BUILD → 源码 → P1-WP10 → 接口 → P3 矩阵（127 条，按域）

### 3.1 REQ-BUILD-ART — 产物矩阵与文件清单（16 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-ART-001 | Windows 便携目录（W1）顶层对象 | build/build.mjs:1-17,85-101,128 | cases/build.mjs case「happy path」顶层布局 +「build.mjs wipes the previous output directory」 | WindowsPackager / ArtifactSpec | TBD-BUILD-ART-001a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-ART-002 | Windows `app/` 载荷布局（共享布局，见附录 A.1） | build/build.mjs:56-61,74-88；build/build-macos.mjs:162-166 | cases/build.mjs case 各 fileEquals 断言 | WindowsPackager / ArtifactSpec | TBD-BUILD-ART-002a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-ART-003 | Windows `node/` 运行时布局 | build/build.mjs:85-87 | cases/build.mjs「portable Node.js binary copied / license copied」 | WindowsPackager / ArtifactSpec | TBD-BUILD-ART-003a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-ART-004 | Windows 启动脚本 `ATS Co-Driver.cmd` 契约 | build/build.mjs:90-98 | cases/build.mjs「ATS Co-Driver.cmd content」逐字节断言 | WindowsPackager / ArtifactSpec | TBD-BUILD-ART-004a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-ART-005 | macOS `.app` bundle 顶层布局（M1，附录 A.2） | build/build-macos.mjs:55-63,359-386,226-231 | cases/build-macos.mjs「Finder start script is the launcher.sh template / is executable / PkgInfo / icon.icns / licence copied」 | MacosPackager / ArtifactSpec | TBD-BUILD-ART-005a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-ART-006 | macOS `.app` 的 `app/` 与 `node/` 布局 | build/build-macos.mjs:183-235 | cases/build-macos.mjs 各 fileEquals 断言 | MacosPackager / ArtifactSpec | TBD-BUILD-ART-006a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-ART-007 | macOS Info.plist 内容契约 | build/macos/Info.plist:1-36；build/build-macos.mjs:381,390 | cases/build-macos.mjs「Info.plist version placeholders are substituted / contains the launcher version in all version fields / passes plutil -lint」 | MacosPackager / ArtifactSpec | TBD-BUILD-ART-007a | P1 ✅ |
| REQ-BUILD-ART-008 | macOS `Contents/PkgInfo` 与启动脚本 | build/macos/launcher.sh:1-28；build/build-macos.mjs:382-385 | cases/build-macos.mjs「Finder start script is the launcher.sh template」、shell-launcher cases | MacosPackager / ArtifactSpec | TBD-BUILD-ART-008a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-ART-009 | macOS 图标生成 | build/build-macos.mjs:237-257 | cases/build-macos.mjs「sips is called once per iconset entry / iconset file names / pixel sizes / iconutil writes Resources/icon.icns」+「without the icon still builds」 | MacosPackager / ArtifactSpec | TBD-BUILD-ART-009a | P1 ✅ |
| REQ-BUILD-ART-010 | macOS `.zip` 产物（M2） | build/build-macos.mjs:315-333 | cases/build-macos.mjs「versioned .zip written / ditto zip options / ditto zips a versioned staging directory / ditto writes the versioned zip」+「falls back to a plain co… | MacosPackager / ArtifactSpec | TBD-BUILD-ART-010a | P1 ✅ |
| REQ-BUILD-ART-011 | macOS 附带文本产物 | build/build-macos.mjs:398-405,419 | cases/build-macos.mjs「README version placeholders are substituted / README names the versioned zip / uninstaller template copied / Spotlight marker written」 | MacosPackager / ArtifactSpec | TBD-BUILD-ART-011a | P1 ✅ |
| REQ-BUILD-ART-012 | macOS 未打包 `.app` 的保留策略 | build/build-macos.mjs:410-418 | cases/build-macos.mjs「unpacked .app removed by default / kept the unpacked app (--keep-app)」 | MacosPackager / ArtifactSpec | TBD-BUILD-ART-012a | P1 ✅ |
| REQ-BUILD-ART-013 | Windows 安装器产物（W2） | build/installer.iss:1-45 | 无 P1 直接证据（P6 CI 门禁） | WindowsInstallerSpec | TBD-BUILD-ART-013a | P6 CI（Go 修订：§12）|
| REQ-BUILD-ART-014 | Linux 便携产物（L1，P6 定义） | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P6 CI 门禁） | LinuxPackager / LinuxLauncherSpec | TBD-BUILD-ART-014a | P6 CI（Go 修订：§12）|
| REQ-BUILD-ART-015 | 产物命名与路径总规则 | build/build.mjs:29；build/build-macos.mjs:317-320；build/installer.iss:32 | cases/build.mjs/cases/build-macos.mjs 命名断言 | ArtifactSpec / BuildArtifact | TBD-BUILD-ART-015a | P1 ✅ |
| REQ-BUILD-ART-016 | 输出根与产物清理语义 | build/build.mjs:36-37；build/build-macos.mjs:367-372 | cases/build.mjs「build.mjs wipes the previous output directory」 | ArtifactSpec / BuildArtifact | TBD-BUILD-ART-016a | P1 ✅ |

### 3.2 REQ-BUILD-BUN — TypeScript 入口打包（esbuild）（14 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-BUN-001 | 打包引擎与目标 | build/build.mjs:32-33,41-53；build/build-macos.mjs:149-160,167-179 | cases/build.mjs「esbuild bundle=true / platform=node / format=esm / target=node24」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-001a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-002 | 四个入口与产物位置 | build/build.mjs:56-71；build/build-macos.mjs:161-179 | cases/build.mjs「build.mjs calls esbuild once per entry point / esbuild entry order / esbuild output layout」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-002a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-003 | 公共编译选项 | build/build.mjs:41-53；build/build-macos.mjs:150-158 | cases/build.mjs「esbuild logLevel=warning / minify=false / sourcemap=false / metafile=true / legalComments=none」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-003a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-004 | workspace 别名 | build/build.mjs:40,43；build/build-macos.mjs:148,152 | cases/build.mjs/cases/build-macos.mjs「esbuild aliases the workspace libraries」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-004a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-005 | nodePaths 解析顺序 | build/build.mjs:54-61；build/build-macos.mjs:149 | cases/build.mjs「launcher/server/parser/generator nodePaths: …」（4 条顺序断言） | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-005a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-006 | external 列表 | build/build.mjs:45；build/build-macos.mjs:154 | cases/build.mjs「esbuild keeps native modules external」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-006a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-007 | ESM banner | build/build.mjs:46-47；build/build-macos.mjs:155-156 | cases/build.mjs「esbuild banner defines require for CJS packages」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-007a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-008 | metafile 与打包包集合 | build/build.mjs:62-71；build/build-macos.mjs:170-180 | cases/build.mjs「4 bundled packages」+ 许可包排序断言 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-008a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-009 | 构建顺序与快速失败 | build/build.mjs:63-71；build/build-macos.mjs:171-179 | cases/build.mjs「build.mjs fails when esbuild rejects a bundle」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-009a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-010 | DEPS 根与 esbuild 缺失错误 | build/build.mjs:32-33；build/build-macos.mjs:364 | cases/build.mjs「fails without esbuild in <deps>」、build-macos「without esbuild in <deps>」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-010a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-011 | 入口源文件缺失 | build/build.mjs:63-64；build/build-macos.mjs:167-169 | cases/build-macos.mjs「without the launcher entry point」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-011a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-012 | bundle 大小日志 | build/build.mjs:70；build/build-macos.mjs:178 | cases/build.mjs「build.mjs reports the launcher/server/parser/generator bundle size」 | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-012a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-BUN-013 | bundler 可替换接口 | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P4 新增；P3 验证） | EntrySpec / BundleSpec / Bundler / BundledPackage | TBD-BUILD-BUN-013a | P4/P6（Go 修订：§12）|
| REQ-BUILD-BUN-014 | 开发工具 bundle 的 define 规则 | build/site-scenes.mjs:16-20；build/showcase.mjs:12-19 | cases/showcase-site-scenes.mjs「import.meta.dirname points at build/site-scenes」 | BundleSpec.define / SceneExtractor | TBD-BUILD-BUN-014a | P1 ✅（Go 修订：§12）|

### 3.3 REQ-BUILD-AST — 资源与载荷复制（12 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-AST-001 | web 静态资产复制 | build/build.mjs:75；build/build-macos.mjs:184-186 | cases/build.mjs「web assets copied / web demo.js is copied / web subdirectories copied」 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-001a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-002 | generator 资源复制 | build/build.mjs:77；build/build-macos.mjs:188-190 | cases/build.mjs「generator resources copied / generator resources subdirectories copied」 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-002a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-003 | MapLibre 运行时复制 | build/build.mjs:78-79；build/build-macos.mjs:192-197 | cases/build.mjs「maplibre js/css copied from deps」+「fails without the MapLibre dist files」 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-003a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-004 | native addon 复制 | build/build.mjs:80-81；build/build-macos.mjs:199-204 | cases/build.mjs「cityhash/gdeflate native addon copied / fails without the native addons」 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-004a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-005 | 游戏插件复制 | build/build.mjs:83；build/build-macos.mjs:206-217 | cases/build.mjs「game plugin copied」、build-macos「game plugin copied」 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-005a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-006 | Piper 运行时复制与排除 | build/build.mjs:84；build/build-macos.mjs:219-223 | cases/build.mjs「Piper runtime copied / license copied / Arabic tashkeel model is filtered out / pkgconfig is filtered out」 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-006a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-007 | Node 运行时复制与权限 | build/build.mjs:85-87；build/build-macos.mjs:226-231 | cases/build.mjs「portable Node.js binary copied / license copied」、build-macos「portable Node.js binary copied / is executable」 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-007a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-008 | 平台图标资产 | build/build.mjs:88；build/build-macos.mjs:237-257 | cases/build.mjs「installer icon copied」、build-macos 图标断言 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-008a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-009 | GPL 许可证复制 | build/build.mjs:101；build/build-macos.mjs:260 | cases/build.mjs「licence copied to the output root」、build-macos「licence copied to Resources」 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-009a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-010 | 必需资源缺失的统一错误语义 | build/build.mjs:74-88；build/build-macos.mjs:183-235 | cases/build.mjs 9 条缺失失败断言 + cases/build-macos.mjs 5 条缺失失败断言 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-010a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-011 | 文件模式与符号链接 | build/build.mjs:74；build/build-macos.mjs:80 | cases/build-macos.mjs 权限断言 + cases/shell-uninstall.mjs 卸载器 0755 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-011a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-AST-012 | demo.js 是否随包发布（P2 需决策） | build/build.mjs:75 | cases/build.mjs「web demo.js is copied (filter is effectively a no-op)」；P2 决策后 P3 更新断言 | AssetRule / AssetCopier / BuildFileSystem | TBD-BUILD-AST-012a | P1 ✅（Go 修订：§12）|

### 3.4 REQ-BUILD-LIC — 许可证与 THIRD-PARTY-NOTICES（10 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-LIC-001 | 文件骨架与条目标题 | build/build.mjs:102-128；build/build-macos.mjs:268-299 | cases/build.mjs notices 标题/分隔线断言、cases/build-macos.mjs notices 标题断言 | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-001a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-LIC-002 | Node.js 条目（版本必须取打包运行时，修复 DEF-D7） | build/build.mjs:120；build/build-macos.mjs:282-283 | cases/build.mjs 现有“进程版本”断言在 P4 改为“打包版本”断言 | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-002a | P4 修正（Go 修订：§12）|
| REQ-BUILD-LIC-003 | Piper 条目 | build/build.mjs:121；build/build-macos.mjs:284-286 | cases/build-macos.mjs「notices list the source-built Piper / embed the Piper license」+ --no-piper 回退断言 | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-003a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-LIC-004 | MapLibre 条目 | build/build.mjs:122；build/build-macos.mjs:290-293 | 两 case 的 MapLibre GL JS 9.9.9 + license 文本断言 | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-004a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-LIC-005 | bundled packages 条目收集 | build/build.mjs:62-69,123-127；build/build-macos.mjs:170-177,294-298 | cases/build.mjs「notices list scoped packages / list bundled packages with string licences / list bundled packages sorted by name」 | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-005a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-LIC-006 | 许可文本查找顺序 | build/build.mjs:115-118；build/build-macos.mjs:261-267 | cases/build.mjs「notices resolve Windows-style metafile paths to the real package」（COPYING 命中） | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-006a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-LIC-007 | 缺失许可字段/文本的回退文案 | build/build.mjs:119,125-126；build/build-macos.mjs:281,296-297 | cases/build.mjs「notices fall back to “see package” without package.json / fall back when no license file exists / fall back when the package has no license field」 | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-007a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-LIC-008 | 固定条目与排序 | build/build.mjs:120-122；build/build-macos.mjs:284-289 | cases/build-macos.mjs 各条目与排序断言 | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-008a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-LIC-009 | 编码与幂等 | build/build.mjs:120,128；build/build-macos.mjs:299 | 无 P1 直接证据（P6 CI 门禁） | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-009a | P6 CI（Go 修订：§12）|
| REQ-BUILD-LIC-010 | 版本来源回归防护 | build/build.mjs:120；build/build-macos.mjs:283 | 见 INTERFACE-MAP：build.mjs + build-macos.mjs | LicenseSource / LicenseCollector / LicenseTextResolver | TBD-BUILD-LIC-010a | P3/P5（Go 修订：§12）|

### 3.5 REQ-BUILD-VER — 版本号单源（9 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-VER-001 | 版本唯一定义位置 | src/packages/apps/codriver/launcher.ts:36；build/installer.iss:14 | 无 P1 直接证据（P4 新增；P3 验证） | VersionSource / VersionInfo / TemplateRenderer / VersionNames | TBD-BUILD-VER-001a | P4 新增（Go 修订：§12）|
| REQ-BUILD-VER-002 | SemVer 格式校验 | build/installer.iss:14 | 见 INTERFACE-MAP：新增（P3/P4） | VersionSource / VersionInfo / TemplateRenderer / VersionNames | TBD-BUILD-VER-002a | P3/P5（Go 修订：§12）|
| REQ-BUILD-VER-003 | Windows 侧派生值 | build/installer.iss:14,18-22,32 | 无 P1 直接证据（P6 CI 门禁） | VersionSource / VersionInfo / TemplateRenderer / VersionNames | TBD-BUILD-VER-003a | P6 CI（Go 修订：§12）|
| REQ-BUILD-VER-004 | macOS/文本侧派生值 | build/macos/Info.plist:22-24,34；build/macos/README-macOS.txt:15；build/build-macos.mjs:317-320,381-403 | cases/build-macos.mjs「Info.plist version placeholders are substituted / contains the launcher version in all version fields / README version placeholders are substitut… | VersionSource / VersionInfo / TemplateRenderer / VersionNames | TBD-BUILD-VER-004a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-VER-005 | 全部含版本文本/名称清单 | —（跨域/新增；见 REQ-BUILD §依据） | 见 INTERFACE-MAP：build-macos.mjs | VersionSource / VersionInfo / TemplateRenderer / VersionNames | TBD-BUILD-VER-005a | P3/P5（Go 修订：§12）|
| REQ-BUILD-VER-006 | 版本来源与 launcher 的边界（跨域） | src/packages/apps/codriver/launcher.ts:36 | 无 P1 直接证据（P4 新增；P3 验证） | VersionSource / VersionInfo / TemplateRenderer / VersionNames | TBD-BUILD-VER-006a | P4 新增（Go 修订：§12）|
| REQ-BUILD-VER-007 | 缺失/非法版本必须失败（禁止静默回退） | build/build-macos.mjs:93-102 | 现有「falls back to version 1.0.4」记录旧行为，P4 改为反向断言 | VersionSource / VersionInfo / TemplateRenderer / VersionNames | TBD-BUILD-VER-007a | P4 修正（Go 修订：§12）|
| REQ-BUILD-VER-008 | 构建元数据注入（manifest 版本字段） | —（跨域/约定/P6；无现状源码锚点） | 无 P1 直接证据（P6 CI 门禁） | VersionSource / VersionInfo / TemplateRenderer / VersionNames | TBD-BUILD-VER-008a | P6 CI（Go 修订：§12）|
| REQ-BUILD-VER-009 | 版本来源的测试固定 | 见 §8.1（缺陷候选）；无独立源码锚点 | 无 P1 直接证据（P4 新增；P3 验证） | VersionSource / VersionInfo / TemplateRenderer / VersionNames | TBD-BUILD-VER-009a | P4 新增（Go 修订：§12）|

### 3.6 REQ-BUILD-RT — 运行时载荷（Node/Piper/插件/签名）（12 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-RT-001 | Node 运行时架构校验（macOS） | build/build-macos.mjs:232-234 | cases/build-macos.mjs「node not arm64 is only a warning」 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | TBD-BUILD-RT-001a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-RT-002 | Node 运行时必需 | build/build.mjs:86；build/build-macos.mjs:227,365 | cases/build.mjs「fails without the portable Node.js binary」、build-macos「without the portable Node.js」 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | TBD-BUILD-RT-002a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-RT-003 | Piper 解析顺序（macOS） | build/build-macos.mjs:127-144 | cases/build-macos.mjs「auto-builds Piper when it is missing / continues when the Piper build fails / --no-piper-build warns / --no-piper bundles no Piper」 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | TBD-BUILD-RT-003a | P1 ✅ |
| REQ-BUILD-RT-004 | Piper 有效性判定规则 | build/build-macos.mjs:107-125 | cases/build-macos.mjs 6 条 --piper 拒绝断言 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | TBD-BUILD-RT-004a | P1 ✅ |
| REQ-BUILD-RT-005 | Piper 相关 CLI 语义 | build/build-macos.mjs:127-144,52 | cases/build-macos.mjs 各 flag case | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | TBD-BUILD-RT-005a | P1 ✅ |
| REQ-BUILD-RT-006 | 游戏插件缺失语义 | build/build.mjs:83；build/build-macos.mjs:206-217 | cases/build-macos.mjs「--allow-missing-plugin / without the game plugin」 | NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule | TBD-BUILD-RT-006a | P1 ✅ |
| REQ-BUILD-RT-007 | macOS ad-hoc 签名流程 | build/build-macos.mjs:302-313 | cases/build-macos.mjs「signed 5 Mach-O files / codesign -v --deep --strict: OK / codesign failure / codesign --verify failure」 | SigningService | TBD-BUILD-RT-007a | P1 ✅ |
| REQ-BUILD-RT-008 | 签名策略与公证边界 | build/macos/README-macOS.txt:17-19；build/build-macos.mjs:302-313 | 无 P1 直接证据（P6 CI 门禁） | SigningService | TBD-BUILD-RT-008a | P6 CI |
| REQ-BUILD-RT-009 | 打包后 Piper 冒烟 | build/build-macos.mjs:392-396 | cases/build-macos.mjs「bundled piper: runs / bundled piper does not run」 | SigningService | TBD-BUILD-RT-009a | P1 ✅ |
| REQ-BUILD-RT-010 | 插件二进制架构期望 | build/build-macos.mjs:206-211 | 无 P1 直接证据（P6 CI 门禁） | ToolchainProbe / BuildManifestInputs | TBD-BUILD-RT-010a | P6 CI（Go 修订：§12）|
| REQ-BUILD-RT-011 | Windows/Linux 运行时格式校验（P6） | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P6 CI 门禁） | NodeRuntimeResolver | TBD-BUILD-RT-011a | P6 CI（Go 修订：§12）|
| REQ-BUILD-RT-012 | 运行时元数据进入 manifest | —（跨域/约定/P6；无现状源码锚点） | 无 P1 直接证据（P6 CI 门禁） | BuildManifestInputs | TBD-BUILD-RT-012a | P6 CI（Go 修订：§12）|

### 3.7 REQ-BUILD-IN — 安装与卸载行为（14 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-IN-001 | 安装器元数据 | build/installer.iss:13-39 | 无 P1 直接证据（P6 CI 门禁） | WindowsInstallerSpec / InstallerAction / FirewallRule | TBD-BUILD-IN-001a | P6 CI（Go 修订：§12）|
| REQ-BUILD-IN-002 | 安装文件与目录 | build/installer.iss:44-45 | 无 P1 直接证据（P6 CI 门禁） | WindowsInstallerSpec / InstallerAction / FirewallRule | TBD-BUILD-IN-002a | P6 CI（Go 修订：§12）|
| REQ-BUILD-IN-003 | 快捷方式与安装后动作 | build/installer.iss:41-55 | 无 P1 直接证据（P6 CI 门禁） | WindowsInstallerSpec / InstallerAction / FirewallRule | TBD-BUILD-IN-003a | P6 CI（Go 修订：§12）|
| REQ-BUILD-IN-004 | 防火墙规则 | build/installer.iss:51-58 | 无 P1 直接证据（P6 CI 门禁） | WindowsInstallerSpec / InstallerAction / FirewallRule | TBD-BUILD-IN-004a | P6 CI（Go 修订：§12）|
| REQ-BUILD-IN-005 | 安装/卸载前停止运行实例 | build/installer.iss:69-86,104-110 | 无 P1 直接证据（P6 CI 门禁） | WindowsInstallerSpec / InstallerAction / FirewallRule | TBD-BUILD-IN-005a | P6 CI（Go 修订：§12）|
| REQ-BUILD-IN-006 | 卸载时移除游戏插件 | build/installer.iss:60-62,88-102 | 无 P1 直接证据（P6 CI 门禁） | WindowsInstallerSpec / InstallerAction / FirewallRule | TBD-BUILD-IN-006a | P6 CI（Go 修订：§12）|
| REQ-BUILD-IN-007 | 卸载时用户数据处理 | build/installer.iss:111-115 | 见 INTERFACE-MAP：P3 schema + P6 CI-002 | WindowsInstallerSpec / InstallerAction / FirewallRule | TBD-BUILD-IN-007a | P3/P5（Go 修订：§12）|
| REQ-BUILD-IN-008 | 覆盖安装/升级语义 | build/installer.iss:18-19,44-45,69-86 | 无 P1 直接证据（P6 CI 门禁） | WindowsInstallerSpec / InstallerAction / FirewallRule | TBD-BUILD-IN-008a | P6 CI（Go 修订：§12）|
| REQ-BUILD-IN-009 | 安装指引（README） | build/macos/README-macOS.txt:1-52 | cases/build-macos.mjs README 断言（版本替换）+ P3 TBD-BUILD-IN-009（文案关键行） | MacosLauncherSpec | TBD-BUILD-IN-009a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-IN-010 | macOS 启动脚本行为（launcher.sh） | build/macos/launcher.sh:1-28 | cases/shell-launcher.mjs 全部 cases（正常/参数透传/日志轮转/退出码/不完整 bundle） | MacosLauncherSpec | TBD-BUILD-IN-010a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-IN-011 | macOS 卸载器行为（uninstall.command） | build/macos/uninstall.command:1-124 | cases/shell-uninstall.mjs 全部 cases（8 场景） | MacosUninstallerSpec | TBD-BUILD-IN-011a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-IN-012 | macOS 卸载器退出码与输出稳定性 | build/macos/uninstall.command:6,24-124 | cases/shell-uninstall.mjs 各 case exit 0 断言 | MacosUninstallerSpec | TBD-BUILD-IN-012a | P1 ✅（Go 修订：§12）|
| REQ-BUILD-IN-013 | 用户数据保留策略（三平台） | build/macos/uninstall.command:72-87；build/installer.iss:111-115 | 见 INTERFACE-MAP：shell-uninstall + Inno 审核 | MacosUninstallerSpec / WindowsInstallerSpec | TBD-BUILD-IN-013a | P3/P5（Go 修订：§12）|
| REQ-BUILD-IN-014 | 安装后诊断信息 | build/macos/uninstall.command:122-124；build/macos/README-macOS.txt:42-46 | cases/shell-uninstall.mjs「points at the log file」 | MacosUninstallerSpec / WindowsInstallerSpec | TBD-BUILD-IN-014a | P1 ✅（Go 修订：§12）|

### 3.8 REQ-BUILD-PIPE — 流程 / CLI / 日志 / 可复现性（15 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-PIPE-001 | CLI 语法 | build/build.mjs:14-30；build/build-macos.mjs:19-53 | 各 case 的参数矩阵 | BuildCLI / BuildFlags / BuildRequest / ResolvedPaths | TBD-BUILD-PIPE-001a | P1 ✅ |
| REQ-BUILD-PIPE-002 | 默认值与非 Windows 构建机可运行（修复 DEF-D2） | build/build.mjs:25-28；build/build-macos.mjs:50-53 | 无 P1 直接证据（P6 CI 门禁） | BuildCLI / BuildFlags / BuildRequest / ResolvedPaths | TBD-BUILD-PIPE-002a | P6 CI |
| REQ-BUILD-PIPE-003 | 默认值表 | build/build.mjs:26-29；build/build-macos.mjs:50-53 | cases/build.mjs「resolves all default paths from USERPROFILE」、build-macos「resolves every default」 | BuildCLI / BuildFlags / BuildRequest / ResolvedPaths | TBD-BUILD-PIPE-003a | P1 ✅ |
| REQ-BUILD-PIPE-004 | 输出根与干净构建 | build/build.mjs:36-37；build/build-macos.mjs:367-372 | cases/build.mjs「wipes the previous output directory」 | BuildCLI / BuildFlags / BuildRequest / ResolvedPaths | TBD-BUILD-PIPE-004a | P1 ✅ |
| REQ-BUILD-PIPE-005 | 步骤日志格式 | build/build.mjs:70,131；build/build-macos.mjs:67-69,335-357 | cases/build-macos.mjs 步骤头/报告断言 | BuildLogger / StepReport / BuildResult / BuildError | TBD-BUILD-PIPE-005a | P1 ✅ |
| REQ-BUILD-PIPE-006 | 警告聚合与最终报告 | build/build-macos.mjs:66-69,350-354 | cases/build-macos.mjs「Warnings: / happy path has no warnings」 | BuildLogger / StepReport / BuildResult / BuildError | TBD-BUILD-PIPE-006a | P1 ✅ |
| REQ-BUILD-PIPE-007 | 退出码契约 | build/macos/launcher.sh:28；build/macos/uninstall.command:6 | 各 expectFailure 断言 | BuildLogger / StepReport / BuildResult / BuildError | TBD-BUILD-PIPE-007a | P1 ✅ |
| REQ-BUILD-PIPE-008 | 错误消息契约 | build/build.mjs:81；build/build-macos.mjs:168 | 各失败 case 的消息断言 | BuildLogger / StepReport / BuildResult / BuildError | TBD-BUILD-PIPE-008a | P1 ✅ |
| REQ-BUILD-PIPE-009 | stdout/stderr 分流 | —（跨域/新增；见 REQ-BUILD §依据） | 见 INTERFACE-MAP：两 case | BuildLogger / StepReport / BuildResult / BuildError | TBD-BUILD-PIPE-009a | P3/P5 |
| REQ-BUILD-PIPE-010 | 输入不可变与临时目录 | build/build-macos.mjs:244-256,319-330 | 见 INTERFACE-MAP：C-04 结构检查 | BuildContext / BuildFileSystem | TBD-BUILD-PIPE-010a | P3/P5 |
| REQ-BUILD-PIPE-011 | build manifest（新增产物） | —（跨域/约定/P6；无现状源码锚点） | 无 P1 直接证据（P6 CI 门禁） | BuildManifest | TBD-BUILD-PIPE-011a | P6 CI |
| REQ-BUILD-PIPE-012 | 可复现性 | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P6 CI 门禁） | BuildManifest / BuildArtifact | TBD-BUILD-PIPE-012a | P6 CI |
| REQ-BUILD-PIPE-013 | 离线语义 | build/build-macos.mjs:134-143 | 见 INTERFACE-MAP：shell-build-piper | PiperRuntimeResolver | TBD-BUILD-PIPE-013a | P3/P5 |
| REQ-BUILD-PIPE-014 | 并行与资源 | build/macos/build-piper.sh:45 | 见 INTERFACE-MAP：shell-build-piper | PiperRuntimeBuilder | TBD-BUILD-PIPE-014a | P3/P5 |
| REQ-BUILD-PIPE-015 | 平台目标与不支持平台 | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P6 CI 门禁） | PlatformPackager.supports | TBD-BUILD-PIPE-015a | P6 CI |

### 3.9 REQ-BUILD-DEV — 开发工具（10 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-DEV-001 | 静态预览服务器（serve.mjs）契约 | build/serve.mjs:1-20 | cases/serve.mjs 34 断言（MIME 9 类、目录索引、404、编码文件名、默认参数） | PreviewServer / PREVIEW_MIME_TYPES | TBD-BUILD-DEV-001a | P1 ✅ |
| REQ-BUILD-DEV-002 | 预览服务器鲁棒性（修复 DEF-D4） | build/serve.mjs:11-13 | 现有「malformed percent-encoding crashes」在 P4 改为「returns 400」 | PreviewServer / PREVIEW_MIME_TYPES | TBD-BUILD-DEV-002a | P4 修正 |
| REQ-BUILD-DEV-003 | showcase 运行器（showcase.mjs）契约 | build/showcase.mjs:1-20 | cases/showcase-site-scenes.mjs showcase 部分 | ShowcaseRunner / Bundler | TBD-BUILD-DEV-003a | P1 ✅ |
| REQ-BUILD-DEV-004 | 场景提取运行器（site-scenes.mjs）契约 | build/site-scenes.mjs:1-21 | cases/showcase-site-scenes.mjs site-scenes 部分 | SceneExtractor / Bundler | TBD-BUILD-DEV-004a | P1 ✅ |
| REQ-BUILD-DEV-005 | 截图工具（site-shot.mjs）CLI 与 CDP 契约 | build/site-shot.mjs:1-58 | cases/site-shot.mjs 37 断言（伪 Edge CDP 全流程） | ScreenshotRequest / CdpScreenshotter | TBD-BUILD-DEV-005a | P1 ✅ |
| REQ-BUILD-DEV-006 | 截图工具鲁棒性（修复 DEF-D6） | build/site-shot.mjs:14-25 | 现有「no Edge binary」断言在 P4 改为稳定错误码 | CdpScreenshotter | TBD-BUILD-DEV-006a | P4 修正 |
| REQ-BUILD-DEV-007 | 发布统计（stats.mjs）契约 | build/stats.mjs:1-11 | cases/stats.mjs 20 断言（格式/URL/UA/404/空列表） | ReleaseStatsReporter / STATS_COLUMN_WIDTHS | TBD-BUILD-DEV-007a | P1 ✅ |
| REQ-BUILD-DEV-008 | 发布统计鲁棒性（修复 DEF-D5） | build/stats.mjs:5-10 | 见 INTERFACE-MAP：stats.mjs | ReleaseStatsReporter / STATS_COLUMN_WIDTHS | TBD-BUILD-DEV-008a | P3/P5 |
| REQ-BUILD-DEV-009 | 开发工具退出码与输出流 | —（跨域/新增；见 REQ-BUILD §依据） | 各 case 退出码断言 | ExitCode | TBD-BUILD-DEV-009a | P1 ✅ |
| REQ-BUILD-DEV-010 | 开发工具与发布产物隔离 | —（P6 规划；无 P1 源码锚点） | 见 INTERFACE-MAP：五工具退出码 | DevToolRequest | TBD-BUILD-DEV-010a | P3/P5 |

### 3.10 REQ-BUILD-CI — 三平台 CI（P6）（10 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-CI-001 | 矩阵定义 | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P6 CI 门禁） | CiMatrix / defaultCiMatrix | TBD-BUILD-CI-001a | P6 CI |
| REQ-BUILD-CI-002 | Windows runner 需求 | build/installer.iss:1-45 | 无 P1 直接证据（P6 CI 门禁） | CiCell / ToolchainRequirement | TBD-BUILD-CI-002a | P6 CI |
| REQ-BUILD-CI-003 | macOS runner 需求 | build/macos/build-piper.sh:19-23；build/build-macos.mjs:32-35 | 无 P1 直接证据（P6 CI 门禁） | CiCell / ToolchainRequirement | TBD-BUILD-CI-003a | P6 CI |
| REQ-BUILD-CI-004 | Linux runner 需求 | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P6 CI 门禁） | CiCell / ToolchainRequirement | TBD-BUILD-CI-004a | P6 CI |
| REQ-BUILD-CI-005 | 产物命名与上传 | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P6 CI 门禁） | CiCell (artifacts) | TBD-BUILD-CI-005a | P6 CI |
| REQ-BUILD-CI-006 | 测试门禁 | —（跨域/新增；见 REQ-BUILD §依据） | 无 P1 直接证据（P6 CI 门禁） | CiCell.tests | TBD-BUILD-CI-006a | P6 CI |
| REQ-BUILD-CI-007 | 工具链版本固定与缓存 | build/macos/build-piper.sh:30-33 | 无 P1 直接证据（P6 CI 门禁） | ToolchainRequirement | TBD-BUILD-CI-007a | P6 CI |
| REQ-BUILD-CI-008 | 签名与公证策略 | build/build-macos.mjs:302-313 | 无 P1 直接证据（P6 CI 门禁） | CiCell.signing / SigningService | TBD-BUILD-CI-008a | P6 CI |
| REQ-BUILD-CI-009 | 可复现性验证 | —（跨域/约定/P6；无现状源码锚点） | 无 P1 直接证据（P6 CI 门禁） | BuildManifest / defaultCiMatrix | TBD-BUILD-CI-009a | P6 CI |
| REQ-BUILD-CI-010 | 失败诊断与日志归档 | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P6 CI 门禁） | BuildResult (logs) | TBD-BUILD-CI-010a | P6 CI |

### 3.11 REQ-BUILD-SEC — 安全（5 条）

| REQ ID | 摘要 | 源码锚点 | P1-WP10 证据 | 接口锚点 | P3 TBD | 状态/缺口 |
|---|---|---|---|---|---|---|
| REQ-BUILD-SEC-001 | 构建期离线 | —（跨域/约定/P6；无现状源码锚点） | 无 P1 直接证据（P6 CI 门禁） | CiMatrix | TBD-BUILD-SEC-001a | P6 CI |
| REQ-BUILD-SEC-002 | 载荷完整性 | —（P6 规划；无 P1 源码锚点） | 无 P1 直接证据（P6 CI 门禁） | BuildManifest.inputs | TBD-BUILD-SEC-002a | P6 CI |
| REQ-BUILD-SEC-003 | 最小权限与网络暴露 | build/macos/README-macOS.txt:17-26；build/installer.iss:27,52-58 | 无 P1 直接证据（P6 CI 门禁） | WindowsInstallerSpec / FirewallRule | TBD-BUILD-SEC-003a | P6 CI |
| REQ-BUILD-SEC-004 | Piper 源码构建的下载完整性（修复 DEF-D8） | build/macos/build-piper.sh:30-33 | 无 P1 直接证据（P6 CI 门禁） | PiperRuntimeBuilder | TBD-BUILD-SEC-004a | P6 CI |
| REQ-BUILD-SEC-005 | 日志与产物无秘密 | —（跨域/约定/P6；无现状源码锚点） | 无 P1 直接证据（P6 CI 门禁） | BuildLogger / BuildManifest | TBD-BUILD-SEC-005a | P6 CI |

## 4. 反向映射：P1-WP10 case → REQ

| case（`build/tests/cases/`） | 断言数 | 覆盖 REQ 数 | REQ（压缩） |
|---|---:|---:|---|
| cases/build.mjs | 132 | 41 | ART-001..004；AST-001..010；BUN-001..013；LIC-001..002,004..007,009；PIPE-002,005..006,008..009；RT-002,006 |
| cases/build-macos.mjs | 156 | 55 | ART-005..012；AST-001..011；BUN-001..012；LIC-001..009；PIPE-003,005..006,008；RT-001..007,009；VER-004..005,007 |
| cases/serve.mjs | 34 | 2 | DEV-001..002 |
| cases/stats.mjs | 20 | 2 | DEV-007..008 |
| cases/showcase-site-scenes.mjs | 42 | 3 | BUN-014；DEV-003..004 |
| cases/site-shot.mjs | 37 | 2 | DEV-005..006 |
| cases/shell-launcher.mjs | 20 | 3 | ART-008；IN-009..010 |
| cases/shell-uninstall.mjs | 51 | 4 | IN-011..014 |
| cases/shell-build-piper.mjs | 57 | 6 | PIPE-013..014；RT-003..005；SEC-004 |
| **合计** | **549** | **66（并集）** | 另 7 条 P1 直接证据为跨 case 通用断言（ART-015..016；AST-012；DEV-009；PIPE-001,004,007）；其余 54 条为 P4/P6/P3-P5 项（无 P1 断言，见 §8.3） |

> 说明：一个 REQ 可由多个 case 覆盖（例：ART-008 = build-macos 的模板/权限断言 + shell-launcher 的行为断言）。本表只列**有 P1 直接断言**的 REQ- case 归属；跨 case 通用断言（参数矩阵/退出码等）与 P4/P6/P3-P5 项不在本表展开（分别见 §8.3 与本表脚注）。

## 5. 源码锚点索引（反向）

| 源码文件 | 引用 REQ 数 | REQ（压缩） |
|---|---:|---|
| `build/build-macos.mjs` | 67 | ART-002,005..012,015..016；AST-001..011；BUN-001..012；CI-003,008；LIC-001..010；PIPE-001..006,008,010,013；RT-001..010；VER-004,007 |
| `build/build.mjs` | 48 | ART-001..004,015..016；AST-001..012；BUN-001..012；LIC-001..010；PIPE-001..005,008；RT-002,006 |
| `build/installer.iss` | 16 | ART-013,015；CI-002；IN-001..008,013；SEC-003；VER-001..003 |
| `无 P1 源码锚点）` | 11 | ART-014；BUN-013；CI-001,004..005,010；DEV-010；PIPE-012,015；RT-011；SEC-002 |
| `无现状源码锚点）` | 6 | CI-009；PIPE-011；RT-012；SEC-001,005；VER-008 |
| `build/macos/README-macOS.txt` | 5 | IN-009,014；RT-008；SEC-003；VER-004 |
| `build/macos/uninstall.command` | 5 | IN-011..014；PIPE-007 |
| `build/macos/build-piper.sh` | 4 | CI-003,007；PIPE-014；SEC-004 |
| `build/macos/launcher.sh` | 3 | ART-008；IN-010；PIPE-007 |
| `build/macos/Info.plist` | 2 | ART-007；VER-004 |
| `build/site-scenes.mjs` | 2 | BUN-014；DEV-004 |
| `build/showcase.mjs` | 2 | BUN-014；DEV-003 |
| `src/packages/apps/codriver/launcher.ts` | 2 | VER-001,006 |
| `build/serve.mjs` | 2 | DEV-001..002 |
| `build/site-shot.mjs` | 2 | DEV-005..006 |
| `build/stats.mjs` | 2 | DEV-007..008 |
| `无独立源码锚点` | 1 | VER-009 |
| （无现状源码锚点，原因见 §8） | 22 | ART-014；BUN-013；CI-001,004..006,009..010；DEV-009..010；PIPE-009,011..012,015；RT-011..012；SEC-001..002,005；VER-005,008..009 |

## 6. 接口锚点索引（build.ts）

| 接口/类型组（build.ts） | REQ 数 | REQ（压缩） |
|---|---:|---|
| `EntrySpec / BundleSpec / Bundler / BundledPackage` | 13 | BUN-001..013 |
| `AssetRule / AssetCopier / BuildFileSystem` | 12 | AST-001..012 |
| `LicenseSource / LicenseCollector / LicenseTextResolver` | 10 | LIC-001..010 |
| `VersionSource / VersionInfo / TemplateRenderer / VersionNames` | 9 | VER-001..009 |
| `MacosPackager / ArtifactSpec` | 8 | ART-005..012 |
| `WindowsInstallerSpec / InstallerAction / FirewallRule` | 8 | IN-001..008 |
| `NodeRuntimeResolver / PiperValidator / PiperRuntimeResolver / AssetRule` | 6 | RT-001..006 |
| `BuildLogger / StepReport / BuildResult / BuildError` | 5 | PIPE-005..009 |
| `WindowsPackager / ArtifactSpec` | 4 | ART-001..004 |
| `BuildCLI / BuildFlags / BuildRequest / ResolvedPaths` | 4 | PIPE-001..004 |
| `SigningService` | 3 | RT-007..009 |
| `CiCell / ToolchainRequirement` | 3 | CI-002..004 |
| `ArtifactSpec / BuildArtifact` | 2 | ART-015..016 |
| `MacosLauncherSpec` | 2 | IN-009..010 |
| `MacosUninstallerSpec` | 2 | IN-011..012 |
| `MacosUninstallerSpec / WindowsInstallerSpec` | 2 | IN-013..014 |
| `PiperRuntimeBuilder` | 2 | PIPE-014；SEC-004 |
| `PreviewServer / PREVIEW_MIME_TYPES` | 2 | DEV-001..002 |
| `ReleaseStatsReporter / STATS_COLUMN_WIDTHS` | 2 | DEV-007..008 |
| `WindowsInstallerSpec` | 1 | ART-013 |
| `LinuxPackager / LinuxLauncherSpec` | 1 | ART-014 |
| `BundleSpec.define / SceneExtractor` | 1 | BUN-014 |
| `ToolchainProbe / BuildManifestInputs` | 1 | RT-010 |
| `NodeRuntimeResolver` | 1 | RT-011 |
| `BuildManifestInputs` | 1 | RT-012 |
| `BuildContext / BuildFileSystem` | 1 | PIPE-010 |
| `BuildManifest` | 1 | PIPE-011 |
| `BuildManifest / BuildArtifact` | 1 | PIPE-012 |
| `PiperRuntimeResolver` | 1 | PIPE-013 |
| `PlatformPackager.supports` | 1 | PIPE-015 |
| `ShowcaseRunner / Bundler` | 1 | DEV-003 |
| `SceneExtractor / Bundler` | 1 | DEV-004 |
| `ScreenshotRequest / CdpScreenshotter` | 1 | DEV-005 |
| `CdpScreenshotter` | 1 | DEV-006 |
| `ExitCode` | 1 | DEV-009 |
| `DevToolRequest` | 1 | DEV-010 |
| `CiMatrix / defaultCiMatrix` | 1 | CI-001 |
| `CiCell (artifacts)` | 1 | CI-005 |
| `CiCell.tests` | 1 | CI-006 |
| `ToolchainRequirement` | 1 | CI-007 |
| `CiCell.signing / SigningService` | 1 | CI-008 |
| `BuildManifest / defaultCiMatrix` | 1 | CI-009 |
| `BuildResult (logs)` | 1 | CI-010 |
| `CiMatrix` | 1 | SEC-001 |
| `BuildManifest.inputs` | 1 | SEC-002 |
| `WindowsInstallerSpec / FirewallRule` | 1 | SEC-003 |
| `BuildLogger / BuildManifest` | 1 | SEC-005 |

> 接口权威定义/Go 翻译：`05-interfaces/build.ts` §1–§12、`INTERFACE-MAP-BUILD.md` §4（PlatformPackager 方法级、dev 命令级翻译表）。

## 7. P3 TBD-BUILD-* 计划（127 个，1:1）

命名：`TBD-BUILD-<DOM>-<NNN>`（与 REQ 1:1；P3 落地后改为实际 Go 测试名，行数不变）。P3 clean-room 只能依据 REQ-BUILD + build.ts + 本矩阵，不得读原 build/*.mjs。

| 域 | TBD 范围 | 建议 Go 包/测试文件 | REQ 数 |
|---|---|---|---:|
| ART | TBD-BUILD-ART-001 .. TBD-BUILD-ART-016 | `internal/build · artifact_test.go / packager_{windows,macos,linux}_layout_test.go` | 16 |
| BUN | TBD-BUILD-BUN-001 .. TBD-BUILD-BUN-014 | `internal/bundle · bundle_spec_test.go / esbuild_adapter_test.go` | 14 |
| AST | TBD-BUILD-AST-001 .. TBD-BUILD-AST-012 | `internal/build · assets_test.go` | 12 |
| LIC | TBD-BUILD-LIC-001 .. TBD-BUILD-LIC-010 | `internal/license · collector_test.go / notices_golden_test.go` | 10 |
| VER | TBD-BUILD-VER-001 .. TBD-BUILD-VER-009 | `internal/version · version_test.go / template_test.go` | 9 |
| RT | TBD-BUILD-RT-001 .. TBD-BUILD-RT-012 | `internal/runtime · node_piper_plugin_test.go；internal/sign · macos_test.go` | 12 |
| IN | TBD-BUILD-IN-001 .. TBD-BUILD-IN-014 | `internal/packager/windows · iss_spec_test.go；internal/tools · uninstaller_sh_test.go` | 14 |
| PIPE | TBD-BUILD-PIPE-001 .. TBD-BUILD-PIPE-015 | `cmd/codriver-build · cli_test.go；internal/build · pipeline_test.go / manifest_test.go` | 15 |
| DEV | TBD-BUILD-DEV-001 .. TBD-BUILD-DEV-010 | `internal/devtools · serve_test.go / screenshot_test.go / stats_test.go` | 10 |
| CI | TBD-BUILD-CI-001 .. TBD-BUILD-CI-010 | `internal/ci · matrix_test.go（数据层）；P6 workflow 执行` | 10 |
| SEC | TBD-BUILD-SEC-001 .. TBD-BUILD-SEC-005 | `internal/build · security_test.go；P6 CI 审计` | 5 |
| **合计** | — | — | **127** |

## 8. 缺口、依赖与门禁状态

### 8.1 产品缺陷候选（DEF-D1..D10 → REQ-BUILD 收敛 / REQ-BUG / REQ-CLEANUP）

> 来源：`reports/wp-10-build.md` §5（DEF-D1..D10）、`REQ-BUILD.md` §16（候选全表 REQ-BUG-CAND-BUILD-001..004 / REQ-CLEANUP-BUILD-001..015）。

| 缺陷 | 现状（原实现） | REQ 收敛/修复位置 | 候选 ID | P3/P5 验证 |
|---|---|---|---|---|
| D1 版本多源 + 静默回退 | launcher.ts:36、installer.iss:14、build-macos.mjs:93-102 三处版本 | REQ-BUILD-VER-001..009（单源 + 缺失即失败） | REQ-CLEANUP-BUILD-001、REQ-BUG-CAND-BUILD-002 | P3 VER-001/002/007；P5 产物三处版本一致 |
| D2 非 Windows 环境 USERPROFILE 崩溃 | build.mjs:26-28 顶层立即求值 | REQ-BUILD-PIPE-002（惰性默认） | REQ-CLEANUP-BUILD-002 | P3 PIPE-002（POSIX 全参构建） |
| D3 两个构建脚本约 70% 重复 | build.mjs vs build-macos.mjs | C-01 + PlatformPackager 单一共享实现；REQ-BUILD §0.4 | REQ-CLEANUP-BUILD-003 | P4 结构评审 + P6 三平台构建 |
| D4 serve.mjs 畸形 URL 崩溃 / 403 死代码 | serve.mjs:11-13 | REQ-BUILD-DEV-002 | REQ-BUG-CAND-BUILD-003 | P3 DEV-002（畸形编码 400 且进程存活） |
| D5 stats.mjs 缺 assets 崩溃/未编码/单页 | stats.mjs:5-10 | REQ-BUILD-DEV-008 | REQ-BUG-CAND-BUILD-004 | P3 DEV-008 |
| D6 site-shot 硬编码 Windows Edge / spawn error 等 | site-shot.mjs:14-25 | REQ-BUILD-DEV-006 | REQ-CLEANUP-BUILD-006 | P3 DEV-006 |
| D7 Node 许可版本取构建机 process.version | build.mjs:120、build-macos.mjs:283 | REQ-BUILD-LIC-002/010 | REQ-BUG-CAND-BUILD-001 | P3 LIC-002（构建机版本 ≠ 打包版本） |
| D8 build-piper 供应链（master.zip 浮动/无校验） | build-piper.sh:30-33 | REQ-BUILD-SEC-004 | REQ-CLEANUP-BUILD-007 | P3 SEC-004（篡改下载 → 校验失败） |
| D9 demo.js 恒真 filter | build.mjs:75 | REQ-BUILD-AST-012 | REQ-CLEANUP-BUILD-005 | P2 决策 + P3 AST-012 |
| D10 launcher.sh 日志轮转/绝对 osascript 等 | launcher.sh:15-27 | REQ-BUILD-IN-010/011 | REQ-CLEANUP-BUILD-011 | P3 IN-010/011 |

### 8.2 未决问题（Q-BUILD-01..12，REQ-BUILD §17）

| Q | 问题 | 影响 REQ | P2/P4 决策后动作 |
|---|---|---|---|
| Q-BUILD-01 | 版本来源形态（VERSION vs version.json） | `VER-001..009` | VersionSource 实现定稿 |
| Q-BUILD-02 | 未知参数严格 exit 2 vs 忽略 | `PIPE-001/007` | BuildCLI 参数策略 + P5 差异登记 |
| Q-BUILD-03 | Linux 产物形态（tar.gz/AppImage/deb） | `ART-014` | LinuxPackager 定稿（P6） |
| Q-BUILD-04 | SCS Linux 插件 .so 可行性 | `ART-014、CI-004` | P4 spike：最小 .so 编译/加载验证 |
| Q-BUILD-05 | 插件架构校验策略（警告 vs 失败） | `RT-010` | 策略写入 RT-010 验收 |
| Q-BUILD-06 | 是否引入 Developer ID/公证/Windows 签名 | `RT-008、CI-008` | P6 决策；如引入新增 REQ |
| Q-BUILD-07 | notices 分隔符统一（em dash vs hyphen） | `LIC-001` | 统一后更新 P5 基线 |
| Q-BUILD-08 | demo.js 是否随包发布 | `AST-012` | P2 决策 + 更新 P3 断言 |
| Q-BUILD-09 | build-manifest 放 zip 内/外 | `PIPE-011` | artifact 列表位置定稿 |
| Q-BUILD-10 | Windows 是否打包 Piper | `LIC-003、RT-003` | P6 评估；如打包新增 notices 条目 |
| Q-BUILD-11 | esbuild 版本固定策略 / 内置 bundler 等价边界 | `BUN-013` | P4 manifest 记录版本；P6 字节等价测试 |
| Q-BUILD-12 | zip 时间戳与可复现性 | `PIPE-012、CI-009` | P6 CI 允许 zip 字节差异、比较解包内容 |

### 8.3 P1 证据缺口（明确列出，避免“已全覆盖”误读）

共 54 条 REQ 无 P1 直接断言（**不是遗漏**，均在 REQ-BUILD 验收列写明）：

| 原因 | 数量 | REQ（压缩） |
|---|---:|---|
| P6 CI 门禁执行（P1 无此环境/签名/安装器验证） | 35 | ART-013..014；CI-001..010；IN-001..006,008；LIC-009；PIPE-002,011..012,015；RT-008,010..012；SEC-001..005；VER-003,008 |
| P4 实现 + P6 CI 验证 | 1 | BUN-013 |
| P1 仅记录旧行为，P4 修正后更新断言 | 4 | DEV-002,006；LIC-002；VER-007 |
| P3/P5 验证（P1 无自动证据：P3 fixture 或 P5 实测/审计） | 11 | DEV-008,010；IN-007,013；LIC-010；PIPE-009..010,013..014；VER-002,005 |
| P4 新增（实现后由 P3 Go 测试验证） | 3 | VER-001,006,009 |
| **合计** | **54** | — |

### 8.4 与其它 TRACEABILITY 域的边界

| 内容 | 归属 | 说明 |
|---|---|---|
| 构建性能（耗时/内存）、产物尺寸、CI 性能（矩阵时长/缓存命中） | REQ-NFR（`TRACEABILITY-NFR.md` 的 PERF/MEM/PKG/XPLAT/MAINT） | 本域只定义产物/流程正确性，不设数值门禁；P6 CI 性能阈值归 NFR |
| 安装路径/用户目录/插件安装位置/卸载后用户数据 | REQ-PLAT + REQ-LAUNCH | 本域 IN-* 只定义打包器/安装器动作与提示，路径语义引用 REQ-PLAT-DIR/PLUG、REQ-LAUNCH-HOME |
| 插件二进制运行行为（SCS SDK/输入/WS） | REQ-PLUG + REQ-TEL | 本域只负责把插件文件放入产物（ART/RT/AST） |
| web 静态资产内容（DOM/相机/widget） | REQ-WEB | 本域只负责复制 web/、maplibre/ 文件（AST-001/003） |
| 打图工具行为/资源内容 | REQ-GEN / REQ-PARSER | 本域只负责打包 tools/*.mjs 与 generator resources（BUN/AST） |
| 安装后的运行期启动/服务 | REQ-LAUNCH（+ REQ-TEL/UIAPI 等） | 本域只交付启动脚本/卸载脚本文件与行为规格（ART/IN） |

### 8.5 门禁状态（截至 2026-12-03）

- **本域**：WP10 `node build/tests/run-build-tests.mjs` = 9/9 cases / 549 assertions 全绿；phase1-gate complete 模式 step4 PASS 38s（`reports/p1-gate-validation.md` §2.1）。
- **interface-gate C6**：本文件补 BUILD 缺项；C6 其余条件（REQ ID 唯一/无占位符）已通过。复核命令见 §9；实际运行结果记录于 §11。
- **P1 整体 gate**：完整 gate 当前仍 FAIL 2 步（step2 server.ts 覆盖率、step5 parser workspace 测试 cwd bug），**均不属 build 域**；本域 step3/step4 全绿。
- **P6**：CI 矩阵（CI-001..010）与安全项（SEC-001..005）需 P6 执行后才算验证完成，状态列已标 P6 CI。

## 9. 校验与复跑

```bash
# 1) interface-gate C6（BUILD 项）：report-only 观察 + strict 确认
cd src && node scripts/interface-gate.mjs --report-only --only=C6
cd src && node scripts/interface-gate.mjs --only=C6          # 期望 exit 0，C6 PASS

# 2) 本表完整性自检（127 行 / 与 REQ-BUILD ID 集合相等 / 无重复）
cd /Users/user_laptop/Workspace/ats-co-driver && node -e "const fs=require('fs');const t=fs.readFileSync('docs/refactor/04-requirements/TRACEABILITY-BUILD.md','utf8');const rows=[...t.matchAll(/^\| (REQ-BUILD-[A-Z]+-[0-9]{3}) \|/gm)].map(m=>m[1]);const req=[...fs.readFileSync('docs/refactor/04-requirements/REQ-BUILD.md','utf8').matchAll(/^- \*\*(REQ-BUILD-[A-Z]+-[0-9]{3})\*\*/gm)].map(m=>m[1]);console.log('rows',rows.length,'unique',new Set(rows).size,'reqs',req.length,'missing',req.filter(x=>!rows.includes(x)).length,'extra',rows.filter(x=>!req.includes(x)).length);"

# 3) build 域 P1 证据（本表引用的测试）
node build/tests/run-build-tests.mjs --coverage
node build/tests/run-build-tests.mjs --list
```

生成时自检：rows=127、unique=127、reqs=127、missing=0、extra=0；源码锚点文件=17；接口锚点组=47；P1 case 并集=69（= P1 直接证据 73 条）。

## 10. 自检表与变更记录

| 检查项 | 结果 |
|---|---|
| REQ-BUILD 127 条全部出现在 §3 | ✅ 127/127 |
| ID 与 REQ-BUILD.md 逐字一致（无重复/无占位符） | ✅ |
| 每条 REQ 有源码锚点或明确“无锚点”原因 | ✅（17 个文件引用 + 22 条无锚点原因） |
| 每条 REQ 有 P1 证据或明确 P4/P6 原因 | ✅（P1 直接 73；P4 8；P6 35） |
| 每条 REQ 有 build.ts 接口锚点 | ✅（47 组；与 INTERFACE-MAP-BUILD §8 一致） |
| 每条 REQ 有 P3 TBD-BUILD-* | ✅ 127/127 |
| DEF-D1..D10 与 Q-BUILD-01..12 记录 | ✅ §8.1/§8.2 |
| 与 NFR/PLAT/LAUNCH/WEB/GEN/PLUG 域边界 | ✅ §8.4 |

变更记录：
- v0.2（2026-12-03，build-scripts，task-52）：初版定稿；127 行全量矩阵 + 反向索引（源码/P1 case/接口/TBD）+ D1-D10/Q-BUILD 缺口 + 域边界 + C6 校验命令。
- v0.3（2026-12-03，build-scripts，task-88）：P0-004 Go 产物回写同步；ART/BUN/AST/LIC/VER/IN/RT 受影响 73 行加（Go 修订：§12）标记；新增 §12（受影响 REQ 摘要/门禁校验）；C6 复验 PASS。
- P3 实施后：仅将 §3 的 P3 TBD 列替换为实际 Go 测试名（行数保持 127）；P6 完成后把状态列 P6 CI 改为 ✅ 并在 §8.5 记录证据。

## 11. 实际门禁验证记录（2026-12-03，生成本文件后执行）

### 11.1 interface-gate C6（本文件交付的门禁项）

| 阶段 | 命令 | 结果 |
|---|---|---|
| 修复前（基线） | `cd src && node scripts/interface-gate.mjs --report-only --only=C6` | **FAIL**：`reqDocs=15 traceFiles=14 missingTrace=1`；缺 `REQ-BUILD.md -> TRACEABILITY-BUILD.md (missing)`（日志 /tmp/if-c6-before.log） |
| 修复后（report-only） | `cd src && node scripts/interface-gate.mjs --report-only --only=C6` | **PASS**：`reqDocs=15 traceFiles=15 missingTrace=0 duplicateIds=0 globalDuplicateIds=0 placeholderIds=0`；summary 1 PASS / 0 FAIL / 0 SKIP |
| 修复后（strict） | `cd src && node scripts/interface-gate.mjs --only=C6` | **exit 0**（C6 PASS；日志 /tmp/if-c6-after.log） |
- 2026-12-03（task-88）P0-004 同步后复验：--only=C6 PASS（strict exit 0）；TRACEABILITY 行数=127；REQ-BUILD ID=127。


### 11.2 本表完整性自检

```text
rows 127 unique 127 reqs 127 missing 0 extra 0
```

（与 REQ-BUILD.md 的 127 个 canonical ID 完全一致；命令见 §9。）

### 11.3 全量 interface-gate 进度（证明只补 C6 缺口、未回归其它项）

```text
cd src && node scripts/interface-gate.mjs --report-only --no-tsc
→ summary: 2 PASS, 3 FAIL, 1 SKIP -> GATE FAIL（P2 进行中既有缺口）
   C6 PASS（本次交付）
   C2/C4/C5 仍 FAIL：属接口文件 @req/@pure/@units 标注与重名去重（INTERFACE-INDEX §7 IF-IDX-03/12/17/18/21/24 等），非 BUILD 追踪矩阵问题
   C4 中 build.ts 现状 112/127（88.2%）：缺 15 个 @req 引用（见下），归 task-51/interface owner（本任务写作用域不含 build.ts，未改动）
     REQ-BUILD-BUN-11, VER-6/9, RT-9, PIPE-9/13/14/15, DEV-9/10, CI-10, SEC-1
```

> 说明：C4 对 build.ts 的 @req 覆盖率缺口是**接口文件标注问题**（build.ts 内 token 未覆盖全部 127 REQ），不是本 TRACEABILITY 文件能修复的（本任务写作用域只有本文件）；已在上面记录具体缺项，交 P2-gate/interface owner 处理。

### 11.4 交付物状态

- 本文件：`docs/refactor/04-requirements/TRACEABILITY-BUILD.md`（**504 行**；§3 含 127 行矩阵；§4/§5/§6 三张反向索引；§8 缺口/DEF/Q；§9-§11 校验与实测记录）。
- `git status`（本任务范围）：仅新增本文件；未改 REQ-BUILD.md / build.ts / INTERFACE-MAP-BUILD.md / 任何源码或测试。
- 未提交：按项目约定由 lead 统一 commit。

---

*本文件由 build-scripts agent 于 2026-12-03 生成（task-52）；生成脚本与中间数据未入库（/tmp/gen-trace-*.mjs、/tmp/build-trace-data.json），如需重生成可按 §0 机器可解析约定与 §9 自检命令复核。*

## 12. P0-004 同步：Go 产物回写（2026-12-03，ADR-013/015）

### 12.1 背景与口径

REQ-BUILD 原按 P1 Node 构建脚本描述产物；P2 评审 P0-004 发现与 ADR-013（Go 单二进制/go:embed）冲突。REQ-BUILD 已新增 §0.5 Go 成品形态回写并改写 ART/LIC/VER/IN 等条目（见 REQ-BUILD 附录 C）。本文件同步规则：

- §3 矩阵仍是 127 行（ID 不变、P3 TBD 不变）；受影响行的 P1 证据/源码锚点为 **legacy 对照**，Go 成品行为以 REQ-BUILD §0.5/§12 与 ADR-013/015 为准。
- 状态列已加（Go 修订：§12）标记（共 73 行）；未标记行的行为未受 P0-004 影响。
- P5 判定按 reports/p5-build-regression-plan.md v0.2（DIFF-GO-01..18）；P4 实现按 06-go-design/build-system.md。

### 12.2 受影响 REQ 与 Go 期望摘要

| 组 | 受影响 REQ | Go 成品期望（摘要） | P5 v0.2 对应 |
|---|---|---|---|
| ART | 001..006、008、013、014 | W1/M1 为 Go 布局：单二进制 ats-co-driver、plugin/（ADR-015 B2 shim+sidecar）、embed web/maplibre/resources、无 node/app/native/tools；macOS 主二进制替代 launcher.sh；Linux P6 tar.gz 同形态 | §3 矩阵（P5B-W1-* / M1-* / M2-*） |
| BUN | 001..014 | **superseded**：不打包 TS bundle；esbuild 仅 P2-W3 使用（Go 成品无对应断言） | §7.2 DIFF-GO-01/04；P5 N/A |
| AST | 001..012 | web/maplibre/resources 改 embed（AST 复制规则 superseded）；plugin/piper/icon/LICENSE/权限规则保留并按 Go 路径更新 | §3.5 embed；P5B-*-EMBED |
| LIC | 001..010 | notices Go 新基线：Go runtime + Go modules + MapLibre + Piper（若打包）+ 自有 GPL；删除 Node/esbuild/npm 条目；LICENSE 不变 | §4.2；P5B-LIC-* |
| VER | 001..009 | VERSION 单源 + -ldflags 注入；派生链 = iss/plist/README/zip/staging/Linux/manifest/--version；缺失/非法失败；无静默回退 | §4.1；P5B-VER-* |
| IN | 001..014 | 安装器/防火墙/快捷方式/停止进程指向 ats-co-driver.exe（+sidecar）；macOS 无 launcher.sh、卸载器按 Go 进程名；其余行为语义保持 | §5；P5B-IN-W-*/IN-M-* |
| RT | 001、002、010、011、012 | Node runtime/native addon 条目 superseded；插件架构按 ADR-015；Piper/签名规则保留；manifest 记录 Go/插件/资产输入 | §3/§7.2；P5B-*-PLUGIN/EMBED |

### 12.3 门禁与校验

- REQ-BUILD ID 数 = 127（未增删）；本文件 §3 行数 = 127；ID 集合一致（机器可解析校验见 §9）。
- interface-gate C6（REQ 文档追踪完整性）在本次修订后应保持 PASS（TRACEABILITY-BUILD.md 存在且引用 REQ-BUILD-*；C6 复验记录见 §11）。
- 构建性能/尺寸仍归 REQ-NFR（§8.4）；REQ-LAUNCH 的 Go CLI/生命周期回写由 P0-003 另行同步。

