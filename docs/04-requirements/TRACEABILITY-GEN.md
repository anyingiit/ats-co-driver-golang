# TRACEABILITY-GEN — REQ-GEN ↔ P1 测试 ↔ 源码 追踪矩阵

| 项目 | 值 |
|---|---|
| 状态 | **v0.2（P2 评审修复 task-101 / ADR-017 单位链；2026-12-03，generator agent）** |
| 评审状态 | P0-001 GEN 部分 **fixed**（REQ-GEN §1/§1.2 已按 ADR-017 重写；详见 §5） |
| 对应需求 | `docs/refactor/04-requirements/REQ-GEN.md`（**105 条 REQ**：REQ-GEN-001..105；v0.2 单位链修订见 §5） |
| 规则 | 每条 REQ 至少 1 个测试映射；P1 每个 generator 测试组都能映射到 REQ；P3 起的 Go 测试名回填本表（TBD-GEN-NNN 为计划 ID，P3 固化） |
| 依据 | P1-WP5 测试目录 `src/packages/clis/generator/**/tests/`（21 个测试文件 + `tests/helpers.ts` + 2 个 fixtures；共 ~237 个断言，其中 1 个既有 describe.skip） |

## 1. P1 测试文件 → REQ 映射

> 用例数为该文件 describe 组的 it 数（`it.each` 按 json reporter 展开后计）；合计 237。真实数据测试在缺少 `~/Library/Application Support/ATS Co-Driver/map/parser` 时自动 skip（不计入失败）。

| # | 测试文件 | describe/用例组 | 用例数 | 覆盖 REQ |
|---|---|---|---|---|
| 1 | GEN/geo-json/tests/extra-labels.test.ts（既有，32 例） | target label text(4)/country(3)/marked city(7)/filter unnamed(5)/apply metadata(6)/error checks(2)/CLI(3)/root(2) | 32 | REQ-GEN-081,082 |
| 2 | GEN/graph/tests/graph.test.ts（既有，3 例） | generateGraph（3） | 3 | REQ-GEN-029,035,036,037,038 |
| 3 | GEN/roundabouts/tests/lane-info.test.ts（既有，1 例，describe.skip） | calculateLaneInfo（1） | 1 | REQ-GEN-091 |
| 4 | WP5T/commands-extra-labels.test.ts | extra-labels command（11） | 11 | REQ-GEN-021,081,082 |
| 5 | WP5T/commands-generators.test.ts | command builders(1)/achievements(2)/Europe(1)/contours(3)/footprints(2)/prefab-curves(3)/data-subset(2)/ets2-villages(2) | 16 | REQ-GEN-002,003,004,005,017..028 相关 |
| 6 | WP5T/commands-map-graph.test.ts | map command(8)/graph command(6)/roundabouts(2)/tippecanoe(5)/builder checks(1) | 22 | REQ-GEN-017,018,020,022,023,042,043,049 |
| 7 | WP5T/commands-search.test.ts | builder checks(1)/ATS(4)/ETS2(1) | 6 | REQ-GEN-025,083,084 |
| 8 | WP5T/commands-spritesheet.test.ts | spritesheet command（3） | 3 | REQ-GEN-019,097,098 |
| 9 | WP5T/composite-roundabouts.test.ts | composite roundabout detection(7)/filterCycles(5) | 12 | REQ-GEN-093,094,095 |
| 10 | WP5T/extra-labels-branches.test.ts | LabelDataProvider branch cases（5） | 5 | REQ-GEN-082 |
| 11 | WP5T/geo-json-achievements.test.ts | visitCityData(2)/delivery(3)/companies+triggers(2)/ferries(1)/delivery points(5)/delivery logs(2)/limit data(1)/unreachable+guard helpers(6) | 22 | REQ-GEN-075..079 |
| 12 | WP5T/geo-json-map-prefabs.test.ts | city scale ranks(2)/ETS2 ferry guards(2)/prefab road inference(1)/coalescing rules(3)/dual carriageways(1)/v-junction fusion(6) | 15 | REQ-GEN-056..059,061,062,064..066,068,069 |
| 13 | WP5T/geo-json-map-real.test.ts | convertToMapGeoJson real focused data（2，缺少真实数据时 skip） | 2 | REQ-GEN-053..074（真实数据间接） |
| 14 | WP5T/geo-json-map-synthetic.test.ts | ferries(3)/ETS2 cities(1)/traffic(2)/exit signs(3)/dlc guards(4) | 13 | REQ-GEN-054,055,065,066,068..072,074 |
| 15 | WP5T/geo-json-small.test.ts | createNormalizeFeature(4)/footprints(2)/contours(2)/prefab-curves(2)/populated-places(2)/dlc guards(3)/logger(2)/path-helpers(2)/focus-options(4) | 23 | REQ-GEN-002,003,016,054,070,080,085..087 |
| 16 | WP5T/graph-real.test.ts | generateGraph real focused map data（2，缺少真实数据时 skip） | 2 | REQ-GEN-029..034,038,044..050,104 |
| 17 | WP5T/graph-support.test.ts | toDemoGraph(3)/checkGraph(2) | 5 | REQ-GEN-051,052 |
| 18 | WP5T/graph-synthetic.test.ts | DLC filtering(3)/ferries(4)/special cases(3)/facility prefabs(1)/speed limits+parking(2)/island facilities(3) | 16 | REQ-GEN-030..047,105 |
| 19 | WP5T/index-check.test.ts | generator CLI main()（2） | 2 | REQ-GEN-001 |
| 20 | WP5T/index.test.ts | generator CLI entrypoint（1） | 1 | REQ-GEN-001 |
| 21 | WP5T/path-helpers-empty-home.test.ts | untildify without home dir（1） | 1 | REQ-GEN-002 |
| 22 | WP5T/roundabouts.test.ts | scoring(4)/cycles(5)/graph(6)/lane-info(2)/prefab-roundabouts(7) | 24 | REQ-GEN-088..092 |

**合计**：21 个测试文件、~237 用例（既有 3 个文件 36 例 + WP5T 新增/修改的其余文件）。辅助文件：`tests/helpers.ts`（fixture builders，无行为断言）、`tests/fixtures/roundabout-prefabs.ts` + `prefab-fixtures.ts`（从真实 ATS parser 输出只读提取的 prefab 描述，供黄金对照，无断言）。

## 2. REQ → 源码依据 → P1 测试 → P3 计划测试 追踪表

> P3 列给出计划 Go 测试 ID（TBD 前缀在 P3 固化为实际测试名）；状态：✅=P1 有直接/足够映射；⚠=仅间接或需 P3 补；❌=P1 无（当前无）。

| REQ | 源码依据 | P1 测试映射（WP5T/既有） | P3 计划测试 | 状态 |
|---|---|---|---|---|
| REQ-GEN-001 | GEN/index.ts:17-44 | WP5T/index.test.ts::generator CLI entrypoint；WP5T/index-check.test.ts::generator CLI main() | TBD-GEN-001a | ✅ |
| REQ-GEN-002 | CMD/path-helpers.ts:1-22 | WP5T/geo-json-small.test.ts::path-helpers；path-helpers-empty-home；commands-generators::command builders | TBD-GEN-002a | ✅ |
| REQ-GEN-003 | CMD/focus-options.ts:1-27 | WP5T/geo-json-small.test.ts::parseFocusOptions（4） | TBD-GEN-003a | ✅ |
| REQ-GEN-004 | CMD/*.ts builder 段 | WP5T/commands-generators::command builders；commands-map-graph::command builder checks | TBD-GEN-004a | ✅ |
| REQ-GEN-005 | CMD/*.ts handler dryRun 分支 | WP5T/commands-generators（data-subset/contours/achievements/spritesheet dry run）；commands-map-graph（map/graph dryRun、footprints quirk） | TBD-GEN-005a | ✅ |
| REQ-GEN-006 | LIO/mapped-data.ts:188-210,600-622；GEN/index.ts | ⚠ 无端到端 exit code 断言；WP5T commands 测试覆盖不触发路径；P3 需补 | TBD-GEN-006a | ⚠ |
| REQ-GEN-007 | GEN/logger.ts；各 handler | WP5T/geo-json-small.test.ts::logger（2） | TBD-GEN-007a | ⚠ 日志文本非严格断言 |
| REQ-GEN-008 | LIO/mapped-data.ts:132-143,600-622 | 全部 WP5T commands fixture（helpers.makeParserDir） | TBD-GEN-008a | ✅（缺文件路径由 WP1 io 测试覆盖） |
| REQ-GEN-009 | LIO/mapped-data.ts:94-158,626-648 | 全部 WP5T commands round-trip fixtures；WP1 io 测试 | TBD-GEN-009a | ✅ |
| REQ-GEN-010 | LIO/mapped-data.ts:188-263,270-390,480-500 | WP5T/geo-json-map-real.test.ts（focus）；commands focus 用例 | TBD-GEN-010a | ✅ |
| REQ-GEN-011 | LIO/mapped-data.ts:252-585 | WP5T/geo-json-map-real.test.ts；commands fixtures | TBD-GEN-011a | ⚠ 引用裁剪仅间接断言 |
| REQ-GEN-012 | LIO/mapped-data.ts:145-186；CMD/map.ts | WP5T/commands-map-graph::map command > applies force-secret data overrides | TBD-GEN-012a | ✅ |
| REQ-GEN-013 | LIO/mapped-data.ts:11-90 | 全部 WP5T commands/fixtures 间接 | TBD-GEN-013a | ✅ |
| REQ-GEN-014 | LIO/write.ts:42-64 | 全部读取产物测试（readFileJson 可解析） | TBD-GEN-014a | ✅ |
| REQ-GEN-015 | LIO/write.ts:8-40,66-94 | WP5T/commands-map-graph graph/roundabouts 命令；graph-real | TBD-GEN-015a | ✅ |
| REQ-GEN-016 | GJ/normalize.ts:1-77；LM/projections.ts | WP5T/geo-json-small.test.ts::createNormalizeFeature（5） | TBD-GEN-016a | ✅ |
| REQ-GEN-017 | CMD/map.ts:1-216 | WP5T/commands-map-graph::map command（8） | TBD-GEN-017a | ✅ |
| REQ-GEN-018 | CMD/graph.ts:1-110 | WP5T/commands-map-graph::graph command（6） | TBD-GEN-018a | ✅ |
| REQ-GEN-019 | CMD/spritesheet.ts:1-283 | WP5T/commands-spritesheet::spritesheet command（3） | TBD-GEN-019a | ✅ |
| REQ-GEN-020 | CMD/roundabouts.ts:1-90 | WP5T/commands-map-graph::roundabouts command（2） | TBD-GEN-020a | ✅ |
| REQ-GEN-021 | CMD/extra-labels.ts:1-193 | WP5T/commands-extra-labels::extra-labels command（11） | TBD-GEN-021a | ✅ |
| REQ-GEN-022 | CMD/footprints.ts:1-128 | WP5T/commands-generators::footprints command（2）；commands-map-graph tippecanoe（含 dryRun quirk） | TBD-GEN-022a | ✅ |
| REQ-GEN-023 | CMD/contours.ts:1-126 | WP5T/commands-generators::contours command（3）；commands-map-graph tippecanoe（2） | TBD-GEN-023a | ✅ |
| REQ-GEN-024 | CMD/achievements.ts:1-69 | WP5T/commands-generators::achievements command（2+Europe 1） | TBD-GEN-024a | ✅ |
| REQ-GEN-025 | CMD/search.ts:1-575 | WP5T/commands-search::search command: ATS（4）/ETS2（1）/builder checks（1） | TBD-GEN-025a | ✅ |
| REQ-GEN-026 | CMD/data-subset.ts:1-142 | WP5T/commands-generators::data-subset command（2） | TBD-GEN-026a | ✅ |
| REQ-GEN-027 | CMD/ets2-villages.ts:1-124 | WP5T/commands-generators::ets2-villages command（2） | TBD-GEN-027a | ✅ |
| REQ-GEN-028 | CMD/prefab-curves.ts:1-101 | WP5T/commands-generators::prefab-curves command（3） | TBD-GEN-028a | ✅ |
| REQ-GEN-029 | GR/graph.ts:93-330 | WP5T/graph-synthetic 全部 describe；graph/tests/graph.test.ts::generateGraph（3）；graph-real（2） | TBD-GEN-029a | ✅（合成+真实） |
| REQ-GEN-030 | GR/graph.ts:126-153 | WP5T/graph-synthetic::DLC filtering and prefab definitions（3） | TBD-GEN-030a | ✅ |
| REQ-GEN-031 | GR/graph.ts:155-176 | WP5T/graph-synthetic::facility prefabs / island facilities 间接 | TBD-GEN-031a | ✅ |
| REQ-GEN-032 | GR/graph.ts:178-215 | graph 全部测试间接 | TBD-GEN-032a | ⚠ 无独立断言 |
| REQ-GEN-033 | GR/graph.ts:226-286 | WP5T/graph-synthetic::island facilities and prefab connectivity（3，含 island company throw） | TBD-GEN-033a | ✅ |
| REQ-GEN-034 | GR/graph.ts:110-112,1157-1216,1443-1458,1604-1610 | graph/tests/graph.test.ts（方向/距离）；graph-synthetic::speed limits | TBD-GEN-034a | ✅ |
| REQ-GEN-035 | GR/graph.ts:1218-1249 | graph/tests/graph.test.ts（one/two-way）；graph-real | TBD-GEN-035a | ✅ |
| REQ-GEN-036 | GR/graph.ts:1250-1322,1368-1421 | graph/tests/graph.test.ts（prefab 3 例）；graph-synthetic::no lane connections | TBD-GEN-036a | ✅ |
| REQ-GEN-037 | GR/graph.ts:1323-1362 | graph/tests/graph.test.ts（company）；graph-real | TBD-GEN-037a | ✅ |
| REQ-GEN-038 | GR/graph.ts:336-390 | graph/tests/graph.test.ts（dead-end fudge 断言） | TBD-GEN-038a | ✅ |
| REQ-GEN-039 | GR/graph.ts:392-472 | WP5T/graph-synthetic::island company throw | TBD-GEN-039a | ✅ |
| REQ-GEN-040 | GR/graph.ts:474-489 | WP5T/graph-synthetic::adds the Lamar, CO company exit edge | TBD-GEN-040a | ✅ |
| REQ-GEN-041 | GR/graph.ts:987-1151 | WP5T/graph-synthetic::generateGraph: ferries（USA 2 例） | TBD-GEN-041a | ✅ |
| REQ-GEN-042 | GR/graph.ts:1030-1097,1141-1150 | WP5T/graph-synthetic::ferries（ETS2/fallback） | TBD-GEN-042a | ✅ |
| REQ-GEN-043 | GR/graph.ts:1153-1155,1225-1231；CMD/graph.ts | WP5T/commands-map-graph::warns about inconsistent road links | TBD-GEN-043a | ⚠ 全局计数语义待定（BUG-CAND-004） |
| REQ-GEN-044 | GR/graph.ts:504-563,1489-1592 | WP5T/graph-synthetic::facility prefabs（description 断言） | TBD-GEN-044a | ✅ |
| REQ-GEN-045 | GR/graph.ts:565-665 | WP5T/graph-synthetic::island facilities（USA duplicate/ETS2 warn） | TBD-GEN-045a | ✅ |
| REQ-GEN-046 | GR/graph.ts:666-750 | graph-real（真实数据覆盖）；合成测试部分覆盖 | TBD-GEN-046a | ⚠ 合成仅部分 |
| REQ-GEN-047 | GR/graph.ts:760-854 | graph-real；WP5T/graph-synthetic::parking POIs（2 例） | TBD-GEN-047a | ✅ |
| REQ-GEN-048 | GR/graph.ts:856-975 | graph-real（facility:unreachable / edge:unknown-node 断言） | TBD-GEN-048a | ✅ |
| REQ-GEN-049 | GR/graph.ts:114,437-461,856-975 | graph-real；commands-map-graph graph debug command | TBD-GEN-049a | ✅ |
| REQ-GEN-050 | GR/graph.ts:980-985；MAP §3 | graph-real（规模/结构） | TBD-GEN-050a | ⚠ 不变量部分由 MAP REQ-MAP-016..018 |
| REQ-GEN-051 | GR/check-graph.ts:1-131 | WP5T/graph-support::checkGraph（2，mock Tinypool） | TBD-GEN-051a | ✅ |
| REQ-GEN-052 | GR/demo-graph.ts:1-126 | WP5T/graph-support::toDemoGraph（3） | TBD-GEN-052a | ✅ |
| REQ-GEN-053 | GJ/map.ts:81-170,546-674 | WP5T/geo-json-map-real（2）；geo-json-map-synthetic::empty data | TBD-GEN-053a | ✅ |
| REQ-GEN-054 | GJ/map.ts:676-715 | WP5T/geo-json-map-synthetic::dlc guards（3） | TBD-GEN-054a | ✅ |
| REQ-GEN-055 | GJ/map.ts:156-158,1029-1049 | WP5T/geo-json-map-synthetic::adds dlcGuard to roads and map areas | TBD-GEN-055a | ✅ |
| REQ-GEN-056 | GJ/map.ts:260-321,1451-1574 | geo-json-map-real；geo-json-map-prefabs::coalescing/dual | TBD-GEN-056a | ✅ |
| REQ-GEN-057 | GJ/map.ts:1507-1556 | WP5T/geo-json-map-prefabs::dual carriageways | TBD-GEN-057a | ✅ |
| REQ-GEN-058 | GJ/map.ts:538-544,862-1027 | WP5T/geo-json-map-prefabs::road coalescing rules（3） | TBD-GEN-058a | ✅ |
| REQ-GEN-059 | GJ/map.ts:1576-1635 | WP5T/geo-json-map-prefabs::coalescing rules（间接） | TBD-GEN-059a | ⚠ 十项真值表未逐项断言 |
| REQ-GEN-060 | LM/roads.ts:4-53 | WP5T/geo-json-map-prefabs::prefab road inference；WP2T/roads | TBD-GEN-060a | ✅（依赖域 WP2 有测试） |
| REQ-GEN-061 | GJ/map.ts:322-430,1310-1449 | geo-json-map-real；geo-json-map-prefabs::v-junction | TBD-GEN-061a | ✅ |
| REQ-GEN-062 | GJ/map.ts:1310-1449,1418-1449 | WP5T/geo-json-map-prefabs::prefab road inference | TBD-GEN-062a | ✅ |
| REQ-GEN-063 | GJ/map.ts:1253-1308 | 由 prefab 相关测试间接 | TBD-GEN-063a | ⚠ 无独立断言 |
| REQ-GEN-064 | GJ/map.ts:322-536 | WP5T/geo-json-map-prefabs::v-junction fusion（6） | TBD-GEN-064a | ✅ |
| REQ-GEN-065 | GJ/map.ts:546-575,618 | WP5T/geo-json-map-prefabs::city scale ranks（USA） | TBD-GEN-065a | ✅ |
| REQ-GEN-066 | GJ/map.ts:576-617 | WP5T/geo-json-map-prefabs::ranks ETS2 cities；geo-json-map-synthetic::ETS2 cities | TBD-GEN-066a | ✅ |
| REQ-GEN-067 | GJ/map.ts:618-653,1216-1251 | geo-json-map-real（debug/城市点） | TBD-GEN-067a | ⚠ 城市点坐标无独立断言 |
| REQ-GEN-068 | GJ/map.ts:159-233,1051-1081 | WP5T/geo-json-map-synthetic::ferries（dedupe）；geo-json-map-prefabs::ETS2 ferry DLC guards | TBD-GEN-068a | ✅ |
| REQ-GEN-069 | GJ/map.ts:176-233,1051-1190 | WP5T/geo-json-map-synthetic::ferries（3）；geo-json-map-prefabs::sorts endpoints | TBD-GEN-069a | ✅ |
| REQ-GEN-070 | GJ/map.ts:623-624,1192-1209 | geo-json-map-real；geo-json-map-synthetic::dlc guards | TBD-GEN-070a | ✅ |
| REQ-GEN-071 | GJ/map.ts:626-632,717-771 | WP5T/geo-json-map-synthetic::traffic features（2） | TBD-GEN-071a | ✅ |
| REQ-GEN-072 | GJ/map.ts:634-635,773-860 | WP5T/geo-json-map-synthetic::exit signs（3） | TBD-GEN-072a | ✅ |
| REQ-GEN-073 | GJ/map.ts:235-258,665 | 间接（不输出） | TBD-GEN-073a | ⚠ 死输出路径（CLEANUP-009） |
| REQ-GEN-074 | GJ/map.ts:637-653,655-673 | WP5T/geo-json-map-real（debug） | TBD-GEN-074a | ✅ |
| REQ-GEN-075 | GJ/achievements.ts:48-104,337-452 | WP5T/geo-json-achievements::visitCityData（2）；commands achievements | TBD-GEN-075a | ✅ |
| REQ-GEN-076 | GJ/achievements.ts:105-152,282-335 | WP5T/geo-json-achievements::delivery（3）；unreachable helpers（specialTransport） | TBD-GEN-076a | ✅ |
| REQ-GEN-077 | GJ/achievements.ts:153-192,361-409 | WP5T/geo-json-achievements::companies and triggers（2）/delivery logs（2） | TBD-GEN-077a | ✅ |
| REQ-GEN-078 | GJ/achievements.ts:193-226,410-459 | WP5T/geo-json-achievements::ferries/limit data（2） | TBD-GEN-078a | ✅ |
| REQ-GEN-079 | GJ/achievements.ts:228-281 | WP5T/geo-json-achievements::delivery points（5，含 CA throw/ETS2） | TBD-GEN-079a | ✅ |
| REQ-GEN-080 | GJ/populated-places.ts；GEN/dlc-guards.ts | WP5T/geo-json-small::populated-places（2）/buildDlcGuardSpatialIndex（3） | TBD-GEN-080a | ✅ |
| REQ-GEN-081 | GJ/extra-labels.ts:206-468 | 既有 extra-labels.test.ts（target label text/country/marked city/filter unnamed 共 19 例）；extra-labels-branches | TBD-GEN-081a | ✅ |
| REQ-GEN-082 | GJ/extra-labels.ts:550-776 | extra-labels.test.ts（apply metadata/error checks/CLI 11 例）；extra-labels-branches（5）；commands-extra-labels（11） | TBD-GEN-082a | ✅ |
| REQ-GEN-083 | CMD/search.ts:380-547 | WP5T/commands-search::search command: ATS（4） | TBD-GEN-083a | ✅ |
| REQ-GEN-084 | CMD/search.ts:112-378 | WP5T/commands-search（ATS happy/非 US throw/unknown country/ETS2） | TBD-GEN-084a | ✅ |
| REQ-GEN-085 | GJ/contours.ts:1-103 | WP5T/geo-json-small::convertToContoursGeoJson（2）；commands-generators contours（4） | TBD-GEN-085a | ✅ |
| REQ-GEN-086 | GJ/prefab-curves.ts:1-80 | WP5T/geo-json-small::convertToPrefabCurvesGeoJson（2）；commands-generators（3） | TBD-GEN-086a | ✅ |
| REQ-GEN-087 | GJ/footprints.ts:1-49 | WP5T/geo-json-small::convertToFootprintsGeoJson（2） | TBD-GEN-087a | ✅ |
| REQ-GEN-088 | RND/scoring.ts:1-81 | WP5T/roundabouts.test.ts::roundabouts/scoring（4） | TBD-GEN-088a | ✅ |
| REQ-GEN-089 | RND/cycles.ts:1-120 | WP5T/roundabouts.test.ts::roundabouts/cycles（5） | TBD-GEN-089a | ✅ |
| REQ-GEN-090 | RND/graph.ts:1-157 | WP5T/roundabouts.test.ts::roundabouts/graph（6） | TBD-GEN-090a | ✅ |
| REQ-GEN-091 | RND/lane-info.ts:1-131 | WP5T/roundabouts.test.ts::roundabouts/lane-info（2）；既有 lane-info.test.ts | TBD-GEN-091a | ✅ |
| REQ-GEN-092 | RND/prefab-roundabouts.ts:1-96 | WP5T/roundabouts.test.ts::roundabouts/prefab-roundabouts（7） | TBD-GEN-092a | ✅ |
| REQ-GEN-093 | RND/composite-roundabouts.ts:54-172 | WP5T/composite-roundabouts.test.ts::composite roundabout detection（7） | TBD-GEN-093a | ✅ |
| REQ-GEN-094 | RND/composite-roundabouts.ts:173-292 | WP5T/composite-roundabouts.test.ts（含 debug files） | TBD-GEN-094a | ✅ |
| REQ-GEN-095 | RND/composite-roundabouts.ts:295-413 | WP5T/composite-roundabouts.test.ts::filterCycles（5） | TBD-GEN-095a | ✅ |
| REQ-GEN-096 | RND/lane-info.ts；LIO/roundabouts-data.ts；LIO/write.ts | WP5T/commands-map-graph::roundabouts command；WP1 LIO | TBD-GEN-096a | ⚠ 不变量部分靠 MAP/命令测试 |
| REQ-GEN-097 | CMD/spritesheet.ts:89-230,232-282 | WP5T/commands-spritesheet::packs sprites（bigshield/padded） | TBD-GEN-097a | ✅ |
| REQ-GEN-098 | CMD/spritesheet.ts:89-155 | WP5T/commands-spritesheet（3） | TBD-GEN-098a | ✅ |
| REQ-GEN-099 | LM/prefabs.ts:33-49 | graph/map 测试间接；WP2T/prefabs | TBD-GEN-099a | ⚠ 间接 |
| REQ-GEN-100 | LM/prefabs.ts:519-802 | WP5T/roundabouts/graph-synthetic 依赖；WP2T/prefabs（WP2 域） | TBD-GEN-100a | ✅（WP2 域权威） |
| REQ-GEN-101 | LM/prefabs.ts:95-640 | WP5T/geo-json-map-prefabs（v-junction）；WP2T/prefabs（14 例） | TBD-GEN-101a | ✅（WP2 域权威） |
| REQ-GEN-102 | LIO/graph-data.ts；LIO/roundabouts-data.ts；LIO/file-source.ts | WP5T/commands-map-graph 往返；WP1 LIO 测试 | TBD-GEN-102a | ✅ |
| REQ-GEN-103 | 各 handler/write | ⚠ 无字节级确定性测试；P3 需补 | TBD-GEN-103a | ⚠ |
| REQ-GEN-104 | 全模块 | WP5T/graph-real.test.ts（性能实测）；P1 单文件 <60s | TBD-GEN-104a | ⚠ 内存/大输入未验证 |
| REQ-GEN-105 | GR/graph.ts；REQ-GEN-006 | WP5T/graph-synthetic DLC filtering；commands-map-graph inconsistent links | TBD-GEN-105a | ⚠ 部分策略仅间接 |

## 3. 覆盖缺口与后续动作

### 3.1 P1 直接断言不足（P3 必须补）

| REQ | 缺口 | 补测建议 |
|---|---|---|
| REQ-GEN-006 | 无端到端 exit code 断言（仅靠 process.exit 分支与 yargs 行为） | P3 用子进程/Go os.Exit 断言：缺文件→1、未知 focus city→2、多命令→1、--help→0 |
| REQ-GEN-007 | 日志/进度文本未严格断言（有意） | P3 只断言级别/结构；可选快照 |
| REQ-GEN-011,032,037,046,050,059,063,067,073,096,099,103,104,105 | 部分算法/不变量靠真实数据或间接断言 | 补目标性用例：引用裁剪计数、sector 桶、closestInGraph 分支、islandAreas、coalescing 真值表逐项、augment 偏移、city 点坐标、divider 输出决策、roundabouts 不变量、toMapPosition 公式、确定性 hash、内存/大输入、容错策略矩阵 |
| REQ-GEN-103 | 无“同输入两跑字节一致”测试 | P3 加确定性测试（JSON 规范化 hash） |
| REQ-GEN-104 | 内存峰值未测 | P6 CI 目标；P3 记录性能基线 |

### 3.2 清理/缺陷项的追踪

- REQ-CLEANUP-GEN-001..007 对应 `src/coverage-exemptions.json` 中 generator 的 7 条豁免（已由 lead 审批写入，P1 gate 34/34 PASS）；P2 从需求/实现中删除，不进入 Go。
- REQ-CLEANUP-GEN-008（未使用 resources）、009（divider 不输出）、010（map 命令空 TODO 块）为文档级候选，P2 需求评审确认后处理。
- REQ-BUG-GEN-CAND-001（footprints 忽略 dryRun）、002（routesToPoints 解构 bug）、003（eachDeliveryPoint guard 0 assert）、004（inconsistentRoadLinks 全局计数）、005（缺 DLC 不可达子图）为缺陷候选；P5 行为对照前由 P2 决策修复 vs 记录为产品变更。注意 REQ-BUG-GEN-CAND-001/003 的当前行为已在 P1 测试中固定（见 WP5T/commands-map-graph、geo-json-achievements），修复时需同步更新测试与需求。

### 3.3 与其它域文档的去重边界

- 产物 schema（map.geojson 各 feature、graph.json、sprites）以 `REQ-MAP.md`（REQ-MAP-003..019）为权威；本文 REQ-GEN-050/056..074 只补生成算法与常量。
- parser 输入生成语义以 `REQ-PARSER.md` 为权威；本文 REQ-GEN-008/009/013 只定义消费契约。
- graph 消费/routing 算法（findRoute、Neighbor 使用）以 `REQ-NAV.md` 为权威；本文 REQ-GEN-041/042/051 只定义生成侧边语义与 check 行为。
- libs/map 纯函数（prefabs/roads/projections）由 WP2 域（REQ-MAP/lib 部分与 WP2T 测试）覆盖；本文 REQ-GEN-099..101 给出 generator 依赖的算法摘要与黄金样本位置。

## 4. 维护规则

1. P3 开始时把 TBD-GEN-NNN 固化为实际 Go 测试名（一一对应，不合并/不复用编号）。
2. 任何 REQ 文案变更必须同步本表（同一提交/PR）；REQ 新增编号顺延（REQ-GEN-106 起）。
3. P3/P4 发现的实现行为差异若无法对齐，登记 REQ-BUG-GEN-CAND-* 并在 P5 回归报告决策。
4. 抽查规则：随机抽 5 条 REQ，按本表应能定位至少 1 个 P1 测试；P3 后应能定位至少 1 个 Go 测试。
5. 本文档不引用源码行作为实现依据；行号仅用于 P1 证据追溯。
6. **单位链**：任何新增/修改 REQ 的距离/坐标/时长表述必须遵循 ADR-017 + GLOSSARY §2.3（game unit / map metre / real second），引用 REQ-GEN §1.2；不得在本表或 REQ 中重新定义单位。

## 5. 评审修订记录（task-101 / ADR-017 单位链）

| 项 | 内容 |
|---|---|
| 触发 | P2 评审 P0-001 GEN 部分；**ADR-017**（单位/坐标唯一链），与 REQ-LIB/REQ-MAP/REQ-NAV/GLOSSARY 同批修订（task-89/90） |
| 修订范围 | `REQ-GEN.md`：§0.3 单位约定、§1 术语/单位表重写、新增 §1.2 每轴换算 golden、§1.1 几何函数单位注明、正文单位注释（focus/sector/graph/ferry/roundabouts/geojson/search/footprints/spritesheet 等） |
| 行数（git diff） | **125 行变更（+79 / −46）**；其中 §1.2 新增/移动 27 行；REQ 数量/编号不变（仍 105） |
| 核心变更 | 删除“游戏单位/游戏米 1:1”“物理米 20 倍由 server 层处理”等错误表述；唯一链：**game unit**（原始 X/Z，非米）→ **map metre**（每轴：ATS 东 19.6470 / 北 19.6884；ETS2 东 19.2283 / 北 19.0778 m/unit）→ **physical metre = map metre**；`MAP_SCALE=20` 仅 server 显示标称，generator 不使用；新增 golden：1000 game unit → **19,647.0 / 19,688.4** map metre（东/北），4.5/4000/5000 样例见 §1.2 |
| 保留口径 | P1 `duration = distance / (speedMph × 0.44704)`，distance 取 **game unit 数值**、P1 未乘 map metre 系数 → duration 为 P1 可观察口径 real second（非严格物理秒；P5 按同公式对齐，物理语义待校准）；distance 序列化仍 2 位小数 |
| 残留检查（2026-12-03） | `游戏米` 误用 **0**（2 处为§0.3/§1 禁止项引用）；`游戏单位` 仅 §1 定义行“game unit（游戏单位）”；`1 游戏单位` / `20 倍` / `由 server 层处理` / `米级精度` / `100 米` = **0**；`19.7553` 仅 §1.2 禁止项说明（允许 P5 黄金样例）；`MAP_SCALE` 仅显示层/禁止项说明 |
| 对 P3/P5 的影响 | REQ ID 与行为断言不变；P3 新增/调整：单位换算 golden（§1.2 表）与 duration 公式口径断言；P5 对照时 distance 按 game unit、duration 按 P1 公式比较，不得把数值解释为物理秒/米 |

> 相关文档：`ADR.md` ADR-017；`GLOSSARY.md §2.3`（唯一权威细则）；`REQ-MAP.md §1/REQ-MAP-046..050`；`REQ-LIB-002`；`REQ-NAV` route distance/duration 口径。
