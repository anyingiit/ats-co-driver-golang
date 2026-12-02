# REQ-TEL — 遥测数据面（插件 → server ingest / 派生 / 状态快照 / 输入回传）需求（P2 草案）

| 项目 | 值 |
|---|---|
| 状态 | **草案（P2 提前调研，2026-12-03，plugin agent）**；**task-85 评审修订**：ADR-006（pos.b/posBearing）、P0-008（state 字段权威=REQ-UIAPI）、P1-017/018/019/020/021 已回写；仍含待 app-server 确认标注（app-server 仍在 P1 第 3 轮收尾） |
| 依据 | 只读源码 `src/packages/apps/codriver/server.ts`（2901 行）+ P1-WP7 测试（`tests/server/*.test.ts`，16 文件/60 用例）+ WP7 报告（`reports/wp-7-app-server.md`）+ `REQ-PLUG`（插件侧 43 channel/状态 JSON 契约）+ `REQ-UIAPI`（对外 WS/HTTP 线格式）+ `REQ-BUG`（REQ-BUG-2 bearing）+ `GLOSSARY.md`（单位/坐标）+ P1-WP9 插件 harness |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go 实现者（server telemetry 层）、P5 回归（真实游戏遥测回放） |
| 约束 | P3/P4 只能依据 `04-requirements/` + `05-interfaces/` + 测试；本文件描述 server 侧**外部可观察行为 + 输入契约**；插件原始 channel/JSON 定义在 REQ-PLUG（不重复）；对外 WS/HTTP 消息 schema 在 REQ-UIAPI（此处定义其数据来源/生成规则） |
| 关联 | `REQ-PLUG.md`（数据源契约）、`REQ-UIAPI.md`（对外消息/HTTP 线格式）、`REQ-NAV.md`（导航消费与算法）、`REQ-BUG.md`（REQ-BUG-2 bearing 修复）、`GLOSSARY.md`（单位/坐标）、`TRACEABILITY-TEL.md`（REQ↔测试↔接口↔P3 映射） |

**路径与术语缩写**（本文件其余部分使用）：

| 缩写 | 真实路径 / 含义 |
|---|---|
| SRV | `src/packages/apps/codriver/server.ts`（P1-WP7 被测文件） |
| WP7 | `src/packages/apps/codriver/tests/server/`（P1-WP7 测试 + harness.ts） |
| PLUG | `REQ-PLUG.md`（插件域需求：43 channel、4 event、state JSON、WS 推流、press/hold） |
| UIAPI | `REQ-UIAPI.md`（dashboard HTTP/WS 线格式与 REQ-UIAPI-xxx） |
| NAV | `REQ-NAV.md`（路线/进度/ETA/语音/偏航算法） |
| BUG | `REQ-BUG.md`（REQ-BUG-2：真北方位修正） |
| GLOSS | `GLOSSARY.md`（game metre / physical metre / game minute / heading / bearing / lngLat 等） |
| WP7R | `reports/wp-7-app-server.md`（覆盖率与缺陷/风险） |
| WP9 | `reports/wp-9-plugin.md`（插件侧覆盖率证据） |
| TBD-TEL-xxx | 本文引入的 P3 计划测试 ID；P3 固化后回填 `TRACEABILITY-TEL.md` |
| @pending-app-server | 标注“待 app-server 确认”的字段/行为（WP7 仍在收尾，可能微调） |

---

## 0. 范围

### 0.1 覆盖范围（本域）

1. **插件→server ingest 端到端**：server 作为 WS 客户端连接 `ws://127.0.0.1:25555/ws`；接收 ~60 Hz 全量遥测 JSON 帧；**整体替换**内部 tel 状态；不重新校验 channel 名称/类型（信任插件契约）。
2. **43 channel 的 server 侧消费矩阵**：哪些 channel 被 server 直接消费、单位换算、缺省值、类型守卫；哪些仅透传给 dashboard（`state.ch` 原样）；与 REQ-PLUG §1.3 的映射（PLUG 定义语义，TEL 定义消费）。
3. **configuration 消费**：`cfg.truck` / `cfg.job` / `cfg.car_job` 的读取优先级、字段缺省/回退（jobInfo）；其余 configuration id 仅透传或不使用。
4. **派生计算契约**：fuelPct、damageInfo、jobInfo、jobKey/onJobChange、deliveryTiming（含 ETA 来源优先级/窗口猜测/时区/shift）、clockTz/tzAt、jobProgress、tripProgress、truckState/truckLngLat、placeHere 输入条件。
5. **帧率/时序语义**：每帧（~60 Hz）做什么（onTelemetry + sendPosition）；10 Hz state 广播；pos 去重；5 s 周期任务（checkNeeds/calibrateEta）；2 s 重连；事件驱动消息；到达/偏航/语音的确认时长与阈值（作为上游输入输入给 NAV/SUG）。
6. **断线/暂停/畸形帧容错**：插件未连接/断线/暂停/帧缺失/JSON 解析失败/字段类型异常的服务端行为（保留旧值 vs 清空、门控、降级）；重连语义。
7. **state 快照生成**（10 Hz）：每个字段的数据来源/单位/可空性/生成规则（线格式以 REQ-UIAPI §2.4 为准）；`ch/truck/game/events` 的透传裁剪规则；没有 HTTP `/state`；与 hello/refuel 等消息的关系。
8. **输入回传**：dashboard WS 的 press/action → server clamp/字符串化/仅插件 OPEN 时转发 → 插件 WS 文本帧；引擎两段式与加油循环状态机；与 REQ-UIAPI-113/114/115 的边界。
9. **错误/降级矩阵**：断线、malformed、schema 缺失、NaN/Inf、bigint、重连风暴、无 watchdog、无版本协商等。
10. **与其它域边界**：REQ-PLUG（数据源）、REQ-UIAPI（对外消息）、REQ-NAV（导航/语音消费）、REQ-BUG-2（bearing 修正接口位）、REQ-MAP/REQ-PARSER（时区国家表/公司/站点数据）、REQ-NFR（性能/安全/可观测）。

### 0.2 不在本域

- 插件内部 43 channel 注册/类型/JSON 精度/WS 推流格式/53 input mix 语义 → **PLUG**（本文件只引用其输出，不重复定义）。
- dashboard 线格式（WS 消息类型/字段名/HTTP API/静态资源/状态码） → **UIAPI**；本文件只保证这些字段的**数据来源与生成规则**（字段名冲突时以 UIAPI 为准）。
- 导航算法（起终点解析、路线规划、steps、ETA 模型/校准算法、junction view、语音短语/时机、建议选择算法） → **NAV**（及建议相关 REQ-UIAPI-136）；TEL 只定义其输入数据（位置/速度/时间/route 原始量由 NAV 产生）。
- 地图数据装载/瓦片/DLC 守卫/时区国家表内容 → **REQ-MAP / REQ-PARSER**；TEL 只使用 `tzAt` 的输入（国家/城市/二级时区表）与 placeHere 的站点数据。
- 设置/收藏/job-windows 持久化语义 → **UIAPI**（REQ-UIAPI-121..125）；TEL 只定义消费的 settings 字段与 job-windows 读取对 deliveryTiming 的影响。
- 平台（TTS/语音引擎/用户目录/环境变量） → **REQ-PLAT / REQ-LAUNCH**；本文件只引用其输出的环境变量/路径约束。
- dashboard 前端展示/单位换算（mph/km/h/颜色） → **REQ-WEB**。

### 0.3 任务卡假设修正与口径说明（重要）

1. **server 侧没有 1 Hz 遥测聚合**：1 Hz 是**插件**写 `plugin.log` 的 `snap` 行（REQ-PLUG §2.9.2）；server 只有 **10 Hz state 广播**（`setInterval(...,100)`，SRV:2351）与每帧 pos。WP7R 与 UIAPI 亦按 10 Hz 记录。
2. **`state.ch` 没有“通道裁剪清单”**：当前实现**原样透传** `tel.ch`（SRV:2304），不按白名单裁剪、不重命名、不做单位换算；dashboard 自行只读所需键（REQ-UIAPI §2.4 / REQ-WEB）。本文件 §2.2 给出“server 直接消费的 12 个 channel”与“仅透传”的区分；**裁剪若要做属 P2/P6 决策（TEL-CLEANUP-05），不是现状需求**。
3. **server 无 HTTP `/state`**：`/state` 是**插件**的 HTTP 端点（PLUG §2.6）；server 的 dashboard 只能通过 **WS `state` 消息**取状态（10 Hz），HTTP 侧只有 `/api/*`（见 UIAPI）。`/api/connect` 的 `plugin` 布尔是唯一 HTTP 连接状态外露；`/api/meta` 不含遥测。
4. **server 不调用插件 HTTP `/state`**：ingest 仅用插件 WS `/ws`（SRV:66,621-646）。插件 HTTP `/state` 只供人工调试（P5 回归可用）。
5. **字段/契约已关闭项**：state.game/paused/posBearing/events schema 已由 ADR-006、P0-008、P1-020 裁定（见 §0.5）；剩余待 app-server/跨域确认：断线后 route/nav stale（Q5）、合法 JSON 异常形状崩溃可达性（Q1）、server 无 /state（Q6）、hello protocolVersion（Q7）、Q8-Q13。未确认前 P3 测试按“当前实现可观察行为+本文档已裁定项”断言。

### 0.4 全局约定

| 约定 | 说明 | 依据 |
|---|---|---|
| 运行时模型 | Node.js 单线程事件循环：WS 消息回调、定时器、HTTP 请求处理**串行**；无共享内存并发（数据竞争仅通过 await 交错产生） | SRV 全文（无 worker/线程） |
| 数据新鲜度 | server 不缓存时间戳；每次 state 快照直接读当前 `tel`（最近一次收到的帧）；无 watchdog（插件“连上但停发”时保留旧值且 connected 仍 true） | SRV:617,621-646,2297-2353 |
| 帧语义 | 每帧是**全量状态**（插件契约），server 用 `JSON.parse` 整体替换 `tel`（非增量合并） | SRV:628-636；PLUG §2.3 |
| 单位 | 全部沿用 GLOSS./PLUG：游戏坐标 (x,y,z) 米、heading 0..1、game.time 游戏分钟、navigation.time 秒、navigation.distance 米、fuel 升、wear 0..1、distance/speed m/s；server 侧派生字段单位见各 REQ | GLOSS §2-§5；PLUG §0.4 |
| 同步策略 | 每帧：`onTelemetry()`（含接收后处理）→ `sendPosition()`；10 Hz `broadcast(snapshot())`；5 s `checkNeeds/calibrateEta` | SRV:2214-2285,2297-2370 |
| 断线语义 | `pluginConnected=false`；`tel` 保留最后值；pos 停止；state 继续 10 Hz（connected=false + 旧数据）；suggestion/placeHere/engine/refuel 门控/超时 | SRV:637-645,1945,2214-2285 |
| 暂停语义 | 插件 `paused` 原样进 state；`placeHere`、`checkNeeds` 在 paused 时抑制；不重置 tel | SRV:1945,2214-2285 |
| 空值语义 | 派生字段无数据时为 `null`（字段存在）；插件缺字段导致 `undefined` 的 passthrough 字段在 JSON 序列化时**被省略**（非 null）；dashboard 必须同时容忍两者（UIAPI §0.3） | SRV:2297-2353；UIAPI §0.3 |
| 编码 | 对外广播 `JSON.stringify`（bigint 防御性转 hex——当前 payload 无 bigint，属死代码豁免）；入站帧 `String(data)` + `JSON.parse`（二进制/文本帧都走同一路径） | SRV:2290-2296,2844-2846；WP7R 豁免项 2 |

---

### 0.5 P2 评审修订记录（task-85，2026-12-03）

| 评审项 | 裁定/权威 | 本文件处理 | 跨域状态 |
|---|---|---|---|
| P0-006 pos.b/posBearing | ADR-006：pos.b **必填**（真北 bearing=gridHeading+γ，2 位小数；h 保留旧语义）；state.posBearing **无位置时省略、不输出 null** | §2.7 posBearing 行、§2.8 pos 行、REQ-TEL-083 已按 ADR-006 定稿 | UIAPI-120/REQ-BUG-2 需同步（UIAPI/BUG owner） |
| P0-008 state 字段权威 | **REQ-UIAPI §2.4 为 wire 唯一权威**（字段名/类型/presence/null）；TEL 只定义来源/生成规则。已确认语义：paused/game 首帧前省略；truck 恒有（无则 {}）；game 固定 string；posBearing 无位置省略；events 元素 schema 权威=REQ-PLUG（P1-020） | §2.7 表头/各行、§2.8、REQ-TEL-055/056/057/081 改为引用 UIAPI；删除互指 pending | UIAPI §2.4 修订由 UIAPI owner 执行（评审已裁定，TEL 按此生成） |
| P1-017 settings 双写 | settings schema/默认值权威=**REQ-UIAPI §2.2**；TEL 只读取字段（fuel/rest/delivery/voice 等），不定义 settings | §1.1/§2.1 增加引用声明 | WEB/UIAPI 删除重复表（WEB owner） |
| P1-018 错误码/Go error 映射 | 插件侧 SDK 返回码语义归 REQ-PLUG §2.11；CLI/进程退出码权威表归 ADR-013/REQ-BUILD（库返回 error、CLI 映射退出码，ADR-008 Q-LIBS-02 原则） | TEL 不定义退出码；§2.10 只保留 ingest 失败语义 | LAUNCH/PARSER/GEN/BUILD 汇总退出码表（lead 指派） |
| P1-019 插件端口测试例外 | 产品契约固定 25555；测试模式经 CODRIVER_PLUGIN_WS（+CODRIVER_TEST_MODE=1）注入 server 连接的插件 WS 目标，不改变插件产品端口 | TEL 消费方语义：server 连接地址由配置注入（REQ-TEL-001 边界） | PLUG §1.1/§2.6 + NFR 登记（PLUG owner） |
| P1-020 events 元素 schema | 权威=**REQ-PLUG §2.3 + REQ-PLUG-026**（id/time/attr 开放对象）；TEL/UIAPI 只引用 | §2.7 events 行、REQ-TEL-022/056 已改引用；删除 pending | UIAPI §2.4 改引用（UIAPI owner） |
| P1-021 ready 行契约 | server stdout ready 行权威=**REQ-LAUNCH/ADR-013**（ready: open <url>，P5 以 /api/meta 200 为准）；插件 game.log telemetry ready 是插件侧诊断，**不是** server ready 契约（CLEANUP-01 仅为误报缺陷候选） | TEL 不定义 ready 行；REQ-TEL-001 边界注明 server 就绪以 LAUNCH 为准 | LAUNCH/UIAPI 定义唯一 stdout 契约（LAUNCH owner） |

## 1. 全局常量表

### 1.1 连接与 ingest

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| 插件 WS URL | `ws://127.0.0.1:25555/ws`（固定） | SRV:66 | server 为客户端；无鉴权/无自定义 header/Origin |
| 初始连接时机 | 模块加载即 `connectPlugin()` | SRV:646 | 早于 HTTP server 启动完成亦可（WS 客户端重试） |
| 断线重连间隔 | 2000 ms（固定 `setTimeout`，无退避/抖动/上限） | SRV:640 | 重连成功前持续每 2 s 尝试 |
| 入站帧格式 | WebSocket text/binary → `String(data)` → `JSON.parse` | SRV:628-636,2844 | 解析失败整帧忽略（保留旧 tel） |
| 入站帧上限 | **无应用层上限**；`ws` 库默认 `maxPayload`=100 MiB（未显式配置） | SRV:2832 | 见 TEL-CLEANUP-03 |
| 协议握手/版本 | **无**（无 hello/capability/version 交换）；仅 state JSON 内 `game` 字符串 | SRV:610-646 | 见 TEL-CLEANUP-06 |
| 插件 HTTP /state | server **不使用** | SRV:66,621-646 | 见 §0.3 |
| 连接日志 | open：`connected to game plugin`；close：`game plugin disconnected`（仅首次由 true→false 时） | SRV:624-639 | 仅 console 日志（server.log），无结构化指标 |

### 1.2 频率、时序与阈值

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| 插件帧率（期望） | ~60 Hz（任意，不强制） | PLUG §1.1；SRV:2352 注释 | server 每帧同步处理，无节流/队列 |
| state 广播周期 | 100 ms（10 Hz） | SRV:2351 | 全局定时器，与插件帧/客户端数解耦 |
| pos 发送时机 | 每条插件帧后；key=`lngLat[0],lngLat[1],rot0` 变化才发；无客户端/无 placement 不发 | SRV:2354-2368 | ~60 Hz 上限；速度变化单独不触发 |
| checkNeeds / calibrateEta 周期 | 5000 ms | SRV:2280-2284 | 每帧检查“距上次 ≥5 s 才执行”；`void` 异步 |
| 插件重连 | 2000 ms | SRV:640 | 固定 |
| 到达确认 | 静止在终点 8000 ms 后广播 arrived | SRV:2237-2259 | 条件：remaining<40 physical m 且 abs(speed)<1 m/s |
| 偏航确认 | 连续 4000 ms 后自动重算；冷却 15000 ms；阈值 40 physical m | SRV:718-719,2260-2277 | 条件另含 abs(speed)>2 m/s；NAV 拥有算法 |
| 语音节流 | 同一步骤：早期播报距上次 ≥5000 ms；高速早期 2000 m（settings.voice.earlyM） | SRV:2182-2208 | 细节属 NAV，TEL 只记录输入的定时/单位 |
| 建议静默 | 到达站点后同类建议静默 30 min；手动 dismiss 15 min | SRV:1694-1699,2687-2691 | 影响 checkNeeds 输入使用 |
| DLC 日志轮询 | 30000 ms（game.log mtime） | SRV:581-593 | 属 REQ-MAP/UIAPI-134，非 TEL |

### 1.3 单位与换算

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| MAP_SCALE | 20（game metre / physical metre） | SRV:69 | route.distance/duration、nav.remaining/eta、suggestion.distance/duration、jobProgress.leftM/plannedM 乘 20 |
| 游戏分钟换算 | nav.time（秒）/60 = 游戏分钟；驾驶时间 = physical 米 × (duration/distance) × MAP_SCALE / 60 | SRV:1050-1057,1350 | deliveryTiming ETA |
| CITY_TIME_SCALE | 3（城市交通每真实秒 = 3 游戏秒） | SRV:1059 | 红绿灯/停车标志等待折算游戏分钟 |
| local.scale 缺省 | 19（仅 `realWaitText` 使用；通道值存在且 >0 时优先） | SRV:1406-1408 | 休息等待“真实时间”文案 |
| km→m | ×1000 | SRV:2389 | plannedKm→plannedM |
| 百分比换算 | 0..1 → `Math.round(v*1000)/10` = 百分比 1 位小数 | SRV:1178,1876 | damage/cargoDamage |
| BASE_TZ_MIN | -420（UTC−7，太平洋基准） | SRV:312 | 游戏时钟基准；shift = offset - BASE_TZ_MIN |
| TZ_ABBR | -480/-420→PT、-360→MT、-300→CT、-240→ET；未知 UTC±h | SRV:326-333 | clockTz/timing.tz abbr |
| 固定阈值（TEL 输入侧） | fuel≤settings.fuel.thresholdPct（默认 25%）、damage.max≥settings.damage.thresholdPct（默认 10）、rest.stop≤settings.rest.thresholdMin（默认 60 游戏分） | SRV:78-148,1757-1790 | 只作为 checkNeeds 输入；建议语义属 UIAPI-136 |
| 交付窗口猜测 | settings.delivery.windowHours 默认 5 h；0=不猜 | SRV:101,1366-1367 | deliveryTiming.earliest |
| ETA 校准 | ratio ∈ (0.4,2.5)，EWMA 0.9/0.1；ours<5 游戏分钟跳过；offRoute>40 m 跳过 | SRV:1132-1150 | etaCal 影响 tripPlan/timing |
| 引擎动作超时 | 电门确认 1500 ms、起动机 hold 700 ms/确认 4000 ms、点火键 1500 ms/确认 4000 ms、熄火确认 2000 ms | SRV:2757-2793 | input relay 状态机 |
| 加油循环 | 最长 240000 ms；每轮 press activate hold=1500 + sleep 500；油量涨>0.005 L 记活跃；cap*0.995 判满；停涨 grace 6 s（前 6 s）/3.5 s；abs(speed)>1 中止 | SRV:2808-2825 | refuel 状态机 |
| 事件透传裁剪 | `events.slice(-5)`（最近 5 条，旧→新） | SRV:2335 | state.events |

### 1.4 settings 中影响 TEL 派生/门控的字段

| 字段 | 默认 | 作用 | 依据 |
|---|---|---|---|
| delivery.windowHours | 5 | deliveryTiming.earliest 猜测 | SRV:101,1366 |
| fuel.thresholdPct / fuel.enabled | 25 / true | checkNeeds 燃料建议门控 | SRV:84-88,1752-1762 |
| rest.thresholdMin / rest.enabled / durationMin | 60 / true / 600 | 休息建议/restPlan（NAV） | SRV:89-96,1786-1840 |
| damage.enabled / damage.thresholdPct | true / 10 | 修理建议门控 | SRV:98,1765-1780 |
| eta.fuelStopMin/serviceStopMin/pointStopMin/lightWaitSec/stopSignWaitSec | 15/25/0/15/4 | tripPlan 停留/等待（NAV） | SRV:118-124,1082-1101 |
| voice.* | output=pc 等 | voiceTick/播报（NAV） | SRV:104-113,2149-2210 |
| actionPrompt.enabled | true | placeHere 门控 | SRV:99,1945 |
| suggestions | 'ask' | checkNeeds/建议模式（UIAPI-136） | SRV:83,1741-1749 |
| mapDlc | 'owned' | 地图/DLC（非 TEL） | SRV:115 |


## 2. 数据契约（P3/P4 必须逐字段实现/断言）

### 2.1 插件→server ingest 信封（Tel）

server 内部状态类型（SRV:610-617）：

```ts
type Tel = {
  game?: string;                                   // 插件 state.game，如 "ats 1.8"
  paused?: boolean;                                // 插件 paused
  ch: Record<string, any>;                         // 43 channel（或插件新增键）→ 值
  cfg: Record<string, Record<string, any>>;        // configuration id → 属性对象
  events: any[];                                   // gameplay 事件（REQ-PLUG §2.5 schema）
};
let tel: Tel = { ch: {}, cfg: {}, events: [] };    // 首帧前的初始值
```

- **帧 = 全量状态**（REQ-PLUG §2.3）；server 对每个 WS 消息执行 `tel = JSON.parse(String(data))`，即**整体替换**（不做字段合并/补全）。节点缺失会从 tel 消失（例如某帧无 `ch` → 后续 `tel.ch` 为 undefined）。
- 字段类型期望来自 PLUG：`game` string、`paused` boolean、`ch` object（channel→number/boolean/object/string）、`cfg` object（属性对象）、`events` array（元素 `{id,time,attr}`）。
- server **不校验** channel 名称/类型/范围，不做单位换算（信任插件契约）；只有具体派生函数按 `typeof`/truthiness 做局部守卫（见 §2.2/§5）。
- 首帧到达前 tel 为初始值：`game`/`paused` 为 undefined（state 消息中字段被 `JSON.stringify` 省略）；`ch`/`cfg`/`events` 为空容器。
- 断线后 tel **保留最后值**，不重置（见 REQ-TEL-005）。

### 2.2 43 channel 的 server 侧消费矩阵

> “直消费” = server 代码读取该值参与计算/门控（行号见依据）；“仅透传” = 只出现在 `state.ch`（原样 JSON）供 dashboard 使用，server 不解释。所有 43 项都在 `state.ch` 透传（REQ-TEL-056）。

| # | channel | JSON 期望 | server 消费 | 消费点/换算/默认 | 依据 |
|---|---|---|---|---|---|
| 0 | game.time | number（游戏分钟） | **直消费** | deliveryTiming.now（必须是 number，否则 timing=null） | SRV:1329-1332 |
| 1 | local.scale | number（>0） | **直消费** | realWaitText：>0 用真值，否则 fallback 19 | SRV:1406-1408 |
| 2 | rest.stop | number（游戏分钟） | **直消费** | restPlan（restIn）、checkNeeds（restMin）、bestStop（休息可达性） | SRV:1436,1569,1755 |
| 3 | truck.world.placement | object ``{pos:[x,y,z],rot:[h,p,r]}` | **直消费** | truckState/truckLngLat（pos[0],pos[2]→lngLat）、sendPosition、placeHere、clockTz/timing.tz、progCache key | SRV:648-660,1370,1947,2312,2356 |
| 4 | truck.speed | number m/s（负=倒车） | **直消费** | truckState.speed 用 `?? 0` 回退；placeHere abs(v)≤1.5；到达 abs(v)<1；偏航 abs(v)>2；voiceTick max(abs(v),3)；refuel 中止 abs(v)>1；pos.v 用 `?? 0` | SRV:654,1948,2161,2240,2263,2366,2823 |
| 5 | truck.engine.rpm | number | 仅透传 | — | — |
| 6 | truck.engine.gear | number int | 仅透传 | — | — |
| 7 | truck.displayed.gear | number int | 仅透传 | — | — |
| 8 | truck.cruise_control | number | 仅透传 | — | — |
| 9 | truck.effective.throttle | number | 仅透传 | — | — |
| 10 | truck.effective.brake | number | 仅透传 | — | — |
| 11 | truck.effective.steering | number | 仅透传 | — | — |
| 12 | truck.brake.parking | boolean | 仅透传 | — | — |
| 13 | truck.fuel.amount | number（升） | **直消费** | fuelPct 分子；refuel 循环油量 | SRV:663,2809-2821 |
| 14 | truck.fuel.warning | boolean | 仅透传 | — | — |
| 15 | truck.fuel.consumption.average | number | 仅透传 | — | — |
| 16 | truck.fuel.range | number（km） | **直消费** | bestStop 可达油量：rangePhys = range*1000/MAP_SCALE | SRV:1566-1567 |
| 17 | truck.oil.temperature | number | 仅透传 | — | — |
| 18 | truck.water.temperature | number | 仅透传 | — | — |
| 19 | truck.battery.voltage | number | 仅透传 | — | — |
| 20 | truck.electric.enabled | boolean | **直消费** | engineSwitch 电门状态/动作 | SRV:2752,2772-2775 |
| 21 | truck.engine.enabled | boolean | **直消费** | engineRunning/engineSwitch/placeHere.engineOn | SRV:1949-1950,2751,2762-2781 |
| 22 | truck.lblinker | boolean | 仅透传 | — | — |
| 23 | truck.rblinker | boolean | 仅透传 | — | — |
| 24 | truck.hazard.warning | boolean | 仅透传 | — | — |
| 25 | truck.light.parking | boolean | 仅透传 | — | — |
| 26 | truck.light.beam.low | boolean | 仅透传 | — | — |
| 27 | truck.light.beam.high | boolean | 仅透传 | — | — |
| 28 | truck.light.beacon | boolean | 仅透传 | — | — |
| 29 | truck.light.brake | boolean | 仅透传 | — | — |
| 30 | truck.light.reverse | boolean | 仅透传 | — | — |
| 31 | truck.wipers | boolean | 仅透传 | — | — |
| 32 | truck.dashboard.backlight | number | 仅透传 | — | — |
| 33 | truck.wear.engine | number 0..1 | **直消费** | damageInfo.parts.engine | SRV:1167-1178 |
| 34 | truck.wear.transmission | number 0..1 | **直消费** | damageInfo.parts.transmission | 同上 |
| 35 | truck.wear.cabin | number 0..1 | **直消费** | damageInfo.parts.body | 同上 |
| 36 | truck.wear.chassis | number 0..1 | **直消费** | damageInfo.parts.chassis | 同上 |
| 37 | truck.wear.wheels | number 0..1 | **直消费** | damageInfo.parts.wheels | 同上 |
| 38 | truck.odometer | number（km） | 仅透传 | — | — |
| 39 | truck.navigation.distance | number（m） | **直消费** | deliveryTiming 游戏 GPS 判定、jobProgress 回退剩余距离 | SRV:1338,1347,2394 |
| 40 | truck.navigation.time | number（s） | **直消费** | deliveryTiming eta=navTime/60；calibrateEta ratio=navTime/60/ours | SRV:1133,1337,1350 |
| 41 | truck.navigation.speed.limit | number（m/s） | 仅透传 | — | — |
| 42 | job.cargo.damage | number 0..1 | **直消费** | jobInfo.cargoDamage 百分比 | SRV:1874-1877 |

**直消费小结**：17 个 channel 参与 server 计算（0,1,2,3,4,13,16,20,21,33-37,39,40,42）；其余 26 个仅透传。所有 channel 都进 `state.ch`（TEL-056）。

### 2.3 configuration 消费矩阵

server 只读取 3 个 configuration id 的少量字段（其余 cfg id 不进 state，除 truck 外均不使用）：

| cfg id | server 用法 | 字段（读取） | 缺省/回退 | 依据 |
|---|---|---|---|---|
| truck | fuelPct 分母；state.truck 原样透传 | `fuel.capacity`（number，升）；整个对象透传给 dashboard | 无 capacity/为 0 → fuelPct=null；无 cfg.truck → state.truck={} | SRV:661-665,2305 |
| car_job | jobInfo 的首选（非空对象优先于 job） | cargo、cargo.id、source.company(.id)、source.city(.id)、destination.company(.id)、destination.city(.id)、income、planned_distance.km、cargo.mass、delivery.time、car_job.market、is.special.job | 非空判定=Object.keys().length>0；字段缺失→undefined（JSON 省略） | SRV:1860-1887 |
| job | jobInfo 回退源 | 同 car_job 的字段 + `job.market` | car_job 非空时忽略 job | SRV:1861-1864,1880 |
| 其它（substances/controls/hshifter/trailer/trailer.N/bus_job…） | 不使用（仅存在于 tel.cfg 内部，不进 state） | — | — | SRV:610-617,2297-2353 |

- jobInfo 的 `market` 取值：`j['job.market'] ?? j['car_job.market']`（两者可同名不同源，实际取 cfg 对象里的字段）；详见 REQ-TEL-032。
- job 身份键 `jobKey` = `companyId@cityId@deliveryTime`（SRV:1321-1324），用于 job-windows 时间窗查找与 onJobChange 去重（onJobChange 只用 companyId@cityId，SRV:2004）。

### 2.4 内部运行时状态模型（TEL 相关部分）

| 状态 | 初始值 | 语义/生命周期 | 依据 |
|---|---|---|---|
| tel | `{ch:{},cfg:{},events:[]}` | 每帧整体替换；断线保留；首帧前 game/paused undefined | SRV:617 |
| pluginWs / pluginConnected | null / false | WS 实例；open→true，close→false+2 s 重连 | SRV:618-645 |
| lastPosKey | `''` | pos 去重 key（lngLat[0],lngLat[1],rot0）；全局、不随客户端变化重置 | SRV:2354-2361 |
| progCache | null | 路线进度按 (route.createdAt,lng,lat) 缓存（NAV） | SRV:1227-1239 |
| etaCal | 1 | ETA 校准系数（0.9/0.1 EWMA） | SRV:1132-1150 |
| lastJobKey | `''` | onJobChange 去重（companyId@cityId） | SRV:2004-2005 |
| jobDest / jobRouteOff | null / false | 当前 job 目的地（NAV）/司机主动关闭 job 导航标记 | SRV:711-712,2002-2032 |
| arrivedSince / offRouteSince | 0 / 0 | 到达/偏航持续计时（ms） | SRV:715-716 |
| lastCheck | 0 | checkNeeds/calibrateEta 5 s 节流 | SRV:1511,2280-2284 |
| spoken / spokenRoute / lastSpokenAt | Set / 0 / 0 | 语音去重/节流（NAV） | SRV:2146-2155 |
| dismissedUntil | {fuel:0,rest:0,service:0} | 建议静默到期（到达站点 30 min/手动 dismiss 15 min） | SRV:1506-1510,1694-1699,2687-2691 |
| suggestion | null | 当前建议（NAV/SUG） | SRV:1505 |
| engineBusy | false | 引擎动作防重入 | SRV:2757 |
| refuelState | null | 加油会话 {stop} | SRV:2794 |

### 2.5 每帧处理管线（插件帧 → server）

每收到一条插件 WS 消息（~60 Hz），在单一事件循环 tick 内**同步**执行（SRV:628-636,2214-2285）：

1. `tel = JSON.parse(String(data))`（**整体替换**；解析失败→catch 忽略整帧，tel 保持旧值）。
2. `onTelemetry()`：
   a. `onJobChange()`：jobKey 变化→更新 jobDest/清 jobRouteOff/触发 replan（NAV；见 REQ-TEL-021）。
   b. `prog = routeProgress()`：无 route/无位置→null；否则按缓存/计算（NAV）。
   c. 若 route+prog：中间站通过判定（80 physical m）→ 到达事件+语音+replan；终点到达判定（remaining<40 physical m 且 abs(speed)<1）→ 持续 8 s 后 arrived；偏航判定（offRouteMeters>40 且 abs(speed)>2）→ 4 s 后 replan（15 s 冷却）；`voiceTick(prog)`（NAV/语言边界）。
   d. 若距 lastCheck ≥5000 ms：重置 lastCheck → `calibrateEta()` → `void checkNeeds()`（建议/门控；UIAPI-136）。
3. `sendPosition()`：无 placement/无客户端→返回；key 变化才广播 `{type:'pos',p,h,v}`（REQ-TEL-046）。
4. 异常：步骤 1-3 全部在 try 内，任一抛错→该帧后续步骤跳过（已替换的 tel 不回滚）；**该 catch 不覆盖 10 Hz 定时器的 snapshot()**（见 CLEANUP-01）。

### 2.6 周期/事件驱动工作汇总

| 工作 | 触发 | 频率 | 依赖的 TEL 输入 | 输出/副作用 | 依据 |
|---|---|---|---|---|---|
| 插件连接/重连 | 启动/close | 2 s 重试 | — | connected/log | SRV:621-646 |
| 每帧处理 | 插件 WS message | ~60 Hz（不强制） | 全帧 | route 进度/事件/语音/建议触发/pos | SRV:628-636,2214-2285 |
| state 广播 | setInterval | 100 ms（10 Hz，固定） | 当前 tel+route/NAV | state 消息给所有 dashboard | SRV:2351,2297-2353 |
| pos 广播 | 每插件帧 | ≤插件帧率，去重 | placement/speed | pos 消息 | SRV:2354-2368 |
| checkNeeds/calibrateEta | 每帧节流 | ≥5000 ms | fuelPct/damage/rest/timing/position | 建议/etaCal | SRV:2280-2284,1132-1150,1741-1860 |
| 到达/偏航确认 | 每帧状态机 | 8 s / 4 s+15 s 冷却 | placement/speed/route | arrived/route/say | SRV:716-719,2236-2278 |
| DLC 轮询 | setInterval | 30 s | game.log（非 TEL） | mapdata/重建 | SRV:581-593 |
| 事件消息 | 事件驱动 | — | route/job/suggestion/refuel | route/suggestion/arrived/say/refuel 等 | UIAPI §2.7 |

### 2.7 state 快照生成契约（10 Hz；线格式见 REQ-UIAPI §2.4）

> **权威**：state/pos 的线格式（字段名/类型/presence/null）以 **REQ-UIAPI §2.4** 为唯一权威（ADR-006/P0-008 裁定）；本节与下表只定义 TEL 的**来源/生成规则**，不得另行定义线格式。任何 presence/type/null 变更由 UIAPI 定稿后同步本表。

| 字段 | 生成规则 | 类型/单位 | 空/缺省 | 依据 |
|---|---|---|---|---|
| type | 常量 'state' | string | 恒有 | SRV:2300 |
| connected | pluginConnected（WS open 状态，不代表数据新鲜） | boolean | 恒有（初始 false） | SRV:619,2301 |
| game | tel.game 透传（插件 "<id> <major>.<minor>"，string）；UIAPI §2.4 定稿：首帧前省略 | string | 首帧前**字段省略**（非 null；UIAPI §2.4 权威） | SRV:2302；UIAPI §2.4 |
| paused | tel.paused 透传（插件事件推导）；UIAPI §2.4 定稿：首帧前省略 | boolean | 首帧前**字段省略**（非 null；UIAPI §2.4 权威） | SRV:2303；UIAPI §2.4 |
| ch | tel.ch **原样**（不裁剪/不换算/不重命名） | object | 恒有（可为 {}） | SRV:2304 |
| truck | tel.cfg.truck ?? {}（整个 truck 配置对象透传）；UIAPI §2.4 定稿：**恒有** object，无 truck 配置时 {} | object | 恒有，可为 {}；不省略 | SRV:2305；UIAPI §2.4 |
| lngLat | truckLngLat()：placement? toLngLat(pos[0],pos[2]) : null | [lng,lat] 度 | null | SRV:2307,657-660 |
| fuelPct | cap && fuel!=null ? fuel/cap*100 : null | %（0..100，可多位小数） | null | SRV:661-665,2308 |
| damage | damageInfo()（见 §5.2） | object/null | null | SRV:1174-1183,2309 |
| job | jobInfo()（见 §5.3） | object/null | null | SRV:1860-1887,2306 |
| timing | deliveryTiming()（见 §5.4） | object/null | null | SRV:1327-1394,2336 |
| here | placeHere()（见 §5.8） | object/null | null | SRV:1944-2000,2317 |
| plan | tripPlan()（NAV） | object/null | null | SRV:1069-1129,2316 |
| jobProgress | jobProgress(prog)（见 §5.9） | object/null | null | SRV:2386-2404,2334 |
| restPlan | restPlan()（NAV）+ 名称/lngLat 附加 | object/null | null | SRV:1415-1479,2337-2348 |
| events | tel.events.slice(-5)（最近 5 条，旧→新原样）；元素 schema 权威=**REQ-PLUG §2.3 + REQ-PLUG-026**（id/time/attr） | array | 恒有数组（插件保证；可为 []） | SRV:2335；PLUG §2.3/§2.5 |
| clockTz | placement? {shift: tzAt.offset-BASE_TZ_MIN, abbr} : null | object/null | null | SRV:2310-2315 |
| nav | routeProgress+route? 计算集合（NAV）：remaining/eta 乘 MAP_SCALE、toNext physical、offRoute、progressIndex、progress、next/after、nextIndex | object/null | null | SRV:2320-2333 |
| posBearing | ADR-006 定稿：pos.b 同值（真北 bearing=gridHeading+γ，2 位小数）；TEL 生成：placement 存在且 bearing 可计算时写入；否则不写该字段 | degree | **无位置/不可计算→字段省略（不输出 null）**；h 保留旧格网语义 | ADR-006；REQ-BUG-2-03/06；UIAPI-120 |

- **每次 tick 只构建一次快照**，然后 JSON.stringify 一次广播给所有 OPEN 客户端（同一 tick 各客户端内容一致）。
- **无 HTTP /state**：server 不暴露该路径；/api/connect 的 plugin 字段是唯一 HTTP 连接状态（SRV:2525-2526；WP7 http-routes 测试）。/api/meta 只含地图 bounds/比例常量。
- **hello 与 state 不同**：hello 只含 settings/route/suggestion（每连接首帧，SRV:2835-2845），不含遥测；connected 只在 state 与 /api/connect 暴露。
- **一致性/原子性**：快照在单次 tick 内同步构建；route 可能在两次 tick 间被异步 replan 更新，导致同一帧内 route 相关字段（nav/plan/restPlan/jobProgress）来自不同代 route 的竞态窗口——@pending-app-server（UIAPI-103 同样标注）。

### 2.8 派生计算契约总览（公式与伪代码见 §5）

| 派生值 | 输入（TEL） | 输出单位 | 空值条件 | 详见 |
|---|---|---|---|---|
| fuelPct | ch.truck.fuel.amount + cfg.truck['fuel.capacity'] | % | 无 cap（falsy）/无 fuel | §5.1 |
| damage | ch.truck.wear.{engine,transmission,cabin,chassis,wheels} | {parts: %,worst,max} | 五个均非 number | §5.2 |
| job / jobInfo | cfg.car_job（非空）否则 cfg.job | 对象（cargo/from/to/income/plannedKm/...） | 无 job config/空对象 | §5.3 |
| jobKey | jobInfo.companyId/cityId/deliveryTime | string | 无 job | §5.3 |
| deliveryTiming | jobInfo + game.time + navigation.time/distance + settings.delivery.windowHours + job-windows + tzAt | 游戏分钟 | 无 job/无 delivery.time/无 game.time | §5.4 |
| clockTz | placement + tzAt → {shift,abbr} | minutes/缩写 | 无 placement | §5.5 |
| truckState | placement + speed | {position{X,Y,Z},orientation{h,p,r},speed{value}} | 无 placement | §5.6 |
| truckLngLat | placement.pos[0],pos[2] → toLngLat | [lng,lat] | 无 placement | §5.6 |
| tripProgress | NAV routeProgress.remaining | 0..1 | 无 route | §5.9 |
| jobProgress | jobInfo.plannedKm + route/nav.distance | {value,leftM,plannedM} game m | 无 plannedKm/无法估算 | §5.9 |
| pos 消息 | placement + speed | {p,b,h,v}（b 按 ADR-006 **必填**，真北 bearing 2 位小数；h 保留旧语义） | 无 placement/无客户端/未变化→不发 pos | §5.10；ADR-006 |
| placeHere | actionPrompt.enabled + connected + !paused + placement + speed + 站点表（MAP） | 对象/null | 条件不满足/不在站点半径 | §5.8 |

### 2.9 输入回传契约（dashboard → server → plugin）

> dashboard 入站消息线格式与 clamp 语义以 REQ-UIAPI-113/114/115 为准；TEL 定义**转发到插件**的语义与降级。

| 输入 | server 行为 | 插件侧 | 错误/降级 | 依据 |
|---|---|---|---|---|
| {press: string, hold?: number} | 仅 pluginWs.readyState===OPEN 时发送；hold=Math.max(0,Math.min(6000,Number(hold) 为假值按 0))；press=String(press)；hold>0 发 {press,hold}，否则 {press} | 插件按 REQ-PLUG-034 解析（未知 mix 忽略；hold 缺省 120） | 插件断开→静默丢弃（无排队/无 ack/无错误回包）；非法 JSON/无 press→忽略；press 任意字符串（不校验 53 mix） | SRV:2843-2857,2741-2743 |
| {action:'engine', want?: 'on' 或 'off'} | engineSwitch(want) 状态机（见 §5.11）；engineBusy 防重入；通过遥测 truck.engine.enabled/truck.electric.enabled 确认 | 依次发出 engine/engineelect/ignitionstrt press | 插件断开→等待超时后放弃（不报错）；并发请求只执行一个 | SRV:2757-2793,2859-2863 |
| {action:'refuel'} | 开始/停止加满油状态机（见 §5.12）；广播 refuel active:true/false+pct | 循环 activate hold=1500 | 无插件/无遥测→可能空转后结束（仍广播结束）；重复消息=停止 | SRV:2795-2830,2865-2866 |
| 未知/非法消息 | 忽略（try/catch 静默） | — | 无日志（建议 TEL-CLEANUP-07 观测） | SRV:2846-2866 |

### 2.10 错误/降级矩阵

| 条件 | server 行为 | state 可见性 | 恢复 | 依据 |
|---|---|---|---|---|
| 插件从未连接 | 每 2 s 重连；tel 初始空容器；connected=false | connected=false；game/paused 省略；ch={}、truck={}、events=[]；lngLat/damage/job/timing/here/plan/restPlan/nav/jobProgress=null | 插件启动后 open→connected=true，首帧后填充 | SRV:617-646,2297-2353 |
| 插件断线（曾有帧） | connected=false；tel **保留**；pos 停止；10 Hz state 继续 | connected=false + 旧遥测值（stale）；route/nav 保留旧值（@pending-app-server 是否置 stale） | 2 s 重连；首帧整体替换 tel | SRV:637-645,2297-2353 |
| 游戏暂停 | paused 透传；placeHere/checkNeeds 抑制；state/pos 照常（插件仍可能发帧） | paused=true；here=null；suggestions 不新增 | 收到 paused=false 后恢复 | SRV:1945,1747,2214-2285 |
| 畸形 JSON/截断帧 | JSON.parse 失败→整帧忽略，tel 不变 | 无变化（旧值继续广播） | 下一合法帧 | SRV:628-636；WP7 dlc-timers「ignores malformed plugin frames…」 |
| 合法 JSON 但形状异常（缺 ch/events、类型错） | tel 已被替换；后续 snapshot 可能在 10 Hz 定时器内抛 TypeError（**未捕获**，可致进程退出）@pending-app-server（需 app-server 实测确认） | 不确定（可能崩溃/字段缺失） | 重启 server/插件恢复 | 风险：SRV:2335（tel.events.slice）、2356（tel.ch）、2304；无 process handler（grep 无 uncaughtException） |
| 数值为 NaN/Infinity | 插件侧 JSON 若输出 nan/inf（C printf）→非法 JSON→整帧被忽略（stale）；若为 JSON null→服务器按类型守卫处理 | 帧丢失（旧值） | 下一合法帧 | PLUG §2.4；SRV:628-636 |
| 插件“连上但停发”（stall） | 无 watchdog：connected 仍 true，state 一直广播旧值 | stale 但 connected=true（dashboard 无法区分） | 插件恢复发帧 | TEL-CLEANUP-02 |
| 重连风暴/插件端口不可用 | 每 2 s 失败重试，无退避/上限；error 事件静默 | connected=false | 插件可用后自动连上 | SRV:637-645 |
| 入站超大帧 | ws 库默认 maxPayload 100 MiB；无应用层上限，JSON.parse 内存/CPU 峰值 | — | — | TEL-CLEANUP-03 |
| 未处理 async rejection（void checkNeeds() 等） | Node 默认 unhandledRejection=throw → 进程退出（无 handler）@pending-app-server 确认可达性 | 进程中断 | 重启 | SRV:2283；无 process handler |

### 2.11 边界契约（TEL 提供/消费的接口面）

| 对端域 | TEL 从对端得到 | TEL 提供给对端 | 关键契约/引用 |
|---|---|---|---|
| PLUG | 43 channel 值、paused/game、cfg、events、WS 推流（~60 Hz、全量 JSON） | — | PLUG §1.3/§2.3/§2.5；TEL 信任其 schema，不重复校验 |
| UIAPI | dashboard 入站消息（press/action）、settings/持久化接口 | state/pos/hello/refuel 等消息的数据来源语义与生成规则 | 字段名/类型以 UIAPI §2.4/§2.7 为准；TEL 回答 UIAPI 的 @pending（ch/truck/game/events 来源） |
| NAV | routeProgress/tripPlan/restPlan/路线/语音（NAV 算法） | 位置/速度/时间/ETA 原始输入（truckState/truckLngLat/deliveryTiming/etaCal） | TEL-082；NAV 拥有路线/语音/到达/偏航算法；TEL 只定义输入与门控条件 |
| BUG-2 | 修正后的 bearing 需求（pos.b/state.posBearing） | 原始 pos/rot0（grid heading）与消息插入点 | BUG REQ-BUG-2-03/06；TEL-070；字段命名 @pending |
| MAP/PARSER | countries/cities（tzAt）、companies/cities（job 查找）、prefab spots（placeHere）、graph（路由） | — | TEL 只使用，不定义数据格式 |
| PLAT/LAUNCH | 环境变量（CODRIVER_PORT/HOME/GAME_DOCS…）、TTS | — | 非 TEL；仅引用 |
| NFR | 性能/安全/可观测需求 | ingest 频率与数据量证据（10 Hz × 客户端数、60 Hz pos、入站无上限） | TEL-075/076；NFR 域 |
| SUG（未建域） | — | fuelPct/damage/rest.stop/restPlan 等建议输入 | 建议选择逻辑当前在 SRV checkNeeds（UIAPI-136 记录）；若 P2 建 REQ-SUG 需把该逻辑迁入 |


## 3. REQ 索引

| REQ | 标题 | 类别 |
|---|---|---|
| REQ-TEL-001 | 插件 WS 连接与重连 | 连接/ingest |
| REQ-TEL-002 | 遥测帧接收与整体替换 | 连接/ingest |
| REQ-TEL-003 | 帧 schema 容错与类型守卫 | 连接/ingest |
| REQ-TEL-004 | 每帧处理管线顺序 | 连接/ingest |
| REQ-TEL-005 | 断线/未连接时的状态保留与降级 | 连接/ingest |
| REQ-TEL-006 | 暂停语义与门控 | 连接/ingest |
| REQ-TEL-007 | 帧率、背压与丢失语义 | 连接/ingest |
| REQ-TEL-008 | 协议/版本协商缺失（边界风险） | 连接/ingest |
| REQ-TEL-009 | 唯一 ingest 通道（不使用插件 HTTP /state） | 连接/ingest |
| REQ-TEL-010 | 43 channel 消费矩阵与透传 | channel/config |
| REQ-TEL-011 | truck.world.placement ingest | channel/config |
| REQ-TEL-012 | truck.speed ingest | channel/config |
| REQ-TEL-013 | truck.electric/engine enabled ingest | channel/config |
| REQ-TEL-014 | fuel amount/range/capacity ingest | channel/config |
| REQ-TEL-015 | wear channels ingest | channel/config |
| REQ-TEL-016 | job.cargo.damage ingest | channel/config |
| REQ-TEL-017 | game.time / rest.stop ingest | channel/config |
| REQ-TEL-018 | navigation.time / distance ingest | channel/config |
| REQ-TEL-019 | local.scale ingest | channel/config |
| REQ-TEL-020 | configuration 优先级与 jobInfo 字段映射 | channel/config |
| REQ-TEL-021 | job 身份键与 onJobChange | channel/config |
| REQ-TEL-022 | gameplay events 透传（最近 5 条） | channel/config |
| REQ-TEL-030 | fuelPct 派生 | 派生 |
| REQ-TEL-031 | damageInfo 派生 | 派生 |
| REQ-TEL-032 | jobInfo 派生 | 派生 |
| REQ-TEL-033 | deliveryTiming 派生 | 派生 |
| REQ-TEL-034 | clockTz / tzAt 派生 | 派生 |
| REQ-TEL-035 | jobProgress 派生 | 派生 |
| REQ-TEL-036 | tripProgress 派生 | 派生 |
| REQ-TEL-037 | truckState / truckLngLat 派生 | 派生 |
| REQ-TEL-038 | placeHere 输入与触发条件 | 派生 |
| REQ-TEL-039 | ETA 校准（calibrateEta） | 派生 |
| REQ-TEL-045 | state 10 Hz 广播 | 时序 |
| REQ-TEL-046 | pos 每帧去重广播 | 时序 |
| REQ-TEL-047 | 5 s checkNeeds/calibrateEta 节流 | 时序 |
| REQ-TEL-048 | 到达/偏航确认计时（NAV 输入） | 时序 |
| REQ-TEL-049 | 语音播报时机输入（NAV 输入） | 时序 |
| REQ-TEL-055 | state 快照组装与字段来源 | 快照 |
| REQ-TEL-056 | ch/truck/game/events 透传规则（无裁剪） | 快照 |
| REQ-TEL-057 | null/省略语义与字段一致性 | 快照 |
| REQ-TEL-058 | hello/事件消息与 state 的关系 | 快照 |
| REQ-TEL-059 | 无 HTTP /state；/api/connect 状态外露 | 快照 |
| REQ-TEL-060 | dashboard press 转发 | 输入回传 |
| REQ-TEL-061 | action:engine 状态机 | 输入回传 |
| REQ-TEL-062 | action:refuel 状态机 | 输入回传 |
| REQ-TEL-063 | 输入命令降级（无插件/无 ack/超时） | 输入回传 |
| REQ-TEL-064 | 输入信任与净化 | 输入回传 |
| REQ-TEL-070 | malformed JSON 帧容错 | 错误/边界 |
| REQ-TEL-071 | 合法 JSON 异常形状的健壮性（风险） | 错误/边界 |
| REQ-TEL-072 | 重连策略与重连风暴 | 错误/边界 |
| REQ-TEL-073 | 入站帧大小/资源上限 | 错误/边界 |
| REQ-TEL-074 | 插件 stall / 无 watchdog | 错误/边界 |
| REQ-TEL-075 | 性能/带宽预算 | 错误/边界 |
| REQ-TEL-076 | 安全/信任边界 | 错误/边界 |
| REQ-TEL-077 | 日志/可观测性 | 错误/边界 |
| REQ-TEL-080 | 与 REQ-PLUG 的边界 | 边界 |
| REQ-TEL-081 | 与 REQ-UIAPI 的边界（含 @pending 答复） | 边界 |
| REQ-TEL-082 | 与 REQ-NAV/SUG 的边界 | 边界 |
| REQ-TEL-083 | REQ-BUG-2 bearing 接口位 | 边界 |
| REQ-TEL-084 | 与 REQ-MAP/PARSER/PLAT 的边界 | 边界 |
| REQ-TEL-085 | 与 REQ-NFR 的边界 | 边界 |
| REQ-TEL-CLEANUP-01 | 无 schema 校验（异常形状崩溃风险） | 清理候选 |
| REQ-TEL-CLEANUP-02 | 无 watchdog（stall 不可检测） | 清理候选 |
| REQ-TEL-CLEANUP-03 | 无入站帧大小上限 | 清理候选 |
| REQ-TEL-CLEANUP-04 | 重连固定 2 s 无退避/抖动 | 清理候选 |
| REQ-TEL-CLEANUP-05 | ch/truck 全量透传（无裁剪/白名单） | 清理候选 |
| REQ-TEL-CLEANUP-06 | 无协议/版本协商 | 清理候选 |
| REQ-TEL-CLEANUP-07 | 无 ingest 指标/结构化日志 | 清理候选 |
| REQ-TEL-CLEANUP-08 | 断线后 route/nav stale 语义未定 | 清理候选 |

## 4. 需求条目

> 验收字段：HARN#N 指 `TRACEABILITY-PLUG.md` §1 主运行断言（插件侧）；WP7 指 `tests/server/*.test.ts` 的用例名（完整映射见 `TRACEABILITY-TEL.md`）；COVR 指 WP9 llvm-cov（插件侧）；P3 计划 ID 见本文件 TBD-TEL-xxx。
> 所有条目标注 @pending-app-server 的部分以当前实现行为描述，待 app-server 收尾后复核。

### REQ-TEL-001 插件 WS 连接与重连

- **行为**：server 启动即作为 WS 客户端连接 `ws://127.0.0.1:25555/ws`；open→`pluginConnected=true` 并记日志；close→`pluginConnected=false` 并在 2000 ms 后重连（固定间隔、无限次）；error 事件忽略（由 close 触发重连）。
- **触发/前置**：server 模块加载（与 HTTP/WS 服务启动并行）；插件可能早于/晚于 server 启动。
- **错误/边界/降级**：连接失败不阻塞 server 其它功能；不向 dashboard 暴露失败原因；无握手/订阅/版本交换；重连不重置 `tel`（旧值保留至新帧）。
- **平台差异**：无（Node 侧一致；插件端口固定仅本机）。
- **验收**：WP7 bootstrap-defaults/game-docs-default（无插件启动仍可服务）；WP7 http-routes「/api/connect plugin true」；重连行为 P1 无直接测试（缺口，见 TBD-TEL-001a）。
- **依据**：SRV:66,618-646,2525-2526；WP7R 缺陷 2（无 close 语义细节）。

### REQ-TEL-002 遥测帧接收与整体替换

- **行为**：每条插件 WS 消息 `String(data)`→`JSON.parse`；成功则 `tel` **整体替换**为该对象；随后执行 onTelemetry 与 sendPosition。失败（残缺/非 JSON）整帧忽略、`tel` 不变。
- **触发/前置**：插件每帧推送全量 state（REQ-PLUG §2.3）。
- **错误/边界/降级**：非增量合并——帧中缺失的键会从 tel 消失；解析失败无日志、无计数；二进制帧同样尝试按文本解析（失败即忽略）。
- **平台差异**：无。
- **验收**：WP7 dlc-timers「ignores malformed plugin frames and keeps the last telemetry」；WP7 routing「feeds telemetry…」。
- **依据**：SRV:628-636；PLUG §2.3。

### REQ-TEL-003 帧 schema 容错与类型守卫

- **行为**：server 不做整体 schema 校验；各派生函数按需守卫：`typeof x === 'number'`（wear/rest/local.scale/nav.time）、truthiness（placement/fuel.capacity）、`?? 0`（speed）、`Object.keys().length`（job config）；不合法值通常导致对应派生为 null 或被跳过。
- **触发/前置**：任意帧。
- **错误/边界/降级**：`ch/cfg/events` 缺失时**无守卫**（`tel.ch[...]`/`tel.events.slice` 会抛错，见 TEL-071）；placement 内部数组/类型不做深度校验（pos[2] 缺失→NaN 坐标风险）。
- **平台差异**：无。
- **验收**：WP7 routing「feeds telemetry…（无 fuel cap/无 wear/无 position 的 null 组合）」、WP7 job-extra「missing delivery timing data」、WP7 routing「handles telemetry without a speed channel」；异常形状缺口见 TBD-TEL-003a。
- **依据**：SRV:648-665,1329-1332,1860-1887,2297-2353。

### REQ-TEL-004 每帧处理管线顺序

- **行为**：见 §2.5：JSON 替换 → onJobChange → routeProgress → 到达/偏航/语音 → 每 5 s calibrateEta+checkNeeds → sendPosition；同帧内同步顺序执行。
- **触发/前置**：每条插件帧。
- **错误/边界/降级**：onTelemetry 内抛错→该帧 sendPosition 不执行（catch）；tel 已替换不回滚；异步任务（checkNeeds）不阻塞帧处理。
- **平台差异**：无。
- **验收**：WP7 routing/driving 多个用例间接（pos/arrived/reroute 时序）；顺序本身 P1 无白盒断言（缺口 TBD-TEL-004a）。
- **依据**：SRV:628-636,2214-2285,2354-2368。

### REQ-TEL-005 断线/未连接时的状态保留与降级

- **行为**：断线后 `connected=false`；`tel` 保留最后值；state 继续每 100 ms 广播（connected=false+旧值）；pos 停止（无新帧）；route/nav 保留（是否 stale 见 CLEANUP-08）；placeHere/checkNeeds/engine/refuel 按门控或等待超时；`/api/connect.plugin=false`。重连后首帧整体替换 tel 并恢复。
- **触发/前置**：插件退出/崩溃/网络错误；server 启动时插件尚未运行。
- **错误/边界/降级**：dashboard 无法区分“插件在线但数据 stale”与“刚收到帧”（无时间戳/heartbeat）；<@pending-app-server：断线期间 route/nav 是否应清空/标记 stale>。
- **平台差异**：无。
- **验收**：WP7 bootstrap-defaults（无插件启动）；WP7 http-routes「/api/connect plugin true」；断线场景 P1 未直接覆盖（TBD-TEL-005a，需 WP7 round 3 或专用用例）。
- **依据**：SRV:617-646,2297-2353；UIAPI-118。

### REQ-TEL-006 暂停语义与门控

- **行为**：`paused` 由插件事件驱动并原样进 state；paused=true 时 `placeHere()` 返回 null、`checkNeeds()` 直接 return（不产生新建议）；state/pos 不受 paused 影响（插件可能继续发帧或发静止帧）。
- **触发/前置**：游戏菜单/暂停；插件 paused event（REQ-PLUG-023）。
- **错误/边界/降级**：paused 首帧前 undefined（state 字段省略）；断线后保留最后 paused 值。
- **平台差异**：无。
- **验收**：WP7 suggestions「paused game … here null」；WP7 routing 帧设置 paused:false；WP7 needs-extra「standing on spot, moving」。
- **依据**：SRV:1747,1945,2214-2285；PLUG §2.4。

### REQ-TEL-007 帧率、背压与丢失语义

- **行为**：期望插件 ~60 Hz 全量帧；server 对每帧同步处理，无队列/无节流/无丢弃策略；10 Hz state 与 2 s 重连独立定时；pos 上限=插件帧率。若帧到达快于处理，事件循环自然排队（无背压信号给插件）。
- **触发/前置**：正常运行/高负载。
- **错误/边界/降级**：不检测/不统计丢帧；处理慢会延迟后续帧/定时器（Node 单线程）；无帧序号/时间戳校验。
- **平台差异**：无。
- **验收**：WP7 http-routes（hello+10 Hz state）、routing（pos 随帧）；帧率/丢帧 P1 无断言（TBD-TEL-007a）。
- **依据**：SRV:628-636,2290-2296,2351-2368；PLUG §1.1。

### REQ-TEL-008 协议/版本协商缺失（边界风险）

- **行为**：server 与插件之间**无** hello/capability/protocolVersion 交换；server 不校验插件版本/ABI，仅原样使用字段；插件侧版本仅体现在 state.game 字符串（未解析）。
- **触发/前置**：任意插件/游戏版本。
- **错误/边界/降级**：字段缺失/新增只能靠容错处理；REQ-BUG-2 新增 pos.b 在旧插件缺失时省略（客户端需 fallback）；升级不匹配时无显式错误（静默降级为 null/stale）。
- **平台差异**：无。
- **验收**：P1 无（TBD-TEL-008a）；P5 需做旧/新插件兼容回归。
- **依据**：SRV:610-646；PLUG §2.3。

### REQ-TEL-009 唯一 ingest 通道（不使用插件 HTTP /state）

- **行为**：遥测仅经插件 WS `/ws` 进入 server；server **不**请求插件 HTTP `/state`（该端点仅调试用）；dashboard 亦不直连插件。
- **触发/前置**：全部运行期。
- **错误/边界/降级**：WS 不可用时无备用 ingest（不轮询 HTTP）；插件 HTTP 端口被占/异常不影响 server ingest（WS 是插件进程内另一路径，但插件未监听时两者都不可用）。
- **平台差异**：无。
- **验收**：WP7 全部遥测用例经 fake plugin WS（harness startFakePlugin）；无 HTTP ingest 测试（无此实现，属缺口说明）。
- **依据**：SRV:66,621-646；PLUG §2.6；WP7R。

### REQ-TEL-010 43 channel 消费矩阵与透传

- **行为**：43 channel 全部进入 `state.ch`（原样透传）；其中 17 个被 server 直接消费（表见 §2.2），其余 26 个仅透传。server 不重命名/不换算/不裁剪。
- **触发/前置**：每帧。
- **错误/边界/降级**：插件新增未知 channel 也会被透传（无白名单）；缺失 channel 不输出该键（state.ch 无 null 占位）。
- **平台差异**：无。
- **验收**：WP7 routing「feeds telemetry…（ch 值/无 speed 回退）」、http-routes（state ch 字段存在）；43 项逐项映射见 TRACEABILITY-TEL §3 与 PLUG §1.3。
- **依据**：SRV:610-617,2297-2353；PLUG §1.3。

### REQ-TEL-011 truck.world.placement ingest

- **行为**：若存在 `truck.world.placement`：`truckState()` 取`position{X:pos[0],Y:pos[1],Z:pos[2]}`、`orientation{heading:rot[0],pitch:rot[1],roll:rot[2]}`；`truckLngLat()` 用 `toLngLat(pos[0],pos[2])`；lngLat 供 state/pos/clockTz/routeProgress；heading（rot0）供 pos.h 与导航（NAV）。
- **触发/前置**：每帧。
- **错误/边界/降级**：`!p` → null（lngLat/clockTz/pos 不发）；pos/y 值与 rot 顺序依赖 PLUG 契约；对 pos 数组长度/类型无守卫（NaN 风险）。
- **平台差异**：无（投影公式见 GLOSS §2/REQ-MAP）。
- **验收**：WP7 routing（lngLat 与 heading→pos.h=0.5）、driving（position 驱动 reroute/arrive）、job-delivery（position 驱动路线）。
- **依据**：SRV:648-660,2307,2356；PLUG §1.3 #3。

### REQ-TEL-012 truck.speed ingest

- **行为**：m/s，负值倒车；`truckState.speed.value = ch['truck.speed'] ?? 0`；各处按 `Math.abs(...)` 使用（门控/语音/pos.v）。
- **触发/前置**：每帧。
- **错误/边界/降级**：缺失→0（WP7 routing「without a speed channel」）；非 number 时不做 typeof 守卫（Math.abs 结果 NaN → 比较 false，pos.v 可能非数值风险）。
- **平台差异**：无。
- **验收**：WP7 routing「handles telemetry without a speed channel」；WP7 controls（speed>1 中止加油）、driving（到达/偏航速度门控）。
- **依据**：SRV:654,1948,2161,2240,2263,2366,2823；PLUG §1.3 #4。

### REQ-TEL-013 truck.electric/engine enabled ingest

- **行为**：`truck.engine.enabled`/`truck.electric.enabled` 原样布尔语义；engineSwitch/engineRunning 用其判断动作状态；placeHere.engineOn 取 engine.enabled。
- **触发/前置**：input action 与每帧。
- **错误/边界/降级**：`!!` 强转（undefined→false）；缺失时 engine 动作会按“未运行/电门关”执行并等待超时。
- **平台差异**：无。
- **验收**：WP7 controls「switches the engine off…」「starts the engine…」「toggles the engine…」「stopped the engine with electrics already off」。
- **依据**：SRV:1949-1950,2751-2793；PLUG §1.3 #20-21。

### REQ-TEL-014 fuel amount/range/capacity ingest

- **行为**：`truck.fuel.amount`（升）用于 fuelPct 与 refuel 循环；`truck.fuel.range`（km）用于 bestStop 可达性（range*1000/MAP_SCALE = physical m）；`cfg.truck['fuel.capacity']`（升）为 fuelPct 分母与加满判定。
- **触发/前置**：每帧/建议计算/加油循环。
- **错误/边界/降级**：capacity 缺失/0 → fuelPct=null、加满判定跳过（cap 条件）；range 缺失→Infinity（不限制候选）；amount 缺失→fuelPct=null、refuel 视为无变化。
- **平台差异**：无。
- **验收**：WP7 routing「fuelPct 40% / 无 cap→null」、job-extra（damage 场景）; WP7 controls（加满/停/4 分钟/无 cap）、dlc-timers。
- **依据**：SRV:661-665,1566-1567,2808-2825；PLUG §1.3 #13/#16。

### REQ-TEL-015 wear channels ingest

- **行为**：5 个 `truck.wear.*` 只在 `typeof === 'number'` 时纳入 damageInfo；值域 0..1（不 clamp，按原值×1000/10 取整为百分比）。
- **触发/前置**：每帧。
- **错误/边界/降级**：缺失/非 number 的通道不出现于 parts；>1 或负值会产出 >100/负百分比（不校验）。
- **平台差异**：无。
- **验收**：WP7 routing「damage.max 25 / worst engine / 无 wear→null」、job-extra「worst damage body=90」。
- **依据**：SRV:1166-1183；PLUG §1.3 #33-37。

### REQ-TEL-016 job.cargo.damage ingest

- **行为**：`job.cargo.damage`（0..1）→ `jobInfo.cargoDamage = Math.round(v*1000)/10`（百分比 1 位小数）；非 number → null。
- **触发/前置**：每帧（state 10 Hz）。
- **错误/边界/降级**：无 job config 时 cargoDamage 仍为 null（jobInfo 为 null 整体不输出）；值域不 clamp。
- **平台差异**：无。
- **验收**：WP7 job-delivery「cargo damage 0.123→12.3」。
- **依据**：SRV:1874-1877；PLUG §1.3 #42。

### REQ-TEL-017 game.time / rest.stop ingest

- **行为**：`game.time`（游戏分钟）用于 deliveryTiming.now/dueIn/arrival/spare/early；`rest.stop`（游戏分钟）用于 restPlan/checkNeeds/bestStop（休息可达性）。
- **触发/前置**：每帧/建议/计划。
- **错误/边界/降级**：非 number → deliveryTiming=null / restPlan 跳过该分支；负数 rest.stop 按“不触发 required”（restIn>=0 条件）。
- **平台差异**：无。
- **验收**：WP7 job-delivery「timing now/due/dueIn/spare/early」、job-extra「missing timing」、driving（时区用 position）、suggestions（rest timer）。
- **依据**：SRV:1329-1332,1436-1448,1755；PLUG §1.3 #0/#2。

### REQ-TEL-018 navigation.time / distance ingest

- **行为**：`truck.navigation.time`（游戏秒）与 `truck.navigation.distance`（m）：deliveryTiming 仅在“无中途停靠 && navTime>0 && navDist>0”时作 ETA=navTime/60（etaSource='game'）；jobProgress 在无 job 路线时用 nav.distance 作剩余 game 米；calibrateEta 用 navTime/60/ours。
- **触发/前置**：每帧 + 5 s 校准。
- **错误/边界/降级**：0/负/非 number → 不采用游戏 GPS（回退自有 plan 或 null）；navDist>0 是 game ETA 的必要条件。
- **平台差异**：无。
- **验收**：WP7 job-delivery「etaSource game / noNav 回退」、job-extra「skip calibration」、dlc-timers「job progress from GPS distance」。
- **依据**：SRV:1133-1150,1333-1361,2386-2404；PLUG §1.3 #39-40。

### REQ-TEL-019 local.scale ingest

- **行为**：`local.scale`（游戏秒/真实秒）仅用于 `realWaitText` 把“等待 N 游戏分钟”换算为真实时间文案：`sec=round(gameMin*60/scale)`；`scale>0` 用真值，否则 fallback 19。
- **触发/前置**：restPlan detail 生成（NAV）。
- **错误/边界/降级**：非 number/≤0 → 19；不用于其它时间换算（tripPlan 用 MAP_SCALE/CITY_TIME_SCALE）。
- **平台差异**：无。
- **验收**：WP7 job-delivery（rest/wait 场景的 detail 文案）；WP7R 未覆盖 fallback 臂（TBD-TEL-019a）。
- **依据**：SRV:1403-1413；PLUG §1.3 #1。

### REQ-TEL-020 configuration 优先级与 jobInfo 字段映射

- **行为**：`cfg.car_job` 非空对象优先，其次 `cfg.job`；二者皆空/缺失→jobInfo=null。字段映射见 §2.3/§5.3：cargo（cargo ?? cargo.id）、from（source.company, source.city）、to（destination.company 名称解析失败用 id，destination.city）、income、plannedKm（planned_distance.km）、cargoDamage（channel）、cargoMass（cargo.mass）、deliveryTime（delivery.time）、market（job.market ?? car_job.market）、special（is.special.job）、companyId/cityId/sourceCompanyId/sourceCityId。
- **触发/前置**：每帧（10 Hz state）。
- **错误/边界/降级**：非对象 cfg 值会使 Object.keys 抛错（TEL-071）；字段缺失→undefined（JSON 省略）；公司/城市名称来自 map 数据（REQ-MAP）。
- **平台差异**：无。
- **验收**：WP7 job-delivery「turns a job into the destination…」、job-extra「car_job market fallback」。
- **依据**：SRV:1860-1887；PLUG §1.4/§2.2。

### REQ-TEL-021 job 身份键与 onJobChange

- **行为**：`jobKey = companyId@cityId@deliveryTime`（用于 job-windows 时间窗查找）；`onJobChange` 以 `companyId@cityId` 去重，变化时：清 jobRouteOff、更新 jobDest（若公司不在 graph→jobDest=null 并记日志）、触发 replan；job 消失→jobDest=null+replan。
- **触发/前置**：每帧（jobInfo 变化）。
- **错误/边界/降级**：公司不可路由时静默降级（日志）；job 切换会触发重规划（NAV）。
- **平台差异**：无。
- **验收**：WP7 job-delivery「handles job updates…」、job-extra（job 切换）；job-windows 键/读取见 WP7 job-delivery「timing earliest」。
- **依据**：SRV:1318-1324,2002-2032,2615-2625；UIAPI-123。

### REQ-TEL-022 gameplay events 透传（最近 5 条）

- **行为**：`tel.events` 原样保留；state.events=`tel.events.slice(-5)`（最近 5 条，旧→新；不反转、不改字段）。
- **触发/前置**：每帧。
- **错误/边界/降级**：非数组/缺失→snapshot 抛错（TEL-071）；元素 schema **权威=REQ-PLUG §2.3 + REQ-PLUG-026**（id/time/attr；attr 为开放对象，样例见 PLUG §2.3），server 不校验/不裁剪。
- **平台差异**：无。
- **验收**：WP7 routing「events 6 条→state 5 条」；元素 schema 见 PLUG §2.5。
- **依据**：SRV:2335；PLUG §2.5。


### REQ-TEL-030 fuelPct 派生

- **行为**：fuelPct = (cap 且 fuel 非 null) ? fuel/cap*100 : null；cap=cfg.truck['fuel.capacity']、fuel=ch['truck.fuel.amount']；不四舍五入；cap 为 0/undefined 等 falsy 时 null。
- **触发/前置**：10 Hz state；checkNeeds 门控（fp!=null 且 ≤ threshold）。
- **错误/边界/降级**：0 容量→null（不除零）；fuel=0→0%；非 number 的 cap/fuel 不守卫（NaN 风险）。
- **平台差异**：无。
- **验收**：WP7 routing「fuelPct 40%（120/300）/ 无 cap→null」；WP7 suggestions「fuel low」。
- **依据**：SRV:661-665,2308；PLUG §1.3 #13。

### REQ-TEL-031 damageInfo 派生

- **行为**：固定映射 engine→engine、transmission→transmission、cabin→body、chassis→chassis、wheels→wheels；仅 typeof number 的通道纳入 parts[name]=Math.round(v*1000)/10（百分比 1 位小数）；无任何部件→null；否则 worst=最大值的键（reduce 严格大于才替换 → 并列时保持先出现者，即 engine→transmission→body→chassis→wheels 顺序），max=最大值。
- **触发/前置**：10 Hz state。
- **错误/边界/降级**：不 clamp（>100/负值原样）；缺失通道不出现于 parts。
- **平台差异**：无。
- **验收**：WP7 routing「max 25/worst engine」、job-extra「body 90/worst body」。
- **依据**：SRV:1166-1183,2309；PLUG §1.3 #33-37。

### REQ-TEL-032 jobInfo 派生

- **行为**：car_job 非空优先，其次 job；二者皆无/空对象→null；字段：cargo（cargo ?? cargo.id）、from（source.company, source.city）、to（destination.company 名称解析失败用 id, destination.city）、income、plannedKm（planned_distance.km）、cargoDamage（来自 channel）、cargoMass（cargo.mass）、deliveryTime（delivery.time）、market（job.market ?? car_job.market）、special（is.special.job）、companyId/cityId/sourceCompanyId/sourceCityId。
- **触发/前置**：10 Hz state、jobKey、deliveryTiming、placeHere.jobPlace、jobProgress。
- **错误/边界/降级**：字段类型不校验；公司名解析失败回退 id；destination.city 为空时用 cities 表名称回退；缺失字段→undefined（JSON 省略）。
- **平台差异**：无。
- **验收**：WP7 job-delivery「job 字段逐一断言」、job-extra「market fallback」。
- **依据**：SRV:1860-1887,2306；PLUG §1.4。

### REQ-TEL-033 deliveryTiming 派生

- **行为**（单位均为游戏分钟）：前置 jobInfo 存在且 deliveryTime、game.time 均为 number，否则 null。now=game.time；due=deliveryTime；dueIn=due-now（可负）。ETA：若“无中途停靠（plan 为 null 或 stops.length≤1）且 navigation.time>0 且 navigation.distance>0”→eta=navigation.time/60、etaSource='game'；否则若 plan 存在且（route.destination.kind==='job' 或 jobDest 与 route.destination 同节点）→eta=plan.totalMin、etaSource='dashlink'；否则 null。窗口：earliest=job-windows 中 jobKey 对应手动值，或 due-windowHours*60（默认 5h，>0 才猜）；无则 null；earliestGuessed=无手动值且有猜测。arrival=eta!=null?now+eta:null；spare=eta!=null?dueIn-eta:null（>0 富余）；early=earliest/arrival 均存在且 arrival<earliest 时 earliest-arrival（>0 提前）。tz.here=当前位置 tzAt().offset-BASE_TZ_MIN/abbr（无位置时 tzAt(0,0)）；tz.dest=目的地公司坐标时区（无公司坐标时同 here）。
- **触发/前置**：10 Hz state；NAV 的 plan/route.destination；job-windows 持久化（UIAPI-123）。
- **错误/边界/降级**：任一前置缺失→整体 null（不输出部分字段）；游戏 GPS 优先于自有 plan。
- **平台差异**：无；时区表来自 map 数据（REQ-MAP/PARSER）。
- **验收**：WP7 job-delivery「game GPS ETA/guessed window/spare/early/手动窗口/tz」、job-extra「missing timing/window 0」、driving「local clock zone」。
- **依据**：SRV:1318-1324,1327-1394,2336；GLOSS §4；UIAPI §2.4 timing。

### REQ-TEL-034 clockTz / tzAt 派生

- **行为**：clockTz：有 placement→tzAt(pos[0],pos[2])→{shift: offset-BASE_TZ_MIN, abbr}；无 placement→null。tzAt：最近城市（cities 表）的国家→基础时区；坐标落在该国 secondaryTimeZones extent 内→二级时区；abbr：国名匹配 mst/mdt 且为基础时区→'MT'，否则 TZ_ABBR 表（-480/-420 PT、-360 MT、-300 CT、-240 ET），未知→UTC±h。
- **触发/前置**：10 Hz state、deliveryTiming。
- **错误/边界/降级**：无城市/国家数据→BASE_TZ_MIN/未知 abbr；边界只按最近城市+extent 判定。
- **平台差异**：无。
- **验收**：WP7 driving「local game-clock zone（AZ/NV/secondary）」、job-delivery「tz.here/dest」。
- **依据**：SRV:309-358,2310-2315；GLOSS §4；REQ-MAP。

### REQ-TEL-035 jobProgress 派生

- **行为**：前置 jobInfo.plannedKm truthy，否则 null；planned=plannedKm*1000（game 米）。left：route 存在且 prog 存在且 route.destination.kind==='job'→prog.remaining*MAP_SCALE；否则 navigation.distance 为 number>0→该值；否则 null（整体 null）。输出 {value: clamp(1-left/planned,0,1), leftM:left, plannedM:planned}。
- **触发/前置**：10 Hz state。
- **错误/边界/降级**：plannedKm=0→null；left 可大于 planned（value=0）；无路线时依赖游戏 GPS 距离。
- **平台差异**：无。
- **验收**：WP7 job-delivery「plannedM 300000/value 0..1」、dlc-timers「GPS 100000/planned 400000→0.75」。
- **依据**：SRV:2384-2404,2334；GLOSS §2.4。

### REQ-TEL-036 tripProgress 派生

- **行为**：route 不存在→null；否则以 destination.id+'|'+destination.name 为键记住 total：首次=当前 remaining；之后 total=max(total, remaining)（重规划不重置、更长路线只拉伸）；value=clamp(1-remaining/total,0,1)；total≤0→1。
- **触发/前置**：10 Hz state（nav.progress）。
- **错误/边界/降级**：目的地变化→重置；remaining 增大会扩张 total（进度可能回退但不超 0..1）。
- **平台差异**：无。
- **验收**：WP7 routing/driving 对 nav.progress 的间接断言；精确行为 TBD-TEL-036a。
- **依据**：SRV:2370-2383,2331。

### REQ-TEL-037 truckState / truckLngLat 派生

- **行为**：truckState()：无 placement→null；否则 {position:{X,Y,Z},orientation:{heading,pitch,roll},speed:{value: speed ?? 0}}（供 NAV 路线生成/建议候选）；truckLngLat()：无 placement→null；否则 toLngLat(pos[0],pos[2])（WGS84 [lng,lat]）。
- **触发/前置**：每帧（pos/NAV/建议）。
- **错误/边界/降级**：speed 缺失→0；placement 无 pos 数组→运行期错误风险；仅取 X/Z（Y 不参与投影）。
- **平台差异**：无。
- **验收**：WP7 routing「no speed→value 0」、routing/job-delivery 路线位置；lngLat 精度断言见 routing。
- **依据**：SRV:648-660；GLOSS §2；PLUG §1.3 #3-4。

### REQ-TEL-038 placeHere 输入与触发条件

- **行为**：条件：settings.actionPrompt.enabled 且 pluginConnected 且 !paused；placement 存在且 abs(speed)≤1.5 m/s；位于预生成站点表半径内（company 30 m、fuel 12 m、service 20 m、sleep 20 m）且 DLC guard 允许；选 d/半径 最小者。输出：kind（company/fuel/service/rest）、name（公司名/最近站点名/兜底名）、action（Deliver cargo/Load cargo/Company/Refuel/Repair/Sleep）、needEngineOff（company=false、fuel/rest=true、service=false）、engineOn（engine.enabled）、jobPlace（company 且为当前 job 装/卸点）。
- **触发/前置**：10 Hz state；站点表在 server 启动时由 map/prefab 数据生成（REQ-MAP/PARSER）。
- **错误/边界/降级**：任一条件不满足→null；站点表为空→null；公司匹配按 companyId/cityId。
- **平台差异**：无。
- **验收**：WP7 suggestions「detects Enter spots at companies/pumps/parking」、needs-extra「moving→null / paused→null / standing suppresses suggestions」。
- **依据**：SRV:1889-2000,2317；REQ-MAP/PARSER。

### REQ-TEL-039 ETA 校准（calibrateEta）

- **行为**：仅当 route 存在且 stops.length===1、navigation.time 为 number>0、routeProgress 存在且 offRouteMeters≤40 m：临时 etaCal=1 计算 ours=tripPlan().totalMin；ours<5 游戏分钟→跳过；ratio=(navigation.time/60)/ours；仅 0.4<ratio<2.5 时 etaCal=etaCal*0.9+ratio*0.1，否则不变。etaCal 影响 tripPlan/plan/deliveryTiming(dashlink)/restPlan。
- **触发/前置**：每帧节流（≥5 s，与 checkNeeds 同周期）。
- **错误/边界/降级**：off-route/多停靠/无 GPS/短途→不学习；ratio 超界→不更新；etaCal 不持久化（重启回 1）。
- **平台差异**：无。
- **验收**：WP7 job-delivery「learns ETA calibration from GPS」、job-extra「skips off route & <5 min」。
- **依据**：SRV:1132-1150,2280-2284；NAV tripPlan。

### REQ-TEL-045 state 10 Hz 广播

- **行为**：setInterval(()=>broadcast(snapshot()),100)：每 100 ms 构建一次快照并广播给所有 OPEN dashboard 连接；与插件帧率/连接数无关；无插件时也广播（connected=false+空/旧数据）。
- **触发/前置**：server 模块加载后启动；贯穿进程生命周期。
- **错误/边界/降级**：无锁/无队列；snapshot 内异常未捕获（TEL-071）；频率不随负载调整；连接建立到首个 state ≤100 ms。
- **平台差异**：无。
- **验收**：WP7 http-routes「hello and 10 Hz state snapshots（第二帧 ≤3 s 内到达）」；精确 100 ms 节拍 TBD-TEL-045a。
- **依据**：SRV:2351,2297-2353；UIAPI-103/116。

### REQ-TEL-046 pos 每帧去重广播

- **行为**：每条插件帧后：无 placement 或无 dashboard 客户端→不发；否则 lngLat=toLngLat(pos[0],pos[2])，key=lngLat[0],lngLat[1],rot[0]；key 与 lastPosKey 相同→不发；否则更新并发 {type:'pos',p:lngLat,h:rot[0],v:speed??0}（+REQ-BUG-2 的 b 待实现）。
- **触发/前置**：插件帧（~60 Hz）。
- **错误/边界/降级**：速度/其它 channel 变化不触发 pos；暂停/静止帧→无 pos；无客户端期间 lastPosKey 仍可能更新（恢复连接后需等位置变化才发 pos，初始位置由 state.lngLat 提供）；position NaN→JSON null 风险。
- **平台差异**：无。
- **验收**：WP7 routing「pos 形状 p/h/v（h=0.5）」「无 speed→v=0」、driving（位置驱动 reroute）；去重行为 TBD-TEL-046a。
- **依据**：SRV:2354-2368；UIAPI-104。

### REQ-TEL-047 5 s checkNeeds/calibrateEta 节流

- **行为**：每帧检查 Date.now()-lastCheck>5000；满足则重置 lastCheck，调用 calibrateEta() 与 void checkNeeds()（异步不等待）。checkNeeds 门控：suggestions!='off'、无当前 suggestion、!routing_busy、pluginConnected、!paused、placeHere()==null；之后按 fuel/damage/rest 规则（REQ-UIAPI-136）。
- **触发/前置**：插件帧驱动（无帧则检查不跑）；首次帧后立即触发（lastCheck=0）。
- **错误/边界/降级**：checkNeeds 内部 async 异常→未处理 rejection 风险（TEL-071）；插件断开时停止。
- **平台差异**：无。
- **验收**：WP7 needs-extra「standing on spot suppresses suggestions（5200 ms 后）」、suggestions 各用例；节流精确性 TBD-TEL-047a。
- **依据**：SRV:1511,1741-1860,2280-2284；UIAPI-136。

### REQ-TEL-048 到达/偏航确认计时（NAV 输入）

- **行为**（TEL 提供输入与计时，NAV 拥有判定算法）：
  - 中间站：inline route.stops.length>1 且非 routing_busy；prog.nearestIndex≥stopEnd[0]-1 且当前位置到 stopEnd[0] 物理距离<80 m → 广播 arrived(stop:true)/语音/移除 waypoint/replan。
  - 终点：route.stops.length===1 且 prog.remaining<40 physical m 且 abs(speed)<1；持续≥8000 ms 后广播 arrived（非 stop）/语音/清 route（job 时 jobRouteOff）；条件破坏→计时清零。
  - 偏航：prog.offRouteMeters>40 且 abs(speed)>2；持续>4000 ms 且非 routing_busy 且距上次 reroute>15000 ms → replan（语音 Recalculating）；否则计时清零。
- **触发/前置**：每帧；依赖 routeProgress（NAV）与 placement/speed（TEL）。
- **错误/边界/降级**：无 route/无位置→跳过；暂停不额外门控（插件发帧则计时继续）。
- **平台差异**：无。
- **验收**：WP7 driving「reroutes after four seconds」「announces arrival after ~8 s」、routing「intermediate stop reached」、job-extra「arrival at job destination」。
- **依据**：SRV:716-719,2214-2278；NAV。

### REQ-TEL-049 语音播报时机输入（NAV 输入）

- **行为**（TEL 提供输入；语音算法/文案属 NAV）：每帧 voiceTick(prog)：voice.output==='off' 或 !voice.guidance→无；route 代变化→清 spoken；offRouteSince>0→无；steps[prog.next] 为直行/merge/depart→无。速度：speed=max(|truck.speed|,3)；highway=speed>18 m/s；finalAt=highway?max(120,speed*6):max(50,speed*8)；earlyAt=settings.voice.earlyM（默认 2000 m）；prog.toNext 为 NAV 物理米。节流：早期高速播报距上次≥5000 ms；同一步骤/阶段去重。
- **触发/前置**：每帧；依赖 NAV 的 toNext/steps。
- **错误/边界/降级**：无 route→不播；语音通道（pc/device）属 UIAPI-119/NAV。
- **平台差异**：无。
- **验收**：WP7 driving「early highway call」、voice-distances「quarter/half/three-quarter mile final calls」；节流边界 TBD-TEL-049a。
- **依据**：SRV:2141-2210；NAV；UIAPI-119。

### REQ-TEL-055 state 快照组装与字段来源

- **行为**：按 §2.7 表构建 state 对象并广播；TEL 只定义**来源/生成规则**；字段名/类型/presence/null 的 wire 权威=**REQ-UIAPI §2.4**（P0-008）；已裁定语义：paused/game 首帧省略、truck 恒有 {}、game 固定 string、posBearing 无位置省略、events 元素 schema 见 REQ-PLUG。
- **触发/前置**：10 Hz 定时器；每 tick 构建一次、JSON.stringify 一次、遍历 clients 发送。
- **错误/边界/降级**：构建依赖 tel 形状（缺 ch/events 会抛错，TEL-071）；route 相关字段依赖 NAV 内存态；无 HTTP /state。
- **平台差异**：无。
- **验收**：WP7 http-routes「state 全 null 组合+第二帧」、routing「完整字段」、job-delivery/job-extra/driving/dlc-timers 各字段断言。
- **依据**：SRV:2297-2353；UIAPI §2.4。

### REQ-TEL-056 ch/truck/game/events 透传规则（无裁剪）

- **行为**：state.ch=tel.ch（原样对象、无白名单/裁剪/换算/重命名）；state.truck=tel.cfg.truck ?? {}（整对象；无 truck 配置→{}，**恒有**）；state.game=tel.game（**固定 string**，首帧省略）；state.events=tel.events.slice(-5)（最近 5 条原样，元素 schema 权威=REQ-PLUG §2.3/REQ-PLUG-026）。其它 cfg id 不进入 state。
- **触发/前置**：10 Hz state。
- **错误/边界/降级**：ch/truck 无大小限制（TEL-CLEANUP-05）；events 数组必须存在（插件契约）；game/paused 首帧前省略。
- **平台差异**：无。
- **验收**：WP7 routing「ch/truck/game 透传断言、events 6→5」、http-routes（ch 对象存在）；UIAPI 的 @pending（ch/truck/game/events 来源）由本条回答。
- **依据**：SRV:610-617,2302-2305,2335；UIAPI §2.4。

### REQ-TEL-057 null/省略语义与字段一致性

- **行为**：派生无数据→显式 null（字段存在）；passthrough 因 tel 属性 undefined→JSON.stringify 省略该字段；**posBearing 例外：无位置时按 ADR-006 省略（不得输出 null）**；两者 dashboard 都必须容忍（UIAPI §0.3；wire 权威=UIAPI §2.4）。一致性：nav 非 null 当且仅当 routeProgress+route 同时存在；job/timing 独立；damage 与 wear、fuelPct 与 capacity/fuel 一一对应。
- **触发/前置**：10 Hz state。
- **错误/边界/降级**：route 两次 tick 间变化可能导致同帧 route/nav 代际不一致（@pending-app-server，UIAPI-103）；here 依赖 connected/paused/speed。
- **平台差异**：无。
- **验收**：WP7 routing「无 cap/wear/position→null 组合、有值组合」、http-routes「首状态全 null 组合」、job-extra「missing timing」。
- **依据**：SRV:2297-2353；UIAPI §0.3/§2.4。

### REQ-TEL-058 hello/事件消息与 state 的关系

- **行为**：每连接首帧 hello 只含 {type:'hello',settings,route,suggestion}（无遥测/connected）；随后 10 Hz state、每帧 pos、事件消息（route/suggestion/arrived/say/refuel/mapdata/settings）。state 是遥测的唯一 10 Hz 载体；hello 不重复遥测。
- **触发/前置**：WS 连接建立/事件。
- **错误/边界/降级**：hello 的 route/suggestion 为当前内存态（可能旧/空）；连接建立到首个 state ≤100 ms。
- **平台差异**：无。
- **验收**：WP7 http-routes「hello 内容与首 state」；语义细节属 UIAPI-102。
- **依据**：SRV:2832-2845,2297-2353；UIAPI-102/116。

### REQ-TEL-059 无 HTTP /state；/api/connect 状态外露

- **行为**：server 不提供 HTTP /state；连接状态仅通过 WS state.connected 与 GET /api/connect 的 plugin:boolean 外露；GET /api/meta 只含地图 bounds/mapMPerGameM/laneM，不含遥测。插件自己的 GET /state（25555）不属于 server 契约，server 不消费。
- **触发/前置**：运行期/HTTP 请求。
- **错误/边界/降级**：客户端若按插件文档请求 server /state 会命中静态 404/兜底（非 JSON 契约）。
- **平台差异**：无。
- **验收**：WP7 http-routes「/api/meta 与 /api/connect」；无 server /state 测试（无实现）。
- **依据**：SRV:2496-2560；PLUG §2.6；UIAPI-001/002。


### REQ-TEL-060 dashboard press 转发

- **行为**：dashboard WS 收到 {press: string, hold?: number}：仅当 pluginWs.readyState===OPEN 时发送到插件 WS；hold=Math.max(0,Math.min(6000,Number(hold) 为假值按 0))；press=String(press)；hold>0 发 {press,hold}，否则 {press}（省略 hold）；不等待响应、不回 ack、不排队。
- **触发/前置**：任意 dashboard 连接；插件在线。
- **错误/边界/降级**：插件断开→静默丢弃（无错误回包）；非法 JSON/无 press→忽略；未知 mix 照常转发（插件忽略，REQ-PLUG-034）；不校验 53 mix 名单。
- **平台差异**：无。
- **验收**：WP7 controls「forwards raw dashboard button presses with the hold clamp」、http-routes「forwards dashboard presses to the plugin and clamps hold times」。
- **依据**：SRV:2741-2743,2843-2857；PLUG §2.5.4；UIAPI-113。

### REQ-TEL-061 action:engine 状态机

- **行为**：engineSwitch(want)：engineBusy 防重入；目标=want ?? (engineRunning?'off':'on')。OFF：引擎运行→press engine；2 s 后仍运行→press engineelect 再等 2 s。ON：已运行→返回；电门关→press engineelect 等电门开（1.5 s）再 sleep 400 ms；press engine hold=700 等运行（4 s）；失败→press ignitionstrt hold=1500 等运行（4 s）。结束记录日志（engine off/running + electrics）。
- **触发/前置**：dashboard {action:'engine',want?}；依赖遥测 engine/electric enabled。
- **错误/边界/降级**：插件断开/无遥测→各 waitFor 超时后结束（无错误回包）；engineBusy 期间的并发请求直接丢弃；游戏 paused 时按键可能无效（等待超时）。
- **平台差异**：无。
- **验收**：WP7 controls「switches the engine off, falling back to the electrics key」「starts the engine: electrics, starter and the ignition fallback」「toggles the engine when no target is given」「stopped the engine with the electrics already off and logs it」。
- **依据**：SRV:2751-2793,2859-2863；UIAPI-114。

### REQ-TEL-062 action:refuel 状态机

- **行为**：refuelFull()：已有会话→置 stop=true（停止）并返回；否则开启会话并广播 refuel{active:true}。若引擎运行→engineSwitch('off')+sleep 500；cap=Number(cfg.truck['fuel.capacity'])||0；循环（每轮：pressPlugin('activate',1500)→sleep 500→读 fuel）：油量涨>0.005 L 记 lastRise；cap>0 且 fuel≥cap*0.995→满，break；距 lastRise 超 6 s（前 6 s）/3.5 s→break；abs(speed)>1→break；总时长≥240000 ms→break。结束广播 refuel{active:false,pct:fuelPct()} 并清会话。
- **触发/前置**：dashboard {action:'refuel'}（无其它字段）；可重复发送=停止。
- **错误/边界/降级**：无插件/无遥测→循环空转后结束（仍广播结束帧）；cap 未知→仅靠油量上升/停涨判据；不校验车辆是否在加油站；不校验暂停。
- **平台差异**：无。
- **验收**：WP7 controls「refuels to full with held Enter presses and reports progress」「stops refuelling when the driver taps again」「stops refuelling when the truck drives off」「refuels without a known tank capacity and stops when not filling」、dlc-timers「6 s/3.5 s grace」「4 minute limit」。
- **依据**：SRV:2791-2830,2865-2866；UIAPI-115/112。

### REQ-TEL-063 输入命令降级（无插件/无 ack/超时）

- **行为**：插件 WS 非 OPEN 时：press 静默丢弃；engine 动作按超时结束；refuel 启动后按循环判据结束（可能立即因油量不涨结束），仍广播 refuel 结束。所有 dashboard 入站命令都没有成功/失败回包或消息 id；客户端只能通过后续 state（engine.enabled 等）间接观察。
- **触发/前置**：插件离线/断线/无遥测。
- **错误/边界/降级**：无重试/排队/持久化；插件重连后不补发历史命令；多客户端并发命令按事件循环顺序执行（engine 有防重入，refuel 单例）。
- **平台差异**：无。
- **验收**：WP7 bootstrap-defaults/game-docs-default（无插件启动）；WP7 controls 部分用例（插件在线）；插件离线下的命令行为无直接测试（TBD-TEL-063a）。
- **依据**：SRV:2741-2743,2757-2830,2844-2866；UIAPI-118/113@pending。

### REQ-TEL-064 输入信任与净化

- **行为**：入站 dashboard 消息经过：JSON.parse try/catch；press 仅做 String() 强转；hold 做 Number()||0 后 clamp 0..6000；action 只识别 engine/refuel；未知字段/消息忽略。server 不校验 mix 名单、不限制消息频率、不鉴权（UIAPI-131 LAN 无鉴权）。
- **触发/前置**：任意已连接 dashboard 客户端。
- **错误/边界/降级**：恶意客户端可高频 press/action（无速率限制）→可向插件发送大量输入（插件会处理）；不能注入任意 JSON 结构（字段被挑选）；不能控制插件其它消息。
- **平台差异**：无。
- **验收**：WP7 http-routes「tolerates malformed request bodies and WebSocket frames」「forwards dashboard presses…」（非法输入用例）；速率/鉴权属 UIAPI-131/NFR。
- **依据**：SRV:2844-2866；UIAPI-113/131。

### REQ-TEL-070 malformed JSON 帧容错

- **行为**：入站插件帧 JSON.parse 失败（截断/非 JSON/空串）→整个 try/catch 忽略，tel 与所有派生状态保持上一帧；后续合法帧正常处理。
- **触发/前置**：插件发送异常帧（崩溃中/版本错/编码错误）。
- **错误/边界/降级**：无日志/无计数（不可观测）；若异常帧是“部分 JSON”仍整体丢弃（全量帧契约下安全）。
- **平台差异**：无。
- **验收**：WP7 dlc-timers「ignores malformed plugin frames and keeps the last telemetry」（3 种畸形帧 + 后续合法帧恢复）；WP7R 未覆盖“合法 JSON 但形状错”（TEL-071）。
- **依据**：SRV:628-636；PLUG §2.3。

### REQ-TEL-071 合法 JSON 异常形状的健壮性（风险）

- **行为（当前实现）**：tel 被整体替换后不做补全；若帧缺少 ch/cfg/events 或类型异常：onTelemetry 内部分访问可能抛错并被该帧 catch 吞掉；但 10 Hz 定时器的 snapshot() 不在 try/catch 内（tel.ch/tel.events 直接访问），可能抛 TypeError → Node 进程退出（无 uncaughtException/unhandledRejection handler）。
- **触发/前置**：插件 bug/第三方伪造/协议版本不匹配。
- **错误/边界/降级**：可能表现为 server 崩溃（需 app-server 实测确认可达路径与最小复现帧）；当前 P1 测试未覆盖。
- **平台差异**：无。
- **验收**：@pending-app-server；建议 WP7 用 sendRaw('{"foo":1}') / '{"ch":null,"events":null}' 实测并决定修复（TEL-CLEANUP-01）与 P3 断言。
- **依据**：SRV:628-636,2335,2356,2297-2353；无 process handler（grep）。

### REQ-TEL-072 重连策略与重连风暴

- **行为**：close 后固定 2000 ms 重连；无指数退避/抖动/最大次数；连接失败（error 事件）静默，等 close 再 2 s；同一时刻仅一个 pluginWs 实例。
- **触发/前置**：插件离线/崩溃/端口被占。
- **错误/边界/降级**：长期离线时每 2 s 一次连接尝试（本地端口，代价低）；插件恢复后自动连接；重连成功不重置 tel（旧值保留至首帧）。
- **平台差异**：无。
- **验收**：P1 无直接测试（TBD-TEL-072a）；属 TEL-CLEANUP-04 候选。
- **依据**：SRV:621-646。

### REQ-TEL-073 入站帧大小/资源上限

- **行为**：server 未显式设置 ws 服务器 maxPayload（使用 ws 库默认值 100 MiB）；无应用层帧大小/解析深度上限；JSON.parse 在事件循环内同步执行。dashboard 入站消息同样无显式大小限制。
- **触发/前置**：异常/恶意本地进程或插件。
- **错误/边界/降级**：大帧→内存/CPU 峰值/延迟；超默认上限→ws 断连（库行为）；无度量。
- **平台差异**：无。
- **验收**：P1 无（TBD-TEL-073a）；TEL-CLEANUP-03。
- **依据**：SRV:2832,2844；PLUG §2.5（插件侧入站 4 KiB 限制只作用于插件自己的客户端解析，不限制 server 入站）。

### REQ-TEL-074 插件 stall / 无 watchdog

- **行为**：只要 WS 未 close，pluginConnected 保持 true；若插件进程存活但停止发帧（stall），tel 保持最后值，state 继续广播，pos 停止；无心跳/超时检测；dashboard 无法区分“实时”与“冻结”。
- **触发/前置**：插件线程卡死/游戏暂停后插件停发（正常暂停可能仍发帧）。
- **错误/边界/降级**：stale 数据可能被 dashboard 展示为实时；无告警/日志。
- **平台差异**：无。
- **验收**：P1 无（TBD-TEL-074a）；TEL-CLEANUP-02。
- **依据**：SRV:617-646,2297-2353。

### REQ-TEL-075 性能/带宽预算

- **行为**：稳态负载 = 插件帧 ~60 Hz ×（JSON.parse+onTelemetry+pos 小帧）+ 10 Hz ×（state 构建 + JSON.stringify + 每客户端 send）。state 大小为 ch+固定派生字段（典型数 KB；ch 无裁剪时随插件负载增长）；pos 为极小对象。
- **触发/前置**：常规驾驶/多 dashboard 客户端。
- **错误/边界/降级**：无节流/压缩/合并；客户端数线性增加广播成本；无指标统计；入站 telemetry 频率由插件决定（连接数 1）。
- **平台差异**：无。
- **验收**：WP7 用例在真实 map 上稳定运行（每个测试文件 <60 s）；无性能基准（NFR 域 P6）。
- **依据**：SRV:2297-2370,2289-2295；WP7R。

### REQ-TEL-076 安全/信任边界

- **行为**：插件 WS 仅连接 127.0.0.1（PLUG §2.6 环回）；server 信任插件数据（不做来源校验/签名/鉴权）；dashboard WS/HTTP 绑定 0.0.0.0 且无鉴权（UIAPI-131），局域网任意客户端可读遥测、发 press/action；server 侧输入只做类型/范围净化（TEL-064）。
- **触发/前置**：局域网环境。
- **错误/边界/降级**：遥测数据（含位置/任务）暴露给同网段；press/action 可被滥用（无速率限制）；属产品安全模型（UIAPI-131），TEL 记录 ingest 侧信任假设。
- **平台差异**：无。
- **验收**：WP7 网络/连接用例（无鉴权行为）；安全测试属 NFR/P6。
- **依据**：SRV:66,2832-2834,2844-2866；UIAPI-131；PLUG §2.6。

### REQ-TEL-077 日志/可观测性

- **行为**：TEL 相关日志（console/log 文件）：connected to game plugin、game plugin disconnected、reached stop、arrived at、off route recalculating、job destination not routable、suggest fuel/rest/service、refuel done、engine on/off 结果等；无结构化指标（帧率/丢帧/解析失败/延迟/客户端数）。
- **触发/前置**：运行期。
- **错误/边界/降级**：日志为人类可读、无级别/无采样；解析失败完全无日志（TEL-070）。
- **平台差异**：无。
- **验收**：WP7 controls（engine 日志）、suggestions/job-delivery（日志文本）；指标需求见 REQ-NFR-OBS。
- **依据**：SRV:73-74,624-639,2228,2249,2273,2017,1761-1780,2825,2783；WP7R 缺陷 2/4。

### REQ-TEL-080 与 REQ-PLUG 的边界

- **行为**：TEL 消费 PLUG 定义的 43 channel/JSON 精度/state 结构/WS 帧；不重复校验/不重定义语义；PLUG 的字段缺失/新增由 TEL 按容错处理（TEL-003）。插件侧版本差异（REQ-BUG-2 的新字段）在 TEL 层以“缺失即省略/降级”处理。
- **触发/前置**：跨域契约。
- **错误/边界/降级**：PLUG 变更字段语义（如 channel 单位）必须同步 TEL 消费表；PLUG 的 manifest 不提供版本号（TEL-008）。
- **平台差异**：无。
- **验收**：WP9 harness（PLUG 契约）+ WP7 server 测试（消费）；映射见 TRACEABILITY-TEL §3。
- **依据**：PLUG §1.3/§2.3/§2.5；SRV:610-665。

### REQ-TEL-081 与 REQ-UIAPI 的边界（含 @pending 答复）

- **行为**：UIAPI 拥有对外消息/HTTP 线格式（wire 唯一权威：state/pos 字段 presence/type/null=UIAPI §2.4；settings schema/默认值=UIAPI §2.2；server ready 行=REQ-LAUNCH/ADR-013）；events 元素 schema 权威=REQ-PLUG §2.3/REQ-PLUG-026。TEL 只提供数据来源与生成规则。TEL 对 UIAPI 的 @pending 答复（已定稿）：state.ch=插件 ch 原样（无裁剪）；state.truck=cfg.truck ?? {}（恒有）；state.game=插件 game 字符串（首帧省略）；state.events=插件 events 最近 5 条原样（元素 schema 见 PLUG）；state.connected=WS open；paused=插件 paused 透传；pos 频率=插件帧且去重；pos.b/state.posBearing 按 ADR-006；无 server HTTP /state。
- **触发/前置**：P2 接口对齐。
- **错误/边界/降级**：字段命名/类型冲突以 UIAPI 为准；TEL 的“空值/省略”语义须与 UIAPI §0.3 一致。
- **平台差异**：无。
- **验收**：WP7 http-routes/routing/job-* 与 WP8 对 state/pos 的消费测试；UIAPI 文档已引用 TEL @pending。
- **依据**：UIAPI §2.4/§2.7/§0.3；SRV:2297-2353,2354-2368。

### REQ-TEL-082 与 REQ-NAV/SUG 的边界

- **行为**：NAV 拥有路线生成/进度/tripPlan/restPlan/语音/到达与偏航判定算法；TEL 提供位置/速度/时间/ETA 校准输入（truckState/truckLngLat/deliveryTiming/etaCal）与门控条件。建议选择算法目前在 SRV（checkNeeds，REQ-UIAPI-136 记录）；若 P2 建 REQ-SUG，需迁移该算法并把 TEL 输入契约保留。
- **触发/前置**：跨域。
- **错误/边界/降级**：TEL 只保证输入单位/空值；NAV 变更输入需求须同步 §2.2/§5。
- **平台差异**：无。
- **验收**：WP7 driving/voice/job-delivery/suggestions/routing 用例（NAV）；TEL 输入断言见本文件 REQ-033/035/037/039/046/048/049。
- **依据**：NAV；UIAPI-136；SRV:2014-2285。

### REQ-TEL-083 REQ-BUG-2 bearing 接口位（ADR-006 定稿）

- **行为（ADR-006 定稿）**：pos 消息在 {p,h,v} 基础上**新增 b（必填）**：真北 bearing（度，[0,360)，2 位小数）；b = gridHeading + γ，gridHeading 为插件原始格网 heading（rot0 0..1 × 360°），γ = n·(lng − lng0)°，ATS n=0.6304776973154274、lng0=−96；ETS2 n=0.785270637178798、lng0=15（按 game id 选择）。**h 保留旧格网语义不变**（0..1，旧客户端兼容；新客户端不再用 h）。state 消息新增 **posBearing（同 b 值）**；无位置/不可计算时**省略该字段，不输出 null**。TEL 提供原始 pos/rot0 作为计算输入，并在 pos/state 两处插入。
- **触发/前置**：每插件帧 pos（无 placement 不发 pos）；10 Hz state（有位置且可计算时写 posBearing）。
- **错误/边界/降级**：无位置→不发 pos/不写 posBearing；bearing 计算异常→省略字段（不写 null）；旧插件（无 b）→字段缺失（非本契约版本）；h 行为不变。
- **平台差异**：无（γ 公式与常量见 ADR-006/REQ-BUG-2；ATS/ETS2 参数按 game id）。
- **验收**：P3 TBD-TEL-083a（pos.b 必填/范围/2 位小数/与 h 关系）、083b（state.posBearing 与 pos.b 一致、无位置省略、≤1 个 state 周期滞后）；P5 BUG-2 357 直行样本残差（ADR-006：修正后 0.009°±0.325°）+ 客户端对齐。
- **依据**：ADR-006；REQ-BUG-2-03/04/06；REQ-UIAPI-120；SRV:2354-2368,2297-2353；GLOSS §3。
- **验收**：P1 无（@pending）；P3 TBD-TEL-083a（pos.b 存在/范围/精度）、083b（state.posBearing 一致性与缺失）、P5 BUG-2 样本残差 + 客户端对齐。
- **依据**：BUG REQ-BUG-2-03/04/06；SRV:2354-2368,2297-2353；GLOSS §3。

### REQ-TEL-084 与 REQ-MAP/PARSER/PLAT 的边界

- **行为**：TEL 使用 map/parser 产出的 countries/cities（tzAt）、companies/cities（jobInfo/placeHere）、prefabDescriptions（站点表）、graph（routeProgress/NAV）；使用 PLAT/LAUNCH 提供的环境变量与用户目录；不定义这些数据格式（归各自域）。
- **触发/前置**：server 启动装载地图/配置。
- **错误/边界/降级**：地图数据缺失/旧版本→server 启动失败或字段 null（属 MAP/PARSER 契约）；TEL 不兜底地图。
- **平台差异**：路径/环境变量由 PLAT 定义。
- **验收**：WP7 synthetic-map（合成地图）、game-docs-default（环境缺省）；TEL 侧断言见 driving/job-delivery/suggestions。
- **依据**：SRV:56-65,309-358,1889-1942；REQ-MAP/PARSER/PLAT。

### REQ-TEL-085 与 REQ-NFR 的边界

- **行为**：TEL 提供 ingest 负载特征供 NFR 定义指标/预算：插件 ~60 Hz + state 10 Hz × 客户端数 + 事件消息；入站无大小上限、无 watchdog、无结构化指标；安全模型为“本机插件可信 + 局域网 dashboard 无鉴权”。
- **触发/前置**：NFR 需求编写/P6 性能与安全。
- **错误/边界/降级**：NFR 若规定帧率/延迟/内存/可观测指标，TEL 实现需满足；当前实现无这些保证（记录为风险）。
- **平台差异**：无。
- **验收**：P6 性能基准/安全测试（NFR 域）；TEL 侧证据为 WP7R/WP7 测试。
- **依据**：SRV 全文；WP7R；REQ-NFR。

### REQ-TEL-CLEANUP-01 无 schema 校验（合法 JSON 异常形状崩溃风险）

- **现状**：tel 整体替换后无补全；缺 ch/events 或类型错时，10 Hz snapshot 可能抛未捕获 TypeError（见 TEL-071 @pending-app-server 确认）。
- **影响**：插件 bug/协议不匹配可导致 server 进程退出，dashboard 全断。
- **建议**：帧进入时做最小 schema 校验/补全（ch/cfg/events 默认空容器、字段类型检查）或 snapshot 内 try/catch；P2 决策后形成正式 REQ。

### REQ-TEL-CLEANUP-02 无 watchdog（stall 不可检测）

- **现状**：WS 未 close 即 connected=true；无帧到达超时/心跳；stale 数据被当作实时展示。
- **影响**：插件卡死时用户看到冻结数据且界面显示“已连接”。
- **建议**：增加帧超时（如 >2 s 无帧→stale 标记/connected 降级）或插件心跳；需 UIAPI 协同（新增字段）。

### REQ-TEL-CLEANUP-03 无入站帧大小上限

- **现状**：ws 服务器未设置 maxPayload（默认 100 MiB），JSON.parse 同步于事件循环；dashboard 入站同样无上限。
- **影响**：本地异常/恶意输入可造成内存/CPU 峰值与延迟。
- **建议**：显式 maxPayload（如 2 MiB）并对超限帧断开+日志；NFR 定义。

### REQ-TEL-CLEANUP-04 重连固定 2 s 无退避/抖动

- **现状**：固定 2000 ms 无限重试，无退避/抖动/最大次数/告警。
- **影响**：长期离线时持续尝试（本地端口代价低）；无告警可观测。
- **建议**：指数退避（上限如 10 s）+ 首次/恢复日志；NFR 可观测。

### REQ-TEL-CLEANUP-05 ch/truck 全量透传（无裁剪/白名单）

- **现状**：state.ch 原样透传全部插件 channel（含未使用 26 项与未来新增项）；state.truck 透传整个 truck 配置。
- **影响**：10 Hz 广播带宽随插件数据增长；未知数据进入前端（UIAPI 客户端需忽略未知）。
- **建议**：P2 决策是否白名单裁剪（会改变 UIAPI 契约，需与 REQ-WEB/UIAPI 协同）；当前行为是契约，不得单方面改。

### REQ-TEL-CLEANUP-06 无协议/版本协商

- **现状**：无握手/版本/能力交换；仅 state.game 字符串（未解析）。
- **影响**：插件与 server 版本不匹配时静默降级/字段缺失；REQ-BUG-2 新字段无兼容协商。
- **建议**：插件 state 增加 protocolVersion/capabilities，server 校验并记录；P2/UIAPI/PLUG 协同。

### REQ-TEL-CLEANUP-07 无 ingest 指标/结构化日志

- **现状**：仅连接/业务事件 console 日志；无帧率/解析失败/延迟/丢帧/客户端数指标。
- **影响**：P5 回归与线上问题定位困难。
- **建议**：NFR-OBS 定义指标（帧率、parse errors、state 大小、广播耗时、重连次数）。

### REQ-TEL-CLEANUP-08 断线后 route/nav stale 语义未定

- **现状**：插件断线后 route/nav 保留旧值，state 继续广播（connected=false），无 stale 标记。
- **影响**：dashboard 可能按旧路线继续导航/ETA。
- **建议**：与 REQ-NAV/UIAPI-118 协同定义：断线后 route/nav 是否清空、标记 stale、或冻结；P2 决策后写入 REQ-UIAPI-118/REQ-TEL-005。


## 5. 算法/公式规格（P3/P4 必须逐公式实现）

### 5.1 fuelPct

```
fuelPct = (cfg.truck 且 cfg.truck['fuel.capacity'] truthy 且 ch['truck.fuel.amount'] != null)
          ? ch['truck.fuel.amount'] / cfg.truck['fuel.capacity'] * 100
          : null
```
- 不取整；无容量/无油量→null；0 油量→0。
- 验收：WP7 routing「40%（120/300）」「无 cap→null」。

### 5.2 damageInfo

```
MAP = { 'truck.wear.engine':'engine', 'truck.wear.transmission':'transmission',
        'truck.wear.cabin':'body', 'truck.wear.chassis':'chassis', 'truck.wear.wheels':'wheels' }
parts = {}
for (ch, name) in MAP declaration order:          // engine→transmission→body→chassis→wheels
   if typeof tel.ch[ch] === 'number': parts[name] = round(tel.ch[ch]*1000)/10
if parts empty: return null
worst/max = reduce over entries: 仅当候选 > 当前 max 才替换（并列保持先出现的键）
return { parts, worst, max }
```
- 百分比 1 位小数；不 clamp；并列 max 时 worst=映射顺序第一个。
- 验收：WP7 routing（25/engine）、job-extra（90/body）。

### 5.3 jobInfo / jobKey

```
j = (cfg.car_job 且 Object.keys(cfg.car_job).length > 0) ? cfg.car_job : cfg.job
if (!j 或 !Object.keys(j).length) return null
jobInfo = {
  cargo: j['cargo'] ?? j['cargo.id'],
  from: (j['source.company'] ?? '') + ', ' + (j['source.city'] ?? ''),
  to: (j['destination.company'] ?? companyNames.get(j['destination.company.id']) ?? j['destination.company.id'])
      + ', ' + (j['destination.city'] ?? destCity?.name ?? ''),
  income: j['income'],
  plannedKm: j['planned_distance.km'],
  cargoDamage: typeof ch['job.cargo.damage'] === 'number'
               ? round(ch['job.cargo.damage']*1000)/10 : null,
  cargoMass: j['cargo.mass'],
  deliveryTime: j['delivery.time'],
  market: j['job.market'] ?? j['car_job.market'],
  special: j['is.special.job'],
  companyId: j['destination.company.id'],
  cityId: j['destination.city.id'],
  sourceCompanyId: j['source.company.id'],
  sourceCityId: j['source.city.id'],
}
jobKey = companyId + '@' + cityId + '@' + deliveryTime
```
- destCity 来自地图 cities 表；名称解析失败回退 token；字段缺失为 undefined（JSON 输出省略）。
- 验收：WP7 job-delivery（字段逐一）、job-extra（market fallback）。

### 5.4 deliveryTiming

```
j = jobInfo(); now = ch['game.time']
if (!j 或 typeof j.deliveryTime !== 'number' 或 typeof now !== 'number') return null
due = j.deliveryTime; dueIn = due - now
navTime = ch['truck.navigation.time']; navDist = ch['truck.navigation.distance']
plan = tripPlan(); ownStops = !!plan && plan.stops.length > 1
if (!ownStops && typeof navTime === 'number' && navTime > 0
    && typeof navDist === 'number' && navDist > 0):
    eta = navTime / 60; etaSource = 'game'
else if (plan && (route.destination.kind === 'job'
                  || (jobDest && route.destination.nodeUid === jobDest.nodeUid))):
    eta = plan.totalMin; etaSource = 'dashlink'
else eta = null; etaSource = null
windowHours = Number(settings.delivery.windowHours) || 0
manual = earliestByJob[jobKey]            // job-windows.json map，无则 null
earliest = manual ?? (windowHours > 0 ? due - windowHours*60 : null)
earliestGuessed = manual == null && earliest != null
arrival = eta != null ? now + eta : null
here = placement ? tzAt(pos[0],pos[2]) : tzAt(0,0)
dest = 目的地公司坐标的 tzAt(...)（找不到公司坐标时 = here）
spare = eta != null ? dueIn - eta : null
early = (earliest != null && arrival != null && arrival < earliest) ? earliest - arrival : null
return { now, due, dueIn, eta, etaSource, earliest, earliestGuessed,
         tz: { here:{shift:here.offset-BASE_TZ_MIN, abbr:here.abbr},
               dest:{shift:dest.offset-BASE_TZ_MIN, abbr:dest.abbr} },
         spare, early }
```
- 全部游戏分钟；etaSource='game' 仅在直送且游戏 GPS 有效时。
- 验收：WP7 job-delivery（game GPS/猜测窗口/手动窗口/spare/early/tz）、job-extra（缺数据/null）、driving（时区）。

### 5.5 clockTz / tzAt

```
clockTz = placement ? { shift: tzAt(pos[0],pos[2]).offset - BASE_TZ_MIN,
                        abbr: tzAt(pos[0],pos[2]).abbr } : null

tzAt(x,y):
  nearest = argmin over cities of hypot(city.x-x, city.y-y)
  country = countryByToken[nearest.state]
  tz = country.timeZone ?? BASE_TZ_MIN
  for sec in country.secondaryTimeZones ?? []:
      if x in [sec.extent[0],sec.extent[2]] 且 y in [sec.extent[1],sec.extent[3]]: tz = sec.timeZone
  name = country.timeZoneName ?? ''
  abbr = (name 匹配 mst|mdt 且 tz == country.timeZone) ? 'MT'
         : TZ_ABBR[tz] ?? ('UTC' + tz/60)
  return { offset: tz, abbr }
```
- 验收：WP7 driving（AZ/NV/二级时区）、job-delivery（tz.here/dest）。

### 5.6 truckState / truckLngLat

```
truckState() = placement ? {
  position: { X: pos[0], Y: pos[1], Z: pos[2] },
  orientation: { heading: rot[0], pitch: rot[1], roll: rot[2] },
  speed: { value: ch['truck.speed'] ?? 0 },
} : null

truckLngLat() = placement ? toLngLat(pos[0], pos[2]) : null    // WGS84 [lng,lat]
```
- 验收：WP7 routing（无 speed→0、lngLat 精度）。

### 5.7 onJobChange

```
key = jobInfo ? companyId + '@' + cityId : ''
if key === lastJobKey: return
lastJobKey = key; jobRouteOff = false
if (!jobInfo): jobDest = null; void replan(); return
company = tsMapData.companies.find(token==companyId && cityToken==cityId && graph.has(nodeUid))
if (!company): log('job destination not routable', key); jobDest = null; return
jobDest = { id:'job', kind:'job', name: jobInfo.to, nodeUid: company.nodeUid,
            lngLat: toLngLat(company.x, company.y) }
void replan()
```
- 验收：WP7 job-delivery「handles job updates…」。

### 5.8 placeHere 条件

```
if (!settings.actionPrompt.enabled || !pluginConnected || tel.paused) return null
if (!placement || abs(ch['truck.speed'] ?? 0) > 1.5) return null
x,y = pos[0], pos[2]
best = argmin over spots（预生成：company/fuel/service/sleep，半径 30/12/20/20 m）
       where hypot(spot.x-x, spot.y-y) <= radius(kind) && guardOk(spot.dlcGuard)
if (!best) return null
company: name=公司名+城市名; action=Deliver cargo/Load cargo/Company（按 job 目的地/装货点）;
         needEngineOff=false; engineOn=!!engine.enabled; jobPlace=isDest||isSource
其它: kind= sleep→rest / fuel / service; name=最近 service area 名或兜底名;
      action=Refuel/Repair/Sleep; needEngineOff = (kind !== 'service'); engineOn; jobPlace=false
```
- 验收：WP7 suggestions/needs-extra。

### 5.9 jobProgress / tripProgress

```
jobProgress(prog):
  j = jobInfo(); if (!j?.plannedKm) return null
  planned = j.plannedKm * 1000
  if (route && prog && route.destination.kind === 'job') left = prog.remaining * MAP_SCALE
  else if (typeof ch['truck.navigation.distance'] === 'number'
           && ch['truck.navigation.distance'] > 0) left = ch['truck.navigation.distance']
  else return null
  return { value: clamp(1 - left/planned, 0, 1), leftM: left, plannedM: planned }

tripProgress(prog):
  if (!route) return null
  id = route.destination.id + '|' + route.destination.name
  if (!tripStart || tripStart.finalId !== id) tripStart = { finalId:id, total: prog.remaining }
  tripStart.total = max(tripStart.total, prog.remaining)
  return tripStart.total > 0 ? clamp(1 - prog.remaining/tripStart.total, 0, 1) : 1
```
- 验收：WP7 job-delivery/dlc-timers/driving。

### 5.10 pos 发送与帧管线

```
onMessage(data):
  try:
    tel = JSON.parse(String(data))
    onTelemetry()
    sendPosition()
  catch: ignore

sendPosition():
  if (!placement || clients.size === 0) return
  lngLat = toLngLat(pos[0], pos[2])
  key = lngLat[0] + ',' + lngLat[1] + ',' + rot[0]
  if key === lastPosKey: return
  lastPosKey = key
  broadcast({ type:'pos', p: lngLat, h: rot[0], v: ch['truck.speed'] ?? 0 })
```
- 验收：WP7 routing（pos p/h/v；去重语义 TBD-TEL-046a）。

### 5.11 action:engine 状态机

```
engineSwitch(want):
  if engineBusy: return
  engineBusy = true
  target = want ?? (engineRunning ? 'off' : 'on')
  if target == 'off':
      if (!engineRunning) return
      pressPlugin('engine')
      if (!waitFor(!engineRunning, 2000)) { pressPlugin('engineelect'); waitFor(!engineRunning, 2000) }
  else:
      if (engineRunning) return
      if (!electricsOn) { pressPlugin('engineelect'); waitFor(electricsOn, 1500); sleep(400) }
      pressPlugin('engine', 700)
      if (!waitFor(engineRunning, 4000)) { pressPlugin('ignitionstrt', 1500); waitFor(engineRunning, 4000) }
  log(engine 结果 + electrics 状态)
  finally engineBusy = false
```
- 验收：WP7 controls 4 个 engine 用例。

### 5.12 action:refuel 状态机

```
refuelFull():
  if (refuelState) { refuelState.stop = true; return }
  st = { stop:false }; refuelState = st
  broadcast({ type:'refuel', active:true })
  try:
    if (engineRunning) { await engineSwitch('off'); await sleep(500) }
    cap = Number(cfg.truck?.['fuel.capacity']) || 0
    lastFuel = fuel(); lastRise = now; t0 = now
    while (!st.stop && now-t0 < 240000):
       pressPlugin('activate', 1500); await sleep(500)
       f = fuel(); if (f > lastFuel + 0.005) { lastFuel=f; lastRise=now }
       if (cap && f >= cap*0.995) break
       if (now-lastRise > (now-t0 < 6000 ? 6000 : 3500)) break
       if (abs(ch['truck.speed'] ?? 0) > 1) break
    log(refuel done ...)
  finally:
    refuelState = null
    broadcast({ type:'refuel', active:false, pct: fuelPct() })
```
- 验收：WP7 controls 4 个 refuel 用例 + dlc-timers 2 个计时用例。

---

## 6. 依据与源码/测试索引

| 主题 | 源码/文档 | P1 测试 | 覆盖率/备注 |
|---|---|---|---|
| ingest/连接/重连 | SRV:66,610-646 | WP7 bootstrap-defaults、game-docs-default、http-routes | WP7（server.ts） |
| 每帧管线/onTelemetry | SRV:2214-2285 | WP7 routing/driving/job-delivery | WP7 |
| 43 channel 消费 | SRV:648-665,1133-1150,1329-1394,1566-1569,1747-1800,1860-1940,2161-2278,2386-2404,2808-2825 | WP7 routing/job-delivery/job-extra/dlc-timers/controls/suggestions | WP7 + PLUG §1.3 |
| 派生计算 | SRV §5 对应行 | WP7 各用例 | WP7 |
| state 快照 | SRV:2297-2353 | WP7 http-routes/routing/job-delivery/driving/dlc-timers | WP7 |
| pos | SRV:2354-2368 | WP7 routing（形状）、driving（位置驱动） | WP7 |
| 输入回传 | SRV:2741-2866 | WP7 controls、http-routes | WP7 |
| 插件数据源契约 | REQ-PLUG.md §1.3/§2.3/§2.5/§2.6 | WP9 harness（HARN#11-39,49-72,85-100） | WP9 行覆盖 100% |
| 对外线格式 | REQ-UIAPI.md §2.4/§2.7/§2.8 | WP7/WP8 | 跨域 |
| bearing（BUG-2） | REQ-BUG.md §REQ-BUG-2-03/04/06 | 无（待修复） | P5 |
| 单位/坐标 | GLOSSARY.md §2-§5 | 各测试断言 | 跨域 |
| 地图/时区/站点数据 | REQ-MAP/PARSER；WP7 synthetic-map | WP7 | 跨域 |
| 覆盖率现状 | WP7R（第 2 轮 lines 97.13%/branches 87.52%/functions 97.92%，未 PASS；第 3 轮进行中） | — | TEL 映射以最终轮为准 |

## 7. 未决问题（需 app-server 确认/跨域定稿）

| # | 问题 | 影响 | 建议 |
|---|---|---|---|
| Q1 | 合法 JSON 但形状异常（缺 ch/events/类型错）是否会使 10 Hz snapshot 抛未捕获异常并退出进程？最小复现帧？ | 决定 TEL-CLEANUP-01 的严重度与 P3 断言 | app-server 用 WP7 harness sendRaw 实测（如 '{"foo":1}'、'{"ch":null}'），给出结论后固化 REQ-TEL-071/CLEANUP-01 |
| Q2 | ~~state.game 类型/首帧是否省略~~ | **已关闭（P0-008）**：UIAPI §2.4 权威；game 固定 string、首帧省略、paused 首帧省略、truck 恒有 {} | 回写 UIAPI §2.4（UIAPI owner）；TEL 不再 pending |
| Q3 | ~~pos.b/posBearing 命名/精度/缺失表示~~ | **已关闭（ADR-006）**：pos.b 必填 2 位小数；posBearing 无位置省略、不输出 null；h 保留；见 REQ-TEL-083 | UIAPI-120 引用 ADR-006（UIAPI owner） |
| Q4 | ~~events 元素 schema 权威~~ | **已关闭（P1-020）**：权威=REQ-PLUG §2.3 + REQ-PLUG-026（id/time/attr，开放 attr）；TEL 原样透传不裁剪 | UIAPI §2.4 改引用（UIAPI owner） |
| Q5 | 插件断线后 route/nav 是否清空/标记 stale（UIAPI-118 @pending） | dashboard 导航行为 | REQ-NAV/UIAPI 决策；TEL-005/CLEANUP-08 |
| Q6 | 确认 server 无 HTTP /state（是否计划新增） | 客户端/调试 | app-server 确认；当前实现无 |
| Q7 | hello 是否需 protocolVersion/能力字段（UIAPI-102 @pending） | 版本协商 | UIAPI/PLUG 协同；TEL-CLEANUP-06 |
| Q8 | /api/connect.plugin 与 state.connected 语义是否一致（WS open） | 客户端连接页 | app-server 确认 |
| Q9 | jobInfo 可选字段用 undefined（JSON 省略）而非 null 是否符合客户端契约 | UIAPI/WEB | app-server/UIAPI 确认（TEL 按现状记录） |
| Q10 | 输入命令是否需要 ack/失败反馈（UIAPI-113/114/115 @pending） | dashboard 反馈 | UIAPI/app-server 决策；TEL-063 |
| Q11 | WP7 第 3 轮覆盖率最终数字与新增测试映射 | TRACEABILITY-TEL 的 P1 列 | app-server 完成第 3 轮后回填 |
| Q12 | server.ts 无 export/close()（WP7R 缺陷 1）是否在 P2 改为工厂/createServer | 未来 server 接口锚点（plugin.ts 无法引用具体符号） | P2 接口设计决策；TEL 的“未来 server 接口锚点”暂用现有 plugin.ts 的 ServerPluginClientPort/WebPressRelayPort |
| Q13 | 建议选择逻辑（checkNeeds）归 REQ-SUG 还是 REQ-UIAPI-136 | 域边界 | lead/P2 决定；TEL 只登记输入 |

## 8. 复跑/验收命令（P3/P5 交接）

```bash
# 1) WP7 server 集成测试（需要真实 map：~/Library/Application Support/ATS Co-Driver/map）
cd /Users/user_laptop/Workspace/ats-co-driver/src
npx vitest run packages/apps/codriver/tests/server            # 16 文件/60 用例（含 skipIf 守卫）
npx vitest run packages/apps/codriver/tests/server --coverage \
  --coverage.reportsDirectory=coverage-wp7
node scripts/coverage-gate.mjs --report-only \
  --coverage-file coverage-wp7/coverage-final.json --file src/packages/apps/codriver/server.ts

# 2) 插件侧数据源契约（43 channel/state/WS/press）的覆盖证据
cd /Users/user_laptop/Workspace/ats-co-driver
src/plugin/test/coverage.sh --clean --min-lines 100 --show-missed

# 3) P3（clean-room Go server）计划：
#    - 用 fake plugin WS 服务器广播 TEL 用例帧（43 channel/畸形/断线/暂停/重连）
#    - 用 fake dashboard 断言 state 10 Hz、pos 去重、输入 clamp/engine/refuel 状态机
#    - TBD-TEL-0xx 见 TRACEABILITY-TEL.md

# 4) P5 回归：真实插件日志/frames 回放 + REQ-BUG-2 样本（evidence/bug2-bearing-samples.json）
```

## 9. 维护规则

1. **字段级改动**：state/pos 字段名/类型/可空性以 REQ-UIAPI 为准；TEL 只改“生成规则/来源”时同步本文件 §2.7/§5 与 TRACEABILITY-TEL。
2. **插件契约变更**（REQ-PLUG channel/字段）：更新 §2.2/§2.3 消费矩阵与 TRACEABILITY-TEL §3。
3. **app-server 确认**：Q1-Q12 每项结论写入本文件对应 REQ（去掉 @pending 标注）并在 TRACEABILITY-TEL §5 记录关闭。
4. **WP7 测试变更**：任何 server 测试新增/重命名→更新 TRACEABILITY-TEL §1/§2。
5. **P3/P4**：Go 实现必须按 §5 公式与 §2 矩阵逐项实现；测试名含 REQ-TEL ID；接口锚点见 TRACEABILITY-TEL §4。
