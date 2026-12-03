# INTERFACE-MAP-GEN — generator 域接口索引与追踪（P2-W2f 草案）

| 项目 | 值 |
|---|---|
| 状态 | 草案（2026-12-03，generator agent；任务 task-25） |
| 接口文件 | `docs/refactor/05-interfaces/generator.ts`（**74.9 KB / 1,534 行 / 124 interfaces + 33 types + 0 enum + 56 declare const**；`import/re-export ./map-data`、`./navigation`、`./libs`、`./map`；无 Node/浏览器专有类型） |
| 迁移状态 | ① **ADR-009（task-55）**：52/52 map/parser JSON 类型 re-export `map-data.ts`；② **gen+nav（task-68）**：9/9 重名 re-export `navigation.ts`；③ **C5+C2 收尾（task-72）**：C5 标注 37 purity/10 units/1 coords → **0/0/0（gate C5 PASS）**；gen 参与 7 个 C2 组（12 重名）清零，gate C2 duplicateNames **55→45**、fileCombos **24→18**；tsc 0 error、C4 105/105 保持 |
| 需求依据 | `docs/refactor/04-requirements/REQ-GEN.md`（**105 REQ**）；产物 schema 引用 REQ-MAP-003..019、输入引用 REQ-PARSER、graph 消费引用 REQ-NAV |
| 测试依据 | `docs/refactor/04-requirements/TRACEABILITY-GEN.md`（P1-WP5 21 文件/~237 用例）；P3 Go 接口符合性测试规划见 §7 |
| 校验 | `cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/generator.ts` → **0 error**（2026-12-03） |
| 规则 | 每个可替换实现面一个 interface；方法必须带 `@req` + `@units`/`@coords` + `@pure` 或 `@stateful`；Go 侧同名 interface 必须能机械翻译（§6） |

## 1. 约定摘要

### 1.1 方法标注（generator.ts 头注释完整版）

| 标注 | 含义（P3/P4 必须遵守） |
|---|---|
| @req REQ-xxx | 方法/类型覆盖的需求；双向追踪依据 |
| @units gameMeters/lngLatDegrees/radians/mph/mps/seconds/pixels/count | 数值单位；Go 参数名建议带单位后缀（distanceM/rotationRad/durationSec） |
| @coords game/lngLat | 坐标系；GeoJSON 输出 lngLat，内部算法 game |
| @pure | 纯函数：同输入同输出、无副作用、可并发 |
| @stateful | 有状态：调用顺序影响结果（Go struct 方法 + 生命周期） |
| @mutates | 修改参数/内部集合（与 @stateful 同现或注明） |
| @async | Go 返回 (T, error) 且首参 context.Context |
| @threadsafe | 可并发；未标注则调用方串行化 |
| @deterministic | 输出仅由输入决定（字节级）；时间/随机/环境不影响产物 |
| @errors | 显式错误条件；其余按「非法输入=error、未找到=零值/空集合」 |
| @owning-req | 该类型/常量权威需求域（REQ-MAP/PARSER/NAV/libs-map），避免重复定义 |

### 1.2 接口组织（19 节：0a/0b/0c/0d + §1-§15）

| 节 | 内容 | 主要 interface/type |
|---|---|---|
| §0a | **共享 map/parser JSON 数据契约（ADR-009 re-export）** | 52 个重叠类型（JsonValue/MapKind/ItemUid/NodeUid/Radians/Degrees/GameMeters/ItemType/MapAreaColor/MapOverlayType/SpawnPointType/TrafficSemaphoreType/LaneSpeedClass/RoadType/FacilityIcon/MapDataKey/WithToken/WithPath/City*/Country/Cargo/Ferry*/MileageTarget/RoadLook/Sign*/Model*/Route/Achievement/NavCurve/MapPoint*/PrefabDescription/Node/Road/Prefab/CompanyItem/Model/Sign/Trigger/Cutscene/MapArea/Building/Curve/TrajectoryItem/LabeledPoi/Poi/MapData/DlcGuard）+ `MapDataSubset` + 改名别名 `CompanyDef`(←Company)、`ElevationPoint`(←ElevationSample) |
| §0b | 单位/坐标/标量别名（generator 独有） | GameXY、GamePoint、MilesPerHour、MetersPerSecond、Pixels |
| §0c | **共享 graph/roundabouts 产物契约（re-export navigation）** | Direction、Neighbor、Neighbors、ServiceArea、GraphData、RoundaboutExit、RoundaboutDesc（权威 navigation.ts）、DlcGuardCatalog（re-export）+ MPH_TO_MPS（值 re-export） |
| §0d | **共享基础/宿主/地图视图契约（re-export libs/map；改名窄视图）** | libs re-export：FileSource、FocusOptions、ForceSecretOverride、MappedData、LngLat、Seconds(=RealSeconds)、GeoJsonFeatureCollection；map re-export：SPRITE_PIXEL_RATIO（值）、MapGeoJsonConverter、GeneratorExitCode；改名窄视图：GeneratorFileSystemPort、GeneratorProcessRunner、GeneratorGeoJsonFeatureCollection |
| §1 | 枚举/字面量（generator 独有；共享枚举见 §0a/§0c/§0d） | MapOutputType、DebugType、TurningDirection、CliErrorKind、DryRunPolicy、CommandName |
| §2 | 契约常量（MPH_TO_MPS 已移至 §0c re-export） | SECTOR_SIZE/FOCUS_*/GEOJSON_DECIMAL_POINTS/GRAPH_DISTANCE_DECIMALS/ETS2_KMH_TO_MPH/ROUNDABOUT_*/COMPOSITE_*/LANE_WIDTH/SPRITE_*/LAMAR_*/OUTPUT_NAMES |
| §3 | generator 特有数据视图 | PrefabDescriptionWithMeta、DividerItem（MappedData 已移至 §0d re-export libs；parser JSON 类型见 §0a） |
| §4 | 输入加载（FileSource/FocusOptions/ForceSecretOverride/MappedData 来自 §0d libs re-export） | MappedDataLoader、ParserJsonReader、HexCodec、LoadOptions |
| §5 | 序列化/端口 | OutputWriter、SerializationPolicy、GeneratorFileSystemPort、GeneratorProcessRunner、LogSink、ProgressSink、GeoJsonFeature/GeneratorGeoJsonFeatureCollection、RoundaboutsData（JsonValue 来自 §0a；Neighbor/Neighbors/ServiceArea/GraphData/RoundaboutDesc 来自 §0c） |
| §6 | CLI | GeneratorCli、Command<A>、CliContext、12 个 *CommandArgs、CommandArgs、ParseResult、RunResult、CliError、ResourceProvider |
| §7 | 图构建 | GraphBuilder、PreprocessedGraphInput、PointIndex、NeighborResolver、FerryEdgeBuilder、GraphPostProcessor、GraphValidator、ServiceAreaBuilder、GraphBuildInput/Result/Warnings |
| §8 | GeoJSON 装配 | MapGeoJsonConverter（map.ts 权威 re-export）、AchievementsConverter、ContoursConverter、FootprintsConverter、PrefabCurvesConverter、ExtraLabelsEngine、SearchGeoJsonConverter、Ets2VillagesConverter、DataSubsetWriter、GeoJsonAssembler + 全部 FeatureProperties/Label/LabelMeta/SearchSpatialIndices/MapDataKeySets |
| §9 | roundabouts | RoundaboutAnalyzer、RoundaboutScoring、CycleFinder、RoundaboutGraphOps、LaneInfoCalculator、PrefabRoundaboutDetector、CompositeRoundaboutDetector、DebugFileSink + 评分/图类型 |
| §10 | spritesheet | SpriteSheetPacker、SpriteImage、SpritePreprocessResult、SpriteLocation、SpriteSheetResult |
| §11 | 共享依赖 | SharedMapLibrary、ToMapPosition、CalculateLaneInfo、CalculateNodeConnections、ToRoadStringsAndPolygons、PrefabLane/PrefabLaneBranch/RoadString/PrefabPolygon/RoadStringsAndPolygons |
| §12 | resources/聚合 | ResourceFileNames、DeterminismContract、GeneratorDomain、GeneratorDomainDeps、GeneratorDomainFactory |
| §13 | 缺陷/清理 | KnownIssues |
| §14 | 补充 | DlcGuardCatalogView（generator 派生视图；DlcGuardCatalog 本身在 §0c re-export）、DlcGuardIndexBuilder、GraphDataReader、RoundaboutsDataReader |
| §15 | 补充 | GraphCheckService、UnrouteableTripSummary、DemoGraphConverter、DemoGraphData/DemoNeighbor/DemoCompany/DemoCompanyDef |

### 1.3 ADR-009 迁移结果（task-55）

> 权威：`map-data.ts`（ADR-009/Q-IF-01，`INTERFACE-MAP-MAPDATA.md`）。generator.ts 不再声明这些类型，改为 `export type { ... } from './map-data'`（枚举用值 re-export）。

| 指标 | 迁移前（W2f） | 迁移后（task-55） |
|---|---|---|
| generator.ts 本地重复的 map/parser JSON 类型 | **52**（INTERFACE-INDEX §3.1 generator 参与项） | **0** |
| 本地声明总数（interface+type+enum） | 229 | **172**（-57：52 重叠 + NavNode/SpeedLimit/UnlabeledPoi 3 派生重复 + CompanyDef/ElevationPoint 2 改名别名） |
| interface / type / enum | 166 / 57 / 6 | **134 / 37 / 1**（+1 re-export 块） |
| 文件行数 / bytes | 1,810 / 92.4 KB | **1,555 / 75.2 KB** |
| 与 map-data.ts 的 import 关系 | 无（自包含） | `import type` 47 类型 + `import` 5 枚举；`export type`/`export` 同名 re-export |

52 项处理分组：

| 组 | 类型 | 处理 |
|---|---|---|
| 原语/单位/枚举（15） | JsonValue、MapKind、ItemUid、NodeUid、Radians、Degrees、GameMeters、ItemType、MapAreaColor、MapOverlayType、SpawnPointType、TrafficSemaphoreType、LaneSpeedClass、RoadType、FacilityIcon | 值/类型 re-export map-data；本文件删除本地声明 |
| key/包裹（3） | MapDataKey、WithToken、WithPath | 类型 re-export（MapDataKey 亦供 §8 MapDataKeySets 使用；`MapDataSubset` 同步 re-export） |
| map item 数据（15） | CityArea/City/Country/Cargo/FerryConnection/Ferry/FerryItem/MileageTarget/RoadLook/SignDescription/ModelDescription/Route/Achievement/NavCurve/Poi（含 LabeledPoi） | 类型 re-export |
| 几何/prefab（6） | RoadMapPoint、PolygonMapPoint、MapPoint、PrefabDescription、MapData | 类型 re-export（PrefabDescriptionWithMeta 仍属 generator 视图） |
| 实体/item（13） | Node、Road、Prefab、CompanyItem、Model、Sign、Trigger、Cutscene、MapArea、Building、Curve、TrajectoryItem、DlcGuard | 类型 re-export |

额外收敛（非 52 项）：`NavNode`→map-data `PrefabNavNode`、`SpeedLimit`→`SpeedLimitEntry`、`UnlabeledPoi`→map-data `Poi` 联合成员；`CompanyDef`→map-data `Company`、`ElevationPoint`→`ElevationSample`（保留 generator 公开名，re-export 别名）。

残余同名处置：Direction 已在 task-68 归 navigation（§1.4）；generator 退出码已在 task-72 改用 map.ts `GeneratorExitCode`（build.ts `ExitCode` 为构建域独立语义，IF-IDX-23）；FileSystemPort/ProcessRunner 等端口与 platform 语义不同，已改名 GeneratorFileSystemPort/GeneratorProcessRunner（§1.5），平台/插件侧重叠由对应域 owner 处理。

### 1.4 gen+nav 9 重名迁移结果（task-68 / IF-IDX-27）

> 判定：graph/roundabouts JSON 产物 schema 与 DLC guard 目录的权威在 `navigation.ts`（导航消费侧定义，REQ-MAP-016..018/REQ-MAP-026/REQ-NAV-002/021/001）；libs/map 无同名权威声明。generator 只消费，本地声明删除并 re-export。

| 名称 | 权威 | 处理 | 备注 |
|---|---|---|---|
| Neighbor、Neighbors、ServiceArea、GraphData | navigation.ts | 类型 re-export（`export type { ... } from './navigation'`） | graph JSON schema；REQ-MAP-016..018/REQ-NAV-002/036 |
| RoundaboutExit、RoundaboutDesc | navigation.ts | 类型 re-export | roundabouts JSON schema；REQ-NAV-021/REQ-MAP |
| Direction | navigation.ts | 类型 re-export | RouteKey/Neighbor 共用线格式；REQ-NAV-001/REQ-MAP-017 |
| MPH_TO_MPS | navigation.ts | **值** re-export（`export { MPH_TO_MPS } from './navigation'`） | graph duration 换算常量；REQ-MAP-017（原 P1 源在 libs/map constants，nav 声明为权威入口） |
| DlcGuardCatalog | navigation.ts | 类型 re-export（数据目录） | REQ-MAP-026；generator 保留派生方法视图 `DlcGuardCatalogView`（selectableGuards/guardToDlcSet，§14） |

| 指标 | 迁移前（task-55 后） | 迁移后（task-68） |
|---|---|---|
| gate C2 duplicateNames / fileCombos | 64 / 25 | **55 / 24**（gen+nav 组清零） |
| generator.ts 本地重复的 gen+nav 名称 | **9** | **0** |
| generator.ts interface / type / enum / declare const | 134 / 37 / 1 / 57 | **128 / 36 / 1 / 57**（-6 interface：Neighbor/Neighbors/ServiceArea/GraphData/RoundaboutExit/RoundaboutDesc；-1 type：Direction；MPH const 转 re-export；DlcGuardCatalog→DlcGuardCatalogView 不增减计数） |
| 文件行数 / bytes | 1,555 / 75,156 | **1,544 / 74,716** |
| @req（gate C4，REQ-GEN） | 105/105 | **105/105**（保持） |

DlcGuardCatalog 说明：navigation 权威为数据目录（map/guards/scsSourceToGuard/allGuards）；generator 原方法式接口改名为 `DlcGuardCatalogView`（仅保留 generator 需要的派生查询：selectableGuards/guardToDlcSet），两者不重名，消费方按需选用。

### 1.5 C5 标注补全 + C2 收尾（task-72）

#### C5 标注补全（gate C5：generator.ts 37 purity / 10 units / 1 coords → 0）

| 缺项 | 补全前 | 补全后 | 处理方式 |
|---|---|---|---|
| 方法缺 `@pure`/`@stateful` | 37 | **0** | 按语义补：纯转换器/图算法/读取器 `@pure`；IO/日志/写盘/外部进程 `@stateful`（LogSink×8、OutputWriter×4、各类 write/read/detect 等） |
| 方法缺 `@units` | 10 | **0** | `@units gameMeters`（roundDistance/compositeScore）、`@units count`（exitCode/边数/decimalPoints/cycle 长度/guard id） |
| 类型缺 `@coords`/`@units` | 1（`ToMapPosition`） | **0** | 补 `@coords game` |

gate C5 全文件复核：**PASS**（13 文件 methods=1089，purityMissing=0 unitsMissing=0 coordsMissing=0）；@req 100% 保持。

#### C2 收尾（gen 参与重名组 7 → 0）

| 名称（原 gen 声明） | 权威/处置 | 方式 |
|---|---|---|
| FileSource、FocusOptions、ForceSecretOverride、MappedData | libs.ts | 类型 re-export（§0d） |
| LngLat | libs.ts | 类型 re-export（§0d） |
| Seconds | libs.ts `RealSeconds` | 别名 re-export `RealSeconds as Seconds`（§0d） |
| GeoJsonFeatureCollection（libs 中立集合） | libs.ts | 公开符号 re-export libs；generator 类型化集合改名 `GeneratorGeoJsonFeatureCollection` |
| SPRITE_PIXEL_RATIO | map.ts | 值 re-export（§0d） |
| MapGeoJsonConverter | map.ts | 类型 re-export（§0d，GeoJSON 装配算法面） |
| ExitCode | map.ts `GeneratorExitCode`（GeneratorCliContract，REQ-MAP-020） | 删除本地枚举，re-export map 权威（§0d） |
| FileSystemPort、ProcessRunner | platform.ts（语义不同：同步宽接口 vs 宿主能力） | 改名窄视图 `GeneratorFileSystemPort`/`GeneratorProcessRunner`（适配器见 platform.ts） |

| 指标 | task-68 后 | task-72 后 | 变化 |
|---|---|---|---|
| generator.ts 参与的重名组 | 7（libs 5、map 2、build 1、libs+web 1、protocol 1、platform+plugin 1、platform 1 = 12 名称） | **0** | -12 名称 / -7 组 |
| gate C2 duplicateNames | 55 | **45** | -10（注：ExitCode→GeneratorExitCode 与 map 既有同名，抵消 1） |
| gate C2 fileCombos | 24 | **18** | -6 |
| generator.ts 本地声明（interface/type/enum） | 128/36/1 | **124/33/0** | -4/-3/-1（重名删除与 re-export） |
| generator.ts 行数 / bytes | 1,544 / 74,716 | **1,534 / 74,874** | +10 行（§0d/端口注释） |

C2 剩余 45 名称 / 18 组均为其它域（libs+map-data 8、parser 相关、navigation+protocol 14、web 等），不在本文件写作用域；本文件 gate 复核列表已无 `generator.ts + ...` 组。

## 2. REQ-GEN 覆盖矩阵（105/105）

> P1 证据口径与 TRACEABILITY-GEN 一致：✅=P1 有直接映射；⚠=仅间接/需 P3 补（6,7,11,32,43,46,50,59,63,67,73,96,99,103,104,105）。P3 列=TBD-IF-GEN-NNN（接口符合性测试计划 ID，§7 分类）。
>
> @req 覆盖：generator **特有**声明（§0b-§15，157 个：124 interfaces + 33 types）经扫描 **100% 带 @req 标注**（0 missing）；gate C4 复核 REQ-GEN 105/105；§0a 的 52 个共享类型不重复标注，其 REQ 覆盖由 `map-data.ts` 标注（REQ-PARSER OUT-* / REQ-MAP §3.6），REQ-GEN 映射见下表接口列（同名 re-export 不改变消费面）。

| REQ | 接口/方法 | P1 证据 | P3 计划 |
|---|---|---|---|
| REQ-GEN-001 | GeneratorCli（commands/parse/run/helpText）、Command<A>、COMMANDS、CommandName | ✅ | TBD-IF-GEN-001 |
| REQ-GEN-002 | CommonArgs、CliContext（untildify/maybeEnsureOutputDir 由 CLI 参数层实现；path-helpers 语义） | ✅ | TBD-IF-GEN-002 |
| REQ-GEN-003 | FocusOptions、FocusArgs | ✅ | TBD-IF-GEN-003 |
| REQ-GEN-004 | SingleMapArgs、MultiMapArgs（12 命令参数类型） | ✅ | TBD-IF-GEN-004 |
| REQ-GEN-005 | DryRunPolicy、DRY_RUN_POLICIES、CommonArgs.dryRun | ✅ | TBD-IF-GEN-005 |
| REQ-GEN-006 | GeneratorExitCode（§0d map re-export）、CliError、CliErrorKind、ParseResult<T>、RunResult | ⚠ | TBD-IF-GEN-006 |
| REQ-GEN-007 | LogSink、ProgressSink | ⚠ | TBD-IF-GEN-007 |
| REQ-GEN-008 | MappedDataLoader.load、FileSource（§0d libs re-export）、ParserJsonReader、MapDataKey、MapDataKeySets | ✅ | TBD-IF-GEN-008 |
| REQ-GEN-009 | HexCodec（decode/encode/decodeJson）、BIGINT_RADIX | ✅ | TBD-IF-GEN-009 |
| REQ-GEN-010 | FocusOptions（§0d libs re-export）、LoadOptions.focus、SECTOR_SIZE/FOCUS_*_PADDING | ✅ | TBD-IF-GEN-010 |
| REQ-GEN-011 | MappedDataLoader.load（派生过滤/引用裁剪）、MappedData | ⚠ | TBD-IF-GEN-011 |
| REQ-GEN-012 | ForceSecretOverride（§0d libs re-export）、LoadOptions.dataOverridesPath | ✅ | TBD-IF-GEN-012 |
| REQ-GEN-013 | MapData（§0a）、MappedData（§0d libs re-export） | ✅ | TBD-IF-GEN-013 |
| REQ-GEN-014 | OutputWriter.writeFeatureCollection、OutputNames.*Filename、GeoJsonFeature/GeneratorGeoJsonFeatureCollection（+GeoJsonFeatureCollection §0d libs re-export） | ✅ | TBD-IF-GEN-014 |
| REQ-GEN-015 | OutputWriter.writeGraphFile/writeRoundaboutsFile/writeArrayFile、SerializationPolicy.roundDistance/toJsonValue、GRAPH_DISTANCE_DECIMALS | ✅ | TBD-IF-GEN-015 |
| REQ-GEN-016 | SerializationPolicy.normalizeFeature、SharedMapLibrary.fromAtsCoordsToWgs84/fromEts2CoordsToWgs84、GEOJSON_DECIMAL_POINTS | ✅ | TBD-IF-GEN-016 |
| REQ-GEN-017 | MapCommandArgs、MapGeoJsonConverter（§0d map re-export）、OutputWriter、GeneratorProcessRunner | ✅ | TBD-IF-GEN-017 |
| REQ-GEN-018 | GraphCommandArgs、GraphBuilder.build、GraphOutputMode、DebugType、GraphDataReader | ✅ | TBD-IF-GEN-018 |
| REQ-GEN-019 | SpritesheetCommandArgs、SpriteSheetPacker、OutputWriter | ✅ | TBD-IF-GEN-019 |
| REQ-GEN-020 | RoundaboutsCommandArgs、RoundaboutAnalyzer、GraphDataReader、OutputWriter.writeRoundaboutsFile | ✅ | TBD-IF-GEN-020 |
| REQ-GEN-021 | ExtraLabelsCommandArgs、ExtraLabelsEngine | ✅ | TBD-IF-GEN-021 |
| REQ-GEN-022 | FootprintsCommandArgs、FootprintsConverter、GeneratorProcessRunner | ✅ | TBD-IF-GEN-022 |
| REQ-GEN-023 | ContoursCommandArgs、ContoursConverter、GeneratorProcessRunner | ✅ | TBD-IF-GEN-023 |
| REQ-GEN-024 | AchievementsCommandArgs、AchievementsConverter | ✅ | TBD-IF-GEN-024 |
| REQ-GEN-025 | SearchCommandArgs、SearchGeoJsonConverter（含 ETS2 CSV 场景转换入口） | ✅ | TBD-IF-GEN-025 |
| REQ-GEN-026 | DataSubsetCommandArgs、DataSubsetWriter、MAP_DATA_KEYSETS.dataSubset | ✅ | TBD-IF-GEN-026 |
| REQ-GEN-027 | Ets2VillagesCommandArgs、Ets2VillagesConverter、ResourceProvider.villagesCsv | ✅ | TBD-IF-GEN-027 |
| REQ-GEN-028 | PrefabCurvesCommandArgs、PrefabCurvesConverter | ✅ | TBD-IF-GEN-028 |
| REQ-GEN-029 | GraphBuildInput、GraphBuildResult、GraphBuilder.build、MutableGraph | ✅ | TBD-IF-GEN-029 |
| REQ-GEN-030 | DlcGuardCatalogView.selectableGuards、GraphBuilder.preprocess、PreprocessedGraphInput | ✅ | TBD-IF-GEN-030 |
| REQ-GEN-031 | PreprocessedGraphInput.companies/companiesByPrefab/prefabsWithFacilities | ✅ | TBD-IF-GEN-031 |
| REQ-GEN-032 | PointIndex<T>、PreprocessedGraphInput.roadQuadTree/nodesBySector、SECTOR_SIZE | ⚠ | TBD-IF-GEN-032 |
| REQ-GEN-033 | PreprocessedGraphInput.islandCompanyPrefabs/islandFacilityPrefabs、GraphBuilder.preprocess | ✅ | TBD-IF-GEN-033 |
| REQ-GEN-034 | Neighbor/Neighbors（§0c navigation re-export）、NeighborResolver、SharedMapLibrary.getLaneSpeedClass、MPH_TO_MPS（§0c re-export）/ETS2_KMH_TO_MPH/DEFAULT_SPEED_LIMIT_MPH/FALLBACK_COUNTRY_ID | ✅ | TBD-IF-GEN-034 |
| REQ-GEN-035 | NeighborResolver.resolve、Neighbor、Direction（均 §0c navigation re-export） | ✅ | TBD-IF-GEN-035 |
| REQ-GEN-036 | NeighborResolver.resolve（prefab 分支）、SharedMapLibrary.calculateLaneInfo/calculateNodeConnections | ✅ | TBD-IF-GEN-036 |
| REQ-GEN-037 | NeighborResolver.resolve（company 分支） | ✅ | TBD-IF-GEN-037 |
| REQ-GEN-038 | GraphPostProcessor.fudgeDeadEnds、ENDPOINT_MATCH_DISTANCE | ✅ | TBD-IF-GEN-038 |
| REQ-GEN-039 | GraphPostProcessor.connectIslandCompanies、PointIndex | ✅ | TBD-IF-GEN-039 |
| REQ-GEN-040 | GraphPostProcessor.applyLamarHack、LAMAR_* 常量 | ✅ | TBD-IF-GEN-040 |
| REQ-GEN-041 | FerryEdgeBuilder.addFerryEdges、PreprocessedGraphInput、MutableGraph | ✅ | TBD-IF-GEN-041 |
| REQ-GEN-042 | FerryEdgeBuilder.addFerryEdges（fallback 分支） | ✅ | TBD-IF-GEN-042 |
| REQ-GEN-043 | GraphBuildWarnings.inconsistentRoadLinks | ⚠ | TBD-IF-GEN-043 |
| REQ-GEN-044 | ServiceAreaBuilder.build（connected facility）、ServiceArea（§0c re-export）、FacilityIcon、SpawnPointType | ✅ | TBD-IF-GEN-044 |
| REQ-GEN-045 | ServiceAreaBuilder.build（containing prefab）、Sanity asserts | ✅ | TBD-IF-GEN-045 |
| REQ-GEN-046 | ServiceAreaBuilder.build（map area 分支） | ⚠ | TBD-IF-GEN-046 |
| REQ-GEN-047 | ServiceAreaBuilder.build（parking POIs）、Poi（parking_ico） | ✅ | TBD-IF-GEN-047 |
| REQ-GEN-048 | GraphValidator.collectAnomalies、GraphAnomalies | ✅ | TBD-IF-GEN-048 |
| REQ-GEN-049 | GraphDebugProperties、GraphDebugCollection | ✅ | TBD-IF-GEN-049 |
| REQ-GEN-050 | GraphData/ServiceArea（§0c re-export）、GraphBuilder.build、OutputWriter.writeGraphFile | ⚠ | TBD-IF-GEN-050 |
| REQ-GEN-051 | GraphCheckService.check、UnrouteableTripSummary、LogSink、ProgressSink | ✅ | TBD-IF-GEN-051 |
| REQ-GEN-052 | DemoGraphConverter.convert、DemoGraphData/DemoNeighbor/DemoCompany/DemoCompanyDef | ✅ | TBD-IF-GEN-052 |
| REQ-GEN-053 | MapGeoJsonConverter（§0d map re-export）.convert、MapGeoJsonCollection、MAP_DATA_KEYSETS.map | ✅ | TBD-IF-GEN-053 |
| REQ-GEN-054 | DlcGuardIndexBuilder.build、DlcGuardIndexBuilder（withDlcGuard 语义）、*FeatureProperties.dlcGuard | ✅ | TBD-IF-GEN-054 |
| REQ-GEN-055 | MapAreaFeatureProperties、MapFeatureProperties | ✅ | TBD-IF-GEN-055 |
| REQ-GEN-056 | RoadFeatureProperties、SharedMapLibrary.getRoadType | ✅ | TBD-IF-GEN-056 |
| REQ-GEN-057 | RoadFeatureProperties、LANE_WIDTH | ✅ | TBD-IF-GEN-057 |
| REQ-GEN-058 | MapGeoJsonConverter（coalescing 选项/算法）、COALESCE_LANE_TOLERANCE/ENDPOINT_MATCH_DISTANCE/NUDGE_DISTANCE | ✅ | TBD-IF-GEN-058 |
| REQ-GEN-059 | MapGeoJsonConverter（arePropsConnectable 真值表契约，无独立类型） | ⚠ | TBD-IF-GEN-059 |
| REQ-GEN-060 | SharedMapLibrary.getRoadType、RoadType | ✅ | TBD-IF-GEN-060 |
| REQ-GEN-061 | PrefabFeatureProperties、SharedMapLibrary.toRoadStringsAndPolygons | ✅ | TBD-IF-GEN-061 |
| REQ-GEN-062 | RoadFeatureProperties.prefab/prefabPath、PREFAB_ROAD_SEARCH_RADIUS/PREFAB_ROAD_NODE_DISTANCE | ✅ | TBD-IF-GEN-062 |
| REQ-GEN-063 | MapGeoJsonConverter（augmentWithRoadContext 内部阶段）、PREFAB_CONTEXT_DISTANCE/PREFAB_OFFSET_DELTA | ⚠ | TBD-IF-GEN-063 |
| REQ-GEN-064 | MapGeoJsonConverter（v-junction 融合；isVJunction 由 SharedMapLibrary.toRoadStringsAndPolygons 提供） | ✅ | TBD-IF-GEN-064 |
| REQ-GEN-065 | CityFeatureProperties、DEFAULT_CITY_SCALE_RANK | ✅ | TBD-IF-GEN-065 |
| REQ-GEN-066 | CityFeatureProperties、SharedMapLibrary.fromEts2CoordsToWgs84（投影） | ✅ | TBD-IF-GEN-066 |
| REQ-GEN-067 | CityFeatureProperties、CountryFeatureProperties | ⚠ | TBD-IF-GEN-067 |
| REQ-GEN-068 | FerryFeatureProperties、DlcGuardCatalogView.guardToDlcSet | ✅ | TBD-IF-GEN-068 |
| REQ-GEN-069 | FerryFeatureProperties、FERRY_NAME_SEPARATOR/FERRY_UPPER_LEFT/FERRY_TROUBLESOME_POINT | ✅ | TBD-IF-GEN-069 |
| REQ-GEN-070 | PoiFeatureProperties | ✅ | TBD-IF-GEN-070 |
| REQ-GEN-071 | TrafficFeatureProperties | ✅ | TBD-IF-GEN-071 |
| REQ-GEN-072 | ExitFeatureProperties、EXIT_TEXT_MAX_ITEMS_FOR_SIDE_BOARD | ✅ | TBD-IF-GEN-072 |
| REQ-GEN-073 | MapFeatureProperties（无 divider 变体=不输出契约）、KnownIssues（OPEN-09/cleanup） | ⚠ | TBD-IF-GEN-073 |
| REQ-GEN-074 | MapDebugFeatureProperties | ✅ | TBD-IF-GEN-074 |
| REQ-GEN-075 | AchievementsConverter.convert、AchievementFeatureProperties、AchievementsInput | ✅ | TBD-IF-GEN-075 |
| REQ-GEN-076 | AchievementsConverter.convert（delivery/company/city/specialTransport） | ✅ | TBD-IF-GEN-076 |
| REQ-GEN-077 | AchievementsConverter.convert（companies/trigger/deliveryLog） | ✅ | TBD-IF-GEN-077 |
| REQ-GEN-078 | AchievementsConverter.convert（ferryData/limitData） | ✅ | TBD-IF-GEN-078 |
| REQ-GEN-079 | AchievementsConverter.convert（eachDeliveryPoint guard 计算） | ✅ | TBD-IF-GEN-079 |
| REQ-GEN-080 | ResourceProvider.populatedPlacesGeoJson、DlcGuardIndexBuilder.build、DlcGuardCatalogView（+DlcGuardCatalog §0c re-export） | ✅ | TBD-IF-GEN-080 |
| REQ-GEN-081 | ExtraLabelsEngine.makeLabels、Label、LabelAnalysis、LabelMeta | ✅ | TBD-IF-GEN-081 |
| REQ-GEN-082 | ExtraLabelsEngine.makeLabels/sortMetasForJson/toGeoJson、LabelMeta | ✅ | TBD-IF-GEN-082 |
| REQ-GEN-083 | SearchFeatureProperties、SearchGeoJsonConverter.convert | ✅ | TBD-IF-GEN-083 |
| REQ-GEN-084 | SearchGeoJsonConverter.createIndices/buildSceneryUsa/buildSceneryEts2/disambiguateCompanies、PointIndex、SceneryTown | ✅ | TBD-IF-GEN-084 |
| REQ-GEN-085 | ContoursConverter.convert、ContourFeatureProperties、ContoursInput | ✅ | TBD-IF-GEN-085 |
| REQ-GEN-086 | PrefabCurvesConverter.convert、PrefabCurveFeatureProperties、PrefabCurvesInput | ✅ | TBD-IF-GEN-086 |
| REQ-GEN-087 | FootprintsConverter.convert、FootprintFeatureProperties、FootprintsInput | ✅ | TBD-IF-GEN-087 |
| REQ-GEN-088 | RoundaboutScoring（circularityByRadius/turningConsistency/aspectRatioScore/meanRadiusScore）、CircularityScore、TurningScore | ✅ | TBD-IF-GEN-088 |
| REQ-GEN-089 | CycleFinder.findAllSimpleCycles、AdjacencyList、COMPOSITE_CYCLE_* | ✅ | TBD-IF-GEN-089 |
| REQ-GEN-090 | RoundaboutGraphOps、GraphDegrees、CollapsedGraph、AdjacencyList | ✅ | TBD-IF-GEN-090 |
| REQ-GEN-091 | LaneInfoCalculator.calculateLaneInfo、LaneInfoContext、RoundaboutDesc/RoundaboutExit（§0c re-export）、ROUNDABOUT_EXIT_ANGLE_OFFSET | ✅ | TBD-IF-GEN-091 |
| REQ-GEN-092 | PrefabRoundaboutDetector.detect、PrefabRoundaboutInput、ROUNDABOUT_* 阈值常量 | ✅ | TBD-IF-GEN-092 |
| REQ-GEN-093 | CompositeRoundaboutDetector.detect、CompositeRoundaboutInput、COMPOSITE_CLUSTER_RADIUS_KM | ✅ | TBD-IF-GEN-093 |
| REQ-GEN-094 | CompositeRoundaboutDetector.detect（cycle/lane-info/res、DebugFileSink） | ✅ | TBD-IF-GEN-094 |
| REQ-GEN-095 | CompositeRoundaboutDetector.filterCycles、RoundaboutScoring.compositeScore、COMPOSITE_SCORE_* 阈值 | ✅ | TBD-IF-GEN-095 |
| REQ-GEN-096 | RoundaboutDesc/RoundaboutExit（§0c re-export）、OutputWriter.writeRoundaboutsFile、RoundaboutsData | ⚠ | TBD-IF-GEN-096 |
| REQ-GEN-097 | SpriteSheetPacker.preprocess、SpritePreprocessResult、SpriteImage、SPRITE_* 常量（SPRITE_PIXEL_RATIO §0d map re-export） | ✅ | TBD-IF-GEN-097 |
| REQ-GEN-098 | SpriteSheetPacker.pack、SpriteSheetResult、SpriteLocation、SPRITE_PIXEL_RATIO | ✅ | TBD-IF-GEN-098 |
| REQ-GEN-099 | SharedMapLibrary.toMapPosition、ToMapPosition | ⚠ | TBD-IF-GEN-099 |
| REQ-GEN-100 | SharedMapLibrary.calculateLaneInfo/calculateNodeConnections、PrefabLane/PrefabLaneBranch | ✅ | TBD-IF-GEN-100 |
| REQ-GEN-101 | SharedMapLibrary.toRoadStringsAndPolygons、RoadStringsAndPolygons、RoadString、PrefabPolygon | ✅ | TBD-IF-GEN-101 |
| REQ-GEN-102 | GraphDataReader.read、RoundaboutsDataReader.read、RoundaboutsData | ✅ | TBD-IF-GEN-102 |
| REQ-GEN-103 | DeterminismContract（outputsAreDeterministic/idempotentOverwrite/randomness/timestamps） | ⚠ | TBD-IF-GEN-103 |
| REQ-GEN-104 | GeneratorDomain（性能约束以注释记录；无独立类型） | ⚠ | TBD-IF-GEN-104 |
| REQ-GEN-105 | GraphBuildWarnings、KnownIssues、GraphBuilder / MappedDataLoader 的 @errors | ⚠ | TBD-IF-GEN-105 |

统计：**105/105 REQ 均有接口映射**（89 条 ✅，16 条 ⚠）。

## 3. 域边界（互链矩阵）

| 边界域 | 对方权威条 | 本文件映射点 | 约定 |
|---|---|---|---|
| REQ-MAP（产物 schema 权威） | REQ-MAP-003..019 | generator.ts §5/§8 FeatureProperties、Neighbors/ServiceArea/GraphData/RoundaboutsData/SpriteLocation | 字段名/结构以 REQ-MAP 为准；generator.ts 不重复定义 HTTP/瓦片/DLC mounted |
| REQ-PARSER（输入生成权威） | REQ-PARSER（PARSER-*） | **map-data.ts 权威类型**（generator.ts §0a re-export）+ §4 MappedDataLoader | **ADR-009 已执行**：parser JSON 数据 schema 统一由 map-data.ts 提供，generator 只读消费；parser.ts 为生产者视图 |
| **navigation.ts（graph/roundabouts schema 权威）** | REQ-MAP-016..018/026、REQ-NAV-001/002/021 | generator.ts §0c re-export（Direction/Neighbor(s)/ServiceArea/GraphData/RoundaboutExit/RoundaboutDesc/DlcGuardCatalog + MPH_TO_MPS） | task-68/IF-IDX-27 已执行；generator 仅保留派生视图 DlcGuardCatalogView；不再重复声明 |
| REQ-NAV（graph 消费/routing 权威） | REQ-NAV-001/002/021 等 | generator.ts §0c re-export（Neighbor/Neighbors/ServiceArea/GraphData/RoundaboutExit/RoundaboutDesc/Direction/MPH_TO_MPS/DlcGuardCatalog）+ §7 GraphBuilder | direction 语义（到达后行驶方向）以 REQ-MAP-017/REQ-NAV 为准；findRoute 算法不在本域；schema 唯一权威 navigation.ts（IF-IDX-27 已执行） |
| REQ-LAUNCH（流水线编排） | REQ-LAUNCH/REQ-PLAT | GeneratorCli（命令级入口） | 调用顺序/进度权重/复制/指纹由 launcher 负责；generator 只返回 GeneratorExitCode（map.ts 权威） |
| REQ-BUILD（打包） | REQ-BUILD | 无 | 不声明 |
| libs/map（纯函数） | REQ-GEN-099..101（依赖声明） | generator.ts §11 SharedMapLibrary | 实现/接口归 libs/map 接口域；generator 仅注入依赖 |
| **libs.ts（基础数据/序列化权威）** | REQ-LIB-* / REQ-GEN-008..015 | generator.ts §0d re-export：FileSource/FocusOptions/ForceSecretOverride/MappedData/LngLat/Seconds/GeoJsonFeatureCollection | task-72 已执行（C2 收尾）；generator 不再本地声明 |
| **platform.ts（宿主能力权威）** | REQ-PLAT-* | generator.ts §5 窄视图 GeneratorFileSystemPort/GeneratorProcessRunner（适配 platform.FileSystemPort/ProcessRunner） | 同步宽接口 vs 宿主能力语义不同 → 改名窄视图而非 re-export |
| **map.ts（GeoJSON/sprite/退出码权威）** | REQ-MAP-003..020 | generator.ts §0d re-export：MapGeoJsonConverter/SPRITE_PIXEL_RATIO/GeneratorExitCode | task-72 已执行；GeoJSON 装配算法与退出码以 map.ts 为准 |

补充说明：
- **ADR-009（task-55 已执行）**：generator.ts 的 map/parser JSON 类型全部改为 re-export `map-data.ts`；`parser.ts` 为生产者视图、`navigation.ts`/`map.ts` 为消费者视图，均以 map-data.ts 为唯一权威（INTERFACE-INDEX §3.1 overlap 清零）。
- 产物字段名/结构冲突时以 REQ-MAP 为准；本文件 §8 的 FeatureProperties 仅声明 generator 生成侧字段。
- GraphData/Neighbors/ServiceArea/RoundaboutsData 的**消费侧** schema 仍由 REQ-MAP 定义；本文件声明生成/写盘侧同构类型。

## 4. CLI 与 12 子命令接口映射

| 命令 | 参数 interface | handler 语义接口 | 主要输出接口 |
|---|---|---|---|
| map | MapCommandArgs | GeneratorCli + MapGeoJsonConverter + OutputWriter + ProcessRunner | MapGeoJsonCollection → `.geojson`/瓦片 |
| graph | GraphCommandArgs | GraphBuilder + GraphCheckService + DemoGraphConverter + OutputWriter | GraphData/DemoGraphData/GraphDebugCollection |
| spritesheet | SpritesheetCommandArgs | SpriteSheetPacker + OutputWriter | SpriteSheetResult（png+coordinates） |
| roundabouts | RoundaboutsCommandArgs | PrefabRoundaboutDetector + CompositeRoundaboutDetector + GraphDataReader | RoundaboutsData |
| extra-labels | ExtraLabelsCommandArgs | ExtraLabelsEngine + ResourceProvider | Label[] → GeoJSON/JSON |
| footprints | FootprintsCommandArgs | FootprintsConverter + ProcessRunner | GeoJSON/瓦片 |
| contours | ContoursCommandArgs | ContoursConverter + ProcessRunner | GeoJSON/瓦片 |
| achievements | AchievementsCommandArgs | AchievementsConverter | AchievementFeatureCollection |
| search | SearchCommandArgs | SearchGeoJsonConverter | SearchFeatureCollection |
| data-subset | DataSubsetCommandArgs | MappedDataLoader + DataSubsetWriter | 25 个 `<map>-<key>.json` |
| ets2-villages | Ets2VillagesCommandArgs | Ets2VillagesConverter + ResourceProvider | VillageFeatureCollection |
| prefab-curves | PrefabCurvesCommandArgs | PrefabCurvesConverter | PrefabCurveFeatureCollection |

## 5. Go 机械翻译表（P3/P4 评审逐项核对）

| TS 构造 | Go 对应 | 备注 |
|---|---|---|
| bigint（NodeUid/ItemUid） | uint64 | JSON/文件用小写 hex 字符串（无 0x）；HexCodec 负责转换 |
| ReadonlyMap<K,V> | map[K]V | 对外只读=实现不修改已发布集合；返回值可为只读视图 |
| ReadonlySet<T> | map[T]struct{} | 序列化为数组时按插入序/排序规则 |
| readonly T[] | []T | 调用方约定不修改；返回前不共享可变底层数组 |
| string 字面量联合（MapKind/CommandName/...） | type X string + const | 值即文件/CLI 契约；禁止改名 |
| numeric enum（ItemType/MapAreaColor/SpawnPointType） | int 常量 + const 块 | 值即线上/文件值，必须等于原值 |
| ParseResult<T>/RunResult（判别联合） | (T, *CliError) / (GeneratorExitCode, error) | ok=false→error；退出码由 GeneratorExitCode（map.ts 权威）映射 |
| Promise<T> / @async | func(ctx context.Context, ...) (T, error) | 所有 IO/外部进程接口首参 context.Context |
| 回调/函数类型（ToMapPosition 等） | func(...) ... 或单方法 interface | 无闭包状态用 func；有依赖注入时用 interface |
| undefined（可选字段） | 指针 *T 或 (T,bool) | 区分「无」与零值：如 poiName *string、city *SearchCity |
| @pure 方法 | free function / 方法（无 receiver 状态） | Go 可加 //go:pure 注释；并发安全 |
| @stateful/@mutates | struct 方法（明确生命周期） | 如 GraphBuilder 内部 stage、SpriteSheetPacker.preprocess；不可并发共享 |
| Uint8Array | []byte | png bytes |
| FileSystemPort/ProcessRunner/LogSink/ProgressSink/ResourceProvider | interface（依赖注入） | Go 侧由 os/exec/log/进度条实现；禁止在业务代码直接 import os |
| GeneratorDomain/deps | struct + NewGeneratorDomain(deps) | 显式依赖注入；无全局单例（已知缺陷 004 在 Go 修复为局部计数） |
| @errors 标注 | 返回 error（可包装 CliErrorKind） | 错误消息用于诊断；退出码映射见 CliError/GeneratorExitCode |
| JsonValue（§0a，含 bigint） | 序列化层排除 bigint | 写盘前经 HexCodec/SerializationPolicy 将 bigint 转为 hex 字符串；类型允许 bigint 仅为 parser JSON 复用 |

### 5.1 翻译示例（代表性接口）

```go
// TS: export interface GeneratorCli { parse(argv: readonly string[]): ParseResult<CommandArgs>; run(argv: readonly string[], ctx: CliContext) (RunResult, error); }
type GeneratorCli interface {
    Commands() []Command
    Parse(argv []string) (CommandArgs, *CliError)
    Run(ctx context.Context, argv []string, cliCtx CliContext) (RunResult, error)
    HelpText() string
}

// TS: export interface GraphBuilder { build(input: GraphBuildInput): GraphBuildResult; }
type GraphBuilder interface {
    Build(input GraphBuildInput) (GraphBuildResult, error)
    Preprocess(input GraphBuildInput) (PreprocessedGraphInput, error)
}

// TS: export type Neighbor = { nodeUid: bigint; distance: number; duration: number; direction: Direction; dlcGuard: DlcGuard; ... }
type Neighbor struct {
    NodeUid   uint64
    Distance  float64 // game metres; JSON 序列化保留 2 位小数
    Duration  float64 // seconds
    Direction Direction // "forward" | "backward"
    DlcGuard  int
}
```

## 6. P3 接口符合性测试计划（TBD-IF-GEN-*）

| 计划 ID | 测试内容 | 覆盖 REQ |
|---|---|---|
| TBD-IF-GEN-CLI-001 | 12 命令参数解析/默认值/校验/退出码（golden argv→args/error） | REQ-GEN-001..007、017..028 |
| TBD-IF-GEN-LOADER-002 | MappedDataLoader 输入<->MappedData golden（小 fixture + hex 往返 + focus） | REQ-GEN-008..013 |
| TBD-IF-GEN-SERIAL-003 | GeoJSON/graph/roundabouts 序列化字节级 golden（distance 2 位、bigint hex、4 位小数） | REQ-GEN-014..016 |
| TBD-IF-GEN-GRAPH-004 | GraphBuilder 全图 golden（fixture: WP5T/graph-synthetic + real 切片），Neighbor 字段逐项断言 | REQ-GEN-029..050 |
| TBD-IF-GEN-MAPGEO-005 | MapGeoJsonConverter golden（feature 顺序/属性/几何；v-junction/coalescing/dual） | REQ-GEN-053..074 |
| TBD-IF-GEN-GEOJSON-006 | 其余 GeoJSON 转换器 golden（achievements/contours/footprints/prefab-curves/extra-labels/search/villages） | REQ-GEN-075..087 |
| TBD-IF-GEN-ROUND-007 | RoundaboutAnalyzer golden（scoring 数值、cycles 边界、prefab/composite 命中集合、输出 JSON） | REQ-GEN-088..096 |
| TBD-IF-GEN-SPRITE-008 | SpriteSheetPacker golden（预处理集合/坐标表/PNG 尺寸） | REQ-GEN-097/098 |
| TBD-IF-GEN-SHARED-009 | SharedMapLibrary 依赖签名替换测试（libs/map 接口符合性） | REQ-GEN-099..102 |
| TBD-IF-GEN-NFR-010 | DeterminismContract（同输入两跑产物 hash 相等）与错误映射矩阵 | REQ-GEN-103..105 |

说明：P3 的 clean-room 测试同时依据 REQ-GEN（行为/公式/边界）与 REQ-MAP（产物 schema）；本文件的接口符合性测试是额外一层（签名/参数单位/错误模型/确定性），不重复行为用例。

## 7. 校验记录（task-72 更新）

### 7.1 类型检查（C1）

- 单文件：`cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/generator.ts` → **0 error**（2026-12-03 04:40 ±，task-72 后；tsc 同时编译 import 的 map-data.ts/navigation.ts/libs.ts/map.ts）。
- 统计：**74,874 bytes / 1,534 行 / 124 interfaces / 33 type aliases / 0 enum / 56 declare const / 19 节（§0a-§0d + §1-§15）**。
- gate C1（13 接口文件全量 tsc）：**PASS**。

### 7.2 C5 标注（gate C5）

| 指标 | task-68 后基线 | task-72 后 |
|---|---|---|
| generator.ts methods purity-missing | 37 | **0** |
| generator.ts methods units-missing | 10 | **0** |
| generator.ts methods+types coords-missing | 1（ToMapPosition 类型） | **0** |
| gate C5 全局（13 文件） | FAIL（缺项全在 generator.ts） | **PASS**（methods=1089，purityMissing=0 unitsMissing=0 coordsMissing=0） |

补全口径：纯转换器/图算法/读取器 `@pure`；IO/日志/写盘/外部进程 `@stateful`；数值参数按语义 `@units gameMeters` 或 `@units count`；坐标映射补 `@coords game`。@req 保持 100%。

### 7.3 C2 去重（gate C2）

| 指标 | task-68 后基线 | task-72 后 | 变化 |
|---|---|---|---|
| generator.ts 参与的重名组 | **7** | **0** | -7 |
| gate C2 duplicateNames | 55 | **45** | -10 |
| gate C2 fileCombos | 24 | **18** | -6 |
| generator.ts 本地重复声明 | 0（map-data/navigation 归零后，其它域 12 重名仍在本文件声明） | **0**（新增 12 名称全部 re-export/改名，见 §1.5） | 清零 |

- 复核命令：`cd src && node scripts/interface-gate.mjs --report-only --only=C2 --verbose`；输出列表已无 `generator.ts + ...` 组。
- 剩余 45 名称 / 18 组均为其它域（navigation+protocol 14、libs+map-data 8、parser/map-data 5、libs+parser 2、web/lib 等），不属本任务写作用域。
- 说明：`GeneratorExitCode` 在 map.ts 已有权威声明（REQ-MAP-020），本次删除 generator 本地枚举并 re-export，因此 C2 计数为 -10 而非 -12。

### 7.4 @req / REQ 覆盖（gate C4）

- generator 特有声明（§0b-§15，157 个 = 124 interfaces + 33 types）：**100% 带 @req，0 missing**；gate C4 复核 `generator.ts [GEN] 100% (105/105)`。
- §0a/§0c/§0d re-export 的共享类型（52 map-data + 9 navigation + 8 libs/map）不重复标 @req，由权威文件标注（REQ-PARSER/REQ-MAP/REQ-NAV/REQ-LIB/REQ-PLAT）。

### 7.5 gate 总览（task-72 后）

| 检查 | 结果 |
|---|---|
| C1 tsc（13 文件） | **PASS** |
| C2 duplicates | FAIL（duplicateNames=45、fileCombos=18、allowed=0；gen 参与组为 0，剩余均其它域） |
| C3 companion docs | **PASS** |
| C4 @req coverage | **PASS**（generator.ts 105/105） |
| C5 annotations | **PASS**（全文件 0 缺） |
| C6 REQ docs | **PASS** |

## 8. 维护规则

1. REQ-GEN 变更必须同步本文件（同一提交）；新增接口方法必须带 @req/@pure 或 @stateful 标注。
2. TBD-IF-GEN-NNN 在 P3 固化为实际 Go 测试名（一一对应，不复用编号）。
3. 与 REQ-MAP/REQ-PARSER/REQ-NAV 的字段冲突以 P2 评审结论为准，并同步 `generator.ts` 与对应域接口文件。
4. 已知缺陷（§13 KnownIssues）在 Go 侧按需求修复语义实现；P5 行为对照时逐项决策。
5. 变更后必须重跑 §7 的 tsc 校验（0 error 才可提交）与 gate：`cd src && node scripts/interface-gate.mjs --report-only`（C5/C2/C4 均需复核）；新增 re-export 只允许指向权威文件（map-data.ts/navigation.ts/libs.ts/map.ts），不得回写声明；C2 目标持续为 0 个 generator 参与组。
6. 与 INTERFACE-INDEX 同步纪律：本文件不修改 INDEX 本体；迁移完成后由 gate owner 重新生成 INDEX §3.1 快照（task-68：64→55；task-72：55→45，gen 参与组清零）。
