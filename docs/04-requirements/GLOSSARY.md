# GLOSSARY — 术语、单位、坐标系与数据契约索引（P2 草案 v0.1）

| 项目 | 值 |
|---|---|
| 状态 | **P2 修订 v0.2（2026-12-03；task-89 按 ADR-017 修订单位链，关闭 Q-GLOSS-01）**；原 v0.1 为 P2 提前调研草案（只读代码/文档） |
| 作者 | parser agent（原 WP4；task-18） |
| 用途 | 统一 04-requirements/ 全部 REQ 文档、P3 测试、P4/P6 Go 实现、P5/P7 回归中的术语/单位/坐标/缩写；消除同义词歧义 |
| 权威性 | 本文件**只定义术语**，不定义行为；行为以对应 REQ 域文档为准。**例外（ADR-017）：单位/坐标术语链的唯一权威 = ADR-017 + 本文件 §2.3**，REQ-MAP §1、REQ-LIB-002、REQ-GEN/NAV 只能引用；其它术语冲突仍以 REQ 文档与源码为准并回改本文件 |
| 关联 | 04-requirements/README.md（域划分/REQ 编号）、REQ-BUG.md、REQ-NFR.md、REQ-PARSER/REQ-MAP/REQ-NAV/REQ-WEB/REQ-PLUG/REQ-LAUNCH/REQ-PLAT、01-inventory.md、03-known-defects.md、evidence/；**ADR-017（单位/坐标术语唯一链，本文件 §2.3 的执行细则）** |
| 依据源码（只读） | src/packages/libs/map/projections.ts、src/packages/apps/codriver/{server.ts,launcher.ts,platform.ts,web/app.js}、src/plugin/codriver.cpp、src/packages/clis/parser/**、REQ-PLUG §0.4/1.1 等 |

---

## 1. 使用与维护规则

1. 新增术语：先在本文件登记（术语、英文/缩写、定义、单位/取值、来源），再在 REQ 中使用；同一概念只允许一个规范名，其余写成“别名”。
2. 单位必须显式：距离（game unit、map metre/physical metre、lngLat metre（近似）、km、mile）、时间（real second、game minute）、角度（degree/radian/fraction）、速度（m/s、km/h、mph）、数据量（B/KB/MB/GiB）、比例（0..1 fraction、percent）。**单位链唯一权威 = ADR-017 + 本文件 §2.3**；其它文档只引用，不得重新定义“游戏米/物理米/1:20”。抽象单位名词统一拼写 metre（复数 metres）；代码标识符、JSON 字段与 P1 日志字面量沿用原拼写（PhysicalMeters/GameMeters/MapMeters/Milliseconds、日志 “meters”），标识符全局统一待评审项 P2-REQ-022 裁决（本文件不据此改运行期契约）。
3. 坐标系必须显式：game coordinates、map/LCC plane、WGS84 lng/lat、MapLibre 的 mercator/screen。
4. 公式/常量以 REQ 域文档为准；本文件 §2/§3 给出规范公式与取值供引用。
5. 术语冲突处理：先查本文件；再查 REQ 文档；最后以源码为准并在 P2 评审记录中登记修正。

---

## 2. 坐标系与投影

### 2.1 坐标系统总表

| 规范名 | 别名 | 定义 | 单位/取值 | 来源 |
|---|---|---|---|---|
| 游戏坐标（game/world coordinates） | SCS 坐标、world placement、world unit | 插件 truck.world.placement 的 (x,y,z) 与 parser/sector 节点坐标；x=东/西向（easting），y=**向上**（高度），z=南/北向（southing，正=南） | **game unit（游戏单位）**，float；不是米、不是现实米，也不是“1/20 现实米”（§2.3）；sector 中为 int32 定点 /256 | REQ-PLUG §0.4；sector-parser.ts:929-951；server.ts:2352-2368；ADR-017 |
| 地图平面坐标（map/LCC plane） | map x/y、平面坐标、projected plane | parser JSON 的节点 x/y、graph/GeoJSON 的平面坐标；由游戏坐标 (X,Z) 投影到 LCC 平面 | **map metre（投影米）**，每轴由 mapFactor×lengthOfDegree 换算（§2.3）；= physical metre | projections.ts:1-60；map-files-parser.ts:213-224；ADR-017 |
| WGS84 经纬度（lngLat） | 经纬度、lon/lat、WGS84 | EPSG:4326；数组顺序 [lng, lat]，度 | degree；lng −180..180，lat −90..90 | server.ts:277-278；MapLibre |
| 墨卡托/屏幕（MapLibre） | mercator、CSS px | MapLibre 内部 Web Mercator 与屏幕坐标 | 缩放 z、CSS px（设备像素=CSS px×devicePixelRatio） | web/app.js；REQ-WEB |
| 格网北（grid north） | LCC north | 投影平面的“北”（LCC 坐标 y 方向）；游戏 heading 的参考 | — | 03-known-defects.md:34-39 |
| 真北（true north） | WGS84 north | 地理北极方向；MapLibre bearing 的参考 | — | 同上；REQ-BUG-2 |

### 2.2 LCC 投影参数（权威）

| 参数 | ATS (usa) | ETS2 (europe) | 来源 |
|---|---|---|---|
| 投影 | lambert_conic（Lambert Conformal Conic） | 同 | projections.ts:9-15,42-60 |
| 标准纬线 lat1/lat2 | 33° / 45° | 37° / 65° | 同上 |
| 原点 mapOrigin | [lat0=39°, lon0=−96°] | [lat0=50°, lon0=+15°] | 同上 |
| mapOffset | 无 | [16660, 4150] | 同上 |
| mapFactor | [−0.00017706234, 0.000176689948] | [−0.000171570875, 0.0001729241463] | 同上 |
| 地球半径 R | 6,370,997 m（Clarke 1866 Authalic Sphere；半径在换算中抵消） | 同 | projections.ts:3-5 |
| lengthOfDegree | R×π/180 = **111,194.87428468118** m/度 | 同 | projections.ts:5 |
| 圆锥常数 n | **0.6304776973154274**（闭式计算 0.6304776973154276） | **0.785270637178798** | 03-known-defects.md:36；evidence/bug2 json lcc.n；本文件计算 |
| 子午线收敛角 γ | γ = n×(lng − lon0)，度 | 同（lon0=15°） | REQ-BUG-2-02 |

- 游戏坐标→WGS84 的实现：把 [x,y] 乘 mapFactor 与 lengthOfDegree 得 LCC 坐标，再由 proj4 lcc 反算 lngLat（projections.ts:26-40）。
- 游戏单位→map metre 换算（ADR-017 权威）：**metres = units × mapFactor × lengthOfDegree**；lengthOfDegree = 6,370,997·π/180 = 111,194.87428468118。ATS 东向 mapFactor=0.000176689948 → 约 **19.6470 m/unit**（ADR-017 表述值；按本表参数精算 19.6470），北向 |−0.00017706234| → 约 **19.6884 m/unit**（精算 19.6884；符号仅表示游戏 Z 轴与北向相反）。两轴系数不同（约 0.2%），**不得用单一标量**换算几何；路宽 lane 4.5 game unit → ≈88.4（东）/88.6（北）map metre。
- **MAP_M_PER_GAME_M ≈ 19.75531804889954** 是运行时在原点附近取 1000 game unit 数值测得的**平均标量**（/api/meta 客户端近似用）；它只是特定采样/黄金样例，**不再作为单位定义**（ADR-017）；任何几何换算必须用上面的每轴公式。

### 2.3 单位链与比例尺（唯一权威 = ADR-017；归口 = REQ-MAP §1 + 本节）

> 本节是 04-requirements 全部文档的**唯一单位链**权威；REQ-MAP §1、REQ-LIB-002、REQ-GEN/NAV 只能引用，不得重新定义。需要实测的黄金样例由 P5 evidence 补充（ADR-017）。

**2.3.1 链式定义（game unit → map metre = physical metre）**

| # | 规范名（别名/缩写） | 定义 | 换算/编号 | 来源 |
|---|---|---|---|---|
| 1 | **game unit**（游戏单位；别名 world unit、SCS placement unit；**禁止**称为“game metre/游戏米”） | ATS/ETS2 原始世界坐标 X/Z 的单位（SCS SDK placement）；插件/parser JSON 节点 x/y、graph 与导航 route 模型内存距离的默认单位 | 1:1 原始值；不作任何“现实米/1:20”换算 | ADR-017-1；REQ-PLUG §0.4 |
| 2 | **map metre**（投影米；别名 projected metre） | game unit 经 LCC 投影到 WGS84 后的真实地球米（= physical metre，见 #3） | `metres = units × mapFactor × lengthOfDegree`（每轴；见 2.3.2） | ADR-017-2；projections.ts |
| 3 | **physical metre**（现实米；别名 real metre；= map metre） | 投影后即真实世界米；世界相对现实约 1:20 压缩是**设计比例**，不改变单位定义 | 与 map metre 同值，仅语义去重；禁止反向写“1 游戏单位≈1/20 现实米” | ADR-017-3 |
| 4 | **lngLat metre**（经纬度平面米；近似） | 仪表盘 MapLibre 地图上的平面近似距离（进度/线评分等显示层）；与 map metre 差异随纬度/投影变化 | 近似：1° lat ≈ lengthOfDegree ≈ 111,194.9 m；1° lng ≈ lengthOfDegree×cos(lat)（ATS 39°N ≈ 86,414.6 m/°）。**仅显示层近似，禁止用于几何/路由换算** | ADR-017-5；server.ts；web/app.js |
| 5 | **game mile**（游戏英里，显示里程） | 游戏内显示的里程单位；标称换算 = 物理里程(map metre) × MAP_SCALE ÷ 1609.344 | 样例：map metre 1609.344 → 20 game mi（标称）；19,647 map metre ≈ 244.1 game mi。引擎 job 距离口径可能不同 → REQ-MAP-046..050 + P5 遥测校准 | ADR-017-4/6；server.ts:980,1208 |
| 6 | **game minute**（游戏分钟，显示 ETA/驾驶时长） | 游戏内显示时长/ETA 的游戏分钟；标称换算 = map/physical 秒 × MAP_SCALE ÷ 60 | 样例：1000 map metre @25 m/s = 40 real s → 13.33 game min；游戏时钟分钟另见 §4（game.time/local.scale） | ADR-017-4/6；server.ts:1044-1060 |
| 7 | **real second**（真实秒） | 真实时间秒；用于 ETA 倒计时/等待/交通灯（CITY_TIME_SCALE=3 等，见 REQ-MAP/NAV） | 与 game minute 严格区分；不得混用 | ADR-017-6；REQ-PLUG §0.4；server.ts |
| 8 | **MAP_SCALE** | **20**；产品把物理米换算为**游戏世界里程/ETA**的**标称显示比例**（server `remaining × MAP_SCALE`） | **不是坐标投影系数，不得用于任何几何换算** | ADR-017-4；server.ts:69-71,1208 |
| 9 | MAP_M_PER_GAME_M ≈ 19.75531804889954 | 运行时由 LCC 在原点附近取 1000 game unit 数值测得的**平均标量**（/api/meta 客户端近似） | 仅黄金对照/近似样例；**不再作为单位定义** | ADR-017-2；REQ-MAP-046；server.ts:281-288 |

**2.3.2 每轴换算公式与黄金样例**

- 公式（ADR-017-2，权威）：**map metre = game unit × mapFactor(轴) × lengthOfDegree**，lengthOfDegree = 6,370,997·π/180 = 111,194.87428468118。
- ATS：东向 mapFactor = 0.000176689948 → ≈ **19.6470 m/unit**（ADR-017 表述值；按本表参数精算 19.6470，差约 0.006%）；北向 |−0.00017706234| → ≈ **19.6884 m/unit**（精算 19.6884；符号只表示游戏 Z 轴与北向相反）。
- ETS2：东向 0.0001729241463 → ≈ 19.2283 m/unit；北向 |−0.000171570875| → ≈ 19.0778 m/unit（由 §2.2 参数按同一公式计算，P5 ETS2 数据校准）。
- **两轴系数不同（ATS 约 0.2%）**：几何换算必须按轴向（x 用东向、y 用北向），不得使用单一标量；路线/地图绘制中的“米”均指 map metre。
- 样例：1000 game unit 东向 → ≈ 19,647.0 map metre（精算 19,647.0）；1000 北向 → ≈ 19,688.4（精算 19,688.4）；车道宽 LANE_M=4.5 game unit → ≈ 88.4（东）/88.6（北）map metre（server.ts:289-306）。
- 禁止表述（ADR-017-3/4）：**“1 物理米 = 20 游戏米”**、**“1 游戏单位 ≈ 1/20 现实米”**、**“1 游戏单位 ≈ 19.7553 米（无每轴条件）”**、**MAP_SCALE 参与坐标/几何换算**。19.7553 只允许作为实测平均/黄金样例出现。

**2.3.3 单位拼写约定**

- 抽象单位名词统一用 **metre**（复数 metres）：map metre / physical metre / lngLat metre；中文“米”仅作为 display 名称。
- 代码标识符、JSON 字段与 P1 日志字面量沿用原拼写（`PhysicalMeters/GameMeters/MapMeters/Milliseconds`、`@units gameMeters`、日志 “meters”），**不得为拼写一致性改运行期契约**；标识符全局统一由评审项 P2-REQ-022 裁决（本文件不据此改 05-interfaces）。

### 2.4 别名、术语去重与“route distance”口径

- 允许的规范/别名映射：world unit → game unit；projected metre / real metre → map metre；physical metre = map metre（同值别名）；display unit → game mile/game minute 的组合（显示层）。
- **废弃术语**：“game metre（游戏米）”不再作为单位名（若历史文档出现，一律按 game unit 理解）；“1:20 现实米”只作设计比例描述，不作换算。
- **route/physical distance 口径**（关闭 Q-GLOSS-01）：导航 route 模型内部的 `distance` 为 **game unit**、`duration` 为 **real second**（P1 Neighbor.distance/duration 的运算口径）；显示换算仅在 server 层按 §2.3 标称链路（`remaining × MAP_SCALE` → game mile、时长 × MAP_SCALE/60 → game minute）。精确 job 距离口径以 REQ-MAP-046..050 + P5 遥测黄金样例为准；转弯倒计时/等待用 real second（另有 CITY_TIME_SCALE=3 的城市时间缩放，见 REQ-MAP/NAV）。
- 若 P3 需要更精细的 route 单位断言，以 REQ-NAV-031/033 + P5 evidence 为准；Q-GLOSS-01 已于 2026-12-03 按 ADR-017 关闭。

---

## 3. 角度、方位与旋转

| 规范名 | 定义 | 单位/取值 | 来源 |
|---|---|---|---|
| heading（游戏朝向） | 插件 dplacement/euler orientation 的 heading；0..1 的整圈分数，ATS 中逆时针自北增加 | fraction [0,1)（0=北，0.25=西，0.5=南，0.75=东） | REQ-PLUG §0.4；server.ts:2355-2368 |
| gridHeading（格网方位角） | 由游戏 heading 换算的格网北方位角：((1 − rot0) × 360) % 360 | degree，[0,360)，顺时针自格网北 | web/app.js:378-383；server.ts:2355-2368；REQ-BUG-2 |
| γ（gamma，子午线收敛角） | 格网北与真北在当地夹角 = n×(lng − lon0) | degree；ATS lng0=−96，ETS2 lng0=+15 | REQ-BUG-2-02 |
| trueBearing（真方位角） | 从真北顺时针的方位角 = gridHeading + γ（归一化 [0,360)） | degree，[0,360)，保留 2 位小数 | REQ-BUG-2-03；evidence bug2 trueBearing |
| bearing（MapLibre） | 地图旋转角（真北顺时针） | degree，[0,360) | REQ-WEB |
| pitch（俯仰） | 相机俯仰角；ATS dashboard maxPitch 60 | degree，0..60 | MapLibre/REQ-WEB |
| roll（横滚） | 插件 euler orientation 的 roll | fraction [0,1)；实现未使用 | REQ-PLUG §0.4 |
| rotationQuat | 四元数 [w,x,y,z]（sector node rot / PPD rot） | 无量纲 float4 | sector-parser.ts；types.ts |
| rotation（node/PPD 输出） | 由四元数计算的 yaw：normalizeRadians(atan2(−qy,qw)×2 − π/2) | radian，(−π,π] | sector-parser.ts:929-951；prefab-ppd-parser.ts:471-481 |
| normalizeRadians | 归一化到 (−π, π] | radian | libs/base/geom.ts:215-220 |
| normalizeDeg / wrapDeg | 角度归一化到 [0,360) / (−180,180]（P3 需定义） | degree | REQ-BUG-2-03/06 |
| 转向角/angle 差 | 规划/评分中的航向差（angleDiff/wrap） | radian/degree（见 REQ-NAV） | REQ-NAV；web app.js |
| 罗盘缩写 | N/NE/E/SE/S/SW/W/NW、PT/MT/CT/ET（时区，见 §4） | — | — |

---

## 4. 时间与时钟

| 规范名 | 定义 | 单位/取值 | 来源 |
|---|---|---|---|
| game.time | 游戏内绝对时间：从第一个游戏日 00:00 起的分钟数 | **game minute**，u32 | REQ-PLUG §1.3 #0 |
| delivery.time | 任务交付截止时间（绝对游戏分钟） | game minute | REQ-PLUG；server.ts:1330-1380 |
| 游戏时钟基准 | 游戏时钟按 Pacific time（UTC−7，加州基准）运行；其他地点按地图数据换算到本地时区 | minute offset vs UTC；BASE_TZ_MIN=−420 | server.ts:309-358 |
| 时区偏移（timeZone） | 国家/州相对 UTC 的分钟偏移（如 −480/−420/−360/−300/−240） | minute | def-parser country.timeZone；server.ts:326-346 |
| 时区缩写 | −480/−420→PT、−360→MT、−300→CT、−240→ET；未知 → UTC±h | — | server.ts:326-334 |
| 二级时区 | 州内分割区域（secondaryTimeZones: extent [minX,minY,maxX,maxY] + timeZone） | minute | REQ-PARSER OUT-006；server.ts:341-349 |
| local.scale | 1 真实秒对应的游戏秒数（地图时间缩放） | 秒/秒（游戏秒 per 真实秒） | REQ-PLUG §1.3 #1 |
| CITY_TIME_SCALE | 城市内交通（红绿灯/停止标志）等待时间相对真实秒的倍率 = 3 | 倍 | server.ts:1058-1059,1090-1100 |
| real second（真实秒） | 墙钟秒；实时链路延迟/重连单位 | s | — |
| real minute / game minute | 真实分钟 / 游戏内分钟（默认 1 真实秒 ≈ local.scale 游戏秒） | min | server.ts |
| 休息/加油/服务时长 | 加油 15 game min、服务 25 game min、休息 600 game min（可设置）；休息提醒阈值 60 game min | game minute | server.ts:95-116 |
| 交付窗口 | 默认猜测 5 小时（delivery.windowHours=5；0=不猜） | game hour | server.ts:95-116 |
| ETA 校准 etaCal | 指数平滑：etaCal=0.9×etaCal + 0.1×(游戏GPS时间/60/自有估计)，ratio ∈ (0.4,2.5) 才更新 | 无量纲比例 | server.ts:1132-1150 |
| 时间戳（日志/事件） | 墙钟本地时间；插件 gameplay 事件 time 用单调毫秒（CLOCK_MONOTONIC/GetTickCount64） | 本地时间字符串 / monotonic ms | REQ-PLUG §2.2；OBS-002 |
| TZ_ABBR | 美国时区缩写表（PT/MT/CT/ET） | — | server.ts:326-334 |

---

## 5. 单位与显示换算

| 量 | 规范单位 | 显示/换算 | 来源 |
|---|---|---|---|
| 速度 | m/s（遥测） | mph = m/s × 2.23694，Math.round；km/h = m/s × 3.6，Math.round | web/app.js:22；REQ-WEB |
| 距离（导航剩余/限速） | route 模型：game unit；显示：m、m/s、game mile | 仪表显示按设置 imperial/metric；game mile = map metre × MAP_SCALE(20) ÷ 1609.344（仅标称显示，§2.3）；lngLat 平面距离为显示层近似（§2.3），不得用于几何换算 | server.ts；REQ-WEB；ADR-017 |
| 燃油量 | 升（L） | 油量百分比 = amount / capacity（容量来自配置） | REQ-PLUG #13；REQ-WEB |
| 油耗 | L/km（average） | — | REQ-PLUG #15 |
| 续航 | km | — | REQ-PLUG #16 |
| 温度 | °C（油温/水温） | 显示可换算 °F | REQ-PLUG #17-18 |
| 电压 | V | — | REQ-PLUG #19 |
| 磨损/损伤 | 0..1 fraction（也可百分比显示） | damage pct = round(v×1000)/10 | REQ-PLUG #33-38/42；server.ts:1876 |
| 档位 | 整数（>0 前进，0 空挡，<0 倒档） | — | REQ-PLUG #6-7 |
| 转向/油门/刹车 | 0..1（转向 −1..1） | — | REQ-PLUG #9-11 |
| 定速巡航 | m/s；0=关闭 | 显示按设置 | REQ-PLUG #8 |
| 转速 | RPM | — | REQ-PLUG #5 |
| 里程表 | km | — | REQ-PLUG #38 |
| 屏幕尺寸/交互 | CSS px（MapLibre/DOM）；devicePixelRatio 处理物理像素 | BUG-1 的 1 CSS px = 3 物理 px（dpr=3） | web/app.js；REQ-BUG-1 |
| 数据量/带宽 | B/KB/MB/GiB；tile KB；日志 MB | 1 GiB=1024³ B | NFR §11 |
| 比例/百分比 | fraction 0..1；percent 0..100 | — | — |

---

## 6. SCS 数据格式与标识符

| 术语 | 定义 | 备注 | 来源 |
|---|---|---|---|
| SCS | SCS Software（ATS/ETS2 开发商）；也指 .scs 归档容器 | — | — |
| hashfs v2 | SCS .scs 归档格式（magic SCS#、CITY hash、entry/metadata 表） | 见 REQ-PARSER SCS | REQ-PARSER §2 |
| .scs | 归档容器文件（base.scs、def.scs、dlc_*.scs…） | 只读，由 parser 解析 | REQ-PARSER |
| SII / SUI | 文本数据格式（.sii/.sui）；key:value 对象树；@include | 见 REQ-PARSER SII | REQ-PARSER §3 |
| MAT | 材质定义（.mat）；图标/地图材质 | parser 读 material/ui 下 .mat | REQ-PARSER BIN-022 |
| TOBJ | 纹理对象（.tobj）：IMG/SAMPLE/MIP_TAIL 元数据 + 像素数据 | 见 REQ-PARSER SCS-018/019 | — |
| DDS | DirectDraw Surface 纹理容器（DXT5/未压缩 BGRA） | parser 解析为 PNG | REQ-PARSER BIN-017..021 |
| PMG | 模型几何（.pmg）：bbox 等 | model-pmg-parser | REQ-PARSER BIN-001/002 |
| PMD | 模型描述（.pmd）：指向 PMG 的路径 | def model | REQ-PARSER DEF-015 |
| PPD | 预制件（.ppd）：节点/车道/navCurve/spawnPoints… | prefab-ppd-parser | REQ-PARSER BIN-003..016 |
| .base / .aux | sector 二进制（地图分块），含 items/nodes | sector-parser | REQ-PARSER SEC |
| .mbd | 地图目录标记文件（usa.mbd/europe.mbd），决定 map 名 | map-files-parser | REQ-PARSER CLI-012 |
| item | sector 中的地图对象（Road/Prefab/MapArea/City/Trigger/Sign/Model/…，ItemType 数值） | 见 REQ-PARSER 附录 A | — |
| prefab | 预制交叉口/服务区几何（.ppd + 引用它的 sector Prefab item） | 地图装配最小单元 | REQ-PARSER |
| node / edge | 图节点/边；node uid 为游戏内唯一 ID；edge 连接两 node | route graph | REQ-NAV |
| uid | 对象唯一 ID（uint64）；JSON 序列化为小写十六进制字符串（无 0x） | 见 REQ-PARSER OUT-003（SER-02） | REQ-PARSER §10；write.ts:80-93 |
| token | SCS 字符串令牌（[0-9a-z_]{1,12}）；SII 中为普通字符串；二进制 token64 为 base-38 编码 uint64 | token64 字母表：NUL + 0-9a-z_ | REQ-PARSER 附录 B |
| token64 | 二进制 token 编码：uint64 → base38 字母表 → 去 NUL | 8 B LE | restructure-helpers.ts:50-78 |
| uint64String | 8 B 长度 + UTF-8 字节（二进制字符串） | — | restructure-helpers.ts:80-98 |
| city64 / CityHash64 | SCS 归档条目路径 hash（64 位） | 原生 addon；scs-archive | REQ-PARSER SCS-020 |
| gdeflate | SCS 压缩（GDEFLATE，NVIDIA page 格式）；parser 通过 libdeflate addon 解压 | 64 KiB/page | REQ-PARSER SCS-015 |
| 3nk / 3nK | 加密 SII 文件头（locale 等），按 key 逐字节异或解密 | 见 REQ-PARSER SII-002 | — |
| DLC guard | DLC 守卫编号（0=基础地图；ATS [0,70)，ETS2 [0,26)），用于按已购 DLC 过滤地图/路线 | 见 REQ-PARSER DEF-003 | — |
| fingerprint | 地图构建指纹（launcher progress.json 用；判断 map 是否最新） | 见 REQ-LAUNCH | — |

---

## 7. 打图（parser/generator）管线术语

| 术语 | 定义 | 产物/去向 | 来源 |
|---|---|---|---|
| parser | 打图第一步：读 .scs/SII/二进制 → map/parser/*.json + icons PNG | 用户数据目录 map/parser | REQ-PARSER |
| generator | 打图第二/三步：graph（路网图）→ map（GeoJSON）→ spritesheet（图标）等 | map/gen/*、map/sprites/* | REQ-GEN |
| map data（MapData） | parser 输出的地图数据集，25 个 JSON（nodes/roads/pois/cities/…） | map/parser/usa-*.json | REQ-PARSER OUT-001 |
| def data（DefData） | parser 输出的定义数据（10 个 JSON：countries/companyDefs/cargoes/…） | map/parser/usa-*.json（mode=defs） | REQ-PARSER OUT-002 |
| graph | 路网图（graph nodes/edges、service areas），由 generator 构建 | map/gen/usa-graph.json | REQ-GEN/REQ-MAP |
| GeoJSON | 地图要素集合（道路/区域/POI 图层），server 运行时切矢量瓦片 | map/gen/usa-map.geojson | REQ-GEN/REQ-MAP |
| spritesheet | 仪表盘/图标 PNG 打包（sprites.png/sprites@2x.png + json） | map/sprites/ | REQ-GEN |
| navigation zip | 导航数据包（可选产物/上游测试依赖） | out/usa-navigation.zip（未入库） | wp-3 §6.1；REQ-NAV |
| icons | parser 从游戏 tar 的图标 PNG（material/ui 下 .mat/.tobj→DDS→PNG） | map/parser/icons/*.png（输出目录 icons/） | REQ-PARSER BIN-022..024 |
| POI | Point of Interest（公司/加油站/服务区/地标/景点/渡轮/超速点…），仪表盘与搜索用 | map-pois.json；WS 消息 | REQ-MAP/REQ-WEB |
| prefab description | parser 输出的预制件几何（nodes/mapPoints/lanes/semaphores…） | map-prefabDescriptions.json | REQ-PARSER BIN-003..016 |
| model description | parser 输出的建筑模型 bbox（center/start/end/height） | map-modelDescriptions.json | REQ-PARSER BIN-001/002 |
| sign description | 可编辑标牌定义（name/modelDesc/category/editable） | map-signDescriptions.json | REQ-PARSER DEF-016 |
| road look | 道路外观与车道/偏移/路肩参数 | map-roadLooks.json | REQ-PARSER DEF-017 |
| divider | 分隔道路的地形/建筑/曲线（用于道路分叉显示与海拔） | map-dividers.json | REQ-PARSER ASM-017 |
| elevation | 节点海拔采样 [x,y,z]（米，整数） | map-elevation.json | REQ-PARSER OUT-022 |
| milestone / mileage target | 里程牌目标点（editorName/defaultName/位置/nodeUid） | map-mileageTargets.json | REQ-PARSER DEF-029 |
| achievements/routes | 成就定义/特殊运输路线 | map-achievements.json / map-routes.json | REQ-PARSER DEF-018..028 |

---

## 8. 运行时组件、路径、端口与环境变量

### 8.1 组件

| 术语 | 定义 | 备注 |
|---|---|---|
| launcher | 启动器：找游戏→装插件→打图/检查→下语音→起 server→开页面 | 唯一入口 scripts/launcher.mjs（Go 版等价） |
| server | Co-Driver 本地服务器：遥测中转、地图/瓦片、路由/导航、建议、语音、仪表盘 HTTP/WS | 8080 |
| plugin | 游戏内 SCS C++ 插件（.dll/.dylib）：43 telemetry channel、4 event、53 input mix、内嵌 HTTP/WS 127.0.0.1:25555 | 游戏进程内 |
| dashboard / web UI | 平板/手机浏览器仪表盘（MapLibre 地图 + widgets） | 静态资产由 server 提供；无 SW/离线 |
| setup page | 首次启动进度页（launcher 内置 HTTP，127.0.0.1:8080/setup） | REQ-LAUNCH |
| connect page | “连接你的手机”页面（/connect，QR/URL/局域网地址） | REQ-LAUNCH/REQ-WEB |
| TTS/voice | 语音播报：PC 语音（Piper/系统 TTS）或设备 Web Speech | REQ-PLAT/REQ-WEB |
| harness | P1 为插件/服务端/Web 构造的测试驱动（mock SCS SDK/HTTP/WS/DOM） | src/plugin/test/harness.cpp；tests/**/harness.ts |

### 8.2 路径（用户数据目录，默认位置）

| 术语 | POSIX（macOS） | Windows | 内容 |
|---|---|---|---|
| HOME / 用户数据根 | $CODRIVER_HOME > $HOME/Library/Application Support/ATS Co-Driver | %LOCALAPPDATA%ATS Co-Driver | 所有用户数据 |
| map/ | HOME/map | 同 | parser/、gen/、sprites/ 子目录 |
| map/parser | HOME/map/parser | 同 | parser 输出的 25/10 个 JSON + icons/ |
| map/gen | HOME/map/gen | 同 | generator 产物（graph/geojson） |
| map/sprites | HOME/map/sprites | 同 | spritesheet |
| map/progress.json | HOME/map/progress.json | 同 | 打图阶段进度/指纹（launcher） |
| voice/ | HOME/voice | 同 | Piper 语音模型（首次下载 ~60 MB） |
| data/ | HOME/data | 同 | settings/favourites/job-windows 等持久化 |
| logs/ | HOME/logs | 同 | launcher.log/server.log/plugin.log |
| 程序目录 PROGRAM_DIR | 安装目录（launcher 内 APP_DIR/PROGRAM_DIR） | 同（Program Files） | server.mjs、tools/、web/、maplibre/、native/、plugin/、piper/ |
| mac Finder 日志 | ~/Library/Logs/ATS-Co-Driver.out.log | — | mac .command 启动输出 |
| 游戏用户目录 GAME_DOCS | ~/Documents/American Truck Simulator | DocumentsAmerican Truck Simulator | game.log/profiles（只读，供 DLC 探测） |

### 8.3 端口/URL/环境变量

| 名称 | 值 | 语义 | 来源 |
|---|---|---|---|
| server 端口 | 8080（CODRIVER_PORT 可覆盖） | dashboard HTTP/WS、tiles、maplibre、setup（launcher 阶段） | server.ts:66；launcher.ts:37 |
| plugin 端口 | 25555（固定，不可配置） | 插件 HTTP /state、WS /ws（仅 127.0.0.1） | plugin codriver.cpp:62；REQ-PLUG |
| plugin WS | ws://127.0.0.1:25555/ws | 插件→server 的 state 推送（~60 Hz）；server→plugin press 命令 | server.ts:66 |
| dashboard WS | ws://<server>:8080/ws | server→浏览器 12 类消息 | REQ-WEB |
| setup URL | http://localhost:8080/setup | launcher 首次启动进度页 | REQ-LAUNCH |
| connect URL | http://localhost:8080/connect | 连接页（QR/局域网 URL） | REQ-WEB |
| CODRIVER_HOME | 环境变量 | 覆盖用户数据目录 | server.ts:55；plugin 路径规则 |
| CODRIVER_PORT | 环境变量 | 覆盖 server 端口 | server.ts:66 |
| CODRIVER_GAME_DOCS | 环境变量 | 覆盖游戏用户文档目录（DLC/日志） | server.ts:65 |
| CODRIVER_WEB_DIR / CODRIVER_MAPLIBRE_DIR / CODRIVER_NATIVE_DIR | 环境变量 | 覆盖静态资产/MapLibre/parser 原生 addon 路径 | server.ts:61-63；scs-archive.ts |
| CODRIVER_LOG_LEVEL | 环境变量（Go 新需求） | 日志级别（见 NFR-OBS-003） | REQ-NFR |

---

## 9. 遥测与协议术语

| 术语 | 定义 | 单位/取值 | 来源 |
|---|---|---|---|
| telemetry channel | SCS SDK 单个遥测数据项（43 个注册：game.time、truck.world.placement、truck.speed…） | 每 channel 有 SDK 类型与单位；P1 服务器输出 ch:{id:value} | REQ-PLUG §1.3 |
| telemetry event | SDK 事件：paused/started/configuration/gameplay（4 类） | — | REQ-PLUG §1.4 |
| configuration | SDK 游戏配置回调（truck/trailer/job 等 id + 属性 JSON 树） | 最多 24 个 id；属性总大小建议上限见 NFR-PERF-018 | REQ-PLUG §2.2 |
| input mix | SDK 输入动作（53 个语义 mix：engine/light/hblinker/parking_ams…），插件按 hold 时长按下 | hold 默认 120 ms、上限 6000 ms | REQ-PLUG §1.2/§2.8 |
| hold | press 命令的按住毫秒数 | ms，0..6000 | REQ-PLUG |
| snapshot（插件） | 插件 1 Hz 写入 plugin.log 的一行 JSON 状态 | 1 Hz | REQ-PLUG 1.1 |
| state（WS 消息） | server→dashboard 的 10 Hz 全量帧：connected/paused/lngLat/ch/truck/job/timing/here/fuelPct/damage/plan/jobProgress/restPlan/events/clockTz/nav（+ NFR-BUG-2 新增 posBearing） | 10 Hz | REQ-WEB；REQ-BUG-2-03 |
| pos（WS 消息） | server→dashboard 位置帧：p:[lng,lat]、h:grid heading fraction（旧）、b:true bearing 度（REQ-BUG-2 新增）、v:m/s | ~60 Hz（插件帧去重） | server.ts:2355-2368；REQ-BUG-2 |
| 12 类 WS 消息 | hello/state/pos/route/suggestion/say/arrived/notice/mapdata/settings/refuel/…（以 REQ-UIAPI 定稿为准） | — | REQ-WEB §4 |
| HTTP API | /api/meta、/api/connect、/api/cities、/api/settings、/api/mapdlc、/api/voices、/api/favourites、/api/search、/api/route*、/api/job/earliest、/api/suggest、/api/suggestion/*、/tiles/*、/maplibre/*、/sprites* | — | server.ts:2496-2745；REQ-WEB/REQ-UIAPI |
| connected | 插件是否已连接（server→dashboard 状态字段） | boolean | server.ts snapshot |
| hint/notice | 仪表盘提示消息（notice 文本；say 语音） | — | REQ-WEB |

---

## 10. 导航与路线术语

| 术语 | 定义 | 备注 | 来源 |
|---|---|---|---|
| route | 一条规划路线：destination + stops + line（折线）+ steps + distance/duration | 由 navigation 生成，server 广播 | REQ-NAV |
| stop | 路线上用户/job 的停靠点（加油/休息/装货/卸货/自选点） | 排序规则见 REQ-NAV-031 | REQ-NAV |
| leg / step | 两停靠点之间的段 / 段内单个机动步骤（maneuver） | — | REQ-NAV |
| maneuver | 步骤的动作类型（直行/左转/右转/到达等 direction 数值） | — | REQ-NAV-019/020 |
| laneHint | 车道提示（每条车道允许的分支 branches + 激活车道 activeBranch） | — | REQ-NAV; server.ts:930-1000 |
| junction view | 转弯前路口放大视图（autoZoom/leadSec/lanes/vibrate 设置） | — | REQ-WEB |
| off-route | 车辆偏离路线（触发重算/语音） | — | REQ-NAV |
| replan | 重新规划路线（busy 时后台补算/合并） | REQ-BUG-CAND-012 | REQ-NAV-054 |
| ETA | 预计到达时间/剩余时间（游戏分钟；游戏 GPS 或自有模型） | — | server.ts:1326-1440 |
| delivery window | 交付时间窗（手动输入或默认猜测 5 小时） | — | server.ts:95-116,1326-1400 |
| spare time | 提前到达目的地时的富余时间（可安排休息） | — | server.ts:1450-1479 |
| rest plan | 休息计划（onRoute 停车区、wait/rest 分钟） | — | REQ-NAV; server.ts |
| suggestion | 建议（加油/休息/修理/服务区/公司等）：ask/auto/off 模式 | accept/dismiss API | REQ-SUG |
| service area | 服务区（graph 中的一组设施，items+facilities） | 见 graph serviceAreas | REQ-MAP |
| POI search | 城市/公司/地标搜索（/api/search） | — | REQ-WEB; server.ts:2613 |
| ferry / train | 渡轮/火车连接（Ferry item + def connections） | 连接过滤/名称本地化见 REQ-PARSER ASM-015 | REQ-PARSER/REQ-NAV |
| roundabout | 环岛（generator roundabouts 数据 + 导航提示退出编号） | — | REQ-GEN/REQ-NAV |
| common item | 两节点之间的共同地图对象（road/prefab/ferry 等，用于路线拼接/评分） | bug 见 REQ-BUG-CAND-001 | REQ-NAV-014/015 |
| scoreLine | 路线候选评分算法 exp(−d/20)·cos(Δθ) | — | REQ-NAV-012 |
| DLC guard（导航） | 图节点/边/路线的 DLC 守卫，用于按已购 DLC 过滤 | — | REQ-MAP/REQ-NAV |
| usableNodes | 当前已购 DLC 下可用的图节点集合 | — | server.ts refreshUsableNodes |
| job / jobInfo | 当前任务（source/destination 公司/城市、delivery time、cargo） | — | REQ-NAV |
| here | 当前位置匹配到的图节点/路段（snapshot.here） | — | server.ts |
| DashLink | 项目内部对“自有导航路线”的称呼（区别于游戏 GPS） | — | server.ts；REQ-NAV |

---

## 11. 测试、重构与项目流程术语

| 术语 | 定义 | 备注 |
|---|---|---|
| P1..P7 | 重构的 7 个阶段（见 00-master-plan.md §2） | P1 覆盖率/P2 需求+接口+TS 重实现/P3 Go 测试/P4 Go 实现/P5 回归/P6 二次重构+CI/P7 二次回归 |
| WP | P1 的工作包（Work Package）：WP1..WP10 | 见 STATUS.md |
| REQ-<域>-<编号> | 需求条目（域见 04-requirements/README.md） | 本目录所有文档 |
| REQ-BUG / REQ-BUG-CAND | 回归缺陷需求 / 待决策缺陷候选 | REQ-BUG.md |
| REQ-CLEANUP | 清理候选（死代码/健壮性/可诊断性），Go 不继承 | 各域文档 |
| TBD-<域>-<编号><字母> | P3/P5 待编写的验收测试 ID（本目录草案使用） | 例 TBD-BUG-2b |
| gate | 覆盖率门禁（scripts/coverage-gate.mjs） | P1 |
| coverage scope / exemption | 覆盖范围清单 / 显式豁免（src/coverage-scope.json、coverage-exemptions.json） | P1 |
| fixture | 测试夹具（内存/临时目录/合成二进制；不得依赖真实用户数据） | tests/** |
| 黄金样本（golden） | 真实数据/真实会话的对照样本（P5 回归基线） | evidence/ |
| clean-room | P3 起禁止读取原 src，仅依据需求/接口/测试 | P3/P4 |
| ADR | Architecture Decision Record（架构决策记录） | P2/P6 |
| TS 重实现 | P2 用 TypeScript 按接口重写、跑 P1 测试 | P2 门禁 |
| 行为对照/bug-for-bug | P5 对 Go 与原实现做逐行为对比；允许保留原缺陷并登记差异 | P5 |
| 接口（05-interfaces） | 语言中立接口定义（TS 先行），Go 一一对应 | P2 |
| PWA/Service Worker | 渐进式 Web 应用/离线缓存；本项目明确不使用 SW/离线 | REQ-WEB-006 |
| 控制器/分支覆盖 | statements/branches/functions/lines（vitest v8 口径） | P1 |
| harness | 测试驱动/桩（mock SCS SDK、mock HTTP/WS、mock DOM） | 各 WP 测试 |
| 豁免（exemption） | P1 对不可执行代码的显式登记（仅 lead 批准写入） | coverage-exemptions.json |

---

## 12. 数据契约索引（产物/协议 → 生产者 → 消费者 → 契约文档）

| 数据/协议 | 生产者 | 消费者 | 契约文档 |
|---|---|---|---|
| map/parser/usa-*.json（25 个 MapData 文件） | parser（mode=all） | generator、server | REQ-PARSER OUT-001/004..027 |
| map/parser/usa-*.json（10 个 DefData 文件） | parser（mode=defs） | generator、server | REQ-PARSER OUT-002/005..012/019..021 |
| map/parser/icons/*.png | parser（material/ui 图标管线） | generator spritesheet、server /icons? | REQ-PARSER BIN-022..024 |
| map/parser/usa-version.txt | parser | generator/server（版本） | REQ-PARSER OUT-025 |
| map/gen/usa-graph.json | generator graph | server（routing） | REQ-GEN/REQ-MAP |
| map/gen/usa-map.geojson | generator map | server（tiles） | REQ-GEN/REQ-MAP |
| map/sprites/sprites(@2x).{json,png} | generator spritesheet | server（/sprites*）、web | REQ-GEN/REQ-MAP |
| map/progress.json | launcher（打图阶段） | launcher（续跑） | REQ-LAUNCH |
| data/settings.json、favourites、job-windows | server | server/web | REQ-UIAPI |
| voice/*.onnx(+json) | launcher 下载（HuggingFace Piper） | launcher/server（TTS） | REQ-LAUNCH/REQ-PLAT |
| plugin state JSON（/state、WS /ws） | plugin | server | REQ-PLUG §2.4-2.7 |
| server WS 消息（state/pos/route/…） | server | web dashboard | REQ-WEB §4；REQ-UIAPI |
| server HTTP API（/api/*、/tiles/*、/maplibre/*、静态） | server | web dashboard | REQ-WEB §4；REQ-UIAPI/REQ-MAP |
| setup 页 HTTP（/setup/*） | launcher | 浏览器 setup 页 | REQ-LAUNCH |
| bug2-bearing-samples.json | scripts/extract-bug2-evidence.mts | P5 回归 | REQ-BUG-2；evidence/README |

---

## 13. 缩写总表（A–Z / 常用）

| 缩写 | 全称/中文 | 说明 |
|---|---|---|
| ADR | Architecture Decision Record | 架构决策记录 |
| API | Application Programming Interface | HTTP/WS 接口 |
| ATS | American Truck Simulator | 目标游戏（map=usa） |
| BUG | defect | 缺陷需求（REQ-BUG） |
| CI | Continuous Integration | 持续集成（P6 三平台矩阵） |
| CLEANUP | cleanup candidate | 清理候选（Go 不继承） |
| Co-Driver | ATS Co-Driver | 本项目产品名 |
| CRLF/LF | carriage return line feed / line feed | 行尾 |
| DDS | DirectDraw Surface | 纹理格式 |
| DLC | Downloadable Content | 付费地图/内容；dlc guard |
| ETS2 | Euro Truck Simulator 2 | 未来支持（map=europe） |
| game mile | 游戏英里（显示里程） | map metre × MAP_SCALE ÷ 1609.344（标称）；§2.3 #5 |
| game minute | 游戏分钟（显示时长/ETA 或游戏时钟） | §2.3 #6；游戏时钟见 §4 |
| game unit | 游戏单位（原始世界坐标 X/Z） | 不是现实米；§2.3 #1；禁止 game metre 旧名 |
| ETA | Estimated Time of Arrival | 预计到达 |
| GDEFLATE | GPU-oriented DEFLATE | SCS 压缩格式 |
| GeoJSON | Geographic JSON | 地图要素集合格式 |
| hashfs | hash filesystem | SCS 归档格式（v2） |
| HTTP | HyperText Transfer Protocol | 服务端/插件接口 |
| job | 游戏任务 | 装货→卸货 |
| JSON | JavaScript Object Notation | 数据格式 |
| launcher/LAUN | 启动器域 | REQ-LAUNCH |
| LCC | Lambert Conformal Conic | 地图投影 |
| l10n | localization | 本地化 |
| lngLat metre | 经纬度平面米（近似） | 显示层近似，§2.3 #4 |
| map/MAP | 地图/瓦片域 | REQ-MAP |
| MAP_SCALE | 标称显示比例 20（物理米→game mile/game minute；**不是投影系数**） | 见 §2.3；ADR-017 |
| map metre | 投影米（= physical metre） | metres = units × mapFactor × lengthOfDegree（每轴）；§2.3 #2 |
| nav/NAV | 导航/路线域 | REQ-NAV |
| NFR | Non-Functional Requirement | 非功能需求（REQ-NFR） |
| parser/PARSER | 打图解析器域 | REQ-PARSER |
| PBF/VT | Protocol Buffer / Vector Tile | tile 编码 |
| physical metre | 现实米（= map metre） | 同值别名；§2.3 #3 |
| PLAT | 平台差异域 | REQ-PLAT |
| plugin/PLUG | 游戏插件域 | REQ-PLUG |
| PMG/PMD/PPD | 模型几何/描述/预制件二进制 | 见 §6 |
| POI | Point of Interest | 兴趣点 |
| P1–P7 | 重构阶段 | 见 §11 |
| PWA | Progressive Web App | Web 应用形态 |
| real second | 真实秒 | ETA 倒计时/等待/交通灯；§2.3 #7 |
| REQ | requirement | 需求条目 |
| SCS | SCS Software | ATS/ETS2 开发商；.scs 归档 |
| SDK | Software Development Kit | 游戏 telemetry/input SDK |
| SII/SUI | SCS 文本数据格式 | 见 §6 |
| sprite | 图标精灵图 | spritesheet |
| setup | 首次启动进度页 | 见 §8.1 |
| TBD | To Be Determined | 待定（验收测试 ID/决策） |
| tile | 矢量瓦片 | /tiles/{z}/{x}/{y}.pbf |
| TOBJ | Texture Object | 纹理对象 |
| TTS | Text To Speech | 语音播报 |
| UIAPI | 仪表盘协议域 | HTTP/WS 契约 |
| uid/token | 对象 ID/字符串令牌 | 见 §6 |
| WEB | Web UI 域 | REQ-WEB |
| WS | WebSocket | 实时消息 |
| WGS84 | World Geodetic System 1984 | 经纬度坐标系 |
| WP | Work Package | P1 工作包 |
| γ | gamma | 子午线收敛角 |
| vCPU/RSS | virtual CPU / Resident Set Size | 参考机/内存指标 |

---

## 14. 未决问题（术语/单位）

1. Q-GLOSS-01：**[已关闭 2026-12-03，ADR-017（P0-001/002）/task-89]** 导航路线模型 `route.distance` 单位 = **game unit**、`duration` = **real second**；显示换算只在 server 层按 §2.3 标称链路（`remaining × MAP_SCALE` → game mile、时长 × MAP_SCALE/60 → game minute）；转弯倒计时/等待用 real second。精确 job 距离口径由 REQ-MAP-046..050 + P5 遥测黄金样例校准（见 §2.4）。
2. Q-GLOSS-02：ETS2 的 n/lng0 公式与实机数据（P5 无 ETS2 数据时仅公式验收）。
3. Q-GLOSS-03：local.scale 在 ATS 各场景（城市/高速）的真实取值（游戏提供；代码 fallback 19；CITY_TIME_SCALE=3 是城市等待的经验值）需 P5 实测记录。
4. Q-GLOSS-04：REQ-BUG-2 的 pos/state 字段最终命名（pos.b + state.posBearing vs pos.h 改语义）以 REQ-UIAPI 定稿为准；本文件按前者登记“别名”。
5. Q-GLOSS-05：时区缩写是否只覆盖美国四区（PT/MT/CT/ET）；加拿大/墨西哥边境城市是否需扩展，P5 按真实数据决定。
6. Q-GLOSS-06：**[已定 2026-12-03，ADR-017/task-89]** “game mile”作为**显示层单位**正式登记（§2.3 #5）：标称 = map metre × MAP_SCALE ÷ 1609.344；仪表盘仍按用户设置显示 mi/km。引擎 job planner 距离口径可能不同，由 REQ-MAP-046..050 与 P5 遥测样例校准（不阻塞本定义）。