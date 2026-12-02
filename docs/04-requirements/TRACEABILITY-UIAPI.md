# TRACEABILITY-UIAPI — REQ-UIAPI ↔ P1 测试 ↔ 客户端接口 ↔ P3 映射

| 项目 | 值 |
|---|---|
| 状态 | P2 修订版 v0.3（2026-12-03，web agent；P2-prep REQ-UIAPI + task-84 ADR-006/007/008/013/017 + task-109 P1-020 events 权威收口） |
| 对应需求 | docs/refactor/04-requirements/REQ-UIAPI.md（66 条 REQ） |
| P1 服务端证据 | src/packages/apps/codriver/tests/server/：14 个测试文件 / 80 个用例（WP7；全部 describe.skipIf(!hasRealMap())） |
| P1 客户端证据 | src/packages/apps/codriver/tests/web/：8 文件 / 137 用例（WP8，消费侧契约） |
| 接口锚点 | docs/refactor/05-interfaces/web.ts（DashboardHttpClient/ClientProtocol/AppSettings/DashboardState 等；@pending 对齐见 REQ-UIAPI §6） |
| 覆盖校验 | 66/66 REQ 有条目；66 条中 62 条有 WP7 测试映射、4 条无（012/109/120/123，见 §4）；无悬空 WP7 用例（80/80 均已映射）。**P2 修订**：本轮只改契约/状态描述，P1 证据未变；120 契约已定稿（ADR-006），P1 待修复；契约变更清单见 §2.1。 |
| 规则 | 每条 REQ 至少 1 条 P1 测试（无测试者列 §4 并注明负责方）；P3 Go 测试 ID 以 TBD-UIAPI-###x 表示，P3 固化；**ADR/评审决定的契约变更必须在 §2.1 登记，并同步状态/验收** |

## 1. P1-WP7 测试 → REQ-UIAPI 映射

| # | 文件 | 用例 | 覆盖 REQ |
|---|---|---|---|
| 1 | bootstrap-defaults | serves the web app from the default web folder and on the default port 8080 | REQ-UIAPI-026, REQ-UIAPI-030, REQ-UIAPI-125, REQ-UIAPI-118 |
| 2 | controls | switches the engine off, falling back to the electrics key | REQ-UIAPI-114 |
| 3 | controls | starts the engine: electrics, starter and the ignition fallback | REQ-UIAPI-114 |
| 4 | controls | toggles the engine when no target is given | REQ-UIAPI-114 |
| 5 | controls | refuels to full with held Enter presses and reports progress | REQ-UIAPI-115, REQ-UIAPI-113, REQ-UIAPI-112, REQ-UIAPI-141 |
| 6 | controls | stops refuelling when the driver taps again | REQ-UIAPI-115, REQ-UIAPI-112 |
| 7 | controls | stops refuelling when the truck drives off | REQ-UIAPI-115, REQ-UIAPI-112 |
| 8 | controls | stopped the engine with the electrics already off and logs it | REQ-UIAPI-114 |
| 9 | controls | refuels without a known tank capacity and stops when not filling | REQ-UIAPI-115, REQ-UIAPI-112 |
| 10 | controls | forwards raw dashboard button presses with the hold clamp | REQ-UIAPI-113, REQ-UIAPI-141 |
| 11 | dlc-timers | ignores malformed plugin frames and keeps the last telemetry | REQ-UIAPI-117, REQ-UIAPI-103 |
| 12 | dlc-timers | detects the mounted map DLCs from the game log | REQ-UIAPI-007, REQ-UIAPI-134 |
| 13 | dlc-timers | re-reads the game log every 30 s and rebuilds when the mounted DLCs change | REQ-UIAPI-110, REQ-UIAPI-134, REQ-UIAPI-135 |
| 14 | dlc-timers | switches between "owned" and "all" map modes and rebuilds tiles | REQ-UIAPI-006, REQ-UIAPI-007, REQ-UIAPI-023, REQ-UIAPI-110, REQ-UIAPI-134 |
| 15 | dlc-timers | gives up refuelling when the tank does not fill (6 s / 3.5 s grace) | REQ-UIAPI-115, REQ-UIAPI-112 |
| 16 | dlc-timers | stops refuelling after the 4 minute limit | REQ-UIAPI-115, REQ-UIAPI-112, REQ-UIAPI-135 |
| 17 | dlc-timers | reports job progress from the game GPS distance without a route | REQ-UIAPI-103, REQ-UIAPI-139 |
| 18 | driving | reports the local game-clock zone, including split-zone areas | REQ-UIAPI-103, REQ-UIAPI-139 |
| 19 | driving | speaks an early highway call with the road sign and lane hint | REQ-UIAPI-111, REQ-UIAPI-138, REQ-UIAPI-119 |
| 20 | driving | reroutes after four seconds off the route and speaks | REQ-UIAPI-111, REQ-UIAPI-105, REQ-UIAPI-135, REQ-UIAPI-139 |
| 21 | driving | announces arrival at the destination and clears the route | REQ-UIAPI-108, REQ-UIAPI-105, REQ-UIAPI-137 |
| 22 | game-docs-default | reads the game folder from the platform default when the env is missing | REQ-UIAPI-030, REQ-UIAPI-125 |
| 23 | http-routes | serves /api/meta and /api/connect | REQ-UIAPI-001, REQ-UIAPI-002 |
| 24 | http-routes | serves the connect QR code and rejects injected targets | REQ-UIAPI-003, REQ-UIAPI-131 |
| 25 | http-routes | serves cities and search with favourites first | REQ-UIAPI-004, REQ-UIAPI-013 |
| 26 | http-routes | adds favourites with defaults (name clamp) and lists them | REQ-UIAPI-010, REQ-UIAPI-011, REQ-UIAPI-141, REQ-UIAPI-122 |
| 27 | http-routes | reads and deep-merges settings, rebuilds owned DLCs on mode change | REQ-UIAPI-005, REQ-UIAPI-006, REQ-UIAPI-007, REQ-UIAPI-134, REQ-UIAPI-107, REQ-UIAPI-121 |
| 28 | http-routes | lists voices and tests the voice | REQ-UIAPI-008, REQ-UIAPI-009, REQ-UIAPI-119 |
| 29 | http-routes | serves vector tiles, revalidates them and answers 204 for empty tiles | REQ-UIAPI-023, REQ-UIAPI-140 |
| 30 | http-routes | serves MapLibre, sprites and static web assets | REQ-UIAPI-024, REQ-UIAPI-025, REQ-UIAPI-026 |
| 31 | http-routes | rejects path traversal | REQ-UIAPI-026, REQ-UIAPI-131 |
| 32 | http-routes | answers the route/suggestion endpoints when there is no data yet | REQ-UIAPI-015, REQ-UIAPI-016, REQ-UIAPI-017, REQ-UIAPI-018, REQ-UIAPI-019, REQ-UIAPI-020, REQ-UIAPI-021, REQ-UIAPI-022, REQ-UIAPI-027 |
| 33 | http-routes | sends hello and 10 Hz state snapshots to dashboards | REQ-UIAPI-101, REQ-UIAPI-102, REQ-UIAPI-103, REQ-UIAPI-116, REQ-UIAPI-135 |
| 34 | http-routes | forwards dashboard presses to the plugin and clamps hold times | REQ-UIAPI-113, REQ-UIAPI-141 |
| 35 | http-routes | tolerates malformed request bodies and WebSocket frames | REQ-UIAPI-027, REQ-UIAPI-117, REQ-UIAPI-132 |
| 36 | http-routes | keeps the whole API alive after a write failure (500 path) | REQ-UIAPI-027, REQ-UIAPI-124 |
| 37 | job-delivery | turns a job into the destination and reports it in the snapshot | REQ-UIAPI-103, REQ-UIAPI-139 |
| 38 | job-delivery | computes delivery timing: game GPS ETA, guessed window, spare time and zones | REQ-UIAPI-103, REQ-UIAPI-014, REQ-UIAPI-139 |
| 39 | job-delivery | plans stays at fuel / service / rest / point stops and reports the plan | REQ-UIAPI-103, REQ-UIAPI-139 |
| 40 | job-delivery | learns the ETA calibration from the game GPS estimate | REQ-UIAPI-103, REQ-UIAPI-135, REQ-UIAPI-139 |
| 41 | job-delivery | suggests a rest plan while driving a job route | REQ-UIAPI-103, REQ-UIAPI-136, REQ-UIAPI-139 |
| 42 | job-delivery | plans waiting and resting at the last stop around the delivery window | REQ-UIAPI-103, REQ-UIAPI-136, REQ-UIAPI-139 |
| 43 | job-delivery | counts a hand-picked destination at the job company as the delivery ETA | REQ-UIAPI-103, REQ-UIAPI-139 |
| 44 | job-delivery | reports routing errors on the job endpoints when the truck position is gone | REQ-UIAPI-016, REQ-UIAPI-018, REQ-UIAPI-019, REQ-UIAPI-027 |
| 45 | job-delivery | handles job updates: un-routable job, job cleared, job -> own destination | REQ-UIAPI-103, REQ-UIAPI-105, REQ-UIAPI-139 |
| 46 | job-extra | reports missing delivery timing data without a route or window guess | REQ-UIAPI-103, REQ-UIAPI-139 |
| 47 | job-extra | uses the car_job market fallback and the worst damage part | REQ-UIAPI-103, REQ-UIAPI-139 |
| 48 | job-extra | counts a hand-picked destination at the job company as the delivery ETA | REQ-UIAPI-103, REQ-UIAPI-139 |
| 49 | job-extra | skips ETA calibration when off route and when the trip is under 5 minutes | REQ-UIAPI-103, REQ-UIAPI-135, REQ-UIAPI-139 |
| 50 | job-extra | announces arrival at a job destination and stops guiding | REQ-UIAPI-108, REQ-UIAPI-105, REQ-UIAPI-137 |
| 51 | job-extra | suggests a required rest stop and auto-accepts it, then suggests a wait | REQ-UIAPI-106, REQ-UIAPI-136, REQ-UIAPI-020 |
| 52 | needs-extra | survives a router that cannot plan candidates (both best-stop catch arms) | REQ-UIAPI-022, REQ-UIAPI-136 |
| 53 | needs-extra | names stations with their map description when one exists | REQ-UIAPI-022, REQ-UIAPI-106 |
| 54 | needs-extra | applies the fuel/rest preference filters | REQ-UIAPI-022, REQ-UIAPI-136 |
| 55 | needs-extra | does not suggest anything while standing on an action spot | REQ-UIAPI-136, REQ-UIAPI-103 |
| 56 | needs-extra | does not double-suggest a rest stop that is already on the route | REQ-UIAPI-136 |
| 57 | needs-extra | speaks route-aware suggestion details and re-sends them in hello | REQ-UIAPI-106, REQ-UIAPI-111, REQ-UIAPI-102 |
| 58 | network | falls back to localhost in the QR target when no LAN address exists | REQ-UIAPI-003, REQ-UIAPI-029 |
| 59 | network | ranks real adapters above virtual ones and skips unhelpful entries | REQ-UIAPI-029, REQ-UIAPI-002 |
| 60 | routing | feeds telemetry (position, fuel, damage, events) into the snapshot | REQ-UIAPI-103, REQ-UIAPI-133, REQ-UIAPI-104 |
| 61 | routing | plans a route over the real map and publishes it | REQ-UIAPI-016, REQ-UIAPI-105, REQ-UIAPI-139 |
| 62 | routing | speaks the final call for an upcoming turn | REQ-UIAPI-111, REQ-UIAPI-138 |
| 63 | routing | orders many waypoints and plans a multi-stop route | REQ-UIAPI-016, REQ-UIAPI-139 |
| 64 | routing | notices an intermediate stop being reached, speaks it and drops it | REQ-UIAPI-108, REQ-UIAPI-105, REQ-UIAPI-137, REQ-UIAPI-111 |
| 65 | routing | queues replans requested while a route calculation is running | REQ-UIAPI-028 |
| 66 | routing | reports an error when no leg of the route can be calculated | REQ-UIAPI-016, REQ-UIAPI-027 |
| 67 | routing | handles a destination at the current position (empty route geometry) | REQ-UIAPI-016, REQ-UIAPI-105, REQ-UIAPI-139 |
| 68 | routing | handles telemetry without a speed channel and stops already passed | REQ-UIAPI-103 |
| 69 | routing | removes a hand-picked final destination by id | REQ-UIAPI-018 |
| 70 | routing | handles route endpoints: GET null, stop delete, stop/job 404, job restore 404 | REQ-UIAPI-015, REQ-UIAPI-017, REQ-UIAPI-018, REQ-UIAPI-019, REQ-UIAPI-027 |
| 71 | suggestions | suggests a fuel stop when fuel is low and speaks it | REQ-UIAPI-106, REQ-UIAPI-111, REQ-UIAPI-136, REQ-UIAPI-119 |
| 72 | suggestions | auto-accepts a repair suggestion into the route when configured | REQ-UIAPI-106, REQ-UIAPI-136, REQ-UIAPI-020, REQ-UIAPI-016 |
| 73 | suggestions | suggests a rest stop without a route plan when the rest timer runs low | REQ-UIAPI-106, REQ-UIAPI-136 |
| 74 | suggestions | finds fuel / rest / mechanic stops on request, accepting one into the route | REQ-UIAPI-022, REQ-UIAPI-020, REQ-UIAPI-106 |
| 75 | suggestions | finds the best stop on a route (detour scoring) | REQ-UIAPI-022, REQ-UIAPI-139 |
| 76 | suggestions | detects the "Enter" spots at companies, pumps and parking places | REQ-UIAPI-103, REQ-UIAPI-139 |
| 77 | synthetic-map | builds tiles from merged / filtered / fallback-width road pieces | REQ-UIAPI-023, REQ-UIAPI-140 |
| 78 | synthetic-map | overflows and clears the tile cache after 4000 tiles | REQ-UIAPI-023, REQ-UIAPI-140 |
| 79 | voice-distances | speaks quarter / half / three-quarter mile final calls | REQ-UIAPI-111, REQ-UIAPI-138 |
| 80 | voice-distances | speaks an early highway call | REQ-UIAPI-111, REQ-UIAPI-138, REQ-UIAPI-119 |

**合计**：14 个文件 / 80 个用例，每个用例至少映射 1 条 REQ；describe 组即文件描述（全部为整文件 skipIf(!hasRealMap())，见 §4.1）。

## 2. REQ → P1-WP7 证据 → 接口锚点 → P3 计划（状态已按 P2 修订更新；契约变更见 §2.1）

| REQ | 标题 | P1-WP7 证据（用例号/标题） | 接口锚点（WB） | P3 计划 | 状态 |
|---|---|---|---|---|---|
| REQ-UIAPI-001 | GET /api/meta | #23 serves /api/meta and /api/connect | — | TBD-UIAPI-001a | ✅ |
| REQ-UIAPI-002 | GET /api/connect（LAN 地址+插件状态） | #23 serves /api/meta and /api/connect；#59 ranks real adapters above virtual… | DashboardHttpClient | TBD-UIAPI-002a | ✅ |
| REQ-UIAPI-003 | GET /api/qr.svg（二维码与目标校验） | #24 serves the connect QR code and re…；#58 falls back to localhost in the QR… | StaticAssetServer | TBD-UIAPI-003a | ✅ |
| REQ-UIAPI-004 | GET /api/cities | #25 serves cities and search with fav… | DashboardHttpClient | TBD-UIAPI-004a | ✅ |
| REQ-UIAPI-005 | GET /api/settings | #27 reads and deep-merges settings, r… | SettingsStore | TBD-UIAPI-005a | ✅ |
| REQ-UIAPI-006 | PUT /api/settings | #14 switches between "owned" and "all…；#27 reads and deep-merges settings, r… | SettingsStore | TBD-UIAPI-006a | ✅ |
| REQ-UIAPI-007 | GET /api/mapdlc | #12 detects the mounted map DLCs from…；#14 switches between "owned" and "all… 等 3 条 | DashboardHttpClient | TBD-UIAPI-007a | ✅ |
| REQ-UIAPI-008 | GET /api/voices | #28 lists voices and tests the voice | DashboardHttpClient | TBD-UIAPI-008a | ✅ |
| REQ-UIAPI-009 | POST /api/voice/test | #28 lists voices and tests the voice | DashboardHttpClient | TBD-UIAPI-009a | ✅ |
| REQ-UIAPI-010 | GET /api/favourites | #26 adds favourites with defaults (na… | DashboardHttpClient | TBD-UIAPI-010a | ✅ |
| REQ-UIAPI-011 | POST /api/favourites | #26 adds favourites with defaults (na… | DashboardHttpClient | TBD-UIAPI-011a | ✅ |
| REQ-UIAPI-012 | DELETE /api/favourites/:id | 无直接测试 | DashboardHttpClient | TBD-UIAPI-012a | ❌ |
| REQ-UIAPI-013 | GET /api/search | #25 serves cities and search with fav… | DashboardHttpClient | TBD-UIAPI-013a | ✅ |
| REQ-UIAPI-014 | PUT /api/job/earliest | #38 computes delivery timing: game GP… | DashboardHttpClient | TBD-UIAPI-014a | ⚠ |
| REQ-UIAPI-015 | GET /api/route | #32 answers the route/suggestion endp…；#70 handles route endpoints: GET null… | DashboardHttpClient | TBD-UIAPI-015a | ✅ |
| REQ-UIAPI-016 | POST /api/route（ADR-007 串行） | #32 answers the route/suggestion endp…；#44 reports routing errors on the job… 等 7 条 | DashboardHttpClient | TBD-UIAPI-016a | ✅（契约 ADR-007） |
| REQ-UIAPI-017 | DELETE /api/route | #32 answers the route/suggestion endp…；#70 handles route endpoints: GET null… | DashboardHttpClient | TBD-UIAPI-017a | ✅ |
| REQ-UIAPI-018 | DELETE /api/route/stop/:id | #32 answers the route/suggestion endp…；#44 reports routing errors on the job… 等 4 条 | DashboardHttpClient | TBD-UIAPI-018a | ✅ |
| REQ-UIAPI-019 | POST /api/route/job | #32 answers the route/suggestion endp…；#44 reports routing errors on the job… 等 3 条 | DashboardHttpClient | TBD-UIAPI-019a | ✅ |
| REQ-UIAPI-020 | POST /api/suggestion/accept | #32 answers the route/suggestion endp…；#51 suggests a required rest stop and… 等 4 条 | DashboardHttpClient | TBD-UIAPI-020a | ✅ |
| REQ-UIAPI-021 | POST /api/suggestion/dismiss | #32 answers the route/suggestion endp… | DashboardHttpClient | TBD-UIAPI-021a | ⚠ |
| REQ-UIAPI-022 | POST /api/suggest（detour 定稿） | #32 answers the route/suggestion endp…；#52 survives a router that cannot pla… 等 6 条 | DashboardHttpClient | TBD-UIAPI-022a | ✅ |
| REQ-UIAPI-023 | GET /tiles/:z/:x/:y.pbf | #14 switches between "owned" and "all…；#29 serves vector tiles, revalidates … 等 4 条 | MapStyleSpec | TBD-UIAPI-023a | ✅ |
| REQ-UIAPI-024 | GET /sprites* | #30 serves MapLibre, sprites and stat… | MapStyleSpec | TBD-UIAPI-024a | ✅ |
| REQ-UIAPI-025 | GET /maplibre/* | #30 serves MapLibre, sprites and stat… | — | TBD-UIAPI-025a | ✅ |
| REQ-UIAPI-026 | 静态 web 资源与 MIME | #1 serves the web app from the defau…；#30 serves MapLibre, sprites and stat… 等 3 条 | — | TBD-UIAPI-026a | ✅ |
| REQ-UIAPI-027 | 通用 HTTP 约定（错误/JSON/缓存/500） | #32 answers the route/suggestion endp…；#35 tolerates malformed request bodie… 等 6 条 | — | TBD-UIAPI-027a | ✅ |
| REQ-UIAPI-028 | 路线并发语义（ADR-007 定稿） | #65 queues replans requested while a … | — | TBD-UIAPI-028a | ⚠ 契约定稿；P1 现状，P3/P5 按修复后验收 |
| REQ-UIAPI-029 | LAN 地址生成规则 | #58 falls back to localhost in the QR…；#59 ranks real adapters above virtual… | — | TBD-UIAPI-029a | ⚠ |
| REQ-UIAPI-030 | 端口/绑定/环境变量/启动就绪/退出（ADR-013） | #1 serves the web app from the defau…；#22 reads the game folder from the pl… | — | TBD-UIAPI-030a | ✅（契约 ADR-013） |
| REQ-UIAPI-101 | WS 升级与连接生命周期 | #33 sends hello and 10 Hz state snaps… | ClientProtocol | TBD-UIAPI-101a | ✅ |
| REQ-UIAPI-102 | hello 消息 | #33 sends hello and 10 Hz state snaps…；#57 speaks route-aware suggestion det… | WsHelloMessage | TBD-UIAPI-102a | ✅ |
| REQ-UIAPI-103 | state 快照（10 Hz；wire 权威） | #11 ignores malformed plugin frames a…；#17 reports job progress from the gam… 等 20 条 | DashboardState | TBD-UIAPI-103a | ✅（字段权威=UIAPI §2.4） |
| REQ-UIAPI-104 | pos（ADR-006：b 必填/2 位小数） | #60 feeds telemetry (position, fuel, … | PositionMessage | TBD-UIAPI-104a | ⚠ 契约定稿；P1 b 待修复 |
| REQ-UIAPI-105 | route 消息（ADR-017 单位） | #20 reroutes after four seconds off t…；#21 announces arrival at the destinat… 等 7 条 | WsRouteMessage | TBD-UIAPI-105a | ✅（RouteStep 单位定稿；TBD-105b 验证） |
| REQ-UIAPI-106 | suggestion 消息（detour 定稿） | #51 suggests a required rest stop and…；#53 names stations with their map des… 等 7 条 | WsSuggestionMessage | TBD-UIAPI-106a | ✅（detour=game second） |
| REQ-UIAPI-107 | settings 广播消息 | #27 reads and deep-merges settings, r… | WsSettingsMessage | TBD-UIAPI-107a | ⚠ |
| REQ-UIAPI-108 | arrived 消息 | #21 announces arrival at the destinat…；#50 announces arrival at a job destin… 等 3 条 | WsArrivedMessage | TBD-UIAPI-108a | ✅ |
| REQ-UIAPI-109 | notice 消息 | 无直接测试 | WsNoticeMessage | TBD-UIAPI-109a | ❌ |
| REQ-UIAPI-110 | mapdata 消息 | #13 re-reads the game log every 30 s …；#14 switches between "owned" and "all… | WsMapDataMessage | TBD-UIAPI-110a | ✅ |
| REQ-UIAPI-111 | say 消息 | #19 speaks an early highway call with…；#20 reroutes after four seconds off t… 等 8 条 | WsSayMessage | TBD-UIAPI-111a | ✅ |
| REQ-UIAPI-112 | refuel 消息 | #5 refuels to full with held Enter p…；#6 stops refuelling when the driver … 等 6 条 | WsRefuelMessage | TBD-UIAPI-112a | ✅ |
| REQ-UIAPI-113 | 客户端 press 消息 | #5 refuels to full with held Enter p…；#10 forwards raw dashboard button pre… 等 3 条 | WsPressMessage | TBD-UIAPI-113a | ✅ |
| REQ-UIAPI-114 | 客户端 action:engine | #2 switches the engine off, falling …；#3 starts the engine: electrics, sta… 等 4 条 | WsActionMessage | TBD-UIAPI-114a | ✅ |
| REQ-UIAPI-115 | 客户端 action:refuel | #5 refuels to full with held Enter p…；#6 stops refuelling when the driver … 等 6 条 | WsActionMessage | TBD-UIAPI-115a | ✅ |
| REQ-UIAPI-116 | 消息顺序/频率/投递保证 | #33 sends hello and 10 Hz state snaps… | ClientProtocol | TBD-UIAPI-116a | ⚠ |
| REQ-UIAPI-117 | 非法/未知消息容忍 | #11 ignores malformed plugin frames a…；#35 tolerates malformed request bodie… | — | TBD-UIAPI-117a | ✅ |
| REQ-UIAPI-118 | 插件断线降级 | #1 serves the web app from the defau… | — | TBD-UIAPI-118a | ⚠ |
| REQ-UIAPI-119 | 语音输出选择与 say 边界 | #19 speaks an early highway call with…；#28 lists voices and tests the voice 等 4 条 | WsSayMessage | TBD-UIAPI-119a | ⚠ |
| REQ-UIAPI-120 | state.posBearing/pos.b（ADR-006 定稿） | 无直接测试 | PositionMessage | TBD-UIAPI-120a | ⚠ 契约定稿；P1 待修复 |
| REQ-UIAPI-121 | settings.json 持久化 | #27 reads and deep-merges settings, r… | — | TBD-UIAPI-121a | ⚠ |
| REQ-UIAPI-122 | favourites.json 持久化 | #26 adds favourites with defaults (na… | — | TBD-UIAPI-122a | ⚠ |
| REQ-UIAPI-123 | job-windows.json 持久化 | 无直接测试 | — | TBD-UIAPI-123a | ❌ |
| REQ-UIAPI-124 | 读写时机/合并/损坏回退/原子性 | #36 keeps the whole API alive after a… | — | TBD-UIAPI-124a | ⚠ |
| REQ-UIAPI-125 | DATA_DIR/文件布局与多实例 | #1 serves the web app from the defau…；#22 reads the game folder from the pl… | — | TBD-UIAPI-125a | ⚠ |
| REQ-UIAPI-131 | 安全边界（LAN/无鉴权/路径/QR） | #24 serves the connect QR code and re…；#31 rejects path traversal | — | TBD-UIAPI-131a | ✅ |
| REQ-UIAPI-132 | 序列化/大整数/JSON 兼容 | #35 tolerates malformed request bodie… | — | TBD-UIAPI-132a | ⚠ |
| REQ-UIAPI-133 | 单位/坐标/时间约定 | #60 feeds telemetry (position, fuel, … | — | TBD-UIAPI-133a | ⚠ |
| REQ-UIAPI-134 | DLC 探测与 mapdata 重建 | #12 detects the mounted map DLCs from…；#13 re-reads the game log every 30 s … 等 4 条 | — | TBD-UIAPI-134a | ✅ |
| REQ-UIAPI-135 | 状态定时器与频率 | #13 re-reads the game log every 30 s …；#16 stops refuelling after the 4 minu… 等 6 条 | — | TBD-UIAPI-135a | ⚠ |
| REQ-UIAPI-136 | 建议生命周期（dismiss/quiet/auto） | #41 suggests a rest plan while drivin…；#42 plans waiting and resting at the … 等 10 条 | — | TBD-UIAPI-136a | ✅ |
| REQ-UIAPI-137 | 到达/过站事件触发边界 | #21 announces arrival at the destinat…；#50 announces arrival at a job destin… 等 3 条 | — | TBD-UIAPI-137a | ✅ |
| REQ-UIAPI-138 | 语音文本来源边界（与 REQ-NAV） | #19 speaks an early highway call with…；#62 speaks the final call for an upco… 等 4 条 | — | TBD-UIAPI-138a | ✅ |
| REQ-UIAPI-139 | 路由/交付/休息数据产生边界（与 REQ-NAV） | #17 reports job progress from the gam…；#18 reports the local game-clock zone… 等 20 条 | — | TBD-UIAPI-139a | ✅ |
| REQ-UIAPI-140 | 瓦片缓存/ETag 语义 | #29 serves vector tiles, revalidates …；#77 builds tiles from merged / filter… 等 3 条 | — | TBD-UIAPI-140a | ✅ |
| REQ-UIAPI-141 | 名称/输入截断与长度限制 | #5 refuels to full with held Enter p…；#10 forwards raw dashboard button pre… 等 4 条 | DashboardHttpClient, ClientProtocol | TBD-UIAPI-141a | ✅ |

### 2.1 本轮修订记录（task-84；ADR/评审决定 → REQ 契约）

| 修订项 | REQ/位置 | 变更 | 决策/来源 | 状态 |
|---|---|---|---|---|
| P0-005 | REQ-UIAPI-028、§2.1、§5.2 | 路线并发由“三方案待定”改为 ADR-007 串行排队；禁止 200+旧/空 route；P5 有意差异 | ADR-007 | fixed |
| P0-006 | REQ-UIAPI-104/120、§2.4/§2.7 | pos.b 必填（真北 bearing 度 2 位小数）；state.posBearing 无位置省略（非 null）；h 保留旧语义 | ADR-006 | fixed |
| P0-008 | REQ-UIAPI-103、§2.4 | state 字段 wire 权威归 UIAPI；paused/game 首帧前省略、truck 恒 {}、ch/events 恒有；TEL 记录来源、PLUG 原始 JSON | p2 review + ADR-017 边界 | fixed（3 项待 PLUG/TEL 回复，见 §4.5） |
| P1-010 | REQ-UIAPI-022/106、§2.6 | detour=game second/display time（physical×20；阈值 90） | REQ-SUG §0.3-6 | fixed |
| P1-011 | §2.5 RouteStep 表 | distance=physical metre、duration=physical second（route 模型原值，不乘 MAP_SCALE）；TBD-UIAPI-105b 验证 | ADR-017 + NAV/SUG 结论 | fixed（验证项保留） |
| P1-012 | header/§6.1/§6.3 | HTTP 客户端计数 19→21（19 实际 + getMeta/suggestStop 补齐 2） | web.ts/P2-W2j | fixed |
| P1-013 | §0.1/§2.7/§6.2 | WS 统一为 11 类 payload + 未知 type 忽略（12 条契约） | p2 review | fixed |
| P1-014 | §0.3/§2.1/REQ-027 | 错误体例外：launcher setup 不属本域（{ok}/ADR-003）；dashboard API 仍 {error} | p2 review/ADR-003 | fixed |
| P1-018 | §0.3/§0.4/§8 | 退出码映射引用 ADR-008 Q-LIBS-02 + ADR-013；本域不定义进程退出码 | ADR-008/013 | fixed（跨域引用） |
| P1-015 | REQ-UIAPI-030/§0.4 | 环境变量清单补 CODRIVER_PLUGIN_WS/TEST_MODE/LOG_LEVEL/DATA_DIR/RESOURCES_DIR/--port 0（跨 LAUNCH/PLAT 总表） | ADR-013 | fixed（本域引用；LAUNCH/PLAT 定稿总表） |
| P1-020 | §2.4 events 行、§7.1 | events 元素 schema 唯一权威=REQ-PLUG §2.3/REQ-PLUG-026；{id,time,attr?:object}，attr 开放 JSON；UIAPI 只承诺数组/最近5/旧→新，不再待回复 | p2 review/REQ-PLUG | fixed |
| P1-021 | REQ-UIAPI-030/§0.4 | ready 契约=HH:MM:SS ready: open <urls>；SIGTERM ≤5s 退出 0；P5 用 /api/meta | ADR-013 | fixed |
| 计数口径 | header/§2.7/§6 | HTTP 21 项、WS 12 条契约（11 payload+忽略） | p2 review | fixed |
| ADR-017 单位 | §0.3/§2.4/§2.5/§2.6 | physical metre / display distance-time / game minute 统一；删除“game metre/game second”歧义字段标签 | ADR-017 | fixed |

## 3. WP8 客户端消费侧证据（契约对齐）

| WP8 用例（文件::describe::it 摘要） | 覆盖 REQ-UIAPI | 断言要点（客户端视角） |
|---|---|---|
| app-comms::websocket messages::handles every message type | REQ-UIAPI-102, REQ-UIAPI-103, REQ-UIAPI-104, REQ-UIAPI-105, REQ-UIAPI-106, REQ-UIAPI-107, REQ-UIAPI-108, REQ-UIAPI-109, REQ-UIAPI-110, REQ-UIAPI-111, REQ-UIAPI-112 | 11 类 payload + 未知忽略（12 契约）消息字段消费/相机与 UI 更新 |
| app-comms::websocket messages::reconnects after the socket closes | REQ-UIAPI-101, REQ-UIAPI-116, REQ-UIAPI-118 | 重连 1.5s、状态徽标、无补发依赖 |
| app-comms::private-mode::loads when localStorage throws | REQ-UIAPI-103 | 客户端容错（与协议无关） |
| app-map::page load data::city labels show and hide | REQ-UIAPI-004 | CityLabel 字段与 rank 阈值 |
| app-map::page load data::reloadMapData refetches… | REQ-UIAPI-110 | mapdata 后 setStyle+相机保持 |
| app-pure::mapStyle builds a full style | REQ-UIAPI-023, REQ-UIAPI-024 | tiles URL/layer source-layer/sprite URL 契约 |
| app-ui::settings screen::renders every tab | REQ-UIAPI-005, REQ-UIAPI-006, REQ-UIAPI-007, REQ-UIAPI-008 | settings 字段/保存 PATCH |
| app-ui::settings screen::voice tab | REQ-UIAPI-008, REQ-UIAPI-009, REQ-UIAPI-111 | voices 列表/voice test/设备朗读 |
| app-ui::live state::action helper buttons | REQ-UIAPI-112, REQ-UIAPI-113, REQ-UIAPI-114, REQ-UIAPI-115 | press/action/refuel 消息形状与状态 |
| app-ui::display toggles::game controls | REQ-UIAPI-113, REQ-UIAPI-114, REQ-UIAPI-115 | WS send 形状/特殊控件 label |
| app-map::map interaction::routeToPicked | REQ-UIAPI-016 | POST /api/route body/mode/error toast |
| app-map::map interaction::stop markers | REQ-UIAPI-018 | stop 菜单与删除请求 |
| app-map::route rendering::showRoute | REQ-UIAPI-105 | route 消息字段（destination/stops/line） |
| app-ui::suggestions | REQ-UIAPI-106, REQ-UIAPI-020, REQ-UIAPI-021, REQ-UIAPI-022 | suggestion 字段/接受/忽略 |
| app-ui::favourites | REQ-UIAPI-010, REQ-UIAPI-011, REQ-UIAPI-012 | 列表/保存/删除 |
| app-ui::search | REQ-UIAPI-013 | SearchResult 字段/选择行为 |
| app-edge::server api::real api | REQ-UIAPI-027 | api() JSON/失败 toast（客户端语义） |
| widgets::trip/delivery cards | REQ-UIAPI-103, REQ-UIAPI-139 | state.timing/plan/nav/jobProgress 消费 |
| widgets::trip card::trip tojob/end buttons | REQ-UIAPI-017, REQ-UIAPI-019 | route/job 端点 |
| widgets::plain buttons::stop buttons | REQ-UIAPI-022 | POST /api/suggest + stop 对象 |
| app-comms::websocket messages::refuel | REQ-UIAPI-112 | refuel active/pct 消费 |
| demo::demo mode with real dashboard | REQ-UIAPI-102, REQ-UIAPI-103, REQ-UIAPI-110 | demo 假协议与真实 dashboard 端到端 |

## 4. 缺口、条件与风险

### 4.1 WP7 测试可执行条件

- 全部 80 个 WP7 用例位于 describe.skipIf(!hasRealMap())；需要本机真实 map 数据（HOME/map/parser + gen/usa-map.geojson）才执行。本机（P1 环境）具备，故 ✅ 证据有效；**CI/P6 矩阵必须准备真实 map fixture 或把本文件映射标为 conditional**（否则 66 条中大多数无 P1 证据）。
- WP7 报告（docs/refactor/reports/wp-7-app-server.md）记录的覆盖率与豁免仍适用；本文件不重复其数字。

### 4.2 无 P1-WP7 直接测试的 REQ（4 条）

| REQ | 内容 | 原因 | 负责/处理 |
|---|---|---|---|
| REQ-UIAPI-012 | DELETE /api/favourites/:id | WP7 未断言删除请求/响应；WP8 客户端用例 mock 了 api | app-server 补测（P3：TBD-UIAPI-012a） |
| REQ-UIAPI-109 | notice 消息 | skipped 停靠点分支未覆盖（WP7 报告豁免候选） | app-server 补测（构造不可达停靠点）或 P5 端到端 |
| REQ-UIAPI-120 | state.posBearing/pos.b | 契约已由 ADR-006 定稿（b 必填、posBearing 省略非 null）；P1 修复尚未实现 | BUG-2 修复轮 + P5 回归；契约已回填 §2.1/WB，无需再定稿 |
| REQ-UIAPI-123 | job-windows.json 持久化 | 无“写后重启读回”测试 | app-server 补测（P3：TBD-UIAPI-123a） |

### 4.3 部分/间接覆盖与待确认项

- REQ-UIAPI-104：pos 形状由 routing #60 断言（WP7 报告）；**b 字段** 契约已由 ADR-006 定稿（必填/2 位小数），实现待 BUG-2 修复轮（⚠ 契约已定，P1 待修）。
- REQ-UIAPI-107：settings HTTP merge 有测试，**WS settings 广播**未直接断言（⚠）。
- REQ-UIAPI-118：仅“无插件启动”场景覆盖，**运行中断线/重连**未直接断言（⚠）。
- REQ-UIAPI-121/122：持久化写路径（PUT/POST 后 writeJson）被间接执行，**重启读回/损坏回退**未测（⚠）。
- REQ-UIAPI-124：仅“写失败→500 路径”被 #36 覆盖；**损坏 JSON 回退/原子写/并发**未测（⚠）。
- REQ-UIAPI-116：hello+10Hz 有测试，**事件消息顺序/丢失语义**未直接断言（⚠）。
- REQ-UIAPI-133：单位约定由多用例间接体现，缺 unit-schema 断言（⚠，P3 补 golden）；**ADR-017 单位链已回填 REQ-UIAPI §0.3/§2.4-2.6/§2.5（physical metre / display distance-time）**。
- REQ-UIAPI-028：现状排队行为有测试（#65）；**目标语义已由 ADR-007 定稿**（串行排队、禁止 200+旧/空 route），P3/P5 按修复后验收（⚠ 契约已定，P1 现状）。
- REQ-UIAPI-001 /api/meta：有 HTTP 测试，但客户端不消费（WB 无方法）——P5 可断言。
- REQ-UIAPI-006 settings 类型校验：无测试（服务端不校验；见 REQ-UIAPI §7.3 开放项）。
- 契约修订项（ADR-006/007/013/017）已回填 REQ-UIAPI；P1 证据不变，状态列已更新（§2.1）。

### 4.4 与 web.ts @pending 的联动

- REQ-UIAPI §6.3 已逐项给出 WB @pending 21 项的核对状态：REQ-BUG-2 字段已由 ADR-006 定稿；/api/suggest、/api/meta 已由 P2-W2j 补齐；其余字段以 REQ-UIAPI 为 wire 权威。
- 仍待插件域回复的 wire 争议项（game/paused 首帧存在性、events.attr、truck 配置键）见 REQ-UIAPI §7.1；不影响其余接口 P3 化。

### 4.5 仍待跨域确认（不阻塞 P3 主路径）

| 项 | 本域契约 | 待确认方 | 影响 |
|---|---|---|---|
| game/paused 首帧前存在性 | UIAPI wire：可省略（首帧后恒有）；PLUG 称恒存在；TEL 称首帧前省略 | REQ-PLUG/TEL | 若要求恒有，server 需首帧前合成默认值（契约变更） |
| events.attr 字段集合 | **已关闭**：UIAPI 只承诺 object[]/最近 5 条/旧→新；元素权威=REQ-PLUG §2.3/REQ-PLUG-026（attr 开放 JSON，观测字段见 PLUG §2.3） | PLUG 已定稿 | 客户端只读 id/attr，不假设闭集；无需再等回复 |
| truck 配置键集合 | 原样透传 cfg.truck（无则 {}）；WEB 消费 rpm.limit/fuel.capacity | REQ-PLUG/TEL | 完整键集合用于 WB 类型标注，非 wire 阻塞 |
| REQ-LAUNCH/PLAT 环境变量总表 | CODRIVER_PLUGIN_WS/TEST_MODE/LOG_LEVEL/DATA_DIR/RESOURCES_DIR/--port 0 等 | REQ-LAUNCH/PLAT | 本域只引用；P5 依赖 ADR-013 落地 |

## 5. 维护规则

1. REQ-UIAPI 或 WP7 测试变更时同一提交更新本表；新增 WP7 用例必须映射到 REQ（无悬空）。
2. P3 阶段把 TBD-UIAPI-###x 固化为实际 Go 测试名；P4 完成后把 Go 包/端点路径回填 §2。
3. 本文件 §1/§2 的“P1 证据”必须在真实 map 环境复跑（§4.1）；CI 环境无数据时标 conditional，不得宣称通过。
4. ADR-006/007/013/017 的契约修订已回填 REQ-UIAPI 并登记 §2.1；后续决策变更必须同步本表 §2.1/状态列。
5. §4.5 的插件域回复项（game/paused/events.attr/truck）到达后，更新 REQ-UIAPI §7.1/§2.4 与本表状态。
6. 抽查：随机 5 个 WP7 用例能在 §1 找到 REQ；随机 5 条 REQ 能在 §2 找到测试或 §4 缺口记录；随机 5 条 WB @pending 能在 §3/REQ-UIAPI §6.3 找到结论。

---
生成记录：2026-12-03（P2 修订版 task-84），依据 REQ-UIAPI.md（66 REQ，ADR-006/007/008/013/017 修订）、WP7 14 文件/80 用例、WP8 8 文件/137 用例、web.ts；映射由脚本校验（80/80 用例映射，66/66 REQ 有条目，62 有 WP7 证据、4 缺口）；本轮契约修订 14 项登记 §2.1，仍待插件域回复 4 项（§4.5）。

### 4.6 P2 收口记录（task-109）

| 项 | REQ/位置 | 变更 | 状态 |
|---|---|---|---|
| events attr 权威 | REQ-UIAPI §2.4 events 行、§7.1/§7.2/§9 | 引用 REQ-PLUG §2.3 + REQ-PLUG-026；attr 开放 JSON；删除“待 PLUG 回复”互指 pending | fixed |
| 单位/计数/字段 | REQ-UIAPI §0.3/§2.4/§2.5/§2.6/§6 | 已在 task-84 完成，task-109 未变更 | fixed（维持） |

