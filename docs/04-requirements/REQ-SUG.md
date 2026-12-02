# REQ-SUG — 建议域（加油/休息/修理/Enter 动作提示/引擎与加油动作）需求（P2 草案）

| 项目 | 值 |
|---|---|
| 状态 | **P2 修订版 v0.2（2026-12-03，plugin agent）** — task-109 按 ADR-017 改写 SUG 单位链（display distance/display time）、关闭 Q2；原“待 app-server 确认”仅保留 Q1/Q3 |
| 依据 | 只读源码 `src/packages/apps/codriver/server.ts`（2901 行；建议/动作相关约 SB:1487-1860、1889-2000、2040-2060、2214-2285、2680-2725、2741-2866）+ P1-WP7 测试（suggestions/needs-extra/job-extra/job-delivery/controls/http-routes/driving，见 TRACEABILITY-SUG）+ `REQ-TEL`（阈值输入/遥测）、`REQ-UIAPI`（消息/HTTP/settings 线格式）、`REQ-NAV`（restPlan/tripPlan/route）、`REQ-MAP`（站点/设施数据）、`docs/refactor/reports/wp-7-app-server.md` |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go 实现者、P5 回归（真实游戏建议链路） |
| 约束 | P3/P4 只能依据 `04-requirements/` + `05-interfaces/` + 测试；本文件描述建议域**外部可观察行为/算法规格**；遥测输入在 REQ-TEL、线格式在 REQ-UIAPI、路线算法在 REQ-NAV（不重复） |
| 关联 | `REQ-TEL.md`（fuelPct/damage/rest/placeHere 输入与 Q1 崩溃风险）、`REQ-UIAPI.md`（suggestion/refuel/arrived/say 消息、/api/suggest、/api/suggestion/accept、/api/suggestion/dismiss、settings schema）、`REQ-NAV.md`（restPlan/tripPlan/deliveryTiming/route.onRoute/到达与偏航）、`REQ-MAP.md`（serviceAreas/facilities/prefabDescriptions/companies/DLC guard）、`REQ-WEB.md`（建议卡片/Enter 按钮交互）、`TRACEABILITY-SUG.md`（REQ↔测试↔接口↔P3 映射） |

**路径与术语缩写**（本文件其余部分使用）：

| 缩写 | 真实路径 / 含义 |
|---|---|
| SRV | `src/packages/apps/codriver/server.ts` |
| WP7 | `src/packages/apps/codriver/tests/server/`（P1-WP7 测试 + harness） |
| WP7R | `reports/wp-7-app-server.md`（覆盖率/缺陷/风险） |
| TEL | `REQ-TEL.md`（遥测输入：fuelPct/damageInfo/rest.stop/placeHere 输入/deliveryTiming） |
| UIAPI | `REQ-UIAPI.md`（WS/HTTP/settings 线格式） |
| NAV | `REQ-NAV.md`（restPlan/tripPlan/route/onRoute/到达/语音算法） |
| MAP | `REQ-MAP.md`（serviceAreas、facilities（gas_ico/parking_ico/service_ico…）、prefabDescriptions、companies、DLC guard） |
| WEB | `REQ-WEB.md`（dashboard 建议卡片/Enter 按钮交互） |
| GLOSS | `GLOSSARY.md`（ADR-017 单位链：game unit → map/physical metre；display distance/time；game minute） |
| SUG | 本域（建议/Enter 动作提示/引擎与加油动作） |
| TBD-SUG-xxx | 本文引入的 P3 计划测试 ID |
| @pending-app-server | 需 app-server（WP7 收尾）确认的字段/行为 |

---

## 0. 范围

### 0.1 覆盖范围（本域）

1. **设置与阈值**：settings.suggestions=off|ask|auto；fuel.enabled/thresholdPct/prefer；damage.enabled/thresholdPct；rest.enabled/thresholdMin/prefer/planOnRoute/useSpareTime/durationMin；actionPrompt.enabled；voice.suggestions/stops/output。
2. **需求检测**：每 5 s（插件帧驱动、节流）检查 fuel → damage → rest 的**优先级**；门控条件（suggestion 单实例、routing_busy、插件连接、paused、placeHere 抑制、按 kind 的 dismissedUntil、heading(kind) 已含该类停靠点）。
3. **候选生成与排序（bestStop）**：有路线时对“剩余路线 bbox + padding”内的站点按绕行估计排序取前 5、真实路由计算 detour（在首段上用 car→站→下一站 vs 原路段精确计算；其它用 2×off 估计）、score=detour+along·0.02；燃料可达性（fuel.range×0.85）与休息可达性（restIn−5 游戏分钟）过滤；无路线时最近 5 个真实路由按 duration 最短；设施偏好过滤；站点命名（服务区描述后缀）。
4. **Suggestion 对象**：id/kind/reason/stop{name,lngLat,facilities,distance,duration,detour?,detail?}/内部 nodeUid（不对外）；**单位（ADR-017）**：distance/duration/detour 均为 **display distance/display time**（physical metre/second × MAP_SCALE=20，仅标称显示；字段语义见 §2.4）；WS suggestion/hello.suggestion/POST /api/suggest 响应三种出口。
5. **生命周期与模式**：单实例建议；ask（广播等待接受）/auto（自动加入路线并广播 null）/off（不检查）；accept（waypoint+replan）/dismiss（15 min 静默+清空）；quietAfterStop（到达该 kind 站点后 30 min 静默）；hello 重发待处理建议；到达/过站对建议的影响。
6. **Route-aware 休息建议**：消费 NAV 的 restPlan（required/spare/wait）构造建议（reason/detail/stop 字段/坐标/detour=0/duration=etaMin×60）；无 plan 时回退 bestStop 的 rest（reason “Rest needed in …”）。
7. **Enter 动作提示（action prompt，即任务卡所称“上车点”）**：启动时从 prefabDescriptions 生成公司/泵/服务区/停车点 spot 表；条件（actionPrompt.enabled、connected、!paused、placement、|speed|≤1.5）；最近 spot（按半径归一化最小）识别；输出 state.here{kind,name,action,needEngineOff,engineOn,jobPlace}；公司点 Deliver/Load/Company + jobPlace；非公司点 Refuel/Repair/Sleep + needEngineOff 规则。
8. **动作**：action:engine 状态机（两段式开关、超时/回退/防重入）；action:refuel 状态机（开始/停止/引擎先关/循环按 Enter 1.5 s/进度广播/4 分钟上限/加满 99.5%/停涨 6 s→3.5 s/速度>1 中止/无容量/无油量降级）；无 ack/失败反馈（UIAPI pending）。
9. **语音与事件**：建议语音文本生成规则（reason 规整、百分比读法、detour “on your way”/“about N minutes extra”、ask vs auto 结尾、voice.suggestions 开关）；到达/过站语音（voice.stops，NAV 边界）；suggestion/refuel/arrived/say 消息触发（线格式 UIAPI）。
10. **错误/竞态/NFR**：无候选/无位置/路由失败/断线/暂停降级；checkNeeds 异步/重入风险；陈旧建议与路线变化竞态；性能（top5 串行路由/5 s 节流）；安全（局域网无鉴权可调用建议/动作 HTTP 与 WS）；日志。
11. **跨域边界**：TEL（输入/阈值来源/Q1 崩溃风险）、UIAPI（消息/HTTP/settings）、NAV（route/restPlan/tripPlan/到达/语音算法）、MAP（站点/设施/prefab/公司/DLC）、WEB（卡片/按钮）、PLAT（TTS）。

### 0.2 不在本域

- 遥测 ingest/派生计算（fuelPct/damageInfo/deliveryTiming/placeHere 输入） → **TEL**（本域只消费其结果与阈值）。
- WS/HTTP 消息线格式、settings schema/持久化、/api/suggest、/api/suggestion/accept、/api/suggestion/dismiss 的 HTTP 语义细节 → **UIAPI**（本域定义其业务语义并引用字段名）。
- 路线规划/进度/停靠点排序/tripPlan/restPlan 算法、到达/偏航判定、语音短语与时机算法 → **NAV**（本域消费 restPlan/tripPlan 结果并定义建议构造）。
- 服务区/设施/公司/prefab 站点/DLC guard 数据 → **MAP/PARSER**（本域消费）。
- dashboard 卡片渲染/按钮/refuel UI 交互 → **WEB**（本域提供 state.here 与动作命令语义）。
- TTS 引擎/PC 语音/设备语音通道 → **PLAT**（本域只决定 say 文本与触发）。
- 打包/安装/启动 → 不涉及。

### 0.3 任务卡假设修正与口径（重要）

1. **“加油价格?”不存在**：原实现/数据无油价比价；候选排序只按绕行时间（有路线）或真实行驶时长（无路线）。本文件不引入价格维度。
2. **“onRoute 候选”**：`route.onRoute` 是 **NAV** 提供的“路线沿线附近站点”列表，仅供 restPlan 消费；**bestStop 的路线候选池不是 onRoute**，而是全量 `stops`（服务区）按剩余路线 bbox+0.25° padding 过滤 + 逐点最近路线距离估计（步长 2）。任务卡的表述需按此校正。
3. **“90 秒 detour”**：这是**语音措辞阈值**（stop.detour < 90 → “on your way”，否则 “about N minutes extra”），作用在 Suggestion.stop.detour（**display time，ADR-017**；90 为 display 秒，见 §2.4）；**不参与候选排序**。任务卡“阈值判定（90 秒 detour 等）”需按此校正。
4. **“持久化（job-windows?）”**：建议对象/单实例/dismissedUntil/quietAfterStop **均不持久化**（仅进程内存，重启清零）；job-windows 仅用于 deliveryTiming→restPlan 的窗口判断（REQ-UIAPI-123），不是建议持久化。
5. **“Enter 上车点”命名**：原实现是 **action prompt**（停在公司/加油站/服务区/停车点附近时，dashboard 显示的“大按钮”：Deliver/Load/Refuel/Repair/Sleep/Company），不是上/下车点；下文统一称 **Enter 动作提示（action prompt）**。
6. **单位定稿（ADR-017；UIAPI §2.6 已定稿）**：Suggestion.stop.distance = **display distance**（physical metre × MAP_SCALE=20，仅标称显示）；stop.duration = **display time**（physical second ×20）；stop.detour = **display time**（physical second ×20；仅路线场景；rest-plan 构造为 0；无路线场景省略）；reason/stop.detail 为文本。UIAPI 客户端以 90 与 detour 比较即为 display 秒；**禁止**再用 game metre/game second 作为字段单位定义。
7. **auto 模式的广播行为**：auto 模式下 checkNeeds 自动接受，**不会**广播带建议对象的 suggestion 消息（acceptSuggestion 广播 suggestion:null）；客户端只看到 route 更新。ask 模式才广播对象。此行为是否保留由 P2 决定（Q3）。
8. **Q1（TEL 崩溃风险）**：若畸形遥测导致 10 Hz snapshot 抛异常、server 进程退出，则本域全部建议/动作中断；REQ-SUG 不重复修复，但所有 SUG 测试需覆盖“断线/异常后恢复”的集成断言（见 Q1/TBD-SUG）。

9. **P2 单位链定稿（task-109，ADR-017）**：本文件原 `game metre/game second` 标签统一改称 **display distance/display time**（physical metre/second × MAP_SCALE=20，仅用于 game miles/ETA 标称显示，不作几何/坐标换算）；物理米=map 米（LCC 每轴 19.6470/19.6884 m/unit）；detour=display time，90 为 display 秒阈值。字段单位定义引用 ADR-017/REQ-MAP §1；竞品/客户端不得再按 game metre/game second 实现。

### 0.4 全局约定

| 约定 | 说明 | 依据 |
|---|---|---|
| 运行时 | Node 单线程事件循环；建议计算异步（await 路由），5 s 节流；同时只有一个 suggestion | SRV:1505,1739-1860,1842-1858 |
| 时间单位 | deliveryTiming/restPlan 用 game minute；建议距离/时长为 display distance/time（physical × MAP_SCALE=20，仅标称显示）；quiet/dismiss 用真实墙钟 ms | ADR-017；GLOSS §2；SRV:1554-1556,1694-1699,2688-2690 |
| 优先级 | 每次 needs 检查顺序 fuel → damage → rest；首个能生成建议的 kind 独占本次检查；三种 kind 共用单实例 | SRV:1741-1860 |
| 触发驱动 | 建议检查只在插件帧到达时执行（每 ≥5 s 一次）；无插件帧则无新建议；state.here 每 10 Hz 独立计算 | SRV:2280-2284,2297-2353 |
| 门控 | suggestions!=off；无当前 suggestion；!routing_busy；pluginConnected；!paused；placeHere()==null；kind 未 dismiss/quiet；route 无同类停靠点（heading） | SRV:1741-1860 |
| 单位换算 | MAP_SCALE=20（physical→display 标称，仅显示）；stop.duration=route duration×20；建议 detour 阈值 90（display 秒） | ADR-017；SRV:69,1554-1556,1694 |
| auto/ask/off | off=不检查；ask=广播建议，客户端接受/忽略；auto=自动接受（加 waypoint+replan）并广播 null | SRV:1739-1740,1741-1745,2688-2694；UIAPI-136 |
| 幂等/回包 | accept/dismiss 无 suggestion 时也返回 200；无错误回包；action 命令无 ack | SRV:2684-2694；UIAPI §4.2 |

---

## 1. 全局常量表

### 1.1 阈值与节奏（默认值，均可被 settings 覆盖）

| 常量 | 默认值 | 出处 | 语义 |
|---|---|---|---|
| suggestions 模式 | 'ask' | SRV:83 | off/ask/auto |
| fuel.thresholdPct | 25 | SRV:84-88 | fuelPct ≤ 该值触发加油建议 |
| fuel.prefer | 'nearest' | SRV:87 | nearest/withRest（withRest 要求 parking_ico） |
| rest.thresholdMin | 60 | SRV:89-96 | rest.stop 或 restPlan.etaMin ≤ 该游戏分钟触发休息建议 |
| rest.prefer | 'any' | SRV:92 | any/withFuel（withFuel 要求 gas_ico） |
| rest.planOnRoute | true | SRV:93 | 有路线时优先用 restPlan 构造建议 |
| rest.useSpareTime | true | SRV:94 | 窗口提前到达时允许“在最后一站休息” |
| rest.durationMin | 600 | SRV:95 | 完整休息时长（游戏分钟）；restPlan spare 判定需 spare ≥ durationMin+30 |
| damage.enabled/thresholdPct | true/10 | SRV:98 | 5 部件最大损伤百分比 ≥ 阈值触发修理建议 |
| actionPrompt.enabled | true | SRV:99 | Enter 动作提示总开关 |
| voice.suggestions | true | SRV:107 | 建议是否语音播报 |
| voice.stops | true | SRV:106 | 到达/过站是否语音播报 |
| voice.output | 'pc' | SRV:105 | pc/device/off（off 时 say 全静默） |
| needs 检查周期 | 5000 ms（插件帧驱动，lastCheck 节流） | SRV:1511,2280-2284 | 每帧检查，距上次 ≥5 s 才执行 |
| dismiss 静默 | 15×60×1000 ms | SRV:2688-2690 | dismiss 后该 kind 15 分钟不再建议 |
| quietAfterStop | 30×60×1000 ms | SRV:1694-1699 | 到达 fuel/rest/service 站点后该 kind 30 分钟不再建议 |
| detour 语音阈值 | 90（display 秒，ADR-017） | SRV:1717 | <90 → “on your way”，否则“about N minutes extra” |
| 建议检查顺序 | fuel → damage → rest | SRV:1741-1860 | 首个命中独占 |

### 1.2 候选生成参数（bestStop）

| 参数 | 值 | 出处 | 语义 |
|---|---|---|---|
| 路线候选 bbox padding | 0.25 度 | SRV:1584 | 剩余路线 lng/lat min/max 外扩 0.25° |
| 路线线取样步长 | 2（line 点数） | SRV:1604 | 计算候选到路线最近点 |
| 候选排序估计 est | 2·off·secPerPhys + along·secPerPhys·0.02 | SRV:1619-1628 | 先粗排 |
| 真实路由候选数 | 前 5 | SRV:1631 | 对每个候选 generateRoutes |
| 燃料可达系数 | rangePhys×0.85 | SRV:1615 | along+off ≤ fuel.range×1000/MAP_SCALE×0.85 |
| 休息可达余量 | restIn−5（游戏分钟） | SRV:1617-1622 | gameMinutesAlong(from,candIdx) > restIn−5 → 跳过 |
| 首段精确 detour | toStop.duration+onward.duration − 原路段时长 | SRV:1638-1651 | 站点在当前 leg（idx≤stopEnd[0]）时 |
| 其它 detour 估计 | 2·off·secPerPhys | SRV:1637 | 不在当前 leg（或 onward 不可得）时 |
| score | detour + along·secPerPhys·0.02 | SRV:1652 | 选择 detour 最小（并列用 along 项）的候选 |
| 无路线最近候选数 | 5 | SRV:1663-1666 | 按 ATS 坐标欧氏最近 5 个真实路由取 duration 最短 |
| 候选站点来源 | stops（graph.serviceAreas，已按 DLC/可用节点过滤） | SRV:399,1592 | MAP/PARSER 提供 |
| secPerPhys | route.duration/route.distance（>0），否则 0.05 | SRV:1564 | 换算因子 |

### 1.3 Enter 动作提示（action prompt）

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| spot 半径 | company 30 / fuel 12 / service 20 / sleep 20（米） | SRV:1904-1909 | 按 d/radius 归一化最小者胜 |
| 公司 spawn 类型集 | {1,2,9,13,19,20,21,23,25} | SRV:1910 | prefab spawnPoint.type 中视为公司/挂车/卸货点 |
| fuel spawn 类型 | 3 | SRV:1929 | SpawnPointType 3 → fuel |
| service spawn 类型 | 4 | SRV:1930 | SpawnPointType 4 → service |
| parking trigger | triggerPoints action = hud_parking 或 parking_car | SRV:1936-1938 | 公司内→company；否则 sleep |
| 速度门限 | abs(speed) ≤ 1.5 m/s | SRV:1948 | 行驶中不显示 |
| 站点命名半径 | 600（ATS 米） | SRV:1974 | 离最近 service area 的命名半径 |
| action 映射 | fuel→Refuel、service→Repair、sleep→rest→Sleep、company→Deliver cargo/Load cargo/Company | SRV:1982-1991 | 见 §2.9 |
| needEngineOff | 非 company 且非 service → true；company/service → false | SRV:1989 | 按钮提示是否先熄火 |
| Enter 按钮触发动作 | WEB：needEngineOff&&engineOn → action:engine off；fuel → action:refuel；否则 press activate | UIAPI/WEB 边界 | 服务端提供 here 与动作语义 |

### 1.4 动作（engine/refuel）

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| engine 防重入 | engineBusy 布尔 | SRV:2757-2758 | 并发 action 只执行一个（其它丢弃） |
| 熄火确认 | 按 engine → 等 2000 ms；未熄→按 engineelect → 等 2000 ms | SRV:2765-2769 | 两段式 |
| 启动：电门确认 | 按 engineelect → 等 1500 ms → sleep 400 ms | SRV:2772-2775 | 仅当电门关 |
| 启动：起动机 | 按 engine hold=700 → 等 4000 ms；失败→按 ignitionstrt hold=1500 → 等 4000 ms | SRV:2776-2779 | 两段式 |
| 结束日志 | “engine <target>: running/off (electrics on)” | SRV:2780-2782 | 结果日志 |
| refuel 单例 | refuelState {stop} | SRV:2794-2797 | 第二次 action=refuel → stop=true |
| refuel 开始广播 | {type:'refuel',active:true} | SRV:2802 | 立即广播 |
| refuel 引擎处理 | engineRunning → engineSwitch('off') + sleep 500 | SRV:2806-2809 | 游戏要求熄火 |
| refuel 循环 | 每轮 pressPlugin('activate',1500)+sleep 500；油量涨>0.005L 记活跃；cap 且 fuel≥cap×0.995 → 满；停涨 6 s（前 6 s）/3.5 s；abs(speed)>1 中止；总时长≥240000 ms 中止 | SRV:2810-2824 | 见 §5.12 |
| refuel 结束广播 | {type:'refuel',active:false,pct:fuelPct()}；并 log “refuel done: N%” | SRV:2825-2829 | 必发（除非进程退出） |
| 命令回包 | 无 ack/无失败反馈（UIAPI-113/114/115 @pending） | SRV:2844-2866 | 客户端仅通过 state/refuel 观察 |

### 1.5 reason 文案与语音模板

| 场景 | reason（精确模板） | 出处 |
|---|---|---|
| 燃料低（auto/ask 自动） | “Fuel at <round(fp)>%” | SRV:1754 |
| 修理（自动） | “Damage <round(max)>% (<worst>). Get it repaired” | SRV:1770 |
| 休息 plan=required | “Rest stop on your route” | SRV:1827 |
| 休息 plan=wait | “Too early: wait at the last stop” | SRV:1828 |
| 休息 plan=spare | “Use your spare time to rest” | SRV:1829 |
| 无 plan 休息 | “Rest needed in <fmtMin(restMin)>” | SRV:1840 |
| 手动 /api/suggest（有路线） | “Easiest <fuel/rest area/mechanic> to add to your route” | SRV:2711-2713 |
| 手动 /api/suggest（无路线） | “Nearest <fuel/rest area/mechanic>” | SRV:2712 |

语音（settings.voice.suggestions 且 voice.output≠off）：
`<reason 规整>. <what><extra>, <ask/auto 结尾>.`
- reason 规整：去除第一个 “. ” 之后内容（reason.replace(/\. .*$/,'')）、%→“ percent”。
- what：fuel→“A fuel station”、rest→“A rest area”、service→“A service station”。
- extra：仅当 detour 非空且有 route：<90→”， on your way”；≥90→”， about max(1,round(detour/60)) minutes extra”。
- 结尾：auto→“has been added to your route”；ask→“tap Add to route to go there”。
- 例：fuel 22%、detour<90、ask → “Fuel at 22 percent. A fuel station, on your way, tap Add to route to go there.”

---

## 2. 数据契约

### 2.1 settings 契约（SUG 消费字段）

字段/默认值/语义/影响见 §1.1；更新方式为 PUT /api/settings 深合并（UIAPI-006）；修改实时生效（下一次 needs 检查/下一次 state 构造起）。关闭 fuel/rest/damage/dedicated flags 后对应检查跳过；suggestions=off 时不检查也不广播；actionPrompt=false 时 state.here 恒 null。

### 2.2 需求检测门控与顺序

每次 needs 检查（每 ≥5 s，由插件帧触发）执行：

1. 若 suggestions==='off' 或 suggestion 非 null 或 routing_busy 或 !pluginConnected 或 paused → return。
2. 若 placeHere() 非 null（停在公司/泵/服务区/停车点）→ return（“你已经到了”）。
3. heading(kind)=route.stops 中存在同 kind 停靠点。
4. now=Date.now()；fp=fuelPct()；restMin=tel.ch['rest.stop']。
5. **fuel**：fuel.enabled && fp!=null && fp≤thresholdPct && now>dismissedUntil.fuel && !heading('fuel') → suggest('fuel',“Fuel at N%”)；成功则 return。
6. **damage**：damage.enabled && damageInfo()!=null && max≥thresholdPct && now>dismissedUntil.service && !heading('service') → suggest('service',“Damage N% (worst)…”)；成功则 return。
7. 若 heading('rest') → return。
8. **rest plan**：plan=restPlan()；若 plan && plan.etaMin≤rest.thresholdMin && now>dismissedUntil.rest → 构造 route-aware 建议（见 §2.8）→ auto 接受/ask 广播 → return。
9. **rest 回退**：若无 plan && rest.enabled && restMin 是 number && 0≤restMin≤thresholdMin && now>dismissedUntil.rest → suggest('rest',“Rest needed in …”)。

### 2.3 bestStop 候选生成契约（结果语义）

输入：kind、truckLngLat()、truckState()、route+routeProgress、ch.truck.fuel.range、ch.rest.stop、settings（prefer/routeMode/fuel.prefer/rest.prefer）、MAP 的 stops/facilities。输出：`{name,lngLat,facilities,distance,duration,detour?,nodeUid}` 或 null。

- 有路线：候选=剩余路线 bbox（±0.25°）内的 stops 中满足 stopFits(kind) 者；逐点对“剩余路线每 2 个点”求最近距离得 off/along；燃料按 range×0.85 过滤、休息按 restIn−5 游戏分钟过滤；按 est 排序取前 5 做真实路由；对每个候选计算 detour（当前 leg 内：toStop+onward−原路段；否则 2×off 估计）与 score=detour+along·secPerPhys·0.02，取 score 最小者。
- 无路线：按 ATS 坐标欧氏距离取最近 5 个满足 stopFits 的 stops，逐一真实路由，取 duration 最短（比较 r.duration×MAP_SCALE）。
- 任何候选路由异常 → 跳过（两处 catch）；全部失败 → null。
- 详见 §5.1/§5.2 伪代码。

### 2.4 Suggestion schema（对外；以 UIAPI §2.6 为规范字段）

| 字段 | 类型 | 单位/说明 | 本域补充 |
|---|---|---|---|
| id | string | Date.now() 毫秒串 | 每次生成新 id；客户端仅用于去重/展示 |
| kind | 'fuel' / 'rest' / 'service' | — | 三种；auto 时也可能不广播对象 |
| reason | string | — | 精确模板见 §1.5 |
| stop.name | string | — | stopName()：设施类型名 + “（描述）”后缀 |
| stop.lngLat | [lng,lat] | WGS84 度 | toLngLat(x,y) |
| stop.facilities | string[] | FacilityIcon | 原样来自 MAP（gas_ico/parking_ico/service_ico…） |
| stop.distance | number | **display distance**（physical metre×20，仅标称显示；ADR-017） | 车→站距离；rest-plan 建议为 route cum 差×physPerLine×20（找不到 onRoute 项时 0） |
| stop.duration | number | **display time**（physical second×20；ADR-017） | 车→站时长；rest-plan 建议为 plan.etaMin×60（display 秒） |
| stop.detour | number 或省略 | **display time**（physical second×20；ADR-017）；仅路线场景 | 站点绕行；rest-plan 构造为 0；无路线省略；90 为该 display 秒阈值 |
| stop.detail | string 或省略 | — | 仅 rest-plan 建议（plan.detail） |
| nodeUid | bigint（**内部**） | — | 不对外：WS/hello/HTTP 均剥离（{...suggestion,nodeUid:undefined}） |

### 2.5 HTTP 契约（业务语义；线格式/状态码细节见 UIAPI-020/021/022 与 §2.9）

| 端点 | 行为 | 成功 | 失败 |
|---|---|---|---|
| POST /api/suggestion/accept | 无 suggestion→no-op；有→接受（见 §2.7） | 200 {} | 无（幂等） |
| POST /api/suggestion/dismiss | 有 suggestion→设 dismissedUntil[kind]=now+15min、清空、广播 null；无→仅广播 null | 200 {} | 无 |
| POST /api/suggest {kind} | kind 归一化：'rest'→rest、'service'→service、其它→fuel；调用 bestStop；有结果→覆盖当前 suggestion、广播、返回 stop 对象；无→404 | 200 stop 对象（无 nodeUid） | 404 {error:'Nothing found nearby'}（无位置/无候选/路由失败） |

注意（当前行为）：手动 /api/suggest 不受 suggestions 模式/当前 suggestion/dismissedUntil 抑制；auto 模式下也只广播不自动接受（与自动建议路径不对称）——候选 CLEANUP-02。

### 2.6 WS 消息/hello 影响（线格式 UIAPI）

| 消息 | 本域触发 | 字段要点 |
|---|---|---|
| suggestion | ask 建议生成；接受/忽略后清空（suggestion:null）；auto 模式仅广播 null | suggestion 对象或 null；无 nodeUid |
| hello | 每个新 dashboard 连接 | hello.suggestion=当前建议（无 nodeUid）或 null |
| refuel | action:refuel 开始/结束 | active:true 开始；结束时 active:false+pct（可 null） |
| say | 建议语音、到达/过站语音（voice 开关） | text/urgent/rate/volume；urgent=false（建议/到达） |
| arrived | 到达（NAV 触发；本域 quietAfterStop/语音分支） | name/stop 标志；quiet 由本域执行 |
| route | accept 后 replan 成功 | 由 NAV/UIAPI 广播；本域只触发 |
### 2.7 建议生命周期状态机

状态：**none**（无建议）→ **pending**（建议存在，ask 已广播）→ 通过 accept/dismiss/auto 回到 none；quiet 与 dismissedUntil 是“不生成建议”的抑制窗口，不是独立状态。

| 事件 | 当前状态 | 结果 | 副作用 |
|---|---|---|---|
| needs 检查命中（ask） | none | → pending | suggestion=新对象；广播 suggestion；语音（若开） |
| needs 检查命中（auto） | none | → none | suggestion 暂存后立即 accept；广播 suggestion:null；语音结尾 “has been added to your route” |
| needs 检查命中（off） | 任意 | 不执行 | 无 |
| POST /api/suggest（手动） | 任意（含 pending） | → pending（覆盖） | 覆盖 suggestion；广播；返回 stop；不检查模式/quiet/heading |
| accept（有 suggestion） | pending | → none | 广播 null；waypoint 加入（id=newId、kind、name 去 “ · on your route” 后缀、nodeUid、lngLat）；await replan();无语音 |
| accept（无 suggestion） | none | → none | 200 no-op |
| dismiss（有 suggestion） | pending | → none+quiet(kind)=now+15min | 广播 null；200 |
| dismiss（无 suggestion） | none | → none | 广播 null；200 |
| 到达 fuel/rest/service 站点（中间站或终点） | 任意 | quiet(kind)=max(当前,now+30min) | 由 NAV 到达判定触发（本域执行 quiet）；语音 stops 开关 |
| 插件断线/暂停 | pending | 保持 pending | 不新增建议；accept/dismiss HTTP 仍可用（不检查连接状态） |
| 路线变化（replan/接受/清空） | pending | 保持 pending（**不刷新**） | 建议中的 distance/detour/nodeUid 可能过期（CLEANUP-03） |
| server 重启 | 全部 | 全部清空 | 建议/dismiss/quiet 不持久化 |
| heading(kind) 为真（route 已含同 kind 停靠点） | none | 不生成 | 见 §2.2 |
| 站在 spot 上（placeHere 非 null） | none | 不检查 | 抑制整次 needs 检查 |

- **单实例**：全局只有 suggestion 一个；needs 检查在 suggestion 非 null 时直接 return；手动 /api/suggest 例外（覆盖）。
- **auto 的“pending”仅瞬时存在**：内部先赋值再立即 accept；外部只看到 suggestion:null（Q3 待确认是否保留）。
- **接受后的重规划**：acceptSuggestion 无条件 push waypoint 并 await replan()；replan 失败/无位置不回滚（waypoint 仍加入，route 可能为 null）——CLEANUP-04 候选。

### 2.8 route-aware 休息建议（restPlan 消费）

NAV 的 restPlan() 返回 object（type=required|spare|wait、stop=Stop、etaMin=游戏分钟、detail=string）或 null（条件：rest.enabled && rest.planOnRoute && route 存在 && route.stops 无 rest && routeProgress 可用）。SUG 在 plan.etaMin≤settings.rest.thresholdMin 且 dismissedUntil.rest 过期时构造：

| plan.type | reason | stop 字段 | 附加 |
|---|---|---|---|
| required | 'Rest stop on your route' | name=stopName(plan.stop)、lngLat、facilities、distance=physToStop×20、duration=plan.etaMin×60、detour=0、detail=plan.detail | 日志 “suggest rest (required): … in N min” |
| wait | 'Too early: wait at the last stop' | 同上 | 同上 |
| spare | 'Use your spare time to rest' | 同上 | 同上 |

- physToStop = route.onRoute 中与 plan.stop 相同 Stop 且 prog 存在时：(cum[o.index]-cum[prog.nearestIndex])×physPerLine；否则 0。
- auto：acceptSuggestion（加 rest waypoint+replan）；ask：广播 suggestion。
- 无 plan（或 plan 不满足 threshold）时走回退：restMin=ch.rest.stop 为 number 且 0≤restMin≤thresholdMin 且 dismissedUntil.rest 过期 → suggest('rest', 'Rest needed in ' + fmtMin(restMin))（bestStop 选择最近/绕行最小休息站）。
- 若 heading('rest')（route 已有 rest 停靠点）→ 不生成（先于 plan 判断 return）。

### 2.9 Enter 动作提示（action prompt / state.here）

#### 2.9.1 条件（全部满足才非 null）

settings.actionPrompt.enabled && pluginConnected && !tel.paused && placement 存在 && abs(truck.speed)≤1.5 m/s && 存在满足 DLC guard 的 spot 且距离≤半径。

#### 2.9.2 spot 表（server 启动时生成一次，日志 “action spots: N (company/fuel/service/sleep …)”）

来源 MAP 的 prefabDescriptions：
- spawnPoints：type=3→fuel；type=4→service；若 prefab 属于公司（companyByPrefab 含该 uid）且 type∈{1,2,9,13,19,20,21,23,25}→company。
- triggerPoints：action∈{hud_parking, parking_car} → 公司 prefab 内→company，否则→sleep。
- 每个点用 toMapPosition 转世界坐标；转换失败跳过；记录 prefabUid 与 dlcGuard。
- 选择：对每个 spot 计算 d=hypot(s.x-x,s.y-y)；d≤SPOT_RADIUS_M[kind] 且 guardOk(dlcGuard)；score=d/radius；取 score 最小者（泵在停车场旁时选泵）。

#### 2.9.3 输出（state.here，10 Hz 计算）

| 字段 | 类型 | 语义 |
|---|---|---|
| kind | 'company' / 'fuel' / 'service' / 'rest' | spot 类型（sleep→rest） |
| name | string | company：公司名+城市名（companyNames/cities）；非 company：600 ATS 米内最近 service area 的 stopName，否则 fallback 'Fuel station'/'Service station'/'Parking' |
| action | string | company：isDest→'Deliver cargo'、isSource→'Load cargo'、否则'Company'；fuel→'Refuel'、service→'Repair'、rest→'Sleep' |
| needEngineOff | boolean | company=false、service=false、fuel/rest=true |
| engineOn | boolean | tel.ch['truck.engine.enabled'] |
| jobPlace | boolean | company 且（当前 job 的装/卸货点）→true；其它 false |

- isDest = jobInfo.companyId/cityId 与公司 token/cityToken 相同；isSource 同理 sourceCompanyId/sourceCityId。
- 状态更新：state 每 10 Hz 重算；不满足条件时 here=null；无独立 HTTP 端点（边界 UIAPI）。
- dashboard 交互（WEB 边界）：needEngineOff&&engineOn → 先发 action:engine off；kind=fuel → action:refuel；其它 → press activate（Enter）。服务端只提供字段与接收命令。

### 2.10 动作契约

#### 2.10.1 action:engine（高层动作，非单键）

输入 {action:'engine', want?:'on'|'off'}（want 缺失/非法=切换）。行为：
1. engineBusy 为真→直接丢弃（防重入）；置 true。
2. target=want ?? (engineRunning?'off':'on')；若已处于目标状态→结束（不按键）。
3. OFF：press 'engine'；等待 !engineRunning ≤2000 ms；若未熄火→press 'engineelect'；再等 ≤2000 ms。
4. ON：若电门关→press 'engineelect'；等 electricsOn ≤1500 ms；sleep 400 ms；press 'engine' hold=700；等 engineRunning ≤4000 ms；失败→press 'ignitionstrt' hold=1500；等 ≤4000 ms。
5. 结束日志 “engine on/off: running/off (electrics on)”；finally engineBusy=false。
- 命令本身无 ack/成功反馈；结果只能通过 state 的 engine/electric 通道观察。
- 超时不会重试第二轮（每步只一次）；插件离线时等待全部超时后结束。

#### 2.10.2 action:refuel（加油到满）

输入 {action:'refuel'}（want 忽略）。行为：
1. 若已有 refuelState→置 stop=true 并 return（第二次点击=停止）。
2. 新建 {stop:false}；广播 {type:'refuel',active:true}。
3. 若 engineRunning→await engineSwitch('off')；sleep 500 ms。
4. cap=Number(cfg.truck['fuel.capacity'])||0；fuel()=Number(ch['truck.fuel.amount'])||0；lastFuel=fuel()；lastRise=now；t0=now。
5. 循环（while 非 stop 且 now-t0<240000）：pressPlugin('activate',1500)；sleep 500；f=fuel()；若 f>lastFuel+0.005 记 lastFuel/lastRise；若 cap 且 f≥cap×0.995→break（满）；若 now-lastRise > (now-t0<6000?6000:3500)→break（未在加油）；若 abs(ch['truck.speed']??0)>1→break（开走）。
6. finally：refuelState=null；广播 {type:'refuel',active:false,pct:fuelPct()}；log “refuel done: N%/? %”。
- 无 cap：不做“满”判定，仅靠停涨/速度/停止/4 分钟结束；fuel 缺失：fuel()=0，停涨 6 s 后结束；pct 最终可为 null。
- 暂停游戏：无 paused 检查，press 仍会发送（游戏暂停时无效），最终由停涨/超时结束。
- 插件断线：pressPlugin 静默丢弃，循环继续到停涨（6 s）或 4 分钟上限后结束并广播。

### 2.11 错误/降级矩阵

| 条件 | 行为 | 可见性 |
|---|---|---|
| 无卡车位置/卡车状态（truckLngLat/truckState 为 null） | bestStop 返回 null；needs 日志 “need X (reason) but no reachable stop found”；/api/suggest 404 | 无建议；state 无变化 |
| 无满足设施偏好的候选 | 同上（该 kind 无建议；needs 检查继续到下一 kind） | 无建议 |
| 候选真实路由全部失败 | bestStop null → 同上；/api/suggest 404 | 无建议 |
| restPlan 为 null（无路线/无 planOnRoute/已有休息点/无可用点） | 回退 bestStop rest 或跳过 | 无 rest-plan 建议 |
| route 已含同类停靠点（heading） | 该 kind 不生成 | 无建议 |
| 站在 spot 上 | 整次 needs 检查跳过 | 无建议；here 非 null |
| 断开/暂停 | 不检查；here=null；pending 建议保留；HTTP accept/dismiss 仍可用 | 无新建议 |
| routing_busy | 不检查（避免与重规划竞争） | 延迟 |
| suggestion 已存在 | 不检查（单实例） | 无新建议 |
| accept 后 replan 失败 | 建议已清空、waypoint 已加入；route 可能保持旧/空，无回滚 | dashboard 可能看到 route 未变 |
| 无 suggestion 时 accept/dismiss | 200 no-op（dismiss 仍广播 null） | 无影响 |
| 手动 /api/suggest 无位置 | 404 'Nothing found nearby' | HTTP 错误体 |
| action:engine 插件离线 | 各步等待超时后结束；无错误回包 | 只能从 state 观察（无变化） |
| action:refuel 插件离线/暂停 | 广播 active:true；循环可能空转，6 s 停涨后结束并广播 active:false | refuel 消息可见 |
| 多 dashboard 客户端 | 全局单例；任一客户端可 accept/dismiss/手动建议/动作；无 per-client 状态；无锁/顺序按事件循环 | 可能互相覆盖/停止加油 |
| 进程重启 | suggestion/dismiss/quiet/refuel/engineBusy 全部重置 | 全部清空 |
| 畸形遥测（Q1） | 若 10 Hz snapshot 抛异常致进程退出（TEL-CLEANUP-01，待 app-server 确认），建议/动作全部中断 | TBD |
| 速率限制/鉴权 | 无（局域网任意客户端可调用 HTTP/WS，UIAPI-131） | 安全风险 |

### 2.12 与其它域边界

| 对端 | 从对端得到 | 提供给对端 | 关键引用 |
|---|---|---|---|
| TEL | fuelPct/damageInfo/rest.stop/placeHere 输入/deliveryTiming/pluginConnected/paused | 无（SUG 消费） | TEL §2.7/§6；Q1 崩溃风险 |
| UIAPI | suggestion/refuel/arrived/say 消息线格式、settings schema、HTTP 端点 | 业务语义（reason/字段/触发/副作用） | UIAPI-106/112/113/114/115/136 |
| NAV | route/routeProgress/tripPlan/restPlan/onRoute/deliveryTiming/到达与偏航判定/语音算法 | 建议的 stop 选择与接受后的 waypoint（NAV replan 使用） | NAV-031/033/036/037/039 |
| MAP | stops/serviceAreas/facilities/prefabDescriptions/companies/DLC guard | 无 | MAP §3.5-§3.6 |
| WEB | 卡片/按钮渲染、press/action 发送 | state.here/state.suggestion/refuel/route/arrived | UIAPI/WEB |
| PLAT | TTS 引擎实现（pcTts） | say 文本/urgency/rate/volume | REQ-PLAT |

### 2.13 日志/可观测（SUG 相关行）

- 启动：`action spots: <N> (company …, fuel …, service …, sleep …)`（SRV:1939-1943）。
- 建议：`suggest <kind>: <name> <dist game mi>[, detour <fmtMin>]`（SRV:1707-1709）；失败 `need <kind> (<reason>) but no reachable stop found`（SRV:1699-1701）；rest plan `suggest rest (<type>): <name> in <fmtMin>`（SRV:1837-1839）。
- 动作：`engine <target>: running/off (electrics on)`（SRV:2780-2782）；`refuel done: <N|?> %`（SRV:2825）。
- 语音：`voice: <text>`（SRV:2049）。
- 无速率/无指标；建议走 console log（server.log）。

---

## 3. REQ 索引

| REQ | 标题 | 类别 |
|---|---|---|
| REQ-SUG-001 | 建议模式 off/ask/auto | 设置/阈值 |
| REQ-SUG-002 | 需求检查门控/顺序/节流 | 设置/阈值 |
| REQ-SUG-003 | 燃料需求阈值 | 设置/阈值 |
| REQ-SUG-004 | 损伤需求阈值 | 设置/阈值 |
| REQ-SUG-005 | 休息需求阈值与 rest 偏好 | 设置/阈值 |
| REQ-SUG-006 | 候选设施偏好（fuel.prefer/rest.prefer） | 设置/阈值 |
| REQ-SUG-007 | Enter 动作提示开关 | 设置/阈值 |
| REQ-SUG-008 | 语音/事件开关 | 设置/阈值 |
| REQ-SUG-010 | bestStop 前置条件 | 候选生成 |
| REQ-SUG-011 | 候选池与设施过滤/DLC | 候选生成 |
| REQ-SUG-012 | 路线候选 bbox/along/off/est 排序 | 候选生成 |
| REQ-SUG-013 | 燃料可达性过滤 | 候选生成 |
| REQ-SUG-014 | 休息可达性过滤 | 候选生成 |
| REQ-SUG-015 | Top5 真实路由与绕路评分 | 候选生成 |
| REQ-SUG-016 | 无路线最近 5 真实路由 | 候选生成 |
| REQ-SUG-017 | 站点命名与设施透传 | 候选生成 |
| REQ-SUG-018 | 候选路由失败容错 | 候选生成 |
| REQ-SUG-020 | Suggestion schema 与 nodeUid 剥离 | 建议对象 |
| REQ-SUG-021 | 建议 id/reason/stop 字段生成 | 建议对象 |
| REQ-SUG-022 | reason 文案目录 | 建议对象 |
| REQ-SUG-023 | 建议语音文本生成规则 | 建议对象 |
| REQ-SUG-024 | stop 单位（distance/duration/detour/detail） | 建议对象 |
| REQ-SUG-025 | hello 重发与 suggestion 广播 | 建议对象 |
| REQ-SUG-030 | 单实例与替换规则 | 生命周期 |
| REQ-SUG-031 | ask 模式 | 生命周期 |
| REQ-SUG-032 | auto 模式 | 生命周期 |
| REQ-SUG-033 | off 模式 | 生命周期 |
| REQ-SUG-034 | accept 副作用 | 生命周期 |
| REQ-SUG-035 | dismiss 副作用 | 生命周期 |
| REQ-SUG-036 | quietAfterStop 与到达影响 | 生命周期 |
| REQ-SUG-040 | restPlan 消费契约 | 休息建议 |
| REQ-SUG-041 | rest-plan 建议触发条件 | 休息建议 |
| REQ-SUG-042 | rest-plan 建议字段构造/三种 reason | 休息建议 |
| REQ-SUG-043 | rest-plan auto 接受 | 休息建议 |
| REQ-SUG-044 | 无 plan 回退 bestStop rest | 休息建议 |
| REQ-SUG-050 | action prompt 触发条件 | Enter 提示 |
| REQ-SUG-051 | spot 表生成与识别 | Enter 提示 |
| REQ-SUG-052 | state.here schema 与 action 映射 | Enter 提示 |
| REQ-SUG-053 | company spot 语义（Deliver/Load/Company/jobPlace） | Enter 提示 |
| REQ-SUG-054 | 非 company spot 命名/needEngineOff | Enter 提示 |
| REQ-SUG-060 | action:engine 状态机 | 动作 |
| REQ-SUG-061 | action:refuel 开始/停止/进度 | 动作 |
| REQ-SUG-062 | refuel 循环判据 | 动作 |
| REQ-SUG-063 | refuel 与引擎/暂停/断线交互 | 动作 |
| REQ-SUG-064 | 动作命令解析/无 ack/降级 | 动作 |
| REQ-SUG-070 | 建议语音触发/通道 | 语音/事件 |
| REQ-SUG-071 | 到达/过站语音 | 语音/事件 |
| REQ-SUG-072 | arrived/suggestion/refuel 消息触发 | 语音/事件 |
| REQ-SUG-073 | TTS/设备语音边界 | 语音/事件 |
| REQ-SUG-080 | 无候选/无位置/路由失败降级 | 错误/NFR |
| REQ-SUG-081 | 断线/暂停门控 | 错误/NFR |
| REQ-SUG-082 | 并发/重入（engineBusy/refuel/checkNeeds） | 错误/NFR |
| REQ-SUG-083 | 竞态/陈旧建议 | 错误/NFR |
| REQ-SUG-084 | 性能/节流 | 错误/NFR |
| REQ-SUG-085 | 安全边界（无鉴权建议/动作） | 错误/NFR |
| REQ-SUG-086 | 日志/可观测 | 错误/NFR |
| REQ-SUG-090 | 与 REQ-TEL 边界 | 边界 |
| REQ-SUG-091 | 与 REQ-UIAPI 边界 | 边界 |
| REQ-SUG-092 | 与 REQ-NAV 边界 | 边界 |
| REQ-SUG-093 | 与 REQ-WEB 边界 | 边界 |
| REQ-SUG-094 | 与 REQ-MAP/PARSER 边界 | 边界 |
| REQ-SUG-095 | 与 REQ-PLAT/GLOSS 边界 | 边界 |
| REQ-SUG-CLEANUP-01 | checkNeeds 无重入保护 | 清理候选 |
| REQ-SUG-CLEANUP-02 | 手动 /api/suggest 绕过模式/quiet/单实例 | 清理候选 |
| REQ-SUG-CLEANUP-03 | 陈旧建议（路线变化后不刷新） | 清理候选 |
| REQ-SUG-CLEANUP-04 | accept 后 replan 失败无回滚 | 清理候选 |
| REQ-SUG-CLEANUP-05 | 建议/dismiss/quiet 不持久化 | 清理候选 |
| REQ-SUG-CLEANUP-06 | auto 模式无对象广播（客户端不可见） | 清理候选 |
| REQ-SUG-CLEANUP-07 | 候选路由串行 top5（延迟/无超时） | 清理候选 |
| REQ-SUG-CLEANUP-08 | detour 90 阈值/单位易误解 + Q1 崩溃风险 | 清理候选 |


## 4. 需求条目

> 验收字段：WP7 指 `tests/server/*.test.ts` 的用例名（完整映射见 TRACEABILITY-SUG §1/§2）；TEL/HARN 为遥测侧输入证据；P3 计划 ID 为本文件 TBD-SUG-xxx。所有 @pending-app-server 项待 app-server 收尾 P1 后复核。

### REQ-SUG-001 建议模式 off/ask/auto

- **行为**：settings.suggestions 取 off/ask/auto：off=needs 检查直接返回（不生成/不广播）；ask=生成并广播 suggestion，等待客户端 accept/dismiss；auto=生成后自动 acceptSuggestion（加入 waypoint+replan，广播 suggestion:null）；默认 ask。
- **触发/前置**：用户 PUT /api/settings；实时生效（下一次 needs 检查）。
- **错误/边界/降级**：非法值按默认/原值处理（UIAPI-006 校验边界）；auto 下客户端收不到建议对象（CLEANUP-06，Q3）。
- **平台差异**：无。
- **验收**：WP7 suggestions「auto-accepts a repair suggestion…」「suggests a fuel stop…」；WP7 needs-extra「does not double-suggest…」；UIAPI-136。
- **依据**：SRV:83,1739-1740,1741-1745,2688-2694；UIAPI-006/106/136。

### REQ-SUG-002 需求检查门控/顺序/节流

- **行为**：每插件帧检查 Date.now()-lastCheck>5000（满足才执行并重置）；执行前门控（off/已有 suggestion/routing_busy/未连接/paused/placeHere 命中→return）；顺序 fuel→damage→rest（首个成功独占）；rest 前若 route 已含 rest 停靠点则跳过。
- **触发/前置**：插件帧驱动（stalled 插件不检查）；首帧后立即触发（lastCheck=0）。
- **错误/边界/降级**：checkNeeds 异步无重入保护（CLEANUP-01）；门控不含 engine/refuel 忙碌。
- **平台差异**：无。
- **验收**：WP7 suggestions 各用例（5200 ms 等待节流）；WP7 needs-extra「no suggestion while standing」「no double-suggest rest」；TEL-047。
- **依据**：SRV:1511,1739-1860,2280-2284。

### REQ-SUG-003 燃料需求阈值

- **行为**：fuel.enabled 且 fuelPct()!=null 且 fuelPct≤settings.fuel.thresholdPct（默认 25）且 now>dismissedUntil.fuel 且 route 无 fuel 停靠点 → suggest('fuel', 'Fuel at <round(fp)>%')。
- **触发/前置**：needs 检查；需要 fuelPct 输入（TEL-030）。
- **错误/边界/降级**：fuelPct null（无油量/无容量）→跳过；无候选→日志并继续 damage/rest 检查；dismiss/quiet 抑制。
- **平台差异**：无。
- **验收**：WP7 suggestions「suggests a fuel stop…（22% 触发/reason/facilities/语音）」；WP7 needs-extra「logs and skips…」。
- **依据**：SRV:1752-1762；TEL-030。

### REQ-SUG-004 损伤需求阈值

- **行为**：damage.enabled 且 damageInfo()!=null 且 damage.max≥damage.thresholdPct（默认 10）且 now>dismissedUntil.service 且 route 无 service 停靠点 → suggest('service','Damage <round(max)>% (<worst>). Get it repaired')。
- **触发/前置**：needs 检查；需要 wear 输入（TEL-031）。
- **错误/边界/降级**：无 wear 数据→null 跳过；阈值边界含 ≥；无候选→继续 rest。
- **平台差异**：无。
- **验收**：WP7 suggestions「auto-accepts a repair suggestion…（wear 0.55）」；WP7 needs-extra「speaks route-aware suggestion details…（0.85→Damage）」；job-extra「worst damage body」。
- **依据**：SRV:1763-1780；TEL-031。

### REQ-SUG-005 休息需求阈值与 rest 偏好

- **行为**：rest.enabled；有 restPlan 且 plan.etaMin≤rest.thresholdMin（默认 60 游戏分钟）且 now>dismissedUntil.rest 且 route 无 rest 停靠点 → route-aware 建议（§2.8）；无 plan 且 ch.rest.stop 为 number 且 0≤restMin≤thresholdMin 且未 dismiss → 回退 bestStop rest。
- **触发/前置**：needs 检查（在 fuel/damage 之后）；依赖 deliveryTiming/restPlan（NAV/TEL）。
- **错误/边界/降级**：rest.stop 负数/非 number→不回退；planOnRoute=false/无路线→仅回退路径；plan.etaMin 大于阈值→不生成。
- **平台差异**：无。
- **验收**：WP7 suggestions「suggests a rest stop without a route plan…（Rest needed in）」；job-delivery「suggests a rest plan while driving a job route」「plans waiting and resting…」；job-extra「suggests a required rest stop…」。
- **依据**：SRV:1786-1845；NAV restPlan；TEL-033。

### REQ-SUG-006 候选设施偏好

- **行为**：stopFits(kind)：service 需 service_ico；fuel 需 gas_ico，且 fuel.prefer=withRest 时还需 parking_ico；rest 需 parking_ico，且 rest.prefer=withFuel 时还需 gas_ico。偏好只过滤候选，不改变排序算法。
- **触发/前置**：bestStop 候选过滤（needs 与 /api/suggest 共用）。
- **错误/边界/降级**：偏好导致无候选→该 kind 返回 null（不降级到其它偏好）；非法偏好值按默认处理（UIAPI-006）。
- **平台差异**：无。
- **验收**：WP7 needs-extra「applies the fuel/rest preference filters」；WP7 suggestions「finds fuel/rest/mechanic…」。
- **依据**：SRV:1513-1525。

### REQ-SUG-007 Enter 动作提示开关

- **行为**：settings.actionPrompt.enabled=false 时 state.here 恒 null（不计算 spot）；true 时按 §2.9 条件生成。
- **触发/前置**：用户设置；实时生效（下一次 10 Hz state）。
- **错误/边界/降级**：关闭不影响引擎/加油动作（action:engine/refuel 仍可用）；不影响 needs 的 placeHere 抑制逻辑？——关闭时 placeHere() 返回 null，因此不再抑制建议（站在站点上也可能建议）。
- **平台差异**：无。
- **验收**：WP7 suggestions「detects the “Enter” spots…（disabled → here null）」；needs-extra「standing on a spot suppresses…」。
- **依据**：SRV:1945,2297-2353；UIAPI-006。

### REQ-SUG-008 语音/事件开关

- **行为**：voice.suggestions 控制建议语音（false 不 say）；voice.stops 控制到达/过站语音；voice.output=off 时 say 全静默；pc/device 决定通道（PLAT/UIAPI 边界）。事件消息（suggestion/refuel/arrived）不受语音开关影响。
- **触发/前置**：settings；实时生效。
- **错误/边界/降级**：非法 output 兜底由 UIAPI/PLAT 定义；语音失败不影响建议/动作逻辑。
- **平台差异**：pcTts 引擎平台相关（REQ-PLAT）。
- **验收**：WP7 suggestions「speaks it（voice.output=device）」；controls 用例用 voice.output=off 避免语音；driving voice/arrived 用例；UIAPI-119。
- **依据**：SRV:104-113,1694-1739,2040-2057。

### REQ-SUG-010 bestStop 前置条件

- **行为**：truckLngLat() 与 truckState() 均非 null 才继续；否则返回 null（needs 日志、/api/suggest 404）。
- **触发/前置**：needs 检查、手动 /api/suggest。
- **错误/边界/降级**：无位置→不搜索；不会用旧位置缓存搜索。
- **平台差异**：无。
- **验收**：WP7 suggestions「without a truck position nothing can be found（404）」；needs-extra「logs and skips a suggestion when there is no position」。
- **依据**：SRV:1535-1538,1661-1690；TEL-037。

### REQ-SUG-011 候选池与设施过滤/DLC

- **行为**：候选池 = stops（地图 serviceAreas 且节点可用；DLC guard 由构建期/地图数据过滤）；先按 stopFits(kind) 过滤；公司/其它 POI 不参与。
- **触发/前置**：bestStop。
- **错误/边界/降级**：stops 为空→无候选；DLC 未拥有区域不可用（MAP 边界）。
- **平台差异**：无。
- **验收**：WP7 needs-extra（真实地图候选/偏好）；synthetic-map 用例覆盖地图装载（MAP 域）。
- **依据**：SRV:399,1513-1525,1592；REQ-MAP-§3。
 
### REQ-SUG-012 路线候选 bbox/along/off/est 排序

- **行为**：route 且 prog 存在时：对剩余路线（from=prog.nearestIndex）求 lng/lat bbox，padding=0.25°；对 bbox 内候选逐点（步长 2）求到路线最近距离 bd→off=bd×physPerLine、along=(cum[bi]-cum[from])×physPerLine；est=2·off·secPerPhys+along·secPerPhys·0.02；按 est 升序。
- **触发/前置**：有活跃路线且进度可用。
- **错误/边界/降级**：route.distance=0→secPerPhys=0.05 兜底；剩余路线为空→无候选（回退无路线逻辑）。
- **平台差异**：无。
- **验收**：WP7 suggestions「finds the best stop on a route (detour scoring)」；needs-extra「measures fuel/rest candidates on an active route…」。
- **依据**：SRV:1560-1629,1564。

### REQ-SUG-013 燃料可达性过滤

- **行为**：kind=fuel 且 ch.truck.fuel.range 为 number 时：rangePhys=fuel.range×1000/MAP_SCALE；候选需 along+off≤rangePhys×0.85，否则跳过。
- **触发/前置**：路线候选生成。
- **错误/边界/降级**：fuel.range 非 number→Infinity（不过滤）；续航为 0→全部跳过（无候选）。
- **平台差异**：无。
- **验收**：WP7 suggestions「nearly empty tank range prunes distant candidates」；needs-extra「short fuel range prunes」。
- **依据**：SRV:1565-1568,1615；TEL-014。

### REQ-SUG-014 休息可达性过滤

- **行为**：kind=rest 且 ch.rest.stop 为 number≥0 时：候选需 gameMinutesAlong(from,bi)≤restIn−5（游戏分钟），否则跳过。
- **触发/前置**：路线候选生成。
- **错误/边界/降级**：rest.stop 非 number/负→不过滤；restIn<5→全部跳过。
- **平台差异**：无。
- **验收**：WP7 suggestions「rest timer running out prunes far rest candidates」；needs-extra「short rest timer prunes」。
- **依据**：SRV:1569,1617-1623；TEL-017。

### REQ-SUG-015 Top5 真实路由与绕路评分

- **行为**：对 est 前 5 个候选 await generateRoutes(c.s.nodeUid,[settings.routeMode],ctx)；失败跳过；默认 detour=2×off×secPerPhys；若候选在当前 leg（c.idx≤r.stopEnd[0]）且 legFrom(toStop, r.stops[0].nodeUid) 可得→detour=max(0, toStop.duration+onward.duration−(cum[stopEnd0]−cum[from])×physPerLine×secPerPhys)；score=detour+c.along·secPerPhys·0.02；取 score 最小；返回 show(候选, toPhys, toSec, detour)。
- **触发/前置**：有路线；routeMode 影响候选路由。
- **错误/边界/降级**：路由抛错/无结果→跳过（CLEANUP-07：串行、无超时）；全部失败→null→回退无路线最近 5。
- **平台差异**：无。
- **验收**：WP7 suggestions「finds the best stop on a route (detour scoring)」；needs-extra「survives a router that cannot plan candidates（bogus routeMode）」。
- **依据**：SRV:1630-1658,805-870（legFrom）。

### REQ-SUG-016 无路线最近 5 真实路由

- **行为**：无路线（或路线候选无结果）：按 ATS 坐标欧氏距离排序取最近 5 个满足 stopFits 的 stops，逐一真实路由，取 r.duration×MAP_SCALE 最短者；返回 show(s, r.distanceMeters, r.duration)（无 detour）。
- **触发/前置**：无活跃路线或路线候选为空。
- **错误/边界/降级**：路由失败跳过；全部失败→null。
- **平台差异**：无。
- **验收**：WP7 suggestions「finds fuel/rest/mechanic stops on request（no route → nearest）」；needs-extra preference/naming 用例。
- **依据**：SRV:1661-1690。

### REQ-SUG-017 站点命名与设施透传

- **行为**：show() 的 name=stopName(s,kind)：service 或（有 service_ico 且无 gas_ico/parking_ico）→'Service station'；gas+parking→'Fuel + rest stop'；gas→'Fuel station'；否则 'Rest area'；若 stop.description 非空追加 ' (description)'。facilities=[...s.facilities] 原样；lngLat=toLngLat(x,y)；distance/duration/detour 单位见 §2.4。
- **触发/前置**：所有候选输出（needs 与手动）。
- **错误/边界/降级**：无 description→无后缀；facilities 顺序来自 Set 迭代（MAP 决定）。
- **平台差异**：无。
- **验收**：WP7 needs-extra「names stations with their map description」；suggestions「stop.name/facilities 断言」。
- **依据**：SRV:1545-1558,1870-1887；MAP §3.6。

### REQ-SUG-018 候选路由失败容错

- **行为**：路线候选与无路线候选两处均 try/catch：generateRoutes/legFrom 抛错或无结果→跳过该候选，不中断 bestStop；全部失败→返回 null（needs 记日志/手动 404）。
- **触发/前置**：路由异常（routeMode 非法、无路网、插件位置在图外等）。
- **错误/边界/降级**：不重试/不等待；错误不写日志（CLEANUP-07 观测缺口）。
- **平台差异**：无。
- **验收**：WP7 needs-extra「survives a router that cannot plan candidates (both best-stop catch arms)」。
- **依据**：SRV:1630-1658,1661-1690。

### REQ-SUG-020 Suggestion schema 与 nodeUid 剥离

- **行为**：Suggestion={id:string,kind:'fuel' / 'rest' / 'service',reason:string,stop:{name,lngLat:[lng,lat],facilities:string[],distance,duration,detour?,detail?},nodeUid:bigint（内部）}；WS suggestion/hello.suggestion/POST /api/suggest 响应均剥离 nodeUid（{...suggestion,nodeUid:undefined} 或返回 shown）；字段线格式以 UIAPI §2.6 为准。
- **触发/前置**：任何建议广播/响应。
- **错误/边界/降级**：bigint 不进入 JSON（防御 replacer 属死代码，WP7R 豁免）；未知字段客户端忽略（UIAPI §0.3）。
- **平台差异**：无。
- **验收**：WP7 suggestions「stop.nodeUid undefined」；http-routes hello/suggestion；UIAPI-106。
- **依据**：SRV:1489-1504,1703-1740,2695-2719,2835-2845。

### REQ-SUG-021 建议 id/reason/stop 字段生成

- **行为**：id=String(Date.now())（ms）；reason 由触发场景固定模板（§1.5）；stop 由 bestStop/restPlan 构造；同一需求重复生成时 id 不同；客户端不应依赖 id 持久。
- **触发/前置**：needs/手动。
- **错误/边界/降级**：Date.now 相同毫秒内多次生成→id 可能重复（单实例限制下概率低；手动覆盖时可能同 id）。
- **平台差异**：无。
- **验收**：WP7 suggestions（id 不直接断言，字段存在）；P3 TBD-SUG-021a。
- **依据**：SRV:1703-1706,1818-1830,2705-2719。

### REQ-SUG-022 reason 文案目录

- **行为**：精确模板（§1.5）：Fuel at N%、Damage N% (worst). Get it repaired、Rest stop on your route、Too early: wait at the last stop、Use your spare time to rest、Rest needed in X、Easiest X to add to your route、Nearest X（X∈fuel/rest area/mechanic）。数值取整规则：fuel/damage 用 Math.round；rest 用 fmtMin（h/min 文本）。
- **触发/前置**：各建议路径。
- **错误/边界/降级**：模板变更属于对外契约变更（客户端可能显示）；不得本地化（英文）。
- **平台差异**：无。
- **验收**：WP7 suggestions「reason contains Fuel at / Rest needed in」；job-extra「Too early」；job-delivery（三种 rest reason）；needs-extra（Nearest/Easiest）。
- **依据**：SRV:1754,1770,1827-1829,1840,1709-1713（猜：1703-1713 区域），2711-2713。

### REQ-SUG-023 建议语音文本生成规则

- **行为**：voice.suggestions 且 voice.output≠off 时 say(text, urgent=false)：text=规整 reason（去第一个 “. ” 后内容、%→“ percent”）+“. ”+what（A fuel station/A rest area/A service station）+extra（detour 非空且有 route：<90→“, on your way”；≥90→“, about max(1,round(detour/60)) minutes extra”）+“, ”+结尾（auto→“has been added to your route”；ask→“tap Add to route to go there”）+“.”。
- **触发/前置**：建议生成成功后。
- **错误/边界/降级**：voice.suggestions=false/输出 off→无语音；detour 缺失或无 route→无 extra；文本长度由 reason 决定。
- **平台差异**：pc/device 通道见 §2.12/PLAT。
- **验收**：WP7 suggestions「speaks it（A fuel station/tap Add to route）」；needs-extra「speaks route-aware suggestion details（on your way|minutes extra）」。
- **依据**：SRV:1694-1739,2040-2057。

### REQ-SUG-024 stop 单位（distance/duration/detour/detail）

- **行为（ADR-017 定稿）**：distance=display distance（physical metre×MAP_SCALE）；duration=display time（physical second×MAP_SCALE；rest-plan=plan.etaMin×60）；detour=display time（physical second×MAP_SCALE；rest-plan=0；无路线省略）；detail 仅 rest-plan（plan.detail）。UIAPI §2.6 已定稿，字段单位均为 display 标称单位（physical×20），不是 game unit/physical metre。
- **触发/前置**：建议构造。
- **错误/边界/降级**：physPerLine 换算依赖 route；无路线 duration/distance 直接用 remapped 路由结果×20。
- **平台差异**：无。
- **验收**：WP7 suggestions「distance>0/duration≥0/detour≥0」；UIAPI §2.6 表格；P3 TBD-SUG-024a（单位换算黄金值）。
- **依据**：SRV:1545-1558,1554-1556,1820-1834；UIAPI §2.6。

### REQ-SUG-025 hello 重发与 suggestion 广播

- **行为**：新 dashboard 连接时 hello.suggestion=当前 suggestion（无 nodeUid）或 null；ask 生成时广播 {type:'suggestion',suggestion:对象}；accept/dismiss/auto 后广播 {type:'suggestion',suggestion:null}。
- **触发/前置**：连接建立/建议生命周期变化。
- **错误/边界/降级**：连接建立到 hello 之间无建议变更的原子性（单线程顺序即可）；auto 模式只广播 null（CLEANUP-06）。
- **平台差异**：无。
- **验收**：WP7 needs-extra「re-sends them in hello」；WP7 suggestions（accept/dismiss 后 null）；UIAPI-102/106。
- **依据**：SRV:1703-1740,1842-1858,2835-2845。


### REQ-SUG-030 单实例与替换规则

- **行为**：全局唯一 suggestion；needs 检查在 suggestion 非 null 时 return；手动 POST /api/suggest 例外：不论当前是否有 suggestion/模式/quiet，直接覆盖并广播；accept/dismiss 清空后释放单实例。
- **触发/前置**：needs/手动/生命周期事件。
- **错误/边界/降级**：手动覆盖不检查 heading/dismissedUntil/mode（CLEANUP-02）；同一时刻最多一个待处理建议。
- **平台差异**：无。
- **验收**：WP7 suggestions 全文件（dismiss 后不再建议）；http-routes 无数据时 accept/dismiss 200。
- **依据**：SRV:1505,1739-1745,2688-2719。

### REQ-SUG-031 ask 模式

- **行为**：生成建议后广播 suggestion 对象（无 nodeUid）并语音（若开），等待客户端 POST accept/dismiss；不自动修改路线。
- **触发/前置**：settings.suggestions='ask'（默认）。
- **错误/边界/降级**：客户端不响应则建议一直 pending（直至同 kind 被手动替换/服务重启/客户端 accept/dismiss）；无超时/自动过期。
- **平台差异**：无。
- **验收**：WP7 suggestions「suggests a fuel stop…」「suggests a rest stop…」；needs-extra「speaks…re-sends in hello」。
- **依据**：SRV:1739-1740,1848-1852,2684-2694。

### REQ-SUG-032 auto 模式

- **行为**：生成建议后立即 await acceptSuggestion()（waypoint 加入+replan），并广播 suggestion:null；语音结尾用 “has been added to your route”；不向客户端暴露建议对象。
- **触发/前置**：settings.suggestions='auto'。
- **错误/边界/降级**：accept 后 replan 失败不回滚（CLEANUP-04）；replan 期间 routing_busy=true；auto 下客户端无法看到建议详情（CLEANUP-06）。
- **平台差异**：无。
- **验收**：WP7 suggestions「auto-accepts a repair suggestion into the route」；job-extra「suggests a required rest stop and auto-accepts it」。
- **依据**：SRV:1735-1740,1842-1858。

### REQ-SUG-033 off 模式

- **行为**：settings.suggestions='off' 时 needs 检查第一条件即 return（不生成/不广播/不语音）；手动 /api/suggest 仍可用；动作（engine/refuel）不受影响；Enter 动作提示不受影响（actionPrompt 独立）。
- **触发/前置**：用户设置。
- **错误/边界/降级**：off 与 fuel/rest/damage.enabled=false 的区别：off 跳过全部 needs；enabled=false 只跳过对应 kind。
- **平台差异**：无。
- **验收**：WP7 controls 用 suggestions:off 避免干扰；suggestions 其他用例切回 ask。
- **依据**：SRV:83,1741-1745。

### REQ-SUG-034 accept 副作用

- **行为**：POST /api/suggestion/accept → acceptSuggestion()：若无 suggestion→200 no-op；否则：保存 s；suggestion=null；广播 suggestion:null；waypoints.push({id:newId(),kind:s.kind,name:s.stop.name 去 “ · on your route” 后缀,nodeUid:s.nodeUid,lngLat:s.stop.lngLat})；await replan()；返回 200 {}。
- **触发/前置**：客户端点击 Add/自动模式。
- **错误/边界/降级**：replan 失败不回滚（waypoint 已加入）；无重复接受保护（第二次 no-op）；无语音确认。
- **平台差异**：无。
- **验收**：WP7 suggestions「accepting one into the route（rest）」；http-routes accept 200；job-extra auto rest 路线含 rest。
- **依据**：SRV:1842-1858,2684-2688。

### REQ-SUG-035 dismiss 副作用

- **行为**：POST /api/suggestion/dismiss → 若有 suggestion：dismissedUntil[kind]=Date.now()+15×60×1000；suggestion=null；广播 suggestion:null；返回 200 {}。无 suggestion：仅广播 null、200。
- **触发/前置**：客户端点击忽略。
- **错误/边界/降级**：dismiss 只抑制同 kind 15 分钟（燃料/修理/休息各自独立）；不写持久化；重复 dismiss 顺延（若有新 suggestion）。
- **平台差异**：无。
- **验收**：WP7 suggestions「dismissing it silences that kind of suggestion」；job-delivery/job-extra dismiss 后继续。
- **依据**：SRV:1506-1510,2688-2694。

### REQ-SUG-036 quietAfterStop 与到达影响

- **行为**：NAV 判定到达 fuel/rest/service 站点（中间站或终点）时调用 quietAfterStop(kind)：dismissedUntil[kind]=max(当前,now+30×60×1000)；此后该 kind 30 分钟不生成建议（避免“进站时又建议同一个需求”）。到达事件/语音由 NAV/UIAPI 触发。
- **触发/前置**：到达经由 journey 判定（REQ-NAV-036/UIAPI-137）。
- **错误/边界/降级**：非 fuel/rest/service 目的地（job/point）不 quiet；quiet 与 dismiss 取 max；不持久化。
- **平台差异**：无。
- **验收**：WP7 driving「announces arrival…」间接；suggestions「dismiss silences」；P3 TBD-SUG-036a（quiet 30min 精确断言）。
- **依据**：SRV:1694-1699,2228-2260。

### REQ-SUG-040 restPlan 消费契约

- **行为**：restPlan() 返回 type=required|spare|wait、stop、etaMin（游戏分钟）、detail 或 null；SUG 只读消费（不修改 plan）；null 条件：rest.enabled=false / rest.planOnRoute=false / route 不存在 / route.stops 已含 rest / routeProgress null / 无可用 parking 站点（含 prefer 过滤）/ deliveryTiming 不满足。算法属 NAV。
- **触发/前置**：needs 检查（rest 分支）、state.restPlan（10 Hz）。
- **错误/边界/降级**：plan 为 null 时走回退 bestStop rest（REQ-SUG-044）；plan.etaMin 超阈值不生成。
- **平台差异**：无。
- **验收**：WP7 job-delivery「suggests a rest plan while driving a job route」「plans waiting and resting…（四种 plan 类型）」；job-extra「suggests a required rest…」。
- **依据**：SRV:1396-1490,1786-1845；NAV-036。

### REQ-SUG-041 rest-plan 建议触发条件

- **行为**：plan 非 null 且 plan.etaMin≤settings.rest.thresholdMin（默认 60）且 now>dismissedUntil.rest 且 route 无 rest 停靠点（heading 已提前 return）→ 构造 route-aware 建议；auto→接受，ask→广播。
- **触发/前置**：needs 检查在 fuel/damage 之后。
- **错误/边界/降级**：阈值边界（≤）包含等于；阈值很大时（如 100000）总能触发（测试用）；route 已有 rest 停靠点→跳过。
- **平台差异**：无。
- **验收**：WP7 job-delivery「…becomes a suggestion at the warning threshold」；job-extra「suggests a required rest stop…」。
- **依据**：SRV:1786-1845。

### REQ-SUG-042 rest-plan 建议字段构造/三种 reason

- **行为**：suggestion={id:String(now),kind:'rest',reason: required→'Rest stop on your route'/wait→'Too early: wait at the last stop'/spare→'Use your spare time to rest',stop:{name=stopName(plan.stop),lngLat,facilities,distance=physToStop×20,duration=plan.etaMin×60,detour:0,detail=plan.detail},nodeUid:plan.stop.nodeUid}；physToStop 计算见 §2.8；日志 “suggest rest (type): name in N min”。
- **触发/前置**：rest-plan 建议。
- **错误/边界/降级**：route.onRoute 找不到对应 stop→distance=0；detail 必须透传（客户端展示）。
- **平台差异**：无。
- **验收**：WP7 job-extra「Too early detail truthy」；job-delivery「三种 reason 之一 + stop.detail truthy」。
- **依据**：SRV:1786-1845。

### REQ-SUG-043 rest-plan auto 接受

- **行为**：auto 模式下 rest-plan 建议直接 acceptSuggestion（加入 rest waypoint+replan），广播 suggestion:null；语音结尾 “has been added to your route”。
- **触发/前置**：auto+rest-plan 触发。
- **错误/边界/降级**：同 REQ-SUG-032；接受后 heading('rest') 不成立（waypoint 尚未加入 route.stops？加入后成立）；下一次 needs 检查因 suggestion 已清空可继续其它 kind。
- **平台差异**：无。
- **验收**：WP7 job-extra「suggests a required rest stop and auto-accepts it，then suggests a wait」。
- **依据**：SRV:1843-1852,1842-1858。

### REQ-SUG-044 无 plan 回退 bestStop rest

- **行为**：无 restPlan 且 rest.enabled 且 ch.rest.stop 为 number 且 0≤restMin≤rest.thresholdMin 且 now>dismissedUntil.rest → suggest('rest', 'Rest needed in ' + fmtMin(restMin))（bestStop 选择候选；语音/auto/ask 同通用规则）。
- **触发/前置**：无路线/无 plan/planOnRoute=false 等。
- **错误/边界/降级**：restMin 负数/缺失→不触发；无候选→日志；rest 已在 route→heading 提前 return。
- **平台差异**：无。
- **验收**：WP7 suggestions「suggests a rest stop without a route plan（Rest needed in）」；job-delivery「no route → restPlan null」。
- **依据**：SRV:1832-1845。

### REQ-SUG-050 action prompt 触发条件

- **行为**：state.here 非 null 当且仅当 actionPrompt.enabled && pluginConnected && !paused && placement 存在 && abs(speed)≤1.5 m/s && 存在满足 DLC guard 且在半径内的 spot；否则 null。
- **触发/前置**：10 Hz state 计算。
- **错误/边界/降级**：暂停/断线/移动/无站点/禁用→null；不影响 needs 检查的 placeHere 抑制（两者同函数）。
- **平台差异**：无。
- **验收**：WP7 suggestions「detects the Enter spots…（moving/paused/disabled→null）」；needs-extra「does not suggest while standing（here 非 null）」。
- **依据**：SRV:1944-1952,2297-2353；TEL-038。

### REQ-SUG-051 spot 表生成与识别

- **行为**：server 启动时遍历 prefabDescriptions：spawnPoints type 3→fuel、4→service；公司 prefab 且 type∈{1,2,9,13,19,20,21,23,25}→company；triggerPoints action∈{hud_parking,parking_car}→（公司内 company / 否则 sleep）；每点 toMapPosition 转世界坐标（失败跳过）；记录 dlcGuard；启动日志 “action spots: N (…)”。识别时按 d/半径 归一化最小且 d≤半径、guardOk。
- **触发/前置**：启动装载（MAP 数据）。
- **错误/边界/降级**：缺 prefab 描述/节点→跳过；DLC 未拥有→guardOk false；半径常量见 §1.3。
- **平台差异**：无。
- **验收**：WP7 suggestions「detects the Enter spots at companies, pumps and parking places」；needs-extra「finds a station action spot at a fuel station」。
- **依据**：SRV:1889-1945；MAP §3.5。

### REQ-SUG-052 state.here schema 与 action 映射

- **行为**：here={kind:'company' / 'fuel' / 'service' / 'rest',name:string,action:string,needEngineOff:boolean,engineOn:boolean,jobPlace:boolean}；action 映射见 §2.9.3；name 规则见 §2.9.3；engineOn=!!engine.enabled；jobPlace 仅 company 且当前 job 装/卸点。
- **触发/前置**：state 10 Hz。
- **错误/边界/降级**：无需要时字段缺失（here=null）；字段类型固定（boolean/string）。
- **平台差异**：无。
- **验收**：WP7 suggestions「here 字段类型断言/company jobPlace」；needs-extra「action 名称断言」。
- **依据**：SRV:1955-1991,2297-2353；UIAPI §2.4（here 表）。

### REQ-SUG-053 company spot 语义

- **行为**：公司点：name=公司名+城市名（companyNames/cities fallback token）；action=isDest?'Deliver cargo':isSource?'Load cargo':'Company'；needEngineOff=false；jobPlace=isDest||isSource。isDest=jobInfo.companyId/cityId 与公司 token/cityToken 相同；isSource=sourceCompanyId/sourceCityId。
- **触发/前置**：停在与 job 相关的公司点。
- **错误/边界/降级**：无 job→Company/jobPlace=false；公司名/城市缺失→token 回退。
- **平台差异**：无。
- **验收**：WP7 suggestions「company spot 断言」；P3 TBD-SUG-053a（Deliver/Load/Company 三态）。
- **依据**：SRV:1955-1971。

### REQ-SUG-054 非 company spot 命名/needEngineOff

- **行为**：sleep→kind rest；name=600 ATS 米内最近 service area 的 stopName，否则 fallback（fuel:'Fuel station'/service:'Service station'/rest:'Parking'）；action=fuel→Refuel/service→Repair/rest→Sleep；needEngineOff=(kind!=='service')（fuel/rest true，service false）；jobPlace=false。
- **触发/前置**：停在泵/服务区/停车点。
- **错误/边界/降级**：附近无 service area→fallback 名；sleep 与 rest 语义合并。
- **平台差异**：无。
- **验收**：WP7 needs-extra「station naming/action 断言」；P3 TBD-SUG-054a（三 kind 名称/action）。
- **依据**：SRV:1971-1991。

### REQ-SUG-060 action:engine 状态机

- **行为**：见 §2.10.1：engineBusy 防重入；目标=want??当前取反；已达标→no-op；OFF 两段（engine→2000ms→engineelect→2000ms）；ON 多段（电门→1500ms→400ms→engine hold700→4000ms→ignitionstrt hold1500→4000ms）；结束日志；finally 解锁。
- **触发/前置**：dashboard {action:'engine',want?}（UIAPI-114）。
- **错误/边界/降级**：插件离线/暂停→等待超时后结束（无 ack）；并发请求丢弃；不会重复第二轮。
- **平台差异**：无。
- **验收**：WP7 controls 4 个 engine 用例（off fallback/start 两段/toggle/no-op）。
- **依据**：SRV:2757-2793,2859-2863；UIAPI-114。

### REQ-SUG-061 action:refuel 开始/停止/进度

- **行为**：无会话时启动并广播 refuel active:true；有会话时置 stop=true（停止）；循环与判据见 REQ-SUG-062；finally 清会话、广播 active:false+pct=fuelPct()、日志。
- **触发/前置**：dashboard {action:'refuel'}（UIAPI-115）。
- **错误/边界/降级**：无插件/无遥测→仍广播开始/结束；重复消息=停止；不校验是否在加油站。
- **平台差异**：无。
- **验收**：WP7 controls「refuels to full…（pct≈100）」「stops when driver taps again」「stops when drives off」「without known capacity（pct null）」；dlc-timers「4 minute limit」。
- **依据**：SRV:2794-2830,2865-2866；UIAPI-112/115。

### REQ-SUG-062 refuel 循环判据

- **行为**：每轮 press activate hold=1500 + sleep 500；油量涨>0.005 L 记活跃；cap>0 且 fuel≥cap×0.995→满停止；距上次上涨 >（开始后 6 s 内 6000 ms，之后 3500 ms）→停止；abs(speed)>1→停止；总时长≥240000 ms→停止。
- **触发/前置**：refuel 会话进行中。
- **错误/边界/降级**：无 cap→无“满”判据；fuel 缺失→按 0 处理；游戏暂停→仍按停涨/超时结束。
- **平台差异**：无。
- **验收**：WP7 controls「no capacity → 6 s grace」；dlc-timers「6 s/3.5 s grace」「4 minute limit」；P3 TBD-SUG-062a（精确计时）。
- **依据**：SRV:2810-2824。

### REQ-SUG-063 refuel 与引擎/暂停/断线交互

- **行为**：开始时若引擎运行→engineSwitch('off')+sleep 500（游戏要求熄火）；暂停游戏无特殊处理（press 无效，最终停涨/超时结束）；插件断线→pressPlugin 静默丢弃，循环继续至停涨（6 s）或 4 分钟上限后结束并广播。
- **触发/前置**：refuel 会话。
- **错误/边界/降级**：engineSwitch 可能耗时（最多约 4 s）后才开始循环；若引擎无法关闭仍会开始按 Enter（游戏可能无效，最终停涨结束）。
- **平台差异**：无。
- **验收**：WP7 controls「refuels to full（先 engine 后 activate）」；P3 TBD-SUG-063a（断线/暂停降级）。
- **依据**：SRV:2806-2809,2824；TEL-062。

### REQ-SUG-064 动作命令解析/无 ack/降级

- **行为**：dashboard WS 消息 try/catch；action==='engine'→engineSwitch(want on/off/undefined)；action==='refuel'→refuelFull()；press 消息转发（TEL-060）；未知字段/未知 action 忽略；所有动作命令无成功/失败回包、无消息 id、无重试/队列。
- **触发/前置**：任意 dashboard 客户端（局域网无鉴权）。
- **错误/边界/降级**：插件离线→命令静默丢弃/超时；客户端只能从 state/refuel 消息推断；多客户端并发按事件循环顺序执行（engine 防重入、refuel 单例）。
- **平台差异**：无。
- **验收**：WP7 controls/http-routes malformed 容忍；P3 TBD-SUG-064a（无插件命令）。
- **依据**：SRV:2844-2866；UIAPI-113/114/115 @pending。

### REQ-SUG-070 建议语音触发/通道

- **行为**：suggest() 成功且 voice.suggestions=true 时 say(文本, urgent=false)；voice.output=pc→pcTts.speak（本机）；device→广播 {type:'say',text,urgent,rate,volume}；off→静默；文本生成见 REQ-SUG-023；不因语音失败影响建议状态。
- **触发/前置**：建议生成。
- **错误/边界/降级**：voice.output 非法值走 else（device）分支（UIAPI-119 @pending）；无客户端时 device 消息无人接收。
- **平台差异**：pcTts 引擎实现平台相关（REQ-PLAT）。
- **验收**：WP7 suggestions「speaks it（say.text 断言）」；needs-extra「speaks route-aware details」；controls 用 voice off 静音。
- **依据**：SRV:1694-1739,2040-2057；UIAPI-119；PLAT。

### REQ-SUG-071 到达/过站语音

- **行为**：到达中间站（NAV 触发）→若 voice.stops：say('Stop reached: <name>.'）；到达终点（8 s 确认后）→若 voice.stops 且未说过：say('You have arrived at <name>.'）；随后 quietAfterStop/广播 arrived/清路线（NAV/UIAPI）。
- **触发/前置**：到达判定（REQ-NAV-036/UIAPI-137）。
- **错误/边界/降级**：voice.stops=false→无语音但 quiet/arrived 仍发生；offRoute 语音（Recalculating）属 NAV。
- **平台差异**：无。
- **验收**：WP7 driving「announces arrival and speaks」；job-extra「arrival at job destination」。
- **依据**：SRV:2228-2260,2040-2057。

### REQ-SUG-072 arrived/suggestion/refuel 消息触发

- **行为**：suggestion 消息（建议生命周期/hello）、refuel 消息（加油会话）、arrived 消息（到达）与 say 消息（语音）由本域/NAV 触发；字段线格式由 UIAPI 定义（§2.6/§2.7）；本域不新增消息类型。
- **触发/前置**：对应事件。
- **错误/边界/降级**：无 ack/重传；断线期间的消息不补发（UIAPI-116）。
- **平台差异**：无。
- **验收**：WP7 suggestions/controls/driving；WP8 客户端消费；UIAPI-106/108/112。
- **依据**：SRV:1703-1740,1842-1858,2228-2260,2794-2830；UIAPI。

### REQ-SUG-073 TTS/设备语音边界

- **行为**：服务端只负责 say 文本与触发；输出通道（pc 本机 TTS / dashboard 设备 TTS）由 settings.voice.output 与 PLAT/UIAPI 实现；TTS 失败不重试、不影响建议/动作。
- **触发/前置**：say 调用。
- **错误/边界/降级**：pcTts 平台差异（macOS say/Piper、Windows PowerShell）；设备语音由客户端播放。
- **平台差异**：REQ-PLAT。
- **验收**：WP7 http-routes voices/test、driving 语音；WP8 voice 消费；UIAPI-119；PLAT。
- **依据**：SRV:2040-2057；PLAT；UIAPI-119。

### REQ-SUG-080 无候选/无位置/路由失败降级

- **行为**：无位置/无车辆状态→bestStop null；无满足偏好候选→null；候选路由全失败→null；结果：needs 记日志 “need <kind> (<reason>) but no reachable stop found” 并继续检查下一 kind（fuel→damage→rest）；手动 /api/suggest→404 {error:'Nothing found nearby'}。
- **触发/前置**：异常/无数据环境。
- **错误/边界/降级**：不重试/不降级到其它偏好；无错误日志细节（路由异常被 catch 吞掉）。
- **平台差异**：无。
- **验收**：WP7 needs-extra「logs and skips a suggestion when there is no position」「survives a router that cannot plan candidates」；suggestions「404 without truck position」。
- **依据**：SRV:1535-1538,1630-1690,1697-1701,2695-2722。

### REQ-SUG-081 断线/暂停门控

- **行为**：pluginConnected=false 或 paused=true：needs 检查 return（不生成）；placeHere→null；suggestion pending 保留；HTTP accept/dismiss 不检查连接状态仍生效（accept 触发 replan 可能失败/409）；actions 命令仍可接收但等待超时。
- **触发/前置**：插件断线/游戏暂停。
- **错误/边界/降级**：dashboard 仍显示旧 suggestion；恢复连接后 needs 检查恢复（≥5 s）。
- **平台差异**：无。
- **验收**：WP7 suggestions「paused→here null」；bootstrap-defaults 无插件启动；P3 TBD-SUG-081a。
- **依据**：SRV:1739-1945,2214-2285；TEL-005/006。

### REQ-SUG-082 并发/重入

- **行为**：engineBusy 防引擎动作重入（并发丢弃）；refuelState 单例（第二次=停止）；checkNeeds 无显式重入锁（5 s 节流 + suggestion 单实例，但异步 await 期间可能被下一次检查进入——CLEANUP-01）；routing_busy 门控 needs（避免与 replan 并发）；accept 后的 replan 与用户动作按事件循环顺序。
- **触发/前置**：多客户端/连续命令。
- **错误/边界/降级**：checkNeeds 重入可能导致两个 bestStop 并发、后完成的覆盖前一个建议（理论竞态，P1 未测）。
- **平台差异**：无。
- **验收**：WP7 controls（engine 防重入/refuel 停止）；P3 TBD-SUG-082a（并发 needs）。
- **依据**：SRV:1505,1739-1745,2757-2758,2794-2797。

### REQ-SUG-083 竞态/陈旧建议

- **行为**：建议生成后路线可能变化（replan/到达/新目的地），但建议对象不刷新（distance/detour/nodeUid 为生成时值）；accept 使用存储的 nodeUid/lngLat/name 加入 waypoint；heading 检查只在生成时做。
- **触发/前置**：建议 pending 期间路线变化。
- **错误/边界/降级**：可能接受已不合适/更远的停靠点（CLEANUP-03）；dismiss/quiet 无影响。
- **平台差异**：无。
- **验收**：P3 TBD-SUG-083a（pending 时 replan 后 accept 行为）；无 P1 直接测试。
- **依据**：SRV:1505,1742,1842-1858。

### REQ-SUG-084 性能/节流

- **行为**：needs 每 ≥5 s 一次（插件帧驱动）；每次最多 5 条候选真实路由（串行 await）；rest-plan 建议无额外路由；建议计算不阻塞事件循环的同步段（仅 JSON/距离计算），路由为异步；手动 /api/suggest 每次同样 top5。
- **触发/前置**：正常驾驶。
- **错误/边界/降级**：候选路由串行、无超时/取消（CLEANUP-07）；路由慢时建议延迟；5 s 节流可能在路由完成前再次触发（重入，CLEANUP-01）。
- **平台差异**：无。
- **验收**：WP7 各用例运行时长（<60 s/用例）；P3 TBD-SUG-084a（延迟预算）。
- **依据**：SRV:1511,1739-1860,2280-2284。

### REQ-SUG-085 安全边界

- **行为**：建议/动作相关 HTTP（POST /api/suggest、/api/suggestion/accept、/api/suggestion/dismiss）与 WS 入站（press/action）无鉴权/无速率限制（整机 dashboard 模型，UIAPI-131）；局域网任意客户端可触发建议、接受/忽略、引擎/加油动作（会影响游戏）。
- **触发/前置**：局域网访问。
- **错误/边界/降级**：当前安全模型=同网段信任；建议/动作无审计日志（console 仅 connected/建议/动作结果）；属产品安全决策（REQ-UIAPI/NFR）。
- **平台差异**：无。
- **验收**：WP7 无鉴权行为（所有用例直接调用）；安全测试属 NFR/P6。
- **依据**：SRV:2684-2722,2832-2866；UIAPI-131。

### REQ-SUG-086 日志/可观测

- **行为**：启动日志 action spots 统计；建议成功/失败日志；rest plan 建议日志；engine 结果日志；refuel done 日志；voice 文本日志。无指标（建议数/接受率/候选路由耗时/错误计数）。
- **触发/前置**：运行期。
- **错误/边界/降级**：路由异常被静默 catch（无日志）；无建议生命周期审计。
- **平台差异**：无。
- **验收**：WP7 suggestions/needs-extra（日志文本部分间接）；P3 TBD-SUG-086a（日志断言）。
- **依据**：SRV:1697-1709,1837-1839,1939-1943,2780-2782,2825,2049。

### REQ-SUG-090 与 REQ-TEL 边界

- **行为**：SUG 消费 TEL 派生值（fuelPct/damageInfo/rest.stop/deliveryTiming/restPlan 输入/placeHere 输入/pluginConnected/paused）；TEL 拥有阈值输入的遥测语义与 Q1 崩溃风险（TEL-CLEANUP-01）。SUG 不重复定义 channel/单位。
- **触发/前置**：跨域。
- **错误/边界/降级**：Q1 未确认前，SUG 功能测试需容忍 server 进程中断（TBD app-server）；TEL 的 fuelPct 无单位/取整问题由 TEL 定义，SUG 只按结果使用。
- **平台差异**：无。
- **验收**：TEL 映射（WP7 遥测用例）+ SUG 用例共用同一 fake plugin 帧；TRACEABILITY-SUG §3。
- **依据**：TEL §2.7/§6；SRV:1739-1860。

### REQ-SUG-091 与 REQ-UIAPI 边界

- **行为**：UIAPI 拥有 suggestion/refuel/arrived/say 消息线格式、settings schema、HTTP 端点规格；SUG 提供业务语义（reason/字段/触发/副作用）。字段名冲突以 UIAPI 为准；auto 无对象广播/无 ack 是当前行为（UIAPI-106/113/114/115 @pending 由 SUG 记录）。
- **触发/前置**：跨域。
- **错误/边界/降级**：若 UIAPI 决定 auto 需广播建议对象/增加 ack，SUG 需同步（Q3/Q10）。
- **平台差异**：无。
- **验收**：WP7 suggestions/controls/http-routes + WP8 消费；UIAPI-106/112/113/114/115/136。
- **依据**：SRV:1489-1504,1703-1740,2684-2722,2794-2830；UIAPI。

### REQ-SUG-092 与 REQ-NAV 边界

- **行为**：NAV 拥有 restPlan/tripPlan/route/routeProgress/onRoute/deliveryTiming/到达与偏航判定/语音短语与时机算法；SUG 消费 restPlan 结果、tripPlan 经 deliveryTiming、route.onRoute 的 stop 索引（仅用于 distance），并触发 accept 后的 waypoint/replan（NAV 执行）。
- **触发/前置**：跨域。
- **错误/边界/降级**：restPlan 字段/语义变更需同步 §2.8；onRoute 结构变更需同步 physToStop。
- **平台差异**：无。
- **验收**：WP7 job-delivery/job-extra/driving/suggestions 内部依赖 NAV 测试；NAV 映射见 REQ-NAV。
- **依据**：SRV:1396-1490；NAV-036/037；TEL-033。

### REQ-SUG-093 与 REQ-WEB 边界

- **行为**：WEB 渲染建议卡片（Add/Dismiss）与 Enter 大按钮（Refuel/Repair/Sleep/Company/Deliver/Load、engine off 提示）；发送 press/action 命令。SUG 提供 state.here/state.suggestion/refuel 消息/route/arrived 与动作语义；不定义 UI 布局/按钮文案。
- **触发/前置**：dashboard 使用。
- **错误/边界/降级**：WEB 按钮动作组合（先 action:engine off 再 action:refuel）是 WEB 契约（UIAPI/WEB）；服务端不检查顺序。
- **平台差异**：无。
- **验收**：WP8 web/app-comms（suggestion/here/refuel）；WP7 suggestions/needs-extra 提供字段。
- **依据**：SRV:1944-2000,2684-2722,2741-2866；REQ-WEB/UIAPI。

### REQ-SUG-094 与 REQ-MAP/PARSER 边界

- **行为**：SUG 使用 MAP 的 serviceAreas/stops（含 x,y,facilities,description,dlcGuard,nodeUid）、prefabDescriptions（spawnPoints/triggerPoints）、companies、cities/countries（name/company 查找）、graph（node 可用/DLC）；不定义数据格式。
- **触发/前置**：启动装载/建议计算。
- **错误/边界/降级**：数据缺失→候选/spot 缺失（不兜底）；facilities 图标集以 MAP 为准（gas_ico/parking_ico/service_ico 等）。
- **平台差异**：无。
- **验收**：WP7 synthetic-map/game-docs-default（地图装载）；suggestions/needs-extra（真实地图候选）。
- **依据**：SRV:399,1889-1943；REQ-MAP §3.5-§3.6。

### REQ-SUG-095 与 REQ-PLAT/GLOSS 边界

- **行为**：语音引擎（PC TTS）由 PLAT 提供；单位/坐标沿用 ADR-017/GLOSS（game unit → map metre；display distance/time；game minute；ATS 坐标、WGS84）；MAP_SCALE=20 与 BASE_TZ_MIN 等常量由 TEL/GLOSS 固定。
- **触发/前置**：跨域。
- **错误/边界/降级**：语音引擎失败不影响建议逻辑；单位换算错误会影响 UI 展示（P5 回归）。
- **平台差异**：PLAT 平台相关（macOS/Windows TTS）。
- **验收**：http-routes voices/test、driving 语音；GLOSS 交叉引用。
- **依据**：SRV:2040-2057；PLAT；GLOSS §2-§4。

### REQ-SUG-CLEANUP-01 checkNeeds 无重入保护

- **现状**：checkNeeds 异步（await bestStop 可能 5 条路由），仅靠 lastCheck 5 s 节流与 suggestion 单实例；若一次检查耗时>5 s，下一次帧可再次进入（suggestion 仍 null），产生并发建议计算，后完成者覆盖。
- **影响**：重复路由、建议闪烁/覆盖；资源浪费。
- **建议**：加 checking 布尔或 Promise 单飞（P2 决策后正式 REQ）。

### REQ-SUG-CLEANUP-02 手动 /api/suggest 绕过模式/quiet/单实例

- **现状**：手动建议忽略 suggestions 模式（auto 下不自动接受）、dismissedUntil、heading、当前 suggestion（直接覆盖）；可无限调用无冷却。
- **影响**：与自动路径行为不一致；客户端可强制显示被忽略的 kind。
- **建议**：明确手动建议语义（是否允许覆盖/是否尊重 quiet）并在 UIAPI/SUG 定稿。

### REQ-SUG-CLEANUP-03 陈旧建议

- **现状**：建议 pending 期间路线变化不刷新 distance/detour/nodeUid；accept 使用旧值。
- **影响**：可能加入已不合适的停靠点；显示 detour 过期。
- **建议**：接受时重新校验/重算，或在 route 广播时清空/刷新 pending 建议。

### REQ-SUG-CLEANUP-04 accept 后 replan 失败无回滚

- **现状**：acceptSuggestion 先清空建议并 push waypoint，再 await replan；replan 失败/无位置时 waypoint 保留、route 可能为 null/旧，无错误回包。
- **影响**：route 与 waypoint 不一致；用户看不到失败原因。
- **建议**：失败回滚 waypoint 或返回错误（UIAPI 增加 ack/错误，Q10）。

### REQ-SUG-CLEANUP-05 建议/dismiss/quiet 不持久化

- **现状**：suggestion、dismissedUntil、refuelState、engineBusy 均进程内存；重启清零。
- **影响**：重启后同一需求立即重复建议；多实例无同步。
- **建议**：P2 决定是否需要持久化 dismiss/quiet（当前实现契约=不持久化）。

### REQ-SUG-CLEANUP-06 auto 模式无对象广播

- **现状**：auto 下 suggestion 对象从不广播（内部瞬时 pending 后 accept 并广播 null）；dashboard 只看到 route 变化与语音。
- **影响**：客户端无法展示“已自动添加”的卡片/撤销入口。
- **建议**：UIAPI/SUG 决策是否增加 “suggestion auto-added” 消息（Q3）。

### REQ-SUG-CLEANUP-07 候选路由串行 top5（延迟/无超时）

- **现状**：bestStop 对前 5 候选串行 await generateRoutes/legFrom；无超时/取消/并发；异常静默 catch。
- **影响**：地图大/路由慢时 needs 检查可 >5 s（触发重入 CLEANUP-01）；无观测。
- **建议**：并发/超时/指标（NFR-OBS）。

### REQ-SUG-CLEANUP-08 detour 90 阈值/单位易误解 + Q1 崩溃风险

- **现状**：detour 以 display time 存储（physical 秒×MAP_SCALE，ADR-017），90 为语音措辞阈值（display 秒）；文档/客户端若按 physical 秒理解会误用。另：TEL Q1（畸形遥测可能使 server 进程退出）会中断本域全部功能（@pending-app-server）。
- **影响**：语音文案阈值/客户端展示误解；Q1 未确认前 SUG 测试无法保证异常遥测下行为。
- **建议**：UIAPI §2.6 已定稿 detour 单位=display time（本文件按 ADR-017 记录）；app-server 实测 Q1 后补 SUG 异常遥测测试。


## 5. 算法规格/伪代码（P3/P4 必须逐公式实现）

### 5.1 bestStop 有路线分支

    if (truckLngLat() == null || truckState() == null) return null
    ok = stopFits(kind)
    show(s, distPhys, durSec, detourSec?) = {
      name: stopName(s, kind), lngLat: toLngLat(s.x, s.y),
      facilities: [...s.facilities],
      distance: distPhys * MAP_SCALE, duration: durSec * MAP_SCALE,
      detour: detourSec != null ? detourSec * MAP_SCALE : undefined,
      nodeUid: s.nodeUid }
    prog = routeProgress()
    if (route && prog):
      from = prog.nearestIndex
      secPerPhys = route.distance > 0 ? route.duration / route.distance : 0.05
      rangePhys = typeof ch['truck.fuel.range'] === 'number'
                  ? (ch['truck.fuel.range'] * 1000) / MAP_SCALE : Infinity
      restIn = ch['rest.stop']
      bbox = 剩余路线 line[from..] 的 lng/lat min/max；pad = 0.25
      for s in stops where ok(s) 且 toLngLat(s) 在 bbox±pad 内:
        bi = argmin over i in from..line.length-1 step 2 of metres(ll, line[i])
        off = bd * physPerLine
        along = (cum[bi] - cum[from]) * physPerLine
        if (kind=='fuel' && along+off > rangePhys*0.85) continue
        if (kind=='rest' && typeof restIn=='number' && restIn>=0
            && gameMinutesAlong(from, bi) > restIn - 5) continue
        cands.push({s, idx:bi, off, along, est: 2*off*secPerPhys + along*secPerPhys*0.02})
      cands.sort(by est asc)
      best = null
      for c in cands.slice(0, 5):
        try:
          toStop = (await generateRoutes(c.s.nodeUid, [settings.routeMode], ctx))[0]
          if (!toStop) continue
          detour = 2 * c.off * secPerPhys
          if (c.idx <= route.stopEnd[0]):
            onward = await legFrom(toStop, route.stops[0].nodeUid)
            if (onward) detour = max(0, toStop.duration + onward.duration
              - (cum[route.stopEnd[0]] - cum[from]) * physPerLine * secPerPhys)
          score = detour + c.along * secPerPhys * 0.02
          if (!best || score < best.detour + best.c.along*secPerPhys*0.02)
            best = { c, toSec: toStop.duration, toPhys: toStop.distanceMeters, detour }
        catch: continue
      if (best) return show(best.c.s, best.toPhys, best.toSec, best.detour)
      // 否则落下到无路线分支

### 5.2 bestStop 无路线分支

    [x,y] = fromWgs84ToAtsCoords(truckLngLat())
    near = stops.filter(ok).map(s => {s, d: hypot(s.x-x, s.y-y)})
                .sort(by d asc).slice(0,5)
    best = null
    for ({s} of near):
      try:
        r = (await generateRoutes(s.nodeUid, [settings.routeMode], ctx))[0]
        if (r && (!best || r.duration*MAP_SCALE < best.duration))
          best = show(s, r.distanceMeters, r.duration)
      catch: continue
    return best

### 5.3 checkNeeds（每插件帧，节流 ≥5 s）

    if (settings.suggestions==='off' || suggestion || routing_busy
        || !pluginConnected || tel.paused) return
    if (placeHere()) return
    heading(k) = route?.stops.some(s => s.kind === k)
    now = Date.now(); fp = fuelPct(); restMin = ch['rest.stop']
    if (settings.fuel.enabled && fp != null && fp <= settings.fuel.thresholdPct
        && now > dismissedUntil.fuel && !heading('fuel')):
       if (await suggest('fuel', 'Fuel at ' + Math.round(fp) + '%', now)) return
    dmg = damageInfo()
    if (settings.damage.enabled && dmg && dmg.max >= settings.damage.thresholdPct
        && now > dismissedUntil.service && !heading('service')):
       if (await suggest('service',
             'Damage ' + Math.round(dmg.max) + '% (' + dmg.worst + '). Get it repaired', now)) return
    if (heading('rest')) return
    plan = restPlan()
    if (plan && plan.etaMin <= settings.rest.thresholdMin && now > dismissedUntil.rest):
       physToStop = prog && onRoute.find(stop===plan.stop)
                    ? (cum[idx]-cum[prog.nearestIndex]) * physPerLine : 0
       suggestion = { id:String(now), kind:'rest',
         reason: required?'Rest stop on your route'
                 : wait?'Too early: wait at the last stop'
                 : 'Use your spare time to rest',
         stop: { name:stopName(plan.stop), lngLat:toLngLat(...), facilities:[...],
                 distance:physToStop*MAP_SCALE, duration:plan.etaMin*60,
                 detour:0, detail:plan.detail },
         nodeUid: plan.stop.nodeUid }
       log('suggest rest ('+plan.type+'): '+stopName(plan.stop)+' in '+fmtMin(plan.etaMin))
       if (settings.suggestions==='auto') await acceptSuggestion()
       else broadcast({type:'suggestion', suggestion:{...suggestion, nodeUid:undefined}})
       return
    if (!plan && settings.rest.enabled && typeof restMin==='number' && restMin>=0
        && restMin <= settings.rest.thresholdMin && now > dismissedUntil.rest):
       await suggest('rest', 'Rest needed in ' + fmtMin(restMin), now)

### 5.4 suggest（候选 + 建议对象 + 语音 + 模式）

    stop = await bestStop(kind)
    if (!stop) { log('need '+kind+' ('+reason+') but no reachable stop found'); return false }
    {nodeUid, ...shown} = stop
    suggestion = { id:String(now), kind, reason, stop:shown, nodeUid }
    log('suggest '+kind+': '+shown.name+' '+(shown.distance/1609).toFixed(1)+' game mi'
        + (shown.detour!=null ? ', detour '+fmtMin(shown.detour/60) : ''))
    if (settings.voice.suggestions):
       extra = shown.detour!=null && route
               ? (shown.detour<90 ? 'on your way'
                  : 'about '+max(1,round(shown.detour/60))+' minutes extra') : ''
       what = {fuel:'A fuel station', rest:'A rest area', service:'A service station'}[kind]
       say(reason.replace(/. .*$/, '').replace(/%/g,' percent') + '. ' + what
           + (extra ? ', '+extra : '') + ', '
           + (settings.suggestions==='auto' ? 'has been added to your route'
                                            : 'tap Add to route to go there') + '.')
    if (settings.suggestions==='auto') await acceptSuggestion()
    else broadcast({type:'suggestion', suggestion:{...suggestion, nodeUid:undefined}})
    return true

### 5.5 acceptSuggestion / dismiss / quiet

    acceptSuggestion():
      if (!suggestion) return
      s = suggestion; suggestion = null
      broadcast({type:'suggestion', suggestion:null})
      waypoints.push({ id:newId(), kind:s.kind,
                       name:s.stop.name.replace(/ · on your route$/, ''),
                       nodeUid:s.nodeUid, lngLat:s.stop.lngLat })
      await replan()

    POST /api/suggestion/dismiss:
      if (suggestion) dismissedUntil[suggestion.kind] = Date.now() + 15*60*1000
      suggestion = null
      broadcast({type:'suggestion', suggestion:null}); return 200 {}

    quietAfterStop(kind):
      if (kind in {fuel, rest, service})
        dismissedUntil[kind] = max(dismissedUntil[kind], Date.now() + 30*60*1000)

### 5.6 placeHere（10 Hz）

    if (!settings.actionPrompt.enabled || !pluginConnected || tel.paused) return null
    p = ch['truck.world.placement']; if (!p || abs(ch['truck.speed'] ?? 0) > 1.5) return null
    [x,y] = [p.pos[0], p.pos[2]]; engineOn = !!ch['truck.engine.enabled']
    best = null
    for s of spots:
      d = hypot(s.x-x, s.y-y)
      if (d > SPOT_RADIUS_M[s.kind] || !guardOk(s.dlcGuard)) continue
      score = d / SPOT_RADIUS_M[s.kind]
      if (!best || score < best.score) best = {s, score}
    if (!best) return null
    if (best.s.kind === 'company'):
      c = companyByPrefab[best.s.prefabUid]
      j = jobInfo()
      isDest = j && c.token === j.companyId && c.cityToken === j.cityId
      isSource = j && c.token === j.sourceCompanyId && c.cityToken === j.sourceCityId
      return { kind:'company',
               name: companyNames[c.token] + ', ' + cities[c.cityToken].name,
               action: isDest ? 'Deliver cargo' : isSource ? 'Load cargo' : 'Company',
               needEngineOff:false, engineOn, jobPlace: isDest || isSource }
    near = argmin over stops within 600 of stopName; kind = best.s.kind==='sleep'?'rest':best.s.kind
    return { kind, name: near ? stopName(near) : fallback[kind],
             action: {fuel:'Refuel', service:'Repair', rest:'Sleep'}[kind],
             needEngineOff: kind !== 'service', engineOn, jobPlace:false }

### 5.7 action:engine

    if (engineBusy) return
    engineBusy = true
    try:
      target = want ?? (engineRunning ? 'off' : 'on')
      if (target === 'off'):
         if (!engineRunning) return
         press('engine')
         if (!(await waitFor(!engineRunning, 2000))):
            press('engineelect'); await waitFor(!engineRunning, 2000)
      else:
         if (engineRunning) return
         if (!electricsOn):
            press('engineelect'); await waitFor(electricsOn, 1500); await sleep(400)
         press('engine', 700)
         if (!(await waitFor(engineRunning, 4000))):
            press('ignitionstrt', 1500); await waitFor(engineRunning, 4000)
      log('engine '+target+': '+(engineRunning?'running':'off')+(electricsOn?' (electrics on)':''))
    finally: engineBusy = false

### 5.8 action:refuel

    if (refuelState) { refuelState.stop = true; return }
    st = {stop:false}; refuelState = st
    broadcast({type:'refuel', active:true})
    try:
      if (engineRunning) { await engineSwitch('off'); await sleep(500) }
      cap = Number(cfg.truck?.['fuel.capacity']) || 0
      fuel() = Number(ch['truck.fuel.amount']) || 0
      lastFuel = fuel(); lastRise = Date.now(); t0 = Date.now()
      while (!st.stop && Date.now()-t0 < 240000):
        press('activate', 1500); await sleep(500)
        f = fuel()
        if (f > lastFuel + 0.005) { lastFuel = f; lastRise = Date.now() }
        if (cap && f >= cap*0.995) break
        if (Date.now()-lastRise > (Date.now()-t0 < 6000 ? 6000 : 3500)) break
        if (abs(ch['truck.speed'] ?? 0) > 1) break
      log('refuel done: ' + (cap ? Math.round(fuel()/cap*100) : '?') + ' %')
    finally:
      refuelState = null
      broadcast({type:'refuel', active:false, pct:fuelPct()})

---

## 6. 依据与源码/测试索引

| 主题 | 源码/文档 | P1 测试 | 备注 |
|---|---|---|---|
| 建议主流程/阈值/门控 | SRV:1487-1860,2280-2284 | WP7 suggestions（6）、needs-extra（9）、job-delivery（rest 2）、job-extra（rest 1） | 主证据 |
| bestStop 候选/绕路评分 | SRV:1527-1690 | WP7 suggestions「finds the best stop on a route」、needs-extra「router cannot plan」 | |
| 建议对象/文案/语音 | SRV:1694-1740,2040-2057 | WP7 suggestions/needs-extra（say） | |
| accept/dismiss/quiet | SRV:1506-1510,1694-1699,1842-1858,2684-2694 | WP7 suggestions（dismiss/accept）、job-extra/job-delivery（auto） | |
| restPlan 消费 | SRV:1396-1490,1786-1845；NAV-036 | WP7 job-delivery/job-extra | NAV 算法边界 |
| Enter 动作提示 | SRV:1889-2000 | WP7 suggestions「Enter spots」、needs-extra「station action spot」 | MAP 数据 |
| engine/refuel 动作 | SRV:2757-2830,2859-2866 | WP7 controls（9） | |
| HTTP 建议端点 | SRV:2684-2722 | WP7 http-routes「no data yet」、suggestions | UIAPI 线格式 |
| WS 消息 | SRV:2297-2370,2835-2845 | WP7 http-routes/routing/job-* | UIAPI |
| 设置来源 | SRV:78-148 | WP7 http-routes（settings merge） | UIAPI-006 |
| 地图/设施/公司 | 源数据（REQ-MAP） | WP7 synthetic-map/game-docs-default | 跨域 |
| 遥测输入 | REQ-TEL（fuelPct/damageInfo/rest/deliveryTiming） | WP7 routing/job-* + WP9 HARN | 跨域 |
| 覆盖率现状 | WP7R（第 2 轮 lines 97.13%/branches 87.52%，第 3 轮收尾） | — | 以最终轮为准 |

## 7. 未决问题（需 app-server/跨域定稿）

| # | 问题 | 影响 | 建议 |
|---|---|---|---|
| Q1 | TEL Q1：合法 JSON 异常形状是否致 server 进程退出（最小复现） | SUG 全部功能可能中断；异常遥测测试无法定稿 | app-server 用 WP7 harness sendRaw 实测并回报；SUG 测试补“异常后恢复”断言 |
| Q2 | detour 单位最终定稿：本文件按 display time（physical 秒×20，ADR-017）记录；90 为 display 秒阈值 | **已定稿**（ADR-017/UIAPI §2.6）；客户端与语音按 display 单位解释 | 关闭；后续仅随 ADR-017 变更 |
| Q3 | auto 模式是否应广播“已自动添加”的对象/消息（当前仅 null） | 客户端无法展示/撤销自动建议 | UIAPI/SUG 决策（CLEANUP-06） |
| Q4 | 手动 /api/suggest 是否应尊重 suggestions 模式/dismissedUntil/heading/单实例 | 行为不一致；客户端可绕过 | UIAPI/SUG 决策（CLEANUP-02） |
| Q5 | 建议/dismiss/quiet 是否需要持久化（重启保留） | 重启后重复建议；多实例 | P2 决策（CLEANUP-05）；当前契约=不持久化 |
| Q6 | checkNeeds 是否需要单飞/取消（防重入） | 并发建议/重复路由 | P2/NFR（CLEANUP-01） |
| Q7 | 建议 pending 期间路线变化是否刷新/失效建议 | 接受陈旧停靠点 | NAV/SUG 决策（CLEANUP-03） |
| Q8 | 动作命令是否需要 ack/失败反馈（UIAPI-113/114/115 @pending） | 用户无法得知引擎/加油是否成功 | UIAPI/app-server 决策（REQ-SUG-064） |
| Q9 | Enter 动作提示在 fuel 点点击后是否直接 action:refuel（当前 WEB 契约）还是先 press activate | 用户流程 | WEB/UIAPI 确认（REQ-SUG-093） |
| Q10 | 候选路由 top5 是否需要并发/超时/指标 | 建议延迟/重入 | NFR-OBS（CLEANUP-07） |
| Q11 | WP7 最终覆盖率与新增测试映射 | TRACEABILITY-SUG 的 P1 列 | app-server 第 3 轮完成后回填 |
| Q12 | server.ts 是否改为可导出工厂/接口（WP7R 缺陷 1） | 未来 server 接口锚点；TEL/SUG 都无法 import | P2 接口设计（Q12 同 TEL） |
| Q13 | quietAfterStop 的 kind 集是否只 fuel/rest/service（当前是） | 到达 job/point 不 quiet | 保持或扩展由 P2 决定 |
| Q14 | action:refuel 在暂停/断线时是否应立即结束而非空转到 6 s | 用户等待/无效请求 | P2 决策（REQ-SUG-063） |

## 8. 复跑/验收命令（P3/P5 交接）

    # 1) WP7 server 集成测试（需要真实 map：~/Library/Application Support/ATS Co-Driver/map）
    cd /Users/user_laptop/Workspace/ats-co-driver/src
    npx vitest run packages/apps/codriver/tests/server
    npx vitest run packages/apps/codriver/tests/server --coverage \
      --coverage.reportsDirectory=coverage-wp7
    node scripts/coverage-gate.mjs --report-only \
      --coverage-file coverage-wp7/coverage-final.json --file src/packages/apps/codriver/server.ts

    # 2) 插件侧输入契约（43 channel/WS/press）证据
    cd /Users/user_laptop/Workspace/ats-co-driver
    src/plugin/test/coverage.sh --clean --min-lines 100 --show-missed

    # 3) P3（clean-room Go server）建议域测试计划：
    #    - fake plugin 帧触发 fuel/damage/rest 建议（阈值/门控/顺序）
    #    - fake 地图数据构造候选（偏好/无路线/绕路评分/无位置 404）
    #    - fake dashboard 断言 suggestion/accept/dismiss/quiet/auto/hello
    #    - action:engine/refuel 状态机（含超时/停牌/断线）
    #    - Enter 动作提示（spot 生成/公司三态/非公司命名）

    # 4) P5 回归：真实游戏建议链路 + 语音/refuel/engine 动作 + REQ-BUG 无关

## 9. 维护规则

1. 设置字段/默认值变更 → 同步 §1.1、REQ-SUG-001..008 与 REQ-UIAPI §2.2。
2. 建议 schema/消息变更 → 以 UIAPI 为准，本文件 §2.4/§2.6 只记录来源语义。
3. restPlan/tripPlan 字段变更 → 同步 §2.8 与 REQ-NAV。
4. 地图 stops/facilities/prefab 数据变更 → 同步 §2.9.2 与 REQ-MAP。
5. app-server 确认 Q1-Q14 → 更新对应 REQ（去 @pending）与 TRACEABILITY-SUG §6。
6. P3 建立测试后回填 TBD-SUG-xxx 实际名；P4 Go 实现按 §5 伪代码逐行对照。
