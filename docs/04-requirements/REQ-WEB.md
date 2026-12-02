# REQ-WEB — Web 仪表盘（浏览器端）需求规格（P2 草案）

| 项目 | 值 |
|---|---|
| 状态 | **P2 修订版 v0.2（2026-12-03）** — task-109 收口 P1-009/012/013/017（buttons=12、HTTP=21、WS 11 payload+未知忽略、settings 权威=REQ-UIAPI §2.2） |
| 编写 | 2026-12-03，web agent（P1-WP8 owner） |
| 依据 | 原实现只读源码（web/app.js、widgets.js、demo.js、index.html、connect.html、setup.html、manifest.webmanifest、app.css；server.ts 静态服务/WS/HTTP；launcher.ts setup 页；build/build.mjs）；P1-WP8 测试与实际行为；03-known-defects.md |
| 读者 | P2 需求评审、P3 clean-room 测试作者、P4 Go 实现者、P5 UI 行为对照执行者 |
| 约束 | P3/P4 只能依据本目录 + 05-interfaces + 测试，不得阅读原代码；本文件描述**外部可观察行为**（DOM/网络/存储/像素），内部公式单列"算法规格"并给出公式与样例 |
| 关联 | 04-requirements/README.md（规范）、REQ-NAV.md（导航数据契约）、REQ-UIAPI（HTTP/WS 服务端契约，P2 并行编写）、TRACEABILITY-WEB.md（测试映射）、03-known-defects.md（REQ-BUG-1/2） |

### 0.1 P2 修订记录（task-109，2026-12-03）

| 评审项 | 裁定/修订 | 落点 |
|---|---|---|
| P1-009 buttons 默认 | 以 REQ-UIAPI §2.2/服务端 DEFAULT_SETTINGS 为准=12 个（engine/light/hblight/flasher4way/lblinker/rblinker/wipers/parkingbrake/cruiectrl/horn/parking_cams/beacon）；REQ-WEB 不再定义默认值，只在默认布局/demo 中使用 12 | §1 默认布局、REQ-WEB-061、REQ-WEB-110、§2.6 |
| P1-017 settings 双写 | schema/字段/默认值权威=REQ-UIAPI §2.2；REQ-WEB §2.6 改为“客户端采集点/使用点”视图，删除类型/默认列 | §2.6/REQ-WEB-071 |
| P1-012 HTTP 计数 | 21 项=客户端使用 19（含 connect 页）+契约补齐 2（meta/suggest）；§2.3 清单同步 | §2.3 |
| P1-013 WS 计数 | 11 类有 payload + 未知 type 忽略 = 12 条契约（与 REQ-UIAPI §2.7 一致） | §0/§2.4/REQ-WEB-091 |

**路径缩写**（本文件其余部分使用）：

| 缩写 | 真实路径（相对仓库根） |
|---|---|
| AJ | src/packages/apps/codriver/web/app.js（1261 行） |
| WJ | src/packages/apps/codriver/web/widgets.js（776 行，先于 AJ 加载） |
| DJ | src/packages/apps/codriver/web/demo.js（131 行，仅 ?demo 时加载） |
| IDX | src/packages/apps/codriver/web/index.html |
| CON | src/packages/apps/codriver/web/connect.html |
| SET | src/packages/apps/codriver/web/setup.html |
| MAN | src/packages/apps/codriver/web/manifest.webmanifest |
| CSS | src/packages/apps/codriver/web/app.css |
| SB | src/packages/apps/codriver/server.ts |
| LAUNCH | src/packages/apps/codriver/launcher.ts |
| BUILD | build/build.mjs |
| WP8 | src/packages/apps/codriver/tests/web/（P1 测试，8 文件 137 用例） |
| M8 | src/packages/apps/codriver/tests/web/helpers/harness.ts（WP8 测试基建） |
| TBW | TRACEABILITY-WEB.md（本域追踪矩阵） |

## 0. 范围与约定

### 0.1 覆盖范围（本域）

1. **页面与静态资源契约**：index/connect/setup 三个页面、manifest、静态服务映射（SB:2406-2735）、setup 页由 launcher 提供（LAUNCH:626-680）。
2. **地图渲染**：MapLibre 初始化、style/source/layer 契约、sprite 归一化、瓦片 URL、城市标签、路线线平滑。
3. **相机**：平滑跟随、速度→缩放、预测、bearing/pitch/padding、手势/跟随状态机、truck marker（含 REQ-BUG-1 子像素定位）。
4. **交互**：地图拖拽/长按/右键/点选菜单、地图按钮、编辑（Customize）模式与拖拽布局、搜索、收藏、停靠点菜单、sheet/toast。
5. **导航显示**：nav banner、junction view（自动缩放/车道/振动/then）、路线与停靠点 marker、行程/交付卡片、时间/ETA 格式、休息计划、事件列表。
6. **Widget 体系**：14 个 widget 定义 + 10 个普通按钮 + 28 个车辆控制、四区布局、默认布局、布局持久化、渲染缓存 key。
7. **设置/主题/单位/语音/常亮**：设置页 7 个 tab 与控件语义、settings 保存/应用、auto/day/night、imperial/metric、Web Speech 语音、Screen Wake Lock/video 回退、车辆控制与雨刷/车窗/收音机状态。
8. **通信**：WS 连接/重连与 11 类有 payload + 未知 type 忽略（12 条契约）的客户端处理、HTTP api() 同源调用清单（21 项）、错误降级、toast。
9. **连接页/setup 页**：轮询、二维码、游戏连接状态、setup 步骤渲染、错误/重试/打开日志/报告链接、setup→connect 跳转。
10. **demo 模式**（?demo）：假 server/假 WS、确定性数据、query 参数、localStorage 布局。
11. **缺陷需求**：REQ-BUG-1（箭头 1 CSS px 抖动，需 subpixelPositioning）与 REQ-BUG-2（bearing 收敛角）的 **web 侧契约**；WP8 发现的清理/死代码候选；V8 覆盖率观测伪影说明。

### 0.2 不在本域

- HTTP/WS 的**服务端语义与完整 schema**（REQ-UIAPI）、遥测 channel 语义（REQ-TEL）、地图瓦片生成与 DLC 守卫（REQ-MAP）、路线/ETA/语音短语算法（REQ-NAV）、建议算法（REQ-SUG）、setup 步骤的服务端流程（REQ-LAUNCH）。本域只描述**客户端如何使用**这些契约及浏览器内可观察行为。
- CSS 的具体视觉值（颜色/字号/间距）除影响行为/可测状态外不逐条需求化；**JS 依赖的 class/data 属性契约**在 §2.8 列出。
- site/ 营销站、浏览器扩展、非目标浏览器（IE 等）。

### 0.3 术语、单位与全局约定

| 约定 | 说明 | 依据 |
|---|---|---|
| 经纬度 | [lng, lat] WGS84 度；地图、路线、marker 均用该顺序；lat 用于 cos 修正 | AJ:112-116、AJ:621-649 |
| 游戏坐标/物理米 | 客户端不接触游戏坐标；服务端已换算。WS 的 p/lngLat 为经纬度，距离字段单位为米（游戏米，见 REQ-NAV §0.3） | SB:2297-2353 |
| 距离/速度 | 客户端显示按 settings.units 换算；内部速度 m/s、距离 m | AJ:19-43 |
| 时间 | WS 的 game.time/timing 为**绝对游戏分钟**（周一 00:00 起）；时区偏移以分钟计（shift）；客户端只做加/取模/格式化 | AJ:754-769、SB:2319-2327 |
| bearing/heading | pos.h 为游戏 heading 0..1（ATS：逆时针自北）；客户端换算 (1-h)*360（REQ-BUG-2 要求服务端改为修正后 bearing，见 REQ-WEB-026） | AJ:378-383、AJ:1171 |
| 角度 | 度，0=北，顺时针；angleDiff 归一化到 (-180,180] | AJ:405 |
| 屏幕单位 | CSS px（DOM/MapLibre 坐标）；设备像素由 devicePixelRatio 处理（不涉及手动换算） | AJ、REQ-BUG-1 |
| 时间常量 | 轮询/定时器单位 ms；游戏时间分钟 | 见 §1 |
| 语言 | UI 全英文（无 i18n；语言固定 en；详见 REQ-WEB-007） | IDX:2、REQ-WEB-007 |
| 同源 | 所有 HTTP/WS 均同源（dashboard 由 Co-Driver server 提供）；无跨域、无鉴权、仅本机/局域网 | SB:59-66 |

### 0.4 运行基线（P3/P4 必须保持）

| 项 | 值/要求 | 依据 |
|---|---|---|
| 浏览器能力 | 支持 MapLibre GL JS 5.18.0、WebSocket、fetch、localStorage、Canvas.captureStream（可选路径）、Web Speech（可选）、Fullscreen（可选）、Web Locks（可选） | BUILD:74-79、maplibre-gl 5.18.0 |
| 脚本形态 | 经典 script 元素（非 ES module、无打包器）：先 widgets.js 再 app.js；两者共享全局词法作用域（app.js 依赖 widgets.js 的 icon/ZONES/TELLTALES/CTL 等；widgets.js 运行期读取 app.js 的 settings/last/route/press/api 等） | IDX:156-159、WJ:2-6 |
| 加载顺序 | maplibre →（可选 demo）→ widgets.js → app.js；app.js 执行即接线并立刻 connect() | IDX:156-160、AJ:1259-1261 |
| 无离线缓存 | 无 Service Worker；静态资源 Cache-Control: no-cache；瓦片 no-cache + ETag（304 复用）；样式/脚本每次加载重新验证 | SB:2415-2427、SB:2489-2511 |
| 视口 | 100dvh 全屏布局；viewport-fit=cover、user-scalable=no；支持 safe-area 变量 | IDX:6、CSS:1-60 |
| 主题 | body[data-theme=night/day]（缺省 night 由 HTML 属性给出）；CSS 变量切换 | IDX:15、CSS:4-16 |
| 纯前端 | 无后端模板；页面内容全部静态；动态内容通过 HTTP/WS 获取 | 全文件 |

## 1. 全局常量表（公式/常量均给出出处）

### 1.1 单位与格式（AJ:19-43、AJ:754-769）

| 常量/规则 | 值 | 出处 | 语义 |
|---|---|---|---|
| 默认单位 | imperial（settings 为 null 时也按 imperial） | AJ:21 | imperial() = !settings 或 units 不等于 metric |
| mph 系数/取整 | 乘 2.23694，Math.round(abs(ms)) | AJ:22 | fmtSpeed |
| km/h 系数/取整 | 乘 3.6，Math.round(abs(ms)) | AJ:22 | 速度显示 |
| 英里换算 | m/1609.34 | AJ:27 | fmtDist imperial |
| 英尺最短段 | mi<0.2 → round(m 乘 3.28084/50) 乘 50 + ' ft' | AJ:28 | 例 10 m→'50 ft' |
| 英里显示 | mi<10 → toFixed(1) ' mi'；否则 round(mi) ' mi' | AJ:28 | |
| 公制距离 | m<1000 → round(m/10) 乘 10 ' m'；否则 (m/1000).toFixed(m<10000?1:0) ' km' | AJ:30 | |
| 时长 | t=round(s/60)；h=floor(t/60)；m=t%60；h>0 → 'H h M min'，否则 'M min'；null/非有限数 → '–' | AJ:32-36 | fmtDur |
| 短时长 | 同规则输出 'Hh Mm' / 'Mm' | AJ:39-43 | fmtDurShort（仪表/卡片） |
| 金额 | null→'–'；否则 美元符号 + Number.toLocaleString()（浏览器 locale 决定千分位） | AJ:37 | money |
| 时钟 | 绝对游戏分钟 m：d=DAYS[floor(m/1440)%7]、hh=floor((m%1440)/60)、mm=floor(m%60)，格式 'Ddd HH:MM'（HH/MM 两位补零）；非 number→'–' | AJ:755-760 | DAYS=['Mon'..'Sun'] |
| 目的地时间 | destTime(t,m,withDay=false)：加 t.tz.dest.shift 分钟后按 fmtClock；withDay=false 时去掉前 3 字符（仅 'HH:MM'）；若 t.tz.dest.abbr 存在追加空格+缩写；m 非 number→'–' | AJ:763-764 | 交付窗口/ETA |
| 当前位置时间 | hereTime(s,m)：加 s.clockTz.shift 分钟（缺省 0）后 fmtClock | AJ:765 | 游戏时钟 widget |
| 富余时间 | fmtSpare(min)：null→{text:'–',cls:''}；>=0→{'+Xh Ym' 或 '+Ym','good'}；<0→{'−…','bad'} | AJ:766-769 | 交付卡片 |
| 方向箭头 | dirArrow(d)：DIR 表优先；21..28→'⟳'；否则 '↑' | AJ:47-50 | |
| 方向文本 | dirText(d,exit)：21..28→'Roundabout, take exit '+(exit ?? '')；否则 DIR_TEXT[d] ?? 'Continue' | AJ:48-50 | nav banner |
| 时间格式串 | 客户端所有时间均按上述固定格式；不调用 Intl.DateTimeFormat | AJ:755-769 | |

### 1.2 地图与样式（AJ:112-251）

| 常量 | 值 | 出处 | 语义 |
|---|---|---|---|
| GEO_MPP_Z0 | 78271.517 | AJ:112 | MapLibre zoom0 米/像素（512px tile, 赤道） |
| 地图中心/缩放 | center [-119.0,35.4]、zoom 6、minZoom 3、maxZoom 18 | AJ:253-263 | 初始视图 |
| maxPitch | 60 | AJ:262 | pitch 上限 |
| 道路颜色 light | freeway ['#f5c242','#c98f1c']、divided ['#9aa4b1','#7d8794']、local ['#b9c0c9','#98a1ac'] | AJ:197-200 | [填充, casing] |
| 道路颜色 dark | freeway ['#b8963e','#5a4a24']、divided ['#6b7280','#3a3f47']、local ['#4b5059','#2b2f35'] | AJ:197-200 | |
| 区域颜色 light | 9 项 hsl：'hsl(200,8%,92%)','hsl(38,59%,76%)','hsl(38,64%,58%)','hsl(92,31%,70%)','hsl(0,100%,30%)','hsl(107,51%,43%)','hsl(201,53%,39%)','hsl(53,84%,53%)','hsl(267,46%,45%)' | AJ:202 | mapArea/prefab color 索引 |
| 区域颜色 dark | dark 对应 9 项（同色相低明度，见 AJ:203） | AJ:203 | |
| 陆地色 | night '#1a1a1a'；day '#f8f8f8' | AJ:195 | background |
| M2PX(z) | 2 的 z 次方 / 62500 | AJ:213 | 地图米→像素（ATS 纬度经验常数） |
| 道路真实宽 | ['*', ['coalesce',['get','w'],300], M2PX(z)] | AJ:214 | 服务器字段 w（地图米） |
| 道路宽插值 | 3:{freeway1.6,divided1.2,else0.9}、7:{2.4,1.8,1.3}、10:{max(类型宽, trueW(10))}、20:trueW(20)；指数插值 exp=2 | AJ:215-219 | |
| casing 宽 | ['interpolate',['exponential',1.5],['zoom'],3,0.5,8,1,14,2,16,3] | AJ:220 | 道路描边 |
| 路线宽 ROUTE_M | 135（约 1.5 车道 乘 4.5m 乘 20 游戏米） | AJ:224 | |
| 路线宽插值 | 5:3、10:6、12:max(6,135 乘 M2PX(12))、20:135 乘 M2PX(20)；exp=2 | AJ:225 | |
| 路线 casing 宽 | 5:5、10:9、12:max(9,135 乘 1.35 乘 M2PX(12))、20:135 乘 1.35 乘 M2PX(20) | AJ:226 | |
| sprite URL | location.origin + '/sprites'（MapLibre 会请求 sprites.json/.png/sprites@2x.json/@2x.png） | AJ:229、SB:2720-2725 | |
| 瓦片 source | {type:'vector', tiles:[origin + '/tiles/{z}/{x}/{y}.pbf'], minzoom:0, maxzoom:15} | AJ:231 | |
| 初始 currentNight | true（夜间） | AJ:825 | 首次 theme 判断前 |

### 1.3 相机与 junction（AJ:390-486、AJ:52-154）

| 常量/阈值 | 值 | 出处 | 语义 |
|---|---|---|---|
| SPEED_ZOOM | [[0,15.0],[6,14.5],[12,13.4],[18,12.4],[24,11.7],[30,11.1],[40,10.5]] | AJ:396 | 速度 m/s → zoom（线性插值，两端 clamp） |
| 无路线修正 | speedZoom 结果减 0.6（route 为 null 时） | AJ:403 | |
| cam 初始 | fix/prev null、vel [0,0]、pos null、bearing 0、zoom null、pitch 0、speed 0、baseZoom 15、userOffset 0、gesture false、snap true、lastFrame 0 | AJ:390-394 | |
| 速度 EMA | cam.speed = speed 乘 0.15 + 旧值 乘 0.85 | AJ:427 | |
| 位置窗口 | camHist 保留近约 120 ms；dt 在 (0.04,1.5) 才更新速度；dt>=1.5 清零；位移>=400 m 视为传送（清历史+snap） | AJ:410-428 | |
| 速度平滑 | 新速度=0.5 乘 旧值+0.5 乘 乘实测（deg/s） | AJ:422-423 | |
| 预测 ahead | min(0.35 s, (now-fix.t)/1000) | AJ:436 | |
| 位置平滑 | k = snap ? 1 : 1-exp(-dt 乘 14)；dt clamp [0,0.1] | AJ:433-439 | |
| bearing 平滑 | snap ? fix.bearing : (bearing + angleDiff(bearing,fix.bearing) 乘 (1-exp(-dt 乘 8)) + 360)%360 | AJ:440 | |
| zoom 插值 | rate=1.1 乘 dt；cam.zoom += clamp((zTarget-z) 乘 (1-exp(-dt 乘 2.5)), ±rate) | AJ:448-451 | |
| pitch 目标 | 无路线→0；有路线 junction active→40；否则 48+min(1,speed/30) 乘 12 | AJ:453 | |
| pitch 平滑 | += (目标-pitch) 乘 (snap?1:1-exp(-dt 乘 3)) | AJ:454 | |
| padding top | round(container.clientHeight 乘 0.44)（有路线时），否则 0 | AJ:464 | |
| junction 常量 | 见 REQ-NAV §1.3（BRANCH_ANGLE、leadSec 15、busy 乘 1.4、secs<=lead 或 toNext<=80m、near secs>6、now secs<=6、vibrate secs<=7 且 speed>3、lane show approaching 或 toNext<1500） | AJ:55-154 | 客户端显示阈值 |
| 手势定时 | touchstart>=2 指 → gesture；touchend 0 指后 150 ms 结束；wheel 后 400 ms 结束 | AJ:483-486 | |
| userOffset clamp | 正负 4 个 zoom level | AJ:480 | |

### 1.4 交互/布局/设置/存储常量（AJ/WJ）

| 常量/项 | 值 | 出处 | 语义 |
|---|---|---|---|
| LONG_PRESS_MS / MOVE | 500 ms / 10 px | AJ:492 | 地图与 marker 长按 |
| 菜单点击关闭防抖 | 600 ms（menuOpenedAt） | AJ:493、AJ:512 | |
| 振动模式 | 长按/菜单 30；junction [80,60,80]；超速 [120,80,120]；建议 [200,100,200]；到达 [300,100,300]；Enter helper 40；按键 20 | AJ:499,147,678,970,1181,727,850 | ms 数组 |
| toast | 3000 ms 自动隐藏；重复调用重置计时 | AJ:1189-1190 | |
| 搜索防抖 | 250 ms；查询 <2 字符隐藏结果 | AJ:589-606 | |
| WS 重连 | onclose 后 1500 ms 重连；badge 文案 'Reconnecting to PC…' | AJ:1186 | |
| 设置保存防抖 | step 控件 450 ms；保存成功闪烁 1400 ms | AJ:1116、AJ:1101 | |
| 布局键 layoutKey | (min(screen.w,screen.h)>=600 ? 'tablet':'phone') + '-' + (innerWidth>innerHeight?'landscape':'portrait') | WJ:509-512 | |
| 四区 | ZONES=['quick','cluster','side','dock']；ZONE_LABEL={quick:'Map shortcuts',cluster:'Instrument cluster',side:'Side panel',dock:'Dock'} | WJ:116-117 | |
| 区域允许类型 | BTN_ZONES=['dock','quick','side']；GAUGE_ZONES=['cluster','side','quick']；CARD_ZONES=['side'] | WJ:118-120 | |
| 默认布局 | quick:['stop:fuel','stop:rest','stop:service','btn:favs']；cluster:['speed','revs','fuel','telltales']；side:['delivery','trip','restplan']；dock=settings.buttons（缺省 12 个：engine/light/hblight/flasher4way/lblinker/rblinker/wipers/parkingbrake/cruiectrl/horn/parking_cams/beacon；REQ-UIAPI §2.2）过滤 CTL 后映射 'ctl:'+id | WJ:513-522；REQ-UIAPI §2.2 | |
| 拖拽阈值 | 卡片 hold 350 ms；滑动 >8 px 取消 tap/hold；toast 1.8 s 移除 justAdded；预览 rAF 缩放 | WJ:730-776、WJ:651-662 | |
| localStorage 键 | dl.headingUp、dl.mapButtonsFolded、dl.panelHidden、dl.winL、dl.winR、dl.radioOn、dl.speakHere；demo 额外 demoLayouts | AJ:15,320,324,865,867,1204、AJ:1135、DJ:13 | 前缀 dl. |
| 语音 | rate=clamp(0.5,2,1+rate/10)；volume=clamp(0,1,volume/100)；lang='en-US' | AJ:1205-1215 | |
| 常亮 | video 16 乘 16 canvas、captureStream(1)、1 s 帧、播放器 64 乘 64、opacity .01、z-index -1、muted/loop/playsinline/aria-hidden | AJ:1222-1257 | |
| 车窗 | 开 4000 ms、关 9000 ms；holdFor 分段 <=6000 ms，重复在 5500 ms 起每 5500 ms 加一次（末段 min(6000, ms-at+200)） | AJ:857-864 | |
| 雨刷 | 级别 0..3；按下后 3000 ms 内忽略遥测；遥测稳定 1200 ms 才跟随；关→0、开且 0→1；第 4 档时连发 4 次 wipersback（间隔 300 ms），wiperPressedAt=now+1200 | AJ:857-909 | |
| 编辑抽屉顺序 | 分组顺序 ['Instruments','Navigation','Stops','Delivery','Car controls','Camera','Display']；ZONE_PREF=['dock','side','cluster','quick'] | WJ:609-644 | |

## 2. 数据契约（P3/P4 客户端侧必须逐字段实现）

### 2.1 页面 DOM 契约（IDX；app.js/widgets.js 通过 id 查找）

| ID/class | 角色 | 必需属性/子元素 | 依据 |
|---|---|---|---|
| #app | 根网格布局（map/console/dock） | 无 | IDX:23 |
| #mapWrap / #map | 地图容器（MapLibre container id 'map'）；#map 有实际 clientHeight | #map 为 map ctor container | IDX:24-25、AJ:254 |
| #zone-quick / #zone-cluster / #zone-side / #zone-dock | 四个 widget zone；data-zone 同名 | 无 | IDX:43,69,70,73 |
| #console | cluster+side 容器 | 包含 #zone-cluster、#zone-side | IDX:68-71 |
| #navBanner | 导航 banner（hidden 初始） | #navArrow、#navDist、#navWhat、#navThen（含 #navThenArrow）、#laneStrip、#navProgress>#navProgressBar | IDX:27-36 |
| #searchBox / #searchInput / #searchResults | 搜索框（hidden） | input type=search | IDX:38-41 |
| #mapButtons | 地图按钮组 | #btnFold、#btnRecenter、#btnOrient、#btnSearch、#btnTheme、#btnEdit、#btnSettings | IDX:45-53 |
| #actionPrompt | Enter/加油/休息提示（hidden） | #apIcon、#apTitle、#apSub、#apInfo(hidden)、#apGo、#apClose | IDX:56-61 |
| #connBadge | 连接状态文字 | 初始 'Connecting…' | IDX:63 |
| #btnPanel | 隐藏/显示面板按钮 | 无 | IDX:65 |
| #editBar | Customize 工具栏（hidden） | #editAdd、#editReset、#editDone | IDX:77-82 |
| #drawer | 自定义抽屉（sheet，hidden） | .sheetHead、[data-close="drawer"]、#drawerList | IDX:83-87 |
| #pointMenu | 点选菜单（hidden） | #pointTitle、#pmNavigate、#pmReplace(hidden)、#pmFavourite、#pmCancel | IDX:90-96 |
| #stopMenu | 停靠点菜单（hidden） | #stopTitle、#smRemove、#smCancel | IDX:99-103 |
| #suggestion | 建议弹窗（hidden） | #sugReason、#sugStop、#sugInfo、#sugDetail(hidden)、#sugGo、#sugLater | IDX:106-115 |
| #jobSheet | 交付详情 sheet（hidden） | #jobEmpty、#jobCard(hidden)、#jobCargo/#jobFrom/#jobTo/#jobIncome/#jobPlanned/#jobEarliest/#jobDue/#jobLeft/#jobEta/#jobSpareLabel/#jobSpare、#btnSetEarliest | IDX:118-133 |
| #favSheet / #favList | 收藏 sheet（hidden） | #favList 初始 muted | IDX:136-139 |
| #camSheet | 倒车影像 sheet（hidden） | #camView、#camMsg、[data-press="parking_cams"] | IDX:142-146 |
| #settingsSheet | 设置 sheet（hidden） | #setSaved、#settingsForm（form onsubmit=false）、[data-close="settingsSheet"] | IDX:149-152 |
| #toast | 全局 toast（hidden） | 无 | IDX:154 |
| [data-close] | 任意 sheet 关闭按钮 | dataset.close = 目标 id | IDX:84,119,137,143,150、AJ:353 |
| [data-press] | 直接发送 press 的按钮 | dataset.press = mix 名（如 parking_cams） | IDX:145、AJ:910 |

### 2.2 localStorage 键（读：初始值；写：状态持久化）

| 键 | 类型/默认 | 写时机 | 读时机/作用 | 依据 |
|---|---|---|---|---|
| dl.headingUp | bool，默认 true | btnOrient 切换 | 首屏 headingUp；'↑'/'N' 文案 | AJ:15,336-337 |
| dl.mapButtonsFolded | bool，默认 false | btnFold | #mapButtons.folded | AJ:320-321 |
| dl.panelHidden | bool，默认 false | btnPanel | body.panelHidden | AJ:324-329 |
| dl.winL / dl.winR | bool，默认 false | L/R 车窗按钮 | 车窗按钮文案/LED | AJ:865,889-895 |
| dl.radioOn | bool，默认 false | 收音机按钮 | 收音机 LED/文案 | AJ:867,875-878 |
| dl.speakHere | bool，默认 true | 设置页 Speak on this device | speakHere 是否朗读 | AJ:1204,1135 |
| demoLayouts | JSON object，默认 '{}' | demo 模式 PUT /api/settings | demo 初始 layouts | DJ:13,49 |

### 2.3 HTTP 客户端调用清单（21 项=客户端使用 19+契约补齐 2；权威=REQ-UIAPI §6.1；同源；api(method,url,body) 统一 JSON）

| # | 方法/路径 | 请求体（客户端） | 客户端消费的响应字段 | 失败/降级 | 依据 |
|---|---|---|---|---|---|
| 1 | GET /api/cities | 无 | 数组 [{name,rank,lngLat}] | 失败静默（catch） | AJ:277-289 |
| 2 | GET /api/favourites | 无 | 数组 [{id,name,lngLat}] | 失败静默 | AJ:1259 |
| 3 | POST /api/favourites | {name,lngLat} | 非 error 时用返回列表 renderFavourites；error 时 toast | api() 网络错→'Server not reachable' | AJ:578-585 |
| 4 | DELETE /api/favourites/:id | 无 | 数组（渲染收藏列表） | 同上 | AJ:932 |
| 5 | GET /api/search?q=... | 无 | 数组 [{kind,name,detail,lngLat}]（kind 映射图标；空/非数组视为空） | api() 失败 toast | AJ:589-606 |
| 6 | POST /api/route | {lngLat,name,kind,mode}（mode: add/replace；选中点名为 'Selected point' 时上报 'Map point'） | {error?} | error→toast；网络→toast | AJ:525-533 |
| 7 | POST /api/route/job | 无 | {error?} | error→toast | WJ:267 |
| 8 | DELETE /api/route | 无 | 无 | 无 | AJ:266、WJ:266 |
| 9 | DELETE /api/route/stop/:id（encodeURIComponent） | 无 | {error?} | error→toast；成功 toast 按 kind | AJ:572-577 |
| 10 | POST /api/suggestion/accept | 无 | 无 | 无 | AJ:972 |
| 11 | POST /api/suggestion/dismiss | 无 | 无 | 无 | AJ:973 |
| 12 | GET /api/mapdlc | 无 | {detected,owned[]}（Owned 文案/未读取文案） | 失败忽略 | AJ:1123-1128 |
| 13 | GET /api/voices | 无 | 数组 [name]（填充 #pcVoiceSel；selected=settings.voice.pcVoice） | 非数组忽略 | AJ:1129-1133 |
| 14 | POST /api/voice/test | 无 | 无 | 成功 toast 'Speaking on the PC…' | AJ:1136-1139 |
| 15 | PUT /api/settings | 嵌套 patch（settings 子集，如 {theme}、{layouts:{key:L}}、{telltales:[]}、{voice:{pcVoice}}） | 完整 settings 对象（替换客户端 settings） | 失败/null 不更新 | AJ:1144-1147、WJ:600-604 |
| 16 | PUT /api/job/earliest | {earliest: number 或 null} | {error?} | error→toast；成功 toast 清空/保存 | AJ:773-792 |
| 17 | GET /sprites.json | 无 | {name:{width,height},...} | 失败→spriteNorm=null（用原始尺寸） | AJ:172-186 |
| 18 | GET /api/settings（仅 demo 客户端用） | 无 | demoSettings | demo 内部 | DJ:48-51 |
| 19 | GET /api/connect（connect 页） | 无 | {urls:[string], plugin:bool} | 失败显示等待/错误文案 | SB:2524-2526 |
| 20 | GET /api/meta（契约补齐；客户端当前不消费） | 无 | {bounds:[4], mapMPerGameM:number, laneM:4.5} | 忽略（P5/第三方可用） | SB:2518-2524；REQ-UIAPI-001 |
| 21 | POST /api/suggest（契约补齐；WB suggestStop/页面建议按钮） | {} 或 {kind?} | stop 对象 | error→toast；P5 断言 | REQ-UIAPI-022；WB P2-W2j |

### 2.4 WebSocket 契约（客户端处理；11 类 payload + 未知 type 忽略=12 条契约，权威=REQ-UIAPI §2.7）

> 计数口径：11 类有 payload 的服务端消息（hello/state/pos/refuel/route/suggestion/settings/arrived/notice/mapdata/say）+ 1 条未知 type 忽略规则 = 12 条契约；与服务端/UIAPI 一致。

| 消息 type | 服务端字段（客户端读取） | 客户端行为 | 依据 |
|---|---|---|---|
| hello | settings, route, suggestion | applySettings；showRoute；showSuggestion | AJ:1174-1178 |
| state | connected, paused, lngLat, ch, truck, job, timing, here, fuelPct, damage, plan, jobProgress, restPlan, events, clockTz, nav | render(s) 全量刷新（§4.5）；服务端 10 Hz | AJ:666-701、SB:2297-2353 |
| pos | p:[lng,lat], h:heading 0..1, v:speed m/s | lastPosStream=performance.now()；camFix(p, (1-h) 乘 360, abs(v)) | AJ:1171、SB:2355-2370 |
| refuel | active:bool, pct?:number | refuelActive=active；结束且 pct 非空→toast 'Fuel N %'；重渲染 renderPlace(last.here) | AJ:1173 |
| route | route | showRoute(route) | AJ:1178 |
| suggestion | suggestion | showSuggestion(suggestion) | AJ:1179 |
| settings | settings | applySettings(settings) | AJ:1180 |
| arrived | name, stop?:bool | toast（'Stop reached: ' 或 'Arrived: '）+name；vibrate [300,100,300] | AJ:1181 |
| notice | text | toast(text) | AJ:1182 |
| mapdata | 无 | reloadMapData() | AJ:1183 |
| say | text, urgent?, rate?, volume? | speakHere(text,urgent,rate,volume) | AJ:1184 |
| 未知 | 无 | 忽略（不抛异常） | AJ:1168-1185 |

客户端→服务端消息（JSON 字符串；仅 ws.readyState===1 时发送）：

| 形状 | 触发 | 语义 | 依据 |
|---|---|---|---|
| {press: mix} | press(mix) / 按钮 tap | 插件 input mix 单击 | AJ:850 |
| {press: mix, hold: ms} | press(mix,hold) / 车窗 / 长按类按钮 | 按住 ms（<=6000） | AJ:850,861-864 |
| {action:'engine', want?:'on' 或 'off'} | 引擎控制 / Enter helper | 两段式引擎 | AJ:741-745、WJ:873 |
| {action:'refuel'} | 加油按钮 | 加满/停止 | AJ:747、AJ:972 |

> 服务端接收/校验语义属 REQ-UIAPI/REQ-TEL；客户端只负责上述 JSON 形状与 readyState 守卫。

### 2.5 查询参数与页面路由

| 入口 | 行为 | 依据 |
|---|---|---|
| GET /（server） | 返回 web/index.html | SB:2726-2735 |
| GET /connect（server） | 返回 web/connect.html | SB:2726-2735 |
| GET /<其他路径>（server） | APP_DIR/<path> 静态文件；路径含 '..' → 403 | SB:2726-2735 |
| GET /（launcher setup 阶段） | 返回 setup.html（未匹配路径同样返回 setup.html） | LAUNCH:626-680 |
| GET /setup/status | 返回 status JSON（no-cache） | LAUNCH:630-636 |
| POST /setup/game-dir {dir} | 校验 ATS 目录（含 base_map.scs）；成功 200 并持久化，失败 400 | LAUNCH:637-650 |
| POST /setup/retry | 触发地图构建重试 | LAUNCH:651-655 |
| POST /setup/open-logs | 打开日志目录 | LAUNCH:656-660 |
| GET /icon.svg（setup 页） | 返回 icon.svg | LAUNCH:661-666 |
| /api/connect | GET：{urls:[string], plugin:bool} | SB:2524-2526 |
| /api/qr.svg?u=url | 仅接受 http 且 IPv4:端口 的 URL（正则 SB:2527-2536）；否则 400；返回 SVG | SB:2527-2549 |
| ?demo | index 内联脚本匹配 ?demo 或 &demo 参数后 document.write 引入 demo.js | IDX:157 |
| demo 子参数 | ?theme=auto/day/night、?drive、?here=company/service/fuel/rest、&engine、?early=1 | DJ:15-16,104-112,121 |

### 2.6 settings 对象契约（客户端消费视图；**字段/默认值权威=REQ-UIAPI §2.2**）

> 本表只列客户端采集点/使用点；类型/默认值不再在 REQ-WEB 重复定义，逐字段以 REQ-UIAPI §2.2 与服务端 DEFAULT_SETTINGS 为准。buttons 默认=12（见 §0.1）。

| 路径 | schema/默认（权威=REQ-UIAPI §2.2） | 客户端采集点 | 客户端使用点 |
|---|---|---|---|
| units | 见 REQ-UIAPI §2.2（不在此重复） | 设置→Display | imperial/fmtSpeed/speedUnit/fmtDist |
| theme | 见 REQ-UIAPI §2.2（不在此重复） | Display / 地图主题按钮 | cycleTheme/autoTheme/themeIcon/mapStyle |
| routeMode | 见 REQ-UIAPI §2.2（不在此重复） | Navigation | 仅回传（路由由服务端用） |
| autoRouteJob | 见 REQ-UIAPI §2.2（不在此重复） | Navigation | 仅回传 |
| suggestions | 见 REQ-UIAPI §2.2（不在此重复） | Stops | 仅回传 |
| fuel.enabled | 见 REQ-UIAPI §2.2（不在此重复） | Stops | fuel widget low 阈值判断 |
| fuel.thresholdPct | 见 REQ-UIAPI §2.2（不在此重复） | Stops | fuel widget .low |
| fuel.prefer | 见 REQ-UIAPI §2.2（不在此重复） | Stops | 回传 |
| rest.enabled | 见 REQ-UIAPI §2.2（不在此重复） | Stops | 无（回传） |
| rest.thresholdMin | 见 REQ-UIAPI §2.2（不在此重复） | Stops | rest widget .low、休息建议数据源 |
| rest.prefer | 见 REQ-UIAPI §2.2（不在此重复） | Stops | 回传 |
| rest.planOnRoute | 见 REQ-UIAPI §2.2（不在此重复） | Stops | 回传 |
| rest.useSpareTime | 见 REQ-UIAPI §2.2（不在此重复） | Stops | 回传 |
| rest.durationMin | 见 REQ-UIAPI §2.2（不在此重复） | Stops | restAllowance 全文睡眠判断（缺省 600） |
| speeding.enabled | 见 REQ-UIAPI §2.2（不在此重复） | Navigation | isSpeeding |
| speeding.toleranceMph | 见 REQ-UIAPI §2.2（不在此重复） | Navigation | isSpeeding（公制额外乘 1.609） |
| damage.enabled | 见 REQ-UIAPI §2.2（不在此重复） | Stops | 回传 |
| damage.thresholdPct | 见 REQ-UIAPI §2.2（不在此重复） | Stops | damage widget low/crit、telltale damage |
| actionPrompt.enabled | 见 REQ-UIAPI §2.2（不在此重复） | Stops | 服务端 placeHere（客户端只采集，不判断） |
| keepAwake | 见 REQ-UIAPI §2.2（不在此重复） | Display | keepAwake（false→release） |
| delivery.windowHours | 见 REQ-UIAPI §2.2（不在此重复） | Arrival | 回传（服务端窗口猜测） |
| voice.output | 见 REQ-UIAPI §2.2（不在此重复） | Voice | voiceTest 分支（device→本机朗读） |
| voice.guidance/stops/suggestions | 见 REQ-UIAPI §2.2（不在此重复） | Voice | 回传 |
| voice.rate | 见 REQ-UIAPI §2.2（不在此重复） | Voice | 本机朗读 rate |
| voice.volume | 见 REQ-UIAPI §2.2（不在此重复） | Voice | 本机朗读 volume |
| voice.pcVoice | 见 REQ-UIAPI §2.2（不在此重复） | Voice（GET /api/voices 列表） | 回传 |
| voice.earlyM | 见 REQ-UIAPI §2.2（不在此重复） | Voice | 回传 |

| mapDlc | 见 REQ-UIAPI §2.2（不在此重复） | Map | 回传（变更触发服务端重建瓦片→mapdata） |
| eta.fuelStopMin | 见 REQ-UIAPI §2.2（不在此重复） | Arrival | 回传 |
| eta.serviceStopMin | 见 REQ-UIAPI §2.2（不在此重复） | Arrival | 回传 |
| eta.pointStopMin | 见 REQ-UIAPI §2.2（不在此重复） | Arrival | 回传 |
| eta.lightWaitSec | 见 REQ-UIAPI §2.2（不在此重复） | Arrival | 回传 |
| eta.stopSignWaitSec | 见 REQ-UIAPI §2.2（不在此重复） | Arrival | 回传 |
| junction.autoZoom | 见 REQ-UIAPI §2.2（不在此重复） | Navigation | updateJunction |
| junction.leadSec | 见 REQ-UIAPI §2.2（不在此重复） | Navigation | updateJunction |
| junction.lanes | 见 REQ-UIAPI §2.2（不在此重复） | Navigation | renderLanes show |
| junction.vibrate | 见 REQ-UIAPI §2.2（不在此重复） | Navigation | 振动 |
| camera.enabled | 见 REQ-UIAPI §2.2（不在此重复） | Camera | autoReverseCamera |
| camera.autoOnReverse | 见 REQ-UIAPI §2.2（不在此重复） | Camera | autoReverseCamera |
| layouts | 见 REQ-UIAPI §2.2（不在此重复） | Customize 模式 | currentLayout/mountLayout/saveLayout |
| telltales | 见 REQ-UIAPI §2.2（不在此重复） | Display | telltales widget 过滤 |
| telltalesHideOff | 见 REQ-UIAPI §2.2（不在此重复） | Display | body.hideOffTelltales（CSS 隐藏未点亮灯） |
| buttons | 见 REQ-UIAPI §2.2（不在此重复） | 服务端默认；客户端只读 | defaultLayout dock |

### 2.7 route / state / suggestion 客户端消费字段（服务端 schema 见 REQ-UIAPI）

| 对象 | 客户端读取字段 | 说明/缺省 |
|---|---|---|
| route | destination{id,kind,name,lngLat}、stops[]{id,kind,name,lngLat,n,final}、hasJob、finalIsJob、line:[lng,lat][]、distance、duration、steps[] | line<3 点或缺失→applyRouteLine 传空/原样；stops 缺省 [] |
| route.steps[i]（nav.next/after） | direction（数字或字符串）、exit、banner、distance、lngLat、lanes[]{branches:number[],active?:number} | direction 以 Number() 处理 |
| state.nav | next、after、nextIndex、toNext、offRoute、remaining、eta、progress、progressIndex | 缺省 null → banner 隐藏、junction 关闭 |
| state.job | cargo、from、to、income、plannedKm、cargoDamage、cargoMass | 缺省 null → No delivery |
| state.timing | now、due、dueIn、eta、etaSource（game 或其它）、earliest、earliestGuessed、spare、early、tz.dest{shift,abbr} | 见 REQ-WEB-057 |
| state.plan | stops[]{kind,name,n,arriveMin,stayMin}、driveMin、waitMin、stopMin、lights、signs | 可缺省 |
| state.jobProgress | value 0..1、leftM、plannedM | 缺省→progress 行隐藏 |
| state.restPlan | type（required/spare/wait/其他）、name、etaMin、detail | 缺省→空态 |
| state.here | kind、name、action、needEngineOff、engineOn、jobPlace | 缺省→Enter helper 隐藏 |
| state.damage | parts{name:pct}、worst、max（百分比） | 缺省→– |
| state.events | [{id,attr:Record}]（最近 <=5） | 缺省 [] |
| state.clockTz | {shift,abbr} | 缺省→本机时间不加偏移/无缩写 |
| state.truck | 'rpm.limit' 等 | rpm 上限缺省 6500 |
| state.ch | 见 §2.9 | 缺省 {} |
| suggestion | kind（fuel/rest/service/其他）、reason、stop{name,lngLat,facilities[]（gas_ico/parking_ico/service_ico/garage_large_ico）、distance、duration、detour?、detail?} | 缺省/null→隐藏 |

### 2.8 JS/CSS class 契约（JS 切换；CSS 消费）

| 选择器/class | 设置者 | 语义 |
|---|---|---|
| body[data-theme] | autoTheme/HTML 初始 | night/day 主题变量切换 |
| body.navigating | showRoute | 有路线 |
| body.panelHidden | btnPanel/store | 隐藏 console |
| body.editing | setEditing | Customize 模式 |
| body.hideOffTelltales | mountLayout | 隐藏未点亮警告灯 |
| .zone[data-zone]/[data-label] | IDX/mountLayout | 区域类型与编辑标签 |
| .zone.accept/.deny | markZones/beginDrag | 可放置/不可放置高亮 |
| .w / .w[data-id] / .w.placeholder / .w.dragGhost / .w.inPreview / .w.justAdded / .w.lifted | createWidget/drag/drawer | widget 节点状态 |
| .w.over/.low/.crit/.none/.round/.half/.cell/.card/.empty/.required/.sent/.engine/.on/.blink | widget update/按钮状态 | 视觉状态 |
| .folded | btnFold | 地图按钮折叠 |
| .setRow.off[data-dep] | renderSettings | 依赖开关置灰 |
| .setNav button.on / .seg button.on | renderSettings | 选中态 |
| .setBody | renderSettings | 滚动容器 |
| .wcard.used/.pick/.lifted | refreshDrawer/编辑手势 | 抽屉卡片状态 |
| .wprev / .wmeta / .wto | refreshDrawer | 预览/说明/放置按钮 |
| #editBar[hidden] / #drawer[hidden] | 编辑模式 | 显示/隐藏 |
| #toast[hidden] / #setSaved.show / #navBanner.near/.now/.off / #navBanner[hidden] | 交互 | 状态 |
| .tt[data-tt].on/.blink | telltales | 警告灯 |
| .progLine[hidden] / .pbar i[style.width] / .pct | trip/delivery | 进度条 |
| .dvBar 子元素 width/left、.st 刻度、.tEta/.tNow/.tDue[hidden] | delivery | 时间轴 |
| #actionPrompt.engine/.sent、dataset.kind/dataset.icon | renderPlace | Enter helper |

### 2.9 telemetry ch 键（客户端读取；服务端语义见 REQ-TEL）

| ch 键 | 客户端用途 | 依据 |
|---|---|---|
| truck.speed | 速度表、isSpeeding、相机速度 | AJ:22,678,685 |
| truck.engine.rpm / truck.displayed.gear / truck.engine.enabled / truck.electric.enabled | revs/gear widget、引擎按钮/标签 | WJ:175-184,872 |
| truck.light.beam.low / high、truck.light.beacon、truck.hazard.warning、truck.lblinker、truck.rblinker | 车灯/转向灯/警告灯与 CTL | WJ:68-111 |
| truck.brake.parking / truck.cruise_control / truck.wipers / truck.fuel.warning | parkingbrake/cruiectrl/wipers/telltale fuel | WJ:74-108 |
| truck.navigation.speed.limit | 限速牌、超速判断 | AJ:678、WJ:158 |
| truck.fuel.range | fuel widget 主值 | WJ:190-194 |
| rest.stop | 休息计时 | WJ:200-209 |
| game.time | 游戏时钟、auto 主题、trip 到达时间 | AJ:231,829、WJ:230,300 |
| truck.world.placement pos[x,y,z]/rot[0] | bearing 回退路径（服务端算时区） | AJ:380-383 |
| truck.navigation.distance | 服务端 jobProgress 使用（客户端不读） | SB:2394 |

## 3. REQ 索引

| REQ | 标题 | P1-WP8 覆盖 |
|---|---|---|
| REQ-WEB-001 | index 文档/视口/PWA 元数据 | 部分（DOM 由 harness 加载） |
| REQ-WEB-002 | 页面结构、DOM id 与脚本加载顺序 | 是（smoke/app-*） |
| REQ-WEB-003 | ?demo 条件加载 demo.js | 是（demo） |
| REQ-WEB-004 | 静态资源与 MIME/缓存/403 契约（服务端） | 否（WP7/REQ-UIAPI） |
| REQ-WEB-005 | PWA manifest 与安装体验 | 否（无 P1 测试） |
| REQ-WEB-006 | 无 Service Worker/离线降级 | 部分（断线重连/失败静默） |
| REQ-WEB-007 | 语言与本地化（English only） | 部分（间接） |
| REQ-WEB-008 | 浏览器基线与经典脚本约束 | 是（harness 验证） |
| REQ-WEB-010 | MapLibre 初始化参数与交互禁用 | 是（app-map/smoke） |
| REQ-WEB-011 | 地图 style source/layer 契约 | 是（app-pure mapStyle） |
| REQ-WEB-012 | 道路/区域/路线 paint 公式 | 是（app-pure mapStyle） |
| REQ-WEB-013 | sprite 图标尺寸归一化 | 是（app-map） |
| REQ-WEB-014 | 瓦片与 sprite URL 契约 | 部分（URL 断言） |
| REQ-WEB-015 | 城市标签 Marker 显示规则 | 是（app-map） |
| REQ-WEB-016 | 主题样式与 auto/day/night | 是（app-map） |
| REQ-WEB-017 | mapdata 重建（style 重建+相机恢复） | 是（app-map） |
| REQ-WEB-020 | 相机状态模型与速度→zoom | 是（app-pure/map） |
| REQ-WEB-021 | camFix 位置/速度测量 | 是（app-map） |
| REQ-WEB-022 | camFrame 预测/平滑/zoom/pitch/padding | 是（app-map） |
| REQ-WEB-023 | 跟随即手势缩放偏移 | 是（app-map） |
| REQ-WEB-024 | truck marker 定义与每帧更新 | 是（app-map mock）；子像素见 025 |
| REQ-WEB-025 | REQ-BUG-1 子像素定位修复 | 否（缺陷域） |
| REQ-WEB-026 | REQ-BUG-2 客户端 bearing 契约 | 部分（仅换算函数间接；缺陷契约无测试） |
| REQ-WEB-027 | 地图尺寸变化与相机恢复 | 是（app-map） |
| REQ-WEB-030 | 拖拽/旋转停止跟随 | 是（app-map） |
| REQ-WEB-031 | 手势缩放→手动 junction | 是（app-map） |
| REQ-WEB-032 | 长按/右键点选菜单 | 是（app-map） |
| REQ-WEB-033 | 点选菜单动作与 routeToPicked | 是（app-map） |
| REQ-WEB-034 | 地图按钮组 | 是（app-map） |
| REQ-WEB-035 | 面板/按钮折叠持久化 | 是（app-map） |
| REQ-WEB-036 | 全屏切换 | 是（app-ui） |
| REQ-WEB-037 | 编辑模式进入/退出与布局保存 | 是（widgets） |
| REQ-WEB-038 | 自定义抽屉（卡片/预览/高亮） | 是（widgets） |
| REQ-WEB-039 | 拖拽排序与落点 | 是（widgets） |
| REQ-WEB-040 | 编辑模式指针手势（tap/hold/滑动） | 是（widgets） |
| REQ-WEB-041 | 页面级手势拦截 | 是（app-ui） |
| REQ-WEB-042 | 搜索交互 | 是（app-ui） |
| REQ-WEB-043 | 收藏管理 | 是（app-ui） |
| REQ-WEB-044 | 停靠点 marker 与移除菜单 | 是（app-map） |
| REQ-WEB-045 | 建议弹窗与接受/忽略 | 是（app-ui） |
| REQ-WEB-046 | sheet 管理与关闭 | 是（app-ui） |
| REQ-WEB-047 | 长按取消事件全集 | 是（app-map） |
| REQ-WEB-050 | 导航 banner | 是（app-ui） |
| REQ-WEB-051 | junction 触发与自动缩放 | 是（app-map） |
| REQ-WEB-052 | 车道 SVG 与显示规则 | 是（app-pure/map） |
| REQ-WEB-053 | 路线线平滑与 style 重放 | 是（app-map） |
| REQ-WEB-054 | showRoute 状态与停靠点 marker | 是（app-map） |
| REQ-WEB-055 | 行程/交付卡片与进度 | 是（widgets） |
| REQ-WEB-056 | 到达/过站提示 | 是（app-comms） |
| REQ-WEB-057 | 时间/ETA/窗口输入 | 是（app-ui/app-edge） |
| REQ-WEB-058 | 休息计划卡片 | 是（widgets） |
| REQ-WEB-059 | 事件列表 | 是（app-pure/widgets） |
| REQ-WEB-060 | Widget 模型与 52 个目录 | 是（widgets） |
| REQ-WEB-061 | 四区布局与默认布局 | 是（widgets） |
| REQ-WEB-062 | mountLayout 规则 | 是（widgets） |
| REQ-WEB-063 | createWidget/updateWidgets 契约 | 是（widgets） |
| REQ-WEB-064 | 仪表类 widget 数据契约 | 是（widgets/app-pure） |
| REQ-WEB-065 | 卡片类 widget 数据契约 | 是（widgets） |
| REQ-WEB-066 | 普通按钮与车辆控制 widget | 是（widgets） |
| REQ-WEB-067 | 布局持久化与回传 | 是（widgets） |
| REQ-WEB-068 | 警告灯（12 项） | 是（widgets） |
| REQ-WEB-069 | 损坏详情 toast | 是（widgets） |
| REQ-WEB-070 | 图标库与 icon() 回退 | 是（widgets） |
| REQ-WEB-071 | settings schema 与客户端默认值 | 是（间接） |
| REQ-WEB-072 | 设置页框架（7 tab） | 是（app-ui） |
| REQ-WEB-073 | 设置控件类型与保存防抖 | 是（app-ui） |
| REQ-WEB-074 | settings 保存/应用/广播 | 是（app-ui/app-comms） |
| REQ-WEB-075 | 设置页动态数据（mapdlc/voices/test） | 是（app-ui） |
| REQ-WEB-076 | 主题切换（auto/day/night） | 是（app-map/app-ui） |
| REQ-WEB-077 | 单位换算与显示格式 | 是（app-pure） |
| REQ-WEB-078 | 语音（Web Speech） | 是（app-comms） |
| REQ-WEB-079 | 屏幕常亮（wake lock/video） | 是（app-comms） |
| REQ-WEB-080 | 倒车影像辅助 | 是（app-map/app-ui） |
| REQ-WEB-081 | 特殊控制（引擎/收音机/雨刷/车窗） | 是（app-ui） |
| REQ-WEB-082 | 雨刷状态同步 | 是（app-ui） |
| REQ-WEB-090 | WS 连接与重连 | 是（app-comms） |
| REQ-WEB-091 | WS 11 类 payload+未知忽略（12 条契约）消息处理 | 是（app-comms） |
| REQ-WEB-092 | WS 发送消息形状 | 是（app-ui/widgets） |
| REQ-WEB-093 | api() 语义与错误降级 | 是（app-edge/app-comms） |
| REQ-WEB-094 | HTTP 调用清单与启动期请求 | 是（多文件） |
| REQ-WEB-095 | toast 行为 | 是（app-ui） |
| REQ-WEB-096 | 连接徽标与状态文案 | 是（app-ui） |
| REQ-WEB-097 | 启动接线顺序与初始渲染 | 是（smoke/app-*） |
| REQ-WEB-100 | 连接页（connect.html） | 否（HTML 内联脚本不在 P1 覆盖范围） |
| REQ-WEB-101 | setup 页（setup.html） | 否（同上） |
| REQ-WEB-102 | 页面跳转/端口交接 | 否（LAUNCH 域） |
| REQ-WEB-110 | demo 模式整体 | 是（demo） |
| REQ-WEB-120 | 清理候选（死代码/重复） | 部分（WP8 报告） |
| REQ-WEB-121 | 渲染缓存 key 与更新效率契约 | 是（多文件） |
| REQ-WEB-122 | V8 覆盖率观测伪影（非行为） | 是（WP8） |

> 是=WP8 测试直接覆盖；部分=部分/间接；否=P1 无测试（由其它 WP/域或 P2 补）。WP8 的 137 个用例全部映射见 TBW §1。

## 4. 需求条目

> 每条 REQ 固定包含：行为 / 触发与前置 / 输入输出 / 边界与错误 / 平台差异与默认值 / 验收测试映射（P1-WP8 用例；P3 起以 TBD-WEB-xxx 表示计划 Go 测试）/ 依据（原实现行号）。P3 测试 ID 在 P3 阶段固化，不复用编号。

### 4.1 A. 页面与承载

#### REQ-WEB-001 index 文档、视口与 PWA 元数据

- **行为**：dashboard 页面为单页 index.html；head 含 charset=utf-8、viewport（width=device-width, initial-scale=1, viewport-fit=cover, user-scalable=no）、meta theme-color（初始 #07090c）、meta mobile-web-app-capable=yes、meta apple-mobile-web-app-capable=yes、meta google=notranslate、manifest 链接、maplibre 样式与 app.css、title 'ATS Co-Driver'；body 初始 data-theme="night"；html lang=en、translate=no、class=notranslate。
- **触发/前置**：GET / 返回 index.html（SB:2726-2735）。
- **输入/输出**：无输入；DOM 建立上述元数据。
- **边界与错误**：manifest/图标缺失时浏览器仍可运行（仅失去安装提示）；meta theme-color 之后由 autoTheme 动态改写（REQ-WEB-076）。
- **平台差异**：iOS 使用 apple-mobile-web-app-capable 与 black-translucent 行为由浏览器决定；桌面浏览器忽略 PWA 相关 meta。
- **验收**：WP8 smoke.test.ts::smoke::loads widgets.js + app.js（加载真实 index.html）；app-comms::theme cycling…（theme-color meta 改写）。P3：TBD-WEB-001a（head/body 元数据清单）、TBD-WEB-001b（缺 manifest 时的降级不报错）。
- **依据**：IDX:1-14、IDX:15、SB:2726-2735、AJ:832-833。

#### REQ-WEB-002 页面结构、DOM id 契约与脚本加载顺序

- **行为**：body 固定结构：#app 内含 #mapWrap（#map、#navBanner、#searchBox、#zone-quick、#mapButtons、#actionPrompt、#connBadge、#btnPanel）与 #console（#zone-cluster、#zone-side），外加 #zone-dock、#editBar、#drawer、#pointMenu、#stopMenu、#suggestion、#jobSheet、#favSheet、#camSheet、#settingsSheet、#toast；脚本顺序 maplibre → widgets.js → app.js（?demo 时在两者前插 demo.js）。
- **触发/前置**：页面解析完成即执行脚本（脚本位于 body 末尾，无 defer/async）。
- **输入/输出**：widgets.js 顶层定义 ICONS/CTL/TELLTALES/ZONES/W/BTN 与函数，并注册 3 个全局 pointerdown；app.js 顶层查找所有 id 并绑定事件、创建 map/marker、发起 3 个启动请求、调用 connect()。
- **边界/错误**：缺失必需 id 时 app.js 在顶层抛 TypeError（页面白屏）——DOM 契约是硬前置；[data-close]/[data-press] 使用可选查询，缺失不报错。
- **平台差异**：无；经典脚本共享词法作用域（顺序不可变）。
- **验收**：WP8 smoke.test.ts::smoke；helpers/harness.ts 以真实 index.html 建 DOM（所有 app-*/widgets 测试隐含验证）。P3：TBD-WEB-002a（DOM id 清单存在性）、TBD-WEB-002b（脚本顺序/共享作用域）。
- **依据**：IDX:23-159、AJ:1-1261、WJ:1-776。

#### REQ-WEB-003 ?demo 条件加载 demo.js

- **行为**：index.html 中内联脚本在 location.search 匹配 /[?&]demo\b/ 时用 document.write 插入 <script src="demo.js">，因此 demo.js 在 widgets.js/app.js 之前执行并替换 window.fetch 与 window.WebSocket。
- **触发/前置**：URL 含 ?demo 或 &demo 参数（demo 后可再跟 & 参数）。
- **输入/输出**：加载 demo.js；无 demo 参数时不加载、无网络请求。
- **边界/错误**：document.write 只在解析期有效（脚本位于 body 内、同步执行）；参数仅按正则匹配，?demolition 不匹配。
- **平台差异**：无。
- **验收**：WP8 demo.test.ts（9 用例全部依赖该加载方式）；demo::demo mode with the real dashboard。P3：TBD-WEB-003a（demo 参数匹配）、TBD-WEB-003b（无参数不加载）。
- **依据**：IDX:157、DJ:1-131。

#### REQ-WEB-004 静态资源服务契约（服务端侧，web 域依赖）

- **行为**：Co-Driver server 对 web 目录提供静态服务：/ → index.html；/connect → connect.html；其它路径 → APP_DIR/<path>；/maplibre/* → 打包的 maplibre-gl 文件；/sprites[@2x].json|png → 用户地图 sprites 目录；/tiles/{z}/{x}/{y}.pbf → 瓦片（304/204/200+ETag）；MIME 表 html/js/css/json/webmanifest/svg/png；所有静态文件 Cache-Control: no-cache；路径含 '..' → 403；文件缺失 → 404 'not found'；异常 → 500 JSON。
- **触发/前置**：同源 HTTP GET。
- **输入/输出**：字节流 + Content-Type/Cache-Control/ETag。
- **边界与错误**：未知扩展名→application/octet-stream；不存在→404 纯文本；含 .. →403。
- **平台差异**：Windows 大小写不敏感文件系统；路径分隔符由服务端 path.join 处理。
- **验收**：P1 无（WP7 server 域；REQ-UIAPI）。P3：TBD-WEB-004a（路由映射/MIME/404/403）、TBD-WEB-004b（瓦片 304/204/ETag）。
- **依据**：SB:59-66、SB:2406-2427、SB:2489-2511、SB:2718-2735。

#### REQ-WEB-005 PWA manifest 与安装体验

- **行为**：manifest.webmanifest 提供 name 'ATS Co-Driver'、short_name 'Co-Driver'、start_url '/'、display 'fullscreen'、orientation 'any'、background_color '#0b0f14'、theme_color '#0b0f14'、icons [{src:'icon.svg',sizes:'any',type:'image/svg+xml',purpose:'any maskable'}]；页面 head 链接该 manifest；连接页指导用户“Add to Home screen”，安装后以全屏打开。
- **触发/前置**：浏览器支持 PWA 安装（HTTPS 或 localhost；局域网 http 下多数浏览器不提供安装，仅能书签）。
- **输入/输出**：安装后的启动 URL 为 '/'，显示全屏。
- **边界/错误**：manifest 缺失/无效→浏览器忽略安装能力；icon.svg 为矢量，部分平台要求 PNG 时可能无图标。
- **平台差异**：iOS 用 apple-mobile-web-app-capable meta；Android/Chrome 用 manifest；桌面无安装入口。
- **验收**：P1 无（HTML/manifest 不在覆盖范围）。P3：TBD-WEB-005a（manifest 字段清单）、TBD-WEB-005b（head 引用 + display/start_url 语义）。
- **依据**：MAN:1-12、IDX:6-12、CON:39-42。

#### REQ-WEB-006 离线与失败降级

- **行为**：应用无 Service Worker、无离线缓存；页面必须由同源 server 提供。跨网络失败时：启动期 fetch（sprites/cities/favourites）静默失败不阻塞 UI；用户触发的 api() 失败 toast 'Server not reachable'；WS 关闭后每 1500 ms 重连并显示 'Reconnecting to PC…'；setup 页 GET /setup/status 失败时尝试 GET /api/connect，成功则跳转 /connect；连接页轮询失败静默。
- **触发/前置**：网络断开/server 退出/浏览器刷新。
- **输入/输出**：无持久离线数据；重连成功后收到 hello 并恢复状态。
- **边界与错误**：静态资源加载失败（JS/CSS）时页面不可用（无降级）；maplibre 脚本缺失时 app.js 抛错。
- **平台差异**：无。
- **验收**：WP8 app-map::fetch failures leave the dashboard usable；app-comms::reconnects after the socket closes；app-comms::api reports an unreachable server；demo（无网络）。P3：TBD-WEB-006a（启动请求失败不阻塞）、TBD-WEB-006b（WS 重连时序）、TBD-WEB-006c（api 失败 toast）。
- **依据**：AJ:172-186、AJ:277-289、AJ:1186、AJ:1160-1165、SB:2415-2427、SET:68-77、CON:66-86。

#### REQ-WEB-007 语言与本地化

- **行为**：UI 文案全部为英文硬编码；不使用 i18n 框架；不随 navigator.language 改变；html lang=en、translate=no、google notranslate 阻止浏览器翻译。唯一受浏览器 locale 影响的是 money() 的 Number.toLocaleString() 千分位（可能随系统 locale 变化）。
- **触发/前置**：任意页面加载。
- **输入/输出**：固定英文文案（见各 REQ 的字符串）；数字金额按 locale 格式。
- **边界与错误**：非英文系统下文案仍英文；金额格式可能不同（例如 4.820 vs 4,820）——P5 对照需固定 locale 或允许该差异（登记）。
- **平台差异**：浏览器 locale 影响金额分组符与小数点；时间/距离格式由代码固定，不受 locale 影响。
- **验收**：WP8 app-pure::fmtDur / money（断言 $ 与数字存在，不依赖分组符）；P1 无专门 locale 测试。P3：TBD-WEB-007a（固定英文文案抽查）、TBD-WEB-007b（money 在固定 locale 下的输出，或允许分组符差异的规范）。
- **依据**：IDX:1-8、AJ:37、全部 UI 字符串。

#### REQ-WEB-008 浏览器基线与脚本形态

- **行为**：三个页面均无打包/模块系统；web 目录仅包含 html/css/js/图标/manifest；app.js 与 widgets.js 以经典脚本执行，共享全局词法作用域（const/let 顶层绑定对后续脚本可见），app.js 直接引用 widgets.js 的顶层绑定（icon、TELLTALES、CTL、ZONES、createWidget、mountLayout、setEditing、isSpeeding、eventsHtml、fillFavRows 等），widgets.js 运行期引用 app.js 的 settings/route/last/press/api/toast/openSheet/toggleSearch/cycleTheme/toggleFullscreen/fmtSpeed/fmtDist/fmtDur/fmtDurShort/esc/themeIcon/editing/map 等。
- **触发/前置**：两个脚本的加载顺序必须是 widgets.js 先于 app.js。
- **输入/输出**：无；行为契约是作用域/顺序依赖。
- **边界与错误**：顺序颠倒→widgets.js 顶层不立即抛错，但 app.js 依赖的 widgets 定义缺失会抛 ReferenceError；用 ES module 化会破坏共享作用域（P2 接口设计需显式依赖注入）。
- **平台差异**：无（ES2019+ 语法由浏览器直接执行）。
- **验收**：WP8 smoke（两脚本按真实顺序加载）；helpers/harness.ts 以 vm.Script 顺序执行。P3：TBD-WEB-008a（共享作用域契约/依赖清单）。
- **依据**：IDX:156-159、WJ:6、AJ 全文引用。

### 4.2 B. 地图渲染

#### REQ-WEB-010 MapLibre 初始化与交互禁用

- **行为**：页面加载即 new maplibregl.Map({container:'map', style:mapStyle(true), center:[-119.0,35.4], zoom:6, minZoom:3, maxZoom:18, attributionControl:false, dragRotate:true, maxPitch:60})；随后 map.touchZoomRotate.disableRotation() 与 map.touchPitch.disable()；注册 map.on('style.load', applyIconSizes)、map.on('style.load', applyRouteLine)、map.on('zoomend', updateCityLabels)、dragstart/rotatestart/zoomstart/long-press 等事件（REQ-WEB-030..047）。
- **触发/前置**：地图容器存在且 maplibre 全局可用。
- **输入/输出**：地图实例；初始 style 为夜间样式。
- **边界与错误**：maplibre 未加载→TypeError；容器 clientHeight 为 0 时 padding/zoom 计算退化（测试用 mock 高度 600）。
- **平台差异**：触屏设备双指旋转被禁用（避免捏合误触）；桌面右键菜单被应用接管（REQ-WEB-032）。
- **验收**：WP8 smoke（创建 map mock 实例）；app-map::page load data 组、map interaction 组。P3：TBD-WEB-010a（构造参数）、TBD-WEB-010b（两种 disable 调用）。
- **依据**：AJ:253-267、AJ:483-486 等。

#### REQ-WEB-011 地图 style：sources 与 layers 契约

- **行为**：mapStyle(night) 返回 version 8 样式：sprite=location.origin+'/sprites'；sources.game={type:'vector', tiles:[origin+'/tiles/{z}/{x}/{y}.pbf'], minzoom:0, maxzoom:15}；sources.route={type:'geojson', data:{type:'FeatureCollection', features:[]}}；layers 依次为 land(background)、mapAreas(fill, source game/source-layer areas, filter type==mapArea + notSecret, fill-sort-key get zIndex, fill-color areaColor)、prefabs(fill, areas, type==prefab)、roads-case(line, roads, type==road, round cap/join, color roadColor(1), line-gap-width roadWidth, line-width caseWidth)、roads(line, roads, type==road, color roadColor(0), width roadWidth)、ferries(line, roads, type==ferry, color '#6c90ff88', width 1, dash [4,2])、route-casing(line, route, color '#0b3d91', width routeCaseWidth, opacity .9)、route(line, route, color '#3b9cff', width routeWidth, opacity .9)、road-shields(symbol, pois, poiType==road, minzoom 5, icon-image get sprite, icon-size interpolate zoom 5:0.4/10:0.6, icon-padding 1)、company-icons(symbol, pois, poiType==company, minzoom 5, icon-image sprite, icon-size iconSize('company'), icon-padding 0, icon-allow-overlap step zoom 10 false→true)、facility-icons(symbol, pois, poiType==facility, minzoom 4, icon-size iconSize('facility'), icon-padding 0, allow-overlap step zoom 9)。
- **触发/前置**：mapStyle 被地图 ctor、主题切换、mapdata 重建调用。
- **输入/输出**：完整 style JSON（可被 MapLibre 校验）。
- **边界与错误**：secret 道路过滤 ['!=',['get','secret'],true]（未发现道路隐藏）；style 重建后 route 数据需重放（REQ-WEB-053）。
- **平台差异**：无。
- **验收**：WP8 app-pure::mapStyle builds a full style for day and night（层数量/背景色/sprite/tiles 断言）；app-map::reloadMapData…。P3：TBD-WEB-011a（style 结构/层 id/顺序）、TBD-WEB-011b（filters 与 minzoom）。
- **依据**：AJ:193-251、AJ:613-616、AJ:651。

#### REQ-WEB-012 道路/区域/路线 paint 公式

- **行为**：区域填色 areaColor=['match',['get','color'],...9 色,默认第 0 色]；道路颜色 roadColor(i) 按 roadType 取 freeway/divided/local 的两色之一；道路宽度按 §1.2 插值；真实宽用服务器字段 w（地图米，缺省 300）乘 M2PX(z)；casing 另用 exp1.5 曲线；路线 width/casing 按 ROUTE_M=135 与 exp2 曲线，并在 zoom>=10 用 max() 与真实宽取大。
- **触发/前置**：style 构建（每主题/每次重建）。
- **输入/输出**：MapLibre expression 树（数组）。
- **边界与错误**：color 索引超出 0..8 时 match 回退第 0 色；w 缺失→300。
- **平台差异**：无。
- **验收**：WP8 app-pure::mapStyle…（表达式结构断言）。P3：TBD-WEB-012a（表达式树逐项对照）、TBD-WEB-012b（缺字段回退）。
- **依据**：AJ:197-237。

#### REQ-WEB-013 sprite 图标尺寸归一化

- **行为**：启动时 GET /sprites.json 得到 {name:{width,height}}；对每个 sprite 计算公司缩放 c=min(2,max(0.8,sqrt((128 乘 32)/(w 乘 h)))) 与设施缩放 f=min(2.4,max(1,44/max(w,h)))；仅当 |c-1|>0.05 时把 name 与 c 两位小数加入 company 匹配列表，f 同理加入 facility；最终 spriteNorm={company: 列表非空 ? ['match',['get','sprite'],...pairs,1] : 1, facility: 同}；随后调用 applyIconSizes()。applyIconSizes 仅在 spriteNorm 非空且 map.getLayer('company-icons') 存在时，对 company-icons/facility-icons 设置 icon-size=iconSize(kind)（['interpolate',['linear'],['zoom'], ...对于每档 [zoom, norm? ['*',scale,norm]: scale]]，ICON_ZOOM.company=[[5,0.7],[9,1.15],[14,1.8],[16,2.1]]，facility=[[4,0.85],[8,1.2],[12,1.5],[15,1.8]]）。
- **触发/前置**：页面加载；map.style.load 事件再次调用 applyIconSizes。
- **输入/输出**：更新 symbol layer 的 icon-size 布局属性；sprite 尺寸差异被抵消。
- **边界/错误**：GET 失败→catch 静默，spriteNorm 保持 null（直接用原始尺寸）；maps 无该 layer（旧 style）→提前返回；空 sprites→company/facility 均 1。
- **平台差异**：无。
- **验收**：WP8 app-map::standard-sized sprites need no scaling and are applied to the style；misspelled sprites are scaled…；fetch failures…；app-pure::iconSize and applyIconSizes。P3：TBD-WEB-013a（c/f 公式与阈值）、TBD-WEB-013b（match 表达式与 iconSize 插值）、TBD-WEB-013c（失败/缺层降级）。
- **依据**：AJ:163-191。

#### REQ-WEB-014 瓦片与 sprite URL 契约（客户端侧）

- **行为**：地图瓦片请求 /tiles/{z}/{x}/{y}.pbf（minzoom 0、maxzoom 15）；sprite 请求 /sprites.json、/sprites.png、/sprites@2x.json、/sprites@2x.png（由 MapLibre 依 style.sprite 自动发起）；所有 URL 前缀为 location.origin（同源）。
- **触发/前置**：地图渲染/缩放/主题切换/重建；sprite 加载。
- **输入/输出**：HTTP GET；响应见 REQ-WEB-004。
- **边界与错误**：瓦片缺失→服务端 204（客户端空白，不报错）；瓦片 ETag 304→复用缓存；sprite 缺失→图标不显示但地图可用。
- **平台差异**：无。
- **验收**：WP8 app-pure::mapStyle（tiles/sprite 字符串断言）。P3：TBD-WEB-014a（URL 模板）、TBD-WEB-014b（origin 同源）。
- **依据**：AJ:229-232、SB:2489-2511、SB:2720-2725。

#### REQ-WEB-015 城市标签（HTML Marker）

- **行为**：启动时 GET /api/cities（数组 [{name,rank,lngLat}]）；先移除旧 markers，再为每个城市创建 div.cityLabel（rank<=3 追加 ' major'），textContent=name，new maplibregl.Marker({element}).setLngLat(c.lngLat)，存入 cityMarkers（rank 保留）；调用 updateCityLabels()。updateCityLabels 按 map.getZoom() 决定显示：z>=9 全部；z>=7 且 rank<=6；z>=5 且 rank<=3；否则隐藏；用 c.on 记录状态，show && !on → marker.addTo(map)、on=true；!show && on → marker.remove()、on=false；其余不变。zoomend 事件调用 updateCityLabels。
- **触发/前置**：启动、mapdata 重建（reloadMapData 会再次 loadCityLabels）、缩放结束。
- **输入/输出**：地图上的 HTML 标签（无需字体服务、离线可用）。
- **边界与错误**：GET 失败→catch 静默（无标签）；列表空→无标签；marker.addTo/remove 幂等由 on 标志保证。
- **平台差异**：无。
- **验收**：WP8 app-map::city labels show and hide by zoom and rank；app-map::fetch failures leave the dashboard usable；reloadMapData refetches…。P3：TBD-WEB-015a（rank/zoom 阈值矩阵）、TBD-WEB-015b（增删幂等/重复加载清理）。
- **依据**：AJ:275-305。

#### REQ-WEB-016 主题（day/night map style、auto 时钟、meta theme-color）

- **行为**：THEMES=['auto','day','night']；themeIcon() 把 settings.theme（缺省 auto）映射为 icon 名 auto/sun/moon；cycleTheme 在 settings 存在时按顺序循环（auto→day→night→auto）并 saveSettings({theme:next}) + toast（'Theme: automatic (game time)'/'Theme: day'/'Theme: night'）；设置页 theme 段与地图按钮都可改。autoTheme(ch) 在每次 state 时执行：night=true；theme==='day'→false；theme==='auto' 且 ch['game.time'] 为数字→m=time%1440，night = m<360 或 m>=1200；若 night 与 currentNight 相同→直接返回；否则 currentNight=night、document.body.dataset.theme = night?'night':'day'、meta[name=theme-color].content = night?'#06080b':'#dfe4ea'、保存 center/zoom/bearing/pitch、map.setStyle(mapStyle(night))、map.once('style.load', 恢复 jumpTo)。
- **触发/前置**：每次 render(state)；主题按钮/设置变更。
- **输入/输出**：地图样式与 body/元数据切换；相机保持。
- **边界与错误**：settings 为 null→night 保持 true（初始灰暗主题）；无 game.time→auto 不切换（保持上一状态）；settings.theme 非法值→按 auto 处理（themeIcon 回退）；地图 style 重建后 applyIconSizes/applyRouteLine 需重放（REQ-WEB-053）。
- **平台差异**：无（meta theme-color 在移动浏览器影响地址栏颜色）。
- **验收**：WP8 app-map::reloadMapData / theme switching keeps camera and updates meta colour；app-map::map buttons…（theme 按钮循环 + toast）；app-ui::theme cycling with a missing theme value…；app-pure::mapStyle。P3：TBD-WEB-016a（auto 时钟边界 359/360/1199/1200）、TBD-WEB-016b（显式 day/night 忽略时钟）、TBD-WEB-016c（切换时相机保持）、TBD-WEB-016d（meta/body 同步）。
- **依据**：AJ:368-378、AJ:824-837、AJ:981-1090（theme 段）。

#### REQ-WEB-017 mapdata 重建地图数据

- **行为**：收到 WS mapdata 时调用 reloadMapData()：保存 map.getCenter()/getZoom()/getBearing()/getPitch()；map.setStyle(mapStyle(currentNight !== false))；map.once('style.load', () => map.jumpTo({center,zoom,bearing,pitch}))；loadCityLabels()；toast('Map updated for your states')。
- **触发/前置**：服务端 settings.mapDlc 变更后重建瓦片并广播 mapdata（SB:560-610）。
- **输入/输出**：地图 style 重建、城市标签重载、toast；相机保持。
- **边界与错误**：currentNight 为 null（尚未判定）时按 night 重建；setStyle 失败由 MapLibre 处理（无显式 catch）。
- **平台差异**：无。
- **验收**：WP8 app-map::reloadMapData refetches tiles and city labels, keeping the camera；app-comms::handles every message type（mapdata 用例）。P3：TBD-WEB-017a（相机保持）、TBD-WEB-017b（toast/城市标签重载）。
- **依据**：AJ:290-297、AJ:1183。

### 4.3 C. 相机与 truck marker

#### REQ-WEB-020 相机状态模型与速度→缩放

- **行为**：相机状态 cam={fix,prev,vel:[deg/s,deg/s],pos,bearing,zoom,pitch,speed,baseZoom,userOffset,gesture,snap,lastFrame}；speedZoom(v) 在 SPEED_ZOOM 表上线性插值（v<=6 段、6..40 各段），v 小于 0 按 0 插值、v>40 取 40 档（10.5）；route 为 null 时结果减 0.6；有路线时用原值。cam.baseZoom = speedZoom(cam.speed) + cam.userOffset。
- **触发/前置**：camFrame 每帧；camFix 更新 cam.speed。
- **输入/输出**：zoom 数字（MapLibre zoom level，浮点）。
- **边界/错误**：speed 为负→abs 在调用方处理；settings 缺失不影响（不依赖）。
- **平台差异**：无。
- **验收**：WP8 app-pure::geoMetres / bearingOf / speedZoom / angleDiff（表端点与中间值）；app-map::camFrame…。P3：TBD-WEB-020a（插值表逐段）、TBD-WEB-020b（route 修正 -0.6）。
- **依据**：AJ:390-404。

#### REQ-WEB-021 camFix：位置/速度测量与 marker 首帧

- **行为**：camFix(pos,bearing,speed) 在 pos 空时直接返回；否则 now=performance.now()，fix={pos,t:now,bearing}；若 prev 存在且 geoMetres(prev.pos,pos)>=400 → camHist 清空、cam.vel=[0,0]、cam.snap=true（传送/渡轮）；camHist.push(fix)；当 camHist 长度>2 且 now-camHist[1].t>120 ms 时持续 shift 只保留近 120 ms；old=camHist[0]，dt=(now-old.t)/1000；若 dt 在 (0.04,1.5) → 实测 v=(pos-old.pos)/dt（deg/s），cam.vel=0.5 乘 旧值+0.5 乘 实测；若 dt>=1.5 → cam.vel=[0,0]；cam.prev=prev、cam.fix=fix；cam.speed=0.85 乘 旧值+0.15 乘 speed；若 truck 尚未上图（truckOnMap=false）→truckMarker.setLngLat(fix.pos).addTo(map)，truckOnMap=true，cam.snap=true。
- **触发/前置**：收到 pos 消息（约 60 Hz）或 state 回退路径（10 Hz）时调用（REQ-WEB-022 的 1 s 节流在 render 中）。
- **输入/输出**：更新相机内部状态/速度估计；首次把 marker 加到地图。
- **边界/错误**：位置缺失→不更新；时间间隔过短/过长→不更新速度；跳跃>=400 m→视为传送并 snap，避免穿模。
- **平台差异**：无。
- **验收**：WP8 app-map::camFix measures velocity and handles teleports and stale fixes。P3：TBD-WEB-021a（正常 EMA）、TBD-WEB-021b（dt 边界 0.04/1.5）、TBD-WEB-021c（传送重置）、TBD-WEB-021d（首帧 marker/snap）。
- **依据**：AJ:406-429、AJ:1171。

#### REQ-WEB-022 camFrame：预测/平滑/跟随与相机写入

- **行为**：camFrame(now) 每帧（requestAnimationFrame 自循环）：若 cam.fix 为空→仅注册下一帧返回；dt=clamp(0,0.1,(now-cam.lastFrame)/1000)，cam.lastFrame=now；ahead=min(0.35,(now-cam.fix.t)/1000)；target=fix.pos+vel 乘 ahead；k=snap?1:1-exp(-dt 乘 14)；cam.pos = 若已有 pos 且非 snap → 向 target 按 k 插值，否则 target；cam.bearing = snap ? fix.bearing : (bearing+angleDiff(bearing,fix.bearing) 乘 (1-exp(-dt 乘 8))+360)%360；truckMarker.setLngLat(cam.pos).setRotation(cam.bearing)（每帧）；若 !follow 或 cam.gesture → cam.snap=false 并返回（不写 map）；否则：navigating=!!route；cam.baseZoom=speedZoom(cam.speed)+userOffset；zTarget = navigating 且 jx.active 且 jx.target 非空 ? jx.target : cam.baseZoom；cam.zoom==null 或 snap → zTarget，否则按 rate=1.1 乘 dt 与 (zTarget-z) 乘 (1-exp(-dt 乘 2.5)) 逐步逼近；pitchTarget = navigating ? (jx.active?40:48+min(1,speed/30) 乘 12) : 0；cam.pitch 平滑；h=map.getContainer().clientHeight；map.jumpTo({center:cam.pos, zoom:cam.zoom, bearing: headingUp?cam.bearing:0, pitch:cam.pitch, padding:{top: navigating?round(h 乘 0.44):0, bottom:0,left:0,right:0}})；cam.snap=false。
- **触发/前置**：页面加载即启动 rAF 循环；pos 流持续更新 cam.fix。
- **输入/输出**：每帧最多一次 map.jumpTo 与 marker 位置/旋转；地图视觉跟随。
- **边界/错误**：无 fix 时不移动；follow=false（用户拖动后）或手势中不写地图；dt 异常（后台标签页）被 clamp 到 0.1；container 高度 0 时 padding 0。
- **平台差异**：无；后台标签 rAF 暂停（恢复后 dt clamp 避免跳变）。
- **验收**：WP8 app-map::camFrame follows, eases and handles gestures/navigation（snap/插值/bearing/headingUp/padding/pitch/手势/不跟随/大 dt）。P3：TBD-WEB-022a（snap 首帧与插值帧）、TBD-WEB-022b（bearing 平滑与 headingUp=false）、TBD-WEB-022c（junction target 与 pitch）、TBD-WEB-022d（follow/gesture 跳过 map 写入）、TBD-WEB-022e（dt clamp）。
- **依据**：AJ:430-468。

#### REQ-WEB-023 跟随即手势缩放偏移

- **行为**：map 容器（map.getCanvasContainer()）监听：touchstart 且 touches>=2 → cam.gesture=true；touchend 且 touches.length===0 → 清除定时器并 150 ms 后 gestureEnd；wheel → cam.gesture=true，清除定时器并 400 ms 后 gestureEnd。gestureEnd：若 !cam.gesture 返回；cam.gesture=false；若 follow 且 !jx.active → cam.userOffset=clamp(-4,4,map.getZoom()-speedZoom(cam.speed))；cam.zoom=map.getZoom()。followTruck(force)：force 时 cam.snap=true、cam.userOffset=0。btnRecenter 点击：follow=true、按钮 .on、若 last 存在 followTruck(true)。地图 dragstart → stopFollow（若 follow：follow=false、按钮去掉 .on、若 bearing!=0 → map.easeTo({bearing:0,pitch:0,duration:400})）；rotatestart 且 e.originalEvent → stopFollow。
- **触发/前置**：用户触摸/滚轮/拖动/点击复位。
- **输入/输出**：手势结束后保留用户缩放为偏移（±4），复位按钮恢复自动缩放。
- **边界/错误**：单指触摸不进入 gesture；手势中不跟随；jx.active（junction 自动缩放中）不记录 offset。
- **平台差异**：wheel 桌面/触摸板；touch 事件移动端。
- **验收**：WP8 app-map::gestureEnd keeps the user zoom only while following；stopFollow switches to north-up…；map events…。P3：TBD-WEB-023a（gesture 开始/结束定时）、TBD-WEB-023b（offset clamp/条件）、TBD-WEB-023c（stopFollow 的 bearing 归零与 easeTo）。
- **依据**：AJ:269-274、AJ:307-317、AJ:469-486、AJ:335。

#### REQ-WEB-024 truck marker 元素与每帧更新

- **行为**：创建 div，innerHTML 为 SVG（viewBox '0 0 44 44'，圆 r20 fill '#3b9cff33'，箭头 path 'M22 6 L34 36 L22 29 L10 36 Z' fill '#3b9cff' stroke '#fff' stroke-width 2.5）；new maplibregl.Marker({element:truckEl, rotationAlignment:'map', pitchAlignment:'map'})；首次 camFix 时 setLngLat().addTo(map)；camFrame 每帧 setLngLat(cam.pos).setRotation(cam.bearing)（marker 旋转=地图坐标系，配合 map bearing 得到屏幕朝向）。
- **触发/前置**：页面加载创建；首个位置到达后上图。
- **输入/输出**：地图上的 truck marker 位置与旋转。
- **边界与错误**：无位置时不显示；marker 始终不重建（element 复用）。
- **平台差异**：无。
- **验收**：WP8 app-map（mock Marker 记录 setLngLat/setRotation）；P1 无真实 MapLibre 像素断言。P3：TBD-WEB-024a（SVG/构造选项）、TBD-WEB-024b（首帧 addTo + 每帧更新）。
- **依据**：AJ:269-273、AJ:428、AJ:441。

#### REQ-WEB-025 REQ-BUG-1：truck marker 子像素定位（缺陷需求）

- **行为**：truck marker 的 MapLibre Marker 构造必须设置 subpixelPositioning:true（与 element/rotationAlignment/pitchAlignment 同列），使 marker 在 padded 地图中心为半像素时保持 translateY=569.5 等连续值，不出现每帧 1 CSS px 上下跳。
- **触发/前置**：REQ-BUG-1（03-known-defects.md）要求修复原实现缺陷；当前实现未设置该选项（缺陷本体）。
- **输入/输出**：Marker 选项包含 subpixelPositioning:true；P5 回归断言同一相机序列下 translateY 无翻转。
- **边界/错误**：仅在 pitch/bearing 每帧变化且中心落在 x.5 时可见；容器高 790 时无翻转（对照用例）。
- **平台差异**：所有浏览器；设备像素比不同表现为 1 CSS px（3 物理 px）。
- **验收**：P1-WP8 无（mock Marker 不渲染像素）；P5 新增浏览器自动化回归（同 03-known-defects 的复现序列：容器 402x791、padding top=round(0.44h)、pitch 48、bearing 缓转，断言 translateY 唯一值且无翻转）。P3：TBD-WEB-025a（Marker 选项含 subpixelPositioning=true）。
- **依据**：03-known-defects.md §REQ-BUG-1；AJ:270-273；AJ:464。

#### REQ-WEB-026 REQ-BUG-2：heading→bearing 的客户端契约

- **行为**：客户端把地图 bearing 直接用于 map.jumpTo 与 marker rotation。当前 pos 消息的 h 是游戏 heading（格网北，0..1 逆时针自北），客户端换算 (1-h) 乘 360；state 回退路径用 ch['truck.world.placement'].rot[0] 同样换算（bearingOf）。修复要求（REQ-BUG-2 的客户端侧）：服务端在 pos 与 state 中提供**已加子午线收敛角 γ 的真北 bearing**（或提供独立修正字段），客户端两条路径都使用修正后值：pos 消息路径（AJ:1171）与 10 Hz state 回退路径（AJ:685）；不得在客户端各自做投影换算（客户端无 LCC 参数）。修正后 heading-up 与 north-up 模式下箭头均与道路对齐，pitch 60 时视觉偏差消失。
- **触发/前置**：所有位置/状态更新，尤其 heading-up 相机。
- **输入/输出**：pos.h 语义由“游戏 heading”改为“真北 bearing（度/等效 0..1）”；state 回退路径字段同语义（P2 需在 REQ-UIAPI 明确字段名；建议 pos.h 与 state.posBearing 同值）。
- **边界/错误**：无位置→不更新；ETS2 未来地图需同一语义（γ 由服务端按地图投影计算）。
- **平台差异**：与地图（usa/europe）相关，不由浏览器决定。
- **验收**：P1-WP8 无（缺陷域）；P5 用 docs/refactor/evidence/bug2-bearing-samples.json（357 直行样本）断言服务端下发 bearing 与 trueBearing 残差 <1.5 度；浏览器回归：heading-up 下箭头与路线夹角≈0。P3：TBD-WEB-026a（客户端消费字段语义）、TBD-WEB-026b（不重复做投影换算）。
- **依据**：03-known-defects.md §REQ-BUG-2；AJ:378-383、AJ:685、AJ:1171。

#### REQ-WEB-027 地图尺寸变化与相机恢复

- **行为**：以下情况调用 map.resize()（setTimeout 0 延迟到布局完成）：btnPanel 切换面板后；mountLayout 之后；addWidgetTo/endDrag 之后；setEditing(on) 之后。恢复相机：reloadMapData 与 autoTheme 在 setStyle 前保存 center/zoom/bearing/pitch，style.load 后 jumpTo 还原。
- **触发/前置**：布局/尺寸变化（面板、widget 增删、编辑模式、主题切换、地图数据重建）。
- **输入/输出**：MapLibre canvas 尺寸与相机中心保持。
- **边界与错误**：resize 在布局未完成时过早调用会得到旧尺寸，故用 setTimeout 0。
- **平台差异**：无。
- **验收**：WP8 app-map（map.resize 计数断言）；widgets::adds widgets…（map.resize 延迟调用）。P3：TBD-WEB-027a（resize 调用时机集合）。
- **依据**：AJ:329、AJ:593、AJ:661、AJ:726、WJ:544、WJ:594、WJ:661、WJ:727。

### 4.4 D. 地图交互

#### REQ-WEB-030 拖拽/旋转停止跟随

- **行为**：用户地图拖动（dragstart）或双指旋转（rotatestart 且 e.originalEvent 存在）时停止跟随：若 follow 已 false 则无操作；否则 follow=false、btnRecenter 去掉 .on、若 map.getBearing()!==0 → map.easeTo({bearing:0,pitch:0,duration:400})（切北朝上以便浏览）。
- **触发/前置**：用户拖动/旋转地图。
- **输入/输出**：follow 状态与相机朝向；btnRecenter 视觉状态。
- **边界与错误**：程序性 rotatestart（无 originalEvent）不停止跟随；已是北朝上时不 easeTo。
- **平台差异**：触屏/鼠标。
- **验收**：WP8 app-map::stopFollow…；app-map::map events…。P3：TBD-WEB-030a（条件矩阵）。
- **依据**：AJ:307-315。

#### REQ-WEB-031 手势缩放→手动 junction 覆盖

- **行为**：zoomstart 且 e.originalEvent 存在且（jx.active 或 jx.target != null）时：jx.manual=jx.step；jx.active=false；jx.target=null（司机在 junction view 中捏合缩放→本次 maneuver 不再自动缩放，直到下一个 maneuver 重置 manual）。
- **触发/前置**：junction 自动缩放激活时用户手势缩放。
- **输入/输出**：jx 状态更新；后续 camFrame 不再用 junction target。
- **边界与错误**：无 originalEvent 的程序性 zoom 不改状态；nextIndex 变化时 updateJunction 会把 manual 重置为 -1。
- **平台差异**：无。
- **验收**：WP8 app-map::map events…（zoomstart manual）、app-map::manual zoom…。P3：TBD-WEB-031a（条件/字段矩阵）。
- **依据**：AJ:316-317、AJ:126。

#### REQ-WEB-032 地图长按/右键点选菜单

- **行为**：地图事件：
  - touchstart：若 originalEvent.touches 长度>1 → cancelLongPress 并返回；否则记 pressStart=e.point、lngLat=[e.lngLat.lng,lat]，清定时器，setTimeout 500 ms → pressStart=null、menuOpenedAt=Date.now()、vibrate 30、openPointMenu(lngLat,'Selected point')。
  - mousedown：originalEvent.button===0 时同上。
  - touchmove/mousemove：若 pressStart 存在且 hypot(dx,dy)>10 → cancelLongPress。
  - touchend/touchcancel/mouseup/dragstart/zoomstart/rotatestart → cancelLongPress。
  - contextmenu：e.preventDefault()、cancelLongPress、menuOpenedAt=Date.now()、openPointMenu([lng.lat], 'Selected point')。
  - click：若 pointMenu 可见且 Date.now()-menuOpenedAt>600 → 隐藏 pointMenu（普通点击关闭，长按释放产生的 click 不关）。
- **触发/前置**：用户在地图上长按（触屏/鼠标）或右键。
- **输入/输出**：打开点选菜单（REQ-WEB-033）；振动。
- **边界与错误**：多指捏合取消；移动>10 px 取消；长按后释放不会立即关闭菜单。
- **平台差异**：触屏长按与桌面右键等价；macOS 右键交由 contextmenu 事件。
- **验收**：WP8 app-map::long press / movement / tap on the map。P3：TBD-WEB-032a（时间/位移阈值）、TBD-WEB-032b（各取消事件）、TBD-WEB-032c（click 关闭防抖）。
- **依据**：AJ:488-513。

#### REQ-WEB-033 点选菜单动作与 routeToPicked

- **行为**：openPointMenu(lngLat,name,kind)：picked={lngLat,name,kind}；#pointTitle=name；#pmNavigate 文案 = route ? '＋ Add as stop' : 'Navigate here'；#pmReplace.hidden = !route；显示 #pointMenu；隐藏 #suggestion 与 #stopMenu。pmCancel → 隐藏。pmNavigate → routeToPicked('add')；pmReplace → routeToPicked('replace')。routeToPicked(mode)：隐藏点选菜单；若 picked 空→返回；toast(mode==='replace' ? 'Calculating new route…' : route ? 'Adding stop…' : 'Calculating route…')；POST /api/route {lngLat, name: picked.name==='Selected point' ? 'Map point' : picked.name, kind, mode}；若 r.error → toast(r.error)。pmFavourite 见 REQ-WEB-043。
- **触发/前置**：点选菜单按钮。
- **输入/输出**：POST /api/route；服务端广播 route（WS）后地图更新。
- **边界与错误**：picked 空（菜单被程序打开）→ 无请求；接口错误（无道路）→ toast 服务端文案。
- **平台差异**：无。
- **验收**：WP8 app-map::tap on the map with a running route…；routeToPicked posts the point…；app-edge::add button, navigate and replace handlers。P3：TBD-WEB-033a（文案/可见性）、TBD-WEB-033b（请求体与 mode）、TBD-WEB-033c（错误 toast）。
- **依据**：AJ:514-533、AJ:524。

#### REQ-WEB-034 地图按钮组

- **行为**：启动时设置 7 个地图按钮的 innerHTML 图标与 onclick：
  - btnRecenter：follow=true、加 .on、若有 last → followTruck(true)（初始加 .on）。
  - btnOrient：headingUp 取反并 store.set('headingUp')，按钮文案 headingUp?'N':'↑'（初始按 store 值），若变为 false → map.easeTo({bearing:0})。
  - btnSearch：toggleSearch()。
  - btnTheme：cycleTheme()。
  - btnEdit：setEditing(!editing)。
  - btnSettings：openSheet('settingsSheet')。
  - btnFold：切换 #mapButtons.folded 并 store.set('mapButtonsFolded')；初始从 store 读取。
  - btnPanel：切换 body.panelHidden 并 store.set('panelHidden')，随后 setTimeout(map.resize,0)；初始从 store 读取。
- **触发/前置**：用户点击；首屏初始化。
- **输入/输出**：状态/持久化/地图或 sheet 行为。
- **边界与错误**：btnRecenter 无 last（尚未收到 state）→ 只回 on 状态；btnTheme 在 settings 为 null 时无操作（cycleTheme 提前返回）。
- **平台差异**：无。
- **验收**：WP8 app-map::map buttons fold, panel, recenter, orient and theme；stored device settings shape the first screen；app-comms::theme cycling…。P3：TBD-WEB-034a（按钮初始图标/文案）、TBD-WEB-034b（各点击效果与持久化）。
- **依据**：AJ:318-353。

#### REQ-WEB-035 面板/按钮折叠持久化

- **行为**：见 REQ-WEB-034 的 btnFold/btnPanel；两状态分别持久化到 localStorage（dl.mapButtonsFolded、dl.panelHidden，JSON 布尔）；首屏读取；私有模式 localStorage 抛错时 store 静默回退默认值。
- **触发/前置**：首次加载/点击。
- **输入/输出**：localStorage 写入；DOM class。
- **边界与错误**：存储异常 → 默认展开且不崩溃。
- **平台差异**：无。
- **验收**：WP8 app-map::stored device settings shape the first screen；app-comms::loads when localStorage throws on read / survives…write。P3：TBD-WEB-035a（读写/回退）。
- **依据**：AJ:5-8、AJ:320-330。

#### REQ-WEB-036 全屏切换

- **行为**：toggleFullscreen()：若 document.fullscreenElement 存在 → document.exitFullscreen()；否则 document.documentElement.requestFullscreen?.()（可选调用，不支持则无操作）。
- **触发/前置**：设置页 Display → Full screen 按钮（setFull）或 BTN 'btn:full'。
- **输入/输出**：浏览器全屏状态。
- **边界与错误**：无 Fullscreen API 的浏览器（iOS Safari 部分版本）静默无操作；需要用户手势（点击）触发，否则浏览器拒绝（Promise reject 未 catch，但仅在异步 Unhandled 中，不影响 UI）。
- **平台差异**：iOS 可能不支持元素全屏。
- **验收**：WP8 app-ui::fullscreen enter and exit。P3：TBD-WEB-036a（两分支/可选调用）。
- **依据**：AJ:358-360、AJ:1141。

#### REQ-WEB-037 编辑（Customize）模式

- **行为**：setEditing(on)：editing=on；body.classList.toggle('editing',on)；#editBar.hidden=!on；on 时 closeSheets() 并 refreshDrawer()；off 时 #drawer.hidden=true 并 saveLayout()；最后 setTimeout(map.resize,0)。进入编辑：地图按钮 btnEdit、设置页 Customize 按钮（隐藏 settingsSheet 后 setEditing(true)）、非编辑态下设置页 setCustomize；退出：Done 按钮 editDone 或 btnEdit。编辑态下：widget 点击不触发 tap；点击 .wx 删除 widget 并 refreshDrawer；只在允许区域显示可放置高亮。
- **触发/前置**：用户进入/退出定制。
- **输入/输出**：body.editing、工具栏、抽屉、布局保存。
- **边界与错误**：editing 时 applySettings 不重建布局；editing 时 resize 事件不 mountLayout；saveLayout 在 settings 为 null 时不可达（只有布局已挂载才可能进入编辑）。
- **平台差异**：触屏 pointer 事件与鼠标一致。
- **验收**：WP8 widgets::edit mode saves the layout and rebuilds the drawer；app-map::map buttons…（btnEdit）；app-ui::settings…（setCustomize）。P3：TBD-WEB-037a（进入/退出副作用集合）、TBD-WEB-037b（编辑态点击语义）。
- **依据**：WJ:586-594、WJ:546-558、AJ:340-342、AJ:1140。

#### REQ-WEB-038 自定义抽屉（Drawer）

- **行为**：refreshDrawer()（仅 editing 时）：placeDrawer() 设置 CSS 变量 --dockH = (zone-dock offsetHeight ?? 80)+'px'；计算 used=当前 DOM 布局中的 id 集合；按 ALL_WIDGETS() 生成分组（组顺序 ['Instruments','Navigation','Stops','Delivery','Car controls','Camera','Display']，空组省略）；每组渲染标题与卡片 .wcard[data-add=id]（含 used 标记 'on screen'、zonesOf(d)=ZONE_PREF 顺序过滤后的按钮 [data-to=zone] '＋ Dock/Side panel/Instruments/Map'、live 预览 .wprev）；drawerPick 高亮 .pick；对每张卡片创建真实 widget 预览（createWidget），加 class inPreview/in-zone，若 last 存在调用 update（异常忽略），requestAnimationFrame 中按容器尺寸计算 transform scale(min(1,(box.clientWidth-8)/w,(box.clientHeight-8)/h).toFixed(3))；最后 markZones(drawerPick ? widgetDef(drawerPick) : null)。
- **触发/前置**：进入编辑模式、addWidgetTo/endDrag 后、点击 Add 按钮、pick 变化。
- **输入/输出**：抽屉 DOM 与实时预览。
- **边界与错误**：editing=false 时直接返回（不更新）；无 last 时预览不填数据；widget 预览 update 抛错被 catch；zone-dock 缺失→--dockH 80。
- **平台差异**：无。
- **验收**：WP8 widgets::edit mode saves…（cards>50/used 标记/预览帧）；adds widgets…（markZones）；remaining defensive branches::previews survive…。P3：TBD-WEB-038a（分组/卡片/used/按钮）、TBD-WEB-038b（预览缩放与异常容忍）、TBD-WEB-038c（无 editing 早退）。
- **依据**：WJ:606-645。

#### REQ-WEB-039 拖拽排序与落点

- **行为**：beginDrag(e,id,srcEl)：def=widgetDef(id)，无则返回；rect=(srcEl 或 e.target).getBoundingClientRect()；ghost=srcEl?srcEl.cloneNode(true):createWidget(id,def.zones[0])，加 .dragGhost，宽度=rect.width；无 srcEl 时 ghost 背景 var(--tile)；append 到 body；offX/offY = srcEl ? e.clientX-rect.left / e.clientY-rect.top : 30/30；ph=srcEl 或 createWidget；加 .placeholder；drag={...origin: srcEl?{parent,next}:null, placed:!!srcEl, drawerWasOpen:!drawer.hidden}；隐藏 drawer；对四 zone 加 accept（允许）/deny（不允许）；调用 moveDrag(e)；window 上注册 pointermove=moveDrag、pointerup/pointercancel=endDrag（once）。moveDrag：无 drag 返回；更新 ghost left/top；elementFromPoint 命中后 closest('.zone')；无 zone 或 zone 不在 def.zones → 直接返回（ghost 继续跟随，placeholder 留原位）；否则若 placeholder 不属于该 zone 且其原 zone 名不同 → 重新 createWidget(placeholder)；按 vertical=(zone==='quick') 决定排序规则：quick 用 clientY < 中线；其它用 clientY<top 或（<=bottom 且 clientX<水平中线）选 before 元素；若 placeholder 父节点或 nextSibling 不同 → zone.insertBefore(ph,before??null)；placed=true。endDrag：无 drag 返回；移除 pointermove；ghost.remove()；若 placeholder 不在 zone 内：origin 存在→origin.parent.insertBefore(ph,origin.next)（放回原位）；ph.classList.remove('placeholder')；移除四 zone accept/deny；若 last 存在 updateWidgets(last)；refreshDrawer()；若 drag.drawerWasOpen → drawer.hidden=false；setTimeout(map.resize,0)；drag=null。
- **触发/前置**：编辑模式下拖动已有 widget 或从抽屉拖卡片。
- **输入/输出**：zone DOM 顺序与布局；抽屉状态恢复。
- **边界与错误**：未知 id→无操作；落点不在 zone→回原位/丢弃（新 widget）；moveDrag 无命中→placeholder 留在最后合法位置。
- **平台差异**：pointer 事件（鼠标/触屏统一）。
- **验收**：WP8 widgets::drag moves widgets between zones and restores dropped ones；drag branches…；edit mode saves…（抽屉重开）。P3：TBD-WEB-039a（ghost/placeholder/origin/placed）、TBD-WEB-039b（命中与排序规则 quick/横向）、TBD-WEB-039c（endDrag 恢复/丢弃/重开抽屉/resize）。
- **依据**：WJ:664-728。

#### REQ-WEB-040 编辑模式指针手势（widget 拖动/✕ 删除/卡片 tap/hold/滑动）

- **行为**：document 上捕获阶段 pointerdown 监听（仅 editing 且无进行中的 drag）：若 target.closest('.wx') → 返回；若 drawerPick 非空且 target 不在 #drawer 且 closest('.zone.accept') → preventDefault 并 addWidgetTo(drawerPick, zone)；若 target.closest('.zone > .w') → preventDefault 并 beginDrag(e, widgetId, widgetEl)；若 target.closest('.wcard[data-add]')：若 closest('[data-to]') → preventDefault 并 addWidgetTo(id, zone)；否则记录 x0/y0 与 last 事件，设置 350 ms 定时器：cleanup()、卡片 .lifted（300 ms 后移除）、vibrate 30、drawerPick=null、holdDrag=true、beginDrag(last,id,null)；同时监听 window pointermove（记录 last；移动>8 px → cleanup），pointerup（计算 moved；cleanup；moved 则返回；否则 drawerPick = drawerPick===id ? null : id；更新所有卡片 .pick 类；markZones(drawerPick?widgetDef:null)），pointercancel → cleanup；cleanup 清除 hold 定时器并移除三个监听。另有 window touchmove：若 drag && holdDrag → preventDefault（拖动卡片时禁止列表滚动）；window pointerup（捕获）→ holdDrag=false。非编辑态指针事件全部忽略。
- **触发/前置**：编辑模式下的指针操作。
- **输入/输出**：拖动/添加/选择卡片。
- **边界与错误**：移动>8 px 视为滚动（不选卡片、不拖）；按住 350 ms 后拖动；点击 ✕ 不启动拖动。
- **平台差异**：pointer 事件统一鼠标/触屏；touchmove 需 passive:false 才能 preventDefault。
- **验收**：WP8 widgets::pointer handling in customize mode…；drawer card taps pick and unpick…；closing a drag reopens the drawer…；a pointercancel clears…；pointer up early return…。P3：TBD-WEB-040a（zone accept 添加）、TBD-WEB-040b（卡片 tap/hold/滑动阈值）、TBD-WEB-040c（✕/非编辑忽略）、TBD-WEB-040d（touchmove 阻止滚动）。
- **依据**：WJ:730-776。

#### REQ-WEB-041 页面级手势拦截（类 App 行为）

- **行为**：document 监听：contextmenu → 若 target 不是表单元素（input/textarea/select/[contenteditable]）则 preventDefault；selectstart 同规则；dragstart → 若非表单且 target 不在 .maplibregl-canvas-container 内则 preventDefault；gesturestart → preventDefault；touchmove（passive:false）→ 若 touches.length>1 且 target 不在 #map 内则 preventDefault（禁止整页捏合缩放，地图内允许）。isField(el)=!!el?.closest?.('input, textarea, select, [contenteditable]')。
- **触发/前置**：任意页面交互。
- **输入/输出**：浏览器默认手势被抑制；文本框保留选择/右键。
- **边界与错误**：target 可能是 text node?（事件 target 为 Element）；closest 缺失时安全（?.）；iframe/跨域不涉及。
- **平台差异**：移动端长按菜单/双指缩放；桌面右键菜单/文本选择。
- **验收**：WP8 app-ui::document-level gestures are blocked outside form fields。P3：TBD-WEB-041a（表单/地图例外）、TBD-WEB-041b（多指 touchmove 条件）。
- **依据**：AJ:1192-1200。

#### REQ-WEB-042 搜索

- **行为**：input 事件（#searchInput）：清 250 ms 防抖定时器，定时后取 q=value；若 q.trim().length<2 → 隐藏 #searchResults 并返回；否则 GET /api/search?q=encodeURIComponent(q)；清空结果容器；对返回数组（null 视为空）每项创建 div：innerHTML = kind 图标（city→🏙、company→🏭、favourite→★、其它→•）+ ' ' + esc(name) + '<small>' + esc(detail ?? '') + '</small>'；div.onclick = 隐藏结果、清空 input、toggleSearch(false)、stopFollow()、map.flyTo({center:r.lngLat, zoom:13})、openPointMenu(r.lngLat, name + (detail? ', '+detail : ''))；追加 div；最后 #searchResults.hidden = 结果数为 0。toggleSearch(show)：show 空则取反当前；hidden = !show；显示时 focus 输入框，否则隐藏结果并 blur。btnSearch 点击 toggleSearch()。
- **触发/前置**：用户输入/点击搜索按钮。
- **输入/输出**：结果列表与地图飞行动作。
- **边界与错误**：<2 字符不发请求；api 失败（网络）由 api() toast；空数组隐藏列表；q 中特殊字符经 encodeURIComponent 与 esc 转义防注入。
- **平台差异**：mobile 键盘；focus/blur 语义一致。
- **验收**：WP8 app-ui::debounces, renders result kinds and moves the map；toggleSearch…；app-comms::search result without detail…。P3：TBD-WEB-042a（防抖/长度阈值）、TBD-WEB-042b（结果 HTML/转义/图标）、TBD-WEB-042c（点击后的地图/菜单/跟随状态）、TBD-WEB-042d（toggleSearch 状态）。
- **依据**：AJ:587-607、AJ:331、AJ:338、AJ:355-359。

#### REQ-WEB-043 收藏管理

- **行为**：启动时 GET /api/favourites → renderFavourites(list)。renderFavourites(list)：favourites=list??[]；更新所有已挂载 favs widget 的 .favRows（fillFavRows：空→muted 提示 'Long-press the map → "Add to favourites"'，否则前 5 条 favRow(f,false)）；#favList：空→class='muted'、文案 'No favourites yet. Long-press anywhere on the map → "Add to favourites".'；否则清空并逐条 favRow(f,true)。favRow(f,withDelete)：div 含 '<span>★ ' + esc(f.name)+'</span>'；Go 按钮（class primary）：点击 stopPropagation；editing→返回；隐藏 favSheet；route 存在→openPointMenu(f.lngLat,f.name,'favourite')；否则 toast('Calculating route…') 并 POST /api/route {lngLat,name,kind:'favourite'}，r.error→toast；withDelete 时追加 ✕ 按钮：点击 DELETE /api/favourites/:id 并用返回值 renderFavourites。pmFavourite（点选菜单）：隐藏菜单；picked 空→返回；prompt('Name for this favourite', picked.name==='Selected point' ? '' : picked.name)；用户取消（null）→返回；否则 POST /api/favourites {name,lngLat}，用返回值 renderFavourites，toast('Saved to favourites')。btn:favs 按钮打开 favSheet。
- **触发/前置**：收藏按钮/点选菜单/收藏列表操作。
- **输入/输出**：收藏列表与 POST/DELETE 调用。
- **边界与错误**：空名（prompt 返回空字符串）→不保存；服务端错误→toast；编辑模式 Go 无效；route 存在时 Go 只打开点选菜单不直接导航。
- **平台差异**：prompt/confirm 原生对话框（移动端样式不同）。
- **验收**：WP8 app-ui::favourites rows…；favourite save dialog；app-comms::prompt with a picked name…。P3：TBD-WEB-043a（空态/列表渲染/esc）、TBD-WEB-043b（Go 的 3 种分支）、TBD-WEB-043c（删除/保存请求与错误）。
- **依据**：AJ:578-585、AJ:912-951、AJ:1259、WJ:443-447。

#### REQ-WEB-044 停靠点 marker 与移除菜单

- **行为**：showRoute(route) 时 renderStopMarkers(route)：先移除所有旧 marker；对 route.stops（缺省 []）逐个创建 div.stopPin，class 'stopPin k-<kind>' + (final?' final':'')；innerHTML='<div class="pinBody"><span>' + (final ? icon(kind==='job'?'box':'flag') : n) + '</span></div>'；onHold(el, hold=()=>openStopMenu(s), tap=()=>toast(final? 'Destination: '+name : 'Stop '+n+': '+name+', hold to remove'))；new maplibregl.Marker({element,anchor:'bottom'}).setLngLat(s.lngLat).addTo(map)。openStopMenu(s)：stopPicked=s；隐藏 pointMenu；#stopTitle = final ? (kind==='job' ? 'Job: '+name : 'Destination: '+name) : 'Stop '+n+': '+name；#smRemove 文案 = kind==='job' ? 'Stop guiding to the job' : final ? 'Remove destination' : 'Remove stop '+n；显示 stopMenu。smRemove：隐藏菜单；stopPicked 空→返回；DELETE /api/route/stop/encodeURIComponent(id)；r.error→toast，否则 toast(kind==='job'?'Job route off':'Removed, route recalculated')。smCancel → 隐藏。onHold(el,hold,tap)：pointerdown（stopPropagation、fired=false、start=[clientX,clientY]、500 ms 后 fired=true/start=null/vibrate 30/hold()）、pointermove（start 存在且>10 px → 清定时器、start=null）、pointerup（stopPropagation、清定时器；start 存在且 !fired → tap?.()；start=null）、pointercancel（清定时器/start=null）、mousedown/touchstart/click/dblclick 全部 stopPropagation、contextmenu（preventDefault+stopPropagation+清定时器+hold()）。
- **触发/前置**：route 消息/hello 带来路线；用户在地图上操作 pin。
- **输入/输出**：地图 marker；菜单；DELETE 请求。
- **边界与错误**：route 为空→清空 markers；hold 后点击不会再触发 tap；移动/取消不触发。
- **平台差异**：触屏长按/鼠标按住/右键均可。
- **验收**：WP8 app-map::stop markers get pins/flags and hold/tap behaviour；app-comms::stop markers and menus for a final non-job stop；app-edge::tapping the final stop marker…。P3：TBD-WEB-044a（marker 内容/顺序/清除）、TBD-WEB-044b（hold/tap/移动/取消/右键）、TBD-WEB-044c（三种菜单文案与删除请求）。
- **依据**：AJ:535-585。

#### REQ-WEB-045 建议弹窗

- **行为**：showSuggestion(s)：hidden=!s；s 空→隐藏并返回；隐藏 pointMenu；#sugReason = 前缀（fuel→'⛽ '、rest→'🅿 '、service→'🔧 '，其它 ''）+ s.reason；#sugStop = s.stop.name；extras = s.stop.facilities.map(映射 gas_ico→fuel、parking_ico→parking、service_ico→repair、garage_large_ico→garage).filter(Boolean).join(' · ')；detour = s.stop.detour != null && route ? (detour<90 ? 'on your way' : '+'+fmtDur(detour)+' detour') : null；#sugInfo = [detour ?? (fmtDist(distance)+' · '+fmtDur(duration)), extras].filter(Boolean).join(' · ')；#sugGo = route?'＋ Add to route':'Go there'；allowance = kind==='rest' ? restAllowance(last?.timing) : ''；detail=[stop.detail, allowance].filter(Boolean).join(' · ')；#sugDetail.hidden=!detail；textContent=detail；vibrate [200,100,200]。sugGo 点击：隐藏弹窗并 POST /api/suggestion/accept；sugLater：隐藏并 POST /api/suggestion/dismiss。
- **触发/前置**：WS suggestion 消息（含 hello.suggestion）。
- **输入/输出**：弹窗内容；accept/dismiss 请求。
- **边界与错误**：null 建议→隐藏（服务端 dismiss 广播 suggestion:null 也走此路径）；facilities 未知值忽略；无 detour 时显示距离/时长。
- **平台差异**：无。
- **验收**：WP8 app-ui::renders fuel/rest/service suggestions with detours；app-edge::rest suggestions also work when a state exists；app-comms::handles every message type（suggestion）。P3：TBD-WEB-045a（字段映射/前缀/设施）、TBD-WEB-045b（detour 3 分支）、TBD-WEB-045c（accept/dismiss 请求）。
- **依据**：AJ:953-973。

#### REQ-WEB-046 sheet 管理

- **行为**：openSheet(id)：先 closeSheets()；若 id==='settingsSheet' → renderSettings()；$(id).hidden=false。closeSheets()：对 ['jobSheet','favSheet','camSheet','settingsSheet','pointMenu','stopMenu'] 全部 hidden=true。document 中所有 [data-close] 元素 onclick：$(dataset.close).hidden=true。
- **触发/前置**：按钮/地图事件。
- **输入/输出**：同一时间最多一个 sheet（pointMenu/stopMenu 也参与互斥）。
- **边界与错误**：未知 id → 不渲染但 $(id) 为 null 会抛错（内部调用只用已知 id）；[data-close] 目标不存在→抛错（DOM 契约保证存在）。
- **平台差异**：无。
- **验收**：WP8 app-ui::settings sheet opens from the button and close buttons close sheets；sheet 打开互斥由各用例覆盖。P3：TBD-WEB-046a（openSheet 先关闭全部/settings 渲染）、TBD-WEB-046b（data-close 关闭）。
- **依据**：AJ:353、AJ:361-366。

#### REQ-WEB-047 地图长按取消事件全集

- **行为**：地图监听 touchend/touchcancel/mouseup/dragstart/zoomstart/rotatestart 全部调用 cancelLongPress()（清 pressTimer、pressStart=null）；同时 zoomstart 的 junction 处理见 REQ-WEB-031、dragstart/rotatestart 的 stopFollow 见 REQ-WEB-030（同一事件多处理器并存）。
- **触发/前置**：长按过程中任意结束/移动/缩放事件。
- **输入/输出**：取消未触发的长按。
- **边界与错误**：cancel 幂等；clearTimeout(0) 安全。
- **平台差异**：无。
- **验收**：WP8 app-map::long press / movement / tap on the map；map events…。P3：TBD-WEB-047a（取消事件集合）。
- **依据**：AJ:505-513。

### 4.5 E. 导航显示

#### REQ-WEB-050 导航 banner

- **行为**：render(s) 中若 route 且 s.nav：#navBanner.hidden=false；class 'off' = !!s.nav.offRoute；#navArrow.textContent = offRoute ? '⟲' : dirArrow(Number(n.direction))（n=s.nav.next??{}）；#navDist = offRoute ? 'Recalculating…' : fmtDist(s.nav.toNext)；#navWhat = offRoute ? 'You left the route' : [dirText(Number(n.direction), n.exit), n.banner].filter(Boolean).join(' · ')。若 route 或 nav 缺失：不修改 banner（但 showRoute(null) 会隐藏）。
- **触发/前置**：每次 state 渲染。
- **输入/输出**：banner 文字/箭头/样式。
- **边界与错误**：next 缺失→方向 undefined→'↑'/'Continue'；banner 空→只显示方向文本；offRoute→特殊样式（CSS .off）。
- **平台差异**：无。
- **验收**：WP8 app-ui::renders connection…（banner/offRoute）、navigates with "then" text…。P3：TBD-WEB-050a（正常/offRoute/缺 next）、TBD-WEB-050b（文案组合）。
- **依据**：AJ:687-695。

#### REQ-WEB-051 junction view 触发与自动缩放

- **行为**：updateJunction(s)（仅在 route 且 s.nav 时由 render 调用）：nav=s.nav；speed=abs(s.ch?.['truck.speed']??0)；cfg=settings?.junction ?? {autoZoom:true,leadSec:15,lanes:true,vibrate:true}；info = (!nav || nav.offRoute) ? null : junctionInfo(nav)；secs = nav ? nav.toNext / max(speed,4) : Infinity；lead = (cfg.leadSec ?? 15) 乘 (info.busy?1.4:1)；approaching = !!info && (secs<=lead || nav.toNext<=80)。若 nav.nextIndex!==jx.step → jx.step=nextIndex、jx.manual=-1。jx.active = approaching && cfg.autoZoom && jx.manual!==jx.step；若 !jx.active → jx.target=null。若 jx.active 且有 s.lngLat 且 nav.next.lngLat：d=max(geoMetres(s.lngLat,nav.next.lngLat),6)；h=map.getContainer().clientHeight；lat=s.lngLat[1] 乘 PI/180；z=log2((GEO_MPP_Z0 乘 cos(lat))/(d/(h 乘 0.6)))；jx.target=min(max(z,cam.baseZoom+0.4),cam.baseZoom+1.3,16.5)。Banner：#navBanner class near=(approaching && secs>6)、now=(approaching && secs<=6)；#navProgressBar.style.width = approaching ? round(min(1,max(0,1-secs/lead))乘100)+'%' : '0'。振动：info && cfg.vibrate && secs<=7 && speed>3 && jx.buzzed!==jx.step → jx.buzzed=jx.step、navigator.vibrate?.([80,60,80])。renderLanes(nav?.next, cfg.lanes && !nav?.offRoute && (approaching || nav?.toNext<1500))。navThen：after=nav?.after；then = after && (nav.next?.distance ?? Infinity)<500 ? Number(after.direction) : null；#navThen.hidden = then==null || then===0 || !!nav?.offRoute；若 then!=null → #navThenArrow.textContent=dirArrow(then)。
- **触发/前置**：有路线时的每次 state。
- **输入/输出**：自动缩放目标、banner 状态、进度条、车道、then、振动。
- **边界与错误**：无 next→junctionInfo 返回 null（direction -2/-4 起始/渡轮也返回 null）；offRoute→不缩放；manual（用户缩放）→本次不缩放；无位置/无 next.lngLat→不计算 target；speed=0 时 secs=toNext/4；d 最小 6 m 防止除零；target 被 16.5 与 baseZoom+1.3 夹紧。
- **平台差异**：navigator.vibrate 在桌面/不支持设备为可选调用（静默）。
- **验收**：WP8 app-map::junction view 组 4 用例（触发/不触发/振动/手动与车道）；app-pure::junctionInfo…/laneSvg…。P3：TBD-WEB-051a（info/approaching/lead/busy）、TBD-WEB-051b（target 公式与夹紧）、TBD-WEB-051c（banner/进度/振动）、TBD-WEB-051d（manual/nextIndex 重置）、TBD-WEB-051e（then 规则）。
- **依据**：AJ:92-154、AJ:680-682。

#### REQ-WEB-052 车道 SVG 与显示规则

- **行为**：branchPath(b)：a=BRANCH_ANGLE[b] ?? 0；U-turn（|a|===180）：a<0 → {d:'M20 38 V17 A6 6 0 0 0 8 17 V26', end:[8,28], dir:[0,1]}，a>0 → {d:'M12 38 V17 A6 6 0 0 1 24 17 V26', end:[24,28], dir:[0,1]}；否则 r=a 乘 PI/180、u=[sin r,-cos r]、len=abs(a)>=135?11:abs(a)===90?11:15、end=[16+u0 乘 len, 22+u1 乘 len]、d='M16 38 V22 L' + end0.toFixed(1)+' '+end1.toFixed(1)。laneSvg(branches,active)：order=[...new Set(branches)].sort((a,b)=>(a===active)-(b===active))（非 active 先画，active 最后）；每个 branch 生成 path（d、stroke=active?'#fff':'#ffffff55'、stroke-width 3.5）与箭头 polygon（fill 同色），polygon 三个顶点：[tip=end+dir 乘 3]、[end - dir 乘 4 + n 乘 5]、[end - dir 乘 4 - n 乘 5]（n=[-dir1,dir0]），所有坐标 toFixed(1)。renderLanes(n,show)：lanes=n?.lanes；el=$('laneStrip')；若 !show || !lanes || lanes.length<2 || lanes.every(l=>l.active!=null && Number(n.direction)===0) → hidden=true、dataset.key='' 并返回；key=JSON.stringify(lanes)；若 el.dataset.key!==key → 设置 key 并 innerHTML=lanes.map(l => '<div class="lane '+(l.active!=null?'use':'')+'">'+laneSvg(l.branches,l.active)+'</div>').join('')；hidden=false。
- **触发/前置**：每次 state 的 junction 处理。
- **输入/输出**：banner 底部车道条 DOM；相同 junction 不重建（缓存 key）。
- **边界与错误**：branches 为空/重复由 Set 去重；未知 branch→0 度直行；active 不在 branches 时全部为暗色。
- **平台差异**：SVG 在全部目标浏览器可用。
- **验收**：WP8 app-pure::branch paths for every branch type；laneSvg / renderLanes handle all hide/show branches；app-map::manual zoom and lane banner rules。P3：TBD-WEB-052a（branchPath 全角度）、TBD-WEB-052b（排序/颜色/箭头几何）、TBD-WEB-052c（隐藏条件矩阵）、TBD-WEB-052d（key 缓存）。
- **依据**：AJ:52-90。

#### REQ-WEB-053 路线线绘制与平滑

- **行为**：applyRouteLine()：src=map.getSource('route')；若 src 存在 → src.setData(route ? {type:'Feature', geometry:{type:'LineString', coordinates:smoothRouteLine(route.line)}} : {type:'FeatureCollection', features:[]})。smoothRouteLine(line)：若 !line || line.length<3 → 原样返回；lat0=line[0][1] 乘 PI/180，kx=cos(lat0) 乘 111320，ky=110540；keep=Uint8Array(len)，首尾置 1；栈 [[0,len-1]]；循环：取 [a,b]，ax/ay/bx/by 用 kx/ky 换算，dx=bx-ax、dy=by-ay、len=hypot(dx,dy)||1；在 (a,b) 内找距线最远点 d>ROUTE_SMOOTH_M(90) 的 i（严格大于），有则 keep[i]=1 并把 [a,i]、[i,b] 入栈。pts=按 keep 过滤；Chaikin 角点圆滑两次：每次 out=[p0]，对每对 (p,q) push [0.75p+0.25q]、[0.25p+0.75q]，最后 push 末点；仅当 pts.length>2 时执行。map.on('style.load', applyRouteLine)（style 重建后重放）。
- **触发/前置**：route 变化（showRoute）、style 重建（主题/mapdata）。
- **输入/输出**：地图 route source 的 GeoJSON；显示线比导航精确线更平滑。
- **边界与错误**：line 缺失/短→原样；相邻重复点→len 0 用 1；退化（首尾相同）不崩溃；坐标过滤用地图米阈值 90 m。
- **平台差异**：无。
- **验收**：WP8 app-map::smoothRouteLine simplifies and rounds the line；applyRouteLine updates the route source；route line smoothing handles duplicate points；survives a line that ends where it starts。P3：TBD-WEB-053a（DP 阈值/栈过程）、TBD-WEB-053b（Chaikin 两次/短路）、TBD-WEB-053c（空 route/setData）。
- **依据**：AJ:609-651、AJ:681-682。

#### REQ-WEB-054 showRoute 状态与停靠点 marker

- **行为**：showRoute(r)：route=r；body.classList.toggle('navigating', !!r)；applyRouteLine()；renderStopMarkers(r)；若 !r → #navBanner.hidden=true；若 last 存在→updateWidgets(last)；若 follow→followTruck(true)（snap 相机）。
- **触发/前置**：WS hello/route 消息；点选导航请求后服务端广播 route。
- **输入/输出**：地图线、marker、body 状态、卡片更新、相机 snap。
- **边界与错误**：null 路线→清空线/marker、隐藏 banner、移除 navigating；重复调用幂等（marker 重建）。
- **平台差异**：无。
- **验收**：WP8 app-map::showRoute toggles the navigating class, markers and banner；app-comms hello/route 用例。P3：TBD-WEB-054a（r 为空/非空副作用）、TBD-WEB-054b（follow/updateWidgets 条件）。
- **依据**：AJ:653-661、AJ:1176-1178。

#### REQ-WEB-055 行程/交付卡片与进度（客户端显示契约）

- **行为**：见 REQ-WEB-064/065 的 trip/delivery widget 数据契约；此处定义服务端字段到显示的语义：trip 卡片在 route 存在时显示最终目的地/中间停靠点数/ETA/剩余距离/到达时刻/进度；delivery 卡片随 timing 显示状态（none/early/late/ok/overdue）、时间轴（window band、deadline、ETA marker、沿途 stops 刻度）、到达/窗口/截止三个数字、时间去向（drive/stops/lights）、货损。所有进度条宽度来自 0..1 的 value 乘 100 保留 1 位小数；时间轴位置 pct(m)=clamp(0,100,m/span 乘 100).toFixed(1)%，span=max(dueIn, eta??0, 1) 乘 1.08。
- **触发/前置**：每次 state。
- **输入/输出**：卡片文字/条宽/class。
- **边界与错误**：缺 job→空态；缺 timing→无路线状态；ETA 缺失→'–'；cargoDamage 缺失→隐藏货损行；plan 缺失→隐藏时间去向。
- **平台差异**：无。
- **验收**：WP8 widgets::trip card…；delivery card…；trip and delivery cards tolerate sparse data；app-ui::renderJob fills every timing variant。P3：TBD-WEB-055a（状态矩阵）、TBD-WEB-055b（时间轴公式/夹紧）、TBD-WEB-055c（进度条/货损等级）。
- **依据**：WJ:259-432。

#### REQ-WEB-056 到达/过站提示

- **行为**：WS arrived：toast((m.stop ? 'Stop reached: ' : 'Arrived: ') + m.name)；navigator.vibrate?.([300,100,300])。
- **触发/前置**：服务端检测到过站/到达（REQ-NAV-039）。
- **输入/输出**：toast 文案与振动。
- **边界与错误**：name 缺失→'undefined' 追加（服务端保证有值）；vibrate 可选。
- **平台差异**：振动仅移动设备。
- **验收**：WP8 app-comms::handles every message type（arrived 两分支）。P3：TBD-WEB-056a（stop true/false 文案）。
- **依据**：AJ:1181、SB:2219-2258。

#### REQ-WEB-057 时间/ETA/交付窗口输入

- **行为**：时间格式见 §1.1。job 卡片（以及 delivery 卡片）使用 timing 字段：jobEarliest = earliest!=null ? destTime(t,earliest,true) + (earliestGuessed?' (guess: 5 h window)':'') : 'not set'；jobDue=destTime(t,due,true)；jobLeft=dueIn>=0 ? fmtDur(dueIn 乘 60) : 'Overdue'（<0 时 class bad）；jobEta=eta!=null ? destTime(t,now+eta,true)+' (in '+fmtDur(eta 乘 60)+')'+(etaSource==='game'?' · game GPS':'') : 'Set the route to see it'；jobSpare：early!=null → label 'Too early by'、值 fmtDurShort(early 乘 60)、class bad；否则 fmtSpare(spare) 且 label spare<0?'Late by':'Spare time'。btnSetEarliest：无 lastTiming→toast('No active job')；cur=earliest!=null ? fmtClock(earliest+destShift(t)).slice(4) : ''；prompt（含目的地时区缩写若存在）；null→取消；trim 非空且不匹配 HH:MM 正则（两位小时冒号/点两位分钟）→ toast('Use HH:MM, e.g. 16:06')；匹配→dueLocal=due+destShift；local=floor(dueLocal/1440) 乘 1440 + H 乘 60 + M；若 local>dueLocal 则减 1440；earliest=local-destShift；空字符串→earliest=null；PUT /api/job/earliest {earliest}；r.error→toast 否则 toast(earliest==null?'Window start cleared':'Window start saved')。
- **触发/前置**：jobSheet 的 Set 按钮；delivery 卡片的窗口单元点击（仅 !editing 且 last.job 存在，转调 btnSetEarliest.click()）。
- **输入/输出**：PUT 请求与 toast；卡片时间文字。
- **边界与错误**：无 job→toast；prompt 取消→无请求；非法格式→toast；早期时间在截止前一日（local>dueLocal 减 1440）；时区偏移参与换算（游戏时钟→目的地本地）。
- **平台差异**：prompt 为原生对话框。
- **验收**：WP8 app-ui::"arrive not before" dialog parses times and clears them；renderJob fills every timing variant；app-edge::"arrive not before" with no current value；app-comms::prompt with a picked name…（时区缩写分支）。P3：TBD-WEB-057a（各 timing 字段显示/class）、TBD-WEB-057b（HH:MM 解析与跨日规则）、TBD-WEB-057c（清空/取消/错误）。
- **依据**：AJ:754-822、AJ:773-792、WJ:334-336、WJ:363-409。

#### REQ-WEB-058 休息计划卡片

- **行为**：restplan widget：p=s.restPlan；tog empty=!p、required=(p.type==='required')；无 p→b=''、span='No rest stop needed on this route'；否则 verb={required:'Rest at',spare:'Optional rest at',wait:'Wait at'}[type] ?? 'Stop at'；b=verb+' '+p.name+' · in '+fmtDur(p.etaMin 乘 60)；span=p.detail。
- **触发/前置**：service restPlan 字段（SB:1440-1485）。
- **输入/输出**：卡片文字/class。
- **边界与错误**：未知 type→'Stop at'；etaMin 缺失→fmtDur(undefined)='–'；detail 缺失→空 span。
- **平台差异**：无。
- **验收**：WP8 widgets::other cards and gauges render their data（restplan 4 分支）。P3：TBD-WEB-058a（4 型 + 空态）。
- **依据**：WJ:304-316。

#### REQ-WEB-059 事件列表

- **行为**：events widget：key=JSON.stringify(s.events||[])；若 el.dataset.k===key → 直接返回（不重建）；否则设置 key，innerHTML=eventsHtml(s.events) || 'Nothing yet'。eventsHtml(events)：names 映射 job.delivered/car_job.delivered→'Delivered'、job.cancelled/car_job.cancelled→'Job cancelled'、player.fined→'Fined'、player.tollgate.paid→'Toll paid'、player.use.ferry→'Ferry'、player.use.train→'Train'；对 events.slice().reverse() 每条：a=e.attr||{}；amount=a.revenue ?? a['fine.amount'] ?? a['pay.amount']；生成 div：esc(names[e.id]||e.id) + (amount!=null?' · '+money(amount):'') + (a['fine.offence']?' · '+esc(a['fine.offence']):'')。
- **触发/前置**：每次 state。
- **输入/输出**：最近事件（服务端只发最近 5 条；客户端再反转→最新在上）。
- **边界与错误**：events 空/缺失→'Nothing yet'；未知 id→显示原始 id；attr 缺失→无金额/offence；金额 0 显示。
- **平台差异**：无。
- **验收**：WP8 app-pure::eventsHtml renders event names and money；widgets::events list handles sparse entries。P3：TBD-WEB-059a（名称/金额/offence/未知）、TBD-WEB-059b（反转顺序与 key 缓存）。
- **依据**：WJ:433-442、WJ:575-582。

### 4.6 F. Widget 体系

#### REQ-WEB-060 Widget 模型与 52 个目录

- **行为**：widget 以 id 标识：普通 gauge/card 用短 id（speed/revs/fuel/rest/damage/clock/limit/telltales/trip/restplan/delivery/events/favs/camera 共 14），普通按钮用 'btn:<name>'（10 个：stop:fuel、stop:rest、stop:service、btn:favs、btn:search、btn:endroute、btn:job、btn:camera、btn:theme、btn:full），车辆控制用 'ctl:<mix>'（28 个：engine/engineelect/light/hblight/lblinker/rblinker/flasher4way/wipers/parkingbrake/cruiectrl/cruiectrlinc/cruiectrldec/horn/beacon/cabinlight/parking_cams/cam1/cam2/camcycle/radiotoggle/radioprev/radionext/radiodown/radioup/lwinopen/rwinopen/showmirrors/screenshot）。widgetDef(id) 返回定义：name、group、icon、zones（允许放置的区域数组）、cls(zone)（class 字符串）、html(zone)（初始 innerHTML）、init?(el)、tap?(el)、update?(el,s)。ALL_WIDGETS()=[...Object.keys(W),...Object.keys(BTN),...Object.keys(CTL).map(m=>'ctl:'+m)]（共 52）。未知 id→null（createWidget 不创建）。
- **触发/前置**：布局挂载、抽屉、测试/外部定位。
- **输入/输出**：定义对象/节点。
- **边界与错误**：widgetDef 对未知 id 返回 null；ALL_WIDGETS 顺序固定（W→BTN→CTL）。
- **平台差异**：无。
- **验收**：WP8 widgets::creates every widget and renders its html（52 个全部创建、未知 id、ctl:unknown）。P3：TBD-WEB-060a（id 全集/顺序/数量）、TBD-WEB-060b（widgetDef 三类解析）。
- **依据**：WJ:143-505。

#### REQ-WEB-061 四区布局与默认布局

- **行为**：ZONES=['quick','cluster','side','dock']；每个 widget 定义 zones 决定可放置区；BTN_ZONES=['dock','quick','side']、GAUGE_ZONES=['cluster','side','quick']、CARD_ZONES=['side']。layoutKey() 依据 screen 短边>=600 判 tablet，innerWidth>innerHeight 判 landscape，得到 'tablet-landscape' 等 4 种键。currentLayout()：settings.layouts[layoutKey()] 存在且任一 zone 数组非空则用之，否则 defaultLayout()。defaultLayout()：quick=['stop:fuel','stop:rest','stop:service','btn:favs']；cluster=['speed','revs','fuel','telltales']；side=['delivery','trip','restplan']；dock=(settings.buttons 非空 ? settings.buttons : 12 个缺省 mix).filter(m=>CTL[m]).map(m=>'ctl:'+m)；缺省 12 项见 REQ-UIAPI §2.2。
- **触发/前置**：mountLayout/布局保存。
- **输入/输出**：当前布局对象。
- **边界与错误**：settings 为 null→defaultLayout 的 dock 用缺省 buttons；未知 button mix 被过滤；layouts 存在但全空数组→回退默认。
- **平台差异**：手机/平板与横竖屏各一套布局（4 键）。
- **验收**：WP8 widgets::layout keys follow screen size and orientation；default layout filters unknown buttons and currentLayout prefers saved layouts。P3：TBD-WEB-061a（layoutKey 4 组合）、TBD-WEB-061b（defaultLayout 过滤/缺省）、TBD-WEB-061c（currentLayout 优先级）。
- **依据**：WJ:116-120、WJ:507-527。

#### REQ-WEB-062 mountLayout 规则

- **行为**：mountLayout()：settings 空→返回；mountedKey=layoutKey()；L=currentLayout()；body.classList.toggle('hideOffTelltales', !!settings.telltalesHideOff)；对每个 zone：zone.dataset.label=ZONE_LABEL[zone]；zone.innerHTML=''；对 L[zone]||[] 中每个 id：def=widgetDef(id)；若 def 存在且 def.zones.includes(zone) 且 zone 中尚无 data-id 相同节点 → appendChild(createWidget(id,zone))（重复保护）；若 last 存在→updateWidgets(last)；若 map 存在→setTimeout(map.resize,0)。
- **触发/前置**：applySettings、首次有 settings、resize 且 layoutKey 变化（非编辑态）。
- **输入/输出**：四区 DOM 重建、telltales class、map resize。
- **边界与错误**：settings 空→无操作；zone 缺失（布局对象缺某 zone）→该区保持空；ids 非法/zone 不允许→跳过；重复 mount 幂等。
- **平台差异**：无。
- **验收**：WP8 widgets::mounting uses the saved layout, skips duplicates and resizes on orientation change；mountLayout tolerates a zone missing from the saved layout；app-ui::settings applied…。P3：TBD-WEB-062a（清空/标签/过滤/重复保护）、TBD-WEB-062b（resize/更新/hideOffTelltales）。
- **依据**：WJ:528-545。

#### REQ-WEB-063 createWidget 与 updateWidgets 契约

- **行为**：createWidget(id,zone)：def=widgetDef(id)（调用方保证非 null）；div.className='w '+def.cls(zone)；dataset.id=id；innerHTML=def.html(zone)+'<span class="wx" title="Remove">✕</span>'；调用 def.init?.(el)；绑定 click（冒泡）：若 editing → 若 e.target.closest('.wx') 则 el.remove() 并 refreshDrawer()，否则无操作；非 editing→def.tap?.(el)；返回 el。updateWidgets(s)：遍历 document.querySelectorAll('.zone > .w')；跳过 .placeholder；try widgetDef(el.dataset.id)?.update?.(el,s) catch(e)→console.warn('widget',el.dataset.id,e)（单个 widget 失败不影响其它）。
- **触发/前置**：mountLayout/addWidgetTo/抽屉预览/showRoute/render/endDrag 等。
- **输入/输出**：widget DOM；update 修改内容/class。
- **边界与错误**：update 抛错被隔离（其余 widget 继续）；未知 id 节点 update 无操作；placeholder 跳过。
- **平台差异**：无。
- **验收**：WP8 widgets::creates every widget…；failing widget updates are contained。P3：TBD-WEB-063a（构造 html/✕/init）、TBD-WEB-063b（click 的 editing/tap 分支）、TBD-WEB-063c（update 错误隔离/placeholder）。
- **依据**：WJ:546-564。

#### REQ-WEB-064 仪表类 widget 数据契约（speed/revs/fuel/rest/damage/clock/limit/telltales）

- **行为**：每个 widget 的 update 读取 state 并更新 DOM（HTML 结构见 WJ:143-256）：
  - speed：v=fmtSpeed(ch['truck.speed']??0)，max=imperial?90:150；.big=有 speed 显示 v 否则 '–'；.unit=speedUnit()；.val strokeDashoffset=arcDash(SPEEDO_LEN,v/max)+'px'；限速 lim=ch['truck.navigation.speed.limit']：有→.lim 设 x1/y1/x2/y2=arcPoint(68,64,47/61,f) 且 visibility=visible，无→hidden；cc=ch['truck.cruise_control']??0：>0→.cc='CC '+fmtSpeed(cc)，否则 ''；class over=isSpeeding(ch)。
  - revs：rpm=ch['truck.engine.rpm']??0，max=s.truck?.['rpm.limit']||6500；gear：null→'–'、<0→'R'、0→'N'、否则数字；.rpm=(rpm/1000).toFixed(1)+'k rpm'；.val dash=arcDash(REV_LEN,min(1,rpm/max))；class redline=f>0.86；rev=g!=null&&g<0。
  - fuel：range=ch['truck.fuel.range']；b=range!=null?fmtDist(range 乘 1000):fp!=null?round(fp)+'%':'–'；sub=range&&fp?round(fp)+'%':''；segs[i] on=(fp!=null&&fp>i 乘 10+2)；class low=fp!=null&&settings&&fp<=settings.fuel.thresholdPct；crit=fp!=null&&fp<=10。
  - rest：r=ch['rest.stop']；ok=typeof r==='number'&&r>=0；b=ok?fmtDurShort(r 乘 60):'–'；segs[i].on=ok&&r/660>i/10；low=ok&&settings&&r<=settings.rest.thresholdMin；crit=ok&&r<=30。
  - damage：d=s.damage；b=d?round(d.max)+'%':'–'；sub=d?(d.max<1?'no damage':d.worst):''；segs[i].on=d&&d.max>i 乘 10+0.5；th=settings?.damage?.thresholdPct??10；low=d&&d.max>=th；crit=d&&d.max>=th 乘 3；el.title=d?parts 逐项 'k v%' join ' · ':''。
  - clock：t=hereTime(s,ch['game.time'])；span=t.slice(0,3)；b=t.slice(4)||'–'。
  - limit：lim=ch['truck.navigation.speed.limit']；b=lim?fmtSpeed(lim):'–'；.limitSign.round=!imperial()；class none=!lim；over=isSpeeding(ch)。
  - telltales：见 REQ-WEB-068。
- **触发/前置**：每次 updateWidgets（10 Hz state）。
- **输入/输出**：DOM 文字/宽度/class/title。
- **边界与错误**：所有 ch 字段缺失→默认值（speed '–'、rpm 0、gear '–'、fuel '–'、rest '–'、damage 空）；settings 缺失时部分 class 不设置；d.parts 缺失时 damage.update 抛错被 updateWidgets 隔离。
- **平台差异**：无。
- **验收**：WP8 widgets::updates every widget from live state variants（上述全部分支）；remaining defensive branches::updates widgets when telemetry channels are missing；app-pure::fmtSpeed/fmtDist…。P3：TBD-WEB-064a..h（逐 widget 字段/边界/class）。
- **依据**：WJ:143-256、WJ:559-582。

#### REQ-WEB-065 卡片类 widget 数据契约（trip/restplan/delivery/events/favs/camera）

- **行为**：
  - trip（Route & ETA）：on=!!(route && s.nav)；tog empty=!route；.end.hidden=!route；.tojob.hidden=!!route||!s.job；无 route→.kind='No route'、.eta/.dist/.arr=''、tripStops 清空、.tripDest='Long-press the map to set a destination'、.progLine.hidden=true；有 route→stops=route.stops||[]、mid=stops.filter(!final)、own=stops.some(kind!=='job')；.end 文案=own&&route.hasJob?'Clear stops':'End'；finalKind 映射 job→'Delivery'、fuel→'Fuel stop'、rest→'Rest stop'、favourite→'Favourite'、其它→'Destination'；.kind=mid.length ? mid.length+' stop(s) → '+finalKind : finalKind；若 mid 的 id+n 序列变化→重建 tripStops（stopChip 含序号与名字）；.tripDest=(mid.length?'⚑ ':'')+route.destination.name；progLine.hidden=!(on&&s.nav.progress!=null)，显示时 i.width=(progress 乘 100).toFixed(1)+'%'、.pct=floor(progress 乘 100)+'%'；若 !on 返回；.eta=fmtDur(s.nav.eta)、.dist=fmtDist(s.nav.remaining)、.arr=有 game.time ? '· arr '+hereTime(s,now+eta/60).slice(4)+(s.clockTz?' '+abbr:'') : ''。init 绑定 .end（非 editing→DELETE /api/route）与 .tojob（非 editing→POST /api/route/job 并 error toast）。
  - restplan：见 REQ-WEB-058。
  - delivery：见 REQ-WEB-055；update 细节见 WJ:338-432（状态/时间轴/三数/why/货损/进度），init 绑定 .winCell → 非 editing 且 last.job 存在时 $('btnSetEarliest').click()；tap→openSheet('jobSheet')。
  - events：见 REQ-WEB-059。
  - favs：init(el) 调用 fillFavRows(el.querySelector('.favRows'))（REQ-WEB-043）。
  - camera：html 含提示文字；tap→openSheet('camSheet')。
- **触发/前置**：每次 updateWidgets；卡片 init 在创建时绑定。
- **输入/输出**：卡片 DOM；点击行为。
- **边界与错误**：job/nav/plan 缺失→各自空态；路由 stops 缺失→[]；重复 update 用 key 缓存避免重建（tripStops/delivery ticks/events）。
- **平台差异**：无。
- **验收**：WP8 widgets::trip card…；delivery card…；other cards and gauges…；trip and delivery cards tolerate sparse data。P3：TBD-WEB-065a..f（逐卡片字段/边界/缓存键）。
- **依据**：WJ:258-452。

#### REQ-WEB-066 普通按钮（BTN）与车辆控制（CTL）widget

- **行为**：BTN 定义见 WJ:456-467：stop:fuel / stop:rest / stop:service 点击分别 toast（'Looking for fuel…' / 'Looking for a rest area…' / 'Looking for a mechanic…'）并 POST /api/suggest {kind}，error→toast；btn:favs→openSheet('favSheet')；btn:search→toggleSearch()；btn:endroute 仅在 route 存在时 DELETE /api/route（on=()=>!!route 控制 LED/class on）；btn:job→openSheet('jobSheet')；btn:camera→openSheet('camSheet')；btn:theme→cycleTheme()（update 时若 themeIcon 变化则替换 svg）；btn:full→toggleFullscreen()。BTN widget 的 html 为 led span + icon + label span；tap 调 run()；update 仅在定义 on 或 btn:theme 时存在。CTL 定义见 WJ:67-96：每项含 icon、label、可选 on(ch)、color、blink；html 为 led span（无 on 且非车窗时 hidden）+ icon + label span（special label 优先），wipers 额外 3 个 levels 子元素；tap：若有 SPECIAL_CONTROLS[mix] → run()，否则 press(mix)；随后更新 label；update：c.on 存在→tog .on；wipers→levels 项 on=wiperLevel>i；lwinopen/rwinopen→.on=winOpen.l/r；special→更新 label。颜色 c-amber/c-blue/c-red 与 blink 由 class 提供。
- **触发/前置**：用户点击；每次 state update。
- **输入/输出**：HTTP/WS 动作、sheet、LED/文案。
- **边界与错误**：api 错误→toast；编辑模式下不触发 tap（REQ-WEB-063）；ws 未连接时 press 只振动不发送；未定义 on 的按钮 LED 隐藏。
- **平台差异**：无。
- **验收**：WP8 widgets::runs every stop/navigation/delivery button；taps every car control and updates their LEDs。P3：TBD-WEB-066a（BTN 10 个动作）、TBD-WEB-066b（CTL on/LED/special/wipers/windows/radio）。
- **依据**：WJ:62-96、WJ:454-503、AJ:847-911。

#### REQ-WEB-067 布局持久化与回传

- **行为**：saveLayout()：L=layoutFromDom()（对四 zone 取直接子元素中 class 含 .w 且非 .placeholder 的 dataset.id 数组）；settings.layouts={...(settings.layouts||{}), [layoutKey()]:L}；PUT /api/settings {layouts:{[layoutKey()]:L}}；then(s→若 s 存在 settings=s)。layoutFromDom 遍历 ZONES。setEditing(false)/btnEdit 退出时调用；设置页 Reset（editReset）在 confirm 后删除 settings.layouts[layoutKey()] 并按 defaultLayout 重建各 zone（clear + createWidget），若 last 存在 updateWidgets，再 refreshDrawer。
- **触发/前置**：退出编辑模式；Reset 按钮。
- **输入/输出**：settings.layouts 服务端持久化；当前 DOM 与 settings 同步。
- **边界与错误**：editing 以外的 saveLayout 调用不可达（仅 setEditing false）；api 返回值 null→不替换 settings；同时服务端广播 settings 给其它客户端（SB:2568）。
- **平台差异**：布局按设备类型/方向分开（4 键）→ 不同设备互不影响。
- **验收**：WP8 widgets::edit mode saves the layout…；saveLayout falls back when no layouts…；adds widgets…（Reset）。P3：TBD-WEB-067a（layoutFromDom 过滤）、TBD-WEB-067b（PUT body/回写）、TBD-WEB-067c（Reset/defaults）。
- **依据**：WJ:595-605、AJ:344-352、SB:2564-2570。

#### REQ-WEB-068 警告灯（telltales）

- **行为**：TELLTALES 固定 12 项（顺序即显示顺序）：left（左转向，green，blink，on=ch.lblinker && !hazard）、lowbeam（Low beam，green，on=beam.low）、highbeam（High beam，blue，on=beam.high）、hazard（Hazards，red，blink，on=hazard.warning）、park（Parking brake，red，on=brake.parking）、cruise（Cruise control，green，on=(cruise_control??0)>0）、wipers（Wipers，green，on=ch.wipers）、beacon（Beacon，amber，on=light.beacon）、fuel（Low fuel，amber，on=fuel.warning）、damage（Damage (needs repair)，amber，on=(s?.damage?.max??0)>=(settings?.damage?.thresholdPct??10)）、engine（Engine off，red，on=electric.enabled && !engine.enabled）、right（右转向，green，blink，on=rblinker && !hazard）。html：settings?.telltales ?? 全部 id 过滤后按顺序生成 tt span（color/blink/data-tt/title 内嵌 icon）。update：对容器内每个 .tt 查 TELLTALES 对应项并 tog(n,'on',t?.on(ch,s))。容器 class：cluster→'telltales'、side→'telltales card'、dock 也允许。body.hideOffTelltales 时 CSS 隐藏未点亮的灯。
- **触发/前置**：每次 state update；settings.telltales 变更→重建 widget。
- **输入/输出**：灯亮/灭/闪烁 class。
- **边界与错误**：settings.telltales=null→全部；过滤后为空→无灯；未知 id 被过滤；damage 依赖 s 与 settings 阈值；hazard 时左右转向灯不亮（危险灯优先）。
- **平台差异**：无。
- **验收**：WP8 widgets（telltales 全 12 项/create 两种 settings 过滤/update on 与 hazard）；app-pure（isSpeeding 间接）。P3：TBD-WEB-068a（顺序/颜色/blink/html 过滤）、TBD-WEB-068b（12 个 on 条件矩阵）、TBD-WEB-068c（damage 阈值/hazard 互斥）。
- **依据**：WJ:98-112、WJ:246-255、CSS:167。

#### REQ-WEB-069 损坏详情 toast

- **行为**：damage widget 的 tap → toggleDamageDetail()：d=last?.damage；toast(d ? 'Damage, '+parts 逐项 'k v%' join ' · ' : 'No damage data from the game yet')。
- **触发/前置**：点击 Vehicle damage gauge。
- **输入/输出**：toast 文案（各部件百分比）。
- **边界与错误**：无 last/damage→提示无数据；parts 缺失→Object.entries(undefined) 抛错（防御缺口，见 REQ-WEB-120）。
- **平台差异**：无。
- **验收**：WP8 widgets::other cards…（damage tap 两分支）。P3：TBD-WEB-069a（有/无数据文案）。
- **依据**：WJ:214、WJ:565-570。

#### REQ-WEB-070 图标库与 icon() 回退

- **行为**：ICONS 为 48 个 24×24 线性图标的 SVG 片段映射（power/battery/lowbeam/highbeam/left/right/hazard/wipers/park/cruise/cruisePlus/cruiseMinus/horn/beacon/bulb/camera/video/radio/windowL/windowR/mirror/shot/fuel/bed/star/search/box/clock/flag/route/list/sliders/widgets/locate/full/sun/moon/auto/speedo/gearbox/sign/lights/wrench/volUp/volDown/prev/next/dot，见 WJ:10-59）；icon(n) 返回 svg 元素字符串（class="i" viewBox="0 0 24 24"），内容为 ICONS[n] 或回退 ICONS.dot；未知图标名回退 dot。
- **触发/前置**：所有 widget html、地图按钮/主题图标、action prompt 图标、停车 marker 等。
- **输入/输出**：SVG 字符串（插入 innerHTML）。
- **边界与错误**：未知名→dot；ICONS 不含外部资源（离线可用）。
- **平台差异**：无。
- **验收**：WP8 widgets::creates every widget…（icon('nope') 回退 dot）。P3：TBD-WEB-070a（图标集合/回退）。
- **依据**：WJ:8-60。

### 4.7 G. 设置 / 主题 / 单位 / 语音 / 常亮 / 车辆控制

#### REQ-WEB-071 settings schema 与客户端默认值

- **行为**：settings 对象由服务端 GET /api/settings、WS hello/settings 提供（**schema/默认值权威=REQ-UIAPI §2.2**；本文件 §2.6 仅列客户端采集/使用点）；客户端在 settings 为 null 时全部读取点必须使用缺省值（renderSettings 直接返回；isSpeeding 不启用；imperial()=true；themeIcon 缺省 auto；keepAwake 视为开启；autoTheme 保持 night；junction/camera/unit 等均使用代码内缺省）。settings 只整对象替换（applySettings），不存在局部合并（服务端负责 mergeDeep 后回传全量）。
- **触发/前置**：首次 hello 前；服务端重启/离线。
- **输入/输出**：无崩溃的默认界面（夜间主题、imperial、无设置页内容）。
- **边界与错误**：settings 为 null 时打开设置页→renderSettings 无操作（空表单）；主题按钮无操作；布局不挂载（mountLayout 返回）。
- **平台差异**：无。
- **验收**：WP8 app-ui::theme cycling with a missing theme value and renderSettings without settings；app-map::stored device settings…（初始）；widgets::mounting…（settings null）。P3：TBD-WEB-071a（settings null 时各读取点缺省）。
- **依据**：AJ:10-23、AJ:981-983、WJ:513-545、SB:78-135。

#### REQ-WEB-072 设置页框架（7 个 tab）

- **行为**：renderSettings()：s=settings；若空→返回。TABS（顺序即导航顺序）：
  1. display：icon sun，标题 'Display'，intro 'How Co-Driver looks on this screen.'，组：''（Day/night 三段 seg theme auto/day/night；Units 段 seg units imperial/metric；Keep the screen on 开关 keepAwake）、'Layout'（Arrange the screen 按钮 #setCustomize Customize；Full screen 按钮 #setFull Toggle）、'Warning lights'（Hide lights that are off 开关 telltalesHideOff；ttPick 12 个 data-tt 复选框）。
  2. nav：icon route，'Navigation'，组 Route（Route type seg routeMode fastest/shortest/smallRoads；autoRouteJob 开关）、Junctions（junction.autoZoom 开关、junction.leadSec step 6..40 step1 单位 s、junction.lanes 开关、junction.vibrate 开关）、Speed（speeding.enabled 开关、speeding.toleranceMph step 0..20 step1 单位 mph）。
  3. stops：icon fuel，'Stops'，组 ''（suggestions seg ask/auto/off；actionPrompt.enabled 开关）、Fuel（fuel.enabled 开关、fuel.thresholdPct step 5..75 step5 单位 %、fuel.prefer seg nearest/withRest）、Rest（rest.enabled 开关、rest.thresholdMin step 15..240 step15 单位 min、rest.prefer seg any/withFuel、rest.planOnRoute 开关、rest.useSpareTime 开关、rest.durationMin step 60..900 step30 单位 min）、Mechanic（damage.enabled 开关、damage.thresholdPct step 2..60 step1 单位 %）。
  4. voice：icon volUp，'Voice'，组 ''（voice.output seg pc/device/off；#voiceTest 按钮 '▶ Test voice'；PC voice 下拉 #pcVoiceSel data-path voice.pcVoice；Speak on this device 复选框 #speakHereChk）、'What to say'（voice.guidance 开关、voice.earlyM step 500..5000 step250 单位 m、voice.stops 开关、voice.suggestions 开关）、Sound（voice.rate step -10..10 step1；voice.volume step 0..100 step5 单位 %）。
  5. eta：icon clock，'Arrival'，组 Delivery window（delivery.windowHours step 0..12 step1 单位 h）、Time at stops（eta.fuelStopMin 0..120 step5 min；eta.serviceStopMin 0..180 step5 min；eta.pointStopMin 0..240 step5 min）、Traffic（eta.lightWaitSec 0..60 step1 s；eta.stopSignWaitSec 0..30 step1 s）。
  6. map：icon flag，'Map'，组 ''（mapDlc seg owned/all；#mapDlcInfo 说明文字）。
  7. camera：icon camera，'Camera'，组 ''（camera.enabled 开关、camera.autoOnReverse 开关，后者依赖前者）。
  renderSettings 渲染结构：nav.setNav 按钮（data-tab，含图标与标题，当前 setTab 加 .on）+ setBody（h3 标题、p.intro、各组 .setGroup）；保留 setBody.scrollTop；当前 tab 按钮 scrollIntoView({block:'nearest',inline:'center'})；setTab 非法值→'display'。
- **触发/前置**：openSheet('settingsSheet')、settings 变更且 sheet 打开、tab 点击。
- **输入/输出**：完整设置表单 DOM。
- **边界与错误**：settings 空→空表单；setTab 非法→display；scrollTop 保留（同一 sheet 重渲染）。
- **平台差异**：手机上 setNav 横向可滚动；桌面纵向列表。
- **验收**：WP8 app-ui::renders every tab and reacts to every control type（7 tab 渲染/setTab 非法回退/scrollTop）。P3：TBD-WEB-072a（TABS 结构/顺序/分组/文案）、TBD-WEB-072b（setTab 回退/滚动保留/选中态）。
- **依据**：AJ:980-1096。

#### REQ-WEB-073 设置控件类型与保存防抖

- **行为**：控件生成：
  - row(title,desc,control,dep)：div.setRow[+class off if dep && !get(s,dep)][data-dep=dep]，含 .txt（b 标题 + span 描述）与控件 html。
  - sw(path)：label.sw > input[type=checkbox][data-path=path]（checked=get(s,path)）+ span。
  - seg(path,opts)：div.seg[data-seg=path]，每个 [value,label] 生成 button[type=button][data-v=value][class on if get===value]。
  - step(path,min,max,st,unit)：div.step[data-step][data-min][data-max][data-st]，含 data-d="-1" 减、output（值 + small 单位）、data-d="1" 加。
  - group(title,rows)：div.setGroup[+gTitle]。
  事件：data-path 的 change → save(path, el.type==='checkbox'?el.checked:el.value)；data-seg 内按钮点击 → 该组按钮 .on 切换 + save(seg, v)；data-step 按钮点击 → st=Number(data-st)、v=clamp(min,max, round((v+st 乘 d)/st) 乘 st)、output.innerHTML=v+unit（unit 保存时为 small 的 outerHTML，缺失则 ''）、清/设 450 ms 定时器后 save(path,v)（连点只保存一次）；data-tt 复选框 change → 收集当前所有 data-tt 勾选 id 组成 telltales 数组并 saveSettings({telltales})（不经过 save）+ 重渲染由 applySettings 驱动。save(path,v) 构造嵌套 patch（按 '.' 拆分，逐层对象），saveSettings(patch).then(在 #setSaved 加 .show，1400 ms 后移除)。
- **触发/前置**：用户操作设置控件。
- **输入/输出**：PUT /api/settings（嵌套 patch）；UI 保存闪烁。
- **边界与错误**：step 超界被 clamp；自定义 st 非 1 时按步长取整；unit 缺失时输出无单位；保存失败（api 返回 null）→applySettings 不执行（设置控件显示回旧值由后续渲染决定）；快速连点合并为一次保存。
- **平台差异**：无。
- **验收**：WP8 app-ui::renders every tab…（switch/seg/step/clamp/debounce/dep/telltales/saved flash）。P3：TBD-WEB-073a（四种控件 HTML/属性）、TBD-WEB-073b（step 取整/clamp/debounce）、TBD-WEB-073c（telltales 保存与保存闪烁）。
- **依据**：AJ:984-1122。

#### REQ-WEB-074 settings 保存/应用/广播

- **行为**：saveSettings(patch)：s=await api('PUT','/api/settings',patch)；若 s 存在→applySettings(s)。applySettings(s)：settings=s；currentNight=null（强制下次 autoTheme 重算）；updateThemeButton()；若 !editing→mountLayout()；若 settingsSheet 未隐藏→renderSettings()；若 last 存在→render(last)。服务端在 PUT 后广播 {type:'settings',settings} 给所有客户端（含自身），收到后同样 applySettings。其它客户端修改设置也会实时应用。
- **触发/前置**：任何设置修改；多设备。
- **输入/输出**：客户端 settings 替换；布局/主题/卡片重渲染。
- **边界与错误**：PUT 失败（网络）→api null→不应用（并 toast 'Server not reachable'）；settings 为 null→不应用；editing 时不重建布局（保留用户拖拽现场）。
- **平台差异**：无。
- **验收**：WP8 app-ui::settings applied while the sheet is open re-render it; editing skips the layout；app-comms::handles every message type（settings 消息）；widgets::edit mode…。P3：TBD-WEB-074a（save→PUT→回写）、TBD-WEB-074b（applySettings 副作用集合/editing 分支）、TBD-WEB-074c（WS settings 广播）。
- **依据**：AJ:1144-1156、AJ:1180、SB:2564-2570。

#### REQ-WEB-075 设置页动态数据（mapDlc / voices / voice test / customize）

- **行为**：renderSettings 末尾发起两个异步请求（每次渲染都会）：GET /api/mapdlc → 若 d 且 #mapDlcInfo 存在：文本 = d.detected ? 'Owned (loaded by the game): California, '+d.owned.join(', ')+'. Updates by itself after you buy a state and start the game.' : 'Could not read the game log yet, start the game once; until then all states are shown.'；GET /api/voices → 若 #pcVoiceSel 存在且 list 为数组：对每个 name insertAdjacentHTML('beforeend', option value=name [selected if settings.voice?.pcVoice===name])。voice 控件绑定（仅当该 tab 的元素存在）：#speakHereChk onchange→store.set('speakHere',checked)；#voiceTest onclick→若 settings.voice?.output==='device' → speakHere('In 400 feet, keep right towards I 5 North, Burlington. Use the two right lanes.', true, settings.voice.rate, settings.voice.volume)；否则 api('POST','/api/voice/test').then(()=>toast('Speaking on the PC…'))；#setCustomize onclick→隐藏 settingsSheet 并 setEditing(true)；#setFull onclick→toggleFullscreen()。
- **触发/前置**：设置页渲染；用户操作。
- **输入/输出**：信息文案/下拉选项/语音测试。
- **边界与错误**：请求失败静默；list 非数组忽略；voice 元素不在当前 tab→on 绑定跳过；settings.voice 缺失→按缺省。
- **平台差异**：设备端语音依赖浏览器 speechSynthesis（REQ-WEB-078）。
- **验收**：WP8 app-ui::voice tab…（voices/select/speakHere/voiceTest PC/device/setCustomize/setFull/mapDlcInfo）；settings applied…。P3：TBD-WEB-075a（mapdlc 两种文案）、TBD-WEB-075b（voices 选项/选中）、TBD-WEB-075c（voiceTest 两分支/speakHere 存储）。
- **依据**：AJ:1123-1142。

#### REQ-WEB-076 主题切换（auto/day/night）

- **行为**：见 REQ-WEB-016 的 autoTheme；另有：THEMES 顺序 auto→day→night；cycleTheme 在 settings 为空时直接返回（不报错）；button 图标 updateThemeButton() 依据 themeIcon 重设 #btnTheme.innerHTML；设置页 theme 段点击后 save → applySettings → currentNight=null → 下一次 render 的 autoTheme 立即按新主题重建地图。地图按钮主题点击保存后同样生效（服务端回传 settings）。
- **触发/前置**：地图按钮、设置页段、WS settings 广播。
- **输入/输出**：主题循环/toast/设置持久化/地图样式切换。
- **边界与错误**：settings 空→无操作（主题按钮初始图标为 dot）；theme 值非法→按 auto（themeIcon 回退）；currentNight=null 会强制重算（即使时钟判断结果相同也会重设 style？—— autoTheme 在 night===currentNight 时返回；currentNight=null 与任何值都不同→重设一次，这是预期的强制刷新）。
- **平台差异**：无。
- **验收**：WP8 app-map::reloadMapData / theme switching…；app-map::map buttons…；app-ui::theme cycling…。P3：TBD-WEB-076a（循环顺序/文案/持久化）、TBD-WEB-076b（applySettings 强制刷新）、TBD-WEB-076c（非法值回退）。
- **依据**：AJ:368-378、AJ:824-837、AJ:1149-1156。

#### REQ-WEB-077 单位换算与显示格式

- **行为**：见 §1.1 全部格式规则；单位切换即时影响速度表/限速牌/距离/行程卡（设置保存后 applySettings→render last→updateWidgets）。imperial 为缺省且 settings 缺失时仍为 imperial。超速判断在公制下把 toleranceMph 乘 1.609 转为 km/h 容差；限速牌在公制时 class round。
- **触发/前置**：settings.units 变更；每次 render/updateWidgets。
- **输入/输出**：全部单位相关文字。
- **边界与错误**：null/NaN 距离→'–'；Infinity 时长→'–'；速度负值取绝对值；金额 null→'–'。
- **平台差异**：金额千分位受浏览器 locale 影响（§REQ-WEB-007）。
- **验收**：WP8 app-pure::fmtSpeed/speedUnit/imperial；fmtDist…；fmtDur / money；isSpeeding…；widgets speed/limit/fuel。P3：TBD-WEB-077a..e（逐函数边界表）。
- **依据**：AJ:19-43、AJ:754-769、WJ:143-256、WJ:571-574。

#### REQ-WEB-078 语音播报（设备端 Web Speech）

- **行为**：speakHere(text, urgent, rate=0, volume=90)：若 !speakOnThisDevice()（store dl.speakHere 默认 true 为 false 时）或 !('speechSynthesis' in window) → 静默返回；u=new SpeechSynthesisUtterance(text)；u.lang='en-US'；u.rate=clamp(0.5,2,1+rate/10)；u.volume=clamp(0,1,volume/100)；voices=speechSynthesis.getVoices()；v = voices.find(v=>v.lang?.startsWith('en') && /natural|google|neural/i.test(v.name)) || voices.find(v=>v.lang?.startsWith('en'))；若 v 存在→u.voice=v；若 urgent→speechSynthesis.cancel()；speechSynthesis.speak(u)。触发路径：(a) WS say 消息（text/urgent/rate/volume）；(b) 设置页 voiceTest 当 voice.output==='device'（固定示例句、urgent=true、settings.voice.rate/volume）。服务端只在 voice.output==='device' 时发 say（REQ-NAV-038/REQ-PLAT）。
- **触发/前置**：WS say；voiceTest device。
- **输入/输出**：浏览器朗读；无 UI 反馈。
- **边界与错误**：无 speechSynthesis→静默（不报错）；无英文 voice→使用默认 voice；rate/volume 越界被 clamp；voice 列表为空→不设置 voice；urgent 取消当前队列。
- **平台差异**：桌面 Chrome/Edge 有语音；移动浏览器语音可用性不一；autoplay 策略可能要求先有用户手势（首次朗读可能被浏览器拦截，静默）。
- **验收**：WP8 app-comms::does nothing when speech synthesis is unavailable；speaks with voices, urgency, clamps and the device opt-out（含 natural 优先/回退/no voice/opt-out）；app-ui::voice tab…（device 测试路径）。P3：TBD-WEB-078a（条件/静默）、TBD-WEB-078b（voice 选择优先级）、TBD-WEB-078c（clamp/urgent）、TBD-WEB-078d（say/voiceTest 触发路径）。
- **依据**：AJ:1202-1215、AJ:1136-1139、AJ:1184、AJ:1204。

#### REQ-WEB-079 屏幕常亮（Screen Wake Lock / video 回退）

- **行为**：keepAwake()（async，由页面加载、document pointerdown、visibilitychange 可见时调用）：若 settings 存在且 keepAwake===false → releaseAwake() 返回；若 document.visibilityState!=='visible' → 返回；若 'wakeLock' in navigator 且 window.isSecureContext → try：若 !wakeLock 或 wakeLock.released → wakeLock=await navigator.wakeLock.request('screen')；成功返回；失败（拒绝）→继续 video 回退；否则（无 API 或非安全上下文）→try await wakeVideoEl().play() catch 忽略（需要用户手势时下次 pointerdown 重试）。wakeVideoEl()：惰性创建（已有则复用）：canvas 16×16，ctx=getContext('2d')，setInterval 1000 ms 若 document.visibilityState==='visible' → fillStyle 交替 '#000'/'#010101'（按计数奇偶）并 fillRect(0,0,16,16)；创建 video：muted、loop、playsInline、setAttribute('playsinline','')、setAttribute('aria-hidden','true')、style position:fixed;left:0;bottom:0;width:64px;height:64px;opacity:.01;pointer-events:none;z-index:-1、srcObject=canvas.captureStream(1)、append 到 body。releaseAwake()：try wakeLock?.release() catch；wakeLock=null；wakeVideo?.pause()。visibilitychange：visible→keepAwake，否则 releaseAwake；pointerdown→keepAwake。
- **触发/前置**：页面加载（初始调用）、用户手势、可见性变化、settings.keepAwake 变化后下一次调用。
- **输入/输出**：屏幕保持唤醒；回退视频静音循环播放。
- **边界与错误**：API 不存在→video 回退；play 被拒→catch（静默）；release 抛错→catch；settings 空→视为开启；后台标签→释放。
- **平台差异**：Wake Lock API 仅 HTTPS/安全上下文（局域网 http 无）→实际总是 video 回退；iOS 对 muted 内联视频自动播放策略不同。
- **验收**：WP8 app-comms::falls back to a looping muted video without a wake lock；uses the Screen Wake Lock API on a secure page（含重复请求/released 重请求/keepAwake=false/隐藏页/play 失败/release 抛错/无 API）。P3：TBD-WEB-079a（wakeLock 条件/重请求/释放）、TBD-WEB-079b（video 元素属性/canvas 帧/可见性）、TBD-WEB-079c（异常容忍）。
- **依据**：AJ:1217-1257、AJ:1255-1257。

#### REQ-WEB-080 倒车影像辅助（Rear camera）

- **行为**：autoReverseCamera(gear)（每次 render 调用）：若 !settings?.camera?.enabled || !settings.camera.autoOnReverse || editing → 返回；reversing = gear!=null && gear<0；若 reversing 且 !reverseCamAuto → reverseCamAuto=true、openSheet('camSheet')；否则若 !reversing 且 reverseCamAuto → reverseCamAuto=false、#camSheet.hidden=true。camSheet 内容为说明文字 + 按钮 [data-press=parking_cams]（点击由全局 [data-press] 绑定发送 press('parking_cams')）；关闭按钮 [data-close=camSheet]。
- **触发/前置**：state 的 gear 字段变化；settings.camera。
- **输入/输出**：打开/关闭 rear camera sheet；停车摄像头按钮。
- **边界与错误**：gear null（无遥测）→视为非倒车（会关闭已自动打开的 sheet）；settings 缺失→不打开；editing→不打开；手动关闭后仍在倒车→不会再次自动打开（reverseCamAuto 仍 true 直到离开倒车）；再次挂倒挡会重新打开（离开后 true→false）。
- **平台差异**：无（真实影像模块未实现，显示说明）。
- **验收**：WP8 app-map::reverse camera…；app-ui::game controls…（parking_cams）。P3：TBD-WEB-080a（开启/关闭/边界条件）、TBD-WEB-080b（data-press 按钮）。
- **依据**：AJ:839-845、IDX:141-146、AJ:910。

#### REQ-WEB-081 特殊控制（引擎/收音机/雨刷/车窗）与输入按压

- **行为**：press(mix,hold)：若 ws?.readyState===1 → ws.send(JSON.stringify(hold ? {press:mix,hold} : {press:mix}))；navigator.vibrate?.(20)。sendAction(action,want)：若 ws 开启→send({action,want})；vibrate 20。SPECIAL_CONTROLS：
  - engine：label = last?.ch['truck.engine.enabled'] ? 'Engine on' : last?.ch['truck.electric.enabled'] ? 'Electrics on' : 'Engine off'；run()→sendAction('engine')（服务端两段式启动/停止）。
  - radiotoggle：label=radioOn?'Radio on':'Radio off'；run()→press('radiotoggle')、radioOn=!radioOn、store.set('radioOn')。
  - wipers：label='Wipers '+WIPER_NAMES[wiperLevel]；run()：wiperPressedAt=now；若 wiperLevel<3 → wiperLevel++ 并 press('wipers')；否则 wiperLevel=0、循环 i=0..3 setTimeout(()=>press('wipersback'), i 乘 300)、wiperPressedAt=now+1200。
  - lwinopen：label=winOpen.l?'Close L':'Open L'；run()→holdFor(winOpen.l?'lwinclose':'lwinopen', winOpen.l?9000:4000)、winOpen.l=!winOpen.l、store.set('winL')。
  - rwinopen：同 l（winOpen.r）。
  holdFor(mix,ms)：press(mix, min(ms,6000))；对 at=5500; at<ms; at+=5500 → setTimeout(()=>press(mix, min(6000, ms-at+200)), at)（长按分段，插件单次 hold 上限 6 s）。
  Enter helper（actionPrompt，另有 REQ-WEB-080 的倒车影像）：apGo 点击：h=last?.here；空→返回；h.needEngineOff && h.engineOn → sendAction('engine','off')；h.kind==='fuel' → sendAction('refuel')；否则 press('activate')、placeSentAt=now、class sent。apClose→placeHidden=last?.here?.name ?? null、隐藏 actionPrompt。refuelActive 状态由 WS refuel 更新；加油按钮文案 '⛽ Fill up'/'■ Stop'/'Filling up…'。
- **触发/前置**：Dock 控制按钮/Enter helper/车窗等。
- **输入/输出**：WS 消息；本地状态持久化（radioOn/winOpen）。
- **边界与错误**：ws 未连接→只振动不发送；hold 值被 clamp 到插件上限；窗状态以本地为准（游戏不回报）。
- **平台差异**：无。
- **验收**：WP8 app-ui::action helper buttons…；game controls press, hold and special behaviours；widgets::taps every car control…。P3：TBD-WEB-081a（press/hold/sendAction 形状）、TBD-WEB-081b（special label/run 5 组）、TBD-WEB-081c（holdFor 分段/Enter helper 分支）。
- **依据**：AJ:741-752、AJ:847-911、WJ:869-897。

#### REQ-WEB-082 雨刷状态同步

- **行为**：syncWipers(on)（每次 render 调用）：on==null→返回；若 on!==wiperSeen → wiperSeen=on、wiperSeenSince=now，返回；若 now-wiperPressedAt<3000 或 now-wiperSeenSince<1200 → 返回（忽略抖动）；若 !on → wiperLevel=0；否则若 wiperLevel===0 → wiperLevel=1。
- **触发/前置**：每次 state 渲染（ch['truck.wipers']）。
- **输入/输出**：本地按钮级别与游戏一致（在稳定后）。
- **边界与错误**：刚按按钮 3 s 内不跟随；状态变化后需稳定 1.2 s；缺失字段不改变。
- **平台差异**：无。
- **验收**：WP8 app-ui::wiper state follows the reported state only after it settles。P3：TBD-WEB-082a（变化检测/双时间窗/关开映射）。
- **依据**：AJ:899-909。

### 4.8 H. 通信与启动

#### REQ-WEB-090 WS 连接与重连

- **行为**：connect()：ws=new WebSocket('ws://'+location.host+'/ws')；设置 ws.onmessage（REQ-WEB-091）与 ws.onclose。onclose：connBadge 去掉 .ok、文本 'Reconnecting to PC…'、setTimeout(connect,1500)。connect() 在脚本末尾立即调用（不等地图/设置就绪）。
- **触发/前置**：页面加载；断线后 1.5 s。
- **输入/输出**：WS 生命周期；徽标状态。
- **边界与错误**：页面 http 与 ws 同主机的 ws://（非 wss，局域网）；服务器未启动时反复重连（每 1.5 s 尝试）；重连成功后服务端发 hello，客户端全量恢复。
- **平台差异**：混合内容策略：页面 http 允许 ws://；若页面以 https 打开则 ws:// 会被浏览器阻止（部署假设为 http）。
- **验收**：WP8 app-comms::reconnects after the socket closes；smoke（WS 实例 URL）。P3：TBD-WEB-090a（URL/立即连接）、TBD-WEB-090b（close 后 1.5 s 重连/徽标）。
- **依据**：AJ:1167-1187、AJ:1259-1261。

#### REQ-WEB-091 WS 11 类 payload+未知忽略（12 条契约）消息处理

- **行为**：ws.onmessage：m=JSON.parse(e.data)；按 m.type 分派：pos→lastPosStream=performance.now()、camFix(m.p,((1-m.h) 乘 360)%360,abs(m.v))；state→render(m)；refuel→refuelActive=m.active；若 !active 且 pct!=null→toast('Fuel '+round(pct)+' %')；若 last 存在→renderPlace(last.here)；hello→applySettings(m.settings)、showRoute(m.route)、showSuggestion(m.suggestion)；route→showRoute(m.route)；suggestion→showSuggestion(m.suggestion)；settings→applySettings(m.settings)；arrived→toast((m.stop?'Stop reached: ':'Arrived: ')+m.name)、vibrate [300,100,300]；notice→toast(m.text)；mapdata→reloadMapData()；say→speakHere(m.text,m.urgent,m.rate,m.volume)；其它 type→忽略。字段/顺序见 §2.4。
- **触发/前置**：服务端广播（state 10 Hz、pos 约 60 Hz）。
- **输入/输出**：UI/相机/状态变化。
- **边界与错误**：未知 type 忽略；JSON 解析失败会抛出（协议保证合法 JSON；异常会终止该次回调但不影响后续）；hello 先于其它消息（服务端在连接时立即发送）。
- **平台差异**：无。
- **验收**：WP8 app-comms::handles every message type（11 类 payload 全部分支+未知 type 忽略）。P3：TBD-WEB-091a..l（逐类型分派与字段消费）。
- **依据**：AJ:1168-1185、SB:2832-2868。

#### REQ-WEB-092 WS 发送消息形状

- **行为**：客户端只发送三类 JSON 文本：{press:mix}、{press:mix,hold:ms}（hold 由客户端先 clamp/分段，单条最大 6000）、{action:'engine'|'refuel',want?:'on'|'off'}；均在 ws.readyState===1 时发送；不发送其它消息；不处理服务端 ack（无 ack）。
- **触发/前置**：按钮/地图控制/Enter helper。
- **输入/输出**：WS 文本帧。
- **边界与错误**：socket 非 OPEN 时静默丢弃（但振动仍发生）；JSON 字段名固定小写。
- **平台差异**：无。
- **验收**：WP8 app-ui::action helper buttons…；game controls…；widgets::taps every car control…。P3：TBD-WEB-092a（三种形状与 readyState 守卫）。
- **依据**：AJ:741、AJ:850、AJ:861-864、SB:2843-2866。

#### REQ-WEB-093 api() 语义与错误降级

- **行为**：async api(method,url,body)：try r=await fetch(url,{method, headers: body?{'Content-Type':'application/json'}:{}, body: body?JSON.stringify(body):undefined})；return await r.json()；catch → toast('Server not reachable')、return null。不检查 r.ok（业务错误由响应 JSON 的 error 字段表达，调用方 toast）；不重试。
- **触发/前置**：所有用户触发的 HTTP 调用。
- **输入/输出**：解析后的 JSON 或 null。
- **边界与错误**：非 JSON 响应→json() 抛错→catch（toast）；网络失败→catch；HTTP 4xx/5xx 但 JSON 合法→按 JSON 处理（error 字段）。
- **平台差异**：无。
- **验收**：WP8 app-edge::real api() handles bodies and body-less GETs；app-comms::api reports an unreachable server。P3：TBD-WEB-093a（header/body 构造）、TBD-WEB-093b（失败 toast/null/非 JSON）。
- **依据**：AJ:1160-1165。

#### REQ-WEB-094 HTTP 调用清单与启动期请求

- **行为**：启动期（脚本执行时）立即发起：GET /sprites.json（spriteNorm）、GET /api/cities（城市标签）、GET /api/favourites（收藏列表）；WS connect；keepAwake()。之后按 §2.3 清单在用户动作/渲染时发起。所有请求同源相对路径（/api/...、/sprites.json、/tiles/...）。
- **触发/前置**：页面加载；用户动作。
- **输入/输出**：见 §2.3。
- **边界与错误**：启动请求失败静默（不阻塞）；用户动作请求失败 toast。
- **平台差异**：无。
- **验收**：WP8 多文件（见 TBW §1）。P3：TBD-WEB-094a（启动请求集合/顺序）、TBD-WEB-094b（清单逐项）。
- **依据**：AJ:172、AJ:277、AJ:289、AJ:1259、AJ:1261、§2.3。

#### REQ-WEB-095 toast 行为

- **行为**：toast(msg)：#toast.textContent=msg；hidden=false；clearTimeout(toastTimer)；toastTimer=setTimeout(()=>#toast.hidden=true,3000)。
- **触发/前置**：错误/通知/主题切换/收藏保存等。
- **输入/输出**：底部 toast 3 s。
- **边界与错误**：连续 toast 只保留最后一条并重置计时；msg 为空也会显示空框。
- **平台差异**：无。
- **验收**：WP8 app-ui::toast times out and can be replaced。P3：TBD-WEB-095a（3 s/重置）。
- **依据**：AJ:1189-1190。

#### REQ-WEB-096 连接徽标与状态文案

- **行为**：render(s)：connBadge.classList.toggle('ok', !!s.connected && !!s.lngLat)；textContent = !s.connected ? 'Game not running (waiting for the ATS Co-Driver plugin)' : s.paused ? 'Game paused' : 'Waiting for position…'；若 s.connected && s.paused → 去掉 .ok（暂停视为未就绪）。初始 HTML 文案 'Connecting…'；WS onclose 时 'Reconnecting to PC…' 并去 .ok。
- **触发/前置**：每次 state；WS 关闭。
- **输入/输出**：徽标文字与颜色。
- **边界与错误**：connected=true 但 lngLat 缺失→不 ok、文案 'Waiting for position…'；paused 优先于 position；connected=false 优先一切。
- **平台差异**：无。
- **验收**：WP8 app-ui::renders connection…（ok/paused/not connected）；app-comms::reconnects…。P3：TBD-WEB-096a（状态矩阵/优先级）。
- **依据**：AJ:669-671、AJ:1186、IDX:63。

#### REQ-WEB-097 启动接线顺序与初始渲染

- **行为**：app.js 顶层顺序（可观察行为）：读取 localStorage 初始化 headingUp/follow/winOpen/radioOn；创建 map 与 truck marker；注册地图事件；绑定地图按钮/菜单/sheet/表单/文档级事件；启动 rAF 相机循环；创建城市标签（异步）；更新主题按钮；设置 sprites 请求；启动搜索/设置/长按/收藏等；初始化 keepAwake 的 visibility/pointerdown 监听；发起 3 个启动请求；调用 connect()。首屏在任何 state 前显示夜间地图、Connecting…徽标、默认布局（settings 到达后挂载）、空 job 卡片等。
- **触发/前置**：页面加载。
- **输入/输出**：可交互但无数据的初始界面。
- **边界与错误**：settings/route 尚未到达时按钮不崩溃（各 handler 有 null 守卫）；地图先于数据渲染。
- **平台差异**：无。
- **验收**：WP8 smoke；各 app-* 的 beforeEach 均从该初始状态开始。P3：TBD-WEB-097a（顶层接线清单/顺序）、TBD-WEB-097b（无数据时可交互）。
- **依据**：AJ:1-1261（按段）、AJ:1259-1261。

### 4.9 I. 连接页与 setup 页

#### REQ-WEB-100 连接页（connect.html）

- **行为**：页面内容：标题 'ATS Co-Driver is running'、引导文字、三步说明（同一 Wi-Fi；扫码或输入地址；Add to Home screen）、无摄像头时的手动输入说明与故障排查、状态胶囊（Co-Driver server 绿点；游戏状态点 #gameDot + #gameTxt）、页脚链接 './'（本机打开 dashboard）。内联脚本 refresh()：GET 'api/connect'（相对，cache:'no-store'）→ JSON {urls:[], plugin:bool}；first=(urls.length?urls[0]:location.origin)；#url=first、#url2=first；#portTxt=':'+(first 正则匹配 :端口 失败则 '8080')；#qr.src='api/qr.svg?u='+encodeURIComponent(first)；#others='Other addresses of this PC: '+rest.join(', ')（无则空）；#gameDot.classList.toggle('ok',r.plugin)；#gameTxt=r.plugin?'Game connected':'Waiting for the game, start American Truck Simulator'；异常 catch 静默（server 重启中）。refresh() 立即执行并每 3000 ms 轮询。
- **触发/前置**：launcher 打开 /connect；用户在手机/平板打开。
- **输入/输出**：地址展示/二维码/游戏连接状态每 3 s 刷新。
- **边界与错误**：接口失败→保留上次内容；urls 空→用 location.origin；端口无法解析→8080。
- **平台差异**：移动浏览器 UI 与扫码；无摄像头设备使用手动输入。
- **验收**：P1 无（HTML 内联脚本不在覆盖范围）；P5 浏览器自动化。P3：TBD-WEB-100a（refresh 字段映射/三档降级）、TBD-WEB-100b（3 s 轮询/异常静默）、TBD-WEB-100c（QR URL 编码/端口回退）。
- **依据**：CON:1-87、SB:2524-2549。

#### REQ-WEB-101 setup 页（setup.html）

- **行为**：页面从 launcher setup HTTP 服务加载。内联脚本：icons={wait:'',run:'',ok:'✓',skip:'–',warn:'!',fail:'✕'}；render(st) 把 st.steps 数组渲染为 .step[class=state] 列表（图标 + label + detail；state==='run' 且 progress!=null 时显示进度条 width=round(progress 乘 100)%）；若 st.needGameDir 且 step.id==='game' → 显示目录输入框 #gdir（placeholder 例 D:\SteamLibrary\...）+ #gbtn 按钮（POST /setup/game-dir {dir}，非 2xx 时 alert "That doesn't look like the American Truck Simulator folder (it should contain base_map.scs)."）；#err 显示/隐藏 + #errText=st.error||''；#hint.hidden=!!st.error；#report.href=st.reportUrl || 默认 GitHub issues URL；点击 #retry→POST /setup/retry；#logs→POST /setup/open-logs；tick()：GET /setup/status（no-store）→ 若 !(st.needGameDir && document.activeElement?.id==='gdir') 则 render(st)；失败→尝试 GET /api/connect，若 r.ok → location.href='/connect' 并返回；最后 setTimeout(tick,800)；页面加载即 tick()。
- **触发/前置**：launcher 首次启动（地图构建/插件安装/语音下载期间）。
- **输入/输出**：步骤/进度/错误/游戏目录选择；完成后跳转连接页。
- **边界与错误**：status 失败且 api/connect 也失败→继续每 800 ms 重试；needGameDir 时若用户正在输入（activeElement 为 gdir）不重渲染（避免输入丢失）；错误时重试会从失败步骤继续（LAUNCH）。
- **平台差异**：Windows 目录示例 D:\...；文件选择依赖手输（无原生目录选择器）。
- **验收**：P1 无（HTML 内联脚本不在覆盖范围）；P5 浏览器自动化。P3：TBD-WEB-101a（render 字段/图标/进度/needGameDir 输入）、TBD-WEB-101b（retry/logs/game-dir 请求与校验 alert）、TBD-WEB-101c（tick 轮询/焦点保护/setup→connect 跳转）。
- **依据**：SET:1-82、LAUNCH:626-680、LAUNCH:794-800。

#### REQ-WEB-102 页面跳转与端口交接

- **行为**：launcher：若已有 server 在运行（GET /api/connect 成功）→打开 http://localhost:PORT/connect 并退出；否则先启动 setup 页（同端口），构建完成后延迟 1800 ms（让页面拿到最后状态）→关闭所有连接并关闭 setup server → 启动真正的 Co-Driver server（接管同一端口）；setup 页轮询失败后探测 /api/connect 成功→跳转 /connect。Co-Driver server 提供 /、/connect 与静态资源（REQ-WEB-004）。
- **触发/前置**：启动器启动/二次启动。
- **输入/输出**：浏览器最终停在 /connect（连接页）或手动打开 /（dashboard）。
- **边界与错误**：端口被占用→setup server listen error 由启动器处理（REQ-LAUNCH 域）；页面在端口交接窗口内请求失败→自动探测重试。
- **平台差异**：Windows 防火墙提示由用户处理（连接页文案提示 Allow）。
- **验收**：P1 无（LAUNCH/REQ-UIAPI 域）；P5 端到端。P3：TBD-WEB-102a（二次启动打开 /connect）、TBD-WEB-102b（setup→server 交接后页面跳转）。
- **依据**：LAUNCH:705-740、LAUNCH:793-800、SET:68-77、SB:2726-2735。

### 4.10 J. demo 模式

#### REQ-WEB-110 demo 模式（?demo）

- **行为**：demo.js 为 IIFE，在 widgets/app 之前执行：定义 demoSettings（units imperial、theme night、routeMode fastest、autoRouteJob true、suggestions ask、fuel/rest/speeding/junction/camera 默认、buttons 12 个（REQ-UIAPI §2.2）、layouts=JSON.parse(localStorage.demoLayouts||'{}')、telltales null、telltalesHideOff false）；?theme=... 覆盖 theme；merge(a,b) 深合并（b 非对象/数组/null 直接返回 b??a，嵌套对象递归，数组替换）；own 初始两个停靠点（Fuel+rest stop、Map point），job 固定 'Drake Car Dealer, Burlington'；at=[-119.6,35.2]；order(ws) 对所有停靠点做全排列，取从 at 出发依次经过再回 job 的最短顺序；makeRoute() 生成 {destination(stops.at(-1)), stops(带 n/final), hasJob:true, finalIsJob:true, line:[at,...各 stop.lngLat], distance:180000, duration:9000, steps:[]}；pushRoute() 重建 route 并（若有 ws）以 {type:'route'} 推给客户端；window.fetch 被替换：/api/settings（GET→demoSettings；PUT→merge 并 localStorage.setItem('demoLayouts')）、/api/favourites（固定两条）、/api/cities（[]）、/api/route/stop/<id>（从 own 移除、pushRoute、返回 route）、POST /api/route（mode==='replace' 则 own=[s] 否则追加、pushRoute、返回 route）、DELETE /api/route（own=[]、pushRoute、返回 route）、/api/suggest（按 kind 生成建议 lastSug 并通过 ws 推 {type:'suggestion'}，返回 stop）、/api/suggestion/accept（lastSug 存在则加入 own 并 pushRoute，返回 {}）、其它 /api/* → {error:'Demo mode'}、/sprites* → {}、其它 → 真实 fetch；window.WebSocket=FakeWS（readyState=1、构造后 50 ms 推 hello（settings/route/suggestion:null），随后每 200 ms 以 t+=0.2 推 state(t)）；send/close 为 console/no-op；state(t) 生成确定性数据（speed=26+sin(t/4) 乘 6、gear=speed>22?6:5、cruise=t%20>10?26.8:0、blinker=t%12<4、game.time=6 天 16:20+t、fuelPct 22、jobProgress 递增、lngLat 仅 ?drive、here 按 ?here=company/service/fuel/rest（&engine 影响 fuel/rest needEngineOff 场景）、plan 由 route.stops 生成、damage/job/timing（?early=1 → early=14）、restPlan、nav（lanes 4 条、after）、events 两条）。
- **触发/前置**：URL 含 ?demo（REQ-WEB-003）。
- **输入/输出**：完全离线可用的演示 dashboard；无网络请求（除未知 URL 透传给真实 fetch）。
- **边界与错误**：真实 fetch 失败由调用方处理；localStorage 不可用时 JSON.parse('') 会抛错（demo 无 try/catch，私有模式可能白屏——登记风险 REQ-WEB-120）；未知 here 值→here=null；?theme 非法值→按设置值（不校验）。
- **平台差异**：无（纯前端）。
- **验收**：WP8 demo.test.ts 9 用例：serves settings/favourites/cities/sprites（PUT merge/nulls/arrays/未知 api/passthrough）；manages stops/routes/suggestions；removes every stop…；sends hello then periodic states（全相位 gear/cruise/blinker）；?drive；?here 4 种+engine；?early/?theme；demoLayouts；demo mode with the real dashboard（端到端）。P3：TBD-WEB-110a（demo settings/merge/API 全端点）、TBD-WEB-110b（FakeWS hello/state 时序与字段）、TBD-WEB-110c（query 参数矩阵）、TBD-WEB-110d（order/makeRoute/pushRoute）、TBD-WEB-110e（端到端 UI）。
- **依据**：DJ:1-131、IDX:157。

### 4.11 K. 缺陷 / 清理 / 非功能

#### REQ-WEB-120 清理候选（WP8 发现，P2 审视）

- **行为（候选，需 P2 评审决定是否纳入需求/删除）**：
  1. dead-defensive 分支：widgets.js endDrag 中“placeholder 不在任何 zone 且 origin 存在→放回原位”分支在正常交互下不可达（拖拽时 ph 始终在 zone 内；仅测试用 exec 强制移出才可执行）；settings step 的 unit 回退（out.querySelector('small') 为空时的 ''）在生成 HTML 中不可达；drawer placeDrawer 的 ?? 80（#zone-dock 始终存在）不可达。
  2. 重复/近似函数：fmtDur 与 fmtDurShort 逻辑重复（仅格式差异）；settings save 与 saveSettings 两条保存路径；themeIcon 使用对象字面量每次分配。
  3. 防御缺口：damage widget tap → toggleDamageDetail 在 last.damage 存在但 parts 缺失时 Object.entries(undefined) 抛错（未 catch）；demo.js localStorage.getItem/JSON.parse 无 try/catch，私有模式/损坏值会中断 demo 初始化；renderSettings 每次渲染都重复请求 /api/mapdlc 与 /api/voices（无缓存/无需时也请求）；QR 正则只接受 IPv4（IPv6/主机名地址不生成 QR）。
  4. 初始 settings 为 null 时：themeIcon 返回 undefined→icon(undefined)→dot 图标；updateThemeButton 无意义刷新。
  5. V8 覆盖率伪影（见 REQ-WEB-122）。
- **触发/前置**：P2 需求评审。
- **输入/输出**：P2 评审结论（删除/保留/转为正式需求）。
- **边界与错误**：清理不得改变外部行为；若 Go 版重写，均按“不可达/防御性”处理并记录。
- **平台差异**：无。
- **验收**：无（清理项本身）；WP8 对 1/3 有测试（drag branches、defensive branches）。P3：TBD-WEB-120a（评审记录）。
- **依据**：docs/refactor/reports/wp-8-web.md §6；WJ:712-728、WJ:1110、WJ:615-617、WJ:565-570、DJ:13、AJ:1123-1133、SB:2527-2536。

#### REQ-WEB-121 渲染缓存 key 与更新效率契约

- **行为**：为在 10 Hz state 下避免无谓 DOM 重建，客户端使用 key 缓存（外部可观察为“DOM 节点不重建/输入不被打断”）：
  - laneStrip：dataset.key=JSON.stringify(nav.next.lanes)，相同则不重建 innerHTML。
  - tripStops：dataset.stops=mid 的 id+n 序列，相同则不重建。
  - delivery 时间轴刻度：dataset.k=plan.stops 的 n+round(arriveMin) 序列，相同则不重建/删除重加。
  - events：dataset.k=JSON.stringify(events)，相同则 update 直接返回。
  - settingsForm 重渲染保留 .setBody.scrollTop，并对当前 tab 按钮 scrollIntoView。
  - 抽屉预览每帧 rAF 只计算一次缩放 transform。
- **触发/前置**：每次 state/渲染。
- **输入/输出**：DOM 稳定性（用户正在输入/滚动时不被重置；动画不闪烁）。
- **边界与错误**：key 变化→重建一次；key 相同但其它字段变化（如 trip 的 eta）→文字仍更新（仅结构缓存，不是整卡缓存）。
- **平台差异**：无。
- **验收**：WP8 app-pure::laneSvg/renderLanes（key 缓存）；widgets::trip card…（stops key）；delivery card（ticks）；events list（key）；app-ui::settings…（scrollTop）。P3：TBD-WEB-121a..f（逐 key 行为）。
- **依据**：AJ:80-90、WJ:288-291、WJ:385-390、WJ:436-441、AJ:1092-1096、WJ:639-642。

#### REQ-WEB-122 V8 覆盖率观测伪影（非行为）

- **行为**：P1 使用 vitest v8 覆盖率门禁。V8（Node 23.9.0）对 async 函数中 try/catch 内 await 之后的代码段计数恒为 0（app.js:1163 的 return await r.json() 及其分支 1162:149-1164:29），与代码是否执行无关（已用 node:inspector 最小复现验证）。这是插桩测量限制，不是行为缺口；P1 按行/分支豁免（见 coverage-exemptions.json）。P3/P4 的 Go 测试覆盖率不受该问题影响。
- **触发/前置**：P1 覆盖率门禁。
- **输入/输出**：豁免条目（statements/lines 99.92、branches 99.89）。
- **边界与错误**：若升级 Node/V8 修复，应删除豁免并恢复 100% 强制。
- **平台差异**：Node/V8 版本相关。
- **验收**：无行为测试；WP8 app-edge::real api()… 已真实执行该代码。P3：无（记录性）。
- **依据**：docs/refactor/reports/wp-8-web.md §5.1、src/coverage-exemptions.json。

## 5. 算法规格汇总（与 REQ 的对应）

### 5.1 相机跟随（REQ-WEB-020/021/022/023）

- 速度→zoom：speedZoom(v)：在表 [[0,15],[6,14.5],[12,13.4],[18,12.4],[24,11.7],[30,11.1],[40,10.5]] 上线性插值：找到首个 v<=v1 的区间 [v0,z0]-[v1,z1]，z=z0+((max(v,v0)-v0)/(v1-v0)) 乘 (z1-z0)；无区间（v>40）取最后值 10.5；route 为空时 z-0.6。
- 实测速度：camHist 保留最近约 120 ms 内的位置样本（超过 120 ms 的旧样本 shift 掉）；dt=(now-camHist[0].t)/1000；仅当 0.04<dt<1.5 时 vel=0.5 乘 vel+0.5 乘 ((pos-camHist[0].pos)/dt)；dt>=1.5 → vel=0；两点距离>=400 m → 清空历史并 snap。
- 预测位置：ahead=min(0.35,(now-fix.t)/1000)；target=fix.pos+vel 乘 ahead。
- 平滑：dt=clamp(0,0.1,(now-lastFrame)/1000)；k=snap?1:1-exp(-14dt)；pos=pos+(target-pos) 乘 k（无 pos 或 snap 时直接 target）；bearing=snap?fix.bearing:(bearing+angleDiff(bearing,fix.bearing) 乘 (1-exp(-8dt))+360)%360，angleDiff(a,b)=((b-a+540)%360)-180。
- 缩放：zTarget=有 junction 目标? jx.target : baseZoom；zoom=snap?zTarget:zoom+clamp((zTarget-zoom) 乘 (1-exp(-2.5dt)), ±1.1dt)。
- pitch：目标=无路线 0；junction active 40；否则 48+min(1,speed/30) 乘 12；pitch+=（目标-pitch）乘 (snap?1:1-exp(-3dt))。
- 地图写入：bearing=headingUp?cam.bearing:0；padding.top=navigating?round(containerHeight 乘 0.44):0。
- junction 目标：d=max(geoMetres(car,next),6)（geoMetres 用 R=6371000 与 cos(meanLat) 修正）；z=log2((78271.517 乘 cos(carLat))/(d/(h 乘 0.6)))；target=min(max(z,baseZoom+0.4),baseZoom+1.3,16.5)。
- 手势：offset=clamp(-4,4,map.zoom-speedZoom(cam.speed))（跟随且非 junction active 时）。

### 5.2 路线线平滑（REQ-WEB-053）

- 折线点转局部米坐标：kx=cos(line[0].lat 乘 PI/180) 乘 111320，ky=110540；x=line[i][0] 乘 kx，y=line[i][1] 乘 ky。
- Douglas–Peucker（阈值 90）：迭代栈实现；区间端点保留；在开区间内找最大偏距（点到直线距离=|(x-ax) 乘 dy-(y-ay) 乘 dx|/len，len=hypot(dx,dy)||1）；>90 则保留该点并把两个子区间入栈。
- Chaikin 两次：新点 p 乘 0.75+q 乘 0.25 与 p 乘 0.25+q 乘 0.75；仅当点数>2。
- 作用：只影响显示线（applyRouteLine），导航仍用原始 line。

### 5.3 车道箭头 SVG（REQ-WEB-052）

- 32×40 viewBox；直行主干 'M16 38 V22' 后接 'Lx y' 到 end；U-turn 用圆弧 A6 6；箭头三角：tip=end+dir 乘 3；底边两点=end-dir 乘 4 ± 法向量 n 乘 5（n=[-dir[1],dir[0]]）。
- 颜色：active '#fff'，其它 '#ffffff55'；描边宽 3.5。

### 5.4 文本/时间/金额格式（REQ-WEB-077）

- 见 §1.1 表格；所有格式为纯函数、确定性、无 Intl.DateTimeFormat；money 例外（toLocaleString）。

### 5.5 demo 停靠点排序（REQ-WEB-110）

- order(ws)：递归全排列所有停靠点；对每个排列累计 at→w1→…→wk→job 的欧氏距离（经纬度差 hypot，非大地距离）；取最小者；k 个停靠点共 k! 种排列（k<=3 默认数据）。

## 6. 平台差异与默认值

| 项 | Windows | macOS | Linux | 浏览器/IOS | 依据 |
|---|---|---|---|---|---|
| 页面服务 | 同一 server（Node/Go）静态服务 | 同 | 同 | 同 | SB:2406-2735 |
| setup 页 | launcher 同端口提供（目录示例 D:/SteamLibrary/...） | launcher | launcher | 同 | LAUNCH:626-680 |
| 打开浏览器 | openBrowser（系统默认） | open | xdg-open | 无 | LAUNCH:734-738 |
| Wake Lock | 非安全上下文→video 回退 | 同 | 同 | iOS 视频自动播放策略不同 | AJ:1239-1249 |
| 振动 | 有硬件时 vibrate | 无振动（可选调用） | 视设备 | 同 | AJ 各 vibrate |
| 全屏 | 支持 | 支持 | 支持 | iOS 部分不支持元素全屏 | AJ:360 |
| PWA 安装 | Chrome/Edge | Chrome | Chrome | iOS 用 apple meta | REQ-WEB-005 |
| 原生对话框 | prompt/confirm/alert | 同 | 同 | 样式不同 | AJ:345,581,777,781 |
| 默认值 | settings 缺失→imperial/night/auto 系列 | 同 | 同 | 同 | §2.6 |

## 7. 未决问题（P2 评审需确认）

1. **REQ-BUG-2 字段命名**：pos.h 改为真北 bearing 后，state 回退路径用哪个字段（新增 state.posBearing？或继续读 ch['truck.world.placement'] 但改为服务端修正后的值）？需与 REQ-UIAPI/REQ-TEL 统一。
2. **REQ-BUG-1 修复归属**：subpixelPositioning:true 属前端资产修复；Go P4 不重写浏览器 UI（D2 决策），需确认由谁在哪个阶段改 web 资产（P2 TS 重实现 or P5 修复轮）。
3. **连接页/setup 页是否纳入覆盖范围**：当前不在 coverage-scope（HTML 内联脚本），需求已写但无测试；是否 P2 为其补浏览器测试（Playwright/jsdom）。
4. **PWA 是否要求 HTTPS 场景**：局域网 http 下无法安装 PWA/无 wake lock；是否需要 Go 版提供自签名 HTTPS 选项（影响 REQ-WEB-005/079）。
5. **语言/i18n**：确认保持英文 only（当前实现），Go 版不新增 i18n。
6. **货币格式 locale**：money() 依赖浏览器 locale；P5 对照是否固定 locale 或允许分组符差异。
7. **demo.js 是否保留**：若 Go 版删除 demo.js，REQ-WEB-110 转为可选资产需求；需用户确认。
8. **清理项（REQ-WEB-120）**：哪些死代码/防御分支在 Go 版保持/删除。
9. **REQ-WEB-025/026 的回归测试形态**：P5 用浏览器自动化（Playwright）还是 MapLibre 桩注入；需与 P5 计划统一。

## 8. 关联需求

| 关联域 | 关系 |
|---|---|
| REQ-UIAPI | 本域消费的全部 HTTP/WS 契约的权威定义；§2.3/§2.4/§2.7 为其客户端视图 |
| REQ-TEL | ch 键语义/帧率/断线降级（§2.9） |
| REQ-MAP | 瓦片/sprite 生成与 DLC 守卫（REQ-WEB-014） |
| REQ-NAV | route.steps/timing/nav/restPlan/语音短语的语义与单位（REQ-WEB-050..059 引用） |
| REQ-SUG | suggestion 字段与接受/忽略语义（REQ-WEB-045） |
| REQ-PLAT | 设备端语音引擎/系统浏览器/Piper（REQ-WEB-078 的设备侧） |
| REQ-LAUNCH | setup 步骤流、端口交接、二次启动（REQ-WEB-100..102） |
| REQ-BUG-1/2 | 缺陷修复需求（REQ-WEB-025/026 为其 web 侧契约） |
| REQ-NFR | 帧率/启动/内存等非功能指标（本域仅登记渲染更新效率 REQ-WEB-121） |

## 9. 评审检查清单（供 lead/P2 交叉评审）

- [ ] 每个页面/交互/DOM 行为在本文有 REQ；
- [ ] 每个 REQ 有依据行号与至少一条 P1-WP8 测试映射（或明确标注无测试原因）；
- [ ] §2 数据契约与 REQ-UIAPI 草案逐字段核对一致；
- [ ] 缺陷 REQ-WEB-025/026 与 03-known-defects.md 描述一致；
- [ ] 未决问题（§7）在 P2 评审中逐项结论化；
- [ ] 清理候选（REQ-WEB-120）决定去留并回填。
