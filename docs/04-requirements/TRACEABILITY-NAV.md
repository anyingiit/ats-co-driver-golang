# TRACEABILITY-NAV — REQ-NAV ↔ 测试 ↔ 源码 追踪矩阵

| 项目 | 值 |
|---|---|
| 状态 | 草案（P2 提前调研，2026-12-03，nav agent）；2026-12-03 task-90 已按 ADR-017 同步单位链修订（P0-001/002）；task-139 按 ADR-023 修正 route/step distance 单位为 game unit、duration=real second（P4-W2b） |
| 对应需求 | docs/refactor/04-requirements/REQ-NAV.md（55 条 REQ） |
| 规则 | 每条 REQ 至少 1 个测试映射；P1 每个 WP3 测试组都能映射到 REQ；P3 起的 Go 测试名回填到本表（TBD-NAV-xxx 为计划 ID，P3 固化） |

## 1. P1-WP3 测试文件 → REQ 映射

> 文件路径均相对 src/packages/apis/navigation/（除特别标注）。用例数为该 describe 组的 it 数（it.each 按展开后计，合计 214）。

| # | 测试文件 | describe/用例组 | 用例数 | 覆盖 REQ |
|---|---|---|---|---|
| 1 | domain/actor/tests/wp3-small-units.test.ts | constants > identifies roundabout branch types | 1 | REQ-NAV-052 |
| 2 | 同上 | scoreLine > forward/reverse/首段/末段/中段/零长/退化 | 7 | REQ-NAV-012 |
| 3 | 同上 | game-state > converts telemetry into game state | 1 | REQ-NAV-050 |
| 4 | 同上 | game-state > computes position and bearing for usa and europe / wraps negative headings | 2 | REQ-NAV-011 |
| 5 | 同上 | toThemeMode > light noon / dark before dawn / dark after sunset / europe noon / secondary tz | 5 | REQ-NAV-051 |
| 6 | 同上 | guidance.calculateSteps > simple route / skips repeated nodes / empty throws | 3 | REQ-NAV-018 |
| 7 | domain/actor/tests/wp3-score-line-mocks.test.ts | scoreLine with stubbed turf helpers > throw→0 / 末段 idx 分支 | 2 | REQ-NAV-012 |
| 8 | domain/actor/tests/wp3-route-step-builder.test.ts | roads and simple items > merges consecutive roads / company / unexpected item types / missing prefab desc | 4 | REQ-NAV-019, REQ-NAV-024, REQ-NAV-025 |
| 9 | 同上 | prefab merging > no nav curves / ≤2 desc nodes / v-junction / polygons / straight single lane / all lanes through / turning prefab join point | 7 | REQ-NAV-019, REQ-NAV-020 |
| 10 | 同上 | lane guidance refinement > close steps / far steps / through no then-hint | 3 | REQ-NAV-023 |
| 11 | 同上 | ferries > ferry step / merge into previous / unexpected nodes throw | 3 | REQ-NAV-024 |
| 12 | 同上 | roundabouts > accumulate+flush / build-time flush / 9 组角度映射 / out-of-range throw | 12 | REQ-NAV-021 |
| 13 | 同上 | prefab maneuvers > exit banner / no banner through / name banner / merge / no direction throw / ferry-link through | 6 | REQ-NAV-020, REQ-NAV-025 |
| 14 | 同上 | branch type classification > 11 组角度 / out-of-range throw | 12 | REQ-NAV-020 |
| 15 | 同上 | traffic icons > traffic light / stop sign | 2 | REQ-NAV-022 |
| 16 | 同上 | unreachable defensive branches > ferry toStep throw / item type toStep throw | 2 | REQ-NAV-019, REQ-NAV-024 |
| 17 | 同上 | europe maps and ferry joins > europe projection / ferry join average / roundabout join average | 3 | REQ-NAV-011, REQ-NAV-021, REQ-NAV-024, REQ-NAV-025 |
| 18 | domain/actor/tests/wp3-generate-routes.test.ts | generateRouteFromKeys > arrive step / company banner / service area banner×2 / europe / map mismatch / malformed key / node massage / all-failed throw | 9 | REQ-NAV-001, REQ-NAV-004, REQ-NAV-005 |
| 19 | 同上 | combineRoutes/sliceAndSpreadRoute > inconsistent maps / discontinuous lookups / empty lookup / slice / index bounds | 5 | REQ-NAV-010 |
| 20 | 同上 | generateRoutes > empty modes / generates / retry numIters=1 / both fail / multi-iter fail | 5 | REQ-NAV-006 |
| 21 | 同上 | getRelativePositionOfPoint > front/behind / negative headings | 2 | REQ-NAV-016 |
| 22 | 同上 | getDirectionOnPrefab > fallback no lanes（含去重）/ lane scoring / backward / ferry delegate | 4 | REQ-NAV-014, REQ-NAV-015 |
| 23 | 同上 | calculateFromNodeAndDirection > road / unknown location / company prefab | 3 | REQ-NAV-013, REQ-NAV-017, REQ-NAV-046（间接） |
| 24 | 同上 | buildRouteFromNodeUids > empty throw / adds waypoints | 2 | REQ-NAV-009 |
| 25 | 同上 | addWaypoint > last / auto / multi-segment | 3 | REQ-NAV-008 |
| 26 | 同上 | reroute > success / no route throw | 2 | REQ-NAV-007 |
| 27 | 同上 | getDirectionOnRoad/getDirectionOnPrefab projections > europe road / europe prefab / nearest-node backward / ferry backward | 4 | REQ-NAV-011, REQ-NAV-013, REQ-NAV-014, REQ-NAV-015 |
| 28 | 同上 | calculateFromNodeAndDirection prefab locations > node in graph / retry from graph node / road fallback / prefab fallback | 4 | REQ-NAV-017, REQ-NAV-046（间接） |
| 29 | 同上 | addWaypoint branches > invalid whichSegment / start flip / end flip / best-scoring multi-segment | 4 | REQ-NAV-008 |
| 30 | 同上 | generateRoutes prefab fallbacks > retries opposite direction | 1 | REQ-NAV-006, REQ-NAV-017 |
| 31 | 同上 | buildRouteFromNodeUids failure > no route throw | 1 | REQ-NAV-009 |
| 32 | 同上 | remaining direction and waypoint branches > backward road score / europe waypoint / forward→backward flip / backward→forward flip | 4 | REQ-NAV-008, REQ-NAV-013 |
| 33 | domain/actor/tests/wp3-detect-route-events.test.ts | detectRouteEvents > manages routes+events / replaces listeners / unknown map throw | 3 | REQ-NAV-043 |
| 34 | 同上 | createUpdateListener > cancelled / paused / route paused / unknown location / advance next / advance two / dummy shift / end-of-step / early return / penultimate / multi-segment / veer prefab / reroute dedupe / reroute / cancelled reroute / failure swallow | 16 | REQ-NAV-039, REQ-NAV-043, REQ-NAV-044 |
| 35 | 同上 | arrayIndexToRouteIndex > maps indices / degenerate / departure skip / out of range / negative+invalid segment | 5 | REQ-NAV-045 |
| 36 | 同上 | calculateLocation > nothing nearby / altitude filter / roads lanes / prefab | 4 | REQ-NAV-046 |
| 37 | 同上 | detect-route-events additional paths > factory segment completion | 1 | REQ-NAV-043 |
| 38 | 同上 | createUpdateListener construction variants > company as prefab / ferry as dummy | 2 | REQ-NAV-044 |
| 39 | 同上 | calculateLocation lane variants > both sides / one side | 2 | REQ-NAV-046 |
| 40 | 同上 | arrayIndexToRouteIndex additional branches > non-first arrival/departure | 1 | REQ-NAV-045 |
| 41 | domain/actor/tests/wp3-search.test.ts | createSearchRequest > 5 例 | 5 | REQ-NAV-026 |
| 42 | 同上 | createWithRelativeTruckInfoMapper > usa/europe/no telemetry | 3 | REQ-NAV-029 |
| 43 | 同上 | toBaseProperties > country+containing city / nearest city / unknown country | 3 | REQ-NAV-029 |
| 44 | 同上 | SearchServiceImpl search > no game / description label / empty input / quoted tokens / score sort / along route reducer / job promote / no promote when routing | 8 | REQ-NAV-027 |
| 45 | 同上 | SearchServiceImpl searchPoi > no game / nearby companies / dealers / 4 icon classes / along route / description label / unknown scope | 10 | REQ-NAV-028 |
| 46 | 同上 | SearchServiceImpl synthesizeSearchResult > usa / europe | 2 | REQ-NAV-028 |
| 47 | 同上 | constructor validation > rejects missing labels | 1 | REQ-NAV-027 |
| 48 | 同上 | SearchServiceImpl remaining branches > europe search / differing scores / europe nearby / europe route / unknown poi type | 5 | REQ-NAV-027, REQ-NAV-028 |
| 49 | domain/actor/tests/wp3-search-sort.test.ts | sortSearchResults > score / city name / cities before POIs / non-array tags / type priority / label | 6 | REQ-NAV-030 |
| 50 | 同上 | SearchServiceImpl with fake fuse results > missing scores / one missing score / job result at index 0 | 3 | REQ-NAV-027 |
| 51 | infra/lookups/tests/wp3-graph-and-map.test.ts | readGraphAndMapData > all lookups / poi filter / sign types / roundabout fallback / europe / roundabout present | 6 | REQ-NAV-047, REQ-NAV-048, REQ-NAV-049 |

**合计**：P1-WP3 新增 8 个测试文件、214 个用例（另有 2 个 helper 文件不产生用例：wp3-fixtures.ts、wp3-rsb-mocks.ts）。
用例数复核（vitest json）：wp3-small-units 19、wp3-score-line-mocks 2、wp3-route-step-builder 54、wp3-generate-routes 53、wp3-detect-route-events 34、wp3-search 37、wp3-search-sort 9、wp3-graph-and-map 6 = 214。

## 2. REQ → 测试 → 源码 追踪表

> P3 列给出计划 Go 测试 ID（TBD 前缀在 P3 固化为实际测试名）；P1 列为已存在的 P1 测试映射（无则标 — 并注明负责工作包）。

| REQ | 源码依据 | P1 测试映射（wp3 文件/组） | P3 计划测试 | 状态 |
|---|---|---|---|---|
| REQ-NAV-001 | RT:34-157；generate-routes.ts:86-95 | wp3-generate-routes::generateRouteFromKeys 9 例 | TBD-NAV-001a..c | ✅ |
| REQ-NAV-002 | RT:106-265 | 间接（generateRoutes 组）+ libs/map/tests/routing.test.ts | TBD-NAV-002a..d | ✅（算法本体在 WP2） |
| REQ-NAV-003 | infra/routing/service.ts:9-50 | — | TBD-NAV-003a..b | ⚠ P1 无（infra） |
| REQ-NAV-004 | generate-routes.ts:79-186,619-696 | wp3-generate-routes::generateRouteFromKeys | TBD-NAV-004a..f | ✅ |
| REQ-NAV-005 | generate-routes.ts:619-696 | wp3-generate-routes::ARRIVE banner 4 例 | TBD-NAV-005a..d | ✅ |
| REQ-NAV-006 | generate-routes.ts:520-617 | wp3-generate-routes::generateRoutes + prefab fallbacks | TBD-NAV-006a..e | ✅ |
| REQ-NAV-007 | generate-routes.ts:331-381,857-876 | wp3-generate-routes::reroute 2 例 | TBD-NAV-007a..c | ✅ |
| REQ-NAV-008 | generate-routes.ts:188-329 | wp3-generate-routes::addWaypoint（6+4 例） | TBD-NAV-008a..g | ✅ |
| REQ-NAV-009 | generate-routes.ts:941-975 | wp3-generate-routes::buildRouteFromNodeUids（2+1 例） | TBD-NAV-009a..c | ✅ |
| REQ-NAV-010 | generate-routes.ts:857-939 | wp3-generate-routes::combineRoutes/sliceAndSpreadRoute 5 例 | TBD-NAV-010a..e | ✅ |
| REQ-NAV-011 | game-state.ts:121-176 | wp3-small-units::game-state 2 例 | TBD-NAV-011a..c | ✅ |
| REQ-NAV-012 | score-line.ts:11-92 | wp3-small-units::scoreLine 7 例；wp3-score-line-mocks 2 例 | TBD-NAV-012a..g | ✅ |
| REQ-NAV-013 | generate-routes.ts:698-725 | wp3-generate-routes::getDirectionOnRoad（3 处） | TBD-NAV-013a..c | ✅ |
| REQ-NAV-014 | generate-routes.ts:729-803 | wp3-generate-routes::getDirectionOnPrefab（4+2 例） | TBD-NAV-014a..e | ✅ |
| REQ-NAV-015 | generate-routes.ts:831-855 | wp3-generate-routes::ferry delegate/backward 2 例 | TBD-NAV-015a..b | ✅ |
| REQ-NAV-016 | generate-routes.ts:806-829 | wp3-generate-routes::getRelativePositionOfPoint 2 例 | TBD-NAV-016a..b | ✅ |
| REQ-NAV-017 | generate-routes.ts:385-518 | wp3-generate-routes::calculateFromNodeAndDirection（3+4 例） | TBD-NAV-017a..f | ✅ |
| REQ-NAV-018 | guidance.ts:25-75 | wp3-small-units::guidance 3 例 | TBD-NAV-018a..d | ✅ |
| REQ-NAV-019 | route-step-builder.ts:109-290 | wp3-route-step-builder::roads+prefab merging 11 例 | TBD-NAV-019a..h | ✅ |
| REQ-NAV-020 | route-step-builder.ts:497-773 | wp3-route-step-builder::prefab maneuvers + branch classification（18 例） | TBD-NAV-020a..n | ✅ |
| REQ-NAV-021 | route-step-builder.ts:109-146,292-345,485-494 | wp3-route-step-builder::roundabouts（12 例） | TBD-NAV-021a..e | ✅ |
| REQ-NAV-022 | route-step-builder.ts:355-386,775-870 | wp3-route-step-builder::traffic icons 2 例 | TBD-NAV-022a..d | ✅ |
| REQ-NAV-023 | route-step-builder.ts:445-494 | wp3-route-step-builder::lane guidance refinement 3 例 | TBD-NAV-023a..c | ✅ |
| REQ-NAV-024 | route-step-builder.ts:166-201,347-443 | wp3-route-step-builder::ferries 3 例 + unreachable 1 例 + europe join 1 例 | TBD-NAV-024a..e | ✅ |
| REQ-NAV-025 | route-step-builder.ts:62-107,347-443,485-494 | wp3-route-step-builder::roads/turning/europe（字段断言） | TBD-NAV-025a..d | ✅ |
| REQ-NAV-026 | search.ts:44-103 | wp3-search::createSearchRequest 5 例 | TBD-NAV-026a..e | ✅ |
| REQ-NAV-027 | search.ts:232-422 | wp3-search::search 10 例 + constructor validation + wp3-search-sort::fake fuse 3 例 | TBD-NAV-027a..j | ✅ |
| REQ-NAV-028 | search.ts:424-614 | wp3-search::searchPoi 11 例 + synthesize 2 例 | TBD-NAV-028a..k | ✅ |
| REQ-NAV-029 | search.ts:105-178 | wp3-search::mapper 3 例 + toBaseProperties 3 例 | TBD-NAV-029a..e | ✅ |
| REQ-NAV-030 | search.ts:180-190,616-668 | wp3-search-sort::sortSearchResults 6 例 | TBD-NAV-030a..f | ✅ |
| REQ-NAV-031 | SB:700-1000 | — | TBD-NAV-031a..d | ❌ P1 无（WP7 server） |
| REQ-NAV-032 | SB:1221-1312 | — | TBD-NAV-032a..d | ❌ P1 无（WP7） |
| REQ-NAV-033 | SB:1044-1150 | — | TBD-NAV-033a..d | ❌ P1 无（WP7） |
| REQ-NAV-034 | SB:309-358 | — | TBD-NAV-034a..d | ❌ P1 无（WP7） |
| REQ-NAV-035 | SB:1314-1394,2615-2625 | — | TBD-NAV-035a..f | ❌ P1 无（WP7） |
| REQ-NAV-036 | SB:1396-1485 | — | TBD-NAV-036a..d | ❌ P1 无（WP7） |
| REQ-NAV-037 | SB:2034-2139 | — | TBD-NAV-037a..d | ❌ P1 无（WP7） |
| REQ-NAV-038 | SB:2044-2210 | — | TBD-NAV-038a..e | ❌ P1 无（WP7） |
| REQ-NAV-039 | SB:2212-2259 | — | TBD-NAV-039a..c | ❌ P1 无（WP7） |
| REQ-NAV-040 | SB:715-719,2260-2277 | — | TBD-NAV-040a..c | ❌ P1 无（WP7） |
| REQ-NAV-041 | SB:921-951；AJ:52-151 | — | TBD-NAV-041a..e | ❌ P1 无（WP8 web；服务端数据由 WP3 覆盖） |
| REQ-NAV-042 | SB:2370-2404 | — | TBD-NAV-042a..b | ❌ P1 无（WP7） |
| REQ-NAV-043 | detect-route-events.ts:67-156 | wp3-detect-route-events::detectRouteEvents 3 例 + factory completion 1 例 | TBD-NAV-043a..e | ✅ |
| REQ-NAV-044 | detect-route-events.ts:158-302 | wp3-detect-route-events::createUpdateListener（16 例中 5 例 + construction 2 例） | TBD-NAV-044a..g | ✅ |
| REQ-NAV-045 | detect-route-events.ts:547-613 | wp3-detect-route-events::arrayIndexToRouteIndex（5+1 例） | TBD-NAV-045a..f | ✅ |
| REQ-NAV-046 | detect-route-events.ts:465-537 | wp3-detect-route-events::calculateLocation（4+2 例） | TBD-NAV-046a..f | ✅ |
| REQ-NAV-047 | graph-and-map.ts:42-503 | wp3-graph-and-map::readGraphAndMapData 6 例 | TBD-NAV-047a..f | ✅ |
| REQ-NAV-048 | graph-and-map.ts:267-467 | wp3-graph-and-map::sign 解析（含 europe） | TBD-NAV-048a..k | ✅ |
| REQ-NAV-049 | graph-and-map.ts:469-490 | wp3-graph-and-map::poi 过滤 2 处断言 | TBD-NAV-049a..b | ✅ |
| REQ-NAV-050 | game-state.ts:16-44 | wp3-small-units::toGameState 1 例 | TBD-NAV-050a | ✅ |
| REQ-NAV-051 | game-state.ts:46-119 | wp3-small-units::toThemeMode 5 例 | TBD-NAV-051a..e | ✅ |
| REQ-NAV-052 | constants.ts:1-70 | wp3-small-units::constants 1 例 | TBD-NAV-052a | ✅ |
| REQ-NAV-053 | constants.ts:78-81 | —（常量间接使用） | TBD-NAV-053a | ⚠ P1 未直接断言数值 |
| REQ-NAV-054 | SB:1185-1211,2287-2404,2613-2683 | —（domain 形状有测试，SB 契约无） | TBD-NAV-054a..f | ⚠ 部分 |
| REQ-NAV-055 | PJ:1-40；03-known-defects | —（缺陷域） | TBD-NAV-055a..c（+REQ-BUG 测试） | ⚠ 缺陷域 |

## 3. 覆盖缺口清单（按负责方）

### 3.1 REQ 无 P1 测试（后续补测/由其它 WP 覆盖）

| REQ | 原因 | 负责 | 处理 |
|---|---|---|---|
| REQ-NAV-003 | 路由缓存属 infra，不在 WP3 10 文件 | WP2/P2 | P2 补接口测试；P3 TBD-NAV-003 |
| REQ-NAV-031..042 | 服务端导航行为在 server.ts（WP7 并行补测） | WP7 app-server | WP7 测试完成后回填本表；若 WP7 不覆盖则 P2 追加 |
| REQ-NAV-041 | junction 阈值在 web/app.js（WP8） | WP8 web | WP8 测试完成后回填；服务端数据部分见 REQ-NAV-020/023 |
| REQ-NAV-054 | WS/HTTP 契约属 SB | WP7 | 同 REQ-NAV-031..042 |
| REQ-NAV-055 | 属缺陷域 REQ-BUG-2 | P2/P5 | 由缺陷证据 fixture 在 P5 验证 |

### 3.2 P1 测试无 REQ 的悬空项

- 无。所有 wp3 测试 describe 组均已在上表 §1 映射到 REQ；两个 helper 文件（wp3-fixtures.ts、wp3-rsb-mocks.ts）为测试基建，不产生行为断言，无需映射。
- 既有非 WP3 测试（navigation 包原有 15 个测试文件）不在本表范围；其映射由 P2 全量 TRACEABILITY.md 统一登记。

## 4. 维护规则

1. P3 开始时把 TBD-NAV-xxx 固化为实际 Go 测试名（保持一一对应，不合并/不复用编号）。
2. 任何 REQ 文案变更必须同步本表（同一 PR/提交内）。
3. WP7/WP8 完成 P1 测试后，把对应行 P1 列由 “—” 改为实际测试引用；若发现本草案与实现不符，以 P2 评审结论为准并回填 REQ 文档。
4. 新增 REQ 编号顺延（REQ-NAV-056 起），不复用已删除编号。
5. 每条 REQ 的“验收测试映射”与本节必须一致（抽查规则：随机抽 5 条 REQ，按映射能定位到至少 1 个测试）。

## P2 评审问题状态与修订（ADR-017 / task-90，2026-12-03）

| 问题 | 状态 | 说明 |
|---|---|---|
| P0-001/002 单位体系（NAV 侧） | ✅ RESOLVED | REQ-NAV §0.3/§1 及 REQ-NAV-004/018/025/032/033/038/041/054 相关条目已补唯一链注记：RawRoute/Neighbor/RouteStep/ActiveRoute distance=**game unit**（RawRoute 全量总计，ADR-023）、duration=real second；MAP_SCALE=20 仅服务端显示标称；lngLat metre 为显示层近似；删除“1 物理米=20 游戏米”定义式表述。REQ 编号/P1 映射不变；新增 P3 TBD-NAV-046b/032c（单位链回归，与 TBD-MAP-046b 对应）。 |
| P0-008 map 部（state 字段边界） | ⚪ 不涉及（分类 UIAPI/TEL） | state 快照字段权威属 REQ-UIAPI/REQ-TEL；NAV 只引用 state.nav 显示字段（已在 §0.3/REQ-NAV-032/054 标注显示口径）。 |
| ADR-023 RawRoute 单位/全量总计 | ✅ RESOLVED（P4-prep task-134） | REQ-NAV §2.2/§2.4/§2.5/§2.7（line 141/155/184/187/790 等）已改为 RawRoute/Neighbor/RouteStep/ActiveRoute distance=**game unit**、duration=real second；RawRoute.distance/duration 按 route[1..n-1] 全量总计（legacy 少末端入边=缺陷）；显示换算仅在 server。golden G-03 升 **v1.1**（sha 224c74cc…，全量总计/per-case context/tie-break 修复），P5 按 ADR-023 登记有意差异。 |

### 修订记录

| 日期 | 内容 |
|---|---|
| 2026-12-03 task-90 | 按 ADR-017 改写 REQ-NAV 单位约定（§0.3/§1）与 route/steps/进度/ETA/显示字段注记（REQ-NAV-004/018/025/032/033/038/041/054）；公式中 MAP_SCALE 标注显示标称；样例改为物理米=map metre；P1 测试映射无变化。 |
| 2026-12-03 task-134 | ADR-023：RawRoute/Neighbor 单位改为 game unit、RawRoute 全量总计；G-03 golden v1.1；同步 §2.2/§2.4/§2.7/§3.1 行 141/155/184/187/323/790 与 revision；P1 映射无变化。 |

## P4-W2b 单位修订记录（ADR-023，task-139）

- **修订**：REQ-NAV 中 RawRoute/Route/ActiveRoute/RouteStep 的 distance 单位由“物理米（=map metre）”改为 **game unit（游戏单位）**；duration 保持 **real second**；RawRoute.distance/duration 明确为 route 边全量求和（route[1..n-1]，非 P1 N-1 bug）；score=selected mode 全边加权和；显示换算仅 server 用 MAP_SCALE 标称（REQ-MAP-048）。
- **影响面**：REQ-NAV §0.3 term/单位、§1 ActiveRoute、REQ-NAV-032/033/037/048 样例与行为描述、REQ-NAV-054 route/state 显示字段说明；REQ 编号、P1 测试映射不变。
- **golden**：sealed G-03 routing-vectors v1 的 case totals 仍是 P1 N-1 值（fastest 150/5 等）；P4-W2 按 ADR-023 实现全量求和（300/10 等），待 task-134 生成 G-03 v1.1 后补 golden 断言；nav P4 测试当前断言 route 边全量和。
- **P4 实现**：clean-room internal/nav routing/routes 已按 ADR-023 实现；step totals 同源求和、ARRIVE=0/0。
