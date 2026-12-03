# REQ-NAV — 服务端路由导航域需求（P2 草案）

| 项目 | 值 |
|---|---|
| 状态 | **草案（P2 提前调研；不改变 P1 优先级）**；2026-12-03 task-90 已按 ADR-017 唯一单位链修订 §0.3/§1/单位相关 REQ 注记（P2 评审 P0-001/002） |
| 编写 | 2026-12-03，nav agent（P1-WP3 owner） |
| 依据 | 原实现只读源码（可达 10 文件 + server.ts + libs/map/routing.ts + web/app.js 只读）；P1-WP3 测试与真实行为；docs/refactor/03-known-defects.md |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go 实现者 |
| 约束 | P3/P4 只能依据本目录 + 05-interfaces + 测试，不得阅读原代码；本文件描述**外部可观察行为**，内部算法单列"算法规格"并给出公式与样例 |
| 关联 | 04-requirements/README.md（规范）、03-known-defects.md（REQ-BUG）、TRACEABILITY-NAV.md（测试映射） |

**路径缩写**（本文件其余部分使用）：

| 缩写 | 真实路径 |
|---|---|
| NAV/ | src/packages/apis/navigation/ |
| NAV-ACTOR/ | src/packages/apis/navigation/domain/actor/ |
| NAV-INFRA/ | src/packages/apis/navigation/infra/ |
| SB | src/packages/apps/codriver/server.ts |
| AJ | src/packages/apps/codriver/web/app.js |
| RT | src/packages/libs/map/routing.ts |
| PJ | src/packages/libs/map/projections.ts |
| WP3 | src/packages/apis/navigation/domain/actor/tests/wp3-*.test.ts（P1 测试） |

## 0. 范围

### 0.1 覆盖范围（本域）

1. **路由生成与几何**：NAV-ACTOR/generate-routes.ts、route-step-builder.ts、guidance.ts、score-line.ts、game-state.ts。
2. **路线搜索算法**（被 NAV 调用的库）：RT + NAV-INFRA/routing/service.ts（缓存/线程池语义）+ NAV-INFRA/workers/find-route-worker.ts。
3. **POI 搜索**：NAV-ACTOR/search.ts。
4. **地图/路网索引装载**：NAV-INFRA/lookups/graph-and-map.ts、NAV/domain/lookup-data.ts。
5. **域事件/进度状态机**：NAV-ACTOR/detect-route-events.ts（P1 范围要求实现，当前 Co-Driver server 只使用其中的 calculateLocation）。
6. **服务端导航行为**（SB 中调用上述模块的部分）：路线计划/顺序/重规划、进度、ETA/校准、时区、交付窗口、休息计划、语音、偏航、到达/过站、junction view 数据。
7. **junction/lane 视图客户端阈值**（AJ）：本域只覆盖与导航数据相关的显示阈值；完整 Web UI 行为属 REQ-WEB。
8. **对外契约**：state.nav / pos / route / timing / restPlan / clockTz / arrived / say 等 WS 字段与 /api/route*、/api/job/earliest 等 HTTP 语义。

### 0.2 不在本域
建议（REQ-SUG）、语音引擎实现（REQ-PLAT）、HTTP/WS 传输框架与鉴权（REQ-UIAPI）、瓦片（REQ-MAP）、插件遥测语义（REQ-TEL）。本域只引用其输出字段。

### 0.3 单位与坐标约定（全局）

| 约定 | 说明 | 依据 |
|---|---|---|
| 游戏坐标 | x = east-west（米，游戏世界），y = 高度，z = 地图 y 轴；与 ATS/ETS2 内部坐标一致 | NAV-ACTOR/game-state.ts:16-44 |
| 经纬度 | WGS84 [lng, lat]（度）；路线几何、WS 的 p/lngLat 均为经纬度 | PJ、SB |
| 单位链（ADR-017 唯一链） | game unit（原始 X/Z）→ LCC 每轴 → map metre（东 19.6470、北 19.6884 m/unit）；**physical metre = map metre**；禁止“1 game unit≈1/20 physical m”反向表述 | ADR-017；REQ-MAP §1/046/050 |
| MAP_SCALE 与显示 | MAP_SCALE=20 仅把物理米显示为游戏世界里程/game miles、真实秒显示为游戏秒；**不是坐标/单位换算**；转弯倒计时/语音用物理米（=map metre），ETA 显示用游戏分钟 | SB:69；ADR-017；REQ-MAP-048 |
| 经纬度米（近似） | 路线 line/cum 的“经纬度米”为显示层平面近似（haversine），与 map metre 有纬度/投影差；进度/线评分使用时按近似标注 | ADR-017；SB:1213-1219 |
| 游戏分钟 vs 真实分钟 | 游戏时钟约 20x 真实时间；城市内约 3x（CITY_TIME_SCALE） | SB:1059 |
| 时间单位 | 游戏时钟分钟（game.time / delivery.time 为绝对游戏分钟）；ETA 字段单位为分钟或游戏秒（按字段注明） | SB:1326 |
| 角度 | 方位角 bearing：度，0=北，顺时针；heading：线上 0..1（ATS 内部 yaw 归一化） | NAV-ACTOR/game-state.ts:121-176 |
| 方向 | forward/backward：沿道路/预制件 item 的节点顺序或反向 | RT:15、NAV-ACTOR/generate-routes.ts:701-725 |
| 取整 | 语音距离取整见表；路线 score 浮点；polyline 精度 5（@mapbox/polyline 默认） | SB:2059-2079、polyline |

## 1. 全局常量表（每个公式/常量均给出出处）

### 1.1 导航域常量（NAV）

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| PoiType | COMPANY=0,FUEL=1,REST=2,SERVICE=3,DEALER=4,RECRUITING=5 | NAV/constants.ts:1-8 | POI 搜索类别 |
| ScopeType | NEARBY=0,ROUTE=1 | NAV/constants.ts:9-12 | 搜索范围 |
| BranchType | THROUGH=0,SLIGHT_LEFT=1,LEFT=2,SHARP_LEFT=3,U_TURN_LEFT=4,SLIGHT_RIGHT=11,RIGHT=12,SHARP_RIGHT=13,U_TURN_RIGHT=14,ROUND_BR=21..ROUND_B=28,ROUND_EXIT=29,MERGE=-1,DEPART=-2,ARRIVE=-3,FERRY=-4 | NAV/constants.ts:15-45 | maneuver 方向编码（线上为数字字符串） |
| 环岛集合 | 21..28（不含 ROUND_EXIT=29） | NAV/constants.ts:47-70 | isRoundaboutBranchType |
| pairingCodeTtlMs | 600000（10 分钟） | NAV/constants.ts:78 | 配对码有效期 |
| staleBindingTimeoutMs | 10000（10 秒） | NAV/constants.ts:81 | 无遥测判定绑定时效 |
| scoreLine 衰减 | 20 米 | NAV-ACTOR/score-line.ts:25 | exp(-d/20) |
| 路线缓存 | TTL 10 分钟，LRU 1000 | NAV-INFRA/routing/service.ts:16-19 | findRouteFromKey 结果缓存 |
| 路线搜索起点 | 起点伪邻居 distance=0,duration=0,dlcGuard=-1 | RT:161-167 | 结果路径第 1 项 |
| 搜索半径 | 6000 米 | NAV-ACTOR/search.ts:42 | nearby POI 物理半径 |
| 沿线搜索 | lineChunk 200 km；bbox 外扩 50000/deg | NAV-ACTOR/search.ts:555-580 | route POI 候选 |
| 沿线过滤 | distanceKm 48 | NAV-ACTOR/search.ts:391,551 | reducer 的路线距离过滤 |
| 搜索类型优先级 | company 0, city/scenery 1, landmark 2, viewpoint 3, dealer 4, ferry 5, train 6, serviceArea 7 | NAV-ACTOR/search.ts:180-190 | sortSearchResults 次序 |
| Fuse 参数 | threshold 0.2、findAllMatches、ignoreLocation、ignoreDiacritics；keys/weights 见 §4.6 | NAV-ACTOR/search.ts:266-307 | 文本搜索 |
| 路线最小点数 | 至少 2 点才可生成 lineString | NAV-ACTOR/generate-routes.ts:857（sliceAndSpread）、libs/map/linestring.ts:38 | Preconditions |
| 无位置默认 | 搜索无遥测报错；ETA 无路线用 0.05 s/m 兜底 | NAV-ACTOR/search.ts:77-79、SB:1303 | 错误/降级 |

### 1.2 服务端导航常量（SB）

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| MAP_SCALE | 20 | SB:69 | 标称显示倍率（物理米→游戏世界里程/ETA）；非投影/单位换算（ADR-017） |
| 交付窗口默认 | windowHours=5（0=不猜测） | SB:101 | 无录入时窗口起点猜测 |
| 休息时长 | durationMin=600 游戏分钟 | SB:95 | 睡眠/休息计划 |
| 语音早呼 | earlyM=2000 米 | SB:112-113 | 高速提前播报距离 |
| ETA 停留 | fuelStopMin=15、serviceStopMin=25、pointStopMin=0 | SB:120-123 | 各停靠点停留游戏分钟 |
| 等待 | lightWaitSec=15、stopSignWaitSec=4（真实秒） | SB:122-123 | 交通灯/停车标志等待 |
| CITY_TIME_SCALE | 3 | SB:1059 | 城市等待→游戏分钟换算 |
| 休息阈值 | thresholdMin=60 | SB:89 | 提前提醒分钟 |
| 偏航阈值 | OFF_ROUTE_M=40 物理米 | SB:719 | 判定离开路线 |
| 重规划冷却 | REROUTE_COOLDOWN_MS=15000 | SB:718 | 两次自动重规划最小间隔 |
| 偏航持续 | 4000 ms（且缺省每帧检查） | SB:2260-2276 | 连续偏航多久触发 |
| 到达判定 | remaining<40 物理米且 speed<1 m/s，持续 8000 ms 后广播 | SB:2236-2258 | 到达/清路线 |
| 过站判定 | 距停靠点 80 物理米且已到该段末端附近 | SB:2219-2234 | 中途停靠点到达 |
| ETA 校准 | ratio 必须在 (0.4,2.5)，EWMA 0.9/0.1；ours<5 分钟跳过 | SB:1132-1150 | etaCal 学习 |
| 校准条件 | 仅单停靠路线、navTime>0、offRoute≤40m | SB:1133-1142 | |
| 游戏时区基准 | BASE_TZ_MIN=-420（UTC-7，太平洋时间） | SB:312 | 游戏时钟基准 |
| 时区缩写 | -480/-420→PT，-360→MT，-300→CT，-240→ET；MST/MDT 特殊→MT | SB:326-333 | clockTz/timing |
| 交付 ETA 优先级 | 先游戏 GPS（navigation.time>0 且无中途停靠），否则 dashlink 计划 | SB:1343-1361 | etaSource |
| 本地等待文本 | local.scale 缺省 19；<90s 显示秒否则分钟 | SB:1404-1413 | realWaitText |
| 休息计划阈值 | restIn-10、spare≥durationMin+30、early>2 分钟 | SB:1438-1478 | restPlan |
| junction 默认 | autoZoom=true、leadSec=15、lanes=true、vibrate=true | SB:127 | 客户端 junction 视图 |
| 语音默认 | output=pc、guidance/stops/suggestions=true、rate=1、volume=90 | SB:104-113 | 语音 |
| 路线计划 | ≤7 停靠点全排列；>7 最近邻+2-opt | SB:736-801 | orderStops |
| 停靠点排序调用 | 每次 replan 从卡车位置到最终目的地最短 | SB:707-709,838-846 | |

### 1.3 junction/lane 视图阈值（AJ）

| 常量/阈值 | 值 | 出处 | 语义 |
|---|---|---|---|
| BRANCH_ANGLE | 0:0, -1:0, 1:-45, 2:-90, 3:-135, 4:-180, 11:45, 12:90, 13:135, 14:180（度） | AJ:55 | 车道箭头角度 |
| GEO_MPP_Z0 | 78271.517 | AJ:112 | MapLibre zoom0 米/像素 |
| secs | toNext / max(speed,4) | AJ:123 | 到 maneuver 秒数 |
| lead | leadSec × (busy?1.4:1) | AJ:124 | 提前量 |
| approaching | secs≤lead 或 toNext≤80 米 | AJ:125 | 是否进入 junction view |
| laneStrip 显示 | lanes≥2 且非"全 active 且 direction=0"；显示条件 approaching 或 toNext<1500 | AJ:83,148 | |
| vibrate | busy 且 secs≤7 且 speed>3 m/s | AJ:147 | 触觉提醒 |
| banner near/now | near: approaching 且 secs>6；now: approaching 且 secs≤6 | AJ:144-145 | |
| 进度条 | width = round(min(1,max(0,1-secs/lead))*100)% | AJ:146 | |
| then 指示 | after 且 nav.next.distance<500 | AJ:150-151 | |

## 2. 数据契约（P3/P4 必须逐字段实现）

### 2.1 RouteKey（路线键）

- 字符串格式：**startNodeUid-endNodeUid-direction-mode-map**，用 5 段以 "-" 连接。
  - startNodeUid/endNodeUid：bigint 的十六进制字符串（小写，1..16 位）；direction=forward|backward；mode=fastest|shortest|smallRoads；map=usa|europe。
  - 出处：RT:44-49（类型）、RT:106-123（assertRouteKey）、RT:149-157（createRouteKey）。
- 示例：节点 0x47d43adc3e0b0002 → 节点 0x47d43914eb8b0002、forward、fastest、usa：
  <code>47d43adc3e0b0002-47d43914eb8b0002-forward-fastest-usa</code>
- 非法输入：段数不足、方向非 forward/backward、mode 非三值、map 非 usa/europe、uid 非十六进制 → 抛错（Preconditions）。
- 约束：generateRouteFromKeys 还要求所有键的 map 一致且等于 context 地图（NAV-ACTOR/generate-routes.ts:86-95）。

### 2.2 Neighbor / Route（路由器输出）

- Neighbor：{ nodeUid: bigint, distance: number（**game unit**；P1 字段名 distanceMeters 为遗留命名）, duration: number（**real second**）, direction: 'forward'|'backward'（到达该点后应使用的方向）, dlcGuard: number, isOneLaneRoad?: true, isFerry?: true }（libs/map/types.ts:871-901；ADR-023）。
- Route 成功：{ success:true, key, mode, route: Neighbor[]（首项为起点伪邻居，末项为终点）, distance, duration, score }；失败：{ success:false, key, mode, numIters }（RT:20-30）。
- 起点伪邻居：nodeUid=起点、distance=0、duration=0、direction=请求方向、dlcGuard=-1（RT:161-167）。
- 若起点=终点：route 长度为 2，两个元素都是起点伪邻居，distance/duration=0（RT:260-262）。
- term/单位（ADR-023 裁定）：**RawRoute.distance = 整条路线全量总计（route[1..n-1] 所有边求和，game unit）**、**duration = real second**、score 为所选 mode 的代价（fastest=real second、shortest=game unit、smallRoads=加权 game unit）；legacy `reconstructPath` 少最后一条边（P1 缺陷）不再作为契约。显示到 UI 时由 server 按 REQ-MAP-048 的 MAP_SCALE 标称换算（game unit→显示英里/秒），路由层不得用 map metre/物理米定义 RawRoute。

### 2.3 RouteWithLookup（生成器输出）

Route + lookup：{ nodeUids: bigint[][]（每个 segment 的节点序列）, nodeUidsFlat: bigint[], nodeUidsSet: Set<bigint> }（NAV-ACTOR/generate-routes.ts:51-62,929-939）。不变量：
- 每个 segment 至少产出一个 step；segments 非空；
- nodeUids 非空且每项非空（Preconditions 报错）；
- 多段合并时相邻段首尾节点必须相接（第 i+1 段首节点 = 第 i 段末节点），否则视为不一致（generate-routes.ts:896-927）。

### 2.4 RouteStep / RouteSegment / Route（对外步骤语义）

- RouteStep：
  - maneuver：{ direction: number（BranchType）, lonLat:[lng,lat]（maneuver 点）, banner?:{icon?,text?}, thenHint?:{direction}, laneHint?:{lanes:{branches:number[],activeBranch?:number}[]} 或环岛 {roundaboutExitNumber:number} }；
  - geometry：polyline 编码的 [lng,lat] 序列（calculateSteps 输出前编码）；
  - distanceMeters（**game unit**，到下一步；P1 字段名遗留）、duration（**real second**）、nodesTraveled（不含下一步起点的节点数）、arrowPoints?（画箭头用的几何点数）、trafficIcons:[{type:'stop'|'trafficLight',lonLat}]；RawRoute 来源的 distance/duration 必须为全量总计（ADR-023）。
- RouteSegment：{ key: RouteKey, steps: RouteStep[]（非空）, strategy: Mode, distanceMeters（步和）, duration（步和）, score }。
- Route：{ id, segments, distanceMeters（段和）, duration（段和）, detour?:{distanceMeters,duration,lngLat} }。
- 到达步：路线末尾追加一个 ARRIVE step，distanceMeters=0、duration=0、nodesTraveled=0、geometry 为 [lonLat,lonLat] polyline、banner.text = 目的公司名 / 服务区描述（空则 "Service Area"）/ "Waypoint"（NAV-ACTOR/generate-routes.ts:619-696）。
- depart 步不由 calculateSteps 生成（由调用方按需补充；NAV-ACTOR/guidance.ts:22-24 注释）。

### 2.5 GraphAndMapData（索引装载结果）

- tsMapData：MappedDataForKeys（map、nodes、roads、roadLooks、prefabs、prefabDescriptions、companies、companyDefs、ferries、signDescriptions、signs、pois、cities、countries 等只含所需 key）。
- roundaboutData：{ prefabTokens: Set<string>, descsIndex: Map<bigint, number>（入口节点→desc 下标）, descs: {cycleNodeUids, paths: Map<入口, Map<出口, RoundaboutExit>>}[] }。
- graphData：{ graph: Map<nodeUid, {forward: Neighbor[], backward: Neighbor[]}>, serviceAreas: Map<nodeUid, {facilities:Set,itemUid,itemType,description}> }。
- 索引：
  - graphNodeRTree：{x,y,z,node}（所有 graph 节点的游戏坐标）；
  - roadRTree：道路两端各一条 {x,y,nodeUid: endNode.uid, road, startPos, endPos}；
  - signRTree：{x,y,sign,type:'exit'|'name'|'roadNumber'}；
  - roadAndPrefabRTree：bbox（游戏坐标）+ item（Road|Prefab）+ lines: Position[][]（**经纬度**线串；道路为单条中心线，预制件为 nav curve 折线或 road string）；
  - poiRTree：{x,y,lngLat,poi:{type:'road'}}；
  - graphCompaniesByNodeUid：Map<nodeUid, CompanyItem>（仅 graph 中存在的节点）。
- 出处：NAV-INFRA/lookups/graph-and-map.ts:42-503、NAV/domain/lookup-data.ts:22-118。

### 2.6 SearchResult / SearchRequest

- SearchRequest：{scope:NEARBY, poiType, point:[gameX,gameY]} 或 {scope:ROUTE, poiType, point, route:Route}（NAV-ACTOR/search.ts:44-55）。
- SearchResult：{id:number, nodeUid:string（hex）, lonLat:[lng,lat], facilityUrls:string[], tags:string[], dlcGuard:number, stateName, stateCode, label, type, city?:{name,stateCode,distance}, sprite?}（libs/map/types.ts:826-856）。
- SearchResultWithRelativeTruckInfo = SearchResult + {distance:number, bearing:number}（NAV-ACTOR/search.ts:105-121）。

### 2.7 服务端导航状态（SB，P4/P5 需要保持的外部可观察形状）

- Destination：{id,name,kind:'point'|'job'|'fuel'|'rest'|'service'|'favourite', nodeUid:bigint, lngLat}（SB:669-675）。
- ActiveRoute（内存）：stops[]、stopEnd[]（每段路线末端在 line 的下标）、traffic[]（{idx,type}）、destination、line（经纬度折线）、lineMetres、physPerLine、cum[]（累计经纬度米；显示层近似，ADR-017）、onRoute[]（沿途停靠点+下标）、stepStart[]、steps[]（direction 字符串、banner、lngLat、distance=**game unit**、duration=**real second**、exit、then、lanes）、distance/duration（**game unit/real second**）、createdAt（SB:676-700；ADR-023）。
- state.nav（10 Hz 快照字段）：remaining（显示游戏米=**game unit×MAP_SCALE 标称**，服务端换算）、eta（显示游戏秒=**real second×MAP_SCALE**，ADR-017）、next、after、nextIndex、toNext（**game unit**；显示换算由 server）、offRoute（布尔）、progressIndex、progress（0..1）、plan（tripPlan）、timing、restPlan、clockTz（SB:2297-2350；ADR-023）。
- pos（每插件帧）：{type:'pos', p:[lng,lat], h:grid heading, v:m/s}（SB:2352-2368）。
- route 消息：routeForClient() 形状（destination、stops、hasJob、finalIsJob、line、steps、distance（显示游戏米=**game unit×MAP_SCALE 标称**）、duration（显示游戏秒=**real second×MAP_SCALE 标称**）；**存储/算法口径为 game unit/real second**）（SB:1190-1211,989；ADR-017/ADR-023）。

### 2.8 行程/交付/休息计划（SB 输出）

- TripPlan：{stops:[{id,name,kind,n,arriveMin,stayMin}], totalMin, driveMin, waitMin, stopMin, lights, signs, cal}（SB:1083-1129）。
- DeliveryTiming：{now,due,dueIn,eta,etaSource:'game'|'dashlink'|null,earliest,earliestGuessed,tz:{here:{shift,abbr},dest:{shift,abbr}},spare,early}（SB:1376-1393）。
- RestPlan：{type:'required'|'spare'|'wait', stop:Stop, etaMin, detail}（SB:1396-1401,1415-1479）；WS 发布为 {type,name,etaMin,detail,lngLat}（SB:2337-2348）。

## 3. REQ 索引

| REQ | 标题 | P1 现有覆盖 |
|---|---|---|
| REQ-NAV-001 | 路由键格式与校验 | ✅ WP3 |
| REQ-NAV-002 | 路线搜索算法（三模式/方向/DLC/启发式） | ✅ WP3（经 stub 间接）+ libs 测试 |
| REQ-NAV-003 | 路线缓存语义 | ⚠ 无（infra，不在 WP3 10 文件） |
| REQ-NAV-004 | 从路由键生成路线 | ✅ WP3 |
| REQ-NAV-005 | 到达步与目的地文案 | ✅ WP3 |
| REQ-NAV-006 | 从卡车位置生成路线（起点判定/重试） | ✅ WP3 |
| REQ-NAV-007 | 重规划 reroute | ✅ WP3 |
| REQ-NAV-008 | 中途加点 addWaypoint | ✅ WP3 |
| REQ-NAV-009 | 由节点序列生成路线 | ✅ WP3 |
| REQ-NAV-010 | 路线合并/切片/一致性 | ✅ WP3 |
| REQ-NAV-011 | 坐标→经纬度与方位角 | ✅ WP3 |
| REQ-NAV-012 | scoreLine 路线评分 | ✅ WP3 |
| REQ-NAV-013 | 道路方向判定 | ✅ WP3 |
| REQ-NAV-014 | 预制件方向判定与回退 | ✅ WP3 |
| REQ-NAV-015 | 渡轮预制件方向 | ✅ WP3 |
| REQ-NAV-016 | 相对位置（前/后） | ✅ WP3 |
| REQ-NAV-017 | 起点判定完整流程（含公司/服务区回退） | ✅ WP3 |
| REQ-NAV-018 | calculateSteps 步骤生成 | ✅ WP3 |
| REQ-NAV-019 | 路段合并与拼接点平均 | ✅ WP3 |
| REQ-NAV-020 | 预制件 maneuver 判定 | ✅ WP3 |
| REQ-NAV-021 | 环岛步骤处理 | ✅ WP3 |
| REQ-NAV-022 | 交通图标 | ✅ WP3 |
| REQ-NAV-023 | 车道引导细化与 thenHint | ✅ WP3 |
| REQ-NAV-024 | 渡轮步骤 | ✅ WP3 |
| REQ-NAV-025 | 步骤字段输出语义 | ✅ WP3 |
| REQ-NAV-026 | 搜索请求构造 | ✅ WP3 |
| REQ-NAV-027 | 文本搜索 | ✅ WP3 |
| REQ-NAV-028 | POI 搜索（nearby/route/synthesize） | ✅ WP3 |
| REQ-NAV-029 | 搜索基础属性与相对信息 | ✅ WP3 |
| REQ-NAV-030 | 搜索结果排序 | ✅ WP3 |
| REQ-NAV-031 | 路线计划与停靠点排序/调度 | ❌ 无（SB 域，WP7） |
| REQ-NAV-032 | 路线进度/剩余距离 | ❌ 无（SB 域，WP7） |
| REQ-NAV-033 | 行程计划与 ETA 校准 | ❌ 无（SB 域，WP7） |
| REQ-NAV-034 | 时区规则 | ❌ 无（SB 域，WP7） |
| REQ-NAV-035 | 交付窗口 | ❌ 无（SB 域，WP7） |
| REQ-NAV-036 | 休息计划 | ❌ 无（SB 域，WP7） |
| REQ-NAV-037 | 语音短语生成 | ❌ 无（SB 域，WP7） |
| REQ-NAV-038 | 语音时机与输出通道 | ❌ 无（SB 域，WP7） |
| REQ-NAV-039 | 过站/到达事件 | ❌ 无（SB 域，WP7） |
| REQ-NAV-040 | 偏航检测与自动重规划 | ❌ 无（SB 域，WP7） |
| REQ-NAV-041 | junction/lane 视图触发阈值 | ❌ 无（AJ 域，WP8） |
| REQ-NAV-042 | 行程/交付进度条 | ❌ 无（SB 域，WP7） |
| REQ-NAV-043 | detectRouteEvents 生命周期与事件 | ✅ WP3 |
| REQ-NAV-044 | 在途检测（lookahead/veer） | ✅ WP3 |
| REQ-NAV-045 | 数组下标→路线索引映射 | ✅ WP3 |
| REQ-NAV-046 | 位置判定 calculateLocation | ✅ WP3 |
| REQ-NAV-047 | 地图/路网索引装载 | ✅ WP3 |
| REQ-NAV-048 | 标志牌解析（exit/name/roadNumber） | ✅ WP3 |
| REQ-NAV-049 | POI 索引过滤 | ✅ WP3 |
| REQ-NAV-050 | 游戏状态快照 toGameState | ✅ WP3 |
| REQ-NAV-051 | 主题模式 toThemeMode | ✅ WP3 |
| REQ-NAV-052 | BranchType 线上编码与环岛集合 | ✅ WP3 |
| REQ-NAV-053 | 配对码/绑定超时常量 | ✅ WP3 |
| REQ-NAV-054 | WS/HTTP 导航对外契约 | ⚠ 部分（domain 有，SB 无） |
| REQ-NAV-055 | 航向→方位角（REQ-BUG-2 导航侧契约） | ⚠ 无（缺陷域） |

> P1 覆盖列中 ✅=WP3 测试已覆盖并 100% 覆盖该行为；⚠=仅常量/类型，行为测试在其它 WP 或缺陷域；❌=P1 无测试（由 WP7/WP8 负责，本域草案据此规划 P3 测试）。

## 4. 需求条目

> 每条 REQ 固定包含：行为 / 输入输出 / 边界与错误 / 公式与常量（含出处）/ 样例 / 平台差异 / 验收测试映射 / 依据。P3 起的 Go 测试 ID 以 TBD-NAV-xxx 表示（本草案登记计划 ID，命名在 P3 固化）。

### REQ-NAV-001 路由键（RouteKey）格式与校验

- **行为**：生成/解析路线请求的唯一键；所有跨模块传递的路线标识均使用该 5 段格式。
- **输入**：起点 nodeUid（bigint）、终点 nodeUid、方向（forward/backward）、模式（fastest/shortest/smallRoads）、地图（usa/europe）。
- **输出**：字符串 key；或解析后的 5 字段元组。
- **边界与错误**：任一段缺失、uid 非 1..16 位十六进制、方向/模式/地图非法 → 抛错（Preconditions.check*）；空字符串/多余段 → 抛错。键里的 map 必须与路线上下文地图一致，否则 generateRouteFromKeys 抛错。
- **公式/常量**：格式与校验见 RT:34-49、RT:106-123；构造公式见 RT:149-157：
  key = uidHex(start) + '-' + uidHex(end) + '-' + direction + '-' + mode + '-' + map（uidHex 为小写十六进制）。
- **样例**：start=0x47d43adc3e0b0002、end=0x47d43914eb8b0002、forward、fastest、usa →
  <code>47d43adc3e0b0002-47d43914eb8b0002-forward-fastest-usa</code>
  示例键 <code>1-2-forward-shortest-usa</code> 是 WP3 常用最小键。
- **平台差异**：无（纯字符串/数值）。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>（generateRouteFromKeys 的 9 个用例，含 throws for malformed route keys、throws when segment key maps do not match）；libs/map 既有 routing 测试。P3：TBD-NAV-001a（合法键解析/构造）、TBD-NAV-001b（非法键逐字段拒绝）、TBD-NAV-001c（地图不一致拒绝）。
- **依据**：RT:34-157；NAV-ACTOR/generate-routes.ts:86-95；NAV-INFRA/routing/service.ts:31-43。

### REQ-NAV-002 路线搜索算法（fastest / shortest / smallRoads）

- **行为**：在游戏路网图（graphData.graph）上，从起点到终点、按请求方向状态机做带 DLC 过滤的启发式最短路搜索；返回路线节点序列（Neighbor[]）、总距离/时长/score、迭代次数；失败返回 success=false + numIters。
- **输入**：RouteKey、Context{nodeLUT: Map<nodeUid,{x,y}>, graph: Map<nodeUid,{forward:Neighbor[],backward:Neighbor[]}>, enabledDlcGuards: Set<number>, map}。
- **输出**：见 §2.2。route[0] 为起点伪邻居；route[last]=终点；相邻项首尾相接；route 逐个 nodeUid 与请求方向一致地使用 forward/backward 边。
- **边界与错误**：
  - 起点或终点不在 graph → 抛错（Preconditions.checkArgument，RT:125-133）。
  - 无可用路径（边被 DLC 过滤/图不连通）→ success=false，numIters≥1（RT:239-244）。
  - 当前节点在 graph 中无条目（隐藏道路/预制件）→ 跳过该节点继续搜索（RT:207-216）。
  - 边 DLC guard 不在 enabledDlcGuards → 不扩展该边（RT:218-223）。
  - 非法 key → 抛错（RT:107）。
- **公式/常量**（RT:175-187）：
  - fastest：代价 d(n) = neighbor.duration（秒）；启发式 h = 0（退化为 Dijkstra）。
  - shortest：d = neighbor.distance（米）；h = 起点到目标的直线距离 distance(n, goal)。
  - smallRoads：d = neighbor.isOneLaneRoad ? neighbor.distance : neighbor.distance × 10；h 同 shortest。
  - fScore = gScore + h；gScore 取最小；路径重建时 distance/duration 为沿路径各 neighbor 字段求和（RT:247-265）。
  - 方向状态机：起点伪邻居 direction=请求方向；扩展时只用 current.direction 对应的 forward/backward 数组；到达邻居后的方向由该 Neighbor.direction 决定（RT:161-167,218-220）。
- **样例**（构造）：A→B 距离 100 米/时长 10 秒（isOneLaneRoad=false）、A→C 距离 130 米/时长 60 秒；请求 shortest A→B：score=100，route=[A(伪),B]，distance=100，duration=10。同图请求 smallRoads A→B：score=1000（双车道边×10）。请求 fastest A→C：score=60。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 通过 stub RoutingService 间接覆盖（wp3-generate-routes.test.ts：generates a route、retries in the opposite direction…、returns no routes…）；算法本体在 libs/map/tests/routing.test.ts（WP2，已由 libs-map agent 补测）。P3：TBD-NAV-002a（三模式代价/路径）、TBD-NAV-002b（方向状态机单向约束）、TBD-NAV-002c（DLC 过滤）、TBD-NAV-002d（起点=终点、连通失败、numIters）。
- **依据**：RT:106-265；NAV-INFRA/workers/find-route-worker.ts:1-13；NAV-INFRA/routing/service.ts:31-43。

### REQ-NAV-003 路线缓存语义

- **行为**：RoutingService.findRouteFromKey 对同一个 RouteKey 的重复请求直接返回缓存结果（Promise），不重复计算。
- **输入/输出**：同 REQ-NAV-002；输出为首次计算结果。
- **边界与错误**：缓存 TTL 10 分钟、最多 1000 条（LRU 淘汰）；不同 GameContext（不同地图）的同一 key 不应共享（key 已含地图段）；计算抛错不写缓存。
- **公式/常量**：CacheableMemory({ttl:'10m', lruSize:1000})（NAV-INFRA/routing/service.ts:16-19）。
- **样例**：同一 key 连续请求两次 → 底层 router 只执行 1 次；10 分钟后或第 1001 个不同 key 后首次 key 需重算。
- **平台差异**：无（但 worker 线程池数量固定 4，见依据）。
- **验收测试映射**：P1 无（infra 不在 WP3 10 文件；建议 P2/P3 补）。P3：TBD-NAV-003a（命中/未命中）、TBD-NAV-003b（TTL/LRU 语义，可注入时钟）。
- **依据**：NAV-INFRA/routing/service.ts:9-50（worker 池 maxThreads=4、USA/EU 两个池）。

### REQ-NAV-004 从路由键生成路线（generateRouteFromKeys）

- **行为**：把一组 RouteKey 转换为一条 RouteWithLookup：对每个 key 调路由服务得到 raw route，再转为带 steps/lookup 的 segment；多 key 时按顺序合并。
- **输入**：segmentKeys: RouteKey[]（非空）；context{graphAndMapData, routing}。
- **输出**：RouteWithLookup（id 非确定；segments 数量 = 成功的 key 数量；lookup 覆盖所有成功段的 nodeUids）。
- **边界与错误**：
  - 任一 key 非法 → 抛错（RT assertRouteKey）。
  - 所有 key 的 map 必须与 context 地图一致 → 否则抛错。
  - 单 key 路由失败（success=false）→ console.warn 后忽略该段；若全部失败 → 合并空集合导致 Preconditions 抛错。
  - key 的起点/终点不在 graph 时做“节点按摩”（见下）；按摩后仍不在 graph 时再次按摩；直到用按摩后的 uid 重新构造 key 再请求路由。
- **公式/常量**：
  - 按摩规则：若 !graph.has(nodeUid)：取 tsMapData.nodes.get(uid)，再取 graphNodeRTree.findClosest(node.x, node.y).node.uid 作为替代（NAV-ACTOR/generate-routes.ts:126-168）。
  - 合并规则：combineRoutes 把各 route 的 segments 顺序拼接、lookup.nodeUids 顺序拼接、distance/duration 求和，并断言“段一致”（REQ-NAV-010）。
  - 成功条件：route.success === true。
- **样例**（构造）：键 <code>1-2-forward-shortest-usa</code> → routing 返回 2 节点路径、RawRoute 全量距离 100 **game unit** → 得到 1 段 1 个 step + ARRIVE 步，lookup.nodeUidsFlat=[1,2]，route.distance=100。若 key 起点=0x99（不在 graph）而 nodes 中存在且最近 graph 节点=1 → 实际请求键变为 <code>1-…</code>。显示层换算由 server 负责（ADR-023）。
- **平台差异**：无；地图字段 usa/europe 决定后续投影函数。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：builds a route with an arrive waypoint step / uses the destination company name… / falls back to service area text… / uses a service area description… / projects arrive positions for europe maps / throws when segment key maps do not match… / throws for malformed route keys / massages unknown start and end nodes… / ignores failed routes and throws when no route succeeds。P3：TBD-NAV-004a..004f。
- **依据**：NAV-ACTOR/generate-routes.ts:79-186,619-696。

### REQ-NAV-005 到达步（ARRIVE）与目的地文案

- **行为**：每条生成路线在末尾追加一个 ARRIVE 步；banner.text 按终点类型取公司名/服务区描述/“Waypoint”；ARRIVE 的 lonLat 为终点节点经纬度。
- **输入**：末节点 uid、tsMapData（companies/companyDefs/serviceAreas）。
- **输出**：RouteStep{maneuver.direction=-3(ARRIVE), maneuver.lonLat, banner:{text}, geometry=polyline([lonLat,lonLat]), distanceMeters=0, duration=0, nodesTraveled=0, trafficIcons=[]}。
- **边界与错误**：
  - 末节点属于公司（companies 有该 nodeUid）→ 查找 companyDefs.get(company.token)，必须存在（assertExists，缺失抛错）；banner.text=companyDef.name。
  - 否则若 graphData.serviceAreas 含末节点 → banner.text = description 或 "Service Area"（空串时）。
  - 否则 banner.text = "Waypoint"。
  - 末节点不在 nodes 中 → assertExists 抛错。
  - 地图为 europe 时 lonLat 用 ETS2 投影（见 REQ-NAV-011）。
- **公式/常量**：见 §2.4；判断顺序固定 company → serviceArea → Waypoint（NAV-ACTOR/generate-routes.ts:644-662）。ARRIVE 编码 -3（NAV/constants.ts:43）。
- **样例**：终点节点挂公司 token=companyToken、companyDefs[companyToken].name="Test Company" → banner.text="Test Company"；服务区 description="" → "Service Area"；description="Fuel Stop" → "Fuel Stop"；普通节点 → "Waypoint"。
- **平台差异**：无（投影由地图决定）。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：uses the destination company name as the arrive banner / falls back to service area text for arrive banners / uses a service area description for arrive banners / builds a route with an arrive waypoint step。P3：TBD-NAV-005a（公司）、005b（服务区空/非空）、005c（Waypoint）、005d（缺失 companyDef 抛错）。
- **依据**：NAV-ACTOR/generate-routes.ts:619-696；§2.4。

### REQ-NAV-006 从卡车位置生成路线（generateRoutes）

- **行为**：以当前卡车位置与朝向判定起点节点/方向，对每个请求模式生成一条到目标的路线；失败时按条件尝试反方向。
- **输入**：toNodeUid、modes[]（非空）、context{graphAndMapData, routing, truck, domainEventSink}。
- **输出**：RouteWithLookup[]（按模式顺序，失败项被过滤；可能为空数组）。
- **边界与错误**：
  - modes 为空 → 抛错（Preconditions）。
  - 起点判定见 REQ-NAV-017；allowRetryInOppositeDirection 为真或失败路由 numIters===1 时：向 domainEventSink 发布 info（where=generateRoutes: retry in other direction，data 含 from/to/direction/mode 的 hex 与枚举），并用相反方向重试一次；重试成功返回该路线，失败则丢弃。
  - 全部模式失败 → 返回 []，并 console.error 记录 fromNodeUid/toNodeUid/direction/truck。
  - 每次尝试的耗时以 log('find route duration', …) 输出（可观察日志，不参与协议）。
- **公式/常量**：重试条件 = allowRetryInOppositeDirection || route.numIters === 1（NAV-ACTOR/generate-routes.ts:558）；反方向 = direction==='forward'?'backward':'forward'（:573）。
- **样例**（构造）：起点方向判定 forward、模式 [fastest,shortest]；fastest 返回成功、shortest 第一次 success=false numIters=1、反方向成功 → 返回 2 条路线，domainEventSink 收到 1 条 info。两模式都失败且 numIters=5 → 返回 []。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：generateRoutes > rejects an empty mode list / generates a route / retries in the opposite direction when the first attempt has 1 iteration / returns no routes when both attempts fail / returns no routes when a multi-iteration attempt fails；generateRoutes prefab fallbacks > retries in the opposite direction for prefab fallbacks。P3：TBD-NAV-006a..006e。
- **依据**：NAV-ACTOR/generate-routes.ts:520-617。

### REQ-NAV-007 重规划（reroute）

- **行为**：当路线需要重新规划时，从卡车当前位置重新求起点节点/方向，生成到“当前路线下一个路点”的路线，剩余段原样保留；结果带 rerouteInfo 供去重。
- **输入**：activeRoute: RouteWithLookup、context{graphAndMapData, routing, routeIndex, truck, domainEventSink}。
- **输出**：新的 RouteWithLookup，多一个 rerouteInfo:{fromNodeUid:bigint, direction:'forward'|'backward'}。
- **边界与错误**：
  - 下一路点 = activeRoute.lookup.nodeUids[routeIndex.segmentIndex] 的末项；缺失 → assertExists 抛错。
  - 生成到下一路点的失败（generateRoutes 返回 []) → assertExists 抛出自定义消息（含目标节点 hex 与 truck JSON）。
  - 剩余段通过 sliceAndSpreadRoute(activeRoute, segmentIndex+1) 保留；若 segmentIndex 越界/为负 → Preconditions 抛错。
- **公式/常量**：rerouteInfo 去重语义见 REQ-NAV-043/044；切片规则见 REQ-NAV-010。
- **样例**：activeRoute 有 2 段、routeIndex.segmentIndex=0 → 结果为“当前卡车→第 1 段末节点”新路线 + 原第 2 段；rerouteInfo.fromNodeUid=卡车所在道路最近端节点。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：reroute > reroutes from the current truck position / throws when no route to the next waypoint can be generated。P3：TBD-NAV-007a..007c。
- **依据**：NAV-ACTOR/generate-routes.ts:331-381,857-876。

### REQ-NAV-008 中途加点（addWaypoint）

- **行为**：把新路点插入现有路线（可选择 segment），比较插入代价，返回带 detour 的新路线。
- **输入**：toNodeUid、activeRoute、whichSegment:'auto'|'last'、context{graphAndMapData, routing, routeIndex, truck, domainEventSink}。
- **输出**：新 RouteWithLookup；detour={distanceMeters（≥0）,duration（≥0）,lngLat（路点经纬度）}。
- **边界与错误**：
  - whichSegment 非 auto/last → UnreachableError（运行时抛错）。
  - 方向推导：第一段起点=segment.lookup.nodeUidsFlat[0]，startNext=[1]；若 graph.get(start).forward 含 startNext → forward 否则 backward；若 start 是 serviceArea 且该方向邻居为空 → 翻转方向（“start service area hack”）。
  - 第二段方向：first 路线倒数第二节点（firstPenultimate）到 toNodeUid；同样规则；若 toNodeUid 是 serviceArea 且该方向邻居为空 → 翻转（“end service area hack”）。
  - 插入代价 added = first.segments[0].score + second.segments[0].score - segment.segments[0].score；只有 added < bestScore 才采用（auto 取最小，last 仅处理最后一段）。
  - detour.distanceMeters = max(0, withWaypoint.distanceMeters - activeRoute.distanceMeters)，duration 同理。
- **公式/常量**：见 NAV-ACTOR/generate-routes.ts:205-329（方向/服务区翻转 :234-292；代价比较 :294-308；detour :319-327）。
- **样例**（构造）：现有路线 A→C（score 100），插入 B：A→B score 60、B→C score 70 → added=30 <∞，采用；detour=新路线距离-旧路线距离（负值记 0）。
- **平台差异**：地图 usa/europe 决定路点经纬度投影（:314-317）。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：addWaypoint > adds a waypoint to the last segment / adds a waypoint automatically / works with multiple active-route segments / throws for an unexpected whichSegment value / flips the start direction for one-way service areas / flips the end direction for one-way service areas / keeps the best-scoring insertion…；remaining direction and waypoint branches > projects waypoint positions for europe maps / flips a forward start direction… / flips a backward end direction…。P3：TBD-NAV-008a..008g。
- **依据**：NAV-ACTOR/generate-routes.ts:188-329。

### REQ-NAV-009 由节点序列生成路线（buildRouteFromNodeUids）

- **行为**：按给定节点序列（路点+终点）生成路线：先生成到终点的路线，再对每个路点以“插入到最后一段”的方式加路点。
- **输入**：nodeUids（≥1）、strategy、truck、context{graphAndMapData, routing, domainEventSink}。
- **输出**：RouteWithLookup（含 waypoint 的 detour 结果）。
- **边界与错误**：nodeUids 为空 → Preconditions 抛错；到终点无路线（generateRoutes[0] 不存在）→ 抛 Error('no route to endpoint ' + hex)。
- **公式/常量**：waypoints = nodeUids.slice(0,-1)；destination = nodeUids.at(-1)；每个 waypoint 依次 addWaypoint(waypoint, route, 'last', routeIndex={0,0,0})（NAV-ACTOR/generate-routes.ts:941-975）。
- **样例**：nodeUids=[B,C]、truck 在 A-B 路上、A→B→C 均连通 → 结果末节点 C，segments≥1。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：buildRouteFromNodeUids > rejects empty node lists / adds waypoints to the generated route；buildRouteFromNodeUids failure > throws when no route to the endpoint can be generated。P3：TBD-NAV-009a..009c。
- **依据**：NAV-ACTOR/generate-routes.ts:941-975。

### REQ-NAV-010 路线合并、切片与一致性

- **行为**：合并多条路线为一条；把路线从某段起切片为独立路线；校验段/节点连续性。
- **输入/输出**：
  - combineRoutes(routes)：输出 id=Date.now().toString(16)（非确定）、segments 拼接、lookup 拼接、distance/duration 求和。
  - sliceAndSpreadRoute(route, segmentIndex)：输出每个剩余 segment 一条独立路线（id=Date.now().toString(16)），lookup 取 route.lookup.nodeUids[segmentIndex+index]。
- **边界与错误**：
  - combineRoutes：任一路线的段不一致（段的 map 不同）→ console.warn 且返回 false → Preconditions 抛错；lookup 节点序列不连续（第 i+1 段首节点 ≠ 第 i 段末节点）→ console.warn + false → 抛错；lookup.nodeUids 含空数组 → assert 抛错；lookup 为空 → Preconditions 抛错。
  - sliceAndSpreadRoute：segmentIndex <0 或 > segments.length → Preconditions 抛错；等于 length 时返回 []。
- **公式/常量**：一致性规则见 NAV-ACTOR/generate-routes.ts:896-927；lookup 构造见 :929-939。
- **样例**：路由 A（lookup [[1,2]]）与 B（lookup [[2,3]]）合并 → lookup [[1,2],[2,3]]、distance 相加；若 B 的 lookup 为 [[9,3]] → 抛错。route 2 段、slice(1) → 1 条路线且 lookup.nodeUidsFlat=[2,3]。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：combineRoutes/sliceAndSpreadRoute > warns and throws for inconsistent segment maps / warns and throws for discontinuous node lookups / throws for empty lookup node arrays / slices remaining segments into routes / rejects out-of-range slice indices。P3：TBD-NAV-010a..010e。
- **依据**：NAV-ACTOR/generate-routes.ts:857-939。

### REQ-NAV-011 坐标→经纬度与方位角换算

- **行为**：把插件遥测中的游戏坐标/朝向换算成 WGS84 经纬度与 bearing（度，0=北，顺时针），以及反向换算（用于测试/构造）。
- **输入/输出**：
  - toPosAndBearing(truck, map)：输入 truck.position{X,Y,Z}、truck.orientation.heading（0..1）；输出 {position:[lng,lat], bearing:number}（-180,180]，0 北）。
  - fromPosAndBearing(lngLat, headingDegrees [0,360), map)：输出 {position:{X,Y:0,Z}, orientation:{heading}}。
  - map: 'usa'→ATS LCC 投影；'europe'→ETS2 投影。
- **边界与错误**：heading 可为任意浮点（含负）；fromPosAndBearing 输出 heading ∈ [0,1)；投影函数对坐标范围无显式校验；数值误差导致往返 bearing 与输入可差约 0.3°（投影非线性），验收用容差。
- **公式/常量**（NAV-ACTOR/game-state.ts:125-176）：
  - 正向：pos=toLngLat([X,Z])；theta=(0.5-heading)*2π+π/2；lookAt=toLngLat([X+1000*cos(theta), Z+1000*sin(theta)])；bearing=turf.bearing(pos,lookAt,{final:false})。
  - 反向：rad=toRadians(-deg+90)；look=[lng+cos(rad), lat+sin(rad)]；a=toGame(lngLat)，b=toGame(look)；theta=atan2(-(b1-a1), b0-a0)；shifted=theta-π/2；wrapped=((shifted % 2π)+2π) % 2π；heading=wrapped/(2π)；position={X:a0,Y:0,Z:a1}。
- **样例**：fromPosAndBearing([-96,39], 90, 'usa') 后再 toPosAndBearing(...,'usa') → position 经度≈-96（误差 <1e-4），bearing≈89.68°（与输入 90 差 0.32°，属投影数值误差）；fromPosAndBearing([10,50], 0, 'europe') → toPosAndBearing 得经度≈10、bearing≈0°。
- **平台差异**：无（投影由地图数据决定）。
- **验收测试映射**：P1-WP3 <code>wp3-small-units.test.ts</code>：game-state > computes position and bearing for usa and europe / wraps negative headings in fromPosAndBearing。P3：TBD-NAV-011a（USA 正反向）、011b（EU 正反向）、011c（heading 边界 0/0.25/0.5/0.75/负数）。
- **依据**：NAV-ACTOR/game-state.ts:121-176；PJ:1-60（LCC 投影）。

### REQ-NAV-012 路线线评分 scoreLine

- **行为**：给一条经纬度 LineString 与卡车状态打分：越近、越同向分数越高；符号表示同向（+）或反向（-）。
- **输入**：line: GeoJSON.LineString（[lng,lat] 至少 1 点）、truck{position,orientation}、map。
- **输出**：number ∈ [-1,1]（0 表示无法评分/退化/距离为 0 权重）。
- **边界与错误**：
  - turf 距离计算抛错（退化线，如单点线）→ 返回 0。
  - 距离计算结果为 Infinity 或为 0 → weight=0；weight=0 → 返回 0。
  - line.coordinates 长度>0 且全部坐标相同 → 返回 0。
  - 线段选择：snapped.properties.index <=0 用 coords[0],coords[1]；>=len-1 用 coords[len-2],coords[len-1]；否则 coords[idx],coords[idx+1]；理论不可达的 idx>=len-1 分支由 turf 版本保证（P1 已用 mock 覆盖该防御分支）。
- **公式/常量**（NAV-ACTOR/score-line.ts:11-92）：
  - weight = exp(-d / 20)，d = turf.pointToLineDistance(truckPos, line, {units:'meters'})（:25,72-84）。
  - lineHeading = toRadians(turf.bearing(point(a), point(b)))（:44-70）。
  - alignment = cos(normalizeRadians(truckHeading - lineHeading))（:86-92）。
  - score = alignment × weight。
- **样例**：
  - 线 [-96,39]→[-95.9,39]（正东）、卡车在线中点 heading 90°（正东）→ d≈0、weight=1、alignment=1 → score≈1。
  - 同线卡车 heading 270° → alignment=-1 → score≈-1。
  - 卡车在线南侧约 5 米、朝东 → weight=exp(-0.25)≈0.7788 → score≈0.779。
  - 单点线或 [[-96,39],[-96,39]] → 0。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-small-units.test.ts</code>：scoreLine > 7 个用例（forward/reverse/首段/末段/中段/零长/退化）；<code>wp3-score-line-mocks.test.ts</code>：scores with stubbed turf helpers（末段分支 + 抛错分支）。P3：TBD-NAV-012a..012g。
- **依据**：NAV-ACTOR/score-line.ts:11-92。

### REQ-NAV-013 道路方向判定 getDirectionOnRoad

- **行为**：用道路线评分决定卡车在道路上应使用 forward 还是 backward 方向。
- **输入**：truck、road、nodes、map。
- **输出**：'forward' | 'backward'。
- **边界与错误**：道路端点节点不在 nodes → assertExists 抛错。
- **公式**：direction = scoreLine(lineString([roadStart, roadEnd]), truck, map) >= 0 ? 'forward' : 'backward'（NAV-ACTOR/generate-routes.ts:701-725）。
- **样例**：道路 (0,0)→(0,100)、卡车在 (0,50) heading 0 → score<0 → 'backward'；heading 0.5 → score>0 → 'forward'（WP3 实测）。
- **平台差异**：地图决定 toLngLat（usa/europe）。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：getDirectionOnRoad（既有测试 detect 方向）；remaining direction and waypoint branches > returns backward when the road direction score is negative；getDirectionOnRoad/getDirectionOnPrefab projections > supports europe road direction calculations。P3：TBD-NAV-013a..013c。
- **依据**：NAV-ACTOR/generate-routes.ts:698-725。

### REQ-NAV-014 预制件方向判定 getDirectionOnPrefab

- **行为**：用预制件每条 lane 的 branch 曲线与卡车朝向评分，选最高分的入口节点与方向；无可用 lane 时回退到“距卡车最近的预制件节点”并上报一次断言失败。
- **输入**：truck、prefab、prefabDesc、nodes、map、可选 domainEventSink。
- **输出**：{fromNodeUid: bigint, direction: 'forward'|'backward'}。
- **边界与错误**：
  - prefab.ferryLinkUid != null → 走 REQ-NAV-015。
  - 无任何 lane branch（prefabDesc 无导航 lane）→ 不抛错：publish {type:'assertionFailed', where:'getDirectionOnPrefab', data:{truckGamePos,truckHeading,prefabUid(hex),prefabToken}}，**同一 prefab token+uid 只上报一次**（模块级去重变量）；fromNodes=prefab 节点按到卡车距离升序，取最近者；direction = fromNode.forwardItemUid === prefab.uid ? 'forward' : 'backward'。
  - 有 lane → potentialInputIndices 按 score 降序取第 0 项，fromNodeUid=targetNodeUids[targetIndex]；direction 同上判定。
  - 节点缺失 → assertExists 抛错。
- **公式/常量**（NAV-ACTOR/generate-routes.ts:729-803）：
  - targetNodeUids = rotateRight(prefab.nodeUids, prefab.originNodeIndex)。
  - 对 laneInfo 的每个 (targetIndex, lanes)：each lane.branches：branchCurvePoints = branch.curvePoints.map(toMapPosition)；score = scoreLine(lineString(branchCurvePoints.map(toLngLat)), truck, map)。
  - 方向：fromNode.forwardItemUid === prefab.uid ? forward : backward。
- **样例**（构造）：prefab 两节点 P0(0,0)/P1(0,100)、origin 0、lane 0→1 曲线 (0,0)→(0,100)、卡车 (0,10) → fromNodeUid=P0、direction='forward'；若 P0.forwardItemUid 改为其他 uid → 'backward'；无 lane 且 P0.forwardItemUid=其他 uid、卡车(0,10) → 最近节点 P0 → 'backward'。
- **平台差异**：地图决定投影。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：getDirectionOnPrefab > falls back to the nearest prefab node when no input lanes exist（含去重断言）/ uses lane branch scores to pick the input node and direction / returns a backward direction when the input node faces away / delegates ferry prefabs to the ferry prefab direction logic；projections > supports europe prefab direction calculations / returns backward from the nearest-node fallback…。P3：TBD-NAV-014a..014e。
- **依据**：NAV-ACTOR/generate-routes.ts:729-803；libs/map/prefabs.ts:634-652（calculateLaneInfo）。

### REQ-NAV-015 渡轮预制件方向

- **行为**：渡轮预制件（ferryLinkUid 非空）用“出口节点相对卡车的前后位置”决定方向。
- **输入/输出**：同 REQ-NAV-014；输出 {fromNodeUid=exitNode.uid, direction}。
- **边界与错误**：exit 节点必须满足 forwardItemUid===prefab.uid 且 backwardItemUid===0n，否则 assertExists 抛错。
- **公式/常量**（NAV-ACTOR/generate-routes.ts:831-855）：exitNode 为上述节点；position=getRelativePositionOfPoint(truck, exitNode)；'behind' → direction='backward'（卡车朝向入口/远离渡轮）；否则 'forward'（朝向渡轮）。
- **样例**：exit 节点 (0,100)；卡车 (0,190) heading 0（朝北）→ 出口在身后 → 'backward'；卡车 (0,50) heading 270° → 'forward'。
- **平台差异**：无（位置判定只用游戏坐标）。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：delegates ferry prefabs to the ferry prefab direction logic / returns backward from the ferry prefab direction logic when behind。P3：TBD-NAV-015a/b。
- **依据**：NAV-ACTOR/generate-routes.ts:831-855,806-829。

### REQ-NAV-016 相对位置（front/behind）

- **行为**：判断地图点相对卡车朝向在前方还是后方。
- **输入/输出**：truck（position/orientation.heading）、node{x,y}（游戏坐标）→ 'front' | 'behind'。
- **边界与错误**：点积为 0 视为 'front'（>=0 分支）。
- **公式**（NAV-ACTOR/generate-routes.ts:806-829）：theta=normalizeRadians(heading*2π+π/2)；若 theta<0 再 normalizeRadians(theta+2π)；dir=[cos(theta), sin(theta)]；v=node-[X,Z]；dot=v·dir；dot<0 → 'behind' 否则 'front'。
- **样例**：heading=0.25 → dir=(-1,0)，node(-100,0) → 'front'，node(100,0) → 'behind'；heading=0.5 → dir=(0,-1)，node(0,-100) → 'front'，node(0,100) → 'behind'（WP3 实测）。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：getRelativePositionOfPoint > detects points in front of and behind the truck / normalizes negative truck headings。P3：TBD-NAV-016a/b。
- **依据**：NAV-ACTOR/generate-routes.ts:806-829。

### REQ-NAV-017 起点节点与方向判定完整流程（calculateFromNodeAndDirection）

- **行为**：给定卡车状态与地图索引，判定“从哪个节点、哪个方向”开始规划路线，并返回是否允许反方向重试。
- **输入**：truck、graphAndMapData、domainEventSink。
- **输出**：{fromNodeUid: bigint, direction: 'forward'|'backward', allowRetryInOppositeDirection: boolean}。
- **边界与错误**：
  - location 判定见 REQ-NAV-046。若 location==null 或 location 是 Road 或 location 是“公司预制件”（companies 中存在 prefabUid===location.uid）→ 用道路回退：nearestRoad = location 是 Road ? location : roadRTree.findClosest(X,Z).road；direction=getDirectionOnRoad；fromNodeUid=两端节点中距卡车（游戏坐标）更近者。
  - 否则（非公司预制件）：fromNodeUid/direction=getDirectionOnPrefab(...)。若 graph 不含该节点：allowRetryInOppositeDirection=true；随后从 graphNodeRTree 找最近 graph 节点，用它重算 fakeTruck（position.X=closest.x、position.Y=closest.z、position.Z=closest.y）并再次 calculateLocation：
    - 结果 null → 若与上次上报的 fromNodeUid 不同则 publish {type:'assertionFailed', where:'generateRoutes: no location after prefab retry', data:{truckGamePos,truckHeading,fromNodeUid(hex)}}，direction='forward'；
    - 结果 Road → direction=getDirectionOnRoad(fakeTruck,...)；
    - 结果预制件 → direction=getDirectionOnPrefab(fakeTruck,...).direction。
  - 节点缺失/roadRTree 无道路 → assertExists 或 TypeError（调用方保证地图完整）。
- **公式/常量**：见 NAV-ACTOR/generate-routes.ts:385-518（分支 :418-451、回退 :453-514；company 判定 :409-413）。
- **样例**：卡车在 A-B 道路上 → fromNodeUid=较近端（A 或 B）、allowRetry=false；卡车在非公司预制件内、入口节点 P0 不在 graph → allowRetry=true，回退到最近 graph 节点；若回退位置仍无 item → direction='forward' 且 sink 收到 assertionFailed（重复调用同节点不再上报）。
- **平台差异**：地图决定投影/评分坐标。
- **验收测试映射**：P1-WP3 <code>wp3-generate-routes.test.ts</code>：calculateFromNodeAndDirection > uses the road the truck is on / falls back to the nearest road when the truck location is unknown / falls back to the nearest road when the truck is in a company prefab；calculateFromNodeAndDirection prefab locations > resolves a prefab location whose node is in the graph / retries from the closest graph node… / recalculates direction from a road… / recalculates direction from a prefab…。P3：TBD-NAV-017a..017f。
- **依据**：NAV-ACTOR/generate-routes.ts:385-518。

### REQ-NAV-018 步骤生成入口 calculateSteps

- **行为**：把路由器输出的 Neighbor 序列转换为 RouteStep 列表（不含 depart/arrive，由调用方补），并 polyline 编码几何。
- **输入**：neighbors（Neighbor[]，非空；首项为起点）、context（tsMapData 所需 key）、signRTree、roundaboutData。
- **输出**：RouteStep[]；每步 geometry 为 polyline 字符串。
- **边界与错误**：
  - neighbors 为空 → Preconditions 抛错（'neighbors must not be empty'）。
  - 相邻 Neighbor 的 nodeUid 相同（重复节点）→ 跳过（不产生步骤）。
  - 节点缺失 → assertExists 抛错。
  - 所有节点都相同 → 返回空步骤数组（RouteStepBuilder.build 返回空）。
- **公式/流程**（NAV-ACTOR/guidance.ts:25-75）：curNode=nodes.get(neighbors[0].nodeUid)；for i=1..n-1：nextNode=nodes.get(neighbors[i].nodeUid)；if curNode.uid===nextNode.uid continue；builder.add(curNode,nextNode,neighbor)；curNode=nextNode；steps=builder.build()；对每步 geometry=polyline.encode(geometry)。
- **样例**：neighbors=[A,B] 单条道路 → 1 步（THROUGH，distanceMeters=neighbor.distance，nodesTraveled=1）；[A,A,B] → 仍 1 步；[] → 抛错。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-small-units.test.ts</code>：guidance.calculateSteps > builds encoded steps for a simple route / skips repeated nodes / throws when neighbors is empty。P3：TBD-NAV-018a..018d。
- **依据**：NAV-ACTOR/guidance.ts:25-75。

### REQ-NAV-019 路段合并规则（RouteStepBuilder.add / mergeWithPreviousStep）

- **行为**：按相邻节点间的 common item 类型决定“并入上一步”还是“新起一步”，并维护环岛 WIP（REQ-NAV-021）。
- **输入**：startNode、endNode、cost{distance,duration}；构造时提供 tsMapData/signRTree/roundaboutData。
- **输出/状态**：内部 steps 数组；build() 输出步骤。
- **边界与错误**：
  - common item 类型不在 Prefab/Ferry/Road/Company → UnreachableError（含伪造类型数据时抛错）。
  - 预制件缺少 prefabDescriptions 条目 → assertExists 抛错。
  - 预制件描述没有 navCurves 时被判定为可合并，但其几何仍需要 lane 信息，实际 toStep 会因 getExtent(空) 抛错（P1 用例记录该行为）。
  - Road/Company → mergeWithPreviousStep：steps 为空时 push 新步骤；否则 appendToStep。
  - Prefab → shouldMergePrefab 为真则 mergeWithPreviousStep；否则新步骤；若已有上一步则 averageStepJoinPoint(prev,new)。
- **公式/常量**：
  - 合并判定 shouldMergePrefab（NAV-ACTOR/route-step-builder.ts:203-247）：prefabDesc.navCurves.length===0 或 desc.nodes.length<=2 或 toRoadStringsAndPolygons(prefabDesc).isVJunction 或 polygons.length>0 → true；否则算 maneuver，若 direction===THROUGH 且（无 laneHint 或每个 lane 的 branches 含 THROUGH 且 activeBranch===THROUGH）→ true；否则 false。
  - appendToStep（:263-277）：prevPoint 与 source 首点的中点替换 prevPoint；target.geometry 追加 source.geometry.slice(1)；nodesTraveled、distanceMeters、duration 相加；trafficIcons 合并。
  - averageStepJoinPoint（:279-290）：a 末点与 b 首点的中点同时赋给两点。
- **样例**：
  - 连续两条 Road 合并为 1 步，nodesTraveled=2，距离/时长为和（实测）。
  - 3 节点预制件、节点 0→1 的 branch 角 0（THROUGH）、单入口 lane → 合并（不产生新步）。
  - 同预制件 branch 角 +π/2（RIGHT）→ 新步骤，且与上一 Road 步做拼接点平均。
  - 双车道预制件且所有 lane 的 branch 都含 THROUGH 且 activeBranch=THROUGH → 合并。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-route-step-builder.test.ts</code>：roads and simple items > merges consecutive roads into a single step / merges company items into the current step / throws for unexpected item types / throws when a prefab has no prefab description；prefab merging > classifies prefabs with no nav curves as mergeable / merges prefabs with two or fewer description nodes / merges v-junction prefabs / merges prefabs containing polygons / merges straight-through prefabs with a single input lane / merges straight-through prefabs when all lanes are through lanes / creates a step for turning prefabs and averages the join point。P3：TBD-NAV-019a..019h。
- **依据**：NAV-ACTOR/route-step-builder.ts:109-201,203-290。

### REQ-NAV-020 预制件 maneuver 判定（calculatePrefabManeuver）

- **行为**：根据预制件 lane/branch 几何、环岛集合、标志牌，计算转向方向、laneHint、merge、环岛出口编号与 banner。
- **输入**：startNode、endNode、prefab、context{tsMapData(nodes,prefabDescriptions), signRTree, roundabouts}。
- **输出**：StepManeuver（direction + laneHint 或 roundaboutExitNumber + banner + lonLat[0,0] 占位）。
- **边界与错误**：
  - ferryLinkUid 非空 → 直接返回 THROUGH（lonLat [0,0]；要求 prefab.nodeUids 同时包含起止节点，否则 assert 抛错）。
  - prefab.nodeUids 的 rotate 后找不到起/止节点 → assert 抛错。
  - prefabDesc 缺失 → assertExists 抛错（消息 unknown prefabDesc for token）。
  - laneInfo.get(startIndex) 缺失 → assertExists 抛错。
  - 遍历所有 lane/branch 后仍无 targetNodeIndex===endNodeIndex 的 branch → console.error + throw（'no direction/branchtype could be found'）。
  - toBranchType/toRoundaboutBranchType 角度超出 ±180° → throw（'unexpected angle ' + abs）。
- **公式/常量**：
  - targetNodeUids=rotateRight(prefab.nodeUids, prefab.originNodeIndex)（:520-523）。
  - isRoundabout=roundabouts.prefabTokens.has(prefab.token)（:531）。
  - branch 命中：direction = isRoundabout ? toRoundaboutBranchType(branch.angle) : toBranchType(branch.angle)（:544-547）。
  - exitAngle=normalizeRadians(atan2(-yB+yA, xB-xA))，A/B 为 branch.curvePoints 倒数第 2/第 1 点经 toMapPosition 后的坐标（:548-565）。
  - roundaboutExitNumber=(startNodeIndex-endNodeIndex+laneInfo.size)%laneInfo.size，0→laneInfo.size（:567-571）。
  - isMerge=(direction===SLIGHT_LEFT||SLIGHT_RIGHT) && prefab.nodeUids.length===3 && 其它入口节点中也有 branch 到同一 endNode 的数量===1（:573-591）。
  - 出口牌：signRTree.findClosest(endNode.x,endNode.y,{radius:30,predicate s.type==='exit'})；存在且 direction!==THROUGH → banner.text='Exit '+sign.textItems[0]（:616-625）。
  - 路名牌：signRTree.search(prefabDesc navCurves 包围盒外扩 10)过滤 type='name'；若尚无 banner：对每个 sign，deltaSign=abs(abs(exitAngle)-abs(nodes[sign.nodeUid].rotation))，若 abs(deltaSign-π/2)<=30° → banner.text=sign.textItems[0] 并 break（:627-680）。
  - 角度映射 toBranchType（:735-754）：deg=round(deg(angle))；|deg|<=2→THROUGH；<=70→SLIGHT_LEFT/RIGHT；<=110→LEFT/RIGHT；<=160→SHARP_LEFT/RIGHT；<=180→U_TURN_LEFT/RIGHT；否则 throw。
  - 角度映射 toRoundaboutBranchType（:756-773）：<=22.5 ROUND_T；<=67.5 ROUND_TR/TL；<=112.5 ROUND_R/L；<=157.5 ROUND_BR/BL；<=180 ROUND_B；否则 throw。
  - 返回（:682-733）：isMerge→{direction:MERGE}；非环岛→{direction, laneHint: inputLanes.length>1 ? lanes.map(branches: lane.branches.map(toBranchType), activeBranch: branches.includes(direction)?direction:undefined) : undefined}；环岛→{direction, roundaboutExitNumber}。
- **样例**：
  - branch 角 0.5 rad（28.6°）→ SLIGHT_RIGHT；-0.5→SLIGHT_LEFT；1.5（85.9°）→RIGHT；-1.5→LEFT；2.2（126°）→SHARP_RIGHT；3.0（171.9°）→U_TURN_RIGHT；4.0（229°）→抛错。
  - 环岛角 0.1→ROUND_T、0.5→ROUND_TR、-0.5→ROUND_TL、1.2→ROUND_R、-1.2→ROUND_L、2.0→ROUND_BR、-2.0→ROUND_BL、3.1→ROUND_B、4.0→抛错。
  - 环岛：3 节点、入口 0→出口 1、laneInfo.size=3 → roundaboutExitNumber=(0-1+3)%3=2。
  - merge：3 节点，节点 0 与节点 1 的 lane 都能到节点 2，且 0→2 角 0.5 → MERGE。
  - 出口牌：endNode(0,100) 同一位置有 type=exit、textItems=['42'] 的 sign → RIGHT 时 banner 'Exit 42'；THROUGH 时无 banner。
  - 路名牌：exitAngle=-π/2、sign 对应 node.rotation=0 → 命中 → banner 文本；rotation=π/2 → 不命中。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-route-step-builder.test.ts</code>：prefab maneuvers > uses a nearby exit sign as the maneuver banner / does not show exit banners for through maneuvers / uses a nearby road name sign as the maneuver banner / detects merge maneuvers / throws when no branch direction can be found / handles ferry-link prefabs as through maneuvers；branch type classification > classifies branch angle …（11 组）/ throws on out-of-range branch angles；roundabouts > maps roundabout exit angle …（9 组）/ throws on out-of-range roundabout exit angles。P3：TBD-NAV-020a..020n。
- **依据**：NAV-ACTOR/route-step-builder.ts:497-773。

### REQ-NAV-021 环岛步骤处理（多预制件环岛）

- **行为**：进入环岛预制件时开启 WIP；在环内逐段累积；离开环岛（或 build）时合并为“环岛步骤 + 出口步骤”，出口方向与编号来自 roundaboutData。
- **输入/状态**：add 的相邻节点；roundaboutData；内部 roundaboutWip。
- **输出**：flush 后 steps 追加 1~2 步：环岛步骤 maneuver={direction: 环岛类型, roundaboutExitNumber}；若存在 lastStep，再追加 ROUND_EXIT 步骤。
- **边界与错误**：
  - 进入：descsIndex.has(startNode.uid) → 建立 WIP（descIndex）。
  - 积累：WIP 存在且 startNode.uid 在 cycleNodeUids → accumulateIntoRoundaboutWip（若已有 lastStep 先 appendToStep(wip.step, lastStep)；lastStep=新步；exitNodeUid=endNode.uid）；返回。
  - 离开：WIP 存在且 startNode 不在 cycle → flushRoundaboutWip 后按普通 item 继续。
  - flush：exit=descs[desc].paths.get(entryNodeUid)?.get(exitNodeUid)；assert(exit!=null || cycleNodeUids.includes(exitNodeUid))，否则抛错（'roundabout flush at unexpected node '+hex）。
  - exit!=null → direction=toRoundaboutBranchType(exit.angle)，roundaboutExitNumber=exit.exitIndex+1。
  - 有 prevStep → averageStepJoinPoint(prevStep, step)；push step。
  - lastStep!=null → lastStep.maneuver={...direction:ROUND_EXIT}；averageStepJoinPoint(step,lastStep)；push lastStep。
- **公式/常量**：见 NAV-ACTOR/route-step-builder.ts:124-146,292-345,485-494；出口编号 = exitIndex+1（:321）。
- **样例**：e→c1→c2→x 后经道路离开；roundaboutData 的 paths[e][x]={exitIndex:1,angle:π/2} → 输出 2 步：[{direction:ROUND_R, roundaboutExitNumber:2},{direction:ROUND_EXIT}]。若在环内 build（无出口路径）且最后一个节点仍在 cycleNodeUids → 输出环岛步 + ROUND_EXIT，不报错。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-route-step-builder.test.ts</code>：roundabouts > accumulates cycle nodes and flushes on exit / flushes a pending roundabout at build time / maps roundabout exit angle %p to %p（9 组）/ throws on out-of-range roundabout exit angles；europe maps and ferry joins > averages the join point when flushing a roundabout after another step。P3：TBD-NAV-021a..021e。
- **依据**：NAV-ACTOR/route-step-builder.ts:109-146,292-345,485-494。

### REQ-NAV-022 交通图标（trafficIcons）

- **行为**：为预制件步骤生成交通灯/停车标志图标（经纬度）。
- **输入**：prefab、startNode、endNode、prefabDesc、nodes。
- **输出**：{type:'stop'|'trafficLight', gameXZ:[x,y]}[]（再由 toStep 映射为 lonLat）。
- **边界与错误**：
  - 输入 lane/branch 中 targetNodeIndex!==endNodeIndex 的分支跳过；只取第一个命中分支（break）。
  - showSemaphores 为真时累积 branch.semaphoresEncountered 的 semaphoreId/curveIndex。
  - semaphoreIndices 为空时，规则前缀是 'stop' 或 'cross_line' 的 trafficRulesEncountered 才被记录（其他规则忽略）。
  - 交通灯位置：center(getExtent(prefabDesc.semaphores))（要求 semaphores 非空；仅输出 1 个，break）。
  - 停车标志：仅当 prefabDesc.signs 中存在 model==='107' 且到该 curve 起点/终点距离 min<=13 时输出 stop 图标，位置为 curve.end 映射坐标。
- **公式/常量**：NAV-ACTOR/route-step-builder.ts:775-870（阈值 13 米 :859；semaphore 中心 :832-839）。
- **样例**：showSemaphores=true、branch.semaphoresEncountered=[{semaphoreId:1}]、desc.semaphores 非空 → 1 个 trafficLight；无 semaphore、trafficRulesEncountered=[{rule:'stop'},{rule:'cross_line'},{rule:'traffic_light'}]、signs 中 model '107' 距离 0 → 2 个 stop 图标（stop 与 cross_line 各一，前提二者 curveIndex 有效且 sign 命中）。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-route-step-builder.test.ts</code>：traffic icons > adds traffic light icons for semaphore branches / adds stop sign icons for stop traffic rules。P3：TBD-NAV-022a..022d。
- **依据**：NAV-ACTOR/route-step-builder.ts:355-386,775-870。

### REQ-NAV-023 车道引导细化与 thenHint（refineLaneGuidance）

- **行为**：在 build 时对相邻步骤做后处理：相邻较近时把“上一步多车道提示”与“下一步车道数”对齐；为下一步方向非 THROUGH 的上一步添加 thenHint。
- **输入/输出**：steps → steps（同数组内容被修改后返回）。
- **边界与错误**：steps 为空 → 返回空（不抛错）；steps[0] 不存在时 for 不执行。
- **公式/常量**（NAV-ACTOR/route-step-builder.ts:445-483）：
  - 若 prevStep.distanceMeters<=300 且 prev/cur 均有 laneHint：activeBranches=prev lanes where activeBranch!=null；若 activeBranches.length===cur.laneHint.lanes.length，则对每个 j：cur.lanes[j].activeBranch==null → activeBranches[j].activeBranch=undefined。
  - 若 prevStep.distanceMeters<=300 且 cur.maneuver.direction!==THROUGH → prev.maneuver.thenHint={direction:cur.direction}。
- **样例**：两步均为 RIGHT、距离 100 米、prev lanes 两条 active、cur lanes 2 条其中第 2 条 active 为 null → 后处理后 prev 第 2 条 activeBranch 变 undefined，prev.thenHint={direction:12(RIGHT)}；若 prev 距离 500 米 → 两者都不做；cur 为 THROUGH → 不加 thenHint。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-route-step-builder.test.ts</code>：lane guidance refinement > clears active branches and adds then hints for nearby steps / skips refinement when steps are far apart / does not add a then hint for through maneuvers。P3：TBD-NAV-023a..023c。
- **依据**：NAV-ACTOR/route-step-builder.ts:445-494。

### REQ-NAV-024 渡轮步骤

- **行为**：相邻节点 common item 为渡轮时生成/合并渡轮步骤；步骤方向与 banner 依起止节点引用的 ferry item 而定。
- **输入/输出**：add 的 Ferry 分支 → steps。
- **边界与错误**：
  - add：若（起点与终点 forwardItemUid 都是渡轮 item）或（起点 forwardItemUid 是渡轮）→ 新步骤（与上一步平均拼接点）；否则若终点 forwardItemUid 是渡轮 → 合并到上一步；否则 console.error + throw（'unexpected ferry stepitem for nodes'）。
  - toStep：起止都引用渡轮 → direction=FERRY(-4)、banner.text=终点渡轮 name；仅一侧引用 → THROUGH；都不引用 → console.error + throw（该分支经 getter 构造数据可达，P1 已覆盖）。
  - 几何：两端都是渡轮 → 优先用 startFerry.connections 中目标 token 的 intermediatePoints 插值折线；无中间点或仅一侧是渡轮 → 两端直线。
- **公式/常量**：NAV-ACTOR/route-step-builder.ts:166-190,399-428；几何见 libs/map/linestring.ts:79-160。
- **样例**：两个渡轮节点（ferryA 有连接到 ferryB）→ 1 步 FERRY，banner.text='Ferry 129'；到达渡轮预制件（起点非渡轮、终点 forwardItemUid 是渡轮）→ 合并为 THROUGH；构造“终点仅 backwardItemUid 是渡轮” → add 抛错。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-route-step-builder.test.ts</code>：ferries > creates a ferry step between ferry nodes / merges a ferry step into the previous step when arriving at a ferry prefab / throws for unexpected ferry nodes；europe maps and ferry joins > averages the join point when appending a ferry step after another step；unreachable defensive branches > throws from toStep for ferry items…。P3：TBD-NAV-024a..024e。
- **依据**：NAV-ACTOR/route-step-builder.ts:166-201,347-443；libs/map/linestring.ts:70-160。

### REQ-NAV-025 步骤字段输出语义

- **行为**：toStep/build 生成的每个 RouteStep 字段有确定语义，供服务端与前端消费。
- **输入/输出**：RouteStep 字段定义见 §2.4。
- **边界与错误**：
  - nodesTraveled：新步骤=1；合并时累加（appendToStep）。
  - distanceMeters/duration：来自 add 的 cost 参数（Neighbor.distance/duration）；合并时累加。
  - maneuver.lonLat：Prefab = center(getExtent(geometry)) 经 toLonLat；Road/Company/Ferry = geometry[0] 经 toLonLat。
  - arrowPoints：Prefab = geometry.length；其他类型 undefined。
  - trafficIcons：仅 Prefab 步骤生成，lonLat=toLonLat(gameXZ)。
  - geometry：build 时统一 map 到经纬度，坐标保留 6 位小数（toFixed(6)）。
  - build 输出后调用方（guidance.calculateSteps）再 polyline 编码。
- **公式/常量**：NAV-ACTOR/route-step-builder.ts:86-89（6 位小数）、347-443（toStep）、485-494（build）。
- **样例**：预制件 geometry 9 点 → arrowPoints=9；道路步 geometry 首点 [-96.00123456,...] → maneuver.lonLat 保留 6 位小数；合并两步后 nodesTraveled=2、distance=两步之和。
- **平台差异**：地图决定投影（usa/ets2）。
- **验收测试映射**：P1-WP3 <code>wp3-route-step-builder.test.ts</code>：roads and simple items > merges consecutive roads into a single step（nodesTraveled 断言）；creates a step for turning prefabs and averages the join point；prefab maneuvers > uses a nearby exit sign…；unreachable defensive branches > throws from toStep for item types…。P3：TBD-NAV-025a..025d。
- **依据**：NAV-ACTOR/route-step-builder.ts:62-107,347-443,485-494；NAV-ACTOR/guidance.ts:60-67。

### REQ-NAV-026 搜索请求构造（createSearchRequest）

- **行为**：由当前遥测/路线与请求的 scope/poiType 构造 SearchRequest。
- **输入**：scope、poiType、{readTelemetry, readActiveRoute}。
- **输出**：NEARBY：{scope:NEARBY, poiType, point:[truck.position.X, truck.position.Z]}；ROUTE：{scope:ROUTE, poiType, point, route}。
- **边界与错误**：无遥测 → throw Error('no truck position available for search')；ROUTE 无活动路线 → throw Error('no active route for "route" search')；非法 scope → UnreachableError。
- **公式/常量**：NAV-ACTOR/search.ts:65-103。
- **样例**：卡车 X=10,Z=20、NEARBY → point=[10,20]；ROUTE 且 activeRoute 存在 → 返回含 route 的请求；ROUTE 无路线 → 抛错。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-search.test.ts</code>：createSearchRequest > throws when there is no telemetry / creates nearby requests / throws for route requests without an active route / creates route requests / throws for unexpected scopes。P3：TBD-NAV-026a..026e。
- **依据**：NAV-ACTOR/search.ts:44-103。

### REQ-NAV-027 文本搜索（SearchServiceImpl.search）

- **行为**：对城市/公司/POI 数据做模糊文本搜索，考虑任务目的地与路线沿线过滤，返回最多 maxSearchResults 条结果。
- **输入**：input 文本、maxSearchResults、context{game, truckLngLat, activeJob, activeRoute}。
- **输出**：SearchResult[]（label 可被 description 覆盖）。
- **边界与错误**：
  - game 为空 → 返回 []。
  - 搜索数据任一条 label==null（构造函数校验）→ 构造 SearchServiceImpl 时抛 Error（validateSearchResults，NAV-ACTOR/search.ts:313-319）。
  - input 为空串 → token 列表为空（正则返回 null → ?? []）→ Fuse 返回全部/空结果（实现按 Fuse $and 空数组行为；P1 用例只断言不抛错且返回数组）。
- **公式/常量**：
  - tokenize：/"([^"]*?"|[^"\s]+)+(?=\s*|\s*$)/g ?? []（:235-237）。
  - Fuse keys/weights：label 3、city.name 2、stateName 1.5、stateCode 1、tags 1；threshold 0.2、distance 0、findAllMatches、ignoreLocation、ignoreDiacritics、sortFn=sortSearchResults（:266-307）。
  - 任务目的地提升：jobDestResultIndex = activeJob ? fuseResults.findIndex(item.nodeUid===activeJob.toNodeUid) : -1；jobResultNodeUid = idx>=0 ? item.nodeUid : undefined；isRoutingToJob = activeRoute?.lookup.nodeUidsSet.has(BigInt('0x'+ (jobResultNodeUid ?? 0)))；jobResult = (!isRoutingToJob && idx>=1) ? splice(idx,1)[0].item : undefined；最后 unshift(jobResult)（:353-368,409-411）。
  - 结果选择顺序（:370-407）：truckLngLat 且 activeRoute → 路线线（所有 steps polyline 解码、cleanCoords）→ searchAlongLine → 按 Fuse id 集合过滤 → reducer(distanceKm=48)；仅 truckLngLat → 按 score 降序（不同分）否则按到卡车距离升序；都无 → Fuse 结果 item。
  - 输出裁剪：slice(0,max)，label = description ?? label（:413-421）。
- **样例**：搜索 'Truck Stop'，两条结果 score 不同 → 高分行在前；任务目的地 item 在 Fuse 结果第 2 位且不在当前路线 → 被提升到第 1 位；结果带 description='Desc' → 返回 label='Desc'。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-search.test.ts</code>：SearchServiceImpl search > returns no results without a game context / returns fuse results with description labels / handles empty search strings / tokenizes quoted search strings / sorts only-truck results by score and distance / searches along an active route and applies the reducer / promotes the destination job result to the front / does not promote job results when already routing to the job / searches using europe data / sorts results with differing fuse scores；<code>wp3-search-sort.test.ts</code>：SearchServiceImpl with fake fuse results > sorts results when fuse scores are missing / sorts results when one fuse score is missing / handles job results at index 0；constructor validation > rejects search data entries without labels。P3：TBD-NAV-027a..027j。
- **依据**：NAV-ACTOR/search.ts:232-422；libs/map/types.ts:826-856。

### REQ-NAV-028 POI 搜索（nearby / along route / synthesize）

- **行为**：按 POI 类别搜索附近或路线沿线的站点/设施，支持把任意经纬度合成一个“Waypoint”搜索结果。
- **输入**：SearchRequest + GameContext。
- **输出**：SearchResult[]（label 同 REQ-NAV-027 覆盖规则）。
- **边界与错误**：
  - game 为空 → []。
  - scope 非 NEARBY/ROUTE → UnreachableError。
  - poiType 非六类之一 → UnreachableError（filterSearchDataByPoi 的 default）。
- **公式/常量**：
  - NEARBY（:487-523）：toLngLat(point) 得 [lng,lat]；searcher bbox = lng±1/lat±1；filterSearchDataByPoi；filter distance(toGameCoord(s.lonLat), point) <= 6000 米；按距离升序。
  - ROUTE（:525-553）：routeLine = route.segments→steps→polyline.decode 拼接 + cleanCoords；searchAlongLine；filterSearchDataByPoi；reducer(distanceKm=48, truckLngLat=toLngLat(point))。
  - searchAlongLine（:555-580）：deltaDeg = 50000 / lengthOfDegree（libs/map/projections 的 constant）；lineChunk(lineString, 200, {units:'kilometers'}) 每段 bbox 外扩 deltaDeg；对每个 bbox 调 searcher；结果 flat 后按 id 去重（Map）。
  - 类别过滤（:583-613）：COMPANY→type==='company'；DEALER→type==='dealer'；FUEL/REST/SERVICE/RECRUITING→type==='serviceArea' 且 facilityUrls 中任一 URL 以 '/gas_ico.png'|'/parking_ico.png'|'/service_ico.png'|'/recruitment_ico.png' 结尾。
  - synthesizeSearchResult（:460-485）：toGameCoords(lngLat)；graphNodeRTree.findClosest(...).node；返回 {id:Math.random()（非确定）, type:'serviceArea', nodeUid:hex, lonLat, facilityUrls:[], tags:[], label:'Waypoint', sprite:'marker', stateName/stateCode/city/dlcGuard 来自 toBaseProperties}。
- **样例**：nearby COMPANY 两条（近/远）→ 近的在前；FUEL 只保留 facilityUrls 含 gas_ico 的服务区；ROUTE 会调用 searcher 与 reducer；synthesize([-96,39],{map:'usa'}) → label='Waypoint'、type='serviceArea'。
- **平台差异**：地图决定 toGameCoord/toLngLat 投影（usa/ets2）。
- **验收测试映射**：P1-WP3 <code>wp3-search.test.ts</code>：SearchServiceImpl searchPoi > returns no results without a game context / searches for nearby companies sorted by distance / searches for nearby dealers / filters facility icons for poi type …（4 组）/ searches along a route / labels results with descriptions / throws for unexpected scopes / searches nearby POIs using europe data / searches along routes using europe data / throws for unexpected poi types；synthesizeSearchResult > 2 用例。P3：TBD-NAV-028a..028k。
- **依据**：NAV-ACTOR/search.ts:424-614；libs/map/projections.ts（lengthOfDegree）。

### REQ-NAV-029 搜索结果基础属性与相对卡车信息

- **行为**：为搜索结果补齐州/城市信息；把结果转换为“相对卡车的距离/方位”。
- **输入/输出**：
  - toBaseProperties(node, SearchIndices) → {dlcGuard:0, stateName, stateCode, city:{name,stateCode,distance}}。
  - createWithRelativeTruckInfoMapper(map, readTelemetry) → (SearchResult) => SearchResultWithRelativeTruckInfo。
- **边界与错误**：
  - 最近国家节点找不到对应国家 → console.error 并返回 {dlcGuard:0,stateName:'unknown State',stateCode:'??',city:{name:'unknown city',stateCode:'??',distance:0}}。
  - 无遥测（mapper）→ assertExists 抛错。
  - cityRTree/cityPointRTree 无匹配城市 → 行为依赖数据结构（断言式，调用方保证索引存在）。
- **公式/常量**：见 NAV-ACTOR/search.ts:124-178,105-121。
  - 国家：closestNode=countryPointRTree.findClosest(node.x,node.y).node；country=countriesById.get(closestNode.forwardCountryId) ?? get(backwardCountryId)。
  - 城市：containing=cityRTree.search(点 bbox).find(stateCode===country.code) → {name,stateCode,distance:0}；否则 nearest=cityPointRTree.findClosest(...,{predicate stateCode===country.code}) → {name,stateCode,distance:distance(nearest,node)}。
  - mapper：distance=distance([truckX,truckY], toGameCoords(result.lonLat))（米）；bearing=turf.bearing(truckLngLat, result.lonLat, {final:false})。
- **样例**：节点落在 country id=1（Test State/ST）且城市 bbox 命中 'Contained City' → stateName='Test State'、city.distance=0；无包含城市时最近城市 'Nearest City'、distance>0；未知国家 → '??'。
- **平台差异**：mapper 的投影由 map 决定。
- **验收测试映射**：P1-WP3 <code>wp3-search.test.ts</code>：createWithRelativeTruckInfoMapper > 3 用例；toBaseProperties > resolves country, containing city, and city distance / falls back to the nearest city / treats unknown countries as unknown。P3：TBD-NAV-029a..029e。
- **依据**：NAV-ACTOR/search.ts:105-178。

### REQ-NAV-030 搜索结果排序（sortSearchResults）

- **行为**：Fuse 的 sortFn：先按匹配分，再按城市，再按结果类型优先级，最后按 label 字典序。
- **输入/输出**：FuseSortFunctionArg a,b → number（负= a 前）。
- **边界与错误**：a.item[4]（tags）任一不是数组 → throw Error('unexpected non-arrays at key 5')；tags 中缺失 i===0 的类型项 → assertExists 抛错。
- **公式/常量**（NAV-ACTOR/search.ts:180-190,616-668）：
  1. a.score!==b.score → a.score-b.score。
  2. aCity=a.item[1]；两者都有 → localeCompare。
  3. 仅 a 有城市 → 1；仅 b 有城市 → -1（即城市类结果排在 POI 之后）。
  4. aType=aTags.find(t=>t.i===0).v；不同 → searchPropertyPriority[aType]-searchPropertyPriority[bType]。
  5. label（a.item[0].v）localeCompare。
- **样例**：company(0) vs dealer(4) → -4（company 前）；city vs company → city 后（1）；同类型 label 'A' vs 'B' → 负；tags 传 undefined → 抛错。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-search-sort.test.ts</code>：sortSearchResults > orders by score when scores differ / orders by city name when scores are equal / puts cities before POIs / throws for non-array tags / orders by result type priority / orders by label when types are equal。P3：TBD-NAV-030a..030f。
- **依据**：NAV-ACTOR/search.ts:180-190,616-668。

### REQ-NAV-031 路线计划、停靠点排序与重规划调度（SB）

- **行为**：维护司机的路线计划（路点 + 最终目的地/当前任务），在每次变化时把所有路点排序、逐段生成路线、合成一条可导航折线并广播；繁忙时合并后续请求。
- **输入**：waypoints（地图选点 + 已接受的加油/休息点）、finalDest（用户自选终点）、jobDest（当前任务）、jobRouteOff（用户按 End）、settings.routeMode、truckState。
- **输出**：内存 ActiveRoute（§2.7）+ WS route 消息 + notice 消息；replan 返回 null（成功）或错误文本。
- **边界与错误**：
  - 无卡车位置 → buildRoute 返回 'No position from the game yet'（HTTP 409 error）。
  - 所有段都失败 → 'No route found'。
  - 单段生成异常 → log('leg error', …)，该停靠点跳过并加入 skipped；成功段继续；若有 skipped → broadcast {type:'notice', text:"Can't reach X, skipped"}。
  - 计算异常 → 'Route calculation failed'。
  - replan 期间再次 replan → replanQueued=true（不并发）；当前计算结束后自动再跑一次。
  - 无计划且已有路线 → clearRoute 并广播 route=null。
  - legFrom：段方向优先“上一段到达方向”；若上一段末节点是服务区且该方向无邻居 → 反向；两种方向都失败 → undefined。
- **公式/常量**：
  - 有效终点：finalDest ?? (settings.autoRouteJob && !jobRouteOff ? jobDest : null)（SB:732-734）。
  - 停靠点排序 orderStops（SB:736-801）：cost(seq)=Σ metres(prev, w) + (final ? metres(last, final) : 0)；metres 为 haversine：k=π/180；dLat=(b.lat-a.lat)k；dLng=(b.lng-a.lng)k·cos(meanLat·k)；距离=√(dLat²+dLng²)·6371000（SB:1213-1219）。≤7 个路点：全排列取最小；>7：最近邻构造初始解 + 2-opt（区间反转，改进>1e-6）循环至无改进。
  - 道路合成（SB:891-976）：line = 各 step polyline 解码后顺序拼接；stepStart[i]=该步首个 line 下标；stopEnd[i]=该段末 line 下标；cum 为累计经纬度米（显示层近似，ADR-017）；lineMetres=cum 末值；physPerLine = lineMetres>0 ? route.distance/lineMetres : 1/MAP_SCALE（**game unit / 经纬度米**的换算因子；MAP_SCALE 仅服务端显示标称，ADR-017/ADR-023）；duration=Σleg.duration（**real second**）；distance=Σleg.distanceMeters（**game unit；RawRoute 全量总计**）；traffic 图标按“该步几何内最近 line 点”定位。显示换算仅 server。
  - 沿途停靠点 stopsAlong（SB:999-1042）：line 包围盒外扩 0.05°；只考虑含 parking_ico/gas_ico/service_ico 的服务区；最近 line 顶点距离×physPerLine<150 **game unit**（阈值口径随 P4-W2/P5 校准）；按 line 下标升序。
- **样例**（构造）：卡车位置到 2 个路点 + 最终终点的直线距离分别为 1000/800/1200/900 米；6 种顺序中（w2→w1→final）总里程最小 → 采用该顺序。7 个以上路点时用 NN+2-opt（结果不保证全局最优）。某段不可达 → 广播 notice 且该段被跳过。
- **平台差异**：无（haversine 与地图无关；固定 'usa' 传给 createRouteKey，SB:826）。
- **验收测试映射**：P1 无（SB 域；WP7 app-server 测试负责，当前并行进行中）。P3：TBD-NAV-031a（≤7 全排列）、031b（>7 NN+2-opt）、031c（legFrom 方向延续/服务区翻转）、031d（replan 合并/错误文本/skipped notice）。
- **依据**：SB:700-1000；服务器 map 数据与 setting 见 SB:78-130。

### REQ-NAV-032 路线进度与剩余距离（SB）

- **行为**：把卡车经纬度投影到当前路线折线上，得到最近段/沿线距离、剩余 game unit（ADR-023）、剩余游戏 ETA、下一 maneuver 与偏航距离。
- **输入**：route（ActiveRoute）、truckLngLat()（来自 telemetry placement）。
- **输出**：{offRouteMeters（由 line 米×physPerLine 得 **game unit**；阈值口径随 P4-W2/P5 校准）, remaining（**game unit**，RawRoute 全量总计派生）, eta（**real second**：remaining*avg）, next（下一步下标）, toNext（**game unit**，到下一步起点）, nearestIndex（最近段起点下标）} 或 null；line/cum 的经纬度米为显示层近似（haversine，ADR-017）；结果按 route.createdAt+位置缓存。显示换算仅 server（ADR-023）。
- **边界与错误**：无 route 或无卡车位置 → null；路线折线 <2 点 → 固定返回 {offRouteMeters:0,remaining:0,eta:0,next:steps.length-1,toNext:0,nearestIndex:0}。
- **公式/常量**（SB:1221-1312）：
  - 投影：kx=cos(lat·π/180)·111320，ky=110540；对线段 ab 求 t=clamp(-(a·d)/(d·d),0,1)，最近距离 d=|a+t·d|；搜索窗口 [lastSeg-40, lastSeg+800]；若窗口结果 dist·physPerLine>60 米 → 全线段扫描 [0,line.length)。
  - along = cum[seg] + t·(cum[seg+1]-cum[seg])；remaining = cum[last]-along。
  - next = 第一个 stepStart[s]>seg 的 s；否则 steps.length-1；toNext = max(0, cum[min(stepStart[next], last)] - along)。
  - avg = route.distance>0 ? route.duration/route.distance : 0.05（**real second / game unit**）；eta = remaining·physPerLine·avg。
  - offRouteMeters = 最近距离×physPerLine。
  - 缓存：key = route.createdAt + '|' + pos[0] + '|' + pos[1]（SB:1227-1239）。
  - state.nav：remaining×MAP_SCALE（显示游戏米）、eta×MAP_SCALE（显示游戏秒；MAP_SCALE 仅为显示标称，ADR-017）、offRoute=offRouteSince>0、progressIndex、progress（REQ-NAV-042）、nextIndex、toNext（SB:2318-2332）。
- **样例**：路线折线 1000 经纬度米（显示层近似）、physPerLine=1、duration/distance=0.05 **real second/game unit**；卡车在 400 米处 → remaining=600 **game unit**、eta=30 真实秒、offRouteMeters≈0；state.nav.remaining=12000 显示游戏米（600×20）、eta=600 显示游戏秒（30×20，ADR-017）。若卡车距线 50（game unit 派生）→ offRouteMeters=50；偏航阈值 40 的显示/原始口径由 P4-W2/P5 校准。
- **平台差异**：无。
- **验收测试映射**：P1 无（SB 域，WP7）。P3：TBD-NAV-032a（投影/窗口/全扫）、032b（remaining/toNext/next）、032c（缓存失效/新路线）、032d（<2 点退化）。
- **依据**：SB:1221-1312,2318-2332。

### REQ-NAV-033 行程计划与 ETA 校准（SB）

- **行为**：计算到达每个停靠点的游戏时刻与总时长（含各点停留与交通等待），并用游戏 GPS 的导航时间校准模型；每 5 秒最多校准一次。
- **输入**：route、routeProgress、settings.eta、settings.rest.durationMin、traffic 列表、etaCal、tel.ch['truck.navigation.time']。
- **输出**：TripPlan {stops:[{id,name,kind,n,arriveMin,stayMin}], totalMin, driveMin, waitMin, stopMin, lights, signs, cal} 或 null。
- **边界与错误**：
  - 无 route 或无进度 → null。
  - gameMinutesAlong：toIdx<=fromIdx → 0；route.distance=0 时 secPerMetre 兜底 0.05。
  - calibrateEta：仅当 route.stops.length===1、navTime 为数字且>0、offRouteMeters<=40、ours>=5 分钟时学习；ratio 不在 (0.4,2.5) 不更新。
- **公式/常量**（SB:1045-1150）：
  - gameMinutesAlong(from,to) = (cum[to]-cum[from])·physPerLine·(route.duration/route.distance)·MAP_SCALE / 60（·MAP_SCALE 为真实秒→游戏分钟的显示标称，ADR-017；cum 经纬度米为显示近似）。
  - 每段：drive=gameMinutesAlong(prev,end)；nL=该区间 trafficLight 数、nS=其余（stop）；wait=((nL·lightWaitSec + nS·stopSignWaitSec)·CITY_TIME_SCALE)/60；leg=(drive+wait)·etaCal；累计 driveMin/waitMin/lights/signs。
  - 停留 stayFor：终点→0；fuel→15；service→25；rest→settings.rest.durationMin(600)；其他→pointStopMin(0)。arriveMin=t（到达时刻），随后 t+=stay，stopMin+=stay。
  - totalMin = t - 最后一个停靠点的 stayMin（到达终点即结束，不算终点停留）。
  - 校准：etaCal = etaCal·0.9 + ratio·0.1，ratio = (navTime/60)/ours。
- **样例**：只到终点、剩余 5000 **game unit**、duration/distance=0.06 **real second/game unit**、etaCal=1、1 个交通灯 + 1 个停车标志 → drive=5000·0.06·20/60=100 游戏分钟（×20 为显示标称）；wait=((15+4)·3)/60=0.95；totalMin=100.95。若 navTime=7200 游戏秒（120 分钟）、ours=100.95 → ratio≈1.1887 ∈(0.4,2.5) → etaCal=0.9+0.1189=1.0189。若 navTime 对应 30 分钟（ratio≈0.297）→ 不更新。
- **平台差异**：无。
- **验收测试映射**：P1 无（SB 域，WP7）。P3：TBD-NAV-033a（分段驱动/等待/停留）、033b（totalMin 不含终点停留）、033c（校准边界 ratio/ours/offRoute）、033d（红绿灯计数）。
- **依据**：SB:1044-1150；settings.eta 默认值 SB:116-125；settings.rest.durationMin SB:95。

### REQ-NAV-034 时区规则（SB）

- **行为**：按游戏坐标给出当地时区偏移（相对 UTC 的分钟数）与缩写，用于 clockTz、交付窗口与到达时间显示。
- **输入**：游戏坐标 (x, z)（x=游戏 X，z=游戏 Z）；countries/cities 数据（来自 map parser 的 usa-countries.json 等）。
- **输出**：{offset: number（分钟，UTC+offset）, abbr: string}；localShift=offset-BASE_TZ_MIN（相对游戏时钟基准的分钟差）。
- **边界与错误**：
  - 无最近城市/国家 → offset=BASE_TZ_MIN，abbr 由 TZ_ABBR 表或 'UTC'+offset/60 生成。
  - 单位说明：offset 与时间字符串中的 GMT±h 一致（如 -420 = UTC-7）。
- **公式/常量**（SB:309-358）：
  - BASE_TZ_MIN=-420（游戏时钟基准=太平洋时间 UTC-7）。
  - tzAt(x,y)：遍历 cities 取 hypot(c.x-x,c.y-y) 最小者 → 其 state(=countryToken) → country；tz=country.timeZone ?? BASE_TZ_MIN；遍历 country.secondaryTimeZones，若 extent[minX,minY,maxX,maxY] 包含 (x,y) → tz=secondary.timeZone。
  - abbr：若 country.timeZoneName 匹配 /mst|mdt/ 且 tz===country.timeZone → 'MT'；否则 TZ_ABBR[tz]（-480/-420→PT，-360→MT，-300→CT，-240→ET）或 'UTC'+tz/60。
  - localShift(x,y)=tzAt.offset-BASE_TZ_MIN。
- **样例**：最近城市属 tz=-360 的州 → offset=-360、abbr='MT'、localShift=+60 分钟；加州 tz=-420 → shift=0、abbr='PT'；东部 tz=-240 → shift=+180、abbr='ET'；未知 → offset=-420、abbr='UTC-7'。
- **平台差异**：无（数据来自打图产物；缺失时走兜底）。
- **验收测试映射**：P1 无（SB 域，WP7）。P3：TBD-NAV-034a（最近城市/国家）、034b（secondaryTimeZones 覆盖）、034c（abbr 表与 MST 特例）、034d（兜底）。
- **依据**：SB:309-358,2310-2315。

### REQ-NAV-035 交付窗口与到达时刻（SB）

- **行为**：计算交付剩余时间、ETA（优先游戏 GPS）、窗口起点/终点、提前量 spare/early 与本地时区信息；用户可录入窗口起点并持久化。
- **输入**：jobInfo（companyId/cityId/deliveryTime 绝对游戏分钟）、game.time、navigation.time/distance、tripPlan、route.destination、settings.delivery.windowHours、earliestByJob（job-windows.json）。
- **输出**：DeliveryTiming（§2.8）或 null；WS state.timing 同结构。
- **边界与错误**：
  - 无任务信息、deliveryTime 或 game.time 非数字 → null。
  - eta 可能为 null（无游戏 GPS 且无对应计划）→ spare/early 为 null。
  - /api/job/earliest PUT：无活动任务 → 409 {error:'No active job'}；earliest 非有限数字 → 删除该 job 的录入；成功返回 {earliest: value|null} 并写 job-windows.json。
- **公式/常量**（SB:1316-1394,2615-2625）：
  - jobKey = companyId + '@' + cityId + '@' + deliveryTime。
  - dueIn = deliveryTime - now。
  - eta 判定：若计划没有中途停靠点（plan.stops.length<=1 或 plan 为 null）且 navTime>0 且 navDist>0 → eta=navTime/60、etaSource='game'；否则若 plan 存在且（destination.kind==='job' 或 destination.nodeUid===jobDest.nodeUid）→ eta=plan.totalMin、etaSource='dashlink'。
  - earliest = 用户录入 ?? (windowHours>0 ? deliveryTime - windowHours·60 : null)；windowHours 默认 5。
  - arrival = now + eta（eta 非 null 时）。
  - spare = eta!=null ? dueIn-eta : null；early = earliest!=null && arrival!=null && arrival<earliest ? earliest-arrival : null。
  - tz.here = tzAt(placement.pos[0], placement.pos[2])；tz.dest = 目的公司（companies 中 token===companyId 且 cityToken===cityId）坐标的 tzAt，找不到则用 here；shift=offset-BASE_TZ_MIN。
- **样例**：now=1000、deliveryTime=1200、dueIn=200；无中途停靠、navTime=6000 秒 → eta=100、etaSource='game'；windowHours=5 → earliest=900、arrival=1100 → spare=100、early=null（不早于窗口）。若用户录入 earliest=1300 → early=1300-1100=200。若 eta 来自 dashlink=250 → spare=-50（晚于窗口关闭）。
- **平台差异**：无。
- **验收测试映射**：P1 无（SB 域，WP7）。P3：TBD-NAV-035a（无任务/无时间 → null）、035b（etaSource game vs dashlink）、035c（窗口猜测与录入）、035d（spare/early 边界）、035e（时区 here/dest）、035f（earliest 持久化 API）。
- **依据**：SB:1314-1394,2615-2625；settings.delivery 默认 SB:101。

### REQ-NAV-036 休息计划（SB）

- **行为**：基于休息倒计时与交付窗口，给出“必须休息/用空余时间休息/在最后停靠点等待”的建议。
- **输入**：settings.rest、route、routeProgress、route.onRoute、deliveryTiming、tel.ch['rest.stop']、tel.ch['local.scale']。
- **输出**：RestPlan{type:'required'|'spare'|'wait', stop, etaMin, detail} 或 null；WS state.restPlan 发布为 {type,name,etaMin,detail,lngLat}。
- **边界与错误**：
  - settings.rest.enabled=false 或 planOnRoute=false 或 无 route 或 路线已含 kind==='rest' 的停靠点 → null；无进度 → null。
  - ahead（前方可选休息点：index>nearestIndex、含 parking_ico、若 prefer==='withFuel' 还需 gas_ico）为空 → null。
  - 交付计划不存在或终点不是 job → 只可能返回 required（required 条件不满足时返回 null）。
- **公式/常量**（SB:1396-1479,1403-1413）：
  - toEnd=gameMinutesAlong(nearestIndex, line.length-1)；restIn=tel.ch['rest.stop']。
  - a) 若 restIn 是数字且 0<=restIn<toEnd：reachable=ahead.filter(eta<=restIn-10)；pick=reachable 最后一个，否则 ahead[0]；type='required'；detail='Rest needed in '+fmtMin(restIn)+', last stop before then'。
  - t=deliveryTiming()；restFits = t.spare!=null && t.spare>=settings.rest.durationMin+30。
  - b) t.early!=null && t.early>2：若 useSpareTime && restFits → type='spare'，detail='Arriving X before the window opens, rest at the last stop, you still arrive on time'；否则 type='wait'，detail='Arriving X before the window opens, wait X at the last stop (realWaitText(X)); a full rest would make you late'。
  - c) useSpareTime && restFits → type='spare'，detail='X spare, rest at the last stop and still arrive on time'。
  - 否则 null。
  - realWaitText(gameMin)：scale=local.scale>0?local.scale:19；sec=round(gameMin·60/scale)；sec<90 → '≈ '+sec+' s real time'，否则 '≈ '+round(sec/60)+' min real time'。
  - fmtMin(m)：h=floor(m/60)，mm=round(m%60)；h>0 → 'h h mm min'，否则 'mm min'（注意可能出现 '1 h 60 min' 的进位边界，需在 P3 明确取舍/照旧）。
- **样例**：restIn=30、toEnd=120、ahead 的 eta 为 10/20/40 → reachable=[10,20] → pick=20 → required。early=200、restFits=false → wait，detail 含 'wait 3 h 20 min at the last stop (≈ 10 min real time)'（scale=19：200 游戏分=12000 秒/19≈632 秒→10 分钟）。spare=700、durationMin=600 → restFits（700>=630）→ spare。
- **平台差异**：无。
- **验收测试映射**：P1 无（SB 域，WP7）。P3：TBD-NAV-036a（required 选择/最近可达）、036b（early→spare/wait）、036c（spare→spare）、036d（realWaitText/fmtMin 边界）。
- **依据**：SB:1396-1485；settings.rest 默认 SB:88-96。

### REQ-NAV-037 语音短语生成（SB）

- **行为**：把路线/ maneuver/距离/路牌/车道信息转换成英语语音文本；不依赖语音引擎。
- **输入**：step（direction/banner/exit/lanes）、距离（物理米）、单位设置（imperial/metric）、settings.voice。
- **输出**：短语字符串；say() 负责输出（REQ-NAV-038）。
- **边界与错误**：
  - spokenDistance 对任意非负距离有定义；负值按 0 处理（Math.max 兜底，实际不会传入）。
  - spokenSign 无输入 → ''。
  - spokenTurn 未知方向码 → 'continue'。
  - spokenLanes：lanes 少于 2 条，或没有 active，或全部 active → ''。
- **公式/常量**（SB:2058-2139）：
  - spokenDistance(m)：
    - metric：m<950 → r=(m<300?50:100)，'max(r, round(m/r)·r) metres'；否则 km=round(m/500)/2，km===1 → '1 kilometre' 否则 'km kilometres'。
    - imperial：ft=m·3.28084，mi=m/1609.34；mi<0.18 → r=(ft<600?50:100)，'max(r, round(ft/r)·r) feet'；mi<0.35 → 'a quarter mile'；mi<0.65 → 'half a mile'；mi<0.85 → 'three quarters of a mile'；否则 r=round(mi·2)/2，r===1→'1 mile' 否则 'r miles'。
  - spokenSign(t)：空→''；' · '→', '；/\b(I|US|SR|CA|NV|AZ|TX)-(\d+)/g → 'X N'（空格）；/(\d+)\s?([NSEW])\b/g → 'N North/South/East/West'。
  - spokenTurn(d,exit)：d∈[21,28] → 'at the roundabout, take the '+(ORD[exit] || (exit? exit+'th':'next'))+' exit'；否则 {0:'continue straight',1:'keep left',2:'turn left',3:'turn sharply left',4:'make a U-turn',11:'keep right',12:'turn right',13:'turn sharply right',14:'make a U-turn',29:'exit the roundabout',-1:'merge',-3:'you will arrive at your destination',-4:'take the ferry'} 查表，否则 'continue'。ORD=['','first','second','third','fourth','fifth','sixth','seventh','eighth']。
  - spokenLanes(lanes)：见 §1.3；n=active 数，num=['','the','the two','the three','the four'][n]??n；lane=n===1?'lane':'lanes'；首 active 为 0 → 'use {num} left {lane}'；末 active 为 last → 'use {num} right {lane}'；否则 'use {num} middle {lane}'。
- **样例**：
  - spokenDistance：400→imperial 'a quarter mile'、metric '400 metres'；120→metric '100 metres'、imperial '400 feet'；700→imperial 'half a mile'；1200→metric '1 kilometre'、imperial 'three quarters of a mile'；2000→imperial '1 mile'；3000→imperial '2 miles'。
  - spokenSign('I-5 N · Burlington') = 'I 5 North, Burlington'。
  - spokenTurn(21,2)='at the roundabout, take the second exit'；spokenTurn(21,0)='at the roundabout, take the next exit'；spokenTurn(12)='turn right'；spokenTurn(29)='exit the roundabout'；spokenTurn(-4)='take the ferry'。
  - spokenLanes([{branches:[12],active:12},{branches:[11]}])='use the left lane'；[{...},{branches:[12],active:12}]='use the right lane'；两条 active 且都不在边缘 → 'use the two middle lanes'。
- **平台差异**：无（纯文本）；语音通道差异见 REQ-NAV-038。
- **验收测试映射**：P1 无（SB 域，WP7）。P3：TBD-NAV-037a（spokenDistance 全分支/单位）、037b（spokenSign）、037c（spokenTurn 全表+环岛序号）、037d（spokenLanes 边界）。
- **依据**：SB:2034-2139。

### REQ-NAV-038 语音时机与输出通道（SB）

- **行为**：按速度/距离/是否高速决定何时播报转弯（提前量与最终提醒），避免重复与过密；按设置输出到 PC 或设备。
- **输入**：routeProgress（toNext/next）、route、settings.voice、telemetry（truck.speed、offRouteSince）。
- **输出**：say(text, urgent) → PC 语音（pcTts.speak）或 WS {type:'say', text, urgent, rate, volume}；日志 log('voice:', text)。
- **边界与错误**：
  - voice.output==='off' 或 !voice.guidance 或文本为空 → 不播报。
  - 偏航期间（offRouteSince 非 0）→ voiceTick 直接返回。
  - 方向为 0/-1/-2（直行/合流/depart）→ 不播报。
  - 同一 maneuver 的同一阶段（final/early）只播一次（spoken 集合，按 next+阶段）；路线换新（createdAt 变化）清空。
  - 早呼：高速时距上次播报 <5000ms → 不播。
- **公式/常量**（SB:2044-2056,2141-2210）：
  - speed=max(abs(truck.speed),3)（m/s）；highway=speed>18。
  - finalAt = highway ? max(120, speed·6) : max(50, speed·8)（物理米）。
  - earlyAt = settings.voice.earlyM（默认 2000 米）。
  - final 条件：toNext<=finalAt → 播报 'In '+spokenDistance(toNext)+', '+what+(!highway?onto:'')+thenTxt+'.'（urgent=true）；what 对 -3（ARRIVE）为 'you will arrive at '+banner（无 banner 时 'your destination'），中途停靠点则为 'you will reach your stop, '+banner 去掉 'Stop N: ' 前缀；其他方向用 spokenTurn。onto=非 ARRIVE 且有 banner ? ' towards '+spokenSign(banner) : ''。thenTxt=chained ? ', then '+spokenTurn(after.direction,after.exit) : ''。
  - chained = after 存在 && step.distance<300 米 && after.direction ∉ {0,-1,-2}；chained 时同时标记下一步的 early/final 已播（after.distance<150）。
  - early 条件：highway && toNext<=earlyAt && toNext>max(700, finalAt·3) 且未播 early、距上次≥5000ms → 播报 'In '+spokenDistance(toNext)+', '+what+onto+(。+首字母大写 laneHint 当 laneHint 非空)。
  - 输出：say：output==='pc' → pcTts.speak(text, urgent, {pcVoice, rate, volume})；否则 broadcast {type:'say', text, urgent, rate, volume}；空文本/off 不下发并直接返回。
- **样例**：speed=30（highway），toNext=1000 → finalAt=180、earlyAt=2000、1000>max(700,540)=700 → early 播报 'In three quarters of a mile, turn right towards I 5 North. Use the two right lanes.'；toNext=150 → <=180 → final 播报 'In 500 feet, turn right.'（urgent 切断旧提示）。town：speed=5 → finalAt=max(50,40)=50；toNext=50 → final 播报。
- **平台差异**：语音引擎（pc）由 platform.ts 实现（REQ-PLAT）；device 通道由前端播放（REQ-WEB）；本域只约束文本与时机。
- **验收测试映射**：P1 无（SB 域，WP7；WP8 web 的 say 消息消费）。P3：TBD-NAV-038a（highway final/early 阈值与间距）、038b（town final）、038c（chained 合并与去重）、038d（ARRIVE/停靠点文本、laneHint 大写）、038e（say 通道与 off）。
- **依据**：SB:2044-2210。

### REQ-NAV-039 过站/到达事件（SB）

- **行为**：检测中途停靠点“路过”与最终到达，触发语音、WS arrived 事件、清理计划并重规划。
- **输入**：route、routeProgress、telemetry（truck.speed）。
- **输出**：WS {type:'arrived', name, stop?:true}；voice 句子；waypoints/finalDest/jobRouteOff 状态变化；replan 调用。
- **边界与错误**：
  - 过站判定仅在 route.stops.length>1 且 !routing_busy 时进行；nearestIndex>=stopEnd[0]-1 且 metres(pos,line[stopEnd[0]])·physPerLine<80。
  - 到达判定仅在 route.stops.length===1 且 remaining<40 物理米且 abs(speed)<1 m/s。
  - 到达后若已播报过 arrived（同一路线）不重复播；arrivedSince 计时 8000ms 后才真正广播并清路；条件不满足时 arrivedSince 归零。
- **公式/常量**（SB:2216-2259）：阈值 80 米、40 米、1 m/s、8000 ms。
- **样例**：单段路线剩余 30 米、速度 0.5 m/s → 播 'You have arrived at <name>.'，8 秒后广播 arrived 并清路；多段路线第 1 站距车 79 米 → 广播 {type:'arrived',name,stop:true}、语音 'Stop reached: <name>.'、移除该 waypoint 并 replan。
- **平台差异**：无。
- **验收测试映射**：P1 无（SB 域，WP7）。P3：TBD-NAV-039a（过站 80m）、039b（到达 40m/1m/s/8s 去抖）、039c（已播报去重与状态清理）。
- **依据**：SB:2212-2259。

### REQ-NAV-040 偏航检测与自动重规划（SB）

- **行为**：当卡车持续偏离路线且正在行驶时，触发重规划并语音提示；限制频率。
- **输入**：routeProgress.offRouteMeters、truck.speed、routing_busy、lastReroute、settings.voice.guidance。
- **输出**：offRouteSince 状态（state.nav.offRoute）、lastReroute、语音 'Recalculating.'（urgent）、replan 调用。
- **边界与错误**：offRouteMeters<=40 或 speed<=2 → offRouteSince 清零（不是偏航）；满足偏航但距上次重规划<=15 秒或正在计算 → 不重规划；连续偏航需满 4000ms。
- **公式/常量**（SB:2260-2277）：OFF_ROUTE_M=40 物理米；speed 阈值 2 m/s；持续时间 4000 ms；REROUTE_COOLDOWN_MS=15000。
- **样例**：卡车离线 55 米、速度 10 m/s，持续 4.1 秒 → 语音 Recalculating. 并 replan；之后 10 秒内再次偏航 → 不重规划。
- **平台差异**：无。
- **验收测试映射**：P1 无（SB 域，WP7）。P3：TBD-NAV-040a（阈值/持续时间）、040b（冷却与 busy）、040c（状态字段 offRoute 的时序）。
- **依据**：SB:715-719,2260-2277,2318-2332。

### REQ-NAV-041 junction/lane 视图触发阈值

- **行为**：为前端 junction view 提供每步的 lanes/then/exit 数据，前端按速度与距离阈值决定放大、显示车道、震动与 banner 状态。
- **输入**：route steps（服务端）；state.nav.next/after/toNext/nextIndex（客户端）。
- **输出**：服务端 steps 字段：direction（数字字符串）、banner、lngLat、distance（**game unit**；P1 字段名遗留）、duration（**real second**）、exit、then、lanes[{branches:number[],active?:number}]；ARRIVE 步 banner 对中途停靠点为 'Stop N: name'，终点为目的地名（SB:921-951；ADR-023）。
- **边界与错误**：
  - 无 nav 或 nav.offRoute → 客户端不做 junction 判定（info=null）。
  - direction 为 -2(DEPART)/-4(FERRY) → 不触发 junction view。
  - lanes 缺失 → 视为 []。
- **公式/常量**：
  - 客户端 junctionInfo（AJ:96-107）：d=Number(direction)；d===-2||d===-4→null；lanes=n.lanes||[]；laneChoice=lanes.length>=2 && lanes.some(active==null)；chained=nav.after && Number(after.direction)!==0 && (next.distance??Infinity)<600；busy=lanes.length>=3 || chained || isRoundabout(d)（21..29）；若 d===0 && !laneChoice && !busy → null。
  - 触发（AJ:117-148）：secs=toNext/max(speed,4)；lead=(leadSec??15)·(busy?1.4:1)；approaching=info && (secs<=lead || toNext<=80)；nextIndex 变化时重置 manual；active=approaching && autoZoom && manual!==step。
  - 缩放（AJ:131-140）：d=max(geoMetres(car, junction 经纬度),6)；h=地图容器 clientHeight；lat=车纬度；z=log2((78271.517·cos(lat))/(d/(h·0.6)))；target=min(max(z, baseZoom+0.4), baseZoom+1.3, 16.5)（即先与 base+0.4 取大、再与 min(base+1.3,16.5) 取小）。
  - banner（AJ:142-146）：near=approaching && secs>6；now=approaching && secs<=6；进度条 width=round(clamp(1-secs/lead,0,1)·100)% 。
  - 震动（AJ:147）：info && vibrate && secs<=7 && speed>3 && 该 step 未震过 → navigator.vibrate([80,60,80])。
  - 车道条（AJ:80-90,148）：显示条件 cfg.lanes && !offRoute && (approaching || toNext<1500)；隐藏条件 !show || !lanes || lanes.length<2 || lanes.every(active!=null && direction===0)；仅在内容变化时重建 DOM。
  - then 指示（AJ:150-151）：after 存在且 nav.next.distance<500。
- **样例**：toNext=300、speed=20 → secs=15；lead=15（非 busy）→ approaching；若 lanes>=3（busy）→ lead=21 → approaching 更早。toNext=60、speed=1 → secs=60/4=15 → 仍 approaching（低速地板 4 m/s）。缩放：d=200m、h=800px、lat=39° → z≈17.16 → 若 baseZoom=15 则 clamp 到 16.5。
- **平台差异**：无（浏览器 API 震动在新版浏览器可用；无震动设备时 navigator.vibrate 可能不存在，用可选链）。
- **验收测试映射**：P1 无（AJ 域，WP8 web 测试负责；服务端 laneHint/thenHint 产出由 WP3 覆盖，REQ-NAV-020/023）。P3：TBD-NAV-041a（junctionInfo 判定表）、041b（approaching/secs/lead/busy）、041c（缩放公式 clamp）、041d（车道条显示/隐藏与然后指示）、041e（banner/进度条/震动阈值）。
- **依据**：SB:921-951；AJ:52-151；settings.junction 默认 SB:127。

### REQ-NAV-042 行程/交付进度条（SB）

- **行为**：为仪表盘提供 0..1 的行程进度与任务交付进度。
- **输入/输出**：
  - tripProgress(prog) → 0..1 或 null；按最终目的地 id 记忆总里程（重规划不重置进度条）。
  - jobProgress(prog) → {value:0..1, leftM, plannedM} 或 null；任务计划里程（job.plannedKm）在整段任务内保持。
- **边界与错误**：无 route/无进度 → trip 相关调用方保证 route 存在（callee 仍 null 安全）；无 job 或无 plannedKm → jobProgress=null；left 来源缺失 → null。
- **公式/常量**（SB:2370-2404）：
  - trip：id=destination.id+'|'+destination.name；首次或换终点 → tripStart={finalId:id,total:prog.remaining}；tripStart.total=max(total, prog.remaining)；value = total>0 ? clamp(1 - remaining/total, 0, 1) : 1。
  - job：planned=job.plannedKm·1000（任务/引擎里程口径，显示层；job km 与物理米关系在 P5 实测固化）；left = （route && prog && destination.kind==='job'）? prog.remaining·MAP_SCALE : （navigation.distance>0 时用 game GPS 距离）；value=clamp(1-left/planned,0,1)；leftM/plannedM 返回（显示游戏米口径；ADR-017）。
- **样例**：首次 remaining=1000 → total=1000、value=0；后续 remaining=250 → value=0.75；重规划后 remaining=1200 → total=1200、value 仍按新总长显示；任务 plannedKm=100（plannedM=100000，显示游戏米口径）、left=25000（显示游戏米口径）→ value=0.75；口径见 ADR-017（显示层；job km 与物理米关系由 P5 实测固化）。
- **平台差异**：无。
- **验收测试映射**：P1 无（SB 域，WP7）。P3：TBD-NAV-042a（trip 记忆/换终点/夹取）、042b（job 计划/fallback GPS/缺失）。
- **依据**：SB:2370-2404。

### REQ-NAV-043 detectRouteEvents 生命周期与事件

- **行为**：域级路线事件控制器：设置/替换/清除活动路线，维护当前路线进度索引，向订阅者发布 update/progress/segmentComplete 事件，并管理遥测监听器的注册与取消。
- **输入**：opts{telemetryEventEmitter, getGraphAndMapData({map}), routing, domainEventSink}。
- **输出**：{setActiveRoute(route|undefined), readActiveRoute(), readRouteIndex(), routeEventEmitter, unpauseRouteEvents()}。
- **边界与错误**：
  - setActiveRoute：先 paused=false、保存 route、emit('update', stripLookup(route))（去掉 lookup 字段），再 setRouteIndex(route ? {segmentIndex:0,stepIndex:0,nodeIndex:0} : undefined) 并 emit('progress', routeIndex)。
  - 替换路线时旧监听器被取消（signal.cancelled=true；telemetryEventEmitter.off('telemetry', 旧 handler)），新路线注册新 handler。
  - route 的 segments[0].key 末段必须为 usa/europe，否则 throw Error('unexpected map value for activeRoute: '+map)。
  - route 为 undefined 时取消监听器、progress=undefined。
  - segmentComplete(index)：设置 paused=true，emit('segmentComplete', index)；unpauseRouteEvents 恢复。
- **公式/常量**：见 NAV-ACTOR/detect-route-events.ts:67-156（setActiveRoute :105-137；paused 状态 :139；read/unpause :89-104）。
- **样例**：setActiveRoute(route) → update 1 次（payload 无 lookup）、progress={0,0,0}、telemetry 监听数=1；再 set 另一路线 → 监听数仍 1（旧被取消）；setActiveRoute(undefined) → update=undefined、progress=undefined、监听数=0；key 为 …-bogus → 抛错。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-detect-route-events.test.ts</code>：detectRouteEvents > manages active routes and emits events / replaces previous listeners when a new route is set / throws for routes with unknown map segment keys；detect-route-events additional paths > pauses route events once the factory reports segment completion。P3：TBD-NAV-043a..043e。
- **依据**：NAV-ACTOR/detect-route-events.ts:67-156。

### REQ-NAV-044 在途检测（isTruckOnRoute：lookahead/veer）

- **行为**：根据卡车当前位置与路线期望 item 队列，判断卡车是否仍在路线上；支持跳过重复节点 dummy、前视 1~2 个 item，否则判定偏航（veer）。
- **输入**：truck、context{nodes, tsMapData, roadAndPrefabRTree, expectedItems（原地修改）}。
- **输出**：boolean（true=在途/可接受；false=偏航）。
- **边界与错误/规则**（NAV-ACTOR/detect-route-events.ts:175-230）：
  - location=calculateLocation(...)；location 为空（未知位置）→ 返回 true（宽容放行）。
  - expectedItems[0] 是 dummy symbol（重复节点/渡轮产生）→ shift 后返回 true。
  - location===expectedItems[0] → true（不消耗）。
  - location===expectedItems[1] → shift 一次，true（前进 1）。
  - location===expectedItems[2] → shift 两次，true（前进 2，用于短路段/预制件）。
  - 否则 console.log('VEER: location is within wrong item.', expected/got 文本, 位置) 后返回 false。
  - toString：symbol → 'dummy item'；Prefab → token；Road → 'road '+uid 十六进制后 4 位。
  - expectedItems 构造（createUpdateListener :245-287）：遍历 lookup.nodeUidsFlat.slice(1)，prev==cur → push dummy；common=getCommonItem(prev,cur)：Company → 换成对应 prefab（assertExists）；Ferry → push dummy 并 continue；其余 push common；prev=cur。
- **样例**：路线 lookup 节点 [A,B,C] 且 items [roadAB,roadBC]：卡车在 roadAB → true 不前进；在 roadBC → shift 一次 true；路线含重复节点（A,A）→ expectedItems[0]=dummy，卡车在任意可识别 item → shift 后 true。卡车在无关道路 → false。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-detect-route-events.test.ts</code>：createUpdateListener > treats unknown truck locations as on-route / advances expected items when the truck is on the next item / advances two expected items when the truck skips ahead / shifts dummy expected items for repeated nodes / rings the veer branch with prefab expected items；createUpdateListener construction variants > tracks company items as their prefabs / tracks ferry items as dummy expected items。P3：TBD-NAV-044a..044g。
- **依据**：NAV-ACTOR/detect-route-events.ts:158-230,232-302。

### REQ-NAV-045 数组下标→路线索引映射（arrayIndexToRouteIndex）

- **行为**：把“路线节点数组下标”映射为 RouteIndex{segmentIndex,stepIndex,nodeIndex}，处理到达/出发步与退化路线。
- **输入/输出**：arrayIndex>=0、route、curSegmentIndex → RouteIndex。
- **边界与错误**：
  - arrayIndex<0 或 curSegmentIndex 不在 [0, segments.length) → Preconditions 抛错。
  - 遍历完所有 steps 仍有剩余 nodeIndex → console.error(route JSON) + throw Error('arrayIndex X is invalid for route. leftover: N')。
- **公式/流程**（NAV-ACTOR/detect-route-events.ts:547-613）：nodeIndex=arrayIndex；双层循环 segment/step：若 nodeIndex - step.nodesTraveled < 0 → 返回当前 {segmentIndex, stepIndex, nodeIndex}；否则 nodeIndex-=step.nodesTraveled；若 isDegenerateRoute（segments.length===1 && steps.length===1 && steps[0].nodesTraveled===0 && maneuver.direction===ARRIVE）→ 返回当前；若 nodeIndex===0 && step.nodesTraveled===0 && curSegmentIndex===segmentIndex → 返回 {segmentIndex, stepIndex: stepIndex===0 && segment.steps.length>1 ? 1 : stepIndex, nodeIndex}（跳过 depart）。
- **样例**：steps nodesTraveled [2,2]：index 0→{0,0,0}；index 2→{0,1,0}；退化路线（单步 ARRIVE、nodesTraveled=0）→ 任意 index 返回当前步；depart 步（steps[0] nodesTraveled=0、steps[1] nodesTraveled=2、index 0）→ {0,1,0}；steps[1] 的 nodesTraveled=0 且 index 2 → 返回 stepIndex 1（不跳过）；index 5 超出 → 抛错。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-detect-route-events.test.ts</code>：arrayIndexToRouteIndex > maps indices onto steps / handles degenerate arrival routes / skips departure steps… / returns the current step for non-first arrival/departure steps / throws when the index is out of range / rejects negative indices and invalid segment indices。P3：TBD-NAV-045a..045f。
- **依据**：NAV-ACTOR/detect-route-events.ts:547-613。

### REQ-NAV-046 位置判定（calculateLocation）

- **行为**：用道路/预制件 r-tree 与高度过滤，判定卡车当前所在的道路或预制件。
- **输入**：truck（position X/Y/Z、orientation）、nodes、roadLooks、roadAndPrefabRTree、map。
- **输出**：Road | Prefab | undefined。
- **边界与错误**：
  - r-tree 1 米（游戏坐标）包围盒无命中 → console.log('unknown location') → undefined。
  - z 过滤：item 节点的最小 z-2 <= truck.z <= 最大 z+4（getMinMaxZ：Road 取起终节点 z，Prefab 取 nodeUids 各节点 z），否则剔除。
  - 道路条目 roadLook 必须存在（assertExists），且 entry.lines.length 必须为 1（assert）；若该 roadLook 的 lanesLeft 与 lanesRight 均非空，则道路评分取 abs(scoreLine)，否则取 scoreLine（双向道路用绝对值避免方向惩罚）。
  - 全部命中被 z 过滤 → console.log('no valid locations found') → undefined。
- **公式/常量**（NAV-ACTOR/detect-route-events.ts:465-537）：
  - hits=rtree.search({minX:X-1,minY:Z-1,maxX:X+1,maxY:Z+1})。
  - 每条命中 topScore=max(该条目各 line 的评分)；道路且 roadLook.lanesLeft.length && lanesRight.length → abs(scoreLine)，否则 scoreLine。
  - probable=valid 按 topScore 降序第 0 项；返回其 item。
- **样例**：卡车 (0,50) 在 A(0,0)-B(0,100) 道路上、z=0 → 返回该 Road；卡车 (9000,9000) 远离所有元素 → undefined；道路端点 z=100 而卡车 z=0 → z 过滤后无有效 → undefined；预制件 (2000,2000)-(2000,2100)、卡车 (2000,2050) → 返回该 Prefab。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-detect-route-events.test.ts</code>：calculateLocation > returns undefined when nothing is nearby / filters out items with an incompatible altitude / returns roads for lanes and plain lines / returns prefabs when the truck is on one；calculateLocation lane variants > scores roads with lanes on both sides / scores roads with lanes on one side only。P3：TBD-NAV-046a..046f。
- **依据**：NAV-ACTOR/detect-route-events.ts:465-537。

### REQ-NAV-047 地图/路网索引装载（readGraphAndMapData）

- **行为**：从 parser 生成的文件源装载地图子集、路网图、环岛数据，构建 5 个空间索引与公司/节点关联表，供路线/搜索/进度使用。
- **输入**：FileSource（可读具名 JSON：<code>{map}-{key}.json</code>）与地图；输出 GraphAndMapData（§2.5）。
- **边界与错误**：
  - 必需文件缺失 → 由 readMapData 报错并 process.exit(1)（进程级；本域测试须提供齐全文件）。
  - {map}-roundabouts.json 缺失或解析失败 → console.warn('could not find {map} roundabout data') 并使用空环岛数据（descs=[]、descsIndex=new Map()、prefabTokens=new Set()）。
  - 道路/预制件引用的节点、roadLook、prefabDescription 缺失 → assertExists 抛错。
  - prefabDescription 的 navCurves/mapPoints/nodes 全为空 → 该预制件不进入 roadAndPrefabRTree（points.length===0 → 跳过）。
- **公式/常量**（NAV-INFRA/lookups/graph-and-map.ts:42-503）：
  - 装载 keys：nodes、roads、roadLooks、prefabs、prefabDescriptions、companies、companyDefs、ferries、cities、countries、signDescriptions、signs、pois（graphMapDataKeys，NAV/domain/lookup-data.ts:71 起）；includeHiddenRoadsAndPrefabs=false。
  - graphCompaniesByNodeUid：companies 中 nodeUid 在 graph 的条目。
  - 道路 r-tree 条目宽/高：offset = road.maybeDivided && roadLook.laneOffset ? laneOffset : (roadLook.offset??0)；halfOffset = offset/2 + ((lanesLeft.length+lanesRight.length)/4)·4.5 + 2.25；中心线点=toSplinePoints(起节点 position/rotation, 终节点 position/rotation)；左右偏移线用 turf.lineOffset（units degrees，-/+halfOffset）仅用于 bbox；bbox=grow(getExtent(两线点),10)；lines=[中心线.map(toLngLat)]（**经纬度**）。
  - 预制件 r-tree 条目：points=navCurves 起终点+mapPoints+nodes 经 toMapPosition；bbox=getExtent(points)；lines=navNode.connections 引用的 navCurves 样条 + 未被引用 navCurves 样条；若都没有则用 toRoadStringsAndPolygons(prefabDesc).roadStrings 折线。
  - graphNodeRTree=所有 graph 节点 {x,y,z,node}；roadRTree=每条道路两端各一条（x,y,nodeUid=end.uid,road,startPos,endPos）。
  - signRTree=REQ-NAV-048 解析结果；poiRTree=REQ-NAV-049。
- **样例**（WP3 合成数据）：2 条道路 → roadRTree 4 条；3 个预制件（1 个空描述被跳过）→ roadAndPrefabRTree 4 条（2 道路+2 预制件）；graph 7 节点 → graphNodeRTree 7；companies 2 条、其中 1 条 nodeUid 在 graph → graphCompaniesByNodeUid.size=1；pois 4 条 → poiRTree 1 条；europe 地图 → 相同计数且 sign 解析只保留 roadNumber 类型。
- **平台差异**：地图 usa/europe 由参数决定；文件源可为目录或 zip（FileSource 抽象）。
- **验收测试映射**：P1-WP3 <code>infra/lookups/tests/wp3-graph-and-map.test.ts</code>：builds all lookups from parser JSON files / excludes non-road and special road-number pois / parses exit, name, and road-number signs / falls back to empty roundabout data when the file is missing / skips sign token sets for europe / reads roundabout data when present。P3：TBD-NAV-047a..047f。
- **依据**：NAV-INFRA/lookups/graph-and-map.ts:42-503；libs/io/mapped-data.ts（readMapData）；libs/io/graph-data.ts；libs/io/roundabouts-data.ts；libs/map/prefabs.ts:33-95。

### REQ-NAV-048 标志牌解析（signRTree 的三类过滤）

- **行为**：从 signs/signDescriptions 中识别出口牌、路名牌、道路编号牌，文本规范化后进入 signRTree，供 maneuver banner 使用。
- **输入**：tsMapData.signs、tsMapData.signDescriptions、map。
- **输出**：signRTree 条目 {x,y,sign,type:'exit'|'name'|'roadNumber'}；日志：exit/name/roadNumber 计数。
- **边界与错误/规则**（NAV-INFRA/lookups/graph-and-map.ts:267-467）：
  - 不带三类 token 的 sign 直接跳过。
  - 文本规范化：/<br>/gi 替换为空格 → 去掉 /<[^>]*>/g → /s+/g 压缩为单空格并 trim。
  - exit token 集合（仅 map==='usa'）：modelDesc 以 '/model/sign/navigation' 开头且（name 含 'exit' 且不含 'exit mph'，或 name 含 'side board green'）。
  - name token 集合（仅 map==='usa'）：modelDesc 以 '/model/sign/navigation' 开头且 name 不含 'ovh board'/'ovh brd'/'warn side'/'serv side'/'dynamic speed limit'。
  - roadNumber token 集合：固定 {'rot_bd_44'}（与地图无关）。
  - exit 校验：textItems 任一项匹配 /\d+\s+(MILE|FT)/ → 剔除；若 descriptor.name 含 'side board green'：textItems<=3、过滤掉以 '/' 开头的项后必须恰好 1 项且匹配 /^(EXIT\s+)?\d+\s*[A-Z]?$/i，否则剔除；再过滤 textItems：去掉 ^(\/|traffic_rule)、含 'MPH'、含 'Ave'、不含数字、/[A-Z]-[A-Z]/ 的项；剩余非空 → type 'exit'。
  - name 校验：至少一个 textItem 匹配 /\b(Street|Road|Drive|Avenue|Way|Blvd|St|Rd|Dr|Ave|wy)\b/i；过滤 textItems：去掉 ^(\/|traffic_rule)、以 'CAUTION' 开头、以 'ACCESS ROAD' 结尾、等于 'NOT A THROUGH STREET'、不以道路类型词结尾、或空白分词后 <=1 个词的项；剩余恰好 1 项 → type 'name'。
  - roadNumber：textItems.length===2、[0].startsWith('/def/sign/atlas/')、[1] 匹配 /^(NORTH|SOUTH|EAST|WEST)$/i → 取 road=textItems[0]，road.split('/').at(-1).slice(0,-4).split('_') 前两项作 letters/numbers；若 numbers 不以数字开头且该 road 未上报过 → console.log('unexpected road number for', letters, numbers)；输出 textItems=['{LETTERS}-{NUMBERS} {DIRECTION}'] → type 'roadNumber'。
- **样例**（WP3 合成数据）：
  - exit：textItems ['12 MILE'] → 剔除；['/def/sign','traffic_rule_x','30 MPH'] → 过滤后为空 → 不进入；['/def/sign','EXIT 42'] → type exit（保留 'EXIT 42'）；side board green ['EXIT 5'] → exit；['NOT A NUMBER'] → 不进入；4 项 → 不进入。
  - name：['Main Street'] → name；['/def/foo','CAUTION X','FOO ACCESS ROAD'] → 过滤后空 → 不进入；['NOT A THROUGH STREET','MISCELLANEOUS','Street'] → 空 → 不进入；['Oak Ave','Pine Rd'] → 保留两条 → 长度!=1 → 不进入。
  - roadNumber：token rot_bd_44 + ['/def/sign/atlas/rot_bd_aa.png','NORTH'] → 输出 'ROT-BD NORTH'（letters/numbers 由文件名前两段得到；观察到的实现行为，见 §7 未决问题 8）。
- **平台差异**：exit/name token 仅 USA（map==='usa'）；roadNumber 与地图无关。
- **验收测试映射**：P1-WP3 <code>infra/lookups/tests/wp3-graph-and-map.test.ts</code>：parses exit, name, and road-number signs / excludes non-road and special road-number pois / skips sign token sets for europe。P3：TBD-NAV-048a..048k。
- **依据**：NAV-INFRA/lookups/graph-and-map.ts:267-467。

### REQ-NAV-049 POI 索引（poiRTree 过滤）

- **行为**：把地图 POI 中“道路类且非特殊图标”的点放入 poiRTree（供建议/搜索的附近设施判定）。
- **输入/输出**：tsMapData.pois → PointRBush 条目 {x,y,lngLat:[lng,lat],poi:{type:'road'}}。
- **边界与错误/规则**（NAV-INFRA/lookups/graph-and-map.ts:469-490）：
  - 仅 poi.type==='road'；icon 属于 {'agri_check','toll_ico'} 的排除；ETS2 特殊 POI 暂不处理（TODO）。
  - lngLat = toLngLat([p.x,p.y])。
- **样例**：pois [road/agri_check、road/toll_ico、road/foo_ico、facility/gas_ico、viewpoint] → poiRTree 只有 foo_ico 一条。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>infra/lookups/tests/wp3-graph-and-map.test.ts</code>：excludes non-road and special road-number pois from the poi tree（与 builds all lookups 中的计数断言）。P3：TBD-NAV-049a/b。
- **依据**：NAV-INFRA/lookups/graph-and-map.ts:469-490。

### REQ-NAV-050 游戏状态快照 toGameState

- **行为**：把插件遥测压缩为 GameState（供事件/仪表盘）。
- **输入**：TruckSimTelemetry。
- **输出**：GameState{paused,t,position{x,y,z},heading,speed,linearAccel,angularVelocity,angularAccel,game,speedLimit{mph,kph},scale}。
- **边界与错误**：telemetry 字段缺失按 schema 保证存在；时间取整 floor(ms/1000)。
- **公式/常量**（NAV-ACTOR/game-state.ts:16-44）：t=floor(game.timestamp.value/1000)；position={x:X,y:Z,z:Y}；linearAccel/angularVelocity/angularAccel 均做 (X,Y,Z)→(x,y=Z,z=Y) 重排；speed=truck.speed.value；speedLimit={mph,kph}；scale=game.scale。
- **样例**：X=1,Y=2,Z=3、timestamp=123456ms、linearAcceleration(7,8,9) → t=123、position={x:1,y:3,z:2}、linearAccel={x:7,y:9,z:8}。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-small-units.test.ts</code>：game-state > converts telemetry into game state。P3：TBD-NAV-050a。
- **依据**：NAV-ACTOR/game-state.ts:16-44。

### REQ-NAV-051 主题模式 toThemeMode

- **行为**：按游戏时间、位置时区与太阳时刻判断白天/黑夜模式（light/dark）。
- **输入**：telemetry、countries Map<token,Country>、graphNodeRTree。
- **输出**：'light' | 'dark'。
- **边界与错误**：
  - graphNodeRTree.findClosest 找不到满足 predicate 的节点 → assertExists 抛错。
  - 最近节点的 forwardCountryId 找不到国家 → assertExists 抛错。
  - suncalc.getTimes 的 dawn>=sunset → assert 抛错（消息含两时间戳）。
- **公式/常量**（NAV-ACTOR/game-state.ts:46-119）：
  - toLngLat = game.name==='ats' ? ATS : ETS2 投影。
  - hour=floor((totalMinutes%1440)/60)；minute=floor((totalMinutes%1440)%60)；totalMinutes=game.time.value。
  - 最近 graph 节点：graphNodeRTree.findClosest(x,z,{radius:1000,predicate node.forwardCountryId!==0 && forwardCountryId===backwardCountryId})。
  - 时区偏移 = country.secondaryTimeZones.find(extent 包含 [x,z])?.timeZone ?? country.timeZone；hourOffset=floor(offset/60)。
  - now=new Date('June 21, 2025 H:M GMT'+sign+hourOffset)（172 天=夏至的注释）。
  - {sunset,dawn}=SunCalc.getTimes(now,lat,lng)；now<dawn → dark；now<sunset → light；否则 dark。
- **样例**：USA [-96,39]、country timeZone=-300、12:00 → light；02:00 → dark；22:00 → dark；Europe [10,50] 12:00 → light；secondaryTimeZones 覆盖卡车位置时用其 timeZone 计算。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-small-units.test.ts</code>：toThemeMode > returns light at local noon in the usa / returns dark before dawn in the usa / returns dark after sunset in the usa / returns light at local noon in europe / uses a secondary time zone when the truck is inside one。P3：TBD-NAV-051a..051e。
- **依据**：NAV-ACTOR/game-state.ts:46-119；suncalc 依赖。

### REQ-NAV-052 BranchType 线上编码与环岛集合

- **行为**：maneuver 方向编码是对外契约（WS steps.direction 与 lanes.branches 均为该数字字符串）。
- **输入/输出**：枚举值见 §1.1；isRoundaboutBranchType(branch) → boolean。
- **边界与错误**：环岛集合只含 21..28，不含 ROUND_EXIT(29) 与 ARRIVE/DEPART/FERRY/MERGE；非法数字传入 isRoundaboutBranchType 返回 false（不抛错）。
- **公式/常量**：NAV/constants.ts:15-70。
- **样例**：THROUGH=0、RIGHT=12、ROUND_BR=21、ROUND_B=28、ROUND_EXIT=29、MERGE=-1、DEPART=-2、ARRIVE=-3、FERRY=-4；isRoundaboutBranchType(21)=true、(29)=false、(12)=false。
- **平台差异**：无（线上字符串化后必须保持相同数字）。
- **验收测试映射**：P1-WP3 <code>wp3-small-units.test.ts</code>：constants > identifies roundabout branch types。P3：TBD-NAV-052a。
- **依据**：NAV/constants.ts:1-70；SB:931-951；AJ:54-55,95。

### REQ-NAV-053 配对码/绑定超时常量

- **行为**：导航配对与绑定时效常量（被 pairing/verify-reconnect/with-stale-detection 使用）。
- **输入/输出**：常量值：pairingCodeTtlMs=600000（10 分钟）、staleBindingTimeoutMs=10000（10 秒）。
- **边界与错误**：常量变化会改变配对/掉线语义，属对外契约（手机端）。
- **样例**：配对码创建后 600 秒过期；10 秒无 positionUpdate → staleBinding 事件。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-small-units.test.ts</code>：constants（间接无法断言数值则 P3 直接断言）。P3：TBD-NAV-053a。
- **依据**：NAV/constants.ts:78-81；NAV-INFRA/actors/with-stale-detection.ts（使用方）。

### REQ-NAV-054 WS/HTTP 导航对外契约

- **行为**：把导航状态/路线/到达/语音以固定 WS 消息与 HTTP 接口暴露给仪表盘。
- **输入/输出**（SB:2287-2404,2613-2683）：
  - WS state（10Hz）：{type:'state', connected, game, paused, ch, truck, job, lngLat, fuelPct, damage, clockTz:{shift,abbr}|null, plan:TripPlan|null, here, nav:{remaining（显示游戏米=物理米×MAP_SCALE）, eta（显示游戏秒=真实秒×MAP_SCALE）, next, after, nextIndex, toNext（物理米=map metre）, offRoute, progressIndex, progress}|null, jobProgress, events, timing:DeliveryTiming|null, restPlan:{type,name,etaMin,detail,lngLat}|null}（ADR-017：MAP_SCALE 仅显示，存储/算法为物理米/真实秒）。
  - WS pos（每插件帧、内容变化时）：{type:'pos', p:[lng,lat], h:heading（当前为 grid heading，见 REQ-NAV-055）, v:speed}。
  - WS route：routeForClient() 或 null（清路）；WS arrived：{type:'arrived', name, stop?}；WS say：{type:'say', text, urgent, rate, volume}；WS notice：{type:'notice', text}。
  - HTTP：
    - GET /api/route → routeForClient()|null。
    - POST /api/route：body {lngLat, mode:'add'|'replace'（默认 add）, kind?, name?}；nodeForLngLat 找不到路（findClosest radius 3000 + 仅 usableNodes）→ 400 {error:'No road near that point'}；replan 失败 → 409 {error}；成功 → 200 routeForClient()。
    - DELETE /api/route[?all]：清空用户自选点与自选终点；若本无自选点/终点，或请求带 ?all → jobRouteOff=true（任务路线也关闭）；否则任务路线继续保留。返回 200 routeForClient() 或 409 {error}。
    - DELETE /api/route/stop/:id（id 'job' 时 jobRouteOff=true）；POST /api/route/job（无任务 → 404 {error:'No active job'}）；PUT /api/job/earliest（见 REQ-NAV-035）；GET /api/search?q=（本地搜索）；GET/PUT /api/settings；GET /api/mapdlc；GET /api/voices；POST /api/voice/test（固定示例句）；GET /api/suggest / POST /api/suggestion/accept|dismiss（REQ-SUG）。
- **样例**：POST /api/route {lngLat:[-96,39]} 且附近无可用道路 → 400；成功 → route 对象含 destination/stops/line/steps/distance/duration；GET /api/route 时无路线 → null。
- **平台差异**：无（浏览器端差异属 REQ-WEB）。
- **验收测试映射**：P1 部分（WP7 server 测试进行中；WP3 只覆盖 domain 数据形状）。P3：TBD-NAV-054a..054f（状态快照字段、pos 去重、HTTP 状态码/错误文本、routeForClient 形状）。
- **依据**：SB:1185-1211,2287-2404,2613-2683。

### REQ-NAV-055 航向→方位角（REQ-BUG-2 的导航侧契约）

- **行为**：游戏 heading 基于 Lambert 等角圆锥格网北；仪表盘 MapLibre 使用真北。导航侧必须提供“真方位角 = 格网方位角 + 子午线收敛角 γ”，使 pos/state 的 bearing 与地图一致。
- **输入/输出**：游戏坐标 (x,z)→经纬度；格网 heading（0..1 或度）→ 真 bearing（度，0 北顺时针）。
- **边界与错误**：γ 在中央经线 -96° 处为 0；越东 γ 为正、越西为负；数值法（对 pos 与 pos+100 格网北两次 toLngLat 求方位差）与公式法应一致（相关系数≈1.000044，见证据）。
- **公式/常量**（PJ:9 起 LCC 参数；03-known-defects.md REQ-BUG-2）：
  - γ = n·(lng + 96)°，n ≈ 0.6304776973154274。
  - true_bearing = grid_bearing + γ。
- **样例**：lng=-118.24（洛杉矶）→ γ=0.6304777·(-22.24)≈-14.02°；lng=-112.07（凤凰城）→ γ≈-10.13°；lng=-96 → γ=0。直行样本（357 条）trueBearing-gridHeading = -14.9939°±0.6848°，修正后残差 0.0089°±0.3250°；P5 验收：直线样本 |residual|<1.5°。
- **平台差异**：ETS2 需按其对等参数实现（P2 需求确认）。
- **验收测试映射**：P1 无（缺陷域；证据 fixture docs/refactor/evidence/bug2-bearing-samples.json + src/scripts/extract-bug2-evidence.mts）。P3/P5：TBD-NAV-055a（公式与数值法一致）、055b（真实样本残差<1.5°）、055c（ETS2 参数）。REQ-BUG-2 为权威条目。
- **依据**：docs/refactor/03-known-defects.md；PJ:1-40；SB:2352-2368（pos 字段现状）。

## 5. 算法规格汇总（与 REQ 的对应）

| 算法 | 关键公式 | 出处 | REQ |
|---|---|---|---|
| 路线代价 | fastest=duration, shortest=distance, smallRoads=oneLane?distance:distance×10；h=0/dist | RT:175-187 | NAV-002 |
| 停靠点排序 | cost=Σhaversine；≤7 全排列，>7 NN+2-opt | SB:736-801,1213-1219 | NAV-031 |
| scoreLine | exp(-d/20)·cos(Δθ) | NAV-ACTOR/score-line.ts:25,79,86-92 | NAV-012 |
| 起点判定 | Road/Prefab/公司/服务区回退 + prefab 车道评分 | NAV-ACTOR/generate-routes.ts:385-518,729-855 | NAV-013..017 |
| 步骤合并 | common item 类型 + maneuver/laneHint 条件 | NAV-ACTOR/route-step-builder.ts:203-290 | NAV-019 |
| maneuver 角度 | deg=round(angle·57.29578)；分段映射表 | NAV-ACTOR/route-step-builder.ts:735-773 | NAV-020 |
| 进度投影 | 点到线段垂足；窗口 ±40/+800；>60m 全扫 | SB:1221-1312 | NAV-032 |
| ETA 校准 | etaCal=0.9·etaCal+0.1·(navTime/60/ours) | SB:1132-1150 | NAV-033 |
| 时区 | offset=country.timeZone 或 secondary extent；shift=offset+420 | SB:309-358 | NAV-034 |
| 交付 | spare=dueIn-eta；early=earliest-arrival（若>0） | SB:1316-1394 | NAV-035 |
| 休息 | required/spare/wait 三态阈值 | SB:1396-1479 | NAV-036 |
| 语音距离 | 见 REQ-NAV-037 分段函数 | SB:2059-2079 | NAV-037 |
| junction 缩放 | z=log2(78271.517·cos(lat)/(d/(h·0.6)))；clamp | AJ:131-140 | NAV-041 |
| 收敛角 | γ=n·(lng+96), n≈0.6304776973154274 | PJ:9；03-known-defects | NAV-055 |

## 6. 平台差异与默认值

| 项 | Windows | macOS | Linux | 默认 |
|---|---|---|---|---|
| 投影/坐标系 | 相同（ATS/ETS2 数据决定） | 相同 | 相同 | — |
| 语音输出 'pc' | 由 platform.ts 决定（REQ-PLAT） | 同左 | 同左 | 'pc' |
| 语音 'device' | 浏览器语音（REQ-WEB） | 相同 | 相同 | — |
| junction 震动 | 浏览器 vibrate 可用性不同 | 相同 | 相同 | 可选链降级 |
| 游戏时钟/时区 | 相同（数据驱动） | 相同 | 相同 | BASE_TZ_MIN=-420 |
| 语言 | 语音短语为英文（当前实现硬编码） | 相同 | 相同 | 英文 |

## 7. 未决问题（P2 评审需确认）

1. **REQ-NAV-002**：fastest 使用 h=0（Dijkstra），而 shortest/smallRoads 用直线距离启发式——是否刻意？影响性能不影响最短性结论，需在需求评审确认保留。
2. **REQ-NAV-007**：reroute 新路线与保留段的 lookup 连续性只靠 combineRoutes 断言；当新路线末节点与原第二段首节点不同（服务区/预制件场景）行为如何？需明确。
3. **REQ-NAV-019**：navCurves 为空的预制件被判定“可合并”，但几何生成会抛错（P1 记录）。P2 需决定期望语义：保持抛错、或合并时跳过几何/改用 roadStrings。
4. **REQ-NAV-020**：roundaboutExitNumber 用 laneInfo.size（描述节点数）计算，若 prefab.nodeUids 与 desc.nodes 数量不一致可能失真；需真实数据校验（P5 黄金对照）。
5. **REQ-NAV-022**：交通灯只输出第一个 semaphore（TODO）；停车标志模型硬编码 '107'（TODO）——需求文档需固化“当前行为”还是列为待修缺陷？建议列为 P2 技术债但不改变 P1/P3 行为基线。
6. **REQ-NAV-036**：fmtMin 在 mm 四舍五入到 60 时可能输出 '1 h 60 min'，最小整数进位边界需定稿。
7. **REQ-NAV-037/038**：语音短语为用户可听文本，P3 测试需精确匹配字符串；P2 需产品确认措辞稳定性（是否允许后续调整措辞而视为同需求）。
8. **REQ-NAV-048**：roadNumber 的 letters/numbers 提取用 slice(0,-4).split('_') 的前两项，对 rot_bd_44 实际产出 'ROT-BD'（丢数字），疑似缺陷；P2 评审决定是固化为现状还是纳入 REQ-BUG。
9. **REQ-NAV-043/044**：detect-route-events 的 toString symbol 分支静态不可达（P1 已按行豁免）。P3 Go 实现可省略该分支，但需在需求中明确“不要求实现死代码”。
10. **REQ-NAV-054/031-042**：SB 侧行为当前 P1 无测试（WP7 app-server 并行补测中）；若 WP7 测试口径与本草案冲突，以 P2 评审为准并回填映射。
11. **REQ-NAV-041**：junction view 在 web/app.js（D2 决定 Web UI 保留为静态资产）；P4 Go 服务端只需保证 laneHint/thenHint/exit 数据契约，客户端逻辑是否纳入 Go 重写需用户最终确认（见 master plan §3.2 待确认项）。
12. **REQ-NAV-055**：ETS2 的 LCC 参数/收敛角公式需在 P2 确认（当前仅 ATS 有证据）。
13. **默认值变更策略**：settings 默认值（routeMode=fastest、windowHours=5、leadSec=15、earlyM=2000 等）是用户可改配置；需求需声明“默认值属契约、可被用户设置覆盖”。

## 8. 关联需求

| 关联 | 说明 |
|---|---|
| REQ-BUG-1 | 箭头抖动修复：Web marker 加 subpixelPositioning:true；本域 junction/pos 时序需保持 10Hz/每帧两条通道不变。 |
| REQ-BUG-2 | 航向歪：见 REQ-NAV-055；pos/state 的 bearing 修正属 P5 验收点（真实样本残差 <1.5°）。 |
| REQ-TEL | 遥测字段：truck.position/orientation/speed、navigation.time/distance、game.time、rest.stop、local.scale、truck.world.placement 等字段来源与单位。 |
| REQ-SUG | fuel/rest/service 建议与接受/忽略；restPlan 与本域共享 settings.rest 与 stops 数据。 |
| REQ-UIAPI | WS 传输、settings/favourites/job-windows 持久化、HTTP 框架；本域只定义导航相关消息负载。 |
| REQ-MAP | 地图数据/瓦片/GeoJSON 与 parser 输出；本域依赖其 JSON 文件契约与坐标投影。 |
| REQ-WEB | junction view 渲染/主题/语音播放；本域只定义数据与阈值。 |
| REQ-PLAT | PC 语音引擎（Piper/系统语音）。 |

## 9. 任务要求覆盖自检（对应 task-11 清单）

| task-11 要求覆盖的主题 | 对应 REQ |
|---|---|
| 路线生成/合并/路由键 | REQ-NAV-001（路由键）、REQ-NAV-004（从键生成）、REQ-NAV-006（从卡车生成）、REQ-NAV-009（节点序列）、REQ-NAV-010（合并/切片/一致性） |
| 路线评分与选择（fastest/shortest/smallRoads） | REQ-NAV-002（三模式代价/方向/DLC/启发式）、REQ-NAV-012（scoreLine）；settings.routeMode 见 REQ-NAV-031 |
| 节点/方向/变道几何 | REQ-NAV-011（坐标/方位）、REQ-NAV-013~017（道路/预制件/渡轮方向、相对位置、起点判定）、REQ-NAV-020（laneHint/角度映射）、REQ-NAV-023（车道细化） |
| 步骤与 maneuver 语义 | REQ-NAV-018（入口）、REQ-NAV-019（合并规则）、REQ-NAV-020（maneuver 判定）、REQ-NAV-021（环岛）、REQ-NAV-022（交通图标）、REQ-NAV-024（渡轮）、REQ-NAV-025（字段语义） |
| 语音短语生成 | REQ-NAV-037（短语表/公式）、REQ-NAV-038（时机与通道） |
| off-route/veer 检测 | REQ-NAV-040（服务端偏航+重规划）、REQ-NAV-044（域级在途检测/lookahead/veer） |
| 重规划 | REQ-NAV-007（reroute）、REQ-NAV-031（服务端 replan 调度）、REQ-NAV-040（自动触发） |
| 进度/剩余距离 | REQ-NAV-032（进度投影/剩余/ETA 秒/偏航距离）、REQ-NAV-042（进度条） |
| ETA 校准 | REQ-NAV-033（etaCal EWMA 与行程计划） |
| 时区/交付窗口 | REQ-NAV-034（时区）、REQ-NAV-035（交付窗口/ETA 来源/spare/early） |
| 休息计划 | REQ-NAV-036（required/spare/wait 三态与阈值） |
| junction/lane 视图触发阈值 | REQ-NAV-041（junctionInfo/approaching/lead/缩放/车道条/震动/banner） |

**统计**：55 条 REQ；每个 REQ 均含输入输出/边界错误/公式常量（含出处）/样例/平台差异/验收测试映射/依据；公式或常量均标注原文件:行；未决问题 13 项（§7）。

## 修订记录

| 日期 | 修订 | 内容 |
|---|---|---|
| 2026-12-03 | task-139（ADR-023） | RawRoute/Route/Step distance 单位修正为 game unit、duration=real second；RawRoute totals=route 边全量求和（非 N-1）；显示换算归 server（MAP_SCALE 标称）。修正 §0.3 term/单位、ActiveRoute、route/state 显示字段、route 样例、进度/ETA 样例与 031/032 行为描述。 |
| 2026-12-03 | task-90（ADR-017，P0-001/002） | 唯一单位链落地：§0.3 单位表按 game unit→LCC 每轴 map metre（19.6470/19.6884）→physical metre=map metre 改写，MAP_SCALE 仅显示、lngLat metre 近似、禁止“1 物理米=20 游戏米”定义；§1 常量 MAP_SCALE 语义；term/边界与 ActiveRoute/state.nav/route/client/进度/ETA/交付等条目补单位注记；公式中 MAP_SCALE 标注显示标称；jobProgress 标注 job 里程口径待 P5；样例改为物理米=map metre 表述。REQ 编号/P1 映射不变；新增 P3 TBD-NAV-046b/032c 单位链回归（与 TBD-MAP-046b 对应）。 |


| 2026-12-03 | task-134（ADR-023，P4-prep） | RawRoute/Neighbor/RouteStep/ActiveRoute/route 消息的 distance 单位改为 **game unit**（RawRoute 全量总计 route[1..n-1]；legacy 少末端边为 P1 缺陷），duration=real second；显示换算仅 server；G-03 golden 升 v1.1。REQ 编号/P1 映射不变。 |