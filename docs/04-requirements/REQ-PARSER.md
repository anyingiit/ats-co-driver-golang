# REQ-PARSER — 打图 parser（@truckermudgeon/parser）需求规格

> 状态：**P2 提前调研草案（REQ-PARSER v0.1）**。依据 P1 阶段对原实现的全量测试与代码勘察产出；只描述**外部可观察行为**，不改变任何源码。
> 作者：WP4 parser agent（P1 覆盖率 17/17，commit 2c387fd 验收）。
> 适用范围：P3 clean-room Go 测试与 P4 Go 实现、P5 回归的 parser 域（src/packages/clis/parser/** 及其直接可达依赖 libs/{base,io,map} 中被 parser 使用的纯函数）。
> 依据基准：分支 **golang-rebuild**（P1 完成时 HEAD 相关提交 a6dbc23/2c387fd）。所有"依据"均给出 文件:行（行号指该提交时刻的源码）。
> 配套：**TRACEABILITY-PARSER.md**（REQ ↔ P1 测试 ↔ 源码位置）；字段会见 §9；未决问题见 §14。

---

## 0. 总体约定（所有 REQ 隐含遵守）

### 0.1 范围

本域只包含 **parser CLI（打图工具）**：把 SCS 游戏数据（.scs 归档、.sii 文本、二进制 .base/.ppd/.pmg/.dds/.tobj）转换为地图 JSON 与图标 PNG。不包含 generator（REQ-GEN）、server 的地图服务（REQ-MAP）、导航（REQ-NAV）。

### 0.2 术语与单位

| 术语 | 含义 |
|---|---|
| SCS 世界坐标 | 游戏内部坐标；sector 节点以 **1/256 米** 定点整数存储，parser 输出时除以 256 得到米 |
| map 坐标 (x, y) | parser 输出平面坐标；x = 东向（easting），y = 南向（southing），单位米（sector 节点/道路长度）；z = 海拔（米） |
| token | SCS 字符串令牌：字母数字下划线，长度 1..12（SII 中也可出现更长字符串，但 schema 层限制 token 形状）；二进制 token64 见 REQ-PARSER-BIN 与 SCS 章节 |
| uid | SCS 对象 UID（uint64，游戏内唯一）；JSON 中序列化为**无 0x 前缀的小写十六进制字符串** |
| map 名 | usa（ATS）或 europe（ETS2） |
| game 应用 | ats 或 eut2，来自 version.sii |
| dlc guard | DLC 守卫编号（0 = 基础地图）；ATS 取值 [0,70)，ETS2 [0,26) |

### 0.3 公共序列化规则（REQ-PARSER-OUT 的基础，对所有输出文件生效）

- **SER-01** JSON 使用 JSON.stringify(value, null, 2) 写入（2 空格缩进，无尾随换行）：packages/libs/io/write.ts:8-14。
- **SER-02** 所有 bigint 值在 JSON 序列化时变为**小写十六进制字符串**（无 0x、无前导零，0n → "0"）：全局覆写 BigInt.prototype.toJSON = function(){ return this.toString(16); }，packages/libs/io/write.ts:80-93。数组里的 bigint 同样转字符串；64 位 uid 不丢精度。
- **SER-03** 对象中值为 undefined 的字段**不输出**（JSON.stringify 语义）；数组中的 undefined 元素输出为 null。因此"可空/可选"字段可能缺失，不要与 null 混淆。
- **SER-04** 数值不取整/不裁剪，除 REQ 明确给出取整规则的字段外保持 JS double 原值（如节点 x=pos/256 的浮点结果）。
- **SER-05** 输出数组顺序 = 生成过程 Map/Set/数组的插入顺序（见各 REQ）；目标是可复现，但**字段顺序**不作契约（消费方按 key 访问）。
- **SER-06** 输出文件为 UTF-8。

### 0.4 输入/输出只读约定

- parser 只读取 -i 指定目录（及其 .scs 归档内容），只写 -o 指定目录；不访问网络、不写用户目录（用户目录由 launcher 负责传入）。
- 所有游戏数据解析失败的行为按 §11 错误矩阵处理；parser 不使用全局异常兜底，未处理异常导致进程非 0 退出（REQ-PARSER-CLI-010）。

### 0.5 REQ 编号规则

REQ-PARSER-<子域>-<三位序号>，子域：CLI、SCS、SII、JSON、SCH、BIN、DEF、SEC、ASM、OUT、ADDON、ERR、LOG、CLEANUP。编号一经分配不复用。

---

## 1. REQ-PARSER-CLI — 命令行契约

### REQ-PARSER-CLI-001 参数 -i, --inputDir（必填）
- 行为：字符串路径，指向 ATS/ETS2 游戏安装目录（包含所有 .scs 的目录）。yargs demandOption: true；coerce 执行 ~ 展开（REQ-PARSER-CLI-006）。
- 缺失时：yargs 打印缺参错误与用法到 stderr，进程退出码非 0（yargs 默认行为），不执行任何解析。
- 依据：src/packages/clis/parser/index.ts:33-40。
- 验收：T22（列表/展开路径）、T20/T21/T23（正常传入）。

### REQ-PARSER-CLI-002 参数 -o, --outputDir（必填）
- 行为：字符串输出目录；~ 同样展开。目录不存在时由 parser 递归创建（REQ-PARSER-CLI-009）。
- 依据：index.ts:41-48,109-112。
- 验收：T20（icons 子目录缺失时创建）、T21/T23（输出目录缺失/已存在两分支）。

### REQ-PARSER-CLI-003 参数 --includeDlc（布尔，默认 true）
- 行为：为 true 时把文件名以 dlc 开头的 .scs 也纳入解析；false 时仅解析 7 个必需归档。
- 依据：index.ts:58-63,95-101；过滤集合 map-files-parser.ts:78-82,83-96。
- 验收：T21（includeDlc:false 时归档数 7）。

### REQ-PARSER-CLI-004 参数 -m, --mode（choices: defs | icons | all，默认 all）
- 行为：
  - all：解析 def + 图标 + sector，输出 MapData（25 个 JSON，见 §9）+ 图标 + version 文件；
  - defs：仅解析 def 与 locale，输出 DefData（10 个 JSON）+ version；
  - icons：仅解析图标 .mat/.tobj，输出图标 PNG + version；
  - 依赖顺序：all/defs 需 def 与 locale 数据存在；icons 不需要 def/locale。
- 依据：index.ts:64-71；map-files-parser.ts:100-140。
- 验收：T20（all）、T21（defs）、T23（icons）。

### REQ-PARSER-CLI-005 参数 --dryRun（布尔，默认 false）
- 行为：仍完整执行解析流程，但不创建输出目录、不写任何文件、不写 icons；解析结束后 logger.success 输出 "dry run complete." 并正常退出（0）。
- 依据：index.ts:72-77,104-107。
- 验收：T22、T24。

### REQ-PARSER-CLI-006 ~ 展开规则
- 行为：仅在路径以 ~ 开头且其后是字符串结尾、/ 或 \\ 时，把开头的 ~ 替换为 os.homedir()；homedir 为空时原样返回。展开在**模块加载时**绑定 os.homedir() 的结果（CLI 单次进程调用无差异）。
- 依据：index.ts:14-16。
- 平台差异：正则同时接受 / 与 \\ 分隔符（Windows 路径可用 ~\\games）。
- 验收：T22（homedir 非空 ~/input）、T24（homedir 为空不展开）。

### REQ-PARSER-CLI-007 输入 .scs 发现规则
- 行为：对 inputDir 执行 fs.readdirSync(dir, { withFileTypes: true })，仅取 isFile() 且名称以 .scs 结尾的项，路径为 path.join(inputDir, name)；传入 parser 的顺序 = readdir 返回顺序（不排序）。目录、其他扩展名忽略。
- 依据：index.ts:95-101。
- 验收：T22（a.scs 入选；b.txt 与名为 c.scs 的目录被排除）。

### REQ-PARSER-CLI-008 归档过滤与优先级
- 行为：必需文件名集合 {base.scs, base_map.scs, base_share.scs, core.scs, def.scs, locale.scs, version.scs} 恒参与；includeDlc 时额外接受 basename 以 dlc 开头的任何 .scs。其余忽略（含未知名）。
- 依据：map-files-parser.ts:78-96。
- 验收：T22（8 个传入中 7 个非 dlc + 1 dlc 入选；not-required.scs 被过滤）、T21（关闭 dlc → 7）。

### REQ-PARSER-CLI-009 输出布局
- 行为：
  - 若 outputDir 不存在：递归创建（fs.mkdirSync(..., {recursive:true})）。
  - JSON：每个顶层 MapData/DefData key 写一个 <map>-<key>.json（§9 清单）。
  - 图标：<outputDir>/icons/<iconKey>.png；icons 目录不存在时创建（非递归，父目录已保证存在）。
  - 版本：<outputDir>/<map>-version.txt，内容为 version.sii 的 version 字段原样字符串（如 1.61.0.0，无换行）。
- 依据：index.ts:109-135,141-164；version 字段规则 sii-schemas.ts:136-146。
- 验收：T20（all：JSON+icons+version）、T21（defs：JSON+version、无 icons 目录）、T23（icons 已存在目录、version 文件）。

### REQ-PARSER-CLI-010 退出码与输出流
- 行为：成功 = 0；任何未捕获异常（解析错误、文件缺失、断言失败、非法数据）→ Node 未处理异常，退出码非 0（实测 1），错误栈写 stderr；yargs 参数校验失败 → yargs 打印错误+usage 到 stderr，退出码 1，不进入 main。正常进度/日志写 stdout（logger + cli-progress）。
- 依据：index.ts:119（模块加载即调用 main）；无 try/catch。
- 验收：T25（不可达 mode 抛错）、T22/T24 正常路径；yargs 校验本身无 P1 测试（见 §14 缺口 G-01）。

### REQ-PARSER-CLI-011 帮助/用法文本
- 行为：--help 输出 usage：Parses ATS/ETS2 game data and outputs map JSON and PNG files. 与 Usage: $0 -i <dir> -o <dir>；--version 由 yargs 默认提供（读 package.json version）。用法文本用终端全宽换行。
- 依据：index.ts:29-33。
- 验收：无 P1 测试（§14 缺口 G-02，属低风险 UI 文本）。

### REQ-PARSER-CLI-012 map 名的确定规则（重要）
- 行为：
  - all 模式：输出文件名中的 map 由 **sector 目录中的 .mbd 文件名**决定（usa.mbd→usa，europe.mbd→europe），且 postProcess 返回的 map 覆盖 version 推导值；实际要求两处一致（真实数据必然一致）。
  - defs/icons 模式：map 由 version.sii 的 application 决定（ats→usa，否则 europe）。
  - dlc guard 选择（def 文件）只看 application；sector 的 dlc guard 由**归档文件名**查表（§6/§8）。
- 依据：map-files-parser.ts:97-140,141-149,456-460；index.ts:114-129。
- 验收：T20/T23（usa）、T21（usa defs）、T8#parses a European map through the ETS2 dlc guard table。

### REQ-PARSER-CLI-013 输入目录不可读
- 行为：fs.readdirSync 抛 ENOENT/EACCES 等 → 未捕获异常，非 0 退出，不产生输出。
- 依据：index.ts:95-97。
- 验收：无直接 P1 测试（缺口 G-03，行为由 Node 保证）。

### REQ-PARSER-CLI-014 进度输出
- 行为：stdout 上使用 cli-progress 单条进度条：
  - sector 解析：[{bar}] | {filename} | {value} of {total}，total = .base/.aux 文件数，每个文件一次 increment（含失败跳过的文件）；
  - postProcess 道路扫描：[{bar}] | {key} | {value} of {total}，total = sector 数；
  - 两处均 stopOnComplete:true、clearOnComplete:true（完成后清行）。
- 依据：map-files-parser.ts:171-179,1021-1029,1085。
- 验收：P1 测试 mock 了 cli-progress（只验证被调用流程，不断言格式）；格式属 UI 契约，P5 回归可放宽（缺口 G-04）。

### REQ-PARSER-CLI-015 日志输出
- 行为：见 §12：consola 实例，级别默认 info(3)；NODE_ENV=test 时 consola 自动为 warn(1)。日志文本不作为机器契约。
- 依据：logger.ts:1-25；consola 行为（node_modules/consola）。
- 验收：T26。

## 2. REQ-PARSER-SCS — .scs 归档（hashfs v2）读取

### REQ-PARSER-SCS-001 支持的容器格式
- 行为：只接受 SCS hashfs **v2**：文件头 magic === 'SCS#' 且 hashMethod === 'CITY' 且 version === 2 视为有效；其余（含 v1、加密/其他 hash）无效。无效归档在 CombinedEntries 构造时被忽略并 logger.warn "<path> is invalid. ignoring."，不终止解析。
- 依据：scs-archive.ts:205-213；combined-entries.ts:14-24。
- 验收：T13（isValid 有效/三种非法）、T04（无效归档忽略）。

### REQ-PARSER-SCS-002 归档文件头 FileHeader
- 行为：小端、无对齐填充，按顺序 53 字节：

| # | 字段 | 类型/字节 | 语义 |
|---|---|---|---|
| 1 | magic | String(4)=4 | 固定 SCS# |
| 2 | version | int16=2 | 必须 2 |
| 3 | salt | int16=2 | 未使用 |
| 4 | hashMethod | String(4)=4 | 必须 CITY |
| 5 | entryTableCount | uint32=4 | entry 数 |
| 6 | entryTableCompressedSize | uint32=4 | entry 表存储字节数 |
| 7 | metadataTableSize | uint32=4 | metadata 表解压后字节数 |
| 8 | metadataTableCompressedSize | uint32=4 | metadata 表存储字节数 |
| 9 | entryTableOffset | uint64=8 | entry 表绝对偏移 |
| 10 | metadataTableOffset | uint64=8 | metadata 表绝对偏移 |
| 11 | securityDescriptorOffset | uint64=8 | 解析但未使用 |
| 12 | hashfsV2Platform | uint8=1 | 解析但未使用 |

- 依据：scs-archive.ts:22-36,189-199。
- 验收：T13 全部用例（合成归档按此布局）。

### REQ-PARSER-SCS-003 表读取与压缩语义
- 行为：readData(offset, compressedSize, uncompressedSize)：从 offset 读 compressedSize 字节；若 compressedSize !== uncompressedSize 则按 **zlib** inflateSync 解压，否则原样返回。entry 表与 metadata 表都适用（大小字段来自文件头）。
- 依据：scs-archive.ts:348-365,221-241。
- 验收：T13#parses archives whose entry table and metadata table are zlib-compressed。

### REQ-PARSER-SCS-004 entry 表
- 行为：entryTableCount 个 EntryHeader 连续排列（16 字节/项，见 SCS-005），解压后必须正好 16*count 字节（不校验多余/不足，decode 按 count 读取）。
- 依据：scs-archive.ts:221-231。
- 验收：T13。

### REQ-PARSER-SCS-005 EntryHeader 布局（16 字节）
| # | 字段 | 类型/字节 | 语义 |
|---|---|---|---|
| 1 | hash | uint64=8 | 条目路径的 CityHash64（见 SCS-020） |
| 2 | metadataIndex | uint32=4 | metadata 表中该条目首个 header 槽位索引（槽位字节偏移 = 4*metadataIndex） |
| 3 | metadataCount | uint16=2 | 1/2/3（见 SCS-017/018） |
| 4 | flags | uint8=1 | bit0 = isDirectory，其余位未用 |
| 5 | someByte | uint8=1 | 未使用 |

- 依据：scs-archive.ts:38-45,374-436。
- 验收：T13。

### REQ-PARSER-SCS-006 metadata 表寻址
- 行为：第 i 个 entry 的第 j 个 metadata header 位于 metadata 表字节偏移 4*(metadataIndex + j)；该 header 为 4 字节：index: uint24le、type: uint8。描述符数据位于 4*index（即 index 以 4 字节为单位）。所有 metadata 的 primary descriptor 由 entry 的 metadataIndex 指向（PMx/tobj 例外，见 SCS-017/018）。
- 依据：scs-archive.ts:253-346。
- 验收：T13。

### REQ-PARSER-SCS-007 metadata type 枚举
| 名称 | 值 | 描述符 | 备注 |
|---|---|---|---|
| IMG | 1 | ImageMeta（8B） | tobj 的图片信息 |
| SAMPLE | 2 | SampleMeta（4B） | tobj 采样信息（解析但不使用） |
| MIP_PROXY | 3 | — | **跳过**（只记录告警集合） |
| INLINE_DIRECTORY | 4 | — | **跳过** |
| PMA_INFO | 5 | PmaInfoMeta（32B） | .pma 条目第二 metadata |
| PMG_INFO | 6 | PmgInfoMeta（8B） | .pmg 条目第二 metadata |
| PLAIN | 128 (1<<7) | PlainMeta（16B） | 普通文件 |
| DIRECTORY | 129 (PLAIN|1) | PlainMeta（16B） | 目录条目 |
| MIP_0 | 130 (PLAIN|2) | — | **跳过** |
| MIP_1 | 131 (PLAIN|3) | — | **跳过** |
| MIP_TAIL | 132 (PLAIN|4) | PlainMeta（16B） | tobj 的图片数据 |

- 行为：每个 entry 的所有 metadata 都会遍历；跳过类型只把 type 加入集合，全部遍历结束后若有跳过类型则 logger.warn "skipped metadata types <Set>"（Set 以类型数字打印）。**被跳过的 metadata 不进入映射**，因此引用它们的 entry 之后会在 assertExists 处抛错（见 SCS-012/REQ-PARSER-ERR-006）。
- 依据：scs-archive.ts:47-60,253-346。
- 验收：T13#warns about and then fails on skipped metadata type 3/4/130/131（it.each）。

### REQ-PARSER-SCS-008 PlainMeta 布局（16 字节）
| # | 字段 | 类型/字节 | 语义 |
|---|---|---|---|
| 1 | packedCompressionInfo | uint32=4 | 低 28 位 = compressedSize；高 4 位 = compression（SCS-013） |
| 2 | size | uint32=4 | 低 28 位 = 解压后大小（0x0fffffff 掩码） |
| 3 | _unknown | uint32=4 | 忽略 |
| 4 | offset | uint32=4 | 数据偏移，**单位 16 字节**（实际偏移 = n*16） |

- 依据：scs-archive.ts:141-160。
- 验收：T13。

### REQ-PARSER-SCS-009 ImageMeta 布局（8 字节）
| # | 字段 | 类型 | 语义 |
|---|---|---|---|
| 1 | width | uint16 | 解码值 +1 = 像素宽 |
| 2 | height | uint16 | 解码值 +1 = 像素高 |
| 3 | image | uint32 | 位域：bit0-3 = mipmapCount-1；bit4-11 = imageFormat；bit12-13 isCube（!=0）；bit14-19 = count-1；bit20-23 pitchAlignment 指数（1<<n）；bit24-27 imageAlignment 指数（1<<n） |

- 依据：scs-archive.ts:90-105。
- 验收：T13（tobj 78/91/88 用例）。

### REQ-PARSER-SCS-010 SampleMeta 布局（4 字节）
- 行为：uint32 位域：bit0 magFilter、bit1 minFilter、bit2-3 mipFilter、bit4-6 addr.u、bit7-9 addr.v、bit10-12 addr.w。parser 解析但不使用。
- 依据：scs-archive.ts:107-126。
- 验收：T13（tobj 用例解析 SAMPLE 元数据）。

### REQ-PARSER-SCS-011 PmaInfoMeta（32B）/ PmgInfoMeta（8B）
- 行为：PMA_INFO 字段：flag u32、animationLength f32、skeletonHash u64、bSphereRad f32、bSphereOrgX/Y/Z f32；PMG_INFO：skeletonHash u64。parser 只用于满足 metadataCount=2 的断言，不参与输出。
- 依据：scs-archive.ts:128-139,404-427。
- 验收：T13#parses a hashfs v2 archive with files, directories and pmx entries。

### REQ-PARSER-SCS-012 未知 metadata type → 异常
- 行为：metadata type 不在 SCS-007 表内 → UnreachableError("unreachable value <type>")，解析终止（进程非 0）。
- 依据：scs-archive.ts:312-314（default）；precon.ts:3-7。
- 验收：T13#throws on unknown metadata types（type 99）。

### REQ-PARSER-SCS-013 压缩类型枚举（metadata 解码阶段）
- 行为：PlainMeta 的 compression 取值经 toCompression 校验：0 NONE、1 ZLIB、2 ZLIB_HEADERLESS、3 GDEFLATE、4 ZSTD；其他值 → Error("unknown compression value: <n>")（解析 metadata 时即抛错）。
- 依据：scs-archive.ts:62-88,141-160。
- 验收：T13#throws on unknown compression values in metadata（值 5）。

### REQ-PARSER-SCS-014 文件数据读取：压缩语义
- 行为（ScsArchiveEntry.read()）：从 PlainMeta.offset 读 compressedSize 字节；bytesRead 必须等于 compressedSize（否则 assert 失败）。按 compression 分支：
  - NONE(0)：原样返回；
  - ZLIB(1)：zlib.inflateSync 解压后返回；
  - GDEFLATE(3)：按 SCS-015 分块解压，输出长度 = PlainMeta.size；
  - ZLIB_HEADERLESS(2) / ZSTD(4) / 其他：抛 Error("unsupported compression type <n>")。
- 依据：scs-archive.ts:509-561。
- 验收：T13（NONE/ZLIB/GDEFLATE 成功；compression 2/4 抛错 it.each）。

### REQ-PARSER-SCS-015 GDEFLATE 数据布局与解压算法
- 行为：compressed 数据 = TileStreamHeader（12B：id u8、magic u8、numTiles u16、tileSizeIdx u32、lastTileSize u32）+ (numTiles-1) 个 uint32 tile 偏移 + tile 数据页；偏移相对于 tile 数据起点。每页用原生 gdeflate addon 解压到 64 KiB 缓冲（REQ-PARSER-ADDON-002）；只有结果 0 视为成功，否则 Error("gdeflate error: <code>")。所有页按 64 KiB 顺序拼接为输出（总输出长度为 PlainMeta.size；末尾按 size 截断）。
- 依据：scs-archive.ts:501-507,540-559。
- 验收：T13#decompresses GDEFLATE entries (single and multi tile)；T13#throws when a GDEFLATE page fails to decompress。

### REQ-PARSER-SCS-016 目录条目
- 行为：entry flags.isDirectory=true 时，metadata 必须是 DIRECTORY（否则 assert 失败）；其数据按 SCS-014 读取后解析为：u32 numStrings → numStrings 个 **u8 长度** → 依次 length 字节 UTF-8 字符串；以 / 开头的字符串归入 subdirectories（去掉开头 /），其余归入 files（保序）。
- 输出对象字段：type='directory'、hash（entry header hash，bigint）、scsSource（归档 basename）、files: string[]、subdirectories: string[]。
- 依据：scs-archive.ts:374-402,683-711。
- 验收：T13#parses a hashfs v2 archive with files, directories and pmx entries。

### REQ-PARSER-SCS-017 普通文件条目与 metadataCount 规则
- **metadataCount=1**：唯一 metadata 必须为 PLAIN 或 DIRECTORY（isDirectory 时必须 DIRECTORY），生成 FileEntry（type='file'）或 DirectoryEntry；FileEntry 字段：type='file'、hash、scsSource、read(): Buffer。
- **metadataCount=2**：仅允许 [PLAIN, PMA_INFO] 或 [PLAIN, PMG_INFO]（assert 校验；顺序固定 metas[0]=PLAIN）；按普通文件处理（PMx 信息不使用）。
- **metadataCount=3**：tobj 特殊路径（SCS-018）。
- 其他 count → assert 失败。
- 依据：scs-archive.ts:374-436。
- 验收：T13（普通文件/PMA/PMG/tobj 用例）。

### REQ-PARSER-SCS-018 TOBJ 条目（metadataCount=3）
- 行为：3 个 metadata 必须分别能按 type 找到 IMG、SAMPLE、MIP_TAIL（缺失则 assertExists 抛错）；数据来自 MIP_TAIL 的 PlainMeta；image 信息来自 IMG。生成 ScsArchiveTobjFile，其 read() 返回**带完整 DDS 文件头**的 DDS 字节（供 REQ-PARSER-BIN-017 的 parseDds 使用）：
  - imageFormat 78（BC3_UNORM_SRGB）：取解压数据前 width*height 字节作为 DXT5 压缩像素；
  - imageFormat 91（B8G8R8A8_UNORM_SRGB）或 88（B8G8R8X8_UNORM）：见 SCS-019；
  - 其他格式：Error("unknown image format <n>")；
  - DDS 头 124 字节：size=124、flags=0、height/width（78 用原值；91/88 用 SCS-019 修补值）、pitchOrLinearSize=像素数据长度、depth=0、mipMapCount=IMG.mipmapCount、pixelFormat.size=32、fourCc：78 为 'DXT5'，91/88 为 4 个 NUL、其余位掩码 0、caps 全 0；文件前缀 magic 'DDS '。
- 依据：scs-archive.ts:569-676。
- 验收：T13#reads tobj entries: BC3 (format 78), BGRA (91/88) with pitch fudging。

### REQ-PARSER-SCS-019 TOBJ BGRA（91/88）pitch 修补算法
- 行为：width = 2^floor(log2(IMG.width))，height = 2^floor(log2(IMG.height))（向下取最近的 2 的幂；两者为 2 的幂时不变）；目标像素缓冲 = 4*width*height；factor = ceil(rawData.length / targetLen)；逐行 i∈[0,height)：若 i*4*width*factor > rawData.length 则**停止复制**（容忍被截断/异常 pitch 的图片），否则把 rawData 的 [i*4*width*factor, (i+1)*4*width*factor) 复制到目标 i*4*width 处。
- 依据：scs-archive.ts:589-642。
- 验收：T13（91 完整数据不截断、88 5x5 数据触发提前停止两分支）。

### REQ-PARSER-SCS-020 路径哈希与查找键
- 行为：文件与目录的 store 以 city64(key) 为键；key 为**逻辑路径字符串**（不带前导 /，例如 def/world/prefab.foo.sii），由归档内目录树与 @include 展开路径拼接得到。store.get(key) 用 city64(key) 查表，未命中返回 undefined。
- 依据：scs-archive.ts:367-372；combined-entries.ts:26-51。
- 验收：T13（files/dir 查找、缺失返回 undefined）、T04。

### REQ-PARSER-SCS-021 CombinedEntries 多归档合成
- 行为：构造时过滤无效归档（SCS-001），保留顺序 = 输入顺序：
  - directories.get(key)：收集所有归档中命中的目录；0 个→undefined；1 个→返回该目录（字段原样）；>=2 个→合成对象：hash 取第一个、files/subdirectories 为**并集且保序**（首个出现位置）、scsSource='composite'、scsSources=各 scsSource 数组。
  - files.get(key)：收集所有命中的文件；0 个→undefined；否则返回**最后一个**（"most recent"，即归档列表中靠后者优先），多个时 logger.debug "multiple files found for <key>; using most recent one."。
- 依据：combined-entries.ts:11-71。
- 验收：T04（5 个用例覆盖全部分支）。

### REQ-PARSER-SCS-022 生命周期
- 行为：每个 ScsArchive 打开文件描述符（构造）；dispose() 关闭；parseMapFiles 在 finally 中对所有已构造归档调用 dispose（即使解析抛错）。dispose 后再读 entry → 抛 EBADF。
- 依据：scs-archive.ts:189-199,215-219；map-files-parser.ts:126-137。
- 验收：T13#throws when reading a file after dispose；T8（dispose 计数）。

### REQ-PARSER-SCS-023 parseEntries 前置条件与缓存
- 行为：parseEntries() 先 Preconditions.checkState(isValid())（无效归档直接抛错）；首次解析后缓存结果，后续调用返回**同一对象**（不重读）。
- 依据：scs-archive.ts:211-219。
- 验收：T13（entries === parseEntries() 缓存）、T13#rejects an archive with a bad *（无效 3 变体均 parseEntries 抛错）。

### REQ-PARSER-SCS-024 原生 addon 加载优先级
- 行为：模块加载时依次加载 cityhash 与 gdeflate 原生模块：若环境变量 CODRIVER_NATIVE_DIR 存在 → require("<dir>/<name>.node")；否则 require('bindings')(name)（从包根 build/Release/<name>.node 查找）。加载失败 → 模块 import 失败（进程非 0）。
- 依据：scs-archive.ts:11-31。
- 验收：T12（CODRIVER_NATIVE_DIR 分支）、其余所有 parser 测试（bindings 分支）。

### REQ-PARSER-SCS-025 归档内未使用字段
- 行为：salt、securityDescriptorOffset、hashfsV2Platform、EntryHeader.someByte 被解析但**不影响任何输出**；metadata SAMPLE 描述符同样解析但不使用。P3 实现可保留字段读取但必须允许任意值。
- 依据：scs-archive.ts:22-45,107-126。
- 验收：T13（合成归档用 0 值）。

### REQ-PARSER-SCS-026 非 .scs 输入防护
- 行为：文件头不足 53 字节或 magic 不符 → 视作无效归档（CombinedEntries 忽略）；parser 不会因单个无效归档崩溃。
- 依据：scs-archive.ts:189-213；combined-entries.ts:14-24。
- 验收：T13 invalid magic 变体（文件头完整但 magic 错）；T04。

## 3. REQ-PARSER-SII — SII 文本语法与解析

### REQ-PARSER-SII-001 输入解码
- 行为：.sii/.sui/.mat 文件内容按 UTF-8 解码（Buffer.toString()）；不做 BOM 特殊处理（BOM 会按普通字符进入 lexer，通常导致 lex 错误）。文本行分隔符 \\n / \\r\\n 均视为空白。
- 依据：convert-sii-to-json.ts:15-37。
- 验收：T16（真实片段样本）、T19。

### REQ-PARSER-SII-002 3nk 加密文件检测与解密
- 行为：若 buffer 前 3 字节为 ASCII '3nK'，视为 3nk 加密：
  - buffer.length < 5 → 抛 Error（空消息）；
  - key = buffer[5]（uint8）；对 i 从 6 到末尾：buffer[i] = (((key << 2) ^ (key ^ 0xff)) << 3) ^ key ^ buffer[i]（按 32 位位运算后取低 8 位），每字节后 key++；
  - 明文 = buffer.toString('utf8', 6)（跳过前 6 字节头 + key 字节）。
- 依据：convert-sii-to-json.ts:23-38。
- 验收：T05#decrypts 3nk-encrypted .sii files、T05#rejects truncated 3nk files。

### REQ-PARSER-SII-003 localization.sui / photoalbum.sui 特殊包装
- 行为：当路径包含 'localization.sui' 或 'photoalbum.sui' 时，在文本外包一层合成根对象：localizationDb : .localization { <原文> }，再交给 SII 解析器；使原本"无根对象的属性列表"可被解析并在 schema 校验时映射到 localizationDb['.localization']。
- 依据：convert-sii-to-json.ts:39-48。
- 验收：T05#wraps localization.sui properties in a synthetic root object、T05#wraps photoalbum.sui properties in a synthetic root object。

### REQ-PARSER-SII-004 SII 词法 token 集（按优先级）
| 顺序 | token | 模式 | 说明 |
|---|---|---|---|
| 1 | SiiNunit | /SiiNunit/ | 文件根标记（仅 wrapped 形式） |
| 2-9 | LCurly/RCurly/LSquare/RSquare/LParen/RParen/Comma/Colon | 单字符 { } [ ] ( ) , : | 结构符号 |
| 10 | AtInclude | /@include/ | include 指令 |
| 11 | NilLiteral | /nil/ | 空值 |
| 12 | StringLiteral | /"(?:[^"\\]|\\\\.)*"/ | 含转义的双引号字符串 |
| 13 | NumberLiteral | /[-+]?(0|[1-9]\\d*)(\\.\\d+)?([eE][+-]?\\d+)?/ | longer_alt: [HexLiteral, Property] |
| 14 | BinaryFloat | /&[0-9a-fA-F]{8}/ | IEEE754 binary32 的 8 位十六进制（& 前缀） |
| 15 | HexLiteral | /0x[0-9a-fA-F]+/ | 十六进制整数 |
| 16 | Property | /([a-zA-Z0-9_.]+)|((0(?!x))?[1-9]+[a-z_.]+[a-z0-9_.]+)/ | 属性名/裸 token；负向先行保证 0x 不被吞 |
| 17 | WhiteSpace | /\\s+/ | SKIPPED |
| 18 | Comment | /(//|#).*/ | SKIPPED（到行尾） |

- 说明：lexer 按此顺序匹配、NumberLiteral 的 longer_alt 让 0x.. 归 HexLiteral、数字开头的裸 token 归 Property；不支持单引号字符串、不支持块注释。
- 依据：sii-parser.ts:9-79。
- 验收：T16（10 个真实片段）、T15（lex 错误）、T19。

### REQ-PARSER-SII-005 注释与空白
- 行为：// 或 # 开始的整行/行尾注释被跳过；任意空白（空格、制表、换行）跳过。注释可出现在 token 间任意位置（含对象内）。
- 依据：sii-parser.ts:75-79；T16#parses files with comments。
- 验收：T16。

### REQ-PARSER-SII-006 语法规则（CST 解析器）
- 行为：语法（Chevrotain CstParser，maxLookahead=4）：
  1. sii := wrappedSii | unwrappedSii | 空；
  2. wrappedSii := 'SiiNunit' '{' (includeDirective | object)* '}'；
  3. unwrappedSii := object+（至少一个）；
  4. object := Property ':' (Property | String) '{' (includeDirective | object | objectProperty)* '}'；
  5. objectProperty := Property objectPropertyIndex? ':' objectPropertyValue；
  6. objectPropertyIndex := '[' NumberLiteral? ']'（空 [] 合法）；
  7. objectPropertyValue := nil | string | number | binaryFloat | hex | property | numberTuple | numberAuxTuple；
  8. includeDirective := '@include' String；
  9. numberTuple := '(' (number|binaryFloat) (',' (number|binaryFloat))* ')'；
  10. numberAuxTuple := '{' number (',' number)* '}'。
- 依据：sii-parser.ts:102-180。
- 验收：T16（10 个片段覆盖上述全部产生式）、T15（parse 错误）、T19。

### REQ-PARSER-SII-007 对象头形式
- 行为：对象头必须形如 <Property> : <Property 或 String> { ... }；第二项为字符串时（.mat 文件如 effect : "ui.rfx" {}），JSON 中该键为去掉最外层引号的字符串原文（允许含空格/点/大写）。对象体可为空；对象可嵌套任意层。
- 依据：sii-parser.ts:147-165；sii-visitors.ts:29-37。
- 验收：T16#parses mat files、T19#parses icon mat files with SDF data。

### REQ-PARSER-SII-008 属性与数组索引
- 行为：属性形式 key : value；可带索引 key[index] : value，index 可省略（[]）或为十进制整数。同一 key 的多次出现**不合并**：带索引的按出现顺序追加为数组元素；不带索引的后者覆盖前者（对象属性赋值语义）。注意：固定长度数组声明（如 some_array: 2 后接 some_array[0]）不做任何校验/展开。
- 依据：sii-visitors.ts:60-95。
- 验收：T16#parses object property values that start with a number、T19。

### REQ-PARSER-SII-009 属性值类型与 JSON 映射
| SII 值 | JSON 值 | 规则 |
|---|---|---|
| nil | undefined | 对象中随后被省略 |
| "..." String | string | 去引号、处理 \" 与 \xNN（REQ-PARSER-JSON-006） |
| 数字 | number | Number(str)；若 > Number.MAX_SAFE_INTEGER 且源码为正整数文本 → BigInt（JSON 输出为十六进制字符串） |
| &xxxxxxxx BinaryFloat | number 或 null | parseInt(hex,16) 后按 big-endian 解释为 float32；0x7f7fffff → null（"无数据"哨兵） |
| 0x... HexLiteral | number 或 bigint | BigInt；<= MAX_SAFE_INTEGER → number，否则 bigint |
| 裸 token Property | string | 原文（不转换大小写） |
| (a, b, ...) numberTuple | (number|null)[] | number/binaryFloat 可混排，按源码起点排序（REQ-PARSER-JSON-003） |
| {a, b, ...} numberAuxTuple | number[] | 仅数字，按出现顺序 |

- 依据：sii-visitors.ts:73-113,170-190。
- 验收：T16#parses binary float numbers、T18（hex/bigint/tuple/unknown 形状）。

### REQ-PARSER-SII-010 数字字面量边界
- 行为：合法数字：可选 +/- 号；整数部分 0 或非 0 开头（不允许前导 0 的多位数）；可选小数；可选 e/E 指数。NumberLiteral 的 longer_alt 保证 0x 前缀归 HexLiteral、数字后跟字母的 token 归 Property（如 1405b）。超出 IEEE double 精度的正整数按 BigInt 处理（见 SII-009）。
- 依据：sii-parser.ts:43-48；sii-visitors.ts:78-86。
- 验收：T16#parses object property values that start with a number、T18#converts hex literals into numbers and bigints。

### REQ-PARSER-SII-011 include 指令
- 行为：@include "relative/or/absolute/path.sui" 出现在 wrappedSii 或 object 体内。解析阶段接受；JSON 转换阶段被忽略（logger.warn 'ignoring @include directive "<path>"'，不产生 JSON 节点）。仅当该文件用于"include 扫描"（REQ-PARSER-DEF-004）时由 collector 收集路径。
- 依据：sii-parser.ts:103-106；sii-visitors.ts:116-118,126-148。
- 验收：T16#parses @include directives、T16#parses nested @include directives、T18#ignores @include directives when converting。

### REQ-PARSER-SII-012 解析结果结构
- 行为：parseSii(sii) 返回 { cst, input（token 数组）, ok, lexErrors, parseErrors }。ok = lexErrors.length===0 且 parseErrors.length===0。空字符串或仅注释/空白视为合法 sii（空的 sii 规则），ok=true，cst 可能是空根。
- 依据：sii-parser.ts:221-232。
- 验收：T16#parses an empty sii file、T15#accepts an entirely empty input。

### REQ-PARSER-SII-013 词法/语法错误
- 行为：非法字符/无法匹配的输入产生 lexErrors（token 被跳过继续）；token 流不满足语法产生 parseErrors（恢复式解析）；两者可同时存在。parseSii 不抛错，由调用方决定（convertSiiToJson 抛错，见 REQ-PARSER-JSON-012）。
- 依据：sii-parser.ts:221-232；convert-sii-to-json.ts:50-62。
- 验收：T15#reports lex errors、T15#reports parse errors。

### REQ-PARSER-SII-014 token64 语义（SII 侧）
- 行为：SII 文本里的 token 是普通字符串；只有二进制 .base/.ppd/.pmg 中的 token64（uint64）需要转换（REQ-PARSER-BIN-004）。SII 层不做 base-38 解码。
- 依据：restructure-helpers.ts:50-78（仅二进制用）；sii-visitors.ts:92-93。
- 验收：T11#token64 decodes base-38 tokens...、T16。

---

## 4. REQ-PARSER-JSON — SII→JSON 转换规则

### REQ-PARSER-JSON-001 根键 snake→camel
- 行为：对象根的键（对象头的第一项 Property）做 snake_to_camel：把 /(_[a-z0-9])/g 的匹配替换为去掉下划线后的大写（例：cargo_data → cargoData，ui.sdf.rfx → ui.sdf.rfx 因不含 _ 不变）。子键（对象头第二项）**不转换**，保持原文（大小写/下划线/dot 均保留），因为它们被当作跨文件引用键。
- 依据：sii-visitors.ts:29-37,153-155。
- 验收：T19（mileageTarget/editorName 等）、T18。

### REQ-PARSER-JSON-002 对象合并
- 行为：同一根键/子键重复出现时合并为同一个对象；对象体内可同时有嵌套 object 与直接 objectProperty，二者写入同一目标对象。数组与标量属性按 SII-008 规则写入。
- 依据：sii-visitors.ts:29-71。
- 验收：T16（多对象/嵌套）、T19。

### REQ-PARSER-JSON-003 元组顺序
- 行为：numberTuple 中数字与二进制浮点混排时，按 token 的源码起点（startOffset）升序排序后输出，保证与源文本顺序一致（不按类型分组）。
- 依据：sii-visitors.ts:94-104。
- 验收：T18#converts mixed number tuples, preserving source order、T16#parses binary float numbers。

### REQ-PARSER-JSON-004 字符串转义
- 行为：StringLiteral 去首尾引号后：
  - \" → "
  - 连续的 \xNN 序列（1 个或多个）组合为字节数组，按 UTF-8 严格解码；非法字节序列输出 U+FFFD（TextDecoder 默认非 fatal）。
- 依据：sii-visitors.ts:157-168。
- 验收：T19#parses escaped UTF-8（ASCII/2/3/4 字节/非法字节）。

### REQ-PARSER-JSON-005 数字解析与 bigint 阈值
- 行为：stringToNumber：Number(str)，NaN → 抛 Error("could not parse number: <str>")。NumberLiteral 转 Number 后若 > Number.MAX_SAFE_INTEGER 且源码匹配 /^\\d+$/ → 改存 BigInt（JSON 输出十六进制字符串）；否则保持 number。
- 依据：sii-visitors.ts:78-86,170-176。
- 验收：T18#converts hex literals into numbers and bigints、T18#throws on unparseable numbers。

### REQ-PARSER-JSON-006 二进制浮点解析
- 行为：stringToFloat：取 & 后 8 位十六进制 parseInt(…,16)；NaN → 抛 Error("could not parse binary float: <str>")；== 0x7f7fffff → null；否则 DataView.setUint32(big-endian).getFloat32() 得到 IEEE754 binary32 值（例：&40200000 → 2.5；&c72bb452 → -10926.0? 见 T19 金标准）。
- 依据：sii-visitors.ts:178-190。
- 验收：T18#throws on unparseable binary floats、T19#parses mileage target se_malmo（&46279880 等）、T19#parses mileage target ok_seiling（null 哨兵）。

### REQ-PARSER-JSON-007 十六进制字面量
- 行为：HexLiteral 大整数：BigInt(原文)；若 <= Number.MAX_SAFE_INTEGER → Number，否则 BigInt。
- 依据：sii-visitors.ts:89-91。
- 验收：T18#converts hex literals into numbers and bigints。

### REQ-PARSER-JSON-008 未知值形状
- 行为：objectPropertyValue 若 CST 中不含任何已知值子节点 → 抛 Error("unexpected property value type: <children JSON>")（防御性，正常语法不可达）。
- 依据：sii-visitors.ts:109-113。
- 验收：T18#throws on an unknown property value shape。

### REQ-PARSER-JSON-009 include 忽略
- 行为：JSON 转换时 @include 不产生任何 JSON 节点，只 logger.warn。
- 依据：sii-visitors.ts:116-118。
- 验收：T18#ignores @include directives when converting。

### REQ-PARSER-JSON-010 include 路径收集
- 行为：includeDirectiveCollector.collect(root, basePath)：遍历 CST 中所有 include 指令并返回路径数组：字符串以 / 开头 → 去掉开头 /（视为归档绝对路径）；否则拼接 basePath + '/' + 原文。遇到任何非 include 的 object 节点 → 抛 Error('Non-@include directive encountered.')（保证只被用于纯 include 文件）。
- 依据：sii-visitors.ts:126-148。
- 验收：T18#collects relative and absolute include paths、T18#throws when a non-include object is encountered。

### REQ-PARSER-JSON-011 转换器入口
- 行为：jsonConverter.convert(rootCst) → Record<string, unknown>；内部使用 visitor 的 visit(node, json) 递归。
- 依据：sii-visitors.ts:19-27,150。
- 验收：T19、T18。

### REQ-PARSER-JSON-012 错误日志与抛出（convertSiiToJson 层）
- 行为：convertSiiToJson(siiPath, entries, schema)：
  1. logger.debug("converting <path> to json object")；
  2. entries.files.get(siiPath) 不存在 → Preconditions.checkExists 抛 Error("<path> does not exist")；
  3. 读 Buffer → 3nk 处理（SII-002）→ localization/photoalbum 包装（SII-003）→ parseSii；
  4. !ok 时：logger.error("error parsing <path>")；parseErrors 存在时取第一条 token.startLine，打印该行前后各一行上下文与 parseErrors；否则打印 lexErrors；抛 Error（空消息）；
  5. jsonConverter.convert → ajv.compile(schema) → 校验；
  6. 校验失败：logger.error("error validating <path>")；console.log(JSON.stringify(json,null,2))；logger.error(ajv.errorsText(errors))；logger.error(errors)；抛 Error（空消息）。
- 依据：convert-sii-to-json.ts:9-74。
- 验收：T05（9 个用例覆盖全部路径）。

---

## 5. REQ-PARSER-SCH — SII schema 校验规则

### REQ-PARSER-SCH-001 ajv 实例配置
- 行为：全局单例 ajv = new Ajv({ useDefaults: true })；启用 ajv-keywords 的 transform；自定义关键字 dataType（见 SCH-002）。
- 依据：sii-schemas.ts:1-5,20-33。
- 验收：T17#exports a configured ajv instance。

### REQ-PARSER-SCH-002 dataType 关键字（bigint 支持）
- 行为：ajv.addKeyword({ keyword:'dataType', validate:(schema, data) => schema==='bigint' ? typeof data==='bigint' : ajv.compile({type:schema})(data), errors:true })。用于 bigint 字段（直接 {type:'bigint'} 不被 JSON Schema 支持）。
- 依据：sii-schemas.ts:6-19。
- 验收：T17#validates bigint values through the dataType keyword、T17#validates non-bigint dataType values via a compiled type schema。

### REQ-PARSER-SCH-003 token 描述符与 transform
- 行为：token = { type:'string', pattern:/^[0-9a-z_]{1,12}$/, transform:['toLowerCase'] }（大写输入会被 ajv-keywords transform 为小写后校验；因此 ETS2 大写城市/国家名可通过）。
- 依据：sii-schemas.ts:112-120。
- 验收：T17#applies defaults and transforms through ajv-keywords（VersionSii 用例）。

### REQ-PARSER-SCH-004 通用组合子语义（所有 schema 共享）
- 行为：
  - object(properties, required=Object.keys(properties))：type=object、properties、required（默认全部必填）；
  - patternRecord(regex, properties, required=keys)：type=object、patternProperties:{regex: object(...)}、required:[]、minProperties:1、additionalProperties:false（键必须匹配正则，至少 1 项，不允许多余键）；
  - nullable(t)：{...t, nullable:true}；nullableWithDefault(t,def)：nullable + default；
  - arrayOf(items,{minItems=1})：type=array、items、minItems=1 默认；
  - fixedLengthArray(item,len)：minItems=maxItems=len；
  - stringEnum(...)：enum；stringPattern(regex)：pattern=regex.source；
  - numberTriple/fixedLengthArray(number,3)、numberQuadruple(4)、numberTuple(2)；localeToken=/^@@.+@@$/；
  - constInteger(n)：integer + minimum=max=n；null_：type null nullable true（用于 mileage position 的 [null,null,null] 备选）。
- 依据：sii-schemas.ts:35-118。
- 验收：T17（多个 schema 的 compile/validate）。

### REQ-PARSER-SCH-005 VersionSii
- 行为：要求 fsPackSet 为 patternRecord：键 /^_nameless(\\.[0-9a-z_]{1,12}){2}$/；值 { application: 'ats'|'eut2', version: /^\\d+(\\.\\d+){3}$/ }（application、version 均必填）。
- 依据：sii-schemas.ts:127-146。
- 验收：T17#applies defaults and transforms...。

### REQ-PARSER-SCH-006 AnySii
- 行为：object({})（无 required、无 additionalProperties:false）→ 接受任意对象（仅用于把任意 .sii 解析为 JSON 的调试场景）。
- 依据：sii-schemas.ts:123-125。
- 验收：T05（AnySiiSchema 被用作大多数用例的 schema）。

### REQ-PARSER-SCH-007 RouteSii / OversizeOfferSii
- 行为：
  - routeData：patternRecord(/^route_data\\.[0-9a-z_]{1,12}$/)，值 { fromCity: token, toCity: token }（必填）；
  - oversizeOfferData：patternRecord(/^spec_offer\\.[0-9a-zA-Z_]{1,12}$/)，值 { route: /^route_data\\.[0-9a-z_]{1,12}$/, cargo: /^cargo\\.[0-9a-z_]{1,12}$/ }（必填）。
- 依据：sii-schemas.ts:148-183。
- 验收：T7（routes/oversize 用例）。

### REQ-PARSER-SCH-008 AchievementsSii（12 个子记录）
- 行为：所有子记录均可选（nullable），键均须匹配 /^\\.achievement\\.[0-9a-z_]{1,12}$/（visit/deliveryPointCity/deliveryCompany 有更严/更宽的独立正则）：

| 字段 | 键正则 | 值字段（必填项加 *） |
|---|---|---|
| achievementVisitCityData | ^\\.achievement\\.[a-z]{2}_visit_[a-z]{3}$ | cities? string[]、countryName? string、achievementName* |
| achievementDeliveryLogData | ^\\.achievement\\.[0-9a-z_]{1,12}$ | sourceCompanies?、cargos?、sourceCities?、targetCities?（均为 string[] 或 null）、achievementName* |
| achievementDelivery | ^\\.achievement\\.[0-9a-z_]{1,12}$ | condition: ^\\.[0-9a-z_]{1,12}\\.condition$、target: integer、achievementName* |
| achievementDeliveryCompany | ^(\\.[0-9a-z_]{1,12}){2,4}$ | companyName*: token、cityName?/countryName?: token/null |
| achievementEachCompanyData | ^\\.achievement\\.[0-9a-z_]{1,12}$ | targets?/sources?: string[]、achievementName* |
| achievementTriggerData | ^\\.achievement\\.[0-9a-z_]{1,12}$ | triggerParam: string、target: integer 默认 1、achievementName* |
| achievementDeliverCargoData | ^\\.achievement\\.[0-9a-z_]{1,12}$ | targets*: string[]、achievementName* |
| achievementEachDeliveryPoint | ^\\.achievement\\.[0-9a-z_]{1,12}$ | sources*、targets*: string[] |
| achievementFerryData | ^\\.achievement\\.[0-9a-z_]{1,12}$ | endpointA?/endpointB?: token/null、achievementName*、ferryType?: 'ferry'|'train'/null |
| achievementDeliveryPointCity | ^(\\.[0-9a-z_]{1,12}){3,4}$ | role: 'source'|'target'、cityName*: token |
| achievementLimitData | ^\\.achievement\\.[0-9a-z_]{1,12}$ | achievementName* |

- 依据：sii-schemas.ts:140-408。
- 验收：T7#parses a rich ATS def tree（15+ 分支）、T7（achievements 相关断言）。

### REQ-PARSER-SCH-009 IconMat
- 行为：object，effect? 与 material? 均可选（至少一个由语义而非 schema 保证）：effect.ui.rfx = {texture:{texture:{source}}}；effect.ui.sdf.rfx 额外要求 aux = 5x4 number 矩阵；material.ui.texture 为 string。
- 依据：sii-schemas.ts:410-447。
- 验收：T19#parses icon mat files with SDF data、T16#parses mat files。

### REQ-PARSER-SCH-010 LocalizationSii
- 行为：localizationDb['.localization'] 需为 object（key/val 均可选、默认 []），允许空对象（空 l10n 文件）。
- 依据：sii-schemas.ts:449-470。
- 验收：T05#wraps localization.sui...、T7（locale 空/非空两分支）。

### REQ-PARSER-SCH-011 FerrySii
- 行为：ferryData：patternRecord(/^ferry\\.[0-9a-z_]{1,12}$/)，值 { ferryName*: string、ferryNameLocalized?: localeToken/null }。
- 依据：sii-schemas.ts:472-490。
- 验收：T7（ferry 用例）。

### REQ-PARSER-SCH-012 CompanySii
- 行为：companyPermanent：patternRecord(/^company\\.permanent\\.[0-9a-z_]{1,12}$/)，值 { name*: string }。
- 依据：sii-schemas.ts:492-499。
- 验收：T7。

### REQ-PARSER-SCH-013 CountrySii
- 行为：countryData?：patternRecord(/^country\\.data\\.[0-9a-z_]{1,12}$/)；值必填：name(string)、nameLocalized(localeToken=/^@@.+@@$/)、countryCode(string)、countryId(integer)、pos(固定 3 number)、fuelPrice(number)、timeZone(integer)、timeZoneName(localeToken)；可选：secondaryTimeZoneArea? (number[4] 数组)、secondaryTimeZone? (integer 数组)。
- 依据：sii-schemas.ts:501-554。
- 验收：T7（california + nevada 两变体）。

### REQ-PARSER-SCH-014 CitySii
- 行为：cityData?：patternRecord(/^city\\.[0-9a-z_]{1,12}$/)；必填：cityName(string)、cityNameLocalized(localeToken)、country(token)；可选：population(integer, nullable)。
- 依据：sii-schemas.ts:556-583。
- 验收：T7（population 有/无两分支）。

### REQ-PARSER-SCH-015 MileageTargetsSii
- 行为：mileageTarget：patternRecord(/^mileage\\.[0-9a-z_]{1,12}$/)；必填：editorName、defaultName、names（anyOf: 整数常量 0 | string[]）、distanceOffset(number)、position（anyOf: [number,number,number] | [null,null,null]）、searchRadius(number)；可选：nodeUid（bigint, nullable）。
- 依据：sii-schemas.ts:585-630。
- 验收：T7（position 全有/nodeUid/no-info 三变体、names 0 与数组）、T19（真实 SII 片段）。

### REQ-PARSER-SCH-016 ViewpointsSii
- 行为：photoAlbumItem 与 photoAlbumGroup 均为 patternRecord(/^album\\.(viewpoints|landmarks)\\.[0-9a-z_]{1,12}$/)；item 值：name(localeToken)、dlcId(token)、objectsUid(bigint[]，至少 1)；group 值：name(localeToken)、items(string[]，至少 1)。二者均必填（object() 默认 required）。
- 依据：sii-schemas.ts:632-665。
- 验收：T7（viewpoints/landmarks 两文件）。

### REQ-PARSER-SCH-017 FerryConnectionSii
- 行为：ferryConnection：patternRecord(/^conn(\\.[0-9a-z_]{1,12}){2}$/)；必填：price、time、distance（number）；可选：connectionPositions?、connectionDirections?（固定 3 number 数组的数组，nullable）。
- 依据：sii-schemas.ts:667-692。
- 验收：T7（connection 匹配/长度不一致/positions 缺失等分支）。

### REQ-PARSER-SCH-018 PrefabSii / ModelSii / SignSii / RoadLookSii
- 行为：
  - prefabModel?：patternRecord(/^prefab\\.([0-9a-z_]{1,12})$/)，必填 prefabDesc(string)、modelDesc(string)，可选 semaphoreProfile?(token[]/null)；
  - modelDef?：patternRecord(/^model\\.[0-9a-z_]{1,12}$/)，全部可选：modelDesc?(string/null)、vegetationModel?(string/null)；
  - signModel?：patternRecord(/^sign\\.[0-9a-z_]{1,12}$/)，必填 modelDesc（/^[^.]+\\.pmd$/），可选 category?(string/null)、editable?('true'|'false'/null)；
  - roadLook?：patternRecord(/^road\\.[0-9a-z_]{1,12}$/)，必填 name；可选 lanesLeft/lanesRight(string[])、roadSizeLeft/roadSizeRight/roadOffset/centerLineLeftOffset/centerLineRightOffset/shoulderSpaceLeft/shoulderSpaceRight(number)、laneOffsetsLeft/laneOffsetsRight(number[2][])，均 nullable。
- 依据：sii-schemas.ts:694-784。
- 验收：T7（world 四类文件各自的空/非空分支）。

### REQ-PARSER-SCH-019 SpeedLimitSii
- 行为：countrySpeedLimit['.speed_limit.truck'] 必填：laneSpeedClass（enum 'local_road'|'divided_road'|'freeway'|'expressway'|'motorway'|'slow_road'，minItems 3）、limit/urbanLimit/maxLimit（number[]，至少 1）。
- 依据：sii-schemas.ts:786-827。
- 验收：T7（speed limits 正常/长度不匹配 padding）。

### REQ-PARSER-SCH-020 CityCompanySii / CargoDefSii / CargoDataSii
- 行为：
  - companyDef：patternRecord(/^\\.[0-9a-z_]{1,12}$/)，值 { city*: token }；
  - cargoDef：patternRecord(/^\\.[0-9a-z_]{1,12}$/)，值 { cargo*: /^cargo\\.[0-9a-z_]{1,12}$/ }；
  - cargoData：patternRecord(/^cargo\\.[0-9a-z_]{1,12}$/)，必填 name(string)、volume、mass、unitRewardPerKm(number)、bodyTypes(string[])；可选 fragility?(number)、overweight?('true'|'false')、valuable?('true'|'false')、group?(string[])、unitLoadTime?(number)，均可 null。
- 依据：sii-schemas.ts:829-882。
- 验收：T7（editor/in/out/cargo 用例）。

### REQ-PARSER-SCH-021 校验失败行为
- 行为：schema 不匹配时按 REQ-PARSER-JSON-012 第 6 步记录并抛错；校验是逐文件的（每个 convertSiiToJson 调用都 ajv.compile(schema)，无缓存——性能注意点见 CLEANUP-007）。
- 依据：convert-sii-to-json.ts:64-74。
- 验收：T05#throws when the parsed json does not match the schema。

## 6. REQ-PARSER-BIN — 二进制模型/预制件/图标解析

### REQ-PARSER-BIN-001 PMG 头部布局（72 字节，小端）
| # | 字段 | 类型/字节 | 语义 |
|---|---|---|---|
| 1 | version | uint8=1 | 必须 21 |
| 2 | magic | String(3)=3 | 必须 'gmP' |
| 3 | numPieces | uint32=4 | 未使用 |
| 4 | numParts | uint32=4 | 未使用 |
| 5 | numBones | uint32=4 | 未使用 |
| 6 | weightWidth | uint32=4 | 未使用 |
| 7 | numLocators | uint32=4 | 未使用 |
| 8 | skeletonHash | uint64=8 | 未使用 |
| 9 | bboxCenter | float3=12 | x/y/z 包围盒中心 |
| 10 | bboxDiagonal | float32=4 | 未使用 |
| 11 | bboxStart | float3=12 | 包围盒最小角 |
| 12 | bboxEnd | float3=12 | 包围盒最大角 |

- 依据：model-pmg-parser.ts:7-21。
- 验收：T09（合法样例、版本错、签名错）。

### REQ-PARSER-BIN-002 PMG→ModelDescription 转换与错误
- 行为：读取 version：!=21 → logger.error('unknown .pmg file version', version) 后抛 Error（空消息）。解析头部后 magic !== 'gmP' → logger.error('unexpected pmg signature', magic) 后抛错。输出：center = {x: bboxCenter[0], y: bboxCenter[2]}；start = {x: bboxStart[0], y: bboxStart[2]}；end = {x: bboxEnd[0], y: bboxEnd[2]}；height = bboxEnd[1] - bboxStart[1]。不读取尾部其余数据。
- 依据：model-pmg-parser.ts:23-45。
- 验收：T09#extracts the x/z bounding box and height、T09#rejects unknown versions、T09#rejects files with an unexpected signature。

### REQ-PARSER-BIN-003 PPD 版本与入口
- 行为：parsePrefabPpd(buffer)：先读 u32 version（little-endian，偏移 0）；!=25 → logger.error('unknown .ppd file version', version) 后抛 Error（空消息）。随后按 Prefab 结构从偏移 0 开始解码。
- 依据：prefab-ppd-parser.ts:283-289。
- 验收：T10#rejects unknown prefab versions。

### REQ-PARSER-BIN-004 PPD Prefab 结构（头部 + 指针表）
- 行为：头部按序：version u32；11 个计数 u32：numNodes、numNavCurves、numSigns、numSemaphores、numSpawnPoints、numTerrainPoints、numTerrainPointVariants、numMapPoints、numTriggerPoints、numIntersections、numNavNodes；随后 12 个指针 u32：nodes、navCurves、signs、semaphores、spawnPoints、terrainPointPositions、terrainPointNormals、terrainPointVariants、mapPoints、triggerPoints、intersections、navNodes。
- 指针语义：值为相对结构起点（根结构起点=0 即文件偏移）的绝对偏移；值 0 表示 NULL（restructure Pointer 语义），parser 未做 NULL 防护（对 NULL 数组调用 .map 会抛 TypeError）。数组长度来自上表计数（函数/字符串长度字段）；terrainPointPositions/terrainPointNormals 都使用 numTerrainPoints。
- 依据：prefab-ppd-parser.ts:14-226。
- 验收：T10（builder 按此布局；T10#handles empty prefabs 的合成数据给非 0 偏移）。

### REQ-PARSER-BIN-005 PPD nodes 结构（104 字节）
| # | 字段 | 类型/字节 |
|---|---|---|
| 1 | terrainPointIndex | uint32=4 |
| 2 | terrainPointCount | uint32=4 |
| 3 | variantIndex | uint32=4 |
| 4 | variantCount | uint32=4 |
| 5 | pos | float3=12 |
| 6 | rot | float3=12 |
| 7 | inputLanes | int32[8]=32 |
| 8 | outputLanes | int32[8]=32 |

- 依据：prefab-ppd-parser.ts:32-43。
- 验收：T10#parses a fully populated v25 prefab。

### REQ-PARSER-BIN-006 PPD navCurves 结构（132 字节）
| # | 字段 | 类型/字节 |
|---|---|---|
| 1 | token | token64=8 |
| 2 | flags | uint32=4 |
| 3 | leadsToNodes | {endNode u8, endLane u8, startNode u8, startLane u8}=4 |
| 4 | startPos | float3=12 |
| 5 | endPos | float3=12 |
| 6 | startRot | float4=16 |
| 7 | endRot | float4=16 |
| 8 | length | float32=4 |
| 9 | nextLines | int32[4]=16 |
| 10 | prevLines | int32[4]=16 |
| 11 | countNext | uint32=4 |
| 12 | countPrev | uint32=4 |
| 13 | semaphoreId | int32=4 |
| 14 | trafficRule | token64=8 |
| 15 | navNodeIndex | uint32=4 |

- 依据：prefab-ppd-parser.ts:45-74。
- 验收：T10（两条 navCurve 覆盖 semaphoreId -1/非 -1、trafficRule 空/非空）。

### REQ-PARSER-BIN-007 PPD signs / semaphores / spawnPoints 结构
- signs（52B）：name token8、pos float3、rot float4、model token8、part token8（prefab-ppd-parser.ts:75-87）。
- semaphores（84B）：pos float3、rot float4、type u32、id u32、intervals float4、cycle float32、profile token64、unknown1 u32（保留）、unknown2 u32[4]（保留）（:88-104）。
- spawnPoints（36B）：pos float3、rot float4、type u32、unknown u32（保留；v24 新增）（:105-117）。
- 验收：T10。

### REQ-PARSER-BIN-008 PPD 地形 / 触发点 / 交叉口 / navNodes 结构
- terrainPointPositions/terrainPointNormals：float3 × numTerrainPoints（:118-125）。
- terrainPointVariants：{attach0 u32, attach1 u32} × numTerrainPointVariants（:126-135）。
- mapPoints（48B）：visualFlags{extValue u8 保留、sizeAndOffset u8、paint u8 位域[roadOver,light,dark,green,noOutline,noArrow]、unknown u8 保留}、navFlags{navNode u8 位域[node0..node6,nodeCustom]、control u8 位域[isStart,isBase,isExit]、unknown u16 保留}、pos float3、neighbors int32[6]、neighborCount u32（:136-173）。
- triggerPoints（48B）：id u32、action token64、range float32、resetDelay float32、resetDistance float32、flags u32、pos float3、neighbors int32[2]（:174-189）。
- intersections（16B）：curveId u32、pos float32、radius float32、flags u32（:190-201）。
- navNodes（188B）：type Enum(u8: 0='physical',1='ai')、index u16、connectionCount u8、connections[8]{targetNode u16、length float32、curveIndicesCount u8、curveIndices u16[8]}（注意固定 8 条，与官方文档的 4 不同）（:202-225）。
- 验收：T10（builder 每段均写入）。

### REQ-PARSER-BIN-009 PPD→PrefabDescription：nodes
- 行为：对每个 node：rotation = atan2(rot[2], rot[0])（弧度，注意用 rot 的 z/x 分量、不做角度翻转）；输出 {x: pos[0], y: pos[2], z: pos[1], rotation, rotationDir: rot（原 float3）, inputLanes: inputLanes 过滤 != -1, outputLanes: outputLanes 过滤 != -1}。
- 依据：prefab-ppd-parser.ts:309-325。
- 验收：T10#parses a fully populated v25 prefab（inputLanes [1,2,0,3]）。

### REQ-PARSER-BIN-010 PPD→spawnPoints / triggerPoints
- 行为：spawnPoint → {type: 原 type（SpawnPointType 数字）, x: pos[0], y: pos[2]}；triggerPoint → {x: pos[0], y: pos[2], action: token}。
- 依据：prefab-ppd-parser.ts:326-332,401-408。
- 验收：T10。

### REQ-PARSER-BIN-011 PPD→mapPoints：polygon 判定与 color/roadOver
- 行为：对每个 mapPoint：baseProperties = {x: pos[0], y: pos[2], z: pos[1], neighbors: neighbors.slice(0, neighborCount)}。
  - isPolygon = (visualFlags.sizeAndOffset & 0x0f) === 13（低半字节）；
  - polygon 分支：assert(!seenDummy)；color 初始 MapAreaColor.Road(0)；若 paint.light → Light(1)；否则若 paint.dark → Dark(2)；否则若 paint.green → Green(3)；输出 {...base, type:'polygon', color, roadOver: !!paint.roadOver}。
- 依据：prefab-ppd-parser.ts:333-360。
- 验收：T10（4 个 polygon：roadOver / light / dark / green）。

### REQ-PARSER-BIN-012 PPD→mapPoints：road lanes 与 offset 表
- 行为（非 polygon、且未被当作 dummy 丢弃时）：assert(!seenDummy)；初始 lanesLeft=0、lanesRight=1；roadSize = sizeAndOffset & 0x0f，查表：

| roadSize | lanesLeft | lanesRight |
|---|---|---|
| 0 | 0 | 1 |
| 1 | 1 | 1 |
| 2 | 2 | 2 |
| 3 | 3 | 3 |
| 4 | 4 | 4 |
| 5 | 2 | 2 |
| 6 | 3 | 3 |
| 7 | 4 | 4 |
| 8 | 0 | 3 |
| 14 | 'auto' | 'auto' |

- 不在表内 → logger.warn('unknown road size', roadSize)（保持默认 0/1）。
- offset：roadOffset = (sizeAndOffset & 0xf0) >> 4，查表 {0:0,1:1,2:2,3:5,4:10,5:15,6:20,7:25}；不在表内 → logger.warn('unknown road size', roadSize)（注意日志变量用错，见 CLEANUP-001）；保持 0。
- 若 lanesLeft 与 lanesRight 均为 'auto'：无额外动作（注释：从 navFlags 读取/offset 置 auto 尚未实现）。
- 输出 {...base, type:'road', navFlags: control 位对象, navNode: navNode 位对象, lanesLeft, lanesRight, offset}。
- 依据：prefab-ppd-parser.ts:228-281,361-398。
- 验收：T10（已知/未知 size、已知/未知 offset、auto）。

### REQ-PARSER-BIN-013 dummy base road 丢弃规则
- 行为：skipBaseRoads = mapPoints.length > nodes.length + 1。按数组顺序处理 mapPoints：
  - polygon 项正常输出（遇到 dummy 之后仍出现 polygon 会触发 assert 失败）；
  - 若 skipBaseRoads 且（非 polygon 项的）navFlags.control.isBase 为 true → 标记 seenDummy=true 并丢弃该项（不输出、不占索引）；
  - 非 dummy 的 road 项若 seenDummy 已为 true → assert(!seenDummy) 失败（说明数据不合约）；
  - 最终过滤 undefined（丢弃项消失，数组索引压缩）。
- 依据：prefab-ppd-parser.ts:292,306-308,344-346,361-366,400。
- 验收：T10#trims dummy base road points that follow map areas。

### REQ-PARSER-BIN-014 PPD→navCurves
- 行为：每条 navCurve 输出 {navNodeIndex, start: getXYZR(startPos, startRot), end: getXYZR(endPos, endRot), nextLines: nextLines.slice(0,countNext), prevLines: prevLines.slice(0,countPrev), semaphoreId: semaphoreId === -1 ? undefined : semaphoreId, trafficRule: trafficRule === '' ? undefined : trafficRule}。
- getXYZR(pos, rotQuat) = {x: pos[0], y: pos[2], z: pos[1], rotation: normalizeRadians(atan2(-rotQuat[1], rotQuat[0]) * 2 - PI/2), rotationQuat: rotQuat}；normalizeRadians 返回 (-PI, PI]（base/geom.ts:215-220）。
- 依据：prefab-ppd-parser.ts:410-433,471-481。
- 验收：T10（semaphoreId -1/5、trafficRule ''/'speed'、next/prev 截断）。

### REQ-PARSER-BIN-015 PPD→navNodes
- 行为：每个 navNode → {type: 'physical'|'ai', endIndex: index, connections: connections.slice(0, connectionCount).map(c => ({targetNavNodeIndex: c.targetNode, curveIndices: c.curveIndices.slice(0, c.curveIndicesCount)}))}。
- 依据：prefab-ppd-parser.ts:434-449。
- 验收：T10（physical/ai、连接截断）。

### REQ-PARSER-BIN-016 PPD→signs / semaphores
- 行为：signs → {...getXYZR(pos, rot), model, part}；semaphores → {...getXYZR(pos, rot), type, intervals（float4 数组）, cycle, profile}。
- 依据：prefab-ppd-parser.ts:450-467。
- 验收：T10。

### REQ-PARSER-BIN-017 DDS 解析：基本校验
- 行为：parseDds(buffer, sdfData?)：
  - 前 4 字节必须为 ASCII 'DDS '，否则 logger.error("doesn't look like a .dds file") 并抛 Error；
  - DdsHeader 从 buffer[4..128) 解析，header.size 必须 124，否则 logger.error('invalid .dds file length', size) 并抛 Error；
  - 像素数据 = buffer[128..]；
  - 输出 = PNG.sync.write(PNG)；PNG 宽高来自 header.width/height，RGBA 8-bit。
- 依据：dds-parser.ts:35-54。
- 验收：T06#rejects files without the DDS magic、T06#rejects headers with an invalid size。

### REQ-PARSER-BIN-018 DDS DdsHeader 字段表（124 字节）
| # | 字段 | 类型/字节 | 说明 |
|---|---|---|---|
| 1 | size | uint32=4 | 必须 124 |
| 2 | flags | uint32=4 | 忽略 |
| 3 | height | uint32=4 | 像素高 |
| 4 | width | uint32=4 | 像素宽 |
| 5 | pitchOrLinearSize | uint32=4 | 忽略 |
| 6 | depth | uint32=4 | 忽略 |
| 7 | mipMapCount | uint32=4 | 忽略 |
| 8 | reserved1 | uint32[11]=44 | 忽略 |
| 9 | ddsPixelFormat | struct=32 | size u32、flags u32、fourCc String(4)、rgbBitCount u32、rBitMask u32、gBitMask u32、bBitMask u32、aBitMask u32 |
| 10 | caps | uint32=4 | 忽略 |
| 11 | caps2 | uint32=4 | 忽略 |
| 12 | caps3 | uint32=4 | 忽略 |
| 13 | caps4 | uint32=4 | 忽略 |
| 14 | reserved2 | uint32=4 | 忽略 |

- 依据：dds-parser.ts:8-33。
- 验收：T06（DdsHeader.toBuffer 合成）。

### REQ-PARSER-BIN-019 DDS 未压缩 BGRA 路径（fourCc = 4 个 NUL）
- 行为：像素数据按 BGRA 每 4 字节处理：交换 B 与 R（data[i] 与 data[i+2]），其余不动；若提供 sdfData（来自 .mat 的 aux 5x4 数字）则先做 SDF 平滑（BIN-020）再写 PNG；输出 RGBA PNG。
- 依据：dds-parser.ts:56-96。
- 验收：T06#decodes uncompressed BGRA data, swapping R and B channels、T06#smoothes SDF data when it is provided。

### REQ-PARSER-BIN-020 SDF 平滑算法（精确公式）
- 行为：sdfData 为 5 行 × 4 列数字；忽略第 0 行，取 rColor=sdfData[1]、gColor=sdfData[2]、bColor=sdfData[3]、aColor=sdfData[4]。
  - smoothness = 0.1；
  - clamp(v,min,max) = max(min, min(v,max))；
  - smoothstep(edge0,edge1,x)：x = clamp((x-edge0)/(edge1-edge0),0,1)；返回 x*x*(3-2x)；
  - calcColor(dist, rgba) = rgba.map(c => smoothstep(0.4, 0.6, dist/255) * 255 * clamp(Math.pow(c, 1/2.2), 0, 1))；
  - 每个像素的 r,g,b,a 分别 calcColor(r→rColor, g→gColor, b→bColor, a→aColor)，输出通道 = clamp(该通道四个分量之和, 0, 255)。
- 依据：dds-parser.ts:63-95,106-113。
- 验收：T06#smoothes SDF data when it is provided（仅断言 PNG 头；精确数值见缺口 G-06）。

### REQ-PARSER-BIN-021 DDS DXT5 路径
- 行为：fourCc === 'DXT5' → dxtn.decompressDXT5(width, height, pixelData) 得 RGBA 数据写 PNG；其余 fourCc → logger.error('unsupported pixel format', fourCc) 并抛 Error。
- 依据：dds-parser.ts:97-102。
- 验收：T06#decompresses DXT5 data、T06#rejects unsupported pixel formats。

### REQ-PARSER-BIN-022 图标 .mat 扫描管线（parseIconMatFiles）
- 行为：三组目录扫描，生成 key→tobj 路径与 key→sdf aux：
  1. material/ui/map/road：过滤 f.startsWith('road_') && f.endsWith('.mat')；key = f.replaceAll(/^road_|\.mat$/g, '')；
  2. material/ui/company/small：默认过滤 f.endsWith('.mat')；key = f 去掉 .mat；
  3. material/ui/map：只取硬编码集合 otherMatFiles（16 个 .mat：viewpoint、photo_sight_captured、parking_ico、gas_ico、service_ico、weigh_station_ico、dealer_ico、garage_large_ico、recruitment_ico、city_names_ico、companies_ico、road_numbers_ico、map0、map1、map2、map3）。
  每个匹配文件：convertSiiToJson(dir + '/' + f, entries, IconMatSchema)。规则：
  - 解析结果空对象 {} → 跳过；
  - key 匹配 /^map[0-3]$/ → 改名为 map 前缀 + '-' + key（usa-/europe- 前缀）；
  - 有 effect：取 effect['ui.rfx'] ?? effect['ui.sdf.rfx']（都无则 assertExists 抛错）；tobjPaths.set(key, dir + '/' + rfx.texture.texture.source)；有 sdf.rfx 则 sdfAuxData.set(key, aux)；
  - 否则有 material：tobjPaths.set(key, dir + '/' + material.ui.texture)；
  - 否则 logger.warn('unknown format for <dir>/<f>')（不产出 icon）。
- 依据：map-files-parser.ts:339-415。
- 验收：T8#parses icons-only mode、T8#parses a full ATS map in all mode。

### REQ-PARSER-BIN-023 图标 PNG 生成与 map 拼接
- 行为：对每个 key→tobjPath：entries.files.get(tobjPath) 缺失 → logger.warn('could not find', tobjPath) 跳过；存在则 pngs.set(key, parseDds(tobj.read(), sdfAuxData.get(key)))。
  拼接 4 张地图小图：读取 key 为 map 前缀 + '-map0'..'-map3' 的 PNG；assert 每张 width===height 且 width===第一张 width（否则 assert 失败抛错）；新建宽高各 2 倍 PNG；bitblt：map0→(0,0)、map1→(0,size)、map2→(size,0)、map3→(size,size)；若 pngs 已存在 key 为 map 前缀 + '-map4k' → 抛 Error('an icon with name <map>-map4k already exists')；否则 pngs.set(该 key, PNG.sync.write(stitched))。返回 Map<string, Buffer(PNG)>。
- 依据：map-files-parser.ts:417-453。
- 验收：T8#parses icons-only mode、T8#throws when a material icon collides with the stitched map4k png、T8#throws when map pngs are not square。

### REQ-PARSER-BIN-024 图标输出文件
- 行为：mode=all/icons 时，index 把 icons map 中每个 key 写为 <outputDir>/icons/<key>.png；icons 目录缺失时创建（父目录已存在）。key 集合 = 扫描产量（含 map0-3 的 map 前缀 + '-mapN' 与 '-map4k'）。
- 依据：index.ts:141-152。
- 验收：T20、T23。

### REQ-PARSER-BIN-025 图标目录缺失语义
- 行为：三组图标目录必须存在于归档中，否则 Preconditions.checkExists 抛错（缺任一 → icons/all 模式失败）；被扫描目录中的非 .mat / 不在过滤集合的文件忽略。
- 依据：map-files-parser.ts:345-353。
- 验收：T8（正常场景提供全部目录）；缺失路径无 P1 测试（缺口 G-07）。

## 7. REQ-PARSER-DEF — def 数据解析（.sii/.sui）

### REQ-PARSER-DEF-001 入口与必需目录
- 行为：parseDefFiles(entries, application) 开始 logger.log('parsing', application, 'def, prefab .ppd, and model .pmg files...')；必须先存在以下目录，否则 Preconditions.checkExists 抛错（空消息）：def、def/company、def/world、def/photo_album。def 目录的 files 驱动 4 个主循环；后三个目录结构见 DEF-010/013/022/026。
- 依据：def-parser.ts:72-79,189-191,224-226,277-279。
- 验收：T7#throws when required def directories are missing、T7#parses a rich ATS def tree。

### REQ-PARSER-DEF-002 def 主循环过滤
- 行为：遍历 def.files（顺序 = 目录 listing 顺序）。仅当文件名匹配 /^(city|country|company|cargo|ferry)\./ 且以 .sii 结尾才处理；其余 continue。含 xmas2023 或 mod_halloween_2025_event 的文件跳过（季节活动数据）。
- 依据：def-parser.ts:111-120。
- 验收：T7#parses a rich ATS def tree（readme.txt/citynosuffix/city.nosuffix/xmas/halloween 均被跳过）。

### REQ-PARSER-DEF-003 def 文件 dlc guard 规则
- 行为：从文件名提取 /dlc_[^.]+/ 作为 dlc 名（无匹配则为 ''，guard=0）。否则按 application 查表：ats → AtsScsSourceToDlcGuard[dlc + '.scs']；eut2 → Ets2ScsSourceToDlcGuard[dlc + '.scs']。查不到 → logger.warn('unknown dlc guard for <dlc> (<f>); falling back to 0') 且 guard=0。guard 附加到该文件产出的 city/company/cargo/ferry 记录（country 不加）。
- ATS 表（constants.ts:211-232）：'base_map.scs':0, dlc_nevada:1, dlc_arizona:2, dlc_co:13, dlc_id:9, dlc_nm:3, dlc_or:4, dlc_tx:20, dlc_ut:7, dlc_wa:5, dlc_ks:29, dlc_mt:22, dlc_ok:25, dlc_wy:16, dlc_ne:32, dlc_ar:36, dlc_mo:39, dlc_ia:44, dlc_la:47, dlc_il:50。
- ETS2 表（constants.ts:331-350）：'base_map.scs':0, dlc_east:1, dlc_north:2, dlc_fr:3, dlc_it:4, dlc_balt:6, dlc_balkan_e:9, dlc_iberia:11, dlc_balkan_w:16, dlc_greece:20, dlc_polar:23, dlc_feldbinder:19, dlc_krone:15, dlc_grece:20（alias）, dlc_polar_circle:23（alias）。
- 依据：def-parser.ts:121-131；constants.ts:211-232,331-350。
- 验收：T7（dlc_arizona 已知、dlc_unknown 未知告警）、T8#parses a European map through the ETS2 dlc guard table。

### REQ-PARSER-DEF-004 include 文件读取与错误
- 行为：parseIncludeOnlySii('def/<f>', entries)：entries.files.get 缺失 → Preconditions 抛错；parseSii(内容) 失败（lex 或 parse 错误）→ logger.error('error parsing', siiPath) 并抛 Error（空消息）；成功则 includeDirectiveCollector.collect(cst, 'def')：相对路径 → 'def/' + 原文；以 / 开头 → 去掉开头 /。
- 依据：def-parser.ts:349-359。
- 验收：T7#throws when an @include root file is missing or unparseable。

### REQ-PARSER-DEF-005 include 目标分发
- 行为：对 includePaths 中每个 path，按源文件名前缀分发：city.→City；country.→Country；company.→Company；cargo.→Cargo；ferry.→Ferry；其他（正则与 startsWith 双重判断导致正常输入不可达）→ 抛 Error()。每个目标文件均通过 convertSiiToJson 读取+schema 校验。
- 依据：def-parser.ts:133-181。
- 验收：T7#parses a rich ATS def tree；T7#throws when a def file matches the regex but no include-type prefix（强制分支）。

### REQ-PARSER-DEF-006 city 记录转换
- 行为：CitySiiSchema 成功后 processCityJson：无 cityData → undefined（跳过）；有则 Object.entries 必须恰好 1 条，否则抛 Error()。输出 {token: key.split('.')[1], name: cityName, nameLocalized: cityNameLocalized, countryToken: country（原始引用字符串）, population: population ?? 0}；Set 到 cities Map 时附 dlcGuard。
- 依据：def-parser.ts:133-137,361-377。
- 验收：T7（city a/b、population 缺省、multi-entry 抛错）。

### REQ-PARSER-DEF-007 country 记录转换
- 行为：CountrySiiSchema 成功后 processCountryJson：无 countryData → undefined；entries 必须恰好 1 条否则抛错。输出 {token: key.split('.')[2], name, nameLocalized, id: countryId, x: pos[0], y: pos[2], code: countryCode, fuelPrice, timeZone, timeZoneName, secondaryTimeZones}，其中 secondaryTimeZones = secondaryTimeZoneArea?.map((area, i) => { const [minX, maxX, minY, maxY] = area; return { extent: [minX, minY, maxX, maxY], timeZone: secondaryTimeZone[i] }; }) ?? []（extent 顺序重排为 minX,minY,maxX,maxY）。
- 依据：def-parser.ts:137-153,379-408。
- 验收：T7（california 有 secondary zone、nevada 无 → []）。

### REQ-PARSER-DEF-008 country 限速（speed_limits.sii）
- 行为：对每个 country include 目标（.sui），额外读取 path.replace('.sui', '/speed_limits.sii')（SpeedLimitSiiSchema）。processSpeedLimitJson：
  - 取 countrySpeedLimit['.speed_limit.truck'] 的 laneSpeedClass/limit/maxLimit/urbanLimit；
  - 若三个数组任一长度 != laneSpeedClass.length → console.warn('speed limit array length mismatch (<n> classes; <a>/<b>/<c> values); padding')（直接 console.warn，不走 logger）；
  - at(array,index) = array[Math.min(index, array.length-1)]；
  - 结果 = laneSpeedClass.reduce：key = toLaneSpeedClass(className)（snake→camel：/(_[a-z0-9])/g 去下划线大写）；assert(isLaneSpeedClass(key))（合法集合 localRoad/dividedRoad/freeway/expressway/motorway/slowRoad）；值 {limit, maxLimit, urbanLimit}。
- 依据：def-parser.ts:142-148,410-443；constants.ts:534-543。
- 验收：T7（california 正常同长、nevada 长度不匹配 padding）。

### REQ-PARSER-DEF-009 company 记录转换
- 行为：CompanySiiSchema 成功后 processCompanyJson：取 companyPermanent 第一条；companyToken = key.split('.')[2]；editor 目录 def/company/<token>/editor（可能不存在）存在时逐文件 CityCompanySiiSchema → cityTokens.push(companyDef 各项的 city)；in/out 目录 def/company/<token>/in|out 存在时逐文件 CargoDefSiiSchema → cargoInTokens / cargoOutTokens push(cargoDef 各项的 cargo)。输出 {token, name, cityTokens, cargoInTokens, cargoOutTokens}；Set 时附 dlcGuard。
- 依据：def-parser.ts:154-161,445-496。
- 验收：T7（foo 有 editor/in/out；bar 无这些目录）。

### REQ-PARSER-DEF-010 def/company 子目录补全
- 行为：遍历 def/company 的 subdirectories（顺序 = 目录 listing）：若 companies 已有该 token 跳过；否则构造默认 {token, cityTokens: [], cargoInTokens: [], cargoOutTokens: [], dlcGuard: 0}；token 前缀 pt_trk_ → name='Peterbilt'；kw_trk_ → 'Kenworth'；ws_trk_ → 'Western Star'，并加入 companies；其他前缀 → logger.warn(token, 'has no company info')，不加入。
- 依据：def-parser.ts:189-222。
- 验收：T7（pt/kw/ws + unknown_co + foo 已存在跳过）。

### REQ-PARSER-DEF-011 cargo 记录转换
- 行为：CargoDataSiiSchema 成功后 processCargoJson：cargoData 第一条；token = key.split('.')[1]；输出 {...rawCargo, token, name: name.replaceAll('@','').replaceAll('_',' '), nameLocalized: name.startsWith('@@') ? name : undefined, fragility: fragility ?? 0, overweight: overweight==='true' ? true : undefined, valuable: valuable==='true' ? true : undefined, unitLoadTime: unitLoadTime ?? 0}；Set 时附 dlcGuard。
- 依据：def-parser.ts:162-169,498-512。
- 验收：T7（bottles、sand）。

### REQ-PARSER-DEF-012 ferry 记录与连接匹配
- 行为：FerrySiiSchema 成功后 processFerryJson：token = key.split('.')[1]；必须存在 def/ferry/connection 目录；扫描其全部文件：每文件提取 dlc guard（dlc=='' → 0；否则 AtsScsSourceToDlcGuard[dlc+'.scs'] ?? Ets2ScsSourceToDlcGuard[dlc+'.scs']，与 application 无关；null → warn + 0）→ convertSiiToJson(FerryConnectionSiiSchema) → 取 ferryConnection 第一 key（形如 conn.<start>.<end>）→ start !== 当前 token 则 continue；positions/directions 长度不一致 → logger.warn('position/directions mismatch for <f>. skipping.') 并 continue；intermediatePoints = 逐点 {x: positions[i][0]/256, y: positions[i][2]/256, rotation: atan2(directions[i][2], directions[i][0])}；连接 {token: end, price, time, distance, intermediatePoints, dlcGuard}。输出 ferry {token, name: ferryName, nameLocalized: ferryNameLocalized, connections}；Set 时附 dlcGuard。
- 依据：def-parser.ts:170-177,514-589。
- 验收：T7（匹配、start 不匹配跳过、长度不一致告警跳过、已知/未知 dlc）。

### REQ-PARSER-DEF-013 def/world 主循环
- 行为：遍历 def/world.files：仅 /^(prefab|road_look|sign|model)\./ 且 .sii 结尾；按前缀分发 prefab.→Prefab、model（startsWith 'model'）→Model、sign→Sign、road_look.→RoadLook；均无匹配（正常输入不可达）→ 抛 Error。
- 依据：def-parser.ts:224-261。
- 验收：T7、T7#throws when a def/world file matches the regex but no world-type prefix（强制）。

### REQ-PARSER-DEF-014 prefab def 解析
- 行为：PrefabSiiSchema；无 prefabModel → 空 Map。每项：token = key.split('.')[1]；path = prefabDesc.substring(1)。entries.files.get(path) 缺失 → logger.warn('could not find prefab file for <token>') 并跳过。parsePrefabPpd(read())；若结果 mapPoints 有 type='polygon'：pmgPath = path.replace(/(_spawn|_roof_trigger_rt|_rt|_trigger)?\.ppd$/, '.pmg')，pmg 缺失 → logger.warn('could not find pmg file <pmgPath> for <token> (<path>)')（仅日志）。prefabs.set(token, {path, ...ppd})。
- 依据：def-parser.ts:237-239,591-643。
- 验收：T7（p1 polygon+pmg、p2 非 polygon、p3 ppd 缺失、p4 polygon 但 pmg 缺失）。

### REQ-PARSER-DEF-015 model def 解析
- 行为：ModelSiiSchema；无 modelDef → 空结果。vegetation = vegetationModel != null 的 key 的 split('.')[1] 集合。modelTuples = [split('.')[1], modelDesc?.substring(1)]。逐项：path 为 null 跳过；不以 .pmd 结尾跳过；building 判定 = /^model2?\/building\// 命中 或（前者不中时）/^model2?\/panorama\/.*building/ 命中，否则跳过；pmgPath = replace(/\.pmd$/, '.pmg')，缺失 → logger.warn('could not find pmg file <pmgPath> for <token>') 跳过；parseModelPmg → buildings.set(token, {path, ...pmg})。返回 {buildings, vegetation}。
- 依据：def-parser.ts:240-247,673-726。
- 验收：T7（v1 building、v2 pmg 缺失、v3 panorama、v4 无 modelDesc、v5 仅 vegetation、v6 非 building、v7 非 .pmd）。

### REQ-PARSER-DEF-016 sign def 解析
- 行为：SignSiiSchema；无 signModel → 空 Map。每项：token = key.split('.')[1]；name = modelDesc.split('/').at(-1).slice(0,-4).replaceAll('_',' ')；输出 {name, modelDesc, category: category ?? '', editable: editable === 'true'}。
- 依据：def-parser.ts:248-250,645-671。
- 验收：T7（category/editable 有/无）。

### REQ-PARSER-DEF-017 road look def 解析
- 行为：RoadLookSiiSchema；无 roadLook → 空 Map。每项：token = key.split('.')[1]；解构 name、lanesLeft=[]、lanesRight=[]、laneOffsetsLeft=[]、laneOffsetsRight=[]、shoulderSpaceLeft/Right；offset = o.roadOffset；laneOffset=undefined；若 offset===0 且 lanesLeft.length>1 且 lanesRight.length>1：laneOffset = Math.max(0, ...laneOffsetsLeft.map(t => t[0]), ...laneOffsetsRight.map(t => t[0]))，offset = undefined。输出 {name, lanesLeft, lanesRight, offset, laneOffset, shoulderSpaceLeft, shoulderSpaceRight}。
- 依据：def-parser.ts:251-257,728-791。
- 验收：T7（r1→laneOffset；r2 保持 offset；r3 默认；r4 右空）。

### REQ-PARSER-DEF-018 achievements 文件收集
- 行为：遍历 def.files，匹配 /^achievements\.(\w+\.)?sii$/ 的文件全部解析（AchievementsSiiSchema）并合并到同一 Map（同名 achievement 后者覆盖）；其余跳过。
- 依据：def-parser.ts:302-309。
- 验收：T7（两个 achievements 文件合并）。

### REQ-PARSER-DEF-019 achievements: visitCityData
- 行为：存在 achievementVisitCityData 时：每值 → {type:'visitCityData', cities: cities ?? [], countryName}。
- 依据：def-parser.ts:801-809。
- 验收：T7（cities-only / countryName-only）。

### REQ-PARSER-DEF-020 achievements: deliveryLogData
- 行为：locations = [...sourceCities.map(city=>({type:'city',city})), ...targetCities.map(...), ...sourceCompanies.map(s=>{const [company, city]=s.split('.'); return {type:'company', company, city}})]；{type:'deliveryLogData', locations, cargos: cargos ?? []}。
- 依据：def-parser.ts:814-836。
- 验收：T7（del_log 三来源、del_log2 全缺省）。

### REQ-PARSER-DEF-021 achievements: delivery（company 来源）
- 行为：仅当 achievementDeliveryCompany 与 achievementDelivery 同时存在：deliveryCompanyKeys = Object.keys(...)。对每条 delivery：condition = a.condition.split('.')[1]；keys = deliveryCompanyKeys.filter(c => c.startsWith('.' + condition))；keys 为空 → logger.warn('ignoring delivery achievement (no matching companies)', achievementName, condition) + continue；每个 k：dc = achievementDeliveryCompany[k]；dc 不存在或 cityName/countryName 均为空 → continue；assert(!!cityName !== !!countryName)；company = {company: companyName, locationType: cityName ? 'city' : 'country', locationToken: assertExists(cityName ?? countryName)}；JSON.stringify 去重后 push；companies 空 → continue；否则 {type:'delivery', delivery:{type:'company', companies}}。
- 依据：def-parser.ts:841-897。
- 验收：T7（del1/del2/del3/del4/del5/去重）。

### REQ-PARSER-DEF-022 achievements: eachCompanyData
- 行为：每值 {sources,targets}；assert(!!sources !== !!targets)；companies = (sources ?? targets).map(s => { const [company, city] = s.split('.'); return {company, city}; })；{type:'eachCompanyData', role: targets ? 'target' : 'source', companies}。
- 依据：def-parser.ts:902-916。
- 验收：T7（sources-only / targets-only）。

### REQ-PARSER-DEF-023 achievements: triggerData / deliverCargoData / eachDeliveryPoint
- 行为：triggerData → {type:'triggerData', param: triggerParam, count: target}；deliverCargoData → {type:'deliverCargoData', role:'target', companies: targets.map(前两段 {company,city})}；eachDeliveryPoint → {type:'eachDeliveryPoint', sources, targets}。
- 依据：def-parser.ts:921-960。
- 验收：T7。

### REQ-PARSER-DEF-024 achievements: specialTransport
- 行为：若 achievementDelivery['.achievement.st_all_route'] 存在 → set(该条 achievementName, {type:'delivery', delivery:{type:'specialTransport'}})。执行顺序：company→eachCompany→trigger→deliverCargo→eachDeliveryPoint→specialTransport→ferry→deliveryPointCity→limit。
- 依据：def-parser.ts:962-970。
- 验收：T7。

### REQ-PARSER-DEF-025 achievements: ferryData
- 行为：ferryType == null → {type:'ferryData', ferryType:'all', endpointA: assertExists(endpointA), endpointB: assertExists(endpointB)}；否则 {type:'ferryData', ferryType}。
- 依据：def-parser.ts:975-990。
- 验收：T7（ferry1/ferry2）。

### REQ-PARSER-DEF-026 achievements: deliveryPointCity
- 行为：仅当 achievementDeliveryPointCity 与 achievementDelivery 同时存在：deliveryCityKeys；对每条 delivery：condition→keys filter；无 keys → logger.warn('ignoring delivery achievement (no matching cities)', achievementName) + continue；cities = keys.map(k => { dc = assertExists(...); return {cityToken: dc.cityName} })；若 achievements 已有同名 → logger.warn('ignoring delivery achievement (already exists)', achievementName)，否则 set delivery city。
- 依据：def-parser.ts:995-1035。
- 验收：T7（city1 新增、special_city 已存在）。

### REQ-PARSER-DEF-027 achievements: limitData
- 行为：每值 → {type:'limitData', achievementName}。
- 依据：def-parser.ts:1040-1047。
- 验收：T7。

### REQ-PARSER-DEF-028 特殊运输 routes
- 行为：仅当 def.files 包含 'oversize_offer_data.sii'：解析该文件（OversizeOfferSiiSchema）；遍历 def.files 中匹配 /^route\.(\w+\.)?sii$/ 的每个文件（实现忽略循环变量、每次都 convertSiiToJson('def/route.sii')）→ processRouteJson：routeKey = assertExists(key.split('.')[1])；cargoTokens = offers.filter(offer => offer.route === key).map(offer => offer.cargo.split('.')[1])；routes.set(routeKey, {...route, cargoTokens})。不含 oversize → logger.info('skipping parsing of special transport routes')，routes 空。
- 依据：def-parser.ts:311-329,1052-1068。
- 验收：T7（有/无 oversize 两分支）。

### REQ-PARSER-DEF-029 mileage targets
- 行为：固定读取 'def/sign/mileage_targets.sii'：每 key：token = assertExists(key.split('.')[1])；nameVariants = Array.isArray(names) ? names : []；distanceOffset 原样；若 position.every(v => v != null) → x = round(position[0]*100)/100、y = round(position[2]*100)/100；否则若 nodeUid != null → 保留 nodeUid；否则 logger.debug('skipping mileage target (no position, nor uid)', token) 跳过；searchRadius >= 0 时附加。
- 依据：def-parser.ts:268-275,1070-1104。
- 验收：T7（三类位置、searchRadius 正负）。

### REQ-PARSER-DEF-030 返回结构与 Map 组合
- 行为：返回 {achievements, routes, cities, countries, companies, cargoes, ferries, prefabs, roadLooks, models, signs, vegetation, mileageTargets, viewpoints}：achievements Map<name,Achievement>；routes Map<key,Route>；cities Map<token,Omit<City,x|y|areas|companies>>（值附 dlcGuard）；countries Map<token,Country>；companies Map<token,Company>；cargoes Map<token,Cargo>；ferries Map<token, Omit<Ferry,nodeUid|x|y|connections|train> & {connections}>；prefabs Map<token, PrefabDescription & {path}>；models Map<token, ModelDescription & {path}>；roadLooks Map<token, RoadLook>；signs Map<token, SignDescription>；vegetation Set<token>；mileageTargets Map<token,MileageTarget>；viewpoints Map<uid(bigint), l10nToken>。
- 依据：def-parser.ts:331-347。
- 验收：T7（丰富断言）。

### REQ-PARSER-DEF-031 日志行（观察性）
- 行为：parsed <n> cities / states/countries / companies / cargoes / ferry/train terminals / prefab defs / road looks / editable sign defs / building models / vegetation models / mileage targets / viewpoints and photo trophies / achievements / special transport routes。文本非契约。
- 依据：def-parser.ts:183-187,262-266,275,300,309,326,328。
- 验收：无断言（T7 覆盖执行路径）。

### REQ-PARSER-DEF-032 平台/应用差异
- 行为：无平台分支；application 仅影响 (a) def 主循环 dlc 表选择；(b) 日志首行；(c) map-files-parser 的 map 名推导。ferry 连接 dlc 查表顺序固定 Ats 优先于 Ets2。
- 依据：def-parser.ts:72-77,121-131,531-540。
- 验收：T7（ats/eut2）。

## 8. REQ-PARSER-SEC — sector（.base/.aux）二进制定位与解析

### REQ-PARSER-SEC-001 调用上下文
- 行为：parseSector(buffer, ignoreNodeUids) 只由 parseSectorFiles 对 map/<map>/ 下以 .base 或 .aux 结尾的文件调用；ignoreNodeUids 为该次 parseSectorFiles 内累积的 seenNodeUids 集合。
- 依据：map-files-parser.ts:198-217；sector-parser.ts:604-626。
- 验收：T14；T8（sector 文件与 skipped 处理）。

### REQ-PARSER-SEC-002 Sector 顶层结构
| # | 字段 | 类型/长度 | 语义 |
|---|---|---|---|
| 1 | version | uint32=4 | 文件版本，正常 907 |
| 2 | gameId | token64=8 | 未使用 |
| 3 | padding | Reserved(uint32)=4 | 忽略 |
| 4 | items | Array(ComplexItem) 前缀 uint32 | item 数 + 数据 |
| 5 | nodes | Array(SectorNode) 前缀 uint32 | node 数 + 数据 |
| 6 | visibleAreaChildUids | Array(uint64) 前缀 uint32 | 未使用 |

- 行为：解码后必须精确消费整个 buffer：str.pos !== buffer.length → logger.error('not enough bytes read; expected / actual', buffer.length, str.pos) 并抛 Error（空消息）。
- 依据：sector-parser.ts:593-626。
- 验收：T14#rejects buffers with trailing bytes、T14#parses empty sectors。

### REQ-PARSER-SEC-003 版本处理与告警去重
- 行为：version !== 907 时：若该版本未在模块级 Set 中，logger.warn('unknown .base file version', version) + logger.warn('errors may come up, and parse results may be inaccurate.') 并加入 Set；同版本后续调用不再告警。仍按当前布局继续解析。Set 跨调用持久。
- 依据：sector-parser.ts:602-615。
- 验收：T14#warns once for unknown versions but still parses。

### REQ-PARSER-SEC-004 item 版本标记与解析器选择
- 行为：每个 item 以 uint32 version（= ItemType 数字）开始，随后 53 字节 SimpleItem header，再按 version 选择 variant。解析使用 binary-parser adapter 的 VersionedStruct：只有 SimpleItemStruct 中已定义版本可解析；未知版本抛 Error('Met undefined tag value <n> at choice')（不静默跳过）。ItemType 映射见附录 A。
- 依据：sector-parser.ts:578-591；binary-parser-adapter.ts:215-257。
- 验收：T14#parses every handled item type, nodes, and compound children。

### REQ-PARSER-SEC-005 SimpleItem header（53 字节）
| # | 字段 | 类型/长度 | 使用 |
|---|---|---|---|
| 1 | uid | uint64=8 | 输出 item.uid |
| 2 | pos | float3=12 | 输出 item.x=pos[0], item.y=pos[2] |
| 3 | posR | float3=12 | 未使用 |
| 4 | rot | float3=12 | 未使用 |
| 5 | padding | Reserved(float32)=4 | 忽略 |
| 6 | flags | uint32=4 | hidden/secret/dlcGuard 等位域 |
| 7 | viewDistance | uint8=1 | 未使用 |

- 依据：sector-parser.ts:81-97,708-717。
- 验收：T14。

### REQ-PARSER-SEC-006 SectorNode（56 字节）
| # | 字段 | 类型/长度 |
|---|---|---|
| 1 | uid | uint64=8 |
| 2 | pos | int32[3]=12 |
| 3 | rot | float4=16 |
| 4 | backwardItemUid | uint64=8 |
| 5 | forwardItemUid | uint64=8 |
| 6 | flags | uint32=4 |

- 依据：sector-parser.ts:568-576。
- 验收：T14。

### REQ-PARSER-SEC-007 node 输出转换
- 行为：{uid, x: pos[0]/256, y: pos[2]/256, z: pos[1]/256, rotation: normalizeRadians(atan2(-rot[2], rot[0]) * 2 - PI/2), rotationQuat: rot, forwardItemUid, backwardItemUid, forwardCountryId: (flags & 0x0000ff00) >> 8, backwardCountryId: (flags & 0x00ff0000) >> 16}。位置单位米（定点 /256）；rotation 弧度 (-PI, PI]。
- 依据：sector-parser.ts:929-952；base/geom.ts:215-220。
- 验收：T14（x/y/z、country id）。

### REQ-PARSER-SEC-008 node 过滤与去重
- 行为：parseSector 内 nodes reduce：uid ∈ ignoreNodeUids → 跳过；parseSectorFiles 再以 seenNodeUids 去重（跨 sector；先出现者保留并加入 seen）。同一 uid 多 sector 出现只输出第一次。
- 依据：sector-parser.ts:666-671；map-files-parser.ts:218-224。
- 验收：T14#filters nodes whose uid is in ignoreNodeUids、T8（duplicate uid）。

### REQ-PARSER-SEC-009 item 通用输出（BaseItem）
- 行为：被第一个 switch 处理的 item 输出公共字段 {uid, type: item version 数字, x: header.pos[0], y: header.pos[2]}，再合并转换字段。Terrain/Building/Curve 不直接输出；Compound 与未知类型在第一个 switch 返回 undefined。
- 依据：sector-parser.ts:627-665,708-717。
- 验收：T14。

### REQ-PARSER-SEC-010 variant 字段表（全部已定义类型）
token=uint64 base-38 token（附录 B），uint64String=u64 长度+UTF-8，fixed[N]=无长度前缀固定 N 个：
- Terrain(1)：startNodeUid u64、endNodeUid u64、node0Offset f3、node1Offset f3、length f32、previousLength f32、randomSeed u32、railings[3]{token,offset u16}、terrains[2]{size u16,profile token,coef f32,prevProfile token,prevCoef f32,vegetation[3]{token,density u16,highPolyDistance u8,scaleType u8,start u16,end u16},dvdm u16,dvd u16}、vegetationSpheres(count u32){center f3,radius f32,type u32}、rightQuad/leftQuad quadInfo（materials(count u16){token,rot u16}、colors(count u16){u32}、sizeX u16、sizeY u16、storage(count u32){u32}、offsets(count u32){x u16,y u16,normal f3}、normals(count u32){x u16,y u16,normal f3}）、rightEdge token、rightEdgeLook token、leftEdge token、leftEdgeLook token。
- Building(2)：scheme token、lookOverride token、startNodeUid u64、endNodeUid u64、length f32、seed u32、stretchCoef f32、heightOffsets(count u32){f32}。
- Road(3)：flags1 u8、dlcGuard u8、flags2 u16、roadLook token、rightLanesVariant token、leftLanesVariant token、rightTemplateVariant token、leftTemplateVariant token、rightEdgeRight token、rightEdgeLeft token、leftEdgeRight token、leftEdgeLeft token、rightProfile token、rightProfileCoef f32、leftProfile token、leftProfileCoef f32、rightTemplateLook token、leftTemplateLook token、material token、railings[3]{rightRailing token,rightRailingOffset i16,leftRailing token,leftRailingOffset i16}、rightRoadHeight i32、leftRoadHeight i32、startNodeUid u64、endNodeUid u64、length f32。
- Prefab(4)：model token、variant token、parts(count u32){token}、nodeUids(count u32){u64}、connectedItemUids(count u32){u64}、ferryLink u64、originIndex u16、terrainInfos(count = nodeUids.length，无前缀){token,coef f32}、semaphoreProfile token。
- Model(5)：token、look token、variant token、addParts(count u32){token}、nodeUid u64、scale f3、material token、color u32、terrainRot f32。
- Company(6)：cityName token、prefabUid u64、overlayName token、nodeUid u64、nodes(count u32){nodeUid u64,nodeFlag u32}。
- Service(7)：nodeUid u64、prefabUid u64、subItemUids(count u32){u64}。
- CutPlane(8)：nodeUids(count u32){u64}。
- Mover(9)：tags(count u32){token}、model token、look token、variant token、speed f32、endDelay f32、width f32、count u32、lengths(count u32){f32}、nodeUids(count u32){u64}。
- NoWeather(11)：width f32、height f32、fogMaskPresetId i32、unknown Reserved(u8,16)、nodeUid u64。
- City(12)：token、width f32、height f32、nodeUid u64。
- Hinge(13)：token、look token、nodeUid u64、minRot f32、maxRot f32。
- MapOverlay(18)：name token、nodeUid u64。
- Ferry(19)：ferryPort token、prefabUid u64、nodeUid u64、unloadOffset f3。
- Garage(22)：cityName token、type u32、nodeUid u64、prefabUid u64、childItemUids(count u32){u64}。
- CameraPoint(23)：tags(count u32){token}、nodeUid u64。
- Trigger(34)：tags(count u32){token}、nodeUids(count u32){u64}、actions(count u32){action token,hasOverride i32,overrideValues(长 hasOverride，无前缀){u32},override Optional(hasOverride>=0){params(count u32){uint64String},targetTags(count u32){u64},range f32,type u32}}、radius Optional(nodeUids.length===1){f32}。
- FuelPump(35)：nodeUid u64、prefabUid u64、childItemUids(count u32){u64}。
- Sign(36)：token、nodeUid u64、look token、variant token、boards(count u8){token,city1 token,city2 token}、overrideTemplate uint64String、overrides Optional(overrideTemplate!=''){boards(count u32){areaName token,flags u8,offsets Optional(flags&1){x i8,y i8},token Optional(flags&2){token}},items(count u32){id u32,areaName token,attributes(count u32){VersionedStruct(u16){header{index u32},1{value i8},2{value i32},3{value u32},4{value f32},5{value uint64String},6{value u64}}}}。
- BusStop(37)：cityName token、prefabUid u64、nodeUid u64。
- TrafficRule(38)：tags(count u32){token}、nodeUids(count u32){u64}、ruleId token、range f32。
- BezierPatch(39)：controlPoints[16]{f3}、xTess u16、zTess u16、nodeUid u64、randomSeed u32、vegetation[3]{token,sparsity u16,scale u8}、vegetationSpheres、quadInfo。
- Compound(40)：见 SEC-025。
- TrajectoryItem(41)：nodeUids(count u32){u64}、flags2 u64、routeRules(count u32){node u32,rule token,padding Reserved(u32),params f3}、checkpoints(count u32){route token,checkpoint token}、tags(count u32){token}。
- MapArea(42)：nodeUids(count u32){u64}、colorIndex u32。
- FarModel(43)：width f32、height f32、models(count u32){token,scale f3}、childUids(count u32){u64}、nodeUids(count u32){u64}。
- Curve(44)：startNodeUid u64、endNodeUid u64、paddingUids[2]{u64}、length f32、subcurveUseMask u32、subcurves(count = popcount(subcurveUseMask)，无前缀){model token,flags u32,randomSeed u32,stretchCoef f32,scale f32,fixedStep f32,material token,color u32,terrainRot f32,firstPart token,lastPart token,centerPartVariation token,modelLook token,heightOffsets(count u32){f32},initialHeightOffset f32,offsetFromBaseCurveStartX f32,offsetFromBaseCurveStartY f32,offsetFromBaseCurveEndX f32,offsetFromBaseCurveEndY f32}。
- CameraPath(45)：tags、nodeUids、trackPointNodeUids、curveControlNodeUids（count u32 + u64）、keyFrames(count u32){speedChange i32,rotationChange i32,speedCoef f32,fov f32,backwardTangentPos f3,forwardTangentPos f3}、speed f32。
- Cutscene(46)：tags(count u32){token}、nodeUid u64、actions(count u32){params(count u32){u32},stringParams(count u32){uint64String},targetTags(count u32){u64},range f32,actionFlags u32}。
- Hookup(47)：name uint64String、nodeUid u64。
- VisibilityArea(48)：nodeUid u64、width f32、height f32、childItemUids(count u32){u64}。
- Gate(49)：model token、nodeUids(count u32){u64}、activationPointUnits[2]{triggerUnitName uint64String,triggerNodeIndex i32}。
- 依据：sector-parser.ts:98-566。
- 验收：T14（消费类覆盖；未消费类型仅结构定义，缺口 G-08）。

### REQ-PARSER-SEC-011 Road 输出转换
- 行为：{...BaseItem, dlcGuard: raw.dlcGuard, hidden: (flags & 0x02000000) ? true : undefined, secret: (flags & 0x00010000) ? true : undefined, roadLookToken: roadLook, startNodeUid, endNodeUid, length}。
- 依据：sector-parser.ts:719-732。
- 验收：T14（flags 0 与 hidden+secret）。

### REQ-PARSER-SEC-012 Prefab 输出转换
- 行为：{...Base, dlcGuard: (flags & 0x0000ff00) >> 8, token: model, hidden: (flags & 0x00020000)?true, secret: (flags & 0x00000020)?true, tunnel: (flags & 0x00000001)?true, customSemaphores: (flags & 0x00000002)?true, showSemaphores: (flags & 0x00080000)?true, ferryLinkUid: ferryLink || undefined, nodeUids, originNodeIndex: originIndex}。
- 依据：sector-parser.ts:734-753。
- 验收：T14（flags 0/全置位、ferryLink 0/42）。

### REQ-PARSER-SEC-013 MapArea 输出转换
- 行为：{...Base, dlcGuard: (flags & 0x0000ff00) >> 8, drawOver: (flags & 0x00000001)?true, secret: (flags & 0x10000010)?true, nodeUids, color: MapAreaColorUtils.from(colorIndex)}。colorIndex 仅 0..8，其他 → Error('unknown MapAreaColor: <n>')。
- 依据：sector-parser.ts:755-765；constants.ts:351-377。
- 验收：T14（flags 0/位域、colorIndex 0/3）。

### REQ-PARSER-SEC-014 CityArea 输出转换
- 行为：{...Base, token, hidden: (flags & 0x01) !== 0, width, height}（hidden 恒 boolean）。
- 依据：sector-parser.ts:767-775。
- 验收：T14（hidden true/false）。

### REQ-PARSER-SEC-015 MapOverlay 输出转换
- 行为：{...Base, dlcGuard: (flags & 0x0000ff00) >> 8, secret: (flags & 0x00010000)?true, overlayType: MapOverlayTypeUtils.from(flags & 0x0f)（0/1/4；其他 → Error('unknown MapOverlayType: <n>')）, token: name, nodeUid}。
- 依据：sector-parser.ts:777-787；constants.ts:405-424。
- 验收：T14（Road/Parking/Landmark、secret 两态）。

### REQ-PARSER-SEC-016 FerryItem / CompanyItem 输出转换
- 行为：Ferry → {...Base, token: ferryPort, train: (flags & 0x01) !== 0, prefabUid, nodeUid}；Company → {...Base, token: overlayName, cityToken: cityName, prefabUid, nodeUid}。
- 依据：sector-parser.ts:789-807。
- 验收：T14（train true/false）。

### REQ-PARSER-SEC-017 Cutscene 输出转换
- 行为：{...Base, dlcGuard: (flags & 0x0000ff00) >> 8, secret: (flags & 0x10000000)?true, flags, tags, nodeUid, actionStringParams: actions.flatMap(a => a.stringParams)}。
- 依据：sector-parser.ts:809-821。
- 验收：T14。

### REQ-PARSER-SEC-018 Trigger 输出转换
- 行为：actionsMap = Map(actions.map(a => [a.action, a.override ? a.override.params : []]))（同名后者覆盖）；输出 {...Base, dlcGuard: (flags & 0x0000ff00)>>8, secret: (flags & 0x00040000)?true, actions: [...actionsMap.entries()], nodeUids}。
- 依据：sector-parser.ts:823-835。
- 验收：T14（有/无 override、secret）。

### REQ-PARSER-SEC-019 Sign 输出转换
- 行为：textItems = (overrides ?? {items: []}).items.flatMap(item => item.attributes).filter(attr => attr.version === 5).map(attr => attr.value)；textItems 空 → undefined（不进入 items 输出）；否则 {...Base, token, nodeUid, textItems}。
- 依据：sector-parser.ts:837-857。
- 验收：T14（3 个 sign 变体）。

### REQ-PARSER-SEC-020 Building 输出转换
- 行为：仅 scheme === 'scheme20' 输出 {...Base, scheme, startNodeUid, endNodeUid}；其他 scheme → undefined。Building 只在 compound 子项路径输出（第一个 switch 返回 undefined）。
- 依据：sector-parser.ts:859-873,603-610。
- 验收：T14（scheme20 保留、scheme30 丢弃）。

### REQ-PARSER-SEC-021 Curve 输出转换
- 行为：assert(subcurves.length >= 1)（失败抛 'assertion failed: curve has no subcurves'）；若 subcurves.every(sc => sc.model !== '0i03a') 且 subcurves.every(sc => sc.model !== '0i03b') → undefined；否则 {...Base, subcurves: subcurves.map(sc => ({model: sc.model, look: sc.modelLook, numBuildings: sc.heightOffsets.length})), startNodeUid, endNodeUid}。Curve 只在 compound 子项路径输出。
- 依据：sector-parser.ts:875-894,603-610。
- 验收：T14（0i03a/0i03b/普通 model）。

### REQ-PARSER-SEC-022 TrajectoryItem 输出转换
- 行为：若 !checkpoints.some(c => c.checkpoint === 'offer_point') → undefined；否则 {...Base, nodeUids, checkpoints}。
- 依据：sector-parser.ts:896-908。
- 验收：T14（offer_point/other）。

### REQ-PARSER-SEC-023 Model / Terrain 输出转换
- 行为：Model → {...Base, token, nodeUid, scale: {x: scale[0], y: scale[2], z: scale[1]}}；Terrain → {...Base, startNodeUid, endNodeUid, length}（Terrain 只用于海拔，不输出）。
- 依据：sector-parser.ts:910-927,603-610。
- 验收：T14。

### REQ-PARSER-SEC-024 未处理类型
- 行为：第一个 switch 的 default 返回 undefined：Service/CutPlane/Mover/NoWeather/Hinge/Garage/CameraPoint/FuelPump/BusStop/TrafficRule/BezierPatch/FarModel/CameraPath/Hookup/VisibilityArea/Gate 等及 Compound。不报错。
- 依据：sector-parser.ts:627-665。
- 验收：T14（Service item 存在且不输出）。

### REQ-PARSER-SEC-025 Compound 结构与其子项处理
- 行为：Compound 结构：tag(40) + header + {nodeUid u64, childItems Array(SimpleItem,u32)（tag u32 + 53B header + variant）, childNodes Array(SectorNode,u32)}。
  第一轮 items 映射中 Compound 不输出；随后第二遍：对每个 childItem：Model → moreItems.push(toModel) + pushNodes=true；Building → b=toBuilding；有值则 push + pushNodes=true；Curve → c=toCurve；有值则 push + pushNodes=true；其他忽略。若 pushNodes → moreNodes.push(...compound.childNodes.map(toNode))（每个符合条件的子项都会追加全部 childNodes 一遍）。
  返回 {items: simples.items.concat(moreItems), nodes: simples.nodes.concat(moreNodes)}。
- 依据：sector-parser.ts:673-705,580-587。
- 验收：T14（6 子项、childNodes 1 个 → 节点 +3）。

### REQ-PARSER-SEC-026 错误与边界
- 行为：尾部多余/不足字节 → 抛错；buffer < 4 字节 → readUint32LE RangeError；未知 item tag / variant 子版本 → adapter 抛 Error('Met undefined tag value <n> at choice')；长度前缀错误 → 越界/错位异常。
- 依据：sector-parser.ts:618-626；binary-parser-adapter.ts:215-257。
- 验收：T14#rejects buffers with trailing bytes（其余为 adapter 行为，缺口 G-09）。

### REQ-PARSER-SEC-027 单位与坐标系约定
- 行为：node/road/item 的 map 坐标 = SCS 定点/256（米）；item x=pos[0]、y=pos[2]；rotation 弧度（见 SEC-007/BIN-009）；countryId 位域直接透传；本层不做 LCC/经纬度投影（由 generator/server 负责）。
- 依据：sector-parser.ts:929-951；map-files-parser.ts:213-224。
- 验收：T14。

## 9. REQ-PARSER-ASM — 地图装配（postProcess）

### REQ-PARSER-ASM-001 输入/输出
- 行为：postProcess(defData, {sectors, map}, icons, l10n) → {map, mapData, icons}。defData = parseDefFiles 返回值；sectors = parseSectorFiles 返回值；icons = 图标 PNG Map；l10n = en_us 本地化 Map。输出 mapData 的 map 取自 sectors（.mbd 文件名），覆盖 parseMapFiles 的 version 推导 map（CLI-012）。
- 依据：map-files-parser.ts:456-461,1119-1159。
- 验收：T8#parses a full ATS map in all mode。

### REQ-PARSER-ASM-002 LUT 构建
- 行为：nodesByUid = Map（sectors nodes，后写覆盖）；itemsByUid = Map（sectors items，后写覆盖）。logger.success('built', n, 'node LUT entries')/('built', n, 'item LUT entries')。
- 依据：map-files-parser.ts:462-474。
- 验收：T8。

### REQ-PARSER-ASM-003 items 第一轮分类（switch item.type）
- 行为：遍历 itemsByUid.values()（顺序 = 插入顺序）：
  - City：putIfAbsent(token, [], cityAreas).push(item)。
  - Road：checkReference(roadLookToken, defData.roadLooks)；checkReference(start/endNodeUid, nodesByUid)；referencedNodeUids += start,end；elevationNodeUids += start,end。
  - Prefab：checkReference(token, defData.prefabs)；!defData.prefabs.has(token) → logger.warn('skipping prefab without def', token) + break（丢弃）；checkReference(nodeUids)；referencedPrefabTokens.add(token)；nodeUids 逐个 referenced+elevation；prefabs.push、prefabsByUid.set、poifulItems.push。
  - MapArea：checkReference(nodeUids)；nodeUids 逐个 referenced+elevation；mapAreas.push。
  - MapOverlay：checkReference(nodeUid)；referenced.add；poifulItems.push。
  - Ferry：checkReference(nodeUid)；checkReference(token, defData.ferries)；defData.ferries.has(token) → referenced.add(nodeUid)、ferryItems.set、poifulItems.push。
  - Company：checkReference(nodeUid)、checkReference(token, icons)、checkReference(cityToken, defData.cities)；referenced.add；poifulItems.push。
  - Cutscene：checkReference(nodeUid)；referenced.add；poifulItems.push + cutscenes.push。
  - Trigger：checkReference(nodeUids)；referenced.add each；poifulItems.push + triggers.push。
  - Sign：checkReference(nodeUid)、checkReference(token, defData.signs)；referencedSignTokens.add(token)；referenced.add；signs.push。
  - Model：!defData.models.has(token) → 若 defData.vegetation.has(token) 则 elevationNodeUids.add(nodeUid)，break；否则 checkReference(nodeUid,'startNodeUid')；referenced.add；models.push。
  - Terrain/Building/Curve：elevationNodeUids += start,end（不输出）。
  - TrajectoryItem：checkReference(nodeUids)；referenced.add each；trajectories.push。
  - default：throw UnreachableError(item)。
- 依据：map-files-parser.ts:499-626。
- 验收：T8。

### REQ-PARSER-ASM-004 checkReference 语义
- 行为：数组逐项（标量包装单元素）；!store.has(ref) → logger.warn('unknown <fieldName>', ref, 'for item', '0x<uid hex>.')。只警告，不抛错、不修改输出。
- 依据：map-files-parser.ts:1201-1226。
- 验收：T8。

### REQ-PARSER-ASM-005 POI 生成：Prefab
- 行为：prefabDescription = assertExists(defData.prefabs.get(item.token))；prefabMeta = {prefabUid: item.uid, prefabPath: description.path, secret: item.secret}。spawnPoints：toMapPosition([sp.x,sp.y], item, description, nodesByUid) → {x,y}；按 sp.type 生成 facility POI：GasPos→gas_ico、ServicePos→service_ico、WeightStationPos→weigh_station_ico、TruckDealerPos→dealer_ico、BuyPos→garage_large_ico、RecruitmentPos→recruitment_ico；其他忽略。triggerPoints：toMapPosition；action==='hud_parking' → facility POI {dlcGuard, itemNodeUids: item.nodeUids, fromItemType:'prefab', icon:'parking_ico'}；其他忽略。
- 依据：map-files-parser.ts:643-736。
- 验收：T8。

### REQ-PARSER-ASM-006 toMapPosition（POI 位置公式）
- 行为：prefabOrigin = description.nodes[originNodeIndex]；originNode = assertExists(nodes.get(item.nodeUids[0]))；originPosition=[originNode.x, originNode.y]；prefabStart = translate(originPosition, [-prefabOrigin.x, -prefabOrigin.y])；rotation = originNode.rotation - prefabOrigin.rotation；返回 rotate(translate(position, prefabStart), rotation, originPosition)。
- 依据：packages/libs/map/prefabs.ts:30-46；geom.ts:9-50。
- 验收：T8（mock toMapPosition；真实公式无 P1 数值断言，缺口 G-10）。

### REQ-PARSER-ASM-007 POI 生成：MapOverlay
- 行为：overlayMeta={x: item.x, y: item.y, secret}；按 overlayType：Road(0)：token==='' 忽略；!icons.has(token) → logger.warn('unknown road overlay token "<token>". skipping.') 忽略；否则 road POI {...meta, type:'road', dlcGuard, nodeUid, icon: token}。Parking(1)：facility POI {...meta, type:'facility', dlcGuard, itemNodeUids:[nodeUid], icon:'parking_ico', fromItemType:'mapOverlay'}。Landmark(4)：token2='landmark_'+item.token；label=l10n.get(token2)；null → maybeToken=defData.viewpoints.values().filter(vp=>vp.startsWith(token2)).toArray()[0]；label=l10n.get(maybeToken)；仍 null → logger.warn('missing landmark info for item', item.token, uid.toString(16))；POI {...meta, type:'landmark', dlcGuard, nodeUid, icon:'photo_sight_captured', label: label ?? ''}。
- 依据：map-files-parser.ts:737-803。
- 验收：T8。

### REQ-PARSER-ASM-008 POI 生成：Company
- 行为：prefabItem = prefabsByUid.get(item.prefabUid)；缺失 → logger.warn('unknown prefab uid', prefabUid, 'for company', token, '0x'+uid) + break。!icons.has(item.token) → noPoiCompanies.push({token,itemUid,nodeUid}) + break。prefabDescription；companySpawnPos = spawnPoints.find(type===CompanyPos)；有 → toMapPosition；无 → fallbackPoiCompanies.push + assertExists(nodesByUid.get(nodeUid)) 的 {x,y}。companyName=defData.companies.get(token)?.name；null → logger.warn('unknown company name for token', token)。POI {x,y, secret: prefabItem.secret, type:'company', icon: token, label: companyName ?? token, cityToken}；companies.push({...item,x,y})。
- 依据：map-files-parser.ts:804-867。
- 验收：T8。

### REQ-PARSER-ASM-009 POI 生成：Ferry
- 行为：{x,y}=assertExists(nodesByUid.get(nodeUid))；ferry=assertExists(defData.ferries.get(token))；label = ferry.nameLocalized ? (l10n.get(ferry.nameLocalized.replaceAll('@','')) ?? ferry.name) : ferry.name；POI {x,y, secret: undefined, type: item.train?'train':'ferry', icon: item.train?'train_ico':'port_overlay', label}。
- 依据：map-files-parser.ts:868-883。
- 验收：T8。

### REQ-PARSER-ASM-010 POI 生成：Cutscene
- 行为：(item.flags & 0x000000ff) !== 0 → break；labelToken=defData.viewpoints.get(item.uid)；label=l10n.get(labelToken ?? '')；null → logger.warn('missing viewpoint info for item', uid hex)；POI {x,y, secret, type:'viewpoint', icon:'viewpoint', label: label ?? ''}。
- 依据：map-files-parser.ts:884-905。
- 验收：T8。

### REQ-PARSER-ASM-011 POI 生成：Trigger
- 行为：item.actions.find(([key]) => key === 'hud_parking') 存在 → facility POI {x,y, secret, type:'facility', dlcGuard, itemNodeUids: item.nodeUids, icon:'parking_ico', fromItemType:'trigger'}。
- 依据：map-files-parser.ts:906-921。
- 验收：T8。

### REQ-PARSER-ASM-012 POI 输出字段表
| POI type | 额外字段（除 x,y,icon） | 说明 |
|---|---|---|
| facility（spawn） | prefabUid, prefabPath, secret? | 6 种设施 icon |
| facility（parking_ico） | dlcGuard, itemNodeUids, fromItemType（prefab/trigger/mapOverlay）, secret? | |
| road | dlcGuard, nodeUid, secret?, icon=token | |
| landmark | dlcGuard, nodeUid, label, secret? | |
| company | label, cityToken, secret? | icon=company token |
| ferry/train | label, secret? | icon port_overlay/train_ico |
| viewpoint | label, secret? | icon 'viewpoint' |

- 依据：map-files-parser.ts:657-732,755-772,791-798,853-860,875-881,897-903,910-918。
- 验收：T8。

### REQ-PARSER-ASM-013 noPoiCompanies / fallback 告警
- 行为：noPoiCompanies 非空 → logger.warn(n, 'companies with unknown tokens skipped\n', 按 token localeCompare 排序数组)；fallbackPoiCompanies 非空 → logger.warn(n, 'companies with no company spawn points (used node position as fallback)\n', 排序数组)。
- 依据：map-files-parser.ts:927-940。
- 验收：T8（两列表均非空）。

### REQ-PARSER-ASM-014 cities 组装
- 行为：遍历 defData.cities：areas = cityAreas.get(token)；null → logger.warn(token, 'has no matching CityArea items. ignoring.') + continue；nonHidden = areas.find(a => !a.hidden)；无 → logger.warn(token, 'has no "location" CityArea item. ignoring.') + continue；cities.set(token, {...partialCity, x: nonHidden.x, y: nonHidden.y, areas})。
- 依据：map-files-parser.ts:942-961。
- 验收：T8（city.a/city.hidden/city.noarea）。

### REQ-PARSER-ASM-015 ferries 组装
- 行为：遍历 defData.ferries：!ferryItems.has(token) → logger.warn('skipping unknown ferry', token) + continue；{nodeUid,prefabUid,train,uid} = ferryItems.get(token)；{x,y}=assertExists(nodesByUid.get(nodeUid))；connections = partialFerry.connections.filter(c => ferryItems.has(c.token)).map(partialConnection => { 目标 nodeUid/node 位置；{name,nameLocalized}=withLocalizedName(assertExists(defData.ferries.get(c.token)))；return {...partialConnection, name, nameLocalized, nodeUid, x, y}; })；ferries.push(withLocalizedName({...partialFerry, uid, train, connections, nodeUid, prefabUid, x, y}))。
- 依据：map-files-parser.ts:965-1010。
- 验收：T8。

### REQ-PARSER-ASM-016 本地化应用 createWithLocalizedName
- 行为：返回 f(o)：若 o.nameLocalized 存在且 !l10n.has(o.nameLocalized.replaceAll('@','')) → logger.warn('no localized name for', o.nameLocalized, '(name)')；返回 {...o, nameLocalized: undefined, name: o.nameLocalized ? (l10n.get(stripped) ?? o.name) : o.name}。输出 nameLocalized 永远 undefined（JSON 省略）。
- 依据：map-files-parser.ts:1180-1195。
- 验收：T8。

### REQ-PARSER-ASM-017 道路分割检测
- 行为：遍历 sectors.entries()（插入顺序）：sectorRoads=type Road；sectorDividers=Terrain、Building(scheme==='scheme20')、Curve（条件 !(every model==='0i03a') || !(every model==='0i03b')，实际恒真）→ 加入。dividers.push(...sectorDividers.filter(type!==Terrain))（全局累积）。对 dividers 全局：referencedNodeUids += start,end。对每条 sectorRoad：rStart/rEnd=assertExists(nodesByUid.get(uid))；splitsRoad(t) = (distance(rStart,tStart)<2 && distance(rEnd,tEnd)<2) || (distance(rStart,tEnd)<2 && distance(rEnd,tStart)<2)（欧氏米，threshold=2）；sectorDividers.some(splitsRoad) → roads.push({...r, maybeDivided:true})、splitCount++；否则 roads.push(r)。bar.increment({key})；结束 logger.success(splitCount, 'roads possibly split by terrains, buildings, or curves')。
- 依据：map-files-parser.ts:1012-1090；geom.ts:53-57。
- 验收：T8（正向/反向/不匹配）。

### REQ-PARSER-ASM-018 mileage target 位置补全
- 行为：遍历 defData.mileageTargets：若 ((target.x && target.y) || !target.nodeUid) → continue（truthiness：x/y 为 0 也判缺失，CLEANUP-002）；node=nodesByUid.get(nodeUid)；找到 → set(token, {...targetWithoutNodeUid, x: Math.round(node.x*100)/100, y: Math.round(node.y*100)/100}) + logger.trace；未找到 → logger.debug('node', nodeUid, 'not found for mileage target', token)。
- 依据：map-files-parser.ts:1092-1109。
- 验收：T8。

### REQ-PARSER-ASM-019 referencedNodes / elevationNodes
- 行为：referencedNodes = [...referencedNodeUids].map(uid => assertExists(nodesByUid.get(uid)))（缺失即抛）；elevationNodes 同理；顺序 = Set 插入顺序。
- 依据：map-files-parser.ts:1111-1119。
- 验收：T8（缺口 G-11）。

### REQ-PARSER-ASM-020 mapData 最终组装
- 行为：{map, mapData, icons}；mapData 字段：nodes=referencedNodes；elevation=elevationNodes.map(({x,y,z}) => [x,y,z].map(Math.round))；roads；ferries；prefabs；companies；models；mapAreas；pois；dividers；trajectories；triggers；signs；cutscenes；countries=valuesWithTokens(defData.countries).map(withLocalizedName)；cities=valuesWithTokens(cities).map(withLocalizedName)；companyDefs=valuesWithTokens(defData.companies)；roadLooks=valuesWithTokens(defData.roadLooks)；prefabDescriptions=valuesWithTokens(defData.prefabs).filter(referencedPrefabTokens.has(token))；modelDescriptions=valuesWithTokens(defData.models)；signDescriptions=valuesWithTokens(defData.signs).filter(referencedSignTokens.has(token))；achievements、routes、mileageTargets、cargoes = valuesWithTokens(各自)。
- 依据：map-files-parser.ts:1121-1159。
- 验收：T8。

### REQ-PARSER-ASM-021 defs 模式输出 toDefData
- 行为：返回仅 10 个 key：countries（localized）、companyDefs、cargoes（localized）、roadLooks、prefabDescriptions、modelDescriptions、signDescriptions、achievements、routes、mileageTargets。不含 cities/nodes/pois 等。
- 依据：map-files-parser.ts:1161-1178；index.ts:114-129。
- 验收：T21。

### REQ-PARSER-ASM-022 valuesWithTokens
- 行为：Map<token,V> → [...entries].map(([token,v]) => ({token, ...v}))。
- 依据：map-files-parser.ts:1197-1199。
- 验收：T8/T21。

### REQ-PARSER-ASM-023 确定性与顺序语义
- 行为：数组顺序 = 产生顺序：nodes/elevation 按 Set 插入；roads/prefabs/... 按 itemsByUid 插入（sectors 遍历顺序 × 每 sector items 顺序）；countries/cities 等按 defData Map 插入；pois 按 poifulItems；companies 按 POI 处理；dividers 跨 sector 累积。P5 对照需相同输入顺序。
- 依据：各方；SER-05。
- 验收：T8。

### REQ-PARSER-ASM-024 空 sector / 空 def 组合
- 行为：sectors 空 → LUT 空、各数组空、roads 扫描 0；mapData 仍含 def 派生字段；若 def 引用不存在节点 → ASM-019 抛错。
- 依据：map-files-parser.ts:456-1159。
- 验收：部分覆盖（缺口 G-12）。

### REQ-PARSER-ASM-025 进度/日志（观察性）
- 行为：'building node and item LUTs...'、'built <n> node LUT entries'、'built <n> item LUT entries'、'checking items references...'、'checked <n> items in <s> seconds'、'scanning <n> items for points of interest...'、cities/ferry 告警、'scanning sectors for roads possibly split by terrains or buildings'、'<n> roads possibly split ...'、'<n> elevation nodes'。文本非契约。
- 依据：map-files-parser.ts:462-474,499-500,620-628,942-961,968-970,1018-1020,1087-1090,1111。
- 验收：无断言（T8 覆盖执行）。

## 10. REQ-PARSER-OUT — 输出 JSON / PNG 契约（字段表）

### REQ-PARSER-OUT-001 输出文件清单（mode=all，MapData 25 个 JSON）
| # | key | 文件名 | 元素类型 | 来源 |
|---|---|---|---|---|
| 1 | nodes | map-nodes.json | Node[] | sector nodes（引用去重） |
| 2 | elevation | map-elevation.json | [number,number,number][] | elevation 节点坐标四舍五入 |
| 3 | roads | map-roads.json | Road[] | sector Road + maybeDivided |
| 4 | ferries | map-ferries.json | Ferry[] | def ferry + FerryItem 合成 |
| 5 | prefabs | map-prefabs.json | Prefab[] | sector Prefab（有 def） |
| 6 | companies | map-companies.json | CompanyItem[] | sector Company 且生成 POI |
| 7 | models | map-models.json | Model[] | sector Model（def 认定建筑） |
| 8 | mapAreas | map-mapAreas.json | MapArea[] | sector MapArea |
| 9 | pois | map-pois.json | Poi[] | ASM-005..012 |
| 10 | dividers | map-dividers.json | (Building|Curve)[] | 用于海拔/分隔的道路物件 |
| 11 | trajectories | map-trajectories.json | TrajectoryItem[] | sector TrajectoryItem(offer_point) |
| 12 | triggers | map-triggers.json | Trigger[] | sector Trigger |
| 13 | signs | map-signs.json | Sign[] | sector Sign(有文本) |
| 14 | cutscenes | map-cutscenes.json | Cutscene[] | sector Cutscene |
| 15 | cities | map-cities.json | City[] | def city + CityArea |
| 16 | countries | map-countries.json | Country[] | def country（本地化） |
| 17 | companyDefs | map-companyDefs.json | Company[] | def company |
| 18 | roadLooks | map-roadLooks.json | WithToken<RoadLook>[] | def road look |
| 19 | prefabDescriptions | map-prefabDescriptions.json | WithToken<WithPath<PrefabDescription>>[] | def prefab（仅被引用 token） |
| 20 | modelDescriptions | map-modelDescriptions.json | WithToken<ModelDescription>[] | def model buildings |
| 21 | signDescriptions | map-signDescriptions.json | WithToken<SignDescription>[] | def sign（仅被引用 token） |
| 22 | achievements | map-achievements.json | WithToken<Achievement>[] | def achievements |
| 23 | routes | map-routes.json | WithToken<Route>[] | def routes |
| 24 | mileageTargets | map-mileageTargets.json | MileageTarget[] | def mileage targets |
| 25 | cargoes | map-cargoes.json | Cargo[] | def cargo |

- 文件名规则：map + '-' + key + '.json'（消费方 mapped-data.ts:151-152,586-600 按此命名）。
- 依据：index.ts:154-164；types.ts:618-647；map-files-parser.ts:1121-1159。
- 验收：T20、T21、T8。

### REQ-PARSER-OUT-002 mode=defs 输出文件（10 个 JSON）
countries、companyDefs、roadLooks、prefabDescriptions、modelDescriptions、signDescriptions、achievements、routes、mileageTargets、cargoes。此模式 cargoes 会本地化；不含 cities/signs/nodes/pois。
- 依据：map-files-parser.ts:1161-1178；index.ts:114-129。
- 验收：T21。

### REQ-PARSER-OUT-003 JSON 序列化规则
- 见 §0.3（SER-01..06）：JSON.stringify(...,null,2)；bigint→小写十六进制字符串；undefined 字段省略；数组内 undefined→null；UTF-8；无尾随换行。
- 依据：packages/libs/io/write.ts:8-14,80-93。
- 验收：T20/T21、T13。

### REQ-PARSER-OUT-004 Node 字段表
| 字段 | 类型 | 单位 | 可空 | 示例/说明 |
|---|---|---|---|---|
| uid | string(hex bigint) | — | 否 | "1a2b3c" |
| x | number | 米 | 否 | pos[0]/256 |
| y | number | 米（南向） | 否 | pos[2]/256 |
| z | number | 米 | 否 | pos[1]/256 |
| rotation | number | 弧度 (-PI,PI] | 否 | normalizeRadians(atan2(-qy,qw)*2-PI/2) |
| rotationQuat | [number,number,number,number] | — | 否 | 原 float4 |
| forwardItemUid | string(hex) | — | 否 | |
| backwardItemUid | string(hex) | — | 否 | |
| forwardCountryId | number | — | 否 | (flags & 0x0000ff00)>>8 |
| backwardCountryId | number | — | 否 | (flags & 0x00ff0000)>>16 |

- 依据：types.ts:15-27；sector-parser.ts:929-951。
- 验收：T14。

### REQ-PARSER-OUT-005 City / CityArea 字段表
City：token(string)、name(string，本地化后)、nameLocalized（恒省略）、countryToken(string，def 引用)、population(number，缺省 0)、x/y(number，米)、areas(CityArea[])、dlcGuard(number)。
CityArea：uid(string hex)、type(number=12)、x/y(number)、token(string)、hidden(boolean)、width/height(number)。
- 依据：types.ts:29-39,348-355；def-parser.ts:361-377；sector-parser.ts:767-775；map-files-parser.ts:942-961。
- 验收：T8、T7。

### REQ-PARSER-OUT-006 Country / SpeedLimits 字段表
Country：token、name（本地化）、nameLocalized（省略）、id(number)、x/y(number)、code(string)、fuelPrice(number)、timeZone(number，分钟)、timeZoneName(string)、secondaryTimeZones({extent:[minX,minY,maxX,maxY],timeZone}[])、truckSpeedLimits(部分 Record<LaneSpeedClass,{limit,urbanLimit,maxLimit}>，无则 {})。
LaneSpeedClass：localRoad、dividedRoad、freeway、expressway、motorway、slowRoad。
- 依据：types.ts:41-75；def-parser.ts:379-443。
- 验收：T7、T8。

### REQ-PARSER-OUT-007 Company（def）字段表
token、name、cityTokens(string[])、cargoInTokens(string[])、cargoOutTokens(string[])、dlcGuard(number；目录补全记录为 0)。
- 依据：types.ts:77-84；def-parser.ts:445-496,189-222。
- 验收：T7。

### REQ-PARSER-OUT-008 Cargo 字段表
token、name（去 @、下划线换空格）、nameLocalized（可选：原文 @@...@@；all 模式保留，defs 模式本地化移除）、fragility（缺省 0）、volume、mass、unitRewardPerKm、unitLoadTime（缺省 0）、bodyTypes[]、overweight?（true 或省略）、valuable?（true 或省略）、group?（string[] 或省略）、dlcGuard。
- 依据：types.ts:120-134；def-parser.ts:498-512；map-files-parser.ts:1155,1169。
- 验收：T7。

### REQ-PARSER-OUT-009 Ferry / FerryConnection 字段表
Ferry：uid(string hex)、token、train(boolean)、name（本地化）、nameLocalized（省略）、nodeUid(string hex)、prefabUid(string hex)、x/y(number)、connections(FerryConnection[])、dlcGuard(number)。
FerryConnection：token、name、nameLocalized（省略）、nodeUid、x/y、price、time（分钟）、distance（原始单位）、intermediatePoints({x,y,rotation}[])、dlcGuard。
- 依据：types.ts:86-118；def-parser.ts:514-589；map-files-parser.ts:965-1010。
- 验收：T8、T7。

### REQ-PARSER-OUT-010 Achievement 字段表（union）
| type | 其他字段 |
|---|---|
| visitCityData | cities: string[]；countryName?: string |
| deliveryLogData | locations: ({type:'company',company,city} | {type:'city',city})[]；cargos: string[] |
| delivery | delivery: {type:'company', companies:{company,locationType:'city'|'country',locationToken}[]} 或 {type:'city', cities:{cityToken}[]} 或 {type:'specialTransport'} |
| eachCompanyData / deliverCargoData | role:'source'|'target'；companies:{company,city}[] |
| triggerData | param:string；count:number |
| eachDeliveryPoint | sources:string[]；targets:string[] |
| ferryData | ferryType:'all'+endpointA/endpointB；或 ferryType:'ferry'|'train' |
| limitData | achievementName:string |

- 依据：types.ts:217-295；def-parser.ts:793-1050。
- 验收：T7。

### REQ-PARSER-OUT-011 Route 字段表
token、fromCity、toCity、cargoTokens(string[]，oversize cargo 第二段)。
- 依据：types.ts:297-301；def-parser.ts:1052-1068。
- 验收：T7。

### REQ-PARSER-OUT-012 MileageTarget 字段表
token、editorName、defaultName、nameVariants(string[])、distanceOffset(number)、nodeUid?(string hex)、x?(number，东向，两位小数)、y?(number，南向)、searchRadius?(number，仅 >=0)。
- 依据：types.ts:136-146；def-parser.ts:1070-1104；map-files-parser.ts:1092-1109。
- 验收：T7、T8。

### REQ-PARSER-OUT-013 Road 字段表
uid、type=3、x/y、dlcGuard、hidden?（flags bit25）、secret?（bit16）、roadLookToken、startNodeUid、endNodeUid、length、maybeDivided?（ASM-017）。
- 依据：types.ts:310-321；sector-parser.ts:719-732。
- 验收：T14、T8。

### REQ-PARSER-OUT-014 Prefab（map item）字段表
uid、type=4、x、y、dlcGuard、hidden?、secret?、tunnel?、customSemaphores?、showSemaphores?（true 或省略）、token、nodeUids(string hex[])、originNodeIndex、ferryLinkUid?（0→省略）。
- 依据：types.ts:323-336；sector-parser.ts:734-753。
- 验收：T14。

### REQ-PARSER-OUT-015 MapArea / MapOverlay 字段表
MapArea：uid、type=42、x、y、dlcGuard、secret?、drawOver?、nodeUids[]、color(number 0..8)。
MapOverlay：uid、type=18、x、y、dlcGuard、secret?、overlayType(0|1|4)、token、nodeUid。
- 依据：types.ts:338-365；sector-parser.ts:755-787。
- 验收：T14。

### REQ-PARSER-OUT-016 Building / Curve / Terrain 字段表
Building（dividers）：uid、type=2、x、y、scheme（仅 'scheme20' 输出）、startNodeUid、endNodeUid。
Curve（dividers）：uid、type=44、x、y、subcurves({model,look,numBuildings})[]、startNodeUid、endNodeUid。
Terrain：不输出（仅用于道路分割与海拔）。
- 依据：types.ts:367-385,453-459；sector-parser.ts:859-894；map-files-parser.ts:1037-1056。
- 验收：T14、T8。

### REQ-PARSER-OUT-017 TrajectoryItem / Sign / Trigger / Model / Cutscene 字段表
TrajectoryItem：uid、type=41、x、y、nodeUids[]、checkpoints({route,checkpoint}[]，保证含 offer_point)。
Sign：uid、type=36、x、y、token、nodeUid、textItems(string[])。
Trigger：uid、type=34、x、y、dlcGuard、secret?、actions([string,string[]][])、nodeUids[]。
Model：uid、type=5、x、y、token、nodeUid、scale({x,y,z}=scale[0],scale[2],scale[1])。
Cutscene：uid、type=46、x、y、dlcGuard、secret?、flags(number)、tags(string[])、nodeUid、actionStringParams(string[])。
- 依据：types.ts:387-451；sector-parser.ts:896-927,809-835。
- 验收：T14、T8。

### REQ-PARSER-OUT-018 Poi 字段表（union）
公共：x、y（米）、icon、secret?。
- facility（spawn）：prefabUid、prefabPath、icon∈{gas_ico,service_ico,weigh_station_ico,dealer_ico,garage_large_ico,recruitment_ico}。
- facility（parking）：dlcGuard、itemNodeUids(string hex[])、fromItemType(prefab|trigger|mapOverlay)、icon='parking_ico'、secret?。
- road：dlcGuard、nodeUid、icon=token。
- landmark：dlcGuard、nodeUid、label、icon='photo_sight_captured'、secret?。
- company：label、cityToken、icon=company token、secret?。
- ferry/train：label、icon='port_overlay'|'train_ico'、secret?（ferry secret 恒 undefined）。
- viewpoint：label、icon='viewpoint'、secret?。
- 依据：types.ts:148-215；map-files-parser.ts:641-925。
- 验收：T8。

### REQ-PARSER-OUT-019 RoadLook 字段表（运行期实际字段）
token、name（注意：运行时包含 name，TS 类型未列）、lanesLeft/lanesRight(string[]，缺省 [])、offset?（双车道判定时 undefined）、laneOffset?（双车道时 max(0,...首列)）、shoulderSpaceLeft?/shoulderSpaceRight?。
- 依据：types.ts:478-485；def-parser.ts:728-791。
- 验收：T7、T8。

### REQ-PARSER-OUT-020 PrefabDescription 字段表
token、path（去前导 / 的 .ppd 路径）、nodes({x,y,z,rotation,rotationDir[3],inputLanes[],outputLanes[]}[])、mapPoints((RoadMapPoint|PolygonMapPoint)[])、spawnPoints({x,y,type}[])、triggerPoints({x,y,action}[])、navCurves({navNodeIndex,start,end,nextLines,prevLines,semaphoreId?,trafficRule?}[]，start/end 含 {x,y,z,rotation,rotationQuat})、navNodes({type:'physical'|'ai',endIndex,connections:{targetNavNodeIndex,curveIndices}[]}[])、signs({x,y,z,rotation,rotationQuat,model,part}[])、semaphores({x,y,z,rotation,rotationQuat,type,intervals,cycle,profile}[])。
RoadMapPoint 额外：type='road'、lanesLeft/lanesRight(number|'auto')、offset、navNode{node0..node6,nodeCustom}、navFlags{isStart,isBase,isExit}、neighbors(number[])。
PolygonMapPoint 额外：type='polygon'、color(0..8)、roadOver(boolean)、neighbors。
- 依据：types.ts:487-598；prefab-ppd-parser.ts:283-481。
- 验收：T10、T8。

### REQ-PARSER-OUT-021 ModelDescription / SignDescription 字段表
ModelDescription：token、path、center{x,y}、start{x,y}、end{x,y}、height。
SignDescription：token、name（modelDesc 文件名去 .pmd、下划线换空格）、modelDesc、category（缺省 ''）、editable(boolean)。
- 依据：types.ts:600-612；model-pmg-parser.ts:36-45；def-parser.ts:645-671。
- 验收：T9、T7。

### REQ-PARSER-OUT-022 elevation 字段表
[number,number,number][]；每元素 = elevation 节点的 [x,y,z] 各自 Math.round（米整数）；顺序 = elevationNodeUids Set 插入顺序；含 road 端点、terrain/building/curve 端点、prefab nodeUids、植被 model 的 nodeUid。
- 依据：map-files-parser.ts:1111-1127；types.ts:618-621。
- 验收：T8。

### REQ-PARSER-OUT-023 dividers 字段表
(Building|Curve)[]；来源 = ASM-017 收集的非 Terrain 分隔物；顺序 = 各 sector 累积顺序。
- 依据：map-files-parser.ts:1030-1056；types.ts:628。
- 验收：T8。

### REQ-PARSER-OUT-024 icons 输出契约
位置 <outputDir>/icons/；每 key 一个 <key>.png（PNG 字节 = parseDds 或 map4k 拼接）。典型 key：road_<name>→<name>、company/small <name>→<name>、material/ui/map <name>→<name>（map0..3 加 usa-/europe- 前缀）、<map>-map4k。
- 依据：index.ts:141-152；map-files-parser.ts:339-453。
- 验收：T20、T23、T8。

### REQ-PARSER-OUT-025 version 文件
<outputDir>/<map>-version.txt；内容 = version.sii 的 version 字段（无换行）；三种 mode 都写（dryRun 不写）。
- 依据：index.ts:131-134。
- 验收：T20、T21、T23。

### REQ-PARSER-OUT-026 可空/缺省字段汇总
恒省略：City/Country/Ferry/FerryConnection.nameLocalized。条件出现：所有 xxx? 字段仅 true/number 时出现（例外：RoadLook.name 恒出现）。数组恒出现（可能空）。依据：SER-03；ASM-016。
- 验收：T8/T20。

### REQ-PARSER-OUT-027 不输出的内部字段
def 内部 path 只出现在 prefabDescriptions/modelDescriptions；sector 原始字段（posR/rot/padding/viewDistance/terrainInfos/详细 variant 字段）不输出；Entries/ScsArchive/Map 中间结构不落盘。依据：各转换 REQ；types.ts。验收：T8/T20（缺口 G-13）。

## 11. REQ-PARSER-ADDON — 原生 addon 接口

### REQ-PARSER-ADDON-001 cityhash addon（city64）
- 接口：city64(str: string) → bigint；调用 CityHash64(utf8Bytes, utf8ByteLength)（cityhash/cityhash.cc:4-22）。参数个数 != 1 或非 string → TypeError。返回 Napi::BigInt。
- 用途：.scs 条目路径 hash（SCS-020），不参与输出。
- 依据：cityhash/cityhash.cc:4-22；scs-archive.ts:23-29。
- 验收：T13、T12。

### REQ-PARSER-ADDON-002 gdeflate addon（解压）
- 接口：gdeflate(inBuffer: ArrayBuffer, outBuffer: ArrayBuffer) → number；仅解压单页；返回 libdeflate 结果码：0 SUCCESS、1 BAD_DATA、2 SHORT_OUTPUT、3 INSUFFICIENT_SPACE；参数不足/类型错 → TypeError；不提供压缩接口（fixture 生成需离线）。
- 调用约定（scs-archive）：input=tile 页 ArrayBuffer；output=64 KiB ArrayBuffer；返回 0 才接受。
- 依据：gdeflate/gdeflate.cc:11-49；scs-archive.ts:540-559。
- 验收：T13。

### REQ-PARSER-ADDON-003 构建配置
- 行为：binding.gyp 两个 target：cityhash（cityhash/city.cc + cityhash.cc，node-addon-api，NAPI_DISABLE_CPP_EXCEPTIONS）；gdeflate（libdeflate 的 deflate_decompress.c/utils.c/arm+cpu_features.c/x86+cpu_features.c/gdeflate_decompress.c + gdeflate.cc）。产物 build/Release/{cityhash,gdeflate}.node（darwin/arm64 已构建；Windows/Linux 需 node-gyp）。
- 依据：binding.gyp:1-40；package.json scripts.build。
- 验收：T12/T13 与全部 parser 测试（间接）。

### REQ-PARSER-ADDON-004 加载与路径优先级
- 行为：同 SCS-024：CODRIVER_NATIVE_DIR 优先，否则 bindings 从包根 build/Release 找。安装版用环境变量指向打包目录；源码版用 bindings。
- 依据：scs-archive.ts:11-19。
- 验收：T12、T13。

### REQ-PARSER-ADDON-005 仅本机/无网络
- 行为：本地 .node，不联网；加载失败不联网回退；跨平台需在对应 OS/架构重编译（P6 CI 矩阵）。
- 验收：N/A（部署要求）。

### REQ-PARSER-ADDON-006 Go 重实现对应设计约束
- 行为：Go 版需 CityHash64(utf8 path) 与原 C++ 一致（用 T13 hash 断言 + 真实 .scs 对照）；GDEFLATE 解压需 libdeflate 等价（纯 Go 或 cgo/c-shared）。建议 P3 用本 REQ 的 fixture builder 生成黄金样本。
- 验收：P3 clean-room。

## 12. REQ-PARSER-ERR — 错误与降级矩阵

### REQ-PARSER-ERR-001 错误分级定义
throw=未捕获异常→进程非 0、无输出（fd 由 finally 关闭）；warn=logger.warn 后继续；skip=丢弃当前记录/文件继续；debug/trace=仅日志。
- 验收：各测试。

### REQ-PARSER-ERR-002 归档层矩阵
magic/hash/version 不合法 → 忽略+warn；文件头读取失败→RangeError；entry/metadata 表 zlib 损坏→throw；metadata type 未知→UnreachableError；compression 值未知→Error('unknown compression value')；ZLIB_HEADERLESS/ZSTD 条目→Error('unsupported compression type')；GDEFLATE 解压失败→Error('gdeflate error: <code>')；tobj 未知 imageFormat→Error('unknown image format <n>')；跳过 metadata 被引用→assertExists 抛错；dispose 后读→EBADF。
- 依据：scs-archive.ts 全文。
- 验收：T13、T04。

### REQ-PARSER-ERR-003 SII 层矩阵
文件不存在→Error('<path> does not exist')；3nk 头长度<5→Error()；lex 错误→logger.error+lexErrors→throw；parse 错误→logger.error+上下文行+parseErrors→throw；schema 校验失败→logger.error+console.log(json)+errorsText→throw；未知值形状/数字/二进制浮点不可解析→Error(...)。
- 依据：convert-sii-to-json.ts:9-74；sii-visitors.ts:109-113,170-190。
- 验收：T05、T18。

### REQ-PARSER-ERR-004 二进制层矩阵
pmg version!=21 / magic!=gmP → logger.error+throw；ppd version!=25 → logger.error+throw；dds magic/size/fourCc 错 → logger.error+throw。
- 依据：model-pmg-parser.ts:23-33；prefab-ppd-parser.ts:283-289；dds-parser.ts:35-102。
- 验收：T09、T10、T06。

### REQ-PARSER-ERR-005 def 层矩阵
必需目录缺失→throw；include 根文件缺失/解析失败→throw；city/country 记录数 !=1→throw；include 前缀未知（不可达）→throw；dlc guard 未知→warn+0；def/world 前缀未知（不可达）→throw；prefab ppd 缺失→warn+skip；prefab polygon 的 pmg 缺失→warn（继续）；model pmg 缺失→warn+skip；ferry positions/directions 不一致→warn+skip；ferry start != token→skip；achievements 无匹配 keys→warn+continue；assert 数据假设失败→throw。
- 依据：def-parser.ts 全文。
- 验收：T7。

### REQ-PARSER-ERR-006 sector 层矩阵
version!=907→首次两条 warn+继续；尾部字节→logger.error+throw；未知 item tag/子版本→adapter throw；ignoreNodeUids 命中→过滤；重复 node uid→丢弃后出现者；未知 item 类型（已定义）→default undefined。
- 依据：sector-parser.ts；map-files-parser.ts:198-224。
- 验收：T14、T8。

### REQ-PARSER-ERR-007 装配层矩阵
引用 token 缺失→warn 继续；引用 node 缺失→最终 assertExists throw；Prefab 无 def→warn+丢弃；Model 非 building 且非 vegetation→忽略；Sign 无文本→不输出；Ferry 无 sector item→warn+跳过；Ferry connection 目标不存在→过滤；Company 无 icon→noPoiCompanies+不输出；Company 无 prefab uid→warn+不输出；无 company spawn→节点兜底+fallback 告警；公司名未知→warn+token 作 label；MapOverlay Road token 空/未知→忽略（未知告警）；Landmark 无 l10n→warn+label ''；Cutscene 无 l10n→warn+label ''；POI default→UnreachableError；map png 非方形→assert throw；map4k 冲突→throw；mileage 节点不存在→debug 保持。
- 依据：map-files-parser.ts 全文。
- 验收：T8。

### REQ-PARSER-ERR-008 图标管线矩阵
三组 material 目录缺失→Preconditions throw；.mat 空对象→skip；无 effect/material→warn skip；effect 内两种 rfx 都无→assertExists throw；tobj 缺失→warn skip；非过滤文件→忽略。
- 依据：map-files-parser.ts:339-453。
- 验收：T8、T23。

### REQ-PARSER-ERR-009 CLI 层矩阵
缺参/非法 mode→yargs 错误+exit 1；inputDir 不可读→readdirSync throw；无必需 .scs→parseVersionSii assertExists throw；outputDir 创建失败→throw；dryRun→不写；写失败→throw。
- 依据：index.ts；map-files-parser.ts:97-149。
- 验收：T22/T24（缺口 G-01/G-03）。

### REQ-PARSER-ERR-010 部分输出语义
index.ts 在 parseMapFiles 完全成功后才写文件（先创建 outputDir），解析阶段抛错不产生半套输出；写阶段中途抛错可能留下部分文件（无原子写）。
- 依据：index.ts:103-135。
- 验收：缺口 G-14。

### REQ-PARSER-ERR-011 空消息 Error 清单（可诊断性）
多处 Error()（convert-sii-to-json parse/validate、parseSector 尾部字节、parseSectorFiles mbd/key、def 多条目/未知前缀、prefab-ppd 版本、dds）仅靠前置 logger.error 提供上下文。P3 实现应给出等价可读错误（CLEANUP-017）。
- 验收：T05/T07/T08/T14（抛错，不校验消息）。

### REQ-PARSER-ERR-012 退出码约定
成功 0；参数错误 1（yargs）；未捕获异常 1（Node 默认）；信号按 OS。无自定义退出码。
- 验收：T22 等。

### REQ-PARSER-ERR-013 缺省/回退值总表
city.population=0；cargo.fragility=0；cargo.unitLoadTime=0；sign.category=''；company 补全 dlcGuard=0；l10n 缺 key→原名；landmark/viewpoint label=''；ferry label 回退 name；mileage nameVariants=[]；未知 dlc guard=0；未知 road size→lanes 0/1、offset 0；未定义字段省略。
- 验收：T7/T8/T10。

### REQ-PARSER-ERR-014 断言清单（数据假设，失败即抛）
SCS isValid/元数据存在/目录 metadata/PlainMeta 假设；DDS header size；PMG/PPD 版本/签名；SII include 文件存在；def 必需目录；city/country 单条目；company/photo_album/locale 目录；en_us locale；map 目录/唯一 .mbd/usa|europe；sector 根/baseFile 存在/read；sector 尾部；referenced node 存在；map png 方形；icons 目录存在。
- 验收：各错误用例。

### REQ-PARSER-ERR-015 平台相关错误
Windows 路径分隔符（untildify 支持 / 与 \）、fs 差异由 Node 处理，P1 未在 Windows 验证；native addon 需各平台构建。
- 验收：P6 CI。

### REQ-PARSER-ERR-016 错误日志级别
可恢复→warn；解析失败→error；debug/trace 仅调试；NODE_ENV=test 时仅 warn 以上可见（LOG-002）。
- 验收：T26。

### REQ-PARSER-ERR-017 恢复策略汇总
单文件/单条目错误尽量 warn+skip；结构级/必需依赖错误直接 throw；不吞异常，最终"进程非 0 或完整产物"二选一。
- 验收：覆盖矩阵。

### REQ-PARSER-ERR-018 建议的 P2 分级
未知 compression type 直接失败视为 P5 真实数据风险（CLEANUP-005）；空消息/引用检查不一致列入清理候选（CLEANUP-013/017）。
- 验收：P2 评审。

## 13. REQ-PARSER-LOG — 日志/进度/非功能

### REQ-PARSER-LOG-001 日志器结构
- 行为：logger = consola 实例；内部 _logger=createConsola({formatOptions:{compact:true,colors:true,date:false}})（默认 reporters）；导出 logger=createConsola({reporters:[{log(logObj){ if level===warn → _logger.log(colors.yellow('⚠'), ...args)；else if level===error → _logger.log(colors.red('✖'), ...args)；else _logger.log(logObj)；}}]})。
- 依据：logger.ts:1-25。
- 验收：T26。

### REQ-PARSER-LOG-002 日志级别
- 行为：consola 默认 level=info(3)；NODE_ENV=test 时降为 warn(1)（probe 验证）；CONSOLA_LEVEL 可覆盖（consola 行为）；因此测试环境 info/debug 被过滤。
- 依据：logger.ts；consola core；probe。
- 验收：T26。

### REQ-PARSER-LOG-003 进度条
- 见 CLI-014。验收：无格式断言（G-04）。

### REQ-PARSER-LOG-004 性能/资源
- 行为（现状）：所有归档 fd 常开、全量读取到内存；sector 逐文件读整块；每个 tobj parseDds 一次；ferry 连接 O(F×C) 重复解析；road split O(S×R×D)。真实 ~341MB 数据可完成（P1 基线）。
- 依据：实现；02-baseline.md。
- 验收：缺口 G-15。

### REQ-PARSER-LOG-005 确定性
- 行为：同输入/归档顺序/文件 listing 顺序 → 同输出（浮点原样、无时间戳/随机数）；输出依赖 readdir 顺序与归档顺序。
- 依据：index.ts:95-101；SER-05。
- 验收：T8（同 fixture）。

### REQ-PARSER-LOG-006 安全/只读
- 行为：不联网、不写 -o 以外路径、不读用户目录（除 -i 展开路径）。
- 验收：P1 测试（mock/临时目录）。

### REQ-PARSER-LOG-007 跨平台路径
- 行为：path.join 拼接；~ 展开支持 / 与 \；无其他 OS 分支。
- 依据：index.ts:14-16,95-101。
- 验收：T22/T24。

## 14. REQ-PARSER-CLEANUP — 缺陷/风险 → P2 清理候选

> 以下均来自 P1 代码勘察与测试（未修改源码）。P2 需逐项决定：列入需求（保持行为）/修复（行为变更，需 P5 回归证据）/删除（Go 版不实现）。优先级：P0=影响正确性，P1=影响健壮性/可维护性，P2=可诊断性/性能。

### REQ-PARSER-CLEANUP-001 prefab-ppd 日志变量用错（P2）
- 现状：offset 表未知时 logger.warn('unknown road size', roadSize)（prefab-ppd-parser.ts:382），应为 roadOffset。
- 期望：日志打印实际未知的 offset 值。
- 影响：调试误导，无行为影响。依据：T10 未断言日志。

### REQ-PARSER-CLEANUP-002 mileage target 坐标 truthiness 判空（P0）
- 现状：map-files-parser.ts:1094 用 (target.x && target.y) 判断"已有位置"，坐标 0（合法的 easting/southing=0）会被当作缺失 → 若存在 nodeUid 会改用节点位置，否则保持未解析（输出缺 x/y）。
- 期望：显式判断 x != null && y != null（或 Number.isFinite）。
- 影响：真实数据若存在 0 坐标目标会输出错误位置/缺失位置。依据：types.ts:136-146 MileageTarget 可选 x/y；P1 测试仅覆盖非零坐标（T8）。建议 P2 写 REQ-BUG 并在 P5 用真实数据核验。

### REQ-PARSER-CLEANUP-003 模块级可变状态跨调用泄漏（P1）
- 现状：map-files-parser.ts:256 unknownScsSources（Set）与 sector-parser.ts:602 versionWarnings（Set）是模块级状态，跨 parseMapFiles/parseSector 调用累积（告警去重与集合内容会带上一次调用的历史）。
- 期望：按顶层调用作用域隔离（或明确"同进程只解析一次"约束）。
- 影响：CLI 单次无影响；若 Go 版 server/launcher 复用解析逻辑或测试并行调用，行为不确定。依据：T8/T14（顺序依赖）、报告 §5。

### REQ-PARSER-CLEANUP-004 logger warn/error 转调 _logger.log 的语义偏差（P1）
- 现状：logger.ts:14-21 把 warn/error 转成 _logger.log(colors…)，导致：输出走 _logger 的默认 reporter（stdout），而非 stderr；且受 _logger 的 level 过滤（NODE_ENV=test 时 _logger level 亦为 1，warn 通过但 info 被吞）。
- 期望：warn/error 保持 stderr 与级别语义，或文档化安装版行为。
- 影响：日志可观测性；P5 行为对照时日志流不作为契约但影响排障。依据：T26（仅覆盖 reporter 分支）。

### REQ-PARSER-CLEANUP-005 scs-archive 不支持 ZLIB_HEADERLESS/ZSTD（P0/P5 风险）
- 现状：compression 2/4 在读取时抛 'unsupported compression type'（scs-archive.ts:513-518）。真实 SCS 数据当前（ATS 1.x hashfs v2）以 0/1/3 为主，但未来/其他版本可能使用；一旦遇到直接失败。
- 期望：P2 明确支持范围；P5 用真实全量 .scs 验证；若不支持则需求显式声明并给出可恢复策略（跳过该条目而非整图失败）。
- 依据：报告 §5；P1 未用真实 .scs 验证（测试为合成归档）。

### REQ-PARSER-CLEANUP-006 def-parser 直接 console.warn（P2）
- 现状：限速数组长度不匹配时用 console.warn（def-parser.ts:427），与 logger 体系不一致（不受日志级别/格式控制，输出到 stderr）。
- 期望：改为 logger.warn。
- 依据：T7（执行到该分支，未断言输出）。

### REQ-PARSER-CLEANUP-007 sii-schemas 死变量 + ajv 重复编译（P2/P1 性能）
- 现状：sii-schemas.ts:110-113 附近 null_ 仅被 mileage position 使用，但另有未使用声明；convertSiiToJson 每次调用 ajv.compile(schema)（convert-sii-to-json.ts:65），大目录（数万个 .sii/.mat/.sui）重复编译 schema；dataType 关键字在非 bigint 场景每次 ajv.compile({type})（sii-schemas.ts:15-18）无缓存。
- 期望：compile 结果按 schema 缓存；自定义关键字复用编译表。
- 影响：解析耗时/内存（真实数据 341MB 级）。依据：P1 未测性能（缺口 G-15）。

### REQ-PARSER-CLEANUP-008 def-parser 断言对新数据脆弱（P0/P5）
- 现状：toLaneSpeedClass 对未知 lane speed class assert 失败（def-parser.ts:410-414）；achievements 的 assert(!!cityName !== !!countryName)（:872）与 assert(!!sources !== !!targets)（:905）；city/country 必须恰好 1 条记录（:366,:384）。
- 期望：明确需求（遇到未知类别/数据形态时是降级还是失败）；Go 版给出可对齐的错误模型。
- 影响：游戏更新/新 DLC 可能导致 parser 硬失败。依据：T7、报告 §5。

### REQ-PARSER-CLEANUP-009 sector-parser 死代码 isBitSetU32（P1）
- 现状：sector-parser.ts:954-958 未使用、未 export，所有调用点被注释（:944-950）。P1 已按死代码申请豁免（functions/statements/lines）。
- 期望：P2 删除或作为正式能力接入（node flags 的 vehicle-type 位）。
- 依据：coverage-exemptions（lead 已写入）、报告 §1.1。

### REQ-PARSER-CLEANUP-010 不可达防御分支清单（P2）
- 现状：def-parser.ts:178-180/258-260 的 else-throw（正则与 startsWith 双重判断）、map-files-parser.ts:194-196 isNaN（正则限定数字）、:281-282 withDlcGuard default、:922-923 POI default；这些在正常数据下不可达（P1 用受控 stub 强制覆盖）。
- 期望：删除或在需求中显式声明为"不可达防御代码"。
- 依据：报告 §5；P1 测试 T7/T8 的 forced 用例。

### REQ-PARSER-CLEANUP-011 routes 循环重复解析（P1 效率/潜在 bug）
- 现状：def-parser.ts:318-325 对每个匹配 /^route\.(\w+\.)?sii$/ 的文件都重新 convertSiiToJson('def/route.sii')，且忽略循环变量 f（若存在多个 route 文件会重复解析同一路径多次）。
- 期望：只解析一次 'def/route.sii'（或按 f 解析），与文件名语义一致。
- 影响：多文件时输出仍正确（幂等 set），但重复 I/O。依据：T7（单 route.sii）。

### REQ-PARSER-CLEANUP-012 FerryConnection.distance 单位未定（P2）
- 现状：types.ts:96 注释 "in... 100s of meters?"；parser 原样输出，未换算。
- 期望：P2 从游戏数据/文档确定单位并写入需求；当前需求记录"原始值，单位未确认"。
- 依据：T7/T8。

### REQ-PARSER-CLEANUP-013 引用检查不一致（P1）
- 现状：checkReference 对 token 引用只 warn（map-files-parser.ts:1201-1226）；但 node 引用在 warn 后被加入 referencedNodeUids，最终 assertExists 抛错（:1111-1119）。同类"引用缺失"表现为警告 vs 硬失败两种严重度。
- 期望：统一策略（全部 warn+保留/全部失败），并在需求中明确哪些引用必须存在。
- 依据：报告 §5；T8（node 引用均存在）。

### REQ-PARSER-CLEANUP-014 TOBJ BGRA pitch 启发式/DDS 未压缩对齐假设（P1）
- 现状：scs-archive.ts:589-642 用 closestPowerOf2 + factor 猜测 pitch，数据不完整时静默截断；dds-parser.ts:56-96 未压缩 BGRA 路径假设像素数据长度是 4 的倍数（否则读到 undefined/NaN）。
- 期望：P2 记录真实数据覆盖情况；P5 用真实 icon 数据对照输出 PNG 像素（建议黄金样本）。
- 依据：T06/T13。

### REQ-PARSER-CLEANUP-015 prefab polygon 的 PMG 解析被注释（P2）
- 现状：def-parser.ts:628-633 PMG 解析结果被注释掉，只做存在性告警；polygon prefab 无高度信息。
- 期望：明确是否需要 PMG 高度（影响地图 footprint/轮廓）；若需要则 P2 写需求。
- 依据：T7（p1 polygon+pmg 路径）。

### REQ-PARSER-CLEANUP-016 RoadLook 运行期字段与类型不一致（P2）
- 现状：def-parser.ts:775-787 输出对象含 name，但 types.ts:478-485 的 RoadLook 类型无 name；JSON 实际包含 name（TS 类型漏声明）。
- 期望：P2 接口文档补 name 字段（或确认消费方不依赖）。
- 依据：T7（roadLook 断言未含 name）、T8（roadLooks 长度）。

### REQ-PARSER-CLEANUP-017 throw new Error() 空消息（P2）
- 现状：多处（convert-sii-to-json、map-files-parser、def-parser、prefab-ppd-parser、dds-parser）抛 Error() 无消息，仅靠前置 logger.error。
- 期望：P3 Go 实现给出等价可读错误（不改变退出码语义）；需求记录"错误消息不构成契约"。
- 依据：ERR-011。

### REQ-PARSER-CLEANUP-018 全量内存/IO 与 N 方复杂度（P2）
- 现状：所有归档 fd 常开；entry/metadata/文件数据全读；ferry 连接 O(F×C) 重复解析；road split O(S×R×D)。
- 期望：P2 记录性能预算（真实数据 341MB 级可完成）；P6 三平台 CI 加基准。
- 依据：LOG-004；缺口 G-15。

---

## 15. 附录

### 附录 A — ItemType 数值表（来自 libs/map/constants.ts:426-460）
| 值 | 名称 | parser 是否转换输出 |
|---|---|---|
| 1 | Terrain | 仅海拔/分割 |
| 2 | Building | 仅 compound 输出（scheme20） |
| 3 | Road | 是 |
| 4 | Prefab | 是 |
| 5 | Model | 是（仅 def 认定建筑） |
| 6 | Company | 是 |
| 7 | Service | 否 |
| 8 | CutPlane | 否 |
| 9 | Mover | 否 |
| 11 | NoWeather | 否 |
| 12 | City | 是 |
| 13 | Hinge | 否 |
| 18 | MapOverlay | 是 |
| 19 | Ferry | 是 |
| 21 | Sound | 否（未定义 variant） |
| 22 | Garage | 否 |
| 23 | CameraPoint | 否 |
| 34 | Trigger | 是 |
| 35 | FuelPump | 否 |
| 36 | Sign | 是（有文本） |
| 37 | BusStop | 否 |
| 38 | TrafficRule | 否 |
| 39 | BezierPatch | 否 |
| 40 | Compound | 子项递归（model/building/curve） |
| 41 | TrajectoryItem | 是（offer_point） |
| 42 | MapArea | 是 |
| 43 | FarModel | 否 |
| 44 | Curve | 仅 compound 输出 |
| 45 | CameraPath | 否 |
| 46 | Cutscene | 是 |
| 47 | Hookup | 否 |
| 48 | VisibilityArea | 否 |
| 49 | Gate | 否 |

### 附录 B — 二进制 token / uint64 编码
- uint64le：8 字节小端无符号（restructure-helpers.ts:15-27）。
- token64：8 字节小端整数 n → 反复取 n % 38 的字母、n /= 38，直到 n=0；字母表 = \u0000 + '0123456789abcdefghijklmnopqrstuvwxyz_'（长度 38，索引 0 为 NUL，最后为 '_'）；结果字符串中去掉所有 \u0000（restructure-helpers.ts:50-78）。例：0 → ''；37 → '_'；'hello' 对应的 n 解码为 '5ccrrzolp0'（T11）。
- uint64String：8 字节小端长度 N + N 字节 UTF-8；N=0 → ''（restructure-helpers.ts:80-98）。
- 浮点：float3/float4 = float32 小端数组（restructure-helpers.ts:6-7）；Reserved 字段读取后丢弃。

### 附录 C — 输出枚举取值
- MapAreaColor：0 Road、1 Light、2 Dark、3 Green、4 NavRed、5 NavGreen、6 NavBlue、7 NavYellow、8 NavPurple（constants.ts:351-377）。
- MapOverlayType：0 Road、1 Parking、4 Landmark（constants.ts:405-424）。
- SpawnPointType：0 None、1 TrailerPos、2 UnloadEasyPos、3 GasPos、4 ServicePos、5 TruckStopPos、6 WeightStationPos、7 TruckDealerPos、8 Hotel、9 Custom、10 Parking、11 Task、12 MeetPos、13 CompanyPos、14 GaragePos、15 BuyPos、16 RecruitmentPos、17 CameraPoint、18 BusStation、19 UnloadMediumPos、20 UnloadHardPos、21 UnloadRigidPos、22 WeightCatPos、23 CompanyUnloadPos、24 TrailerSpawn、25 LongTrailerPos（constants.ts:463-490）。
- TrafficSemaphoreType：0 Profile、1 ModelOnly、2 TrafficLight、3 TrafficLightMinor、4 TrafficLightMajor、5 BarrierManualTimed、6 BarrierDistance、7 TrafficLightBlockable、8 BarrierGas、9 TrafficLightVirtual、10 BarrierAutomatic（constants.ts:492-505）。
- LaneSpeedClass：localRoad、dividedRoad、freeway、expressway、motorway、slowRoad（constants.ts:534-543）。

### 附录 D — 源码索引（实现位置 → REQ 章节）
| 源文件 | 主要 REQ |
|---|---|
| src/packages/clis/parser/index.ts | CLI-001..015, OUT-001..003 |
| .../game-files/scs-archive.ts | SCS-001..026, ADDON-001..004 |
| .../game-files/combined-entries.ts | SCS-021 |
| .../game-files/convert-sii-to-json.ts | SII-001..003, JSON-012 |
| .../game-files/sii-parser.ts | SII-004..014 |
| .../game-files/sii-visitors.ts | JSON-001..011, SII-010/011 |
| .../game-files/sii-schemas.ts | SCH-001..021 |
| .../game-files/dds-parser.ts | BIN-017..021 |
| .../game-files/model-pmg-parser.ts | BIN-001/002 |
| .../game-files/prefab-ppd-parser.ts | BIN-003..016 |
| .../game-files/sector-parser.ts | SEC-001..027 |
| .../game-files/def-parser.ts | DEF-001..032 |
| .../game-files/map-files-parser.ts | CLI-012/014, DEF-030, SEC-001, BIN-022..025, ASM-001..025, OUT-001..027 |
| .../game-files/restructure-helpers.ts | 附录 B |
| .../logger.ts | LOG-001/002 |
| packages/libs/map/types.ts | OUT-004..027 |
| packages/libs/io/write.ts | OUT-003, SER-01..06 |
| packages/libs/map/constants.ts | DEF-003/008, SEC-013/015, 附录 A/C |
| packages/libs/base/{geom,map,precon,assert}.ts | ASM-006/017/019, ERR-014 |

### 附录 E — 未决问题（需 lead/P2 评审）
1. **G-01** yargs 参数校验行为（缺参/非法 choices 的 stderr 文本与退出码）无 P1 测试；P3 需要"参数错误 = 非 0 且不解析"的测试。
2. **G-02** --help/--version 文本未断言（UI 文本，低风险）。
3. **G-03** 输入目录不可读/不存在行为未测（Node 行为，低风险）。
4. **G-04** 进度条格式未断言；P5 是否作为契约待定（建议不作为契约）。
5. **G-05** PPD 空数组指针为 0（NULL）时行为未定义/会 TypeError；真实数据是否可能出现？P2 需确认真实 .ppd 最小文件（建议 Go 版对 NULL 返回空数组）。
6. **G-06** SDF 平滑只有 PNG 头断言，缺精确像素黄金样本（建议 P2/P5 加真实 icon 对照）。
7. **G-07** 图标 material 目录缺失时行为无测试（会 throw；是否要降级？待 P2 决定）。
8. **G-08** SimpleItemStruct 中 16+ 未转换 item 类型（Service/Mover/NoWeather/Hinge/Garage/...）没有 P1 fixture 解码测试（P1 只覆盖被消费类型与若干 compound 子项）；P3 是否要求解析全部类型？
9. **G-09** sector 未知 tag/子版本错误路径无直接测试（adapter 行为）。
10. **G-10** toMapPosition 真实数值无 P1 断言（P1 mock 掉了）；P2/P5 需用真实 prefab 数据做黄金样本。
11. **G-11** 引用节点缺失（warn 后 assertExists 抛错）无直接测试。
12. **G-12** 完全空 def+sector 组合无专门测试（P1 测试均含最小数据）。
13. **G-13** 输出字段白名单未逐字段断言（可加强）。
14. **G-14** 写文件中途失败的半成品语义未测。
15. **G-15** 性能/内存无基准（真实 341MB 数据）；P2 需给性能预算，P6 三平台 CI 加基准。
16. **G-16** 真实 .scs 数据（非合成）未在 P1 测试中使用；P5 必须用真实归档做黄金对照（特别是 hashfs v2 metadata/压缩/tobj 变体）。
17. **G-17** FerryConnection.distance 单位未确认（CLEANUP-012）。
18. **G-18** CLEANUP-002（mileage 0 坐标）是否需要成为 REQ-BUG（P5 回归验证）。

