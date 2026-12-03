# INTERFACE-MAP-NAV — 导航域接口索引与追踪（P2-W2c 草案）

| 项目 | 值 |
|---|---|
| 状态 | 草案（2026-12-03，nav agent；任务 task-21） |
| 接口文件 | docs/refactor/05-interfaces/navigation.ts |
| 需求依据 | docs/refactor/04-requirements/REQ-NAV.md（55 REQ）、REQ-MAP.md（导航消费面 20 REQ） |
| 测试依据 | TRACEABILITY-NAV.md、TRACEABILITY-MAP.md（P1 映射）；P3 Go 接口符合性测试（本文件 §7 规划） |
| 校验 | <code>cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/navigation.ts</code> → 0 error（2026-12-03） |
| 规则 | 每个可替换实现面一个 interface；方法必须带 @req/@units/@coords/@pure 或 @stateful；Go 侧同名 interface 必须能机械翻译（§6） |

## 1. 约定摘要

### 1.1 方法标注（所有接口方法均使用）

| 标注 | 含义（P3/P4 必须遵守） |
|---|---|
| @req REQ-xxx | 该方法覆盖的需求；用于双向追踪 |
| @units gameMeters/physicalMeters/mapMeters/miles/gameMinutes/realSeconds/degrees/radians/unitHeading/mps | 数值单位（禁止混用；Go 参数名建议带单位后缀） |
| @coords ats/ets2/lngLat/lcc | 坐标系/映射空间 |
| @pure | 纯函数：同输入同输出、无副作用、可并发（Go 可直接并发调用） |
| @stateful | 有内部状态：调用顺序影响结果；Go 侧为 struct 方法 + 明确生命周期 |
| @mutates | 修改参数/内部集合（仅与 @stateful 同现或注明 context 可变字段） |
| @async | Go 返回 (T, error) 并接受 context.Context（可能跨线程/进程/IO） |
| @threadsafe | 可并发调用；未标注则调用方串行化 |
| @cached | 有缓存；Go 实现必须保持相同可观察语义（REQ-NAV-003/034 等） |
| @errors | 显式错误条件；其余按“非法输入=error、未找到=零值/近似” |

### 1.2 接口组织（19 节）

| 节 | 内容 | 对外可替换面 | 覆盖 REQ |
|---|---|---|---|
| §0 | 单位/坐标别名 | — | 全局 |
| §1 | 线上枚举/字面量（值即契约） | — | NAV-052 等 |
| §2 | 契约常量（43 个） | — | NAV-003/032/040/053 等 |
| §3 | 投影/几何/尺度 | ProjectionService、BearingCorrection、GeoMath、MapScale | NAV-011/012/016、MAP-046/048/049/050 |
| §4 | 地图数据契约 | GraphAndMapData、MapDataLoader、LookupService、索引接口 | NAV-046、MAP-003/016/017/018/022/023/024/025 |
| §5 | DLC 守卫 | DlcGuardCatalog、DlcGuardPolicy | MAP-026/027/028、NAV-053 |
| §6 | 路由键/搜索 | RouteKeyCodec、RouteCostModel、RouteSearchService | NAV-001/002/003 |
| §7 | 路线/步骤模型 | Route、RouteStep、Maneuver 等（类型） | NAV-025/054 |
| §8 | 起点方向/线评分 | StartDirectionService、LineScoringService | NAV-011..017 |
| §9 | 路线生成 | RouteGenerationService、RouteGeometryService | NAV-004..010 |
| §10 | 步骤生成 | GuidanceService、RouteStepBuilder、PrefabManeuverCalculator、LaneGuidanceRefiner | NAV-018..025 |
| §11 | 搜索 | SearchService、SearchRequestFactory、SearchRanking 等 | NAV-026..030 |
| §12 | 游戏状态/主题 | GameStateMapper | NAV-050/051 |
| §13 | 路线事件状态机 | RouteEventDetector、RouteEventAlgorithms | NAV-043..046 |
| §14 | 遥测/任务输入 | TruckTelemetry、JobState、Destination、Stop | NAV-032/033/035 |
| §15 | 导航会话 | NavigationSession + 纯算法面（StopOrdering/ProgressCalculator/TripPlanner/DeliveryTimingCalculator/RestPlanner/TimeZoneResolver/JunctionViewCalculator/TripProgressCalculator） | NAV-031..042 |
| §16 | 语音 | SpokenPhraseGenerator、VoiceCueScheduler、VoiceGuidance、VoiceOutput | NAV-037/038/039 |
| §17 | 设置与聚合入口 | NavigationSettings、NavigationDomain | NAV-031..041（设置面） |
| §18 | WS 消息负载 | StateMessage、PosMessage、RouteMessage、Arrived/Say/Notice/MapData | NAV-054 |

## 2. REQ 覆盖矩阵

### 2.1 REQ-NAV（55 条，全部覆盖）

> P1 证据：✅=TRACEABILITY-NAV 有直接 P1 测试；⚠=间接/缺口。P3 列：接口符合性测试计划 ID（TBD-IF-NAV-xxx 为“Go 接口/纯函数黄金测试”）。

| REQ | 接口/方法 | P1 证据 | P3 计划 |
|---|---|---|---|
| REQ-NAV-001 | RouteKeyCodec（create/assertValid/parse）、RouteKey/ParsedRouteKey | ✅ | TBD-IF-NAV-001 |
| REQ-NAV-002 | RouteSearchService.findRouteFromKey、RouteCostModel、RoutingContext、Neighbor/Neighbors | ✅ | TBD-IF-NAV-002 |
| REQ-NAV-003 | RouteSearchService（@cached/@threadsafe 注释） | ⚠ | TBD-IF-NAV-003 |
| REQ-NAV-004 | RouteGenerationService.generateRouteFromKeys、RouteWithLookup | ✅ | TBD-IF-NAV-004 |
| REQ-NAV-005 | RouteStep(ARRIVE)、ManeuverBanner（语义注释） | ✅ | TBD-IF-NAV-005 |
| REQ-NAV-006 | RouteGenerationService.generateRoutes、StartDirectionResult | ✅ | TBD-IF-NAV-006 |
| REQ-NAV-007 | RouteGenerationService.reroute、RouteWithLookup.rerouteInfo | ✅ | TBD-IF-NAV-007 |
| REQ-NAV-008 | RouteGenerationService.addWaypoint、RouteDetour | ✅ | TBD-IF-NAV-008 |
| REQ-NAV-009 | RouteGenerationService.buildRouteFromNodeUids | ✅ | TBD-IF-NAV-009 |
| REQ-NAV-010 | RouteGeometryService（combine/slice/lookup/consistent） | ✅ | TBD-IF-NAV-010 |
| REQ-NAV-011 | ProjectionService、GeoMath.toPosAndBearing/fromPosAndBearing、TruckPose | ✅ | TBD-IF-NAV-011 |
| REQ-NAV-012 | LineScoringService.scoreLine、SCORE_LINE_DECAY_M | ✅ | TBD-IF-NAV-012 |
| REQ-NAV-013 | StartDirectionService.getDirectionOnRoad | ✅ | TBD-IF-NAV-013 |
| REQ-NAV-014 | StartDirectionService.getDirectionOnPrefab | ✅ | TBD-IF-NAV-014 |
| REQ-NAV-015 | StartDirectionService.getDirectionOnFerryPrefab | ✅ | TBD-IF-NAV-015 |
| REQ-NAV-016 | StartDirectionService.getRelativePositionOfPoint | ✅ | TBD-IF-NAV-016 |
| REQ-NAV-017 | StartDirectionService.calculateFromNodeAndDirection、DomainEventSink | ✅ | TBD-IF-NAV-017 |
| REQ-NAV-018 | GuidanceService.calculateSteps | ✅ | TBD-IF-NAV-018 |
| REQ-NAV-019 | RouteStepBuilder、RouteStepBuilderFactory、StepCost | ✅ | TBD-IF-NAV-019 |
| REQ-NAV-020 | PrefabManeuverCalculator、StepManeuver/LaneHint/ThenHint、LaneBranch/Lane | ✅ | TBD-IF-NAV-020 |
| REQ-NAV-021 | RoundaboutData/RoundaboutDesc/RoundaboutExit、RouteStepBuilder（环岛语义） | ✅ | TBD-IF-NAV-021 |
| REQ-NAV-022 | PrefabManeuverCalculator.trafficIcons、TrafficIcon | ✅ | TBD-IF-NAV-022 |
| REQ-NAV-023 | LaneGuidanceRefiner.refine | ✅ | TBD-IF-NAV-023 |
| REQ-NAV-024 | Ferry/FerryItem、RouteStepBuilder、PrefabManeuverCalculator（渡轮语义） | ✅ | TBD-IF-NAV-024 |
| REQ-NAV-025 | RouteStep/RouteSegment/StepManeuver、StepCost | ✅ | TBD-IF-NAV-025 |
| REQ-NAV-026 | SearchRequestFactory.createSearchRequest、SearchRequest | ✅ | TBD-IF-NAV-026 |
| REQ-NAV-027 | SearchService.search、SearchDataProvider、SearchSortable | ✅ | TBD-IF-NAV-027 |
| REQ-NAV-028 | SearchService.searchPoi/synthesizeSearchResult、SearchSearcherOptions/Reducer | ✅ | TBD-IF-NAV-028 |
| REQ-NAV-029 | SearchBasePropertiesCalculator、RelativeTruckInfoMapperFactory、SearchResult/SearchBaseProperties | ✅ | TBD-IF-NAV-029 |
| REQ-NAV-030 | SearchRanking.compare、SearchSortable | ✅ | TBD-IF-NAV-030 |
| REQ-NAV-031 | NavigationSession（add/remove/clear/replan 命令）、StopOrdering.orderStops、LegPlanner.planLeg、NavigationSettings | ✅ | TBD-IF-NAV-031 |
| REQ-NAV-032 | ProgressCalculator.computeProgress、RouteProgress、NavigationSession.handleTelemetryFrame | ✅ | TBD-IF-NAV-032 |
| REQ-NAV-033 | TripPlanner（tripPlan/calibrateEta）、TripPlan、EtaSettings、ETA_* 常量 | ✅ | TBD-IF-NAV-033 |
| REQ-NAV-034 | TimeZoneResolver、TimeZoneInfo、BASE_TZ_MIN | ✅ | TBD-IF-NAV-034 |
| REQ-NAV-035 | DeliveryTimingCalculator.compute、DeliveryTiming、JobState | ✅ | TBD-IF-NAV-035 |
| REQ-NAV-036 | RestPlanner（compute/realWaitText/formatMinutes）、RestPlan、RestSettings | ✅ | TBD-IF-NAV-036 |
| REQ-NAV-037 | SpokenPhraseGenerator（spokenDistance/Sign/Turn/Lanes） | ⚠ | TBD-IF-NAV-037 |
| REQ-NAV-038 | VoiceCueScheduler、VoiceGuidance、VoiceSettings、VoiceOutput、VOICE_* 常量 | ⚠ | TBD-IF-NAV-038 |
| REQ-NAV-039 | NavigationSession（到达/过站语义，ARRIVAL/STOP_PASS 常量）、VoiceGuidance | ⚠ | TBD-IF-NAV-039 |
| REQ-NAV-040 | NavigationSession.handleTelemetryFrame（偏航语义）、RerouteTrigger、OFF_ROUTE_* 常量 | ⚠ | TBD-IF-NAV-040 |
| REQ-NAV-041 | JunctionViewCalculator、JunctionInfo/JunctionApproach/JunctionSettings、JUNCTION_* 常量 | ⚠ | TBD-IF-NAV-041 |
| REQ-NAV-042 | TripProgressCalculator（tripProgress/jobProgress） | ⚠ | TBD-IF-NAV-042 |
| REQ-NAV-043 | RouteEventDetector/RouteEventDetectorFactory/RouteEventEmitter/Options | ✅ | TBD-IF-NAV-043 |
| REQ-NAV-044 | RouteEventAlgorithms.isTruckOnRoute、TruckOnRouteContext、ExpectedItem | ✅ | TBD-IF-NAV-044 |
| REQ-NAV-045 | RouteEventAlgorithms.arrayIndexToRouteIndex | ✅ | TBD-IF-NAV-045 |
| REQ-NAV-046 | RouteEventAlgorithms.calculateLocation、BoxSpatialIndex/RoadAndPrefabIndexEntry | ✅ | TBD-IF-NAV-046 |
| REQ-NAV-047 | MapDataLoader.load、GraphAndMapData、NavigationMappedData | ✅ | TBD-IF-NAV-047 |
| REQ-NAV-048 | SignIndexEntry、Sign/SignDescription（解析规则见 REQ-MAP-048） | ✅ | TBD-IF-NAV-048 |
| REQ-NAV-049 | PoiIndexEntry、Poi（过滤规则见 REQ-MAP-049） | ✅ | TBD-IF-NAV-049 |
| REQ-NAV-050 | GameStateMapper.toGameState、GameState | ✅ | TBD-IF-NAV-050 |
| REQ-NAV-051 | GameStateMapper.toThemeMode、ThemeMode | ✅ | TBD-IF-NAV-051 |
| REQ-NAV-052 | BranchType 枚举、RoundaboutBranchType/Non* 别名 | ✅ | TBD-IF-NAV-052 |
| REQ-NAV-053 | STALE_BINDING_TIMEOUT_MS、PAIRING_CODE_TTL_MS | ⚠ | TBD-IF-NAV-053 |
| REQ-NAV-054 | NavigationServerMessage 及其负载、ActiveRoute/ActiveRouteStep、NavigationEvent | ⚠ | TBD-IF-NAV-054 |
| REQ-NAV-055 | BearingCorrection（见 §5） | ⚠（缺陷域） | TBD-IF-NAV-055 + REQ-BUG-2 P5 黄金样本 |

统计：55/55 REQ 均有接口映射；P1 直接证据 45 条 ✅（依 TRACEABILITY-NAV 口径）、间接/缺陷域 10 条 ⚠（003/037-042/053-055）。

### 2.2 REQ-MAP（导航消费面 23 条；MAP-014 标注为不属导航）

| REQ-MAP | 接口/类型 | P1 证据 | P3 计划 |
|---|---|---|---|
| MAP-003 | Node/Road/RoadLook/Prefab/PrefabDescription/Poi/Sign/CompanyItem/City/Country/Ferry 类型 | ✅ | TBD-IF-MAP-003 |
| MAP-004 | Prefab 类型（几何契约消费） | ✅ | TBD-IF-MAP-004 |
| MAP-005 | Prefab/PrefabDescription（polygon/lane 消费） | ✅ | TBD-IF-MAP-005 |
| MAP-006 | Road/RoadLook/RoadType/MapAreaColor（仅消费面） | ✅ | TBD-IF-MAP-006 |
| MAP-007 | Ferry/FerryConnection/FerryItem | ✅ | TBD-IF-MAP-007 |
| MAP-014 | （不属导航：generator coalescing；本接口不声明） | — | 见 REQ-GEN/REQ-MAP |
| MAP-015 | SignIndexEntry/RoadAndPrefabIndexEntry 的 guard 字段语义 | ✅ | TBD-IF-MAP-015 |
| MAP-016 | GraphData/Neighbors/Neighbor | ✅ | TBD-IF-MAP-016 |
| MAP-017 | Neighbor（distance/duration/direction/dlcGuard/isOneLaneRoad/isFerry） | ✅ | TBD-IF-MAP-017 |
| MAP-018 | ServiceArea/facilities/description、Stop | ✅ | TBD-IF-MAP-018 |
| MAP-021 | MapDataKey/MappedDataForKeys/NavigationMappedData（边界） | ✅ | TBD-IF-MAP-021 |
| MAP-022 | MapDataLoader.load（启动加载契约；错误模型见注释） | ⚠ | TBD-IF-MAP-022 |
| MAP-023 | NavigationMappedData 字段清单 | ✅ | TBD-IF-MAP-023 |
| MAP-024 | City/Country/CompanyItem（运行时映射的数据源） | ✅ | TBD-IF-MAP-024 |
| MAP-025 | ServiceArea/Stop（stops 索引） | ✅ | TBD-IF-MAP-025 |
| MAP-026 | DlcGuardCatalog、MountedDlcState、所有 guard 常量说明 | ✅ | TBD-IF-MAP-026 |
| MAP-027 | DlcGuardPolicy.usableNodes | ✅ | TBD-IF-MAP-027 |
| MAP-028 | DlcGuardPolicy.enabledGuards（owned/all 语义） | ✅ | TBD-IF-MAP-028 |
| MAP-046 | MapScale.mapMPerGameM、MAP_M_PER_GAME_M | ⚠ | TBD-IF-MAP-046 |
| MAP-047 | MapScale + LANE_M（宽度仅地图域；导航只读常量） | ⚠ | TBD-IF-MAP-047 |
| MAP-048 | MapScale（physical/game/miles 换算）、MAP_SCALE | ✅ | TBD-IF-MAP-048 |
| MAP-049 | GeoMath.distanceMeters、EARTH_RADIUS_M | ⚠ | TBD-IF-MAP-049 |
| MAP-050 | ProjectionService、LccProjectionParams、LENGTH_OF_DEGREE | ✅ | TBD-IF-MAP-050 |

注：REQ-MAP 的瓦片（031..041）、HTTP 地图 API（042..045）、DLC 运行期热更新（029/030）属服务端/地图域接口（REQ-UIAPI / 后续 INTERFACE-MAP-MAP），不在 navigation.ts；已列在 §7 缺口。

## 3. Go 机械翻译规则（P4 评审检查表）

| TS 声明 | Go 目标 | 备注 |
|---|---|---|
| <code>export interface X { ... }</code> | <code>type X interface { ... }</code> | 纯方法集合；字段接口 → struct |
| <code>export interface X { readonly a: T }</code>（数据） | <code>type X struct { A T }</code> | 数据载体用 struct；只读=约定不导出 setter |
| <code>readonly a?: T</code> | <code>A *T</code> 或 <code>A T; HasA bool</code> | 区分“缺省”与零值时必须用指针/可选包装 |
| <code>bigint</code>（NodeUid） | <code>uint64</code> | JSON 编解码必须用十六进制字符串（自定义 UnmarshalJSON） |
| <code>ReadonlyMap&lt;K,V&gt;</code> | <code>map[K]V</code>（对外只读） | 不导出写入；发布后不再修改 |
| <code>ReadonlySet&lt;T&gt;</code> | <code>map[T]struct{}</code> | 提供 Contains/Add 内部方法 |
| <code>readonly T[]</code> | <code>[]T</code> | 文档注明调用方不得修改 |
| <code>T | U</code>（数据联合） | struct + Discriminator 字段（如 <code>Kind</code>）+ 各变体字段 | 如 RawRoute（Success bool）、StepManeuver（Direction 决定） |
| 字面量联合（Mode/Direction/MapKind/RoadType/...） | <code>type Mode string</code> + const 常量 | 值即契约；非法值由校验函数返回 error |
| numeric enum（BranchType/PoiType/ScopeType/ItemType/MapAreaColor） | <code>type BranchType int</code> + const | 值不可改（线上协议） |
| <code>Promise&lt;T&gt;</code>（@async） | <code>func ... (..., context.Context) (T, error)</code> | 超时/取消应透传 context |
| 回调参数 <code>(t: T) => void</code> | <code>func(T)</code> | @stateful 回调需文档注明调用线程/锁 |
| <code>RouteEventEmitter.on(...) =&gt; () =&gt; void</code> | <code>Subscribe(...) (unsubscribe func())</code> | Go 可用 channel 或回调；语义必须一致（同步/顺序） |
| 泛型 <code>PointSpatialIndex&lt;T&gt;</code> | <code>type PointSpatialIndex[T any] interface</code>（Go 1.18+） | 若 P4 目标 Go 版本更低 → 拆为具体类型（Barrier 记录） |
| <code>undefined</code> 返回 | <code>(T, bool)</code> 或 <code>*T</code> | 按方法 @errors 说明选择；不得用零值冒充“无” |
| <code>Record&lt;K,V&gt;</code> | <code>map[K]V</code> | |
| 常量 <code>export declare const</code> | <code>const</code>（数值/字符串） | 浮点常量保留全精度（如 MAP_M_PER_GAME_M 值由启动计算则用变量） |
| @pure 方法 | 普通函数/无接收者方法 | 禁止访问全局可变状态；可并发 |
| @stateful 方法 | struct 方法 + 生命周期说明 | 非 @threadsafe → 文档标注“调用方串行化” |
| @cached 方法 | 显式缓存 struct + 失效规则 | 缓存键/容量/TTL 须与需求一致 |

## 4. 状态 / 线程 / 异步语义矩阵

| 接口 | 语义 | 线程 | 说明 |
|---|---|---|---|
| GeoMath / MapScale / BearingCorrection / ProjectionService | @pure | 安全并发 | 无状态工具 |
| RouteKeyCodec / RouteCostModel / RouteGeometryService | @pure | 安全并发 | 纯算法 |
| LineScoringService / StartDirectionService / PrefabManeuverCalculator / LaneGuidanceRefiner / RouteEventAlgorithms | @pure（+可选事件上报） | 安全并发（sink 需实现线程安全或由调用方串行） | 内部去重标记仅影响上报次数 |
| GuidanceService.calculateSteps | @pure（仅日志） | 安全并发 | |
| SearchRequestFactory / RelativeTruckInfoMapperFactory / SearchBasePropertiesCalculator / SearchRanking / GameStateMapper / StopOrdering / ProgressCalculator / TripPlanner / DeliveryTimingCalculator / RestPlanner / TimeZoneResolver / JunctionViewCalculator / TripProgressCalculator / SpokenPhraseGenerator | @pure | 安全并发 | P3 黄金测试重点 |
| MapDataLoader.load | @async @stateful（IO） | 由实现保证线程安全 | Go 返回 error；TS 现实现会进程退出（cleanup） |
| LookupService / SearchDataProvider | @stateful @cached | 应线程安全（读多写一次） | 懒加载/缓存 |
| RouteSearchService.findRouteFromKey | @async @stateful @cached | @threadsafe | 线程池+缓存（4 worker/地图，LRU1000/TTL10m） |
| RouteGenerationService.* | @async（routing 调用）@stateful（sink 去重） | 单路线串行；跨路线可并发（routing 安全） | 事件上报为副作用 |
| RouteStepBuilder / RouteStepBuilderFactory | @stateful @mutates | 非线程安全 | 每条路线一个实例，build 后状态清空 |
| SearchService | @async @stateful（Fuse 索引） | 读并发安全（索引构建后只读） | searcher/reducer 可并发 |
| RouteEventDetector / RouteEventDetectorFactory | @stateful @mutates | 单事件循环串行 | 内部遥测监听器注册/取消 |
| NavigationSession | @stateful @mutates | 非线程安全（单线程事件循环） | 命令/遥测/查询均串行；快照只读 |
| VoiceCueScheduler / VoiceGuidance | @stateful | 串行 | 去重集合/lastSpokenAt |
| VoiceOutput | @stateful（IO） | 由实现保证 | PC TTS 或 WS 广播 |

## 5. REQ-BUG-2 接口位（BearingCorrection）详细规格

- 接口：<code>BearingCorrection</code>（§3，navigation.ts 内 @req REQ-BUG-2/REQ-NAV-055）。
- 必备方法：
  1. <code>meridianConvergenceDegrees(lngLat): Degrees</code> — 公式法：γ = n·(lng − 96°)，n ≈ 0.6304776973154274（ATS LCC 参数）。中央经线 -96° 处 γ=0。
  2. <code>gridBearingToTrueBearing(gridBearing, pos): BearingDegrees</code> — true = normalize(grid + γ)。
  3. <code>unitHeadingToGridBearing(h): BearingDegrees</code> — 插件 heading(0..1) → 格网方位角。
  4. <code>convergenceByProjection(pos, projection): Degrees</code> — 数值法：pos 与 pos+100 格网北两次投影后的方位差（用于与公式法交叉验证）。
- 消息层接口位：<code>PosMessage</code> 现声明 <code>h</code>（格网 heading）+ <code>trueBearing?</code>（修正后真方位角）；<code>StateMessage</code> 的导航负载不含 bearing，但前端 60Hz 路径使用 pos.trueBearing。P4 必须实现该字段并在收到插件帧时计算。
- 样例（ATS）：lng=-118.24 → γ=0.6304777×(-22.24)≈-14.02°；lng=-112.07 → γ≈-10.13°；lng=-96 → 0。真实直行样本（357 条）：trueBearing-gridHeading = -14.9939°±0.6848°；按公式修正后残差 0.0089°±0.3250°；P5 验收：直线样本 |residual| < 1.5°。
- 平台差异：ETS2 的 LCC 参数/收敛角公式待确认（P2 开放问题）；接口 <code>ProjectionService.params</code> 已提供 ETS2 参数位，BearingCorrection 的 ATS 模型（n）需按地图扩展。

## 6. 机械翻译检查清单（P4 逐项打勾）

1. [ ] 每个 <code>export interface</code>（166 个）在 Go 侧有同名 interface 或 struct（INTERFACE-MAP 全表登记）。
2. [ ] 214 个导出声明（166 interface + 43 type + 5 enum）无遗漏；无 Go 侧新增/删除公开符号。
3. [ ] 55 条 REQ-NAV + 22 条 REQ-MAP 消费面在 Go 侧有测试（TBD-IF-*）且通过。
4. [ ] 单位/坐标系与 JSDoc 注解一致（抽查：所有函数参数以 @units/@coords 标注；Go 命名带单位后缀）。
5. [ ] 每个 @pure 方法在 Go 侧不访问包级可变状态（可用并发测试验证）。
6. [ ] 每个 @stateful 方法的生命周期在 Go 文档写明（谁创建/何时销毁/是否并发安全）。
7. [ ] bigint/hex 编解码：NodeUid JSON/WS 一律十六进制字符串（uint64 溢出/前导零一致）。
8. [ ] 可选字段的“缺省 vs 零值”语义在 Go 用指针/布尔区分，并与 P1 行为一致。
9. [ ] @cached 语义：RouteSearchService 缓存 TTL/LRU 与 req 一致；Lookup/Search 缓存失效时机一致。
10. [ ] BearingCorrection 4 个方法全部实现，pos.trueBearing 出现在 WS 消息（REQ-BUG-2 验收）。
11. [ ] 所有枚举常量值与线上协议完全一致（BranchType/ItemType/MapAreaColor/PoiType/ScopeType）。
12. [ ] 常量值与 REQ-MAP/REQ-NAV 常量表一致（MAP_SCALE=20、LANE_M=4.5、OFF_ROUTE_M=40 等 43 个）。

## 7. 缺口与开放问题

1. **HTTP/WS 传输框架**不在本文件（REQ-UIAPI 接口文件负责）；本文件只声明导航消息负载（StateMessage 等）。P4 的 WS/HTTP 注册层需另一份接口。
2. **地图域非导航面**不在本文件：tiles（REQ-MAP-031..041）、地图 HTTP API（REQ-MAP-042..045）、DLC 热更新定时器（REQ-MAP-029/030）、generator 输出契约实现（REQ-MAP-003..021 的生成侧）应归后续 INTERFACE-MAP-MAP / INTERFACE-SERVER 文件；本文件只覆盖“导航消费面”。REQ-MAP 23 条子集见 §2.2。
3. **Web UI**（junction 渲染/地图 style/城市标签）属 REQ-WEB 接口；本文件只声明 junction 阈值纯函数与数据结构（JunctionViewCalculator）。
4. **语音引擎/PC TTS**属 REQ-PLAT 接口；本文件只声明 VoiceOutput sink 与短语生成/调度。
5. **detect-route-events 死分支**（toString symbol 分支，P1 豁免）：接口不声明、P3 不要求实现（REQ-CLEANUP）。
6. **REQ-NAV-003 缓存**：接口只声明语义；LRU/TTL 常量在常量表，P4 需实现并可测试（TBD-IF-NAV-003）。
7. **REQ-NAV-048/049**：sign/poi 的**解析规则**属 REQ-MAP-048/049（generator/loader 侧）；导航接口只声明消费的索引/条目结构。若 P2 要求导航模块内置解析，需在接口增补 Loader 方法（待评审）。
8. **ETS2 产品路径**：接口保留 MapKind='europe' 与 ETS2 参数位，但产品流水线固定 USA（REQ-MAP-002）；P4 若支持 ETS2 需补充 ETS2 限速/收敛角规则（REQ-MAP-050 开放问题）。
9. **pos.trueBearing 字段**：当前 TS 原实现 pos 只有 h（格网 heading）；本接口按 REQ-BUG-2 提出新增可选字段；P2 需确认客户端两处接入（AJ:685 10Hz 回退、AJ:1171 60Hz）的契约细节。
10. **StateMessage 的 game 字段**：原 WS state 中 game 为插件 game 对象；接口沿用 <code>TruckTelemetry['game']</code>；P4 保持字段结构（见 REQ-NAV-054/REQ-UIAPI）。
11. **junction zoom 上限**：JunctionApproach.targetZoom 的具体 clamp（baseZoom+0.4/+1.3、≤16.5、GEO_MPP_Z0 常数）在 REQ-WEB 定义；本接口只给出纯函数签名，P2 需决定实现归属（服务端还是静态 JS 资产）。
12. **NavigationDomain 聚合**是 P4 依赖注入入口；P2 TS 重实现可按此拆包，但文件级拆分（domain.ts/server.ts）需与其它域接口文件协调命名。

## 8. 统计与自检

- 接口文件：1990 行（task-48 迁移后）；直接声明 214 个导出（原 239，27 个 map-data schema 类型已改为 re-export）+ 20 个基础类型 re-export（libs 19 + map-data MapDataKey/MapPoint 等）；方法签名 125；@req 标签 244 处（REQ-NAV 55/55 + REQ-MAP 导航消费面）；@pending 0。
- REQ 覆盖：REQ-NAV 55/55（✅ 直接 P1 证据 45 条、⚠ 10 条）；REQ-MAP 导航消费面 22/22（其中 20 条按 §2.2 列示，MAP-014 不属导航、MAP-005 在类型面覆盖）。
- 校验：<code>tsc --noEmit --strict</code> 通过（0 error）；无 backtick 模板残留/控制字符（脚本检查）。
- 自检项：
  - [x] 语言中立：无 Node/浏览器专有类型（无 Buffer/EventEmitter/HTML 类型；事件源抽象为 TelemetryEventSource）。
  - [x] 可机械翻译：§3 规则覆盖全部 TS 构造；无 TS 特有装饰器/条件类型（仅 Exclude 别名，可由枚举子集替代）。
  - [x] 方法含单位/坐标系/纯函数或状态语义：所有方法至少一个 @pure/@stateful，数值字段带 @units/@coords。
  - [x] REQ-BUG-2 有明确接口位：BearingCorrection（4 方法）+ PosMessage.trueBearing。
  - [x] 覆盖 REQ-NAV/REQ-MAP 导航功能面：§2 矩阵逐条可查。
- 维护：P3 开始时把 TBD-IF-NAV-xxx 固化为 Go 测试名；接口变更必须同步本文件 §2 与 navigation.ts 的 @req 标签；SPI 变更需 P2 评审记录。

## 9. P2 去重与命名台账（task-36 / ADR-008 / ADR-009）

### 9.1 基础类型：删除声明 → re-export libs.ts（19 个，已清零）

按 ADR-008（libs.ts 为底层基础类型权威）与 INTERFACE-MAP-LIBS.md §8：

| 组 | 已删除的本文件声明 | 现来源 |
|---|---|---|
| 单位别名（11） | PhysicalMeters, GameMeters, MapMeters, GameMiles, GameMinutes, RealSeconds, Degrees, Radians, UnitHeading, BearingDegrees, SpeedMps | <code>export type { ... } from './libs'</code> |
| 坐标/几何（4） | LngLat, GameXZ, GamePosition3, XZ | libs.ts |
| UID（1） | NodeUid | libs.ts（hex codec 亦在 libs） |
| 地图键/种类（2） | MapKind, MapDataKey, MappedDataForKeys | libs.ts（MapKind/MapDataKey 全量 25 键） |
| 补充 | 无（JsonValue/Bytes 本文件未声明） | — |

- 结果：本文件声明与 libs 导出交集 = **0**（脚本核对）；map.ts 仍从 navigation import 这些名字（经 re-export 兼容），无需改 map.ts。
- 命名统一：原 13 键导航子集 <code>MapDataKey</code> 改名为 **<code>NavigationMapDataKey</code>**（= Extract&lt;libs.MapDataKey, 13 键&gt;），避免与 libs 全量同名不同义（INTERFACE-INDEX IF-IDX-24）。
- 依赖方向：navigation → libs（基础类型）；libs 仍 import navigation 的 GraphData/RoundaboutData/RoundaboutDesc（ADR-008 计划由 map-data/base 调整消除）。当前为 **type-only 循环 import**，tsc 通过；Go 侧按包分层（libs <- mapdata <- navigation）无环。

### 9.2 map-data.ts 迁移（task-48 / P2-W2q，已完成）

**已迁移（27 个 → import + re-export map-data.ts）**：
- 枚举 2：ItemType、MapAreaColor
- 类型别名 4：RoadType、LaneSpeedClass、FacilityIcon、DlcGuardValue
- 数据接口 21：Node、RoadLook、Road、Prefab、NavCurve、PrefabDescNode、RoadMapPoint、PolygonMapPoint、MapPoint、PrefabNavNode、PrefabDescription、CompanyItem、FerryConnection、Ferry、FerryItem、City、Country、Sign、SignDescription、Poi

**不迁入 map-data（本文件权威，保留声明）**（ADR-009 §1 明确 graph 产物 schema 不迁入）：
- graph 产物 schema 6：Neighbor、Neighbors、ServiceArea、GraphData、RoundaboutExit…（含 RoundaboutDesc、RoundaboutData 中的 graph/roundabouts 结构）
- 导航模型：Route 已改名为 **NavigationRoute**（与 map-data 的 parser Route 数据不同义，消除同名冲突）；RouteStep/Maneuver/SearchResult 等导航模型保持本文件。

迁移结果：@pending 标签 36→0；本文件声明与 map-data 交集 = 0（Route 冲突已通过改名消除）；导航消费的 MapDataKey 子集改为 <code>Extract&lt;map-data.MapDataKey, 13 键&gt;</code> 派生（NavigationMapDataKey），并新增 NavigationMapData = MapDataSubset&lt;13 key&gt;；MappedDataForKeys 继续 re-export libs。

### 9.3 注释标签补齐（task-36）

- 方法纯度：125/125 方法均有 @pure/@stateful/@mutates（脚本审计缺失 = 0）；本轮补齐 23 个（GeoMath 2、RouteGenerationService 5、Search* 5、RouteEvent* 5、NavigationDomain 2、RouteStepBuilderFactory/LaneGuidanceRefiner/TelemetryEventSource/StopOrdering/LegPlanner 各 1）。
- 单位/坐标：新增 @units 字段/接口注 84 处、@coords 54 处（Map 数据接口补 @coords；population/timeZone/offset/lanes/distanceKm/mapMPerGameM/atsN 等补 @units；无单位 number 约定为索引/ID/计数，见文件头注）。
- @pending：36 处（34 个 map-data 类型 + §4 台账 2 处说明）。

### 9.4 去重结果（nav 涉及项）

| 口径 | 数值 |
|---|---|
| 本文件声明数 | 257 → **239**（-19 基础类型 +1 NavigationMapDataKey） |
| 与 libs 重复声明 | 7 → **0** |
| nav 涉及的跨文件同名声明 | 72（task-30 快照口径）→ **53** |
| 53 项构成 | 27 待 map-data.ts（迁移后清零）+ 9 generator 消费方（Direction/MPH_TO_MPS/DlcGuardCatalog + 6 个 graph 类型）+ 17 web 消费视图（Units/RouteStep/SearchResult/TripPlan 等） |
| 校验 | <code>tsc --noEmit --strict navigation.ts</code> 0 error；全部接口文件同上 0 error |

### 9.5 遗留项（交给 lead 排期）

1. **map-data.ts 定稿后**：按 §9.2 清单把 34 个声明改为 <code>export type { ... } from './map-data'</code>（owner: navigation；预计与 parser map-data 任务联动）。届时 nav 涉及 dup 预计从 53 降到 26（仅剩 generator 9 + web 17，均为消费方 import 修复）。
2. **generator.ts**（owner: generator）：22+9 个 map 数据/图类型改 import navigation/map-data；Direction/MPH_TO_MPS/DlcGuardCatalog 明确归属（建议 MPH_TO_MPS 常量归 libs，DlcGuardCatalog 视 ADR-009 扩展归 map-data 或保持 nav）。
3. **web.ts**（owner: web）：17 个导航消费视图改 import type navigation（UI 专属类型保留）。
4. **map.ts 的 MapDataKey 语义**：map.ts 从 navigation import 的 MapDataKey 现为 libs 全量 25 键（原 13 子集）；tsc 通过，但 map.ts 若依赖 13 子集需确认（建议后续 owner 改用 NavigationMapDataKey 或直接引 libs）。
5. **libs.ts 反向 import navigation** 的 3 个 map 类型：由 libs-base-io/map-data 迁移任务消除；在消除前保持 type-only 循环 import（文档已登记）。

### 9.6 map-data 迁移最终结果（task-48）

| 指标 | 迁移前 | 迁移后 |
|---|---|---|
| 本文件声明数 | 239 | **214** |
| 行数 | 2202 | **1990** |
| 与 map-data 重复声明 | 27 | **0** |
| @pending map-data 标签 | 36 | **0** |
| nav 涉及的跨文件同名声明 | 53 | **26** |
| 其中：待 map-data | 27 | **0** |
| 其中：generator 消费方 | 9 | 9（Direction/MPH_TO_MPS/DlcGuardCatalog + 6 graph 类型；generator 应 import navigation） |
| 其中：web 消费视图 | 17 | 17（web 应 import navigation） |

- 校验：<code>npx tsc --noEmit --strict navigation.ts</code> 与全部接口文件一起编译 → **0 error**。
- 说明：任务卡“34 个 @pending 类型”中，27 个确属 map-data schema（已迁移）；7 个为 graph/roundabouts schema（map-data 不迁入，按 ADR-009 保留本文件权威）；Route 因与 map-data 的 parser Route 同名不同义，改名为 NavigationRoute 而不再计入重复（nav 侧无剩余 map-data 待办）。
- 剩余 nav 相关重复 26 项均由消费方（generator 9、web 17）修改，不属于 navigation.ts 职责；待 INTERFACE-INDEX 后续任务跟进。

### 9.7 task-65 收口记录（C2/C5，2026-12-03）

**C5（annotation required set）**
| 指标 | 前 | 后 |
|---|---|---|
| methods | 125 | 125 |
| purity-missing | 0 | 0 |
| units-missing | **28** | **0** |
| coords-missing | **9** | **0** |
- 补 @units 28 处：MapScale 5、GeoMath 3、BearingCorrection 1、空间索引 3、RouteCostModel/RouteGeometryService/PrefabManeuverCalculator 3、SearchService/SearchRanking 2、RouteEventEmitter/RouteEventAlgorithms 2、TripPlanner/RestPlanner/TripProgressCalculator 5、SpokenPhraseGenerator 2、其他 2。
- 补 @coords 9 处：BearingCorrection 2、GeoMath 2、StartDirectionService、SearchService、SearchBasePropertiesCalculator、StopOrdering、TimeZoneResolver。
- C4 保持 100%（REQ-NAV 55/55）；tsc --strict 全部接口文件 0 error。

**C2（nav 参与的重名，26 → 24）**
| 处理 | 名称 | 理由 |
|---|---|---|
| ✅ 迁移（re-export protocol） | Units、RestPlanType（2 个） | 与 protocol.ts 定义逐字相同（wire 别名）；nav 已改 import + re-export，nav 新增一条到 protocol 的 type-only 依赖（无环；protocol → libs 单向不变） |
| 登记 intentional duplicate（14 个 nav+protocol） | DeliveryTiming、EtaSettings、JunctionSettings、RestPlan、RestSettings、RouteStep、SearchResult、TelemetryChannels、ThemeMode、TimeZoneInfo、TripPlan、TripPlanStop、VoiceOutput、VoiceSettings | protocol.ts 是线协议权威，且其依赖规则明确“只允许 import libs”，**不能** import navigation；同义 wire schema 与 nav 领域模型刻意分层（例：protocol.ThemeMode='auto'|'day'|'night' vs nav='light'|'dark'；RouteStep wire 扁平字段 vs nav maneuver 模型）。由 protocol/web owner 在各自文件登记，无需 nav 反向依赖 |
| 登记 intentional duplicate（1 个 nav+web） | JunctionInfo | nav 为 junction 计算器输出模型；web 为客户端渲染视图（字段不同）；保持两份 |
| 外部余项（9 个 gen+nav） | Direction、MPH_TO_MPS、DlcGuardCatalog、Neighbor、Neighbors、ServiceArea、GraphData、RoundaboutExit、RoundaboutDesc | generator.ts 仍声明 nav 权威类型，需 generator owner 改 re-export（不属本任务写作用域） |

- 说明：本任务只负责 navigation.ts 侧；剩余 24 项中 15 项为“跨层同名不同义/刻意镜像”，9 项为 generator 消费方迁移，均已在 INTERFACE-INDEX §3/§7 对应项登记（IF-IDX-27）。
- gate 记录：navigation.ts [NAV] C4 100%（55/55）；C5 methods 125/purity 0/units 0/coords 0；C2 nav-involved names 26→24。
