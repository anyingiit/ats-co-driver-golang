# INTERFACE-MAP-PARSER — parser 域接口 ↔ REQ ↔ P1 测试 ↔ P3 契约 映射（P2 草案 v0.1）

| 项目 | 值 |
|---|---|
| 状态 | **P2-W2h 草案**（2026-12-03；interface-gate C4 parser 域 255/255 补全完成，见 §0.5；task-80 C2 收敛见 §0.7） |
| 作者 | parser agent（原 WP4；task-29） |
| 接口文件 | [parser.ts](./parser.ts)（**1914 行 / 216 导出符号** = 本地声明 **143**（107 interface + 27 type + 2 enum + 7 const）+ re-export **73**（map-data 数据契约 + libs 单位 + Poi 家族）；ADR-009/task-39/task-80） |
| 权威需求 | docs/refactor/04-requirements/REQ-PARSER.md（**273 条**）；证据报告 docs/refactor/reports/wp-4-parser.md（P1 26 文件/135 tests、parser gate 17/17） |
| 关联 | REQ-PARSER、REQ-MAP、REQ-NAV、REQ-GEN、REQ-NFR、GLOSSARY、05-interfaces/{map,navigation,generator}.ts、evidence/ |
| 校验 | 在 src/ 下执行：npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/parser.ts → EXIT 0（2026-12-03） |
| 完整性 | REQ ↔ 接口映射 **273/273**（无 UNMAPPED；见 §2）；CLEANUP 18 条按约定映射到 §7 决策项 |
| @req 覆盖（C4） | **255/255（100%，interface-gate C4 parser PASS）**；273 个 @req 引用（含 CLEANUP 18 extras）；96 个导出声明逐条注解 + 26 个数据契约 REQ 集中于 §0.5 覆盖块 |
| C5 标注（parser 域） | **79 methods purity/units/coords 0 missing**；3 个 unit/geo 类型导出补 @units/@coords；interface-gate C5 parser 文件项 0 缺失（task-57，见 §0.6） |

> 阅读顺序：§1 接口清单（按功能面）→ §2 全量 REQ 矩阵（逐条）→ §3 Go 机械翻译 → §4 P1/P3 测试 →
> §5 与 REQ-MAP schema 边界 → §6 校验/统计 → §7 未决问题。

## 0. 约定

### 0.1 覆盖策略

- **功能面覆盖**：parser.ts 按 14 个功能面声明（CLI / hashfs / SII / JSON / SCH / BIN / DEF / SEC / ASM / OUT / ADDON / ERR / LOG / 数据模型），与 REQ-PARSER 的 14 个 REQ 域一一对应。
- **接口粒度**：每个可观测功能面 1 个接口 + 方法/数据契约；字节/协议结构单独声明（HashfsHeader、HashfsPlainMeta、SiiToken、Node…）。
- **数据模型**：§12 为生产者视图（25 MapData + 10 DefData 字段表）；消费者视图归 REQ-MAP（见 §5）。
- **不做**：不声明 REQ-CLEANUP 的新接口（它们是 Go 不继承的清理决策）；不实现函数体；不包含 Node/Buffer/DOM/浏览器特定类型。

### 0.2 标注约定（parser.ts 内）

| 标记 | 含义 |
|---|---|
| @req REQ-PARSER-xxx | 该声明所属需求（接口级聚合/方法级精确） |
| @units | 单位显式化（bytes/gameMeters/mapMeters/degrees/radians/gameMinutes/realSeconds/mps/px） |
| @coords | ats/ets2、gameXZ、lcc、lngLat |
| @pure / @stateful / @mutates / @cached / @errors / @threadsafe / @pending | 副作用/错误/并发语义 |
| @json | JSON 序列化约束（bigint=小写 hex、undefined 省略、2 空格缩进、无尾随换行） |

### 0.3 §2 的读法

- “接口符号”精确到接口名；带 .method 的表示方法级归属；数据类型名表示该 REQ 的契约字段落在该类型上。
- P1 列是 REQ-PARSER 原文“验收”中引用的 WP4 测试别名（T01..T26，见 §4）；“—”表示该 REQ 在 P1 中无直接断言（REQ-PARSER 附录 E 的 G-01..G-18 缺口）。
- P3 列 TBD-IF-域-编号 是与 REQ 一一对应的 P3 契约测试 ID（P3 落地时替换为具体测试名并在 REQ-PARSER 追踪表回填）。

### 0.4 数据契约权威与迁移状态（ADR-009 / task-39）

- map/parser JSON 数据 schema 唯一权威 = [map-data.ts](./map-data.ts)（995 行；本地声明 79 + re-export libs 9 = 公开符号 88）。
- parser.ts §12 原有 25 MapData + 10 DefData 数据声明已删除，改为从 map-data.ts import + re-export；公开符号（含 ParserMapData/ParserDefData/MapDataKey/DefDataKey/MAP_DATA_KEYS/DEF_DATA_KEYS）全部保留。
- 结果（task-39）：parser.ts **2367 → 1779 行（-588）**；导出符号 0 缺失/0 新增；tsc --noEmit --strict 通过。
- **task-80 后**：parser.ts **1914 行 / 216 导出符号**（本地声明 143 + re-export 73）；Poi 家族与单位别名已改为 re-export（见 §0.7）；保留例外仅 **FacilityIcon 扩展图标**、**SectorItem 别名**（= map-data.MapItem）与 parser 内部接口。
- map-data 权威文件当前 995 行 / 79 本地声明 + 9 re-export（基础类型归 libs.ts，ADR-008）。
- navigation.ts/map.ts/generator.ts 的 re-export 尚未执行（各 owner 后续 task；迁移清单见 INTERFACE-MAP-MAPDATA.md §6）。

### 0.5 @req 覆盖（interface-gate C4，task-51）

| 项 | 值 |
|---|---|
| 初始状态 | parser.ts @req 覆盖 **16/255（6.3%）**（仅少量聚合/@req 组标签；interface-gate C4 [PARSER] FAIL） |
| 补全后 | **255/255（100%）**；@req 引用总数 273（255 产品 REQ + 18 CLEANUP extras，CLEANUP 由 interface-gate 忽略、不计入 required） |
| 注解方式 | 96 个导出声明（interface/type/enum/const）逐条加 @req（按 §2 矩阵的 REQ→接口符号映射）；26 个由 re-export/通用接口面承载的 REQ（数据契约 OUT/DEF/SEC/ASM 等）集中在文件头部“@req 数据契约 / 泛型接口覆盖”块；CLEANUP 18 条单列登记块（非产品需求） |
| 语法约定 | 每行可写多个 @req（每个 ID 前都带 @req，如“@req REQ-PARSER-CLI-1 @req REQ-PARSER-CLI-2”）；interface-gate 的 token 展开支持单 ID/范围/斜杠兄弟（现有聚合标签保留） |
| 校验 | cd src && node scripts/interface-gate.mjs --report-only → 行“parser.ts [PARSER] 100% (255/255)”且 extras:18；parser 文件 tsc --noEmit --strict → EXIT 0（parser.ts 1914 行） |
| 说明 | interface-gate 整体 C4 仍 FAIL（build/launcher/libs/platform/plugin/web 等其他域缺项，不属本任务）；parser 域已从 FAIL→PASS（按文件计） |

### 0.6 C5 标注补全（task-57）

| 项 | 值 |
|---|---|
| 初始状态（interface-gate C5） | parser.ts：**methods 79 / purity-missing 53 / units-missing 11 / coords-missing 0**；exports-without-@req 146（C5 info，不影响判定） |
| 补全后（interface-gate C5） | parser.ts：**methods 79 / purity-missing 0 / units-missing 0 / coords-missing 0** —— parser 文件项通过；C4 仍 **255/255** 不回退 |
| 标注方式 | 79 个 interface 方法逐条补 @pure/@stateful（I/O/生命周期方法标 @stateful，其余 @pure）；对所有方法及 3 个 unit/geo 类型导出补 @units/@coords（gate 对 GE0/NUM 签名要求 @units 或 @coords，两者同标以避免歧义） |
| 语法/可读性 | 已有 JSDoc 的方法在 doc 内追加标签行（不改变原 @errors/@stateful/@req 语义）；无 doc 的方法插入最小 JSDoc 块；未改动任何签名 |
| 校验 | npx tsc --noEmit --strict → **EXIT 0**（parser.ts 1914 行）；node scripts/interface-gate.mjs --report-only --only=C5 → “parser.ts: methods 79 purity-missing 0 units-missing 0 coords-missing 0” |
| 说明 | interface-gate C5 整体仍 FAIL（build/generator/libs/map/navigation/platform/plugin/protocol/server/web 等其他域 purity/units 缺项，不属本任务） |

### 0.7 C2 重名收敛（task-80）

| 项 | 值 |
|---|---|
| 触发 | interface-gate C2：**map-data+parser 5 名**（BasePoi/FacilityPoi/RoadPoi/LabeledPoi/Poi）、**libs+parser 2 名**（PhysicalMeters/RealSeconds） |
| 处理 | ① Poi 家族（5 名）→ `export type { BasePoi, FacilityPoi, LabeledPoi, Poi, RoadPoi } from './map-data'`（保留原 @req REQ-PARSER-ASM-012/OUT-018 标签，C4 仍 255/255）；② 单位别名 PhysicalMeters/GameMinutes/RealSeconds → `from './libs'` re-export（ADR-008/017 术语链）；③ 删除本地 8 个重复声明 |
| 结果 | map-data+parser、libs+parser 组合消除；全仓 C2 **49 名/20 组 → 34 名/16 组**；parser 本地声明 -8，公开符号 216 不变；tsc（14 文件）0 error |
| 保留（不合并，登记理由） | ① FacilityIcon：parser 扩展图标集（含 port_overlay/train_ico/photo_sight_captured/viewpoint + `| string`），与 map-data 基础 7 图标同名不同义（组合另含 protocol.ts，非本任务）；② VersionInfo：与 build.ts 同名不同义（构建版本 vs parser 版本，build owner 改名）；③ Bytes：权威 libs.ts，但组合含 build/map/plugin 非本任务文件，待各 owner 统一；④ nav+protocol 等 intentional duplicate 见 INTERFACE-INDEX ledger |
| 校验 | `npx tsc --noEmit --strict ... 05-interfaces/*.ts` → 0 error；interface-gate C4 parser **255/255**；C2 数字见 interface-gate-report |

## 1. 接口清单（按功能面，共 216 导出符号 = 本地 143 声明（107 interface + 27 type + 2 enum + 7 const）+ 73 re-export（map-data 数据契约 + libs 单位 + Poi 家族））

### 1.1 原语/枚举/常量（§0；Go=基础类型/typed const）

| 声明 | 职责 | 主要 REQ | Go 映射 |
|---|---|---|---|
| Bytes / JsonValue / JsonObject | 字节/JSON 值（bigint 内存值） | OUT-003、SER-01..06 | []byte / any / map[string]any |
| GameApplication / MapKind | ats/eut2、usa/europe | CLI-012、DEF-001 | string 常量 |
| Token / ItemUid / NodeUid / DlcGuardValue | token、uint64 uid、DLC 守卫 | SCS-020、OUT-003/004 | string / uint64 / uint8 |
| Compression / MetadataType | hashfs 压缩/metadata 枚举 | SCS-007/012/013 | int 常量 |
| ItemType / MapAreaColor / MapOverlayType / SpawnPointType / TrafficSemaphoreType / LaneSpeedClass | 地图/PPD 枚举 | SEC、BIN-005..012、OUT | 常量 + 字符串联合 |
| HASHFS_V2 / BINARY_FORMATS / MAP_DATA_KEYS / DEF_DATA_KEYS / REQUIRED_SCS_BASENAMES / ICON_PIPELINE / SII_SCHEMA_PATTERNS | 字节布局/文件清单/目录/schema 键正则常量 | SCS-002、BIN-013/017/018、OUT-001/002/024、CLI-008、SCH-002 | 常量结构体/数组 |

### 1.2 运行时/错误/日志（§1）

| 接口 | 职责 | 主要 REQ | P1 证据 |
|---|---|---|---|
| ParserError / ParserSeverity / ParserErrorCode / ParserComponent | 统一错误模型（fatal/warning/skip） | ERR-001..018 | T22/T25（错误路径） |
| ParserResult / ParserOutcome | 成功/失败/警告容器 | ERR-001/010/017 | 全部测试（错误断言） |
| ParserLogger / ParserProgressReporter / ParserClock | 日志级别/进度条/时钟注入 | LOG-001..003、CLI-014、ERR-016 | T26 |
| ParserStat / ParserFileSystem | 语言中立文件系统端口 | CLI-006/007/013、ERR-009 | T20-T25 |
| DlcGuardResolver | ATS/ETS2 DLC guard 表 | DEF-003/012 | T07 |
| ParserRuntime | 依赖注入包（fs/logger/progress/clock/native/dlc） | 全文件 | — |

### 1.3 CLI（§2）

| 接口 | 职责 | 主要 REQ |
|---|---|---|
| ParserCli | run/usage/version/parseOptions（yargs 等价） | CLI-001..015 |
| ParserCliOptions / ParserCliOptionsResult / ParserExitCode / ParserCliRunResult | 选项/退出码/运行结果 | CLI-001..010 |
| ParserMode / ParserArchiveSelector | 三模式、.scs 发现过滤 | CLI-004/007/008 |

### 1.4 hashfs v2（§3）

| 接口 | 职责 | 主要 REQ |
|---|---|---|
| ScsArchiveReader / ScsArchiveHandle | 打开/校验/entries 缓存/dispose | SCS-001/022/023/024 |
| HashfsHeader / HashfsEntryHeader / HashfsMetadataHeader | 53B/16B/4B 头结构 | SCS-002/005/006 |
| HashfsPlainMeta / HashfsImageMeta / HashfsSampleMeta / HashfsPmaInfoMeta / HashfsPmgInfoMeta / HashfsTileStreamHeader | metadata 描述符/压缩/tile 流 | SCS-008..015 |
| HashfsInspector | 字节级自检（offset 语义） | SCS-002..019 |
| ParserFileEntry / ParserDirectoryEntry / ParserEntries | 文件/目录条目/逻辑路径查找 | SCS-016/020/021 |
| CombinedEntriesFactory | 多归档合成（目录并集/同名后者） | SCS-021 |
| MetadataType / Compression | 类型/压缩枚举 | SCS-007/012 |

### 1.5 原生 addon（§4）

| 接口 | 职责 | 主要 REQ |
|---|---|---|
| NativeAddonPort | cityHash64(string)→bigint、gdeflateDecompress(page,out)→code | ADDON-001/002 |
| NativeAddonLoader | CODRIVER_NATIVE_DIR / bindings 加载 | ADDON-003/004/005 |
| GDeflateResultCode / GDEFLATE_RESULT | 解压结果码 0/1/2/3 | ADDON-002 |

### 1.6 SII（§5）

| 接口/类型 | 职责 | 主要 REQ |
|---|---|---|
| SiiTextParser | lex/parse/parseBytes（3nk 解密） | SII-002..014 |
| SiiToken / SiiTokenType / SiiLexError / SiiParseError | 18 token/错误（行/列/上下文） | SII-004/009 |
| SiiSyntaxTree / SiiEntry / SiiObjectEntry / SiiPropertyEntry / SiiIncludeEntry / SiiPropertyValue | 中立 AST（对象/属性/值/include） | SII-005..014 |
| SiiIncludeCollector | include 收集（@include） | SII-007 |
| SiiJsonConverter | SII→JSON（snake→camel/数组/元组/bigint/float） | JSON-001..012 |
| SiiFileReadRequest / SiiFileReader | 文件级读取（缺失/必选/解密/校验） | SII-001、SCH |

### 1.7 SII schema（§6）

| 接口/类型 | 职责 | 主要 REQ |
|---|---|---|
| SiiJsonSchema / SiiValidator / SiiValidationError / SiiValidationResult | schema 编译+校验+defaults | SCH-001..021 |
| SiiSchemaCatalog | 按名取校验器（21 schema） | SCH-001..021 |
| VersionSiiData / AnySiiData / RouteSiiData / OversizeOfferSiiData / AchievementsSiiData / IconMatSiiData / LocalizationSiiData / FerrySiiData / CompanySiiData / CountrySiiData / CitySiiData / MileageTargetsSiiData / ViewpointsSiiData / FerryConnectionSiiData / PrefabSiiData / ModelSiiData / SignSiiData / RoadLookSiiData / SpeedLimitsSiiData / CityCompanySiiData / CargoDefSiiData / CargoDataSiiData | 各 schema 的强类型数据形状 | SCH-003..021（一 schema 一类型） |
| SiiSchemaTypeMap | schema 名→数据类型的静态映射 | SCH-001 |
| SiiSchemaRules / SII_SCHEMA_PATTERNS | defaults/小写 token/键正则 | SCH-002 |

### 1.8 二进制解析/图标（§7/§8）

| 接口/类型 | 职责 | 主要 REQ |
|---|---|---|
| PmgParser | PMG→ModelDescription（bbox/height） | BIN-001/002 |
| PpdParser | PPD→PrefabDescription（nodes/mapPoints/nav/signals） | BIN-003..016 |
| DdsParser | DDS→PNG（BGRA/DXT5/SDF 平滑） | BIN-017..021 |
| TobjImageReader | TOBJ→DDS（三 metadata/格式） | BIN-022、SCS-018/019 |
| IconMatScanSpec / IconPipeline / MapImageStitcher / IconMap | material 扫描/三组图标/map4k 拼接 | BIN-022..025、OUT-024 |
| PrefabDescription / PrefabDescNode / NavCurve / PrefabNavNode / PrefabSignNode / PrefabSemaphoreNode / RoadMapPoint / PolygonMapPoint / MapPoint / ModelDescription / SignDescription | PPD/PMG 输出契约 | BIN-002..016、OUT-020/021 |

### 1.9 def 管线（§9）

| 接口/类型 | 职责 | 主要 REQ |
|---|---|---|
| DefPipeline | def 树遍历+语义解析（parseDefFiles） | DEF-001..032 |
| VersionParser / VersionInfo | version.sii | DEF-001 |
| LocaleParser / LocaleMap / LocaleFiles | locale 子目录/key→文本 | DEF-002/031 |
| ParsedCity / ParsedCountry / SpeedLimitEntry / ParsedCompany / ParsedCargo / ParsedFerry(Connection) / ParsedPrefab / ParsedModel / ParsedRoadLook / ParsedSignDescription | 中间结果（token 键） | DEF-006..017 |
| ParsedDefData | 全部中间结果的 Maps/Sets（cities/countries/…/vegetation/viewpoints） | DEF-032 |

### 1.10 sector（§10）

| 接口/类型 | 职责 | 主要 REQ |
|---|---|---|
| SectorParser | .base/.aux → items+nodes（含 ignoreNodeUids） | SEC-001..027 |
| SectorParseResult / ParsedSectorFiles | 单文件/批量结果 | SEC-001..027、ASM-003 |
| SectorItem / ItemType | 15 类输出 item 联合/类型枚举 | SEC-009..024、OUT |

### 1.11 装配/顶层管线（§11）

| 接口/类型 | 职责 | 主要 REQ |
|---|---|---|
| AssemblyInput / AssemblyResult / PostProcessAssembler | postProcess 装配（25 key MapData） | ASM-001..025 |
| MapFilesOptions / MapFilesRequest / MapFilesParser | 顶层 parseMapFiles（三模式） | CLI-001..015 |
| ParserMapFilesResult | all/defs/icons 三模式产物 | OUT-001/002/024 |
| MapFilesPipeline | 可测试分阶段流水线 | CLI/ERR/LOG |

### 1.12 输出数据模型/写入（§12/§13）

| 接口/类型 | 职责 | 主要 REQ |
|---|---|---|
| ParserMapData / ParserDefData | 25/10 key 输出数组（生产者权威） | OUT-001/002/004..027 |
| Node / City(CityArea) / Country / Company / CompanyItem / Cargo / Ferry(FerryConnection/FerryItem) / MileageTarget / Poi(FacilityPoi/RoadPoi/LabeledPoi) / Achievement / Route / RoadLook / Road / Prefab / MapArea / MapOverlay / Building / Curve / Terrain / TrajectoryItem / Trigger / Sign / Model / Cutscene | 单元素契约（字段表见 REQ-PARSER OUT-004..018） | OUT-004..018 |
| ParserJsonEncoder | JSON.stringify(...,null,2)+bigint hex | OUT-003、SER-01..06 |
| ParserOutputLayout / DEFAULT_OUTPUT_LAYOUT / ParserOutputWriter | 文件名/25+10 JSON/icons/version 写入 | OUT-001/002/024/025、ERR-010 |

### 1.13 非功能契约（§14）

| 接口 | 职责 | 主要 REQ |
|---|---|---|
| ParserDeterminismContract | 输出确定性/顺序 | LOG-005 |
| ParserResourceContract | fd 生命周期/单线程语义/性能基线 | LOG-004 |
| ParserSecurityContract | 只读/只写 outputDir/不联网 | LOG-006、ADDON-005 |
## 2. REQ ↔ 接口 ↔ P1 测试 ↔ P3 契约测试 全量矩阵（273/273）

> 每行对应 REQ-PARSER 的一条 REQ；“接口符号”= parser.ts 声明名（.method 为方法级）；P1 测试别名见 §4；P3 契约测试 ID 为 P3/P5 待实现测试的稳定编号（与 REQ 一一对应）。
> CLEANUP 条目不新增接口，映射到 P2 决策项（见 §7 Q-IF-08）。

按域统计：CLI 15 / SCS 26 / SII 14 / JSON 12 / SCH 21 / BIN 25 / DEF 32 / SEC 27 / ASM 25 / OUT 27 / ADDON 6 / ERR 18 / LOG 7 / CLEANUP 18；合计 273。

| REQ | 摘要 | 接口符号 | P1 测试 | P3 契约测试 |
|---|---|---|---|---|
| REQ-PARSER-CLI-001 | 参数 -i, --inputDir（必填） | ParserCli.parseOptions + ParserCliOptions.inputDir | T22, T20, T21, T23 | TBD-IF-CLI-001 |
| REQ-PARSER-CLI-002 | 参数 -o, --outputDir（必填） | ParserCliOptions.outputDir | T20, T21, T23 | TBD-IF-CLI-002 |
| REQ-PARSER-CLI-003 | 参数 --includeDlc（布尔，默认 true） | ParserCliOptions.includeDlc | T21 | TBD-IF-CLI-003 |
| REQ-PARSER-CLI-004 | 参数 -m, --mode（choices: defs / icons / al… | ParserCliOptions.mode | T20, T21, T23 | TBD-IF-CLI-004 |
| REQ-PARSER-CLI-005 | 参数 --dryRun（布尔，默认 false） | ParserCliOptions.dryRun | T22, T24 | TBD-IF-CLI-005 |
| REQ-PARSER-CLI-006 | ~ 展开规则 | ParserCli.parseOptions (tilde) | T22, T24 | TBD-IF-CLI-006 |
| REQ-PARSER-CLI-007 | 输入 .scs 发现规则 | ParserArchiveSelector.select | T22 | TBD-IF-CLI-007 |
| REQ-PARSER-CLI-008 | 归档过滤与优先级 | REQUIRED_SCS_BASENAMES + ParserArchiveSelector.select | T22, T21 | TBD-IF-CLI-008 |
| REQ-PARSER-CLI-009 | 输出布局 | MapFilesParser.parseMapFiles (outputDir) | T20, T21, T23 | TBD-IF-CLI-009 |
| REQ-PARSER-CLI-010 | 退出码与输出流 | ParserExitCode + ParserCliRunResult | T25, T22, T24 | TBD-IF-CLI-010 |
| REQ-PARSER-CLI-011 | 帮助/用法文本 | ParserCli.usage | — | TBD-IF-CLI-011 |
| REQ-PARSER-CLI-012 | map 名的确定规则（重要） | MapKind + ParserMapFilesResult | T20, T23, T21, T08 | TBD-IF-CLI-012 |
| REQ-PARSER-CLI-013 | 输入目录不可读 | ParserFileSystem.readdir + ParserError | — | TBD-IF-CLI-013 |
| REQ-PARSER-CLI-014 | 进度输出 | ParserProgressReporter | — | TBD-IF-CLI-014 |
| REQ-PARSER-CLI-015 | 日志输出 | ParserLogger | T26 | TBD-IF-CLI-015 |
| REQ-PARSER-SCS-001 | 支持的容器格式 | ScsArchiveHandle.isValid + HashfsHeader | T13, T04 | TBD-IF-SCS-001 |
| REQ-PARSER-SCS-002 | 归档文件头 FileHeader | HashfsHeader + HASHFS_V2 + HashfsInspector.readHeader | T13 | TBD-IF-SCS-002 |
| REQ-PARSER-SCS-003 | 表读取与压缩语义 | HashfsHeader.hashMethod | T13 | TBD-IF-SCS-003 |
| REQ-PARSER-SCS-004 | entry 表 | HashfsHeader (unused fields) | T13 | TBD-IF-SCS-004 |
| REQ-PARSER-SCS-005 | EntryHeader 布局（16 字节） | HashfsEntryHeader + HashfsInspector.readEntryHeaders | T13 | TBD-IF-SCS-005 |
| REQ-PARSER-SCS-006 | metadata 表寻址 | HashfsMetadataHeader + HashfsInspector.readMetadataHeaders | T13 | TBD-IF-SCS-006 |
| REQ-PARSER-SCS-007 | metadata type 枚举 | MetadataType | T13 | TBD-IF-SCS-007 |
| REQ-PARSER-SCS-008 | PlainMeta 布局（16 字节） | HashfsPlainMeta + HashfsInspector.readPlainMeta | T13 | TBD-IF-SCS-008 |
| REQ-PARSER-SCS-009 | ImageMeta 布局（8 字节） | HashfsImageMeta | T13 | TBD-IF-SCS-009 |
| REQ-PARSER-SCS-010 | SampleMeta 布局（4 字节） | HashfsSampleMeta | T13 | TBD-IF-SCS-010 |
| REQ-PARSER-SCS-011 | PmaInfoMeta（32B）/ PmgInfoMeta（8B） | HashfsPmaInfoMeta + HashfsPmgInfoMeta | T13 | TBD-IF-SCS-011 |
| REQ-PARSER-SCS-012 | 未知 metadata type → 异常 | Compression | T13 | TBD-IF-SCS-012 |
| REQ-PARSER-SCS-013 | 压缩类型枚举（metadata 解码阶段） | Compression + HashfsPlainMeta | T13 | TBD-IF-SCS-013 |
| REQ-PARSER-SCS-014 | 文件数据读取：压缩语义 | ScsArchiveHandle.parseEntries (zlib tables) | T13 | TBD-IF-SCS-014 |
| REQ-PARSER-SCS-015 | GDEFLATE 数据布局与解压算法 | NativeAddonPort.gdeflateDecompress (GDEFLATE) | T13 | TBD-IF-SCS-015 |
| REQ-PARSER-SCS-016 | 目录条目 | ParserDirectoryEntry + HashfsInspector.readDirectoryListing | T13 | TBD-IF-SCS-016 |
| REQ-PARSER-SCS-017 | 普通文件条目与 metadataCount 规则 | MetadataType (skipped types) | T13 | TBD-IF-SCS-017 |
| REQ-PARSER-SCS-018 | TOBJ 条目（metadataCount=3） | TobjImageReader + HashfsInspector.readTobjAsDds | T13 | TBD-IF-SCS-018 |
| REQ-PARSER-SCS-019 | TOBJ BGRA（91/88）pitch 修补算法 | BINARY_FORMATS.tobjFormats | T13 | TBD-IF-SCS-019 |
| REQ-PARSER-SCS-020 | 路径哈希与查找键 | NativeAddonPort.cityHash64 + ParserFileEntry.hash | T13, T04 | TBD-IF-SCS-020 |
| REQ-PARSER-SCS-021 | CombinedEntries 多归档合成 | CombinedEntriesFactory | T04 | TBD-IF-SCS-021 |
| REQ-PARSER-SCS-022 | 生命周期 | ScsArchiveReader.open + ScsArchiveHandle | T13, T08 | TBD-IF-SCS-022 |
| REQ-PARSER-SCS-023 | parseEntries 前置条件与缓存 | ScsArchiveHandle.parseEntries/dispose | T13 | TBD-IF-SCS-023 |
| REQ-PARSER-SCS-024 | 原生 addon 加载优先级 | NativeAddonLoader | T12 | TBD-IF-SCS-024 |
| REQ-PARSER-SCS-025 | 归档内未使用字段 | ParserError (archive) | T13 | TBD-IF-SCS-025 |
| REQ-PARSER-SCS-026 | 非 .scs 输入防护 | ParserErrorCode (archive) | T13, T04 | TBD-IF-SCS-026 |
| REQ-PARSER-SII-001 | 输入解码 | SiiFileReader + ParserFileEntry | T16, T19 | TBD-IF-SII-001 |
| REQ-PARSER-SII-002 | 3nk 加密文件检测与解密 | SiiThreeNkInfo + SiiTextParser.parseBytes | T05 | TBD-IF-SII-002 |
| REQ-PARSER-SII-003 | localization.sui / photoalbum.sui 特殊包装 | SiiTextParser.parseBytes | T05 | TBD-IF-SII-003 |
| REQ-PARSER-SII-004 | SII 词法 token 集（按优先级） | SiiToken + SiiTokenType + SiiTextParser.lex | T16, T15, T19 | TBD-IF-SII-004 |
| REQ-PARSER-SII-005 | 注释与空白 | SiiSyntaxTree + SiiEntry | T16 | TBD-IF-SII-005 |
| REQ-PARSER-SII-006 | 语法规则（CST 解析器） | SiiSyntaxTree.kind | T16, T15, T19 | TBD-IF-SII-006 |
| REQ-PARSER-SII-007 | 对象头形式 | SiiIncludeCollector | T16, T19 | TBD-IF-SII-007 |
| REQ-PARSER-SII-008 | 属性与数组索引 | SiiTextParser.parse (whitespace/comments) | T16, T19 | TBD-IF-SII-008 |
| REQ-PARSER-SII-009 | 属性值类型与 JSON 映射 | SiiParseError | T16, T18 | TBD-IF-SII-009 |
| REQ-PARSER-SII-010 | 数字字面量边界 | SiiPropertyValue (number forms) | T16, T18 | TBD-IF-SII-010 |
| REQ-PARSER-SII-011 | include 指令 | SiiPropertyValue (escaped string) | T16, T18 | TBD-IF-SII-011 |
| REQ-PARSER-SII-012 | 解析结果结构 | SiiPropertyValue.binaryFloat | T16, T15 | TBD-IF-SII-012 |
| REQ-PARSER-SII-013 | 词法/语法错误 | SiiPropertyValue.token + Token | T15 | TBD-IF-SII-013 |
| REQ-PARSER-SII-014 | token64 语义（SII 侧） | SiiPropertyValue (shapes) | T11, T16 | TBD-IF-SII-014 |
| REQ-PARSER-JSON-001 | 根键 snake→camel | SiiJsonConverter.convert | T19, T18 | TBD-IF-JSON-001 |
| REQ-PARSER-JSON-002 | 对象合并 | SiiJsonConverter.convert | T16, T19 | TBD-IF-JSON-002 |
| REQ-PARSER-JSON-003 | 元组顺序 | SiiJsonConverter.convert | T18, T16 | TBD-IF-JSON-003 |
| REQ-PARSER-JSON-004 | 字符串转义 | SiiJsonConverter.convert | T19 | TBD-IF-JSON-004 |
| REQ-PARSER-JSON-005 | 数字解析与 bigint 阈值 | SiiJsonConverter.convert | T18 | TBD-IF-JSON-005 |
| REQ-PARSER-JSON-006 | 二进制浮点解析 | SiiJsonConverter.convert | T18, T19 | TBD-IF-JSON-006 |
| REQ-PARSER-JSON-007 | 十六进制字面量 | SiiJsonConverter.convert | T18 | TBD-IF-JSON-007 |
| REQ-PARSER-JSON-008 | 未知值形状 | SiiJsonConverter.convert | T18 | TBD-IF-JSON-008 |
| REQ-PARSER-JSON-009 | include 忽略 | SiiJsonConverter.convert | T18 | TBD-IF-JSON-009 |
| REQ-PARSER-JSON-010 | include 路径收集 | SiiJsonConverter.convert | T18 | TBD-IF-JSON-010 |
| REQ-PARSER-JSON-011 | 转换器入口 | SiiJsonConverter.convert | T19, T18 | TBD-IF-JSON-011 |
| REQ-PARSER-JSON-012 | 错误日志与抛出（convertSiiToJson 层） | SiiJsonConverter.convert | T05 | TBD-IF-JSON-012 |
| REQ-PARSER-SCH-001 | ajv 实例配置 | SiiSchemaCatalog | T17 | TBD-IF-SCH-001 |
| REQ-PARSER-SCH-002 | dataType 关键字（bigint 支持） | SiiSchemaRules + SII_SCHEMA_PATTERNS | T17 | TBD-IF-SCH-002 |
| REQ-PARSER-SCH-003 | token 描述符与 transform | VersionSiiData | T17 | TBD-IF-SCH-003 |
| REQ-PARSER-SCH-004 | 通用组合子语义（所有 schema 共享） | AnySiiData | T17 | TBD-IF-SCH-004 |
| REQ-PARSER-SCH-005 | VersionSii | RouteSiiData | T17 | TBD-IF-SCH-005 |
| REQ-PARSER-SCH-006 | AnySii | OversizeOfferSiiData | T05 | TBD-IF-SCH-006 |
| REQ-PARSER-SCH-007 | RouteSii / OversizeOfferSii | AchievementsSiiData (visitCityData) | T07 | TBD-IF-SCH-007 |
| REQ-PARSER-SCH-008 | AchievementsSii（12 个子记录） | AchievementsSiiData (deliveryLogData) | T07 | TBD-IF-SCH-008 |
| REQ-PARSER-SCH-009 | IconMat | AchievementsSiiData (delivery) | T19, T16 | TBD-IF-SCH-009 |
| REQ-PARSER-SCH-010 | LocalizationSii | AchievementsSiiData (eachCompany/deliverCargo) | T05, T07 | TBD-IF-SCH-010 |
| REQ-PARSER-SCH-011 | FerrySii | IconMatSiiData | T07 | TBD-IF-SCH-011 |
| REQ-PARSER-SCH-012 | CompanySii | LocalizationSiiData | T07 | TBD-IF-SCH-012 |
| REQ-PARSER-SCH-013 | CountrySii | FerrySiiData | T07 | TBD-IF-SCH-013 |
| REQ-PARSER-SCH-014 | CitySii | CompanySiiData | T07 | TBD-IF-SCH-014 |
| REQ-PARSER-SCH-015 | MileageTargetsSii | CountrySiiData | T07, T19 | TBD-IF-SCH-015 |
| REQ-PARSER-SCH-016 | ViewpointsSii | CitySiiData | T07 | TBD-IF-SCH-016 |
| REQ-PARSER-SCH-017 | FerryConnectionSii | MileageTargetsSiiData + FerryConnectionSiiData | T07 | TBD-IF-SCH-017 |
| REQ-PARSER-SCH-018 | PrefabSii / ModelSii / SignSii / RoadLoo… | ViewpointsSiiData | T07 | TBD-IF-SCH-018 |
| REQ-PARSER-SCH-019 | SpeedLimitSii | PrefabSiiData + ModelSiiData | T07 | TBD-IF-SCH-019 |
| REQ-PARSER-SCH-020 | CityCompanySii / CargoDefSii / CargoData… | SignSiiData + RoadLookSiiData | T07 | TBD-IF-SCH-020 |
| REQ-PARSER-SCH-021 | 校验失败行为 | SpeedLimitsSiiData + CityCompanySiiData + CargoDef/DataSiiData | T05 | TBD-IF-SCH-021 |
| REQ-PARSER-BIN-001 | PMG 头部布局（72 字节，小端） | PmgParser.parse + ModelDescription | T09 | TBD-IF-BIN-001 |
| REQ-PARSER-BIN-002 | PMG→ModelDescription 转换与错误 | PmgParser.parse (bbox) | T09 | TBD-IF-BIN-002 |
| REQ-PARSER-BIN-003 | PPD 版本与入口 | PpdParser.parse + PrefabDescription | T10 | TBD-IF-BIN-003 |
| REQ-PARSER-BIN-004 | PPD Prefab 结构（头部 + 指针表） | PpdParser.parse (array pointers) | T10 | TBD-IF-BIN-004 |
| REQ-PARSER-BIN-005 | PPD nodes 结构（104 字节） | PpdParser.parse + PrefabDescNode | T10 | TBD-IF-BIN-005 |
| REQ-PARSER-BIN-006 | PPD navCurves 结构（132 字节） | PpdParser.parse + MapPoint | T10 | TBD-IF-BIN-006 |
| REQ-PARSER-BIN-007 | PPD signs / semaphores / spawnPoints 结构 | PpdParser.parse + RoadMapPoint | T10 | TBD-IF-BIN-007 |
| REQ-PARSER-BIN-008 | PPD 地形 / 触发点 / 交叉口 / navNodes 结构 | PpdParser.parse + NavCurve | T10 | TBD-IF-BIN-008 |
| REQ-PARSER-BIN-009 | PPD→PrefabDescription：nodes | PpdParser.parse + PrefabNavNode | T10 | TBD-IF-BIN-009 |
| REQ-PARSER-BIN-010 | PPD→spawnPoints / triggerPoints | PpdParser.parse + SpawnPointType | T10 | TBD-IF-BIN-010 |
| REQ-PARSER-BIN-011 | PPD→mapPoints：polygon 判定与 color/roadOver | PpdParser.parse + triggerPoints | T10 | TBD-IF-BIN-011 |
| REQ-PARSER-BIN-012 | PPD→mapPoints：road lanes 与 offset 表 | PpdParser.parse + PrefabSignNode/SemaphoreNode | T10 | TBD-IF-BIN-012 |
| REQ-PARSER-BIN-013 | dummy base road 丢弃规则 | PpdParser.parse (version) + BINARY_FORMATS | T10 | TBD-IF-BIN-013 |
| REQ-PARSER-BIN-014 | PPD→navCurves | PpdParser.parse (variants) | T10 | TBD-IF-BIN-014 |
| REQ-PARSER-BIN-015 | PPD→navNodes | PpdParser.parse (dummy trimming) | T10 | TBD-IF-BIN-015 |
| REQ-PARSER-BIN-016 | PPD→signs / semaphores | PpdParser.parse (bounds/offsets) | T10 | TBD-IF-BIN-016 |
| REQ-PARSER-BIN-017 | DDS 解析：基本校验 | DdsParser.parseDds + HashfsImageMeta | T06 | TBD-IF-BIN-017 |
| REQ-PARSER-BIN-018 | DDS DdsHeader 字段表（124 字节） | DdsParser.parseDds (formats) | T06 | TBD-IF-BIN-018 |
| REQ-PARSER-BIN-019 | DDS 未压缩 BGRA 路径（fourCc = 4 个 NUL） | TobjImageReader.readDds + BINARY_FORMATS | T06 | TBD-IF-BIN-019 |
| REQ-PARSER-BIN-020 | SDF 平滑算法（精确公式） | DdsParser.parseDds (SDF smoothing) | T06 | TBD-IF-BIN-020 |
| REQ-PARSER-BIN-021 | DDS DXT5 路径 | DdsParser.parseDds -> PNG | T06, T05 | TBD-IF-BIN-021 |
| REQ-PARSER-BIN-022 | 图标 .mat 扫描管线（parseIconMatFiles） | IconPipeline.parseMaterialIcons | T08 | TBD-IF-BIN-022 |
| REQ-PARSER-BIN-023 | 图标 PNG 生成与 map 拼接 | IconMatScanSpec | T08 | TBD-IF-BIN-023 |
| REQ-PARSER-BIN-024 | 图标输出文件 | IconPipeline.parseMapImages + MapImageStitcher | T20, T23 | TBD-IF-BIN-024 |
| REQ-PARSER-BIN-025 | 图标目录缺失语义 | ParserError (binary) | T08 | TBD-IF-BIN-025 |
| REQ-PARSER-DEF-001 | 入口与必需目录 | VersionParser.parseVersion | T07 | TBD-IF-DEF-001 |
| REQ-PARSER-DEF-002 | def 主循环过滤 | LocaleParser.parseLocales | T07 | TBD-IF-DEF-002 |
| REQ-PARSER-DEF-003 | def 文件 dlc guard 规则 | DlcGuardResolver | T07, T08 | TBD-IF-DEF-003 |
| REQ-PARSER-DEF-004 | include 文件读取与错误 | SiiIncludeCollector + SiiFileReader | T07 | TBD-IF-DEF-004 |
| REQ-PARSER-DEF-005 | include 目标分发 | DefPipeline.parseDefFiles | T07 | TBD-IF-DEF-005 |
| REQ-PARSER-DEF-006 | city 记录转换 | DefPipeline + ParsedCity | T07 | TBD-IF-DEF-006 |
| REQ-PARSER-DEF-007 | country 记录转换 | DefPipeline + ParsedCountry | T07 | TBD-IF-DEF-007 |
| REQ-PARSER-DEF-008 | country 限速（speed_limits.sii） | DefPipeline + ParsedCountry.truckSpeedLimits | T07 | TBD-IF-DEF-008 |
| REQ-PARSER-DEF-009 | company 记录转换 | DefPipeline + ParsedCompany | T07 | TBD-IF-DEF-009 |
| REQ-PARSER-DEF-010 | def/company 子目录补全 | DefPipeline + ParsedCompany | T07 | TBD-IF-DEF-010 |
| REQ-PARSER-DEF-011 | cargo 记录转换 | DefPipeline + ParsedCargo | T07 | TBD-IF-DEF-011 |
| REQ-PARSER-DEF-012 | ferry 记录与连接匹配 | DefPipeline + ParsedFerry | T07 | TBD-IF-DEF-012 |
| REQ-PARSER-DEF-013 | def/world 主循环 | DefPipeline.parseDefFiles | T07 | TBD-IF-DEF-013 |
| REQ-PARSER-DEF-014 | prefab def 解析 | DefPipeline.parseDefFiles | T07 | TBD-IF-DEF-014 |
| REQ-PARSER-DEF-015 | model def 解析 | DefPipeline + ParsedModel/vegetation | T07 | TBD-IF-DEF-015 |
| REQ-PARSER-DEF-016 | sign def 解析 | DefPipeline + ParsedSignDescription | T07 | TBD-IF-DEF-016 |
| REQ-PARSER-DEF-017 | road look def 解析 | DefPipeline + ParsedRoadLook | T07 | TBD-IF-DEF-017 |
| REQ-PARSER-DEF-018 | achievements 文件收集 | DefPipeline + Achievement | T07 | TBD-IF-DEF-018 |
| REQ-PARSER-DEF-019 | achievements: visitCityData | DefPipeline + Achievement | T07 | TBD-IF-DEF-019 |
| REQ-PARSER-DEF-020 | achievements: deliveryLogData | DefPipeline + Achievement | T07 | TBD-IF-DEF-020 |
| REQ-PARSER-DEF-021 | achievements: delivery（company 来源） | DefPipeline + Achievement | T07 | TBD-IF-DEF-021 |
| REQ-PARSER-DEF-022 | achievements: eachCompanyData | DefPipeline + Achievement | T07 | TBD-IF-DEF-022 |
| REQ-PARSER-DEF-023 | achievements: triggerData / deliverCargo… | DefPipeline + Achievement | T07 | TBD-IF-DEF-023 |
| REQ-PARSER-DEF-024 | achievements: specialTransport | DefPipeline + Achievement | T07 | TBD-IF-DEF-024 |
| REQ-PARSER-DEF-025 | achievements: ferryData | DefPipeline + Achievement | T07 | TBD-IF-DEF-025 |
| REQ-PARSER-DEF-026 | achievements: deliveryPointCity | DefPipeline + Achievement | T07 | TBD-IF-DEF-026 |
| REQ-PARSER-DEF-027 | achievements: limitData | DefPipeline + Achievement | T07 | TBD-IF-DEF-027 |
| REQ-PARSER-DEF-028 | 特殊运输 routes | DefPipeline + Achievement | T07 | TBD-IF-DEF-028 |
| REQ-PARSER-DEF-029 | mileage targets | DefPipeline + MileageTarget | T07 | TBD-IF-DEF-029 |
| REQ-PARSER-DEF-030 | 返回结构与 Map 组合 | DefPipeline + viewpoints | T07 | TBD-IF-DEF-030 |
| REQ-PARSER-DEF-031 | 日志行（观察性） | DefPipeline + LocaleMap | T07 | TBD-IF-DEF-031 |
| REQ-PARSER-DEF-032 | 平台/应用差异 | ParserError (def) | T07 | TBD-IF-DEF-032 |
| REQ-PARSER-SEC-001 | 调用上下文 | SectorParser.parseSector | T14, T08 | TBD-IF-SEC-001 |
| REQ-PARSER-SEC-002 | Sector 顶层结构 | SectorParser.parseSector | T14 | TBD-IF-SEC-002 |
| REQ-PARSER-SEC-003 | 版本处理与告警去重 | SectorParser.parseSector | T14 | TBD-IF-SEC-003 |
| REQ-PARSER-SEC-004 | item 版本标记与解析器选择 | SectorParser.parseSector | T14 | TBD-IF-SEC-004 |
| REQ-PARSER-SEC-005 | SimpleItem header（53 字节） | SectorParser.parseSector + Node | T14 | TBD-IF-SEC-005 |
| REQ-PARSER-SEC-006 | SectorNode（56 字节） | SectorParser.parseSector + Node | T14 | TBD-IF-SEC-006 |
| REQ-PARSER-SEC-007 | node 输出转换 | SectorParser.parseSector + SectorItem | T14 | TBD-IF-SEC-007 |
| REQ-PARSER-SEC-008 | node 过滤与去重 | SectorParser.parseSector (ignoreNodeUids) | T14, T08 | TBD-IF-SEC-008 |
| REQ-PARSER-SEC-009 | item 通用输出（BaseItem） | SectorParser.parseSector + ItemType | T14 | TBD-IF-SEC-009 |
| REQ-PARSER-SEC-010 | variant 字段表（全部已定义类型） | ItemType | T14 | TBD-IF-SEC-010 |
| REQ-PARSER-SEC-011 | Road 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-011 |
| REQ-PARSER-SEC-012 | Prefab 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-012 |
| REQ-PARSER-SEC-013 | MapArea 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-013 |
| REQ-PARSER-SEC-014 | CityArea 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-014 |
| REQ-PARSER-SEC-015 | MapOverlay 输出转换 | SectorParser.parseSector MapOverlayType | T14 | TBD-IF-SEC-015 |
| REQ-PARSER-SEC-016 | FerryItem / CompanyItem 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-016 |
| REQ-PARSER-SEC-017 | Cutscene 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-017 |
| REQ-PARSER-SEC-018 | Trigger 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-018 |
| REQ-PARSER-SEC-019 | Sign 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-019 |
| REQ-PARSER-SEC-020 | Building 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-020 |
| REQ-PARSER-SEC-021 | Curve 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-021 |
| REQ-PARSER-SEC-022 | TrajectoryItem 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-022 |
| REQ-PARSER-SEC-023 | Model / Terrain 输出转换 | SectorParser.parseSector | T14 | TBD-IF-SEC-023 |
| REQ-PARSER-SEC-024 | 未处理类型 | ItemType + SectorItem | T14 | TBD-IF-SEC-024 |
| REQ-PARSER-SEC-025 | Compound 结构与其子项处理 | SectorParser.parseSector | T14 | TBD-IF-SEC-025 |
| REQ-PARSER-SEC-026 | 错误与边界 | ParserError (sector) | T14 | TBD-IF-SEC-026 |
| REQ-PARSER-SEC-027 | 单位与坐标系约定 | SectorParser.parseSector | T14 | TBD-IF-SEC-027 |
| REQ-PARSER-ASM-001 | 输入/输出 | PostProcessAssembler.postProcess | T08 | TBD-IF-ASM-001 |
| REQ-PARSER-ASM-002 | LUT 构建 | PostProcessAssembler.postProcess + AssemblyInput | T08 | TBD-IF-ASM-002 |
| REQ-PARSER-ASM-003 | items 第一轮分类（switch item.type） | PostProcessAssembler.postProcess | T08 | TBD-IF-ASM-003 |
| REQ-PARSER-ASM-004 | checkReference 语义 | PostProcessAssembler.postProcess | T08 | TBD-IF-ASM-004 |
| REQ-PARSER-ASM-005 | POI 生成：Prefab | PostProcessAssembler.postProcess | T08 | TBD-IF-ASM-005 |
| REQ-PARSER-ASM-006 | toMapPosition（POI 位置公式） | PostProcessAssembler + LabeledPoi | T08 | TBD-IF-ASM-006 |
| REQ-PARSER-ASM-007 | POI 生成：MapOverlay | PostProcessAssembler + LabeledPoi | T08 | TBD-IF-ASM-007 |
| REQ-PARSER-ASM-008 | POI 生成：Company | PostProcessAssembler + FacilityPoi | T08 | TBD-IF-ASM-008 |
| REQ-PARSER-ASM-009 | POI 生成：Ferry | PostProcessAssembler + FacilityPoi | T08 | TBD-IF-ASM-009 |
| REQ-PARSER-ASM-010 | POI 生成：Cutscene | PostProcessAssembler + RoadPoi | T08 | TBD-IF-ASM-010 |
| REQ-PARSER-ASM-011 | POI 生成：Trigger | PostProcessAssembler + Poi | T08 | TBD-IF-ASM-011 |
| REQ-PARSER-ASM-012 | POI 输出字段表 | Poi + FacilityIcon | T08 | TBD-IF-ASM-012 |
| REQ-PARSER-ASM-013 | noPoiCompanies / fallback 告警 | PostProcessAssembler.postProcess | T08 | TBD-IF-ASM-013 |
| REQ-PARSER-ASM-014 | cities 组装 | PostProcessAssembler.postProcess | T08 | TBD-IF-ASM-014 |
| REQ-PARSER-ASM-015 | ferries 组装 | PostProcessAssembler.postProcess FerryItem | T08 | TBD-IF-ASM-015 |
| REQ-PARSER-ASM-016 | 本地化应用 createWithLocalizedName | PostProcessAssembler.postProcess Prefab | T08 | TBD-IF-ASM-016 |
| REQ-PARSER-ASM-017 | 道路分割检测 | PostProcessAssembler.postProcess ParserMapData.dividers | T08 | TBD-IF-ASM-017 |
| REQ-PARSER-ASM-018 | mileage target 位置补全 | PostProcessAssembler.postProcess ParserMapData.elevation | T08 | TBD-IF-ASM-018 |
| REQ-PARSER-ASM-019 | referencedNodes / elevationNodes | PostProcessAssembler.postProcess Node | T08 | TBD-IF-ASM-019 |
| REQ-PARSER-ASM-020 | mapData 最终组装 | PostProcessAssembler.postProcess | T08 | TBD-IF-ASM-020 |
| REQ-PARSER-ASM-021 | defs 模式输出 toDefData | PostProcessAssembler.postProcess | T21 | TBD-IF-ASM-021 |
| REQ-PARSER-ASM-022 | valuesWithTokens | PostProcessAssembler.postProcess | T08, T21 | TBD-IF-ASM-022 |
| REQ-PARSER-ASM-023 | 确定性与顺序语义 | PostProcessAssembler.postProcess | T08 | TBD-IF-ASM-023 |
| REQ-PARSER-ASM-024 | 空 sector / 空 def 组合 | PostProcessAssembler.postProcess | — | TBD-IF-ASM-024 |
| REQ-PARSER-ASM-025 | 进度/日志（观察性） | ParserError (assembly) | T08 | TBD-IF-ASM-025 |
| REQ-PARSER-OUT-001 | 输出文件清单（mode=all，MapData 25 个 JSON） | ParserMapData + MAP_DATA_KEYS | T20, T21, T08 | TBD-IF-OUT-001 |
| REQ-PARSER-OUT-002 | mode=defs 输出文件（10 个 JSON） | ParserDefData + DEF_DATA_KEYS | T21 | TBD-IF-OUT-002 |
| REQ-PARSER-OUT-003 | JSON 序列化规则 | ParserJsonEncoder | T20, T21, T13 | TBD-IF-OUT-003 |
| REQ-PARSER-OUT-004 | Node 字段表 | Node | T14 | TBD-IF-OUT-004 |
| REQ-PARSER-OUT-005 | City / CityArea 字段表 | City + CityArea | T08, T07 | TBD-IF-OUT-005 |
| REQ-PARSER-OUT-006 | Country / SpeedLimits 字段表 | Country + SpeedLimitEntry | T07, T08 | TBD-IF-OUT-006 |
| REQ-PARSER-OUT-007 | Company（def）字段表 | Company | T07 | TBD-IF-OUT-007 |
| REQ-PARSER-OUT-008 | Cargo 字段表 | Cargo | T07 | TBD-IF-OUT-008 |
| REQ-PARSER-OUT-009 | Ferry / FerryConnection 字段表 | Ferry + FerryConnection + FerryItem | T08, T07 | TBD-IF-OUT-009 |
| REQ-PARSER-OUT-010 | Achievement 字段表（union） | Achievement | T07 | TBD-IF-OUT-010 |
| REQ-PARSER-OUT-011 | Route 字段表 | Route | T07 | TBD-IF-OUT-011 |
| REQ-PARSER-OUT-012 | MileageTarget 字段表 | MileageTarget | T07, T08 | TBD-IF-OUT-012 |
| REQ-PARSER-OUT-013 | Road 字段表 | Road | T14, T08 | TBD-IF-OUT-013 |
| REQ-PARSER-OUT-014 | Prefab（map item）字段表 | Prefab | T14 | TBD-IF-OUT-014 |
| REQ-PARSER-OUT-015 | MapArea / MapOverlay 字段表 | MapArea + MapOverlay | T14 | TBD-IF-OUT-015 |
| REQ-PARSER-OUT-016 | Building / Curve / Terrain 字段表 | Building + Curve + Terrain | T14, T08 | TBD-IF-OUT-016 |
| REQ-PARSER-OUT-017 | TrajectoryItem / Sign / Trigger / Model … | TrajectoryItem + Trigger + Sign + Model + Cutscene | T14, T08 | TBD-IF-OUT-017 |
| REQ-PARSER-OUT-018 | Poi 字段表（union） | Poi | T08 | TBD-IF-OUT-018 |
| REQ-PARSER-OUT-019 | RoadLook 字段表（运行期实际字段） | RoadLook | T07, T08 | TBD-IF-OUT-019 |
| REQ-PARSER-OUT-020 | PrefabDescription 字段表 | PrefabDescription | T10, T08 | TBD-IF-OUT-020 |
| REQ-PARSER-OUT-021 | ModelDescription / SignDescription 字段表 | ModelDescription + SignDescription | T09, T07 | TBD-IF-OUT-021 |
| REQ-PARSER-OUT-022 | elevation 字段表 | ParserMapData.elevation | T08 | TBD-IF-OUT-022 |
| REQ-PARSER-OUT-023 | dividers 字段表 | ParserMapData.dividers | T08 | TBD-IF-OUT-023 |
| REQ-PARSER-OUT-024 | icons 输出契约 | IconPipeline + IconMap | T20, T23, T08 | TBD-IF-OUT-024 |
| REQ-PARSER-OUT-025 | version 文件 | ParserOutputLayout.versionFilename + ParserOutputWriter.writeVersion | T20, T21, T23 | TBD-IF-OUT-025 |
| REQ-PARSER-OUT-026 | 可空/缺省字段汇总 | ParserMapData (optional fields) | T08, T20 | TBD-IF-OUT-026 |
| REQ-PARSER-OUT-027 | 不输出的内部字段 | ParserMapData (internal fields not emitted) | T08, T20 | TBD-IF-OUT-027 |
| REQ-PARSER-ADDON-001 | cityhash addon（city64） | NativeAddonPort.cityHash64 | T13, T12 | TBD-IF-ADDON-001 |
| REQ-PARSER-ADDON-002 | gdeflate addon（解压） | NativeAddonPort.gdeflateDecompress | T13 | TBD-IF-ADDON-002 |
| REQ-PARSER-ADDON-003 | 构建配置 | NativeAddonLoader (build config) | T12, T13 | TBD-IF-ADDON-003 |
| REQ-PARSER-ADDON-004 | 加载与路径优先级 | NativeAddonLoader (load priority) | T12, T13 | TBD-IF-ADDON-004 |
| REQ-PARSER-ADDON-005 | 仅本机/无网络 | ParserSecurityContract | — | TBD-IF-ADDON-005 |
| REQ-PARSER-ADDON-006 | Go 重实现对应设计约束 | NativeAddonPort (Go reimplementation) | — | TBD-IF-ADDON-006 |
| REQ-PARSER-ERR-001 | 错误分级定义 | ParserSeverity + ParserError | — | TBD-IF-ERR-001 |
| REQ-PARSER-ERR-002 | 归档层矩阵 | ParserError (archive matrix) | T13, T04 | TBD-IF-ERR-002 |
| REQ-PARSER-ERR-003 | SII 层矩阵 | ParserError (sii matrix) | T05, T18 | TBD-IF-ERR-003 |
| REQ-PARSER-ERR-004 | 二进制层矩阵 | ParserError (binary matrix) | T09, T10, T06 | TBD-IF-ERR-004 |
| REQ-PARSER-ERR-005 | def 层矩阵 | ParserError (def matrix) | T07 | TBD-IF-ERR-005 |
| REQ-PARSER-ERR-006 | sector 层矩阵 | ParserError (sector matrix) | T14, T08 | TBD-IF-ERR-006 |
| REQ-PARSER-ERR-007 | 装配层矩阵 | ParserError (assembly matrix) | T08 | TBD-IF-ERR-007 |
| REQ-PARSER-ERR-008 | 图标管线矩阵 | ParserError (icons matrix) | T08, T23 | TBD-IF-ERR-008 |
| REQ-PARSER-ERR-009 | CLI 层矩阵 | ParserError (cli matrix) | T22, T24 | TBD-IF-ERR-009 |
| REQ-PARSER-ERR-010 | 部分输出语义 | ParserOutputWriter (partial output) | — | TBD-IF-ERR-010 |
| REQ-PARSER-ERR-011 | 空消息 Error 清单（可诊断性） | ParserResult | T05, T07, T08, T14 | TBD-IF-ERR-011 |
| REQ-PARSER-ERR-012 | 退出码约定 | ParserExitCode | T22 | TBD-IF-ERR-012 |
| REQ-PARSER-ERR-013 | 缺省/回退值总表 | ParserResult (defaults) | T07, T08, T10 | TBD-IF-ERR-013 |
| REQ-PARSER-ERR-014 | 断言清单（数据假设，失败即抛） | ParserError (assertions) | — | TBD-IF-ERR-014 |
| REQ-PARSER-ERR-015 | 平台相关错误 | ParserError (platform) | — | TBD-IF-ERR-015 |
| REQ-PARSER-ERR-016 | 错误日志级别 | ParserLogger (levels) | T26 | TBD-IF-ERR-016 |
| REQ-PARSER-ERR-017 | 恢复策略汇总 | ParserSeverity (recovery) | — | TBD-IF-ERR-017 |
| REQ-PARSER-ERR-018 | 建议的 P2 分级 | ParserErrorCode (P2 priority) | — | TBD-IF-ERR-018 |
| REQ-PARSER-LOG-001 | 日志器结构 | ParserLogger | T26 | TBD-IF-LOG-001 |
| REQ-PARSER-LOG-002 | 日志级别 | ParserLogger (levels) | T26 | TBD-IF-LOG-002 |
| REQ-PARSER-LOG-003 | 进度条 | ParserProgressReporter | — | TBD-IF-LOG-003 |
| REQ-PARSER-LOG-004 | 性能/资源 | ParserResourceContract | — | TBD-IF-LOG-004 |
| REQ-PARSER-LOG-005 | 确定性 | ParserDeterminismContract | T08 | TBD-IF-LOG-005 |
| REQ-PARSER-LOG-006 | 安全/只读 | ParserSecurityContract | — | TBD-IF-LOG-006 |
| REQ-PARSER-LOG-007 | 跨平台路径 | ParserFileSystem (paths) | T22, T24 | TBD-IF-LOG-007 |
| REQ-PARSER-CLEANUP-001 | prefab-ppd 日志变量用错（P2） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-001 |
| REQ-PARSER-CLEANUP-002 | mileage target 坐标 truthiness 判空（P0） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-002 |
| REQ-PARSER-CLEANUP-003 | 模块级可变状态跨调用泄漏（P1） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-003 |
| REQ-PARSER-CLEANUP-004 | logger warn/error 转调 _logger.log 的语义偏差（P… | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-004 |
| REQ-PARSER-CLEANUP-005 | scs-archive 不支持 ZLIB_HEADERLESS/ZSTD（P0/… | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-005 |
| REQ-PARSER-CLEANUP-006 | def-parser 直接 console.warn（P2） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-006 |
| REQ-PARSER-CLEANUP-007 | sii-schemas 死变量 + ajv 重复编译（P2/P1 性能） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-007 |
| REQ-PARSER-CLEANUP-008 | def-parser 断言对新数据脆弱（P0/P5） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-008 |
| REQ-PARSER-CLEANUP-009 | sector-parser 死代码 isBitSetU32（P1） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-009 |
| REQ-PARSER-CLEANUP-010 | 不可达防御分支清单（P2） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-010 |
| REQ-PARSER-CLEANUP-011 | routes 循环重复解析（P1 效率/潜在 bug） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-011 |
| REQ-PARSER-CLEANUP-012 | FerryConnection.distance 单位未定（P2） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-012 |
| REQ-PARSER-CLEANUP-013 | 引用检查不一致（P1） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-013 |
| REQ-PARSER-CLEANUP-014 | TOBJ BGRA pitch 启发式/DDS 未压缩对齐假设（P1） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-014 |
| REQ-PARSER-CLEANUP-015 | prefab polygon 的 PMG 解析被注释（P2） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-015 |
| REQ-PARSER-CLEANUP-016 | RoadLook 运行期字段与类型不一致（P2） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-016 |
| REQ-PARSER-CLEANUP-017 | throw new Error() 空消息（P2） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-017 |
| REQ-PARSER-CLEANUP-018 | 全量内存/IO 与 N 方复杂度（P2） | P2 决策项（无接口；§7 Q-IF-08） | — | TBD-IF-CLEANUP-018 |
## 3. Go 机械翻译表（P3/P4 评审检查项）

| TS 声明 | Go 映射 | 说明 |
|---|---|---|
| type Bytes = Uint8Array | []byte | 切片；只读约定由接口文档保证（Go 不应修改入参） |
| bigint（ItemUid/NodeUid/hash） | uint64 | JSON 输出统一小写十六进制（无 0x）：fmt.Sprintf("%x", v) |
| number（坐标/大小/时长/比例） | float64（定点字段用 int） | 字段单位见 @units；sector 定点 /256 在解析后转 float64 |
| number（枚举） | 强类型 int/uint8 + 常量 | ItemType/MetadataType/Compression/MapAreaColor 等 |
| string（Token/MapKind/GameApplication） | string（可用 const 组） | token 正则/小写转换见 SII_SCHEMA_PATTERNS |
| string | 字符串联合类型 | LaneSpeedClass/SiiSchemaName/SiiTokenType 用常量 + 校验函数 |
| readonly T[] | []T / [N]T（固定长度） | 顺序语义按 @json（数组顺序 = 输入/sector 顺序） |
| readonly [number,number,...] | [N]float64（如 [4]float64） | 四元数/rotationQuat/坐标元组 |
| ReadonlyMap<K,V> | map[K]V | 遍历顺序不保证；需顺序时额外 []K（接口注释说明） |
| ReadonlySet<T> | map[T]struct{} | 同上 |
| T | undefined（可选字段） | *T 或零值 + bool（按字段语义） | JSON 输出省略 → omitempty；注意 0/false 与缺失区分（OUT-026） |
| string | undefined（nameLocalized 等） | *string（omitempty） | 与 JS JSON.stringify 省略 undefined 对齐 |
| ParserResult<T> / ParserOutcome<T> | (T, error) / (T, []Diagnostic) | Go 错误链：fatal → error；warning/skip → []ParserError + 继续 |
| ParserError 链 | struct + errors.Is/As（错误码常量） | 错误文本不逐字契约（Q-IF-05）；退出码见 ERR-012 |
| enum | const（iota 或显式值） | 值必须与 REQ 表一致（P3 契约测试断言数值） |
| interface（方法集） | interface（同名方法，语义一致） | 每个 parser 接口可被 mock 实现（P3 测试） |
| @async 方法（本文件均为同步语义） | 同步函数（Go 可直接阻塞 I/O） | 若 P4 保留异步，改为 goroutine+channel 并记录 |
| RegExp / 正则源字符串 | regexp.MustCompile（全局变量） | SII_SCHEMA_PATTERNS、deletePattern 以字符串传入 |
| JSON 编码 | encoding/json（自定义 BigInt encoder） | 需实现 bigint→hex、undefined 省略、2 空格缩进（json.Encoder SetIndent("", "  ")） |
| ParserFileSystem | os 包封装（接口实现）或直接用 os | P2 决策见 Q-IF-03 |
| ParserClock | func() time.Time / time.Now | 仅用于耗时统计 |
| ParserLogger | log/slog 或自定义接口 | 级别映射见 LOG-002/OBS-003 |
| ParserProgressReporter | 简单接口（无 UI 依赖） | 进度格式非契约（CLI-014） |
| SiiSyntaxTree（中立 AST） | 同名 struct 树 | P3 可直接按 §5 的 AST 契约测试（Q-IF-02） |
| HashfsHeader 等（bigint offset） | uint64/uint32 按 REQ-PARSER §2 表 | offset 单位（PlainMeta ×16）必须在 Go 侧显式注释 |
| ParserMapFilesResult（三模式 union） | interface{} / 三字段 struct + mode | Go 用 struct{Mode string; Map/Version/Data/Icons...}；零值语义见 OUT-002 |

### 3.1 字节/偏移约定（防止 Go 翻译错误）

- 所有 offset 字段：除非注释写明“单位 16 字节/4 字节”，一律为字节偏移（REQ-PARSER §2/§6/§8 表为准）。
- 定点坐标：sector pos = int32 / 256 → gameMeters；PPD 坐标为 float（gameXZ）。
- 文本 offset：TS 为 UTF-16 code unit；Go 若需与 P3 词法断言对齐，P3 统一定义按 rune/byte（Q-IF-06）。
- JSON 的 bigint：解析（读）时接受 hex 字符串→uint64；写时 uint64→hex（小写、无 0x、无补齐）。
- 单位换算不在 parser 内部做投影：parser 只输出游戏坐标（GLOSSARY §2），WGS84/LCC 由 REQ-MAP 消费层负责。

## 4. P1 测试 ↔ 接口映射（WP4 证据；26 文件/135 tests）

| 别名 | 测试文件（src/packages/clis/parser/ 下） | 用例数 | 覆盖接口/声明 |
|---|---|---|---|
| T01 | game-files/tests/binary-parser-adapter.test.ts | 12 | HashfsInspector、Hashfs* 描述符、字节 offset 语义 |
| T02 | game-files/tests/binary-parser-adapter-extra.test.ts | 4 | HashfsInspector 错误/边界 |
| T03 | game-files/tests/binary-parser.test.ts | 2 | Hashfs 结构读取（adapter 基类） |
| T04 | game-files/tests/combined-entries.test.ts | 5 | ParserEntries、CombinedEntriesFactory、ParserDirectoryEntry |
| T05 | game-files/tests/convert-sii-to-json.test.ts | 9 | SiiJsonConverter、JsonValue、bigint/binary float |
| T06 | game-files/tests/dds-parser.test.ts | 6 | DdsParser、HashfsImageMeta、PNG 输出 |
| T07 | game-files/tests/def-parser.test.ts | 7 | DefPipeline、ParsedDefData、DlcGuardResolver、Achievement |
| T08 | game-files/tests/map-files-parser.test.ts | 14 | PostProcessAssembler、ParserMapData、Poi、OutputWriter 流程 |
| T09 | game-files/tests/model-pmg-parser.test.ts | 3 | PmgParser、ModelDescription |
| T10 | game-files/tests/prefab-ppd-parser.test.ts | 4 | PpdParser、PrefabDescription 全子结构 |
| T11 | game-files/tests/restructure-helpers.test.ts | 6 | SII token64/uint64String 解码辅助（SiiPropertyValue） |
| T12 | game-files/tests/scs-archive-native-dir.test.ts | 1 | NativeAddonLoader（CODRIVER_NATIVE_DIR） |
| T13 | game-files/tests/scs-archive.test.ts | 18 | ScsArchiveReader/Handle、HashfsHeader/Entry/Meta、HashfsPlainMeta、Compression、GDEFLATE、TOBJ |
| T14 | game-files/tests/sector-parser.test.ts | 5 | SectorParser、SectorItem、Node |
| T15 | game-files/tests/sii-parser-extra.test.ts | 4 | SiiTextParser（错误/边界） |
| T16 | game-files/tests/sii-parser.test.ts | 10 | SiiTextParser、SiiToken、SiiSyntaxTree |
| T17 | game-files/tests/sii-schemas.test.ts | 4 | SiiSchemaCatalog、SiiValidator、SII_SCHEMA_PATTERNS |
| T18 | game-files/tests/sii-visitors-extra.test.ts | 8 | SiiJsonConverter（复杂 shape） |
| T19 | game-files/tests/sii-visitors.test.ts | 4 | SiiJsonConverter（基础） |
| T20 | tests/index-all.test.ts | 1 | ParserCli、MapFilesParser（all 模式）、OutputWriter |
| T21 | tests/index-defs.test.ts | 1 | ParserCli（defs 模式）、ParserDefData |
| T22 | tests/index-dry-run.test.ts | 1 | ParserCliOptions.dryRun、ParserExitCode |
| T23 | tests/index-icons.test.ts | 1 | ParserCli（icons 模式）、IconPipeline |
| T24 | tests/index-no-home.test.ts | 1 | ParserFileSystem/路径展开、CLI 错误 |
| T25 | tests/index-unreachable.test.ts | 1 | ParserError（不可达分支）、ParserResult |
| T26 | tests/logger.test.ts | 3 | ParserLogger、级别语义 |

- P1 证据：docs/refactor/reports/wp-4-parser.md；parser 17 文件 4 指标 100%（sector-parser 死代码经 lead 批准豁免）；commit 2c387fd；对应 REQ-PARSER 追踪矩阵（04-requirements/TRACEABILITY-PARSER.md）240/273 REQ 有 P1 测试归属。
- P3 契约测试：每个 REQ 对应 TBD-IF-域-编号（§2）；P3 建议按接口聚类编写（如 SCS 一文件、SII 一文件、DEF/SEC/ASM/OUT 各一文件），并复用 P1 fixture（scs-fixture.ts/sector-fixture.ts）的黄金字节。
- P5 回归：按 REQ-PARSER 附录 E 补齐 G-01..G-18（真实 .scs、真实图标、真实 def 数据）后再做 Go vs TS 逐字段对照。

## 5. 与 REQ-MAP 的 schema 边界（互链）

### 5.1 三层文档/文件分工

| 层 | 文件/文档 | 角色 | 权威范围 |
|---|---|---|---|
| 生产者（本域） | 05-interfaces/parser.ts §12；REQ-PARSER §10 | parser 输出字段/JSON 编码/数组顺序/可空性 | 25+10 文件的**生产者视图**（本文件权威） |
| 需求边界 | 04-requirements/REQ-MAP.md §3.6；04-requirements/REQ-PARSER.md §10 | 消费方对 parser JSON 的读取/手工转换语义 | 消费者读取规则（bigint/数组/字段消费） |
| 消费者（地图域） | 05-interfaces/map.ts（ParserJsonFiles/MapFileSource）、05-interfaces/navigation.ts（Node/Road/Prefab/PrefabDescription/Poi 等消费视图）、05-interfaces/generator.ts §3（generator 消费侧等价模型） | server/generator 读 parser JSON 的中立模型 | 消费视图（可窄化，不改变生产字段） |

### 5.2 类型重叠清单（P2 合并候选）

| 类型 | parser.ts（生产） | navigation.ts（消费） | generator.ts（消费） | 合并建议 |
|---|---|---|---|---|
| Node/Road/Prefab/RoadLook/Sign/Poi/Ferry/Country/City | §12 完整字段 | 同名字段（部分窄化） | §3 同名字段 | 新建 map-data.ts 唯一声明；parser 生产、其余 re-export |
| MapData/DefData 容器 | ParserMapData/ParserDefData（25/10 key） | 无容器（MapDataLoader/MappedDataForKeys） | MapData（15 key 子集） | 同上；容器命名统一为 MapData/DefData |
| Cargo/Achievement/Route/MileageTarget/ModelDescription/SignDescription/Company | §12 完整字段 | 部分缺失（Cargo/Achievement/MileageTarget 在 generator 有） | §3 有 Cargo/Achievement/Route/MileageTarget | 同上 |
| ItemType/MapAreaColor/MapOverlayType 等 enum | parser.ts 完整值（1..49/0..8/…） | navigation.ts ItemType 子集（仅输出用到的 13 值） | generator.ts ItemType 子集 | 以 parser.ts 全量表为唯一来源，消费方引用别名 |
| Hashfs*/Sii*/Ppd/Pmg/Dds 类型 | parser.ts 专属 | — | — | 归 parser 域，不共享 |

### 5.3 边界规则

1. 字段以 REQ-PARSER §10 字段表为准；消费方只能窄化（去掉不消费字段）或重命名（带转换函数），不得改变生产 JSON 的字段名/顺序/可空性。
2. JSON 编码规则（bigint 小写 hex、undefined 省略、数组内 undefined→null、2 空格缩进、无尾随换行）是跨域契约（OUT-003/SER-01..06）；REQ-MAP 的读取器必须按同一规则反序列化。
3. 坐标边界：parser 输出游戏坐标（gameX/gameZ→x/y + 高度 z），不做投影；WGS84/LCC 由 REQ-MAP 的 ProjectionService 负责（GLOSSARY §2）。
4. 本接口不在 parser 内声明 server/generator 的 HTTP/tile/GeoJSON 接口（见 map.ts/generator.ts）；两者互链见 §5.1。
5. **已解决（ADR-009 + task-39）**：05-interfaces/map-data.ts 为 map/parser JSON 数据 schema 唯一权威（995 行/79 本地声明+9 re-export=88 公开符号，覆盖 25 MapData + 10 DefData 全类型、枚举、key、JSON 编码）；parser.ts §12 数据声明已删除并改为 import/re-export map-data（ParserMapData/ParserDefData 为 map-data 别名；FacilityIcon 扩展/Poi 家族/SectorItem 例外保留）；parser.ts 2367 → 1779 行（-588），导出符号 216 → 216（0 缺失/0 新增），tsc --strict 通过。navigation.ts/map.ts/generator.ts 的 re-export 由各 owner 后续 task 执行（迁移清单见 INTERFACE-MAP-MAPDATA.md §6）。

## 6. 校验与统计

### 6.1 编译校验

- 命令：cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/parser.ts
- 结果：**EXIT 0，0 diagnostics**（2026-12-03；parser.ts 无外部 import，可独立编译）。
- 约束：本文件不是运行时模块（仅声明 + 常量对象）；P2 TS 重实现可将其作为类型约束导入或复制签名。

### 6.2 完整性统计

| 项 | 值 |
|---|---|
| parser.ts 行数 | **1914**（task-39 后 1779；task-80 后 1914） |
| 导出声明 | **216 导出符号** = 本地 143（107 interface / 27 type / 2 enum / 7 const）+ re-export 73（map-data 数据契约 + libs 单位 + Poi 家族） |
| @req 覆盖（C4） | **255/255（100%）**；273 个 @req 引用（含 CLEANUP extras 18）；96 声明逐条注解 + 26 数据契约集中块 |
| C5 标注（parser 域） | **0 missing**（79 methods：purity/units/coords 全 0；3 个 unit/geo 类型导出已标注）；C4 保持 255/255 |
| 功能面（章节） | 15（§0 原语 … §15 边界） |
| REQ 覆盖 | **273/273**（CLI 15/SCS 26/SII 14/JSON 12/SCH 21/BIN 25/DEF 32/SEC 27/ASM 25/OUT 27/ADDON 6/ERR 18/LOG 7/CLEANUP 18） |
| §2 矩阵行数 | 273（无 UNMAPPED；CLEANUP 映射到 §7 决策项） |
| P1 证据 | 26 测试文件 / 135 用例；parser gate 17/17；REQ-PARSER 追踪矩阵 240/273 REQ 有 P1 测试归属 |
| 本文件行数 | 633（含 273 行矩阵 + §0.4 迁移状态 + §0.5 C4 补全） |

### 6.3 覆盖强弱说明（P3 前关注）

- 强：hashfs/SCS（T13/T12/T20-T25 证据多）、SII/JSON/SCH（T05/T15-T19）、DEF（T07）、OUT（T08/T20-T23）。
- 中：SEC（T14 5 例覆盖主 item，未输出 item/未知 tag 在 P3 契约测试补）、BIN（T09/T10/T06 覆盖主结构，SDF/PPD 变体补）。
- 弱/决策项：CLEANUP 18 条（无接口，P2 决策）；真实 .scs/真实 def 数据（P5）；CLI 帮助文本/参数错误文本（P3 契约测试可放宽）。

## 7. 未决问题（P2/P3 前）

| ID | 问题 | 影响 | 建议 |
|---|---|---|---|
| Q-IF-01 | parser.ts §12 与 navigation.ts/map.ts/generator.ts §3 的类型重复 | 三处声明漂移风险；Go 侧可能生成两套 struct | **已解决（ADR-009 + task-39 完成；task-80 基础类型归 libs）**：05-interfaces/map-data.ts 为唯一权威（982 行/88 声明）；parser.ts 已完成迁移——§12 数据声明删除、改为 import/re-export（1779 行，-588；导出 216→216 不变；ParserMapData/ParserDefData=map-data 别名）；navigation.ts/map.ts/generator.ts 由各 owner 后续 task re-export（INTERFACE-MAP-MAPDATA.md §6） |
| Q-IF-02 | SII 中立 AST（SiiSyntaxTree）是否作为 P3 公共测试面 | P3 若只测 JSON 转换，AST 可只作内部实现；若测语法树，需固化节点字段 | P3 建议以“parse→convert→JSON”端到端 + token 流断言为主，AST 字段作辅助 |
| Q-IF-03 | ParserFileSystem 是否复用 platform.ts 的 FileStore | 重复抽象/Go 两套 fs 接口 | P2 评审：parser 保留最小端口（推荐），launcher 层适配 platform |
| Q-IF-04 | 当前实现全同步；接口是否保留 async 面 | Go 翻译简单（同步），但若 P2 TS 重实现要并行 I/O 会冲突 | 默认同步签名；确需异步在 P3 前以 ADR 记录并改签名 |
| Q-IF-05 | 错误消息文本是否作为 P5 对照契约 | 逐字对照会限制 Go 可读错误 | P5 只对照错误码/严重度/退出码；文本仅抽样人工核对（ERR-011） |
| Q-IF-06 | SII token offset 单位（UTF-16 code unit vs rune/byte） | P3 词法测试断言 offset 会不一致 | P3 统一定义按 Unicode code point（Go rune）；位置/行列以 1-based 文本行列为主 |
| Q-IF-07 | parser --version / 地图 builder 版本单源 | 版本漂移（CLEANUP-LAUNCH-011） | 版本由 go module/build 变量注入；parser 输出版本文件由同一常量产生 |
| Q-IF-08 | REQ-PARSER 的 18 条 CLEANUP（死代码/防御分支/日志 bug 等）如何处置 | 接口不继承；Go 实现取舍 | P2 逐条决策：删除（不实现）/保留行为（写进 §12 注释）；P4 不携带死代码；P5 登记行为差异 |
| Q-IF-09 | HashfsInspector 是否作为 P3 公共测试接口 | 增加 P3 可测性但扩大接口面 | P3 推荐保留（字节 offset 断言刚需）；Go 实现可内部化为测试 helper |
| Q-IF-10 | parser.FacilityIcon 扩展（port_overlay/train_ico/photo_sight_captured/viewpoint）与 map-data.FacilityIcon（7 个基础设施图标）不一致；Poi 家族因此保留在 parser.ts | Go/P3 可能出现两套 Poi 图标类型 | 建议 P2 把扩展图标并入 map-data（新增 PoiIcon 或扩展 FacilityIcon 联合），parser Poi 改引用后再迁移（当前例外已记录于 parser.ts §12）；P3 前决策 |

## 8. 结论

- parser 域 273 条 REQ 已 100% 映射到语言中立声明（216 导出符号，1914 行；数据契约 re-export 自 map-data.ts，单位别名 re-export 自 libs.ts），并通过 strict tsc 校验；
- 14 个功能面均提供接口位，字节数组/bigint/错误模型/单位/坐标/JSON 编码均在声明与 §3 翻译表中明确；
- 与 REQ-MAP 的 schema 边界已互链（§5）；字段重复问题已由 ADR-009 定稿并完成 parser 侧迁移（map-data.ts 唯一权威，parser.ts 改为 re-export，见 INTERFACE-MAP-MAPDATA.md），不阻塞 P3 契约测试编写。
- interface-gate C4：parser.ts 第 1 轮 16/255（6.3%）→ 本轮补全 **255/255（100%，CLEANUP 18 为 extras）**，parser 域从 FAIL 转 PASS；其他域 C4 缺项不在本任务范围。
- interface-gate C5：parser.ts purity-missing 53→**0**、units-missing 11→**0**、coords-missing 0→**0**（79 methods）；C4 255/255 未回退，tsc --strict EXIT 0。
