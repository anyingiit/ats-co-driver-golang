# TRACEABILITY-LAUNCH — REQ-LAUNCH ↔ P1-WP6 测试 ↔ 源码 追踪矩阵

| 项目 | 值 |
|---|---|
| 状态 | **v0.2 修订（2026-12-03，task-87）**：回写 ADR-013/003（P0-003/004/007 + P1-014/015/016/021） |
| 对应需求 | `docs/refactor/04-requirements/REQ-LAUNCH.md`（**86 条 REQ** = P1 legacy 74 + GO 12） |
| 依据基准 | P1 legacy 行为快照：分支 `golang-rebuild`，HEAD `65ff95f`（launcher 于 macOS arm64 实测：platform mock、FakeChild、真实 setup HTTP server）；Go 契约依据 ADR-013 + `06-go-design/cli-lifecycle.md` |
| 规则 | P1 legacy 每条 REQ ≥1 测试映射（§1/§2）；P4 Go 新增 `REQ-LAUNCH-GO-*` 见 REQ-LAUNCH §19 与本表 §2.2；P3 起的 Go 测试名回填（`TBD-LAUNCH-*` 为计划 ID，P3 固化） |
| 配套 | `REQ-LAUNCH.md`、`REQ-PLAT.md`、`TRACEABILITY-PLAT.md`（平台层行为在彼处追踪） |

## 1. P1-WP6 launcher 测试文件 → REQ 映射（反向）

> 文件路径相对 `src/packages/apps/codriver/tests/`；合计 30 例（4 文件）。共同手段：import 前设置 `CODRIVER_HOME`（os.tmpdir 夹具）、随机 `CODRIVER_PORT`、mock `./platform` 与 `node:child_process`，用真实 setup HTTP server + 轮询 `/setup/status` 驱动流程；产品内 1800ms 交接等待由测试侧 `setTimeout` spy 缩短为 0（不改产品源码）。

### 1.1 `launcher/launcher-flow.test.ts`（6 例）

| describe 组 / 用例 | 用例数 | 覆盖 REQ |
|---|---|---|
| 首启全流程（runs the five steps, serves the setup page and hands over to the server） | 1 | FLOW-004, FLOW-006, HOME-001, HOME-002, HOME-003, STATE-001, STATE-002, STATE-003, STATE-004, SETUP-001, SETUP-002, SETUP-003, SETUP-004, SETUP-005, SETUP-006, GAME-002, GAME-004, GAME-005, MAP-001..010, SERVER-001, SERVER-002, SERVER-003, SERVER-004, PAGE-005, VOICE-002, VOICE-003, CLI-002 |
| Up to date（uses an up-to-date map and an already downloaded voice without rebuilding） | 1 | GAME-001, MAP-002, MAP-003, STATE-004, VOICE-001, SERVER-001, SERVER-002, SERVER-003 |
| 断点续建（resumes a map build where it stopped） | 1 | GAME-004, MAP-004, MAP-005, MAP-006, MAP-009, MAP-011 |
| 默认端口（defaults to port 8080 when CODRIVER_PORT is not set） | 1 | FLOW-002, FLOW-005（2xx 分支）, FLOW-006 |
| 已运行（opens the connect page when Co-Driver is already running） | 1 | FLOW-005, PAGE-004 |
| 端口冲突 + uncaughtException | 1 | SETUP-001, FLOW-006, ERR-007, ERR-008 |

### 1.2 `launcher/launcher-setup.test.ts`（2 例）

| describe 组 / 用例 | 用例数 | 覆盖 REQ |
|---|---|---|
| 手选游戏目录（waits for the player to pick a folder, validates it and stores it） | 1 | GAME-001, GAME-002, GAME-003, STATE-003, SETUP-002, SETUP-003, SETUP-004, SETUP-005, SETUP-006, PAGE-003 |
| 无 URL 请求（serves the page for a request without a URL） | 1 | SETUP-006, SETUP-002（默认 HTML 分支） |

### 1.3 `launcher/launcher-plugin.test.ts`（9 例）

| describe 组 / 用例 | 用例数 | 覆盖 REQ |
|---|---|---|
| 插件安装与 controls 修补全分支（copies the plugin and enables the dashboard buttons in every profile） | 1 | PLUGIN-002, PLUGIN-003, PLUGIN-007, PLUGIN-008, STATE-002, STATE-003 |
| 已安装 + 游戏运行中（keeps an up-to-date plugin and warns that the game is running） | 1 | PLUGIN-002, PLUGIN-007, PLUGIN-008 |
| Windows 全新安装文案（installs a fresh plugin on Windows with the Windows wording） | 1 | PLUGIN-003, PLUGIN-007 |
| 文件被占用 EBUSY（warns when the plugin file is busy because the game is running） | 1 | PLUGIN-004, PLUGIN-001（plugin 步骤仍执行） |
| macOS 权限失败仍修补（explains a macOS permission failure and still patches the profiles） | 1 | PLUGIN-005, PLUGIN-008 |
| Windows UAC 提权成功（installs through an elevated PowerShell copy on Windows） | 1 | PLUGIN-005, PLUGIN-007 |
| UAC 被拒绝（gives manual copy instructions when the elevated copy is declined） | 1 | PLUGIN-005 |
| 未知复制错误（reports an unexpected copy error with its message） | 1 | PLUGIN-006 |
| controls 修补异常不阻断（logs a broken controls check instead of failing the start） | 1 | PLUGIN-008, PLUGIN-009, ERR-009 |

### 1.4 `launcher/launcher-map-voice.test.ts`（13 例）

| describe 组 / 用例 | 用例数 | 覆盖 REQ |
|---|---|---|
| 地图失败全分类 + 重试（explains every kind of map failure and resumes on Try again） | 1 | MAP-001, MAP-004, MAP-006, MAP-007, MAP-009, MAP-010, MAP-012, ERR-001, ERR-002, ERR-003, ERR-004, ERR-005, ERR-006, STATE-003, SETUP-004 |
| Windows 地图失败分类（explains a map failure on Windows and retries into a successful build） | 1 | MAP-012, ERR-002, ERR-005, ERR-006 |
| 产物不完整/进度损坏重建（rebuilds when the map files are incomplete or the progress file is corrupt） | 1 | MAP-003, MAP-004, MAP-005, MAP-006, MAP-009, MAP-010 |
| 版本不同重建（rebuilds when the stamp and progress belong to a different game version） | 1 | MAP-001, MAP-002, MAP-004, MAP-005 |
| 语音下载：HTTP 错误（warns when the voice download returns an error status） | 1 | VOICE-002, VOICE-003, VOICE-004 |
| 语音下载：无 body（warns when the voice download has no body） | 1 | VOICE-003, VOICE-004 |
| 语音下载：非 Error 抛出（warns with a non-Error download failure） | 1 | VOICE-003, VOICE-004 |
| 语音下载：写入失败/背压（warns when writing the voice file fails mid-download） | 1 | VOICE-003, VOICE-004 |
| 语音下载：关闭阶段失败（warns when the download stream fails while being closed） | 1 | VOICE-003, VOICE-004 |
| 语音下载成功（已知长度，progress）（downloads the voice with a progress percentage when the size is known） | 1 | VOICE-002, VOICE-003 |
| 语音下载成功（无 content-length）（downloads the voice when the server sends no content length） | 1 | VOICE-002, VOICE-003 |
| 非 Error 地图失败（logs a non-Error map failure through the fallback branch and recovers） | 1 | ERR-001, ERR-002（非 Error 分支）, ERR-005, MAP-012 |
| 防御性空 tail 分支（renders a reason when the log has no last line at all） | 1 | ERR-002（`?? ''` 不可达分支，见 §3 注记）, ERR-005 |

**合计**：4 文件 / 30 用例；每例至少映射 1 条 REQ。

> **v0.2（2026-12-03，task-87）**：REQ 总数 74→**86**（P1 legacy 74 条保持原编号/证据不变 + ADR-013 新增 **REQ-LAUNCH-GO-001..012**）。本表 §1/§2 的 P1 映射仅证明 **P1 legacy（TS/Node）行为**；P4 Go 目标以 GO-01x 为准（§2.2），与 P1 冲突处按 ADR-013/003 作为有意差异由 P5 按修复后验收。setup 错误语义（SETUP-003）已按 ADR-003 双栏改写：P1 测试只覆盖 legacy 正常路径，修正语义由 P5/P3 覆盖。

## 2. REQ → 源码依据 → P1 测试 → P3 计划（正向）

> 状态列：✅ = 有 P1 直接测试映射；⚠ = 无直接 P1 测试（需 P3/P5 补齐，见 §3）。P3 列为计划 Go 测试 ID。

| REQ | 标题 | 源码依据 | P1 测试映射 | P3 计划 | 状态 |
|---|---|---|---|---|---|
| REQ-LAUNCH-FLOW-001 | 版本常量 | launcher.ts:36；status.version（launcher.ts:93-99）。 | 所有 setup 状态用例断言 `version `= `'1.0.4'` | TBD-LAUNCH-FLOW-001 | ✅ |
| REQ-LAUNCH-FLOW-002 | 监听端口 | launcher.ts:37。 | `launcher-flow.test.ts › defaults to port 8080 when CODRIVER_PORT is not set`、其余用例使用随机端口经环境变量注入 | TBD-LAUNCH-FLOW-002 | ✅ |
| REQ-LAUNCH-FLOW-003 | 安装布局与解释器 | launcher.ts:38-40,53。 | 起 server 与工具子进程的 spawn 参数断言（含 --max-old-space-size=12288） | TBD-LAUNCH-FLOW-003 | ✅ |
| REQ-LAUNCH-FLOW-004 | 启动横幅与主流程顺序 | launcher.ts:728-798。 | `launcher-flow.test.ts › runs the five steps, serves the setup page and hands over to the server`、`uses an up-to-date map...`、`resumes a map build where it stopped` | TBD-LAUNCH-FLOW-004 | ✅ |
| REQ-LAUNCH-FLOW-005 | 已运行探测与单实例行为 | launcher.ts:715-724,732-736。 | `launcher-flow.test.ts › opens the connect page when Co-Driver is already running`（200 时会打开 /connect 且只发一次 /api/connect）、`reports a setup-page port conflict...`（500 时继续启动） | TBD-LAUNCH-FLOW-005 | ✅ |
| REQ-LAUNCH-FLOW-006 | 进程退出语义 | launcher.ts:800-807,708-711。 | `reports a setup-page port conflict and survives an uncaught exception`、server 退出码用例（`runs the five steps...` 断言 exit 3 与 null→0） | TBD-LAUNCH-FLOW-006 | ✅ |
| REQ-LAUNCH-FLOW-007 | 无 CLI 参数/无信号处理 | launcher.ts 全文无 argv/signal 处理。 | （无直接 P1 测试） | TBD-LAUNCH-FLOW-007 | ⚠ |
| REQ-LAUNCH-HOME-001 | HOME 与子目录 | launcher.ts:42-47,55-56,215。 | 所有 launcher 用例（以 os.tmpdir 作为 HOME 等价物验证目录创建与文件布局） | TBD-LAUNCH-HOME-001 | ✅ |
| REQ-LAUNCH-HOME-002 | 日志行格式与输出 | launcher.ts:57-64。 | 以 `console.log` spy 断言 `controls check failed:...`、`ERROR ...` 等行（含时间前缀）出现 | TBD-LAUNCH-HOME-002 | ✅ |
| REQ-LAUNCH-HOME-003 | 其他日志文件 | launcher.ts:337,683,701-707。 | 地图/下载用例断言 map-<label>.log 写入并被失败分类读取 | TBD-LAUNCH-HOME-003 | ✅ |
| REQ-LAUNCH-STATE-001 | 五个步骤与固定顺序 | launcher.ts:76-92。 | `runs the five steps...` 断言状态 JSON 中 steps 的 id 顺序与 label 初值 | TBD-LAUNCH-STATE-001 | ✅ |
| REQ-LAUNCH-STATE-002 | 状态枚举与 `set()` 语义 | launcher.ts:68-75,100-104。 | 通过状态轮询断言各状态与 detail；日志行断言（`[game] ok ...` 等）在 P1 控制台捕获用例中覆盖 | TBD-LAUNCH-STATE-002 | ✅ |
| REQ-LAUNCH-STATE-003 | 顶层状态对象（GET /setup/status 的 JSON 根） | launcher.ts:93-99,743,752,781-787。 | `launcher-setup.test.ts › waits for the player to pick a folder...`（needGameDir true→false）、`explains every kind of map failure and resumes on Try again`（error/reportUrl 出现与重置） | TBD-LAUNCH-STATE-003 | ✅ |
| REQ-LAUNCH-STATE-004 | 状态可见性窗口 | launcher.ts:790-797。 | `uses an up-to-date map...`（交接前轮询状态）、`runs the five steps...`（交接后服务关闭） | TBD-LAUNCH-STATE-004 | ✅ |
| REQ-LAUNCH-SETUP-001 | 服务创建与监听 | launcher.ts:625-679。 | `reports a setup-page port conflict and survives an uncaught exception`（EADDRINUSE）、所有页面对话用例（127.0.0.1 可达） | TBD-LAUNCH-SETUP-001 | ✅ |
| REQ-LAUNCH-SETUP-002 | 路由总表（精确路径匹配，基于 `new URL(req.url ?? '/', 'http://x')` 的 `pathname`） | launcher.ts:628-672。 | `launcher-flow.test.ts › runs the five steps...`（status/icon/未知路径/retry/open-logs）、`launcher-setup.test.ts › ...`（GET 落到 HTML、game-dir 400/200） | TBD-LAUNCH-SETUP-002 | ✅ |
| REQ-LAUNCH-SETUP-003 | `POST /setup/game-dir`（玩家手选游戏目录） | launcher.ts:637-650；页面调用见 setup.html（§5）。 | `launcher-setup.test.ts › waits for the player to pick a folder, validates it and stores it`（空 body 400、带引号路径 200、文件写入） | TBD-LAUNCH-SETUP-003 | ✅ |
| REQ-LAUNCH-SETUP-004 | `POST /setup/retry` | launcher.ts:651-655。 | `explains every kind of map failure and resumes on Try again`（多次重试成功）、`runs the five steps...`（无失败时调用仍 200） | TBD-LAUNCH-SETUP-004 | ✅ |
| REQ-LAUNCH-SETUP-005 | `POST /setup/open-logs` | launcher.ts:656-660。 | `runs the five steps...`（openFolder 收到 logs 路径） | TBD-LAUNCH-SETUP-005 | ✅ |
| REQ-LAUNCH-SETUP-006 | 请求 URL 与默认路由 | launcher.ts:629,630,637,651,656,661。 | `launcher-setup.test.ts › serves the page for a request without a URL (defensive req.url fallback)` | TBD-LAUNCH-SETUP-006 | ✅ |
| REQ-LAUNCH-SETUP-007 | 无认证与本地性 | launcher.ts:675。 | 用例以 127.0.0.1 请求（隐含） | TBD-LAUNCH-SETUP-007 | ✅ |
| REQ-LAUNCH-PAGE-001 | 轮询 | setup.html 脚本（`setTimeout(tick, 800)`）。 | （无直接 P1 测试） | TBD-LAUNCH-PAGE-001 | ⚠ |
| REQ-LAUNCH-PAGE-002 | 渲染契约 | setup.html `render`/`icons`。 | （无直接 P1 测试） | TBD-LAUNCH-PAGE-002 | ⚠ |
| REQ-LAUNCH-PAGE-003 | 交互请求 | setup.html 脚本。 | （无直接 P1 测试） | TBD-LAUNCH-PAGE-003 | ⚠ |
| REQ-LAUNCH-PAGE-004 | 交接检测（setup → server） | setup.html 脚本；launcher.ts:790-797。 | 模拟不了浏览器端（静态资产），但 P1 验证了 `/api/connect` 契约与交接时序 | TBD-LAUNCH-PAGE-004 | ✅ |
| REQ-LAUNCH-PAGE-005 | 报告链接兜底 | setup.html 脚本；launcher.ts:434-437。 | 断言 reportUrl 格式（`explains every kind of map failure...` 通过状态读取） | TBD-LAUNCH-PAGE-005 | ✅ |
| REQ-LAUNCH-GAME-001 | `readLauncherSettings()`：记住的游戏目录 | launcher.ts:108-114。 | `launcher-flow.test.ts › uses an up-to-date map...`（预置 launcher.json 并断言 findGameDir 收到该值）、其余用例（文件不存在 → undefined） | TBD-LAUNCH-GAME-001 | ✅ |
| REQ-LAUNCH-GAME-002 | 查找调用 | launcher.ts:740-741。 | `launcher-setup.test.ts › waits for the player...`（findGameDir 收到 undefined + 日志函数） | TBD-LAUNCH-GAME-002 | ✅ |
| REQ-LAUNCH-GAME-003 | 未找到 → 玩家手选 | launcher.ts:742-753,678。 | `launcher-setup.test.ts › waits for the player to pick a folder, validates it and stores it`（needGameDir true → POST 无效 400 仍等待 → 有效 200 唤醒并继续） | TBD-LAUNCH-GAME-003 | ✅ |
| REQ-LAUNCH-GAME-004 | gameDocs 解析 | launcher.ts:755。 | `launcher-flow.test.ts › resumes a map build where it stopped`（CODRIVER_GAME_DOCS 透传 server env）、`runs the five steps...`（未设置 → defaultGameDocs 值） | TBD-LAUNCH-GAME-004 | ✅ |
| REQ-LAUNCH-GAME-005 | 成功后状态 | launcher.ts:754。 | 所有成功流程用例（状态 detail = 目录） | TBD-LAUNCH-GAME-005 | ✅ |
| REQ-LAUNCH-PLUGIN-001 | `CODRIVER_NO_PLUGIN` 跳过 | launcher.ts:757-772。 | 所有 `launcher-flow.test.ts` / `launcher-map-voice.test.ts` 用例（skip 状态） | TBD-LAUNCH-PLUGIN-001 | ✅ |
| REQ-LAUNCH-PLUGIN-002 | 安装入口与"已是最新"判定 | launcher.ts:228-237。 | `launcher-plugin.test.ts › keeps an up-to-date plugin and warns that the game is running`（hash 一致 → Already installed，finalize 未调用） | TBD-LAUNCH-PLUGIN-002 | ✅ |
| REQ-LAUNCH-PLUGIN-003 | 复制安装路径 | launcher.ts:238-249。 | `copies the plugin and enables the dashboard buttons in every profile`（macOS 文案 + 文件复制 + finalize 调用 + plugin-paths）、`installs a fresh plugin on Windows with the Windows wording` | TBD-LAUNCH-PLUGIN-003 | ✅ |
| REQ-LAUNCH-PLUGIN-004 | 错误分类（EBUSY） | launcher.ts:250-257。 | `warns when the plugin file is busy because the game is running` | TBD-LAUNCH-PLUGIN-004 | ✅ |
| REQ-LAUNCH-PLUGIN-005 | 错误分类（EPERM/EACCES）与 Windows 提权兜底 | launcher.ts:258-296。 | `installs through an elevated PowerShell copy on Windows`（UAC 成功 + CRLF 路径记录）、`gives manual copy instructions when the elevated copy is declined`（UAC 失败 → Windows 文案含路径）、`explains a macOS permission failure and still patches the profiles`（macOS 文案） | TBD-LAUNCH-PLUGIN-005 | ✅ |
| REQ-LAUNCH-PLUGIN-006 | 其他错误 | launcher.ts:297。 | `reports an unexpected copy error with its message` | TBD-LAUNCH-PLUGIN-006 | ✅ |
| REQ-LAUNCH-PLUGIN-007 | `rememberPlugin(dst)`：插件安装路径清单 | launcher.ts:212-226。 | `copies the plugin and enables...`（首次写入，LF）、`installs a fresh plugin on Windows...`（CRLF）、`keeps an up-to-date plugin...`（大小写不敏感去重，不重写） | TBD-LAUNCH-PLUGIN-007 | ✅ |
| REQ-LAUNCH-PLUGIN-008 | controls 修补调用与 detail 追加 | launcher.ts:759-772。 | `copies the plugin and enables...`（fixed=3、2 profiles → 复数 s）、`keeps an up-to-date plugin and warns...`（skipped + ok → 关闭游戏提示）、`explains a macOS permission failure and still patches the profiles`（fail + fixed=1 → 单数 profile）、`logs a broken controls check instead of failing the start` | TBD-LAUNCH-PLUGIN-008 | ✅ |
| REQ-LAUNCH-PLUGIN-009 | 修补失败不阻断启动 | launcher.ts:769-771。 | `logs a broken controls check instead of failing the start`（随后仍完成 server 启动） | TBD-LAUNCH-PLUGIN-009 | ✅ |
| REQ-LAUNCH-MAP-001 | 游戏指纹 `gameFingerprint(gameDir)` | launcher.ts:301-315。 | 所有地图构建用例（fixtures 复算同指纹）、`rebuilds when the stamp and progress belong to a different game version` | TBD-LAUNCH-MAP-001 | ✅ |
| REQ-LAUNCH-MAP-002 | 目标指纹与旧记录 | launcher.ts:441-447。 | `runs the five steps...`（无 stamp → 构建）、`uses an up-to-date map...`（stamp 命中 → 跳过） | TBD-LAUNCH-MAP-002 | ✅ |
| REQ-LAUNCH-MAP-003 | 就绪判定（Up to date） | launcher.ts:449-453。 | `uses an up-to-date map and an already downloaded voice without rebuilding`（零工具 spawn）、`rebuilds when the map files are incomplete or the progress file is corrupt`（缺 geojson → 重建） | TBD-LAUNCH-MAP-003 | ✅ |
| REQ-LAUNCH-MAP-004 | 进度文件与断点续建 | launcher.ts:458-467。 | `resumes a map build where it stopped`（finished=['parse','graph'] 只跑 map/icons）、`rebuilds when the stamp and progress belong to a different game version` | TBD-LAUNCH-MAP-004 | ✅ |
| REQ-LAUNCH-MAP-005 | 重置语义 | launcher.ts:468-472。 | 首次构建用例（目录由构建创建）、续建用例（保留既有产物） | TBD-LAUNCH-MAP-005 | ✅ |
| REQ-LAUNCH-MAP-006 | 四阶段定义（精确） | launcher.ts:474-513。 | `runs the five steps...`（4 次 spawn 的 script 顺序与参数）、`rebuilds when the map files are incomplete...`（工具序列表）、`resumes...`（只跑后两阶段） | TBD-LAUNCH-MAP-006 | ✅ |
| REQ-LAUNCH-MAP-007 | 工具子进程（runNode）契约 | launcher.ts:317-358。 | 地图构建用例（spawn 参数/env、日志落盘被 explainFailure 读取）、失败用例（reject 属性 label/code/logFile） | TBD-LAUNCH-MAP-007 | ✅ |
| REQ-LAUNCH-MAP-008 | 阶段内进度解析 | launcher.ts:515-532。 | `runs the five steps...`（注入 `10%`、`250%` 与无百分比行并轮询状态；250% 被截断到 100%） | TBD-LAUNCH-MAP-008 | ✅ |
| REQ-LAUNCH-MAP-009 | 阶段完成后的产物整理 | launcher.ts:533-549。 | `runs the five steps...`（graph 复制与 map 改名产物存在、progress 四阶段）、`resumes...`（map 阶段改名）、`rebuilds...` | TBD-LAUNCH-MAP-009 | ✅ |
| REQ-LAUNCH-MAP-010 | 完成标记与成功文案 | launcher.ts:550-552。 | `runs the five steps...`（stamp 内容、progress）、`rebuilds...`（stamp 更新） | TBD-LAUNCH-MAP-010 | ✅ |
| REQ-LAUNCH-MAP-011 | 已完阶段跳过 | launcher.ts:515-519。 | `resumes a map build where it stopped`（仅 map/icons 两次 spawn） | TBD-LAUNCH-MAP-011 | ✅ |
| REQ-LAUNCH-MAP-012 | 失败-重试循环 | launcher.ts:773-789。 | `explains every kind of map failure and resumes on Try again`（9 次尝试/8 次重试）、`explains a map failure on Windows and retries into a successful build`、`logs a non-Error map failure through the fallback branch and recovers` | TBD-LAUNCH-MAP-012 | ✅ |
| REQ-LAUNCH-ERR-001 | 日志尾部读取 `explainFailure` 第 1 步 | launcher.ts:367-379。 | 各类地图失败（有 logFile → 分类基于 tail；无 logFile → 空 tail 走通用分支）、`logs a non-Error map failure...` | TBD-LAUNCH-ERR-001 | ✅ |
| REQ-LAUNCH-ERR-002 | 原因分类（优先级从高到低） | launcher.ts:380-403。 | `explains every kind of map failure...` 覆盖全部 4 类（含 exit 134、OOM 文本、ENOSPC、EPERM、错误行、最后一行、空日志回退 err.message）、`explains a map failure on Windows...` | TBD-LAUNCH-ERR-002 | ✅ |
| REQ-LAUNCH-ERR-003 | 阶段名映射 `PHASE_NAME` | launcher.ts:361-366,402,411,436。 | 各类失败文案断言 | TBD-LAUNCH-ERR-003 | ✅ |
| REQ-LAUNCH-ERR-004 | DLC 列表（报告上下文） | launcher.ts:404-409,424-427。 | 失败用例的报告 URL body 断言（含 DLC 数量/名字）、`neutral ending line` 用例（gameDir 被删 → DLC 读取失败路径） | TBD-LAUNCH-ERR-004 | ✅ |
| REQ-LAUNCH-ERR-005 | 报告正文格式（GitHub issue body） | launcher.ts:410-433。 | 失败用例通过 status.reportUrl 解码断言正文关键片段（What happened / RAM / DLC / End of the log） | TBD-LAUNCH-ERR-005 | ✅ |
| REQ-LAUNCH-ERR-006 | 报告 URL | launcher.ts:434-437。 | 失败用例（reportUrl 存在且可解码） | TBD-LAUNCH-ERR-006 | ✅ |
| REQ-LAUNCH-ERR-007 | 未捕获异常 | launcher.ts:800-803。 | `reports a setup-page port conflict and survives an uncaught exception`（手工 emit uncaughtException 断言日志） | TBD-LAUNCH-ERR-007 | ✅ |
| REQ-LAUNCH-ERR-008 | 主流程 rejection | launcher.ts:804-807。 | `reports a setup-page port conflict and survives an uncaught exception`（EADDRINUSE 进入该分支） | TBD-LAUNCH-ERR-008 | ✅ |
| REQ-LAUNCH-ERR-009 | controls 修补异常 | launcher.ts:769-771。 | `logs a broken controls check instead of failing the start` | TBD-LAUNCH-ERR-009 | ✅ |
| REQ-LAUNCH-VOICE-001 | 就绪判定 | launcher.ts:594-598。 | `uses an up-to-date map and an already downloaded voice...`（Amy is ready、无 fetch 下载）、`launcher-setup.test.ts` 用例 | TBD-LAUNCH-VOICE-001 | ✅ |
| REQ-LAUNCH-VOICE-002 | 下载流程 | launcher.ts:48-52,594-608。 | `downloads the voice with a progress percentage when the size is known`、`downloads the voice when the server sends no content length`、`runs the five steps...`（fetch URL 断言含 .onnx/.onnx.json） | TBD-LAUNCH-VOICE-002 | ✅ |
| REQ-LAUNCH-VOICE-003 | 下载原语 `download(url, to, onProgress)` | launcher.ts:554-592。 | 5 个下载失败用例（HTTP 404、body 缺失、非 Error 抛出、写入中途 error+drain、end 关闭阶段 error）+ 2 个成功用例 | TBD-LAUNCH-VOICE-003 | ✅ |
| REQ-LAUNCH-VOICE-004 | 失败降级 | launcher.ts:609-620。 | 全部下载失败用例（warn detail 断言）、`runs the five steps...`（成功路径） | TBD-LAUNCH-VOICE-004 | ✅ |
| REQ-LAUNCH-SERVER-001 | 交接时序 | launcher.ts:790-797。 | `uses an up-to-date map...`（交接前轮询到状态；交接后 /setup/status 不可用）、`runs the five steps...`（1800ms 被测试缩短后服务关闭、server spawn） | TBD-LAUNCH-SERVER-001 | ✅ |
| REQ-LAUNCH-SERVER-002 | server spawn 契约 | launcher.ts:681-700。 | `runs the five steps...`（spawn 参数与 env 全断言）、`resumes...`（CODRIVER_GAME_DOCS 来自环境变量） | TBD-LAUNCH-SERVER-002 | ✅ |
| REQ-LAUNCH-SERVER-003 | 输出转发与就绪检测 | launcher.ts:683,701-707。 | `runs the five steps...`（`ready: open` 前后数据、状态 Running）、`uses an up-to-date map...` | TBD-LAUNCH-SERVER-003 | ✅ |
| REQ-LAUNCH-SERVER-004 | server 退出传播 | launcher.ts:708-711。 | `runs the five steps...`（分别 emit exit 3 与 exit null → process.exit(3)、process.exit(0) 调用记录） | TBD-LAUNCH-SERVER-004 | ✅ |
| REQ-LAUNCH-SERVER-005 | 无就绪超时 | launcher.ts:701-713。 | （无直接 P1 测试） | TBD-LAUNCH-SERVER-005 | ⚠ |
| REQ-LAUNCH-CLI-001 | 无命令行参数：启动器不接受参数（所有行为由环境变量/文件决定）；未知参数被忽略。 | — | （无直接 P1 测试） | — | ⚠ |
| REQ-LAUNCH-CLI-002 | stdout：仅两类内容——启动横幅（原文见 FLOW-004）与 `log()` 行（HOME-002）；server 子进程 stdout/stderr 也会被原样转发（SERVER-003）。stderr 不主动写。 | — | （无直接 P1 测试） | — | ⚠ |
| REQ-LAUNCH-CLI-003 | 进程退出码：正常路径由 server 子进程退出码决定（SERVER-004）；启动早期异常路径无显式退出码（通常 0，取决于句柄）；端口占用且无其他句柄时也是 0（ERR-008）。 | — | （无直接 P1 测试） | — | ⚠ |
| REQ-LAUNCH-CLI-004 | 单实例：无锁文件/互斥量；仅靠 `/api/connect` 探测（FLOW-005）。两个启动器几乎同时启动时可同时通过探测并争抢端口（见 CLEANUP-LAUNCH-008）。 | — | （无直接 P1 测试） | — | ⚠ |

## 2.2 REQ-LAUNCH-GO（ADR-013 Go 目标契约）

> 12 条新增 Go REQ（详见 REQ-LAUNCH §19）。P1 无直接映射（仅默认行为的兼容基线），P4 实现/P5 回归按本表验收；P5 有意差异见 REQ-LAUNCH §19.3。

| REQ | 标题/契约要点 | P1 证据 | P3/P4 验收 | P5 验收 |
|---|---|---|---|---|
| REQ-LAUNCH-GO-001 | 单二进制/子命令/embed 资产；无 Node runtime/内存参数/server.mjs | 无（形态） | P4 构建检查 + 资产覆盖 sha | 启动/静态资产覆盖对照 |
| REQ-LAUNCH-GO-002 | 子命令矩阵与参数（无参=launcher；server/tools/version/help；未知子命令 exit1；launcher 未知选项忽略） | CLI-001 负向基线（无参/忽略参数） | P3 CLI 黑盒 | P5 启动契约（argv/exit/help） |
| REQ-LAUNCH-GO-003 | 开发/测试标志（--headless/--home/--port 等；CLI>env；--port 0 仅 TEST_MODE 并输出实际端口） | 无 | P3 flag 单测 | P5 harness 启动（--port 0/--plugin-ws/--home/--web-dir） |
| REQ-LAUNCH-GO-004 | 环境变量权威表/优先级/7 变量注入/新变量门槛 | §12 P1 变量兼容基线（launcher env 断言） | P3 env 矩阵单测 | P5 启动/隔离（env 覆盖与默认路径） |
| REQ-LAUNCH-GO-005 | 同二进制 server/tools 子进程、无 Node 内存参数、tee/退出码/阶段产物校验 | SERVER-002/003 legacy spawn 断言（历史） | P3 argv/env 单测 | P5 交接/退出码/日志 tee/续建 |
| REQ-LAUNCH-GO-006 | 就绪契约：stdout ready: open <url> + GET /api/meta 200；不新增 /health | SERVER-003 legacy ready 行为（历史） | P3 启动日志单测 | P5 /api/meta 30/60s + ready 行顺序 |
| REQ-LAUNCH-GO-007 | 单实例锁 + /api/connect 形状校验 + 双启动确定性 | FLOW-005 裸 2xx 基线（缺陷） | P3 锁文件/探测单测 | P5 双启动/误判/端口占用 |
| REQ-LAUNCH-GO-008 | SIGTERM/SIGINT 优雅退出/Job Object/退出码 0/1/2/130 | CLI-003 退出码历史 | P3 退出码单测 | P5 SIGTERM→0/端口释放/无孤儿 |
| REQ-LAUNCH-GO-009 | 平台范围：P4/P5 macOS+Windows；Linux P6；不得静默 Windows 回退 | §14 Linux 缺陷历史 | P6 CI（Linux） | P5 仅记录 pending-P6 |
| REQ-LAUNCH-GO-010 | 日志级别/输出流（error→stderr 差异） | CLI-002 stdout 基线 | P3 日志级别单测 | P5 输出流对照 |
| REQ-LAUNCH-GO-011 | 版本单一源（构建注入；--version/setup/installer 一致） | FLOW-001 硬编码版本历史（缺陷） | P3 构建注入单测 | P5 版本一致性 |
| REQ-LAUNCH-GO-012 | 启动入口兼容（无参 .app/快捷方式；安装布局归 REQ-BUILD） | FLOW-004 无参启动基线 | P4 打包/启动 | P5 启动入口 |

## 3. 覆盖统计与缺口

- **REQ 总数**：**86** = P1 legacy 74 + **GO 12（ADR-013，§2.2）**。
- **P1 legacy 部分**：有 P1 直接映射 **65/74（87.8%）**；无 P1 映射 9 条（负数契约/静态页面/超时语义，P3/P5 覆盖）。
- **GO 部分**：12 条均无 P1 直接映射（P1 不存在 Go 形态），P3/P4 单测 + P5 生命周期/启动契约验收（§2.2）。
- **测试总数**：30 例（flow 6、setup 2、plugin 9、map-voice 13），全部映射（P1 legacy）。
- **无 P1 直接测试的 REQ（P3/P5 必补）**：
  | REQ | 原因 | 建议覆盖方式 |
  |---|---|---|
  | REQ-LAUNCH-FLOW-007 | 无 CLI 参数/无信号处理是"负向契约" | P3 Go 测试：传入未知参数不影响行为；P5：终止信号下进程清理（观察） |
  | REQ-LAUNCH-PAGE-001..004 | setup.html 属静态资产，P1 无浏览器级测试 | P3：DOM 桩验证轮询/渲染/跳转；P5：Playwright 真实 setup 页 |
  | REQ-LAUNCH-SERVER-005 | "无就绪超时"是负向契约 | P3 桩验证无超时定时器；P5 慢启动观察 |
  | REQ-LAUNCH-CLI-001..004 | P1 用等价物间接覆盖，无直接用例；P4 Go 由 GO-002/003/007/008 取代 | P3 子进程黑盒；P5 双启动/退出码/信号 |
  | **REQ-LAUNCH-GO-001..012** | ADR-013 新增 Go 契约（P1 无此形态） | P3/P4 单测 + P5 生命周期/启动契约（§2.2）；Linux=GO-009 归 P6 |
- **测试手段注记（lead 复验用）**：
  1. launcher 测试把 `./platform` 作为**外部边界**整体 mock，因此平台行为不在本域断言（由 `TRACEABILITY-PLAT.md` 覆盖）；launcher 只断言"调用了什么/何时调用/结果如何呈现"。
  2. 产品内 `setTimeout(1800)` 交接等待在测试侧 spy 中按"ms === 1800 → 0"缩短，其余定时器保持真实；语义等价性已由状态断言覆盖。
  3. `renders a reason when the log has no last line at all` 用例为覆盖 `ERR-002` 中**语义不可达**的 `?? ''` 防御分支，在失败处理窗口内临时 stub `String.prototype.split` 返回空数组并立即还原；这是测试侧受控模拟，P3 不应照搬（Go 实现可保留同等防御分支并以直接调用测试）。
  4. `logs a non-Error map failure...` 同样覆盖 `ERR-002/ERR-005` 的非 Error 分支，P3 应保留该错误模型。
  5. 所有脚本使用随机空闲端口、`os.tmpdir()` 夹具并在 afterAll 清理；无真实网络（fetch 全 stub）、无真实游戏/用户目录写入。
  6. **v0.2 修订说明**：SETUP-003 的 P1 测试仅覆盖 legacy 正常路径（空 body/无效目录/带引号路径）；ADR-003 修正语义（400 invalid-json/413/500/不挂起）由 P3 Go 单测 + P5 专项断言覆盖，P1 挂起行为作为缺陷基线证据保留。

## 4. 维护说明（P3 起）

1. 每条 REQ 的 `TBD-LAUNCH-*` 在 P3 固化为实际 Go 测试名，并替换本表 P3 列。
2. P1 测试改名时同步更新本表与 `REQ-LAUNCH.md` 的"验收"字段；新增 REQ 必须同时补本表。
3. 本表 30 例与 74 条 REQ 的映射可作为 P3 Go 测试清单基线；§3 的 9 条缺口是 P3 必须新增的覆盖项（不得以 P1 已过为由跳过）。
4. **GO REQ（§2.2）**：P1 legacy 的 `TBD-LAUNCH-*` 与 GO 行分开维护；GO 行在 P3/P4 完成后替换为实际 Go 测试名，P5 生命周期/启动契约证据填入 P5 列。
5. 修改 REQ-LAUNCH §19（GO 契约）或 §19.3（有意差异）时必须同步本表 §2.2/§3，并在 P5 计划差异清单中保持引用一致。
