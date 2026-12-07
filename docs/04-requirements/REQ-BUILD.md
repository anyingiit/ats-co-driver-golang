# REQ-BUILD — 构建与打包域需求规格（P2 草案）

| 项目 | 值 |
|---|---|
| 状态 | **草案（P2 提前调研，2026-12-03；不改变 P1 优先级）** |
| 编写 | build-scripts agent（P1-WP10 owner：10 个 build 文件 100% 行覆盖，9/9 cases 549 断言，lead 已独立复验） |
| 依据 | 原实现只读源码：`build/*.mjs`、`build/installer.iss`、`build/macos/*`、`build/icon/*`；P1-WP10 测试与实测行为；`03-known-defects.md`；`00-master-plan.md` §3/§6；WP10 报告 `reports/wp-10-build.md` |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go 实现者、P5 行为对照执行者、P6 跨平台 CI 设计者 |
| 约束 | P3/P4 只能依据本目录 + `05-interfaces/` + 测试，不得阅读原代码；本文件描述**可观察的构建输入/产物/退出行为**，内部实现可自由选择（Go 单源构建器） |
| 相关 | `REQ-PLAT`（插件安装路径）、`REQ-LAUNCH`（用户目录/插件路径记录/语音下载）、`REQ-PLUG`（插件二进制行为）、`REQ-WEB`（web 静态资产清单）；接口 `05-interfaces/build.ts`、映射 `INTERFACE-MAP-BUILD.md`；追踪 `TRACEABILITY-BUILD.md`（P2-W4 汇总时生成） |

**路径缩写**（本文件其余部分使用；括号内为行数）：

| 缩写 | 真实路径（相对仓库根） |
|---|---|
| B | `build/build.mjs`（131） |
| M | `build/build-macos.mjs`（424） |
| I | `build/installer.iss`（115） |
| LSH | `build/macos/launcher.sh`（28） |
| UNS | `build/macos/uninstall.command`（124） |
| PIP | `build/macos/build-piper.sh`（125） |
| IPL | `build/macos/Info.plist`（36） |
| RDM | `build/macos/README-macOS.txt`（52） |
| SERVE | `build/serve.mjs`（20） |
| SHOW | `build/showcase.mjs`（20） |
| SCENES | `build/site-scenes.mjs`（21） |
| SHOT | `build/site-shot.mjs`（58） |
| STATS | `build/stats.mjs`（11） |
| ICO | `build/icon/`（codriver.ico / icon-1024.png / raw.png / icon.html） |
| TPL | `build/macos/` 模板目录（Info.plist / README-macOS.txt / launcher.sh / uninstall.command / build-piper.sh / patches/） |
| SRC | `src/packages/`（launcher.ts / server.ts / tools / libs / web / resources） |
| LIC | `src/LICENSE`（GPL-3.0-or-later 全文） |
| DIST | `dist/`（构建产物根；gitignore） |
| DEPS | 构建依赖根（`--deps`；maps checkout：esbuild + node_modules + native addon 产物） |
| WP10 | `build/tests/`（runner + 9 个 case + fixtures；P1 验收） |
| RPT | `docs/refactor/reports/wp-10-build.md`（P1-WP10 报告，含 DEF-D1..D10） |

> 版本基准：分支 `golang-rebuild`，2026-12-03。所有 `文件:行` 指该时刻源码。**REQ 总数：127**（ART 16 / BUN 14 / AST 12 / LIC 10 / VER 9 / RT 12 / INS 14 / PIPE 15 / DEV 10 / CI 10 / SEC 5）。

---

## 0. 总体约定（所有 REQ 隐含遵守）

### 0.1 范围（本域）

1. **发布产物**：Windows 便携目录 + Inno Setup 安装器；macOS `.app` bundle + `.zip` + 卸载器 + README；Linux（P6 目标）便携产物。产物内部文件清单/来源/模式见 §1 与附录 A。
2. **打包引擎规格**：4 个 TypeScript 入口经 esbuild 打包为 Node 24 ESM bundle 的全部参数（§2）；运行时/资源/许可的收集与复制（§3、§4）。
3. **版本号单源**（§5）：版本唯一定义、派生规则、模板替换、缺失即失败（修复 DEF-D1）。
4. **运行时载荷规则**（§6）：bundled Node、Piper、游戏插件、macOS ad-hoc 签名、占位符/降级策略。
5. **安装/卸载行为**（§7）：Inno Setup 安装器与 macOS 卸载脚本对系统、快捷方式、防火墙、进程、用户数据的动作。
6. **构建流程契约**（§8）：CLI/环境变量/默认值/步骤日志/退出码/错误信息/产物清单/可复现性；**非 Windows 构建机可运行**（修复 DEF-D2）。
7. **构建仓库内开发工具**（§9）：`serve/showcase/site-scenes/site-shot/stats` 的 CLI 契约与退出行为（它们是 `external` 覆盖范围内的 build 文件，非发布产物）。
8. **三平台 CI 需求**（§10）：P6 门禁矩阵、工具链、测试、产物上传、签名与可复现性。
9. **安全**（§11）：离线、完整性、最小权限安装、下载校验、日志无秘密。

### 0.2 不在本域

- 打包后的应用**运行期行为**：launcher 流程（REQ-LAUNCH）、平台目录/插件安装路径（REQ-PLAT）、server（REQ-TEL/UIAPI/MAP/NAV/SUG）、web（REQ-WEB）、插件 C++（REQ-PLUG）。本域只负责“把这些文件按规则放到位并生成安装/卸载动作”。
- `build/site-scenes/extract.ts` 的场景提取算法（属营销站工具，非产品；本域只定义其 CLI 包装行为）。
- 营销站 `site/` 的构建/发布（master plan §3.2 明确不重构）。
- Inno Setup 编译器自身行为、Apple 公证（notarization）流程（当前未做；见 §10/§17）。

### 0.3 术语

| 术语 | 含义 |
|---|---|
| 入口（entry） | 4 个 TypeScript 入口：launcher / server / parser / generator；经 esbuild 打包成 `.mjs` |
| 载荷（payload） | 产物目录中除构建元数据外的全部文件（bundle + 运行时 + 资源） |
| bundle | 单入口产出的 `.mjs` 文件（自包含，除 `external` 列出的模块） |
| DEPS 根 | 提供 esbuild、第三方 node_modules、native addon 构建产物的依赖 checkout（当前为 maps-main） |
| 运行时（runtime） | Node.js 发行版、Piper 语音引擎、游戏插件二进制、native addon |
| 阶段（stage） | 构建流水线步骤：prepare → bundle → copy-assets → metadata → licenses → sign → package → report |
| 占位符（placeholder） | 缺失插件时写入的文本文件，使构建可继续但游戏不会加载插件 |
| 模板占位符 | 文本模板中的 `__VERSION__`（本域唯一模板变量；§5） |
| 干净构建 | `--clean`：产物根在构建前删除/重新创建；默认构建对已知产物先删除（现状见 B:36、M:367-370） |

### 0.4 跨域通用规则（C-*，规范性但非独立 REQ）

- **C-01 单一实现**：P4/P6 的 Go 构建器必须是一个跨平台单源程序；Windows/macOS/Linux 的差异只允许出现在 `PlatformPackager` 实现与工具探测层，bundle/许可/版本逻辑必须共享（修复 DEF-D3）。
- **C-02 可观察等价**：本域 REQ 的“必须”指**产物内容逐字节一致**（文本文件 UTF-8，无 BOM；二进制文件按来源拷贝），除非 REQ 明确允许差异（如 build manifest 中的时间戳）。
- **C-03 离线可构建**：除一次性构建 Piper（PIP，且必须显式允许）外，构建过程不得访问网络；所有输入来自 DEPS/本地缓存（§11）。
- **C-04 不修改输入**：构建器不得修改 `SRC`、`DEPS`、模板目录或用户环境；只写 `--out` 根内（§8）。
- **C-05 无 Node 依赖**：Go 构建器不得依赖 Node 运行时执行打包步骤；esbuild 调用是**可选的外部工具**（P4 的 TS 重实现仍可用 esbuild；P6 Go 版允许内置等价 bundler，但产物必须逐字节等价或登记差异）。

---

### 0.5 Go 成品形态回写（P0-004，ADR-013/015；规范性，优先于本文 Node 时代描述）

> 背景：ADR-013 批准 Go 成品为单二进制 ats-co-driver + 子命令 + go:embed 静态资产 + 外置 Piper/plugin；ADR-015 推荐插件 = 最小 C++ ABI shim + Go sidecar（B2；A 纯 Go c-shared / C 保留 C++ 为备选，待用户最终裁决）。本文原 ART/BUN/RT 中关于 Node 运行时、app/*.mjs、native/*.node 的描述为 P1 原实现 legacy 证据；Go 成品以下述规则为准（P5 对照计划 v0.2 同步）。

1. 产品入口：单 Go 二进制 ats-co-driver；无参数 = launcher；子命令 server / tools parser / tools generator / version / help（CLI/生命周期契约见 06-go-design/cli-lifecycle.md 与 ADR-013）。不打包 Node runtime，不生成 app/*.mjs、tools/*.mjs、native/*.node。
2. 静态资产：web、maplibre、generator resources 以 go:embed 进入产品二进制；构建期以 sealed assets manifest（逐文件 sha256）校验；运行期 CODRIVER_WEB_DIR / MAPLIBRE_DIR / RESOURCES_DIR 可覆盖（测试/P5 对照）。构建产物不含 app/web、app/resources、app/maplibre 目录。
3. 插件：外置 plugin/ 目录；形态按 ADR-015（B2 推荐：最小 C++ shim dll/dylib/so + Go sidecar；A/C 待裁决）。插件缺失/占位语义沿用 RT-006（两平台统一 allow-missing 占位）；插件文件名、架构与 sha256 进入 manifest。
4. Piper：外置 piper/（仅打包平台；Windows 当前用系统语音、不打包 Piper）；解析/校验/冒烟规则沿用 RT-003..RT-005、RT-009。
5. 版本：单一来源为 Go 仓库根 VERSION 文件，经 -ldflags -X 注入 internal/version（VER-001/006/008）；不再使用 build/version.json，不再有 launcher.ts/installer.iss 手写常量与静默回退。
6. 安装器/防火墙/快捷方式：Inno 的 program 指向 {app}/ats-co-driver.exe（若采用 B2，同时覆盖 sidecar 生命周期）；快捷方式默认指向 {app}/ats-co-driver.exe；如提供 ATS Co-Driver.cmd 仅作兼容包装且内容见 ART-004/§13.2，不得指向 node/app；安装/卸载停止进程按 ats-co-driver.exe 精确匹配；安装树不含 node/、app/、native/、tools/。
7. 许可：THIRD-PARTY-NOTICES 采用 Go 新基线（自有 GPL + Go runtime + Go modules + MapLibre + Piper[若打包] + 插件；删除 Node/esbuild/npm 打包条目），生成/顺序/回退见 LIC-001..010；P1 notices 仅作 legacy 参考（P5 v0.2 §4.2）。
8. Linux：P6 形态 = 单 Go 二进制 + embed 资产 + 可选 plugin .so/sidecar + 可选 piper，tar.gz 便携包，无系统安装器（ART-014）。
9. 取代关系：BUN 组（esbuild TS bundle）对 Go 成品不适用（superseded；esbuild 仅 P2-W3 TS 重实现使用）；RT-001/002/011/012 中 Node 运行时/native addon 部分 superseded（Piper/签名/插件规则保留）；其余 REQ 保留，但不要求与 P1 Node 形态逐字节一致。P5 按 reports/p5-build-regression-plan.md v0.2（DIFF-GO-01..18）判定。
10. 引用：06-go-design/build-system.md（BS-01..13）、06-go-design/cli-lifecycle.md、ADR-013/ADR-015、TRACEABILITY-BUILD §12。

### 0.6 P7 发行形态回写（规范性，优先于本文 Node 时代产物描述）

> 背景：ADR-037 把产品形态定为 **headless supervisor + 单一开关**（见 06-go-design/supervisor.md），并把发行收敛为三平台标准壳（见 06-go-design/distribution.md）。本节是 REQ-BUILD 的发行形态权威；与 §1、§4、§10 的 Node 时代产物/安装器/签名描述冲突时以本节为准；原 REQ 条目保留为 legacy 证据，不逐条改写。

1. **产物矩阵（三平台，P7 发行契约）**：
   - macOS：`ats-co-driver-<version>-macos-<arch>.tar.gz`（release tarball，brew 安装源）+ 预编译 **bottle**；formula 位于自定义 tap `anyingiit/homebrew-codriver`（`Formula/ats-co-driver.rb`）。**不再发布 `.app`/zip/卸载脚本作为主产物**（原 M1–M4 对 P7 发行不适用；若保留 `.app` 仅作开发/对照，不进入 release）。
   - Windows：`ATS-Co-Driver-<version>-win-x64.zip` 为**主产物**（console-subsystem exe + sidecar + `plugin/` + LICENSE/NOTICES/README-PORTABLE/build-manifest；`installMode=portable-user`、`requiresAdmin=false`）；Inno 安装器 `ATS-Co-Driver-Setup-<version>.exe` 为**可选**增强，不是发布前置。
   - Linux：`ats-co-driver-<version>-linux-<arch>.tar.gz` + `.sha256`（同形布局：bin/、plugin/、assets/、licenses/、desktop 项、`install.sh` 用户级安装）；无系统安装器。
   - 每个 release 必须附各产物 sha256；不发布混合架构包（产品二进制按宿主架构，macOS 游戏插件 shim 为 x86_64，均须在 manifest 记录）。
2. **不签名、不公证（决策，非缺失）**：不做 Apple Developer ID 签名、不做 notarization、不做 `.app` bundle/cask；Windows 不强制 Authenticode（推荐但不要求正确性）。release CI 因此**不需要**证书或 secrets。签名/公证若引入，须新增 ADR 与 REQ 条目。
3. **macOS = Homebrew 标准二进制**：formula 从 release tarball 的 sha256 渲染，优先装**预编译 bottle**（用户无需本地编译）；安装进 `libexec` 并写 `bin/ats-co-driver` wrapper，wrapper 导出 `CODRIVER_PROGRAM_DIR` 指向 `opt/ats-co-driver/libexec`，使既有 `<ProgramDir>/plugin/ats_codriver.dylib` 查找成立；caveats 必须写明单一开关、升级/卸载前先退出应用、用户数据位置、以及 macOS 13+ App Management 授权摩擦。**不做 `brew services`**（本产品不是常驻服务）。
4. **Windows = console + portable**：console-subsystem 窗口即开关（关闭窗口 = 关闭整条链）；supervisor 以隐藏方式启动 sidecar/server 且不产生额外可见窗口，输出重定向并 tee 到 console 与既有日志；便携 zip 无需管理员（唯一可能的提权是首次把插件复制进 `Program Files` 下的游戏目录，由应用引导）。
5. **Linux = 同形 tar.gz**：用户级 `install.sh` 安装到 `~/.local/opt` 并写 `~/.local/bin` wrapper（导出 `CODRIVER_PROGRAM_DIR`）与桌面项；不写 `/usr`、不注册 systemd、不做 deb/rpm/AppImage 发行承诺。插件必须落在 `<ProgramDir>/plugin/ats_codriver.so` 以满足既有定位规则。
6. **单一开关是打包硬要求**：打包后的产物必须做到「运行一个入口即启动整条链、关闭该入口即停止整条链」——supervisor 自己拉起 sidecar 与 server、自己处理崩溃重启与优雅关闭；**不得**依赖 brew services、launchd/systemd、登录项、快捷方式脚本拼接第二个进程或托盘常驻来实现"应用在跑"。打包物必须包含 supervisor 需要的全部外置文件（sidecar、`plugin/`、可选 `piper/`），使安装后无需额外配置即可单入口运行。**入口约定**：单一开关就是无参启动 `ats-co-driver`（等价显式 `ats-co-driver supervise`）；brew wrapper、Windows 便携 README/快捷方式、Linux `install.sh` 的 wrapper 都指向该入口（写成 `supervise` 或直接不带子命令均可，二者等价）。`--legacy-launcher` 与 `--headless` 是排障/P5 回归逃生门，打包层不得把用户入口指向它们。
7. **更新与卸载**：应用**从不自更新**；升级由 `brew upgrade`（macOS）或用户替换（Windows/Linux）负责，且**要求用户先退出应用**（formula/安装器不可靠地终止运行中的应用）；卸载保留用户数据（`<HOME>`：map/voice/settings），不静默删除。
8. **发布 CI**：tag 触发的托管 runner 三平台矩阵构建二进制 + shim、按平台打包、上传产物与 sha256、并从 tarball sha256 渲染 tap formula；任一平台失败则不发布该版本（三平台同版本发布）；可复现性口径沿用 §0.5/BS-12。
9. **取代关系**：§1.1 中 M1–M4（`.app`/zip/卸载器/README-macOS）与 W2（Inno 作为必需产物）对 P7 发行 **superseded**（W2 降为可选、M1–M4 退出 release）；RT-007/008 的 macOS ad-hoc codesign 仅适用于开发/对照构建，**不是**发行要求；INS 组中 macOS 卸载脚本对 brew 发行不适用。其余 ART/LIC/VER/PIPE/CI/SEC 条目在语义上继续有效（产物名、许可、版本单源、可复现、无 secrets 等）。
10. **引用**：ADR-037；06-go-design/supervisor.md（单一开关/状态机/控制 API）、06-go-design/distribution.md（产物矩阵/布局/formula/CI/摩擦）、06-go-design/build-system.md（BS-01..14）、REQ-LAUNCH §19、`internal/build`、`internal/ci`。

## 1. REQ-BUILD-ART — 产物矩阵与文件清单

### 1.1 产物矩阵总表

| 产物 ID | 平台 | 类型 | 名称（相对输出根） | 必需 | 现状来源 |
|---|---|---|---|---|---|
| W1 | Windows x64 | 目录 | ATS Co-Driver/（便携包；Go 单二进制 + embed 资产 + 外置 plugin） | 是 | ADR-013；build-system §4.2 |
| W2 | Windows x64 | 安装器 | `ATS-Co-Driver-Setup-<version>.exe` | P6 需在 CI 产出 | I |
| M1 | macOS arm64 | 目录 | ATS Co-Driver.app/（Go 单二进制 bundle；签名后默认删除，仅 --keep-app 保留） | 可选 | ADR-013；build-system §4.3 |
| M2 | macOS arm64 | 压缩包 | `ATS-Co-Driver-<version>-macOS.zip` | 是（`--no-zip` 可跳过） | M |
| M3 | macOS | 脚本 | `Uninstall ATS Co-Driver.command` | 是 | TPL/UNS |
| M4 | macOS | 文本 | `README-macOS.txt` | 是 | TPL/RDM |
| L1 | Linux x64/arm64 | 目录+压缩包 | ats-co-driver-<version>-linux-<arch>.tar.gz（P6 形态：Go 单二进制 + embed 资产 + 可选插件/piper；无系统安装器，见 ART-014） | P6 | 新增（ADR-013；build-system §4.4） |
| DEV | 全平台 | CLI | 产品 tools 子命令（parser/generator）与构建工具 codriver-build（不随产品分发） | 是（仓库内） | ADR-013；build-system §3.3 |

### 1.2 Windows 产物

- **REQ-BUILD-ART-001** Windows 便携目录（W1）顶层对象（Go 布局，替代 Node 布局）
  - 行为：构建成功后 <out>/ATS Co-Driver/ 必须存在，且顶层仅包含：ats-co-driver.exe（必需；Go 单二进制）、plugin/（必需；ADR-015 形态：shim DLL + Go sidecar，或按最终 A/C 裁决）、codriver.ico（必需）、LICENSE.txt（必需）、THIRD-PARTY-NOTICES.txt（必需）、build-manifest.json（必需；REQ-BUILD-PIPE-011）。可选 ATS Co-Driver.cmd 仅作兼容包装，内容见 ART-004/§13.2。不得包含 node/、app/、native/、tools/、app/piper/ 等 P1 Node 目录，也不得有时间残留文件。
  - 平台差异：仅 Windows 目标；产物不依赖安装器即可运行（解压后运行 ats-co-driver.exe）。
  - 依据：ADR-013（单二进制/CLI）、ADR-015（插件 B2）、06-go-design/build-system.md §4.2；P1 B:1-17、B:85-101、B:128 为 legacy 对照证据。
  - 验收：P3 TBD-BUILD-ART-001（顶层集合 + 禁止项扫描）；P5 v0.2 P5B-W1-LAYOUT/P5B-W1-NOLEGACY；WP10 build.mjs「happy path」为 legacy 证据（P1 期望，不作为 Go 断言）。

- **REQ-BUILD-ART-002** Windows 载荷与嵌入资产布局（Go）
  - 行为：plugin/ 必须存在且按 ADR-015 放置 shim 插件与 Go sidecar（文件名/架构由最终裁决确定：Windows shim x64 DLL + Go sidecar EXE）；嵌入载荷（web/、maplibre/、generator resources）不落在文件系统，而由产品二进制 go:embed 提供，构建期以 sealed assets manifest 逐文件 sha256 校验（缺失/不符 → E_ASSET_MISSING）。图标/许可/公告/manifest 位于 W1 顶层（ART-001）。不再有 app/ 目录及其 launcher.mjs/server.mjs/tools/*.mjs/native/*.node/web/resources/maplibre 子目录。
  - 错误/边界：任一必须外置文件缺失 → 构建失败（AST-010/RT-006）；嵌入资产与 manifest 不一致 → 构建失败；不得静默跳过。
  - 依据：ADR-013（embed）、ADR-015（插件）、build-system §4.2/§5.1；P1 B:56-61、B:74-88 为 legacy 对照证据。
  - 验收：P3 TBD-BUILD-ART-002（W1 载荷 + 禁止项 + embed 清单校验）；P5 v0.2 P5B-W1-EMBED/P5B-W1-PLUGIN；WP10 build.mjs「fileEquals」为 legacy 证据。

- **REQ-BUILD-ART-003** Node runtime 取消与 Go 自包含（替代原 node/ 布局）
  - 行为：Go 成品不得包含 node/、node.exe、node/LICENSE 或任何外部 Node 运行时；产品二进制必须自包含（标准库 + 嵌入资产），仅插件与 Piper 可作为外置组件（Piper 按平台规则）。原 ART-003 的 node/ 逐字节复制要求废除；若构建输入仍存在 P1 Node 分发包（仅 P1 legacy 基线使用），Go 构建器不得读取/打包它。
  - 平台差异：Windows 使用系统语音，不打包 Piper；macOS 可选外置 Piper；Linux P6 可选。
  - 依据：ADR-013（无 Node 依赖）、build-system §1.1/§4.7；P1 B:85-87 为 legacy 对照证据（已 superseded）。
  - 验收：P3 TBD-BUILD-ART-003（禁止 node/ 与 Node 引用）；P5 v0.2 P5B-W1-NOLEGACY；WP10「portable Node.js binary copied / license copied」为 legacy 证据（P4 后不再要求）。

- **REQ-BUILD-ART-004** Windows 启动与快捷方式契约（Go）
  - 行为：安装器快捷方式默认直接指向 {app}\ats-co-driver.exe（工作目录 {app}，图标 {app}\codriver.ico；无参数启动 = launcher，行为见 ADR-013/cli-lifecycle）。便携包不要求 .cmd；如为兼容/保留窗口提供同名 ATS Co-Driver.cmd，其内容必须为以下固定文本（ASCII、CRLF、末尾一个 CRLF），且不得引用 node/app：

        @echo off
        title ATS Co-Driver
        rem Starts ATS Co-Driver. Keep this window open while you play.
        cd /d "%~dp0"
        "%~dp0ats-co-driver.exe" launcher
        if errorlevel 1 pause

  - 平台差异：仅 Windows；旧 Node 指向的 .cmd 内容（node\node.exe app\launcher.mjs）废除（DIFF-GO-09）。
  - 依据：ADR-013 D2；build-system §4.2；P1 B:90-98 为 legacy 对照证据。
  - 验收：P3 TBD-BUILD-ART-004（默认快捷方式目标 = exe；如存在 .cmd，其内容逐字节 + 不引用 node）；P5 v0.2 P5B-W1-CMD/P5B-W2-SHORTCUT；WP10「ATS Co-Driver.cmd content」为 legacy 证据（P4 后改断言）。

- **REQ-BUILD-ART-005** macOS .app bundle 顶层布局（M1，Go）
  - 行为：bundle 根名为 ATS Co-Driver.app；必须存在 Contents/Info.plist、Contents/PkgInfo、Contents/MacOS/ATS Co-Driver（Go 单二进制，0755；不再是 launcher.sh）、Contents/Resources/plugin/（ADR-015 形态）、Contents/Resources/piper/（可选）、Contents/Resources/icon.icns（图标源/sealed 图标存在时）、Contents/Resources/LICENSE.txt、Contents/Resources/THIRD-PARTY-NOTICES.txt。不得存在 Contents/Resources/node/、Contents/Resources/app/、Contents/Resources/web/、Contents/Resources/resources/、Contents/Resources/maplibre/（已 embed）。
  - 平台差异：仅 macOS arm64；插件 shim 为 x86_64（游戏 Rosetta），sidecar 架构按构建；Info.plist 见 ART-007。
  - 依据：ADR-013/015、build-system §4.3；P1 M:55-63、M:359-386 为 legacy 对照证据。
  - 验收：P3 TBD-BUILD-ART-005（bundle 顶层集合 + 禁止项 + 权限）；P5 v0.2 P5B-M1-TREE/P5B-M1-BIN/P5B-M1-PLUGIN；WP10「Finder start script…」为 legacy 证据（P4 后改断言）。

- **REQ-BUILD-ART-006** macOS 嵌入资产、插件与 Piper 布局（Go）
  - 行为：Contents/Resources/plugin/ 必须包含 ADR-015 插件产物（B2：最小 C++ shim ats_codriver.dylib（x86_64）+ Go sidecar；A/C 按裁决），并进入 build-manifest；Contents/Resources/piper/ 可选（同 RT-003..005/RT-009）；web/maplibre/resources 由二进制 embed 提供，构建期按 sealed assets manifest 校验（E_ASSET_MISSING）。不再有 Contents/Resources/app/ 与 Contents/Resources/node/。
  - 平台差异：插件 dylib 为 x86_64（Rosetta 加载）；Piper 必须 arm64（RT-004）；Go 主二进制 arm64。
  - 依据：ADR-013/015、build-system §4.3/§4.5；P1 M:183-235 为 legacy 对照证据。
  - 验收：P3 TBD-BUILD-ART-006（Resources 集合/禁止项/嵌入清单/插件形态）；P5 v0.2 P5B-M1-APP/P5B-M1-EMBED/P5B-M1-PIPER；WP10「fileEquals」为 legacy 证据。

- **REQ-BUILD-ART-007** macOS Info.plist 内容契约
  - 行为：`Contents/Info.plist` 为 XML plist（UTF-8），键值见附录 A.3；所有值中的 `__VERSION__` 必须替换为版本号（REQ-BUILD-VER-004）；生成后必须通过 `plutil -lint`。固定键：`CFBundleIdentifier=com.maxvel.codriver`、`CFBundleExecutable=ATS Co-Driver`、`LSMinimumSystemVersion=12.0`、`CFBundlePackageType=APPL`。
  - 依据：IPL:1-36、M:381、M:390。
  - 验收：WP10 `build-macos`「Info.plist version placeholders are substituted / contains the launcher version in all version fields / passes plutil -lint」；P3 `TBD-BUILD-ART-007`。

- **REQ-BUILD-ART-008** macOS PkgInfo 与主二进制入口（Go；替代 launcher.sh）
  - 行为：Contents/PkgInfo 内容恒为 APPL????（8 字节，无换行）。Contents/MacOS/ATS Co-Driver 为 Go 单二进制（launcher 默认子命令），权限 0755；不再由 launcher.sh 模板生成、不做 __VERSION__ 替换；启动/日志/错误行为见 REQ-BUILD-IN-010（ADR-013；DIFF-GO-06）。旧 launcher.sh 文件与内容要求废除。
  - 依据：ADR-013（单二进制）、build-system §4.3；P1 M:382-385、LSH:1-28 为 legacy 对照证据。
  - 验收：P3 TBD-BUILD-ART-008（PkgInfo 8 字节；主二进制存在/0755/无 launcher.sh）；P5 v0.2 P5B-M1-BIN/P5B-M1-PKGINFO；WP10「Finder start script is the launcher.sh template」为 legacy 证据（P4 后不再要求）。

- **REQ-BUILD-ART-009** macOS 图标生成
  - 行为：读取 `<repo>/build/icon/icon-1024.png`；系统 `sips` 生成 16/32/128/256/512 与各自 @2x 共 10 个 PNG（`icon_<n>x<n>[@2x].png`），再用 `iconutil -c icns` 生成 `Contents/Resources/icon.icns`；临时 `.iconset` 目录必须清理。源图缺失 → 警告 `build/icon/icon-1024.png is missing: the app has no icon`，构建继续且产物不含 `icon.icns`。
  - 依据：M:237-257、ICO。
  - 验收：WP10 `build-macos`「sips is called once per iconset entry / iconset file names / pixel sizes / iconutil writes Resources/icon.icns」+「without the icon still builds」；P3 `TBD-BUILD-ART-009`。

- **REQ-BUILD-ART-010** macOS `.zip` 产物（M2）
  - 行为：默认产出 `<out>/ATS-Co-Driver-<version>-macOS.zip`；staging 目录 `<out>/.zip-stage/ATS Co-Driver <version>/` 内含 `ATS Co-Driver.app`、`Uninstall ATS Co-Driver.command`（0755）、`README-macOS.txt`；使用 `ditto -c -k --sequesterRsrc --keepParent <stage> <zip>` 生成；打包后 staging 删除。优先 `cp -cR`（clonefile）复制 app，失败回退普通递归复制。
  - 依据：M:315-333。
  - 验收：WP10 `build-macos`「versioned .zip written / ditto zip options / ditto zips a versioned staging directory / ditto writes the versioned zip」+「falls back to a plain copy when cp -cR fails」；P3 `TBD-BUILD-ART-010`。

- **REQ-BUILD-ART-011** macOS 附带文本产物
  - 行为：`<out>/README-macOS.txt` 内容 = 模板 RDM 逐字节替换 `__VERSION__`；`<out>/Uninstall ATS Co-Driver.command` 内容 = 模板 UNS 逐字节（不替换版本），权限 0755；`<out>/.metadata_never_index` 为 0 字节文件。
  - 依据：M:398-405、M:419。
  - 验收：WP10 `build-macos`「README version placeholders are substituted / README names the versioned zip / uninstaller template copied / Spotlight marker written」；P3 `TBD-BUILD-ART-011`。

- **REQ-BUILD-ART-012** macOS 未打包 `.app` 的保留策略
  - 行为：默认构建在产出 zip 后删除 `<out>/ATS Co-Driver.app`（避免 Launchpad/Spotlight 出现第二份）；`--keep-app` 保留。删除/保留只影响 `.app` 目录，不影响 zip/uninstaller/README。
  - 依据：M:410-418。
  - 验收：WP10 `build-macos`「unpacked .app removed by default / kept the unpacked app (--keep-app)」；P3 `TBD-BUILD-ART-012`。

- **REQ-BUILD-ART-013** Windows 安装器产物（W2）
  - 行为：由 `ISCC.exe build\installer.iss` 生成 `<out>/ATS-Co-Driver-Setup-<version>.exe`（安装行为见 REQ-BUILD-IN-001..007）；编译输入必须是完整 W1 目录（`{#Dist}` = `..\dist\ATS Co-Driver`）。安装器自身不修改 W1 产物。
  - 平台差异：仅 Windows 构建机/CI Windows runner 可执行；P6 CI 必须产出（§10）。
  - 依据：I:1-45。
  - 验收：P6 `TBD-BUILD-CI-002`（CI 产物存在 + Inno 编译成功）；本地 P3 `TBD-BUILD-ART-013`（校验输入产物完整）。

- **REQ-BUILD-ART-014** Linux 便携产物（L1，P6 形态；Go）
  - 行为（P6 目标，P5 不做原/新对照）：产物为 ats-co-driver-<version>-linux-<arch>/ 目录 + 同名 .tar.gz；目录包含：ats-co-driver（Go 单二进制，0755；embed 资产）、plugin/（SCS Linux SDK 可用且 ADR-015 裁决允许时：shim .so + Go sidecar；否则按无插件构建并在 README 说明）、piper/（可选，Linux 构建/缓存）、LICENSE.txt、THIRD-PARTY-NOTICES.txt、build-manifest.json；可选 POSIX 启动脚本 ats-co-driver.sh（0755，cd 后 exec 二进制并写 XDG 状态目录日志）。不得包含 node/、app/ 或 P1 Node 形态文件。不提供系统级安装器；.desktop/AppImage/deb 属 P6 决策（§17 Q-BUILD-03）。
  - 平台差异：Linux x64/arm64；构建须在 Linux 原生主机/CI 执行（cgo/插件限制）；tar 建议固定 mtime/sort 以利可复现。
  - 依据：ADR-013（单二进制/embed）、ADR-015、build-system §4.4；master plan §2（P6 三平台矩阵）、Q-BUILD-03/04；现状无 Linux 构建脚本（本 REQ 原为 P6 新增，现按 Go 形态回写）。
  - 验收：P6 TBD-BUILD-CI-004（Linux runner 解压/启动/退出码/无系统依赖）；P3 TBD-BUILD-ART-014；P7 复用 P5 v0.2 断言裁剪。

- **REQ-BUILD-ART-015** 产物命名与路径总规则
  - 行为：`<version>` 为 SemVer（REQ-BUILD-VER-002）。含版本的名称：`ATS-Co-Driver-Setup-<version>.exe`、`ATS-Co-Driver-<version>-macOS.zip`、zip 内 staging 目录 `ATS Co-Driver <version>/`、Linux `ats-co-driver-<version>-linux-<arch>.(tar.gz|dir)`；不含版本的名称：`ATS Co-Driver/`、`ATS Co-Driver.app`、`Uninstall ATS Co-Driver.command`、`README-macOS.txt`、`codriver.ico`、`LICENSE.txt`、`THIRD-PARTY-NOTICES.txt`。zip 内条目分隔符统一 `/`。
  - 依据：B:29、M:317-320、I:32、附录 A。
  - 验收：WP10 `build.mjs`/`build-macos` 命名断言；P3 `TBD-BUILD-ART-015`。

- **REQ-BUILD-ART-016** 输出根与产物清理语义
  - 行为：Windows 目标默认 `<repo>/dist/ATS Co-Driver`（B:29）；macOS 默认输出根 `<repo>/dist`（M:53）。`--out` 可覆盖输出根。构建开始删除同名旧产物（Windows 删整个 `ATS Co-Driver/`；macOS 删 `.app`、旧 zip、旧 uninstaller、`.iconset`、`.zip-stage`）。删除失败 → 构建失败（E_IO），不继续。
  - 依据：B:36-37、M:367-372。
  - 验收：WP10 `build.mjs`「build.mjs wipes the previous output directory」；P3 `TBD-BUILD-ART-016`。

---

## 2. REQ-BUILD-BUN — TypeScript 入口打包（esbuild 规格）

> P0-004 / ADR-013 回写：Go 成品不再打包 TypeScript 入口（无 esbuild bundle；web/maplibre/resources 以 go:embed 静态提供）。本节 BUN-* 规格对 Go 成品 **superseded**，仅保留为 P2-W3 TS 重实现与 P1 legacy 证据；Go 成品以 §0.5 与 ART-001..006 为准。


### 2.1 入口表（规范性，三平台共享）

| 入口名 | 源文件（相对 SRC/..） | Windows outfile（相对产物根 app/） | macOS outfile（相对 Contents/Resources/app/） | 额外 nodePaths 目录（相对 DEPS/packages） |
|---|---|---|---|---|
| launcher | `packages/apps/codriver/launcher.ts` | `launcher.mjs` | `launcher.mjs` | （无） |
| server | `packages/apps/codriver/server.ts` | `server.mjs` | `server.mjs` | `apis/navigation` |
| parser | `packages/clis/parser/index.ts` | `tools/parser.mjs` | `tools/parser.mjs` | `clis/parser` |
| generator | `packages/clis/generator/index.ts` | `tools/generator.mjs` | `tools/generator.mjs` | `clis/generator` |

- **REQ-BUILD-BUN-001** 打包引擎与目标
  - 行为：使用 esbuild（版本由 `DEPS/node_modules/esbuild` 决定；P6 允许内置等价 bundler）。所有 bundle 的 `platform=node`、`format=esm`、`target=node24`、`bundle=true`；产物为单文件 ESM，可直接由 Node 24 运行。
  - 依据：B:32-33、B:41-53；M:149-160、M:167-179。
  - 验收：WP10 `build.mjs`「esbuild bundle=true / platform=node / format=esm / target=node24」；P3 `TBD-BUILD-BUN-001`。

- **REQ-BUILD-BUN-002** 四个入口与产物位置
  - 行为：必须恰好打包四个入口，名称/源/输出如 §2.1 表；入口顺序为 launcher、server、parser、generator（日志与许可收集依赖该顺序，但不影响产物）。Windows 与 macOS 的 outfile 相对 `app/` 相同；Linux 同 Windows。
  - 依据：B:56-71；M:161-179。
  - 验收：WP10 `build.mjs`「build.mjs calls esbuild once per entry point / esbuild entry order / esbuild output layout」；P3 `TBD-BUILD-BUN-002`。

- **REQ-BUILD-BUN-003** 公共编译选项
  - 行为：所有入口使用同一组选项：`legalComments:'none'`、`logLevel:'warning'`、`metafile:true`、`minify:false`、`sourcemap:false`；不得为单入口设置不同格式/目标。
  - 依据：B:41-53；M:150-158。
  - 验收：WP10 `build.mjs`「esbuild logLevel=warning / minify=false / sourcemap=false / metafile=true / legalComments=none」；P3 `TBD-BUILD-BUN-003`。

- **REQ-BUILD-BUN-004** workspace 别名
  - 行为：`alias` 必须为四个 workspace 包映射到本仓库源码目录：`@truckermudgeon/{base,io,map,ui}` → `<repo>/src/packages/libs/<name>`。不得解析到 DEPS 中的同名包。
  - 依据：B:40、B:43；M:148、M:152。
  - 验收：WP10 `build.mjs`/`build-macos`「esbuild aliases the workspace libraries」；P3 `TBD-BUILD-BUN-004`。

- **REQ-BUILD-BUN-005** nodePaths 解析顺序
  - 行为：每个入口的 `nodePaths` 计算为：该入口专属目录（§2.1 表）→ `DEPS/packages/libs/map/node_modules` → `DEPS/node_modules`；仅包含**实际存在**的目录（不存在则跳过，不报错）。launcher 无专属目录。
  - 依据：B:54-61；M:149。
  - 验收：WP10 `build.mjs`「launcher/server/parser/generator nodePaths: …」（4 条顺序断言）；P3 `TBD-BUILD-BUN-005`。

- **REQ-BUILD-BUN-006** external 列表
  - 行为：`external = ['bufferutil','utf-8-validate','*.node']` 对所有入口一致；native addon 以文件形式随包分发（§3），不得内联进 bundle。
  - 依据：B:45；M:154。
  - 验收：WP10 `build.mjs`「esbuild keeps native modules external」；P3 `TBD-BUILD-BUN-006`。

- **REQ-BUILD-BUN-007** ESM banner
  - 行为：每个 bundle 前置 banner（逐字节）：`import { createRequire as __codriverRequire } from 'node:module'; const require = __codriverRequire(import.meta.url);`，以支持 bundle 内的 CommonJS 依赖。
  - 依据：B:46-47；M:155-156。
  - 验收：WP10 `build.mjs`「esbuild banner defines require for CJS packages」；P3 `TBD-BUILD-BUN-007`。

- **REQ-BUILD-BUN-008** metafile 与打包包集合
  - 行为：每次 build 必须返回 metafile；构建器从 `metafile.inputs` 的路径中提取所有含 `node_modules/<pkg>/` 的包名与目录（支持 scoped 包、Windows 反斜杠路径归一化），供许可收集（REQ-BUILD-LIC-005）与 bundled packages 统计使用。同一包多次出现只计一次。
  - 依据：B:62-71；M:170-180。
  - 验收：WP10 `build.mjs`「4 bundled packages」+ 许可包排序断言；P3 `TBD-BUILD-BUN-008`。

- **REQ-BUILD-BUN-009** 构建顺序与快速失败
  - 行为：4 个入口按 BUN-002 顺序串行构建；任一入口失败立即中止整个构建（不继续复制资源/不产出最终 zip 或安装器），退出码非 0；失败信息必须包含入口名与可读原因。
  - 依据：B:63-71；M:171-179。
  - 验收：WP10 `build.mjs`「build.mjs fails when esbuild rejects a bundle」；P3 `TBD-BUILD-BUN-009`。

- **REQ-BUILD-BUN-010** DEPS 根与 esbuild 缺失错误
  - 行为：`--deps` 指定含 `package.json` 与 `node_modules/esbuild` 的目录；缺失 esbuild → 构建失败（Windows 现状为 `Cannot find module 'esbuild'`，macOS 为 `esbuild not found in …`）。P4 统一错误码 E_DEPS_MISSING 与修复提示（在 DEPS 运行 npm install 或传 `--deps`）。
  - 依据：M:364；B:32-33。
  - 验收：WP10 `build.mjs`「fails without esbuild in <deps>」、`build-macos`「without esbuild in <deps>」；P3 `TBD-BUILD-BUN-010`。

- **REQ-BUILD-BUN-011** 入口源文件缺失
  - 行为：构建器在打包前必须校验 4 个入口源文件存在；缺失 → 构建失败，错误含 `missing entry point: <abs path>` 并指出入口名（P4 统一错误码 E_ENTRY_MISSING）。
  - 依据：M:167-169；B:63-64。
  - 验收：WP10 `build-macos`「without the launcher entry point」；P3 `TBD-BUILD-BUN-011`。

- **REQ-BUILD-BUN-012** bundle 大小日志
  - 行为：每个入口完成后输出 `bundled <name>: <MB> MB`（1 位小数，MB=1e6 字节）；必须含入口名与大小。
  - 依据：B:70；M:178。
  - 验收：WP10 `build.mjs`「build.mjs reports the launcher/server/parser/generator bundle size」；P3 `TBD-BUILD-BUN-012`。

- **REQ-BUILD-BUN-013** bundler 可替换接口
  - 行为：P4/P6 必须把打包能力抽象为 `Bundler` 接口（05-interfaces/build.ts §3），允许 (a) 外部 esbuild 适配器（P4）与 (b) 纯 Go 等价实现（P6）两种实现；两者产物必须满足 BUN-001..012，字节差异须登记（C-02/C-05）。
  - 依据：C-01/C-05、master plan §2 P6。
  - 验收：P4 接口一致性测试 `TBD-BUILD-BUN-013`；P6 CI。

- **REQ-BUILD-BUN-014** 开发工具 bundle 的 define 规则
  - 行为：`build/site-scenes.mjs` 额外传 `define: {'import.meta.dirname': JSON.stringify(<repo>/build/site-scenes)}`；`build/showcase.mjs` 不传 define。两者均 target=node24、banner 同 BUN-007、outfile 为 `<repo>/build/out/<name>.mjs`（见 §9）。
  - 依据：SCENES:16-20、SHOW:12-19。
  - 验收：WP10 `showcase-site-scenes`「import.meta.dirname points at build/site-scenes」；P3 `TBD-BUILD-BUN-014`。


---

## 3. REQ-BUILD-AST — 资源与载荷复制规则

> P0-004 / ADR-013 回写：Go 成品不复制 Node runtime、native addon，也不再把 web/maplibre/resources 作为 app/ 目录复制（改为二进制 go:embed，见 §0.5/ART-002/ART-006）。本节中 Node 相关目标路径（node/、app/web、app/maplibre、app/resources、native/）与 esbuild 产物复制 **superseded**，仅作 P1 legacy 证据；plugin/piper/icon/LICENSE/权限规则保留并按 Go 布局更新目标路径。


### 3.1 复制清单（三平台共享来源；目标路径为相对 app/ 或运行时根）

| 规则 ID | 来源 | 目标 | 类型 | 必需 | 过滤/条件 |
|---|---|---|---|---|---|
| web | `SRC/packages/apps/codriver/web` | `app/web/` | 目录递归 | 是 | 现状 filter 恒真（DEF-D9）：全部文件（含 demo.js）复制 |
| resources | `SRC/packages/clis/generator/resources` | `app/resources/` | 目录递归 | 是 | 无 |
| maplibre | `DEPS/node_modules/maplibre-gl/dist/` | `app/maplibre/` | 2 个文件 | 是 | 仅 `maplibre-gl.js`、`maplibre-gl.css` |
| native | `DEPS/packages/clis/parser/build/Release/` | `app/native/` | 2 个文件 | 是 | `cityhash.node`、`gdeflate.node` |
| plugin-win | `<repo>/build/out/ats_codriver.dll` | `app/plugin/ats_codriver.dll` | 文件 | 是（或占位） | 见 RT-006 |
| plugin-mac | `<repo>/build/out/ats_codriver.dylib` | `app/plugin/ats_codriver.dylib` | 文件 | 是（或占位） | 见 RT-006 |
| piper | `--piper` 目录 | `app/piper/` | 目录递归 | 条件 | 排除 `libtashkeel_model.ort`、`pkgconfig`；不可用则不复制（RT-003/005） |
| node-win | `--node/node.exe` + LICENSE | `node/` | 文件 | 是 | 无 |
| node-mac | `--node/bin/node` + LICENSE | `Contents/Resources/node/` | 文件 | 是 | chmod 0755 |
| icon-win | `<repo>/build/icon/codriver.ico` | `codriver.ico` | 文件 | 是 | 无 |
| license | `LIC` | `LICENSE.txt`（根/Resources） | 文件 | 是 | 逐字节 |

- **REQ-BUILD-AST-001** web 静态资产复制
  - 行为：递归复制 `SRC/packages/apps/codriver/web` 全部文件与子目录到 `app/web/`，保持相对路径与文件内容；不写额外文件。目标目录已存在时先清空（REQ-BUILD-ART-016）。
  - 依据：B:75；M:184-186。
  - 验收：WP10 `build.mjs`「web assets copied / web demo.js is copied / web subdirectories copied」；P3 `TBD-BUILD-AST-001`。

- **REQ-BUILD-AST-002** generator 资源复制
  - 行为：递归复制 `SRC/packages/clis/generator/resources` 到 `app/resources/`（含子目录与图标/JSON/GeoJSON 参考数据），内容逐字节一致。
  - 依据：B:77；M:188-190。
  - 验收：WP10 `build.mjs`「generator resources copied / generator resources subdirectories copied」；P3 `TBD-BUILD-AST-002`。

- **REQ-BUILD-AST-003** MapLibre 运行时复制
  - 行为：仅复制 `DEPS/node_modules/maplibre-gl/dist/maplibre-gl.js` 与 `maplibre-gl.css` 到 `app/maplibre/`；缺失任一 → 构建失败，错误包含缺失文件绝对路径。
  - 依据：B:78-79；M:192-197。
  - 验收：WP10 `build.mjs`「maplibre js/css copied from deps」+「fails without the MapLibre dist files」；P3 `TBD-BUILD-AST-003`。

- **REQ-BUILD-AST-004** native addon 复制
  - 行为：复制 `cityhash.node`、`gdeflate.node` 从 `DEPS/packages/clis/parser/build/Release/` 到 `app/native/`；缺失任一 → 构建失败，错误包含文件名与提示（先构建 parser addons）。
  - 依据：B:80-81；M:199-204。
  - 验收：WP10 `build.mjs`「cityhash/gdeflate native addon copied / fails without the native addons」；P3 `TBD-BUILD-AST-004`。

- **REQ-BUILD-AST-005** 游戏插件复制
  - 行为：Windows 从 `<repo>/build/out/ats_codriver.dll`、macOS 从 `<repo>/build/out/ats_codriver.dylib` 复制到 `app/plugin/` 同名文件，逐字节一致。插件来源固定于仓库 `build/out`（P6 可新增 `--plugin`，见 §17）。缺失语义见 REQ-BUILD-RT-006。
  - 依据：B:83；M:206-217。
  - 验收：WP10 `build.mjs`「game plugin copied」、`build-macos`「game plugin copied」；P3 `TBD-BUILD-AST-005`。

- **REQ-BUILD-AST-006** Piper 运行时复制与排除
  - 行为：Piper 可用时（RT-003）递归复制 `--piper` 目录到 `app/piper/`；排除文件名以 `libtashkeel_model.ort` 结尾的文件与名为 `pkgconfig` 的目录；其余文件（piper、espeak-ng-data/、*.dylib、LICENSE.md）必须完整保留。不可用时 `app/piper/` 不存在。
  - 依据：B:84；M:219-223。
  - 验收：WP10 `build.mjs`「Piper runtime copied / license copied / Arabic tashkeel model is filtered out / pkgconfig is filtered out」；P3 `TBD-BUILD-AST-006`。

- **REQ-BUILD-AST-007** Node 运行时复制与权限
  - 行为：Windows 复制 `node.exe` 与 `LICENSE` 到 `node/`；macOS 复制 `bin/node` 到 `Contents/Resources/node/node` 并 chmod 0755，`LICENSE` 存在则复制。缺失 Node 二进制 → 构建失败（RT-002）。
  - 依据：B:85-87；M:226-231。
  - 验收：WP10 `build.mjs`「portable Node.js binary copied / license copied」、`build-macos`「portable Node.js binary copied / is executable」；P3 `TBD-BUILD-AST-007`。

- **REQ-BUILD-AST-008** 平台图标资产
  - 行为：Windows 安装器/快捷方式图标 = `ICO/codriver.ico` 复制为产物根 `codriver.ico`；macOS 图标由 `ICO/icon-1024.png` 经 sips/iconutil 生成 `icon.icns`（ART-009）；Linux 图标为 P6 决策（§17 Q-BUILD-03）。
  - 依据：B:88；M:237-257。
  - 验收：WP10 `build.mjs`「installer icon copied」、`build-macos` 图标断言；P3 `TBD-BUILD-AST-008`。

- **REQ-BUILD-AST-009** GPL 许可证复制
  - 行为：`LIC` 逐字节复制为 Windows 产物根 `LICENSE.txt` / macOS `Contents/Resources/LICENSE.txt`；缺失 `LIC` → 构建失败。
  - 依据：B:101；M:260。
  - 验收：WP10 `build.mjs`「licence copied to the output root」、`build-macos`「licence copied to Resources」；P3 `TBD-BUILD-AST-009`。

- **REQ-BUILD-AST-010** 必需资源缺失的统一错误语义
  - 行为：任何“必需”规则来源缺失 → 构建在 copy-assets 阶段失败，退出码 1，输出含缺失路径与修复提示（如 `run npm install in <DEPS>`、`build the parser addons first`、`make -C src/plugin`）；不得继续执行签名/打包，不得产出最终 zip/安装器。
  - 依据：B:74-88；M:183-235。
  - 验收：WP10 `build.mjs` 9 条缺失失败断言 + `build-macos` 5 条缺失失败断言；P3 `TBD-BUILD-AST-010`。

- **REQ-BUILD-AST-011** 文件模式与符号链接
  - 行为：可执行文件（macOS node、bundle 启动脚本、uninstaller、piper）必须 0755；普通文件至少可读；复制目录时符号链接按来源保留语义。P6 实现必须显式声明 link 策略并在 build manifest 记录（PIPE-011）。
  - 依据：B:74；M:80、226-231、384-385、400-401。
  - 验收：WP10 `build-macos` 权限断言 + `shell-uninstall` 卸载器 0755；P3 `TBD-BUILD-AST-011`。

- **REQ-BUILD-AST-012** demo.js 是否随包发布（P2 需决策）
  - 行为（现状）：web 复制 filter 恒真，`demo.js` 进入产物 `app/web/demo.js`。P2 决策：保留（默认，现状）或排除；无论哪种都必须以显式规则+测试固化，不得保留恒真 filter（DEF-D9）。
  - 依据：B:75（`f => !/demo\.js$/.test(f) || true`）、DEF-D9。
  - 验收：WP10 `build.mjs`「web demo.js is copied (filter is effectively a no-op)」；P2 决策后 P3 更新断言。


---

## 4. REQ-BUILD-LIC — 许可证与 THIRD-PARTY-NOTICES 生成（Go 基线）

> P0-004 / ADR-013 回写：Go 成品不打包 Node/esbuild/npm 包，notices 以 Go 版新合规基线为准（P5 v0.2 §4.2 已批准）。P1 notices 仅作 legacy 参考与删除项核对；条目版本/文本来源必须是“被打包对象”（Go toolchain、go.mod/go.sum、sealed assets manifest、piper 目录），不得来自构建机环境。

### 4.1 格式（规范性）

通知文件路径：Windows 产物根 THIRD-PARTY-NOTICES.txt；macOS Contents/Resources/THIRD-PARTY-NOTICES.txt；Linux 产物根。UTF-8、无 BOM、LF 换行、文件末尾一个换行。结构：标题 + 固定声明段 + 条目序列；条目由 78 个连字符分隔行 + 标题行 <name>[ <version>] — <license> + 空行 + 许可文本/回退文本 + 空行组成。标题分隔符统一使用 ASCII hyphen（P1 Windows em dash/macOS hyphen 差异由本基线统一，Q-BUILD-07）。

- **REQ-BUILD-LIC-001** 文件骨架与条目标题（Go）
  - 行为：标题统一为 ATS Co-Driver - third-party software notices；声明段保留 P1 固定声明（GPL、上游 maps、SCS 商标、无游戏数据、Piper 语音下载、resources 来源；节点条目措辞按 Go 成品调整，不再声明 Node 运行时）。条目顺序见 LIC-008；末尾一个换行。
  - 依据：ADR-013（无 Node）、build-system §5.2；P1 B:102-128、M:268-299 为 legacy 参考。
  - 验收：P3 TBD-BUILD-LIC-001（标题/分隔线/顺序/末尾换行）；P5 v0.2 P5B-LIC-NOTICES；WP10 两平台 notices 断言为 legacy 证据。

- **REQ-BUILD-LIC-002** Go 运行时与标准库条目（替代原 Node.js 条目）
  - 行为：条目名 Go，版本取构建产品二进制所用的 Go toolchain 版本（与 runtime.Version()/go version 一致），许可标识 BSD-3-Clause；文本取该 Go toolchain 的 LICENSE 全文（或前 4000 字符 + 提示）。不得使用构建机任意 PATH 中的其它 Go 版本；版本须与 build manifest 的 toolchain.goVersion 一致。
  - 依据：ADR-013、build-system §5.2；P1 B:120 / M:282-283（DEF-D7 的等价要求）。
  - 验收：P3 TBD-BUILD-LIC-002（版本=B 且非构建机其他版本 fixture）；P5 v0.2 P5B-LIC-NOTICES。

- **REQ-BUILD-LIC-003** Piper 条目（仅打包平台）
  - 行为：打包 Piper 时（macOS 等）：条目 Piper (rhasspy/piper) 1.2.0, built from source — MIT，文本取 piper/LICENSE.md；piper-phonemize/eSpeak NG/ONNX Runtime 固定条目（1.2.0/1.52.0/1.14.1）同 P1。不打包 Piper（Windows 当前；或 --no-piper）时不出现这些条目。Linux P6 视是否打包。
  - 依据：M:284-289；ADR-013/015；P1 行为保留。
  - 验收：P3 TBD-BUILD-LIC-003（打包/未打包两 fixture）；P5 v0.2 P5B-LIC-NOTICES/P5B-M1-PIPER。

- **REQ-BUILD-LIC-004** MapLibre 条目
  - 行为：条目 MapLibre GL JS <version> — BSD-3-Clause；版本与许可文本来源为 sealed assets manifest（maplibre 资产，当前 5.18.0），不再从 DEPS/node_modules 读取；资产缺失/许可文本缺失 → 警告并省略条目（W_LICENSE_FALLBACK），但构建继续；不得静默丢失且 manifest 记录警告。
  - 依据：ADR-013（embed 资产）；build-system §5.1/§5.2；P1 B:122、M:290-293 为 legacy 参考。
  - 验收：P3 TBD-BUILD-LIC-004（manifest 版本/缺失回退）；P5 v0.2 P5B-LIC-ASSETS。

- **REQ-BUILD-LIC-005** Go modules 条目收集（替代 bundled packages）
  - 行为：从 go list -m -json all（依据 go.mod/go.sum，含替换）收集全部模块，按模块路径升序排序，每模块一条；版本取模块版本（replace 目录则记 require 版本并标注 replace）；许可文本按 LIC-006 在模块缓存目录查找；同一模块只出现一次。不得从构建机全局模块缓存中选取未进入 go.sum 的模块。
  - 依据：ADR-013、build-system §5.2；P1 B:62-69、B:123-127（原 esbuild metafile 收集）为 legacy 参考。
  - 验收：P3 TBD-BUILD-LIC-005（模块清单/排序/去重/replace）；P5 v0.2 P5B-LIC-NOTICES。

- **REQ-BUILD-LIC-006** 许可文本查找顺序
  - 行为：在模块/运行时目录依次查找文件名（区分大小写，取第一个命中）：LICENSE、LICENSE.md、LICENSE.txt、license、LICENCE、COPYING；返回文件内容 trim 后文本；未命中 → LIC-007。
  - 依据：P1 B:115-118、M:261-267 行为保留（来源对象改为 Go modules/piper 目录）。
  - 验收：P3 TBD-BUILD-LIC-006（COPYING 命中）；P5 v0.2 P5B-LIC-FALLBACK。

- **REQ-BUILD-LIC-007** 缺失许可字段/文本的回退文案
  - 行为：模块无许可声明 → 标题许可部分为 see module；文本缺失 → (license text not included in the module)；条目本身必须出现，不得静默丢弃；同时产生 W_LICENSE_FALLBACK 警告。
  - 依据：P1 B:119、B:125-126、M:296-297 行为保留（对象改为 Go modules）。
  - 验收：P3 TBD-BUILD-LIC-007；P5 v0.2 P5B-LIC-FALLBACK。

- **REQ-BUILD-LIC-008** 固定条目与排序（Go 基线）
  - 行为：固定顺序：① Go 运行时/标准库 ② Go modules（按模块路径升序）③ MapLibre（若资产存在）④ Piper 及 piper-phonemize/eSpeak NG/ONNX Runtime（仅打包 Piper 时）⑤ 数据/图标来源声明（Natural Earth 等）。Node.js/esbuild/bundled npm packages 条目不得出现。
  - 依据：ADR-013、build-system §5.2；P1 M:284-289、B:120-122 为 legacy 参考。
  - 验收：P3 TBD-BUILD-LIC-008（顺序/删除项反向清单）；P5 v0.2 P5B-LIC-NOTICES/P5B-LIC-REMOVED。

- **REQ-BUILD-LIC-009** 编码与幂等
  - 行为：同输入两次构建的 notices 必须逐字节一致（无时间戳/随机 id），LF、末尾一个换行；长文本截断规则同 LIC-002。
  - 依据：C-02；build-system §7；P1 B:128、M:299 行为保留。
  - 验收：P6 TBD-BUILD-CI-009；P3 TBD-BUILD-LIC-009；P5 v0.2 两次构建 notices 一致。

- **REQ-BUILD-LIC-010** 版本来源回归防护
  - 行为：所有许可条目的版本必须来自被打包对象或固定常量（Go toolchain 版本、go.mod/go.sum 模块版本、assets manifest 版本、piper 目录版本），禁止来自构建机环境；build manifest 记录这些输入版本（PIPE-011）；测试必须覆盖“构建机与打包版本不同”的等价场景。
  - 依据：P1 B:120、M:283、DEF-D7 的泛化；ADR-013。
  - 验收：P3 TBD-BUILD-LIC-002 版本对照；P5 v0.2 版本/许可对照。

## 5. REQ-BUILD-VER — 版本号单源（Go：VERSION + -ldflags）

> 现状（DEF-D1，P1 legacy）：版本至少 3 处手写/回退（launcher.ts、installer.iss、build-macos.mjs）；P4 Go 成品按 ADR-013 收敛为 Go 仓库根 VERSION 单源，经 -ldflags -X 注入 internal/version；不采用 build/version.json，不再从 launcher.ts/iss 正则提取，不允许静默回退。

- **REQ-BUILD-VER-001** 版本唯一定义位置（Go）
  - 行为：Go 仓库根 VERSION 纯文本文件（一行 SemVer）为唯一来源；构建工具、安装器模板渲染、Info.plist/README 模板、zip/stage/linux 名、build-manifest、产品 --version 与 setup 状态全部从该值派生；源码/模板不得存在第二个手写版本常量；installer.iss 不再含手写 #define AppVersion（由构建器生成/渲染）。
  - 依据：ADR-013 D12、build-system §6.1；DEF-D1。
  - 验收：P4 评审项（无第二版本字面量）；P3 TBD-BUILD-VER-001；P5 v0.2 P5B-VER-SOURCE。

- **REQ-BUILD-VER-002** SemVer 格式校验
  - 行为：版本必须匹配 MAJOR.MINOR.PATCH（允许可选 pre-release/build 后缀，字符集 [0-9A-Za-z.-]）；非法/缺失 → 构建失败，退出码 1，错误 E_VERSION_INVALID/E_VERSION_MISSING（含来源与值）；不允许自动修复或回退。
  - 依据：DEF-D1；build-system §3.3/§6.1。
  - 验收：P3 TBD-BUILD-VER-002（缺失/非法 fixture）；P5 v0.2 P5B-VER-FAIL。

- **REQ-BUILD-VER-003** Windows 侧派生值
  - 行为：Inno Setup 的 AppVersion、AppVerName、OutputBaseFilename=ATS-Co-Driver-Setup-<version> 由构建器用 VERSION 渲染/生成 .iss；AppId={{6B0C7E52-3D2F-4C8E-9C1E-0D5A1C0D7A11} 固定不随版本变化（升级安装依赖）。
  - 依据：I:14/18-22/32；ADR-013、build-system §6.1。
  - 验收：P3 TBD-BUILD-VER-003（生成 iss 文本断言）；P5 v0.2 P5B-VER-WIN；P6 CI 安装器文件名断言。

- **REQ-BUILD-VER-004** macOS/文本侧派生值
  - 行为：Info.plist 3 处 __VERSION__（CFBundleShortVersionString、CFBundleVersion、NSHumanReadableCopyright）与 README 中 zip 文件名处全部替换为 VERSION；zip 名与 staging 目录名使用 VERSION；替换后产物不得残留 __VERSION__。
  - 依据：IPL:22-24/34、RDM:15、build-system §6.1。
  - 验收：P3 TBD-BUILD-VER-004；P5 v0.2 P5B-VER-MAC/P5B-VER-ZIP。

- **REQ-BUILD-VER-005** 全部含版本文本/名称清单（Go）
  - 行为：必须使用 VERSION 的位置：产品二进制 internal/version（ldflags）；--version/version 输出；setup 状态 version；生成/渲染的 installer.iss（AppVersion/AppVerName/OutputBaseFilename）；Info.plist 3 处；README zip 名；zip 名与 staging 目录；Linux 产物名；build-manifest.json version。旧 P1 的 I:14、M:93-102 手写来源废除（仅 legacy 参考）。
  - 依据：ADR-013、build-system §6.1；P1 VER 依据为 legacy。
  - 验收：P3 TBD-BUILD-VER-005（逐项断言）；P5 v0.2 P5B-VER-*。

- **REQ-BUILD-VER-006** 版本注入到产品/launcher（跨域）
  - 行为：构建器以 -ldflags -X 将 VERSION/commit 注入 internal/version；launcher/setup 状态与 map stamp.json 的 builder 字段使用注入值（REQ-LAUNCH 引用）；不得在 Go 源码中维护手写版本常量；不在构建时改写源码。
  - 依据：ADR-013 D12、build-system §6.1；P1 launcher.ts:36 为 legacy。
  - 验收：P3 TBD-BUILD-VER-006；P5 v0.2 P5B-VER-CLI/P5B-VER-XREF。

- **REQ-BUILD-VER-007** 缺失/非法版本必须失败（禁止静默回退）
  - 行为：删除 VERSION 或写坏格式 → 构建失败并给出修复提示（E_VERSION_MISSING/E_VERSION_INVALID）；不得回退 1.0.4 继续产出；Windows/macOS/Linux 行为一致。
  - 依据：M:93-102（DEF-D1）；build-system §6.1。
  - 验收：P3 TBD-BUILD-VER-007（删除/写坏 VERSION → 非零 + 错误信息）；P5 v0.2 P5B-VER-FAIL；P1-WP10「falls back to version 1.0.4」仅记录旧行为。

- **REQ-BUILD-VER-008** 构建元数据注入（manifest 版本字段）
  - 行为：产物含 build-manifest.json（PIPE-011），version 与 VERSION 一致，可选 commit（git HEAD 短 hash）/builtAt（ISO8601 UTC）；manifest 是 P5 版本一致性对照的权威依据；builtAt/commit 允许在 P5 对照中登记差异。
  - 依据：C-02、build-system §6.2；新增（P1 无 manifest）。
  - 验收：P6 TBD-BUILD-CI-009；P3 TBD-BUILD-VER-008；P5 v0.2 P5B-W1-MANIFEST。

- **REQ-BUILD-VER-009** 版本来源的测试固定
  - 行为：P1 的版本断言（从 launcher.ts fixture 推导）在 P4 后改为对 VERSION 单一来源的断言；任何测试不得依赖旧静默回退值 1.0.4；旧断言保留为 legacy 记录但不作为 Go 门禁。
  - 依据：WP10 build-macos case；DEF-D1；build-system §6.1。
  - 验收：P3 测试改造记录；P4 评审项；P5 v0.2 版本 case。

## 6. REQ-BUILD-RT — 运行时载荷规则（Node / Piper / 插件 / 签名）

> P0-004 / ADR-013 回写：Go 成品不打包 Node 运行时与 native addon（RT-001/002/011/012 的 Node 部分 superseded；Node 行仅作 P1 legacy 矩阵）。插件形态按 ADR-015（B2）、Piper/签名规则（RT-003..005/007..009）保留；Go Node-free 形态见 §0.5。


### 6.1 平台运行时矩阵

| 运行时 | Windows x64 | macOS arm64 | Linux（P6） |
|---|---|---|---|
| Node.js | `node/node.exe`（PE x64，必需） | `Contents/Resources/node/node`（Mach-O arm64，必需） | `node/node`（ELF，必需） |
| Piper | 不打包（用系统语音） | 可选（RT-003..005） | P6：可选（Linux 构建脚本需新增） |
| 游戏插件 | `ats_codriver.dll` x64（必需或占位） | `ats_codriver.dylib` x86_64（必需或占位） | `ats_codriver.so`（P6 决策） |
| native addon | `*.node`（2 个，必需） | `*.node`（2 个，必需） | `*.node`（2 个，按 arch） |
| 签名 | 无 | ad-hoc（RT-007） | 无 |

- **REQ-BUILD-RT-001** Node 运行时架构校验（macOS）
  - 行为：macOS 复制 Node 后执行 `file -b <node>`；输出不含 `arm64` → 输出警告 `bundled Node.js is not arm64: <type>`（W_NODE_NOT_ARM64），构建继续。Windows 现状不校验（P6 要求校验 PE x64，见 RT-011）。
  - 依据：M:232-234。
  - 验收：WP10 `build-macos`「node not arm64 is only a warning」；P3 `TBD-BUILD-RT-001`。

- **REQ-BUILD-RT-002** Node 运行时必需
  - 行为：`--node` 目录缺少目标二进制（Windows `node.exe` / macOS `bin/node` / Linux `bin/node`）→ 构建失败，退出码 1，错误含 `missing bundled Node.js: <path>` 与 `Pass --node <node-distribution-dir>` 提示（E_NODE_RUNTIME_MISSING）。
  - 依据：B:86；M:227、M:365。
  - 验收：WP10 `build.mjs`「fails without the portable Node.js binary」、`build-macos`「without the portable Node.js」；P3 `TBD-BUILD-RT-002`。

- **REQ-BUILD-RT-003** Piper 解析顺序（macOS）
  - 行为：按顺序决策：
    1. `--no-piper`：跳过 Piper（note `Piper skipped (--no-piper)`），产物无 `app/piper`，notices 用回退条目（LIC-003）。
    2. 显式 `--piper <dir>`：校验该目录（RT-004）；不通过 → **直接失败**（E_PIPER_INVALID，不尝试构建、不降级）。
    3. 默认目录 `<repo>/build/tools/piper-mac` 校验通过 → 使用（note `using cached Piper: <dir>`）。
    4. 默认目录不可用且允许构建（未传 `--no-piper-build`）→ 执行一次 `bash build/macos/build-piper.sh`；成功且复检通过 → 使用（note 构建提示）；失败 → 警告 `Piper source build failed (exit N)`。
    5. 最终不可用 → 警告 `Piper is not available (<problem>); the app will use the macOS system voice ("say")`（W_PIPER_UNAVAILABLE），构建继续、产物无 Piper。
  - 依据：M:127-144。
  - 验收：WP10 `build-macos`「auto-builds Piper when it is missing / continues when the Piper build fails / --no-piper-build warns / --no-piper bundles no Piper」；P3 `TBD-BUILD-RT-003`。

- **REQ-BUILD-RT-004** Piper 有效性判定规则
  - 行为：目录必须同时满足（按序检查，返回第一个失败原因）：
    1. `<dir>/piper` 存在；
    2. `<dir>/espeak-ng-data` 存在；
    3. `file -b piper` 输出包含 `Mach-O`（否则 `piper is not a Mach-O executable`）；
    4. 输出包含 `arm64`（否则 `piper is not arm64 (<type>)`）；
    5. `otool -L piper` 成功（否则 `cannot read piper dependencies`）；
    6. 每个 `@rpath/<dep>` 依赖都存在于 `<dir>/<dep>`（否则 `missing <dep>`）。
  - 依据：M:107-125。
  - 验收：WP10 `build-macos` 6 条 `--piper` 拒绝断言；P3 `TBD-BUILD-RT-004`。

- **REQ-BUILD-RT-005** Piper 相关 CLI 语义
  - 行为：`--piper <dir>` 显式指定目录；`--no-piper` 完全跳过；`--no-piper-build` 禁止自动运行 build-piper.sh（仍允许使用缓存）；`--piper` 与 `--no-piper` 同时给出时以 `--no-piper` 优先（现状 M:128 直接返回）。默认目录 = `<repo>/build/tools/piper-mac`。
  - 依据：M:127-144、M:52。
  - 验收：WP10 `build-macos` 各 flag case；P3 `TBD-BUILD-RT-005`。

- **REQ-BUILD-RT-006** 游戏插件缺失语义
  - 行为：默认插件缺失 → 构建失败，退出码 1，错误含 `missing game plugin: <path>` + `Build it first (make -C src/plugin)` + `--allow-missing-plugin` 提示（E_PLUGIN_MISSING）。传 `--allow-missing-plugin` → 写占位文件到目标插件路径（现状内容两行：`PLACEHOLDER - build src/plugin first (make -C src/plugin)` + 换行），输出警告 `<path> is missing: using a placeholder (the game plugin will not load).`（W_PLUGIN_PLACEHOLDER），构建继续。
  - 依据：M:206-217；B:83（Windows 无占位分支——P4 统一 Windows/macOS 行为）。
  - 验收：WP10 `build-macos`「--allow-missing-plugin / without the game plugin」；P3 `TBD-BUILD-RT-006`。

- **REQ-BUILD-RT-007** macOS ad-hoc 签名流程
  - 行为：签名顺序为：
    1. 遍历 bundle 内全部非符号链接文件，对 `file` 判定为 Mach-O 的每个文件执行 `codesign --force --sign - <file>`；全部成功输出 note `signed N Mach-O files`；任一失败 → 构建失败（E_SIGNING_FAILED，消息含文件路径与 codesign 输出）。
    2. `codesign --force --deep --sign - <app>`。
    3. `codesign --verify --deep --strict --verbose=2 <app>`；失败 → 构建失败（E_VERIFY_FAILED）。
    4. 成功输出 `codesign -v --deep --strict: OK`。
  - 依据：M:302-313。
  - 验收：WP10 `build-macos`「signed 5 Mach-O files / codesign -v --deep --strict: OK / codesign failure / codesign --verify failure」；P3 `TBD-BUILD-RT-007`。

- **REQ-BUILD-RT-008** 签名策略与公证边界
  - 行为：Windows 产物不签名（Inno exe 依赖 SmartScreen 提示）；macOS 仅 ad-hoc 签名（`-`），不使用 Developer ID、不公证；用户首次启动的 Gatekeeper 处理写入 README（INS-009）；Linux 无签名。build manifest 记录签名状态（signed: true/false, identity: "-"）。
  - 依据：M:302-313；RDM:17-19；I（无签名配置）。
  - 验收：P3 `TBD-BUILD-RT-008`；P6 CI 记录签名策略。

- **REQ-BUILD-RT-009** 打包后 Piper 冒烟
  - 行为：若产物含 Piper，构建最后执行 `<app>/piper/piper --help`：成功 → note `bundled piper: runs`；失败 → 警告 `bundled piper does not run: <first line>`（W_PIPER_NOT_RUNNING），构建继续。
  - 依据：M:392-396。
  - 验收：WP10 `build-macos`「bundled piper: runs / bundled piper does not run」；P3 `TBD-BUILD-RT-009`。

- **REQ-BUILD-RT-010** 插件二进制架构期望
  - 行为：macOS 插件必须为 x86_64（游戏 Rosetta 加载；构建器不强制校验，P6 要求校验并警告/失败策略见 §17 Q-BUILD-05）；Windows 插件必须 x64。build manifest 记录插件 sha256 与 file 类型。
  - 依据：M:206-211（注释）；REQ-PLAT CLEANUP-001；P6。
  - 验收：P6 `TBD-BUILD-CI-002/003`（插件构建产物架构）；P3 `TBD-BUILD-RT-010`。

- **REQ-BUILD-RT-011** Windows/Linux 运行时格式校验（P6）
  - 行为：P6 对 Windows 的 `node.exe` 校验 PE x64、Linux 的 `node` 校验 ELF 且架构匹配；不匹配 → 警告（与 macOS 一致，不阻断）或按 §17 决策失败。
  - 依据：RT-001 现状仅 macOS；master plan §2 P6。
  - 验收：P6 `TBD-BUILD-CI-004`；P3 `TBD-BUILD-RT-011`。

- **REQ-BUILD-RT-012** 运行时元数据进入 manifest
  - 行为：build manifest 必须记录：node 版本与架构、piper 状态（version/present/source=cached|built|none）、plugin sha256 与 file 类型、native addons sha256、maplibre 版本；用于 P5 对照与可复现性（PIPE-011/CI-009）。
  - 依据：C-02；新增。
  - 验收：P6 `TBD-BUILD-CI-009`；P3 `TBD-BUILD-RT-012`。

---

## 7. REQ-BUILD-IN — 安装与卸载行为

### 7.1 Windows（Inno Setup）

- **REQ-BUILD-IN-001** 安装器元数据
  - 行为：`AppId={{6B0C7E52-3D2F-4C8E-9C1E-0D5A1C0D7A11}`；`AppName=ATS Co-Driver`；`AppVersion=<version>`；`AppVerName=ATS Co-Driver <version>`；`AppPublisher=ATS Co-Driver`；`AppComments=Free tablet GPS & dashboard for American Truck Simulator. Not affiliated with SCS Software.`；`DefaultDirName={autopf}\ATS Co-Driver`；`DisableProgramGroupPage=yes`；`PrivilegesRequired=admin`；`ArchitecturesAllowed=x64compatible`；`ArchitecturesInstallIn64BitMode=x64compatible`；`MinVersion=10.0`（Windows 10+）；`OutputDir=..\dist`；`OutputBaseFilename=ATS-Co-Driver-Setup-<version>`；`SetupIconFile={#Dist}\codriver.ico`；`UninstallDisplayIcon={app}\codriver.ico`；`UninstallDisplayName=ATS Co-Driver`；`Compression=lzma2/ultra64`；`SolidCompression=yes`；`WizardStyle=modern`；`CloseApplications=no`。
  - 依据：I:13-39。
  - 验收：P3 `TBD-BUILD-IN-001`（生成的 iss 逐键断言）；P6 CI 安装器属性检查。

- **REQ-BUILD-IN-002** 安装文件与目录
  - 行为：把 W1 `dist/ATS Co-Driver/*` 递归安装到 `{app}`（`ignoreversion recursesubdirs createallsubdirs`）；不得安装源码/测试/其他 dist 内容。
  - 依据：I:44-45。
  - 验收：P6 CI 安装后目录对照（REQ-BUILD-CI-002）；P3 `TBD-BUILD-IN-002`。

- **REQ-BUILD-IN-003** 快捷方式与安装后动作（Go）
  - 行为：开始菜单快捷方式 {autoprograms}\ATS Co-Driver → {app}\ats-co-driver.exe（工作目录 {app}，图标 {app}\codriver.ico，注释固定）；可选桌面快捷方式（Task desktopicon，描述 Create a &desktop shortcut）；安装完成后可勾选立即启动（postinstall nowait skipifsilent shellexec）。快捷方式不得指向 node/app/.mjs（DIFF-GO-09）。
  - 依据：I:41-55；ADR-013、build-system §4.2。
  - 验收：P3 TBD-BUILD-IN-003（快捷方式目标/工作目录/图标）；P5 v0.2 P5B-W2-SHORTCUT；P6 CI 安装验收清单。

- **REQ-BUILD-IN-004** 防火墙规则（Go）
  - 行为：安装时先删除同名规则再添加：netsh advfirewall firewall add rule name="ATS Co-Driver" dir=in action=allow program="{app}\ats-co-driver.exe" enable=yes profile=private,public remoteip=localsubnet；仅允许本地子网访问。卸载时删除该规则（RunOnceId fwrule）。命令隐藏窗口、等待结束；失败不阻断安装（现状语义保留）。
  - 依据：I:51-58；ADR-013、build-system §4.2（program 指向 ats-co-driver.exe；DIFF-GO-08）。
  - 验收：P3 TBD-BUILD-IN-004（iss netsh 命令 program 字段）；P5 v0.2 P5B-W2-FIREWALL；P6 Windows CI 安装后 netsh 断言。

- **REQ-BUILD-IN-005** 安装/卸载前停止运行实例（Go）
  - 行为：仅停止“从本次安装目录启动的 Co-Driver”：通过 PowerShell Get-Process ats-co-driver（若采用 B2 还包括 sidecar 进程）过滤 $_.Path -eq "{app}\ats-co-driver.exe"（sidecar 同理按 {app} 下实际路径）后 Stop-Process -Force；在 PrepareToInstall（覆盖安装）与卸载 usUninstall 阶段执行；进程不存在则跳过；不得影响其他同名/其他目录进程。
  - 依据：I:69-86、I:104-110；ADR-013/015、build-system §4.2（DIFF-GO-08）。
  - 验收：P3 TBD-BUILD-IN-005（PowerShell 命令文本/过滤路径）；P5 v0.2 P5B-IN-W-05；P6 CI（可选交互验证）。

- **REQ-BUILD-IN-006** 卸载时移除游戏插件
  - 行为：读取 `{localappdata}\ATS Co-Driver\plugin-paths.txt`；对每行 trim 且 basename 大小写不敏感等于 `ats_codriver.dll` 且文件存在的条目执行删除；删除失败条目汇总；非静默卸载时弹出提示 `The game plugin could not be removed (is American Truck Simulator running?). Close the game and delete it by hand:<列表>`；静默模式不弹窗。不得删除其他文件。
  - 依据：I:60-62、I:88-102。
  - 验收：P3 `TBD-BUILD-IN-006`；P6 CI 卸载后插件目录断言。

- **REQ-BUILD-IN-007** 卸载时用户数据处理
  - 行为：`usPostUninstall` 阶段，若 `{localappdata}\ATS Co-Driver` 存在且非静默：弹窗 `Also delete the map built from your game, the downloaded voice and your Co-Driver settings?`（默认按钮 No），选 Yes → 递归删除该目录；静默卸载保留用户数据。默认（非交互）保留。
  - 依据：I:111-115。
  - 验收：P3 `TBD-BUILD-IN-007`；P5 安装卸载回归。

- **REQ-BUILD-IN-008** 覆盖安装/升级语义
  - 行为：相同 AppId 视为升级；安装器不删除用户数据（`{localappdata}`）与游戏插件记录；安装文件按 `ignoreversion` 覆盖；不要求先卸载旧版。卸载器仅删除自身安装目录与注册表卸载项（Inno 默认）。
  - 依据：I:18-19、I:44-45、I:69-86。
  - 验收：P6 CI 升级安装两次；P3 `TBD-BUILD-IN-008`。

### 7.2 macOS

- **REQ-BUILD-IN-009** 安装指引（README）
  - 行为：`README-macOS.txt` 必须包含：解压 `ATS-Co-Driver-<version>-macOS.zip`；拖入 `/Applications`；Gatekeeper 未识别开发者时的两种处理（右键打开一次 / `xattr -dr com.apple.quarantine "/Applications/ATS Co-Driver.app"`）；首次启动建图与下载语音（约 60MB）；允许传入连接；卸载步骤；日志位置；故障排查（损坏/无法打开、平板连不上、游戏看不到插件）。
  - 依据：RDM:1-52。
  - 验收：WP10 `build-macos` README 断言（版本替换）+ P3 `TBD-BUILD-IN-009`（文案关键行）。

- **REQ-BUILD-IN-010** macOS 启动行为（Go 主二进制，替代 launcher.sh）
  - 行为：Contents/MacOS/ATS Co-Driver 即 Go 单二进制（launcher 子命令），不再有 launcher.sh。启动契约（日志路径/轮转/错误提示/退出码）沿用 P1 行为，但由 Go launcher 实现（CLI/生命周期见 ADR-013、06-go-design/cli-lifecycle.md）：日志写 $HOME/Library/Logs/ATS-Co-Driver.out.log（首次创建目录，失败容忍）；旧日志先轮转为 .old（失败容忍）；缺少必要文件/不完整 bundle 时写固定错误日志并提示（GUI 可用 osascript 或等价方式，容忍失败）、exit 1；正常启动执行 launcher 流程并把退出码透传。
  - 依据：ADR-013（单二进制/无 launcher.sh，DIFF-GO-06）；cli-lifecycle §1.2；P1 LSH:1-28 为 legacy 对照证据（旧脚本行为，P4 后由 Go 实现等价语义）。
  - 验收：P3 TBD-BUILD-IN-010（Go 启动行为/日志/退出码）；P5 v0.2 P5B-IN-M-02/P5B-IN-M-03/P5B-IN-M-04；WP10 shell-launcher cases 为 legacy 证据（P4 后改断言）。

- **REQ-BUILD-IN-011** macOS 卸载器行为（uninstall.command，Go 路径）
  - 行为：POSIX sh，set -u；--yes 检测为参数串中包含子串（任意位置）；APP 查找顺序 <script dir>/ATS Co-Driver.app → /Applications/ATS Co-Driver.app → $HOME/Applications/ATS Co-Driver.app（取第一个存在的目录）。动作顺序：① 停止运行实例（仅当 APP 存在：匹配 APP 内的 ATS Co-Driver 主进程（pkill -f <app>/Contents/MacOS/ATS Co-Driver）；若采用 ADR-015 B2 同时按 {app}/Contents/Resources/plugin/ 下 sidecar 路径停止；成功打印 Stopped the running Co-Driver. 并 sleep 1）→ ② 按 plugin-paths.txt 逐行删除 basename 为 ats_codriver.dll/.dylib 的文件（成功打印 Removed game plugin: <path> 并计数；失败条目汇总），并兜底尝试 Steam 默认目录两个路径下的 dylib/dll；全部失败/为空分别打印失败清单或 No game plugin was found (nothing to remove). → ③ 用户数据（~/Library/Application Support/ATS Co-Driver）：--yes 保留并打印 Keeping the map, voice and settings (run without --yes to be asked).；否则询问删除（[y/N]），y/Y/yes/YES → rm -rf 并打印 Deleted <path>，否则打印 Kept <path> ... → ④ 应用移入废纸篓（--yes 默认是；否则询问 [Y/n]；osascript Finder delete，成功/失败分别打印固定文案；APP 不存在打印固定文案）→ ⑤ 结尾打印日志路径 + Done.。不得再引用 Contents/Resources/node。
  - 平台差异：仅 macOS；插件 shim/sidecar 与 app 内 plugin/ 文件随 app 移除。
  - 依据：UNS:1-124（行为契约保留）；ADR-013/015（路径名/进程名 + 插件形态变更，DIFF-GO-05/06）。
  - 验收：P3 TBD-BUILD-IN-011（Go 版停止进程/删除/提示/退出码）；P5 v0.2 P5B-IN-M-05..M-12；WP10 shell-uninstall cases 为 legacy 证据（P4 后改断言）。

- **REQ-BUILD-IN-012** macOS 卸载器退出码与输出稳定性
  - 行为：正常路径（含“无可删除内容”“Finder 失败”）必须 exit 0；stdout 消息文本固定（供自动化断言），不得因可容忍失败（pkill 无进程、osascript 失败、plugin 删除失败）非零退出；仅 shell 致命错误（`set -u` 违规等）非零。
  - 依据：UNS:6、UNS:24-124。
  - 验收：WP10 `shell-uninstall` 各 case exit 0 断言；P3 `TBD-BUILD-IN-012`。

### 7.3 跨平台策略

- **REQ-BUILD-IN-013** 用户数据保留策略（三平台）
  - 行为：安装/升级不得删除用户数据；卸载默认保留（macOS/Windows 均为默认 No）；仅当用户显式确认（或未来 `--purge` 类显式 flag）才删除用户数据目录。插件文件仅在卸载时按记录删除；日志文件保留（README 说明可自行删除）。
  - 依据：I:111-115；UNS:72-87；REQ-LAUNCH §11.1。
  - 验收：P3 `TBD-BUILD-IN-013`；P5 安装卸载回归。

- **REQ-BUILD-IN-014** 安装后诊断信息
  - 行为：安装/卸载后用户可找到：macOS `~/Library/Logs/ATS-Co-Driver.out.log`（Finder 启动日志）与 `<HOME>/logs/{launcher,server,map-*}.log`；Windows `%LOCALAPPDATA%\ATS Co-Driver\logs\{launcher,server,map-*}.log`（Go 单二进制无 cmd 时由快捷方式启动的控制台/日志提供等价信息；如提供兼容 .cmd 包装见 REQ-BUILD-ART-004 的 pause）。卸载器/安装器必须打印或文档说明这些位置（macOS 卸载器最后一行打印日志路径；Windows README/安装器不强制，P6 可加）。
  - 依据：UNS:122-124；RDM:42-46；REQ-LAUNCH §11.1。
  - 验收：WP10 `shell-uninstall`「points at the log file」；P3 `TBD-BUILD-IN-014`。


---

## 8. REQ-BUILD-PIPE — 构建流程、CLI、日志与可复现性

### 8.1 CLI 与默认值

- **REQ-BUILD-PIPE-001** CLI 语法
  - 行为：Windows 打包脚本 CLI：`node build/build.mjs [--deps <dir>] [--node <dir>] [--piper <dir>]`；macOS 打包脚本 CLI：`node build/build-macos.mjs [--deps <dir>] [--node <dir>] [--piper <dir>] [--out <dir>] [--no-piper] [--no-piper-build] [--allow-missing-plugin] [--no-zip] [--keep-app]`。参数值可含空格；重复参数取最后一个（B:25/M:47 语义）。P4/P6 统一支持 `--help`（打印用法 exit 0）与 `--version`（打印版本 exit 0）。
  - 依据：B:14-30；M:19-53。
  - 验收：WP10 各 case 的参数矩阵；P3 `TBD-BUILD-PIPE-001`。

- **REQ-BUILD-PIPE-002** 默认值与非 Windows 构建机可运行（修复 DEF-D2）
  - 行为：所有默认路径必须**惰性解析**：仅当对应参数缺省时才读取 `USERPROFILE`/`HOME`。显式提供全部参数时，任何平台都不得因 `USERPROFILE` 未定义而崩溃（现状 B:26-28 顶层立即求值导致 POSIX 崩溃）。环境变量覆盖：`CODRIVER_DEPS` 优先于默认 deps；`USERPROFILE`（Windows 默认根）/ `HOME`（macOS 默认根）。缺少必需默认且未显式传参 → 构建失败并提示缺失的环境变量/参数。
  - 依据：B:25-28（DEF-D2）、M:50-53；WP10 `build.mjs`「without --deps and without USERPROFILE」。
  - 验收：P3 `TBD-BUILD-PIPE-002`（POSIX 全参数构建成功；无 USERPROFILE 且无 --deps → 明确错误）；P6 CI Linux 构建。

- **REQ-BUILD-PIPE-003** 默认值表
  - 行为：Windows 目标默认：`deps=$USERPROFILE/Documents/ATS_Dashboard/maps-main`；`node=$USERPROFILE/Documents/ATS_Dashboard/tools/node-v24.21.0-win-x64`；`piper=$USERPROFILE/Documents/ATS_Dashboard/tools/piper/piper`；输出 `<repo>/dist/ATS Co-Driver`。macOS 默认：`deps=<repo>/src`；`node=$HOME/.local/node24`；`piper=<repo>/build/tools/piper-mac`；`out=<repo>/dist`。P6 Linux 默认：`deps=<repo>/src`；`node=$HOME/.local/node24`；`out=<repo>/dist`。
  - 依据：B:26-29；M:50-53。
  - 验收：WP10 `build.mjs`「resolves all default paths from USERPROFILE」、`build-macos`「resolves every default」；P3 `TBD-BUILD-PIPE-003`。

- **REQ-BUILD-PIPE-004** 输出根与干净构建
  - 行为：产物只写入输出根（默认见 PIPE-003；`--out` 可覆盖）。构建前清理输出根内已知目标（ART-016）；`--clean`（P4 新增）语义为“构建前删除整个输出根内由本构建器管理的目录”，不得删除输出根外内容。输出根不存在时自动创建。
  - 依据：B:36-37；M:367-372；C-04。
  - 验收：WP10 `build.mjs`「wipes the previous output directory」；P3 `TBD-BUILD-PIPE-004`。

- **REQ-BUILD-PIPE-005** 步骤日志格式
  - 行为：步骤输出到 stdout：空行 + `== <Step>`（P4 统一；现状 macOS 有步骤头、Windows 无）；步骤内说明行前缀 3 空格；警告行前缀 3 空格 + `!` + 空格；最终报告块含产物大小、插件/node 类型（macOS）、zip 大小、警告汇总、总耗时 `built in <s> s`（1 位小数）。日志必须足以定位失败阶段。
  - 依据：M:67-69、M:335-357；B:70、B:131。
  - 验收：WP10 `build-macos` 步骤头/报告断言；P3 `TBD-BUILD-PIPE-005`。

- **REQ-BUILD-PIPE-006** 警告聚合与最终报告
  - 行为：非致命警告必须收集，构建结束在报告块打印 `Warnings:` + 每条前缀 `!`；警告不改变退出码。报告必须打印最终产物路径与大小（MB，1 位小数）。
  - 依据：M:66-69、M:350-354。
  - 验收：WP10 `build-macos`「Warnings: / happy path has no warnings」；P3 `TBD-BUILD-PIPE-006`。

- **REQ-BUILD-PIPE-007** 退出码契约
  - 行为：构建脚本：`0`=成功（可含警告）；`1`=构建/工具/校验失败；`2`=用法错误（未知参数、缺必需参数、参数值非法；P4 新增）。macOS 启动脚本透传 node 退出码（IN-010）；卸载器正常路径恒 0（IN-012）；开发工具见 DEV-009。不得返回其他码。
  - 依据：B/M 现状（未捕获异常 → 1）；LSH:28；UNS:6。
  - 验收：P3 `TBD-BUILD-PIPE-007`（失败类型 × 退出码矩阵）；WP10 各 `expectFailure` 断言。

- **REQ-BUILD-PIPE-008** 错误消息契约
  - 行为：每条致命错误必须包含：错误码（build.ts E_*）、人类可读原因、涉及路径、修复提示。禁止仅抛裸异常/仅打印栈。必须保留的可读子串示例：`missing entry point: <path>`、`missing native addon: <path>`、`missing game plugin: <path>`、`missing bundled Node.js: <path>`、`--piper <dir>: <problem>`、`invalid version "<value>"`。
  - 依据：M:168、202、216、227、132；B:81、83、86；DEF-D2/D1。
  - 验收：WP10 各失败 case 的消息断言；P3 `TBD-BUILD-PIPE-008`。

- **REQ-BUILD-PIPE-009** stdout/stderr 分流
  - 行为：进度/步骤/报告 → stdout；致命错误与用法错误 → stderr（P4 统一；现状未捕获异常进 stderr、警告进 stdout）。开发工具：usage 错误 → stderr + 非零；数据输出 → stdout。
  - 依据：B/M 现状；DEV-009。
  - 验收：P3 `TBD-BUILD-PIPE-009`（分别捕获两流断言）。

### 8.2 产物清单与可复现性

- **REQ-BUILD-PIPE-010** 输入不可变与临时目录
  - 行为：构建不得修改 SRC/DEPS/模板/图标输入；临时目录只能位于输出根内（如 `.iconset`、`.zip-stage`、`.tmp-*`）或系统临时目录，构建结束/失败后必须清理（失败时至少保证不残留最终 zip/安装器）。
  - 依据：C-04；M:244-256、M:319-330。
  - 验收：P3 `TBD-BUILD-PIPE-010`（输入目录前后哈希一致；临时目录清理）。

- **REQ-BUILD-PIPE-011** build manifest（新增产物）
  - 行为：每次成功构建在输出根写入 `build-manifest.json`（三平台一致；macOS 位于输出根、不进入 .app 内部）。schema：
    ```json
    {
      "schemaVersion": 1,
      "version": "<semver>",
      "commit": "<git short sha or null>",
      "builtAt": "<ISO8601 UTC>",
      "target": { "platform": "windows", "arch": "x64" },
      "artifacts": [
        { "id": "W1", "path": "ATS Co-Driver", "kind": "directory", "sizeBytes": 0, "sha256": "<hex>" }
      ],
      "inputs": {
        "node": { "version": "<v>", "arch": "<arch>", "sha256": "<hex>" },
        "piper": { "present": true, "version": "1.2.0", "source": "cached" },
        "plugin": { "sha256": "<hex>", "fileType": "<file -b>" },
        "nativeAddons": [ { "name": "cityhash.node", "sha256": "<hex>" } ],
        "maplibre": { "version": "9.9.9" }
      },
      "toolchain": { "esbuild": "<version>", "node": "<build machine node version>", "os": "<platform release>" },
      "flags": { "noPiper": false, "noZip": false, "keepApp": false },
      "warnings": [ { "code": "W_PIPER_UNAVAILABLE", "message": "<text>" } ]
    }
    ```
  - 约束：字段顺序固定（按上表），artifacts 按 id 排序，JSON 2 空格缩进 + 末尾换行；同一输入下除 `builtAt`（与可选 commit）外逐字节一致。
  - 依据：C-02、VER-008、RT-012；新增（现状无）。
  - 验收：P5 以 manifest 对比版本/输入；P6 `TBD-BUILD-CI-009`；P3 `TBD-BUILD-PIPE-011`（schema 校验）。

- **REQ-BUILD-PIPE-012** 可复现性
  - 行为：相同输入（源码、DEPS 锁版本、Node/Piper/插件二进制、工具链版本）+ 相同版本号 → payload 产物字节一致（zip 内含时间戳允许差异，但解包后文件集合与内容一致）；manifest 除 builtAt/commit 外一致。CI 通过两次构建哈希对比验证（CI-009）。
  - 依据：C-02；master plan P6 门禁。
  - 验收：P6 `TBD-BUILD-CI-009`。

- **REQ-BUILD-PIPE-013** 离线语义
  - 行为：构建默认不访问网络；唯一例外是 Piper 自动源码构建（PIP；仅缓存缺失且未传 `--no-piper-build` 时发生；下载校验见 SEC-004）。该步骤失败 → 警告并降级系统语音（RT-003），不使整体构建失败。
  - 依据：M:134-143；PIP；C-03。
  - 验收：P3 `TBD-BUILD-PIPE-013`（网络禁用时除 Piper 外构建成功）。

- **REQ-BUILD-PIPE-014** 并行与资源
  - 行为：打包阶段（bundle/copy/sign/zip）串行；Piper 源码构建并行度 = `sysctl -n hw.ncpu` 或 4（PIP:45）；P6 可新增 `--jobs N` 仅用于原生依赖编译。
  - 依据：PIP:45、91、100。
  - 验收：P3 `TBD-BUILD-PIPE-014`。

- **REQ-BUILD-PIPE-015** 平台目标与不支持平台
  - 行为：Windows 打包脚本在非 Windows 运行：允许完成 bundle/资源阶段（PIPE-002），对 Windows 特有步骤（Inno 编译）输出“产物已生成，安装器需在 Windows 编译”的明确说明（P4 dry-run/plan 模式）；macOS 打包脚本在非 darwin 运行 → 失败 E_UNSUPPORTED_PLATFORM（依赖 sips/iconutil/codesign/ditto）。跨平台构建不属于 P6 前目标（P6 由原生 runner 执行）。
  - 依据：master plan §2/§6；M 工具依赖。
  - 验收：P6 CI 原生矩阵；P3 `TBD-BUILD-PIPE-015`。


---

## 9. REQ-BUILD-DEV — 构建仓库内开发工具（非发布产物）

> 范围：`build/serve.mjs`、`build/showcase.mjs`、`build/site-scenes.mjs`、`build/site-shot.mjs`、`build/stats.mjs`。它们是 P1 coverage-scope 的 `external` 文件，必须由 REQ 覆盖；**不得**被打包进产品产物（DEV-010）。

- **REQ-BUILD-DEV-001** 静态预览服务器（serve.mjs）契约
  - 行为：`node build/serve.mjs <dir> [port]`；`dir` 默认 `.`（`path.resolve`），`port` 默认 `8096`。启动打印 `serving <root> on http://localhost:<port>`。请求处理：路径为 `decodeURIComponent(new URL(req.url,'http://x').pathname)`；目标为目录则追加 `index.html`；文件存在 → 200 + `Content-Type`（.html .js .css .json .png .jpg .svg .webp .mp4 .webm 固定映射，其余 `application/octet-stream`）+ `Cache-Control: no-cache`；不存在 → 404 + body `not found`；查询串忽略。
  - 依据：SERVE:1-20。
  - 验收：WP10 `serve.mjs` 34 断言（MIME 9 类、目录索引、404、编码文件名、默认参数）；P3 `TBD-BUILD-DEV-001`。

- **REQ-BUILD-DEV-002** 预览服务器鲁棒性（修复 DEF-D4）
  - 行为：畸形百分号编码（如 `/%E0%A4%A`）必须返回 400 且服务器不退出（现状 URIError 未捕获导致进程崩溃）；任何解码/URL 异常 → 400 + body `bad request`。路径穿越必须返回 403 且不得读取 root 外文件，判断基于规范化后的相对路径（修复 prefix 比较缺陷）。端口占用 → stderr 错误 + 退出码 1（不得静默）。支持 GET/HEAD；其他方法 405（P4 定义）。
  - 依据：SERVE:11-13（DEF-D4）；WP10 `serve.mjs` 崩溃证据。
  - 验收：P3 `TBD-BUILD-DEV-002`（畸形编码/穿越/端口占用/HEAD）；WP10 现有「malformed percent-encoding crashes」在 P4 改为「returns 400」。

- **REQ-BUILD-DEV-003** showcase 运行器（showcase.mjs）契约
  - 行为：`node build/showcase.mjs [--server <url>] [--from <city>] [--to <city>] [--speed <n>] [--fuel <n>]`。DEPS 解析：`CODRIVER_DEPS` 优先，否则 `$USERPROFILE/Documents/ATS_Dashboard/maps-main`（PIPE-002 惰性规则）。esbuild 参数按 BUN-014；bundle 输出 `<repo>/build/out/showcase.mjs`；随后 `spawn(process.execPath,[out,...args])` 透传全部 CLI 参数并以子进程退出码退出；esbuild 失败 → 非零退出。
  - 依据：SHOW:1-20。
  - 验收：WP10 `showcase-site-scenes` showcase 部分；P3 `TBD-BUILD-DEV-003`。

- **REQ-BUILD-DEV-004** 场景提取运行器（site-scenes.mjs）契约
  - 行为：`node build/site-scenes.mjs <subcommand> [flags]`；esbuild 参数按 BUN-014（含 `define`），输出 `<repo>/build/out/site-scenes.mjs`；spawn 时附加 `--max-old-space-size=8192`，透传参数与退出码。
  - 依据：SCENES:1-21。
  - 验收：WP10 `showcase-site-scenes` site-scenes 部分；P3 `TBD-BUILD-DEV-004`。

- **REQ-BUILD-DEV-005** 截图工具（site-shot.mjs）CLI 与 CDP 契约
  - 行为：`node build/site-shot.mjs <url> <outPrefix> [width=1280] [height=800] [ms,ms,...=3000] [scale=1]`；缺 url/prefix → stderr 打印 `usage: node build/site-shot.mjs <url> <outPrefix> [w] [h] [ms,ms,...] [scale]` 并 exit 1。启动 headless Edge：`--headless=new`、`--remote-debugging-port=P`（9333+random(300)）、`--user-data-dir=<mkdtemp cdshot->`、`--disable-gpu-sandbox`、`--use-angle=swiftshader`、`--enable-unsafe-swiftshader`、`--hide-scrollbars`、`--window-size=W,H`、`--force-device-scale-factor=scale`、`about:blank`。轮询 `http://127.0.0.1:P/json/list` 最多 50×200ms 找 `type=page`；失败 → stderr `Edge did not start`、kill、exit 1。CDP：`Runtime.enable`/`Log.enable`/`Page.enable`、`Emulation.setDeviceMetricsOverride`、`Page.navigate`；按时间点（`SHOT_PRE="ms|js ;; ms|js"` 与 times 合并排序）在指定真实毫秒时刻执行 JS 或 `Page.captureScreenshot` 写 `<prefix>-<ms>.png`；转发 console/exception/error log 到 stdout；`SHOT_EVAL` 最后执行并打印 `[eval] <json>`；结束关闭 ws、kill Edge、sleep 300ms、删除 profile、exit 0。
  - 依据：SHOT:1-58。
  - 验收：WP10 `site-shot.mjs` 37 断言（伪 Edge CDP 全流程）；P3 `TBD-BUILD-DEV-005`。

- **REQ-BUILD-DEV-006** 截图工具鲁棒性（修复 DEF-D6）
  - 行为：Edge 可执行路径必须可配置（`CODRIVER_EDGE` 环境变量优先；Windows 默认 `ProgramFiles(x86)/Microsoft/Edge/Application/msedge.exe`；macOS/Linux 使用各自默认或给出说明）；`spawn` 的 `error` 事件必须捕获 → stderr 明确消息 + exit 1（不得未捕获崩溃）；输出目录不存在时自动创建（现状 ENOENT）；浏览器/WS 失败时 kill 浏览器并清理临时 profile；端口由 OS 分配或冲突重试。
  - 依据：SHOT:14-25（DEF-D6）。
  - 验收：P3 `TBD-BUILD-DEV-006`（缺 Edge / 目录不存在 / 端口冲突）；WP10 现有「no Edge binary」断言在 P4 改为稳定错误码。

- **REQ-BUILD-DEV-007** 发布统计（stats.mjs）契约
  - 行为：`node build/stats.mjs <github-user>/<repo>`；缺参数 → stdout 打印 `usage: node build/stats.mjs <github-user>/<repo>` 并 exit 1。请求 `https://api.github.com/repos/<repo>/releases?per_page=100`，header `User-Agent: ats-co-driver-stats`；非 2xx → 打印 `GitHub answered <status>: <body>` 并 exit 1。成功：每个 asset 一行 `<tag padEnd 10> <name padEnd 36> <count padStart 7> downloads`（顺序 = API 顺序），最后一行 47 空格 + 总计 `padStart 7` + ` in total`。
  - 依据：STATS:1-11。
  - 验收：WP10 `stats.mjs` 20 断言（格式/URL/UA/404/空列表）；P3 `TBD-BUILD-DEV-007`。

- **REQ-BUILD-DEV-008** 发布统计鲁棒性（修复 DEF-D5）
  - 行为：响应缺少 `assets` 时不得崩溃，打印明确错误 exit 1（E_REMOTE_SHAPE）；`repo` 参数必须校验 `owner/name` 形式并 URL 编码；分页：`per_page=100` 满页时继续跟随分页直到不足 100（P6 决策）；网络/限流错误给出可读信息与重试建议（HTTP 403 rate limit）。
  - 依据：STATS:5-10（DEF-D5）。
  - 验收：P3 `TBD-BUILD-DEV-008`（缺 assets/非法 repo/满页分页/限流）。

- **REQ-BUILD-DEV-009** 开发工具退出码与输出流
  - 行为：成功 = 0；失败 = 1；用法错误 = 2（P4 统一；现状 usage 为 1，迁移登记）。用法/错误进 stderr，业务输出进 stdout。工具不得写仓库内除 `build/out/`（bundle 输出）与用户指定路径外的文件。
  - 依据：SERVE/SHOW/SCENES/SHOT/STATS 现状；PIPE-007。
  - 验收：P3 `TBD-BUILD-DEV-009`；WP10 各 case 退出码断言。

- **REQ-BUILD-DEV-010** 开发工具与发布产物隔离
  - 行为：五个开发工具源码仅存在于 `build/`，不得被打包进产品产物（ART 文件清单不含它们）；P6 可改写为 Go 子命令但 CLI/输出契约保持（DEV-001..009）。
  - 依据：master plan §3.1（build 脚本在范围内但非产品载荷）。
  - 验收：P3 `TBD-BUILD-DEV-010`（产物清单反向断言）。


---

## 10. REQ-BUILD-CI — 三平台 CI 需求（P6）

> 现状（DEF-结构）：仓库无 CI（03-known-defects §其他 3）；P1 测试、WP10 smoke、插件 harness、构建脚本均需在 P6 由 CI 矩阵执行（master plan §2 P6 门禁：三平台构建矩阵）。

- **REQ-BUILD-CI-001** 矩阵定义
  - 行为：CI 必须包含三个平台 job：`windows-x64`、`macos-arm64`、`linux-x64`（P6 可加 `linux-arm64`）；每个 job 至少执行：P1 全量测试（vitest 或 P3/P4 后 Go 版本）、WP10 build smoke（`node build/tests/run-build-tests.mjs` / Go 版等价）、对应平台构建目标（Windows：portable + Inno；macOS：.app + zip；Linux：tar.gz）。
  - 依据：master plan §2 P6；phase-1-test-plan M1.4；DEF 结构。
  - 验收：P6 CI 配置文件评审 + 首轮流水线绿；`TBD-BUILD-CI-001`。

- **REQ-BUILD-CI-002** Windows runner 需求
  - 行为：Windows Server 2022 x64；Node 24（运行 P1/WP10）；Visual Studio 2022 Build Tools（MSVC x64）编译 `src/plugin` → `ats_codriver.dll`（SCS SDK x64）；Inno Setup 7（`ISCC.exe`）编译 `build/installer.iss`；产物：`ATS Co-Driver/` 目录 + `ATS-Co-Driver-Setup-<version>.exe`。插件构建为 CI 必需步骤（本地可跳过——占用 WP9 的 harness 只需 clang）。
  - 依据：master plan P6；I:1-45；`src/plugin`（SCS SDK）。
  - 验收：P6 Windows job 产物清单断言；`TBD-BUILD-CI-002`。

- **REQ-BUILD-CI-003** macOS runner 需求
  - 行为：macOS 14+ arm64；Xcode CLT（clang/clang++、`file`/`otool`/`codesign`/`sips<DT>/`iconutil`/`ditto`/`plutil`）；Node 24；Rosetta 2 可用（运行 x86_64 插件的冒烟/对照——插件为 x86_64）；可选 `cmake` 与 Piper 缓存（PIP 产物可从 CI cache 恢复，避免每次联网构建）。产物：`ATS-Co-Driver-<version>-macOS.zip` + 校验和。
  - 依据：M:32-35；PIP:19-23；master plan P6。
  - 验收：P6 macOS job 产物清单断言 + Rosetta 插件冒烟；`TBD-BUILD-CI-003`。

- **REQ-BUILD-CI-004** Linux runner 需求
  - 行为：Ubuntu 24.04 x64；Node 24；gcc/g++/make（native addon 重建：parser 的 cityhash/gdeflate 通过 node-gyp）；Python 3（node-gyp）；插件需编译为 `ats_codriver.so`（SCS Linux SDK 支持性由 P4 spike 确认，见 REQ-BUILD-ART-014 与 §17 Q-BUILD-04）；SIGPIPE 处理（REQ-PLUG CLEANUP）。产物：`ats-co-driver-<version>-linux-x64.tar.gz`。
  - 依据：master plan P6；REQ-PLUG CLEANUP（Linux SIGPIPE）；ART-014。
  - 验收：P6 Linux job 产物清单 + 解包启动冒烟；`TBD-BUILD-CI-004`。

- **REQ-BUILD-CI-005** 产物命名与上传
  - 行为：CI artifact 名：`codriver-windows-x64`、`codriver-macos-arm64`、`codriver-linux-x64`；每个 artifact 必须包含 build manifest（PIPE-011）、sha256 清单、以及该平台全部发布产物；保留期 ≥ 30 天；发布（tag）时上传到 GitHub Release（人工批准）。
  - 依据：master plan P5/P6；PIPE-011。
  - 验收：P6 CI artifact 下载检查；`TBD-BUILD-CI-005`。

- **REQ-BUILD-CI-006** 测试门禁
  - 行为：每个平台 job 必须通过的测试：P1 全量测试（`npx vitest run` 或 P4 后 Go 等价）100% 覆盖门禁；WP10 build smoke 全绿；插件 harness（Windows: MSVC 构建后运行 77+ 项；macOS: clang harness；Linux: 若插件可构建）；构建两次的可复现性检查（CI-009）。任一失败 → job 失败，不得上传产物。
  - 依据：phase-1/phase-2 计划；WP10；WP9。
  - 验收：P6 首轮流水线；`TBD-BUILD-CI-006`。

- **REQ-BUILD-CI-007** 工具链版本固定与缓存
  - 行为：CI 必须固定：Node 24.x（>=24.13.0，见 src/package.json engines）、npm 11.x、Go 版本（P4 起）、Inno Setup 7、Xcode CLT 版本、Ubuntu 镜像版本；缓存：npm node_modules（按 lockfile）、Piper 构建产物（按 PIPER_TAG/ORT_VERSION/patch hash）、Go module cache；缓存 key 必须包含依赖锁文件哈希，禁止跨平台缓存原生二进制。
  - 依据：src/package.json engines；PIP:30-33；master plan 工具链表。
  - 验收：P6 CI 配置评审；`TBD-BUILD-CI-007`。

- **REQ-BUILD-CI-008** 签名与公证策略
  - 行为：CI 只做 ad-hoc 签名（macOS `codesign --sign -`，见 RT-007/008）；不进行 Apple 公证、不使用 Developer ID、不对 Windows 产物签名（当前策略，P6 若引入需新增 REQ）；签名状态写入 manifest（RT-008）。CI 不得把证书/密钥写入仓库或日志（SEC-005）。
  - 依据：M:302-313；RDM（Gatekeeper 说明）；§17 Q-BUILD-06。
  - 验收：P6 CI 检查签名步骤与 manifest；`TBD-BUILD-CI-008`。

- **REQ-BUILD-CI-009** 可复现性验证
  - 行为：每个平台 job 连续构建两次（同一 commit、同版本），对 payload（目录树逐文件 sha256、zip 解包后内容）与 manifest（除 builtAt/commit）比较，必须一致；不一致 → job 失败并输出差异文件清单。此检查同时守护 LIC-009/PIPE-012/VER-008。
  - 依据：C-02；PIPE-012。
  - 验收：P6 CI 双构建脚本；`TBD-BUILD-CI-009`。

- **REQ-BUILD-CI-010** 失败诊断与日志归档
  - 行为：job 失败时必须上传：构建日志、失败阶段产物清单、`build-manifest.json`（若有）、测试报告、插件 harness 日志；日志中不得含密钥/令牌（SEC-005）；失败信息必须可直接定位到本文件对应的 E_*/W_* 码。
  - 依据：PIPE-008；master plan“证据制”。
  - 验收：P6 CI 失败演练；`TBD-BUILD-CI-010`。

---

## 11. REQ-BUILD-SEC — 安全需求

- **REQ-BUILD-SEC-001** 构建期离线
  - 行为：除 PIP 的显式一次性源码下载外，构建过程（含 WP10 smoke、单元测试）不得发起网络请求；测试中的网络边界必须 mock（P1 已如此）。CI 网络策略：允许 npm/go 依赖安装与 PIP 下载，其余构建步骤离线。
  - 依据：C-03；phase-1 测试规范；PIP。
  - 验收：P6 CI 网络白名单检查；`TBD-BUILD-SEC-001`。

- **REQ-BUILD-SEC-002** 载荷完整性
  - 行为：manifest 记录全部关键输入的 sha256（Node/Piper/插件/native addons/maplibre）与产物 sha256；构建器必须在复制后校验来源可读/大小稳定；P5 用 manifest 与哈希核对产物未被篡改。
  - 依据：PIPE-011、RT-012；master plan §7（文件产物对照）。
  - 验收：P5 哈希对比；P6 `TBD-BUILD-SEC-002`。

- **REQ-BUILD-SEC-003** 最小权限与网络暴露
  - 行为：Windows 安装需管理员（写 Program Files + 防火墙规则），运行期不需要管理员；防火墙规则仅放行 `remoteip=localsubnet` 的入站连接到 bundled node；应用监听仅本机/局域网（REQ-NFR 安全域）；卸载删除该防火墙规则；macOS 安装不要求 sudo（用户目录拖拽），卸载不要求 sudo（Finder 回收）。
  - 依据：I:27、I:52-58；RDM:17-26；REQ-NFR。
  - 验收：P6 Windows 安装后防火墙规则断言；P3 `TBD-BUILD-SEC-003`。

- **REQ-BUILD-SEC-004** Piper 源码构建的下载完整性（修复 DEF-D8）
  - 行为：PIP 的下载必须校验完整性（sha256 固定值或签名），piper-phonemize 必须固定 commit（不得使用 master 分支浮动）；Piper 固定 tag `2023.11.14-2`，ONNX Runtime 固定 `1.14.1`；下载失败/校验失败 → 明确错误（PIP 内部）并让构建按 RT-003 降级；不得在无校验情况下执行下载内容。
  - 依据：PIP:30-33、48-71（DEF-D8）。
  - 验收：P3 `TBD-BUILD-SEC-004`（篡改下载 → 校验失败）；P6 CI 缓存 key 含固定 commit/hash。

- **REQ-BUILD-SEC-005** 日志与产物无秘密
  - 行为：构建/CI 日志、manifest、产物不得包含令牌、证书、私钥、用户路径中的敏感信息（用户主目录路径出现在日志中属可接受，但不得写入发布产物）；测试与 CI 使用临时 HOME 模拟。
  - 依据：CI-008/CI-010；C-04。
  - 验收：P6 CI 日志扫描；P3 `TBD-BUILD-SEC-005`。


---

## 12. 平台差异矩阵（本域）

| 维度 | Windows x64 | macOS arm64 | Linux（P6） |
|---|---|---|---|
| 打包脚本 | `build/build.mjs` + `build/installer.iss` | `build/build-macos.mjs` | 新增 `build/build-linux.mjs`（或 Go 单源构建器） |
| Node 运行时 | `node/node.exe` | `Contents/Resources/node/node`（arm64） | `node/node`（ELF，arch 匹配） |
| 插件 | `ats_codriver.dll` x64 | `ats_codriver.dylib` x86_64（Rosetta） | `ats_codriver.so`（Q-BUILD-04） |
| Piper | 不打包（系统语音） | 可选（默认尝试缓存/构建） | P6 决策（可能打包） |
| 启动方式 | `ATS Co-Driver.cmd` | `Contents/MacOS/ATS Co-Driver`（Finder） | `ats-co-driver.sh` |
| 安装 | Inno Setup 安装器（管理员） | 用户拖拽 .app（无安装器） | 解压运行（无安装器） |
| 卸载 | Inno 卸载器 | `Uninstall ATS Co-Driver.command` | 删除目录/包装脚本（P6） |
| 用户数据目录 | `%LOCALAPPDATA%\ATS Co-Driver` | `~/Library/Application Support/ATS Co-Driver` | `$XDG_DATA_HOME/ATS Co-Driver` 或 `~/.local/share/ATS Co-Driver`（REQ-PLAT Q-PLAT-01 决策） |
| 日志 | `<用户数据>/logs/*.log` + cmd 窗口 | `~/Library/Logs/ATS-Co-Driver.out.log` + `<用户数据>/logs/*.log` | stderr/systemd 或 `$XDG_STATE_HOME`（P6） |
| 签名 | 无 | ad-hoc（RT-007/008） | 无 |
| 防火墙 | 安装器加 localsubnet 规则（IN-004） | 系统弹窗允许传入连接（README） | P6（ufw/firewalld 说明，不自动改） |
| 架构校验 | PE x64（P6） | Mach-O arm64（警告） | ELF 匹配（P6，警告） |
| 必需构建工具 | Node 24、ISCC、MSVC（CI 插件） | Node 24、Xcode CLT（file/otool/sips/iconutil/codesign/ditto/plutil）、cmake（PIP，可选） | Node 24、gcc/g++/make/python3（native addon）、Go（P4+） |

---

## 13. 数据契约（本域，规范性）

### 13.1 模板占位符

- 唯一模板变量：`__VERSION__`（出现于 IPL 3 处、RDM 1 处）。替换为版本字符串；替换后产物不得残留该占位符（VER-004）。
- 模板文件本身不修改（C-04）；构建时读入内存替换后写出。

### 13.2 Windows 启动与快捷方式（Go）

默认安装器快捷方式直接指向 {app}\ats-co-driver.exe（无参数 = launcher）。便携包不要求 .cmd；如提供兼容 ATS Co-Driver.cmd（用于保留控制台窗口/兼容旧快捷方式），内容必须逐字节为：

    @echo off
    title ATS Co-Driver
    rem Starts ATS Co-Driver. Keep this window open while you play.
    cd /d "%~dp0"
    "%~dp0ats-co-driver.exe" launcher
    if errorlevel 1 pause

文件 ASCII、CRLF、以最后一个 CRLF 结束；不得引用 node/app/.mjs（旧内容废除，DIFF-GO-09）。见 REQ-BUILD-ART-004/IN-003。

### 13.3 macOS Info.plist 键值（A.3 全表）

| 键 | 值 |
|---|---|
| CFBundleDevelopmentRegion | `en` |
| CFBundleDisplayName | `ATS Co-Driver` |
| CFBundleExecutable | `ATS Co-Driver` |
| CFBundleIconFile | `icon.icns` |
| CFBundleIdentifier | `com.maxvel.codriver` |
| CFBundleInfoDictionaryVersion | `6.0` |
| CFBundleName | `ATS Co-Driver` |
| CFBundlePackageType | `APPL` |
| CFBundleShortVersionString | `<version>` |
| CFBundleVersion | `<version>` |
| LSApplicationCategoryType | `public.app-category.utilities` |
| LSMinimumSystemVersion | `12.0` |
| LSUIElement | `false` |
| NSHighResolutionCapable | `true` |
| NSHumanReadableCopyright | `ATS Co-Driver <version>, GNU GPL v3 or later. Not affiliated with SCS Software.` |

### 13.4 THIRD-PARTY-NOTICES 条目顺序与标题（Go 基线）

| 顺序 | 条目标题（示例） | 适用平台 | 文本来源 |
|---|---|---|---|
| 1 | Go <go-version> — BSD-3-Clause | 全平台 | 构建用 Go toolchain 的 LICENSE |
| 2..N | <module> <version> — <license>（按模块路径升序） | 全平台 | go.mod/go.sum 模块缓存 LICENSE 搜索（LIC-006） |
| N+1 | MapLibre GL JS <version> — BSD-3-Clause | 全平台（资产存在时） | sealed assets manifest / maplibre LICENSE |
| N+2 | Piper (rhasspy/piper) 1.2.0, built from source — MIT | 打包 Piper 的平台 | piper/LICENSE.md |
| N+3 | piper-phonemize 1.2.0 — MIT | 同上 | 固定 URL 文案 |
| N+4 | eSpeak NG 1.52.0 (bundled with Piper) — GPL-3.0-or-later | 同上 | 固定 URL 文案 |
| N+5 | ONNX Runtime 1.14.1 — MIT | 同上 | 固定 URL 文案 |
| 末尾 | 数据/图标来源声明（Natural Earth 等） | 全平台 | assets manifest license 字段 |

> 禁止出现 Node.js、esbuild 及 bundled npm packages 条目（P1 legacy）；标题分隔符统一 ASCII hyphen（Q-BUILD-07）。P5 以本表与批准基线为准（p5-build-regression-plan v0.2 §4.2）。

### 13.5 build manifest

见 REQ-BUILD-PIPE-011（schema 固定；P4 在 Go 仓库内以 JSON Schema 形式的 build-manifest.schema.json 测试校验）。Go 版必须记录 version/commit/target/artifacts/inputs（VERSION 哈希、assets manifest 哈希、go.sum 哈希、插件 sha256/arch、piper 状态）/toolchain/flags/warnings，语义见 build-system §6.2 与 P5 v0.2 §3.5。

## 14. 错误码 / 警告码 / 退出码矩阵

### 14.1 构建致命错误（E_*，退出码 1；用法错误 E_USAGE 退出码 2）

| 码 | 触发 | 消息必须包含 | REQ |
|---|---|---|---|
| E_USAGE | 未知参数/缺参数/非法参数值 | 用法行 + 具体参数 | PIPE-001/007 |
| E_DEPS_MISSING | deps 根无 esbuild/package.json | deps 路径 + npm install 提示 | BUN-010 |
| E_ENTRY_MISSING | 4 入口源文件缺失 | `missing entry point: <path>` | BUN-011 |
| E_BUNDLE_FAILED | esbuild/bundler 失败 | 入口名 + bundler 错误 | BUN-009 |
| E_ASSET_MISSING | web/resources/maplibre/native/icon/license 缺失 | `missing <kind>: <path>` + 修复提示 | AST-010 |
| E_NODE_RUNTIME_MISSING | --node 缺目标二进制 | `missing bundled Node.js: <path>` | RT-002 |
| E_PLUGIN_MISSING | 插件缺失且未允许占位 | `missing game plugin: <path>` + 构建提示 | RT-006 |
| E_PIPER_INVALID | 显式 --piper 校验失败 | `--piper <dir>: <problem>` | RT-004/005 |
| E_VERSION_MISSING | 版本来源缺失 | `version source not found: <path>` | VER-002/007 |
| E_VERSION_INVALID | 版本格式非法 | `invalid version "<v>" in <source>` | VER-002 |
| E_SIGNING_FAILED | codesign 单文件/整包失败 | 文件路径 + codesign 输出 | RT-007 |
| E_VERIFY_FAILED | codesign --verify 失败 | codesign 输出 | RT-007 |
| E_ZIP_FAILED | ditto/cp 失败 | 命令 + stderr | ART-010 |
| E_TOOL_MISSING | 必需系统工具缺失（file/otool/sips/iconutil/codesign/ditto/plutil） | 工具名 + 安装提示 | RT/ART/CI |
| E_PLATFORM_UNSUPPORTED | 在错误平台执行平台专属构建 | 当前平台 + 目标平台 | PIPE-015 |
| E_IO | 创建/删除/写入失败 | 路径 + errno 文本 | ART-016/PIPE-004 |
| E_REMOTE_SHAPE | stats API 响应结构错误（DEV 工具） | 期望字段 | DEV-008 |

### 14.2 警告（W_*，不改变退出码，计入报告）

| 码 | 触发 | 文案必须包含 | REQ |
|---|---|---|---|
| W_NODE_NOT_ARM64 | macOS Node 非 arm64 | `bundled Node.js is not arm64` | RT-001 |
| W_PIPER_UNAVAILABLE | Piper 不可用降级 | `Piper is not available` | RT-003 |
| W_PIPER_BUILD_FAILED | PIP 构建失败 | `Piper source build failed (exit N)` | RT-003 |
| W_PIPER_NOT_RUNNING | 打包后 piper --help 失败 | `bundled piper does not run` | RT-009 |
| W_PLUGIN_PLACEHOLDER | 使用占位插件 | `using a placeholder (the game plugin will not load)` | RT-006 |
| W_ICON_MISSING | icon-1024.png 缺失 | `the app has no icon` | ART-009 |
| W_LICENSE_FALLBACK | 许可文本/字段缺失 | `see package` / `(license text not included in the package)` | LIC-007 |
| W_MAYBE_MAPLIBRE_LICENSE | MapLibre license 读取失败（best-effort） | 包路径 | LIC-004 |

### 14.3 退出码

| 场景 | 退出码 | 依据 |
|---|---|---|
| 构建成功（可有警告） | 0 | PIPE-007 |
| 构建/校验/工具失败 | 1 | PIPE-007 |
| 用法错误 | 2（P4 新增；现状 1，迁移登记） | PIPE-007/DEV-009 |
| macOS 启动脚本 | = node 退出码（透传） | IN-010 |
| macOS 卸载器 | 正常路径恒 0 | IN-012 |
| serve/showcase/site-scenes/site-shot/stats | 0/1/2（见 DEV-009） | DEV-009 |

---

## 15. 验收与追踪（REQ ↔ P1-WP10 证据）

> P1 的可执行门禁：`node build/tests/run-build-tests.mjs --coverage`（9 case / 549 断言 / JS 行覆盖 551/551=100%）。P2 后本表补 TBD-BUILD-*；P4 后补 Go 测试名；P5 用本表做行为对照清单。

| WP10 case（build/tests/cases/） | 覆盖 REQ 组 | 断言数 | 关键证据 |
|---|---|---:|---|
| `build.mjs` | ART-001..004、BUN-001..013、AST-001..010、LIC-001..009、PIPE-002/005/006/008/009、RT-002/006 | 132 | 产物布局/许可/THIRD-PARTY/esbuild 参数/10 条失败路径/默认参数 |
| `build-macos.mjs` | ART-005..013、BUN-001..012、AST-001..011、LIC-001..009、VER-004/005/007、RT-001..009、PIPE-003/005/006/008 | 156 | bundle 布局/版本替换/图标/signing/zip/Piper 6 分支/plugin 占位/默认参数 |
| `serve.mjs` | DEV-001、DEV-002（当前为缺陷证据） | 34 | MIME 9 类/目录索引/404/编码文件名/默认参数/畸形 URL 崩溃证据 |
| `stats.mjs` | DEV-007、DEV-008（部分缺陷证据） | 20 | 行格式/URL/UA/404/空列表/缺 assets 崩溃证据 |
| `showcase-site-scenes.mjs` | DEV-003、DEV-004、BUN-014 | 42 | esbuild 参数/参数转发/退出码传播/缺 deps |
| `site-shot.mjs` | DEV-005、DEV-006（部分缺陷证据） | 37 | 伪 Edge CDP 全流程/SHOT_PRE/SHOT_EVAL/截图字节/错误路径 |
| `shell-launcher.mjs` | IN-009/010、ART-008（行为） | 20 | 正常启动/参数/日志轮转/退出码/不完整 bundle |
| `shell-uninstall.mjs` | IN-011/012/013/014 | 51 | 8 场景：--yes/交互/只读插件/trash 失败/无 app |
| `shell-build-piper.mjs` | RT-003/004/005（PIP 侧）、SEC-004（下载证据）、PIPE-013/014 | 57 | 缓存/克隆/下载/patch 幂等/缺工具/brew fallback |

**追踪规则**：
- 本文件每条 REQ 必须至少映射到一个 WP10 case（或明确标注“P3 新增 / P6 CI / P5 验证”）。§1-§11 中标注“P6/TBD”的条目由 P6 CI 门禁覆盖，P3 阶段生成 Go 测试 ID。
- P2-W4 生成 `TRACEABILITY-BUILD.md` 时，需要把本表扩展为逐 REQ 的 REQ ↔ P1 case/断言 ↔ build.ts 接口 ↔ P3 Go 测试 ID 四方矩阵；D1-D10 与 §16 候选同表。
- P1 中目前仍记录旧行为（如静默版本回退、serve 崩溃、stats 崩溃、Node 许可版本取构建机）的断言，P4 修复后必须改写为**新需求的正面断言**并在 P5 对照中登记行为变化（这是“修复缺陷”而非“破坏兼容”的合法差异，需 lead 批准）。


---

## 16. 产品缺陷/风险 → REQ-CLEANUP / BUG 候选（待 lead 分配正式域）

> 来源：P1-WP10 报告 §5（DEF-D1..D10）与本次需求化过程新发现（E-*）。**候选 ID 为草案，不自动进入 Go 实现**；每条给出类型建议、需求映射与验收建议。正式 BUG 由 lead 归入 REQ-BUG；清理项归入 REQ-CLEANUP 或直接由 P4 按本文件 REQ 实现并在 P5 登记。

### 16.1 用户/合规可见缺陷（建议 REQ-BUG-CAND）

| 候选 ID | 摘要 | 级别 | 现状/期望 | 依据 | 需求映射 | 验收建议 |
|---|---|---|---|---|---|---|
| REQ-BUG-CAND-BUILD-001 | Node.js 许可条目的版本取**构建机** `process.version` 而非打包运行时版本 → 发布物法律文本版本错误 | S3（合规/可审计） | 现状 B:120、M:283；期望取打包 Node 版本 | DEF-D7；WP10 build.mjs「notices list Node.js」 | LIC-002、LIC-010 | P3 fixture：构建机 Node 版本 ≠ --node 版本，断言 notices 用后者；P5 产物许可对照 |
| REQ-BUG-CAND-BUILD-002 | 版本号多源且 build-macos 静默回退 1.0.4 → 可能发布**错误版本号**的产物（安装器/Info.plist/zip 名不一致） | S2（发布正确性） | 现状 DEF-D1；期望单一来源 + 缺失即失败 | DEF-D1；03-known-defects §其他 2 | VER-001..009 | P3 删除/写坏版本来源 → 构建失败；P5 三处版本一致 |
| REQ-BUG-CAND-BUILD-003 | 静态预览服务器遇畸形百分号编码崩溃（dev 工具级 DoS）；403 穿越分支为死代码 | S3（开发者工具） | 现状 SERVE:11-13；期望 400/403 稳定 | DEF-D4；WP10 serve 崩溃证据 | DEV-002 | P3 畸形编码返回 400 且进程存活 |
| REQ-BUG-CAND-BUILD-004 | stats 工具遇缺 `assets` 的响应崩溃、repo 参数未编码、只统计第一页（可能低报下载量） | S4（维护工具） | 现状 STATS:5-10；期望健壮解析/校验/分页 | DEF-D5 | DEV-008 | P3 缺字段错误码、非法 repo、分页 |

### 16.2 清理/结构性候选（建议 REQ-CLEANUP）

| 候选 ID | 类型 | 摘要 | 需求映射 | 验收建议 |
|---|---|---|---|---|
| REQ-CLEANUP-BUILD-001 | 版本治理 | 删除 launcher.ts 手写 VERSION、installer.iss #define、build-macos 回退常量；改为单一版本来源 + 模板/生成 | VER-001..009 | P4 评审 + grep 检查 |
| REQ-CLEANUP-BUILD-002 | 可移植性 | build.mjs 顶层立即求值 USERPROFILE 导致 POSIX 崩溃；默认参数必须惰性解析 | PIPE-002 | P3 POSIX 全参数构建 |
| REQ-CLEANUP-BUILD-003 | 重复实现 | build.mjs 与 build-macos.mjs 约 70% 重复（bundle 配置/许可/复制/报告）；Go 单源构建器 + PlatformPackager | C-01、BUN/AST/LIC 共享接口 | P4 结构评审；P6 三平台构建 |
| REQ-CLEANUP-BUILD-004 | 日志一致性 | Windows 构建无步骤日志/无报告格式；两脚本警告文案风格不同 | PIPE-005/006/009 | P3 日志断言 |
| REQ-CLEANUP-BUILD-005 | 死代码 | web 复制 filter 恒真（`|| true`），demo.js 发布与否语义不明 | AST-012 | P2 决策 + P3 断言 |
| REQ-CLEANUP-BUILD-006 | 健壮性 | site-shot 硬编码 Windows Edge 路径、spawn error 未捕获、输出目录须预建、端口区间冲突 | DEV-006 | P3 缺 Edge/缺目录/端口冲突 |
| REQ-CLEANUP-BUILD-007 | 供应链 | build-piper 的 piper-phonemize 用 master.zip（浮动）、下载无校验、无固定 commit | SEC-004 | P3 篡改下载校验失败 |
| REQ-CLEANUP-BUILD-008 | 一致性 | notices 分隔符 em dash（Windows）vs hyphen（macOS）、文件头部声明文案差异 | LIC-001 | P2 统一决策 + P5 基线更新 |
| REQ-CLEANUP-BUILD-009 | 路径健壮性 | bundledPackages 路径用 path.resolve(process.cwd(), …)，依赖运行 cwd（B:68） | BUN-008 | P3 从其他 cwd 运行断言 |
| REQ-CLEANUP-BUILD-010 | 参数对称性 | Windows 构建缺 `--out/--no-zip/--keep-app` 等对称 flag；macOS 有 | PIPE-001 | P4 统一 CLI |
| REQ-CLEANUP-BUILD-011 | 文档/脚本 | launcher.sh 日志仅保留一个 .old、无大小上限；使用绝对路径 `/usr/bin/osascript`（不可 PATH 覆盖，测试需替换） | IN-010 | P4 决策（保留/改为 PATH） |
| REQ-CLEANUP-BUILD-012 | 元数据缺失 | 构建产物无版本/输入/哈希清单，P5 对照与可复现性无权威依据 | PIPE-011/012、CI-009 | P6 双构建哈希对比 |
| REQ-CLEANUP-BUILD-013 | 占位一致性 | Windows 无 `--allow-missing-plugin` 占位分支（macOS 有）；两平台缺失插件行为不同 | RT-006 | P4 统一（P3 断言） |
| REQ-CLEANUP-BUILD-014 | 工具定位 | serve/showcase/site-scenes/site-shot/stats 为开发工具但无明确“非产品”约束与统一退出码 | DEV-009/DEV-010 | P4 文档 + P3 退出码断言 |
| REQ-CLEANUP-BUILD-015 | 配置硬编码 | macOS README/Info.plist 中最低系统 12.0、Node 运行时目录名等常量分散 | VER/ART | P2 评审常量表 |

### 16.3 已由本文件正式需求化（无需另立 BUG）

- DEF-D1 → REQ-BUILD-VER-*（正式需求，P4 实现）；DEF-D2 → REQ-BUILD-PIPE-002；DEF-D3 → C-01 + 接口设计；DEF-D4 → DEV-002；DEF-D5 → DEV-008；DEF-D6 → DEV-006；DEF-D7 → LIC-002/LIC-010；DEF-D8 → SEC-004；DEF-D9 → AST-012；DEF-D10 → IN-010/011 + CLEANUP-BUILD-011。
- 03-known-defects「其他」中的“仓库无 CI / src 为上游拷贝非 submodule” → §10 CI 需求与 master plan P6（结构说明，不修复）。

---

## 17. 未决问题（需 lead/用户/P2 评审决策）

| # | 问题 | 现状/影响 | 建议 |
|---|---|---|---|
| Q-BUILD-01 | 版本单一来源形态：`VERSION` 纯文本 vs `build/version.json`（是否含 commit/build 元数据） | DEF-D1；P4 需要定稿 | 建议 `VERSION`（一行）+ 构建时生成 manifest 记录 commit；实现文档写明 |
| Q-BUILD-02 | 未知参数处理：严格报错（exit 2）还是保持现状忽略 | 现状 arg 查找忽略未知参数；CI/脚本兼容性 | 建议严格报错（P4），并在 P5 对照登记 |
| Q-BUILD-03 | Linux 产物形态：tar.gz + 目录 / 是否加 AppImage、.deb、.desktop | 现状无 Linux 构建；P6 需定义 | 建议先用 tar.gz 目录（ART-014），AppImage/deb 留 P6 后 |
| Q-BUILD-04 | SCS Linux 插件 SDK 可行性（`ats_codriver.so`）：SCS SDK Linux 支持与 telemetry/input 兼容性 | 未验证；影响 Linux 产物形态与 CI | P4 spike（P6 前置）：编译最小 .so 并加载验证；不行则 Linux 产物按无插件构建 |
| Q-BUILD-05 | 插件架构校验策略：macOS 插件 x86_64 / Windows x64 与运行时 arch 不匹配时警告还是失败 | 现状不校验；发布错误插件会导致游戏不加载 | 建议警告 + manifest 记录（与 Node 策略一致），P6 CI 兜底 |
| Q-BUILD-06 | 签名/公证策略：是否引入 Apple Developer ID + notarization；Windows 代码签名 | 现状 ad-hoc/无签名；用户需 Gatekeeper 手动放行 | 建议保持现状并在 README 说明（P6 可选增强，需新增 REQ） |
| Q-BUILD-07 | notices 分隔符/头部文案统一（em dash vs hyphen） | 影响字节级 P5 对照 | 建议统一为 ASCII（与 macOS 一致），P5 基线同步更新 |
| Q-BUILD-08 | `demo.js` 是否随包发布（AST-012） | 现状发布（filter 死代码）；web 侧是否引用 demo 决定 | 建议保留发布但改为显式规则；若排除需 web 侧确认 |
| Q-BUILD-09 | build manifest 位置：Windows 产物根 / macOS 输出根（zip 外或 zip 内） | 影响 P5 对照与发布包内容 | 建议平台输出根，zip 内放一份（P6 决策），不进入 .app |
| Q-BUILD-10 | Windows 是否打包 Piper（当前用系统语音） | 影响 Windows 产物大小与语音质量 | 建议保持不打包（与现状一致），P6 再评估 |
| Q-BUILD-11 | esbuild 版本固定：跟随 DEPS 安装版本 vs 仓库锁版本；P6 内置 bundler 的等价边界 | 影响可复现性与 BUN-013 | 建议 P4 跟随 DEPS 并在 manifest 记录版本；P6 内置 bundler 需字节等价测试 |
| Q-BUILD-12 | zip 时间戳与可复现性：是否固定 mtime / 允许 zip 字节差异 | PIPE-012/CI-009 | 建议允许 zip 字节差异、只比较解包内容；必要时 P6 固定 mtime |

---

## 18. 追踪说明

- 本文档每条 REQ 的 P1 验收见 §15（WP10 cases + 断言数）与 `docs/refactor/reports/wp-10-build.md`；P3 阶段为每条 REQ 生成 Go 测试 ID（`TBD-BUILD-*`），P2-W4 汇总到 `TRACEABILITY-BUILD.md`。
- 接口：`05-interfaces/build.ts` 提供 `BuildPipeline/PlatformPackager/Bundler/AssetCopier/LicenseCollector/VersionSource/ToolRunner/SigningService/InstallerSpec/DevTools/CiMatrix` 等语言中立接口；映射与 Go 翻译表见 `INTERFACE-MAP-BUILD.md`。
- 与其它域的边界：平台目录/插件路径/语音（REQ-PLAT）、launcher 流程/用户目录（REQ-LAUNCH）、插件 C++ 行为（REQ-PLUG）、web 资产内容（REQ-WEB）、非功能（REQ-NFR）；本域只在“把这些文件按规则打包/安装”层面定义行为。
- 版本基准：本文件基于 2026-12-03 `golang-rebuild` 分支的 build 文件快照；P1-WP10 已 100% 行覆盖并通过 lead 独立复验（9/9 cases, 549 assertions）。

---

## 附录 A — 产物目录树（规范性，逐字节/逐文件）

### A.1 Windows 便携产物（W1，ATS Co-Driver/）

    ATS Co-Driver/
      ats-co-driver.exe                  Go 单二进制（launcher/server/tools/version/help）
      plugin/                            ADR-015 插件（B2：ats_codriver.dll shim + Go sidecar）
      codriver.ico                       ICO（sealed 资产）
      LICENSE.txt                        GPL 全文
      THIRD-PARTY-NOTICES.txt            Go 基线生成（§4）
      build-manifest.json                PIPE-011（必需）
      ATS Co-Driver.cmd                  可选兼容包装（§13.2；不得引用 node/app）
    （禁止：node/、app/、native/、tools/、app/piper/）

### A.2 macOS 产物（M1/M2/M3/M4，Go）

    dist/
      ATS Co-Driver.app/
        Contents/
          Info.plist                     模板 IPL + 版本替换
          PkgInfo                        APPL????
          MacOS/ATS Co-Driver            Go 单二进制（0755；不再是 launcher.sh）
          Resources/
            plugin/                      ADR-015 插件（shim dylib x86_64 + Go sidecar）
            piper/                       外置 Piper（可选）
            icon.icns                    sealed 图标（源存在时）
            LICENSE.txt                  GPL
            THIRD-PARTY-NOTICES.txt      Go 基线生成（§4）
      ATS-Co-Driver-<version>-macOS.zip  ditto 打包（stage 见 ART-010）
      Uninstall ATS Co-Driver.command    UNS（0755）
      README-macOS.txt                   模板 + 版本替换（Go 文案）
      .metadata_never_index              空文件
      build-manifest.json                PIPE-011
    （禁止：Resources/node/、Resources/app/、Resources/web/、Resources/resources/、Resources/maplibre/）

### A.3 macOS Info.plist 键值

见 §13.3 全表（15 个键，顺序与模板一致；plutil -lint 必须通过）。

### A.4 THIRD-PARTY-NOTICES 模板骨架

```text
ATS Co-Driver — third-party software notices        （macOS 用 ASCII hyphen）
=============================================

ATS Co-Driver is free software under the GNU General Public License v3 or later (LICENSE.txt).
Source code: see the project page. It builds on truckermudgeon/maps (GPL-3.0-or-later).

Not affiliated with or endorsed by SCS Software. American Truck Simulator is a trademark of SCS Software.
No game data is included: the map is built on your PC from your own copy of the game.
The voice model (Piper "Amy") is downloaded on first start from the Piper voice library (rhasspy/piper-voices).
app/resources: Natural Earth data (public domain, naturalearthdata.com) and files from truckermudgeon/maps.

------------------------------------------------------------------------------
<Node.js vX.Y.Z — MIT and others>

<license text…>

------------------------------------------------------------------------------
<...more entries, see §13.4...>
```

## 附录 B — 源码锚点摘要（供交叉评审）

> 说明：附录 B 为 P1 原实现锚点，仅作 cross-review legacy 证据；Go 成品实现以 ADR-013/ADR-015、06-go-design/build-system.md 与本文 §0.5/§4/§5 为准。

| 主题 | 锚点 |
|---|---|
| Windows 产物布局/打包 | B:1-17、B:29-37、B:56-88、B:90-98、B:100-128 |
| Windows 安装/卸载 | I:13-39、I:41-58、I:60-62、I:69-86、I:88-115 |
| macOS 产物布局/打包 | M:1-35、M:55-63、M:146-181、M:183-235、M:237-257、M:259-300、M:302-313、M:315-333、M:335-357、M:359-424 |
| 版本（legacy） | launcher.ts:36；I:14；M:93-102；IPL:22-24,34；RDM:15（P0-004 后以 VERSION + -ldflags 为准，见 §5/§0.5） |
| macOS 模板 | IPL:1-36；RDM:1-52；LSH:1-28；UNS:1-124 |
| Piper 构建 | PIP:1-125；M:104-144、M:392-396 |
| 开发工具 | SERVE:1-20；SHOW:1-20；SCENES:1-21；SHOT:1-58；STATS:1-11 |
| P1 证据 | WP10（build/tests/）；RPT（wp-10-build.md §3-§5） |

*（本文件为 P2 草案；P4 实现时若发现新行为，必须先更新本文件再改实现。）*

## 附录 C — P0-004 修订记录（2026-12-03，ADR-013/015 回写）

| 项 | 内容 |
|---|---|
| 触发 | P2 需求评审 P0-004：REQ-BUILD 仍为 Node 产物布局，与 ADR-013（Go 单二进制/embed）冲突 |
| 范围 | ART-001..006、ART-014；IN-003/004/005/014；LIC 全组；VER 全组；§1.1 矩阵、§13.2/13.4/13.5、附录 A.1/A.2；新增 §0.5 规范性 Go 形态 |
| 取代关系 | BUN 组（esbuild TS bundle）与 RT-001/002/011/012 的 Node 运行时/native addon 部分对 Go 成品 superseded；其余 REQ 保留（P1 为 legacy 证据） |
| 引用 | ADR-013（单二进制/CLI/embed/版本源）、ADR-015（插件 B2）、06-go-design/build-system.md（BS-01..13，DIFF-GO-01..18）、06-go-design/cli-lifecycle.md、p5-build-regression-plan.md v0.2、TRACEABILITY-BUILD §12 |
| 门禁 | 127 REQ ID 不变；TRACEABILITY-BUILD 127 行同步；interface-gate C6 复验 PASS（见 TRACEABILITY-BUILD §12） |

