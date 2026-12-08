# P4 前置设计：Go 构建 / 打包系统

| 项目 | 值 |
|---|---|
| 状态 | **P4-prep 设计（proposal，待 lead 评审；不改代码）** |
| 编写 | 2026-12-03，build-scripts agent（P1-WP10 / REQ-BUILD / TRACEABILITY-BUILD / P5 打包回归计划 owner） |
| 目标 | 定义 P4 Go 成品（单二进制 + 静态资产 + 外置插件/Piper）的构建管线、三平台产物、资产/许可、版本注入、可复现性、CI 集成、构建 CLI 与风险；与 task-71 的“Go 成品 CLI/进程生命周期契约”（06-go-design/cli-lifecycle.md）互补 |
| 输入依据 | 00-master-plan §2/§3.2/§4/§5/§7、ADR-001/002/003/010/012、REQ-BUILD（127 REQ）与 TRACEABILITY-BUILD、05-interfaces/build.ts + INTERFACE-MAP-BUILD、06-go-design/cli-lifecycle.md（D1–D12）、reports/p5-build-regression-plan.md、reports/wp-10-build.md（D1–D10）、REQ-PLUG/REQ-LAUNCH/REQ-PLAT、STATUS D5（clean-room 隔离） |
| 交付物 | 本文件（设计）；P4 实施时产出 build tool 代码（clean-room 仓库）+ 三平台构建/CI 脚本，P5 按 p5-build-regression-plan 验证 |
| 读者 | lead、P4 实现者、task-70 插件 spike owner、P5/P6/P7 执行者、CI 设计者 |
| 范围 | 构建/打包系统本身：构建 CLI、Go 编译与链接策略、插件构建链、资产嵌入/封印、版本注入、macOS 签名/归档、Windows Inno、Linux 产物、许可/公告、可复现性、CI、构建验证；**不含**产品运行期 CLI/进程行为（task-71）、插件 ABI 细节（task-70）、需求/接口定义（已有文档） |
| 写作用域 | 仅本文件 |

## 0. 摘要与推荐决策

**推荐形态：与 cli-lifecycle.md 对齐的“单 Go 二进制 ats-co-driver + 静态资产 go:embed + 外置 Piper/游戏插件”**。构建系统是一个独立的 Go 工具（不随产品分发），在目标平台原生主机（或 CI runner）上产出三平台安装包；**P4 Go 成品不再带 Node runtime、不再有 app/*.mjs / tools/*.mjs / node/ / native/*.node**，这是相对 P1 构建脚本的最大有意差异，P5 打包回归计划必须同步更新（见 §10/§12 BS-DEC-12）。

| 编号 | 决策点 | 推荐 | 备选/代价 | 状态 |
|---|---|---|---|---|
| BS-01 | 构建工具形态 | 独立 Go 程序 cmd/codriver-build（与产品同 module、不嵌入产品二进制）；make/脚本仅薄包装 | Node 构建脚本：与“100% Go 重构”冲突且 clean-room 禁止读原 src | 推荐 |
| BS-02 | 产品二进制形态 | 单二进制 ats-co-driver（Windows .exe；macOS Contents/MacOS/ATS Co-Driver），子命令 launcher/server/tools（task-71 D1/D2） | 多二进制：签名/路径/版本漂移代价高 | 依赖 task-71 批准 |
| BS-03 | 资产策略 | web/maplibre/generator resources go:embed 进产品二进制；图标/Info.plist/README/卸载脚本作为构建资产；外置 piper/plugin 不进 embed | 全外置：文件可缺/可改，安装包易损坏 | 依赖 task-71 D3 |
| BS-04 | TS 打包 | **P4 Go 成品不调用 esbuild**（无 TS bundle）；esbuild 仅在 P2-W3 TS 重实现验证期使用 | 为保持字节 parity 继续 bundle TS：违背 Go 成品目标 | 推荐（P5 差异见 §10） |
| BS-05 | 构建产物原子性 | 构建到 out 下的 .stage-<runid>/，全部验证通过后原子替换已知产物；失败保留旧产物+清理临时 | 原脚本边删边写：失败留半成品（P1 已知） | 推荐（构建器改进，非产品差异） |
| BS-06 | clean-room 资产摄入 | 静态资产（web/maplibre/resources/图标/可选 C++ 插件二进制/Piper）以 **sealed assets**（manifest + sha256 + 来源/许可证）进入 clean-room 仓库；不复制任何原 TS 产品源码 | 从原仓库直接读取 src：违反 STATUS D5/clean-room | **需 lead/ADR 批准（BS-DEC-01）** |
| BS-07 | 插件构建 | 二选一（task-70 结果决定）：(a) Go c-shared 插件 go build -buildmode=c-shared；(b) 保留 C++ 插件，按平台工具链构建（MSVC x64 / clang x86_64 / gcc） | 混用会导致 ABI/构建链复杂 | 依赖 task-70 |
| BS-08 | Windows 安装器 | 继续用 **Inno Setup 7**（Windows-only 外部工具；构建器生成 .iss 并调用 ISCC） | 纯 Go 安装器（自解压/MSI）：工期/签名/卸载体验风险大 | 推荐（P5 继续对照安装行为） |
| BS-09 | macOS 签名/归档 | 保留 ad-hoc codesign（逐 Mach-O + --deep + verify）与 ditto zip；不引入公证（与现产品一致） | Developer ID/公证：需证书/费用，P6 再评估 | 推荐 |
| BS-10 | Linux 产物 | P6：tar.gz（便携目录）+ 可选 .desktop；AppImage/deb 延后（Q-BUILD-03） | 现在就做 deb/AppImage：P5 无原实现对照 | P6 决策 |
| BS-11 | 版本注入 | VERSION 单源 → ldflags -X 注入 internal/version（task-71 D12）；Info.plist/iss/README/zip 名/manifest 全部派生；缺失/非法失败 | 保持原双源：D1 债务 | 推荐（有意差异） |
| BS-12 | 可复现性 | go.mod/go.sum 锁定 + 固定 Go toolchain + trimpath/buildvcs=false + 固定 ldflags；两构建 payload digest 相等（可复现口径见 §7） | 不要求：P6 CI 门禁无法建立 | 推荐 |
| BS-13 | CI | GitHub Actions 三平台矩阵（windows-latest/macos-14/ubuntu-24.04），本地 Makefile/脚本等价 | 自建 runner：P6 前成本高 | 推荐 |
| BS-14 | 与 P5 的关系 | P5 打包回归计划需按本设计更新产物矩阵/差异表（DIFF-GO-01..），否则 P5 会把“单二进制/无 Node/许可变更”误判回归 | 保持 P5 原矩阵：必然假失败 | **需 lead 批准 P5 计划修订（BS-DEC-12）** |

## 1. 背景、输入与约束

### 1.1 从原实现到 Go 成品的变化（构建视角）

| 维度 | 原实现（P1 build scripts） | Go 成品（本设计 + task-71） |
|---|---|---|
| 产品入口 | 4 个 Node ESM bundle（launcher/server/tools parser/generator）+ Node runtime | **1 个 Go 二进制**，子命令重新分派（launcher 默认；server/tools/version/help） |
| Web/资源 | app/web、app/resources、app/maplibre 目录复制 | **go:embed** 进二进制；运行期可用 CODRIVER_WEB_DIR/MAPLIBRE_DIR/RESOURCES_DIR 覆盖（task-71 D3） |
| Node runtime | node/node.exe / Contents/Resources/node/node | **取消**（用户无需安装/携带 Node） |
| native addon | app/native/{cityhash,gdeflate}.node（parser 原生扩展） | **取消**（Go 原生实现 parser/SII/cityhash/gdeflate） |
| 游戏插件 | C++ 预编译 build/out/ats_codriver.dll/.dylib | Go c-shared 或保留 C++（task-70 决定）；产物作为外置 plugin/ 文件 |
| Piper | app/piper/（macOS 缓存构建/可选） | 外置 piper/ 目录；Windows 仍用系统语音（不打包）；Linux P6 决策 |
| 安装器 | Inno：program=node/node.exe，快捷方式指向 .cmd | Inno 更新：program={app}/ats-co-driver.exe；快捷方式指向 exe/.cmd；卸载按新进程名 |
| macOS 启动 | launcher.sh → node launcher.mjs | Contents/MacOS/ATS Co-Driver 直接是 Go 二进制；日志路径/行为保持（cli-lifecycle §1.2） |
| 许可公告 | Node/Piper/MapLibre/bundled npm packages | Go 运行时 + Go modules + MapLibre + Piper/eSpeak/ONNX（若打包）+ 自有 GPL；**Node/esbuild/npm 条目取消** |
| 版本 | 三处手写/回退（D1） | VERSION 单源 + ldflags + 模板派生（D1 修复） |
| 构建脚本 | Node .mjs（Windows-only / macOS-only 两份） | **单 Go 构建工具**，三平台 target，native-host 构建 |

### 1.2 约束（设计必须满足）

1. **clean-room（STATUS D5）**：P3/P4 在 ~/Workspace/ats-co-driver-golang 独立仓库执行，禁止读取原 src；Go 仓库只允许 requirements/interfaces/Go 测试 + **sealed 静态资产**（需 ADR 例外，见 BS-DEC-01）。
2. **线路契约冻结（ADR-002）**：用户数据布局、HTTP/WS、tools CLI 参数/输出、安装/卸载用户可见行为保持不变；构建内部形态（单二进制/embed）不属于线上契约，但**安装包文件布局/快捷方式/防火墙/卸载行为**属用户可见，P5 需对照（见 §10）。
3. **平台支持（ADR-001）**：P4/P5 保真 Windows x64 + macOS arm64；Linux 属 P6 必达。
4. **构建不能依赖 Node 运行时**（master plan §3.2 把 Node runtime 列为不重构第三方组件；Go 成品不携带 Node）。
5. **构建必须可复现/可审计**（P6 门禁；P5 计划 DB-11）。
6. **许可证合规**：所有嵌入/外置第三方资产必须有许可文本进入 THIRD-PARTY-NOTICES；GPL 主许可保留。
7. **不在本设计改产品行为**：所有差异必须登记到 §10“有意差异”，不得静默发生。

### 1.3 与 task-71 的分工

| 文档 | 负责 |
|---|---|
| cli-lifecycle.md（task-71） | 产品运行期：成品形态（单二进制/子命令）、CLI/env 契约、进程生命周期、就绪/退出、单实例、日志/stdout、P5 可注入性 |
| 本文件（task-73） | 构建期：仓库/模块布局、构建工具 CLI、Go 编译/链接、插件构建链、资产封印与嵌入、版本注入、三平台打包、签名、许可生成、可复现性、CI、构建验证 |
| 交集 | 单二进制/embed 决策（task-71 D1/D3）与版本注入（D12）以 task-71 为产品契约；本文件给出构建实现方式，不重复产品行为定义 |

## 2. 仓库、模块与目录设计（clean-room 仓库）

### 2.1 仓库职责

- P3/P4 的 clean-room 仓库：~/Workspace/ats-co-driver-golang（独立 git）。本设计约束其构建所需布局。
- P4/P5 完成合并回主仓库后，Go 工程放入 golang/（master plan §5）；本设计的相对路径以 Go 仓库根为基准，合并后前缀为 golang/。
- 原 src/ 不进入 Go 仓库；静态资产按 sealed assets 例外进入（BS-06）。

### 2.2 建议目录布局

    ats-co-driver-golang/
      go.mod / go.sum                    # module 例：github.com/<org>/ats-co-driver（P4 定）
      VERSION                            # 版本单源（D1）；SemVer 一行
      README.md
      LICENSE                            # GPL-3.0-or-later（与原产品一致）
      docs/requirements/ docs/contracts/ # 由主仓库同步的需求/接口（clean-room 允许）
      cmd/
        ats-co-driver/main.go            # 产品单二进制入口（子命令分派）
        codriver-build/main.go           # 构建工具入口（不随产品分发）
      internal/
        version/                         # VERSION 加载 + ldflags 变量
        cli/                             # 产品子命令解析（task-71）
        launcher/ server/ platform/      # 产品逻辑（P4）
        parser/ generator/ mapdata/      # 工具逻辑（P4）
        assets/                          # go:embed 静态资产（校验入口）
          embed.go                       # go:embed web maplibre resources
          web/ maplibre/ resources/      # 封印资产副本（hash 校验）
        build/                           # 构建系统实现（本设计 §3）
          pipeline/ packager/ plugin/ license/ manifest/ verify/
      assets/                            # sealed 资产原件（manifest 驱动）
        manifest.json                    # 路径+sha256+来源+许可证（§5.1）
        web/ maplibre/ resources/ icon/ templates/
      plugin/                            # 插件构建输入/输出（task-70 决定 C++ 或 Go c-shared）
      testdata/                          # P3/P4 测试 fixture（不含原 src）
      scripts/build-go.sh / build.ps1     # 薄包装（调用 cmd/codriver-build）
      Makefile
      .github/workflows/ci.yml / release.yml

### 2.3 模块与依赖策略

- go.mod 固定 Go 版本（go 指令 + toolchain 指令），依赖仅限 P4 文档批准的清单（标准库优先；地图/协议等库按 P4 决定）。
- go.sum 必须入库；CI 用 GOFLAGS=-mod=readonly 验证无漂移。
- 构建工具与产品同 module（BS-01）：产品二进制只编译被 import 的包；构建工具不链接进产品。P4 用 go list -deps 审计产品依赖图。
- 第三方库许可：每个直接/间接依赖必须有许可证文本进入 notices（§5.2）。

## 3. 构建管线（codriver-build）

### 3.1 阶段总览

    S0 prepare/validate  → S1 assets/version → S2 compile product → S3 plugin
    → S4 stage assemble → S5 sign → S6 package → S7 verify/report

| 阶段 | 输入 | 动作 | 输出 | 失败语义 |
|---|---|---|---|---|
| S0 prepare | VERSION、目标平台/arch、assets manifest、toolchain 探测、输出目录、flags | 校验 VERSION（SemVer）；校验 assets manifest sha256；探测 Go 版本/目标平台工具链（macOS: sips/iconutil/codesign/ditto/plutil；Windows: ISCC；Linux: tar/gcc）；创建 .stage-<runid> | 归一化 BuildRequest、warnings 列表、inputs 摘要 | 非 0（1 构建失败 / 2 用法），不删除已有旧产物（BS-05） |
| S1 assets/version | sealed assets、VERSION | 校验 internal/assets 与资产 manifest 一致；准备图标输入；计算编译期版本变量值 | 资产报告（文件数/哈希）、版本值 | 失败不编译 |
| S2 compile product | Go 源码、GOOS/GOARCH、ldflags、CGO 设置 | go build -trimpath -buildvcs=false -ldflags ...；go vet；go version -m 校验 | 产品二进制（Windows .exe / macOS 无扩展 / Linux） | 非 0，二进制不入 stage |
| S3 plugin | task-70 决定：Go c-shared 或 C++ 源/预编译 | Go: go build -buildmode=c-shared -o <plugin>；C++: 调平台编译器/CMake/Make | ats_codriver.dll/.dylib/.so + 符号/ABI 检查结果 | 非 0；或按 --allow-missing-plugin 写占位（两平台统一，见 §10） |
| S4 stage assemble | 二进制、插件、piper（可选）、模板（cmd/Info.plist/uninstall/README/iss）、LICENSE、notices 生成器输入 | 按平台布局复制/渲染/生成 manifest；权限归一（0755/0644）；只写 stage/out | payload 树 + build-manifest.json | 任一失败丢弃 stage |
| S5 sign | macOS bundle/loose Mach-O | 逐 Mach-O codesign --force --sign -；bundle --deep；--verify --deep --strict；记录签名报告 | 已验证的 .app | 失败非 0；不产出 zip |
| S6 package | stage、flags | macOS: cp -cR/ditto zip（--no-zip 可跳）；Windows: 生成 .iss → ISCC 编译；Linux: tar.gz；keep-app/临时目录清理 | 最终产物 | 失败非 0；不原子替换旧产物 |
| S7 verify/report | 产物 + manifest + 期望输入 | 运行 verify：文件集/版本/许可/签名/权限/manifest 自检；生成 JSON 报告 + 步骤日志/总耗时 | verify 报告 + 退出码 | 任一项失败 → 1（并保留 stage 供诊断） |

### 3.2 原子性与临时目录（BS-05）

- 每次构建使用 <out>/.stage-<runid>/（runid = UTC 时间戳 + 随机短串，或 --run-id 指定）。
- 成功且 verify 通过后：删除旧受管产物（按 target 已知清单），stage 原子 rename 为最终名字；旧产物在 rename 前保持可用。
- 失败：保留 stage + 日志（默认），--clean-on-failure 可删；**不覆盖旧产物**。这是相对原脚本的改进（原脚本先 rm 再写），P5 只把它当构建器行为允许差异（不影响产物内容）。
- 禁止写 --out 之外路径；临时目录在 out 内或系统临时目录（系统临时目录需清理）。

### 3.3 构建工具 CLI（非产品 CLI；与 task-71 产品 CLI 区分）

    codriver-build <command> [flags]

    command:
      build        构建指定 target（默认当前平台）
      verify       校验已有产物（不构建）
      manifest     只生成 build-manifest.json（调试）
      clean        删除受管产物
      version      构建工具版本
      help         用法

    flags:
      --target windows|macos|linux     目标平台（默认 host）
      --arch x64|arm64                 目标架构（默认 host arch）
      --out <dir>                      输出根（默认 ./dist）
      --version-file <path>            默认 ./VERSION
      --commit <sha>                   默认读 git HEAD；可显式覆盖
      --plugin <path>                  预编译插件（跳过 S3；CI 分阶段构建时用）
      --plugin-mode cgo|external       cgo=Go c-shared；external=用 --plugin 或内置 C++ 链
      --piper <dir>                    Piper 运行时目录（macOS；缺省 build/tools/piper-mac 或 --no-piper）
      --no-piper / --no-piper-build    同原语义（PIP 源码构建仅 macOS/可选）
      --allow-missing-plugin           写占位插件（两平台统一，差异见 §10）
      --no-zip / --keep-app            macOS 归档/保留行为（同原语义）
      --assets-dir <dir>               覆盖 sealed assets 根（默认 ./assets）
      --dry-run                       只解析/校验/打印计划，不写产物
      --verbose / --json               日志/机器可读结果
      --timeout <duration>             外部工具超时（默认 10m）
      --run-id <id>                    stage 命名（CI 可重复）
      --reproducible                   强制可复现模式（默认开启；见 §7）

    exit codes: 0=成功（可含警告）；1=构建/校验失败；2=用法错误（与 REQ-BUILD-PIPE-007 对齐）

- 与 task-71 产品 CLI 无冲突：本工具只在开发/CI/发布机使用，不随产品分发；产品二进制内不含本工具。
- 默认 target=host：Windows 目标需 Windows 主机（§4.1），工具在错误 host 上明确报错（E_PLATFORM_UNSUPPORTED），不尝试交叉打包（Go 二进制可交叉编译，但插件/安装器/签名需原生 host）。

## 4. 三平台产物与构建命令

### 4.1 主机/目标矩阵（native-host 构建）

| 目标 | 允许主机 | Go 交叉编译 | 必须原生执行的部分 | 产物 |
|---|---|---|---|---|
| windows/x64 | Windows 10+ x64（本机 VM 或 CI windows-latest） | 产品二进制可 GOOS=windows 交叉编译，但**完整包必须在 Windows** | 插件构建（MSVC 或 cgo）、Inno Setup 编译、安装/卸载验证 | dist/ATS Co-Driver/ + ATS-Co-Driver-Setup-<version>.exe |
| macos/arm64 | macOS 14+ arm64（本机或 CI macos-14） | 产品二进制 arm64 原生 | 插件构建（clang，x86_64 目标）、codesign、ditto、iconutil（若生成 icns） | ATS Co-Driver.app + ATS-Co-Driver-<version>-macOS.zip + Uninstall/README |
| linux/x64（P6） | Linux x64（CI ubuntu-24.04） | 产品二进制原生 | 插件 .so（gcc）、tar.gz、桌面集成验证 | ats-co-driver-<version>-linux-x64.tar.gz |

规则：codriver-build 的 --target 若不是 host 平台，S0 直接失败（E_PLATFORM_UNSUPPORTED）。允许 P4 在 macOS 上先交叉编译 Linux 产品二进制做 smoke（不产出发布包）；Windows/macOS 发布包一律 native-host 构建。

### 4.2 Windows 产物（W2）

布局（相对输出根）：

    ATS Co-Driver/
      ATS Co-Driver.cmd                启动：ats-co-driver.exe launcher（保留窗口，exit 时 pause）
      ats-co-driver.exe                Go 单二进制（launcher 默认子命令）
      plugin/ats_codriver.dll          游戏插件（launcher 复制到游戏目录）
      codriver.ico                     安装器/快捷方式图标
      LICENSE.txt
      THIRD-PARTY-NOTICES.txt
      build-manifest.json              构建清单（PIPE-011 语义，Go 版）
      （可选）piper/                     Windows 当前不打包 Piper（系统语音）；若 Q-BUILD-10 改变则加入

    输出根：ATS-Co-Driver-Setup-<version>.exe（Inno Setup 7；dist/ 下）

构建顺序（Windows host）：

1. 产品二进制：GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-s -w -X <module>/internal/version.version=<VERSION> -X <module>/internal/version.commit=<sha>" -o stage/ats-co-driver.exe ./cmd/ats-co-driver
2. 插件（task-70 决定）：
   - Go c-shared：CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=<mingw64-gcc> go build -buildmode=c-shared -o stage/plugin/ats_codriver.dll ./plugin
   - C++（保留）：MSVC x64（cl.exe/CMake 或 Makefile）+ SCS SDK 头文件 → 输出 ats_codriver.dll
3. 资产/模板：复制图标、LICENSE；生成 notices（§5.2）；生成 ATS Co-Driver.cmd；生成 build-manifest.json
4. Inno：由模板 + VERSION 渲染 .iss（AppId 固定、AppVersion/OutputBaseFilename 来自 VERSION、program 路径改为 {app}/ats-co-driver.exe、快捷方式指向 .cmd 或 exe、卸载停止进程按 ats-co-driver.exe），调用 ISCC
5. verify（§3.1 S7）与可选 signtool（当前产品未签名；若 P6 启用则对 exe 与安装器签名）

安装器关键改动（相对 installer.iss）：

| 项 | 原实现 | Go 版 |
|---|---|---|
| 防火墙 program | {app}/node/node.exe | {app}/ats-co-driver.exe |
| 停止进程（安装/卸载） | 匹配 {app}/node/node.exe 的 node 进程 | 匹配 {app}/ats-co-driver.exe（按实际安装路径精确匹配，不误杀其他进程） |
| 快捷方式目标 | {app}/ATS Co-Driver.cmd | 不变（.cmd → exe launcher）；可选直接 exe（需保留窗口行为） |
| 文件列表 | dist/ATS Co-Driver/* | 新布局（无 node/、app/、tools/） |
| AppVersion/OutputBaseFilename | 手写 1.0.4（D1） | VERSION 渲染 |
| 卸载插件/用户数据 | 不变（plugin-paths.txt + 提示语义） | 不变（行为契约保持） |

**取消 Node runtime 的兼容性影响（Windows）**

| 影响 | 说明 | 处理 |
|---|---|---|
| 用户环境 | 不再需要 Node/npm；安装包减小（去掉 node 运行时与 app/*.mjs，约 120MB→20–35MB 量级） | README/安装器说明更新（用户可见差异，登记） |
| 旧安装升级 | 旧目录可能残留 node/、app/、native/ 文件 | 安装器覆盖 {app} 新布局；对旧受管文件做删除/忽略策略（P5 升级 case 覆盖） |
| 防火墙/快捷方式 | 程序路径由 node/node.exe 改为 ats-co-driver.exe | Inno 模板更新（§4.2 表）；P5 安装行为断言同步 |
| 杀软/签名 | 新 exe 未签名（与当前产品一致），行为不变 | 记录；P6 可选 signtool |
| 开发者 | 构建机不再需要 Node 工具链（仅 P2 TS 重实现需要） | CI/文档说明 |

### 4.3 macOS 产物（M1–M4）

布局：

    ATS Co-Driver.app/
      Contents/
        Info.plist                      模板 + VERSION（3 处版本字段）
        PkgInfo                         APPL????
        MacOS/ATS Co-Driver             Go 单二进制（launcher 默认）
        Resources/
          plugin/ats_codriver.dylib     游戏插件（x86_64；launcher 安装到游戏）
          piper/                        Piper 运行时（外部目录；可 --no-piper）
          icon.icns                     sealed 图标（见 §5.3）
          LICENSE.txt
          THIRD-PARTY-NOTICES.txt
          （无 node/、app/、resources/——web/maplibre/resources 已 embed）
      .metadata_never_index
    （输出根）Uninstall ATS Co-Driver.command（更新停止逻辑为 ATS Co-Driver 进程）
    （输出根）README-macOS.txt（版本替换；launcher 描述改为原生二进制）
    （输出根）ATS-Co-Driver-<version>-macOS.zip（ditto，--no-zip 可跳）
    （Go 新增）build-manifest.json（位置按 Q-BUILD-09）

构建顺序（macOS host）：

1. 产品二进制：GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-s -w -X <module>/internal/version.version=<VERSION> -X <module>/internal/version.commit=<sha>" -o stage/Contents/MacOS/ATS-Co-Driver ./cmd/ats-co-driver
2. 插件：clang -arch x86_64（SCS SDK/ABI，task-70 决定是否改为 Go c-shared darwin/amd64）→ stage/Contents/Resources/plugin/ats_codriver.dylib
3. 模板/资产：Info.plist（CFBundleExecutable=ATS Co-Driver，版本字段渲染）、PkgInfo、图标（sealed icns）、LICENSE、notices、Uninstall.command、README
4. 签名：对 bundle 内全部 Mach-O（产品二进制、插件、piper 二进制/库）逐个 codesign --force --sign -；再 codesign --force --deep --sign - <app>；codesign --verify --deep --strict；记录签名报告（不做公证）
5. zip：cp -cR（clonefile）或递归复制到 .zip-stage/ATS Co-Driver <version>/，复制 Uninstall/README，chmod 0755，ditto -c -k --sequesterRsrc --keepParent <stage> <zip>；默认删除未打包 .app（--keep-app 保留）
6. verify + manifest

### 4.4 Linux 产物（P6）

P6 形态（P4 只做可编译/非发布验收）：

    ats-co-driver-<version>-linux-x64/
      ats-co-driver                      Go 单二进制（+ 可选启动脚本包装器 ats-co-driver.sh）
      plugin/ats_codriver.so             插件（若 SCS Linux SDK 可行；否则按无插件构建并在 README 说明）
      piper/                             可选（Linux Piper 运行时；Q-BUILD-03/04 决策）
      LICENSE.txt / THIRD-PARTY-NOTICES.txt / build-manifest.json
    输出：ats-co-driver-<version>-linux-x64.tar.gz

命令（Linux host）：GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ...；插件 gcc/clang 编译 .so；tar -czf（固定 mtime 以获得可复现 tar：tar --mtime=@0 --owner=0 --group=0 --sort=name）；可选 .desktop 文件与安装说明。不提供系统安装器。

### 4.5 插件构建链（依赖 task-70；两条路径都需 CI 支持）

| 项 | Go c-shared（推荐候选，若 task-70 ABI 可行） | 保留 C++（回退/对照） |
|---|---|---|
| 产物 | ats_codriver.dll/.dylib/.so（c-shared） | 同原实现：MSVC x64 / clang x86_64 / gcc x64 |
| 构建命令 | CGO_ENABLED=1 go build -buildmode=c-shared -o <out> ./plugin | Windows: cmake --build 或 cl /LD；macOS: clang++ -dynamiclib -arch x86_64；Linux: g++ -shared -fPIC |
| 工具链依赖 | Windows 需 cgo 可用 C 编译器（MinGW-w64）——不是 MSVC，需评估 SCS ABI 兼容性 | VS 2022 Build Tools（windows-latest 自带）/ Xcode CLT / gcc |
| 平台架构 | 按 GOOS/GOARCH；macOS 插件必须 x86_64（游戏 Rosetta），产品 arm64 | macOS 插件 x86_64；Windows/Linux x64 |
| 验证 | 与 P3/P4 插件测试 harness 的 ABI 契约（导出符号/调用约定/线程模型）；nm/dumpbin/objdump 检查导出 | 同原实现；P1-WP9 harness 可直接复用（C++ 源码） |
| 风险 | SCS SDK 头文件/ABI 与 Go c-shared 兼容性未验证（task-70）；cgo 交叉编译限制 → 必须 native host 构建 | clean-room 仓库需 sealed C++ 源码/预编译二进制（BS-06 例外） |

构建工具的插件接口（internal/build/plugin）：

    type PluginBuilder interface {
        Build(ctx context.Context, req PluginRequest) (PluginArtifact, error) // 内置 cgo 链
        Verify(ctx context.Context, artifact PluginArtifact) error           // 导出符号/架构/文件类型
    }
    type PluginRequest struct { Platform, Arch string; SDKDir string; Mode string /* cgo|external */; ExternalPath string; AllowMissing bool; Placeholder bool }
    type PluginArtifact struct { Path string; SHA256 string; FileType string; Arch string; Mode string }

工具链缺失/插件缺失语义：默认失败（E_PLUGIN_MISSING）；--allow-missing-plugin 写占位（两平台统一，原 Windows 无此分支 → §10 差异）。

### 4.6 命令速查（Makefile/脚本）

    make build                 # 当前 host 目标
    make build-macos           # macOS host
    make build-windows         # Windows host
    make build-linux           # Linux host（P6 形态）
    make plugin                # 只构建插件（cgo 或 C++）
    make assets-verify         # 校验 sealed assets manifest
    make verify                # 校验已有 dist
    make repro                 # 两次构建 + digest 比较
    make test                  # go test ./... + go vet
    make ci                    # 本地等价 CI（test + build + verify + repro）

    scripts/build-go.sh --target macos --out dist --keep-app
    scripts/build.ps1 -Target windows -Out dist

### 4.7 esbuild / 前端打包决策（任务要求项）

| 问题 | 结论 | 理由 |
|---|---|---|
| Go 成品是否需要 esbuild/TS bundle？ | **不需要**。web/maplibre 按静态文件原样嵌入，Go server 直接静态服务；不存在 TS 产品 bundle | ADR-010：Web 静态资产不做 TS 重写；Go 成品用原生二进制替代 .mjs；REQ-BUILD-BUN 组仅描述 P1 Node 构建，对 Go 成品 superseded |
| 是否复用 esbuild（external tool/Go 库）？ | **P4 产品构建不复用**；esbuild 仅用于 P2-W3 TS 重实现期间的验证（不属于 Go 构建系统） | 避免“Go 成品隐藏依赖 Node/esbuild”；符合 BS-DEC-10（产品无 Node 依赖） |
| 若不复用 esbuild，如何保证 web 资产不被打包/篡改？ | (1) sealed assets manifest 逐文件 sha256；(2) S0/S7 双向校验；(3) go:embed 原样嵌入，构建不执行任何 JS 打包器；(4) P5/P6 verify 断言嵌入资产与 manifest 一致；(5) 运行期 CODRIVER_WEB_DIR 覆盖仅用于测试，不改变默认产物 | 保证“资产=输入、构建=确定性复制”，消除打包器版本/options 漂移 |
| P6 若需要构建期压缩？ | 可引入 Go 侧确定性压缩（gzip/br 预生成、内容寻址），不引入 JS 工具；若做，登记 manifest 字段与 P5/P6 差异 | 保持纯 Go 构建链 |

> 因此本设计不存在“Go bundler 等价实现”任务：P4/P6 的构建输入是 Go 源码 + sealed 静态资产 + 插件/Piper 二进制，输出是原生产物；P2 的 esbuild 链只服务于 TS 重实现测试，不影响 Go 成品。

## 5. 资产、许可与图标

### 5.1 sealed assets（clean-room 输入）

目的：clean-room 仓库不能读取原 src，但产品必须携带 Web UI、MapLibre、generator 参考数据、图标/模板、Piper/插件等**非 Go 重写资产**。这些资产以 sealed assets 形式进入 Go 仓库：

    assets/
      manifest.json
      web/...                 # 原 web 静态资产（HTML/CSS/JS）
      maplibre/maplibre-gl.js/.css
      resources/...           # generator 参考数据（Natural Earth/图标等）
      icon/codriver.ico, icon/icon.icns（或 icon-1024.png）
      templates/Info.plist, README-macOS.txt, launcher.cmd, uninstall.command, installer.iss.tmpl
      piper/（可选：macOS Piper 运行时；或作为外部输入不进入仓库）
      plugin/（可选：预编译插件二进制；若 task-70 不采用 Go c-shared）

manifest.json（build 工具在 S0/S7 校验；schemaVersion=1）：

    {
      "schemaVersion": 1,
      "assetSetVersion": "<导出批次>",
      "source": "ats-co-driver P1 snapshot @ <commit>（导出工具生成）",
      "assets": [
        { "path": "web/index.html", "sha256": "<hex>", "bytes": 0, "mode": "0644",
          "kind": "app-static", "license": "GPL-3.0-or-later", "origin": "apps/codriver/web/index.html" },
        { "path": "maplibre/maplibre-gl.js", "sha256": "...", "kind": "third-party",
          "license": "BSD-3-Clause", "version": "5.18.0" }
      ]
    }

规则：
- 只允许 path 为 assets/ 下相对路径，禁止 .. 越界；禁止符号链接（或显式登记并校验指向）。
- 校验失败（缺失/哈希不符/多余未登记文件）→ 构建失败（E_ASSET_MISSING）。
- 资产导出工具属于 P4/lead 的 out-of-band 步骤（建议在主仓库提供 scripts/export-go-assets.sh，输出 tar + manifest；本设计只定义格式与校验）。
- internal/assets/embed.go 的 go:embed 目录必须与 assets/ 中的 app-static/third-party 资产一致（P4 可让 build 工具在校验后生成 embed 目录，或直接提交 internal/assets 副本并由 manifest 校验）。
- 外置运行时覆盖：CODRIVER_WEB_DIR/MAPLIBRE_DIR/RESOURCES_DIR（task-71 D3）用于 P5/开发对照，不改变默认 embed 行为。

### 5.2 THIRD-PARTY-NOTICES 生成（Go 版）

输入与算法（internal/build/license，确定性排序）：

1. **自有许可**：GPL-3.0-or-later 全文（LICENSE 文件）复制为 LICENSE.txt；notices 头声明。
2. **Go 运行时/标准库**：Go 的 LICENSE（BSD-3-Clause）文本 + 版本号（runtime.Version() 或 go version）；Go 标准库不逐包列（与原 Node runtime 单条不同，需登记）。
3. **Go modules**：go list -m -json all（含版本/替换/本地 replace）；对每个模块定位 LICENSE* 文件（模块缓存目录），生成条目 name/version/license(text sha256)；排序按模块路径；无法定位许可 → 显式写 see module 并产生 W_LICENSE_FALLBACK 警告（不静默）。
4. **嵌入静态第三方**：MapLibre GL JS（版本从 assets manifest 5.18.0；BSD-3-Clause 文本）、web 内其它第三方（若有，按 manifest origin/许可证）。
5. **Piper（仅当打包）**：Piper 1.2.0（MIT）+ piper-phonemize（MIT）+ eSpeak NG（GPL-3.0-or-later）+ ONNX Runtime（MIT），文本来自 piper 目录 LICENSE.md 或固定条目；与原 macOS 条目结构一致。
6. **插件**：自有 GPL（项目代码），如插件含 SCS SDK 头文件/第三方片段需按 SDK 许可登记（P4 确认）。
7. **数据/图标**：Natural Earth（public domain）、图标自有/第三方来源（按 manifest license）。

格式：与 P1 notices 相同结构（78 分隔线 + 标题行 + 空行 + 文本 + 空行；UTF-8 无 BOM；末尾换行）；排序固定（自有 → Go → modules → static third-party → piper → data），确定性输出。
与原 notices 的有意差异（P5 必须登记，见 §10/DIFF）：
- 删除 Node.js 条目、删除 esbuild/bundled npm packages 条目（Go 成品无 Node/esbuild）。
- 新增 Go runtime + Go modules 条目。
- 保留 MapLibre/Piper（若打包）项目；标题/版本按新输入。
- 原 Windows/macOS notices 分隔符差异（em dash vs hyphen）在 Go 版统一（Q-BUILD-07）。

### 5.3 图标与模板

- 图标：优先使用 **sealed 预生成** codriver.ico / icon.icns（由原资产导出，sha256 锁定）；不在每次构建用 sips/iconutil 重新生成（iconutil 输出含非确定元数据，影响可复现性）。若必须生成：macOS 用 sips+iconutil（构建工具支持），但 P6 CI 固定工具版本并在 manifest 记录哈希，允许跨 OS 差异登记。
- 模板：Info.plist、README-macOS.txt、launcher.cmd、uninstall.command、installer.iss.tmpl 存放在 assets/templates，构建工具用 Go text/template 渲染（变量：Version、AppName、ExecutableName、ZipName、Company/GPL 文案）；模板渲染结果必须逐字节确定。
- 模板中的 URL/支持信息（项目页、GPL、SCS 声明）按 P1 文案保持；README 的 Node 运行时/Piper 下载等描述需按 Go 成品改写（用户可见差异，登记）。

## 6. 版本与构建元数据

### 6.1 版本单源与注入（D1 修复）

- 源：Go 仓库根 VERSION 文件（一行 SemVer；P4 初始值 1.0.4）。internal/version.Load() 校验格式；缺失/非法 → 构建失败（E_VERSION_MISSING/INVALID），无静默回退。
- 注入：-ldflags "-X <module>/internal/version.version=<VERSION> -X <module>/internal/version.commit=<sha>"（不注入时间戳；buildDate 置空/固定以利可复现）。
- 运行期：产品 --version / version 子命令输出；setup 状态 version；map stamp.json builder 字段（REQ-LAUNCH 引用）。
- 构建期派生：Info.plist 3 处；README zip 名；Inno AppVersion/AppVerName/OutputBaseFilename；zip/stage 名；Linux tar 名；build-manifest.version；所有派生用同一版本值。

| 派生位置 | 生成方 | 断言 |
|---|---|---|
| .app Info.plist | 构建工具模板 | plutil -lint；无 __VERSION__ 残留；3 处一致 |
| README | 模板 | zip 名替换 |
| Inno .iss + 输出名 | 模板 + ISCC | 文件名/注册表元数据一致 |
| zip/stage/linux 名 | 构建工具 | 名称含 VERSION |
| build-manifest.json | 构建工具 | version 字段 = VERSION |
| 产品 --version/setup status | 二进制内部 | = VERSION（P5 跨域） |

### 6.2 构建元数据（manifest）

build-manifest.json（Go 版；与 P5 计划/PIPE-011 对齐，字段名固定）：
schemaVersion、version、commit、builtAt（UTC，允许差异）、target{platform,arch}、artifacts[{id,path,kind,size,sha256}]、inputs{versionFileSHA256、assetsManifestSHA256、goToolchain、goSumSHA256、plugin{sha256,arch,mode}、piper{sha256,version}}、toolchain{buildToolVersion, goVersion, os/arch, external tools versions}、flags、warnings[]。
manifest 只写入平台输出根（不进入 .app；zip 内是否放一份由 Q-BUILD-09 决策）；字段顺序稳定、JSON 2 空格缩进 + 末尾换行。

## 7. 可复现性

### 7.1 判定口径（与 p5-build-regression-plan DB-03/DB-11 一致）

- **payload digest**：排序相对路径 + mode + 内容 sha256；文本/二进制按实际；Mac 签名内容按“去签名后”计算（P5 计划 DB-04）；排除 zip/Inno 容器字节、manifest builtAt/commit、文件 mtime。
- 通过标准：同一 commit + 同一 Go toolchain + 同一资产 manifest 的两次构建 payload digest 完全相等；跨机器（同 OS/arch/toolchain）也相等。
- 原实现不做 byte parity 要求（P5 语义：Go 成品与 P1 产物的差异按 §10 登记）。

### 7.2 保证手段

| 手段 | 说明 |
|---|---|
| go.mod/go.sum 锁定 + toolchain 指令 | CI 用 setup-go 指定精确版本；GOFLAGS=-mod=readonly |
| -trimpath / -buildvcs=false | 去除绝对路径/VCS 自动注入；commit 仅通过 ldflags 显式注入 |
| 固定 ldflags | -s -w + version/commit；不注入时间戳；buildDate 置空或固定 |
| CGO 策略 | 产品二进制 CGO_ENABLED=0（纯 Go，跨平台/可复现）；插件为独立产物，其可复现性单独验证（工具链固定后比较 sha256；cgo 可能引入非确定 → 记录） |
| 资产/模板 | 内容固定、哈希锁定、排序稳定；不使用生成时间写入模板 |
| 容器 | zip/tar/Inno 用固定或可归一参数：zip 不计字节只比解包树；tar 建议 --mtime=@0 --sort=name --owner=0；Inno exe 不计字节 |
| 构建环境 | 锁定外部工具版本：Go、Xcode CLT、Inno Setup、zip/ditto、插件编译器；manifest 记录 |
| 验证 | make repro：同输入两次构建（不同 run-id/输出子目录），比较 digest；CI job 复用 |

### 7.3 非确定性登记（构建层）

| 项 | 来源 | 处理 |
|---|---|---|
| zip 字节/元数据 | ditto/AppleDouble/mtime | 只比解包树；__MACOSX 忽略 |
| Inno exe 字节 | 时间戳/压缩/UUID | 只记录哈希；比安装后行为/树 |
| codesign 签名 | ad-hoc 随机 UUID/Identifier（P5 实测） | 去签名后比内容 + verify |
| manifest builtAt/commit | 构建时间/提交 | P5 允许差异；同输入 reproducibility 时可固定 --reproducible 置空/固定 |
| 文件 mtime | 复制/归档 | 不计入 digest |
| 文本换行/编码 | 模板/平台 | 显式断言（Windows CRLF/cmd、notices LF 等） |

## 8. CI 集成（GitHub Actions 三平台矩阵）

### 8.1 工作流与 job 矩阵

| job | runner | 主要步骤 | 产物/门禁 |
|---|---|---|---|
| test | ubuntu-24.04 | setup-go（固定版本）；go vet ./...；go test ./...（P4 覆盖率门禁后续）；gofmt 检查 | 测试报告/覆盖率（P6 100% 门禁） |
| build-linux | ubuntu-24.04 | 安装 gcc；make build-linux（P6 产物，P4 可为 smoke）；make verify | dist tar.gz + manifest；repro digest |
| build-macos | macos-14 | setup-go；Xcode CLT 工具检测；make plugin；make build-macos；codesign verify；make repro | .app/zip/README/Uninstall + manifest；签名报告；repro 报告 |
| build-windows | windows-latest | setup-go；安装 Inno Setup 7（choco）；可选 MinGW（Go c-shared 路径）；make plugin（MSVC 或 cgo）；make build-windows；ISCC；make verify | portable + installer + manifest；verify 报告 |
| plugin-harness（P4/P6） | windows/macos/linux | 构建插件后运行 P3/P4 插件 harness（若适用） | 插件 ABI/行为测试结果 |
| repro（可选独立 job） | 各平台 | 两次构建 + digest 比较（或并入 build job） | 差异=0 门禁 |
| release（tag） | 三平台 | 构建 + verify + 上传 GitHub Release 资产（人工批准） | 发布资产 |

- 缓存：Go module cache（key go.sum）、Inno 安装包（可选）、Piper 缓存（macOS，key 版本+patch hash）；不跨平台缓存编译产物。
- 权限：默认 contents: read；release 需 contents: write（人工批准/环境防护）；无长期 secrets（不签名）。
- 产物命名（与 P5/P6 一致）：codriver-windows-x64、codriver-macos-arm64、codriver-linux-x64；上传含 manifest/verify 报告。
- PR 门禁：test + 三平台 build + verify + repro；任何失败阻止合并（coverage gate 要求 statements ≥ 90%）。

### 8.2 工作流草案（要点）

    name: go-build
    on: [push, pull_request]
    jobs:
      test:
        runs-on: ubuntu-24.04
        steps: [checkout, setup-go, go vet, go test]
      build-macos:
        runs-on: macos-14
        steps: [checkout, setup-go, make plugin, make build-macos, make verify, make repro, upload-artifact]
      build-windows:
        runs-on: windows-latest
        steps: [checkout, setup-go, choco install innosetup -y, make plugin, make build-windows, make verify, upload-artifact]
      build-linux:
        runs-on: ubuntu-24.04
        steps: [checkout, setup-go, make build-linux, make verify, upload-artifact]

### 8.3 本地等价与开发体验

- make ci = test + plugin + build + verify + repro（当前 host）；Windows 用 PowerShell 等价脚本。
- 开发机不得依赖 macOS 交叉产出 Windows 包；CI 是发布唯一入口。
- 构建日志统一：阶段头 + PASS/FAIL + 耗时（与 phase1-gate/P5 证据格式一致），JSON 输出供 CI 解析。
- 与 P6 CI 需求对齐：REQ-BUILD-CI-001（矩阵）、CI-002（Windows MSVC/Inno）、CI-003（macOS Xcode/Rosetta）、CI-004（Linux gcc/so）、CI-005（产物上传）、CI-006（测试门禁）、CI-007（工具链固定/缓存）、CI-008（签名策略）、CI-009（可复现性）、CI-010（失败诊断/日志）在本节逐项对应。


## 9. 与 REQ-BUILD / build.ts 的映射（Go 构建系统视角）

| REQ-BUILD 组 | 原需求（P1 构建脚本） | Go 构建系统实现 | 判定 |
|---|---|---|---|
| ART 产物矩阵 | Windows 便携/Inno、macOS .app/zip/uninstaller/README、Linux P6 | Windows/macOS/Linux 新布局（§4）；ART-014 Linux 在 P6 | 部分变更（单二进制/无 Node）→ DIFF-GO-01..03 |
| BUN 打包（esbuild 4 入口） | 4 入口 bundle 参数/alias/nodePaths/metafile | **不再适用**：Go 单二进制无 TS bundle；esbuild 仅 P2-W3 TS 重实现使用 | N/A（有意差异）→ 建议在 P6 文档标注 superseded |
| AST 资源复制 | web/resources/maplibre/native/plugin/piper/node/icon/license | web/maplibre/resources → embed；plugin/piper 外置；node/native 取消；icon/license 资产 | 部分变更（embed/取消 node/native） |
| LIC 许可 | 原 notices 条目（Node/Piper/MapLibre/npm） | Go runtime + Go modules + MapLibre/Piper + 自有许可（§5.2） | 条目集合变更（DIFF-GO-07） |
| VER 版本单源 | VERSION/派生链/失败语义 | §6 单源 + ldflags + 模板派生 | 保持原则（D1 修复） |
| RT 运行时 | Node runtime/Piper/plugin/signing | 无 Node；Piper 外置；插件按 task-70；ad-hoc 签名 | 部分变更（DIFF-GO-04..06） |
| IN 安装/卸载 | Inno 键位/防火墙/快捷方式/用户数据；macOS uninstaller | 保留行为契约；program/进程名/文件列表更新（§4.2/4.3） | 行为保持一致，路径名变更 |
| PIPE 流程/CLI/日志/可复现性 | 原 build.mjs/macOS flags/退出码/日志/manifest | codriver-build CLI（§3.3）/统一日志/退出码/manifest/可复现性（§7） | 构建器重写（行为语义保持，CLI 为开发工具） |
| DEV 开发工具 | serve/showcase/site-scenes/site-shot/stats | 不随产品分发；Go 版可选并入产品 tools 子命令或仅测试工具 | N/A（P1 覆盖；P4 如实现仅内部） |
| CI 三平台 | P6 矩阵 | §8 GitHub Actions 矩阵 | 保持并细化 |
| SEC 安全 | 离线/完整性/最小权限/下载校验/日志 | §7 可复现/§5 资产哈希/安装器权限/CI 日志 | 保持并细化 |

> 结论：REQ-BUILD 中 BUN 组与 Node runtime/native addon 相关条目对 Go 成品 **不再适用**，需在 P6/P7 文档标记 superseded（由 ADR 记录）；其余组以“行为/用户可见契约保持、实现形态变更”的方式实现。

## 10. 有意差异登记（Go 成品 vs P1 产物；P5 必须据此修订对照矩阵）

> 本表是 p5-build-regression-plan.md §7 的 Go 版扩展；P5 执行前必须把本表合并进其差异登记（BS-DEC-12），否则 P5 会把下列变化误判为回归。

| ID | 差异 | 原实现 | Go 成品 | 判定 |
|---|---|---|---|---|
| DIFF-GO-01 | 产品入口形态 | 4 个 .mjs bundle + Node runtime | 单 Go 二进制 + 子命令 | 有意（task-71 D1） |
| DIFF-GO-02 | Node runtime | node/node.exe / Contents/Resources/node | 无 | 有意（用户无需 Node；包体变小） |
| DIFF-GO-03 | native addon | app/native/{cityhash,gdeflate}.node | 无（Go 原生实现 parser） | 有意 |
| DIFF-GO-04 | Web/资源 | app/web、app/resources、app/maplibre 目录 | go:embed 进二进制（可 CODRIVER_*_DIR 覆盖） | 有意（task-71 D3） |
| DIFF-GO-05 | 插件 | 预编译 C++ 二进制（P1 build/out） | Go c-shared 或保留 C++（task-70）；文件名/位置可能微调 | 待 task-70；P5 按最终 ABI 对照 |
| DIFF-GO-06 | macOS 启动 | Contents/MacOS/ATS Co-Driver = launcher.sh | 同路径 = Go 二进制；无 launcher.sh | 有意（用户可见行为保持：Finder/Dock/日志） |
| DIFF-GO-07 | THIRD-PARTY-NOTICES | Node/Piper/MapLibre/npm 包 | Go runtime/modules + MapLibre + Piper（若打包）+ 自有 GPL | 有意（许可合规必需） |
| DIFF-GO-08 | installer | firewall/stop 进程指向 node/node.exe | 指向 ats-co-driver.exe | 有意（安装行为一致，路径名不同） |
| DIFF-GO-09 | ATS Co-Driver.cmd | 调 node\node.exe app\launcher.mjs | 调 ats-co-driver.exe launcher | 有意（窗口/pause 行为保持） |
| DIFF-GO-10 | 版本源 | 三处手写/回退（1.0.4） | VERSION 单源 + ldflags；缺失/非法失败 | 有意（D1 修复） |
| DIFF-GO-11 | 产品 CLI | 各入口按参数；无 --version/help 统一 | 单二进制子命令；--version/help（task-71 D5 新增，默认行为不变；未知参数仍忽略） | 有意（需 ADR/REQ 增补） |
| DIFF-GO-12 | 未知参数（产品 CLI） | 忽略 | 保持忽略（task-71 D5） | 无差异（构建工具 codriver-build 严格 exit 2 属开发工具） |
| DIFF-GO-13 | 退出码 | node/launcher 语义 | task-71 D11 保持一致（0/1/2 业务码） | 无差异（P5 用 task-71 契约） |
| DIFF-GO-14 | 单实例/信号/就绪 | P1 无锁/无信号 | Go 增加单实例锁/优雅退出（task-71 D7/D8） | 有意（提升可靠性） |
| DIFF-GO-15 | 日志/stdout | .mjs 输出格式 | Go 格式（REQ-LAUNCH 允许措辞差异；就绪行 ready: open 保留） | 有意（语义契约保持） |
| DIFF-GO-16 | 构建器 CLI/日志/错误码 | build.mjs/macOS 脚本 flags/裸异常 | codriver-build flags/退出码 0/1/2/结构化错误 | 有意（开发工具；P5 对照行为语义，不要求文本一致） |
| DIFF-GO-17 | 容器元数据 | zip/ditto/Inno 时间戳/签名 | 与 P5 计划 DIFF-11/12 相同的规范化比较 | 无实质差异（规范化比较） |
| DIFF-GO-18 | Linux 产物 | 无 | P6 tar.gz 新增 | P6/P7（P5 不做原/新对照） |

> 另：P5 现有产物矩阵中 W1/M1 的 app/、node/、native/、tools/、node LICENSE 等条目需按本表删除/替换；CLI 矩阵需区分“产品 CLI（task-71 契约，一致性）”与“构建工具 CLI（开发工具，新行为）”。

## 11. 决策清单与待批准项（P4 启动前）

| 编号 | 决策 | 推荐 | 依赖/影响 |
|---|---|---|---|
| BS-DEC-01 | clean-room 仓库是否允许 sealed 静态资产（web/maplibre/resources/图标/模板/可选插件/Piper）进入（不复制原 TS 源码） | 批准，并写入 ADR（资产 manifest + 哈希 + 来源/许可；禁止原 src 代码文件） | 不批准则 Go 构建无法获得 Web 资产，P4 无法产出可用成品 |
| BS-DEC-02 | 单二进制形态/子命令（task-71 D1/D2） | 批准 task-71 推荐 | 本设计 BS-02 |
| BS-DEC-03 | 资产 go:embed vs 外置（task-71 D3） | 批准 embed + 运行时覆盖 | BS-03/§5.1 |
| BS-DEC-04 | 插件实现路径（task-70：Go c-shared vs 保留 C++） | 等 task-70 spike 结论；构建系统两条都留接口 | BS-07/§4.5；影响 CI/clean-room 资产 |
| BS-DEC-05 | Windows 安装器继续 Inno Setup 7 | 是 | BS-08；CI 需 choco；P5 安装对照延续 |
| BS-DEC-06 | macOS 签名/归档策略（ad-hoc + ditto，不公证） | 是 | BS-09；P5/P6 一致 |
| BS-DEC-07 | Linux 产物形态（tar.gz；AppImage/deb 延后） | 是（P6 定义） | BS-10；REQ-BUILD-ART-014 |
| BS-DEC-08 | VERSION 单源位置（Go 仓库根 VERSION）与注入变量命名 | 是 | BS-11；需 task-71 D12 对齐 |
| BS-DEC-09 | Go module path / 最终合并到主仓库 golang/ | P4 定 module path；合并策略按 master plan §5 | 影响 CI/import/文档链接 |
| BS-DEC-10 | 产品是否保留任何 Node 依赖（答案必须否） | 否；esbuild 仅 P2 使用 | BS-04；若 P4 临时保留 esbuild 会违反“Go 成品不依赖 Node” |
| BS-DEC-11 | CI 提供方/runner（GitHub Actions 三平台） | 是 | §8；Windows P5 VM 之外，CI 是发布门禁 |
| BS-DEC-12 | 修订 p5-build-regression-plan（合并 §10 DIFF-GO 表、更新产物矩阵/CLI 矩阵） | 批准，P5 启动前完成 | 否则 P5 结论不成立 |
| BS-DEC-13 | Windows 构建/验证环境：P4 用 CI windows-latest（构建+ISCC+verify）；P5 用 VMware Fusion Windows VM（安装/卸载行为）。两者预算/镜像/快照策略 | P4 先走 CI；P5 VM 按 p5-build-regression-plan P5B-DEC-01 审批 | R9/§8；Windows 是 P4/P5 关键路径 |

## 12. 风险与缓解

| # | 风险 | 影响 | 缓解 |
|---|---|---|---|
| R1 | task-70 插件 ABI 未定（Go c-shared 与 SCS SDK 兼容性） | 构建链/CI/P4 关键路径 | 两条构建路径均保留接口；先做 spike；C++ 回退可立即用 sealed 插件二进制 |
| R2 | clean-room 资产例外被拒/边界争议 | P4 无法携带 Web 资产 | BS-DEC-01 提前批准 + 资产清单审计（只有静态资产，无原 TS 实现） |
| R3 | Windows cgo（Go c-shared）需 MinGW，与 MSVC/SCS ABI 不一致 | 插件构建失败 | task-70 评估；C++ 路径作为 CI 主路径 |
| R4 | 单二进制体积（预计 20–35MB）/杀软误报 | 分发体验 | 使用 -s -w；发布前 Windows Defender 扫描；P6 可评估 |
| R5 | Go modules 许可收集不完备/误判 | 合规风险 | 固定算法 + 失败显式警告 + P4 评审人工核对清单；与 P1 notices 差异登记 |
| R6 | embed 资产与 sealed manifest 漂移 | 产物含旧/错资产 | S0/S7 双向哈希校验；CI 失败即阻断 |
| R7 | macOS iconutil 非确定 | 可复现性 | 预生成 sealed icns（推荐）；必要生成时记录哈希并允许跨 OS 差异 |
| R8 | Go 版本/工具链漂移导致不可复现 | P6 门禁失败 | toolchain 指令 + CI setup-go 固定版本 + manifest 记录 |
| R9 | Inno 安装包不可在 mac 侧验证 | 发布风险 | Windows CI/VM 验证；P5 计划已有 Windows VM 步骤 |
| R10 | P5 计划未按 DIFF-GO 修订 | P5 假失败/结论无效 | BS-DEC-12 作为 P5 启动前置 |
| R11 | 安装器/快捷方式仍指向 Node 路径 | 安装后不可运行 | §4.2 改动清单 + verify case + P5 安装树断言 |
| R12 | 老用户升级：旧安装目录有 node/app/node 文件残留 | 磁盘残留/混淆 | 安装器 ignoreversion 覆盖新布局 + 可选清理旧受管文件；P5 升级 case 覆盖 |
| R13 | 用户数据布局变化 | REQ-LAUNCH/PLAT 回归 | 本设计不改用户数据路径；P5/P1 测试保持 |
| R14 | 构建工具与产品 CLI 混淆 | 文档/使用错误 | §1.3/§3.3 明确区分；产品二进制不含构建工具 |
| R15 | Linux 插件 SDK 不可行 | P6 形态 | Q-BUILD-04 spike；无插件形态作为降级（README 说明） |

## 13. P4 构建系统验收标准

1. go vet ./... 与 go test ./...（构建工具/打包逻辑单测；文件系统/外部工具以 interface 注入 fake，参考 P1-WP10 的 fake 工具模式）。
2. make build（host）产出符合 §4 布局的产物；make verify 全绿（文件集/版本/许可/权限/manifest/签名）。
3. make repro：两次构建 payload digest 相等，输出差异为空。
4. CI（§8）三平台 job 首次全绿；artifact 可下载并通过 codriver-build verify。
5. 版本：缺失/非法 VERSION 时构建失败；所有派生位置一致（含安装器/Info.plist/README/zip/manifest）。
6. 许可：notices 通过 P4 人工核对清单；LICENSE 与 assets manifest 完整；无遗漏第三方条目（P4 评审记录）。
7. 安装/卸载：Windows VM 与 macOS 一次性环境按 P5 计划 §5 的 case 通过（P5 阶段执行；P4 至少 smoke：安装树/防火墙/快捷方式/卸载残留脚本化）。
8. 文档：README/模板中不再有 Node 运行时说明；CLI/安装文档更新；ADR 记录 single-binary/embed/asset 例外。
9. 与 task-71 一致性：产品 CLI/退出码/就绪/日志按 cli-lifecycle.md 实现；构建系统不改变这些契约。
10. 输出与 P5/P6 契约：manifest 字段、artifact 命名、证据格式与 reports/p5-build-regression-plan.md §9 一致。

## 14. 与 P5/P6/P7 的衔接

- **P5（进行前必须）**：按 §10 修订 reports/p5-build-regression-plan.md：更新 W1/M1 产物矩阵（删除 node/app/native/tools/mjs；新增单二进制/plugin）；更新 notices 对照基线（Go 版为新的合规基线，不再追求与 P1 条目逐字一致）；更新 CLI 矩阵（区分产品 CLI vs 构建工具）；在差异登记中并入 DIFF-GO-01..18；安装器 program/快捷方式/停止进程路径按 §4.2。
- **P6**：把本设计的 CI（§8）落为实际 workflow；三平台产物按 §4 生成；Linux 产物补齐；可复现性门禁复用 make repro；覆盖率门禁按 statements ≥ 90% 执行。
- **P7**：复用 P5 + P6 的构建/验证脚本，不重复设计；仅需替换版本号与目标架构并更新差异表。
- **与 task-70**：插件构建链最终形态由 task-70 spike 决定后回填 §4.5/§11 BS-DEC-04，并更新 CI（Windows MinGW vs MSVC）。
- **与 task-71**：产品 CLI/生命周期契约以其文档为准；若其 D1/D3/D12 决策变化，本设计 §4/§6 同步修订。

## 15. 参考

- docs/refactor/00-master-plan.md（§2 阶段门禁、§3.2 第三方/Node、§5 目录布局、§7 对照手段）
- docs/refactor/ADR.md（ADR-001/002/003/010/012）、STATUS.md（D5 clean-room）
- docs/refactor/04-requirements/REQ-BUILD.md + TRACEABILITY-BUILD.md（127 REQ；D1-D10；Q-BUILD）
- docs/refactor/05-interfaces/build.ts + INTERFACE-MAP-BUILD.md（构建域接口与 Go 翻译）
- docs/refactor/06-go-design/cli-lifecycle.md（产品形态/CLI/生命周期 D1-D12）
- docs/refactor/reports/p5-build-regression-plan.md（P5 产物对照/差异/证据格式）
- docs/refactor/reports/wp-10-build.md（D1-D10 原实现证据）、p1-gate-validation.md
- task-70（插件 c-shared spike）、task-71（CLI）

## 附录 A — build-manifest.json 示例

    {
      "schemaVersion": 1,
      "version": "1.0.4",
      "commit": "<sha>",
      "builtAt": "2026-12-03T00:00:00Z",
      "target": { "platform": "macos", "arch": "arm64" },
      "artifacts": [
        { "id": "M1", "path": "ATS Co-Driver.app", "kind": "app-bundle", "sizeBytes": 0, "sha256": "<digest>" },
        { "id": "M2", "path": "ATS-Co-Driver-1.0.4-macOS.zip", "kind": "zip", "sizeBytes": 0, "sha256": "<zip sha>" }
      ],
      "inputs": {
        "versionFileSHA256": "<sha>",
        "assetsManifestSHA256": "<sha>",
        "goSumSHA256": "<sha>",
        "plugin": { "sha256": "<sha>", "arch": "x86_64", "mode": "cgo|external" },
        "piper": { "sha256": "<sha>", "version": "1.2.0" }
      },
      "toolchain": { "buildToolVersion": "0.1.0", "goVersion": "<go1.x>", "os": "darwin", "arch": "arm64", "innoVersion": "7.x" },
      "flags": { "noZip": false, "keepApp": false, "noPiper": false, "allowMissingPlugin": false },
      "warnings": []
    }

## 附录 B — 工具版本与依赖清单（P4 需锁定）

| 工具/依赖 | 用途 | 锁定方式 |
|---|---|---|
| Go toolchain（版本待 P4 定） | 产品/构建工具编译 | go.mod toolchain + CI setup-go |
| Inno Setup 7 | Windows 安装器 | CI choco 固定版本 + manifest 记录 |
| Xcode CLT（codesign/ditto/plutil/sips/iconutil） | macOS 签名/归档/图标 | runner 镜像 + manifest 记录 |
| clang/gcc/MSVC | 插件/C++ 构建（若 C++ 路径） | runner/工具集版本记录 |
| Go modules（P4 依赖清单） | 产品依赖 | go.mod/go.sum |
| sealed assets 批次 | Web/maplibre/resources/图标/模板 | assets/manifest.json（sha256） |
| Piper 运行时（macOS 可选） | 语音引擎 | 目录 tree digest + LICENSE.md |
| 插件二进制/源码（task-70 决定） | 游戏插件 | sha256 + 来源许可 |

## 附录 C — 构建验证清单（P4 每次构建/CI 必跑）

1. assets manifest 校验通过（缺失/哈希不符=失败）。
2. VERSION 校验通过（SemVer；派生全部一致）。
3. 产品二进制可执行：binary version 输出=VERSION；binary --help exit 0（按 task-71）。
4. 插件产物存在/架构正确/导出符号通过 verify；allow-missing 时占位符内容正确。
5. 产物文件集 = 预期布局（无 node/、app/*.mjs、native/*.node 等旧文件）。
6. 权限：macOS Contents/MacOS 二进制/Uninstall 0755；可执行集合与预期一致。
7. macOS 签名 verify；zip 解包树 = staging 树（排除 __MACOSX）；Inno 安装树 = payload 树。
8. notices/LICENSE 完整性断言；版本/许可文本与 manifest 一致。
9. manifest 字段/哈希与实际产物一致；JSON schema 校验。
10. 两次构建 payload digest 相等（repro）；CI artifact 可被 verify 通过。

