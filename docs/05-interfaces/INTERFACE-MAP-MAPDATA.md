# INTERFACE-MAP-MAPDATA — map/parser JSON 数据契约权威映射（P2-W2l，ADR-009）

| 项目 | 值 |
|---|---|
| 状态 | **P2-W2l 草案**（2026-12-03；ADR-009 落地第一步）+ **task-80 C2 收敛**（基础类型 re-export libs；本地声明 88→79；依赖 libs.ts 无环） |
| 作者 | parser agent（原 WP4；task-35） |
| 权威文件 | [map-data.ts](./map-data.ts)（**995 行**；本地声明 **79**（47 interface + 23 type + 5 enum + 4 const）+ re-export libs 基础类型 **9**（Degrees/GameMeters/MapDataKey/MapKind/MapMeters/NodeUid/ItemUid/Radians/UnitHeading）= 公开符号 **88**） |
| 决策 | **ADR-009**：Q-IF-01 采纳——map-data.ts 为 map/parser JSON 数据 schema 唯一权威；parser.ts 为生产者视图，navigation.ts/map.ts/generator.ts 为消费者视图并 re-export；字段以 parser 实际输出为准（REQ-PARSER OUT-004..027 + REQ-MAP §3.6）。 |
| 依据 | REQ-PARSER（273 条，OUT/DEF/SEC/ASM 数据面）、REQ-MAP §3.6 + REQ-MAP-003..019/021..025、WP4 报告（26 文件/135 tests）、WP5/WP7 消费测试、ADR-009、GLOSSARY §2/§6 |
| 校验 | cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/map-data.ts → **EXIT 0**（2026-12-03） |
| 写作用域 | map-data.ts + 本文件 + INTERFACE-MAP-PARSER.md 的 Q-IF-01 段；**未修改** parser.ts/navigation.ts/map.ts/generator.ts（其 re-export 由各 owner 后续 task 执行） |

> 阅读顺序：§0 决策与权威 → §1 范围边界 → §2 类型清单 → §3 REQ/测试矩阵 → §4 字段表 →
> §5 重叠分析与冲突决议 → §6 迁移执行清单 → §7 校验/统计 → §8 风险。

## 0. 决策与权威声明（ADR-009 / Q-IF-01）

1. **唯一权威**：map/parser JSON 数据 schema（字段名/类型/单位/可空/JSON 编码/枚举值/key 集合）以本文件（map-data.ts）为唯一权威。
2. **生产者视图**：parser.ts §12 的 ParserMapData/ParserDefData 与本文件 MapData/DefData 等价；迁移后 parser.ts 改为 re-export（ParserMapData = MapData）。
3. **消费者视图**：navigation.ts/map.ts/generator.ts 不再各自声明这些类型，改为 import/re-export；消费方仅允许窄化（Pick/MapDataSubset）或带转换函数重命名，不得改变生产 JSON 字段。
4. **字段裁决**：以 parser 实际输出（REQ-PARSER OUT）为准；REQ-MAP §3.6 的枚举/类型表与本文件一致；若历史 ts 类型与真实输出不一致（如 RoadLook.name、generator 的 Cargo 最小字段），以真实输出/本文件为准（§5.2 清单）。
5. **执行状态**：本文件已定稿；task-39 起 parser.ts 已 re-export 数据契约；task-80 起本文件基础类型改为 re-export libs（见 §7.2）。迁移清单见 §6。
6. **C2 收敛（task-80，2026-12-03）**：基础类型（GameMeters/MapMeters/Radians/UnitHeading/MapKind/NodeUid/ItemUid/MapDataKey/Degrees）权威归 **libs.ts（ADR-008；单位术语链 ADR-017）**；本文件改为 import + re-export（公开 API 不变），本地重复声明 → 0；MAP_DATA_KEYS（25）与 libs MapDataKey 已核对集合完全一致。依赖方向 libs.ts → map-data.ts（无环）。

## 1. 权威范围与不迁入项

| 范围 | 内容 | 归属 |
|---|---|---|
| 迁入（本文件权威） | Node/Road/Prefab/CompanyItem/City(CityArea)/Country/Company/Cargo/Ferry(FerryConnection/FerryItem)/MileageTarget/POI(3 类)/Achievement(8 变体)/Route/RoadLook/MapArea/MapOverlay/Sign/Model/Cutscene/Building/Curve/Terrain(内部)/TrajectoryItem/Trigger/PrefabDescription 全子结构/ModelDescription/SignDescription/elevation/dividers**/traffic/exit 属性**/MapData/DefData 容器/key 集合/JSON 编码规则/枚举 | map/parser JSON 数据面 | map-data.ts（本文件） |
| 不迁入（各自域权威） | 服务接口（ParserCli/ScsArchiveReader/MapDataLoader/瓦片服务/HTTP API）；parser 内部二进制类型（Hashfs*/Sii*/Pmg/Ppd/Dds）；graph 产物 schema（Neighbor/ServiceArea/GraphData）；GeoJSON Feature/Geometry 包装（MapGeoJsonFeature/TrafficFeature/ExitFeature）；sprites 产物 schema；generator CLI 参数/key 子集 | 见左列对应域文件 | parser.ts / map.ts / navigation.ts / generator.ts / libs.ts |

边界说明：
- 本文件只声明**数据**（types/interfaces/enums/const 规则），不声明任何方法/函数/服务接口。
- GeoJSON Feature/Geometry 包装仍归 map.ts §4；本文件只提供其 properties 数据（TrafficProperties/ExitProperties），map.ts 后续改为引用（§6）。
- graph/Neighbor/ServiceArea 是 generator/导航产物，不在 parser JSON 中（REQ-MAP-016..018 归 map.ts §5 / navigation.ts）。
- Hashfs/SII/PPD/PMG/DDS 等 parser 内部解析结构不跨域，不需要共享（保留 parser.ts）。
- Def 管线中间结果（ParsedCity/ParsedCountry/.../ParsedDefData）是 parser 内部中间态，不迁入本文件（REQ-PARSER DEF-006..032）；最终输出用本文件 Country/City/... 类型。
- **依赖**：本文件 `import type` 自 libs.ts（基础类型，ADR-008/017；无环）；不 import parser/navigation/map/generator（避免反向依赖）；单位术语链见 INTERFACE-MAP-LIBS §4.4 / ADR-017。

## 2. 类型清单（88 公开符号 = 本地 79 声明：47 interface / 23 type / 5 enum / 4 const + re-export libs 9）

| 分组 | 声明 |
|---|---|
| 原语/单位（12） | JsonPrimitive、JsonValue、JsonObject、MapKind、Token、ItemUid、NodeUid、DlcGuardValue、UnitHeading、Radians、Degrees、GameMeters/MapMeters |
| 枚举（5） | ItemType（33 值，1..49）、MapAreaColor（0..8）、MapOverlayType、SpawnPointType（0..25）、TrafficSemaphoreType（0..10） |
| 字符串/联合类型（7） | LaneSpeedClass、RoadType、FacilityIcon、TrafficSprite、MapDataKey、DefDataKey、MapItem |
| key/常量（4） | MAP_DATA_KEYS（25）、DEF_DATA_KEYS（10）、MAP_DATA_JSON_RULES、TRAFFIC_SPRITES |
| 共享包装/别名（7） | WithToken、WithPath、ElevationSample、DlcGuard、ParserMapData、ParserDefData、MapDataSubset/DefDataSubset |
| def 侧（18） | CityArea、City、SpeedLimitEntry、Country、Company、Cargo、FerryConnection、Ferry、FerryItem、MileageTarget、RoadLook、SignDescription、ModelDescription、Route、Achievement、PrefabDescription + 子结构（PrefabDescNode/NavCurve/PrefabNavNode/PrefabSignNode/PrefabSemaphoreNode/RoadMapPoint/PolygonMapPoint/MapPoint） |
| 地图 item（15） | Node、Road、Prefab、CompanyItem、Model、Sign、Trigger、Cutscene、MapArea、MapOverlay、Building、Curve、Terrain、TrajectoryItem、MapItem 联合 |
| POI（4） | BasePoi、FacilityPoi、RoadPoi、LabeledPoi、Poi |
| traffic/exit（4） | TrafficSprite、TrafficProperties、ExitProperties、TRAFFIC_SPRITES |
| 容器/映射（10） | DefData、MapData、MapDataElementTypes、DefDataElementTypes、MapDataElement、DefDataElement、MapDataSubset、DefDataSubset、ParserMapData、ParserDefData |

（详细字段见 §4；枚举值表见 §4.3。）

## 3. 类型 ↔ REQ ↔ P1 测试 ↔ P3 契约测试 矩阵

| 类型组 | 权威 REQ | 消费 REQ | P1 测试证据（WP4/WP5/WP7） | P3 契约测试建议 |
|---|---|---|---|---|
| JsonValue/MapDataKey/DefDataKey/MAP_DATA_KEYS/DEF_DATA_KEYS/JSON 规则 | REQ-PARSER OUT-001/002/003 | REQ-MAP-021/023；REQ-GEN-008/013 | WP4 T20/T21/T08；WP5 index.test.ts | TBD-MAPDATA-001a（key 25/10 与顺序）、001b（bigint hex/undefined 省略/缩进） |
| Node/Road/Prefab/CompanyItem | REQ-PARSER OUT-004/013/014 | REQ-MAP-003/006；REQ-NAV-006 | WP4 T08/T14；WP5 graph-synthetic/graph-real | TBD-MAPDATA-002a..d（字段/类型/uid hex/可选 true 语义） |
| City/CityArea/Country/SpeedLimitEntry/Company | REQ-PARSER OUT-005/006/007 | REQ-MAP-003/008/009/024 | WP4 T07/T08 | TBD-MAPDATA-003a..e（areas/timeZone/secondary/speedLimits/population 默认 0） |
| Cargo/Ferry/FerryConnection/FerryItem/MileageTarget | REQ-PARSER OUT-008/009/012 | REQ-MAP-007；REQ-NAV | WP4 T07/T08 | TBD-MAPDATA-004a..e（本地化/连接过滤/distance 单位待定） |
| RoadLook/ModelDescription/SignDescription/PrefabDescription 子结构 | REQ-PARSER OUT-019/020/021 | REQ-MAP-005；REQ-NAV-020 | WP4 T07/T10 | TBD-MAPDATA-005a..d（lane 默认[]/semaphore 枚举/替代路径） |
| Achievement（8 变体）/Route | REQ-PARSER OUT-010/011 | REQ-MAP-013/014 | WP4 T07 | TBD-MAPDATA-006a..h（每变体字段组合/空数组合法） |
| MapArea/MapOverlay/Building/Curve/Terrain/TrajectoryItem/Trigger/Sign/Model/Cutscene | REQ-PARSER OUT-015/016/017 | REQ-MAP-003/004/005/011/012 | WP4 T08/T14；WP5 geo-json-map-synthetic | TBD-MAPDATA-007a..j（type 判别/颜色枚举/内部 Terrain 不输出） |
| POI（Base/Facility/Road/Labeled/Poi） | REQ-PARSER OUT-018/ASM-006..012 | REQ-MAP-010 | WP4 T08；WP5 geo-json-map-synthetic（poi features） | TBD-MAPDATA-008a..e（icon/secret/fromItemType/label 空串） |
| TrafficProperties/ExitProperties/TRAFFIC_SPRITES | REQ-MAP-011/012 | REQ-MAP-031（tile layer） | WP5 geo-json-map-synthetic.test.ts（traffic/exit） | TBD-MAPDATA-009a..c（sprite 枚举/exit dlcGuard 后补） |
| DefData/MapData/元素类型映射/子集/别名 | REQ-PARSER OUT-001/002/022/023 | REQ-MAP-021/023；REQ-GEN-008/013；REQ-NAV-047 | WP4 T08/T20/T21；WP7 bootstrap/harness | TBD-MAPDATA-010a..d（容器 key 完整性/MapDataElement 类型级/子集别名） |

P1 测试口径：
- WP4（parser）：26 文件/135 tests，parser gate 17/17（commit 2c387fd）；T07/T08/T10/T14/T20/T21 为主要数据断言。
- WP5（generator）：命令/GeoJSON/graph 测试消费 parser JSON；数据字段以本文件为准（WP5 内部 §3 声明将迁移）。
- WP7（server）：启动加载 parser JSON（MappedDataLoader/MapFileSource）；字段消费契约参考 REQ-MAP-021/023。
- 详细 P1 别名见 04-requirements/TRACEABILITY-PARSER.md §4（T01..T26）与 INTERFACE-MAP-PARSER.md §4。
## 4. 类型字段表（每类型：字段/类型/可空/单位·JSON·来源）

> 说明：字段表由 map-data.ts 声明自动抽取（字段类型为 TS 形式；“可空”列 Y = 该字段在 JSON 中可缺失/可选；备注列为源码注释中的 @units/@json/@internal 或字段语义）。类型别名/联合（Achievement、Poi、MapItem、LaneSpeedClass 等）在 §4.2 单列。

### 4.1 interface 字段表

#### CityArea

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.City; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| token | string; | N | — |
| hidden | boolean; | N | — |
| width | number; | N | — |
| height | number; | N | — |

#### City

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| token | string; | N | — |
| name | string; | N | — |
| nameLocalized | string; | Y | — |
| countryToken | string; | N | — |
| population | number; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| areas | readonly CityArea[]; | N | — |
| dlcGuard | DlcGuardValue; | N | — |

#### SpeedLimitEntry

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| limit | number; | N | — |
| urbanLimit | number; | N | — |
| maxLimit | number; | N | — |

#### Country

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| token | string; | N | — |
| name | string; | N | — |
| nameLocalized | string; | Y | — |
| id | number; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| code | string; | N | — |
| fuelPrice | number; | N | — |
| timeZone | number; | N | — |
| timeZoneName | string; | N | — |
| secondaryTimeZones | readonly { readonly extent: readonly [number, number, number, number]; readonly timeZone: … | N | — |
| truckSpeedLimits | Readonly<Partial<Record<LaneSpeedClass, SpeedLimitEntry>>>; | N | — |

#### Company

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| token | string; | N | — |
| name | string; | N | — |
| cityTokens | readonly string[]; | N | — |
| cargoInTokens | readonly string[]; | N | — |
| cargoOutTokens | readonly string[]; | N | — |
| dlcGuard | DlcGuardValue; | N | — |

#### Cargo

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| token | string; | N | — |
| name | string; | N | — |
| nameLocalized | string; | Y | — |
| fragility | number; | N | — |
| volume | number; | N | — |
| mass | number; | N | — |
| unitRewardPerKm | number; | N | — |
| unitLoadTime | number; | N | — |
| bodyTypes | readonly string[]; | N | — |
| overweight | true; | Y | — |
| valuable | true; | Y | — |
| group | readonly string[]; | Y | — |
| dlcGuard | DlcGuardValue; | N | — |

#### FerryConnection

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| token | string; | N | — |
| name | string; | N | — |
| nameLocalized | string; | Y | — |
| nodeUid | NodeUid; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| price | number; | N | — |
| time | number; | N | — |
| distance | number; | N | 单位未确认（REQ-BUG-CLEANUP-012 / G-17）；P5 校准，本契约暂不强制。 |
| intermediatePoints | readonly { readonly x: number; readonly y: number; readonly rotation: Radians; }[]; | N | — |
| dlcGuard | DlcGuardValue; | N | — |

#### Ferry

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| token | string; | N | — |
| train | boolean; | N | — |
| name | string; | N | — |
| nameLocalized | string; | Y | — |
| nodeUid | NodeUid; | N | — |
| prefabUid | ItemUid; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| connections | readonly FerryConnection[]; | N | — |
| dlcGuard | DlcGuardValue; | N | — |

#### MileageTarget

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| token | string; | N | — |
| editorName | string; | N | — |
| defaultName | string; | N | — |
| nameVariants | readonly string[]; | N | — |
| distanceOffset | number; | N | — |
| nodeUid | NodeUid; | Y | — |
| x | number; | Y | — |
| y | number; | Y | — |
| searchRadius | number; | Y | — |

#### RoadLook

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| token | string; | N | — |
| name | string; | Y | — |
| lanesLeft | readonly string[]; | N | — |
| lanesRight | readonly string[]; | N | — |
| offset | number; | Y | — |
| laneOffset | number; | Y | — |
| shoulderSpaceLeft | number; | Y | — |
| shoulderSpaceRight | number; | Y | — |

#### SignDescription

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| name | string; | N | — |
| modelDesc | string; | N | — |
| category | string; | N | — |
| editable | boolean; | N | — |

#### ModelDescription

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| center | { readonly x: number; readonly y: number }; | N | — |
| start | { readonly x: number; readonly y: number }; | N | — |
| end | { readonly x: number; readonly y: number }; | N | — |
| height | number; | N | — |

#### Route

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| token | string; | N | — |
| fromCity | string; | N | — |
| toCity | string; | N | — |
| cargoTokens | readonly string[]; | N | — |

#### PrefabDescNode

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| x | number; | N | — |
| y | number; | N | — |
| z | number; | N | — |
| rotation | Radians; | N | — |
| rotationDir | readonly [number, number, number]; | N | — |
| inputLanes | readonly number[]; | N | — |
| outputLanes | readonly number[]; | N | — |

#### NavCurve

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| navNodeIndex | number; | N | — |
| start | Readonly<{ x: number; y: number; z: number; rotation: Radians; rotationQuat: readonly [num… | N | — |
| end | Readonly<{ x: number; y: number; z: number; rotation: Radians; rotationQuat: readonly [num… | N | — |
| nextLines | readonly number[]; | N | — |
| prevLines | readonly number[]; | N | — |
| semaphoreId | number; | Y | — |
| trafficRule | string; | Y | — |

#### PrefabNavNode

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| type | 'physical' / 'ai'; | N | — |
| endIndex | number; | N | — |
| connections | readonly { readonly targetNavNodeIndex: number; readonly curveIndices: readonly number[]; … | N | — |

#### PrefabSignNode

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| x | number; | N | — |
| y | number; | N | — |
| z | number; | N | — |
| rotation | Radians; | N | — |
| rotationQuat | readonly [number, number, number, number]; | N | — |
| model | string; | N | — |
| part | string; | N | — |

#### PrefabSemaphoreNode

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| x | number; | N | — |
| y | number; | N | — |
| z | number; | N | — |
| rotation | Radians; | N | — |
| rotationQuat | readonly [number, number, number, number]; | N | — |
| type | TrafficSemaphoreType; | N | — |
| intervals | readonly number[]; | N | — |
| cycle | number; | N | — |
| profile | string; | N | — |

#### RoadMapPoint

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| type | 'road'; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| neighbors | readonly number[]; | N | — |
| lanesLeft | number / 'auto'; | N | — |
| lanesRight | number / 'auto'; | N | — |
| offset | number; | N | — |
| navNode | { readonly node0: number; readonly node1: number; readonly node2: number; readonly node3: … | N | — |
| navFlags | { readonly isStart: boolean; readonly isBase: boolean; readonly isExit: boolean; }; | N | — |

#### PolygonMapPoint

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| type | 'polygon'; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| neighbors | readonly number[]; | N | — |
| color | MapAreaColor; | N | — |
| roadOver | boolean; | N | — |

#### PrefabDescription

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| nodes | readonly PrefabDescNode[]; | N | — |
| mapPoints | readonly MapPoint[]; | N | — |
| spawnPoints | readonly { readonly x: number; readonly y: number; readonly type: SpawnPointType }[]; | N | — |
| triggerPoints | readonly { readonly x: number; readonly y: number; readonly action: string }[]; | N | — |
| navCurves | readonly NavCurve[]; | N | — |
| navNodes | readonly PrefabNavNode[]; | N | — |
| signs | readonly PrefabSignNode[]; | N | — |
| semaphores | readonly PrefabSemaphoreNode[]; | N | — |

#### Node

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | NodeUid; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| z | number; | N | 高度（米；sector Y /256）。 |
| rotation | Radians; | N | 偏航角（弧度；由四元数计算）。 |
| rotationQuat | readonly [number, number, number, number]; | N | — |
| forwardItemUid | NodeUid; | N | — |
| backwardItemUid | NodeUid; | N | — |
| forwardCountryId | number; | N | — |
| backwardCountryId | number; | N | — |

#### Road

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Road; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| dlcGuard | DlcGuardValue; | N | — |
| hidden | true; | Y | — |
| secret | true; | Y | — |
| roadLookToken | string; | N | — |
| startNodeUid | NodeUid; | N | — |
| endNodeUid | NodeUid; | N | — |
| length | number; | N | 道路长度（游戏米）。 |
| maybeDivided | true; | Y | — |

#### Prefab

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Prefab; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| dlcGuard | DlcGuardValue; | N | — |
| hidden | true; | Y | — |
| secret | true; | Y | — |
| tunnel | true; | Y | — |
| customSemaphores | boolean; | Y | — |
| showSemaphores | boolean; | Y | — |
| token | string; | N | — |
| nodeUids | readonly NodeUid[]; | N | — |
| originNodeIndex | number; | N | — |
| ferryLinkUid | NodeUid; | Y | — |

#### CompanyItem

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Company; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| token | string; | N | — |
| cityToken | string; | N | — |
| prefabUid | ItemUid; | N | — |
| nodeUid | NodeUid; | N | — |

#### Model

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Model; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| token | string; | N | — |
| nodeUid | NodeUid; | N | — |
| scale | Readonly<{ x: number; y: number; z: number }>; | N | — |

#### Sign

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Sign; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| token | string; | N | — |
| nodeUid | NodeUid; | N | — |
| textItems | readonly string[]; | N | — |

#### Trigger

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Trigger; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| dlcGuard | DlcGuardValue; | N | — |
| secret | true; | Y | — |
| actions | readonly (readonly [string, readonly string[]])[]; | N | — |
| nodeUids | readonly NodeUid[]; | N | — |

#### Cutscene

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Cutscene; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| dlcGuard | DlcGuardValue; | N | — |
| secret | true; | Y | — |
| flags | number; | N | — |
| tags | readonly string[]; | N | — |
| nodeUid | NodeUid; | N | — |
| actionStringParams | readonly string[]; | N | — |

#### MapArea

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.MapArea; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| dlcGuard | DlcGuardValue; | N | — |
| secret | true; | Y | — |
| drawOver | boolean; | Y | — |
| nodeUids | readonly NodeUid[]; | N | — |
| color | MapAreaColor; | N | — |

#### MapOverlay

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.MapOverlay; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| dlcGuard | DlcGuardValue; | N | — |
| secret | true; | Y | — |
| overlayType | MapOverlayType; | N | — |
| token | string; | N | — |
| nodeUid | NodeUid; | N | — |

#### Building

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Building; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| scheme | string; | Y | — |
| startNodeUid | NodeUid; | N | — |
| endNodeUid | NodeUid; | N | — |

#### Curve

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Curve; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| subcurves | readonly { readonly model: string; readonly look: string; readonly numBuildings: number; }… | N | — |
| startNodeUid | NodeUid; | N | — |
| endNodeUid | NodeUid; | N | — |

#### Terrain

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.Terrain; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| nodeUids | readonly NodeUid[]; | N | — |

#### TrajectoryItem

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| uid | ItemUid; | N | — |
| type | ItemType.TrajectoryItem; | N | — |
| x | number; | N | — |
| y | number; | N | — |
| nodeUids | readonly NodeUid[]; | N | — |
| checkpoints | readonly { readonly route: string; readonly checkpoint: string }[]; | N | — |

#### BasePoi

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| x | number; | N | — |
| y | number; | N | — |
| icon | FacilityIcon / string; | N | — |
| secret | boolean; | Y | — |

#### TrafficProperties

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| type | 'traffic'; | N | — |
| sprite | TrafficSprite; | N | — |
| dlcGuard | DlcGuardValue; | N | — |
| secret | boolean; | N | — |

#### ExitProperties

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| type | 'exit'; | N | — |
| name | string; | N | — |
| dlcGuard | DlcGuardValue; | Y | — |

#### DefData

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| countries | readonly Country[]; | N | — |
| companyDefs | readonly Company[]; | N | — |
| roadLooks | readonly WithToken<RoadLook>[]; | N | — |
| prefabDescriptions | readonly WithToken<WithPath<PrefabDescription>>[]; | N | — |
| modelDescriptions | readonly WithToken<ModelDescription>[]; | N | — |
| signDescriptions | readonly WithToken<SignDescription>[]; | N | — |
| achievements | readonly WithToken<Achievement>[]; | N | — |
| routes | readonly WithToken<Route>[]; | N | — |
| mileageTargets | readonly MileageTarget[]; | N | — |
| cargoes | readonly Cargo[]; | N | — |

#### MapDataElementTypes

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| nodes | Node; | N | — |
| elevation | ElevationSample; | N | — |
| roads | Road; | N | — |
| ferries | Ferry; | N | — |
| prefabs | Prefab; | N | — |
| companies | CompanyItem; | N | — |
| models | Model; | N | — |
| mapAreas | MapArea; | N | — |
| pois | Poi; | N | — |
| dividers | Building / Curve; | N | — |
| trajectories | TrajectoryItem; | N | — |
| triggers | Trigger; | N | — |
| signs | Sign; | N | — |
| cutscenes | Cutscene; | N | — |
| cities | City; | N | — |
| countries | Country; | N | — |
| companyDefs | Company; | N | — |
| roadLooks | WithToken<RoadLook>; | N | — |
| prefabDescriptions | WithToken<WithPath<PrefabDescription>>; | N | — |
| modelDescriptions | WithToken<ModelDescription>; | N | — |
| signDescriptions | WithToken<SignDescription>; | N | — |
| achievements | WithToken<Achievement>; | N | — |
| routes | WithToken<Route>; | N | — |
| mileageTargets | MileageTarget; | N | — |
| cargoes | Cargo; | N | — |

#### DefDataElementTypes

| 字段 | 类型 | 可空 | 单位/JSON/说明 |
|---|---|---|---|
| countries | Country; | N | — |
| companyDefs | Company; | N | — |
| roadLooks | WithToken<RoadLook>; | N | — |
| prefabDescriptions | WithToken<WithPath<PrefabDescription>>; | N | — |
| modelDescriptions | WithToken<ModelDescription>; | N | — |
| signDescriptions | WithToken<SignDescription>; | N | — |
| achievements | WithToken<Achievement>; | N | — |
| routes | WithToken<Route>; | N | — |
| mileageTargets | MileageTarget; | N | — |
| cargoes | Cargo; | N | — |

### 4.2 联合/别名类型（无固定字段表）

| 类型 | 定义摘要 | REQ |
|---|---|---|
| JsonValue | 语言中立 JSON（bigint 内存值） | REQ-PARSER OUT-001/003/022 |
| LaneSpeedClass | localRoad/dividedRoad/expressway/motorway/freeway/slowRoad | REQ-PARSER OUT-001/003/022 |
| RoadType | freeway/divided/local/train/tram/no_vehicles/unknown（由 road look 推断，非存储字段） | REQ-PARSER OUT-001/003/022 |
| FacilityIcon | 7 个设施图标（REQ-MAP §3.6） | REQ-PARSER OUT-001/003/022 |
| WithToken | T & {token}（DefData 数组元素包装） | REQ-PARSER OUT-001/003/022 |
| WithPath | T & {path}（prefab/model 描述包装） | REQ-PARSER OUT-001/003/022 |
| Achievement | 8 变体：visitCityData / deliveryLogData / delivery / eachCompanyData / deliverCargoData / triggerData / eachDeliveryPoint / ferryData / limitData | REQ-PARSER OUT-010/018 |
| MapPoint | RoadMapPoint | PolygonMapPoint（PPD mapPoints 元素） | REQ-PARSER OUT-001/003/022 |
| MapItem | 15 类 sector item 联合（Terrain 不输出） | REQ-PARSER OUT-001/003/022 |
| Poi | FacilityPoi（spawn/parking） | RoadPoi（road 图标） | LabeledPoi（landmark/viewpoint/company/ferry/train） | REQ-PARSER OUT-010/018 |
| TrafficSprite | roadwork | railcrossing | REQ-PARSER OUT-001/003/022 |
| ElevationSample | [x,y,z]（game meters，四舍五入整数） | REQ-PARSER OUT-001/003/022 |
| MapDataElement | MapDataKey→元素类型 | REQ-PARSER OUT-001/003/022 |
| DefDataElement | DefDataKey→元素类型 | REQ-PARSER OUT-001/003/022 |
| MapDataSubset | Pick<MapData, K>（generator 窄视图） | REQ-PARSER OUT-001/003/022 |
| DefDataSubset | Pick<DefData, K> | REQ-PARSER OUT-001/003/022 |
| DlcGuard | 兼容别名 = DlcGuardValue | REQ-PARSER OUT-001/003/022 |
| ParserMapData | 兼容别名 = MapData（parser.ts 迁移用） | REQ-PARSER OUT-001/003/022 |
| ParserDefData | 兼容别名 = DefData | REQ-PARSER OUT-001/003/022 |

### 4.3 枚举（值表，P3 契约测试必须逐值断言）

| 枚举 | 值 | REQ |
|---|---|---|
| ItemType | Terrain=1, Building=2, Road=3, Prefab=4, Model=5, Company=6, Service=7, CutPlane=8, Mover=9, NoWeather=11, City=12, Hinge=13, MapOverlay=18, Ferry=19, Sound=21, Garage=22, CameraPoint=23, Trigger=34, FuelPump=35, Sign=36, BusStop=37, TrafficRule=38, BezierPatch=39, Compound=40, TrajectoryItem=41, MapArea=42, FarModel=43, Curve=44, CameraPath=45, Cutscene=46, Hookup=47, VisibilityArea=48, Gate=49 | REQ-PARSER §附录 A/C；REQ-MAP §3.6 |
| MapAreaColor | Road=0, Light=1, Dark=2, Green=3, NavRed=4, NavGreen=5, NavBlue=6, NavYellow=7, NavPurple=8 | REQ-PARSER §附录 A/C；REQ-MAP §3.6 |
| MapOverlayType | Road=0, Parking=1, Landmark=4 | REQ-PARSER §附录 A/C；REQ-MAP §3.6 |
| SpawnPointType | None=0 … LongTrailerPos=25（26 值；见 map-data.ts） | REQ-PARSER §附录 A/C；REQ-MAP §3.6 |
| TrafficSemaphoreType | Profile=0 … BarrierAutomatic=10（11 值；见 map-data.ts） | REQ-PARSER §附录 A/C；REQ-MAP §3.6 |
## 5. 与 parser/navigation/map/generator 的重叠分析（自动扫描）

> 扫描口径：对 map-data.ts 的每个 interface/type/enum 名，在 4 个接口文件中查找同名 export 声明（自动生成，2026-12-03）。
> 结果：本文件 88 个数据类型中，与 parser.ts 重叠 69、navigation.ts 27、map.ts 3、generator.ts 52。

| 类型 | parser.ts | navigation.ts | map.ts | generator.ts | 处理结论 |
|---|---|---|---|---|---|
| JsonPrimitive | 有 | — | 有 | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| JsonValue | 有 | — | 有 | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| JsonObject | 有 | — | 有 | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MapKind | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Token | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| ItemUid | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| NodeUid | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| DlcGuardValue | 有 | 有 | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| UnitHeading | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Radians | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Degrees | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| GameMeters | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MapMeters | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| ItemType | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MapAreaColor | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MapOverlayType | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| SpawnPointType | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| TrafficSemaphoreType | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| LaneSpeedClass | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| RoadType | — | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| FacilityIcon | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MapDataKey | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| DefDataKey | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| WithToken | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| WithPath | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| CityArea | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| City | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| SpeedLimitEntry | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Country | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Company | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Cargo | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| FerryConnection | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Ferry | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| FerryItem | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MileageTarget | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| RoadLook | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| SignDescription | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| ModelDescription | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Route | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Achievement | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| PrefabDescNode | 有 | 有 | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| NavCurve | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| PrefabNavNode | 有 | 有 | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| PrefabSignNode | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| PrefabSemaphoreNode | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| RoadMapPoint | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| PolygonMapPoint | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MapPoint | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| PrefabDescription | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Node | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Road | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Prefab | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| CompanyItem | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Model | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Sign | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Trigger | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Cutscene | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MapArea | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MapOverlay | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Building | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Curve | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Terrain | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| TrajectoryItem | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| BasePoi | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| FacilityPoi | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| RoadPoi | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| LabeledPoi | 有 | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| Poi | 有 | 有 | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| MapData | — | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| DlcGuard | — | — | — | 有 | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| ParserMapData | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
| ParserDefData | 有 | — | — | — | 本文件权威；各消费方改为 re-export（迁移清单 §5） |
### 5.2 字段级冲突决议（历史声明 vs 真实输出）

| 类型/字段 | 历史声明（parser/navigation/map/generator） | 真实输出/本文件裁决 | 决议依据 | 迁移影响 |
|---|---|---|---|---|
| ItemType 值域 | navigation.ts 仅 13 个值（Terrain..MapArea）；generator.ts 子集 | **33 值全表（1..49）** | REQ-PARSER 附录 A；libs/map/constants.ts:426-455 | 消费方按需窄化；不得删值（P3 逐值断言） |
| Cargo 字段 | generator.ts 仅 token/name/nameLocalized | **12 字段完整**（fragility/volume/mass/unitRewardPerKm/unitLoadTime/bodyTypes/overweight/valuable/group/dlcGuard） | REQ-PARSER OUT-008 | generator 若只需 3 字段可自定义窄视图；MapData 契约为完整版 |
| Country 字段 | navigation.ts 缺 nameLocalized/fuelPrice/truckSpeedLimits 部分 | **完整 11 字段** | REQ-PARSER OUT-006 | 消费方从完整类型 Pick |
| City.areas | navigation.ts 为 unknown[] | **CityArea[]（uid/type/token/hidden/width/height）** | REQ-PARSER OUT-005 | 消费方取 CityArea 字段 |
| PrefabDescription 子结构 | navigation.ts 只声明 nodes/mapPoints/navCurves/navNodes | **完整 8 子数组**（+spawnPoints/triggerPoints/signs/semaphores） | REQ-PARSER OUT-020 | navigation 可 Pick 需要的子集 |
| RoadLook.name | REQ-PARSER 类型未列但运行期存在（CLEANUP-016） | **name?: string 显式可选** | REQ-PARSER OUT-019/ CLEANUP-016 | 消费方不得假定必有 name（def 输出有 name，MapData roadLooks 亦含） |
| MapData key 数 | parser.ts 25；generator.ts 15（子集）；navigation MapDataKey 13 | **25（MAP_DATA_KEYS）**，generator 用 MapDataSubset 窄化 | REQ-PARSER OUT-001；REQ-GEN-008 | generator 的 MapData 声明迁移为子集别名 |
| MapDataKey 值域 | navigation.ts 13 值；generator.ts 15 值 | **25 值全表** | REQ-PARSER OUT-001 | 消费方如需要可定义子集 union，但读取契约以 25 为准 |
| DlcGuard 命名 | generator/navigation 旧名 DlcGuard；本文件 DlcGuardValue 为主 | **主名 DlcGuardValue；提供 DlcGuard 兼容别名** | REQ-MAP §3.6；ADR-009 | 迁移时统一使用 DlcGuardValue（别名仅过渡） |
| Achievement/Route 变体 | generator.ts 仅少量字段/简化类型 | **Achievement 8 变体完整；Route 4 字段** | REQ-PARSER OUT-010/011 | generator 的子集类型改为引用完整类型 |
| Poi 形状 | navigation.ts 单一接口；map.ts Feature properties 自定义 | **Poi = FacilityPoi/RoadPoi/LabeledPoi**；properties 用本文件 | REQ-PARSER OUT-018；REQ-MAP-010 | map.ts PoiFeature properties 迁移引用 |
| traffic/exit 属性 | map.ts 内联 Readonly<{...}> | **TrafficProperties/ExitProperties** | REQ-MAP-011/012；ADR-009 | map.ts Feature.properties 改为引用 |
| MapData/DefData 容器 | parser.ts ParserMapData/ParserDefData；generator.ts MapData（15 key） | **MapData/DefData + 兼容别名** | REQ-PARSER OUT-001/002 | parser.ts 改为 re-export；generator 用子集 |
| Terrain | 无输出类型声明（仅内部） | **Terrain 标记 @internal，不在 MapData 数组中** | REQ-PARSER OUT-027 | 消费方不得读取 Terrain JSON |
| Node.rotationQuat | 各文件均有，但类型简写 | **[number,number,number,number]** | REQ-PARSER OUT-004；libs/map/types.ts | 统一四元数顺序 [w,x,y,z]（GLOSSARY §3） |
| elevation 元素 | parser.ts 数组元组；REQ-MAP 无独立类型 | **ElevationSample [x,y,z] 整数米** | REQ-PARSER OUT-022 | 消费方按元组读取 |
| dividers 元素 | parser/navigation 各自声明 | **(Building|Curve)[]** | REQ-PARSER OUT-023/016 | 消费方按 type 判别 |

## 6. 迁移执行清单（本文件不执行；各 owner 后续 task）

| # | 文件 | 当前重复声明 | 迁移动作 | 验收 | 风险/备注 |
|---|---|---|---|---|---|
| 1 | 05-interfaces/parser.ts | §12 全量 producer 类型（Node/Road/.../ParserMapData/ParserDefData + 枚举） | 删除 §12 数据声明，改为 re-export map-data（export type ... from './map-data'）；ParserMapData/ParserDefData 别名保留 | INTERFACE-MAP-PARSER Q-IF-01 已“已定稿”；tsc 通过；P1 测试不受影响（接口文件无运行时） | parser.ts 仍声明 SII/Hashfs 等自有类型，不要误删 |
| 2 | 05-interfaces/navigation.ts | §4 Node/Road/Prefab/PrefabDescription/Poi/Ferry/... 消费视图 | re-export map-data 类型；保留 MapDataLoader/MappedDataForKeys/ProcessedSearchData 等服务/索引类型 | tsc + INTERFACE-MAP-NAV 更新 | navigation 的消费类型可 Pick 窄化；不得改变 P1/P2 契约 |
| 3 | 05-interfaces/map.ts | §3 ParserJsonFiles/MapFileSource + 部分共享类型；§4 TrafficFeature/ExitFeature properties 内联 | ParserJsonFiles 保留（建议扩展为 25 key 文件名）；共享数据 re-export；Feature.properties 引用 TrafficProperties/ExitProperties | tsc + INTERFACE-MAP-MAP 更新 | ParserJsonFiles 当前仅 13+2 key（server 实际读取子集），扩展到 25 需与 REQ-MAP-021 对齐 |
| 4 | 05-interfaces/generator.ts | §3 Node/Road/Prefab/Cargo/Achievement/MapData 等 13 类型（消费侧） | re-export map-data；MapData 用 MapDataSubset<15 key> 或直接 MapData；Cargo 等用完整类型 | tsc + INTERFACE-MAP-GEN 更新 | generator 的 CLI key 集合（MapDataKeySets）保留在 generator.ts |
| 5 | 05-interfaces/INTERFACE-INDEX.md | 索引未含 map-data.ts | 增加 map-data.ts 条目（88 声明/权威） | 索引与文件一致 | 由 lead/索引 owner 更新 |
| 6 | 04-requirements/REQ-MAP.md / REQ-PARSER.md | 引用 libs/map/types 字段 | P2 评审时补一句“数据 schema 权威 = 05-interfaces/map-data.ts” | 文档一致性 | 不改需求语义 |

迁移执行顺序建议：parser.ts（生产者）→ generator.ts（消费）→ map.ts/navigation.ts（消费）→ 索引；每步单独 tsc 校验，保持 P1 测试绿。

## 7. 校验与统计

| 项 | 值 |
|---|---|
| 编译校验 | npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck map-data.ts → **EXIT 0 / 0 diagnostics**（2026-12-03） |
| map-data.ts 行数 | **995**（task-80 后） |
| 导出声明 | **88 公开符号** = 本地 **79**（47 interface / 23 type / 5 enum / 4 const）+ re-export libs 基础类型 **9** |
| 字段表 | §4 覆盖 42 个 interface（自动抽取）；联合/别名/枚举见 §4.2/§4.3 |
| 重叠分析 | map-data.ts 数据类型与 parser.ts 重叠 **69**、navigation.ts **27**、map.ts **3**、generator.ts **52**（自动扫描；见 §5 表） |
| REQ 覆盖 | REQ-PARSER OUT-001..027（27/27）+ 相关 DEF/SEC/ASM 数据面；REQ-MAP-003..019/021..025 的共享数据/枚举/属性（traffic/exit 含 011/012） |
| P1 证据 | WP4 26 文件/135 tests（parser gate 17/17，commit 2c387fd）；WP5 generator 测试；WP7 server 启动加载（间接） |
| 迁移状态 | parser.ts 已 re-export（task-39/task-80）；**本文件基础类型 → libs.ts re-export 已执行（task-80）**；navigation.ts/map.ts/generator.ts 仍待各 owner（§6 清单） |
| 本文件行数 | 见 wc（包含 §4 字段表 577 行 + §5 重叠表 72 行） |

### 7.1 C2 重名收敛（task-80）

| 项 | 值 |
|---|---|
| 触发 | interface-gate C2：libs+map-data 8 名（GameMeters/MapMeters/Radians/UnitHeading/MapKind/NodeUid/ItemUid/MapDataKey） |
| 处理 | 基础类型权威 = libs.ts（ADR-008；单位术语链 ADR-017）；map-data.ts 改为 `import type` + `export type` re-export（另 Degrees 一并归一）；`MAP_DATA_KEYS` 与 libs `MapDataKey` 集合核对 **25/25 完全一致** |
| 结果 | libs+map-data 组合消除；全仓 C2 **49 名/20 组 → 34 名/16 组**；本地声明 88→79（公开符号仍 88）；tsc 全量 14 接口文件 0 error |
| 保留（不合并，登记理由） | ① JsonPrimitive/JsonValue/JsonObject：本文件 JsonValue 允许 bigint（内存值），与 libs 通用 JSON 语义不同（schema 专用），保留本地声明；② DlcGuard/LaneSpeedClass：与 map-data-appendix.ts 重复（appendix owner 后续收敛，非本任务写作用域）；③ map-data 数据类型与 parser 的其余重叠由 parser.ts re-export（task-39/task-80） |
| 校验 | `npx tsc --noEmit --strict ... 05-interfaces/*.ts` → 0 error；schema 权威声明（字段表/枚举/key/JSON 规则）未变 |

### 7.2 为什么现在只“定稿”而不直接改其他文件

- 任务写作用域仅 3 个文件；其他接口文件归属各自 owner（并行任务已产出），集中改动会与并发任务冲突。
- ADR-009 要求“唯一权威 + re-export”，本文件先把权威声明与迁移清单落定；各 owner 只需机械执行 re-export（低风险、可逐步 tsc 校验）。
- P3 不受阻塞：Go 实现直接照 map-data.ts 生成 struct，无需等待 TS 侧 re-export 完成。

## 8. 风险与未决

| # | 风险/未决 | 影响 | 建议 |
|---|---|---|---|
| R1 | 迁移未执行期间“两套声明”仍存在（parser.ts §12 与 map-data.ts） | 若有人修改 parser.ts §12 而不同步 map-data.ts，会再次漂移 | P2 评审冻结：任何数据字段变更必须先改 map-data.ts；迁移任务执行前在 parser.ts §12 加一行“权威=map-data.ts”提示 |
| R2 | map.ts ParserJsonFiles 仅列 13 key（+graph/roundabouts），与 MapData 25 key 不完全一致 | 新增 key 消费时文件名契约缺位 | REQ-MAP-021 明确 server 读取子集；P2 决定是否扩展 ParserJsonFiles 到 25 key（纯增量） |
| R3 | generator.ts 的 MapData 15-key 子集 vs MapData 25 key | 类型不兼容（结构子集 vs 完整） | 迁移时 generator 用 MapDataSubset<15 key>（本文件已提供），或直接 MapData + 读取时仅取需要的 key |
| R4 | GeoJSON Feature/Geometry 包装仍在 map.ts，properties 引用本文件 | 两处字段漂移 | map.ts owner 迁移时把 TrafficFeature/ExitFeature properties 改为引用；本文件已提供 TrafficProperties/ExitProperties |
| R5 | navigation.ts 的 MappedDataForKeys/MapDataLoader 泛型依赖 MapDataKey 子集 | 迁移后类型约束变化 | navigation 保留自己的 key 子集类型（从 MapDataKey 派生），不改服务签名 |
| R6 | 真实数据未逐字段验证（P5） | 字段可空性/单位可能与真实数据不符（如 FerryConnection.distance 单位 G-17、0 坐标 G-18） | P5 用真实 .scs → parser JSON 与本契约逐字段对照；发现差异回改 map-data.ts 并通知各 consumer |
| R7 | Hashfs/SII 等 parser 内部类型仍大（parser.ts 2367 行） | 不属本任务；parser.ts 迁移后会变小 | 由 parser.ts owner 在 re-export 时同步精简（预计 -600 行） |
| R8 | 字段 JSON 表示（bigint hex/optional/order）只有文档规则，无机器可读 schema | 无法自动校验输出 | P3 用 P1 fixture 做逐字段序列化断言（TBD-MAPDATA-001b）；P2 可选生成 JSON Schema（不强制） |

## 9. 结论

- ADR-009 Q-IF-01 已定稿落地：**map-data.ts（995 行；本地 79 声明 + 9 re-export = 88 公开符号）为 map/parser JSON 数据 schema 唯一权威**，覆盖 25 MapData + 10 DefData 全类型、枚举、容器、key 与 JSON 编码规则，并通过 strict tsc。
- task-80：基础类型（单位/UID/key）按 ADR-008 归 libs.ts 并 re-export；C2 libs+map-data 组合消除（全仓 49→34 名）。
- 重叠处理结论：与 parser.ts 69、navigation.ts 27、map.ts 3、generator.ts 52 个类型重叠；各消费方后续按 §6 迁移清单 re-export，字段冲突按 §5.2 裁决（以真实输出为准）。
- INTERFACE-MAP-PARSER 的 Q-IF-01 已同步更新为“已由 map-data.ts 定稿”；P3 Go 实现可直接以本文件为 struct 生成依据，不阻塞后续任务。
