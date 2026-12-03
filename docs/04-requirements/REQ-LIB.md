# REQ-LIB — 基础库域需求（libs/base + libs/io）

| 项目 | 值 |
|---|---|
| 状态 | **P2 修订（2026-12-03；原 P2 草案由 libs-base-io agent 于 task-34 产出；task-89 按 ADR-017 修订单位链，P0-001/002）** |
| 评审状态 | **P0-001/002 单位链：REQ-LIB-002 已按 ADR-017 重写（2026-12-03，task-89）**；REQ-MAP-§1/017/048、REQ-GEN §1、REQ-NAV、GLOSSARY 同批由各 owner 修订（GLOSSARY §2.3 已完成） |
| 依据 | 原实现只读源码：src/packages/libs/base/*（10 文件）、src/packages/libs/io/*（7 文件）；P1-WP1 测试与报告 docs/refactor/reports/wp-1-libs-base-io.md；05-interfaces/libs.ts（P2-W2g/W2k，类型权威）；INTERFACE-MAP-LIBS.md（接口/翻译/黄金样例）；ADR-008（基础库契约决策）；**ADR-017（单位/坐标术语唯一链）** |
| 读者 | P2 需求评审、P3 clean-room 测试作者/P4 Go 实现者（base 与 mapdata 包）、P5 行为对照执行者 |
| 边界 | 本域只定义**基础库对外可观察契约**：几何/集合纯函数、断言/错误模型、日志、文件源、parser JSON 读取/序列化。数据 schema（Node/Road/GraphData/MapData 条目字段）权威在 REQ-PARSER/REQ-MAP/REQ-GEN；导航/地图/生成器/服务端业务行为不在本域。 |
| 关联 | REQ-PARSER §0.3（SER-01..06）、REQ-PARSER-OUT-003、REQ-PARSER-ASM-023、REQ-PARSER-LOG-001/002/005、REQ-PARSER-ERR-014；REQ-GEN-006..016/102/103/105；REQ-MAP-003/016/022/023/049/050；REQ-NAV-011/021/051；REQ-NFR-OBS-003；REQ-CLEANUP-P1-001..006、REQ-CLEANUP-MAP-007；ADR-008 |
| 追踪 | TRACEABILITY-LIB.md（REQ ↔ P1 测试 ↔ 接口 ↔ P3 计划） |
| 编号规则 | REQ-LIB-NNN 一经分配不复用；本文件为 Q-LIBS-01 追踪断点的正式解决（基础纯函数有独立编号 REQ） |

**缩写/路径**：

| 缩写 | 含义 |
|---|---|
| LB | src/packages/libs/base/ |
| LIO | src/packages/libs/io/ |
| WP1 | P1 工作包 1：libs/base + libs/io 100% 覆盖率（13 测试文件/163 用例 + 既有 delay.test.ts/4 用例） |
| IF | docs/refactor/05-interfaces/libs.ts（接口权威） |
| ADR-008 | 基础库契约决策：类型权威=libs.ts；GraphData/RoundaboutData schema 权威=REQ-MAP/REQ-GEN 且 Go=internal/mapdata；process.exit→error+CLI 退出码；BigInt 显式 codec；logger 保原实现；toFixed ECMA 语义 |

## 0. 范围、约定与不变量

### 0.1 覆盖范围（产品可达）

1. **libs/base**：geom.ts（23 exports）、array.ts、map.ts、assert.ts、precon.ts、equals.ts、throttle.ts；另登记 delay.ts/debounce.ts/text.ts（当前产品不可达，REQ-LIB-076）。
2. **libs/io**：file-source.ts、graph-data.ts、mapped-data.ts、roundabouts-data.ts、write.ts、logger.ts、index.ts（公共面）。
3. 上述模块被 parser/generator/server/launcher/navigation 消费的全部可观察行为（错误、日志、文件格式、顺序）。

### 0.2 不在本域

- 地图/导航域数据结构字段表（Node/Road/Prefab/GraphData/MapData 条目等）：REQ-MAP §3.5/REQ-GEN/REQ-PARSER OUT。
- 投影/LCC 计算（libs/map/projections.ts）：REQ-MAP-050。
- 嵌入 libs/io 的 CLI 命令行为（parser/generator 命令退出码/日志文本）：REQ-GEN-006/007、REQ-PARSER CLI。
- 宿主平台文件系统能力（platform.ts FileSystem）：REQ-PLAT。
- 日志目标态改进（stderr/CODRIVER_LOG_LEVEL）：REQ-NFR-OBS-003，P6 执行（ADR-008）。

### 0.3 全局约定（所有 REQ 隐含遵守）

| 约定 | 内容 | 依据 |
|---|---|---|
| 序列化 | JSON.stringify 语义；UTF-8；无 BOM；换行仅 LF；undefined 对象字段省略、数组元素输出 null；数组顺序=输入顺序 | REQ-PARSER §0.3 SER-01..06 |
| bigint | 内存 bigint/uint64；JSON 一律小写十六进制字符串（无 0x、无前导零、0n→"0"） | REQ-PARSER-OUT-003；ADR-008 |
| 错误模型 | 原实现抛 Error（消息文本见 REQ-LIB-034）；Go 库内一律返回 error（不 exit/panic 进程），CLI 映射退出码 | ADR-008；REQ-GEN-006 |
| 日志 | 保留原 consola 行为（warn/error 紧凑前缀、bigint→hex、stdout）；NFR 目标态归 P6 | ADR-008；REQ-LIB-039 |
| 平台无关 | 无 process.platform 分支；路径用 path.join；同步 fs API；不联网/不写用户目录（调用方给定路径） | REQ-GEN-104；WP1 约束 |
| 确定性 | 同输入同输出；无时间戳/随机；覆盖写幂等；Map/Set 插入顺序 | REQ-GEN-103；REQ-PARSER-LOG-005 |

## 1. 基础类型与序列化基础（REQ-LIB-001..008）

### REQ-LIB-001 Position / Point / LineString / Extent 类型与坐标语义

| 项 | 内容 |
|---|---|
| 行为 | 基础几何类型为语言中立值类型：Position=[x,y]、Point=Position 别名、LineString=Position 序列、Extent=[minX,minY,maxX,maxY]（含边界）；坐标空间为游戏平面 (x=东, y=北)，单位 **game unit（游戏单位）**；game unit 与 map metre/physical metre 的换算见 ADR-017 + GLOSSARY §2.3（禁止“1 游戏单位≈1/20 现实米”等反向表述）。 |
| 输入/输出 | 输入/输出均为纯值，不涉及 IO；JSON 中数组形式 [x,y]。 |
| 公式/常量 | PositionLike 接受 Position、长度>=2 的数字数组（只取前两维）或 {x,y} 对象。 |
| 边界/错误 | 数字数组长度 < 2 时由使用函数抛 precondition error（REQ-LIB-010/020）；不校验 NaN/Infinity（浮点原样传递）。 |
| 样例 | translate([1,2],[3,4]) -> [4,6]；Extent [0,0,10,10] 含边界。 |
| 验收（P1） | IF §0.2；P3 TBD-LIB-001（类型/JSON 形状/PositionLike 形态矩阵） |
| 依据 | LB/geom.ts:3-7,233-257；IF §0.2；ADR-008（类型权威） |

### REQ-LIB-002 单位别名语义

| 项 | 内容 |
|---|---|
| 行为 | 为数值加上不可混用的语义别名（IF §0.1 现有标识符：PhysicalMeters、GameMeters、MapMeters、GameMiles、GameMinutes、RealSeconds、Milliseconds、Degrees、Radians、UnitHeading、BearingDegrees、SpeedMps）。**语义按 ADR-017 唯一单位链**：GameMeters = **game unit**（原始世界坐标 X/Z；不是现实米）；MapMeters = **map metre**（LCC 投影后真实地球米）；PhysicalMeters = map metre 的**同值别名**（现实米，仅语义去重）；GameMiles/GameMinutes = 显示层单位（标称换算，见公式）；RealSeconds = 真实秒；Milliseconds = 毫秒。 |
| 输入/输出 | 纯类型别名；运行期均为 IEEE-754 float64（Go：类型别名 + 参数名单位后缀，内部不混用裸 float64）。 |
| 公式/常量 | 单位链唯一权威 = **ADR-017 + GLOSSARY §2.3**：map metre = game unit × mapFactor(轴) × lengthOfDegree（lengthOfDegree = 111,194.874…；ATS 东 ≈19.6470、北 ≈19.6884 m/unit；ETS2 东 ≈19.2283、北 ≈19.0778）；display **game mile = map metre × MAP_SCALE(20) ÷ 1609.344**；**game minute = map/physical 秒 × MAP_SCALE ÷ 60**。**MAP_SCALE=20 仅标称显示比例，不是坐标投影系数**；显示公式引用 REQ-MAP-048/REQ-NAV-032，本域只声明类型与禁止混用规则。 |
| 边界/错误 | 禁止（ADR-017）：把 game unit 当作现实米；写“1 物理米 = 20 游戏米”“1 游戏单位 ≈ 1/20 现实米”；用 MAP_SCALE 参与坐标/几何换算；用单一标量 MAP_M_PER_GAME_M(≈19.7553) 作单位定义（仅黄金样例/近似）；用 lngLat 平面近似米做几何/路由。两轴系数不同（ATS 约 0.2%），几何换算必须按轴。拼写：抽象名词用 metre(s)，代码标识符/JSON 字段/P1 日志字面量沿用原拼写（待 P2-REQ-022 统一标识符，本域不改 IF）。 |
| 样例 | 1000 game unit → ≈19,647.0（东）/19,688.4（北）map metre；LANE_M=4.5 game unit → ≈88.4/88.6 map metre；map metre 1609.344 → 20 game mi（标称）；1000 map metre @25 m/s = 40 real s → 13.33 game min。PhysicalMeters 与 MapMeters 同值可互换（别名）；GameMeters 与二者**不可**按 1:20 互换。 |
| 验收（P1） | IF §0.1；P3 TBD-LIB-001（单位类型/换算边界矩阵 + ADR-017 黄金样例：每轴系数、样例数值、禁止表述扫描）；P5 用真实 route/remaining/ETA 数据校准 REQ-MAP-046..050。 |
| 依据 | **ADR-017**；**GLOSSARY §2.3（单位链权威；本域引用）**；IF §0.1（标识符；拼写待 P2-REQ-022）；REQ-MAP-048/050；ADR-008（类型权威） |

### REQ-LIB-003 NodeUid/ItemUid 与 JSON 十六进制序列化

| 项 | 内容 |
|---|---|
| 行为 | SCS 对象 uid 内存为 bigint（无符号 64 位语义），JSON 序列化为小写十六进制字符串：无 0x、无前导零、0n→"0"；序列化/反序列化必须无损（0..2^64-1）。 |
| 输入/输出 | 输入 bigint/uint64；输出 JSON string。 |
| 公式/常量 | toHex = uid.toString(16)；255n -> "ff"；2^64-1 -> "ffffffffffffffff"。 |
| 边界/错误 | 序列化不得截断/丢精度；负数/超 uint64 输入为非法（Go: uint64 自然约束）。 |
| 样例 | JSON.stringify({uid:26n}) -> {"uid":"1a2b"}（副作用安装后）。 |
| 验收（P1） | WP1 write.test.ts "serializes bigints as hex strings"；graph-data.test.ts/mapped-data.test.ts 非法 uid 用例；P3 TBD-LIB-002 |
| 依据 | LIO/write.ts:80-93；REQ-PARSER-OUT-003（SER-02）；ADR-008（显式 codec） |

### REQ-LIB-004 uid 反序列化与 *Uid/*Uids 转换规则

| 项 | 内容 |
|---|---|
| 行为 | 读取 JSON 时：键名为 uid 或以 Uid 结尾 -> 小写 hex string -> bigint；键名以 Uids 结尾 -> 数组逐项转 bigint。例外：elevation、prefabDescriptions 文件不用通用 reviver；nodes 文件不用 reviver 但手工转换 uid/forwardItemUid/backwardItemUid。 |
| 输入/输出 | JSON text -> 强类型对象；转换发生在 JSON.parse reviver 或 nodes 后处理。 |
| 公式/常量 | 合法 hex 必须匹配 /^[0-9a-f]+$/；BigInt("0x"+s)。 |
| 边界/错误 | 非 string、含大写/0x/空串/非 hex -> 断言错误（REQ-LIB-034 消息）；*Uids 不是数组 -> 断言错误；前导零允许（"00ff"->255）。 |
| 样例 | "uid":"1a2b" -> 26n；"nodeUids":["a","b"] -> [10n,11n]；"0x1a"/"1A" -> 错误。 |
| 验收（P1） | WP1 mapped-data.test.ts "throws for a non-string uid field"/"non-hex uid field"/"non-array *Uids field"；graph-data.test.ts 2 用例；roundabouts-data.test.ts "non-hex cycle node uid"；P3 TBD-LIB-003 |
| 依据 | LIO/mapped-data.ts:611-659；LIO/graph-data.ts:30-55；LIO/roundabouts-data.ts:40-69；REQ-GEN-009 |

### REQ-LIB-005 JSON 值 / 字节 / 可空容器类型

| 项 | 内容 |
|---|---|
| 行为 | 提供 JsonPrimitive/JsonValue/JsonObject（不透明 JSON）、Bytes（Uint8Array/[]byte）、Nullable<T>（显式 null，Go 指针）。 |
| 输入/输出 | 中立数据容器；不引入 Buffer/ArrayBuffer 等平台类型。 |
| 公式/常量 | JsonValue = null | boolean | number | string | JsonValue[] | {[k:string]: JsonValue}。 |
| 边界/错误 | JSON 中的 undefined：对象字段省略、数组元素变 null（JSON.stringify 语义）；Nullable 仅表达显式 null。 |
| 样例 | JSON.parse(JSON.stringify({a:undefined,b:[undefined]})) -> {"b":[null]}。 |
| 验收（P1） | IF §0.4；P3 TBD-LIB-004（undefined/null 语义） |
| 依据 | IF §0.4；REQ-PARSER §0.3 SER-03；ADR-008 |

### REQ-LIB-006 BigInt JSON 全局副作用（TS 遗留）与 Go 显式 codec 决策

| 项 | 内容 |
|---|---|
| 行为 | 原实现在 LIO/write.ts 模块加载时安装 BigInt.prototype.toJSON = toString(16)，使进程内所有 JSON.stringify 把 bigint 写为小写 hex；import 顺序敏感。Go 实现**不得**移植全局钩子，改用 UID 类型自定义 MarshalJSON/UnmarshalJSON。 |
| 输入/输出 | 进程级副作用（TS）；Go 为类型级 codec。 |
| 公式/常量 | toJSON = function(){ return this.toString(16); }（无 0x）。 |
| 边界/错误 | 未安装时 bigint 序列化抛 TypeError；全局补丁影响所有 JSON.stringify（含第三方）。Go 无此问题；P5 以 JSON 文本（hex 字符串）对照验证一致。 |
| 样例 | IF §0.3 BigIntJsonSideEffect；Go: type UID uint64 MarshalJSON -> "1a2b"。 |
| 验收（P1） | WP1 write.test.ts "serializes bigints as hex strings"/"serializes bigint entries as hex strings"（固化现状）；P3 TBD-LIB-002/005（Go 无全局补丁） |
| 依据 | LIO/write.ts:80-93；REQ-PARSER-OUT-003；ADR-008 Q-LIBS-03 |

### REQ-LIB-007 MapKind 与坐标空间约定

| 项 | 内容 |
|---|---|
| 行为 | MapKind = usa|europe；派生文件前缀 <map>-；坐标空间约定：ats/ets2（游戏平面）、lngLat（WGS84 [lng,lat]）、lcc（投影平面）；接口逐项标注 @coords。 |
| 输入/输出 | 字符串字面量 + 坐标数组/对象。 |
| 公式/常量 | 文件命名 <map>-<key>.json；投影换算不在本域（REQ-MAP-050）。 |
| 边界/错误 | 非法 map 值为类型错误（TS 编译期；Go 校验返回 error）。 |
| 样例 | readMapData(dir,"europe",...) 读取 europe-*.json。 |
| 验收（P1） | WP1 mapped-data.test.ts "reads europe map data (ets2 projection branch)"（map 参数路径）；P3 TBD-LIB-006 |
| 依据 | LIO/mapped-data.ts:141-160；IF §0.2；REQ-MAP-050 |

### REQ-LIB-008 数值与 JSON 数字格式（ECMA 语义）

| 项 | 内容 |
|---|---|
| 行为 | 所有数值为 IEEE-754 float64；JSON 数字输出遵循 ECMA-262 JSON.stringify 的 Number 序列化（最短往返）。P5 对照按语义比较（解析后数值；浮点容差见 master plan §7.1），TS-vs-TS 才要求字节一致。 |
| 输入/输出 | number -> JSON number text。 |
| 公式/常量 | 样例：1e21 -> "1e+21"；1e-7 -> "1e-7"；0.000001 -> "0.000001"；12.5 -> "12.5"。 |
| 边界/错误 | NaN/Infinity 在 JSON.stringify 中变为 null（实现必须避免产生）；-0 序列化为 0。 |
| 样例 | writeArrayFile([1.5e300]) -> 1.5e+300；writeArrayFile([NaN]) -> null。 |
| 验收（P1） | WP1 write.test.ts "preserves distances that already have two decimals"；P3 TBD-LIB-007（数字格式黄金表） |
| 依据 | ECMA-262 §24.3.2 / Number::toString；REQ-PARSER SER-04；master plan §7.1 |

## 2. 几何纯函数（REQ-LIB-009..022）

### REQ-LIB-009 translate / add

| 项 | 内容 |
|---|---|
| 行为 | translate(p,d)=逐分量相加；add(...positions)=无初始值 reduce 的连续 translate（1 个参数返回该 Position 本身；>=2 个返回新数组）。 |
| 输入/输出 | Position 输入输出；pure。 |
| 公式/常量 | [x1+dx, y1+dy]；reduce((acc,p)=>translate(acc,p))。 |
| 边界/错误 | 零参数调用抛 JS TypeError（Reduce of empty array with no initial value）——非受控错误，产品调用点均传参；Go 不声明零参形式。 |
| 样例 | translate([1,2],[3,4])=[4,6]；add([1,1],[2,2],[3,3])=[6,6]。 |
| 验收（P1） | WP1 geom.test.ts "translates a position by a delta"/"adds multiple positions together"/"throws when called without arguments" |
| 依据 | LB/geom.ts:9-15；REQ-GEN §1.1 |

### REQ-LIB-010 subtract 与 PositionLike 校验

| 项 | 内容 |
|---|---|
| 行为 | subtract(a,b)=[x1-x2,y1-y2]，接受 PositionLike 任意组合（数组/对象）。 |
| 输入/输出 | PositionLike 输入，Position 输出；pure。 |
| 公式/常量 | withPositionLikes -> [x1-x2,y1-y2]。 |
| 边界/错误 | 任一数组参数长度 < 2 -> Preconditions.checkArgument 抛错（消息空串）；对象参数不做校验（字段缺失得 NaN）。 |
| 样例 | subtract([5,7],[2,3])=[3,4]；subtract({x:5,y:7},{x:2,y:3})=[3,4]。 |
| 验收（P1） | WP1 geom.test.ts subtract 4 用例（含 "throws for arrays with fewer than two entries"） |
| 依据 | LB/geom.ts:18-20,233-257 |

### REQ-LIB-011 scale / nonUniformScale

| 项 | 内容 |
|---|---|
| 行为 | scale(p,s,o?)=(p-o)*s+o（等比，默认原点）；nonUniformScale(p,[sx,sy],o?) 分轴缩放（默认原点）。 |
| 输入/输出 | Position 输入输出；pure。 |
| 公式/常量 | x'=(px-ox)*s+ox；y'=(py-oy)*s+oy。 |
| 边界/错误 | 默认原点参数缺省时使用 [0,0]；不校验 s。 |
| 样例 | scale([2,3],2)=[4,6]；nonUniformScale([2,3],[2,3],[1,1])=[3,7]。 |
| 验收（P1） | WP1 geom.test.ts scale/nonUniformScale 4 用例 |
| 依据 | LB/geom.ts:23-37；REQ-GEN §1.1 |

### REQ-LIB-012 rotate

| 项 | 内容 |
|---|---|
| 行为 | 绕 o（默认原点）逆时针旋转 theta 弧度（数学平面正向）。 |
| 输入/输出 | Position + Radians 输入，Position 输出；pure。 |
| 公式/常量 | x'=cos(t)*(px-ox)-sin(t)*(py-oy)+ox；y'=sin(t)*(px-ox)+cos(t)*(py-oy)+oy。 |
| 边界/错误 | theta=0 时数值返回原坐标（新数组）；不做角度归一化（由调用方 normalizeRadians）。 |
| 样例 | rotate([1,0],PI/2)≈[0,1]；rotate([2,1],PI/2,[1,1])=[1,2]。 |
| 验收（P1） | WP1 geom.test.ts rotate 3 用例 |
| 依据 | LB/geom.ts:40-51；REQ-GEN §1.1 |

### REQ-LIB-013 distance / magnitude

| 项 | 内容 |
|---|---|
| 行为 | distance(a,b)=欧氏距离；magnitude(p)=distance(p,[0,0])。 |
| 输入/输出 | PositionLike 输入，number 输出；pure @units gameUnit（= game unit，GLOSSARY §2.3；IF @units 词汇表拼写待 P2-REQ-022 同步）。 |
| 公式/常量 | sqrt((x2-x1)^2+(y2-y1)^2)。 |
| 边界/错误 | 数组长度 < 2 -> precondition error；浮点原样（无取整）。 |
| 样例 | distance([0,0],[3,4])=5；magnitude({x:3,y:4})=5。 |
| 验收（P1） | WP1 geom.test.ts distance/magnitude 3 用例 |
| 依据 | LB/geom.ts:53-61；REQ-GEN §1.1 |

### REQ-LIB-014 midPoint / center / dot

| 项 | 内容 |
|---|---|
| 行为 | midPoint(a,b)=[(x1+x2)/2,(y1+y2)/2]；center(extent)=midPoint([minX,minY],[maxX,maxY])；dot(a,b)=x1*x2+y1*y2。 |
| 输入/输出 | PositionLike/Extent 输入；pure。 |
| 公式/常量 | 见行为。 |
| 边界/错误 | midPoint/dot 数组参数长度 < 2 -> precondition error；center 不校验 extent 顺序。 |
| 样例 | midPoint([0,0],[2,4])=[1,2]；center([0,0,2,4])=[1,2]；dot([1,2],[3,4])=11。 |
| 验收（P1） | WP1 geom.test.ts midPoint/center/dot 4 用例 |
| 依据 | LB/geom.ts:63-76；REQ-GEN §1.1 |

### REQ-LIB-015 centroid

| 项 | 内容 |
|---|---|
| 行为 | 点集算术平均：逐项累加 x/y 后除以 count；接受 {x,y} 对象与 [x,y] 数组混排（Iterable）。 |
| 输入/输出 | Iterable 输入，Position 输出；pure。 |
| 公式/常量 | [sum(x)/count, sum(y)/count]。 |
| 边界/错误 | 空输入返回 [NaN, NaN]（不抛错）；不校验元素长度。 |
| 样例 | centroid([[0,0],[2,2]])=[1,1]；centroid([{x:0,y:0},[4,4]])=[2,2]。 |
| 验收（P1） | WP1 geom.test.ts centroid 4 用例（含 "returns NaN for an empty centroid input"） |
| 依据 | LB/geom.ts:78-95 |

### REQ-LIB-016 angleBetweenPoints

| 项 | 内容 |
|---|---|
| 行为 | 两向量（从原点）夹角：normalizeRadians(acos(dot(a,b)/(|a|*|b|)))。 |
| 输入/输出 | PositionLike 输入，number 输出（radian）；pure。 |
| 公式/常量 | acos 值域 [0,PI]，再 normalizeRadians。 |
| 边界/错误 | 退化向量（零长度）得 NaN；实际返回值域 [0,PI]（源 JSDoc 写 [0,PI/2] 以实现为准）。 |
| 样例 | angleBetweenPoints([1,0],[0,1])=PI/2；([2,0],[3,0])=0。 |
| 验收（P1） | WP1 geom.test.ts angleBetweenPoints 3 用例 |
| 依据 | LB/geom.ts:98-100；REQ-GEN §1.1 |

### REQ-LIB-017 angleBetweenVectors

| 项 | 内容 |
|---|---|
| 行为 | 有向夹角：A 的朝向为 0 基准；an=endA-startA、bn=endB-startB，rotA=atan2(an.y,an.x)，B 经 rotate(-rotA) 后取 atan2，再 normalizeRadians。 |
| 输入/输出 | 两组 [PositionLike, PositionLike]；number 输出 (-PI,PI]；pure。 |
| 公式/常量 | normalizeRadians(atan2(rotate(bn,-rotA).y, rotate(bn,-rotA).x))。 |
| 边界/错误 | 负值表示顺时针（-PI/2=B 相对 A 顺时针 90 度）；输入起点偏移不影响结果（只取差值）。 |
| 样例 | A +x、B +y -> PI/2；A +x、B -y -> -PI/2。 |
| 验收（P1） | WP1 geom.test.ts angleBetweenVectors 4 用例（符号/起点偏移） |
| 依据 | LB/geom.ts:109-118；REQ-GEN §1.1 |

### REQ-LIB-018 toSplinePoints 三次 Hermite 插值

| 项 | 内容 |
|---|---|
| 行为 | 给定起终点（position+rotation）生成三次 Hermite 样条点序列，返回 steps+1 个点（含两端）。 |
| 输入/输出 | SplinePoint 输入；Position[] 输出；pure。 |
| 公式/常量 | p(t)=p0(2t^3-3t^2+1)+m0(t^3-2t^2+t)+p1(-2t^3+3t^2)+m1(t^3-t^2)，t=i/steps；m0/m1=dist*(cos rot,sin rot)；默认 steps=min(8, floor(|tan(startRot-endRot)|*20)+1)。 |
| 边界/错误 | steps<=0 抛 precondition error（消息空串）；默认 steps 可为 1（直线，返回 2 点）；tan 极大时上限 8。 |
| 样例 | sen rotation 0 直线 -> 2 点 [p0,p1]；rotation 差 1.5rad -> 9 点；t=0.5 直线 x=5（p0=[0,0],p1=[10,0],rot=0）。 |
| 验收（P1） | WP1 geom.test.ts toSplinePoints 6 用例（默认/上限 8/显式步数/曲线/0 与负步数抛错） |
| 依据 | LB/geom.ts:120-160；REQ-GEN §1.1；REQ-GEN-053/REQ-NAV-017 消费 |

### REQ-LIB-019 getExtent

| 项 | 内容 |
|---|---|
| 行为 | 点集包围盒 [minX,minY,maxX,maxY]，接受对象/数组混排。 |
| 输入/输出 | Iterable 输入，Extent 输出；pure。 |
| 公式/常量 | 逐项 Math.min/max。 |
| 边界/错误 | 空输入抛 precondition error（消息空串）；单点返回零面积 extent。 |
| 样例 | getExtent([[0,0],[2,4],[-1,3]])=[-1,0,2,4]。 |
| 验收（P1） | WP1 geom.test.ts getExtent 4 用例（含空输入抛错） |
| 依据 | LB/geom.ts:165-191 |

### REQ-LIB-020 contains / grow

| 项 | 内容 |
|---|---|
| 行为 | contains(extent,p)=各轴含边界包含判定（接受 PositionLike）；grow(extent,delta)=向四向扩张 delta。 |
| 输入/输出 | Extent/PositionLike 输入；boolean/Extent 输出；pure。 |
| 公式/常量 | minX<=x<=maxX && minY<=y<=maxY；[minX-d,minY-d,maxX+d,maxY+d]。 |
| 边界/错误 | grow 的 delta<0 抛 precondition error（消息空串）；contains 边界点返回 true。 |
| 样例 | contains([0,0,10,10],[0,10])=true；grow([0,0,10,10],2)=[-2,-2,12,12]。 |
| 验收（P1） | WP1 geom.test.ts contains 4 用例 + grow 2 用例 |
| 依据 | LB/geom.ts:193-209 |

### REQ-LIB-021 normalizeRadians

| 项 | 内容 |
|---|---|
| 行为 | 角度归一化到 (-PI, PI]。 |
| 输入/输出 | number 输入输出（radian）；pure。 |
| 公式/常量 | ((theta % 2PI) + 2PI) % 2PI；> PI 时减 2PI。 |
| 边界/错误 | 端点：PI->PI；-PI->PI；2PI->0；3PI/2->-PI/2；-3PI/2->PI/2。输入 NaN/Infinity 传播原值。 |
| 样例 | normalizeRadians(7PI/2)=PI/2；normalizeRadians(-PI)=PI。 |
| 验收（P1） | WP1 geom.test.ts "normalizes ..." 9 个 it.each 用例 |
| 依据 | LB/geom.ts:215-220；REQ-GEN §1.1；REQ-PARSER-ASM（rotation 归一化消费） |

### REQ-LIB-022 toRadians / toDegrees

| 项 | 内容 |
|---|---|
| 行为 | deg->rad、rad->deg，均经 normalizeRadians（因此值域分别 (-PI,PI] 与 (-180,180]）。 |
| 输入/输出 | number 输入输出；pure。 |
| 公式/常量 | toRadians=normalizeRadians(deg*PI/180)；toDegrees=normalizeRadians(rad)*180/PI。 |
| 边界/错误 | 360 度 -> 0；-PI -> 180；-90 度 -> -PI/2。 |
| 样例 | toRadians(180)=PI；toDegrees(3PI/2)=-90。 |
| 验收（P1） | WP1 geom.test.ts toRadians/toDegrees 2 用例 |
| 依据 | LB/geom.ts:222-231 |

## 3. 数组/集合/Map 工具（REQ-LIB-023..028）

### REQ-LIB-023 rotateRight 右旋数组

| 项 | 内容 |
|---|---|
| 行为 | 把数组右旋 count 位：[a,b,c],1 -> [c,a,b]；count=0 返回浅拷贝。 |
| 输入/输出 | readonly T[] + number 输入，T[] 输出；pure。 |
| 公式/常量 | count=0 -> arr.slice()；否则 arr.slice(-count).concat(arr.slice(0,-count))。 |
| 边界/错误 | 要求 0 <= count < arr.length，否则 Preconditions.checkArgument 抛错（消息空串）；空数组任何 count 都抛错。 |
| 样例 | [1,2,3],2 -> [2,3,1]；[1,2,3],0 -> 新数组 [1,2,3]。 |
| 验收（P1） | WP1 array.test.ts rotateRight 8 用例（含负/等于长度/空数组/超长抛错） |
| 依据 | LB/array.ts:3-10；REQ-NAV-017/REQ-GEN 消费（预制件节点旋转） |

### REQ-LIB-024 rotateFromIndex 按起点旋转

| 项 | 内容 |
|---|---|
| 行为 | 以 index 为起点重新排列：先取 arr[index..] 再拼 arr[0..index)。 |
| 输入/输出 | T[] + number 输入，T[] 输出；pure（不修改入参）。 |
| 公式/常量 | len=0 返回同一引用；i=((index % len)+len)%len；slice(i).concat(slice(0,i))。 |
| 边界/错误 | 负数/越界 index 归一化；空数组返回入参引用本身（非拷贝），其余返回新数组。 |
| 样例 | [1,2,3],-1 -> [3,1,2]；[1,2,3],4 -> [2,3,1]；[],3 -> 同一 []。 |
| 验收（P1） | WP1 array.test.ts rotateFromIndex 9 用例（含同引用/新数组语义） |
| 依据 | LB/array.ts:12-22；REQ-NAV-017 消费 |

### REQ-LIB-025 putIfAbsent

| 项 | 内容 |
|---|---|
| 行为 | key 缺失或值为 null/undefined 时写入并返回 defValue，否则返回现有值。 |
| 输入/输出 | Map<K,V>（@mutates）+ key + default；pure 除参数修改。 |
| 公式/常量 | v=map.get(key)；v==null -> map.set(key,defValue), 返回 defValue。 |
| 边界/错误 | null 与 undefined 均视为缺失（null 会被替换）；bigint/对象键均可。 |
| 样例 | 空 map putIfAbsent("a",1) -> 1 且 map 有 a；已有 42 -> 返回 42 不改写。 |
| 验收（P1） | WP1 map.test.ts putIfAbsent 5 用例（缺失/已存在/null/undefined/bigint） |
| 依据 | LB/map.ts:1-9；REQ-GEN-011/REQ-PARSER 消费 |

### REQ-LIB-026 mapValues

| 项 | 内容 |
|---|---|
| 行为 | 对每个 value 应用映射函数，返回新 Map（保持 key 插入顺序）；不修改入参。 |
| 输入/输出 | ReadonlyMap<K,V> + (V)=>U；Map<K,U> 输出；pure。 |
| 公式/常量 | new Map([...map.entries()].map(([k,v])=>[k,m(v)]))。 |
| 边界/错误 | 空 map 返回空 map；重复 key 不存在（Map 语义）。 |
| 样例 | Map[a->1,b->2] 映射 v*10 -> Map[a->10,b->20]。 |
| 验收（P1） | WP1 map.test.ts mapValues 3 用例（含空 map/bigint readonly） |
| 依据 | LB/map.ts:11-16 |

### REQ-LIB-027 areSetsEqual

| 项 | 内容 |
|---|---|
| 行为 | 两集合相等判定：大小相同且 a 的每个元素都在 b 中。 |
| 输入/输出 | Set<T> x2 输入 boolean 输出；pure。 |
| 公式/常量 | size 不等 -> false；逐元素 b.has。 |
| 边界/错误 | 两空集合相等；元素顺序无关。 |
| 样例 | new Set([1,2,3]) vs new Set([3,2,1]) -> true；[1] vs [1,2] -> false。 |
| 验收（P1） | WP1 equals.test.ts 5 用例 |
| 依据 | LB/equals.ts:1-11 |

### REQ-LIB-028 集合/数组工具的顺序与引用语义

| 项 | 内容 |
|---|---|
| 行为 | 顺序契约：rotateRight/rotateFromIndex 返回新数组（除 rotateFromIndex 空数组返回同引用）；mapValues 保持 key 插入顺序；areSetsEqual 不受顺序影响。 |
| 输入/输出 | 同上；pure/常见副作用说明。 |
| 公式/常量 | 顺序 = 输入顺序（切片/entries 迭代顺序）。 |
| 边界/错误 | 调用方不得依赖未声明的引用相等，除已固化的 rotateFromIndex 空数组同引用与 rotateRight count=0 新拷贝；入参数组不被修改。 |
| 样例 | rotateFromIndex(arr,0) 与 arr 不同引用；rotateRight(arr,0) 与 arr 不同引用。 |
| 验收（P1） | WP1 array.test.ts "returns a copy when count is 0"/"returns a new array (not the same reference)"/"returns the same empty array reference"；map.test.ts "maps every value, preserving keys" |
| 依据 | LB/array.ts；LB/map.ts；P1 观察 |

## 4. 断言/前置条件/错误模型（REQ-LIB-029..035）

### REQ-LIB-029 assertExists

| 项 | 内容 |
|---|---|
| 行为 | 非空断言：返回入参（类型收窄 NonNullable）；x == null（null/undefined）时抛 Error。 |
| 输入/输出 | 任意 T + 可选 msg；NonNullable<T> 输出。 |
| 公式/常量 | if (x == null) throw new Error(msg)；注意 new Error(undefined) -> message 为空串。 |
| 边界/错误 | 0/""/false 合法（只判 nullish）；msg 缺省时空消息。 |
| 样例 | assertExists(0)=0；assertExists(null,"custom") -> Error("custom")。 |
| 验收（P1） | WP1 assert.test.ts assertExists 4 用例 |
| 依据 | LB/assert.ts:1-6；REQ-PARSER-ERR-014 |

### REQ-LIB-030 assert

| 项 | 内容 |
|---|---|
| 行为 | 条件断言（TypeScript asserts condition）：condition 为 false 抛 Error，消息固定前缀 "assertion failed: "。 |
| 输入/输出 | boolean + 可选 msg；无返回值（类型收窄）。 |
| 公式/常量 | throw new Error("assertion failed: " + msg)；msg undefined 时模板得 "assertion failed: undefined"。 |
| 边界/错误 | true 不抛错；Go 侧改为返回 error（ADR-008），消息文本一致。 |
| 样例 | assert(false,"boom") -> Error("assertion failed: boom")；assert(false) -> Error("assertion failed: undefined")。 |
| 验收（P1） | WP1 assert.test.ts assert 4 用例（含 undefined 消息） |
| 依据 | LB/assert.ts:8-13；REQ-PARSER-ERR-014；ADR-008 |

### REQ-LIB-031 Preconditions.checkArgument / checkState

| 项 | 内容 |
|---|---|
| 行为 | 前置条件断言：condition 为 false 抛 Error，消息为 msg 原样（缺省 -> 空消息）。 |
| 输入/输出 | boolean + 可选 msg；无返回值。 |
| 公式/常量 | if (!condition) throw new Error(msg)。 |
| 边界/错误 | true 不抛错；checkArgument 用于入参、checkState 用于状态，消息语义相同。 |
| 样例 | checkArgument(false,"bad argument") -> Error("bad argument")；checkArgument(false) -> Error("")。 |
| 验收（P1） | WP1 precon.test.ts 4 用例（checkArgument/checkState 各 true/false） |
| 依据 | LB/precon.ts:9-20；REQ-GEN-105 |

### REQ-LIB-032 Preconditions.checkExists

| 项 | 内容 |
|---|---|
| 行为 | 等价 assertExists 的委托（保持单一实现）。 |
| 输入/输出 | 任意 T + 可选 msg；NonNullable<T>。 |
| 公式/常量 | return assertExists(x,msg)。 |
| 边界/错误 | 同 REQ-LIB-029。 |
| 样例 | checkExists({a:1}) 返回原对象；checkExists(undefined,"missing") -> Error("missing")。 |
| 验收（P1） | WP1 precon.test.ts checkExists 2 用例 |
| 依据 | LB/precon.ts:22-24 |

### REQ-LIB-033 UnreachableError 与不可达分类

| 项 | 内容 |
|---|---|
| 行为 | 不可达分支错误：message = "unreachable value " + JSON.stringify(value)；用于 switch/联合类型收窄失败（未知 key/类型/枚举）。 |
| 输入/输出 | 任意 value；Error 子类。 |
| 公式/常量 | super("unreachable value " + JSON.stringify(x))。 |
| 边界/错误 | 对象值序列化进消息（顺序=对象属性顺序）；Go 返回哨兵 error（code unreachable），不 panic。 |
| 样例 | new UnreachableError("bogus") -> Error('unreachable value "bogus"')；{a:1} -> 'unreachable value {"a":1}'。 |
| 验收（P1） | WP1 precon.test.ts UnreachableError 2 用例；mapped-data.test.ts "throws for an unsupported map data key"/"unsupported override type"/"unsupported focus type"/"unsupported poi type"/"unsupported facility poi icon" |
| 依据 | LB/precon.ts:1-7；REQ-GEN-105；ADR-008 |

### REQ-LIB-034 错误消息黄金表与错误分类

| 项 | 内容 |
|---|---|
| 行为 | 所有显式错误的消息文本与分类固定（P1 断言已固化）：assertion-failed（assert/assertExists/reviver hex）、precondition-failed（几何入参/Preconditions）、unreachable（UnreachableError）、invalid-json（JSON 根非数组）、missing-file、missing-zip-entry、io-error、unknown-focus-city、unsupported-key。 |
| 输入/输出 | Error/LibError；Go: 每类哨兵 error + 相同消息文本。 |
| 公式/常量 | 消息样例：""（多条空消息）；"assertion failed: <msg>"；"unreachable value <json>"；"zip <path> has no entry named <name>"；missing JSON 提示与 unknown focus city 日志文本见 REQ-LIB-054/056。 |
| 边界/错误 | 调用方/测试不得依赖未列出的消息；新增错误必须登记本表并同步 IF §1 ERROR_MESSAGES。 |
| 样例 | toBigInt("zz") -> Error("assertion failed: undefined")；readArrayFile 根非数组 -> Error("")。 |
| 验收（P1） | WP1 assert.test.ts/precon.test.ts 消息用例；readers 非法数据用例；P3 TBD-LIB-008（消息黄金表全量） |
| 依据 | P1 观察（WP1 报告）；IF §1；REQ-PARSER-ERR-014；ADR-008 |

### REQ-LIB-035 process.exit 契约与 CLI 退出码映射

| 项 | 内容 |
|---|---|
| 行为 | 原实现 readMapData 在库内直接终止进程：缺少请求 JSON 文件 -> logger.error 后 exit 1；focus city 不存在 -> logger.error("unknown focus city", city) 后 exit 2。Go 实现改为返回分类 error（missing-file / unknown-focus-city），由 CLI 层映射退出码（1/2），库内不得 exit 或 panic 进程。 |
| 输入/输出 | TS: 进程退出（不可捕获）；Go: error 返回值 + CLI 映射。 |
| 公式/常量 | 退出码：0 成功；1 缺文件/其它；2 未知 focus city（唯一业务码）。 |
| 边界/错误 | TS P2 重实现允许保留 exit 以通过 P1 测试（mock 验证）；其它库函数不 exit。Go 进程顶层未捕获错误 -> exit 1（与 REQ-GEN-006 一致）。 |
| 样例 | mapDataKeys=["nodes"] 且 usa-nodes.json 缺失 -> exit 1；focus city "Atlantis" -> exit 2。 |
| 验收（P1） | WP1 mapped-data.test.ts "exits with code 1 when requested JSON files are missing"/"exits with code 2 for an unknown focus city"（process.exit mock）；P3 TBD-LIB-009（Go error→退出码） |
| 依据 | LIO/mapped-data.ts:202-205,594-604；REQ-GEN-006；REQ-CLEANUP-P1-001；REQ-CLEANUP-MAP-007；ADR-008 |

## 5. 日志（REQ-LIB-036..040）

### REQ-LIB-036 logger 实例结构

| 项 | 内容 |
|---|---|
| 行为 | 导出单例 logger（consola 实例）。内部：_logger=createConsola({formatOptions:{compact:true,colors:true,date:false}})（默认 reporter）；导出 logger=createConsola({reporters:[自定义 reporter]})。自定义 reporter 把 bigint 参数转 0x<hex>，warn/error 加紧凑前缀。 |
| 输入/输出 | 进程级单例；方法接收任意参数。 |
| 公式/常量 | 见 REQ-LIB-038 格式化规则。 |
| 边界/错误 | 两个实例共享输出通道；自定义 reporter 只处理导出实例；logger 不抛错。 |
| 样例 | logger.warn("warning:",255n) 输出 "⚠ warning: 0xff"（颜色禁用时无 ANSI）。 |
| 验收（P1） | WP1 logger.test.ts 3 用例（结构/addReporter/输出）；P3 TBD-LIB-010 |
| 依据 | LIO/logger.ts:1-30；REQ-PARSER-LOG-001；ADR-008（保原实现行为） |

### REQ-LIB-037 日志级别与过滤

| 项 | 内容 |
|---|---|
| 行为 | 级别值：fatal/error=0、warn=1、log=2、info/success/fail/ready/start/box=3、debug=4、trace=5；仅 level <= logger.level 的消息输出。默认 info(3)；NODE_ENV=test 时 consola 默认降为 warn(1)（P1 观察）；CONSOLA_LEVEL 可覆盖。 |
| 输入/输出 | logger.level 可读写；方法对应级别。 |
| 公式/常量 | 过滤：logLevel <= logger.level。 |
| 边界/错误 | 测试环境下 info/log 默认被过滤（需显式提升 level）；Go 成品按 ADR-008 保原实现行为，NFR-OBS-003 的默认 info/CODRIVER_LOG_LEVEL 归 P6。 |
| 样例 | NODE_ENV=test 下 logger.info(...) 不输出；logger.level=3 后输出。 |
| 验收（P1） | WP1 logger.test.ts "passes log/info levels through to the default logger"（显式提升 level）；P3 TBD-LIB-010 |
| 依据 | LIO/logger.ts；REQ-PARSER-LOG-002；ADR-008 Q-LIBS-04 |

### REQ-LIB-038 日志格式化（bigint/前缀/颜色）

| 项 | 内容 |
|---|---|
| 行为 | 自定义 reporter 先将参数中的 bigint 替换为 colors.yellow("0x"+hex)（小写十六进制）；warn 输出前缀 colors.yellow("⚠")；error 输出前缀 colors.red("✖")；其余级别原样交给内部 logger（compact+colors+date=false）。 |
| 输入/输出 | 任意参数 -> 输出行。 |
| 公式/常量 | typeof arg==="bigint" ? 黄色 0x<hex> : arg；warn/error 前缀字符固定。 |
| 边界/错误 | 颜色禁用（非 TTY/NO_COLOR 场景）时无 ANSI 转义码但前缀字符保留；非 bigint 参数原样透传（不 stringify）。 |
| 样例 | logger.warn("w",255n) -> "⚠ w 0xff"；logger.error("e",16n) -> "✖ e 0x10"。 |
| 验收（P1） | WP1 logger.test.ts "formats bigint arguments in warnings as hex"/"compacts error output"（经 addReporter 观察 args/level） |
| 依据 | LIO/logger.ts:11-30；REQ-GEN-007 |

### REQ-LIB-039 日志输出目标（stdout）与 P6 目标态

| 项 | 内容 |
|---|---|
| 行为 | 原实现所有级别经内部 _logger.log 输出到 stdout（warn/error 同样走 log 级别路径）。ADR-008 决策：P4/P5 保持该行为保真；REQ-NFR-OBS-003 的 error→stderr、默认 info、CODRIVER_LOG_LEVEL 列为 P6 改进（有意差异，P5 不要求）。 |
| 输入/输出 | 输出到进程 stdout。 |
| 公式/常量 | 无（实现细节）。 |
| 边界/错误 | 颜色/空行等非严格格式允许差异，但**级别**与 bigint hex 形态必须保持；P6 变更需登记 ADR。 |
| 样例 | logger.error(...) 在 P4 亦输出到 stdout（与 NFR 目标态不同）。 |
| 验收（P1） | WP1 logger.test.ts（不直接断言流，仅经 reporter 观察）；ADR-008 决策记录 |
| 依据 | LIO/logger.ts；ADR-008 Q-LIBS-04；REQ-NFR-OBS-003（P6） |

### REQ-LIB-040 Logger 公共 API 面

| 项 | 内容 |
|---|---|
| 行为 | 方法集合：fatal/error/warn/log/info/success/fail/ready/start/box/debug/trace（...args）；属性 level 可读写；addReporter/removeReporter 用于测试观察（consola API）。所有方法不抛错。 |
| 输入/输出 | 任意参数；void。 |
| 公式/常量 | 无。 |
| 边界/错误 | 日志失败不得中断业务（吞掉或走兜底）；addReporter/removeReporter 主要供测试（P1 logger 测试使用）。 |
| 样例 | logger.addReporter({log}); logger.warn(...); logger.removeReporter(...)。 |
| 验收（P1） | WP1 logger.test.ts 3 用例（addReporter 捕获 level/args） |
| 依据 | LIO/logger.ts；consola v3.4.2 API；IF §7 |

## 6. 文件源（REQ-LIB-041..045）

### REQ-LIB-041 FileSource 接口语义

| 项 | 内容 |
|---|---|
| 行为 | 只读具名文本文件源：has(name) 不抛错返回存在性；readUtf8(name) 返回 UTF-8 文本；describe() 返回人类可读标识（错误消息用）。名字为裸文件名（如 usa-roads.json）。 |
| 输入/输出 | string name -> boolean/string；FileSource 为目录或 zip 两种实现。 |
| 公式/常量 | has 不读内容；readUtf8 读全文。 |
| 边界/错误 | 描述文本原样（不做绝对化）；Go 实现需显式 Close 释放 zip 句柄（TS 无 Close）。 |
| 样例 | fromDir("/tmp/map").readUtf8("usa-roads.json")。 |
| 验收（P1） | WP1 file-source.test.ts（fromDir/fromZip 共 6 用例）；P3 TBD-LIB-011 |
| 依据 | LIO/file-source.ts:12-17；REQ-GEN-008/102；REQ-MAP-022 |

### REQ-LIB-042 fromDir 目录文件源

| 项 | 内容 |
|---|---|
| 行为 | 目录实现：has=fs.existsSync(path.join(dir,name))；readUtf8=fs.readFileSync(path.join(dir,name),"utf-8")；describe=dir 原样。 |
| 输入/输出 | dir 字符串 -> FileSource；构造无 IO，每次调用重新查文件系统。 |
| 公式/常量 | path.join(dir,name)（不做路径穿越校验/规范化）。 |
| 边界/错误 | 文件缺失：has=false；readUtf8 透传宿主 fs 异常（如 ENOENT）；UTF-8 解码由 Node 完成。 |
| 样例 | fromDir(dir).has("missing.json")=false；readUtf8("missing.json") 抛 ENOENT。 |
| 验收（P1） | WP1 file-source.test.ts "resolves names inside a directory"/"reads utf-8 content"/"propagates errors when a file is missing" |
| 依据 | LIO/file-source.ts:19-25 |

### REQ-LIB-043 fromZip zip 文件源

| 项 | 内容 |
|---|---|
| 行为 | zip 实现：构造时解析整个归档；条目按 path.basename(entryName) 索引（"subset/usa-roads.json" 可由 "usa-roads.json" 读取）；目录条目跳过；readUtf8=entry.getData().toString("utf-8")；describe=zipPath 原样。 |
| 输入/输出 | zipPath -> FileSource；@stateful（驻留内存）。 |
| 公式/常量 | entriesByName.set(path.basename(entry.entryName), entry)。 |
| 边界/错误 | 同名 basename 后写覆盖先写（Map 语义，登记 Q-LIBS-05）；无效 UTF-8 由 Node 替换 U+FFFD（不抛错）；构造失败（非 zip/损坏）抛错。 |
| 样例 | zip 内含 subset/a.json -> has("a.json")=true；has("subset/a.json")=false。 |
| 验收（P1） | WP1 file-source.test.ts "indexes zip entries by basename (root and nested)"/"skips directory entries" |
| 依据 | LIO/file-source.ts:27-47；REQ-GEN-102 |

### REQ-LIB-044 FileSource 缺失条目错误消息

| 项 | 内容 |
|---|---|
| 行为 | zip 实现读取不存在的条目抛 Error，消息固定："zip <zipPath> has no entry named <name>"。 |
| 输入/输出 | name -> Error。 |
| 公式/常量 | throw new Error("zip " + zipPath + " has no entry named " + name)。 |
| 边界/错误 | 目录实现的缺失文件错误来自宿主 fs（ENOENT），消息不固定（Go 需保留可诊断性）。 |
| 样例 | fromZip("/tmp/a.zip").readUtf8("missing.json") -> Error("zip /tmp/a.zip has no entry named missing.json")。 |
| 验收（P1） | WP1 file-source.test.ts "throws a descriptive error for missing entries"；P3 TBD-LIB-008 |
| 依据 | LIO/file-source.ts:36-45；IF §1 ERROR_MESSAGES |

### REQ-LIB-045 FileSource 平台无关与路径语义

| 项 | 内容 |
|---|---|
| 行为 | 实现不按 process.platform 分支；路径用 path.join；zip 条目名使用 "/" 分隔（path.basename 跨平台可解析）。 |
| 输入/输出 | 同 REQ-LIB-041..044。 |
| 公式/常量 | path.join / path.basename（Node 跨平台语义）。 |
| 边界/错误 | 目录实现不做穿越校验（name 由调用方构造）；Go 用 filepath.Join/path.Base 须保持等价（Windows/Linux 由 P6 CI 验证）。 |
| 样例 | Windows 下 fromDir("C:\\map") 仍按 basename 语义解析 zip。 |
| 验收（P1） | WP1 file-source.test.ts（macOS 执行）；P3 TBD-LIB-011；P6 CI 平台矩阵 |
| 依据 | LIO/file-source.ts；REQ-GEN-104；ADR-001 |
## 7. graph / roundabouts 读取（REQ-LIB-046..051）

### REQ-LIB-046 readGraphData 读取与日志

| 项 | 内容 |
|---|---|
| 行为 | 读取 <map>-graph.json：input 为 string 时 fromDir(input)，否则直接用 FileSource；readUtf8 + JSON.parse(reviver)；日志 "reading <map> graph data..."、graph 节点数、service area 数。 |
| 输入/输出 | string|FileSource + MapKind -> GraphData 容器（GraphDataView）；@stateful（同步 IO+日志）。 |
| 公式/常量 | 文件名 "<map>-graph.json"；graph=Map<bigint,Neighbors>、serviceAreas=Map<bigint,ServiceArea>。 |
| 边界/错误 | 缺文件/非法 JSON -> 宿主/JSON 错误透传；非法 hex -> 断言错误。 |
| 样例 | readGraphData("/data","usa") -> {graph:Map(1),serviceAreas:Map(1)}。 |
| 验收（P1） | WP1 graph-data.test.ts "reads and revives graph data from a directory path"/"reads graph data from a FileSource" |
| 依据 | LIO/graph-data.ts:10-28；REQ-GEN-102；REQ-MAP-016/022；IF §9 |

### REQ-LIB-047 graph reviver 规则

| 项 | 内容 |
|---|---|
| 行为 | JSON.parse reviver（自底向上）：key=="graph" 且值为 [hexUid,neighbors][] -> Map<bigint,Neighbors>；key=="serviceAreas" 且值为 [hexUid,area][] -> Map<bigint,ServiceArea>；key=="facilities" 且值为数组 -> Set；key=="uid" 或以 "Uid" 结尾 -> bigint；其余原样。 |
| 输入/输出 | JSON 文本 -> 内存结构。 |
| 公式/常量 | BigInt("0x"+hex)；非匹配形状原样返回（宽松）。 |
| 边界/错误 | 形状不符（非数组/首元素非数组）不转换（数据非法时类型谎言，P5 视为无效输入）；非法 hex 断言抛错。 |
| 样例 | {"graph":[["1a",[]]],"facilities":["gas_ico"]} -> graph Map key 26n，facilities Set。 |
| 验收（P1） | WP1 graph-data.test.ts "reads and revives graph data from a directory path"/"handles graph data whose keyed collections are not arrays" |
| 依据 | LIO/graph-data.ts:30-55；REQ-GEN-102；REQ-MAP-016/017/018 |

### REQ-LIB-048 graph 读取错误分类

| 项 | 内容 |
|---|---|
| 行为 | 错误：文件缺失（目录->ENOENT / zip->REQ-LIB-044 消息）、JSON 语法错、非法 uid hex（assertion-failed）。 |
| 输入/输出 | 同上。 |
| 公式/常量 | 断言消息 "assertion failed: undefined"（assert 无 msg）。 |
| 边界/错误 | 错误不吞、不降级（与 REQ-GEN-105 一致）。 |
| 样例 | {"graph":[],"badUid":"zz"} -> 断言错误。 |
| 验收（P1） | WP1 graph-data.test.ts "throws for a non-string uid"/"throws for a non-hex uid" |
| 依据 | LIO/graph-data.ts；REQ-GEN-105；REQ-LIB-034 |

### REQ-LIB-049 readRoundaboutsData 读取与 descsIndex

| 项 | 内容 |
|---|---|
| 行为 | 读取 <map>-roundabouts.json；reviver 转换后构建 descsIndex：遍历每个 desc 的 paths keys（入口 uid）-> desc 下标；日志 reading/prefab token 数/description 数。 |
| 输入/输出 | string|FileSource + MapKind -> RoundaboutData 容器（RoundaboutDataView）；@stateful。 |
| 公式/常量 | descsIndex.set(entranceUid, i)；同 entrance 后出现的 desc 覆盖先出现的。 |
| 边界/错误 | 文件缺失/非法 JSON/非法 hex 抛错；空 descs -> 空 Index。 |
| 样例 | descs[0].paths 入口 aa、descs[1] 入口 cc -> descsIndex{aa:0,cc:1}。 |
| 验收（P1） | WP1 roundabouts-data.test.ts "reads and revives roundabout data from a directory path"/"reads roundabout data from a FileSource" |
| 依据 | LIO/roundabouts-data.ts:6-38；REQ-GEN-102；REQ-NAV-021；IF §9 |

### REQ-LIB-050 roundabouts reviver 规则

| 项 | 内容 |
|---|---|
| 行为 | reviver：key=="prefabTokens" 且值为数组 -> Set；key=="paths" 且值为 [hex,[hex,exit][]][] -> Map<bigint,Map<bigint,RoundaboutExit>>；key=="cycleNodeUids" 且值为数组 -> bigint[]（非数组断言失败）；其余原样。 |
| 输入/输出 | JSON -> 内存。 |
| 公式/常量 | BigInt("0x"+hex) 逐项。 |
| 边界/错误 | 非数组 prefabTokens/paths 原样返回（宽松）；cycleNodeUids 非数组 -> 断言错误；非法 hex -> 断言错误。 |
| 样例 | cycleNodeUids ["01","02"] -> [1n,2n]；paths [["aa",[["bb",{exitIndex:1,...}]]]]。 |
| 验收（P1） | WP1 roundabouts-data.test.ts "passes through non-array prefabTokens and paths values"/"throws when cycleNodeUids is not an array"/"throws for a non-hex cycle node uid" |
| 依据 | LIO/roundabouts-data.ts:40-69；REQ-GEN-102/096；REQ-NAV-021 |

### REQ-LIB-051 read*FromZip 便捷函数

| 项 | 内容 |
|---|---|
| 行为 | readGraphDataFromZip/readRoundaboutsDataFromZip = fromZip(zipPath) + 对应 read*（FileSource 路径）。 |
| 输入/输出 | zipPath + MapKind -> 容器；@stateful。 |
| 公式/常量 | readX(fromZip(zipPath), map)。 |
| 边界/错误 | zip 缺条目 -> REQ-LIB-044 消息；构造失败透传。 |
| 样例 | readRoundaboutsDataFromZip("usa.zip","usa")。 |
| 验收（P1） | WP1 graph-data.test.ts "reads graph data from a zip archive"；roundabouts-data.test.ts "reads roundabout data from a zip archive" |
| 依据 | LIO/graph-data.ts:10-15；LIO/roundabouts-data.ts:6-11 |

## 8. parser JSON 地图数据读取（REQ-LIB-052..065）

### REQ-LIB-052 MapDataKey 25 键与文件命名

| 项 | 内容 |
|---|---|
| 行为 | parser JSON 共 25 个 key（achievements/cities/companies/companyDefs/countries/cutscenes/dividers/elevation/ferries/mapAreas/mileageTargets/modelDescriptions/cargoes/models/nodes/pois/prefabDescriptions/prefabs/roadLooks/roads/routes/trajectories/triggers/signDescriptions/signs）；文件名 "<map>-<key>.json"（UTF-8 JSON 数组）。 |
| 输入/输出 | 目录/zip + mapDataKeys -> 读取文件。 |
| 公式/常量 | toJsonFilePath(key) = map + "-" + key + ".json"。 |
| 边界/错误 | 未知 key 且文件存在 -> switch default UnreachableError("unreachable value ...")；重复 keys 去重（Set）。 |
| 样例 | usa-roads.json、europe-cities.json。 |
| 验收（P1） | WP1 mapped-data.test.ts "reads every supported map data key from a directory"/"throws for an unsupported map data key" |
| 依据 | LIO/mapped-data.ts:45,130-160,258-268；REQ-GEN-008；REQ-PARSER OUT-001/002 |

### REQ-LIB-053 恒读 cities/companies 与请求文件校验

| 项 | 内容 |
|---|---|
| 行为 | cities 与 companies 两个文件**无论 mapDataKeys 是否包含**都读取（focus 与公司一致性需要）；请求的每个 key 文件必须存在。 |
| 输入/输出 | 同上。 |
| 公式/常量 | checkJsonFilesPresent(source,map,new Set(mapDataKeys))。 |
| 边界/错误 | 请求列表为空 -> Preconditions.checkArgument 抛错（空消息）；cities/companies 缺失同样报缺失文件。 |
| 样例 | mapDataKeys=["nodes"] 时仍读取 usa-cities.json/usa-companies.json。 |
| 验收（P1） | WP1 mapped-data.test.ts "throws when mapDataKeys is empty"/"exits with code 1 when requested JSON files are missing"；P3 TBD-LIB-012 |
| 依据 | LIO/mapped-data.ts:149-151,191,218-222,586-604；REQ-GEN-008 |

### REQ-LIB-054 缺失文件错误（exit 1）

| 项 | 内容 |
|---|---|
| 行为 | 所需 JSON 文件缺失：logger.error("missing JSON files in", describe, 缺失列表, "re-export JSON files using parser and try again.") 后 process.exit(1)（TS）。Go: 返回 missing-file error；CLI 映射退出码 1。 |
| 输入/输出 | 同上。 |
| 公式/常量 | 缺失列表按请求 key 过滤后 join(", ")。 |
| 边界/错误 | 消息含原样 describe（目录或 zip 路径）；排序=请求 key 顺序（Set 顺序）。 |
| 样例 | 输出示例：missing JSON files in /tmp/x  usa-nodes.json ...。 |
| 验收（P1） | WP1 mapped-data.test.ts "exits with code 1 when requested JSON files are missing"（mock process.exit） |
| 依据 | LIO/mapped-data.ts:586-604；REQ-GEN-006/008；ADR-008 |

### REQ-LIB-055 mapped-data reviver 与例外文件

| 项 | 内容 |
|---|---|
| 行为 | 除 elevation/prefabDescriptions（无通用 reviver）与 nodes（无 reviver 但手工转换 uid/forwardItemUid/backwardItemUid）外，readArrayFile 使用 bigintReviver：uid/*Uid -> bigint，*Uids -> bigint[]。 |
| 输入/输出 | JSON 数组 -> 对象数组。 |
| 公式/常量 | reviver 选择：basename 以 elevation/prefabDescriptions/nodes 结尾 -> undefined；否则 bigintReviver。 |
| 边界/错误 | JSON 根非数组 -> Error("")；非法 hex / 非数组 *Uids -> 断言错误。 |
| 样例 | nodes 的 uid "01" -> 1n（手工）；roads 的 startNodeUid -> bigint（reviver）。 |
| 验收（P1） | WP1 mapped-data.test.ts "throws when a requested JSON file does not contain an array"/"throws for a non-string uid field"/"non-hex uid field"/"non-array *Uids field" |
| 依据 | LIO/mapped-data.ts:611-659；REQ-GEN-009 |

### REQ-LIB-056 focus city 解析

| 项 | 内容 |
|---|---|
| 行为 | focus.type=city：在 allCities 中按 name.toLowerCase()===city.toLowerCase() 优先匹配，否则 token.startsWith(city.toLowerCase())；找到后 focusCoords=[city.x,city.y]、focusCity=city.name；找不到 -> logger.error("unknown focus city", city) + exit 2（TS）/ unknown-focus-city error（Go）。 |
| 输入/输出 | FocusOptions + cities -> focusCoords/focusCity。 |
| 公式/常量 | 见行为（大小写不敏感；token 前缀）。 |
| 边界/错误 | 无匹配 -> exit 2/error；name 与 token 同时可能匹配时优先 name。 |
| 样例 | city "Alpha"/"aLpHa" -> 命中 name；"city_beta" -> token 前缀命中。 |
| 验收（P1） | WP1 mapped-data.test.ts "focuses on a city matched by name"/"focuses on a city matched by token prefix"/"exits with code 2 for an unknown focus city"/"throws for an unsupported focus type" |
| 依据 | LIO/mapped-data.ts:191-216；REQ-GEN-010；ADR-008 |

### REQ-LIB-057 focus 半径表（逐 key 过滤）

| 项 | 内容 |
|---|---|
| 行为 | focus 设置后按 distance([x,y],focus) <= radius+padding 过滤：nodes padding 1000；mapAreas padding 200；roads/ferries/prefabs/signs/companies/models/dividers/pois/cities/elevation padding 0；countries/companyDefs 不按位置（按过滤后 cities 的 countryTokens/cityTokens 派生）；achievements/trajectories/triggers/cutscenes/routes/mileageTargets/roadLooks/prefabDescriptions/modelDescriptions/cargoes/signDescriptions 全量。 |
| 输入/输出 | 同上。 |
| 公式/常量 | focusXY / focusXYPlus(padding) / focusXYArray（elevation 取前两维）。 |
| 边界/错误 | 无 focus 时全部返回；负坐标正常；距离=欧氏（REQ-LIB-013）。 |
| 样例 | focus=(100,100),r=500 -> nodes 保留 <=1500、mapAreas <=700、roads <=500。 |
| 验收（P1） | WP1 mapped-data.test.ts "focuses on coordinates and filters every focused data type" |
| 依据 | LIO/mapped-data.ts:234-249,261-528；REQ-GEN-010 |

### REQ-LIB-058 includeHiddenRoadsAndPrefabs

| 项 | 内容 |
|---|---|
| 行为 | false（默认）：roads 仅保留 !hidden；prefabs 保留 !hidden 或公司 prefab（isCompanyPrefab，公司预制件永不因 hidden 被删）。true：全部保留。该开关只影响 hidden 过滤，不影响 focus 位置过滤。 |
| 输入/输出 | ReadMapDataOptions.includeHiddenRoadsAndPrefabs。 |
| 公式/常量 | roads: (includeHidden || !r.hidden) && focusXY(r)；prefabs: (includeHidden || isCompanyPrefab || !p.hidden) && focusXY(p)。 |
| 边界/错误 | 包含 hidden prefab 时其引用节点也进入引用集（影响 nodes 裁剪）。 |
| 样例 | hidden road 11 默认被删，includeHidden=true 时保留。 |
| 验收（P1） | WP1 mapped-data.test.ts "keeps hidden roads and prefabs when includeHiddenRoadsAndPrefabs is set" |
| 依据 | LIO/mapped-data.ts:270-320；REQ-GEN-011 |

### REQ-LIB-059 dataOverrides forceSecret

| 项 | 内容 |
|---|---|
| 行为 | 可选 dataOverridesJsonPath：fromDir(dirname)+basename 读取 JSON 数组；每项 {type:"forceSecret", comment, roadAndPrefabUids:[hex]}；命中 uid 的 roads/prefabs 复制并置 secret:true、删除 hidden；日志 "loading forceSecret override: <comment>"；其它 type -> UnreachableError。 |
| 输入/输出 | JSON 文件 -> 转换后的 roads/prefabs。 |
| 公式/常量 | roadAndPrefabUids 经 *Uids reviver -> bigint[]；maybeForceSecret：命中 -> {...x, hidden:undefined, secret:true}。 |
| 边界/错误 | 文件不存在/非数组 -> 读文件/readArrayFile 错误；未知 type -> unreachable。 |
| 样例 | override [{type:"forceSecret",comment:"Park",roadAndPrefabUids:["10","bb"]}]。 |
| 验收（P1） | WP1 mapped-data.test.ts "applies forceSecret overrides from a JSON file"/"throws for an unsupported override type" |
| 依据 | LIO/mapped-data.ts:159-189；REQ-GEN-012 |

### REQ-LIB-060 nodes 引用裁剪

| 项 | 内容 |
|---|---|
| 行为 | 收集引用节点 uid（roads 起终点、ferries nodeUid+connections.nodeUid、prefabs nodeUids、signs/models/companies/cutscenes nodeUid、mapAreas/trajectories/triggers nodeUids、dividers 起终点、mileageTargets.nodeUid（非空）、pois landmark/road nodeUid 与 parking_ico itemNodeUids）；仅当请求含 nodes 且引用集非空时删除未引用节点，并日志 preserved R/T (P%) nodes。 |
| 输入/输出 | nodes Map（@mutates 删除）。 |
| 公式/常量 | percent = Math.round(R/T*100)；仅 R>0 时记录。 |
| 边界/错误 | nodes 未请求或引用集为空 -> 不裁剪；Map.delete 保持剩余节点原顺序。 |
| 样例 | 339 道路引用 210/2389 节点 -> preserved 210/2389 (9%)。 |
| 验收（P1） | WP1 mapped-data.test.ts "skips node pruning when no nodes are referenced"；"reads every supported map data key"（nodes size 断言） |
| 依据 | LIO/mapped-data.ts:258,279-500,560-576；REQ-GEN-011 |

### REQ-LIB-061 companies 与 prefabs 一致性裁剪

| 项 | 内容 |
|---|---|
| 行为 | 同时请求 companies 且（prefabs 或 nodes）时：prefabUid 不在 prefabs 集合（prefabs 未请求视为空集）的公司被删除，并删除其 nodeUid 对应节点。 |
| 输入/输出 | companies/nodes/prefabs Map（@mutates）。 |
| 公式/常量 | if (!prefabsMap.has(company.prefabUid)) { nodesMap.delete(company.nodeUid); companiesMap.delete(company.uid); }。 |
| 边界/错误 | 既无 prefabs 也无 nodes -> 整个一致性阶段跳过；companies 未请求 -> 跳过。 |
| 样例 | c2.prefabUid=bc 且 prefabs 无 bc -> c2 与其 node 被删。 |
| 验收（P1） | WP1 mapped-data.test.ts "drops companies whose prefab is absent (no prefabs requested)"/"prunes dangling companies when prefabs are requested without nodes"/"skips the company consistency pass when neither prefabs nor nodes are requested" |
| 依据 | LIO/mapped-data.ts:530-548；REQ-GEN-011 |

### REQ-LIB-062 MappedData 形状与键类型

| 项 | 内容 |
|---|---|
| 行为 | readMapData 返回 {map, ...请求 key}：pois/elevation 为数组；其余为 Map。uid 类 key（companies/cutscenes/dividers/mapAreas/models/nodes/prefabs/roads/trajectories/triggers/signs）键为 bigint；token 类 key（achievements/cities/companyDefs/countries/ferries/mileageTargets/modelDescriptions/cargoes/prefabDescriptions/roadLooks/routes/signDescriptions）键为 string。 |
| 输入/输出 | 同上。 |
| 公式/常量 | MAP_DATA_KEY_KINDS 表（25 key）。 |
| 边界/错误 | 空数组 -> 空 Map/数组；消费者只读（不可变契约）。 |
| 样例 | mappedData.roads.get(0x14n) 返回道路；mappedData.pois.length。 |
| 验收（P1） | WP1 mapped-data.test.ts "reads every supported map data key from a directory"（Map/数组/键类型断言） |
| 依据 | LIO/mapped-data.ts:11-98；REQ-GEN-013；REQ-MAP-023；IF §10 |

### REQ-LIB-063 重复键与顺序语义

| 项 | 内容 |
|---|---|
| 行为 | Map 插入顺序 = 输入 JSON 数组顺序；重复 key 后者覆盖值但保留首次插入位置（JS Map.set 语义）。 |
| 输入/输出 | 同上。 |
| 公式/常量 | new Map(arr.map(...))。 |
| 边界/错误 | 重复 key 不报错；顺序影响下游输出特征顺序（REQ-GEN-103 确定性）。 |
| 样例 | [{uid:"1a",a},{uid:"1a",b}] -> 单条，值为 b，位置不变。 |
| 验收（P1） | WP1 mapped-data.test.ts "reads every supported map data key from a directory"（Map 键顺序断言）；P3 TBD-LIB-013 |
| 依据 | LIO/mapped-data.ts:582-584；REQ-GEN-013/103；REQ-PARSER-ASM-023 |

### REQ-LIB-064 readMapData 输入源与 map 参数

| 项 | 内容 |
|---|---|
| 行为 | input 为 string 时 fromDir(input)，否则直接使用传入 FileSource（含 zip）；map 参数决定文件名前缀与投影日志（usa/europe）。readMapDataFromZip = readMapData(fromZip(zipPath), map, options)。 |
| 输入/输出 | string|FileSource + MapKind + options。 |
| 公式/常量 | typeof input === "string" ? fromDir(input) : input。 |
| 边界/错误 | zip 缺条目 -> REQ-LIB-044 消息；map 值类型错误由 TS 编译期拦截（Go 校验 error）。 |
| 样例 | readMapDataFromZip("usa.zip","usa",{mapDataKeys:["roads"]})。 |
| 验收（P1） | WP1 mapped-data.test.ts "reads map data from a FileSource"/"reads map data from a zip archive"/"reads europe map data (ets2 projection branch)" |
| 依据 | LIO/mapped-data.ts:130-160；REQ-GEN-008；REQ-MAP-023 |

### REQ-LIB-065 readMapData 日志

| 项 | 内容 |
|---|---|
| 行为 | 日志（非严格文本契约）："reading <map> map JSON files..."；focus 时 "focusing on <city|coords> <wgs84> (<r> meters)"；每 key 条目数 info（Map size 或数组 length）；nodes 裁剪百分比；forceSecret load 日志。 |
| 输入/输出 | stdout（经 logger）。 |
| 公式/常量 | focus 日志的 wgs84 坐标保留 3 位小数（Number(n.toFixed(3))）。 |
| 边界/错误 | 日志不得影响返回值；测试环境 info 可能被过滤（NODE_ENV=test）。 |
| 样例 | focusing on [100,100] [-96.05,38.5] (500 meters)。 |
| 验收（P1） | WP1 mapped-data.test.ts（执行路径覆盖；日志文本非断言）；P3 TBD-LIB-014 |
| 依据 | LIO/mapped-data.ts:225-232,251,550-575；REQ-GEN-007 |

## 9. 序列化 / 写文件（REQ-LIB-066..073）

### REQ-LIB-066 writeArrayFile

| 项 | 内容 |
|---|---|
| 行为 | JSON.stringify(array, null, 2) 覆盖写文件（2 空格缩进，无尾随换行）。 |
| 输入/输出 | 数组 + 路径 -> 文件；@stateful @mutates。 |
| 公式/常量 | fs.writeFileSync(outputFile, JSON.stringify(array,null,2))。 |
| 边界/错误 | 不传 replacer，Set/Map 会被序列化为 {}（契约：仅传数组）；目录不存在/无权限 -> fs 异常；已存在则覆盖。 |
| 样例 | [{token:"a"}] -> 5 行 JSON（末尾无换行）。 |
| 验收（P1） | WP1 write.test.ts "writes a pretty-printed JSON array"/"overwrites an existing file" |
| 依据 | LIO/write.ts:8-14；REQ-GEN-015；REQ-PARSER SER-01 |

### REQ-LIB-067 writeGraphFile replacer

| 项 | 内容 |
|---|---|
| 行为 | JSON.stringify(graph, graphSerializer, 2)：任意深度 key=="distance" 且值为 number -> Number(value.toFixed(2))；Set -> 数组（插入序）；Map -> entries 数组（插入序，bigint 键经 toJSON -> hex）；其余原样。 |
| 输入/输出 | GraphData 容器 + 路径 -> 文件。 |
| 公式/常量 | Number(v.toFixed(2))；[...set]；[...map.entries()]。 |
| 边界/错误 | distance 舍入按 ECMA toFixed（REQ-LIB-071）；NaN/Infinity 会变 null（应避免）；无尾随换行；Top keys graph/serviceAreas。 |
| 样例 | {graph:Map[[1n,[{distance:1.23456}]]]} -> distance 1.23。 |
| 验收（P1） | WP1 write.test.ts "serializes maps, sets, and rounds numeric distances"/"preserves distances that already have two decimals" |
| 依据 | LIO/write.ts:16-18,67-78；REQ-GEN-015；REQ-MAP-016 |

### REQ-LIB-068 writeRoundaboutsFile

| 项 | 内容 |
|---|---|
| 行为 | JSON.stringify(roundabouts, serializer, 2)：Set -> 数组；Map -> entries 数组；bigint -> hex；distance 不取整。 |
| 输入/输出 | {prefabTokens:Set<string>, descs:RoundaboutDesc[]} + 路径 -> 文件。 |
| 公式/常量 | replacer: value instanceof Set -> [...]; value instanceof Map -> [...entries]; else value。 |
| 边界/错误 | 嵌套 Map<bigint,Map<bigint,exit>> -> 嵌套 entries 数组；2 空格缩进；无尾随换行。 |
| 样例 | descs[0].paths -> [["aa",[["bb",{exitIndex:1,...}]]]]。 |
| 验收（P1） | WP1 write.test.ts "serializes sets and nested maps into entries arrays" |
| 依据 | LIO/write.ts:20-40；REQ-GEN-015/096 |

### REQ-LIB-069 writeGeojsonFile 逐行格式

| 项 | 内容 |
|---|---|
| 行为 | 手工逐行写 GeoJSON（非 JSON.stringify(fc)）：第 1 行 "{"；第 2 行 "type": "FeatureCollection",；第 3 行 "features":[；每个 feature 一行 JSON.stringify(feature)（除最后一个外行尾加逗号）；最后两行 "]"、"}"；每行以 LF 结尾；features 为空时第 3 行后直接 "]"。 |
| 输入/输出 | 路径 + FeatureCollection -> UTF-8 文件。 |
| 公式/常量 | 同步 openSync("w")/writeSync(pos,encoding)/closeSync；pos 按字节累加。 |
| 边界/错误 | 已存在文件被覆盖（非追加）；不做几何/属性校验；目录不存在 -> fs 异常；输出可被 JSON.parse。 |
| 样例 | 2 features -> 7 行（第 4 行带逗号，末行 "}"+LF）。 |
| 验收（P1） | WP1 write.test.ts "streams a feature collection, one feature per line"/"writes an empty feature collection"/"truncates an existing file" |
| 依据 | LIO/write.ts:42-65；REQ-GEN-014；REQ-MAP-003 |

### REQ-LIB-070 序列化中的 bigint hex

| 项 | 内容 |
|---|---|
| 行为 | 所有写出函数中的 bigint 经 §0.3 全局补丁序列化为小写 hex 字符串（TS）；Go 用 UID 类型自定义 MarshalJSON。 |
| 输入/输出 | 同上。 |
| 公式/常量 | JSON 中见 '"1a2b"'（无 0x）。 |
| 边界/错误 | 依赖 write.ts 模块加载副作用（import io 即安装）；Go 无此依赖。 |
| 样例 | writeGraphFile 的 Map 键 255n -> "ff"。 |
| 验收（P1） | WP1 write.test.ts "serializes bigints as hex strings"/"serializes bigint entries as hex strings"；graph/roundabouts 序列化用例 |
| 依据 | LIO/write.ts:80-93；REQ-PARSER-OUT-003；ADR-008 |

### REQ-LIB-071 distance 舍入 ECMA toFixed 黄金向量（Q-LIBS-08）

| 项 | 内容 |
|---|---|
| 行为 | writeGraphFile 的 distance 舍入必须等价 ECMA-262 Number.prototype.toFixed(2) 后再 Number()；Go 不得直接用 strconv.FormatFloat（0.125 分歧）。 |
| 输入/输出 | number -> number（JSON 数值）。 |
| 公式/常量 | 黄金向量：1.23456->1.23；1.005->1；1.015->1.01；2.675->2.67；12.5->12.5；0.125->0.13；-1.005->-1；-0.125->-0.13；1e-7->0；123456789.98765->123456789.99。 |
| 边界/错误 | 平局（0.125）ECMA 取较大 n；负值对称；Go 需实现 ECMA 算法或以十进制字符串规则模拟。 |
| 样例 | IF §11 TO_FIXED_2_GOLDEN 表 / INTERFACE-MAP-LIBS §6.3。 |
| 验收（P1） | WP1 write.test.ts distance 两用例（部分固化）；P3 TBD-LIB-015（黄金向量全表，P4 必过） |
| 依据 | LIO/write.ts:66-78；REQ-GEN-015；ADR-008 Q-LIBS-08；IF §11 |

### REQ-LIB-072 确定性 / 幂等 / 非原子

| 项 | 内容 |
|---|---|
| 行为 | 同输入同参数 -> 同输出（无时间戳/随机）；重复执行覆盖同一文件、不追加、不因已存在而失败；写操作非原子（失败可能留下部分文件），并发同目录最后写者胜。 |
| 输入/输出 | 同上。 |
| 公式/常量 | Map/Set 遍历顺序 = 插入序；JSON.stringify 键序不承诺（消费方按 key 访问）。 |
| 边界/错误 | Go 是否改原子写（临时文件+rename）需 P2 决策（Q-LIBS-06 未决）；若改，登记 P5 有意差异。 |
| 样例 | 连续两次 writeGeojsonFile 同输入 -> 字节一致。 |
| 验收（P1） | WP1 write.test.ts "overwrites an existing file"/"truncates an existing file"；P3 TBD-LIB-016（字节一致性） |
| 依据 | LIO/write.ts；REQ-GEN-103；REQ-PARSER-LOG-005 |

### REQ-LIB-073 文本编码与换行

| 项 | 内容 |
|---|---|
| 行为 | 输出 UTF-8、无 BOM；换行仅 LF（0x0A）；writeArrayFile/writeGraphFile/writeRoundaboutsFile 无尾随换行；writeGeojsonFile 每行含 LF 且文件以 "}"+LF 结束。 |
| 输入/输出 | 同上。 |
| 公式/常量 | javaScript "\n"（U+000A）；禁止 CRLF。 |
| 边界/错误 | Windows 平台也不得写 CRLF（treated as 契约；P6 CI 验证）。 |
| 样例 | writeArrayFile 产物末尾字符为 "]"（无 LF）。 |
| 验收（P1） | WP1 write.test.ts 精确字符串断言（geojson 逐行）；P3 TBD-LIB-016 |
| 依据 | LIO/write.ts；REQ-PARSER SER-06；REQ-GEN-014/015 |

## 10. 公共面 / 平台 / 非功能（REQ-LIB-074..079）

### REQ-LIB-074 io/index 模块公共面与副作用

| 项 | 内容 |
|---|---|
| 行为 | 运行时 re-export：fromDir、fromZip、readGraphData、readGraphDataFromZip、readMapData、readMapDataFromZip、readRoundaboutsData、readRoundaboutsDataFromZip、writeArrayFile、writeGeojsonFile、writeGraphFile、writeRoundaboutsFile；类型 re-export：FileSource、FocusOptions、MapDataKeys、MappedData、MappedDataForKeys。import 该模块会装载 write.ts 并安装全局 BigInt 补丁（TS 遗留副作用）。 |
| 输入/输出 | 模块导入/导出。 |
| 公式/常量 | 无逻辑；纯聚合 + 副作用。 |
| 边界/错误 | Go 无 index 包也无副作用；UID codec 显式（ADR-008）。 |
| 样例 | import { readMapData, writeGeojsonFile } from "@truckermudgeon/io"。 |
| 验收（P1） | WP1 index.test.ts "re-exports the public api"/"exposes a working fromDir implementation" |
| 依据 | LIO/index.ts:1-21；REQ-GEN-008/009/014/015 |

### REQ-LIB-075 平台无关性（base/io）

| 项 | 内容 |
|---|---|
| 行为 | base 与 io 不含 process.platform 分支；路径用 path.join/path.basename；同步 fs API；不联网、不写用户目录（由调用方给定路径）；zip 用 adm-zip（Go: archive/zip）。 |
| 输入/输出 | 同上。 |
| 公式/常量 | 无平台条件分支。 |
| 边界/错误 | Windows/Linux 行为由 P6 CI 矩阵验证；路径分隔符差异由 path API 吸收；zip 条目名统一 "/"。 |
| 样例 | 同一测试在 macOS/Windows 均执行（P6）。 |
| 验收（P1） | WP1 全部测试（macOS 执行，无平台分支断言）；P3/P6 平台矩阵 |
| 依据 | LIO/*、LB/*；REQ-GEN-104；ADR-001 |

### REQ-LIB-076 时序工具（throttle/delay/debounce/text）与 Go 范围

| 项 | 内容 |
|---|---|
| 行为 | throttle：等待窗口内返回 undefined 且不执行；命中返回 callback 结果。delay：setTimeout(ms) 后 resolve（0 也异步）。debounce：每次重置计时器，静默 delayMs 后以最后参数执行。formatOrdinal：英文序数（Intl.PluralRules en-US ordinal 规则）。 |
| 输入/输出 | 函数/回调 + ms -> 函数/Promise/string；@stateful（throttle/debounce）。 |
| 公式/常量 | throttle: wait 标志 + setTimeout 复位；formatOrdinal: 11/12/13->th，末位 1/2/3->st/nd/rd，其余 th。 |
| 边界/错误 | 仅 throttle 产品可达（detect-theme-mode-events 1 处）；delay/debounce/text 当前不可达。Go 侧建议：仅实现 throttle 语义（按需），其余不实现；TS 重实现保留全部（ADR-008 保真）。 |
| 样例 | throttle(fn,100) 连续两次调用第二次返回 undefined；delay(0) 下一宏任务 resolve。 |
| 验收（P1） | 既有 delay.test.ts（4 用例，P1 之前存在）；throttle 无 WP1 直接用例（WP3 间接）；P3 TBD-LIB-017 |
| 依据 | LB/throttle.ts:1-17；LB/delay.ts:1-2；LB/debounce.ts:1-12；LB/text.ts:1-15；REQ-NAV-051 |

### REQ-LIB-077 性能基线

| 项 | 内容 |
|---|---|
| 行为 | 性能基线（本机 macOS arm64，真实 ATS parser 数据）：全量 readMapData+generateGraph ~5.3s（66,656 节点、571 service areas、274,758 debug feature）；graph JSON 38MB、geojson 33MB；P1 单测试文件 <60s。 |
| 输入/输出 | 同上。 |
| 公式/常量 | 无（基线参考）。 |
| 边界/错误 | Go 版不劣化到不可用；P5 记录实测（非门禁数值，除非 NFR 另定）。 |
| 样例 | WP5 graph-real 实测 ~4-5s。 |
| 验收（P1） | P1 报告基线（wp-1/wp-5）；P5 实测记录 |
| 依据 | REQ-GEN-104；docs/refactor/02-baseline.md |

### REQ-LIB-078 错误分类到 Go error 的映射

| 项 | 内容 |
|---|---|
| 行为 | LibErrorCode 9 类（assertion-failed/precondition-failed/unreachable/invalid-json/missing-file/missing-zip-entry/io-error/unknown-focus-city/unsupported-key）各映射一个 Go 哨兵 error；库函数返回 error（不 exit/panic）；CLI 层映射退出码（REQ-LIB-035）。 |
| 输入/输出 | TS Error/LibError -> Go error。 |
| 公式/常量 | errors.Is(err, ErrX)；消息文本见 REQ-LIB-034。 |
| 边界/错误 | Go 不得复制 process.exit/BigInt 全局补丁；panic 仅可用于真正程序不变量且进程边界 recover（建议不用）。 |
| 样例 | readMapData 缺文件 -> ErrMissingFile；unknown focus city -> ErrUnknownFocusCity；CLI -> exit 1/2。 |
| 验收（P1） | WP1 mapped-data/precon/assert 错误用例（TS 侧）；P3 TBD-LIB-009/018 |
| 依据 | ADR-008；IF §1；REQ-GEN-006/105；CLEANUP-P1-001 |

### REQ-LIB-079 REQ 与接口/测试追踪不变量

| 项 | 内容 |
|---|---|
| 行为 | 本域每条 REQ 至少映射 1 条 P1 测试（无直接测试者登记 TRACEABILITY-LIB §4 并给 P3 计划）；P1 WP1 每个测试/用例必须映射到本域 REQ（无悬空测试）；接口 IF 每个导出声明映射到 REQ-LIB 或明确标注非产品面。 |
| 输入/输出 | 文档不变量。 |
| 公式/常量 | 79 REQ ↔ 163 WP1 用例 + 既有 delay.test.ts ↔ 107+ IF 声明。 |
| 边界/错误 | 缺口必须在 TRACEABILITY-LIB 与 INTERFACE-MAP-LIBS §10 登记；不得用"间接证据"掩盖缺口。 |
| 样例 | TRACEABILITY-LIB.md §1-§3。 |
| 验收（P1） | TRACEABILITY-LIB.md 校验（本任务交付） |
| 依据 | 04-requirements/README.md 编写规范；IF/INTERFACE-MAP-LIBS；WP1 报告 |

## 11. 统计与 P3 提示

- REQ 总数：**79**（001..079），全部有行为/输入输出/公式/边界/验收/依据；无占位条目。
- 验收分布：70 条有 WP1 直接测试证据；3 条部分间接（007 MapKind、045 平台、077 性能）；6 条无 WP1 直接测试（001/002/005 类型层、071 部分、076 throttle/text、079 追踪不变量）→ TRACEABILITY-LIB §4 列 TBD 计划。
- 正式解决 Q-LIBS-01（基础纯函数有独立编号 REQ）；ADR-008 决策落在 REQ-LIB-006/035/039/070/071/078。
- P3 建议：以 TRACEABILITY-LIB §2 的 TBD-LIB-xxx 逐条建 Go 测试；黄金向量（REQ-LIB-071/034/043）直接从 IF/INTERFACE-MAP-LIBS 引用，勿手抄。
