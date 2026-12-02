# P4 前置设计：Go server 实现设计

| 项目 | 值 |
|---|---|
| 状态 | **P4-prep 设计（proposal，待 lead 评审；不改代码）** |
| 编写 | 2026-12-03，app-server agent（P1-WP7 / P2-W3i server owner） |
| 目标 | 把 P2-W3i 的 TS server 重实现（src-next，3042 行，83 同步测试，coverage gate 100%）机械翻译为 Go，并给出包结构、并发模型、依赖替代、性能目标、接口/需求映射、P5 黑盒回归 harness、风险与实施顺序 |
| 输入依据 | 00-master-plan §2/§3/§5/§7、ADR-001/002/004/005/006/007/009/012、REQ-TEL/UIAPI/SUG/NAV/MAP/PLUG/PLAT/LAUNCH/NFR、`05-interfaces/server.ts`（57 声明/108 方法）+ INTERFACE-MAP-SERVER、`reports/wp-7-app-server.md`、`reports/p2-w3-server.md`、`06-go-design/cli-lifecycle.md`（D1–D13）、`06-go-design/build-system.md`（BS-01..14） |
| 交付物 | 本文件（设计）；P4 实施产出 `internal/...` Go 代码 + P5 harness；P5 按 §7 与 `p5-*regression-plan` 验收 |
| 读者 | lead、P3 clean-room 测试 owner、P4 实现者、P5/P7 执行者、CI/性能 owner |
| 范围 | **server 域**：进程内组合根（config/startup/runtime）、telemetry ingest、map/tiles、routing/replan、suggest/actions、voice director、dashboard HTTP/WS/static、controls 状态机、persistence；**不含** launcher/setup（`cli-lifecycle.md`）、build/打包（`build-system.md`）、parser/generator（各自设计文档）、web 前端行为（REQ-WEB） |
| 写作用域 | 仅本文件 |

## 0. 摘要与推荐决策

**推荐形态**：`ats-co-driver server` 子命令（`cli-lifecycle.md` D1/D2）内的 server 域按 **actor 风格单写者 + 有界队列** 组织；对外 HTTP/WS/文件契约逐字段保持（ADR-002），并发 route 语义按 ADR-007 修复语义（串行队列，禁止 200+旧/空 route），`pos.b`/`state.posBearing` 按 ADR-006 实现。P1/P2 已固化的死代码（bigint replacer、localShift、空线路防御）**不携带**；真实数据/防御分支按 ADR-012 在 Go 中保留并登记 P5/P3 验证（不复制 v8 ignore 注释）。

| ID | 决策点 | 推荐 | 备选/代价 | 状态 |
|---|---|---|---|---|
| SRV-01 | 进程/子命令位置 | server 逻辑作为单二进制 `internal` 库 + `server` 子命令；launcher 以自身路径 spawn | 独立 server 二进制：版本/签名/路径漂移 | 依赖 cli-lifecycle D1 |
| SRV-02 | 状态并发模型 | **单写者 actor**（core loop 持有全部可变状态）+ 命令/事件 channel；只读快照传递 | 细粒度 RWMutex：锁序/死锁/快照不一致风险 | 推荐 |
| SRV-03 | route 计算模型 | 专职 route goroutine + 串行队列（容量 0/1，合并语义按 ADR-007），每请求 completion channel | 在 core loop 内计算：10Hz 快照被 10–200ms 搜索阻塞（Node 同病，但 Go 有更好方案） | 推荐 |
| SRV-04 | 10Hz state / 60Hz pos | core loop 内 100ms ticker 生成快照；每次 plugin 帧生成 pos 消息（按 key 去重）；广播通过 hub 的 per-client 有界队列 | 每帧独立 goroutine：乱序/背压不可控 | 推荐 |
| SRV-05 | WS 库 | `github.com/coder/websocket`（context 感知、无额外依赖、支持双向）；插件侧与 dashboard 侧同库 | gorilla/websocket：成熟但 context/关闭语义需自封装；nhooyr 已并入 coder | 推荐（P4 spike 验证） |
| SRV-06 | 矢量瓦片：索引 | 移植 geojson-vt 算法到 `internal/server/tiles/vt`（MIT，约 1.2k 行），用 orb 几何类型；P5 用真实 GeoJSON 逐 zoom 黄金对照 | 现成 Go geojson-vt 库（无成熟/维护中选项）；orb 仅能编码不能索引 | 推荐（含 golden 测试） |
| SRV-07 | 矢量瓦片：编码 | 内置最小 vt-pbf（MVT v2）编码器，字段顺序/嵌入方式对齐 P5 基准；允许 P5 采用"解码后语义相等"为主、字节相等为 stretch | `orb/encoding/mvt`：方便但字节/层序不可控 | 推荐；P5 差异口径见 §7.4 |
| SRV-08 | QR SVG | `rsc.io/qr` 生成矩阵 + 自写 SVG serializer（border=2、#ffffff/#000000），保留 `?u=` 校验规则（只接受 IPv4 URL） | 目标只是可扫 + 参数校验；uqr 无字节契约 | 推荐；P5 解码 payload 对照 |
| SRV-09 | polyline 解码 | 内置 30 行实现（decode only），黄金向量 = P1 route JSON 的 steps.geometry | `twpayne/go-polyline` 可作交叉校验 | 推荐（零依赖） |
| SRV-10 | JSON 编解码 | 出站一律 **struct + 固定字段顺序**（匹配 P1 JSON.stringify 插入序）；入站用 struct/自定义 Unmarshal；大文件解析评估 `goccy/go-json`/streaming | 纯 encoding/json：慢（200MB parser JSON）；map 顺序随机导致 WS 输出不稳定 | 推荐（基准后定 decoder） |
| SRV-11 | 时钟/定时 | 抽象 `Clock`（Now/After/Ticker）；生产用真实时间，P3/P4 单测用 fake clock；P5 真实时间回放 + 容差 | 直接 time.Now：无法复现 4s/8s/5s/15min 阈值测试 | 推荐 |
| SRV-12 | TTS | `voice.Sink` 接口：pc(`platform.Speak`)/device(broadcast)/off；生产实现异步队列；P5 用 `CODRIVER_TEST_MODE`（或 fake `say/afplay` PATH）捕获短语 | 直接在 handler 里 spawn：阻塞/无法断言 | 推荐（P5 差异登记） |
| SRV-13 | 优雅关闭 | `context` 传播 + 5s 超时（cli-lifecycle D7）；关闭顺序：HTTP listener→WS hub→plugin client→ticker→route/tts/control workers→持久化 flush | P1 无信号处理 | 依赖 D7 批准 |
| SRV-14 | 性能门禁 | P4 基准测试（bench + pprof）进 CI；指标见 §5；P5 只做功能回归，不把性能抖动判回归 | 无基准：P6 无法量化 | 推荐 |
| SRV-15 | 死代码/防御分支 | 不实现 P1 豁免死代码（bigint replacer/localShift/空线路分支）；真实数据/平台防御保留并按 ADR-012 在 P3/P5 登记验证 | 机械翻译全部 TS：把已裁定死代码带进 Go，违反 REQ-CLEANUP | 推荐（需 P2/SRV 评审确认清单） |

## 1. 背景、输入与约束

### 1.1 server 域的实测规模与基线（P1/P2 证据）

| 事实 | 值 | 来源 |
|---|---|---|
| TS server 规模 | legacy 2,901 行 / src-next 3,042 行（含 ADR-012 注释） | `wp-7-app-server.md`、`p2-w3-server.md` |
| 对外面 | 23 个 HTTP 方法 + 12 类 WS server 消息 + 2 类 WS client 消息 + 静态/瓦片/sprites/MapLibre | INTERFACE-MAP-SERVER §2.1 |
| 依赖域 | navigation（generate-routes/graph-and-map/route-step-builder）、libs/map（constants/projections/prefabs/routing/point-rbush）、io、platform（TTS/路径） | server.ts imports；W3i 报告 |
| P1 覆盖 | lines/branches/functions 100%（按 lead 审核的 55 ignoreLines + 92 ignoreBranches） | `wp-7-app-server.md` §豁免 |
| P2-W3i 覆盖 | 同步 P1 WP7 14 文件/83 tests 全绿 + gate 100%（ADR-012 注释） | `p2-w3-server.md` §2 |
| 启动基线（本机，Node 23.9 + tsx，真实 map） | import→ready **4,621 ms**；日志"map data ready" **3 s**；RSS **952 MB** / heap 528 MB；100 次 /api/meta **35 ms** | 2026-12-03 实测（§5.1） |
| 路线计算基线 | 15–200 ms/路线（417 mi≈58 ms；1830 mi≈155–200 ms；同城 15 ms） | P1/P2 运行日志 |
| 地图数据规模 | graph 66,656 nodes / 571 service areas；geojson 65,914 features（44,139 road→12,041 merged lines）；50 cities / 21 countries / 7,629 action spots | P1/P2 启动日志 |
| 测试基线 | P1 WP7 128 s；P2-W3i 273 s（src-next navigation 实现差异，非 server 逻辑） | 报告 |
| 真实数据可用 | `~/Library/Application Support/ATS Co-Driver/map`（parser 270MB、gen 68MB）；plugin.log 449 真实遥测样本 | 02-baseline、session-172 |

### 1.2 设计约束

1. **clean-room（STATUS D5/ADR-005）**：P3/P4 在 `~/Workspace/ats-co-driver-golang` 独立仓库执行，只能读 `docs/requirements`、`docs/05-interfaces`、P1/P2 测试与 sealed assets；**不得读原 `src/packages`**。本设计的所有事实来自接口/需求/测试与已产出的 P4-prep 设计，不含 legacy 源码级细节依赖。
2. **线上契约冻结（ADR-002）**：HTTP 路径/方法/状态码/JSON 字段、WS 消息类型与字段、插件 `/state`+`/ws` 协议、用户数据目录与文件布局、静态资产 URL 不变；Go 内部命名可规范化。
3. **有意差异（必须登记 P5）**：ADR-006（pos.b/state.posBearing）、ADR-007（route 串行语义）、ADR-003（launcher setup，非本域）、cli-lifecycle D7/D8（优雅退出/单实例）在 P5 按"修复后行为"验收。
4. **平台（ADR-001）**：P4/P5 保真 Windows x64 + macOS arm64；Linux 由 P6，不用"Windows 回退"补丁实现 Linux。
5. **无 Node runtime**：Go 成品不携带 Node；server 不调用 esbuild/Node 工具（build-system BS-04）。
6. **可注入性（P5）**：插件 WS 地址、TTS、时钟、web/maplibre 目录、游戏用户目录必须可经 env/依赖注入替换；新增 env 只用于开发/测试，不改变默认行为（cli-lifecycle D10）。
7. **可机械翻译**：所有接口带 @req/@pure/@stateful；Go 包命名可改，类型/字段/方法语义必须一一对应（ADR-002/ADR-009）。

## 2. Go 包结构

### 2.1 目录树（clean-room 仓库）

```
cmd/ats-co-driver/            # 单二进制入口（子命令分派；见 cli-lifecycle D1/D2）
internal/
  version/                    # VERSION 注入（cli-lifecycle D12）
  app/
    server/                   # 本设计：server 组合根
      config.go               # ServerConfig：PROGRAM_DIR/HOME/MAP_DIR/GEOJSON/SPRITES/DATA_DIR/
                              #   MAPLIBRE_DIR/GAME_DOCS/PORT + env 覆盖（cli-lifecycle D10）
      startup.go              # Start(ctx) 相位：config→persistence→map→tiles→plugin→http/ws→ready
      runtime.go              # ServerRuntime：start/stop、status snapshot（INTERFACE-MAP-SERVER §1）
      wiring.go               # 依赖注入：telemetry/routing/suggest/voice/dashboard/controls/persistence
      errors.go               # ServerError/ServerErrorKind、500/启动失败映射
      metrics.go              # ServerMetricsSink（NFR-003）：计数/耗时/队列深度
    launcher/                 # 非本域（cli-lifecycle）
  server/
    telemetry/                # 插件桥 + ingest + 派生状态 + snapshot/pos 生成
      bridge.go               #   WS client、重连(2s)、帧 JSON 容错、press 发送
      ingest.go               #   Tel{Ch,Cfg,Events}、paused/event 窗口、管线阶段计时
      derived.go              #   truckState/truckLngLat/fuelPct/damageInfo/jobInfo/clock tz
      snapshot.go             #   10Hz DashboardState 组装（struct 固定字段序）
      position.go             #   pos 消息（p/b/h/v，去重 key）
      events.go               #   job 变化、needs 触发事件
    routing/
      model.go                #   Destination/ActiveRoute/Suggestion 等域类型
      plan.go                 #   waypoints/finalDest/jobDest/jobRouteOff、effectiveFinal、orderStops
      builder.go              #   legFrom/buildRoute（legs→line/steps/traffic/stopEnd/cum/physPerLine）
      queue.go                #   ADR-007 串行 replan 队列 + per-request completion
      progress.go             #   nearestOnLine/computeProgress/step index/缓存
      trip.go                 #   gameMinutesAlong/tripPlan/etaCal/calibrateEta
      delivery.go             #   deliveryTiming（窗口/ETA/spare/early/时区）
      rest.go                 #   restPlan（required/spare/wait）
      client.go               #   routeForClient/tripProgress/jobProgress
      events.go               #   arrival/stop reached/off-route/replan 触发器
    suggest/
      needs.go                #   checkNeeds（fuel/damage/restPlan/节流/quiet-after-stop）
      beststop.go             #   bestStop（route-aware detour 评分 / 无路线最近）
      suggest.go              #   suggest/accept/dismiss 生命周期 + 广播
      places.go               #   placeHere（prefab spawn/trigger 点 → Enter 提示）
      names.go                #   stopName/damage 文案
      voice_text.go           #   suggestion 语音模板（detail/detour 文案）
    voice/
      director.go             #   say/PC/device/off、队列对接
      timing.go               #   voiceTick：final/early/chained/5s 限流/spoken 去重
      phrases.go              #   spokenDistance/Sign/Turn/Lanes/ORD
      sink.go                 #   Sink 接口 + platform TTS 适配 + test sink
    dashboard/
      http.go                 #   23 个 HTTP 端点（net/http + 自写路由，保持 P1 行为）
      json.go                 #   JSON/错误体/头部/Content-Type/ETag/304/204
      static.go               #   静态文件/MIME/路径穿越 403/404、sprites、maplibre
      tiles.go                #   /tiles/z/x/y.pbf（cache/ETag/DLC 重建）
      ws.go                   #   hub：clients 集合、hello/state/pos 广播、press/action 分发
      client.go               #   per-client writer goroutine + 有界队列
      connect.go              #   /api/connect、/api/qr.svg、lanUrls
      api_rest.go             #   settings/favourites/search/job/route/suggest 端点
      api_misc.go             #   meta/cities/mapdlc/voices/voice-test
    controls/
      engine.go               #   两段式 engine 状态机（electrics→starter→ignition fallback）
      refuel.go               #   refuelFull（hold Enter 循环/停止/满/驶离/不涨油/240s）
      presses.go              #   press/hold clamp、action 分发
      state.go                #   busy/target 状态与超时（Clock 注入）
    persistence/
      settings.go             #   DEFAULT_SETTINGS + mergeDeep + 读写 + 广播
      favourites.go           #   列表 CRUD
      jobwindows.go           #   earliestByJob 映射
      atomic.go               #   temp+rename 原子写；损坏降级默认值
      schema.go               #   与 REQ/接口一致的字段表（json tag 固定）
    tiles/
      build.go                #   buildTileIndex/roadWidthMapM/guards/DLC
      merge.go                #   mergeRoadPieces（端点链接/分组/反转）
      vt/                     #   geojson-vt 等价：index/tile/transform/clip/simplify
      mvt/                    #   vt-pbf 等价编码器（MVT v2，确定性字段序）
      cache.go                #   4000 条上限 + 字节预算 LRU（SRV-14）
      etag.go                 #   mapdata 重建时 ETag 刷新
    plugin/                   #   插件协议常量/帧 schema（REQ-PLUG）——与 plugin 设计文档共享
    platform/                 #   平台能力接口（TTS/路径/UI/网络），实现来自 cli-lifecycle 设计
    web/                      #   embed 的静态资产（build-system BS-03；server 只读）
    geo/                      #   polyline、metres/haversine、projection 适配（map 域实现）
    mapdata/                  #   parser JSON schema + graph/map loader（REQ-MAP/REQ-PARSER）
    nav/                      #   导航域（REQ-NAV）：generate-routes/graph-and-map 等 Go 实现
    clock/                    #   Clock/Timer 抽象（SRV-11）
    log/                      #   slog 封装（时间戳/级别与 P1 日志格式近似）
    assets/                   #   sealed assets manifest（build-system BS-06）
pkg/                          # 仅稳定公共 API（P5 harness 复用：协议类型/client）
tests/p3/...                  # P3 clean-room 测试（本域按 REQ 映射）
```

> 说明：`internal/server/tiles/vt` 与 `mvt` 是实现细节，可合并为 `tiles/vt` 两个文件；`nav`/`mapdata`/`geo` 的最终包名以各自 P4-prep 设计为准，本设计只锁定 server 的调用边界（§6.1）。

### 2.2 包职责边界（依赖方向）

```
app/server  ──►  dashboard ──► telemetry/routing/suggest/voice/controls/persistence/tiles
    │                │                 │
    │                └──► tiles ──► mapdata/nav/geo
    ├──► telemetry ──► plugin (protocol) + clock
    ├──► routing ──► nav/mapdata/geo + clock
    ├──► suggest ──► routing + tiles(stops/DLC) + clock
    ├──► voice ──► nav(phrases input) + platform(TTS) + clock
    └──► controls ──► plugin bridge + clock
```

规则：
- **core 不直接读文件**（除 persistence/tiles 加载）；所有可变状态由 `app/server.core` 单写。
- `nav`/`mapdata` 只暴露纯函数/不可变数据；禁止持有 server 状态（便于 P3 单测与并行回归）。
- `platform` 是唯一允许 os/exec/网络接口/浏览器/音频的包（与 cli-lifecycle platform 设计一致）。
- `dashboard` 不计算业务，只做 HTTP/WS 编解码与转发到 core 命令。

## 3. 并发模型

### 3.1 总体结构（goroutine 图）

```
                    ┌────────────────────────── core loop (单写者 actor) ──────────────────────────┐
plugin WS reader ──►│ telemetry frames (buffered chan, drop-oldest + metric)                        │
HTTP handler ──────►│ commands: route/suggest/settings/favourites/search/suggest/controls           │
WS client reader ──►│ commands: press/action/engine/refuel                                          │
100ms ticker ──────►│ snapshot event (own timer)                                                    │
route worker ◄──────│ route request (serial queue, ADR-007) ──► route result ──► broadcast/complete │
tts worker   ◄──────│ speak request (priority queue: urgent bypass)                                  │
control loop ◄──────│ engine/refuel command + timer events                                          │
                    └──────────────┬───────────────────────────────────────────────────────────────┘
                                   │ broadcast messages (state/pos/route/suggestion/say/arrived/notice/refuel/mapdata/settings)
                                   ▼
                            hub (per-client writer goroutine + bounded queue)
```

- **core loop**：own 全部 server 状态（tel、settings、favourites、route、suggestion、tripStart、lastSpokenAt、dismissedUntil、place spots、tileIndex 指针、ownedDlcs…）。单 goroutine 处理事件 → 消除数据竞争、保证广播顺序与快照一致性（对应 Node 单线程语义）。所有命令带 `done chan error/result`；HTTP handler 阻塞等待该命令完成（ADR-007 串行语义在命令层面天然成立）。
- **route worker**：容量 1 的请求队列；core 投递 route 命令后立即继续处理 telemetry/快照；worker 完成后把结果作为命令回投 core 应用（route/progress 基准更新、广播）。同一时刻最多一个计算；后到请求进入"待跑槽位"（保留最新 plan 语义，符合 ADR-007：等待当前完成后基于最新状态重算）。
- **telemetry bridge**：独立 goroutine 读插件 WS；解析失败仅丢帧（REQ-TEL Q1）；chan 容量 256，满时丢最旧帧并计数（默认 60Hz 插件帧 + 100ms 快照远低于容量）。断线 2s 重连（REQ-TEL-001），连接状态变化投递给 core。
- **snapshot ticker**：core 内 `time.Ticker(100ms)`；生成 DashboardState（含 plan/nav/timing/restPlan/here/jobProgress）并广播。pos 消息在每次 telemetry 帧处理时生成（去重 key=位置+heading），不经 ticker。
- **hub**：clients 集合由 core 命令维护；每个 client 一个 writer goroutine + `chan []byte`（容量 64）。队列满策略：`pos` 可丢（地图移动下一帧会补），`state/route/say/arrived` 不允许丢 → 丢弃最旧 pos；若仍满则关闭该客户端并计数（与 Node"同步 send 阻塞"不同，属实现策略差异，P5 记录）。
- **TT sender**：优先级队列 + 去重；urgent 清空队列（REQ-PLAT/NAV-037）；platform TTS 调用无锁（队列串行）。
- **controls**：engine/refuel 状态机在独立 goroutine（避免 4s/1.5s waits 阻塞 core），通过 core 命令读写遥测/发送 press，使用 `Clock` 超时（§5 测试）。
- **DLC 重读**：30s ticker（core 或独立 goroutine）读 game.log mtime→比对 mounted 列表；变化时在 cores 命令中重建 tiles/route 上下文并广播 `mapdata`；大数据构建在 worker 完成后原子替换指针（tileIndex 用 `atomic.Pointer`）。
- **persistence**：core 命令内同步写（小文件），使用 temp+rename；写失败仅日志（不破坏进程，P1 行为 500 语义由 handler 捕获异常→错误码在 Go 中映射为 500）。

### 3.2 锁策略与数据竞争

| 数据 | 访问者 | 方案 |
|---|---|---|
| server 可变状态（tel/settings/route/…） | core 单写；HTTP handler 通过命令读/写 | 单写者，无需锁；需要读取时向 core 请求只读快照 copy（或 core 生成快照结构） |
| map/graph/tiles 数据 | 只读（启动后不可变） | 不可变；DLC 重建生成新结构后 `atomic.Pointer` 交换；重建期间旧数据继续服务 |
| hub clients 集合 | core 命令维护；writer 各自 | clients map 只在 core 访问；每 client 的 out chan 由 writer 独占 |
| plugin WS 写 | core/controls/route worker 可能并发 press | 单一 `bridge.Send` 加 mutex（或 press 命令统一走 core→bridge 队列） |
| metrics 计数 | 多处 | `atomic.Int64` / sync/atomic |
| log | 多 goroutine | slog 线程安全 |
| route worker 输入 | core 投递 | 有界队列 + 完成回投 core（不共享 route 状态） |

CI 强制 `go test -race`；所有网络/文件路径走接口便于 P3 单测；P5 用 `CODRIVER_TEST_MODE` + 注入 clock/tts/ws 地址。

### 3.3 与 Node 事件循环的关键差异（需 P5 口径）

| 方面 | Node/TS（P1/P2） | Go 设计 | P5 处理 |
|---|---|---|---|
| 单线程串行 | 所有 handler/timer 顺序执行 | core 单写者保持对外语义；route 异步化后快照不再被计算阻塞 | P5 断言消息内容/顺序（同类型），不比对墙钟间隔；10Hz 频率 ±容差 |
| WS 发送背压 | 同步 send 到 socket；慢客户端阻塞（Node ws buffer） | per-client 有界队列 + 丢 pos/断开策略 | P5 只用正常速度 client；慢客户端行为登记为差异（REQ-UIAPI-120 边界） |
| 定时器 | setInterval/定时器 tick 延迟 | Ticker 固定 100ms；Threshold 逻辑用 Clock 抽象 | P5 真实时间回放；P3 单测 fake clock 精确 |
| 异常边界 | 未捕获异常可能崩进程（launcher 兜底） | 所有 goroutine panic 捕获→log+metrics（NFR-003）；HTTP 500 同 P1 | P5 故障注入（恶意帧/坏文件）对照 HTTP 行为 |
| BigInt UID | JSON replacer 转 hex（已裁定死代码） | 显式 `UIDCodec` 小写 hex（ADR-008 Q-LIBS-03） | P5 JSON 文本对照（hex 字符串） |
| 时间/数字格式 | JS toFixed/JSON 数字 | Go 实现 ECMA-262 toFixed 语义（ADR-008 Q-LIBS-08） | 黄金向量 + P5 逐字符对照 |

## 4. 依赖替代

| 原依赖（TS） | 用途（server） | Go 选型 | 风险/验证 |
|---|---|---|---|
| `ws` | 插件 WS client + dashboard WS server | `github.com/coder/websocket` v1.8+（或 gorilla/websocket fallback） | 关闭码/握手/文本帧/大帧（64KB 上调为 1MB）对照；P5 双端互操作 |
| `geojson-vt` | 道路/POI/区域瓦片索引（z0–15, tolerance/buffer/maxZoom=15/indexMaxZoom=4） | 内置算法移植（MIT 语义；~1.2k 行）+ orb 几何 | **逐 zoom 黄金对照**（P5 用真实 geojson 生成瓦片，解码后要素集合/坐标容差；字节相等 stretch） |
| `vt-pbf` | MVT v2 编码 | 内置最小编码器（protobuf 字段序/层序固定） | 同上；确定性（无 map 随机序）是 Go 优势 |
| `@mapbox/polyline` | route step geometry 解码 | 内置 decoder（+黄金向量测试） | 与 P1 route JSON step 坐标逐点对照 |
| `uqr` | /api/qr.svg | `rsc.io/qr` + 自写 SVG（border=2/white/black） | P5 解码 QR payload == 服务端 target；SVG 结构不比对 |
| `@turf/helpers` `@turf/line-offset` | 间接（libs/map prefab/road 几何） | 由 map/libs 的 Go 设计文档决定（orb 或自实现 line-offset）；server 只消费结果 | 见 libs/map P4-prep；server P5 用 prefab spots 对照 |
| JS 正则 | tiles 路由、game.log DLC 正则、search、spokenSign、timezone abbr | 标准库 `regexp`（RE2）；逐条编译测试 + 行为对照 | JS 专有语法（lookbehind 等）在 server 中未使用；`$\b` 语义差异用测试锁定 |
| `JSON.parse/stringify` | 配置/数据/HTTP/WS | `encoding/json` + struct（固定字段序）；大文件 decoder 基准（goccy/segmentio） | JSON 数字格式/NaN/键序；P5 JSON 语义对照 + 字段序稳定 |
| `fs`（fs.statSync/readFileSync/writeFileSync） | settings/favourites/tiles/game.log | `os` + `os.ReadFile`/`WriteFile`/rename atomic | Windows EBUSY/权限差异；P5 双平台 |
| `node:http` | HTTP server/静态/瓦片 | `net/http` + 自写 mux（保持 P1 路径回退/403/404/304/MIME 行为） | Header 大小写/Content-Length/Keep-Alive 差异归一化 |
| `os.networkInterfaces` | lanUrls | `net.Interfaces` | 虚拟网卡评分规则一致；P5 mock 网络接口 |
| `node:child_process`（TTS） | say/afplay/PowerShell | `os/exec`（platform 设计负责）；server 只依赖 platform.Speak 接口 | P5 fake PATH 捕获命令 |
| `time zone data` | 无 IANA tz；只使用 parser 数据 offset/abbr | 无第三方 tzdata；如后续需要本地时区格式化→`time/tzdata` 嵌入 | 目前无依赖 |
| suncalc（间接/launcher?） | server 未使用 | 若其它域需要：`go-sunrise` | 非本域 |
| Node runtime/esbuild | 无（Go 成品不携带） | — | build-system BS-04 |

依赖原则：**优先标准库**；第三方仅限活跃维护、许可兼容（GPL-3.0 项目 + MIT/BSD/Apache 可）、可审计；所有依赖进 `go.mod` 锁定、THIRD-PARTY-NOTICES 更新（build-system §许可）。

## 5. 性能目标与基准

### 5.1 P1/Node 基线（2026-12-03 本机实测）

| 指标 | Node 基线 | 测量方式 |
|---|---|---|
| import→ready | 4,621 ms | tsx 动态 import 计时（真实 map，CODRIVER_HOME=tmp） |
| map data ready | 3 s（日志） | server 日志 t0→ready |
| tiles index ready | ~1 s（日志紧随 map） | 日志 |
| 进程 RSS / heap | 952 MB / 528 MB | `process.memoryUsage()` after ready |
| /api/meta ×100 | 35 ms 总（0.35 ms/req） | fetch 循环 |
| route 计算 | 15–200 ms（视长度） | P1/P2 日志 |
| state 频率 | 10 Hz（每 100ms 一条完整 DashboardState） | P1 需求/日志 |
| pos 频率 | 插件帧频率（≈60 Hz，去重） | REQ-TEL |
| 瓦片大小 | ~150–300 KB（z10 密集区，注释与实测） | P1 注释/P2 |
| tile cache | ≤4000 条 | P1 实现 |

> 基线使用的 map 为真实用户数据（parser 270MB / gen 68MB）；CI 用裁剪 fixture，绝对数值会下降，目标以"相对基线 + 绝对上限"双口径记录。

### 5.2 Go 目标（P4 实施 + P6 CI 门禁）

| 指标 | 目标 | 备注 |
|---|---|---|
| 冷启动→ready | ≤2.0 s（stretch ≤1.2 s）；不劣于 Node 4.6 s 为硬底线 | 地图 JSON 解码是主因；评估 goccy/segmentio/并行解码；失败则记录 |
| 地图装载 | ≤1.5 s（真实 map） | graph 38MB + parser JSON；避免逐字段反射 |
| 进程 RSS（ready 后） | ≤350 MB（目标），≤500 MB 硬上限 | 结构化数组 + 共享字符串池 + 无 JS 对象开销；tile cache 独立预算 |
| /api/meta p50 | ≤1 ms | 预序列化静态 JSON |
| route 计算 | p50 ≤ Node 基线/2；长路线 ≤100 ms | 同算法 Go 常数更优；serial queue 不影响单次时延 |
| 10Hz snapshot | 单次生成+序列化 ≤2 ms（p99 ≤5 ms） | 预分配 buffer/encoder；避免每帧 map 分配 |
| pos 处理 | 单帧 ≤0.2 ms（p99 ≤1 ms） | 复用 buffer；落盘/广播异步 |
| 瓦片生成 | p50 ≤5 ms/瓦片（z10），≤20 ms p99 | 索引常驻；编码 buffer 复用 |
| tile cache | 4000 条 + ≤256 MB 预算 LRU（超预算先淘汰） | 对外行为不变（304/ETag 语义保持） |
| 内存/泄漏 | 24h 回放无增长（RSS 斜率 <1 MB/h） | P5/P6 soak |
| 并发 | 20 个 dashboard client 同时 10Hz 广播无丢失（state/pos 按 client 队列） | 慢 client 策略见 §3.1 |

### 5.3 基准/剖析方法
- Go benchmark（`-bench`）覆盖：JSON 装载、tile index 构建、mergeRoadPieces、MVT 编码、route 构建（固定 fixture 路径）、snapshot 序列化、tile 生成、WS 编解码。
- pprof（cpu/mem/mutex/block）在真实 map fixture 上采集；CI 保存基线 JSON，P6 用阈值（±20%）比较。
- P5 只做功能回归；性能报告进 `reports/p5-performance.md`（非门禁，除非 NFR 明确）。

## 6. 与接口/需求映射

### 6.1 接口（05-interfaces/server.ts）→ Go 包

| 接口节（INTERFACE-MAP-SERVER） | Go 位置 | 说明 |
|---|---|---|
| §1 ServerConfig/StartupPhase/Runtime/Dependencies/Status | `internal/app/server`（config/startup/runtime/status） | env 与依赖注入；startup 相位与失败映射 |
| §2 PluginBridge/PluginFrame/ConnectionState | `internal/server/telemetry/bridge.go` + `internal/server/plugin` | 重连/容错/按键；协议 schema 与 plugin 设计共享 |
| §3 TelemetryIngest/Timing/Event/DerivedState/Snapshot | `internal/server/telemetry` | 43 channel 消费矩阵、管线、10Hz 快照、pos |
| §4 MapReadiness/MapRuntime | `internal/server/tiles` + `internal/app/server` | DLC 检测/重建、tiles/cities/search/bounds |
| §5 RouteOrchestrator/RoutePlanResult/Event | `internal/server/routing` | ADR-007 队列、progress/ETA/trip/delivery/rest |
| §6 SuggestionOrchestrator/ActionPrompt/Context | `internal/server/suggest` | needs/bestStop/accept/dismiss/placeHere |
| §7 VoiceDirector/Utterance/OutputSink | `internal/server/voice` | phrases/timing/sink |
| §8 DashboardHttpApi/Static/WsHub/WsClient | `internal/server/dashboard` | 23 HTTP + WS hub + 静态 |
| §9 ControlAction/ControlsService | `internal/server/controls` | engine/refuel/press |
| §10 Persistence/SettingsService | `internal/server/persistence` | settings/favourites/job-windows + 原子写 |
| §11 ServerFactory/Domain/Errors/Metrics | `internal/app/server` | 组合根；P5 以子命令入口黑盒测试 |

### 6.2 REQ 覆盖矩阵（本域）

| REQ 域 | 覆盖方式 | 证据/测试 |
|---|---|---|
| REQ-UIAPI（66） | §8 全部端点/W S 消息/状态码/静态；§2/§5/§6 数据来源 | P1 WP7 14 文件 83 tests（P2-W3i 同步全绿）；P5 黑盒 |
| REQ-TEL（61） | §3 ingest/派生/快照/pos/事件；插件桥容错 | 同上 + 真实 plugin.log 回放（§7） |
| REQ-SUG（61） | §6 needs/bestStop/accept/dismiss/voice 文案/action prompt | 同上 |
| REQ-NAV（31–42/55/37–39） | §5 routing/trip/delivery/rest + §7 voice timing；算法在 nav 域（P4-prep nav 文档） | P1 WP3 + P5 黄金路线 |
| REQ-MAP（002/022/026/029/030/031/039/042） | §4 tiles/DLC/bounds/cities/search 数据来源（map 域实现） | P1 WP2 + P5 真实数据 |
| REQ-PLUG（001–010/040/041） | plugin bridge/press 协议（§2/§9） | P1 WP9 C++ harness + P5 双跑 |
| REQ-PLAT（001/050） | platform TTS/路径接口（§4/§7） | P1 WP6 + P5 fake PATH |
| REQ-LAUNCH（server 交接/ready/退出） | cli-lifecycle D6/D7；本域 ready 日志与 /api/meta | P5 进程级 |
| REQ-NFR-003（指标） | `ServerMetricsSink`（队列深度/帧丢失/route 耗时/客户端数） | P4 单测 + P6 监控 |
| REQ-BUG-2（bearing） | ADR-006 pos.b/state.posBearing | P5 黄金样本（evidence/bug2-bearing-samples.json） |
| REQ-BUG-CAND/UIAPI-028（并发 route） | ADR-007 串行队列 | P3 单测（fake clock/可注入 route）+ P5 并发请求脚本 |

### 6.3 线上契约冻结检查清单（ADR-002）
- HTTP：路径/方法/状态码/JSON 字段名与类型（含 null vs 省略：`posBearing` 省略、`route` null、`suggestion` null）；`Cache-Control/ETag/Content-Type`；400/403/404/409/500 语义；未知路径静态回退与 `..` 403。
- WS：`hello/state/pos/route/suggestion/say/arrived/notice/mapdata/settings/refuel` 12 类消息字段；client `press/action` 2 类；hello 含 settings/route/suggestion；10Hz state / pos 去重。
- 文件：`HOME/data/{settings,favourites,job-windows}.json` 字段与默认值；`HOME/map/{parser,gen,sprites}` 只读；STAMP/进度不动。
- 插件：`ws://127.0.0.1:25555/ws`、JSON 帧 `{ch,cfg,events,game,paused}`、发送 `{press,hold}`。
- UID：JSON 中小写 hex 字符串（ADR-008 Q-LIBS-03）；数字 toFixed 语义（Q-LIBS-08）。

## 7. P5 黑盒回归 harness

### 7.1 目标与原则
- **双实现同场景**：同一 fixture、同一遥测序列、同一 HTTP/WS 客户端序列，分别驱动「原实现（Node）」与「Go 成品」，比较可观察输出；不复用内部代码。
- **契约优先**：按 REQ/接口定义的"外部可观察"行为比较；内部日志仅作诊断。差异分三类（§7.4）。
- **可复现**：临时 HOME/map symlink、固定 env、随机端口、固定插件端口覆盖（`CODRIVER_PLUGIN_WS`，cli-lifecycle D10 新增测试开关）、无网络/无真实游戏/无音频输出。
- **进程级**：Go 侧以 `ats-co-driver server` 子进程启动（P5 harness 不 import 产品内部），验证 ready/退出码/信号/单实例。

### 7.2 harness 组成（Go 实现，放在 P5 工具库 tst/p5harness）
| 组件 | 职责 |
|---|---|
| `fixture` | 构建临时 HOME（map symlink 真实数据/裁剪 fixture）、game.log 变体（DLC 场景）、web/maplibre 指向真实资产、data 初始 settings/favourites |
| `pluginfake` | 在 25555 起 WS server（`CODRIVER_PLUGIN_WS` 可改端口）：回放真实 plugin.log 449 帧（按 1Hz/原始节奏可调）、记录 press（含 hold）、按脚本切换 engine/electric/fuel/rest/wear/job/position 状态 |
| `dashclient` | dashboard WS 客户端：收 hello/state/pos/route/suggestion/say/arrived/notice/settings/refuel；按类型断言/记录归一化 |
| `httpclient` | 23 端点 + 静态/瓦片/maplibre/sprites；原始 header/状态码/字节记录（瓦片单独语义化） |
| `clockdriver` | 通过遥测时间通道/real-time 等待驱动 4s/8s/5s/30s/15min 阈值；场景脚本用事件等待（`waitFor`） |
| `golden` | 录制/回放双实现输出（JSON 归一化、WS 帧序列、瓦片语义、文件树、QR payload、退出码/信号） |
| `report` | 逐项 diff + 分类（exact/semantic/tolerance/known-diff），输出 P5 报告 |

### 7.3 场景矩阵（最小必测）
1. 启动/就绪：ready 日志 + /api/meta 200 + 端口监听；SIGTERM→退出码 0（≤5s）；重启后 settings 持久化。
2. DLC 场景：无 game.log（all）、TX-only、mounted 变化 30s 重建（mapdata + tiles/cities/search 变化）。
3. 遥测回放：全部 43 channel + events；state 字段集合/派生值（fuelPct/damage/clockTz/job/here/timings/restPlan/plan/progress）；pos 序列与去重、b 字段（ADR-006）。
4. 路由：单点/多点（≤7 全排列、>7 启发式）/job 自动路线/手工 final/停靠点到达/off-route 重算/到达广播/route GET/POST/DELETE/job；ADR-007 并发请求（N 个并发 add，全部一致、无旧/空 200）。
5. 建议：fuel/damage/rest（ask/auto/off）、bestStop 路线 detour/无路线最近、accept/dismiss/quiet-after-stop、语音文案。
6. 语音：final/early/chained/lanes（1–2 位）短语与时机（fake TTS 捕获文本，不比对音频）。
7. 控制：engine 两段式（含 fallback）/refuel（满/二次点击/驶离/不涨油/超时）/press hold clamp。
8. HTTP 错误面：坏 JSON body、坏 settings、无 game.log、404/403 路径穿越、500 写失败、无效 QR target、未知方法。
9. 静态/瓦片：首页/connect/app.js/css/svg/webmanifest/sprites/maplibre MIME；tiles z 分档、304/204/cache；瓦片解码语义 diff；ETag 随 mapdata 变化。
10. 搜索/城市/地图 DLC/voices/voice-test/connect/QR。
11. 文件布局：settings/favourites/job-windows 内容与格式（2 空格缩进一致？P5 定为 exact）。
12. 边界/故障注入：畸形插件帧、断线重连 2s、慢 client、map 文件缺失（启动失败语义）、数据损坏 fallback。

### 7.4 差异分类与判定
- **EXACT**：状态码/JSON 字段与值（数字/字符串/布尔）、WS 消息类型集合与字段、文件 JSON（归一化后）、QR payload、退出码、静态文件字节（除 mtime）。
- **SEMANTIC**：瓦片（解码后 layers/features/几何容差 1e-6 + 属性；若字节相等登记为 stretch）、HTTP header 大小写/日期、日志（仅关键 ready 行正则）。
- **TOLERANCE**：时间戳/随机 id/浮点 ulp/时间间隔（10Hz ±20ms、route 时长 ±1%）、临时目录路径。
- **KNOWN-DIFF（P5 必须登记并 lead 批准）**：ADR-006 新字段、ADR-007 并发语义、D7 graceful shutdown、D8 单实例、SRV-03 快照不被 route 阻塞（消息时序差异按类型容忍）、慢 client 策略。

## 8. 风险登记

| # | 风险 | 影响 | 缓解 |
|---|---|---|---|
| R1 | 地图 JSON 解码慢于 Node | 启动目标不达标（>4.6s） | 基准选 decoder（goccy/segmentio/并行/流式）；P4 早期 spike；保留 fallback 目标 |
| R2 | geojson-vt/vt-pbf 语义差异 | 瓦片与 P1 不一致（P5 失败） | 算法按 golden 向量逐 zoom 对照；P5 以解码语义为主；必要时逐字节对齐（确定性编码） |
| R3 | JSON 数字 toFixed/键序/NaN 差异 | 端点/WS 文本 diff | 黄金向量（Q-LIBS-08）+ struct 固定字段序 + JSON 归一化比较 |
| R4 | ADR-007 串行队列的等待/合并语义实现偏差 | 并发 route 行为不一致 | P3 单测（fake clock/注入 route 成本）+ P5 并发脚本；显式状态机 |
| R5 | goroutine/WS 背压与消息顺序 | state/pos 丢帧/顺序问题 | core 单写者保证顺序；per-client 队列；P5 慢 client 场景；metrics |
| R6 | 时钟/阈值测试不可控 | 4s/8s/30s/15min 场景难回归 | Clock 抽象 + P5 真实时间回放；阈值以可观察事件为准 |
| R7 | Go 正则与 JS 差异（\b/$/Unicode） | search/短语/DLC 解析差异 | 每正则编译测试 + P5 对照样例；必要时手写解析 replace 正则 |
| R8 | Windows 文件语义（flush/rename EBUSY/长路径） | 持久化/game.log/tiles 差异 | platform 设计统一封装；P5 Windows CI 覆盖 |
| R9 | WS 库/握手差异（ping/pong/close code/压缩） | dashboard/插件兼容性 | 双端互操作测试（浏览器/Node ws client/Go client）；关闭码映射 |
| R10 | 内存/tile cache 预算 | RSS 超目标 | cache 字节预算 + 复用 buffer + pprof/soak |
| R11 | 并发 route 的 CPU 峰值与 10Hz 抖动 | nav/ETA 抖动 | route worker 复用 goroutine/预分配；GC 调优（GOGC/sync.Pool） |
| R12 | P1 测试固有 flake（如 suggestions action spot 与 10Hz 竞态） | P3/P5 门禁不稳定 | P3 Go 测试用 fake clock/事件等待；P5 明确重跑策略；P1 测试修复属 P1 owner |
| R13 | 插件协议细节（/state HTTP 与 WS 帧形状） | TEL 差异 | REQ-PLUG 权威 + P5 双跑；插件实现由 task-70 决定 |
| R14 | sealed assets 缺失/版本漂移 | 静态/瓦片/QR/网页回归失败 | build-system BS-06 manifest + sha256；启动校验 |
| R15 | TTS 平台差异（say/afplay/PowerShell） | 语音路径不可测 | platform 接口 + P5 fake PATH + P5 差异登记；真实音频仅手测 |

## 9. 实施顺序与里程碑（按依赖）

| 阶段 | 内容 | 依赖 | 验收（P3 测试 + P5 子集） |
|---|---|---|---|
| S0 基础 | `app/server` config/startup/runtime、persistence、clock/log、dashboard 骨架（meta/connect/qr/cities/settings/favourites/search/static/sprites/maplibre）、WS hub（hello/空 state） | cli-lifecycle D1/D6/D10；build-system 资产 | 启动/就绪/静态/持久化/HTTP 错误面测试；P5 场景 1/2 部分/8/9（部分）/11 |
| S1 遥测 | plugin bridge + ingest/派生 + state/pos + job/damage/fuel/clockTz/events + 10Hz ticker | S0；REQ-TEL/NAV 接口 | P1 WP7 telemetry 子集（P2-W3i 同步测试的 routing 前段/controls 前段）+ P5 遥测回放 |
| S2 地图/瓦片 | mapdata/graph loader、DLC guards/30s 重读、tiles（mergeRoadPieces/vt/mvt/cache/ETag）、bounds/cities/search 数据 | S0；map/nav P4-prep | P5 场景 2/9；瓦片 golden 对照 |
| S3 路由 | route model/orderStops/legFrom/buildRoute/progress/tripPlan/etaCal/deliveryTiming/restPlan/routeForClient + ADR-007 队列 + 事件（到达/off-route/stop） | S1/S2；nav 域 | P1 WP7 routing/job 子集 + P5 场景 4/12 |
| S4 建议/动作/语音/控制 | suggest/needs/bestStop/places、voice director/phrases、controls engine/refuel、suggestion voice | S3 | P1 WP7 suggestions/controls/voice 子集 + P5 场景 5/6/7 |
| S5 性能/收尾 | bench/pprof 优化、内存/缓存预算、soak、CI 基线、P5 全量差异清单 | S0–S4 | 全量 P5 场景 + 性能报告 + 差异登记 |

每个阶段的 Go 测试来自 P3 clean-room 仓库（REQ→测试映射）；P4 实现完成后在 clean-room 仓库跑 P3 测试；P5 harness 用编译好的 `ats-co-driver server` 子进程黑盒验证。

## 10. 与其它 P4-prep 文档/ADR 的关系与待决策

| 事项 | 关联 | 本设计立场 |
|---|---|---|
| 单二进制/子命令/ready/env/退出 | cli-lifecycle D1/D2/D6/D7/D10/D11 | server 作为 `server` 子命令库实现；新增 `CODRIVER_PLUGIN_WS` 用于 P5 测试注入 |
| 静态资产 embed/无 Node | build-system BS-03/BS-04/BS-06 | server 只读 sealed assets；不调用 Node/esbuild |
| ADR-006/007/008/012 | 已定 | 按修复语义实现并登记 P5 差异；UID/toFixed 遵循 ADR-008 |
| 地图/导航域 Go 实现 | 待 nav/map P4-prep | server 只定义调用边界（§6.1）；算法不重复 |
| 插件实现（C++/Go c-shared） | task-70 结论 | server 只依赖插件 WS/协议，不感知插件语言 |
| web 前端 | REQ-WEB（Go 只提供静态资产） | server 不重写浏览器逻辑（ADR-010/D2） |

**需 lead/P2 评审确认**：
1. SRV-05/06/07 的库选型（coder/websocket、orb、内置 geojson-vt/vt-pbf 移植）与瓦片"语义相等 vs 字节相等"的 P5 口径。
2. P1 豁免死代码清单在 Go 中"不实现"的最终清单（REQ-CLEANUP 追踪）。
3. 慢 client 的 hub 策略（丢 pos/断开）是否登记为有意差异（REQ-UIAPI-120）。
4. 性能目标是否纳入 P5/P6 门禁（本设计建议 P6 门禁，P5 仅报告）。
5. 30s DLC 重读与 mapdata 重建期间是否保持旧数据服务（Go 可实现不阻塞；Node 会阻塞快照）——建议采纳且登记 P5 时序差异。
