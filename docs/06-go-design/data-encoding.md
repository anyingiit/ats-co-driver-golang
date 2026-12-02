# P4 前置设计 — Go 数据层 / 序列化 / 错误模型

| 项目 | 值 |
|---|---|
| 状态 | **P4 前置设计（P4-prep；不改代码、不产出 Go 实现）** |
| 编写 | 2026-12-03，app-platform agent（REQ-PLAT/LAUNCH + P2 接口 + P5 平台计划 owner；数据层横向设计） |
| 依据 | ADR-002（线上契约冻结）、ADR-006（bearing 字段）、ADR-008（libs 契约/ECMA toFixed）、ADR-009（map-data 权威）、REQ-PARSER（SCS/SII/BIN/OUT）、REQ-MAP/REQ-GEN（graph/roundabouts/GeoJSON 产物）、REQ-UIAPI/REQ-TEL/REQ-PLUG（HTTP/WS/插件 wire）、REQ-LAUNCH、05-interfaces（libs/protocol/map-data/parser/launcher）、06-go-design/cli-lifecycle.md（退出码/日志）、06-go-design/build-system.md（产物）、evidence/README.md |
| 交付物 | 本文件；P3/P4 Go 实现与 P5 对照的编码契约；黄金向量清单（P3 固化为测试） |
| 读者 | lead、P3/P4 Go 实现 owner（parser/generator/server/launcher/web 各域）、P5 回归执行者 |
| 范围 | TS→Go 数据模型映射；JSON 序列化契约与黄金向量；错误模型；二进制/文件格式（hashfs v2/SII/DDS/PMG/PPD/WAV）；并发/时间/随机/确定性；P3 黄金 fixtures 清单。 |
| 范围外 | Go CLI/生命周期（cli-lifecycle.md）、构建打包（build-system.md）、HTTP/WS 语义与路由（REQ-UIAPI/server 接口）、UI/渲染（web.ts）、插件 C++ 实现（REQ-PLUG 域） |
| 写作用域 | 仅本文件 |

## 0. 摘要与关键决策

Go 重写的最大风险不在算法，而在 **「线上/磁盘可观察字节」**：同一条 JSON 的字段缺失/为 null、bigint 的十六进制、浮点格式化、Map 迭代顺序、二进制小端布局，任何一处偏差都会让 P5 对照失败。本设计把「数据层」收敛为可机械翻译、可黄金测试的规则集。

| # | 决策 | 结论 | 影响/理由 |
|---|---|---|---|
| D1 | 字节契约分级 | **E 类（byte-exact）**：GeoJSON 手写流式格式、launcher.json、stamp.json/progress.json、plugin-paths.txt（LF/CRLF）、controls.sii 修补结果、日志行模板、DDS/WAV 二进制；**S 类（结构相等）**：parser 25/10 个 JSON、graph/roundabouts JSON、settings/favourites/job-windows、HTTP/WS JSON 体（大）/小固定体按 E 类断言 | master plan §7 允许「规范化后 diff」；E 类来自明确格式契约，S 类避免浮点/键序噪声主导回归 |
| D2 | bigint/UID 编解码 | 显式 Uid uint64 + 自定义 MarshalJSON/UnmarshalJSON（小写 hex、无 0x、0→"0"）；禁止复制 TS 的全局 BigInt.prototype 补丁 | libs.ts §0.3 权威；Go 不能全局改 JSON；错误输入必须报错而非静默 |
| D3 | Map/Set 序列化 | 实现 **OrderedMap[K,V] / OrderedSet[T]**（slice+index），保留 TS Map/Set 插入序；输出侧禁止直接 range Go map | graph/serviceAreas/layouts 等动态键对象；TS 序列化顺序=插入序，否则 P5 diff 与可复现性失守 |
| D4 | JSON 编码器 | 统一 internal/codec/jsonx：2 空格缩进（JSON.stringify(...,null,2) 场景）、紧凑（launcher.json/stamp/progress/HTTP/WS）、**无尾随换行**、SetEscapeHTML(false)、LF only | Go encoding/json 默认转义 <>&、缩进格式可配但尾随换行需自控；细节见 §2 |
| D5 | 数值模型 | **默认 float64**（JS number）；整数语义字段（count/index/port/ms/uid）用 int/int64/uint64；输出前统一 jsnum 格式化（ECMA toFixed / Math.round / 1 位小数百分比） | JS 并无 int 类型；二进制读取的 uint 需转回 JS 可表示的 number（≤2^53 时精确）；UID 走 uint64 codec |
| D6 | 错误模型 | 领域错误类型 + 哨兵 error + %w 包装 + errors.Is/As；**只允许 main 层 os.Exit**；退出码 0/1/2 映射 cli-lifecycle §2.6；用户可见消息逐字保留 | TS 的 throw/string-throw/process.exit 混用必须归一；REQ/REQ-CLEANUP-P1-001 |
| D7 | 二进制读取 | 显式 binary.Read 或 io.ReadAt + 小端；**禁止 unsafe cast/依赖 Go struct 对齐**；cityhash/gdeflate 供应商用纯 Go 移植（cgo 兜底），zlib 用 std，zstd 用 klauspost/compress/zstd，DDS/BC3 纯 Go 解码 | 跨平台无 cgo 构建；P3 需要与 native addon 逐字节等价（黄金向量见 §4）；见 D-BIN-1/2 |
| D8 | 时间/时钟 | Clock 接口（Now/Since/After/Sleep）+ 生产/测试实现；时间戳统一 **epoch 毫秒 int64**；时长字段带 Milliseconds；日志时间按组件契约（launcher UTC/plugin C 本地） | 18 处 setTimeout/setInterval 与 Date.now 依赖需可测；P5 需要确定性 |
| D9 | 并发映射 | 单写者 ingest（插件帧）+ 10Hz ticker snapshot；WS 每客户端有界发送队列+丢弃策略；route 请求 **单 worker 串行化**（ADR-007）；TTS 命令队列串行；文件写入 tmp+rename 原子；context 贯穿 | Node 事件循环的隐式串行点必须在 Go 显式化，否则竞态/顺序差异 |
| D10 | 确定性 | 输出禁用 map 迭代；数组按契约顺序/稳定排序；浮点只用 float64（不复现 float32 累积）；fixture 固定 seed | P5 逐用例 diff、P3 golden 必须可重复 |
| D11 | 包布局 | internal/codec/{jsonx,jsnum,uid}、internal/mapdata、internal/wire、internal/launcherdata、internal/binary/{hashfs,sii,dds,pmg,ppd,wav}、internal/errs、internal/clock、internal/fsutil | 与 build-system.md 目录方案对齐；依赖方向 codec ← 各域，禁止反向 |
| D12 | 未知字段策略 | 解码默认忽略未知字段（JS 宽松）；**settings PUT 的 mergeDeep 需要保留未知键** → 用 map[string]json.RawMessage 混合结构（见 §3.8 Q-DATA-2） | 原实现 mergeDeep 会保留 body 中任意键；typed struct 会丢，需登记决策 |

## 1. TS → Go 数据模型映射

### 1.1 基础映射表

| TS 形态 | Go 形态 | 规则/示例（wire 名） |
|---|---|---|
| interface Foo（数据） | type Foo struct { X float64 json:"x" } | 数据 interface → struct；读行为 interface → Go interface |
| type Foo = { ... }（type literal） | struct / 匿名 struct | 同上 |
| readonly | 无影响 | Go 值语义 + 导出/非导出控制 |
| number（一般） | float64 | JS number 即 float64；JSON 输出走 jsonx.Number 规则 |
| number（整数契约：count/index/port/ms/level/gameMinutes） | int / int64 / uint32 / uint64 | 以 REQ 字段语义为准；转 JSON 时若 int 在 2^53 内无损 |
| bigint（NodeUid/ItemUid） | uint64 + 自定义 JSON | 见 §2.3；排序/比较用无符号 |
| boolean | bool | — |
| string | string | UTF-8；JSON 转义见 §2.6 |
| 字面量联合（'a' 或 'b'） | type X string; const XA X = "a" | 校验用 ParseX；输出 string |
| T 或 null | *T（必须输出 null） | 例：lngLat: [number,number] 或 null、state.error: string 或 null |
| T 或 undefined / ?: T | Optional[T]（自定义 Marshal 省略）或指针+omitempty（仅当不会出现 null） | 例：reportUrl?: string 或 null = 三态（缺失/null/值）→ OptionalNullable[string] |
| readonly T[] | []T | nil slice 必须初始化为 []T{} 才能输出 [] |
| Record<string, T> | map[string]T（无序，仅内部）或 OrderedMap[string,T]（需输出/保序） | 输出 JSON 的动态键对象一律 OrderedMap |
| Map<K,V> | OrderedMap[K,V] | graph/serviceAreas/roundabout paths/layouts |
| Set<T> | OrderedSet[T] | facilities/props/desc 索引；输出转数组 |
| Uint8Array / Bytes | []byte | JSON 不出现：仅二进制/进程 IO |
| JsonValue / JsonObject | any（解码）或 json.RawMessage（透传） | 插件 ch 值、未知设置；透传场景保原始字节 |
| Partial<T>/DeepPartial<T> | 指针字段的 Patch struct（+未知键 Raw map） | settings PUT；见 §3.8 |
| Promise<T> / async | func(ctx context.Context, ...) (T, error) 或 channel/回调（事件） | 接口 @async 对齐 |
| (a: A) => R 回调 | func(A) R / func(context.Context, A) R | 取消订阅 Unsubscribe = func() |
| 泛型 Box<T> | Go 泛型 / 具体化 | 仅内部工具；wire 类型不用泛型 |
| 模板字面量类型（ctl: 前缀 widget id） | string + 构造/校验函数 | widget id 为 string |
| declare const X: T | var X = T{...} / const | 常量表（DEFAULT_SETTINGS/PLUGIN_ENDPOINTS/SETUP_PATHS…） |
| interface A extends B | struct 嵌入或字段展开 | 输出字段顺序以 wire 契约/TS 声明顺序为准 |

### 1.2 三态语义（absent / null / value）

TS 的 undefined 与 null 在 JSON 中不同：undefined 字段被 JSON.stringify 省略，null 输出 null。Go 设计：

~~~go
// internal/codec/optional.go
type Optional[T any] struct { v T; ok bool }
func Some[T any](v T) Optional[T]
func None[T any]() Optional[T]
// ok=false 时由父 struct 的 custom Marshal 省略字段（encoding/json 无三态 tag）
type OptionalNullable[T any] struct { present bool; value *T }
// present=false -> 缺失；present=true,value=nil -> null；否则输出值
~~~

- 含 ?: T 或 null 的字段（如 LauncherStatusJson.reportUrl）必须能表达「缺失 → null → string」三态；用 OptionalNullable + 父结构自定义 Marshal。
- 数组内 undefined（SER-03）→ 输出 null；Go 无法在 []T 中放 nil 元素，固定契约字段应避免；若存在（如 parser numberTuple (number|null)[]）用 []*T 并显式输出 null。
- null 必须**保留字段**：lngLat: null、suggestion: null、route: null、done 等；禁止 omitempty。
- undefined 字段：state.posBearing 无位置时不输出（不是 null）；truck?、attr?、progress? 缺省省略。

### 1.3 联合 / 判别联合

| TS 联合 | Go 设计 |
|---|---|
| WsServerMessage = WsHelloMessage 或 WsStateMessage 或 … | type WsServerMessage struct { Type string; Hello *…; State *… } + UnmarshalJSON 按 type 分派；序列化按 Type 选字段（或 sealed interface + 各具体 struct + 自定义 marshal） |
| 判别联合（kind/type 字段） | 同上；Go 输出必须保证判别字段在最前（TS 对象字面量顺序）→ struct 字段顺序固定 |
| PluginInstallStatus / VoiceSelection 等枚举携带数据 | struct + Kind 枚举；闭集合用 const 组 |
| ChannelValue = number 或 boolean 或 string 或 null | any（解码后类型断言）；序列化保留原类型；NaN/Inf 不可能出现（JSON 无） |
| JsonValue 透传 | json.RawMessage（保原始字节/键序）或 any（有序遍历需 OrderedMap） |
| SettingsPatch 深可选 | Patch struct（每字段指针）+ 未知键 map[string]json.RawMessage；mergeDeep 按 §3.8 实现 |

### 1.4 容器：OrderedMap / OrderedSet

~~~go
// internal/codec/ordered.go
type OrderedMap[K comparable, V any] struct {
    keys []K; vals map[K]V
}
func (m *OrderedMap[K,V]) Set(k K, v V)   // 新键追加；旧键原位
func (m *OrderedMap[K,V]) Get(k K) (V, bool)
func (m *OrderedMap[K,V]) Range(func(K, V) bool) // 插入序
func (m *OrderedMap[K,V]) MarshalJSON() ([]byte, error) // 逐键编码，bigint 键→hex
type OrderedSet[T comparable] struct { items []T; set map[T]struct{} }
// MarshalJSON -> [...insertion order]
~~~

- 来源：GraphData.graph/serviceAreas、RoundaboutDesc.paths、StoredLayouts/ZoneLayouts、PluginChannelsJson（若需重编码）、events（数组）。
- 读取 JSON 时：GraphData/roundabouts 的 reviver 需把 object 键按**文件出现顺序**装入 OrderedMap（encoding/json 的 map 丢序；用 json.Decoder.Token 流式解析保序，或第一次解码到 json.RawMessage 再按 token 解析）。
- 输出数组顺序：参照 REQ 各 OUT/GRAPH 条目；没有语义的顺序（如 serviceAreas）可按插入序（=读取/构造顺序），**不得**用 Go map range。

### 1.5 数据域 Go 类型草案（包与代表性字段表）

**A. internal/mapdata（parser 产物 + graph/roundabouts + GeoJSON 属性）**

- 25 个 map JSON 键 → 文件 map-<key>.json（OUT-001）；defs 模式 10 文件（OUT-002）；文件名规则固定。
- 顶层类型：MapData struct { Nodes []Node; Roads []Road; ... }（键名 = 输出键，便于遍历写盘）。
- 代表性字段（完整字段表见 map-data.ts / INTERFACE-MAP-MAPDATA）：
- 25 个 map JSON 键（mode=all）：nodes、elevation、roads、ferries、prefabs、companies、models、mapAreas、pois、dividers、trajectories、triggers、signs、cutscenes、cities、countries、companyDefs、roadLooks、prefabDescriptions、modelDescriptions、signDescriptions、achievements、routes、mileageTargets、cargoes。
- 10 个 defs 键（mode=defs）：countries、companyDefs、roadLooks、prefabDescriptions、modelDescriptions、signDescriptions、achievements、routes、mileageTargets、cargoes。
- 文件名 = map-<key>.json（OUT-001/002 冻结；写盘键顺序按 MapData 字段顺序）。

| TS 类型/文件 | Go 类型 | JSON tag 规则 |
|---|---|---|
| Node（map-nodes.json） | type Node struct { UID Uid json:"uid"; X float64 json:"x"; Y float64 json:"y"; Z float64 json:"z"; Rotation float64 json:"rotation"; RotationQuat [4]float64 json:"rotationQuat" } | uid=hex codec；其余 float64 原样 |
| GraphData（usa-graph.json） | type GraphData struct { Graph OrderedMap[uint64, Neighbors] json:"graph"; ServiceAreas OrderedMap[uint64, ServiceArea] json:"serviceAreas" } | 动态键=UID hex；Neighbor.nodeUid hex；distance 输出 toFixed(2)（§2.2） |
| Neighbors/Neighbor | type Neighbors struct { Forward []Neighbor json:"forward"; Backward []Neighbor json:"backward" }；Neighbor 的可选 isOneLaneRoad?: true → 指针或 omitempty+只写 true 的构造器 | 可选布尔用 *bool 或专用构造器 |
| RoundaboutData（usa-roundabouts.json） | type RoundaboutData struct { PrefabTokens OrderedSet[string] json:"prefabTokens"; Descs []RoundaboutDesc json:"descs" }；paths=入口→出口 OrderedMap | Set→数组；Map→entries（[key, [[key,val]]] 形式，见 §2.8） |
| GeoJSON Feature 属性 | 各 *FeatureProps struct（type→Type 字符串、坐标 float64、uid hex） | 属性对象键序=TS 字面量顺序；坐标不裁剪 |
| Obj 单位/坐标 | 数值按字段表单位；Go 内部不做单位换算（消费方负责） | — |

**B. internal/wire（HTTP/WS/插件/设置）**

| wire 对象 | Go 类型要点 |
|---|---|
| AppSettings / SettingsPatch | struct + 子 struct（FuelSettings…CameraSettings）；Telltales []string 或 null → *[]string（输出 null 或数组）；Layouts StoredLayouts → OrderedMap；Buttons []string 恒输出数组 |
| DEFAULT_SETTINGS | func DefaultSettings() AppSettings（逐字段等于 REQ-UIAPI §2.2 默认值；黄金向量 §2.8） |
| DashboardState / NavState / PositionMessage / RouteViewModel / Suggestion | struct；Nullable 字段用指针；posBearing?: Degrees 省略语义；b/h/v 数值 |
| WsHelloMessage / WsStateMessage / WsPosMessage 等 | struct + Type 判别字段；输出字段顺序固定 |
| PluginStateJson / PluginSnapshotJson / PressCommand | ch/cfg/events：ch=OrderedMap[string]JsonRaw；cfg 同上；events 数组≤20；snap 日志行由 C 插件生成（Go 只解析） |
| HttpRequestSpec / HTTP 头 | string/bool/数组；header 名小写规则见 REQ-UIAPI |
| Favourite / FavouritesFile | type Favourite struct { ID string; Name string; LngLat [2]float64; CreatedAt int64 }；type FavouritesFile struct { List []Favourite }；紧凑 JSON、结构 S 类比较；id=String(Date.now()) |
| JobWindowsFile | type JobWindowsFile struct { Map OrderedMap[string,float64] }（game-minutes，整数）；键 = companyId@cityId@deliveryTime；紧凑 JSON |

**C. internal/launcherdata**

| 文件/对象 | Go 类型/编码 |
|---|---|
| launcher.json | type LauncherFile struct { GameDir string json:"gameDir" }；紧凑 JSON、无换行（E 类） |
| stamp.json | type MapStamp struct { Fingerprint string json:"fingerprint"; Builder string json:"builder" }；紧凑 |
| progress.json | type MapProgress struct { Fingerprint string json:"fingerprint"; Phases []string json:"phases" }；紧凑 |
| LauncherStatusJson | struct + Steps []StepStatus；error string 或 null → *string；reportUrl?: string 或 null → 三态；progress?: Fraction 省略 |
| plugin-paths.txt | 纯文本，POSIX LF / Windows CRLF 每行路径，末尾换行（E 类） |
| controls.sii 修补 | 文本正则替换（§4.6 文本契约），备份 *.codriver-backup |
| launcher.log / server.log / map-<label>.log | 行格式契约（§3.8），UTF-8 + LF；launcher.log 覆盖模式 |

### 1.6 JSON tag 规则（统一）

1. **wire 名逐字**：json:"rpm.limit"、json:"game"、json:"mapAreas"；禁止 Go 风格名。
2. **null 字段禁止 omitempty**；**optional/undefined 字段**用 omitempty 或自定义 Optional（注意 omitempty 对 ""/false/0 的误省略 → 可选布尔/数字用指针）。
3. **空数组必须输出 []**：初始化 []T{}；禁止 nil slice 直接编码（会输出 null）。
4. **动态键对象**（graph/serviceAreas/layouts/ch/cfg）：OrderedMap 自定义 Marshal；键编码规则（UID→hex；layout key→原字符串）。
5. **字段顺序**：struct 字段顺序 = TS 对象字面量/接口声明顺序（E/S 类 golden 依赖；S 类不强制但保持可读与可复现）。
6. **嵌入/复用**：WsStateMessage 用内嵌 DashboardState + Type string（内嵌字段提升；P5 只看语义）。
7. **未知字段**：解码忽略；需要保留时用 json.RawMessage（settings merge、plugin ch 透传）。
8. **大小写**：JSON 区分大小写；禁止大小写不敏感比较（Windows 文件路径比较除外，见平台 REQ）。

## 2. JSON 序列化契约

### 2.1 通用规则

| 项 | 规则 |
|---|---|
| 编码 | UTF-8，无 BOM；不接受 BOM 输入（TS JSON.parse 对 BOM 报错，Go 解码器默认也报错） |
| 缩进 | 需要 `JSON.stringify(v, null, 2)` 等价时：2 空格、`": "` 分隔、数组元素每行；Go 用 `json.MarshalIndent(v, "", "  ")` 后修正尾随换行 |
| 紧凑 | `JSON.stringify(v)` 等价：无空格（`{"a":1}`）；HTTP/WS、launcher.json、stamp、progress、settings/favourites/job-windows |
| 尾随换行 | **一律不写**（所有 JSON 文件/HTTP body）；写文件使用 `[]byte` 原样落盘 |
| 行分隔 | LF 仅用于日志/文本/GeoJSON 流式文件；Windows 通用 JSON 仍 LF |
| HTML 转义 | **关闭**（`SetEscapeHTML(false)`）；否则路径中的 `&`/`<` 会被转义导致字节差异 |
| 键顺序 | struct 字段顺序固定；动态键按 `OrderedMap` 插入序；数组按契约顺序；**禁止** Go map 迭代输出 |
| 空容器 | 数组 `[]`、对象 `{}` 必须显式输出（nil slice/map 会输出 `null`，禁止） |
| 未知/额外字段 | 解码忽略（见 §3.8 Q-DATA-2）；重编码时按 typed struct 丢弃，除 settings merge/plugin 透传 |

### 2.2 数字格式化（`internal/codec/jsnum`）

JS `number` 都是 IEEE-754 double；Go 默认 `float64`。规则：

1. **普通数值**：Go `encoding/json` 的 float64 最短往返表示与 JS `Number::toString` 基本一致，但存在两类差异，需按场景处理：
   - 指数格式：JS `1e-7` vs Go `1e-07`（Go 指数补零）；JS `1e+21` vs Go `1e+21`（阈值相同：|x|≥1e21 或 <1e-6 用指数）。
   - `-0`：JS `JSON.stringify(-0)` → `0`；Go → `-0`。
   - 解决：`jsnum.AppendNumber(buf, f)` 统一实现：`strconv.FormatFloat(f,'g',-1,64)` → 规范化指数（去前导零，`e+`/`e-` 形式）→ `-0` 输出 `0`；对 E 类字节契约使用该函数；S 类结构比较按 IEEE 值比较（含 `-0==0`）。
2. **整数语义输出**：count/index/port/uid 等以 `int64/uint64` 输出为无小数 JSON 整数；不得超过 `2^53`（UID 走 §2.3 hex codec）。
3. **ECMA toFixed**：`toFixed(n)` 是十进制舍入且基于二进制真值（如 `1.005.toFixed(2)==="1.00"`），**不得**用 `strconv.FormatFloat(f,'f',n,64)` 直接替代（Go 的舍入模式与 ECMA 不同）。实现 `jsnum.ToFixed(f, n) string`（按 ECMA-262 规格：取精确十进制扩展 → 舍入到 n 位，ties 按规格的「就近、远离零」语义）并固化下表向量。
4. **Math.round**：JS `Math.round(x)` = 向下取 `floor(x+0.5)`（对 `-0.5` 得 `-0`）；Go `math.Round` 是远离零 → 必须 `jsnum.Round(f)`：`math.Floor(f+0.5)`（注意 `-0` 与极大值边界）。
5. **百分比 1 位小数**：REQ-TEL 语义 `Math.round(v*1000)/10`（damage/cargoDamage）→ `jsnum.Round(f*1000)/10`，输出 double（如 12.3）。
6. **toFixed(2) 业务点**：graph `distance`（writeGraphFile replacer）、`posBearing`/`b`（2 位小数）、`Built in x.x min`（toFixed(1)）；`lng.toFixed(5)`（地图端点 key）、`toFixed(10)`（坐标转换端点 key）——这些在生成期使用，按向量表实现。
7. **NaN/Inf**：JSON 无表示。`JSON.stringify(NaN/Infinity)` → `null`；Go 设计：
   - 已知语义（binaryFloat `0x7f7fffff`→null）显式转换为 `null`；
   - 其它路径出现 NaN/Inf → 视为实现错误，返回 error（P3 测试断言），**不得**静默输出 null。

**黄金向量（P3 直接固化为 `jsnum_golden_test.go`）**

| 输入 | `toFixed(2)` 字符串 | 再 `Number()` 的 JSON 值（graph distance） |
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

| 输入 | 期望输出（ECMA 数字字符串） | 说明 |
|---|---|---|
| 0.1 + 0.2 | "0.30000000000000004" | double 精度保留 |
| 1.0 | "1" | 整数值不带 .0 |
| -0 | "0" | JS JSON 语义 |
| 1e21 | "1e+21" | 指数阈值 |
| 1e-7 | "1e-7" | 指数去前导零 |
| 1e-6 | "0.000001" | 阈值边界（十进制） |
| 9007199254740993 | "9007199254740992"（Go 应按 float64 值输出） | >2^53 精度丢失；整数契约字段应避免 |
| Math.round(-0.5) | -0(0) | JS 特殊；`jsRound` 必须匹配 |
| Math.round(2.5) | 3 | 与 Go math.Round 一致 |
| Math.round(-2.5) | -2 | JS 与 Go 不一致点 |
| (0.1).toFixed(2) | "0.10" | 保留尾零（字符串用途） |
| (1e-7).toFixed(2) | "0.00" | — |
| (1.45).toFixed(1) | "1.4"（二进制真值 1.449999…） | ECMA 舍入点 |

#### 2.2.1 C printf 语义（plugin 通道/日志；REQ-PLUG §2.4）

P3 的 Go 插件重写必须与 C++ 插件输出**逐字符**一致：channel 值先按 C printf 格式化为字符串再写入 /state JSON 与 snap 日志。规则（REQ-PLUG §2.4）：

| channel 类型 | C 格式 | 示例/向量 |
|---|---|---|
| int (0..4) | %d | 42 |
| float (5) | %.4g（4 位有效数字） | 22.5→"22.5"；1450.5→"1450"；29.06→"29.06"；0.05→"0.05"；1234.5→实测 "1234"（P2/P3 用 20+ C 样本固化） |
| fvector (7) | 每项 %.4g | [1.5,2.5,3.25]→"[1.5,2.5,3.25]" |
| dvector (8) | 每项 %.3f | [1,2,3]→"[1.000,2.000,3.000]" |
| fplacement (10) | pos %.3f、rot %.5f | {"pos":[1.000,2.000,3.000],"rot":[0.50000,0.25000,0.12500]} |

- 实现建议：internal/codec/cnum 用 fmt.Sprintf("%.4g")/("%.3f")/("%.5f") + 20+ 黄金样本；**不得**假定 Go 与 C 在所有边界一致（逐项验证：指数形式 e+06 补零、-0、ties-to-even、NaN/Inf 文本、float→double 提升后的十进制舍入）。
- 解析侧（Go server 读插件 /state）：ch 值已是字符串，**不得**重新格式化/转数字（保持原字符串透传），否则精度/格式二次损失。
- snap 日志行由 C JSON writer 输出（浮点已格式化），Go 只解析；P3 插件日志 golden 见 §6 GF-PLUGIN-FORMAT。

### 2.3 UID / bigint 编解码（`internal/codec/uid`）

| 规则 | 值/行为 |
|---|---|
| 内存类型 | `uint64`（NodeUid/ItemUid） |
| JSON 输出 | 小写十六进制、无 0x、无前导零；`0→"0"`、`255→"ff"`、`2^64-1→"ffffffffffffffff"` |
| JSON 解析 | 仅接受 `^[0-9a-f]+$`（大写/0x/空串/负数/超 64 位→错误）；前导零允许（`"00ff"→255`） |
| 字段范围 | 所有 `uid/…Uid` 字段、graph/serviceAreas 的键、roundabouts cycleNodeUids/paths 键、parser 输出中的 uid 类字段 |
| 实现 | `type Uid uint64` + `MarshalJSON/UnmarshalJSON`；辅助 `ParseUidHex/FormatUidHex`；错误码 `ErrInvalidUid`（消息含原值，便于 P5 diff） |
| 禁止 | 全局篡改 JSON（TS 的 BigInt.prototype.toJSON 副作用）→ Go 显式 codec；禁止用 float64 承载 UID |

### 2.4 undefined / null / 空值

| TS 情形 | JSON | Go 表达 |
|---|---|---|
| 字段 `undefined`（可选缺省） | 字段不存在 | `omitempty`（pointer/bool/int 陷阱）或 `Optional[T]` custom marshal |
| 字段 `null` | `"x": null` | 指针/`*T`（**不加 omitempty**）或 `OptionalNullable[T]` |
| 数组元素 `undefined` | `null` | `[]*T` 中的 nil |
| 空数组 | `[]` | 初始化为 `[]T{}` |
| 空对象 | `{}` | 空 struct 或 `OrderedMap{}` |
| 缺省字符串 vs 空串 | 区分 | `Optional[string]` vs `string` |
| 缺省布尔 vs false | 区分 | `*bool` vs `bool` |

示例三态：`LauncherStatusJson.reportUrl` 初始省略、失败时为 URL 字符串、重试后为 `null`；`state.posBearing` 无位置时省略（不是 null）；`lngLat` 无位置时 `null`。

### 2.5 字符串转义

- 关闭 HTML 转义（`SetEscapeHTML(false)`）；否则 `&`/`<`/`>` 字节差异。
- JS `JSON.stringify` 对 `U+2028/U+2029` 输出原始字符；Go `encoding/json` 始终转义为 `\u2028/\u2029`。E 类（如含路径的 launcher.json）应后处理还原；S 类按语义比较可接受。
- 孤立代理项：JS 输出 `\udXXX` 转义，Go 将非法 UTF-8 替换为 `U+FFFD`；路径/标题应为合法 UTF-8，P5 对异常输入另立用例（记录为差异候选）。
- 控制字符：JS 用 `\u0000` 形式；Go 同样转义；一致。
- 文件名/路径大小写与分隔符按平台（Windows `\\`）——JSON 中路径字符串保持原样（不 normalize）。

### 2.6 格式清单与字节契约等级

| 产物 | 格式 | 缩进/换行 | 等级 |
|---|---|---|---|
| parser 25 个 map-*.json / 10 个 defs 文件 | JSON.stringify(...,null,2) | 2 空格，无尾随换行 | S（值+结构；数字按 §2.2 序列化） |
| graph（{map}-graph.json） | JSON.stringify(...,null,2)+replacer | 2 空格，无尾随换行；distance 已 toFixed(2) | S（distance 值精确；顺序插入序） |
| roundabouts（{map}-roundabouts.json） | JSON.stringify(...,null,2) | 2 空格，无尾随换行 | S |
| GeoJSON（{ats,ets2}.geojson） | 手写流式（writeGeojsonFile） | 逐行 LF、每行 feature、末尾 "}"+LF | **E**（严格按 libs.ts 契约字节） |
| sprites.json / sprites@2x.json | JSON 2 空格 | 无尾随换行 | S（键/值；数字格式由 golden 校准） |
| sprites*.png | PNG | — | S（解码后像素相等；编码字节可不同） |
| settings.json / favourites.json / job-windows.json | 紧凑 JSON | 无空格、无换行 | S（语义；P5 结构比较） |
| launcher.json / map/stamp.json / map/progress.json | 紧凑 JSON | 无空格、无换行 | **E** |
| plugin-paths.txt | UTF-8 文本 | POSIX LF / Windows CRLF、末尾换行 | **E** |
| controls.sii 修补后 | UTF-8 文本 | 保留原行尾；正则替换 | E（与 TS 黄金副本逐字节） |
| launcher.log | `HH:MM:SS <args 空格连接>` UTC | LF | E（时间戳归一化） |
| server.log / map-<label>.log | 子进程 stdout/stderr 原样 tee | LF/原样 | S（按字节转发，P5 逐字节；内容来自子进程） |
| plugin.log | C 插件格式（本地时间 3 位毫秒） | LF | E（Go 不写，仅读取/测试 fixture） |
| HTTP/WS JSON body | JSON.stringify(v) 紧凑 | 无空格无换行 | 小固定体 E；大对象 S（semantic） |
| DDS/WAV | 二进制 | — | E |

### 2.7 黄金向量样例（P3 固化为 fixtures）

**UID：** `0→"0"、255→"ff"、65535→"ffff"、2^64-1→"ffffffffffffffff"；"00ff"→255；"0x1a"/"FF"/""→错误`。

**DEFAULT_SETTINGS（紧凑 JSON；P4 `DefaultSettings()` 必须逐字节等值于下表序列化结果，S 类可按字段比较）**

~~~json
{"units":"imperial","theme":"auto","routeMode":"fastest","autoRouteJob":true,"suggestions":"ask","fuel":{"enabled":true,"thresholdPct":25,"prefer":"nearest"},"rest":{"enabled":true,"thresholdMin":60,"prefer":"any","planOnRoute":true,"useSpareTime":true,"durationMin":600},"speeding":{"enabled":true,"toleranceMph":5},"damage":{"enabled":true,"thresholdPct":10},"actionPrompt":{"enabled":true},"keepAwake":true,"delivery":{"windowHours":5},"voice":{"output":"pc","guidance":true,"stops":true,"suggestions":true,"rate":1,"volume":90,"pcVoice":"","earlyM":2000},"mapDlc":"owned","eta":{"fuelStopMin":15,"serviceStopMin":25,"pointStopMin":0,"lightWaitSec":15,"stopSignWaitSec":4},"junction":{"autoZoom":true,"leadSec":15,"lanes":true,"vibrate":true},"camera":{"enabled":true,"autoOnReverse":true},"layouts":{},"telltales":null,"telltalesHideOff":false,"buttons":["engine","light","hblight","flasher4way","lblinker","rblinker","wipers","parkingbrake","cruiectrl","horn","parking_cams","beacon"]}
~~~

**launcher 文件（紧凑，E 类）**

~~~json
{"gameDir":"/Users/me/Library/Application Support/Steam/steamapps/common/American Truck Simulator"}
{"fingerprint":"27ca33457c2ac10c","builder":"1.0.4"}
{"fingerprint":"27ca33457c2ac10c","phases":["parse","graph","map","icons"]}
~~~

**plugin-paths.txt**：POSIX `/a/b/ats_codriver.dylib\n/c/d/ats_codriver.dylib\n`；Windows 同内容 CRLF。

**graph JSON 片段（S 类；distance 已舍入）**

~~~json
{"graph":{"1a2b3c":{"forward":[{"nodeUid":"4d5e6f","distance":123.45,"duration":12.3,"direction":0,"dlcGuard":0}],"backward":[]}},"serviceAreas":{"1a2b3c":{"facilities":["fuel"],"itemUid":"4d5e6f","itemType":4,"description":"Truck Stop"}}}
~~~

**roundabouts JSON 片段**

~~~json
{"prefabTokens":["prefabToken"],"descs":[{"cycleNodeUids":["1a","2b"],"paths":[["aa",[["bb",{"exitIndex":0,"rotateStartIndex":1,"numInnerNodes":2,"angle":0.785}]]]]}]}
~~~

**GeoJSON 字节结构（E 类；以 libs.ts writeGeojsonFile 契约为准）**

~~~
{
  "type": "FeatureCollection",
  "features": [
    {"type":"Feature","properties":{...},"geometry":{...},"id":"505c599e3f300001"},
    ...
  ]
}
~~~
（上述为结构示意；精确缩进/逗号/换行以 §2.6 与 P3 黄金文件为准，须与 Node 写出的真实 usamap 文件逐字节 diff。）

**WS/HTTP 样例**

~~~json
{"type":"pos","p":[-96.12345,37.23456],"b":271.23,"h":0.881,"v":22.3}
{"type":"state","connected":true,"paused":false,...}
{"error":"No active job"}
{"ok":false,"error":"invalid-json"}
~~~

**日志行样例**

~~~
12:02:40 [game] ok /Users/me/Library/Application Support/Steam/steamapps/common/American Truck Simulator
02:02:21.520 snap {"game":"ats 1.8","paused":true,"ch":{}}
~~~

## 3. 错误模型

### 3.1 原则

1. 库/领域层**不** `os.Exit`、不 panic 作为控制流；错误向上返回（`(T, error)`）。
2. 只允许进程入口（`main`/CLI/launcher/server）把 error → 退出码 / HTTP 状态 / 日志。
3. 用户可见消息逐字保留（P1/P5 断言；REQ 已固化）；内部错误可包装（`%w`）但不能改变外部消息。
4. 错误分类是可观察契约：fatal（退出/500）vs warn（降级继续）vs skip（忽略继续）。
5. 禁止字符串匹配判错（`errors.Is/As` + 哨兵/类型）；Node `err.code`（ENOENT/EBUSY/EPERM/ENOSPC…）→ `errors.Is(err, fs.ErrNotExist)` / `syscall.Errno` 映射。
6. panic 仅用于真正的程序不变量违反（如 wire 不该出现的 nil）；在 goroutine/HTTP 边界 recover 并转 error/500，不得静默。

### 3.2 Go 错误类型设计

~~~go
// internal/errs
type Kind string
const (
    KindAssertion Kind = "assertion-failed"
    KindPrecondition Kind = "precondition-failed"
    KindInvalidJSON Kind = "invalid-json"
    KindMissingFile Kind = "missing-file"
    KindIO Kind = "io-error"
    KindInvalidArchive Kind = "invalid-archive"
    KindUnsupported Kind = "unsupported"
    KindInvalidUid Kind = "invalid-uid"
    KindNotFound Kind = "not-found"
    KindConflict Kind = "conflict"
    KindInternal Kind = "internal"
)
type Error struct {
    Kind Kind
    Msg  string          // 用户可见消息（golden）
    Op   string          // 可选操作名（仅日志）
    Err  error           // %w 原因
}
func (e *Error) Error() string { return e.Msg }
func (e *Error) Unwrap() error { return e.Err }
func (e *Error) Is(target error) bool // 按 Kind/哨兵匹配
var (
    ErrMissingFile = &Error{Kind: KindMissingFile, Msg: "..."}
    ...
)
~~~

- 领域包可自带哨兵/类型（`parser.ErrUnknownMetadata`、`launcher.ErrMapBuildFailed`、`server.ErrRouteBusy`、`platform.ErrUnsupported`），但实现 `Kind()/Is` 以便统一分类与 HTTP/退出码映射。
- 消息黄金表：libs.ERROR_MESSAGES（assertion/precondition/unreachable/missingZipEntry/empty）、parser 错误消息、launcher failure 文案、server {"error":...}、setup 修正错误体——P3 固化为 golden。

### 3.3 分类矩阵（fatal / warn / skip）

| 域/情形 | TS 行为 | Go 行为 | 分类 |
|---|---|---|---|
| 无效 .scs 归档 | logger.warn "… is invalid. ignoring." 继续 | 返回 ErrInvalidArchive → parser 记 warn 并跳过 | warn/skip |
| 未知 metadata type / compression | Error 抛出 → 解析终止 | fatal error → CLI exit 1 | fatal |
| 未知 .pmg/.ppd 版本、DDS magic/size | log error + throw | fatal → exit 1 | fatal |
| SII include 缺失、必需目录缺失 | assert 抛错 | fatal → exit 1 | fatal |
| readMapData 缺 JSON 文件 | process.exit(1) | error → CLI 映射 exit 1 | fatal |
| focus city 不存在 | logger.error + exit(2) | error → CLI 映射 exit 2 | fatal（唯一业务码） |
| yargs 参数校验失败 | yargs exit 1 | error → exit 1 | fatal |
| launcher 地图阶段失败 | status.error + 等待重试（不退出） | error → 状态机 fail → 重试 | warn（可恢复） |
| launcher 插件安装失败 | step fail/warn 文案，继续 | error 分类 → step 状态 | warn/fail |
| setup 非法 JSON（ADR-003） | 挂起/unhandledRejection | 400 {"ok":false,"error":"invalid-json"} | 修正（有意差异） |
| setup 内部异常 / 超限 | — | 500 internal / 413 body-too-large | 修正 |
| server 未捕获异常 | 500 {"error":"server error"}，继续 | recover → 500 + log error | warn |
| server 路线冲突/无 job | 409/404 {"error":...} | 同状态码+消息 | 业务错误 |
| WS 协议违规 | close code（1002/1009 等） | 同 | 连接级 |
| 插件通道/WS 断线 | 降级/重连 | 同；log warn | warn |
| 平台不支持（Linux 未决） | 未定义（P6） | ErrUnsupported → 明确失败/策略 | fatal（可配置） |
| TTS/语音失败 | 降级（warn，继续） | 同 | warn |
| 日志写失败 | 吞掉/降级 stderr | 吞掉或 stderr，不中断 | ignore |

### 3.4 退出码映射（cli-lifecycle §2.6；只允许 main 映射）

| error 类别 | 退出码 |
|---|---|
| 成功/--help/--version/dryRun | 0 |
| 参数错误、缺输入、处理失败、外部命令失败、setup listen 失败 | 1 |
| generator focus city 不存在 | 2 |
| launcher 正常结束 | server 子进程退出码（null→0） |
| launcher 被信号优雅关闭（Go 新增） | 0（有意差异 D7/P5 登记） |
| 第二个信号/强杀 | 130（Unix）/1（Windows） |
| 已运行探测命中 | 0 |
| panic（recover 边界） | 1 + stderr 日志（不得吞掉） |

### 3.4.1 错误码映射与分类掩码

| TS 来源（码/形态） | Go 表示 | 分类/映射 |
|---|---|---|
| LibErrorCode（assertion-failed/precondition-failed/unreachable/invalid-json/missing-file/missing-zip-entry/io-error/unknown-focus-city/unsupported-key） | errs.Kind + 每码哨兵 | 断言/数据错误→fatal（CLI exit 1）；unknown-focus-city→exit 2 |
| readMapData 缺文件（原 exit 1） | ErrMissingFile | exit 1 |
| focus city 不存在（原 exit 2） | ErrUnknownFocusCity | exit 2（唯一业务码） |
| PlatformErrorCode（9 种） | platform 包哨兵 + Kind | 平台能力失败：launcher step fail/warn；不可恢复→exit 1 |
| LauncherErrorCode / MapFailureKind（memory/disk/locked/generic） | launcher 包类型 | map 失败→status.error+retry（不退出）；setup 修正→HTTP 400/500/413 |
| RoutePlanErrorKind（no-route/no-position/busy 等） | server 包类型 | HTTP 404/409（REQ-UIAPI §2.5） |
| HTTP 状态（400/404/409/413/414/500） | 原生 int 常量 | 直接响应 + {"error":...} |
| Node errno（ENOENT/ENOSPC/EPERM/EACCES/EBUSY/EBADF） | errors.Is(fs.ErrNotExist) / syscall.Errno | ENOENT→missing-file；ENOSPC→disk；EPERM/EACCES/EBUSY→locked；EBADF→io-error |
| string throw（非 Error） | errs.New(KindUnknown, str)（消息原样） | 按调用域分类（同 Error） |
| process.exit(n) | **只允许 main**：errs.ExitCode(err) | 0/1/2；launcher 传播 server 退出码 |
| panic | recover 边界 | 500/internal 或 exit 1；记录堆栈（stderr/日志） |

**分类掩码（Go 实现）**：type Class uint8；const（ClassFatal Class = 1<<iota；ClassWarn；ClassSkip；ClassRecoverable）；每个 error 通过 errs.Classify(err) 映射（fatal=1、warn=2、skip=4、recoverable=8 的位掩码便于集合判断），由 CLI/HTTP/launcher 边界决定行为；**不得**在业务代码散落 os.Exit。

### 3.5 HTTP 错误 envelope（REQ-UIAPI）

- 业务错误统一 `{"error": string}`，`Content-Type: application/json`；消息逐字（如 "No active job"、"No road near that point"、"Nothing found nearby"、"server error"）。
- 状态码矩阵：400（参数/body 非法）、404（无资源）、409（状态冲突/无位置/无路线）、413（body 超限，setup）、414（URL 过长）、500（未捕获异常）、405/403/204/304 按端点；静态/瓦片错误可用状态码+空/文本体（例外）。
- 未捕获异常 → 500 {"error":"server error"}，服务继续（handler recover）。
- setup 修正语义（ADR-003）见 §3.3 + P5 计划 §6；Go 不得挂起/泄漏。

### 3.6 WS 错误与关闭

- 协议错误（坏帧/超大帧/非法 JSON）：close code 1002/1009（按 protocol.WsCloseCode），不发送 error JSON（除非 REQ 定义 notice 消息）。
- 服务端关闭：1001（going away）或 1000；重连由客户端（web）负责；Go server 不主动重试插件 WS（插件桥重连语义按 REQ-PLUG）。
- 插件 WS 帧 >4096B、43 channels 上限等边界：按 REQ-PLUG 丢弃/日志，不 panic。

### 3.7 panic / recover / context

- recover 边界：HTTP handler、WS 连接 goroutine、插件帧 ingest goroutine、launcher main、CLI main、后台 worker（ticker/队列）——每处 recover 记 error（含堆栈到 stderr/日志）+ 转 500/退出码/停止该 goroutine；**不得**静默。
- context：HTTP 请求、子进程（exec.CommandContext）、网络、下载、地图构建、TTS 播放均接受 ctx；取消 → 清理（删 .part、杀子进程、关闭流）并返回 `context.Canceled/DeadlineExceeded`。
- 子进程退出码/信号：`exec.ExitError` → 业务错误（map 阶段失败分类用 exit code 134 等）；SIGKILL/SIGTERM 记录为取消。
- 并发错误：单写者模型下用 channel 传递错误；多错误聚合用 `errors.Join`；首个 fatal 取消 ctx。

### 3.8 日志契约

**级别映射（consola → Go 结构化日志）**

| consola 级（值） | 语义 | Go 建议 | 输出流（NFR） |
|---|---|---|---|
| fatal/error (0) | 错误 | slog.LevelError | stderr |
| warn (1) | 警告 | slog.LevelWarn | stdout（当前 TS 也走 stdout；Q-DATA-4 决策） |
| log/info/success/fail/ready/start/box (2/3) | 普通/状态 | slog.LevelInfo | stdout |
| debug (4) | 调试 | slog.LevelDebug | stdout |
| trace (5) | 追踪 | slog.LevelDebug-4（或自定义） | stdout |

**格式（按组件）**

| 组件 | 格式 | 备注 |
|---|---|---|
| parser/generator（consola 风格） | `⚠ <msg>`（warn）、`✖ <msg>`（error）、普通 `<msg>`；默认无时间戳；颜色禁用时仅前缀字符 | 颜色：TTY 且有颜色能力；`NO_COLOR/FORCE_COLOR` 语义；bigint 参数格式化 `0x<hex>`（黄色，禁用时无 ANSI） |
| launcher | `HH:MM:SS <args 空格连接>`（UTC，`toISOString().slice(11,19)`）+ console.log 双写 | launcher.log 覆盖写；map-<label>.log 为子进程原样 tee |
| server | 子进程 stdout/stderr 原样写入 server.log 并转发 stdout；内部日志用统一 logger（级别同上） | 不给子进程输出加前缀 |
| plugin | C++ 插件自有格式（本地时间 `HH:MM:SS.mmm <msg>`），Go 只解析/断言 | P5 fixture 见 §6 |
| TTS/平台 | 平台域 log 注入函数（`Log func(...any)`）→ 统一 logger 适配 | 消息文本按 REQ-PLAT 黄金表 |

**日志级过滤**：默认 info；`CODRIVER_LOG_LEVEL`（debug/info/warn/error/off）覆盖；测试用捕获 reporter（内存 writer），P5 断言消息而非字节颜色（颜色在非 TTY 关闭）。

**错误消息黄金表**（P3 固化）：libs ERROR_MESSAGES；parser 关键错误（"unknown .pmg file version" 等）；launcher 文案（plugin/map/voice 失败）；server {"error":...}；setup 修正体。

### 3.9 待决策（Q-DATA）

| # | 问题 | 建议 |
|---|---|---|
| Q-DATA-1 | 大 JSON 的字节级还是语义级对照（S 类） | 语义级（结构+IEEE 值），E 类才字节；写入本文件 §2.6，P5 执行时按表 |
| Q-DATA-2 | settings mergeDeep 未知键保留 | 用 `map[string]json.RawMessage` 合并层；若 lead 决定严格 schema 则丢键，需 P5 登记差异 |
| Q-DATA-3 | 日志流 stdout vs stderr | error→stderr（NFR），其余 stdout；与 TS 现状（全 stdout）登记为有意差异候选 |
| Q-DATA-4 | PNG 编码字节 | 只要求像素相等（解码比较），不要求字节 |
| Q-DATA-5 | -0 / NaN / 指数格式边界 | 按 §2.2 jsnum 向量；E 类走自定义格式器 |
| Q-DATA-6 | plugin ch 未知值/对象 | JsonRaw 透传（保原始字节），仅解析已知语义字段 |

## 4. 字节 / 文件格式（Go 布局）

统一规则：**小端**（SCS 全部 little-endian）、**无对齐填充**（按字段声明顺序读）、**禁止 unsafe**、所有偏移/长度做边界检查（短读 → `io.ErrUnexpectedEOF` + 上下文错误）；读取优先 `io.ReaderAt/ReadAt` 或 `binary.Read`（后者按字段顺序读取、忽略 Go struct padding）；float32 读入后转 float64 参与 JS 语义计算，但输出保持原值精度。

### 4.1 SCS hashfs v2（`internal/binary/hashfs`）

**文件头 FileHeader（53 字节）**

~~~go
type FileHeader struct {
    Magic [4]byte      // "SCS#"
    Version uint16     // 必须 2
    Salt uint16        // 解析但未使用
    HashMethod [4]byte // 必须 "CITY"
    EntryTableCount uint32
    EntryTableCompressedSize uint32
    MetadataTableSize uint32
    MetadataTableCompressedSize uint32
    EntryTableOffset uint64
    MetadataTableOffset uint64
    SecurityDescriptorOffset uint64 // 未使用
    HashfsV2Platform uint8          // 未使用
}
// 注意：字段自然顺序无 padding；binary.Read 依次读取，大小应为 53。
~~~

**EntryHeader（16B）**：`Hash uint64; MetadataIndex uint32; MetadataCount uint16; Flags uint8（bit0=isDirectory）; SomeByte uint8`。
**MetadataHeader（4B）**：`Index uint24le（3 字节小端）; Type uint8`；描述符数据偏移 = 4*Index（index 以 4 字节为单位）。
**PlainMeta（16B）**：`PackedCompressionInfo uint32（低 28 位 compressedSize，高 4 位 compression）; Size uint32（&0x0fffffff）; Unknown uint32; Offset uint32（**单位 16 字节**，实际偏移 = Offset*16）`。
**ImageMeta（8B）**：`Width uint16（+1 为像素宽）; Height uint16（+1）; Image uint32 位域（mipmapCount-1 bits0..3；imageFormat bits4..11；isCube bits12..13；count-1 bits14..19；pitchAlignment 指数 bits20..23；imageAlignment 指数 bits24..27）`。
**SampleMeta（4B）**：位域：magFilter bit0、minFilter bit1、mipFilter bits2..3、addrU bits4..6、addrV bits7..9、addrW bits10..12（解析但不使用）。
**PmaInfoMeta（32B）**：`Flag uint32; AnimationLength float32; SkeletonHash uint64; BSphereRad float32; BSphereOrgX/Y/Z float32`。**PmgInfoMeta（8B）**：`SkeletonHash uint64`。

**解压语义**

| 场景 | 规则 |
|---|---|
| table 读取 | 从 offset 读 compressedSize 字节；compressedSize != uncompressedSize → zlib inflate（`compress/zlib`），否则原样 |
| metadata type 枚举 | IMG=1、SAMPLE=2、MIP_PROXY=3（跳过+告警）、INLINE_DIRECTORY=4（跳过）、PMA_INFO=5、PMG_INFO=6、PLAIN=128、DIRECTORY=129、MIP_0=130（跳过）、MIP_1=131（跳过）、MIP_TAIL=132；未知 type → `UnreachableError` 等价 fatal |
| compression 枚举 | NONE=0、ZLIB=1、ZLIB_HEADERLESS=2（不支持）、GDEFLATE=3、ZSTD=4（不支持）；未知 → fatal error（"unknown compression value: n"） |
| 文件 read() | 读 compressedSize 字节（必须读满）；NONE 原样、ZLIB inflate、GDEFLATE 分块解压；输出长度 = PlainMeta.size（截断） |
| GDEFLATE 布局 | `TileStreamHeader 12B：ID uint8、Magic uint8、NumTiles uint16、TileSizeIdx uint32、LastTileSize uint32` + (NumTiles-1)×uint32 tile 偏移（相对 tile 数据起点）+ tile 页；每页解压到 64KiB，失败→"gdeflate error: <code>"；顺序拼接后按 size 截断 |
| 目录条目 | 数据 = uint32 numStrings + 每条（uint8 长度 + UTF-8 字节）；'/'-开头 → subdirectories（去前导 /），其余 files |
| tobj 条目 | 3 metadata（IMG/SAMPLE/MIP_TAIL）；合成 124B DDS 头（见 §4.3）；imageFormat 78→DXT5，91/88→BGRA pitch 修补（width/height 向下取 2 的幂；factor=ceil(raw/target)；逐行复制，越界提前停止），其它→"unknown image format n" |
| path hash | `city64(logicalPath)` 作为 store 键；logicalPath 不带前导 /；CombinedEntries files.get 返回最后一个命中（most recent）+ debug 日志 |
| 生命周期 | 打开文件句柄；dispose 后读 entry → EBADF；parseEntries 缓存同一对象 |

**CityHash64 / GDEFLATE 实现（D-BIN-1）**：仓库内已有 C 源码（`parser/cityhash/city.cc`、`parser/gdeflate/libdeflate/lib/gdeflate_decompress.c`）。建议 **纯 Go 移植**（保持 `CGO_ENABLED=0` 可交叉编译），用 native addon 输出生成黄金向量（合成归档的 expected hash / 解压结果）逐字节验证；性能不足时用 cgo 构建标签兜底。许可证随源码保留（CityHash MIT / libdeflate MIT）。

### 4.2 SII / token / 3nk（`internal/binary/sii`）

**3nk 解密**（.sii/.base 等）：前 3 字节 `3nK` → 若 len<5 报错；key=buffer[5]；对 i=6..len-1：`b = (((key<<2) ^ (key^0xff)) << 3) ^ key ^ buffer[i]`，按 32 位有符号位运算后取低 8 位；每字节 key++（同样按 JS 32 位语义截断）；明文 = UTF-8(buffer[6:])（跳过 6 字节头）。实现用 `int32/uint32` 显式模拟 JS 位运算，禁止直接 uint8 溢出差异。

**token64（base-38）**：8 字节小端整数 n（uint64）→ 反复 `n%38` 取字母、`n/=38`，直到 0；字母表 = NUL + `0123456789abcdefghijklmnopqrstuvwxyz_`（38 字符，索引 0 为 NUL，最后为 `_`）；**去掉所有 NUL**；`0→""`、`37→"_"`、`"hello"→"5ccrrzolp0"`（P1 T11 向量）。用于 .base/.ppd/.pmg 的 token 字段（SII 文本 token 本身是普通字符串，不做 base-38 解码）。

**SII 数字 → JSON**（SII-009/SII-010）

| SII 字面量 | JSON/Go 表示 |
|---|---|
| 数字 `Number(str)` | float64（JSON number） |
| 正整数 > MAX_SAFE_INTEGER | 输出 hex 字符串（bigint 语义）→ Go `big.Int`/hex codec；不得用 float64 丢失精度 |
| `0x...` HexLiteral | BigInt；≤MAX_SAFE_INTEGER → number，否则 hex 字符串 |
| `&xxxxxxxx` BinaryFloat | parseInt(hex,16) 按 big-endian float32 解释 → number；`0x7f7fffff` → null（"无数据"哨兵） |
| numberTuple `(a,b,...)` | `[]*float64`（可含 null，按源码起点排序） |
| numberAuxTuple `{a,b,...}` | `[]float64`（仅数字，出现顺序） |
| nil | 对象字段省略（`Optional`） |

**SII 文本解析**：UTF-8；行分隔 LF/CRLF；lexer 规则（token 字符集/引号转义/注释/数字边界/NaN 不合法）按 REQ-PARSER-SII；根键 snake→camel、子键原文、对象合并规则见 REQ-PARSER-JSON；localization.sui/photoalbum.sui 外层包裹合成根对象。Go 实现建议 `text/scanner` 自定义 lexer（不用正则整文件扫描），错误信息与 P1 golden 对齐（行/列语境）。

### 4.3 DDS / PNG（`internal/binary/dds`）

- 校验：前 4 字节 `DDS `、`header.size==124`，否则对应错误消息；像素数据从 offset 128 开始。
- DdsHeader 124B 字段顺序（大小）：size u32、flags u32、height u32、width u32、pitchOrLinearSize u32、depth u32、mipMapCount u32、reserved1[11] u32、ddsPixelFormat{size u32, flags u32, fourCC[4], rgbBitCount u32, rMask u32, gMask u32, bMask u32, aMask u32}（32B）、caps/caps2/caps3/caps4/reserved2 各 u32。
- BC3/DXT5 解码（78）：每 16B 块（8B alpha + 8B color），按 block 反量化 → RGBA8；BGRA（91/88）：4B/像素，channel 顺序 B,G,R,A/X。
- 输出 PNG：`image/png` RGBA（不裁剪尺寸）；PNG 编码字节不作为契约（像素相等即可，Q-DATA-4）。
- tobj 合成 DDS：124B 头字段按 SCS-018/019（magic、size=124、flags=0、height/width、pitchOrLinearSize=像素长度、depth=0、mipMapCount、pixelFormat.size=32、fourCC DXT5 或 4×NUL、其余 0、caps 0）。

### 4.4 PMG / PPD（`internal/binary/pmg` / `ppd`）

**PMG 头 72B**：`version u8（必须 21）; magic [3]byte（"gmP"）; numPieces/numParts/numBones/weightWidth/numLocators u32×5; skeletonHash u64; bboxCenter float32[3]; bboxDiagonal float32; bboxStart float32[3]; bboxEnd float32[3]`。输出：center{x:bboxCenter[0], y:bboxCenter[2]}、start{x:bboxStart[0],y:bboxStart[2]}、end{x:bboxEnd[0],y:bboxEnd[2]}、height=bboxEnd[1]-bboxStart[1]；version/magic 错误 → 对应日志+错误（消息 golden）。

**PPD v25**（.ppd）：
- 入口：u32 version（偏移0，必须25），随后 Prefab 从偏移 0 解码（version 即首字段）。
- 头部：version u32 + 11 个 count u32 + 12 个 pointer u32（相对文件起点；0=NULL；TS 未做 NULL 防护，Go 建议返回明确错误，P5 行为差异登记）。
- 结构大小与字段（小端、按序）：nodes 104B（terrainPointIndex/count、variantIndex/count、pos f3、rot f3、inputLanes int32[8]、outputLanes int32[8]）；navCurves 132B（token64、flags、leadsToNodes 4×u8、startPos/endPos f3、startRot/endRot f4、length f32、nextLines/prevLines int32[4]、countNext/countPrev、semaphoreId i32、trafficRule token64、navNodeIndex u32）；signs 52B（name token8、pos f3、rot f4、model token8、part token8）；semaphores 84B（pos f3、rot f4、type/id u32、intervals f4、cycle f32、profile token64、unknown u32、unknown2 u32[4]）；spawnPoints 36B（pos f3、rot f4、type u32、unknown u32）；mapPoints 48B（visualFlags 4×u8 含位域、navFlags 4B 位域、pos f3、neighbors i32[6]、neighborCount u32）；triggerPoints 48B（id u32、action token64、range/resetDelay/resetDistance f32、flags u32、pos f3、neighbors i32[2]）；intersections 16B（curveId u32、pos f32、radius f32、flags u32）；navNodes 188B（type u8 枚举、index u16、connectionCount u8、connections[8]{targetNode u16、length f32、curveIndicesCount u8、curveIndices u16[8]}）；terrainPointPositions/Normals f3×count；terrainPointVariants 2×u32×count。
- 转换规则（输出 JSON）：nodes rotation=atan2(rot[2], rot[0])；位置 y=pos[2], z=pos[1]；lanes 过滤 -1；mapPoints 位域解析（sizeAndOffset 低半字节=13 为 polygon；paint 位域 roadOver/light/dark/green/noOutline/noArrow）；neighbors 取前 neighborCount；完整逐条见 REQ-PARSER-BIN-009..016。
- 位域一律手写 `(v>>n)&mask`；禁止 Go 位域 struct。

### 4.5 ZIP / FileSource（`internal/io/source`）

- `archive/zip` 打开只读 zip；按 basename 查找 entry（目录或 zip 两种来源）——语义与 libs.FileSource 一致；缺失 entry 消息 `zip <zipPath> has no entry named <name>`（golden）。
- 读取 map JSON/graph/roundabouts/GeoJSON 支持目录与 zip 两种源；zip 内 entry 名大小写敏感。
- 不写 zip（产品无此路径）。

### 4.6 WAV / PCM / Piper 协议（`internal/binary/wav` + platform 端口）

- RIFF 解析：`"RIFF" u32 size "WAVE"`；遍历 chunk（id 4B + size u32 LE + data，odd size 补齐）；`fmt ` chunk：formatTag/numChannels/sampleRate/byteRate（offset 16）/blockAlign/bitsPerSample；`data` chunk：PCM 16-bit LE。
- 音量缩放（PIPE-009）：`k=clamp(volume/100,0,1.5)`；k==1 不改写；否则样本 `clamp(round(sample*k), -32768, 32767)` 原地写回；输出字节 = 原文件逐字节（除 data 采样值）；时长（ms）=dataLen/byteRate*1000（无 data → 0）。
- 变体：额外 chunk（LIST）、无 data chunk、data 声明长度超过文件（按文件截断）、奇数长度；P3 fixture 全含。
- Piper 行协议：stdout 每行一个文件路径（可跨 chunk 拆行；仅 `*.wav` 行触发等待者）；error/exit flush 空串；stdin 写"文本 + LF"；长寿命进程复用条件（model+length_scale+未退出）。
- 生成 wav（Piper 输出）只读；Go 不编码 wav。

### 4.7 二进制编码规则汇总

| 规则 | 说明 |
|---|---|
| 字节序 | 全部 little-endian（SCS/SII binary/DDS/WAV） |
| 对齐 | 无 padding；按字段顺序读取 |
| 整数宽度 | 文件中的 u8/u16/u32/u64 严格按宽度；u24 手写 3 字节 |
| 字符串 | token8/token64 是 uint64（base-38），不是 NUL 结尾；SII 文本用 UTF-8 |
| 偏移 | hashfs PlainMeta.offset 单位 16B；PPD 指针相对文件起点；0=NULL |
| 掩码 | PlainMeta size &0x0fffffff；compression 高 4 位；ImageMeta 位域按位表 |
| 错误 | 短读/越界/未知版本/未知枚举 → error（含文件路径与偏移）；不得 panic |
| 测试 | 合成字节向量 + 真实文件（本地）冒烟；fuzz 解析器（go test -fuzz） |

### 4.8 WebSocket 帧（插件 wire，REQ-PLUG §2.5.3/§2.6）

- 帧头：2 字节（FIN/opcode/RSV；masked 位、7-bit len）+ 扩展长度（126→u16 BE，127→u64 BE）+ 可选 4B mask key + payload；服务端→插件帧**不 mask**；插件接受未 mask 客户端帧（按 mask=0）。
- 限制：入站帧 >4096B 或 64-bit 长度 → 直接断开（不发 close）；不支持分片；opcode 非 text/binary/close/ping/pong → 忽略但保持连接；close(8) 断开。
- Go 实现：手写帧编解码（不用现成 ws 库以保持字节语义）；缓冲区复用；边界检查；黄金帧样本见 §6 GF-WSFRAME；错误→连接关闭，不 panic。
- HTTP 层用 net/http（不手写 HTTP 报文）；仅 WS 与二进制插件协议需字节级实现。

### 4.9 瓦片 / 静态二进制资产

| 资产 | 格式 | Go 侧处理 | P5 比较 |
|---|---|---|---|
| /tiles/:z/:x/:y.pbf | Mapbox Vector Tile（protobuf） | 用 protobuf 库编码（瓦片渲染逻辑在 server 域）；ETag 进程内生成 | S 类：解码后图层/要素比较；字节比较仅同实现同进程（压缩/字段序可能不同，需登记） |
| sprites*.png | PNG | image/png 编码；像素一致 | S 类（像素 hash，Q-DATA-4） |
| maplibre 静态资产 | 原样文件 | 构建期复制，字节不变 | E 类（sha256） |
| web 静态资产 | 原样文件 | 构建期复制（ADR-010） | E 类（sha256） |
| plugin-paths/controls/logs | 文本（§2.6/§4.7） | 见 launcherdata | E/S 按表 |

## 5. 并发、时间、随机与确定性

### 5.1 TS 事件循环 → Go goroutine 映射

| 组件 | TS 形态 | Go 形态 | 关键约束 |
|---|---|---|---|
| 插件桥/遥测 ingest | WS 回调内同步处理帧（事件循环串行） | 单 reader goroutine → 单 writer ingest（channel 或直接调用 + 锁）；derive/snapshot 只由该 goroutine 写 | 单写多读；状态快照 read-copy |
| 10Hz dashboard 广播 | `setInterval(…,100)` | `time.Ticker(100ms)` goroutine → snapshot → 每客户端队列 | 客户端慢不阻塞 tick；有界队列+丢弃策略（P5 语义按 REQ-TEL-030..039） |
| pos 消息 | 每插件帧计算结果后发送 | ingest 内计算 → 广播（可合并/去重按 REQ-UIAPI-104） | pos 与 state 顺序关系按 REQ |
| WS 客户端集合 | `Map<client, socket>` | `map[*conn]struct{}` + `sync.RWMutex` 或中心 hub goroutine；每连接写 goroutine + 有界 channel | 64 客户端上限；慢客户端关闭 |
| route/replan 请求 | Node 单线程天然串行，但存在并发请求交错缺陷 | **单 worker + 请求队列**（channel of req+resp chan），后到请求基于最新状态重算（ADR-007） | 禁止 200 旧 route；确定性测试用同步队列 |
| 建议 5s 检查 | 每帧 `Date.now()-lastCheck>5000` | ticker 或 ingest 内计时（注入 clock） | 异步不等待；门控条件同 REQ |
| launcher 主流程 | async/await 单链 | main goroutine 顺序流程；setup HTTP handler 并发读写 status（mutex+copy） | 状态快照一致；handoff 前关闭 |
| launcher 子进程 | spawn + stdout/stderr 事件 | `exec.CommandContext` + 两个 reader goroutine（tee 到文件/stdout）+ `Wait` | 不丢日志；退出码/信号 |
| TTS Piper 队列 | 单进程 + 等待者队列 | piper goroutine（stdin writer/stdout reader）+ 等待者 channel；播放队列 timer | 复用/kill/urgent 语义同 REQ-PLAT |
| TTS say 队列 | 串行 promise 队列 | 单 worker goroutine + queue channel；当前子进程存于结构体（mutex） | urgent 取消（SIGKILL）；gen 跳过 |
| afplay 播放器 | 单 player 指针 | 字段 + mutex；新播放先 kill 旧 | 同 REQ |
| 文件写入 | 同步 writeFileSync | 普通写（小文件）或 tmp+rename（下载 .part/原子替换） | launcher/progress/stamp 直接覆盖写；下载用 .part+rename |
| parser/generator 主流程 | 顺序 for + 进度条 | 顺序处理（不并发破序）；进度输出单 writer | JSON 输出顺序=Map/数组插入序 |

### 5.2 同步原语

- `sync.Mutex/RWMutex`：状态快照、客户端注册表、TTS 进程指针；读路径返回 copy（`StatusSource.snapshot` 契约）。
- channel：请求队列、广播队列、worker 输入；有界 + `select default` 丢弃/关闭策略（避免 Node 式无界堆积）。
- `sync.Once`：插件初始化、logger、默认设置；`atomic`：计数/停止标志；`errgroup`/`context`：启动/关闭编排。
- 禁止：跨 goroutine 共享可变 map 无锁；Node 式回调地狱；用 time.Sleep 轮询代替 channel（测试可注入 clock 的等待除外）。

### 5.3 时间契约（注入 Clock）

| 场景 | 值/语义 | 可测性 |
|---|---|---|
| 时间戳字段（createdAt、event.time、snapshot.atMillis） | epoch 毫秒 int64；插件 event.time 为单调毫秒（非 UTC） | 注入 clock/序列化 golden |
| launcher.log | UTC `HH:MM:SS`（`toISOString().slice(11,19)` 等价） | fake clock |
| plugin.log | 本地时间 `HH:MM:SS.mmm`（C++ 侧，Go 不写） | fixture |
| 10Hz state | 100ms ticker（首个 tick 时机与 TS setInterval 对齐；P5 只比顺序/计数） | 可注入 ticker |
| 1800ms 交接 | 固定 sleep 1800ms（Q-LAUNCH-05） | fake clock/真实 1 条 |
| 1500ms /api/connect 探测 | ctx timeout | fake fetch |
| 5s 建议检查 | `Date.now()-lastCheck>5000` | clock |
| 音频 250ms 队列推进 / 15s 删除 | timer | fake clock |
| 下载/HTTP | 无超时（下载）、探测超时；不依赖 wall clock 输出 | ctx |
| 时区 | 存储 UTC/epoch；显示层按 game clock shift（TimeZoneInfo） | 纯函数 |

- Clock 接口：`Now() time.Time; Since(t) time.Duration; After(d) <-chan time.Time; Sleep(ctx,d) error`；生产 `realClock`，测试 `fakeClock`（手动推进，避免真实 sleep/flaky）。
- 禁止直接在业务代码调用 `time.Now/After/time.Sleep`（除 main/真实 clock 实现）；禁止输出依赖当前时间（除契约字段）。

### 5.4 随机与唯一 ID

- 产品数据输出**不含随机数**（parser/generator 确定性；游戏数据中的 randomSeed 原样映射）。
- favourite id = `String(Date.now())`（毫秒字符串）：注入 clock；同一毫秒重复请求的碰撞行为按原实现（P5 用例记录）。
- TILE_ETAG：进程启动生成、map 重建更新；生成方式（时间/计数）需与原实现一致或登记有意差异（P4 决策）。
- temp 文件名：`os.CreateTemp` 生成；piper wav 文件名 `say-<pid>-<seq>` / piper 输出文件名由 piper 生成（不依赖随机）。
- 端口：产品固定（8080/25555）；测试用 `net.Listen(":0")`。

### 5.5 确定性策略

- 序列化：见 §1.4/§2.5；所有输出路径禁用 Go map range；数组用 `sort.SliceStable`（相等保持插入序）。
- 数值：统一 float64（JS 语义）；二进制 float32 读入后 `float64(f32)` 再计算/输出；避免 float32 累积。
- 并发输出：单写者（日志/JSON 文件/进度）；多 goroutine 只通过 channel 汇聚到 writer。
- 测试：`go test -race -count=2`、golden hash 重跑一致、goleak、`go vet`/`staticcheck`；CI macOS + Windows（P6）。

### 5.6 关闭与取消

- launcher/server：信号（SIGINT/SIGTERM）→ 取消 ctx → 关闭顺序（HTTP 监听 → WS 连接 → 插件桥 → 子进程/进程组 → 文件句柄）；等待 grace（如 server 1.5s shutdown 排空，C 插件侧；Go server 对应）。
- 子进程：`CommandContext` + `WaitDelay`；被杀后回收僵尸；退出码/信号记录。
- 下载/写入：取消时 destroy+删除 .part（与 TS 行为一致）；不留下半文件。
- 资源泄漏检查：测试用 goleak；文件描述符计数断言（hashfs 打开/关闭）。

## 6. P3 黄金 fixtures 清单与生成方法

原则：**可生成、可校验、可再生成**；每个 fixture 记录 `id/来源/生成脚本/大小上限/sha256/入库策略`；游戏资产不随仓库分发（仅合成最小样本；真实数据本地生成、gitignore、记录 hash）。

| ID | 内容 | 来源/生成 | 建议路径 | 用途 | 入库 |
|---|---|---|---|---|---|
| GF-UID | UID hex 向量（0/255/2^64-1/前导零/非法） | 本文 §2.3 | P3 代码内测试表 | codec 单测 | 代码 |
| GF-NUM | toFixed/round/数字字符串向量（§2.2 两表） | libs TO_FIXED_2 + 本文扩展 | P3 代码内测试表 | jsnum 单测 | 代码 |
| GF-DEFAULTSETTINGS | DEFAULT_SETTINGS 完整 JSON（紧凑） | REQ-UIAPI §2.2；P5-prep 用 TS 生成冻结 | testdata/settings/default.json + sha | server 启动/GET/PUT/P5 diff | 1KB 入库 |
| GF-LAUNCHER-FILES | launcher.json/stamp/progress/plugin-paths | P1-WP6 测试或本地 HOME（脱敏） | testdata/launcher/* | launcher 读写/P5 | 入库（小） |
| GF-PARSER-25/10 | parser 输出 JSON（25+10 文件的最小代表） | 真实 map（本地 341MB）提取小文件 + P1 parser fixtures 合成 | testdata/parser/{mini}/ | parser/writer 单测/P5 文件 diff | 合成入库；真实数据本地生成（脚本+hash 清单） |
| GF-GRAPH | usa-graph.json（小图）、distance 舍入边界 | P1 graph 测试 fixture + 真实图裁剪 | testdata/graph/mini.json | writeGraphFile/读回/distance | 入库（小） |
| GF-ROUNDABOUTS | roundabouts JSON（含空/多 descs） | P1 generator fixtures（roundabout-prefabs.ts）生成 | testdata/roundabouts/*.json | 序列化/P5 | 入库 |
| GF-GEOJSON | FeatureCollection 逐 feature 类型（road/prefab/poi/mapArea/ferry 等）、wrapper 空/非空 | 真实 usa-map.geojson 抽样 + 合成 | testdata/geojson/*.geojson | writeGeojsonFile 字节测试/P5 | 合成入库；真实样本本地生成 |
| GF-HASHFS | 合成 .scs（普通/目录/PMA/PMG/tobj78/91/88/zlib/gdeflate/未知 metadata/坏头） | 移植 P1 T13 builder 到 Go testdata 生成器 | testdata/hashfs/*.scs | hashfs 解析/黄金输出 | 入库（KB 级） |
| GF-CITYHASH | city64 向量（路径→hash） | native addon 输出（P5-prep 脚本提取） | 代码内表 | cityhash 移植验证 | 代码 |
| GF-SII | 文本 SII 片段（数字/hex/binaryFloat/token/tuple/注释错误）、3nk 加密样本、localization 包装 | P1 T15/T19 片段 + 生成器 | testdata/sii/* | SII lexer/JSON 转换 | 入库 |
| GF-PPD | 合成 v25 prefab（全字段/空/坏版本/坏指针） | P1 T10 builder 移植 | testdata/ppd/*.ppd | PPD 解析/JSON 输出 | 入库（KB） |
| GF-PMG | 合成 .pmg（合法/坏版本/坏签名） | P1 T09 builder 移植 | testdata/pmg/*.pmg | PMG 解析 | 入库 |
| GF-DDS | 合成 DDS（BC3/BGRA88/91/坏头） | P1 T06/T13 builder 移植 | testdata/dds/*.dds + expected PNG 像素 hash | DDS/PNG | 入库（小） |
| GF-WAV | PCM wav 变体（标准/额外 chunk/无 data/奇数长度/音量缩放期望） | P1 platform 测试 makeWav 移植 | testdata/wav/*.wav + expected hash | 平台 TTS/音量 | 入库（小） |
| GF-PLUGIN-STATE | plugin /state JSON 样本（完整/首帧/game 缺省/43 channel/事件） | P1 WP9 fixtures + 本地 plugin.log snap 行抽取（脱敏） | testdata/plugin/state-*.json | wire 解析/P5 | 合成入库；真实抽取本地生成 |
| GF-PLUGIN-LOG | plugin.log 行样本（load/init/snap/press 等） | 本地 logs/plugin.log（6.3MB，脱敏抽取） | testdata/plugin/plugin.log.sample | 日志格式/P5 解析 | 本地生成 |
| GF-PLUGIN-FORMAT | C printf 格式样本（%.4g/%.3f/%.5f，20+ 值，含 1450.5/1234.5 边界） | 生成 C 程序（gcc/clang）在 mac/win 各跑一遍输出 JSON 清单 | testdata/plugin/cprintf.json | P3 Go 插件格式化 golden | 入库（KB） |
| GF-WSFRAME | WS 帧样本（text/close/长度分级/未 mask 客户端帧/超 4KiB） | P1 WP9 测试帧 + 手写 builder | testdata/plugin/wsframes/*.bin | 插件 WS 帧编解码 | 入库（小） |
| GF-TEL-BEARING | 692 帧 bearing 样本（含 straight 357） | docs/refactor/evidence/bug2-bearing-samples.json（已入库 312KB） | 已有 | REQ-BUG-2/P5 | 已入库 |
| GF-WS-HTTP | WS hello/state/pos/route/suggestion 帧、HTTP 端点请求响应 tape | P1 WP7/WP8 测试 + P5-prep 从 TS 录制 | testdata/wire/*.jsonl | server/web 集成/P5 | 入库（小） |
| GF-LAUNCHER-HTTP | setup 端点请求/响应（含 BUG-001 修正期望） | W3e 测试 + P5 计划 §6 | testdata/setup/*.jsonl | launcher/P5 | 入库 |
| GF-CONTROLS | controls.sii 变体（53 mix/已 semantical/非 SiiNunit/备份） | P1 WP6 测试 + 真实 profile 脱敏 | testdata/controls/*.sii | 修补 golden | 入库 |
| GF-SPRITES | sprites.json（2x 坐标表）、PNG 像素 hash | 本地 map/sprites（2.5MB）抽样 | testdata/sprites/ | sprites 输出/P5 | 本地生成 |

生成方法（统一）：`p4/testdata/gen` 下的 Go 程序（或一次性脚本，产出后入库）——固定版本/seed、无网络、输出 sha256 清单（`SHA256SUMS`）；真实数据提取脚本注明来源路径与脱敏规则；每个 fixture 在 P3 测试里断言 hash 或语义，变更时显式更新清单（review）。

## 7. P3/P4 落地顺序与验收

1. `internal/codec`：jsonx/jsnum/uid + golden（代码内向量）→ 100% 分支覆盖；先于一切域。
2. `internal/binary/{hashfs,sii,dds,pmg,ppd,wav}`：合成 fixtures 逐字节；fuzz 边界；与 native addon 输出对照（cityhash/gdeflate）。
3. `internal/mapdata` + writer：25/10 JSON 读回/写盘；graph/roundabouts；GeoJSON E 类字节 diff（对 P5-prep 冻结样本）。
4. `internal/wire` + `internal/launcherdata`：settings/favourites/status/stamp/progress/plugin-paths；HTTP/WS 编解码 round-trip + golden。
5. 并发层：TelemetryIngest/RouteOrchestrator/launcher 流程/TTS 队列；注入 clock + fake 进程；race/goleak。
6. P5 对照：TS tape（P5-prep 录制）vs Go tape；S 类按 §2.6 归一化规则；E 类字节 diff。

验收（数据层）：golden 全绿；无 unsafe；输出无 map 迭代；race/`-count=2` 稳定；P5 diff 0 或全部登记（ADR-003/ADR-012 等）；跨 GOARCH（arm64/amd64）golden 一致；Windows 路径/CRLF 用例通过（P6 CI）。

## 8. 风险与未决决策

| # | 风险/决策 | 影响 | 建议 |
|---|---|---|---|
| D-BIN-1 | cityhash/gdeflate 纯 Go vs cgo | 构建可移植性/性能 | 纯 Go 移植 + 黄金向量；cgo 可选 build tag 兜底；bench 后再定 |
| D-BIN-2 | DDS/BC3 解码器正确性 | 图标/贴图 P5 像素 diff | 用真实样本 + P1 期望 PNG hash；逐块测试 |
| D-ECMA | toFixed/Math.round 精确实现 | graph distance/百分比/posBearing 数值 | 按 §2.2 用 big.Int 精确十进制实现；向量覆盖 |
| D-FLOAT | S/E 类浮点字节差异（指数/-0） | P5 噪声 | E 类自定义 jsnum 格式器；S 类按 IEEE 比较 |
| D-ORDER | TS Map 插入序在 Go 的保持 | graph/layouts 字节/语义顺序 | OrderedMap + 流式 token 解析保序 |
| D-SETTINGS | mergeDeep 未知键 | settings.json 内容差异 | Raw map 合并层；lead 决策 Q-DATA-2 |
| D-LOG | stdout/stderr 分流 | P5 对照 | Q-DATA-3；先按 NFR（error→stderr）并登记差异 |
| D-PPDNULL | TS 对 NULL 指针抛 TypeError，Go 返回 error | 错误语义差异 | 返回明确错误（消息不同）→ P5 登记；或复现 panic 语义（不建议） |
| D-BIGINT | SII 任意大整数 / JSON hex | 精度 | big.Int→hex 字符串；超 64 位也输出（parser JSON bigint 语义） |
| D-PNG | PNG 编码字节不同 | 若 P5 逐字节会比较 | 比较像素（Q-DATA-4）；sprites 输出按像素 hash |
| D-MEM | 341MB map/270MB parser JSON/6.3MB 日志 | 内存峰值/启动时间 | 流式解码（json.Decoder、逐文件读写）；避免整图驻留（server 按需加载） |
| D-WIN | Windows 路径/CRLF/控制台编码 | 平台用例 | UTF-8 显式编码；CRLF 仅契约文件；Windows CI |
| D-TIME | 时区/本地时间（plugin.log 本地，launcher UTC） | 日志 diff | 契约固定 + 归一化 |
| D-RAND | TILE_ETAG/ID 生成 | P5 差异 | 注入 clock/生成器；与原实现对齐或登记 |
| D-PERF | 60Hz/43 channels 分配压力（Go GC） | 实时性 | 对象池/reuse；benchmark 10Hz snapshot；P5 观察延迟 |

## 9. 参考

- `docs/refactor/00-master-plan.md` §7；`docs/refactor/ADR.md` ADR-002/006/008/009/012
- `docs/refactor/04-requirements/REQ-PARSER.md`（SCS/SII/BIN/OUT/ERR）、`REQ-MAP.md`、`REQ-GEN.md`、`REQ-UIAPI.md`、`REQ-TEL.md`、`REQ-PLUG.md`、`REQ-LAUNCH.md`、`REQ-LIB.md`
- `docs/refactor/05-interfaces/libs.ts`（§0.3/§7/§11）、`protocol.ts`、`map-data.ts`、`parser.ts`、`navigation.ts`、`launcher.ts`；`INTERFACE-MAP-LIBS.md`、`INTERFACE-MAP-MAPDATA.md`、`INTERFACE-MAP-PARSER.md`、`INTERFACE-MAP-PROTOCOL.md`
- `docs/refactor/06-go-design/cli-lifecycle.md`（退出码/日志/注入）、`build-system.md`（产物/依赖/平台）
- `docs/refactor/evidence/README.md` + `bug2-bearing-samples.json`；本机真实数据（map 341MB、parser 270MB、gen 68MB、sprites 2.5MB、logs/plugin.log 6.3MB、launcher.log/server.log）仅用于本地生成与 P5 冒烟（不入库）
