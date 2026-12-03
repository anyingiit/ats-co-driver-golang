# TRACEABILITY-NFR — REQ-NFR 88 条 ↔ 证据 ↔ 接口 ↔ P5/P6 验证映射

| 项目 | 值 |
|---|---|
| 状态 | P2 草案（2026-12-03，libs-base-io agent；任务 P2-gate / task-46） |
| 对应需求 | docs/refactor/04-requirements/REQ-NFR.md（**88 条**：PERF 18 / MEM 5 / CONC 8 / REL 10 / XPLAT 12 / OBS 8 / SEC 10 / PKG 8 / UX 5 / MAINT 4；G=门禁指标、T=目标指标、B=观察基线） |
| 证据源 | P1-WP1..WP10 报告（reports/wp-*.md）与测试、docs/refactor/02-baseline.md、03-known-defects.md、evidence/、REQ-NFR §11 基线表、REQ-UIAPI / REQ-TEL / REQ-SUG / REQ-WEB / REQ-PLUG / REQ-LAUNCH / REQ-PLUG 交叉项 |
| 接口锚点 | platform.ts、build.ts、launcher.ts、map.ts、web.ts、plugin.ts、navigation.ts、libs.ts；**server.ts / protocol.ts 尚未建立**（INTERFACE-INDEX §7 IF-IDX-05），相关行标「待建」 |
| P5/P6 计划 | TBD-NFR-<CAT>-<NNN>（88 个，与 REQ 1:1）；P5 实测/审计脚本 + P6 三平台 CI 矩阵；分类计划见 §4 |
| 门禁联动 | interface-gate C6 要求每个 REQ-*.md 有 TRACEABILITY-*.md（本文件补 NFR 缺口）；C6 剩余缺口只剩 TRACEABILITY-BUILD.md（非本任务范围） |
| 关联 | REQ-NFR.md（行为/指标权威）、INTERFACE-INDEX.md §5-§7、ADR.md（ADR-001/002/003/007/008）、phase-2-plan.md、STATUS.md |

## 0. 口径与证据等级

| 记号 | 含义 | 在本文件中的取证方式 |
|---|---|---|
| G（门禁） | P6 CI 必须自动测量并通过 | P5 建立测量脚本/审计；P6 CI 阈值门禁（本文件 TBD-NFR-* 交付） |
| T（目标） | 目标值，P5/P6 测量记录；未达标需 ADR/风险登记 | P5 测量记录 + ADR；不阻塞 P2 |
| B（基线） | 原实现/本机实测值（REQ-NFR §11） | 只作对照，不作 Go 门禁 |
| E1 P1 测试 | P1 套件已有功能性断言（非指标量化） | reports/wp-*.md + src/ 测试路径 |
| E2 P1 报告/基线 | P1 报告中的测量/基线（B 值、规模、粗测） | reports/wp-*.md、REQ-NFR §11、WP 报告 |
| E3 待 P5/P6 | P1 无自动证据，需 P5 实测或 P6 CI | TBD-NFR-* 计划；§4 分类方案 |

**映射规则**：一条 REQ 可同时具备 E1/E2/E3（功能有测试、指标未量化）；「证据」列给出最具体 P1 来源；「接口锚点」为语言中立接口文件（Go 包映射见各 companion doc）；「P5/P6 计划」= TBD-NFR 编号 + 验证方式。

**REQ 唯一性**：本文件逐条列出 88 个 canonical ID（REQ-NFR.md 的 `### REQ-NFR-<CAT>-NNN`）；interface-gate C6 已校验 REQ ID 无重复/无占位符。

## 1. 证据源清单（P1 已存在的证据面）

| # | 证据源 | 内容 | 覆盖类别 |
|---|---|---|---|
| 1 | reports/wp-1-libs-base-io.md | libs/base+io 覆盖率、日志/序列化/错误行为测试 | OBS、REL、MAINT |
| 2 | reports/wp-2-libs-map.md | 投影/几何/预制件/线算法测试（性能相关函数） | PERF（算法面）、REL |
| 3 | reports/wp-3-navigation.md | 路线/搜索/步骤/ETA 功能与规模 | PERF-011、REL、MAINT |
| 4 | reports/wp-4-parser.md | parser 功能/真实数据流程/输出确定性 | PERF-006、REL-007、MAINT |
| 5 | reports/wp-5-generator.md | graph/map/sprites 生成、真实 graph 规模（~5.3 s） | PERF-006/007、MEM-005、REL-007 |
| 6 | reports/wp-6-app-platform-launcher.md | launcher 启动/setup/单实例/steam/平台分支（darwin+win32 双跑） | PERF-001/005、CONC-001、XPLAT-002..006 |
| 7 | reports/wp-7-app-server.md | server HTTP/WS/路由/DLC/game.log/并发/长会话相关功能测试 | PERF-002..004/008..012、CONC、REL、OBS、SEC |
| 8 | reports/wp-8-web.md | 仪表盘渲染/相机/重连/控件/语音分支/无 SW | PERF-013、UX-001..005、XPLAT-008 |
| 9 | reports/wp-9-plugin.md | SCS 插件 harness（通道/事件/config/input/日志/生命周期/WS 限制） | PERF-014..018、MEM-003、REL、OBS、SEC |
| 10 | reports/wp-10-build.md | 构建脚本/产物/资源复制/版本/安装（Windows/macOS） | PKG-001..008、XPLAT-010..012 |
| 11 | docs/refactor/02-baseline.md | P1 基线：测试/覆盖率/真实数据规模 | 全部（B 基线） |
| 12 | docs/refactor/03-known-defects.md | 已知缺陷与清理候选（日志轮转/版本双源/防火墙/路径等） | REL-006、PKG-004、SEC-003、XPLAT-004 |
| 13 | reports/phase-1-report.md + src/scripts/phase1-gate.sh、coverage-gate.mjs | P1 覆盖率/门禁证据（MAINT-001 的 P1 形态） | MAINT-001 |
| 14 | src/plugin/test/harness.cpp | 插件行为 harness（77 项；PERF/MEM/CONC/REL 的插件侧功能证据） | PERF-014/015/018、MEM-003、CONC-007、REL-002 |
| 15 | REQ-NFR §11 基线表（B1..B8） | 本机真实测量：启动/加载/打图/瓦片/体积/内存/日志 | PERF/MEM/PKG（B 值） |
| 16 | ADR-001/002/003/007/008 | 平台矩阵、线上契约冻结、setup 修正、并发 route、基础库契约 | XPLAT、CONC-005、OBS-003、SEC |
| 17 | REQ-UIAPI / REQ-TEL / REQ-SUG / REQ-WEB / REQ-PLUG / REQ-LAUNCH | 协议/遥测/建议/浏览器/插件/启动的行为契约（NFR 的关联域） | PERF-012/013/016、CONC-002/003/008、OBS-004、UX、SEC-008 |
| 18 | evidence/（bug2-bearing-samples.json 等） | P5 回归黄金样本（部分指标的可复用真实样本） | REL/PERF（P5 对照） |

## 2. 统计总览

### 2.1 按类别与指标类型

| 类别 | 名称 | 数量 | 类型分布 |
|---|---|---|---|
| PERF | 性能 | 18 | G:14，T:3，G/T:1 |
| MEM | 内存 | 5 | G/T:2，G:2，T:1 |
| CONC | 并发与吞吐 | 8 | G:7，T:1 |
| REL | 可靠性与降级 | 10 | G:8，T:2 |
| XPLAT | 跨平台 | 12 | —:1，G:11 |
| OBS | 可观测性 | 8 | G:7，T:1 |
| SEC | 安全 | 10 | G，需求记录:1，G:7，G，P2 决策:1，T:1 |
| PKG | 打包/依赖 | 8 | G:7，T/P2 决策:1 |
| UX | 交互非功能 | 5 | G:4，G/T:1 |
| MAINT | 可维护性/CI | 4 | G:4 |
| **合计** | — | **88** | G:71，T:9，G/T:4，—:1，G，需求记录:1，G，P2 决策:1，T/P2 决策:1 |

### 2.2 证据等级与接口锚点覆盖

| 指标 | 值 | 说明 |
|---|---|---|
| 有 P1 测试证据（E1） | 32 / 88 | 功能性断言（多为 CONC/REL/OBS/SEC 的测试面） |
| 有 P1 报告/基线（E2） | 69 / 88 | WP 报告测量或 REQ-NFR §11 B 值 |
| 需 P5/P6 实测（E3） | 73 / 88 | 指标本身在 P1 无自动量化 |
| 接口锚点含「待建」 | 41 / 88 | 依赖 server.ts / protocol.ts（IF-IDX-05） |
| TBD-NFR 计划 | 88 / 88 | 与 REQ 1:1，编号 TBD-NFR-<CAT>-<NNN> |

> 说明：E1/E2 可叠加（同一 REQ 既有功能测试、又有基线测量），故 E1+E2+E3 之和大于 88。P1 仅 darwin/arm64 环境，Windows/macOS 真机项记 E3（P5），三平台 CI 项记 P6。

## 3. REQ-NFR → 证据 → 接口 → P5/P6 矩阵（88 条，按类别）

### 3.1 REQ-NFR-PERF — 性能（18 条；G:14，T:3，G/T:1）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-PERF-001 | G | 双击启动到浏览器可打开 http://127.0.0.1:8080/setup 的时间 <= 2 s（P95，热；冷 <= 4 s）。 | WP6 报告：launcher 启动步骤/时序测试；基线 B5（setup 服务立即监听，warm 全流程 6 s，REQ-NFR §11） | platform.ts + launcher.ts | TBD-NFR-PERF-001：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-002 | G | server 进程启动到 /api/meta 首次 200 <= 3 s（P95；冷 <= 6 s）。注意：地图数据加载是后台进行，见 PERF-003。 | WP7 报告：server 启动/日志（B1 基线）；bootstrap-defaults 测试覆盖启动路径 | server.ts（待建 IF-IDX-05） | TBD-NFR-PERF-002：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-003 | G | 参考数据量（B1：parser JSON 26 文件/270 MB、graph 66,656 节点、571 service areas、70 guards 全开）下，server 日志 “map data ready” <= 8 s（P95，热；冷 SSD <= 20 s）。 | WP7 报告：map data ready 3 s 基线（B1）；WP3T loader 测试（功能面） | server.ts（待建 IF-IDX-05） + map.ts | TBD-NFR-PERF-003：P5 打点 map data ready；P6 CI 参考数据/裁剪 fixture 阈值 |
| REQ-NFR-PERF-004 | G | 从 map data ready 到 “ATS Co-Driver ready: open …” 日志（tiles ready + action spots + WS 就绪）<= 4 s（P95，热；冷 <= 10 s）。 | WP7 报告：ready 日志 1–2 s 基线（B1） | server.ts（待建 IF-IDX-05） | TBD-NFR-PERF-004：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-005 | G | 游戏已安装 + 插件已装 + 地图最新 + 语音就绪的 warm 路径，launcher 启动到 server ready <= 15 s（P95）。 | WP6 报告/B5：warm 全流程 6 s 基线；launcher 步骤与 setup 测试 | platform.ts + launcher.ts | TBD-NFR-PERF-005：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-006 | T | 参考游戏数据（ATS 1.x + 全部已购 DLC，约 20–40 GB .scs）完成 parser->graph->map->icons 全流程 <= 30 min（T，R1）；单阶段各类 <= 15 min。 | WP4/WP5 报告：真实 parser/graph 数据耗时（graph ~5.3 s，wp-5 graph-real）；全流水线暂无门禁数字 | build.ts + generator.ts + map.ts | TBD-NFR-PERF-006：P5 真实数据全流水线计时；P6 CI 分类 fixture 预算 |
| REQ-NFR-PERF-007 | T | 仅 DLC 变化触发 rebuild（tiles/routing/stations）<= 5 s（P95，参考数据量）。 | WP7 dlc-timers：DLC 变化触发 rebuild 的功能测试；耗时未量化（P5） | launcher.ts + map.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-PERF-007：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-008 | G | GET /tiles/{z}/{x}/{y}.pbf：冷（首次该 tile）P50 <= 50 ms、P95 <= 200 ms；热（缓存命中）P95 <= 5 ms（单客户端，R1）。 | WP7 http-routes：/tiles 功能测试；无延迟采样（P5；REQ-NFR 注释 z5 ~313 KB） | map.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-PERF-008：P5 30 tile curl -w 采样；P6 CI tile 延迟门禁 |
| REQ-NFR-PERF-009 | G | 单个 tile 响应 P95 <= 350 KB、max <= 1 MB（当前实现注释按 ~300 KB 设计，实测 z5 313 KB）。 | WP7 http-routes：瓦片功能测试；大小为 P5 采样（B7 注释） | map.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-PERF-009：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-010 | G | GET /api/meta、/api/cities、/api/search?q=短串（<=3 字符返回为空）、/api/mapdlc：P95 <= 20 ms（参考数据量，单客户端）。 | WP7 http-routes：/api/meta、/api/cities、/api/search、/api/mapdlc 功能测试；延迟 P5 | server.ts（待建 IF-IDX-05） + map.ts | TBD-NFR-PERF-010：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-011 | G | POST /api/route（或内部 replan）在已加载全图、单客户端下：P50 <= 300 ms、P95 <= 1 s、max <= 3 s（跨州长途）；短途 P95 <= 300 ms。 | WP7 routing + WP3 报告：真实图（66k 节点）路线规划功能/规模；耗时 P5 | navigation.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-PERF-011：P5 端点/内部计时（跨州/短途）；P6 CI 路线延迟门禁 |
| REQ-NFR-PERF-012 | G | 插件每次位置更新到所有已连接 dashboard 收到 pos 消息：P95 <= 50 ms（本机 loopback，1/8 客户端）；state 快照 10 Hz 周期抖动 <= ±10 ms。 | WP7 network/pos 测试 + WP8 消费侧测试；端到端延迟 P5 harness 双跑 | server.ts（待建 IF-IDX-05） + protocol.ts（待建 IF-IDX-05） + web.ts | TBD-NFR-PERF-012：P5 harness 双跑 1000 帧延迟；P6 CI loopback SLA |
| REQ-NFR-PERF-013 | G/T | 参考平板（iPad 或等价 60 Hz 浏览器，LAN 5 GHz）地图跟随/pan/zoom：平均 >= 50 fps、P95 帧时长 <= 25 ms（G 目标 >=30 fps 且无 >200 ms 长任务）；初始可交互（首帧 tile 渲染）<= 3 s（热 tiles）。 | WP8 报告：渲染/相机/地图交互测试；fps 未量化（P5 Playwright trace） | web.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-PERF-013：P5 Playwright Performance trace；P6 CI 浏览器帧率 smoke |
| REQ-NFR-PERF-014 | G | 43 telemetry callback + input 回调每帧总 CPU <= 2 ms（P95，单核折算）或 <= 1.5% 游戏帧预算（60 fps 16.7 ms 下 <= 0.25 ms/帧均值）；WS state 序列化+发送 <= 1 ms/帧（43 通道、无 8+ 客户端）。 | WP9 报告/harness：插件回调语义与粗测；CPU/帧预算 P5/P6 benchmark（llvm/计时） | plugin.ts + protocol.ts（待建 IF-IDX-05） | TBD-NFR-PERF-014：P5/P6 harness benchmark（禁止改产品行为） |
| REQ-NFR-PERF-015 | G | 浏览器按钮/WS 命令 -> 游戏内输入生效：P95 <= 100 ms（本机链路：浏览器->server->plugin->游戏输入回调）；hold 默认 120 ms、上限 6000 ms（REQ-PLUG）。 | WP7 http-routes（press 转发）+ WP9 input harness；端到端延迟 P5 | plugin.ts + protocol.ts（待建 IF-IDX-05） | TBD-NFR-PERF-015：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-016 | G | 插件断线 -> server 检测 <= 2.5 s；server 恢复 -> dashboard connected 且 state 刷新 <= 1 s；浏览器 WS 断开 -> 重连成功 <= 4 s（重连间隔 1.5 s）。 | WP7 network 重连测试 + WP9 插件生命周期；SLA P5 | server.ts（待建 IF-IDX-05） + plugin.ts + web.ts | TBD-NFR-PERF-016：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-017 | G | 插件 1 Hz snap 日志写盘平均 <= 0.2 ms/次、单行 <= 4 KB；server 每 10 s 日志量 <= 50 KB；总日志增长 <= 10 MB/小时（原实现 plugin.log 实测 6.3 MB / ~1.75 h ≈ 3.6 MB/h，含 1 Hz snap 与事件） | WP7/WP9 日志实现（plugin 1 Hz snap）；开销 P5 长跑 | plugin.ts + platform.ts | TBD-NFR-PERF-017：P5 用 scripts/nfr/perf 采样 P50/P95（>=30 样本）并与基线对照；P6 CI 参考 runner 同脚本 + 阈值（G 项门禁） |
| REQ-NFR-PERF-018 | T | plugin configuration 属性总大小上限 Q（P2 定，建议 <= 64 KB）；state JSON 单帧 <= 256 KB（含配置）；超过则截断/省略并记一次告警（不得每帧刷日志）。 | WP9 §6.3：当前无上限（70 KB 配置 → 70,925 B/帧 @60 Hz）；P2 定 Q + P5 注入测试 | plugin.ts + protocol.ts（待建 IF-IDX-05） | TBD-NFR-PERF-018：P2 定 Q；P5 注入 70 KB 配置断言；P6 CI 帧大小上限 |

### 3.2 REQ-NFR-MEM — 内存（5 条；G/T:2，G:2，T:1）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-MEM-001 | G/T | 全图（B1 数据量）加载完成并服务 8 客户端时 RSS <= 700 MB（P95，1 h 长跑）；上限（G）<= 1.2 GB。 | REQ-NFR §11 B2：原实现 RSS 1.06 GiB；P1 无 Go/自动测量 → P5 | server.ts（待建 IF-IDX-05） + libs.ts | TBD-NFR-MEM-001：P5 8 客户端 1 h RSS/斜率；P6 CI 内存上限 |
| REQ-NFR-MEM-002 | G | CI 裁剪 fixture（例如 1 州/5 MB parser JSON）下 RSS <= 200 MB（P95）。 | 无 P1 量化；需 P2 生成裁剪 fixture → P5/P6 | server.ts（待建 IF-IDX-05） | TBD-NFR-MEM-002：P5 进程 RSS/heap 长跑采样（10 min + 1 h 斜率）；P6 CI 进程监控 + 上限断言 |
| REQ-NFR-MEM-003 | G | 插件 dll/dylib 常驻内存增量 <= 20 MB（P95）；configuration/events 存储 <= 1 MB；1 h 斜率 <= 0.1 MB/min（无每帧增长）。 | WP9 报告：插件常驻/配置存储（B8 常量）；P5 harness RSS | plugin.ts | TBD-NFR-MEM-003：P5 进程 RSS/heap 长跑采样（10 min + 1 h 斜率）；P6 CI 进程监控 + 上限断言 |
| REQ-NFR-MEM-004 | G/T | dashboard 8 h 导航 JS heap <= 300 MB（T <= 200 MB），无持续增长（10 min 斜率 <= 1 MB/min）；tile 缓存与 marker 数量有界（服务端 tileCache 4,000）。 | WP8 报告：浏览器长跑/heap 未量化 → P5 Playwright/CDP | web.ts | TBD-NFR-MEM-004：P5 浏览器 8 h heap；P6 CI CDP heap smoke |
| REQ-NFR-MEM-005 | T | 首次打图 launcher+parser+generator 峰值 RSS <= 4 GB（T；R1 36 GB）；浏览器 setup 页面 <= 100 MB。 | REQ-NFR §11：生成器内存未量化 → P5 逐秒采样 | launcher.ts + build.ts | TBD-NFR-MEM-005：P5 进程 RSS/heap 长跑采样（10 min + 1 h 斜率）；P6 CI 进程监控 + 上限断言 |

### 3.3 REQ-NFR-CONC — 并发与吞吐（8 条；G:7，T:1）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-CONC-001 | G | 同一时刻每个固定端口（server 8080/可配；plugin 25555）只允许一个实例；第二个实例必须快速失败并给出可诊断错误（不得静默半启动）。 | WP6 launcher 单实例/已运行探测测试 + WP7 server；P5 双实例实测 | launcher.ts + platform.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-CONC-001：P5 双实例；P6 CI 单实例断言 |
| REQ-NFR-CONC-002 | G | 支持 >= 8 个并发 dashboard（WS）稳定运行；10 Hz state + 60 Hz pos 广播在 8 客户端下 P95 延迟满足 PERF-012；>16 客户端允许拒绝（明确 close code/日志）。 | WP7 network/http-routes（WS 多客户端相关）+ WP8；P5 压测 | server.ts（待建 IF-IDX-05） + protocol.ts（待建 IF-IDX-05） | TBD-NFR-CONC-002：P5 压测（16 WS / 8 并发 route / rebuild 并发 / 慢消费者）；P6 CI 并发与背压套件 |
| REQ-NFR-CONC-003 | G | 单客户端不读（慢消费者）不得阻塞其他客户端 >100 ms；允许丢弃其旧 pos 或断开；state/route 等关键消息不得静默丢失（至少 1 次重发/重同步）。 | WP7 network（背压相关实现）+ WP8；P5 慢消费者场景 | server.ts（待建 IF-IDX-05） + protocol.ts（待建 IF-IDX-05） + web.ts | TBD-NFR-CONC-003：P5 慢消费者 + 正常客户端延迟；P6 CI 背压用例 |
| REQ-NFR-CONC-004 | G | 单连接内消息保序（pos/state/route/suggestion/say/arrived）；不同连接无严格顺序要求；同一帧内多个 channel 更新合并为一个 state 周期（10 Hz），不得逐 channel 广播。 | WP7 dlc-timers/routing：10 Hz state 语义；P5 序号/批合并断言 | server.ts（待建 IF-IDX-05） + protocol.ts（待建 IF-IDX-05） | TBD-NFR-CONC-004：P5 压测（16 WS / 8 并发 route / rebuild 并发 / 慢消费者）；P6 CI 并发与背压套件 |
| REQ-NFR-CONC-005 | G | 并发 route 请求（<=8）不得数据竞争/崩溃；同一时刻仅一个 replan 在算（busy 时按 REQ-BUG-CAND-012 契约响应）；规划失败不得破坏现有路线状态。 | WP7 routing 并发 + ADR-007（并发 route 排队决策）；P5 压测 | navigation.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-CONC-005：P5 并发 8 route；P6 CI 并发一致性（ADR-007） |
| REQ-NFR-CONC-006 | G | DLC rebuild（PERF-007）期间并发 tile/API 请求不得 5xx；tileCache 清空与 ETag 更新原子可见（请求看到旧 ETag 或新 ETag 之一，且数据匹配）。 | WP7 dlc-timers：rebuild 期间请求；P5 并发 100 请求 | map.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-CONC-006：P5 rebuild 期间 100 并发请求/ETag 原子性；P6 CI |
| REQ-NFR-CONC-007 | G | server 打开 fd <= 256（稳态）；plugin 线程数 = 2（server+snapshot）+ 每客户端 1（POSIX）且注册 <= 64；退出时 fd/线程全部回收（1.5 s 内）。 | WP9 harness shutdown/fd 用例 + WP7；P5 lsof/ps 计数 | plugin.ts + platform.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-CONC-007：P5 lsof/ps 计数 + shutdown；P6 CI fd/线程回收 |
| REQ-NFR-CONC-008 | T | 8 客户端同一时刻 state 版本差 <= 1 个周期（100 ms）；route/suggestion 广播到达顺序一致（允许网络抖动 <= 50 ms）。 | WP8 web 多客户端消费；P5 mock 8 客户端一致性 | web.ts + protocol.ts（待建 IF-IDX-05） | TBD-NFR-CONC-008：P5 压测（16 WS / 8 并发 route / rebuild 并发 / 慢消费者）；P6 CI 并发与背压套件 |

### 3.4 REQ-NFR-REL — 可靠性与降级（10 条；G:8，T:2）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-REL-001 | G | 连续 8 h 导航会话（1 Hz 位置 + 10 Hz state + 每 5 min route/suggestion）无崩溃、无未处理异常、内存满足 MEM-001/004。 | 无 P1 长跑；P5 8 h harness 长跑（mock plugin + dashboard） | server.ts（待建 IF-IDX-05） + plugin.ts + web.ts | TBD-NFR-REL-001：P5 8 h 长跑（日志扫描 unhandled）；P6 CI 缩短版长跑 |
| REQ-NFR-REL-002 | G | 插件未运行/崩溃时 server 持续运行、/api/meta.connected=false、WS 客户端收到 connected=false 且 UI 显示重连；恢复后 <= 2.5 s connected=true（PERF-016）。 | WP7 network 测试（无插件/断线）+ WP9 harness | server.ts（待建 IF-IDX-05） + plugin.ts + web.ts | TBD-NFR-REL-002：P5 故障注入（kill plugin、坏 map、缺语音、kill -9 写盘）+ 长跑；P6 CI 故障矩阵 |
| REQ-NFR-REL-003 | G | parser JSON 缺失/非法时 server 启动失败并给出明确错误（进程非 0 + 日志含文件路径/原因），不得静默半启动或返回 200 空地图；launcher 显示可重试错误页。 | WP7 bootstrap/synthetic（缺/坏 map 路径部分）+ REQ-MAP-022 fatal 语义 | server.ts（待建 IF-IDX-05） + map.ts | TBD-NFR-REL-003：P5 删除/损坏必需 JSON；P6 CI fatal 断言 |
| REQ-NFR-REL-004 | G | game.log 缺失/无法解析时按“全部 DLC 可见”（owned 未知 -> 全量）并记录一次告警；不得崩溃或空白地图；mapDlc=owned/all 切换仍可用。 | WP7 dlc-timers（game.log 缺失/解析）测试 | server.ts（待建 IF-IDX-05） + map.ts | TBD-NFR-REL-004：P5 故障注入（kill plugin、坏 map、缺语音、kill -9 写盘）+ 长跑；P6 CI 故障矩阵 |
| REQ-NFR-REL-005 | G | Piper 缺失/系统 TTS 不可用/语音文件缺失时导航仍工作，语音降级为无语音或系统语音且 UI 提示；不得阻塞路线/导航主流程或抛未处理异常。 | WP8 voice 分支 + WP6 TTS 降级测试（WP6 报告） | platform.ts + web.ts + plugin.ts | TBD-NFR-REL-005：P5 故障注入（kill plugin、坏 map、缺语音、kill -9 写盘）+ 长跑；P6 CI 故障矩阵 |
| REQ-NFR-REL-006 | G | 日志总量 <= 50 MB（超出轮转/截断，至少保留最近 7 次启动）；临时文件（Piper wav、下载 .part、say aiff）正常退出后 <=1 个残留；异常退出后下次启动清理。 | WP9/WP7 日志实现 + CLEANUP-LAUNCH-015/CLEANUP-PLAT-007；P5 长跑/强杀 | platform.ts + libs.ts + plugin.ts | TBD-NFR-REL-006：P5 长跑/强杀扫描临时文件；P6 CI 轮转与清理 |
| REQ-NFR-REL-007 | T | 打图任一阶段被杀后重启：从已完成阶段继续（progress.json 有效时）或安全全量重建；不得“永久失败重试循环”；同一输入两次构建产物一致（字节级除时间戳类，P5 对照）。 | WP5/WP6 报告（打图/续跑功能）；P5 kill 阶段 + 产物 hash | launcher.ts + build.ts + map.ts | TBD-NFR-REL-007：P5 phase 边界 kill + 产物 hash；P6 CI 续跑 |
| REQ-NFR-REL-008 | G | HTTP handler/WS handler/定时器回调不得出现未捕获异常导致进程退出；客户端非法输入（非 JSON、超长、缺字段）返回 4xx/关闭连接并限速日志（<=1/秒）；模板字符串/配置解析失败有降级。 | 全 WP CLEANUP + P1 门禁；P5 fuzz 畸形输入集合 | server.ts（待建 IF-IDX-05） + platform.ts | TBD-NFR-REL-008：P5 fuzz（>=50 畸形请求）；P6 CI fuzz 子集 |
| REQ-NFR-REL-009 | G | settings/favourites/job-windows 持久化写入不得半写（原子替换或备份）；损坏文件回退默认值并保留 .bak；重复 PUT 幂等。 | WP7 http-routes settings 写入测试；P5 kill -9 半写 | server.ts（待建 IF-IDX-05） + platform.ts | TBD-NFR-REL-009：P5 kill -9 写入中 + 幂等 PUT；P6 CI |
| REQ-NFR-REL-010 | T | 应用升级后旧 map 产物可继续使用或自动重建（ready 判定包含 builder 版本，CLEANUP-LAUNCH-019）；不支持跨大版本格式时不崩溃，明确提示重建。 | P6（升级/回滚场景，无 P1） | launcher.ts + build.ts | TBD-NFR-REL-010：P5 故障注入（kill plugin、坏 map、缺语音、kill -9 写盘）+ 长跑；P6 CI 故障矩阵 |

### 3.5 REQ-NFR-XPLAT — 跨平台（12 条；—:1，G:11）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-XPLAT-001 | — | 依据：build/installer.iss（MinVersion 10.0、x64compatible、netsh 规则）；dist/ATS-Co-Driver-1.0.4-macOS.zip；platform.ts:29-30（Linux 当前缺口）；REQ-PLAT/REQ-LAUNCH；wp | ADR-001（平台矩阵）+ WP6/WP9 平台差异评审 | platform.ts + build.ts | TBD-NFR-XPLAT-001：P5 macOS/Windows 真机 + P6 三平台 CI 矩阵（XPLAT-010）逐项断言 |
| REQ-NFR-XPLAT-002 | G | 正确处理含空格、非 ASCII（中文/emoji）、大小写敏感（Linux；mac APFS 默认不敏感但保留大小写）、长路径（Windows >=260 字符需 longPathAware 或明确报错）、~ 展开、UNC/网络盘（尽力）。 | WP6 platform 测试（darwin/win32 双跑）+ WP7 路径语义；P6 CI | platform.ts + libs.ts | TBD-NFR-XPLAT-002：P5 特殊路径 fixture；P6 三平台 CI |
| REQ-NFR-XPLAT-003 | G | 读写文本（SII、日志、settings、controls.sii 修补）保持原行尾风格；输出 JSON/日志 UTF-8；不得把 CRLF 写出为 LF 或反之（P5 逐字节对照 controls 修补）。 | WP6 controls 修补字节测试 + WP7 文件读写；P6 CI 跨平台字节对照 | platform.ts + libs.ts | TBD-NFR-XPLAT-003：P5 controls 修补字节对照；P6 CI 跨平台 |
| REQ-NFR-XPLAT-004 | G | 不依赖 PowerShell 执行策略/系统语言（或检测并降级）；tasklist/reg/cmd 调用失败有降级；无管理员权限时非安装功能可用（除 Program Files 写/防火墙规则）。 | WP6 报告：Windows 分支/降级（PowerShell 等）；P6 VM | platform.ts + launcher.ts | TBD-NFR-XPLAT-004：P5 macOS/Windows 真机 + P6 三平台 CI 矩阵（XPLAT-010）逐项断言 |
| REQ-NFR-XPLAT-005 | G | Gatekeeper 首次打开流程明确（右键打开或签名/公证）；插件 dylib 与游戏加载兼容；xattr/codesign 失败为 best-effort 且日志可见（不得静默）。 | WP6 报告：macOS 签名/权限 best-effort；P5 真机 | platform.ts + launcher.ts | TBD-NFR-XPLAT-005：P5 macOS/Windows 真机 + P6 三平台 CI 矩阵（XPLAT-010）逐项断言 |
| REQ-NFR-XPLAT-006 | G | 支持 Steam 默认/自定义 library；ATS appid 270880；Windows registry 与 libraryfolders.vdf；macOS Steam 路径；找不到时允许用户手动指定（setup 页）；不得误识别其他游戏目录。 | WP6 报告：Steam/游戏目录发现（darwin/win32 双跑） | platform.ts + launcher.ts | TBD-NFR-XPLAT-006：P5 macOS/Windows 真机 + P6 三平台 CI 矩阵（XPLAT-010）逐项断言 |
| REQ-NFR-XPLAT-007 | G | Windows x64 DLL 与 macOS x86_64 dylib 可被 ATS 1.62.x 加载（SDK telemetry 1.00/1.01、input 1.00）；Apple Silicon 依赖 Rosetta；不提供 arm64 原生插件（游戏为 x86_64）。 | WP9 harness（mac dylib 构建/加载粗验）；P5 真实游戏加载 | plugin.ts + platform.ts | TBD-NFR-XPLAT-007：P5 真实游戏加载（Win/mac）；P6 CI 交叉验证 |
| REQ-NFR-XPLAT-008 | G | Chrome/Edge >= 最新-2、Safari >= 最新-2、Firefox（尽力）；WebGL2 可用（MapLibre 5.x 需要）；不支持时给出可读错误而非白屏；尊重 prefers-reduced-motion（T）。 | WP8 web 测试（Chromium/jsdom）；P5 3 浏览器 Playwright | web.ts | TBD-NFR-XPLAT-008：P5 Playwright 3 浏览器；P6 CI 浏览器矩阵 |
| REQ-NFR-XPLAT-009 | G | 不依赖 OS locale 解析数字/日期；游戏时区由地图数据决定（GLOSSARY §3）；日志时间戳使用本机时区；跨时区旅行显示游戏本地时间。 | WP7 时区/GLOSSARY 测试；P5 TZ/LANG 变化 | platform.ts + libs.ts | TBD-NFR-XPLAT-009：P5 macOS/Windows 真机 + P6 三平台 CI 矩阵（XPLAT-010）逐项断言 |
| REQ-NFR-XPLAT-010 | G | P6 提供 3 平台 CI：windows-latest x64、macos-latest（arm64+Rosetta）、ubuntu-latest x64；每平台跑 Go 单测、集成（mock plugin）、构建产物 smoke；插件 harness 在 mac/win 运行（Linux 尽力） | P6 CI（无 P1）；ADR-001 目标矩阵 | build.ts | TBD-NFR-XPLAT-010：P6 CI 核心交付：windows/macos/ubuntu runner 全量 |
| REQ-NFR-XPLAT-011 | G | 三平台产物命名含版本/平台/架构（如 ATS-Co-Driver-Setup-<ver>.exe、ATS-Co-Driver-<ver>-macOS.zip、ats-codriver-<ver>-linux-x64.tar.gz）；提供 SHA-256；版本单源。 | WP10 产物命名/清单（P1 部分）；P6 CI 清单检查 | build.ts | TBD-NFR-XPLAT-011：P6 CI 产物清单/命名检查 |
| REQ-NFR-XPLAT-012 | G | P3/P4 测试不依赖 mac 特有二进制（addon/harness 可跨平台编译或纯 Go 替代）；Wine/交叉编译不作为门禁；CI 缓存不得成为正确性依赖。 | P6（无 P1）；P3/P4 测试可移植性评审 | build.ts + platform.ts | TBD-NFR-XPLAT-012：P5 macOS/Windows 真机 + P6 三平台 CI 矩阵（XPLAT-010）逐项断言 |

### 3.6 REQ-NFR-OBS — 可观测性（8 条；G:7，T:1）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-OBS-001 | G | 固定日志文件（用户数据目录下）：logs/server.log（server stdout/stderr）、logs/plugin.log（插件）、logs/launcher.log（launcher）；macOS Finder 启动另写 ~/Library/Logs/ATS-Co-Driver.o | WP7 server 日志 + WP9 plugin 日志 + WP6 launcher 日志（仓库日志路径） | platform.ts + libs.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-OBS-001：P5 三平台日志路径/内容；P6 CI 断言 |
| REQ-NFR-OBS-002 | G | human-readable 单行；server 行前缀 HH:MM:SS；plugin 行前缀 HH:MM:SS.mmm；plugin 1 Hz snap 行含 JSON 快照（snap {...}）；不得包含未转义换行（除显式错误堆栈）。 | WP7 server 日志格式 + WP9 plugin 日志行格式（1 Hz snap） | libs.ts + server.ts（待建 IF-IDX-05） + plugin.ts | TBD-NFR-OBS-002：P5 >=1000 行正则校验；P6 CI 日志格式断言 |
| REQ-NFR-OBS-003 | G | 至少 info/warn/error 3 级；默认 info；级别可通过 env（如 CODRIVER_LOG_LEVEL）配置；error 到 stderr、info/warn 到 stdout（或全部文件，需文档化）。 | REQ-PARSER LOG-001/002 + ADR-008（P4/P5 保原实现；NFR 目标态列 P6） | libs.ts + platform.ts（ADR-008） | TBD-NFR-OBS-003：ADR-008：P4/P5 保原实现；P6 实现 CODRIVER_LOG_LEVEL/stderr 拆分（有意差异） |
| REQ-NFR-OBS-004 | G | 以下事件必须可日志检索（字段稳定，不用作文本逐字契约）：启动开始/地图数据加载开始+完成（耗时/节点数）、tiles ready、server ready+URL、插件连接/断开/重连、DLC 变化 rebuild、路线规划（耗时/距离/步数）、路由错误、HTTP 5xx、未捕获异常、WS 客户端连 | WP7 事件日志 + WP9 plugin 事件 + WP6 launcher 步骤日志 | platform.ts + libs.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-OBS-004：P5 日志样本（>=1000 行）正则/轮转/隐私扫描；P6 CI 日志断言 + 轮转长跑 |
| REQ-NFR-OBS-005 | T | 本地诊断信息（/api/meta 或同等 API 返回版本、map ready、plugin connected、DLC 状态、tile 缓存命中率、最近错误数）；不暴露隐私；不要求外网。 | WP7 /api/meta 测试（现字段面）→ P6 诊断入口扩展 | server.ts（待建 IF-IDX-05） + map.ts | TBD-NFR-OBS-005：P5 日志样本（>=1000 行）正则/轮转/隐私扫描；P6 CI 日志断言 + 轮转长跑 |
| REQ-NFR-OBS-006 | G | 单文件 <= 20 MB、总日志 <= 50 MB；超出轮转（.1/.2…）或截断；不丢最近一次启动日志（至少保留当前 + 上一次）。 | WP9/WP7 现状（plugin 每次截断/launcher 覆盖）+ P5/P6 轮转 | platform.ts + libs.ts | TBD-NFR-OBS-006：P5 多次启动轮转；P6 CI 日志上限断言 |
| REQ-NFR-OBS-007 | G | 日志不得包含个人信息、SteamID/账号、游戏存档内容、telemetry 之外输入内容；路径可含用户名但可选脱敏；不上传。 | P5 隐私扫描（无 P1） | platform.ts + libs.ts | TBD-NFR-OBS-007：P5 日志样本（>=1000 行）正则/轮转/隐私扫描；P6 CI 日志断言 + 轮转长跑 |
| REQ-NFR-OBS-008 | G | 未捕获异常记录堆栈 + 最近 20 条上下文日志；不无限重启（避免日志爆炸）；退出码非 0 可被 launcher 捕获并显示错误页。 | P6（崩溃上下文/退出码，无 P1） | platform.ts + libs.ts + launcher.ts | TBD-NFR-OBS-008：P5 日志样本（>=1000 行）正则/轮转/隐私扫描；P6 CI 日志断言 + 轮转长跑 |

### 3.7 REQ-NFR-SEC — 安全（10 条；G，需求记录:1，G:7，G，P2 决策:1，T:1）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-SEC-001 | G，需求记录 | 信任边界 = 本机用户 + 同一局域网（家庭 Wi-Fi）。Co-Driver 不面向互联网；无账号/云同步/遥测服务。攻击者模型：本机其他进程（低权限）、同 LAN 设备（可访问 8080）。不防：本机管理员、物理访问、游戏/Steam 被攻陷。 | P2 决策（信任边界）；P5 安全评审 | ADR.md + server.ts（待建 IF-IDX-05） | TBD-NFR-SEC-001：P2 决策记录 + P5 审计 |
| REQ-NFR-SEC-002 | G | plugin 仅绑定 127.0.0.1:25555（IPv4 loopback，不接受非环回）；server 绑定 0.0.0.0:8080（允许 LAN 平板）且可配置端口（CODRIVER_PORT）；setup 页仅 127.0.0.1；不得绑定 IPv6 通配（除非显式需求）。 | WP7 server 绑定/端口测试 + WP9 plugin 127.0.0.1 测试 | platform.ts + plugin.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-SEC-002：P5 安全审计（威胁模型/监听/路径/注入/出入站/卸载）+ 清单勾选；P6 CI 自动化子集 |
| REQ-NFR-SEC-003 | G | Windows 安装器自动创建入站规则 remoteip=localsubnet（仅本地子网；不改全局策略；卸载删除）；macOS 无自动规则（文档提示）；server 不做 IP 白名单但不得额外暴露端口；非本机访问必须经 8080（不允许直连 25555）。 | P6 安装器（无 P1；REQ-LAUNCH/SEC 文档） | build.ts + platform.ts | TBD-NFR-SEC-003：P5 安全审计（威胁模型/监听/路径/注入/出入站/卸载）+ 清单勾选；P6 CI 自动化子集 |
| REQ-NFR-SEC-004 | G，P2 决策 | 当前设计无鉴权、无 TLS（LAN 信任模型）；P2 必须明确接受风险或提出最低成本加固（共享 token/Origin 检查）；若加固：token 不写日志、失败限速；若保持：文档明确“不要端口映射到公网/不要在不可信 Wi-Fi 使用”。 | P2 决策（无鉴权/无 TLS 风险接受或加固） | ADR.md + server.ts（待建 IF-IDX-05） | TBD-NFR-SEC-004：P2 决策（无鉴权风险接受/最低加固）；P5 评审 |
| REQ-NFR-SEC-005 | G | 静态文件仅从应用目录提供；路径含 .. 拒绝（server 403、plugin 403）；不得跟随符号链接出应用目录（Go 版规范化路径）；URL 长度上限但不得静默映射到其他文件（plugin 250 字符截断缺陷 -> 拒绝/400）。 | WP7 http-routes 路径穿越测试 + WP9 plugin 静态文件 403 | server.ts（待建 IF-IDX-05） + plugin.ts + map.ts | TBD-NFR-SEC-005：P5 路径遍历/超长 URL 测试集；P6 CI 自动化 |
| REQ-NFR-SEC-006 | G | 仅允许以下出站（失败不影响主功能）：(a) 首次语音下载 https://huggingface.co/rhasspy/piper-voices/...（用户可跳过/重试）；(b) 用户点击错误报告时打开浏览器到 GitHub issue 页（不自动上传文件）；(c) 无其他自动外呼（无遥测/无更新 | P5 网络审计（出站白名单抓包，无 P1） | platform.ts + build.ts | TBD-NFR-SEC-006：P5 安全审计（威胁模型/监听/路径/注入/出入站/卸载）+ 清单勾选；P6 CI 自动化子集 |
| REQ-NFR-SEC-007 | G | 游戏数据、地图、语音、日志、settings 全部存本机用户数据目录；不向任何服务上传游戏资产/遥测快照（除用户主动打开 GitHub issue 时由用户确认的文本）；卸载时用户可选删除 map/voice/settings。 | P5 数据本地性/卸载行为审计 | platform.ts + build.ts | TBD-NFR-SEC-007：P5 安全审计（威胁模型/监听/路径/注入/出入站/卸载）+ 清单勾选；P6 CI 自动化子集 |
| REQ-NFR-SEC-008 | G | 任何可访问 8080 的 LAN 客户端可通过 HTTP/WS 触发游戏输入（press/hold，53 mix）；必须：插件未连接时不执行、非法 mix 忽略并限速日志（<=1/秒）、hold 上限 6000 ms、不提供任意键/文本注入；P6 评估 LAN 鉴权（SEC-004）。 | WP7 http-routes press 转发 + WP9 input mix 测试 | server.ts（待建 IF-IDX-05） + plugin.ts | TBD-NFR-SEC-008：P5 安全审计（威胁模型/监听/路径/注入/出入站/卸载）+ 清单勾选；P6 CI 自动化子集 |
| REQ-NFR-SEC-009 | G | Go 版依赖最小化（无 Node 运行时；原生 addon 用纯 Go 或受控 cgo）；锁定依赖版本/校验和；许可证合规（GPL-3.0 主体 + 第三方 notices）；构建可复现。 | P6（Go 依赖审计/许可，无 P1） | build.ts | TBD-NFR-SEC-009：P6 go.mod/go.sum 审计 + 许可合规 |
| REQ-NFR-SEC-010 | T | P2 完成可执行清单：监听矩阵、无 auth 风险接受、路径穿越、输入注入、出站白名单、卸载数据删除、日志隐私、依赖审计、防火墙规则、更新/签名；P6 CI 自动覆盖可自动化项（路径/注入/监听）。 | P2 评审清单 + P6 自动化子集 | ADR.md + server.ts（待建 IF-IDX-05） | TBD-NFR-SEC-010：P2 清单勾选 + P6 自动化子集 |

### 3.8 REQ-NFR-PKG — 打包/依赖（8 条；G:7，T/P2 决策:1）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-PKG-001 | G | Windows 安装包 <= 120 MB；macOS zip <= 110 MB；Linux tar.gz <= 80 MB（均不含用户数据：地图/语音/日志）。原实现基线 macOS zip 56.6 MB（含 Node 运行时）；Go 版应更小（无 Node 运行时）；目标 T <= 60 M | WP10 报告/wi-10 build 测试（产物）；B7 基线体积 | build.ts | TBD-NFR-PKG-001：P6 CI 产物体积断言 |
| REQ-NFR-PKG-002 | G | Go 成品不依赖 Node/npm/tsx；唯一可选外部运行时为系统 TTS（say/PowerShell）；原生库（libdeflate/cityhash）编译进二进制或随包；不要求用户安装额外组件（VC++ runtime 除外，若需则安装器内置/文档说明）。 | WP10 报告（运行时依赖）；P6 干净 VM | build.ts + platform.ts | TBD-NFR-PKG-002：P5 VM/真机安装-升级-卸载-体积-签名实测；P6 CI 构建矩阵 + 产物清单/复现 hash |
| REQ-NFR-PKG-003 | G | 用户数据目录（GLOSSARY §7）与程序目录分离；卸载默认保留用户数据（用户选择删除）；升级不覆盖 settings（除显式迁移）；map/voice 可在设置页/卸载页清理。 | WP6/WP10 目录布局与卸载行为；P6 流程脚本 | platform.ts + launcher.ts | TBD-NFR-PKG-003：P5 VM/真机安装-升级-卸载-体积-签名实测；P6 CI 构建矩阵 + 产物清单/复现 hash |
| REQ-NFR-PKG-004 | G | 版本号仅在 1 处定义（如 version 文件），构建/安装器/launcher/UI 均读取同源；--version 与安装包名一致；P6 CI 断言一致。 | WP10 + CLEANUP-LAUNCH-011（版本双源）；P6 CI 断言 | build.ts + launcher.ts + server.ts（待建 IF-IDX-05） | TBD-NFR-PKG-004：P6 CI 版本单源断言 |
| REQ-NFR-PKG-005 | G | 安装包含：server/launcher（Go）、parser/generator（Go）、web 静态资产、MapLibre 资产（版本固定）、插件二进制（Win/mac）、Piper 引擎（Win/mac）、图标/许可证/README；不含：语音模型（首次下载 60 MB）、地图数据（用户本机生 | WP10 产物清单测试；P6 安装包清单 | build.ts + launcher.ts | TBD-NFR-PKG-005：P5 VM/真机安装-升级-卸载-体积-签名实测；P6 CI 构建矩阵 + 产物清单/复现 hash |
| REQ-NFR-PKG-006 | G | Windows 安装需管理员（Program Files + 防火墙规则）；卸载删除插件（plugin-paths.txt 记录）、防火墙规则、可选用户数据；macOS 用户级安装（/Applications 可写时无需 sudo）；卸载脚本不破坏游戏文件（仅删自己安装的插件并校验路径）。 | P6 VM 安装/卸载（无 P1） | build.ts + platform.ts | TBD-NFR-PKG-006：P5 VM/真机安装-升级-卸载-体积-签名实测；P6 CI 构建矩阵 + 产物清单/复现 hash |
| REQ-NFR-PKG-007 | T/P2 决策 | Windows exe/dll 与 macOS app/dylib 的签名策略（证书/公证）；未签名时安装/首次运行提示明确；P2 记录决策与成本。 | P2 决策（签名/公证成本） | build.ts + platform.ts | TBD-NFR-PKG-007：P2 决策（签名/公证成本） |
| REQ-NFR-PKG-008 | G | 同一 commit + 锁定工具链在干净 CI runner 重建产物 hash 一致（时间戳类可剥离）；构建脚本不含本机绝对路径/用户名；P6。 | WP10 可复现构建探索；P6 CI 两次 hash | build.ts | TBD-NFR-PKG-008：P6 CI 两次构建 hash 对比 |

### 3.9 REQ-NFR-UX — 交互非功能（5 条；G:4，G/T:1）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-UX-001 | G | 局域网平板打开 dashboard URL 到地图可交互 <= 3 s（热 tiles）；连接页 <= 1 s。 | WP8 web 测试（首屏/加载）；P5 LAN 真机 Playwright | web.ts | TBD-NFR-UX-001：P5 LAN 真机首屏；P6 CI Playwright smoke |
| REQ-NFR-UX-002 | G | 断线后 <= 2 s 显示 “Reconnecting to PC…”（或等价）；恢复后自动隐藏；任何 API 失败有 toast/label 提示且不阻塞地图；错误文案可本地化（当前英文）。 | WP8 web 重连/错误提示测试 | web.ts | TBD-NFR-UX-002：P5 Playwright/真机（首屏/重连/可达性/振动/断网）；P6 CI 浏览器矩阵 smoke |
| REQ-NFR-UX-003 | G/T | 触控目标 >=44x44 CSS px（主要按钮）；尊重 safe-area；landscape/portrait 布局不重叠；关键操作（Enter/建议/结束路线）误触防护（长按/确认，现有 hold 机制）。 | WP8 web 控件/布局测试；P5 真机/截图 | web.ts | TBD-NFR-UX-003：P5 真机布局/截图；P6 CI 布局断言 |
| REQ-NFR-UX-004 | G | 与 REQ-WEB 常量一致（junction/超速/建议/到达振动模式；语音输出受用户设置控制）；设备不支持时静默降级（不报错）。 | WP8 web 振动/语音分支 mock 测试 | web.ts + plugin.ts | TBD-NFR-UX-004：P5 Playwright/真机（首屏/重连/可达性/振动/断网）；P6 CI 浏览器矩阵 smoke |
| REQ-NFR-UX-005 | G | 不实现离线缓存/Service Worker（REQ-WEB-006 明确）；断网仅影响语音下载与首次地图构建，不影响已就绪后的本地导航；PWA manifest 存在但无 SW。 | WP8 web（无 SW/离线）+ REQ-WEB-006 | web.ts | TBD-NFR-UX-005：P5 Playwright/真机（首屏/重连/可达性/振动/断网）；P6 CI 浏览器矩阵 smoke |

### 3.10 REQ-NFR-MAINT — 可维护性/CI（4 条；G:4）

| REQ | 类型 | 指标摘要（REQ-NFR） | P1 证据/基线 | 接口锚点 | P5/P6 计划（TBD） |
|---|---|---|---|---|---|
| REQ-NFR-MAINT-001 | G | Go 版单元+集成测试覆盖需求（REQ 追踪矩阵 100%）；行覆盖率目标（P6 定稿）>=90%（核心域 parser/navigation/routing >=95%）；go vet/静态检查零错误；P6 CI 门禁。 | P1 phase1-gate/coverage-gate + phase-1 report；P6 Go 覆盖率门禁 | build.ts + scripts/（phase gates） | TBD-NFR-MAINT-001：P6 Go 覆盖率/静态检查门禁（P1 已建 gate 模式可复用） |
| REQ-NFR-MAINT-002 | G | 三平台构建使用同一 Go 构建脚本/配置（无 build.mjs/build-macos.mjs 式 70% 重复）；工具链版本固定；本机路径参数化。 | WP10 报告 + 03-known-defects（build 脚本 70% 重复） | build.ts | TBD-NFR-MAINT-002：P5 门禁全量复跑 + 追踪矩阵评审；P6 CI 必过门禁 + ADR/文档检查 |
| REQ-NFR-MAINT-003 | G | Go 依赖白名单（地图投影 proj4 等价、turf 等价、geojson-vt/vt-pbf 等价、WebSocket 库等）；原生依赖最小（libdeflate/cityhash 可选）；不得引入 Node/地图渲染运行时到服务端；许可证清单自动生成。 | P6（go.mod 审计，无 P1） | build.ts + platform.ts | TBD-NFR-MAINT-003：P5 门禁全量复跑 + 追踪矩阵评审；P6 CI 必过门禁 + ADR/文档检查 |
| REQ-NFR-MAINT-004 | G | 重大技术选择（Go 插件 ABI 方案、cgo 取舍、投影算法实现、pbf 编码）有 ADR；公开接口有 GoDoc；行为差异（bug-for-bug 保留项）登记到 P5 对照表。 | ADR.md / 05-interfaces / 04-requirements 现状；P5 对照表 | ADR.md + 05-interfaces/* | TBD-NFR-MAINT-004：P6 ADR/接口/需求文档检查（interface-gate 可复用） |

## 4. P5/P6 验证计划（分类）

> 88 条 REQ 的 TBD-NFR-* 按下列分类方案执行；P5 = 原实现 vs Go 行为/指标对照（真实数据/真实链路允许只读使用），P6 = 新架构三平台 CI。脚本尚未创建（P5/P6 交付物），路径为规划值。

| 类别 | P5 验证（原实现基线 + Go 实测） | P6 CI 自动化 | 需创建的支撑物 |
|---|---|---|---|
| PERF（18） | `scripts/nfr/perf/` 采样 P50/P95（启动 5 次冷/热、tiles >=30、API >=30、route >=30、WS 1000 帧、press >=100、插件 harness benchmark）→ `reports/p5-perf.md` 与 REQ-NFR §11 基线对照 | 参考 runner 跑同一脚本，G 指标阈值断言（失败即阶段失败）；T 指标记录 | perf 采样脚本 + CI job + 参考机规格说明 |
| MEM（5） | 进程 RSS/heap 采样：server 8 客户端 1 h（斜率 <=1 MB/min）、插件 1 h、浏览器 8 h（CDP）、launcher+parser+generator 峰值 | CI 小图 fixture 内存上限断言；长跑夜间任务 | mem-sample 脚本 + fixture |
| CONC（8） | 双实例、16 WS 客户端 10 min、慢消费者、并发 8 route（ADR-007 语义）、rebuild 并发 100 请求（ETag 原子）、fd/线程计数、8 客户端一致性 | CI 并发/背压套件（mock plugin + mock dashboard）；单实例断言 | loadtest 脚本 + mock 客户端工具 |
| REL（10） | 8 h 长跑、kill/restart plugin、删除/损坏必需 JSON、移除 game.log、语音失败、强杀写盘（settings）、temp 残留扫描、fuzz 50 种畸形请求、升级场景 | CI 故障注入矩阵 + 缩短长跑；日志 unhandled 扫描 | fault-inject 脚本 + 长跑 job |
| XPLAT（12） | macOS/Windows 真机 checklist（安装/路径/行尾/Steam/插件 ABI/浏览器/TZ）；Linux 明确 P6 | 三平台 CI 矩阵（windows/macos/ubuntu）执行 Go 单测+集成+构建+产物校验；Rosetta/Linux 依赖记录 | `.github/workflows/ci.yml`（P6）+ 平台 checklist |
| OBS（8） | 三平台日志路径/格式 >=1000 行正则、1 h 长跑轮转与上限、隐私模式扫描（SteamID/路径/存档关键词）、崩溃上下文/退出码 | CI 日志格式/路径断言；轮转长跑；日志隐私 grep 门禁 | log-audit 脚本 + 隐私模式表 |
| SEC（10） | 安全审计：监听矩阵（lsof/netstat）、路径穿越/超长 URL/注入请求集、出站抓包白名单、卸载数据删除、依赖审计、防火墙规则；P2 决策项（SEC-004）记录 ADR | CI 自动化子集：路径穿越/注入/监听/依赖扫描；awk 检查无外部监听 | `docs/refactor/security-audit.md` + 测试集 |
| PKG（8） | VM/真机安装-升级-卸载-体积-签名-依赖检查；windows/macOS 产物清单；复现构建两次 hash | CI 构建矩阵 + 产物清单/版本单源/体积/hash 断言 | pkg-check 脚本 + 安装矩阵 |
| UX（5） | LAN 真机首屏/连接页、断线重连、触控目标/安全区、振动/语音、断网行为；Playwright 场景 + 截图 | CI Playwright smoke（Chromium，可选 WebKit/Firefox）；布局断言 | web e2e 场景（P5） |
| MAINT（4） | Go 覆盖率/静态检查门禁、构建单源、依赖白名单、ADR/接口追踪矩阵评审；复用 phase1/interface-gate 模式 | CI 必过门禁（coverage/interface/build）+ 文档检查 | P6 CI workflow + 门禁脚本（可复用 src/scripts/*） |

**TBD-NFR 编号约定**：`TBD-NFR-<CAT>-<NNN>` 与 REQ 一一对应（例：TBD-NFR-PERF-003 = REQ-NFR-PERF-003 的 P5/P6 验证）；P5 实测报告建议 `reports/p5-nfr.md`，P6 CI 输出绑定 workflow run 链接。

## 5. 缺口、待决与风险

### 5.1 接口缺口（阻塞部分锚点）

- `server.ts` / `protocol.ts` 尚无接口文件（INTERFACE-INDEX §7 IF-IDX-05）：PERF-002..004/008..012、CONC-002..008、REL-001..004/008/009、OBS-001/002/004/005、SEC-002/004/005/008/010、PKG-004 等行的锚点标「待建」。接口建立后：登记 INTERFACE_DOMAINS + companion，锚点改为实际接口。
- 已存在接口文件（platform/build/launcher/map/web/plugin/navigation/libs）不阻塞；接口细节以各 companion doc 的 Go 翻译表为准。

### 5.2 P1 证据缺口（→ P5/P6）

- 指标本身：MEM 全部 5 条无 P1 量化；PERF 的启动/tile/HTTP/route/WS/插件 CPU 等 G 指标只有基线 B 值或功能测试，无自动量化；XPLAT-010..012、PKG-006/007/008、REL-010、OBS-005/006/007/008、SEC-001/003/004/006/007/009/010 属 P5/P6。
- 环境：P1 仅在 macOS arm64 执行（ADR-001）；Windows/macOS 真机 = P5，三平台 CI = P6；Linux = P6 目标（不要求 P4/P5 与原实现一致）。
- 测量脚本/审计清单均未创建（本文件 §4 列出 P5/P6 交付物）；P5 报告 `reports/p5-nfr.md` 建议包含每项 REQ 的实测值 + 与 REQ-NFR §11 基线差异说明。

### 5.3 待决问题

| ID | 问题 | 关联 | 决策点 |
|---|---|---|---|
| Q-NFR-01 | 无鉴权/无 TLS 风险接受 vs 最低加固（token/Origin 检查） | REQ-NFR-SEC-004 | P2 评审 + ADR |
| Q-NFR-02 | 签名/公证成本（Windows exe/dll、macOS app/dylib） | REQ-NFR-PKG-007 | P2 评审 + P6 预算 |
| Q-NFR-03 | logger 目标态（error→stderr、CODRIVER_LOG_LEVEL）与原实现行为差异 | REQ-NFR-OBS-003、ADR-008 | P4/P5 保原实现；P6 改进（有意差异） |
| Q-NFR-04 | plugin configuration 总大小上限 Q / state 帧上限 | REQ-NFR-PERF-018 | P2 定值 + P5 注入验证 |
| Q-NFR-05 | Go 覆盖率目标（>=90%，核心 >=95%）与工具口径 | REQ-NFR-MAINT-001 | P6 CI 定义（P1 已为 100% 门禁，Go 为独立指标） |
| Q-NFR-06 | 参考机规格与 CI runner 等价性（P6 三平台） | REQ-NFR-PERF 全部 G | P6 基础设施决策（APPLE/Windows runner 规格） |
| Q-NFR-07 | Linux 支持等级（插件 .so 可行性、TTS 降级） | REQ-NFR-XPLAT-001/007 | P6 spike（ADR-001） |

## 6. 统计与自检

- 覆盖：**88/88** REQ-NFR 行；每行含 类型 / 指标摘要 / P1 证据或基线 / 接口锚点 / P5/P6 计划；TBD-NFR-* = 88。
- 类型：G 71、T 9、G/T 4、无标注 1（XPLAT-001 平台矩阵）、附注 3（SEC-001 需求记录、SEC-004/PKG-007 P2 决策）。
- 证据：E1 P1 测试 32、E2 报告/基线 69、E3 待 P5/P6 73（可叠加）；接口锚点「待建」41 条（server/protocol，IF-IDX-05）。
- 自检：
  - [x] 每条 REQ 有证据来源（无「未登记」行）与接口锚点（无「未登记」行）。
  - [x] 每条 REQ 有 P5/P6 验证计划（TBD-NFR-<CAT>-<NNN>），并按 §4 分类方案可执行。
  - [x] REQ ID 与 REQ-NFR.md 完全对齐（interface-gate C6 可复核：无重复/无占位符）。
  - [x] 明确区分 P5（原实现基线 vs Go 实测）与 P6（三平台 CI 门禁）；P1 仅作基线证据。
  - [x] 未把 NFR 指标混入 P3 clean-room 单元测试（NFR 走 P5/P6 benchmark/CI，P3 只测 REQ 行为）。
- 维护：REQ-NFR 变更必须同步本文件（新增/删除 REQ → 更新 §3 与 TBD）；P5 实测后把「证据」列补为实测值并在 §5.2 更新缺口；P6 CI 建立后把 workflow/阈值写回 §4。
