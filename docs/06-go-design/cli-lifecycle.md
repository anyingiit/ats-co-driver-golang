# P4 前置设计：Go 成品 CLI 与进程生命周期契约

| 项目 | 值 |
|---|---|
| 状态 | **P4-prep 设计（proposal，待 lead 评审；不改代码）** |
| 编写 | 2026-12-03，web agent（P2 接口/需求门禁 owner；P5 回归计划作者） |
| 目标 | 解决 P5 TBD-P5-01（Go 启动契约未定）与 TBD-P5-02（插件 URL 测试注入），给出 P4 成品形态、CLI/env、子进程与就绪、优雅退出、单实例、测试可注入性、P1 资产映射、Go 包布局与决策清单 |
| 输入依据 | 00-master-plan §3.2/§4/§5/§7、ADR-001/002/003/006/007/010、REQ-LAUNCH（尤其 §0.1、§10、§11.4、§12、§13、§16）、REQ-LAUNCH-CLI-001..004、REQ-PARSER-CLI-001..015、REQ-GEN-001..007、REQ-PLAT（路径/浏览器/TTS）、REQ-UIAPI、REQ-BUG、01-inventory（4 入口）、03-known-defects、build/build.mjs、build/build-macos.mjs、build/installer.iss、P1-WP6/WP7 报告、P5 UI 回归计划（TBD-P5-01/02） |
| 写作用域 | 仅本文件 |
| 读者 | lead、P4 实现者、P3 owner、P5/P7 执行者、打包/安装器 owner |

## 0. 摘要与推荐决策

**推荐成品形态：一个 Go 二进制 + 子命令**（launcher / server / tools parser / tools generator），Web 资产与地图构建参考数据用 go:embed，Piper 与游戏插件保持外置文件；用户数据布局、setup 端点、HTTP/WS 线上契约、tools CLI 参数保持与 P1 一致；新增的开发/测试开关（含 CODRIVER_PLUGIN_WS）以**不改变默认启动行为**为前提，需 ADR/REQ-LAUNCH 增补。

| # | 决策点 | 推荐 | 备选/代价 | 状态 |
|---|---|---|---|---|
| D1 | 单二进制 vs 多二进制 | 单二进制 ats-co-driver，子命令分派 | 多二进制（launcher/server/parser/generator 各一个）：包体多份、版本漂移、打包/签名复杂 | 待 lead 批准 |
| D2 | 无参数默认行为 | 无参数 = launcher（与 P1 快捷方式行为一致；也可显式 launcher） | 显式要求子命令：安装器/快捷方式需改目标，用户命令行无感 | 待批准 |
| D3 | Web/maplibre/参考数据 | go:embed（web 208KB + maplibre-gl.js/css + generator resources 8.4MB）；保留 CODRIVER_WEB_DIR/MAPLIBRE_DIR/RESOURCES_DIR 覆盖 | 全部外置目录：P1 布局更接近，但文件易缺/被改；内嵌后单文件完整性好 | 待批准 |
| D4 | Piper/插件 | 外置（piper/ 目录与 plugin/ats_codriver.*；插件仍为 C++ 或 task-70 决定形态） | 内嵌需运行时释放+签名，复杂 | 待批准 |
| D5 | 新增 CLI 开关 | 仅开发/测试开关，默认无参数行为不变；未知参数仍忽略（REQ-LAUNCH-CLI-001 保持）；新增 --help/--version 仅在显式使用时生效 | 完全不加开关：无法满足 P5 headless/测试注入；需 ADR 增补 | 待批准（需 ADR-013/REQ-LAUNCH 修订） |
| D6 | 就绪契约 | GET /api/meta 200 + stdout 行 ready: open <url>（两条都保留；P5 以 /api/meta 为准，launcher 用 stdout 正则） | 新增 /health：改变线上契约（ADR-002），不推荐 | 推荐 |
| D7 | 优雅退出 | SIGTERM/SIGINT → 停止监听/子进程/WS，5s 超时后强制；退出码 0；Windows 用 console ctrl handler + Job Object | P1 无信号处理（REQ-LAUNCH-FLOW-007）；Go 增加为有意差异（提升清理可靠性） | 待批准 |
| D8 | 单实例 | HOME/launcher.lock + 端口绑定 + /api/connect 响应形状校验；第二实例打开 /connect 后退出 | P1 无锁、仅 2xx 探测（CLEANUP-LAUNCH-007/008）；修复属有意差异 | 待批准 |
| D9 | tools CLI 范围 | parser 全部 CLI + generator 全部 12 子命令与 Node 一致（REQ-PARSER-CLI/REQ-GEN-001..007）；产品 launcher 实际只调用 parser all + generator graph/map/spritesheet | 仅实现 launcher 使用子集：P4 工作量少，但 generator 其余子命令属产品可达代码（01-inventory 4 入口），P5/P7 可能对照 | 待 lead 决策（见 §7 D9） |
| D10 | 环境变量 | 保持 CODRIVER_HOME/PORT/PROGRAM_DIR/WEB_DIR/MAPLIBRE_DIR/GAME_DOCS/PIPER_EXE/NATIVE_DIR/NO_BROWSER/NO_PLUGIN 原名；新增 CODRIVER_PLUGIN_WS（测试）、CODRIVER_LOG_LEVEL、CODRIVER_TEST_MODE、CODRIVER_RESOURCES_DIR | 新名会导致 P1 脚本文档/测试全部改动 | 推荐 |
| D11 | 退出码 | 0 成功；1 通用错误/参数错误（Node yargs 为 1）；2 仅 generator focus-city 不存在（REQ-GEN-006 唯一业务码）；launcher 传播 server 子进程退出码 | 统一 2 表示 usage：与 Node parity 冲突 | 推荐 |
| D12 | 版本源 | 单一源（internal/version 常量 + -ldflags 注入）；setup 状态/--version/安装器/Info.plist 同源 | 保持 P1 双源（launcher VERSION + installer define）：已知 CLEANUP-LAUNCH-011 | 推荐（有意差异，低风险） |
| D13 | 游戏插件形态边界 | **CLI 不决定插件形态**：插件保持独立文件（.dll/.dylib/.so），由 task-70 决定 C++/Go c-shared；launcher 只负责安装/签名/记录路径，CLI 不感知实现 | 若 Go c-shared：产物文件名/ABI 不变（REQ-PLUG），launcher 安装逻辑不变 | 依赖 task-70；本设计只锁定"外置文件+安装契约" |

## 1. 成品形态

### 1.1 单二进制 vs 多二进制

| 维度 | 单二进制（推荐） | 多二进制 |
|---|---|---|
| 打包/签名 | 1 个可执行文件（+外置 piper/plugin）；签名/公证/杀软误报面小 | 4 个可执行文件分别签名，安装器/更新器复杂 |
| 版本一致性 | 同一版本串；launcher/server/tools 天然同步 | 可能出现 launcher 与 server 版本漂移 |
| 代码复用 | internal/* 共享；launcher 直接复用 server 启动逻辑/路径 | 需拆共享库或重复代码 |
| 进程模型 | launcher 以自身路径 + server 子命令 spawn（os.Executable），无需 PATH/相对路径假设 | 需要按安装目录找兄弟二进制；路径/权限问题多 |
| 内存/启动 | 单进程启动一次；子命令按需执行 | 与单二进制相近 |
| 缺点 | 二进制包含 parser/generator/server 全部代码，体积较大（预计 20–35MB，可接受） | 每进程更小，但总包体更大（重复依赖） |

**结论**：单二进制 ats-co-driver（Windows ats-co-driver.exe，macOS app 内 Contents/MacOS/ATS Co-Driver），子命令：

    ats-co-driver [launcher]            默认/显式：首启流程 + setup 页 + 启动 server 子进程
    ats-co-driver server [flags]        独立 server（launcher 子进程；P5 harness 直接使用）
    ats-co-driver tools parser [flags]  地图解析（Node parser.mjs 对齐）
    ats-co-driver tools generator <cmd> [flags]  地图生成（Node generator.mjs 对齐）
    ats-co-driver version               版本（人类可读）
    ats-co-driver help | --help         用法
    ats-co-driver --version             版本（退出 0）

> 无参数默认 launcher 保持 P1 快捷方式/.app 行为；安装器/脚本可显式写 launcher。

### 1.2 P1 四入口 + 插件 + 启动脚本的映射

| P1 入口/资产 | P1 源/产物 | Go 形态 | 行为契约 |
|---|---|---|---|
| launcher | apps/codriver/launcher.ts → app/launcher.mjs | 二进制 launcher 子命令（默认） | REQ-LAUNCH 全部（流程/setup 页/地图/语音/插件/server 交接） |
| server | apps/codriver/server.ts → app/server.mjs | 二进制 server 子命令 | REQ-UIAPI/REQ-TEL/REQ-MAP 线上契约；env/ready 相同（见 §2/§3） |
| parser | clis/parser/index.ts → app/tools/parser.mjs | tools parser | REQ-PARSER-CLI 参数/输出/退出码一致 |
| generator | clis/generator/index.ts → app/tools/generator.mjs | tools generator | REQ-GEN-001..007 参数/输出/退出码一致（12 子命令） |
| 游戏插件 | plugin/codriver.cpp → ats_codriver.dll/.dylib | 不变（独立原生文件；C++ 或 task-70 决策形态） | REQ-PLUG；launcher 负责安装/签名/记录路径 |
| Web UI | apps/codriver/web/index.html+js+css | go:embed（或 CODRIVER_WEB_DIR 外置） | REQ-WEB/REQ-UIAPI；静态请求路径不变 |
| MapLibre | node_modules/maplibre-gl/dist | go:embed 2 文件（js/css）或 CODRIVER_MAPLIBRE_DIR | style/sprite/tiles 路径不变 |
| Piper | build/tools/piper-*/ → app/piper/ | 外置 piper/（或平台安装目录） | REQ-PLAT TTS；CODRIVER_PIPER_EXE 可覆盖 |
| 地图参考数据 | clis/generator/resources（Natural Earth 等 8.4MB） | go:embed（或 CODRIVER_RESOURCES_DIR） | REQ-GEN 输入数据；工具直接读内嵌 FS |
| 原生 addons | parser build/Release/*.node | 丢弃（Go 原生实现） | REQ-PARSER；CODRIVER_NATIVE_DIR 接受但忽略（兼容旧脚本） |
| Node 运行时 | node/node.exe | 丢弃 | 用户无需安装 Node |
| 启动脚本（Win） | ATS Co-Driver.cmd → node launcher.mjs | ATS Co-Driver.cmd → ats-co-driver.exe launcher（或直接 exe 快捷方式） | 单实例/窗口保持打开；待打包任务更新 |
| 启动脚本（mac） | Contents/MacOS/ATS Co-Driver（launcher.sh）→ node | Contents/MacOS/ATS Co-Driver = Go 二进制（launcher 默认） | Finder 启动；日志仍写 ~/Library/Logs/ATS-Co-Driver.out.log |
| 安装器/防火墙 | installer.iss：规则 program=node/node.exe | 改为 {app}/ats-co-driver.exe；profile private,public + remoteip localsubnet | 局域网可访问；P4 打包任务 |
| 卸载器 | 按 node.exe 路径杀进程 + plugin-paths.txt | 按 ats-co-driver.exe 路径杀进程；plugin-paths.txt 不变 | 停服、删插件、可选删 HOME |
| Info.plist/图标 | build/macos | Go 二进制放入 MacOS；版本由构建注入 | Bundle 标识/最低 macOS 12 保持 |

### 1.3 产物布局（Windows/macOS；Linux 为 P6）

**Windows（installer 安装到 Program Files/ATS Co-Driver）**

    ATS Co-Driver/
      ATS Co-Driver.cmd                启动：ats-co-driver.exe launcher（保留窗口）
      ats-co-driver.exe                Go 单二进制
      piper/                           Piper 运行时（piper.exe + 依赖 + espeak-ng-data，可选）
      plugin/ats_codriver.dll          游戏插件（launcher 复制到游戏目录）
      resources/                       可选：外置参考数据（若未 embed）
      LICENSE.txt, THIRD-PARTY-NOTICES.txt, codriver.ico

**macOS（ATS Co-Driver.app）**

    ATS Co-Driver.app/
      Contents/
        Info.plist
        MacOS/ATS Co-Driver            Go 单二进制（launcher 默认）
        Resources/
          piper/                       外置 Piper（若打包）
          plugin/ats_codriver.dylib
          resources/                   可选：外置参考数据
          icon.icns
      （卸载器/README 与 P1 相同，按新二进制路径调整停止逻辑）

**Linux（P6 定义，P4 仅要求可编译/非产品验收）**

    /usr/bin/ats-co-driver 或 ~/.local/bin/ats-co-driver + share 目录；XDG 路径；不进 P5 门禁（ADR-001）。

> P1 的 app/ 子目录、node/ 运行时、.mjs 产物不再保留；安装器/脚本/文档在 P4 打包任务中同步更新（本设计只定义目标形态）。

### 1.4 用户数据布局（ADR-002 冻结，不变）

    <HOME> = CODRIVER_HOME > macOS ~/Library/Application Support/ATS Co-Driver > Windows %LOCALAPPDATA%/ATS Co-Driver
      launcher.json / plugin-paths.txt
      map/{parser,gen,sprites,progress.json,stamp.json}
      data/{settings.json,favourites.json,job-windows.json}
      voice/{en_US-amy-medium.onnx,.onnx.json}
      logs/{launcher.log,server.log,map-parse.log,map-graph.log,map-map.log,map-icons.log}
      launcher.lock                  ← 新增（单实例；内部文件，不属 P1 契约；ADR 增补）

## 2. CLI 契约

### 2.1 命令矩阵

| 命令 | 用途 | 用户可见 | 稳定契约 | 依据 |
|---|---|---|---|---|
| ats-co-driver（无参数） | launcher 首启流程 | 是（快捷方式/.app） | 默认行为与 P1 launcher 一致（REQ-LAUNCH） | REQ-LAUNCH-FLOW-004 |
| ats-co-driver launcher | 显式同上 | 是（脚本/测试） | 同上 | 本设计 |
| ats-co-driver server | 独立 server（launcher 子进程；P5 harness） | 间接（用户看不到） | env/ready/退出语义（§2.3/§3）；线上契约 ADR-002 | REQ-LAUNCH-SERVER-002/003 |
| ats-co-driver tools parser | 地图解析 | 否（内部工具，可手动运行） | REQ-PARSER-CLI-001..015 参数/输出/退出码 | REQ-PARSER |
| ats-co-driver tools generator <cmd> | 地图生成 | 否（内部工具） | REQ-GEN-001..007 + 12 子命令 | REQ-GEN |
| ats-co-driver version | 版本 | 是（排障） | 输出一行稳定版本号（建议 ATS Co-Driver <version>） | 本设计 D12 |
| ats-co-driver --help / help | 用法 | 是 | 退出 0；列出子命令与开发标志 | 本设计 D5 |
| ats-co-driver --version（全局任意层级） | 版本 | 是 | 退出 0；格式同 version | 本设计 D12 |

> 未知子命令：打印用法到 stderr，退出 1（与 Node yargs 参数错误一致）；未知选项在 launcher 下忽略（REQ-LAUNCH-CLI-001 兼容），在 tools 下按 Node yargs 默认行为处理（未启用 strict：未知选项不报错，除非命令声明 strict）。

### 2.2 launcher（默认子命令）

**保持不变（用户可见契约）**：

- 启动横幅（stdout，前后空行，原文）：
  ATS Co-Driver <VERSION>
  Keep this window open while you play, closing it stops Co-Driver.
- 顺序：HOME 初始化/日志 → 已运行探测 → setup HTTP 页 → 打开浏览器 → 找游戏 → 插件安装/controls → 地图构建（可重试）→ 语音下载 → 1800ms 交接 → 关闭 setup、启动 server 子进程 → 转发输出/等待退出。
- setup 端点（127.0.0.1:PORT）：GET /setup/status、POST /setup/game-dir、POST /setup/retry、POST /setup/open-logs、GET /icon.svg、其它 GET → setup.html；body/状态 schema 按 REQ-LAUNCH §11.3；ADR-003 的 BUG-LAUNCH-001 修正语义生效（非法 JSON → 400）。
- 退出语义：server 子进程退出 → 先记录 "Co-Driver server stopped (exit <code>)"，再以该 code 退出（null→0）；main 早期异常只记录不退出；uncaught 只记录。
- 已运行探测：GET /api/connect 超时 1500ms；成功（见 D8 增强校验）→ 打开 /connect 并退出 0，不启动 setup、不装插件、不建图。
- 端口：CODRIVER_PORT/--port 解析为非 0 数字则用，否则 8080（REQ-LAUNCH-FLOW-002）。
- 日志：HOME/logs/launcher.log（覆盖写，行首 HH:MM:SS）；server 子进程 stdout+stderr 原样写 server.log 并转发到 launcher stdout；地图阶段写 map-parse.log/map-graph.log/map-map.log/map-icons.log。

**新增（仅显式使用时生效；D5，需 ADR/REQ-LAUNCH 增补）**：

| 标志 | 环境等价 | 语义 | 用于 |
|---|---|---|---|
| --headless | CODRIVER_HEADLESS=1 | 不打开浏览器（等价 NO_BROWSER）；仍起 setup 页并完成流程；保持前台运行并监督 server | P5 launcher/setup 测试 |
| --no-browser | CODRIVER_NO_BROWSER=1 | 不打开浏览器（与 P1 环境变量一致） | P5 |
| --no-plugin | CODRIVER_NO_PLUGIN=1 | 跳过插件安装/controls（与 P1 一致） | P5 |
| --home <dir> | CODRIVER_HOME | 覆盖用户数据目录 | P5/测试 |
| --data-dir <dir> | CODRIVER_DATA_DIR | 覆盖 HOME/data（仅 server；默认 HOME/data） | P5 隔离 settings/favourites/job-windows |
| --port <n> | CODRIVER_PORT | setup/server 端口（0=自动分配，见 §3.5；P1 不接受 0，新增仅测试） | P5 |
| --game-docs <dir> | CODRIVER_GAME_DOCS | 覆盖游戏用户目录 | P5 |
| --program-dir <dir> | CODRIVER_PROGRAM_DIR | 程序目录（默认二进制所在目录） | 打包/测试 |
| --web-dir <dir> | CODRIVER_WEB_DIR | 外置 web 资产（默认内嵌） | P5 静态资产对照 |
| --maplibre-dir <dir> | CODRIVER_MAPLIBRE_DIR | 外置 maplibre（默认内嵌） | P5 |
| --resources-dir <dir> | CODRIVER_RESOURCES_DIR | 外置参考数据（默认内嵌） | 开发 |
| --piper-exe <path> | CODRIVER_PIPER_EXE | Piper 可执行路径 | P5/平台 |
| --log-level <debug/info/warn/error> | CODRIVER_LOG_LEVEL | 日志级别（默认 info；launcher/server/tools 共享） | 排障/P5 |
| --help / --version | — | 用法/版本，退出 0 | 用户/CI |

> 这些标志/环境变量只影响进程行为，不改变 HTTP/WS/文件线上契约（ADR-002）；安装器/快捷方式永不传参 → 默认路径逐行为保持。

### 2.3 server 子命令

| 项 | 契约 |
|---|---|
| 调用（P5/launcher） | ats-co-driver server [--port N] [--home DIR] [--web-dir DIR] [--maplibre-dir DIR] [--game-docs DIR] [--piper-exe PATH] [--plugin-ws URL] [--log-level L] [--data-dir DIR] |
| 环境（P1 原名，launcher 显式注入） | CODRIVER_PROGRAM_DIR、CODRIVER_HOME、CODRIVER_WEB_DIR、CODRIVER_MAPLIBRE_DIR、CODRIVER_PIPER_EXE、CODRIVER_GAME_DOCS、CODRIVER_PORT |
| 新增测试环境 | CODRIVER_PLUGIN_WS（默认 ws://127.0.0.1:25555/ws）、CODRIVER_TEST_MODE=1（解锁测试专用覆盖与端口 0）、CODRIVER_LOG_LEVEL |
| 监听 | HTTP/WS 0.0.0.0:PORT（dashboard 局域网可访问）；不改 |
| 就绪 | 地图/图数据加载成功 + TCP listen 成功后：stdout 打印一行 ready: open <urls>（含 "ready: open" 子串；URL 列表为局域网地址，至少 http://127.0.0.1:PORT）；同时 HOME/logs/server.log；launcher 以 /ready: open/ 检测 |
| 插件连接 | 默认 dial ws://127.0.0.1:25555/ws；失败每 2000ms 重连；CODRIVER_PLUGIN_WS 覆盖目标（仅测试；见 §4） |
| 失败 | 地图数据缺失/加载失败 → stderr/日志明确错误 + 退出码 1（不打印 ready）；端口占用 → 日志 + 退出码 1；launcher 收到子进程退出后按 REQ-LAUNCH-SERVER-004 传播 |
| 退出 | SIGTERM/SIGINT（含 Windows Ctrl+C/Ctrl+Break 映射）→ 停止 HTTP/WS 监听、关闭 dashboard/插件连接、释放端口 → 退出码 0；5s 未完成则强制退出（仍在 5s 内继续清理，超时后退出 1 并记录）；第二个信号立即退出（130/1 由平台约定，记录） |
| 无信号场景 | 父进程被强杀时（Windows Job Object，见 D7）server 一并终止；macOS/Unix 进程组由 launcher/Job 控制 |
| 不使用 CODRIVER_NO_BROWSER | server 不打开浏览器（忽略） |
| 不做 | 不做单实例（单实例由 launcher 负责）；不改变 REQ-UIAPI 任何端点/消息 |

### 2.4 tools 子命令（与 Node CLI 对齐）

**2.4.1 parser（REQ-PARSER-CLI-001..015 全量）**

    ats-co-driver tools parser -i <gameDir> -o <outDir> [--includeDlc <bool>] [-m defs|icons|all] [--dryRun] [--help] [--version]

- 必填：-i/--inputDir、-o/--outputDir；~ 展开规则、.scs 发现/过滤、输出布局（JSON/icons/version.txt）、退出码（成功 0；未捕获错误 1）、--dryRun 不写文件、进度 stdout 行含 NN%（供 launcher 进度条）；--help/--version 与 Node yargs 输出等价（文本可微调，语义/退出码一致）。
- CODRIVER_NATIVE_DIR：接受并忽略（Go 无 .node addon）；设置时不报错，debug 日志提示。
- 产物必须同时被 P4 server 与 P1 兼容（HOME/map/parser 布局不变）。

**2.4.2 generator（REQ-GEN-001..007 全量 12 子命令）**

    ats-co-driver tools generator <map|data-subset|prefab-curves|ets2-villages|extra-labels|footprints|contours|achievements|spritesheet|graph|roundabouts|search> [flags]

- 12 子命令顺序/注册、单命令约束（多命令报错退出 1）、--help 退出 0、未知/缺参退出 1。
- 通用：-m/--map（usa|europe；单值命令 vs array 命令差异按 REQ-GEN-004）、-i/--inputDir、-o/--outputDir、--dryRun（语义矩阵 REQ-GEN-005）、focus 选项（-f/-c/-r 与互斥、默认 5000、parseFloat 规则）、~ 展开、输出目录自动创建。
- 退出码：0 成功（含 dryRun）；1 通用/缺输入/参数错误/外部命令失败；2 仅 focusCity 不存在（REQ-GEN-006 唯一业务码）。
- 进度/日志：stdout/stderr 人类可读；错误必须 error 级；bigint 以 hex 输出；进度条总数/单位一致；非 TTY 不崩溃。
- 产品 launcher 实际调用：parser（all）、generator graph（-m usa -i parser -o gen）、generator map（... --type geojson）、generator spritesheet（-o HOME/map/sprites）；调用参数与 P1 §11.4 逐字一致（仅前缀由 tools/generator.mjs 变为 tools generator）。
- 其余子命令（data-subset/prefab-curves/ets2-villages/extra-labels/footprints/contours/achievements/roundabouts/search）：产品可达（同一 bundle 入口），CLI 契约保持；实现排期见 D9/P4 任务。

> tools 的**子命令前缀**（tools parser vs parser.mjs）属于打包形态变化，不是工具 flag 契约变化；REQ-PARSER/REQ-GEN 的 flag/输出/退出码保持逐项一致。

### 2.5 环境变量清单与优先级

| 变量 | 读取者 | 语义 | 默认 | 状态 |
|---|---|---|---|---|
| CODRIVER_HOME | launcher/server/tools | 用户数据根 | 平台默认（REQ-PLAT/LAUNCH） | P1 原样 |
| CODRIVER_PORT | launcher/server | setup/server 端口（非 0 数字；否则 8080） | 8080 | P1 原样（新增 --port 0 仅测试） |
| CODRIVER_PROGRAM_DIR | launcher/server/tools | 程序目录 | 二进制所在目录 | P1 原样（P1=import.meta.dirname） |
| CODRIVER_WEB_DIR | server/launcher | web 资产目录 | 内嵌 | P1 原样（P1=PROGRAM_DIR/web） |
| CODRIVER_MAPLIBRE_DIR | server | maplibre 目录 | 内嵌 | P1 原样 |
| CODRIVER_GAME_DOCS | launcher/server | 游戏用户目录 | 平台默认 | P1 原样 |
| CODRIVER_PIPER_EXE | launcher/server | Piper 可执行 | PROGRAM_DIR/piper/piper[.exe] | P1 原样 |
| CODRIVER_NATIVE_DIR | tools parser | 原生 addon 目录 | 无 | P1 原样；Go 接受并忽略 |
| CODRIVER_NO_BROWSER | launcher/platform | 不打开浏览器 | 未设置 | P1 原样 |
| CODRIVER_NO_PLUGIN | launcher | 跳过插件安装 | 未设置 | P1 原样 |
| CODRIVER_PLUGIN_WS | server | 插件 WS URL 覆盖（默认 ws://127.0.0.1:25555/ws） | 见左 | 新增（测试专用，P5 TBD-P5-02） |
| CODRIVER_TEST_MODE | launcher/server/tools | 解锁测试专用覆盖（--port 0、非 loopback plugin-ws 警告等） | 未设置 | 新增（测试专用） |
| CODRIVER_DATA_DIR | server | 覆盖 HOME/data（settings/favourites/job-windows） | HOME/data | 新增（测试/隔离） |
| CODRIVER_LOG_LEVEL | 全部 | debug/info/warn/error | info | 新增（NFR-OBS） |
| CODRIVER_RESOURCES_DIR | tools generator | 地图参考数据目录 | 内嵌 | 新增（开发/P5 覆盖） |
| CODRIVER_HEADLESS | launcher | 等价 --headless | 未设置 | 新增（可选） |

优先级：**命令行标志 > CODRIVER_* 环境变量 > 默认值**；launcher 显式注入 server 的 7 个 P1 环境变量（覆盖同名继承值），与 REQ-LAUNCH-SERVER-002 相同。新增变量不影响这 7 个的语义。

### 2.6 退出码

| 场景 | 码 | parity 说明 |
|---|---|---|
| 成功（正常结束/--help/--version/dryRun） | 0 | Node 同 |
| 参数错误/缺参/choices 冲突/单命令约束 | 1 | Node yargs 同（REQ-PARSER-CLI-010、REQ-GEN-006） |
| 通用运行时错误（输入缺失、处理失败、外部命令失败） | 1 | Node 未捕获异常/错误路径同 |
| generator focus city 不存在 | 2 | REQ-GEN-006 唯一业务码 |
| server 端口占用/地图加载失败 | 1 | launcher 传播；P1 子进程退出码语义保持 |
| launcher 正常（server 退出后） | = server 子进程退出码（null→0） | REQ-LAUNCH-SERVER-004 同 |
| launcher 被 SIGTERM/SIGINT 优雅关闭 | 0 | P1 无处理（有意差异，D7） |
| launcher 收到第二个信号/超时强杀 | 130（Unix）/1（Windows） | 记录并登记差异 |
| 已运行探测命中 | 0 | P1 同（打开 /connect 后返回） |

### 2.7 进程与信号

| 进程 | 信号/事件 | 行为 |
|---|---|---|
| launcher | SIGINT/SIGTERM（Unix）；Ctrl+C/Ctrl+Break、关闭控制台（Windows） | 设置 shuttingDown；向 server 子进程发 SIGTERM（Windows 用 Job Object/GenerateConsoleCtrlEvent 或 Kill）；等待 5s；超时 Kill；关闭 setup 监听/连接；写日志；退出 0 |
| launcher | 控制台窗口关闭（Windows） | Job Object（JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE）确保子进程不遗留；与 P1 行为差异登记 |
| launcher | 崩溃/被 SIGKILL | 无清理（与 P1 一致）；下次启动单实例锁检测 stale PID |
| server | SIGTERM/SIGINT | graceful：http.Server.Shutdown(ctx 3s)、关闭 WebSocketServer/clients、关闭插件连接、停止定时器；退出 0；5s 上限 |
| server | 父进程退出 | 由 Job Object/进程组/父监控（可选 ppid 检查）终止；P5 显式 SIGTERM 后必须退出 0 |
| server | 端口被占用 | 退出 1，stderr/日志明确；不打印 ready |
| tools parser/generator | SIGINT | 默认终止（Node 默认）；写半成品文件风险由 launcher 的进度/重跑语义处理；P4 可选 context cancel→退出 130，需与 P1 行为对比后定 |
| 所有 | panic | recover 到顶层，写日志，退出 1（不打印 ready）；tools 保持 stderr 错误+1（Node 未捕获异常） |

### 2.8 单实例、端口占用与已运行探测

- **单实例锁**（新增，D8）：launcher 在 HOME 创建 launcher.lock（PID+port+version+启动时间）；启动时读取并检测 PID 是否存活（Unix kill(pid,0)；Windows OpenProcess/QueryFullProcessImageName 校验路径）且 /api/connect 响应形状匹配；stale → 覆盖；活锁 → 打开 /connect 并退出 0。
- **已运行探测**（增强 D8）：GET /api/connect 1500ms；除 2xx 外校验 JSON 含 urls[]/plugin:boolean（或未来 version 字段），避免把其它本地服务误判为本产品（CLEANUP-LAUNCH-007）；不符 → 按未运行继续（setup 页端口占用错误路径与 P1 一致）。
- **端口占用**：setup 监听失败 → status.error 显示（P1 行为：页面显示错误、launcher 不退出）；server 监听失败 → 退出 1，launcher 转发后退出。
- 双启动竞争：锁+端口绑定使第二个实例稳定地打开 /connect 或显示错误，不再靠 2xx 误判（有意差异）。

### 2.9 stdout / 日志契约

- launcher：banner 原文 + log 行（行首 HH:MM:SS）；stderr 不主动写（P1 同）；server 子进程 stdout/stderr 原样转发。
- server：启动/连接/地图加载日志；**就绪行必须包含 "ready: open"**（P1 launcher 正则依赖）；建议格式 HH:MM:SS ready: open http://<ip>:<port>；错误写 stderr/日志。
- tools：stdout 日志/进度；进度行必须含 NN% 数字（launcher 进度条正则 /(\d{1,3})%/ 解析）；文本可措辞不同（REQ-PARSER-CLI-014/REQ-GEN-007 允许）。
- 文件日志路径/命名保持 P1（§1.4）；不新增用户可见日志文件（内部 debug 可写 launcher.log）。
- 日志级别：error/warn/info/debug 过滤 stdout/文件；默认 info；tools 日志格式仍须错误 error 级、警告 warn 级（REQ-GEN-007）。

## 3. 启动时序与就绪契约

### 3.1 路径与配置解析顺序（launcher/server/tools 共用规则）

1. 可执行文件目录：os.Executable() → PROGRAM_DIR；可用 --program-dir/CODRIVER_PROGRAM_DIR 覆盖。
2. 子命令/标志解析（CLI 覆盖 env；未识别标志按 §2.1 处理）。
3. HOME：--home > CODRIVER_HOME > 平台默认（macOS ~/Library/Application Support/ATS Co-Driver；Windows %LOCALAPPDATA%/ATS Co-Driver）；启动时 mkdir -p HOME/{map,logs,voice}（server 额外 mkdir HOME/data）。
4. 资产根：--web-dir/CODRIVER_WEB_DIR > 内嵌 web；--maplibre-dir/CODRIVER_MAPLIBRE_DIR > 内嵌 maplibre；--resources-dir/CODRIVER_RESOURCES_DIR > 内嵌 resources；--piper-exe/CODRIVER_PIPER_EXE > PROGRAM_DIR/piper/piper[.exe]。
5. 端口：--port > CODRIVER_PORT（解析失败/0 → 8080；--port 0 仅 CODRIVER_TEST_MODE=1 允许，见 §3.5）。
6. 插件 WS：--plugin-ws > CODRIVER_PLUGIN_WS > 默认 ws://127.0.0.1:25555/ws（仅测试覆盖，见 §4）。
7. 日志级别：--log-level > CODRIVER_LOG_LEVEL > info。
8. GAME_DOCS：--game-docs > CODRIVER_GAME_DOCS > 平台默认（Documents/American Truck Simulator；macOS Application Support）。

### 3.2 launcher 启动时序

| # | 阶段 | 行为 | 失败/异常 | 就绪/信号 |
|---|---|---|---|---|
| 0 | 进程启动 | banner → 创建 HOME/logs + 打开 launcher.log（覆盖） | HOME 不可写：日志尽力写临时文件并继续/或 setup 错误（P1 行为：mkdir 同步抛错 → 未捕获 → 记录） | — |
| 1 | 已运行探测 | GET /api/connect 1500ms + 形状校验（D8） | 非本产品/超时 → 继续 | 命中 → 打开 /connect，退出 0 |
| 2 | 单实例锁 | 创建/校验 HOME/launcher.lock（D8） | 活锁且 /api/connect 可用 → 打开 /connect 退出 0；stale 清理 | — |
| 3 | setup 监听 | HTTP 127.0.0.1:PORT；GET / 返回 setup.html；注册 4 个 setup 端点 + /icon.svg | 端口占用：status.error 显示，launcher 保持运行（P1 parity）；捕获 uncaught 只记录 | 页面可用视为 setup ready |
| 4 | 打开浏览器 | --headless/NO_BROWSER 时不打开；URL http://localhost:PORT/ | 失败静默（P1） | — |
| 5 | 找游戏 | 保存的 launcher.json → Steam 查找 → 已知路径；找不到等待页面 POST /setup/game-dir | 页面选目录；isAtsDir 校验 | 步骤状态 game=ok |
| 6 | 插件 | 复制 plugin/ats_codriver.* 到游戏 plugins/；macOS xattr+codesign；记录 plugin-paths.txt；修补 controls（游戏关闭时） | EBUSY/EPERM 文案与 P1 一致（REQ-LAUNCH-PLUGIN） | 步骤状态 plugin=ok/warn/fail |
| 7 | 地图 | stamp/progress 检查 → parser all → generator graph → map --type geojson → spritesheet；每阶段写 map-*.log；失败等待 /setup/retry | 失败显示报告 URL/reason，可重试；progress.json 校验（CLEANUP-LAUNCH-003/005 修正） | 步骤状态 map=ok |
| 8 | 语音 | HOME/voice 检查；缺失下载 Piper Amy（约 60MB） | 失败 warn，使用系统语音（P1） | voice=ok/warn |
| 9 | 交接 | set server=run；等待 1800ms（保持 REQ-LAUNCH-SERVER-001 固定值）；closeAllConnections；close setup 监听 | — | 之后 /setup/status 不可用 |
| 10 | 启动 server | spawn 自身 server 子命令，env=继承 + 7 个 P1 变量（CODRIVER_PROGRAM_DIR/HOME/WEB_DIR/MAPLIBRE_DIR/PIPER_EXE/GAME_DOCS/PORT）；stdout/stderr → server.log + launcher stdout；/ready: open/ → 状态 Running | 启动失败：server 退出码传到 launcher | server ready 行 |
| 11 | 监督/退出 | 等待子进程；收到 SIGINT/SIGTERM → 停止子进程（grace 5s）后退出 0；子进程退出 → 记录并按 code 退出 | — | 进程退出 |

### 3.3 server 启动时序

| # | 阶段 | 行为 | 失败 |
|---|---|---|---|
| 1 | 配置解析 | §3.1 顺序；server 忽略 --headless/--no-browser/--no-plugin（不适用） | 参数错误 → 1 |
| 2 | 数据加载 | 读 HOME/map：parser JSON + usa-graph.json + gen/usa-map.geojson + sprites；DLC/城市/公司/图索引；内存/GPU 无关 | 缺失/解析失败 → 日志 + 退出 1，不 ready |
| 3 | 业务初始化 | settings/favourites/job-windows 读取（P1 默认合并）；导航/建议/ETA/语音状态；定时器启动（10Hz state 等） | 损坏文件回退默认（REQ-UIAPI-124） |
| 4 | 插件连接 | dial 插件 WS（默认 25555；测试覆盖）；失败每 2000ms 重连，不阻塞 HTTP | 插件不在不影响 HTTP（P1） |
| 5 | HTTP 监听 | 0.0.0.0:PORT；注册全部 REQ-UIAPI 端点/静态/瓦片；WS /ws | EADDRINUSE → 日志 + 退出 1 |
| 6 | 就绪输出 | 监听成功后 stdout：HH:MM:SS ready: open http://<ip>:PORT（含局域网 URL 列表，P1 语义） | — |
| 7 | 运行 | 处理 HTTP/WS/遥测；周期性 DLC 检查等 | 未捕获 panic → recover，日志，退出 1 |
| 8 | 关闭 | SIGTERM/SIGINT → graceful（§2.7） | 5s 超时强制 |

### 3.4 setup → server 交接

- 固定等待 1800ms 保持 REQ-LAUNCH-SERVER-001（页面 800ms 轮询窗口）；之后 closeAllConnections + close；再启动 server（避免端口冲突）。Go 实现按需求保留该时序；是否改为事件驱动属 REQ/CLEANUP 决策（Q-LAUNCH-05），本设计不改变。
- 交接失败（setup close 超时/端口仍占用）→ 记录 status.error；按 P1 行为不主动退出，页面显示错误。
- server 首次 ready 前，setup 页已关闭；用户看到“loading”最后状态（P1 行为）。P5 断言：交接后 GET /setup/status 连接失败/超时，GET /api/meta 逐步 200。

### 3.5 P5 harness 的启动/等待/关闭契约（解决 TBD-P5-01）

**目标**：P5 以确定性方式启动 Go server、喂假插件、等待就绪、收集日志、优雅关闭；不依赖 launcher/setup 页（L2）。

**3.5.1 P5 启动命令（固定）**

    <CODRIVER_BIN> server \
      --home <tmpHome> --port <freePort> \
      --web-dir <assetsDir> --maplibre-dir <maplibreDir> \
      --game-docs <tmpDocs> \
      --plugin-ws ws://127.0.0.1:<fakePluginPort>/ws \
      --log-level debug

- CODRIVER_BIN：P4 产物路径（P5 环境变量；默认 golang/build/ats-co-driver）。P4 必须在 build 输出旁给出 SHA-256 与版本。
- 不传 --no-browser（server 无浏览器）；CODRIVER_TEST_MODE=1 必须在环境中（允许非默认 plugin-ws/端口 0）。
- 也可用环境变量等价（CODRIVER_HOME/PORT/WEB_DIR/MAPLIBRE_DIR/GAME_DOCS/PLUGIN_WS）；优先级 CLI > env。
- stdio：stdout/stderr 必须 pipe（P5 捕获用于日志/ready 校验），不得继承/丢弃。

**3.5.2 就绪判定（P5 权威）**

1. 轮询 GET http://127.0.0.1:<freePort>/api/meta，200 且 body 含 bounds/mapMPerGameM/laneM → ready；超时 30s（真实地图/慢 CI 60s）；每 100ms 轮询。
2. 可选辅助：stdout 出现 "ready: open"（launcher 契约同款）；若两者不一致（先 stdout 后 HTTP）以 /api/meta 为准。
3. 启动失败判定：进程提前退出（记录 exit code/stdout/stderr）；超时（保留日志，标记 INFRA 而非产品失败）。
4. 不要求新增 /health 端点；/api/meta 已是 REQ-UIAPI-001 契约。

**3.5.3 关闭与清理（P5 验收）**

- P5 发送 SIGTERM（Windows：taskkill /PID 不带 /F，或 GenerateConsoleCtrlEvent；实现见 P5 harness）；期望 5s 内退出码 0；端口可重新绑定；无孤儿进程（进程组/Job 检查）。
- 若 5s 未退出 → 记录 FAIL（lifecycle），SIGKILL 清理并标记 INFRA/缺陷。
- launcher 相关 P5 用例（setup/connect 页）单独用 launcher 子命令 + --headless --no-browser --home ... --port 0（§2.2）；launcher 打印 setup URL/实际端口（--port 0 时在 stdout 行输出实际端口，建议格式 setup: http://127.0.0.1:<port>/）。--port 0 的端口输出是 P5 启动契约的一部分，P4 需实现。

**3.5.4 P5 不依赖的契约**

- 不依赖 launcher 步骤状态/地图构建（P5 使用预置 HOME/map fixture 或 mini map）。
- 不依赖 PC TTS/Piper（设 settings.voice.output=device 或 off；P5 用设备端 say 断言）。
- 不依赖真实游戏插件（假插件实现 REQ-PLUG wire 子集）。

### 3.6 map 就绪检测（launcher/server 双方）

| 检查者 | 检查 | 判定 |
|---|---|---|
| launcher（buildMap 前） | HOME/map/stamp.json {fingerprint,builder} 与当前游戏指纹/版本匹配；gen/usa-map.geojson + parser/usa-graph.json 存在 | 匹配→跳过构建（map=ok）；不匹配→按 progress.json 断点续建/全量重建 |
| launcher（每阶段后） | progress.json phases 追加；graph 后复制 usa-graph.json 到 parser/；map 后重命名 ats.geojson→usa-map.geojson | 失败→不写 progress，等待 retry |
| server（启动时） | 必需文件：HOME/map/parser/*.json（含 usa-graph.json）、HOME/map/gen/usa-map.geojson、HOME/map/sprites（可选） | 缺失/解析失败→退出 1，不 ready；launcher 据此提示重试/重建 |
| P5（fixture） | 预置 HOME/map（mini/real）或 symlink；不运行 launcher 地图构建 | P5 启动前自检文件存在，否则标记 INFRA |

- map 数据是 server 就绪的前置；server 不自动重建地图（与 P1 一致），构建只由 launcher 负责。
- 地图构建失败/中断的恢复：progress.json 只记录已完成阶段，重试从失败阶段继续（P1 语义）；Go 额外校验阶段产物存在，缺失则该阶段重跑（修复 CLEANUP-LAUNCH-003/005）。

### 3.5.5 P5 harness 伪代码（启动/等待/关闭）

    const bin = process.env.CODRIVER_BIN ?? "golang/build/ats-co-driver";
    const home = fs.mkdtempSync(path.join(os.tmpdir(), "p5-home-"));
    const docs = fs.mkdtempSync(path.join(os.tmpdir(), "p5-docs-"));
    const plugin = await startFakePlugin({ port: 0 });          // Node ws，随机端口
    const port = await getFreePort();
    fs.symlinkSync(mapFixture, path.join(home, "map"));
    const child = spawn(bin, [
      "server", "--home", home, "--data-dir", path.join(home, "data"),
      "--port", String(port), "--web-dir", webDir, "--maplibre-dir", maplibreDir,
      "--game-docs", docs, "--plugin-ws", "ws://127.0.0.1:" + plugin.port + "/ws",
      "--log-level", "debug",
    ], { env: { ...process.env, CODRIVER_TEST_MODE: "1" }, stdio: ["ignore", "pipe", "pipe"] });
    const logs = [];
    child.stdout.on("data", d => logs.push(d.toString()));
    child.stderr.on("data", d => logs.push(d.toString()));
    await waitFor(async () => {
      const r = await fetch("http://127.0.0.1:" + port + "/api/meta").catch(() => null);
      return r && r.status === 200;
    }, 30000);
    // ... tests ...
    child.kill("SIGTERM");
    const code = await waitExit(child, 5000);                   // 期望 0
    await plugin.close(); fs.rmSync(home, { recursive: true, force: true });

## 4. 测试可注入性

### 4.1 原则

- 只增加**进程配置**，不改变 HTTP/WS/文件线上契约（ADR-002）；线上端口/路径/消息保持不变。
- 测试专用开关必须可用于 P5/P3，但不得影响默认用户路径；--port 0、非 loopback 插件 URL 等需 CODRIVER_TEST_MODE=1 才允许。
- 所有覆盖项有日志（debug/warn）说明已生效，便于诊断。

### 4.2 测试注入项清单

| 注入项 | 方式 | 生效条件 | 用途 |
|---|---|---|---|
| CODRIVER_PLUGIN_WS | env/--plugin-ws | 默认允许 loopback URL；非 loopback 需 CODRIVER_TEST_MODE=1 | P5 fake plugin 随机端口、并行 server、插件故障注入（指向关闭端口/延迟服务器） |
| --port 0 | CLI | CODRIVER_TEST_MODE=1 | P5 避免端口碰撞；server/launcher 在 ready/setup stdout 行输出实际端口 |
| --home/CODRIVER_HOME | CLI/env | 始终 | P5 每用例隔离 HOME/data/map |
| --web-dir / --maplibre-dir | CLI/env | 始终 | P5 对比"未修复/修复"静态资产；离线资产 |
| --resources-dir | CLI/env | 始终 | 工具/迷你参考数据 |
| --game-docs | CLI/env | 始终 | 假 game.log/DLC/profile |
| --log-level | CLI/env | 始终 | 失败诊断 |
| CODRIVER_NO_BROWSER / --headless | env/CLI | 始终 | CI 无浏览器弹窗 |
| CODRIVER_NO_PLUGIN | env/CLI | 始终 | launcher 测试跳过游戏 |
| 假插件 | Node WS 服务监听指定端口（P5） | — | 遥测回放、press 记录 |
| 静态资产路由覆盖 | --web-dir 指向不同构建 | — | BUG-1 负向对照（未修复资产） |
| 地图 fixture | --home + HOME/map symlink/copy | — | mini/real map |
| 时间/定时器 | 数据驱动（假插件按测试节奏发帧） | — | 避免 sleep 依赖 |

### 4.3 CODRIVER_PLUGIN_WS 详细契约（解决 TBD-P5-02）

- 变量名：CODRIVER_PLUGIN_WS；可选 CLI --plugin-ws（server 子命令）。
- 格式：ws://host:port/path；默认 ws://127.0.0.1:25555/ws；非法 URL/非 ws(s) scheme → 启动错误退出 1（测试配置错误应尽早失败）。
- 覆盖后的行为与默认完全一致：server 作为客户端连接、失败重试 2000ms、按 REQ-PLUG 发送 press、接收 telemetry state JSON。
- 仅影响 server→plugin 连接；dashboard /ws、HTTP 端口、设置/持久化不受影响。
- 安全门槛：非 loopback（127.0.0.1/::1/localhost）目标需 CODRIVER_TEST_MODE=1，否则拒绝并退出 1（避免用户环境被误配置到外部）。
- 不写入 settings/HOME；不改变 REQ-UIAPI/REQ-PLUG 文档中的默认端口（25555 仍是产品契约）。
- P5 使用：假插件绑定随机空闲端口 → 每个 server 用例可使用不同端口（若 CODRIVER_TEST_MODE/--port 0 同时可用，L2 用例可并行化，降低 P5 串行成本）；未启用时 P5 仍按 25555 串行（P5 计划 §3.5 已兜底）。
- 真实游戏插件端口不变：C++/Go 插件仍监听 25555（REQ-PLUG），因此该覆盖只服务测试，不改变产品默认。

### 4.4 不可注入项（保持测试真实性）

- 不提供"跳过地图/跳过路由/伪造 state"的产品开关；P5 通过 HOME/map fixture 与假插件实现。
- 不提供 HTTP/WS mock 模式；P5 用真实 server + fixture。
- 不改变 settings 默认值/文件 schema；不新增测试专用端点。

## 5. 与现有资产/行为的映射

### 5.1 P1 行为 → Go 实现映射

| P1 行为 | 权威需求 | Go 落点（建议包） | 风险/注意 |
|---|---|---|---|
| 首启 5 步流程 | REQ-LAUNCH-FLOW-001..007 | internal/launcher | 顺序/文案/状态 JSON 保持 |
| setup HTTP 端点 | REQ-LAUNCH-SETUP-001..、PAGE、ADR-003 | internal/launcher/setup | 非法 JSON→400（修复）；1800ms 交接 |
| HOME/日志/文件布局 | REQ-LAUNCH-HOME/§11.1/11.2 | internal/platform/paths, internal/logging | ADR-002 冻结路径/schema |
| 游戏查找/校验 | REQ-LAUNCH-GAME | internal/platform/game | Steam 查找/注册表/已知路径 |
| 插件安装/签名/controls | REQ-LAUNCH-PLUGIN、REQ-PLAT | internal/platform/plugin | macOS xattr/codesign；Windows UAC 提权安全（避免字符串拼接注入） |
| 地图构建/断点续建 | REQ-LAUNCH-MAP | internal/launcher/mapbuild + tools | progress/stamp schema 不变；校验产物（CLEANUP-003/005） |
| 语音下载/Piper | REQ-LAUNCH-VOICE、REQ-PLAT-TTS | internal/launcher/voice, internal/platform/tts | 下载 URL/文件名/失败 warn 保持 |
| server 子进程/就绪 | REQ-LAUNCH-SERVER-001..005 | internal/launcher/serverproc | stdout 转发、ready 正则、退出码传播 |
| 已运行探测/单实例 | REQ-LAUNCH-FLOW-005、Q-LAUNCH-06/07 | internal/launcher/instance | 有意差异：形状校验+锁 |
| server 全部 HTTP/WS | REQ-UIAPI/REQ-TEL/REQ-MAP | internal/server/* | 线上契约逐字节；embed/外置资产 |
| parser CLI/解析 | REQ-PARSER | internal/tools/parser, internal/libs/* | CLI/输出/退出码一致；进度 % |
| generator 12 子命令 | REQ-GEN | internal/tools/generator, internal/libs/* | CLI/输出/退出码；focus 退出码 2 |
| 遥测/协议 | REQ-TEL/REQ-PLUG/REQ-UIAPI | internal/protocol, internal/server/plugin | 插件 wire 子集；25555 默认 |
| 常量/格式化 | REQ-* + GLOSSARY | internal/libs/... | 与接口文档映射 |
| Web 静态资产 | REQ-WEB/REQ-UIAPI | go:embed assets/web | 不改文件内容（除 BUG-1/2 修复资产） |

### 5.2 setup 端点契约（Go launcher 必须逐项保持）

| 方法/路径 | 行为 | 状态码/body | 需求 |
|---|---|---|---|
| GET /setup/status | 返回 status JSON（version/steps/error/done/needGameDir；地图失败时 reportUrl） | 200 application/json; no-cache | REQ-LAUNCH-SETUP-001、§11.3 |
| POST /setup/game-dir | body {"dir": "..."}；isAtsDir 校验；val id → 写 launcher.json 并恢复流程 | 200 {"ok":true}；400 {"ok":false}；非法 JSON→400（ADR-003 修正） | REQ-LAUNCH-SETUP-002/003、BUG-LAUNCH-001 |
| POST /setup/retry | 触发地图失败重试（恢复等待） | 200 {} | REQ-LAUNCH-MAP |
| POST /setup/open-logs | 打开 logs 目录 | 200 {} | REQ-LAUNCH-ERR |
| GET /icon.svg | 返回 setup 图标 | 200 image/svg+xml | REQ-LAUNCH-PAGE |
| 其它 GET | setup.html | 200 text/html; no-cache | REQ-LAUNCH-PAGE |
| 交接后 | setup 监听关闭，/setup/* 不可用 | 连接失败/超时 | REQ-LAUNCH-SERVER-001 |

### 5.3 地图构建阶段与 tools 参数（launcher↔tools）

| 阶段 | tools 调用（Go） | 产物 | 日志 |
|---|---|---|---|
| parse | tools parser -i <gameDir> -o HOME/map/parser | JSON + icons + usa-version.txt | map-parse.log |
| graph | tools generator graph -m usa -i parser -o gen | gen/usa-graph.json（复制到 parser/usa-graph.json） | map-graph.log |
| map | tools generator map -m usa -i parser -o gen --type geojson | gen/ats.geojson → 重命名 usa-map.geojson | map-map.log |
| icons | tools generator spritesheet -m usa -i parser -o sprites | sprites/*.png/json | map-icons.log |

- progress.json 每阶段完成后写 {fingerprint, phases}（顺序）；stamp.json 完成后写 {fingerprint,builder}；fingerprint 算法保持 P1（文件名+size+mtime 的 sha256 前缀 16）。
- 进度百分比：解析 tools 输出中 NN% 行；Go tools 必须输出含百分比的行（否则页面进度条不更新）。

### 5.4 日志/路径映射

| P1 路径 | Go 保持 | 说明 |
|---|---|---|
| HOME/logs/launcher.log | 是 | 覆盖写，行首 HH:MM:SS；级别过滤可选 |
| HOME/logs/server.log | 是 | launcher 捕获 server 子进程 stdout+stderr 原样写 |
| HOME/logs/map-*.log | 是 | 按阶段命名 |
| HOME/launcher.json、plugin-paths.txt | 是 | schema/换行（CRLF/LF）保持 |
| HOME/map/*、HOME/voice/* | 是 | 产物布局/文件名保持 |
| ~/Library/Logs/ATS-Co-Driver.out.log（macOS Finder 启动） | 是 | launcher.sh 改为 exec 二进制并重定向输出；文件名/轮转（.old）保持 |
| 无日志目录 | 创建 | HOME 不可写时错误处理与 P1 对齐 |

### 5.5 与 P5 回归计划的接口（TBD-P5-01/02 关闭）

- P5 将使用本文件 §3.5 的启动/就绪/关闭契约；P4 交付时必须提供：二进制路径、版本/SHA、--help 输出、CODRIVER_TEST_MODE 行为、CODRIVER_PLUGIN_WS 行为、--port 0 输出格式。
- P5 TBD-P5-01 状态：**本设计给出契约；待 lead 批准 D1/D2/D5/D7/D8 后关闭**。
- P5 TBD-P5-02 状态：**本设计给出 CODRIVER_PLUGIN_WS 契约；需 lead 批准 D5/D10 与 REQ-LAUNCH 增补**。

## 6. Go 包布局建议（P4 clean-room 仓库）

    golang/                                  # 合并回主仓库后的位置（P3/P4 在独立仓库开发）
      go.mod
      cmd/ats-co-driver/main.go             # main：版本、子命令分派、panic recover
      internal/cli/                         # flag 解析/子命令注册/退出码
        root.go launcher.go server.go tools.go
      internal/version/version.go           # 单一版本源（-ldflags 注入）
      internal/logging/                     # log-level、文件/stdout、HH:MM:SS
      internal/assets/                      # go:embed web/、maplibre/、resources/
        embed.go (embed.FS + fs.Sub)
      internal/platform/                    # 路径/游戏/插件/浏览器/TTS/进程/信号
        paths.go game.go plugin.go browser.go tts.go process_windows.go process_unix.go
      internal/launcher/                    # 首启流程
        flow.go setup.go steps.go mapbuild.go voice.go instance.go serverproc.go
      internal/server/                      # HTTP/WS/瓦片/导航/建议/ETA/遥测
        http.go ws.go static.go tiles.go routing.go telemetry.go suggest.go eta.go
        plugin.go settings.go favourites.go
      internal/protocol/                    # REQ-UIAPI/REQ-PLUG wire 类型与编解码
      internal/tools/parser/                # REQ-PARSER（含 scs/def/sector/icons）
      internal/tools/generator/             # REQ-GEN（12 子命令 + geo-json/graph/roundabouts/spritesheet）
      internal/libs/                        # 与 interfaces/*.ts 对应的纯库（map/nav/io/base）
      testdata/                             # 小型 fixture（不含用户游戏数据）
      build/                                # Go build 脚本/签名/安装器（P4 打包任务）
      docs/                                 # 从主仓库同步的 requirements/contracts（禁止 src）

- 依赖方向：cmd → cli → internal/{launcher,server,tools} → internal/{protocol,libs,platform,assets}；internal/tools 不得 import internal/server（避免循环/体积耦合）；平台差异用 build tags/文件后缀。
- 与 P2 接口映射：internal/server 对应 05-interfaces 的 web/protocol/server；internal/tools 对应 parser/generator；internal/libs 对应 libs/map/nav。
- 测试：P3 在 Go 侧写单元/集成测试；P5 在 p5-ui（主仓库）通过 §3.5 契约黑盒测试，不依赖 Go 包内部。

## 7. 决策清单、风险与 P4 实现注意事项

### 7.1 需 lead 批准/ADR 记录的决策

| ID | 决策 | 推荐 | 需要动作 |
|---|---|---|---|
| D1 | 单二进制 + 子命令 | 采纳 | ADR 记录形态变更（内部实现层；线上契约不变） |
| D2 | 无参数 = launcher | 采纳 | 安装器/启动脚本目标更新 |
| D3 | embed web/maplibre/resources | 采纳 | 资产 hash/许可证随二进制发布；P4 构建步骤 |
| D4 | Piper/插件外置 | 采纳 | 打包/签名/安装器更新 |
| D5 | 新增开发/测试 CLI 标志与环境变量 | 采纳（默认行为不变） | 修订 REQ-LAUNCH-CLI-001/002；ADR-013（测试可注入性） |
| D6 | 就绪 = /api/meta + ready 行 | 采纳 | P5 计划引用；REQ-LAUNCH-SERVER-003 不变 |
| D7 | 优雅退出/子进程监督 | 采纳 | 有意差异登记（REQ-BUG/ADR） |
| D8 | 单实例锁 + 探测增强 | 采纳 | 有意差异/修复登记（CLEANUP-LAUNCH-007/008） |
| D9 | generator 全 12 子命令 parity | 需决策：全量 vs 先产品子集 | 影响 P4 工作量；见 7.3 |
| D10 | 环境变量命名/新增 | 采纳 | 更新 REQ-LAUNCH §12/REQ-PLAT 环境表 |
| D11 | 退出码表 | 采纳 | 写入 REQ-LAUNCH-CLI-003/REQ-PARSER/GEN 测试 |
| D12 | 单一版本源 | 采纳 | 修复 CLEANUP-LAUNCH-011；安装器/Info.plist 由构建注入 |

### 7.2 风险

| 风险 | 影响 | 缓解 |
|---|---|---|
| 二进制体积（embed maplibre/resources） | 安装包增大/启动 IO | 实测：web 0.2MB + maplibre js/css（约 1.5MB）+ resources 8.4MB + Go ~15MB ≈ 25MB；可接受；Piper 不 embed |
| macOS 签名/公证/隔离 | 用户首次启动被拦 | 构建任务：codesign 二进制与 app、ad-hoc/开发者证书策略；文档保持 P1 提示 |
| Windows Defender/SmartScreen/firewall | 首次启动误报/局域网不可达 | 安装器更新防火墙规则到新 exe（localsubnet）；无 node.exe 特征可能降低误报 |
| 插件 ABI/形态（task-70） | launcher 安装路径/签名变化 | plugin/ 目录与安装流程保持不变；插件形态由 task-70 决定，CLI 不感知 |
| 端口 25555 固定/测试并行 | P5 串行成本 | CODRIVER_PLUGIN_WS + CODRIVER_TEST_MODE（§4.3） |
| 地图构建内存/速度 | 首启体验/CI | Go parser 内存模型与 Node 不同；P4 benchmark；进度 % 输出；无 --max-old-space-size 概念 |
| 信号/Job Object 平台差异 | 孤儿进程/端口占用 | P4 平台实现 + P5 生命周期用例验收 |
| 单实例/探测行为差异 | 与原实现不一致 | 登记有意差异 + P5 对照用例 |
| 1800ms 交接时序 | 慢机器页面未就绪 | 保持需求值；Go 启动更快，风险低；后续可改事件驱动（REQ 变更） |
| tools CLI parity（尤其 generator 12 命令） | 工作量/遗漏 | D9 决策；P4 任务按命令拆分；P3 测试覆盖 CLI/退出码 |
| 内嵌资产更新（web 修复） | BUG-1/2 修复资产需重新构建 | P4 构建流程从主仓 web 目录 embed；P5 用 --web-dir 对照 |
| 用户数据兼容 | 升级/回滚 | 路径/schema 不变；Go/P1 可互读 DATA；单实例锁为新增内部文件 |

### 7.3 D9 建议（generator 子命令范围）

- 事实：01-inventory 将 generator 入口列为产品 4 入口之一，其 bundle 静态包含 12 子命令 → 全部属"产品可达代码"；但 launcher 运行期仅调用 graph/map/spritesheet。
- 选项 A（推荐用于 P5 门禁完整性）：P4 实现 12 子命令 CLI 与行为；工作量最大，但满足 REQ-GEN 与 P5/P7 全量对照。
- 选项 B（若排期紧张）：P4 先实现产品链路 3 命令 + parser；其余 9 命令在 P4 结束前以显式 "not implemented (P4 phase 2)" 退出 1，并在 REQ/ADR 中登记例外，P6/P7 补齐；不得静默/输出错误结果。
- 建议 lead 在 P4 启动前选择；P5 计划将按所选范围调整 REQ-GEN 用例（未实现项登记 skip+owner，不能伪装通过）。

### 7.4 P4 实现注意事项（checklist）

1. 默认（无参/快捷方式）行为逐项对照 REQ-LAUNCH；任何有意差异先登记 ADR/REQ-BUG。
2. server 的 stdout 必须打印 ready: open；launcher 正则依赖；P5 以 /api/meta 为准。
3. tools 输出必须含 NN% 进度行；退出码/参数与 REQ-PARSER/REQ-GEN 一致；parser 产物路径/文件名不变。
4. HOME/data/map/voice/logs schema 不变；launcher.json/plugin-paths.txt 换行/JSON 格式一致。
5. server 严格按 REQ-UIAPI 端点/消息；不得因 embed 改变 URL/Content-Type/缓存头。
6. --web-dir/--maplibre-dir 覆盖必须可用于 P5 的未修复/修复资产对照。
7. CODRIVER_PLUGIN_WS 默认关闭（25555）；非 loopback 需 TEST_MODE；文档标注测试专用。
8. 优雅退出：server SIGTERM→0；launcher 传播子进程码；Windows Job Object 防孤儿。
9. 版本单一源：--version/setup status/安装器/Info.plist 一致。
10. 构建交付：二进制 + SHA-256 + 版本 + --help + 默认 env 行为说明，供 P5 接入。

### 7.5 与原实现的有意差异清单（需登记 ADR/P5 “有意差异”）

| # | 差异 | 原因 | 验证 |
|---|---|---|---|
| 1 | 新增开发/测试 CLI 标志与 CODRIVER_* 变量（默认无参行为不变） | P5/P3 可注入性 | P5 launcher/server 启动契约用例 |
| 2 | SIGINT/SIGTERM 优雅退出、Windows Job Object 子进程监督 | P1 无信号处理，孤儿/端口残留 | P5 生命周期用例（SIGTERM→0、端口释放、无孤儿） |
| 3 | 单实例锁 + /api/connect 响应形状校验 | 修复 CLEANUP-LAUNCH-007/008 | P5 双启动/端口占用用例 |
| 4 | setup game-dir 非法 JSON→400（ADR-003） | 修复 BUG-LAUNCH-001 | P1-WP6 已固化新语义；P5/P7 按修复后验收 |
| 5 | progress.json 校验/阶段产物检查 | 修复 CLEANUP-LAUNCH-003/005 | launcher 地图构建用例 |
| 6 | 单一版本源（构建注入） | 修复 CLEANUP-LAUNCH-011 | 版本显示/安装器/Info.plist 一致性 |
| 7 | 二进制/安装布局变化（无 node.exe；embed 资产） | Go 化必然 | 打包/安装器测试；线上契约不变 |
| 8 | Windows UAC 提权命令参数化（避免字符串拼接） | 修复 CLEANUP-LAUNCH-010 | 插件安装失败/UAC 用例（人工/集成） |
| 9 | tools 前缀变化（tools parser vs parser.mjs） | 单二进制形态 | CLI 参数/输出/退出码逐项 parity；调用前缀属打包行为 |


## 8. 引用与后续

- 权威需求：REQ-LAUNCH（CLI/进程/交接/HOME）、REQ-PARSER（CLI）、REQ-GEN（CLI/退出码）、REQ-UIAPI（HTTP/WS）、REQ-PLUG（插件端口/协议）、REQ-PLAT（路径/浏览器/TTS）、REQ-NFR（日志/可观测）。
- 接口：05-interfaces/platform.ts（路径/进程/TTS 能力）、launcher.ts（launch/HTTP/setup 行为）、web.ts/server 行为接口、plugin.ts（插件进程）。
- 下游：P5 UI 回归计划（§3.5/§9 引用本契约）；P4 实现任务拆分；P5/P7 回归报告需记录启动命令、二进制版本、SHA、env 与退出码证据。
- 待办：lead 批准 D1..D12；P4 启动前确认 D9；将本文件 §3.5/§4.3 同步进 P5 计划与 REQ-LAUNCH 增补（另立任务）。

---

生成记录：2026-12-03，P4-prep task-71；依据只读源码（launcher.ts/platform.ts/server.ts/build 脚本/installer）、REQ-LAUNCH/REQ-PARSER/REQ-GEN/REQ-PLAT/REQ-UIAPI、ADR-001/002/003/006/007/010、P5 UI 回归计划；本文件不含代码改动。
