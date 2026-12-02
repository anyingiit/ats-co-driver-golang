# REQ-NFR — 非功能需求（P2 草案 v0.1）

| 项目 | 值 |
|---|---|
| 状态 | **P2 提前调研草案**（2026-12-03；只写需求，不改代码） |
| 作者 | parser agent（原 WP4；task-18） |
| 依据 | 原实现只读源码 + P1 各 WP 报告/measurements + 本机真实数据与真实进程测量（见 §11 基线表）+ master plan §8 风险 |
| 读者 | P2 需求评审、P3 测试作者（Go clean-room）、P4/P6 实现者、P5/P7 回归、P6 CI |
| 关联 | 04-requirements/README.md、REQ-MAP/REQ-NAV/REQ-WEB/REQ-PLUG/REQ-LAUNCH/REQ-PLAT、REQ-BUG.md、GLOSSARY.md、reports/（WP1–WP9） |
| 适用范围 | 最终 Go 成品（P4/P6）及其与浏览器/游戏插件/操作系统的交互；P1 原实现仅作为**基线证据**（Node 版数字用于对照与回归，不作为 Go 目标的最终写法） |

---

## 0. 约定

### 0.1 指标类型

| 类型 | 记号 | 含义 | 门禁 |
|---|---|---|---|
| 门禁指标 | G | P6 CI 必须自动测量并通过；失败即阶段不通过 | 必须 |
| 目标指标 | T | 目标值；P5/P6 测量并记录；未达标需 ADR/风险登记，不阻塞 P1/P2 | 记录 |
| 观察值 | B | 原实现/本机实测基线，仅作对照与预算推导 | 记录 |

- 所有延迟指标用 **P50/P95**（除非注明 max），样本 >=30（启动类 >=5 次冷/热各半）。
- 冷定义：OS 文件缓存不保证命中（可先清 page cache 或重启后首跑）；热定义：同一进程/上次运行后 60 s 内重复。
- 测试不得依赖真实游戏/真实用户目录；**基线测量**可只读使用本机真实数据（P5 黄金流程）；CI 用裁剪 fixture 并注明口径差异。
- 参考机 R1（本机验收）：macOS 26.2.1，Apple Silicon arm64，11 vCPU，36 GiB RAM，SSD；Node v23.9.0（原实现）。P6 三平台 CI 以等价规格 runner 为准，逐平台记录。
- 本文件出现的“服务器”默认指 Co-Driver server（Go 版）；“插件”指游戏内 SCS 插件（Go 实现后行为等价）。

### 0.2 REQ 编号

REQ-NFR-<类别>-<三位序号>：PERF（性能）、MEM（内存）、CONC（并发）、REL（可靠性/降级）、XPLAT（跨平台）、OBS（可观测性）、SEC（安全）、PKG（打包/依赖）、UX（交互非功能）、MAINT（可维护性/CI）。

---

## 1. REQ-NFR-PERF — 性能

### REQ-NFR-PERF-001 启动：launcher 到 setup 页面可见（G）
- 指标：双击启动到浏览器可打开 http://127.0.0.1:8080/setup 的时间 <= 2 s（P95，热；冷 <= 4 s）。
- 测量：launcher 启动打点（日志首行时间）→ setup HTTP 可达（测试轮询 GET /setup/status 200）。
- 依据/基线：launcher.ts:625-675（setup 服务在步骤开始即监听）；WP6 测试；B5（本机 warm 流水线 6 s，其中 setup 页面立即起服务）。
- 验收：P6 CI 脚本 scripts/nfr/setup-latency（P2 创建）；Go launcher 同口径。

### REQ-NFR-PERF-002 启动：server 监听端口到可连接（G）
- 指标：server 进程启动到 /api/meta 首次 200 <= 3 s（P95；冷 <= 6 s）。注意：地图数据加载是后台进行，见 PERF-003。
- 测量：进程 spawn 时间戳 -> 轮询 127.0.0.1:8080/api/meta（或配置端口）返回 200。
- 依据/基线：server.ts:2895（listen 在模块末尾）；B1。
- 备注：若实现将 listen 提前，须保证 /api/meta 的 ready 语义（REQ-MAP 定义）；否则按 PERF-003 口径。

### REQ-NFR-PERF-003 启动：地图/图数据加载完成并 ready（G）
- 指标：参考数据量（B1：parser JSON 26 文件/270 MB、graph 66,656 节点、571 service areas、70 guards 全开）下，server 日志 “map data ready” <= 8 s（P95，热；冷 SSD <= 20 s）。
- 测量：server 进程启动 -> 日志行 map data ready（含耗时字段）或 /api/meta.ready=true；重复 5 次取 P95。
- 依据/基线：B1 实测 **3 s**；server.ts:274 日志。
- Go 目标（T）：<= 4 s 热、<= 10 s 冷。

### REQ-NFR-PERF-004 启动：ready 到可服务仪表盘（G）
- 指标：从 map data ready 到 “ATS Co-Driver ready: open …” 日志（tiles ready + action spots + WS 就绪）<= 4 s（P95，热；冷 <= 10 s）。
- 测量：日志两行时间差（server.ts:274 -> 2896 附近 ready 行）。
- 依据/基线：B1 实测 **1–2 s**（18:55:54→18:55:56；18:56:14→18:56:15）。
- 备注：Go 版本地图索引/tile index 应在 2 s 内完成；若懒构建，必须保证 ready 语义（首请求不阻塞 >1 s）。

### REQ-NFR-PERF-005 启动：launcher 完整首启流程（warm 路径）（G）
- 指标：游戏已安装 + 插件已装 + 地图最新 + 语音就绪的 warm 路径，launcher 启动到 server ready <= 15 s（P95）。
- 测量：launcher 日志时间戳首行 -> [server] ok Running；本机可复跑（不启动游戏）。
- 依据/基线：B5 本机实测 **6 s**（12:02:40→12:02:46）。
- 备注：首次安装/地图重建路径不在此指标（见 PERF-006），单独报告。

### REQ-NFR-PERF-006 首次打图（parse+graph+map+icons）耗时（T）
- 指标：参考游戏数据（ATS 1.x + 全部已购 DLC，约 20–40 GB .scs）完成 parser->graph->map->icons 全流程 <= 30 min（T，R1）；单阶段各类 <= 15 min。
- 测量：launcher progress.json 各 phase 起止时间（launcher.ts:449-546）+ 日志；至少 3 次取中位数。
- 依据/基线：本机 map/ 已有产物（341 MB：parser 270 MB + gen 68 MB），首次构建耗时未入库（launcher.log 显示 map “Up to date”，无法反推）→ **P2 需实测一次并回填**（Q-NFR-01）。P5 同机同口径。
- 备注：Go 版必须保持或改善；允许并行化但不得改变输出（P5 对照）。

### REQ-NFR-PERF-007 地图数据增量重建（T）
- 指标：仅 DLC 变化触发 rebuild（tiles/routing/stations）<= 5 s（P95，参考数据量）。
- 测量：日志 “owned map DLCs: … map + routing rebuilt” 前后时间；或测试注入并计时。
- 依据/基线：server.ts:581-605（setInterval 30 s 检测 mtime；applyOwnedDlcs 同步重建）；B1 tiles ready 1 s 内完成，推测 rebuild <= 2 s；P6 CI 实测。
- 备注：重建期间 HTTP 可继续服务旧 tiles（stale-while-rebuild）；不得出现 5xx。

### REQ-NFR-PERF-008 瓦片请求延迟（G）
- 指标：GET /tiles/{z}/{x}/{y}.pbf：冷（首次该 tile）P50 <= 50 ms、P95 <= 200 ms；热（缓存命中）P95 <= 5 ms（单客户端，R1）。
- 测量：>=30 个不同 tile（z 5/8/12 各 10 个）在 ready 后逐个请求 curl -w time_total；再重复测热；记录 P50/P95/max。
- 依据/基线：B3 实测冷 10–26 ms（19.6 KB/955 B/313 KB 样本），热 0.7–1.0 ms；server.ts:514-561（tileCache 4000、geojsonvt）。
- 备注：并发 8 客户端时 P95 <= 500 ms（T）。

### REQ-NFR-PERF-009 瓦片大小（G）
- 指标：单个 tile 响应 P95 <= 350 KB、max <= 1 MB（当前实现注释按 ~300 KB 设计，实测 z5 313 KB）。
- 测量：对 z 5..15 各 20 个有数据 tile 记录 size_download。
- 依据/基线：server.ts:508 注释 “tiles <= ~300 KB measured”；B3 5/5/12 = 320,585 B。
- 备注：Go 版可改变切片参数，但必须保持 P95 <=350 KB 且视觉完整性（REQ-MAP 的 z5 98%/z6+100% 覆盖率指标）。

### REQ-NFR-PERF-010 HTTP 只读 API 延迟（G）
- 指标：GET /api/meta、/api/cities、/api/search?q=短串（<=3 字符返回为空）、/api/mapdlc：P95 <= 20 ms（参考数据量，单客户端）。
- 测量：>=30 次/端点，warm；记录 P50/P95/max。
- 依据/基线：B4 实测 /api/meta 1.9 ms/135 B、/api/cities 0.9 ms/4.5 KB；server.ts:2518-2614。
- 备注：/api/search 依赖内存索引，P95 <= 50 ms（T）。

### REQ-NFR-PERF-011 路线规划延迟（G）
- 指标：POST /api/route（或内部 replan）在已加载全图、单客户端下：P50 <= 300 ms、P95 <= 1 s、max <= 3 s（跨州长途）；短途 P95 <= 300 ms。
- 测量：server 日志 “route: … (N ms)”（server.ts:980）或 HTTP 端到端计时；样本 >=30 条不同起终点（0–1000 mi）。
- 依据/基线：server.ts:980 已内建耗时日志；WP7 未记录聚合数字 → **P2/P5 实测**（Q-NFR-02）；P1 不能作为性能证据（合成小图）。
- 备注：Go 版目标 T：P95 <= 800 ms；必须避免每次重算 O(全图)。

### REQ-NFR-PERF-012 遥测->pos->仪表盘延迟（G）
- 指标：插件每次位置更新到所有已连接 dashboard 收到 pos 消息：P95 <= 50 ms（本机 loopback，1/8 客户端）；state 快照 10 Hz 周期抖动 <= ±10 ms。
- 测量：harness 双跑：mock plugin 发送带单调时间戳的 pos，客户端记录到达时间；>=1000 帧。
- 依据：server.ts:2351（state 100 ms）、2355-2368（pos 每插件帧转发、按 lngLat+rot 去重）；插件 16 ms 推送（REQ-PLUG 1.1）；B6。
- 备注：Go 版不得引入额外缓冲；WS 背压时允许丢旧 pos，但不得丢 state。

### REQ-NFR-PERF-013 仪表盘帧率（G/T）
- 指标：参考平板（iPad 或等价 60 Hz 浏览器，LAN 5 GHz）地图跟随/pan/zoom：平均 >= 50 fps、P95 帧时长 <= 25 ms（G 目标 >=30 fps 且无 >200 ms 长任务）；初始可交互（首帧 tile 渲染）<= 3 s（热 tiles）。
- 测量：Playwright/浏览器 Performance trace 30 s 场景；统计 rAF 间隔与 long task；TBD-PERF-013a/b。
- 依据：web/app.js 每帧 camFrame（AJ:428-464）、位置 60 Hz/状态 10 Hz（REQ-WEB:240-241）；B9；P1 WP8 mock 非真实渲染 → P5 浏览器自动化。
- 备注：Go 版不改前端架构（D2），指标与 Go 服务端 tile/API 延迟共同决定。

### REQ-NFR-PERF-014 插件对游戏帧的影响（G）
- 指标：43 telemetry callback + input 回调每帧总 CPU <= 2 ms（P95，单核折算）或 <= 1.5% 游戏帧预算（60 fps 16.7 ms 下 <= 0.25 ms/帧均值）；WS state 序列化+发送 <= 1 ms/帧（43 通道、无 8+ 客户端）。
- 测量：harness/llvm 计时 benchmark（P6 创建，禁止改产品行为）；原实现 WP9 粗测 5 帧 ~80 ms（含 sleep，不可直接作 CPU）。
- 依据：REQ-PLUG-093（~60 Hz state、单帧可达数十 KB）、插件常量（16 ms sleep、43 通道）；B8。
- 备注：Go 插件（c-shared 或最小 C++ shim）必须不劣化游戏帧率；P6 CI 记录。

### REQ-NFR-PERF-015 输入 press 端到端延迟（G）
- 指标：浏览器按钮/WS 命令 -> 游戏内输入生效：P95 <= 100 ms（本机链路：浏览器->server->plugin->游戏输入回调）；hold 默认 120 ms、上限 6000 ms（REQ-PLUG）。
- 测量：harness 双跑（插件侧记录 press 到达与输入回调 tick 时间）；>=100 次。
- 依据：REQ-PLUG 1.2；server pressPlugin（server.ts:2740 附近）；web press 发送。
- 备注：输入批量（每帧扫描）固有延迟 <=1 帧（16.7 ms）可接受。

### REQ-NFR-PERF-016 连接/断线恢复时间（G）
- 指标：插件断线 -> server 检测 <= 2.5 s；server 恢复 -> dashboard connected 且 state 刷新 <= 1 s；浏览器 WS 断开 -> 重连成功 <= 4 s（重连间隔 1.5 s）。
- 测量：集成测试：kill/restart mock plugin；浏览器 harness 关闭 WS 后统计重连。
- 依据：server.ts:640（setTimeout(connectPlugin, 2000)）；web app.js:1186（1500 ms 重连）；REQ-WEB-090；B9。
- 备注：Go 版保持一致语义；不得要求用户刷新页面。

### REQ-NFR-PERF-017 日志/快照开销（G）
- 指标：插件 1 Hz snap 日志写盘平均 <= 0.2 ms/次、单行 <= 4 KB；server 每 10 s 日志量 <= 50 KB；总日志增长 <= 10 MB/小时（原实现 plugin.log 实测 6.3 MB / ~1.75 h ≈ 3.6 MB/h，含 1 Hz snap 与事件）。
- 测量：长跑 1 h 统计文件增量与单行大小。
- 依据：B7/B6；plugin.log 6,314 行/6.3 MB（6,095 snap）；REQ-PLUG 1.1。
- 备注：日志轮转/上限见 REL-006/OBS-006。

### REQ-NFR-PERF-018 大配置帧上限（T）
- 指标：plugin configuration 属性总大小上限 Q（P2 定，建议 <= 64 KB）；state JSON 单帧 <= 256 KB（含配置）；超过则截断/省略并记一次告警（不得每帧刷日志）。
- 依据：wp-9 §6.3（当前无上限，70 KB 配置使每帧 70,925 B，60 Hz）；REQ-PLUG-CLEANUP-03。
- 验收：HARN/集成：注入 70 KB 配置，断言帧大小 <=256 KB、告警 <=1/秒、功能不崩溃（Go 版目标行为，P2 决策）。

---

## 2. REQ-NFR-MEM — 内存

### REQ-NFR-MEM-001 服务端内存（全图）（G/T）
- 指标（Go 目标 T）：全图（B1 数据量）加载完成并服务 8 客户端时 RSS <= 700 MB（P95，1 h 长跑）；上限（G）<= 1.2 GB。
- 测量：启动 + 8 mock WS 客户端 10 Hz/60 Hz 流量 10 min 后 ps -o rss=；1 h 每 5 min 采样看泄漏（线性回归斜率 <= 1 MB/min）。
- 依据/基线：B2 原实现实测 RSS **1,082,896 KB ≈ 1.06 GiB**（全 70 guards、无 dashboard）→ P5 对照基准；Go 版以更低为 T。
- 备注：若 Go 版采用 mmap/增量加载，需保证 PERF-003/008 不退化。

### REQ-NFR-MEM-002 服务端内存（小图/裁剪 fixture）（G）
- 指标：CI 裁剪 fixture（例如 1 州/5 MB parser JSON）下 RSS <= 200 MB（P95）。
- 测量：同 MEM-001，CI 数据（P2 生成 fixture）。
- 依据：P5 需 CI 可复现（P1 风险 R1，phase-1-report.md:51）。

### REQ-NFR-MEM-003 插件内存（G）
- 指标：插件 dll/dylib 常驻内存增量 <= 20 MB（P95）；configuration/events 存储 <= 1 MB；1 h 斜率 <= 0.1 MB/min（无每帧增长）。
- 测量：harness 长跑 + 进程 RSS 差值（Windows/macOS 分别）；B8 常量（24 configs/20 events/43 ch/53 inputs）。
- 依据：wp-9 §6.3（配置无上限风险）；REQ-PLUG-093。

### REQ-NFR-MEM-004 浏览器内存（G/T）
- 指标：dashboard 8 h 导航 JS heap <= 300 MB（T <= 200 MB），无持续增长（10 min 斜率 <= 1 MB/min）；tile 缓存与 marker 数量有界（服务端 tileCache 4,000）。
- 测量：浏览器 Performance.memory / CDP heapStatistics；8 h 长跑抽样。
- 依据：REQ-WEB-006（无 SW/离线）、B9；P5 浏览器自动化。

### REQ-NFR-MEM-005 launcher/生成器内存（T）
- 指标：首次打图 launcher+parser+generator 峰值 RSS <= 4 GB（T；R1 36 GB）；浏览器 setup 页面 <= 100 MB。
- 测量：launcher 子进程监控（ps 逐秒采样峰值）一次 P2 实测回填。
- 依据：原实现 Node --max-old-space-size（launcher NODE_MEMORY）；map 341 MB 产物；P1 未测 → Q-NFR-03。

---

## 3. REQ-NFR-CONC — 并发与吞吐

### REQ-NFR-CONC-001 单实例约束（G）
- 指标：同一时刻每个固定端口（server 8080/可配；plugin 25555）只允许一个实例；第二个实例必须快速失败并给出可诊断错误（不得静默半启动）。
- 测量：同时启动两个实例，断言第二个退出码非 0 或日志含 EADDRINUSE/明确错误。
- 依据：server.ts:66（PLUGIN_WS 固定）、2895（listen 8080）；plugin PORT=25555 固定（REQ-PLUG 1.1）；launcher 单实例无锁（CLEANUP-LAUNCH-008）。

### REQ-NFR-CONC-002 仪表盘客户端数（G）
- 指标：支持 >= 8 个并发 dashboard（WS）稳定运行；10 Hz state + 60 Hz pos 广播在 8 客户端下 P95 延迟满足 PERF-012；>16 客户端允许拒绝（明确 close code/日志）。
- 测量：mock 16 WS 客户端持续 10 min；统计消息延迟与内存。
- 依据：插件 POSIX 注册表 64（REQ-PLUG 1.1，非连接上限）；server clients Set；真实家庭场景通常 <=4。

### REQ-NFR-CONC-003 WS 背压与慢客户端（G）
- 指标：单客户端不读（慢消费者）不得阻塞其他客户端 >100 ms；允许丢弃其旧 pos 或断开；state/route 等关键消息不得静默丢失（至少 1 次重发/重同步）。
- 测量：mock 一个不读 socket 的客户端 + 1 正常客户端，测正常客户端延迟；断言无 OOM/崩溃。
- 依据：plugin 每客户端 state 串行发送（wp-9）；server broadcast 同步 send；B8。
- 备注：Go 版应采用 per-client 队列；P2 在 REQ-UIAPI 明确。

### REQ-NFR-CONC-004 遥测帧处理顺序（G）
- 指标：单连接内消息保序（pos/state/route/suggestion/say/arrived）；不同连接无严格顺序要求；同一帧内多个 channel 更新合并为一个 state 周期（10 Hz），不得逐 channel 广播。
- 测量：harness 注入带序号 channel 批量，断言 10 Hz state 数量与内容一致。
- 依据：server.ts:2351（10 Hz state）、2355-2368（pos 独立）；REQ-PLUG 更新语义。

### REQ-NFR-CONC-005 路线规划并发（G）
- 指标：并发 route 请求（<=8）不得数据竞争/崩溃；同一时刻仅一个 replan 在算（busy 时按 REQ-BUG-CAND-012 契约响应）；规划失败不得破坏现有路线状态。
- 测量：并发 POST /api/route 压测 + 状态一致断言；P5。
- 依据：server.ts replan busy 分支（wp-7 §4.2）；REQ-NAV-054。

### REQ-NFR-CONC-006 地图重建与请求并发（G）
- 指标：DLC rebuild（PERF-007）期间并发 tile/API 请求不得 5xx；tileCache 清空与 ETag 更新原子可见（请求看到旧 ETag 或新 ETag 之一，且数据匹配）。
- 测量：重建中并发 100 请求；断言无 5xx 且 ETag 属于 {old,new}。
- 依据：server.ts:599-605（同步 rebuild）；B1。

### REQ-NFR-CONC-007 文件/进程资源上限（G）
- 指标：server 打开 fd <= 256（稳态）；plugin 线程数 = 2（server+snapshot）+ 每客户端 1（POSIX）且注册 <= 64；退出时 fd/线程全部回收（1.5 s 内）。
- 测量：lsof/ps 计数；plugin harness shutdown 用例（REQ-PLUG-093）。
- 依据：REQ-PLUG 1.1（线程排空 1500 ms/注册表 64）。

### REQ-NFR-CONC-008 多客户端一致性（T）
- 指标：8 客户端同一时刻 state 版本差 <= 1 个周期（100 ms）；route/suggestion 广播到达顺序一致（允许网络抖动 <= 50 ms）。
- 测量：mock 客户端记录消息序号/时间戳比较。
- 依据：broadcast 遍历 clients（server.ts:2290-2296）。

---

## 4. REQ-NFR-REL — 可靠性与降级

### REQ-NFR-REL-001 长会话稳定性（G）
- 指标：连续 8 h 导航会话（1 Hz 位置 + 10 Hz state + 每 5 min route/suggestion）无崩溃、无未处理异常、内存满足 MEM-001/004。
- 测量：长跑 harness（mock plugin + mock dashboard）+ 日志扫描 unhandled/Uncaught/FATAL = 0。
- 依据：长驻进程；plugin.log 已有 82 min 会话；P5 计划 8 h。
- 备注：Go 版必须无 goroutine 泄漏（P6 CI 可用 pprof/expvar 采样）。

### REQ-NFR-REL-002 插件缺失/崩溃降级（G）
- 指标：插件未运行/崩溃时 server 持续运行、/api/meta.connected=false、WS 客户端收到 connected=false 且 UI 显示重连；恢复后 <= 2.5 s connected=true（PERF-016）。
- 测量：集成测试：无 plugin 启动 server；kill plugin；重启 plugin。
- 依据：server.ts:618-646（connectPlugin 重试）、snapshot.connected；REQ-WEB 连接页/重连。

### REQ-NFR-REL-003 地图数据缺失/损坏降级（G）
- 指标：parser JSON 缺失/非法时 server 启动失败并给出明确错误（进程非 0 + 日志含文件路径/原因），不得静默半启动或返回 200 空地图；launcher 显示可重试错误页。
- 测量：CI 删除一个必需 JSON/写入非法 JSON；断言退出码/日志/launcher 状态。
- 依据：mapped-data.readMapData 缺文件 process.exit(1)（REQ-MAP CLEANUP-MAP-007）；launcher 重试页面（REQ-LAUNCH）。

### REQ-NFR-REL-004 DLC 状态未知降级（G）
- 指标：game.log 缺失/无法解析时按“全部 DLC 可见”（owned 未知 -> 全量）并记录一次告警；不得崩溃或空白地图；mapDlc=owned/all 切换仍可用。
- 测量：移除/损坏 game.log；断言日志与 /api/mapdlc。
- 依据：server.ts:228-247（readMountedMapDlcs catch -> null -> all guards）；B1 “unknown (no game log), showing all”；REQ-MAP DLC 守卫。

### REQ-NFR-REL-005 语音不可用降级（G）
- 指标：Piper 缺失/系统 TTS 不可用/语音文件缺失时导航仍工作，语音降级为无语音或系统语音且 UI 提示；不得阻塞路线/导航主流程或抛未处理异常。
- 测量：mock 语音进程失败；断言 API 200 + 无崩溃。
- 依据：platform PC TTS 设计（REQ-PLAT）；REQ-WEB 语音设置/降级。

### REQ-NFR-REL-006 日志与临时文件有界（G）
- 指标：日志总量 <= 50 MB（超出轮转/截断，至少保留最近 7 次启动）；临时文件（Piper wav、下载 .part、say aiff）正常退出后 <=1 个残留；异常退出后下次启动清理。
- 测量：长跑/强杀后目录扫描；P5。
- 依据：launcher.log 'w' 覆盖（CLEANUP-LAUNCH-015）、plugin.log 每次截断（B7）、.part 遗留（CLEANUP-LAUNCH-009）、Piper 15s 异步删除（CLEANUP-PLAT-007）。
- 备注：Go 版推荐启动清理临时目录 + 日志轮转。

### REQ-NFR-REL-007 断点续跑与幂等（T）
- 指标：打图任一阶段被杀后重启：从已完成阶段继续（progress.json 有效时）或安全全量重建；不得“永久失败重试循环”；同一输入两次构建产物一致（字节级除时间戳类，P5 对照）。
- 测量：kill 在 phase 边界/中间；重启观察；产物 hash 对比。
- 依据：launcher.ts:458-546（progress.json/phases）；CLEANUP-LAUNCH-003/005/019。

### REQ-NFR-REL-008 异常处理与不可达防御（G）
- 指标：HTTP handler/WS handler/定时器回调不得出现未捕获异常导致进程退出；客户端非法输入（非 JSON、超长、缺字段）返回 4xx/关闭连接并限速日志（<=1/秒）；模板字符串/配置解析失败有降级。
- 测量：fuzz/畸形请求集合（>=50 种）；断言进程存活、无 unhandledRejection 日志。
- 依据：REQ-LAUNCH 非法 JSON 未捕获（REQ-BUG-CAND-007）；server try/catch 仅顶层（server.ts:2732-2740）；plugin WS 宽松解析（REQ-PLUG-CLEANUP-04）。

### REQ-NFR-REL-009 数据完整性/幂等（G）
- 指标：settings/favourites/job-windows 持久化写入不得半写（原子替换或备份）；损坏文件回退默认值并保留 .bak；重复 PUT 幂等。
- 测量：kill -9 写入过程中；重复请求对比文件内容。
- 依据：REQ-UIAPI（P2 并行）；data/ 目录（B7）；writeArrayFile 非原子（wp-1 §6.5 提醒）。

### REQ-NFR-REL-010 升级/回滚（T）
- 指标：应用升级后旧 map 产物可继续使用或自动重建（ready 判定包含 builder 版本，CLEANUP-LAUNCH-019）；不支持跨大版本格式时不崩溃，明确提示重建。
- 测量：模拟版本号变化 + 旧产物；P6。
- 依据：CLEANUP-LAUNCH-019；installer 版本双源（CLEANUP-LAUNCH-011）。

---

## 5. REQ-NFR-XPLAT — 跨平台矩阵

### REQ-NFR-XPLAT-001 平台支持等级定义
| 功能 | Windows 10+ x64 | macOS 12+（Apple Silicon 原生/Intel；插件 x86_64 经 Rosetta） | Linux（P6 目标） |
|---|---|---|---|
| 安装包/卸载 | 必须（Inno Setup，管理员安装到 Program Files，用户数据 %LOCALAPPDATA%） | 必须（.zip -> .app；卸载脚本） | 尽力（tar.gz + 脚本；P6） |
| launcher/setup 页 | 必须 | 必须 | 必须（P6） |
| server + dashboard | 必须 | 必须 | 必须（P6） |
| parser/generator（打图） | 必须 | 必须 | 必须（P6） |
| 游戏插件 | 必须（x64 DLL） | 必须（x86_64 dylib） | 尽力（.so 需 SDK 可行性验证；P6） |
| PC 语音（Piper/系统 TTS） | 必须（Piper + System.Speech） | 必须（Piper + say/afplay） | 尽力（仅 Piper；无系统语音） |
| 游戏目录发现/DLC 检测 | 必须 | 必须 | 尽力（Steam 路径/日志格式差异） |
| 浏览器仪表盘 | 必须（Chrome/Edge/Safari 最新两个大版本，WebGL2） | 必须（Safari/Chrome） | 必须（Chromium 系） |
| 本机防火墙规则 | 必须（安装器自动加 localsubnet 规则；macOS 由系统提示/用户） | 必须（无自动规则，文档说明） | 尽力（firewalld/ufw 文档） |

- 依据：build/installer.iss（MinVersion 10.0、x64compatible、netsh 规则）；dist/ATS-Co-Driver-1.0.4-macOS.zip；platform.ts:29-30（Linux 当前缺口）；REQ-PLAT/REQ-LAUNCH；wp-9（插件 x86_64 + Rosetta）。
- 验收：P6 CI 三平台矩阵（XPLAT-010）。

### REQ-NFR-XPLAT-002 路径与文件名（G）
- 指标：正确处理含空格、非 ASCII（中文/emoji）、大小写敏感（Linux；mac APFS 默认不敏感但保留大小写）、长路径（Windows >=260 字符需 longPathAware 或明确报错）、~ 展开、UNC/网络盘（尽力）。
- 测量：跨平台测试集：临时目录创建特殊名 fixture；断言不崩溃、错误信息含路径。
- 依据：parser/index.ts untildify 支持 / 与 \；launcher.ts:262-272（Windows 命令拼接未转义，CLEANUP-LAUNCH-010）；platform.ts 路径常量。

### REQ-NFR-XPLAT-003 行尾与编码（G）
- 指标：读写文本（SII、日志、settings、controls.sii 修补）保持原行尾风格；输出 JSON/日志 UTF-8；不得把 CRLF 写出为 LF 或反之（P5 逐字节对照 controls 修补）。
- 测量：Windows/mac 文件字节对比；P1 测试覆盖（controls 修补）。
- 依据：REQ-PLAT CLEANUP-013（双空格）；launcher controls 修补；parser SII 解析。

### REQ-NFR-XPLAT-004 Windows 依赖（G）
- 指标：不依赖 PowerShell 执行策略/系统语言（或检测并降级）；tasklist/reg/cmd 调用失败有降级；无管理员权限时非安装功能可用（除 Program Files 写/防火墙规则）。
- 测量：CI/VM 移除非必需组件/限制策略；断言降级。
- 依据：REQ-PLAT CLEANUP-002；wp-6 §4。

### REQ-NFR-XPLAT-005 macOS 签名与权限（G）
- 指标：Gatekeeper 首次打开流程明确（右键打开或签名/公证）；插件 dylib 与游戏加载兼容；xattr/codesign 失败为 best-effort 且日志可见（不得静默）。
- 测量：新 macOS 用户配置/未公证包测试；P5 真机。
- 依据：REQ-PLAT CLEANUP-012；build/macos/Info.plist。

### REQ-NFR-XPLAT-006 Steam/游戏目录发现（G）
- 指标：支持 Steam 默认/自定义 library；ATS appid 270880；Windows registry 与 libraryfolders.vdf；macOS Steam 路径；找不到时允许用户手动指定（setup 页）；不得误识别其他游戏目录。
- 测量：fixture 目录布局/注册表 mock；P1 WP6 已测 darwin/win32 双跑。
- 依据：platform.ts:104-190；REQ-PLAT；launcher setup game-dir。

### REQ-NFR-XPLAT-007 插件 ABI/架构（G）
- 指标：Windows x64 DLL 与 macOS x86_64 dylib 可被 ATS 1.62.x 加载（SDK telemetry 1.00/1.01、input 1.00）；Apple Silicon 依赖 Rosetta；不提供 arm64 原生插件（游戏为 x86_64）。
- 测量：真实游戏加载 + 日志 telemetry init；P5 真机。
- 依据：plugin/codriver.cpp:828-873；wp-9 §7.4；B8。

### REQ-NFR-XPLAT-008 浏览器兼容（G）
- 指标：Chrome/Edge >= 最新-2、Safari >= 最新-2、Firefox（尽力）；WebGL2 可用（MapLibre 5.x 需要）；不支持时给出可读错误而非白屏；尊重 prefers-reduced-motion（T）。
- 测量：Playwright 3 浏览器 smoke；P5。
- 依据：REQ-WEB（无 SW/离线；WebGL）、MapLibre 版本；AJ/IDX。

### REQ-NFR-XPLAT-009 时区/区域设置（G）
- 指标：不依赖 OS locale 解析数字/日期；游戏时区由地图数据决定（GLOSSARY §3）；日志时间戳使用本机时区；跨时区旅行显示游戏本地时间。
- 测量：设置 TZ/LANG 变化跑集成测试；断言 API 值不变。
- 依据：server.ts:309-358（TZ_ABBR/tzAt）；REQ-WEB 时钟。

### REQ-NFR-XPLAT-010 CI 矩阵（G）
- 指标：P6 提供 3 平台 CI：windows-latest x64、macos-latest（arm64+Rosetta）、ubuntu-latest x64；每平台跑 Go 单测、集成（mock plugin）、构建产物 smoke；插件 harness 在 mac/win 运行（Linux 尽力）。
- 测量：CI 配置与运行记录；失败不得跳过（允许显式 skip 附原因）。
- 依据：master plan §8 风险；phase-1-report R2；wp-9 §9.2（Windows harness 需实现）。

### REQ-NFR-XPLAT-011 发布产物命名/校验（G）
- 指标：三平台产物命名含版本/平台/架构（如 ATS-Co-Driver-Setup-<ver>.exe、ATS-Co-Driver-<ver>-macOS.zip、ats-codriver-<ver>-linux-x64.tar.gz）；提供 SHA-256；版本单源。
- 测量：CI 产物清单检查；CLEANUP-LAUNCH-011。
- 依据：build/build.mjs:29-131；installer.iss AppVersion 1.0.4；03-known-defects:59。

### REQ-NFR-XPLAT-012 平台测试可复现（G）
- 指标：P3/P4 测试不依赖 mac 特有二进制（addon/harness 可跨平台编译或纯 Go 替代）；Wine/交叉编译不作为门禁；CI 缓存不得成为正确性依赖。
- 测量：干净 runner 冷跑；P6。
- 依据：wp-9 §7（插件 harness mac/POSIX）；parser 原生 addon（REQ-PARSER ADDON-006）。

---

## 6. REQ-NFR-OBS — 可观测性

### REQ-NFR-OBS-001 日志文件与位置（G）
- 指标：固定日志文件（用户数据目录下）：logs/server.log（server stdout/stderr）、logs/plugin.log（插件）、logs/launcher.log（launcher）；macOS Finder 启动另写 ~/Library/Logs/ATS-Co-Driver.out.log（保留 .old 一次）。
- 测量：检查文件生成/内容；跨平台路径符合 GLOSSARY §7。
- 依据：B7（实际路径/大小）；launcher.ts:57-59,683；plugin codriver.cpp:7-9,805-825。

### REQ-NFR-OBS-002 日志格式（G）
- 指标：human-readable 单行；server 行前缀 HH:MM:SS；plugin 行前缀 HH:MM:SS.mmm；plugin 1 Hz snap 行含 JSON 快照（snap {...}）；不得包含未转义换行（除显式错误堆栈）。
- 测量：正则校验 >=1000 行样本；P5。
- 依据：server.ts:75-76；plugin log_line（codriver.cpp:212）；B6/B7。

### REQ-NFR-OBS-003 日志级别（G）
- 指标：至少 info/warn/error 3 级；默认 info；级别可通过 env（如 CODRIVER_LOG_LEVEL）配置；error 到 stderr、info/warn 到 stdout（或全部文件，需文档化）。
- 测量：单元/集成：设置级别后各类日志出现/不出现。
- 依据：logger 行为（REQ-PARSER LOG-002）；原始 server console.log 无级别（现状差距）→ Go 版统一。
- 备注：本 REQ 针对 Go 成品；原实现多数 console.log 无级别为清理候选。

### REQ-NFR-OBS-004 必备事件（G）
- 指标：以下事件必须可日志检索（字段稳定，不用作文本逐字契约）：启动开始/地图数据加载开始+完成（耗时/节点数）、tiles ready、server ready+URL、插件连接/断开/重连、DLC 变化 rebuild、路线规划（耗时/距离/步数）、路由错误、HTTP 5xx、未捕获异常、WS 客户端连接/断开、语音失败、地图/语音下载进度与失败。
- 测量：场景回放核对日志关键字段。
- 依据：server.ts:274,581-605,980；launcher steps/log；plugin log；REQ-MAP/REQ-NAV。

### REQ-NFR-OBS-005 诊断入口（T）
- 指标：本地诊断信息（/api/meta 或同等 API 返回版本、map ready、plugin connected、DLC 状态、tile 缓存命中率、最近错误数）；不暴露隐私；不要求外网。
- 测量：GET 检查字段；P6。
- 依据：REQ-MAP/REQ-UIAPI（P2 并行）；现状 /api/meta 仅 135 B（B4）。

### REQ-NFR-OBS-006 日志轮转/上限（G）
- 指标：单文件 <= 20 MB、总日志 <= 50 MB；超出轮转（.1/.2…）或截断；不丢最近一次启动日志（至少保留当前 + 上一次）。
- 依据：B7（6.3 MB plugin.log）、CLEANUP-LAUNCH-015（每次覆盖）、plugin 每次截断；REL-006。
- 验收：长跑/多次启动测试。

### REQ-NFR-OBS-007 隐私（G）
- 指标：日志不得包含个人信息、SteamID/账号、游戏存档内容、telemetry 之外输入内容；路径可含用户名但可选脱敏；不上传。
- 依据：SEC-006；evidence README（仅用户自身遥测且仅本机）。

### REQ-NFR-OBS-008 崩溃/错误上下文（G）
- 指标：未捕获异常记录堆栈 + 最近 20 条上下文日志；不无限重启（避免日志爆炸）；退出码非 0 可被 launcher 捕获并显示错误页。
- 依据：wp-7 §4.1（单例无关闭/不可测）、launcher 错误页；REL-008。

---

## 7. REQ-NFR-SEC — 安全

### REQ-NFR-SEC-001 威胁模型（G，需求记录）
- 行为：信任边界 = 本机用户 + 同一局域网（家庭 Wi-Fi）。Co-Driver **不面向互联网**；无账号/云同步/遥测服务。攻击者模型：本机其他进程（低权限）、同 LAN 设备（可访问 8080）。不防：本机管理员、物理访问、游戏/Steam 被攻陷。
- 测量/验收：P2 评审记录 + SEC-010 清单。
- 依据：installer.iss（firewall 规则）；plugin 仅 loopback；master plan D3。

### REQ-NFR-SEC-002 监听地址矩阵（G）
- 指标：plugin 仅绑定 127.0.0.1:25555（IPv4 loopback，不接受非环回）；server 绑定 0.0.0.0:8080（允许 LAN 平板）且可配置端口（CODRIVER_PORT）；setup 页仅 127.0.0.1；不得绑定 IPv6 通配（除非显式需求）。
- 测量：lsof/netstat/ss 检查监听地址；mac 真机观测。
- 依据：plugin codriver.cpp:772；server.ts:2895；launcher.ts:675。

### REQ-NFR-SEC-003 局域网访问控制（G）
- 指标：Windows 安装器自动创建入站规则 remoteip=localsubnet（仅本地子网；不改全局策略；卸载删除）；macOS 无自动规则（文档提示）；server 不做 IP 白名单但不得额外暴露端口；非本机访问必须经 8080（不允许直连 25555）。
- 测量：netsh 规则导出/卸载检查；LAN 设备访问验证；非 LAN 来源不可达（P5 人工/CI 说明）。
- 依据：installer.iss netsh；plugin loopback；master plan “仅本机/局域网”。

### REQ-NFR-SEC-004 鉴权/加密现状（G，P2 决策）
- 指标：当前设计**无鉴权、无 TLS**（LAN 信任模型）；P2 必须明确接受风险或提出最低成本加固（共享 token/Origin 检查）；若加固：token 不写日志、失败限速；若保持：文档明确“不要端口映射到公网/不要在不可信 Wi-Fi 使用”。
- 测量：安全评审 + 配置检查。
- 依据：REQ-PLUG-091（本机信任、无鉴权/TLS）；server 全 API 无 auth（server.ts:2518-2740）；REQ-WEB 连接页无凭证。

### REQ-NFR-SEC-005 路径/资源访问限制（G）
- 指标：静态文件仅从应用目录提供；路径含 .. 拒绝（server 403、plugin 403）；不得跟随符号链接出应用目录（Go 版规范化路径）；URL 长度上限但不得静默映射到其他文件（plugin 250 字符截断缺陷 -> 拒绝/400）。
- 测量：路径遍历/超长 URL 测试集；P5。
- 依据：server.ts:2727-2742（rel.includes('..') -> 403）；plugin codriver.cpp:614-640（'..' 检查、250 截断）；REQ-PLUG-092。

### REQ-NFR-SEC-006 出站网络白名单（G）
- 指标：仅允许以下出站（失败不影响主功能）：(a) 首次语音下载 https://huggingface.co/rhasspy/piper-voices/...（用户可跳过/重试）；(b) 用户点击错误报告时打开浏览器到 GitHub issue 页（不自动上传文件）；(c) 无其他自动外呼（无遥测/无更新检查/无广告）。所有出站超时 <= 30 s，失败日志一次。
- 测量：网络抓包/代理白名单测试（mock DNS 失败）；P5。
- 依据：launcher.ts:50-51,595-605、:436；evidence README。

### REQ-NFR-SEC-007 数据本地性/隐私（G）
- 指标：游戏数据、地图、语音、日志、settings 全部存本机用户数据目录；不向任何服务上传游戏资产/遥测快照（除用户主动打开 GitHub issue 时由用户确认的文本）；卸载时用户可选删除 map/voice/settings。
- 测量：出站流量检查 + 卸载脚本行为；P5。
- 依据：evidence README；installer.iss 卸载注释；launcher 卸载脚本。

### REQ-NFR-SEC-008 输入注入面（G）
- 指标：任何可访问 8080 的 LAN 客户端可通过 HTTP/WS 触发游戏输入（press/hold，53 mix）；必须：插件未连接时不执行、非法 mix 忽略并限速日志（<=1/秒）、hold 上限 6000 ms、不提供任意键/文本注入；P6 评估 LAN 鉴权（SEC-004）。
- 测量：恶意/越权请求测试；REQ-PLUG 1.2。
- 依据：server pressPlugin；plugin queue_press（codriver.cpp:443-454）；REQ-PLUG-CLEANUP-04。

### REQ-NFR-SEC-009 依赖与供应链（G）
- 指标：Go 版依赖最小化（无 Node 运行时；原生 addon 用纯 Go 或受控 cgo）；锁定依赖版本/校验和；许可证合规（GPL-3.0 主体 + 第三方 notices）；构建可复现。
- 测量：go.mod/go.sum 审计 + 构建复现；P6。
- 依据：build/build.mjs:100-129（licenses/notices）；03-known-defects:60；master plan §3.3。

### REQ-NFR-SEC-010 安全评审清单（T）
- 指标：P2 完成可执行清单：监听矩阵、无 auth 风险接受、路径穿越、输入注入、出站白名单、卸载数据删除、日志隐私、依赖审计、防火墙规则、更新/签名；P6 CI 自动覆盖可自动化项（路径/注入/监听）。
- 测量：清单勾选 + 自动化子集。
- 依据：SEC-001..009；REQ-PLUG-091/092。

---

## 8. REQ-NFR-PKG — 打包与依赖

### REQ-NFR-PKG-001 安装包体积（G）
- 指标：Windows 安装包 <= 120 MB；macOS zip <= 110 MB；Linux tar.gz <= 80 MB（均不含用户数据：地图/语音/日志）。原实现基线 macOS zip 56.6 MB（含 Node 运行时）；Go 版应更小（无 Node 运行时）；目标 T <= 60 MB。
- 测量：CI 构建产物 ls；B7。
- 依据：dist/ATS-Co-Driver-1.0.4-macOS.zip=56,609,176 B；build/build.mjs。

### REQ-NFR-PKG-002 运行时依赖（G）
- 指标：Go 成品不依赖 Node/npm/tsx；唯一可选外部运行时为系统 TTS（say/PowerShell）；原生库（libdeflate/cityhash）编译进二进制或随包；不要求用户安装额外组件（VC++ runtime 除外，若需则安装器内置/文档说明）。
- 测量：干净虚拟机安装运行；P6。
- 依据：master plan 目标；build 现状依赖捆绑 Node；parser 原生 addon。

### REQ-NFR-PKG-003 用户数据布局（G）
- 指标：用户数据目录（GLOSSARY §7）与程序目录分离；卸载默认保留用户数据（用户选择删除）；升级不覆盖 settings（除显式迁移）；map/voice 可在设置页/卸载页清理。
- 测量：安装->运行->升级->卸载流程脚本；P6。
- 依据：installer.iss；launcher 路径；REQ-UIAPI settings。

### REQ-NFR-PKG-004 版本单源（G）
- 指标：版本号仅在 1 处定义（如 version 文件），构建/安装器/launcher/UI 均读取同源；--version 与安装包名一致；P6 CI 断言一致。
- 测量：脚本对比产物文件名/HTTP /api/meta.version/安装器版本。
- 依据：03-known-defects:59（VERSION 双源）；CLEANUP-LAUNCH-011。

### REQ-NFR-PKG-005 资源清单（G）
- 指标：安装包含：server/launcher（Go）、parser/generator（Go）、web 静态资产、MapLibre 资产（版本固定）、插件二进制（Win/mac）、Piper 引擎（Win/mac）、图标/许可证/README；不含：语音模型（首次下载 60 MB）、地图数据（用户本机生成）、游戏资产。
- 测量：安装包文件清单 + 大小项；P6。
- 依据：build/build.mjs:1-131；installer.iss [Files]；voice 下载设计（launcher.ts:595-605）。

### REQ-NFR-PKG-006 安装/卸载权限（G）
- 指标：Windows 安装需管理员（Program Files + 防火墙规则）；卸载删除插件（plugin-paths.txt 记录）、防火墙规则、可选用户数据；macOS 用户级安装（/Applications 可写时无需 sudo）；卸载脚本不破坏游戏文件（仅删自己安装的插件并校验路径）。
- 测量：VM 安装/卸载；人工 mac；P6/R2。
- 依据：installer.iss；build/macos/uninstall.command；launcher plugin-paths（REQ-LAUNCH）。

### REQ-NFR-PKG-007 数字签名/公证（T/P2 决策）
- 指标：Windows exe/dll 与 macOS app/dylib 的签名策略（证书/公证）；未签名时安装/首次运行提示明确；P2 记录决策与成本。
- 测量：签名验证工具；P6。
- 依据：wp-6 §4.7（插件 best-effort codesign）；installer.iss 无签名段。

### REQ-NFR-PKG-008 构建可复现/CI 缓存（G）
- 指标：同一 commit + 锁定工具链在干净 CI runner 重建产物 hash 一致（时间戳类可剥离）；构建脚本不含本机绝对路径/用户名；P6。
- 测量：CI 两次构建 hash 对比。
- 依据：build.mjs 依赖本地 node/piper 路径参数；REQ-NFR-MAINT-002。

---

## 9. REQ-NFR-UX — 交互非功能

### REQ-NFR-UX-001 首屏可用时间（G）
- 指标：局域网平板打开 dashboard URL 到地图可交互 <= 3 s（热 tiles）；连接页 <= 1 s。
- 测量：Playwright/真机（LAN 300 Mbps 5GHz）。
- 依据：B9；PERF-013；REQ-WEB 加载顺序。

### REQ-NFR-UX-002 重连/错误提示（G）
- 指标：断线后 <= 2 s 显示 “Reconnecting to PC…”（或等价）；恢复后自动隐藏；任何 API 失败有 toast/label 提示且不阻塞地图；错误文案可本地化（当前英文）。
- 测量：app 集成测试 + 浏览器场景。
- 依据：REQ-WEB（WS 1500 ms 重连/badge）；PERF-016。

### REQ-NFR-UX-003 控件可达性与安全区（G/T）
- 指标：触控目标 >=44x44 CSS px（主要按钮）；尊重 safe-area；landscape/portrait 布局不重叠；关键操作（Enter/建议/结束路线）误触防护（长按/确认，现有 hold 机制）。
- 测量：真机/浏览器布局断言 + 截图。
- 依据：REQ-WEB §0/布局键；wp-8 测试。
- 备注：T 级；P5 真机基准。

### REQ-NFR-UX-004 振动/声音提示（G）
- 指标：与 REQ-WEB 常量一致（junction/超速/建议/到达振动模式；语音输出受用户设置控制）；设备不支持时静默降级（不报错）。
- 测量：P1 WP8 mock 分支 + P5 真机。
- 依据：REQ-WEB（振动模式）、REQ-WEB 语音设置。

### REQ-NFR-UX-005 无离线要求（G）
- 指标：不实现离线缓存/Service Worker（REQ-WEB-006 明确）；断网仅影响语音下载与首次地图构建，不影响已就绪后的本地导航；PWA manifest 存在但无 SW。
- 测量：断网场景测试。
- 依据：REQ-WEB-006；IDX。

---

## 10. REQ-NFR-MAINT — 可维护性与 CI

### REQ-NFR-MAINT-001 测试与覆盖率门禁（G）
- 指标：Go 版单元+集成测试覆盖需求（REQ 追踪矩阵 100%）；行覆盖率目标（P6 定稿）>=90%（核心域 parser/navigation/routing >=95%）；go vet/静态检查零错误；P6 CI 门禁。
- 测量：CI 覆盖率报告；P6。
- 依据：master plan P6 门禁；P1 基建。

### REQ-NFR-MAINT-002 构建单源/脚本去重（G）
- 指标：三平台构建使用同一 Go 构建脚本/配置（无 build.mjs/build-macos.mjs 式 70% 重复）；工具链版本固定；本机路径参数化。
- 测量：仓库检查 + CI。
- 依据：03-known-defects:59；CLEANUP-LAUNCH-011；REQ-NFR-PKG-008。

### REQ-NFR-MAINT-003 依赖策略（G）
- 指标：Go 依赖白名单（地图投影 proj4 等价、turf 等价、geojson-vt/vt-pbf 等价、WebSocket 库等）；原生依赖最小（libdeflate/cityhash 可选）；不得引入 Node/地图渲染运行时到服务端；许可证清单自动生成。
- 测量：go.mod 审计 + notices 生成。
- 依据：REQ-PARSER ADDON-006；REQ-MAP；REQ-WEB（maplibre 仅前端）。

### REQ-NFR-MAINT-004 文档/ADR（G）
- 指标：重大技术选择（Go 插件 ABI 方案、cgo 取舍、投影算法实现、pbf 编码）有 ADR；公开接口有 GoDoc；行为差异（bug-for-bug 保留项）登记到 P5 对照表。
- 测量：文档清单 + P5 对照表。
- 依据：master plan §8 风险；P5 对照要求。

---

## 11. 基线测量记录（2026-12-03，参考机 R1）

| 编号 | 指标 | 值/方法 | 证据 |
|---|---|---|---|
| B1 | server 地图加载+索引 | map data ready **3 s**；tiles ready +**1 s**；ready 日志 +1 s；数据：parser JSON 26 文件 270 MB、304,150 nodes、41,675 roads、66,656 graph nodes、571 service areas、44,137 road pieces->12,041 lines（70 guards 全开） | 本机 server 实跑（CODRIVER_PORT=18080/18081，CODRIVER_HOME=真实用户目录，只读）；日志 18:55:54-18:55:56 / 18:56:14-18:56:15 |
| B2 | server RSS | **1,082,896 KB ≈ 1.06 GiB**（全图+全 guards、无 dashboard 连接、启动后 5 s；tiles 请求后 1,083,632 KB） | ps -o rss -p（本机实跑） |
| B3 | 瓦片延迟/大小 | 冷 10–26 ms（tile 955 B/19,594 B/320,585 B）；热 0.7–1.0 ms | curl -w 本机（z=8/12/5 样本） |
| B4 | 只读 API | /api/meta 1.9 ms/135 B；/api/cities 0.9 ms/4,516 B | curl -w 本机 |
| B5 | launcher warm 流程 | 6 s（12:02:40 [game/plugin/map/voice ok] -> 12:02:46 [server] ok Running）；setup 页面立即监听 | logs/launcher.log、logs/server.log |
| B6 | 频率 | 插件 state 推送 ~60 Hz（16 ms sleep；实测 5 帧 ~80 ms）；server state 10 Hz（100 ms）；pos 按插件帧转发；插件 snap 日志 1 Hz（6,095 snap / 6,314 行，6.3 MB） | 源码常量 + plugin.log 统计 |
| B7 | 磁盘/体积 | 用户数据 407 MB：map 341 MB（parser 270 + gen 68）、voice 60 MB（en_US-amy-medium.onnx 63,221,984 B）、logs 6 MB；macOS 发布 zip 56,609,176 B（54 MB） | du/ls 本机 |
| B8 | 插件硬限制 | 43 channel、4 event、24 configuration 槽、53 input mix、4,096 B 客户端帧、64 客户端注册表（POSIX）、5 s socket 超时、1,500 ms shutdown、default hold 120 ms / max 6,000 ms | REQ-PLUG §1.1/1.2；plugin 源码 |
| B9 | Web 常量 | state 10 Hz、pos ~60 Hz、WS 重连 1.5 s、地图 minZoom 3/maxZoom 18/maxPitch 60、无 Service Worker/离线 | REQ-WEB §0/§4；app.js |
| B10 | server DLC/瓦片维护 | DLC 检测周期 30 s；tileCache 4,000 条；ETag 每次启动/重建变化；geojsonvt maxZoom 15/indexMaxZoom 4/tolerance 3/buffer 64 | server.ts:470-475,514-561,581-605 |

---

## 12. 未决问题（P2/P5 需回填）

1. Q-NFR-01：首次完整打图耗时未实测（本机 map 已存在）→ P2 在参考机跑一次 parser+generator 全流程并回填 PERF-006 基线，同时给出 Go 版目标。
2. Q-NFR-02：路线规划延迟无聚合实测（有逐次日志但未采集）→ P5 脚本采样 >=30 条路线回填 PERF-011。
3. Q-NFR-03：launcher/打图峰值内存未测 → P2 实测回填 MEM-005。
4. Q-NFR-04：Go 版内存目标（MEM-001 <=700 MB）需 P4 原型验证；若全量常驻不可行，考虑 mmap/分片索引并重新定义 PERF-003/008 权衡。
5. Q-NFR-05：Windows/Linux 参考机的允许劣化系数（建议 <=1.5x R1）需 P6 CI 校准。
6. Q-NFR-06：SEC-004 是否引入最低成本鉴权（token）与 TLS：P2 安全评审决策。
7. Q-NFR-07：本地化（非英文 UI/日志/语音）是否属 NFR 范围：当前产品仅英文，P2 明确是否列入 P6。
8. Q-NFR-08：离线/弱网（LAN 丢包 5%）下的可用性目标需 P5 实测后定义。
