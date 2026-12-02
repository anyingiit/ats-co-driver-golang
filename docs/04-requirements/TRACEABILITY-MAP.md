# TRACEABILITY-MAP — REQ-MAP ↔ 测试 ↔ 源码 追踪矩阵

| 项目 | 值 |
|---|---|
| 状态 | 草案（P2 提前调研，2026-12-03，nav agent）；2026-12-03 task-90 已按 ADR-017 同步单位链修订（P0-001/002） |
| 对应需求 | docs/refactor/04-requirements/REQ-MAP.md（52 条 REQ + 9 条 CLEANUP + 4 条 BUG 候选） |
| 规则 | 每条 REQ 至少 1 个测试映射（P1 或 P3 计划）；P1 测试都能映射到 REQ；P3 起的 Go 测试名回填本表（TBD-MAP-xxx 为计划 ID） |
| 说明 | WP5（generator）/WP7（server）任务卡在 P1 仍为 in_progress，但测试文件已落盘；本表按其当前文件/用例名映射，lead 验收后如有改名由 P2 回填 |

## 1. P1 测试文件 → REQ 映射

### 1.1 WP2 libs/map（数据契约/投影/道路分类）

| 测试文件 | describe/用例组 | 覆盖 REQ |
|---|---|---|
| <code>libs/map/tests/constants.test.ts</code> | ATS DLC guards / ETS2 DLC guards / MapAreaColorUtils / MapOverlayTypeUtils / toFacilityIcon / isLaneSpeedClass | REQ-MAP-015, REQ-MAP-018（facility 映射）, REQ-MAP-050（枚举/常量契约） |
| <code>libs/map/tests/projections.test.ts</code> | ATS / ETS / ETS2 UK-sector boundary | REQ-MAP-046, REQ-MAP-050 |
| <code>libs/map/tests/roads.test.ts</code> | getRoadType / getLaneSpeedClass | REQ-MAP-006, REQ-MAP-017 |
| <code>libs/map/tests/labels.test.ts</code> | toDealerLabel / getBranchSuffix | REQ-MAP-010, REQ-MAP-018 |
| <code>libs/map/tests/prefabs.test.ts</code> | calculateNodeConnections / toMapPosition / calculateLaneInfo / edge cases / toRoadStringsAndPolygons synthetic | REQ-MAP-005, REQ-MAP-006（几何来源） |
| <code>libs/map/tests/linestring.test.ts</code> | getLineString | REQ-MAP-006（路线几何来源；REQ-NAV-011 交叉） |
| <code>libs/map/tests/get-common-item.test.ts</code> | getCommonItem | REQ-NAV 交叉（地图 item 解析；MAP 契约间接） |
| <code>libs/map/tests/point-rbush.test.ts</code> | PointRBush / findAll / findClosest | REQ-MAP-015, REQ-MAP-026（空间索引基础） |

### 1.2 WP5 generator（产物 schema）

| 测试文件 | describe/用例组 | 覆盖 REQ |
|---|---|---|
| <code>clis/generator/tests/commands-map-graph.test.ts</code> | map command / graph command / roundabouts command / tippecanoe-based commands / command builder checks | REQ-MAP-003, REQ-MAP-016, REQ-MAP-020 |
| <code>clis/generator/tests/commands-spritesheet.test.ts</code> | spritesheet command | REQ-MAP-019 |
| <code>clis/generator/tests/geo-json-map-prefabs.test.ts</code> | city scale ranks / ETS2 ferry DLC guards / prefab road inference / road coalescing rules / dual carriageways / v-junction fusion | REQ-MAP-005, REQ-MAP-006, REQ-MAP-008, REQ-MAP-013, REQ-MAP-014, REQ-MAP-015 |
| <code>clis/generator/tests/geo-json-map-synthetic.test.ts</code> | ferries / ETS2 cities / traffic features / exit signs / dlc guards and harmless data | REQ-MAP-007, REQ-MAP-008, REQ-MAP-010, REQ-MAP-011, REQ-MAP-012, REQ-MAP-015 |
| <code>clis/generator/tests/geo-json-map-real.test.ts</code> | 真实数据转换 | REQ-MAP-003, REQ-MAP-004, REQ-MAP-005, REQ-MAP-006, REQ-MAP-013 |
| <code>clis/generator/tests/geo-json-map-synthetic.test.ts / geo-json-small.test.ts</code> | 其他 geojson 分支 | REQ-MAP-004, REQ-MAP-009, REQ-MAP-013 |
| <code>clis/generator/tests/graph-synthetic.test.ts</code> | DLC filtering and prefab definitions / ferries / special cases / facility prefabs / speed limits and parking fallbacks / island facilities and prefab connectivity | REQ-MAP-015, REQ-MAP-017, REQ-MAP-018 |
| <code>clis/generator/tests/graph-real.test.ts</code> | 真实图生成 | REQ-MAP-016, REQ-MAP-017 |
| <code>clis/generator/tests/graph-support.test.ts</code> | toDemoGraph / checkGraph | REQ-MAP-016（demo/校验非产品契约） |
| <code>clis/generator/tests/index.test.ts</code> | generator CLI entrypoint | REQ-MAP-020 |
| <code>clis/generator/tests/path-helpers-empty-home.test.ts</code> | 输出目录/空 HOME | REQ-MAP-020 |

### 1.3 WP7 server（启动加载/瓦片/DLC/API）

| 测试文件 | describe/it | 覆盖 REQ |
|---|---|---|
| <code>tests/server/http-routes.test.ts</code> | serves /api/meta and /api/connect | REQ-MAP-022（启动间接）, REQ-MAP-042 |
| 同上 | serves cities and search with favourites first | REQ-MAP-024, REQ-MAP-043, REQ-MAP-044 |
| 同上 | reads and deep-merges settings, rebuilds owned DLCs on mode change | REQ-MAP-028 |
| 同上 | serves vector tiles, revalidates them and answers 204 for empty tiles | REQ-MAP-031, REQ-MAP-035, REQ-MAP-036, REQ-MAP-037 |
| 同上 | serves MapLibre, sprites and static web assets | REQ-MAP-039 |
| 同上 | rejects path traversal | REQ-MAP-039 |
| 同上 | keeps the whole API alive after a write failure (500 path) | REQ-MAP-037, REQ-MAP-052 |
| 同上 | adds favourites / voices / press forward / malformed frames / route endpoints | REQ-MAP-052（健壮性间接） |
| <code>tests/server/dlc-timers.test.ts</code> | detects the mounted map DLCs from the game log | REQ-MAP-026, REQ-MAP-051 |
| 同上 | re-reads the game log every 30 s and rebuilds when the mounted DLCs change | REQ-MAP-027, REQ-MAP-029, REQ-MAP-030 |
| 同上 | switches between owned and all map modes and rebuilds tiles | REQ-MAP-028, REQ-MAP-031 |
| 同上 | refuel/job progress 用例 | REQ-MAP-052（定时器健壮性间接） |
| <code>tests/server/routing.test.ts</code> | plans a route over the real map / feeds telemetry into snapshot / ... | REQ-MAP-022（真实地图加载）, REQ-MAP-048（state.nav/route 字段） |
| <code>tests/server/harness.ts</code> | 固定 fixture 地图/数据目录启动 server | REQ-MAP-002, REQ-MAP-022, REQ-MAP-023 |
| <code>tests/server/bootstrap-defaults.test.ts</code> | 启动默认值 | REQ-MAP-022, REQ-MAP-052 |
| <code>tests/server/suggestions.test.ts</code> | 建议/服务区 | REQ-MAP-018, REQ-MAP-025（间接） |

### 1.4 WP6 launcher（构建流水线/产物布局）

| 测试文件 | describe/it | 覆盖 REQ |
|---|---|---|
| <code>tests/launcher/launcher-map-voice.test.ts</code> | 地图构建流程/语音下载（map 阶段、产物命名、失败展示） | REQ-MAP-001, REQ-MAP-002 |
| <code>tests/launcher/launcher-flow.test.ts</code> | 首次启动流程 | REQ-MAP-001, REQ-MAP-002 |
| <code>tests/launcher/launcher-setup.test.ts</code> | setup 页面/失败重试 | REQ-MAP-001（失败分类/续跑间接） |

### 1.5 WP3 navigation（loader 交叉）

| 测试文件 | describe | 覆盖 REQ |
|---|---|---|
| <code>src/packages/apis/navigation/infra/lookups/tests/wp3-graph-and-map.test.ts</code> | readGraphAndMapData > builds all lookups / poi filter / sign types / roundabout fallback / europe / roundabout present | REQ-MAP-023（装载契约）, REQ-MAP-015（sign/poi 过滤语义交叉） |

### 1.6 WP8 web（style/地图消息交叉）

| 测试文件 | 覆盖 REQ |
|---|---|
| <code>tests/web/*.test.ts</code>（WP8 产物） | REQ-MAP-030（mapdata 处理）, REQ-MAP-040（MapLibre style URL/图层契约）, REQ-MAP-043（城市标签渲染） |

## 2. REQ → 源码 → P1 测试 → P3 计划

> 状态列：✅=有直接 P1 测试映射；⚠=仅间接/无独立用例，需 P3 补；文档=仅文档评审（无运行测试）。

| REQ | 源码依据 | P1 测试映射 | P3 计划测试 | 状态 |
|---|---|---|---|---|
| REQ-MAP-001 | LAUNCH:380-560 | WP6 launcher-map-voice/flow | TBD-MAP-001a..c | ✅ |
| REQ-MAP-002 | LAUNCH:42-57,441-560；SB:54-72 | WP6 launcher 测试；WP7 harness | TBD-MAP-002a/b | ✅ |
| REQ-MAP-003 | GEN/commands/map.ts:96-190；LIO/write.ts | WP5 commands-map-graph / geo-json-map-real | TBD-MAP-003a..c | ✅ |
| REQ-MAP-004 | GEN/geo-json/map.ts:1029-1050 | WP5 geo-json-map-synthetic/real | TBD-MAP-004a/b | ✅ |
| REQ-MAP-005 | GEN/geo-json/map.ts:1310-1360；LM/prefabs.ts | WP5 geo-json-map-prefabs/real；WP2 prefabs | TBD-MAP-005a..c | ✅ |
| REQ-MAP-006 | GEN/geo-json/map.ts:1451-1600 | WP5 geo-json-map-prefabs（dual carriageways/prefab road inference）；WP2 roads | TBD-MAP-006a..f | ✅ |
| REQ-MAP-007 | GEN/geo-json/map.ts:1051-1130 | WP5 geo-json-map-synthetic（ferries）/prefabs（ETS2 ferry guards） | TBD-MAP-007a..d | ✅ |
| REQ-MAP-008 | GEN/geo-json/map.ts:577-660,1216-1245 | WP5 geo-json-map-prefabs（city scale ranks）/synthetic（ETS2 cities） | TBD-MAP-008a..e | ✅ |
| REQ-MAP-009 | GEN/geo-json/map.ts:1246-1251 | WP5 geo-json 测试间接 | TBD-MAP-009a | ⚠ |
| REQ-MAP-010 | GEN/geo-json/map.ts:1192-1215 | WP5 geo-json-map-synthetic；WP2 labels | TBD-MAP-010a..d | ✅ |
| REQ-MAP-011 | GEN/geo-json/map.ts:717-772 | WP5 geo-json-map-synthetic（traffic） | TBD-MAP-011a..d | ✅ |
| REQ-MAP-012 | GEN/geo-json/map.ts:773-865 | WP5 geo-json-map-synthetic（exit signs） | TBD-MAP-012a..e | ✅ |
| REQ-MAP-013 | GEN/geo-json/map.ts:103-677 | WP5 geo-json-map-* 全组 | TBD-MAP-013a..e | ✅ |
| REQ-MAP-014 | GEN/geo-json/map.ts:866-1215 | WP5 geo-json-map-prefabs（road coalescing rules） | TBD-MAP-014a..e | ✅ |
| REQ-MAP-015 | GEN/geo-json/map.ts:679-716；GEN/dlc-guards.ts | WP5 geo-json-map-synthetic/prefabs；WP2 constants | TBD-MAP-015a..d | ✅ |
| REQ-MAP-016 | GEN/commands/graph.ts；GEN/graph/graph.ts；LIO/write.ts | WP5 commands-map-graph / graph-real / graph-support | TBD-MAP-016a..c | ✅ |
| REQ-MAP-017 | GEN/graph/graph.ts:1170-1260,1604-1611 | WP5 graph-synthetic（speed limits/ferries/DLC filtering）/graph-real | TBD-MAP-017a..f | ✅ |
| REQ-MAP-018 | GEN/graph/graph.ts:510-840,1489-1590 | WP5 graph-synthetic（facility prefabs/island facilities/parking fallbacks） | TBD-MAP-018a..g | ✅ |
| REQ-MAP-019 | GEN/commands/spritesheet.ts | WP5 commands-spritesheet | TBD-MAP-019a..e | ✅ |
| REQ-MAP-020 | GEN/index.ts；commands/{map,graph,spritesheet}.ts | WP5 commands-map-graph（builder checks）/index/path-helpers | TBD-MAP-020a..f | ✅ |
| REQ-MAP-021 | README.md §域划分；本文件 §0.2 | 文档评审（P2） | TBD-MAP-021（一致性检查） | 文档 |
| REQ-MAP-022 | SB:54-72,191-275,478-646 | WP7 harness/bootstrap/routing（真实地图加载） | TBD-MAP-022a..c | ⚠（间接） |
| REQ-MAP-023 | LIO/mapped-data.ts；SB:195 | WP3 wp3-graph-and-map；WP7 routing | TBD-MAP-023a..e | ✅ |
| REQ-MAP-024 | SB:309-399 | WP7 http-routes（cities/search）/suggestions | TBD-MAP-024a..c | ✅ |
| REQ-MAP-025 | SB:380-399 | WP7 suggestions/driving；WP5 graph-synthetic | TBD-MAP-025a/b | ✅（间接） |
| REQ-MAP-026 | SB:213-275 | WP7 dlc-timers | TBD-MAP-026a..f | ✅ |
| REQ-MAP-027 | SB:258-271 | WP7 dlc-timers/http-routes | TBD-MAP-027a/b | ✅ |
| REQ-MAP-028 | SB:244-271,594-607,2562-2577 | WP7 http-routes + dlc-timers | TBD-MAP-028a..d | ✅ |
| REQ-MAP-029 | SB:581-607 | WP7 dlc-timers | TBD-MAP-029a..d | ✅ |
| REQ-MAP-030 | SB:594-607；AJ:288-300,1183 | WP7 消息广播；WP8 web | TBD-MAP-030a/b | ✅（间接） |
| REQ-MAP-031 | SB:477-514 | WP7 http-routes（tiles） | TBD-MAP-031a..d | ✅（间接） |
| REQ-MAP-032 | SB:414-468 | 无独立用例（tiles 用例间接） | TBD-MAP-032a..e | ⚠ |
| REQ-MAP-033 | SB:469-475,498-512 | 无独立用例（tiles 用例间接） | TBD-MAP-033a/b | ⚠ |
| REQ-MAP-034 | SB:517-562 | 无独立用例（tiles 用例间接） | TBD-MAP-034a..e | ⚠ |
| REQ-MAP-035 | SB:549-561 | WP7 http-routes（tiles 200） | TBD-MAP-035a/b | ✅ |
| REQ-MAP-036 | SB:515-561,601 | WP7 http-routes（revalidate/204） | TBD-MAP-036a..c | ✅ |
| REQ-MAP-037 | SB:2496-2516,2734-2737 | WP7 http-routes | TBD-MAP-037a..f | ✅ |
| REQ-MAP-038 | slippy 标准；AJ:231,253-261 | 无独立用例 | TBD-MAP-038a..d | ⚠ |
| REQ-MAP-039 | SB:2406-2435,2721-2733 | WP7 http-routes（maplibre/sprites/static/path traversal/500） | TBD-MAP-039a..e | ✅ |
| REQ-MAP-040 | AJ:200-268 | WP8 web 测试；WP7 tiles/sprites 契约 | TBD-MAP-040a..f | ✅ |
| REQ-MAP-041 | SB:477-514；AJ:219-250 | WP7 tiles（存在性，属性级无） | TBD-MAP-041a..c | ⚠ |
| REQ-MAP-042 | SB:563-577,2491-2523 | WP7 http-routes（/api/meta） | TBD-MAP-042a..c | ✅ |
| REQ-MAP-043 | SB:2548-2561 | WP7 http-routes（cities） | TBD-MAP-043a..c | ✅ |
| REQ-MAP-044 | SB:2447-2482 | WP7 http-routes（search） | TBD-MAP-044a..e | ✅ |
| REQ-MAP-045 | SB:267-271,2572-2577 | WP7 http-routes/dlc-timers | TBD-MAP-045a..c | ✅ |
| REQ-MAP-046 | SB:277-288 | WP7 http-routes（/api/meta 值）；WP2 projections | TBD-MAP-046a/b | ⚠（间接） |
| REQ-MAP-047 | SB:289-307 | 无独立用例（tile w） | TBD-MAP-047a..d | ⚠ |
| REQ-MAP-048 | SB:65-69,898-900,980,1208-1209,2318-2324 | WP7 routing/driving；WP3 REQ-NAV-032 测试 | TBD-MAP-048a..d | ✅（间接） |
| REQ-MAP-049 | SB:1213-1219；AJ:113-116 | WP3/WP7 间接 | TBD-MAP-049a/b | ⚠（间接） |
| REQ-MAP-050 | LM/projections.ts:1-116 | WP2 projections（ATS/ETS/UK） | TBD-MAP-050a..e | ✅ |
| REQ-MAP-051 | SB:267-271,2572-2577 | WP7 dlc-timers/http-routes | TBD-MAP-051a/b | ✅ |
| REQ-MAP-052 | §6 表格各行 | WP7 bootstrap/http-routes/dlc-timers（部分） | TBD-MAP-052a..j | ⚠（部分） |

## 3. 覆盖缺口与后续动作

### 3.1 无直接 P1 测试（需 P3 补齐或由其它 WP 回填）

| REQ | 缺口 | 负责 | 动作 |
|---|---|---|---|
| REQ-MAP-009 | country feature 无独立断言 | P3 | TBD-MAP-009a；若无消费则先 P2 决定删除（REQ-CLEANUP-MAP-004） |
| REQ-MAP-022 | 启动加载顺序/fatal 行为仅间接 | WP7（进行中） | WP7 完成后回填 bootstrap/harness 用例名；P3 补 fatal 用例 |
| REQ-MAP-032 | mergeRoadPieces 无独立单测 | P3 | TBD-MAP-032a..e（可复用真实 GeoJSON 片段做 fixture） |
| REQ-MAP-033/034 | geojson-vt 参数/zoom 计划仅间接 | P3 | TBD-MAP-033/034（解码 pbf layer 断言） |
| REQ-MAP-038 | overzoom/越界未实测 | P3 | TBD-MAP-038（先实测 204 vs 500 再定稿） |
| REQ-MAP-041 | 瓦片属性集合仅存在性 | P3 | TBD-MAP-041（解码 pbf properties） |
| REQ-MAP-046 | MAP_M_PER_GAME_M 仅 /api/meta 值间接 | P3 | TBD-MAP-046（数值容差断言） |
| REQ-MAP-047 | roadWidthMapM 无独立断言 | P3 | TBD-MAP-047（用真实 road props 断言 w） |
| REQ-MAP-049 | haversine 无直接单测 | P3 | TBD-MAP-049（黄金距离样例） |
| REQ-MAP-052 | 完整性异常仅部分 | WP7 + P3 | WP7 补 fatal/降级；P3 固定 z>15 等边界 |

### 3.2 CLEANUP / BUG 候选的验证映射

| 候选 ID | 验证方式 | P3/后续 |
|---|---|---|
| REQ-CLEANUP-MAP-001/002 | 代码评审（无输出/dividers 不在 features） | P2 定夺；P3 不测试死代码 |
| REQ-CLEANUP-MAP-003/004 | 代码评审 + 运行观察（AJ 无调用） | P2 定夺；若删除则更新 REQ-MAP-042/009 |
| REQ-CLEANUP-MAP-005 | 解码 tile 属性统计 | TBD-MAP-041（属性裁剪前后对比） |
| REQ-CLEANUP-MAP-006 | turf lineOffset 单位实验（已实测：degrees 直接按数值平移） | P2 写规范；TBD-MAP-006 增加单位样例 |
| REQ-CLEANUP-MAP-007 | 代码评审（process.exit） | P3 记为“启动 fatal”不可单测；Go 版改错误返回 |
| REQ-CLEANUP-MAP-008 | 代码评审 + 注入错误（可选） | P3 可测“热更新失败保持旧数据”——需 Go 版先实现该语义 |
| REQ-CLEANUP-MAP-009 | 真实截图/瓦片目视 + 宽度像素断言 | P2 视觉基线（TBD-MAP-047 扩展） |
| REQ-BUG-MAP-CAND-001 | 真实瓦片道路颜色/宽度目视 + 属性检查 | P2 视觉基线；若确认缺陷转 REQ-BUG |
| REQ-BUG-MAP-CAND-002 | 代码评审（europe 返回 []） | P2 决定限制/补实现 |
| REQ-BUG-MAP-CAND-003 | 图标显示尺寸实测 | P2 产品确认；TBD-MAP-019 增加 pixelRatio 断言 |
| REQ-BUG-MAP-CAND-004 | 契约稳定性评审 | P2 写“允许将来真正 @2x” |

## 4. 维护规则

1. P3 开始时把 TBD-MAP-xxx 固化为实际 Go 测试名（一一对应，不合并编号）。
2. WP5/WP7 任务卡完成（测试改名/合并）后，回填本表 §1/§2 的名称与状态。
3. REQ 文案变更必须同步本表；CLEANUP/BUG 候选被 P2 采纳时分配正式 REQ-CLEANUP-*/REQ-BUG-* 并迁移。
4. P4/P5 若发现需求与实现不符，以 P2 评审结论为准并回填双方。
5. 抽查规则：随机 5 条 REQ，按映射能定位到至少 1 个 P1 测试或 P3 计划测试。

## 5. 统计

- REQ 总数：52（REQ-MAP-001..052）；CLEANUP 候选 9；BUG 候选 4。
- 有直接 P1 测试映射：40 条 ✅；仅间接/缺口：11 条 ⚠（REQ-MAP-009/022/032/033/034/038/041/046/047/049/052）；文档评审：1 条（REQ-MAP-021）。
- P1 测试来源分布：WP2 libs/map（9 文件）、WP5 generator（12+ 文件）、WP7 server（4+ 文件）、WP6 launcher（3+ 文件）、WP3 navigation loader（1 文件）、WP8 web（交叉）。
- 本表与 REQ-MAP.md 的“验收测试映射”字段必须一致（抽查规则见 §4.5）。

## 6. P2 评审问题状态与修订（ADR-017 / task-90，2026-12-03）

| 问题 | 状态 | 说明 |
|---|---|---|
| P0-001/002 单位体系（MAP 侧） | ✅ RESOLVED | REQ-MAP §1/REQ-MAP-017/046..050/§5/§6 已按 ADR-017 唯一链改写：game unit → LCC 每轴 map metre（东 19.6470、北 19.6884 m/unit）→ physical metre=map metre；MAP_SCALE=20 仅作显示标称；19.7553 仅样例/兼容；样例：1000 game units 东=19,647.0 map m、北=19,688.4 m，legacy 19,755.318 m 仅对照。REQ 编号与 P1 测试映射不变。 |
| P0-008 map 部（state 字段边界） | ⚪ 不涉及（分类 UIAPI/TEL） | state 快照字段权威属 REQ-UIAPI/REQ-TEL；REQ-MAP-030 的 mapdata 消息仅 {type:'mapdata'}，无 state 字段；已在 REQ-MAP-030 注记。 |
| CLEANUP-009（LANE_M/MAP_M_PER_GAME_M 量纲） | ✅ 量纲链澄清；视觉待验证 | LANE_M=4.5 为 game unit，roadWidth 用 legacy 平均尺度作显示宽度；仅剩“显示宽度是否过宽”的截图验证，不影响单位链。 |

### 修订记录

| 日期 | 内容 |
|---|---|
| 2026-12-03 task-90 | 按 ADR-017 修订 REQ-MAP 单位链（§1/017/046..050/§5/§6）；REQ-MAP-042/030 补 legacy 样例与 P0-008 边界；新增 P3 TBD-MAP-046b（legacy 样例语义回归）；P1 测试映射无变化（WP2 projections/WP7 http-routes/tiles 仍适用）。 |

