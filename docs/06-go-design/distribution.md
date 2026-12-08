# P7 设计：发行形态与分发（macOS / Windows / Linux）

| 项目 | 值 |
|---|---|
| 状态 | **P7 设计（ADR-037 已定稿；打包实现位于 `internal/build`、`internal/ci`、`.github/workflows`，与本文并行落地）** |
| 编写 | 2026-12-08，docs agent（P7 supervisor/发行文档 owner） |
| 目标 | 定义三个平台的发行产物矩阵、目录布局、安装/升级/卸载路径、Homebrew formula 行为与 caveats、发布 CI 轮廓，以及**刻意不做的部分**（签名/公证/`.app`/brew services/开机自启/托盘） |
| 依据 | ADR-037（决策源）；ADR-013（单二进制）；ADR-001（平台矩阵）；REQ-BUILD §0.5/§0.6、ART/LIC/RT/CI 组；`docs/06-go-design/build-system.md`（BS-01..14）；`docs/06-go-design/supervisor.md`（单一开关与 supervisor 布局）；`internal/build/*.go`（macOS 打包、Windows portable ZIP、Inno）；`internal/ci/*.go`（`package-linux`/`package-macos-dmg`/构建矩阵）；`internal/sys/sys.go`（`CODRIVER_PROGRAM_DIR`）；`.github/workflows/*.yml` |
| 读者 | 发行/打包 owner、CI owner、维护者（tap 与 release 维护）、README/支持文档作者、后续接手者 |
| 范围 | 三平台产物、布局、formula、升级/卸载、release CI、用户体验 caveats、非目标 |
| 范围外 | supervisor 内部状态机（`supervisor.md`）、构建管线细节与可复现性（`build-system.md`）、插件 ABI（REQ-PLUG）、应用内行为（REQ-*） |
| 写作用域 | 仅本文件 |

## 0. 摘要

**发行 = 一个产品二进制的三种标准壳：**

| 平台 | 主要安装方式 | 产物 | 用户实际操作 |
|---|---|---|---|
| macOS | **Homebrew（自定义 tap + 预编译 bottle）** | 每架构 release tarball + bottle | `brew install anyingiit/codriver/ats-co-driver`，然后运行 `ats-co-driver` |
| Windows | **便携 zip**（可选 Inno 安装器） | `ATS-Co-Driver-<version>-win-x64.zip` | 解压，双击 `ats-co-driver.exe` |
| Linux | **tar.gz 便携包** | `ats-co-driver-<version>-linux-<arch>.tar.gz` | 解压，`./install.sh` 或直接 `./ats-co-driver` |

三条发行路径都遵守同一个单一开关契约（ADR-037、`supervisor.md` §0）：**安装一次，启动一个东西；关掉它，一切结束。** 发行物只是"把二进制和它的外置文件放到标准位置"，不增加服务、不自启、不常驻、不隐藏进程。

**刻意不做（与"没做完"区分开）**：不签名、不公证、不提供 `.app`、不做 `brew services`、不做开机自启、不做托盘/菜单栏常驻、不做自动更新。这些都是**决策**，原因见 §6；后续要加必须另立 ADR。

## 1. 产物矩阵

| ID | 平台/架构 | 形态 | 文件名 | 内容 | 状态 |
|---|---|---|---|---|---|
| MAC-1 | macOS arm64 | release tarball（`brew` 安装源） | `ats-co-driver-<version>-macos-arm64.tar.gz` | `ats-co-driver`、`plugin-sidecar`、`plugin/ats_codriver.dylib`、`licenses/`、`README.md`、`build-manifest.json` | 目标（P7） |
| MAC-2 | macOS arm64 | **预编译 bottle** | `ats-co-driver--<version>.arm64_sequoia.bottle.tar.gz` | formula 的 `libexec/` 树（同上内容） | 目标（P7） |
| MAC-3 | macOS arm64 | Homebrew formula | tap 仓库 `anyingiit/homebrew-codriver` 的 `Formula/ats-co-driver.rb` | 从 MAC-1 的 sha256 渲染 | 目标（P7） |
| WIN-1 | Windows x64 | **便携 zip（主产物）** | `ATS-Co-Driver-<version>-win-x64.zip` | `ats-co-driver.exe`、`plugin-sidecar.exe`、`plugin/ats_codriver.dll`、`LICENSE.txt`、`THIRD-PARTY-NOTICES.txt`、`README-PORTABLE.txt`、`build-manifest.json`（`installMode: "portable-user"`、`requiresAdmin: false`） | 已实现（`internal/build/windows_portable.go`） |
| WIN-2 | Windows x64 | Inno 安装器（**可选**） | `ATS-Co-Driver-Setup-<version>.exe` | 安装树 = WIN-1 布局 + 快捷方式/防火墙/卸载项 | 可选（`internal/build/windows.go`；保留，不阻断 P7） |
| LNX-1 | Linux amd64（arm64 同构） | tar.gz 便携包 | `ats-co-driver-<version>-linux-amd64.tar.gz` + `.sha256` | `ats-co-driver`、`plugin-sidecar`、插件 `.so`、`assets/`、`licenses/NOTICE`、`LICENSE`、`README.md`、`ats-co-driver.desktop`、`install.sh` | 已实现（`internal/ci/package.go` 的 `package-linux`） |
| SRC | 全平台 | 每个 release 附 `sha256` | `*.sha256` / release 内的汇总清单 | 三平台全部产物 | 目标（P7） |
| SHIM | 全平台 | 游戏插件 shim | `.dylib` / `.dll` / `.so` | 随包分发（`plugin/`）；C++ 构建链见 REQ-PLUG | 既有 |

架构边界：产品二进制 = 宿主架构（macOS arm64 / Windows x64 / Linux amd64）；**游戏插件 shim 在 macOS 是 x86_64**（游戏经 Rosetta 运行，REQ-PLUG/ADR-015），Windows/Linux 与宿主一致。打包时不得把两种架构混放导致加载错误；macOS 的 `.dylib` 架构必须在 manifest 中记录。

> 命名以 `internal/build` 的 `DeriveNames`/`WinPortableOptions` 与 `internal/ci` 的 `package-linux` 为准；上表是**发行契约名**（release 资产名），实现内部目录名可不同。

## 2. 目录布局

### 2.1 macOS：Homebrew `libexec` 布局

Homebrew 的约定是"formula 拥有自己的目录"，因此二进制与它的全部外置文件**整棵放进 `libexec`**，只在 `bin/` 放一个 wrapper：

```
$(brew --prefix)/Cellar/ats-co-driver/<version>/   （= libexec，formula 安装根）
  ats-co-driver                      产品二进制（supervisor 默认入口）
  plugin-sidecar                     插件 sidecar 子进程
  plugin/
    ats_codriver.dylib               游戏插件 shim（x86_64）
  piper/                             可选：Piper 语音运行时（若该 release 打包）
  licenses/
    LICENSE                          GPL-3.0-or-later
    THIRD-PARTY-NOTICES.txt          Go runtime/modules、MapLibre、Piper、SCS SDK 等
  README.md
  build-manifest.json

$(brew --prefix)/bin/ats-co-driver     wrapper（脚本，formula 写入）
```

wrapper 是**唯一**需要导出程序目录、也是唯一需要钉死单一开关入口的地方：既有代码用 `<ProgramDir>/plugin/ats_codriver.dylib` 定位插件（REQ-LAUNCH HOME-001；`internal/sys/sys.go` 的 `ProgramDir`/`CODRIVER_PROGRAM_DIR`），而无参启动就是单一起点（显式写法 `supervise` 等价）。wrapper 等价于：

```sh
#!/bin/sh
export CODRIVER_PROGRAM_DIR="<HOMEBREW_PREFIX>/opt/ats-co-driver/libexec"   # 由 formula 在安装时写死实际前缀
exec "$CODRIVER_PROGRAM_DIR/ats-co-driver" "$@"
```

要点：

- 用 `opt/ats-co-driver/libexec`（稳定路径）而不是 `Cellar/<version>`，升级后 wrapper 不需要重写指向。
- `CODRIVER_PROGRAM_DIR` 覆盖**只在 wrapper 中设置**；直接运行 `libexec/ats-co-driver` 时退化为二进制所在目录（同目录下 `plugin/` 也在，因此同样可用）。
- sidecar 的查找顺序实现了多布局兼容（`plugin-sidecar`、`plugin/ats-codriver-sidecar`、`ats-codriver-sidecar`），libexec 平铺布局命中第一种；不要求额外配置。
- 用户数据不在 `libexec`：仍写 `~/Library/Application Support/ATS Co-Driver/`（REQ-LAUNCH-HOME-001），`brew upgrade`/`brew uninstall` 不碰它。

### 2.2 Windows：便携 zip 布局

```
ATS-Co-Driver-<version>-win-x64/        （解压后任意目录，无需管理员）
  ats-co-driver.exe                     console-subsystem；双击即启动 supervisor
  plugin-sidecar.exe                    隐藏子进程
  plugin/ats_codriver.dll               游戏插件 shim（x64）
  LICENSE.txt
  THIRD-PARTY-NOTICES.txt
  README-PORTABLE.txt                   便携说明（首启/防火墙/文件清单/非官方声明）
  build-manifest.json                   installMode=portable-user、requiresAdmin=false
```

- **console-subsystem 是刻意的**：它就是那个"开关"——一个可见的控制台窗口；关掉窗口 = 关闭全部（`supervisor.md` §5）。不做 GUI 子系统窗口，因为那会让用户以为关掉了、实际后台还在跑（或反之）。
- supervisor 以隐藏方式启动 sidecar/server，**不产生额外可见窗口**；两者输出重定向并 tee 到 console 与既有日志。
- Inno 安装器（WIN-2，可选）安装到 `Program Files` 时，只是同一棵树的托管版：开始菜单快捷方式、防火墙规则、卸载项；用户数据仍在 `%LOCALAPPDATA%/ATS Co-Driver/`。便携版与安装版可共存数据，但不应同时运行（单实例锁在 `<HOME>` 上）。
- 便携版**不需要管理员**；唯一可能触发提权的是第一次把插件复制进游戏目录（游戏在 `Program Files` 时由 Windows 弹 UAC，应用内置引导文案，见 REQ-LAUNCH-PLUGIN-005）。

### 2.3 Linux：tar.gz 布局

```
ats-co-driver-<version>-linux-amd64/
  ats-co-driver                        产品二进制
  plugin-sidecar                       sidecar 子进程
  ats_codriver.so                      游戏插件 shim（SCS Linux SDK 可用时；缺失则按无插件构建并在 README 说明）
  assets/                              sealed 静态资产副本（web/maplibre/generator-resources/icons/plugin-sdk + asset-manifest.json）
  licenses/NOTICE                      第三方许可汇总
  LICENSE
  README.md
  ats-co-driver.desktop                桌面项模板（Exec 由安装脚本改写）
  install.sh                           用户级安装脚本（无 root）
```

- `install.sh` 是**用户级**脚本：把整棵目录复制到 `~/.local/opt/ats-co-driver`，并在 `~/.local/bin` 放 `ats-co-driver` 入口（wrapper 导出 `CODRIVER_PROGRAM_DIR` 指向 `~/.local/opt/ats-co-driver`）、在 `~/.local/share/applications` 安装改写过的 `.desktop`。**不使用系统包管理器、不写 `/usr`、不注册 systemd 服务。**
- 不安装时也可以直接解压运行 `./ats-co-driver`（数据写 XDG 路径）。`install.sh` 只是让桌面环境能找到它。
- 插件 `.so` 的落地位置必须让 `<ProgramDir>/plugin/ats_codriver.so` 成立（`supervisor.md` §6 的插件定位规则）；实现上包内插件应放在 `plugin/` 子目录，wrapper/安装布局不得只把 `.so` 放包根——**这是与当前 `package-linux` 输出的一处待对齐项**（见 §8）。
- 没有系统安装器、没有 `.deb`/AppImage 承诺（`internal/ci` 有 `package-linux-deb` 的实验性树构建，不作为 P7 发行契约）。

## 3. Homebrew formula 行为与 caveats

**tap**：`anyingiit/homebrew-codriver`（**自定义 tap，不是 homebrew-core**；homebrew-core 不接受本产品，也没有必要提交审核）。用户命令：

```sh
brew tap anyingiit/codriver
brew install ats-co-driver
```

formula 行为（`Formula/ats-co-driver.rb`，由发布 CI 从 release tarball 的 sha256 渲染）：

1. 每个架构（`arm64_sequoia`；如未来支持 Intel 则 `ventura`/`sonoma`）一个预编译 bottle；bottle 内是 `libexec/` 树。**预编译 bottle 优先**，用户不需要本地编译（也不需要 Xcode CLT）。
2. `url`/`sha256` 指向 GitHub Release 的 `ats-co-driver-<version>-macos-<arch>.tar.gz`；CI 在 tag 发布后自动改写 formula 的两个 sha256（tarball 与 bottle）并提交到 tap。
3. 安装动作：`libexec.install <树>`（含二进制、sidecar、`plugin/`、`licenses/`、`README.md`、`build-manifest.json`、可选 `piper/`）。
4. 写 `bin/ats-co-driver` wrapper：`export CODRIVER_PROGRAM_DIR="<prefix>/opt/ats-co-driver/libexec"` + `exec .../ats-co-driver "$@"`（无参启动即单一开关）。
5. `caveats` 必须讲清单一开关契约与 macOS 摩擦，原文大意：

```
ATS Co-Driver runs in the foreground: start it with `ats-co-driver` and keep the
terminal/console open while you play. Closing it (Ctrl+C, closing the window)
stops everything; nothing is installed as a service and nothing starts at login.

First run: the app finds American Truck Simulator and installs the game plugin.
The plugin must be written into the game's .app; macOS 13+ may ask you to allow
"ATS Co-Driver" under System Settings > Privacy & Security > App Management.

Quit Co-Driver before `brew upgrade` or `brew uninstall`: the formula cannot
reliably stop a running app for you. User data (map, voice, settings) lives in
~/Library/Application Support/ATS Co-Driver and is not touched by brew.

Homebrew installs developer tooling; it is not a consumer app-store experience.
```

6. **升级**：`brew upgrade ats-co-driver`；应用**从不自更新**（没有更新器、没有后台下载）。升级前用户必须自己退出应用（见 caveats）。
7. **卸载**：`brew uninstall ats-co-driver` 删除 `Cellar` 内容与 wrapper；**用户数据保留**（明确写在 caveats；如需彻底删除让用户手动删 `~/Library/Application Support/ATS Co-Driver`）。公式不提供 `zap` 的默认行为（避免误删地图/语音），如提供也只作为显式 `brew uninstall --zap` 的可选项并在 README 说明。
8. **不做 `brew services`**：本产品不是常驻服务，没有 `service do` 段；`brew services start` 没有意义。用户若尝试，应得到"这不是服务"的文档说明而不是半工作状态。

## 4. 更新与卸载故事

| 平台 | 升级 | 卸载 | 用户数据 | 应用自更新 |
|---|---|---|---|---|
| macOS（brew） | `brew upgrade ats-co-driver`（先退出应用） | `brew uninstall ats-co-driver` | 保留在 `~/Library/Application Support/ATS Co-Driver` | **无**（发行说明写死） |
| Windows（便携） | 下载新 zip，退出应用，覆盖解压到同一目录（或解压到新目录） | 直接删除目录；如需清插件，按 `plugin-paths.txt` 记录逐个删游戏内插件 | 保留在 `%LOCALAPPDATA%/ATS Co-Driver` | **无** |
| Windows（Inno，可选） | 运行新 `Setup.exe`（PrepareToInstall 停旧进程后覆盖） | 控制面板卸载；卸载项删除开始菜单/防火墙规则并按记录清理插件 | 卸载时询问/保留（沿用既有 Inno 行为） | **无** |
| Linux（tar.gz） | 解压新包 → 重新运行 `install.sh` | 删除 `~/.local/opt/ats-co-driver`、`~/.local/bin/ats-co-driver`、桌面项 | 保留在 `~/.local/share/ats-co-driver`（XDG） | **无** |

共同点：**更新是用户动作**；没有任何平台有后台自动更新、静默升级或"检查更新"网络请求。每个平台的发行说明都必须包含"退出应用后再升级/卸载"和"用户数据在哪"。

## 5. 发布 CI 轮廓

目标：**tag 触发、托管 runner、三平台矩阵、可校验、可复现地渲染 formula**。当前仓库已有 `.github/workflows/ci.yml`（build/test/plugin/race/browser 等）与 `contributor-ci.yml`/`host-baseline.yml`/`realdata.yml`；release 工作流是 P7 新增项（尚未落地，勿在文档中声称已存在）。

建议流程（`.github/workflows/release.yml`，tag `v*` 触发，`contents: write` 仅 release job）：

```
push tag v<version>
  ├─ job build-macos   (macos-14,  arm64)
  │    setup-go(go.mod) → shim-build（x86_64 dylib）→ go build 产品二进制
  │    → 组装 MAC-1 tarball → sha256 → 上传 artifact
  ├─ job build-windows (windows-latest 或 ubuntu 交叉)
  │    shim-build-windows（mingw-w64）→ go build ats-co-driver.exe / plugin-sidecar.exe
  │    → windows-portable ZIP（`codriver-build win-portable`）→ sha256
  │    → 可选 Inno（ISCC，windows runner）→ sha256
  ├─ job build-linux   (ubuntu-24.04)
  │    go build linux/amd64 → `codriver-ci package-linux` → tar.gz + sha256
  │    （arm64 同构，出现即同 job 交叉构建 + 同形打包）
  ├─ job publish       (needs 全部 build；可用 environment 保护)
  │    创建 GitHub Release，上传三平台全部产物 + sha256 清单
  │    渲染 tap 的 Formula/ats-co-driver.rb（tarball sha256 + bottle sha256）
  │    提交/PR 到 anyingiit/homebrew-codriver（或由维护者合并）
  └─ （nightly/手动）bottle 构建在 macos runner 上 `brew install --build-bottle` +
        `brew bottle`，产出 MAC-2 并回填 formula
```

约束与约定：

- 矩阵与工具链 pin 沿用 `internal/build/ci.go` 的 `DefaultCIMatrix`/`ToolchainPins`（Go 1.27.4；Inno 7 可选；Xcode CLT；gcc 13）。
- 每个产物**必须**有 sha256 并在 release notes/清单中列出；formula 的 sha256 只能来自发布产物，不得手写。
- 可复现性口径沿用 `build-system.md` §7（payload digest、trimpath、`-buildvcs=false`、固定 ldflags、排除 mtime/manifest builtAt）；release job 不引入新的非确定性输入。
- 不签名、不公证 → release job **不需要**任何证书/密钥/secrets（与本仓库"无长期 secrets"的现状一致，ADR-036）。
- 自托管 macOS runner 不参与 release（release 用托管 runner；真实游戏数据车道与本流程无关，见 ADR-036）。
- 失败语义：任一平台打包失败 → 不发布该版本（三平台一起发，避免版本漂移）；formula 渲染失败 → 只发 GitHub Release，tap 由维护者手动更新并在 release notes 标注。

## 6. 刻意不构建的部分（非目标）

| 项 | 决策 | 原因 |
|---|---|---|
| Apple 代码签名（Developer ID） | **不做** | 需要付费证书与维护；本产品经 Homebrew 分发，用户已接受"trust the tap"；签名是发行摩擦的优化，不是正确性需求 |
| Apple 公证（notarization） | **不做** | 同上；公证是 Gatekeeper 双击体验的优化，而产物是 CLI/Homebrew 形态，不承诺双击 |
| `.app` bundle / cask | **不做（后续可能的壳）** | `.app` 需要 Info.plist/图标/签名/公证一整套；supervisor 本身不依赖 bundle。未来若做，只应是复用同一 supervisor 的**外壳**（cask 或 .app），不得改变单一开关语义；届时另立 ADR |
| Windows Authenticode 签名 | **不做（推荐但不要求）** | 签名能降低 SmartScreen 摩擦，但与正确性无关；无证书时用户点"仍要运行"即可。若维护者获得证书，可作为后续增强（不改代码路径） |
| `brew services` | **不做** | 产品是前台应用而非服务；注册 launchd 会制造"关了窗口还在跑"的假象，违背单一开关 |
| 开机自启 / 登录项 | **不做** | 同上；班长驻属于托盘/服务形态，本产品明确不是 |
| 托盘/菜单栏常驻 | **不做** | 常驻需要 GUI 事件循环与平台 API，且会让"关掉它"的含义变模糊 |
| 应用内自动更新 | **不做** | 更新由平台工具（brew）或用户手动替换负责；自更新需要签名/权限/回滚，且与 Homebrew 所有权冲突 |
| 系统安装器（Linux 的 deb/rpm/systemd） | **不做（P7）** | 用户级 tar.gz + `install.sh` 已满足需求；系统集成会增加权限与卸载风险 |
| 应用商店（Mac App Store / Microsoft Store） | **不做** | 需要签名、沙箱、审核；本产品依赖游戏目录写入，沙箱模型不兼容 |
| 独立更新服务器 / 遥测上报 | **不做** | 离线可用是既有原则（REQ-BUILD SEC/CI）；发布只依赖 GitHub Release |

## 7. 各平台用户可见摩擦（必须如实写进 README/发行说明）

| 平台 | 摩擦 | 说明/缓解 |
|---|---|---|
| macOS | **Homebrew 是开发者工具，不是消费级安装体验** | 目标用户被假定能装 Homebrew、能开终端；README 不承诺"普通用户双击即可用" |
| macOS | **macOS 13+ App Management 权限** | 首次把插件写入游戏 `.app` 时，系统会要求允许本应用修改其他应用；拒绝则插件步骤失败并在健康页给出授权路径（系统设置 > 隐私与安全性 > 应用管理），可重试 |
| macOS | Gatekeeper/未签名二进制 | Homebrew 安装路径通常不触发 Quarantine；若用户手动下载 tarball 解压运行，可能出现"无法验证开发者"，需右键打开或 `xattr -d com.apple.quarantine`（README 说明） |
| macOS | 升级/卸载前必须退出应用 | formula 不会替你杀进程（不可靠且可能丢数据）；caveats 明确要求先退出 |
| Windows | SmartScreen（未签名） | 首次运行 `ats-co-driver.exe` 可能提示"Windows 已保护你的电脑"；README 说明"更多信息 → 仍要运行"；Authenticode 签名是后续可选项 |
| Windows | 控制台窗口必须保持打开 | 这就是开关；关掉窗口即退出（`supervisor.md` §5）。不做最小化到托盘 |
| Windows | 防火墙提示 | dashboard 需要局域网访问时会弹 Windows 防火墙（仅专用/私有网络）；拒绝只影响手机/平板访问，本机浏览器不受影响 |
| Windows | 首次插件安装可能需要 UAC | 游戏在 `Program Files` 时由应用引导提权复制；用户拒绝则给出手动复制路径 |
| Linux | 无系统集成 | 需要用户把 `~/.local/bin` 放进 `PATH`（`install.sh` 会提示）；桌面项由脚本安装，不写系统目录 |
| 全平台 | 首次启动慢 | 第一次要从游戏文件建地图（分钟级）；健康页显示进度。之后启动只需加载，数秒级 |
| 全平台 | 单实例 | 同时只能运行一个实例；第二次启动只会打开已在运行实例的控制页（不是错误） |

## 8. 待对齐项（实现/文档落地时由 lead 裁决）

1. **tap 名与 formula 名**：本文按 `anyingiit/homebrew-codriver` + `ats-co-driver` 写；若发布仓库用别的组织/名称，需同步改 README、ADR-037 与 caveats。
2. **release 工作流文件名**：本文写 `release.yml`（尚未创建）；若拆成 `release.yml` + `bottle.yml`，以实际为准。
3. **macOS 架构矩阵**：P7 只承诺 arm64；若同时发 Intel bottle，formula 与产物名需扩展（本文按 arm64 单架构写）。
4. **Linux 插件 `.so` 位置**：`supervisor.md`/既有代码按 `<ProgramDir>/plugin/ats_codriver.so` 查找，而当前 `package-linux` 把 `.so` 放在包根。发行契约应以 `plugin/` 子目录为准（或 wrapper 指向的 `CODRIVER_PROGRAM_DIR` 选在含 `plugin/` 的层级）。**发布前必须对齐，否则 Linux 上插件步骤会"找不到插件"。**
5. **`install.sh` 的 `~/.local/bin` wrapper**：当前实现把包复制到 `~/.local/opt/ats-co-driver` 并只装 desktop 项；本文的契约要求同时写 `~/.local/bin/ats-co-driver` wrapper（导出 `CODRIVER_PROGRAM_DIR`）。以最终 `internal/ci` 实现为准并回写本文。
6. **用户数据目录名**：macOS 用 `ATS Co-Driver`（REQ-PLAT 既有），Linux 用 `ats-co-driver`（XDG，`internal/sys` 已实现），Windows 用 `ATS Co-Driver`；README 三平台分别写清楚，不要统一成一个名字造成误导。
7. **bottle 的 macOS 版本代号**（如 `arm64_sequoia`）随构建 runner 的 macOS 版本变化；formula 渲染脚本必须从 runner 实际值生成，不得硬编码。
