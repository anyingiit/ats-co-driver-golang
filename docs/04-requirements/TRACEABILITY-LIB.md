# TRACEABILITY-LIB — REQ-LIB ↔ P1 测试 ↔ 接口 ↔ P3 映射

| 项目 | 值 |
|---|---|
| 状态 | P2 修订（2026-12-03；原 P2 草案由 libs-base-io agent 于 task-34 产出；**task-89：REQ-LIB-002 按 ADR-017 同步单位链**） |
| 单位链 | **权威 = ADR-017 + GLOSSARY §2.3**：game unit → map metre（每轴 metres = units × mapFactor × lengthOfDegree；ATS 东/北 ≈19.6470/19.6884 m/unit）→ physical metre（=map metre）；MAP_SCALE=20 仅标称显示（game mile/game minute），不作几何换算。REQ-LIB-002 只声明类型/禁止混用，引用不重定义。 |
| 对应需求 | docs/refactor/04-requirements/REQ-LIB.md（79 条：REQ-LIB-001..079） |
| 接口锚点 | docs/refactor/05-interfaces/libs.ts（112 个导出声明；IF 缩写）；INTERFACE-MAP-LIBS.md（§4 Go 翻译、§5 错误黄金表、§6 序列化黄金样例） |
| P1 证据（WP1） | src/packages/libs/{base,io}/tests/：13 个测试文件 / 163 新用例；另既有 src/packages/libs/base/tests/delay.test.ts（4 用例）→ 合计 14 文件 / 167 用例全绿 |
| 间接证据 | WP2T/projections（geom 消费）、WP3T/wp3-graph-and-map（readers 消费）、WP5T/commands-map-graph+graph-real+geo-json-*（writers/reader 往返）、WP7T/server bootstrap+routing（readMapData/readGraphData 消费） |
| 覆盖校验 | 79/79 REQ 有条目；70 条有 WP1 直接证据、3 条部分间接（007/045/077）、6 条无直接测试（001/002/005 类型层、071 部分、076 throttle/text、079 追踪不变量）→ §4 给 TBD 计划；WP1 163/163 用例均已映射（无悬空） |
| 规则 | 每条 REQ ≥1 条测试（无测试者 §4 登记并注明负责方）；P3 Go 测试 ID = TBD-LIB-###x，P3 固化 |
| 修订记录 | 2026-12-03 task-89：按 ADR-017 同步 REQ-LIB-002（单位链/禁止表述/黄金样例）与 REQ-LIB-001 的 game unit 表述；Q-GLOSS-01 已关闭（GLOSSARY §14）。REQ-LIB-003..079 无单位链改动 |

## 1. P1-WP1 测试清单 → REQ 覆盖

| # | 文件 | 用例数 | 覆盖 REQ-LIB |
|---|---|---|---|
| 1 | base/tests/geom.test.ts | 59 | 009..022（全部几何函数） |
| 2 | base/tests/array.test.ts | 17 | 023/024/028 |
| 3 | base/tests/map.test.ts | 8 | 025/026/028 |
| 4 | base/tests/assert.test.ts | 8 | 029/030/034 |
| 5 | base/tests/precon.test.ts | 8 | 031/032/033/034 |
| 6 | base/tests/equals.test.ts | 5 | 027 |
| 7 | base/tests/delay.test.ts（既有，非 WP1 新增） | 4 | 076（delay 部分） |
| 8 | io/tests/file-source.test.ts | 6 | 041..045 |
| 9 | io/tests/graph-data.test.ts | 6 | 046/047/048/051 |
| 10 | io/tests/roundabouts-data.test.ts | 6 | 049/050/051 |
| 11 | io/tests/mapped-data.test.ts | 25 | 004/033/035/052..065（+007/034） |
| 12 | io/tests/logger.test.ts | 3 | 036/037/038/040 |
| 13 | io/tests/index.test.ts | 2 | 074 |
| 14 | io/tests/write.test.ts | 10 | 003/006/066..073 |
| **合计** | **14 文件** | **167**（WP1 新增 163） | 79 条 REQ 中 70 条直接命中 |

## 2. REQ → P1 测试 → 接口 → P3 矩阵

| REQ | P1 证据（WP1） | 接口锚点 | P3 计划 |
|---|---|---|---|
| REQ-LIB-001 | 无 WP1 直接用例（类型层）；IF §0.1/§0.2 | IF §0 | TBD-LIB-001 |
| REQ-LIB-002 | 无 WP1 直接用例（类型层）；IF §0.1/§0.2；**ADR-017 单位链（2026-12-03 修订）** | IF §0（标识符拼写待 P2-REQ-022）；GLOSSARY §2.3（引用） | TBD-LIB-001（增加 ADR-017 黄金样例：每轴 19.6470/19.6884 m/unit、1000 game unit 样例、禁止表述扫描） |
| REQ-LIB-003 | write.test.ts "serializes bigints as hex strings"/"serializes bigint entries as hex strings" | IF §0 | TBD-LIB-002 |
| REQ-LIB-006 | write.test.ts "serializes bigints as hex strings"/"serializes bigint entries as hex strings" | IF §0 | TBD-LIB-002 |
| REQ-LIB-004 | graph-data.test.ts 2 用例；mapped-data.test.ts 3 用例；roundabouts-data.test.ts 1 用例 | IF §0 | TBD-LIB-003 |
| REQ-LIB-005 | 无 WP1 直接用例（JSON 容器类型层） | IF §0 | TBD-LIB-004 |
| REQ-LIB-007 | mapped-data.test.ts "reads europe map data (ets2 projection branch)"（部分） | IF §0 | TBD-LIB-005 |
| REQ-LIB-008 | write.test.ts "preserves distances that already have two decimals"（部分） | IF §0 | TBD-LIB-006 |
| REQ-LIB-009 | geom.test.ts translate/add 3、subtract 4、scale 4、rotate 3 | IF §3 | TBD-LIB-007 |
| REQ-LIB-010 | geom.test.ts translate/add 3、subtract 4、scale 4、rotate 3 | IF §3 | TBD-LIB-007 |
| REQ-LIB-011 | geom.test.ts translate/add 3、subtract 4、scale 4、rotate 3 | IF §3 | TBD-LIB-007 |
| REQ-LIB-012 | geom.test.ts translate/add 3、subtract 4、scale 4、rotate 3 | IF §3 | TBD-LIB-007 |
| REQ-LIB-013 | geom.test.ts distance/magnitude 3、midPoint/center/dot 4、centroid 4 | IF §3 | TBD-LIB-008 |
| REQ-LIB-014 | geom.test.ts distance/magnitude 3、midPoint/center/dot 4、centroid 4 | IF §3 | TBD-LIB-008 |
| REQ-LIB-015 | geom.test.ts distance/magnitude 3、midPoint/center/dot 4、centroid 4 | IF §3 | TBD-LIB-008 |
| REQ-LIB-016 | geom.test.ts angleBetweenPoints 3、angleBetweenVectors 4、normalizeRadians 9、toRadians/toDegrees 2 | IF §3 | TBD-LIB-009 |
| REQ-LIB-017 | geom.test.ts angleBetweenPoints 3、angleBetweenVectors 4、normalizeRadians 9、toRadians/toDegrees 2 | IF §3 | TBD-LIB-009 |
| REQ-LIB-021 | geom.test.ts angleBetweenPoints 3、angleBetweenVectors 4、normalizeRadians 9、toRadians/toDegrees 2 | IF §3 | TBD-LIB-009 |
| REQ-LIB-022 | geom.test.ts angleBetweenPoints 3、angleBetweenVectors 4、normalizeRadians 9、toRadians/toDegrees 2 | IF §3 | TBD-LIB-009 |
| REQ-LIB-018 | geom.test.ts toSplinePoints 6、getExtent 4、contains/grow 6 | IF §3 | TBD-LIB-010 |
| REQ-LIB-019 | geom.test.ts toSplinePoints 6、getExtent 4、contains/grow 6 | IF §3 | TBD-LIB-010 |
| REQ-LIB-020 | geom.test.ts toSplinePoints 6、getExtent 4、contains/grow 6 | IF §3 | TBD-LIB-010 |
| REQ-LIB-023 | array.test.ts rotateRight 8、rotateFromIndex 9 | IF §4 | TBD-LIB-011 |
| REQ-LIB-024 | array.test.ts rotateRight 8、rotateFromIndex 9 | IF §4 | TBD-LIB-011 |
| REQ-LIB-025 | map.test.ts 8、equals.test.ts 5、array.test.ts 引用语义 3 | IF §4/§5 | TBD-LIB-011 |
| REQ-LIB-026 | map.test.ts 8、equals.test.ts 5、array.test.ts 引用语义 3 | IF §4/§5 | TBD-LIB-011 |
| REQ-LIB-027 | map.test.ts 8、equals.test.ts 5、array.test.ts 引用语义 3 | IF §4/§5 | TBD-LIB-011 |
| REQ-LIB-028 | map.test.ts 8、equals.test.ts 5、array.test.ts 引用语义 3 | IF §4/§5 | TBD-LIB-011 |
| REQ-LIB-029 | assert.test.ts 8、precon.test.ts 8 | IF §2 | TBD-LIB-012 |
| REQ-LIB-030 | assert.test.ts 8、precon.test.ts 8 | IF §2 | TBD-LIB-012 |
| REQ-LIB-031 | assert.test.ts 8、precon.test.ts 8 | IF §2 | TBD-LIB-012 |
| REQ-LIB-032 | assert.test.ts 8、precon.test.ts 8 | IF §2 | TBD-LIB-012 |
| REQ-LIB-033 | assert.test.ts 8、precon.test.ts 8 | IF §2 | TBD-LIB-012 |
| REQ-LIB-034 | assert/precon 消息用例；readers 非法数据用例；IF §1 ERROR_MESSAGES | IF §1/§2 | TBD-LIB-012 |
| REQ-LIB-035 | mapped-data.test.ts "exits with code 1"/"exits with code 2" | IF §1/§2 | TBD-LIB-013 |
| REQ-LIB-036 | logger.test.ts 3 用例 | IF §7 | TBD-LIB-014 |
| REQ-LIB-037 | logger.test.ts 3 用例 | IF §7 | TBD-LIB-014 |
| REQ-LIB-038 | logger.test.ts 3 用例 | IF §7 | TBD-LIB-014 |
| REQ-LIB-039 | logger.test.ts 3 用例 | IF §7 | TBD-LIB-014 |
| REQ-LIB-040 | logger.test.ts 3 用例 | IF §7 | TBD-LIB-014 |
| REQ-LIB-041 | file-source.test.ts 6 用例 | IF §8 | TBD-LIB-015 |
| REQ-LIB-042 | file-source.test.ts 6 用例 | IF §8 | TBD-LIB-015 |
| REQ-LIB-043 | file-source.test.ts 6 用例 | IF §8 | TBD-LIB-015 |
| REQ-LIB-044 | file-source.test.ts 6 用例 | IF §8 | TBD-LIB-015 |
| REQ-LIB-045 | file-source.test.ts 6 用例 | IF §8 | TBD-LIB-015 |
| REQ-LIB-046 | graph-data.test.ts 6、roundabouts-data.test.ts 6 | IF §9 | TBD-LIB-016 |
| REQ-LIB-047 | graph-data.test.ts 6、roundabouts-data.test.ts 6 | IF §9 | TBD-LIB-016 |
| REQ-LIB-048 | graph-data.test.ts 6、roundabouts-data.test.ts 6 | IF §9 | TBD-LIB-016 |
| REQ-LIB-049 | graph-data.test.ts 6、roundabouts-data.test.ts 6 | IF §9 | TBD-LIB-016 |
| REQ-LIB-050 | graph-data.test.ts 6、roundabouts-data.test.ts 6 | IF §9 | TBD-LIB-016 |
| REQ-LIB-051 | graph-data.test.ts 6、roundabouts-data.test.ts 6 | IF §9 | TBD-LIB-016 |
| REQ-LIB-052 | mapped-data.test.ts 全 key/空 keys/缺文件 3 用例 | IF §10/§4.3 | TBD-LIB-017 |
| REQ-LIB-053 | mapped-data.test.ts 全 key/空 keys/缺文件 3 用例 | IF §10/§4.3 | TBD-LIB-017 |
| REQ-LIB-054 | mapped-data.test.ts 全 key/空 keys/缺文件 3 用例 | IF §10/§4.3 | TBD-LIB-017 |
| REQ-LIB-055 | mapped-data.test.ts 3 非法 uid 用例 + 非数组 JSON | IF §10/§4.3 | TBD-LIB-003 |
| REQ-LIB-056 | mapped-data.test.ts focus 4 用例 + exit 2 + unsupported focus type | IF §10/§4.3 | TBD-LIB-018 |
| REQ-LIB-057 | mapped-data.test.ts focus 4 用例 + exit 2 + unsupported focus type | IF §10/§4.3 | TBD-LIB-018 |
| REQ-LIB-058 | mapped-data.test.ts includeHidden 1、forceSecret 2 | IF §10/§4.3 | TBD-LIB-019 |
| REQ-LIB-059 | mapped-data.test.ts includeHidden 1、forceSecret 2 | IF §10/§4.3 | TBD-LIB-019 |
| REQ-LIB-060 | mapped-data.test.ts 裁剪/一致性 4 用例 | IF §10/§4.3 | TBD-LIB-020 |
| REQ-LIB-061 | mapped-data.test.ts 裁剪/一致性 4 用例 | IF §10/§4.3 | TBD-LIB-020 |
| REQ-LIB-062 | mapped-data.test.ts "reads every supported map data key"（形状/顺序）；日志执行路径 | IF §10/§4.3 | TBD-LIB-021 |
| REQ-LIB-063 | mapped-data.test.ts "reads every supported map data key"（形状/顺序）；日志执行路径 | IF §10/§4.3 | TBD-LIB-021 |
| REQ-LIB-065 | mapped-data.test.ts "reads every supported map data key"（形状/顺序）；日志执行路径 | IF §10/§4.3 | TBD-LIB-021 |
| REQ-LIB-064 | mapped-data.test.ts FileSource/zip/europe 用例 | IF §10/§4.3 | TBD-LIB-022 |
| REQ-LIB-066 | write.test.ts 10 用例（pretty/覆盖/Map-Set-distance/roundabouts/geojson） | IF §11 | TBD-LIB-023 |
| REQ-LIB-067 | write.test.ts 10 用例（pretty/覆盖/Map-Set-distance/roundabouts/geojson） | IF §11 | TBD-LIB-023 |
| REQ-LIB-068 | write.test.ts 10 用例（pretty/覆盖/Map-Set-distance/roundabouts/geojson） | IF §11 | TBD-LIB-023 |
| REQ-LIB-069 | write.test.ts 10 用例（pretty/覆盖/Map-Set-distance/roundabouts/geojson） | IF §11 | TBD-LIB-023 |
| REQ-LIB-073 | write.test.ts 10 用例（pretty/覆盖/Map-Set-distance/roundabouts/geojson） | IF §11 | TBD-LIB-023 |
| REQ-LIB-070 | write.test.ts bigint 用例 + graph/roundabouts 序列化 | IF §11 | TBD-LIB-002 |
| REQ-LIB-071 | write.test.ts distance 两用例（部分）；IF §11 TO_FIXED_2_GOLDEN | IF §11 | TBD-LIB-024 |
| REQ-LIB-072 | write.test.ts "overwrites an existing file"/"truncates an existing file" | IF §11 | TBD-LIB-025 |
| REQ-LIB-074 | index.test.ts 2 用例 | IF §12 | TBD-LIB-026 |
| REQ-LIB-075 | WP1 全部测试（macOS 无平台分支） | IF §13/§1 | TBD-LIB-026 |
| REQ-LIB-076 | 既有 delay.test.ts 4 用例；throttle 无 WP1 直接用例（WP3 间接） | IF §13/§1 | TBD-LIB-017 |
| REQ-LIB-077 | P1 报告基线（wp-1/wp-5）；非单测 | IF §13/§1 | TBD-LIB-026 |
| REQ-LIB-078 | mapped-data/precon/assert 错误用例（TS 侧）；ADR-008 | IF §13/§1 | TBD-LIB-013 |
| REQ-LIB-079 | 本文件校验（追踪不变量） | IF §13/§1 | TBD-LIB-026 |

## 3. 反向映射（测试文件/用例 → REQ）

| 测试文件 | 用例（分组） | REQ-LIB |
|---|---|---|
| geom.test.ts | translate/add 3 | 009 |
| geom.test.ts | subtract 4（含数组长度<2 抛错） | 010 |
| geom.test.ts | scale/nonUniformScale 4 | 011 |
| geom.test.ts | rotate 3 | 012 |
| geom.test.ts | distance/magnitude 3 | 013 |
| geom.test.ts | midPoint/center/dot 4 | 014 |
| geom.test.ts | centroid 4（含空输入 NaN） | 015 |
| geom.test.ts | angleBetweenPoints 3 | 016 |
| geom.test.ts | angleBetweenVectors 4 | 017 |
| geom.test.ts | toSplinePoints 6（默认/上限 8/显式/曲线/0 与负抛错） | 018 |
| geom.test.ts | getExtent 4（含空输入抛错） | 019 |
| geom.test.ts | contains 4 + grow 2 | 020 |
| geom.test.ts | normalizeRadians 9 个 it.each | 021 |
| geom.test.ts | toRadians/toDegrees 2 | 022 |
| array.test.ts | rotateRight 8（拷贝/旋转/负/等于长度/空/超长） | 023/028 |
| array.test.ts | rotateFromIndex 9（同引用/新数组/负/越界） | 024/028 |
| map.test.ts | putIfAbsent 5 | 025 |
| map.test.ts | mapValues 3（空/顺序/bigint） | 026/028 |
| equals.test.ts | areSetsEqual 5 | 027 |
| assert.test.ts | assertExists 4 | 029 |
| assert.test.ts | assert 4（含 undefined 消息/类型收窄） | 030/034 |
| precon.test.ts | UnreachableError 2 | 033 |
| precon.test.ts | checkArgument/checkState 4 | 031 |
| precon.test.ts | checkExists 2 | 032 |
| delay.test.ts | delay 4（it.each 0/1/100/5000ms） | 076 |
| file-source.test.ts | fromDir 3（存在/UTF-8/ENOENT） | 042 |
| file-source.test.ts | fromZip 3（basename/目录项/缺失消息） | 043/044/045 |
| graph-data.test.ts | read 2（目录/FileSource） | 046/047 |
| graph-data.test.ts | 非数组集合形状 1 | 047 |
| graph-data.test.ts | 非法 uid 2 | 048/034 |
| graph-data.test.ts | zip 1 | 051 |
| roundabouts-data.test.ts | read 2（目录/FileSource） | 049 |
| roundabouts-data.test.ts | 非数组形状 1 | 050 |
| roundabouts-data.test.ts | 非法 cycleNodeUids 2 | 050/034 |
| roundabouts-data.test.ts | zip 1 | 051 |
| mapped-data.test.ts | 全 key 读取 1 | 052/053/055/062/063/065 |
| mapped-data.test.ts | includeHidden 1 | 058 |
| mapped-data.test.ts | focus name/token/coords 3 | 056/057 |
| mapped-data.test.ts | exit 2 + unsupported focus type 2 | 035/056 |
| mapped-data.test.ts | forceSecret 1 + unsupported override 1 | 059/033 |
| mapped-data.test.ts | exit 1 + 空 keys 2 | 035/053/054 |
| mapped-data.test.ts | unsupported key 1 | 033/052 |
| mapped-data.test.ts | 公司一致性 3 | 061 |
| mapped-data.test.ts | 节点裁剪跳过 1 | 060 |
| mapped-data.test.ts | FileSource 1 | 064 |
| mapped-data.test.ts | 非数组 JSON 1 | 055 |
| mapped-data.test.ts | europe 1 | 007/064 |
| mapped-data.test.ts | 非法 poi type/icon 2 | 033 |
| mapped-data.test.ts | 非法 uid 3（非 string/非 hex/非数组 *Uids） | 004/055 |
| mapped-data.test.ts | zip 1 | 064 |
| logger.test.ts | bigint 警告/错误紧凑/log-info 级别 3 | 038/037/040 |
| index.test.ts | re-export 2 | 074 |
| write.test.ts | bigint 2 | 003/006/070 |
| write.test.ts | writeArrayFile 2（pretty/覆盖） | 066/072 |
| write.test.ts | writeGraphFile 2（Map/Set/distance、两位小数） | 067/071 |
| write.test.ts | writeRoundaboutsFile 1 | 068 |
| write.test.ts | writeGeojsonFile 3（逐行/空/截断） | 069/072/073 |

## 4. 间接证据、缺口与 P3 计划

### 4.1 无 WP1 直接测试的 REQ（6 条）

| REQ | 原因 | 负责方/P3 计划 |
|---|---|---|
| REQ-LIB-001/002/005 | 纯类型/单位层，运行期无独立可断言行为 | P3 TBD-LIB-001/004（Go 类型/JSON 形状测试）；P4 评审 |
| REQ-LIB-071（部分） | WP1 只固化 1.23456 与 12.5 两向量；0.125 等未覆盖 | P3 TBD-LIB-024（IF §11 全 10 向量，P4 必过） |
| REQ-LIB-076（throttle/text 部分） | throttle 仅 WP3 间接（detect-theme-mode-events）；text/debounce/delay 产品不可达 | P3 TBD-LIB-017；Go 是否实现待 lead（§10 Q-LIBS-10） |
| REQ-LIB-079 | 追踪不变量本身无运行期测试 | 本文件 §5 校验 + P2 评审 |

### 4.2 部分间接证据（3 条）

| REQ | 证据 | 备注 |
|---|---|---|
| REQ-LIB-007 | mapped-data europe 用例 | MapKind 类型层/非法值未直接测 |
| REQ-LIB-045 | file-source macOS 执行 | Windows/Linux 由 P6 CI 验证（ADR-001） |
| REQ-LIB-077 | P1 报告性能基线 | 非门禁数值，P5 实测记录 |

### 4.3 P3 Go 接口符合性测试计划（26 项）

| ID | 目标 | 断言要点 | 关联 REQ |
|---|---|---|---|
| TBD-LIB-001 | 类型/单位矩阵 | Position/Point/LineString/Extent（JSON 形状）、PositionLike 三形态、单位别名不被混用（Go 类型/后缀）；**ADR-017 单位链黄金样例**（每轴系数、1000 game unit→19,647.0/19,688.4 map metre、MAP_SCALE 仅显示、禁止“1 物理米=20 游戏米”/“1/20 现实米”） | REQ-LIB-001/002 |
| TBD-LIB-002 | bigint hex codec | 0n→"0"、255n→"ff"、2^64-1；非法 "1A"/"0x1a"/""/数字 5 报错；Go 无全局 toJSON，Marshal/Unmarshal 往返 | REQ-LIB-003/006/070 |
| TBD-LIB-003 | uid reviver | uid/*Uid/*Uids 转换；elevation/prefabDescriptions/nodes 例外；前导零允许 | REQ-LIB-004/055 |
| TBD-LIB-004 | JSON 容器语义 | JsonValue/Bytes/Nullable；对象 undefined 省略、数组 undefined→null | REQ-LIB-005 |
| TBD-LIB-005 | MapKind/坐标空间 | usa/europe 文件前缀；@coords 语义；非法 map 报错 | REQ-LIB-007 |
| TBD-LIB-006 | JSON 数字格式 | 1e21→"1e+21"、1e-7→"1e-7"、0.000001、NaN/Infinity→null、-0→0；P5 语义比较 | REQ-LIB-008 |
| TBD-LIB-007 | 几何 transform | translate/add（零参 TypeError 不要求 Go 复刻）、subtract/scale/nonUniformScale/rotate 公式与默认原点 | REQ-LIB-009..012 |
| TBD-LIB-008 | 几何度量 | distance/magnitude/midPoint/center/dot/centroid（空输入 [NaN,NaN]） | REQ-LIB-013..015 |
| TBD-LIB-009 | 几何角度 | angleBetweenPoints [0,PI]、angleBetweenVectors 符号、normalizeRadians 端点 ±PI/2PI、toRadians/toDegrees 归一化 | REQ-LIB-016/017/021/022 |
| TBD-LIB-010 | 样条/包围盒 | toSplinePoints 默认 steps 公式/上限 8/端点/步数<=0 报错；getExtent 混合形态/空输入；contains 边界/grow 负值 | REQ-LIB-018..020 |
| TBD-LIB-011 | 数组/集合工具 | rotateRight 越界报错、rotateFromIndex 归一化/同引用、putIfAbsent null/undefined、mapValues 顺序、areSetsEqual | REQ-LIB-023..028 |
| TBD-LIB-012 | 断言/错误消息 | ERROR_MESSAGES 全表（空消息/assertion failed/undefined 渲染/unreachable JSON）；LibErrorCode 9 类 | REQ-LIB-029..034 |
| TBD-LIB-013 | 退出码契约 | Go 库返回 ErrMissingFile/ErrUnknownFocusCity；CLI 映射 1/2；无 process.exit | REQ-LIB-035/078 |
| TBD-LIB-014 | logger | 级别过滤矩阵、bigint→0xff、warn/error 前缀、stdout 保真（P6 目标态另记） | REQ-LIB-036..040 |
| TBD-LIB-015 | FileSource | fromDir/fromZip basename/目录项/重复覆盖/缺失消息/UTF-8 替换；Go Close 句柄 | REQ-LIB-041..045 |
| TBD-LIB-016 | graph/roundabouts 读取 | reviver 全规则、目录/zip、descsIndex 覆盖、错误分类 | REQ-LIB-046..051 |
| TBD-LIB-017 | mapped 键/恒读/缺失 | 25 key 文件命名、cities/companies 恒读、空 keys 报错、缺文件错误+退出码 | REQ-LIB-052..054 |
| TBD-LIB-018 | mapped focus | city name/token 前缀/coords、半径 padding 表、unknown exit 2、非法 focus type | REQ-LIB-056/057 |
| TBD-LIB-019 | mapped hidden/override | includeHidden 规则、forceSecret 转换与未知 type 报错 | REQ-LIB-058/059 |
| TBD-LIB-020 | mapped 裁剪 | nodes 引用集/百分比日志、companies 一致性三态（都无/prefabs 有 nodes 无/都有） | REQ-LIB-060/061 |
| TBD-LIB-021 | MappedData 形状/顺序 | 25 key Map/数组+键类型、重复 key 保留位置、日志字段 | REQ-LIB-062/063/065 |
| TBD-LIB-022 | mapped 输入源 | 目录/FileSource/zip、europe 前缀 | REQ-LIB-064 |
| TBD-LIB-023 | write 文件格式 | 4 种写出精确字节（含 geojson 逐行）、覆盖/截断/无尾随换行/UTF-8 无 BOM/LF | REQ-LIB-066..069/073 |
| TBD-LIB-024 | distance toFixed 黄金向量 | IF §11 全 10 向量（0.125→0.13 必过）；禁止 strconv.FormatFloat | REQ-LIB-071 |
| TBD-LIB-025 | 确定性/幂等 | 同输入两次字节一致；覆盖写；并发最后写者胜（非原子登记） | REQ-LIB-072 |
| TBD-LIB-026 | 公共面/平台/性能/追踪 | io/index re-export 与副作用（Go 无）、无平台分支、性能基线记录、追踪不变量 | REQ-LIB-074..079 |

## 5. 统计与自检

- 需求：REQ-LIB 79 条（001..079）。
- 测试：WP1 13 文件/163 用例 + 既有 delay.test.ts 4 用例 = 14 文件/167 用例；反向映射 167/167 均已归类（本文件 §3 分组行）。
- 追踪：79/79 REQ 在 §2 有行；70 直接、3 部分间接、6 无直接（§4.1 已逐条给出 P3 计划）。
- 接口：IF 112 导出声明（18 interface + 39 type + 47 function + 6 const + 2 class）；每条 REQ 至少一个 IF 锚点（§2 列）。
- 自检：
  - [x] 每条 REQ 有行为/输入输出/公式/边界/验收/依据（REQ-LIB.md）。
  - [x] 每个 P1 WP1 用例有 REQ 归属（§3 无悬空）。
  - [x] 缺口显式登记（§4），未用间接证据掩盖。
  - [x] Q-LIBS-01 关闭：基础纯函数已有正式编号 REQ。
  - [x] ADR-008 决策映射到 REQ（006/035/039/070/071/078）。
- 维护：P3 开始时把 TBD-LIB-xxx 固化为 Go 测试名；REQ/接口变更必须同步本文件 §2 与 INTERFACE-MAP-LIBS §3/§10。
