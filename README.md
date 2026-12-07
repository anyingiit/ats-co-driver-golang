# ATS Co-Driver（Go 实现）

American Truck Simulator 的副驾驶：浏览器仪表盘（实时地图、导航/ETA、加油与休息建议、语音提示、倒车后视），
由本机一个进程负责找游戏、装插件、建地图并跑起来。

**产品契约：安装一次，启动一个东西；关掉它，一切结束。**

> 唯一前台进程是 headless supervisor：它自己拉起插件 sidecar 与 dashboard server，自己处理崩溃重启与逆序关闭；
> 用户看不到子进程、顺序和端口。设计见 [supervisor.md](docs/06-go-design/supervisor.md)、
> [distribution.md](docs/06-go-design/distribution.md) 与 [ADR-037](docs/ADR.md)。

## 安装与运行

### macOS（Homebrew，自定义 tap）

```sh
brew tap anyingiit/codriver
brew install ats-co-driver
ats-co-driver          # 启动整条链；保持这个终端窗口打开
```

- 标准二进制 + 预编译 bottle，**不是** `.app`，也不承诺双击运行（Homebrew 是开发者工具）。
- 首次启动把游戏插件写进 ATS 的 `.app`；macOS 13+ 可能要求你在「系统设置 > 隐私与安全性 > 应用管理」
  里允许 Co-Driver，拒绝则插件步骤失败，授权后重试即可。
- 升级/卸载前**先退出应用**（`Ctrl+C`）：`brew upgrade`/`brew uninstall` 不会替你停掉运行中的进程；
  用户数据保留在 `~/Library/Application Support/ATS Co-Driver`。

### Windows（便携 zip，无需管理员）

1. 解压 `ATS-Co-Driver-<version>-win-x64.zip` 到任意目录，双击（或运行）`ats-co-driver.exe`。
2. **这个控制台窗口就是开关**，玩的时候保持打开；首次运行按提示选游戏目录。
3. 游戏装在 `Program Files` 时可能弹一次 UAC（复制插件用）。未签名，SmartScreen 提示时选「更多信息」→「仍要运行」。

### Linux（便携 tar.gz）

```sh
tar -xzf ats-co-driver-<version>-linux-<arch>.tar.gz
cd ats-co-driver-<version>-linux-<arch>
./install.sh          # 用户级安装：~/.local/opt + ~/.local/bin wrapper + 桌面项，无 root
ats-co-driver         # 启动整条链
```

也可以直接在解压目录运行 `bin/ats-co-driver`（数据写 XDG 目录）；没有系统安装器、没有 systemd 服务。
三平台都是「直接启动这个程序」= 单一开关；`supervise` 只是同一入口的显式写法。

## 启动后做什么

- 自动打开**控制页**（默认 `http://127.0.0.1:8081/`，被占用时控制台打印实际地址）：整条链状态、每个子进程的
  PID/运行时长/重启次数/最后错误，以及 **Restart（重启单个子进程）/ Retry（失败后重试）/ Quit（退出）**。
- dashboard 在 `http://127.0.0.1:8080/`，也在控制台 `ready: open ...` 行里给出。
- **首次启动慢**：第一次要从游戏文件构建地图（分钟级、可续建、有进度）；之后启动只需加载。

## 什么时候需要关游戏

- **顺序无关**：先开游戏还是先开 Co-Driver 都行（插件 shim 每 300ms、server 插件桥每 2s 自动重连）。
- **唯一例外**：首次安装或更新游戏插件必须关着游戏（游戏不热重载插件 dylib）。控制页会提示
  「关闭游戏后点 Retry」；**它不会替你杀游戏进程**。

## 停止

- macOS/Linux：终端里 `Ctrl+C`，或关闭终端窗口；Windows：关闭控制台窗口。也可以控制页点 **Quit**。
- 关闭顺序固定为 server → sidecar（各 5s 宽限，超时强杀），清理锁与运行记录，退出码 0。
- 正常退出是干净的；进程被强杀还有两道安全网（子进程 stdin lifeline/进程组/Job Object + 下次启动自清理）——
  但这是「最坏情况下次自清理」，不是数学保证。

## 明确不做（非目标）

不做 `.app`/cask 壳、不做 `brew services`、不做开机自启/登录项、不做托盘常驻、不做自更新；
不签名、不公证，也不承诺普通 macOS 用户双击可用。

## 开发

```sh
go test ./...                        # 默认测试不需要游戏、浏览器或特殊硬件
go run ./cmd/codriver-ci help        # 构建/门禁/打包统一入口
go run ./cmd/ats-co-driver server    # 只跑 dashboard（排障/harness）
```

行为依据见 [docs/04-requirements/](docs/04-requirements/)，Go 设计见 [docs/06-go-design/](docs/06-go-design/)，
架构决策见 [docs/ADR.md](docs/ADR.md)。
