# REQ-PLUG — SCS 游戏插件域需求（P2 草案）

| 项目 | 值 |
|---|---|
| 状态 | **草案（P2 提前调研；不改变 P1 优先级）**；**task-85 评审修订**：P1-019（端口测试例外）、P1-020（events 权威）、P1-021（ready 行边界）、P1-018（SDK 返回码/Go error 映射）已回写 |
| 编写 | 2026-12-03，plugin agent（P1-WP9 owner；WP9 覆盖率证据见 `docs/refactor/reports/wp-9-plugin.md`） |
| 依据 | 原实现只读源码 `src/plugin/codriver.cpp`（889 行）+ `src/plugin/test/harness.cpp`（1557 行）+ SCS SDK 1.17 头文件（`src/plugin/sdk/include`）+ `docs/macos-port/plugin-report.md`（真实游戏观测）+ `src/packages/apps/codriver/server.ts` / `platform.ts` / `launcher.ts`（消费方，只读）+ P1-WP9 测试 |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go 实现者、P6 跨平台实现者 |
| 约束 | P3/P4 只能依据本目录 + `05-interfaces/` + 测试，不得阅读原代码；本文件描述**外部可观察行为**，内部算法/格式规格单列 §5 并给出公式与样例 |
| 关联 | `04-requirements/README.md`（规范）、`03-known-defects.md`（REQ-BUG）、`TRACEABILITY-PLUG.md`（REQ↔测试↔源码矩阵）、`reports/wp-9-plugin.md`（覆盖率证据） |

**路径与术语缩写**（本文件其余部分使用）：

| 缩写 | 真实路径 / 含义 |
|---|---|
| PLUG | `src/plugin/codriver.cpp`（被需求化的产品文件，889 行） |
| HARN | `src/plugin/test/harness.cpp`（P1-WP9 测试 harness，1557 行） |
| COVR | `src/plugin/test/coverage.sh`（P1-WP9 覆盖率脚本） |
| SDK | `src/plugin/sdk/include/`（SCS SDK 1.17 头文件，只读第三方） |
| WP9 | `docs/refactor/reports/wp-9-plugin.md`（P1-WP9 报告） |
| MACREP | `docs/macos-port/plugin-report.md`（macOS 移植报告，含真实游戏实测） |
| SRV | `src/packages/apps/codriver/server.ts`（Co-Driver 服务端，插件唯一消费方） |
| PLAT | `src/packages/apps/codriver/platform.ts`（安装后处理/用户目录） |
| LAUN | `src/packages/apps/codriver/launcher.ts`（安装插件、controls 修补） |
| WEB | `src/packages/apps/codriver/web/{app.js,widgets.js}`（经 SRV 转发 press 的仪表盘） |
| BUILD | `build/build.mjs`、`build/build-macos.mjs`、`src/plugin/Makefile` |
| TEL | SCS Telemetry API（`SDK/scssdk_telemetry*.h`） |
| INP | SCS Input API（`SDK/scssdk_input*.h`） |

---

## 0. 范围

### 0.1 覆盖范围（本域）

1. **SDK 导出入口与生命周期**：4 个导出符号（`scs_telemetry_init/shutdown`、`scs_input_init/shutdown`）、版本协商、初始化顺序、shutdown/re-init 循环、进程卸载（POSIX destructor / Windows `DllMain`）、重复 init 幂等。
2. **遥测数据面**：43 个 telemetry channel 的注册（名称/类型/flags/顺序）、channel 回调语义（含 NULL/no_value）、4 个 telemetry event（paused/started/configuration/gameplay）、configuration 的通用 JSON 存储与渲染、gameplay 事件环形缓冲。
3. **状态快照 `/state`**：JSON schema、字段存在性、顺序、数值格式/精度、Content-Length、并发一致性。
4. **WebSocket `/ws`**：HTTP Upgrade 握手（SHA-1/base64 accept）、服务端→客户端推流格式与帧率（~60 Hz）、帧长度分级、客户端→服务端帧解析、`{"press":...}` 命令解析与副作用。
5. **输入设备（semantical device）**：设备注册字段、53 个 mix 名称/顺序/语义、`hold` 默认值与上限、按下/释放时序、input callback 协议（first_in_frame / first_after_activation）。
6. **HTTP 端点**：`GET /state`、`GET /ws`（Upgrade）、其它 GET 的静态文件服务（`<root>/web`）、MIME 表、403/404、请求解析规则。
7. **日志与用户数据根**：`<root>/logs/plugin.log` 的路径解析与行格式、完整日志行清单、日志打开/关闭时机、日志不可用时的降级。
8. **线程/锁/信号与资源生命周期**：线程模型、锁、原子量、信号安全（SIGPIPE）、端口 release、线程排空、客户端注册表。
9. **平台差异**：Windows `#ifdef _WIN32` 实现与 POSIX(macOS) 实现的**行为等价**清单；Linux 构建可行性与风险。
10. **构建/安装/卸载契约**：插件产物（.dll/.dylib）布局、架构/可见性/签名、launcher 的安装目录、幂等安装、macOS quarantine/codesign 后处理、`plugin-paths.txt` 记录与卸载。
11. **与 Co-Driver 服务端/仪表盘/controls 的契约边界**：SRV 如何连接与解析本插件（重连、字段使用）、WEB 的 press 如何经 SRV 转发、LAUN 的 `controls.sii` semantical 修补为何是输入生效前提。
12. **错误/降级/安全**：端口占用、bind/socket 失败、注册失败、线程 spawn 失败、超大帧、路径穿越、仅本机暴露等。

### 0.2 不在本域

- SRV 对外 HTTP API / WS 消息 / 设置持久化 → **REQ-UIAPI**；本域只定义“插件这一侧”的线上格式，SRV 的使用方式在 REQ-TEL 中追踪。
- SRV 的遥测语义处理（地图投影、导航、建议、语音等）→ **REQ-TEL / REQ-NAV / REQ-SUG**。
- launcher 的启动流程/步骤编排/游戏目录发现/权限提示文案的完整语义 → **REQ-LAUNCH / REQ-PLAT**；本域只定义其中的“插件产物与安装后处理”契约。
- WEB 的界面/交互/渲染 → **REQ-WEB**；本域只定义 press/hold 命令格式与其对游戏输入的效果。
- SCS SDK 本身（第三方）与游戏引擎行为 → 不在重构范围；本域只把 SDK 作为外部接口契约引用。
- 上游 Windows-only 分支的逐行实现细节 → 只要求**行为等价**（见 REQ-PLUG-062），逐行实现属 P4/P6 自由。

### 0.3 任务卡假设修正（重要）

任务卡写有“HTTP /input 协议（press/hold…）”。**原实现不存在 HTTP `/input` 端点**：插件的 press/hold 命令是**客户端→服务端的 WebSocket 文本帧**（`ws://127.0.0.1:25555/ws`，payload `{"press":"<mix>","hold":<ms>}`）。插件只暴露三个 HTTP 处理面：`GET /state`、`GET /ws`（Upgrade）、其余 GET → 静态文件。本文件按真实契约编写；命令格式与 53 mix 语义见 §2.5/§2.8 与 REQ-PLUG-034/041/042。

（Co-Driver 服务端与浏览器之间另有一套 `/ws` 与 HTTP API，见 REQ-UIAPI；浏览器也只通过 SRV 转发 press，不直接连插件。SRV 的连接代码见 `SRV:66,618-646`。）

### 0.4 全局约定

| 约定 | 说明 | 依据 |
|---|---|---|
| 监听地址 | 固定 127.0.0.1:25555（IPv4 环回，非通配地址）；**产品契约**。测试例外（ADR-013/P1-019）：CODRIVER_PLUGIN_WS 注入 server→插件 WS 目标（供 P5/P3 假插件/替代端口测试，须 CODRIVER_TEST_MODE=1），不改变插件自身监听地址 | PLUG:62,772；WP9；ADR-013；评审 P1-019 |
| 端口 | 固定常量 25555，**不可配置**（产品契约）；同机同时最多一个可用实例（第二个实例 bind 失败）。**测试例外**见上：CODRIVER_PLUGIN_WS 只改变 server 连接的插件目标，不改变插件端口；需要多实例并行测试时由测试基建串行/harness 隔离（不是产品契约） | PLUG:62,773-776；ADR-013；评审 P1-019 |
| 游戏坐标 | `truck.world.placement` 为世界坐标 (x,y,z)（米；y 向上），orientation 为 euler(heading/pitch/roll)，单位区间 <0,1) 表示角度 | SDK truck channels 注释 |
| 车辆速度 | `truck.speed` 单位 m/s，倒车为负；`truck.cruise_control` 单位 m/s（0=关闭） | SDK |
| 导航距离/时间/限速 | `truck.navigation.distance` m、`truck.navigation.time` s、`truck.navigation.speed.limit` m/s（游戏 advisor 用的值，跟随游戏设置） | SDK |
| 游戏时间 | `game.time` = 游戏内分钟（从第一个游戏日 00:00 起）；`rest.stop` = 距下次休息点的游戏分钟；`local.scale` = 1 真实秒对应的游戏秒数（地图时间缩放） | SDK common channels 注释 |
| JSON 数值精度 | 见 §2.4 逐类型表；插件按 C `printf` 格式输出，**有精度损失**（例如 `truck.odometer` 1234.5 → `1234`） | PLUG:330-348 |
| JSON 编码 | UTF-8 原样透传（≥0x20 字节不转义）；仅 `"`、`\` 与 <0x20 控制字符转义 | PLUG:267 |
| 时间基准 | 输入 hold、gameplay 事件 time 用 `now_ms()` = 单调毫秒时钟（POSIX `CLOCK_MONOTONIC`、Windows `GetTickCount64`，从系统启动起算，**不是**游戏时间） | PLUG:103-115,395 |
| 快照频率 | 服务端→客户端 WS 每帧一次 state，循环 body 后 `sleep(16ms)`；实测 ~60 Hz | PLUG:693-698；WP9 “5 frames in ~80 ms” |
| 日志频率 | 独立 snapshot 线程每 1000 ms 记录一行 `snap`（与是否有客户端无关） | PLUG:745-756 |
| 路径分隔符 | POSIX `/`；Windows `\`（见 REQ-PLUG-062） | PLUG:617-631 |
| 用户数据根 | POSIX：`$CODRIVER_HOME` > `$HOME/Library/Application Support/ATS Co-Driver` > `./Library/...`；Windows：`%LOCALAPPDATA%\ATS Co-Driver` | PLUG:803-824 |

---

### 0.5 P2 评审修订记录（task-85，2026-12-03）

| 评审项 | 裁定 | 本文件处理 |
|---|---|---|
| P1-019 插件端口测试例外 | 产品契约：监听 127.0.0.1:25555 固定不可配置。测试例外（ADR-013）：CODRIVER_PLUGIN_WS 注入的是 server 连接的插件 WS 目标（配合 CODRIVER_TEST_MODE=1 门槛），由 P5/P3 测试使用；插件产品端口不因此可配置，线上契约不变 | §1.1 监听/端口行、REQ-PLUG-008/090 已补例外说明 |
| P1-020 events 元素 schema | 权威=本文件 §2.3 + REQ-PLUG-026：{id:string, time:number(单调毫秒), attr?:object}；attr 为开放 JSON 对象（已观测字段示例见 §2.2 表）；UIAPI/TEL 只引用，不得另定 | §2.2 增权威声明+attr 字段表；§2.3 events 行标权威；REQ-PLUG-026 引用 |
| P1-021 ready 行契约 | 插件 game.log 的 [ATS Co-Driver] telemetry ready (port 25555, this PC only) 是插件侧诊断消息（CLEANUP-01 缺陷候选：server 启动失败仍输出），不是 server stdout ready 契约。server ready 行唯一权威=REQ-LAUNCH/ADR-013（ready: open <url> + /api/meta 200）；本文件不定义 server ready | §2.9.2 注、REQ-PLUG-002/007 已补边界 |
| P1-018 SDK 返回码/Go error 映射 | SDK 返回码（0/-1..-7）是 C ABI return code；P4 Go 实现返回 error（禁止 os.Exit/panic 跨 cgo 边界），插件入口把 error 映射回 SCS result；CLI/进程退出码权威表=ADR-013/REQ-BUILD（ADR-008 Q-LIBS-02 原则） | §2.11.1 增映射表；REQ-PLUG-007/008 引用 |
| P1-017 settings 双写 | settings schema/默认值权威=REQ-UIAPI §2.2；插件不读写 settings（插件只暴露原始 channel/cfg/state）；本文件不定义 settings | §0.2/§0.5 声明 |

## 1. 全局常量表

### 1.1 协议与网络常量

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| PORT | 25555 | PLUG:62 | 固定监听端口 |
| 监听地址 | `127.0.0.1`（`htonl(INADDR_LOOPBACK)`） | PLUG:772 | 仅本机 |
| listen backlog | 16 | PLUG:773 | `listen(g_listen, 16)` |
| POSIX listen SO_RCVTIMEO | 200 ms | PLUG:769-770 | 让 accept 线程能观察 `g_running=0` |
| SO_REUSEADDR | 1（两平台都设置） | PLUG:765-767 | 快速重启/快速 rebind |
| 已接受 socket 超时（POSIX） | SO_RCVTIMEO/SO_SNDTIMEO = 5 s | PLUG:136-142 | 防止半个连接卡死 worker |
| WS handshake GUID | `258EAFA5-E914-47DA-95CA-C5AB0DC85B11` | PLUG:686 | RFC 6455 accept 计算 |
| WS Key 最大长度 | 60 字节（k2 缓冲 128） | PLUG:685 | 超长截断 |
| WS 请求缓冲区 | 4096 字节（req） | PLUG:678 | 超长请求分片读到 4095 字节后按已有内容处理 |
| HTTP URL 上限 | 299 字符（sscanf `%299s`） | PLUG:681 | 超出截断 |
| 静态路径缓冲 | rel[260]，最多 250 字符 | PLUG:616-626 | 超出静默截断（见 CLEANUP-05） |
| WS 入站 payload 上限 | 4096 字节（超过 → 断开该客户端） | PLUG:657 | 见 REQ-PLUG-033 |
| WS 入站 64-bit 长度帧 | 直接断开（`len==127`） | PLUG:655 | 见 REQ-PLUG-033 |
| 推流间隔 | 16 ms（≈62.5 Hz 理论、实测 ~60 Hz） | PLUG:697 | 见 REQ-PLUG-031 |
| 客户端注册表 | 64（POSIX） | PLUG:527-528 | shutdown 时唤醒用；非连接数上限 |
| 线程排空等待 | 1500 ms | PLUG:792 | POSIX `wait_threads(1500)` |
| 快照周期 | 1000 ms（100 ms 切片） | PLUG:749 | 1 Hz 日志 |
| 进程内线程计数 | `g_thread_count`（含 server/snapshot/client） | PLUG:160-203 | 见 REQ-PLUG-009 |

### 1.2 输入设计常量

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| MIX_COUNT | 53 | PLUG:424-434 | 53 个 semantical mix（名称表见 §2.8） |
| DEFAULT_HOLD_MS | 120 | PLUG:440 | `hold` 缺省/为 0 时的按下时长 |
| MAX_HOLD_MS | 6000 | PLUG:441 | `hold` 上限（超长夹取） |
| mix 名称缓冲 | 32（最多 31 字符） | PLUG:665 | 入站命令解析截断 |
| hold 数组 | `g_hold_until[MIX_COUNT]`（原子 64 位单调到期时刻） | PLUG:437 | 每个 mix 独立 |
| 每帧扫描顺序 | mix 数组下标升序，每帧从 0 开始 | PLUG:459-471 | 见 REQ-PLUG-035 |
| 值类型 | 全部 bool | PLUG:862 | 设备输入只支持 bool |
| 设备 name | `ats_codriver` | PLUG:866 | 只允许 [a-z0-9_] |
| 设备 display_name | `ATS Co Driver`（有空格、无 `-`） | PLUG:865 | 游戏拒绝含 `-` 的 display_name |
| 设备类型 | semantical | PLUG:865 | 见 SDK input device 注释 |

### 1.3 遥测注册表（43 channels，顺序 = 注册顺序 = `/state.ch` 顺序）

> 依据：PLUG:275-319（`g_ch[]` 表）。所有注册均带 `SCS_U32_NIL` index 与 `SCS_TELEMETRY_CHANNEL_FLAG_no_value`（PLUG:841-842）。JSON 表示见 §2.4。

| # | id | SCS name | SCS 类型 | 单位/语义（SDK） | 缺省/边界 |
|---|---|---|---|---|---|
| 0 | game.time | `game.time` | u32 | 游戏内分钟（第一个游戏日 00:00 起） | 未提供时不出现在 `ch` |
| 1 | local.scale | `local.scale` | float | 1 真实秒 = local_scale 游戏秒（地图时间缩放） | 现实 1:1 地图不提供 |
| 2 | rest.stop | `rest.stop` | s32 | 距下次休息点的游戏分钟 | 疲劳模拟关闭时行为由游戏决定/可能不提供 |
| 3 | world.placement | `truck.world.placement` | dplacement | 世界位置 (x,y,z 米) + 朝向 (euler 0..1) | 车辆未生成时可能不提供 |
| 4 | speed | `truck.speed` | float | m/s，负值倒车 | — |
| 5 | rpm | `truck.engine.rpm` | float | 发动机 RPM | — |
| 6 | engine.gear | `truck.engine.gear` | s32 | 当前档位（>0 前进、0 空档、<0 倒档） | — |
| 7 | displayed.gear | `truck.displayed.gear` | s32 | 仪表显示档位 | — |
| 8 | cruise.control | `truck.cruise_control` | float | 定速巡航设定速度 m/s；0=关闭 | — |
| 9 | eff.throttle | `truck.effective.throttle` | float | 模拟使用的油门 0..1 | — |
| 10 | eff.brake | `truck.effective.brake` | float | 模拟使用的刹车 0..1（不含 retarder/驻车/发动机制动） | — |
| 11 | eff.steering | `truck.effective.steering` | float | 模拟使用的转向 -1..1（逆时针为正） | — |
| 12 | parking.brake | `truck.brake.parking` | bool | 驻车制动是否启用 | — |
| 13 | fuel.amount | `truck.fuel.amount` | float | 燃油量（升） | — |
| 14 | fuel.warning | `truck.fuel.warning` | bool | 低油量告警 | — |
| 15 | fuel.avg | `truck.fuel.consumption.average` | float | 平均油耗（升/km）；ATS 中近似静态 | — |
| 16 | fuel.range | `truck.fuel.range` | float | 估算续航（km） | — |
| 17 | oil.temp | `truck.oil.temperature` | float | 油温（°C） | — |
| 18 | water.temp | `truck.water.temperature` | float | 水温（°C） | — |
| 19 | battery.voltage | `truck.battery.voltage` | float | 电瓶电压（V） | — |
| 20 | electric.enabled | `truck.electric.enabled` | bool | 电路是否开启 | — |
| 21 | engine.enabled | `truck.engine.enabled` | bool | 发动机是否开启 | — |
| 22 | lblinker | `truck.lblinker` | bool | 左转向灯**开关使能**（非闪烁相位） | — |
| 23 | rblinker | `truck.rblinker` | bool | 右转向灯开关使能 | — |
| 24 | hazard.warning | `truck.hazard.warning` | bool | 双闪开关使能 | — |
| 25 | light.parking | `truck.light.parking` | bool | 驻车灯开启 | — |
| 26 | light.low | `truck.light.beam.low` | bool | 近光灯开启 | — |
| 27 | light.high | `truck.light.beam.high` | bool | 远光灯开启 | — |
| 28 | light.beacon | `truck.light.beacon` | bool | 警示灯（beacon）开启 | — |
| 29 | light.brake | `truck.light.brake` | bool | 刹车灯亮 | — |
| 30 | light.reverse | `truck.light.reverse` | bool | 倒车灯亮 | — |
| 31 | wipers | `truck.wipers` | bool | 雨刷是否运行 | — |
| 32 | backlight | `truck.dashboard.backlight` | float | 仪表背光强度 0..1 | — |
| 33 | wear.engine | `truck.wear.engine` | float | 发动机磨损 0..1 | — |
| 34 | wear.trans | `truck.wear.transmission` | float | 变速箱磨损 0..1 | — |
| 35 | wear.cabin | `truck.wear.cabin` | float | 驾驶室磨损 0..1 | — |
| 36 | wear.chassis | `truck.wear.chassis` | float | 底盘磨损 0..1 | — |
| 37 | wear.wheels | `truck.wear.wheels` | float | 车轮平均磨损 0..1 | — |
| 38 | odometer | `truck.odometer` | float | 里程表（km） | — |
| 39 | nav.distance | `truck.navigation.distance` | float | 游戏导航剩余距离（m） | — |
| 40 | nav.time | `truck.navigation.time` | float | 游戏导航 ETA（s） | — |
| 41 | nav.speed.limit | `truck.navigation.speed.limit` | float | 游戏导航限速（m/s，跟随游戏设置） | — |
| 42 | cargo.damage | `job.cargo.damage` | float | 货物总损伤 0..1（job 类 channel） | 无 job 时可能为 0/不提供 |

### 1.4 配置/事件常量

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| 已注册 event | paused, started, configuration, gameplay（4 个，顺序即注册顺序） | PLUG:837-840 | 见 §2.2 |
| configuration 存储槽 | 24 | PLUG:324,387 | 最多 24 个不同 id，超出丢弃（仍记日志） |
| configuration id 长度 | 63 字符（`char id[64]`） | PLUG:323,387 | 超长截断 |
| gameplay 环形缓冲 | 20 条 | PLUG:397 | 满 20 后清空再存（见 REQ-PLUG-026） |
| config 已知 id | `substances`、`controls`、`hshifter`、`truck`、`trailer`、`trailer.0..9`、`job`、`bus_job`、`car_job`（SDK 最多 10 挂车；`trailer` 为 `trailer.0` 兼容别名） | SDK common_configs.h | 插件**不枚举** id，任何 id 通用存储 |
| gameplay 已知 id | `job.cancelled/delivered`、`car_job.cancelled/delivered`、`bus_job.cancelled/completed`、`player.fined`、`player.tollgate.paid`、`player.use.ferry`、`player.use.train` | SDK gameplay events | 插件不枚举，任何 id 通用记录 |
| gameplay 属性 | 见 SDK（revenue/earned.xp/cargo.damage/vehicle.damage/distance.km/delivery.time/auto.park.used/auto.load.used/fine.offence/fine.amount/pay.amount/source.name/target.name/source.id/target.id 等） | SDK | 插件按类型通用序列化 |
| 初始 paused | `true` | PLUG:327 | SDK 在 init 时处于 paused（SDK 注释）|

### 1.5 日志/路径/平台常量

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| 日志文件 | `<root>/logs/plugin.log` | PLUG:820-823 | 打开模式 `"w"`（进程首次 init 截断） |
| 日志行格式（POSIX） | `%02d:%02d:%02d.%03ld <message>\n` | PLUG:219-224 | 本地时间（`CLOCK_REALTIME`+`localtime_r`） |
| 日志行格式（Windows） | `%02d:%02d:%02d.%03d <message>\n` | PLUG:216-218 | `GetLocalTime` |
| 日志刷新 | 每行 `fflush` | PLUG:224 | 崩溃也可读到已有行 |
| root 缓冲（POSIX） | 2048 | PLUG:153 | `ROOT_CAP` |
| root 缓冲（Windows） | `MAX_PATH`（260） | PLUG:92 | — |
| 日志打开失败 | 静默：之后 `log_line` 为 no-op | PLUG:214 | 见 REQ-PLUG-053 |
| 安装目录（Windows） | `<gameDir>\bin\win_x64\plugins\ats_codriver.dll` | PLAT:154-169 | 游戏加载路径 |
| 安装目录（macOS） | `<gameDir>/American Truck Simulator.app/Contents/MacOS/plugins/ats_codriver.dylib` | PLAT:154-169 | 游戏加载路径 |
| 插件清单 | `<userData>/plugin-paths.txt` | LAUN:215-226 | 每行一个已安装绝对路径；POSIX 换行 \n，Windows CRLF |

---

## 2. 数据契约（P3/P4 必须逐字节/逐字段实现）

### 2.1 导出符号与 ABI

- 动态库必须导出且只导出 4 个 C 符号（默认可见性）：`scs_telemetry_init`、`scs_telemetry_shutdown`、`scs_input_init`、`scs_input_shutdown`（PLUG:57-61,828-873；MACREP 的 `nm -gU` 实测）。
- 其余符号必须隐藏（构建用 `-fvisibility=hidden` + `EXPORT` 宏），避免污染游戏进程符号表（REQ-PLUG-070）。
- 函数签名（SDK）：
  - `scs_result_t scs_telemetry_init(scs_u32_t version, const scs_telemetry_init_params_t *params)`
  - `void scs_telemetry_shutdown(void)`
  - `scs_result_t scs_input_init(scs_u32_t version, const scs_input_init_params_t *params)`
  - `void scs_input_shutdown(void)`
- 版本常量：telemetry `SCS_TELEMETRY_VERSION_1_00=0x00010000`、`1_01=0x00010001`；input `1_00`。返回值 `SCS_RESULT_ok=0`、`SCS_RESULT_unsupported=-1`、`SCS_RESULT_generic_error=-7` 等（SDK scssdk.h）。
- **版本协商**：telemetry 接受 1.00/1.01，其它返回 `-1`；input 只接受 1.00，其它返回 `-1`（PLUG:830,858）。
- Windows 由 `DllMain` 处理 `DLL_PROCESS_DETACH` 日志收尾；POSIX 由 `__attribute__((destructor))`（PLUG:875-889）。

### 2.2 SCS 回调注册契约

初始化时（成功路径）**按固定顺序**执行（PLUG:837-845）：

1. `register_for_event(paused, on_event, NULL)`
2. `register_for_event(started, on_event, NULL)`
3. `register_for_event(configuration, on_event, NULL)`
4. `register_for_event(gameplay, on_event, NULL)`
5. 对 43 个 channel 依次 `register_for_channel(name, SCS_U32_NIL, type, SCS_TELEMETRY_CHANNEL_FLAG_no_value, on_channel, &g_ch[i])`
6. `start_server()`
- 通过 game.log 写 [ATS Co-Driver] telemetry ready (port 25555, this PC only)（插件侧诊断；非 server ready 契约，见 §2.9.2/P1-021）

- 注册失败（channel）：记录 `channel <name> not available (<code>)` 日志后**继续**，init 仍返回 ok（PLUG:841-844）。
- event 注册返回值被忽略（不检查）。
- channel 回调契约（SDK）：value 指针非 NULL 表示当前值；NULL 仅在注册了 no_value flag 且值不可用时出现（SDK telemetry_channel.h）。插件把 NULL 解释为“该 channel 当前不可用” → 从 `ch` 移除（PLUG:365-372）。
- configuration/gameplay 事件由 SDK 在主线程回调；插件在回调内做 JSON 渲染 + 加锁写入状态（见 REQ-PLUG-024/029）。

**events 元素 schema 权威（P1-020）**：/state、/ws 的 events 元素以本文件 §2.3 + REQ-PLUG-026 为唯一权威，形状 {id:string, time:number, attr?:object}。time 是插件进程收到的单调毫秒（非 game.time、非 UTC；进程重启归零）；attr 是开放 JSON 对象（按 REQ-PLUG-025 渲染），不得假设固定字段。UIAPI/TEL/WEB 必须引用本权威，不得另定/裁剪字段。

已观测 attr 字段（样例，非闭集；来自 §2.3 真实游戏示例与 SDK 事件属性）：

| attr 键 | JSON 类型 | 含义/来源 |
|---|---|---|
| revenue | number | 事件收入（金额） |
| cargo.damage | number | 货损比例 0..1（渲染同 REQ-PLUG-022 数值规则） |
| distance.km | number | 事件里程（km） |
| auto.park.used | boolean | 是否使用自动泊车 |
| 其它 | 任意 JSON | 事件类型由 SDK 决定；插件不枚举 id、不校验 attr 键（REQ-PLUG-026） |

### 2.3 `/state` JSON schema

顶层对象（字段顺序固定，PLUG:405-420）：

```json
{"game":"<game_id> <major>.<minor>","paused":<bool>,"ch":{...},"cfg":{...},"events":[...]}
```

| 字段 | JSON 类型 | 存在性/顺序 | 构造规则 |
|---|---|---|---|
| `game` | string | 恒存在 | `"<game_id> <SCS_GET_MAJOR_VERSION(game_version)>.<SCS_GET_MINOR_VERSION(game_version)>"`（如 `"ats 1.8"`：game_id="ats"，SDK 游戏版本 1.08 → major 1 minor 8）；initial init 前为 `""`（PLUG:834） |
| `paused` | bool | 恒存在 | 初始 true；paused/started event 翻转（PLUG:378） |
| `ch` | object | 恒存在，可为 `{}` | 按 §1.3 表**固定顺序**只输出 has=true 的 channel；无该 channel 时整个键不出现 |
| `cfg` | object | 恒存在，可为 `{}` | 按 configuration **首次出现顺序**输出 `id: <attrs JSON>`；重复 id 覆盖值但保持原位置（PLUG:386-389,417） |
| events | array | 恒存在，可为 [] | 按到达顺序的 gameplay item，最多 20 条（PLUG:396-400）；**元素 schema 权威=§2.2/REQ-PLUG-026（id/time/attr）** |

示例（真实游戏暂停时观测，MACREP）：

```json
{"game":"ats 1.8","paused":true,"ch":{},"cfg":{"substances":{"id":"static"},"job":{},"bus_job":{},"car_job":{},"controls":{},"hshifter":{},"truck":{},"trailer":{},"trailer.0":{}},"events":[]}
```

示例（harness 喂值后、含 16 个 channel + truck/job config，实测 587 字节 body，WP9）：

```json
{"game":"ats 1.8","paused":false,"ch":{"game.time":987654,"rest.stop":1200,"truck.world.placement":{"pos":[1000.500,20.250,-300.750],"rot":[0.25000,0.01000,-0.02000]},"truck.speed":22.5,"truck.engine.rpm":1450.5,"truck.engine.gear":7,"truck.displayed.gear":7,"truck.fuel.amount":0.5,"truck.fuel.warning":false,"truck.brake.parking":true,"truck.electric.enabled":true,"truck.engine.enabled":true,"truck.light.beam.low":true,"truck.odometer":1234.5,"truck.navigation.distance":1234.5,"truck.navigation.time":3600,"truck.navigation.speed.limit":29.06,"job.cargo.damage":0.05},"cfg":{"truck":{"brand_id":"kenworth","brand":"Kenworth","name":"W900","fuel.capacity":800,"gears.forward":18,"gears.reverse":4},"job":{"cargo.accessory.id":"cargo_harness"}},"events":[{"id":"job.delivered","time":123456,"attr":{"revenue":12345,"cargo.damage":0.02,"distance.km":450.5,"auto.park.used":true}}]}
```

> 注意：上面 `ch` 值按 §2.4 的 printf 格式输出，**不是**原始浮点精度（22.5 无尾零；odometer 1234.5 实测可能输出 1234.5 或 1234 取决于 %.4g 的四舍五入，P3 必须按 §2.4 的格式规则断言，不得按“原值”断言）。

### 2.4 值 JSON 序列化表（`value_json()`，PLUG:330-348）

| SCS_VALUE_TYPE | JSON 表示 | 格式串 | 示例 |
|---|---|---|---|
| bool (1) | `true`/`false` | — | `truck.brake.parking`→`true` |
| s32 (2) | 整数 | `%d` | `7` |
| u32 (3) | 无符号整数 | `%u` | `987654` |
| u64 (4) | 无符号整数 | `%llu` | `1234567890123` |
| s64 (13) | 有符号整数 | `%lld` | `-9000000000` |
| float (5) | 数字 | `%.4g`（4 位有效数字） | 22.5→`22.5`；1450.5→`1450`；29.06→`29.06`；0.05→`0.05` |
| double (6) | 数字 | `%.6f` | `3.250000` |
| fvector (7) | `[x,y,z]` | 每项 `%.4g` | `[1.5,2.5,3.25]` |
| dvector (8) | `[x,y,z]` | 每项 `%.3f` | `[1.000,2.000,3.000]` |
| euler (9) | `[heading,pitch,roll]` | 每项 `%.5f` | `[0.50000,0.25000,-0.12500]` |
| fplacement (10) | `{"pos":[x,y,z],"rot":[h,p,r]}` | pos `%.3f`、rot `%.5f` | `{"pos":[1.000,2.000,3.000],"rot":[0.50000,0.25000,0.12500]}` |
| dplacement (11) | 同上 | 同上 | 见 `truck.world.placement` |
| string (12) | JSON 字符串 | 转义：`\"`、`\\`、`\u%04x`（小写十六进制），其余字节原样 | 值 = 字符序列 a、"、b、\、c、换行(0x0A)、d → `"a\"b\\c\u000ad"`（P3 用固定样本断言） |
| 其它/INVALID | `null` | — | 未知类型 → null |

- 属性名同样走 `addjs()`（转义规则同上）。
- **浮点精度损失是契约的一部分**：P3 测试必须按格式串计算期望值，不得断言原值。
- `NaN/Infinity`：C printf 会输出 `nan`/`inf`（非合法 JSON）；SDK 理论上不提供，P3 记录为边界（不改行为）。

### 2.5 WebSocket `/ws` 协议

#### 2.5.1 握手（客户端 → 插件）

HTTP 请求需含请求行与 `Sec-WebSocket-Key:` 头，最少：

```
GET /ws HTTP/1.1
Host: 127.0.0.1:25555
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Key: <base64 16 字节 nonce>
Sec-WebSocket-Version: 13
(空行)
```

插件**只做两件事**（PLUG:681-690）：
1. 从请求文本中找 `Sec-WebSocket-Key:`（大小写敏感、必须带冒号），跳过冒号后空格，取到 `\r` 或 60 字符为止；
2. `accept = base64(SHA1(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))`。

**不校验** `Upgrade`/`Connection`/`Sec-WebSocket-Version`/`Origin`，也不校验 URL 是否精确等于 `/ws`（前缀匹配，见 REQ-PLUG-039）。没有 `Sec-WebSocket-Key` 头的 `GET /ws` 会走静态文件服务（通常 404）。

成功响应（逐字节，`PLUG:689`）：

```
HTTP/1.1 101 Switching Protocols\r\n
Upgrade: websocket\r\n
Connection: Upgrade\r\n
Sec-WebSocket-Accept: <accept>\r\n
\r\n
```

RFC 6455 样例（HARN 固定值）：key `dGhlIHNhbXBsZSBub25jZQ==` → accept `s3pPLMBiTxaQ9kYGzzhZRbK+xOo=`。

响应发送失败 → 直接关闭 socket（不写 `ws client connected` 日志）。

#### 2.5.2 服务端 → 客户端帧

- 每个已连接客户端一个独立 worker 线程；循环：非阻塞 poll 入站帧 → `state_json()` → 发送一帧 → `sleep(16ms)`（PLUG:693-698）。
- 帧：FIN=1、opcode=1（text）、**不 mask**（服务器帧）。
- header：payload n<126 → 1 字节长度；126≤n<65536 → 126 + 2 字节大端；n≥65536 → 127 + 8 字节大端（PLUG:590-598）。
- payload = §2.3 的 `/state` JSON（与 HTTP /state 同一构造函数，逐字节应一致；实测大配置时 70 925 字节帧）。
- 无 ping/pong、无分片（FIN 恒 1）、无压缩扩展。
- 发送失败（对端 RST/关闭）→ 断线程，日志 `ws client disconnected`。
- 客户端连接成功日志 `ws client connected`；断开通日志。

#### 2.5.3 客户端 → 服务端帧解析（`ws_poll_incoming`，PLUG:642-673）

每次 poll（`select` 超时 0；无数据时 `select<=0` 直接返回“继续”）读取一个完整帧：

1. 读 2 字节 header：`op = h[0] & 0x0F`，`masked = h[1] & 0x80`，`len = h[1] & 0x7F`。
2. `len==126` → 再读 2 字节大端长度；`len==127` → **立即返回 false（断开连接）**。
3. 若 masked → 读 4 字节 mask（未 masked 则 mask 全 0，按 0 处理）。
4. `len > 4096` → 返回 false（断开连接）。
5. 读 `len` 字节 payload，按 mask 异或解密；末尾补 `\0`。
6. `op == 8`（close）→ 返回 false（断开）。
7. `op == 1`（text）→ 解析 press 命令（见 §2.5.4）；其它 opcode 忽略但连接保持。
8. 返回 true（继续推流）。

- 解析在阻塞 recv 上完成（socket 有 5 s 超时）；帧未读全且超时 → 断开。
- 客户端复用/分片/继续帧（op 0）不处理（忽略）。

#### 2.5.4 press/hold 命令解析（PLUG:662-670，queue_press PLUG:443-454）

payload 是 JSON 文本，但插件用**子串扫描**而非严格 JSON 解析：

1. `p = strstr(msg, "\"press\"")`；若找到则 `p = strchr(p+7, '"')`（第一个引号）。
2. 若 `p` 两阶段都成功：mix = 其后到下一个 `"` 或字符串结束的字符，最多 31 个；否则忽略整条消息（如 `{"press":123}`）。
3. hold：`h = strstr(msg, "\"hold\"")`，再 `strchr(h+6, ':')`；找到则 `hold = strtoul(h+1, NULL, 10)`（无符号十进制；无校验）。
4. `queue_press(mix, hold)`（见下）。

`queue_press(mix, hold)`：
- `hold == 0` → 120 ms；`hold > 6000` → 6000 ms（PLUG:445-446）。
- 在 53 个名称中**精确匹配**（区分大小写），命中 → `g_hold_until[i] = now_ms() + hold`（原子写），日志 `press <mix> (<ms> ms)`；未命中 → 日志 `press unknown mix '<mix>'`，无其它副作用（PLUG:447-453）。
- 同一 mix 连续按下会覆盖到期时刻（延长）。
- 不向客户端回任何响应/ACK。

### 2.6 HTTP 契约（精确字节）

| 请求 | 响应 | 依据 |
|---|---|---|
| `GET /state` | `HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: <n>\r\nConnection: close\r\n\r\n` + body | PLUG:701-704 |
| `GET /ws` + `Sec-WebSocket-Key` | 101 Switching Protocols（§2.5.1） | PLUG:683-690 |
| 其它 URL（GET 语义） | 静态文件：200/403/404（§2.7/§2.8） | PLUG:614-640 |
| 路径含 `..`（任意位置子串） | `HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n` | PLUG:621,628 |
| 文件不存在/打不开 | `HTTP/1.1 404 Not Found\r\nContent-Length: 9\r\n\r\nnot found` | PLUG:633 |
| 静态文件命中 | `HTTP/1.1 200 OK\r\nContent-Type: <mime>\r\nContent-Length: <size>\r\nCache-Control: no-cache\r\nConnection: close\r\n\r\n` + 文件字节 | PLUG:635-639 |
| `/` 或含空路径 | 重写为 `/index.html`（Windows 上 `\index.html`） | PLUG:622,629 |

- 所有响应都 `Connection: close`：一次请求后服务端关闭连接（无 keep-alive）。
- 无 HEAD/POST/PUT 处理：请求行必须匹配 `GET %s`，否则 url 取默认 `/`，按静态 index 服务（REQ-PLUG-039）。
- 请求大小上限 4095 字节；必须有 `\r\n\r\n` 终止（或 EOF/缓冲满提前处理，见 REQ-PLUG-039）。
- `Content-Length` 是字节长度（UTF-8 / 二进制原样）。

### 2.7 MIME 表（`mime()`，PLUG:600-612）

扩展名比较**大小写不敏感**（`strcasecmp`），取路径中**最后一个** `.` 之后的后缀：

| 后缀 | Content-Type |
|---|---|
| `.html` | `text/html; charset=utf-8` |
| `.js` | `text/javascript; charset=utf-8` |
| `.css` | `text/css; charset=utf-8` |
| `.json` / `.webmanifest` | `application/json` |
| `.png` | `image/png` |
| `.svg` | `image/svg+xml` |
| `.jpg` | `image/jpeg` |
| 其它/无后缀 | `application/octet-stream` |

### 2.8 输入设备契约与 53 mix 语义

#### 2.8.1 设备注册（PLUG:856-871）

| 字段 | 值 | 约束 |
|---|---|---|
| name | `ats_codriver` | 只含 `[a-z0-9_]`（SDK 要求） |
| display_name | `ATS Co Driver` | 允许 `[A-Za-z0-9_. ]`；**不得含 `-`**（游戏会拒绝并禁用按钮，PLUG:864 注释） |
| type | `SCS_INPUT_DEVICE_TYPE_semantical`（2） | 无需玩家绑定 |
| input_count | 53 | ≤ SDK 上限 400 |
| inputs | 53 个 `{name=mix, display_name=mix, value_type=bool}` | 名称唯一、均为 bool |
| input_event_callback | `on_input` | 每帧由游戏主线程轮询直到 not_found |
| input_active_callback | NULL | 插件不实现 |

- `register_device` 返回非 ok → `scs_input_init` 返回 `SCS_RESULT_generic_error`（-7），日志 `input device register: <code>`（PLUG:868-870）。
- 设备在 `scs_input_shutdown` 时由 SDK 自动注销（SDK 注释），插件只写日志 `input shutdown`。

#### 2.8.2 53 mix 名称表（顺序 = 输入事件 `input_index`）

> 依据：PLUG:424-434；与 LAUN:`PLUGIN_MIXES`（controls 修补）同一列表。语义来自 SCS 游戏控制项 + WEB 控件标签；标注 `(*)` 的条目需 P2 用真实 controls.sii/游戏内验证（见 §7 未决问题）。

| index | mix | 语义（游戏动作） | 典型使用 |
|---|---|---|---|
| 0 | engine | 发动机开关（一键启动/停止） | WEB “Engine”；SRV 两段式启停 |
| 1 | engineelect | 电路（电瓶）开关 | WEB “Electrics”；SRV 启动前置 |
| 2 | ignitionon | 点火开关 on | LAUN mix 集合 |
| 3 | ignitionoff | 点火开关 off | LAUN |
| 4 | ignitionstrt | 起动机（Start，按住点火） | SRV 启动兜底 hold=1500 |
| 5 | light | 灯光模式切换（近光开/关按钮） | WEB “Lights” |
| 6 | lighton | 近光灯开 | LAUN |
| 7 | lightoff | 近光灯关 | LAUN |
| 8 | lightpark | 驻车灯切换 | WEB 控制 |
| 9 | hblight | 远光灯切换 | WEB “High beam” |
| 10 | lblinker | 左转向灯切换 | WEB “Left” |
| 11 | rblinker | 右转向灯切换 | WEB “Right” |
| 12 | flasher4way | 双闪切换 | WEB “Hazards” |
| 13 | wipers | 雨刷升档（升到最高后不再升） | WEB 雨刷按钮 |
| 14 | wipersback | 雨刷降档 | WEB 降到 off 时连按 |
| 15 | wipers0 | 雨刷 0（直选） | LAUN |
| 16 | wipers1 | 雨刷 1 | LAUN |
| 17 | wipers2 | 雨刷 2 | LAUN |
| 18 | wipers3 | 雨刷 3 | LAUN |
| 19 | wipers4 | 雨刷 4 | LAUN |
| 20 | cruiectrl | 定速巡航开关 | WEB “Cruise” |
| 21 | cruiectrlinc | 巡航速度 + | WEB |
| 22 | cruiectrldec | 巡航速度 − | WEB |
| 23 | cruiectrlres | 巡航恢复 | WEB |
| 24 | parkingbrake | 驻车制动切换 | WEB “Park brake” |
| 25 | handbrake | 手刹/挂车制动 (*) | LAUN |
| 26 | horn | 喇叭（电喇叭） | WEB “Horn” |
| 27 | airhorn | 气喇叭 | LAUN |
| 28 | beacon | 警示灯（beacon）切换 | WEB “Beacon” |
| 29 | cabinlight | 驾驶室灯切换 (*) | WEB “Cabin light” |
| 30 | parking_cams | 驻车摄像头切换 (*) | WEB “Park cams”；index.html 专用按钮 |
| 31 | infotainment | 信息娱乐屏 (*) | LAUN |
| 32 | navmap | 导航地图 (*) | LAUN |
| 33 | cam1 | 相机 1（驾驶室内） | WEB “Cabin cam” |
| 34 | cam2 | 相机 2（追尾） | WEB “Chase cam” |
| 35 | cam3 | 相机 3 | LAUN |
| 36 | cam4 | 相机 4 | LAUN |
| 37 | cam5 | 相机 5 | LAUN |
| 38 | cam6 | 相机 6 | LAUN |
| 39 | camcycle | 循环切换相机 | WEB “Next cam” |
| 40 | radiotoggle | 收音机开关 | WEB “Radio”（状态由 WEB 自存） |
| 41 | radionext | 下一电台 | WEB |
| 42 | radioprev | 上一电台 | WEB |
| 43 | screenshot | 截图 | WEB “Screenshot” |
| 44 | lwinopen | 左车窗开（**按住期间移动**） | WEB 按住 4–9 s |
| 45 | lwinclose | 左车窗关（按住） | WEB |
| 46 | rwinopen | 右车窗开（按住） | WEB |
| 47 | rwinclose | 右车窗关（按住） | WEB |
| 48 | quickpark | 快速驻车 (*) | LAUN |
| 49 | showmirrors | 显示后视镜（按住/切换由游戏定） | WEB “Mirrors” |
| 50 | activate | 游戏 “按 Enter” 交互：交付/装货、加油、修理、睡觉 | WEB 大按钮；SRV 加油 hold=1500 循环 |
| 51 | radioup | 音量 + | WEB “Volume +” |
| 52 | radiodown | 音量 − | WEB “Volume −” |

#### 2.8.3 输入事件回调协议（`on_input`，PLUG:456-473）

- 游戏每帧对 active 设备反复调用，直到返回 `SCS_RESULT_not_found`；返回其它非 ok 值 = 设备被游戏断开（SDK 注释）。
- 处理：
  - `flags & first_in_frame` → `g_next_input = 0`（本帧从头扫描）。
  - `now = now_ms()`；按下判定 `down = g_hold_until[i] > now`（严格大于）。
  - 从 `g_next_input` 起下标升序扫描 53 个 mix；对每个 mix 计算 down，与 `g_last_state[i]` 比较：
    - 状态变化 → 记录 `g_last_state[i]=down`，返回 `{input_index=i, value_bool=down?1:0}`（一次一个事件）。
    - 未变化但带 `first_after_activation` flag → **强制**上报当前状态（用于设备激活时同步初始状态）。
  - 扫完无变化 → `SCS_RESULT_not_found`。
- 事件顺序：同一帧内按下标升序；每帧最多上报“状态变化”或“激活强制上报”的每一个 mix 一次。
- hold 到期后第一次被扫描到 → 上报 release（value=0）。
- 精度：受游戏帧率限制（一般 60 fps，±1 帧）。

### 2.9 日志与用户数据根

#### 2.9.1 根解析（`common_init`，PLUG:798-826）

进程内**首次**任意 init（telemetry 或 input）执行一次（`g_inited` 原子交换，幂等）；之后 init 不再重开日志。

| 平台 | 优先级 | 最终 root | logs 目录 |
|---|---|---|---|
| POSIX | `CODRIVER_HOME` 非空 | `$CODRIVER_HOME` | `<root>/logs`（递归 mkdir -p） |
| POSIX | `HOME` 非空 | `$HOME/Library/Application Support/ATS Co-Driver` | 同上 |
| POSIX | `HOME` 未设置/空 | `./Library/Application Support/ATS Co-Driver`（相对当前工作目录） | 同上 |
| Windows | 系统 | `%LOCALAPPDATA%\ATS Co-Driver`（`SHGetFolderPathA(CSIDL_LOCAL_APPDATA)`） | `<root>\logs`（`CreateDirectoryA`，LOCALAPPDATA 必存在） |

- 日志文件 `<root>/logs/plugin.log`，以 `"w"` 打开（**进程首次 init 截断历史**）。
- web 根：`<root>/web`（静态文件只从这里读；不自动创建 web 目录）。
- `g_log == NULL`（fopen 失败）时所有日志为 no-op，插件继续工作（REQ-PLUG-053）。

#### 2.9.2 日志行清单（完整；消息部分转义见下）

| 触发 | 行格式（消息部分） | 依据 |
|---|---|---|
| 首次 init | `ATS Co-Driver plugin loaded` | PLUG:825 |
| telemetry init | `telemetry init: <game string> (<game_name>)` 例：`telemetry init: ats 1.8 (American Truck Simulator)` | PLUG:835 |
| 监听成功 | `server listening on port 25555` | PLUG:777 |
| socket 创建失败 | `server: cannot create socket (error <errno>)` | PLUG:763 |
| bind/listen 失败 | `server: cannot listen on port 25555 (error <errno>)` | PLUG:774 |
| accept 线程 spawn 失败 | `server: cannot start accept thread` | PLUG:778 |
| snapshot 线程 spawn 失败 | `server: cannot start snapshot thread` | PLUG:779 |
| channel 注册失败 | `channel <name> not available (<code>)` | PLUG:843 |
| paused 事件 | `paused` | PLUG:379 |
| started 事件 | `started` | PLUG:379 |
| configuration 事件 | `config <id> <attrs JSON>` 例：`config truck {"brand_id":"kenworth",...}` | PLUG:390 |
| gameplay 事件 | `gameplay <event JSON>` 例：`gameplay {"id":"job.delivered","time":...,"attr":{...}}` | PLUG:401 |
| press 命中 | `press <mix> (<ms> ms)` | PLUG:450 |
| press 未命中 | `press unknown mix '<mix>'` | PLUG:453 |
| WS 连接建立 | `ws client connected` | PLUG:691 |
| WS 断开 | `ws client disconnected` | PLUG:699 |
| 1 Hz 快照 | `snap <state JSON 去掉 ,"cfg"... 部分>}` 例：`snap {"game":"ats 1.8","paused":false,"ch":{...}}` | PLUG:751-754 |
| telemetry shutdown | `telemetry shutdown`（即使从未成功 init，只要日志已打开也会写） | PLUG:852 |
| input 注册结果 | `input device register: <code>`（成功=0） | PLUG:869 |
| input shutdown | `input shutdown` | PLUG:873 |
| 进程卸载 | `unloaded` | PLUG:878,887 |

- 行前缀时间：`HH:MM:SS.mmm `（本地时区、毫秒 3 位、空格分隔）；行尾 `\n`；每行 flush。
- 游戏日志（game.log）：初始化成功末尾通过 SDK log 输出 [ATS Co-Driver] telemetry ready (port 25555, this PC only)（PLUG:846）；无论 server 是否真正监听成功都会输出（缺陷候选 CLEANUP-01）。**边界（P1-021）**：此消息是插件侧诊断，不是 server stdout ready 契约；server ready 行唯一权威=REQ-LAUNCH/ADR-013（ready: open <url> + /api/meta 200），本文件不定义 server ready。

### 2.10 安装/构建产物契约

| 项 | 契约 | 依据 |
|---|---|---|
| Windows 产物 | `build/out/ats_codriver.dll`；由 Windows 工具链构建（MSVC + vendored SDK headers；仓库内无构建脚本，见 §7 Q6） | BUILD:9,83 |
| macOS 产物 | `build/out/ats_codriver.dylib`；`make -C src/plugin mac`：`clang++ -std=c++17 -O2 -Wall -Wextra -arch x86_64 -fvisibility=hidden -I sdk/include -dynamiclib -pthread`，然后 `xattr -d com.apple.quarantine`（失败忽略） + `codesign -f -s -` | Makefile；MACREP |
| 架构 | macOS：x86_64（游戏二进制 x86_64，Apple Silicon 走 Rosetta）；Windows：x64 | Makefile；MACREP |
| 可见性 | `-fvisibility=hidden`，仅 4 个入口默认可见；`otool -hv` NOUNDEFS；只链接 libc++/libSystem | MACREP |
| 签名 | macOS 必须 ad-hoc 签名（游戏启用 `disable-library-validation`，未签名/被 quarantine 的库会被拒） | MACREP；PLAT:171-190 |
| harness 产物 | `build/out/codriver_harness`；`make test` 构建并运行；要求 127.0.0.1:25555 空闲；120 s alarm；失败退出码非 0 | Makefile；HARN |
| 安装源 | 应用包内 `<program>/plugin/<artifact>`（LAUN:47） | LAUN:47 |
| 安装目标 | 见 §1.5 | PLAT:154-169 |
| 幂等 | 已存在且 sha256 相同 → “Already installed”，仍记录 `plugin-paths.txt` | LAUN:234-237 |
| macOS 后处理 | 复制后：`xattr -d com.apple.quarantine <dst>`（失败忽略）+ `codesign -f -s -`（失败仅记日志） | PLAT:176-190 |
| 记录 | 追加到 `<userData>/plugin-paths.txt`（去重、大小写不敏感；POSIX \n / Windows CRLF） | LAUN:215-226；PLAT:192-195 |
| 卸载 | macOS `build/macos/uninstall.command` / Windows `build/installer.iss` 读取 plugin-paths.txt 删除其中文件；缺失时回退删除常规路径 | build/macos/uninstall.command:52-57；installer.iss:88-96 |
| 输入生效前提 | LAUN 需把玩家 profile 的 controls.sii 中 53 个 mix 的绑定补上 竖线 + `semantical.<mix>?0`（缺则补；备份 `.codriver-backup`；仅游戏关闭时改；macOS 还处理 `controls_osx.sii`） | LAUN:115-210；PLAT:221-236 |

### 2.11 错误码/降级行为总表

| 条件 | 返回值/行为 | 日志 | 依据 |
|---|---|---|---|
| telemetry 版本非 1.00/1.01 | 返回 `SCS_RESULT_unsupported(-1)`，无其它副作用 | 无 | PLUG:830 |
| input 版本非 1.00 | 返回 -1 | 无 | PLUG:858 |
| channel 注册失败 | 继续；init 返回 ok；该 channel 不更新（不出现在 ch） | `channel ... not available` | PLUG:841-844 |
| event 注册失败 | 忽略返回码 | 无 | PLUG:837-840 |
| socket() 失败（fd 耗尽） | server 不启动；init 返回 ok | `server: cannot create socket` | PLUG:762-763 |
| bind/listen 失败（端口占用） | server 不启动（g_listen=INVALID，g_running=0）；init 返回 ok；随后 shutdown 为 no-op | `server: cannot listen...` | PLUG:773-776,782-784 |
| accept 线程 spawn 失败 | 监听已建立但无 accept；init 返回 ok | `server: cannot start accept thread` | PLUG:778 |
| snapshot 线程 spawn 失败 | 无 1 Hz 日志；init 返回 ok | `server: cannot start snapshot thread` | PLUG:779 |
| client 线程 spawn 失败 | 接受连接后立即关闭，不处理；服务继续 | **无日志**（缺陷候选 CLEANUP-02） | PLUG:736-741 |
| accept 返回错误（EINTR/EAGAIN/EWOULDBLOCK/ECONNABORTED）且 running | sleep 10 ms 后继续 | 无 | PLUG:722-728 |
| accept 返回其它错误且 running | sleep 10 ms 后继续 | 无 | PLUG:726-728 |
| 静态文件不存在 | 404 + `not found` | 无 | PLUG:632-633 |
| 路径含 `..` | 403 空 body | 无 | PLUG:621,628 |
| 入站 WS 帧 `len==127` 或 `len>4096` | 断开该客户端，服务继续 | `ws client disconnected` | PLUG:655,657 |
| 入站 WS close 帧 | 断开该客户端 | 同上 | PLUG:661 |
| 入站 press 未知 mix | 忽略，仅日志 | `press unknown mix '...'` | PLUG:453 |
| `hold` 缺失/0/非数字 | 120 ms | `press ... (120 ms)` | PLUG:445 |
| `hold` > 6000 | 6000 ms | `press ... (6000 ms)` | PLUG:446 |
| 对端 RST/关闭时发送失败（POSIX） | 线程退出，进程不受 SIGPIPE 影响 | 断开日志 | PLUG:123-132,550-563 |
| 日志 fopen 失败 | 全部日志 no-op，其它功能正常 | 无 | PLUG:214 |
| input register_device 失败 | `scs_input_init` 返回 -7 | `input device register: <code>` | PLUG:868-870 |
| shutdown 在未 init 时调用 | stop_server 为 no-op（g_running=0）；仅记日志 | `telemetry shutdown`（若日志已开） | PLUG:782-784,850-854 |
| 重复 telemetry init（运行中） | `start_server` 被 CAS 挡住（no-op）；重复注册 channel/event；返回 ok | `telemetry init...` | PLUG:758-760；HARN#106-107 |
| 卸载时从未初始化 | destructor 安全：stop_server no-op、g_log NULL 跳过 | 无 | PLUG:884-888 |

---

#### 2.11.1 SDK 返回码 / Go error 映射（P1-018，ADR-008 Q-LIBS-02 原则）

| 层 | 约定 |
|---|---|
| SDK C ABI | 4 个导出函数返回 scs_result_t：0=ok；-1=unsupported；-2=invalid_parameter；-3=already_registered；-4=not_found；-5=unsupported_type；-6=not_now；-7=generic_error。这些是线上 ABI 返回值，不是进程退出码。 |
| 插件内部（P4 Go） | 库/内部函数返回 error（哨兵错误按 PluginErrorCode 分类）；禁止 os.Exit/panic 跨过 cgo 边界；所有 //export 入口 recover 后返回 generic_error。 |
| 插件入口映射 | init 版本不支持→unsupported(-1)；参数非法→invalid_parameter(-2)；输入设备注册失败→generic_error(-7)（REQ-PLUG-043）；成功→0。降级场景（channel/event/server 失败）按 §2.11 继续并返回 0。 |
| CLI/进程退出码 | 不在本域定义；权威表=ADR-013（launcher/server 生命周期）+ REQ-BUILD/工具域（库 error→CLI 退出码：0 成功、1 一般失败、2 用法/特定 focus；Q-LIBS-02 原则）。P4 Go 库只返回 error，CLI 层负责映射。 |

## 3. REQ 索引

| REQ | 标题 | 类别 |
|---|---|---|
| REQ-PLUG-001 | 导出符号、ABI 与版本协商 | 生命周期 |
| REQ-PLUG-002 | telemetry 初始化序列 | 生命周期 |
| REQ-PLUG-003 | telemetry 关闭与 re-init 循环 | 生命周期 |
| REQ-PLUG-004 | input 初始化/关闭/重入 | 生命周期 |
| REQ-PLUG-005 | 进程卸载（destructor / DllMain） | 生命周期 |
| REQ-PLUG-006 | common init 幂等与日志文件打开 | 生命周期 |
| REQ-PLUG-007 | 初始化失败的容忍与降级 | 生命周期 |
| REQ-PLUG-008 | 监听套接字生命周期与端口释放 | 生命周期 |
| REQ-PLUG-009 | 线程模型、spawn 与排空 | 资源 |
| REQ-PLUG-010 | 客户端连接生命周期与 POSIX 注册表 | 资源 |
| REQ-PLUG-020 | 43 channel 注册表与注册失败容忍 | 遥测 |
| REQ-PLUG-021 | channel 回调与可用性（NULL/no_value） | 遥测 |
| REQ-PLUG-022 | 值 JSON 序列化规则 | 遥测 |
| REQ-PLUG-023 | paused/started 事件 | 遥测 |
| REQ-PLUG-024 | configuration 事件与通用 JSON 存储 | 遥测 |
| REQ-PLUG-025 | configuration 属性渲染（indexed/转义/上限） | 遥测 |
| REQ-PLUG-026 | gameplay 事件与 20 条环形缓冲 | 遥测 |
| REQ-PLUG-027 | /state JSON 结构与数值表示 | 快照 |
| REQ-PLUG-028 | /state 内容顺序、存在性与逐步构建 | 快照 |
| REQ-PLUG-029 | 状态一致性与锁语义 | 快照 |
| REQ-PLUG-030 | WebSocket 握手（SHA-1/base64） | WS |
| REQ-PLUG-031 | WS 服务端推流（60 Hz） | WS |
| REQ-PLUG-032 | WS 帧长度分级 | WS |
| REQ-PLUG-033 | WS 客户端→服务端帧解析与限制 | WS |
| REQ-PLUG-034 | press/hold 命令解析规则 | WS |
| REQ-PLUG-035 | 输入按下/释放时序与回调协议 | 输入 |
| REQ-PLUG-036 | GET /state 端点 | HTTP |
| REQ-PLUG-037 | 静态文件服务 | HTTP |
| REQ-PLUG-038 | MIME 类型表 | HTTP |
| REQ-PLUG-039 | HTTP 请求解析、方法与 URL 规则 | HTTP |
| REQ-PLUG-040 | 语义输入设备注册字段 | 输入 |
| REQ-PLUG-041 | 53 mix 名称表与顺序 | 输入 |
| REQ-PLUG-042 | 53 mix 语义与 hold 策略 | 输入 |
| REQ-PLUG-043 | 输入设备的激活/重复注册/错误 | 输入 |
| REQ-PLUG-050 | plugin.log 行格式与时间戳 | 日志 |
| REQ-PLUG-051 | 用户数据根解析 | 日志 |
| REQ-PLUG-052 | 日志行清单 | 日志 |
| REQ-PLUG-053 | 日志不可用时的降级 | 日志 |
| REQ-PLUG-060 | SIGPIPE/信号安全 | 安全 |
| REQ-PLUG-061 | POSIX 移植层行为等价 | 平台 |
| REQ-PLUG-062 | Windows 实现差异清单与等价要求 | 平台 |
| REQ-PLUG-063 | Linux 构建可行性与跨平台风险 | 平台 |
| REQ-PLUG-070 | 构建产物与导出符号检查 | 构建 |
| REQ-PLUG-071 | macOS 签名/quarantine 后处理 | 构建 |
| REQ-PLUG-072 | 安装目录与幂等安装 | 安装 |
| REQ-PLUG-073 | 安装后处理失败与升级处理 | 安装 |
| REQ-PLUG-074 | 卸载与 plugin-paths.txt | 安装 |
| REQ-PLUG-080 | 与 Co-Driver 服务端的契约 | 集成 |
| REQ-PLUG-081 | 与 controls.sii semantical 绑定的依赖 | 集成 |
| REQ-PLUG-082 | 与 WEB 仪表盘的 press 契约（经 SRV） | 集成 |
| REQ-PLUG-090 | 网络暴露面（仅环回） | 安全 |
| REQ-PLUG-091 | 本地信任边界与鉴权缺失 | 安全 |
| REQ-PLUG-092 | 静态文件路径受限 | 安全 |
| REQ-PLUG-093 | 性能/资源上限与可观测性 | NFR |
| REQ-PLUG-CLEANUP-01 | “telemetry ready”在 server 启动失败时误报（BUG 候选） | 清理 |
| REQ-PLUG-CLEANUP-02 | client 线程 spawn 失败无日志 | 清理 |
| REQ-PLUG-CLEANUP-03 | configuration 属性/帧大小无上限 | 清理 |
| REQ-PLUG-CLEANUP-04 | WS 宽松解析与 4 KiB 上限 | 清理 |
| REQ-PLUG-CLEANUP-05 | 静态 URL 250 字符静默截断 | 清理 |
| REQ-PLUG-CLEANUP-06 | POSIX 客户端注册表 64 上限 | 清理 |
| REQ-PLUG-CLEANUP-07 | Linux 无 SO_NOSIGPIPE 的 SIGPIPE 风险 | 清理 |
| REQ-PLUG-CLEANUP-08 | “HTTP /input”契约命名修正（文档/接口） | 清理 |

## 4. 需求条目

> 验收字段里 HARN#N 指 `TRACEABILITY-PLUG.md` §1 主运行（默认 harness）断言行号；HARN-mode#N 指对应独立进程模式断言行号。P1 覆盖率证据统一引用 WP9（POSIX 行覆盖 100%）。
> 每条 REQ 的“依据”给 PLUG:行号 便于 P2 评审逐行核对；P3/P4 实现者只需按“行为/错误/验收”实现。

### REQ-PLUG-001 导出符号、ABI 与版本协商

- **行为**：动态库导出且仅导出 4 个 C 符号；telemetry init 接受版本 1.00/1.01，其它返回 -1；input init 只接受 1.00，其它返回 -1。接受版本返回 0 并继续后续初始化。
- **触发/前置**：游戏按“从最新版本向下”的顺序调用 init（SDK 契约）；版本号 = SCS_MAKE_VERSION(major,minor)。
- **错误/边界/降级**：不支持的版本必须不产生副作用（不打开日志、不绑定端口、不注册）；返回 SCS_RESULT_unsupported。
- **平台差异**：Windows 用 __declspec(dllexport)，POSIX 用 __attribute__((visibility("default")))；均配 -fvisibility=hidden。
- **验收**：HARN#1,2,7,8；MACREP nm -gU 仅 4 符号；REQ-PLUG-070 构建检查。
- **依据**：PLUG:57-61,828-830,856-858；SDK scssdk_telemetry.h/scssdk_input.h。

### REQ-PLUG-002 telemetry 初始化序列

- **行为**：校验版本 → common_init() → 保存 game log 回调 → 生成 game 字符串（"<game_id> <major>.<minor>"）→ 日志 "telemetry init: ..." → 依次注册 4 event + 43 channel（参数见 §2.2）→ start_server() → 通过 game log 输出 "[ATS Co-Driver] telemetry ready (port 25555, this PC only)" → 返回 0。
- **触发/前置**：游戏初始化插件（telemetry 处于 paused 状态）。
- **错误/边界/降级**：channel 注册失败仅日志；server 启动失败（socket/bind/线程）**不影响**返回值；game 字符串只在成功 init 后更新；重复 init 重复注册但仍返回 0。
- **平台差异**：无（行为等价）；日志时间格式不同（§2.9）。
- **验收**：HARN#9-16,103-107；HARN#3-6（socket 失败容忍）；COVR 行覆盖。
- **依据**：PLUG:828-848；SDK scssdk_telemetry.h init 契约；WP9 §3。

### REQ-PLUG-003 telemetry 关闭与 re-init 循环

- **行为**：scs_telemetry_shutdown 写日志 "telemetry shutdown"，调用 stop_server()：原子清除 g_running、关闭监听、POSIX shutdown 所有已登记客户端、等待 worker 线程 ≤1500 ms（Windows 调 WSACleanup）。shutdown 后端口必须可再次 bind；再次 init 必须在同一端口恢复服务，且**保留**已收到的 channel 值/config/events（全局状态不清理）。
- **触发/前置**：游戏 reload/退出插件；SDK 保证只在 init 成功后才调用 shutdown。
- **错误/边界/降级**：未 init 时调用为 no-op（仅日志）；重复 shutdown 安全；shutdown 不主动清空遥测状态（下次 init 后 /state 立即有旧值）。
- **平台差异**：POSIX 额外有线程排空与客户端唤醒（REQ-PLUG-009/010）；Windows 无。
- **验收**：HARN#101-108（端口释放、re-init、保留 telemetry、重复 init no-op）；HARN#114-115（bind 失败后 shutdown 不崩）。
- **依据**：PLUG:782-794,850-854；SDK shutdown 契约；WP9 §3。

### REQ-PLUG-004 input 初始化/关闭/重入

- **行为**：校验版本（仅 1.00）→ common_init() → 填 53 个静态 input 描述 + 设备结构 → register_device → 日志 "input device register: <code>"；返回 code==0 ? 0 : SCS_RESULT_generic_error(-7)。scs_input_shutdown 只写 "input shutdown"（SDK 自动注销设备）。
- **触发/前置**：游戏可独立于 telemetry 调用 input init（两套 API 独立）。
- **错误/边界/降级**：register_device 失败时返回 -7、不提供任何 input 事件；设备注册在 shutdown 前重复调用由游戏/SDK 决定（插件把非 0 结果映射为 -7）。
- **平台差异**：无。
- **验收**：HARN#77-84,116-120（成功/re-init/失败映射）；HARN#77-84 设备字段断言。
- **依据**：PLUG:856-873；SDK scssdk_input.h/scssdk_input_device.h。

### REQ-PLUG-005 进程卸载（destructor / DllMain）

- **行为**：进程卸载/库卸载时：stop_server()（若 running）；若日志打开则写 "unloaded"、fclose、置 NULL。从未初始化时也必须安全（stop_server no-op、日志 NULL 跳过）。
- **触发/前置**：POSIX dlclose 或进程退出触发 __attribute__((destructor))；Windows DllMain(DLL_PROCESS_DETACH) 同一语义。
- **错误/边界/降级**：不得对已释放资源二次操作；不得因卸载阻塞过久（POSIX 排空上限 1.5 s）；不得在卸载时 kill 进程。
- **平台差异**：POSIX destructor / Windows DllMain。
- **验收**：HARN#121-122（coverage 构建中显式调用 destructor body + dlclose）；HARN#135（日志 unloaded）；COVR 行覆盖（destructor 4 行经 nm 偏移 workaround 覆盖，见 WP9 §7.2）。
- **依据**：PLUG:875-889；MACREP “unloaded”实测。

### REQ-PLUG-006 common init 幂等与日志文件打开

- **行为**：进程内首次任意 init 时执行一次：g_inited CAS 0→1；若已是 1 直接返回。首次执行：初始化互斥锁、解析 root、mkdir -p root/logs、以 "w" 打开 <root>/logs/plugin.log、写 "ATS Co-Driver plugin loaded"。
- **触发/前置**：telemetry_init 或 input_init 首次调用。
- **错误/边界/降级**：目录创建失败/日志打开失败不阻断初始化（日志变 no-op）；后续 init 不重新打开日志（同进程日志跨 reload 连续，文件开始被截断一次）。
- **平台差异**：root 解析不同（§2.9.1）；Windows 单层 CreateDirectoryA。
- **验收**：HARN#121-135（同一进程多次 init 后日志仍同一文件且包含早期行）；HARN-mode（home-fallback/home-unset 各 10 项验证 root 变体）；HARN#103（re-init 不重开日志）。
- **依据**：PLUG:798-826,207-214。

### REQ-PLUG-007 初始化失败的容忍与降级

- **行为**：以下失败均**不**使 init 返回错误，插件继续可用（降级）：
  1. socket() 失败（fd 耗尽）→ 无 server，日志 "server: cannot create socket"；
  2. bind/listen 失败（端口被占）→ 无 server，日志 "server: cannot listen..."，端口保持空闲；
  3. accept/snapshot 线程 spawn 失败 → 记日志，init 返回 0；
  4. channel 注册失败 → 记日志继续；
  5. 日志文件不可写 → 静默继续。
  降级后可再次 shutdown/init 恢复（REQ-PLUG-003/008）。
- **触发/前置**：资源竞争/权限/端口占用等异常环境。
- **错误/边界/降级**：game.log 的 “telemetry ready” 消息仍会输出（当前行为；缺陷候选 CLEANUP-01）。
- **平台差异**：无。
- **验收**：HARN#3-6（socket 失败）、#109-115（bind 失败、channel 失败、恢复）、HARN-mode spawn-failure#4-6。
- **依据**：PLUG:758-780,841-846。

### REQ-PLUG-008 监听套接字生命周期与端口释放

- **行为**：start_server() CAS g_running 0→1（已运行则 no-op）→ 创建 TCP socket → SO_REUSEADDR → POSIX 设 listen socket SO_RCVTIMEO=200 ms → bind 127.0.0.1:25555 → listen backlog 16 → 日志 listening → spawn accept/snapshot 线程。stop_server 关闭监听并确保端口可被重新 bind（POSIX 线程排空后）。
- **触发/前置**：telemetry init 成功路径；任何重复 init 必须 no-op。
- **错误/边界/降级**：bind 失败后 g_listen=INVALID、g_running=0，后续 stop_server no-op；端口被占用时 harness 应在启动前检测并给出明确提示（测试基建，不是产品行为）。**测试例外（P1-019/ADR-013）**：产品固定 25555；测试经 CODRIVER_PLUGIN_WS 注入 server 侧插件目标，不改变本插件端口。
- **平台差异**：Windows BOOL SO_REUSEADDR、无 SO_RCVTIMEO、无 SO_NOSIGPIPE；POSIX 额外 listen 超时让 accept 线程可退出。
- **验收**：HARN#101-108（端口释放/重用）、#109-115（占用保持/释放）、#76（EMFILE 后服务存活）。
- **依据**：PLUG:758-794,714-743。

### REQ-PLUG-009 线程模型、spawn 与排空

- **行为**：三种 worker：accept 线程（1）、snapshot 线程（1）、每客户端 1 线程（detached）。spawn_thread 先 +1 计数再创建；创建失败回滚计数并返回 false；线程入口包装执行 fn、delete ctx、计数 -1。POSIX 线程 detach；wait_threads(timeout) 每 5 ms 轮询计数直到 0 或超时。
- **触发/前置**：server 启动/客户端 accept/客户端线程 spawn 失败/stop_server。
- **错误/边界/降级**：spawn 失败必须回滚计数（不泄漏）并与对应场景处理：server/snapshot 失败仅日志；client 失败关闭该连接（无日志，CLEANUP-02）。
- **平台差异**：Windows CreateThread+CloseHandle；POSIX pthread_create+detach。
- **验收**：HARN-mode spawn-failure#4-8（线程槽耗尽→client spawn 失败→服务自愈）；HARN#101-108（多次 init/shutdown 无泄漏）。
- **依据**：PLUG:157-203,714-743,675-712。

### REQ-PLUG-010 客户端连接生命周期与 POSIX 注册表

- **行为**：accept 成功后（POSIX）：设置 SO_NOSIGPIPE、5 s 收发超时、登记 socket（上限 64）→ spawn client 线程；client 线程处理**一次**请求（HTTP 或 WS）后 close 并从注册表移除；stop_server 时先对登记 socket 调 shutdown(SHUT_RDWR) 唤醒所有阻塞 worker，再 close 监听。
- **触发/前置**：任意 HTTP/WS 连接；SDK shutdown。
- **错误/边界/降级**：注册表满（>64 并发）时不再登记新 socket（仍可服务，但 shutdown 不能主动唤醒）；已接受但 spawn 失败 → 反登记+关闭。
- **平台差异**：Windows 无注册表/无客户端 shutdown（POSIX-only 块）。
- **验收**：HARN#55（RST 存活）、HARN#49-66（WS 建/断）、#101-108（shutdown 排空）。
- **依据**：PLUG:525-548,675-712,782-794。

### REQ-PLUG-020 43 channel 注册表与注册失败容忍

- **行为**：以 §1.3 表（43 项、顺序固定）注册 channel：index=SCS_U32_NIL、SDK 类型、flags=SCS_TELEMETRY_CHANNEL_FLAG_no_value、context=&g_ch[i]。注册失败记日志并继续；失败项仍保留在表中（has=false，不出现于 ch）。
- **触发/前置**：telemetry init。
- **错误/边界/降级**：新游戏版本移除某 channel → 只有日志差异，行为稳定；re-init 会重新注册（同一进程内 SDK 行为由游戏决定）。
- **平台差异**：无。
- **验收**：HARN#11,13,14,15（数量/类型/flag/事件）；HARN#111-113（单通道失败容忍与日志）；COVR 行覆盖。
- **依据**：PLUG:274-320,841-844；SDK channel 注释。

### REQ-PLUG-021 channel 回调与可用性（NULL/no_value）

- **行为**：回调收到 value 非 NULL → 拷贝值、has=true；NULL → has=false（该 channel 从 /state.ch 消失）。回调持锁写入。
- **触发/前置**：SDK 每帧/变化时回调；no_value flag 使 NULL 也会回调。
- **错误/边界/降级**：类型按注册类型解释；值不更新时保留旧值（SDK 默认只在变化时回调，插件不做超时清理）。
- **平台差异**：无。
- **验收**：HARN#16（18 值喂入）、#34-35（NULL 清除并验证 /state 移除）；#17-25 值渲染。
- **依据**：PLUG:365-372；SDK telemetry_channel.h。

### REQ-PLUG-022 值 JSON 序列化规则

- **行为**：按 §2.4 表把 scs_value_t 序列化为 JSON（含精度/格式/转义）；未知类型输出 null；字符串按 addjs 规则转义。属性名同样转义。
- **触发/前置**：channel 值渲染、configuration/gameplay 属性渲染。
- **错误/边界/降级**：浮点格式损失是契约；非法/未支持类型 → null；NaN/Inf 输出 nan/inf（非合法 JSON，边界情况记录）。
- **平台差异**：无。
- **验收**：HARN#36（全 13 类型 + 转义 + null）、#22（float %.4g 实测 1450.5→1450）、#24（placement 格式）；COVR 行覆盖。
- **依据**：PLUG:260-270,330-348。

### REQ-PLUG-023 paused/started 事件

- **行为**：初始 paused=true；收到 paused 事件 → true，started → false；事件日志 "paused"/"started"；/state paused 字段反映最新值。
- **触发/前置**：SDK event。
- **错误/边界/降级**：其它 event 不影响 paused；重复同值事件无副作用（仅日志）。
- **平台差异**：无。
- **验收**：HARN#9-10（初始化后）/state #20（paused true）、#26-27（started 后 false）。
- **依据**：PLUG:327,374-381。

### REQ-PLUG-024 configuration 事件与通用 JSON 存储

- **行为**：收到 configuration（id + 以 NULL name 结尾的 attributes 数组）→ 渲染 {name:value,...} → 存入按 id 索引的槽：
  - 首次出现的 id 追加到顺序表（最多 24 个）；
  - 已存在 id 用新 JSON 覆盖（顺序不变）；
  - 第 25+ 个新 id 丢弃（仍写日志）；
  - 写 "config <id> <json>" 日志。
  /state.cfg 按首次出现顺序输出所有已存 id→JSON。
- **触发/前置**：SDK 在 init 后与配置变化时回调（SDK 保证初始配置在其它回调前到达，因此必须 init 时注册）。
- **错误/边界/降级**：id 超 63 字符截断；槽满丢弃；属性值渲染失败类型→null（REQ-PLUG-022）。
- **平台差异**：无。
- **验收**：HARN#28-29（truck/job 渲染）、#36-38（全类型/重复覆盖/大配置）、#126（日志）；COVR 行覆盖（含 24 槽边界行覆盖）。
- **依据**：PLUG:322-324,374-392,416-418；SDK configuration 事件注释。

### REQ-PLUG-025 configuration 属性渲染（indexed/转义/上限）

- **行为**：遍历 attributes（NULL name 终止）：
  - index != SCS_U32_NIL && index > 0 的条目**跳过**（只保留第一元素/非索引项）；index==0 与非索引（SCS_U32_NIL）保留。
  - 名称/字符串值按 §2.4 转义；值按类型序列化。
  - 输出形如 {"name":value,...}，属性顺序 = SDK 提供顺序。
- **触发/前置**：configuration 事件。
- **错误/边界/降级**：重复属性名后者覆盖前者（JSON 对象语义）；空属性数组 → {}（真实游戏中常见，例如无卡车的 truck 配置）。
- **平台差异**：无。
- **验收**：HARN#36-37（全类型、转义、indexed 跳过）；COVR 行覆盖。
- **依据**：PLUG:350-363；SDK named_value 注释。

### REQ-PLUG-026 gameplay 事件与 20 条环形缓冲

- **行为**：收到 gameplay（id + attributes）→ 生成 item {"id":"<id>","time":<now_ms 单调毫秒>,"attr":{...}}（attrs 按 REQ-PLUG-025 渲染）→ 若已有 20 条则先清空再追加 → 追加（非首条前加逗号）→ 计数 +1 → 日志 "gameplay <json>"。 /state.events 输出全部已存 item（0..20 条）。
- **触发/前置**：SDK gameplay 事件（主线程）。
- **错误/边界/降级**：time 是插件进程收到的单调毫秒（非 game.time、非 UTC），跨进程重启归零；20 条后丢失最旧全部（非保留最近 20）；属性无大小限制（CLEANUP-03）。
- **平台差异**：Windows GetTickCount64 / POSIX CLOCK_MONOTONIC（值域不同，语义同为系统启动后毫秒）。
- **验收**：HARN#30-31（事件与属性）、#39（21 条后只剩 2 条：原 1 + 21 → 上限重置语义）、#127（日志）。
- **依据**：PLUG:325-327,393-402；SDK gameplay events 注释。

### REQ-PLUG-027 /state JSON 结构与数值表示

- **行为**：按 §2.3 schema 生成紧凑 JSON（无空格、字段顺序 game→paused→ch→cfg→events）；数值按 §2.4；Content-Length 为 UTF-8 字节数；空对象/数组亦输出 {}/[]。
- **触发/前置**：HTTP GET /state；每个 WS 客户端每帧。
- **错误/边界/降级**：game 字符串在首次成功 init 前为空串；paused 初始 true；ch/cfg/events 可为空。
- **平台差异**：无。
- **验收**：HARN#17-25（HTTP schema/长度/字段值）、#32-33/#49-53（WS 同构）、#38（大 state Content-Length 正确）；WP9 实测 587/70924 字节。
- **依据**：PLUG:405-420；REQ-PLUG-028/029。

### REQ-PLUG-028 /state 内容顺序、存在性与逐步构建

- **行为**：
  1. {"game":<string>,"paused":<bool>,"ch":{"<name>":<value>,...},"cfg":{...},"events":[...]}。
  2. ch 顺序 = §1.3 注册表顺序；只含 has=true 的 channel。
  3. cfg 顺序 = configuration 首次出现顺序；每个 id 的 JSON 原样嵌入。
  4. events 顺序 = 到达顺序。
  5. 状态在**每次请求/每次推流时**从内存重建（无缓存）。
- **触发/前置**：REQ-PLUG-027。
- **错误/边界/降级**：不得输出未注册/无值 channel 的 null（直接省略键）；cfg/events 中嵌入的 JSON 必须是单行紧凑对象。
- **平台差异**：无。
- **验收**：HARN#20-25（ch 子集）、#28-29（cfg 顺序/内容）、#39（events）、#36-38（复杂嵌入）、#124-135（快照裁掉 cfg 后仍为合法 JSON）。
- **依据**：PLUG:405-420,745-756。

### REQ-PLUG-029 状态一致性与锁语义

- **行为**：channel 值、paused、cfg 表、events 缓冲、game 字符串的**读**都在 state_json() 内持 g_lock 完成；channel/cfg/event 的**写**在各自回调内持同一锁。读期间不得出现半更新的 JSON（/state 是某一时刻的一致快照）。
- **触发/前置**：多线程：游戏主线程（回调写）+ N 个客户端线程（读）+ snapshot 线程（读）。
- **错误/边界/降级**：大 state（如 70 KB configuration）在持锁期间构建 → 写回调被阻塞（性能风险，CLEANUP-03）；g_game 在 init 时写、state 读（重复 init 与在线客户端并发时存在理论数据竞争，P4 Go 版按同一把锁修正，CLEANUP 候选）。
- **平台差异**：Windows CRITICAL_SECTION / POSIX pthread mutex。
- **验收**：HARN#34-39（回调写/读并发路径）、#121-135（shutdown 与读并发无崩溃）；COVR 行覆盖。
- **依据**：PLUG:160-203,207,365-372,374-403,405-420。

### REQ-PLUG-030 WebSocket 握手（SHA-1/base64）

- **行为**：见 §2.5.1：从请求文本提取 Sec-WebSocket-Key: 值，accept = base64(SHA1(key+GUID))，响应 101 + 三个头；发送失败则直接关闭。URL 前缀匹配 /ws（见 REQ-PLUG-039）。不校验 Upgrade/Connection/Version/Origin。
- **触发/前置**：HTTP 请求含 key 头且 URL 以 /ws 开头。
- **错误/边界/降级**：无 key → 按静态文件处理（通常 404）；key 超 60 字符截断；accept 计算对任意 key 都返回 101（不校验 key 格式/长度）。
- **平台差异**：无。
- **验收**：HARN#49（RFC 6455 accept 精确值）、#47（无 key → 404）、#52/#56-72（后续帧行为）；COVR 行覆盖（sha1/base64 全分支）。
- **依据**：PLUG:475-516,681-690；RFC 6455。

### REQ-PLUG-031 WS 服务端推流（60 Hz）

- **行为**：握手成功后：日志 "ws client connected"；循环直到连接关闭或 g_running=0：poll 入站帧（REQ-PLUG-033）→ 构建 state JSON（REQ-PLUG-027）→ 发送 text 帧（REQ-PLUG-032）→ sleep(16 ms)；结束后日志 "ws client disconnected" 并关闭 socket。
- **触发/前置**：WS 握手成功。
- **错误/边界/降级**：发送失败/对端断开 → 终止该客户端，不影响服务；g_running=0（shutdown）→ 循环退出；无心跳、无重传。
- **平台差异**：无。
- **验收**：HARN#50（连续 5 帧）、#51（首帧 live state）、#54（≈60 Hz：5 帧 10–1500 ms 窗口实测 ~80 ms）、#55（RST 后进程存活）。
- **依据**：PLUG:590-598,691-700；WP9 “5 frames in ~80 ms”。

### REQ-PLUG-032 WS 帧长度分级

- **行为**：服务端帧 header 长度编码：n<126 → 7-bit；126≤n<65536 → 126 + 2 字节大端；n≥65536 → 127 + 8 字节大端；payload 不 mask。
- **触发/前置**：任一 server→client 帧。
- **错误/边界/降级**：state 大小取决于 channel/config；大 configuration 可使单帧 >64 KiB（实测 70 925 字节），必须走 64-bit 长度。
- **平台差异**：无。
- **验收**：HARN#33（16-bit 长度，880 字节）、#52（64-bit 长度，70925 字节）；COVR 行覆盖（ws_send_text 三个分支）。
- **依据**：PLUG:590-598。

### REQ-PLUG-033 WS 客户端→服务端帧解析与限制

- **行为**：按 §2.5.3 解析：mask/opcode/长度；len==127 断开；len>4096 断开；close(8) 断开；text(1) 解析 press；其他 opcode 忽略但保持连接；unmasked 帧也接受（按 mask=0 处理）。
- **触发/前置**：已连接 WS 客户端发送任意帧。
- **错误/边界/降级**：非法/超限帧只断开该客户端；帧读取超时（socket 5 s）断开；不支持分片/续帧/WebSocket 扩展。
- **平台差异**：无。
- **验收**：HARN#57-72（ping/binary 保持、close 断开、64-bit 入站断开、>4096 断开、服务存活）；#63-64（畸形 press 忽略）。
- **依据**：PLUG:642-673。

### REQ-PLUG-034 press/hold 命令解析规则

- **行为**：见 §2.5.4：子串扫描 "press" + 下一引号取 mix（≤31 字符）；"hold" + 冒号后 strtoul 取 hold；hold=0/缺失/非数字 → 120 ms；>6000 → 6000 ms；命中 53 mix 名（区分大小写）→ 写 g_hold_until[i]=now+hold 并日志；未命中 → 日志 unknown mix；不回复任何内容。
- **触发/前置**：REQ-PLUG-033 解析出 opcode=1 且含 "press"。
- **错误/边界/降级**：{"press":123}、无引号、无 press 键 → 忽略；mix 大小写敏感（LIGHT 视为未知）；hold 前导空白由 strtoul 跳过；负 hold 经 unsigned 截断后判为超大 → 6000（边界）。
- **平台差异**：无。
- **验收**：HARN#63-64（畸形 press 忽略）、#85-95（bogus/light+hold=200）、#96-100（缺省 120/超长 6000 的日志与行为）、#130-133（日志断言）；COVR 行覆盖。
- **依据**：PLUG:443-454,662-670。

### REQ-PLUG-035 输入按下/释放时序与回调协议

- **行为**：见 §2.8.3：每帧从 index 0 扫描；down = hold_until>now；状态变化或 first_after_activation 时上报 input_index/value_bool；否则 not_found；hold 到期后上报 release(0)；同帧内按下标升序。
- **触发/前置**：游戏主线程每帧轮询 active 设备（SDK 契约）；press 命令可能在任意时间到达（WS 线程原子写 hold_until）。
- **错误/边界/降级**：帧率决定精度（~16 ms @60fps）；设备未激活时不回调；回调必须快速（SDK 要求）——插件只做原子读与数组扫描，符合。
- **平台差异**：无。
- **验收**：HARN#89-95（light press→release、200 ms 时长 120–1200 ms、无多余事件）、#96-100（hold 策略）、#88（未知 mix 不产生事件）；COVR 行覆盖。
- **依据**：PLUG:456-473；SDK input_event.h。

### REQ-PLUG-036 GET /state 端点

- **行为**：见 §2.6：200 + Content-Type: application/json + Content-Length（state 字节数）+ Connection: close，body 为 §2.3 JSON；不读请求体。
- **触发/前置**：URL 以 /state 开头（前缀匹配；含 query 亦命中）。
- **错误/边界/降级**：构建/发送失败时连接直接关闭（无 5xx）；无 CORS 头；无缓存头。
- **平台差异**：无。
- **验收**：HARN#17-25（200/长度/字段）、#48（query string）、#36-38（复杂 body）；COVR 行覆盖。
- **依据**：PLUG:701-704。

### REQ-PLUG-037 静态文件服务

- **行为**：URL 作为相对路径拼接 <root>/web（POSIX <root>/web<url>；Windows 转 \ 后 <root>\web<rel>）；/→/index.html（Windows \index.html）；只截断 ? 之后部分；含子串 .. → 403；打开失败 → 404；成功 → 200 + MIME（§2.7）+ Content-Length + Cache-Control: no-cache + Connection: close，16 KiB chunk 流式发送。
- **触发/前置**：URL 不匹配 /ws（带 key）或 /state 前缀。
- **错误/边界/降级**：符号链接未检查（可读出 root/web 下链接目标，见 REQ-PLUG-092）；URL >250 字符截断（CLEANUP-05）；无目录列表。
- **平台差异**：路径分隔符与 .. 检查顺序（Windows 先转 \ 再查 ..）；两平台 MIME/index/404/403 相同。
- **验收**：HARN#40-47（index/html、403、404、8 种 MIME、query、20 KB 流式、/ws 无头→404）；COVR 行覆盖（含大文件多次 fread）。
- **依据**：PLUG:614-640；MACREP。

### REQ-PLUG-038 MIME 类型表

- **行为**：按 §2.7 精确输出 Content-Type；扩展名大小写不敏感；无扩展名/未知 → application/octet-stream。
- **触发/前置**：REQ-PLUG-037 成功打开文件。
- **错误/边界/降级**：路径中最后一段的最后一个 . 为后缀（a.b.css→css）。
- **平台差异**：strcasecmp/_stricmp。
- **验收**：HARN#44（8/8 扩展名）；COVR 行覆盖（mime 所有分支）。
- **依据**：PLUG:600-612,236-243。

### REQ-PLUG-039 HTTP 请求解析、方法与 URL 规则

- **行为**：
  1. client 线程最多读 4095 字节，直到出现 \r\n\r\n、EOF 或缓冲满；缓冲未满前不处理。
  2. URL 用 sscanf(req, "GET %299s", url) 从请求行提取，默认 /；因此**非 GET 方法**（POST/PUT…）的请求会按 / 静态 index 处理，不返回 405。
  3. 路由判定顺序：URL 前缀 /ws（3 字符）**且**请求含 Sec-WebSocket-Key: → WS；否则前缀 /state（6 字符）→ state；否则静态文件。前缀匹配意味着 /wsfoo（带 key）也被当 WS、/stateXYZ 也返回 state。
  4. 只处理一次请求（Connection: close）。
- **触发/前置**：任意 TCP 连接。
- **错误/边界/降级**：请求无终止符（EOF/超时）时按已读内容尽力处理（url 可解析则正常响应，否则静态 index）；超大请求截断到 4095 字节；HTTP/1.0/1.1 差异忽略；无 keep-alive/chunked 请求体支持。
- **平台差异**：无（URL 缓冲/截断同）。
- **验收**：HARN#73-74（部分请求 EOF 处理）、#47（/ws 无头→静态 404）、#48（/state?query）、#45（静态 query 剥离）；COVR 行覆盖。
- **依据**：PLUG:675-712,681-683,701。

### REQ-PLUG-040 语义输入设备注册字段

- **行为**：按 §2.8.1 注册设备：name ats_codriver、display_name ATS Co Driver、type semantical、53 个 bool inputs（name=display_name=mix）、回调 on_input；返回 register_device 结果映射（ok→0，其它→-7）。
- **触发/前置**：input init 成功版本。
- **错误/边界/降级**：display_name 不得含 -（游戏会拒绝，导致按钮不可用：MACREP/PLUG 注释）；name 必须唯一且 [a-z0-9_]；input count 1..400。
- **平台差异**：无。
- **验收**：HARN#77-84（版本/注册/类型/名称字符集/53/唯一/bool/包含关键 mix）、#119-120（失败映射）；COVR 行覆盖。
- **依据**：PLUG:856-871；SDK input_device.h。

### REQ-PLUG-041 53 mix 名称表与顺序

- **行为**：53 个 mix 名称与顺序必须严格等于 §2.8.2 表（index 0..52）；input_index 即该顺序；设备 inputs 顺序即该表顺序。
- **触发/前置**：input init；REQ-PLUG-034 解析命中。
- **错误/边界/降级**：新增/删除 mix 会改变 input_index —— 属于不兼容变更，需同步更新 LAUN 的 PLUGIN_MIXES 与 WEB；名称大小写敏感。
- **平台差异**：无。
- **验收**：HARN#82-84（53 个、唯一、light/activate/radioup 存在）；`TRACEABILITY-PLUG.md` §2 逐项映射。
- **依据**：PLUG:424-434,861-862；LAUN:119-173。

### REQ-PLUG-042 53 mix 语义与 hold 策略

- **行为**：每个 mix 的语义见 §2.8.2；hold 语义：短按驱动切换类动作（engine/light/wipers…），长按驱动“按住生效”类动作（车窗、activate 加油/睡觉）。插件只负责把“按下 hold 毫秒”翻译为游戏的 bool 输入，不感知动作语义。
- **触发/前置**：press 命令（REQ-PLUG-034）。
- **错误/边界/降级**：未使用的 mix 也可以被 press（插件不校验用途）；未知语义依赖游戏绑定（REQ-PLUG-081）；hold 上限 6000 ms，超长按住需客户端重复发送（WEB 用 5.5 s 重叠发送实现 9 s 关窗）。
- **平台差异**：无。
- **验收**：HARN#89-95（light 200 ms press/release 时序）、#96-100（缺省/上限）、#130-133（日志）；WEB/SRV 的真实用法见 REQ-PLUG-080/082。
- **依据**：PLUG:435-441,443-473；WEB:849-864；SRV:2741-2815。

### REQ-PLUG-043 输入设备的激活/重复注册/错误

- **行为**：设备仅在 active 时被游戏轮询（插件不实现 active callback）；first_after_activation 时对当前状态强制上报一次以同步游戏端；input init 的重入由游戏/SDK 控制（shutdown 后重新 init 必须成功并重新注册设备）。
- **触发/前置**：设备激活/停用；SDK reload 循环。
- **错误/边界/降级**：register_device 返回 already_registered 等错误时 init 返回 -7（当前实现）；设备未激活时按住动作是否推进由游戏帧驱动（仍未激活则不会上报）。
- **平台差异**：无。
- **验收**：HARN#116-120（shutdown 后 re-init 成功、失败映射）；COVR 行覆盖（first_after_activation 分支）。
- **依据**：PLUG:456-473,856-873；SDK input_device.h。

### REQ-PLUG-050 plugin.log 行格式与时间戳

- **行为**：每行 = 本地时间前缀 + 消息 + \n；POSIX 前缀 `%02d:%02d:%02d.%03ld `（CLOCK_REALTIME → localtime_r），Windows `%02d:%02d:%02d.%03d `（GetLocalTime）；每行写后 flush。
- **触发/前置**：任意日志调用且日志文件已打开。
- **错误/边界/降级**：本地时区/DST 由系统决定；毫秒 3 位；单行消息不截断。
- **平台差异**：时间源不同（见上），格式宽度一致。
- **验收**：HARN#123-135（日志存在且包含各关键行）；MACREP 实测日志样例；HARN-mode home-*（日志路径变体）。
- **依据**：PLUG:212-225；MACREP。

### REQ-PLUG-051 用户数据根解析

- **行为**：见 §2.9.1 优先级与路径；root/logs 递归创建（POSIX `mkdir -p`），Windows 两层 CreateDirectoryA；日志文件 `<root>/logs/plugin.log`；静态根 `<root>/web`。
- **触发/前置**：进程首次 init（REQ-PLUG-006）。
- **错误/边界/降级**：`CODRIVER_HOME` 为空串视为未设置；`HOME` 为空/未设置时 POSIX 使用相对路径 `./Library/Application Support/ATS Co-Driver`；目录创建失败不阻断（日志可能失败）。
- **平台差异**：Windows `%LOCALAPPDATA%` + `ATS Co-Driver`；POSIX 见 §2.9.1。
- **验收**：HARN#123（默认 CODRIVER_HOME 下的日志）；HARN-mode home-fallback#5-10（HOME 回退根）；HARN-mode home-unset#5-10（HOME 未设置相对根）；MACREP 真实默认路径实测。
- **依据**：PLUG:798-826,121-142。

### REQ-PLUG-052 日志行清单

- **行为**：必须实现 §2.9.2 全部日志行（消息逐字），触发条件与字段如表中；不得新增会误导的“成功”消息（除已知 CLEANUP-01 的 ready 误报需按 P2 决策处理）。
- **触发/前置**：对应行为发生。
- **错误/边界/降级**：日志打开失败时全部省略；channel/线程/bind 失败行必须可用于诊断（P2 要求保留可观测性）。
- **平台差异**：无（消息相同）。
- **验收**：HARN#124-135 逐行断言（load/init/config/gameplay/snap/input register/press/unknown/default hold/clamp/shutdown/unloaded）；#112-113（bind/channel 失败行）。
- **依据**：PLUG:825,835,777,763,774,778-779,843,379,390,401,450,453,691,699,754,852,869,873,878,887。

### REQ-PLUG-053 日志不可用时的降级

- **行为**：`fopen` 失败 → `g_log=NULL`，`log_line` 立即返回；插件其它功能（注册/服务器/输入）不受影响。
- **触发/前置**：root 不可写、磁盘满、权限不足。
- **错误/边界/降级**：无告警输出（游戏日志也无消息）；P2 记录为可观测性风险。
- **平台差异**：无。
- **验收**：COVR 行覆盖（`if (!g_log) return;`）；HARN 未覆盖该分支（不可写路径无法在共享环境稳定模拟，记录为 region 缺口，见 TRACEABILITY §3）。
- **依据**：PLUG:207-214。

### REQ-PLUG-060 SIGPIPE/信号安全

- **行为**：POSIX：每个 accepted socket 设置 `SO_NOSIGPIPE`；send/recv 遇 EINTR 重试；客户端 RST/关闭时发送失败只导致该 worker 退出，**进程不得因 SIGPIPE 终止**（即使 SIGPIPE 处于默认处置）。插件不安装信号处理器。
- **触发/前置**：客户端任意时刻断开（含 RST）；游戏进程信号环境未知。
- **错误/边界/降级**：无 SO_NOSIGPIPE 的平台（Linux）当前 fallback 直接 return true 且 send 未用 MSG_NOSIGNAL（CLEANUP-07，P6 必须补）。
- **平台差异**：POSIX setsockopt SO_NOSIGPIPE；Windows 无 SIGPIPE 概念。
- **验收**：HARN#55（SIGPIPE 默认处置下 RST 后进程存活且 /state 正常）；COVR 行覆盖；MACREP。
- **依据**：PLUG:120-132,550-563,566-577。

### REQ-PLUG-061 POSIX 移植层行为等价

- **行为**：POSIX 实现必须与 Windows 原实现**协议与行为字节级等价**：相同的 43 channel/4 event、相同 configuration JSON 规则、相同 20 事件上限、相同 53 mix/hold 规则、相同 /state JSON 形状、相同 WS 握手/帧、相同静态文件服务、相同日志行格式。平台差异只在实现机制（socket/thread/lock/time/path）与日志时间源。
- **触发/前置**：macOS 构建。
- **错误/边界/降级**：POSIX 额外健壮性（socket 超时/客户端注册表/线程排空/监听超时）不得改变外部可观察协议；EINTR 重试不得丢帧/丢请求。
- **平台差异**：见 REQ-PLUG-062 清单。
- **验收**：HARN 全部 135 项按 Windows 语义设计并通过；WP9 行覆盖 100%；MACREP 真实游戏实测（/state/日志/游戏加载）。
- **依据**：PLUG 全文；MACREP “Windows API → macOS/POSIX replacement” 表。

### REQ-PLUG-062 Windows 实现差异清单与等价要求

- **行为**：所有 Windows 专有实现必须在 `#ifdef _WIN32` 内，POSIX 构建不编译；两平台外部行为等价。差异清单（共 64 个物理行，WP9 §5.1 行号区间：19-23、58、67-93、173、184-187、216-217、230、239、554、570、618-623、647、720、765、790、804-808、876-880）：
  1. socket 类型 `SOCKET/INVALID_SOCKET/closesocket/WSAGetLastError`；`WSAStartup/WSACleanup`。
  2. 线程 `CreateThread/CloseHandle`；锁 `CRITICAL_SECTION`；原子 `Interlocked*`；时间 `GetTickCount64/Sleep/GetLocalTime`。
  3. 路径/字符串 `MAX_PATH`、`_strdup`、`_stricmp`、`SHGetFolderPathA(CSIDL_LOCAL_APPDATA)`、`CreateDirectoryA`、`serve_file` 的 `\` 拼接。
  4. 运行时 `select(0,...)`、`MSG_WAITALL` 语义（POSIX 用显式循环）、`accept` 错误直接 break、listen socket 无 SO_RCVTIMEO、socket 超时 no-op、`SO_REUSEADDR BOOL`、无客户端注册表、`DllMain(DLL_PROCESS_DETACH)` 卸载。
- **触发/前置**：Windows 构建/运行；POSIX 构建必须预处理掉。
- **错误/边界/降级**：Windows 无 SO_NOSIGPIPE（不需要）；Windows accept 错误即退出 accept 线程（与 POSIX 重试不同）。
- **平台差异**：本 REQ 即差异清单本身。
- **验收**：P1 无法在 macOS 执行 Windows 分支（WP9 豁免，P6 CI Windows 执行）；POSIX 构建的 64 行不计入行覆盖分母；P6 需 Windows harness + llvm-cov 复测。
- **依据**：PLUG:18-155,172-176,183-193,215-242,553-577,617-651,708-741,764-793,803-808,875-889；WP9 §5.1；MACREP 替换表。

### REQ-PLUG-063 Linux 构建可行性与跨平台风险

- **行为**：POSIX 分支理论上可在 Linux 编译（BSD socket/pthread/clock_gettime 兼容）；但 ① socket_nosigpipe 在无 SO_NOSIGPIPE 时只 return true（SIGPIPE 风险）；② 代码注释明确“we never build for those here”。P6 若要求 Linux 支持，必须先修复 ① 并加入 Linux CI。
- **触发/前置**：P6 跨平台阶段。
- **错误/边界/降级**：当前契约只承诺 Windows + macOS；Linux 未验证、不承诺。
- **平台差异**：见 REQ-PLUG-060/062。
- **验收**：P1 无；P6 CI Linux 构建 + REQ-PLUG-060 回归测试（含 SIGPIPE 场景）。
- **依据**：PLUG:120-132 注释；WP9 §5.2。

### REQ-PLUG-070 构建产物与导出符号检查

- **行为**：产出动态库：Windows `build/out/ats_codriver.dll`（x64）、macOS `build/out/ats_codriver.dylib`（x86_64，游戏在 Rosetta 下加载）；仅 4 个导出符号可见；其余符号隐藏；不得有未解析符号。
- **触发/前置**：发布/CI 构建。
- **错误/边界/降级**：macOS 构建命令/参数见 §2.10；harness 单独构建（非产品产物）；架构错误会导致游戏拒绝加载。
- **平台差异**：Windows 工具链见 §7 Q6（仓库无脚本，仅消费 build/out 产物）。
- **验收**：P1-WP9 已完成（COVR 构建 + nm/file 检查见 WP9/MACREP）；CI 建议加 `nm -gU` 断言。
- **依据**：Makefile；BUILD:9,83；MACREP “Artifact inspection”；WP9 §3。

### REQ-PLUG-071 macOS 签名/quarantine 后处理

- **行为**：构建产物 ad-hoc 签名（`codesign -f -s -`）且清除 quarantine（`xattr -d com.apple.quarantine`，失败容忍）；安装副本同样后处理（REQ-PLUG-072）。游戏端依赖其 `disable-library-validation` entitlement 加载 ad-hoc 签名库。
- **触发/前置**：构建（Makefile）与 launcher 安装（PLAT）。
- **错误/边界/降级**：xattr 失败（无属性）可忽略；codesign 失败仅记日志、不阻断安装（可能被游戏拒绝 → 用户可见故障，需提示）。
- **平台差异**：macOS only；Windows 无签名要求（P6 记录 Defender/SmartScreen 提示风险）。
- **验收**：MACREP codesign -dv/--verify 实测；WP6 launcher-plugin 测试。
- **依据**：Makefile；PLAT:171-190；MACREP。

### REQ-PLUG-072 安装目录与幂等安装

- **行为**：见 §2.10：按平台计算安装目录；若目标存在且 sha256 与安装源一致 → 不复制、记录路径、返回 “Already installed”；否则 mkdir -p + copy + macOS 后处理 + 记录到 plugin-paths.txt。
- **触发/前置**：launcher 启动流程 `plugin` 步骤（LAUN:83,228-298）；安装源 = 应用包内 plugin 目录。
- **错误/边界/降级**：复制失败错误码处理：EBUSY → 警告“游戏正在运行”；EPERM/EACCES → Windows 尝试 UAC 提权复制、macOS 提示 App Management 权限；其它 → 失败并显示路径。
- **平台差异**：安装目录/权限提示/提权方式不同（见 §2.10/§2.11）。
- **验收**：P1-WP6 launcher-plugin 测试（安装/幂等/大写路径去重/失败）；WP6 报告；本章节契约与其一致。
- **依据**：LAUN:47,215-298；PLAT:150-195。

### REQ-PLUG-073 安装后处理失败与升级处理

- **行为**：升级 = 内容 hash 不同则覆盖复制；覆盖失败按 §2.11 分类提示；游戏运行时覆盖可能失败（EBUSY）→ 提示关闭游戏后重试；macOS 每次复制后重新 quarantine 清理 + 签名（不要假设复制保留签名）。
- **触发/前置**：插件版本升级/游戏更新后文件差异。
- **错误/边界/降级**：无法自动修复时给出人工复制路径提示（LAUN 文案）；不得静默成功。
- **平台差异**：见 LAUN 文案。
- **验收**：WP6 launcher-plugin 测试覆盖部分分支；P2 建议补充“hash 不同 → 覆盖”用例（见 TRACEABILITY §3 缺口）。
- **依据**：LAUN:234-298；PLAT:176-190。

### REQ-PLUG-074 卸载与 plugin-paths.txt

- **行为**：每次安装（含幂等命中）把绝对路径追加到 plugin-paths.txt（去重、大小写不敏感；POSIX 换行 LF、Windows CRLF）。卸载器读取该文件逐项删除；文件缺失时回退删除常规安装路径；只删除名为 ats_codriver.dll 的文件（Windows installer 安全约束）。
- **触发/前置**：launcher 安装；用户运行卸载器。
- **错误/边界/降级**：文件记录不存在/路径失效时忽略；不得删除非插件文件。
- **平台差异**：换行与卸载器实现不同。
- **验收**：WP6 launcher-plugin 测试（plugin-paths 内容/去重/异常）；卸载脚本由 P1-WP10 build smoke 覆盖语法/行为。
- **依据**：LAUN:215-226；PLAT:192-195；build/macos/uninstall.command:52-57；build/installer.iss:88-96。

### REQ-PLUG-080 与 Co-Driver 服务端的契约

- **行为**：SRV 作为 WS 客户端连接 `ws://127.0.0.1:25555/ws`（无自定义头/Origin）；对每条 text 消息整体 `JSON.parse` 为 Telemetry 状态（game/paused/ch/cfg/events），解析失败忽略；连接关闭后每 2000 ms 重连；SRV 通过同一连接发送 press 命令（格式见 REQ-PLUG-034，SRV 侧把 hold 夹在 0..6000 并省略 0）。SRV 使用的字段（稳定契约）：
  - ch：game.time、local.scale、rest.stop、truck.world.placement、truck.speed、engine/displayed gear、cruise_control、effective.*、parking/燃油/温度/电压/灯/雨刷/磨损/odometer/navigation.*、job.cargo.damage 等（完整清单见 SRV grep；P2 评审时固化必需子集）。
  - cfg：truck fuel.capacity；car_job（非空优先）或 job 的 cargo/cargo.id/source.city(.id)/source.company(.id)/destination.city(.id)/destination.company(.id)/income/planned_distance.km/cargo.mass/delivery.time/job.market 或 car_job.market/is.special.job。
  - events：最近 5 条（SRV `tel.events.slice(-5)`）。
  - paused/game 透传给仪表盘。
- **触发/前置**：SRV 启动时连接；游戏运行期间。
- **错误/边界/降级**：插件不在线时 SRV 持续重连；插件重启后 SRV 无需改动；插件推送频率由插件决定（~60 Hz），SRV 不做背压。
- **平台差异**：无。
- **验收**：插件侧 HARN#49-55（推流语义）；SRV 侧 P1-WP7 测试在 REQ-TEL 追踪；本域只保证线上格式。
- **依据**：SRV:66,608-646,648-665,1849-1893,2295-2345,2741-2745,2832-2860。

### REQ-PLUG-081 与 controls.sii semantical 绑定的依赖

- **行为**：游戏只会把 semantical 设备的输入送入“绑定表达式含 semantical.<mix>?”的控制项。因此插件输入生效的前置条件：launcher 在游戏关闭时修补所有 profile 的 controls.sii（macOS 还有 controls_osx.sii），对 53 个 PLUGIN_MIXES 中缺绑定者追加 竖线 + `semantical.<mix>?0`；首次修改前备份 `<file>.codriver-backup`；游戏运行中跳过。
- **触发/前置**：launcher 启动（游戏目录已发现、游戏未运行）。
- **错误/边界/降级**：文件非 SiiNunit 文本 → 跳过不动；无 profile 目录 → 静默；修补失败不应阻断启动（P2 明确）。
- **平台差异**：macOS 两个 controls 文件名；Windows 一个。
- **验收**：P1-WP6 launcher 测试（controls 修补用例）；本域只登记依赖（REQ-LAUNCH 拥有实现细节）。
- **依据**：LAUN:106-210；PLAT:221-236；MACREP。

### REQ-PLUG-082 与 WEB 仪表盘的 press 契约（经 SRV）

- **行为**：WEB 不直连插件；WEB 通过 SRV 的 WS 发 `{"press":"<mix>","hold":<ms>}` 或 `{"action":"engine"|"refuel"}`；SRV 把 press 转发为插件 WS 帧（hold 夹取 0..6000 后省略 0），engine/refuel 由 SRV 编排成多次 press（含 activate hold=1500 循环、engine/engineelect/ignitionstrt）。插件的契约只有 REQ-PLUG-034 的 press/hold。
- **触发/前置**：用户在仪表盘点按钮。
- **错误/边界/降级**：WEB 侧对“按住”动作自行多次发送（5.5 s 重叠）以突破 6000 ms 上限；WEB 对收音机等游戏不回报的状态自行保存。
- **平台差异**：无。
- **验收**：WEB 侧 P1-WP8 测试；插件侧 HARN#85-100；SRV 侧 WP7。
- **依据**：WEB:849-897；SRV:2741-2815,2832-2860。

### REQ-PLUG-090 网络暴露面（仅环回）

- **行为**：监听地址必须是 IPv4 环回 127.0.0.1（`INADDR_LOOPBACK`），不得绑定 0.0.0.0/:: 或其它接口；端口固定 25555。
- **触发/前置**：server 启动。
- **错误/边界/降级**：无配置项可改变暴露面（P2 记录为安全设计）；局域网访问必须经 SRV（REQ-UIAPI）。**测试例外（P1-019）**：CODRIVER_PLUGIN_WS/CODRIVER_TEST_MODE 属测试注入，不改变插件监听地址/端口；不得为测试放宽至非环回。
- **平台差异**：无。
- **验收**：HARN 无法直接断言 bind 地址，但用 lsof/网络观测可验证（P2/P6 建议加检查）；MACREP 真实运行观测为 127.0.0.1。
- **依据**：PLUG:772；MACREP 真实运行观测。

### REQ-PLUG-091 本地信任边界与鉴权缺失

- **行为**：插件无鉴权/授权、无 TLS、无 Origin/Sec-WebSocket-Version 校验：任何本机进程（以及能发起本机 ws:// 的本地页面）都可读遥测、发 press。这是**有意的本机信任模型**（PC 上只服务本机 SRV），必须在 P2 明确记录并由 P6 评估。
- **触发/前置**：本机任意客户端连接。
- **错误/边界/降级**：不引入密码/令牌；不得监听非环回地址（REQ-PLUG-090）；Origin 校验当前不存在（CLEANUP-04 候选：可加强）。
- **平台差异**：无。
- **验收**：HARN#49（任意合法 key 均接受）、#85-100；P2 评审记录风险接受/拒绝。
- **依据**：PLUG:681-690,772；REQ-PLUG-090。

### REQ-PLUG-092 静态文件路径受限

- **行为**：静态文件只从 `<root>/web` 提供；URL 含子串 `..` → 403；路径拼接 = web 根 + url；`/` 映射 index.html。
- **触发/前置**：静态请求。
- **错误/边界/降级**：仅字符串 `..` 检查，不解析规范化路径、不检查符号链接：若 `<root>/web` 内存在指向外部的符号链接，插件会跟随（本机信任模型下可接受，P2 记录；CLEANUP 候选）。
- **平台差异**：Windows 先转 `\` 再查 `..`；POSIX 直接查（两者等价）。
- **验收**：HARN#42（/../secret → 403）、#40-47（正常静态）；COVR 行覆盖。
- **依据**：PLUG:614-640。

### REQ-PLUG-093 性能/资源上限与可观测性

- **行为**：~60 Hz × 每客户端 state 构建与发送；单客户端帧可达数十 KB；硬上限：43 channels、24 configs、20 events、53 inputs、4096 B 客户端帧、64 客户端登记、5 s socket 超时、1.5 s shutdown 排空；1 Hz snap 日志仅用于诊断。
- **触发/前置**：正常运行/压力。
- **错误/边界/降级**：无客户端数硬上限（线程数受系统资源限制）；configuration/事件属性无大小上限（CLEANUP-03）；日志无轮转（单文件、每次进程启动截断）。
- **平台差异**：无。
- **验收**：HARN#54（帧率）、#52（大帧）、#76（EMFILE 恢复）、HARN-mode spawn-failure（线程上限行为）；WP9 §3；P6 建议加性能基准（REQ-NFR）。
- **依据**：PLUG:518-598,642-756；WP9。

---

## 5. REQ-CLEANUP / REQ-BUG 候选（来自 WP9 发现的缺陷/风险）

> 这些**不是**当前行为的验收要求，而是 P2 评审需要决定“修复/保持/放弃”的候选。若决定修复，P4 Go 实现按修复后行为；P1 不改产品源码。
> 分类约定：用户可感知/误导性 → BUG 候选；健壮性/性能/可维护性 → CLEANUP 候选。

### REQ-PLUG-CLEANUP-01 “telemetry ready”在 server 启动失败时误报（BUG 候选）

- **现状**：server bind/socket 失败时，init 仍通过 game.log 报 `[ATS Co-Driver] telemetry ready (port 25555…)`（PLUG:846 无条件执行）。
- **证据**：WP9 bind-failure 测试——plugin.log 有 `server: cannot listen on port 25555`，同时 fake 游戏日志收到 ready（HARN#109-114）。
- **影响**：用户/游戏日志显示“就绪”，但仪表盘实际连不上；排障困难。
- **建议**：仅当监听成功（g_running 且 g_listen 有效）后发送 ready；或发送带状态的消息。P2 决策后写入正式 REQ。

### REQ-PLUG-CLEANUP-02 client 线程 spawn 失败无日志

- **现状**：accept 成功但 `spawn_thread(client_thread)` 失败时，关闭连接且**无日志**（PLUG:736-741）。
- **证据**：WP9 spawn-failure 模式（线程槽耗尽）——连接被静默丢弃，plugin.log 无记录。
- **影响**：极端资源耗尽时难以诊断；客户端表现为无故断开。
- **建议**：加 `log_line("server: cannot start client thread")`。

### REQ-PLUG-CLEANUP-03 configuration 属性/事件属性/帧大小无上限

- **现状**：cfg 保存任意大小 JSON 并在每次 state 构建时持锁嵌入（PLUG:322-327,405-420）；事件属性同样无上限。
- **证据**：WP9 用 70 KB 字符串属性 → 每帧 state 70 925 B（HARN#38/#52），仍正确工作。
- **影响**：内存/带宽/锁竞争放大；异常 Mod/SDK 值可拖慢游戏线程（state 构建持锁）。
- **建议**：设属性/单帧大小上限并截断或丢弃；P6 评估。

### REQ-PLUG-CLEANUP-04 WS 宽松解析与 4 KiB 上限

- **现状**：接受未 mask 客户端帧、不校验 Sec-WebSocket-Version、不校验 Origin、入站帧 >4096 B 或 64-bit 长度直接断开（不发 close 帧）、不支持分片（PLUG:642-673）。
- **影响**：仅本机 SRV 使用，实际风险低；与 RFC 6455 有偏差，未来第三方客户端可能踩坑。
- **建议**：P2 明确“宽松兼容”为契约或收敛到 RFC；P6 若强化需同步 SRV。

### REQ-PLUG-CLEANUP-05 静态 URL 250 字符静默截断

- **现状**：rel[260]、j<250 截断（PLUG:616-626）；超长 URL 可能静默映射到错误文件。
- **影响**：静态资源名通常 <250，风险低；P6 可改为 400/414 响应。

### REQ-PLUG-CLEANUP-06 POSIX 客户端注册表 64 上限

- **现状**：PLUG:525-548 只登记前 64 个 socket；>64 并发客户端的 worker 不能在 shutdown 时被主动唤醒，只能等 5 s socket 超时；stop_server 的 1500 ms 排空可能先返回。
- **影响**：仅本机仪表盘，实际概率低；P4 Go 版建议改用受控 worker 池/连接上限。

### REQ-PLUG-CLEANUP-07 Linux 无 SO_NOSIGPIPE 的 SIGPIPE 风险

- **现状**：PLUG:120-132 POSIX 分支在无 `SO_NOSIGPIPE` 的平台直接 return true，send 未用 `MSG_NOSIGNAL`。
- **影响**：Linux 构建（P6 若支持）在客户端断开时可能 SIGPIPE 终止游戏进程 → 严重；P6 前必须修复（setsockopt 不可用则 send 用 MSG_NOSIGNAL）。
- **建议**：P6 需求强制；P6 CI Linux 加 RST 回归。

### REQ-PLUG-CLEANUP-08 “HTTP /input”契约命名修正

- **现状**：任务卡描述“HTTP /input 协议”，实际插件无该端点（press 走 WS）。
- **影响**：接口文档/需求若沿用错误命名会导致实现/测试对不上。
- **建议**：P2 接口文档统一命名 `ws:/ws 入站文本帧 press 命令`；不新增 HTTP /input（除非产品明确要求）。

---

## 6. 算法/格式规格（P3/P4 必须逐公式实现）

### 6.1 WS accept 计算（SHA-1 + Base64）

1. `s = key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"`（ASCII）。
2. SHA-1(s) → 20 字节（标准 SHA-1：5 个 32 位字初始值 0x67452301/0xEFCDAB89/0x98BADCFE/0x10325476/0xC3D2E1F0，填充 0x80 + 长度大端 64 位，80 轮 4 段常量 0x5A827999/0x6ED9EBA1/0x8F1BBCDC/0xCA62C1D6，大端输出）。
3. Base64 标准字母表 `A-Za-z0-9+/`，按 3 字节一组输出 4 字符，末组补 `=`（20 字节 → 28 字符，末尾 1 个 `=`）。
4. 必须与 RFC 6455 样例逐字节一致：key `dGhlIHNhbXBsZSBub25jZQ==` → accept `s3pPLMBiTxaQ9kYGzzhZRbK+xOo=`（HARN#49）。
- 参考实现：PLUG:475-516；P4 Go 版可用 crypto/sha1 + encoding/base64，但必须用 P3 固定样例对照（含随机 key + 独立 sha1sum/base64 交叉验证）。

### 6.2 字符串 JSON 转义（addjs）

对每个字节 c：

- c == `"` 或 `\` → 输出 `\` + c；
- c < 0x20 → 输出 `\u%04x`（小写十六进制、4 位补零；换行 0x0A → `\u000a`）；
- 其它（含 ≥0x80 的 UTF-8 字节）原样输出；不转义 `/`（因为路径不是 JSON 字符串场景）。
- 不使用 `\b/\f/\n/\r/\t` 短形式（统一 `\u00XX`）。
- 参考实现：PLUG:267；验收 HARN#36。

### 6.3 数值格式化（C printf / C locale）

见 §2.4。P4 Go 版需实现等价格式化（Go fmt 与 C printf 在 %g/%f 的尾零、指数阈值上有差异），必须按“C 语义”并配合 P3 黄金样本：`1450.5→1450`、`22.5→22.5`、`29.06→29.06`、`0.05→0.05`、`1234.5→?`（实测 snap 显示 1234，需 P2/P3 用 C 程序生成 20+ 样本固化，避免猜）。

### 6.4 hold 时序状态机

``
press 命令到达（WS 线程）:
  hold = (raw==0 ? 120 : min(raw, 6000))
  g_hold_until[i] = now_ms() + hold        // 原子写；重复按下覆盖（延长/缩短）
每帧（游戏主线程，可多次调用）:
  if first_in_frame: idx = 0
  now = now_ms()
  while idx < 53:
     i = idx++
     down = (g_hold_until[i] > now)
     if down != last[i] or first_after_activation:
         last[i] = down
         emit event(i, down)      // 一次一个；下一帧从 0 重扫
         return ok
  return not_found
``

- 验收 HARN#89-100；hold 误差 ≤ 1 游戏帧（~16 ms）；到期时刻 == now 视为已释放（严格大于）。

### 6.5 state 构建流程（state_json）

``
lock
buf = "{\"game\":" + jstr(g_game) + ",\"paused\":" + (g_paused?"true":"false") + ",\"ch\":{"
first = true
for i in 0..42:                       // 固定注册顺序
   if !g_ch[i].has: continue
   if !first: buf += ","
   buf += jstr(g_ch[i].name) + ":" + value_json(g_ch[i].v)
buf += "},\"cfg\":{"
for i in 0..g_cfg_count-1:
   if i: buf += ","
   buf += jstr(g_cfg[i].id) + ":" + (g_cfg[i].json ? g_cfg[i].json : "{}")
buf += "},\"events\":["
if g_events: buf += g_events
buf += "]}"
unlock
``

- cfg JSON 在 configuration 事件时已渲染并缓存（state 构建时不重渲染）。
- 验收 HARN#17-39。

### 6.6 1 Hz snapshot 裁剪

``
state_json(b)
cut = strstr(b, ",\"cfg\"")
if cut: *cut = 0
log_line("snap %s}", b)
``

- 结果为合法 JSON：{"game":...,"paused":...,"ch":{...}}（**不含** cfg/events）。
- 每 1000 ms 一次（100 ms 分片睡眠以响应 shutdown；sleep 切片不改变 1 Hz 周期）。
- 验收 HARN#128（snap 行存在）、HARN#124-135（日志内容）；COVR 行覆盖。

### 6.7 客户端线程状态机（client_thread）

``
读请求（≤4095 B，直到 CRLFCRLF 或 EOF/超时）
url = sscanf("GET %299s") 或 "/"
if url 前缀 /ws 且请求含 "Sec-WebSocket-Key:":
     计算 accept；若发送 101 成功:
        log connected
        while g_running:
           if !ws_poll_incoming(s): break     // 帧解析/断开规则
           state_json(b)
           if !ws_send_text(s,b): break
           sleep 16ms
        log disconnected
else if url 前缀 /state:
       构造 state；发 200 json 响应
else:
       serve_file(s, url)
close socket（POSIX 先 client_unregister）
``

- 验收 HARN#40-76。

### 6.8 用户数据根解析（common_init）

``
#ifndef _WIN32
  if CODRIVER_HOME 非空: root = CODRIVER_HOME
  else:
      home = HOME 非空 ? HOME : "."
      root = home + "/Library/Application Support/ATS Co-Driver"
  mkdir_p(root); mkdir_p(root + "/logs")
  log = fopen(root + "/logs/plugin.log", "w")
#else
  SHGetFolderPathA(CSIDL_LOCAL_APPDATA) -> local
  root = local + "\ATS Co-Driver"
  CreateDirectoryA(root); CreateDirectoryA(root + "\logs")
  log = fopen(root + "\logs\plugin.log", "w")
#endif
``

- mkdir_p 对已存在目录返回成功（mkdir==0 || errno==EEXIST），逐级创建。
- 验收 HARN#123、HARN-mode home-fallback/home-unset。

### 6.9 安装后处理流程（launcher/platform）

``
installPlugin(gameDir):
  dst = pluginInstallPath(gameDir)     // 见 §1.5
  if exists(dst) && sha256(dst)==sha256(src):
      rememberPlugin(dst); return "Already installed"
  try:
      mkdir -p dirname(dst)
      copy(src, dst)
      if macOS:
          xattr -d com.apple.quarantine dst   (失败忽略)
          codesign -f -s - dst                (失败记日志)
      rememberPlugin(dst)                     // 追加 plugin-paths.txt（去重）
      return "Installed"
  catch:
      EBUSY -> warn 游戏运行中
      EPERM/EACCES -> Windows 提权重试（UAC）/ macOS 提示权限
      其它 -> fail
``

- 验收：P1-WP6 launcher-plugin 测试；本域登记契约。

### 6.10 与 SRV 的交互时序

``
SRV 启动 -> connectPlugin() -> WebSocket(ws://127.0.0.1:25555/ws)
  on open: pluginConnected=true
  on message: tel = JSON.parse(msg); onTelemetry(); sendPosition()
  on close: pluginConnected=false; setTimeout(connectPlugin, 2000)
  on error: 忽略（close 会重连）
用户操作 -> SRV pressPlugin(mix,hold) -> ws.send({press,hold?})
``

- 验收：SRV 侧 P1-WP7；插件侧 HARN#49-55,85-100。

---

## 7. 未决问题（P2 评审必须逐项结论）

| # | 问题 | 影响 | 建议 |
|---|---|---|---|
| Q1 | handbrake / quickpark / infotainment / navmap / cabinlight / parking_cams 的准确游戏语义未用真实 controls.sii 验证（§2.8.2 标 *） | 53 mix 语义表可能有个别偏差；P3 测试只能断言“名称存在/事件上报”，不能断言游戏内效果 | P2 用真实游戏 profile/controls.sii 与游戏内实测逐项确认；P5 回归用真实游戏 |
| Q2 | CLEANUP-01（ready 误报）是否修复 | 修复会改变日志可观察行为；P3/P4 期望值不同 | P2 决策：建议 P5 修复，P4 Go 实现按修复后行为、P3 测试用“监听成功才 ready” |
| Q3 | configuration/事件属性是否需要大小上限（CLEANUP-03） | 影响内存/性能/测试 fixture | P2 决策上限值（建议单属性 ≤64 KiB、单帧 ≤1 MiB，或明确不设限） |
| Q4 | WS 宽松解析（CLEANUP-04）是否收敛到 RFC 6455（mask 强制、Origin 校验、close 帧响应） | 第三方客户端兼容性 vs 本机安全 | P2 决策；若收敛需同步 SRV（当前 SRV 发送合法 masked 帧） |
| Q5 | ~~端口 25555 是否允许未来可配置~~ | **已关闭（P1-019）**：产品契约固定 25555；测试经 CODRIVER_PLUGIN_WS 注入 server 侧目标（TEST_MODE 门槛），不是插件端口配置；P6 如需可配置另立 ADR | P2 已裁定 |
| Q6 | Windows 插件构建链不在仓库（build.mjs 只复制 build/out/ats_codriver.dll；无 MSVC 工程/命令） | P6 CI Windows 覆盖率与三平台矩阵无法建立 | P2/P6 补 Windows 构建脚本（MSBuild/cl）或记录 ADR；P6 CI 建议用 clang-cl + Windows harness 复测 64 行 Windows 分支 |
| Q7 | 安装只在 launcher 启动时进行；游戏运行中复制失败仅提示 | 用户升级体验 | 与 REQ-LAUNCH 协调（是否要求关闭游戏后才能启动 launcher） |
| Q8 | /state 的 game 字符串格式 "<game_id> <major>.<minor>" 是否被 SRV/WEB 解析依赖（当前仅透传） | 契约变更风险 | P2 固化：仅透传、不解析；P3 断言格式 |
| Q9 | gameplay 事件 time 用单调毫秒（非 game.time）是否满足产品需求（WEB 是否展示时间） | 若展示会显示无意义数值 | 检查 WEB/SRV 对 events.time 的使用；若仅“最近事件”列表则保持，P4 照实现 |
| Q10 | Linux 是否纳入 P6 必须支持范围（CLEANUP-07 SIGPIPE 必补） | P6 工作量/CI | P6 范围决策 |
| Q11 | 静态文件符号链接跟随（REQ-PLUG-092）是否接受 | 本机信任模型下影响低 | P2 记录接受或加 realpath 检查 |
| Q12 | 真实游戏 /state.cfg 在 init 后出现多个空配置（substances/job/bus_job/car_job/controls/hshifter/truck/trailer/trailer.0 …）——是否为全部已知 id（SDK 15 个） | P3 的 cfg 顺序断言需以真实采样为黄金 | P2 用真实游戏采样一次完整配置事件序列并入库为 fixture |

---

## 8. 依据与源码索引

| 主题 | 源码/证据 | 测试/覆盖率 |
|---|---|---|
| 导出/版本/生命周期 | PLUG:57-61,796-889；SDK telemetry/input init 注释 | HARN#1-16,101-122 |
| 43 channels 注册/类型/flags | PLUG:274-320,841-844 | HARN#11-16 |
| 值渲染 | PLUG:260-270,330-348 | HARN#36,#17-25 |
| configuration/gameplay | PLUG:322-327,350-402 | HARN#28-31,36-39 |
| /state | PLUG:405-420 | HARN#17-39 |
| WS 握手/推流/解析 | PLUG:475-516,590-598,642-700 | HARN#32-33,49-76 |
| press/hold/输入时序 | PLUG:422-473,662-670 | HARN#63-64,85-100,130-133 |
| HTTP/静态/MIME | PLUG:600-640,675-712 | HARN#40-48,73-74 |
| 日志/root | PLUG:207-258,798-826 | HARN#121-135；HARN-mode home-* |
| 线程/锁/信号 | PLUG:157-203,518-598,714-794 | HARN#55,101-108；HARN-mode spawn-failure |
| Windows 差异 | PLUG 的 _WIN32 区间（WP9 §5.1） | P6 CI |
| 构建/安装 | Makefile；BUILD；PLAT:148-195；LAUN:47,115-298 | WP9 §3；WP6 测试 |
| SRV/WEB/controls 边界 | SRV:66,608-665,1849-1893,2295-2345,2741-2815；WEB:849-910；LAUN:106-210 | WP6/WP7/WP8 |
| 真实游戏证据 | MACREP（真实 /state、日志、加载、签名） | — |
| 覆盖率证据 | WP9（POSIX 行 100%，函数 100%；Windows 64 行豁免） | COVR --min-lines 100 |

## 9. 复跑/验收命令（P2/P3 交接）

``bash
# 1) P1 插件测试（默认契约 + 3 个覆盖模式；不改产品源码）
cd /Users/user_laptop/Workspace/ats-co-driver
src/plugin/test/coverage.sh --clean --min-lines 100 --show-missed

# 2) 默认 harness（非 coverage 构建，等价 make test 参数，临时目录）
cd src/plugin
clang++ -std=c++17 -O2 -Wall -Wextra -arch x86_64 -fvisibility=hidden -I sdk/include \
  -arch x86_64 -dynamiclib -pthread -o /tmp/wp9/ats_codriver.dylib codriver.cpp
clang++ -std=c++17 -O2 -Wall -Wextra -arch x86_64 -I sdk/include -o /tmp/wp9/codriver_harness test/harness.cpp
/tmp/wp9/codriver_harness /tmp/wp9/ats_codriver.dylib     # RESULT: 134 passed, 0 failed

# 3) 原 make 路径（会写 build/out，P2 验证用；要求游戏关闭、25555 空闲）
make -C src/plugin clean mac test
``

**P2/P3 交接约定**：P3 clean-room 测试按本文件“行为/错误/边界/验收”逐条实现；测试命名建议 `TestREQ_PLUG_xxx_<场景>`；每条 REQ 至少 1 个正例 + 1 个边界/错误例（无错误面的写回归样例）。P3 完成后把实际测试名回填 `TRACEABILITY-PLUG.md` §2。

