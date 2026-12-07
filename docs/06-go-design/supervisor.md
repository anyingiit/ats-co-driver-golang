# P7 设计：headless supervisor 与单一开关启动链

| 项目 | 值 |
|---|---|
| 状态 | **P7 设计（ADR-037 已定稿；实现位于 `internal/supervisor`，与本文并行落地）** |
| 编写 | 2026-12-08，docs agent（P7 supervisor/发行文档 owner） |
| 目标 | 定义"一个产品二进制 + 一个开关"的进程模型：启动链状态机、探针定义、重启/退避、关闭序列、父子生命周期（lifeline/进程组/Job Object）、控制 API 契约、用户数据布局、二次启动、失败语义与测试策略 |
| 依据 | ADR-037（本文的决策源）；ADR-002（线上契约冻结）；ADR-013（单二进制/CLI/生命周期）；ADR-026（`internal/sys` 能力层）；REQ-LAUNCH §19（GO-001..GO-012）；REQ-PLUG（插件固定端口 25555 与 `/stats`）；REQ-UIAPI（`/api/meta`）；REQ-BUILD §0.6；`internal/supervisor/*.go`、`internal/launcher/*.go`、`internal/sys/*.go`、`cmd/plugin-sidecar`、`plugin-shim` |
| 读者 | P7 supervisor 实现者、launcher/server 维护者、发行打包 owner、测试与门禁 owner、后续接手者 |
| 范围 | supervisor 进程模型、启动链、探针、重启、关闭、控制 API、用户数据布局、二次启动、失败语义、测试 |
| 范围外 | 打包与发行（`docs/06-go-design/distribution.md`）、dashboard HTTP/WS 契约（REQ-UIAPI）、首次准备的游戏/地图/语音细节（REQ-LAUNCH）、插件 C++/sidecar ABI（REQ-PLUG）、`internal/sys` 平台原语实现（ADR-026 文档） |
| 写作用域 | 仅本文件 |

## 0. 摘要与冻结常量

**用户契约只有一句话：安装一次，启动一个东西；关掉它，一切结束。** 用户看不到 sidecar、看不到 server、看不到顺序、看不到端口和锁；能看到的只有浏览器里的 dashboard、一个可选的健康页，以及"关掉这个窗口就都停了"。

supervisor 是**唯一前台进程**，也是这条链唯一的写者/决策者：

- 一个产品二进制 `ats-co-driver`，**无参数启动就是单一开关**：`ats-co-driver`（或显式 `ats-co-driver supervise`，两者等价）进入 supervisor，安装后的 wrapper/快捷方式都指向它（brew wrapper、Windows 便携 README、Linux `install.sh`）。`internal/cli` 的解析契约不变（无参仍解析为 `launcher`），但 `launcher` 处理器在默认情况下**转交** supervisor；只有显式 `--legacy-launcher`（或 `CODRIVER_LEGACY_LAUNCHER=1`）才走 pre-supervisor 的交互式 launcher，`--headless`（或 `CODRIVER_HEADLESS=1`）继续走 P5 headless server harness——两者都是排障/回归逃生门，不是用户路径。`server`/`tools`/`version`/`help` 子命令保留（ADR-013 不变）。
- sidecar 与 server 是 supervisor 的子进程：**先 sidecar、后 server** 启动，关闭时严格逆序。Windows 下两者都不产生额外可见窗口，输出重定向/tee 到 supervisor 的控制台与既有日志。
- 失败处理全部自动化（探针 + 退避重启 + `failed` 后人工重试），关闭处理全部收敛到同一个 Shutdown；没有"某个子进程先退出所以应用退出"这种用户可见路径。

冻结常量（实现必须与下表一致；变更需新 ADR）：

| 项 | 值 | 说明 |
|---|---|---|
| 产品入口 | 单二进制 `ats-co-driver`；`supervise` = 单一开关入口（wrapper/快捷方式指向它） | 无参默认当前仍 = `launcher`（legacy）；`launcher`/`server`/`tools`/`version`/`help` 保留（ADR-013） |
| 子进程顺序 | sidecar → server | 关闭逆序 server → sidecar |
| dashboard 端口 | 8080（ADR-002 默认；`--port`/`CODRIVER_PORT`；被占用时回退空闲端口并在健康页报告实际值） | 线上契约（REQ-UIAPI）不变 |
| 控制 API 端口 | 8081（`--control-port` / `CODRIVER_CONTROL_PORT`；被占用时回退临时端口） | supervisor 自己的契约，独立于 dashboard |
| 插件端口 | 25555（REQ-PLUG 固定契约，**产品默认不可变、不回退**）。`--sidecar-port`/`CODRIVER_SIDECAR_PORT` 仅供测试/开发 | 游戏内 shim → sidecar；产品路径上占用即启动失败 |
| 跳步开关 | `--skip-prepare` / `CODRIVER_SKIP_PREPARE` 跳过首次检查（已准备过的 HOME、测试） | 开发/测试/排障；不改变默认行为 |
| 插件 WS | `ws://127.0.0.1:25555/ws` | server 以客户端身份连接（REQ-PLUG/REQ-TEL） |
| 探针周期 / 单次超时 | 1s / 800ms | 探针只分类健康，不杀进程 |
| 不健康阈值 | 连续 3 次失败 | 避免地图加载期抖动误判 |
| sidecar 就绪预算 | ≤5s，日志行 `plugin-sidecar listening` | `cmd/plugin-sidecar` 既有输出 |
| server 就绪预算 | ≤30s，日志行 `ready: open` + `GET /api/meta` 200 | REQ-LAUNCH-GO-006 就绪契约 |
| 重启退避 | 0.5s → 1s → 2s → 4s → 8s（封顶 8s） | 窗口 5 分钟内最多 5 次重启 |
| 关闭宽限 | 每个子进程 5s，其后进程组/Job Object 强杀 | ADR-013 的 5s 预算延续 |
| supervisor 退出码 | SIGINT/SIGTERM/控制页 Quit → 0；第二个信号 → 130（Unix）/1（Windows） | REQ-LAUNCH-GO-008 |

> 实现落点：`internal/supervisor`（状态机/控制 API/runner）、`internal/sys`（文件锁、进程组、Job Object、lifeline、端口/探针原语）、`cmd/ats-co-driver`（组合根与子命令接线）、`cmd/plugin-sidecar`（sidecar 子进程）。本文只定义行为契约；Go 符号名可随实现规范化（ADR-002 允许内部命名差异）。

## 1. 进程模型与不变量

```
用户双击 / 终端 / brew wrapper
        │
        ▼
┌─────────────────────────────────────────────────────────────────┐
│ ats-co-driver（supervisor，唯一前台进程）                          │
│  preflight → sidecar → 首次检查 → server → ready（探针+重启）      │
│       └──────────── 控制 API :8081（健康页/SSE/restart/retry）────┤
│                                                                 │
│  子进程 1：plugin-sidecar（隐藏；-ipc/-http 显式；25555/ws）        │
│  子进程 2：ats-co-driver server（隐藏；8080；连 ws://…:25555/ws）   │
└─────────────────────────────────────────────────────────────────┘
        │ 关闭（Ctrl+C / 关控制台窗口 / 退出终端 / SIGTERM / 控制页 Quit）
        ▼
  逆序 Shutdown：server → sidecar → 清理锁与 run 记录 → 退出码 0
```

不变量（任何实现都必须满足）：

1. **单实例**：同一 `<HOME>` 下最多一个 supervisor；第二个进程不 spawn 任何东西，只导航到已运行实例的控制页并退出 0。
2. **单一前台**：用户关掉的那个东西（控制台窗口/终端/信号）就是整条链的开关；不存在窗口关了而 sidecar 还在跑的"正常路径"。
3. **顺序唯一**：启动永远 sidecar 先于 server；关闭永远 server 先于 sidecar。不因重启、重试或控制 API 动作改变。
4. **端口主权**：sidecar 25555 是插件契约（REQ-PLUG），supervisor 绝不静默改；dashboard 8080 与控制 8081 可在被占用时回退，实际端口必须出现在 `run.json` 与健康文档中。
5. **绝不替用户杀游戏**：首次准备里如果游戏在跑，只提示"关闭游戏后重试"，不发送任何信号给游戏进程。
6. **可注入**：状态机只依赖注入的进程/探针/时钟/锁/准备/浏览器端口，默认测试不 spawn 真子进程、不开浏览器、不需要游戏。

## 2. 启动链状态机

启动链是 supervisor 内部的确定性序列。每一步失败要么进入 `failed`（人工可重试），要么按预算重启；没有"部分成功继续跑"的分支。

| # | 阶段 | 动作 | 就绪判据 | 失败处理 |
|---|---|---|---|---|
| 0 | **preflight** | 取 `<HOME>/run/supervisor.lock` 的 OS 独占文件锁（非阻塞）；成功后运行 janitor；预留 loopback 端口；写 `run.json` 会话记录 | 锁持有 + `run/` 可写 | 锁被持有 → 二次启动路径（§9）；其它错误 → `failed`，退出 1 |
| 1 | **sidecar** | 隐藏启动 `plugin-sidecar`，显式传 `-ipc <endpoint>` 与 `-http 127.0.0.1:<sidecarPort>`；输出 tee | 日志行 `plugin-sidecar listening` 且（探针）`GET /stats` 200 | 5s 内未就绪 → 停止该进程 → `failed`，退出 1 |
| 2 | **首次检查** | **仅当**插件或地图过期：找游戏目录（必要时控制页让用户选）→ 安装/更新插件（游戏在跑则提示关闭后重试，**不杀游戏**）→ 构建地图（可续建、显示进度）→ 准备语音 | 五步状态全部 `ok`/`warn`（`warn` 不阻断） | 任一步失败 → `failed` + 原因/重试按钮；人工重试不消耗崩溃预算 |
| 3 | **server** | 隐藏启动 `ats-co-driver server --port <dashboardPort> --plugin-ws ws://127.0.0.1:25555/ws`（及 `--game-docs` 等），输出 tee | 日志行 `ready: open` 且 `GET /api/meta` 200（≤30s） | 未就绪 → 停止该进程 → `failed`，退出 1 |
| 4 | **ready** | 打开控制页（`--no-browser` 时只打印 URL）；进入探针循环 | 状态 `serving`/`waiting-for-game` | 子进程退出 → `recovering` → 退避重启（§4） |
| 5 | **shutdown** | 逆序停止 server、sidecar（各 5s 宽限，其后进程组/Job 强杀）；关闭控制 API；删除 `run.json`；释放锁 | 两个子进程均退出 | 强杀兜底；退出码 0（正常信号） |

运行期对外状态（即 `GET /api/health.state` 与健康页状态芯片的取值）：

| state | 含义 | 进入条件 | 离开条件 |
|---|---|---|---|
| `starting` | 启动链进行中（preflight/sidecar/首次检查/server 就绪前） | 进程启动 | 到达 ready 或失败 |
| `serving` | 端到端健康：sidecar、server 探针均 OK，且遥测新鲜 | 探针成功且 ≤3s 内有新遥测帧 | 探针失败/子进程退出/关闭 |
| `waiting-for-game` | sidecar 与 server 都健康，但没有新鲜遥测——**游戏没开，不是错误** | 两端探针 OK 且超过 3s 无新遥测 | 收到遥测帧 → `serving` |
| `recovering` | 至少一个子进程正在重启（退避等待/重启中） | 子进程异常退出或控制页 Restart | 重启成功 → `serving`；预算耗尽 → `failed` |
| `degraded` | 子进程进程还在，但探针连续失败（阈值 3） | 探针连续失败 | 探针恢复 → `serving`/`waiting-for-game` |
| `failed` | 崩溃循环耗尽预算，或启动链/首次准备失败；**等待人工重试** | 5 分钟窗口内第 6 次重启，或首次准备失败 | `POST /api/retry` 成功 → `recovering` |
| `stopping` | 关闭窗口 | 收到关闭信号/控制页 Quit | `stopped` |
| `stopped` | 已停止（进程即将退出） | Shutdown 完成 | — |

> 探针失败**不会**直接杀子进程：地图加载/长时间 GC 会造成短暂 5xx/超时，阈值 3 次才标记 `degraded` 并在健康页给出 last error；真正的重启只由**进程退出**触发（或被控制 API 显式 restart）。这是对"别把慢当成死"的刻意设计。

## 3. 探针定义

| 探针 | 目标 | 周期/超时 | 健康判据 | 用途 |
|---|---|---|---|---|
| sidecar | `GET http://127.0.0.1:25555/stats` | 1s / 800ms | HTTP 200；解析出 telemetry `seq` 并与上次不同 → 刷新"遥测新鲜"时间 | 存活 + 是否在收游戏帧（区分 `serving`/`waiting-for-game`） |
| server | `GET http://127.0.0.1:8080/api/meta` | 1s / 800ms | HTTP 200 | dashboard 可用性（ADR-002 就绪契约，不新增 `/health`） |
| 就绪握手 | 子进程 stdout 行 | 启动时一次性 | sidecar：`plugin-sidecar listening`；server：`ready: open` | 启动链门禁（比端口探测更早、更明确） |

规则：

- 探针只读、无副作用；不向 dashboard 写入任何状态，不新增 server 端点（ADR-002/ADR-013 明确禁止 server 上的 `/health`）。
- 连续失败 ≥3 次才把 `lastError` 写进健康文档；1–2 次抖动只计数、不改状态、不打扰用户。
- `seq` 的语义由 `cmd/plugin-sidecar` 的 `/stats` 提供；sidecar 重启后 `seq` 归零，视为新鲜帧丢失（进入 `waiting-for-game` 直到重新收到遥测）。
- 遥测新鲜窗口 3s：游戏暂停/菜单不产生新帧时进入 `waiting-for-game`（不是失败）；恢复发帧后自动回 `serving`。

## 4. 重启与退避策略

触发源只有三个：子进程异常退出、控制页 `POST /api/restart/<role>`、`POST /api/retry`（离开 `failed`）。正常关闭（`stopping`）不触发任何重启。

| 重启序号（5 分钟滑动窗口内） | 退避延迟 | 说明 |
|---|---|---|
| 第 1 次 | 0.5s | 瞬时崩溃（例如端口刚释放）立刻恢复 |
| 第 2 次 | 1s | |
| 第 3 次 | 2s | |
| 第 4 次 | 4s | |
| 第 5 次 | 8s | 封顶 |
| 第 6 次（超过预算） | — | 不再自动重启：子进程状态 `failed`，supervisor 状态 `failed`，last error = `crash loop: gave up after 5 restarts`；**等待人工 Retry** |

约束：

1. **预算按角色计**：sidecar 与 server 各自维护 5 分钟滑动窗口内的 5 次重启额度（窗口外的旧记录滚出）；一个角色失败不消耗另一个角色的额度。
2. **顺序不变**：首次启动与 retry 时固定 sidecar → server；单角色自动重启只重启该角色（另一个角色的连接由自身重连机制恢复，见 §11）。
3. **重启后重新走就绪握手**：重启不是"假装还活着"，必须重新等到 `plugin-sidecar listening` / `ready: open` 才算回归；否则继续按崩溃计。
4. **人工 retry 清零窗口**：`POST /api/retry` 把失败角色的重启窗口清空、状态回到 `starting`，再按 sidecar→server 顺序启动；这是 `failed` 状态唯一的前进路径（除退出应用）。
5. **不重启的退出**：任何 child 在被 supervisor 主动 `Stop` 之后退出（`signaled`/`stopping`）不进入重启分支——用户关掉的东西不会再被偷偷拉起来。

## 5. 关闭序列（四层语义）

关闭是"用户关掉开关"的唯一路径，所有入口都汇入同一个 Shutdown：

| 层 | 名称 | 触发 | 行为 | 保证 |
|---|---|---|---|---|
| **L1** | 正常关闭 | Ctrl+C、关闭控制台窗口、退出终端、SIGTERM、控制页 `POST /api/shutdown`、`POST /api/retry` 外的 Quit | 状态 → `stopping`；逆序 Stop server（SIGTERM/console ctrl，5s 宽限）→ Stop sidecar（同）→ 关闭控制 API → 删除 `run.json` → 释放锁 → `stopped`；退出码 0 | 正常退出 100% 干净 |
| **L2** | 父死保护 | supervisor 被 `kill -9`/崩溃/被任务管理器结束 | 子进程持有 **stdin lifeline**：父进程死亡 → stdin EOF → 子进程自行优雅退出；Unix 另有**进程组**（`Setpgid` + `kill(-pid)`）把 shell 派生的孙进程一并带走；Linux 用 `Pdeathsig`；Windows 用 **Job Object** + `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` | 即使 supervisor 被强杀，子进程也不会成为孤儿常驻 |
| **L3** | 下次启动 janitor | 下次正常启动 preflight 取到锁之后 | 清理上次异常退出的残留：陈旧 `run.json`（记录的 pid 均已死）、`run/plugin.sock`（UDS 残留）、`voice/*.part` 临时下载、旧版 `launcher.lock`；**只删本产品拥有且能证明已死的记录，从不杀无法证明属于本产品的进程** | 最坏情况下一次启动自清理 |
| **L4** | 测试断言 | 每个生命周期测试结束 | 无遗留子进程 PID、无端口占用（可重新 bind）、锁可再次获取、`run.json` 不存在 | 清理语义不是"看起来对"，而是被断言 |

**诚实边界（必须写进用户文档，不许夸大）**：正常退出 100% 干净；异常退出有两道安全网（L2 父死保护 + L3 下次自清理）；最坏情况是"这次没清干净，下次启动自己清"。这不是数学保证——操作系统崩溃/断电的场景里，残留文件仍可能出现，但会被下次启动清掉。

## 6. 父子生命周期：lifeline / 进程组 / Job Object

| 机制 | 平台 | 实现要点 | 作用 |
|---|---|---|---|
| stdin lifeline | 全平台 | supervisor 为每个 child 建一根管道作为其 stdin，并在 env 里置 `CODRIVER_LIFELINE=1`；child 用 `sys.WatchLifeline` 监听 EOF → 优雅退出。父进程正常关闭时关闭写端，异常死亡时内核关闭写端 | 父进程无论怎么死，子进程都能观察到"父不在了"；opt-in 变量保证手工启动（stdin=终端/`/dev/null`）的 child 不受影响 |
| 进程组 | Unix（darwin/linux） | 子进程 `Setpgid`；信号/强杀用 `kill(-pid, sig)` | 带走 shell/包装脚本派生的孙进程，避免只杀一层 |
| `Pdeathsig` | Linux | 子进程启动时声明父死信号 | 父进程被杀时内核直接通知子进程 |
| Job Object | Windows | supervisor 创建带 `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` 的 Job，把所有子进程 assign 进去；句柄随进程关闭 | 父进程崩溃/被结束 → Job 关闭 → 子进程全部终止（含 sidecar/server 的子树） |
| 隐藏窗口 | Windows | 子进程用 `CREATE_NO_WINDOW`/隐藏窗口标志启动；输出由 supervisor 管道 tee | "一个开关"下用户只看到一个控制台窗口 |

约定：

- 每个 child 的退出只被 **supervisor 收割一次**（reaper 唯一）；Stop 只发信号 + 等待，不重复 `Wait`，避免双收导致的假死。
- 强杀顺序：先对进程组/Job 发终止信号，宽限期后对整个组强杀；强杀后仍要收割退出状态。
- 子进程的 stdout/stderr 合并后 tee 到 supervisor 的控制台，并沿用既有日志文件约定（§7）；重定向失败不得阻断启动链。
- lifeline 是**两端配合**的契约，两端均已实装：supervisor 侧为每个 child 建 stdin 管道并置 `CODRIVER_LIFELINE=1`；child 侧 `cmd/plugin-sidecar`（`watchLifeline`→取消 `signal.NotifyContext`）与 server 子命令（`watchParentLifeline`→取消运行 ctx，复用原有优雅 Shutdown）在 stdin EOF 时自行退出。实测：`kill -9` supervisor 后 sidecar 与 server 都在数秒内自行退出、端口与 unix socket 释放（L2 不是纸面承诺）。进程组 / Linux `Pdeathsig` / Windows Job Object 仍是第二道兜底。

## 7. 用户数据布局与日志

`<HOME>` 沿用 REQ-LAUNCH-HOME-001 / ADR-002 的平台解析（`CODRIVER_HOME` 优先；macOS `~/Library/Application Support/ATS Co-Driver`；Windows `%LOCALAPPDATA%/ATS Co-Driver`；Linux XDG data home），**新增** `run/` 子目录：

```
<HOME>/
  run/                         # supervisor 私有运行时状态（新增；用户不可见）
    supervisor.lock            #   OS 独占文件锁；进程死亡由内核释放，不会留下死锁
    run.json                   #   会话记录：schema/pid/controlPort/serverPort/sidecarPort/version/startedAt/children[]
    plugin.sock                #   sidecar IPC 的 Unix domain socket（Windows 用 loopback TCP，不落盘）
  launcher.json                # 既有：玩家手选的游戏目录（REQ-LAUNCH SETUP-003）
  plugin-paths.txt             # 既有：已安装插件副本清单（卸载器据此删除）
  map/                         # 既有：parser/gen/sprites 产物、progress.json、stamp.json
  data/                        # 既有：settings/favourites/job-windows 持久化
  voice/                       # 既有：Piper 语音模型；下载中的 *.part 由 janitor 清理
  logs/
    launcher.log               # 既有：launcher 日志（本轮覆盖写）
    server.log                 # 既有：server 子进程输出 tee
    map-parse.log / map-graph.log / map-map.log / map-icons.log   # 既有：地图工具日志
```

规则：

- `run/` 是**内部目录**，不属于 P1 用户可见契约（ADR-002 冻结的是 launcher.json/map/logs 等既有布局）；其中只有 `run.json` 会被二次启动与 janitor 读取。
- `run.json` 是诊断/导航记录，丢失或损坏都能从锁与端口重建；写入失败只记日志，不阻断启动。
- 日志：supervisor 自身诊断行写 stdout（沿用 launcher 的 `HH:MM:SS` 风格），控制台关闭即消失；两子进程输出 tee 到既有 `logs/server.log` 等文件。不新增用户必须管理的日志文件。
- janitor 只动上述清单内的东西；**不碰** `map/`、`data/`、`launcher.json`、`plugin-paths.txt`（用户数据与游戏内插件记录）。

## 8. 控制 API 契约（supervisor 自有端口）

控制 API 由 supervisor 提供，绑 **127.0.0.1**（不监听 0.0.0.0），端口默认 8081，可用 `--control-port` / `CODRIVER_CONTROL_PORT` 覆盖；端口被占用时回退到系统分配的临时端口，实际端口写入 `run.json` 并显示在健康页。**它不向 dashboard server 增加任何端点**——ADR-002/ADR-013 冻结的 server 契约保持一字不改（尤其没有 `/health`）。

| 方法 | 路径 | 成功 | 响应 | 错误 |
|---|---|---|---|---|
| GET | `/` | 200 `text/html` | 内嵌健康页（纯 JSON 渲染 + 四个动作按钮，无前端框架） | 其它路径 404 |
| GET | `/api/health` | 200 `application/json` | 健康快照（schema 见下） | 非 GET → 405 `{"ok":false,"error":"method-not-allowed"}` |
| GET | `/api/setup` | 200 `application/json` | 首次准备期间的五步状态（REQ-LAUNCH 状态模型）；不在准备期 → `{"steps":[]}` | 非 GET → 405 |
| GET | `/api/events` | 200 `text/event-stream` | 每次状态迁移推一条 `data: <健康快照 JSON>`；15s 心跳 `: keepalive`；客户端断开即结束 | — |
| POST | `/api/restart/<sidecar\|server>` | 202 `{"ok":true,"role":"<role>"}` | 立即进入该角色的重启流程（重启计数照常累计） | 未知角色 404 `{"ok":false,"error":"unknown-role"}`；该角色不在运行/不可重启 409 `{"ok":false,"error":"not-running"}`；非 POST 405 |
| POST | `/api/shutdown` | 202 `{"ok":true,"state":"stopping"}` | 等价于用户关闭（L1 正常关闭，退出码 0） | 非 POST 405 |
| POST | `/api/retry` | 202 `{"ok":true}` | 离开 `failed`：清空失败角色的重启窗口，按 sidecar→server 顺序重试 | 非 POST 405 |

健康快照（`GET /api/health`，schema 标记 `codriver/health/v1`）：

```json
{
  "schema": "codriver/health/v1",
  "version": "1.0.4",
  "state": "serving",
  "startedAt": "2026-12-08T02:40:00Z",
  "updatedAt": "2026-12-08T02:41:03Z",
  "pid": 41234,
  "controlPort": 8081,
  "serverPort": 8080,
  "sidecarPort": 25555,
  "serverReady": true,
  "waitingForGame": false,
  "notes": [],
  "children": [
    {"name": "sidecar", "state": "running", "pid": 41235, "uptimeMs": 63000, "restarts": 0},
    {"name": "server",  "state": "running", "pid": 41236, "uptimeMs": 61000, "restarts": 0, "lastError": ""}
  ]
}
```

字段语义：

- `state` 取值见 §2；`children[].state` 取 `starting`/`running`/`restarting`/`failed`/`stopped`。
- `children[].lastError` 只在非空时出现；`pid`/`uptimeMs` 仅在进程存在时有意义。
- `waitingForGame` 是提示位而不是错误：`true` 表示"两端都健康、只是游戏没开"。
- `notes[]` 是给用户的提醒（去重、只增），典型一条是 sidecar 重启导致插件状态丢失；健康页必须展示它，SSE 也会随快照推送。
- 失败原因（首次准备失败、崩溃循环，或 sidecar 重启导致插件状态丢失）通过健康页提示区、`notes[]` 与 `lastError` 呈现；健康页对用户只显示"人话"，不显示栈。
- 契约稳定性：该 API 是 **supervisor 自己的冻结契约**，与 dashboard 的 REQ-UIAPI 契约完全分离；字段只增不改语义，供健康页、脚本与后续 UI 复用。

## 9. 二次启动行为

| 情况 | 判定 | 行为 |
|---|---|---|
| 同一 `<HOME>` 已有 supervisor 在跑 | preflight 取锁失败（`ErrLocked`），锁由活进程持有 | **不 spawn、不绑端口**：读 `run.json` 的 `controlPort` → 打开 `http://127.0.0.1:<controlPort>/`（`--no-browser` 时只打印 URL）→ 打印 `Co-Driver is already running.` → 退出 0 |
| 锁被持有但 `run.json` 尚未写（另一实例还在 preflight/启动链早期） | 取锁失败 + 无 run 记录 | 只打印"已在运行"，退出 0；不等待、不重试、不抢锁 |
| 上次异常退出留下的 `supervisor.lock` 文件 | 文件存在但**没有活进程持锁** → 取锁成功 | 正常启动；janitor 清理陈旧记录（L3） |
| 用户想"重启应用" | — | 先退出旧实例（关闭窗口/控制页 Quit），再启动；**没有**"第二个进程杀掉第一个"的路径（避免误杀） |

单一开关的推论：第二个实例永远只是**导航器**，永远不会变成第二个后台服务、也不会覆盖第一个实例的运行状态。

## 10. 失败语义与诚实边界

| 场景 | 检测 | 状态 | 自动动作 | 用户可见/需做什么 |
|---|---|---|---|---|
| 子进程异常退出（非主动 Stop） | 退出通道 | `recovering` | 按 §4 退避重启（sidecar 与 server 各自预算） | 健康页看到 restarts 递增；无需操作 |
| 5 分钟窗口第 6 次崩溃 | 重启预算 | `failed` | 停止自动重启 | 健康页显示 failed + `POST /api/retry` 按钮；用户点 Retry 或退出 |
| 探针连续失败（进程仍在） | 3 次阈值 | `degraded` | 不杀进程，继续探针 | 健康页显示 last error；恢复后自动回 `serving` |
| 无遥测帧（sidecar/server 均健康） | `/stats` seq 不前进 | `waiting-for-game` | 无 | 正常态：先把游戏开起来即可 |
| **sidecar 重启**（插件进程内状态丢失） | sidecar 退出→重启成功 | `recovering` → `serving` | 重启 sidecar；server 的插件桥 2s 内自动重连 | **健康页必须明说**：插件侧配置/事件（cfg/events）随 sidecar 重启丢失，`/state` 的 cfg 为空、事件不再回放；重进游戏/重新存档可恢复 job/route 数据 |
| server 重启 | server 退出→重启成功 | `recovering` → `serving` | 重启 server | dashboard 页面连接断开，按既有轮询/重连恢复；未持久化的会话内状态（路线/建议视图）重建自插件遥测 |
| 首次检查：游戏正在运行、需要更新插件 | 插件复制/写入失败或检测到占用 | `failed`（该步骤） | **绝不杀游戏**；不写坏旧文件 | 提示"关闭游戏后点重试"；用户关游戏 → Retry |
| 首次检查：插件权限被拒（macOS App Management / Windows 权限） | 复制/签名失败 | `failed` | 停止重试 | 提示授权路径（系统设置 > 隐私与安全性 > App 管理 / 管理员复制），重试 |
| 首次检查：地图构建失败 | 工具退出码/产物校验 | `failed` | 停止重试；下次启动可续建 | 显示原因与重试按钮；不消耗崩溃预算 |
| 端口占用 | preflight/绑定 | — | dashboard 8080 回退空闲端口；控制 8081 回退临时端口并在 health/run 记录；sidecar 25555 占用 → `failed`（REQ-PLUG 固定端口） | 健康页显示实际端口；sidecar 端口冲突需用户先退出占用进程 |
| 上次异常退出的残留 | janitor | — | 清理锁残留/`run.json`/`plugin.sock`/`*.part` | 用户无感 |
| 正常关闭时子进程不响应 SIGTERM | 5s 宽限超时 | `stopping` | 进程组/Job 强杀 | 用户无感；退出码仍 0 |

**诚实边界（与 §5 同一条，也是发行文档对用户的口径）**：正常退出干净；异常退出有两道安全网；最坏情况下次启动自清理。不在 UI/README 里承诺"任何情况下绝不残留"。

## 11. 与 ADR-013 的差异及回写建议

ADR-013 批准的是"launcher 交接 server 子进程并传播其退出码"的模型；P7 的单一开关把生命周期上收一层。差异必须显式登记（不得静默改变用户可见行为）：

| # | ADR-013 / REQ-LAUNCH 旧契约 | P7 supervisor 契约 | 原因 |
|---|---|---|---|
| 1 | server 子进程退出 → launcher 记录并退出（退出码传播，REQ-LAUNCH-SERVER-005） | server 退出视为**崩溃** → 退避重启；只有用户关闭才结束进程（退出码 0） | 单一开关要求"我关才停"；后台 server 崩溃不应把用户踢出应用 |
| 2 | 无 supervisor 控制面；setup 页在交接后关闭 | supervisor 控制 API（独立端口 8081）+ 常驻健康页；server 契约不动、仍无 `/health` | 用户需要看到链状态并手动 retry；ADR-002 不被破坏 |
| 3 | 首次准备 = setup 页 + 1800ms 固定交接等待 | 首次准备是状态机中的一个阶段，就绪靠握手而非固定 sleep；准备期状态经控制 API `/api/setup` 可读 | 去掉固定等待，减少启动假死；单一窗口内完成 |
| 4 | 单实例 = `launcher.lock` + `/api/connect` 形状探测 | OS 文件锁 + `run.json`（控制端口）+ 控制 API 导航；`/api/connect` 仍是 server 的既有契约，但不再是二次启动判定依据 | 文件锁在进程死亡时内核自动释放，不会被 stale pid 误判 |
| 5 | 安装产物 = `.app` + zip + Inno | macOS Homebrew 标准二进制 / Windows console+portable / Linux tar.gz | 见 `distribution.md`；单一开关不需要 GUI bundle 或服务管理器 |

回写建议（**本文件不改需求文本**，由 lead/需求 owner 执行）：

- REQ-LAUNCH §19.3 有意差异清单增补上述 #1–#4（编号接在现有 10 条之后）；REQ-LAUNCH-SERVER-005 标注"单一开关入口（`supervise`）下 server 退出按崩溃重启；`server` 子命令直跑时仍传播退出码"。
- REQ-LAUNCH-GO-002 的子命令矩阵增补 `supervise`（已实现在 CLI 解析器与 help 文本中）；**当前无参默认仍为 `launcher`**，发行 wrapper（brew/Windows/Linux）必须显式调用 `supervise`；若后续把无参默认改为 supervisor，属用户可见变更，需在 ADR-037 影响项与 REQ-LAUNCH 中逐条登记。
- REQ-BUILD §0.6 已回写发行形态；REQ-PLAT 的 macOS App Management 文案复用既有插件安装文案。

## 12. 测试策略

原则：**状态机是纯 Go，所有外部世界都是注入端口**；测试要证明"这不只是看起来对"。

### 12.1 注入端口

| 端口 | 生产实现 | 测试替身 | 覆盖点 |
|---|---|---|---|
| Spawner / Child | 走 `internal/sys` 的进程启动 + stdin lifeline + Job/进程组 | 记录型 fake：记录 Start/Stop 顺序与参数，可编程 Ready/退出码/忽略 SIGTERM | 启动顺序、就绪超时、重启、关闭逆序、强杀兜底 |
| Prober | 真实 loopback HTTP（`internal/sys` 探针） | 返回状态码/错误/`/stats` seq 的函数 | 探针分类、阈值、`serving`/`degraded`/`waiting-for-game` |
| Locker / LockFunc | OS 独占文件锁（`internal/sys`） | 可编程返回 `ErrLocked` 的 fake | 二次启动、janitor、锁释放 |
| Now / Sleep | 真实时钟 | 假时钟/即时 sleep（同时记录延迟） | 0.5/1/2/4/8s 退避与 5 分钟窗口，测试不真实等待 |
| Stepper（首次准备） | launcher 的五步流程 | 返回成功/失败/取消的 fake，并可返回五步状态 JSON | 首次检查的进入条件与失败/重试语义 |
| Opener | 平台浏览器打开 | 记录 URL 的 fake | 控制页打开、`--no-browser` |
| ListenControl / PickPort | loopback listener/端口探测 | 内存 listener/固定端口 | 端口回退、控制 API 绑定 |

### 12.2 fake-child 二进制定型

用小型 helper 进程（在测试内构建，或复用测试二进制以 helper 模式启动）扮演子进程，行为至少在以下模式上定型：

| 模式 | 行为 | 用来验证 |
|---|---|---|
| `ready` | 打印约定就绪行后保持运行，收到 SIGTERM 优雅退出 | 正常启动链、关闭顺序 |
| `crash` | 启动即非零退出 / 就绪后随机退出 | 退避与预算、`failed` |
| `hang` | 永远不就绪 | sidecar 5s / server 30s 就绪超时 → 停止 + `failed` |
| `ignore-SIGTERM` | 忽略优雅终止信号 | 5s 宽限后进程组/Job 强杀 |
| `exit-on-stdin-EOF` | 读到 stdin EOF 即退出 | L2 lifeline（父进程"被杀"后子进程退出） |

断言口径：

- 顺序用**记录**断言（spawn 参数、Stop 调用序列），不依赖真实网络/时序。
- 关闭测试结束必须做 L4 断言：子进程 PID 均死、端口可重新 bind、锁可再次获取、`run.json` 不存在。
- Windows Job Object / Unix 进程组的分支沿用 `internal/sys` 的既有模式：平台无关判定逻辑 + 平台 helper 文件，使超时/强杀路径在所有宿主上可测；真平台行为由 CI 车道补证。

### 12.3 控制 API 与二次启动

- 用 `net/http/httptest` 直接打 handler：逐条覆盖 §8 表格的成功/405/404/409、健康快照字段、SSE 首帧与状态迁移推送。
- 二次启动：锁 fake 返回 `ErrLocked` + `run.json` 存在 → 断言 opener 收到控制页 URL、spawner 未被调用、退出码 0；`run.json` 缺失 → 只打印提示、同样不 spawn。
- 健康页只测"被正确提供"（200、`text/html`、包含控制 API 路径、无外部资源），**不做 DOM/像素/WebView 测试**。

### 12.4 门禁与成本

- 默认 `go test ./...` 只增加几秒：假时钟、无真实网络、无游戏、无浏览器；helper 进程只在进程集成用例中使用，且不依赖 `CODRIVER_*` 测试环境外的资产。
- 新包 `internal/supervisor` 与 `internal/**` 同样受 **100% statements 门禁**（ADR-022/ADR-025）；平台不可执行分支按既有豁免机制登记 `path/reason/ADR/executedIn`，不得用包级指标豁免。
- 无 GUI/WebView 测试、无像素测试：控制页是"只渲染 JSON 的哑终端"，权威在 Go 状态机。
- 进程集成用例在 PR 门禁中运行；30 分钟级 soak/反复 kill 的稳定性验证放 nightly（沿用现有 CI 车道约定）。

## 13. 待对齐项（实现落地时由 lead 裁决）

1. **入口命名**：`supervise` 已作为显式子命令实装（`internal/cli` 解析器 + help 文本）；**无参默认当前仍是 `launcher`**，本文按"发行 wrapper 显式调用 `supervise`"描述。是否把无参默认切到 supervisor、以及 `launcher` 子命令的去留（保留排障 vs 冻结），需 cmd 层裁决定稿后再回写 §0 第一条与 ADR-037 影响项。
2. **健康文档字段**：`schema/version/state/startedAt/updatedAt/pid/ports/serverReady/waitingForGame/notes[]/children[]` 为本文冻结集（`notes[]` 已实装，'plugin state was lost…' 是首条）；新增提示只能以**追加可选字段**的方式扩展，不得改已有字段语义。
3. **控制页语言**：页面内嵌文案当前为英文（`internal/supervisor/page.go`）；文档语言为中文不影响用户界面语言，是否本地化留待后续。
4. **日志落盘**：supervisor 自身诊断是否也写入 `logs/launcher.log`（当前按 stdout + 子进程 tee 描述）；若写入，需避免与 launcher.log 覆盖写语义冲突。
5. **退出码**：正常关闭 0、第二个信号 130/1 沿用 REQ-LAUNCH-GO-008；`failed` 后用户关闭仍按 0 处理（"用户主动关闭"不视为错误），是否改为非零需需求裁决。
6. ~~**lifeline 的 child 侧接线**~~（已完成）：`cmd/plugin-sidecar`（`lifeline_watch.go`）与 `ats-co-driver server`（`cmd/ats-co-driver/lifeline.go`）都在 `sys.LifelineEnabled` 为真时调用 `sys.WatchLifeline(os.Stdin)`，EOF 即取消运行上下文并优雅退出；两侧均有单元测试（注入 reader/watcher 接缝）与真实二进制的 `kill -9` 端到端验证。手工启动（无 `CODRIVER_LIFELINE`）行为不变。
