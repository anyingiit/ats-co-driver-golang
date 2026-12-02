# P4 前置设计：Go 打图工具链（parser + generator）实现设计

| 项目 | 值 |
|---|---|
| 状态 | **P4-prep 设计（proposal，待 lead 评审；不写代码）** |
| 编写 | 2026-12-03，generator agent（task-78；基于 P1-WP4/WP5、P2-W2f/W3f 与真实数据基线） |
| 目标 | 定义 P4 clean-room 仓库中 parser + generator 的 Go 包结构、关键技术映射（hashfs/GDeflate/CityHash、SII/3nk、PMG/PPD/DDS/TOBJ、sector、投影/几何、GeoJSON/graph/roundabouts/spritesheet）、第三方依赖允许清单、性能目标、P5 黄金对照与迁移/测试策略 |
| 输入依据 | `00-master-plan.md` §2/§3.2/§4/§5；ADR-001/002/008/009/013；`04-requirements/REQ-PARSER.md`（273 REQ）、`REQ-GEN.md`（105 REQ）、`REQ-MAP.md`（52 REQ）；`05-interfaces/parser.ts`（216 声明）、`generator.ts`（124 ifaces）、`map-data.ts`（88 数据类型）、`libs.ts`；`INTERFACE-MAP-PARSER/GEN/LIBS/MAPDATA.md`；`06-go-design/cli-lifecycle.md`（ADR-013 产品形态/CLI）、`build-system.md`（仓库/模块/许可）；P1 报告 `reports/wp-4-parser.md`、`reports/wp-5-generator.md`、`reports/phase-1-report.md`；P2-W3 报告 `reports/p2-w3-parser.md`、`reports/p2-w3-generator.md` |
| 读者 | lead（评审/批准决策）、P4 实现者、P3 clean-room 测试作者、P5 回归执行者、P6 跨平台负责人 |
| 范围 | parser 全链路（.scs→SII/二进制→MapData/DefData JSON + icons）、generator 12 子命令（graph/map/spritesheet 为产品可达，其余保持 CLI 契约）、共享数据/几何/索引/序列化库；**不含** server/launcher/plugin/web（见 cli-lifecycle.md）、构建/打包（见 build-system.md）、游戏 .scs 获取 |
| 写作用域 | 仅本文件 |

## 0. 摘要与推荐决策

**推荐形态：与 ADR-013/cli-lifecycle 一致的“单 Go 二进制 + `tools parser` / `tools generator` 子命令”；parser 与 generator 在 clean-room 仓库中各为独立 internal 包，仅共享 `internal/mapdata`（数据契约）与 `internal/libs`（几何/索引/JSON/IO）；全部核心算法用标准库 + 少量 allowlist 依赖实现，产品不引入 cgo、不依赖 Node/native addon。**

| 编号 | 决策点 | 推荐 | 备选/代价 | 状态 |
|---|---|---|---|---|
| PG-01 | 目录/包命名 | `internal/parser` + `internal/generator` + `internal/mapdata` + `internal/libs`（本任务卡命名）；与 cli-lifecycle §6 的 `internal/tools/{parser,generator}` 为同一实现，仅目录前缀差异 | 采用 `internal/tools/*`（closer to ADR-013 布局）：对产品行为无影响，需 lead 统一（D-PG-01） | 推荐本任务卡；待定 |
| PG-02 | hashfs 哈希 | **vendor 纯 Go CityHash64 端口**（CityHash 1.0.2，MIT）+ 原生 addon 导出的测试向量 + 真实归档全量校验；不依赖 cgo | `github.com/go-faster/city`（MIT）：算法版本/实现细节需逐字节核对，仍要 golden 向量；若核对通过可替换 vendor | 推荐 vendor；备选库需 spike |
| PG-03 | GDeflate 解压 | **纯 Go 端口 NVIDIA GDeflate 解码器**（Apache-2.0，参照 libdeflate 的 `gdeflate_decompress_template.h` 的 32-stream/deferred-copy 语义，clean-room 规格实现）+ 真实 .scs 全量字节对照；P4-M1 spike 作为硬门禁 | cgo 包装 vendored libdeflate（C，Apache-2.0）：实现最快，但破坏 CGO_ENABLED=0 跨平台静态编译与可复现性，不作为产品方案 | 推荐纯 Go；spike 失败再上报 |
| PG-04 | SII 解析 | 手写字节 lexer + 递归下降 decoder（直接产出有序 JSON 值 → 类型化结构）；不引入 parser generator/AST 框架 | chevrotain 等价 Go 库（participle/goyacc）：语法小但错误语义/性能控制难，增加依赖 | 推荐手写 |
| PG-05 | SII schema 校验 | 类型化 Go struct + 手写 validator（`schema` 包，与 map-data 字段一一对应）；AJV/schema JSON 仅保留在 P5 对照夹具，不进入产品 | 运行时 JSON-Schema 库（santhosh-tekuri/jsonschema/v6，Apache-2.0）：多一个运行期依赖，且无法 100% 复刻 ajv transform 语义 | 推荐手写 |
| PG-06 | 二进制格式 | `encoding/binary` + 手写 offset reader；PMG/PPD/sector/TOBJ/DDS 按 REQ-PARSER-BIN/SEC 布局声明 Go struct（定长字段手工读取，不用反射框架） | restructure/binary-parser 等价库（如 `github.com/...`）：引入泛型/反射开销与不相容的错误语义 | 推荐手写 |
| PG-07 | DDS/PNG/图标 | 自研 DDS 解码（BC3/DXT5、未压缩 BGRA、SDF 平滑）、std `image/png` 编码；不依赖 dxtn/pngjs | 第三方 DDS 解码库：可减少 BCn 代码，但需核对 mip/格式/像素序；BC3 路径仅 ~150 行，自研更可控 | 推荐自研 |
| PG-08 | spritesheet/Jimp | std `image` + 自研 resize/autocrop/blit/composite；**bin-pack 1:1 端口**（坐标表必须逐项一致）；PNG 编码器允许字节不同（像素级对照） | 引入 Go 图像库（imaging/gg）：Jimp 算法差异更难控制；像素/坐标一致性仍需 golden | 推荐自研；像素策略见 D-PG-06 |
| PG-09 | 投影/几何 | 自研 LCC（Clarke 1866 authalic sphere，参数取自 def/climate.sii，见 REQ-MAP/REQ-GEN-016）+ turf 等价函数清单（lineOffset/simplify/dbscan/helpers）；不引入 proj4/cgo | `github.com/everystreet/go-proj`/`pebbe/go-proj-4`（cgo PROJ）：引入 cgo 与 PROJ 数据，违背单二进制目标；纯 Go 投影库未验证 LCC 参数一致性 | 推荐自研 + golden 向量 |
| PG-10 | 空间索引 | 自研静态 STR R-tree（rbush 语义：bulk load、knn、bbox search）+ d3-quadtree 语义等价（最近点/半径/插入序 tie-break）；不引第三方 | `github.com/tidwall/rtree`（MIT）：可作参考/备选，但 tie-break 与 d3-quadtree 不一定一致，P5 diff 风险 | 推荐自研；备选库仅参考 |
| PG-11 | GeoJSON/JSON 编码 | `encoding/json` + `jsonx` 包：bigint→小写 hex、ECMAScript Number→string 精确格式（Ryu 最短位数 + JS 指数/小数阈值）、`SetIndent("", "  ")`、`SetEscapeHTML(false)`、无尾随换行、键序按 struct/显式顺序；GeoJSON 用逐行手写 writer（REQ-GEN-014） | Go 默认 float 格式与 JS 不一致（如 1e-07 vs 1e-7）→ 必须自研 float 格式；第三方 JSON 库不能解决该契约 | 推荐自研 jsonx |
| PG-12 | CLI 解析 | `spf13/pflag`（BSD-3，allowlist）+ `internal/cli` 兼容层实现 yargs 语义（alias/choices/conflicts/demandOption/array/coerce/默认值/退出码）；`--help` 文本允许措辞差异但语义一致 | cobra（Apache-2.0）：help 框架差异大；手写 POSIX 解析：alias/组合短参易错 | 推荐 pflag + 兼容层 |
| PG-13 | 参考数据/resources | `go:embed` 嵌入 **generator 实际使用**的 resources：`ne_10m_populated_places_simple.geojson`（7.3MB）、`villages-in-ets2.csv`（12KB）、7 个 sprite 固定 png；REQ-CLEANUP-GEN-008 的未使用 resources（countries/states/water/trucksim-overrides/achievements）**不嵌入**；支持 `CODRIVER_RESOURCES_DIR` 覆盖 | 全部嵌入：+1.1MB 无用途资产/许可负担；P5 需记录 | 推荐 |
| PG-14 | 性能目标 | P5 非回归硬门禁：wall ≤ P1×1.05、peak RSS ≤ P1×1.15（同机同数据）；P4 设计目标见 §5（parser ≤40s/≤2.5GB；graph ≤2.5s/≤0.9GB；map ≤4.5s/≤1.2GB；spritesheet ≤1.2s/≤0.25GB） | 直接复刻 P1 性能（不优化）：退化为“仅换语言”，不满足 NFR 期望 | 推荐；预算需 lead 批准 |
| PG-15 | 数据表完整性 | DLC guard 表、CountryId→guard、company 分支后缀表、label metadata 等**代码内常量表**必须先补入 REQ-MAP/REQ-GEN 附录或 map-data.ts（见 §9 阻塞项）；P4 不得读原 src | P4 反推/猜测表：正确性风险（guard 错→地图元素丢失） | **P2 阻塞项（D-PG-08）** |

**P4 执行原则**：parser 先于 generator（generator 输入是 parser 输出）；每个里程碑以“P5 同数据对照 golden diff + 性能预算 + 许可 notices”三条件放行；TS 原实现保留至 P5 签收，不做双写。

## 1. 背景、输入与约束

### 1.1 从 Node 工具链到 Go 的变化（实现视角）

| 维度 | P1（Node/TS） | P4（Go） |
|---|---|---|
| 入口 | `packages/clis/parser/index.ts`、`.../generator/index.ts`（yargs） | `ats-co-driver tools parser ...` / `tools generator <12 子命令>`（ADR-013；CLI 契约逐项保持） |
| 原生 addon | `cityhash.node`（CityHash64）、`gdeflate.node`（libdeflate GDeflate） | **无 addon**：纯 Go CityHash64 端口 + 纯 Go GDeflate 解码（PG-02/03） |
| .scs | restructure 结构体 + `zlib.inflateSync` | `encoding/binary` 手写 reader + `compress/zlib` |
| SII | chevrotain 词法/语法 + visitor → JSON + ajv schema | 手写 lexer/递归下降 → 有序值 → 类型化 struct + 手写 validator（PG-04/05） |
| 二进制 | restructure/binary-parser + 版本化 struct | 手写定长/偏移读取；版本 switch 显式（PG-06） |
| 图像 | dxtn(DDS)/pngjs/jimp/bin-pack | 自研 DDS + std image/png + 自研 resize/composite + bin-pack 端口（PG-07/08） |
| 地图数学 | proj4/turf/rbush/d3-quadtree/d3-tricontour/polygon-clipping | 自研 LCC/turf 等价/R-tree/quadtree 等价；tricontour 与 polygon-clipping 按 spike 决策（PG-09/10，§4） |
| 并发 | 单线程 + tinypool（check-graph 路由 workers） | 确定性 worker pool（解析可并行、结果按固定顺序归并）；路由 workers 用 goroutine+semaphore |
| JSON | JSON.stringify（bigint 全局 toJSON） | encoding/json + `jsonx`（bigint hex、JS 数字格式、2 空格、无尾随换行） |

### 1.2 约束（设计必须满足）

1. **clean-room（STATUS D5）**：P4 在 `~/Workspace/ats-co-driver-golang` 独立仓库；只允许读 requirements/interfaces/P1 测试（P3 转写）/sealed assets；**禁止**读原 `src/packages` 产品源码。
2. **线上契约冻结（ADR-002）**：parser 输出 JSON/icons/version、generator 产物（graph/geojson/roundabouts/sprites）字节/结构、CLI 参数/退出码/输出目录布局保持；工具名从 `parser.mjs/generator.mjs` 变为 `tools` 子命令（ADR-013 已批准，属打包形态变化）。
3. **无 cgo**：产品二进制 `CGO_ENABLED=0` 三平台可交叉构建（P6 Linux 亦受益）；`go:embed` 静态资产；不使用 Node runtime。
4. **Go 版本**：P4 基线 **Go 1.27.4**（ADR-018：macOS 新版本需 Go >=1.23 才能生成可启动的独立二进制；本机已安装 /opt/homebrew/bin/go 1.27.4）；go.mod 使用 toolchain go1.27.4。
5. **确定性**：同输入同输出字节；并行实现必须显式按输入顺序归并；不得依赖 Go map 迭代顺序输出文件内容。
6. **性能**：不劣化 P1（§5 硬门禁）；内存峰值不超过 P1 的 1.15 倍（parser/生成器分别度量）。
7. **许可合规**：GPL-3.0-or-later 主许可；所有第三方代码/数据必须进 THIRD-PARTY-NOTICES（MIT/BSD/Apache-2.0 均可）；Apache-2.0 代码（GDeflate）需保留 NOTICE。

### 1.3 数据规模与 P1 基线（本机实测，2026-12-03）

- 机器：macOS 27.2.1（Apple M3 Pro，11 核 CPU/36GB RAM），Node v23.9.0，Go 1.22.0（P1 基线环境；P3+ 统一 Go 1.27.4，ADR-018）；真实数据：ATS 游戏目录 **24GB / 58 个 .scs**；P1 parser 产物 270MB（25 JSON + icons + version）、generator 产物 68MB、sprites 2.5MB。
- 基线命令（`--dryRun` 仍完成全部计算，仅跳过写盘；`/usr/bin/time -l` 取 wall/峰值 RSS）：

| 命令（P1 Node） | 参数 | wall | 峰值 RSS | 备注 |
|---|---|---|---|---|
| parser（all） | `-i <ATS> -o /tmp --dryRun -m all` | **47.96s** | **3.15GB** | 75.15s user（GC/并行），543,376 elevation nodes；`-m all` 含 sectors+icons |
| generator graph | `-m usa -i <parser输出> -o /tmp --dryRun` | **3.91s** | **1.19GB** | 全量 ATS parser 数据（270MB） |
| generator map（geojson） | `-m usa -i <parser输出> -o /tmp --dryRun --type geojson` | **6.44s**（内部 5.9s） | **1.37GB** | 全量 USA 地图 GeoJSON |
| generator spritesheet | `-m usa -i <parser输出> -o /tmp --dryRun` | **1.59s** | **0.20GB** | spritesheet 1293×1210 |

- 参考：P2-W3 真实数据单测中 `readMapData+generateGraph` 约 5.3s（含测试 setup）；2.5km focus map 转换约 1.7s。
- 上述数值是 §5 目标与 P5 门禁的输入；P5 必须在同一机器/同一数据重测（dryRun 与真实写盘分别记录）。

> 说明：P1 无系统级性能基准（REQ-PARSER 附录 G-15 缺口）；本设计用实测补齐 **parser 基线**，并作为 P4 目标依据。

## 2. 仓库与 Go 包结构

### 2.1 目录布局（clean-room 仓库）

```
ats-co-driver-golang/
  go.mod / go.sum                  # module: github.com/<org>/ats-co-driver（P4 定）
  cmd/ats-co-driver/main.go        # 产品单二进制入口（ADR-013；tools 子命令分派）
  internal/
    parser/                        # REQ-PARSER 273 REQ（本设计 §3）
      cli/                         # -i/-o/--includeDlc/-m/--dryRun、退出码、进度/日志端口
      scs/                         # .scs 归档：header/entry/metadata/压缩/TOBJ/CombinedEntries
        cityhash.go                #   纯 Go CityHash64（PG-02，vendor）
        gdeflate.go                #   纯 Go GDeflate 解码（PG-03，vendor/Apache-2.0 语义）
        archive.go entry.go meta.go compression.go
      sii/                         # lexer/递归下降/3nk/JSON 值/includes（PG-04）
      schema/                      # SII→类型化结构 + validator（PG-05；REQ-PARSER-SCH）
      binary/                      # PMG/PPD/sector/TOBJ/DDS 手写 reader（PG-06）
        pmg.go ppd.go sector.go dds.go tobj.go
      def/                         # def 文件管线（REQ-PARSER-DEF-001..032）
      mapfiles/                    # 顶层装配：version→defs→sectors→MapData/DefData（REQ-PARSER-ASM）
      icons/                       # .mat→tobj→DDS→PNG、map4k 拼接（REQ-PARSER-BIN-022..025）
      output/                      # 文件布局 + 序列化（REQ-PARSER-OUT/ERR）
    generator/                     # REQ-GEN 105 REQ（本设计 §3.5-§3.8）
      cli/                         # 12 子命令注册/参数模型/退出码（REQ-GEN-001..028）
      commands/                    # map|data-subset|prefab-curves|ets2-villages|extra-labels|
                                   # footprints|contours|achievements|spritesheet|graph|
                                   # roundabouts|search（每命令一文件）
      loader/                      # MappedData 读取/focus/过滤/forceSecret（REQ-GEN-008..013）
      graph/                       # generateGraph 全阶段 + check-graph + demo（REQ-GEN-029..052）
      geojson/                     # map/achievements/contours/footprints/prefab-curves/
                                   # extra-labels/search/villages（REQ-GEN-053..087）
      roundabouts/                 # scoring/cycles/lane-info/prefab/composite（REQ-GEN-088..096）
      spritesheet/                 # 预处理/打包/坐标表（REQ-GEN-097/098）
      resources/                   # go:embed ne_10m…（7.3MB）+ villages CSV + sprite pngs（PG-13）
      serialize/                   # GeoJSON 逐行/graph/roundabouts/array 写出（REQ-GEN-014/015）
    mapdata/                       # map-data.ts 的 Go 等价：25 MapData + 10 DefData + 枚举/JSON 规则
    libs/
      base/                        # assert/preconditions/errors/单位别名
      geom/                        # distance/midPoint/centroid/rotate/scale/spline/normalizeRadians
      proj/                        # ATS/ETS2 LCC 正反投影 + UK hack（REQ-GEN-016）
      rtree/                       # rbush 兼容静态 R-tree + quadtree 语义（PG-10）
      jsonx/                       # bigint-hex/JS 数字格式/有序 JSON/缩进写出（PG-11）
      ioutil/                      # 原子写/目录/tempfile/文件源（dir/zip）
    tools/                         # 若采纳 cli-lifecycle §6 命名：parser/generator 的薄 CLI 封装
  testdata/                        # 小型合成 fixture（不得含游戏数据；真实数据走 env）
  docs/requirements/ docs/contracts/   # 从主仓库同步（clean-room 允许）
```

依赖方向（无环）：`cmd → internal/tools|cli → internal/{parser,generator} → internal/{mapdata,libs}`；`parser` 与 `generator` 互不 import（generator 只读 parser 产出的 JSON 文件）；`libs` 不得 import parser/generator；平台差异只允许出现在 `internal/libs/ioutil`（build tags）。

### 2.2 包职责与 05-interfaces 映射

| 05-interfaces 文件 | Go 包（主要） | 说明 |
|---|---|---|
| `parser.ts` §2 CLI | `internal/parser/cli` | `ParserCliOptions`/`ParserExitCode`/flags/help/进度 |
| `parser.ts` §3 hashfs | `internal/parser/scs` | Header/Entry/Metadata/压缩/TOBJ/CombinedEntries；含 CityHash/GDeflate |
| `parser.ts` §4 addon 端口 | `internal/parser/scs`（无 cgo） | Go 无 addon；`NativeAddonPort` 折叠为内部函数 + golden 测试接口 |
| `parser.ts` §5-§6 SII/schema | `internal/parser/sii`、`internal/parser/schema` | 词法/语法/3nk/include/JSON→struct/validator |
| `parser.ts` §7-§8 binary/icons | `internal/parser/binary`、`internal/parser/icons` | PMG/PPD/sector/DDS/TOBJ；.mat→PNG |
| `parser.ts` §9-§11 def/sector/asm | `internal/parser/def`、`internal/parser/mapfiles` | def 管线、sector 解析、MapData 装配 |
| `parser.ts` §12-§14 数据/输出/非功能 | `internal/mapdata`、`internal/parser/output` | 类型权威 = map-data.ts；写出/JSON/确定性 |
| `generator.ts` §2-§6 CLI | `internal/generator/cli`、`commands` | 12 子命令参数/新增/退出码/日志 |
| `generator.ts` §4 loader | `internal/generator/loader` + `internal/libs/ioutil` | MappedData、focus、过滤、overrides |
| `generator.ts` §7 graph | `internal/generator/graph` | 全阶段 + serviceAreas + check/demo |
| `generator.ts` §8 geojson | `internal/generator/geojson`、`internal/mapdata` | 8 类转换器 + 数据模型 |
| `generator.ts` §9 roundabouts | `internal/generator/roundabouts`、`internal/libs/rtree` | 图/环/评分/车道/复合检测 |
| `generator.ts` §10 spritesheet | `internal/generator/spritesheet` | 预处理/打包/坐标表 |
| `generator.ts` §11 shared deps | `internal/libs/{geom,proj}` | toMapPosition/laneInfo/roadStrings |
| `generator.ts` §12-§15 端口/聚合 | `internal/generator/{serialize,resources,cli}` | 文件写出、输出名、已知问题 |
| `map-data.ts`（ADR-009 权威） | `internal/mapdata` | 25 MapData + 10 DefData + 枚举/JSON 编码规则 |
| `libs.ts` 的 write/read/projections/geom | `internal/libs/{jsonx,ioutil,geom,proj}` | 序列化、文件源、投影、几何 |
| `navigation.ts` 的 DlcGuardCatalog/neighbors | `internal/mapdata`/`internal/generator/graph` | 数据目录类型归 mapdata；图边语义归 generator |

### 2.3 与 06-go-design 其他文档的关系

- `cli-lifecycle.md`（task-71/ADR-013）：定义成品形态、`tools` 子命令矩阵、环境变量、退出码、日志/stdout、P5 可注入性；**本设计只实现 parser/generator 子命令内部**，不重复 CLI 顶层契约。
- `build-system.md`（task-73）：定义仓库目录（同 §2.1 的 `internal/parser|generator|mapdata` 是一致的）、go.mod 策略、依赖 allowlist 流程、资产封印/许可/notices、可复现构建；**依赖清单批准以 build-system §? 的流程为准，本文件 §4 给出 parser/generator 专项清单**。
- 命名冲突（`internal/parser` vs `internal/tools/parser`）见 D-PG-01：两者对产品/构建无影响；建议 lead 在 P4 启动前统一一次。

## 3. 关键技术映射

### 3.1 .scs / hashfs v2（REQ-PARSER-SCS-001..026）

**格式（Go 侧读取顺序）**：

1. `FileHeader`（53B，小端）：magic `SCS#`(4) / version int16 / salt int16 / hashMethod `CITY`(4) / entryTableCount u32 / entryTableCompressedSize u32 / metadataTableSize u32 / metadataTableCompressedSize u32 / entryTableOffset u64 / metadataTableOffset u64 / securityDescriptorOffset u64 / hashfsV2Platform u8。仅 `magic==SCS# && version==2 && hashMethod==CITY` 有效；无效归档在 CombinedEntries 忽略 + warn，不终止。
2. 读表：`entryTable`（compressedSize≠uncompressedSize 时 `compress/zlib`）；`metadataTable` 同理；entry 表项 16B：`hash u64 / metadataIndex u32 / metadataCount u16 / flags u8(isDirectory) / someByte u8`。
3. metadata 表：每 4B 一个 header（`index u32`，低 2 位/类型字段按 REQ-SCS-006/007 解码）+ 描述符区（4B 对齐）；类型枚举 `IMG=1/SAMPLE=2/MIP_PROXY/INLINE_DIRECTORY/PLA_INFO/PMA_INFO/PMG_INFO/PLAIN=0x80/DIRECTORY|MIP_0/1/TAIL`（保留 P1 语义：未知 → 致命；PMA/PMG/SAMPLE 读但不用；MIP_* 跳过并 warn）。
4. entry 数据：PlainMeta 16B（compression/bits、compressedSize、uncompressedSize、offset 单位 16B）。压缩枚举：0 NONE / 1 ZLIB / 2 ZLIB_HEADERLESS / 3 GDEFLATE / 4 ZSTD；**P1 行为**：2/4 抛 `unsupported compression type`（P4 保持 parity，未来如需支持登记 REQ/ADR）。
5. GDEFLATE 数据：`TileStreamHeader` 12B（id u8/magic u8/numTiles u16/tileSizeIdx u32/lastTileSize u32）+ (numTiles-1) 个 u32 偏移 + tile 数据页；每页解压为 **64KiB** 输出（末页截断到 PlainMeta.size），页按顺序拼接。解码器见 PG-03。
6. TOBJ 条目（metadataCount=3，含 IMG/SAMPLE/MIP_TAIL）：读出的数据是 **无头 DDS 像素**；按 `imageFormat` 补完整 124B DDS 头后交给 DDS 解码：78=BC3（只取第一 mip 的 width×height 字节）、91/88=BGRA（宽高先 fudge 到最近 2 的幂再修补 pitch，见 REQ-SCS-019）、其他 → 致命 `unknown image format <n>`。
7. 查找：调用方用**小写逻辑路径**作为 key；`CityHash64(utf8(path))`（CityHash 1.0.2）作为 hashfs 索引；`CombinedEntries`：多个归档按输入顺序合并（目录=并集保序；同名文件取**最后**归档），无效归档 warn 忽略；不排序。

**Go 设计**：`internal/parser/scs` 暴露与 parser.ts §3 同构的类型（`Header/Entry/Metadata/Entries` 等）+ 只读句柄；所有 `u64→uint64`，偏移用 `int64` 校验（防溢出）；文件用 `os.File.ReadAt`（跨平台）而非 mmap（简化、避免 32 位地址问题）；entry 表/metadata 表在打开后惰性解析并缓存（对齐 P1 `@cached`）；句柄 `Close()` 幂等，`parseMapFiles` 结束后统一关闭（对齐 P1 dispose）。

**正确性门禁（P4-M1）**：
- CityHash64：用 P1 native addon 导出的 **≥200 条路径哈希向量**（含长/短/大小写/点号路径）+ 真实归档交叉验证（遍历目录名 → cityHash → 必定命中 entry 表 hash；对 ATS+ETS2 全量归档执行）。
- GDeflate：对真实 .scs 中**所有** GDEFLATE entry 解压，逐字节与 P1 addon 输出比对（抽样全量均可接受：真实数据 ~数万 entry），并测失败码路径。

### 3.2 SII 文本 + 3nk（REQ-PARSER-SII-001..014、JSON-001..012、SCH-001..021）

**词法/语法（手写）**：token 集按 P1 优先级实现：`SiiNunit`、`{}`、`[]`、`()`、`,`、`:`、`@include`、Property（`[A-Za-z0-9_.]+` 与旧式 `^[1-9][a-z_.]…` 两分支）、`nil`、String（允许 `\"` 与 `\xNN` 转义）、HexLiteral（`0x[0-9a-fA-F]+`）、NumberLiteral（`[-+]?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?`）、BinaryFloat（`&[0-9a-fA-F]{8}`）、注释 `//`/`#`、空白。lexer 用 `[]byte` + 手写状态机（不用 regexp 逐 token，性能与错误位置可控），每个 token 记录字节偏移/行号（错误日志需要上下文行）。

**语法/转换**（保持 P1 可观察语义，勿“优化”）：
- 根对象键 `snake_case → camelCase`；**子对象键保持原样**（`cityData.country` 等引用语义）；`object` 合并：同名 root/child 复用已存在对象；属性重复时后写覆盖；
- `[index]` 数组：首次见到创建数组，按出现顺序 append（不预分配/不按 index 对齐）；
- 值映射：`nil→undefined`；String 去引号后仅替换 `\"→"` 与连续 `\xNN→UTF-8`（其余反斜杠保留）；Number→float64；**整数超过 `Number.MAX_SAFE_INTEGER` 的十进制 → bigint**；HexLiteral→int/bigint（超过安全整数才 bigint）；BinaryFloat `&7f7fffff`→null（“无数据”哨兵），其余按 IEEE754 float32 解析；数字元组按 token 字节偏移排序后输出（Number/BinaryFloat 可混排）；`numberAuxTuple` 只允许 NumberLiteral；`@include` 在 JSON 转换时 **warn 忽略**，在 def 扫描时单独收集（`includeDirectiveCollector` 语义）。
- `localization.sui`/`photoalbum.sui`：包装成 `localizationDb : .localization { ... }` 再解析（P1 HACK，保持）。
- 3nk：前 3 字节 `3nK` 时，`key=byte[5]`，对 `i>=6` 逐字节 `buf[i] = (((key<<2) ^ (key^0xFF)) << 3) ^ key ^ buf[i]`（**uint8 回绕**），`key++`；结果去前 6 字节按 UTF-8 解析；长度 <5 → 解析错误（P1 抛空 Error，P4 给诊断码但退出码一致）。

**Go 设计**：`sii.Decoder` 直接产出有序值 `jsonx.Value`（object 保序 []KV），`schema` 包将值转成 mapdata 类型（手写 `Decode*` + 字段级校验，含 enum/pattern/长度/大数）；错误模型：lex/parse 错误携带行号与上下文（P1 日志文本不逐字契约，Q-IF-05；但“失败即 fatal/退出码 1”必须一致）；不缓存 per-file 编译后的 schema（P1 的 ajv 重复编译是已知 CLEANUP-007 性能点，Go 直接手写 validator，无此开销）。

### 3.3 类型化 schema 与输出模型（REQ-PARSER-SCH/DEF/ASM；map-data 权威）

- `internal/mapdata` 与 `05-interfaces/map-data.ts` **逐字段一致**（25 MapData + 10 DefData + 枚举/别名/JSON 编码注释）；这是 parser 输出与 generator 输入的单一类型权威（ADR-009），不再各自声明。
- parser 逐文件流程（对齐 P1）：def 扫描（`def/`、`def/world/`、`def/company/` 子目录，按 include 跟随；DLC guard 由 `scsSource` 映射表赋值）→ SII schema 解码 → `parseDefFiles` 组合城市/国家/公司/货物/渡轮/road look/sign/model/prefab/achievements/routes/mileage targets/cargoes → `parseSectorFiles`（见 §3.4）→ `postProcess`（引用校验/裁剪/POI/城市区域/elevation/ferry 匹配）→ MapData/DefData。
- DLC guard：parser 为每个 def/地图元素赋 guard（REQ-PARSER-DEF-003：`scsSource→guard` 表；空集合 guard 语义；未知 guard warn 策略按 P1）；该表是 **P2 数据阻塞项 D-PG-08**（§9），P4 不得猜。
- 错误策略：致命错误 → 退出码 1 + error 日志；可跳过数据（缺 def 的 prefab、缺 pmg 的 prefab）按 P1 warn+skip；不得引入 P1 没有的静默降级。

### 3.4 二进制格式（REQ-PARSER-BIN-001..021、SEC-001..027）

| 格式 | 关键布局（REQ 引用） | Go 实现要点 |
|---|---|---|
| PMG | 头部 72B：version u8(21)/magic `gmP`/numPieces…/skeletonHash u64/bboxCenter float3/bboxDiagonal f32/bboxStart float3/bboxEnd float3（REQ-BIN-001/002） | 只取 `center/start/end/height=ey-sy` 生成 ModelDescription；版本≠21 → 致命（P1 行为） |
| PPD | u32 version + 12 个 u32 计数 + 指针表（相对文件起点 u32 偏移）；nodes(104B)、navCurves(132B)、signs/semaphores/spawnPoints、terrain/trigger/intersection/navNodes（REQ-BIN-003..016） | 用 `readAt`/`binary.LittleEndian` 手工读取；指针表要按 P1 语义处理空指针；dummy base road 丢弃规则（REQ-BIN-013）；`color/roadOver/lanes/offset` 映射固定表 |
| sector | `.base/.aux` 每 sector：u32 version(==907) + item 序列；item 类型/版本的 VersionedStruct 选择（REQ-SEC-001..027）；sign attribute version 1..6 | 显式 version switch，未知版本 → 按 P1 warn+skip（保留 P1 行为；不 panic）；用固定 buffer + offset 读取；`str.pos==len` 完整性校验 |
| DDS | DdsHeader 124B（size/flags/height/width/pitch/depth/mipCount/reserved/pixelFormat/caps…）；fourCC 0 → 未压缩 BGRA；`DXT5` → BC3（REQ-BIN-017..021） | 只实现 P1 实际路径：BGRA + BC3 + SDF aux；RGB(A) 顺序/PMA 处理按 P1；未知 fourCC → 致命（P1 行为） |
| TOBJ | 不是独立文件格式：hashfs 三 metadata 条目 → 补 DDS 头（§3.1-6） | 只在 `scs` 包内实现；对外以 `iconBytes(key)` 形态提供 |
| 文本/二进制 SII | P1 **只处理文本 SII**（含 3nk 加密文本）；无 .sii binary（BSI）解析 | P4 明确不实现二进制 SII（REQ-PARSER 无此需求；遇到非文本/非 3nk → 解析错误，与 P1 一致） |

### 3.5 投影与几何（REQ-MAP §3.6、REQ-GEN-016/099/101）

**LCC 投影（必须逐公式复刻，proj4 等价）**：
- 常数：`R=6370997`（Clarke 1866 authalic sphere），`lengthOfDegree=R*π/180`；
- ATS：`lat_1=33, lat_2=45, lat_0=39, lon_0=-96`，`mapFactor=[-0.00017706234, 0.000176689948]`；游戏→LCC：`[x*factor[1]*lengthOfDegree, y*factor[0]*lengthOfDegree]`，再 proj4 `inverse` 得 WGS84；反投影按 P1 `toFixed(10)` 后返回（**注意 10 位小数舍入是契约的一部分**）；
- ETS2：`lat_1=37, lat_2=65, lat_0=50, lon_0=15`，`mapOffset=[16660,4150]`，`mapFactor=[-0.000171570875, 0.0001729241463]`；先减 offset；**UK hack**：`sx<=-8 && sy<=-2 && !(sx==-8&&sy==-2)`（Calais sector 除外）时对 (x,y) 以 `calais=[-31100,-5500]`、`scale=0.75` 变换；反投影同样逆变换；
- 实现：`internal/libs/proj` 自带 LCC forward/inverse（球面 LCC 公式 ~80 行），不做一般化 PROJ 引擎；提供 100+ 真实坐标 golden 向量（从 P1 输出取样，覆盖 USA/ETS2/UK 边界）与 P5 全量 diff。

**turf 等价函数清单（generator/libs 用到的全部）**：`point/lineString/polygon/multiLineString/featureCollection`（JSON struct 构造）、`lineOffset`（每段按 bearing+offset 的球面 destination，Earth radius 6371008.8，逐点计算，复刻 @turf/line-offset 的段插值逻辑）、`simplify`（Douglas-Peucker，tolerance=0.1，`highQuality/mutate` 对结果无影响；按 turf 默认参数复刻——注意简化后的点序/共享端点语义影响 coalescing/v-junction，必须 golden 对照）、`clustersDbscan`（DBSCAN，`maxDistance=4` km，`minPoints=3`（turf 默认），邻居排序/簇标号需复刻以保证 roundabout 选择一致）、`bbox`（仅 bounds 计算）、`centroid/midPoint` 等 libs/base geom 函数直接平移。

**其他必须平移的数学**（REQ-GEN §1 已列公式）：`distance`（欧氏，game unit）、`midPoint`、`centroid`、`rotate(point, angle, origin)`、`nonUniformScale`、`normalizeRadians`、`angleBetweenVectors`、`toSplinePoints`（cubic Hermite，默认 steps 规则）、`lineCoalescing`/`nudgeAdjacentEnds` 端点吸附（阈值 1/2.5/3，操作顺序必须照 REQ-GEN-058）。

### 3.6 输出序列化与确定性（REQ-GEN-014/015/016/103；REQ-PARSER-OUT/SER）

- **parser JSON**：`jsonx` 编码（2 空格；bigint 小写 hex；undefined 字段省略；数组按输入顺序；无尾随换行；HTML 字符不转义（`SetEscapeHTML(false)`）；浮点格式必须等于 JS `JSON.stringify`——Go 需实现 ECMAScript Number→string：短位数用 Ryu/`strconv.FormatFloat(-1)` 取最短数字，再按 JS 规则选择定点/指数形式（1e-6 ≤ |x| < 1e21 用定点；指数使用 `e+`/`e-` 且不补零），避免 `1e-07` vs `1e-7` 类差异）；
- **GeoJSON**：逐行手写（固定 5 行骨架 + 每 feature 一行；4 位小数；坐标 [lng,lat]；properties 字段顺序）；**不使用 encoding/json 的 map 序列化**（键序不可控）；
- **graph/roundabouts JSON**：distance 保留 2 位（`math.Round(x*100)/100` 与 JS `Number(toFixed(2))` 等价——注意 IEEE 舍入差异用 `strconv.FormatFloat(...,'f',2,64)` 直接格式化更稳）；Set→数组、Map→entries、bigint→hex 规则同 REQ-GEN-015；
- 确定性：所有集合/映射要么用有序切片，要么在写出前按 REQ 规定的排序键排序；并行任务结果按输入下标归并（禁止 map 迭代决定输出顺序）；P5 以“同输入两跑字节一致”作为回归用例。

### 3.7 图构建（REQ-GEN-029..052）

按 REQ-GEN-029..052 的 24 条规格实现，Go 侧设计要点：
- 数据表示：`NodeUid=uint64`；`graph` 用 `map[uint64]*Neighbors` 或更省的 `[]struct{forward,backward []Neighbor}` + uid→index 映射（候选：先 map 保真，P4-M6 再按 profile 换 CSR，须保输出顺序）；
- 阶段：DLC/定义过滤 → companies/设施索引 → sector/quadtree 索引（`rtree`）→ island prefab 移除 → 邻接计算（road/prefab/company，Neighbor 字段公式见 REQ-GEN-034）→ dead-end/island company/Lamar hack → ferry 边 → inconsistent 计数 → serviceAreas（connected facility→containing prefab→map area→parking）→ 图检查/debug；
- Neighbor duration：按 REQ-GEN-034 的 mph→m/s、ETS2 km/h→mph、DEFAULT 30mph、fallback country 1 与各 LaneSpeedClass 限速表；浮点乘法顺序与 P1 一致（避免 1 ulp 导致 JSON 2 位舍入差 0.01）；
- check-graph：路由 worker（goroutine 池）只影响日志/耗时，不写文件；输出比较只看 JSON；
- 不得把 P1 缺陷（全局 inconsistentRoadLinks 计数）带进 Go：按 REQ-BUG-GEN-CAND-004 修复语义返回 per-build warnings（已在需求登记），P5 接受该“有意差异”。

### 3.8 roundabouts / spritesheet / 其余转换器（REQ-GEN-053..098）

- **roundabouts**：scoring 公式（circularity/turning/aspect/meanRadius）→ Johnson 环查找（minLen/maxLen 边界语义严格照 REQ-GEN-089）→ 链压缩/图工具 → lane-info（-40° 偏移）→ prefab 检测阈值（0.35/0.79/70/0.7/1.3）→ composite（4km DBSCAN、cycle 4..30、复筛 0.35、filterCycles 0.55/0.65）；所有浮点阈值比较顺序照 REQ；debug 文件写 cwd 的行为按 REQ-GEN-OPEN-02 决策（默认保持 P1 但建议写 outputDir，P5 登记差异）；
- **spritesheet**：预处理（64px shield 缩小、白底描边算法、autocrop、triangle 跳过）、bin-pack 1:1 端口、坐标表 `{x,y,width,height,pixelRatio:2}`、@2x；PNG 编码用 std（允许字节差异）；像素对照策略见 D-PG-06；
- **其余 9 命令**（data-subset/prefab-curves/ets2-villages/extra-labels/footprints/contours/achievements/search/roundabouts）：产品 launcher 不调用，但 CLI 契约与输出必须保持（D9）；按 REQ-GEN 对应条款实现，优先级 P4 后期（§7 迁移顺序）。

## 4. 第三方 Go 依赖评估（allowlist / reject）

### 4.1 原则

1. **标准库优先**：parser 的 hashfs/SII/schema/binary/DDS/PNG、generator 的几何/投影/索引/JSON 尽量零依赖；
2. 每个依赖必须有明确许可（MIT/BSD/Apache-2.0 与 GPL-3.0-or-later 兼容）、活跃维护、可 `GOFLAGS=-mod=readonly` 锁定；
3. 产品二进制 `CGO_ENABLED=0`；**不引入 cgo 依赖**；
4. 依赖面最小化：P4 目标产品直接依赖 ≤ **2 个 module**（见 §4.3）；其余候选仅在 P4 spike 评估后由 lead 批准；
5. 每个依赖的 LICENSE/NOTICE 进 THIRD-PARTY-NOTICES（build-system 流程）；
6. 供应链：`go.sum` 入库、`govulncheck ./...` CI、依赖变更需 PR 记录（版本/许可/理由）。

### 4.2 评估表（原 Node 依赖 → Go 方案）

| 能力 | P1 依赖（Node） | Go 方案（推荐） | 许可 | 决策 |
|---|---|---|---|---|
| CityHash64 | `cityhash.node`（自编译 CityHash C++，MIT） | **vendor 纯 Go 端口（pin CityHash 1.0.2）**；备选 `github.com/go-faster/city`（MIT，需核对算法版本/字节序） | MIT（vendor 保留版权） | 采用 vendor；备选库需 golden 通过才可替换 |
| GDeflate | `gdeflate.node`（vendored libdeflate + NVIDIA 模板；libdeflate MIT，GDeflate 部分 Apache-2.0） | **纯 Go 端口**（按 NVIDIA GDeflate 规范/`gdeflate_decompress_template.h` 语义实现；32 bit-stream、deferred copy、64KiB page） | Apache-2.0（NOTICE 保留） | 采用；cgo 方案 reject（PG-03） |
| zlib inflate | Node `zlib` | std `compress/zlib` | Go std | 采用 std |
| SII 词法/语法 | chevrotain（MIT） | 手写 lexer/递归下降 | — | 自研 |
| JSON schema | ajv/ajv-keywords（MIT） | 类型化 struct + 手写 validator；schema 仅 P5 oracle | — | 自研；无 JSON-Schema 运行时依赖 |
| DDS/DXT5 | dxtn（MIT） | 自研 BC3/BGRA/SDF | — | 自研 |
| PNG | pngjs（MIT） | std `image/png` | Go std | 采用 std |
| 图像处理 | jimp（MIT） | std `image` + 自研 resize/autocrop/blit/composite | — | 自研（像素策略见 D-PG-06） |
| bin-pack | bin-pack（MIT） | 1:1 算法端口（~120 行） | — | 自研端口 |
| 投影 | proj4（MIT） | 自研球面 LCC | — | 自研；cgo PROJ 库 reject |
| 几何/地理 | @turf/*（MIT） | 自研 turf 等价函数（§3.5 清单） | — | 自研 |
| 空间索引 | rbush/rbush-knn（MIT）、d3-quadtree（ISC） | 自研静态 STR R-tree + quadtree 等价 | — | 自研；`tidwall/rtree`（MIT）仅参考/备选 |
| 轮廓三角化 | d3-tricontour（ISC）、polygon-clipping（MIT） | **候选**：`polygol`（MIT，polygon-clipping 的 Go 端口）+ `fogleman/delaunay`（MIT，Delaunator 端口）+ 自研 marching；或全部自研 | MIT | P4 spike 后定（D-PG-04）；contours 非产品关键路径 |
| DBSCAN | @turf/clusters-dbscan（MIT） | 自研（~80 行，含 tie-break 规则） | — | 自研 |
| 路由 worker 池 | tinypool（MIT） | std `sync.WaitGroup`/semaphore（可选 `golang.org/x/sync/errgroup` BSD-3） | — | 自研/std；errgroup 可选非必需 |
| CLI 解析 | yargs（MIT） | **`spf13/pflag`（BSD-3）** + `internal/cli` yargs 兼容层 | BSD-3 | 采用（allowlist 核心） |
| 日志/进度 | consola（MIT）、cli-progress（MIT） | 自研 `internal/libs/log`/`progress`（文本非严格契约；级别/百分比行保持） | — | 自研 |
| Unicode 大小写/重音折叠 | JS `localeCompare(usage:'search',sensitivity:'accent')`（ICU） | **`golang.org/x/text/unicode/norm`（BSD-3）** + 自研 casefold/accent-strip；或仅支持 Latin 子集并登记差异 | BSD-3 | 采用 x/text（allowlist 第二项）；P5 验证 extra-labels 名称匹配 |
| 静态资源 | 文件复制 | std `embed` + `image/png` 解码校验 | Go std | 采用 std |
| 测试断言 | vitest | std `testing` + `go-cmp`（可选，BSD-3）? | BSD-3 | 测试依赖可用（不进产品）；默认 std 深比较 |

### 4.3 P4 建议 allowlist（产品直接依赖）

| module | 用途 | 许可 | 版本锁定 | 备注 |
|---|---|---|---|---|
| `github.com/spf13/pflag` | CLI 参数/短参/alias 基础 | BSD-3-Clause | 最新 stable + go.sum | 仅解析；help/choices/conflicts 由 `internal/cli` 实现 |
| `golang.org/x/text` | Unicode norm（extra-labels 名称 matching） | BSD-3-Clause | `go get` 固定 | 若 P5 证明 extra-labels 非产品必需，可降级为可选/移除 |

**vendor/内嵌代码（不是 module 依赖）**：CityHash64 端口（MIT）、GDeflate 解码端口（Apache-2.0）。两者的 LICENSE/NOTICE 与来源 commit 记录在 `third_party/` + THIRD-PARTY-NOTICES。

**reject 清单（明确不采用，P4 评审复核）**：cgo 系（PROJ/libdeflate/DDS 原生库）、Node runtime/FFI、JSON-Schema 运行时、Jimp/proj4/turf/rbush 的 Go 直接替代（无法保证 golden 一致）、大型 GIS 库（geos/GEOS cgo）、UI/HTTP 框架（与本域无关）。

## 5. 性能目标（P1 实测基线 → P4 预算）

### 5.1 测量方法（与 P5 一致）

- 同一机器（P4/P5 使用同一参考机：当前 M3 Pro/36GB/macOS；CI 使用相对门禁）、同一数据集（ATS 游戏目录 24GB/58 .scs + parser 输出 270MB）；
- 命令与 P1 完全一致（parser `-m all --dryRun`；generator `graph/map --type geojson/spritesheet --dryRun`；另测真实写盘一次）；
- wall 用 `/usr/bin/time -l`（macOS）/`/usr/bin/time -v`（Linux）或 Go benchmark；峰值 RSS 取 max；每项 ≥3 次取中位数；
- 冷/热缓存分别记录（首次冷 IO 受磁盘影响大，P5 报告需标注）。

### 5.2 P1 基线 vs P4 目标

| 命令 | P1 实测（wall / RSS） | P4 非回归门禁（≤） | P4 设计目标（≤） | 优化手段 |
|---|---|---|---|---|
| parser（all，dryRun） | 47.96s / 3.15GB | **50.4s / 3.62GB**（×1.05 / ×1.15） | **40s / 2.5GB** | 并行 def/sector 解析（固定归并顺序）、cityhash 缓存、避免 ajv 重复编译、流式写出、bufio、减少中间 JSON 树保留、GOGC 调优 |
| generator graph（全量 ATS） | 3.91s / 1.19GB | **4.1s / 1.37GB** | **2.5s / 0.9GB** | 紧凑图结构（CSR/数组）、避免 map 迭代热路径、R-tree bulk load、预解析 road look/def 索引 |
| generator map（geojson 全量） | 6.44s / 1.37GB | **6.8s / 1.58GB** | **4.5s / 1.2GB** | 索引复用、合并 pass、字符串 interning、写出 bufio |
| generator spritesheet | 1.59s / 0.20GB | **1.7s / 0.23GB** | **1.2s / 0.25GB** | 复用解码 buffer、并行 PNG 解码（保序） |
| focus map（2.5km） | ~1.7s（P1 测试基线） | **1.8s** | **1.0s** | focus 过滤前置、避免全量加载 |
| 进程启动/CLI 开销 | Node + tsx ~0.5-1s（含解释器） | — | **≤150ms**（单二进制冷启动） | 静态链接、延迟加载 embed 资源 |

- CI（GitHub Actions 2-core）不套用绝对秒数：门禁 = 相对 P1 同机 baseline ×1.25 + 无超时；绝对预算仅在参考机执行。
- 内存是硬指标：parser 若超 3.62GB 视为失败（P1 在 3.15GB 已接近 4GB 机器风险）；Go 需通过流式/分阶段释放达成。

### 5.3 性能设计要点

1. **parser**：归档顺序解析（每个 .scs 的 entry 表/元数据表惰性解析并缓存 CityHash→entry）；def/sector 文件可并行，但结果按固定输入顺序归并（保输出顺序）；sector item 解析复用固定 buffer；MapData 装配时只保留必要 LUT（nodes/items），写出后立即释放；elevation/POI 等逐数组流式写出；
2. **JSON 输出**：`bufio.Writer` + 自己编码（避免 `encoding/json` 反射 + map 开销）；大数组（nodes 304k/elevation 543k）逐条 encode；
3. **generator**：`readMapData` 一次读入 14 个 key（不再每次全读）；索引构建复用；GeoJSON 写出用预分配 buffer；spritesheet 的 PNG 解码/编码并行但坐标表按输入顺序输出；
4. **GC**：parser 设置 `GOGC=200`（P4 实测调优后固定，环境变量覆盖仅在测试）；避免大对象晋升（预分配切片容量）；
5. **pprof 门禁**：P4-M8 提交 benchstat 报告（关键命令 −25% 以上 vs P1 为达标；否则记录理由经 lead 批准）。

## 6. P5 黄金对照计划（Go vs P1 Node，同数据）

### 6.1 对照范围（按命令/产物）

| 命令 | 产物 | 对照方式 | 接受标准 |
|---|---|---|---|
| parser `-m all` | 25 MapData JSON + icons/*.png + `<map>-version.txt` | JSON：先字节 diff；不一致再用结构 diff 定位 JSON path；PNG：解码后 RGBA 逐字节 + 尺寸/文件名集合 | JSON 目标 **字节一致**；PNG 像素完全一致（编码器差异只允许文件字节不同）；文件名集合/版本串完全一致 |
| parser `-m defs` / `-m icons` | 10 DefData JSON / icons | 同上 | 同上 |
| generator graph | `<map>-graph.json`、`-graph-demo.json`、debug geojson | JSON 结构/数值逐项；distance 2 位、duration 浮点；数组顺序 | 目标字节一致；浮点按“完全相同字符串”比较，若差异则登记 accepted-diff（需证明 P1 舍入顺序） |
| generator map | `ats.geojson`/`ets2.geojson` | 文本逐行（feature 顺序/4 位坐标）；properties 顺序 | 目标字节一致；坐标差异 ≤1e-4 视为公式/舍入问题必须定位，不接受数值容差作为默认 |
| generator spritesheet | sprites.png/@2x、sprites.json/@2x.json | 坐标表 JSON 逐项；PNG 解码像素 | 坐标表字节一致；未缩放图标像素一致；缩放/描边路径像素差 ≤2/255 且 >0.1% 像素差异视为失败 |
| generator roundabouts | `-roundabouts.json` + debug 文件 | JSON 逐项（uid hex/分值/顺序） | 字节一致；debug 文件路径差异（cwd vs outputDir）按 D-PG-07 记录为有意差异 |
| 其余 9 命令 | 各自产物 | JSON/GeoJSON 同上 | 字节一致（非产品路径，优先级 P4 后期） |

### 6.2 归一化与不接受项

- **不归一化顺序**：数组/feature/entry 顺序是契约（P1 依赖归档顺序/输入顺序）；顺序差异必须修复实现，不得在 diff 工具里排序掩盖；
- **不排除字段**：日志/进度行不参与 diff（文本非严格契约）；但产物不得含时间戳/随机值（REQ-GEN-103 / REQ-PARSER-LOG-005）；
- **浮点策略**：优先逐字符串/逐位比较；若 P1 与 Go 因数学库实现差异出现 1 ulp，必须在 P5 登记 accepted-diff 表（REQ 引用 + 证明不影响 4/2/10 位舍入后的字符串），不得静默放宽容差；
- **PNG**：parser icons 用 `image/png` 解码后比较 RGBA（避免编码器差异）；spritesheet 同上，缩放路径按上表容差并附像素 diff 截图存档；
- **版本/环境**：同一 ATS/ETS2 版本、同一 .scs 文件集（fingerprint = 文件名+大小+mtime 的 sha256 前 16 位，与 launcher 一致）；数据更新后重跑对照并在报告注明版本。

### 6.3 Harness 与产物

1. `p5-parser-generator-diff`（主仓库 P5 工具，非 clean-room）：接受 `--node-cmd`/`--go-cmd`/`--data`/`--out-dir`，顺序执行两实现，生成 `manifest.json`（每个产物 path/size/sha256）、`diff-report.md`（JSON path 级差异、PNG 像素统计）、`accepted-diffs.json`（引用 ADR/REQ）；
2. P5 运行矩阵：ATS + ETS2 × {defs, icons, all} × generator {graph, map, spritesheet, roundabouts} + 12 命令冒烟；真实数据只读，不提交仓库；
3. 差异 triage：每条 diff 归因 → (a) Go bug 修复；(b) P1 bug/缺陷（引用 REQ-BUG-*，登记有意差异）；(c) 无法避免的平台差异（PNG 压缩、浮点库）→ 登记 accepted-diff 并经 lead 批准；
4. 通过标准：**parser JSON/icons 零未解释差异；graph/map 零未解释差异；spritesheet 坐标表零差异，像素满足上表**；性能达 §5 门禁；否则 P5 不签收。

## 7. 风险与迁移顺序

### 7.1 风险登记

| ID | 风险 | 概率/影响 | 缓解 |
|---|---|---|---|
| R-PG-01 | GDeflate 纯 Go 端口与 libdeflate 字节不一致（32 stream/deferred copy/边界） | 中/高 | P4-M1 spike 先做：真实 .scs 全量解压对照；失败则上报 lead 决策 cgo 例外或移植更多 libdeflate 代码（不静默降级） |
| R-PG-02 | CityHash 版本/实现差异导致 hashfs 查不到条目 | 低/高 | vendor pin 1.0.2 + P1 addon 向量 + 真实归档全量校验（目录名→hash 命中） |
| R-PG-03 | JS 数字格式 vs Go 编码差异（1e-7/大整数/最小数） | 高/中 | `jsonx` 专项单测覆盖 JS `Number.prototype.toString` 边界（1e-6/1e21/5e-324/1.7976931348623157e308 等）+ P5 字节 diff |
| R-PG-04 | SII 词法边界（转义、旧式 property、元组混排、大 bigint） | 中/高 | 按 REQ-SII/JSON 全 token 表写表驱动测试 + 真实 SII 文件 fuzz；错误码/退出码对齐 |
| R-PG-05 | 游戏版本更新导致 sector/PPD/PMG/DDS 版本漂移 | 中/中 | 显式版本矩阵（P4 支持 P5 验证过的版本；未知版本 warn+skip 与 P1 一致）；新增版本按 REQ 增补 |
| R-PG-06 | jimp resize/合成算法未在 REQ 形式化 → spritesheet 像素差异 | 中/中 | 先按 P1 golden 反推/像素容差；建议 P2 在 REQ-GEN-097 补算法（D-PG-06）；坐标表必须精确 |
| R-PG-07 | rbush-knn/d3-quadtree tie-break 差异 → 图/GeoJSON 选择不同 | 中/高 | 自研 R-tree/quadtree 的 tie-break 按 P1 行为定义 + 真实数据最近邻 golden（P4-M4/M6）；必要处加稳定排序 |
| R-PG-08 | polygon-clipping/tricontour 算法差异（contours） | 中/低 | 非产品关键路径；spike 决定 polygol/自研；输出按 P5 容差/有意差异登记 |
| R-PG-09 | 内存超预算（parser 全量 LUT + 中间树） | 中/高 | 分阶段释放/流式写出/GOGC 调优；P4-M8 pprof 门禁；超预算即重构而非放宽 |
| R-PG-10 | 并行解析破坏输出顺序/确定性 | 中/高 | 并行任务按输入下标归并；两跑字节一致测试；禁用 map 迭代决定输出 |
| R-PG-11 | 数据表缺失/转写错误（DLC guard、company suffix、label meta、ferry/heuristics） | 高/高 | **P2 数据附录阻塞项 D-PG-08**（§9）；P4-M0 checklist 逐项核验；缺项不得猜 |
| R-PG-12 | 许可/供应链（Apache-2.0 NOTICE、vendor 来源） | 低/中 | third_party 目录 + NOTICES 生成 + govulncheck + PR 记录 |
| R-PG-13 | 跨平台文件/路径/大小写差异（ETS2 macOS 大小写不敏感 vs Windows 敏感；readdir 顺序） | 中/中 | P4/P5 同平台对照；P6 明确跨平台差异矩阵；路径统一 `path`（非 filepath）处理归档内逻辑路径 |
| R-PG-14 | P1 缺陷被复刻（inconsistentRoadLinks 全局计数、footprints dryRun、guard assert 等） | 中/中 | 按 REQ-BUG-GEN-CAND-001..005 / REQ-CLEANUP 的“修复语义”实现；P5 将差异列为有意差异 |

### 7.2 迁移顺序（parser 先，依赖驱动）

| 里程碑 | 范围 | 退出标准（全部满足才进下一阶段） |
|---|---|---|
| M0 基建 | clean-room 仓库骨架、go.mod（Go 1.27.4 + toolchain 指令，ADR-018）、`internal/{mapdata,libs}` 类型/工具、testdata 约定、CI（vet/fmt/test/race/bench/vuln/notices）、**数据附录 checklist（D-PG-08）** | `go test ./...` 空实现通过；依赖 allowlist 生效；数据附录逐项 ✓/✗ 清单 |
| M1 hashfs 基础 | CityHash/GDeflate 端口、archive 读取/表/metadata/压缩/TOBJ、CombinedEntries | 真实 .scs 条目清单/哈希/字节与 P1 一致（全部 GDEFLATE entry 解压对照）；性能单测 |
| M2 SII+def | lexer/parser/3nk/schema/def 管线 | `-m defs` 10 JSON 与 P1 字节 diff 通过；SII fuzz 无 panic/挂死 |
| M3 二进制+icons | PMG/PPD/DDS/TOBJ/icons | `-m icons` PNG 像素一致；prefab/model descriptions 与 P1 一致 |
| M4 sector+装配+输出 | sector 解析、postProcess、MapData 写出、版本文件、CLI/进度 | `-m all` 25 JSON + icons + version 字节/像素一致；性能达 §5 |
| M5 generator 基础 | loader/MappedData/focus/overrides/serialize/CLI | 用 P1 parser 输出加载后类型/计数/选择一致；序列化 golden 通过 |
| M6 graph | 图构建全阶段 + check/demo | `usa-graph.json` 字节一致；debug 一致；性能达 §5 |
| M7 map/spritesheet | GeoJSON 全量 + spritesheet + roundabouts | `ats.geojson` 一致；sprites 坐标表字节一致、像素满足策略；roundabouts JSON 一致 |
| M8 其余命令+集成 | 9 个生成器命令 + `tools` CLI 集成 + P5 harness 接入 | 12 命令冒烟通过；launcher 调用参数/产物布局与 cli-lifecycle §5.3 一致；P5 报告签收 |

### 7.3 回退/共存策略

- P4 开发期不替换 P1 TS 工具；P5 通过对同一数据双跑对照；签收前 launcher 仍可调用 Node 工具（或 Go 通过开关切换，测试用环境变量，产品默认仍 Node 直到 P5）。
- 若 M1（GDeflate/CityHash）无法通过，暂停后续里程碑，上报 lead 决策（不进入“部分可用的 parser”状态）。

## 8. P3 Go 测试策略（clean-room）

### 8.1 输入与来源

- 唯一输入：`04-requirements/REQ-PARSER.md`（273）、`REQ-GEN.md`（105）、`REQ-MAP.md` 相关条款、`05-interfaces/*.ts`（尤其 parser.ts/generator.ts/map-data.ts/libs.ts）与 `INTERFACE-MAP-*.md`；
- P1 测试文件仅作“证据索引”（P3 可阅读 P1 测试以确定断言口径？clean-room 规则按 STATUS D5：允许读 P1 测试，不允许读产品 src；P3 任务卡为准）；
- fixtures：**合成二进制构造器**（hashfs 最小归档、SII 文本样例、PMG/PPD/sector/DDS 布局样本）提交仓库；真实游戏数据只在 P5/可选 CI（ENV 指定路径），不入库。

### 8.2 测试层级与门禁

| 层级 | 内容 | 工具/门槛 |
|---|---|---|
| 单元 | 每个包 table-driven：lexer token、SII 转换规则、schema 校验、hashfs 字段边界、DDS/PMG/PPD/sector 解析、投影/几何公式、JSON 格式、图/环/评分、bin-pack | `go test ./internal/...`；覆盖率：parser ≥90% lines、generator ≥90%；二进制解码关键分支 ≥95% |
| Golden | 合成 fixture 的**期望输出字节**（含 JSON、PNG 像素摘要、GeoJSON）；期望值从 REQ 例子/公式推导（不能从 TS 输出复制？P5 才做真实对照；P3 可为合成数据自造期望） | `testdata/golden/`；diff 失败即 fail |
| Fuzz | hashfs header/entry/metadata 偏移、SII lexer、3nk、DDS/PPD 指针表、JSON 解析 | `go test -fuzz` 各包 ≥30s smoke（CI 夜间）；无 panic/OOM/无限循环 |
| 集成 | CLI 子进程：parser 3 模式、generator 12 命令；退出码/文件布局/--dryRun/--help | `go test ./cmd/...`；与 REQ-PARSER-CLI / REQ-GEN-001..028 逐条对应 |
| 确定性 | 同输入两次运行产物 hash 相等；并行运行（GOMAXPROCS=1/11）结果一致 | 集成测试断言 sha256 |
| 性能 | `go test -bench` 基准 + CLI wall/RSS 记录 | benchmark 结果入库（benchstat），PR 不得回退 >10%（参考机） |
| 静态/供应链 | `go vet`、gofmt、staticcheck（工具非依赖）、`govulncheck`、`GOFLAGS=-mod=readonly`、notices 校验 | CI 全绿 |
| REQ 映射 | 每条 REQ 至少一个 Go 测试名（`TestREQ_PARSER_SCS_002_...` 命名便于反查）；维护 `docs/testmap-parser-generator.md` | P3 完成时 273+105 REQ 映射 100%（可豁免项需 lead 批准） |

### 8.3 P3 测试作者注意（易错点）

- 二进制测试必须覆盖 **字节边界/截断/非法偏移**（P1 的 RangeError/断言路径），并断言“不 panic + 返回 error”；
- JSON 测试必须覆盖 **省略字段/0 与 false/大整数/负零/指数边界**；
- SII 测试必须覆盖 **`@include` 忽略/收集双语义、localization 包装、3nk 短文件**；
- generator 测试以 **REQ 公式**为准（不要只复刻 P1 输出；P1 缺陷按 BUG-CAND 修复语义测试）；
- 跨包接口测试用 `internal/mapdata` 类型 + 05-interfaces 结构；不得 import 原 src。

## 9. 决策清单、阻塞项与开放问题

### 9.1 需 lead 批准的决策

| ID | 决策 | 推荐 | 影响/动作 |
|---|---|---|---|
| D-PG-01 | 包目录命名 `internal/{parser,generator}` vs cli-lifecycle §6 的 `internal/tools/*` | 本文件按任务卡；建议 P4 启动前统一（两者可共存，`internal/tools` 薄封装） | 目录结构/文档同步；不影响行为 |
| D-PG-02 | GDeflate 纯 Go 端口（含 Apache-2.0 NOTICE） | 批准；M1 spike 为门禁 | 许可/NOTICE；spike 工作量 3-5 人日 |
| D-PG-03 | CityHash vendor 端口 pin 1.0.2 + 向量 | 批准 | 许可（MIT）；与 addon 一致 |
| D-PG-04 | contours 的 polygol/delaunay 依赖或全自研 | spike 后定；默认自研/候选库仅 contours（非产品关键） | allowlist/许可/工期 |
| D-PG-05 | JSON 浮点格式由 `jsonx` 自研（ECMAScript 语义） | 批准（P5 字节一致的必要条件） | P4 实现 1 人日 + 边界测试 |
| D-PG-06 | spritesheet 像素验收策略（坐标表字节、像素容差 ≤2/255） | 批准；若需字节级 PNG 再评估 | P5 验收标准 |
| D-PG-07 | roundabouts debug 文件写入目录（P1=cwd） | 建议 Go 写 outputDir；P5 登记有意差异（REQ-GEN-OPEN-02） | 行为差异/ADR |
| D-PG-08 | **P2 数据附录（阻塞）**：DLC guard 表（ATS 70+SCS 映射/ETS2 26）、CountryId→guard、company 分支后缀表、label metadata/`usa-labels-meta.json`、ferry 名称/特殊点/服务表、LaneSpeedClass 默认限速表、dealer 品牌表 | **必须在 P4-M0 前补入 REQ-MAP/REQ-GEN 附录或 map-data.ts**；否则 P4 无法 clean-room 正确实现 | lead 指派 P2 增补任务；P4-M0 checklist |
| D-PG-09 | 性能预算（§5）与 P5 门禁（wall ≤×1.05/RSS ≤×1.15） | 批准；参考机为当前 M3 Pro | P4/P5 验收 |
| D-PG-10 | 二进制 SII（BSI）明确不支持 | 批准（REQ-PARSER 无此需求；遇到按解析错误处理） | 需求边界记录 |
| D-PG-11 | 跨平台输出确定性（readdir 顺序/大小写） | P4/P5 同平台对照；P6 处理跨平台差异矩阵 | P6 风险 |
| D-PG-12 | 是否在 P4 阶段实现“非产品 9 命令” | 建议按 CLI 契约实现（D9 全量，工期见 §7.2 M8）；可分批但不改变契约 | 工期/优先级 |

### 9.2 开放问题（P2/P3 前澄清）

1. **Q-PG-01**：`REQ-PARSER` 的 273 REQ 中 25 个 MapData/10 个 DefData 字段的 JSON 编码（SER-01..06）与 map-data.ts 一致；`jsonx` 是否作为 **libs.ts 的 Go 等价公共包**（推荐是），需与 libs/io 接口 owner 对齐。
2. **Q-PG-02**：`REQ-MAP-020` 的 `GeneratorExitCode` 与本设计的 generator CLI 退出码映射（0/1/2）在 `internal/generator/cli` 还是 `internal/cli` 实现——建议 CLI 层统一（与 cli-lifecycle §2.6 一致）。
3. **Q-PG-03**：parser 错误日志文案是否属于契约（Q-IF-05 说否）；P5 仅校验级别/退出码/关键 token（如 missing JSON files、unknown focus city）。
4. **Q-PG-04**：资源嵌入的 Natural Earth 数据版本/许可（Natural Earth public domain；需要在 NOTICE 注明来源 URL/版本）——build-system §5.2 流程。
5. **Q-PG-05**：P4 期间是否允许将 P1 golden 产物（JSON/icons）作为**测试期望**进入 clean-room 仓库（体积大、含游戏数据派生内容）→ 建议不入库，P5 运行时生成并比对（D-PG-08 决策）。


## 10. 附录

### 10.1 REQ-PARSER 域 → Go 包 → P1 证据映射

| REQ-PARSER 域（编号） | REQ 数（约） | Go 包 | P1 测试证据（WP4 26 文件/135 tests 摘要） |
|---|---|---|---|
| CLI-001..015 | 15 | `internal/parser/cli` | index-*.test.ts（all/defs/icons/dry-run/no-home/unreachable） |
| SCS-001..026 | 26 | `internal/parser/scs` | scs-archive 相关 fixture 测试（T13 等） |
| SII-001..014 / JSON-001..012 | 27 | `internal/parser/sii` | sii-parser / convert 相关测试 |
| SCH-001..021 | 21 | `internal/parser/schema` | sii-schemas 测试（ajv 校验） |
| BIN-001..025 | 25 | `internal/parser/binary`、`icons` | pmg/ppd/dds/icons 测试 |
| DEF-001..032 | 32 | `internal/parser/def` | def-parser 测试（含 achievements 12 子记录） |
| SEC-001..027 | 27 | `internal/parser/binary/sector.go` | sector-parser 测试（版本化 struct） |
| ASM-001..025 | 25 | `internal/parser/mapfiles` | map-files-parser 测试（all/defs/icons、usa/europe） |
| OUT-001..027 / SER-01..06 | 33 | `internal/parser/output`、`internal/libs/jsonx` | writeArrayFile/JSON 编码测试 |
| ADDON-001..006 | 6 | `internal/parser/scs`（无 cgo 替代） | addon 端口测试（P4 用 golden 替代） |
| ERR / LOG / CLEANUP / NFR | ~30 | 各包 + `internal/libs/log` | 错误路径/日志/死代码清理决策 |
| **合计** | **273** | — | WP4：26 测试文件 / 135 tests（reports/wp-4-parser.md） |

### 10.2 generator 12 子命令 → 包 → REQ 映射

| 子命令 | Go 文件 | 覆盖 REQ | 产品可达（launcher） |
|---|---|---|---|
| `parser`（不在 generator） | — | REQ-PARSER | ✅（parse 阶段） |
| `graph` | `commands/graph.go` + `graph/` | REQ-GEN-018/029..052 | ✅（graph 阶段） |
| `map` | `commands/map.go` + `geojson/map.go` | REQ-GEN-017/053..074 | ✅（map 阶段） |
| `spritesheet` | `commands/spritesheet.go` + `spritesheet/` | REQ-GEN-019/097/098 | ✅（icons 阶段） |
| `roundabouts` | `commands/roundabouts.go` + `roundabouts/` | REQ-GEN-020/088..096 | 契约可达（非 launcher 阶段） |
| `data-subset` | `commands/data-subset.go` | REQ-GEN-026 | 契约可达 |
| `prefab-curves` | `commands/prefab-curves.go` | REQ-GEN-028/086 | 契约可达 |
| `ets2-villages` | `commands/ets2-villages.go` | REQ-GEN-027/084 | 契约可达 |
| `extra-labels` | `commands/extra-labels.go` | REQ-GEN-021/081/082 | 契约可达（依赖 D-PG-08 数据） |
| `footprints` | `commands/footprints.go` | REQ-GEN-022/087 | 契约可达 |
| `contours` | `commands/contours.go` | REQ-GEN-023/085 | 契约可达 |
| `achievements` | `commands/achievements.go` | REQ-GEN-024/075..079 | 契约可达 |
| `search` | `commands/search.go` | REQ-GEN-025/083/084 | 契约可达 |

### 10.3 产物与 P5 manifest 清单

**parser**（`HOME/map/parser/`，布局不变，REQ-PARSER-OUT-001/024/025）：
- `<map>-{nodes,roads,prefabs,prefabDescriptions,companies,companyDefs,cities,countries,cargoes,ferries,mapAreas,pois,dividers,signs,signDescriptions,models,modelDescriptions,cutscenes,triggers,trajectories,roadLooks,achievements,routes,mileageTargets,elevation}.json`（25 个；defs 模式为 10 个 DefData 子集）
- `icons/<icon>.png`（含 `<map>-map4k.png`）
- `<map>-version.txt`（版本串，无尾随换行）

**generator**：`{map}-graph.json`、`{map}-graph-demo.json`、`graph-debug.geojson`、`{ats,ets2}.geojson`、`{map}-roundabouts.json`、`sprites.png/@2x.png`、`sprites.json/@2x.json`、`{ats,ets2}-{achievements,contours,footprints,search}-*.geojson`、`{map}-prefab-curves.geojson`、`ets2-villages.geojson`、`extra-labels.{geojson,json}`、`{map}-<key>.json`（data-subset 25 个）——完整表见 REQ-GEN §14。
- P5 manifest：`{path, size, sha256, kind(json/png/geojson/text)}` × 全部产物；另存 `inventory.json`（inputs：.scs 文件名+大小+mtime 指纹、parser 输出文件清单）。

### 10.4 基线测量命令（可复现）

```bash
# 环境：macOS 27.2.1 / Apple M3 Pro / 36GB / Node v23.9.0 / Go 1.22.0（P1 基线；P3+ 1.27.4，ADR-018）
# 数据：ATS 游戏目录 24GB/58 .scs；P1 parser 输出 270MB
cd src
/usr/bin/time -l node --import tsx packages/clis/parser/index.ts \
  -i '/Users/<user>/Library/Application Support/Steam/steamapps/common/American Truck Simulator' \
  -o /tmp/parser-bench --dryRun -m all
/usr/bin/time -l node --import tsx packages/clis/generator/index.ts graph -m usa \
  -i '/Users/<user>/Library/Application Support/ATS Co-Driver/map/parser' -o /tmp/gen-bench --dryRun
/usr/bin/time -l node --import tsx packages/clis/generator/index.ts map -m usa \
  -i '/Users/<user>/Library/Application Support/ATS Co-Driver/map/parser' -o /tmp/gen-bench --dryRun --type geojson
/usr/bin/time -l node --import tsx packages/clis/generator/index.ts spritesheet -m usa \
  -i '/Users/<user>/Library/Application Support/ATS Co-Driver/map/parser' -o /tmp/gen-bench --dryRun
```

实测（2026-12-03，`--dryRun` 仍完成全部计算）：parser 47.96s/3.15GB；graph 3.91s/1.19GB；map 6.44s（内部 5.9s）/1.37GB；spritesheet 1.59s/0.20GB。

### 10.5 P4-M0 数据附录 checklist（D-PG-08，逐项 ✓/✗）

- [ ] DLC guard 表：ATS 70 个 guard 的 DLC 名集合（0=base；1..57；58..69 空集合）
- [ ] ATS `scsSource→guard` 映射（base_map.scs + 19 DLC 文件名；REQ-PARSER-DEF-003/SCS 使用）
- [ ] ETS2 26 个 guard 的 DLC 名集合 + scsSource 映射
- [ ] `AtsCountryIdToDlcGuard`（国家 id→guard，achievements eachDeliveryPoint/特殊运输使用）
- [ ] `LaneSpeedClass → 默认限速` 表（graph duration 公式；REQ-GEN-034 若未逐项列出则补）
- [ ] company 分支后缀表（`getBranchSuffix`，disambiguateCompanies）
- [ ] dealer 品牌显示名表（`toDealerLabel`）
- [ ] 默认 label metadata 文件（`usa-labels-meta.json`，当前仓库缺失）及其生成/分发策略
- [ ] ferry 名称/特殊点/服务区命名表（`FERRY_*`、Travemünde 等；REQ-GEN-069 已给部分）
- [ ] sector item 版本支持矩阵（当前游戏版本 907/已定义版本；未知版本行为）
- [ ] PPD/PMG/DDS 支持版本矩阵（PMG 21、PPD 已定义版本、DDS 格式 78/91/88）
- [ ] sprite 图标白名单（.mat 扫描名单，REQ-PARSER-BIN-022/REQ-GEN §15）

### 10.6 引用

- 需求：`04-requirements/REQ-PARSER.md`、`REQ-GEN.md`、`REQ-MAP.md`、`REQ-NAV.md`（graph 消费）、`REQ-LAUNCH.md`/`REQ-PLAT.md`（CLI 集成）。
- 接口：`05-interfaces/parser.ts`、`generator.ts`、`map-data.ts`、`libs.ts`、`navigation.ts`；`INTERFACE-MAP-PARSER.md`、`INTERFACE-MAP-GEN.md`、`INTERFACE-MAP-MAPDATA.md`、`INTERFACE-MAP-LIBS.md`。
- 设计/计划：`06-go-design/cli-lifecycle.md`（ADR-013）、`06-go-design/build-system.md`、`00-master-plan.md`、`phase-2-plan.md`、`ADR.md`（ADR-001/002/008/009/013）、`STATUS.md`。
- 测试/报告：`reports/wp-4-parser.md`、`reports/wp-5-generator.md`、`reports/p2-w3-parser.md`、`reports/p2-w3-generator.md`、`reports/interface-gate-report.md`。
- 真实数据规模与基线：本文件 §1.3 / §10.4（2026-12-03 实测）。

### 10.7 文档维护

1. 本设计任何决策（PG-01..15、D-PG-01..12）变更需 lead 批准并在 §9 记录；实现偏离需登记 ADR/P5 有意差异。
2. P4 里程碑完成后回填“实际耗时/内存/偏差”到 §5/§7，并把 P5 实测结果链接到 `reports/phase-5-regression.md`。
3. 数据附录（§10.5）逐项关闭后，在 REQ 文档/ map-data.ts 中标注对应来源与版本，避免 P4 猜测。
4. 与 `cli-lifecycle.md`/`build-system.md` 冲突时：产品 CLI/形态以 cli-lifecycle（ADR-013）为准，依赖/许可/构建以 build-system 流程为准，本文件负责 parser/generator 内部实现细节。
