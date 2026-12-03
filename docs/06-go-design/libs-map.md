# P4 前置设计：Go 基础库 / 地图库实现（internal/base · mapdata · io · map）

| 项目 | 值 |
|---|---|
| 状态 | **P4-prep 设计（proposal，待 lead 评审；不改代码）** |
| 日期 | 2026-12-03 |
| 作者 | libs-map agent（P2-W3 libs/map + generator 实现 owner） |
| 目标 | 为 P3/P4 的 Go 重实现给出 libs 基础库/地图库的**包结构、算法移植规格、数值与序列化口径、并发/内存策略、黄金测试与性能基线策略**，使 P4 可以在 clean-room 仓库内**只依据 REQ + 05-interfaces + 本文 + 黄金向量**完成实现，不再阅读 TS 源码 |
| 输入依据 | REQ-LIB-001..079、REQ-MAP-001..052、05-interfaces/libs.ts/map.ts/map-data.ts、ADR-009/ADR-010/ADR-012、06-go-design/cli-lifecycle.md 6、p2-w3-libs/p2-w3-generator 报告、P1 真实地图数据实测、P1/P2 测试与覆盖率基线 |
| 写作用域 | 仅本文件 |
| 读者 | lead、P4 实现者、P3 测试 owner、P5 回归执行者、P6 打包 owner |
| 范围 | `internal/base`、`internal/io`、`internal/mapdata`、`internal/map`（22 个产品可达文件 + map-data schema；generator/parser/nav 的消费者接口在此定义依赖方向）。generator/parser 本体设计见各自 P4 设计文档 |

## 0. 摘要与推荐决策

一句话：**四个 Go 包（base/io/mapdata/map）+ 自实现 LCC/R-tree/A*/turf 子集，零第三方 Go 依赖**；所有输出（JSON 字节、浮点、图/路由/几何结果）以「P1 黄金向量 + REQ 公式」双重验收，P4 不读 TS 源码。

| # | 决策点 | 推荐 | 备选与代价 | 状态 |
|---|---|---|---|---|
| D-01 | 包布局 | `internal/base`、`internal/io`、`internal/mapdata`、`internal/map`（+ 跨域几何 `internal/geo` 供 map/generator/nav 复用），细化 `cli-lifecycle.md` §6 的 `internal/libs` 伞形目录 | 单 `internal/libs` 包：文件过多、依赖方向无法用编译期约束；TS 1:1 目录：io 与 map 相互引用会成环 | 推荐，待 lead 确认命名 |
| D-02 | schema/loader 归属 | schema 类型 + JSON codec + readers/loader 全部放 `internal/mapdata`；`internal/io` 只保留 FileSource/write/日志/json 基础 | 按 TS `libs/io/*` 1:1 拆：mapdata 类型会被 io 反向依赖（违反 ADR-009「base/io 不反向依赖 mapdata」） | 推荐（ADR-009 优先于 task 卡措辞） |
| D-03 | LCC 投影 | **自实现球面 LCC**（Snyder 公式，`R=6370997`），不引入 proj4/cgo 绑定 | 用 Go 投影库：球面/clarke 参数与 proj4 的 EPSG 管道差异不可控，数值无法对齐 | 推荐 |
| D-04 | 空间索引 | 自实现**静态 STR R-tree + best-first kNN**（`internal/map/rtree.go`），语义对齐 `PointRBush.findAll/findClosest` | 引入 tidwall/rtree 等：API/建树顺序/tie 语义不可控，多一个依赖与许可 | 推荐 |
| D-05 | A* 路由 | 复刻 TinyQueue 二叉堆（同 `_up/_down`/比较器）与 `Queue.has` 语义，节点/边按数组序迭代，**确定性** | 用 container/heap：tie-break 与 TS 不同 → 路由结果集合可能不同 | 推荐 |
| D-06 | prefabs | **按阶段顺序直接移植** `toRoadStringsAndPolygons`（不重构、不并行内层），常量/比较/分支顺序保持；golden 覆盖 4 fixture + 1,391 真实 prefab | 重新设计几何算法：输出（roadStrings/polygons/connections）无法与 P1 字节级对齐，P5 差分不可判 | 推荐 |
| D-07 | linestring 特判 | 保留 UK×0.75、Calais 分界、Travemunde `-π/4`、Plymouth troublesome point 等显式常量（REQ-CLEANUP-MAP-006 记录为 bug-parity） | 按“正确几何”重算：P1/P5 对照失败 | 推荐（P5 对照必须一处不差） |
| D-08 | turf 等价 | 自实现子集（offset/simplify/lineIntersect/bearing/bbox/nearestPoint/pointToLine/lineChunk/cleanCoords），放 `internal/geo`；不使用第三方 turf-go | 引 Go geo 库：算法变体（geodesic/rhumb、精度/顶点保留）差异难控 | 推荐 |
| D-09 | bigint/JSON | `NodeUID/ItemUID uint64`（16 位小写 hex codec）+ 显式 Marshal/Unmarshal；**不注入全局钩子**（P1 的 `BigInt.prototype.toJSON` 是 TS 遗留，REQ-LIB-006 明确 Go 用显式 codec） | 全局 patch：Go 无此概念，且会造成隐式副作用 | 推荐（与 REQ 一致） |
| D-10 | 数字格式 | `float64` + `encoding/json`（Go 的 JSON 浮点格式与 ECMA `Number.prototype.toString` 一致）+ `Encoder.SetEscapeHTML(false)`；`toFixed(10)/(2)` 用黄金向量逐点校验 | 自定义 formatter：容易与 JS 最后一位不符 | 推荐 |
| D-11 | 错误模型 | 库函数返回 `error`（数据/输入错误）；程序性错误用 `panic`（`assert/Preconditions/Unreachable` 对应 `panic(fmt.Sprintf(...))`，由 cmd 层 recover）；P1 的 `process.exit(1)` 上移到 CLI 层（REQ-LIB-035/078） | 全 error 返回：断言类代码噪音大；全 panic：CLI 无法分类退出码 | 推荐 |
| D-12 | 并发 | 读 25 个 JSON 键按文件并行（每键独立）；prefab 转换按 prefab 并行、结果按输入序收集；A* 单线程（请求级 pool）；**任何 map 迭代不得影响输出顺序** | 全串行：P4 性能不达标风险；全并行：确定性/内存峰值风险 | 推荐 |
| D-13 | 时区数据 | 二进制 `import _ "time/tzdata"`（嵌入 IANA 数据）；libs-map 自身不用时区，但成品（server 导航时间显示）需要，避免 Windows 无 tzdata 失败 | 依赖系统 tzdata：Windows 出厂环境不可靠 | 推荐（P6 打包确认体积） |
| D-14 | 测试/黄金向量 | P2/P5 主仓库用 TS 实现生成 golden JSON（一次性），P4 仓库只读 testdata；三层测试（单元黄金/性质+fuzz/真实数据差分），覆盖率 100% 门禁 | P4 自行重算期望值：等于重新实现一遍，无法发现同源错误 | 推荐（保留 clean-room 的关键） |

## 1. 范围、输入与基线

### 1.1 覆盖的 TS 产品可达模块（ADR-010 scope：libs 22 文件 / 4,119 行）

| 包 | 文件（LOC） | 测试（P1 → P2 镜像） | 关键导出 |
|---|---|---|---|
| base | array(22) assert(13) equals(11) geom(257) map(16) precon(25)；非产品可达：throttle/debounce/delay/text（REQ-LIB-076 决定 Go 范围） | 86 → 同 | 23 个 geom 函数、assert/assertExists、Preconditions/UnreachableError、集合工具 |
| io | file-source(47) graph-data(55) index(20) logger(30) mapped-data(659) roundabouts-data(69) write(93) | 58 → 同 | FileSource、readMapData/readGraphData/readRoundaboutsData、writeArray/Graph/Roundabouts/Geojson、logger |
| map | constants(563) get-common-item(116) labels(239) linestring(272) point-rbush(74) prefabs(1085) projections(115) roads(50) routing(292) | 150 → 同 | DLC/enum 常量、LCC、PointRBush、A*、prefabs、linestring、roads/labels |
| map schema | types.ts(1130，类型 only，不入 coverage) | — | 25 类地图数据 schema（map-data.ts 权威） |

P1/P2 基线：libs 22/22 文件 lines/branches/functions 100%（P1 gate 无豁免；P2 W3b/W3f 同）；P2 镜像 libs 24 test files / 317 tests 全绿。REQ 覆盖：REQ-LIB-001..079（79 条）+ REQ-MAP-001..052（其中 049/050/046..048/016/017 等与 libs 直接相关）。

### 1.2 真实数据规模（本机 ATS 实测，P4 性能/内存目标的依据）

`HOME/map/parser/` 共 270 MB、26 个 JSON；`HOME/map/gen/` 68 MB（graph 36 MB + map.geojson 32 MB）。

| 文件 | 大小 | 条数 / 键数 | 说明 |
|---|---|---|---|
| usa-nodes.json | 113.4 MB | 304,150 | 内存热点 1 |
| usa-graph.json | 36.3 MB | 66,656 节点 | 图（Neighbors + serviceAreas） |
| usa-prefabDescriptions.json | 26.9 MB | 1,391 | prefab 几何（嵌套 navCurves/mapPoints） |
| usa-roads.json | 20.9 MB | 79,278 | 内存热点 2 |
| usa-elevation.json | 20.2 MB | 543,376 | [x,y,z] 数组 |
| usa-models.json | 16.9 MB | 78,023 | |
| usa-signs.json | 8.7 MB | 34,032 | |
| usa-prefabs.json | 7.4 MB | 28,416 | |
| usa-mapAreas.json | 2.6 MB | 8,008 | |
| 其他 16 键 | 各 < 1 MB | — | cities 50 / companies 776 / countries 21 / pois 4,411 / roadLooks 212 等 |

### 1.3 依赖边界（编译期约束）

    internal/base       ← 仅 stdlib（math/sort/regexp）
    internal/io         ← base（FileSource/write/log/json；不 import mapdata/map）
    internal/mapdata    ← base + io（schema、codec、readers/loader；不 import map）
    internal/geo        ← base（turf 等价；被 map/generator/nav 复用）
    internal/map        ← base + geo + io + mapdata（投影/rtree/routing/prefabs/linestring）
    internal/tools/*    ← 上述全部（parser/generator 见各自设计）
    internal/{server,launcher} ← 全部（见 cli-lifecycle.md）

与 `cli-lifecycle.md` §6 的 `internal/libs` 对应关系：其 `internal/libs/{base,io,map,nav}` 展开为 `internal/{base,io,mapdata,map}` + 导航域自持；这是为满足 ADR-009 的「base/io 不得反向依赖 mapdata」而做的细化，需 lead 在 P4 启动前确认命名（OQ-1）。

## 2. Go 包结构与文件清单

    golang/
      go.mod                                  # module 名待 lead 定（OQ-2）
      internal/
        base/                                 # REQ-LIB-001..035
          position.go      # Position/Extent/Point/LineString/单位别名
          uid.go           # NodeUID/ItemUID/DlcGuardValue + hex codec 契约
          geom.go          # 23 个纯几何函数（5）
          verify.go        # assert/assertExists/Preconditions/Unreachable
          array.go         # rotateRight/rotateFromIndex/putIfAbsent/mapValues
          set.go           # areSetsEqual / OrderedSet 辅助
          timing.go        # delay/throttle/debounce（按 REQ-LIB-076 决定是否保留）
          text.go          # formatOrdinal 等
        io/                                   # REQ-LIB-041..045, 066..073（低层）
          file_source.go   # FileSource 接口 + fromDir + fromZip（archive/zip，basename 索引）
          write.go         # writeArray/Graph/Roundabouts/Geojson（11.3）
          log.go           # consola 等价 logger（级别/格式/颜色，11.4）
          json.go          # Encoder 构造（SetEscapeHTML(false)）、pretty/indent 帮助
        mapdata/                              # REQ-LIB-046..065 + REQ-MAP 数据契约
          schema.go        # 25 键 schema structs（Node/Road/Prefab/...，map-data.ts 字段一一对应）
          keys.go          # Key 枚举、键→文件/主键字段、恒读键（cities/companies）
          codec.go         # uid/hex reviver、graph/roundabouts 反序列化
          mapped_data.go   # MappedData 容器（map + 每键 map/切片）+ Loader
          loader.go        # readMapData：focus/includeHidden/overrides/引用裁剪（11.2）
          graph_data.go    # readGraphData/FromZip（11.5）
          roundabouts_data.go # readRoundaboutsData/FromZip + descsIndex
        geo/                                  # turf 子集（10）
          turf.go          # GeoJSON 视图类型（Point/LineString/Feature，最小面）
          offset.go        # lineOffset（degrees 语义）
          simplify.go      # simplify-js 等价（radial + Douglas-Peucker）
          intersect.go     # lineIntersect（扫描线；10.4）
          bearing.go       # bearing/distance/nearestPointOnLine/pointToLineDistance/bbox/lineChunk/cleanCoords
        map/                                  # REQ-MAP
          constants.go     # DLC 枚举/guard 表/颜色/item 类型/设施图标（3.4）
          constants_data.go# 大表（70 ATS guards、26 ETS2、SCS 文件映射；由 P2 数据生成，见 15）
          projections.go   # LCC 正/逆变换 + UK hack（4）
          rtree.go         # 静态 STR R-tree + kNN（6）
          point_rbush.go   # PointRBush 语义包装（findAll/findClosest）
          routing.go       # A*、routeKey、Mode/Context/Route（7）
          prefabs.go       # toMapPosition、toRoadStringsAndPolygons（8）
          prefabs_lanes.go # calculateLaneInfo/getLane/getCurvePaths
          prefabs_conn.go  # calculateNodeConnections
          prefabs_geom.go  # segment/v-junction/parallel 子过程（按 8.2 阶段）
          linestring.go    # getLineString + 4 个 sub-linestring + 特判常量（9）
          get_common_item.go
          roads.go         # getRoadType/getLaneSpeedClass
          labels.go        # toDealerLabel/getBranchSuffix 表驱动
      testdata/                              # 黄金向量 + 合成 fixture（P3 迁移，13）
      tools/gen-goldens/                     # 主仓库侧生成器（不在 clean-room 仓库，13.1）
## 3. 契约、类型与序列化口径

### 3.1 TS → Go 类型映射

| TS 类型（REQ-LIB-001..008） | Go 类型 | 说明 |
|---|---|---|
| `type Position = [number, number]` | `type Position [2]float64` | 数组型便于与 GeoJSON/JSON 直接对齐；提供 `X()/Y()` 访问与 `NewPos(x,y)` |
| `type Extent = [minX,minY,maxX,maxY]` | `type Extent [4]float64` | 与 P1 元组顺序一致（顺序错误在样本上可被 golden 抓到） |
| `bigint`（NodeUid/ItemUid） | `type NodeUID uint64`、`type ItemUID uint64` | 坐标数据中 uid < 2^53，但输出用 hex；**不做有符号**（P1 无负 uid） |
| `DlcGuard`（0..69/0..25） | `type DlcGuard uint8` | 与 `Set[DlcGuard]` 对应 `map[DlcGuard]struct{}`（查表用），输出排序见 3.3 |
| `MapKind = 'usa'\|'europe'` | `type MapKind string` + 常量 | 不得用 bool 或 iota，避免日志/JSON 失配 |
| `Readonly<T>` / `readonly T[]` | 值语义 `T` / `[]T` | Go 无 readonly：库对外返回新切片/值；内部可复用 buffer（文档注明生命周期） |
| `Set<T>`（有顺序语义处：graph serviceAreas.facilities、roundabouts prefabTokens、prefabs 输出） | `base.OrderedSet[T]`（`[]T` + `map[T]struct{}`，Add 保持插入序） | **JS Set 迭代顺序 = 插入顺序**；输出数组顺序必须保持（P5 字节对照） |
| `Map<K,V>`（graph/serviceAreas/roundabouts 序列化，P1 用 `[...map.entries()]`） | `mapdata.OrderedMap[K,V]`（仅在**写盘/输出**路径使用；读入后查表可用普通 map） | 同上：JS Map 插入序即输出序 |
| `undefined` 可缺省字段 | 指针（`*int`、`*string`、`*uint64`、`*bool`）+ 自定义 Marshal 或 `omitempty` 仅在「缺省=零值」安全时使用 | 反例：road.offset=0 必须输出 `0` 而不是被 omit；P1 中 undefined≠0 |
| `type JsonValue`（parser 输出/未知 JSON） | `any` + `json.RawMessage`（透传用） | 只在 parser/generator 边界使用，libs 内部不扩散 |

### 3.2 枚举与常量（REQ-MAP 2 常量总表为权威）

枚举用 `type X int` + 显式赋值 + `String()` 与 `ParseX(s string) (X, error)`；**数值必须逐项等于 P1**（已由 constants.test.ts 锁定，P4 用同一黄金表）：

| 枚举 | 取值（已确认部分） | 备注 |
|---|---|---|
| ItemType | Terrain=1 Building=2 Road=3 Prefab=4 Model=5 Company=6 Service=7 CutPlane=8 Mover=9 NoWeather=11 City=12 Hinge=13 MapOverlay=18 Ferry=19 Sound=21 Garage=22 CameraPoint=23 …（余项以 REQ/05 map-data 表为准） | 无 10/14..17/20；`toFacilityIcon/MapOverlayType` 依赖此表 |
| MapAreaColor | Road=0 Light=1 Dark=2 Green=3 NavRed=4 NavGreen=5 NavBlue=6 NavYellow=7 NavPurple=8 | prefabs colorZIndexes：{Road:3,Light:0,Dark:2,Green:1,NavRed:99,NavGreen:98,NavBlue:97,NavYellow:96,NavPurple:95} |
| MapOverlayType | Road=0 Parking=1 Landmark=4 | `MapOverlayTypeUtils.from` 对未知值 throw |
| AtsDlcGuard | Range<0,70>（0=base；1..57 州/组合；58..69 空集=总是可用） | AtsDlcGuards 70 项、AtsScsSourceToDlcGuard 20 项（base_map.scs+19 DLC） |
| Ets2DlcGuard | Range<0,26>；Ets2ScsSourceToDlcGuard 15 项 | |
| 可选 DLC | ATS 19（排除 SouthDakota）、ETS2 12（排除 HeartOfRussia） | 生成 `AtsSelectableDlcs/Ets2SelectableDlcs` |

实现方式：`constants_data.go` 由 P2 的 `05-interfaces/map-data.ts` + P1 constants 黄金表**机械生成**（一次性 codegen 脚本输出 Go 表 + 校验和），避免手抄 70×集合；P4 仓库只保留生成结果与来源 hash（clean-room：数据表来自 REQ/接口，不是阅读实现）。

### 3.3 数值、JSON 与字节级对齐（REQ-LIB-003/006/008/070/071/073）

P1 产物被 P5 以「同 commit 重建 + 内容比对」验收，因此 libs 的序列化必须做到**字节级一致**（或差异清单登记）。Go 侧规则：

1. 数字：全程 `float64`。整数值的 `bigint` 已改 `uint64`；坐标在 JSON 中为数字（可能含小数）。
2. 浮点输出：`encoding/json` 对 `float64` 使用与 ECMA `Number.prototype.toString` 相同的「最短可回读表示 + 1e-6/1e21 阈值」策略，**默认即可对齐**；不要自定义格式化。
3. HTML 转义：`encoding/json` 默认把 `< > &` 转成 `\u003c` 等，P1 的 `JSON.stringify` 不转义 → 所有写文件/HTTP JSON 必须用 `enc.SetEscapeHTML(false)`。
4. 缩进：`JSON.stringify(x, null, 2)` 对应 `json.MarshalIndent(x, "", "  ")`；注意 P1 输出**末尾无换行**（writeFileSync 不追加），Go 写文件同样不追加（除非该文件 P1 明确逐行写）。
5. `toFixed` 语义（REQ-LIB-071，Q-LIBS-08）：`Number(v.toFixed(n))` 用 `strconv.FormatFloat(v,'f',n,64)` 再 `ParseFloat` 模拟（十进制四舍五入，避免 `math.Round(v*10^n)/10^n` 的二进制放大误差）；n=10 用于投影正变换，n=2 用于 graph distance。
6. `undefined` 省略 vs `null`：P1 的 `JSON.stringify` 省略 undefined、保留 null。Go 必须用指针/自定义 Marshal 表达三态；`omitempty` 会错误省略 0/false/""。
7. 顺序：struct 字段按声明序输出（== P1 对象字面量属性序）；**禁止对 map 直接 JSON 输出**（Go map 键排序 vs JS 插入序）——输出路径统一走 `OrderedMap` 或切片。
8. 空白/换行/编码：UTF-8 无 BOM；P1 逐行 GeoJSON 格式见 `11.3`（`{`、`"type": "FeatureCollection",`、`"features":[`、逐 feature 一行逗号分隔、`]`、`}`，每行 `\n`）。
9. 大整数：JSON 中 uid 一律 16 进制小写字符串（`BigInt.toString(16)`，0 → `"0"`，无前导 0、无 `0x`）；解析只接受 `/^[0-9a-f]+$/`。

黄金校验（13.2）：writers 的字节输出对每个样例做 `assert.Equal(tsBytes, goBytes)`；数字格式边界另列（0、-0、1e-7、1e21、0.1+0.2、toFixed 半值样本如 0.125/2.675）。

### 3.4 错误模型与断言（REQ-LIB-029..035/078）

| P1 构造 | Go 对应 | 行为 |
|---|---|---|
| `assert(cond, msg)` | `base.Assert(cond bool, format string, args ...any)` → `panic(&AssertionError{...})` | P4 中仅供「程序不变量」；cmd 层 recover 后写 stderr、退出码 1（REQ-LIB-035） |
| `assertExists(v, msg)` | `base.Must[T](v *T, msg) T` / `MustAny` | nil 即 panic；与 P1 消息一致（P5 日志对照） |
| `Preconditions.checkArgument/checkState` | `base.CheckArgument(...)` 等 → panic `&PreconditionError` | 输入校验失败：库内 panic，CLI 捕获转 exit 1；**不**静默继续 |
| `UnreachableError(x)` | `base.Unreachable(x any)` → panic | P1 中仅出现在「类型穷尽 switch default」；P2 已按 ADR-004 删除静态不可达代码，P4 同样不实现（REQ-CLEANUP） |
| `process.exit(1)`（io 缺失文件等） | `error` 返回（`*MissingDataError` 分类） | 由 cmd 统一 exit 1；错误消息保留 P1 文本（`missing <file>` 等，见 11.6） |
| 第三方库 throw（proj4/turf 入参错误） | `error` / panic | 只在内部调用，输入由前置校验保证 |

日志（REQ-LIB-036..040）：`internal/io/log.go` 提供 `Logger` 接口（Debug/Info/Warn/Error + `Log`），默认实现输出 P1 风格（`ℹ`/`⚠`/`✔`/`✖` 前缀、bigint 以黄色 hex 打印的能力用格式化参数代替颜色检查、`HH:MM:SS` 等，逐条对齐 REQ-LIB-038）。P4 保留 stdout 人类可读格式以保证 P5 日志对照；P6 再评估结构化 JSON 目标（REQ-LIB-039 的目标态），需 ADR 登记。

### 3.5 base 工具与「Go 范围」判定（REQ-LIB-076）

| TS 文件 | Go 处理 |
|---|---|
| array.ts / map.ts / equals.ts | 实现（rotateRight/rotateFromIndex/putIfAbsent/mapValues/areSetsEqual；后两者返回 `OrderedMap/`普通 map 见 3.1） |
| geom.ts | 实现全部 23 个函数（5） |
| assert.ts / precon.ts | 实现（3.4） |
| delay.ts / throttle.ts / debounce.ts / text.ts | 按 REQ-LIB-076：`delay` 以 `time.After/context` 提供；`throttle` 仅当 parser 进度条需要（P4 确认）；`debounce` 是 UI 输入用，**不进入产品二进制**；`formatOrdinal` 仅 Windows 安装器文案用，归 platform 域 |

## 4. LCC 投影规格（REQ-MAP-050）

### 4.1 常量（权威：REQ-MAP 2.4；已验证于 P1 黄金）

| 常量 | 值 | 出处 |
|---|---|---|
| earthRadiusMeters | 6,370,997（Clarke 1866 Authalic Sphere） | LM/projections.ts:7 |
| lengthOfDegree | R·π/180 = **111194.87428468118** | 实测（与 REQ 近似值 111194.93 不一致，以精确值为准） |
| ATS LCC | lat1=33 lat2=45 lat0=39 lon0=−96；mapFactor=[−0.00017706234, 0.000176689948] | def/climate.sii |
| ETS2 LCC | lat1=37 lat2=65 lat0=50 lon0=15；mapOffset=[16660, 4150]；mapFactor=[−0.000171570875, 0.0001729241463] | def/climate.sii |
| ETS2 UK hack | ukScaleFactor=0.75；Calais 分界 (−31100,−5500)；sector size 4000；`sx<=-8 && sy<=-2 && !(sx===-8 && sy===-2)` 为 UK | LM/projections.ts:66-116 |

由上述参数算出的中间量（Go 应算出同值，误差 ≤1 ULP）：

    ATS:  n=0.6304776973154274  c=1.9550002015937928  rho0=7810038.407608945
    ETS2: n=0.785270637178798   c=1.7566615774651178  rho0=5060732.91407787

### 4.2 球面 LCC 正变换（proj4 `+proj=lcc +R=...` 的球面分支）

以角度制输入 `(lon, lat)`，`d = π/180`：

    φ1=lat1·d  φ2=lat2·d  φ0=lat0·d  λ0=lon0·d
    m(φ)=cos φ                                  // 球面 e=0，msfnz
    t(φ)=tan(π/4 − φ/2)                          // tsfnz，注意是「减」
    n  = ln(m(φ1)/m(φ2)) / ln(t(φ1)/t(φ2))
    c  = m(φ1) / (n · t(φ1)^n)
    ρ0 = R · c · t(φ0)^n
    ρ  = R · c · t(φ)^n
    θ  = n · (λ − λ0)
    X  = ρ · sin θ
    Y  = ρ0 − ρ · cos θ                          // 注意减号

逆变换（`Y` 与 `ρ0` 的减号方向照抄）：

    ρ = sign(n) · √(X² + (ρ0 − Y)²)
    θ = atan2(X, ρ0 − Y)
    λ = θ / n + λ0
    t = (ρ / (R · c))^(1/n)
    φ = π/2 − 2·atan(t)

**操作顺序即规格**：中间量全部保留 float64，不要代数化简（例如 `ρ0 − Y` 不可改写为 `Y − ρ0`；`sign(n)=1` 时分支可省略但须在文档注明），否则末位 ULP 会漂移。

### 4.3 包装函数（与 P1 逐函数一一对应）

| Go 函数 | 公式（操作顺序保留） | 备注 |
|---|---|---|
| `FromAtsCoordsToWgs84(p Position) Position` | `(x·mapFactor[1]·lengthOfDegree, y·mapFactor[0]·lengthOfDegree)` → LCC 逆变换 | 注意 x 用 factor[1]、y 用 factor[0] |
| `FromWgs84ToAtsCoords(lonLat Position) Position` | LCC 正变换 → `(X/mapFactor[1]/lengthOfDegree, Y/mapFactor[0]/lengthOfDegree)` → **两次除法，顺序不可合并** → `RoundTo10` | |
| `FromEts2CoordsToWgs84(p Position) Position` | 1) `sx=floor(x/4000), sy=floor(y/4000)`；2) `x-=mapOffset[0]; y-=mapOffset[1]`；3) isUk ? `x=(x+calais[0]/2)·0.75, y=(y+calais[1]/2)·0.75`；4) ×factor×lengthOfDegree → 逆变换 | sector 判断用**未减 offset 前**的 x/y（P1 顺序） |
| `FromWgs84ToEts2Coords(lonLat Position) Position` | 1) 正变换 → `x=X/factor[1]/LOD, y=Y/factor[0]/LOD`；2) `xIfUk=x/0.75−calais[0]/2+offset[0]`，`yIfUk=…`，`sx=floor(xIfUk/4000), sy=…`；3) isUk ? `x=x/0.75−calais[0]/2, y=…`；4) `+offset`；5) `RoundTo10` | 逆变换的 UK 判定用「还原后」的坐标（P1 原逻辑） |
| `RoundTo10(v)` | `s=FormatFloat(v,'f',10,64); f,_=ParseFloat(s); return f` | 对应 `Number(v.toFixed(10))` |

### 4.4 黄金向量（P1 已实测，P4 必须逐位复现；P3 固化进 testdata）

| 用例 | 输入 | 期望输出（P1 精度） |
|---|---|---|
| ATS 原点 | WGS84 [−96, 39] | [0, 0] |
| ATS 正向 | WGS84 [−100, 40] | [−17243.6767553843, −5995.7424691716] |
| ATS 正向 | WGS84 [−80, 35] | [73573.8540623988, 16006.3266987793] |
| ATS 逆向 | game [0, 0] | [−96.00000000000001, 38.99999999999999]（**注意不是精确 −96/39**） |
| ATS 逆向 | game [1000, 2000] | [−95.77253671698448, 38.64370511197155] |
| ATS 逆向 | game [−60000, −5000] | [−109.78502309981303, 39.080147183182426] |
| ETS2 原点 | game [16660, 4150] | [14.999999999999998, 49.999999999999986] |
| ETS2 英国正向 | WGS84 [−1.5, 53] | [−41442.2362587265, −24146.2273859829]（含 UK×0.75） |
| ETS2 英国逆向 | game [−50000, −10000] | [−2.6010714298704682, 50.90944769254285]（含 UK 分支） |
| ETS2 非 UK 正向 | WGS84 [15, 50] | [16660, 4150] |

验收：全部点 `assert.InDelta(1e-9)`（game 单位）/ `1e-12`（度）；另加 5,000 个真实节点坐标的 round-trip 差分（13.2 G-01）。UK 分界四角（sx/sy = −8/−2 边界）必须单列用例。

### 4.5 验收与风险

- 自实现球面公式已在推导阶段用 ATS 两个点 + ATS 逆点复现 P1 期望值（见上表，非 UK 点可逐位对齐到显示精度）；ETS2 UK 分支待 P3 黄金逐点核对。
- 风险：`tan/cos/atan2/sin` 与 V8 的 fdlibm 实现可能差 1 ULP → 末位差异；由于包装后 `RoundTo10` 会把多数差异抹平，最终输出通常逐位一致；仍以黄金为准（13）。
- 若黄金显示末位不一致且无法接受：方案 B 是把 `RoundTo10` 之前的值与 TS 差 ULP 的样本列入「已知差异白名单」（仅限证明 ULP 级、且 P5 比对通过），**不得**放宽到 1e-6。

## 5. base 几何与应用工具规格（REQ-LIB-009..028）

### 5.1 geom.go（23 个导出）

| Go 函数 | 公式/语义（与 P1 完全一致） | 边界 |
|---|---|---|
| `Translate(p, d Position) Position` | `[x+dx, y+dy]` | — |
| `Add(ps ...Position) Position` | reduce Translate，从 `[0,0]` 起 | 0 个参数返回 [0,0] |
| `Subtract(a, b Position) Position` | `[x1−x2, y1−y2]` | P1 接受 PositionLike；Go 调用方先用 `Pos()` 转换 |
| `Scale(p Position, s float64, o Position) Position` | `[(px−ox)·s+ox, (py−oy)·s+oy]` | 默认 o=[0,0] 用普通参数版 `ScaleAt` |
| `NonUniformScale(p, s, o)` | 同上分轴 | |
| `Rotate(p, θ, o)` | `sint=sinθ, cost=cosθ；[cost·dx−sint·dy+ox, sint·dx+cost·dy+oy]`（dx=px−ox） | 先算 sin/cos 再乘，顺序固定 |
| `Distance(a, b) float64` | `sqrt((x2−x1)²+(y2−y1)²)`（用 `d*d` 而非 `math.Pow`，与 V8 优化后一致） | NaN/Inf 透传（不 clamp） |
| `Magnitude(p)` | `Distance(p, [0,0])` | |
| `MidPoint(a,b) Position` | `[(x1+x2)/2, (y1+y2)/2]` | |
| `Dot(a,b) float64` | `x1·x2+y1·y2` | |
| `Center(e Extent) Position` | midpoint(min,max) | |
| `Centroid(items []XY) Position` | 逐项求和再除以 count（顺序敏感；空集除 0 得 NaN，与 P1 一致） | |
| `AngleBetweenPoints(a,b) float64` | `NormalizeRadians(acos(dot/(mag(a)·mag(b))))` | **不做 acos clamp**；越界 → NaN（P1 行为，见 OQ-4） |
| `AngleBetweenVectors(a, b [2]Position) float64` | `an=sub(endA,startA); bn=…; rotA=atan2(an.y,an.x); b=Rotate(bn,−rotA); atan2(b.y,b.x)` → NormalizeRadians | 符号约定：+π/2 = B 相对 A 顺时针（P1 注释） |
| `ToSplinePoints(start, end SplinePoint, steps int) []Position` | steps 缺省 `min(8, floor(|tan(rotStart−rotEnd)|·20)+1)`；三次 Hermite：p0/m0（`scale([cos,sin],dist)`）/p1/m1，`i=0..steps`，t=i/steps；`p0·(2t³−3t²+1)+m0·(t³−2t²+t)+p1·(−2t³+3t²)+m1·(t³−t²)` | steps≤0 → panic（P1 checkArgument）；返回 steps+1 个点 |
| `GetExtent(items) Extent` | min/max 扫描；空集 → panic（P1 checkArgument） | |
| `Contains(e Extent, p Position) bool` | `minX<=x && x<=maxX && minY<=y && y<=maxY`（闭区间） | NaN → false（P1 比较语义） |
| `Grow(e Extent, delta) Extent` | 四边加减；delta<0 → panic | |
| `NormalizeRadians(θ) float64` | `twoPi=2π; n=θ%twoPi; n=(n+twoPi)%twoPi; return n<=π ? n : n−twoPi`（区间 (−π, π]） | |
| `ToRadians(deg)` / `ToDegrees(rad)` | `NormalizeRadians(deg·π/180)` / `NormalizeRadians(rad)·180/π` | 注意 toRadians 也做 normalize（P1 行为） |

黄金向量：每个函数 ≥3 组（含负数、0、±Inf、NaN 传播语义）；spline 用表中示例（rot 0→π/2、dist 100 → 8 步 9 点，见 13.2 G-02）。

### 5.2 数组/集合/断言工具

| Go API | 语义 |
|---|---|
| `RotateRight[T](arr []T, n int) []T` | 0≤n<len；返回新切片；n=0 复制 |
| `RotateFromIndex[T](arr []T, i int) []T` | 空返回原切片；i 规范化 `((i%len)+len)%len` |
| `PutIfAbsent[K,V](m map[K]V, k K, def func() V) V` | 无则写入并返回 |
| `MapValues[K,V,U](m OrderedMap[K,V], f) OrderedMap[K,U]` | 保序 |
| `AreSetsEqual(a, b) bool` | size 比较 + 包含检查 |
| `Assert/AssertExists/Must/CheckArgument/CheckState/CheckExists` | 3.4 |
| `Delay(ctx, d)` / `Throttle` | 3.5 |

### 5.3 与 P1 的刻意差异（必须在 P4/P5 差异表登记）

1. `UnreachableError` 不实现（P2 已删除静态不可达代码；ADR-004）。
2. `assert` 在 Go 里 panic 而非 throw Error：CLI 统一 recover → exit 1；库调用方（tools）可自行 recover 分类。
3. `withPositionLike`（数组或 {x,y} 双形态）在 Go 用两个入口（`Position` 版本 + `Node.Pos()` 适配）消除运行时类型判断；语义不变。
## 6. 空间索引：静态 R-tree + kNN（PointRBush 等价）

### 6.1 语义契约（P1 `libs/map/point-rbush.ts`）

PointRBush 只处理「点」条目（`{x,y}`），对外暴露两个方法：

    FindAll(x, y, radius, maxResults, predicate) []T   // 距离升序（近→远），最多 maxResults 个
    FindClosest(x, y, [radius], [predicate]) (T, bool) // 等价 FindAll 取第 1 个

- 距离度量：**欧氏距离**（非投影/经纬度专用），内部用平方距离比较即可。
- `radius` 默认 +Inf；`maxResults` 默认 +Inf；两者 ≤0 → panic（P1 checkArgument）。
- `predicate` 过滤在「命中候选」阶段应用（rbush-knn 语义：不满足 predicate 的项不占 maxResults 名额，但仍可剪枝）。
- 返回顺序：按距离升序；**tie（距离相等）时顺序由实现细节决定**——P1 用 `rbush-knn`（ISC），其顺序取决于建树/堆序。P4 要求：`FindClosest` 在唯一最近点场景必须一致；`FindAll` 仅在需要多结果的产品路径（导航搜索候选）使用，tie 顺序差异须以「集合相等 + 距离序列相等」验收（P1 也不承诺 tie 顺序）。
- `PointRBush` 的 `toBBox`/`compareMinX`/`compareMinY` 使树按 x/y 排序建树；P4 自实现时这些是内部细节，对外只承诺上面的语义。

### 6.2 实现规格（`internal/map/rtree.go`）

    type Index[T any] struct {
        items []T                  // 原始顺序（打平时输出/诊断用）
        x, y  func(T) (float64, float64)
        root  *node                // STR 批量建树后的静态树
    }
    type node struct {
        bbox   [4]float64          // minX,minY,maxX,maxY
        leaf   bool
        kids   []*node             // 内部节点
        items  []T                 // 叶子（maxEntries=9，与 rbush 默认一致）
        index  []int               // 可选：原始下标，用于 tie-break 诊断
    }

建树：STR（Sort-Tile-Recursive）批量装载，leaf 容量 `maxEntries=9`（rsbus 默认同值；不要求与 rbush 树形一致，只影响性能/tie）。步骤：按 x 排序 → 切成 `ceil(n/9)` 个垂直条 → 每条按 y 排序 → 每 9 个成叶 → 递归按同样规则聚内部节点（内部节点 bbox 为子 bbox 并集）。复杂度 O(n log n)，304k 点约 30–60ms、内存约 20MB（含 []*node）。

kNN（best-first，与 rbush-knn 同构）：

    minDist(node, x, y) = 欧氏距离（node.bbox 到点，最近边/角）
    heap 按 (distance, 入堆序) 排序；根入堆
    while heap 非空 且 len(results) < maxResults:
        e = pop
        if e.isNode:
            for child in e.node.children:
                if minDist(child) <= radius（与当前第 maxResults 名比较可进一步剪枝）: push(child)
        else: // item
            if dist(item) <= radius && predicate(item): results.push(item)
    return results（天然升序）

要求：堆/条目节点使用与参考实现相同的「距离相同则先入先出」策略（用稳定序号作第二键），保证同一输入下可复现。

### 6.3 使用方与验收

使用方（P2 产品可达）：导航 lookups 的 search/city/country/graphNode/road/sign/poi 索引、generator `dlc-guards.ts` 的空间索引、generator map 的 v-junction/road quadtree（后者是 `d3-quadtree`，不属于本包，见 10.6）。验收：

- G-06：对 1 万个随机查询点、3 类数据（城市 50、节点 304k 子集、POI 4.4k）比较 `FindClosest` 结果（uid 相等）；对 `FindAll(radius, maxResults)` 比较距离序列（tie 允许集合差，但每个距离分组的成员集合相等）。
- 性能：304k 点建树 ≤100ms（P4-M5 实测目标），单次 kNN(1) ≤20µs，kNN(20) ≤50µs；基准数据用真实 `usa-nodes.json` 坐标。

## 7. A* 路由规格（REQ-MAP-016/017；`libs/map/routing.ts`）

### 7.1 类型与 Key

    type Direction string // "forward" | "backward"
    type Mode string      // "fastest" | "shortest" | "smallRoads"
    type RouteKey string  // <startHex>-<endHex>-<direction>-<mode>-<usa|europe>
    type Context struct {
        NodeLUT          map[NodeUID]PartialNode   // 仅需 x,y（坐标）
        Graph            map[NodeUID]*Neighbors
        EnabledDLCGuards map[DlcGuard]struct{}
        Map              MapKind
    }
    type Route struct {
        Key RouteKey; Mode Mode; Success bool
        // Success=true
        Nodes []*Neighbor; Distance, Duration, Score float64
        // Success=false
        NumIters int
    }

- `CreateRouteKey`：`fmt.Sprintf("%x-%x-%s-%s-%s", start, end, direction, mode, map)`（小写、无前导 0）。
- `ParseRouteKey`：P1 `isRouteKey` 只校验 start/end hex、direction、map，**不校验 mode**（潜在宽松）；`assertRouteKey` 校验 mode ∈ 三值。Go 保留两个函数名/语义（Go 无法区分断言型/普通型 → 返回 `(RouteKey, error)` 与 `(RouteKey, bool)` 两个 API），错误消息保留 P1 文本：`"<x> has no start node uid component"`、`"<x> is not a valid uid"` 等（P5 日志对照）。
- 起点/终点未知节点 → panic（P1 Preconditions.checkArgument 消息 `cannot find route from unknown node <hex>`）。

### 7.2 算法（必须逐行对齐）

    openSet = TinyQueue(compare: fScore[a]-fScore[b])  // 稳定数组堆，见 `7.3`
    gScore  = map[*Neighbor]float64
    fScore  = map[*Neighbor]float64
    cameFrom = map[*Neighbor]*Neighbor
    startAsNeighbor = &Neighbor{NodeUid:start, Distance:0, Duration:0, Direction:dir, DlcGuard:-1}
    openSet.push(startAsNeighbor); gScore[startAsNeighbor]=0
    h(n) = (mode=="fastest") ? 0 : Distance(n.Pos, goal.Pos)         // 其它模式用欧氏几何启发
    d(from,to) = switch mode:
        shortest:  to.Distance
        smallRoads: to.IsOneLaneRoad ? to.Distance : to.Distance*10
        fastest:   to.Duration
    while openSet.len > 0:
        numIters++
        current = openSet.pop()
        if current.NodeUID == endNodeUID:
            return success(score=gScore[current], path=reconstruct(...))
        neighbors = graph[current.NodeUID]        // 缺失 → continue（隐藏道路，非错误）
        list = current.Direction=="forward" ? neighbors.Forward : neighbors.Backward
        for to in list:                            // 保持图内切片顺序
            if !enabledDLCGuards.Contains(to.DlcGuard): continue
            tentative = (gScore[current] ?? +Inf) + d(current,to)
            if tentative < (gScore[to] ?? +Inf):
                cameFrom[to]=current; gScore[to]=tentative
                fScore[to] = tentative + h(nodeLUT[to.NodeUID])
                if !openSet.has(to): openSet.push(to)
    return failure(numIters)

- **Neighbor 身份语义**：P1 的 Map/Set 键是对象引用；`to` 必须按「边实例」身份参与 map（用 `*Neighbor` 指针或每边唯一 index），不能按结构值相等。实现建议：图加载时把每条边存为 `[]Neighbor`（值），A* 中以 `&g.Forward[i]` 取地址作为键（图只读、生命周期稳定）。
- 起始/终点相同：pop 起点即成功，path=[start,start]，Distance/Duration=0（`reconstructPath` 对单点补一个重复元素；P1 行为）。
- `reconstructPath`：从终点沿 cameFrom 回溯到起点，每步累加「当前父边的 Distance/Duration」，最后 reverse；金额公式 = 路径上所有边的和（含起点边 0）。
- 失败返回 `numIters`（不是错误）；超时/取消不在 P1 契约内（P4 若加 context 取消属新增，需 REQ 增补，不在本包默认实现）。

### 7.3 TinyQueue 复刻（tie-break 的关键）

必须复刻 npm `tinyqueue@2.0.3`（ISC）的二叉堆行为，而非 Go `container/heap`：

    push: data=append(data,item); up(len-1)
    up(pos): item=data[pos]; while pos>0 { parent=(pos-1)>>1; if compare(item,data[parent])>=0 break; data[pos]=data[parent]; pos=parent }; data[pos]=item
    pop: top=data[0]; bottom=data[len-1]; data=data[:len-1]; if len>0 { data[0]=bottom; down(0) }; return top
    down(pos): item=data[pos]; half=len>>1; while pos<half { left=2pos+1; best=data[left]; right=left+1; if right<len && compare(data[right],best)<0 {left=right; best=data[right]} ; if compare(best,item)>=0 break; data[pos]=best; pos=left }; data[pos]=item

比较器：`compare(a,b)=fScore[a]-fScore[b]`（JS 数值差；fScore 均为有限值，见 7.2 的前置不变量）。`Queue` 另外维护 `set[*Neighbor]struct{}`，`push` 前断言未存在、`pop` 后删除（P1 用 Preconditions 断言，P4 panic 消息一致）。**不要**改成 container/heap 或加稳定序号：P1 在 fScore 相等时的出堆顺序由上述 up/down 与插入序决定，路由结果（尤其多解最短路）可能因此不同；golden 必须覆盖 tie 场景（等权网格图）。

### 7.4 黄金与验收（13.2 G-07）

- 合成图：①直线 10 节点；②grid 10×10（大量 fScore tie）；③单车道 vs 双车道（smallRoads 权重）；④DLC guard 过滤导致断开；⑤不可达终点；⑥start==end。对每个 mode 比较 `Distance/Duration/Score/NumIters/NodeUid 序列` 与 P1 完全一致。
- 真实图：从 `usa-graph.json` 取 20 条 P1 可算路线（覆盖 usa/europe、三 mode、含 ferry 边），逐条比较。tie/等价路径若出现序列差异，必须证明 `distance/duration/score` 完全一致且列入差异白名单；否则视为失败。
- 性能：66,656 节点图上，任意两点 `fastest` ≤5ms（p99，M 系列本机）；A* 内存分配用对象池（`sync.Pool` 或在请求上下文复用 map），避免每请求新建 Map。

## 8. prefabs 几何引擎规格（REQ-GEN 相关；`libs/map/prefabs.ts`）

这是 libs-map 风险最高的部分：1,085 行、分支密集、输出被 generator map 与导航几何直接消费。**原则：逐阶段移植，保持求值顺序与比较顺序；先通过黄金再谈优化。**

### 8.1 数据模型（输入 `PrefabDescription`，来自 map-data.ts/REQ-PARSER）

    type PrefabDesc struct {
        Nodes           []PrefabDescNode   // origin/rotation/inputLanes/outputLanes/...
        MapPoints       []MapPoint         // road | polygon（color/offset/roadOver/nav...）
        NavCurves       []NavCurve         // start/end(position,rotation)、prevLines/nextLines、semaphoreId、trafficRule
        // semaphores/signs/trafficRules 等按 map-data 字段
    }

输出的 RoadString/Polygon 结构（与 P1 完全一致）：

    type RoadString struct { Points []Position; Offset float64; LanesLeft, LanesRight int }
    type Polygon    struct { Points []Position; ZIndex int; Color MapAreaColor }
    // toRoadStringsAndPolygons 返回 { RoadStrings []RoadString; Polygons []Polygon; IsVJunction bool; Connections map[int][]int }

### 8.2 阶段流水线（顺序即规格，不得合并/重排）

| 阶段 | 行为 | 关键点 |
|---|---|---|
| P1 partition | `mapPoints` 按 `type=="road"` 分 roadPoints / polyPoints；roadPoints 尾部若有重合点需去重（以 P1 行为为准，golden 校验） | 数组顺序保持 |
| P2 segments | 相邻 roadPoints（x/y 非重复）构成 `RoadSegment{points, offset, lanesLeft, lanesRight, snc, enc}`；`'auto'` lane 值按 pivot 点换算（`toNumber`：`'auto'`→由相邻段推断，规则见 REQ） | offset 为 0 与 undefined 语义不同：输出 0 必须写出 |
| P3 node roads | 从「prefab node 出发」的 segment 链拼接为 InternalRoadString：`canBeJoined(a,b)` = sharesPoint && 角度差 ≤25° && 非 V 型反例（isStart + distance 检查）&& offset/lanes 属性一致 | 视角/顺序按 segment 出现序 |
| P4 split | 按属性（offset/lanesLeft/lanesRight/roadOver?）变化点拆分 road string；拆分后的点归属严格按 P1 比较 | |
| P5 internal roads | 不经过 prefab node 的 segment 链（内部道路）单独成串；已用的 segment 标记 | |
| P6 V-junction | 条件 `len(roadStrings)==2 && len(roadPoints)==3 && len(nodes)==3 && 恰 1 个 offset≠0 的点`；midLine=midPoint(其余两点)→sharedPoint，±halfOffset=±(sharedPoint.offset/2) 生成两条偏移线，与两侧 road line 求交，改写共享点（交点存在时）并置 `isVJunction=true` | 这是 golden 最敏感的阶段（浮点+求交顺序） |
| P7 并行道/并流 | `toParallelRoadStrings`：对可并行化的串按其 offset 生成成对 road string（含 fuse 标记）；lane-change 后处理（Stockton highway 等）重连 | |
| P8 polygons | polyPoints 按颜色分组/顺序生成多边形；`zIndex=colorZIndexes[color]+(roadOver?10:0)`（以 P1 代码为准）；闭合/去重规则 | |
| P9 connections | `calculateNodeConnections`：对每个起始 node、每条 inputLane 递归追曲线到 ending node，去重后输出 | 与 calculateLaneInfo 分离但共享曲线遍历 |

### 8.3 子过程规格

- `toMapPosition(pos, prefab, prefabDesc, nodes)`：取 `prefabDesc.nodes[originNodeIndex]`，originNode=`nodes[prefab.nodeUids[0]]`；`prefabStart = Translate(originNode.Pos, [-prefabOrigin.x, -prefabOrigin.y])`；`rotation = originNode.rotation - prefabOrigin.rotation`；返回 `Rotate(Translate(position, prefabStart), rotation, originNode.Pos)`。（数学式：把 prefab 空间点平移后再绕 originNode 旋转。）
- `calculateLaneInfo(desc) Map[int][]Lane`：对每个 node 的 inputLanes，`getLane`：起始 curve（prevLines 空）→ `getCurvePaths` 递归 DFS 枚举到 ending node 的所有曲线链（`endingCurveIndexToNodeIndex` 由 node.outputLanes 反查）；对每条链的每段 navCurve 用 `toSplinePoints(start{o,rot}, end{o,rot})` 取点并拼接 → `Simplify(tolerance=0.1)` → 计算 `angle=AngleBetweenVectors(simplified[:2], simplified[-2:])`；收集 semaphores/trafficRules（含 curveIndex）。分支顺序 = DFS 顺序（nextLines 顺序），必须保持。
- `calculateNodeConnections(desc) map[int][]int`：对每个 node 的 inputLanes，复用曲线追踪得到 endingNodeIndex 列表，`putIfAbsent` 后 `[...new Set(numbers)]` 去重保序。
- `getCommonItem(nodeA, nodeB, mappedData, lookups)`（另一文件）：按「nodeA 的 prev/next item uid 与 nodeB 相交」找共同 item；找不到时按节点是否为 ferry/company/prefab 规则 fallback；返回 `(ItemType, descriptor)`。若返回 U/未知 → panic；P4 不实现静态不可达分支（ADR-004/012）。

### 8.4 输出与黄金（13.2 G-03/G-04）

- 单元级：对 P1 `prefabs.test.ts` 的 4 个 fixture（含 V-junction、parallel、lane-change 案例——具体 fixture 见 P1 tests/fixtures）比较 `roadStrings/polygons/isVJunction/connections` 全量 JSON（Position 逐位；若浮点路径有 ULP 差，先查公式/顺序，不得改容差）。
- 全量级：对真实 1,391 个 `prefabDescriptions` 全部转换，与 P1 产物（可由 P5 的 generator map 阶段对照，或 P2 的 TS 实现一次性导出 golden JSON，~?GB 需分片）逐字段差分；至少抽 100 个含 V-junction/路口/收费站的样本做完整 JSON 对照。
- 性能：单 prefab 中位数 <1ms、1,391 个单核 <2s（P4 目标）；转换可并行（按 prefab 索引），但**每个 prefab 内部不并行**（顺序敏感）。

## 9. linestring 规格（`libs/map/linestring.ts`；REQ-MAP/NAV 消费）

### 9.1 `getLineString` 主流程

    for i in 0..len(nodeUids)-2:
        start, end = nodes[nodeUids[i]], nodes[nodeUids[i+1]]
        item = getCommonItem(start.uid, end.uid, mappedData, lookups)
        switch item.Type:
            Road:    concat roadLineString(item, roadLooks[item.roadLookToken], start, end)
            Prefab:  concat prefabLineString(item, start, end, mappedData)
            Ferry:   concat ferryLineString(start, end, lookups)
            Company: append start.Pos, end.Pos
        // 其它类型：P1 UnreachableError（P4 不实现，ADR-004）
    return points

前置：`len(nodeUids)>1` 否则 panic（P1 checkArgument）。

### 9.2 四条子路径规则

| 子路径 | 规则 |
|---|---|
| roadLineString | splineStart = (road.startNodeUid==start.uid) ? start : end；splineEnd 对称；`ToSplinePoints(start{pos,rot=start.rotation}, end{...})`；若 splineStart≠start 则 reverse；`offset = (road.maybeDivided && roadLook.laneOffset) ? roadLook.laneOffset : roadLook.offset`；offset 为 0/undefined → 返回原样；`halfOffset = offset/2 + ((lanesLeft+lanesRight)/4)*4.5`；`lineOffset(line, -halfOffset, units:"degrees")` |
| prefabLineString | `prefab.ferryLinkUid != nil` → 直接 [start, end]（并 assert 两点都在 prefab.nodeUids）；否则 desc=`prefabDescriptions[token]`；`targetNodeUids = RotateRight(prefab.nodeUids, prefab.originNodeIndex)`；start/end index = findIndex；laneInfo=`calculateLaneInfo(desc)`；在 `laneInfo[startIdx]` 的 branches 中找 `targetNodeIndex==endIdx` 的 branch，取其 `curvePoints` 逐点 `toMapPosition`；找不到 → panic（P1 assert 消息：`no route geometry found for prefab <hex>: node <hex> => <hex>`） |
| ferryLineString | 三分支：①两边均是 ferry node 且存在 connection：intermediatePoints 为空→直线；否则构造 controlPoints=[{startFerry.x/y, rotation = token=="travemunde_p" ? -π/4 : atan2(第一中间点−startFerry)}, ...intermediatePoints, {conn.x/y, rotation = atan2(conn.y−最后中间点, ...)}]；从 controlPoints[0] 起逐段 `ToSplinePoints` 拼接；**跳过** prev.position==(-60546.875,-5859.375) 的 troublesome point 后的段；②仅一边是 ferry → 直线；③都不是 → P1 `console.error + throw`（防御；P4 不实现静态不可达/改为 panic 前先验证 REQ） |
| company | 直接两点直线 |

### 9.3 特判常量（REQ-CLEANUP-MAP-006：保留为 bug-parity）

    ukScaleFactor = 0.75            // ETS2 UK 内容放大系数
    calaisSector  = (-31100,-5500)  // UK/非 UK 分界 sector 原点（见 4.3）
    travemundeToken = "travemunde_p"
    travemundeRotation = -π/4       // 让线条绕过陆地
    plymouthTroublesomePoint = (-60546.875, -5859.375)

P4 在 `linestring.go` 顶部集中定义这些常量并逐条注释「P1 特判，P5 对照必须一致；修复需 REQ-BUG + P5 批准」。

### 9.4 黄金与验收（13.2 G-05）

- P1 `linestring.test.ts` 全部用例（road offset、prefab 曲线、ferry 分支）逐点比较；ferry 的 UK/Plymouth/Travemunde 案例单列。
- 真实数据：从 `usa-graph.json`/解析数据中抽 30 条 nodeUid 链（road/prefab/ferry 各 10），比较完整 Position 数组（严格相等；若 lineOffset 末位差 → 按 10.2 的 ULP 规则处理并登记）。
- 性能：单次 10 节点链 <100µs；导航每次 reroute 的 linestring 生成 ≤1ms。
## 10. turf 等价函数清单与规格（`internal/geo`）

### 10.1 使用清单（libs-map 直接依赖 + generator/nav 共享）

| turf 函数 | 版本/许可 | 使用方 | 是否需要 Go 实现 | 精度要求 |
|---|---|---|---|---|
| `helpers: point/lineString/polygon/featureCollection` | 7.3.3 MIT | 全 libs/generator | 仅结构体构造（`geo.Feature`），无算法 | 无关 |
| `lineOffset` | 7.3.3 MIT | prefabs（V-junction/parallel）、linestring（道路 offset） | **自实现**（10.2） | 逐位（纯算术） |
| `simplify` | 7.3.3 MIT | prefabs laneInfo（tolerance=0.1） | **自实现**（10.3） | 顶点集合与顺序一致 |
| `lineIntersect` | 7.3.3 MIT（依赖 sweepline-intersections） | prefabs V-junction | **自实现**（10.4） | 交点坐标逐位；多交点顺序按 golden |
| `bearing` | 7.3.3 MIT | navigation（gps/heading）、generator | 自实现（10.5） | ≤1e-12 度 |
| `helpers.distance` | 7.3.3 MIT | navigation search/score、generator | 自实现（haversine, 10.5） | ≤1e-9 km |
| `bbox` | 7.3.3 MIT | generator search/map | 自实现（10.5） | 精确 min/max |
| `nearestPointOnLine` / `pointToLineDistance` | 7.3.3 MIT | navigation score-line | 自实现（10.5） | ≤1e-9 |
| `lineChunk` | 7.3.3 MIT | generator search（沿线分块）、nav? | 自实现（10.5） | 切点顺序/长度一致 |
| `cleanCoords` | 7.3.3 MIT | generator | 自实现（去连续重复点） | 顶点序列一致 |
| `clustersDbscan` | 7.3.5 MIT | generator roundabouts | **不放入 internal/geo**（generator 域，按 REQ-GEN 在其设计文档定义） | — |
| `d3-quadtree` | 3.0.1 ISC | generator map/graph | 不放入（generator 域） | — |

原则：**只自实现产品路径实际调用的子集**，全部放 `internal/geo`（base 依赖）；不引入第三方 geo/投影库（许可与算法变体风险，见 14）。所有算法均以 P1 黄金向量验收（13.2）。

### 10.2 lineOffset（P1 调用 `units:"degrees"` —— 这是关键 quirk）

P1 的 `lineOffset` 来自 turf 7：先 `offsetDegrees = lengthToDegrees(distance, units)`。turf 的 factor 表中 `degrees: 360/(2π)`，故 `lengthToRadians(d, "degrees") = d·2π/360`，再 `radiansToDegrees` 得回 `d`——即**当 units 为 "degrees" 时 offset 数值不缩放**，直接作为「坐标单位」的垂直偏移量。P1 以游戏坐标（非经纬度）调用，恰好等价于「按坐标单位的平面偏移」。P4 实现：

    func LineOffsetDegrees(line []Position, offsetDegrees float64) []Position {
        segments := [][2]Position{} // 每段偏移后的 [out1,out2]
        finalCoords := []Position{}
        for i := 0; i < len(line)-1; i++ {
            seg := processSegment(line[i], line[i+1], offsetDegrees)
            segments = append(segments, seg)
            if i > 0 {
                seg2 := segments[i-1]
                if p, ok := intersectSegments(seg, seg2); ok {
                    seg2[1] = p
                    seg[0] = p
                }
                finalCoords = append(finalCoords, seg2[0])
                if i == len(line)-2 {
                    finalCoords = append(finalCoords, seg[0], seg[1])
                }
            }
            if len(line) == 2 {
                finalCoords = append(finalCoords, seg[0], seg[1])
            }
        }
        return finalCoords
    }
    // processSegment：L = sqrt((x1-x2)²+(y1-y2)²)
    //   out1.x = x1 + offset*(y2-y1)/L;  out2.x = x2 + offset*(y2-y1)/L
    //   out1.y = y1 + offset*(x1-x2)/L;  out2.y = y2 + offset*(x1-x2)/L
    // intersection(a,b)：r=ab(a), s=ab(b)；cross(r,s)==0 → 无交点；
    //   t = cross(q-p, s)/cross(r,s)；p + t·r（**直线交点，可能落在段外**——P1 行为，保留）
    //   注意：seg2[1]/seg[0] 是原地改写（最终点的连接依赖此顺序）

验收：P1 `prefabs.test.ts`/`linestring.test.ts` 的全部 road offset 用例 + 边界（2 点线、共线平行段、Z 字线）；逐位严格相等（纯 +−×÷/sqrt）。若出现 ULP 差，优先核对操作顺序（乘法/除法结合顺序、sqrt 相同）。

### 10.3 simplify（simplify-js 等价，turf `{tolerance:0.1, mutate:true}`）

    sqTolerance = tolerance*tolerance             // 0.01
    if len(points) <= 2: return points
    pts = simplifyRadialDist(points, sqTolerance) // 保留首点；相邻点 sqDist > tol 才保留；末点补回
    pts = simplifyDouglasPeucker(pts, sqTolerance)
    // DP：simplified=[pts[0]]；递归 step(first,last):
    //   maxSqDist=sqTolerance; index 未定义
    //   for i in first+1..last-1:
    //       sq=getSqSegDist(pts[i], pts[first], pts[last])
    //       if sq > maxSqDist { maxSqDist=sq; index=i }   // 严格 > ：ties 保留第一个
    //   if maxSqDist > sqTolerance {
    //       if index-first > 1: step(first, index)
    //       append pts[index]
    //       if last-index > 1: step(index, last)
    //   }
    // 结束时 append pts[last]
    // getSqSegDist：t=((p-p1)·(p2-p1))/|p2-p1|²；t>1→p2；0<t≤1→投影点；t≤0→p1；返回平方距离

注意：P1 传 `mutate:true` 原地改写输入，但调用点（prefab lane curves）的 `curvePoints` 都是新建数组；P4 一律返回新切片，语义等价（不改输入）。验收：50 条真实 navCurve 拼接点集 + 合成折线，比较输出顶点序（坐标逐位）。

### 10.4 lineIntersect（多交点顺序是风险点）

turf 7 的 `lineIntersect` 用 `sweepline-intersections`（事件扫描线），输出顺序 = 扫描事件顺序；随后按 `intersection.join(',')` 去重（保留首次出现）。P1 调用点（V-junction）只取 `features[0]`——当两条线存在多个交点时，顺序影响结果。P4 规格：

1. 实现扫描线（事件按 x 排序、同 x 按 y；活跃段按 y；交点事件按 x 插入事件队列）——与 sweepline-intersections 的确定性顺序一致；
2. 或先实现暴力两两求交（线 1 段外层、线 2 段内层追加），再用 golden 校验 `[0]` 是否受影响；
3. 相交判定：标准线段相交；共线重叠按 sweepline-intersections 的行为（重叠段返回端点交会点），以 P3 golden 固化；
4. 输出去重后 `[]Position`；调用方需要 Feature 时由 `internal/geo` 包装。

验收：真实 1,391 prefab 的 V-junction 用例（golden 中 `IsVJunction` 与改写后的点）逐位一致；额外构造多交点/共线/端点相切 fixture。

### 10.5 其余函数（公式）

| Go 函数 | 规格 |
|---|---|
| `Bearing(from, to Position) float64`（lngLat 度） | `lon1,lon2,lat1,lat2 转弧度；a=sin(Δlon)·cos(lat2)；b=cos(lat1)·sin(lat2)−sin(lat1)·cos(lat2)·cos(Δlon)；atan2(a,b)` 转度；final=true 变体：`(Bearing(to,from)+180) mod 360`（Go `math.Mod` 与 JS `%` 对负数的符号行为需逐例验证） |
| `HaversineDistance(a,b Position) float64` | turf `distance` 默认 km：R=6371008.8；`dLat=(lat2−lat1)·π/180, dLon=(lon2−lon1)·π/180；h=sin²(dLat/2)+cos(lat1)·cos(lat2)·sin²(dLon/2)；2R·asin(sqrt(h))`。注意：P1 中「地图内距离」用 base 的欧氏距离，「经纬度距离」才用 turf——不可混用 |
| `BBox(coords [][]Position) Extent` | 二维 min/max；空输入按 turf 行为返回 [Inf,Inf,−Inf,−Inf] |
| `NearestPointOnLine(pt Position, line []Position) (Position, float64, int)` | 逐段把 lng/lat 当平面做投影（turf 行为），t 截断到 [0,1]，候选点；用 `HaversineDistance` 取最小；返回点/距离(km)/段索引 |
| `PointToLineDistance(pt, line) float64` | 取 NearestPointOnLine 的距离 |
| `LineChunk(line []Position, length float64) [][]Position` | 沿段用 `HaversineDistance` 累计，到 length 处按比例插值切点；末段不足保留；length 单位以调用点 P1 参数为准（km） |
| `CleanCoords(line []Position) []Position` | 删除连续相同点（精确 ==）；首末去重规则按 golden（LineString 保留首末） |

### 10.6 明确不放进本包

`d3-quadtree`、`geojson-vt`、`vt-pbf`、`polygon-clipping`、`@turf/clusters-dbscan` 属 generator/server/tools 域，由各自 P4 设计定义 Go 方案。本包只保证 `10.1` 表中的共享几何函数；若 generator 需要新函数，扩展 `internal/geo` 并按同样黄金流程验收（禁止在 generator 内私接第三方 geo 库）。

## 11. io / mapdata 规格（REQ-LIB-041..073）

### 11.1 25 个 MapData 键（REQ-LIB-052；字段以 05-interfaces/map-data.ts 为权威）

| key | 文件 | 主键/形态 | 容器 | 通用 reviver |
|---|---|---|---|---|
| nodes | `<map>-nodes.json` | uid→Node | map | **无**（专属后处理：uid/forwardItemUid/backwardItemUid 转 uint64） |
| roads | roads.json | uid→Road | map | bigint |
| prefabs | prefabs.json | uid→Prefab | map | bigint |
| ferries | ferries.json | token→Ferry | map | bigint |
| companies | companies.json | uid→CompanyItem | map | bigint |
| companyDefs | companyDefs.json | token→Company | map | bigint |
| cities | cities.json | token→City | map | bigint |
| countries | countries.json | token→Country | map | bigint |
| mapAreas | mapAreas.json | uid→MapArea | map | bigint |
| dividers | dividers.json | uid→Building\|Curve | map | bigint |
| models | models.json | uid→Model | map | bigint |
| modelDescriptions | modelDescriptions.json | token→ModelDescription | map | bigint |
| prefabDescriptions | prefabDescriptions.json | token→PrefabDescription | map | **无**（uid 字段为 hex 字符串，需逐字段专用解码） |
| roadLooks | roadLooks.json | token→RoadLook | map | bigint |
| signs | signs.json | uid→Sign | map | bigint |
| signDescriptions | signDescriptions.json | token→SignDescription | map | bigint |
| achievements | achievements.json | token→Achievement | map | bigint |
| cargoes | cargoes.json | token→Cargo | map | bigint |
| routes | routes.json | token→Route | map | bigint |
| mileageTargets | mileageTargets.json | token→MileageTarget | map | bigint |
| trajectories | trajectories.json | uid→TrajectoryItem | map | bigint |
| triggers | triggers.json | uid→Trigger | map | bigint |
| cutscenes | cutscenes.json | uid→Cutscene | map | bigint |
| pois | pois.json | **数组** Poi[] | slice（不 mapify） | bigint |
| elevation | elevation.json | **数组** [x,y,z][] | slice（不 mapify） | 无 |

### 11.2 readMapData 语义（REQ-LIB-052..065；顺序即规格）

    ReadMapData(source, map, options) (*MappedData, error)
      options: MapDataKeys []Key（非空，否则 panic）、IncludeHiddenRoadsAndPrefabs bool、
               Focus *FocusOptions{City string | Coords [2]float64, RadiusMeters float64}、
               DataOverridesJSONPath *string

1. **文件存在性检查**：对每个请求 key 检查 `<map>-<key>.json`；缺失 → logger.error 输出 P1 多行消息（列出缺失文件 + `re-export JSON files using parser and try again.`）；P1 `process.exit(1)` → Go 返回 `ErrMissingData`（含同样消息），CLI 退出 1。
2. **overrides**（可选）：读取 `[]MappedDataOverride`；仅 `forceSecret`：日志 `loading forceSecret override: <comment>`，收集 `roadAndPrefabUids`；其它 type → panic（P1 Unreachable）。
3. **恒读 cities/companies**（无论是否请求）：用于 focus 与公司一致性；预计算 `allCompanyPrefabs = set(company.prefabUid)`。
4. **focus 解析**：`city` → 在 allCities 中匹配 `c.name.ToLower()==city.ToLower() || strings.HasPrefix(c.token, city.ToLower())`；未找到 → logger.error `unknown focus city <x>` + P1 `exit(2)`（Go 返回 `ErrUnknownFocusCity`，CLI 退出 2）；命中 `[c.x,c.y]`、cityName；`coords` → 直接使用 game 坐标。日志：`focusing on <cityName|coords> <wgs84.toFixed(3)> (<radius> meters)`（对应 map 的投影逆变换）。
5. **逐 key 读取**（遍历顺序 = MapDataKeys 首次出现序，去重后）：
   - nodes：filter `Distance<=radius+1000`；mapify(uid)；**特殊后处理**：3 个 uid 字段 hex→uint64
   - roads：transform forceSecret（命中→hidden=undefined/secret=true），filter `(includeHidden || !hidden) && focus`；收集 start/endNodeUid
   - prefabs：transform forceSecret；filter `(includeHidden || companyPrefab || !hidden) && focus`；收集 nodeUids
   - ferries：filter focus；收集 nodeUid 与 connections[].nodeUid
   - signs / models / companies / dividers：filter focus；收集 nodeUid（models/companies/signs）或 start/endNodeUid（dividers）
   - mapAreas：filter `focus+200`；收集 nodeUids
   - cities：allCities.filter(focus)（不读文件）
   - countries：filter `countryTokens.Contains(token)`（countryTokens = focused cities 的 token 集）
   - companyDefs：filter `company.cityTokens 任一 ∈ cityTokens`
   - roadLooks / prefabDescriptions / modelDescriptions / cargoes / signDescriptions：**全量、无过滤**
   - achievements / routes / mileageTargets / cutscenes / trajectories / triggers：**忽略 focus 全量读**；trajectories/triggers 收集 nodeUids、cutscenes 收集 nodeUid、mileageTargets 收集非空 nodeUid
   - pois：slice，filter focus；收集引用（landmark/road→nodeUid；facility parking_ico→itemNodeUids；其余 facility 类型与 viewpoint/ferry/train/company 不收集）
   - elevation：slice，filter focus（用 [x,y] 欧氏距离）
6. **公司一致性裁剪**（companies 且（prefabs 或 nodes）加载时）：若 `prefabs[company.prefabUid]` 缺失 → 删除该 company 及其 node。
7. **日志与 nodes 裁剪**：每个请求 key 输出 `<size|len> <key>`；若 nodes 加载且引用集非空：输出 `preserved <refs>/<total> (<pct>%) nodes`，然后删除未被引用的 nodes。
8. 返回 `{map, ...}`；未请求的键为 nil。

Go 类型侧：`type MappedData struct { Map MapKind; Nodes map[NodeUID]Node; Roads map[...]...; Pois []Poi; Elevation [][3]float64; loaded map[Key]bool }` + `Loader.Keys()` 记录已加载键，消费者必须只访问已请求键（Go 无 TS 的 `Pick<MappedData,K>` 类型级能力，用文档 + 可选 `Loaded(key) bool` 断言；OQ-5）。

### 11.3 写文件（REQ-LIB-066..072）

| Go API | 格式（与 P1 字节对齐） |
|---|---|
| `WriteArrayFile` | `json.MarshalIndent(v, "", "  ")`（`SetEscapeHTML(false)`）；末尾**无**换行 |
| `WriteGraphFile` | 同上；`distance` 先 `toFixed(2)`（用 `FormatFloat('f',2)` 再 ParseFloat，P1 是 `Number(v.toFixed(2))`，最终 JSON 为最短表示如 1.20→1.2）；`Set→[]`、`Map→[]entry`（保插入序） |
| `WriteRoundaboutsFile` | `Set→[]`、嵌套 `Map→[]entry`（保持插入序） |
| `WriteGeojsonFile` | 逐行：`{` / `"type": "FeatureCollection",` / `"features":[` / 每 feature 一行紧凑 JSON（非最后加 `,`）/ `]` / `}`，每行以 `\n` 结尾（含最后一行）；element 序列化同样 `SetEscapeHTML(false)` |

### 11.4 FileSource（REQ-LIB-041..045）

- 接口：`Has(name) bool / ReadUTF8(name) (string, error) / Describe() string`。
- `FromDir`：`filepath.Join`；`Has` 用 stat；错误消息含完整路径。
- `FromZip`：`archive/zip`；索引 **basename**（`path.Base(entry.Name)`，跳过目录；同名后者覆盖前者——与 P1 Map.set 一致）；未命中 → `zip <path> has no entry named <name>`；UTF-8 读取。注意：P1 用 JS `path.basename`（POSIX 语义），Go 用 `path.Base` 而非 `filepath.Base` 以保持对反斜杠条目的行为（OQ-6）。
- `Describe`：目录→路径；zip→zip 路径（日志用）。

### 11.5 graph / roundabouts 读取（REQ-LIB-046..051）

- `ReadGraphData`：读 `<map>-graph.json`；日志 `reading <map> graph data...` / `<n> graph nodes` / `<n> service areas`；reviver：`graph`→`map[NodeUID]Neighbors`（hex key→uint64）、`serviceAreas`→`map[uint64]ServiceArea`、`facilities`→set、`uid`/`*Uid`→hex→uint64（断言小写 hex）。输出容器保序（`OrderedMap`）用于写回。
- `ReadRoundaboutsData`：日志 3 行；reviver：`prefabTokens`→set、`paths`→`map[uint64]map[uint64]RoundaboutExit`、`cycleNodeUids`→[]uint64；构建 `descsIndex`：遍历 descs 的 paths keys → index（后写覆盖先写）。
- `Read*FromZip` 便捷函数。

### 11.6 日志（REQ-LIB-036..040）

- `internal/io/log.go`：`type Logger interface { Debug/Info/Warn/Error(format string, args ...any) }` + 默认实现；级别映射 P1 consola：0=error（✖）、1=warn（⚠）、3=info（ℹ）、4=debug；`logger.log`（无前缀普通输出）→ Info。
- 格式：非 TTY 默认无 ANSI 颜色；bigint 打印按 REQ-LIB-038 的黄金字符串（P1 consola 显示为 `123n`；P4 用 `<%x>?` 需以 TBD-LIB-038 黄金固化）；时间戳/前缀规则逐条对齐 REQ-LIB-038。
- 必须逐字一致的消息：missing JSON 多行消息、focus city 消息、zip/目录错误、`10.2` 中的 assert 文本；其它 info/debug 建议一致，P5 允许按 P5 计划归一化（P4 差异表登记）。

## 12. 并发、内存与性能策略

### 12.1 数据结构选择（按热点排序）

| 数据 | 规模 | Go 表示 | 理由 |
|---|---|---|---|
| nodes | 304k | `map[NodeUID]Node`（M1）/ `[]Node + map[NodeUID]uint32` 索引（M5 优化） | `Node` 无指针字段（uid 数值、uid 引用为 uint64、字符串 token 少量）→ 值语义可被 GC 快速扫描；map 值版本简单、内存约 36MB |
| roads | 79k | `map[NodeUID]Road` / 同上级优化 | 同上 |
| graph | 66.6k 节点、约 30-40 万条边 | `map[NodeUID]Neighbors`，Neighbors{Forward,Backward []Neighbor} | 边只读；A* 需要按边实例取地址 → 切片元素地址稳定（禁止 append 后长期持有旧指针，加载完成后不再扩容） |
| prefabDescriptions | 1,391 个、嵌套数组（navCurves/mapPoints/nodes…） | 普通 struct + []T | 深层嵌套指针多、GC 压力主要来源；M5 可把 navCurves/mapPoints 扁平化为 arena（12.3），但 API 不变 |
| elevation | 543k 三元组 | `[]float64` 扁平（x,y,z 连续），提供 `ElevationAt(i) [3]float64` | 13MB vs 对象版 ~30MB+ |
| pois | 4.4k | `[]Poi`（按 type 分具体 struct，解码时分配） | 数量小，interface 可接受 |
| 大枚举表 | — | `[]GuardEntry` 常量数组 + `map[DlcGuard][]Dlc` | 常量只读；用数组避免 map 初始化顺序依赖 |
| 输出大数组（map.geojson features、roadStrings） | 数十万 | `[]Feature` 预分配 `make([]T,0,n)` | 避免 append 反复扩容；写盘走流式（11.3） |
| Map/Set 顺序敏感处 | graph/roundabouts 输出 | `mapdata.OrderedMap/OrderedSet` | JS 插入序是输出契约 |

### 12.2 并发契约

- **只读数据可并发**：`MappedData`、`GraphData`、`RoundaboutData` 加载完成后即视为不可变，可被导航路由/搜索/瓦片请求并发读取（库不提供内部锁）。
- **Loader 不并发安全**：一次加载一个 map；并发加载不同 map 由上层控制。
- **读并行**：25 个 JSON 文件互不依赖 → worker pool（默认 4，环境变量 `CODRIVER_LOAD_WORKERS` 可调）；每个 worker 解码后立即 filter/prune，按 key 的请求顺序输出日志与错误（错误先收集，最后统一返回第一个）。注意峰值内存：全部键同时解码约 500MB，4 worker 下 ~1.2× 文件大小仍是主要峰值源（12.3）。
- **prefab 转换并行**：按预分配索引 `jobs[i]=prefabs[i]` 分给 NumCPU worker，结果写 `results[i]`（切片预分配、单写者）→ 输出顺序确定；A* 等其它 libs 函数保持单 goroutine 纯函数语义，便于单元测试与确定性。
- **日志**：单 mutex 保证一行原子（并发读日志不交错）；P4 不引入 per-goroutine buffer（P5 日志对照需要顺序可解释）。
- **禁止**：在库内部启动后台 goroutine/定时器（P1 无此行为；生命周期归 launcher/server）。

### 12.3 内存预算（ATS 全量，avr 目标）

| 阶段 | 估算 | 优化手段 |
|---|---|---|
| 25 键 JSON 解码峰值 | 500–700MB | 并行度限制；立即裁剪（引用集、focus）；streaming decoder 对超大 nodes/elevation 用 `json.Decoder` 逐个元素解码（避免整文件 string + 结构体双份） |
| 加载后常驻（parser 全量） | 220–300MB | nodes/roads/graph 值类型 + 扁平 elevation；prefabDescriptions 占 60–90MB |
| server 子集（nodes/roads/prefabs/companies/cities/countries/roadLooks/prefabDescriptions/graph/ferries/mapAreas/pois） | 150–220MB | 同 loader 裁剪逻辑默认加载子集 |
| + 瓦片索引（geojson-vt 等价，generator/server 域） | +150–250MB | 不属于本包；总量目标 RSS ≤600MB（P5 实测 Node 基线后固化，P4-M5 填表） |
| parser 工具全流程（含写盘） | ≤1GB 峰值 | 分批写盘；构建完及时释放中间 map（`runtime/debug.FreeOSMemory` 仅在 CLI 退出前，非库内） |

### 12.4 性能目标（provisional；P4-M1..M5 实测后与 P5 基线一起固化）

| 场景 | 目标（M 系列本机） | 基准方法 |
|---|---|---|
| ReadMapData 全 25 键（真实 ATS，含裁剪） | ≤ 1.5s（目标 ≤ Node 版 0.7×；Node 基线由 P5 同 commit 采） | `go test -bench BenchmarkReadAll` + pprof |
| server 加载子集 | ≤ 600ms | 同上 |
| PointRBush 建树 304k | ≤ 100ms | BenchmarkIndexBuild |
| kNN(1) / kNN(20) | ≤ 20µs / ≤ 50µs | BenchmarkFindClosest |
| findRoute（66k 节点真实图） | ≤ 5ms p99 | BenchmarkFindRoute（20 条真实路线） |
| toRoadStringsAndPolygons 单 prefab | 中位 ≤ 1ms | BenchmarkPrefab（1,391 真实描述） |
| 全 1,391 prefab 转换（单核） | ≤ 2s | 同上 + `benchstat` |
| getLineString 10 节点 road+prefab | ≤ 100µs | BenchmarkLineString |
| 序列化（graph 36MB JSON） | ≤ 400ms | BenchmarkWriteGraph |

基准必须可在 CI（无真实数据）用 `-short` 跳过或使用合成数据；真实数据基准在 nightly/self-hosted（P5 计划）。性能回归门禁：`benchstat` 对比基线的 p<0.05 且中位数退化 >20% 告警（P6 CI 接入，ADR 需登记）。

## 13. 测试策略与黄金向量（P3 重用；P4 验收）

### 13.1 clean-room 边界与 golden 生成流程

P3/P4 在独立仓库（D5：禁止读取原 src）。因此**期望值必须由主仓库侧一次性生成、以不透明数据交付**：

    主仓库（P2/P5，允许读 src）→ tools/gen-goldens（Node/TS）
      ├─ goldens/G-01-projections.json          （投影 500+ 点）
      ├─ goldens/G-02-geom.json                 （每个 base 函数向量）
      ├─ goldens/G-03-prefabs-fixtures/*.json   （合成/真实 prefab 转换结果）
      ├─ goldens/G-05-linestring.json           （真实链 Position 数组）
      ├─ goldens/G-06-rtree.json                （查询→uid/距离）
      ├─ goldens/G-07-routing.json              （合成图+真实路线）
      ├─ goldens/G-08-io/*.json + expected bytes
      ├─ goldens/G-09-codec.json                （uid/toFixed/顺序样例）
      └─ MANIFEST.json + SHA256SUMS             （P1 commit、node 版本、数据 stamp、生成命令）
    clean-room 仓库（P3/P4）→ testdata/goldens/（只读、按需裁剪体积）

- 黄金文件里**只放输入/输出数据**（不含 TS 源码、不含实现注释），P4 不因 golden 获得实现细节；格式为语言中立 JSON。
- 生成器需确定性：键排序、浮点用 `JSON.stringify` 原样输出（避免重新格式化丢失末位）；大文件用 tar.zst 分片（G-04 全量 prefab 输出可 ~1-2GB，P5 差分时再用，不必全部进 P3 仓库）。
- 每类 golden 带 `tolerance.json`：投影 1e-9（game 单位）/1e-12（度）；几何纯算术 0（逐位），三角函数链 1e-12；prefab/linestring 0（逐位；若发现 ULP 差须逐例评审）。

### 13.2 黄金类别（G-01..G-09）

| ID | 内容 | 量级 | 用途 |
|---|---|---|---|
| G-01 | ATS/ETS2 正/逆变换网格（含 UK 边界、Calais 四角、真实节点 round-trip） | 500 fwd+500 inv + 5,000 round-trip | 投影（4.4） |
| G-02 | base geom 23 函数 × 3-8 组（含 NaN/Inf、极值）+ spline 20 组 | ~200 例 | 5 |
| G-03 | prefab 转换：P1 fixture 4 个 + 100 真实 prefab 全量输出 JSON | 104 份 | `8`（P4-M3 门禁） |
| G-04 | 真实 1,391 prefab 全量输出（tar.zst 分片） | ~1-2GB | P5 差分；P4-M5 抽样跑 |
| G-05 | linestring：P1 用例 + 30 条真实链（road/prefab/ferry 各 10） | 40 例 | 9 |
| G-06 | PointRBush：10k 查询（FindClosest/FindAll radius 变体） | 10k | 6 |
| G-07 | A*：6 合成图 × 3 mode + 20 真实路线 | ~40 例 | 7 |
| G-08 | io：FileSource dir/zip、readers（含 focus/overrides/hidden 组合）、错误消息、writers 字节输出 | 30+ 例 | 11 |
| G-09 | codec/格式：uid hex、toFixed 半值样本、graph/roundabouts 嵌套 Map/Set 输出、有序集合 | 50 例 | `3.3`/`11.3` |

### 13.3 分层测试

1. **单元（table-driven）**：golden → Go struct；比较器：`assertBitEqual`（float 用 `math.Float64bits` 相等）用于 G-02/G-03/G-05/G-08 字节；`assertInDelta` 用于 G-01（阈值见 13.1）；错误用例断言 `error` 文本/退出分类。
2. **性质 + fuzz**：
   - 几何：`Distance(a,b)==Distance(b,a)`、`Rotate(Rotate(p,θ),−θ)≈p`（容差 1e-12）、spline 端点/首末切线方向（±1e-9）。
   - R-tree：随机 10k 点，与暴力法比较 `FindClosest` 距离 & `FindAll` 成员集合（tie 距离组内集合）。
   - A*：随机小图与 Dijkstra 参考实现比较 cost（distance/duration/smallRoads 权重一致）；不可达一致；numIters 不比较。
   - codec：uid 序列化/反序列化 round-trip（含 0、2^64−1 上界？P1 数据最大 <2^53，仍测 uint64 边界）；schema JSON round-trip 字节相等（对 golden 输入）。
   - Go fuzz targets：`FuzzParseRouteKey`、`FuzzUIDCodec`、`FuzzGraphReviver`、`FuzzLineOffsetPolylines`。
3. **真实数据集成（P4/P5）**：`CODRIVER_MAP_DIR` 存在则跑（否则 `t.Skip`，与 P1 同策略）：
   - 全量 `readMapData` 后统计断言（nodes=304,150、roads=79,278、prefabs=28,416、prefabDescriptions=1,391，按 stamp 版本表）；
   - 1,391 prefab 全量转换差分（G-04）；
   - 20 条真实路线；
   - 全量 map.geojson 生成属 generator 域（见其设计），但 libs 需保证其输入（prefabs/linestring/routing）一致。
4. **确定性/重复性**：对 prefab 转换、graph 读取后写回、OrderedMap 输出各跑 `-count=2`（Go map 迭代随机化若泄漏到输出，两次运行字节会不同 → 必须失败）；CI 加 `GODEBUG=randseednop=0`？更直接：同一测试内两次调用 + 不同 `GOMAXPROCS` 比较结果完全相同。

### 13.4 覆盖率与质量门禁

- 目标：`internal/{base,io,mapdata,map,geo}` lines/branches/functions **100%**（与 P2 gate 同口径；防御性真数据分支可用 `//go:build ignore`? 不允许——P4 覆盖率用 Go 原生 `go test -coverprofile` + `gocovmerge`；如遇不可达防御分支，删除而非豁免，ADR-004/012 精神）；
- `go vet`、`gofmt`、`golangci-lint`（可选）、`-race`、`staticcheck`（M6 接入）；
- `go test ./... -count=2` 全绿（顺序无关）；`-bench` 基线入库；`go mod tidy` 无第三方依赖（libs-map 目标）。
- 与 P3 测试的边界：P3 先写「按 REQ 的 Go 测试」（可先红）；P4 实现过门禁后，P3 测试成为回归。P3 测试 ID 建议：`TBD-LIB-001..079` / `TBD-MAP-001..052` 与 golden 文件一一映射（P3 owner 固化），并在 `TRACEABILITY-LIB/MAP` 中逐条标注。

## 14. 第三方依赖与许可

| P1 依赖 | 版本/许可 | P4 方案 | 许可/备注 |
|---|---|---|---|
| proj4 | 2.15.0 MIT | 自实现球面 LCC（4） | 公式来自公开文献（Snyder），无代码复制义务；保留 attribution 到 REQ/设计文档 |
| rbush | 4.0.1 MIT | 自实现 STR R-tree（6） | 算法公开（STR Leutenegger 1997） |
| rbush-knn | 4.0.0 ISC | 自实现 best-first kNN（6） | 同上；P4 不逐行复制 |
| tinyqueue | 2.0.3 ISC | 复刻堆行为（7.3，行为契约，非代码复制） | 仅结构/算法，标准二叉堆 |
| @turf/* | 7.3.x MIT | 自实现 10.1 子集 | turf 是 MIT；P4 依据 REQ + golden 重写；若未来出现「逐行移植」需 NOTICE 标注 |
| sweepline-intersections | MIT（turf 依赖） | 自实现扫描线/暴力（10.4） | |
| d3-quadtree / polygon-clipping / geojson-vt / vt-pbf | ISC/MIT | 不属本包（generator/server 设计） | 见 generator P4 设计 |
| adm-zip | MIT | stdlib `archive/zip` | Go 标准库 BSD-3 |
| consola | MIT | 自实现 logger（11.6） | |
| time/tzdata（标准库） | BSD-3 | §D-13 嵌入 | 约 450KB；仅在 cmd 层 import，不进 libs |
| zod（nav） | MIT | 不属本包 | REQ-TEL 域 |

**Go 依赖策略**：libs-map 目标 **仅 Go 标准库**（无 `go.sum` 条目）。允许的间接例外：`time/tzdata`（标准库嵌入数据）、P6 需要时 `golang.org/x/…` 仅用于平台/CI（不进 libs）。引入任何第三方 Go 库须 ADR 登记（原因/许可/版本/可替代性）。

**数据/第三方资源许可**：fixture 与 golden 中的真实地图数据仅用于开发/测试（游戏数据许可约束，不入发行物）；Natural Earth geojson 等 generator resources 见 generator 设计。P3 仓库的 testdata 需附 `PROVENANCE.md`（来源、生成命令、不再分发声明）。

## 15. P4 实现计划（建议拆分与验收）

| 里程碑 | 内容 | 依赖 | 验收 |
|---|---|---|---|
| M0（0.5d） | 仓库骨架：go.mod、包空文件、CI（fmt/vet/test/race）、testdata 目录与 golden 引入脚本（校验 SHA） | lead 定 module 名（OQ-2） | CI 绿；`go list ./...` 通过 |
| M1（2-3d） | base（geom/array/set/assert/uid）+ io（FileSource/write/log）+ mapdata schema/codec + G-09 | M0 | G-02/G-09 通过；base/io/mapdata 覆盖 100%；cycle 检查（依赖方向） |
| M2（2d） | projections + rtree/point_rbush + constants/roads/labels + G-01/G-06 | M1 | G-01/G-06 通过；projections 黄金 1e-9；rtree 差分 |
| M3（4-5d） | prefabs（8 全部阶段）+ prefabs_lanes/conn + G-03 | M1/M2（turf offset/simplify/intersect） | P1 fixture 4 个全等；100 真实 prefab 抽样全等；覆盖 100% |
| M4（2d） | linestring + get_common_item + routing + G-05/G-07 | M2/M3 | 全部 golden；20 真实路线一致 |
| M5（2-3d） | mapdata loader 全 25 键 + focus/overrides/reference 裁剪 + G-08 全量 + 真实数据集成 | M1/M2 | 全量读入统计一致；loader 差分；性能初测 |
| M6（2-4d） | 性能调优（arena/并行/解码优化）+ 基准入库 + 文档/差异表 | M1-M5 | `12.4` 目标达成或登记偏差；`-race`/`-count=2` 全绿；覆盖 100% |

合计约 15–19 人日（1-2 人并行可压缩）。风险最大是 M3（prefabs）与 M5（loader focus/裁剪语义密集）。每个 M 的完成标准 = 「golden 全绿 + 100% 覆盖 + 无第三方依赖」。

## 16. 风险与开放问题

### 16.1 风险登记

| # | 风险 | 影响 | 缓解 |
|---|---|---|---|
| R-01 | 三角函数/浮点路径与 V8 差 1 ULP | 投影/几何 golden 末位不一致 | 4.4 容差分档（1e-9/1e-12）；逐例评审；不放大到 1e-6；RoundTo10 吸收多数差异 |
| R-02 | `toFixed` 半数样本（0.125/2.675 等）语义差异 | graph distance 字节不一致 | 3.3 用 FormatFloat('f',n) 模拟 + G-09 半值样本 |
| R-03 | JSON 浮点/转义/顺序 | 产物字节不一致（P5 比对失败） | SetEscapeHTML(false)、禁止 map 直出、结构体字段序、G-08/G-09 字节断言 |
| R-04 | A* tie-break（等权路径）与 TinyQueue 出堆顺序不同 | 路由结果路径不同 | 复刻 TinyQueue（7.3）+ 等权网格 golden；差异仅允许「cost 相同且白名单登记」 |
| R-05 | prefabs 分支/比较顺序漂移（几何等价但顶点不同） | generator map 产物/导航几何差异 | 逐阶段移植 + 逐位 golden（4 fixture + 100 真实 prefab）；禁止“等价简化” |
| R-06 | lineIntersect 多交点顺序 | V-junction 改写点不同 | 扫描线实现 + golden 覆盖多交点/共线；必要时按 golden 调整输出序 |
| R-07 | loader focus/裁剪语义漏项 | 导航/生成器数据缺失或多余（难以定位） | 11.2 列出逐 key 规则 + G-08 组合用例（focus city/coords、hidden、overrides、引用裁剪、公司一致性） |
| R-08 | 内存峰值（25 键全解码）超预算 | OOM / 页面卡顿 | 并行度限制、streaming decode、读后立即裁剪；12.3 预算与 pprof 门禁 |
| R-09 | Go map 迭代顺序泄漏到输出 | 两次运行结果不同、P5 比对随机失败 | OrderedMap/OrderedSet；13.3 的 -count=2/不同 GOMAXPROCS 确定性测试 |
| R-10 | clean-room 污染（golden 含实现细节 / P4 读 TS） | 违反 D5/P3 要求 | 黄金生成器只输出数据；MANIFEST 审计；P4 仓库 CI 禁止 src 路径；lead 抽查 |
| R-11 | 真实数据 fixture 许可/体积 | 不能入库/仓库膨胀 | fixture 用合成 + 真实数据仅本地/nightly，PROVENANCE 声明；大 golden 分片 tar.zst |
| R-12 | Windows 路径/zip 条目差异 | FileSource 行为不同（P5 Windows 对照失败） | 11.4 明确 path.Base；Windows CI 跑 G-08 |
| R-13 | 时区数据缺失（Windows 无系统 tzdata） | 导航时间显示/游戏时钟换算错误 | 二进制 import _ "time/tzdata"（D-13，约 +450KB）；CI 三平台验证时区查询 |
| R-14 | golden 体积/生成耗时（G-04 ~1-2GB） | P3 仓库膨胀/生成慢 | 分片 tar.zst + 只读按需拉取；P4 日常用 G-03 抽样，P5 才跑全量差分 |

### 16.2 开放问题（需 lead/owner 决策）

| # | 问题 | 建议 | 影响 |
|---|---|---|---|
| OQ-1 | 包命名：内部 4 包 + `internal/geo` vs cli-lifecycle 6 的 `internal/libs` | 采纳本文（需更新 cli-lifecycle 6 与 ADR 附录） | P4 目录结构/import 路径 |
| OQ-2 | Go module 路径与最小 Go 版本 | `github.com/…/ats-co-driver`（P6 定组织名）；Go 1.24+（slices/maps/for-range int 可用） | 全仓库 import/CI |
| OQ-3 | mapdata 与 io 的边界（ADR-009 vs task 卡文字） | 按 `1.3/`2（readers 在 mapdata） | API 归属 |
| OQ-4 | `AngleBetweenPoints` 的 acos 越界 → NaN 是否保留 | 保留（P1 行为；调用点已保证合法向量或 NaN 不参与比较） | 若修复需 REQ-BUG + P5 批准 |
| OQ-5 | Go 无 `Pick<MappedData,K>` 类型能力 | MappedData 全字段 + `Loaded(key)`，消费者自担「只读已请求键」；文档 + code review | loader 调用方安全 |
| OQ-6 | zip basename 用 `path.Base` 保持 P1 POSIX 行为 | 采纳；Windows zip 内通常用 `/` | FileSource 对照 |
| OQ-7 | 黄金向量生成的归属与时机 | P2/P5 主仓库 `tools/gen-goldens`，P4 启动前产出 v1 | P3/P4 启动 |
| OQ-8 | 性能目标基线（`12.4` 为 provisional） | P4-M1 用 Node P1 同机实测后固化；CI 门禁阈值由 lead 批准 | P6 性能回归 |
| OQ-9 | 日志字节级对齐范围（P5 对照口径） | REQ-LIB-038 黄金 + 归一化规则（去颜色/时间戳）由 P5 计划登记 | P5 日志比对 |
| OQ-10 | 是否把 `throttle/debounce/delay` 纳入 Go base | 按 REQ-LIB-076：delay 必要、throttle 视 parser 进度需求、debounce 不实现 | M1 工作量 |

## 17. 附录 A：TS 文件 → Go 文件/API 映射

| TS 文件（libs） | Go 文件 | 主要 API（Go 命名） | REQ |
|---|---|---|---|
| base/array.ts | base/array.go | RotateRight、RotateFromIndex | LIB-023/024 |
| base/map.ts | base/map.go | PutIfAbsent、MapValues | LIB-025/026 |
| base/equals.ts | base/set.go | AreSetsEqual | LIB-027/028 |
| base/geom.ts | base/geom.go | Translate/Add/Subtract/Scale/NonUniformScale/Rotate/Distance/Magnitude/MidPoint/Dot/Center/Centroid/AngleBetweenPoints/AngleBetweenVectors/ToSplinePoints/GetExtent/Contains/Grow/NormalizeRadians/ToRadians/ToDegrees | LIB-009..022 |
| base/assert.ts | base/verify.go | Assert、AssertExists | LIB-029/030 |
| base/precon.ts | base/verify.go | CheckArgument/CheckState/CheckExists、Unreachable（删除，ADR-004） | LIB-031..035 |
| io/file-source.ts | io/file_source.go | FileSource、FromDir、FromZip | LIB-041..045 |
| io/write.ts | io/write.go | WriteArrayFile/WriteGraphFile/WriteRoundaboutsFile/WriteGeojsonFile | LIB-066..073 |
| io/logger.ts | io/log.go | Logger、levels | LIB-036..040 |
| io/graph-data.ts | mapdata/graph_data.go | ReadGraphData、ReadGraphDataFromZip | LIB-046..048 |
| io/roundabouts-data.ts | mapdata/roundabouts_data.go | ReadRoundaboutsData、…FromZip | LIB-049..051 |
| io/mapped-data.ts | mapdata/{schema,keys,codec,mapped_data,loader}.go | ReadMapData、ReadMapDataFromZip、MappedData、MapDataKeys、FocusOptions、MappedDataOverride | LIB-052..065 |
| io/index.ts | mapdata + io 导出聚合 | 见各文件 | LIB-074 |
| map/types.ts（schema） | mapdata/schema.go | Node/Road/Prefab/City/Country/…（25 键类型） | MAP 数据契约 |
| map/constants.ts | map/constants.go + constants_data.go | DLC/MapAreaColor/ItemType/MapOverlayType/SpawnPointType/FacilityIcon 转换 | MAP 2.2 |
| map/projections.ts | map/projections.go | FromAtsCoordsToWgs84/ToAtsCoords/FromEts2.../ToEts2...、LengthOfDegree | MAP-050 |
| map/point-rbush.ts | map/{rtree,point_rbush}.go | Index[T].FindAll/FindClosest | NAV/MAP 消费 |
| map/routing.ts | map/routing.go | FindRoute/FindRouteFromKey/CreateRouteKey/ParseRouteKey/AssertRouteKey、Mode/Direction/Context/Route | MAP-016/017 |
| map/prefabs.ts | map/prefabs*.go | ToMapPosition/ToRoadStringsAndPolygons/CalculateLaneInfo/CalculateNodeConnections | GEN/NAV |
| map/linestring.ts | map/linestring.go | GetLineString（roadLineString/prefabLineString/ferryLineString/company 分支） | MAP/NAV |
| map/get-common-item.ts | map/get_common_item.go | GetCommonItem | GEN/NAV |
| map/roads.ts | map/roads.go | GetRoadType、GetLaneSpeedClass | MAP |
| map/labels.ts | map/labels.go | ToDealerLabel、GetBranchSuffix | GEN |
| （依赖 turf 子集） | geo/*.go | LineOffsetDegrees/Simplify/LineIntersect/Bearing/HaversineDistance/BBox/NearestPointOnLine/PointToLineDistance/LineChunk/CleanCoords | 见 10 |

## 18. 附录 B：与 REQ 的测试映射（P3 固化）

| REQ 组 | 数量 | Go 测试文件（建议） | 黄金 |
|---|---|---|---|
| REQ-LIB-001..008 类型/序列化 | 8 | base/codec_test.go、mapdata/codec_test.go | G-09 |
| REQ-LIB-009..022 几何 | 14 | base/geom_test.go | G-02 |
| REQ-LIB-023..028 集合/数组 | 6 | base/array_test.go、set_test.go | G-02 附带 |
| REQ-LIB-029..035 断言/错误/退出码 | 7 | base/verify_test.go、cmd 集成 | — |
| REQ-LIB-036..040 日志 | 5 | io/log_test.go | TBD-LIB-038 |
| REQ-LIB-041..045 FileSource | 5 | io/file_source_test.go | G-08 |
| REQ-LIB-046..051 graph/roundabouts | 6 | mapdata/graph_data_test.go、roundabouts_data_test.go | G-08 |
| REQ-LIB-052..065 readMapData | 14 | mapdata/loader_test.go（含 focus/overrides/hidden/裁剪/公司一致性/错误） | G-08 |
| REQ-LIB-066..073 写文件 | 8 | io/write_test.go（逐字节） | G-08/G-09 |
| REQ-LIB-074..079 公共面/平台/性能 | 6 | 横切（import cycle 测试、bench） | — |
| REQ-MAP-003..018 产物 schema/序列化 | 16 | map/*_test.go（由 generator 测试联动） | G-03/G-04/G-08 |
| REQ-MAP-016/017 graph/Neighbor | 2 | mapdata/graph_data_test.go、map/routing_test.go | G-07 |
| REQ-MAP-046..050 尺度/投影/距离 | 5 | map/projections_test.go、geo 测试 | G-01 |

P3 落地时把 TBD-LIB-xxx/TBD-MAP-xxx 写入对应 `_test.go` 的注释并在 TRACEABILITY 表中回填；不得出现「无测试的 REQ」。

## 19. 参考

- REQ-LIB.md（79 条）、REQ-MAP.md（52 条；2 常量总表、4 REQ 索引、5 算法规格汇总）
- 05-interfaces：libs.ts（基础类型权威）、map.ts、map-data.ts（数据 schema 权威；ADR-009）
- ADR-004（P2 不携带 P1 死代码）、ADR-009（mapdata 权威/判断）、ADR-010（86 文件 scope）、ADR-012（防御分支口径）
- docs/refactor/06-go-design/cli-lifecycle.md（成品形态/包布局 6）、build-system.md（Go 构建/版本/CI）
- P2 报告：reports/p2-w3-libs.md、reports/p2-w3-generator.md、reports/p2-w3-tsc.md
- P1 测量：coverage-scope.json（libs 22 文件）、P1 libs 测试 294 例、真实 ATS 数据（1.2）
- 第三方许可：proj4（MIT）、rbush（MIT）、rbush-knn/tinyqueue（ISC）、@turf/*（MIT）、sweepline-intersections（MIT）、adm-zip（MIT）、consola（MIT）、d3-quadtree（ISC）、polygon-clipping（MIT）

---
*本文只是 P4 设计输入（不改代码）；P4 实现前需 lead 评审第 0 节决策与第 16.2 节开放问题，并由 P2/P5 owner 产出第 13.1 节的 golden v1。*

