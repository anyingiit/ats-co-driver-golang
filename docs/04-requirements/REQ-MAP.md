# REQ-MAP — 地图/瓦片/地图数据域需求（P2 草案）

| 项目 | 值 |
|---|---|
| 状态 | **草案（P2 提前调研；不改变 P1 优先级）**；2026-12-03 task-90 已按 ADR-017 唯一单位链修订 §1/REQ-MAP-017/046..050（P2 评审 P0-001/002） |
| 编写 | 2026-12-03，nav agent（受 task-16 委派） |
| 依据 | 原实现只读源码（server.ts map 段 / generator 输出命令 / libs/map 数据契约）+ P1 测试（WP2 libs/map、WP5 generator、WP7 server；后两者任务卡仍 in_progress，测试已落盘）+ 本机真实打图产物（只读，仅作 schema 证据，不进入测试） |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go 实现者 |
| 约束 | P3/P4 只能依据本目录+05-interfaces+测试；本文件描述**外部可观察行为与数据契约**；实现算法单列公式与样例 |
| 关联 | 04-requirements/README.md、REQ-NAV（导航域，消费本域地图/路线数据）、REQ-PARSER（parser 域）、REQ-GEN（generator 域，尚未出文档）、03-known-defects.md（REQ-BUG-2 bearing） |

**路径缩写**：

| 缩写 | 真实路径 |
|---|---|
| SB | src/packages/apps/codriver/server.ts |
| LAUNCH | src/packages/apps/codriver/launcher.ts |
| AJ | src/packages/apps/codriver/web/app.js |
| GEN/ | src/packages/clis/generator/ |
| PAR/ | src/packages/clis/parser/ |
| LM/ | src/packages/libs/map/ |
| LIO/ | src/packages/libs/io/ |
| WP2 | src/packages/libs/map/tests/*.test.ts |
| WP5 | src/packages/clis/generator/tests/*.test.ts |
| WP7 | src/packages/apps/codriver/tests/server/*.test.ts |

## 0. 范围与域边界

### 0.1 本域覆盖

1. **地图产物 schema**（generator 输出、server 消费）：<code>usa-map.geojson</code> 中 8 类 feature 的字段/几何/id 契约；<code>usa-graph.json</code> 的 graph/serviceAreas 契约与 Neighbor 语义；<code>sprites(@2x).{json,png}</code> 的坐标表契约。
2. **构建流水线契约**（launcher 驱动）：产物目录布局、四阶段（parse/graph/map/icons）、命名/重命名/复制规则、指纹与断点续跑、就绪判定、失败语义。
3. **server 启动加载**：parser JSON 输入清单与用途、默认地图数据字段映射（cities/companies/countries/timezone）、服务区 stops、启动失败行为。
4. **矢量瓦片**：GeoJSON→瓦片索引（mergeRoadPieces、geojson-vt 参数、zoom 分层）、vt-pbf 编码、tile cache/ETag、<code>/tiles/{z}/{x}/{y}.pbf</code> HTTP 契约、MapLibre style/sprite/静态资源 URL 契约。
5. **DLC 守卫**：已购 DLC 检测（game.log mounted 文件）、guard 集合计算、usableNodes、owned/all 模式切换、热更新、<code>/api/mapdlc</code>、mapdata WS 通知。
6. **距离/尺度**：唯一单位链 game unit → LCC 每轴 map metre（19.6470/19.6884 m/unit）→ physical metre=map metre；MAP_SCALE=20 仅作显示标称（游戏里程/ETA）；legacy MAP_M_PER_GAME_M、LANE_M/roadWidthMapM、LCC 投影与经纬度近似。详见 ADR-017 与 REQ-MAP-046..050。
7. **libs/map 数据契约**：ItemType/MapAreaColor/RoadType/RoadLook/FacilityIcon/DLC guard 表/LCC 投影/道路分类与速度等级等被本域与 REQ-NAV 共同依赖的类型与常量。
8. **地图相关 HTTP API（仅 map 字段）**：<code>/api/meta</code>、<code>/api/cities</code>、<code>/api/search</code>、<code>/api/mapdlc</code>、静态 maplibre/sprites/web 资源。
9. **清理与缺陷候选**：不可达/死代码/可确认缺陷转 REQ-CLEANUP-MAP-* / REQ-BUG-MAP-CAND-*（§6）。

### 0.2 域边界（避免与其它 REQ 域重复）

| 主题 | 归属 | 本域只定义 |
|---|---|---|
| .scs 读取、SII/二进制解析、parser JSON 生成语义与 CLI | REQ-PARSER | 消费的 parser JSON **文件名清单与字段契约**（引用 libs/map/types） |
| generator 内部算法（graph 生成细节、coalescing 之外命令、extra-labels/contours 等）与 CLI 细节 | REQ-GEN（待建） | **被产品消费的三个产物**的 schema 与命名契约（map/graph/spritesheet） |
| 路线/导航/ETA/语音/junction | REQ-NAV | 提供给 REQ-NAV 的地图数据/坐标系/尺度换算 |
| HTTP 通用框架、settings/favourites 持久化、WS 框架 | REQ-UIAPI | 地图相关 endpoints 的字段与语义 |
| MapLibre 渲染细节/主题/图层样式 | REQ-WEB | style 中依赖的**服务端契约**（URL、source-layer、属性名） |
| DLC 内容/地图资产本身 | 游戏/外部 | guard 编号与 DLC 名称映射表（ATS 0..69、ETS2 0..25） |

## 1. 术语、单位与坐标系

| 术语 | 定义 | 依据 |
|---|---|---|
| 游戏坐标 / game unit | ATS/ETS2 原始世界坐标 X/Z（SCS SDK placement），单位 **game unit**；地图 x=东（+X）、地图 y=北（游戏 Z；SCS Z 与北向符号相反）、z=高度。**game unit 不是米** | LM/types.ts:15-28；ADR-017 |
| 地图米（map metre） | game unit 经 LCC 投影到 WGS84 后的真实地球米。**每轴换算**：metres = units × mapFactor × lengthOfDegree；ATS 东向 0.000176689948→**19.6470 m/unit**、北向 0.00017706234→**19.6884 m/unit**（符号仅表示游戏 Z 轴与北向相反）。**不再以“1 game unit≈19.7553 m”作定义**；19.7553 是特定坐标对实测平均样例（REQ-MAP-046/050） | LM/projections.ts:7-46；ADR-017 |
| 物理米（physical metre） | **physical metre = map metre**（投影后即真实世界米；世界相对现实被压缩约 1:20 是设计比例，不改变单位定义）。禁止反向表述“1 game unit≈1/20 physical m” | ADR-017；SB:279-288 |
| 游戏世界里程 / game mile | 仅用于**显示**：物理米 × MAP_SCALE(=20) → 游戏世界里程/ETA 标称值；1 game mile（显示）= 物理米×MAP_SCALE / 1609.344；MAP_SCALE **不是**坐标投影系数，不得用于几何换算 | SB:69,980,1208-1209；ADR-017 |
| 经纬度米（lngLat metre） | WGS84 经纬度平面上的近似米（haversine/MapLibre 显示层），用于进度/线评分；与 map metre 的差异随纬度/投影变化，**属显示层近似**，不得当几何真值 | SB:1213-1219；AJ:113-116；ADR-017 |
| 经纬度 | WGS84 [lng, lat]（度）；GeoJSON/路线/WS 均用此 | LM/projections.ts |
| tile | MapLibre/XYZ slippy 瓦片：<code>/tiles/{z}/{x}/{y}.pbf</code>，512px tile，Web Mercator；layer 名 areas/roads/pois | SB:2496-2516；AJ:229-245 |
| dlcGuard | 地图元素归属的 DLC 组合编号：ATS 0..69、ETS2 0..25；guard 对应的 DLC 集合全部拥有才可用 | LM/constants.ts:100-233,300-360 |
| mounted DLC | game.log.txt 中 <code>[fs] device …/(dlc_xxx.scs) mounted</code> 行；是“真正拥有”的唯一事实来源 | SB:213-243 |
| 生存(reachable)节点 | graph 中至少一条 forward/backward 边的 dlcGuard 已启用的节点 | SB:258-266 |

## 2. 常量总表（出处 + 值）

### 2.1 产物与加载

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| MAP_DIR（launcher） | HOME/map | LAUNCH:42-43 | 地图产物根 |
| parserDir/genDir/spriteDir | HOME/map/{parser,gen,sprites} | LAUNCH:455-457 | 阶段产物目录 |
| stamp.json | {fingerprint, builder} | LAUNCH:441-452 | 就绪指纹（游戏版本+构建器版本） |
| progress.json | {fingerprint, phases[]} | LAUNCH:459-465 | 断点续跑（同一 fingerprint 才复用） |
| 阶段 | parse(0.55) / graph(0.2) / map(0.17) / icons(0.08) | LAUNCH:468-520 | 进度条权重（仅 UI） |
| gen 服务器读取路径 | HOME/map/gen/usa-map.geojson | SB:57 | 瓦片源 |
| gen 图文件 | HOME/map/parser/usa-graph.json（graph 阶段后复制） | LAUNCH:522-528；SB:56 | 路由图 |
| sprites 路径 | HOME/map/sprites | SB:58 | 图标 |
| Game log | GAME_DOCS/game.log.txt | SB:218 | DLC 检测源 |
| DATA_DIR | HOME/data | SB:59 | settings 等；由 server 启动时 mkdir |
| MAILibre dist | node_modules/maplibre-gl/dist 或 CODRIVER_MAPLIBRE_DIR | SB:61-63 | /maplibre/* 静态源 |
| MAP_SCALE | 20 | SB:69 | 物理米→游戏世界里程/ETA 的**标称显示倍率**（不是投影系数、不是单位换算定义） |
| BASE_TZ_MIN | -420 | SB:312 | 游戏时钟基准（REQ-NAV-034 权威） |

### 2.2 DLC 守卫

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| ATS guards | 70 个 guard（0..69） | LM/constants.ts:100-233 | 0=base map；1..57 州/州组合；58..69 空集合（新版 ATS 未知 guard，视为总是可用） |
| ATS SCS 映射 | 20 个文件（base_map.scs + 19 DLC） | LM/constants.ts:211-233 | dlc_xx.scs→guard |
| ATS 可选 DLC | 19（排除 SouthDakota 等不可选） | LM/constants.ts:27-48 | 由 parser/generator 使用 |
| ETS2 guards | 26 个（0..25） | LM/constants.ts:300-337 | 0=base |
| ETS2 SCS 映射 | 15 个文件 | LM/constants.ts:339-360 | |
| ETS2 可选 DLC | 12 | LM/constants.ts:279-298 | |
| ALL_GUARDS | Object.keys(AtsDlcGuards) 的集合 = {0..69} | SB:219 | owned 模式的补集/回退 |
| 检测默认 | 无 game.log 或无 mounted 行 → null → **显示全部** | SB:222-243,269-271 | 降级行为 |

### 2.3 瓦片

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| geojson-vt maxZoom | 15 | SB:469-475 | tile index 最大 zoom |
| geojson-vt indexMaxZoom | 4 | SB:469-475 | 索引切分起点 |
| geojson-vt buffer | 64 | SB:469-475 | 瓦片边界缓冲（坐标单位=像素） |
| tolerance（通用/区域/道路简单/道路远） | 3 / 3 / 2 / 3 | SB:469-512 | 简化容差 |
| tile cache 上限 | 4000 条（超出 clear） | SB:515-561 | 内存缓存 |
| ETag | "tiles-"+Date.now()（每次启动/重建） | SB:516,601 | 版本标识 |
| zoom→layer 阈值 | z<4 / 4≤z<5 / 5≤z<8 / 8≤z<10 / z≥10 | SB:525-548 | 见 REQ-MAP-034 |
| tile 体积 KPI | ≤ ~300 KB；z5 道路覆盖 98%、z6+ 100% | SB:508（注释，实测） | 性能观测 |
| 客户端 source | minzoom 0、maxzoom 15；地图 maxZoom 18（overzoom） | AJ:231,253-261 | |
| 客户端 M2PX | 2^z / 62500（px per map metre） | AJ:222-223 | |
| 客户端 ROUTE_M | 135 地图米（≈1.5 车道×4.5×19.8） | AJ:226 | 路线绘制宽度 |
| tile 宽高 | 512px（MapLibre 默认）；M2PX 常数按此推导 | AJ:112 注释 | |

### 2.4 尺度/投影

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| earthRadiusMeters | 6,370,997（Clarke 1866 Authalic Sphere） | LM/projections.ts:7 | LCC 球半径 |
| lengthOfDegree | R·π/180 = 6,370,997×π/180 ≈ 111,194.874 | LM/projections.ts:8 | 度→米；每轴 map metre 由此得出 |
| ATS LCC | lat1=33, lat2=45, lat0=39, lon0=-96, mapFactor=[-0.00017706234,0.000176689948] | LM/projections.ts:10-18 | |
| ETS2 LCC | lat1=37,lat2=65,lat0=50,lon0=15,mapOffset=[16660,4150],mapFactor=[-0.000171570875,0.0001729241463] | LM/projections.ts:48-56 | |
| ETS2 UK hack | 放大系数 0.75；分界 sector Calais (-31100,-5500)，sx<=-8&&sy<=-2 且非 (-8,-2) 视为 UK | LM/projections.ts:66-116 | |
| MAP_M_PER_GAME_M（legacy/样例） | 19.75531804889954（启动实测平均，**仅样例/兼容**） | SB:281-288 | **不是单位链定义**：该值为 [0,0]→[1000,0] 特定坐标对的 haversine 平均；单位链用每轴 19.6470/19.6884；仅 /api/meta 兼容与 roadWidth 显示沿用 |
| ATS 每轴尺度 | 东 19.6470 m/unit、北 19.6884 m/unit（0.000176689948/0.00017706234 × 111194.874） | ADR-017；LM/projections.ts:7-46 | 单位链唯一来源（REQ-MAP-046） |
| LANE_M | 4.5（“ATS lane width (game metres)”） | SB:289 | roadWidthMapM 用 |
| 道路宽度 fallback | freeway/divided→4 车道，local→2，其他→2 | SB:291-307 | 无 lane 数据时 |
| 客户端 road 宽度 | w 属性（地图米）× M2PX；z<10 有最小像素宽度 | AJ:216-224 | |
| haversine 米 | √(dLat²+dLng²)·6371000，dLat/dLat 用 π/180，dLng 乘 cos(meanLat) | SB:1213-1219；AJ:113-116 | 地图内距离度量 |
| 显示换算 | 游戏英里（显示）= 物理米×MAP_SCALE/1609.344；游戏分钟 ETA 同理（标称显示，ADR-017） | SB:980,1208；ADR-017 | |

### 2.5 地图 HTTP / 搜索

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| /api/search 最短查询长度 | 2（trim+lower 后） | SB:2447-2449 | <2 → [] |
| /api/search 公司上限 | >60 时 break；最终 slice(0,40) | SB:2468-2482 | |
| /api/cities rank 默认 | scaleRank ?? 5 | SB:2552-2558 | capital ?? 0 |
| /api/meta bounds 初值 | [180,90,-180,-90]（无 city 时） | SB:563-576 | |
| MIME 表 | .html text/html; .js text/javascript; .css text/css; .json application/json; .webmanifest application/manifest+json; .svg image/svg+xml; .png image/png；其他 application/octet-stream | SB:2406-2414 | 静态资源 |
| Cache-Control | 静态文件 no-cache；tiles no-cache | SB:2415-2427,2510-2514 | |
| game.log 轮询 | 30,000 ms + mtime 变化才解析 | SB:581-593 | |
| tile 路由正则 | /tiles/(\d+)/(\d+)/(\d+)\.pbf | SB:2496 | |

## 3. 数据契约（P3/P4 必须逐字段实现）

### 3.1 地图产物目录布局与构建流水线（HOME = 平台用户目录/map）

    HOME/
      map/
        parser/                 # 阶段 1：parser 输出的 JSON（17+ 文件，见 §3.5）
          usa-graph.json        # graph 阶段产物被复制到这里（server 读取）
          ...
        gen/
          usa-map.geojson       # map 阶段产物（launcher 把 ats.geojson 重命名）
          usa-graph.json        # graph 阶段原始产物
        sprites/
          sprites.png sprites@2x.png sprites.json sprites@2x.json
        progress.json           # {fingerprint, phases}
        stamp.json              # {fingerprint, builder}（就绪标记）

- 四个阶段（LAUNCH:468-520）：parse → graph → map → icons；任何阶段失败，launcher 展示原因并支持“Try again”；同一 fingerprint+builder 已完成的阶段跳过（断点续跑），failing/新版本从空目录重建（LAUNCH:459-466）。
- graph 阶段完成后 launcher 把 <code>gen/usa-graph.json</code> 复制到 <code>parser/usa-graph.json</code>（LAUNCH:522-528）；map 阶段把 <code>gen/ats.geojson</code> 重命名为 <code>gen/usa-map.geojson</code>（LAUNCH:529-535）。
- 就绪判定：stamp.fingerprint===want && gen/usa-map.geojson 存在 && parser/usa-graph.json 存在 → “Up to date”，server 可启动（LAUNCH:449-453）。
- HOME 目录由 launcher 在启动时创建（HOME/MAP_DIR/LOG_DIR/VOICE_DIR，LAUNCH:55-57）；server 启动时创建 DATA_DIR（SB:71-72）。

### 3.2 GeoJSON：顶层格式与通用序列化

- 顶层：<code>{"type":"FeatureCollection","features":[...]}</code>；每个 feature 形如 <code>{"type":"Feature","properties":{...},"geometry":{"type":"...","coordinates":[...]}}</code>，可选 <code>"id":"<hex>"</code>（字符串）。
- 坐标：WGS84 [lng, lat]；由 <code>createNormalizeFeature(map)</code> 统一把游戏坐标投影为经纬度（LIO? no：GEN/geo-json/normalize.ts:5-80），**不做小数位裁剪**（保留 double 全精度）。
- properties：只允许原始值（string/number/boolean/undefined）；对象中的 bigint 字段（如 startNodeUid/endNodeUid/prefabUid）通过全局 <code>BigInt.prototype.toJSON = toString(16)</code>（LIO/write.ts:113-125）序列化成**小写十六进制字符串**。
- 写盘格式：<code>writeGeojsonFile</code> 输出固定结构（每行一个 feature，行间逗号分隔，末尾无尾随逗号）：首行 <code>{</code>，随后 <code>"type": "FeatureCollection",</code>、<code>"features":[</code>、逐行 feature JSON、<code>]</code>、<code>}</code>（LIO/write.ts:66-90）。文件为合法 JSON，可被 JSON.parse 直接读取。
- 生成器命令行默认只写 pmtiles；产品流水线显式传 <code>--type geojson</code>（LAUNCH:492-503；GEN/commands/map.ts:96-190）。

### 3.3 8 类 feature 的 schema（字段/几何/id）

字段要求与来源：GEN/geo-json/map.ts（各 toFeature 函数）、LM/types.ts:660-830（GeoJSON 属性接口）。真实数据样例来自本机 2026-12-02 生成的美国地图（见 §3.4 计数）。

| type | geometry | id | properties（必填/可选） | 语义 |
|---|---|---|---|---|
| mapArea | Polygon（闭合环） | uid 十六进制 | type='mapArea', dlcGuard:number, secret:boolean, zIndex:0\|1, color:0..8 | 地图色块/区域；zIndex=drawOver?1:0；color 枚举见 §3.6 |
| prefab | Polygon（闭合环） | uid+'poly'+i | type='prefab', dlcGuard, secret, zIndex, color | 预制件面；zIndex=roadOver?10:0 + colorZIndex[color] |
| road | LineString | uid 十六进制，或 uid+'road'+i（预制件内道路） | type='road', roadType:freeway\|divided\|local\|train\|tram\|no_vehicles\|unknown, leftLanes, rightLanes, laneOffset?, shoulderSpaceLeft?, shoulderSpaceRight?, hidden, secret, lookToken?, dlcGuard, startNodeUid?:hex, endNodeUid?:hex, prefab?, prefabPath?, offset? | 道路中心线/分向车道线；双车道拆分见 §3.3.1 |
| ferry | LineString | 无 | type='ferry'\|'train', name, dlcGuard | 渡轮/火车航线；name 形如 'A – B'（欧洲附 ISO A2） |
| city | Point | 无 | type='city', dlcGuard, name, scaleRank, capital:0\|1\|2 | 城市标签；位置=未隐藏 city area 的中心 |
| country | Point | 无 | type='country', name | 州/国家标签（当前 server 未消费） |
| poi | Point | 无 | type='poi', sprite, poiType, poiName?, dlcGuard?, prefabUid?:hex, secret | POI 图标；poiName 来自 labeled poi 或经销商解析 |
| traffic | Point | 无 | type='traffic', sprite, dlcGuard, secret | 交通设施点：roadwork / railcrossing |
| exit | Point | 无 | type='exit', name | 高速出口编号点（仅 ATS） |

#### 3.3.1 道路双车道拆分（roadToFeature）

若道路 offset 非 0（maybeDivided && laneOffset 优先，否则 offset）：
halfOffset = offset/2 + ((leftLanes + rightLanes)/4) × 4.5（GEN/geo-json/map.ts:1520-1535 附近）；
用 turf.lineOffset 以 units='degrees' 分别 ±halfOffset 生成两条线；一条置 leftLanes=0、另一条置 rightLanes=0，各自成为独立 RoadFeature（同 id）。
（实现说明：coordinates 是**游戏单位**，offset 以“degrees”传入意味着 turf 直接按坐标数值平移 halfOffset 单位，即相当于 halfOffset 个游戏单位的横向偏移；见 REQ-CLEANUP-MAP-006。）

#### 3.3.2 预制件内道路（roadType 推断）

- 预制件 polygon → prefab feature；
- 预制件 roadStrings → road feature，附加 prefab=token、prefabPath、offset、leftLanes/rightLanes（来自 RoadString）、startNodeUid/endNodeUid（就近且距离<10 游戏单位的节点，可为 undefined）、roadType 由相邻真实道路的 roadLook 推断（unknown 时多 pass 细化；仍 unknown 允许输出并在最终 pass 警告）。
（GEN/geo-json/map.ts:1310-1451。）

#### 3.3.3 v-junction 预制件

isVJunction 的预制件不输出 polygon，而是**把它的两条预制件道路熔接进相邻道路端点**（合并/移动端点；失败时保留原 road feature）：GEN/geo-json/map.ts:330-540。生成结果仍是 road feature（type='road'）。

### 3.4 真实数据证据（本机生成产物，只读）

| 产物 | 大小/计数 | 样例 |
|---|---|---|
| gen/usa-map.geojson | 33,156,719 B；features 共 65,914：mapArea 8,008 / prefab 8,277 / road 44,139 / city 50 / country 3 / poi 4,411 / traffic 249 / exit 777 / ferry 0 | mapArea id '505c599e3f300001'；prefab id '4ab106b4014d0021poly0'；road id '5733e1d1178b0003' |
| gen/usa-graph.json | 38,052,059 B；graph 66,656 节点、serviceAreas 571 | 条目 ["4a3f975872850005",{"forward":[{"nodeUid":"4a3f976cb6850005","distance":266.4,"duration":10.835023632882404,"direction":"forward","dlcGuard":31}],"backward":[]}] |
| sprites/sprites.json | 363 个 sprite；37,721 B | triangle {x:0,y:0,width:64,height:64,pixelRatio:2}；wld_frm_str {x:0,y:64,width:128,height:32,pixelRatio:2} |
| sprites/sprites.png | 1,279,782 B（与 @2x 相同） | |

### 3.5 parser 输入 JSON 清单与字段契约（server 通过 readGraphAndMapData 消费）

| 文件 | 字段/类型（详见 LM/types.ts） | 用途 |
|---|---|---|
| usa-nodes.json | Node：uid/forwardItemUid/backwardItemUid 为十六进制字符串（读取时转 bigint）、x/y/z、rotation、rotationQuat、forwardCountryId/backwardCountryId | 坐标、道路端点、预制件节点、rtree |
| usa-roads.json | Road：uid/startNodeUid/endNodeUid bigint、type=ItemType.Road、roadLookToken、length、maybeDivided?、hidden?/secret?、dlcGuard | 道路 rtree/线串/图 |
| usa-roadLooks.json | RoadLook：lanesLeft/lanesRight: string[]、offset?、laneOffset?、shoulderSpace*? | 车道/宽度/道路类型 |
| usa-prefabs.json | Prefab：uid、token、nodeUids[]、originNodeIndex、ferryLinkUid?、showSemaphores?、hidden?/secret? | 预制件/几何/环岛/渡轮 |
| usa-prefabDescriptions.json | PrefabDescription：nodes（inputLanes/outputLanes）、mapPoints、navCurves、navNodes、signs、semaphores、spawnPoints、triggerPoints | 车道/导航/maneuver/设施 |
| usa-companies.json / companyDefs.json | CompanyItem{uid,nodeUid,prefabUid,token,cityToken} / Company{token,name,cityTokens,...} | 公司点/名称/到达文案 |
| usa-ferries.json | Ferry{uid,token,nodeUid,prefabUid,connections[]} | 渡轮边/几何 |
| usa-cities.json | City{token,name,countryToken,x,y,areas[],dlcGuard} | 城市标签/时区/搜索 |
| usa-countries.json | Country{token,name,id,x,y,code,timeZone,timeZoneName,secondaryTimeZones[],truckSpeedLimits} | 时区/限速（graph 生成与 server） |
| usa-signs.json / signDescriptions.json | Sign{uid,token,nodeUid,textItems[]} / SignDescription{token,name,modelDesc,...} | 出口牌/路名牌/出口 feature |
| usa-pois.json | Poi 联合类型（labeled/unlabeled facility/road/company/…） | poi rtree/sprites/搜索 |
| usa-graph.json | {graph:Map<hexNodeUid,{forward,backward}>, serviceAreas:Map<hexNodeUid,ServiceArea>} | 路由图/服务区 |
| usa-roundabouts.json（可选） | {prefabTokens:Set, descs:[{cycleNodeUids, paths}]} | 环岛；缺失时 server 回退空数据（SB/readGraphAndMapData） |

- 读取转换（LIO/mapped-data.ts:141-260,611-650）：uid 或 *Uid 字段 → bigint；*Uids 数组 → bigint[]；nodes 单独处理；prefabDescriptions/elevation 无 bigint；文件缺失 → readMapData 打印错误并 process.exit(1)（见 REQ-CLEANUP-MAP-007）。
- graph JSON 读取（LIO/graph-data.ts:18-70）：graph/serviceAreas 的 entries 数组 → Map<bigint,...>；facilities 数组 → Set；nodeUid/uid/*Uid → bigint。
- roundabouts 读取（LIO/roundabouts-data.ts:11-80）：prefabTokens 数组→Set；paths entries→Map<bigint,Map<bigint,RoundaboutExit>>；cycleNodeUids→bigint[]；并建立 descsIndex（入口 uid→下标）。

### 3.6 libs/map 数据契约（类型与枚举，P3 必须一致）

| 契约 | 值/规则 | 出处 |
|---|---|---|
| ItemType | Terrain=1,Building=2,Road=3,Prefab=4,Model=5,Company=6,Service=7,CutPlane=8,Mover=9,NoWeather=11,City=12,Hinge=13,MapOverlay=18,Ferry=19 | LM/constants.ts:426-455 |
| MapAreaColor | Road=0,Light=1,Dark=2,Green=3,NavRed=4,NavGreen=5,NavBlue=6,NavYellow=7,NavPurple=8；from(n) 非法抛错 | LM/constants.ts:366-397 |
| MapAreaColor→客户端颜色 | 9 色数组按 0..8 索引（AJ:203-206） | REQ-WEB |
| RoadType | freeway/divided/local/train/tram/no_vehicles/unknown；getRoadType 优先序 freeway/motorway > divided/expressway > local/no_vehicles/side_road/slow_road > tram > train；无 lane → local | LM/types.ts:736-746；LM/roads.ts:3-35 |
| LaneSpeedClass | localRoad/dividedRoad/expressway/motorway/freeway/slowRoad；getLaneSpeedClass 优先序 freeway>motorway>expressway>divided>slow_road>local | LM/roads.ts:37-51 |
| FacilityIcon | parking_ico/gas_ico/service_ico/weigh_station_ico/dealer_ico/garage_large_ico/recruitment_ico | LM/types.ts:182-191 |
| SpawnPointType→FacilityIcon | GasPos→gas_ico、ServicePos→service_ico、WeightStationPos→weigh_station_ico、TruckDealerPos→dealer_ico、BuyPos→garage_large_ico、RecruitmentPos→recruitment_ico | LM/constants.ts:490-525 |
| isLabeledPoi | company/landmark/viewpoint/ferry/train | LM/constants.ts:547-552 |
| Dealer 名称 | toDealerLabel(prefabPath)：大区 token→市场名（mb→Mercedes-Benz、westernstar→Western Star、daf/man→大写、其余首字母大写）；非法路径/未知 dealer 抛错 | LM/labels.ts:4-38 |
| Node/Road/Prefab/Ferry/City/Country/RoadLook/ServiceArea/GraphData/Neighbor | 字段定义见 LM/types.ts:15-120,303-416,478-491,871-918 | |
| ATS/ETS2 DLC guard 表 | 见 §2.2；toAtsDlcGuards(selected) = 所有 DLC 都属于 selected 且可选的 guard（空集合 guard 恒包含） | LM/constants.ts:234-249,300-337 |

### 3.7 瓦片 layer schema（MapLibre source-layer 契约）

| source-layer | feature 来源 | 保留属性（P3 契约） |
|---|---|---|
| areas | geojson type=mapArea、prefab（未 hidden） | type,dlcGuard,secret,zIndex,color |
| roads | geojson type=road、ferry；road 额外注入 **w**（道路宽度，地图米） | type,roadType,secret,w,dlcGuard,leftLanes,rightLanes,hidden,...（坐标外全部 props 会进入 tile） |
| pois | geojson type=poi、traffic | type,sprite,poiType,poiName?,dlcGuard,secret |

- 瓦片由 GeoJSON 全属性直接进入 vt（server 不做属性裁剪）；client 只依赖上表。瓦片 pbf 使用 protobuf mapbox-vector-tile 标准，vt-pbf 输出的 layer 名 = 上述三个。

### 3.8 MapLibre style/资源 URL 契约（客户端消费的服务端契约）

| 项 | 值 | 依据 |
|---|---|---|
| style version | 8 | AJ:228 |
| sprite | location.origin + '/sprites' → 浏览器取 /sprites.json、/sprites.png、（@2x 由 MapLibre 按 pixelRatio 取） | AJ:229 |
| vector source | type 'vector'，tiles [origin + '/tiles/{z}/{x}/{y}.pbf']，minzoom 0，maxzoom 15 | AJ:231 |
| route source | geojson（客户端本地） | AJ:232 |
| layers/source-layer | areas: mapAreas(填色 type=mapArea)、prefabs(type=prefab)；roads: roads-case/roads(type=road)、ferries(type=ferry)；pois: road-shields(poiType=road)、company-icons(poiType=company)、facility-icons(poiType=facility) | AJ:240-250 |
| filter secret | 非 secret 才显示：['!=', ['get','secret'], true] | AJ:219 |
| 道路宽度 | paint line-width 使用 ['get','w']（缺省 300 地图米）× M2PX(z)；z<10 有最小像素宽度 | AJ:216-224 |
| 字体/glyphs | 无 glyphs URL、无 text 图层（城市名用 HTML marker 由 /api/cities 驱动） | AJ:229-250,276-300 |
| 城市标签 | fetch /api/cities → marker；rank<=3 加 major 样式 | AJ:276-290 |
| mapdata 重载 | 收到 {type:'mapdata'} → setStyle(mapStyle(...)) 并恢复 center/zoom/bearing/pitch、loadCityLabels、toast | AJ:288-300,1183 |

## 4. REQ 索引

| REQ | 标题 | P1 覆盖 |
|---|---|---|
| REQ-MAP-001 | 地图构建流水线与阶段状态 | ✅ WP6 launcher 测试 |
| REQ-MAP-002 | 地图产物目录布局与就绪判定 | ✅ WP6（launcher-map-voice.test.ts） |
| REQ-MAP-003 | GeoJSON 顶层格式与写盘序列化 | ✅ WP5 |
| REQ-MAP-004 | mapArea feature schema | ✅ WP5 |
| REQ-MAP-005 | prefab polygon feature schema | ✅ WP5 |
| REQ-MAP-006 | road feature schema 与双车道拆分 | ✅ WP5 |
| REQ-MAP-007 | ferry/train feature schema | ✅ WP5 |
| REQ-MAP-008 | city feature schema 与 scaleRank/capital | ✅ WP5 |
| REQ-MAP-009 | country feature schema | ✅ WP5 |
| REQ-MAP-010 | poi feature schema | ✅ WP5 |
| REQ-MAP-011 | traffic feature schema | ✅ WP5 |
| REQ-MAP-012 | exit feature schema | ✅ WP5 |
| REQ-MAP-013 | feature 装配、过滤与顺序 | ✅ WP5 |
| REQ-MAP-014 | 道路 coalescing 规则 | ✅ WP5 |
| REQ-MAP-015 | generator DLC guard 赋值 | ✅ WP5 |
| REQ-MAP-016 | graph JSON schema 与序列化 | ✅ WP5 |
| REQ-MAP-017 | graph Neighbor 字段与计算 | ✅ WP5 |
| REQ-MAP-018 | graph serviceAreas schema/描述/facilities | ✅ WP5 |
| REQ-MAP-019 | sprites 产物 schema | ✅ WP5 |
| REQ-MAP-020 | generator CLI 契约（产品三命令） | ✅ WP5 |
| REQ-MAP-021 | 与 REQ-PARSER/REQ-GEN 的边界 | ✅ 文档 |
| REQ-MAP-022 | server 启动加载顺序与 fatal 行为 | ⚠ WP7（bootstrap/harness 间接） |
| REQ-MAP-023 | 输入 JSON 清单与字段用途 | ✅ WP3/WP7 间接 |
| REQ-MAP-024 | 运行时 cities/companies/countries 映射 | ✅ WP7 |
| REQ-MAP-025 | 服务区 stops 索引 | ✅ WP7（suggestions/driving 间接） |
| REQ-MAP-026 | DLC mounted 检测与 guard 计算 | ✅ WP7 dlc-timers |
| REQ-MAP-027 | usableNodes 规则与刷新 | ✅ WP7 dlc-timers |
| REQ-MAP-028 | mapDlc owned/all 切换 | ✅ WP7 http-routes + dlc-timers |
| REQ-MAP-029 | DLC 热更新定时器 | ✅ WP7 dlc-timers |
| REQ-MAP-030 | mapdata WS 通知与客户端重载 | ✅ WP7（state/mapdata 部分）/ WP8 |
| REQ-MAP-031 | tile 索引构建与过滤 | ✅ WP7 http-routes（tiles） |
| REQ-MAP-032 | mergeRoadPieces 规则 | ⚠ WP7 间接（tiles 用例）/无单测 |
| REQ-MAP-033 | geojson-vt 参数 | ⚠ WP7 间接 |
| REQ-MAP-034 | zoom→layer 计划 | ⚠ WP7 间接 |
| REQ-MAP-035 | vt-pbf 编码 | ✅ WP7（tiles 200 用例） |
| REQ-MAP-036 | tile cache 与 ETag | ✅ WP7 http-routes（revalidate） |
| REQ-MAP-037 | /tiles HTTP 契约（304/204/200） | ✅ WP7 http-routes |
| REQ-MAP-038 | tile 坐标/overzoom/越界 | ⚠ 无直接单测 |
| REQ-MAP-039 | MapLibre/sprites 静态资源契约 | ✅ WP7 http-routes |
| REQ-MAP-040 | MapLibre style 契约 | ✅ WP8 web 测试 |
| REQ-MAP-041 | 瓦片属性集合契约 | ⚠ WP7 间接 |
| REQ-MAP-042 | /api/meta | ✅ WP7 http-routes |
| REQ-MAP-043 | /api/cities | ✅ WP7 http-routes |
| REQ-MAP-044 | /api/search（地图本地搜索） | ✅ WP7 http-routes |
| REQ-MAP-045 | /api/mapdlc | ✅ WP7 http-routes |
| REQ-MAP-046 | MAP_M_PER_GAME_M | ⚠ WP7 间接（/api/meta 值） |
| REQ-MAP-047 | roadWidthMapM 与 LANE_M | ⚠ 无直接单测（tile w） |
| REQ-MAP-048 | MAP_SCALE 与显示单位换算 | ✅ REQ-NAV 测试间接（车载显示） |
| REQ-MAP-049 | haversine 距离度量 | ✅ WP3/WP7 间接 |
| REQ-MAP-050 | LCC 投影契约（ATS/ETS2/UK） | ✅ WP2 projections.test.ts |
| REQ-MAP-051 | ownedStateNames 与州名显示 | ✅ WP7 dlc-timers 间接 |
| REQ-MAP-052 | 地图数据完整性/异常行为 | ⚠ WP7 harness/启动用例部分 |

## 4. 需求条目

> 固定结构：行为 / 输入输出 / 边界与错误 / 公式与常量（含出处）/ 样例 / 平台差异 / 验收测试映射 / 依据；P3 Go 测试 ID 记为 TBD-MAP-xxx（P3 固化）。

### REQ-MAP-001 地图构建流水线与阶段状态

- **行为**：launcher 首次启动时按 4 个阶段生成地图产物；按“游戏指纹 + 构建器版本”判断是否就绪；中断后可续跑，失败给出可读原因。
- **输入/输出**：输入 gameDir（游戏安装目录）、HOME（平台用户目录）、VERSION（构建器版本）；输出 HOME/map 下产物 + progress.json + stamp.json。
- **边界与错误**：
  - 就绪：stamp.fingerprint===want.fingerprint && gen/usa-map.geojson 存在 && parser/usa-graph.json 存在 → 跳过（LAUNCH:449-453）。
  - stamp/progress 缺失或 JSON 损坏 → 视为无记录；若 progress 无同 fingerprint 记录 → 清空并重建 parser/gen/sprites 目录（LAUNCH:459-466）。
  - 阶段进程失败（非 0 退出）→ 按 stderr/退出码分类原因：内存不足（heap out of memory / Allocation failed / ENOMEM / exit 134）、磁盘满（ENOSPC）、文件锁或权限（EPERM/EACCES/EBUSY）、否则“阶段名 failed: 最后错误行”；生成 issue 报告文本（含版本/OS/RAM/DLC 列表/日志尾部）（LAUNCH:380-437）。
  - 阶段成功后的产物搬运：graph → 把 gen/usa-graph.json 复制到 parser/；map → 把 gen/ats.geojson 重命名为 gen/usa-map.geojson（LAUNCH:522-543）。
  - 阶段输出中的百分比只用于 UI 进度（parse 55%、graph 20%、map 17%、icons 8% 权重，LAUNCH:468-520）。
- **公式/常量**：fingerprint=gameFingerprint(gameDir)；want={fingerprint,builder:VERSION}。
- **样例**：首次启动 4 阶段依次运行；中断在 map 之后重新启动（同指纹）→ 跳过 parse/graph，只跑 map/icons；升级 Co-Driver 版本（builder 变化）→ 重建（清空后）。
- **平台差异**：路径经 platform.userDataDir；Windows/macOS/Linux 布局不同（REQ-PLAT）。
- **验收测试映射**：P1-WP6 <code>tests/launcher/launcher-map-voice.test.ts</code>（地图/语音构建流程）、<code>tests/launcher/launcher-flow.test.ts</code>。P3：TBD-MAP-001a（就绪判定）、001b（续跑/清空）、001c（失败分类文本）。
- **依据**：LAUNCH:380-560；SB:56-72。

### REQ-MAP-002 地图产物目录布局与就绪判定

- **行为**：server 与 launcher 对产物路径/文件名的硬契约。
- **输入/输出**：目录树见 §3.1；关键文件：HOME/map/parser/{usa-*.json,usa-graph.json}、HOME/map/gen/{usa-map.geojson,usa-graph.json}、HOME/map/sprites/{sprites.json,sprites.png,sprites@2x.json,sprites@2x.png}、HOME/map/{progress.json,stamp.json}；server 运行数据 HOME/data（settings/favourites/job-windows 等）。
- **边界与错误**：文件名固定 usa（当前产品只支持 USA；europe 代码路径存在但产品流水线固定 '-m usa'）；gen/usa-map.geojson 与 parser/usa-graph.json 缺失时 launcher 判未就绪并重建；server 启动不检查这些文件是否“新”，只按存在读取（损坏则致命，见 REQ-MAP-022）。
- **公式/常量**：见 §2.1 常量表。
- **样例**：本机 2026-12-02 产物：parser/ 24 个 JSON（含 usa-graph.json）、gen/usa-map.geojson、gen/usa-graph.json、sprites/4 文件、progress.json、stamp.json。
- **平台差异**：HOME 由平台决定（macOS ~/Library/Application Support/ATS Co-Driver；Windows %LOCALAPPDATA% 下 ATS Co-Driver）。
- **验收测试映射**：P1-WP6 launcher 测试；P1-WP7 harness 以固定目录注入（<code>tests/server/harness.ts</code>）。P3：TBD-MAP-002a/b。
- **依据**：LAUNCH:42-57,441-560；SB:54-72。

### REQ-MAP-003 GeoJSON 顶层格式与写盘序列化

- **行为**：generator 写出的 {gamePrefix}.geojson 必须是可被 JSON.parse 的 FeatureCollection，坐标为 WGS84，bigint 以十六进制字符串表示。
- **输入/输出**：输入 convertToMapGeoJson 的 FeatureCollection；输出文件（launcher 用 --type geojson 后重命名）。
- **边界与错误**：
  - 文件格式固定：首行 {，随后 "type": "FeatureCollection",、"features":[、逐行 feature JSON（逗号分隔）、]、}；必须为合法 JSON（LIO/write.ts:66-90）。
  - BigInt 属性（startNodeUid/endNodeUid/prefabUid 等）由全局 BigInt.prototype.toJSON 序列化为小写 hex 字符串（LIO/write.ts:110-125）；undefined 属性被 JSON.stringify 省略。
  - 坐标由 createNormalizeFeature(map) 从游戏坐标投影到 WGS84，不做小数位裁剪（GEN/geo-json/normalize.ts:5-80）。
  - 写盘不做几何/属性校验；非法几何会原样写入（生成期 assert 负责）。
- **公式/常量**：投影函数见 REQ-MAP-050；feature 类型见 §3.3。
- **样例**：真实文件首条 mapArea：{"type":"Feature","properties":{"type":"mapArea","dlcGuard":29,"secret":true,"zIndex":0,"color":1},"geometry":{"type":"Polygon","coordinates":[[[-95.88689290537224,37.38834405837196],...]]},"id":"505c599e3f300001"}。
- **平台差异**：无（坐标与平台无关）。
- **验收测试映射**：P1-WP5 <code>tests/geo-json-map-real.test.ts</code>、<code>tests/commands-map-graph.test.ts</code>（map command 写 geojson）。P3：TBD-MAP-003a（格式/可解析）、003b（bigint hex/undefined 省略）、003c（坐标精度）。
- **依据**：GEN/commands/map.ts:96-190；GEN/geo-json/map.ts:103-677；LIO/write.ts:66-90,110-130；GEN/geo-json/normalize.ts:1-80。

### REQ-MAP-004 mapArea feature schema

- **行为**：地图色块区域（水域/绿地/导航色带等）输出为 Polygon feature。
- **输入/输出**：MapArea{uid,nodeUids,dlcGuard,secret?,drawOver?,color} → {type:'Feature', id:uid 十六进制, properties:{type:'mapArea',dlcGuard,secret:boolean,zIndex:0|1,color:0..8}, geometry:Polygon}。
- **边界与错误**：nodeUids 任一节点缺失 → assertExists 抛错；Polygon 首尾点相同（闭合，GEN/geo-json/map.ts:1029-1050）；color 越界由枚举/数据保证。
- **公式/常量**：zIndex = drawOver?1:0；color 枚举 Road=0..NavPurple=8（LM/constants.ts:366-397）；id=uid.toString(16)。
- **样例**：真实数据 id '505c599e3f300001'、props {type:'mapArea',dlcGuard:29,secret:true,zIndex:0,color:1}（Light 色）。
- **平台差异**：无。
- **验收测试映射**：P1-WP5 <code>tests/geo-json-map-synthetic.test.ts</code>、<code>geo-json-map-real.test.ts</code>。P3：TBD-MAP-004a/b。
- **依据**：GEN/geo-json/map.ts:1029-1050；LM/types.ts:701-706。

### REQ-MAP-005 prefab polygon feature schema

- **行为**：预制件的非道路面（服务区、停车场、公司场地等）输出为 Polygon feature。
- **输入/输出**：Prefab + PrefabDescription（toRoadStringsAndPolygons 的 polygons）→ {id:uid+'poly'+i, properties:{type:'prefab',dlcGuard,secret,zIndex,color}, Polygon}。
- **边界与错误**：prefabDescriptions 缺失 → assertExists 抛错；多边形点闭合；polygons 为空则不产出 prefab 面（纯道路预制件/v-junction）。
- **公式/常量**：zIndex=(roadOver?10:0)+colorZIndex[color]，colorZIndex: Road→3、Light→0、Dark→2、Green→1、NavRed→99、NavGreen→98、NavBlue→97、NavYellow→96、NavPurple→95（LM/prefabs.ts 顶部 colorZIndexes 常量）；id=uid.toString(16)+'poly'+i。
- **样例**：真实数据 id '4ab106b4014d0021poly0'；props {type:'prefab',dlcGuard:20,secret:false,zIndex:2,color:2}（Dark，zIndex2）。
- **平台差异**：无。
- **验收测试映射**：P1-WP5 <code>tests/geo-json-map-prefabs.test.ts</code>、<code>geo-json-map-real.test.ts</code>；P1-WP2 <code>prefabs.test.ts</code>（toRoadStringsAndPolygons polygons）。P3：TBD-MAP-005a..c。
- **依据**：GEN/geo-json/map.ts:1310-1360；LM/prefabs.ts:33-95,265-460；LM/types.ts:707-711。

### REQ-MAP-006 road feature schema 与双车道拆分

- **行为**：道路输出为 LineString；双向分隔道路按 offset 拆成两条各保留一侧车道数的线；预制件内道路以附加属性区分。
- **输入/输出**：Road/RoadLook（真实道路）或 Prefab/RoadString（预制件道路）→ RoadFeature，字段见 §3.3。
- **边界与错误**：
  - 道路端点节点缺失 → Preconditions.checkExists 抛错。
  - 车道信息为空时 roadType fallback='local'（LM/roads.ts:3-12）。
  - 无 offset（offset 与 laneOffset 均 0/undefined）→ 单条中心线；有 offset → 两条线（leftLanes=0 / rightLanes=0）（GEN/geo-json/map.ts:1451-1560）。
  - 预制件道路 startNodeUid/endNodeUid 可能 undefined（未连接入口节点时，LM/types.ts:676-682 注释）。
  - hidden=true feature 在 server tile 构建阶段丢弃（REQ-MAP-031）；secret=true 仅用于客户端显示过滤（REQ-MAP-040）。
- **公式/常量**：双车道 halfOffset = offset/2 + ((leftLanes+rightLanes)/4)×4.5；turf.lineOffset(units:'degrees') 两侧 ±halfOffset；id=uid.toString(16)（拆分后两条同 id）；roadType=getRoadType(look)（§3.6）。
- **样例**：真实 road id '5733e1d1178b0003'；拆分样例 {leftLanes:0,rightLanes:2,roadType:'divided'}；无 offset 样例 {leftLanes:2,rightLanes:2,roadType:'freeway'}；预制件道路样例含 {prefab,prefabPath,offset,roadType}。
- **平台差异**：无。
- **验收测试映射**：P1-WP5 <code>commands-map-graph.test.ts</code>、<code>geo-json-map-prefabs.test.ts</code>（dual carriageways / prefab road inference / road coalescing rules）、<code>geo-json-map-real.test.ts</code>；P1-WP2 <code>roads.test.ts</code>。P3：TBD-MAP-006a..f。
- **依据**：GEN/geo-json/map.ts:1451-1600；LM/types.ts:660-680,736-760,771-802。

### REQ-MAP-007 ferry/train feature schema

- **行为**：渡轮/火车航线输出为 LineString feature。
- **输入/输出**：Ferry + connections（已按 token 对去重）→ {properties:{type:'ferry'|'train',name,dlcGuard}, LineString}；无 id。
- **边界与错误**：
  - Preconditions 要求处理后每个 ferry 恰好 1 条 connection，否则抛错。
  - dlcGuard 合并：ferry.dlcGuard===conn.dlcGuard → 用它；否则在 guard 表找“同时是两者超集”的 guard；找不到 → assertExists 抛错。
  - connection.intermediatePoints 为空 → 两点直线；否则按点的 rotation 生成样条折线。
  - ETS2 name 会附 ISO A2 国家码（形如 'A – B, XX'）；ATS 不附。
  - 若 ETS2 城市/国家信息缺失 → logger.warn 但不抛错。
- **公式/常量**：name 由 [ferry, conn] 各自解析国家后按“距左上角（x=+∞ 视为无穷远）距离”排序，join(' – ')（GEN/geo-json/map.ts:1051-1130）。
- **样例**：ETS2 构造样例 name='Calais – Dover, FR'（实现按国家映射）；ATS 真实数据 0 条 ferry feature（当前生成产物中未出现）。
- **平台差异**：usa/europe 分支；europe 额外依赖 cities/countries。
- **验收测试映射**：P1-WP5 <code>geo-json-map-synthetic.test.ts</code>（ferries）、<code>geo-json-map-prefabs.test.ts</code>（ETS2 ferry DLC guards）。P3：TBD-MAP-007a..d。
- **依据**：GEN/geo-json/map.ts:182-260,1051-1130；LM/types.ts:86-119。

### REQ-MAP-008 city feature schema 与 scaleRank/capital

- **行为**：城市标签输出为 Point feature，供 /api/cities 与前端 HTML 标签使用。
- **输入/输出**：City + NaturalEarth 元数据 → {properties:{type:'city',name,scaleRank,capital,dlcGuard}, Point}；无 id。
- **边界与错误**：
  - 城市必须有至少一个 !hidden 的 city area，否则 assertExists 抛错；点坐标=(city.x+area.width/2, city.y+area.height/2)。
  - scaleRank：ATS 用 citiesByCountryIsoA2('US') 按 (city+state) 去噪匹配 name/namealt；ETS2 按国家 ISO A2 + 去变音符名称匹配；未匹配默认 10。
  - capital：featurecla 'Admin-0 capital'→2、'Admin-1 capital'→1、其他 0。
  - ETS2 未匹配到国家（新 DLC）→ warn 并 scaleRank=10/capital=0。
- **公式/常量**：scaleRank 默认 10；capital ∈ {0,1,2}；dlcGuard=city.dlcGuard。
- **样例**：真实 Bakersfield {type:'city',name:'Bakersfield',scaleRank:6,capital:0,dlcGuard:0}；真实 50 个 city feature 的经纬度包围盒 [-124.24982,31.39884,-109.17129,41.99779]。
- **平台差异**：usa/europe 匹配算法不同。
- **验收测试映射**：P1-WP5 <code>geo-json-map-prefabs.test.ts</code>（city scale ranks）、<code>geo-json-map-synthetic.test.ts</code>（ETS2 cities）。P3：TBD-MAP-008a..e。
- **依据**：GEN/geo-json/map.ts:577-660,1216-1245；LM/types.ts:29-40,786-793。

### REQ-MAP-009 country feature schema

- **行为**：州/国家标签输出为 Point feature。
- **输入/输出**：Country → {properties:{type:'country',name}, Point([country.x,country.y])}；无 dlcGuard、无 id。
- **边界与错误**：无校验；当前 server 与 AJ 均不消费 country feature（仅生成）→ 清理候选 REQ-CLEANUP-MAP-004。
- **样例**：真实数据 3 条（California 等）。
- **平台差异**：无。
- **验收测试映射**：P1-WP5 geo-json 测试间接。P3：TBD-MAP-009a。
- **依据**：GEN/geo-json/map.ts:1246-1251。

### REQ-MAP-010 poi feature schema

- **行为**：POI（公司/设施/道路图标/景点等）输出为 Point feature；名字可由 labeled poi 或经销商路径派生。
- **输入/输出**：Poi → {properties:{type:'poi',sprite:icon,poiType:type,poiName?,dlcGuard?,prefabUid?,secret}, Point([poi.x,poi.y])}；无 id。
- **边界与错误**：
  - poiName：isLabeledPoi（company/landmark/viewpoint/ferry/train）→ poi.label；facility+dealer_ico → toDealerLabel(prefabPath)（非法路径/未知经销商 → 抛错）；其他 undefined。
  - dlcGuard：仅当 Poi 带 dlcGuard 字段时写入；否则由 withDlcGuard 补最近 guard（REQ-MAP-015）；仍无则 undefined。
  - prefabUid：仅 facility 等带 prefabUid 时写（bigint→hex）。
- **样例**：真实 {type:'poi',sprite:'us400',poiType:'road',dlcGuard:29,secret:false}；设施样例 sprite='gas_ico'。
- **平台差异**：无。
- **验收测试映射**：P1-WP5 <code>geo-json-map-synthetic.test.ts</code>、<code>commands-spritesheet.test.ts</code>（读取 POI icon）；P1-WP2 <code>labels.test.ts</code>（toDealerLabel）。P3：TBD-MAP-010a..d。
- **依据**：GEN/geo-json/map.ts:1192-1215,679-716；LM/types.ts:804-813；LM/labels.ts:4-38。

### REQ-MAP-011 traffic feature schema

- **行为**：道路施工与铁路道口输出为 Point feature（客户端 sprite 图标）。
- **输入/输出**：Prefab+PrefabDescription → {properties:{type:'traffic',sprite:'roadwork'|'railcrossing',dlcGuard,secret}, Point}。
- **边界与错误**：
  - 跳过 hidden prefab。
  - roadwork：prefabDesc.path 含 '/roadwork/'，assert 该 prefab 恰好 2 节点；点=两节点中点。
  - rail crossing：ATS path 含 '_xrail_'；ETS2 path 匹配正则 /[_/]rail\d_x_road/；assert 节点数>=4；点=节点包围盒中心（turf center）。
  - 其他 prefab 不产出。
- **公式/常量**：sprite 名固定 'roadwork'/'railcrossing'（与 sprites sheet 保留图标名一致，REQ-MAP-019）。
- **样例**：真实 traffic 249 条；样例 {type:'traffic',secret:false,sprite:'railcrossing',dlcGuard:31}。
- **平台差异**：ATS/ETS2 的 rail path 判定不同。
- **验收测试映射**：P1-WP5 <code>geo-json-map-synthetic.test.ts</code>（traffic features）。P3：TBD-MAP-011a..d。
- **依据**：GEN/geo-json/map.ts:717-772。

### REQ-MAP-012 exit feature schema

- **行为**：高速出口点输出为 Point feature（名称为出口编号），仅 ATS。
- **输入/输出**：signs+signDescriptions → {properties:{type:'exit',name:<exitText>,dlcGuard?（后补）}, Point([node.x,node.y])}；无 id。
- **边界与错误**：
  - europe → 返回 []（不支持）。
  - token 候选：modelDesc 以 '/model/sign/navigation' 开头且（name 含 'exit' 且不含 'exit mph'，或 name 含 'side board green'）。
  - 过滤：textItems 含 /\d+\s+(MILE|FT)/ → 去掉；side board green 时 textItems>3 → 去掉；过滤掉以 '/' 开头的项后必须恰好 1 项且匹配 /^\d+\s*[A-Z]?$/i；最终保留匹配 /^\s*(EXIT\s+)?(\d+\s*)+[A-Z]?\s*$/i 的 textItems；name=该文本去掉 EXIT 与空白（如 'EXIT 42'→'42'）。
  - 最终 assert sign.textItems.length===1，否则抛错（数据异常中断生成）。
- **样例**：真实 exits 777 条；样例 {type:'exit',name:'2',dlcGuard:29}。
- **平台差异**：仅 ATS。
- **验收测试映射**：P1-WP5 <code>geo-json-map-synthetic.test.ts</code>（exit signs）。P3：TBD-MAP-012a..e。
- **依据**：GEN/geo-json/map.ts:773-865。

### REQ-MAP-013 feature 装配、过滤与顺序

- **行为**：convertToMapGeoJson 按固定顺序装配全部 feature，并应用 hidden/v-junction/debug 规则。
- **输入/输出**：GeoJsonMappedData → FeatureCollection。
- **边界与错误**：
  - v-junction 预制件（isVJunction 且 !skipCoalescing）不产出 polygon，而是把其两条 road 熔接到相邻道路端点（失败保留原 road）；成功/失败均输出 road feature（GEN/geo-json/map.ts:330-540）。
  - hidden prefab 不产出 traffic；hidden 道路/prefab 是否出现由 map 命令 --includeHidden（默认 false）在 readMapData 阶段过滤；若出现，server tile 仍过滤 hidden=true（REQ-MAP-031）。
  - includeDebug=true 时额外输出 debug city area / node feature（type='debug'）；产品流水线不启用。
  - dividers 已生成但未加入 features（源码注释掉，REQ-CLEANUP-MAP-001）。
  - 输出顺序：debugCityAreas, mapAreas, prefabs, roads, cities, countries, pois, traffic, exits, debugNodes, ferries；每条 normalize 为经纬度。
  - 属性缺省：secret 用 !!x；zIndex/color 来自数据；无默认值的字段不写。
- **样例**：真实 feature 顺序首条为 mapArea；合计 65,914 条（§3.4）。
- **平台差异**：usa/europe 的城市/ferry/exit 分支不同。
- **验收测试映射**：P1-WP5 <code>geo-json-map-*.test.ts</code>（synthetic/real/prefabs）。P3：TBD-MAP-013a..e。
- **依据**：GEN/geo-json/map.ts:103-260,330-677。

### REQ-MAP-014 道路 coalescing（合并）规则

- **行为**：把首尾相接、属性兼容的 road feature 合并成更长的 LineString，减少碎片（否则低 zoom 瓦片会把短路段简化掉）。
- **输入/输出**：RoadFeature[] → RoadFeature[]（顺序与每链起始片段一致）。
- **边界与错误**：
  - 端点 nudge：多条道路共享同一 startNodeUid（或同一 endNodeUid）且 roadType 相同、端点距离<1 → 两端点移到中点（不合并）；阈值不可过高（分隔道路不应并入普通路）。
  - 链式连接：head/tail 通过 start/endNodeUid 配对，且端点距离<2.5、arePropsConnectable 为真 → 连成链。
  - arePropsConnectable：dlcGuard 必须相同；secret 必须相同；两者 hidden 都为 true → true；属性 JSON 完全相同 → true；否则 roadType 相同、hidden 相同，并允许“单侧车道” ±1 车道差；否则 false。
  - 不变量：输出 feature 并集 == 输入（数量守恒 assert）；空数组被过滤；skipCoalescing=true 时跳过（产品不使用）。
  - 合并后 properties 取链起始 feature（REQ-BUG-MAP-CAND-001）。
- **公式/常量**：nudge 阈值 1、连接阈值 2.5（游戏坐标）；连接点用 midPoint；freeway 在 server 端单独分组（REQ-MAP-032），generator 侧按 arePropsConnectable 限制。
- **样例**：两条各 2 点、共享节点、属性兼容的 local 道路 → 1 条 3 点道路；freeway+local → 不合并；dlcGuard 不同 → 不合并。
- **平台差异**：无。
- **验收测试映射**：P1-WP5 <code>geo-json-map-prefabs.test.ts</code>（road coalescing rules）。P3：TBD-MAP-014a..e。
- **依据**：GEN/geo-json/map.ts:866-1215。

### REQ-MAP-015 generator DLC guard 赋值

- **行为**：为缺少 dlcGuard 的 feature（poi/city/exit）补“最近地图元素的 guard”。
- **输入/输出**：DlcGuardSpatialIndex（PointRBush<{x,y,dlcGuard}>）+ feature → 可能补 dlcGuard 的 feature。
- **边界与错误**：
  - 索引来源：roads（起终节点）、prefabs（所有节点）、cutscenes（节点）、pois 中 type='landmark' 的点；坐标为游戏坐标；未知 guard 值记录并 warning（'Unknown <map> dlc guards ...'）。
  - withDlcGuard：feature.properties.dlcGuard 已存在且非空 → 原样返回（即使与空间索引不一致，源码注释以 parking 为例）；否则 findClosest(x,y)；无命中 → 原样返回（可能 undefined）。
  - guard 0 的 DLC 集合为空（base map）→ 任何模式都可用。
- **公式/常量**：DLC guard 表见 §2.2；空间索引构建见 GEN/dlc-guards.ts:1-120。
- **样例**：poi 无 dlcGuard、最近道路 guard=31 → dlcGuard=31；已知 guard=20 的 poi 保持不变；guard 58..69 空集合（未知新 guard）会进入 unknown 集合 warning。
- **平台差异**：usa→AtsDlcGuards、europe→Ets2DlcGuards。
- **验收测试映射**：P1-WP5 <code>geo-json-map-synthetic.test.ts</code>（dlc guards and harmless data）、<code>geo-json-map-prefabs.test.ts</code>（ETS2 ferry DLC guards）；P1-WP2 <code>constants.test.ts</code>（ATS/ETS2 DLC guards）。P3：TBD-MAP-015a..d。
- **依据**：GEN/geo-json/map.ts:679-716；GEN/dlc-guards.ts:1-120；LM/constants.ts:100-360。

### REQ-MAP-016 graph JSON schema 与序列化

- **行为**：generator graph 命令输出路由图 JSON，server 启动时读取。
- **输入/输出**：GraphData{graph:Map<bigint,Neighbors>, serviceAreas:Map<bigint,ServiceArea>} → {map}-graph.json（产品为 usa-graph.json）。
- **边界与错误**：
  - 序列化：JSON.stringify(graphData, graphSerializer, 2)；graphSerializer：Map→entries 数组、Set→values 数组、distance 数值保留 2 位小数（LIO/write.ts:112-130）；BigInt 由 toJSON → 小写 hex；Neighbor.nodeUid 为 hex 字符串。
  - 顶层键固定 graph/serviceAreas（不含 nodeLUT；nodeLUT 来自 parser nodes）。
  - demo/debug 输出（--demo/--debugType）不是产品契约（REQ-GEN）。
  - 写入后由 launcher 复制到 parser 目录，文件名不变。
- **样例**：真实 usa-graph.json 38,052,059 B；条目 ["4a3f975872850005",{"forward":[{"nodeUid":"4a3f976cb6850005","distance":266.4,"duration":10.835023632882404,"direction":"forward","dlcGuard":31}],"backward":[]}]；serviceAreas 样例 ["4c57579c9d460012",{"facilities":["weigh_station_ico"],"itemUid":"4c57579c22060005","itemType":4,"description":""}]。
- **平台差异**：无。
- **验收测试映射**：P1-WP5 <code>commands-map-graph.test.ts</code>（graph command）、<code>graph-real.test.ts</code>。P3：TBD-MAP-016a..c。
- **依据**：GEN/commands/graph.ts:78-140；GEN/graph/graph.ts:93-100,960-990；LIO/write.ts:13-20,110-130；LIO/graph-data.ts:18-70。

### REQ-MAP-017 graph Neighbor 字段与计算

- **行为**：图的每条边（Neighbor）字段含义与 duration 计算规则。
- **输入/输出**：Neighbor{nodeUid:bigint,distance:number,duration:number,direction:'forward'|'backward',dlcGuard:number,isOneLaneRoad?:true,isFerry?:true}（内存）；JSON 中 nodeUid 为 hex。
- **边界与错误/规则**：
  - distance 单位=**game unit**（原始 SDK X/Z 平面），不是米；换算 map metre 用 LCC 每轴系数（东 19.6470、北 19.6884 m/unit，REQ-MAP-046/050），physical metre=map metre。**不得写“1 game unit≈1/20 physical m”或“≈19.7553 m”作定义**；MAP_SCALE 仅用于显示（REQ-MAP-048）。
  - duration=dist/(speedMph×0.44704)（GEN/graph/graph.ts:1604-1611）；speedMph 来自 nextCountry.truckSpeedLimits[getLaneSpeedClass(roadLook)]?.limit，缺失依次 fallback localRoad.limit、30；ETS2 结果再×0.6213712。
  - direction：到达该邻居后应使用的方向；请求方向决定扩展 forward/backward 列表（REQ-NAV-002）。
  - dlcGuard：nextNode 的 guard（来自节点最近地图元素的空间索引 getDlcGuard）。
  - isOneLaneRoad：该方向车道数恰好 1 时 true（smallRoads 模式加权×10，REQ-NAV-002）。
  - isFerry：渡轮边 true，distance=connection.distance×100（游戏单位），duration 用 30mph 计算（TODO 未真实校准）。
  - 跳过规则：道路 origin 节点与道路端点不一致的边（map mod/缺 DLC）→ 跳过并计数，最终 warning inconsistentRoadLinks；方向车道数为 0 → 不产生该边。
- **公式/常量**：metersPerSecond=mph×0.44704；样例：266.4 游戏单位 @55mph 限速 → 266.4/(55×0.44704)=10.835 s（与真实数据一致）。
- **样例**：1000 游戏单位：65mph→34.414s、55mph→40.672s、30mph→74.565s。
- **平台差异**：usa 直接 mph；europe 限速表按 mph 计算后换算。
- **验收测试映射**：P1-WP5 <code>graph-synthetic.test.ts</code>（DLC filtering / ferries / special cases / speed limits and parking fallbacks）、<code>graph-real.test.ts</code>。P3：TBD-MAP-017a..f。
- **依据**：GEN/graph/graph.ts:93-300,987-1160,1170-1260,1444-1470,1604-1611；LM/roads.ts:37-51；LM/types.ts:871-901。

### REQ-MAP-018 graph serviceAreas schema/描述/facilities

- **行为**：把设施预制件（加油/服务/称重/经销商/停车场等）映射到 graph 节点，形成 server 的“服务区/停靠点”数据。
- **输入/输出**：ServiceArea{key=最近可达图节点 uid, value:{facilities:Set<FacilityIcon>,itemUid:bigint,itemType:ItemType.Prefab|MapArea,description:string}}；JSON 序列化 facilities→数组、itemUid→hex、Map→entries。
- **边界与错误/规则**：
  - 设施来源：prefabDescription.spawnPoints 中 FacilitySpawnPointTypes 的项→FacilityIcon（§3.6）；triggerPoints 中 action='hud_parking'→parking_ico。
  - key：包含设施点的 prefab 节点中，与设施点距离最小者（要求该节点在 graph 中）。
  - island facility prefabs（不连通预制件）：匹配包含它的更大预制件/地图区域，取其内部最近的图节点；map area 情形 itemType=MapArea。
  - 停车场 POI（icon='parking_ico'，fromItemType trigger/mapOverlay）：包含于已有 hud_parking 的 prefab → 忽略；否则尝试挂到包含它的 mapArea（并入 MapArea 的 ServiceArea）；找不到 → uncontained parking 警告，不进入 serviceAreas。
  - 生成后校验：每个 serviceArea key 至少有一条边（forward/backward 非空），否则 assert；无“边到达”的节点被 debug 记录（unreachable）。
  - 同一 key 重复条目：断言 itemUid 与 facilities 一致后保留一个。
- **公式/常量**：description：path 以 'prefab/gas' 开头按关键词映射品牌（gallon→Gallon Oil、_hearts_→Phoenix、chemron→Aron、vortex→Vortex、wp→WP、gp→NAF、greenpetrol→GreenPetrol、fusion→Fusion、driver→Driverse、driving→Haulett）；'/truck_dealer/'→toDealerLabel；否则 ''。
- **样例**：真实 571 条；样例 ["4c57579c9d460012",{"facilities":["weigh_station_ico"],"itemUid":"4c57579c22060005","itemType":4,"description":""}]。
- **平台差异**：island 匹配在 USA 更严格（一个 containing prefab 只能对应 1 个 island）。
- **验收测试映射**：P1-WP5 <code>graph-synthetic.test.ts</code>（facility prefabs / island facilities and prefab connectivity / speed limits and parking fallbacks）。P3：TBD-MAP-018a..g。
- **依据**：GEN/graph/graph.ts:510-840,1489-1590；LM/types.ts:902-917。

### REQ-MAP-019 sprites 产物 schema 与命名

- **行为**：生成 MapLibre sprite sheet：图标坐标表 + PNG，供客户端 icon-image 使用。
- **输入/输出**：POI icons（parser 的 icons/*.png）+ 内置资源 → HOME/map/sprites/{sprites.json,sprites.png,sprites@2x.json,sprites@2x.png}。
- **边界与错误/规则**：
  - JSON：{<name>:{x,y,width,height,pixelRatio:2}}；sprites.json 与 sprites@2x.json 内容完全相同；两个 PNG 也相同（TODO：1x 未降采样）。
  - 内置保留图标（同时被 traffic/route 使用）：dot、dotdot、roadwork、railcrossing、triangle、stopsign、trafficlight（顺序固定，来自 resources/）。
  - 其余名称来自 parser icons 目录的 png 文件名去扩展名（如 'gas_ico'）。
  - 预处理：正方形且边长>=64 的路牌类图片 >64 时缩到 64（triangle.png 除外）；可能白底的这类图片加边框；否则 autocrop；预处理图写入临时目录后清理。
  - 缺失 png（内置或 POI icon）→ logger.error 列表并 throw。
  - 打包：bin-pack 排布；坐标单位为 spritesheet 像素（@2x），pixelRatio=2。
- **样例**：真实 363 个 sprite；triangle 64x64 pixelRatio2；wld_frm_str 128x32；sprites.json 37,721 B；sprites.png 1,279,782 B。
- **平台差异**：无。
- **验收测试映射**：P1-WP5 <code>commands-spritesheet.test.ts</code>。P3：TBD-MAP-019a..e。
- **依据**：GEN/commands/spritesheet.ts:1-260；SB:2724-2725；AJ:172-190,229。

### REQ-MAP-020 generator CLI 契约（产品三命令）

- **行为**：产品流水线只调用 generator 的 map/graph/spritesheet 三个命令；参数与输出命名是契约。
- **输入/输出**：
  - generator map -m usa -i parserDir -o genDir --type geojson：输出 ats.geojson（europe→ets2.geojson），launcher 后置重命名为 usa-map.geojson。
  - generator graph -m usa -i parserDir -o genDir：输出 usa-graph.json。
  - generator spritesheet -m usa -i parserDir -o spriteDir：输出 §3.1 的 4 个 sprite 文件。
- **边界与错误**：
  - map 选项：--map usa|europe（默认 usa，只允许一个）、--focusCity/--focusGameCoords（互斥）与 --focusRadius（默认 5000）、--includeHidden（默认 false）、--includeDebug（false）、--skipCoalescing（false）、--inputDir/--outputDir 必填、--dataOverridesPath、--type pmtiles|geojson|mbtiles（默认 pmtiles，可多次）、--minAttrs（默认 true）、--dryRun（false）；未知 focus city → readMapData 内 process.exit(2)；focusGameCoords 非 "x,y" → throw 'invalid game coords'。
  - graph 选项：--map（默认 usa）、--check（false）、--demo（false）、--dryRun、--debugType overview|detail。
  - spritesheet：--map 可多次（默认 usa）、--inputDir/--outputDir 必填、--dryRun。
  - 入口（GEN/index.ts）要求恰好一个子命令（多个→throw）；未知命令由 yargs 报错。
  - tippecanoe 分支（--type pmtiles/mbtiles，产品不使用）：tippecanoe -Z4 -z13 -B 4 -b 10 加 -y minAttrs（type/dlcGuard/zIndex/height/hidden/secret/poiType/poiName/sprite/scaleRank/capital/roadType/color/name）--force -o；失败由 execSync 抛错。
- **样例**：launcher 四阶段参数原文（LAUNCH:480-520）；真实 gen 目录产物名见 §3.4。
- **平台差异**：路径分隔符由 path 处理；tippecanoe 仅开发/上游命令（产品不依赖）。
- **验收测试映射**：P1-WP5 <code>commands-map-graph.test.ts</code>（command builder checks / tippecanoe-based commands）、<code>index.test.ts</code>（generator CLI entrypoint）、<code>path-helpers-empty-home.test.ts</code>。P3：TBD-MAP-020a..f。
- **依据**：GEN/index.ts:1-40；GEN/commands/map.ts:1-190；GEN/commands/graph.ts:1-140；GEN/commands/spritesheet.ts:1-95；LAUNCH:468-540。

### REQ-MAP-021 与 REQ-PARSER/REQ-GEN 的边界

- **行为**：明确三份需求文档的职责，避免重复/冲突。
- **归属**：
  - REQ-PARSER：.scs 容器/文件系统、SII 文本与二进制解析、cityhash/gdeflate、parser CLI 与 *_*.json 的生成语义（字段如何从游戏文件得出、单位原始含义）。
  - REQ-GEN（待建）：generator 内部算法（graph 生成细节、coalescing 之外的命令：achievements/contours/extra-labels/footprints/search/roundabouts/data-subset/villages/prefab-curves）、CLI 全部选项、tippecanoe 流程。
  - REQ-MAP（本文档）：被产品消费的产物 schema 契约（§3.2-§3.7）、server 端加载/瓦片/DLC/尺度行为、libs/map 数据契约。
- **边界冲突处理**：若同名字段在 REQ-PARSER 与本文件不一致，以 REQ-PARSER 的生成语义为准；generator 产物字段命名与可解析性以本文件 §3.3/§3.7 为准。
- **验收测试映射**：文档一致性检查（P2 评审）；交叉引用见 TRACEABILITY-MAP.md。
- **依据**：04-requirements/README.md §域划分；本文件 §0.2。

### REQ-MAP-022 server 启动加载顺序与 fatal 行为

- **行为**：server 进程启动（模块 import 顶层代码）时同步加载地图/图数据、构建瓦片索引，然后开始接 HTTP/WS；任一环节失败则进程退出，无部分可用状态。
- **输入/输出**：输入 HOME/map 下产物；输出内存 gm（GraphAndMapData）、routeContext、cities/companyNames/allStops、gj/cityLabels/tileIndex/城市包围盒。
- **顺序约束**（SB:191-607）：
  1. 读取路径/建 DATA_DIR：<code>fs.mkdirSync(DATA_DIR,{recursive:true})</code>（SB:71-72）。
  2. log 'loading map + graph data (takes a minute)...'，同步 <code>readGraphAndMapData(fromDir(MAP_DIR),'usa')</code>；然后构造 routeContext（nodeLUT=tsMapData.nodes、graph、enabledDlcGuards 先为 0..69 全集、map usa）与 routing 包装（SB:193-211）。
  3. DLC 检测（game.log）→ enabledGuards → 写回 routeContext → refreshUsableNodes（SB:213-266）。
  4. log 'map data ready in X s: N graph nodes, M service areas'（SB:273-275）。
  5. 读 parser/usa-countries.json（JSON.parse）→ countryByToken（SB:312-325）。
  6. 由 tsMapData 构造 cities/companyNames（SB:360-378）。
  7. 由 graphData.serviceAreas + nodes 构造 allStops，再 filter usableNodes 得 stops（SB:380-399）。
  8. 读 gen/usa-map.geojson 全文 JSON.parse → cityLabels（type='city'）（SB:401-412）。
  9. 构建瓦片索引（buildTileIndex，见 REQ-MAP-031）并计算城市包围盒；log 'tiles ready'（SB:478-577）。
  10. 注册 30s DLC 轮询、连接插件 WS、最后 HTTP listen（SB:581-646）。
- **边界与错误**：
  - 文件缺失/损坏/字段缺失/assert 失败 → 异常抛出到进程顶层（未捕获）→ 进程非 0 退出；launcher 视为启动失败并展示原因；无自动重建/无重试（重建由 launcher 的地图阶段负责）。
  - libs/io readMapData 对缺失 JSON 直接 process.exit(1)（REQ-CLEANUP-MAP-007）。
  - roundabouts 文件缺失可回退为空数据（SB/readGraphAndMapData:52-62），不致命。
  - 读图期间期间 HTTP 未监听（启动耗时可达数十秒，日志有耗时）。
- **公式/常量**：启动日志文本固定（'loading map + graph data (takes a minute)...'、'map data ready in X s: …'、'tiles: …'、'tiles ready'）。
- **样例**：本机真实数据启动日志：'map data ready in X s: 66656 graph nodes, 571 service areas'。
- **平台差异**：路径差异（REQ-PLAT）。
- **验收测试映射**：P1-WP7 <code>tests/server/harness.ts</code>（以 fixture 目录注入并启动）、<code>bootstrap-defaults.test.ts</code>、<code>routing.test.ts</code>（plans a route over the real map）。P3：TBD-MAP-022a（正常顺序/日志）、022b（缺文件 fatal）、022c（roundabouts 回退）。
- **依据**：SB:54-72,191-275,309-412,478-646；LIO/mapped-data.ts:141-160,586-609。

### REQ-MAP-023 输入 JSON 清单、字段用途与节点裁剪

- **行为**：server 只读取产品生成器产出的 parser JSON 子集；读取时会裁剪与地图无关的节点并做 bigint 转换。
- **输入/输出**：见 §3.5 表格（13 个 mapDataKeys + graph + 可选 roundabouts + countries 直读）。
- **边界与错误/规则**：
  - readMapData(source=fromDir(MAP_DIR), map='usa', {includeHiddenRoadsAndPrefabs:false, mapDataKeys:graphMapDataKeys})；缺失任一必需文件 → 错误日志 + process.exit(1)。
  - 节点裁剪：读完所有 key 后，nodes 只保留被 roads/prefabs/ferries/signs/companies/pois/等引用的节点（日志 'preserved R/T (P%) nodes'，LIO/mapped-data.ts:544-575）。
  - companies 过滤：linked prefab 不在 prefabs 集合时删除该 company（并删其 node，LIO/mapped-data.ts:528-545）。
  - graph 文件：readGraphData 把 graph/serviceAreas entries 转 Map、facilities 转 Set、*Uid/uid 转 bigint；graph 缺节点被跳过（REQ-MAP-022）。
  - graphNodeRTree 由 graphData.graph 的 key 构建（不是全部 nodes）。
- **公式/常量**：节点裁剪比例 = referencedNodeUids.size / totalNodes（仅日志）。
- **样例**：真实：parser 24 个 JSON；graph 66,656 节点；serviceAreas 571。
- **平台差异**：无。
- **验收测试映射**：P1-WP3 <code>wp3-graph-and-map.test.ts</code>（合成 FileSource 驱动 readGraphAndMapData，覆盖装载/sign/poi/roundabout 回退）；P1-WP7 routing.test.ts（真实 fixture 加载）。P3：TBD-MAP-023a..e。
- **依据**：SB:195；NAV-INFRA/lookups/graph-and-map.ts:42-62；LIO/mapped-data.ts:141-575；LIO/graph-data.ts:18-70。

### REQ-MAP-024 运行时 cities/companies/countries 映射

- **行为**：把地图数据转成 server 运行时查找表，供搜索/时区/建议使用。
- **输入/输出**：
  - cities: Map<token,{name,state=countryToken,x,y,dlcGuard?}>（SB:361-372）。
  - companyNames: Map<token,name>（来自 companyDefs；companyDefs 缺失/异常时为 empty map，读取用可选链，SB:373-378）。
  - countries: 从 parser/usa-countries.json 直读的数组 + countryByToken: Map<token,Country>（SB:312-325）。
- **边界与错误**：
  - countries 文件缺失/损坏 → 启动 fatal（直接 JSON.parse，无 catch）。
  - city 无坐标/state 缺失 → 原样使用（可能 undefined）；tzAt 用最近 city 的 state 查 countryByToken，未命中回退 BASE_TZ_MIN。
  - companyDefs 缺失 → companyNames 为空 → /api/search 公司名回退 token。
- **公式/常量**：city.state=countryToken；dlcGuard 可选。
- **样例**：Bakersfield {token:'bakersfield',name:'Bakersfield',state:'california',x:-104889.921875,y:7188.1484375,dlcGuard:0}；companyDefs[token].name='…'。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 http-routes（cities/search 用例）、suggestions（company 名相关）。P3：TBD-MAP-024a..c。
- **依据**：SB:309-399；LIO/mapped-data.ts:141-560。

### REQ-MAP-025 服务区 stops 索引

- **行为**：把 graphData.serviceAreas 转为停靠点列表，供导航建议/休息计划（REQ-NAV-036）使用。
- **输入/输出**：allStops: [{nodeUid,facilities:Set<string>,x,y,description}]（SB:380-398）；stops = allStops.filter(usableNodes.has(nodeUid))（SB:399）。
- **边界与错误**：serviceArea 对应节点不在 tsMapData.nodes 中 → 该条被跳过（if n）；facilities 由 Set 强转（JSON 读入时已是 Set）；description 空串保留。
- **公式/常量**：见 REQ-MAP-018（facilities/description 生成语义）；usableNodes 见 REQ-MAP-027。
- **样例**：真实 571 个 serviceAreas → allStops 571（假设节点齐全）；样例节点 4c57579c9d460012 facilities ['weigh_station_ico']。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 suggestions/driving 测试（ft 服务区/停车）；P1-WP5 graph-synthetic（生成侧）。P3：TBD-MAP-025a/b。
- **依据**：SB:380-399；REQ-MAP-018。

### REQ-MAP-026 DLC mounted 检测与 guard 集合计算

- **行为**：从 game.log.txt 判断真正 mounted 的地图 DLC，计算每个地图元素 dlcGuard 是否可用。
- **输入/输出**：GAME_LOG；readMountedMapDlcs() → string[]|null（如 ['dlc_nm.scs','dlc_tx.scs']）；guardsFor(files) → Set<guard>。
- **边界与错误/规则**：
  - 解析正则：<code>/\[fs\] device .*?\/(dlc_[a-z0-9_]+\.scs) mounted/g</code>，去重、排序；过滤掉不在 AtsScsSourceToDlcGuard 中或 guard===0 的文件（base_map 不算“已购州”）；无任何 mounted 行 → null（日志未完成启动，保留上一次状态）（SB:222-243）。
  - stat/read 失败 → null（保持旧状态）。
  - guardsFor：files 为 null 或 settings.mapDlc==='all' → ALL_GUARDS（0..69 全部）；否则 owned=各文件映射 guard 的 DLC 集合并集；out=所有“DLC 集合 ⊆ owned”的 guard（空集合 guard 0 与 58..69 恒包含）（SB:244-253）。
  - 启动时：ownedMapDlcs=readMountedMapDlcs()；enabledGuards=guardsFor(...)；routeContext.enabledDlcGuards=enabledGuards；guardOk(g)=typeof g!=='number'||enabledGuards.has(g)；日志 'map DLCs mounted by the game: …; K/70 guards enabled'（SB:254-271）。
- **公式/常量**：ALL_GUARDS={0..69}（70）；ATS SCS→guard 映射见 §2.2。
- **样例**：mounted=['dlc_tx.scs'] → owned={Texas}；启用 guards={0,20}∪{58..69}=14 个；mounted=null → 70 个（显示全部）；mapDlc='all' → 70 个。
- **平台差异**：无（game.log 由插件/游戏写）。
- **验收测试映射**：P1-WP7 <code>tests/server/dlc-timers.test.ts</code>（detects the mounted map DLCs from the game log）。P3：TBD-MAP-026a..f。
- **依据**：SB:213-275；LM/constants.ts:100-249。

### REQ-MAP-027 usableNodes 规则与刷新

- **行为**：判定 graph 节点是否“可到达”（只统计已购州内的路网）。
- **输入/输出**：usableNodes: Set<bigint>；refreshUsableNodes() 重建。
- **边界与错误/规则**：节点可用 ⇔ 其 forward 或 backward 邻居中至少一条边的 dlcGuard ∈ enabledGuards（SB:258-266）；enabledGuards 改变时必须调用 refresh（applyOwnedDlcs 内）。
- **公式/常量**：见上。
- **样例**：owned 仅 Texas 时，某节点全部边 guard=31（Kansas+Oklahoma）→ 不可用；若有一条边 guard=20 → 可用。
- **用途**：/api/search 公司过滤、stops 过滤、nodeForLngLat 路由端点 predicate（SB:721-728）。
- **验收测试映射**：P1-WP7 dlc-timers/http-routes。P3：TBD-MAP-027a/b。
- **依据**：SB:258-271,399,721-728。

### REQ-MAP-028 mapDlc=owned/all 切换

- **行为**：用户设置“只显示已拥有州”或“全部州”；切换时重建地图/路由数据并持久化。
- **输入/输出**：settings.mapDlc: 'owned'|'all'（默认 'owned'）；PUT /api/settings {…mapDlc}；GET /api/mapdlc → {owned:string[], detected:boolean, mode:'owned'|'all'}。
- **边界与错误**：
  - 设置合并：mergeDeep(DEFAULT_SETTINGS, body) → settings；写 settings.json；broadcast {type:'settings',settings}；若 mapDlc 变化 → applyOwnedDlcs()（SB:2562-2570）。
  - guardsFor 在 'all' 模式忽略 game.log，直接返回全部 guard。
  - ownedStateNames()：mounted 文件列表去前缀 'dlc_' 与后缀 '.scs' 后大写（dlc_tx.scs→'TX'）；detected=(ownedMapDlcs!=null)。
  - 无 game.log 时 'owned' 模式实际显示全部（日志 'unknown (no game log), showing all'）。
- **公式/常量**：默认 owned；ownedStateNames 变换规则。
- **样例**：mounted=['dlc_nm.scs','dlc_tx.scs'] → GET /api/mapdlc → {owned:['NM','TX'],detected:true,mode:'owned'}；PUT settings {mapDlc:'all'} → 重建后 mode:'all'、所有州可见。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 <code>http-routes.test.ts</code>（reads and deep-merges settings, rebuilds owned DLCs on mode change）、<code>dlc-timers.test.ts</code>（switches between "owned" and "all" map modes and rebuilds tiles）。P3：TBD-MAP-028a..d。
- **依据**：SB:244-271,2562-2577,594-607。

### REQ-MAP-029 DLC 热更新定时器

- **行为**：运行中周期性检测 game.log 变化（玩家买了新州/移除 DLC），重建地图与路由并通知全部客户端。
- **输入/输出**：setInterval(30s)；读取 game log mtime + mounted 列表；触发 applyOwnedDlcs()。
- **边界与错误/规则**：
  - 每 30s：stat GAME_LOG 失败 → return；mtime 未变 → return；readMountedMapDlcs() 为 null → return（保持旧数据）；与当前 ownedMapDlcs JSON 相同 → return；否则更新并 applyOwnedDlcs（SB:581-593）。
  - applyOwnedDlcs 顺序：enabledGuards=guardsFor → routeContext.enabledDlcGuards → refreshUsableNodes → stops 重新过滤 → tileIndex=buildTileIndex() → tileCache.clear() → TILE_ETAG 更新 → log 'owned map DLCs: … (owned|all); map + routing rebuilt' → broadcast {type:'mapdata'} → replan()（SB:594-607）。
  - 风险：applyOwnedDlcs 内任何异常（如瓦片重建失败）在 setInterval 回调中抛出 → 未捕获异常导致进程退出；无 try/catch（见 REQ-CLEANUP-MAP-008 / 风险）。
- **公式/常量**：轮询间隔 30000ms；mtime 判定；JSON 比较。
- **样例**：运行中游戏安装 Texas → 最迟约 30s 后 /api/cities 与瓦片出现 Texas，/api/mapdlc owned 含 TX，已在线的仪表盘收到 mapdata 并重载地图；DLC 文件被删除同理。
- **平台差异**：无（路径经 GAME_DOCS）。
- **验收测试映射**：P1-WP7 <code>dlc-timers.test.ts</code>（re-reads the game log every 30 s and rebuilds when the mounted DLCs change）。P3：TBD-MAP-029a..d。
- **依据**：SB:581-607,213-271。

### REQ-MAP-030 mapdata WS 通知与客户端重载

- **行为**：地图数据（DLC 集合）变化时通知仪表盘重新拉取瓦片/城市标签。
- **输入/输出**：WS 广播 {type:'mapdata'}（无其它字段）；客户端收到后重载。
- **边界与错误**：仅广播给当前已连接客户端（clients 集合，readyState=OPEN）；新连接客户端通过 /api/mapdlc 与常规状态获知当前数据；客户端重载失败（如网络抖动）不影响服务端；无 ack/重试。
- **公式/常量**：消息仅 {type:'mapdata'}（SB:605）。
- **样例**：客户端 WS 收到 {"type":"mapdata"} → 保存 center/zoom/bearing/pitch → map.setStyle(mapStyle(currentNight)) → style.load 后 jumpTo 恢复 → loadCityLabels() 重新 GET /api/cities → toast 'Map updated for your states'（AJ:288-300）。
- **平台差异**：浏览器无关；震动/语音无。
- **P0-008 边界（评审分类）**：本条 mapdata 消息仅有 {type:'mapdata'}，不承载 state 快照字段；state 快照字段（game/paused/truck 存在性）权威属 REQ-UIAPI/REQ-TEL，REQ-MAP 不定义（ADR-017 修订不涉及）。
- **验收测试映射**：P1-WP7（state/事件消息广播）、P1-WP8 <code>tests/web</code>（消息处理）；P3：TBD-MAP-030a/b。
- **依据**：SB:2287-2295,594-607；AJ:288-300,1183。

### REQ-MAP-031 tile 索引构建与过滤

- **行为**：启动/重建时把 GeoJSON 按 layer 分类并过滤（hidden、未拥有 DLC），生成 5 个 geojson-vt 索引。
- **输入/输出**：gj.features → {areas: vt, roads: vt, roadsSimple: vt(merged), roadsFar: vt(merged), pois: vt}。
- **边界与错误/规则**：
  - 逐 feature：properties.hidden===true → 跳过（不计数）；guardOk(properties.dlcGuard) 为假 → skipped++ 跳过；type=mapArea|prefab → areas；type=road → 先注入 properties.w=roadWidthMapM(props) 再入 roads；type=ferry → roads；type=poi|traffic → pois；其他（city/country/exit/debug/divider）忽略。
  - roads 与 merged（mergeRoadPieces）分别建立 roads / roadsSimple(tol2) / roadsFar(tol3)；areas/pois 用 tol3。
  - 日志 'tiles: {原始道路数} road pieces → {合并后} lines; {skipped} items of unowned states left out'。
- **公式/常量**：见 §2.3；w 计算见 REQ-MAP-047。
- **样例**：真实数据 44,139 条 road feature（含隐藏已过滤）→ mergeRoadPieces 后行数减少（日志输出）；未拥有州时 skipped 计数大于 0。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 <code>http-routes.test.ts</code>（tiles 200/204；DLC 过滤间接）。P3：TBD-MAP-031a..d。
- **依据**：SB:477-514。

### REQ-MAP-032 mergeRoadPieces（服务端道路合并）规则

- **行为**：在服务端把首尾相接的道路片段合并成更长 LineString（低 zoom 简化不丢路）。
- **输入/输出**：LineFeature[] → LineFeature[]（仅 LineString；非 LineString 被跳过）。
- **边界与错误/规则**：
  - 分组 key = type|class|secret，其中 class = roadType==='freeway'?'freeway':'other'（local 与 divided 同类，允许链断裂处混合）。
  - 端点 key = (lng.toFixed(5), lat.toFixed(5))；建立端点→片段索引。
  - 对每个未使用片段：以当前末端精确 key 找未使用片段，取正确方向追加，循环；然后反转整条链再向前延伸一次。
  - 输出 feature properties 取 group[i]（循环下标 i 对应的片段）的 properties（见 REQ-BUG-MAP-CAND-001）。
  - 输入顺序/输出顺序不保证与输入相同；不修改输入。
- **公式/常量**：坐标保留 5 位小数作为端点相等判定（≈1 米级）；class 分组实现见 SB:422-468。
- **样例**：两条首尾相接的城市道路（同 type/secret/class）→ 1 条 LineString；freeway 与 local 不合并；endpoint 差 1e-6 度（<5 位小数）视为相接。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 http-routes tiles 用例（间接，无独立用例）。P3：TBD-MAP-032a..e。
- **依据**：SB:414-468,498-512。

### REQ-MAP-033 geojson-vt 参数

- **行为**：服务端用 geojson-vt 建 tile index，参数是性能/体积契约。
- **输入/输出**：FeatureCollection + tolerance → VT index（getTile(z,x,y) → tile 或 null）。
- **边界与错误/规则**：固定配置 {maxZoom:15, indexMaxZoom:4, tolerance, buffer:64}；tolerance：areas=3、roads=3、roadsSimple(merged)=2、roadsFar(merged)=3；索引在内存，重建即替换。
- **公式/常量**：见 §2.3；maxZoom=15（更小 zoom 的瓦片由简化索引生成，>15 查询不再有索引内容）。
- **样例**：z=14 请求命中 index；z=16 请求 geojson-vt 返回 null/空 → 204（由 REQ-MAP-037 处理）；z5 道路覆盖 98%、z6+ 100%（KPI 注释）。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 tiles 用例（间接）。P3：TBD-MAP-033a/b。
- **依据**：SB:469-475,498-512。

### REQ-MAP-034 zoom→layer 计划

- **行为**：按 zoom 决定瓦片包含哪些 layer，是客户端地图内容契约（哪些 zoom 有 area/poi）。
- **输入/输出**：z → plan[]；tile 对象 {layerName: tileData}。
- **边界与错误/规则**（SB:525-548）：
  - z<4：[roadsFar→'roads']。
  - 4≤z<5：roadsFar + pois。
  - 5≤z<8：roadsSimple + pois。
  - 8≤z<10：areas + roadsSimple + pois。
  - z≥10：areas + roads + pois。
  - 所有选中的 index.getTile 均无数据 → 返回 null（→204）。
- **公式/常量**：阈值 4/5/8/10 为整数 zoom。
- **样例**：z3 瓦片只含 roads；z9 含 areas+roads+pois（roads 为简化版）；z10 含完整 roads。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 tiles 用例（间接）。P3：TBD-MAP-034a..e。
- **依据**：SB:517-562。

### REQ-MAP-035 vt-pbf 编码

- **行为**：把 geojson-vt tile 对象编码成 Mapbox Vector Tile（protobuf）字节。
- **输入/输出**：tile 对象 → Buffer（vtpbf.fromGeojsonVt(tile, {version:2})）；空 tile（无 layer）→ 不编码，返回 null。
- **边界与错误**：编码异常向上抛（由 HTTP 外层 catch → 500）；layer 名沿用 tile 对象 key（areas/roads/pois）；属性值类型由 geojson-vt 决定（string/number/bool）。
- **公式/常量**：vt-pbf version 2；Content-Type 由 HTTP 层设置 application/x-protobuf（REQ-MAP-037）。
- **样例**：z10 瓦片解码后含 layers 'areas','roads','pois'；z3 只含 'roads'。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 http-routes tiles（200 返回非空 pbf）。P3：TBD-MAP-035a/b。
- **依据**：SB:549-561；SB:2496-2516。

### REQ-MAP-036 tile 缓存与 ETag

- **行为**：进程内缓存已生成的瓦片字节，并用 ETag 支持浏览器 304 重验证。
- **输入/输出**：getTile(z,x,y) → Buffer|null；tileCache: Map<'z/x/y',Buffer>；TILE_ETAG 字符串。
- **边界与错误/规则**：
  - 命中缓存直接返回；未命中生成后若 cache.size>4000 先 clear 再 set（SB:515-561）。
  - TILE_ETAG = "tiles-"+Date.now()（启动时与每次 applyOwnedDlcs 重建时更新；每次变化的精度为毫秒）（SB:516,601）。
  - 同一 ETag 时 HTTP 304（REQ-MAP-037）；缓存无 TTL/LRU 精细淘汰，仅整体清空。
- **公式/常量**：cache 上限 4000；ETag 形态 "tiles-<epochMs>"。
- **样例**：请求 /tiles/10/238/391.pbf → 第一次 200 + ETag；带 If-None-Match 再请求 → 304（无 body）；服务重启或 DLC 变化 → ETag 变，下一次 200 新瓦片。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 http-routes（serves vector tiles, revalidates them and answers 204 for empty tiles）。P3：TBD-MAP-036a..c。
- **依据**：SB:515-561,601,2496-2516。

### REQ-MAP-037 /tiles HTTP 契约（200/304/204/错误）

- **行为**：为 MapLibre 提供 PBF 瓦片。
- **输入/输出**：GET /tiles/{z}/{x}/{y}.pbf（z/x/y 为十进制数字）。
- **边界与错误/规则**（SB:2496-2516，路由最先匹配）：
  - If-None-Match 请求头与当前 TILE_ETAG 字符串相等 → 304，响应头 ETag: TILE_ETAG，空 body。
  - getTile 返回 null（该 zoom/layer 无数据）→ 204，空 body，无 Content-Type。
  - 有数据 → 200，headers：Content-Type: application/x-protobuf、Cache-Control: no-cache、ETag: TILE_ETAG；body=PBF 字节。
  - 路径不匹配（非 .pbf、非数字、多了路径段）→ 落到静态文件处理（大概率 404 'not found'）。
  - getTile/编码抛异常 → 外层 try/catch → 500 JSON {error:'server error'}（SB:2734-2737）。
- **公式/常量**：regex /^\/tiles\/(\d+)\/(\d+)\/(\d+)\.pbf$/；headers 如上。
- **样例**：GET /tiles/6/14/24.pbf → 200 + ETag；带 If-None-Match: "tiles-1700000000000"（与当前不同）→ 200；匹配 → 304；海洋区域无数据 → 204；/tiles/6/14/24.pbf/ → 404。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 http-routes 用例。P3：TBD-MAP-037a..f。
- **依据**：SB:2496-2516,2734-2737；AJ:231。

### REQ-MAP-038 tile 坐标、overzoom 与越界

- **行为**：定义 z/x/y 与经纬度换算（slippy），以及超出索引 zoom 时的行为。
- **输入/输出**：经纬度→tile：x=floor((lng+180)/360·2^z)，y=floor((1-ln(tan(φ)+sec(φ))/π)/2·2^z)，φ=lat·π/180；z∈[0,15] 有索引内容。
- **边界与错误/规则**：
  - 客户端 source maxzoom=15、地图 maxZoom=18 → z>15 由 MapLibre overzoom 复用 z15 瓦片（不请求 z16+）。
  - 直接请求 z>15 → geojson-vt 无索引内容 → null → 204（若实现抛错则 500，P3 需用真实请求固定该行为）。
  - x/y 超出 [0,2^z) → 视 geojson-vt 行为：无内容→204；异常→500。
  - Web Mercator 有效纬度约 ±85.0511°；超出范围坐标不应出现在数据中（地图数据只覆盖美国）。
- **公式/常量**：slippy 公式；样例（-96,39）：z4→3/6、z6→14/24、z10→238/391、z14→3822/6261。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 tiles 用例（204 边界间接）；建议 P3 增加越界/overzoom 用例。P3：TBD-MAP-038a..d。
- **依据**：AJ:231,253-261；SB:469-475,517-562；MapLibre/Web 标准。

### REQ-MAP-039 MapLibre/sprites/静态资源 HTTP 契约

- **行为**：提供 MapLibre 运行库、sprite 图像、Web 静态文件。
- **输入/输出**：GET /maplibre/<file>、/sprites.json、/sprites.png、/sprites@2x.json、/sprites@2x.png、以及 Web 静态文件（/、/connect 及任意相对路径）。
- **边界与错误/规则**（SB:2406-2427,2721-2733）：
  - /maplibre/*：取 path.basename(p)，拼到 MAPLIBRE_DIR（node_modules/maplibre-gl/dist 或 CODRIVER_MAPLIBRE_DIR）；找不到 → 404 'not found'。
  - /sprites(@2x)?.(json|png)：拼到 HOME/map/sprites（p.slice(1)）；找不到 → 404。
  - 静态 Web：'/'→index.html、'/connect'→connect.html、其他 p.slice(1)；若相对路径含 '..' → 403（空 body）；读文件失败 → 404。
  - MIME 表见 §2.5；所有静态响应加 Cache-Control: no-cache。
  - 上述外的未知路径同样走静态文件 → 404。
  - 静态读取异常由外层 catch → 500 JSON（写失败路径有测试）。
- **公式/常量**：MIME 表、Cache-Control、403 规则。
- **样例**：GET /maplibre/maplibre-gl.js → 200 text/javascript；GET /sprites.json → 200 application/json（内容=sprites 坐标表）；GET /../etc/passwd → 403；GET /nope.js → 404 'not found'。
- **平台差异**：路径分隔符由 path；Windows 上 URL 使用 /。
- **验收测试映射**：P1-WP7 http-routes（serves MapLibre, sprites and static web assets；rejects path traversal；keeps the whole API alive after a write failure）。P3：TBD-MAP-039a..e。
- **依据**：SB:54-63,2406-2435,2721-2733。

### REQ-MAP-040 MapLibre style 契约（客户端依赖）

- **行为**：Web 客户端以固定 URL/字段消费服务端瓦片与 sprites；该 style 的契约面是 P4 必须保持的（D2：Web UI 保留静态资产）。
- **输入/输出**：style 对象（version 8）→ MapLibre 请求 /tiles/{z}/{x}/{y}.pbf 与 /sprites*。
- **边界与错误/规则**（AJ:200-268）：
  - style.version=8；sprite=origin+'/sprites'；source game={type:'vector', tiles:[origin+'/tiles/{z}/{x}/{y}.pbf'], minzoom:0, maxzoom:15}；source route=geojson（本地）。
  - layers：background(land)、mapAreas(source-layer areas, filter type=mapArea 且非 secret)、prefabs(areas,filter prefab 且非 secret)、roads-case/roads(roads,filter type=road 且非 secret)、ferries(roads,filter type=ferry)、route(-casing/route)、road-shields(pois,poiType=road)、company-icons(pois,poiType=company)、facility-icons(pois,poiType=facility)。
  - 道路宽度：paint 用 w（coalesce 缺省 300 地图米）× M2PX(z)；z<10 有 match 最小像素宽度；area 颜色按 color 0..8 匹配 9 色数组。
  - 无 glyphs/text 图层（城市名由 HTML marker 从 /api/cities 渲染）；attribution 关闭；地图参数 minZoom 3、maxZoom 18、默认 center [-119,35.4]、zoom 6、maxPitch 60。
  - 地图主题：light/dark 两套颜色在 mapStyle(mode) 内定义（REQ-WEB）。
- **公式/常量**：M2PX=2^z/62500；ROUTE_M=135；default center/zoom/pitch 如上。
- **样例**：z=10、freeway：roadWidth = max(3.2, trueW(10))；trueW(10)=w·(2^10/62500)=w·0.016384，w=356 → 5.83px。
- **平台差异**：无（浏览器）。
- **验收测试映射**：P1-WP8 Web 测试（map style/渲染/消息处理）；P1-WP7 tiles/sprites 契约用例（服务端侧）。P3：TBD-MAP-040a..f。
- **依据**：AJ:200-268；SB:2496-2516,2721-2725。

### REQ-MAP-041 瓦片属性集合契约

- **行为**：定义瓦片 feature 中客户端依赖的属性名；服务端当前透传 GeoJSON 全属性。
- **输入/输出**：tile feature properties → 客户端 style/filter。
- **边界与错误/规则**：客户端必需属性：type、roadType、secret、w（road 由 server 注入）、poiType、sprite、name、scaleRank、capital、color、zIndex、dlcGuard（供调试/过滤）；hidden 在 server 已过滤；其余属性（lookToken/startNodeUid/endNodeUid/offset/lanes/shoulders/poiName/prefabUid 等）当前也进入 tile，但 P3 可裁剪（不得移除必需集合）。生成器 tippecanoe 路径的 minAttrs 列表仅约束那条路径（产品不使用）。
- **公式/常量**：见 §3.7；tile KPI ≤300KB（REQ-MAP-033）。
- **样例**：road tile feature 含 {type:'road',roadType:'divided',w:178,secret:false}；poi → {type:'poi',poiType:'facility',sprite:'gas_ico',...}。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 tiles 用例（存在性），属性级由 P3 补。P3：TBD-MAP-041a..c。
- **依据**：SB:477-514；AJ:219-250；GEN/commands/map.ts:150-190。

### REQ-MAP-042 /api/meta

- **行为**：返回地图投影/尺寸元数据与（由城市点计算的）显示包围盒。
- **输入/输出**：GET /api/meta → 200 JSON {bounds:[minLng,minLat,maxLng,maxLat], mapMPerGameM:number, laneM:number}。
- **边界与错误/规则**：
  - bounds 在启动时用 city feature（geojson）的 Point 坐标计算 min/max（SB:563-576）；无 city feature 时初值保留 [180,90,-180,-90]。
  - mapMPerGameM=MAP_M_PER_GAME_M（legacy 实测平均样例，**非单位定义**；单位链见 REQ-MAP-046）；laneM=LANE_M=4.5（game unit，非米）。
  - 无参数、无错误分支；响应无缓存头（json() 直接写）。
- **公式/常量**：见 §2.1/§2.4；bounds 语义=“城市标签点集的包围盒”，不是整张地图范围（含未拥有州；见 REQ-CLEANUP-MAP-003）。
- **样例**：真实数据 → {bounds:[-124.24982285020772,31.398835111237997,-109.17129061537193,41.997786426640666], mapMPerGameM:19.75531804889954（legacy 样例）, laneM:4.5}。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 <code>http-routes.test.ts</code>（serves /api/meta and /api/connect）。P3：TBD-MAP-042a..c。
- **依据**：SB:563-577,2491-2523；AJ:112（客户端同样使用 78271.517 而不是本值，见未决问题）。

### REQ-MAP-043 /api/cities

- **行为**：返回有图标的城市标签列表（前端 HTML marker）。
- **输入/输出**：GET /api/cities → 200 JSON 数组 [{name, rank, capital, lngLat}]。
- **边界与错误/规则**：
  - 数据源 = GeoJSON 中 type='city' 的 feature（非 parser cities）。
  - 过滤：guardOk(f.properties.dlcGuard) 为真（未拥有州的城市不返回）。
  - 映射：rank = scaleRank ?? 5；capital = capital ?? 0；lngLat = geometry.coordinates（[lng,lat]）。
  - 无参数/无错误分支；dlcGuard 可选（无 guard 视为可用）。
- **公式/常量**：rank 缺省 5、capital 缺省 0。
- **样例**：真实 Bakersfield → {name:'Bakersfield',rank:6,capital:0,lngLat:[-118.91073842341727,35.286246594037905]}。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 http-routes（serves cities and search with favourites first）。P3：TBD-MAP-043a..c。
- **依据**：SB:2548-2561,409-412；AJ:276-290。

### REQ-MAP-044 /api/search（地图本地搜索）

- **行为**：在进程内地图数据上做简单子串搜索（城市/公司/收藏夹），不走向量/远程服务。
- **输入/输出**：GET /api/search?q=<text> → 200 JSON [{kind:'city'|'company'|'favourite', name, detail, lngLat}]。
- **边界与错误/规则**（SB:2447-2482）：
  - q.trim().toLowerCase()；q.length<2 → []。
  - 城市：cities 中 guardOk(dlcGuard) 且 name.toLowerCase().includes(q) → {kind:'city',name,detail:state(=countryToken),lngLat:toLngLat(x,y)}。
  - 公司：tsMapData.companies 中 usableNodes.has(nodeUid) 且（name 或 'name city' 小写包含 q），name=companyNames.get(token) ?? token，detail=city?.name ?? cityToken，lngLat=toLngLat(c.x,c.y)；当输出已 >60 时 break。
  - 收藏夹：name 包含 q → unshift {kind:'favourite',name,detail:'Favourite',lngLat}。
  - 返回 out.slice(0,40)（收藏夹因此优先于城市/公司）。
- **公式/常量**：最小查询长度 2；公司截断阈值 60；最终 40 条上限。
- **样例**：q='bak' → 城市 Bakersfield；q='tx' → 若干公司（若已拥有 TX）；收藏夹名含 q → 排第一。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 http-routes（serves cities and search with favourites first）。P3：TBD-MAP-044a..e。
- **依据**：SB:2447-2482,2613-2614。

### REQ-MAP-045 /api/mapdlc

- **行为**：返回已购地图 DLC 与当前模式（见 REQ-MAP-028 的数据契约）。
- **输入/输出**：GET /api/mapdlc → 200 JSON {owned:string[], detected:boolean, mode:'owned'|'all'}。
- **边界与错误/规则**：owned=ownedStateNames()（mounted 文件名→大写州码）；detected=(ownedMapDlcs!=null)；mode=settings.mapDlc。无查询参数/无错误分支。
- **公式/常量**：见 REQ-MAP-028。
- **样例**：{owned:['NM','TX'],detected:true,mode:'owned'}；无 game.log → {owned:[],detected:false,mode:'owned'}（此时实际显示全部）。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 http-routes（reads and deep-merges settings, rebuilds owned DLCs on mode change）、dlc-timers（switches modes）。P3：TBD-MAP-045a..c。
- **依据**：SB:2562-2577,267-271。

### REQ-MAP-046 单位链换算（game unit → map metre → physical metre；legacy MAP_M_PER_GAME_M 仅样例）

- **行为**：地图/导航域唯一单位链：game unit →（LCC 投影）→ map metre = physical metre；MAP_SCALE 仅作显示倍率。启动时另计算 legacy 平均尺度 MAP_M_PER_GAME_M，仅用于 /api/meta 兼容与道路宽度显示。
- **输入/输出**：投影参数 → 每轴 map metres per game unit（东 19.6470、北 19.6884）；legacy 平均 19.75531804889954（number，样例）。
- **边界与错误/规则**（ADR-017）：
  - 单位链定义：metres = units × mapFactor × lengthOfDegree；ATS 东向系数 0.000176689948、北向 0.00017706234（负号仅表示游戏 Z 轴与北向相反）；lengthOfDegree=6,370,997·π/180≈111,194.874。
  - physical metre = map metre（投影后真实世界米）；世界相对现实压缩约 1:20 是设计比例，不是单位换算；禁止“1 game unit≈1/20 physical m”的反向表述。
  - MAP_SCALE=20 只用于物理米→游戏世界里程/ETA 的标称显示（REQ-MAP-048），不是坐标系数。
  - legacy MAP_M_PER_GAME_M（SB:281-288）= 启动时对 [0,0]→[1000,0] 投影后求 haversine 平均；**仅样例/兼容**，不构成单位定义；P4 API 文档需标注 legacy sample。
- **公式/常量**：east = 0.000176689948×111194.874 ≈ 19.6470 m/unit；north = 0.00017706234×111194.874 ≈ 19.6884 m/unit；legacy = haversine(toLngLat(0,0),toLngLat(1000,0))/1000 ≈ 19.75531804889954（样例）。
- **样例**：1000 game units 东向 → 19,647.0 map m（=physical m）；北向 → 19,688.4 m；legacy 样例 19,755.318 m（仅对照，不作定义）；1 game mile（显示）=1609.344 physical m。
- **平台差异**：无（数据驱动；ETS2 用各自 mapFactor）。
- **验收测试映射**：P1-WP2 <code>projections.test.ts</code>（投影；P0-001/002 回归）；P1-WP7 http-routes（/api/meta legacy 值）。P3：TBD-MAP-046a（每轴系数/样例）、046b（legacy 值仅样例语义）。
- **依据**：LM/projections.ts:7-46；SB:277-288,2518-2523；ADR-017。

### REQ-MAP-047 roadWidthMapM 与 LANE_M（道路宽度）

- **行为**：由道路属性计算“显示用道路宽度”，注入 tile 的 w 属性；客户端据此绘制道路宽度（legacy 平均尺度，显示口径，不是几何单位换算）。
- **输入/输出**：geojson road feature properties → 整数 w（显示用地图米）。
- **边界与错误/规则**（SB:289-307；ADR-017）：
  - lanes = max(0,leftLanes)+max(0,rightLanes)；若 0 → 按 roadType fallback（freeway→4、divided→4、local→2、其他→2）。
  - gameUnits = lanes×LANE_M + max(0,offset) + 0.5×(max(0,shoulderSpaceLeft)+max(0,shoulderSpaceRight))；LANE_M=4.5 为 **game unit**（历史注释“game metres”应读作 game unit，不是米）。
  - w = round(gameUnits × MAP_M_PER_GAME_M(legacy 19.7553 样例))：仅为显示宽度；**不得**用于单位链/几何换算（ADR-017）。
  - 仅在对 road feature 建 tile 索引时注入（不写回 geojson 文件）。
- **公式/常量**：LANE_M=4.5 game unit；w 使用 legacy MAP_M_PER_GAME_M≈19.7553（样例/兼容，非单位定义）；取整为四舍五入整数。
- **样例**（legacy 显示尺度）：freeway 无 lane 数据 → 4 车道 → round(18×19.7553)=356；local 无 lane → 2 车道 → 178；2+2 车道 → 356；真实 local（1+1、shoulders 3.2/3.2）→ round((9+3.2)×19.7553)=241；真实 divided 拆分线（0+2、shoulders 0.5/3.2）→ 214。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 tiles 用例（tile 中 w 存在，属性级由 P3 补）。P3：TBD-MAP-047a..d。
- **依据**：SB:289-307,494。

### REQ-MAP-048 MAP_SCALE 与显示单位换算（标称显示口径）

- **行为**：把物理米（=map metre）/真实秒显示为游戏世界里程/游戏分钟（game miles / 游戏 ETA）；MAP_SCALE=20 是标称比例，不是坐标或单位换算。
- **输入/输出**：物理米 → 游戏世界显示米 → 游戏英里（显示）；真实秒 → 游戏秒（显示）。
- **边界与错误/规则**（SB:65-69,980,1208-1209,2318-2324；ADR-017）：
  - 单位链：存储/算法单位=物理米（=map metre）、duration/eta=真实秒；MAP_SCALE 仅用于显示，不得用于几何/坐标换算。
  - 显示：物理米×20=游戏世界显示米；游戏英里（显示）=物理米×20/1609.344。
  - WS 显示字段：state.nav.remaining=物理米×20（显示游戏米）、eta=真实秒×20（显示游戏秒）；routeForClient.distance=物理米×20、duration=真实秒×20（显示）。
  - 语音距离与转弯倒计时用物理米（=map metre，REQ-NAV-038）；ETA 计划用游戏分钟（REQ-NAV-033）；游戏时钟约 20x 真实时间（CITY_TIME_SCALE=3 仅城市等待，属另一比例）。
- **公式/常量**：MAP_SCALE=20（标称显示）；1 game mile（显示）=1609.344 physical m；displayGameMiles = physicalMetres×20/1609.344；displayGameSeconds = realSeconds×20。
- **样例**：物理 1000 m 路线 → 显示 20,000 游戏米=12.4274 游戏英里；route duration 100 真实秒 → 显示 2000 游戏秒；物理剩 500 m → 显示 10,000 游戏米。与 legacy 19.7553 无关（后者是 game unit→map m 的样例，不是 display 换算）。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 routing/driving 测试（state.nav/route 字段）、P1-WP3 REQ-NAV-032 测试（进度/剩余）。P3：TBD-MAP-048a..d。
- **依据**：SB:65-69,898-900,980,1208-1209,2318-2324；REQ-NAV-032/033/038。

### REQ-MAP-049 经纬度距离度量（haversine）

- **行为**：地图域内两点经纬度距离（米）的统一算法；用于路线进度、停靠点排序、客户端 junction 距离等。
- **输入/输出**：两点 [lng,lat] → 米。
- **边界与错误/规则**：球形近似；公式 SB:1213-1219（server）与 AJ:113-116（client）相同；无输入校验；极近距离使用亦可。**lngLat metre 是显示层平面近似（haversine），与 LCC map metre 存在纬度/投影差；不得当几何换算真值（ADR-017）**。
- **公式/常量**：k=π/180；dLat=(b.lat-a.lat)k；dLng=(b.lng-a.lng)k·cos((a.lat+b.lat)/2·k)；d=√(dLat²+dLng²)·6371000。
- **样例**：1° 纬度差 ≈111,194.9 map m；39° 纬度处 0.01° 经度差 ≈864.1 m（lngLat 近似，随纬度变化）。
- **平台差异**：无。
- **验收测试映射**：P1-WP3（REQ-NAV-031/032 用例经构造距离断言）、P1-WP7 routing 测试。P3：TBD-MAP-049a/b。
- **依据**：SB:1213-1219；AJ:113-116。

### REQ-MAP-050 LCC 投影契约（ATS/ETS2/UK）

- **行为**：游戏坐标 ↔ WGS84 经纬度的 Lambert 等角圆锥投影；被地图数据、导航、DLC 空间索引共同使用。
- **输入/输出**：fromAtsCoordsToWgs84([x,y])→[lng,lat]；fromWgs84ToAtsCoords([lng,lat])→[x,y]（结果 toFixed(10)）；ETS2 同名函数。
- **边界与错误/规则**：
  - ATS：LCC 标准纬线 33/45、原点 39/-96、mapFactor [-0.00017706234,0.000176689948]；正向：lcc=[x×factor[1]×lengthOfDegree, y×factor[0]×lengthOfDegree] 后 proj4 inverse（LM/projections.ts:10-46）。
  - ETS2：标准纬线 37/65、原点 50/15、mapOffset [16660,4150]、factor [-0.000171570875,0.0001729241463]；坐标先减 mapOffset；UK 分界：sector sx<=-8 && sy<=-2 且非 (-8,-2) 视为 UK，坐标×0.75 并加上 Calais 偏移（LM/projections.ts:48-116）。
  - 精度：反向 ATS/ETS2 输出保留 10 位小数；无显式非法输入校验（proj4 可能抛错）。
  - 该投影的中央经线 -96° 与 n≈0.6304777 是 REQ-BUG-2 收敛角公式的基础（REQ-NAV-055）。
- **公式/常量**：earthRadiusMeters=6370997；lengthOfDegree=Rπ/180≈111,194.874；每轴 map metre = mapFactor×lengthOfDegree（东 19.6470、北 19.6884 m/unit）；详见 §2.4/REQ-MAP-046。
- **样例**：fromWgs84ToAtsCoords([-96,39])=[0,0]；fromAtsCoordsToWgs84([0,0])=[-96.00000000000001,38.99999999999999]；fromAtsCoordsToWgs84([1000,0]) 与 [0,0] 的 haversine 距离=19,755.3 m（legacy 平均样例，非单位定义）；按 LCC 每轴系数：1000 units 东=19,647.0 map m、北=19,688.4 map m（ADR-017）。
- **平台差异**：无（数据驱动）。
- **验收测试映射**：P1-WP2 <code>tests/projections.test.ts</code>（ATS / ETS / ETS2 UK-sector boundary）。P3：TBD-MAP-050a..e。
- **依据**：LM/projections.ts:1-116；REQ-BUG-2。

### REQ-MAP-051 ownedStateNames 与州名显示

- **行为**：把 mounted 的 dlc 文件名转成用户可读州码（用于 /api/mapdlc 与日志）。
- **输入/输出**：dlc 文件名数组 → 大写州码数组。
- **边界与错误/规则**：去掉 'dlc_' 前缀与 '.scs' 后缀后整个转大写（dlc_nm.scs→'NM'；base_map.scs 在 readMountedMapDlcs 已过滤，不会出现）；按文件名排序（readMountedMapDlcs 已排序）；无错误分支。
- **公式/常量**：transform 规则见 SB:267-268。
- **样例**：['dlc_nm.scs','dlc_tx.scs'] → ['NM','TX']；日志 'map DLCs mounted by the game: NM TX; K/70 guards enabled'。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 dlc-timers/http-routes。P3：TBD-MAP-051a/b。
- **依据**：SB:267-271,2572-2577。

### REQ-MAP-052 地图数据完整性与异常行为汇总

- **行为**：汇总地图域各环节在数据缺失/损坏/极端输入下的可观察行为（P3 需逐条验证）。
- **输入/输出**：异常场景 → 行为/错误。
- **边界与错误/规则（表）**：

| 场景 | 行为 | 依据 | 分类 |
|---|---|---|---|
| parser JSON 缺失（任一必需 key） | 错误日志 + process.exit(1) | LIO/mapped-data.ts:586-609 | fatal/cleanup |
| parser JSON 损坏（非法 JSON） | JSON.parse 抛错 → 进程 fatal | LIO/mapped-data.ts:611-650 | fatal |
| 道路/预制件引用缺失节点 | assertExists/Preconditions 抛错 → 启动 fatal | NAV-INFRA/graph-and-map、GEN | fatal |
| usa-map.geojson 缺失/损坏 | 启动 fatal | SB:404 | fatal |
| sprites 文件缺失 | /sprites* 404，地图仍可用（图标缺失） | SB:2724-2725 | 降级 |
| usa-roundabouts.json 缺失 | 回退空环岛数据（warn，不致命） | readGraphAndMapData:52-62 | 降级 |
| game.log 缺失/无 mounted 行 | ownedMapDlcs=null → 显示全部州 | SB:222-243,269-271 | 降级 |
| 用户删除/新增 DLC（运行中） | ≤30s 内重建瓦片/路由并广播 mapdata；重建异常未捕获 → 进程崩溃（风险） | SB:581-607 | 风险 |
| tile index 为空（如空地图） | 所有瓦片 204 | SB:557-561 | 边界 |
| /api/meta 无 city feature | bounds=[180,90,-180,-90] | SB:563-576 | 边界/cleanup |
| 请求 z>15 或 x/y 越界 | 预计 204；若底层抛错 → 500 | SB:517-562,2734-2737 | 边界（P3 固定） |

- **公式/常量**：见上表。
- **样例**：见每行。
- **平台差异**：无。
- **验收测试映射**：P1-WP7 <code>bootstrap-defaults.test.ts</code>、<code>http-routes.test.ts</code>（500 路径）、<code>dlc-timers.test.ts</code>；其余由 P3 补。P3：TBD-MAP-052a..j。
- **依据**：见表格行。

## 5. 算法规格汇总（公式 + 出处 + REQ）

| 算法 | 公式/规则 | 出处 | REQ |
|---|---|---|---|
| 单位链（每轴） | map metre = game unit × mapFactor × lengthOfDegree；东 19.6470、北 19.6884 m/unit | ADR-017；LM/projections.ts | MAP-046/050 |
| legacy 平均样例 | MAP_M_PER_GAME_M = haversine(toLngLat(0,0)→toLngLat(1000,0))/1000 ≈ 19.7553（样例，仅兼容） | SB:281-288 | MAP-046 |
| 道路宽度 | w = round((lanes×4.5 + offset + 0.5×(shL+shR)) × MAP_M_PER_GAME_M) | SB:291-307 | MAP-047 |
| 双车道拆分 | halfOffset = offset/2 + ((l+r)/4)×4.5；两端 ±halfOffset | GEN/geo-json/map.ts:1495-1545 | MAP-006 |
| 道路 coalescing | nudge<1、连接<2.5、arePropsConnectable 规则 | GEN/geo-json/map.ts:866-1215 | MAP-014 |
| 服务端道路合并 | 端点 key=(lng,lat).toFixed(5)；class=freeway/other；按链延伸 | SB:422-468 | MAP-032 |
| graph duration | duration = distance/(speedMph×0.44704) | GEN/graph/graph.ts:1604-1611 | MAP-017 |
| 限速取值 | (truckSpeedLimits[speedClass].limit ?? localRoad.limit ?? 30) × (usa?1:0.6213712) | GEN/graph/graph.ts:1225-1245 | MAP-017 |
| tile 坐标 | x=floor((lng+180)/360·2^z)，y=floor((1-ln(tanφ+secφ)/π)/2·2^z) | slippy 标准；AJ:231 | MAP-038 |
| DLC guard 集合 | guardsFor：DLC 集 ⊆ owned；空集合恒可用 | SB:244-253 | MAP-026 |
| haversine | √(dLat²+dLng²)×6371000 | SB:1213-1219 | MAP-049 |
| LCC 投影 | factor×lengthOfDegree + proj4 lcc inverse/forward；ETS2 UK×0.75 | LM/projections.ts:1-116 | MAP-050 |
| 显示换算 | 游戏英里 = 物理米×20/1609.34；游戏秒 = 真实秒×20 | SB:65-69,1208-1209 | MAP-048 |

## 6. 清理与缺陷候选（REQ-CLEANUP-MAP-* / REQ-BUG-MAP-CAND-*）

> 这些条目不是 P1 缺陷修复要求，而是 P2 评审输入：决定“保持现状（写入需求）/修复（转 REQ-BUG）/删除（clean-room 不实现）”。

| ID | 类型 | 证据 | 描述 | 建议 |
|---|---|---|---|---|
| REQ-CLEANUP-MAP-001 | 死代码 | GEN/geo-json/map.ts:250-262,650-680 | generator 构造 dividers（dividerFeatures）但装配时被注释掉，永不输出 | P3 不要求实现；P2 决定删除 |
| REQ-CLEANUP-MAP-002 | 死代码/未完成 | GEN/geo-json/map.ts:1466-1500 | roadToFeature 中“按 divider 拆分道路”的整段逻辑被注释 | 同上 |
| REQ-CLEANUP-MAP-003 | 未消费契约 | SB:2518-2523；AJ 全文件无 /api/meta 调用 | /api/meta 当前无客户端使用；bounds 只是城市点包围盒（非地图范围） | P2 决定保留（外部工具）或删除；若保留需修正 bounds 语义 |
| REQ-CLEANUP-MAP-004 | 未消费数据 | GEN/geo-json/map.ts:1246-1251；SB/AJ 无 country 消费 | country feature 生成但无人使用 | P2 删除或标注为预留 |
| REQ-CLEANUP-MAP-005 | 数据冗余 | SB:477-514,549-561 | 瓦片透传 GeoJSON 全部属性（含 lookToken/startNodeUid/offset/lanes 等），客户端只用少量字段 | P3 可裁剪至 §3.7 必需集，需保持 KPI |
| REQ-CLEANUP-MAP-006 | 实现怪异（可能缺陷） | GEN/geo-json/map.ts:1495-1545；turf lineOffset 语义实测 | 半宽 halfOffset 的单位是“游戏坐标”，却以 units:'degrees' 传给 turf（turf 对 degrees 直接按数值平移）→ 效果是游戏坐标平移 halfOffset；命名/量纲易误读 | P2 明确规范：以“游戏坐标单位平移”写入需求；实现层可改为显式坐标运算 |
| REQ-CLEANUP-MAP-007 | 库内 process.exit | LIO/mapped-data.ts:586-609 | readMapData 在缺文件时 process.exit(1)（库函数杀进程） | Go 版改为返回错误；P3 需求记为“启动 fatal”而不是“可测试的异常” |
| REQ-CLEANUP-MAP-008 | 平台风险 | SB:581-607 | 30s 定时器内 applyOwnedDlcs 无 try/catch；瓦片重建异常将导致进程退出 | P2 需求明确“热更新失败=保持旧数据并记录错误”，Go 版实现需 try/catch |
| REQ-CLEANUP-MAP-009 | 常量语义（已按 ADR-017 澄清，视觉待验证） | SB:289-307；AJ:222-226 | LANE_M=4.5 实为 **game unit**（历史注释“game metres”应读作 game unit）；w=roadWidthMapM 使用 legacy MAP_M_PER_GAME_M≈19.7553（样例/兼容，非单位定义）作**显示宽度**（2 车道 local=178 地图米；4 车道≈356）；剩余问题仅为“显示宽度是否过宽”的视觉验证，量纲链已按 ADR-017 澄清 | P2 用真实截图校验显示宽度；若过宽仅改显示公式（不影响单位链/REQ-MAP-040/047） |
| REQ-BUG-MAP-CAND-001 | 候选缺陷 | SB:422-468 | mergeRoadPieces 合并链的 properties 取 group[i]（链起点片段）；分组只保证 type/class/secret 相同，roadType（local vs divided）、dlcGuard、w 可能不同 → 合并后道路颜色/宽度/guard 可能取自链首片段，链中其余片段属性丢失 | P2 用真实瓦片验证视觉是否受影响；修复方案：每个片段保持独立 properties 或按最严格属性拆分分组 |
| REQ-BUG-MAP-CAND-002 | 候选缺陷/限制 | GEN/geo-json/map.ts:773-865 | exit feature 仅 ATS；ETS2 无出口点 | P2 明确为“已知限制”还是补 ETS2 实现 |
| REQ-BUG-MAP-CAND-003 | 候选缺陷 | GEN/commands/spritesheet.ts:60-75 | sprites@2x.json/png 与 1x 完全相同（TODO 未降采样），MapLibre 以 pixelRatio=2 解读 → 1x 设备实际显示尺寸为设计的一半（取决于设计意图） | P2 核实图标显示尺寸；若不对则修复生成器 |
| REQ-BUG-MAP-CAND-004 | 边界/一致性 | SB:2344-2368；AJ:172-190 | sprites 在 web 启动后按需 fetch（sprites@2x 由 MapLibre 依据 pixelRatio 请求），服务端 /sprites@2x.json 只是 1x 副本；若将来生成真正 2x，客户端已按 pixelRatio 适配 | 记为“契约允许将来生成真正的 @2x，内容不被测试固定（只固定 JSON schema）” |

## 7. 平台差异与默认值

| 项 | Windows | macOS | Linux | 默认/说明 |
|---|---|---|---|---|
| 用户目录 | %LOCALAPPDATA%/ATS Co-Driver | ~/Library/Application Support/ATS Co-Driver | 由 platform 决定 | REQ-PLAT |
| 地图目录布局 | 同 | 同 | 同 | HOME/map |
| game.log 路径 | 游戏文档目录 | ~/Library/Application Support/American Truck Simulator | 由平台 | GAME_DOCS |
| 地图数据 | 只支持 USA（产品流水线） | 同 | 同 | -m usa 固定 |
| 路径分隔符 | 反斜杠 | 斜杠 | 斜杠 | 由 path 处理 |
| 浏览器 | MapLibre 同 | 同 | 同 | D2：Web 资产不变 |

## 8. 未决问题（P2 评审需确认）

1. REQ-MAP-003/016：GeoJSON/graph JSON 的“pretty 格式”是契约还是实现细节？P3 建议只断言语义（JSON.parse 结果），不断言字节格式；若需逐字节兼容再写入需求。
2. REQ-MAP-014 vs REQ-MAP-032：generator coalescing 与 server mergeRoadPieces 是两套规则（阈值/分组不同）；P2 需确认 server 侧合并是否属必要行为，还是 P4 可直接使用 generator 合并结果并删除 server 合并（影响 §3.7 属性选择）。
3. REQ-MAP-017：graph duration 的“30mph 基准/限速表 fallback/ETS2 换算”是否构成契约？P5 回归若与真实游戏路线时间对比，需固定这些常量。
4. REQ-MAP-023：节点裁剪（preserved nodes）比例只影响内存/加载时间，是否有外部可观察后果（如某些节点的 rtree 不在）？需确认 P3 是否测试裁剪规则。
5. REQ-MAP-031/032/041：瓦片属性裁剪（REQ-CLEANUP-MAP-005）与 merge 属性选择（BUG-CAND-001）可能改变客户端视觉；P2 先做真实截图基线，再决定是否裁剪。
6. REQ-MAP-038：z>15 与 x/y 越界时 geojson-vt 的确切行为（204 vs 500）未实测；P3 必须固定。
7. REQ-MAP-040：客户端 M2PX=2^z/62500 常数（约 1.25 倍于 MapLibre 真实米/像素）是刻意放大还是历史遗留？影响道路渲染宽度，P2 确认。
8. REQ-MAP-042/043/044：三个 API 目前无版本/字段裁剪约定；P2 需确认它们是稳定外部契约还是内部使用可调整。
9. REQ-CLEANUP-MAP-003/004：未消费的 /api/meta、country feature 是否保留？
10. REQ-CLEANUP-MAP-009：roadWidthMapM 的“地图米”量纲问题需要真实瓦片/截图验证后才能定稿。
11. REQ-BUG-MAP-CAND-001：mergeRoadPieces 属性取自链首是否为真实视觉缺陷，需要真实瓦片对照。
12. REQ-MAP-050：ETS2 UK sector 判定式是硬编码 hack；P2 明确是否作为正式需求保留（当前无 ETS2 产品路径）。
13. REQ-MAP-005：prefab 的 zIndex 依赖 colorZIndex（0/1/2/3/95..99）与 roadOver；P2 确认颜色/叠放顺序是渲染契约还是可调。
14. REQ-MAP-019：sprites 的 pixelRatio=2 与 1x 复制策略是否要保留（导致 1x 设备显示尺寸减半），需产品确认。

## 9. task-16 要求覆盖自检

| task-16 要求 | 对应 REQ/章节 |
|---|---|
| 地形/地图数据输入：generator 产出的 usa-map.geojson / usa-graph.json / sprites 的 schema 与字段语义（与 REQ-PARSER/REQ-GEN 的边界） | §3.2-§3.5、REQ-MAP-003~021、REQ-MAP-021（边界） |
| 服务器启动加载：readGraphAndMapData 的 parser JSON 清单与用途；cities/companies/countries/timezone 数据；启动失败行为 | REQ-MAP-022、023、024、052；REQ-MAP-025（stops） |
| 矢量瓦片：GeoJSON 合并（mergeRoadPieces）、geojson-vt 参数、vt-pbf 编码、tile cache 策略、/tiles 契约、MapLibre style/sprite/glyph URL 契约 | REQ-MAP-031~041（glyph：无 glyphs 契约，见 REQ-MAP-040） |
| DLC 守卫：已购 DLC 检测（/api/mapdlc、mapDlc=owned/all、guard 过滤、refreshUsableNodes、applyOwnedDlcs、mapdata WS 通知） | REQ-MAP-026~030、045；REQ-MAP-027（usableNodes）；REQ-MAP-028（applyOwnedDlcs） |
| 距离/尺度：MAP_SCALE=20、roadWidthMapM、物理米与显示英里换算、路线几何折算 | REQ-MAP-046~050（046 MAP_M、047 roadWidth、048 MAP_SCALE、049 haversine、050 投影） |
| 地图相关 HTTP API：/api/meta、/api/cities、/api/search、/api/mapdlc、静态 maplibre、sprites.json | REQ-MAP-042~045、039、040、041 |
| 每个 REQ 含输入输出/公式常量+出处/边界错误/样例/验收测试映射（WP7 server + libs/map/generator 测试） | 全部 REQ；映射见每条的“验收测试映射”与 TRACEABILITY-MAP.md |
| 把不可达/死代码/缺陷转 REQ-CLEANUP/BUG 候选 | §6（REQ-CLEANUP-MAP-001..009、REQ-BUG-MAP-CAND-001..004） |

## 10. 关联需求

| 关联 | 说明 |
|---|---|
| REQ-NAV | 导航域消费本域：地图数据/坐标系（REQ-NAV-011）、进度（REQ-NAV-032）、显示换算（REQ-NAV-032/033）；本域不重复路线/ETA 算法。 |
| REQ-PARSER | parser JSON 的生成语义与 CLI；本域只定义消费契约（§3.5、REQ-MAP-021）。 |
| REQ-GEN（待建） | generator 内部算法与全部 CLI 选项；本域只固定产品三命令与三个产物 schema（REQ-MAP-020）。 |
| REQ-UIAPI | HTTP/WS 框架、settings 持久化、通用错误格式；本域只固定地图 API 字段（REQ-MAP-042~045）与 mapdata 通知。 |
| REQ-WEB | MapLibre style/渲染/主题/城市标签；本域只固定 URL/source-layer/属性名契约（REQ-MAP-040/041）。 |
| REQ-PLAT | 用户目录/game.log 路径（REQ-MAP-002/026）。 |
| REQ-BUG-2 | LCC 参数与收敛角；本域 REQ-MAP-050 提供投影公式，REQ-NAV-055 提供 bearing 修正需求。 |
| REQ-CLEANUP/BUG | §6 候选，P2 评审后分配正式 ID。 |

## 11. 修订记录

| 日期 | 修订 | 内容 |
|---|---|---|
| 2026-12-03 | task-90（ADR-017，P0-001/002） | 唯一单位链落地：§1 术语表（game unit→LCC 每轴 map metre 19.6470/19.6884→physical metre=map metre；MAP_SCALE=20 仅显示；lngLat metre 近似）；§2.4 常量表（MAP_M_PER_GAME_M 标注 legacy 样例/兼容、lengthOfDegree 精确值、ATS 每轴行、显示换算标称）；REQ-MAP-017 distance 单位改 game unit；REQ-MAP-046/047/048 按单位链重写并给样例（046 每轴/legacy、047 显示宽度 legacy 尺度、048 标称显示口径）；REQ-MAP-049/050 补 lngLat 近似与每轴系数/样例；§5 算法表补单位链行；§8/§6 CLEANUP-009 量纲问题按 ADR-017 澄清；REQ-MAP-042 mapMPerGameM 标注 legacy 样例；REQ-MAP-030 补 P0-008 边界分类（state 字段属 UIAPI/TEL，mapdata 消息无 state）。REQ 编号/P1 映射不变；新增 P3 TBD-MAP-046b（legacy 样例语义回归）。 |

