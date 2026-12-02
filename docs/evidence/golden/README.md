# Golden fixtures v1 (G-03 v1.1) — P3/P4 clean-room

- 状态：**v1 已生成；G-03 已按 ADR-023 升到 v1.1 并校验 PASS**（2026-12-03；P3-prep task-97 + P4-prep task-134）
- 权威：ADR-016（clean-room 组成）、ADR-020 D2（fixtures seal 范围）、libs-map §13.1、data-encoding §6、phase-3-plan §2.0/P3-T2
- 生成位置：主仓库（生成时允许读 src）；本目录只含**输入/输出数据**，不含 TS/C++ 实现源码。
- 来源：branch golang-rebuild，sourceHead b95d449a1774（见 MANIFEST.json）
- 清单：MANIFEST.json（**77 个文件、434,866 B**；含每文件 path/size/sha256/分组/许可/生成方法/容差/是否需真实数据；生成器脚本位于主仓库 src/tools/golden，不是 sealed 数据）
- MANIFEST sha256：0ddaca46b778b3c8d7938d3c7c75f0867e620cd2500b696fed934d44f2282717
- 校验：node src/tools/golden/verify-goldens.mjs → GOLDENS VERIFY: PASS（sha/size/无未列文件/seal 预算）

## 目录

    G-01/  UID/number/C-printf 编码向量
    G-02/  ATS/ETS2 LCC 投影正逆变换向量
    G-03/  A* 路由向量 v1.1（合成图；RawRoute 全量总计；per-case context；tie-break 修复；ADR-023）
    G-04/  prefab 变换（4 个真实最小 prefab 描述）+ linestring 合成用例
    G-05/  graph/geojson 字节级输出 + geojson-vt/vt-pbf 瓦片层
    G-06/  spritesheet 坐标表 + PNG
    G-07/  hashfs 归档（含 zlib/gdeflate/tobj）+ CityHash64 向量
    G-08/  SII 解析 golden + DDS（含 PNG 像素 hash）+ PPD/PMG 不透明字节样例
    G-09/  plugin 日志/state 样本 + RFC6455 WS 帧 + C-printf 向量
    fixtures/  ADR-020 D2 seal：mini-map 合成地图（27 文件/108KB）+ 真实遥测样本（2 文件/280KB）
    （生成器 src/tools/golden/ 在主仓库，不进 clean-room；本目录只放输出数据）

## 分组清单（大小 / sha256 / 是否需要真实数据）

| Group | 内容 | 文件 | 字节 | 分组 sha256（前 16） | 需真实数据 |
|---|---|---|---|---|---|
| G-01 | UID/数字/C-printf | 3 | 15,532 | 6a68f853fb17b30a | 否 |
| G-02 | LCC 投影 | 1 | 30,252 | 041a83c69b1bc15b | 部分（12 个城市坐标来自用户 ATS map） |
| G-03 | A* 路由 v1.1 | 1 | **14,023** | **224c74cc2b8f6232** | 否（合成图） |
| G-04 | prefab/linestring | 6 | 14,990 | 9d3b16443d267366 | 是（4 个 prefab 描述为游戏数据衍生） |
| G-05 | graph/geojson/tiles | 6 | 16,224 | 44c6f4befd55dadf | 否 |
| G-06 | spritesheet | 4 | 30,233 | 6ddb1e83f81e1402 | 否 |
| G-07 | hashfs/cityhash/gdeflate | 4 | 8,069 | 4c9abad2072dc82c | 否（合成归档） |
| G-08 | SII/DDS/PPD/PMG | 14 | 4,187 | 5147160c2d8e69cb | 部分（PPD/PMG 解析级 golden 需真实数据，v1 未含） |
| G-09 | plugin state/WS/log | 9 | 12,581 | b26d46871757b549 | 是（用户遥测/log；已脱敏） |
| fixtures | mini-map + telemetry | 29 | 288,775 | 1c85760e3ce3c302 | 是（telemetry 为用户遥测） |
| tools | 生成/校验脚本 | 7 | 51,424 | 8647df4d72be9fa9 | 否 |

fixtures seal 预算（ADR-020 D2）：288,775 / 5,242,880 B → **PASS**（远小于上限）。

## 真实数据/许可策略

- 不 seal 任何原始游戏归档；只 seal 极小衍生样本：G-02 的 12 个城市坐标、G-04 的 4 个最小 prefab 描述、G-09/fixtures 的用户遥测（均按 ADR-020 D2 用户同意原则、仅 clean-room/P5 内使用，不复分发）。
- G-01/G-03/G-05/G-06/G-07 为项目/合成数据；G-06 图标输入来自 sealed generator resources（GPL-3.0-or-later 项目资产）；G-05 瓦片由 geojson-vt 4.0.3 + vt-pbf 3.1.3 生成（工具许可见各自 LICENSE，输出数据为项目合成输入的派生）。
- G-08 的 DDS 由合成 tobj 条目生成（无真实游戏资产）；PPD/PMG 只有不透明合成字节样例，真实解析级 golden 按 data-encoding §6 由本地/P5 生成（不入库）。

## 校验

    node src/tools/golden/verify-goldens.mjs
    # → GOLDENS VERIFY: PASS；逐文件 sha256/size 与 MANIFEST 一致

## 再生成（仅主仓库；clean-room 不执行）

    # 前置：Go/Node 环境 + src 依赖已安装（cityhash/gdeflate native addon 在 src/packages/clis/parser/build/Release）
    cd <main-repo>/src
    npx tsx tools/golden/gen-g01-g02.mts
    npx tsx tools/golden/gen-g03-v11.mts          # G-03 v1.1 (ADR-023)
    npx tsx tools/golden/gen-g03-g04.mts          # G-04 only; legacy G-03 write is skipped
    npx tsx tools/golden/gen-g05-g06.mts
    npx tsx tools/golden/gen-g07-09.mts
    node tools/golden/gen-cprintf.mjs
    node tools/golden/gen-manifest.mjs
    node tools/golden/verify-goldens.mjs

生成器为一次性 authoring 脚本（主仓库可读 src）；P3/P4 只消费数据，不读取脚本实现。

## Clean-room 集成（lead 动作，task-97 写作用域外）

ADR-020 D2 要求 fixtures 进入 clean-room 的 assets/fixtures/。当前 setup-cleanroom.mjs 尚无该来源，需要：

1. 在 src/scripts/setup-cleanroom.mjs 的 ASSET_CATEGORIES 增补：docs/refactor/evidence/golden/fixtures → assets/fixtures（license: project synthetic + user telemetry; real_data flag）
2. 可选：把 G-*/ 以 docs/refactor/evidence/golden/ 或 tests/golden/ 形式纳入（phase-3-plan 建议 tests/golden；按 ADR-016 语义可放 docs/evidence/golden 或 assets/golden 由 lead 决定）
3. 重跑 setup-cleanroom --force + --check，并在 07-cleanroom.md 记录新增类别/大小/sha

## v1.1 变更（ADR-023，2026-12-03 task-134）

- **G-03/routing-vectors.json**：`$schema` 升为 `golden/routing/v1.1`；`RawRoute.distance/duration` 改为 route[1..n-1] 全量总计（legacy `reconstructPath` 少末端入边）；distance=game unit、duration=real second、score=mode 加权和；新增 `distanceEdgesSum/durationEdgesSum`、每 case `context`（enabledDlcGuards/graph=base|tie/map）与 `graphVariants`；tie-break case（index 7）使用独立 tie 图并修正为全边总计（20/10）。
- 生成器：新增 `src/tools/golden/gen-g03-v11.mts`；旧 `gen-g03-g04.mts` 默认跳过 G-03 写入（仅 `--legacy-g03` 可覆盖），避免回退。
- MANIFEST/README：新 sha/字节；verify-goldens.mjs 的 ROOT 修正为主仓库 docs/refactor/evidence/golden。
- 影响：P4 nav/generator/parser 的 G-03 消费方必须按 v1.1 全量总计；旧 golden 不再作为 P4 断言；P5 按 ADR-023 登记有意差异。

## 已知限制

1. PPD/PMG 解析级 golden（真实 v25 PPD/.pmg 字节）未 seal：需真实游戏数据，按 data-encoding §6 本地/P5 生成；v1 只有合成不透明字节 + 归档读取级 golden。相关 REQ 在 P3 侧应先做 schema/合成测试，真实版本矩阵列 TBD（P5）。
2. 遥测样本实际提取为 692 个运动样本 / 357 直行（与 P1 evidence 完全一致）；task-97/ADR-020 提到的 449/453 直行数字在当前 plugin.log 上无法复现。fixtures 已 seal 全部 692 + straight 357 子集，P3 可自行裁剪；建议 lead 校正 ADR/计划中的数字。
3. G-04 的 4 个 prefab 描述来自实测最小 prefab（真实数据衍生）；合成 prefab builder 不在 v1 范围。许可证按 ADR-020 D2 用户同意原则处理。
4. G-02 城市坐标为真实 map 衍生（仅 lngLat/game 坐标对，不含量测数据）。
5. 路由 golden 范围为 A* routing 向量（G-03 v1.1，RawRoute distance/duration=全量总计，单位 game unit/real second）+ 瓦片字节（G-05）；完整 server route-step/guidance 的端到端路线 tape 未 seal（需真实 map + nav 集成，P5 补充）。P5 需按 ADR-023 登记“P1 少最后一条边”修复导致的显示里程/ETA 变长为有意差异。
6. 生成物确定性按构造保证（排序/固定输入/无时间戳；MANIFEST 仅记录 sourceHead）但未做二次全量再生成 diff（时间盒）；P3 启动前可重跑生成器做 diff 校验。
