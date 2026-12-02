# TRACEABILITY-PARSER — REQ ↔ 源码 ↔ P1 测试 追踪矩阵

> 状态：**P2 提前调研草案（REQ-PARSER v0.1 配套）**。本文件由 REQ-PARSER.md 的“依据/验收”字段自动抽取生成，保证与需求正文一致（生成脚本一次性使用，未入库）。
> 生成日期：2026-12-03；REQ 正文：./REQ-PARSER.md；P1 证据：docs/refactor/reports/wp-4-parser.md（提交 2c387fd，parser gate 17/17）。
>
> P1 的验证形式是“文件级 4 项覆盖率 100% + 具体断言用例”，并非每个 REQ 都有同名测试；矩阵给出每个 REQ 至少一个测试归属与源码位置。标注为 P2 的条目（CLEANUP/部署/平台要求）无 P1 验收测试，属预期。

## 1. 测试别名（P1 parser 测试文件）

| 别名 | 测试文件（src/packages/clis/parser/ 下） | 用例数 |
|---|---|---|
| T01 | game-files/tests/binary-parser-adapter.test.ts | 12 |
| T02 | game-files/tests/binary-parser-adapter-extra.test.ts | 4 |
| T03 | game-files/tests/binary-parser.test.ts | 2 |
| T04 | game-files/tests/combined-entries.test.ts | 5 |
| T05 | game-files/tests/convert-sii-to-json.test.ts | 9 |
| T06 | game-files/tests/dds-parser.test.ts | 6 |
| T07 | game-files/tests/def-parser.test.ts | 7 |
| T08 | game-files/tests/map-files-parser.test.ts | 14 |
| T09 | game-files/tests/model-pmg-parser.test.ts | 3 |
| T10 | game-files/tests/prefab-ppd-parser.test.ts | 4 |
| T11 | game-files/tests/restructure-helpers.test.ts | 6 |
| T12 | game-files/tests/scs-archive-native-dir.test.ts | 1 |
| T13 | game-files/tests/scs-archive.test.ts | 18 |
| T14 | game-files/tests/sector-parser.test.ts | 5 |
| T15 | game-files/tests/sii-parser-extra.test.ts | 4 |
| T16 | game-files/tests/sii-parser.test.ts | 10 |
| T17 | game-files/tests/sii-schemas.test.ts | 4 |
| T18 | game-files/tests/sii-visitors-extra.test.ts | 8 |
| T19 | game-files/tests/sii-visitors.test.ts | 4 |
| T20 | tests/index-all.test.ts | 1 |
| T21 | tests/index-defs.test.ts | 1 |
| T22 | tests/index-dry-run.test.ts | 1 |
| T23 | tests/index-icons.test.ts | 1 |
| T24 | tests/index-no-home.test.ts | 1 |
| T25 | tests/index-unreachable.test.ts | 1 |
| T26 | tests/logger.test.ts | 3 |

总计：26 个测试文件 / 135 个用例（P1 全绿；tsc -b 通过）。

## 2. REQ ↔ 源码 ↔ P1 测试矩阵

| REQ | 摘要 | 源码依据 | 主要 P1 测试 |
|---|---|---|---|
| REQ-PARSER-CLI-001 | 参数 -i, --inputDir（必填） | src/packages/clis/parser/index.ts:33-40。 | T22, T20, T21, T23 |
| REQ-PARSER-CLI-002 | 参数 -o, --outputDir（必填） | index.ts:41-48,109-112。 | T20, T21, T23 |
| REQ-PARSER-CLI-003 | 参数 --includeDlc（布尔，默认 true） | index.ts:58-63,95-101；过滤集合 map-files-parser.ts:78-82,83-96。 | T21 |
| REQ-PARSER-CLI-004 | 参数 -m, --mode（choices: defs / icons / all，默认 all） | index.ts:64-71；map-files-parser.ts:100-140。 | T20, T21, T23 |
| REQ-PARSER-CLI-005 | 参数 --dryRun（布尔，默认 false） | index.ts:72-77,104-107。 | T22, T24 |
| REQ-PARSER-CLI-006 | ~ 展开规则 | index.ts:14-16。 | T22, T24 |
| REQ-PARSER-CLI-007 | 输入 .scs 发现规则 | index.ts:95-101。 | T22 |
| REQ-PARSER-CLI-008 | 归档过滤与优先级 | map-files-parser.ts:78-96。 | T22, T21 |
| REQ-PARSER-CLI-009 | 输出布局 | index.ts:109-135,141-164；version 字段规则 sii-schemas.ts:136-146。 | T20, T21, T23 |
| REQ-PARSER-CLI-010 | 退出码与输出流 | index.ts:119（模块加载即调用 main）；无 try/catch。 | T25, T22, T24 |
| REQ-PARSER-CLI-011 | 帮助/用法文本 | index.ts:29-33。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLI-012 | map 名的确定规则（重要） | map-files-parser.ts:97-140,141-149,456-460；index.ts:114-129。 | T20, T23, T21, T08 |
| REQ-PARSER-CLI-013 | 输入目录不可读 | index.ts:95-97。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLI-014 | 进度输出 | map-files-parser.ts:171-179,1021-1029,1085。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLI-015 | 日志输出 | logger.ts:1-25；consola 行为（node_modules/consola）。 | T26 |
| REQ-PARSER-SCS-001 | 支持的容器格式 | scs-archive.ts:205-213；combined-entries.ts:14-24。 | T13, T04 |
| REQ-PARSER-SCS-002 | 归档文件头 FileHeader | scs-archive.ts:22-36,189-199。 | T13 |
| REQ-PARSER-SCS-003 | 表读取与压缩语义 | scs-archive.ts:348-365,221-241。 | T13 |
| REQ-PARSER-SCS-004 | entry 表 | scs-archive.ts:221-231。 | T13 |
| REQ-PARSER-SCS-005 | EntryHeader 布局（16 字节） | scs-archive.ts:38-45,374-436。 | T13 |
| REQ-PARSER-SCS-006 | metadata 表寻址 | scs-archive.ts:253-346。 | T13 |
| REQ-PARSER-SCS-007 | metadata type 枚举 | scs-archive.ts:47-60,253-346。 | T13 |
| REQ-PARSER-SCS-008 | PlainMeta 布局（16 字节） | scs-archive.ts:141-160。 | T13 |
| REQ-PARSER-SCS-009 | ImageMeta 布局（8 字节） | scs-archive.ts:90-105。 | T13 |
| REQ-PARSER-SCS-010 | SampleMeta 布局（4 字节） | scs-archive.ts:107-126。 | T13 |
| REQ-PARSER-SCS-011 | PmaInfoMeta（32B）/ PmgInfoMeta（8B） | scs-archive.ts:128-139,404-427。 | T13 |
| REQ-PARSER-SCS-012 | 未知 metadata type → 异常 | scs-archive.ts:312-314（default）；precon.ts:3-7。 | T13 |
| REQ-PARSER-SCS-013 | 压缩类型枚举（metadata 解码阶段） | scs-archive.ts:62-88,141-160。 | T13 |
| REQ-PARSER-SCS-014 | 文件数据读取：压缩语义 | scs-archive.ts:509-561。 | T13 |
| REQ-PARSER-SCS-015 | GDEFLATE 数据布局与解压算法 | scs-archive.ts:501-507,540-559。 | T13 |
| REQ-PARSER-SCS-016 | 目录条目 | scs-archive.ts:374-402,683-711。 | T13 |
| REQ-PARSER-SCS-017 | 普通文件条目与 metadataCount 规则 | scs-archive.ts:374-436。 | T13 |
| REQ-PARSER-SCS-018 | TOBJ 条目（metadataCount=3） | scs-archive.ts:569-676。 | T13 |
| REQ-PARSER-SCS-019 | TOBJ BGRA（91/88）pitch 修补算法 | scs-archive.ts:589-642。 | T13 |
| REQ-PARSER-SCS-020 | 路径哈希与查找键 | scs-archive.ts:367-372；combined-entries.ts:26-51。 | T13, T04 |
| REQ-PARSER-SCS-021 | CombinedEntries 多归档合成 | combined-entries.ts:11-71。 | T04 |
| REQ-PARSER-SCS-022 | 生命周期 | scs-archive.ts:189-199,215-219；map-files-parser.ts:126-137。 | T13, T08 |
| REQ-PARSER-SCS-023 | parseEntries 前置条件与缓存 | scs-archive.ts:211-219。 | T13 |
| REQ-PARSER-SCS-024 | 原生 addon 加载优先级 | scs-archive.ts:11-31。 | T12 |
| REQ-PARSER-SCS-025 | 归档内未使用字段 | scs-archive.ts:22-45,107-126。 | T13 |
| REQ-PARSER-SCS-026 | 非 .scs 输入防护 | scs-archive.ts:189-213；combined-entries.ts:14-24。 | T13, T04 |
| REQ-PARSER-SII-001 | 输入解码 | convert-sii-to-json.ts:15-37。 | T16, T19 |
| REQ-PARSER-SII-002 | 3nk 加密文件检测与解密 | convert-sii-to-json.ts:23-38。 | T05 |
| REQ-PARSER-SII-003 | localization.sui / photoalbum.sui 特殊包装 | convert-sii-to-json.ts:39-48。 | T05 |
| REQ-PARSER-SII-004 | SII 词法 token 集（按优先级） | sii-parser.ts:9-79。 | T16, T15, T19 |
| REQ-PARSER-SII-005 | 注释与空白 | sii-parser.ts:75-79；T16#parses files with comments。 | T16 |
| REQ-PARSER-SII-006 | 语法规则（CST 解析器） | sii-parser.ts:102-180。 | T16, T15, T19 |
| REQ-PARSER-SII-007 | 对象头形式 | sii-parser.ts:147-165；sii-visitors.ts:29-37。 | T16, T19 |
| REQ-PARSER-SII-008 | 属性与数组索引 | sii-visitors.ts:60-95。 | T16, T19 |
| REQ-PARSER-SII-009 | 属性值类型与 JSON 映射 | sii-visitors.ts:73-113,170-190。 | T16, T18 |
| REQ-PARSER-SII-010 | 数字字面量边界 | sii-parser.ts:43-48；sii-visitors.ts:78-86。 | T16, T18 |
| REQ-PARSER-SII-011 | include 指令 | sii-parser.ts:103-106；sii-visitors.ts:116-118,126-148。 | T16, T18 |
| REQ-PARSER-SII-012 | 解析结果结构 | sii-parser.ts:221-232。 | T16, T15 |
| REQ-PARSER-SII-013 | 词法/语法错误 | sii-parser.ts:221-232；convert-sii-to-json.ts:50-62。 | T15 |
| REQ-PARSER-SII-014 | token64 语义（SII 侧） | restructure-helpers.ts:50-78（仅二进制用）；sii-visitors.ts:92-93。 | T11, T16 |
| REQ-PARSER-JSON-001 | 根键 snake→camel | sii-visitors.ts:29-37,153-155。 | T19, T18 |
| REQ-PARSER-JSON-002 | 对象合并 | sii-visitors.ts:29-71。 | T16, T19 |
| REQ-PARSER-JSON-003 | 元组顺序 | sii-visitors.ts:94-104。 | T18, T16 |
| REQ-PARSER-JSON-004 | 字符串转义 | sii-visitors.ts:157-168。 | T19 |
| REQ-PARSER-JSON-005 | 数字解析与 bigint 阈值 | sii-visitors.ts:78-86,170-176。 | T18 |
| REQ-PARSER-JSON-006 | 二进制浮点解析 | sii-visitors.ts:178-190。 | T18, T19 |
| REQ-PARSER-JSON-007 | 十六进制字面量 | sii-visitors.ts:89-91。 | T18 |
| REQ-PARSER-JSON-008 | 未知值形状 | sii-visitors.ts:109-113。 | T18 |
| REQ-PARSER-JSON-009 | include 忽略 | sii-visitors.ts:116-118。 | T18 |
| REQ-PARSER-JSON-010 | include 路径收集 | sii-visitors.ts:126-148。 | T18 |
| REQ-PARSER-JSON-011 | 转换器入口 | sii-visitors.ts:19-27,150。 | T19, T18 |
| REQ-PARSER-JSON-012 | 错误日志与抛出（convertSiiToJson 层） | convert-sii-to-json.ts:9-74。 | T05 |
| REQ-PARSER-SCH-001 | ajv 实例配置 | sii-schemas.ts:1-5,20-33。 | T17 |
| REQ-PARSER-SCH-002 | dataType 关键字（bigint 支持） | sii-schemas.ts:6-19。 | T17 |
| REQ-PARSER-SCH-003 | token 描述符与 transform | sii-schemas.ts:112-120。 | T17 |
| REQ-PARSER-SCH-004 | 通用组合子语义（所有 schema 共享） | sii-schemas.ts:35-118。 | T17 |
| REQ-PARSER-SCH-005 | VersionSii | sii-schemas.ts:127-146。 | T17 |
| REQ-PARSER-SCH-006 | AnySii | sii-schemas.ts:123-125。 | T05 |
| REQ-PARSER-SCH-007 | RouteSii / OversizeOfferSii | sii-schemas.ts:148-183。 | T07 |
| REQ-PARSER-SCH-008 | AchievementsSii（12 个子记录） | sii-schemas.ts:140-408。 | T07 |
| REQ-PARSER-SCH-009 | IconMat | sii-schemas.ts:410-447。 | T19, T16 |
| REQ-PARSER-SCH-010 | LocalizationSii | sii-schemas.ts:449-470。 | T05, T07 |
| REQ-PARSER-SCH-011 | FerrySii | sii-schemas.ts:472-490。 | T07 |
| REQ-PARSER-SCH-012 | CompanySii | sii-schemas.ts:492-499。 | T07 |
| REQ-PARSER-SCH-013 | CountrySii | sii-schemas.ts:501-554。 | T07 |
| REQ-PARSER-SCH-014 | CitySii | sii-schemas.ts:556-583。 | T07 |
| REQ-PARSER-SCH-015 | MileageTargetsSii | sii-schemas.ts:585-630。 | T07, T19 |
| REQ-PARSER-SCH-016 | ViewpointsSii | sii-schemas.ts:632-665。 | T07 |
| REQ-PARSER-SCH-017 | FerryConnectionSii | sii-schemas.ts:667-692。 | T07 |
| REQ-PARSER-SCH-018 | PrefabSii / ModelSii / SignSii / RoadLookSii | sii-schemas.ts:694-784。 | T07 |
| REQ-PARSER-SCH-019 | SpeedLimitSii | sii-schemas.ts:786-827。 | T07 |
| REQ-PARSER-SCH-020 | CityCompanySii / CargoDefSii / CargoDataSii | sii-schemas.ts:829-882。 | T07 |
| REQ-PARSER-SCH-021 | 校验失败行为 | convert-sii-to-json.ts:64-74。 | T05 |
| REQ-PARSER-BIN-001 | PMG 头部布局（72 字节，小端） | model-pmg-parser.ts:7-21。 | T09 |
| REQ-PARSER-BIN-002 | PMG→ModelDescription 转换与错误 | model-pmg-parser.ts:23-45。 | T09 |
| REQ-PARSER-BIN-003 | PPD 版本与入口 | prefab-ppd-parser.ts:283-289。 | T10 |
| REQ-PARSER-BIN-004 | PPD Prefab 结构（头部 + 指针表） | prefab-ppd-parser.ts:14-226。 | T10 |
| REQ-PARSER-BIN-005 | PPD nodes 结构（104 字节） | prefab-ppd-parser.ts:32-43。 | T10 |
| REQ-PARSER-BIN-006 | PPD navCurves 结构（132 字节） | prefab-ppd-parser.ts:45-74。 | T10 |
| REQ-PARSER-BIN-007 | PPD signs / semaphores / spawnPoints 结构 |  | T10 |
| REQ-PARSER-BIN-008 | PPD 地形 / 触发点 / 交叉口 / navNodes 结构 |  | T10 |
| REQ-PARSER-BIN-009 | PPD→PrefabDescription：nodes | prefab-ppd-parser.ts:309-325。 | T10 |
| REQ-PARSER-BIN-010 | PPD→spawnPoints / triggerPoints | prefab-ppd-parser.ts:326-332,401-408。 | T10 |
| REQ-PARSER-BIN-011 | PPD→mapPoints：polygon 判定与 color/roadOver | prefab-ppd-parser.ts:333-360。 | T10 |
| REQ-PARSER-BIN-012 | PPD→mapPoints：road lanes 与 offset 表 | prefab-ppd-parser.ts:228-281,361-398。 | T10 |
| REQ-PARSER-BIN-013 | dummy base road 丢弃规则 | prefab-ppd-parser.ts:292,306-308,344-346,361-366,400。 | T10 |
| REQ-PARSER-BIN-014 | PPD→navCurves | prefab-ppd-parser.ts:410-433,471-481。 | T10 |
| REQ-PARSER-BIN-015 | PPD→navNodes | prefab-ppd-parser.ts:434-449。 | T10 |
| REQ-PARSER-BIN-016 | PPD→signs / semaphores | prefab-ppd-parser.ts:450-467。 | T10 |
| REQ-PARSER-BIN-017 | DDS 解析：基本校验 | dds-parser.ts:35-54。 | T06 |
| REQ-PARSER-BIN-018 | DDS DdsHeader 字段表（124 字节） | dds-parser.ts:8-33。 | T06 |
| REQ-PARSER-BIN-019 | DDS 未压缩 BGRA 路径（fourCc = 4 个 NUL） | dds-parser.ts:56-96。 | T06 |
| REQ-PARSER-BIN-020 | SDF 平滑算法（精确公式） | dds-parser.ts:63-95,106-113。 | T06 |
| REQ-PARSER-BIN-021 | DDS DXT5 路径 | dds-parser.ts:97-102。 | T06, T05 |
| REQ-PARSER-BIN-022 | 图标 .mat 扫描管线（parseIconMatFiles） | map-files-parser.ts:339-415。 | T08 |
| REQ-PARSER-BIN-023 | 图标 PNG 生成与 map 拼接 | map-files-parser.ts:417-453。 | T08 |
| REQ-PARSER-BIN-024 | 图标输出文件 | index.ts:141-152。 | T20, T23 |
| REQ-PARSER-BIN-025 | 图标目录缺失语义 | map-files-parser.ts:345-353。 | T08 |
| REQ-PARSER-DEF-001 | 入口与必需目录 | def-parser.ts:72-79,189-191,224-226,277-279。 | T07 |
| REQ-PARSER-DEF-002 | def 主循环过滤 | def-parser.ts:111-120。 | T07 |
| REQ-PARSER-DEF-003 | def 文件 dlc guard 规则 | def-parser.ts:121-131；constants.ts:211-232,331-350。 | T07, T08 |
| REQ-PARSER-DEF-004 | include 文件读取与错误 | def-parser.ts:349-359。 | T07 |
| REQ-PARSER-DEF-005 | include 目标分发 | def-parser.ts:133-181。 | T07 |
| REQ-PARSER-DEF-006 | city 记录转换 | def-parser.ts:133-137,361-377。 | T07 |
| REQ-PARSER-DEF-007 | country 记录转换 | def-parser.ts:137-153,379-408。 | T07 |
| REQ-PARSER-DEF-008 | country 限速（speed_limits.sii） | def-parser.ts:142-148,410-443；constants.ts:534-543。 | T07 |
| REQ-PARSER-DEF-009 | company 记录转换 | def-parser.ts:154-161,445-496。 | T07 |
| REQ-PARSER-DEF-010 | def/company 子目录补全 | def-parser.ts:189-222。 | T07 |
| REQ-PARSER-DEF-011 | cargo 记录转换 | def-parser.ts:162-169,498-512。 | T07 |
| REQ-PARSER-DEF-012 | ferry 记录与连接匹配 | def-parser.ts:170-177,514-589。 | T07 |
| REQ-PARSER-DEF-013 | def/world 主循环 | def-parser.ts:224-261。 | T07 |
| REQ-PARSER-DEF-014 | prefab def 解析 | def-parser.ts:237-239,591-643。 | T07 |
| REQ-PARSER-DEF-015 | model def 解析 | def-parser.ts:240-247,673-726。 | T07 |
| REQ-PARSER-DEF-016 | sign def 解析 | def-parser.ts:248-250,645-671。 | T07 |
| REQ-PARSER-DEF-017 | road look def 解析 | def-parser.ts:251-257,728-791。 | T07 |
| REQ-PARSER-DEF-018 | achievements 文件收集 | def-parser.ts:302-309。 | T07 |
| REQ-PARSER-DEF-019 | achievements: visitCityData | def-parser.ts:801-809。 | T07 |
| REQ-PARSER-DEF-020 | achievements: deliveryLogData | def-parser.ts:814-836。 | T07 |
| REQ-PARSER-DEF-021 | achievements: delivery（company 来源） | def-parser.ts:841-897。 | T07 |
| REQ-PARSER-DEF-022 | achievements: eachCompanyData | def-parser.ts:902-916。 | T07 |
| REQ-PARSER-DEF-023 | achievements: triggerData / deliverCargoData / eachDeliveryPoint | def-parser.ts:921-960。 | T07 |
| REQ-PARSER-DEF-024 | achievements: specialTransport | def-parser.ts:962-970。 | T07 |
| REQ-PARSER-DEF-025 | achievements: ferryData | def-parser.ts:975-990。 | T07 |
| REQ-PARSER-DEF-026 | achievements: deliveryPointCity | def-parser.ts:995-1035。 | T07 |
| REQ-PARSER-DEF-027 | achievements: limitData | def-parser.ts:1040-1047。 | T07 |
| REQ-PARSER-DEF-028 | 特殊运输 routes | def-parser.ts:311-329,1052-1068。 | T07 |
| REQ-PARSER-DEF-029 | mileage targets | def-parser.ts:268-275,1070-1104。 | T07 |
| REQ-PARSER-DEF-030 | 返回结构与 Map 组合 | def-parser.ts:331-347。 | T07 |
| REQ-PARSER-DEF-031 | 日志行（观察性） | def-parser.ts:183-187,262-266,275,300,309,326,328。 | T07 |
| REQ-PARSER-DEF-032 | 平台/应用差异 | def-parser.ts:72-77,121-131,531-540。 | T07 |
| REQ-PARSER-SEC-001 | 调用上下文 | map-files-parser.ts:198-217；sector-parser.ts:604-626。 | T14, T08 |
| REQ-PARSER-SEC-002 | Sector 顶层结构 | sector-parser.ts:593-626。 | T14 |
| REQ-PARSER-SEC-003 | 版本处理与告警去重 | sector-parser.ts:602-615。 | T14 |
| REQ-PARSER-SEC-004 | item 版本标记与解析器选择 | sector-parser.ts:578-591；binary-parser-adapter.ts:215-257。 | T14 |
| REQ-PARSER-SEC-005 | SimpleItem header（53 字节） | sector-parser.ts:81-97,708-717。 | T14 |
| REQ-PARSER-SEC-006 | SectorNode（56 字节） | sector-parser.ts:568-576。 | T14 |
| REQ-PARSER-SEC-007 | node 输出转换 | sector-parser.ts:929-952；base/geom.ts:215-220。 | T14 |
| REQ-PARSER-SEC-008 | node 过滤与去重 | sector-parser.ts:666-671；map-files-parser.ts:218-224。 | T14, T08 |
| REQ-PARSER-SEC-009 | item 通用输出（BaseItem） | sector-parser.ts:627-665,708-717。 | T14 |
| REQ-PARSER-SEC-010 | variant 字段表（全部已定义类型） | sector-parser.ts:98-566。 | T14 |
| REQ-PARSER-SEC-011 | Road 输出转换 | sector-parser.ts:719-732。 | T14 |
| REQ-PARSER-SEC-012 | Prefab 输出转换 | sector-parser.ts:734-753。 | T14 |
| REQ-PARSER-SEC-013 | MapArea 输出转换 | sector-parser.ts:755-765；constants.ts:351-377。 | T14 |
| REQ-PARSER-SEC-014 | CityArea 输出转换 | sector-parser.ts:767-775。 | T14 |
| REQ-PARSER-SEC-015 | MapOverlay 输出转换 | sector-parser.ts:777-787；constants.ts:405-424。 | T14 |
| REQ-PARSER-SEC-016 | FerryItem / CompanyItem 输出转换 | sector-parser.ts:789-807。 | T14 |
| REQ-PARSER-SEC-017 | Cutscene 输出转换 | sector-parser.ts:809-821。 | T14 |
| REQ-PARSER-SEC-018 | Trigger 输出转换 | sector-parser.ts:823-835。 | T14 |
| REQ-PARSER-SEC-019 | Sign 输出转换 | sector-parser.ts:837-857。 | T14 |
| REQ-PARSER-SEC-020 | Building 输出转换 | sector-parser.ts:859-873,603-610。 | T14 |
| REQ-PARSER-SEC-021 | Curve 输出转换 | sector-parser.ts:875-894,603-610。 | T14 |
| REQ-PARSER-SEC-022 | TrajectoryItem 输出转换 | sector-parser.ts:896-908。 | T14 |
| REQ-PARSER-SEC-023 | Model / Terrain 输出转换 | sector-parser.ts:910-927,603-610。 | T14 |
| REQ-PARSER-SEC-024 | 未处理类型 | sector-parser.ts:627-665。 | T14 |
| REQ-PARSER-SEC-025 | Compound 结构与其子项处理 | sector-parser.ts:673-705,580-587。 | T14 |
| REQ-PARSER-SEC-026 | 错误与边界 | sector-parser.ts:618-626；binary-parser-adapter.ts:215-257。 | T14 |
| REQ-PARSER-SEC-027 | 单位与坐标系约定 | sector-parser.ts:929-951；map-files-parser.ts:213-224。 | T14 |
| REQ-PARSER-ASM-001 | 输入/输出 | map-files-parser.ts:456-461,1119-1159。 | T08 |
| REQ-PARSER-ASM-002 | LUT 构建 | map-files-parser.ts:462-474。 | T08 |
| REQ-PARSER-ASM-003 | items 第一轮分类（switch item.type） | map-files-parser.ts:499-626。 | T08 |
| REQ-PARSER-ASM-004 | checkReference 语义 | map-files-parser.ts:1201-1226。 | T08 |
| REQ-PARSER-ASM-005 | POI 生成：Prefab | map-files-parser.ts:643-736。 | T08 |
| REQ-PARSER-ASM-006 | toMapPosition（POI 位置公式） | packages/libs/map/prefabs.ts:30-46；geom.ts:9-50。 | T08 |
| REQ-PARSER-ASM-007 | POI 生成：MapOverlay | map-files-parser.ts:737-803。 | T08 |
| REQ-PARSER-ASM-008 | POI 生成：Company | map-files-parser.ts:804-867。 | T08 |
| REQ-PARSER-ASM-009 | POI 生成：Ferry | map-files-parser.ts:868-883。 | T08 |
| REQ-PARSER-ASM-010 | POI 生成：Cutscene | map-files-parser.ts:884-905。 | T08 |
| REQ-PARSER-ASM-011 | POI 生成：Trigger | map-files-parser.ts:906-921。 | T08 |
| REQ-PARSER-ASM-012 | POI 输出字段表 | map-files-parser.ts:657-732,755-772,791-798,853-860,875-881,897-903,910-918。 | T08 |
| REQ-PARSER-ASM-013 | noPoiCompanies / fallback 告警 | map-files-parser.ts:927-940。 | T08 |
| REQ-PARSER-ASM-014 | cities 组装 | map-files-parser.ts:942-961。 | T08 |
| REQ-PARSER-ASM-015 | ferries 组装 | map-files-parser.ts:965-1010。 | T08 |
| REQ-PARSER-ASM-016 | 本地化应用 createWithLocalizedName | map-files-parser.ts:1180-1195。 | T08 |
| REQ-PARSER-ASM-017 | 道路分割检测 | map-files-parser.ts:1012-1090；geom.ts:53-57。 | T08 |
| REQ-PARSER-ASM-018 | mileage target 位置补全 | map-files-parser.ts:1092-1109。 | T08 |
| REQ-PARSER-ASM-019 | referencedNodes / elevationNodes | map-files-parser.ts:1111-1119。 | T08 |
| REQ-PARSER-ASM-020 | mapData 最终组装 | map-files-parser.ts:1121-1159。 | T08 |
| REQ-PARSER-ASM-021 | defs 模式输出 toDefData | map-files-parser.ts:1161-1178；index.ts:114-129。 | T21 |
| REQ-PARSER-ASM-022 | valuesWithTokens | map-files-parser.ts:1197-1199。 | T08, T21 |
| REQ-PARSER-ASM-023 | 确定性与顺序语义 | 各方；SER-05。 | T08 |
| REQ-PARSER-ASM-024 | 空 sector / 空 def 组合 | map-files-parser.ts:456-1159。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-ASM-025 | 进度/日志（观察性） | map-files-parser.ts:462-474,499-500,620-628,942-961,968-970,1018-1020,1087-1090,1111。 | T08 |
| REQ-PARSER-OUT-001 | 输出文件清单（mode=all，MapData 25 个 JSON） | index.ts:154-164；types.ts:618-647；map-files-parser.ts:1121-1159。 | T20, T21, T08 |
| REQ-PARSER-OUT-002 | mode=defs 输出文件（10 个 JSON） | map-files-parser.ts:1161-1178；index.ts:114-129。 | T21 |
| REQ-PARSER-OUT-003 | JSON 序列化规则 | packages/libs/io/write.ts:8-14,80-93。 | T20, T21, T13 |
| REQ-PARSER-OUT-004 | Node 字段表 | types.ts:15-27；sector-parser.ts:929-951。 | T14 |
| REQ-PARSER-OUT-005 | City / CityArea 字段表 | types.ts:29-39,348-355；def-parser.ts:361-377；sector-parser.ts:767-775；map-files-parser.ts:942-961。 | T08, T07 |
| REQ-PARSER-OUT-006 | Country / SpeedLimits 字段表 | types.ts:41-75；def-parser.ts:379-443。 | T07, T08 |
| REQ-PARSER-OUT-007 | Company（def）字段表 | types.ts:77-84；def-parser.ts:445-496,189-222。 | T07 |
| REQ-PARSER-OUT-008 | Cargo 字段表 | types.ts:120-134；def-parser.ts:498-512；map-files-parser.ts:1155,1169。 | T07 |
| REQ-PARSER-OUT-009 | Ferry / FerryConnection 字段表 | types.ts:86-118；def-parser.ts:514-589；map-files-parser.ts:965-1010。 | T08, T07 |
| REQ-PARSER-OUT-010 | Achievement 字段表（union） | types.ts:217-295；def-parser.ts:793-1050。 | T07 |
| REQ-PARSER-OUT-011 | Route 字段表 | types.ts:297-301；def-parser.ts:1052-1068。 | T07 |
| REQ-PARSER-OUT-012 | MileageTarget 字段表 | types.ts:136-146；def-parser.ts:1070-1104；map-files-parser.ts:1092-1109。 | T07, T08 |
| REQ-PARSER-OUT-013 | Road 字段表 | types.ts:310-321；sector-parser.ts:719-732。 | T14, T08 |
| REQ-PARSER-OUT-014 | Prefab（map item）字段表 | types.ts:323-336；sector-parser.ts:734-753。 | T14 |
| REQ-PARSER-OUT-015 | MapArea / MapOverlay 字段表 | types.ts:338-365；sector-parser.ts:755-787。 | T14 |
| REQ-PARSER-OUT-016 | Building / Curve / Terrain 字段表 | types.ts:367-385,453-459；sector-parser.ts:859-894；map-files-parser.ts:1037-1056。 | T14, T08 |
| REQ-PARSER-OUT-017 | TrajectoryItem / Sign / Trigger / Model / Cutscene 字段表 | types.ts:387-451；sector-parser.ts:896-927,809-835。 | T14, T08 |
| REQ-PARSER-OUT-018 | Poi 字段表（union） | types.ts:148-215；map-files-parser.ts:641-925。 | T08 |
| REQ-PARSER-OUT-019 | RoadLook 字段表（运行期实际字段） | types.ts:478-485；def-parser.ts:728-791。 | T07, T08 |
| REQ-PARSER-OUT-020 | PrefabDescription 字段表 | types.ts:487-598；prefab-ppd-parser.ts:283-481。 | T10, T08 |
| REQ-PARSER-OUT-021 | ModelDescription / SignDescription 字段表 | types.ts:600-612；model-pmg-parser.ts:36-45；def-parser.ts:645-671。 | T09, T07 |
| REQ-PARSER-OUT-022 | elevation 字段表 | map-files-parser.ts:1111-1127；types.ts:618-621。 | T08 |
| REQ-PARSER-OUT-023 | dividers 字段表 | map-files-parser.ts:1030-1056；types.ts:628。 | T08 |
| REQ-PARSER-OUT-024 | icons 输出契约 | index.ts:141-152；map-files-parser.ts:339-453。 | T20, T23, T08 |
| REQ-PARSER-OUT-025 | version 文件 | index.ts:131-134。 | T20, T21, T23 |
| REQ-PARSER-OUT-026 | 可空/缺省字段汇总 | SER-03；ASM-016。 | T08, T20 |
| REQ-PARSER-OUT-027 | 不输出的内部字段 | 各转换 REQ；types.ts。验收：T8/T20（缺口 G-13）。 | T08, T20 |
| REQ-PARSER-ADDON-001 | cityhash addon（city64） | cityhash/cityhash.cc:4-22；scs-archive.ts:23-29。 | T13, T12 |
| REQ-PARSER-ADDON-002 | gdeflate addon（解压） | gdeflate/gdeflate.cc:11-49；scs-archive.ts:540-559。 | T13 |
| REQ-PARSER-ADDON-003 | 构建配置 | binding.gyp:1-40；package.json scripts.build。 | T12, T13 |
| REQ-PARSER-ADDON-004 | 加载与路径优先级 | scs-archive.ts:11-19。 | T12, T13 |
| REQ-PARSER-ADDON-005 | 仅本机/无网络 |  | P2 项（无 P1 验收测试） |
| REQ-PARSER-ADDON-006 | Go 重实现对应设计约束 |  | P2 项（无 P1 验收测试） |
| REQ-PARSER-ERR-001 | 错误分级定义 |  | P2 项（无 P1 验收测试） |
| REQ-PARSER-ERR-002 | 归档层矩阵 | scs-archive.ts 全文。 | T13, T04 |
| REQ-PARSER-ERR-003 | SII 层矩阵 | convert-sii-to-json.ts:9-74；sii-visitors.ts:109-113,170-190。 | T05, T18 |
| REQ-PARSER-ERR-004 | 二进制层矩阵 | model-pmg-parser.ts:23-33；prefab-ppd-parser.ts:283-289；dds-parser.ts:35-102。 | T09, T10, T06 |
| REQ-PARSER-ERR-005 | def 层矩阵 | def-parser.ts 全文。 | T07 |
| REQ-PARSER-ERR-006 | sector 层矩阵 | sector-parser.ts；map-files-parser.ts:198-224。 | T14, T08 |
| REQ-PARSER-ERR-007 | 装配层矩阵 | map-files-parser.ts 全文。 | T08 |
| REQ-PARSER-ERR-008 | 图标管线矩阵 | map-files-parser.ts:339-453。 | T08, T23 |
| REQ-PARSER-ERR-009 | CLI 层矩阵 | index.ts；map-files-parser.ts:97-149。 | T22, T24 |
| REQ-PARSER-ERR-010 | 部分输出语义 | index.ts:103-135。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-ERR-011 | 空消息 Error 清单（可诊断性） |  | T05, T07, T08, T14 |
| REQ-PARSER-ERR-012 | 退出码约定 |  | T22 |
| REQ-PARSER-ERR-013 | 缺省/回退值总表 |  | T07, T08, T10 |
| REQ-PARSER-ERR-014 | 断言清单（数据假设，失败即抛） |  | P2 项（无 P1 验收测试） |
| REQ-PARSER-ERR-015 | 平台相关错误 |  | P2 项（无 P1 验收测试） |
| REQ-PARSER-ERR-016 | 错误日志级别 |  | T26 |
| REQ-PARSER-ERR-017 | 恢复策略汇总 |  | P2 项（无 P1 验收测试） |
| REQ-PARSER-ERR-018 | 建议的 P2 分级 |  | P2 项（无 P1 验收测试） |
| REQ-PARSER-LOG-001 | 日志器结构 | logger.ts:1-25。 | T26 |
| REQ-PARSER-LOG-002 | 日志级别 | logger.ts；consola core；probe。 | T26 |
| REQ-PARSER-LOG-003 | 进度条 |  | P2 项（无 P1 验收测试） |
| REQ-PARSER-LOG-004 | 性能/资源 | 实现；02-baseline.md。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-LOG-005 | 确定性 | index.ts:95-101；SER-05。 | T08 |
| REQ-PARSER-LOG-006 | 安全/只读 |  | P2 项（无 P1 验收测试） |
| REQ-PARSER-LOG-007 | 跨平台路径 | index.ts:14-16,95-101。 | T22, T24 |
| REQ-PARSER-CLEANUP-001 | prefab-ppd 日志变量用错（P2） | T10 未断言日志。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-002 | mileage target 坐标 truthiness 判空（P0） | types.ts:136-146 MileageTarget 可选 x/y；P1 测试仅覆盖非零坐标（T8）。建议 P2 写 REQ-BUG 并在 P5 用真实数据核验。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-003 | 模块级可变状态跨调用泄漏（P1） | T8/T14（顺序依赖）、报告 §5。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-004 | logger warn/error 转调 _logger.log 的语义偏差（P1） | T26（仅覆盖 reporter 分支）。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-005 | scs-archive 不支持 ZLIB_HEADERLESS/ZSTD（P0/P5 风险） | 报告 §5；P1 未用真实 .scs 验证（测试为合成归档）。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-006 | def-parser 直接 console.warn（P2） | T7（执行到该分支，未断言输出）。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-007 | sii-schemas 死变量 + ajv 重复编译（P2/P1 性能） | P1 未测性能（缺口 G-15）。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-008 | def-parser 断言对新数据脆弱（P0/P5） | T7、报告 §5。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-009 | sector-parser 死代码 isBitSetU32（P1） | coverage-exemptions（lead 已写入）、报告 §1.1。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-010 | 不可达防御分支清单（P2） | 报告 §5；P1 测试 T7/T8 的 forced 用例。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-011 | routes 循环重复解析（P1 效率/潜在 bug） | T7（单 route.sii）。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-012 | FerryConnection.distance 单位未定（P2） | T7/T8。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-013 | 引用检查不一致（P1） | 报告 §5；T8（node 引用均存在）。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-014 | TOBJ BGRA pitch 启发式/DDS 未压缩对齐假设（P1） | T06/T13。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-015 | prefab polygon 的 PMG 解析被注释（P2） | T7（p1 polygon+pmg 路径）。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-016 | RoadLook 运行期字段与类型不一致（P2） | T7（roadLook 断言未含 name）、T8（roadLooks 长度）。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-017 | throw new Error() 空消息（P2） | ERR-011。 | P2 项（无 P1 验收测试） |
| REQ-PARSER-CLEANUP-018 | 全量内存/IO 与 N 方复杂度（P2） | LOG-004；缺口 G-15。 | P2 项（无 P1 验收测试） |

## 3. 反向映射（P1 测试 → REQ）

| 测试别名 | REQ（压缩区间） | REQ 数 |
|---|---|---|
| T04 | REQ-PARSER-ERR-002 + REQ-PARSER-SCS-001,020..021,026 | 5 |
| T05 | REQ-PARSER-BIN-021 + REQ-PARSER-ERR-003,011 + REQ-PARSER-JSON-012 + REQ-PARSER-SCH-006,010,021 + REQ-PARSER-SII-002..003 | 9 |
| T06 | REQ-PARSER-BIN-017..021 + REQ-PARSER-ERR-004 | 6 |
| T07 | REQ-PARSER-DEF-001..032 + REQ-PARSER-ERR-005,011,013 + REQ-PARSER-OUT-005..012,019,021 + REQ-PARSER-SCH-007..008,010..020 | 58 |
| T08 | REQ-PARSER-ASM-001..020,022..023,025 + REQ-PARSER-BIN-022..023,025 + REQ-PARSER-CLI-012 + REQ-PARSER-DEF-003 + REQ-PARSER-ERR-006..008,011,013 + REQ-PARSER-LOG-005 + REQ-PARSER-OUT-001,005..006,009,012..013,016..020,022..024,026..027 + REQ-PARSER-SCS-022 + REQ-PARSER-SEC-001,008 | 53 |
| T09 | REQ-PARSER-BIN-001..002 + REQ-PARSER-ERR-004 + REQ-PARSER-OUT-021 | 4 |
| T10 | REQ-PARSER-BIN-003..016 + REQ-PARSER-ERR-004,013 + REQ-PARSER-OUT-020 | 17 |
| T11 | REQ-PARSER-SII-014 | 1 |
| T12 | REQ-PARSER-ADDON-001,003..004 + REQ-PARSER-SCS-024 | 4 |
| T13 | REQ-PARSER-ADDON-001..004 + REQ-PARSER-ERR-002 + REQ-PARSER-OUT-003 + REQ-PARSER-SCS-001..020,022..023,025..026 | 30 |
| T14 | REQ-PARSER-ERR-006,011 + REQ-PARSER-OUT-004,013..017 + REQ-PARSER-SEC-001..027 | 35 |
| T15 | REQ-PARSER-SII-004,006,012..013 | 4 |
| T16 | REQ-PARSER-JSON-002..003 + REQ-PARSER-SCH-009 + REQ-PARSER-SII-001,004..012,014 | 14 |
| T17 | REQ-PARSER-SCH-001..005 | 5 |
| T18 | REQ-PARSER-ERR-003 + REQ-PARSER-JSON-001,003,005..011 + REQ-PARSER-SII-009..011 | 13 |
| T19 | REQ-PARSER-JSON-001..002,004,006,011 + REQ-PARSER-SCH-009,015 + REQ-PARSER-SII-001,004,006..008 | 12 |
| T20 | REQ-PARSER-BIN-024 + REQ-PARSER-CLI-001..002,004,009,012 + REQ-PARSER-OUT-001,003,024..027 | 12 |
| T21 | REQ-PARSER-ASM-021..022 + REQ-PARSER-CLI-001..004,008..009,012 + REQ-PARSER-OUT-001..003,025 | 13 |
| T22 | REQ-PARSER-CLI-001,005..008,010 + REQ-PARSER-ERR-009,012 + REQ-PARSER-LOG-007 | 9 |
| T23 | REQ-PARSER-BIN-024 + REQ-PARSER-CLI-001..002,004,009,012 + REQ-PARSER-ERR-008 + REQ-PARSER-OUT-024..025 | 9 |
| T24 | REQ-PARSER-CLI-005..006,010 + REQ-PARSER-ERR-009 + REQ-PARSER-LOG-007 | 5 |
| T25 | REQ-PARSER-CLI-010 | 1 |
| T26 | REQ-PARSER-CLI-015 + REQ-PARSER-ERR-016 + REQ-PARSER-LOG-001..002 | 4 |

## 4. 统计与缺口

- REQ 总数：273
- 有 P1 测试归属的 REQ：240
- 无 P1 测试归属的 REQ：33（REQ-PARSER-CLI-011, REQ-PARSER-CLI-013, REQ-PARSER-CLI-014, REQ-PARSER-ASM-024, REQ-PARSER-ADDON-005, REQ-PARSER-ADDON-006, REQ-PARSER-ERR-001, REQ-PARSER-ERR-010, REQ-PARSER-ERR-014, REQ-PARSER-ERR-015, REQ-PARSER-ERR-017, REQ-PARSER-ERR-018, REQ-PARSER-LOG-003, REQ-PARSER-LOG-004, REQ-PARSER-LOG-006, REQ-PARSER-CLEANUP-001, REQ-PARSER-CLEANUP-002, REQ-PARSER-CLEANUP-003, REQ-PARSER-CLEANUP-004, REQ-PARSER-CLEANUP-005, REQ-PARSER-CLEANUP-006, REQ-PARSER-CLEANUP-007, REQ-PARSER-CLEANUP-008, REQ-PARSER-CLEANUP-009, REQ-PARSER-CLEANUP-010, REQ-PARSER-CLEANUP-011, REQ-PARSER-CLEANUP-012, REQ-PARSER-CLEANUP-013, REQ-PARSER-CLEANUP-014, REQ-PARSER-CLEANUP-015, REQ-PARSER-CLEANUP-016, REQ-PARSER-CLEANUP-017, REQ-PARSER-CLEANUP-018）
- REQ-PARSER-CLEANUP 条目：18（缺陷/风险调研项，P2 评审输入，属预期无 P1 验收测试）

### 4.1 需求缺口（P2 需补测试/决策，来自 REQ 附录 E）

| 缺口 | 说明 | 关联 REQ |
|---|---|---|
| G-01 | yargs 参数校验行为（缺参/非法 choices 的 stderr 与退出码） | CLI-010, CLI-011, ERR-009 |
| G-02 | --help/--version 文本未断言 | CLI-011 |
| G-03 | 输入目录不可读行为未测 | CLI-013, ERR-009 |
| G-04 | 进度条格式未断言 | CLI-014, LOG-003 |
| G-05 | PPD 空数组指针 0（NULL）行为未定义 | BIN-004, ERR-004 |
| G-06 | SDF 平滑缺精确像素黄金样本 | BIN-020 |
| G-07 | 图标 material 目录缺失行为无测试 | BIN-025, ERR-008 |
| G-08 | 未转换 item 类型的解码无 fixture | SEC-010, SEC-024 |
| G-09 | sector 未知 tag/子版本错误路径无直接测试 | SEC-026, ERR-006 |
| G-10 | toMapPosition 真实数值无断言 | ASM-006 |
| G-11 | 引用节点缺失（warn 后抛错）无测试 | ASM-019, ERR-007 |
| G-12 | 完全空 def+sector 组合无专门测试 | ASM-024 |
| G-13 | 输出字段白名单未逐字段断言 | OUT-004..027 |
| G-14 | 写文件中途失败语义未测 | ERR-010 |
| G-15 | 性能/内存无基准 | LOG-004, ERR-018 |
| G-16 | 真实 .scs 数据未用于 P1 测试（P5 必须做） | SCS-001..026, ERR-018 |
| G-17 | FerryConnection.distance 单位未确认 | OUT-009, CLEANUP-012 |
| G-18 | mileage 0 坐标是否需要 REQ-BUG | CLEANUP-002, ASM-018 |

## 5. 覆盖率/门禁证据（P1）

- WP4 报告：docs/refactor/reports/wp-4-parser.md
- P1 验收：src/coverage-scope.json parser 17 文件 gate 17/17 通过（16 文件 4 指标 100%；sector-parser 的 isBitSetU32 死代码经 lead 批准豁免：statements/lines 99.41%、functions 96.15%、branches 100%）。
- 测试执行：cd src && npx vitest run packages/clis/parser → 26 文件 / 135 tests 全绿；npx tsc -b packages/clis/parser 通过。
- 证据复用：P1 的 5 个 wave-2 fixture builder（tests/helpers/scs-fixture.ts、sector-fixture.ts）可直接作为 P3 Go 测试的黄金样本生成参考（离线生成 GDEFLATE page 的方案见 WP4 报告）。

## 6. 接口映射（预留，P2 后续）

P2 的 05-interfaces/parser.ts 应按本文件 REQ 分组实现以下接口面（每条接口标注 REQ 与测试）：

| 接口（建议） | 覆盖 REQ |
|---|---|
| ParserCli（参数/入口/输出布局） | CLI-001..015, OUT-001..003, LOG-001..007 |
| ScsArchiveReader（hashfs v2/Entries/读取） | SCS-001..026, ADDON-001..006 |
| SiiParser / SiiJsonConverter / SiiSchemas | SII-001..014, JSON-001..012, SCH-001..021 |
| BinaryParsers（Pmg/Ppd/Dds/Tobj→Png） | BIN-001..025 |
| DefDataParser（sii 语义→DefData） | DEF-001..032 |
| SectorParser（.base→Item/Node） | SEC-001..027 |
| MapAssembler（postProcess→MapData/Poi） | ASM-001..025, OUT-004..027 |
| ErrorModel（throw/warn/skip 分级） | ERR-001..018 |

