# REQ-GEN — 打图 generator 域需求（P2 草案）

| 项目 | 值 |
|---|---|
| 状态 | **草案（P2 提前调研；不改变 P1 优先级）** |
| 评审状态 | **P0-001 GEN 部分已修订（2026-12-03，task-101）**：§1 单位链按 **ADR-017** 重写（game unit → map metre（每轴）→ physical metre=map metre）；全文距离单位统一为 **game unit**；新增 §1.2 每轴换算 golden；MAP_SCALE=20 仅显示标称（generator 不使用）。 |
| 修订 | v0.2（2026-12-03）：§1 术语/单位表重写、新增 §1.2 换算 golden、全文旧单位名与 `1:1 / 20×` 错误表述清除、距离单位统一、§2.2/§3.7/§6/§7/§8 单位注释同步；TRACEABILITY-GEN 追加 task-101 修订记录（§5）。 |
| 编写 | 2026-12-03，generator agent（task-17 委派；基于 P1-WP5 34 文件 100% 覆盖经验） |
| 依据 | 原实现只读源码 `src/packages/clis/generator/` 34 文件 + 其可达依赖（libs/base、libs/io、libs/map）+ P1-WP5 测试（21 个测试文件 / ~237 用例）+ 本机真实打图产物（只读，仅作 schema 证据） |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go 实现者 |
| 约束 | P3/P4 只能依据本目录 + `05-interfaces/` + P1 测试；本文件描述**外部可观察行为、数据契约与算法规格**；不得以原源码为实现捷径（原文件:行仅作依据追溯） |
| 关联 | `REQ-MAP.md`（产物 schema 与 server 消费契约权威）、`REQ-PARSER.md`（输入 JSON 生成方）、`REQ-NAV.md`（graph 消费方）、`REQ-BUG`（已知缺陷） |

**路径缩写**：

| 缩写 | 真实路径 |
|---|---|
| GEN | `src/packages/clis/generator/` |
| CMD | `GEN/commands/` |
| GJ | `GEN/geo-json/` |
| GR | `GEN/graph/` |
| RND | `GEN/roundabouts/` |
| RES | `GEN/resources/` |
| LIO | `src/packages/libs/io/` |
| LM | `src/packages/libs/map/` |
| LB | `src/packages/libs/base/` |
| WP5T | `src/packages/clis/generator/tests/`（以及 gen 包内既有测试） |
| WP2T | `src/packages/libs/map/tests/` |
| MAP | `docs/refactor/04-requirements/REQ-MAP.md`（产物 schema 权威，本文引用处不重复定义） |

## 0. 范围与域边界

### 0.1 本域覆盖

1. **CLI 契约**：入口 `GEN/index.ts`、12 个子命令（`map` / `data-subset` / `prefab-curves` / `ets2-villages` / `extra-labels` / `footprints` / `contours` / `achievements` / `spritesheet` / `graph` / `roundabouts` / `search`）的参数、默认值、校验、退出码、日志/进度输出。
2. **子命令行为**：输入 parser JSON → 处理步骤 → 输出文件（路径/格式/schema）；`dryRun` 语义矩阵；幂等/覆盖语义；错误路径。
3. **graph 构建**：`generateGraph` 全流程（DLC 过滤、island prefab、邻接判定、ferry 边、hack 边、serviceAreas、parking 关联、debug features）与输出 `{map}-graph.json` schema（schema 权威见 MAP §3、REQ-MAP-016/017/018；本文补全算法与常量）。
4. **GeoJSON 地图产物**：`convertToMapGeoJson` 全部 feature 的几何/属性生成算法（道路双车道拆分、coalescing、v-junction、prefab road strings、城市排名、ferry、POI、traffic、exit、DLC guard、normalize）。`{ats,ets2}.geojson` 的**字段 schema 权威见 MAP §3.3（REQ-MAP-003..015）**，本文补齐映射算法与常量。
5. **其余 GeoJSON 产物**：achievements、contours、extra-labels、footprints、prefab-curves、search、ets2-villages 的几何/属性 schema 与算法。
6. **roundabouts 子模块**：cycles/composite/graph/scoring/lane-info/prefab-roundabouts 的算法、阈值、输出 `{map}-roundabouts.json` schema 与不变量。
7. **spritesheet**：图标预处理、bin-pack 打包、坐标表输出、resources 参考数据用途。
8. **辅助**：logger 格式、path-helpers、focus-options、index CLI、check-graph、demo-graph（`{map}-graph-demo.json`）。

### 0.2 域边界（避免与其他 REQ 域重复）

| 主题 | 归属 | 本域约定 |
|---|---|---|
| parser 读取 .scs、SII、输出 JSON 的生成语义 | REQ-PARSER | 只定义 generator **消费的文件名、字段契约与格式**（大写 hex bigint 等），不描述 parser 内部 |
| `{ats,ets2}.geojson` / `{map}-graph.json` / `sprites@2x.*` 的**消费侧 schema** | REQ-MAP | 本文 REQ-MAP-003..019 交叉引用；本文只补**生成算法与常量**，字段定义以 MAP 为准 |
| server 启动加载、瓷砖、DLC mounted 检测 | REQ-MAP | 不涉及 |
| 路线规划/导航消费 graph | REQ-NAV | 只定义 Neighbor 语义与图不变量 |
| launcher 打图流水线（调用顺序、复制、指纹） | REQ-LAUNCH/REQ-PLAT | 只定义每个命令的输入/输出 |
| 构建脚本/打包 | REQ-BUILD | 不涉及 |

### 0.3 文档约定

- 本文 REQ 编号 `REQ-GEN-NNN`，一经分配不复用；`REQ-CLEANUP-GEN-NNN` 为死代码清理候选；`REQ-BUG-GEN-CAND-NNN` 为缺陷候选。
- 每条 REQ 给出：行为/输入输出/公式常量/边界错误/样例/验收（P1-WP5 测试）/依据（源码行）。
- “行号”为 2026-12-03 的 golang-rebuild 分支快照，仅用于定位；P3 文档不引用源码行作为实现依据，只引用 REQ 内容。
- `{map}` 表示 `usa` | `europe`；`{ats|ets2}` 前缀规则：`usa→ats`，`europe→ets2`。
- **单位约定（ADR-017 / GLOSSARY §2.3）**：本文所有“坐标/距离/半径/端点差/长度”默认单位 = **game unit**（原始 X/Z 单位；**不是米**）；只有明确写 map metre（LCC 每轴换算）、lngLat（度）、pixel 时例外。**MAP_SCALE=20 是 server 显示标称比例，generator 内部不使用**；禁止写“游戏米/1 game unit=1 米/1:20 现实米/单一标量 19.7553 作定义”。

## 1. 术语、坐标系、单位与序列化约定

| 术语 | 定义 | 依据 |
|---|---|---|
| 游戏坐标 | ATS/ETS2 原始平面坐标 (x,y)：x=东/西向（game X），y=南/北向（game Z，正=南）；高度 z 独立；地图转换与 graph 距离计算均用此坐标（game unit） | LB/geom.ts；LM/projections.ts；ADR-017 |
| game unit（游戏单位） | **generator 内部坐标/距离/半径单位**：ATS/ETS2 原始世界坐标 X/Z 的单位（SCS SDK placement）。**不是米、不是现实米**；经 LCC 投影后约 19.65 m/unit（每轴，见 §1.2）；**禁止**称“游戏米”、写“1 game unit=1 米/1:20 现实米”或用 MAP_SCALE 参与几何换算 | ADR-017；GLOSSARY §2.3；REQ-MAP §1 |
| map metre（投影米）= physical metre（现实米） | game unit 经 LCC 投影到 WGS84 后的真实地球米：`metres = units × mapFactor(轴) × lengthOfDegree`（lengthOfDegree=6,370,997·π/180=111,194.874…）。physical metre 与 map metre **同值**（世界约 1:20 压缩是设计比例，不改变单位定义） | ADR-017；LM/projections.ts；REQ-MAP-046/050 |
| 显示层单位 | **game mile / game minute**：仅 server 显示标称（物理米×MAP_SCALE=20÷1609.344、秒×20÷60）；`MAP_SCALE=20` **不是坐标投影系数**；lngLat metre 为 MapLibre 平面近似（仅显示层，不用于几何/路由） | ADR-017；REQ-MAP-048；REQ-NAV |
| WGS84 | GeoJSON 坐标 `[lng, lat]` 十进制度；所有 GeoJSON 产物最终坐标为 WGS84（normalize 后） | LM/projections.ts:27-115 |
| hex bigint | parser JSON 中 uid 类字段为**小写十六进制字符串（无 0x 前缀）**；输出 JSON（graph/roundabouts）同样以 `BigInt.prototype.toJSON = toString(16)` 序列化 | LIO/write.ts:86-94；LIO/mapped-data.ts:154-158,626-648 |
| 4 位小数 | GeoJSON 坐标统一 normalize 到 4 位小数（lngLat 度的小数位，≈0.0001°≈11 m 量级，**不是 map metre 的 4 位**）；data-subset 的 JSON 保留原精度 | GJ/normalize.ts；GJ/map.ts:129,450 |
| 2 位小数 | `writeGraphFile` 对 Neighbor.distance 序列化为 `Number(v.toFixed(2))`；duration 不取整 | LIO/write.ts:66-78 |
| 进度条 | `cli-progress.SingleBar` + `Presets.rect`；格式 `[{bar}] | {value} of {total}` 或 `[{bar}] | {start} => {end}`；`stopOnComplete/clearOnComplete=true` | CMD/contours.ts、GR/check-graph.ts、RND/composite-roundabouts.ts |
| 日志 | consola 实例 `logger`：compact + colors + date=false；bigint 参数渲染为 `0x<hex>` 黄色；warn 前缀 `⚠`、error 前缀 `✖`（颜色禁用时无颜色码）；`logger.start/info/success/warn/error/fail` 语义按 consola | GEN/logger.ts:1-30 |


### 1.1 关键公共函数公式（P3 必须逐条实现）

| 函数 | 公式/行为 | 依据 |
|---|---|---|
| `distance(a,b)` | `sqrt((x2-x1)^2 + (y2-y1)^2)`，入参可为 `[x,y]` 或 `{x,y}`；**输入输出均为 game unit** | LB/geom.ts:53-57 |
| `midPoint(a,b)` | `[(x1+x2)/2,(y1+y2)/2]`（game unit） | LB/geom.ts:63-68 |
| `center(extent)` | extent 中点 | LB/geom.ts:74-76 |
| `centroid(items)` | 算术平均 | LB/geom.ts:78-95 |
| `rotate(p,θ,o)` | 绕 o 逆时针旋转 θ | LB/geom.ts:40-51 |
| `nonUniformScale(p,[sx,sy],o)` | 分别缩放 x/y | LB/geom.ts:31-37 |
| `normalizeRadians(θ)` | `((θ%2π)+2π)%2π`，>π 时减 2π，结果 (-π,π] | LB/geom.ts:215-220 |
| `angleBetweenVectors(A,B)` | `normalizeRadians(atan2(rotate(B,-rotA)))`；-π/2=CCW 90°，0=同向，+π/2=CW 90° | LB/geom.ts:102-118 |
| `toSplinePoints(start,end,steps?)` | 三次 Hermite：`p(t)=p0(2t³-3t²+1)+m0(t³-2t²+t)+p1(-2t³+3t²)+m1(t³-t²)`，`m0/m1=dist*(cos rot, sin rot)`；默认 `steps=min(8, floor(|tan(startRot-endRot)|*20)+1)`，返回 steps+1 点 | LB/geom.ts:120-160 |


> 上表所有几何函数输入/输出均为 **game unit**；只有 `normalizeFeature`/投影边界（REQ-GEN-016/§1.2）才转为 lngLat。

### 1.2 单位链与每轴换算 golden（ADR-017 权威；本文只引用）

> 唯一权威：**ADR-017 + GLOSSARY §2.3**；generator 内部所有几何/距离/半径均用 **game unit**；只有写出 WGS84 GeoJSON 时由 normalize/投影完成 game unit → lngLat。

**链**：`game unit`（原始 X/Z；非米）→ `map metre`（LCC 每轴投影；= physical metre）→ 显示层 `game mile/game minute`（仅 server；×MAP_SCALE=20 标称，generator 不使用）。

| 区域 | 东向 m/unit | 北向 m/unit | 备注 |
|---|---|---|---|
| ATS / usa | 0.000176689948×lengthOfDegree ≈ **19.6470** | \|−0.00017706234\|×lengthOfDegree ≈ **19.6884** | 两轴差约 0.2%；符号仅表示游戏 Z 轴与北向相反 |
| ETS2 / europe | 0.0001729241463×lengthOfDegree ≈ **19.2283** | \|−0.000171570875\|×lengthOfDegree ≈ **19.0778** | ETS2 另有 mapOffset 与 UK hack（REQ-GEN-016） |

**golden 样例（P3 单测/P5 对照断言；长度四舍五入到 0.1 m）**：

| game unit 数值 | map metre 东向 | map metre 北向 | 说明 |
|---|---|---|---|
| 1000 | **19,647.0** | **19,688.4** | ADR-017 标准样例（本文全文引用此对） |
| 4.5 | 88.4 | 88.6 | 单车道宽（REQ-GEN-057/101 的 4.5） |
| 4000 | 78,588.1 | 78,753.7 | sector 尺寸（REQ-GEN-032/085） |
| 5000 | 98,235.1 | 98,442.1 | 默认 focus 半径（REQ-GEN-003） |

- **禁止**：把 1000 game unit 写成 1000 m；`MAP_SCALE=20` 参与坐标/几何换算；用单一标量 `19.7553` 作单位定义（该值仅特定采样/黄金对照样例，允许 P5 近似对照用）；反向写“1 game unit≈1/20 现实米”。
- **遗留字段名**：`radiusMeters`（FocusOptions/CLI 内部）等为 P1 历史命名，**值单位是 game unit**；P4 Go 接口重命名（如 `radiusGameUnits`）需在 `INTERFACE-MAP-GEN` 记录，本文不改接口契约。
- **duration 口径**：P1 `duration = distance / (speedMph × 0.44704)`（REQ-GEN-034），distance 取 **game unit 数值**直接代入，P1 **未**再乘 map metre 系数；因此 duration 是 P1 可观察口径下的 real second（非严格物理秒），P5 用同公式对齐，物理语义待 REQ/P5 校准。distance 序列化保留 2 位小数（REQ-GEN-015）。

## 2. CLI 全局契约

### REQ-GEN-001 CLI 入口与命令注册

| 项 | 内容 |
|---|---|
| 行为 | `GEN/index.ts` 为唯一 CLI 入口（`npx tsx index.ts <command> [options]`）。启动即构建 yargs 实例并注册 12 个子命令，`wrap(yargs().terminalWidth())`，`.demandCommand()` 要求至少一个命令，`.check(argv => argv._.length === 1)` 要求每次只给一个命令，否则抛 `Only one command can be given at a time.` |
| 输入/输出 | 输入 `process.argv`；输出：执行对应命令 handler；无命令/多命令/参数非法时由 yargs 打印 usage+错误到 stderr 并 `process.exit(1)`；`--help` 打印帮助并 exit 0 |
| 公式/常量 | 子命令集合固定为 12 个，顺序：map, data-subset, prefab-curves, ets2-villages, extra-labels, footprints, contours, achievements, spritesheet, graph, roundabouts, search |
| 边界/错误 | yargs 默认严格度：未声明选项不报错（未启用 strict）；choices/type/conflicts/demandOption 错误 → exit 1；handler 抛异常 → 未捕获异常，exit 1 |
| 样例 | `tsx index.ts --help` → 列出 12 命令；`tsx index.ts map graph` → exit 1（多命令）；`tsx index.ts` → exit 1（缺命令） |
| 验收 | WP5T/index.test.ts::generator CLI entrypoint；WP5T/index-check.test.ts::generator CLI main()（mock yargs 验证 `.check` 两条路径与 12 命令注册） |
| 依据 | GEN/index.ts:17-44 |

### REQ-GEN-002 子命令通用参数约定

| 项 | 内容 |
|---|---|
| 行为 | 大多数命令显式提供 `-m/--map`（单值或数组）、`-i/--inputDir`、`-o/--outputDir`、`--dryRun`；`inputDir/outputDir` 的 `coerce=untildify`（`~` 前缀替换为 `os.homedir()`）；`maybeEnsureOutputDir` 作为 `.check()`：非 dryRun 且目录不存在时 `mkdir -p` 并返回 true |
| 输入/输出 | 路径字符串 → 绝对/扩展后路径；副作用建目录 |
| 公式/常量 | `untildify`：仅替换开头 `~`（后跟 `/`、`\` 或串尾）；`maybeEnsureOutputDir` 幂等 |
| 边界/错误 | `~` 无法解析（homedir 为空）时原样返回；mkdir 失败抛出（无包装） |
| 样例 | `untildify('~/map') === <home>/map`；`untildify('~foo') === '~foo'` |
| 验收 | WP5T/geo-json-small.test.ts::path-helpers；WP5T/path-helpers-empty-home.test.ts::untildify without a home directory；WP5T/commands-generators.test.ts::command builders |
| 依据 | CMD/path-helpers.ts:1-22 |

### REQ-GEN-003 focus 选项解析（map/data-subset/prefab-curves）

| 项 | 内容 |
|---|---|
| 行为 | `--focusCity/-f` 与 `--focusGameCoords/-c` 互斥（yargs conflicts）；`--focusRadius/-r` 数值默认 5000。解析优先级：focusCity → `{type:'city',city,radiusMeters}`；否则 focusGameCoords → 按 `,` split 后 `parseFloat`，要求恰好 2 个且均非 NaN，否则抛 `invalid game coords` → `{type:'coords',coords:[x,y],radiusMeters}`；都未给 → undefined |
| 输入/输出 | 任意 command args → `FocusOptions \| undefined` |
| 公式/常量 | 默认 radius **5000 game unit**（≈98,235/98,442 map metre 东/北，见 §1.2）；`focusGameCoords` 格式示例 `-35578,20264`（game unit）。字段名 `radiusMeters` 为 P1 遗留命名，值单位是 game unit（§1.2）。 |
| 边界/错误 | `'1,2,3'`、`'a,b'` → throw `invalid game coords`；负数合法 |
| 样例 | `{focusGameCoords:'-35578,20264', focusRadius:500} → {type:'coords',coords:[-35578,20264],radiusMeters:500}` |
| 验收 | WP5T/geo-json-small.test.ts::parseFocusOptions（4 例）；WP5T/commands-generators.test.ts::prefab-curves command |
| 依据 | CMD/focus-options.ts:1-27 |

### REQ-GEN-004 map 选项解析与单值校验

| 项 | 内容 |
|---|---|
| 行为 | 单值 map 命令（map/graph/prefab-curves/roundabouts/search/data-subset）声明 `choices:['usa','europe'] default:'usa'`；`.check` 中若 `Array.isArray(argv.map)` 抛 `Only one "map" option can be specified.`。多 map 命令（achievements/contours/footprints/spritesheet/extra-labels）声明 `array:true default:['usa']`，handler 用 `[args.map].flat()` 展开 |
| 输入/输出 | argv.map → 'usa'\|'europe' 或数组 |
| 公式/常量 | 前缀：usa→`ats`，europe→`ets2`（文件名） |
| 边界/错误 | 数组传给单值命令 → yargs check 抛错 → exit 1；choices 之外 → yargs exit 1 |
| 样例 | `map -m europe` → 输出 `ets2.*`；`graph -m usa -m europe` → exit 1 |
| 验收 | WP5T/commands-map-graph.test.ts::command builder checks；WP5T/commands-generators.test.ts::command builders |
| 依据 | CMD/map.ts:19-101、CMD/graph.ts:18-62、CMD/prefab-curves.ts:12-71、CMD/roundabouts.ts:14-62、CMD/search.ts:34-80、CMD/data-subset.ts:41-101、CMD/achievements.ts:13-37、CMD/contours.ts:17-49、CMD/footprints.ts:19-54、CMD/spritesheet.ts:18-49、CMD/extra-labels.ts:30-118 |

### REQ-GEN-005 dryRun 语义矩阵

| 项 | 内容 |
|---|---|
| 行为 | `--dryRun` 期望语义：只读取+计算+记录日志，不落盘、不调用外部进程。各命令实现如下（P3 必须保持可观察一致）：|
| | map：dryRun 时不写 geojson/瓦片、不跑 tippecanoe（`!args.dryRun && types.includes('geojson')`；瓦片分支同样受 `!args.dryRun` 保护） |
| | data-subset：dryRun 时仅日志 `would write ...`/`would copy ...`，不写任何文件 |
| | contours：dryRun 时 `continue`，不写 geojson/pmtiles、不跑 tippecanoe |
| | achievements：dryRun 时 `continue`，不写文件 |
| | spritesheet：dryRun 时不写 4 个输出文件（仍会计算并生成临时 png，随后清理） |
| | graph：dryRun 时不写 graph/demo，但 `--debugType` 仍写 graph-debug.geojson（文档化例外） |
| | **footprints：忽略 dryRun（缺陷，见 REQ-BUG-GEN-CAND-001）**：dryRun 时仍写 geojson/瓦片并调用 tippecanoe |
| | extra-labels：无 dryRun 参数；`outputDir` 缺省时仅日志（dry run）；`--json` 时不使用默认 meta |
| 边界/错误 | dryRun 与非 dryRun 的**退出码均为 0**（成功）；dryRun 不改变任何输入 |
| 验收 | WP5T/commands-map-graph.test.ts::map command/tippecanoe-based commands（含 footprints ignores dryRun 用例）、commands-generators.test.ts::data-subset/contours/achievements/spritesheet 的 dry run 用例 |
| 依据 | CMD/map.ts:127-205；CMD/data-subset.ts:106-141；CMD/contours.ts:59-126；CMD/achievements.ts:52-68；CMD/spritesheet.ts:64-78；CMD/graph.ts:96-110；CMD/footprints.ts:58-127 |

### REQ-GEN-006 退出码与错误传播

| 项 | 内容 |
|---|---|
| 行为 | 成功（含 dryRun）→ exit 0；以下路径具有**契约性退出码**：① 输入目录缺少所需 JSON 文件 → 日志错误后 `process.exit(1)`；② focusCity 在 cities 中不存在 → `logger.error('unknown focus city', city)` 后 `process.exit(2)`；③ yargs 校验失败（参数类型/choices/conflicts/demandOption/.check）→ 打印错误后 exit 1；④ handler 抛异常/外部命令（tippecanoe）非零 → 未捕获异常，Node exit 1（stderr 含堆栈）；⑤ `--help` → exit 0 |
| 输入/输出 | stdin 未使用；stderr 输出错误/usage；stdout 输出 consola 日志与进度条 |
| 公式/常量 | 退出码：0 成功，1 通用错误/校验错误，2 focus city 不存在（唯一非 1 的业务码） |
| 边界/错误 | `process.exit` 由 readMapData 直接调用，调用方无法捕获；P3 实现需保持退出码与错误消息（消息格式见 REQ-GEN-012） |
| 样例 | `map -i /nonexistent -o /tmp/out` → stderr 列出缺失文件，exit 1；`map -i ok -o /tmp -f NotACity` → `✖ unknown focus city NotACity`，exit 2 |
| 验收 | WP5T 通过子进程/异常断言覆盖：commands-generators（缺文件由 fixture 保证不触发；用 mock 覆盖 exit 2 分支）。**注**：P1-WP5 未对 process.exit 做端到端断言（stdout 断言少），P3 需补 exit code 测试 |
| 依据 | LIO/mapped-data.ts:188-210,600-622；GEN/index.ts；各命令 handler |

### REQ-GEN-007 日志与进度输出

| 项 | 内容 |
|---|---|
| 行为 | 所有命令通过共享 `logger`（consola）输出：读取输入 `reading {map} map JSON files...`（readMapData）、每类数据条目数 `info`、写入/跳过/成功日志、`logger.success('done...')`。进度条：contours（levels 个阈值）、check-graph（2×公司数路线）、composite roundabouts（clusters 数、descriptions 数）、其余无进度条。 |
| 输入/输出 | 日志到 stdout/stderr；进度条清屏（TTY）或逐行（非 TTY，cli-progress 行为） |
| 公式/常量 | 日志格式非严格契约（允许措辞差异），但**必须**：错误用 error 级、警告用 warn 级、bigint 以 hex 输出；进度条总数与单位与实现一致 |
| 边界/错误 | 非 TTY 下不得因进度条崩溃；无方差（不输出随机内容） |
| 验收 | WP5T/geo-json-small.test.ts::logger（bigint/级别/非 bigint）；其余命令测试断言文件结果而非日志文本 |
| 依据 | GEN/logger.ts；LIO/mapped-data.ts:620-624；CMD/graph.ts:79-110；GR/check-graph.ts；RND/composite-roundabouts.ts |

## 3. 输入数据契约（parser 输出 JSON）

> 输入由 REQ-PARSER 域生成；本域只约定 **文件名、文件格式、字段类型转换、focus/过滤语义**。字段完整 schema 见 `LM/types.ts`（REQ-MAP §3.5/3.6 引用）。

### REQ-GEN-008 输入目录与文件命名

| 项 | 内容 |
|---|---|
| 行为 | 每个命令接受 `--inputDir`，其中必须存在 `<map>-<key>.json` 文件（UTF-8 JSON 数组）。命令按需声明 `mapDataKeys`；`readMapData` 先校验所需文件全部存在，再解析 |
| 输入/输出 | 输入：`<inputDir>/<usa\|europe>-<key>.json`；输出：内存 MappedData |
| 公式/常量 | 文件 key 全集 25 个：`achievements, cities, companies, companyDefs, countries, cutscenes, dividers, elevation, ferries, mapAreas, mileageTargets, modelDescriptions, cargoes, models, nodes, pois, prefabDescriptions, prefabs, roadLooks, roads, routes, trajectories, triggers, signDescriptions, signs` |
| 边界/错误 | 缺失任一所需文件：`logger.error('missing JSON files in', <dir>, '\n\n  ', <缺失文件列表>, '\n\nre-export JSON files using parser and try again.')` 后 `process.exit(1)`；**无论 mapDataKeys 是否包含，`cities` 与 `companies` 文件总是被读取**（focus 与公司一致性需要） |
| 样例 | `map` 命令需要 geoJsonMapDataKeys=16 个 key + cities/companies（共 18 文件） |
| 验收 | WP5T 所有命令测试通过临时 parser 目录驱动（helpers.makeParserDir）；缺失文件路径由 io 层测试覆盖（WP1） |
| 依据 | LIO/mapped-data.ts:132-143,600-622；各命令 mapDataKeys 常量（CMD/*.ts、GR/graph.ts:80-89、GJ/map.ts:81-96、GJ/achievements.ts:29-44、RND/composite-roundabouts.ts:43-52） |

### REQ-GEN-009 JSON 值格式与 bigint 转换

| 项 | 内容 |
|---|---|
| 行为 | parser JSON 中 id 字段（`uid` 以及所有以 `Uid` 结尾的键、以 `Uids` 结尾的数组键）为小写十六进制字符串；读取时转换为 `bigint`。`uid` 字段名适用于所有条目；`<x>Uids` 数组逐项转 bigint。**`elevation`、`nodes`、`prefabDescriptions` 文件不应用通用 reviver**：`nodes` 手工转换 `uid/forwardItemUid/backwardItemUid`，`elevation`/`prefabDescriptions` 保留数字 |
| 输入/输出 | JSON 字符串 → 强类型值；bigint 字段在内存中为 BigInt |
| 公式/常量 | 十六进制必须匹配 `/^[0-9a-f]+$/`；不合法抛断言；`bigintReviver`、`toBigInt` |
| 边界/错误 | 非法 hex 字符串 → 断言错误（未捕获→exit 1）；多转义（`0x` 前缀）不允许 |
| 样例 | `"uid":"1a2b"` → `26n`；`"nodeUids":["a","b"]` → `[10n,11n]` |
| 验收 | WP5T 所有命令以普通数字/字符串 fixture 走通；io 层转换有 WP1 测试 |
| 依据 | LIO/mapped-data.ts:94-158,626-648 |

### REQ-GEN-010 focus 过滤：解析与逐 key 半径

| 项 | 内容 |
|---|---|
| 行为 | 传入 focus（见 REQ-GEN-003）时：先解析 focus 坐标——`type:'city'` 时在 `allCities` 中按 `name.toLowerCase()===city.toLowerCase()` 或 `token.startsWith(city.toLowerCase())` 找城（找不到 exit 2，见 REQ-GEN-006）；找到后 focus=[city.x,city.y]；`type:'coords'` 直接使用。然后各 key 按半径过滤（**game unit**，`distance<=radius`）：nodes=`radius+1000`；mapAreas=`radius+200`；roads/ferries/prefabs/signs/companies/models/dividers/pois/cities/elevation=`radius`；其余不按位置过滤（见 REQ-GEN-011） |
| 输入/输出 | 全量数组 → 过滤后数组 |
| 公式/常量 | `focusXY`、`focusXYPlus(padding)`、`focusXYArray`（elevation 的 [x,y,z] 用前两维）；padding 常量 1000/200 **game unit**（≈19.6/3.9 km map metre 量级） |
| 边界/错误 | 无 focus 时全部返回；负坐标正常；focus city 匹配大小写不敏感、token 前缀可匹配 |
| 样例 | `focus={type:'coords',coords:[0,0],radiusMeters:5000}`（值为 game unit）：纳入 (3000,0) 的道路，排除 (6000,0) 的道路；节点在 6000 处仍可能因 5000+1000 padding 被保留 |
| 验收 | WP5T/geo-json-map-real.test.ts（真实 focus 数据）；commands 测试用 focusGameCoords/focusCity 用例 |
| 依据 | LIO/mapped-data.ts:188-263,270-288,298-390,480-500 |

### REQ-GEN-011 focus 派生过滤与引用裁剪

| 项 | 内容 |
|---|---|
| 行为 | ① `cities` 过滤后得到 cityTokens/countryTokens；`countries` 仅保留 `countryTokens.has(token)`；`companyDefs` 仅保留 `cityTokens.some(token in cityTokens)`。② 收集引用节点 uid（roads 起终点、ferries nodeUid+connections.nodeUid、prefabs nodeUids、signs nodeUid、companies nodeUid、models nodeUid、mapAreas nodeUids、dividers 起终点、trajectories nodeUids、triggers nodeUids、cutscenes nodeUid、mileageTargets.nodeUid、pois 的 landmark/road nodeUid 与 parking_ico.itemNodeUids），读完后 `nodes` 仅保留被引用节点并输出日志 `preserved <n>/<total> (<pct>%) nodes`。③ 若同时提供 companies 与 prefabs/nodes：删除 `prefabUid` 不存在的公司，并删除对应 node。 |
| 输入/输出 | 过滤后的 map；节点/公司一致性 |
| 公式/常量 | 百分比 = `Math.round(referenced/total*100)`；`includeHiddenRoadsAndPrefabs=false` 时 roads 过滤 `!r.hidden`；prefabs 过滤 `(includeHidden || isCompanyPrefab || !p.hidden)`（公司 prefab 永不因 hidden 被删） |
| 边界/错误 | `total=0` 时百分比计算不输出（仅 referenced>0 才记录）；无 prefabs/nodes 时跳过公司裁剪 |
| 样例 | 339 条道路引用 210/2389 节点 → 输出 preserved 210/2389 (9%) 并裁剪 nodes |
| 验收 | WP5T/geo-json-map-real.test.ts（真实数据 preserve 行为间接验证）；命令 fixture 用完整小数据 |
| 依据 | LIO/mapped-data.ts:252-259,375-389,530-585 |

### REQ-GEN-012 dataOverrides（forceSecret）

| 项 | 内容 |
|---|---|
| 行为 | 可选 `--dataOverridesPath` 指向 JSON 数组文件；每项 `{type:'forceSecret', comment, roadAndPrefabUids:[hex]}`；读取后对 roads/prefabs 中 uid 命中者：设置 `secret:true`、删除 `hidden` 字段；日志 `loading forceSecret override: <comment>`；其它 type 抛 UnreachableError |
| 输入/输出 | overrides 文件 → 转换后的 roads/prefabs |
| 公式/常量 | 仅 map 命令暴露该参数（builder 中 `coerce:untildify`）；文件按 basename 从父目录读取 |
| 边界/错误 | 文件不存在 → 读文件异常（exit 1）；JSON 非数组 → readArrayFile 抛错；未知 override type → UnreachableError |
| 样例 | `[{type:'forceSecret',comment:'Park',roadAndPrefabUids:['a','14']}]` → uid 10/20 的道路/prefab 变 secret 且不再 hidden |
| 验收 | WP5T/commands-map-graph.test.ts::map command > applies force-secret data overrides |
| 依据 | LIO/mapped-data.ts:145-186；CMD/map.ts:86-93,115-124 |

### REQ-GEN-013 MappedData 形状与消费者契约

| 项 | 内容 |
|---|---|
| 行为 | `readMapData` 返回 `{map:'usa'|'europe', ...}`；除 `pois`/`elevation` 为数组外，其余 key 为 `Map<id, item>`：uid 类 key 为 bigint，token 类 key 为 string（cities/companies? 具体：achievements=token, cities=token, companies=uid, companyDefs=token, countries=token, cutscenes=uid, dividers=uid, elevation=array, ferries=token, mapAreas=uid, mileageTargets=token, modelDescriptions=token, cargoes=token, models=uid, nodes=uid, pois=array, prefabDescriptions=token, prefabs=uid, roadLooks=token, roads=uid, routes=token, signDescriptions=token, signs=uid, trajectories=uid, triggers=uid） |
| 输入/输出 | 内存结构；消费方只读（graph 构建时复制可写副本） |
| 公式/常量 | Map 插入顺序 = 输入数组顺序（影响输出特征顺序与 Map 序列化） |
| 边界/错误 | 空数组 → 空 Map/数组；重复 key → 后者覆盖（`new Map(arr.map(...))`） |
| 样例 | `mappedData.roads.get(0x14n)` 返回道路；`mappedData.pois.length` |
| 验收 | 由全部 WP5 测试间接断言（fixtures 使用 mapify 构造/`makeParserDir` 往返） |
| 依据 | LIO/mapped-data.ts:11-90,94-158；LIO/file-source.ts:22-34 |

## 4. 输出序列化契约

### REQ-GEN-014 GeoJSON 文件写出格式

| 项 | 内容 |
|---|---|
| 行为 | `writeGeojsonFile(path, FeatureCollection)` 以固定手工格式逐行写出（不是 `JSON.stringify(fc)`）：第 1 行 `{`，第 2 行 `"type": "FeatureCollection",`，第 3 行 `"features":[`，随后每个 feature 一行 `JSON.stringify(feature)`，除最后一个均加 `,`，最后 `]`、`}`（每行 `\n` 结尾）。空 features → `features:[]` 之间无内容行 |
| 输入/输出 | 文件路径+FeatureCollection → UTF-8 文件；返回 void |
| 公式/常量 | 同步 `fs.openSync/writeSync/closeSync`；feature 内部序列化遵循 `BigInt.prototype.toJSON`（hex 小写无前缀）与 Map/Set 默认行为（GeoJSON 内不应出现 Map/Set） |
| 边界/错误 | 目录不存在/无权限 → fs 异常（exit 1）；已存在 → 全部覆盖（非追加） |
| 样例 | 1 个 feature 输出 6 行；2 个 feature 输出 6 行（第 4 行带逗号） |
| 验收 | WP5T 所有读取 geojson 产物的断言（`readFileJson` 可解析）；REQ-MAP-003 |
| 依据 | LIO/write.ts:42-64 |

### REQ-GEN-015 graph/roundabouts/array 文件序列化

| 项 | 内容 |
|---|---|
| 行为 | `writeArrayFile(array,path)`：`JSON.stringify(array,null,2)`。`writeGraphFile(graphData,path)`：`JSON.stringify(value, graphSerializer, 2)`，其中 key==='distance' 且值为 number → `Number(value.toFixed(2))`；Set→数组；Map→`[...entries()]`（bigint 键经 toJSON 变 hex 字符串）。`writeRoundaboutsFile`：Set→数组、Map→entries、2 空格缩进。**模块加载时必须安装全局 `BigInt.prototype.toJSON = toString(16)`**（LIO/write.ts 末尾副作用），使所有 BigInt 序列化为小写 hex |
| 输入/输出 | 内存 GraphData/RoundaboutData/数组 → JSON 文件 |
| 公式/常量 | distance 保留 2 位（四舍五入语义为 `toFixed(2)` 转 Number，例 1.005→1）；duration 原值浮点；`serviceAreas` 的 facilities 为 Set → 数组；paths Map<bigint,Map<bigint,obj>> → 嵌套 entries 数组 |
| 边界/错误 | NaN/Infinity 会被 JSON.stringify 转为 null（实现应避免产生）；文件覆盖写 |
| 样例 | graph 文件按 MAP §3 示例；roundabouts 文件见 REQ-GEN-096 |
| 验收 | WP5T/graph-real.test.ts（真实 graph 文件经由 writeGraphFile 在 commands 测试中写出）；WP5T/commands-map-graph.test.ts::graph command/roundabouts command |
| 依据 | LIO/write.ts:8-40,66-94 |

### REQ-GEN-016 坐标 normalize（WGS84 投影与精度）

| 项 | 内容 |
|---|---|
| 行为 | `createNormalizeFeature(map, decimalPoints?)` 返回函数 `f => f`：按 geometry.type 就地替换坐标（Point/LineString/MultiLineString/Polygon/MultiPolygon），每个 `[x,y]` 经 `tx` 转 WGS84 `[lng,lat]`；若给 decimalPoints（d），结果四舍五入到 d 位：`round(v*10^d)/10^d`。其它 geometry.type → `UnreachableError`；坐标长度≠2 → `Preconditions.checkArgument` 抛 `expected 2 coords, received N` |
| 输入/输出 | 游戏坐标 Feature → WGS84 Feature（原地修改并返回同一对象） |
| 公式/常量 | ATS：LCC（lat1=33,lat2=45,lat0=39,lon0=-96,R=6370997），`lcc=[x*mapFactor[1]*lengthOfDegree, y*mapFactor[0]*lengthOfDegree]`，mapFactor=[-0.00017706234,0.000176689948]，再 proj4 inverse；`lengthOfDegree=R*π/180`。ETS2：lat1=37,lat2=65,lat0=50,lon0=15，mapOffset=[16660,4150]，mapFactor=[-0.000171570875,0.0001729241463]；UK 区域（sector sx<=-8 && sy<=-2 且非 (-8,-2)）先减 mapOffset、坐标按 0.75 缩放、加 calais/2 修正；输出反向同理，最后 `Number(v.toFixed(10))`；**单位链**：输入坐标 game unit，`lcc=[x×mapFactor[1], y×mapFactor[0]]×lengthOfDegree` 得 map metre（ATS 东 19.6470/北 19.6884；ETS2 19.2283/19.0778 m/unit，见 §1.2）；禁止用单一标量/1:20 换算 |
| 边界/错误 | decimalPoints=undefined 时保留全精度；非法坐标长度抛错；Feature 无坐标属性定义时仍按类型抛 UnreachableError |
| 样例 | ATS 游戏坐标 (0,0) → 约 [-96.05, 38.5]（由 LCC 决定，测试只断言范围）；4 位小数模式下最多 4 位 |
| 验收 | WP5T/geo-json-small.test.ts::createNormalizeFeature（5 例）；WP2T/projections.test.ts（投影往返，WP2 域） |
| 依据 | GJ/normalize.ts:1-77；LM/projections.ts:1-115；LB/geom.ts |

## 5. 子命令行为规格（12 命令）

> 每个命令统一结构：`command` 字符串、`describe`、`builder`（yargs 选项与校验）、`handler`（同步/异步）。所有命令由 REQ-GEN-001 注册；`{map}`→`{ats|ets2}` 前缀规则见 REQ-GEN-004。

### REQ-GEN-017 `map` 命令（地图 GeoJSON/瓦片）

| 项 | 内容 |
|---|---|
| 行为 | 读 parser 输出 → `convertToMapGeoJson`（REQ-GEN-053..074）→ 按 `--type` 写出 `{ats,ets2}.geojson` 和/或 tippecanoe 瓦片 `{ats,ets2}.{pmtiles,mbtiles}`。步骤：① 解析 focus（REQ-GEN-003）；② `readMapData(inputDir, map, {includeHiddenRoadsAndPrefabs, focus, mapDataKeys: geoJsonMapDataKeys, dataOverridesJsonPath})`；③ 生成 GeoJSON；④ geojson 类型且非 dryRun → 写 `path.join(outputDir, gamePrefix+'.geojson')`；⑤ 瓦片类型且非 dryRun：若无 geojson 路径则先写临时 `os.tmpdir()/{gamePrefix}.geojson`（标记 cleanup），逐个类型调用 tippecanoe，临时输出/日志在 os.tmpdir()，成功后 rename 到 outputDir；⑥ cleanup 临时 geojson；⑦ 日志耗时 |
| 选项 | `-m/--map` choices usa/europe default 'usa'；`-f/--focusCity` conflicts focusGameCoords；`-c/--focusGameCoords`；`-r/--focusRadius` number default 5000（**game unit**）；`-h/--includeHidden` bool default false；`-d/--includeDebug` bool default false；`--skipCoalescing` bool default false；`-i/--inputDir` demand；`-o/--outputDir` demand；`--dataOverridesPath`；`-t/--type` choices pmtiles/geojson/mbtiles default ['pmtiles']（可多值）；`--dryRun` bool；`--minAttrs` bool default true；`.check(maybeEnsureOutputDir)` + map-array check |
| 输出 schema | `{ats,ets2}.geojson` 为 `FeatureCollection`，feature schema 权威见 MAP §3.3/REQ-MAP-003..015；瓦片为 tippecanoe 产物（不检查内部格式，只检查文件存在与非空） |
| 公式/常量 | tippecanoe 命令（pmtiles/mbtiles 相同）：`tippecanoe -Z4 -z13 [-y <attr> ...] -B 4 -b 10 --force -o <tmpTiles> <geojson> > <log> 2>&1`；minAttrs=true 时 `-y` 列表固定 14 项：type,dlcGuard,zIndex,height,hidden,secret,poiType,poiName,sprite,scaleRank,capital,roadType,color,name |
| 边界/错误 | tippecanoe 不存在/非零退出 → execSync 抛错 → exit 1；tmp 文件清理在成功路径；`type` 数组含多个瓦片类型时逐个生成；dryRun 时不写任何文件（REQ-GEN-005） |
| 样例 | `map -i testdir -o out -t geojson` → 仅 out/ats.geojson；`-t geojson,pmtiles` → 两个文件；`-m europe` → ets2.* |
| 验收 | WP5T/commands-map-graph.test.ts::map command（8 例，含 pmtiles/mbtiles/临时 geojson/dryRun/Europe/minAttrs） |
| 依据 | CMD/map.ts:1-216；LIO/write.ts:42-64 |

### REQ-GEN-018 `graph` 命令与 demo/debug 输出

| 项 | 内容 |
|---|---|
| 行为 | `readMapData(inputDir, map, {mapDataKeys:[...graphMapDataKeys,'companyDefs']})` → `generateGraph`（REQ-GEN-029..052）→ 可选 `checkGraph` → 写出：`--demo` 时 `<map>-graph-demo.json`（`toDemoGraph` 结果，见 REQ-GEN-052），否则 `<map>-graph.json`（`writeGraphFile`）；`--debugType overview\|detail` 时把 graphDebug.features 按 `properties.debugType` 过滤后写 `<outputDir>/graph-debug.geojson`（**即使 dryRun 也写**）；`--check` 时运行 check-graph（REQ-GEN-051）。日志：`skipped <n> road links whose nodes and roads disagree...`（当 graphWarnings().inconsistentRoadLinks>0）、`done.` |
| 选项 | `-m/--map` default usa；`-i/-o` demand；`-c/--check` bool default false；`-d/--demo` bool default false；`--dryRun` bool；`--debugType` choices overview/detail；checks dir+map array |
| 输出 schema | graph JSON schema 权威见 MAP §3（REQ-MAP-016/017/018）；demo JSON schema 见 REQ-GEN-052 |
| 公式/常量 | 输出文件名 `<map>-graph.json`/`<map>-graph-demo.json`；debug 文件固定 `graph-debug.geojson` |
| 边界/错误 | generateGraph 抛错（如无可用节点、断言失败）→ exit 1；`--check` 抛错 → exit 1；dryRun 下不写 graph/demo 但 debug 例外 |
| 样例 | `graph -i dir -o out` → out/usa-graph.json；`graph ... --demo` → out/usa-graph-demo.json；`graph ... --debugType detail` → out/graph-debug.geojson（仅 detail features） |
| 验收 | WP5T/commands-map-graph.test.ts::graph command（6 例）；graph/graph.test.ts + graph-real/synthetic（算法） |
| 依据 | CMD/graph.ts:1-110；GR/graph.ts；GR/demo-graph.ts |

### REQ-GEN-019 `spritesheet` 命令

| 项 | 内容 |
|---|---|
| 行为 | 读 `<map>-pois.json`（多 map 合并）→ `createSpritesheet`（REQ-GEN-097..098）→ 非 dryRun 时写 4 个文件 `sprites.png`、`sprites@2x.png`（同一 Buffer）、`sprites.json`、`sprites@2x.json`（同一坐标表 JSON，2 空格缩进） |
| 选项 | `-m/--map` array default ['usa']；`-i/--inputDir`（含 `<map>-pois.json` 与 `icons/<icon>.png`）demand；`-o/--outputDir` demand；`--dryRun` bool；check dir |
| 输出 schema | 坐标表 `Record<iconName,{x:number,y:number,width:number,height:number,pixelRatio:2}>`（图标名=文件名去扩展名）；PNG 为打包图集 |
| 边界/错误 | 缺失任一资源 png 或 poi 图标 png → 日志列出缺失文件后 throw（exit 1）；dryRun 不写文件 |
| 样例 | 4 个图标 + 7 个资源 png → sprites.json 含至少 4 个键，pixelRatio 全为 2 |
| 验收 | WP5T/commands-spritesheet.test.ts（3 例：预处理/打包/dryRun/缺图标） |
| 依据 | CMD/spritesheet.ts:1-283 |

### REQ-GEN-020 `roundabouts` 命令

| 项 | 内容 |
|---|---|
| 行为 | ① `readGraphData(graphDir, map)` 读 `<map>-graph.json`（schema 见 MAP；graph 为 Map<bigint,Neighbors>、serviceAreas Map）；② `readMapData(inputDir, map, {mapDataKeys: detectRoundaboutsMapDataKeys})`；③ `detectPrefabRoundabouts` 得到 prefabTokens（REQ-GEN-092）；④ `detectCompositeRoundabouts(graph, mapData, {writeDebugFiles: debug})` 得到 descs（REQ-GEN-093..096）；⑤ `writeRoundaboutsFile({prefabTokens, descs}, outputDir/<map>-roundabouts.json)`；⑥ 日志 `done.` |
| 选项 | `-m/--map` default usa；`-i/--inputDir` demand；`-g/--graphDir` demand；`-o/--outputDir` demand；`-d/--debug` bool default false；checks dir+map array |
| 输出 schema | `{ "prefabTokens": string[]（按 Set 插入序）, "descs": RoundaboutDesc[] }`；RoundaboutDesc 序列化后：`cycleNodeUids: hexString[]`、`paths: [ [entranceUidHex, [ [exitUidHex, {exitIndex:number, rotateStartIndex:number, numInnerNodes:number, angle:number}] ... ] ] ... ]`（Map/Set 经 writeRoundaboutsFile 规则）；读回语义见 `readRoundaboutsData`：prefabTokens→Set<string>、cycleNodeUids→bigint[]、paths→Map<bigint,Map<bigint,RoundaboutExit>>，并建 descsIndex（遍历每个 desc.paths 的 key → desc 下标） |
| 公式/常量 | `debug=true` 时额外把 debug 文件写到**进程 cwd**（不是 outputDir）：`<map>-roundabouts.geojson`、`<map>-clusters.geojson`（composite 内写）、`<map>-failedCycles.geojson`、`<map>-filteredCycles.geojson`、`<map>-suspect.geojson`、`<map>-cycles.json`（filterCycles 内写） |
| 边界/错误 | graph 文件缺失/格式错 → 抛错 exit 1；空 graph → descs=[] 且仍写文件；debug 文件路径依赖 cwd（P3 需保持，或在接口层显式化） |
| 样例 | 真实 ETS2 全图输出 ~340 descs；测试合成环岛输出 descs>=1 |
| 验收 | WP5T/commands-map-graph.test.ts::roundabouts command（2 例）；WP5T/composite-roundabouts.test.ts（detect/filter/debug） |
| 依据 | CMD/roundabouts.ts:1-90；RND/composite-roundabouts.ts:54-293；LIO/roundabouts-data.ts:12-69 |

### REQ-GEN-021 `extra-labels` 命令（地图标签）

| 项 | 内容 |
|---|---|
| 行为 | ① 解析 meta 路径：`args.meta` 数组；若为空且非 `--no-meta` 且非 `--json`，默认取 `RES/usa-labels-meta.json`（数组 `metaDefaults`）中**存在**的文件；全部存在 → debug 日志，部分缺失 → warn 日志；② `LabelProducer.readMetas(path)` 读 JSON 数组；③ 对每个 `--map` 区域：`LabelProducer.readMapData(inputDir, region)`（cities/countries/mileageTargets）→ `new LabelProducer(mappedData, metas)` → 日志 `N metadata records for <region> read from resources dir`（N=isInRegion!==false 的 metas 数）→ `producer.makeLabels()`；④ 合并 labels；日志 `consolidated map labels: N`；⑤ `--token <t>`：找 token 匹配 label，有则输出 JSON `{target: targetLabel.target, analysis: targetLabel.analysis, result: label.meta}`（2 空格缩进）+ success 日志，否则 error 日志，**直接 return**（不写文件）；⑥ 无 outputDir → `logger.fail('argument "outputDir" not given; dry run only')` 并 return；⑦ `--json`：写 `<outputDir>/extra-labels.json`，内容为 labels 的 meta 经三层稳定排序后 `JSON.stringify(...,2)`（排序规则见 REQ-GEN-082）；否则写 `<outputDir>/extra-labels.geojson`：features = labels 过滤（`--all` 时 `meta.easting&&meta.southing`，否则 `isValid`）→ `toGeoJsonFeature()`（点 [easting,southing] 归一化 4 位，properties=meta 去掉 easting/southing） |
| 选项 | `-m/--map` array default ['usa']；`-t/--meta` array string coerce untildify；`--no-meta` bool conflicts meta；`-i/--inputDir` demand；`-o/--outputDir`（可选，缺省 dry run）；`-a/--all` bool default false；`-j/--json` bool default false；`--token` string；`parserConfiguration({'boolean-negation': false})`；check：outputDir 存在则 mkdir |
| 输出 schema | GeoJSON FeatureCollection<Point, LabelMeta>；LabelMeta 字段见 `LM/types.ts:974-...`（token,text,country,kind,city,show,access,remark 等）；JSON 输出为 `LabelMeta[]` |
| 公式/常量 | 文件固定名 `extra-labels.geojson` / `extra-labels.json`；默认 meta 文件名 `usa-labels-meta.json`；排序比较器见 REQ-GEN-105 |
| 边界/错误 | meta 文件不存在/JSON 解析失败 → 抛错（exit 1）；未知 token → 仅日志 error，exit 0；缺失 outputDir → exit 0 dry run；labels 无坐标时 `toGeoJsonFeature` 抛 `toGeoJsonFeature(): coordinates not defined` |
| 样例 | `aurora-...` 见测试：`meta=[{token:'ca_city',text:'City, CA',country:'US-CA'}]` → geojson 含 text 'City, CA' |
| 验收 | WP5T/commands-extra-labels.test.ts（10 例）；geo-json/tests/extra-labels.test.ts（32 例）；WP5T/extra-labels-branches.test.ts（5 例） |
| 依据 | CMD/extra-labels.ts:1-193；GJ/extra-labels.ts:1-776 |

### REQ-GEN-022 `footprints` 命令

| 项 | 内容 |
|---|---|
| 行为 | 对每个 map：`readMapData(inputDir, map, {mapDataKeys: footprintsMapDataKeys=['nodes','models','modelDescriptions']})` → `convertToFootprintsGeoJson`（REQ-GEN-087）→ 按 `--type`：含 geojson 时写 `<outputDir>/{ats,ets2}-footprints.geojson`；含 pmtiles/mbtiles 时（若无 geojson 路径则先写临时 `os.tmpdir()/{prefix}-footprints.geojson`）对每个瓦片类型执行 tippecanoe，输出 `<outputDir>/{prefix}-footprints.<type>`，清理临时文件 |
| 选项 | `-m/--map` array default ['usa']；`-i/-o` demand；`-t/--type` choices pmtiles/mbtiles/geojson default ['pmtiles']；`--dryRun` bool default false；check dir |
| 公式/常量 | tippecanoe：`tippecanoe -Z4 -z12 -y type -y height -l footprints -b 10 --force -o <tmp> <geojson> > <log> 2>&1` |
| 边界/错误 | **缺陷：handler 不检查 dryRun**（REQ-BUG-GEN-CAND-001）：dryRun 仍写文件/跑 tippecanoe；tippecanoe 失败 → exit 1；模型缺少 modelDescription → assert 抛错 |
| 样例 | `footprints -i dir -o out -t geojson` → out/ats-footprints.geojson |
| 验收 | WP5T/commands-generators.test.ts::footprints command/EU；WP5T/commands-map-graph.test.ts::tippecanoe-based commands（含 ignores dryRun 用例） |
| 依据 | CMD/footprints.ts:1-128 |

### REQ-GEN-023 `contours` 命令（等高线）

| 项 | 内容 |
|---|---|
| 行为 | 对每个 map：`readMapData(inputDir, map, {mapDataKeys:['elevation']})` 读点集 `[x,y,z]` → `convertToContoursGeoJson({map, points})`（REQ-GEN-085）→ 按 `--type` 写 geojson（`<outputDir>/{prefix}-contours.geojson`）和/或 pmtiles（临时 geojson + tippecanoe → `<outputDir>/{prefix}-contours.pmtiles`，清理） |
| 选项 | `-m/--map` array default ['usa']；`-i/-o` demand；`-t/--type` choices pmtiles/geojson default ['pmtiles']；`--dryRun` bool default false；check dir |
| 公式/常量 | tippecanoe：`tippecanoe -Z4 -z9 -y elevation -l contours -B 4 -b 10 -aL -D8 --force -o <tmp> <geojson> > <log> 2>&1`；等高线算法见 REQ-GEN-085（阈值 = min+i，i∈[0,max-min]） |
| 边界/错误 | 点集为空时 min=+∞/max=-∞ → 行为未定义（实现不应崩溃的目标未验证；P3 需定义空输入行为：建议输出空 FeatureCollection 或报错——见 REQ-GEN-OPEN-02）；dryRun 不写文件 |
| 样例 | 8×8 网格 z=(x+y)%4 → 生成 >=1 个 MultiPolygon feature，elevation∈[0,3] |
| 验收 | WP5T/geo-json-small.test.ts::convertToContoursGeoJson；WP5T/commands-generators.test.ts::contours command（3 例）；WP5T/commands-map-graph.test.ts::tippecanoe-based commands |
| 依据 | CMD/contours.ts:1-126；GJ/contours.ts:1-103 |

### REQ-GEN-024 `achievements` 命令

| 项 | 内容 |
|---|---|
| 行为 | 对每个 `--map`：`readMapData(inputDir, map, {mapDataKeys: achievementsMapDataKeys})` → `convertToAchievementsGeoJson`（REQ-GEN-075..079）→ 非 dryRun 写 `<outputDir>/{ats,ets2}-achievements.geojson`，日志 `writing N entries to <path>...`；末尾 `logger.success('done.')` |
| 选项 | `-m/--map` array default ['usa']；`-i/-o` demand；`--dryRun` bool default false；check dir |
| 输出 schema | FeatureCollection<Polygon|Point, {name:string, dlcGuard:number}>（坐标 WGS84，4 位小数） |
| 边界/错误 | 引用的城市/国家/公司/节点缺失/不一致 → 断言抛错（exit 1）；dryRun 跳过写文件 |
| 样例 | visitCityData(cities:['losangeles']) → 1 个 Point feature，name=成就 token |
| 验收 | WP5T/commands-generators.test.ts::achievements command（含 Europe）；WP5T/geo-json-achievements.test.ts（22 例） |
| 依据 | CMD/achievements.ts:1-69；GJ/achievements.ts:1-459 |

### REQ-GEN-025 `search` 命令（搜索数据 GeoJSON）

| 项 | 内容 |
|---|---|
| 行为 | ① `readMapData(inputDir, map, {mapDataKeys: searchMapDataKeys})`（=dlcGuardMapDataKeys+['nodes','pois','cities','countries']）；② `buildDlcGuardSpatialIndex`；③ scenery 来源：`usa` 必须给 `--extraLabels` −读取其 FeatureCollection，过滤 `properties.kind==='town' && show!==false`（默认 kind='town',show=true），坐标 `fromWgs84ToAtsCoords` 转回游戏坐标；`europe` 用 `parseEts2VillagesCsv()` 的 villages（name/state→`isoA2Ets2` 映射或原值）构造 points；④ 构建空间索引（cities 区域 RBush、城市点 PointRBush、国家节点 PointRBush：仅节点 `forwardCountryId!==0 && forward===backward`）；⑤ 生成 features：POI（去重公司分支后缀 → 公司/远景/ferry/train/landmark/dealer，road 与非 dealer facility 丢弃）→ cities → scenery；⑥ `createNormalizeFeature(map,4)` 归一化；⑦ `europe` 时把 stateCode 与 company.city.stateCode 经 `ets2IsoA2.get(code) ?? code` 映射；⑧ 写 `<outputDir>/{ats,ets2}-search.geojson` |
| 选项 | `-m/--map` default usa；`-i/--inputDir` demand；`-x/--extraLabels`（usa 必填，europe 忽略）；`-o/--outputDir` demand；check dir + map array + **usa 时 extraLabels 不能为空**（否则抛 `--extraLabels must be specified for usa map`） |
| 输出 schema | FeatureCollection<Point, SearchProperties>；`SearchPoiProperties={type:'company'|'landmark'|'viewpoint'|'ferry'|'train'|'dealer', dlcGuard, stateName,stateCode,label,tags[],city:{name,stateCode,distance},sprite}`；`SearchCityProperties={type:'city',dlcGuard,stateName,stateCode,label,tags:['city']}`；`scenery` 特征 `{type:'scenery',dlcGuard,stateName,stateCode,label,tags:['scenery']}`（实现上使用同一 shape，但 `SearchProperties` 类型未含 scenery，属实现细节） |
| 公式/常量 | 城市包含判定：city 区域 bbox 向外扩 100（buffer=100 **game unit**），POI 位于 bbox 内且 stateCode 匹配 → containingCity(distance=0)；否则最近城市点（谓词 stateCode===country.code）；DLC guard 取全局最近点；`star`/标签规则见 REQ-GEN-083/084；country 由 POI 最近合法节点 id 映射，找不到 → warn 并丢弃 feature（两种 warn 文案：单 id / id 对） |
| 边界/错误 | usa 缺 `--extraLabels` → yargs check 抛错 exit 1；scenery 非 `US-*` → createSpatialIndices 内抛错（exit 1）；公司城市不存在 → warn `ignoring company ... unknown city: ...` 并丢弃；poi 类型未知 → UnreachableError（io 层更早拒绝）；europe 用 CSV，忽略 extraLabels |
| 样例 | 2 个同名公司同城 → label 加 ` (farm)` 等后缀；未知公司图标 → warn `unknown branch`；USA town `US-CA` → scenery stateCode CA |
| 验收 | WP5T/commands-search.test.ts（5 例）+ builder checks；WP5T/geo-json-small.test.ts::populated-places；WP5T/extra-labels-branches（服务提供者） |
| 依据 | CMD/search.ts:1-575；GJ/populated-places.ts；LM/labels.ts:40-320 |

### REQ-GEN-026 `data-subset` 命令

| 项 | 内容 |
|---|---|
| 行为 | `readMapData(inputDir, map, {includeHiddenRoadsAndPrefabs:true, focus, mapDataKeys:allMapDataKeys})` 读全部 25 类数据 → 对每个 key 写出 `<outputDir>/<map>-<key>.json`（数组形式：原数组或 `[...map.values()]`；`writeArrayFile` 2 空格缩进）；若 `<inputDir>/<map>-version.txt` 存在 → 复制到 outputDir（dryRun 时仅日志）；日志 `writing N entries to <filename>...` / `would write ...` / `copied version file` |
| 选项 | `-m/--map` default usa；focus 三件套；`-i/-o` demand；`--dryRun`；checks dir + map array + `inputDir!==outputDir`（同路径抛 `inputDir and outputDir must be different.`） |
| 公式/常量 | 输出的 25 个文件与输入同名；version 文件名 `<map>-version.txt` |
| 边界/错误 | 输入输出同目录 → yargs check exit 1；缺失所需文件 → exit 1；对 map 内 Map 类型 key 序列化为 values 数组（顺序=插入序） |
| 样例 | dryRun → 无输出文件，日志 25 条 `would write` |
| 验收 | WP5T/commands-generators.test.ts::data-subset command（2 例） |
| 依据 | CMD/data-subset.ts:1-142 |

### REQ-GEN-027 `ets2-villages` 命令

| 项 | 内容 |
|---|---|
| 行为 | ① 解析 `RES/villages-in-ets2.csv`（UTF-8，`;` 分隔，首行表头必须是 `name;countryCode;xCoord;yCoord;zCoord;notes`，否则 throw `unexpected headers in villages CSV file`）；逐行：跳过空行；countryCode 不在 `getCitiesByCountryIsoA2().keys()` → warn+ignore；`notes==='HoR'` → ignore；`notes` ∈ {'inaccessible',''} 忽略；其它 note → warn `ignoring note:` 但保留；生成 {x,y,state,name}；② `readMapData(inputDir, 'europe', {mapDataKeys: dlcGuardMapDataKeys})`；③ `buildDlcGuardSpatialIndex`；④ 每个 village 生成 Point [x,y]，属性 `{state:countryCode,name,dlcGuard:nearest.dlcGuard}`，用 `createNormalizeFeature('europe',4)` 归一化；⑤ 写 `<outputDir>/ets2-villages.geojson`；日志 `N villages written`、`M villages ignored`、`done.` |
| 选项 | `-i/-o` demand；check dir |
| 输出 schema | FeatureCollection<Point,{state:string,name:string,dlcGuard:number}> |
| 公式/常量 | 国家代码合法性来自 `getCitiesByCountryIsoA2().keys()`（ISO-2 集合）；I/O 固定文件名 `ets2-villages.geojson` |
| 边界/错误 | CSV 表头不符/文件缺失 → throw exit 1；空 villages → 仍写空 FeatureCollection；DLC guard 索引为空 → `findClosest` 返回 undefined 会抛错（输入需含至少一条道路/prefab/cutscene/landmark poi） |
| 样例 | 真实 CSV → >0 villages，>0 ignored；`ignoreCount` 包含 HoR/未知国家 |
| 验收 | WP5T/commands-generators.test.ts::ets2-villages command（含 mock CSV 分支） |
| 依据 | CMD/ets2-villages.ts:1-124 |

### REQ-GEN-028 `prefab-curves` 命令

| 项 | 内容 |
|---|---|
| 行为 | 内联 focus 解析（与 REQ-GEN-003 相同语义，重复实现）→ `readMapData(inputDir, map, {focus, mapDataKeys: prefabCurveMapDataKeys=['nodes','prefabs','prefabDescriptions']})` → `convertToPrefabCurvesGeoJson`（REQ-GEN-086）→ 写 `<outputDir>/<map>-prefab-curves.geojson` |
| 选项 | `-m/--map` default usa；focus 三件套；`-i/-o` demand；checks dir + map array |
| 输出 schema | FeatureCollection<MultiLineString,{type:'debug',debugType:'lanes',prefabUid:bigint,prefabToken:string}>（WGS84，4 位小数） |
| 边界/错误 | 非法 focusGameCoords → throw `invalid game coords`；prefab 缺 description → assert 抛错；输出文件名 `<map>-prefab-curves.geojson` |
| 样例 | 一个含 3 条 navCurve（2 条被 navNodes 引用、1 条游离）的 prefab → MultiLineString coordinates 长度 3 |
| 验收 | WP5T/commands-generators.test.ts::prefab-curves command（3 例）；WP5T/geo-json-small.test.ts::convertToPrefabCurvesGeoJson |
| 依据 | CMD/prefab-curves.ts:1-101；GJ/prefab-curves.ts:1-80 |

## 6. graph 构建算法规格（`generateGraph`）

> 输出 schema 权威见 MAP §3（REQ-MAP-016/017/018）；本节定义**输入→输出算法、常量与不变量**。函数 `generateGraph(tsMapData): GraphData & {graphDebug}`（GR/graph.ts:93-985）为纯函数（无文件 I/O），确定性由输入顺序决定（ferry/roads 的 Map 插入序）。

### REQ-GEN-029 输入与阶段总览

| 项 | 内容 |
|---|---|
| 行为 | 输入 `MappedDataForKeys<graphMapDataKeys>`（nodes, roads, prefabs, cutscenes, pois, companies, ferries, mapAreas, prefabDescriptions, roadLooks, countries, cities；命令还加 companyDefs）。阶段：① 初始化 dlc 守卫/工具函数；② 数据预处理：DLC 过滤、缺定义 prefab 过滤、companies 过滤、prefabsWithFacilities、countriesById、roadQuadTree、nodesBySector、island prefab 检测/移除；③ 建图：逐节点收集 forward/backward Neighbor，仅保留至少一条边的节点；④ ferry 边；⑤ hack 边（dead-end fudge、island company、Lamar）；⑥ serviceAreas/parking 拓扑；⑦ 图检查与 debug features；⑧ normalize（4 位）debug 坐标；返回 {graph, serviceAreas, graphDebug} |
| 输入/输出 | 内存 MappedData → `{graph: Map<bigint,{forward:Neighbor[],backward:Neighbor[]}>, serviceAreas: Map<bigint,ServiceArea>, graphDebug: FeatureCollection}` |
| 公式/常量 | 节点边定义：**forward/backward 是“到达该相邻节点后继续行驶的方向”**，不是本段行驶方向（Neighbor.direction 语义见 MAP/REQ-MAP-017）；节点 key 为 bigint uid |
| 边界/错误 | 空输入 → graph 为空（不抛错）；prefab 引用未知 token（无 description）在预处理阶段被删除并 warn；`assert` 失败（数据不一致）→ throw exit 1 |
| 样例 | 两节点一条道路：graph.get(A).forward=[neighbor(B,'forward')]，graph.get(B).backward=[neighbor(A,'backward')]（双向道路取决于 lanes） |
| 验收 | WP5T/graph-synthetic.test.ts 各 describe；graph/tests/graph.test.ts::generateGraph；graph/check-graph WP5T/graph-support.test.ts::checkGraph（消费） |
| 依据 | GR/graph.ts:93-330 |

### REQ-GEN-030 DLC 过滤与 prefab 定义过滤

| 项 | 内容 |
|---|---|
| 行为 | ① 计算可选 guard 集合：usa=`toAtsDlcGuards(AtsSelectableDlcs)`，europe=`toEts2DlcGuards(Ets2SelectableDlcs)`；② 删除 `dlcGuard` 不在集合中的 prefabs 与 roads（原地过滤，保持其余顺序）；③ 删除 token 不存在于 prefabDescriptions 的 prefabs，计数后 warn `dropped N prefabs without a definition` |
| 输入/输出 | prefabs/roads → 过滤后副本（不修改输入 Map，内部复制） |
| 公式/常量 | ATS 可选 DLC 排除 SouthDakota（guard 53..57 等不可选）；ETS2 可选集合 12 个（不含 HeartOfRussia guard 13 等）；guard 表见 LM/constants.ts:100-233,300-360 |
| 边界/错误 | guard 集合为空 → 删除全部 roads/prefabs（图变空）；未知 dlcGuard 数值 → 视为不可选删除 |
| 样例 | prefab dlcGuard=53（ATS SouthDakota）→ 被删除；road dlcGuard=13（ETS2 HeartOfRussia）→ 被删除；token 缺 description → 删除并 warn |
| 验收 | WP5T/graph-synthetic.test.ts::generateGraph: DLC filtering and prefab definitions（3 例） |
| 依据 | GR/graph.ts:126-153 |

### REQ-GEN-031 公司过滤与 companyDefs

| 项 | 内容 |
|---|---|
| 行为 | `companies` 仅保留 `cities.has(company.cityToken) && prefabs.has(company.prefabUid)` 的公司；`companiesByPrefabItemId: Map<prefabUid, CompanyItem>`；`prefabsWithFacilities: Set<Prefab>` = desc.spawnPoints 中 type∈FacilitySpawnPointTypes（GasPos=3,ServicePos=4,WeightStationPos=6,TruckDealerPos=7,BuyPos=15,RecruitmentPos=16）或 desc.triggerPoints 含 action==='hud_parking' 的 prefab |
| 输入/输出 | companies/prefabs/desc → 过滤集合 |
| 公式/常量 | FacilitySpawnPointTypes={3,4,6,7,15,16}；同一 prefabUid 的公司若多个，Map 后者覆盖 |
| 边界/错误 | 未知城市/缺 prefab 的公司被静默删除；无 spawnPoints 的 prefab 不在设施集合 |
| 样例 | company.cityToken 不在 cities → 删除；prefab desc spawnPoints=[{type:3}] → 进入 prefabsWithFacilities |
| 验收 | WP5T/graph-synthetic.test.ts::generateGraph: facility prefabs / island facilities |
| 依据 | GR/graph.ts:155-176 |

### REQ-GEN-032 空间辅助结构（roadQuadTree/nodesBySector）

| 项 | 内容 |
|---|---|
| 行为 | `roadQuadTree`：对每条 road 加入其 start/end 节点位置 + roadLookToken（同一坐标可多点）；`nodesBySector`：key=`floor(x/4000),floor(y/4000)`，仅加入“连接了 road 或 prefab item”的节点（forwardItemUid/backwardItemUid 命中 roads/prefabs）；`countriesById: Map<country.id, Country>` |
| 输入/输出 | roads/nodes/countries → 索引 |
| 公式/常量 | sector 尺寸 **4000 game unit**（≈78,588/78,754 map metre 东/北）；节点入桶条件 `getRoadOrPrefab(forwardItemUid) ?? getRoadOrPrefab(backwardItemUid)` 存在 |
| 边界/错误 | node 起终点缺失（road 引用不存在节点）→ assert 抛错；重复坐标在 quadtree 允许 |
| 样例 | 道路两端 (0,0)-(100,0) → quadtree 含两个点 |
| 验收 | 由 graph 各测试间接覆盖（neighbor 计算依赖 roadQuadTree） |
| 依据 | GR/graph.ts:178-215 |

### REQ-GEN-033 island prefab 检测与移除

| 项 | 内容 |
|---|---|
| 行为 | 遍历全部 prefabs：若其**所有**节点都满足 `(forwardItemUid===prefab.uid && 无 backward item)` 或 `(backwardItemUid===prefab.uid && 无 forward item)` → 判定 island。island prefab：从 prefabs/nodes/nodesBySector 删除；若为 company prefab（companiesByPrefabItemId 命中）加入 islandCompanyPrefabs；若在 prefabsWithFacilities 中 → 移入 islandFacilityPrefabs 并从设施集合删除 |
| 输入/输出 | prefabs/nodes/nodesBySector/prefabsWithFacilities + 两个 island 集合 |
| 公式/常量 | 判定条件为“每个节点都只指向该 prefab 且另一方向无 item”；日志 `island company prefabs N`、`island facility prefabs N`、`connected facility prefabs N` |
| 边界/错误 | 节点缺失（prefab.nodeUids 引用不存在的 node）→ assert 抛错；island prefab 的节点从 nodes 删除后后续不可引用 |
| 样例 | 单节点 prefab，节点 forwardItemUid=prefab.uid、backward=0 → island；含一个节点连道路的 prefab → 不是 island |
| 验收 | WP5T/graph-synthetic.test.ts::island facilities and prefab connectivity（3 例，含 island company throw、containing prefab） |
| 依据 | GR/graph.ts:226-286 |

### REQ-GEN-034 邻接计算公共逻辑（Neighbor 字段）

| 项 | 内容 |
|---|---|
| 行为 | `getNeighborsInDirection(originNode, direction, context)`：① 取 item id=`direction==='forward'?forwardItemUid:backwardItemUid`；② `getItem(id)=roads.get(id) ?? prefabs.get(id) ?? companies.get(id)`；不存在 → 返回 []（无错误）；③ 按 item.type 分派（road/prefab/company，见 REQ-GEN-035..037）；④ 每条边由 `toNeighbor(nextNode, options)` 生成：distance=options.distance ?? 欧氏距离；direction=options.direction ?? 当前 direction；speedClass 由 `roadQuadTree.find(nextNode.x,nextNode.y)` 命中的最近 roadLookToken 经 `getLaneSpeedClass(look)` 得到；nextCountry=countriesById.get(dir==='forward'?nextNode.backwardCountryId:nextNode.forwardCountryId) ?? countriesById.get(1)（**固定回退 country id 1**，ATS=California、ETS2=Austria）；speedMph=(truckSpeedLimits[speedClass]?.limit ?? truckSpeedLimits.localRoad?.limit ?? 30) × (map==='usa'?1:0.6213712)；duration=distance/(speedMph×0.44704)（**P1 口径 real second**；distance 为 game unit 数值直接代入，未做 map metre 换算，见 §1.2）；isOneLaneRoad 可选；dlcGuard=最近 dlcGuard 点 |
| 输入/输出 | 节点+方向 → Neighbor[] |
| 公式/常量 | 速度换算：1 mph=0.44704 m/s；ETS2 速度表以 mph 表示而游戏值按 km/h → 乘 0.6213712（mph←km/h）；默认限速 30；`createNeighbor(from,to,direction,getDlcGuard)` 使用固定 30 mph 计算 duration（hack 边用）；duration 公式中 distance 为 **game unit** 数值（P1 口径，未做 map metre 换算） |
| 边界/错误 | item id=0 或未知 → 空边（节点可能因此不在 graph 中）；最近 road 不存在 → `roadQuadTree.find` 为 undefined → assert 抛错（防御失败） |
| 样例 | 1000 game unit 道路、speedClass local(=limit 未配置) → speedMph=30、duration≈74.6s（P1 公式：1000/(30×0.44704)；P1 **不**按 map metre≈19,647 m 计算物理时长）；USA 与 ETS2 路面 mph 转换不同 |
| 验收 | WP5T/graph-synthetic.test.ts::speed limits and parking fallbacks（localRoad 回退）；graph-real 真实数据；graph/tests/graph.test.ts 断言 direction/距离 |
| 依据 | GR/graph.ts:110-112,1157-1216,1443-1458,1604-1610；LM/roads.ts:55-96 |

### REQ-GEN-035 道路边（Road neighbors）

| 项 | 内容 |
|---|---|
| 行为 | item 为 Road 时：`originNodeId = direction==='forward' ? startNodeUid : endNodeUid`，`destNodeId` 取另一端；**若 originNodeId!==originNode.uid → `inconsistentRoadLinks++` 并返回 []**（跳过该边，不中断整图）；取 roadLook；`lanesInDirection = direction==='forward' ? lanesRight.length : lanesLeft.length`；为 0 → 无该方向边；否则生成单条 Neighbor：nextNode=nodes.get(destNodeId)，distance=road.length，isOneLaneRoad=(lanesInDirection===1 ? true : undefined) |
| 输入/输出 | 节点+方向+road/roadLook/nodes → Neighbor[]（0 或 1 条） |
| 公式/常量 | 车道方向语义：forward 用 right lanes，backward 用 left lanes（道路数据中 lanesRight 是沿 road 起点→终点方向的右侧车道？按实现：forward 对应 lanesRight；测试以此为准）；distance=road.length（**game unit**，不是坐标距离） |
| 边界/错误 | 道路起终点与节点不一致 → 计数跳过（REQ-GEN-043）；dest 节点缺失 → assert 抛错；roadLook 缺失 → assert 抛错 |
| 样例 | one-way look（leftLanes=[],rightLanes=['local']）→ A→B forward 有边、backward 无边；two-way → 双向 |
| 验收 | WP5T/graph-synthetic.test.ts；graph/tests/graph.test.ts（one-way/two-way）；graph-real |
| 依据 | GR/graph.ts:1218-1249 |

### REQ-GEN-036 prefab 边（Prefab neighbors）

| 项 | 内容 |
|---|---|
| 行为 | item 为 Prefab 时：① 若该 prefab 是某 company 的 prefab（companiesByPrefabItemId 命中）：若 `(direction==='forward' && originNode.backwardItemUid===0n) || (direction==='backward' && originNode.forwardItemUid===0n)` → 无边；否则添加一条到 company.nodeUid 的边（距离=欧氏）；② 否则取 `ctx.prefabLanes.get(token)`（= calculateLaneInfo(desc)），`createConnectionsMap(laneInfo, prefab, nodes)`：`targetNodes = rotateRight(prefab.nodeUids, prefab.originNodeIndex)`；对每个 desc 节点下标 idx 的每条 lane branch：nextNode=targetNodes[branch.targetNodeIndex]，distance=branch.curvePoints 逐点欧氏长度之和（**game unit**）；同一 origin 的列表按 distance 升序、同一 nextNode 只保留最短；③ `connectionNodes.get(originNode)` 为 undefined（originNode 不是该 prefab 节点之一）→ 无边；为空数组 → 无边；否则为每个 connection 生成 Neighbor（distance=curve 长度，game unit），**direction 规则**：若 `getNeighborItemId(originNode)===getNeighborItemId(nextNode)` 则取反（forward↔backward），否则保持 direction |
| 输入/输出 | 节点+方向+prefab/desc/nodes → Neighbor[] |
| 公式/常量 | `rotateRight(arr, originNodeIndex)` = 以 originNodeIndex 为起点旋转；lane branch 的 targetNodeIndex 是 desc.nodes 下标；direction 取反规则依据节点各自 forward/backward item 相同（同一 item 两端口） |
| 边界/错误 | prefab token 无 desc → 预处理已删除该 prefab（不会到达）；laneInfo.size===0 → assert；targetNodes[idx] 缺失 → assert |
| 样例 | T 型 prefab：节点 A 的 lane 到达 B/C；A 到 B 的曲线长度作为 distance（game unit）；若 A 与 B 都通过同一 item 端口相连则 direction 取反 |
| 验收 | WP5T/graph-synthetic.test.ts::returns no prefab edges for prefab nodes without lane connections（connectionNodes 缺失分支）；graph/tests/graph.test.ts 三个用例（company/road prefab）；graph-real |
| 依据 | GR/graph.ts:1250-1322,1368-1421 |

### REQ-GEN-037 company item 边

| 项 | 内容 |
|---|---|
| 行为 | item 为 CompanyItem 时（direction 断言必须 forward）：取其 prefab（context.prefabs.get(prefabUid)）；prefab 不存在（已被 island 移除）→ 返回 []（后续 island company hack 补边）；否则 `prefabNodes = prefab.nodeUids → nodes` 过滤掉 `(forwardItemUid===prefab.uid && backwardItemUid===0n)` 的节点（公司入口节点）后，为每个节点生成两条 Neighbor：`{direction:forward}` 与 `{direction:'backward'}` |
| 输入/输出 | company item → Neighbor[2×N] |
| 公式/常量 | 过滤条件同上：排除只为该 prefab 入口且无反向 item 的节点 |
| 边界/错误 | prefab 不存在 → 空边（不抛错，注释说明 island hack 会补）；节点缺失 → assert |
| 样例 | company 节点 + 2 个 prefab 节点 → 4 条边（每个节点 forward/backward 各一） |
| 验收 | graph/tests/graph.test.ts company 用例；graph-real；WP5T/graph-synthetic island company |
| 依据 | GR/graph.ts:1323-1362 |

### REQ-GEN-038 hack：dead-end 双向补齐

| 项 | 内容 |
|---|---|
| 行为 | 建图后遍历图节点：若 `!forwardItem && edges.forward.length===0 && edges.backward.length>0` → 对每条 backward 边 e，若 e 的目标节点（存在且在图）自身 forward/backward 中存在回指当前节点的边，则把同一条边（引用同一对象）追加到 forward；对称地 `!backwardItem && backward.length===0 && forward.length>0` → 追加到 backward；计数 `fudged`，日志 `N hacky dead-end edges added` |
| 输入/输出 | graph 原地修改 |
| 公式/常量 | “ded-end 节点”定义：某方向没有 item 且该方向无边；只有当邻居有反向回边时才 fudge（避免单向假边） |
| 边界/错误 | 邻居不在 graph → 跳过该边；不修改 distance/direction 字段（direction 保留邻居原值）；distance 为 game unit |
| 样例 | 节点 N 无 forwardItem、只有 backward→M，且 M 有边回 N → N.forward 增加一条指向 M 的边（direction=M 方向值） |
| 验收 | graph/tests/graph.test.ts node-5 死端用例（fudged 边断言）；graph-real |
| 依据 | GR/graph.ts:336-390 |

### REQ-GEN-039 hack：island company 连最近节点

| 项 | 内容 |
|---|---|
| 行为 | 对每个 islandCompanyPrefabs：取 company（companiesByPrefabItemId，必存在）与 companyNode（nodes，必存在）；断言 companyNode 不在图中；`nodesInSectorRange = getObjectsInSectorRange(companyNode, nodesBySector)`（3×3 扇区）；`closest` = 按距离升序的第一个非自身节点；无 closest → `logger.error('no eligible nodes for', token, cityToken)` 并 `throw new Error()`；`closestInGraph` = 同列表中首个在图中的非自身节点；若 closestInGraph 存在且与 closest 不同 → warn 并使用 closestInGraph；断言 closest 在图；graphDebug 记录两条 detail 线（`island:company-to-closest`、`island:closest-to-company`）；建立双向 hack 边：companyNode.forward 两条（forward+backward direction）到 closest；closest.forward/backward 各追加两条到 companyNode；companyNode.backward=[] |
| 输入/输出 | graph 原地修改 + graphDebug |
| 公式/常量 | 扇区范围 3×3、扇区尺寸 4000 game unit；距离=欧氏（game unit）；日志 `N hacky company edges added` |
| 边界/错误 | 无候选节点/数据不一致 → throw（exit 1）；closest 不在 graph 且无替代 → assert 抛错 |
| 样例 | 远处孤岛公司节点 → 连接到最近 3×3 扇区节点；若最近节点不在图，改用最近在图的节点并 warn |
| 验收 | WP5T/graph-synthetic.test.ts::throws when an island company prefab has no eligible nearby nodes |
| 依据 | GR/graph.ts:392-472 |

### REQ-GEN-040 hack：Lamar, CO 出口边

| 项 | 内容 |
|---|---|
| 行为 | 仅当 `map==='usa' && graph.has(0x3301e888d4055f5en)`：向该节点的 forward 追加固定边 `{nodeUid:0x3301e888b6855e83n, distance:32, duration:calculateDurationSeconds(30,32), direction:'forward', dlcGuard:13}`（Colorado） |
| 输入/输出 | graph 原地修改 |
| 公式/常量 | 节点 uid 常量、distance=32 **game unit**、duration=32/(30×0.44704)≈2.386 s（P1 公式口径；**非**物理秒/map metre 时长）、dlcGuard=13 |
| 边界/错误 | 节点不存在 → 不执行；与普通边不同，不检查目标节点是否存在/在图 |
| 样例 | 含该 uid 节点的 usa 图 → forward 末尾多一条固定边 |
| 验收 | WP5T/graph-synthetic.test.ts::adds the Lamar, CO company exit edge |
| 依据 | GR/graph.ts:474-489 |

### REQ-GEN-041 ferry 图边（USA）

| 项 | 内容 |
|---|---|
| 行为 | 遍历 ferries（Map 顺序）：`ferryNode=nodes.get(ferry.nodeUid)`；断言 ferry.prefabUid!=null；ferryPrefab=prefabs.get(ferry.prefabUid)；`prefabNodesInGraph=ferryPrefab.nodeUids.filter(graph.has)`；usa：断言其长度===1；ferryEntrance=该节点；ferryExit = prefab 节点中 `backwardItemUid===0n` 的节点按与 ferryNode 距离升序取第一个（不存在 → assert throw）；断言 ferryEntrance!==ferryExit；usa 断言 graph 中无 ferryExit，创建空图节点；给 entrance.forward/backward 各加一条到 ferryExit 的边（direction forward）；exit.forward 加一条到 ferryNode、ferryGraphNode.forward/backward 各加一条到 ferryExit；对每个 connection：ferryGraphNode.forward 追加到 connection.nodeUid 的边，distance=connection.distance*100，isFerry:true，duration 用 30mph 计算；ferry 节点用 putIfAbsent 创建（可能已存在） |
| 输入/输出 | graph 原地修改 |
| 公式/常量 | connection.distance 为 P1 输入数值（REQ-MAP-017 记 game unit）；graph 距离=`connection.distance×100`（**game unit**，P1 约定；含义待 P5 校准，不写成米）；ferry 边 duration=createNeighbor 默认 30mph（P1 公式口径）；UK/线路几何不在 graph 中（仅距离/时间） |
| 边界/错误 | 缺 prefab/节点/出口 → assert throw（exit 1）；usa 若 ferryExit 已在图中 → assert throw；一个 ferry 的 connections 可为空（则只有到出口的边） |
| 样例 | ferry 节点 F、prefab 入口 E、出口 X、连接目标 G → 边 F↔E?（entrance E→X）、X→F、F→G(isFerry) |
| 验收 | WP5T/graph-synthetic.test.ts::generateGraph: ferries（usa fresh/existing） |
| 依据 | GR/graph.ts:987-1151 |

### REQ-GEN-042 ferry 图边（ETS2 与 fallback）

| 项 | 内容 |
|---|---|
| 行为 | europe：ferryExit 候选 = prefab 节点中 `backwardItemUid===0n && !graph.has(uid)` 按距离升序；若空 → fallback：取全部 prefab 节点按距离升序，断言非空，取第一个作为 exit，并把 `{name,hasBackwardItem,inGraph,distance:round(distance(node,ferryNode))}`（distance 为 game unit） 记录到 ferryExitFallbacks；ferryEntrance = prefab 节点中 `uid!==exit.uid && prefabNodesInGraph.includes(uid)` 按与 ferryNode **距离降序**取第一个（不存在 → assert）；exit 图节点用 putIfAbsent（可能已存在）；其余边同 usa；若 ferryExitFallbacks 非空 → warn `fallback ferryExits N / M` + 明细 |
| 输入/输出 | graph 原地修改 + 日志 |
| 公式/常量 | entrance 取“最远”的图中节点（降序）— 与 usa 的“唯一入口”不同；fallback 记录距离四舍五入 |
| 边界/错误 | 候选全空/入口不存在 → assert throw；exit 已在图 → putIfAbsent 复用现有节点 |
| 样例 | europe ferry 无符合约束的 exit → 选最近 prefab 节点并 warn 记录 1/1 |
| 验收 | WP5T/graph-synthetic.test.ts::generateGraph: ferries（europe fallback） |
| 依据 | GR/graph.ts:1030-1097,1141-1150 |

### REQ-GEN-043 inconsistentRoadLinks 计数与 graphWarnings

| 项 | 内容 |
|---|---|
| 行为 | 模块级计数器 `inconsistentRoadLinks`：道路边的 originNodeId 与 originNode.uid 不一致时 +1 并跳过该边；`graphWarnings()` 返回 `{inconsistentRoadLinks}`；graph 命令读取该值并在 >0 时 warn `skipped N road links whose nodes and roads disagree (missing DLC / map mods)`。计数器**跨调用累积、不重置**（同一进程多次 generateGraph 会累加） |
| 输入/输出 | 全局状态；graph 命令日志 |
| 公式/常量 | 该计数用于真实安装缺 DLC/地图 mod 数据的降级（不失败） |
| 边界/错误 | 计数不影响 graph 结果正确性；进程内多次调用累加属实现细节（P3 应定义为“每次 generateGraph 独立计数”还是保持累积需评审——见 REQ-GEN-OPEN-03） |
| 样例 | 道路 uid=10 start=2 但节点 1 forwardItem=10 → 计数+1，该方向无边 |
| 验收 | WP5T/commands-map-graph.test.ts::graph command > warns about inconsistent road links |
| 依据 | GR/graph.ts:1153-1155,1225-1231；CMD/graph.ts:79-83 |

### REQ-GEN-044 serviceAreas：connected facility prefabs

| 项 | 内容 |
|---|---|
| 行为 | `knownGraphNodes=graph.keys()`；对 prefabsWithFacilities 中每个 prefab：`getPrefabFacilitiesEntry(prefab,{prefabDescriptions,nodes,knownGraphNodes})` → `pfns=nodeUids.filter(knownGraphNodes.has).map(nodes.get)`（断言非空）；`tx(p)=toMapPosition(p,prefab,desc,nodes)`；`{facilityPoints,facilities}=getFacilitiesAndPoints(desc,tx)`（spawnPoints∈FacilitySpawnPointTypes → toFacilityIcon + 点；triggerPoints action==='hud_parking' → 'parking_ico' + 点）；`closestPfnUid = pfns 按 min(distance(facilityPoints,pfn)) 升序第一个（game unit）`；断言 `!facilityNodes.has(key)`；写入 `facilityNodes.set(key,{facilities,itemUid:prefab.uid,itemType:ItemType.Prefab,description:toServiceAreaDescription(desc)})` |
| 输入/输出 | graph+prefabs/desc → facilityNodes Map<bigint,ServiceArea> |
| 公式/常量 | `toFacilityIcon`：3→gas_ico、4→service_ico、6→weight_station_ico、7→truck_dealer_ico?（实际映射见 LM/constants.ts:515-535：GasPos→gas_ico、ServicePos→service_ico、WeightStationPos→weight_station_ico、TruckDealerPos→dealer_ico、BuyPos→garage_large_ico、RecruitmentPos→recruitment_ico）；`toServiceAreaDescription` 映射表：gallon→'Gallon Oil'、_hearts_→'Phoenix'、chemron→'Aron'、vortex→'Vortex'、wp→'WP'、gp→'NAF'、greenpetrol→'GreenPetrol'、fusion→'Fusion'、driver→'Driverse'、driving→'Haulett'；含 /truck_dealer/ → toDealerLabel(path)；否则 '' |
| 边界/错误 | pfns 为空 → assert throw；重复 key → assert（connected 阶段不应重复）；facilityPoints 为空时 `Math.min(...[])=Infinity`，排序仍稳定（取首个 pfn） |
| 样例 | desc spawnPoints=[{type:3}] + path prefab/gas/chemron → facilities={'gas_ico'}，description='Aron' |
| 验收 | WP5T/graph-synthetic.test.ts::generateGraph: facility prefabs（description 断言） |
| 依据 | GR/graph.ts:504-563,1489-1592；LM/constants.ts:515-535；LM/labels.ts:1-38 |

### REQ-GEN-045 island facility 归属 containing prefab

| 项 | 内容 |
|---|---|
| 行为 | `areafulPrefabsBySector`：对每个 prefab，desc.mapPoints 中 type==='polygon' 的点经 toMapPosition 求 extent（mbr），按 prefab 所在扇区入桶；`mapAreasBySector` 同理对 mapAreas（mbr=getExtent(nodeUids→nodes)）。对 islandFacilityPrefabs 每个 islandPrefab：取 3×3 扇区的 areaful prefabs，排除自身；`ipfns = islandPrefab.nodeUids.map(id => _nodes.get(id))`（用原始 nodes，因为 island 节点已从 nodes 删除）；containingPrefab = 第一个其 mbr **包含任一 ipfn** 的 prefab；无 → continue（留给 map area 阶段）；`cpns = containingPrefab.nodeUids.map(nodes.get)`；断言 cpns 中至少一个在图；usa：断言 containingPrefab 之前未包含其它 island（`containingPrefab cannot contain more than 1 island prefab`）；europe：已包含则 warn `containing prefab <uid> already contains an island`；记录 containingPrefabs；`getPrefabFacilitiesEntry(containingPrefab)`：若 facilityNodes 已有该 key → 断言 itemUid 与 facilities 集合相等后 warn `encountered a benign duplicate key` 并 continue；否则 facilityNodes.set(key,{...value, facilities: value.facilities ∪ getFacilities(islandDesc), description: value.description!=='' ? value.description : toServiceAreaDescription(islandDesc)})；从 islandFacilityPrefabs 删除并 info `islandPrefab <token> contained by <token>` |
| 输入/输出 | facilityNodes 增补；islandFacilityPrefabs 减少；containingPrefabs 集合 |
| 公式/常量 | containing 判定用 mbr 包含（含边界）；`contains(extent,pos)` 公式 `minX<=x<=maxX && minY<=y<=maxY`；duplicate 判定条件 |
| 边界/错误 | usa 一个 containing prefab 含 2 个 island → assert throw；cpns 全不在图 → assert throw；数据缺 desc → assert |
| 样例 | 大 prefab 多边形 mbr 覆盖小 island 节点 → island 设施合并进大 prefab 的 serviceArea；非设施 containing prefab（description 非空）→ 描述取自身 |
| 验收 | WP5T/graph-synthetic.test.ts::generateGraph: island facilities and prefab connectivity（含 USA duplicate / ETS2 duplicate warning） |
| 依据 | GR/graph.ts:565-665 |

### REQ-GEN-046 island facility 归属 map area

| 项 | 内容 |
|---|---|
| 行为 | 对仍未被 containing prefab 收编的 islandFacilityPrefabs：取 3×3 扇区 mapAreas，筛 mbr 包含任一 island 节点的，按 mbr 面积**降序**取第一个 containingMapArea；无 → continue（后续日志只统计 islandAreas）；`containedNodes = 3×3 扇区 nodes 中 graph.has 且 mbr 包含的节点`；若为空 → `putIfAbsent(containingMapArea.mapArea, [], islandAreas).push(islandPrefab)`，删除 islandFacilityPrefabs，continue；否则：desc=island prefab desc；`tx`；`{facilityPoints,facilities}`；closestContainedNodeUid = 按 `min(distance(facilityPoints, node))` 升序第一个；在 facilityNodes 中找/建 key=closestContainedNodeUid 的 ServiceArea（itemType=ItemType.MapArea，itemUid=mapArea.uid，description=toServiceAreaDescription(islandDesc)），并把 islandFacilities 并入 facilities；删除 island；最后 `facilityNodesByMapArea = facilityNodes 中 itemType===MapArea 的 Map<itemUid,ServiceArea>`；若 islandAreas.size>0 仅日志（TODO 未处理） |
| 输入/输出 | facilityNodes 增补；islandAreas 记录 |
| 公式/常量 | mbr 面积单位 game unit²（仅排序、不输出）；mbr 排序用 `largestFirstComparator` = 面积降序；facility distance 取最小（game unit）；日志格式 `checking N island prefab-containing map areas for nearest node`（未实际处理） |
| 边界/错误 | map area 含 island 但无可达节点 → 记录 islandAreas（不抛错）；缺 desc/节点 → assert |
| 样例 | 停车 islands（prefab）落在导航 mapArea 内且 area 内有图节点 → 生成 MapArea serviceArea 并合并设施 |
| 验收 | graph-real（全图真实数据覆盖此路径）；合成测试覆盖 less（`generateGraph: special cases > handles parking POIs contained in prefabs and map areas` 为早期用例，现以真实数据为准） |
| 依据 | GR/graph.ts:666-750 |

### REQ-GEN-047 停车 POI 关联（hud_parking / mapArea / uncontained）

| 项 | 内容 |
|---|---|
| 行为 | 遍历 pois：仅 `type==='facility' && icon==='parking_ico'` 且 `fromItemType ∈ {'trigger','mapOverlay'}`；① 若 3×3 扇区 areaful prefabs 中某 mbr 包含该 poi：取 desc，若 desc.triggerPoints 有 action==='hud_parking' → `ignoredCount++`，否则 `inPrefab++`，continue；② 否则 3×3 扇区 mapAreas 中 mbr 包含的 area：`inArea++`；若 facilityNodesByMapArea 有该 mapArea.uid → 把 'parking_ico' 加入其 facilities，否则 `inUnknownArea++`；continue；③ 否则 `uncontainedParking.push(poi)`。结尾 info `inPrefab,inArea,ignoredCount,inUnknownArea,'prefab, area, ignored, unknown area'`；warn `uncontained parking N`；若非零，对前 5 个用 map 对应投影 project([x,y]).reverse()（[lat,lng]）`toFixed(3)` 以 `/` 连接后 `console.log(coord, poi)` |
| 输入/输出 | facilityNodes 修改；日志；无文件 |
| 公式/常量 | 前 5 限制 `Math.min(5, len)`；坐标打印顺序 lat/lng |
| 边界/错误 | poi 落在多个 prefab 时取第一个命中；无地图区域时全部计入 uncontained；不影响退出码 |
| 样例 | 落在含 hud_parking 的 prefab 内 → ignoredCount++；落在 mapArea 但无 facilityNodes 记录 → inUnknownArea++ |
| 验收 | WP5T/graph-synthetic.test.ts::records uncontained parking POIs / speed limits and parking fallbacks（ETS2 投影）；graph-real 全图 |
| 依据 | GR/graph.ts:760-854 |

### REQ-GEN-048 图检查与 unreachable facility debug

| 项 | 内容 |
|---|---|
| 行为 | `nodesWithEdgesTo` = 所有邻居 nodeUid 集合；遍历 graph：若节点 forward+backward 均为空 → warn `no edge _from_`（防御，正常不可达）；若不在 nodesWithEdgesTo → 计入 nodesWithoutEdgesTo（不逐条 warn），最后 warn `no edges to N nodes`；对每个 facilityNodes key：断言 graph 有该节点；断言其 forward/backward 至少一条；若该节点不在 nodesWithEdgesTo → 加入 unreachableFacilityNodes 并 push debug point `{tag:'facility:unreachable', debugType:'overview'}`；warn `no edges to N facility nodes`；未知边检查：遍历所有邻居，若 graph 无目标节点 → push debug lineString `{tag:'edge:unknown-node', color:'#f00', unknownNodeUid}` 并计入 unknownEdges；否则 push debug line `{color: 双向可达?'#0c08':'#ca08'}`；最后为每个 graph 节点 push detail point `{tag:'graphNode', id:hex}`；若 unknownEdges>0 warn |
| 输入/输出 | graphDebug features + 日志 |
| 公式/常量 | 双向判定：目标节点的 forward+backward 中存在指回当前节点的边 → '#0c08'（两向），否则 '#ca08'（单向）；颜色字符串大小写固定 |
| 边界/错误 | graph 节点缺 nodes 条目 → assert 抛错；debug features 数量与 graph 规模相关（全图 ~275k） |
| 样例 | 全量真实图：unknown edges 700 个，facility unreachable 6 个 → debug features 含对应 tag |
| 验收 | WP5T/graph-real.test.ts（断言存在 `facility:unreachable` 或 `edge:unknown-node` debug 特征） |
| 依据 | GR/graph.ts:856-975 |

### REQ-GEN-049 graphDebug schema

| 项 | 内容 |
|---|---|
| 行为 | graphDebug 为 FeatureCollection（Mutation：features 逐个 normalize 到 4 位小数）；feature 类型/属性：detail/overview LineString `{tag:'gNID:Prefab:CompanyItem'|'gNID:Prefab:Connection'|'gNID:Company:PrefabNode'|'island:company-to-closest'|'island:closest-to-company'（均 detail，附 from/to hex）}`；overview LineString `{tag:'edge:unknown-node', color:'#f00', unknownNodeUid:hex}`、普通边 `{color:'#0c08'|'#ca08', debugType:'overview'}`；detail Point `{tag:'graphNode', id:hex, debugType:'detail'}`、overview Point `{tag:'facility:unreachable', debugType:'overview'}`；所有 debug feature 均带 `debugType: 'overview'|'detail'` 供 graph 命令过滤 |
| 输入/输出 | graphDebug；graph 命令可写 graph-debug.geojson |
| 公式/常量 | 坐标 normalize 4 位；id/from/to 均为小写 hex |
| 边界/错误 | 空图 → 空 FeatureCollection |
| 样例 | graph 命令 `--debugType detail` 输出仅含 detail features |
| 验收 | WP5T/commands-map-graph.test.ts::graph command > writes debug GeoJSON；WP5T/graph-real.test.ts（tag 断言） |
| 依据 | GR/graph.ts:114,437-461,1264-1271,1301-1308,1348-1357,856-975 |

### REQ-GEN-050 graph 输出不变量

| 项 | 内容 |
|---|---|
| 行为 | `{graph, serviceAreas}`：graph 仅含“至少一条 forward/backward 边”的节点；边目标节点**不一定**在 graph 中（unknown-node 情况）→ 消费方需容忍；serviceAreas key 为一个 prefab 节点 uid（或 mapArea 的最近节点 uid），value.itemType ∈ {Prefab, MapArea}；同一 key 唯一；所有坐标/distance 为 **game unit**、duration 为 real second（P1 公式口径，§1.2）；写盘时 distance 2 位小数 |
| 输入/输出 | 内存 GraphData → 文件 |
| 公式/常量 | 不变量：`graph.size>=0`；`serviceAreas` 可空；无自环保证？（ferry/portal 可能产生同节点边，允许） |
| 边界/错误 | 写盘失败 → exit 1；NaN distance 不允许 |
| 样例 | 真实 ATS 全图：graph ~66,656 节点、serviceAreas ~571 |
| 验收 | WP5T/graph-real.test.ts（规模/结构断言）；MAP REQ-MAP-016..018 |
| 依据 | GR/graph.ts:980-985；MAP §3 |

### REQ-GEN-051 check-graph（`--check`）行为

| 项 | 内容 |
|---|---|
| 行为 | `checkGraph(graph, tsMapData)`：① `allCompanies` = companies 中 `cities.has(cityToken) && prefabs.has(prefabUid)` 的公司；`originCompany` = 随机（`Math.floor(Math.random()*len)`）选一个；② `logger.start('checking', allCompanies.length*2, 'routes against <token>.<cityToken>')`；③ 用 Tinypool worker（`find-route-worker-wrapper.js`，workerData 含 routeContext={graph,nodeLUT:nodes,enabledDlcGuards:toAtsDlcGuards(AtsSelectableDlcs)|toEts2DlcGuards(Ets2SelectableDlcs),map}）为每对公司双向（origin→c, c→origin）执行路由 `{startNodeUid,endNodeUid}`；④ 结果 `success===false` 时记录 `{numIters,start:{company,nodeUid,latLng},end:...}`；⑤ 进度条 `[{bar}] | {start} => {end}`；⑥ 完成后 destroy pool，info `N routes checked in Xs`，warn `N unrouteable trips` + 列表；不写文件；失败路由不影响退出码（除非抛错） |
| 输入/输出 | graph+mapData → 日志/进度条；无文件 |
| 公式/常量 | latLng 格式 `/<lat>/<lng>`，经纬度 toFixed(3)（投影：usa=fromAtsCoordsToWgs84，europe=fromEts2CoordsToWgs84）；公司标识 `<token>.<cityToken>`；路由迭代上限/算法由 worker 实现（`GR/find-route-worker.ts`，不在 coverage-scope 但属行为一部分：调用 `LM/routing.findRoute`，返回 `{success,numIters}`） |
| 边界/错误 | 无 eligible 公司 → originCompany=undefined → toString 崩溃（防御缺失，P3 需定义：空集合应跳过检查）；worker 抛错 → Promise.all reject → exit 1 |
| 样例 | 2 家合格公司 → 4 次路由；1 次失败 → warn 列表 1 条 |
| 验收 | WP5T/graph-support.test.ts::checkGraph（2 例，mock Tinypool/cli-progress） |
| 依据 | GR/check-graph.ts:1-131；GR/find-route-worker.ts；LM/routing.ts |

### REQ-GEN-052 demo graph 输出（`--demo`）

| 项 | 内容 |
|---|---|
| 行为 | `toDemoGraph(graph, tsMapData)` → `{demoGraph, demoNodes, demoCompanies, demoCompanyDefs}`：① allNodeUids = graph 节点 ∪ 所有邻居 nodeUid；按集合迭代顺序重映射为 base36 短 id（'0','1',...）；② demoGraph = graph 每个节点的 `[base36id, {f?:DemoNeighbor[], b?:DemoNeighbor[]}]`（空数组→undefined 字段）；DemoNeighbor=`{n:base36 nodeUid, l:Math.round(distance)（game unit）, m:Number(duration.toFixed(1))（real second，P1 口径）, o?:isOneLaneRoad, d:direction[0] as 'f'|'b', g:dlcGuard}`；③ demoNodes=`[base36id,[lng,lat]]`，坐标 fromAtsCoordsToWgs84 后 toFixed(3) 转 Number；④ eligibleCompanies = companies 中 nodeUid∈allNodeUids；demoCompanies=`[{n:base36 nodeUid,t:token,c:cityToken}]`；⑤ demoCompanyDefs：`companyDefsByCargoIn` 由 eligibleCompanies 的 companyDef.cargoInTokens 建立；输出 `[{t:token,d:[可送达公司 def token...]}]`（对每个 companyDef，其 cargoOutTokens 逐个查 companyDefsByCargoIn 并去重展平） |
| 输入/输出 | graph+mapData → DemoRoutesData（JSON 序列化写 `<map>-graph-demo.json`） |
| 公式/常量 | base36 id；距离 `Math.round`；时长 1 位小数；direction 取首字符；`l/m/o/d/g` 短键为 demo app 契约（REQ-MAP 未覆盖，本域权威） |
| 边界/错误 | node/company/def 缺失 → assert 抛错；无 eligible company → 空数组 |
| 样例 | 2 节点图 → demoGraph 2 项、demoNodes 2 项；co_a cargoOut 指向 cargoIn 含该 cargo 的 co_b → d=['co_b'] |
| 验收 | WP5T/graph-support.test.ts::toDemoGraph（3 例） |
| 依据 | GR/demo-graph.ts:1-126；CMD/graph.ts:96-103 |

## 7. GeoJSON 地图转换算法规格（`convertToMapGeoJson`）

> 函数签名：`convertToMapGeoJson(tsMapData: GeoJsonMappedData, options:{includeDebug:boolean, skipCoalescing:boolean}): FeatureCollection`。Feature schema 权威见 MAP §3.3 / REQ-MAP-003..015；本节定义生成算法、常量与顺序。**所有坐标在返回前经 `createNormalizeFeature(map)`（无小数位截断，全精度 WGS84）**。

### REQ-GEN-053 输入 key、DLC 索引与总体装配顺序

| 项 | 内容 |
|---|---|
| 行为 | 输入 keys = `geoJsonMapDataKeys = [...dlcGuardMapDataKeys(nodes,roads,prefabs,cutscenes,pois), nodes, roads, ferries, prefabs, signs, mapAreas, dividers, pois, cities, countries, roadLooks, prefabDescriptions, signDescriptions]`。步骤：① `buildDlcGuardSpatialIndex(tsMapData)`（REQ-GEN-100）；② prefabNodeUids = 所有 prefab.nodeUids 的并集（断言每个 nodeUid 在 nodes 中）；③ 生成 mapAreas、ferries、dividers、roads（同时构建 prefab 邻接 quadtree：contextTree/roadQuadTree/vjunctionQuadTree）、prefabs（含 refine）、cities、countries、pois、traffic、exits、可选 debug；④ 最终 features 顺序固定：`debugCityAreaFeatures, mapAreaFeatures, prefabFeatures, processedRoadFeatures, cityFeatures, countryFeatures, poiFeatures(withDlcGuard), trafficFeatures, exitFeatures(withDlcGuard), debugNodeFeatures, ferryFeatures`（注意：dividerFeatures 被注释、**不输出**）；⑤ 每个 feature 经 normalize；返回 `{type:'FeatureCollection',features}` |
| 输入/输出 | MappedData → FeatureCollection |
| 公式/常量 | feature 顺序是**输出契约**（影响 geojson 文件 diff/瓦片）；divider 特征当前不在 features 列表（死代码级注释 `//...dividerFeatures`），但道路/其他算法仍会构建 dividers（用于道路几何的潜在分裂逻辑未启用） |
| 边界/错误 | prefab 引用缺失节点 → assert；road 引用缺失节点/roadLook → assert；town/城市缺 area → assert |
| 样例 | 空数据 → `{type:'FeatureCollection',features:[]}`；真实 Sacramento 2.5km 切片 → 数百特征且含 type road/prefab/city/country |
| 验收 | WP5T/geo-json-map-synthetic.test.ts::dlc guards and harmless data > handles empty map data；WP5T/geo-json-map-real.test.ts（真实数据） |
| 依据 | GJ/map.ts:81-170,546-674 |

### REQ-GEN-054 DLC guard 赋值（withDlcGuard）

| 项 | 内容 |
|---|---|
| 行为 | 仅对 poi 与 exit features 调用：若 `feature.properties` 已有 `dlcGuard != null` → 原样返回（即使与空间索引不一致也保留）；否则取 feature 坐标 `[x,y]`，`entry=dlcGuardSpatialIndex.findClosest(x,y)`；entry 为 undefined → 原样返回；否则写入 `properties.dlcGuard=entry.dlcGuard` |
| 输入/输出 | Point feature + PointRBush → 可能补 dlcGuard 的 feature |
| 公式/常量 | findClosest 为 rbush-knn 最近邻（无限半径）；索引为空返回 undefined |
| 边界/错误 | 索引为空/无最近点 → 不写字段（不抛错）；properties 冻结对象会抛错（实现应复制） |
| 样例 | facility poi（无 dlcGuard 字段）距最近道路节点 guard=5 → 输出 dlcGuard=5；已有 dlcGuard=3 的 landmark poi 保持 3 |
| 验收 | WP5T/geo-json-map-synthetic.test.ts::dlc guards and harmless data（3 例） |
| 依据 | GJ/map.ts:676-715 |

### REQ-GEN-055 mapArea feature

| 项 | 内容 |
|---|---|
| 行为 | 每个 mapArea：`points = nodeUids.map(nodes.get)`（断言存在）→ 追加首点闭合 → `polygon([points], {type:'mapArea', dlcGuard:area.dlcGuard, secret:!!area.secret, zIndex: area.drawOver?1:0, color: area.color})`；`id = area.uid.toString(16)` |
| 输入/输出 | MapArea → Polygon Feature |
| 公式/常量 | zIndex：drawOver→1 else 0；secret 缺省 false；color 为 MapAreaColor 数值 |
| 边界/错误 | nodeUids 为空 → polygon 坐标无效（GeoJSON 非法，但实现不校验）；节点缺失 → assert |
| 样例 | 矩形 4 节点 → 5 个坐标（首尾相同） |
| 验收 | WP5T/geo-json-map-synthetic.test.ts::adds dlcGuard to roads and map areas；MAP REQ-MAP-004 |
| 依据 | GJ/map.ts:156-158,1029-1049 |

### REQ-GEN-056 道路 feature（单车道）与属性

| 项 | 内容 |
|---|---|
| 行为 | 每条 road：起点/终点节点取 `startNode/endNode`，`points=toSplinePoints({position:[start.x,start.y],rotation:start.rotation},{...end})`；属性 `{...roadLookToProperties(roadLook,!!road.hidden,!!road.secret), lookToken:road.roadLookToken, dlcGuard:road.dlcGuard, startNodeUid:road.startNodeUid, endNodeUid:road.endNodeUid}`；id=road.uid 小写 hex；若 offset 为 0/undefined → 单条 LineString feature；否则双车道拆分（REQ-GEN-057） |
| 输入/输出 | Road+RoadLook+nodes → RoadFeature[] |
| 公式/常量 | `roadLookToProperties`：`{type:'road', roadType:getRoadType(look), leftLanes:look.lanesLeft.length, rightLanes:look.lanesRight.length, laneOffset:look.laneOffset, shoulderSpaceLeft:look.shoulderSpaceLeft, shoulderSpaceRight:look.shoulderSpaceRight, hidden, secret}` |
| 边界/错误 | 节点缺失 → Preconditions.checkExists 抛错；roadLook 缺失 → assert 抛错 |
| 样例 | 直路 look lanesLeft=['local'] lanesRight=['local'] → 一条 LineString，leftLanes=rightLanes=1，roadType='local' |
| 验收 | WP5T/geo-json-map-synthetic.test.ts::adds dlcGuard to roads and map areas；geo-json-map-real（真实道路） |
| 依据 | GJ/map.ts:260-321,1451-1574 |

### REQ-GEN-057 双车道拆分（offset 公式）

| 项 | 内容 |
|---|---|
| 行为 | `offset = (road.maybeDivided && roadLook.laneOffset) ? roadLook.laneOffset : roadLook.offset`；offset 非 0 时输出两条 LineString：`halfOffset = offset/2 + ((leftLanes+rightLanes)/4)*4.5`；`aLine = lineOffset(lineString(points), -halfOffset, {units:'degrees'})`、`bLine=lineOffset(...,+halfOffset,...)`；a 线属性 leftLanes=0，b 线属性 rightLanes=0（其余同原属性）；两条 id 相同（road.uid hex） |
| 输入/输出 | 道路 → 2 条 RoadFeature |
| 公式/常量 | 4.5 = 单车道宽度（**game unit**；≈88.4/88.6 map metre 东/北，见 §1.2）；单位 'degrees' 是既有实现（**注意：游戏坐标下用 degrees 单位有量纲 hack 成分，P3 必须照搬数值结果**）；符号：a=-halfOffset（右侧？按实现） |
| 边界/错误 | leftLanes+rightLanes 为 -1（auto）时公式仍按整数参与（如 (-2/4)*4.5=-2.25）；offset=0 不拆分 |
| 样例 | TWO-WAY 道路 offset=10，左右各 1 车道 → halfOffset=10/2+0.5*4.5=7.25 → 两条平行线各偏 ±7.25 |
| 验收 | WP5T/geo-json-map-prefabs.test.ts::dual carriageways（maybeDivided+laneOffset 分支）；geo-json-map-real |
| 依据 | GJ/map.ts:1507-1556 |

### REQ-GEN-058 road coalescing（道路合并）

| 项 | 内容 |
|---|---|
| 行为 | `skipCoalescing=false` 时对 roadFeatures（含 prefab road strings）合并：① `nudgeAdjacentEnds`：对 startNodeUid 分组的 heads、endNodeUid 分组的 tails，列表长度>=2 时：按 roadType 相同且端点距离<1（**game unit**）的两条路端点取中点后同时替换（每条 a 只配一次，visited 去重），计数并 info `N adjacent endpoints nudged`；② `getString`：按节点邻接把 roads 串成链——`getStringConnectingTo(road,'head')`：`headKey=startNodeUid`，在 tails[headKey] 中找 `distance(road.first, r.last)<2.5（game unit） && arePropsConnectable(road.props,r.props)` 的第一条且在 availableRoads 中 → 递归拼接；tail 方向对称（heads[endNodeUid]，条件 distance(r.first, road.last)<2.5）；每条路只能被用一次；③ 断言拼接覆盖所有输入 roadFeatures（长度与集合相等）；④ 合并算法：链内相邻路把前一条最后坐标与后一条首坐标取中点、去掉后一条首点后拼接；输出 feature 保留链首的 id/属性；日志 `features: post/pre (diff reduction)` 与 `points: N` |
| 输入/输出 | RoadFeature[] → 合并后的 RoadFeature[] |
| 公式/常量 | 邻居距离阈值 2.5、nudge 阈值 1（均为 **game unit**）；nudge 要求 roadType 相同；**可合并（arePropsConnectable）真值表**见 REQ-GEN-059 |
| 边界/错误 | 若某 feature 不可串（availableRoads 已删）→ getString 返回 []，随后断言 `flattened.length===roadFeatures.length` 失败 → throw（数据不变量违例）；nudge 找不到配对 → 跳过 |
| 样例 | 3 条 1→2→3 同属性道路 → 1 条 feature，坐标数=3 段点数-1；不同 roadType 不合并 |
| 验收 | WP5T/geo-json-map-prefabs.test.ts::road coalescing rules（hidden/同型/不同型）；WP5T/geo-json-map-real.test.ts（no-coalescing 对比） |
| 依据 | GJ/map.ts:538-544,862-1027 |

### REQ-GEN-059 arePropsConnectable 真值表

| 项 | 内容 |
|---|---|
| 行为 | 判定两条 RoadFeature 属性是否可连接（coalesce）：按顺序：① `a.dlcGuard !== b.dlcGuard` → false；② `a.secret !== b.secret` → false；③ `a.hidden && b.hidden` → true；④ `JSON.stringify(a)===JSON.stringify(b)` → true（legacy 检查）；⑤ `a.roadType !== b.roadType` → false；⑥ `a.hidden !== b.hidden` → false；⑦ 任一方 `leftLanes===-1 && rightLanes===-1` → true；⑧ 若 a 单侧为 0：`arLanes=a.leftLanes||a.rightLanes`，`|b.leftLanes-arLanes|<=1 || |b.rightLanes-arLanes|<=1` → true；⑨ 对 b 单侧为 0 同理；⑩ 否则 false |
| 输入/输出 | 两个属性对象 → boolean |
| 公式/常量 | 车道容差 ±1；-1/-1 表示“未知车道信息”可连；secret 必须相同；hidden 同真直接可连（渲染相同） |
| 边界/错误 | JSON 属性顺序会影响 ④（P3 需固定属性顺序）；任一属性缺失 undefined 按比较语义 |
| 样例 | dlcGuard 不同 → false；两 hidden 不同 roadType → true；单侧 0 vs 2 车道差 2 → false |
| 验收 | WP5T/geo-json-map-prefabs.test.ts::road coalescing rules（hidden 相同/不同、roadType 不同）；geo-json-map-real（通过 hidden/secret 真实数据间接覆盖） |
| 依据 | GJ/map.ts:1576-1635 |

### REQ-GEN-060 道路类型 getRoadType

| 项 | 内容 |
|---|---|
| 行为 | `lanes = lanesLeft.concat(lanesRight)`；空 → 'local'；含 'freeway' 或 'motorway' → 'freeway'；否则含 'divided' 或 'expressway' → 'divided'；否则含 local/no_vehicles/side_road/slow_road → 'local'；否则含 'tram' → 'tram'；否则含 'train' → 'train'；否则 'unknown'（优先级顺序固定） |
| 输入/输出 | RoadLook → RoadType |
| 公式/常量 | 字符串包含匹配（子串），优先级 freeway>divided>local>tram>train |
| 边界/错误 | lanes 为空数组 → local；未知 token → unknown |
| 样例 | lanesLeft=['local'] lanesRight=[] → 'local'；['freeway'] → 'freeway' |
| 验收 | WP5T/geo-json-map-prefabs.test.ts::prefab road inference（weird → unknown）；WP2T/roads.test.ts（WP2 域） |
| 依据 | LM/roads.ts:4-53 |

### REQ-GEN-061 prefab polygon feature

| 项 | 内容 |
|---|---|
| 行为 | prefab → `toRoadStringsAndPolygons(desc)`（REQ-GEN-102）返回 `{roadStrings, polygons, isVJunction, connections}`；对 polygons：`txPoints = poly.points.map(p=>toMapPosition(p,prefab,desc,nodes))`，追加首点闭合；属性 `{type:'prefab', dlcGuard:prefab.dlcGuard, secret:prefab.secret??false, zIndex:poly.zIndex, color:poly.color}`；id=`prefab.uid.toString(16)+'poly'+i` |
| 输入/输出 | Prefab+desc+nodes → PrefabFeature[] |
| 公式/常量 | toMapPosition：以 `prefab.nodeUids[0]` 对应节点为原点，`origin=desc.nodes[prefab.originNodeIndex]`；`tx(p)=rotate(translate(p, originNodePos - origin), originNode.rotation - origin.rotation)`（平移后绕原点旋转） |
| 边界/错误 | 节点/desc 缺失 → assert；polygon 点少于 3 → 生成非法 GeoJSON（不校验） |
| 样例 | 4 角矩形 prefab → 5 点闭合 Polygon，zIndex=10+colorZIndexes[color]（roadOver 时 10） |
| 验收 | WP5T/geo-json-map-synthetic.test.ts（v-junction 之外真实 prefab 上图）；geo-json-map-real |
| 依据 | GJ/map.ts:322-430,1310-1449；LM/prefabs.ts:33-49,95-100 |

### REQ-GEN-062 prefab road strings 与道路类型推断/refine

| 项 | 内容 |
|---|---|
| 行为 | 每个 prefab 的 roadStrings → 每条生成 RoadFeature：`txPoints=road.points.map(toMapPosition)`；`nearestRoadType` 推断：若 `!prefab.hidden`：① 取 `roadQuadTree.find(roadStart,2)` 与 `find(roadEnd,2)`（半径 2 **game unit**）中按到两端最小距离升序的第一个 nearestRoad；若存在且 `roadLookMap.has(nearestRoad.roadLookToken)` → roadType=getRoadType(该 look)，并把该 road string 的每个点加入 roadQuadTree（扩展上下文）；② 否则 fallback：`nearestRoads=[find(start),find(end)]`；`allowUnknownRoadType=false` 时按到两端中点距离排序取第一个；true 时取第一个 `distance(entry,start)<1 || distance(entry,end)<1` 的；若存在且 token 命中→设置类型；③ 若 `!allowUnknownRoadType && nearestRoadType==='unknown' && !prefab.hidden` → warn `could not infer road type for prefab road at x,y`；④ 属性 `{type:'road', dlcGuard:prefab.dlcGuard, secret:prefab.secret??false, prefab:prefab.token, prefabPath:desc.path, roadType, offset:road.offset, leftLanes:road.lanesLeft, rightLanes:road.lanesRight, hidden:!!prefab.hidden, startNodeUid:findClosestNode(txStart)?.uid, endNodeUid:findClosestNode(txEnd)?.uid}`；findClosestNode = prefab 节点按距离升序、且距离<10（game unit）的第一个；id=`prefab.uid hex + 'road' + i`。⑤ refine 流程（convertToMapGeoJson 内）：先对所有 prefab 以 allowUnknown=true 生成；含 unknown road type 的 prefab 进 refineList，循环重试（直到无进展，pass 从 2 起日志）；仍失败的用 allowUnknown=false 再生成（触发 warn） |
| 输入/输出 | prefab+desc+nodes+roads/roadLooks → RoadFeature[] |
| 公式/常量 | 半径 2/1/10 阈值（**game unit**）；middle=midPoint；pass 从 2 开始；`roadQuadTree` 在推断过程中被动态扩展（副作用影响后续 prefab 推断顺序） |
| 边界/错误 | 无 roadQuadTree 邻居且 allowUnknown=true 时 nearestRoads 为 [undefined,undefined] → `distance(undefined,...)` 崩溃（已知缺陷风险 REQ-GEN-OPEN-04：仅当 quadtree 为空；真实数据不触发）；hidden prefab 跳过类型推断 → unknown |
| 样例 | prefab 路口紧邻 freeway 道路 → road strings 继承 'freeway'；无邻居 → unknown 且 fallback warn |
| 验收 | WP5T/geo-json-map-prefabs.test.ts::prefab road inference（weird look → unknown）；geo-json-map-real（真实 prefab 道路类型） |
| 依据 | GJ/map.ts:322-430,1310-1449,1418-1449 |

### REQ-GEN-063 prefab 道路偏移上下文增强（augmentWithRoadContext）

| 项 | 内容 |
|---|---|
| 行为 | 在调用 toRoadStringsAndPolygons 前 clone desc（JSON 深拷贝）并调整其 road mapPoints：对每个 `augmentedPd.nodes` 节点，找距离该节点（经 tx 后）<2（game unit）的 road mapPoint；`txRP=tx(point)`；`roadLookToken=roadQuadTree.find(txRP[0],txRP[1],2)?.roadLookToken`；无 → 跳过；取 roadLook；若 `roadLook.offset===mapPoint.offset` 或 `offset!=null && |mapPoint.offset-roadLook.offset|<1`（game unit） → 跳过；否则 `mapPoint.offset=roadLook.offset ?? 0`；若 offset>0 → mapPoint.lanesLeft/lanesRight = max(roadLook.lanesLeft.length, lanesRight.length)；最后 toRoadStringsAndPolygons(增强后 desc) |
| 输入/输出 | prefab/desc/nodes/roadLooks/quadtree → roadStrings+polygons |
| 公式/常量 | 距离阈值 2；offset 差阈值 1；车道=max(左右车道数) |
| 边界/错误 | clone 后 JSON 序列化不支持 bigint（desc 无 bigint，安全）；节点匹配缺失 → 跳过 |
| 样例 | prefab 内道路与外部双向道路 offset 不同 → prefab road point offset 被覆盖为外部 look 的 offset |
| 验收 | 由 prefab 相关 WP5 测试与真实数据间接覆盖（无独立断言） |
| 依据 | GJ/map.ts:1253-1308 |

### REQ-GEN-064 v-junction 熔接

| 项 | 内容 |
|---|---|
| 行为 | prefab 的 `isVJunction`（无 polygon、恰 2 条 road string 且均 fuse）不直接输出，而进入 vJunctionList；其余 prefab 先输出。随后对每个 v-junction：`pf=prefabToFeatures(...,allowUnknownRoadType:false)`（断言恰 2 条 road feature 且各 2 点）；对每条 pfr：在 vjunctionQuadTree 找 start/end 最近 entry roadA/roadB；null → error `could not find road to fuse for prefab start/end <uid>` 并 continue；若 `roadA.roadFeature===roadB.roadFeature` → HACK：remove(roadA)、roadB=find(end)、add(roadA)；定义 canMove(entry)= `!id.includes('road')`（普通道路可移、prefab road id 含 'road' 不可移）且 `leftLanes===0 || rightLanes===0`（单行道）；分支：a) 仍同 feature → push pfr；b) 两者都不可移 → push pfr；c) 两者可移 → 两端点坐标取中点（修改 roadA.startOrEnd 与 roadB.startOrEnd 引用）并 `vjunctionsCombined++`；d) 仅 B 可移 → B 端点贴到 A 端点；e) 仅 A 可移 → A 贴到 B；f) else throw（穷尽不可达）。日志 `N v-junctions combined`；skipCoalescing=true 时完全跳过 vJunction 合并与 coalescing |
| 输入/输出 | prefab+vjunctionQuadTree → 可能修改已有 road feature 端点；输出 roadFeatures 追加 pfr |
| 公式/常量 | 中点 `midPoint`；fuse 条件由 REQ-GEN-102 决定；road id 'road' 子串判定 |
| 边界/错误 | roadA/roadB null → 跳过并 error 日志；同 feature 二次 find 仍同 → push；穷尽 else 不可达 |
| 样例 | 两段单行道 + V 型 prefab → 端点移动至中点、输出不含 prefab 道路；两个双向路 → prefab 道路原样输出 |
| 验收 | WP5T/geo-json-map-prefabs.test.ts::v-junction fusion（6 例，覆盖 null/同路/单移/双移/不动） |
| 依据 | GJ/map.ts:322-536 |

### REQ-GEN-065 城市排名与 feature（USA）

| 项 | 内容 |
|---|---|
| 行为 | `citiesByCountryIsoA2=getCitiesByCountryIsoA2()`（REQ-GEN-082）；usa：对每个 city 计算 `key=toKey(name,countryToken)`，`toKey=(city,state)=>(city+state).toLowerCase().replace(/[^A-Za-z]/g,'')`；在 `citiesByCountryIsoA2.get('US')` 中找 `key===toKey(ne.name,ne.adm1name) || (ne.namealt!=null && key===toKey(ne.namealt,ne.adm1name))` 的第一条；未找到 → `{scalerank:undefined,featurecla:undefined}`；输出 `{...city, scaleRank: scalerank!=null?Number(scalerank):10, capital: featurecla==='Admin-0 capital'?2: featurecla==='Admin-1 capital'?1:0}` |
| 输入/输出 | cities+countries → CityWithScaleRank[] |
| 公式/常量 | 默认 scaleRank=10、capital=0；NaturalEarth 资源字段 scalerank/featurecla/adm1name/namealt；toKey 去除所有非字母字符（含空格/标点） |
| 边界/错误 | 无 US 数据/NaturalEarth 无匹配 → 默认值；city.countryToken 任意字符串参与 key |
| 样例 | 'Washington, D.C.' + 'District of Columbia' → key 'washingtondcdistrictofcolumbia' → Admin-0 → capital=2；'Olympia'+'washington' → Admin-1 → 1；'Portland'+'oregon' → capital=0 |
| 验收 | WP5T/geo-json-map-prefabs.test.ts::city scale ranks（USA 4 城市断言 capital/scaleRank） |
| 依据 | GJ/map.ts:546-575,618；GJ/populated-places.ts |

### REQ-GEN-066 城市排名与 feature（ETS2）

| 项 | 内容 |
|---|---|
| 行为 | europe：`normalize(s)=s.normalize('NFD').replace(/\p{Diacritic}/gu,'').toLowerCase()`；对每个 city：country=countries.get(city.countryToken)（assert）；`isoA2 = ets2IsoA2.get(country.code) ?? country.code`；countryCities=citiesByCountryIsoA2.get(isoA2)；无 → warn `unknown country <name> (<token>)` 并返回默认 `{scaleRank:10,capital:0}`；否则在列表中找 `normalize(ne.name)===cityName || (ne.namealt!=null && normalize(ne.namealt)===cityName)`；输出同 USA 的 scalerank/capital 规则 |
| 输入/输出 | cities+countries → CityWithScaleRank[] |
| 公式/常量 | 默认同 USA；UK 城市使用 ISO 映射（country.code 可能是 'GB'） |
| 边界/错误 | 国家在 cities 数据中缺失 → assert；国家无 NaturalEarth 条目 → warn+默认 |
| 样例 | Berlin/DE → capital=2 scaleRank=1；Munich/DE → Admin-1 → 1；Nowhereville → 默认 10/0 |
| 验收 | WP5T/geo-json-map-prefabs.test.ts::ranks ETS2 cities at Admin-1 capitals；WP5T/geo-json-map-synthetic.test.ts::ETS2 cities（unknown country warn） |
| 依据 | GJ/map.ts:576-617 |

### REQ-GEN-067 city/country feature

| 项 | 内容 |
|---|---|
| 行为 | city feature：`cityArea=city.areas.find(a=>!a.hidden)`（assert 存在）→ Point `[city.x+area.width/2, city.y+area.height/2]`，属性 `{type:'city', name, scaleRank, capital, dlcGuard:city.dlcGuard}`；country feature：Point `[country.x,country.y]`，属性 `{type:'country', name}`；调试模式下额外为每个 city 的每块 area 生成 debug Polygon（4 角+闭合，属性 `{type:'debug'}`） |
| 输入/输出 | City/Country → Feature |
| 公式/常量 | 城市点 = 城市坐标 + 第一个非隐藏区域宽高的一半（不是区域中心 x+width/2? 是的，等价于 area 左下角+半宽高）；country 直接用 country.x/y |
| 边界/错误 | 城市无可见 area → assert 抛错；country 无坐标 → NaN 坐标（不校验） |
| 样例 | city x=0,y=0 area w=100,h=100 → Point [50,50]；`includeDebug` 时每 city area 一个 debug polygon |
| 验收 | WP5T/geo-json-map-real.test.ts（debug 特征存在）；WP2/真实数据 |
| 依据 | GJ/map.ts:618-653,1216-1251 |

### REQ-GEN-068 ferry feature：配对去重与 DLC guard

| 项 | 内容 |
|---|---|
| 行为 | ① 去重：遍历 ferries 的每个 connection，`pair=[ferry.token,conn.token].sort().join()`；已存在则跳过；否则 push `{...ferry, connections:[conn]}` 到 uniqFerries；② 对每条 uniq ferry 生成 feature（REQ-GEN-069）；③ train 属性决定 type 'train' vs 'ferry'；④ dlcGuard：若 `ferry.dlcGuard===conn.dlcGuard` 用它；否则取 `guards = usa?AtsDlcGuards:Ets2DlcGuards`，`firstDlcSet=[...guards[ferry.dlcGuard]]`、`secondDlcSet=[...guards[conn.dlcGuard]]`，遍历 guards 的 `[guardString,dlcs]`，找到 `firstDlcSet.every(d=>dlcs.has(d)) && secondDlcSet.every(d=>dlcs.has(d))` 的 guard（**取最后一个匹配**，循环不 break）；最终 assertExists(dlcGuard) |
| 输入/输出 | ferries → FerryFeature[] |
| 公式/常量 | pair key 为排序后 `token1,token2` 用逗号 join；guard 匹配为集合超集关系；找不到共同 guard 时 assert 抛错 |
| 边界/错误 | 无 connections 的 ferry → 无 feature；guard 不匹配（如跨 DLC 组合不存在）→ assert 抛错 |
| 样例 | A→B、B→A 两条连接 → 仅 1 条 feature；usa ferry guard 1 vs conn guard 0 → 找到 guard 1（Nevada） |
| 验收 | WP5T/geo-json-map-synthetic.test.ts::ferries > deduplicates ATS ferry connections...；geo-json-map-prefabs.test.ts::ETS2 ferry DLC guards |
| 依据 | GJ/map.ts:159-233,1051-1081 |

### REQ-GEN-069 ferry feature：名称、国家与几何

| 项 | 内容 |
|---|---|
| 行为 | 名称：对 `[ferry, conn]` 两端的 country 求值——usa 恒 `{ferry,country:undefined}`；europe：若 `cities.has(ferry.token)` → country=countries.get(cities.get(ferry.token).countryToken)（assert），否则 country=countriesFallback.get(ferry.name)（fallback 由 cities 名称→countries 与硬编码港口名构成，见下）；取不到 country → warn `could not find country info for <name> <token>`；随后按“到左上角 (MIN_SAFE_INTEGER,MIN_SAFE_INTEGER) 的距离”升序排序（有 country 用 country.x/y，无则 Infinity），映射为 `country ? '<name>, <isoA2>' : '<name>'`（isoA2 = ets2IsoA2.get(country.code) ?? country.code），最后 `' – '` join（两个名字两端用 en dash 空格）；几何：若 `conn.intermediatePoints.length===0` → LineString `[[ferry.x,ferry.y],[conn.x,conn.y]]`；否则构造控制点：起点 rotation=`ferry.name==='Travemünde' ? -π/4 : atan2(conn.intermediatePoints[0].y-ferry.y, conn.intermediatePoints[0].x-ferry.x)`，中间点原样，终点 rotation=atan2(conn.y-last.y, conn.x-last.x)，再逐段 toSplinePoints 拼接；**特殊 hack**：若控制点中前一控制点等于 troublesomePoint `{x:-60546.875,y:-5859.375}` 则跳过该段 spline |
| 输入/输出 | ferry/conn+cities/countries → LineString Feature |
| 公式/常量 | `countriesByCityName` 硬编码 fallback（当 countries 有对应 token 时）：uk→Tyne/Folkestone/Harwich/Hull；romania→Brăila/Smârdan；netherlands→Europort/IJmuiden；poland→Gdynia；italy→Porto Torres；germany→Priwall；greece→Igoumenitsa/Piraeus/Lixouri；norway→Anda/Lote/Ytre Oppedal/Lavik/Bognes/Skarberget/Halsa/Kanestraum/Molde/Vestnes/Skutvik；属性 `{type:'ferry'|'train', name, dlcGuard}` |
| 边界/错误 | connections.length 必须为 1（Preconditions）；country 缺失只 warn 不抛错；troublesome point hack 仅影响 UK Plymouth 路线 |
| 样例 | usa train ferry → type 'train'；europe A(DE)/B(FR) → 'A, DE – B, FR'；含中间点 → spline 多点 LineString |
| 验收 | WP5T/geo-json-map-synthetic.test.ts::ferries（3 例：train/Travemünde/troublesome/硬编码国家）；geo-json-map-prefabs.test.ts::ETS2 ferry DLC guards > sorts endpoints |
| 依据 | GJ/map.ts:176-233,1051-1190 |

### REQ-GEN-070 POI feature

| 项 | 内容 |
|---|---|
| 行为 | 每个 poi：`poiName`：若 `isLabeledPoi(poi)` → poi.label；否则若 `type==='facility' && icon==='dealer_ico'` → `toDealerLabel(poi.prefabPath)`；否则 undefined。Point `[poi.x,poi.y]` 属性 `{type:'poi', sprite:poi.icon, poiType:poi.type, poiName, dlcGuard: ('dlcGuard' in poi ? poi.dlcGuard : undefined), prefabUid: ('prefabUid' in poi ? poi.prefabUid : undefined), secret: !!poi.secret}` |
| 输入/输出 | Poi → Point Feature |
| 公式/常量 | `isLabeledPoi` 判定 type ∈ {viewpoint,ferry,train,landmark,company}（LM/constants.ts:545+）；dealer label 由 prefabPath 中 truck_dealer 车型映射到品牌名（LM/labels.ts:4-38） |
| 边界/错误 | parking facility 有 itemNodeUids 但 feature 不输出节点引用；unknown icon 原样作为 sprite |
| 样例 | landmark label='The Grand Canyon' → poiName 原样；dealer prefabPath '/prefab/truck_dealer/kenworth/x.ppd' → 'Kenworth' |
| 验收 | WP5T/geo-json-map-synthetic.test.ts::dlc guards and harmless data；geo-json-map-real；WP2T/labels.test.ts |
| 依据 | GJ/map.ts:623-624,1192-1209；LM/constants.ts:545+；LM/labels.ts:4-38 |

### REQ-GEN-071 traffic feature（道路施工/铁路道口）

| 项 | 内容 |
|---|---|
| 行为 | 遍历 prefabs，`p.hidden` 跳过；desc=prefabsDescription（assert）；若 `desc.path.includes('/roadwork/')`：断言 nodeUids.length===2，Point=两节点中点，属性 `{type:'traffic', secret:!!p.secret, sprite:'roadwork', dlcGuard:p.dlcGuard}`，roadworkCount++；否则若 `(map==='usa' && desc.path.includes('_xrail_')) || (map==='europe' && /[_/]rail\d_x_road/.test(desc.path))`：断言 nodeUids.length>=4，Point=节点 extent 的中心（`center(getExtent(nodePoints))`），属性 sprite='railcrossing'，railCrossingCount++；info 两类计数 |
| 输入/输出 | prefabs → Point Feature[] |
| 公式/常量 | roadwork 路径子串 `/roadwork/`；rail：usa `_xrail_`、europe 正则 `[_/]rail[0-9]_x_road`；rail 需要 >=4 节点；中心=extent 中心 |
| 边界/错误 | 节点数不满足断言 → throw；hidden prefab 不产出 |
| 样例 | roadwork prefab 2 节点 → 1 traffic sprite=roadwork；rail prefab 4 节点 → 1 railcrossing |
| 验收 | WP5T/geo-json-map-synthetic.test.ts::traffic features（usa+europe 2 例） |
| 依据 | GJ/map.ts:626-632,717-771 |

### REQ-GEN-072 exit feature（出口牌启发式，仅 USA）

| 项 | 内容 |
|---|---|
| 行为 | `map==='europe'` → `[]`。usa：① likelyExitTokens = signDescriptions 中 `modelDesc.startsWith('/model/sign/navigation')` 且（`name.includes('exit') && !name.includes('exit mph')` 或 `name.includes('side board green')`）的 token 集合；② 过滤 signs（token 命中）：textItems 去 `<br>`→空格、去所有 `<...>` 标签；丢弃含 `\d+\s+(MILE|FT)` 的；对 desc.name 含 'side board green' 的：若 textItems.length>3 → 丢弃；否则取不以 '/' 开头的文本，要求恰 1 条且匹配 `/^\d+\s*[A-Z]?$/i`；③ 保留 textItems 中匹配 `/^\s*(EXIT\s+)?(\d+\s*)+[A-Z]?\s*$/i` 的 sign，且过滤后非空；④ 每个 sign 断言 textItems.length===1（否则抛 `multiple text items: ...`）；exitText = 去掉 'EXIT' 与所有空白；Point=节点坐标；属性 `{type:'exit', name:exitText}` |
| 输入/输出 | signs+signDescriptions+nodes → ExitFeature[] |
| 公式/常量 | 正则与文本 hack 值如左；name 规则大小写敏感（includes 'exit'）；节点坐标来自 `nodes.get(sign.nodeUid)` |
| 边界/错误 | 文本多条（断言 throw）；节点缺失 → assert；europe 返回空 |
| 样例 | sign text=['<br>EXIT 2'] → name='2'；['1 MILE'] → 丢弃；green board ['/symbol','12A'] → name='12A'；两条合法文本 → throw |
| 验收 | WP5T/geo-json-map-synthetic.test.ts::exit signs（3 例：正常/多文本抛错/europe 空） |
| 依据 | GJ/map.ts:634-635,773-860 |

### REQ-GEN-073 divider 处理（当前不输出）

| 项 | 内容 |
|---|---|
| 行为 | 对每个 divider 生成 LineString：`startNode/endNode`（Preconditions）；`points=toSplinePoints(start,end)`；属性 `{type:'divider-'+d.type, startNodeUid, endNodeUid}`，id=d.uid hex；加入本地 dividerFeatures 数组；**该数组当前不加入最终 features（源码注释掉）**，因此产品输出中无 divider feature |
| 输入/输出 | dividers → 内部 LineString[]（不输出） |
| 公式/常量 | type 前缀 'divider-'+number |
| 边界/错误 | 节点缺失 → throw；空 dividers → 空 |
| 样例 | 2 个 divider → 内部 2 条，但 FeatureCollection 中 0 条 |
| 验收 | 由真实数据与覆盖测试间接确认（无输出断言） |
| 依据 | GJ/map.ts:235-258,665 |

### REQ-GEN-074 debug features

| 项 | 内容 |
|---|---|
| 行为 | `includeDebug=true` 时：① 对每个 ranked city 生成 cityToAreaFeatures（每 area 一个 Polygon debug，见 REQ-GEN-067）；② 对每个 node 生成 Point `[x,y]` 属性 `{type:'debug', name:'node', nodeUid, nodeForwardItemUid, nodeBackwardItemUid}`；debugCityAreaFeatures 放在 features 最前，debugNodeFeatures 放在 exit 之后、ferry 之前 |
| 输入/输出 | nodes/cities → DebugFeature[] |
| 公式/常量 | 顺序固定（REQ-GEN-053）；`--includeDebug` 控制 |
| 边界/错误 | 无节点/城市 → 空 |
| 样例 | `includeDebug=true` 的输出含 type='debug' 的 feature |
| 验收 | WP5T/geo-json-map-real.test.ts（debug + no-coalescing） |
| 依据 | GJ/map.ts:637-653,655-673 |


## 8. 其余 GeoJSON / 数据转换算法规格

### REQ-GEN-075 achievements：通用转换与 visitCityData

| 项 | 内容 |
|---|---|
| 行为 | `convertToAchievementsGeoJson(tsMapData)` → FeatureCollection<Polygon|Point,{name,dlcGuard}>。① `dlcGuardSpatialIndex=buildDlcGuardSpatialIndex(tsMapData)`；`getDlcGuard({x,y})=findClosest(x,y).dlcGuard`。② `cityTokenToPoint(token)`：city=assert(cities.get(token))（消息 `city <t> does not exist`）、cityArea=第一个 `!hidden` 的 area（assert）、country=assert(countries.get(city.countryToken))；坐标 `[city.x+area.width/2, city.y+area.height/2]`；guard=getDlcGuard(country)。③ `cityAndCompanyTokensToPoint(cityToken,companyToken)`：companies 中找 token+cityToken 匹配者（无→undefined）；node=assert(nodes.get(company.nodeUid))；坐标=node；guard=getDlcGuard(node)。④ 每个 achievement 按 type 生成 Point[]（REQ-GEN-076..080）；⑤ 去重：按 `JSON.stringify(point)` 唯一化（保留首次），再解析回对象；⑥ 每点 → `point([x,y],{name:<achievement Map key>,dlcGuard})`；⑦ `createNormalizeFeature(map,4)` 归一化。 |
| 输入 / 输出 | achievements+cities+companies+countries+nodes+triggers+cutscenes+ferries+pois+routes+trajectories → FeatureCollection |
| 公式 / 常量 | 城市点=城市坐标+首个可见区域半宽高；去重键=点对象的 JSON 序列化；4 位小数。 |
| 边界 / 错误 | 城市/国家/节点缺失→assert 抛错（exit 1）；DLC 索引为空→`findClosest` undefined 崩溃（真实输入必有道路/prefab/…）。 |
| 样例 | visitCityData(cities:['losangeles','missing']) → 1 个 Point（存在的城市）。 |
| 验收（P1-WP5） | WP5T/geo-json-achievements.test.ts::visitCityData（2 例）；命令级 commands-generators achievements。 |
| 依据 | GJ/achievements.ts:48-104,337-452 |

### REQ-GEN-076 achievements：delivery（company/city/specialTransport）与 routesToPoints

| 项 | 内容 |
|---|---|
| 行为 | ① delivery.type='company'：对 delivery.companies 逐项：locationType='city' → 城市不存在则 []，否则 cityAndCompanyTokensToPoint（undefined→[]）；locationType='country' → country=countries.get(locationToken)，无则 warn `ignoring country <token>` + []；否则 cities 中 countryToken 匹配的城逐个取公司点并过滤 null；未知 locationType→UnreachableError。② 'city' → cities.map(cityTokenToPoint)。③ 'specialTransport' → routesToPoints()：遍历 trajectories 的 checkpoints；route 不存在 → warn `unknown special transport route:<route>` 跳过；`cs=[fromCity,toCity].filter(([from,to])=>cities.has(from)&&cities.has(to)).map(cities.get)`（**已知缺陷 REQ-BUG-GEN-CAND-002：字符串被解构为首字符**）；usa：countryTokens→country→guard=assert(AtsCountryIdToDlcGuard[country.id])→set=AtsDlcGuards[guard]（size 0→0；size!==1→assert 抛错；否则唯一 DLC 值），再遍历 guards 找第一个包含全部 atsDlc 的 guard；无→warn `could not calculate dlcGuard` 且 0；europe→0；点坐标=该 trajectory（含 x/y），guard=dlcGuard。其它 delivery.type→UnreachableError。 |
| 输入 / 输出 | delivery → Point[] |
| 公式 / 常量 | guard 计算表 AtsCountryIdToDlcGuard（LM/constants.ts:177-200）；guard 搜索顺序=Object.entries(AtsDlcGuards) 数值升序；warn 文案固定。 |
| 边界 / 错误 | delivery/city 数据缺城市→语义见上（部分静默丢弃/部分 assert）；routesToPoints 的 bug 使 usa 分支不可达（当前）。 |
| 样例 | company/city 加州 → 该公司在加州的点；specialTransport 1 route → 1 点 + guard。 |
| 验收 | WP5T/geo-json-achievements.test.ts::delivery（3 例）；WP5T/geo-json-achievements.test.ts::unreachable and guard helpers（specialTransport ETS2）。 |
| 依据 | GJ/achievements.ts:105-152,282-335 |

### REQ-GEN-077 achievements：companies/trigger/deliveryLog

| 项 | 内容 |
|---|---|
| 行为 | ① eachCompanyData/deliverCargoData：`a.companies.map(c=>cityAndCompanyTokensToPoint(c.city,c.company)).filter(non-null)`。② triggerData：构建 `achievementTriggers: Map<名, Trigger[]>`（Trigger.actions 中 action==='achievement' 的参数第一个值）与 `achievementCutscenes: Map<名, Cutscene[]>`（actionStringParams 中以 'achievement 0' 开头的字符串，名字=split(' ')[2]）；按 `param` 取 trigger 优先、否则 cutscene、否则 []；每个 item：Trigger 取 nodeUids[0]，Cutscene 取 nodeUid；点=节点，guard=getDlcGuard(item)；若数量 < a.count → warn `<name> wants <count> but received <n>`。③ deliveryLogData：locations 逐项 city→cityTokenToPoint、company→cityAndCompanyTokensToPoint、其它→UnreachableError；过滤 null。 |
| 输入 / 输出 | 数据 → Point[] |
| 公式 / 常量 | trigger/cutscene 名称解析规则；点 guard 取 item（trigger/cutscene）位置最近的 DLC 点。 |
| 边界 / 错误 | 未命中→[]（不抛错）；未知 location 类型→UnreachableError。 |
| 样例 | triggerData(param='trig1',count=2) 仅 1 个 trigger → 1 点 + warn。 |
| 验收 | WP5T/geo-json-achievements.test.ts::companies and triggers（2 例）、delivery logs（2 例）。 |
| 依据 | GJ/achievements.ts:153-192,361-409 |

### REQ-GEN-078 achievements：ferryData 与 limitData

| 项 | 内容 |
|---|---|
| 行为 | ① ferryData：ferryType undefined 或 'all' → endpointA/B 两条 ferry（缺任一→[]）；`aGuard=getDlcGuard(aFerry)`、`bGuard=getDlcGuard(bFerry)`、`dlcGuard=calcDlcGuard(aGuard,bGuard)`（不等则 warn `dlcGuard mismatch <a> <b>`，返回 aGuard）；输出两端点 {coordinates:ferry, dlcGuard}。ferryType 'ferry'|'train' → 全部 ferries 中 `f.train===(ferryType==='train')` 的点（各自 guard）。其它→UnreachableError。② limitData：achievementName 'use_all_ports' → pois 中 type==='ferry' 的点（各自 guard）；'discover_all_agencies' → pois 中 type==='facility' && icon==='recruitment_ico'；其它→warn `unknown limitData achievement <name>` 无点。 |
| 输入 / 输出 | ferryData/limitData → Point[] |
| 公式 / 常量 | ferry 类型选择全量（非按地图）；limitData 两个固定成就名。 |
| 边界 / 错误 | 缺端点→[]；未知类型→UnreachableError；未知 limitData→仅 warn。 |
| 样例 | ferryType='all' + 两端点 → 2 点同 guard；use_all_ports → 全部 ferry POI。 |
| 验收 | WP5T/geo-json-achievements.test.ts::ferries / limit data（2 例）、unreachable and guard helpers。 |
| 依据 | GJ/achievements.ts:193-226,410-434,454-459 |

### REQ-GEN-079 achievements：eachDeliveryPoint（guard 计算）

| 项 | 内容 |
|---|---|
| 行为 | `cityTokens=set([...sources,...targets].flatMap(s=>s.split('.').slice(2,4)))`（第 3、4 段为城市 token）；unknown=不在 cities 的 token → `logger.error('unknown cities encountered', [...])` + 返回 []；cs=城市对象；countryTokens=set；usa：每 countryToken→country=assert(countries.get)、guard=assert(AtsCountryIdToDlcGuard[country.id])、set=AtsDlcGuards[guard]、**assert(set.size===1)**、dlc=唯一值；全部 dlc 找第一个包含它们的 guard；找不到→warn `could not calculate dlcGuard`+0；europe→0；最后每城 Point（城市+可见区域半宽高，guard=dlcGuard）。 |
| 输入 / 输出 | eachDeliveryPoint achievement → Point[] |
| 公式 / 常量 | token 解析 `split('.').slice(2,4)`；`assert(set.size===1)` 未处理 guard 0 空集（**已知缺陷 REQ-BUG-GEN-CAND-003**：California 等 base-map 州会 throw）。 |
| 边界 / 错误 | 未知城市→error+[]（不写点）；含 base-map 州→throw；guard 无交集→warn+0。 |
| 样例 | sources=['.id.reno.lasvegas.source'] → {reno,lasvegas} → 2 点；含 losangeles → throw。 |
| 验收 | WP5T/geo-json-achievements.test.ts::delivery points（5 例，含 CA throw/ETS2 guard 0）。 |
| 依据 | GJ/achievements.ts:228-281 |

### REQ-GEN-080 populated-places 与 DLC guard 空间索引

| 项 | 内容 |
|---|---|
| 行为 | ① `ets2IsoA2` 固定 18 条映射：A→AT,B→BE,BIH→BA,EST→EE,F→FR,D→DE,H→HU,I→IT,RKS→XK,L→LU,NMK→MK,MNE→ME,N→NO,P→PT,SRB→RS,SLO→SI,E→ES,S→SE；`isoA2Ets2` 为反向 Map。② `getCitiesByCountryIsoA2()`：读 `RES/ne_10m_populated_places_simple.geojson`，按 `isoA2 = sov0name==='Kosovo' ? 'XK' : iso_a2` 分组（无效格式不剔除）。③ `createIsoA2Map().get(code)`：若 code 已在 citiesByCountryIsoA2 keys → 原样返回；否则断言 ets2IsoA2 有 code，返回映射；无→抛错。④ `buildDlcGuardSpatialIndex(tsMapData)`：map usa→AtsDlcGuards、europe→Ets2DlcGuards、其它→UnreachableError；收集点：roads 起终点节点、prefabs nodeUids、cutscenes nodeUid、pois 中 type==='landmark' 的 nodeUid（节点不存在则过滤）；未知 guard 值集合→warn `Unknown <map> dlc guards <set>`；返回 `PointRBush<{x,y,dlcGuard}>`（findClosest=knn 最近；空树 undefined）。 |
| 输入 / 输出 | MappedData → PointRBush；resource → Map；code → ISO-2 |
| 公式 / 常量 | 18 项映射表；Kosovo 特例；guard 表 LM/constants.ts:100-360。 |
| 边界 / 错误 | 未知 map→UnreachableError；未知 guard 仅 warn；无效 iso 不剔除。 |
| 样例 | createIsoA2Map().get('D')='DE'；.get('ZZ') 抛错；guard 索引 findClosest(0,0).dlcGuard=0（道路 guard 0）。 |
| 验收 | WP5T/geo-json-small.test.ts::populated-places（2 例）、buildDlcGuardSpatialIndex（3 例）。 |
| 依据 | GJ/populated-places.ts:1-99；GEN/dlc-guards.ts:1-85 |

### REQ-GEN-081 extra-labels：标签分析（国家/城市/文本/排除/access）

| 项 | 内容 |
|---|---|
| 行为 | `targetAnalysis` 顺序：determineCountry → determineLabelText → determineCity → determineLabelText → determineExclusionReasons → determineAccessDistance → applyResults；结果 !isValid 时 meta.show=false。① country：token 正则 `/^([a-z]{2})[a-z_]/i`，命中→countryCode=大写、country=countryFromCode(code)。② 城市：base 用 `[defaultName,...nameVariants,tidyName]` 逐个 cityFromName(name,country) 取首个非 null；ATS 额外用去掉 `^<cc> ` 的 editorName 再查（命中记 cityTokenEditorName）；ETS2 用 editorName 作为 token 查 cityFromToken（命中记 cityTokenEditorName）。③ 文本：`tidyName=(city?.name ?? defaultName).replace(/<br>.*/i,'').replace(/<.*?>/g,'')`；全大写或全小写（`/^\P{Lowercase_Letter}+$/u` / `/^\P{Uppercase_Letter}+$/u`）→ 用 `/(?<=^|\P{Letter})(\p{Letter})(\p{Letter}*)/gu` 转 Title Case；ATS 再做顺序替换：` Ck$`→' Creek'、`^Ft\.? `→'Fort '、` Jct$`→' Junction'、`^Mt\.? `→'Mount '、` Mtn$`→' Mountain'、`^St\.? `→'Saint '、`^So `→'South '、` Spgs$| Sprs\.$`→' Springs'。④ 排除：base excludeJunction=editorName.includes(' x ')；ATS excludeBorder=任一 variant 匹配 `^(?:<cc> )?State Line$` 或 defaultName 匹配 `/\bState Line$/`；ATS excludeNumber=editorName 匹配 `\b(?:US|I|Interstate|Hwy|<cc>)[- ]?[1-9][0-9]*[ENSW]?\b`；ETS2 excludeBorder=`/^[a-z]{2}_bord(?:er)?_/`。⑤ access：base distanceOffset>20；ATS >6（**数值阈值按 P1 原样；distanceOffset 为 parser 输入数值，P1 视作 game unit 口径**，非 map metre）。⑥ applyResults：meta={token,text:tidyName,easting:target.x,southing:target.y}；country→meta.country=countryCode（ATS 改 'US-'+country.code；ETS2 若 'UK'→'GB'）；city→kind='city'、city=token、show=false；排除命中→kind='unnamed'、remark=defaultName+';'+variants、text=editorName；tooMuchDistance→access=false、show=false。⑦ isValid=`kind!=='unnamed' && hasKnownCountryCode(meta) && text!=null && easting!=null && southing!=null`。 |
| 输入 / 输出 | MileageTarget+LabelDataProvider → Label |
| 公式 / 常量 | 全部正则/替换表/阈值如左（逐字复制）；ATS/ETS2 差异见左。 |
| 边界 / 错误 | 无国家前缀→country undefined；未知国家 code→country undefined（hasKnownCountryCode false → invalid）；未匹配城市→保持 tidyName。 |
| 样例 | token 'ca_ft_test' defaultName 'Ft. Test' → country US/CA、text 'Fort Test'；'State Line' → kind unnamed；offset 10（ATS）→ access=false。 |
| 验收 | 既有 WP5T 依赖 `GEN/geo-json/tests/extra-labels.test.ts`（32 例：target label text/country/marked city/filter unnamed/apply metadata/error checks/CLI）；WP5T/extra-labels-branches.test.ts。 |
| 依据 | GJ/extra-labels.ts:206-468 |

### REQ-GEN-082 extra-labels：metadata 匹配、provider API 与输出排序

| 项 | 内容 |
|---|---|
| 行为 | ① LabelDataProvider(gameData,metas)：metas 过滤 `isInRegion(meta)!==false`；metaByToken（排除空 token）；mileageTargets=Array.from(map.values())；normalizeFeature=createNormalizeFeature(region,4)。② assignMeta(label)：按 `label.meta.token ?? ''` 查 meta，命中则 `Object.assign(label.meta,meta)`。③ missingLabels(existing)：existingTokens=已有点的 token 集合；每个未命中 meta → 新建 GenericLabel+assign；若 meta.token!=null && isInRegion(meta) → warn `Can't assign metadata for target <token> unknown in <region>`（label 有效时追加 ` (label valid)`）。④ cityFromName(name,country)：cities 中 `country?.token===city.countryToken && city.name.localeCompare(name,undefined,{usage:'search',sensitivity:'accent'})===0`；country 缺失→undefined。⑤ cityFromToken(token,country)：cities.get(token) 且 country token 匹配才返回。⑥ countryFromCode(code)：`ets2IsoA2.get(country.code)===code || country.code===code || (country.code==='GB'&&code==='UK')`。⑦ hasKnownCountryCode(meta)=`meta.country!=null && isInRegion(meta) && countryFromCode(meta.country.replace(/^(?:CA|MX|US)-/,''))`；isInRegion：country null/''→undefined；否则 `/^(?:CA|MX|US)/.test(meta.country) === (region==='usa')`。⑧ --json 排序（3 次稳定 sort）：按 text（缺省 ''）；按 cmpLabelFineTuning：两国都有时 unnamed-ness 相同→0，否则 unnamed 排后（a unnamed→1 否则 -1）；否则 a.country?-1 : b.country?1 : cmp(a.token??'~',b.token??'~')；最后按 country??'~'。cmp=`a>b?1:a<b?-1:0`。 |
| 输入 / 输出 | metas+数据 → labels；JSON 输出排序后 meta[] |
| 公式 / 常量 | 默认 meta 文件名 `usa-labels-meta.json`；缺失值键 '~'；localeCompare 固定参数。 |
| 边界 / 错误 | 非本区域 meta 被过滤；无 token meta 不参与 assign 但参与 missingLabels；`countryFromCode` 不支持 ETS2 细分码（REQ-GEN-OPEN-06）。 |
| 样例 | meta {token:'ca_city',text:'City, CA'} 覆盖对应 label 文本；无 country 的 meta 排序最后。 |
| 验收 | 既有 extra-labels.test.ts（apply metadata/error checks/CLI 组）；WP5T/extra-labels-branches.test.ts（5 例）；WP5T/commands-extra-labels.test.ts（10 例）。 |
| 依据 | GJ/extra-labels.ts:550-776；CMD/extra-labels.ts |

### REQ-GEN-083 search：POI 映射与 feature schema

| 项 | 内容 |
|---|---|
| 行为 | 每个 poi（经 disambiguateCompanies）：① 最近合法节点=countryPointRTree.findClosest(poi).node（rtree 仅含 forwardCountryId!==0 且 forward===backward 节点）；country=countriesById.get(forwardId) ?? get(backwardId)；无 country → warn（相等 id 文案 `unknown country id <id> for <type> <icon>`，否则 `unknown country ids [a,b] ...`）并返回 []。② containingCity=cityRTree.search(poi bbox) 首个 stateCode===country.code；nearestCity=cityPointRTree.findClosest(poi,{predicate stateCode===country.code})；city={name,stateCode,distance:0} 或 {name,stateCode,distance:欧氏}。③ base={dlcGuard:最近 guard,stateName:country.name,stateCode:country.code,city}。④ 按 type：company（city 必须存在否则 warn `ignoring company <label> in unknown city:<token>` → []）→ {type:'company',label,sprite:icon,tags:['company','depot']}，city 用 {name,stateCode:国家 code,distance:0}；viewpoint→label 去 `/^The /i`，tags['viewpoint']；ferry→tags['ferry']；train→tags['ferry']（实现如此）；landmark→label 去 The，tags['landmark','photo','trophy']；facility：非 dealer→[]，dealer→{type:'dealer',label:toDealerLabel(prefabPath),sprite:'dealer_ico',tags:['truck','dealer']}；road→[]；default→UnreachableError。⑤ 断言 city.stateCode===base.stateCode；Point=poi 坐标（最终 4 位小数）。 |
| 输入 / 输出 | Poi+空间索引 → 0/1 个 SearchPoint Feature |
| 公式 / 常量 | tags/类型映射如左；城市距离未换算（**game unit**）。 |
| 边界 / 错误 | 无国家→warn+丢弃；公司未知城市→warn+丢弃；未知 poi 类型→UnreachableError（io 层先拒）。 |
| 样例 | dealer poi → type 'dealer'、label 品牌名；viewpoint 'The Grand Canyon' → 'Grand Canyon'。 |
| 验收 | WP5T/commands-search.test.ts::search command: ATS（4 例，POI 类型全覆盖）。 |
| 依据 | CMD/search.ts:380-547 |

### REQ-GEN-084 search：空间索引、scenery、公司去重

| 项 | 内容 |
|---|---|
| 行为 | ① createSpatialIndices：cityRTree=各 city.areas bbox 外扩 100 + {cityName,stateCode=countries.get(countryToken).code}；cityPointRTree=area 中心 + scenery 点（usa：country split '-'，country!=='US' 抛错，stateCode=第二段；europe：stateCode=properties.country）；countryPointRTree=合法节点。② scenery：usa 读 `--extraLabels` FeatureCollection，过滤 `kind==='town' && show!==false`（缺省 kind='town',show=true），坐标 `fromWgs84ToAtsCoords`；europe 用 `parseEts2VillagesCsv()` villages（state 经 isoA2Ets2 映射）。③ scenery feature：usa stateCode=US-第二段并 countries.find(code)；europe countries.find(code===properties.country)；Point=scenery 坐标；属性 {dlcGuard:最近,stateName,stateCode,label:properties.text,tags:['scenery'],type:'scenery'}。④ disambiguateCompanies：Object.groupBy(type==='company')；非公司原样；公司按 cityToken→label 分组，组内<=1 原样，否则 suffix=getBranchSuffix(icon)（LM/labels.ts:40-320 固定映射表，如 bn_farm→'farm'、bit_rd_svc→'depot'、未知→undefined）；未知 icon 仅首次 warn `unknown branch <icon>`；label=`<label>${suffix?` (${suffix})`:''}`。 |
| 输入 / 输出 | MappedData+scenery → 索引/特征 |
| 公式 / 常量 | buffer 100；kind/show 默认；分支后缀映射表以 LM/labels.ts 为准（P3 必须逐项复制）。 |
| 边界 / 错误 | usa 非 US scenery→createSpatialIndices 先抛错（另一处重复检查不可达，见 REQ-CLEANUP-GEN-003）；europe 未知国家→assert；未知公司城市→warn+丢弃。 |
| 样例 | 同城同名两公司 bn_farm/unknown_ico → labels 'X (farm)'/'X' + warn；scenery 'US-CA' → stateCode CA。 |
| 验收 | WP5T/commands-search.test.ts（5 例，含 USA/非 US/未知 POI/ETS2/未知国家）。 |
| 依据 | CMD/search.ts:112-378 |

### REQ-GEN-085 contours feature（等高线）+ 已知边界

| 项 | 内容 |
|---|---|
| 行为 | 输入 points=[x,y,z]：① min/max z（初始 ±Infinity，z 为 game unit 高程），`levels=max-min+1`；② 扇区掩膜：每点 `sx=floor(x/4000),sy=floor(y/4000)`（4000 为 game unit）去重后生成 4000×4000 game unit 方形（5 点闭合），`sectorUnion=normalize(multiPolygon(polygonclipping.union(box0,...boxes[1:])))`（4 位小数）；③ `tricontour()`：`thresholds=[min..min+levels-1]`（步长 1），`contours(points.slice())`；每个 contour → normalize（4 位）→ `polygonclipping.intersection(sectorUnion, contourCoords)` → push `multiPolygon(intersection,{elevation:c.value})`；进度条 levels；返回 FeatureCollection。 |
| 输入 / 输出 | 高程点 → FeatureCollection<MultiPolygon,{elevation}> |
| 公式 / 常量 | 扇区 4000 **game unit**；levels=max-min+1；阈值步长 1；4 位小数；进度格式 `[{bar}] | {value} of {total}`。 |
| 边界 / 错误 | 空 points→min=+∞/max=-∞/levels=-∞，`boxes[0]` undefined 导致 union 抛错（**未定义行为，REQ-GEN-OPEN-01**）；单点/共线可能 0 contour（输出空集合）。 |
| 样例 | 8×8 网格 z=(x+y)%4 → >=1 个 MultiPolygon，elevation∈[0,3]。 |
| 验收 | WP5T/geo-json-small.test.ts::convertToContoursGeoJson（2 例）；WP5T/commands-generators contours（4 例）。 |
| 依据 | GJ/contours.ts:1-103 |

### REQ-GEN-086 prefab-curves feature

| 项 | 内容 |
|---|---|
| 行为 | 对每个 prefab：desc=assert(prefabDescriptions.get(token))；`tx(p)=toMapPosition(p,prefab,desc,nodes)`；遍历 desc.navNodes→connections→curveIndices：取 navCurves[idx]，`toSplinePoints({position:start,rotation:start.rotation},{position:end,rotation:end.rotation})`，`lineStrings.push(points.map(tx))`；再取未被任何 navNode.connections.curveIndices 引用的 navCurves（“游离曲线”）同样生成并加入；每个 prefab 输出 `multiLineString(lineStrings,{type:'debug',debugType:'lanes',prefabUid:prefab.uid,prefabToken:prefab.token})`；FeatureCollection 经 4 位小数 normalize。 |
| 输入 / 输出 | nodes/prefabs/prefabDescriptions → FeatureCollection<MultiLineString> |
| 公式 / 常量 | 引用/游离曲线定义；spline 默认 steps 规则（REQ-GEN-016）；属性四字段固定。 |
| 边界 / 错误 | desc 缺失→assert；无 navCurve→空 coordinates MultiLineString。 |
| 样例 | 3 条 curve（2 引用、1 游离）→ coordinates 长度 3。 |
| 验收 | WP5T/geo-json-small.test.ts::convertToPrefabCurvesGeoJson（2 例）；commands-generators prefab-curves（3 例）。 |
| 依据 | GJ/prefab-curves.ts:1-80 |

### REQ-GEN-087 footprints feature

| 项 | 内容 |
|---|---|
| 行为 | 对每个 model：node=assert(nodes.get(model.nodeUid))；md=assert(modelDescriptions.get(model.token))；`o=[node.x+md.center.x,node.y+md.center.y]`；`tl=add([md.start.x,md.start.y],o)`、`tr=add([md.end.x,md.start.y],o)`、`br=add([md.end.x,md.end.y],o)`、`bl=add([md.start.x,md.end.y],o)`；每角 `nonUniformScale(rotate(p,node.rotation-π/2,o),[model.scale.x,model.scale.y],o)`；`polygon([[tl,tr,br,bl,tl]],{type:'footprint',height:Math.round(md.height*model.scale.z)})`；normalize 后返回。 |
| 输入 / 输出 | models/modelDescriptions/nodes → FeatureCollection<Polygon,{type:'footprint',height}> |
| 公式 / 常量 | 旋转 `node.rotation-π/2`；绕中心 o 非均匀缩放；height 四舍五入；坐标顺序 tl,tr,br,bl,tl。 |
| 边界 / 错误 | 缺 desc/node→assert；scale 负/0 不校验。 |
| 样例 | center(1,2)、start(-5,-5)、end(5,5)、height 3、scale.z 2 → height=6。 |
| 验收 | WP5T/geo-json-small.test.ts::convertToFootprintsGeoJson（2 例）。 |
| 依据 | GJ/footprints.ts:1-49 |

## 9. roundabouts 子模块算法规格

> 模块输出被两份消费者使用：① `roundabouts` 命令写 `{map}-roundabouts.json`（REQ-GEN-020）；② server 启动时 `readRoundaboutsData` 建立 descsIndex（REQ-GEN-102）。本节定义算法、阈值与不变量；所有坐标/距离为 **game unit**（例外：REQ-GEN-093 DBSCAN 半径按 map metre 量级/km，已在行内注明）。

### REQ-GEN-088 评分函数（scoring）

| 项 | 内容 |
|---|---|
| 行为 | ① `circularityByRadius(coords)`：center=各点算术平均；distances=每点到 center 欧氏距离；mean=平均；variance=平均 (d-mean)^2；std=sqrt(variance)；返回 {center, meanRadius:mean, score:std/mean}（越小越圆）。② `turningConsistency(coords)`：对 i=1..n-2：cross=(x2-x1)*(y3-y2)-(y2-y1)*(x3-x2)；cross>0→positive++，cross<0→negative++；total=positive+negative；返回 {score: total===0?0:max(pos,neg)/total, direction: pos>neg?1: pos===neg?0:-1}。③ `aspectRatioScore(ratio,sigma=0.1)`：Preconditions(ratio>0)；logDiff=ln(ratio)；返回 exp(-(logDiff*logDiff)/(2*sigma*sigma))。④ `meanRadiusScore(radius,decay=10)`：radius<=70→1，否则 exp(-(radius-70)/decay)（radius/70/decay 均为 **game unit**）。 |
| 输入 / 输出 | 点集/数值 → 评分对象 |
| 公式 / 常量 | radiusThreshold=70 **game unit**；默认 decay=10 **game unit**、sigma=0.1（无量纲）。 |
| 边界 / 错误 | ratio<=0→Preconditions 抛错；共线点 turning 全 0→score=0,direction=0；空点集→NaN（调用方保证非空）。 |
| 样例 | 半径 50 game unit 正圆→meanRadius≈50,score≈0；顺时针矩形→direction=-1,score=1；ratio=1→1；radius=80,decay=10→exp(-1)≈0.3679。 |
| 验收（P1-WP5） | WP5T/roundabouts.test.ts::roundabouts/scoring（4 例）。 |
| 依据 | RND/scoring.ts:1-81 |

### REQ-GEN-089 简单环查找（cycles，Johnson 算法）

| 项 | 内容 |
|---|---|
| 行为 | `findAllSimpleCycles(graph:Map<string,Set<string>>, minLen=4, maxLen=15): string[][]`：节点 keys 排序后按起点 sIdx 递增、对 >=sIdx 的子图做 Johnson 式 DFS 找简单环；每条环为 [v0,v1,...,v0]（首=尾）。长度语义（必须照搬）：闭边 w===s 时若 path.length>=minLen 记录（path.length 不含闭合重复点；4 环→path.length=4；3 环需 minLen<=3）；maxLen 在展开下一个邻点前检查 path.length>=maxLen 则跳过，故 6 节点环在 maxLen=6 时不记录（需 >=7）。 |
| 输入 / 输出 | 邻接表 → 环列表 |
| 公式 / 常量 | 默认 minLen=4、maxLen=15；节点顺序=字符串 sort；邻接顺序=Set 插入序；结果顺序=起点顺序+DFS 顺序（确定性）。 |
| 边界 / 错误 | 邻点不在 keys→视为不满足 >=sIdx 过滤；自环 path.length=1 仅 minLen<=1 记录；无环→[]。 |
| 样例 | a→b→c→d→a→[['a','b','c','d','a']]；三角形 minLen=4→[]，minLen=3→1；6 环 maxLen=6→[]，maxLen=7→1；minLen=2 时记录 b,c,b。 |
| 验收 | WP5T/roundabouts.test.ts::roundabouts/cycles（5 例，含 min/max 边界与 B-set 路径）。 |
| 依据 | RND/cycles.ts:1-120 |

### REQ-GEN-090 图工具（roundabouts/graph）

| 项 | 内容 |
|---|---|
| 行为 | ① normalizeGraph(g)：为所有邻居值补空 Set key（原地）。② computeDegrees(g)→{inDeg,outDeg}：每个 key outDeg=邻居数；邻居累加 inDeg；无入边 key 设 0。③ collapseDirectedChains(g)→{graph:collapsedGraph, collapsedEdges:Map<'<a>-<b>', string[][]>}：非链节点 v 的每个邻居沿链展开到下一个非链/已访问 curr；curr!==v 则记录 key=`<v>-<curr>`（值=链中间节点数组）并 addEdge(v,curr)；纯环（全部链节点）沿环取 rep=cycle[0]，记 `<rep>-<rep>`→中间节点并 addEdge(rep,rep)；最后 normalizeGraph。④ convertToAdjacencyList(graph:Map<bigint,Neighbors>)：对每个节点、方向 ['forward','backward']，每个邻居建边 '<fromUid>-<dir>' → '<neighborNodeUid>-<neighbor.direction>'；normalizeGraph。⑤ keyToNodeUid(key)：断言 /^\d+-(?:forward|backward)$/，返回 BigInt(key.split('-')[0])。⑥ pruneDeadEnds：私有死代码（全仓无调用），P3 不实现（REQ-CLEANUP-GEN-001）。 |
| 输入 / 输出 | 邻接表/Neighbors 图 → 邻接表/度数/压缩图/uid |
| 公式 / 常量 | 链节点=inDeg===1 && outDeg===1；key 格式 `<digits>-forward|backward`。 |
| 边界 / 错误 | 非法 key→Preconditions 抛错；空图→空结果；纯环必有环（输入不变量）。 |
| 样例 | a→b→c→d→e（e 无出边）→collapse 后 a→e、collapsedEdges['a-e']=[b,c,d]；a↔b↔c 纯环→a→a 且 collapsedEdges['a-a'] 长 1。 |
| 验收 | WP5T/roundabouts.test.ts::roundabouts/graph（6 例）；composite 端到端依赖。 |
| 依据 | RND/graph.ts:1-157 |

### REQ-GEN-091 lane-info：环岛出入口与路径描述

| 项 | 内容 |
|---|---|
| 行为 | calculateLaneInfo(cycle, context)→RoundaboutDesc：① 前置 cycle.length>=3、cycle[0]===cycle.at(-1)（否则 Preconditions 抛错）；去闭合点得 cycle 顶点。② 入口：cycle 中 inDeg>=2 的顶点，取 adjacencyList 中指向该顶点且 source 不在 cycle 内的第一个 source key（assert）。③ 出口：cycle 中 outDeg>=2 的顶点，取邻接中第一个不在 cycle 内的目标 key（assert）。④ cycleNodes=nodes.get(keyToNodeUid)（assert）；cycleCenter=centroid(cycleNodes)。⑤ 对每个入口：rotated=rotateFromIndex(cycle,entranceIndex)；entranceNode=nodes.get(entranceUid)；按 rotated 顺序，若节点在 withExits 中：exitNode=nodes.get(exitUid)；putIfAbsent(entranceNode.uid,new Map()).set(exitNode.uid,{exitIndex:当前出口序号(每个出口+1), rotateStartIndex:withEntranceIndex, numInnerNodes:rotated.indexOf(node)+1, angle:angleBetweenVectors([entranceNode,cycleCenter],[cycleCenter,exitNode])-toRadians(40)})。⑥ 返回 {cycleNodeUids: cycle.map(keyToNodeUid), paths: Map<entranceUid,Map<exitUid,RoundaboutExit>>}。 |
| 输入 / 输出 | cycle+图+节点 → RoundaboutDesc |
| 公式 / 常量 | 角度偏移 -40°；numInnerNodes=入口到出口（含出口）旋转步数；exitIndex 按 rotated 顺序递增。 |
| 边界 / 错误 | 入口/出口为空→paths 空 Map（合法）；顶点数据缺失→assert。 |
| 样例 | 4 节点环+2 入口→paths.size=2；每入口 2 出口：exitIndex 0/1、rotateStartIndex=入口下标。 |
| 验收 | WP5T/roundabouts.test.ts::roundabouts/lane-info（2 例）；既有 roundabouts/tests/lane-info.test.ts。 |
| 依据 | RND/lane-info.ts:1-131 |

### REQ-GEN-092 prefab 环岛检测（prefab-roundabouts）

| 项 | 内容 |
|---|---|
| 行为 | detectPrefabRoundabouts(tsMapData)→Set<token>：对每个 desc：① circularityByRadius(desc.nodes).score>0.35→skip；② connections=calculateNodeConnections(desc) 值数组；fullyConnected=n>=3 && every exits.length===n；mostlyConnected=n>=4 && every exits.length>=n-1 && count(exits.length===n)>=n/2；皆否→skip；③ laneInfo；对每个输入 lane 的 branch：interior=curvePoints.slice(floor(len/3),-floor(len/3))；turningCons.push(turningConsistency(interior))；path.push(...interior)；④ bounds=getExtent(path)；aspect=|b0-b2|/|b1-b3|（无量纲）；turning=avg(turningCons.score)；score={...circularityByRadius(path)（半径/70 为 game unit）,aspect,turning,conns,allTurns:every dir 1?'positive':every -1?'negative':'mixedOrZero'}；⑤ 拒绝：Number(turning.toFixed(2))<0.79 || meanRadius>70（**game unit**） || aspect<0.7 || aspect>1.3；⑥ 否则若 !path.includes('round') 仅注释（不影响结果）；加入 token。 |
| 输入 / 输出 | prefabDescriptions → Set<token> |
| 公式 / 常量 | 阈值 0.35/0.79/70/0.7/1.3；allTurns 仅诊断。 |
| 边界 / 错误 | 无 lane→path 空（评分 NaN，输入不变量避免）。 |
| 样例 | 真实 us_375→检测出；镜像后 turning≈0.62<0.79→不检测。 |
| 验收 | WP5T/roundabouts.test.ts::roundabouts/prefab-roundabouts（7 例，真实 fixture）。 |
| 依据 | RND/prefab-roundabouts.ts:1-96 |

### REQ-GEN-093 composite 环岛检测：预处理与聚类

| 项 | 内容 |
|---|---|
| 行为 | detectCompositeRoundabouts(graph,tsMapData,options={writeDebugFiles:false})→RoundaboutDesc[]：① toLngLat=usa?fromAtsCoordsToWgs84:fromEts2CoordsToWgs84；② roundaboutPrefabTokens=detectPrefabRoundabouts；tOrXIntersectionPrefabTokens=desc 的 ITEM lane branches 同时含 |angle|<toRadians(5)（straight）与 π/2-|angle|<toRadians(5)（ninety）的 token；③ prefabNodeUids=prefabs 中 token∈两集合的 nodeUids；prunedGraph=graph.entries().filter(([uid])=>!prefabNodeUids.has(uid))；④ adjacencyList=convertToAdjacencyList(prunedGraph)；{graph:collapsedAdjacencyList,collapsedEdges}=collapseDirectedChains；⑤ degrees=computeDegrees；possibleNodeUids：每个 collapsed key，inDeg/outDeg=assert，total=in+out，total>=2 时 nodes.has(uid)? 加入 : unknownNodeUids++；unknown>0→warn；⑥ nodeFeatures=FeatureCollection<Point>：possible uid→point(toLngLat([node.x,node.y]),{nodeUid:hex})；⑦ clustersDbscan(nodeFeatures,(200*20)/1000,{mutate:true})；收集 clusters:Map<clusterId,Set<nodeUid>>（clusterId!=null 才收）；日志 clusters/耗时。 |
| 输入 / 输出 | graph+MappedData → cluster/cycle 中间态 |
| 公式 / 常量 | 容差 5°；DBSCAN 半径 (200*20)/1000=**4 km（map metre 量级；点已投影为 WGS84 lngLat，turf 按 km 近似；不是 game unit）**；投影后聚类；nodeUid 属性小写 hex。 |
| 边界 / 错误 | 空图→空 clusters；噪声点忽略；unknown uid 仅 warn。 |
| 样例 | 4 spokes 环形图→1 cluster（4 junction）；孤立 2 节点可能噪声。 |
| 验收 | WP5T/composite-roundabouts.test.ts::composite roundabout detection（7 例）。 |
| 依据 | RND/composite-roundabouts.ts:54-172 |

### REQ-GEN-094 composite：簇内环检测与 lane-info 生成

| 项 | 内容 |
|---|---|
| 行为 | 对每个 cluster：[clusterId,collapsedClusterNodeUids]：① subGraph：对每个 cluster uid 的 forward/backward key，取 collapsedAdjacencyList.get(startKey)??[] 的 endKey，若 endKey 的 nodeUid 在 cluster 内：取 collapsedEdges.get(startKey+'-'+endKey)??[]（可多条路径），每条路径把中间 key 串起来 addEdge（逐段）；② simpleCycles=findAllSimpleCycles(subGraph,4,30)；③ 每个 cycle：nodeUids=set(cycle.map(keyToNodeUid))；nodes=get；circularityByRadius(nodes).score>0.35→skip；否则 cycles.push；④ 日志 cycles found；⑤ roundaboutCycles=filterCycles(cycles,tsMapData,options)（REQ-GEN-095）；⑥ context={tsMapData,adjacencyList,degrees:computeDegrees(adjacencyList)}；res=roundaboutCycles.map(cycle=>calculateRoundaboutLaneInfo(cycle,context))（用未压缩 adjacencyList’）；⑦ writeDebugFiles 时：uniqueNodeUids→<map>-roundabouts.geojson；nodeFeatures 中 cluster!=null→<map>-clusters.geojson；返回 res。 |
| 输入 / 输出 | clusters → RoundaboutDesc[] |
| 公式 / 常量 | cycle 长度 4..30；复筛阈值 0.35；debug 文件写入进程 cwd（OPEN-02）。 |
| 边界 / 错误 | 空 cluster/subGraph 无边→无环；lane-info 前置由环保证。 |
| 样例 | 合成 8 节点+4 spokes 环→cycles>=1；collinear→复筛 0。 |
| 验收 | WP5T/composite-roundabouts.test.ts（含 writes debug geojson files）。 |
| 依据 | RND/composite-roundabouts.ts:173-292 |

### REQ-GEN-095 filterCycles、compositeScore 与调试输出

| 项 | 内容 |
|---|---|
| 行为 | filterCycles(cycles,tsMapData,options)：① lookups：ferriesByUid=Map<uid,Ferry&{type:ItemType.Ferry}>、companiesByPrefab=Map<prefabUid,CompanyItem>；② 每个 cycle：nodeUids=cycle.map(keyToNodeUid)；hasAdjacent=nodeUids.some((item,i)=>item===nodeUids[i+1])→skip；path=getLineString(nodeUids,tsMapData,lookups)；③ bounds=getExtent(path)；aspect=|b0-b2|/|b1-b3|；turning=turningConsistency(path)；score={...circularityByRadius(path),aspect,turning}；compositeScore=calculateScore(score)；centerPoint=point(toLngLat(score.center),{meanRadius,score:score.score,aspect,turningScore:turning.score,turningDirection:turning.direction,compositeScore})；④ compositeScore<0.55→fails.push，否则 results.push(cycle)+passes.push；日志 classification；⑤ debug：<map>-failedCycles.geojson、<map>-filteredCycles.geojson、<map>-suspect.geojson（passes 中 compositeScore<0.65）、<map>-cycles.json（results,2 空格）。calculateScore：turning.direction!==-1→0；否则 meanRadiusScore(meanRadius)*aspectRatioScore(aspect)*turning.score*(1-circularity.score)。 |
| 输入 / 输出 | cycles → 通过 filter 的 cycles；debug 文件 |
| 公式 / 常量 | 通过阈值 >=0.55；suspect<0.65；方向必须 -1；debug 写 cwd。 |
| 边界 / 错误 | getLineString 断言失败→throw（真实数据应保证）；退化 path→aspect Inf（不校验）。 |
| 样例 | 顺时针圆环→≈0.999；逆时针→0；直线→0。 |
| 验收 | WP5T/composite-roundabouts.test.ts::filterCycles（5 例）。 |
| 依据 | RND/composite-roundabouts.ts:295-413 |

### REQ-GEN-096 roundabouts 输出不变量

| 项 | 内容 |
|---|---|
| 行为 | RoundaboutDesc：cycleNodeUids 唯一、length>=3（不含重复首点）；paths 键=入口 uid、值=出口 uid→RoundaboutExit；RoundaboutExit：exitIndex>=0、rotateStartIndex>=0、numInnerNodes>=1、angle≈angleBetweenVectors-40°；写 JSON 时 bigint→hex、Map→entries、Set→array；读回后 descsIndex 覆盖所有入口 uid（重复时后写覆盖）。 |
| 输入 / 输出 | RoundaboutDesc[] → JSON |
| 公式 / 常量 | angle 偏移 -40°；序列化规则 REQ-GEN-015；descsIndex 规则。 |
| 边界 / 错误 | 空 descs 合法；入口重复跨 desc 时 descsIndex 后者覆盖。 |
| 样例 | 序列化后 paths: [["<entrance>",[["<exit>",{exitIndex:0,rotateStartIndex:1,numInnerNodes:2,angle:-0.7}]]]]。 |
| 验收 | WP5T/commands-map-graph.test.ts::roundabouts command；LIO/roundabouts-data（WP1 测试）。 |
| 依据 | RND/lane-info.ts；LIO/roundabouts-data.ts:12-69；LIO/write.ts:20-40 |

## 10. spritesheet 内部算法规格

### REQ-GEN-097 图标预处理（缩小/白底描边/自动裁剪）

| 项 | 内容 |
|---|---|
| 行为 | 对输入 png 列表（固定资源 7 个：dot.png、dotdot.png、roadwork.png、railcrossing.png、triangle.png、stopsign.png、trafficlight.png + `<inputDir>/icons/<poi.icon>.png` 去重）：① probablyRoadShield = width===height && width>=64；② 若 basename!=='triangle.png' && probablyRoadShield && width>64 → resize(w=64)、shrank.add(name)、modified=true；③ 若 probablyRoadShield && isProbablyWhiteFill(bitmap) → addBorder(image)、bordered.add(name)、modified=true；④ 若 !modified → autocrop()，宽或高变化→modified=true；⑤ modified → 写临时文件 os.tmpdir()/basename（断言以 .png 结尾）并加入 allPngs+preprocessedPngs；否则 allPngs 用原路径；⑥ 日志 shrank/bordered 数量与名单。isProbablyWhiteFill：bytesPerRow=width*4；midX=round(width/2)*4；逐行 readUint32BE(i*bytesPerRow+midX)，仅 alpha(x&0xff)===0xff 的像素进入数组；返回 first4.every(===0xffffffff) || slice(0,-4).every(===0xffffffff)（即前 4 个或“去掉最后 4 个后的全部”为白）。addBorder：original=image.clone()；mask=image.clone()，mask 全像素 RGB 置 0；在 (-1..1)^2 九个偏移把 mask composite 到 image（1px 黑边）；original.resize({w:width-2,h:height-2}) 后 composite 到 (1,1)。 |
| 输入 / 输出 | png 路径列表 → 预处理列表 |
| 公式 / 常量 | 64px；白色 0xffffffff；alpha 0xff；描边 1px；triangle.png 不缩小（可描边/裁剪）。 |
| 边界 / 错误 | 任一 png 缺失→error 列出后 throw；损坏 png→Jimp 抛错；临时文件打包后删除。 |
| 样例 | 100×100 白底方形→缩小 64+描边；20×20 透明边框→autocrop 后进 preprocessed。 |
| 验收 | WP5T/commands-spritesheet.test.ts::packs sprites...（bigshield/padded 分支断言）。 |
| 依据 | CMD/spritesheet.ts:89-230,232-282 |

### REQ-GEN-098 打包、坐标表与输出

| 项 | 内容 |
|---|---|
| 行为 | pack(allPngs)（bin-pack）→{width,height,items:[{x,y,width,height,item}]}；sheet=new Jimp({width,height})；每个 item：Jimp.read(item.path)，sheet.blit({src,x,y})；coordinates[path.parse(item.path).name]={x,y,width,height,pixelRatio:2}；清理临时 png；image=await sheet.getBuffer('image/png')；命令写 4 文件（REQ-GEN-019）。 |
| 输入 / 输出 | 预处理 png → PNG Buffer + 坐标表 |
| 公式 / 常量 | 坐标单位=像素；pixelRatio=2；图标名=文件名去扩展名；sheet 尺寸由 bin-pack 决定。 |
| 边界 / 错误 | 空输入→bin-pack 可能 0×0（OPEN-05）；Jimp 写失败→throw。 |
| 样例 | 4 图标+7 资源→sprites.json 至少 4 键，pixelRatio=2。 |
| 验收 | WP5T/commands-spritesheet.test.ts（3 例）。 |
| 依据 | CMD/spritesheet.ts:89-155 |

## 11. 共享依赖算法规格（libs/map、libs/io 中被 generator 直接消费）

### REQ-GEN-099 toMapPosition（prefab 局部坐标 → 游戏坐标）

| 项 | 内容 |
|---|---|
| 行为 | toMapPosition(position,prefabItem,prefabDescription,nodes)：origin=desc.nodes[prefabItem.originNodeIndex]；originNode=assert(nodes.get(prefab.nodeUids[0]))；prefabStart=translate(originNodePos,[-origin.x,-origin.y])；rotation=originNode.rotation-origin.rotation；返回 rotate(translate(position,prefabStart),rotation,originNodePos)。 |
| 输入 / 输出 | 局部 (x,y) → 游戏坐标 |
| 公式 / 常量 | 平移到原点节点后绕之旋转；rotation 差。 |
| 边界 / 错误 | originNodeIndex 越界/节点缺失→assert。 |
| 样例 | originNode=(100,100,rot0)、origin desc=(0,0)→局部 (10,20)→(110,120)。 |
| 验收 | graph/map/prefab-curves 测试间接覆盖；WP2T/prefabs.test.ts（WP2 域）。 |
| 依据 | LM/prefabs.ts:33-49 |

### REQ-GEN-100 calculateLaneInfo / calculateNodeConnections

| 项 | 内容 |
|---|---|
| 行为 | ① calculateLaneInfo(desc):Map<nodeIndex,Lane[]>：为每个 desc node 建 key（无 inputLanes→空数组）；每个 inputLaneIndex→getLane：断言 navCurves[idx].prevLines.length===0（消息 `inputLaneIndex must refer to a starting navCurve`）；getCurvePaths 递归沿 nextLines 找终止曲线（终止=曲线 index 出现在某节点 outputLanes；seen 曲线→[]）；每条路径：curvePoints=逐曲线 toSplinePoints 拼接后 turf.simplify(tolerance=0.1,mutate:true)；branch={curvePoints,targetNodeIndex:endingNodeIndex,angle:angleBetweenVectors(first2,last2),semaphoresEncountered,trafficRulesEncountered}。② calculateNodeConnections(desc):Map<startNodeIndex,endNodeIndex[]>：每个 node 的每个 inputLane→endingNodeIndices（去重），仅含 inputLanes 的节点出现在 Map。 |
| 输入 / 输出 | desc → 车道分支图/节点连接 |
| 公式 / 常量 | simplify tolerance 0.1；angle 由路径首 2/末 2 点向量夹角；终止=outputLanes。 |
| 边界 / 错误 | 非起始曲线→Preconditions 抛错；循环→该路径 []；无 navCurves→空数组。 |
| 样例 | us_16→6 branches angle 全 0；us_375→16 branches 含 ±π/2。 |
| 验收 | WP5T/roundabouts/graph-synthetic 依赖；WP2T/prefabs.test.ts（WP2 域）。 |
| 依据 | LM/prefabs.ts:519-802 |

### REQ-GEN-101 toRoadStringsAndPolygons（prefab → 道路串/多边形）

| 项 | 内容 |
|---|---|
| 行为 | 输入 desc→{roadStrings,polygons,isVJunction,connections}：① mapPoints 分 road/polygon；② 道路段：对每个 road point 用 neighbors 生成去重无向段；段 offset=较邻近转发数较少者为 min（规则见 LM/prefabs.ts:118-130）；③ 道路串：串接/并流（canBeJoined：offset 相等、共享端点<1 等；canBeParallelified：offset>0 且至少一端 offset 非 0；parallel 偏移 halfOffset=p.offset/2+(toNumber(lanesLeft)/2)*4.5（4.5 为 **game unit** 车道宽）；V 型标记 fuse）；④ 后处理平行串端点吸附（距离<3，首/尾中点）；⑤ 多边形：按 neighbors 遍历闭环，zIndex=(roadOver?10:0)+colorZIndexes[color]；按 zIndex 升序；⑥ connections=calculateNodeConnections→Record；⑦ isVJunction=polygons.length===0 && roadStrings.length===2 && every(rs.fuse)。 |
| 输入 / 输出 | PrefabDescription → road strings/polygons 等 |
| 公式 / 常量 | 距离阈值 1/2/3/5（**game unit**）；halfOffset 4.5/2（4.5 为 game unit；2 为除数）；colorZIndexes（Road=3,Light=0,Dark=2,Green=1,NavRed=99,NavGreen=98,NavBlue=97,NavYellow=96,NavPurple=95）；roadOver +10。完整算法 LM/prefabs.ts:95-640；P3 黄金样本=WP5T/fixtures/prefab-fixtures.ts、roundabout-prefabs.ts 的真实 desc 及 WP2T/prefabs.test.ts 断言。 |
| 边界 / 错误 | 孤立点/邻居缺失→空串/空多边形；V 型判定需 polygons 空且恰 2 条 fuse 串。 |
| 样例 | d_farm_grg→14 polygons/0 roads；d_oil_gst3→1 road/0 polygon；us_16→2 roads,isVJunction=false。 |
| 验收 | WP5T/geo-json-map-prefabs（v-junction）；WP2T/prefabs.test.ts（WP2 域）。 |
| 依据 | LM/prefabs.ts:95-640,804-1086 |

### REQ-GEN-102 graph/roundabouts 输入读取契约

| 项 | 内容 |
|---|---|
| 行为 | ① readGraphData(dir/FileSource,map)：读 `<map>-graph.json`；reviver：graph→Map<bigint,Neighbors>（条目 [hexUid,neighbors]）、serviceAreas→Map<bigint,ServiceArea>、facilities 数组→Set、uid/*Uid hex→bigint；控制台 `reading <map> graph data...`、`<N> graph nodes`、`<N> service areas`。② readRoundaboutsData(dir/FileSource,map)：读 `<map>-roundabouts.json`；reviver：prefabTokens 数组→Set、paths→Map<bigint,Map<bigint,RoundaboutExit>>、cycleNodeUids hex 数组→bigint[]；计算 descsIndex:Map<bigint,number>（遍历 descs 的 paths keys→desc 下标）；日志三条。 |
| 输入 / 输出 | JSON 文件 → GraphData/RoundaboutData |
| 公式 / 常量 | 文件名固定；FileSource 支持目录与 zip（zip 按 basename 解析）。 |
| 边界 / 错误 | 缺失/非法 JSON→抛错；非法 hex→断言；paths 结构异常→类型断言失败。 |
| 样例 | writeGraphFile 产物可被 readGraphData 往返；roundabouts 读回 descsIndex 覆盖全部入口。 |
| 验收 | WP5T/commands-map-graph 命令往返；WP1 LIO 测试；REQ-MAP 输入契约。 |
| 依据 | LIO/graph-data.ts:1-55；LIO/roundabouts-data.ts:1-69；LIO/file-source.ts:22-47 |

## 12. 非功能需求

### REQ-GEN-103 确定性与幂等性

| 项 | 内容 |
|---|---|
| 行为 | ① 同输入+参数、同平台重复执行→输出文件字节一致（确定性）。除 check-graph 的随机 originCompany 与日志时间戳外无随机源；Map/Set 遍历顺序=插入顺序（=输入 JSON 数组顺序）；额外排序遵循 REQ-GEN-082（extra-labels JSON）。② 重复执行覆盖写同一文件（幂等）；不追加、不因存在而失败。③ Math.random 仅 check-graph 选起点；Date.now 仅日志/进度。 |
| 输入 / 输出 | 输出字节 |
| 公式 / 常量 | 产物中无时间戳/随机 id；输出只写固定文件名。 |
| 边界 / 错误 | 输入 Map 顺序不同→feature 顺序不同（输入即契约）；并发同目录不保证安全（无锁，最后写者胜）。 |
| 样例 | 连续两次 map -t geojson 产物 diff 为空。 |
| 验收 | P1-WP5 断言结构/值（未断言字节 hash）；P3 应补“同输入两次产物 hash 相等”测试。 |
| 依据 | 各 handler/write；GR/check-graph.ts:42 |

### REQ-GEN-104 性能、内存与平台

| 项 | 内容 |
|---|---|
| 行为 | Node.js（root engines node>=24.13.0）；仅 fs/os/path/child_process 等跨平台 API；无 process.platform 分支。性能基线（本机 macOS arm64、真实 ATS parser 数据）：全量 readMapData+generateGraph ~5.3s（graph 66,656 节点、serviceAreas 571、debug 274,758 features）；2.5km 聚焦 map 转换 ~1.7s；全量产物 graph.json 38MB、map.geojson 33MB（只读证据）。内存峰值未量化（P6/P4 需测）。 |
| 输入 / 输出 | CLI 进程/输出大小 |
| 公式 / 常量 | 真实数据规模：nodes 304,150、roads 41,675、prefabs 17,702、mapAreas 8,008、pois 4,411；建议内存 2GB 内（P6 目标）。 |
| 边界 / 错误 | 超大数据未验证；tippecanoe 失败→exit 1；并发见 REQ-GEN-103。 |
| 样例 | graph 命令全量 ~6s 内完成；P1 要求单测试文件 <60s。 |
| 验收 | WP5T/graph-real.test.ts（全量图，实测 ~4-5s）；其余小数据。 |
| 依据 | GR/graph.ts；GJ/map.ts；真实数据快照 |

### REQ-GEN-105 容错与降级（真实安装数据不一致）

| 项 | 内容 |
|---|---|
| 行为 | ① 道路/节点 item 不一致：跳过该边并累计 inconsistentRoadLinks（REQ-GEN-043），不中断。② prefab 无 description：删除并 warn（REQ-GEN-030）。③ road/prefab 引用不存在节点：assert 抛错（不降级，exit 1）。④ 未知 dlc guard 值：warn；按“不可选”过滤道路/prefab。⑤ island company 无邻居：抛错。⑥ check-graph 路由失败：记录 unrouteable+warn，不失败。 |
| 输入 / 输出 | 不一致数据→日志/跳过/抛错 |
| 公式 / 常量 | 策略是 P5 行为对照口径（同损坏输入同结果/退出码）。 |
| 边界 / 错误 | 无法降级的数据错误必须 exit 1 且错误可诊断。 |
| 样例 | 删 DLC 道路→graph 仍生成+skipped 日志；删节点保留道路→assert exit 1。 |
| 验收 | WP5T/graph-synthetic DLC filtering/special cases；commands-map-graph inconsistent road links。 |
| 依据 | GR/graph.ts:126-153,1225-1231；GR/check-graph.ts；REQ-GEN-006 |

## 13. 已知缺陷与清理候选（转 REQ-BUG / REQ-CLEANUP）

### 13.1 清理候选（死代码/不可达防御代码；P1-WP5 已按行豁免，P2 从需求中移除、不进入 Go 实现）

| 编号 | 位置 | 证据 | 处理 |
|---|---|---|---|
| REQ-CLEANUP-GEN-001 | RND/graph.ts:41-62 `pruneDeadEnds()` | 未导出且全仓零调用（`grep -rn pruneDeadEnds` 仅定义） | P2 删除 |
| REQ-CLEANUP-GEN-002 | GJ/map.ts:428-429,471-476,531-532,896-897 | prefabToFeatures 只返回两种 Feature、non-empty quadtree find 必有返回、canMove 两布尔组合穷尽、heads/tails 无重复引用 | P2 删除 |
| REQ-CLEANUP-GEN-003 | CMD/search.ts:143,165-166,339-340,416-423,539 | map 联合类型 default；165-166 与 createSpatialIndices 内同一检查重复；groupBy 同谓词保证；rtree 只收录相等 country id；Poi 联合 default 被 io 先拒 | P2 删除 |
| REQ-CLEANUP-GEN-004 | GJ/achievements.ts:67-68 | buildDlcGuardSpatialIndex 恒返回 PointRBush（仅非法 map 抛错），null 检查不可达 | P2 删除 |
| REQ-CLEANUP-GEN-005 | GR/graph.ts:619-622,870-872,1068-1071,1095-1097,1363-1364 | map 仅 usa/europe；graph entry 仅在 hasNeighbors 时创建且此后只增边；getItem 仅返回 Road/Prefab/Company 且均被 switch 处理 | P2 删除 |
| REQ-CLEANUP-GEN-006 | RND/cycles.ts:47,63,94,104 的 `??` 右值 | Johnson 算法不变量：graph.keys() 的 get 恒有值；subgraph 预先为 nodes[sIdx..] 建 key 且邻居按 indexMap>=sIdx 过滤 | P2 删除兜底 |
| REQ-CLEANUP-GEN-007 | RND/composite-roundabouts.ts:201 `?? []` | 所有 collapsed adjacency 边均由 addEdge 与 collapsedEdges 成对写入 | P2 删除兜底 |
| REQ-CLEANUP-GEN-008 | RES 未使用资源：countries.geojson、states.geojson、water.geojson、trucksim-overrides.json、ats-achievements.json、ets2-achievements.json | 全仓库 TS/MJS 无引用（grep 仅 villages CSV / ne populated places / pngs 被使用） | 产品确认后 P2/P6 删除或说明用途 |
| REQ-CLEANUP-GEN-009 | GJ/map.ts divider 构建后不输出（`:235-258` + `:665` 注释） | dividerFeatures 从未加入 features | 产品确认是否应输出（若是则补 REQ，否则删除构建） |
| REQ-CLEANUP-GEN-010 | CMD/map.ts `if (types.includes('pmtiles')||types.includes('mbtiles')) {}` 空块（TODO verify tippecanoe） | 无行为 | P2 删除或实现校验需求 |

### 13.2 缺陷候选（P5 需行为对照；修复需产品确认）

| 编号 | 位置 | 现象 | 影响 | 建议 |
|---|---|---|---|---|
| REQ-BUG-GEN-CAND-001 | CMD/footprints.ts handler | **忽略 `--dryRun`**：dryRun 时仍写 geojson/瓦片并调用 tippecanoe | CLI 契约不一致（与 map/contours/graph 的 dryRun 语义冲突）；可能误写用户目录 | 修复为与 map/contours 一致；修复前 P3 按当前行为测试并在需求注明（REQ-GEN-005/022 已标注） |
| REQ-BUG-GEN-CAND-002 | GJ/achievements.ts:291-293 routesToPoints | `[r.fromCity,r.toCity].filter(([from,to])=>cities.has(from)&&cities.has(to))` 把字符串解构为首字符，导致 cs 恒为空、USA 特殊运输 guard 计算为死代码；若执行 `cities.get(t)` 会拿单字符 token | achievement specialTransport 的 dlcGuard 恒为 0（usa）；相关分支不可达 | 修复 filter 为对字符串整体判断；P3 按修复后需求或标注为已知缺陷 |
| REQ-BUG-GEN-CAND-003 | GJ/achievements.ts:249-253 eachDeliveryPoint | `assert(set.size===1)` 未处理 guard 0（空集合，base-map 州如 California） | 含 CA 城市的 eachDeliveryPoint 成就转换崩溃（exit 1） | 与 routesToPoints 一样对 size 0 返回 0 |
| REQ-BUG-GEN-CAND-004 | GR/graph.ts:1153-1155 | inconsistentRoadLinks 为模块级累加计数，不随 generateGraph 重置；graph 命令日志依赖该全局值 | 同一进程多次调用（库用法/测试）计数累积；CLI 单次运行无影响 | 改为每次 generateGraph 局部计数并返回 |
| REQ-BUG-GEN-CAND-005 | GR/graph.ts:1225-1231 vs 真实缺失 DLC 数据 | 缺 DLC 时道路与节点引用不一致的边被跳过（设计如此），但整图仍可能产生 unreachable 子图（源码 TODO 记录） | 导航可能无法到达部分节点（不失败） | P5 回归验证可达性；如需保证全连通需产品决策 |

## 14. 输出文件总表（命令 → 文件/格式）

| 命令 | 输出文件（相对 outputDir，另有说明除外） | 格式/schema | 备注 |
|---|---|---|---|
| map | `{ats,ets2}.geojson`；`{ats,ets2}.{pmtiles,mbtiles}` | GeoJSON：MAP §3.3/REQ-MAP-003..015；瓦片：tippecanoe 产物 | 临时 geojson/tiles 在 os.tmpdir() 并在成功后清理 |
| graph | `{map}-graph.json`；`{map}-graph-demo.json`；`graph-debug.geojson` | graph：MAP §3/REQ-MAP-016..018；demo：REQ-GEN-052；debug：REQ-GEN-049 | debug 即使 dryRun 也写 |
| roundabouts | `{map}-roundabouts.json`；debug=true 时另写 6 个文件到 **cwd** | REQ-GEN-020/096；debug 文件 REQ-GEN-094/095 | debug 路径 quirk 见 OPEN-02 |
| spritesheet | `sprites.png`、`sprites@2x.png`、`sprites.json`、`sprites@2x.json` | REQ-GEN-098 / MAP §3 REQ-MAP-019 | @2x 与 1x 内容相同 |
| extra-labels | `extra-labels.geojson` 或 `extra-labels.json` | REQ-GEN-021/081/082 | 无 outputDir 时 dry run |
| footprints | `{ats,ets2}-footprints.geojson`；`{ats,ets2}-footprints.{pmtiles,mbtiles}` | REQ-GEN-022/087 | dryRun 被忽略（BUG-CAND-001） |
| contours | `{ats,ets2}-contours.geojson`；`{ats,ets2}-contours.pmtiles` | REQ-GEN-023/085 | — |
| achievements | `{ats,ets2}-achievements.geojson` | REQ-GEN-024/075..079 | — |
| search | `{ats,ets2}-search.geojson` | REQ-GEN-025/083/084 | usa 必须 --extraLabels |
| data-subset | `{map}-{key}.json`（25 个）+ `{map}-version.txt`（若存在） | REQ-GEN-026 | 文件名=输入名 |
| ets2-villages | `ets2-villages.geojson` | REQ-GEN-027 | 仅 europe 数据；读 RES CSV |
| prefab-curves | `{map}-prefab-curves.geojson` | REQ-GEN-028/086 | — |

## 15. resources 参考数据（RES）用途

| 文件 | 用途 | 引用处 |
|---|---|---|
| `ne_10m_populated_places_simple.geojson` | 城市 scaleRank/capital（REQ-GEN-065/066/080）；来自 Natural Earth，字段 scalerank/featurecla/adm1name/namealt/iso_a2/sov0name | GJ/populated-places.ts:60-88 |
| `villages-in-ets2.csv` | ETS2 村庄/城镇（REQ-GEN-027/084）；`;` 分隔，表头 `name;countryCode;xCoord;yCoord;zCoord;notes` | CMD/ets2-villages.ts:35-105 |
| `dot.png`、`dotdot.png`、`roadwork.png`、`railcrossing.png`、`triangle.png`、`stopsign.png`、`trafficlight.png` | spritesheet 资源图标（REQ-GEN-097） | CMD/spritesheet.ts:100-108 |
| `usa-labels-meta.json`（**仓库中不存在**） | extra-labels 默认 metadata（REQ-GEN-082/021）；命令行可替换 | CMD/extra-labels.ts:24-27,84-118 |
| `countries.geojson`、`states.geojson`、`water.geojson`、`trucksim-overrides.json`、`ats-achievements.json`、`ets2-achievements.json` | **无代码引用**（清理候选 REQ-CLEANUP-GEN-008） | grep 全仓 |

## 16. 错误与退出码汇总（详见 REQ-GEN-006）

| 场景 | 行为 | 退出码 |
|---|---|---|
| 缺少所需 parser JSON 文件 | error 日志列出缺失文件清单 | 1（process.exit(1)） |
| focusCity 不存在 | error `unknown focus city <c>` | 2（process.exit(2)） |
| yargs 参数/choices/conflicts/demandOption/.check 校验失败 | 打印 usage/错误 | 1 |
| `--help` | 打印帮助 | 0 |
| handler 断言/外部进程/IO 失败 | 未捕获异常堆栈 | 1 |
| 命令成功（含 dryRun；含 check-graph 有 unrouteable） | 日志 done | 0 |
| 无命令 或 多命令 | 错误+usage | 1 |

## 17. 未决问题（P2 需求评审需确认）

| 编号 | 问题 | 影响 | 建议 |
|---|---|---|---|
| REQ-GEN-OPEN-01 | contours 空 points（min/max ±Infinity、levels=-Infinity）行为未定义，会因 boxes[0] undefined 抛错 | CLI 对空 elevation 数据的健壮性 | 定义：输出空 FeatureCollection 或明确错误+exit 码；补 P3 测试 |
| REQ-GEN-OPEN-02 | roundabouts debug 文件写到**进程 cwd** 而非 outputDir（composite 源码相对路径） | 用户目录污染；测试需 chdir | 建议改为写 outputDir（P2 决策，属行为变更需 P5 对照） |
| REQ-GEN-OPEN-03 | inconsistentRoadLinks 全局累积计数（REQ-GEN-043/ BUG-CAND-004） | 库用法/测试语义 | 建议改为每次 generateGraph 局部计数 |
| REQ-GEN-OPEN-04 | prefab 道路类型推断在 roadQuadTree 为空且 allowUnknownRoadType=true 时对 undefined 调 distance 崩溃（防御缺失） | 极端空图/裁剪数据 | 定义为空→unknown 并继续（或明确错误） |
| REQ-GEN-OPEN-05 | spritesheet 空输入（无任何 poi/图标）时 bin-pack/0×0 行为未定义 | 极端数据 | 定义空图集或错误 |
| REQ-GEN-OPEN-06 | extra-labels `hasKnownCountryCode` 对 ETS2 细分码（如 DE-BY）不剥离前缀 → 视为未知国家而丢弃/无效 | ETS2 标签有效性 | 定义 ETS2 细分码支持策略或明确不支持 |
| REQ-GEN-OPEN-07 | `search` 的 scenery feature `type:'scenery'` 不在 `SearchProperties` 联合类型中（实现用 as 断言） | 类型契约不一致 | P2 接口补齐 scenery 变体 |
| REQ-GEN-OPEN-08 | data-subset 输出 Map 的 values 顺序=输入顺序未做显式排序；check-graph 的随机起点/worker 参数未在需求固化（路由算法属 REQ-NAV/REQ-MAP） | 降级数据一致性 | P3 明确是否要求稳定排序；check-graph 路由行为引用 REQ-NAV 规格 |

## 18. 验收与追踪

- P1-WP5 测试（`GEN/**/tests/*.test.ts`，21 个测试文件、~237 用例）与 REQ 的映射、以及每条 REQ 的 P3 计划测试 ID（TBD-GEN-NNN）见 **`TRACEABILITY-GEN.md`**；本文每条 REQ 的“验收”行给出该映射的主要测试组。
- 免/清理项对应 P1 `src/coverage-exemptions.json` 中 generator 的 7 条豁免（REQ-CLEANUP-GEN-001..007）。
- 本文 REQ 总数 105；其中数据契约类以 MAP 为权威（REQ-MAP-003..019），本文补充算法与常量；P3 测试需同时覆盖 MAP 中的产物 schema 断言（已在 WP5 测试中实现）。

## 19. 维护规则

1. REQ 文案任何变化需同步 `TRACEABILITY-GEN.md`（同一提交）；P3 起 TBD-GEN-NNN 固化为实际 Go 测试名。
2. 新增 REQ 编号顺延（REQ-GEN-106 起），不复用/删除编号；缺陷/清理编号独立（REQ-BUG-GEN-CAND-*、REQ-CLEANUP-GEN-*）。
3. P2 评审确认 OPEN-01..08 后，把结论回填到对应 REQ 或新增 REQ；与 MAP 冲突时以 P2 评审结论为准，并同步两文档。
4. 若实现与原行为出现不可调和差异，登记 REQ-BUG-GEN-CAND-* 并在 P5 行为对照中逐项决策（修复 vs 记录为产品变更）。
