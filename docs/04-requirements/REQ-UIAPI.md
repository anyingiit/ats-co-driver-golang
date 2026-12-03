# REQ-UIAPI — 仪表盘协议域需求（HTTP API / WebSocket / 持久化契约）

| 项目 | 值 |
|---|---|
| 状态 | **P2 修订版 v0.3（2026-12-03）** — task-84 按 ADR-006/007/008/013/017 修订 P0-005/006/008；task-109 收口 P1-020（events attr 权威=REQ-PLUG §2.3/REQ-PLUG-026） |
| 编写 | 2026-12-03，web agent（P1-WP8 owner / web.ts 接口作者；本域客户端消费侧权威） |
| 依据 | 原实现只读源码：src/packages/apps/codriver/server.ts（SB，2,901 行）；web/app.js、web.ts；launcher.ts 静态/setup 相关只读；P1-WP7 服务端测试（tests/server/，14 文件 80 用例）与报告 docs/refactor/reports/wp-7-app-server.md；REQ-WEB.md（客户端消费视图）；REQ-NAV.md（route/nav 字段语义）；REQ-BUG.md（pos.b/state.posBearing 契约）；REQ-SUG.md（建议/Enter 动作语义与单位定稿）；REQ-TEL.md（state 生成规则来源）；REQ-PLUG.md（原始 JSON/事件 schema）；GLOSSARY.md（单位/路径/端口）；**ADR-006（pos.b/posBearing）、ADR-007（route 串行排队）、ADR-008（Q-LIBS-02 错误→退出码）、ADR-013（Go CLI/生命周期/测试注入）、ADR-017（单位链）**；p2-requirements-review.md（P0/P1 修订输入） |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go server/协议实现者、P5 协议行为对照执行者、app-server/plugin agent（REQ-TEL/REQ-PLUG 对齐） |
| 边界 | 本域只定义**仪表盘可见的 HTTP/WS/持久化外部契约**与字段级 JSON schema。**权威规则（P2 修订）**：state/route/suggestion 的 wire 字段、类型、可空/省略语义以本文件为权威；REQ-TEL 只记录字段来源与生成规则，REQ-PLUG 为原始插件 JSON/事件 schema 权威，REQ-NAV/REQ-SUG 为算法/业务语义权威；单位链以 ADR-017 + GLOSSARY §2 为权威。遥测 channel 语义=REQ-TEL，路由规划/ETA/建议/语音短语内部算法=REQ-NAV/REQ-SUG，瓦片与地图数据生成=REQ-MAP，插件协议（25555）=REQ-PLUG，launcher setup 端点与端口交接=REQ-LAUNCH，PC/设备 TTS 引擎=REQ-PLAT，浏览器 UI 行为=REQ-WEB。 |
| 关联 | 04-requirements/README.md（规范）、REQ-WEB.md（消费侧 HTTP 21 项/WS 11 类+未知忽略）、web.ts（ClientProtocol/DashboardHttpClient/AppSettings/DashboardState 等接口，@pending 对齐见 §6）、TRACEABILITY-UIAPI.md（测试映射） |

**路径/术语缩写**：

| 缩写 | 含义 |
|---|---|
| SB | src/packages/apps/codriver/server.ts |
| WP7 | src/packages/apps/codriver/tests/server/（P1 服务端 HTTP/WS 测试，10 文件/60 用例；多数 describe.skipIf(!hasRealMap())） |
| WP8 | src/packages/apps/codriver/tests/web/（P1 客户端测试，8 文件/137 用例） |
| WB | docs/refactor/05-interfaces/web.ts（客户端接口，DashboardHttpClient=21 项（客户端 19+契约补齐 2）、ClientProtocol=WS、WsServerMessage=11 类+未知忽略（12 条契约）） |
| NAV | REQ-NAV.md（route/nav 数据语义与单位） |
| BUG | REQ-BUG.md（pos.b / state.posBearing 修复契约，本文件对齐其 REQ-BUG-2-03/06） |
| NFR | REQ-NFR.md（安全/性能约束，本域只引用） |
| DASH | dashboard = 浏览器仪表盘（平板/手机，static 资产，同源 HTTP/WS） |
| 单位链（ADR-017） | game unit（插件/parser 原始坐标单位）→ map/physical metre（LCC 每轴投影后真实米；physical metre=map metre；禁写“1 游戏单位≈1/20 现实米”）→ 显示单位（route/state 广播值；physical metre × MAP_SCALE=20 的标称 game 里程/时间，仅用于 game miles/ETA 显示，不作几何换算）。权威=ADR-017+GLOSSARY §2；本文件逐字段标注 |

## 0. 范围、约定与不变量

### 0.1 覆盖范围（本域）

1. **HTTP API**（DASH 同源）：/api/meta、/api/connect、/api/qr.svg、/api/cities、/api/settings(GET/PUT)、/api/mapdlc、/api/voices、/api/voice/test、/api/favourites(GET/POST/DELETE)、/api/search、/api/job/earliest、/api/route(GET/POST/DELETE)、/api/route/stop/:id、/api/route/job、/api/suggestion/accept|dismiss、/api/suggest，以及静态资源契约（/tiles/*、/maplibre/*、/sprites*、/、/connect、其它 web 文件）。
2. **WebSocket**（ws://<host>:<port>/ws）：**11 类有 payload 的服务端消息**（hello/state/pos/refuel/route/suggestion/settings/arrived/notice/mapdata/say）+ **未知 type 忽略规则（合计 12 条契约）**，与客户端发送消息（press/action:engine/action:refuel）的字段、触发、频率、顺序、重连与降级。
3. **持久化**：data/settings.json、data/favourites.json、data/job-windows.json 的 schema、读写时机、合并/回退语义（launcher.json/voice 模型/map 数据属其它域，见 §2.10）。
4. **服务端可见配置**：端口/绑定/环境变量、LAN URL 生成、map DLC 探测对 API 的可见效果、路由并发语义、错误码与安全边界。

### 0.2 不在本域

- 插件协议与遥测语义：插件 HTTP/WS 127.0.0.1:25555、43 channel/4 event/53 input mix（REQ-PLUG、REQ-TEL）。
- 路由规划、ETA 校准、建议选择、休息计划、语音短语生成与时机内部算法（REQ-NAV/REQ-SUG）；本文件只定义其**输出字段**的 JSON 形状/单位。
- 地图数据/瓦片生成算法、DLC guard 过滤、sprite 生成（REQ-MAP）；本文件只定义 URL/响应契约与 mapdata 消息。
- launcher setup 页端点（/setup/status、/setup/game-dir、/setup/retry、/setup/open-logs）、端口交接与二次启动（REQ-LAUNCH）。
- PC 端 TTS（Piper/系统语音）与设备端 Web Speech 实现（REQ-PLAT/REQ-WEB）；本文件只定义 settings.voice.output 选择下 say 消息的发送边界。
- 浏览器 UI 渲染/交互（REQ-WEB）。
- 互联网/远程访问、鉴权、TLS：产品定位为本机/家庭局域网，无鉴权（§7.1 安全边界与 NFR 引用）。

### 0.3 全局约定（所有 REQ 隐含遵守）

| 约定 | 说明 | 依据 |
|---|---|---|
| 传输 | HTTP/1.1 同源（页面由本 server 静态提供）；WS 同 host/port，路径 /ws；无 CORS 头、无鉴权、无 cookies | SB:2491-2745,2832 |
| 编码 | HTTP JSON 响应 Content-Type: application/json（UTF-8）；WS 文本帧（JSON 字符串）；大整数若出现以 hex 字符串表示（JSON.stringify replacer，防御性；常规 payload 无 bigint） | SB:2429-2436,2290-2296,2844-2858 |
| 时间 | 游戏时钟=绝对游戏分钟（周一 00:00 起）；game.time、delivery.time、timing.* 均为游戏分钟；时区 shift 为相对 BASE_TZ_MIN 的分钟数；pos/state 频率见 WS | GLOSSARY §4；NAV §2.7 |
| 距离/时长（ADR-017） | **physical metre（=map metre）**：nav.toNext、off-route 判定、RouteStep.distance/duration（服务端 route 模型原值，不乘 MAP_SCALE）。**显示单位（nominal display distance/time）**：physical metre × MAP_SCALE=20 后的值，仅用于 route.distance/duration、nav.remaining/eta、jobProgress.*M、suggestion.distance/duration/detour 的广播；显示 game miles = 显示距离/1609.344（game 时间按对应换算）。**禁止**把 MAP_SCALE 当坐标投影系数或写反向“1/20”。 | ADR-017；GLOSSARY §2；NAV §2.7；SB:69,1189-1211,2297-2353 |
| 角度 | bearing 度 0=北顺时针；游戏 heading 0..1 逆时针（旧 h）；REQ-BUG-2 后 pos.b 为真北 bearing 度 | GLOSSARY §3；BUG REQ-BUG-2-03 |
| null/省略 | 字段为 null 表示当前无值；服务端可能省略可选字段；**客户端必须同时容忍 null 与省略**（WB 已按此建模）；响应中未知字段客户端忽略。**state 字段的存在性规则见 §2.4（本域 wire 权威）：paused/game 首帧前省略、truck 恒为对象、posBearing 无位置时省略且不得 null。** | REQ-WEB §2.7；WB；§2.4；ADR-006 |
| 兼容性 | 同版本 server 与静态资产一起发布；旧客户端不承诺；新增字段只增不改语义（除 REQ-BUG-2 已登记） | master plan D2；BUG REQ-BUG-2-06 |
| 错误体 | 本 server 的 dashboard API 业务错误统一 JSON {"error": string}；静态/瓦片错误用状态码+空/文本体（见 §2.9）。**例外**：launcher 的 setup 端点在端口交接前由 REQ-LAUNCH 定义（{ok,...}，ADR-003 修正后非法 JSON=400），不属于本域 dashboard API。 | SB:2429-2435,2489-2511,2726-2739；REQ-LAUNCH；ADR-003 |
| 幂等 | GET 幂等；PUT/POST/DELETE 语义按下文（路由/建议/收藏/refuel 有状态副作用）；WS send 无 ack、无消息 id | 各 REQ；SB:2832-2870 |

### 0.4 服务端可见配置与常量

| 常量/配置 | 值 | 出处 | 语义 |
|---|---|---|---|
| 端口 | env CODRIVER_PORT 的数字或 8080 | SB:70 | HTTP/WS/瓦片/静态同端口 |
| 绑定 | 0.0.0.0（局域网可访问） | SB:2895 | 无鉴权（§7.1/NFR 安全） |
| 插件 WS | ws://127.0.0.1:25555/ws（产品默认固定端口；测试构建可由 CODRIVER_PLUGIN_WS 覆盖并需 CODRIVER_TEST_MODE=1，非 loopback 拒绝；见 ADR-013） | SB:66；ADR-013 | server 作为客户端连接；重连 2000 ms（SB:643） |
| dashboard WS 路径 | /ws（WebSocketServer 的 path） | SB:2832 | 多客户端集合 |
| state 频率 | 每 100 ms 广播一次 | SB:2352 | 10 Hz 全量快照 |
| pos 频率 | 每次插件遥测帧且位置/朝向变化（key=lngLat+rot0 去重）；插件约 60 Hz | SB:2354-2370 | 无位置/无客户端时不发 |
| MAP_SCALE | 20 | SB:69；ADR-017 | **仅用于把 physical metre 换算为标称显示单位（game miles/ETA 口径）**，用于 route.distance/duration、nav.remaining/eta、jobProgress.*M、suggestion.*；不是坐标投影系数，不用于几何/经纬度换算 |
| LANE_M | 4.5（游戏米车道宽） | SB:289 | /api/meta.laneM |
| MAP_M_PER_GAME_M | 由 LCC 投影在原点附近用 1000 游戏米数值测得的**平均标量**（运行时计算；供 /api/meta 客户端近似） | SB:281-288；ADR-017 | 权威定义=ADR-017/REQ-MAP §1：game unit→map metre 每轴系数 metres = units × mapFactor × lengthOfDegree（ATS 东/北向约 19.6470/19.6884 m/unit）；19.7553 仅作实测样例，不再作为统一定义 |
| BASE_TZ_MIN | -420（UTC-7 太平洋基准） | SB:312 | clockTz/timing.tz shift = offset 减 BASE_TZ_MIN |
| TILE_ETAG | 字符串（前缀 tiles- 加启动时间戳）；每次 map 重建更新 | SB:516,599 | 304 复验；重启/重建即失效 |
| 瓦片缓存 | Map；size 大于 4000 时清空后写入 | SB:515,517-561 | 内存缓存，不持久化 |
| DLC 日志轮询 | 每 30000 ms 检查 game.log.txt mtime；DLC 集合变化触发 applyOwnedDlcs 并 broadcast mapdata | SB:580-608 | 地图/路由/站点重建 |
| 路由并发 | **目标（ADR-007）**：路线计算串行排队；后到请求等待当前计算完成后基于最新状态重算并返回该请求一致的结果；禁止 200+旧/空 route。**P1 现状**：routing_busy/replanQueued 忙时返回 null（HTTP 200 旧/空 route，后台合并补算）=已知缺陷 | SB:702-704,839-857；ADR-007 | 有意差异；P5 按修复后验收；见 REQ-UIAPI-028 |
| 规划/建议/语音定时 | checkNeeds 每 5000 ms；off-route 4 s + 15 s 冷却；arrived 8 s 确认；suggestion dismiss 15 min；到达站点后 quiet 30 min | SB:2214-2286,1694-1699,1846 | 影响消息触发时机；算法边界属 REQ-NAV/REQ-SUG |
| refuel 时限 | 最长 240000 ms；开始/停止判据 6 s/3.5 s grace、速度大于 1 m/s 中止 | SB:2795-2830 | refuel 消息生命周期 |
| 名称截断 | 收藏名不超过 60 字符；路线点 name 不超过 80 字符 | SB:2594-2606,2643-2662 | 请求值截断后存/回显 |
| 启动就绪/退出 | server 监听成功后 stdout 输出 HH:MM:SS ready: open <urls>（含 ready: open 子串；P5 以 /api/meta 200 为权威就绪）；SIGTERM/SIGINT 优雅退出（≤5s，退出 0）；端口占用/地图加载失败退出 1 | ADR-013；06-go-design/cli-lifecycle.md | launcher 以 /ready: open/ 检测；P5 轮询 /api/meta |
| 错误→退出码映射 | HTTP 错误体按 §0.3；库错误→Go error→CLI 退出码按 ADR-008 Q-LIBS-02（缺文件/通用=1、focus city 不存在=2 仅 generator）与 ADR-013 生命周期表；本域不定义进程退出码 | ADR-008；ADR-013；REQ-LIB；REQ-LAUNCH | P3/P4 引用，不在 UIAPI 重复定义 |
| hold 上限 | press.hold 被 clamp 到 0..6000 ms | SB:2843-2856 | 转发插件 |
| QR 目标校验 | 仅接受 http 加 IPv4 数字点分加端口形式（可带尾斜杠） | SB:2527-2539 | 其他目标返回 400 |
| 静态安全 | 路径含两个点号（..）返回 403；/maplibre 仅取 basename | SB:2721-2738 | 目录穿越防护 |
| 环境变量 | CODRIVER_HOME、CODRIVER_PORT、CODRIVER_GAME_DOCS、CODRIVER_WEB_DIR、CODRIVER_MAPLIBRE_DIR、CODRIVER_PROGRAM_DIR（及 launcher 传入） | SB:54-70 | 路径与端口覆盖；GLOSSARY §8.3 |

### 0.5 P2 修订定稿件（ADR/评审落点）

| 决策源 | 内容 | 本文件落点 | 状态 |
|---|---|---|---|
| ADR-007 | 并发 route/replan：串行排队；禁止 200+旧/空 route；P5 有意差异 | §2.1 约定、REQ-UIAPI-016/017/019/020、REQ-028、§5.2 | **已定稿** |
| ADR-006 | pos.b 必填（真北 bearing 度 2 位小数）；state.posBearing 无位置省略、不用 null；h 保留旧语义（新客户端不用） | §2.4、§2.7、REQ-UIAPI-104/120、§6.2/6.3 | **已定稿** |
| ADR-013 | Go 单二进制/CLI subcommand；测试注入 CODRIVER_PLUGIN_WS/TEST_MODE/--port 0；优雅退出/单实例为有意差异；ready 契约 | §0.3/§0.4、REQ-UIAPI-030、§4.3/§5.3 | **已定稿**（REQ-LAUNCH/PLAT 同步） |
| ADR-017 | 单位链：game unit→map/physical metre（LCC 每轴）→显示单位（×MAP_SCALE=20 仅 game miles/ETA 标称）；禁止反向 1/20 | §0.3、§2.4/2.5/2.6、REQ-UIAPI-103/104/105/106 | **已定稿** |
| ADR-008 Q-LIBS-02 | 库错误→Go error→CLI 退出码映射（本域只引用，不定义进程码） | §0.3 错误体行、§8 | **已定稿** |
| p2 review P1-012/013 | HTTP 客户端计数 21（19+2）；WS 11 类 payload+未知忽略（12 契约） | header、§2.7、§6.1/6.2/6.3 | **已定稿** |
| p2 review P1-020 | events 元素 schema 权威=REQ-PLUG §2.3 + REQ-PLUG-026（本域只承诺数组/最近 5 条/旧→新；attr 开放 JSON） | §2.4 events 行、§7.1 | **已定稿**（PLUG 已补 attr 权威） |
| p2 review P1-011 | RouteStep.distance=physical metre、duration=physical second（ADR-017；服务端 route 模型原值，不乘 MAP_SCALE） | §2.5 RouteStep 表 | **已定稿**（TBD-UIAPI-105b 验证） |
| p2 review P1-010 | suggestion.stop.detour=game second（display time 单位，physical×20；阈值 90；REQ-SUG 定稿） | §2.6、REQ-UIAPI-022/106 | **已定稿** |
| §7.1 争议项 | game/paused 首帧前存在性、events attr 字段、truck 配置键 | §2.4 注、§7.1 | **待插件域（REQ-PLUG/REQ-TEL）回复** |

## 2. 数据契约（字段级；P3/P4/P5 必须逐字段实现/断言）

### 2.1 JSON 编码与通用响应

| 项 | 规则 | 依据 |
|---|---|---|
| 字段命名 | camelCase；settings 子对象保持原结构（settings.json 原样） | SB:78-150,2562-2571 |
| 数值 | JSON number；角度可浮点（bearing 2 位小数待 REQ-BUG-2）；百分比多为 0..100 浮点；里程/时长按字段单位 | 各字段表 |
| 可空 | 允许 null 的字段在字段表标「nullable」；客户端同时接受缺省与 null | §0.3 |
| 大整数 | 防御性 hex 字符串（SB 的 JSON replacer）；当前对外 payload 不含 bigint | SB:2290-2296,2429-2436 |
| 数组顺序 | route.stops 按行驶顺序（1..n）；route.steps 按行驶顺序；favourites 按创建顺序（新→后）；events 为最近 5 条按时间顺序（旧→新），客户端自行反转 | SB:1190-1211,2592-2611,2297-2353 |
| 未知字段 | 响应新增字段客户端忽略；请求未知字段服务端忽略（readBody 后按需取） | REQ-WEB §2.7；SB:2437-2445 |
| 请求体 | JSON；无法解析时按空对象 {} 处理（不报 400） | SB:2437-2445 |
| 响应头 | JSON 响应仅 Content-Type: application/json；无 Cache-Control（由浏览器默认启发式缓存，但 DASH 用 fetch 且同源 GET 可能被 HTTP 缓存——见 §7 未决） | SB:2429-2436 |
| 错误体 | {"error": string}；静态错误例外（§2.9） | SB:2429-2435 |

### 2.2 settings 对象（GET /api/settings、PUT /api/settings、WS hello/settings；持久化 settings.json）

完整字段与默认值（服务端 DEFAULT_SETTINGS，SB:78-149；客户端 WB.AppSettings 与此一一对应）：

| 路径 | 类型 | 默认 | 单位/取值 | 语义 | 依据 |
|---|---|---|---|---|---|
| units | string | imperial | imperial 或 metric | 单位制（显示换算在客户端） | SB:79 |
| theme | string | auto | auto/day/night | 主题（客户端 auto 按 game.time） | SB:80 |
| routeMode | string | fastest | fastest/shortest/smallRoads | 路线模式（服务端规划用） | SB:81 |
| autoRouteJob | boolean | true | — | 有 job 时自动导航 | SB:82 |
| suggestions | string | ask | ask/auto/off | 建议模式（服务端建议触发/广播） | SB:83 |
| fuel.enabled | boolean | true | — | 加油建议开关 | SB:84-88 |
| fuel.thresholdPct | number | 25 | % 0..100（设置页 5..75） | 低油量阈值 | SB:86 |
| fuel.prefer | string | nearest | nearest/withRest | 加油偏好 | SB:87 |
| rest.enabled | boolean | true | — | 休息建议开关 | SB:89-100 |
| rest.thresholdMin | number | 60 | game-minutes | 休息提醒阈值 | SB:91 |
| rest.prefer | string | any | any/withFuel | 休息偏好 | SB:92 |
| rest.planOnRoute | boolean | true | — | 沿线规划休息点 | SB:93 |
| rest.useSpareTime | boolean | true | — | 用富余时间休息 | SB:94 |
| rest.durationMin | number | 600 | game-minutes | 一次完整休息时长 | SB:95 |
| speeding.enabled | boolean | true | — | 超速提示开关 | SB:101 |
| speeding.toleranceMph | number | 5 | mph | 超速容差 | SB:101 |
| damage.enabled | boolean | true | — | 修理建议开关 | SB:102 |
| damage.thresholdPct | number | 10 | % | 损坏建议阈值 | SB:102 |
| actionPrompt.enabled | boolean | true | — | Enter 按钮开关 | SB:103 |
| keepAwake | boolean | true | — | 客户端屏幕常亮开关 | SB:104 |
| delivery.windowHours | number | 5 | h（0=不猜） | 交付窗口猜测 | SB:105 |
| voice.output | string | pc | pc/device/off | 语音输出通道（决定 say 是否广播） | SB:106-115 |
| voice.guidance | boolean | true | — | 转向播报 | SB:109 |
| voice.stops | boolean | true | — | 停靠/到达播报 | SB:110 |
| voice.suggestions | boolean | true | — | 建议播报 | SB:111 |
| voice.rate | number | 1 | -10..10 | 语速（PC/设备共用） | SB:112 |
| voice.volume | number | 90 | 0..100 | 音量 | SB:113 |
| voice.pcVoice | string | "" | 空=最优可用 | PC 语音名 | SB:114 |
| voice.earlyM | number | 2000 | m | 高速提前播报距离 | SB:115 |
| mapDlc | string | owned | owned/all | 地图/路由 DLC 范围；改变时服务端重建并广播 mapdata | SB:116-118 |
| eta.fuelStopMin | number | 15 | game-minutes | ETA 加油停留 | SB:119-124 |
| eta.serviceStopMin | number | 25 | game-minutes | ETA 修理停留 | SB:120 |
| eta.pointStopMin | number | 0 | game-minutes | ETA 自选点停留 | SB:121 |
| eta.lightWaitSec | number | 15 | s | 每个交通灯等待 | SB:122 |
| eta.stopSignWaitSec | number | 4 | s | 每个停车标志等待 | SB:123 |
| junction.autoZoom | boolean | true | — | junction 自动缩放（客户端用） | SB:125 |
| junction.leadSec | number | 15 | s | junction 提前量（客户端用） | SB:125 |
| junction.lanes | boolean | true | — | 车道显示（客户端用） | SB:125 |
| junction.vibrate | boolean | true | — | 转向振动（客户端用） | SB:125 |
| camera.enabled | boolean | true | — | 倒车影像开关（客户端用） | SB:126 |
| camera.autoOnReverse | boolean | true | — | 倒车自动打开（客户端用） | SB:126 |
| layouts | object | {} | layoutKey → zone → widgetId[] | 客户端布局持久化（服务端只存整对象） | SB:127-128 |
| telltales | string[] 或 null | null | null=全部 12 项 | 警告灯选择（客户端用） | SB:129 |
| telltalesHideOff | boolean | false | — | 隐藏未点亮灯（客户端用） | SB:130 |
| buttons | string[] | 12 项 CTL mix 名（engine/light/hblight/flasher4way/lblinker/rblinker/wipers/parkingbrake/cruiectrl/horn/parking_cams/beacon） | — | dock 默认按钮（客户端 defaultLayout；WB 的 CarControlMix） | SB:131-144 |

**settings 读取/合并语义**：
- 启动：settings = mergeDeep(DEFAULT_SETTINGS, readJson('settings.json', {}))（readJson 先做顶层浅合并再 mergeDeep；文件缺失/损坏→默认）。@pending app-server：浅合并+深合并双层语义是否保留（SB:151-178）。
- GET：返回当前完整 settings 对象（200）。
- PUT：settings = mergeDeep(settings, body)；写 settings.json；广播 WS settings（含发起者）；若 mapDlc 变化→applyOwnedDlcs 重建（异步广播 mapdata）；返回完整 settings（200）。**mergeDeep 规则**：对象递归合并；数组/标量/null 覆盖；body 中缺失字段保留原值（SB:165-178）。
- 设置项单位/取值范围由客户端设置页约束；服务端不校验类型/范围（除业务使用处），非法值可能导致客户端/服务端行为异常——P2 需求建议服务端收窄校验（见 §7 未决）。

### 2.3 收藏与 job 窗口

**Favourite（/api/favourites、favourites.json.list 元素）**：

| 字段 | 类型 | 单位/取值 | 说明 | 依据 |
|---|---|---|---|---|
| id | string | 数字字符串 | Date.now() 毫秒串；服务端生成，客户端不解析 | SB:2594-2606,932 |
| name | string | 1..60 字符 | 请求 name 为空时默认 'Favourite'；超长截断 60 | SB:2594-2606 |
| lngLat | number[2] | [lng, lat] 度 | WGS84；客户端直接用于导航/显示 | SB:2594-2606 |
| createdAt | number | ms since epoch | 创建时间；客户端当前未消费 | SB:180-185 |

**FavouritesFile（favourites.json）**：{"list": Favourite[]}；启动读入内存，GET 返回数组本身，POST/DELETE 后写回整文件（SB:185-192,2592-2611）。

**JobWindow（/api/job/earliest、job-windows.json.map）**：

| 字段 | 类型 | 单位 | 说明 | 依据 |
|---|---|---|---|---|
| map 的键 | string | — | jobKey = companyId + '@' + cityId + '@' + deliveryTime（deliveryTime 为游戏分钟） | SB:1321-1326 |
| map 的值 | number | game-minutes | 用户输入的“最早到达”绝对游戏分钟（四舍五入整数） | SB:2615-2625 |

**JobWindowsFile（job-windows.json）**：{"map": Record<jobKey, number>}；启动读入；PUT /api/job/earliest 后写回整文件（SB:1321-1326,2615-2625）。

### 2.4 仪表盘状态快照（WS state 消息 payload；10 Hz）

state = snapshot()（SB:2297-2353）。**本表为本域 wire 权威（P2 修订）**：类型/存在性/可空/省略语义以此为准；REQ-TEL §2.7 只记录生成来源，REQ-PLUG §2.3 为插件原始 JSON 权威。nullable 列：否=出现时必有值且非 null；可省略=特定前置状态（见备注）字段不出现；是=可为 null。

| 字段 | 类型 | 单位/取值 | nullable | 语义/来源 | 依据 |
|---|---|---|---|---|---|
| type | string | "state" | 否 | 消息类型 | SB:2297-2353 |
| connected | boolean | — | 否 | 插件是否已连接（pluginConnected） | SB:619-646 |
| paused | boolean | — | 可省略（仅插件首帧到达前；首帧后恒有，不允许 null） | 游戏暂停（plugin paused 透传；source=REQ-TEL §2.7；原始 JSON=REQ-PLUG §2.3） | SB:2214,2297 + REQ-TEL |
| game | string | — | 可省略（仅插件首帧到达前；首帧后恒有 string，不允许 null） | 插件 game 标识（如 "ats 1.8"；passthrough；客户端未消费；REQ-PLUG §2.3 恒为 string） | SB:610-617；REQ-PLUG §2.3 |
| ch | object | channel→值 | 否（可为空对象） | 插件遥测 channel passthrough（不裁剪/不换算/不改名）；key/值语义=REQ-TEL §1.3/§2.2；客户端只读部分键（WB.TelemetryChannelKey） | SB:610-617；REQ-TEL |
| truck | object | 车辆配置 passthrough | 否（无配置时服务端发 {}） | 插件 configuration.truck（服务端 cfg.truck ?? {}；客户端用 'rpm.limit'/'fuel.capacity'；配置键集合=REQ-TEL §2.3） | SB:610-617,2297；REQ-TEL |
| lngLat | number[2] 或 null | [lng,lat] 度 | 是 | 卡车经纬度；无位置 null | SB:2297-2353 |
| posBearing | number | 度 [0,360)，2 位小数 | 可省略（无位置/bearing 不可知时省略；**禁止 null**） | **ADR-006 定稿**：真北 bearing（pos.b 同值，允许最多 1 个 state 周期滞后）；h 保留旧语义（新客户端不用） | ADR-006；BUG REQ-BUG-2-03 |

| fuelPct | number 或 null | % 0..100 | 是 | fuel.amount / fuel.capacity 乘 100；无数据 null（可能带多位小数） | SB:661-667 |
| damage | object 或 null | see JSON | 是 | {parts: Record<string, number(0..100 一位小数，键 engine/transmission/body/chassis/wheels)>, worst: string, max: number}；无 wear 数据 null | SB:1160-1184 |
| job | object 或 null | see JSON | 是 | 当前 job（jobInfo）；无 job null；字段表见下 | SB:1860-1894 |
| timing | object 或 null | see JSON | 是 | 交付时间/窗口（deliveryTiming）；无 job/时间数据 null | SB:1327-1395 |
| here | object 或 null | see JSON | 是 | 车辆停靠点（placeHere）；不满足条件 null | SB:1944-2000 |
| plan | object 或 null | see JSON | 是 | 行程计划（tripPlan）；无路线/无进度 null | SB:1060-1129 |
| jobProgress | object 或 null | see JSON | 是 | {value:0..1, leftM:display distance, plannedM:display distance}（ADR-017：physical metre×MAP_SCALE=20 的标称显示单位；见 §0.3）；无 job/plannedKm 或无法估算 null | SB:2386-2414；ADR-017 |
| restPlan | object 或 null | see JSON | 是 | {type:'required'/'spare'/'wait', name, etaMin:game-minutes, detail, lngLat:[lng,lat]}；无计划 null | SB:1415-1479,2297-2353 |
| events | object[] | 最近 5 条插件事件（旧→新） | 否（可空数组） | passthrough tel.events.slice(-5)；**元素 schema 唯一权威=REQ-PLUG §2.3 + REQ-PLUG-026**：{id:string, time:number(单调毫秒), attr?:object}；attr 为开放 JSON 对象（已观测字段 revenue/cargo.damage/distance.km 等见 REQ-PLUG §2.3，不假设闭集）；本域只承诺数组长度/顺序/透传，不另定/裁剪字段 | SB:2297,2214-2286；REQ-PLUG §2.3/REQ-PLUG-026 |
| clockTz | object 或 null | {shift:number(minutes，相对 BASE_TZ_MIN), abbr:string} | 是 | 车辆当前所在位置时区；无位置 null（客户端此时不显示缩写） | SB:2297-2353 |
| nav | object 或 null | see JSON | 是 | 导航状态；无路线 null | SB:2297-2353,1190-1290 |

**state 字段存在性/权威规则（P2 修订）**：本表为 wire 权威；REQ-TEL 记录来源/生成；REQ-PLUG 为原始 JSON 权威。首帧到达前 paused/game 省略；首帧后恒有（game=string、paused=boolean）；truck 恒为对象（无配置 {}）；ch 恒为对象；events 恒为数组（可空）；posBearing 无位置省略且禁止 null。**争议项（§7.1 待插件域回复）**：① 插件是否保证首帧即含 game/paused（PLUG §2.3 state JSON 恒有；server 首帧前无 tel → 省略）；② truck 配置键集合（客户端只消费 rpm.limit/fuel.capacity）。**events.attr 已关闭**：权威=REQ-PLUG §2.3/REQ-PLUG-026（开放 JSON，不假设闭集）。

**job（jobInfo，SB:1860-1894）字段表**（客户端消费 cargo/from/to/income/plannedKm/cargoDamage/cargoMass；其余为服务端附带，@pending REQ-TEL 来源）：

| 字段 | 类型 | 单位 | nullable | 语义 |
|---|---|---|---|---|
| cargo | string | — | 否 | 货物名（cargo 或 cargo.id） |
| from | string | — | 否 | "source.company, source.city" 拼接（可能含空段） |
| to | string | — | 否 | "destination.company, destination.city" 拼接（company 名称解析失败时用 id） |
| income | number | 金额（美元整数/浮点） | 否（插件缺失时 undefined→JSON 省略） | 报酬 |
| plannedKm | number | km | 否（可省略） | 计划里程 |
| cargoDamage | number 或 null | % 0..100 一位小数 | 是 | 货损（插件 job.cargo.damage 乘 1000 取整/10） |
| cargoMass | number | kg | 可省略 | 货物重量 |
| deliveryTime | number | game-minutes | 可省略 | 交付截止（jobInfo 内部用于 timing/jobKey） |
| market | string | — | 可省略 | job market 标识 |
| special | boolean | — | 可省略 | 是否 special job |
| companyId | string | token | 可省略 | 目的地公司 token |
| cityId | string | token | 可省略 | 目的地城市 token |
| sourceCompanyId | string | token | 可省略 | 装货公司 token |
| sourceCityId | string | token | 可省略 | 装货城市 token |

**timing（deliveryTiming，SB:1327-1395）字段表**：

| 字段 | 类型 | 单位 | nullable | 语义/公式 |
|---|---|---|---|---|
| now | number | game-minutes | 否 | 当前游戏时间（游戏时钟绝对分钟） |
| due | number | game-minutes | 否 | 交付截止（job.delivery.time） |
| dueIn | number | game-minutes | 否 | due - now（负=已超时） |
| eta | number 或 null | game-minutes | 是 | 预计剩余（游戏 GPS：navigation.time 秒/60；否则 plan.totalMin；无路线/无 GPS 时 null） |
| etaSource | string 或 null | game 或 dashlink | 是 | eta 来源；无 eta 时 null（可能字段省略） |
| earliest | number 或 null | game-minutes | 是 | 窗口开始：手动录入值（job-windows）或 due - windowHours 乘 60 猜测；0=不猜→null |
| earliestGuessed | boolean | — | 可省略 | earliest 是否为猜测（手动无值且有 guess 时 true） |
| tz.here | object | {shift:number(min), abbr:string} | 否（timing 存在时） | 车辆当前位置时区（=offset 减 BASE_TZ_MIN） |
| tz.dest | object | 同上 | 否 | 目的地时区（按公司城市坐标；无公司坐标时同 here） |
| spare | number 或 null | game-minutes | 是 | dueIn - eta（>0 富余；负=迟到）；无 eta null |
| early | number 或 null | game-minutes | 是 | earliest - (now+eta)（>0 提前到达窗口）；无 earliest/eta null |

**nav（state.nav，SB:2297-2353,1190-1290）字段表**（无 route 时整个字段 null）：

| 字段 | 类型 | 单位 | 说明 |
|---|---|---|---|
| next | RouteStep 或 null | — | 当前 maneuver（steps[prog.next]） |
| after | RouteStep 或 null | — | 下一 maneuver（steps[prog.next+1]） |
| nextIndex | number | index | prog.next |
| toNext | number | **physical metre** | 到下一 maneuver 的物理米 |
| offRoute | boolean | — | offRouteSince 大于 0（服务端偏航判定 40 physical m + 4 s）@pending 判据 REQ-NAV |
| remaining | number | **display distance**（physical metre × MAP_SCALE=20） | prog.remaining 乘 MAP_SCALE；见 ADR-017 |
| eta | number | **display time**（physical second × MAP_SCALE=20） | prog.eta 乘 MAP_SCALE（客户端 fmtDur 按秒解释；见 ADR-017） |
| progress | number | 0..1 | tripProgress（本次目的地总距离的已行驶比例；目的地变化重置，重算不重置） |
| progressIndex | number | index | prog.nearestIndex（最近线路点下标） |

**plan（tripPlan，SB:1060-1129）字段表**（无路线/无进度 null）：

| 字段 | 类型 | 单位 | 说明 |
|---|---|---|---|
| stops | array | — | [{id:string, name, kind:StopKind, n:1-based, arriveMin:game-minutes, stayMin:game-minutes}]（已过站点不包含） |
| totalMin | number | game-minutes | 到达最终目的地（不含最终停留） |
| driveMin | number | game-minutes | 行驶时间合计（乘 etaCal） |
| waitMin | number | game-minutes | 交通灯/停车标志等待（乘 CITY_TIME_SCALE=3 与 etaCal） |
| stopMin | number | game-minutes | 停留合计 |
| lights | number | count | 途中交通灯数 |
| signs | number | count | 途中停车标志数 |
| cal | number | 系数 | 当前 ETA 校准系数（etaCal，初值 1；服务端学习）@pending REQ-NAV |

**停靠点 kind（StopKind）**：service 端 Destination.kind 取值 'point'/'job'/'fuel'/'rest'/'service'/'favourite'（SB:669-675）；tripPlan/restPlan 的 kind 同源。

**jobProgress（SB:2386-2414）字段**：value(number 0..1，已行驶比例)、leftM(number **display distance** 剩余)、plannedM(number **display distance** 计划总里程)（ADR-017：physical metre×MAP_SCALE=20 的标称显示单位；见 §0.3）。无 job/无 plannedKm/无法估算时 null。

**restPlan（SB:1415-1479,2297-2353）字段**：type('required'/'spare'/'wait')、name(string)、etaMin(game-minutes，到休息点)、detail(string，含实时文案)、lngLat([lng,lat]，服务端附加)。

**here（placeHere，SB:1944-2000）字段**：kind('company'/'fuel'/'service'/'rest')、name(string)、action(string：Deliver cargo/Load cargo/Company/Refuel/Repair/Sleep)、needEngineOff(boolean；company=false，fuel/rest=true，service=false)、engineOn(boolean)、jobPlace(boolean；company 是否为当前 job 装/卸点；其它 kind false)。触发条件：actionPrompt.enabled、插件已连接、未暂停、速度不超过 1.5 m/s、处于站点半径内（SPOT_RADIUS_M）@pending 半径常量 REQ-MAP/REQ-NAV。

### 2.5 路线视图（WS route 消息、hello.route、GET/POST/DELETE /api/route 响应）

routeForClient()（SB:1190-1211）字段表：

| 字段 | 类型 | 单位 | 说明 |
|---|---|---|---|
| destination | RouteStop | — | 最终目的地（= stops 最后一项） |
| stops | RouteStop[] | — | 按行驶顺序，1..n；n 从 1 起，final 标记最后一项；每项 lngLat 为**该段线路上的到点**（route.line[stopEnd[i]]，失败回退 Destination.lngLat） |
| hasJob | boolean | — | 当前是否有 job（jobDest 非空，与 job 是否在路线上无关） |
| finalIsJob | boolean | — | 最终目的地 kind 是否为 job |
| line | number[][] | [lng,lat] 度 | 完整路线几何折线（客户端显示前平滑） |
| steps | RouteStep[] | — | 按行驶顺序（含最后 ARRIVE 步）；字段见下 |
| distance | number | **display distance**（physical metre × MAP_SCALE=20；game miles=distance/1609.344） | 路线总距离（内部 route 模型 physical metre 乘 MAP_SCALE；ADR-017） |
| duration | number | **display time**（physical second × MAP_SCALE=20） | 路线总时长（内部秒乘 MAP_SCALE；ADR-017） |

RouteStop（SB:1190-1211）：{id:string, kind:StopKind, name:string, lngLat:[lng,lat], n:number(1-based), final:boolean}。

RouteStep（服务端 ActiveRoute.steps，SB:676-700,900-980；客户端 nav.next/after 同构）：

| 字段 | 类型 | 单位 | 说明 |
|---|---|---|---|
| direction | string | BranchType 数字字符串（-3=ARRIVE） | 方向编码；客户端用 Number() 归一 |
| banner | string | — | 显示文本：ARRIVE 时=停靠点名（中间站加 "Stop N: " 前缀）；否则 maneuver banner.text（可能缺省） |
| lngLat | number[2] | [lng,lat] 度 | maneuver 点 |
| distance | number | **physical metre**（route 模型 distanceMeters 原值；不乘 MAP_SCALE；客户端仅用于 then<500 判定） | 到下一步距离（ADR-017；TBD-UIAPI-105b 用 P1/P5 黄金样例验证与 route 折线/route.distance 的关系） |
| duration | number | **physical second**（route 模型原值；不乘 MAP_SCALE；客户端未消费） | 本步预计时长（ADR-017） |
| exit | number | — | 环岛出口号（可省略） |
| then | string | BranchType 数字字符串 | thenHint 方向（可省略） |
| lanes | array | — | [{branches:number[], active?:number}]（active=建议车道）；可省略 |

### 2.6 建议（WS suggestion / hello.suggestion / POST /api/suggest 响应）

Suggestion（SB:1489-1510,1703-1740,2695-2719）字段表：

| 字段 | 类型 | 单位 | 说明 |
|---|---|---|---|
| id | string | — | Date.now() 毫秒串 |
| kind | string | fuel/rest/service | 建议类型 |
| reason | string | — | 理由文本（如 "Fuel at 22%" / "Damage 15% (body). Get it repaired" / "Easiest fuel to add to your route" / "Rest stop on your route" 等） |
| stop.name | string | — | 站点名（如 "Fuel + rest stop (I-5)" 或 "Service station (Bakersfield)"） |
| stop.lngLat | number[2] | [lng,lat] 度 | 站点经纬度 |
| stop.facilities | string[] | — | 设施图标键（gas_ico/parking_ico/service_ico/garage_large_ico 等，源自地图数据） |
| stop.distance | number | **display distance**（physical metre × MAP_SCALE=20） | 从车到站点距离（ADR-017；REQ-SUG §2.4） |
| stop.duration | number | **display time**（physical second × MAP_SCALE=20） | 从车到站点时长（ADR-017；REQ-SUG §2.4） |
| stop.detour | number 或省略 | **display time（game second 口径，physical second × MAP_SCALE=20）** | 相对路线绕行时长（仅路线场景）；REQ-SUG 定稿：<90 → "on your way"，否则 about N minutes extra；客户端按秒解释 |
| stop.detail | string 或省略 | — | 休息计划等的详细文案 |

WS 广播的 suggestion 会去掉内部 nodeUid（bigint，sb 用 {...suggestion,nodeUid:undefined}）；POST /api/suggest 的成功响应为 **stop 对象本身**（即上面 stop 字段集合，同样无 nodeUid）。

### 2.7 WebSocket 帧与消息契约（11 类 payload + 未知 type 忽略 = 12 条契约）

| 项 | 规则 | 依据 |
|---|---|---|
| URL | ws://<host>:<port>/ws（与页面同 host；页面 http，浏览器允许 ws） | SB:2832；REQ-WEB §4 |
| 帧 | 文本帧，UTF-8 JSON 对象；服务端每帧一个 JSON.stringify 对象；客户端只发 JSON 字符串 | SB:2290-2296,2844-2858 |
| 鉴权 | 无（连接即加入广播集合） | SB:2833-2834 |
| 心跳 | 无应用层 ping/pong/ack；断线由浏览器 websocket close 与客户端重连（REQ-WEB-090） | SB:2832-2870 |
| 多客户端 | clients Set；state/pos/route/suggestion/settings/arrived/notice/mapdata/say/refuel 广播给所有已连接客户端；每个新连接先收个人 hello | SB:2289-2296,2832-2842 |
| 顺序 | 同一连接内按 send 顺序（单线程）；hello 为该连接首帧；state 每 100 ms；pos 在插件帧后；其余事件即时 | SB:2297-2370,2832 |

服务端消息契约共 12 条 = 11 类有 payload 的消息（见下表 #1-#11）+ 1 条未知 type 忽略规则（#12）：

| # | type | payload 字段（完整见各 REQ） | 触发 | 频率 |
|---|---|---|---|---|
| 1 | hello | settings, route(routeForClient 或 null), suggestion(Suggestion 或 null，去 nodeUid) | 每个新 WS 连接建立时（首帧） | 每连接 1 次 |
| 2 | state | §2.4 全部字段 | 服务端定时器 | 10 Hz |
| 3 | pos | p:[lng,lat], b:度 [0,360) 2 位小数（ADR-006 必填）, h:0..1 旧 heading（保留，新客户端不用）, v:m/s | 插件遥测且位置/朝向变化 | 约 60 Hz（去重） |
| 4 | refuel | active:boolean, pct?:number(%) | 开始/结束加油 | 事件 |
| 5 | route | route(routeForClient 或 null) | 规划成功/清空路线 | 事件 |
| 6 | suggestion | suggestion(Suggestion 或 null) | 新建议/接受/忽略/自动接受 | 事件 |
| 7 | settings | settings(完整 AppSettings) | PUT /api/settings 后（含发起客户端） | 事件 |
| 8 | arrived | name:string, stop?:boolean(true=中途站，缺省=最终到达) | 到达站点/目的地 | 事件 |
| 9 | notice | text:string | 路线部分不可达被跳过等（当前仅此来源；语义=通用文本提示）@pending app-server：是否扩充来源 | 事件 |
| 10 | mapdata | 无 | DLC 集合变化重建地图后（applyOwnedDlcs） | 事件 |
| 11 | say | text:string, urgent?:boolean, rate:number(-10..10), volume:number(0..100) | settings.voice.output=device 的语音播报（REQ-UIAPI-119） | 事件 |
| 12 | 未知 type（忽略规则） | 无 payload；客户端必须忽略（无异常） | 前向兼容 | — |

> 计数口径（P2 修订）：**11 类有 payload 的服务端消息 + 1 条未知 type 忽略规则 = 12 条契约**；REQ-WEB/WB 的 12 类计数按此解释。发送方向另有 3 类客户端消息（press/action:engine/action:refuel），见 §2.8。

### 2.8 客户端→服务端消息

| 形状 | 字段 | 语义 | 服务端处理 | 依据 |
|---|---|---|---|---|
| press | press:string（输入 mix 名）, hold?:number ms | 仪表盘按键（点击/长按） | 仅当插件 WS OPEN 时转发 {press,hold}（hold clamp 0..6000，非数字→0，缺失→不发送 hold）；插件断开时静默丢弃 | SB:2844-2857,2741-2743 |
| action:engine | action:'engine', want?:'on'/'off' | 引擎两段式开/关；want 缺失=切换；want 非 on/off→按切换 | engineBusy 防重入；电门→起动机；等待遥测确认；插件断开时超时后放弃（客户端无错误回包） | SB:2757-2793；REQ-NAV/REQ-PLUG |
| action:refuel | action:'refuel' | 开始加满；再次发送=停止 | refuelState 单例；已在进行→置 stop=true；开始广播 refuel active:true，结束广播 active:false+pct | SB:2795-2830 |
| 未知消息 | 任意 | 忽略 | JSON 解析失败/其它字段忽略（try/catch 静默） | SB:2844-2862 |

### 2.9 静态资源与瓦片契约

| 路径 | 行为 | 响应 | 依据 |
|---|---|---|---|
| GET /api/meta | 地图边界/比例常量 | 200 {bounds:[minLng,minLat,maxLng,maxLat], mapMPerGameM:number, laneM:4.5} | SB:2518-2524 |
| GET /api/connect | 局域网地址+插件状态 | 200 {urls:string[]（http://ip:port，按私网/物理网卡排序）, plugin:boolean} | SB:2525-2526,2873-2894 |
| GET /api/qr.svg?u=<url> | 生成二维码 SVG；u 缺省=首个 LAN URL；仅接受 http 加 IPv4 点分加端口（可带尾 /） | 成功 200 image/svg+xml + no-cache；非法目标 400 空体 | SB:2527-2549 |
| GET /tiles/:z/:x/:y.pbf | 若 If-None-Match==TILE_ETAG→304；无瓦片→204 空 | 200 application/x-protobuf + no-cache + ETag（304/204 见行为） | SB:2496-2511,517-561 |
| GET /maplibre/<file> | 发送 MAPLIBRE_DIR 下 basename 文件（maplibre-gl.js/css） | 200 按扩展名 MIME 或 404 'not found' | SB:2721-2722,2415-2427 |
| GET /sprites.json、/sprites.png、/sprites@2x.json、/sprites@2x.png | 发送 SPRITES_DIR 下同名文件 | 200 对应 MIME（application/json / image/png）或 404 | SB:2723-2725,2415-2427 |
| GET / | index.html | 200 text/html; charset=utf-8 + no-cache | SB:2726-2735 |
| GET /connect | connect.html | 同上 | SB:2726-2735 |
| GET /<其它路径> | APP_DIR/<path> 静态文件；路径含 .. → 403 | 200 按 MIME 或 404 'not found' | SB:2726-2739 |
| 任意未处理异常 | catch 后 | 500 {error:'server error'}（JSON） | SB:2740-2743 |
| MIME 表 | .html text/html; charset=utf-8；.js text/javascript; charset=utf-8；.css text/css；.json application/json；.webmanifest application/manifest+json；.svg image/svg+xml；.png image/png；其它 application/octet-stream | 按扩展名返回对应 Content-Type | SB:2406-2414 |

### 2.10 持久化文件总览

| 文件 | 生产者/时机 | schema | 消费者/时机 | 依据 |
|---|---|---|---|---|
| data/settings.json | server PUT /api/settings 后 | Settings 部分/完整对象（见 §2.2） | server 启动（mergeDeep 默认值） | SB:151-178,2564-2571 |
| data/favourites.json | POST/DELETE /api/favourites 后 | {list: Favourite[]} | server 启动 | SB:180-192,2592-2611 |
| data/job-windows.json | PUT /api/job/earliest 后 | {map: Record<jobKey, number>} | server 启动 | SB:1321-1326,2615-2625 |

边界（非本域）：launcher.json（launcher 记忆游戏目录，REQ-LAUNCH）；voice/（Piper 模型，REQ-LAUNCH/REQ-PLAT）；map/（parser/gen/sprites，REQ-MAP）；logs/（REQ-NFR）。

## 3. REQ 索引（66 条）

| REQ | 标题 | 类别 | P1-WP7 证据（测试文件） | 状态 |
|---|---|---|---|---|
| REQ-UIAPI-001 | GET /api/meta | HTTP | http-routes | ✅ |
| REQ-UIAPI-002 | GET /api/connect（LAN 地址+插件状态） | HTTP | http-routes | ✅ |
| REQ-UIAPI-003 | GET /api/qr.svg（二维码与目标校验） | HTTP | http-routes | ✅ |
| REQ-UIAPI-004 | GET /api/cities | HTTP | http-routes | ✅ |
| REQ-UIAPI-005 | GET /api/settings | HTTP | http-routes | ✅ |
| REQ-UIAPI-006 | PUT /api/settings | HTTP | http-routes, dlc-timers | ✅ |
| REQ-UIAPI-007 | GET /api/mapdlc | HTTP | dlc-timers, http-routes | ✅ |
| REQ-UIAPI-008 | GET /api/voices | HTTP | http-routes | ✅ |
| REQ-UIAPI-009 | POST /api/voice/test | HTTP | http-routes | ✅ |
| REQ-UIAPI-010 | GET /api/favourites | HTTP | http-routes | ✅ |
| REQ-UIAPI-011 | POST /api/favourites | HTTP | http-routes | ✅ |
| REQ-UIAPI-012 | DELETE /api/favourites/:id | HTTP | 无直接（仅列表路径） | ❌ |
| REQ-UIAPI-013 | GET /api/search | HTTP | http-routes | ✅ |
| REQ-UIAPI-014 | PUT /api/job/earliest | HTTP | job-delivery（timing 用例） | ⚠ |
| REQ-UIAPI-015 | GET /api/route | HTTP | routing, http-routes | ✅ |
| REQ-UIAPI-016 | POST /api/route | HTTP | routing, http-routes | ✅ |
| REQ-UIAPI-017 | DELETE /api/route | HTTP | routing, http-routes | ✅ |
| REQ-UIAPI-018 | DELETE /api/route/stop/:id | HTTP | routing, job-delivery | ✅ |
| REQ-UIAPI-019 | POST /api/route/job | HTTP | routing, job-delivery | ✅ |
| REQ-UIAPI-020 | POST /api/suggestion/accept | HTTP | suggestions | ✅ |
| REQ-UIAPI-021 | POST /api/suggestion/dismiss | HTTP | suggestions（部分） | ⚠ |
| REQ-UIAPI-022 | POST /api/suggest | HTTP | suggestions | ✅ |
| REQ-UIAPI-023 | GET /tiles/:z/:x/:y.pbf | HTTP/静态 | http-routes, synthetic-map | ✅ |
| REQ-UIAPI-024 | GET /sprites* | HTTP/静态 | http-routes | ✅ |
| REQ-UIAPI-025 | GET /maplibre/* | HTTP/静态 | http-routes | ✅ |
| REQ-UIAPI-026 | 静态 web 资源与 MIME | HTTP/静态 | http-routes, bootstrap-defaults | ✅ |
| REQ-UIAPI-027 | 通用 HTTP 约定（错误/JSON/缓存/500） | HTTP | http-routes | ✅ |
| REQ-UIAPI-028 | 路线并发语义（已知缺陷） | HTTP | routing（queues replans 用例） | ⚠ 缺陷 |
| REQ-UIAPI-029 | LAN 地址生成规则 | HTTP | http-routes（connect） | ⚠ |
| REQ-UIAPI-030 | 端口/绑定/环境变量/启动就绪 | HTTP | bootstrap-defaults, game-docs-default | ✅ |
| REQ-UIAPI-101 | WS 升级与连接生命周期 | WS | http-routes | ✅ |
| REQ-UIAPI-102 | hello 消息 | WS | http-routes | ✅ |
| REQ-UIAPI-103 | state 快照消息（10 Hz） | WS | http-routes, routing, job-delivery, driving, dlc-timers | ✅ |
| REQ-UIAPI-104 | pos 消息（含 REQ-BUG-2 的 b） | WS | routing（pos 形状）；b 待修复 | ⚠ |
| REQ-UIAPI-105 | route 消息 | WS | routing | ✅ |
| REQ-UIAPI-106 | suggestion 消息 | WS | suggestions | ✅ |
| REQ-UIAPI-107 | settings 广播消息 | WS | http-routes（HTTP merge 部分） | ⚠ |
| REQ-UIAPI-108 | arrived 消息 | WS | driving | ✅ |
| REQ-UIAPI-109 | notice 消息 | WS | 无直接（skipped 广播未覆盖） | ❌ |
| REQ-UIAPI-110 | mapdata 消息 | WS | dlc-timers | ✅ |
| REQ-UIAPI-111 | say 消息 | WS | driving（语音用例） | ✅ |
| REQ-UIAPI-112 | refuel 消息 | WS | controls | ✅ |
| REQ-UIAPI-113 | 客户端 press 消息 | WS 入站 | controls, http-routes | ✅ |
| REQ-UIAPI-114 | 客户端 action:engine | WS 入站 | controls | ✅ |
| REQ-UIAPI-115 | 客户端 action:refuel | WS 入站 | controls | ✅ |
| REQ-UIAPI-116 | 消息顺序/频率/投递保证 | WS | http-routes（hello+10Hz） | ⚠ |
| REQ-UIAPI-117 | 非法/未知消息容忍 | WS | http-routes（malformed） | ✅ |
| REQ-UIAPI-118 | 插件断线降级 | WS | bootstrap（无插件启动） | ⚠ |
| REQ-UIAPI-119 | 语音输出选择与 say 边界 | WS | driving（语音）、http-routes（voices） | ⚠ |
| REQ-UIAPI-120 | state.posBearing（REQ-BUG-2） | WS 扩展 | 无（待修复） | ❌ 待定 |
| REQ-UIAPI-121 | settings.json 持久化 | 持久化 | http-routes（部分） | ⚠ |
| REQ-UIAPI-122 | favourites.json 持久化 | 持久化 | http-routes（部分） | ⚠ |
| REQ-UIAPI-123 | job-windows.json 持久化 | 持久化 | 无直接 | ❌ |
| REQ-UIAPI-124 | 读写时机/合并/损坏回退/原子性 | 持久化 | http-routes（500 路径部分） | ⚠ |
| REQ-UIAPI-125 | DATA_DIR/文件布局与多实例 | 持久化 | bootstrap（HOME 覆盖） | ⚠ |
| REQ-UIAPI-131 | 安全边界（LAN/无鉴权/路径/QR） | 横切 | http-routes（traversal/QR） | ✅ |
| REQ-UIAPI-132 | 序列化/大整数/JSON 兼容 | 横切 | http-routes（malformed） | ⚠ |
| REQ-UIAPI-133 | 单位/坐标/时间约定 | 横切 | 间接触及多测试 | ⚠ |
| REQ-UIAPI-134 | DLC 探测与 mapdata 重建 | 横切 | dlc-timers | ✅ |
| REQ-UIAPI-135 | 状态定时器与频率 | 横切 | http-routes | ⚠ |
| REQ-UIAPI-136 | 建议生命周期（dismiss/quiet/auto） | 横切 | suggestions | ✅ |
| REQ-UIAPI-137 | 到达/过站事件触发边界 | 横切 | driving | ✅ |
| REQ-UIAPI-138 | 语音文本来源边界（与 REQ-NAV） | 横切 | driving | ✅ |
| REQ-UIAPI-139 | 路由/交付/休息数据产生边界（与 REQ-NAV） | 横切 | routing/job-delivery | ✅ |
| REQ-UIAPI-140 | 瓦片缓存/ETag 语义 | 横切 | http-routes, synthetic-map | ✅ |
| REQ-UIAPI-141 | 名称/输入截断与长度限制 | 横切 | http-routes（favourite clamp；hold clamp） | ✅ |

> 状态：✅=P1-WP7 直接断言；⚠=部分/间接/依赖真实 map 或条件；❌=无 P1 测试或待修复。WP7 全部用例均带 describe.skipIf(!hasRealMap())（本机有真实 map 数据→可执行；CI 无数据时跳过，见 TRACEABILITY-UIAPI §4）。WB 锚点与详细验收见各 REQ 条目。

## 4. 需求条目

> 固定格式：行为 / 请求 / 响应 / 错误与边界 / 权威待确认（@pending） / 验收映射 / 依据。字段细节优先引用 §2 表格，避免重复。

### 4.1 HTTP API（REQ-UIAPI-001..030）

#### REQ-UIAPI-001 GET /api/meta

- **行为**：返回地图范围与比例常量，供客户端（或第三方前端）做坐标/宽度换算；无副作用。
- **请求**：GET /api/meta；无参数/体。
- **响应**：200 application/json <code>{"bounds":[minLng,minLat,maxLng,maxLat], "mapMPerGameM":number, "laneM":4.5}</code>。bounds 为城市标签经纬度包围盒（无城市时保持初始 [180,90,-180,-90]）；mapMPerGameM 由 LCC 投影按 1000 游戏米实测（SB:281-288）；laneM=4.5 游戏米。
- **错误与边界**：无参数校验；无 4xx；异常→500。响应无缓存头。
- **@pending**：bounds 是否应包含所有地图要素而非仅城市标签（客户端不用；REQ-MAP/app-server 确认）。权威待 app-server。
- **验收**：WP7 http-routes.test.ts「serves /api/meta and /api/connect」；WB：DashboardHttpClient 无对应方法（客户端不消费，供 P5 校验）。P3：TBD-UIAPI-001a（字段/类型/单位）、001b（bounds 边界）。
- **依据**：SB:2518-2524,281-289。

#### REQ-UIAPI-002 GET /api/connect

- **行为**：连接页轮询：返回本机局域网 URL 列表与插件连接状态。
- **请求**：GET /api/connect；无参数。
- **响应**：200 <code>{"urls":string[], "plugin":boolean}</code>；urls 为 "http://<private-ipv4>:<port>"，按“物理网卡优先（非虚拟网卡）+192.168.x 优先”排序（§REQ-UIAPI-029）；plugin=插件 WS 是否已连接（SB pluginConnected）。
- **错误与边界**：无线网卡/无 IPv4 时 urls=[]（连接页回退 location.origin）；无鉴权。
- **@pending**：IPv6/主机名支持（当前仅私网 IPv4）——待 app-server/NFR 定。
- **验收**：WP7 http-routes「serves /api/meta and /api/connect」；WP8 app-comms connect 相关/DEMO；WB DashboardHttpClient.getConnectInfo（@pending）。P3：TBD-UIAPI-002a。
- **依据**：SB:2525-2526,2873-2894。

#### REQ-UIAPI-003 GET /api/qr.svg

- **行为**：生成连接二维码 SVG。连接页以 qr.svg?u=<encodeURIComponent(url)> 使用。
- **请求**：GET /api/qr.svg?u=<url>；u 缺省=首个 LAN URL，再缺省=http://localhost:<port>。
- **响应**：200 image/svg+xml + Cache-Control: no-cache，SVG 内容（uqr renderSVG，border 2，黑白）。
- **错误与边界**：目标必须匹配 ^http://<IPv4 数字点分>:<端口>/?$，否则 400 空体（防注入/SSRF 文案）；u 可带尾斜杠；不支持 https/IPv6/主机名。
- **@pending**：IPv6/主机名/端口缺省是否放宽（待 app-server 确认）。
- **验收**：WP7 http-routes「serves the connect QR code and rejects injected targets」；WB StaticAssetServer.serveQrCode。P3：TBD-UIAPI-003a（接受/拒绝矩阵）。
- **依据**：SB:2527-2549。

#### REQ-UIAPI-004 GET /api/cities

- **行为**：返回 DLC 过滤后的城市标签列表（客户端创建 HTML marker）。
- **请求**：GET /api/cities；无参数。
- **响应**：200 <code>[{name:string, rank:number, capital:number, lngLat:[lng,lat]}]</code>；rank=城市规模等级（scaleRank 缺省 5）；capital=1/0；仅保留 guardOk(dlcGuard) 的城市。
- **错误与边界**：空数组合法；DLC 未拥有城市不返回；无分页/查询参数（全量，客户端自行按 zoom/rank 过滤）。
- **@pending**：rank/capital 取值域（REQ-MAP）。
- **验收**：WP7 http-routes「serves cities and search with favourites first」；WP8 app-map city labels（消费侧）；WB DashboardHttpClient.getCities。P3：TBD-UIAPI-004a。
- **依据**：SB:2548-2561,2447-2460。

#### REQ-UIAPI-005 GET /api/settings

- **行为**：返回当前完整 settings 对象（客户端启动/刷新用；与 hello.settings 一致）。
- **请求**：GET /api/settings；无参数。
- **响应**：200 AppSettings（完整字段见 §2.2）；无缓存头。
- **错误与边界**：settings 永远存在（启动即默认合并）；异常→500。客户端 tolerant：未知字段忽略、缺失走默认。
- **@pending**：settings 全量 schema 与服务端 DEFAULT_SETTINGS 权威（app-server 待定；WB 已对齐）。
- **验收**：WP7 http-routes「reads and deep-merges settings…」；WP8 app-ui settings 相关；WB SettingsStore/DashboardHttpClient 无 GET settings（客户端仅在 demo 用）。P3：TBD-UIAPI-005a。
- **依据**：SB:2562-2563,78-178。

#### REQ-UIAPI-006 PUT /api/settings

- **行为**：深合并 patch 到当前 settings、持久化、广播 settings、必要时重建地图数据。
- **请求**：PUT /api/settings；body=任意 JSON 对象 patch（可部分/嵌套；数组/标量/null 覆盖；非法 JSON 视为 {}）。
- **响应**：200 完整合并后 AppSettings（含发起者）。
- **副作用**：写 settings.json；broadcast {type:'settings',settings}（所有客户端）；若 mapDlc 变化→applyOwnedDlcs()（重建 tileIndex/站点/守卫，更新 TILE_ETAG，广播 mapdata，触发 replan）。
- **错误与边界**：不校验字段类型/值域（除业务使用处）；写文件失败→500（整请求 catch）；body 中未知字段会写入 settings（后续原样回显）@pending 是否应拒绝未知键。
- **@pending**：schema 校验/白名单、mapDlc 重建的同步/异步语义（当前 applyOwnedDlcs 同步后再广播 mapdata）待 app-server 确认。
- **验收**：WP7 http-routes（GET/PUT merge、mapDlc 重建）、dlc-timers（map mode 切换）；WP8 app-ui settings 保存；WB SettingsStore.save。P3：TBD-UIAPI-006a/b/c。
- **依据**：SB:2564-2571,594-608,165-178。

#### REQ-UIAPI-007 GET /api/mapdlc

- **行为**：设置页展示已拥有州列表/探测状态/当前模式。
- **请求**：GET /api/mapdlc。
- **响应**：200 <code>{"owned":string[], "detected":boolean, "mode":"owned"|"all"}</code>；owned=从 game.log 解析的已挂载 state DLC 名（大写）；detected=false 表示未读到 game.log（此时显示全部）。
- **错误与边界**：无 game.log/解析失败→detected=false、owned=[]（不报错）；DLC 集合在运行中变化（30 s 轮询）时后续响应更新。
- **@pending**：owned 命名格式/state 名来源（REQ-MAP/REQ-LAUNCH）。
- **验收**：WP7 http-routes、dlc-timers「detects the mounted map DLCs…」「re-reads…」「switches…」；WB DashboardHttpClient.getMapDlcInfo。P3：TBD-UIAPI-007a。
- **依据**：SB:2572-2577,218-275,580-608。

#### REQ-UIAPI-008 GET /api/voices

- **行为**：返回 PC 端可用语音名列表（设置页下拉）。
- **请求**：GET /api/voices。
- **响应**：200 string[]（Piper 模型 "Piper: <name>" + 系统语音名；每次请求前 refreshVoices）。
- **错误与边界**：无语音引擎/无模型→空数组或系统语音列表；不报错。
- **@pending**：voice 列表格式/可用性平台差异（REQ-PLAT）。
- **验收**：WP7 http-routes「lists voices and tests the voice」；WP8 app-ui voice tab；WB DashboardHttpClient.getVoices。P3：TBD-UIAPI-008a。
- **依据**：SB:2578-2581；platform.ts listVoices。

#### REQ-UIAPI-009 POST /api/voice/test

- **行为**：在 PC 上朗读固定测试句（设置页“测试语音”按钮）；仅影响 PC 输出，不广播 say。
- **请求**：POST /api/voice/test；无体/任意体（readBody 未用）。
- **响应**：200 {}。
- **副作用**：临时把 settings.voice.output 从 'off' 改为 'pc' 执行 say（固定英文句子：约 "In 400 feet, keep right towards I-5 N · Burlington. Use the two right lanes."，urgent=true），随后恢复原 output；**不持久化**该临时变更、不广播 settings。
- **错误与边界**：PC TTS 失败被 platform 层吸收（返回 200）；output=pc/device 时测试仍走 PC；并发测试请求会叠加朗读队列（无防重入）。
- **@pending**：测试句文本/语音引擎失败是否应返回错误（REQ-PLAT/app-server 确认）。
- **验收**：WP7 http-routes「lists voices and tests the voice」；WP8 app-ui voice tab（PC 分支 mock）；WB DashboardHttpClient.testVoice。P3：TBD-UIAPI-009a。
- **依据**：SB:2582-2591,2045-2057。

#### REQ-UIAPI-010 GET /api/favourites

- **行为**：返回全部收藏（客户端启动与收藏 sheet 用）。
- **请求**：GET /api/favourites。
- **响应**：200 Favourite[]（字段见 §2.3；顺序=创建顺序）。
- **错误与边界**：空数组合法；无分页/过滤；无缓存头。
- **@pending**：createdAt 是否应纳入客户端契约（客户端未用）。
- **验收**：WP7 http-routes「adds favourites with defaults…」；WP8 app-ui favourites；WB DashboardHttpClient.getFavourites。P3：TBD-UIAPI-010a。
- **依据**：SB:2592-2593,180-192。

#### REQ-UIAPI-011 POST /api/favourites

- **行为**：新增收藏并持久化，返回更新后的完整列表。
- **请求**：POST /api/favourites；body {name?:string, lngLat:[lng,lat]}（客户端总带 name；服务端对 name 为空/缺失回退 'Favourite' 并截断 60 字符）。
- **响应**：200 Favourite[]（含新项：id=String(Date.now())、name、lngLat、createdAt=Date.now()）。
- **错误与边界**：**服务端不校验 lngLat**（非数组/缺失也会写入，响应中该字段可能被 JSON 序列化省略）@pending 应否 400；name 不 trim（保留原样，仅截断）；同一毫秒并发创建 id 可能冲突（无去重）@pending app-server；写文件失败→500。
- **@pending**：输入校验（lngLat/name）与 id 冲突策略。
- **验收**：WP7 http-routes「adds favourites with defaults (name clamp) and lists them」（name 缺省/截断）；WP8 app-ui favourite save dialog；WB DashboardHttpClient.createFavourite。P3：TBD-UIAPI-011a（默认/截断）、011b（非法 lngLat 语义）。
- **依据**：SB:2594-2606。

#### REQ-UIAPI-012 DELETE /api/favourites/:id

- **行为**：删除指定 id 的收藏并持久化，返回更新后列表。
- **请求**：DELETE /api/favourites/<id>；id 必须匹配字母数字下划线（当前生成 id 为数字串）。
- **响应**：200 Favourite[]（不存在 id→列表不变仍 200）。
- **错误与边界**：id 含 '-' 等非单词字符不匹配路由→落到静态处理→404；无鉴权；写文件失败→500。
- **@pending**：id 匹配是否放宽（stop 路由允许 '-'，favourites 不允许）；不存在 id 是否应 404。
- **验收**：WP7 http-routes 未直接断言 DELETE（列表/删除路径部分）；WB DashboardHttpClient.deleteFavourite；WP8 app-ui favourites delete。P3：TBD-UIAPI-012a（删除/不存在）。
- **依据**：SB:2607-2612。

#### REQ-UIAPI-013 GET /api/search

- **行为**：文本搜索城市/公司/收藏；收藏优先、去重前 40 条。
- **请求**：GET /api/search?q=<text>；q 缺省空串。
- **响应**：200 SearchResult[]，元素 {kind:'city'|'company'|'favourite', name, detail, lngLat:[lng,lat]}；detail：城市=州、公司=城市名、收藏='Favourite'。规则：q trim+lowercase；长度<2→[]；城市仅已拥有 DLC；公司需 usableNodes（图可达/已拥有）；收藏名匹配 unshift 到最前；最多 40 条（公司循环在 out>60 时停止）。
- **错误与边界**：无结果→[]；不区分重音/大小写之外；无分页；无缓存。
- **@pending**：结果 kind 枚举/上限/排序（收藏优先是否应保持）待 app-server/REQ-SUG 确认。
- **验收**：WP7 http-routes「serves cities and search with favourites first」；WP8 app-ui search；WB DashboardHttpClient.search。P3：TBD-UIAPI-013a/b。
- **依据**：SB:2613-2614,2447-2490。

#### REQ-UIAPI-014 PUT /api/job/earliest

- **行为**：设置/清除当前 job 的“最早到达”窗口开始，持久化到 job-windows.json。
- **请求**：PUT /api/job/earliest；body {earliest:number|null}（绝对游戏分钟；数字且有限→Math.round；其它→删除记录）。
- **响应**：200 {earliest:number|null}（写入后的值；无记录时 null）。
- **错误与边界**：无活动 job（jobKey 为空）→409 {"error":"No active job"}；body 非法 JSON→{}→视为清除；写文件失败→500。
- **@pending**：无 job 时 409 vs 200 空操作；earliest 是否需范围校验（app-server）。
- **验收**：WP7 job-delivery（timing/窗口用例）、http-routes（无数据场景）；WP8 app-ui "arrive not before"；WB DashboardHttpClient.putJobEarliest。P3：TBD-UIAPI-014a。
- **依据**：SB:2615-2625,1321-1326。

#### REQ-UIAPI-015 GET /api/route

- **行为**：返回当前路线视图（客户端刷新/调试用；主更新走 WS route）。
- **请求**：GET /api/route。
- **响应**：200 routeForClient() 或 JSON null（无路线）。字段见 §2.5。
- **错误与边界**：无路线→null（不是 404）；不触发计算。
- **@pending**：无。
- **验收**：WP7 routing「handles route endpoints: GET null…」；WB DashboardHttpClient 无 GET（客户端不调用，P5 可断言）；P3：TBD-UIAPI-015a。
- **依据**：SB:2626-2628,1190-1211。

#### REQ-UIAPI-016 POST /api/route

- **行为**：新增中途点（默认 add）或替换终点（replace），重算路线并广播 route；返回新路线。
- **请求**：POST /api/route；body {lngLat:[lng,lat], name?:string, kind?:StopKind, mode?:'add'|'replace'}；lngLat 必须能在已拥有路网 3000 m 内找到节点（nodeForLngLat）。
- **响应**：200 routeForClient()（字段 §2.5）。
- **错误与边界**：无道路节点→400 {"error":"No road near that point"}；路线计算失败/无位置→409 {"error":<err>}（如 "No position from the game yet"/"No route found"/"Route calculation failed"）；name 默认 'Destination' 截断 80；kind 缺省 'point'（不校验枚举）；mode 缺省 add；jobRouteOff 被清除。**并发语义按 ADR-007**：本请求必须串行等待，返回与本次请求一致的结果，禁止 200+旧/空 route（详见 REQ-UIAPI-028）。
- **@pending**：kind 枚举校验/错误码分类（并发语义已由 ADR-007 定稿）。
- **验收**：WP7 routing「plans a route over the real map…」「orders many waypoints…」「reports an error…」「handles a destination at current position」、http-routes；WP8 app-map routeToPicked；WB DashboardHttpClient.requestRoute。P3：TBD-UIAPI-016a/b/c。
- **依据**：SB:2643-2674。

#### REQ-UIAPI-017 DELETE /api/route

- **行为**：结束导航：丢弃司机自选点（回退到 job 路线）；在纯 job 路线或带 all 参数时关闭引导直到下个 job/新点；重算并广播。
- **请求**：DELETE /api/route（可带查询参数 all）。
- **响应**：200 routeForClient()（可能为 null）。
- **错误与边界**：无位置等 replan 错误→409；own 判定：waypoints 非空或 finalDest 非空；带 all 强制 jobRouteOff=true；不删除 jobDest。
- **@pending**：重复 DELETE/无路线时语义（app-server）；并发时应串行等待并按 ADR-007 返回与本次调用一致的结果。
- **验收**：WP7 routing「handles route endpoints…」、http-routes；WB DashboardHttpClient.clearRoute。P3：TBD-UIAPI-017a。
- **依据**：SB:2630-2642。

#### REQ-UIAPI-018 DELETE /api/route/stop/:id

- **行为**：移除一个中途点/终点（id 为 job 时关闭 job 引导）；重算并广播。
- **请求**：DELETE /api/route/stop/<id>；id 为字母数字下划线或连字符。
- **响应**：200 routeForClient()。
- **错误与边界**：不存在 id→原路线重算（200）；id 为 job→jobRouteOff=true；replan 失败→409。
- **@pending**：id 命名空间（waypoint id/finalDest id/job）是否未来冲突。
- **验收**：WP7 routing「handles route endpoints: … stop delete…」、job-delivery；WP8 app-map stop menu；WB DashboardHttpClient.removeRouteStop。P3：TBD-UIAPI-018a/b。
- **依据**：SB:2664-2674。

#### REQ-UIAPI-019 POST /api/route/job

- **行为**：在按下 End 后重新引导到当前 job；重算并广播。
- **请求**：POST /api/route/job；无体。
- **响应**：200 routeForClient()。
- **错误与边界**：无活动 jobDest（无 job 或 job 不可达）→404 {"error":"No active job"}；replan 失败→409。
- **@pending**：404 文案/条件（app-server）；并发按 ADR-007 串行。
- **验收**：WP7 routing「handles route endpoints: … job 404…」、job-delivery；WP8 widgets trip tojob；WB DashboardHttpClient.requestJobRoute。P3：TBD-UIAPI-019a。
- **依据**：SB:2675-2683,2002-2042。

#### REQ-UIAPI-020 POST /api/suggestion/accept

- **行为**：接受当前建议：把建议站点作为 waypoint 加入路线，清空 suggestion 并广播 null，重算路线（route 广播）。
- **请求**：POST /api/suggestion/accept；无体。
- **响应**：200 {}。
- **副作用**：suggestion=null；broadcast suggestion null；waypoints.push({id,kind,name（去掉 on your route 后缀）,nodeUid,lngLat})；await replan()。
- **错误与边界**：无 suggestion→直接 200 {}（无副作用）；无位置/路线失败→后台 replan 错误只 log（HTTP 仍 200）@pending 应否返回 409；并发 replan 按 ADR-007 串行（本请求的副作用在最新 route 上完成）。
- **验收**：WP7 suggestions「finds fuel / rest / mechanic stops… accepting one into the route」；WP8 app-ui suggestion accept；WB DashboardHttpClient.acceptSuggestion。P3：TBD-UIAPI-020a。
- **依据**：SB:2684-2687,1842-1858。

#### REQ-UIAPI-021 POST /api/suggestion/dismiss

- **行为**：忽略当前建议：该 kind 15 分钟内不再自动建议；清空并广播 suggestion null。
- **请求**：POST /api/suggestion/dismiss；无体。
- **响应**：200 {}。
- **错误与边界**：无 suggestion→仍 200 {} 并广播 null（实现无条件执行 broadcast）。
- **@pending**：dismiss 时长 15 min 是否需可配置（app-server/REQ-SUG）。
- **验收**：WP7 suggestions（dismiss 路径未直接断言）；WP8 app-ui sugLater；WB DashboardHttpClient.dismissSuggestion。P3：TBD-UIAPI-021a。
- **依据**：SB:2688-2694,1694-1699。

#### REQ-UIAPI-022 POST /api/suggest

- **行为**：手动找最近的加油/休息/修理，生成建议并广播 suggestion；返回站点信息。
- **请求**：POST /api/suggest；body {kind:'fuel'|'rest'|'service'}（其它/缺失→fuel）。
- **响应**：200 stop 对象（Suggestion.stop 字段，去 nodeUid）：{name,lngLat,facilities,distance,duration,detour?,detail?}；单位见 §2.6（display distance/time；detour=display time/game second）。
- **错误与边界**：找不到站点→404 {"error":"Nothing found nearby"}；选择算法可能耗时（含真实路由重算）→请求延迟可能数秒；无位置时用最近站点；会覆盖当前 suggestion 并广播。
- **@pending**：响应是否应返回完整 Suggestion（含 id/kind/reason）——当前只返回 stop；app-server/REQ-SUG 确认。**detour 单位已由 REQ-SUG §0.3-6 定稿为 game second（display time）**。
- **验收**：WP7 suggestions「finds fuel / rest / mechanic stops…」「finds the best stop on a route」、http-routes（无数据）；WP8 widgets stop 按钮；WB DashboardHttpClient.suggestStop（P2-W2j 已补齐，§6.1）。P3：TBD-UIAPI-022a；P5：建议 UI 端到端。
- **依据**：SB:2695-2719,1532-1740。

#### REQ-UIAPI-023 GET /tiles/:z/:x/:y.pbf

- **行为**：按需生成/缓存矢量瓦片；支持 revalidate（304）与空瓦片（204）。
- **请求**：GET /tiles/<z>/<x>/<y>.pbf；可带 If-None-Match: TILE_ETAG。
- **响应**：If-None-Match 与当前 TILE_ETAG 完全相等→304 + ETag（无体）；无瓦片→204（无体）；否则 200 application/x-protobuf + Cache-Control: no-cache + ETag，body=vtpbf 编码瓦片。
- **错误与边界**：z/x/y 由正则提取为数字，不做范围校验（越界→getTile 返回 null→204）；瓦片索引按 DLC 重建，TILE_ETAG 随之变化（重启/重建后旧缓存立即失效）；缓存 size 超过 4000 清空；瓦片内容/层名约定见 REQ-MAP（客户端 layers 引用 source-layer areas/roads/pois）。
- **@pending**：source-layer/属性字段（w/roadType/color/sprite/poiType 等）属 REQ-MAP；HTTP 层契约已定。
- **验收**：WP7 http-routes「serves vector tiles, revalidates them and answers 204 for empty tiles」；synthetic-map「builds tiles…」「overflows and clears the tile cache…」；WB MapStyleSpec/MapEngine（消费）。P3：TBD-UIAPI-023a/b。
- **依据**：SB:2496-2511,514-561。

#### REQ-UIAPI-024 GET /sprites*（spritesheet）

- **行为**：按 MapLibre sprite URL 约定发送用户地图目录的 spritesheet 文件。
- **请求**：GET /sprites.json、/sprites.png、/sprites@2x.json、/sprites@2x.png（仅这四个精确名）。
- **响应**：200 对应 MIME（application/json / image/png）+ no-cache；文件缺失→404 'not found'。
- **错误与边界**：文件由打图流程生成（REQ-MAP）；不存在时客户端图标不显示但地图可用（客户端降级）。
- **@pending**：@2x 是否必须存在（REQ-MAP）。
- **验收**：WP7 http-routes「serves MapLibre, sprites and static web assets」；WB MapStyleSpec.sprite。P3：TBD-UIAPI-024a。
- **依据**：SB:2723-2725,2415-2427。

#### REQ-UIAPI-025 GET /maplibre/*

- **行为**：发送打包的 MapLibre GL JS 资产（js/css）。
- **请求**：GET /maplibre/<file>。
- **响应**：200 按扩展名 MIME（js/css/通用）+ no-cache；缺失→404。
- **错误与边界**：仅取 path.basename（不接受子目录/穿越）；版本 5.18.0 由构建打包（BUILD）。
- **@pending**：MapLibre 版本/资产清单（REQ-BUILD）。
- **验收**：WP7 http-routes「serves MapLibre, sprites and static web assets」；WP8 smoke（脚本加载 mock）。P3：TBD-UIAPI-025a。
- **依据**：SB:2721-2722,2415-2427。

#### REQ-UIAPI-026 静态 web 资源与 MIME

- **行为**：提供 dashboard/连接页静态资产：/ 映射 index.html；/connect 映射 connect.html；其它路径映射 APP_DIR/<path>。
- **请求**：GET <path>。
- **响应**：200 按 MIME 表（§2.9）+ Cache-Control: no-cache；文件缺失→404 纯文本 'not found'；路径含两个连续点号→403 空体。
- **错误与边界**：未知扩展名→application/octet-stream；仅在 server 正常运行时提供（setup 阶段由 launcher 提供 setup.html，REQ-LAUNCH）；无目录列表、无 gzip/压缩、无 Range。
- **@pending**：是否支持 gzip/HTTP 缓存策略（NFR-PERF）。
- **验收**：WP7 http-routes「serves MapLibre, sprites and static web assets」「rejects path traversal」；bootstrap-defaults「serves the web app from the default web folder…」；WP8 smoke（真实 index.html 加载）。P3：TBD-UIAPI-026a/b。
- **依据**：SB:2406-2427,2726-2739。

#### REQ-UIAPI-027 通用 HTTP 约定（错误/JSON/缓存/方法/500）

- **行为**：所有 HTTP 请求的统一处理规则。
- **规则**：
  1. JSON 响应 Content-Type: application/json；错误体 {"error": string}；
  2. 未匹配的方法/路径落到静态文件处理（可能 404），**没有 405**；GET /api/route 等未穷举路径同此；
  3. 请求体非法 JSON 时 readBody 返回 {}（不 400），继续业务逻辑；
  4. 任意未捕获异常→log + 500 {"error":"server error"}，服务继续运行；
  5. 静态/瓦片/QR 的 Cache-Control 见 §2.9；JSON API 无 Cache-Control；
  6. 无 CORS 头、无 Set-Cookie、无鉴权。
  7. **错误体例外**：launcher setup 端点（交接前）不属本域 dashboard API，错误体与状态码由 REQ-LAUNCH/ADR-003 定义（非法 JSON→400，{ok:false,error}）；本域端点不使用 {ok}。
  8. **错误→退出码**：本域只定义 HTTP；库错误/退出码映射按 ADR-008 Q-LIBS-02 与 ADR-013 生命周期表（见 §0.5/§8），服务端不向客户端暴露进程退出码。
- **错误与边界**：readBody 对超大请求体无上限（内存风险）@pending NFR；URL 解析异常由 Node 处理（可能 400）。
- **@pending**：请求体大小上限/超时/并发上限（NFR/app-server）；ADR-003 的 64KiB 上限适用于 launcher setup 端点，不自动适用于 dashboard API。
- **验收**：WP7 http-routes「tolerates malformed request bodies and WebSocket frames」「keeps the whole API alive after a write failure (500 path)」；P3：TBD-UIAPI-027a/b。
- **依据**：SB:2406-2445,2491-2743。

#### REQ-UIAPI-028 路线并发语义（ADR-007 定稿；有意差异）

- **目标行为（ADR-007 定稿）**：server 对并发 route/replan 请求**串行化**——后到请求等待当前计算完成后，基于最新状态重算，并返回与**该请求**一致的结果；禁止返回 200 + 旧/空 route。
- **P1 现状（历史证据，不构成目标契约）**：路线计算全局单飞；routing_busy 时 replan() 设 replanQueued=true 并立即返回 null，HTTP 处理器把 null 当成功→200 + 当前 routeForClient()（可能旧/空），后台合并补算；WS route 在之后补发。
- **HTTP 契约**：所有会触发 replan 的端点（POST/DELETE /api/route、POST /api/route/job、DELETE /api/route/stop/:id、POST /api/suggestion/accept 的同步部分）在成功时返回与本次请求状态一致的 routeForClient()；失败按各端点 400/404/409 定义。不采用 202/status queued 或 409 busy 作为常规语义（ADR-007 未采纳）。
- **WS 契约**：串行化后的 route 广播仍按 §REQ-UIAPI-105；客户端不得依赖“先到的 HTTP 旧 route 再被 WS 更新覆盖”的旧行为。
- **实现/测试要求**：P3 需提供可控的“计算中”同步点（P1 无 export；Go 实现可用可控等待），构造两个并发请求，断言：① 每个 response 对应其请求的最新状态；② 任一 response 不得是规划前的旧 route（除非本次请求就是清空）；③ 无 200+null/旧 route。P5 按修复后行为验收，并登记“有意差异”（原实现旧行为不纳入一致性）。
- **验收**：WP7 routing「queues replans requested while a route calculation is running」（仅证明 P1 现状排队）；P3：TBD-UIAPI-028a（两并发请求各自结果）、028b（与自动 replan 竞态）、028c（禁止旧 route 断言）；P5：并发导航对照（按修复后）。
- **依据**：ADR-007；SB:702-704,839-857,2643-2649；WP7 报告 §缺陷/风险 2；p2-requirements-review P0-005。

#### REQ-UIAPI-029 LAN 地址生成规则

- **行为**：为连接页/QR 生成可被手机访问的地址列表。
- **规则**：枚举 os.networkInterfaces 的 IPv4；排除 internal 与非私网地址（10./192.168./172.16-31.）；排除名称匹配虚拟网卡（vethernet/virtualbox/vmware/wsl/hyper-v/loopback/tailscale/zerotier/vpn/bluetooth，正则不区分大小写）；评分=物理网卡(+2)+192.168 前缀(+1)（虚拟网卡 0 分），按分数降序；输出 http://<ip>:<PORT>。
- **错误与边界**：无匹配→[]；同分保持枚举顺序（稳定排序由 JS sort 保证 Node 版本相关）@pending 稳定排序；不做连通性探测。
- **@pending**：虚拟网卡名单/排序规则是否需可配置（app-server/NFR）。
- **验收**：WP7 http-routes（/api/connect 断言 urls 形状）间接；P3：TBD-UIAPI-029a（用 mock networkInterfaces 断言过滤/排序）；需 app-server 提供可注入 networkInterfaces（当前直接 os）。
- **依据**：SB:2873-2894。

#### REQ-UIAPI-030 端口/绑定/环境变量/启动就绪/退出（ADR-013）

- **行为**：server 监听 0.0.0.0:<CODRIVER_PORT 或 8080>；启动完成后打印 ready 行并可通过 /api/meta 探测；SIGTERM/SIGINT 优雅退出。
- **规则**：
  1. 端口：CODRIVER_PORT/--port 解析为非 0 数字则用，否则 8080；--port 0 仅 CODRIVER_TEST_MODE=1 允许（P5），并在 ready 行输出实际端口；绑定所有网卡（LAN 可访问）；HTTP/WS/瓦片同端口。
  2. 环境（P1 原名）：CODRIVER_PROGRAM_DIR/HOME/WEB_DIR/MAPLIBRE_DIR/PIPER_EXE/GAME_DOCS/PORT；测试/开发新增：CODRIVER_PLUGIN_WS（默认 ws://127.0.0.1:25555/ws；非 loopback 需 TEST_MODE=1）、CODRIVER_TEST_MODE、CODRIVER_LOG_LEVEL、CODRIVER_DATA_DIR、CODRIVER_RESOURCES_DIR、--headless/--data-dir/--web-dir/--maplibre-dir/--game-docs/--log-level（ADR-013；不改变线上契约）。
  3. 就绪（ADR-013）：stdout 输出一行 HH:MM:SS ready: open <urls>（必须含 "ready: open" 子串；URL 列表至少含 http://127.0.0.1:<port>）；launcher 以 /ready: open/ 检测；P5 以 GET /api/meta 200 为权威（30s/60s 超时）。不新增 /health 端点。
  4. 退出（ADR-013 有意差异）：SIGTERM/SIGINT → 停止监听、关闭 dashboard/插件连接、释放端口，≤5s 退出 0；端口占用/地图加载失败 → 日志明确错误并退出 1（不打印 ready）；launcher 传播子进程退出码。
- **错误与边界**：端口占用→server 退出 1（launcher 转发）；地图数据缺失/加载失败→退出 1；优雅退出超时→记录并强制退出（1）；Windows 用 console ctrl handler + Job Object 防孤儿。
- **@pending**：无（ADR-013 已定稿；REQ-LAUNCH/PLAT 同步环境变量总表）。
- **验收**：WP7 bootstrap-defaults「serves the web app from the default web folder and on the default port 8080」、game-docs-default；P3：TBD-UIAPI-030a（端口/env/--port 0）、030b（ready 行/正则）、030c（SIGTERM→0/端口释放）；P5：§3.5 harness 契约。
- **依据**：SB:54-70,2895-2906；ADR-013；06-go-design/cli-lifecycle.md §3.5/§4。

### 4.2 WebSocket（REQ-UIAPI-101..120）

#### REQ-UIAPI-101 WS 升级与连接生命周期

- **行为**：浏览器连接 ws://<host>:<port>/ws；服务端接受后加入广播集合，立即发送个人 hello；连接关闭时从集合移除。无鉴权、无子协议、无应用层心跳。
- **请求**：HTTP Upgrade（WebSocket handshake），路径必须 /ws；其他路径不升级（ws 库 404/关闭）。
- **响应**：握手 101；连接建立后首帧 hello（§REQ-UIAPI-102）。
- **错误/边界**：重复连接各自独立（多设备）；同一浏览器多 tab=多连接；无 ping/pong 应用消息（底层 WS 库可能响应协议 ping，但无业务心跳）；无消息 id/ack/重传；断线期间事件不补发（重连得 hello+下一 state）。
- **@pending**：是否需要应用层心跳/背压（NFR）。
- **验收**：WP7 http-routes「sends hello and 10 Hz state snapshots to dashboards」；WP8 app-comms reconnect（客户端）；WB ClientProtocol.connect/ConnectionState。P3：TBD-UIAPI-101a/b。
- **依据**：SB:2832-2871,2289-2296。

#### REQ-UIAPI-102 hello 消息

- **行为**：每个连接的首帧，用于客户端冷启动恢复设置/路线/建议。
- **字段**：type='hello'；settings=完整 AppSettings（§2.2）；route=routeForClient() 或 null（§2.5）；suggestion=Suggestion 或 null（去 nodeUid，§2.6）。
- **时序**：连接建立后立即发送，早于任何后续 state/pos/事件；不等待客户端消息。
- **错误/边界**：route/suggestion 为当前内存状态（可能旧/空）；settings 与 GET /api/settings 一致；bigint 已防御剔除/转 hex。
- **@pending**：是否需带 protocolVersion/服务器能力（app-server）。
- **验收**：WP7 http-routes「sends hello and 10 Hz state snapshots…」；WP8 app-comms「handles every message type」（hello）；WB WsHelloMessage。P3：TBD-UIAPI-102a。
- **依据**：SB:2835-2842。

#### REQ-UIAPI-103 state 快照消息（10 Hz）

- **行为**：全局定时器每 100 ms 生成 snapshot() 并广播给所有连接；客户端全量渲染。
- **字段**：type='state' + §2.4 全部字段（connected/paused/game/ch/truck/lngLat/posBearing/fuelPct/damage/job/timing/here/plan/jobProgress/restPlan/events/clockTz/nav）；字段存在性/可空/省略语义以 §2.4 为 wire 权威（paused/game 首帧前省略；truck 恒有；posBearing 无位置省略）。
- **时序/频率**：每 100 ms 一次（服务端启动即开始；按连接发送时只发 OPEN 连接）；与插件帧解耦（插件未连接时仍发 connected=false 的 state）。
- **错误/边界**：无插件时 ch={}、job=null 等 null/缺省组合；字段组合必须始终自洽（如 nav 非 null 当且仅当 route 非 null——@pending 竞态窗口）；无事件重放（只含当前快照，events 最近 5 条）。
- **@pending**：state 与 route 广播的原子性（同一 tick 内 route 变更时可能一帧旧 route 配新 nav）@pending app-server；posBearing 已按 ADR-006 定稿（见 REQ-UIAPI-120）。
- **验收**：WP7 http-routes「sends hello and 10 Hz state snapshots…」、routing「feeds telemetry… into snapshot」、job-delivery/driving/dlc-timers 多断言；WP8 app-comms「handles every message type」；WB DashboardState/WsStateMessage。P3：TBD-UIAPI-103a/b/c。
- **依据**：SB:2297-2353,2352。

#### REQ-UIAPI-104 pos 消息（ADR-006 定稿：b 必填 + h 保留）

- **行为**：插件遥测到达且出现位置后广播轻量位置帧，供客户端平滑相机。
- **字段（ADR-006 定稿）**：type='pos'；p=[lng,lat]（WGS84 度）；**b=真北 bearing 度 [0,360)，保留 2 位小数（四舍五入），必填**（= gridHeading + γ；γ=n×(lng−lng0)，ATS n=0.6304776973154274/lng0=−96，ETS2 n=0.785270637178798/lng0=15；服务端计算，客户端不得重算）；h=游戏 heading 0..1（保留旧语义兼容，新客户端不使用）；v=速度 m/s（缺省 0）。
- **时序/频率**：每次插件遥测帧（约 60 Hz）且 (lngLat,rot0) key 变化才发；无位置/无客户端不发；去重避免暂停时重复帧。
- **错误/边界**：插件断开后停止；无位置时无 pos（state.lngLat 仍可能为最后值或 null）；数值非有限（NaN/Infinity）按“无位置”处理不广播；b 不输出 null。
- **@pending**：无（b 字段/精度 ADR-006 定稿；频率上限由 REQ-PLUG 插件帧率约束）。
- **验收**：WP7 routing（断言 pos 形状；修复后扩 b/精度/范围）；WP8 app-comms pos 消费、相机；WB PositionMessage/WsPosMessage（P2-W2j 已按 ADR-006 更新）。P3：TBD-UIAPI-104a（字段/精度/范围）、104b（b 与 state.posBearing 一致性）、104c（去重/无位置省略）；P5：BUG-2 样本残差 + 客户端箭头对齐。
- **依据**：ADR-006；BUG REQ-BUG-2-03/04；SB:2354-2370,2290-2296。

#### REQ-UIAPI-105 route 消息

- **行为**：路线变化（规划成功/清空/重算/接受建议）时广播完整路线视图。
- **字段**：type='route'；route=routeForClient() 或 null。payload 见 §2.5。
- **触发**：buildRoute 成功（SB:989）、clearRoute（SB:1187，route:null）、到达中间站或重规划后等。
- **错误/边界**：规划失败不广播 route（HTTP 409），客户端保留旧路线（可能过期）；route 消息与 state.nav 更新可能不同步（见 103 @pending）。
- **@pending**：规划失败时是否应广播错误/清空（app-server）；并发下的 route 广播顺序按 ADR-007 串行队列（见 REQ-UIAPI-028）。
- **验收**：WP7 routing「plans a route over the real map and publishes it」「notices an intermediate stop…」「queues replans…」；WP8 app-map showRoute；WB WsRouteMessage。P3：TBD-UIAPI-105a/b。
- **依据**：SB:984-990,1185-1188。

#### REQ-UIAPI-106 suggestion 消息

- **行为**：新建议生成/建议被接受或忽略时广播。
- **字段**：type='suggestion'；suggestion=Suggestion（去 nodeUid）或 null。触发：checkNeeds 自动建议（suggestions=auto/ask）、POST /api/suggest、acceptSuggestion、dismiss、自动接受后清空。
- **错误/边界**：无建议时 null；同一时刻仅一个 suggestion（最新覆盖）；接收方可能错过中间状态（只收最新）。
- **@pending**：suggestions=ask vs auto 的广播差异（auto 自动接受后是否仍广播）@pending REQ-SUG/app-server。**detour 单位已定稿：display time/game second（physical×MAP_SCALE；REQ-SUG §0.3-6）**。
- **验收**：WP7 suggestions 系列；WP8 app-ui suggestions；WB WsSuggestionMessage/SuggestionController。P3：TBD-UIAPI-106a/b。
- **依据**：SB:1703-1740,1842-1858,2688-2694,1823。

#### REQ-UIAPI-107 settings 广播消息

- **行为**：任何客户端 PUT /api/settings 后，向所有连接（含发起者）广播完整 settings。
- **字段**：type='settings'；settings=完整 AppSettings。
- **时序**：PUT 处理器内同步写文件后立即 broadcast，再返回 HTTP 200。
- **错误/边界**：写文件失败→异常→500，不广播；并发 PUT 可能乱序（最后广播者胜，但 settings 文件为最后写入者）；无版本号/etag。
- **@pending**：并发设置合并/冲突语义（app-server/NFR）。
- **验收**：WP7 http-routes「reads and deep-merges settings…」、dlc-timers map 模式；WP8 app-comms settings 消息；WB WsSettingsMessage。P3：TBD-UIAPI-107a/b。
- **依据**：SB:2564-2571。

#### REQ-UIAPI-108 arrived 消息

- **行为**：提示到达中途站或最终目的地。
- **字段**：type='arrived'；name=站点/目的地名；stop=true 表示中途站（缺省/省略=最终到达）。
- **触发**：onTelemetry：中间站（离路线末点 80 physical m 内、路线有 >1 站）→立即广播 stop:true；最终站（剩余<40 physical m 且速度<1、持续 8 s）→广播无 stop。
- **错误/边界**：无位置/无路线不触发；同一最终到达只广播一次（arrivedSince 重置）；插件暂停可能延迟；到达后可能自动 replan（后续 route 消息）。
- **@pending**：最终到达计时的 8 s 确认是否保留（REQ-NAV）。
- **验收**：WP7 driving「announces arrival at the destination and clears the route」、routing（intermediate stop）；WP8 app-comms arrived；WB WsArrivedMessage。P3：TBD-UIAPI-108a/b。
- **依据**：SB:2214-2262。

#### REQ-UIAPI-109 notice 消息

- **行为**：通用文本通知（当前唯一来源：规划时部分停靠点不可达被跳过）。
- **字段**：type='notice'；text=string（如 "Can't reach X, skipped"）。
- **触发**：buildRoute 中 skipped 非空→广播；每条路线一次。
- **错误/边界**：无严重级别/分类字段；客户端只显示 toast；不持久化；可能被后续通知覆盖。
- **@pending**：notice 是否应扩展来源（引擎失败、服务器错误）/增加级别（app-server/REQ-NAR）。
- **验收**：P1 无直接（skipped 分支未覆盖，WP7 报告豁免候选）；WB WsNoticeMessage。P3：TBD-UIAPI-109a（构造不可达停靠点→notice）。
- **依据**：SB:982-988。

#### REQ-UIAPI-110 mapdata 消息

- **行为**：地图数据重建完成后通知客户端重载地图（客户端 setStyle + 相机保持 + 城市标签重载）。
- **字段**：type='mapdata'；无其它字段。
- **触发**：applyOwnedDlcs()：已拥有 DLC 集合变化（game.log 轮询 30 s）或 settings.mapDlc 变化；重建 tileIndex/站点/守卫、更新 TILE_ETAG，然后广播 mapdata，并触发 replan（后续 route 消息）。
- **错误/边界**：无 payload，客户端无法区分原因；重建期间旧瓦片请求可能 304（旧 ETag）直到更新完成（同一事件循环内同步完成，窗口小）；客户端应重置 sprite/城市标签。
- **@pending**：是否应带新 ETag/新 DLC 列表（app-server）。
- **验收**：WP7 dlc-timers「detects the mounted map DLCs…」「re-reads…」「switches…」；WP8 app-map reloadMapData/mapdata；WB WsMapDataMessage/MapView.reloadMapData。P3：TBD-UIAPI-110a/b。
- **依据**：SB:594-608,2525-2526,516。

#### REQ-UIAPI-111 say 消息

- **行为**：服务端要求在仪表盘设备上朗读语音（settings.voice.output='device' 时）。
- **字段**：type='say'；text=string（完整句子）；urgent=boolean（true 表示打断当前朗读）；rate=number（settings.voice.rate，-10..10）；volume=number（settings.voice.volume，0..100）。
- **触发**：say(text, urgent) 且 settings.voice.output==='device'（pc 走 PC TTS，off 静默）；来源：转向播报、到达/过站、建议、重算提示、voice/test 之外的语音（voice test 强制 PC，不广播）。
- **错误/边界**：无 language/voice 字段（客户端固定 en-US 并按规则选 voice，REQ-WEB-078）；消息丢失不可恢复（无重播）；rate/volume 无单位校验（客户端 clamp @pending）；空 text 不发。
- **@pending**：是否需 lang/voice 字段（REQ-PLAT/REQ-WEB）；rate/volume 范围（app-server）。
- **验收**：WP7 driving「speaks an early highway call…」「reroutes… and speaks」「announces arrival…」、suggestions（speaks）；WP8 app-comms say 消费；WB WsSayMessage。P3：TBD-UIAPI-111a（字段/边界）、111b（pc/off 不广播）。
- **依据**：SB:2045-2057,2055。

#### REQ-UIAPI-112 refuel 消息

- **行为**：加油流程状态广播。
- **字段**：type='refuel'；active=boolean；pct=number(%) 仅结束帧（active=false）携带，值为结束时 fuelPct（可能 null→JSON 省略）。
- **触发**：refuelFull() 开始→立即广播 active:true；结束（加满/超时 240 s/不在加油/驶离/手动停止）→广播 active:false + pct。
- **错误/边界**：同一时刻单例（再次 action:refuel 只置 stop=true，不重复广播开始）；插件断开会中止（可能触发结束帧）；多客户端任一可发起/停止。
- **验收**：WP7 controls「refuels to full…」「stops refuelling…」；dlc-timers（超出加油会话）；WP8 app-comms refuel；WB WsRefuelMessage/ActionPrompt。P3：TBD-UIAPI-112a/b。
- **依据**：SB:2795-2830。

#### REQ-UIAPI-113 客户端 press 消息

- **行为**：仪表盘按键转发给插件。
- **字段**：press=string（输入 mix 名，如 'light'/'horn'/'parking_cams'/'activate'）；hold=number(ms) 可选。
- **处理**：仅当插件 WS OPEN 时转发；hold=clamp(Number(hold)||0,0,6000)；hold>0 发送 {press,hold}，否则 {press}；插件断开/消息无 press→丢弃；无错误回包。
- **错误/边界**：非法 JSON 静默忽略；press 非字符串被 String()；未知 mix 由插件忽略（REQ-PLUG）；hold 超限截断。
- **@pending**：是否需要客户端 ack/失败反馈（REQ-WEB 无；app-server 确认）。
- **验收**：WP7 controls「forwards raw dashboard button presses with the hold clamp」、http-routes「forwards dashboard presses…」；WP8 controls/widgets press；WB WsPressMessage/VehicleControls。P3：TBD-UIAPI-113a/b。
- **依据**：SB:2843-2857,2741-2743。

#### REQ-UIAPI-114 客户端 action:engine

- **行为**：请求两段式引擎开/关。
- **字段**：action='engine'；want='on'|'off' 可选（缺失/非法=切换）。
- **处理**：engineSwitch(want)：防重入（engineBusy）；OFF：按引擎键（若仍运行再按电门）；ON：电门→起动机（hold）→失败则点火键；依赖遥测确认；插件未连接时 waitFor 超时后放弃；无响应回包。
- **错误/边界**：并发 action 只执行一个；游戏暂停/无遥测时可能无效果；与 press 'engine' 区别：这是高层动作而非单键。
- **@pending**：状态回报（是否成功）是否应新增 WS 消息（app-server）。
- **验收**：WP7 controls「switches the engine off…」「starts the engine…」「toggles the engine…」「tolerates malformed…」；WP8 app-ui action helper；WB WsActionMessage/VehicleControls。P3：TBD-UIAPI-114a/b。
- **依据**：SB:2745-2793,2859-2864。

#### REQ-UIAPI-115 客户端 action:refuel

- **行为**：开始/停止加满油。
- **字段**：action='refuel'（无其它字段；want 忽略）。
- **处理**：若已有 refuelState→置 stop=true（下次循环停止）；否则启动 refuelFull()（会广播 refuel active:true、必要时熄火、循环按 activate+等待油量上升；240 s 上限/加满/6 s 与 3.5 s 无上升/速度>1 中止）。
- **错误/边界**：无插件/无遥测→可能空转后结束（仍广播结束帧）；重复消息=停止；不校验车辆状态。
- **验收**：WP7 controls「refuels to full…」「stops…」「gives up…」「stops after 4 minute limit」；WB WsActionMessage。P3：TBD-UIAPI-115a/b。
- **依据**：SB:2795-2830,2865-2866。

#### REQ-UIAPI-116 消息顺序、频率与投递保证

- **行为**：定义各消息的顺序/频率/丢失语义。
- **规则**：
  - hello 为该连接首帧；随后按服务端事件与定时器发送；
  - state 每 100 ms（定时器启动即固定节拍）；pos 最多接近插件帧率（约 60 Hz），去重；
  - route/settings/suggestion/arrived/notice/refuel/mapdata/say 为事件驱动、无固定频率；
  - 同一连接上服务端按单线程顺序 send（先入先出）；不保证跨连接时序；
  - 无重传/无 ack/无断线补发：客户端断线期间丢失的事件不补，重连以 hello+最新 state 重新同步；
  - 客户端必须容忍乱序字段更新（如 route 广播先于对应 state，反之亦然）并按最新状态渲染。
- **@pending**：是否需要关键事件（arrived/say）的可靠投递或 msgId（NFR/app-server）。
- **验收**：WP7 http-routes（hello+10Hz）；P3：TBD-UIAPI-116a（时序/丢包）；WB ClientProtocol。
- **依据**：SB:2289-2370,2832-2871。

#### REQ-UIAPI-117 非法/未知消息容忍

- **行为**：服务端与客户端对畸形输入的处理。
- **服务端**：WS 帧非 JSON/字段类型错→try/catch 忽略整帧；HTTP body 非 JSON→{}；未知查询参数/额外字段忽略。
- **客户端**（REQ-WEB-091）：未知 type 忽略；缺失字段走缺省；非法 JSON 由客户端自身保证（协议保证合法）。
- **@pending**：是否需要错误日志/指标（NFR-OBS）。
- **验收**：WP7 http-routes「tolerates malformed request bodies and WebSocket frames」；P3：TBD-UIAPI-117a。
- **依据**：SB:2437-2445,2844-2866。

#### REQ-UIAPI-118 插件断线降级

- **行为**：插件 WS 断开（游戏退出/崩溃）时，dashboard 连接保持，协议字段反映未连接状态。
- **规则**：pluginConnected=false；state.connected=false；placeHere→null；pos 停止（不再发）；refuel 会话结束帧；engine/refuel 动作等待超时后放弃；GET /api/connect.plugin=false；route 保留（进度/ETA 可能冻结为旧值或 null @pending）；服务端每 2000 ms 重连插件；重连成功后 connected=true，后续 state/pos 恢复。
- **@pending**：断线期间 route/nav 是否应清空/标记 stale（app-server/REQ-NAV）。
- **验收**：WP7 bootstrap-defaults/game-docs-default（无插件启动场景）、controls（无插件动作）；P3：TBD-UIAPI-118a（connected=false state/connect 字段）、118b（重连恢复）。
- **依据**：SB:619-646,2297-2353.

#### REQ-UIAPI-119 语音输出选择与 say 边界

- **行为**：settings.voice.output 决定语音通道；仅 device 产生 WS say。
- **规则**：off→不朗读；pc→pcTts.speak（本机）；device→broadcast say（所有 dashboard 朗读）；say() 空 text 不处理；urgent 透传；rate/volume 取 settings.voice.rate/volume；voice.test 临时强制 pc 且不广播/不持久化。
- **错误/边界**：pcTts 失败不报错；device 无客户端时消息无人接收；voice.output 非法值→既非 pc 也非 off→按 device 分支（else）@pending 是否默认 pc。
- **@pending**：非法 output 的兜底（app-server/REQ-PLAT）。
- **验收**：WP7 driving 语音用例、http-routes voices/test；WP8 app-comms voice；WB WsSayMessage/SpeechOutputController。P3：TBD-UIAPI-119a/b。
- **依据**：SB:2045-2057,2582-2591。

#### REQ-UIAPI-120 state.posBearing 与 pos.b（ADR-006 定稿）

- **行为**：服务端在 pos 与 state 中提供修正后的真北 bearing（ADR-006；实现由 P4 Go server 完成，客户端静态资产同批修复）。
- **字段**：
  - pos：b 必填，真北 bearing 度 [0,360)，保留 2 位小数（四舍五入）；h 保留旧语义（游戏 heading 0..1，兼容旧客户端，新客户端不用）。
  - state：posBearing 可选；**无位置/bearing 未知时字段省略，不输出 null**；语义与同一时刻 pos.b 相同（允许最多 1 个 state 周期滞后）；出现时度 [0,360)、2 位小数。
- **不变式**：对同一遥测，|wrap(pos.b − state.posBearing)| ≤ 0.5 度；数值非有限（NaN/Infinity）不发；heading-up 下箭头与道路对齐（REQ-BUG-2-04）。
- **@pending**：无（ADR-006 已定稿；字段名/缺失表示/与 h 关系不再二选一）。后续：P4 实现后由 web.ts/P5 按本契约断言。
- **验收**：P1 无（修复前）；P3：TBD-UIAPI-120a（pos.b 必填/精度/范围）、120b（state.posBearing 一致性/省略且非 null）、120c（无位置时不发/省略/非有限值不广播）；P5：BUG-2 357 样本残差 + 同帧一致性 + 客户端箭头对齐。
- **依据**：ADR-006；BUG REQ-BUG-2-03/04/06；SB:2354-2370,2297-2353。

### 4.3 持久化（REQ-UIAPI-121..125）

#### REQ-UIAPI-121 settings.json

- **行为**：服务端把当前 settings 完整对象写入 HOME/data/settings.json。
- **schema**：JSON object，字段=AppSettings（§2.2）；可为部分对象（启动时与默认值 mergeDeep）。
- **写入时机**：PUT /api/settings 成功合并后同步写（writeJson 直接 fs 写，格式化 JSON）。
- **读取时机**：server 启动：readJson('settings.json', {})，顶层浅合并到默认值后再 mergeDeep（SB:151-178）。
- **错误/边界**：文件缺失/损坏→使用默认值（readJson catch）；写失败→PUT 500；不校验字段；无版本号；外部手工编辑在重启后生效。
- **@pending**：写入原子性（无 tmp+rename）、schema 版本、并发写（§5.4）。
- **验收**：WP7 http-routes（merge 行为，进程内）、bootstrap-defaults（默认路径）；P3：TBD-UIAPI-121a（启动读/写往返）、121b（损坏回退）。
- **依据**：SB:151-178,2564-2571。

#### REQ-UIAPI-122 favourites.json

- **行为**：收藏数组完整持久化。
- **schema**：{"list": Favourite[]}（§2.3）。
- **写入时机**：POST/DELETE /api/favourites 成功后同步写。
- **读取时机**：启动 readJson('favourites.json',{list:[]})；文件缺失/损坏→空列表。
- **错误/边界**：写失败→对应请求 500；无去重/排序字段；无版本。
- **@pending**：原子性/并发（§5.4）。
- **验收**：WP7 http-routes（POST 后返回列表；GET 一致性；未验证重启读回）；P3：TBD-UIAPI-122a（写后重启读回）。
- **依据**：SB:180-192,2592-2612。

#### REQ-UIAPI-123 job-windows.json

- **行为**：“最早到达”窗口开始持久化（按 jobKey）。
- **schema**：{"map": {jobKey: gameMinute}}（§2.3）。
- **写入时机**：PUT /api/job/earliest 成功后同步写。
- **读取时机**：启动 readJson('job-windows.json',{map:{}}).map；无清理策略（历史 job 记录永久累积）@pending。
- **错误/边界**：写失败→500；jobKey 依赖 deliveryTime，job 变化后旧键保留；无上限/过期。
- **@pending**：旧记录清理/容量上限（REQ-LAUNCH/app-server）。
- **验收**：WP7 job-delivery（earliest/timing 用例；进程内）；P3：TBD-UIAPI-123a（写后重启读回）、123b（无 job 409）。
- **依据**：SB:1321-1326,2615-2625。

#### REQ-UIAPI-124 持久化读写语义（合并/回退/原子性）

- **行为**：所有持久化文件的通用读写与容错规则。
- **规则**：readJson：parse 失败/读失败→fallback（不抛错）；writeJson：JSON.stringify 写文件（同步，无临时文件/rename/fsync）；settings 启动=默认值 + 文件顶层浅合并 + mergeDeep；其它文件整体对象；无 schema 版本、无备份、无迁移。
- **风险**：写中断/磁盘满可能留下截断 JSON（下次启动回退默认，数据丢失）；多实例（launcher 重启未退旧进程）并发写无锁；@pending app-server/NFR 决定是否引入原子写/版本/锁。
- **验收**：P1 无直接测试（WP7 未覆盖损坏文件/重启）；P3：TBD-UIAPI-124a（损坏文件回退）、124b（原子写/并发）。
- **依据**：SB:151-163。

#### REQ-UIAPI-125 DATA_DIR、文件布局与多实例

- **行为**：用户数据目录与文件路径约定。
- **规则**：HOME=userDataDir()（CODRIVER_HOME > 平台默认；GLOSSARY §8.2）；DATA_DIR=HOME/data（启动 mkdir -p）；文件为 settings.json/favourites.json/job-windows.json；map/、voice/、logs/ 属其它域；server 不做多实例检测/端口锁（端口占用由 OS 拒绝）。
- **错误/边界**：HOME 不可写→启动时 mkdir 抛错（服务器失败）；多实例共享 DATA_DIR 可能互相覆盖。
- **@pending**：单实例锁/端口冲突上报（REQ-LAUNCH/NFR）。
- **验收**：WP7 bootstrap-defaults（HOME/env 覆盖）、game-docs-default；P3：TBD-UIAPI-125a（HOME 覆盖/目录创建）。
- **依据**：SB:54-76,151-192。

### 4.4 横切与边界（REQ-UIAPI-131..141）

#### REQ-UIAPI-131 安全边界（LAN/无鉴权/路径/QR/输入）

- **行为**：本机/家庭局域网信任模型下的安全规则。
- **规则**：监听 0.0.0.0 且无鉴权（任何同网段可读写 settings/路线/收藏/控制车辆）；静态路径仅拦字面两个点号（百分号编码的 . 不解析，Node URL pathname 不解码）；/maplibre 仅 basename；QR 目标强校验 IPv4；请求体无大小限制；无 CSRF 防护（同源但无凭据，跨站可直接 POST——LAN 风险）。安全加固列入 NFR 决策。
- **@pending**：是否加配对码/仅回环写操作/请求体上限（NFR 安全；REQ-NFR）。
- **验收**：WP7 http-routes「rejects path traversal」「rejects injected targets」；P3：TBD-UIAPI-131a/b。
- **依据**：SB:2491-2745,2721-2739,2895。

#### REQ-UIAPI-132 序列化与 JSON 兼容

- **行为**：JSON 编码规则与前后兼容。
- **规则**：bigint 防御性转 hex 字符串（广播/HTTP json replacer）；HTTP JSON 无 charset 参数；字段 null/省略语义；未知字段客户端忽略；WS 文本帧；大 payload（route line/steps/tiles 无关）无分块/压缩。
- **@pending**：大 route payload 的压缩/分块（NFR-PERF）；是否需要协议版本号。
- **验收**：WP7 http-routes（malformed）；P3：TBD-UIAPI-132a（bigint/null/省略）、132b（大 payload 行为）。
- **依据**：SB:2290-2296,2429-2436。

#### REQ-UIAPI-133 单位/坐标/时间约定

- **行为**：跨字段单位约定（与 GLOSSARY/NAV 对齐）。
- **规则**：见 §0.3；关键区分：route.distance/duration、nav.remaining/eta、suggestion.distance/duration、jobProgress 为 game 单位（×20）；nav.toNext、route.steps[].distance、offRoute 判定为 physical；时间为游戏分钟（now/due/eta/plan/restPlan.timing）、ETA 秒与时长混用需按字段注释；坐标均为 [lng,lat] WGS84。
- **@pending**：route.steps[].distance 单位（NAV §2.4 写“米”，SB 未乘 20，客户端仅阈值判断）；route.steps[].duration 单位——需 app-server/REQ-NAV 确认后回填 WB。
- **验收**：WP7 多测试间接；P3：TBD-UIAPI-133a（schema 单位断言）；P5 数值对照。
- **依据**：GLOSSARY §2.4；NAV §2.7；SB:69,1190-1211,1272-1318。

#### REQ-UIAPI-134 DLC 探测与 mapdata 重建

- **行为**：已拥有地图 DLC 的探测与对外可见效果。
- **规则**：启动读 game.log 解析挂载的 dlc_*.scs；每 30 s 检查 mtime；集合变化→applyOwnedDlcs（守卫/usableNodes/stops/tileIndex 重建、清缓存、换 TILE_ETAG、广播 mapdata、触发 replan）；/api/mapdlc 暴露 owned/detected/mode；设置 mapDlc 改变同样触发；解析失败→owned=null（显示全部）。
- **@pending**：解析规则/失败语义（REQ-MAP/REQ-LAUNCH）；mapdata 与 TILE_ETAG 更新的原子可见性。
- **验收**：WP7 dlc-timers 4 用例；P3：TBD-UIAPI-134a/b。
- **依据**：SB:218-275,580-608,2572-2577。

#### REQ-UIAPI-135 状态定时器与频率

- **行为**：影响协议消息的定时器与频率契约。
- **规则**：state 100 ms；pos 事件驱动（约 60 Hz，去重）；checkNeeds 5000 ms；off-route 判定 4000 ms + 15000 ms 冷却；arrived 确认 8000 ms；suggestion dismiss 900000 ms；DLC 轮询 30000 ms；插件重连 2000 ms；refuel 上限 240000 ms。定时器在 server 进程内；进程退出时停止。**ADR-013**：SIGTERM/SIGINT 优雅退出（停止定时器/监听/连接，≤5s 退出 0）。
- **@pending**：定时器漂移/并发与关闭语义（app-server）。
- **验收**：WP7 http-routes（10Hz）、driving（off-route/arrival 时序）；P3：TBD-UIAPI-135a/b。
- **依据**：SB:643,718-719,2214-2286,2352,2564-2571。

#### REQ-UIAPI-136 建议生命周期与 dismiss/quiet/auto

- **行为**：自动建议的可见生命周期。
- **规则**：settings.suggestions=off→不检查；auto→自动接受（加入 waypoint 并 replan）；ask→广播 suggestion 等客户端接受/忽略；dismiss 后该 kind 15 min 内不再建议；经过站点后该 kind quiet 30 min；同一时刻只一个 suggestion。
- **@pending**：auto/ask 的广播差异与语音边界（REQ-SUG）。
- **验收**：WP7 suggestions 6 用例、job-delivery（rest 建议）；P3：TBD-UIAPI-136a/b。
- **依据**：SB:1694-1740,1842-1858,2688-2694。

#### REQ-UIAPI-137 到达/过站事件触发边界

- **行为**：arrived 消息与路线自动变更的触发条件（算法边界属 REQ-NAV，此处为协议可见语义）。
- **规则**：中间站（离该段终点 80 physical m，路线站数>1，非 routing_busy）→arrived(stop=true) + 移除该 waypoint + replan；最终站（剩余<40 physical m 且速度<1 持续 8 s）→arrived(name) + 清路线/停止 job 引导；语音 stops 开关控制是否 say。
- **@pending**：80/40/8 s 阈值是否保持（REQ-NAV）。
- **验收**：WP7 driving、routing；P3：TBD-UIAPI-137a/b。
- **依据**：SB:2214-2262。

#### REQ-UIAPI-138 语音文本来源边界

- **行为**：say 的文本由 REQ-NAV 语音短语生成；本域只约束传输/通道。
- **规则**：文本来源：转向/车道/高速提前播报、重算、到达/过站、建议、休息；speech 内容格式属 REQ-NAV；本域保证 say 字段（text/urgent/rate/volume）与通道选择（REQ-UIAPI-119）。
- **@pending**：是否支持 SSML/语言选择（REQ-PLAT/NAV）。
- **验收**：WP7 driving（文本断言）、suggestions；P3：TBD-UIAPI-138a（通道/字段，不重复断言文本）。
- **依据**：SB:2042-2057,2146-2213。

#### REQ-UIAPI-139 路由/交付/休息数据产生边界

- **行为**：route/timing/plan/restPlan/nav 字段值由 REQ-NAV 算法产生；本域保证 JSON 形状/单位/更新时机。
- **规则**：routeForClient 字段映射（stopEnd→stops.lngLat、n/final、distance/duration ×20）；timing 字段公式（§2.4）；plan/restPlan 来自 REQ-NAV；本域不定义算法正确性验收（属 REQ-NAV）。
- **@pending**：契约与 REQ-NAV §2.7/2.8 的最终交叉评审。
- **验收**：WP7 routing/job-delivery/driving；WP8 客户端消费；P3：TBD-UIAPI-139a（字段映射 golden）。
- **依据**：SB:1060-1479,1860-2042；NAV §2.7/2.8。

#### REQ-UIAPI-140 瓦片缓存与 ETag 语义

- **行为**：瓦片 HTTP 缓存语义。
- **规则**：TILE_ETAG 进程启动生成、map 重建更新；If-None-Match 等值→304；缓存 Map 上限 4000（超限清空后再存）；不持久化；同 ETag 下同 z/x/y 内容稳定（同一进程内）；瓦片生成按 z 分层（<4 roadsFar；<5 +pois；<8 roadsSimple；<10 +areas；≥10 全）。
- **@pending**：瓦片内容层/字段属 REQ-MAP。
- **验收**：WP7 http-routes（304/204）、synthetic-map（缓存溢出）；P3：TBD-UIAPI-140a/b。
- **依据**：SB:514-561,2496-2511,599。

#### REQ-UIAPI-141 名称/输入截断与长度限制

- **行为**：服务端对请求输入的截断/默认值。
- **规则**：favourite.name 默认 'Favourite'，截断 60（不 trim）；route 点 name 默认 'Destination'，截断 80；hold clamp 0..6000；QR 目标校验；stop id 字符集；其它输入不校验（kind/lngLat/settings 类型）。
- **@pending**：是否统一 trim/校验/400（app-server）。
- **验收**：WP7 http-routes（favourite clamp、hold clamp）、controls；P3：TBD-UIAPI-141a/b。
- **依据**：SB:2594-2606,2643-2662,2843-2857。

## 5. 错误码、边界与并发汇总

### 5.1 HTTP 状态码语义

| 状态 | 出现场景 | 响应体 |
|---|---|---|
| 200 | 所有成功 JSON API；route 无数据时 GET /api/route 也 200+null | JSON |
| 204 | 瓦片不存在（z/x/y 无数据） | 空 |
| 304 | 瓦片 If-None-Match 命中 ETag | 空 + ETag |
| 400 | POST /api/route 无道路节点（"No road near that point"）；QR 目标不合法（空体） | JSON / 空 |
| 403 | 静态路径含两个连续点号（空体） | 空 |
| 404 | 静态文件缺失（'not found' 文本）；POST /api/route/job 无 job（"No active job"）；POST /api/suggest 找不到站点（"Nothing found nearby"） | 文本 / JSON |
| 409 | PUT /api/job/earliest 无 job（"No active job"）；route 重算失败（"No position from the game yet"/"No route found"/"Route calculation failed"） | JSON |
| 500 | 未捕获异常（写文件失败等）（"server error"） | JSON |
| 其它 | 未匹配方法/路径→静态处理→通常 404；无 405 | 文本 |

### 5.2 并发与竞态（已知问题与需求）

| # | 场景 | 现状 | 需求（待 app-server 决策） | 关联 |
|---|---|---|---|---|
| 1 | 两个客户端同时 POST /api/route | 第二个在 routing_busy 时立即返回 200 + 旧/空 route；后台合并补算 | **ADR-007 定稿**：串行排队，每个请求返回与其状态一致的结果，禁止 200+旧/空 route；P5 按修复后验收（有意差异） | REQ-UIAPI-028 |
| 2 | POST /api/route 与自动 replan（off-route/到达/建议接受）并发 | 同上，HTTP 响应与最终广播可能不一致 | 定义请求-结果关联语义 | REQ-UIAPI-028/116 |
| 3 | 两个客户端同时 PUT /api/settings | 顺序执行、后写覆盖；广播顺序=处理顺序 | 可接受（last-write-wins），需文档化 + 无丢失中间值要求 | REQ-UIAPI-006/107 |
| 4 | 多客户端同时 action:refuel | 单例，第二次=停止 | 保持；文档化 | REQ-UIAPI-115 |
| 5 | 多客户端设置收藏/删除 | 同步写文件，无锁；单进程事件循环串行 | 可接受 | REQ-UIAPI-011/012 |
| 6 | 多 server 实例共享 DATA_DIR | 无锁，互相覆盖 | 引入单实例/端口锁（REQ-LAUNCH/NFR） | REQ-UIAPI-125 |

### 5.3 输入/边界汇总

- 未校验输入：settings 字段类型/范围；favourites.lngLat；route kind；suggest kind 未知→fuel；job earliest 非数字→清除；hold 非数字→0。
- 截断：name 60/80；hold 6000；QR 目标字符集；stop id 字符集。
- 断线：插件断线（connected=false）、dashboard 断线（无补发）、语音/建议丢失不重发。
- 无鉴权/无 HTTPS/无 CORS（局域网信任模型，NFR 安全）。

## 6. 与客户端接口（web.ts）对齐

### 6.1 21 项 HTTP ↔ WB.DashboardHttpClient（客户端实际 19 + getMeta/suggestStop 补齐 2）

| # | 服务端端点 | WB 方法（P2-W2b） | 对齐状态 | 备注 |
|---|---|---|---|---|
| 1 | GET /api/cities | getCities | ✅ | CityLabel 字段对齐（rank/capital） |
| 2 | GET /api/favourites | getFavourites | ✅ | createdAt 未消费 |
| 3 | POST /api/favourites | createFavourite | ✅ | @pending 非法 lngLat 语义 |
| 4 | DELETE /api/favourites/:id | deleteFavourite | ✅ | 响应=数组 |
| 5 | GET /api/search | search | ✅ | SearchResult 字段对齐 |
| 6 | POST /api/route | requestRoute | ✅ | mode/kind/pending |
| 7 | POST /api/route/job | requestJobRoute | ✅ | — |
| 8 | DELETE /api/route | clearRoute | ✅ | ?all 未建模（客户端不传） |
| 9 | DELETE /api/route/stop/:id | removeRouteStop | ✅ | — |
| 10 | POST /api/suggestion/accept | acceptSuggestion | ✅ | — |
| 11 | POST /api/suggestion/dismiss | dismissSuggestion | ✅ | — |
| 12 | GET /api/mapdlc | getMapDlcInfo | ✅ | @pending owned/mode 字段 |
| 13 | GET /api/voices | getVoices | ✅ | 字符串数组 |
| 14 | POST /api/voice/test | testVoice | ✅ | — |
| 15 | PUT /api/settings | putSettings | ✅ | @pending settings schema |
| 16 | PUT /api/job/earliest | putJobEarliest | ✅ | — |
| 17 | GET /sprites.json | getSprites | ✅ | — |
| 18 | GET /api/settings（demo） | getSettingsForDemo | ✅（demo 专用） | 真实模式无此调用 |
| 19 | GET /api/connect | getConnectInfo | ✅ | 已定稿（REQ-UIAPI-002） |
| 20 | GET /api/meta | getMeta | ✅ | P2-W2j 补齐；P5/第三方可用 |
| 21 | POST /api/suggest | suggestStop | ✅ | P2-W2j 补齐；WP8 stop 按钮实际调用 |

> WB 中 @pending 与 §7 的最终契约核对后，另开任务更新 web.ts（lead 已确认流程）。

### 6.2 11 类 payload + 未知忽略（12 契约）↔ WB.ClientProtocol / WsServerMessage

| WS 消息 | WB 类型 | 对齐状态 | 备注 |
|---|---|---|---|
| hello | WsHelloMessage | ✅ | route/suggestion nullable |
| state | WsStateMessage/DashboardState | ✅ | 字段表 §2.4 为 wire 权威；posBearing 按 ADR-006 省略；game/paused/truck 语义见 §2.4/§7.1 |
| pos | WsPosMessage/PositionMessage | ✅ | b 必填/2 位小数（ADR-006）；h 旧语义保留 |
| route | WsRouteMessage | ✅ | RouteStep.distance=physical metre；route.distance=display distance（ADR-017） |
| suggestion | WsSuggestionMessage | ✅ | detour=game second/display time（REQ-SUG 定稿） |
| settings | WsSettingsMessage | ✅ | — |
| arrived | WsArrivedMessage | ✅ | stop 可省略 |
| notice | WsNoticeMessage | ✅ | 来源/级别 @pending |
| mapdata | WsMapDataMessage | ✅ | 无 payload |
| say | WsSayMessage | ✅ | lang/voice 无字段（客户端固定 en-US） |
| refuel | WsRefuelMessage | ✅ | pct 可省略 |
| 客户端 press | WsPressMessage | ✅ | — |
| 客户端 action engine | WsActionMessage | ✅ | — |
| 客户端 action refuel | WsActionMessage | ✅ | — |

### 6.3 WB @pending（21 项，INTERFACE-MAP-WEB §4）核对状态（P2 修订）

| WB @pending 项 | 本文件对应 REQ | 结论 |
|---|---|---|
| AppSettings / DEFAULT_SETTINGS | REQ-UIAPI-005/006 + §2.2 | 字段/默认值已逐项固化；仍待 app-server 确认类型校验 |
| DashboardState / WsStateMessage | REQ-UIAPI-103 + §2.4 | **wire 定稿**：字段存在性/可空见 §2.4；TEL 记录来源、PLUG 原始 JSON；争议项见 §7.1 |
| TelemetryChannels / TelemetryChannelKey | REQ-UIAPI-103 + REQ-TEL | 边界保留（REQ-TEL） |
| TruckLimits / GameInfo | REQ-UIAPI-103 | 边界保留（REQ-TEL） |
| JobInfo | REQ-UIAPI-103 + §2.4 job 表 | 已固化；插件来源字段待 REQ-TEL |
| DeliveryTiming | REQ-UIAPI-103 + §2.4 timing 表 | 已固化；公式待 REQ-NAV 交叉评审 |
| TripPlan / JobProgress | REQ-UIAPI-103 + §2.4 | 已固化；单位/公式待 REQ-NAV |
| RestPlan | REQ-UIAPI-103 + §2.4 | 已固化；type 枚举确认 |
| PlaceInfo | REQ-UIAPI-103 + §2.4 | 已固化；半径/条件待 REQ-NAV/MAP |
| DamageInfo | REQ-UIAPI-103 + §2.4 | 已固化 |
| NavState / RouteStep / RouteViewModel | REQ-UIAPI-103/105 + §2.4/2.5 | 已固化；RouteStep.distance=physical metre、duration=physical second（ADR-017，TBD-UIAPI-105b 验证） |
| Suggestion / SuggestionStop / FacilityIcon | REQ-UIAPI-106/022 + §2.6 | 已固化；detour=game second/display time（REQ-SUG 定稿）；facilities 枚举待 REQ-MAP |
| SearchResult / MapDlcInfo / ConnectInfo | REQ-UIAPI-004/007/013/002 | 已固化 |
| DashboardHttpClient（21 项） | §6.1 | 已对齐（含 getMeta/suggestStop；P2-W2j） |
| WsSayMessage | REQ-UIAPI-111 | 已固化（lang/voice 无字段） |
| WsPressMessage / WsActionMessage | REQ-UIAPI-113/114/115 | 已固化 |
| WsHelloMessage | REQ-UIAPI-102 | 已固化 |
| MapStyleSpec / MapSourceSpec / MapLayerSpec | REQ-UIAPI-023/024 + REQ-MAP | 边界保留（REQ-MAP） |
| REQ-BUG-2 bearing 字段 | REQ-UIAPI-120 | **ADR-006 定稿**：b 必填、posBearing 省略（非 null）、h 保留 |

## 7. 未决问题与跨域待确认

### 7.1 待插件域（REQ-PLUG/REQ-TEL）回复的争议项（不阻塞 P3 的其余接口）

| # | 项 | 本文件当前 wire 约定 | 需确认方 | 影响/备注 |
|---|---|---|---|---|
| 1 | state.game 首帧前存在性 | 可省略（仅插件首帧到达前）；首帧后恒有 string。PLUG §2.3 称 game 恒存在（init 前 ""）；TEL §2.7 称首帧前省略 | REQ-PLUG/REQ-TEL | 若要“恒有”，server 需在首帧前合成默认值（行为变更）；否则保持省略 |
| 2 | state.paused 首帧前存在性 | 可省略（仅插件首帧到达前）；首帧后恒有 boolean。PLUG §2.3 称 paused 恒存在 | REQ-PLUG/REQ-TEL | 同上；服务端当前 JSON.stringify 省略 undefined |
| 3 | events 元素 attr 字段集合 | UIAPI 只承诺 object[]/最近 5 条/旧→新透传；元素 schema 唯一权威=REQ-PLUG §2.3 + REQ-PLUG-026（id/time/attr；attr 开放 JSON，观测字段见 PLUG） | **已关闭** | 无需回复；客户端只读 id/attr，不假设闭集/不裁剪 |
| 4 | truck 配置键集合 | 原样透传 cfg.truck（无则 {}）；客户端消费 rpm.limit/fuel.capacity | REQ-PLUG/REQ-TEL | TEL §2.3 已列 server 消费键；完整键集合（gears/品牌等）供 WEB/WB 类型标注 |
| 5 | events 数组长度/顺序保证 | 最近 5 条、旧→新（服务端 slice(-5)） | REQ-PLUG/TEL | 插件端不截断；由服务端保证截断；确认插件的 events 上限/顺序 |

### 7.2 已定稿（本轮关闭）

| 原问题 | 决策 | 状态 | 落点 |
|---|---|---|---|
| REQ-BUG-2 字段/缺失表示 | ADR-006：pos.b 必填（2 位小数）、state.posBearing 无位置省略（不用 null）、h 保留 | **已关闭** | §2.4/§2.7/REQ-104/120/§6 |
| 路线并发语义（200 旧 route） | ADR-007：串行排队，禁止 200+旧/空 route（有意差异） | **已关闭** | §2.1/REQ-028/§5.2 |
| RouteStep.distance/duration 单位 | ADR-017：distance=physical metre、duration=physical second（route 模型原值，不乘 MAP_SCALE）；TBD-UIAPI-105b 用 P1/P5 黄金样例验证 | **已关闭**（验证项保留） | §2.5/§6.3 |
| suggestion.detour 单位 | REQ-SUG 定稿：game second/display time，阈值 90 | **已关闭** | §2.6/REQ-022/106 |
| HTTP 客户端计数 19 | 统一为 21（19 客户端实际 + getMeta/suggestStop 补齐） | **已关闭** | header/§6.1/§6.3 |
| WS 计数 12 类 | 统一为 11 类有 payload + 未知 type 忽略（12 条契约） | **已关闭** | §0.1/§2.7/§6.2 |
| 错误体例外（setup/{ok}） | launcher setup 不属本域；错误体/状态码由 REQ-LAUNCH/ADR-003 定义 | **已关闭**（跨域引用） | §0.3/§2.1/REQ-027 |
| ready 行/优雅退出 | ADR-013：HH:MM:SS ready: open <urls>；SIGTERM/SIGINT→≤5s 退出 0；P5 用 /api/meta | **已关闭**（REQ-LAUNCH 同步） | REQ-030/§0.4 |
| 单实例/端口占用 | ADR-013：launcher lock+端口绑定+形状校验；server 端口占用退出 1 | **已关闭**（LAUNCH/NFR 主责） | REQ-030/§0.4 |
| 退出码/Go error 映射 | ADR-008 Q-LIBS-02（库错误→Go error→CLI 码）+ ADR-013 生命周期表；本域只引用 | **已关闭** | §0.3/§0.4/§8 |
| events 元素 schema 权威（P1-020） | 权威=REQ-PLUG §2.3/REQ-PLUG-026；UIAPI 仅引用 | **已关闭** | §2.4 events 行/§7.1 |

### 7.3 仍开放的其它未决项（非本域单方可决；不阻塞 P3 主路径）

| # | 问题 | 现状/建议 | 负责方 |
|---|---|---|---|
| 1 | settings 类型/范围/未知键/body 上限 | 当前全部接受并持久化；建议 P2 定校验策略或登记为 NFR | app-server/NFR |
| 2 | 持久化原子性/版本/多实例 | 无 tmp+rename/版本；多实例无锁；建议 NFR/LAUNCH 决策 | app-server/NFR |
| 3 | notice 消息来源/级别 | 当前仅“跳过不可达停靠点”；是否扩为错误/通知分类 | app-server/NAV |
| 4 | say 是否需 lang/voice/SSML | 当前无 lang/voice 字段（客户端固定 en-US） | REQ-PLAT/WEB |
| 5 | /api/voices 列表格式稳定性 | Piper:/系统语音混合字符串；是否算稳定契约 | REQ-PLAT |
| 6 | /api/voice/test 失败反馈 | 当前恒 200（平台错误被吞） | REQ-PLAT/app-server |
| 7 | refuel 并发/多客户端所有权 | 单例，后到=停止；是否需 per-client 所有权 | NFR/SUG |
| 8 | engine action 结果回报 | 当前无 ack；是否新增状态消息 | REQ-WEB/NFR |
| 9 | HTTP 缓存头缺失 | GET /api/settings 等可能被浏览器启发式缓存；是否显式 no-store | NFR |
| 10 | /health 端点 | ADR-013 不新增（就绪=/api/meta）；如未来需要另立 ADR | lead/P4 |
| 11 | CORS/鉴权/HTTPS | 当前无；是否 P6 引入配对码/回环限定 | NFR/lead |

## 8. 关联需求

| 关联域 | 关系 |
|---|---|
| REQ-WEB | 本域的唯一客户端；§2.3/2.4/2.6 的消费视图与 WB 接口一一对应 |
| REQ-TEL | state 字段来源/生成规则、ch/truck/game/events 透传与插件帧率（wire 权威=本文件 §2.4） |
| REQ-NAV | route/nav/timing/plan/restPlan/say 文本的算法与单位（本域只定 JSON 形状） |
| REQ-SUG | suggestion reason/detail 文案、detour 选择、dismiss/quiet 语义 |
| REQ-MAP | 瓦片 source-layer/属性、sprites 文件、城市/POI 数据、DLC guard |
| REQ-PLUG | 插件协议（25555）、channel/event/input mix、hold 语义、events 元素 schema 权威 |
| REQ-PLAT | PC TTS 引擎/voices、路径（HOME/DATA_DIR）、平台默认 |
| REQ-LAUNCH | setup 端点、端口交接、二次启动、单实例锁 |
| ADR-006/REQ-BUG-2 | pos.b/state.posBearing 契约（REQ-UIAPI-104/120，已定稿） |
| REQ-NFR | 安全（无鉴权/局域网）、性能（10Hz/60Hz、瓦片、大 payload）、可观测性 |

## 9. 评审检查清单（P2 修订后）

- [x] ADR-007：并发 route 串行排队、禁止 200+旧/空 route（REQ-UIAPI-028/§5.2）；
- [x] ADR-006：pos.b 必填、state.posBearing 无位置省略（非 null）、h 保留（§2.4/§2.7/REQ-104/120）；
- [x] ADR-017：单位链与广播字段单位统一（physical metre / display distance-time / game minute；REQ-103/104/105/106/§2.4/2.5/2.6）；
- [x] 计数口径：HTTP 21 项（19+2）、WS 11 类+未知忽略（12 契约）（header/§2.7/§6.1/6.2/6.3）；
- [x] detour 单位按 REQ-SUG 定稿（game second/display time）；RouteStep.distance/duration 按 ADR-017 定稿并留 TBD-UIAPI-105b 验证；
- [x] 错误体例外（launcher setup 不属本域）与退出码映射引用 ADR-008/013；
- [x] ready/优雅退出/单实例测试注入按 ADR-013（REQ-030/§0.4）；
- [x] P1-020 events 元素 schema 权威=REQ-PLUG §2.3/REQ-PLUG-026，attr 开放 JSON；UIAPI 不再另定/裁剪（§2.4/§7.1）；
- [ ] §7.1 待插件域回复：game/paused 首帧存在性、truck 配置键（PLUG/TEL 回复后回填）；
- [ ] REQ-LAUNCH/REQ-PLAT 同步环境变量总表与 Go 启动契约（跨域，P2 修复轮）；
- [ ] 持久化 schema/回退/原子性决策（§7.3，非阻塞）；
- [ ] TRACEABILITY-UIAPI 的缺口（notice/持久化重启/并发修复后断言）补测或豁免。
