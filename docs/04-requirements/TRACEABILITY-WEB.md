# TRACEABILITY-WEB — REQ-WEB ↔ P1-WP8 测试 ↔ 源码 追踪矩阵

| 项目 | 值 |
|---|---|
| 状态 | **P2 修订版 v0.2（2026-12-03，web agent）** — task-109 收口 P1-009/012/013/017；本表 §5 记录修订 |
| 对应需求 | docs/refactor/04-requirements/REQ-WEB.md（90 条 REQ） |
| P1 测试 | src/packages/apps/codriver/tests/web/：8 个测试文件 / 137 个用例（全部通过、无 flaky） |
| 规则 | 每条 REQ 至少映射 1 个测试（无测试者列入 §3 缺口并注明负责方）；P1-WP8 每个用例均映射到 REQ（无悬空项）；P3 起的 Go 测试名回填（TBD-WEB-xxx 为计划 ID，P3 固化） |

## 1. P1-WP8 测试用例 → REQ 映射

> 文件路径相对 src/packages/apps/codriver/tests/web/；用例按文件内顺序编号。

| # | 文件 | describe 组 | 用例 | 覆盖 REQ |
|---|---|---|---|---|
| 1 | app-comms | websocket messages | handles every message type | REQ-WEB-091, REQ-WEB-076, REQ-WEB-045, REQ-WEB-054, REQ-WEB-097, REQ-WEB-017, REQ-WEB-078, REQ-WEB-056, REQ-WEB-095, REQ-WEB-080 |
| 2 | app-comms | websocket messages | reconnects after the socket closes | REQ-WEB-090, REQ-WEB-096 |
| 3 | app-comms | websocket messages | api reports an unreachable server | REQ-WEB-093, REQ-WEB-095 |
| 4 | app-comms | voice output | does nothing when speech synthesis is unavailable | REQ-WEB-078 |
| 5 | app-comms | voice output | speaks with voices, urgency, clamps and the device opt-out | REQ-WEB-078 |
| 6 | app-comms | keep the screen awake | falls back to a looping muted video without a wake lock | REQ-WEB-079 |
| 7 | app-comms | keep the screen awake | uses the Screen Wake Lock API on a secure page | REQ-WEB-079 |
| 8 | app-comms | private-mode storage and missed branches | loads when localStorage throws on read | REQ-WEB-035, REQ-WEB-097 |
| 9 | app-comms | private-mode storage and missed branches | survives localStorage throwing on write | REQ-WEB-035 |
| 10 | app-comms | private-mode storage and missed branches | confirm=false keeps the customized layout | REQ-WEB-037, REQ-WEB-067 |
| 11 | app-comms | private-mode storage and missed branches | junction chained branch with after direction 0 and missing next distance | REQ-WEB-051, REQ-WEB-047 |
| 12 | app-comms | private-mode storage and missed branches | stop markers and menus for a final non-job stop | REQ-WEB-044 |
| 13 | app-comms | private-mode storage and missed branches | search result without detail and unknown suggestion kinds | REQ-WEB-042, REQ-WEB-045 |
| 14 | app-comms | private-mode storage and missed branches | route line smoothing handles duplicate points | REQ-WEB-053 |
| 15 | app-comms | private-mode storage and missed branches | prompt with a picked name reuses it for the favourite | REQ-WEB-043, REQ-WEB-057 |
| 16 | app-comms | private-mode storage and missed branches | render with a position but no fix yet and paused badge | REQ-WEB-096, REQ-WEB-022 |
| 17 | app-comms | private-mode storage and missed branches | renderPlace with an unknown kind and no current state | REQ-WEB-081 |
| 18 | app-comms | private-mode storage and missed branches | theme cycling with a missing theme value and renderSettings without settings | REQ-WEB-076, REQ-WEB-071 |
| 19 | app-comms | private-mode storage and missed branches | window labels show the close side when open | REQ-WEB-081 |
| 20 | app-edge | server api edge cases | real api() handles bodies and body-less GETs | REQ-WEB-093, REQ-WEB-122 |
| 21 | app-edge | menu wiring | add button, navigate and replace handlers | REQ-WEB-034, REQ-WEB-033, REQ-WEB-037 |
| 22 | app-edge | menu wiring | tapping the final stop marker names the destination | REQ-WEB-044 |
| 23 | app-edge | defensive render branches | render without channels, nav next or speed | REQ-WEB-091, REQ-WEB-022, REQ-WEB-096 |
| 24 | app-edge | defensive render branches | renderPlace rest with engine running asks for engine off first | REQ-WEB-081 |
| 25 | app-edge | defensive render branches | "arrive not before" with no current value | REQ-WEB-057 |
| 26 | app-edge | defensive render branches | radio label follows the stored state | REQ-WEB-081 |
| 27 | app-edge | defensive render branches | rest suggestions also work when a state exists | REQ-WEB-045, REQ-WEB-058 |
| 28 | app-edge | defensive render branches | junction lead time fallbacks | REQ-WEB-051 |
| 29 | app-edge | defensive render branches | smoothRouteLine survives a line that ends where it starts | REQ-WEB-053 |
| 30 | app-edge | defensive render branches | settings step survives an output without a unit element | REQ-WEB-073, REQ-WEB-120 |
| 31 | app-map | page load data | standard-sized sprites need no scaling and are applied to the style | REQ-WEB-013 |
| 32 | app-map | page load data | misspelled sprites are scaled to a common visual size | REQ-WEB-013 |
| 33 | app-map | page load data | fetch failures leave the dashboard usable | REQ-WEB-006, REQ-WEB-013, REQ-WEB-015, REQ-WEB-094 |
| 34 | app-map | page load data | stored device settings shape the first screen | REQ-WEB-035, REQ-WEB-034, REQ-WEB-097 |
| 35 | app-map | page load data | city labels show and hide by zoom and rank | REQ-WEB-015 |
| 36 | app-map | page load data | reloadMapData refetches tiles and city labels, keeping the camera | REQ-WEB-017 |
| 37 | app-map | map interaction | stopFollow switches to north-up and keeps the button in sync | REQ-WEB-030, REQ-WEB-023 |
| 38 | app-map | map interaction | map events: drag/rotate stop following, pinch zoom marks a manual junction zoom | REQ-WEB-030, REQ-WEB-031, REQ-WEB-047 |
| 39 | app-map | map interaction | map buttons fold, panel, recenter, orient and theme | REQ-WEB-034, REQ-WEB-076, REQ-WEB-037, REQ-WEB-046 |
| 40 | app-map | map interaction | long press / movement / tap on the map | REQ-WEB-032, REQ-WEB-047 |
| 41 | app-map | map interaction | tap on the map with a running route offers "add as stop" | REQ-WEB-033 |
| 42 | app-map | map interaction | routeToPicked posts the point with the right mode and surfaces errors | REQ-WEB-033, REQ-WEB-093 |
| 43 | app-map | map interaction | stop markers get pins/flags and hold/tap behaviour | REQ-WEB-044 |
| 44 | app-map | smooth camera | camFix measures velocity and handles teleports and stale fixes | REQ-WEB-021, REQ-WEB-024 |
| 45 | app-map | smooth camera | camFrame follows, eases and handles gestures/navigation | REQ-WEB-022, REQ-WEB-020, REQ-WEB-027 |
| 46 | app-map | smooth camera | gestureEnd keeps the user zoom only while following | REQ-WEB-023 |
| 47 | app-map | junction view | leaves the banner alone without a navigation | REQ-WEB-051, REQ-WEB-050 |
| 48 | app-map | junction view | zooms in before a turn and shows the banner progress | REQ-WEB-051, REQ-WEB-052 |
| 49 | app-map | junction view | does not zoom for plain continues, far junctions, off-route states or disabled auto-zoom | REQ-WEB-051 |
| 50 | app-map | junction view | vibration respects speed, config and the time window | REQ-WEB-051 |
| 51 | app-map | junction view | manual zoom and lane banner rules | REQ-WEB-051, REQ-WEB-052 |
| 52 | app-map | route rendering | smoothRouteLine simplifies and rounds the line | REQ-WEB-053 |
| 53 | app-map | route rendering | applyRouteLine updates the route source | REQ-WEB-053 |
| 54 | app-map | route rendering | showRoute toggles the navigating class, markers and banner | REQ-WEB-054, REQ-WEB-017, REQ-WEB-016 |
| 55 | app-map | route rendering | reloadMapData / theme switching keeps camera and updates meta colour | REQ-WEB-016, REQ-WEB-027 |
| 56 | app-map | reverse camera | opens on reverse and closes when leaving it | REQ-WEB-080 |
| 57 | app-pure | formatting helpers | fmtSpeed / speedUnit / imperial react to the units setting | REQ-WEB-077 |
| 58 | app-pure | formatting helpers | fmtDist handles null, imperial feet/miles and metric m/km | REQ-WEB-077 |
| 59 | app-pure | formatting helpers | fmtDur / fmtDurShort / money | REQ-WEB-077 |
| 60 | app-pure | formatting helpers | direction arrows and texts | REQ-WEB-050 |
| 61 | app-pure | formatting helpers | branch paths for every branch type | REQ-WEB-052 |
| 62 | app-pure | formatting helpers | laneSvg / renderLanes handle all hide/show branches | REQ-WEB-052, REQ-WEB-121 |
| 63 | app-pure | formatting helpers | junctionInfo covers direction/lane/busy branches | REQ-WEB-051 |
| 64 | app-pure | formatting helpers | geoMetres / bearingOf / speedZoom / angleDiff | REQ-WEB-020, REQ-WEB-026 |
| 65 | app-pure | formatting helpers | iconSize and applyIconSizes | REQ-WEB-013 |
| 66 | app-pure | formatting helpers | mapStyle builds a full style for day and night | REQ-WEB-011, REQ-WEB-012, REQ-WEB-014 |
| 67 | app-pure | formatting helpers | clock formatting | REQ-WEB-077, REQ-WEB-057 |
| 68 | app-pure | formatting helpers | restAllowance explains the rest budget | REQ-WEB-045, REQ-WEB-058, REQ-WEB-081 |
| 69 | app-pure | formatting helpers | eventsHtml renders event names and money | REQ-WEB-059 |
| 70 | app-pure | formatting helpers | isSpeeding respects tolerance, units and the enable switch | REQ-WEB-064, REQ-WEB-077 |
| 71 | app-pure | formatting helpers | esc escapes HTML | REQ-WEB-042, REQ-WEB-059 |
| 72 | app-pure | formatting helpers | get reads nested settings paths | REQ-WEB-071 |
| 73 | app-pure | formatting helpers | store falls back when localStorage throws | REQ-WEB-035 |
| 74 | app-ui | live state rendering | renders connection, job, place, widgets and navigation | REQ-WEB-096, REQ-WEB-050, REQ-WEB-055, REQ-WEB-091, REQ-WEB-057, REQ-WEB-081 |
| 75 | app-ui | live state rendering | navigates with "then" text and roundabout wording | REQ-WEB-050, REQ-WEB-051 |
| 76 | app-ui | live state rendering | speeding warning buzzes at most every 15 s | REQ-WEB-064, REQ-WEB-077 |
| 77 | app-ui | live state rendering | renderJob fills every timing variant | REQ-WEB-057 |
| 78 | app-ui | live state rendering | renderPlace shows the Enter helper, engine-off and refuel states | REQ-WEB-081, REQ-WEB-080 |
| 79 | app-ui | live state rendering | action helper buttons send the right game input | REQ-WEB-081, REQ-WEB-092 |
| 80 | app-ui | live state rendering | "arrive not before" dialog parses times and clears them | REQ-WEB-057 |
| 81 | app-ui | suggestions and favourites | renders fuel/rest/service suggestions with detours | REQ-WEB-045 |
| 82 | app-ui | suggestions and favourites | favourites rows: go, add to route, remove and widget list | REQ-WEB-043 |
| 83 | app-ui | suggestions and favourites | favourite save dialog | REQ-WEB-043, REQ-WEB-092 |
| 84 | app-ui | search | debounces, renders result kinds and moves the map | REQ-WEB-042, REQ-WEB-033 |
| 85 | app-ui | search | toggleSearch shows/hides and focuses the input | REQ-WEB-042 |
| 86 | app-ui | settings screen | renders every tab and reacts to every control type | REQ-WEB-072, REQ-WEB-073, REQ-WEB-071, REQ-WEB-121 |
| 87 | app-ui | settings screen | voice tab: test button, device checkbox, voice list and PC select | REQ-WEB-075, REQ-WEB-078 |
| 88 | app-ui | settings screen | settings applied while the sheet is open re-render it; editing skips the layout | REQ-WEB-074, REQ-WEB-062 |
| 89 | app-ui | settings screen | settings sheet opens from the button and close buttons close sheets | REQ-WEB-046, REQ-WEB-034 |
| 90 | app-ui | display toggles and global handlers | fullscreen enter and exit | REQ-WEB-036 |
| 91 | app-ui | display toggles and global handlers | wiper state follows the reported state only after it settles | REQ-WEB-082, REQ-WEB-081 |
| 92 | app-ui | display toggles and global handlers | game controls press, hold and special behaviours | REQ-WEB-081, REQ-WEB-092 |
| 93 | app-ui | display toggles and global handlers | document-level gestures are blocked outside form fields | REQ-WEB-041 |
| 94 | app-ui | display toggles and global handlers | presses the parking camera button and uses data-press wiring | REQ-WEB-092, REQ-WEB-080 |
| 95 | app-ui | display toggles and global handlers | toast times out and can be replaced | REQ-WEB-095 |
| 96 | demo | fake API | serves settings, favourites, cities and sprites | REQ-WEB-110, REQ-WEB-003 |
| 97 | demo | fake API | manages stops, routes and suggestions | REQ-WEB-110 |
| 98 | demo | fake API | removes every stop and recalculates from scratch | REQ-WEB-110 |
| 99 | demo | fake WebSocket | sends hello then periodic states | REQ-WEB-110, REQ-WEB-091 |
| 100 | demo | fake WebSocket | ?drive adds a moving position | REQ-WEB-110, REQ-WEB-022 |
| 101 | demo | fake WebSocket | ?here variants expose the action prompt places | REQ-WEB-110, REQ-WEB-081 |
| 102 | demo | fake WebSocket | ?early shows an early arrival, ?theme picks the theme | REQ-WEB-110, REQ-WEB-076 |
| 103 | demo | fake WebSocket | reads saved demo layouts from localStorage | REQ-WEB-110 |
| 104 | demo | demo mode with the real dashboard | serves settings, routes and live state to app.js | REQ-WEB-110, REQ-WEB-097, REQ-WEB-003 |
| 105 | smoke | smoke | loads widgets.js + app.js | REQ-WEB-002, REQ-WEB-008, REQ-WEB-010, REQ-WEB-097, REQ-WEB-001 |
| 106 | widgets | widget catalogue | creates every widget and renders its html | REQ-WEB-060, REQ-WEB-070, REQ-WEB-068 |
| 107 | widgets | widget catalogue | updates every widget from live state variants | REQ-WEB-064, REQ-WEB-065, REQ-WEB-068 |
| 108 | widgets | widget catalogue | trip card handles routes, stops and progress | REQ-WEB-065, REQ-WEB-054, REQ-WEB-121 |
| 109 | widgets | widget catalogue | delivery card covers statuses, timeline and cargo damage | REQ-WEB-065, REQ-WEB-055, REQ-WEB-057, REQ-WEB-121 |
| 110 | widgets | widget catalogue | other cards and gauges render their data | REQ-WEB-058, REQ-WEB-059, REQ-WEB-065, REQ-WEB-069, REQ-WEB-080 |
| 111 | widgets | widget catalogue | failing widget updates are contained | REQ-WEB-063, REQ-WEB-064 |
| 112 | widgets | plain buttons and controls | runs every stop/navigation/delivery button | REQ-WEB-066, REQ-WEB-092 |
| 113 | widgets | plain buttons and controls | taps every car control and updates their LEDs | REQ-WEB-066, REQ-WEB-081 |
| 114 | widgets | layout and customize mode | layout keys follow screen size and orientation | REQ-WEB-061 |
| 115 | widgets | layout and customize mode | default layout filters unknown buttons and currentLayout prefers saved layouts | REQ-WEB-061 |
| 116 | widgets | layout and customize mode | mounting uses the saved layout, skips duplicates and resizes on orientation change | REQ-WEB-062, REQ-WEB-027, REQ-WEB-061 |
| 117 | widgets | layout and customize mode | edit mode saves the layout and rebuilds the drawer | REQ-WEB-037, REQ-WEB-038, REQ-WEB-067 |
| 118 | widgets | layout and customize mode | adds widgets from the drawer and marks the allowed zones | REQ-WEB-038, REQ-WEB-040, REQ-WEB-067 |
| 119 | widgets | layout and customize mode | drag moves widgets between zones and restores dropped ones | REQ-WEB-039 |
| 120 | widgets | layout and customize mode | pointer handling in customize mode: zone taps, widget drags and drawer cards | REQ-WEB-040, REQ-WEB-039 |
| 121 | widgets | remaining defensive branches | updates widgets when telemetry channels are missing | REQ-WEB-064 |
| 122 | widgets | remaining defensive branches | side-zone variants of clock and telltales | REQ-WEB-061, REQ-WEB-068 |
| 123 | widgets | remaining defensive branches | trip and delivery cards tolerate sparse data | REQ-WEB-065, REQ-WEB-055, REQ-WEB-058 |
| 124 | widgets | remaining defensive branches | events list handles sparse entries | REQ-WEB-059, REQ-WEB-121 |
| 125 | widgets | remaining defensive branches | speeding helper handles missing settings, tolerance and metric units | REQ-WEB-064, REQ-WEB-077 |
| 126 | widgets | remaining defensive branches | suggestion button errors are surfaced for fuel and service too | REQ-WEB-066, REQ-WEB-045 |
| 127 | widgets | remaining defensive branches | mountLayout tolerates a zone missing from the saved layout | REQ-WEB-062, REQ-WEB-061 |
| 128 | widgets | remaining defensive branches | saveLayout falls back when no layouts were stored yet | REQ-WEB-067 |
| 129 | widgets | remaining defensive branches | previews survive widgets that cannot render yet | REQ-WEB-038, REQ-WEB-063 |
| 130 | widgets | remaining defensive branches | drag branches: re-insertion, side ordering and restoring a removed placeholder | REQ-WEB-039 |
| 131 | widgets | remaining defensive branches | drawer card taps pick and unpick the same widget | REQ-WEB-040, REQ-WEB-038 |
| 132 | widgets | last widget branches | trip arrival time shows the clock time zone | REQ-WEB-065, REQ-WEB-057 |
| 133 | widgets | last widget branches | speeding tolerance falls back and works in metric | REQ-WEB-064, REQ-WEB-077 |
| 134 | widgets | last widget branches | closing a drag reopens the drawer it started from | REQ-WEB-039 |
| 135 | widgets | last widget branches | a pointercancel clears the pending card tap | REQ-WEB-040 |
| 136 | widgets | isSpeeding fallback | evaluates the speed fallback when the limit is known | REQ-WEB-064, REQ-WEB-077 |
| 137 | widgets | pointer up early return | a pointerup far from the press point counts as movement | REQ-WEB-040 |

**合计**：8 个测试文件、137 个用例（另 3 个 helper 文件不产生行为断言：helpers/harness.ts、helpers/fixtures.ts、helpers/uncovered.mjs）。每个用例至少映射 1 条 REQ，无悬空用例。

## 2. REQ → 源码 → P1 测试 → P3 计划 追踪表

> P1 列列出覆盖该 REQ 的测试组（文件::describe，括号内用例数）；P3 计划 ID 在 P3 阶段固化，编号不复用。

| REQ | 标题 | 源码依据 | P1-WP8 测试映射 | P3 计划测试 | 状态 |
|---|---|---|---|---|---|
| REQ-WEB-001 | index 文档/视口/PWA 元数据 | IDX:1-14、IDX:15、SB:2726-2735、AJ:832-833。 | smoke::smoke (1) | TBD-WEB-001a | ✅ |
| REQ-WEB-002 | 页面结构、DOM id 与脚本加载顺序 | IDX:23-159、AJ:1-1261、WJ:1-776。 | smoke::smoke (1) | TBD-WEB-002a | ✅ |
| REQ-WEB-003 | ?demo 条件加载 demo.js | IDX:157、DJ:1-131。 | demo::fake API (1)；demo::demo mode with the real dashboard (1) | TBD-WEB-003a、TBD-WEB-003b | ✅ |
| REQ-WEB-004 | 静态资源与 MIME/缓存/403 契约（服务端） | SB:59-66、SB:2406-2427、SB:2489-2511、SB:2718-2735。 | 无 | TBD-WEB-004a | ❌ |
| REQ-WEB-005 | PWA manifest 与安装体验 | MAN:1-12、IDX:6-12、CON:39-42。 | 无 | TBD-WEB-005a | ❌ |
| REQ-WEB-006 | 无 Service Worker/离线降级 | AJ:172-186、AJ:277-289、AJ:1186、AJ:1160-1165、SB:2415-2427、SET:68-77、CON:66-86。 | app-map::page load data (1) | TBD-WEB-006a | ✅ |
| REQ-WEB-007 | 语言与本地化（English only） | IDX:1-8、AJ:37、全部 UI 字符串。 | 无 | TBD-WEB-007a | ❌ |
| REQ-WEB-008 | 浏览器基线与经典脚本约束 | IDX:156-159、WJ:6、AJ 全文引用。 | smoke::smoke (1) | TBD-WEB-008a | ✅ |
| REQ-WEB-010 | MapLibre 初始化参数与交互禁用 | AJ:253-267、AJ:483-486 等。 | smoke::smoke (1) | TBD-WEB-010a | ✅ |
| REQ-WEB-011 | 地图 style source/layer 契约 | AJ:193-251、AJ:613-616、AJ:651。 | app-pure::formatting helpers (1) | TBD-WEB-011a | ✅ |
| REQ-WEB-012 | 道路/区域/路线 paint 公式 | AJ:197-237。 | app-pure::formatting helpers (1) | TBD-WEB-012a | ✅ |
| REQ-WEB-013 | sprite 图标尺寸归一化 | AJ:163-191。 | app-map::page load data (3)；app-pure::formatting helpers (1) | TBD-WEB-013a、TBD-WEB-013b、TBD-WEB-013c | ✅ |
| REQ-WEB-014 | 瓦片与 sprite URL 契约 | AJ:229-232、SB:2489-2511、SB:2720-2725。 | app-pure::formatting helpers (1) | TBD-WEB-014a | ✅ |
| REQ-WEB-015 | 城市标签 Marker 显示规则 | AJ:275-305。 | app-map::page load data (2) | TBD-WEB-015a、TBD-WEB-015b | ✅ |
| REQ-WEB-016 | 主题样式与 auto/day/night | AJ:368-378、AJ:824-837、AJ:981-1090（theme 段）。 | app-map::route rendering (2) | TBD-WEB-016a、TBD-WEB-016b | ✅ |
| REQ-WEB-017 | mapdata 重建（style 重建+相机恢复） | AJ:290-297、AJ:1183。 | app-comms::websocket messages (1)；app-map::page load data (1)；app-map::route rendering (1) | TBD-WEB-017a、TBD-WEB-017b、TBD-WEB-017c | ✅ |
| REQ-WEB-020 | 相机状态模型与速度→zoom | AJ:390-404。 | app-map::smooth camera (1)；app-pure::formatting helpers (1) | TBD-WEB-020a、TBD-WEB-020b | ✅ |
| REQ-WEB-021 | camFix 位置/速度测量 | AJ:406-429、AJ:1171。 | app-map::smooth camera (1) | TBD-WEB-021a | ✅ |
| REQ-WEB-022 | camFrame 预测/平滑/zoom/pitch/padding | AJ:430-468。 | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-map::smooth camera (1)；demo::fake WebSocket (1) | TBD-WEB-022a、TBD-WEB-022b、TBD-WEB-022c | ✅ |
| REQ-WEB-023 | 跟随即手势缩放偏移 | AJ:269-274、AJ:307-317、AJ:469-486、AJ:335。 | app-map::map interaction (1)；app-map::smooth camera (1) | TBD-WEB-023a、TBD-WEB-023b | ✅ |
| REQ-WEB-024 | truck marker 定义与每帧更新 | AJ:269-273、AJ:428、AJ:441。 | app-map::smooth camera (1) | TBD-WEB-024a | ✅ |
| REQ-WEB-025 | REQ-BUG-1 子像素定位修复 | 03-known-defects.md §REQ-BUG-1；AJ:270-273；AJ:464。 | 无 | TBD-WEB-025a | ❌ |
| REQ-WEB-026 | REQ-BUG-2 客户端 bearing 契约 | 03-known-defects.md §REQ-BUG-2；AJ:378-383、AJ:685、AJ:1171。 | app-pure::formatting helpers (1) | TBD-WEB-026a | ⚠ |
| REQ-WEB-027 | 地图尺寸变化与相机恢复 | AJ:329、AJ:593、AJ:661、AJ:726、WJ:544、WJ:594、WJ:661、WJ:727。 | app-map::smooth camera (1)；app-map::route rendering (1)；widgets::layout and customize mode (1) | TBD-WEB-027a、TBD-WEB-027b、TBD-WEB-027c | ✅ |
| REQ-WEB-030 | 拖拽/旋转停止跟随 | AJ:307-315。 | app-map::map interaction (2) | TBD-WEB-030a、TBD-WEB-030b | ✅ |
| REQ-WEB-031 | 手势缩放→手动 junction | AJ:316-317、AJ:126。 | app-map::map interaction (1) | TBD-WEB-031a | ✅ |
| REQ-WEB-032 | 长按/右键点选菜单 | AJ:488-513。 | app-map::map interaction (1) | TBD-WEB-032a | ✅ |
| REQ-WEB-033 | 点选菜单动作与 routeToPicked | AJ:514-533、AJ:524。 | app-edge::menu wiring (1)；app-map::map interaction (2)；app-ui::search (1) | TBD-WEB-033a、TBD-WEB-033b、TBD-WEB-033c | ✅ |
| REQ-WEB-034 | 地图按钮组 | AJ:318-353。 | app-edge::menu wiring (1)；app-map::page load data (1)；app-map::map interaction (1)；app-ui::settings screen (1) | TBD-WEB-034a、TBD-WEB-034b、TBD-WEB-034c | ✅ |
| REQ-WEB-035 | 面板/按钮折叠持久化 | AJ:5-8、AJ:320-330。 | app-comms::private-mode storage and missed branches (2)；app-map::page load data (1)；app-pure::formatting helpers (1) | TBD-WEB-035a、TBD-WEB-035b、TBD-WEB-035c | ✅ |
| REQ-WEB-036 | 全屏切换 | AJ:358-360、AJ:1141。 | app-ui::display toggles and global handlers (1) | TBD-WEB-036a | ✅ |
| REQ-WEB-037 | 编辑模式进入/退出与布局保存 | WJ:586-594、WJ:546-558、AJ:340-342、AJ:1140。 | app-comms::private-mode storage and missed branches (1)；app-edge::menu wiring (1)；app-map::map interaction (1)；widgets::layout and customize mode (1) | TBD-WEB-037a、TBD-WEB-037b、TBD-WEB-037c | ✅ |
| REQ-WEB-038 | 自定义抽屉（卡片/预览/高亮） | WJ:606-645。 | widgets::layout and customize mode (2)；widgets::remaining defensive branches (2) | TBD-WEB-038a、TBD-WEB-038b、TBD-WEB-038c | ✅ |
| REQ-WEB-039 | 拖拽排序与落点 | WJ:664-728。 | widgets::layout and customize mode (2)；widgets::remaining defensive branches (1)；widgets::last widget branches (1) | TBD-WEB-039a、TBD-WEB-039b、TBD-WEB-039c | ✅ |
| REQ-WEB-040 | 编辑模式指针手势（tap/hold/滑动） | WJ:730-776。 | widgets::layout and customize mode (2)；widgets::remaining defensive branches (1)；widgets::last widget branches (1)；widgets::pointer up early return (1) | TBD-WEB-040a、TBD-WEB-040b、TBD-WEB-040c | ✅ |
| REQ-WEB-041 | 页面级手势拦截 | AJ:1192-1200。 | app-ui::display toggles and global handlers (1) | TBD-WEB-041a | ✅ |
| REQ-WEB-042 | 搜索交互 | AJ:587-607、AJ:331、AJ:338、AJ:355-359。 | app-comms::private-mode storage and missed branches (1)；app-pure::formatting helpers (1)；app-ui::search (2) | TBD-WEB-042a、TBD-WEB-042b、TBD-WEB-042c | ✅ |
| REQ-WEB-043 | 收藏管理 | AJ:578-585、AJ:912-951、AJ:1259、WJ:443-447。 | app-comms::private-mode storage and missed branches (1)；app-ui::suggestions and favourites (2) | TBD-WEB-043a、TBD-WEB-043b、TBD-WEB-043c | ✅ |
| REQ-WEB-044 | 停靠点 marker 与移除菜单 | AJ:535-585。 | app-comms::private-mode storage and missed branches (1)；app-edge::menu wiring (1)；app-map::map interaction (1) | TBD-WEB-044a、TBD-WEB-044b、TBD-WEB-044c | ✅ |
| REQ-WEB-045 | 建议弹窗与接受/忽略 | AJ:953-973。 | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-pure::formatting helpers (1)；app-ui::suggestions and favourites (1)；widgets::remaining defensive branches (1) | TBD-WEB-045a、TBD-WEB-045b、TBD-WEB-045c | ✅ |
| REQ-WEB-046 | sheet 管理与关闭 | AJ:353、AJ:361-366。 | app-map::map interaction (1)；app-ui::settings screen (1) | TBD-WEB-046a、TBD-WEB-046b | ✅ |
| REQ-WEB-047 | 长按取消事件全集 | AJ:505-513。 | app-comms::private-mode storage and missed branches (1)；app-map::map interaction (2) | TBD-WEB-047a、TBD-WEB-047b、TBD-WEB-047c | ✅ |
| REQ-WEB-050 | 导航 banner | AJ:687-695。 | app-map::junction view (1)；app-pure::formatting helpers (1)；app-ui::live state rendering (2) | TBD-WEB-050a、TBD-WEB-050b、TBD-WEB-050c | ✅ |
| REQ-WEB-051 | junction 触发与自动缩放 | AJ:92-154、AJ:680-682。 | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-map::junction view (5)；app-pure::formatting helpers (1)；app-ui::live state rendering (1) | TBD-WEB-051a、TBD-WEB-051b、TBD-WEB-051c | ✅ |
| REQ-WEB-052 | 车道 SVG 与显示规则 | AJ:52-90。 | app-map::junction view (2)；app-pure::formatting helpers (2) | TBD-WEB-052a、TBD-WEB-052b、TBD-WEB-052c | ✅ |
| REQ-WEB-053 | 路线线平滑与 style 重放 | AJ:609-651、AJ:681-682。 | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-map::route rendering (2) | TBD-WEB-053a、TBD-WEB-053b、TBD-WEB-053c | ✅ |
| REQ-WEB-054 | showRoute 状态与停靠点 marker | AJ:653-661、AJ:1176-1178。 | app-comms::websocket messages (1)；app-map::route rendering (1)；widgets::widget catalogue (1) | TBD-WEB-054a、TBD-WEB-054b、TBD-WEB-054c | ✅ |
| REQ-WEB-055 | 行程/交付卡片与进度 | WJ:259-432。 | app-ui::live state rendering (1)；widgets::widget catalogue (1)；widgets::remaining defensive branches (1) | TBD-WEB-055a、TBD-WEB-055b、TBD-WEB-055c | ✅ |
| REQ-WEB-056 | 到达/过站提示 | AJ:1181、SB:2219-2258。 | app-comms::websocket messages (1) | TBD-WEB-056a | ✅ |
| REQ-WEB-057 | 时间/ETA/窗口输入 | AJ:754-822、AJ:773-792、WJ:334-336、WJ:363-409。 | app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-pure::formatting helpers (1)；app-ui::live state rendering (3)；widgets::widget catalogue (1)；widgets::last widget branches (1) | TBD-WEB-057a、TBD-WEB-057b、TBD-WEB-057c | ✅ |
| REQ-WEB-058 | 休息计划卡片 | WJ:304-316。 | app-edge::defensive render branches (1)；app-pure::formatting helpers (1)；widgets::widget catalogue (1)；widgets::remaining defensive branches (1) | TBD-WEB-058a、TBD-WEB-058b、TBD-WEB-058c | ✅ |
| REQ-WEB-059 | 事件列表 | WJ:433-442、WJ:575-582。 | app-pure::formatting helpers (2)；widgets::widget catalogue (1)；widgets::remaining defensive branches (1) | TBD-WEB-059a、TBD-WEB-059b、TBD-WEB-059c | ✅ |
| REQ-WEB-060 | Widget 模型与 52 个目录 | WJ:143-505。 | widgets::widget catalogue (1) | TBD-WEB-060a | ✅ |
| REQ-WEB-061 | 四区布局与默认布局 | WJ:116-120、WJ:507-527。 | widgets::layout and customize mode (3)；widgets::remaining defensive branches (2) | TBD-WEB-061a、TBD-WEB-061b、TBD-WEB-061c | ✅ |
| REQ-WEB-062 | mountLayout 规则 | WJ:528-545。 | app-ui::settings screen (1)；widgets::layout and customize mode (1)；widgets::remaining defensive branches (1) | TBD-WEB-062a、TBD-WEB-062b、TBD-WEB-062c | ✅ |
| REQ-WEB-063 | createWidget/updateWidgets 契约 | WJ:546-564。 | widgets::widget catalogue (1)；widgets::remaining defensive branches (1) | TBD-WEB-063a、TBD-WEB-063b | ✅ |
| REQ-WEB-064 | 仪表类 widget 数据契约 | WJ:143-256、WJ:559-582。 | app-pure::formatting helpers (1)；app-ui::live state rendering (1)；widgets::widget catalogue (2)；widgets::remaining defensive branches (2)；widgets::last widget branches (1)；widgets::isSpeeding fallback (1) | TBD-WEB-064a、TBD-WEB-064b、TBD-WEB-064c | ✅ |
| REQ-WEB-065 | 卡片类 widget 数据契约 | WJ:258-452。 | widgets::widget catalogue (4)；widgets::remaining defensive branches (1)；widgets::last widget branches (1) | TBD-WEB-065a、TBD-WEB-065b、TBD-WEB-065c | ✅ |
| REQ-WEB-066 | 普通按钮与车辆控制 widget | WJ:62-96、WJ:454-503、AJ:847-911。 | widgets::plain buttons and controls (2)；widgets::remaining defensive branches (1) | TBD-WEB-066a、TBD-WEB-066b、TBD-WEB-066c | ✅ |
| REQ-WEB-067 | 布局持久化与回传 | WJ:595-605、AJ:344-352、SB:2564-2570。 | app-comms::private-mode storage and missed branches (1)；widgets::layout and customize mode (2)；widgets::remaining defensive branches (1) | TBD-WEB-067a、TBD-WEB-067b、TBD-WEB-067c | ✅ |
| REQ-WEB-068 | 警告灯（12 项） | WJ:98-112、WJ:246-255、CSS:167。 | widgets::widget catalogue (2)；widgets::remaining defensive branches (1) | TBD-WEB-068a、TBD-WEB-068b、TBD-WEB-068c | ✅ |
| REQ-WEB-069 | 损坏详情 toast | WJ:214、WJ:565-570。 | widgets::widget catalogue (1) | TBD-WEB-069a | ✅ |
| REQ-WEB-070 | 图标库与 icon() 回退 | WJ:8-60。 | widgets::widget catalogue (1) | TBD-WEB-070a | ✅ |
| REQ-WEB-071 | settings 客户端视图（schema/默认值权威=REQ-UIAPI §2.2） | AJ:10-23、AJ:981-983、WJ:513-545、SB:78-135。 | app-comms::private-mode storage and missed branches (1)；app-pure::formatting helpers (1)；app-ui::settings screen (1) | TBD-WEB-071a、TBD-WEB-071b、TBD-WEB-071c | ✅ |
| REQ-WEB-072 | 设置页框架（7 tab） | AJ:980-1096。 | app-ui::settings screen (1) | TBD-WEB-072a | ✅ |
| REQ-WEB-073 | 设置控件类型与保存防抖 | AJ:984-1122。 | app-edge::defensive render branches (1)；app-ui::settings screen (1) | TBD-WEB-073a、TBD-WEB-073b | ✅ |
| REQ-WEB-074 | settings 保存/应用/广播 | AJ:1144-1156、AJ:1180、SB:2564-2570。 | app-ui::settings screen (1) | TBD-WEB-074a | ✅ |
| REQ-WEB-075 | 设置页动态数据（mapdlc/voices/test） | AJ:1123-1142。 | app-ui::settings screen (1) | TBD-WEB-075a | ✅ |
| REQ-WEB-076 | 主题切换（auto/day/night） | AJ:368-378、AJ:824-837、AJ:1149-1156。 | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1)；app-map::map interaction (1)；demo::fake WebSocket (1) | TBD-WEB-076a、TBD-WEB-076b、TBD-WEB-076c | ✅ |
| REQ-WEB-077 | 单位换算与显示格式 | AJ:19-43、AJ:754-769、WJ:143-256、WJ:571-574。 | app-pure::formatting helpers (5)；app-ui::live state rendering (1)；widgets::remaining defensive branches (1)；widgets::last widget branches (1)；widgets::isSpeeding fallback (1) | TBD-WEB-077a、TBD-WEB-077b、TBD-WEB-077c | ✅ |
| REQ-WEB-078 | 语音（Web Speech） | AJ:1202-1215、AJ:1136-1139、AJ:1184、AJ:1204。 | app-comms::websocket messages (1)；app-comms::voice output (2)；app-ui::settings screen (1) | TBD-WEB-078a、TBD-WEB-078b、TBD-WEB-078c | ✅ |
| REQ-WEB-079 | 屏幕常亮（wake lock/video） | AJ:1217-1257、AJ:1255-1257。 | app-comms::keep the screen awake (2) | TBD-WEB-079a、TBD-WEB-079b | ✅ |
| REQ-WEB-080 | 倒车影像辅助 | AJ:839-845、IDX:141-146、AJ:910。 | app-comms::websocket messages (1)；app-map::reverse camera (1)；app-ui::live state rendering (1)；app-ui::display toggles and global handlers (1)；widgets::widget catalogue (1) | TBD-WEB-080a、TBD-WEB-080b、TBD-WEB-080c | ✅ |
| REQ-WEB-081 | 特殊控制（引擎/收音机/雨刷/车窗） | AJ:741-752、AJ:847-911、WJ:869-897。 | app-comms::private-mode storage and missed branches (2)；app-edge::defensive render branches (2)；app-pure::formatting helpers (1)；app-ui::live state rendering (3)；app-ui::display toggles and global handlers (2)；demo::fake WebSocket (1)；widgets::plain buttons and controls (1) | TBD-WEB-081a、TBD-WEB-081b、TBD-WEB-081c | ✅ |
| REQ-WEB-082 | 雨刷状态同步 | AJ:899-909。 | app-ui::display toggles and global handlers (1) | TBD-WEB-082a | ✅ |
| REQ-WEB-090 | WS 连接与重连 | AJ:1167-1187、AJ:1259-1261。 | app-comms::websocket messages (1) | TBD-WEB-090a | ✅ |
| REQ-WEB-091 | WS 11 类 payload+未知忽略（12 条契约）消息处理 | AJ:1168-1185、SB:2832-2868。 | app-comms::websocket messages (1)；app-edge::defensive render branches (1)；app-ui::live state rendering (1)；demo::fake WebSocket (1) | TBD-WEB-091a、TBD-WEB-091b、TBD-WEB-091c | ✅ |
| REQ-WEB-092 | WS 发送消息形状 | AJ:741、AJ:850、AJ:861-864、SB:2843-2866。 | app-ui::live state rendering (1)；app-ui::suggestions and favourites (1)；app-ui::display toggles and global handlers (2)；widgets::plain buttons and controls (1) | TBD-WEB-092a、TBD-WEB-092b、TBD-WEB-092c | ✅ |
| REQ-WEB-093 | api() 语义与错误降级 | AJ:1160-1165。 | app-comms::websocket messages (1)；app-edge::server api edge cases (1)；app-map::map interaction (1) | TBD-WEB-093a、TBD-WEB-093b、TBD-WEB-093c | ✅ |
| REQ-WEB-094 | HTTP 调用清单与启动期请求 | AJ:172、AJ:277、AJ:289、AJ:1259、AJ:1261、§2.3。 | app-map::page load data (1) | TBD-WEB-094a | ✅ |
| REQ-WEB-095 | toast 行为 | AJ:1189-1190。 | app-comms::websocket messages (2)；app-ui::display toggles and global handlers (1) | TBD-WEB-095a、TBD-WEB-095b、TBD-WEB-095c | ✅ |
| REQ-WEB-096 | 连接徽标与状态文案 | AJ:669-671、AJ:1186、IDX:63。 | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1)；app-edge::defensive render branches (1)；app-ui::live state rendering (1) | TBD-WEB-096a、TBD-WEB-096b、TBD-WEB-096c | ✅ |
| REQ-WEB-097 | 启动接线顺序与初始渲染 | AJ:1-1261（按段）、AJ:1259-1261。 | app-comms::websocket messages (1)；app-comms::private-mode storage and missed branches (1)；app-map::page load data (1)；demo::demo mode with the real dashboard (1)；smoke::smoke (1) | TBD-WEB-097a、TBD-WEB-097b、TBD-WEB-097c | ✅ |
| REQ-WEB-100 | 连接页（connect.html） | CON:1-87、SB:2524-2549。 | 无 | TBD-WEB-100a | ❌ |
| REQ-WEB-101 | setup 页（setup.html） | SET:1-82、LAUNCH:626-680、LAUNCH:794-800。 | 无 | TBD-WEB-101a | ❌ |
| REQ-WEB-102 | 页面跳转/端口交接 | LAUNCH:705-740、LAUNCH:793-800、SET:68-77、SB:2726-2735。 | 无 | TBD-WEB-102a | ❌ |
| REQ-WEB-110 | demo 模式整体 | DJ:1-131、IDX:157。 | demo::fake API (3)；demo::fake WebSocket (5)；demo::demo mode with the real dashboard (1) | TBD-WEB-110a、TBD-WEB-110b、TBD-WEB-110c | ✅ |
| REQ-WEB-120 | 清理候选（死代码/重复） | docs/refactor/reports/wp-8-web.md §6；WJ:712-728、WJ:1110、WJ:615-617、WJ:565-570、DJ:13、AJ:1123-1133、SB:2527-2536。 | app-edge::defensive render branches (1) | TBD-WEB-120a | ✅ |
| REQ-WEB-121 | 渲染缓存 key 与更新效率契约 | AJ:80-90、WJ:288-291、WJ:385-390、WJ:436-441、AJ:1092-1096、WJ:639-642。 | app-pure::formatting helpers (1)；app-ui::settings screen (1)；widgets::widget catalogue (2)；widgets::remaining defensive branches (1) | TBD-WEB-121a、TBD-WEB-121b、TBD-WEB-121c | ✅ |
| REQ-WEB-122 | V8 覆盖率观测伪影（非行为） | docs/refactor/reports/wp-8-web.md §5.1、src/coverage-exemptions.json。 | app-edge::server api edge cases (1) | TBD-WEB-122a | ✅ |

**统计**：90 条 REQ；82 条有 P1-WP8 测试直接映射（✅），7 条无 P1 测试（❌），1 条仅间接覆盖（⚠：REQ-WEB-026 的 bearing 契约本身待 P5，见 §3.1）。合计 90 条。

## 3. 覆盖缺口清单（按负责方）

### 3.1 REQ 无 P1 测试 / 仅间接覆盖

| REQ | 原因 | 负责 | 处理 |
|---|---|---|---|
| REQ-WEB-004 | 静态资源/MIME/缓存/404/403 由 Co-Driver server 提供（server.ts），不在 web 三文件覆盖范围 | WP7 app-server / REQ-UIAPI | WP7 测试完成后回填；P2 评审确认契约 |
| REQ-WEB-005 | PWA manifest/安装体验为静态资产，无 JS 行为可单测 | P2/P5 | P2 评审是否纳入；P5 浏览器自动化验证安装/全屏 |
| REQ-WEB-007 | 语言为静态文案约定，无独立行为函数 | P2 | P2 评审确认英文 only；P5 抽查页面文案 |
| REQ-WEB-025 | REQ-BUG-1 子像素定位为待修复缺陷（当前实现未设置 subpixelPositioning） | P5 修复轮 + P5 回归 | 按 03-known-defects 复现序列做浏览器回归（translateY 无翻转） |
| REQ-WEB-026 | REQ-BUG-2 的客户端 bearing 契约需服务端先提供修正字段（未定字段名）；仅 bearingOf/geoMetres 换算被间接覆盖，缺陷契约本身无测试 | P2 契约 + P5 | 依赖 REQ-UIAPI/REQ-TEL 字段结论；P5 用 bug2-bearing-samples.json 回归 |
| REQ-WEB-100 | connect.html 内联脚本不在 coverage-scope（P1 只覆盖 app/widgets/demo 三个 JS） | P2/P5 | P2 决定是否补浏览器测试；P5 端到端验证二维码/状态轮询 |
| REQ-WEB-101 | setup.html 内联脚本同上；行为依赖 launcher setup 服务 | P2/P5 + REQ-LAUNCH | P5 端到端（含失败/重试/目录选择/跳转） |
| REQ-WEB-102 | 页面跳转/端口交接属 launcher（LAUNCH 域）与 server 静态服务 | REQ-LAUNCH + P5 | 由 LAUNCH 域覆盖；P5 端到端 |

### 3.2 P1-WP8 测试无 REQ 的悬空项

- 无。137 个用例均已在上表 §1 映射到至少一条 REQ；helpers/harness.ts、fixtures.ts、uncovered.mjs 为测试基建，不产生行为断言，无需映射。

### 3.3 说明：间接/记录性映射

- REQ-WEB-122（V8 覆盖率观测伪影）非产品行为，映射到 app-edge::real api() 用例仅表示“该代码已被真实执行”；不构成行为验收。
- REQ-WEB-121（渲染缓存 key）由 laneStrip/events/tripStops/settings scrollTop 等多个用例间接断言，未单独设用例。

## 4. 维护规则

1. P3 开始时把 TBD-WEB-xxx 固化为实际 Go 测试名（一一对应，不合并/不复用编号）。
2. 任何 REQ 文案变更必须同步本表（同一提交内）。
3. WP7/其它 WP 完成 P1 测试后，把对应 §3 缺口行的负责方/状态改为实际测试引用；若发现本草案与实现不符，以 P2 评审结论为准并回填 REQ 文档。
4. 新增 REQ 编号顺延（REQ-WEB-123 起），不复用已删除编号；新增测试必须回填 §1 与 §2。
5. 抽查规则：随机抽 5 条 REQ，按 §2 映射能定位到至少 1 个测试；随机抽 5 个测试，按 §1 能定位到至少 1 条 REQ。
## 5. P2 修订记录（task-109）,,| 修订项 | 影响 REQ | 变更 | 依据 | 状态 |,|---|---|---|---|---|,| buttons 默认定稿 | REQ-WEB-061、REQ-WEB-110、§1 默认布局、§2.6 | 10→12（engine/light/hblight/flasher4way/lblinker/rblinker/wipers/parkingbrake/cruiectrl/horn/parking_cams/beacon）；REQ-WEB 不再定义默认值 | REQ-UIAPI §2.2；服务端 DEFAULT_SETTINGS | fixed |,| settings 权威去重 | REQ-WEB-071、§2.6 | schema/默认值权威=REQ-UIAPI §2.2；§2.6 改为客户端采集/使用点视图（44 行默认值删除） | REQ-UIAPI §2.2 | fixed |,| HTTP 计数 | §2.3 | 18→21 项（客户端使用 19 含 connect + 契约补齐 meta/suggest） | REQ-UIAPI §6.1 | fixed |,| WS 计数 | REQ-WEB-091、§2.4 | 12 类→11 类 payload+未知忽略（12 条契约） | REQ-UIAPI §2.7 | fixed |,,> §1/§2 的 P1 用例映射不变；TBD-WEB-071a/091a..l 的 P3 断言按新口径。
