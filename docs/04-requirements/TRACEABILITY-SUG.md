# TRACEABILITY-SUG — 建议域 REQ ↔ P1 测试 ↔ 输入/接口锚点 ↔ P3 计划

| 项目 | 值 |
|---|---|
| 状态 | **P2 修订版（2026-12-03，plugin agent）** — task-109 按 ADR-017 改写 REQ-SUG 单位链并关闭 Q2；本表 §8 记录修订 |
| 对应需求 | `docs/refactor/04-requirements/REQ-SUG.md`（62 条功能 REQ + 8 条 CLEANUP 候选 = 70 条） |
| 需求↔测试基线 | WP7 测试（`src/packages/apps/codriver/tests/server/`，具体用例名见 §1/§2）；WP7R 报告；REQ-TEL/REQ-UIAPI/REQ-NAV/REQ-MAP 的对应条目 |
| 接口锚点 | `docs/refactor/05-interfaces/plugin.ts`（PressScheduler/PRESS_POLICY/ServerPluginClientPort/WebPressRelayPort/PluginState 等边界）；server.ts 当前无 export（WP7R 缺陷 1），未来 server 接口见 §4（TBD） |
| 规则 | 每条 REQ 至少映射 1 个 P1 测试或说明缺口；每个 SUG 相关 WP7 用例都映射到 REQ；P3 建立测试后回填 TBD-SUG-* |

## 0. 口径

- **WP7**：`src/packages/apps/codriver/tests/server/*.test.ts` 集成测试（真实 server + fake plugin WS + fake dashboard；真实 map 只读，skipIf 守卫）。用例名用「文件::标题」简写。
- **输入证据（TEL/HARN）**：REQ-TEL 的派生输入（fuelPct/damage/rest/placeHere/restPlan）与 P1-WP9 插件 harness 断言（遥测/WS/press），说明 SUG 依赖的上游契约。
- **P3**：`TBD-SUG-xxx` = clean-room Go server 建议域测试计划；P3 固化后替换为实际测试名。
- **app-server 待确认**：REQ Q1-Q14；§6 汇总。

## 1. REQ → P1 测试 → 输入/接口锚点 → P3 计划（70 条）

| REQ | P1 测试证据（WP7） | 输入/上游证据 | 接口锚点 | P3 计划 |
|---|---|---|---|---|
| REQ-SUG-001 | WP7 suggestions「auto-accepts a repair suggestion into the route」；WP7 needs-extra「does not double-suggest a rest stop…」 | TEL-001/002 | SuggestionMode（未来）；UIAPI-006/136 | TBD-SUG-001a |
| REQ-SUG-002 | WP7 suggestions（5200 ms 节流/多条）；needs-extra「no suggestion while standing」「no double-suggest」 | TEL-002/TEL-047 | NeedsScheduler（未来） | TBD-SUG-002a |
| REQ-SUG-003 | WP7 suggestions「suggests a fuel stop when fuel is low…」；needs-extra「logs and skips…」 | TEL-030（fuelPct） | SuggestionEngine.fuel（未来） | TBD-SUG-003a |
| REQ-SUG-004 | WP7 suggestions「auto-accepts a repair suggestion…」；needs-extra「speaks route-aware suggestion details…」 | TEL-031（damageInfo） | SuggestionEngine.service（未来） | TBD-SUG-004a |
| REQ-SUG-005 | WP7 suggestions「suggests a rest stop without a route plan…」；job-delivery「suggests a rest plan…」「plans waiting/resting…」；job-extra「suggests a required rest…」 | TEL-033/017 + NAV-036（restPlan） | SuggestionEngine.rest（未来） | TBD-SUG-005a |
| REQ-SUG-006 | WP7 needs-extra「applies the fuel/rest preference filters」；suggestions「finds fuel/rest/mechanic…」 | MAP facilities | CandidateFilter（未来） | TBD-SUG-006a |
| REQ-SUG-007 | WP7 suggestions「detects the Enter spots…（actionPrompt disabled→here null）」；needs-extra「standing on a spot」 | TEL-038（placeHere） | ActionPromptResolver（未来） | TBD-SUG-007a |
| REQ-SUG-008 | WP7 suggestions「speaks it（voice.output=device）」；controls（voice off）；driving（语音） | UIAPI-119 / PLAT | SuggestionVoice（未来） | TBD-SUG-008a |
| REQ-SUG-010 | WP7 suggestions「without a truck position nothing can be found（404）」；needs-extra「logs and skips without position」 | TEL-037（truckLngLat/truckState） | CandidateSearch（未来） | TBD-SUG-010a |
| REQ-SUG-011 | WP7 needs-extra（真实地图候选/偏好）；suggestions「finds fuel/rest/mechanic…」 | MAP stops/facilities/DLC guard | CandidateSearch（未来） | TBD-SUG-011a |
| REQ-SUG-012 | WP7 suggestions「finds the best stop on a route (detour scoring)」；needs-extra「measures fuel/rest candidates on an active route…」 | NAV route/routeProgress | BestStopAlgorithm（未来） | TBD-SUG-012a |
| REQ-SUG-013 | WP7 suggestions「nearly empty tank range prunes distant candidates」；needs-extra「short fuel range prunes」 | TEL-014（fuel.range） | BestStopAlgorithm | TBD-SUG-013a |
| REQ-SUG-014 | WP7 suggestions「rest timer running out prunes far rest candidates」；needs-extra「short rest timer prunes」 | TEL-017（rest.stop） | BestStopAlgorithm | TBD-SUG-014a |
| REQ-SUG-015 | WP7 suggestions「finds the best stop on a route (detour scoring)」；needs-extra「survives a router that cannot plan candidates」 | NAV/legFrom | BestStopAlgorithm | TBD-SUG-015a |
| REQ-SUG-016 | WP7 suggestions「finds fuel/rest/mechanic stops on request」；needs-extra 偏好/命名用例 | TEL-037 | BestStopAlgorithm | TBD-SUG-016a |
| REQ-SUG-017 | WP7 needs-extra「names stations with their map description」；suggestions（stop.name/facilities） | MAP stopName/facilities | SuggestionPresenter（未来） | TBD-SUG-017a |
| REQ-SUG-018 | WP7 needs-extra「survives a router that cannot plan candidates (both catch arms)」 | — | BestStopAlgorithm | TBD-SUG-018a |
| REQ-SUG-020 | WP7 suggestions（nodeUid undefined）；WP7 http-routes（hello/suggestion） | UIAPI §2.6 | Suggestion schema（plugin.ts 无直接符号；未来 Suggestion 类型） | TBD-SUG-020a |
| REQ-SUG-021 | WP7 suggestions（id/reason/stop 字段间接断言） | TEL/UIAPI | SuggestionFactory（未来） | TBD-SUG-021a |
| REQ-SUG-022 | WP7 suggestions「Fuel at / Rest needed in」；job-extra「Too early」；needs-extra「Nearest/Easiest」 | — | ReasonCatalog（未来） | TBD-SUG-022a |
| REQ-SUG-023 | WP7 suggestions「speaks it（A fuel station/tap Add to route）」；needs-extra「on your way / minutes extra」 | UIAPI-119 | SuggestionVoice | TBD-SUG-023a |
| REQ-SUG-024 | WP7 suggestions（distance>0/duration≥0/detour≥0）；UIAPI §2.6 @pending | UIAPI §2.6 | Suggestion schema | TBD-SUG-024a |
| REQ-SUG-025 | WP7 needs-extra「re-sends them in hello」；suggestions（accept/dismiss→null） | UIAPI-102/106 | hello/suggestion 广播 | TBD-SUG-025a |
| REQ-SUG-030 | WP7 suggestions（dismiss 后不再建议）；http-routes（no data accept/dismiss 200） | UIAPI-106/136 | SuggestionStore（未来） | TBD-SUG-030a |
| REQ-SUG-031 | WP7 suggestions「suggests a fuel stop…」「suggests a rest stop…」 | UIAPI-106 | SuggestionStore | TBD-SUG-031a |
| REQ-SUG-032 | WP7 suggestions「auto-accepts a repair suggestion…」；job-extra「auto-accepts rest…」 | UIAPI-136 | SuggestionStore | TBD-SUG-032a |
| REQ-SUG-033 | WP7 controls（suggestions:off 启动配置） | UIAPI-006 | SuggestionStore | TBD-SUG-033a |
| REQ-SUG-034 | WP7 suggestions「accepting one into the route」；http-routes accept 200 | UIAPI-113/106 | SuggestionLifecycle（未来） | TBD-SUG-034a |
| REQ-SUG-035 | WP7 suggestions「dismissing it silences…」；job-* dismiss 后继续 | UIAPI-136 | SuggestionLifecycle | TBD-SUG-035a |
| REQ-SUG-036 | WP7 driving「announces arrival…」间接；suggestions dismiss | TEL/NAV-036、UIAPI-137 | QuietPolicy（未来） | TBD-SUG-036a |
| REQ-SUG-040 | WP7 job-delivery「suggests a rest plan while driving a job route」「plans waiting/resting…」；job-extra「suggests a required rest…」 | NAV-036（restPlan） | RestPlanConsumer（未来） | TBD-SUG-040a |
| REQ-SUG-041 | WP7 job-delivery「…becomes a suggestion at the warning threshold」；job-extra rest 用例 | NAV-036 | RestPlanConsumer | TBD-SUG-041a |
| REQ-SUG-042 | WP7 job-extra「Too early detail truthy」；job-delivery（三种 reason + detail） | NAV-036 | SuggestionFactory | TBD-SUG-042a |
| REQ-SUG-043 | WP7 job-extra「suggests a required rest stop and auto-accepts it」 | NAV-036/UIAPI-136 | SuggestionLifecycle | TBD-SUG-043a |
| REQ-SUG-044 | WP7 suggestions「suggests a rest stop without a route plan（Rest needed in）」 | TEL-017 | SuggestionEngine.rest | TBD-SUG-044a |
| REQ-SUG-050 | WP7 suggestions「detects the Enter spots…（moving/paused/disabled→null）」；needs-extra「standing on a spot」 | TEL-038 | ActionPromptResolver | TBD-SUG-050a |
| REQ-SUG-051 | WP7 suggestions「detects the Enter spots at companies, pumps and parking places」；needs-extra「finds a station action spot」 | MAP prefabDescriptions | ActionPromptResolver | TBD-SUG-051a |
| REQ-SUG-052 | WP7 suggestions（here 字段类型/company jobPlace）；needs-extra（action 名称） | TEL-038、UIAPI §2.4 | HereSchema（未来） | TBD-SUG-052a |
| REQ-SUG-053 | WP7 suggestions（company spot 断言）；P3 计划 | TEL-038/UIAPI | ActionPromptResolver | TBD-SUG-053a |
| REQ-SUG-054 | WP7 needs-extra「finds a station action spot at a fuel station（station naming branches）」 | MAP | ActionPromptResolver | TBD-SUG-054a |
| REQ-SUG-060 | WP7 controls「switches the engine off…」「starts the engine…」「toggles…」「stopped with electrics off」 | UIAPI-114 | EngineController（未来） | TBD-SUG-060a |
| REQ-SUG-061 | WP7 controls「refuels to full…」「stops when taps again」「stops when drives off」「without capacity」；dlc-timers「4 minute limit」 | UIAPI-112/115 | RefuelController（未来） | TBD-SUG-061a |
| REQ-SUG-062 | WP7 controls「no capacity→6 s grace」；dlc-timers「6 s/3.5 s grace」 | TEL-014 | RefuelController | TBD-SUG-062a |
| REQ-SUG-063 | WP7 controls「refuels to full（先 engine 后 activate）」 | TEL-062/013 | RefuelController | TBD-SUG-063a |
| REQ-SUG-064 | WP7 controls「forwards raw dashboard button presses…」；http-routes「malformed WS frames」 | TEL-060、UIAPI-113/114/115 | InputActionParser（未来） | TBD-SUG-064a |
| REQ-SUG-070 | WP7 suggestions「speaks it」；needs-extra「speaks route-aware details」 | UIAPI-119 | SuggestionVoice | TBD-SUG-070a |
| REQ-SUG-071 | WP7 driving「announces arrival and speaks」；job-extra「arrival at job destination」 | UIAPI-108/NAV-036 | StopVoice（未来） | TBD-SUG-071a |
| REQ-SUG-072 | WP7 suggestions/controls/driving；WP8 消费 | UIAPI-106/108/112 | 消息触发（跨域） | TBD-SUG-072a |
| REQ-SUG-073 | WP7 http-routes「lists voices and tests the voice」；driving 语音 | PLAT/UIAPI-119 | TTS 边界 | TBD-SUG-073a |
| REQ-SUG-080 | WP7 needs-extra「logs and skips…」「router cannot plan」；suggestions「404 without position」 | TEL-037 | Degradation（未来） | TBD-SUG-080a |
| REQ-SUG-081 | WP7 suggestions「paused→here null」；bootstrap-defaults（无插件启动） | TEL-005/006 | Degradation | TBD-SUG-081a |
| REQ-SUG-082 | WP7 controls（engine 防重入/refuel 单例） | — | ConcurrencyPolicy（未来） | TBD-SUG-082a |
| REQ-SUG-083 | 无 P1 直接测试 | — | StaleSuggestionPolicy（未来） | TBD-SUG-083a |
| REQ-SUG-084 | WP7 用例运行时长（<60 s/用例） | NFR | Performance（未来） | TBD-SUG-084a |
| REQ-SUG-085 | WP7 全部用例（无鉴权直调 HTTP/WS） | UIAPI-131 | Security 边界 | TBD-SUG-085a |
| REQ-SUG-086 | WP7 suggestions/needs-extra（日志文本部分断言） | — | Observability（未来） | TBD-SUG-086a |
| REQ-SUG-090 | TEL 映射（WP7 遥测用例）+ SUG 用例共用 fake plugin 帧 | TEL §2.7/§6；Q1 | 数据源边界 | TBD-SUG-090a |
| REQ-SUG-091 | WP7 suggestions/controls/http-routes + WP8 消费 | UIAPI-106/112/113/114/115/136 | 协议边界 | TBD-SUG-091a |
| REQ-SUG-092 | WP7 job-delivery/job-extra/driving/suggestions | NAV-031/033/036/037 | 算法边界 | TBD-SUG-092a |
| REQ-SUG-093 | WP8 web/app-comms（suggestion/here/refuel） | UIAPI/WEB | UI 边界 | TBD-SUG-093a |
| REQ-SUG-094 | WP7 synthetic-map/game-docs-default + suggestions/needs-extra | MAP §3.5-§3.6 | 数据边界 | TBD-SUG-094a |
| REQ-SUG-095 | WP7 http-routes voices/driving 语音 | PLAT/GLOSS | 平台边界 | TBD-SUG-095a |
| REQ-SUG-CLEANUP-01 | WP7R/无 P1 | TEL-047 | ConcurrencyPolicy | TBD-SUG-CL01 |
| REQ-SUG-CLEANUP-02 | WP7 suggestions/http-routes（手动 suggest 行为） | UIAPI-022 | ManualSuggestPolicy | TBD-SUG-CL02 |
| REQ-SUG-CLEANUP-03 | 无 P1 | NAV route | StaleSuggestionPolicy | TBD-SUG-CL03 |
| REQ-SUG-CLEANUP-04 | WP7R（replan 失败路径） | NAV/UIAPI | AcceptRollbackPolicy | TBD-SUG-CL04 |
| REQ-SUG-CLEANUP-05 | 无 P1 | UIAPI-123 | PersistencePolicy | TBD-SUG-CL05 |
| REQ-SUG-CLEANUP-06 | WP7 suggestions（auto 路径无对象断言） | UIAPI-106/136 | AutoModePolicy | TBD-SUG-CL06 |
| REQ-SUG-CLEANUP-07 | WP7 needs-extra（router cannot plan 的耗时） | TEL-047/NFR | BestStopAlgorithm | TBD-SUG-CL07 |
| REQ-SUG-CLEANUP-08 | 无 P1（单位文档）/TEL Q1 | UIAPI §2.6；TEL-CLEANUP-01 | Schema/Unit policy | TBD-SUG-CL08 |

## 2. WP7 测试文件 → REQ 映射（SUG 相关）

> 说明：WP7R 第 2 轮为 10 文件/60 用例；当前树 16 文件（约 80 用例，第 3 轮新增）。未列出的用例属其它域（UIAPI/NAV/TEL/PLAT/MAP），本表只映射 SUG 行为相关用例。

| 测试文件 | SUG 相关用例 | 映射 REQ |
|---|---|---|
| suggestions.test.ts（6 用例） | 「suggests a fuel stop when fuel is low and speaks it」「auto-accepts a repair suggestion into the route」「suggests a rest stop without a route plan…」「finds fuel/rest/mechanic stops on request…」「finds the best stop on a route (detour scoring)」「detects the “Enter” spots…」 | 001/003/004/005/010-017/020-024/031/032/034/035/044/050-054/070/080 |
| needs-extra.test.ts（9 用例） | 「survives a router that cannot plan candidates」「names stations with their map description」「applies the fuel/rest preference filters」「does not suggest anything while standing on an action spot」「does not double-suggest a rest stop already on the route」「logs and skips a suggestion when there is no position」「speaks route-aware suggestion details and re-sends them in hello」「finds a station action spot at a fuel station」「measures fuel/rest candidates on an active route…」 | 001/002/006/010-015/017/018/020/023/025/030/036/044/050-054/070/080 |
| controls.test.ts（9 用例） | 4 engine 用例 + 4 refuel 用例 + 「forwards raw dashboard button presses with the hold clamp」 | 060/061/062/063/064 |
| job-extra.test.ts（6 用例） | 「suggests a required rest stop and auto-accepts it, then suggests a wait」「announces arrival at a job destination…」 | 036/042/043/071 |
| job-delivery.test.ts（9 用例） | 「suggests a rest plan while driving a job route」「plans waiting and resting at the last stop around the delivery window」 | 005/040/041/042/043 |
| http-routes.test.ts（14 用例） | 「answers the route/suggestion endpoints when there is no data yet」「sends hello and 10 Hz state snapshots…」「forwards dashboard presses to the plugin and clamps hold times」「tolerates malformed request bodies and WebSocket frames」 | 020/025/030/034/035/059（TEL）/064/085 |
| driving.test.ts（4 用例） | 「announces arrival at the destination and clears the route」 | 071（语音/quiet 边界） |
| 其余（bootstrap/game-docs/dlc-timers/network/routing/synthetic-map/suggestions 之外） | 非 SUG 直接用例（TEL/UIAPI/NAV/MAP/PLAT） | 见 REQ-TEL/UIAPI/NAV/MAP 映射 |

## 3. 上游输入（TEL/WP9）→ SUG 假设

| 上游证据 | 提供的输入 | SUG 假设/REQ |
|---|---|---|
| WP9 HARN#11-16（43 channel 注册/类型/flags/feed） | fuel.amount/wear/rest.stop/placement/speed 等原值 | SUG 阈值的输入存在且按 PLUG 契约（TEL-030/031/017） |
| WP9 HARN#17-39（/state schema、值精度、事件） | ch/cfg/events 结构 | SUG 读取 fuelPct/damageInfo/rest/placement（TEL-055/056） |
| WP9 HARN#49-55（WS ~60Hz/首帧/RST） | 插件在线与帧到达节奏 | needs 检查由插件帧驱动（SUG-002/084）；断线时暂停（SUG-081） |
| WP9 HARN#85-100（press/hold 时序） | 53 mix 与 hold 语义 | engine/refuel 动作的 press 语义（SUG-060/061/062；TEL-060/062） |
| REQ-TEL-030/031/017/033/038 | fuelPct/damageInfo/rest.stop/deliveryTiming/placeHere 输入 | SUG-003/004/005/040/050 的输入契约 |
| REQ-NAV-036/037 | restPlan/tripPlan/deliveryTiming/到达判定 | SUG-005/040-043/071 的算法边界 |
| REQ-UIAPI-106/112/113/114/115/136 | suggestion/refuel/press/action/dismiss-quiet 线格式 | SUG-020/025/031-035/061-064/091 |

## 4. 接口锚点

### 4.1 plugin.ts 现有符号（可直接引用）

| 符号 | 用途 | REQ |
|---|---|---|
| PressScheduler / PRESS_POLICY / PressQueueOutcome | engine/refuel 动作的 press 输入 | SUG-060/061/062/064 |
| ServerPluginClientPort（plugin.ts §9 边界） | server→插件连接/发 press 的契约占位 | SUG-064/090 |
| WebPressRelayPort（plugin.ts §9 边界） | dashboard→server 的 press/action 转发契约占位 | SUG-064/091/093 |
| PluginState / PluginStateProvider / TelemetryChannelName | 建议输入（fuel/wear/rest/placement）来源 | SUG-003/004/005/050/090 |
| WebSocketStrictnessPolicy / ClientCapacityPolicy 等策略钩子 | 与 SUG 无直接关系（边界） | — |

### 4.2 未来 server 接口（P2 从 server.ts 抽出；Q12）

| 拟定接口 | 职责 | REQ |
|---|---|---|
| SuggestionEngine / NeedsScheduler | 需求检测、门控、5 s 节流、优先级 | SUG-001-005/082 |
| CandidateSearch / BestStopAlgorithm | 候选池、bbox、绕行评分、无路线回退 | SUG-010-018 |
| SuggestionFactory / SuggestionStore / SuggestionLifecycle | schema/reason/单实例/accept/dismiss/quiet/hello | SUG-020-025/030-036 |
| RestPlanConsumer | restPlan→建议构造 | SUG-040-044 |
| ActionPromptResolver | spot 表/here/action 映射 | SUG-050-054 |
| EngineController / RefuelController | action:engine/refuel 状态机 | SUG-060-064 |
| SuggestionVoice / StopVoice | say 文本与触发 | SUG-070-073 |

## 5. 覆盖缺口与证据缺口

| 缺口 | 说明 | 处理 |
|---|---|---|
| WP7 覆盖率未达门禁 | WP7R 第 2 轮 lines 97.13%/branches 87.52%/functions 97.92%，第 3 轮进行中 | 以最终 WP7 数字与本映射为准（Q11） |
| auto 模式语义 | 只有“路线出现 stop”断言；无“是否广播 suggestion 对象/服务端语音结尾”断言 | TBD-SUG-032a/CL06；Q3 |
| 手动 /api/suggest 边界 | 未覆盖 auto 模式下的手动建议、dismissedUntil/heading 绕过、重复调用 | TBD-SUG-CL02；Q4 |
| 陈旧建议 | 无 pending 期间 replan 后 accept 的用例 | TBD-SUG-083a；Q7 |
| quiet/dismiss 精确时长 | 未直接测 15 min/30 min 窗口与重启清零 | TBD-SUG-035a/036a/CL05；Q5/Q13 |
| checkNeeds 重入 | 无并发/慢路由场景 | TBD-SUG-082a/CL01；Q6 |
| refuel 暂停/断线 | 无 paused/插件断线下的 refuel 用例 | TBD-SUG-063a；Q14 |
| engine 暂停/断线 | 无用例 | TBD-SUG-060a（P3） |
| Enter spot DLC guard/边界 | 真实地图扫描用例存在，但无 DLC 未拥有/半径边界精确断言 | TBD-SUG-051a/054a |
| 多客户端一致性 | 无“两个 dashboard 同时 accept/refuel”用例 | TBD-SUG-064a/085a |
| HTTP 建议端点错误体 | 无“无候选 404 错误文案”精确断言 | TBD-SUG-080a |
| 建议单位 golden | distance/duration/detour 精确换算值未逐项断言 | TBD-SUG-024a |
| server 接口锚点 | server.ts 无 export/close（WP7R 缺陷 1） | P2 抽接口（Q12）后回填 §4.2 |
| Q1 崩溃风险 | TEL 发现；SUG 的全部用例依赖 server 存活 | Q1；app-server 实测后补异常遥测测试 |

## 6. 待 app-server/跨域确认（对应 REQ-SUG §7 Q1-Q14）

| # | 待确认 | 影响的 REQ/TRACE |
|---|---|---|
| Q1 | TEL Q1 崩溃风险（合法 JSON 异常形状） | 全部 SUG；§5 |
| Q2 | detour 单位/90 阈值定稿 | SUG-024/CL08 |
| Q3 | auto 模式是否广播对象/自动添加消息 | SUG-032/CL06 |
| Q4 | 手动 /api/suggest 是否尊重模式/quiet/heading | SUG-030/CL02 |
| Q5 | suggestion/dismiss/quiet 是否持久化 | SUG-035/036/CL05 |
| Q6 | checkNeeds 单飞/取消 | SUG-082/CL01 |
| Q7 | 陈旧建议刷新/失效 | SUG-083/CL03 |
| Q8 | 动作命令 ack/失败反馈 | SUG-064（UIAPI-113/114/115） |
| Q9 | fuel 点点击流程（refuel vs activate） | SUG-093 |
| Q10 | 候选路由并发/超时/指标 | SUG-084/CL07 |
| Q11 | WP7 最终覆盖率/新增用例 | §1/§2 P1 列 |
| Q12 | server.ts 导出工厂/接口 | §4.2 |
| Q13 | quietAfterStop kind 集 | SUG-036 |
| Q14 | refuel 暂停/断线立即结束 | SUG-063 |

## 7. 维护规则

1. WP7 新增/重命名建议相关用例 → 更新 §2 与 §1 的 P1 列；WP7 最终覆盖率回填 §5。
2. app-server 对 Q1-Q14 的结论 → 更新 REQ-SUG 对应条目（去 @pending）与本文 §6/§5。
3. P3 建立 TBD-SUG-* 后 → §1 P3 列替换实际测试名；新增接口契约测试同步 §4。
4. REQ-TEL/UIAPI/NAV/MAP 字段变更 → 同步 §3/§4 与 REQ-SUG 边界条目。
5. 本表与 `REQ-SUG.md` 必须同批更新；只改一方视为不一致。
## 8. P2 修订记录（task-109，ADR-017）,,| 修订项 | 影响 REQ | 变更 | 依据 | 状态 |,|---|---|---|---|---|,| SUG 单位链/字段标签 | REQ-SUG-024、§2.4 stop 单位表、§0.3-3/6、§0.4、CLEANUP-08、Q2 | game metre/game second → display distance/display time（physical metre/second × MAP_SCALE=20，仅标称显示）；detour=display time，90 为 display 秒；补 ADR-017 引用 | ADR-017；REQ-MAP §1；REQ-UIAPI §2.6 | fixed |,| Q2 关闭 | REQ-SUG Q2 | detour 单位已由 ADR-017/UIAPI §2.6 定稿；不再等待 app-server | ADR-017 | closed |,,> 说明：§1/§2 的 P1 用例映射不变；P3 TBD-SUG-* 断言按 display 单位解释，不按 game metre/game second 旧标签。
