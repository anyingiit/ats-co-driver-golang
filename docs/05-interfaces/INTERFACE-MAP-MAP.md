# INTERFACE-MAP-MAP — 地图/瓦片域接口索引与追踪（P2-W2e 草案）

| 项目 | 值 |
|---|---|
| 状态 | 草案（2026-12-03，nav agent；任务 task-24） |
| 接口文件 | docs/refactor/05-interfaces/map.ts（1363 行） |
| 需求依据 | docs/refactor/04-requirements/REQ-MAP.md（52 REQ + 9 CLEANUP + 4 BUG 候选） |
| 测试依据 | TRACEABILITY-MAP.md（P1：WP2 libs/map、WP5 generator、WP7 server、WP6 launcher、WP8 web） |
| 相邻接口 | navigation.ts（共享地图数据类型与尺度/DLC/投影；本文件 re-export）、platform.ts（FileStore/CommandRunner 实现）、plugin.ts（遥测来源）、web.ts（MapLibre style/静态资源消费者） |
| 校验 | cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/map.ts → 0 error（2026-12-03） |
| 规则 | 每个可替换实现面一个 interface；方法必须带 @req/@units/@coords/@pure 或 @stateful；Go 侧同名 interface 必须能机械翻译（§7） |

## 0. 与 navigation.ts 的边界（闭环 INTERFACE-MAP-NAV §7 缺口 #2）

| 声明 | 权威文件 | 说明 |
|---|---|---|
| Node/Road/RoadLook/Prefab/PrefabDescription/CompanyItem/Ferry/City/Country/Sign/Poi/Neighbor/GraphData/ServiceArea/RoundaboutData/GraphAndMapData/NavigationMappedData | navigation.ts（先声明） | map.ts 通过 <code>import type</code> + <code>export type { ... } from './navigation'</code> 复用，**不重复声明** |
| MapScale/GeoMath/ProjectionService/LccProjectionParams/DlcGuardCatalog/MountedDlcState/DlcGuardPolicy | navigation.ts（共享） | map.ts 新增 <code>MapScaleService</code>（extends MapScale）、<code>MapDlcFilter</code>（extends DlcGuardPolicy）、<code>MapDomain.projection/geo</code> 入口 |
| 产物布局/构建流水线/GeoJSON/graph/sprites schema/瓦片/DLC 运行期/MapLibre style/地图 HTTP API/启动加载/失败语义 | **map.ts（本文件，权威）** | navigation.ts 仅声明“导航消费面”；本文件补齐“生成/服务面” |
| 导航会话/ETA/语音/junction 阈值 | navigation.ts | 与地图域无重复 |

- 结论：INTERFACE-MAP-NAV §7 缺口 #2 的“REQ-MAP 瓦片/地图 HTTP API/DLC 热更新/generator 产物”已在本文件补齐；REQ-MAP-014（generator coalescing）虽在 REQ-MAP 中列为导航无关，但作为产物生成面也在本文件声明（RoadCoalescingService）。
- Go 侧建议包布局：<code>internal/mapdata</code>（共享数据类型/尺度/DLC/投影，navigation.ts 与 map.ts 共享）+ <code>internal/mapsvc</code>（瓦片/style/HTTP）+ <code>internal/mapbuild</code>（构建流水线/产物序列化）+ <code>internal/mapgen</code>（generator 算法面，REQ-GEN 深化）。
- P3 前如需把共享类型从 navigation.ts 移到 mapdata 包：只移动声明，不改签名；两份接口文件的 REQ 标签保持不变。

## 1. 约定摘要

### 1.1 标注（沿用 navigation.ts）

| 标注 | 含义 |
|---|---|
| @req REQ-MAP-xxx | 需求映射（本文件 52/52 有显式标签；REQ-NAV 交叉见 §3 备注） |
| @units gameMeters/physicalMeters/mapMeters/miles/gameMinutes/realSeconds/degrees/radians/mps/px/zoom | 数值单位；新增 px（屏幕像素）与 zoom（瓦片 zoom） |
| @coords ats/ets2/lngLat/lcc/tile(xyz) | 坐标系；tile 为 XYZ slippy 坐标 |
| @pure / @stateful / @mutates / @async / @threadsafe / @cached / @errors | 同 navigation.ts |
| @json | JSON 产物编码约束（bigint=小写十六进制、distance=2 位小数、Map→entries、Set→array） |
| @pending | 依赖尚未定稿的 REQ-TEL/REQ-UIAPI/REQ-SERVER 的约定（清单见 §6.2） |

### 1.2 新增数值语义

| 项 | 单位/取值 | 说明 |
|---|---|---|
| 游戏坐标 | game unit（≈1/20 物理米） | parser JSON/GeoJSON 生成前；RoadFeature 坐标已是 WGS84 |
| 地图米 | MapLibre 世界米 | 1 游戏单位≈19.7553 地图米（MAP_M_PER_GAME_M） |
| 显示英里 | game mile | 物理米×20/1609.34 |
| tile zoom | 0..15 有索引内容；客户端 overzoom 至 18 | TILE_INDEX_MAX_ZOOM=15 |
| 瓦片尺寸 | 512 px（MapLibre 默认） | 影响容差/缓冲区语义 |
| 构建阶段进度 | 0..1 | shares [0.55,0.2,0.17,0.08] |
| 错误模型 | Go：可恢复→error；启动 fatal→error 由上层转为退出（不得再 process.exit） | 见 §6 |

## 2. 接口索引（15 节）

| 节 | 内容 | 主要接口/类型 | REQ |
|---|---|---|---|
| §0 | 共享类型 re-export + JsonValue/Bytes/FileStore | FileStore、JsonValue | 全局 |
| §1 | 地图域契约常量（49 个） | 路径/瓦片/HTTP/构建常量 | 001/002/026/029/033/034/036/037/039/043/044/047 |
| §2 | 产物布局与构建流水线 | MapArtifactLayout、MapBuilder、MapBuildStateStore、MapReadinessChecker、CommandRunner、GeneratorCommandBuilder | 001/002/020 |
| §3 | parser JSON 输入与运行期映射 | ParserJsonFiles、MapFileSource、RuntimeMapTables(Builder)、StopsIndexBuilder、MapDlcFilter | 021/022/023/024/025 |
| §4 | GeoJSON 产物 schema（8 类 feature） | MapGeoJson、MapArea/Prefab/Road/Ferry/City/Country/Poi/Traffic/Exit/Debug Feature、GeoJsonSerializer、MapGeoJsonConverter、RoadCoalescingService、DlcGuardAssigner | 003..015 |
| §5 | graph 产物 | GraphJson、GraphJsonNeighbor/Neighbors/ServiceArea、GraphJsonSerializer/Reader、GraphSpeedRules、GraphArtifactBuilder | 016/017/018 |
| §6 | sprites 产物 | SpriteSheetJson、SpriteSheetArtifact、SpriteSheetBuilder/Writer | 019 |
| §7 | generator CLI 契约 | Map/Graph/SpritesheetCommandOptions、GeneratorCliContract、GeneratorExitCode | 020 |
| §8 | 矢量瓦片 | TileCoordinate、TileHttpRequest/Response、TileIndex(Builder/Set)、TileLayerPlanner、RoadMergeService、TileEncoder、TileCache、MapTileService、TileCoordinateMath、TileFeatureProperties/Policy | 031..041 |
| §9 | MapLibre style/静态资源 | MapLibreStyle/Provider、MapLibreLayer/Source、MapAssetService、StaticAssetResponse、样式常量 | 039/040 |
| §10 | DLC 运行期 | GameLogDlcDetector、DlcRuntimeState、MapDlcRuntime、MapDlcHotReloader、MapSettingsView | 026/027/028/029/030/051 |
| §11 | 尺度/道路宽度 | RoadWidthCalculator、MapScaleService | 046/047/048/049 |
| §12 | 地图 HTTP API | MapHttpApi、MapMetaResponse、MapCityEntry、MapSearchEntry、MapDlcResponse、MapStaticHttpApi | 042/043/044/045 |
| §13 | 启动加载与完整性 | MapStartupService、MapStartupData、MapDataFailure/Kind | 022/023/024/025/052 |
| §14 | 地图变更通知 | MapDataChangedMessage/Event | 029/030 |
| §15 | 聚合入口 | MapDomain（provider 集合） | 001..052（接线） |

## 3. REQ-MAP 52 覆盖矩阵

> P1 证据列沿用 TRACEABILITY-MAP.md 口径（✅ 直接映射；⚠ 间接/缺口）；P3 列 TBD-IF-MAP-xxx 为 Go 接口符合性/黄金测试计划。

| REQ-MAP | 接口/方法 | P1 证据（WP） | P3 计划 |
|---|---|---|---|
| 001 | MapBuilder、MapBuildStateStore、MapBuildFailure/Kind、ReadinessChecker、CommandRunner | ✅ WP6 launcher-map-voice/flow | TBD-IF-MAP-001 |
| 002 | MapArtifactLayout、常量（目录/文件名）、ReadinessChecker | ✅ WP6；WP7 harness | TBD-IF-MAP-002 |
| 003 | MapGeoJson、GeoJsonSerializer、MapGeoJsonConverter | ✅ WP5 commands-map-graph/geo-json-map-real | TBD-IF-MAP-003 |
| 004 | MapAreaFeature/AreaStyleProperties | ✅ WP5 geo-json-map-synthetic/real | TBD-IF-MAP-004 |
| 005 | PrefabFeature、Prefab/PrefabDescription re-export | ✅ WP5 geo-json-map-prefabs/real；WP2 prefabs | TBD-IF-MAP-005 |
| 006 | RoadFeature、RoadLookProperties | ✅ WP5 geo-json-map-prefabs（dual carriageways）；WP2 roads | TBD-IF-MAP-006 |
| 007 | FerryFeature、Ferry types | ✅ WP5 geo-json-map-synthetic（ferries）/prefabs（ETS2 ferry guards） | TBD-IF-MAP-007 |
| 008 | CityFeature | ✅ WP5 geo-json-map-prefabs（city scale ranks）/synthetic（ETS2 cities） | TBD-IF-MAP-008 |
| 009 | CountryFeature | ⚠ WP5 geo-json 间接 | TBD-IF-MAP-009 |
| 010 | PoiFeature | ✅ WP5 geo-json-map-synthetic；WP2 labels | TBD-IF-MAP-010 |
| 011 | TrafficFeature | ✅ WP5 geo-json-map-synthetic（traffic features） | TBD-IF-MAP-011 |
| 012 | ExitFeature | ✅ WP5 geo-json-map-synthetic（exit signs） | TBD-IF-MAP-012 |
| 013 | MapGeoJsonConverter、DebugFeature、ConvertOptions | ✅ WP5 geo-json-map-* 全组 | TBD-IF-MAP-013 |
| 014 | RoadCoalescingService、阈值常量 | ✅ WP5 geo-json-map-prefabs（road coalescing rules） | TBD-IF-MAP-014 |
| 015 | DlcGuardAssigner、DlcGuardSpatialIndex、DlcGuardPoint | ✅ WP5 geo-json-map-synthetic（dlc guards）；WP2 constants | TBD-IF-MAP-015 |
| 016 | GraphJson、GraphJsonSerializer/Reader | ✅ WP5 commands-map-graph/graph-real | TBD-IF-MAP-016 |
| 017 | GraphJsonNeighbor、GraphSpeedRules、GraphArtifactBuildResult | ✅ WP5 graph-synthetic（speed limits/DLC filtering/ferries）/graph-real | TBD-IF-MAP-017 |
| 018 | GraphJsonServiceArea、GraphArtifactBuilder.serviceAreaFor | ✅ WP5 graph-synthetic（facility prefabs/island/parking） | TBD-IF-MAP-018 |
| 019 | SpriteSheetJson/Artifact/Builder/Writer、SPRITE_* 常量 | ✅ WP5 commands-spritesheet | TBD-IF-MAP-019 |
| 020 | GeneratorCommandBuilder、GeneratorCliContract、选项类型、ExitCode | ✅ WP5 commands-map-graph（builder checks）/index/path-helpers | TBD-IF-MAP-020 |
| 021 | ParserJsonFiles、MapGeoJsonMappedData（输入边界） | ✅ WP3 wp3-graph-and-map + WP5 | TBD-IF-MAP-021 |
| 022 | MapStartupService、MapStartupLoader、MapFileSource | ⚠ WP7 harness/routing 间接 | TBD-IF-MAP-022 |
| 023 | ParserJsonFiles、MapStartupService、NavigationMappedData re-export | ✅ WP3 wp3-graph-and-map；WP7 routing | TBD-IF-MAP-023 |
| 024 | RuntimeMapTables/RuntimeMapTableBuilder | ✅ WP7 http-routes/suggestions | TBD-IF-MAP-024 |
| 025 | StopsIndexBuilder、Stop/ServiceArea | ✅ WP5 graph-synthetic；WP7 suggestions | TBD-IF-MAP-025 |
| 026 | GameLogDlcDetector、DlcGuardCatalog、DlcRuntimeState | ✅ WP7 dlc-timers（detects mounted DLCs）；WP2 constants | TBD-IF-MAP-026 |
| 027 | MapDlcRuntime.usableNodes、MapDlcFilter | ✅ WP7 dlc-timers/http-routes | TBD-IF-MAP-027 |
| 028 | MapDlcMode、MapDlcRuntime.setMode、MapSettingsView | ✅ WP7 http-routes + dlc-timers（owned/all） | TBD-IF-MAP-028 |
| 029 | MapDlcHotReloader、MAP_DLC_POLL_INTERVAL_MS | ✅ WP7 dlc-timers（30s re-read） | TBD-IF-MAP-029 |
| 030 | MapDataChangedMessage/Event | ✅ WP7 消息广播；WP8 web（mapdata） | TBD-IF-MAP-030 |
| 031 | TileIndexBuilder、TileIndexSet | ✅ WP7 http-routes（tiles） | TBD-IF-MAP-031 |
| 032 | RoadMergeService | ⚠ WP7 tiles 间接 | TBD-IF-MAP-032 |
| 033 | TileIndex、GeojsonVtOptions、常量 | ⚠ WP7 tiles 间接 | TBD-IF-MAP-033 |
| 034 | TileLayerPlanner、TileLayerName、常量 | ⚠ WP7 tiles 间接 | TBD-IF-MAP-034 |
| 035 | TileEncoder | ✅ WP7 http-routes（tiles 200） | TBD-IF-MAP-035 |
| 036 | TileCache、MapTileService.currentEtag | ✅ WP7 http-routes（revalidate/204） | TBD-IF-MAP-036 |
| 037 | TileHttpRequest/Response、MapTileService.handle | ✅ WP7 http-routes | TBD-IF-MAP-037 |
| 038 | TileCoordinateMath | ⚠ 无独立用例 | TBD-IF-MAP-038 |
| 039 | MapAssetService、StaticAssetResponse、STATIC_ASSET_MIME | ✅ WP7 http-routes（maplibre/sprites/path traversal/500） | TBD-IF-MAP-039 |
| 040 | MapLibreStyleProvider/Style/Layer/Source、样式常量 | ✅ WP8 web 测试；WP7 tiles/sprites 契约 | TBD-IF-MAP-040 |
| 041 | TileFeatureProperties、TilePropertyPolicy | ⚠ WP7 tiles 存在性 | TBD-IF-MAP-041 |
| 042 | MapHttpApi.meta、MapMetaResponse | ✅ WP7 http-routes（/api/meta） | TBD-IF-MAP-042 |
| 043 | MapHttpApi.cities、MapCityEntry | ✅ WP7 http-routes（cities） | TBD-IF-MAP-043 |
| 044 | MapHttpApi.search、MapSearchEntry、搜索常量 | ✅ WP7 http-routes（search） | TBD-IF-MAP-044 |
| 045 | MapHttpApi.mapDlc、MapDlcResponse | ✅ WP7 http-routes/dlc-timers | TBD-IF-MAP-045 |
| 046 | MapScaleService、MAP_M_PER_GAME_M、MapMetaResponse.mapMPerGameM | ⚠ WP7 /api/meta 值间接；WP2 projections | TBD-IF-MAP-046 |
| 047 | RoadWidthCalculator、ROAD_WIDTH_FALLBACK_LANES、LANE_M | ⚠ 无独立用例（tile w） | TBD-IF-MAP-047 |
| 048 | MapScaleService（physical/game/miles 换算）、MAP_SCALE | ✅ WP7 routing/driving；WP3 进度测试 | TBD-IF-MAP-048 |
| 049 | MapDomain.geo（GeoMath.distanceMeters）、EARTH_RADIUS_M | ⚠ WP3/WP7 间接 | TBD-IF-MAP-049 |
| 050 | MapDomain.projection、ProjectionService、LccProjectionParams | ✅ WP2 projections（ATS/ETS/UK） | TBD-IF-MAP-050 |
| 051 | MapDlcRuntime.state（ownedStateNames） | ✅ WP7 dlc-timers/http-routes | TBD-IF-MAP-051 |
| 052 | MapStartupService、MapDataFailure/Kind、启动/降级 | ⚠ WP7 bootstrap/http-routes/dlc-timers 部分 | TBD-IF-MAP-052 |

统计：52/52 REQ 有接口映射且有显式 @req 标签；P1 直接证据 41 条 ✅、间接/缺口 11 条 ⚠（以 TRACEABILITY-MAP 为准，P3 补 11 条 TBD）。

## 4. 状态 / 线程 / 异步语义矩阵

| 接口 | 语义 | 线程 | 说明 |
|---|---|---|---|
| GeoJsonSerializer / MapGeoJsonConverter / RoadCoalescingService / DlcGuardAssigner | @pure | 可并发 | converter 仅有日志副作用；DlcGuardAssigner.assign 对已有 guard 原样返回 |
| GraphJsonSerializer / GraphJsonReader / GraphSpeedRules / GraphArtifactBuilder / RoadMergeService / TileEncoder / TileLayerPlanner / TileCoordinateMath / MapLibreStyleProvider | @pure | 可并发 | 产物算法面纯函数 |
| MapGeoJsonConverter.convert / RoadCoalescingService.coalesce | @pure | 可并发 | 输入不可变；输出新对象 |
| MapBuildStateStore | @stateful（文件 IO） | 单写者 | 由 MapBuilder 独占；并发读需 FileStore 保证 |
| MapBuilder.build | @stateful @async | 单实例 | 四阶段串行；同指纹续跑；失败返回 MapBuildResult.failure（不抛进程） |
| CommandRunner.run | @async | 可并发（按实现） | 逐行回调用于进度 |
| MapStartupService.load / MapDataLoader.load | @stateful（IO） @async | 启动单次 | 返回 error（Go）；TS 原实现部分 process.exit（候选清理 007） |
| RuntimeMapTableBuilder / StopsIndexBuilder | @pure | 可并发 | 启动时构造表 |
| MapDlcRuntime | @stateful | 单事件循环 | 状态快照只读；变更需串行 |
| MapDlcHotReloader.poll | @stateful @async | 串行 | 30s 轮询；变化时回调重建（异常语义见 §6） |
| TileIndexBuilder.build | @pure（除日志） | 可并发 | 结果发布后只读 |
| TileCache | @stateful | 需锁（@threadsafe） | 4000 条上限；地图重建 clear |
| MapTileService | @stateful @cached | @threadsafe（缓存需锁） | getTile/rebuild/currentEtag/handle |
| MapAssetService | @stateful（只读文件系统） | @threadsafe | 仅 basename/防穿越；缺失 404 |
| MapHttpApi | @stateful（读取运行期状态） | 只读并发 | HTTP 层多并发；search 读取 cities/companies/usableNodes |
| SpriteSheetBuilder.build | @async（图片 IO） | 可并发 | 缺失 png → error |
| SpriteSheetWriter | @stateful（写文件） | 单写者 | |
| MapDomain | 聚合（无自身状态） | 依赖各 provider | P4 依赖注入入口 |

## 5. 清理 / 缺陷候选（对应 REQ-MAP §6）

| 候选 ID | 类型 | 接口落点 | 说明/建议 |
|---|---|---|---|
| REQ-CLEANUP-MAP-001（dividers 死代码） | cleanup | MapGeoJsonMappedData.dividers、DividerInput | 生成但不装配；P3 不要求实现；P2 决定删除，接口保留注释说明 |
| REQ-CLEANUP-MAP-002（divider 拆分死代码） | cleanup | RoadFeature/MapGeoJsonConverter 注释 | 不建模为接口方法；P2 删除 |
| REQ-CLEANUP-MAP-003（/api/meta 未消费 + bounds 语义） | cleanup | MapHttpApi.meta、MapMetaResponse.bounds | 保留则修正 bounds 为“地图范围”；否则 P2 删除 API |
| REQ-CLEANUP-MAP-004（country feature 未消费） | cleanup | CountryFeature | P2 删除或标注预留 |
| REQ-CLEANUP-MAP-005（瓦片属性冗余） | cleanup | TileFeatureProperties、TilePropertyPolicy.requiredPropertyNames | P3 可按必需集裁剪；保留 w/type/roadType/secret/poiType/sprite |
| REQ-CLEANUP-MAP-006（lineOffset degrees 语义） | cleanup（实现怪异） | RoadFeature（分向车道几何）说明；§9 问题 3 | 语义是“游戏坐标平移 halfOffset”；P2 在需求写清单位，Go 可显式坐标运算 |
| REQ-CLEANUP-MAP-007（readMapData 内 process.exit） | cleanup | MapDataLoader.load / MapStartupService @errors | Go 必须返回 error；P3 记为“启动 fatal”而非可测试退出 |
| REQ-CLEANUP-MAP-008（热更新无 try/catch 风险） | cleanup/风险 | MapDlcHotReloader.poll | P2 需求明确：失败保持旧状态并记录错误，Go 实现需 recover |
| REQ-CLEANUP-MAP-009（roadWidthMapM 量纲疑问） | cleanup/待验证 | RoadWidthCalculator.roadWidthMapM | P2 用真实截图/瓦片验证宽度；若过宽需改公式（影响 style 契约） |
| REQ-BUG-MAP-CAND-001（merge 属性取链首） | bug 候选 | RoadMergeService.mergeRoadPieces | P2 真实瓦片目视对照；修复=按属性最严格拆分分组或每段保留 properties |
| REQ-BUG-MAP-CAND-002（exit 仅 ATS） | bug/限制 | ExitFeature | P2 明确“已知限制”或补 ETS2 |
| REQ-BUG-MAP-CAND-003（sprites 1x=2x） | bug 候选 | SpriteSheetArtifact、SpriteSheetWriter | P2 核实图标显示尺寸；若需真正 2x 生成则改生成器 |
| REQ-BUG-MAP-CAND-004（@2x 契约稳定性） | 边界 | SpriteSheetArtifact.json2x/png2x | 契约只固定 schema；允许将来生成真正 @2x，测试不得固定内容相等 |

## 6. 失败 / 降级行为与 @pending

### 6.1 行为表（REQ-MAP-052；接口暴露点）

| 场景 | 行为 | 接口暴露点 | 分类 |
|---|---|---|---|
| parser JSON 缺失（任一必需 key） | 启动致命；Go：load 返回 error；TS 现行 process.exit(1) | MapStartupService.load / MapDataLoader.load；MapDataFailure.kind=missingParserJson | fatal |
| parser JSON 损坏 | 启动致命（JSON parse error） | 同上 kind=corruptParserJson | fatal |
| 道路/预制件引用缺失节点 | 启动致命（assert） | 同上 kind=missingReference | fatal |
| usa-map.geojson 缺失/损坏 | 启动致命 | MapStartupService；kind=missingGeoJson/corruptGeoJson | fatal |
| sprites 缺失 | 降级：/sprites* 404，地图可用 | MapAssetService.getSpriteAsset → 404 | 降级 |
| roundabouts 缺失 | 降级：空环岛数据（warn） | MapStartupData.degradations kind=missingRoundabouts | 降级 |
| game.log 缺失/无 mounted 行 | 降级：显示全部州 | MapDlcRuntime.state(mountedFiles=null) | 降级 |
| 运行中 DLC 变化 | ≤30s 重建 tiles/routes/stops + 广播 mapdata；失败语义见 CLEANUP-008 | MapDlcHotReloader、MapDataChangedMessage、MapDataChangedEvent | 正常/风险 |
| tile index 为空 | 所有瓦片 204 | MapTileService.getTile→null；handle→204 | 边界 |
| /api/meta 无 city | bounds=[180,90,-180,-90] | MapMetaResponse.bounds | 边界 |
| z>15 / x/y 越界 | 待定：预计 204；若底层抛错→500（P3 固定） | TileCoordinateMath.isIndexableZoom / MapTileService.handle | @pending |
| 构建失败 | MapBuildFailure（分类+原因+报告 URL），不 crash launcher | MapBuilder.build→MapBuildResult.failure | 正常 |

### 6.2 @pending 待对齐清单（写接口时已知未定稿）

| # | 依赖 | 内容 |
|---|---|---|
| 1 | REQ-UIAPI | 地图 HTTP 路由注册/状态码/错误 JSON 格式（400/409/500）；本文件只声明 MapHttpApi 方法与响应体 |
| 2 | REQ-UIAPI | mapdata WS 消息的传输与订阅（本文件只声明负载 MapDataChangedMessage） |
| 3 | REQ-UIAPI | settings.mapDlc 持久化与 PUT 语义（本文件只声明 MapSettingsView 只读子集） |
| 4 | REQ-PLAT | FileStore / CommandRunner 的平台实现（本文件只声明能力接口） |
| 5 | REQ-LAUNCH | 构建进度 UI（phase/fraction）展示契约 |
| 6 | REQ-WEB | MapLibre style 归属：客户端 JS 组装 vs Go 服务端下发（D2 决定 Web 资产保留；本文件同时给出 MapLibreStyleProvider 契约供两条路径） |
| 7 | REQ-WEB | junction/主题渲染细节引用 navigation.ts/re web.ts；本文件只声明 style/source-layer/layer id |
| 8 | REQ-SERVER | MapDomain 的依赖注入接线与启动顺序 |
| 9 | REQ-GEN（待建） | generator 内部算法（graph 构建、coalescing 细节、命令全部选项）；本文件只固定产物与 CLI 契约 |
| 10 | REQ-TEL | /api/search 与 company 数据依赖遥测可用性（usableNodes）——服务端组合点 |

## 7. Go 机械翻译规则（地图域补充；通用规则见 INTERFACE-MAP-NAV §3）

| TS 声明 | Go 目标 | 备注 |
|---|---|---|
| GeoJSON 数据接口（MapGeoJson/Feature/Properties） | struct + encoding/json tags | 坐标 [2]float64；properties 用指针字段表达可选 |
| bigint 字段（startNodeUid/prefabUid/itemUid/uid） | string（JSON 十六进制）或 uint64 + 自定义 marshal | artifact 结构体里用 string；内存数据用 uint64 |
| GraphJson（entries 数组） | []GraphJsonEntry + 自定义 Unmarshal/Marshal | distance 序列化四舍五入 2 位；BigInt hex；Set→[]string；Map→entries |
| TileLayerData / MapLibre filter/paint | any / json.RawMessage | 不透明，禁止在 Go 接口层解释 |
| TileHttpResponse（判别联合） | status int + 指针 payload/etag 字段，或四类结果结构+type 字段 | Go 侧用 struct + Status 常量；HTTP 层映射 |
| StaticAssetResponse | struct{Status int; Payload []byte; ContentType string} | 403/404 分支无 payload |
| FileStore/CommandRunner | interface（os/exec 实现） | P4 依赖注入；测试用内存实现 |
| SpriteSheetBuilder（图片） | interface + image 库实现（P4 选库） | 契约只固定 PNG 字节/坐标表；不得固定压缩字节 |
| MapLibreStyle | struct + json.Marshal（version/sprite/sources/layers） | 表达式 JsonValue；Go 用 json.RawMessage |
| @pure 方法 | 普通函数/无接收者 | 可并发测试（go test -race） |
| @stateful+@threadsafe（TileCache/MapTileService/MapDlcRuntime） | struct + sync.Mutex/RWMutex | 明确锁粒度；快照返回只读拷贝 |
| @cached（TileCache） | LRU + clear 语义 | 4000 上限；重建 clear |
| generator CLI 契约 | 纯函数生成 args + exec 注入 | 产品固定三命令；退出码语义 0/1/2 |
| 失败 fatal（启动） | load 返回 error，由 main 决定退出码 | 禁止 interface 方法内 process.exit（CLEANUP-007） |

## 8. P1 测试证据索引

| 工作包 | 测试文件 | 覆盖地图域 REQ |
|---|---|---|
| WP2 libs/map | constants.test.ts / projections.test.ts / roads.test.ts / labels.test.ts / prefabs.test.ts / prefabs-real-data.test.ts / linestring.test.ts / point-rbush.test.ts / get-common-item.test.ts / routing.test.ts | 005/006/015/018/046/050 等（类型/枚举/投影/道路分类） |
| WP5 generator | commands-map-graph.test.ts / commands-spritesheet.test.ts / geo-json-map-prefabs.test.ts / geo-json-map-synthetic.test.ts / geo-json-map-real.test.ts / geo-json-small.test.ts / graph-synthetic.test.ts / graph-real.test.ts / graph-support.test.ts / index.test.ts / path-helpers-empty-home.test.ts | 003..020（产物 schema/coalescing/dlcGuard/graph/sprites/CLI） |
| WP7 server | http-routes.test.ts / dlc-timers.test.ts / routing.test.ts / harness.ts / bootstrap-defaults.test.ts | 022..045/048/052（加载/瓦片/DLC/HTTP/style 契约） |
| WP6 launcher | launcher-map-voice.test.ts / launcher-flow.test.ts / launcher-setup.test.ts | 001/002（构建流水线/目录布局/失败） |
| WP8 web | tests/web/*（style/城市标签/mapdata 处理） | 030/040/043（客户端消费契约） |

注：WP5/WP7 任务卡在 P1 仍为 in_progress，测试文件已落盘；lead 验收后如有改名由 P2 回填。

## 9. 开放问题与缺口

1. **瓦片越界/超 zoom**：z>15 或 x/y 越界时 geojson-vt 的行为（204 vs 500）未实测；TileCoordinateMath.isIndexableZoom/MapTileService.handle 已留口，P3 必须固定。
2. **mergeRoadPieces 属性取链首**（BUG-CAND-001）：需要真实瓦片目视对照决定是否修复；修复会改变 TileFeatureProperties 的 roadType/w 语义。
3. **roadWidthMapM 量纲**（CLEANUP-009）：LANE_M(=4.5) × MAP_M_PER_GAME_M(≈19.76) 的视觉宽度需要用真实截图验证；若过宽会同时影响 REQ-MAP-047/040 契约。
4. **sprites 1x/2x 相同**（BUG-CAND-003/004）：pixelRatio=2 与 1x 复制是否产品意图待确认；接口只固定 schema，允许将来生成真正 @2x。
5. **/api/meta 的 bounds** 只是城市点包围盒且无客户端消费（CLEANUP-003）；保留需修语义，删除需同步 REQ-MAP-042。
6. **country feature 未消费**（CLEANUP-004）；**exit 仅 ATS**（BUG-CAND-002）需 P2 明确限制/补全。
7. **readMapData process.exit 与热更新无 try/catch**（CLEANUP-007/008）：Go 版必须改为 error/保持旧状态；需要 P2 写进需求（本接口已按 error 语义声明）。
8. **MapLibre style 归属**：客户端 JS 组装（D2 现状）还是 Go 服务端下发 MapLibreStyle？两条路径接口已给，P2 需决定由哪个域实现（REQ-WEB vs REQ-MAP）。
9. **mapdata 消息与 HTTP 状态码**：传输与错误格式属 REQ-UIAPI（§6.2 #1/#2）；本文件只声明负载与响应体。
10. **MapDomain 接线**：P4 依赖注入与启动顺序（先 build/加载 → DLC → 瓦片 → HTTP）需 REQ-SERVER 接口定稿后补齐。
11. **ETS2 产品路径不存在**（产品固定 USA）：MapKind 保留 europe，但 generator/server 产品路径固定 usa；若 P4/P6 支持 ETS2 需补 ETS2 产物契约（大批注记/限速/投影）。
12. **generator 内部算法**（graph 构建、coalescing 细节、extra-labels 等）：本文件只固定产物与 CLI 契约；REQ-GEN 接口文件待建，避免本文件越界。
13. **缓存一致性**：TileCache/MapTileService 在 DLC 重建后 clear + 新 ETag；客户端依赖 304 重验证——接口已声明，但“重启后浏览器立即取新瓦片”的验收需 WP7 用例覆盖（已有 revalidate 用例）。
14. **错误文本**：MapBuildFailure.reason 面向用户且含动态数字/路径；P3 断言建议用模式匹配（阶段名/关键词）而非全文相等，除非 P2 固化文案。

## 10. 统计与自检

- map.ts：1363 行；106 interface；23 type；49 契约常量；76 方法签名；@req REQ-MAP 52/52（全部有显式标签）；与 navigation.ts 交叉 refs：REQ-NAV-047/054。
- INTERFACE-MAP-MAP.md：271 行 / ~2.5k 词 / 21.8 KB。
- 校验：cd src && npx tsc --noEmit --strict ... map.ts → 0 error；无 backtick/控制字符；无与 navigation.ts 重复声明（共享类型仅 import/re-export，tsc 通过）。
- task-24 清单自检：
  - [x] MapDataLoader（parser JSON 加载与启动就绪契约）：MapStartupService/MapStartupLoader/MapFileSource/ParserJsonFiles/MapBuildStateStore/MapReadinessChecker。
  - [x] GeoJsonArtifact（8 类 feature schema+字段，语言中立结构）：MapGeoJsonFeature 家族 + GeoJsonSerializer。
  - [x] GraphArtifact（graph/serviceAreas/Neighbors schema）：GraphJson/GraphJsonNeighbor/GraphJsonServiceArea + Serializer/Reader。
  - [x] TileService（mergeRoadPieces/geojson-vt/vt-pbf/cache//tiles 200/204/304/404/错误）：TileIndexBuilder/RoadMergeService/TileEncoder/TileCache/MapTileService/TileHttpResponse。
  - [x] DlcGuardService（检测/过滤/owned-all/热更新通知）：GameLogDlcDetector/MapDlcRuntime/MapDlcHotReloader/MapDataChangedMessage。
  - [x] MapScale（MAP_SCALE/MAP_M_PER_GAME_M/roadWidthMapM/距离换算）：MapScaleService/RoadWidthCalculator + navigation.ts 常量。
  - [x] MapHttpApi（/api/meta/cities/mapdlc/search/sprites/maplibre 静态，与 REQ-UIAPI 边界标注）：MapHttpApi/MapStaticHttpApi/MapAssetService + §6.2 pending。
  - [x] MapStyleContract（MapLibre style/source/layer/sprite URL 契约）：MapLibreStyle/Provider/Layer/Source + MAPLIBRE_* 常量。
  - [x] 可机械翻译 Go interface：§7 翻译规则；数值/单位/误差语义：§1.2/§7；待对齐：§6.2。
- 维护：P3 把 TBD-IF-MAP-xxx 固化为 Go 测试名；REQ-MAP 或 server map 段变更必须同步本文件 §3/§6 与 map.ts 的 @req 标签；接口签名变更需 P2 评审记录。

---

**task-65 收口记录（C5，2026-12-03）**

| map.ts C5 指标 | 前 | 后 |
|---|---|---|
| methods | 78 | 78 |
| purity-missing | **20** | **0** |
| units-missing | **7** | **0** |
| coords-missing | **2** | **0** |

- purity 20：FileStore 9 个方法（@stateful）、CommandRunner.run（@stateful）、MapFileSource 3 个（@pure）、SpriteSheetBuilder.build（@stateful）、SpriteSheetWriter.write（@stateful）、MapAssetService 3 个（@stateful）、MapStartupService.load（@stateful）、MapDomain.projection（@pure）。
- units 7：FileStore.statMtimeMs（milliseconds）、TileLayerPlanner.planLayers（zoom）、TileIndexBuilder.build（pixel）、TileCoordinateMath.isIndexableZoom（zoom）、TilePropertyPolicy.withRoadWidth（mapMeters）、MapDlcHotReloader.poll（milliseconds）、RoadWidthCalculator.laneCount（count）。
- coords 2：RoadMergeService.endpointKey（lngLat）、TileCoordinateMath.lngLatToTile（lngLat）。
- C4 保持 100%（REQ-MAP 52/52）；tsc --strict 全部接口文件 0 error；C2 map 参与项（MapDlcMode/MapGeoJsonConverter/SPRITE_PIXEL_RATIO/基础类型）不在本任务处理范围，仍按 INTERFACE-INDEX §3 登记。
