# TRACEABILITY-BUG — 缺陷需求 ↔ 证据 ↔ 测试 ↔ 验收 映射（P2 评审修订 v0.2）

| 项目 | 值 |
|---|---|
| 状态 | **P2 评审修订版**（2026-12-03；与 REQ-BUG.md v0.2 同步；只读证据/源码，不改代码） |
| 修订 | v0.2：同步 ADR-003（新增 REQ-BUG-LAUNCH-001）、ADR-006（pos.b 必填 / state.posBearing 无位置省略 / h 保留）、ADR-007（CAND-012 串行排队）、ADR-008（退出码/Go error 映射）；CAND 状态按 P1 WP1–WP9 与 ADR 更新 |
| 作者 | parser agent（task-18） |
| 配套 | REQ-BUG.md（权威需求 v0.2）、docs/refactor/ADR.md（ADR-003/006/007/008）、REQ-NFR.md、GLOSSARY.md、03-known-defects.md、evidence/bug2-bearing-samples.json、reports/（WP1–WP9）、reports/p2-w3-acceptance.md |
| 目的 | 让 P3 clean-room 测试与 P5 回归可以直接按本表落测试：每个缺陷/候选都有证据出处、源码锚点、现有 P1 测试关系、验收测试 ID 与断言、状态 |

## 1. 状态与记号

| 记号 | 含义 |
|---|---|
| P1-OLD | P1 原实现测试；只固化现状（可能是缺陷行为），不得修改以“假装修复” |
| P1-EVI | P1 测试可作为正向证据/对照（非缺陷断言） |
| TBD-BUG-x | P3/P5 待实现验收测试（语义在 REQ-BUG 定义，名称 P3 固化） |
| DECISION | 需 P2 评审决策（修复/保留 bug-for-bug/放弃） |
| TODO-P3 | P2 定稿后由 P3 编写 Go 测试 |
| ADR-RESOLVED | 已由 ADR 决策关闭（字段/语义/映射定稿，不再作为开放决策） |
| INTENTIONAL-DIFF | 按 ADR 决策的“有意差异”，P5 按修复后行为验收并在差异清单登记 |
| 证据 | docs/refactor/evidence/** 或 03-known-defects.md 等文件路径 |
| 源码 | 原实现只读锚点（file:line） |

## 2. 主矩阵（REQ-BUG-1 / REQ-BUG-2 / REQ-BUG-LAUNCH-001）

| REQ | 类型 | 证据 | 源码锚点 | P1 现有测试 | P3/P5 验收测试与断言 | 状态 |
|---|---|---|---|---|---|---|
| REQ-BUG-1-01 现象量化 | bug | 03-known-defects.md:14-17,24-26；evidence/README.md:30-31 | web/app.js:270-273,462-464 | 无（P1 mock Marker，不渲染像素） | TBD-BUG-1a 先复现未修复 bug：239 帧 translateY 唯一值 >1、翻转 >=100；修复后唯一值=1 | TODO-P3/P5 |
| REQ-BUG-1-02 根因链 | bug | 03-known-defects.md:19-26 | 同左 | P1-EVI：tests/web/helpers/harness.ts:177-190 MockMarker 记录构造 options（可扩展断言） | TBD-BUG-1b 负向对照：未设置 subpixelPositioning 时出现翻转 | TODO-P3 |
| REQ-BUG-1-03 修复要求 | bug | 03-known-defects.md:28；REQ-WEB-025 | web/app.js:270-273 | P1-OLD 无断言 | TBD-BUG-1c 结构化断言 options.subpixelPositioning===true；其它 Marker 选项不变 | TODO-P3 |
| REQ-BUG-1-04 验收 | bug | 同 1-01/02 | 同左 | P1-OLD 无 | TBD-BUG-1a/b/c（见 §3 详细步骤） | TODO-P3/P5 |
| REQ-BUG-1-05 交付物 | bug | 03-known-defects.md:28；master plan D2 | web 静态资产 | — | P5 证据入库：翻转次数/唯一值 JSON + 截图 | TODO-P5 |
| REQ-BUG-2-01 现象与位置正确性 | bug | 03-known-defects.md:41-45 | web/app.js:378-383,685,1171 | P1-OLD：app-pure.test.ts:118-122 固化旧 bearingOf；app-comms.test.ts:40 用旧 h 语义 | TBD-BUG-2d 客户端消费；TBD-BUG-2e 浏览器视觉 | TODO-P3/P5 |
| REQ-BUG-2-02 γ 公式/常量 | bug | 03-known-defects.md:36；evidence/bug2-bearing-samples.json（formula/lcc/stats）；projections.ts:9-40 | projections.ts:9-40 | P1-EVI：wp3-small-units.test.ts:141-154 位置/方位映射（非 bug 断言） | TBD-BUG-2a 公式 vs 数值法误差 <=0.01°；n=0.6304776973154274（±1e-15）；ETS2 n=0.785270637178798、lng0=15 | TODO-P3 |
| REQ-BUG-2-03 服务端 pos/state 契约（**ADR-006 定稿**） | bug | 03-known-defects.md:47；REQ-NAV-055；evidence stats；ADR-006 | server.ts:2352-2368（pos）；2297-2353（state） | P1-OLD：server routing.test.ts:157-158 断言 pos 消息形状（仅 p/h/v）；修复后需扩 b 字段断言 | TBD-BUG-2c：**有位置时 pos.b 必填**、state.posBearing 存在且 abs(wrap(diff))<=0.5°；**无位置时 state.posBearing 省略（不输出 null）**；pos.h 保留原语义但客户端不使用 | **ADR-RESOLVED（ADR-006）**；TODO-P3 |
| REQ-BUG-2-04 客户端消费契约 | bug | 03-known-defects.md:47-48；REQ-WEB-026 | web/app.js:378-383,685,1171 | P1-OLD：app-comms.test.ts:40（pos h=0.25 旧路径）；app-pure.test.ts:118-122 | TBD-BUG-2d：pos {b:123.4,h:0.1} → bearing=123.4；state {posBearing:123.4} 回退路径；断言不再调用旧 bearingOf 换算 | TODO-P3 |
| REQ-BUG-2-05 验收（真实样本主验收） | bug | evidence/{README.md:19-26, bug2 json stats}；03-known-defects.md:49-53 | 见 2-02/2-03 | 无（P1 无真实数据测试） | TBD-BUG-2b：357/357 straightSamples abs(wrap(serverBearing−trueBearing))<1.5°，abs(mean)<=0.10°，std<=0.60°；692 allSamples mean <=0.30° | TODO-P3/P5 |
| REQ-BUG-2-06 边界/降级 | bug | REQ-WEB-026；server.ts:2355-2368；ADR-006 | 同左 | P1-EVI：app-comms pos 字段处理 | TBD-BUG-2f（新增）：无位置不广播 pos.b、state.posBearing 省略（不输出 null）；NaN/Infinity 不广播；回绕（±180）处理；ETS2 参数单元测试 | TODO-P3 |
| REQ-BUG-LAUNCH-001-01 现象/根因 | bug | wp-6 report §4.1:78；ADR-003 | launcher.ts:637-650 | P1-EVI：setup 测试仅合法 body；无非法 JSON 断言 | TBD-BUG-LAUNCH-001a：非法 body 不挂起、无 unhandledRejection | **ADR-RESOLVED（ADR-003）**；TODO-P3/P5 |
| REQ-BUG-LAUNCH-001-02 服务端契约 | bug | ADR-003；05-interfaces/launcher.ts（SetupCorrectedSemantics：400/500/bodyLimitBytes）；setup-corrected.test.ts（7 tests） | launcher.ts:637-650；05-interfaces/launcher.ts | P1-EVI 合法路径；旧行为无测试（原实现挂起） | TBD-BUG-LAUNCH-001a/b：非法 JSON→400 invalid-json；>64KiB→413 body-too-large；空 body→400 {"ok":false}；内部异常→500 internal；合法→200 {"ok":true}；全部有响应且无 unhandledRejection | TODO-P3（W3 已实现） |
| REQ-BUG-LAUNCH-001-03 客户端/影响 | bug | ADR-003；wp-6 报告 | setup 页/launcher 状态 | P1 无该场景 | P5 有意差异登记：原实现挂起 vs 修复后 4xx/5xx | **INTENTIONAL-DIFF（ADR-003）**；TODO-P5 |
| REQ-BUG-LAUNCH-001-04 验收 | bug | ADR-003；W3 证据：src/src-next/tests/p2-w3/platform-launcher/setup-corrected.test.ts（7 tests）；reports/p2-w3-acceptance.md | 同 001-02 | P1-OLD 无非法 body 断言 | TBD-BUG-LAUNCH-001a..b（P3/P5）；W3 authored 7 tests 现行通过 | **W3 证据 DONE**；TODO-P3/P5 完整矩阵 |

> 错误码/退出码映射：本矩阵涉及的全部 Go 实现错误与 CLI 退出码统一按 **ADR-008（Q-LIBS-02）**（见 REQ-BUG §0.4）；HTTP/服务端类缺陷（REQ-BUG-LAUNCH-001）以 HTTP 状态码 + body 为契约，不走进程退出码。

## 3. REQ-BUG-1 验收步骤（TBD-BUG-1a/1b/1c）

### TBD-BUG-1a（修复后 DOM 稳定性，主验收；P5 浏览器自动化）
- 前置：dashboard 静态资产 + MapLibre 5.18.0（或项目锁定版本）；mock WS 推送固定 pos（无位置变化），页面进入 heading-up。
- 步骤：
  1. setViewport 402x791 CSS px（devicePixelRatio=3 如可设）；
  2. 相机参数：pitch=48、bearing=0、padding top=Math.round(791*0.44)=348；
  3. 每 16 ms 更新一次 pos（位置不变，仅触发渲染），共 239 帧；或按 03-known-defects 的 1e-10 中心抖动模型；
  4. 读取 truck marker 元素 getBoundingClientRect().top 序列（或 transform matrix 的 translateY）。
- 断言：去重后唯一值数=1（±0.01 px）；相邻帧差绝对值 <0.5 CSS px；对照容器高 790 用例同样通过。
- 负向对照（TBD-BUG-1b）：使用未设置 subpixelPositioning 的等价 marker（或直接回退该选项构建），同一场景断言翻转次数 >=100 / 唯一值 >=2 → 证明测试敏感性（不作为修复验收断言，只作为测试自检）。

### TBD-BUG-1c（构造契约，P3 最小测试）
- 在 DOM/MapLibre mock 中捕获 truck marker 构造 options，断言 subpixelPositioning === true；其他关键 options（element/rotationAlignment:'map'/pitchAlignment:'map'）不变。

## 4. REQ-BUG-2 验收步骤（TBD-BUG-2a..2f）

### TBD-BUG-2a（公式单元测试，P3）
- 输入点：lng ∈ {−96, −118.24, −112.07, −80, −100}；实现：
  - 公式：gamma = n*(lng−(−96))；n=0.6304776973154274；
  - 数值法：对游戏坐标 p 与 p+“向北 100 格网米”分别 toLngLat，计算 WGS84 方位差（turf.bearing 等价）→ gammaNumeric；
  - 断言 |gammaFormula − gammaNumeric| <= 0.01°（已知相关系数 ≈1.000044 来自真实样本）；
  - 边界：lng=−96 → 0°；wrap 后 trueBearing ∈ [0,360)；
  - ETS2：n=0.785270637178798、lon0=15°、gamma=n*(lng−15)。
- 不依赖真实游戏数据。

### TBD-BUG-2b（真实样本残差，主验收；P5 黄金回归）
- 数据：docs/refactor/evidence/bug2-bearing-samples.json（692 allSamples / 357 straightSamples；每样本字段 t/lngLat/pos/rot0/speed/gameMin/headingChange/trueBearing/gridHeading/gammaMeasured/gammaPredicted/deltaRaw/residualPredicted）。
- 算法：用样本 pos[0], pos[2] 与 rot0 按 REQ-BUG-2-03 计算 serverBearing（禁止读取样本的 gammaPredicted/trueBearing 作为输入！trueBearing 仅用于断言）。
- 断言（straightSamples 357）：
  1. 对每条 r=wrapDeg(serverBearing−trueBearing)：|r| < 1.5°（已知 min −1.3222/max 0.9886）；
  2. |mean(r)| <= 0.10°（已知 0.0089）；
  3. std(r) <= 0.60°（已知 0.3250）。
- allSamples（692）：mean |r| <= 0.30°（已知 −0.0578；含转弯，不逐条断言）。
- 记录：输出残差直方图/统计 JSON 到 P5 报告；样本筛选条件必须与 evidence README 一致（>15 m/s、20m<=step<=60m、非传送、直行 |headingChange|<1.5°/s）。

### TBD-BUG-2c（消息契约/集成；P3 服务端测试）
- 注入一条 telemetry（pos X/Z + rot0）→ 抓取 server 广播的 pos 与 state：
  - pos 含 p:[lng,lat]、b（度 [0,360)，2 位小数；**有位置时必填**）、h（旧 grid fraction，保留但不被客户端使用）、v；
  - state 含 posBearing（度；有位置时存在）且与同帧 pos.b 环差 <=0.5°；
  - 无 pos/无 telemetry 时：pos 不产生；**state.posBearing 省略，绝不输出 null（ADR-006）**；
  - 非法值（NaN/Infinity）不广播。

### TBD-BUG-2d（客户端消费；P3 web 测试）
- pos 路径：mock WS 发 {type:'pos', p:[...], b:123.4, h:0.1, v:20} → 相机 bearing=123.4，箭头 rotation 使用同一值；断言不出现 (1−0.1)×360=324。
- state 回退：无 pos 1 s 后 state {posBearing:123.4} → 使用 123.4；断言不再调用旧 bearingOf(ch) 换算。
- north-up/heading-up 两模式一致。

### TBD-BUG-2e（浏览器视觉回归，P5）
- heading-up、pitch=60：取直线高速段（参考 video t=700 同类场景或真实样本重构），箭头屏幕方向与路线方向夹角 <=1°（修复前 −25.9° 量级）；north-up 同测；记录截图。

### TBD-BUG-2f（边界，P3）
- 回绕：serverBearing 359.9 → 0.1 的相邻帧差按环形计算（1.5° 不能视为 359.8°）；
- 无位置时：不广播 pos.b；state.posBearing 省略（不输出 null，ADR-006）；NaN/Infinity 不广播；
- ETS2：公式单元测试覆盖（真实数据 P5 尽力）。

## 4A. REQ-BUG-LAUNCH-001 验收步骤（TBD-BUG-LAUNCH-001a/b；ADR-003）

### TBD-BUG-LAUNCH-001a（HTTP 集成，P3/P5）
- 启动 setup HTTP server（临时目录/端口），对 POST /setup/game-dir 发：
  1. 非法 JSON（body "{not json"）→ 400 {"ok":false,"error":"invalid-json"}；
  2. 空 body → 400 {"ok":false}；
  3. body 65537 bytes（>64KiB）→ 413 {"ok":false,"error":"body-too-large"}；
  4. 内部校验/持久化抛错（mock accept/persist throw）→ 500 {"ok":false,"error":"internal"}；
  5. 合法 dir（含一对引号+空白）→ 200 {"ok":true} 且持久化。
- 每个请求必须有响应（超时即 FAIL）、无 unhandledRejection、非法输入不调用 accept/persist。

### TBD-BUG-LAUNCH-001b（边界，P3）
- body 恰好 65536 bytes 与 65537 bytes 的行为边界；Content-Length/连接关闭；重复非法请求无状态污染。
- 现行 W3 证据：src/src-next/tests/p2-w3/platform-launcher/setup-corrected.test.ts（7 tests）已覆盖 ADR-003 corrected semantics；W3 最终验收 PASS（reports/p2-w3-acceptance.md）。
- P5：按 ADR-003 把“挂起→4xx/5xx”登记为有意差异（不按回归失败处理）。

## 5. P1 测试对旧行为的固化（只读证据，P2 决策）

| 测试 | 位置 | 固化的旧行为 | 与 REQ 关系 | P2 建议 |
|---|---|---|---|---|
| bearingOf | src/packages/apps/codriver/tests/web/app-pure.test.ts:118-122 | rot 0.25 → 270（(1−0.25)×360） | BUG-2 旧客户端换算 | 保留为原实现证据；P3/P5 新增 POSIX 修复后断言；不得删改 P1 |
| pos 消息形状 | tests/server/routing.test.ts:148-158 | pos = {p,h,v}，h=rot[0] | BUG-2 服务端旧契约 | P1 保留；P5 扩字段断言（b/posBearing）并登记版本化 |
| web pos 消费 | tests/web/app-comms.test.ts:40 | {type:'pos',p,h:0.25,v} 旧路径 | BUG-2 客户端旧路径 | P1 保留；P3 新用例断言 b 字段路径 |
| 位置/方位映射 | apis/navigation/.../wp3-small-units.test.ts:141-154；wp3-search.test.ts:248-257 | fromPosAndBearing/toPosAndBearing 90°/0° 往返 | BUG-2 导航侧旧（反馈）语义 | 保留；P2 明确是否新增带 γ 的接口（REQ-NAV-055） |
| Marker 构造 | tests/web/helpers/harness.ts:177-190（MockMarker） | 记录 options，但无 subpixelPositioning 断言 | BUG-1 无 P1 断言 | P3 增加 TBD-BUG-1c；P5 DOM 断言 |
| 渡轮错误行为 | libs/map/tests/get-common-item.test.ts “throws when a ferry item exists but its uid does not match the first item” | 固化 CAND-001 的错误抛错 | REQ-BUG-CAND-001 | P2 决策；若修复，P5 增加新用例并保留旧用例标注“原实现对照” |
| mileage 0 坐标 | parser 测试 T8（mount target 非零坐标） | 未覆盖 0 坐标 | REQ-BUG-CAND-002 | P3 增加 0 坐标用例 |
| footprints dryRun | generator 测试（WP5 §7.2） | 固化 dryRun 仍写文件/跑 tippecanoe | REQ-BUG-CAND-003 | P2 决策；P3 改为断言 dryRun 无副作用 |
| 到达播报/重算 | server driving 测试日志（WP7 §4.3） | 未断言重复 arrived | REQ-BUG-CAND-010 | P3 增加“到达后 replan 不重复 arrived”用例 |
| setup 非法 JSON | src/packages/apps/codriver/launcher.ts:637-650（WP6 §4.1:78） | 非法 body 挂起 + unhandledRejection | REQ-BUG-CAND-007 → REQ-BUG-LAUNCH-001（ADR-003） | 保留原实现证据；P5 按修复后行为验收并登记有意差异（4xx/5xx） |

## 6. REQ-BUG-CAND 候选矩阵

| ID | 摘要 | 证据（报告） | 源码锚点 | P1 测试关系 | 验收建议 | 优先级/决策 | 状态 |
|---|---|---|---|---|---|---|---|
| REQ-BUG-CAND-001 | 渡轮查找取 bItemUids[0] 而非命中 uid | wp-2 §5.1:97 | libs/map/get-common-item.ts:71-78 | P1-OLD 固化错误抛错 | TBD-BUG-CAND-001：forward/backward 两非零 uid 且 ferry 为后者 → 正常返回连接；P5 真实渡轮链 | S2/DECISION | CONFIRMED/PENDING-P2 |
| REQ-BUG-CAND-002 | mileage target 用 truthiness 判空，0 坐标丢失 | wp-4 §5.2:123；REQ-PARSER CLEANUP-002/G-18 | map-files-parser.ts:1094 | P1 未覆盖 0 坐标 | TBD-BUG-CAND-002：位置 [0,0] 保留 x=0,y=0；nodeUid 优先规则明确 | S3/DECISION（建议修复） | CONFIRMED/PENDING-P2 |
| REQ-BUG-CAND-003 | footprints 忽略 dryRun | wp-5 §7.2:327 | generator/commands/footprints.ts | P1 固化 buggy 行为 | TBD-BUG-CAND-003：dryRun=true 时 fs 写/exec 调用=0 | S3/DECISION（建议修复） | CONFIRMED/PENDING-P2 |
| REQ-BUG-CAND-004 | achievements routesToPoints 字符串解构 bug | wp-5 §7.3:328 | generator/geo-json/achievements.ts | P1 单字符 token 强制覆盖 | TBD-BUG-CAND-004：多城市 token → dlcGuard 正确 | S3/DECISION | CONFIRMED/PENDING-P2 |
| REQ-BUG-CAND-005 | eachDeliveryPoint 对 CA（guard 0 空集）崩溃 | wp-5 §7.4:329 | generator/geo-json/achievements.ts | P1 未覆盖 CA 场景 | TBD-BUG-CAND-005：guard 0 空集不抛/降级 | S1/DECISION（建议修复） | CONFIRMED/PENDING-P2 |
| REQ-BUG-CAND-006 | 插件 server 启动失败仍报 telemetry ready | wp-9 §6.1:159 | plugin/codriver.cpp:845-846 | P1-EVI harness 日志用例（无 ready 断言） | TBD-BUG-CAND-006：bind 失败 HARN 场景断言无 ready 或带失败标记 | S3/DECISION | CONFIRMED/PENDING-P2 |
| REQ-BUG-CAND-007 | setup POST 非法 JSON 无 catch → 挂起/unhandledRejection | wp-6 §4.1:78；ADR-003 | launcher.ts:637-650 | P1-EVI setup 测试（仅合法 body） | TBD-BUG-LAUNCH-001a/b（见 §4A）：400 invalid-json / 413 / 500 / 不挂起 | S2/**RESOLVED（ADR-003）** | **RESOLVED → REQ-BUG-LAUNCH-001** |
| REQ-BUG-CAND-008 | alreadyRunning 仅看 2xx，端口被占用误判 | wp-6 §4.3:80 | launcher.ts:715-724 | P1-EVI launcher 测试 | TBD-BUG-CAND-008：2xx 但非本产品响应 → 判定未运行 | S2/DECISION（建议修复） | CONFIRMED/PENDING-P2 |
| REQ-BUG-CAND-009 | Linux 落入 Windows 分支 | wp-6 §4.2:79；REQ-PLAT CLEANUP-001 | platform.ts:29-30 等 | P1 平台分支 mock（darwin/win32） | P6 CI Linux smoke；TBD-BUG-CAND-009：平台分支矩阵（linux→xdg-open 等） | S2/P6 | CONFIRMED/PENDING-P6 |
| REQ-BUG-CAND-010 | 到达播报重复 | wp-7 §4.3:65 | server.ts spoken 逻辑 | P1 未断言重复 arrived | TBD-BUG-CAND-010：到达→replan→不再 arrived | S3/DECISION | CONFIRMED/PENDING-P2 |
| REQ-BUG-CAND-011 | roadNumber 丢数字（rot_bd_44→ROT-BD） | REQ-NAV-048：1257 | apis/navigation 常量/提取 | P1 固化现状（间接） | TBD-BUG-CAND-011：提取矩阵（含数字/字母） | S4/DECISION | CONFIRMED/PENDING-P2 |
| REQ-BUG-CAND-012 | replan busy 返回 200+旧/空 route | wp-7 §4.2:64；ADR-007 | server.ts replan busy 分支 | P1 部分 HTTP 测试（未覆盖 busy） | TBD-BUG-CAND-012：并发 POST 串行排队、禁止 200+旧/空 route（ADR-007） | S3/**DECIDED-FIX（ADR-007）** | **DECIDED-FIX；P5 有意差异** |
| REQ-BUG-CAND-013 | mac 已修复的 DLC prefab/sector 过滤崩溃未需求化 | 03-known-defects.md:62 | mac 移植分支过滤逻辑（原实现已修） | P1 无真实 DLC 数据 | P5：未拥有 DLC 数据加载不崩溃；REQ-MAP 补正式过滤需求 | S1/REQUIREMENT | CONFIRMED/PENDING-P2/P5 |

## 7. 复现与验收命令（供 P3/P5）

- 证据 fixture 校验：读取 docs/refactor/evidence/bug2-bearing-samples.json，断言 stats 与 README 表一致（692/357；mean/std 如上）；样本条目字段齐全。
- BUG-1：P5 浏览器自动化（Playwright 或等价）：按 §3 步骤生成 239 帧 translateY 序列 JSON + 截图，断言唯一值/翻转次数；对照未修复版本自检（仅内部）。
- BUG-2：P3 Go 单测（公式/契约）+ P5 集成（真实样本残差/消息字段/浏览器视觉）；产物：residuals.json + 报告。
- LAUNCH-001：npx vitest run --config vitest.next.config.ts src-next/tests/p2-w3/platform-launcher（7 tests；现行 W3 证据）；P3 Go 集成测试 TBD-BUG-LAUNCH-001a/b。
- 证据复现脚本（现有）：src/scripts/extract-bug2-evidence.mts（仅用于重新提取证据，不参与 P3 断言）。
- P1 回归基线（不得修改）：cd src && npx vitest run（P1 全套）在修复前应保持原状；P2/P4 产品修复后 P1 测试仍应绿（测试只读旧行为 mock，不渲染像素/不使用真实数据）。

## 8. 未决问题（与 REQ-BUG §6 同步）

**已由 ADR 关闭（v0.2）**：pos/state 字段命名与缺失表示（ADR-006）；CAND-007（ADR-003 → REQ-BUG-LAUNCH-001）；CAND-012（ADR-007 串行排队）；退出码/Go error 映射（ADR-008）。

1. **CAND 剩余处置**：CAND-001/002/003/004/005/008/010 建议修复；CAND-006/009/013 纳入 P4/P6；CAND-011 保留或修复待定——见 REQ-BUG §4.2 / 本文件 §6 状态列。
2. BUG-1 浏览器测试技术选型与 MapLibre 版本固定；是否扩展所有 marker。
3. ETS2 真实数据验证范围。
4. BUG-2 协议增量（pos.b / state.posBearing）是否需要 API 版本号/兼容窗口；ADR-002 已定无跨版本兼容需求，需 P5 确认。
5. P1 固化旧行为用例的处理策略（保留证据 vs 参数化双模式）。
6. REQ-BUG-LAUNCH-001 与 CAND-012 的 P5 有意差异登记格式统一（ADR-003/ADR-007）。
7. CAND-013 正式需求归属（REQ-MAP 补条目）与 map 域 owner 对齐。

## 9. 证据与源码索引

| 证据 | 路径 | 用途 |
|---|---|---|
| 缺陷分析 | docs/refactor/03-known-defects.md | 现象/根因/复现参数/修复要求（BUG-1/2） |
| BUG-2 样本 | docs/refactor/evidence/bug2-bearing-samples.json | 357 直行残差主验收；公式/常量 |
| 证据说明 | docs/refactor/evidence/README.md | 统计阈值/筛选条件 |
| 提取脚本 | src/scripts/extract-bug2-evidence.mts | 证据可复现 |
| WP2 报告 | reports/wp-2-libs-map.md §5 | CAND-001；死代码/契约 |
| WP4 报告 | reports/wp-4-parser.md §5 | CAND-002；模块状态/防御分支 |
| WP5 报告 | reports/wp-5-generator.md §7 | CAND-003/004/005 |
| WP6 报告 | reports/wp-6-app-platform-launcher.md §4 | CAND-007/008/009 |
| WP7 报告 | reports/wp-7-app-server.md §4 | CAND-010/012 |
| WP8 报告 | reports/wp-8-web.md §6 | BUG-1 web 侧证据/测试模式 |
| WP9 报告 | reports/wp-9-plugin.md §6 | CAND-006；插件限制 |
| ADR 决策 | docs/refactor/ADR.md（ADR-003/006/007/008） | 字段/语义/错误映射定稿依据 |
| LAUNCH-001 现行测试 | src/src-next/tests/p2-w3/platform-launcher/setup-corrected.test.ts | 7 tests；ADR-003 corrected semantics（W3） |
| W3 验收报告 | reports/p2-w3-acceptance.md | W3 串行验收 PASS（86/86 文件 100%）；BUG-2/LAUNCH-001 相关实现回归证据 |
| 原实现锚点 | web/app.js:270-273,378-383,462-464,685,1171；server.ts:2297-2368；projections.ts:9-40；get-common-item.ts:71-78；launcher.ts:637-650 等 | 各 REQ 源码依据 |
