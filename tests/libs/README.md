# P3-WP2 — libs/base + io + map Go 测试骨架（clean-room，rebuilt）

| 项目 | 值 |
|---|---|
| 状态 | **P3-WP2 骨架（红基线）**，在 clean-room refresh 事故后按主仓库 `p3-wp2-libs.md` 重建（task-111） |
| 依据 | clean-room `docs/04-requirements/REQ-LIB.md`（79 条）、`REQ-MAP.md`（libs 相关）、`REQ-GEN.md`（JSON 序列化契约）、`docs/05-interfaces/{libs,navigation,map,map-data}.ts`、`docs/refactor/phase-3-plan.md` WP1/WP2、主仓库 `p3-wp2-libs.md` |
| Golden | **已 seal 的 golden v1（task-97）**：`assets/golden/` + `MANIFEST.json`（G-01..G-09 + fixtures/mini-map）；本目录只引用，不内置期望值 |
| 范围 | 表驱动 skeleton：每个测试登记 REQ/IFACE/TBD 注解、边界用例名、sealed golden 引用；实现调用点由 `testutil.RequireFunc` 占位 |
| 非范围 | 期望值填充（golden 已可用，填充属后续 P3 波次/P4）、实现代码（P4）、真实地图数据（P5 大数据集） |

## 1. 目录与文件

    tests/libs/
      README.md                     # 本文件
      run-red-baseline.sh           # 生成 tests/reports/red-baseline-libs.{txt,json,log,run.json}
      base/                         # package base（REQ-LIB-001..035, 075..078）
        types_units_test.go          # 001/002/005/075/076/077
        geom_transform_test.go       # 009..012
        geom_distance_test.go        # 013..015
        geom_angle_test.go           # 016/017/021/022
        geom_spline_extent_test.go   # 018..020
        array_map_test.go            # 023..028
        assert_precon_test.go        # 029..035/078
        golden_status_test.go        # sealed golden v1 完整性 + 红标记
      io/                           # package io（REQ-LIB-003..008, 036..074, 079）
        uid_codec_test.go            # 003/004/055/070
        numeric_format_test.go       # 007/008/071
        file_source_test.go          # 041..045
        graph_data_test.go           # 046..048
        roundabouts_data_test.go     # 049..051
        mapped_data_test.go          # 052..054/062..065
        focus_overrides_test.go      # 056..059
        trimming_consistency_test.go # 060/061
        write_test.go                # 066..069/072/073
        logger_test.go               # 036..040
        index_contract_test.go       # 074/079
        golden_status_test.go
      map/                          # package maplibs（REQ-MAP libs 子集 + GEN JSON 契约）
        constants_test.go            # MAP-015/018/047/050
        projections_test.go          # MAP-046/050（ADR-017 单位链）
        roads_test.go                # MAP-006/017/047
        labels_test.go               # MAP-010/018
        prefabs_test.go              # MAP-005/006
        linestring_test.go           # MAP-006 + NAV-011 交叉
        routing_test.go              # MAP-016/017/026
        point_rbush_test.go          # MAP-015/026
        get_common_item_test.go      # MAP-006 + NAV-011 交叉
        serialization_contract_test.go # MAP-003/016 + GEN-009/013/014/015
        golden_status_test.go

共 **31 个文件 / 113 个 Test 函数**（`grep -c '^func TestGoTestLibs'`）。命名遵循
`TestGoTestLibs_<Domain>_<Subject>_<Behavior>`（phase-3-plan `4.1）。

## 2. 注解规范（phase-3-plan `4.1）

    // REQ: REQ-LIB-009, REQ-LIB-010        ← 需求 ID（全部存在于 clean-room REQ 文档）
    // IFACE: docs/05-interfaces/libs.ts#translate
    // TBD: TBD-LIB-007                     ← 追踪表 TBD 分类（owner/phase 在 trace 登记）

覆盖：**REQ-LIB 79/79**；REQ-MAP libs 子集 12 条（003/005/006/010/015/016/017/018/026/046/047/050）；
REQ-GEN 序列化 4 条（009/013/014/015）；REQ-NAV-011 交叉。共 96 个唯一 REQ 注解。
与其它 WP 共享 `tests/testutil/`：本 WP **只新增 `libs.go`**，未修改 `generator.go` 或其它文件。

## 3. Sealed golden v1 映射（task-97，已 seal）

根：`assets/golden/`（`MANIFEST.json`：schema `cleanroom-goldens/v1`、sourceHead b95d449…）。
各域 `golden_status_test.go` 先校验 sealed 文件存在/非空/JSON 可解析，然后保持 P3 红标记
（113/113 红基线统一，P4 实现后同一个测试改为 golden 断言或保留完整性检查）。

| 域 | 引用（assets/golden/…） | 用途 |
|---|---|---|
| base | `G-01/jsnum-vectors.json` | toFixed/数字格式（Q-LIBS-08） |
| base | `G-02/projection-vectors.json` | ADR-017 单位链（game unit→map metre 每轴；LCC 常量） |
| base | `G-04/prefab-transforms.json` | 几何变换向量（rotate/translate 等） |
| io | `G-01/uid-vectors.json` | uid hex 编解码/非法值 |
| io | `G-05/graph-small.json` | graph/roundabouts JSON 字节与 reviver |
| io | `G-05/geojson-small.geojson` | 写文件字节/GeoJSON 行格式 |
| io | `fixtures/mini-map/parser/*.json` | 25-key MappedData 合成输入（focus/overrides/裁剪） |
| io | `fixtures/mini-map/gen/usa-graph.json` | graph 读取/服务区 |
| io | `G-09/plugin/plugin-log-samples.txt` | logger 行格式参考（非规范性） |
| map | `G-02/projection-vectors.json` | ATS/ETS2/UK 正逆变换 |
| map | `G-03/routing-vectors.json` | A*/RouteKey/三 mode/DLC 过滤 |
| map | `G-04/prefab-transforms.json` + `G-04/prefabs/*.desc.json` | prefab 变换 + 4 个真实 prefab 描述样本 |
| map | `G-04/linestring-cases.json` | road/prefab/ferry/company 点列 |
| map | `G-05/graph-small.json` | graph/GeoJSON 序列化契约 |
| map | `fixtures/mini-map/parser/{usa-nodes,usa-roads,usa-companies}.json` | point-rbush/labels/roads/get-common-item 输入 |

> 注：sealed golden 只含小型派生样本（ADR-020 D2）；真实 1,391 prefab/真实 ATS 图全量对照仍属 P5。

## 4. 红基线（P3-G5）

    cd ~/Workspace/ats-co-driver-golang
    bash tests/libs/run-red-baseline.sh
    # → tests/reports/red-baseline-libs.{txt,json,log,run.json}
    # 期望：go build/vet/gofmt PASS；golden v1 sealed PASS；113/113 tests FAIL（0 PASS / 0 SKIP）

当前结果（重建后，2026-12-03）：`ran=113, fail=113, pass=0, skip=0, red_ok=true`；
失败类别均为 `P3-RED-UNIMPLEMENTED`（golden 完整性已在每个 `golden_status_test` 前置校验通过）。

## 5. 转绿路径（P4 交接）

1. P4 在 `go/internal/{base,io,mapdata,map}` 落地实现（接口/REQ 权威见 clean-room docs）。
2. 每个测试：删除 `testutil.RequireLibsImpl`，用 `testutil.LoadGolden` + 断言替换
   `testutil.RequireFunc`；保持用例名/REQ 注解不变。
3. 浮点对照 `testutil.RequireFloat`：map metre/game unit `1e-9`，度 `1e-12`
   （G-02 tolerance；ADR-017）。
4. 更新 `tests/trace` 矩阵与 `tbd-registry`：TBD-LIB-001..026 → resolved/P5 分类。

## 6. 偏差与已知限制

1. **骨架深度**：表驱动用例目前主要登记边界场景名与 REQ/IFACE/TBD/golden 引用；具体期望值
   留给后续 P3 填充（golden 已 sealed，可直接接线）。map 域 35 个测试 < phase-3-plan 90–130，
   差额为 routing 合成图构造器 / prefabs 最小构造器 / linestring 合成链（后续 P3 波次）。
2. **map 测试包名** `maplibs`（`map` 是 Go 关键字），目录保持 `tests/libs/map/`。
3. **REQ-MAP 全 52 条不属本 WP**：仅 libs 子集；其余由 WP3/WP6/WP9 覆盖。
4. **logger golden**：sealed golden 无 libs logger 行级黄金，暂引用 G-09 日志样本作格式参考，
   精确格式以 REQ-LIB-038 + P4/P5 为准。
5. **不读原 TS 源码**：注解/用例命名来自 clean-room docs；无原源码路径/行号。
