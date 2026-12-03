# INTERFACE-MAP-LIBS — 基础库域接口索引与追踪（P2-W2k 去重定稿）

| 项目 | 值 |
|---|---|
| 状态 | **定稿（P2-W2k，2026-12-03）+ P2-gate 补全（task-59：REQ-LIB @req 79/79 = 100%、C5 0 缺）+ task-80（ADR-017 单位术语链修正、libs/map-data/parser C2 收敛）** |
| 接口文件 | docs/refactor/05-interfaces/libs.ts（**1239 行**，112 个导出声明：18 interface + 39 type + 47 function + 6 const + 2 class；无外部 import） |
| 需求依据 | **REQ-LIB-001..079（本域正式需求，见 04-requirements/REQ-LIB.md；Q-LIBS-01 已解决）**；跨域引用：REQ-PARSER §0.3（SER-01..06）、REQ-PARSER-OUT-003、REQ-PARSER-ASM-023、REQ-PARSER-LOG-001/002/005、REQ-PARSER-ERR-014；REQ-GEN-006/007/008/009/010/011/012/013/014/015/102/103/105；REQ-MAP-003/016/022/023/049/050；REQ-NAV-011/021/051；REQ-NFR-OBS-003；REQ-CLEANUP-P1-001..006、REQ-CLEANUP-MAP-007 |
| 测试依据 | P1-WP1：13 个测试文件/163 用例（libs/base + libs/io 13 文件 100% 覆盖，见 reports/wp-1-libs-base-io.md）；间接：WP2T/projections、WP3T/wp3-graph-and-map、WP5T/commands-map-graph+graph-real+geo-json-*、WP7T/server bootstrap+routing。逐条映射见 **TRACEABILITY-LIB.md** |
| 决策 | **ADR-008**：类型权威=libs.ts；GraphData/RoundaboutData schema 权威=REQ-MAP/REQ-GEN 且 Go=internal/mapdata；process.exit→Go error+CLI 退出码；BigInt 显式 codec；logger 保原实现（NFR-OBS-003 归 P6）；toFixed 按 ECMA 语义（§6.3 黄金向量） |
| 校验 | <code>cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/libs.ts</code> -> 0 error（2026-12-03） |
| 规则 | 每个可替换实现面一个 interface；函数必须带 @req/@units/@coords 与 @pure/@stateful/@throws 之一；Go 侧必须能机械翻译（§4） |

## 1. 约定摘要

### 1.1 标注（所有接口/函数使用）

| 标注 | 含义（P3/P4 必须遵守） |
|---|---|
| @req REQ-xxx | 对应正式需求：本域 REQ-LIB-xxx（REQ-LIB.md），跨域引用 REQ-PARSER/GEN/MAP/NAV/NFR；Q-LIBS-01 已解决 |
| @units | gameMeters/physicalMeters/mapMeters/gameMiles/gameMinutes/realSeconds/degrees/radians/unitHeading/mps/ms |
| @coords | ats/ets2（游戏平面）/lngLat（WGS84 [lng,lat]）/lcc |
| @pure | 纯函数：同输入同输出、无副作用、可并发 |
| @stateful | 有内部状态（IO/句柄/缓存/全局 level）；生命周期影响结果 |
| @mutates | 修改参数或进程级全局状态（与 @stateful 同现或注明） |
| @async | Go: 返回 (T, error) 且接受 context.Context |
| @threadsafe | 可并发；未标注=调用方串行化 |
| @throws | 显式抛错条件；消息格式见 §5（P1 断言已固化） |
| @json | 序列化/文件格式契约（bigint=小写 hex、精度、换行、键序） |
| @legacyProcessExit | 原实现在库内 process.exit；Go 必须返回 error，由 CLI 映射退出码 |
| @notProductReachable | 产品入口不可达（P1 覆盖清单外） |
| @notExportedBySource | 原实现模块私有；本文件契约化（P2 可内部实现，行为须一致） |
| @notPortable | TS/Node 特有实现细节；Go 用等价显式实现替代 |

### 1.2 本文件与其它接口文件的边界

- **无外部 import（ADR-008）**：libs.ts 不 import navigation.ts/map.ts。GraphData/RoundaboutData 的字段级 schema 权威在 REQ-MAP-016/017/018 与 REQ-GEN-102（Go 包 internal/mapdata）；libs.ts §9 只声明读取器产出的容器形状（GraphDataView/RoundaboutDataView/RoundaboutExitView），payload 为泛型不透明域类型。
- platform.ts 声明宿主 FileSystem（读写/目录/句柄等通用能力）；libs.ts 的 FileSource 是「具名 JSON 文本」的窄只读抽象（目录 or zip），二者是不同层次，不互相替代。
- Go 包拆分（ADR-008）：base <- mapdata；io(source/write/logging) <- base；mapdomain <- base。**base/io 不 import mapdomain**，因此无包环；libs.ts 也相应零外部依赖（§4.2）。

## 2. 接口组织（14 节）

| 节 | 内容 | 主要声明 | 覆盖 REQ |
|---|---|---|---|
| §0 | 基础类型/单位/坐标/UID/JSON 容器 | Position/Point/LineString/Extent/PositionLike/XZ/GameXZ/LngLat/GamePosition3/MapKind；12 个单位别名；NodeUid/ItemUid/UidHex；uidFromHex/uidToHex/UID_HEX_PATTERN/BigIntJsonSideEffect；JsonValue/JsonObject/JsonPrimitive/Bytes/Nullable | REQ-LIB-001..008；PARSER-OUT-003、GEN-009、MAP-049/050 |
| §1 | 错误模型 | LibErrorCode(9)/LibError/ERROR_MESSAGES(5)/MapDataExitCode | REQ-LIB-034/035；GEN-006/105、PARSER-ERR-014、CLEANUP-P1-001 |
| §2 | 断言/前置条件 | assertExists/assert/Preconditions(3)/UnreachableError | REQ-LIB-029..035；PARSER-ERR-014、GEN-105 |
| §3 | 几何纯函数 | 21 函数 + SplinePoint（translate/add/subtract/scale/nonUniformScale/rotate/distance/magnitude/midPoint/dot/center/centroid/angleBetweenPoints/angleBetweenVectors/toSplinePoints/getExtent/contains/grow/normalizeRadians/toRadians/toDegrees） | REQ-LIB-009..022；GEN §1.1、NAV-011、MAP-049、PARSER-ASM-023 |
| §4 | 数组 | rotateRight/rotateFromIndex | REQ-LIB-023/024/028；NAV-017、GEN-096 |
| §5 | Map/Set 工具 | putIfAbsent/mapValues/areSetsEqual | REQ-LIB-025..028；GEN-011、PARSER-ASM-023 |
| §6 | 时序工具 | throttle/delay/debounce/formatOrdinal | REQ-LIB-076；NAV-051、GEN-103 |
| §7 | 日志 | LOG_LEVELS/LogLevelName/LogLevel/LogObject/LogReporter/Logger/logger/formatLogArg | REQ-LIB-036..040；GEN-007、PARSER-LOG-001/002/005、NFR-OBS-003 |
| §8 | 文件源 | FileSource/fromDir/fromZip | REQ-LIB-041..045；GEN-008/102、MAP-022/023 |
| §9 | graph/roundabouts 读取 | GraphDataView/RoundaboutDataView/RoundaboutExitView/RoundaboutDescView + readGraphData/FromZip、readRoundaboutsData/FromZip（reviver 契约；**不依赖 navigation.ts**） | REQ-LIB-046..051；GEN-102、MAP-016/022、NAV-021 |
| §10 | parser JSON 地图数据读取 | MapDataKey(25)/MapDataKeyKind/MAP_DATA_KEY_KINDS/MapDataItemTypes/MapDataMapKey/MappedData/MappedDataForKeys/MapDataKeys/FocusOptions/ReadMapDataOptions/ForceSecretOverride/MappedDataOverride/readMapData/FromZip | REQ-LIB-052..065；GEN-008..013/102、MAP-022/023、CLEANUP-P1-001/005、CLEANUP-MAP-007 |
| §11 | 序列化/写文件 | writeArrayFile/writeGraphFile/writeRoundaboutsFile/writeGeojsonFile + GeoJsonFeatureCollection + TO_FIXED_2_GOLDEN（Q-LIBS-08 向量） | REQ-LIB-066..073；GEN-014/015/103、PARSER-OUT-003、MAP-003/016 |
| §12 | 模块公共面 | io/index.ts re-export 清单 + 全局 BigInt 副作用说明 | REQ-LIB-074；GEN-008/009/014/015 |
| §13 | 模块→Go 包映射 | base/* -> internal/base/*；io(source/write/logging) -> internal/io/*；读取器 -> internal/mapdata | REQ-LIB-075/078 |

## 3. REQ 覆盖矩阵

> P1 证据列：直接测试文件（WP1 为主）+ 用例关键词；⚠=间接。P3 列：接口符合性/黄金测试计划 ID（TBD-IF-LIBS-xxx）。

### 3.1 直接覆盖的 REQ

| REQ | 接口/声明 | P1 证据（WP1 测试/用例） | P3 计划 |
|---|---|---|---|
| **REQ-LIB-001..079（本域正式需求，79 条）** | IF 全文件（按 §2 分节映射；每条 REQ 的接口锚点见 TRACEABILITY-LIB §2） | WP1 14 文件/167 用例；70 条直接、3 条部分间接、6 条无直接（TBD 计划见 TRACEABILITY-LIB §4）；**interface-gate C4 实测 79/79 = 100%** | **TBD-LIB-001..026**（TRACEABILITY-LIB §4.3） |
| REQ-PARSER-OUT-003（JSON 序列化规则） | uidFromHex/uidToHex/BigIntJsonSideEffect/write* | write.test.ts "serializes bigints as hex strings"、"serializes bigint entries"；graph-data/roundabouts-data/mapped-data 非法 uid 用例 | TBD-IF-LIBS-001 |
| REQ-PARSER §0.3 SER-01..06 | writeArrayFile/writeGraphFile/writeGeojsonFile/writeRoundaboutsFile + §11 契约 | write.test.ts（10 用例：pretty/覆盖/逐行 geojson/空集合/截断/Map/Set/distance） | TBD-IF-LIBS-002 |
| REQ-PARSER-LOG-001/002（日志器/级别） | LOG_LEVELS/Logger/logger/formatLogArg | logger.test.ts（3 用例：bigint→hex、warn/error 紧凑、level 过滤） | TBD-IF-LIBS-003 |
| REQ-PARSER-LOG-005 + REQ-GEN-103（确定性/幂等） | §7 契约 + write* 覆盖写 + MapData 顺序 | write.test.ts "overwrites an existing file"；mapped-data.test.ts 全 key 顺序断言 | TBD-IF-LIBS-004 |
| REQ-PARSER-ASM-023（顺序语义） | MappedData/MapData 插入序 + MAP_DATA_KEY_KINDS | mapped-data.test.ts "reads every supported map data key"（Map 键顺序断言） | TBD-IF-LIBS-005 |
| REQ-PARSER-ERR-014（断言清单） | assert/Preconditions/UnreachableError | assert.test.ts（8）、precon.test.ts（8）、各 reader 非法数据用例 | TBD-IF-LIBS-006 |
| REQ-GEN-006（退出码/错误传播） | MapDataExitCode/@legacyProcessExit/ERROR_MESSAGES | mapped-data.test.ts "exits with code 1/2"（process.exit mock） | TBD-IF-LIBS-007 |
| REQ-GEN-007（日志与进度） | Logger/logger | logger.test.ts；WP5T/geo-json-small.test.ts::logger（>bigint/级别） | TBD-IF-LIBS-003 |
| REQ-GEN-008（输入目录/文件命名/25 key） | MapDataKey/MAP_DATA_KEY_KINDS/fromDir/readMapData | file-source.test.ts；mapped-data.test.ts "reads every supported map data key" | TBD-IF-LIBS-008 |
| REQ-GEN-009（bigint JSON 转换） | uidFromHex/uidToHex/reviver 契约 | graph-data.test.ts（非 string/非 hex uid）、roundabouts-data.test.ts、mapped-data.test.ts（非数组 *Uids） | TBD-IF-LIBS-001/009 |
| REQ-GEN-010（focus 过滤） | FocusOptions/readMapData | mapped-data.test.ts "focuses on a city matched by name/by token prefix/coordinates" | TBD-IF-LIBS-010 |
| REQ-GEN-011（focus 派生裁剪） | readMapData §10 语义 | mapped-data.test.ts "drops companies whose prefab is absent"、"skips node pruning..."、"prunes dangling companies..." | TBD-IF-LIBS-011 |
| REQ-GEN-012（dataOverrides/forceSecret） | MappedDataOverride/ForceSecretOverride | mapped-data.test.ts "applies forceSecret overrides"、"throws for unsupported override type" | TBD-IF-LIBS-012 |
| REQ-GEN-013（MappedData 形状） | MappedData/MapDataMapKey/MapDataKeyKind | mapped-data.test.ts 全 key Map/数组/键类型断言 | TBD-IF-LIBS-013 |
| REQ-GEN-014（GeoJSON 写格式） | writeGeojsonFile | write.test.ts "streams a feature collection, one feature per line"/"empty" | TBD-IF-LIBS-014 |
| REQ-GEN-015（graph/roundabouts/array 序列化） | writeGraphFile/writeRoundaboutsFile/writeArrayFile | write.test.ts（9 用例） | TBD-IF-LIBS-015 |
| REQ-GEN-102（graph/roundabouts 读取） | readGraphData/readRoundaboutsData/FileSource | graph-data.test.ts（6）、roundabouts-data.test.ts（6）、file-source.test.ts（6） | TBD-IF-LIBS-016 |
| REQ-GEN-105（容错/降级） | LibError/UnreachableError/readers @throws | 各 reader 错误用例；mapped-data 非法 key/poi/focus type | TBD-IF-LIBS-017 |
| REQ-MAP-003（GeoJSON 写盘序列化） | writeGeojsonFile + BigInt 副作用 | write.test.ts；WP5T/commands-map-graph（间接） | TBD-IF-LIBS-018 |
| REQ-MAP-016（graph JSON schema/序列化） | writeGraphFile/readGraphData | write.test.ts；WP5T/commands-map-graph+graph-real（间接） | TBD-IF-LIBS-019 |
| REQ-MAP-022/023（启动加载/输入清单/节点裁剪） | fromDir/FileSource/readMapData/readGraphData/readRoundaboutsData | WP7T/server bootstrap+routing（间接）；WP3T/wp3-graph-and-map；WP1 mapped-data | TBD-IF-LIBS-020 |
| REQ-MAP-049/050（GeoMath/投影常量） | normalizeRadians/toRadians/toDegrees/angleBetweenVectors | geom.test.ts（59）；WP2T/projections（间接） | TBD-IF-LIBS-021 |
| REQ-NAV-011（GeoMath 消费） | geom 纯函数 | geom.test.ts；WP3T（间接） | TBD-IF-LIBS-021 |
| REQ-NAV-021（环岛数据消费） | readRoundaboutsData/descsIndex | roundabouts-data.test.ts | TBD-IF-LIBS-022 |
| REQ-NAV-051（主题事件 throttle） | throttle | 无直接 WP1 用例（delay.test.ts 为 delay）；WP3T 间接 | TBD-IF-LIBS-023 |
| REQ-NFR-OBS-003（日志级别） | Logger.level/LOG_LEVELS | logger.test.ts（level 提升后 log/info 可见） | TBD-IF-LIBS-003 |
| REQ-CLEANUP-P1-001（库内 process.exit） | @legacyProcessExit/MapDataExitCode | mapped-data.test.ts exit 用例固化现状；Go 不继承 | TBD-IF-LIBS-024 |
| REQ-CLEANUP-MAP-007（readMapData 杀进程） | 同上 | 同上 | TBD-IF-LIBS-024 |
| REQ-CLEANUP-P1-004（BigInt 全局契约需显式化） | BigIntJsonSideEffect/uidToHex | write.test.ts bigint 用例固化现状 | TBD-IF-LIBS-001 |

### 3.2 消费/交叉引用（不在本域实现，仅保证接口可对接）

| 消费方 REQ | 本域接口 | 说明 |
|---|---|---|
| REQ-GEN-016（坐标 normalize） | geom 函数 | generator 的 createNormalizeFeature 使用 geom/Parser JSON；本域不含投影实现 |
| REQ-NAV-046（空间索引构建） | MappedData/nodes/roads | 导航读取本域产出的 MappedData 构建索引 |
| REQ-MAP-021（数据 key 边界） | MapDataKey(25) | navigation.ts 现声明 13 个导航消费子集；ADR-008 建议改名 NavigationMapDataKey（Q-LIBS-09 未决） |
| REQ-PLAT（宿主文件系统） | FileSource 与 platform.ts FileSystem | 分层不同（§1.2）；FileSource 不映射 platform FileSystem |

### 3.3 覆盖缺口（需求侧，非接口缺失）

1. ~~基础纯函数无独立编号 REQ~~ **已解决（P2-W2k）**：REQ-LIB-001..079 正式建立（04-requirements/REQ-LIB.md），TRACEABILITY-LIB.md 逐条映射 P1 测试与接口；Q-LIBS-01 关闭。
2. **REQ-LIB-076（throttle/delay/debounce/text）**：仅 throttle 产品可达（detect-theme-mode-events 1 处），WP1 无直接用例（既有 delay.test.ts 覆盖 delay 语义）；P3 计划 TBD-LIB-017（见 TRACEABILITY-LIB §4.3），Go 实现范围待 Q-LIBS-10 裁决。
3. ~~logger 流/级别目标态~~ **已决策（ADR-008）**：P4/P5 按原实现行为保真（warn/error 经 _logger.log 落 stdout、NODE_ENV=test 默认 warn、默认 info）；REQ-NFR-OBS-003 的 error→stderr/CODRIVER_LOG_LEVEL 列为 P6 改进（有意差异，P5 不要求）。见 REQ-LIB-039。

## 4. Go 机械翻译指南（P4 评审检查表）

### 4.1 TS -> Go 规则

| TS 声明 | Go 目标 | 备注 |
|---|---|---|
| <code>export interface X { methods }</code> | <code>type X interface { ... }</code> | 纯方法集合 |
| <code>export interface X { readonly fields }</code>（数据） | <code>type X struct { ... }</code> | 只读=不导出 setter |
| <code>export type X = number</code>（单位别名） | <code>type X float64</code> 或参数后缀 | 建议地标性类型 + 单位后缀；禁止裸 float64 混用 |
| <code>Position = readonly [x,y]</code> | <code>struct{ X, Y float64 }</code> 或 [2]float64 | 与第 3 方 JSON 数组互转 |
| <code>PositionLike</code> 联合 | 两个重载或 <code>type PosLike interface{}</code> + 转换函数 | 联合类型在 Go 不存在，调用点显式转换 |
| <code>bigint</code>（NodeUid/ItemUid） | <code>uint64</code> | 必须自定义 MarshalJSON/UnmarshalJSON 为小写 hex（§6.1），禁止全局补丁 |
| <code>ReadonlyMap<K,V></code> | <code>map[K]V</code>（只读约定） | **顺序陷阱**：Go map 无序；凡序列化/依赖顺序处用有序 map（§7） |
| <code>ReadonlySet<T></code> | <code>map[T]struct{}</code> | 顺序同上；JSON 输出需数组语义 |
| <code>readonly T[]</code> | <code>[]T</code> | 调用方不得修改 |
| 字面量联合 | <code>type X string</code> + const | 非法值由校验返回 error |
| numeric 常量表（LOG_LEVELS） | const 数值 | 值即契约（0/1/2/3...） |
| <code>Promise<T></code> | <code>(T, error)</code> + context | 本域仅 delay 为 async（其余同步 IO） |
| <code>@throws</code> | 返回 <code>error</code> | 库内一律 error；不得 process.exit/panic 进程 |
| Error 子类（UnreachableError） | 哨兵 error + errors.Is | 消息文本按 §5 |
| <code>declare const X: Readonly<Record<...>></code> | const 表 / 初始化函数 | 如 MAP_DATA_KEY_KINDS |
| 泛型 <code><T></code>（rotate/assertExists） | Go 1.18+ 泛型或具体类型 | 若下调 Go 版本 -> 拆具体函数（登记） |
| 映射类型 <code>MappedData</code> | 具体 struct（按 §4.3 key 表生成字段） | Go 不做动态字段；keys 参数 -> 具体返回 struct 或 <code>map[MapDataKey]any</code> + 访问器 |
| <code>Iterable<T></code>（centroid/getExtent） | <code>[]T</code> 或 <code>func(yield func(T) bool)</code> | 产品调用均传数组；简化即可 |
| <code>RegExp</code>（UID_HEX_PATTERN） | <code>regexp.MustCompile(^[0-9a-f]+$)</code> 或手写校验 | 必须拒绝大写/0x/空串 |

### 4.2 模块 -> Go 包（ADR-008 定稿）

| TS 模块 | Go 包 | 依赖 |
|---|---|---|
| libs/base/geom.ts | internal/base/geom | 无 |
| libs/base/array.ts | internal/base/slice | 无 |
| libs/base/map.ts | internal/base/maps | 无 |
| libs/base/assert.ts + precon.ts | internal/base/assert + internal/base/precon | 无 |
| libs/base/equals.ts | internal/base/sets | 无 |
| libs/base/throttle.ts + delay.ts + debounce.ts | internal/base/timing | 无 |
| libs/base/text.ts | internal/base/text（可选） | 无 |
| libs/io/file-source.ts | internal/io/source | base |
| libs/io/write.ts | internal/io/write | base |
| libs/io/logger.ts | internal/io/logging | 无（或 base） |
| libs/io/graph-data.ts | internal/mapdata（ReadGraphData） | source + mapdata 域类型 |
| libs/io/roundabouts-data.ts | internal/mapdata（ReadRoundaboutsData） | source + mapdata 域类型 |
| libs/io/mapped-data.ts | internal/mapdata（ReadMapData） | source + mapdata 域类型 |
| libs/io/index.ts | 无独立包（聚合） | — |

> 依赖方向（ADR-008）：base <- mapdata <- 调用方；io(source/write/logging) <- base；mapdomain <- base。**base/io 不 import mapdomain**（读取器落地 internal/mapdata），故无 Go 包环；libs.ts 因此零外部 import（§1.2）。

### 4.3 MappedData key 表（Go struct 字段类型）

| key | key 类型 | MappedData 字段（Go） | 元素 schema 权威 |
|---|---|---|---|
| achievements | token/string | map[string]Achievement | REQ-PARSER OUT |
| cities | token/string | map[string]City | mapdata 域类型（REQ-MAP）City |
| companies | uid/bigint | map[uint64]CompanyItem | mapdata 域类型（REQ-MAP）CompanyItem |
| companyDefs | token/string | map[string]CompanyDef | REQ-PARSER DEF |
| countries | token/string | map[string]Country | mapdata 域类型（REQ-MAP）Country |
| cutscenes | uid/bigint | map[uint64]Cutscene | REQ-PARSER OUT |
| dividers | uid/bigint | map[uint64]Divider(Building/Curve) | REQ-PARSER OUT |
| elevation | array | [][3]float64 | REQ-PARSER OUT |
| ferries | token/string | map[string]Ferry | mapdata 域类型（REQ-MAP）Ferry |
| mapAreas | uid/bigint | map[uint64]MapArea | REQ-PARSER OUT |
| mileageTargets | token/string | map[string]MileageTarget | REQ-PARSER DEF |
| modelDescriptions | token/string | map[string]ModelDescription | REQ-PARSER OUT |
| cargoes | token/string | map[string]Cargo | REQ-PARSER DEF |
| models | uid/bigint | map[uint64]Model | REQ-PARSER OUT |
| nodes | uid/bigint | map[uint64]Node | mapdata 域类型（REQ-MAP）Node |
| pois | array | []Poi | mapdata 域类型（REQ-MAP）Poi |
| prefabDescriptions | token/string | map[string]PrefabDescription | mapdata 域类型（REQ-MAP）PrefabDescription |
| prefabs | uid/bigint | map[uint64]Prefab | mapdata 域类型（REQ-MAP）Prefab |
| roadLooks | token/string | map[string]RoadLook | mapdata 域类型（REQ-MAP）RoadLook |
| roads | uid/bigint | map[uint64]Road | mapdata 域类型（REQ-MAP）Road |
| routes | token/string | map[string]Route | mapdata 域类型（REQ-MAP）Route |
| trajectories | uid/bigint | map[uint64]TrajectoryItem | REQ-PARSER OUT |
| triggers | uid/bigint | map[uint64]Trigger | REQ-PARSER OUT |
| signDescriptions | token/string | map[string]SignDescription | mapdata 域类型（REQ-MAP）SignDescription |
| signs | uid/bigint | map[uint64]Sign | mapdata 域类型（REQ-MAP）Sign |

> 元素 schema 的权威归属是 REQ-PARSER OUT-001..027 / REQ-MAP §3.5 / REQ-GEN 与 Go 包 internal/mapdata（ADR-008；导航/地图域字段接口为消费视图）；libs.ts 只声明映射形状（key 类型 + Map/数组），不复制字段表，也不 import 域接口文件。

### 4.4 数值/文本语义

- 全部数值为 IEEE-754 float64（TS number）；Go 用 float64。**禁止**用 float32。
- JSON 数字输出必须符合 ECMAScript JSON.stringify 的 Number 序列化（最短往返；指数形式如 1e+21）；P5 对照建议按语义比较（解析后数值相等，浮点容差见 master plan §7.1），TS-vs-TS 才做字节比较（§7）。
- toFixed(2) 语义须按 ECMAScript 实现（见 §6.3 黄金向量；0.125 是 Go strconv 与 JS 的分歧点）。
- 文本编码 UTF-8；换行仅 "\n"（禁止 CRLF）；写作 UTF-8 无 BOM。
- JSON 键顺序非契约（REQ-PARSER SER-05），数组顺序是契约。
- **单位术语链 = ADR-017（唯一权威；本文件只引用，不重新定义）**：
  - **game unit（游戏单位）**：ATS/ETS2 原始世界坐标（SCS SDK placement）的单位；**game metre** 是 game unit 的语义别名。
  - **map metre（投影米）**：game unit 经 LCC 投影到 WGS84 后的真实地球米：`metres = units × mapFactor × lengthOfDegree`；`lengthOfDegree = 6,370,997·π/180 = 111,194.874285…`；ATS 每轴系数（精算）：东向 0.000176689948 → **19.647017 m/unit**，北向 −0.00017706234 → **19.688425 m/unit**（符号仅表示游戏 Z 轴与北向相反；文档可四舍五入 19.6470/19.6884）。
  - **禁止**把“1 游戏单位 ≈ 19.7553 米”作为统一定义（该值是特定路线实测均值，仅可作 P5 黄金样例），**禁止**“1 游戏单位 ≈ 1/20 现实米”的反向表述。
  - **physical metre（现实米）= map metre**（投影后即真实世界米）；世界相对现实 1:20 压缩是设计比例，不改变单位定义。
  - **MAP_SCALE=20** 仅用于物理米→游戏世界里程/ETA 显示换算（server remaining × MAP_SCALE），**不是坐标投影系数**，不得用于几何换算。
  - 拼写约定：抽象单位统一 **metre/metres**（英式）；TS/Go 代码标识符沿用 `*Meters` 后缀（如 GameMeters/PhysicalMeters/MapMeters）。
  - 归口：REQ-MAP §1 + GLOSSARY §2；REQ-LIB-002 只引用本链。

## 5. 错误模型黄金表（P1 已固化，P2/P4/P5 必须一致）

### 5.1 断言/前置条件

| 触发 | TS 行为（message） | code | Go |
|---|---|---|---|
| <code>assert(false)</code> | Error "assertion failed: undefined" | assertion-failed | error（消息同） |
| <code>assert(false, "boom")</code> | Error "assertion failed: boom" | assertion-failed | error |
| <code>assertExists(null)</code> | Error ""（空消息） | assertion-failed | error |
| <code>assertExists(undefined, "missing")</code> | Error "missing" | assertion-failed | error |
| <code>Preconditions.checkArgument(false)</code> | Error ""（空消息） | precondition-failed | error |
| <code>Preconditions.checkArgument(false, "bad")</code> | Error "bad" | precondition-failed | error |
| <code>Preconditions.checkState(false, "st")</code> | Error "st" | precondition-failed | error |
| <code>new UnreachableError("bogus")</code> | Error 'unreachable value "bogus"' | unreachable | error |
| <code>new UnreachableError({a:1})</code> | Error 'unreachable value {"a":1}' | unreachable | error（JSON 序列化值） |
| <code>uidFromHex("zz")</code> | Error "assertion failed: undefined" | assertion-failed | error |
| <code>uidFromHex(5)</code> | Error "assertion failed: undefined" | assertion-failed | error |

### 5.2 几何/集合/数组边界

| 触发 | TS 行为 | code |
|---|---|---|
| <code>rotateRight([1,2,3], -1 / 3)</code> | Error ""（空消息） | precondition-failed |
| <code>rotateRight([], 0)</code> | Error "" | precondition-failed |
| <code>subtract([1], [2,3])</code> | Error ""（数组长度 < 2） | precondition-failed |
| <code>getExtent([])</code> | Error "" | precondition-failed |
| <code>grow([...], -1)</code> | Error "" | precondition-failed |
| <code>toSplinePoints(..., 0 / -2)</code> | Error "" | precondition-failed |
| <code>centroid([])</code> | 返回 [NaN, NaN]（不抛错） | — |
| <code>add()</code>（零参数） | TypeError "Reduce of empty array with no initial value" | 非 LibError；Go 侧不声明零参形式 |

### 5.3 IO/数据错误

| 触发 | TS 行为 | code | legacy exit |
|---|---|---|---|
| readMapData 缺少请求 key 的文件 | logger.error（missing JSON files in <dir> + 列表 + 重新导出提示）后进程退出 | missing-file | 1 |
| readMapData focus city 不存在 | logger.error("unknown focus city", city) 后进程退出 | unknown-focus-city | 2 |
| readMapData mapDataKeys 为空 | Error "" | precondition-failed | 未捕获->1 |
| readMapData 未知 key / override type / focus type / poi 类型 | UnreachableError（'unreachable value ...'） | unreachable | 未捕获->1 |
| readArrayFile JSON 根不是数组 | Error "" | invalid-json | 未捕获->1 |
| FileSource(zip) 缺条目 | Error "zip <zipPath> has no entry named <name>" | missing-zip-entry | 未捕获->1 |
| FileSource(dir) 缺文件 | 宿主 fs 异常（如 ENOENT） | io-error | 未捕获->1 |
| readGraphData/readRoundaboutsData 非法 hex/缺字段 | assert 抛错（"assertion failed: undefined"）或 JSON 语法错 | assertion-failed/invalid-json | 未捕获->1 |
| write* 目标目录不存在/无权限 | 宿主 fs 异常 | io-error | 未捕获->1 |

### 5.4 readMapData 读取语义（focus / 恒读文件 / 裁剪 / override）

| 项 | 契约（Go 必须在返回 error 前完成同等校验与副作用顺序） |
|---|---|
| 恒读文件 | <code>cities</code>、<code>companies</code> 无论 mapDataKeys 是否包含都会读取（focus 与公司一致性需要）；两文件缺失也属缺失文件错误 |
| 请求文件校验 | 请求的每个 key 必须存在 <code>&lt;map&gt;-&lt;key&gt;.json</code>；缺任一 -> logger.error（missing JSON files in &lt;描述&gt; + 缺失列表 + 重新导出提示）后 exit 1（Go: missing-file error） |
| focus 解析 | type=city：按 <code>name.toLowerCase() === city.toLowerCase()</code> 优先，否则 <code>token.startsWith(city.toLowerCase())</code>；找不到 -> logger.error("unknown focus city", city) + exit 2（Go: unknown-focus-city error）；type=coords 直接使用 |
| focus 半径表 | 距离 &lt;= radius + padding（游戏米）：nodes padding <b>1000</b>；mapAreas padding <b>200</b>；roads/ferries/prefabs/signs/companies/models/dividers/pois/cities/elevation padding <b>0</b>；countries/companyDefs 不按位置（按过滤后 cities 的 countryTokens/cityTokens 派生）；achievements/trajectories/triggers/cutscenes/routes/mileageTargets/roadLooks/prefabDescriptions/modelDescriptions/cargoes/signDescriptions 全量（不按位置过滤） |
| includeHiddenRoadsAndPrefabs | false（默认）：roads 仅 <code>!hidden</code>；prefabs 仅 <code>!hidden || isCompanyPrefab</code>（公司 prefab 永不因 hidden 被删）。true：全部保留；不影响 focus 位置过滤 |
| forceSecret override | 读取 dataOverridesJsonPath（fromDir(dirname)+basename，*Uids -> bigint[]）；命中 uid 的 roads/prefabs -> 复制并置 <code>secret:true</code>、删除 <code>hidden</code>；未知 type -> UnreachableError；日志 loading forceSecret override: &lt;comment&gt; |
| 引用裁剪（nodes） | 收集 roads 起终点、ferries nodeUid+connections.nodeUid、prefabs nodeUids、signs/models/companies/cutscenes 的 nodeUid、mapAreas/trajectories/triggers nodeUids、dividers 起终点、mileageTargets.nodeUid（非空）、pois（landmark/road nodeUid、facility parking_ico itemNodeUids）引用的节点；仅当请求含 nodes 且引用集非空时删除未引用节点，日志 preserved R/T (P%) nodes |
| 公司一致性 | 同时请求 companies 且（prefabs 或 nodes）时：prefabUid 不在 prefabs 集合（缺失时视为空集）的公司被删除，并删除其 nodeUid 对应节点 |
| reviver 差异 | elevation/prefabDescriptions 不使用通用 bigint reviver；nodes 无 reviver 但手工转换 uid/forwardItemUid/backwardItemUid；其余 key 用 bigintReviver（uid/*Uid -> bigint、*Uids -> bigint[]） |
| 返回形态 | <code>{ map, ...仅请求的 key }</code>；Map/Set 顺序 = JSON 数组顺序；重复 key 后者覆盖（保留首次插入位置）；pois/elevation 保持数组 |
| 日志 | reading &lt;map&gt; map JSON files...；focusing on &lt;city|coords&gt; &lt;wgs84&gt; (&lt;r&gt; meters)；每 key 条目数 info；preserved 百分比（仅 nodes 且引用 &gt; 0） |

### 5.5 Go 错误分类建议

- 每个 LibErrorCode 一个哨兵 error（<code>var ErrAssertion = errors.New("assertion")</code> 等），实现用 <code>fmt.Errorf("%w: ...")</code> 包装出与 §5.1-5.3 相同的消息文本。
- CLI 层（parser/generator/launcher）把 error 映射退出码：missing-file -> 1、unknown-focus-city -> 2、其它 -> 1（REQ-GEN-006）。
- 禁止库内 process.exit（REQ-CLEANUP-P1-001 / REQ-CLEANUP-MAP-007）；TS P2 重实现为过 P1 测试可保留原 process.exit 语义但必须在接口注释标注 @legacyProcessExit。

## 6. 序列化黄金样例（P4/P5 对照基线）

### 6.1 bigint <-> 小写 hex

| 输入/操作 | 期望 |
|---|---|
| <code>uidToHex(0n)</code> | "0" |
| <code>uidToHex(255n)</code> | "ff" |
| <code>uidToHex(0x1a2bn)</code> | "1a2b" |
| <code>uidToHex(18446744073709551615n)</code> | "ffffffffffffffff" |
| <code>JSON.stringify({uid:26n})</code>（副作用已安装） | '{"uid":"1a2b"}' |
| <code>JSON.parse('{"uid":"1a2b"}', bigintReviver).uid</code> | 26n |
| <code>JSON.parse('{"uid":"00ff"}', ...).uid</code> | 255n（前导零允许） |
| "1A" / "0x1a" / "" / "xyz" / 数字 5 | 断言错误（'assertion failed: undefined'） |
| 未安装副作用时 JSON.stringify(bigint) | TypeError（BigInt 不可序列化） |

### 6.2 JSON 数字格式（ECMAScript 语义）

| 数值 | JSON.stringify |
|---|---|
| 12.5 | 12.5 |
| 1.23456 | 1.23456 |
| 0.000001 | 0.000001 |
| 1e-7 | 1e-7 |
| 1e21 | 1e+21 |
| 1.5e300 | 1.5e+300 |
| 12345678901234567890 | 12345678901234567000 |

> Go: strconv.FormatFloat(v, 'g', -1, 64) 与 JS 大体一致，但指数阈值/格式（e-7 vs 0.0000001）不同；P5 必须按语义（parse 后数值）比较或实现 JS Number::toString 算法。

### 6.3 writeGraphFile distance 舍入（JS toFixed(2) -> Number）

| 输入 distance | toFixed(2) | Number(...) 输出 JSON |
|---|---|---|
| 1.23456 | "1.23" | 1.23 |
| 1.005 | "1.00" | 1 |
| 1.015 | "1.01" | 1.01 |
| 2.675 | "2.67" | 2.67 |
| 12.5 | "12.50" | 12.5 |
| 0.125 | "0.13" | 0.13 |
| -1.005 | "-1.00" | -1 |
| -0.125 | "-0.13" | -0.13 |
| 1e-7 | "0.00" | 0 |
| 123456789.98765 | "123456789.99" | 123456789.99 |

> **Go 实现注意**：<code>strconv.FormatFloat(0.125, 'f', 2, 64)</code> = "0.12"（ties-to-even），与 JS "0.13"（ECMA-262 取更接近的 n，平局取较大）不同；必须按 ECMA 语义实现 round-half-up-on-exact-decimal（或以十进制字符串 + 手写规则）。P3 用例必须含 0.125/1.005 向量。

### 6.4 writeArrayFile（2 空格缩进，无尾随换行）

输入 <code>[{token:"a"}]</code> 输出恰好：
<pre>
[
  {
    "token": "a"
  }
]</pre>
（文件末尾无 "\n"）

### 6.5 writeGeojsonFile（逐行格式，文件以 "}\n" 结束）

features=[f1,f2] 时精确为：
<pre>
{
"type": "FeatureCollection",
"features":[
{"type":"Feature","properties":{"id":1},"geometry":null},
{"type":"Feature","properties":{"id":2},"geometry":null}
]
}</pre>
空 features：第 3 行之后直接 "]"；每行以 "\n" 结尾（含最后一行）。

### 6.6 writeGraphFile 形态

- 顶层 graph/serviceAreas 的 Map -> entries 数组；Set -> 数组（插入序）；bigint 键/值 -> hex 字符串。
- 任意深度的 key "distance" 且为 number -> §6.3 舍入；duration 不取整。
- 无尾随换行；已存在文件整体覆盖。

### 6.7 writeRoundaboutsFile 形态

<pre>
{
  "prefabTokens": ["rb_a"],
  "descs": [
    {
      "cycleNodeUids": ["1", "2"],
      "paths": [["aa", [["bb", {"exitIndex":1,"rotateStartIndex":2,"numInnerNodes":3,"angle":0.5}]]]]
    }
  ]
}</pre>
（Set/Map -> 数组/entries；bigint -> hex；2 空格缩进；无尾随换行）

### 6.8 FileSource 语义

- fromDir：has = existsSync(path.join(dir,name))；readUtf8 = readFileSync(...,'utf-8')；describe = dir（原样）。
- fromZip：构造即整包解析；条目按 basename 索引（"subset/usa-roads.json" 可由 "usa-roads.json" 读取）；目录条目跳过；同名 basename 后写覆盖先写；缺条目消息见 §5.3；无效 UTF-8 -> U+FFFD 替换（不抛错）。
- 名字是裸文件名；实现不做路径穿越校验（原实现 path.join 允许 "../" 语义；登记 Q-LIBS-05）。

## 7. 确定性 / 幂等性契约

1. **数组顺序 = 输入顺序**：readArrayFile 保持 JSON 数组顺序；focus 过滤为稳定过滤（相对顺序不变）；nodes 裁剪用 Map.delete（保留剩余键的原顺序）；companies 裁剪同理。
2. **Map 插入顺序 = JSON 数组顺序**；重复 key 后者覆盖值但**保留首次插入位置**（JS Map.set 语义；Go 有序 map 必须复刻）。
3. **Set 顺序 = 输入数组顺序**（prefabTokens/facilities）。
4. **输出无时间戳/随机数/绝对路径**（除错误消息含调用方传入路径）。同一输入+参数 -> 同一输出（TS 同进程/跨进程一致；Go 需结合 §6.2 数字格式）。
5. **覆盖写、幂等**：重复执行覆盖同一文件；不追加；不因已存在而失败。
6. **非原子**：write* 直接 open/write（writeGeojsonFile 用 openSync('w')）；失败可能留下部分文件；并发同目录无锁、最后写者胜（登记 Q-LIBS-06）。
7. **紧凑性**：write* 不写 BOM、不写 CRLF；除 writeGeojsonFile 逐行格式外无尾随换行。
8. **输入即契约**：输入 Map 顺序不同 -> 输出顺序不同（REQ-GEN-103），P5 对照必须固定输入顺序（JSON 数组）。

## 8. 类型去重台账（本文件为权威；改动由各文件 owner 执行）

> P2-W2k/ADR-008 后状态：**libs.ts 侧 ✅ 已完成**（移除 navigation import；§9 改为自包含 *View 容器；基础类型权威归属确认；无 type-only 循环）。下表"建议动作"中 navigation/map/generator/web/plugin 的 re-export 改动仍待各 owner 执行（不属本任务写作用域；ADR-008 已定裁决方向）。Go 侧按 §4.2 拆包后无环。

| 类型/概念 | 本文件权威声明 | 现存重复（文件:行） | 建议动作（owner） |
|---|---|---|---|
| Position / Point / LineString / Extent / PositionLike | §0.2 | generator.ts:70 GameXY、:72 GamePoint；navigation XZ 形态 | generator.ts 改为 type GameXY = Position / interface GamePoint = XZ 并 re-export libs；map/nav 保留 XZ（re-export 自 libs） |
| XZ / GameXZ / LngLat / GamePosition3 | §0.2 | navigation.ts:82 LngLat、:84 GameXZ、:88 XZ；web.ts:73 LngLat；generator.ts:68 LngLat | navigation.ts/web.ts/generator.ts 从 libs re-export（web 浏览器侧可保留别名但同定义） |
| 单位别名（PhysicalMeters/GameMeters/MapMeters/GameMiles/GameMinutes/RealSeconds/Degrees/Radians/UnitHeading/BearingDegrees/SpeedMps） | §0.1 | navigation.ts:57-77 全量；generator.ts:66/74/76 GameMeters/Radians/Degrees；web.ts:63/65 Degrees/GameMinutes | 全部从 libs re-export；navigation 保留同名导出不改值 |
| NodeUid / ItemUid / UidHex / uid codec | §0.3 | navigation.ts:80 NodeUid；generator.ts:86 NodeUid、:88 ItemUid | re-export；codec 只在 libs（Go: base/uid） |
| JsonPrimitive/JsonValue/JsonObject/Bytes | §0.4 | map.ts:78-82；web.ts:81-88；plugin.ts:37 Bytes | map.ts/web.ts/plugin.ts 从 libs re-export（web 可保留同定义别名） |
| FileSource | §8 | map.ts:331-336 MapFileSource（完全重复） | map.ts 改为 <code>export type MapFileSource = FileSource</code> 并 re-export |
| MapDataKey（25 全量） | §10 | navigation.ts:431-434（13 导航子集，同名不同义） | navigation 改名为 NavigationMapDataKey（= Extract&lt;MapDataKey, ...&gt;）或保留并注明子集；避免同名歧义 |
| MappedDataForKeys | §10 | navigation.ts:437-438（简化版）；mapped-data 源类型 | navigation 改为 re-export/别名；导航专用见 NavigationMappedData |
| FileStore（map.ts:84-103） | 非本文件（宿主能力） | 与 platform.ts:144-169 FileSystem 重复 | map.ts 删除 FileStore，改用 platform.ts FileSystem（owner: map-svc/nav） |
| PlatformError/FileSystem | platform.ts 权威 | — | libs.ts 不声明；FileSource 与其分层不同（§1.2） |

**P2-W2k 状态汇总**：

| 项 | 状态 |
|---|---|
| libs.ts 基础类型权威（Position/Point/LineString/XZ/LngLat/NodeUid/ItemUid/JsonValue/Bytes/单位别名） | ✅ 本文件已定稿（ADR-008） |
| libs.ts 对 navigation.ts 的依赖 | ✅ 已移除（GraphDataView 等自包含；§9） |
| GraphData/RoundaboutData schema 权威 | ✅ 归 REQ-MAP/REQ-GEN，Go=internal/mapdata（§4.2） |
| navigation.ts/map.ts/generator.ts/web.ts/plugin.ts 的 re-export 改造 | ⬜ 待各 owner（不影响 P2-W2k 门禁） |
| FileStore→platform.ts FileSystem 合并 | ⬜ 待 map-svc/nav owner |
| MapDataKey 同名歧义（Q-LIBS-09） | ⬜ 未决（建议 nav 改名 NavigationMapDataKey） |

**task-80（C2 收敛）状态**：

| 项 | 状态 |
|---|---|
| libs+map-data 组 8 名（GameMeters/MapMeters/Radians/UnitHeading/MapKind/NodeUid/ItemUid/MapDataKey） | ✅ map-data.ts 改为 re-export libs（ADR-008/009；另 Degrees 一并归一）→ 该组合消除 |
| libs+parser 组 2 名（PhysicalMeters/RealSeconds） | ✅ parser.ts 改为 re-export libs → 该组合消除（GameMinutes 组合因 plugin/web 尚未改，仍计入） |
| 剩余 libs 相关重名 | libs+web（Degrees/LngLat/Nullable）、libs+map-data+map+web（JsonValue/JsonObject）、libs+map-data+map（JsonPrimitive）、libs+plugin+web（GameMinutes）——外域 owner 执行 re-export 后消除；map-data 保留 Json* 属有意的 schema 变体（含 bigint，与 libs 通用 Json 不同） |
| C2 数字 | **49 名/20 组 → 34 名/16 组**（全文件；本任务消除 10 名 = libs+map-data 8 + libs+parser 2，另组合重排） |

## 9. P3 Go 接口符合性测试计划（TBD-IF-LIBS）

> 与需求级计划并行：本表是**接口符合性**测试（Go 侧签名/语义/黄金样例），REQ-LIB 级追踪见 TRACEABILITY-LIB.md（TBD-LIB-001..026）；两者在 P3 合并为同一套 Go 测试。

| ID | 目标 | 断言要点 | 关联 REQ |
|---|---|---|---|
| TBD-IF-LIBS-001 | bigint/hex codec | §6.1 全表往返；非法输入 error 且消息符合 §5.1；uint64 边界不丢精度 | PARSER-OUT-003、GEN-009、CLEANUP-P1-004 |
| TBD-IF-LIBS-002 | JSON 文件序列化 | writeArray golden（§6.4）；undefined 字段省略/数组 undefined->null；UTF-8 无 BOM/无 CRLF/无尾随换行 | PARSER SER-01..06 |
| TBD-IF-LIBS-003 | logger | 级别过滤矩阵（error/warn/info/log/debug）；bigint -> "0xff"；warn/error 前缀；stdout 保真（ADR-008；NFR 目标态 P6 另测） | REQ-LIB-036..040、GEN-007、PARSER-LOG-001/002 |
| TBD-IF-LIBS-004 | 确定性/幂等 | 同输入两次写出字节一致；覆盖写；重复执行不追加 | GEN-103、PARSER-LOG-005 |
| TBD-IF-LIBS-005 | 顺序语义 | Map/Set/数组顺序 = 输入数组顺序；重复 key 后者覆盖且位置不变 | PARSER-ASM-023 |
| TBD-IF-LIBS-006 | 断言/前置条件 | §5.1/§5.2 全表（消息文本、error 分类）；Go 不 panic/exit | PARSER-ERR-014、GEN-105 |
| TBD-IF-LIBS-007 | 退出码映射 | 缺文件 -> 1、未知 focus city -> 2、其它 -> 1（CLI 层）；库层返回 error | GEN-006、CLEANUP-MAP-007 |
| TBD-IF-LIBS-008 | 文件命名/25 key | key 清单与文件名 "<map>-<key>.json"；cities/companies 恒读；MapDataKeys 空 -> error | GEN-008/013 |
| TBD-IF-LIBS-009 | JSON reviver | graph/serviceAreas/facilities/uid/*Uid/*Uids/cycleNodeUids/paths/prefabTokens 转换；非法 hex 报错 | GEN-009/102 |
| TBD-IF-LIBS-010 | focus 过滤 | city name 大小写不敏感/前缀匹配；coords；半径与 padding（nodes +1000、mapAreas +200）；无 focus 全量 | GEN-010 |
| TBD-IF-LIBS-011 | 引用裁剪 | nodes 仅保留被引用；companies 与 prefabs 一致性；无 prefabs/nodes 时跳过；日志百分比 | GEN-011 |
| TBD-IF-LIBS-012 | forceSecret | override 文件解析（*Uids -> bigint[]）；命中置 secret 删 hidden；未知 type error | GEN-012 |
| TBD-IF-LIBS-013 | MappedData 形状 | 25 key 的 Map/数组与键类型（§4.3）；pois/elevation 数组；重复 key 覆盖 | GEN-013、MAP-023 |
| TBD-IF-LIBS-014 | GeoJSON 写格式 | §6.5 逐字节（2 feature/0 feature/已存在覆盖）；可 JSON.parse | GEN-014、MAP-003 |
| TBD-IF-LIBS-015 | graph/roundabouts 写 | §6.6/§6.7；distance 舍入向量（§6.3）；Set/Map 转换；bigint hex | GEN-015、MAP-016 |
| TBD-IF-LIBS-016 | graph/roundabouts 读 | 目录与 zip 两种 FileSource；reviver；descsIndex（重复 entrance 后者覆盖）；日志三项 | GEN-102、MAP-016、NAV-021 |
| TBD-IF-LIBS-017 | 容错/错误分类 | 各错误 code 与消息；JSON 非数组；未知 key/poi/focus/override type | GEN-105 |
| TBD-IF-LIBS-018 | GeoJSON bigint/undefined | 属性 bigint -> hex；undefined 省略；坐标全精度 | MAP-003 |
| TBD-IF-LIBS-019 | graph schema 往返 | writeGraphFile -> readGraphData 往返等值（Map/Set/bigint/distance 舍入后） | MAP-016/017 |
| TBD-IF-LIBS-020 | 启动加载 | 真实/合成 parser 目录 -> MappedData+GraphData+RoundaboutData；缺文件 fatal（CLI）；roundabouts 缺省回退空 | MAP-022/023、NAV-047 |
| TBD-IF-LIBS-021 | 几何公式 | §3 各函数公式/值域（normalizeRadians 端点 ±PI、2PI、-PI/2；toRadians/toDegrees 归一化；angleBetweenVectors 符号；toSplinePoints 端点/步数） | GEN §1.1、NAV-011、MAP-049/050 |
| TBD-IF-LIBS-022 | 环岛数据消费 | descsIndex 覆盖全部入口；exitIndex/angle 结构 | NAV-021 |
| TBD-IF-LIBS-023 | timing 工具 | throttle 窗口内返回 undefined/窗口后恢复；delay(0) 异步；debounce 重置；formatOrdinal 英文序数规则 | NAV-051、GEN-103 |
| TBD-IF-LIBS-024 | 清理决策 | Go 库层无 process.exit/无全局 BigInt 补丁；错误返回 + CLI 映射（§5.4） | CLEANUP-P1-001/004、CLEANUP-MAP-007 |

## 10. 未决问题与 ADR-008 决策结论

> 所有 Q-LIBS 在 P2-W2k 逐项裁决；✅=已决策/已解决（记录于 ADR-008 或本次交付），⬜=仍未决（P3 前/由对应 owner 定）。

| ID | 问题 | 结论/建议 |
|---|---|---|
| Q-LIBS-01 | 基础纯函数无独立编号 REQ | ✅ **已解决（P2-W2k）**：REQ-LIB-001..079 正式建立（04-requirements/REQ-LIB.md），TRACEABILITY-LIB.md 追踪；IF @req 标签已补 REQ-LIB 引用 |
| Q-LIBS-02 | process.exit 移除后的错误契约 | ✅ **ADR-008**：Go 库返回 error（LibErrorCode 9 类），CLI 层映射退出码（缺文件→1、未知 focus city→2）；TS P2 重实现可保留 exit 以过 P1 测试。见 REQ-LIB-035/078 |
| Q-LIBS-03 | BigInt 全局 toJSON 补丁 | ✅ **ADR-008**：Go 不移植全局钩子，改用显式 UID codec（小写 hex）；P5 以 JSON 文本对照。见 REQ-LIB-003/006/070 |
| Q-LIBS-04 | logger 流/级别目标态差异 | ✅ **ADR-008**：P4/P5 按原实现行为保真（warn/error 经 _logger.log 落 stdout、NODE_ENV=test 默认 warn、默认 info）；NFR-OBS-003 修正列 P6（有意差异，P5 不要求）。见 REQ-LIB-039 |
| Q-LIBS-05 | zip basename 重复覆盖 / 路径穿越 | ⬜ 未决（P3 前定）：原实现 last-wins、不做穿越校验；Go 可复刻（bug-for-bug）或显式拒绝（登记 P5 差异）。见 REQ-LIB-043 |
| Q-LIBS-06 | write* 非原子 | ⬜ 未决：建议 P4 保留非原子保真（REQ-LIB-072），若改原子 rename 需登记 P5 有意差异 |
| Q-LIBS-07 | GeoJSON 字节格式 vs 语义 | ⬜ 未决：建议 P3 双断言（语义 JSON 相等 + 逐行格式），P5 按 REQ-MAP OPEN-1 语义对照；见 REQ-LIB-069/073 |
| Q-LIBS-08 | toFixed(2) 的 Go 移植 | ✅ **ADR-008**：Go 必须实现 ECMA-262 toFixed 语义、禁止 strconv.FormatFloat；本文件 §6.3 + IF §11 TO_FIXED_2_GOLDEN 10 向量；P3 TBD-LIB-024。见 REQ-LIB-071 |
| Q-LIBS-09 | MapDataKey 同名歧义 | ⬜ 未决（owner: nav）：navigation.ts 13 导航子集 vs libs.ts 25 全量；建议 nav 改名 NavigationMapDataKey（§8） |
| Q-LIBS-10 | 非产品可达工具范围 | ⬜ 未决：throttle 产品可达（1 处）；delay/debounce/text 不可达。建议 Go 只实现 throttle 语义，TS 重实现保留全部；见 REQ-LIB-076 |
| Q-LIBS-11 | TS 接口文件依赖方向 | ✅ **已解决**：libs.ts 已移除 navigation import，零外部依赖；Go 按 §4.2 拆包（base/io 不依赖 mapdomain） |
| Q-LIBS-12 | ReadMapDataOptions 泛型 K 的机械翻译 | ⬜ 未决（P4 评审）：建议 Go 用具体 struct + keys 切片参数，或 ReadMapDataAll + 字段选择器；见 §4.1 |
| Q-LIBS-13 | REQ-LIB 与跨域 REQ 的重叠边界（新增） | ⬜ 未决（P2 评审）：REQ-LIB-003/004/008 与 REQ-PARSER-OUT-003/REQ-GEN-009/013 存在重叠；建议规则=「库层行为以 REQ-LIB 为权威，跨域 REQ 引用而不复制」（本文件与 REQ-LIB 已按此写） |

## 11. 统计与自检（P2-W2k 定稿）

- 接口文件：**1239 行**；导出声明 **112**（18 interface + 39 type + 47 function + 6 const + 2 class）；**零外部 import**（ADR-008）。
- 标注（task-59 补全后）：@req **54 处 / 40 个不同 REQ ID**，覆盖 **REQ-LIB-001..079 全 79 条（interface-gate C4 = 100%）**；@pure 37、@stateful **36**、@throws 31、@json 12、@notProductReachable 8。
- 需求：REQ-LIB 79 条（04-requirements/REQ-LIB.md，1022 行）；追踪矩阵 TRACEABILITY-LIB.md（241 行，79/79 REQ 有行、26 个 TBD-LIB 计划）。
- 与 P1 对应：libs/base 10 个源模块 + libs/io 7 个源模块 = 17 个模块全部覆盖；WP1 13 个覆盖目标文件 100% 覆盖（14 测试文件/167 用例）。
- 校验：tsc --strict --noEmit **0 error**（命令见头部）；无 Node/浏览器专有类型（无 Buffer/fs/AdmZip/HTML）；每个函数至少一个 @pure/@stateful/@throws 标注；所有数值签名带 @units/@coords。
- **P2-gate 补全（task-59，2026-12-03）**：按 interface-gate 实测修复——① REQ-LIB @req 覆盖 68/79 → **79/79（100%）**（§0 补 REQ-LIB-001..008、§6 补 076、§13 补 077/079）；② C5 标注：libs.ts 19 个 interface 方法 purity 缺失 17 → **0**（FileSource.readUtf8/LogReporter/Logger 14 方法/BigIntJsonSideEffect.install 补 @stateful），坐标类型 Point/LineString/PositionLike 补 @coords → coords 缺失 3 → **0**；③ 门禁 C4/C5 的本文件行均达到 0 缺失（见 interface-gate-report）。
- **P2-gate C2 收敛（task-80，2026-12-03）**：① 按 **ADR-017** 修正单位表述（§4.4：game unit→map metre 投影链 19.647017/19.688425 m/unit，MAP_SCALE=20 仅显示换算，禁用 19.7553/1-20 表述；抽象单位拼写 metre/metres，标识符保留 *Meters）；② libs 权威外溢：map-data.ts re-export 8 基础类型 + Degrees、parser.ts re-export 3 单位别名 → **C2 全仓 49→34 名 / 20→16 组**（消除 libs+map-data 8 名、libs+parser 2 名）；③ 剩余 libs 相关组合与 owner 见 §8；C4 libs 保持 100%、tsc 0 error。
- 自检项：
  - [x] 语言中立、可机械翻译（§4 覆盖全部 TS 构造；Go 包拆分解决依赖环；ADR-008 定稿包映射）
  - [x] 错误模型显式（§5 黄金表；P1 消息已固化；REQ-LIB-034/035）
  - [x] bigint/hex、精度、确定性序列化契约明确（§6/§7；ECMA toFixed 黄金向量；REQ-LIB-003/006/008/070/071）
  - [x] 与 navigation.ts/map.ts 去重：**本文件为基础类型权威；GraphData/RoundaboutData schema 归 REQ-MAP/REQ-GEN + internal/mapdata；libs.ts 零外部依赖**（§1.2/§4.2/§8）
  - [x] 覆盖 geom/array/map/assert/precon/equals/throttle + io 全部模块（§2/REQ-LIB §0.1）
  - [x] REQ ↔ 接口 ↔ P1 测试 ↔ P3 计划 可追踪（§3/§9 + TRACEABILITY-LIB）
  - [x] ADR-008 决策全部落位（Q-LIBS-02/03/04/08/11 关闭；Q-LIBS-01 由 REQ-LIB 关闭）
