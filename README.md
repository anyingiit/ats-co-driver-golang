# ATS Co-Driver（Go 实现）

ATS Co-Driver 是《American Truck Simulator》/《Euro Truck Simulator 2》的副驾驶应用：游戏内插件采集卡车遥测，
本机进程提供浏览器仪表盘（实时地图、导航与 ETA、加油/休息建议、语音提示、倒车后视），并负责找游戏、
安装插件、构建地图、启动 server 的完整首启流程。

本仓库是产品的 **Go 单二进制实现**：

- 产品二进制 `ats-co-driver`，子命令 `launcher` / `server` / `tools`；
- 不依赖 Node 运行时；Web、MapLibre 与地图参考数据通过 `go:embed` 内嵌；
- 目标平台：Windows x64、macOS（Apple Silicon）；Linux 为后续目标。

> 本文只讲**如何启动和开发**。产品行为以 `docs/04-requirements/` 的需求文档为准。

## 快速开始

```bash
go version        # 需要 go.mod 指定的 Go（当前 1.27 / toolchain go1.27.4）
make build        # 产物在 bin/：ats-co-driver + build-manifest.json
./bin/ats-co-driver   # 默认 launcher：打开 setup 页面，按提示完成首启
```

没有安装游戏也能开发调试：见 [2.3 无游戏数据的本地开发](#23-无游戏数据的本地开发mini-map-fixture)。

## 1. 环境要求

| 依赖 | 说明 |
|---|---|
| Go | 版本以 `go.mod` 为准（当前 `go 1.27`，`toolchain go1.27.4`） |
| make | 可选。根目录 `Makefile` 只把目标转发给 `go run ./cmd/codriver-ci make <target>` |
| C/C++ 工具链 | 可选。仅构建插件 shim（`shim-build`）、或 macOS 上以默认 cgo 构建（倒车后视的 ScreenCaptureKit 后端）时需要 |
| Node.js | **不需要**，构建与运行都不依赖 Node |

检查环境：`go version`。

## 2. 启动项目

### 2.1 构建

```bash
make build
```

产物在 `bin/`：

- `bin/ats-co-driver`：产品二进制（版本由构建注入，默认 `1.0.4-dev`）
- `bin/build-manifest.json`：构建清单
- macOS 上还会生成 `bin/ATS Co-Driver.app` 与 `bin/ATS-Co-Driver-<version>-macOS.zip`

`make build` 会先跑 `tests/build` 与资产/产物布局校验，再编译和打包。其他常用目标：

| 命令 | 作用 |
|---|---|
| `make build-all` | 交叉编译 host + linux/amd64 + darwin/arm64 + windows/amd64 |
| `make test` | `go test ./... -count=1` |
| `make verify` | `go build` + `go vet` + `go test`（本地验收） |
| `make smoke` | 构建后冒烟：version/help/tools/server ready+/api/meta/SIGTERM |
| `make gate` | 汇总 P6 门禁（报告模式） |
| `make clean` | 删除 `bin/` |
| `make help` | 列出 Makefile 目标 |

只想快速产出一个可执行文件（不做 macOS 打包）：

```bash
go build -o bin/ats-co-driver ./cmd/ats-co-driver
```

没有 `make` 时可用等价命令：`go run ./cmd/codriver-ci make build`。

### 2.2 运行

```bash
./bin/ats-co-driver          # 默认 launcher：首启流程，并监督 server 子进程
./bin/ats-co-driver server   # 只启动 dashboard HTTP/WS server
```

launcher 负责：找到游戏目录 → 安装游戏插件 → 构建地图 → 准备语音 → 启动 server 子进程并保持前台运行。
server 就绪后会在 stdout 打印一行（默认端口 8080）：

```
ready: open http://127.0.0.1:<port>/
```

浏览器打开该地址即可看到 dashboard。server 默认通过 `ws://127.0.0.1:25555/ws` 连接游戏插件接收遥测。

CLI 速查：

| 命令 | 作用 |
|---|---|
| `ats-co-driver` | launcher（默认子命令） |
| `ats-co-driver server` | dashboard HTTP/WS server |
| `ats-co-driver help` / `--help` | 用法 |
| `ats-co-driver version` / `--version` | 版本 |
| `ats-co-driver tools parser -i <game-dir> -o <out-dir>` | 地图解析（.scs → JSON） |
| `ats-co-driver tools generator <subcommand>` | 地图生成（12 个子命令，`--help` 查看） |

**注意：全局开关要写在子命令之前**，例如 `ats-co-driver --port 8081 server`；
写成 `ats-co-driver server --port 8081` 时开关不会被解析。主要开关都有等价的 `CODRIVER_*` 环境变量
（如 `CODRIVER_PORT`、`CODRIVER_HOME`），优先级：命令行 > 环境变量 > 默认值。

用户数据与日志默认在 `~/.ats-co-driver/`（`logs/`、`map/`、`data/` 等），可用 `--home` / `CODRIVER_HOME` 覆盖。

### 2.3 无游戏数据的本地开发（mini-map fixture）

仓库自带一张 sealed 合成小地图（`assets/golden/fixtures/mini-map`），没有安装游戏的机器也能起 server 调试 dashboard：

```bash
mkdir -p /tmp/codriver-dev/map
cp -R assets/golden/fixtures/mini-map/parser /tmp/codriver-dev/map/parser
cp -R assets/golden/fixtures/mini-map/gen /tmp/codriver-dev/map/gen

CODRIVER_TEST_MODE=1 ./bin/ats-co-driver \
  --port 0 --home /tmp/codriver-dev \
  --map-dir /tmp/codriver-dev/map/parser \
  --graph-dir /tmp/codriver-dev/map/gen \
  server
```

- 示例用 `/tmp`，Windows 下换成任意可写目录即可。
- `--port 0` 分配随机端口，需要 `CODRIVER_TEST_MODE=1`；去掉则固定 8080。
- 打开 stdout 里 ready 行的地址即可；`Ctrl+C` 优雅退出（退出码 0）。
- `--home` 也可用 `CODRIVER_HOME`，`--map-dir` / `--graph-dir` 对应 `CODRIVER_MAP_DIR` / `CODRIVER_GRAPH_DIR`。

开发时也可以直接用 Go 运行，免去先构建：

```bash
go run ./cmd/ats-co-driver --help
go run ./cmd/ats-co-driver version
CODRIVER_TEST_MODE=1 go run ./cmd/ats-co-driver --port 0 --home /tmp/codriver-dev \
  --map-dir /tmp/codriver-dev/map/parser --graph-dir /tmp/codriver-dev/map/gen server
```

## 3. 开发项目

### 3.1 日常命令

| 命令 | 作用 |
|---|---|
| `go build ./...` | 全量编译 |
| `go vet ./...` | 静态检查 |
| `go test ./... -count=1` | 全量测试（等同于 `make test`） |
| `make verify` | build + vet + test 一把跑（本地验收） |
| `go test ./internal/... ./cmd/... -count=1` | 只跑产品代码（不含 `tests/` 规格测试） |

仓库的构建、测试、门禁、打包逻辑都在 Go 里，统一入口是 `codriver-ci`：

```bash
go run ./cmd/codriver-ci help
```

常用门禁：

| 命令 | 作用 |
|---|---|
| `go run ./cmd/codriver-ci coverage-p6 --collect-host --strict` | 覆盖率门禁：`./internal/...` + `./cmd/ats-co-driver` 的 statements/functions 必须 100%，blocks ≥95%（豁免见 `tests/coverage-exemptions.json`；CI 在 Linux 上跑） |
| `go run ./cmd/codriver-ci gate-p6 --report-only` / `--strict` | 汇总 P6 门禁 G1–G9（report 模式不失败，`--strict` 才作为门禁失败） |
| `go run ./cmd/codriver-ci gate-arch` | 架构依赖方向审计（allowlist：`tests/scripts/arch-allowlist.txt`） |
| `go run ./scripts/verify_assets.go` | 校验内嵌资产与 sealed `assets/asset-manifest.json`（sha256） |

### 3.2 可选测试车道

默认测试不需要游戏、浏览器或特殊硬件；以下车道按需开启（CI 中也各自是独立 job）：

```bash
# 竞态检测
go test -race ./internal/launcher/... ./internal/plugin/... ./internal/server/... ./internal/sys/... -count=1

# 真实浏览器 E2E（需要先安装 Chromium/Firefox/geckodriver）
CODRIVER_E2E_BROWSERS=1 go test -tags e2ebrowser ./tests/web/webui -count=1 -v -run TestRealBrowsers -timeout 15m

# 长跑 soak（RSS/goroutine/fd 泄漏）
CODRIVER_SOAK=1 go test ./tests/soak -count=1 -v -timeout 45m

# 插件 shim / 测试宿主（需要 C/C++ 工具链；产物在 plugin-shim/out/）
go run ./cmd/codriver-ci shim-build
go run ./cmd/codriver-ci fakehost-build
go run ./cmd/codriver-ci p7-host-build

# 真实游戏数据（仅在本机合法安装 ATS 时；CI 只在自托管 runner 跑）
CODRIVER_ATS_DIR="$HOME/Library/Application Support/Steam/steamapps/common/American Truck Simulator" \
  go test ./tests/go/parser/... -run 'Real|DefReal' -count=1 -v
```

### 3.3 目录结构

| 路径 | 内容 |
|---|---|
| `cmd/ats-co-driver/` | 产品单二进制入口：`launcher` / `server` / `tools` 子命令分派 |
| `cmd/codriver-ci/` | 仓库构建与门禁工具（`go run ./cmd/codriver-ci help`） |
| `cmd/codriver-build/` | 打包工具（macOS .app、Windows 便携包、签名等） |
| `cmd/plugin-sidecar/` | 插件 sidecar（独立进程） |
| `internal/cli/`、`internal/launcher/`、`internal/platform/`、`internal/assets/`、`internal/capture/` | 命令行与首启流程、平台能力、内嵌资产、倒车后视 |
| `internal/server/` | dashboard：`dashboard`（HTTP/WS）、`telemetry`、`routing`、`suggest`、`voice`、`controls`、`persistence`、`tiles`、`camera` |
| `internal/parser/`、`internal/generator/`、`internal/mapdata/`、`internal/nav/` | 地图解析、地图生成、数据契约、导航 |
| `internal/plugin/`、`internal/protocol/` | 游戏插件（shim + sidecar + IPC）与线路协议 |
| `internal/build/`、`internal/ci/`、`internal/sys/`、`internal/libs/`、`internal/version/`、`internal/logging/` | 构建/门禁、系统端口、纯库、版本、日志 |
| `tests/` | 按域的验收测试（`app`、`web`、`navigation`、`go/parser`、`go/generator`、`plugin`、`integration`、`soak` 等） |
| `assets/` | sealed 静态资产（web、MapLibre、图标、generator 资源、golden fixtures）与 `asset-manifest.json` |
| `plugin-shim/` | SCS SDK ABI 的 C++ shim，构建输出到 `plugin-shim/out/` |
| `third_party/` | 经批准的第三方移植源码（cityhash/gdeflate，含 NOTICE） |
| `docs/` | 需求、接口、设计、ADR、证据（见第 4 节） |

### 3.4 开发约定

1. **测试是验收面**：`tests/` 里的用例来自需求/接口；修改行为时先改测试（或先补 REQ），不要删/弱化用例。
2. **覆盖率门禁**：`internal/**` + `cmd/ats-co-driver` 的 statements/functions 100%、blocks ≥95%；确属不可达的分支走
   `tests/coverage-exemptions.json` 登记（需 review）。
3. **依赖**：新增第三方库需先批准并登记到 `tests/scripts/deps-allowlist.txt`；`go.mod` / `go.sum` 的变更需 review。
4. **资产是封印的**：`assets/asset-manifest.json` 逐文件 sha256，不要手改 `assets/`；变更需从上游仓库重新生成（见
   `CLEANROOM.md`）。本地自检：`go run ./scripts/verify_assets.go`。
5. **代码约定**：gofmt；日志用 `internal/logging`（slog）；错误用 sentinel + `%w`；库代码不 `os.Exit` / `panic`
   （panic 只在 `cmd` 顶层 recover）。

### 3.5 CI 与贡献

- **PR 门禁**：`.github/workflows/contributor-ci.yml` 在 ubuntu/windows/macos 托管 runner 上跑
  `go build ./... && go vet ./... && go test ./... -count=1 -short`，Linux 额外跑覆盖率门禁；
  外部贡献者也可以在本机跑同一套命令并在 PR 里贴结果（见 `docs/ADR-036-self-hosted-ci-policy.md`）。
- **完整 CI**：`.github/workflows/ci.yml` 覆盖构建（ubuntu/windows）、分域测试、Windows shim 交叉构建、
  真实浏览器 E2E、race。
- **维护者车道**：`.github/workflows/host-baseline.yml`（完整测试/覆盖率；默认托管 macOS，可通过仓库变量切自托管 Mac）
  与 `realdata.yml`（真实游戏数据，仅自托管 macOS runner）；自托管 runner 只服务维护者自己的提交（ADR-036）。
- **CODEOWNERS**：`.github/CODEOWNERS` 保护 `.github/`、`tests/scripts/`、`plugin-shim/`、`tests/plugin/` 与覆盖率豁免文件。

## 4. 文档索引

| 路径 | 内容 |
|---|---|
| `docs/04-requirements/` | 需求条目（REQ-*）与追踪矩阵，唯一行为依据 |
| `docs/05-interfaces/` | 语言无关接口声明与接口映射 |
| `docs/06-go-design/` | Go 设计：CLI 生命周期、server、build system、parser/generator、数据编码等 |
| `docs/ADR.md`、`docs/ADR-036-self-hosted-ci-policy.md` | 架构决策记录 |
| `docs/evidence/` | golden 与行为证据 |
| `CLEANROOM.md` | clean-room 仓库规则、资产封印与校验方式 |
