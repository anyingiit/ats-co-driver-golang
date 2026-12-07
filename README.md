# ATS Co-Driver（Go 实现）

American Truck Simulator 的副驾驶：浏览器仪表盘（实时地图、导航/ETA、加油与休息建议、语音提示、倒车后视），
由本机一个进程负责找游戏、装插件、建地图并跑起来。

**产品契约：安装一次，启动一个东西；关掉它，一切结束。**

> 唯一前台进程是 headless supervisor：它自己拉起插件 sidecar 与 dashboard server，自己处理崩溃重启与逆序关闭；
> 用户看不到子进程、顺序和端口。设计见 [supervisor.md](docs/06-go-design/supervisor.md)、
> [distribution.md](docs/06-go-design/distribution.md) 与 [ADR-037](docs/ADR.md)。

- [安装（用户）](#安装用户)
- [本地开发环境](#本地开发环境)
- [构建](#构建)
- [启动与调试](#启动与调试)
- [测试与门禁](#测试与门禁)
- [打包与发布](#打包与发布)
- [项目结构](#项目结构)

---

## 安装（用户）

三种平台都是「下载/安装一次，之后只启动这一个程序」。**没有** `.app`、**没有**签名公证、
**没有** `brew services`/systemd/开机自启、**没有**托盘常驻。

### macOS（Homebrew，自定义 tap）

```sh
brew tap anyingiit/codriver
brew install ats-co-driver
ats-co-driver          # 启动整条链；保持这个终端窗口打开
```

- 标准 Homebrew 二进制（装进 `libexec`，`bin/ats-co-driver` 是指向它的 wrapper）。
- 首次启动会把游戏插件写进 ATS 的 `.app`；macOS 13+ 可能要求你在
  「系统设置 > 隐私与安全性 > 应用管理」里允许 Co-Driver，拒绝则插件步骤失败，授权后重试即可。
- 升级/卸载前**先退出应用**（`Ctrl+C`）：`brew upgrade`/`brew uninstall` 不会替你停掉运行中的进程。

### Windows（便携 zip，无需管理员）

1. 解压 `ATS-Co-Driver-<version>-win-x64.zip` 到任意目录，双击（或运行）`ats-co-driver.exe`。
2. **这个控制台窗口就是开关**，玩的时候保持打开；首次运行按提示选游戏目录。
3. 游戏装在 `Program Files` 时可能弹一次 UAC（复制插件用）。未签名，SmartScreen 提示时选「更多信息」→「仍要运行」。

### Linux（便携 tar.gz）

```sh
tar -xzf ats-co-driver-<version>-linux-amd64.tar.gz
cd ats-co-driver-<version>-linux-amd64
./install.sh          # 用户级安装：~/.local/opt + ~/.local/bin wrapper + 桌面项，无 root
ats-co-driver         # 启动整条链
```

也可以直接在解压目录运行 `bin/ats-co-driver`（数据写 XDG 目录）。没有系统安装器、没有 systemd 服务。

> 三平台都是「直接启动这个程序」= 单一开关；`supervise` 只是同一入口的显式写法。

### 启动后看到什么

- 自动打开**控制页**（默认 `http://127.0.0.1:8081/`，被占用时控制台打印实际地址）：整条链状态、每个子进程的
  PID/运行时长/重启次数/最后错误，以及 **Restart（重启单个子进程）/ Retry（失败后重试）/ Quit（退出）**。
- dashboard 在 `http://127.0.0.1:8080/`，也在控制台 `ready: open ...` 行里给出。
- **首次启动慢**：第一次要从游戏文件构建地图（分钟级、可续建、有进度）；之后启动只需加载。
- 用户数据默认在 macOS `~/Library/Application Support/ATS Co-Driver`、Linux `~/.local/share/ats-co-driver`；
  运行期内部状态（锁、socket、`run.json`）在 `--home` 指定的目录（默认 `~/.ats-co-driver`）下的 `run/`。

### 停止、以及什么时候需要关游戏

- 停止：终端里 `Ctrl+C` 或关闭终端/控制台窗口，也可以控制页点 **Quit**。
  关闭顺序固定 server → sidecar（各 5s 宽限，超时强杀），清理锁与运行记录，退出码 0。
- **顺序无关**：先开游戏还是先开 Co-Driver 都行（插件 shim 每 300ms、server 插件桥每 2s 自动重连）。
- **唯一例外**：首次安装或更新游戏插件必须关着游戏（游戏不热重载插件 dylib）。控制页会提示
  「关闭游戏后点 Retry」；**它不会替你杀游戏进程**。
- 异常情况的安全网：子进程 stdin lifeline/进程组/Job Object 保证父进程被杀时子进程自行退出，下次启动还有自清理；
  但这是「最坏情况下次自清理」，不是数学保证。

### 明确不做（非目标）

不做 `.app`/cask 壳、不做 `brew services`、不做开机自启/登录项、不做托盘常驻、不做自更新；
不签名、不公证，也不承诺普通 macOS 用户双击可用。

---

## 本地开发环境

### 需要什么

| 依赖 | 版本/说明 |
|---|---|
| **Go** | 见 [`go.mod`](go.mod)：`go 1.27` + `toolchain go1.27.4`。装了 Go 1.27+ 会自动使用声明的 toolchain |
| C 工具链（可选） | 只有构建/运行**游戏插件 shim** 才需要：macOS `xcrun clang++`；Linux `clang++`；Windows DLL 交叉编译用 `x86_64-w64-mingw32-g++`（Debian/Ubuntu: `g++-mingw-w64-x86-64`） |
| 游戏（可选） | 真实 ATS 只在实机验收时需要；默认测试不需要游戏、浏览器或特殊硬件 |

纯 Go 部分不依赖 cgo，`go build ./...` 开箱即用。

### 获取代码与首次构建

```sh
git clone https://github.com/anyingiit/ats-co-driver-golang.git
cd ats-co-driver-golang

go build ./...                 # 编译全部包（不产出文件）
go run ./cmd/codriver-ci verify   # = go build ./... + go vet ./... + go test ./...
```

所有构建/测试/打包/门禁逻辑都在 Go 里，统一入口是 `codriver-ci`：

```sh
go run ./cmd/codriver-ci help     # 列出全部子命令
```

`Makefile` 只做转发（因为大家习惯敲 `make`），等价于 `go run ./cmd/codriver-ci make <target>`。
**所有 `make` 命令都在仓库根目录执行**：

| 命令 | 作用 |
|---|---|
| `make` / `make help` | 列出全部 target |
| `make verify` | gofmt/vet/asset/ingress 检查 |
| `make build` | 产出本地二进制 + `build-manifest.json` 到 `bin/` |
| `make test` | `go test ./... -count=1` |
| `make smoke` | 冒烟：version/help/tools/server ready+/api/meta/SIGTERM |
| `make build-all` | host + linux/amd64 + darwin/arm64 + windows/amd64 |
| `make gate` | P6 门禁（报告模式） |
| `make clean` | 删除 `bin/` |

> ⚠️ 两个常见误用：
> 1. **不要在 `bin/` 目录里跑 `make`**——那里没有 `Makefile`，`make` 会往上找到别的规则并报
>    `No rule to make target`。任何 `make` 命令都从仓库根执行。
> 2. **命令行注释不要写在命令后面**。macOS 默认的 zsh **不开** `interactive_comments`，
>    `make clean # 删除 bin/` 会把 `#`、`删除`、`bin/` 当成三个 target 传进去，报
>    `No rule to make target '#'`。要么单独一行写注释，要么先 `setopt interactive_comments`。

---

## 构建

```sh
make build        # 或 go run ./cmd/codriver-ci make build
```

产物在 `bin/`，而且 **`bin/` 本身就是一个完整可运行的程序目录**（和 Homebrew 装出来的 `libexec` 同形）：

```
bin/
├── ats-co-driver                  主程序（单一开关）
├── plugin-sidecar                 插件 sidecar
├── plugin/
│   ├── ats_codriver.dylib         游戏插件 shim
│   └── ats-codriver-sidecar       兼容副本
├── build-manifest.json
├── ATS Co-Driver.app              macOS .app（历史产物形态）
└── ATS-Co-Driver-*.zip
```

所以构建完可以直接 `cd bin && ./ats-co-driver`。`make build` 会自动构建插件 shim 并镜像到
`bin/plugin/`；如果没构建 shim，构建日志会提示，且 supervisor 启动时会明确告诉你缺什么。

> ⚠️ supervisor 启动前会检查 `<程序目录>/plugin/` 下有没有游戏插件，找不到就直接报错退出
> （`plugin artifact ats_codriver.dylib not found`）而不是带病启动。这是有意的：装坏了要立刻说清楚。
> 想跳过这个检查做纯 UI/服务端开发，用 `--skip-prepare --no-plugin`（见[启动与调试](#启动与调试)）。

只改 Go 代码、只想拿二进制（不做插件检查）时也可以直接：

```sh
go build -o bin/ats-co-driver ./cmd/ats-co-driver
go build -o bin/plugin-sidecar ./cmd/plugin-sidecar
```

跨平台交叉构建（不需要对应平台的机器）：

```sh
GOOS=windows GOARCH=amd64 go build ./...
GOOS=linux   GOARCH=amd64 go build ./...
```

---

## 启动与调试

> **参数顺序很重要**：这个项目的 CLI 冻结契约是「flag 写在子命令**之前**」，
> `ats-co-driver --port 9000 server` 正确，`ats-co-driver server --port 9000` 会被忽略。

### 1. 完整链路（最接近真实使用）

```sh
cd bin && ./ats-co-driver --no-browser
```

默认端口：dashboard `8080`、控制页 `8081`、插件 sidecar `25555`。
浏览器会自动打开控制页；`--no-browser` 可在服务器/容器里跳过。

首次运行会走「找游戏目录 → 装插件 → 建地图 → 准备语音」，因此**需要真实游戏和图形环境**。
想在没有任何游戏数据的机器上验证启动链，用跳过开关：

```sh
./ats-co-driver --no-browser --skip-prepare --no-plugin \
                --home /tmp/codriver-dev --port 8090 --control-port 8091
curl -s http://127.0.0.1:8091/api/health    # codriver/health/v1 状态文档
```

常用参数（也可以写成对应的 `CODRIVER_*` 环境变量）：

| 参数 | 环境变量 | 说明 |
|---|---|---|
| `--home DIR` | `CODRIVER_HOME` | 内部状态目录（锁、socket、`run.json`），默认 `~/.ats-co-driver` |
| `--program-dir DIR` | `CODRIVER_PROGRAM_DIR` | 程序与 `plugin/` 所在目录，默认取可执行文件所在目录 |
| `--port N` | `CODRIVER_PORT` | dashboard 端口（默认 8080，被占用自动换空闲端口） |
| `--control-port N` | `CODRIVER_CONTROL_PORT` | 控制 API 端口（默认 8081，被占用回退临时端口） |
| `--sidecar-port N` | `CODRIVER_SIDECAR_PORT` | 插件 sidecar 的 HTTP/WS 端口（默认 25555） |
| `--game-docs DIR` | `CODRIVER_GAME_DOCS` | 游戏用户数据目录（logs/profiles） |
| `--no-browser` | `CODRIVER_NO_BROWSER` | 不打开浏览器 |
| `--no-plugin` | `CODRIVER_NO_PLUGIN` | 跳过插件步骤 |
| `--skip-prepare` | `CODRIVER_SKIP_PREPARE` | 跳过首次准备工作（假定已就绪） |

排障逃生门（不是用户路径）：

```sh
./ats-co-driver --legacy-launcher    # 旧的交互式 launcher（P5 对比/回归）
./ats-co-driver --headless           # 旧 headless harness
```

### 2. 只跑 dashboard server（最常用的开发模式）

改前端/HTTP/WebSocket 时不必拉起整条链：

```sh
go run ./cmd/ats-co-driver --port 9000 server
curl -s http://127.0.0.1:9000/api/meta
```

也可以直接建二进制后跑 `./bin/ats-co-driver --port 9000 server`。

### 3. 控制 API（排障）

```sh
curl -s http://127.0.0.1:8081/api/health                      # 健康/状态文档
curl -N  http://127.0.0.1:8081/api/events                     # SSE 状态迁移
curl -X POST http://127.0.0.1:8081/api/restart/sidecar        # 重启单个子进程
curl -X POST http://127.0.0.1:8081/api/shutdown               # 优雅退出整条链
```

### 4. 验证「关掉就都结束」

```sh
cd bin && ./ats-co-driver --no-browser --skip-prepare --no-plugin --home /tmp/dev &
kill -TERM %1                       # 或 Ctrl+C，或控制页点 Quit
pgrep -fl 'ats-co-driver|plugin-sidecar'   # 应无输出；端口也全部释放
```

父进程被 `kill -9` 时子进程会通过 stdin lifeline 自行退出（可自行验证，见
[supervisor.md](docs/06-go-design/supervisor.md) §关闭）。

---

## 测试与门禁

```sh
go test ./...                                    # 全量测试，不需要游戏/浏览器
go test ./internal/supervisor -count=1 -race     # 单个包 + 竞态
go test ./tests/app/launcher -run TestName -v    # 单个测试
```

任意包/子目录都可以按常规 Go 方式跑。覆盖率与门禁：

```sh
go run ./cmd/codriver-ci coverage-p6 --collect-host --strict   # 覆盖率（statements/functions 100%）
go run ./cmd/codriver-ci gate-p6 --strict                      # 聚合门禁 G1–G9
go run ./cmd/codriver-ci gate-p6 --strict --with-race          # 含竞态
go run ./cmd/codriver-ci gate-arch --strict                    # 架构 import 边界审计
```

当前基线：`internal/**` + `cmd/**` statements/functions **100%**，branch blocks ≥95%。

### 常见的坑

- **Go 缓存目录**：如果 `go build` 报缓存不可写/被沙箱拦截，设置 `export GOCACHE=/tmp/gocache-dsh` 再跑。
- `make smoke` / `gate-p6` 里的 soak 自检会调用 `ps` 读取 RSS；在限制 `ps` 的沙箱里会失败，
  这是环境限制而非代码问题。
- 默认测试**不会**启动真实子进程、真实浏览器或访问网络以外的 loopback。

---

## 打包与发布

```sh
go run ./cmd/codriver-ci release --version 1.0.4 --platform darwin   # macOS Homebrew payload tar.gz
go run ./cmd/codriver-ci release --version 1.0.4 --platform windows  # Windows 便携 zip
go run ./cmd/codriver-ci release --version 1.0.4 --platform linux    # Linux 同形 tar.gz
go run ./cmd/codriver-ci brew-formula --version 1.0.4 --sha256 <sha> --url <tarball-url>
```

`release` 不自己编译，需要先把对应平台的二进制放进 `bin/`：

- **macOS**：`make build`（本机）即可，`plugin-shim/out/libats_codriver_shim.dylib` 由 `make build` 一并产出。
- **Windows / Linux**：除了目标平台二进制，还需要**该平台的插件 shim**——`.dll` 必须在 Linux 上用 mingw 交叉编译
  （`go run ./cmd/codriver-ci shim-build-windows`），`.so` 必须在 Linux 上编译（`go run ./cmd/codriver-ci shim-build`）。
  没有 shim 时 `release` 会明确报错并提示用 `--shim` 或 `--allow-missing-shim`。
  在本机（macOS）上完整验证这三条路径，最省事的方式是让 CI 跑一次，或在一台 Linux 机器/容器里构建。

CI 里的 tag 发布见 [`.github/workflows/release.yml`](.github/workflows/release.yml)：
三平台矩阵构建 → 校验产物形状与 sha256 → 从真实 tarball 哈希渲染 Homebrew 公式 → 发布。
不需要证书或 secrets（不签名、不公证）。

---

## 项目结构

| 目录 | 内容 |
|---|---|
| `cmd/ats-co-driver/` | 单二进制入口：`launcher`(默认=single switch) / `supervise` / `server` / `tools` / `version` / `help` |
| `cmd/plugin-sidecar/` | 插件 sidecar 进程（:25555 `/state` `/stats` `/ws`） |
| `cmd/codriver-ci/`, `cmd/codriver-build/` | 构建/测试/门禁/打包统一入口 |
| `internal/supervisor/` | **启动链核心**：状态机、探针、重启、逆序关闭、控制 API |
| `internal/sys/` | 平台能力层：文件锁、lifeline、Job Object、进程组、Pdeathsig |
| `internal/launcher/` | 首次准备 5 步流程 + `PrepareSteps`（supervisor 用的 headless 适配） |
| `internal/app/server/`, `internal/server/*` | dashboard server 组合根与各业务域（遥测/导航/建议/语音/瓦片/持久化） |
| `internal/parser/`, `internal/generator/`, `internal/libs/*` | SII/BIN/PMG 解析、地图生成、几何/投影/R-tree 等基础设施 |
| `internal/platform/` | 路径、游戏发现、插件安装、进程、浏览器、TTS |
| `internal/build/`, `internal/ci/` | 打包（macOS/Windows portable/Linux tar.gz）、Homebrew 公式、发布、门禁实现 |
| `plugin-shim/` | C++ SCS SDK 插件 shim（每 300ms 重连 sidecar） |
| `tests/` | 唯一验收面：app/libs/navigation/parser/generator/plugin/web/build 等测试 |
| `docs/` | `ADR.md`（架构决策）、`04-requirements/`（需求）、`06-go-design/`（Go 设计） |

更细的包布局与依赖方向见 [`go/README.md`](go/README.md)，
行为依据见 [`docs/04-requirements/`](docs/04-requirements/)，架构决策见 [`docs/ADR.md`](docs/ADR.md)。
