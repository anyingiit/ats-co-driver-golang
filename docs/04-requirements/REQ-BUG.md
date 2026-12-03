# REQ-BUG — 回归缺陷修复需求（P2 评审修订 v0.2）

| 项目 | 值 |
|---|---|
| 状态 | **P2 评审修订版**（2026-12-03；v0.2 按评审 P0-006/P0-007/ADR 定稿；不改变 P1 优先级，不改代码） |
| 修订 | **v0.2**（2026-12-03）：REQ-BUG-2 字段按 ADR-006 定稿（pos.b 必填 / state.posBearing 无位置时省略 / h 保留原语义）；新增 **REQ-BUG-LAUNCH-001**（ADR-003 正式需求）；CAND 状态按 P1 WP1-WP9 与 ADR-003/007 更新；退出码/Go error 映射引用 ADR-008（Q-LIBS-02） |
| 作者 | parser agent（原 WP4；task-18） |
| 依据 | docs/refactor/03-known-defects.md（session-172e3bc5 定量定位）、docs/refactor/evidence/bug2-bearing-samples.json（692/357 样本）、P1 各 WP 报告 §缺陷/风险、原实现源码（只读） |
| 权威范围 | 本文件是 **REQ-BUG-1 / REQ-BUG-2 / REQ-BUG-LAUNCH-001** 的权威需求条目；REQ-WEB-025/026、REQ-NAV-055 等域文档为下游引用方，冲突时以本文件为准 |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go 实现者、P5 回归执行者 |
| 关联 | docs/refactor/04-requirements/TRACEABILITY-BUG.md（证据/测试/验收映射）、03-known-defects.md、reports/（WP1–WP9）、REQ-WEB/REQ-NAV/REQ-MAP/REQ-PLAT/REQ-LAUNCH/REQ-PLUG/REQ-PARSER、docs/refactor/ADR.md（ADR-003/006/007/008） |
| 上游决策 | 用户决定第 2 条：重构完成后修复这些缺陷（03-known-defects.md:3）。即 Go 成品必须带修复，P5/P7 必须验证；P1 原实现保持只读（bug-for-bug 证据保留在 P1 测试中） |

---

## 0. 约定

### 0.1 BUG 与 CLEANUP 的边界

| 类别 | 定义 | 处理 |
|---|---|---|
| REQ-BUG-1 / REQ-BUG-2 | 已定量定位、用户可感知、修复方案明确的两个原生缺陷（03-known-defects.md） | P2 定稿为**必须实现的修复需求**；P4 Go 实现按修复后行为；P5 用本文验收方案回归 |
| REQ-BUG-CAND-* | P1 各 WP 报告发现的“疑似用户可感知的错误行为”，但尚未做 P2 决策（修复/保持 bug-for-bug/放弃） | P2 评审逐条决策；决定修复者升级为 REQ-BUG-<编号> 正式条目并补验收；决定保持者标注“保留原行为（P5 对照项）” |
| REQ-CLEANUP-P1-* | P1 报告中的健壮性/可维护性/死代码/可诊断性问题（非用户可见功能错误或不确定） | P2 清理清单；Go 实现不继承；权威细节在对应域文档的 CLEANUP 条目中 |
| 域内既有 ID | REQ-PLUG-CLEANUP-xx、REQ-LAUNCH-CLEANUP-xxx、REQ-PLAT-CLEANUP-xx、REQ-MAP 的 REQ-CLEANUP-MAP-xxx、REQ-BUG-GEN-CAND-*、REQ-PARSER-CLEANUP-xxx 等 | 保持原编号；本文只做**汇总索引**与分类建议，不重复定义 |

### 0.2 严重度（用于排序，不改变用户决定）

- S1 用户可见且每次出现（导航不可用/数据错误）
- S2 用户可见、条件性出现（特定布局/平台/数据）
- S3 误导性/可诊断性差、需排障
- S4 内部质量/死代码/防御代码

### 0.3 验收记号

- **P1**：原实现测试（只读证据，固化 bug 行为或提供对照）。
- **TBD-BUG-x-y**：P3/P5 待实现的验收测试 ID（本文件定义其语义与断言，测试名 P3 固化）。
- 角度单位统一为度（degree），方位角定义见 GLOSSARY §2：从真北顺时针 0..360。
- 验收数据必须可重复：证据 fixture 入库（docs/refactor/evidence/），测试不依赖真实游戏/用户目录；真实数据对照只在 P5 黄金样本流程中使用。

### 0.4 错误码与退出码映射（ADR-008）

- 本文件各 REQ 的 Go 实现错误契约与进程退出码统一按 **ADR-008（Q-LIBS-02）**：
  - 库/函数层返回 Go error（不直接 os.Exit；不复制原实现 readMapData 的 process.exit(1/2) 行为）；
  - CLI/入口层按 ADR-008 映射：缺文件 → exit 1，未知 focus city → exit 2；错误信息文本沿用 P1 已固化文本（P1 测试只读）；
  - P2 TS 重实现允许保留 exit 以通过 P1 测试（ADR-008 明文允许）；Go clean-room 实现以“error + CLI 映射”为准。
- HTTP/服务端类缺陷（如 REQ-BUG-LAUNCH-001）以 HTTP 状态码 + 响应体为契约，不走进程退出码；P3 断言状态码与 body（见 §3）。
- 并发 route 修复语义（禁止 200 + 旧/空 route；串行排队）由 ADR-007 决策，对应 REQ-BUG-CAND-012（见 §4），P5 按“有意差异”验收。
- 依据：ADR-008 Q-LIBS-02；ADR-003/ADR-007；REQ-UIAPI §7。

---

## 1. REQ-BUG-1 — 低速/任意速度下 truck marker 每帧上下抖动 1 CSS px

### REQ-BUG-1-01 现象（外部可观察，量化）

- 行为：truck marker（地图上蓝色圆+箭头）在相机跟随、heading-up、pitch 48/60 条件下，**垂直方向每帧或隔帧跳动 1 CSS px（= 3 物理 px，devicePixelRatio 3）**，水平方向不动；地图背景与路线不动（逐帧像素相关位移 = (0,0)，即不是地图渲染抖动）。
- 量化证据（session-172e3bc5 逐帧量测，03-known-defects.md:14-17）：
  - 竖屏低速段 t≈888–898（2–3 m/s）：marker bbox 中心 y 在 1705.4 ↔ 1708.3 设备 px 间翻转；x 恒定 601.4±0.23。
  - 横向低速段 t=138–152：419 帧对中 226 次 −3 px 跳。
  - 高速段 t=698–702（81 mph）：119 帧中仍 45 帧 −3 px 跳 → **不是低速专属**，只是低速时地图几乎静止所以最显眼。
- 复现条件（03-known-defects.md:24-26）：MapLibre GL JS 5.18.0；容器 402×791 CSS px；相机 padding top = round(0.44×h)；pitch 48；bearing 缓慢变化；marker 位于 padded 地图中心。
- 影响：S2。用户可感知的“箭头抖/跳动”，长时间导航视觉疲劳；不影响位置正确性（见 BUG-2-01 的位置量测）。
- 依据：03-known-defects.md:12-28；evidence/README.md:30-31；REQ-WEB-025（缺陷需求草稿）。

### REQ-BUG-1-02 根因链（必须逐条对应修复）

- 根因（全部在前端布局/渲染层，03-known-defects.md:19-22）：
  1. web/app.js:464 每帧 map.jumpTo({padding:{top: Math.round(h*0.44)}}) → padded 地图中心 y 常落在 x.5 半像素（h=791 时中心 569.5）。
  2. web/app.js:270-273 Marker 使用 MapLibre 默认 subpixelPositioning:false → 每次 moveend/位置更新把 marker 位置 Math.round 成整 CSS px。
  3. 真实中心投影坐标存在 ~1e-10 量级浮点抖动（bearing 每帧缓变）→ Math.round(569.5±ε) 在 569/570 间翻转 → 1 CSS px 上下跳；x 中心为整数，故水平不跳。
- 验证性复现（03-known-defects.md:24-26）：
  - 容器高 791：translateY 唯一值 [569,570]，239 帧 113 次翻转；
  - 容器高 790：0 次翻转；
  - bearing 固定：0 次翻转；
  - 设置 subpixelPositioning:true 后：translateY 恒 569.5，0 次翻转。
- 依据：03-known-defects.md:19-26；web/app.js:270-273、462-464；React 无关（纯 DOM transform）。
- 备注：本缺陷与 MapLibre 版本相关；Go 版 Web UI 保留为静态前端资产（master plan D2），因此修复落在静态资产与 P5 浏览器回归，而不是 Go 服务端。

### REQ-BUG-1-03 修复要求

- 行为：truck marker 的 maplibregl.Marker 构造参数必须包含 **subpixelPositioning: true**（与 element、rotationAlignment:'map'、pitchAlignment:'map' 同列）；不得改变 marker 的 DOM/样式/尺寸/锚点与位置更新时序。
- 约束：
  - 不修改 app.js:464 的 padding 取整逻辑（该逻辑决定相机可视区域，改动会改变构图）；修复只在 marker 子像素定位选项。
  - 适用于 truck marker；其他 marker（city/stop/poi）不受本 REQ 强制约束，但若同类抖动出现可复用同一选项（P5 可另立条目）。
  - heading-up 与 north-up 两种相机模式都必须不抖（bug 与旋转无关，只与半像素中心有关）。
  - 设备像素比 != 3 的终端同样修复；判据以 CSS px translateY 连续为准。
- 依据：03-known-defects.md:28；REQ-WEB-025；WJ/AJ 现状（web/app.js:270-273）。
- 验收：REQ-BUG-1-04。

### REQ-BUG-1-04 验收（可直接用于 P3 测试设计）

- **TBD-BUG-1a（DOM 稳定性，主验收）**：浏览器自动化（Playwright/等价物）加载真实 dashboard 静态资产 + mock/真实 MapLibre 5.x；构造：容器 402×791 CSS px、padding top = Math.round(0.44×791)=348、pitch 48、初始 bearing 0、以每帧 ≤0.02° 缓慢变化模拟 1e-10 级中心抖动（或直接使用 MapLibre 真实渲染 239 帧）；读取 truck marker 元素的 getBoundingClientRect().top（或 transform translateY）序列。断言：
  1. 序列**唯一值数量 = 1**（允许 ±0.01 px 的同一值），且该值 ≈ 569.5；
  2. 任意相邻帧差值绝对值 < 0.5 CSS px；
  3. 容器高 790 的对照用例也满足（0 次翻转）；
  4. bearing 固定时满足。
- **TBD-BUG-1b（修复敏感性/负向对照）**：在测试中构造“未设置 subpixelPositioning”的等价 marker（或读取构造选项断言其存在），验证上述序列会出现 ≥100 次翻转（239 帧样本）——证明测试能捕获缺陷（negative control）。
- **TBD-BUG-1c（选项契约）**：对 marker 构造做结构化断言：options.subpixelPositioning === true（mock Marker 即可，P3 最小测试）。
- **P5 回归**：用 03-known-defects.md 的原始复现参数（402×791、pitch48、bearing 缓变、MapLibre 5.18.0）复跑，输出 translateY 唯一值/翻转次数报告入库；真机平板按 1:1 像素抓取复核（可复用 P1 harness 的 DOM 截取模式）。
- 不做：P1 原实现测试已固化“未设置该选项”的现状（WP8 mock Marker 不渲染像素），不修改这些 P1 测试。
- 依据：03-known-defects.md:24-28；evidence/README.md:30-31；WP8 报告 §6。

### REQ-BUG-1-05 交付物与影响面

- 受影响资产：src/packages/apps/codriver/web/app.js（truck marker 构造处）；Go 版等价静态资产（P6 产物内）。
- 不受影响：Go 服务端/插件/协议；map 数据；P1 覆盖率（本修复属 P2/P4 之后的产品变更，P1 测试保持只读）。
- 验收证据保存：翻转次数/唯一值序列的 JSON + 截图到 docs/refactor/evidence/（P5 执行时登记）。
- 依据：03-known-defects.md:28；master plan §3.2 D2。

---

## 2. REQ-BUG-2 — 导航中箭头方向歪（缺子午线收敛角 γ）

### REQ-BUG-2-01 现象与“位置其实正确”的量测

- 行为：正常导航时箭头（truck marker）方向与道路/路线朝向不一致；heading-up 模式下箭头永远朝屏幕正上方（marker rotation = cam.bearing − map.getBearing() = 0），相对道路看起来歪且“横跨路面/偏离道路”；切到 north-up 仍然歪。
- 量化（03-known-defects.md:41-45）：
  - 视频量测：t=700（81 mph，pitch 60）路线相对箭头 −25.9°；末段竖屏低速（pitch≈48）−20.9°；与 pitch 放大预测 −27.4°/−21.3° 吻合（视觉放大 1/cos(pitch)）。
  - 真实遥测（plugin.log 1Hz，449 个 >15 m/s 直行样本）：游戏 heading 与“位置换算经纬度后的真实运动方位”差 −15.00°±0.69°，与投影计算的格网北偏差 −15.02° 一致。
  - 位置本身正确：箭头中心与路线中心线偏差约 3 设备 px（≈0.1 CSS px）——**“偏离道路”是歪箭头的视觉效果，不是位置错误**。
- 影响：S1（导航主功能视觉错误，用户明确报告）。所有 ATS 地图位置（越远离中央经线 −96° 越大；洛杉矶/凤凰城 −14.5°～−15.5°；东海岸反向 +10°）。
- 依据：03-known-defects.md:30-47；evidence/README.md:3-26；evidence/bug2-bearing-samples.json（description/formula/stats）。

### REQ-BUG-2-02 根因：格网北 vs 真北（含精确公式）

- 行为：游戏 heading 基于 **Lambert 等角圆锥（LCC）投影的格网北**；仪表盘把该值直接当作 MapLibre（WGS84/墨卡托、真北）的 bearing 使用，漏掉了**子午线收敛角 γ**（meridian convergence）。
- 公式（03-known-defects.md:36；evidence/bug2-bearing-samples.json formula 字段）：
  - γ(度) = n × (lng − lng0)，其中 ATS lng0 = −96°（中央经线）；n 为 LCC 的圆锥常数。
  - ATS：**n = 0.6304776973154274**（权威值；由 LCC 标准纬线 33°/45° 闭式公式计算得 0.6304776973154276，差异 2e-16 可忽略）。
  - 真北 bearing = 格网 bearing + γ。
  - 等价数值法（用于实现自检/无公式场景）：对游戏坐标 pos 与其“向北 100 格网米”的点各调用一次 toLngLat，再求两点在 WGS84 下的方位角差，即为该点 γ（与公式相关系数 ≈ 1.000044）。
  - ETS2（未来）：LCC 标准纬线 37°/65°，中央经线 +15°，n = 0.785270637178798；γ_ets2 = n × (lng − 15)。ETS2 的 mapOrigin=[50,15]。
- LCC 参数来源（src/packages/libs/map/projections.ts:9-40）：
  - ATS：standardParalel1=33、standardParalel2=45、mapOrigin=[39,−96]（lat0,lon0）、mapFactor=[−0.00017706234, 0.000176689948]、R=6,370,997 m（Clarke 1866 Authalic Sphere）。
  - ETS2：standardParalel1=37、standardParalel2=65、mapOrigin=[50,15]、mapOffset=[16660,4150]、mapFactor=[−0.000171570875, 0.0001729241463]。
- 数值示例（REQ-NAV-055）：lng=−118.24（洛杉矶）→ γ≈−14.02°；lng=−112.07（凤凰城）→ γ≈−10.13°；lng=−96 → 0°；东海岸 lng=−80 → +10.09°。
- 依据：03-known-defects.md:34-39；evidence/README.md:11-26；projections.ts:9-40；REQ-NAV-055。

### REQ-BUG-2-03 服务端修复点与消息契约（pos 与 state 两类消息）

- 修复原则：γ 计算必须在**有 LCC 投影参数的服务端**完成（Go 服务端），客户端（浏览器静态资产）不得做投影换算（REQ-WEB-026）。
- 输入：插件 channel truck.world.placement 的 pos=[X,Y,Z]（米；Y 向上）与 rot[0]（heading，0..1 逆时针自北）。
- 输出/契约（本文件权威；**按 ADR-006 定稿，字段命名与缺失表示不再开放**）：
  1. **pos 消息**（服务端在每次插件位置更新时广播，约 60 Hz；server.ts:2355-2368）：新增字段 **b: number（有位置时必填）**，含义为“真北 bearing 度，[0,360)，保留 2 位小数（四舍五入）”；无位置/数值非法时不广播 pos。既有 **h 字段保留原语义（插件原始格网 heading 0..1）且字段不删除**，但新客户端**不再使用 h**（ADR-006）。pos 仍含 p:[lng,lat] 与 v（m/s）。
  2. **state 消息**（服务端 10 Hz 快照；server.ts:2297-2353）：新增字段 **posBearing?: number**，语义与 pos.b 相同（同一时刻值，允许最多 1 个 state 周期的滞后）；**无位置/bearing 不可知时字段省略，绝不输出 null**（ADR-006 定稿；REQ-UIAPI §7-1/REQ-WEB-026 已一致）。
  3. 两条路径的值必须一致（同一 telemetry 帧 → 同一 b）；客户端 pos 路径与 state 回退路径都直接使用该值，不得再乘 (1−h)×360。
- 计算算法（实现自检要求）：
  1. 由 pos 的 X/Z 得 map 坐标 [x,y]=[X,Z]；
  2. lngLat = toLngLat(x,y)（LCC→WGS84，projections.fromAtsCoordsToWgs84）；
  3. gridBearing = ((1 − rot0) × 360) % 360（保留 1e-9 精度）；
  4. gamma = n × (lng − lng0)（ATS）；
  5. trueBearing = normalizeDeg(gridBearing + gamma)，normalizeDeg 到 [0,360)；
  6. 断言 |trueBearing − numericGammaMethod结果| ≤ 0.01°（实现自检，可放单元测试）。
- 依据：03-known-defects.md:47；evidence/bug2-bearing-samples.json（formula/lcc）；REQ-NAV-055；server.ts:2352-2368（pos 现状）；server.ts:2297-2353（state 现状）。

### REQ-BUG-2-04 客户端消费契约（web 静态资产）

- 行为（修复后）：
  - pos 路径：收到 {type:'pos', p, b, h, v} → 相机/箭头 bearing 取 b（度）；不再执行 ((1−h)×360)%360。
  - state 回退路径（10 Hz，当 1 s 无 pos 时）：取 state.posBearing（度）；该字段无位置时省略（ADR-006，不输出 null）——缺失时保持上一有效 bearing/不更新，不得把 null/undefined 当 0；不再调用 bearingOf(ch)（当前 web/app.js:378-383 的旧换算）。
  - 两条路径都不得在客户端做任何 LCC/γ 计算。
- 不变式：heading-up 下 marker 屏幕旋转角与地图 bearing 的差 ≈ 0 保留；north-up 下箭头方向 = trueBearing；pitch 60 时视觉偏差消失（pitch 只会放大残余误差，不改变方向）。
- 依据：03-known-defects.md:47-48；REQ-WEB-026；web/app.js:378-383,685,1171；server.ts:2352-2368。

### REQ-BUG-2-05 验收（可直接用于 P3/P5 测试设计）

- **TBD-BUG-2a（公式单元测试）**：γ 公式 vs 数值法（两次 toLngLat 求方位差）在若干点（lng=−96、−118.24、−112.07、−80、−100）误差 ≤0.01°；n 常量断言 = 0.6304776973154274（±1e-15）；ATS/ETS2 参数分别生效（ETS2 γ 用 lng0=15、n=0.785270637178798）。
- **TBD-BUG-2b（真实样本残差，主验收）**：读取 evidence/bug2-bearing-samples.json 的 straightSamples（357 条）：对每条样本用其 pos/rot0 按 REQ-BUG-2-03 算法计算服务端 bearing；断言：
  1. wrapAngle(serverBearing − trueBearing) ∈ (−1.5°, +1.5°) 对 **357/357** 条成立（已知 min −1.3222°/max 0.9886°）；
  2. |mean(residual)| ≤ 0.10°（已知 0.0089°）；
  3. std(residual) ≤ 0.60°（已知 0.325°）。
  说明：allSamples（692，含转弯）**不用于逐条断言**（转弯时相邻帧运动方位不等于车头朝向，残差 std 2.17°），只用于公式回归的均值断言（mean −0.0578°，可放宽 ≤0.3°）。
- **TBD-BUG-2c（消息契约/集成）**：服务端集成测试喂入一条 telemetry（pos/rot0），断言 pos 含 **b（有位置时必填）** 且与 state.posBearing 环差 ≤ 0.5°；**state.posBearing 有位置时存在、无位置时省略（不输出 null，ADR-006）**；pos.h 仍存在但客户端不使用。
- **TBD-BUG-2d（客户端消费）**：app-comms 测试：pos {b:123.4,h:0.1} → 相机 bearing=123.4（而非 (1−0.1)×360=324）；state {posBearing:123.4} 在 1s 无 pos 时同样使用 123.4；断言客户端不再调用旧 bearingOf 换算路径。
- **TBD-BUG-2e（浏览器视觉回归，P5）**：heading-up、pitch 60、路线直线样本：箭头屏幕方向与路线方向夹角 ≤1°（修复前 −25.9° 量级）；north-up 同测。
- P1 现状证据（只读，不修改）：app-pure.test.ts:118-122 固化旧 bearingOf (1−rot0)×360；wp3-small-units.test.ts:141-154 固化导航侧 position/bearing 旧语义；server routing.test.ts:157-158 断言 pos 消息形状（修复后需扩字段断言）。
- 依据：03-known-defects.md:41-53；evidence/README.md:19-26；REQ-NAV-055/REQ-WEB-026。

### REQ-BUG-2-06 边界/降级

- 无位置（插件未连接/车辆未生成）：不广播 pos.b；state.posBearing **省略（不输出 null，ADR-006）**；客户端不更新相机箭头。
- bearing 未知或数值非法（NaN/Infinity）：按“无位置”处理，不广播。
- 跨中央经线/角度回绕：normalizeDeg 到 [0,360)，残差比较必须按环形角度 wrap 后再断言。
- ETS2 地图：同一契约，n/lng0 按地图选择（服务端按 map 参数）；P2 需在 REQ-UIAPI/GLOSSARY 固化 ETS2 参数；若 P5 无 ETS2 真实数据，至少用公式单元测试与数值法覆盖。
- 旧客户端兼容：静态资产与服务端同版本发布，不承诺旧客户端；h 字段保留仅为降级观测。
- 依据：REQ-WEB-026 边界；server.ts:2355-2368；evidence bug2 filter 条件。

## 3. REQ-BUG-LAUNCH-001 — setup POST 非法 JSON 挂起（ADR-003，正式缺陷需求）

### REQ-BUG-LAUNCH-001-01 现象与根因

- 行为（P1 原实现）：启动器 setup 页 **POST /setup/game-dir** 收到非法 JSON body 时，async handler 内 JSON.parse 抛错且无 catch → **请求挂起**并产生 unhandledRejection（wp-6 report §4.1:78；launcher.ts:637-650）。
- 影响：S2。本机其他进程/损坏客户端可触发；请求无响应、日志出现未捕获异常。
- 决策：**ADR-003** 采纳修正语义为正式缺陷需求（与原实现不同，属**有意差异**；P5 回归按修复后行为验收，并登记到 P5 有意差异清单）。
- 关系：正式替代 REQ-BUG-CAND-007（CAND-007 状态改为 RESOLVED）；接口契约见 05-interfaces/launcher.ts 的 SetupCorrectedSemantics。

### REQ-BUG-LAUNCH-001-02 服务端契约（必须实现）

- 路由：POST /setup/game-dir；请求体 JSON（application/json）。
- **请求体上限 64 KiB（65536 bytes）**：超限 → HTTP **413**，body {"ok":false,"error":"body-too-large"}；不得继续解析（64KiB/65536 bytes 上限由 ADR-003 与 SetupCorrectedSemantics.bodyLimitBytes；400 invalid-json / 500 internal 由 SetupCorrectedSemantics 固化；413 body-too-large 与空 body 400 {"ok":false} 取自现行 authored 测试 setup-corrected.test.ts（7 tests））。
- 合法 body：JSON 对象 {"dir": string}；dir 允许恰好一对首尾双引号包裹（剥一对引号后 trim）。
- 响应矩阵（HTTP 状态码 + body 均为契约；任何路径都必须有响应、不得挂起、不得产生 unhandledRejection）：
  1. 非法 JSON / 非对象 body → **400** {"ok":false,"error":"invalid-json"}（例如 "{not json"）；
  2. body 为空 → 视为 {} → 目录校验失败 → **400** {"ok":false}（不得 crash/挂起）；
  3. dir 缺失/非字符串/目录不存在 → **400** {"ok":false}（沿用 P1 合法 dir 校验语义；body 不泄露内部路径）；
  4. 校验/持久化内部抛错 → **500** {"ok":false,"error":"internal"}；
  5. 合法 dir → **200** {"ok":true}，并持久化启动器状态（setup 完成）。
- 约束：非法输入不得调用 accept/persist；响应 Content-Length 正确并关闭连接；非法输入可重复请求（无状态污染）。
- 依据：ADR-003；wp-6 report §4.1:78；launcher.ts:637-650；05-interfaces/launcher.ts（SetupCorrectedSemantics：invalidJsonStatus=400、invalidJsonErrorCode=invalid-json、internalErrorStatus=500、bodyLimitBytes）；src/src-next/tests/p2-w3/platform-launcher/setup-corrected.test.ts（7 tests，W3）。

### REQ-BUG-LAUNCH-001-03 客户端/集成影响

- setup 页对 400/413/500 均按失败展示（不阻塞页面）；合法 200 后进入下一步。
- 与 ADR-003 的差异必须在 P5 有意差异清单登记：原实现“挂起 + unhandledRejection” vs 修复后“同步 4xx/5xx 响应”。
- P1 测试无该场景断言（P1-EVI 仅覆盖合法 body），P3/P5 按本 REQ 新增；P1 测试保持只读。

### REQ-BUG-LAUNCH-001-04 验收（可直接用于 P3/P5）

- **TBD-BUG-LAUNCH-001a（HTTP 集成）**：非法 JSON → 400 invalid-json；空 body → 400 {"ok":false}；超 64KiB → 413 body-too-large；内部抛错 → 500 internal；合法 dir → 200 {"ok":true}；所有用例均有响应（超时即失败）、无 unhandledRejection。
- **TBD-BUG-LAUNCH-001b（边界）**：body 恰好 65536 bytes 边界行为明确（≤65536 可解析，>65536 → 413）；带一对引号+空白的 dir 归一化；Content-Length/连接关闭。
- **W3 现行证据**：src-next 已实现并由 authored 测试覆盖：src/src-next/tests/p2-w3/platform-launcher/setup-corrected.test.ts（7 tests；ADR-003 corrected semantics）；W3 最终验收 PASS 见 docs/refactor/reports/p2-w3-acceptance.md（86/86 文件 100%）。
- **P5 有意差异对照**：对照原实现（挂起/unhandledRejection）与 Go 实现（4xx/5xx 响应），登记差异，不计为回归。
- 依据：ADR-003；wp-6 报告；REQ-LAUNCH；TRACEABILITY-BUG §4A。

---

## 4. 其他候选：REQ-BUG-CAND / REQ-CLEANUP-P1 汇总

> 来源：P1 WP1–WP9 报告 §缺陷/风险 + 03-known-defects.md“其他已记录”。**以下条目是 P2 决策输入，不自动进入 Go 实现**；每条给出分类建议（BUG=用户可感知错误 / CLEANUP=质量与健壮性 / REQUIREMENT=应写成正式行为需求）。

### 4.1 REQ-BUG-CAND（待决策的疑似用户可见缺陷）

| ID | 摘要 | 分类建议 | 严重度 | 现状/期望/影响 | 依据 | 验收建议 |
|---|---|---|---|---|---|---|
| REQ-BUG-CAND-001 | get-common-item 渡轮查找用 bItemUids[0] 取值而非命中的 uid，双非零 item uid 时误抛“ferry does not exist” | BUG（修复） | S2 | 现状 libs/map/get-common-item.ts:71-78；期望用 find 命中的 uid；影响渡轮链被误判不存在 | wp-2 report §5.1:97；测试 get-common-item.test.ts “throws when a ferry item exists but its uid does not match the first item” 已固化错误行为 | P3：构造 forward/backward 两个非零 uid 且 ferry 为后者，断言找到连接；P5 真实渡轮数据对照 |
| REQ-BUG-CAND-002 | parser mileage target 用 target.x && target.y 判空，坐标 0 被当缺失 | BUG（修复） | S3 | 现状 map-files-parser.ts:1094；期望 x!=null && y!=null；影响 0 坐标的目标位置输出缺失/错误 | wp-4 report §5.2:123；REQ-PARSER CLEANUP-002 / G-18 | 单测：位置 [0,0] 目标保留 x=0/y=0；真实数据核对 0 坐标目标 |
| REQ-BUG-CAND-003 | generator commands/footprints 忽略 dryRun，dry-run 仍写 GeoJSON/执行 tippecanoe | BUG（修复） | S3 | 现状 commands/footprints.ts；期望 dryRun 不产生任何写/外部命令；影响 dry-run 语义破坏、误写文件 | wp-5 report §7.2:327 | 单测：dryRun=true 时 fs/exec 调用次数=0；P3 clean-room 按需求实现 |
| REQ-BUG-CAND-004 | generator geo-json/achievements routesToPoints 把字符串解构为前两字符，USA 特殊运输 dlcGuard 计算成死代码 | BUG（修复） | S3 | 现状 filter(([from,to])=>...) 对 string 解构；期望按城市 token 正确匹配；影响成就 DLC 守卫/标记错误 | wp-5 report §7.3:328 | 单测：多城市 routes 输出 dlcGuard 正确；P5 黄金对照 |
| REQ-BUG-CAND-005 | generator achievements eachDeliveryPoint 对 California 崩溃（assert(set.size===1) 未处理 guard 0 空集） | BUG（修复） | S1（含 CA 数据） | 现状 geo-json/achievements.ts assert；期望空集降级/跳过或正确 guard；影响个别成就生成失败/中断 | wp-5 report §7.4:329 | 单测：guard 0 空集不抛；P5 全量成就生成 |
| REQ-BUG-CAND-006 | 插件 server 启动失败仍向游戏日志报 “telemetry ready” | BUG（修复） | S3 | 现状 codriver.cpp:845-846 无条件 ready；期望监听成功后才报；影响误导排障 | wp-9 report §6.1:159；REQ-PLUG-CLEANUP-01 | HARN bind-failure：无 ready 行或带失败状态；P3 需求化 |
| REQ-BUG-CAND-007 | setup 页 POST /setup/game-dir 非法 JSON 无 catch → 请求挂起 + unhandledRejection | BUG（**P2 RESOLVED：正式升级为 REQ-BUG-LAUNCH-001，ADR-003**） | S2（恶意/损坏客户端） | 现状 launcher.ts:637 附近 JSON.parse 无 catch；期望 400 并关闭；影响本机其他进程可致未捕获 rejection | wp-6 report §4.1:78；CLEANUP-LAUNCH-001；ADR-003 | 见 §3 REQ-BUG-LAUNCH-001-04（400 invalid-json / 413 body-too-large / 500 internal / 不挂起） |
| REQ-BUG-CAND-008 | alreadyRunning 只看 HTTP 2xx，8080 被其他本地服务占用时误判已运行并打开 /connect | BUG（修复） | S2 | 现状 launcher.ts:715-724；期望校验响应体/版本特征；影响首次启动打不开正确页面 | wp-6 report §4.3:80；CLEANUP-LAUNCH-007 | 测试：mock 2xx 但 body 非本产品 → 判定未运行；P5 真机 |
| REQ-BUG-CAND-009 | Linux 落入 Windows 平台分支（cmd.exe/explorer/tasklist/reg、.dylib 路径等） | BUG（跨平台缺口，P6 必须解决） | S2（Linux 用户） | 现状 platform.ts:29-30,54,151,207,249,266；期望 Linux 分支（xdg-open 等）；影响 Linux 不可用 | wp-6 report §4.2:79；REQ-PLAT CLEANUP-001；REQ-LAUNCH CLEANUP-012 | P6 CI Linux 冒烟；P3 平台接口矩阵测试 |
| REQ-BUG-CAND-010 | 到达播报重复（spoken 按 route.createdAt 重置，到达后重算/加点再次说 “You have arrived”） | BUG（修复，低危） | S3 | 现状 server.ts spoken 逻辑；期望同一目的地只播报一次；影响噪音 | wp-7 report §4.3:65 | 集成测试：到达后重算路线不重复 arrived；P5 日志核对 |
| REQ-BUG-CAND-011 | 导航 roadNumber 提取丢数字（rot_bd_44 → 'ROT-BD'） | BUG 候选（待确认是否用户可见） | S4 | 现状 REQ-NAV-048；期望正确号码；影响仪表盘路号显示 | REQ-NAV.md:1257；WP3 测试 | 单测：号码提取矩阵；P2 决策保留/修复 |
| REQ-BUG-CAND-012 | 并发 replan 在 routing_busy 时返回 200 + 旧/空 route，客户端可能当新结果 | 契约缺陷（**P2 决策修复：ADR-007 串行排队，禁止 200 + 旧/空 route**） | S3 | 现状 server.ts replan busy 分支；期望明确响应语义；影响 UI 一致性 | wp-7 report §4.2:64；REQ-NAV-054；ADR-007 | TBD-BUG-CAND-012（ADR-007）：并发 POST 串行/排队语义；P5 有意差异登记 |
| REQ-BUG-CAND-013 | mac 分支已修复的“未拥有 DLC 的 sector/prefab 过滤崩溃”未写入正式需求 | REQUIREMENT（必须固化） | S1（数据） | 现状 macos-port 已修（03-known-defects.md:62）；期望写成正式过滤需求（DLC guard 过滤/丢弃策略）并 P5 对照 | 03-known-defects.md:62；REQ-MAP §5 DLC 守卫 | P5：未拥有 DLC 的真实数据加载不崩溃；REQ-MAP 补条目 |

> **P2 评审决策（v0.2）**：CAND-007 已升级为 **REQ-BUG-LAUNCH-001**（ADR-003，RESOLVED）；CAND-012 已按 **ADR-007** 决策为“串行排队、禁止 200 + 旧/空 route”（DECIDED-FIX，P5 有意差异）；其余候选的证据已由 P1 WP2–WP9 报告确认（CONFIRMED），处置仍待 P2 决策（状态见 §4.2）。建议维持原规则：CAND-001/002/003/004/005/008/010 低风险修复；CAND-006/009/013 平台/协议相关纳入 P4/P6；CAND-011 保留或修复需 P2 定。

### 4.2 REQ-BUG-CAND 状态（P2 评审修订）

| ID | P2 状态 | 决策/依据 | 后续 |
|---|---|---|---|
| REQ-BUG-CAND-001 | CONFIRMED / PENDING-P2 | wp-2 report §5.1；建议修复 | P4/P5 |
| REQ-BUG-CAND-002 | CONFIRMED / PENDING-P2 | wp-4 report §5.2；建议修复 | P4/P5 |
| REQ-BUG-CAND-003 | CONFIRMED / PENDING-P2 | wp-5 report §7.2；建议修复 | P4/P5 |
| REQ-BUG-CAND-004 | CONFIRMED / PENDING-P2 | wp-5 report §7.3；建议修复 | P4/P5 |
| REQ-BUG-CAND-005 | CONFIRMED / PENDING-P2 | wp-5 report §7.4；建议修复 | P4/P5 |
| REQ-BUG-CAND-006 | CONFIRMED / PENDING-P2 | wp-9 report §6.1；平台/插件相关 | P4/P6 |
| REQ-BUG-CAND-007 | **RESOLVED** | **ADR-003 → REQ-BUG-LAUNCH-001（§3）** | P4/P5 有意差异 |
| REQ-BUG-CAND-008 | CONFIRMED / PENDING-P2 | wp-6 report §4.3；建议修复 | P4/P5 |
| REQ-BUG-CAND-009 | CONFIRMED / PENDING-P6 | wp-6 report §4.2；Linux 平台缺口 | P6 CI |
| REQ-BUG-CAND-010 | CONFIRMED / PENDING-P2 | wp-7 report §4.3；建议修复 | P4/P5 |
| REQ-BUG-CAND-011 | CONFIRMED / PENDING-P2 | REQ-NAV-048；保留 vs 修复待定 | P2/P5 |
| REQ-BUG-CAND-012 | **DECIDED-FIX** | **ADR-007：串行排队语义** | P4/P5 有意差异 |
| REQ-BUG-CAND-013 | CONFIRMED / PENDING-P2 | 03-known-defects.md:62；REQ-MAP 需补正式条目 | P2/P5 |

### 4.3 REQ-CLEANUP-P1（P1 报告清理候选汇总索引）

| 组 | 条目 | 说明/去向 | 依据 |
|---|---|---|---|
| 库契约 | REQ-CLEANUP-P1-001..006 | process.exit 于库内（mapped-data.ts:204,602）、geom.add 空参、fromZip basename 覆盖、BigInt JSON 全局契约需显式化、空错误信息、roundabouts 假定 Map | wp-1 report §6:98-103；WP4 已把 bigint hex 契约写入 REQ-PARSER OUT-003 |
| libs/map | dead：toVRoadStrings、angleBetween 防御 throw、routing ?? Infinity、isRouteKey/assertRouteKey 契约、Plymouth/travemunde/UK 常量、UnreachableError 对 bigint | wp-2 report §5:98-104；UK/PLYMOUTH 规则需 P2 写成显式需求（REQ-NAV/REQ-MAP） |
| navigation | 3 个上游测试 describe.skip（真实数据缺失）、TODO 边界（routeProgress undefined/degenerate route）、CLEANUP 死代码 | wp-3 report §6:117-119；REQ-NAV 附录 |
| parser | prefab-ppd:382 日志变量用错、logger warn/error 转调语义、sii-schemas 死变量+ajv 每文件 compile、scs ZLIB_HEADERLESS/ZSTD 不支持、模块级 Set 跨调用、def 断言脆弱、checkReference 不一致、TOBJ BGRA pitch/DDS 4B 对齐假设、死 else-throw/不可达防御分支 | wp-4 report §5:119-133；REQ-PARSER CLEANUP-001..018 |
| generator | pruneDeadEnds 死代码、防御不可达、真实数据测试依赖 skipIf | wp-5 report §7.1/7.5/7.6:326,330-331 |
| launcher | done 恒 false、progress.json 未校验、单槽回调、1800ms 固定等待、无单实例锁、.part 清理、UAC 字符串拼接注入、launcher.log 截断、createWriteStream 无 error handler、setup/status 信息暴露、ready 判定忽略 builder、报告链接超长、重试闪烁 | REQ-LAUNCH CLEANUP-002..023（权威表 REQ-LAUNCH.md:655-676）；建议 P2 全收编 |
| platform | Linux 缺口（见 CAND-009）、PowerShell 依赖/跨块截断、Piper 无超时、临时目录竞争、say aiff 清理、系统语音快照、codesign/xattr best-effort、steam-locate 依赖、平台常量固化 | REQ-PLAT CLEANUP-001..015（REQ-PLAT.md:640-654） |
| server | 单例无可关闭/无 export、TTS 平台耦合未注入、MAP_SCALE/etaCal 隐式常量、固定端口 25555、DLC 靠逐字解析 game.log 的脆弱性 | wp-7 report §4:63-69；GLOSSARY 固化 MAP_SCALE/etaCal 术语，其余 P2 |
| web | V8 覆盖插桩伪影（非缺陷）、keepAwake 真机权限、demo 与真实契约一致性 | wp-8 report §6:80-84 |
| plugin | configuration 属性无大小上限、WS 解析偏宽松（未 mask/超 4KiB 断连）、Linux SIGPIPE 防护缺失、URL 250 字符截断、POSIX 客户端注册表 64、日志无轮转 | wp-9 report §6.3-6.7:162-166；REQ-PLUG-CLEANUP-03..05 |
| 结构 | 构建脚本重复 ~70%、版本双源（launcher VERSION vs installer.iss）、仓库无 CI、src 为上游拷贝非 submodule | 03-known-defects.md:57-62；CLEANUP-LAUNCH-011；P6 CI |
| map/generator 域内候选 | REQ-CLEANUP-MAP-001..008（dividers 未加入 features、country feature 未消费、坐标系 offset 语义、readMapData 进程退出、applyOwnedDlcs 未捕获等）；REQ-BUG-GEN-CAND-001 | REQ-MAP.md §6；REQ-GEN.md §5；保持域内 ID |

### 4.4 其他“结构性缺陷”（03-known-defects.md:57-62）

1. 两个构建脚本 build.mjs/build-macos.mjs 约 70% 重复 → Go 单源构建脚本需求（P6），CLEANUP。
2. 版本号双源（launcher.ts VERSION='1.0.4'/installer.iss #define）→ 单源版本 REQ（NFR-PKG）。
3. 仓库无 CI → P6 三平台 CI 矩阵（NFR-XPLAT/NFR-MAINT）。
4. src/ 为 maps 上游拷贝而非 submodule → Go 重写消除依赖（结构说明，无需修复）。
5. mac 分支 prefab 过滤崩溃修复需正式需求（→ REQ-BUG-CAND-013 / REQ-MAP 补充）。

---

## 5. 优先级与里程碑

| 条目 | 决策阶段 | 实现阶段 | 回归阶段 | 备注 |
|---|---|---|---|---|
| REQ-BUG-1 / REQ-BUG-2 | **P2 已定稿（ADR-006：pos.b 必填 + state.posBearing 省略 + h 保留）** | P4 Go 服务端 + 静态资产修复 | P5（fixture/浏览器）/P7 | 用户要求必须修复 |
| **REQ-BUG-LAUNCH-001** | **P2 已定稿（ADR-003）** | P4（Go/launcher 服务端） | P5 有意差异对照 + P7 | 由 CAND-007 正式化；W3 authored 测试已绿 |
| REQ-BUG-CAND-001..005/008/010 | P2 评审（P1 已确认） | P4 或 P6 | P5 | 建议修复（状态见 §4.2） |
| REQ-BUG-CAND-006/009/013 | P2 评审（平台/协议） | P4/P6 | P5/P6 CI | 与跨平台矩阵绑定 |
| REQ-BUG-CAND-012 | **已决策修复（ADR-007）** | P4 | P5 有意差异 | 串行排队，禁止 200 + 旧/空 route |
| REQ-BUG-CAND-011 | P2 决策（保留 vs 修复） | 视决策 | P5 登记差异 | 需 P5 对照数据 |
| REQ-CLEANUP-P1-* | P2 清理评审 | 不进入 Go（删除/重设计） | — | P4 不得携带死代码/防御不可达 |

---

## 6. 未决问题（P2 评审剩余项）

**已由 ADR 关闭（v0.2）**：BUG-2 字段命名与 posBearing 缺失表示（ADR-006：pos.b + state.posBearing，无位置省略、不输出 null）；CAND-007（ADR-003 → REQ-BUG-LAUNCH-001）；CAND-012（ADR-007 串行排队）；退出码/Go error 映射（ADR-008 Q-LIBS-02）。

1. **CAND 剩余处置**：CAND-001/002/003/004/005/008/010 建议修复、CAND-006/009/013 纳入 P4/P6、CAND-011 保留或修复——需 P2 最终确认（状态见 §4.2）。
2. ETS2：n=0.785270637178798、lng0=15° 是否需 P5 真实数据验证（本机无 ETS2 游戏数据）；若 P5 缺数据，仅公式/数值法验收。
3. BUG-1 浏览器测试技术选型（Playwright vs 其余）与 MapLibre 版本固定（5.18.0？升级后抖动行为可能变化）；P5 固定版本并记录。
4. BUG-1 是否要求所有 marker 子像素化（本文件只强制 truck marker）；P2 决定是否扩展到 stop/city marker。
5. BUG-2 修复引入的协议增量（pos.b / state.posBearing）是否需要 API 版本号/兼容窗口；ADR-002 已定 Go 同时改服务端+客户端、无跨版本兼容需求，需 P5 对照确认。
6. P1 测试中固化旧行为的用例（app-pure.test.ts:118-122、wp3-small-units.test.ts:141-154、server routing.test.ts:157-158、get-common-item.test.ts 等）如何处理：保留为“原实现证据”并新增 P5 修复后断言，或参数化双模式；需 P2 约定。
7. REQ-BUG-LAUNCH-001 的 P5 有意差异登记格式/证据（ADR-003）：与其它有意差异（ADR-007）统一登记到 P5 差异清单。
8. CAND-013 的正式需求归属（REQ-MAP 补条目）需与 map 域 owner 确认。

---

## 7. 附录

### 7.1 证据索引

| 证据 | 路径 | 用途 |
|---|---|---|
| 缺陷分析 | docs/refactor/03-known-defects.md | BUG-1/2 现象、根因、复现参数、修复要求 |
| 遥测样本 | docs/refactor/evidence/bug2-bearing-samples.json（692/357；字段 lngLat/pos/rot0/gridHeading/trueBearing/gammaMeasured/gammaPredicted/deltaRaw/residualPredicted） | BUG-2 公式与残差验收 |
| 证据说明 | docs/refactor/evidence/README.md（统计表） | 验收阈值来源 |
| 提取脚本 | src/scripts/extract-bug2-evidence.mts | 证据可复现 |
| 视频量测 | 03-known-defects.md:41-45 | pitch 放大与预测吻合 |
| MapLibre 复现 | 03-known-defects.md:24-26；evidence README:30-31 | BUG-1 翻转次数/唯一值 |
| P1 报告 | reports/wp-2 §5、wp-4 §5、wp-5 §7、wp-6 §4、wp-7 §4、wp-9 §6 | 候选缺陷来源 |
| ADR 决策 | docs/refactor/ADR.md（ADR-003/006/007/008） | 字段/语义/错误映射定稿依据 |
| LAUNCH-001 现行测试 | src/src-next/tests/p2-w3/platform-launcher/setup-corrected.test.ts（7 tests） | ADR-003 corrected semantics 证据（W3） |
| W3 验收报告 | docs/refactor/reports/p2-w3-acceptance.md（86/86 文件 100%） | LAUNCH-001 及 BUG-2 相关实现的 W3 回归证据 |

### 7.2 关键源码锚点

- BUG-1：web/app.js:270-273（Marker 构造）、462-464（padding/jumpTo）；REQ-WEB-025；WP8 mock Marker harness（tests/web/helpers/harness.ts:177-190）。
- BUG-2：web/app.js:378-383（bearingOf）、685（state 回退）、1171（pos 路径）；server.ts:2352-2368（pos 现状 h=p.rot[0]）、2297-2353（state 快照）；projections.ts:9-40（LCC 参数）；evidence json formula/lcc/stats。
- REQ-BUG-LAUNCH-001：launcher.ts:637-650（JSON.parse 无 catch）；05-interfaces/launcher.ts（SetupCorrectedSemantics）；src/src-next/tests/p2-w3/platform-launcher/setup-corrected.test.ts；ADR-003。
- 候选：见 §4 各行“依据”。

### 7.3 验收伪代码（TBD-BUG-1a / TBD-BUG-2b）

    // TBD-BUG-1a（浏览器 DOM，Playwright 风格）
    打开 dashboard（mock WS 推送固定 pos）；
    setViewport({width:402,height:791});
    每 16ms 更新 pos，bearing = 0..0.02 缓慢变化，共 239 帧；
    ys = truckMarker.evaluate(el => el.getBoundingClientRect().top);
    assert new Set(ys.map(y => Math.round(y*100)/100)).size === 1;
    assert |ys[i+1]-ys[i]| < 0.5;
    // 负向对照：去掉 subpixelPositioning 时 unique>1 且翻转次数>=100

    // TBD-BUG-2b（真实样本）
    const fixture = readJson('docs/refactor/evidence/bug2-bearing-samples.json');
    for (const s of fixture.straightSamples) {
      const b = trueBearingDeg(s.pos, s.rot0);      // REQ-BUG-2-03 算法
      const r = wrapDeg(b - s.trueBearing);          // (-180,180]
      assert |r| < 1.5;
      residuals.push(r);
    }
    assert |mean(residuals)| <= 0.10 && std(residuals) <= 0.60;
    // TBD-BUG-LAUNCH-001a（HTTP 集成，P3/P5）
    POST /setup/game-dir body="{not json"          -> 400 {"ok":false,"error":"invalid-json"}
    POST /setup/game-dir body=65537 bytes          -> 413 {"ok":false,"error":"body-too-large"}
    POST /setup/game-dir (internal throw)          -> 500 {"ok":false,"error":"internal"}
    POST /setup/game-dir body={"dir":"/games/ATS"} -> 200 {"ok":true}
    assert 所有请求在超时内完成，且无 unhandledRejection
