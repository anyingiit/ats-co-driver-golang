# generator REQ 覆盖矩阵（P3-WP5 / task-110）

| 项 | 值 |
|---|---|
| 状态 | P3 骨架（clean-room RED，P4 转绿） |
| 规格 | docs/refactor/phase-3-parser-generator-tests.md 附录 B |
| REQ 覆盖 | **105/105**（REQ-GEN-001..105） |
| 顶层测试 | 106（105 REQ + 1 auxiliary TestGenGoldenRegistryDeclared） |
| 子用例 | 521（RunGenSkeleton 表驱动；P4 保留 case 名替换断言） |
| 测试文件 | 29 个（tests/go/generator/*，含 commands/ 12 文件） |
| 红基线 | top FAIL 106 / PASS 0；sub FAIL 521 / PASS 0；marker P3-RED-UNIMPLEMENTED |
| 证据 | tests/reports/red-baseline-generator.txt、tests/reports/red-run-generator.json |
| 黄金依赖 | GG-01..GG-10（GG-04/07/08/09/10 pending-golden；其余 sealed-reuse 到 G-01/G-05/G-06/fixtures-mini-map） |

## 105 行映射

| # | REQ | 摘要 | 文件 | Go 测试 | 层级 | Golden | TBD-GEN / TBD-IF | 状态 |
|---|---|---|---|---|---|---|---|---|
| 1 | REQ-GEN-001 | CLI 入口与命令注册 | cli_contract_test.go | TestGen_001 | integration/subprocess | GG-07 | TBD-GEN-001a / TBD-IF-GEN-001 | RED（P4 pending） |
| 2 | REQ-GEN-002 | 子命令通用参数约定 | cli_contract_test.go | TestGen_002 | integration/subprocess | GG-07 | TBD-GEN-002a / TBD-IF-GEN-002 | RED（P4 pending） |
| 3 | REQ-GEN-003 | focus 选项解析（map/data-subset/prefab-curves） | cli_contract_test.go | TestGen_003 | integration/subprocess | GG-07 | TBD-GEN-003a / TBD-IF-GEN-003 | RED（P4 pending） |
| 4 | REQ-GEN-004 | map 选项解析与单值校验 | cli_contract_test.go | TestGen_004 | integration/subprocess | GG-07 | TBD-GEN-004a / TBD-IF-GEN-004 | RED（P4 pending） |
| 5 | REQ-GEN-005 | dryRun 语义矩阵 | cli_contract_test.go | TestGen_005 | integration/subprocess | GG-07 | TBD-GEN-005a / TBD-IF-GEN-005 | RED（P4 pending） |
| 6 | REQ-GEN-006 | 退出码与错误传播 | cli_contract_test.go | TestGen_006 | integration/subprocess | GG-07 | TBD-GEN-006a / TBD-IF-GEN-006 | RED（P4 pending） |
| 7 | REQ-GEN-007 | 日志与进度输出 | cli_contract_test.go | TestGen_007 | integration/subprocess | GG-07 | TBD-GEN-007a / TBD-IF-GEN-007 | RED（P4 pending） |
| 8 | REQ-GEN-008 | 输入目录与文件命名 | loader_mappeddata_test.go | TestGen_008 | unit+golden | GG-06 | TBD-GEN-008a / TBD-IF-GEN-008 | RED（P4 pending） |
| 9 | REQ-GEN-009 | JSON 值格式与 bigint 转换 | loader_mappeddata_test.go | TestGen_009 | unit+golden | GG-06 | TBD-GEN-009a / TBD-IF-GEN-009 | RED（P4 pending） |
| 10 | REQ-GEN-010 | focus 过滤：解析与逐 key 半径 | loader_mappeddata_test.go | TestGen_010 | unit+golden | GG-06 | TBD-GEN-010a / TBD-IF-GEN-010 | RED（P4 pending） |
| 11 | REQ-GEN-011 | focus 派生过滤与引用裁剪 | loader_mappeddata_test.go | TestGen_011 | unit+golden | GG-06 | TBD-GEN-011a / TBD-IF-GEN-011 | RED（P4 pending） |
| 12 | REQ-GEN-012 | dataOverrides（forceSecret） | loader_mappeddata_test.go | TestGen_012 | unit+golden | GG-06 | TBD-GEN-012a / TBD-IF-GEN-012 | RED（P4 pending） |
| 13 | REQ-GEN-013 | MappedData 形状与消费者契约 | loader_mappeddata_test.go | TestGen_013 | unit+golden | GG-06 | TBD-GEN-013a / TBD-IF-GEN-013 | RED（P4 pending） |
| 14 | REQ-GEN-014 | GeoJSON 文件写出格式 | serialize_test.go | TestGen_014 | unit+golden | GG-05 | TBD-GEN-014a / TBD-IF-GEN-014 | RED（P4 pending） |
| 15 | REQ-GEN-015 | graph/roundabouts/array 文件序列化 | serialize_test.go | TestGen_015 | unit+golden | GG-05 | TBD-GEN-015a / TBD-IF-GEN-015 | RED（P4 pending） |
| 16 | REQ-GEN-016 | 坐标 normalize（WGS84 投影与精度） | serialize_test.go | TestGen_016 | unit+golden | GG-05 | TBD-GEN-016a / TBD-IF-GEN-016 | RED（P4 pending） |
| 17 | REQ-GEN-017 | map 命令（地图 GeoJSON/瓦片） | commands/map_test.go | TestGen_017 | integration+golden | GG-02 | TBD-GEN-017a / TBD-IF-GEN-017 | RED（P4 pending） |
| 18 | REQ-GEN-018 | graph 命令与 demo/debug 输出 | commands/graph_test.go | TestGen_018 | integration+golden | GG-01 | TBD-GEN-018a / TBD-IF-GEN-018 | RED（P4 pending） |
| 19 | REQ-GEN-019 | spritesheet 命令 | commands/spritesheet_test.go | TestGen_019 | integration+golden | GG-03 | TBD-GEN-019a / TBD-IF-GEN-019 | RED（P4 pending） |
| 20 | REQ-GEN-020 | roundabouts 命令 | commands/roundabouts_test.go | TestGen_020 | integration+golden | GG-04 | TBD-GEN-020a / TBD-IF-GEN-020 | RED（P4 pending） |
| 21 | REQ-GEN-021 | extra-labels 命令（地图标签） | commands/extra_labels_test.go | TestGen_021 | integration+golden | GG-08 | TBD-GEN-021a / TBD-IF-GEN-021 | RED（P4 pending） |
| 22 | REQ-GEN-022 | footprints 命令 | commands/footprints_test.go | TestGen_022 | integration+golden | GG-08 | TBD-GEN-022a / TBD-IF-GEN-022 | RED（P4 pending） |
| 23 | REQ-GEN-023 | contours 命令（等高线） | commands/contours_test.go | TestGen_023 | integration+golden | GG-08 | TBD-GEN-023a / TBD-IF-GEN-023 | RED（P4 pending） |
| 24 | REQ-GEN-024 | achievements 命令 | commands/achievements_test.go | TestGen_024 | integration+golden | GG-08 | TBD-GEN-024a / TBD-IF-GEN-024 | RED（P4 pending） |
| 25 | REQ-GEN-025 | search 命令（搜索数据 GeoJSON） | commands/search_test.go | TestGen_025 | integration+golden | GG-08 | TBD-GEN-025a / TBD-IF-GEN-025 | RED（P4 pending） |
| 26 | REQ-GEN-026 | data-subset 命令 | commands/data_subset_test.go | TestGen_026 | integration+golden | GG-08 | TBD-GEN-026a / TBD-IF-GEN-026 | RED（P4 pending） |
| 27 | REQ-GEN-027 | ets2-villages 命令 | commands/ets2_villages_test.go | TestGen_027 | integration+golden | GG-08 | TBD-GEN-027a / TBD-IF-GEN-027 | RED（P4 pending） |
| 28 | REQ-GEN-028 | prefab-curves 命令 | commands/prefab_curves_test.go | TestGen_028 | integration+golden | GG-08 | TBD-GEN-028a / TBD-IF-GEN-028 | RED（P4 pending） |
| 29 | REQ-GEN-029 | 输入与阶段总览 | graph_test.go | TestGen_029 | unit+golden | GG-01 | TBD-GEN-029a / TBD-IF-GEN-029 | RED（P4 pending） |
| 30 | REQ-GEN-030 | DLC 过滤与 prefab 定义过滤 | graph_test.go | TestGen_030 | unit+golden | GG-01 | TBD-GEN-030a / TBD-IF-GEN-030 | RED（P4 pending） |
| 31 | REQ-GEN-031 | 公司过滤与 companyDefs | graph_test.go | TestGen_031 | unit+golden | GG-01 | TBD-GEN-031a / TBD-IF-GEN-031 | RED（P4 pending） |
| 32 | REQ-GEN-032 | 空间辅助结构（roadQuadTree/nodesBySector） | graph_test.go | TestGen_032 | unit+golden | GG-01 | TBD-GEN-032a / TBD-IF-GEN-032 | RED（P4 pending） |
| 33 | REQ-GEN-033 | island prefab 检测与移除 | graph_test.go | TestGen_033 | unit+golden | GG-01 | TBD-GEN-033a / TBD-IF-GEN-033 | RED（P4 pending） |
| 34 | REQ-GEN-034 | 邻接计算公共逻辑（Neighbor 字段） | graph_test.go | TestGen_034 | unit+golden | GG-01 | TBD-GEN-034a / TBD-IF-GEN-034 | RED（P4 pending） |
| 35 | REQ-GEN-035 | 道路边（Road neighbors） | graph_test.go | TestGen_035 | unit+golden | GG-01 | TBD-GEN-035a / TBD-IF-GEN-035 | RED（P4 pending） |
| 36 | REQ-GEN-036 | prefab 边（Prefab neighbors） | graph_test.go | TestGen_036 | unit+golden | GG-01 | TBD-GEN-036a / TBD-IF-GEN-036 | RED（P4 pending） |
| 37 | REQ-GEN-037 | company item 边 | graph_test.go | TestGen_037 | unit+golden | GG-01 | TBD-GEN-037a / TBD-IF-GEN-037 | RED（P4 pending） |
| 38 | REQ-GEN-038 | hack：dead-end 双向补齐 | graph_test.go | TestGen_038 | unit+golden | GG-01 | TBD-GEN-038a / TBD-IF-GEN-038 | RED（P4 pending） |
| 39 | REQ-GEN-039 | hack：island company 连最近节点 | graph_test.go | TestGen_039 | unit+golden | GG-01 | TBD-GEN-039a / TBD-IF-GEN-039 | RED（P4 pending） |
| 40 | REQ-GEN-040 | hack：Lamar, CO 出口边 | graph_test.go | TestGen_040 | unit+golden | GG-01 | TBD-GEN-040a / TBD-IF-GEN-040 | RED（P4 pending） |
| 41 | REQ-GEN-041 | ferry 图边（USA） | graph_test.go | TestGen_041 | unit+golden | GG-01 | TBD-GEN-041a / TBD-IF-GEN-041 | RED（P4 pending） |
| 42 | REQ-GEN-042 | ferry 图边（ETS2 与 fallback） | graph_test.go | TestGen_042 | unit+golden | GG-01 | TBD-GEN-042a / TBD-IF-GEN-042 | RED（P4 pending） |
| 43 | REQ-GEN-043 | inconsistentRoadLinks 计数与 graphWarnings | graph_test.go | TestGen_043 | unit+golden | GG-01 | TBD-GEN-043a / TBD-IF-GEN-043 | RED（P4 pending） |
| 44 | REQ-GEN-044 | serviceAreas：connected facility prefabs | graph_test.go | TestGen_044 | unit+golden | GG-01 | TBD-GEN-044a / TBD-IF-GEN-044 | RED（P4 pending） |
| 45 | REQ-GEN-045 | island facility 归属 containing prefab | graph_test.go | TestGen_045 | unit+golden | GG-01 | TBD-GEN-045a / TBD-IF-GEN-045 | RED（P4 pending） |
| 46 | REQ-GEN-046 | island facility 归属 map area | graph_test.go | TestGen_046 | unit+golden | GG-01 | TBD-GEN-046a / TBD-IF-GEN-046 | RED（P4 pending） |
| 47 | REQ-GEN-047 | 停车 POI 关联（hud_parking / mapArea / uncontained） | graph_test.go | TestGen_047 | unit+golden | GG-01 | TBD-GEN-047a / TBD-IF-GEN-047 | RED（P4 pending） |
| 48 | REQ-GEN-048 | 图检查与 unreachable facility debug | graph_test.go | TestGen_048 | unit+golden | GG-01 | TBD-GEN-048a / TBD-IF-GEN-048 | RED（P4 pending） |
| 49 | REQ-GEN-049 | graphDebug schema | graph_test.go | TestGen_049 | unit+golden | GG-01 | TBD-GEN-049a / TBD-IF-GEN-049 | RED（P4 pending） |
| 50 | REQ-GEN-050 | graph 输出不变量 | graph_test.go | TestGen_050 | unit+golden | GG-01 | TBD-GEN-050a / TBD-IF-GEN-050 | RED（P4 pending） |
| 51 | REQ-GEN-051 | check-graph（--check）行为 | graph_test.go | TestGen_051 | unit+golden | GG-01 | TBD-GEN-051a / TBD-IF-GEN-051 | RED（P4 pending） |
| 52 | REQ-GEN-052 | demo graph 输出（--demo） | graph_test.go | TestGen_052 | unit+golden | GG-01 | TBD-GEN-052a / TBD-IF-GEN-052 | RED（P4 pending） |
| 53 | REQ-GEN-053 | 输入 key、DLC 索引与总体装配顺序 | geojson_map_test.go | TestGen_053 | unit+golden | GG-02 | TBD-GEN-053a / TBD-IF-GEN-053 | RED（P4 pending） |
| 54 | REQ-GEN-054 | DLC guard 赋值（withDlcGuard） | geojson_map_test.go | TestGen_054 | unit+golden | GG-02 | TBD-GEN-054a / TBD-IF-GEN-054 | RED（P4 pending） |
| 55 | REQ-GEN-055 | mapArea feature | geojson_map_test.go | TestGen_055 | unit+golden | GG-02 | TBD-GEN-055a / TBD-IF-GEN-055 | RED（P4 pending） |
| 56 | REQ-GEN-056 | 道路 feature（单车道）与属性 | geojson_map_test.go | TestGen_056 | unit+golden | GG-02 | TBD-GEN-056a / TBD-IF-GEN-056 | RED（P4 pending） |
| 57 | REQ-GEN-057 | 双车道拆分（offset 公式） | geojson_map_test.go | TestGen_057 | unit+golden | GG-02 | TBD-GEN-057a / TBD-IF-GEN-057 | RED（P4 pending） |
| 58 | REQ-GEN-058 | road coalescing（道路合并） | geojson_map_test.go | TestGen_058 | unit+golden | GG-02 | TBD-GEN-058a / TBD-IF-GEN-058 | RED（P4 pending） |
| 59 | REQ-GEN-059 | arePropsConnectable 真值表 | geojson_map_test.go | TestGen_059 | unit+golden | GG-02 | TBD-GEN-059a / TBD-IF-GEN-059 | RED（P4 pending） |
| 60 | REQ-GEN-060 | 道路类型 getRoadType | geojson_map_test.go | TestGen_060 | unit+golden | GG-02 | TBD-GEN-060a / TBD-IF-GEN-060 | RED（P4 pending） |
| 61 | REQ-GEN-061 | prefab polygon feature | geojson_map_test.go | TestGen_061 | unit+golden | GG-02 | TBD-GEN-061a / TBD-IF-GEN-061 | RED（P4 pending） |
| 62 | REQ-GEN-062 | prefab road strings 与道路类型推断/refine | geojson_map_test.go | TestGen_062 | unit+golden | GG-02 | TBD-GEN-062a / TBD-IF-GEN-062 | RED（P4 pending） |
| 63 | REQ-GEN-063 | prefab 道路偏移上下文增强（augmentWithRoadContext） | geojson_map_test.go | TestGen_063 | unit+golden | GG-02 | TBD-GEN-063a / TBD-IF-GEN-063 | RED（P4 pending） |
| 64 | REQ-GEN-064 | v-junction 熔接 | geojson_map_test.go | TestGen_064 | unit+golden | GG-02 | TBD-GEN-064a / TBD-IF-GEN-064 | RED（P4 pending） |
| 65 | REQ-GEN-065 | 城市排名与 feature（USA） | geojson_map_test.go | TestGen_065 | unit+golden | GG-02 | TBD-GEN-065a / TBD-IF-GEN-065 | RED（P4 pending） |
| 66 | REQ-GEN-066 | 城市排名与 feature（ETS2） | geojson_map_test.go | TestGen_066 | unit+golden | GG-02 | TBD-GEN-066a / TBD-IF-GEN-066 | RED（P4 pending） |
| 67 | REQ-GEN-067 | city/country feature | geojson_map_test.go | TestGen_067 | unit+golden | GG-02 | TBD-GEN-067a / TBD-IF-GEN-067 | RED（P4 pending） |
| 68 | REQ-GEN-068 | ferry feature：配对去重与 DLC guard | geojson_map_test.go | TestGen_068 | unit+golden | GG-02 | TBD-GEN-068a / TBD-IF-GEN-068 | RED（P4 pending） |
| 69 | REQ-GEN-069 | ferry feature：名称、国家与几何 | geojson_map_test.go | TestGen_069 | unit+golden | GG-02 | TBD-GEN-069a / TBD-IF-GEN-069 | RED（P4 pending） |
| 70 | REQ-GEN-070 | POI feature | geojson_map_test.go | TestGen_070 | unit+golden | GG-02 | TBD-GEN-070a / TBD-IF-GEN-070 | RED（P4 pending） |
| 71 | REQ-GEN-071 | traffic feature（道路施工/铁路道口） | geojson_map_test.go | TestGen_071 | unit+golden | GG-02 | TBD-GEN-071a / TBD-IF-GEN-071 | RED（P4 pending） |
| 72 | REQ-GEN-072 | exit feature（出口牌启发式，仅 USA） | geojson_map_test.go | TestGen_072 | unit+golden | GG-02 | TBD-GEN-072a / TBD-IF-GEN-072 | RED（P4 pending） |
| 73 | REQ-GEN-073 | divider 处理（当前不输出） | geojson_map_test.go | TestGen_073 | unit+golden | GG-02 | TBD-GEN-073a / TBD-IF-GEN-073 | RED（P4 pending） |
| 74 | REQ-GEN-074 | debug features | geojson_map_test.go | TestGen_074 | unit+golden | GG-02 | TBD-GEN-074a / TBD-IF-GEN-074 | RED（P4 pending） |
| 75 | REQ-GEN-075 | achievements：通用转换与 visitCityData | geojson_achievements_test.go | TestGen_075 | unit+golden | GG-09 | TBD-GEN-075a / TBD-IF-GEN-075 | RED（P4 pending） |
| 76 | REQ-GEN-076 | achievements：delivery（company/city/specialTransport）与 routesToP… | geojson_achievements_test.go | TestGen_076 | unit+golden | GG-09 | TBD-GEN-076a / TBD-IF-GEN-076 | RED（P4 pending） |
| 77 | REQ-GEN-077 | achievements：companies/trigger/deliveryLog | geojson_achievements_test.go | TestGen_077 | unit+golden | GG-09 | TBD-GEN-077a / TBD-IF-GEN-077 | RED（P4 pending） |
| 78 | REQ-GEN-078 | achievements：ferryData 与 limitData | geojson_achievements_test.go | TestGen_078 | unit+golden | GG-09 | TBD-GEN-078a / TBD-IF-GEN-078 | RED（P4 pending） |
| 79 | REQ-GEN-079 | achievements：eachDeliveryPoint（guard 计算） | geojson_achievements_test.go | TestGen_079 | unit+golden | GG-09 | TBD-GEN-079a / TBD-IF-GEN-079 | RED（P4 pending） |
| 80 | REQ-GEN-080 | populated-places 与 DLC guard 空间索引 | populated_places_test.go | TestGen_080 | unit+golden | GG-09 | TBD-GEN-080a / TBD-IF-GEN-080 | RED（P4 pending） |
| 81 | REQ-GEN-081 | extra-labels：标签分析（国家/城市/文本/排除/access） | extra_labels_test.go | TestGen_081 | unit+golden | GG-09 | TBD-GEN-081a / TBD-IF-GEN-081 | RED（P4 pending） |
| 82 | REQ-GEN-082 | extra-labels：metadata 匹配、provider API 与输出排序 | extra_labels_test.go | TestGen_082 | unit+golden | GG-09 | TBD-GEN-082a / TBD-IF-GEN-082 | RED（P4 pending） |
| 83 | REQ-GEN-083 | search：POI 映射与 feature schema | search_test.go | TestGen_083 | unit+golden | GG-09 | TBD-GEN-083a / TBD-IF-GEN-083 | RED（P4 pending） |
| 84 | REQ-GEN-084 | search：空间索引、scenery、公司去重 | search_test.go | TestGen_084 | unit+golden | GG-09 | TBD-GEN-084a / TBD-IF-GEN-084 | RED（P4 pending） |
| 85 | REQ-GEN-085 | contours feature（等高线）+ 已知边界 | contours_test.go | TestGen_085 | unit+golden | GG-09 | TBD-GEN-085a / TBD-IF-GEN-085 | RED（P4 pending） |
| 86 | REQ-GEN-086 | prefab-curves feature | prefab_curves_test.go | TestGen_086 | unit+golden | GG-09 | TBD-GEN-086a / TBD-IF-GEN-086 | RED（P4 pending） |
| 87 | REQ-GEN-087 | footprints feature | footprints_test.go | TestGen_087 | unit+golden | GG-09 | TBD-GEN-087a / TBD-IF-GEN-087 | RED（P4 pending） |
| 88 | REQ-GEN-088 | 评分函数（scoring） | roundabouts_test.go | TestGen_088 | unit+golden | GG-04 | TBD-GEN-088a / TBD-IF-GEN-088 | RED（P4 pending） |
| 89 | REQ-GEN-089 | 简单环查找（cycles，Johnson 算法） | roundabouts_test.go | TestGen_089 | unit+golden | GG-04 | TBD-GEN-089a / TBD-IF-GEN-089 | RED（P4 pending） |
| 90 | REQ-GEN-090 | 图工具（roundabouts/graph） | roundabouts_test.go | TestGen_090 | unit+golden | GG-04 | TBD-GEN-090a / TBD-IF-GEN-090 | RED（P4 pending） |
| 91 | REQ-GEN-091 | lane-info：环岛出入口与路径描述 | roundabouts_test.go | TestGen_091 | unit+golden | GG-04 | TBD-GEN-091a / TBD-IF-GEN-091 | RED（P4 pending） |
| 92 | REQ-GEN-092 | prefab 环岛检测（prefab-roundabouts） | roundabouts_test.go | TestGen_092 | unit+golden | GG-04 | TBD-GEN-092a / TBD-IF-GEN-092 | RED（P4 pending） |
| 93 | REQ-GEN-093 | composite 环岛检测：预处理与聚类 | roundabouts_test.go | TestGen_093 | unit+golden | GG-04 | TBD-GEN-093a / TBD-IF-GEN-093 | RED（P4 pending） |
| 94 | REQ-GEN-094 | composite：簇内环检测与 lane-info 生成 | roundabouts_test.go | TestGen_094 | unit+golden | GG-04 | TBD-GEN-094a / TBD-IF-GEN-094 | RED（P4 pending） |
| 95 | REQ-GEN-095 | filterCycles、compositeScore 与调试输出 | roundabouts_test.go | TestGen_095 | unit+golden | GG-04 | TBD-GEN-095a / TBD-IF-GEN-095 | RED（P4 pending） |
| 96 | REQ-GEN-096 | roundabouts 输出不变量 | roundabouts_test.go | TestGen_096 | unit+golden | GG-04 | TBD-GEN-096a / TBD-IF-GEN-096 | RED（P4 pending） |
| 97 | REQ-GEN-097 | 图标预处理（缩小/白底描边/自动裁剪） | spritesheet_test.go | TestGen_097 | unit+golden | GG-03 | TBD-GEN-097a / TBD-IF-GEN-097 | RED（P4 pending） |
| 98 | REQ-GEN-098 | 打包、坐标表与输出 | spritesheet_test.go | TestGen_098 | unit+golden | GG-03 | TBD-GEN-098a / TBD-IF-GEN-098 | RED（P4 pending） |
| 99 | REQ-GEN-099 | toMapPosition（prefab 局部坐标 → 游戏坐标） | shared_math_test.go | TestGen_099 | unit+golden | G-01/G-02/G-09 | TBD-GEN-099a / TBD-IF-GEN-099 | RED（P4 pending） |
| 100 | REQ-GEN-100 | calculateLaneInfo / calculateNodeConnections | shared_math_test.go | TestGen_100 | unit+golden | G-01/G-02/G-09 | TBD-GEN-100a / TBD-IF-GEN-100 | RED（P4 pending） |
| 101 | REQ-GEN-101 | toRoadStringsAndPolygons（prefab → 道路串/多边形） | shared_math_test.go | TestGen_101 | unit+golden | G-01/G-02/G-09 | TBD-GEN-101a / TBD-IF-GEN-101 | RED（P4 pending） |
| 102 | REQ-GEN-102 | graph/roundabouts 输入读取契约 | shared_math_test.go | TestGen_102 | unit+golden | G-01/G-02/G-09 | TBD-GEN-102a / TBD-IF-GEN-102 | RED（P4 pending） |
| 103 | REQ-GEN-103 | 确定性与幂等性 | determinism_test.go | TestGen_103 | property/determinism | GG-10 | TBD-GEN-103a / TBD-IF-GEN-103 | RED（P4 pending） |
| 104 | REQ-GEN-104 | 性能、内存与平台 | performance_test.go | TestGen_104 | bench | GG-10 | TBD-GEN-104a / TBD-IF-GEN-104 | RED（P4 pending） |
| 105 | REQ-GEN-105 | 容错与降级（真实安装数据不一致） | determinism_test.go | TestGen_105 | property/determinism | GG-10 | TBD-GEN-105a / TBD-IF-GEN-105 | RED（P4 pending） |

## 域分布

| 域 | REQ 数 | 范围 |
|---|---|---|
| CLI 全局契约 | 7 | REQ-GEN-001..007 |
| 输入数据契约 | 6 | REQ-GEN-008..013 |
| 输出序列化 | 3 | REQ-GEN-014..016 |
| 12 子命令行为 | 12 | REQ-GEN-017..028 |
| graph 构建 | 24 | REQ-GEN-029..052 |
| map GeoJSON | 22 | REQ-GEN-053..074 |
| 其他转换 | 13 | REQ-GEN-075..087 |
| roundabouts | 9 | REQ-GEN-088..096 |
| spritesheet | 2 | REQ-GEN-097..098 |
| 共享数学 | 4 | REQ-GEN-099..102 |
| 非功能 | 3 | REQ-GEN-103..105 |

## 交叉核对

- 函数名：`grep -c '^func TestGen'` = 106（105 REQ + 1 auxiliary）
- 唯一映射 REQ：`grep -o 'testutil.RunGenSkeleton(t, "REQ-GEN-[0-9]*"'` = 105
- 子用例：`grep -c '^\t\t"'` = 521
- 所有测试失败标记均含 `P3-RED-UNIMPLEMENTED`；`P3-RED-GOLDEN-UNDECLARED`=0、`P3-RED-GOLDEN-REUSE-MISSING`=0（red-run-generator.json 可复核）

## P4 转绿方式

1. 在 `go/internal/generator/...` 实现对应包（包结构见 06-go-design/parser-generator.md §2）。
2. 将每个 `RunGenSkeleton` 调用替换为真实断言（保留 `TestGen_NNN` 名称与 case 名）；删除 `RequireGenImpl`。
3. golden 落地后把 `pending-golden` 改为 `sealed`，并在测试中通过 `LoadGenFixture`/`CompareGenJSON` 消费（不要手改 golden 值）。
4. `go test ./tests/go/generator/...` 全绿 + `go test -bench` 记录基线，提交 P4 门禁报告。
