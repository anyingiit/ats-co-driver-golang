# REQ-LAUNCH — 启动器（launcher.ts）需求规格

> 状态：**P2 修订版 v0.2（2026-12-03）** — 回写 ADR-013（Go 成品形态/CLI/生命周期）、ADR-003（setup 修正语义）与 P2 需求评审 P0-003/004/007 + P1-014/015/016/021/018。
> 作者：WP6 app-platform agent（P1 覆盖率 2/2 文件 100%，已由 lead 独立复验；P1 任务 card-7）；v0.2 修订由 task-87 完成。
> 适用范围：P3 clean-room Go 测试与 P4 Go 实现、P5 回归的"启动器"域：启动流程、setup HTTP 页面、游戏查找、插件安装、controls 修补调用、地图构建、语音下载、server 交接、错误分类，以及它写入磁盘的全部数据契约。平台动作内部行为见 **REQ-PLAT.md**。
> **基线划分（v0.2 重要）**：§0.1–§18 描述 **P1 legacy（TS/Node 原实现）行为**——它是 P5 对照的历史证据与默认兼容基线；**P4 Go 目标行为见 §19（REQ-LAUNCH-GO-*，ADR-013）**，两者冲突处以 §19 为准并在 §19.3 登记 P5 有意差异。setup 错误语义按 ADR-003 在 SETUP-003 内双栏改写。
> 依据基准：分支 **golang-rebuild**，HEAD `65ff95f`（2026-12-03）为 P1 legacy 行为快照；Go 契约依据 ADR-013、`docs/refactor/06-go-design/cli-lifecycle.md`（P4-prep task-71）。
> 配套：**TRACEABILITY-LAUNCH.md**；未决问题见 §16；缺陷/风险候选见 §17；Go 补充需求见 §19。
> 相关域：REQ-PLAT（平台差异）、REQ-UIAPI（server 的 `/api/connect`、`/connect` 契约）、REQ-MAP（地图产物格式）、REQ-PARSER/REQ-GEN（工具 CLI）、REQ-PLUG（插件文件）。

---

## 0. 总体约定

### 0.1 进程模型与模块加载

launcher 是一个**顶层副作用模块**：被启动（被 .app/快捷方式执行）时立即执行：

1. 解析常量（VERSION/PORT/PROGRAM_DIR/HOME 等）；
2. 创建 HOME 及其子目录（REQ-LAUNCH-HOME-001）并打开本轮日志文件；
3. 注册 `process.on('uncaughtException')`；
4. 调用 `main()`（不 await；其 rejection 由 `main().catch` 处理，REQ-LAUNCH-ERR-001）。

- **REQ-LAUNCH-FLOW-001** 版本常量
  - 行为：`VERSION = '1.0.4'`（源码硬编码，同时出现在 setup 状态与错误报告；见 CLEANUP-LAUNCH-011 双源问题）。
  - 依据：launcher.ts:36；status.version（launcher.ts:93-99）。
  - 验收：P1 所有 setup 状态用例断言 `version `= `'1.0.4'`；P3 TBD-LAUNCH-FLOW-001。
- **REQ-LAUNCH-FLOW-002** 监听端口
  - 行为：`PORT = Number(process.env.CODRIVER_PORT) || 8080`：环境变量可解析为**非 0 数字**时用该数字；否则（未设置/非数字/0/空）→ 8080。端口用于 setup 页、server 子进程与已运行探测。
  - 依据：launcher.ts:37。
  - 验收：P1 `launcher-flow.test.ts › defaults to port 8080 when CODRIVER_PORT is not set`、其余用例使用随机端口经环境变量注入；P3 TBD-LAUNCH-FLOW-002a..c。
- **REQ-LAUNCH-FLOW-003** 安装布局与解释器
  - 行为：`PROGRAM_DIR = import.meta.dirname`（安装后 = `<install>/app`）；`NODE_EXE = process.execPath`（安装后 = `<install>/node/node[.exe]`）；子进程统一使用 `['--max-old-space-size=12288']`（12 GiB 堆）作为前置参数。
  - 依据：launcher.ts:38-40,53。
  - 验收：P1 起 server 与工具子进程的 spawn 参数断言（含 --max-old-space-size=12288）；P3 TBD-LAUNCH-FLOW-003。
- **REQ-LAUNCH-FLOW-004** 启动横幅与主流程顺序
  - 行为：`main()` 首先向 stdout 打印（前后各有一个换行）：
~~~
  ATS Co-Driver <VERSION>
  Keep this window open while you play, closing it stops Co-Driver.
~~~
    随后按固定顺序执行：已运行探测 → 启动 setup 页 → 打开浏览器 → 找游戏（可能等待玩家选择）→ 插件安装/controls → 地图构建（可重试）→ 语音下载 → 1800ms 交接 → 关闭 setup 页 → 启动 server 子进程。
  - 依据：launcher.ts:728-798。
  - 验收：P1 `launcher-flow.test.ts › runs the five steps, serves the setup page and hands over to the server`、`uses an up-to-date map...`、`resumes a map build where it stopped`；P3 TBD-LAUNCH-FLOW-004a..b。
- **REQ-LAUNCH-FLOW-005** 已运行探测与单实例行为
  - 行为：主流程第一件事（横幅之后）是 `alreadyRunning()`：
    - 请求 `GET http://127.0.0.1:<PORT>/api/connect`，超时 1500 ms（`AbortSignal.timeout(1500)`）；
    - 成功且 `response.ok` → 认为是同一产品已在运行：记录 `already running, opening the connect page`，`openBrowser('http://localhost:<PORT>/connect')`，`main()` **直接返回**（不启动 setup 页、不改状态、不装插件、不建图）。
    - 网络错误/超时/非 2xx → 继续正常启动流程。
  - 契约：`/api/connect` 由 server 提供（REQ-UIAPI）；本项目只依赖"HTTP 2xx"这一事实。
  - 依据：launcher.ts:715-724,732-736。
  - 验收：P1 `launcher-flow.test.ts › opens the connect page when Co-Driver is already running`（200 时会打开 /connect 且只发一次 /api/connect）、`reports a setup-page port conflict...`（500 时继续启动）；P3 TBD-LAUNCH-FLOW-005a..c。
- **REQ-LAUNCH-FLOW-006** 进程退出语义
  - 行为：
    - 正常路径：setup 页关闭后启动 server 子进程，launcher 进程保持存活（等待子进程）；server 子进程退出 → `log('Co-Driver server stopped (exit <code>)')` 并 `process.exit(code ?? 0)`（REQ-LAUNCH-SERVER-005）。
    - 异常路径 `main()` rejection → 只记录（status.error + 日志），**不主动退出**；若此时没有其他活动句柄则进程自然退出（退出码 0），若 setup 页已在监听则继续提供服务（页面显示 error）。
    - `uncaughtException` → 只记录，不退出（REQ-LAUNCH-ERR-001）。
  - 依据：launcher.ts:800-807,708-711。
  - 验收：P1 `reports a setup-page port conflict and survives an uncaught exception`、server 退出码用例（`runs the five steps...` 断言 exit 3 与 null→0）；P3 TBD-LAUNCH-FLOW-006a..d。
- **REQ-LAUNCH-FLOW-007** 无 CLI 参数/无信号处理
  - 行为：不解析命令行参数（忽略 `process.argv` 除运行路径外的一切）；不注册 SIGINT/SIGTERM 处理器（关闭窗口/信号 → 进程默认终止，setup/server 子进程可能遗留，见 CLEANUP-LAUNCH-014）。
  - 依据：launcher.ts 全文无 argv/signal 处理。
  - 验收：无 P1 直接测试（属负向契约）；P3 TBD-LAUNCH-FLOW-007（断言忽略未知参数）。
  - **P4 Go（ADR-013，见 §19）**：新增子命令/开发标志与信号处理是有意差异；无参默认行为仍与本节一致（launcher 流程），但 `--help/--version/server/tools` 等显式参数被解析；SIGTERM/SIGINT 优雅退出（GO-002/GO-003/GO-008）。

### 0.2 P1 legacy vs P4 Go 分栏（ADR-013 速查）

| 契约点 | P1 legacy（本文件 §0.1–§18；P5 历史证据） | P4 Go 目标（ADR-013；本文件 §19） |
|---|---|---|
| 产品形态 | 4 个 Node 入口（launcher.mjs/server.mjs/tools/*.mjs）+ node runtime；`--max-old-space-size=12288` | **单二进制 `ats-co-driver` + 子命令**（默认 launcher；server/tools parser/tools generator/version/help）；无 Node runtime、无 `--max-old-space-size`、无 `server.mjs`；web/maplibre/resources 内嵌（`CODRIVER_*_DIR` 可覆盖）；Piper/插件外置 |
| 安装布局/解释器（FLOW-003） | `PROGRAM_DIR=import.meta.dirname`；`NODE_EXE=process.execPath` | `PROGRAM_DIR`=二进制所在目录；子进程=同一二进制 `server`/`tools` 子命令（GO-001/GO-005） |
| CLI（CLI-001..004） | 不接受参数；未知参数忽略；无信号处理；无单实例锁 | 子命令+开发/测试标志；SIGTERM/SIGINT 优雅退出；单实例锁（GO-002/003/007/008） |
| server 子进程（SERVER-002/003） | spawn node + `server.mjs`，env 注入 7 变量 | spawn 同二进制 `server` 子命令（flags/env）；就绪=`ready: open <url>` + `GET /api/meta` 200（GO-005/GO-006） |
| 环境变量（§12） | 7 个 P1 变量 | 完整 env 表（GO-004；CLI>env>默认；新增测试/开发变量需显式生效） |
| setup 错误（SETUP-003） | 非法 JSON → 挂起+unhandledRejection（缺陷） | **400/500/413、64KiB 上限、不挂起**（ADR-003；GO 契约 P5 按修复后验收） |
| 平台范围（§14） | Linux 落入 Windows 分支（不可用） | P4/P5 保真 macOS+Windows；Linux 属 P6 必达（ADR-001；REQ-PLAT §19 RANGE-*） |

## 1. REQ-LAUNCH-HOME — 用户目录初始化与日志

- **REQ-LAUNCH-HOME-001** HOME 与子目录
  - 行为：模块加载时依次确定：
    - `HOME = userDataDir()`（REQ-PLAT-DIR-001；受 `CODRIVER_HOME` 覆盖）；
    - `MAP_DIR = <HOME>/map`、`LOG_DIR = <HOME>/logs`、`VOICE_DIR = <HOME>/voice`、`SETTINGS_FILE = <HOME>/launcher.json`、`PLUGIN_LIST = <HOME>/plugin-paths.txt`、`PLUGIN_SRC = <PROGRAM_DIR>/plugin/<artifactName>`；
    - 对 `[HOME, MAP_DIR, LOG_DIR, VOICE_DIR]` 依次 `fs.mkdirSync(d, {recursive:true})`（已存在不报错；失败则模块加载抛错，进程崩溃）。
  - 依据：launcher.ts:42-47,55-56,215。
  - 验收：P1 所有 launcher 用例（以 os.tmpdir 作为 HOME 等价物验证目录创建与文件布局）；P3 TBD-LAUNCH-HOME-001a..c。
- **REQ-LAUNCH-HOME-002** 日志行格式与输出
  - 行为：`log(...args)`：行 = `<HH:MM:SS> <args.map(String).join(' ')>`，其中 `HH:MM:SS = new Date().toISOString().slice(11,19)`（**UTC** 时间，无日期）；同一行同时写到 `process.stdout`（`console.log`，追加换行）与 `<HOME>/logs/launcher.log`（追加换行）。
    - `launcher.log` 以 `{flags:'w'}` 打开：**每次启动覆盖**，不保留历史。
    - 日志为纯文本 UTF-8；无日志级别字段；行内参数用单个空格连接。
  - 依据：launcher.ts:57-64。
  - 验收：P1 以 `console.log` spy 断言 `controls check failed:...`、`ERROR ...` 等行（含时间前缀）出现；P3 TBD-LAUNCH-HOME-002a..d。
- **REQ-LAUNCH-HOME-003** 其他日志文件
  - 行为：
    - 工具子进程日志：`<HOME>/logs/map-<label>.log`（label ∈ parse/graph/map/icons），由子进程 stdout+stderr 原样落盘（REQ-LAUNCH-MAP-005）；
    - server 日志：`<HOME>/logs/server.log`，server 子进程 stdout+stderr 原样落盘（同时转发到 launcher stdout，REQ-LAUNCH-SERVER-004）。
  - 依据：launcher.ts:337,683,701-707。
  - 验收：P1 地图/下载用例断言 map-<label>.log 写入并被失败分类读取；P3 TBD-LAUNCH-HOME-003a..b。

## 2. REQ-LAUNCH-STATE — 进度状态模型（setup 状态契约）

- **REQ-LAUNCH-STATE-001** 五个步骤与固定顺序
  - 行为：`steps` 为固定顺序数组，每项 `{id,label,state,detail,progress?}`，初始 `state='wait'`、`detail=''`、无 `progress`：
    | # | id | label |
    |---|---|---|
    | 1 | `game` | `Find American Truck Simulator` |
    | 2 | `plugin` | `Install the game plugin` |
    | 3 | `map` | `Build the map from your game` |
    | 4 | `voice` | `Download the voice (Amy)` |
    | 5 | `server` | `Start Co-Driver` |
  - 依据：launcher.ts:76-92。
  - 验收：P1 `runs the five steps...` 断言状态 JSON 中 steps 的 id 顺序与 label 初值；P3 TBD-LAUNCH-STATE-001。
- **REQ-LAUNCH-STATE-002** 状态枚举与 `set()` 语义
  - 行为：`StepState = 'wait' | 'run' | 'ok' | 'skip' | 'warn' | 'fail'`。`set(id, state, detail='', progress?)`：
    1. `Object.assign(step(id), {state, detail, progress})`（`progress` 为 `undefined` 时 JSON 序列化会省略该字段）；
    2. 仅当 `state !== 'run'` 时写一行日志 `[<id>] <state> <detail>`。
  - 依据：launcher.ts:68-75,100-104。
  - 验收：P1 通过状态轮询断言各状态与 detail；日志行断言（`[game] ok ...` 等）在 P1 控制台捕获用例中覆盖；P3 TBD-LAUNCH-STATE-002a..c。
- **REQ-LAUNCH-STATE-003** 顶层状态对象（GET /setup/status 的 JSON 根）
  - 行为：`status = { version: '1.0.4', steps, error: '', done: false, needGameDir: false }`；运行中可变字段：
    - `error`：地图构建失败时 = 可读原因字符串（与 `REQ-LAUNCH-ERR-002` 的 reason 相同）；重试后重置为 `null`（注意：初始是空字符串 `''`，重置为 `null`）；
    - `reportUrl`：失败时新增该字段（GitHub issue 预填 URL）；重试后置 `null`；
    - `needGameDir`：自动查找游戏失败 → `true`，玩家选择成功后 `false`；
    - `done`：**恒为 false**（原实现从未置真，见 CLEANUP-LAUNCH-002）。
  - 依据：launcher.ts:93-99,743,752,781-787。
  - 验收：P1 `launcher-setup.test.ts › waits for the player to pick a folder...`（needGameDir true→false）、`explains every kind of map failure and resumes on Try again`（error/reportUrl 出现与重置）；P3 TBD-LAUNCH-STATE-003a..d。
- **REQ-LAUNCH-STATE-004** 状态可见性窗口
  - 行为：状态只在 setup 页存活期间可读；交接时（REQ-LAUNCH-SERVER-001）setup 服务关闭，此后同一端口由 server 接管（`/setup/status` 不再可用）。
  - 依据：launcher.ts:790-797。
  - 验收：P1 `uses an up-to-date map...`（交接前轮询状态）、`runs the five steps...`（交接后服务关闭）；P3 TBD-LAUNCH-STATE-004。

## 3. REQ-LAUNCH-SETUP — setup HTTP 服务

- **REQ-LAUNCH-SETUP-001** 服务创建与监听
  - 行为：`http.createServer(async (req,res) => {...})`，监听 `PORT` 的 `127.0.0.1`（仅本机，不暴露局域网）；监听成功 → promise resolve；监听失败（如端口占用）→ promise reject（错误向上传播到 `main().catch`）。启动前同步读取 `<PROGRAM_DIR>/web/setup.html`（读取失败 → reject/抛错）。
  - 依据：launcher.ts:625-679。
  - 验收：P1 `reports a setup-page port conflict and survives an uncaught exception`（EADDRINUSE）、所有页面对话用例（127.0.0.1 可达）；P3 TBD-LAUNCH-SETUP-001a..c。
- **REQ-LAUNCH-SETUP-002** 路由总表（精确路径匹配，基于 `new URL(req.url ?? '/', 'http://x')` 的 `pathname`）
  | 方法 | 路径 | 响应 |
  |---|---|---|
  | GET | `/setup/status` | 200，`application/json; charset=utf-8` + `Cache-Control: no-cache`，body = `JSON.stringify(status)`（STATE-003） |
  | POST | `/setup/game-dir` | 见 SETUP-003 |
  | POST | `/setup/retry` | 200（无 Content-Type），body `'{}'`；若存在待重试的地图失败 → 唤醒重试（REQ-LAUNCH-MAP-012） |
  | POST | `/setup/open-logs` | 200（无 Content-Type），body `'{}'`；调用 `openFolder(<HOME>/logs)`（REQ-PLAT-OPEN-002） |
  | GET | `/icon.svg` | 200，`image/svg+xml`，body = `<PROGRAM_DIR>/web/icon.svg` 文件内容 |
  | *（其他任何方法/路径）| 任意 | 200，`text/html; charset=utf-8` + `Cache-Control: no-cache`，body = setup.html 内容（含 GET /、GET /setup/retry、GET /setup/open-logs、未知路径等） |
  - 说明：POST-only 路由用 `u.pathname === <path> && req.method === 'POST'` 判断；不匹配 POST 条件时**落入默认 HTML 分支**（返回 200 页面，而不是 404/405）。
  - 依据：launcher.ts:628-672。
  - 验收：P1 `launcher-flow.test.ts › runs the five steps...`（status/icon/未知路径/retry/open-logs）、`launcher-setup.test.ts › ...`（GET 落到 HTML、game-dir 400/200）；P3 TBD-LAUNCH-SETUP-002a..i。
- **REQ-LAUNCH-SETUP-003** `POST /setup/game-dir`（玩家手选游戏目录）
  - **P1 legacy（历史证据，仅用于 P5 对照基线；不得作为 Go 验收依据）**：读取请求体（`for await` 字符串拼接）→ `dir = String(JSON.parse(body || '{}').dir ?? '').trim().replace(/^"|"$/g, '')`（空 body→`{}`→空串；只去首尾各一个双引号；trim）→ `ok = isAtsDir(dir)` → ok 时覆盖写 `<HOME>/launcher.json`=`JSON.stringify({gameDir:dir})`（无缩进/无换行）并唤醒 `gameDirPicked` → 200/400 + `Content-Type: application/json` + `{"ok":bool}`。**非法 JSON 时 async handler 无 catch → 请求挂起 + unhandledRejection（BUG-LAUNCH-001，已由 ADR-003 判定为缺陷）。**
  - **P4 Go（ADR-003 SetupCorrectedSemantics；P5/P7 按修复后行为验收）**：
    1. 读体上限 **64 KiB**（已解码字节；超过 → **413** `{"ok":false,"error":"body-too-large"}`）；
    2. 解析 `JSON.parse(body || '{}')`；**解析失败 → 400** `{"ok":false,"error":"invalid-json"}`，请求必须在 2s 内正常结束，不得挂起、不得产生 unhandled rejection/panic；
    3. 目录解析/校验/持久化（只去首尾各一个双引号、trim、isAtsDir、写 launcher.json、唤醒等待者）与 P1 相同；无效目录 → 400 `{"ok":false}`；
    4. 未预期内部错误（如 isAtsDir/持久化抛错）→ **500** `{"ok":false,"error":"internal"}`，服务继续可用，后续请求仍工作；
    5. 所有响应 `Content-Type: application/json`；错误后 setup 服务不重启、不影响其它端点。
  - **有意差异登记**：ADR-003 批准；P1 的挂起行为在 P5 基线中记录为「缺陷基线证据」，不计失败（见 P5 平台/启动器回归计划 §6）。
  - 依据：P1 源码 launcher.ts:637-650；ADR-003；05-interfaces/launcher.ts `SetupCorrectedSemantics`；P2-W3e 实现 + 7 例 ADR-003 测试。
  - 验收：P1 `launcher-setup.test.ts › waits for the player to pick a folder...`（空 body 400、带引号路径 200、文件写入）仅覆盖 legacy 正常路径；**P3 Go 必须覆盖 400 invalid-json / 64KiB→413 / 500 internal / 错误后仍可用**；P5 按 ADR-003 断言（TBD-LAUNCH-SETUP-003a..h）。
- **REQ-LAUNCH-SETUP-004** `POST /setup/retry`
  - 行为：若当前有地图失败等待重试（模块级回调 `retryRequested` 非空）→ 调用它（唤醒 `main` 的重试循环，REQ-LAUNCH-MAP-012）；否则 **静默不做任何事**（仍返回 200）。响应 `200 + '{}'`，无 Content-Type。
  - 依据：launcher.ts:651-655。
  - 验收：P1 `explains every kind of map failure and resumes on Try again`（多次重试成功）、`runs the five steps...`（无失败时调用仍 200）；P3 TBD-LAUNCH-SETUP-004a..b。
- **REQ-LAUNCH-SETUP-005** `POST /setup/open-logs`
  - 行为：调用 `openFolder(LOG_DIR)`（打开文件管理器；平台语义 REQ-PLAT-OPEN-002），响应 `200 + '{}'`。无等待、无结果校验。
  - 依据：launcher.ts:656-660。
  - 验收：P1 `runs the five steps...`（openFolder 收到 logs 路径）；P3 TBD-LAUNCH-SETUP-005。
- **REQ-LAUNCH-SETUP-006** 请求 URL 与默认路由
  - 行为：`new URL(req.url ?? '/', 'http://x')`：`req.url` 为 undefined（理论上的非 HTTP 调用）时路径按 `/` 处理；查询参数被忽略（不参与路由）；路径比较是**精确字符串**（大小写敏感、结尾不带/带 / 视为不同路径 → 落入默认页面）。
  - 依据：launcher.ts:629,630,637,651,656,661。
  - 验收：P1 `launcher-setup.test.ts › serves the page for a request without a URL (defensive req.url fallback)`；P3 TBD-LAUNCH-SETUP-006a..c。
- **REQ-LAUNCH-SETUP-007** 无认证与本地性
  - 行为：不校验 Host/Origin/Referer、无 token、无 CORS 头；仅因绑定 `127.0.0.1` 而限本机。任何本机进程都可 POST 修改 `launcher.json` 或触发重试/打开日志目录。
  - 依据：launcher.ts:675。
  - 验收：P1 用例以 127.0.0.1 请求（隐含）；P3 TBD-LAUNCH-SETUP-007（安全负向契约）。

## 4. REQ-LAUNCH-PAGE — setup 页面（客户端行为契约）

> setup 页 `src/packages/apps/codriver/web/setup.html` 是随包静态资产，由 setup 服务返回；其脚本行为是启动过程的一部分。Web UI 域见 REQ-WEB，本组只描述与 setup 服务交互的契约。

- **REQ-LAUNCH-PAGE-001** 轮询
  - 行为：页面加载后立即 `tick()`，随后每 **800 ms** 轮询一次 `GET /setup/status`（`cache:'no-store'`），用返回 JSON 重绘；轮询无终止条件（依赖页面跳转/关闭）。
  - 依据：setup.html 脚本（`setTimeout(tick, 800)`）。
  - 验收：P1 未做浏览器级测试（页面脚本在 WP8 域外，setup.html 本身不在 P1 覆盖范围）；P3 TBD-LAUNCH-PAGE-001（建议以 DOM 桩验证）。
- **REQ-LAUNCH-PAGE-002** 渲染契约
  - 行为：对 `status.steps` 逐项渲染：步骤图标由 `state` 决定（`wait/run` 无符号，`ok` ✓、`skip` –、`warn` !、`fail` ✕）；`label/detail` HTML 转义后显示；`state === 'run' && progress != null` 时显示进度条（宽度 = `round(progress*100)%`）；`status.error` 非空 → 显示错误块（文本 + 重试/打开日志/报告链接），隐藏提示行；否则隐藏错误块。
  - 依据：setup.html `render`/`icons`。
  - 验收：P1 未覆盖（静态页）；P3 TBD-LAUNCH-PAGE-002（建议 DOM 断言或 P5 浏览器自动化）。
- **REQ-LAUNCH-PAGE-003** 交互请求
  - 行为：
    - 游戏目录表单（仅当 `needGameDir` 为真且 game 步骤显示时出现）：输入框 + 按钮 → `POST /setup/game-dir`，body `JSON.stringify({dir: 输入值})`；响应非 2xx → `alert` 固定文案（提示目录应包含 base_map.scs）。 **P4 Go（ADR-003）**：非法 JSON 时服务端返回 400（`{"ok":false,"error":"invalid-json"}`），页面按同一非 2xx 分支弹出提示；不得出现请求挂起/无响应。
    - `Try again` 按钮 → `POST /setup/retry`。
    - `Open log folder` 按钮 → `POST /setup/open-logs`。
    - 轮询输入焦点保护：若 `needGameDir` 且当前焦点在输入框（`document.activeElement.id === 'gdir'`）→ 本轮不重绘（避免输入被清空）。
  - 依据：setup.html 脚本。
  - 验收：P1 未覆盖（页面静态资产）；P3 TBD-LAUNCH-PAGE-003。
- **REQ-LAUNCH-PAGE-004** 交接检测（setup → server）
  - 行为：当 `GET /setup/status` 请求**失败**（setup 服务已关闭）→ 页面尝试 `GET /api/connect`（`cache:'no-store'`）；若其 `ok` → `location.href = '/connect'`（进入连接手机页）；若也失败 → 800ms 后继续重试。即 1800ms 交接窗口（REQ-LAUNCH-SERVER-001）给页面留出"最后一次拿到 server:run 状态"的机会。
  - 依据：setup.html 脚本；launcher.ts:790-797。
  - 验收：P1 模拟不了浏览器端（静态资产），但 P1 验证了 `/api/connect` 契约与交接时序；P3 TBD-LAUNCH-PAGE-004。
  - 补充：跳转后的 `/connect` 页面展示局域网地址与二维码；二维码由 server 的 `/api/qr.svg` 生成（契约归 REQ-UIAPI），启动器不生成 QR，只保证 server 在交接后就绪。
  - 依据（补）：server.ts:2525（/api/connect 返回 `{ urls, plugin }`）。
- **REQ-LAUNCH-PAGE-005** 报告链接兜底
  - 行为：`status.reportUrl` 存在 → 用作报告链接；否则默认 `https://github.com/maxvel-coder/ats-co-driver/issues/new`。
  - 依据：setup.html 脚本；launcher.ts:434-437。
  - 验收：P1 断言 reportUrl 格式（`explains every kind of map failure...` 通过状态读取）；P3 TBD-LAUNCH-PAGE-005。

## 5. REQ-LAUNCH-GAME — 游戏目录获取

- **REQ-LAUNCH-GAME-001** `readLauncherSettings()`：记住的游戏目录
  - 行为：读取 `<HOME>/launcher.json` 全文并 `JSON.parse`，成功返回该对象；文件不存在/JSON 非法/读取失败 → `{}`（静默）。本流程只消费 `gameDir` 字段；无 schema 校验（多余字段忽略，类型错误交给下游）。
  - 依据：launcher.ts:108-114。
  - 验收：P1 `launcher-flow.test.ts › uses an up-to-date map...`（预置 launcher.json 并断言 findGameDir 收到该值）、其余用例（文件不存在 → undefined）；P3 TBD-LAUNCH-GAME-001a..c。
- **REQ-LAUNCH-GAME-002** 查找调用
  - 行为：`set('game','run','Looking for the game in Steam…')` 后 `await findGameDir(savedDir, log)`（平台语义 REQ-PLAT-GAME-004）；日志函数透传为 `log`。查找抛错 → 不捕获，向上进入 `main().catch`（ERR-008）。
  - 依据：launcher.ts:740-741。
  - 验收：P1 `launcher-setup.test.ts › waits for the player...`（findGameDir 收到 undefined + 日志函数）；P3 TBD-LAUNCH-GAME-002a..b。
- **REQ-LAUNCH-GAME-003** 未找到 → 玩家手选
  - 行为：查找返回 `null` 时：
    1. `status.needGameDir = true`；
    2. `set('game','warn','Not found automatically, enter the game folder on this page')`；
    3. `gameDir = await new Promise<string>(r => { gameDirPicked = r; })` — 阻塞主流程直到 setup 页 `POST /setup/game-dir` 校验通过并调用 `gameDirPicked(dir)`（SETUP-003）；
    4. 唤醒后 `status.needGameDir = false`。
  - 说明：等待无超时；页面轮询在等待期间展示输入框（PAGE-003）。`gameDirPicked` 为模块级单槽回调，无并发保护（见 CLEANUP-LAUNCH-004）。
  - 依据：launcher.ts:742-753,678。
  - 验收：P1 `launcher-setup.test.ts › waits for the player to pick a folder, validates it and stores it`（needGameDir true → POST 无效 400 仍等待 → 有效 200 唤醒并继续）；P3 TBD-LAUNCH-GAME-003a..d。
- **REQ-LAUNCH-GAME-004** gameDocs 解析
  - 行为：`gameDocs = process.env.CODRIVER_GAME_DOCS ?? defaultGameDocs()`（环境变量优先，空字符串也会被采用——`??` 只处理 null/undefined）；用于 controls 修补与 server 子进程环境；不做存在性校验。
  - 依据：launcher.ts:755。
  - 验收：P1 `launcher-flow.test.ts › resumes a map build where it stopped`（CODRIVER_GAME_DOCS 透传 server env）、`runs the five steps...`（未设置 → defaultGameDocs 值）；P3 TBD-LAUNCH-GAME-004a..c。
- **REQ-LAUNCH-GAME-005** 成功后状态
  - 行为：`set('game','ok', gameDir)` — detail 即游戏目录原样字符串；日志行 `[game] ok <dir>`。
  - 依据：launcher.ts:754。
  - 验收：P1 所有成功流程用例（状态 detail = 目录）；P3 TBD-LAUNCH-GAME-005。

## 6. REQ-LAUNCH-PLUGIN — 插件安装、路径记录与 controls 修补触发

- **REQ-LAUNCH-PLUGIN-001** `CODRIVER_NO_PLUGIN` 跳过
  - 行为：若环境变量 `CODRIVER_NO_PLUGIN` 为真值 → `set('plugin','skip','Skipped (test run)')`，**不安装插件、不修补 controls**（测试构建用）；否则执行 PLUGIN-002..009。
  - 依据：launcher.ts:757-772。
  - 验收：P1 所有 `launcher-flow.test.ts` / `launcher-map-voice.test.ts` 用例（skip 状态）；P3 TBD-LAUNCH-PLUGIN-001a..b。
- **REQ-LAUNCH-PLUGIN-002** 安装入口与"已是最新"判定
  - 行为：`installPlugin(gameDir)`：
    1. `set('plugin','run','Checking…')`；
    2. `dstDir = pluginInstallDir(gameDir)`、`dst = pluginInstallPath(gameDir)`（REQ-PLAT-PLUG-002/003）；
    3. `hash(f) = sha256(fs.readFileSync(f)).digest('hex')`（小写十六进制，完整 64 字符）；
    4. 若 `fs.existsSync(dst)` 且 `hash(dst) === hash(PLUGIN_SRC)` → `rememberPlugin(dst)`，`set('plugin','ok','Already installed')`，结束。
  - 依据：launcher.ts:228-237。
  - 验收：P1 `launcher-plugin.test.ts › keeps an up-to-date plugin and warns that the game is running`（hash 一致 → Already installed，finalize 未调用）；P3 TBD-LAUNCH-PLUGIN-002a..c。
- **REQ-LAUNCH-PLUGIN-003** 复制安装路径
  - 行为：否则（try）：
    1. `fs.mkdirSync(dstDir, {recursive:true})`；
    2. `fs.copyFileSync(PLUGIN_SRC, dst)`；
    3. `finalizePluginInstall(dst, log)`（macOS xattr/codesign；REQ-PLAT-PLUG-004）；
    4. `rememberPlugin(dst)`（PLUGIN-006）；
    5. `set('plugin','ok', <消息>)`，消息按平台：
       - macOS：`Installed. If macOS asks whether Co-Driver may change the game, choose Allow`
       - 非 macOS：`Installed, the game asks once about "advanced SDK features": choose OK`
  - 依据：launcher.ts:238-249。
  - 验收：P1 `copies the plugin and enables the dashboard buttons in every profile`（macOS 文案 + 文件复制 + finalize 调用 + plugin-paths）、`installs a fresh plugin on Windows with the Windows wording`；P3 TBD-LAUNCH-PLUGIN-003a..e。
- **REQ-LAUNCH-PLUGIN-004** 错误分类（EBUSY）
  - 行为：复制/创建过程抛错且 `err.code === 'EBUSY'` → `set('plugin','warn','The game is running, close it and start Co-Driver again to update the plugin')`；不记录路径、不删除旧文件。
  - 依据：launcher.ts:250-257。
  - 验收：P1 `warns when the plugin file is busy because the game is running`；P3 TBD-LAUNCH-PLUGIN-004。
- **REQ-LAUNCH-PLUGIN-005** 错误分类（EPERM/EACCES）与 Windows 提权兜底
  - 行为：`err.code === 'EPERM' || err.code === 'EACCES'` 时：
    - 若 `isWindows` → 尝试同步执行（UAC 弹窗，等待完成）：
~~~
powershell.exe -NoProfile -Command "Start-Process -Verb RunAs -Wait -FilePath cmd.exe -ArgumentList '<cmd 参数>'"
~~~
      其中 `<cmd 参数>` 为 `/c mkdir "<dstDir>" 2>nul & copy /y "<PLUGIN_SRC>" "<dst>"` 的字符串拼接（路径未做引号转义，见 CLEANUP-LAUNCH-010）。
      执行后验证 `fs.existsSync(dst) && hash(dst) === hash(PLUGIN_SRC)`：通过 → `rememberPlugin(dst)` + `set('plugin','ok','Installed (with administrator permission)')`。
      执行抛错（用户拒绝 UAC/命令失败）或验证失败 → 继续下面的失败文案。
    - 统一失败文案：
      - macOS：`macOS blocked access to the game folder. Allow Co-Driver under System Settings > Privacy & Security > App Management, then start Co-Driver again.`
      - 非 macOS：`Couldn't copy the plugin. Copy "<PLUGIN_SRC>" into "<dstDir>" by hand.`
      - 状态 `fail`。
  - 依据：launcher.ts:258-296。
  - 验收：P1 `installs through an elevated PowerShell copy on Windows`（UAC 成功 + CRLF 路径记录）、`gives manual copy instructions when the elevated copy is declined`（UAC 失败 → Windows 文案含路径）、`explains a macOS permission failure and still patches the profiles`（macOS 文案）；P3 TBD-LAUNCH-PLUGIN-005a..f。
- **REQ-LAUNCH-PLUGIN-006** 其他错误
  - 行为：其余异常 → `set('plugin','fail', String(err.message))`（detail 即错误消息，无前缀）。
  - 依据：launcher.ts:297。
  - 验收：P1 `reports an unexpected copy error with its message`；P3 TBD-LAUNCH-PLUGIN-006。
- **REQ-LAUNCH-PLUGIN-007** `rememberPlugin(dst)`：插件安装路径清单
  - 行为：维护 `<HOME>/plugin-paths.txt`：
    1. 读取现有内容（utf8）→ 按 `/\\r?\\n/` 切分 → 去空行；读取失败（首次）→ 空列表；
    2. `eol = pluginListNewline()`（Windows CRLF，其他 LF；REQ-PLAT-PLUG-005）；
    3. 若列表中不存在与 `dst` **大小写不敏感**相等的项 → 重写文件为 `[...list, dst].join(eol) + eol`（**整文件重写**，总是在末尾带一个换行）；
    4. 已存在（大小写不敏感）→ 不写入。
  - 说明：该文件供卸载器精确删除所有已复制插件；重复安装/更新不产生重复行。
  - 依据：launcher.ts:212-226。
  - 验收：P1 `copies the plugin and enables...`（首次写入，LF）、`installs a fresh plugin on Windows...`（CRLF）、`keeps an up-to-date plugin...`（大小写不敏感去重，不重写）；P3 TBD-LAUNCH-PLUGIN-007a..e。
- **REQ-LAUNCH-PLUGIN-008** controls 修补调用与 detail 追加
  - 行为：插件步骤完成后（无论 ok/warn/fail），非 `CODRIVER_NO_PLUGIN` 路径执行：
    1. `c = enableButtonsInProfiles(gameDocs)`（REQ-PLAT-CTRL-002..007）；
    2. 读取当前插件步骤 `s`：
       - 若 `c.skipped && s.state === 'ok'` → `s.detail += '. Close the game and start Co-Driver again once, so all dashboard buttons work'`；
       - 否则若 `c.fixed > 0` → `s.detail += '. Dashboard buttons enabled for <fixed> controls (<profiles> profile<复数 s 当 profiles>1>)'`（注意：追加到任意 state，包括 fail/warn）；
       - 否则不追加。
    3. 异常（controls 修补抛错）→ `log('controls check failed:', e)`，插件步骤保持不变（REQ-LAUNCH-ERR-009）。
  - 依据：launcher.ts:759-772。
  - 验收：P1 `copies the plugin and enables...`（fixed=3、2 profiles → 复数 s）、`keeps an up-to-date plugin and warns...`（skipped + ok → 关闭游戏提示）、`explains a macOS permission failure and still patches the profiles`（fail + fixed=1 → 单数 profile）、`logs a broken controls check instead of failing the start`；P3 TBD-LAUNCH-PLUGIN-008a..f。
- **REQ-LAUNCH-PLUGIN-009** 修补失败不阻断启动
  - 行为：controls 修补的任何异常只记录日志，不改变插件状态、不终止主流程（继续地图构建）。
  - 依据：launcher.ts:769-771。
  - 验收：P1 `logs a broken controls check instead of failing the start`（随后仍完成 server 启动）；P3 TBD-LAUNCH-PLUGIN-009。

## 7. REQ-LAUNCH-MAP — 地图增量构建与重试

- **REQ-LAUNCH-MAP-001** 游戏指纹 `gameFingerprint(gameDir)`
  - 行为：`fs.readdirSync(gameDir)` 取文件名匹配 `/^(base_map|base|def|version|core|locale)\.scs$|^dlc_.*\.scs$/` 的项，按名字 `sort()`（字典序）；对每项 `fs.statSync` 后累计字符串 `<name>|<size>|<mtimeMs>\\n` 到 `sha256`；返回小写十六进制前 **16** 字符。
  - 语义：游戏或任一地图 DLC 文件的大小/修改时间变化 → 指纹变化 → 重建地图。
  - 错误：目录不存在/不可读 → 抛错（→ main catch / ERR-008）。
  - 依据：launcher.ts:301-315。
  - 验收：P1 所有地图构建用例（fixtures 复算同指纹）、`rebuilds when the stamp and progress belong to a different game version`；P3 TBD-LAUNCH-MAP-001a..d。
- **REQ-LAUNCH-MAP-002** 目标指纹与旧记录
  - 行为：`stampFile = <HOME>/map/stamp.json`；`want = { fingerprint: gameFingerprint(gameDir), builder: VERSION }`；读取 `stamp.json` 并 `JSON.parse`，失败 → `have = null`（首次启动）。
  - 依据：launcher.ts:441-447。
  - 验收：P1 `runs the five steps...`（无 stamp → 构建）、`uses an up-to-date map...`（stamp 命中 → 跳过）；P3 TBD-LAUNCH-MAP-002a..c。
- **REQ-LAUNCH-MAP-003** 就绪判定（Up to date）
  - 行为：`ready = have?.fingerprint === want.fingerprint && fs.existsSync(<HOME>/map/gen/usa-map.geojson) && fs.existsSync(<HOME>/map/parser/usa-graph.json)`；为真 → `set('map','ok','Up to date')` 并返回（不跑任何工具）。注意 `builder` 字段**不参与**判定（VERSION 变化但指纹相同 → 仍视为就绪）。
  - 依据：launcher.ts:449-453。
  - 验收：P1 `uses an up-to-date map and an already downloaded voice without rebuilding`（零工具 spawn）、`rebuilds when the map files are incomplete or the progress file is corrupt`（缺 geojson → 重建）；P3 TBD-LAUNCH-MAP-003a..c。
- **REQ-LAUNCH-MAP-004** 进度文件与断点续建
  - 行为：读取 `<HOME>/map/progress.json`：若 `parsed.fingerprint === want.fingerprint` → `finished = parsed.phases`（字符串数组）；否则/读取失败 → `[]`。不校验 `phases` 是否为数组或元素合法（见 CLEANUP-LAUNCH-003）。
  - 依据：launcher.ts:458-467。
  - 验收：P1 `resumes a map build where it stopped`（finished=['parse','graph'] 只跑 map/icons）、`rebuilds when the stamp and progress belong to a different game version`；P3 TBD-LAUNCH-MAP-004a..c。
- **REQ-LAUNCH-MAP-005** 重置语义
  - 行为：若 `finished.length === 0` → 对 `[<HOME>/map/parser, <HOME>/map/gen, <HOME>/map/sprites]` 依次 `fs.rmSync(d, {recursive:true, force:true})` 后 `fs.mkdirSync(d, {recursive:true})`。若存在可续建进度 → 不删除任何目录。
  - 依据：launcher.ts:468-472。
  - 验收：P1 首次构建用例（目录由构建创建）、续建用例（保留既有产物）；P3 TBD-LAUNCH-MAP-005a..b。
- **REQ-LAUNCH-MAP-006** 四阶段定义（精确）
  | label | share | text（进度文案前缀） | script | args |
  |---|---|---|---|---|
  | parse | 0.55 | `Reading your game files (the longest part)` | `parser.mjs` | `['-i', gameDir, '-o', <HOME>/map/parser]` |
  | graph | 0.20 | `Building the road network` | `generator.mjs` | `['graph', '-m', 'usa', '-i', <HOME>/map/parser, '-o', <HOME>/map/gen]` |
  | map | 0.17 | `Drawing the map` | `generator.mjs` | `['map', '-m', 'usa', '-i', <HOME>/map/parser, '-o', <HOME>/map/gen, '--type', 'geojson']` |
  | icons | 0.08 | `Cutting map icons` | `generator.mjs` | `['spritesheet', '-m', 'usa', '-i', <HOME>/map/parser, '-o', <HOME>/map/sprites]` |
  - 说明：阶段顺序固定；share 用于进度条累计；地图输出为普通 GeoJSON（瓦片由 server 现场切，不需要 tippecanoe）。工具位于 `<PROGRAM_DIR>/tools/<script>`。
  - 依据：launcher.ts:474-513。
  - 验收：P1 `runs the five steps...`（4 次 spawn 的 script 顺序与参数）、`rebuilds when the map files are incomplete...`（工具序列表）、`resumes...`（只跑后两阶段）；P3 TBD-LAUNCH-MAP-006a..e。
- **REQ-LAUNCH-MAP-007** 工具子进程（runNode）契约
  - 行为：
    - `spawn(NODE_EXE, ['--max-old-space-size=12288', '<PROGRAM_DIR>/tools/<script>', ...args], {env: {...process.env, CODRIVER_NATIVE_DIR: '<PROGRAM_DIR>/native', FORCE_COLOR: '0', NO_COLOR: '1'}, windowsHide: true})`；
    - 每次阶段创建 `fs.createWriteStream(<HOME>/logs/map-<label>.log)`，子进程 stdout 与 stderr 数据都写入该文件；
    - 同时把每个数据块按 `/\\r|\\n/` 切分，对每个 `trim()` 后非空的行调用 `onLine(line)`；
    - 子进程 `exit`：`out.end()`；`code === 0` → resolve；否则 reject `Error('<label> failed (exit <code>)')`，错误对象附加 `{label, code, logFile: <HOME>/logs/map-<label>.log}`。
  - 依据：launcher.ts:317-358。
  - 验收：P1 地图构建用例（spawn 参数/env、日志落盘被 explainFailure 读取）、失败用例（reject 属性 label/code/logFile）；P3 TBD-LAUNCH-MAP-007a..e。
- **REQ-LAUNCH-MAP-008** 阶段内进度解析
  - 行为：工具输出行中若匹配 `/(\\d{1,3})%/` → `pct = min(100, Number(捕获)) / 100`，否则 `null`；
    - `step('map').detail = '<phase.text>… (<mins> min so far, this happens only once)'`，其中 `mins = ((Date.now() - t0) / 60000).toFixed(0)`，`t0` 为本轮构建开始时间；
    - `step('map').progress = pct !== null ? startedAt + share * pct : 保持当前值`，其中 `startedAt = done`（本阶段开始时已完成的 share 累计）。
  - 依据：launcher.ts:515-532。
  - 验收：P1 `runs the five steps...`（注入 `10%`、`250%` 与无百分比行并轮询状态；250% 被截断到 100%）；P3 TBD-LAUNCH-MAP-008a..d。
- **REQ-LAUNCH-MAP-009** 阶段完成后的产物整理
  - 行为：每阶段成功后：
    1. `done += share`；
    2. 若 label `graph` → `fs.copyFileSync(<HOME>/map/gen/usa-graph.json, <HOME>/map/parser/usa-graph.json)`（server 从 parser 目录读图）；
    3. 若 label `map` → `fs.renameSync(<HOME>/map/gen/ats.geojson, <HOME>/map/gen/usa-map.geojson)`（server 期望的文件名）；
    4. `finished.push(label)`；
    5. 覆盖写 `progress.json = JSON.stringify({fingerprint: want.fingerprint, phases: finished})`。
  - 依据：launcher.ts:533-549。
  - 验收：P1 `runs the five steps...`（graph 复制与 map 改名产物存在、progress 四阶段）、`resumes...`（map 阶段改名）、`rebuilds...`；P3 TBD-LAUNCH-MAP-009a..e。
- **REQ-LAUNCH-MAP-010** 完成标记与成功文案
  - 行为：全部阶段完成后 `fs.writeFileSync(<HOME>/map/stamp.json, JSON.stringify(want))`；`set('map','ok','Built in <mins> min', 1)`，其中 `mins = ((Date.now() - t0) / 60000).toFixed(1)`。
  - 依据：launcher.ts:550-552。
  - 验收：P1 `runs the five steps...`（stamp 内容、progress）、`rebuilds...`（stamp 更新）；P3 TBD-LAUNCH-MAP-010a..b。
- **REQ-LAUNCH-MAP-011** 已完阶段跳过
  - 行为：若 `finished.includes(phase.label)` → `done += share` 并 `continue`：不 spawn、不解析进度、不执行 MAP-009 的产物整理、不重复写 progress。
  - 依据：launcher.ts:515-519。
  - 验收：P1 `resumes a map build where it stopped`（仅 map/icons 两次 spawn）；P3 TBD-LAUNCH-MAP-011a..b。
- **REQ-LAUNCH-MAP-012** 失败-重试循环
  - 行为：
~~~
for (;;) {
  try { await buildMap(gameDir); break; }
  catch (e) {
    const f = explainFailure(e, gameDir);
    log('map build failed:', e instanceof Error ? e.message : e);
    status.error = f.reason; status.reportUrl = f.reportUrl;
    set('map', 'fail', f.reason);
    await new Promise(r => { retryRequested = r; });
    retryRequested = null;
    status.error = null; status.reportUrl = null;
  }
}
~~~
    即：失败后 setup 页展示错误块；等待 `POST /setup/retry`（SETUP-004）后清除 error/reportUrl 并**重新完整调用 buildMap**（由 progress.json 决定从哪一阶段继续，MAP-004/011）。
  - 依据：launcher.ts:773-789。
  - 验收：P1 `explains every kind of map failure and resumes on Try again`（9 次尝试/8 次重试）、`explains a map failure on Windows and retries into a successful build`、`logs a non-Error map failure through the fallback branch and recovers`；P3 TBD-LAUNCH-MAP-012a..d。

## 8. REQ-LAUNCH-ERR — 失败说明与错误报告

- **REQ-LAUNCH-ERR-001** 日志尾部读取 `explainFailure` 第 1 步
  - 行为：从 `err.logFile ?? ''` 读取日志全文（UTF-8），按 `/\\r?\\n/` 切分，过滤空白行，取**最后 30 行**，用 `'\\n'` 连接 → `tail`；任何读取异常 → `tail = ''`（例如错误没有 logFile、文件已被删除）。
  - 依据：launcher.ts:367-379。
  - 验收：P1 各类地图失败（有 logFile → 分类基于 tail；无 logFile → 空 tail 走通用分支）、`logs a non-Error map failure...`；P3 TBD-LAUNCH-ERR-001a..c。
- **REQ-LAUNCH-ERR-002** 原因分类（优先级从高到低）
  - 行为：`ram = Math.round(os.totalmem() / 2**30)`、`free = Math.round(os.freemem() / 2**30)`；
    1. `/heap out of memory|Allocation failed|ENOMEM/i` 命中 `tail` **或** `err.code === 134` → `Not enough memory (this PC has <ram> GB, <free> GB free). Close the game, browsers and other big programs, then press Try again.`
    2. 否则 `/ENOSPC|no space left/i` 命中 → `The disk is full. Free a few GB on the system drive, then press Try again.`
    3. 否则 `/EPERM|EACCES|EBUSY/i` 命中 → `A file was locked or not allowed. Close the game, then press Try again.`
    4. 否则通用：`line` = 从 tail 行数组**逆序**找第一个匹配 `/error|exception|cannot|failed|undefined/i` 的行；找不到 → 最后一个 tail 行（tail 为空则空串）；`phaseName = PHASE_NAME[err.label ?? ''] ?? 'A step'`；`reason = phaseName + ' failed: ' + (line.trim().slice(0,220) || err.message)`。
  - 依据：launcher.ts:380-403。
  - 验收：P1 `explains every kind of map failure...` 覆盖全部 4 类（含 exit 134、OOM 文本、ENOSPC、EPERM、错误行、最后一行、空日志回退 err.message）、`explains a map failure on Windows...`；P3 TBD-LAUNCH-ERR-002a..h。
- **REQ-LAUNCH-ERR-003** 阶段名映射 `PHASE_NAME`
  - 行为：`{parse:'Reading the game files', graph:'Building the road network', map:'Drawing the map', icons:'Cutting map icons'}`；未知/缺失 label → 通用 `A step`（报告标题用 `setup`）。
  - 依据：launcher.ts:361-366,402,411,436。
  - 验收：P1 各类失败文案断言；P3 TBD-LAUNCH-ERR-003a..b。
- **REQ-LAUNCH-ERR-004** DLC 列表（报告上下文）
  - 行为：`dlcs = fs.readdirSync(gameDir).filter(f => /^dlc_.*\.scs$/.test(f))`；读取失败 → `[]`。用于报告行：`- Map DLC files: <count> (<names>)`，names = 每项去掉 `/^dlc_|\\.scs$/g` 后以 `', '` 连接并截断到 400 字符。
  - 依据：launcher.ts:404-409,424-427。
  - 验收：P1 失败用例的报告 URL body 断言（含 DLC 数量/名字）、`neutral ending line` 用例（gameDir 被删 → DLC 读取失败路径）；P3 TBD-LAUNCH-ERR-004a..c。
- **REQ-LAUNCH-ERR-005** 报告正文格式（GitHub issue body）
  - 行为：按固定数组以 `'\\n'` 连接：
~~~
**What happened:** <PHASE_NAME[label] ?? err.message> failed on the first start (<err.message>).

- Co-Driver <VERSION>, <Windows|macOS> <os.release()>, <ram> GB RAM (<free> GB free)
- Map DLC files: <count> (<names 截断 400>)

End of the log:
<三个反引号>
<tail 最后 3500 字符>
<三个反引号>
~~~
    - 平台名：`isWindows ? 'Windows' : 'macOS'`（Linux → macOS 文案，见 CLEANUP-LAUNCH-012；注意与 REQ-PLAT 的 nativeVoiceLabel 判定不同）。
  - 依据：launcher.ts:410-433。
  - 验收：P1 失败用例通过 status.reportUrl 解码断言正文关键片段（What happened / RAM / DLC / End of the log）；P3 TBD-LAUNCH-ERR-005a..e。
- **REQ-LAUNCH-ERR-006** 报告 URL
  - 行为：`https://github.com/maxvel-coder/ats-co-driver/issues/new?title=<encodeURIComponent(title)>&body=<encodeURIComponent(report)>`；title = `First start: <PHASE_NAME[label] ?? 'setup'> failed`。写入 `status.reportUrl`；setup 页用作"Report this problem"链接（PAGE-005）。
  - 依据：launcher.ts:434-437。
  - 验收：P1 失败用例（reportUrl 存在且可解码）；P3 TBD-LAUNCH-ERR-006a..c。
- **REQ-LAUNCH-ERR-007** 未捕获异常
  - 行为：`process.on('uncaughtException', e => { status.error = String(e); log('ERROR', e); })`：不退出进程、不打印堆栈（仅 `String(e)`/Error 转字符串）；setup 页下次轮询显示错误。
  - 依据：launcher.ts:800-803。
  - 验收：P1 `reports a setup-page port conflict and survives an uncaught exception`（手工 emit uncaughtException 断言日志）；P3 TBD-LAUNCH-ERR-007a..b。
- **REQ-LAUNCH-ERR-008** 主流程 rejection
  - 行为：`main().catch(e => { status.error = String(e); log('ERROR', e); })`：同 ERR-007；不改变步骤状态、不退出（若 setup 页已监听则继续服务）。
  - 依据：launcher.ts:804-807。
  - 验收：P1 `reports a setup-page port conflict and survives an uncaught exception`（EADDRINUSE 进入该分支）；P3 TBD-LAUNCH-ERR-008。
- **REQ-LAUNCH-ERR-009** controls 修补异常
  - 行为：只记录 `controls check failed: <e>`（REQ-LAUNCH-PLUGIN-009），不影响其他步骤。
  - 依据：launcher.ts:769-771。
  - 验收：P1 `logs a broken controls check instead of failing the start`；P3 TBD-LAUNCH-ERR-009。

## 9. REQ-LAUNCH-VOICE — 语音包下载

- **REQ-LAUNCH-VOICE-001** 就绪判定
  - 行为：`onnx = <HOME>/voice/en_US-amy-medium.onnx`、`json = onnx + '.json'`；两者都 `existsSync` → `set('voice','ok','Amy is ready')`（无 progress），不联网。
  - 依据：launcher.ts:594-598。
  - 验收：P1 `uses an up-to-date map and an already downloaded voice...`（Amy is ready、无 fetch 下载）、`launcher-setup.test.ts` 用例；P3 TBD-LAUNCH-VOICE-001a..b。
- **REQ-LAUNCH-VOICE-002** 下载流程
  - 行为：否则：
    1. `set('voice','run','Downloading from the Piper voice library (60 MB)…', 0)`；
    2. `download(base + name + '.onnx.json', json, () => {})`（进度回调空实现）；
    3. `download(base + name + '.onnx', onnx, p => assign(step('voice'), { progress: p, detail: 'Downloading from the Piper voice library, <round(p*100)> %' }))`；
    4. `set('voice','ok','Amy is ready', 1)`。
  - 常量：`name = 'en_US-amy-medium'`；`base = 'https://huggingface.co/rhasspy/piper-voices/resolve/main/en/en_US/amy/medium/'`。
  - 依据：launcher.ts:48-52,594-608。
  - 验收：P1 `downloads the voice with a progress percentage when the size is known`、`downloads the voice when the server sends no content length`、`runs the five steps...`（fetch URL 断言含 .onnx/.onnx.json）；P3 TBD-LAUNCH-VOICE-002a..e。
- **REQ-LAUNCH-VOICE-003** 下载原语 `download(url, to, onProgress)`
  - 行为：
    1. `res = await fetch(url, {redirect:'follow'})`；
    2. 若 `!res.ok || !res.body` → 抛 `Error('download failed: HTTP <status>')`；
    3. `total = Number(res.headers.get('content-length')) || 0`（缺失/非法 → 0）；
    4. `part = to + '.part'`；`out = fs.createWriteStream(part)`；注册 `out.on('error', e => failure = e)`；
    5. 逐块（AsyncIterable）写：若已 `failure` → break；`out.write(chunk)` 返回 false → 等待一次 `'drain'`；`got += chunk.length`；若 `total` 非 0 → `onProgress(got/total)`；
    6. 循环后 `failure `非空 → 抛出；否则 `await out.end()`（成功回调 resolve；遇 error reject）；再次检查 `failure` 并抛出；`fs.renameSync(part, to)`（原子替换目标）；
    7. 任何异常 → `out.destroy()` + `fs.rm(part, {force:true}, () => {})`（异步清理，忽略错误）+ 重新抛出。
  - 依据：launcher.ts:554-592。
  - 验收：P1 5 个下载失败用例（HTTP 404、body 缺失、非 Error 抛出、写入中途 error+drain、end 关闭阶段 error）+ 2 个成功用例；P3 TBD-LAUNCH-VOICE-003a..h。
- **REQ-LAUNCH-VOICE-004** 失败降级
  - 行为：任何异常 → `set('voice','warn','Couldn't download (<msg>), the <nativeVoiceLabel()> is used for now')`，其中 `msg = e instanceof Error ? e.message : e`；不得中断启动（地图/server 继续）；不重试、不清理已存在的部分文件（除 .part）。
  - 依据：launcher.ts:609-620。
  - 验收：P1 全部下载失败用例（warn detail 断言）、`runs the five steps...`（成功路径）；P3 TBD-LAUNCH-VOICE-004a..e。

## 10. REQ-LAUNCH-SERVER — server 交接与子进程

- **REQ-LAUNCH-SERVER-001** 交接时序
  - 行为：语音步骤完成后：
    1. `set('server','run','Loading the map (about a minute)…')`；
    2. `await new Promise(r => setTimeout(r, 1800))` — **固定 1800 ms**，让 setup 页轮询拿到最后状态并准备跳转（PAGE-004）；
    3. `setupServer.closeAllConnections()`（立即断开所有 keep-alive 连接）；
    4. `await new Promise(r => setupServer.close(() => r()))`（停止监听、等待关闭完成）；
    5. `startServer(gameDocs)`。
  - 依据：launcher.ts:790-797。
  - 验收：P1 `uses an up-to-date map...`（交接前轮询到状态；交接后 /setup/status 不可用）、`runs the five steps...`（1800ms 被测试缩短后服务关闭、server spawn）；P3 TBD-LAUNCH-SERVER-001a..d。
- **REQ-LAUNCH-SERVER-002** server 子进程 spawn 契约
  - **P1 legacy（历史证据）**：`spawn(NODE_EXE, ['--max-old-space-size=12288', '<PROGRAM_DIR>/server.mjs'], {env:{...process.env, CODRIVER_PROGRAM_DIR, CODRIVER_HOME, CODRIVER_WEB_DIR:'<PROGRAM_DIR>/web', CODRIVER_MAPLIBRE_DIR:'<PROGRAM_DIR>/maplibre', CODRIVER_PIPER_EXE:piperExePath(PROGRAM_DIR), CODRIVER_GAME_DOCS:gameDocs, CODRIVER_PORT:String(PORT)}, windowsHide:true})`；stdout/stderr 为管道。
  - **P4 Go（ADR-013）**：**同一二进制 `server` 子命令**（无 Node runtime、无 `--max-old-space-size`、无 `server.mjs`）：
    - argv：`[CODRIVER_BIN, 'server', '--home', HOME, '--data-dir', <HOME>/data, '--port', String(PORT), '--web-dir', <webDir>, '--maplibre-dir', <maplibreDir>, '--game-docs', gameDocs]`（web/maplibre 默认内嵌时可省略；launcher 仍显式传以保持资产覆盖能力）；测试/排障可加 `--plugin-ws`、`--log-level`；
    - env：继续注入 P1 的 **7 个变量**（CODRIVER_PROGRAM_DIR/HOME/WEB_DIR/MAPLIBRE_DIR/PIPER_EXE/GAME_DOCS/PORT，语义不变，GO-004）；测试注入另加 CODRIVER_TEST_MODE/PLUGIN_WS/LOG_LEVEL（仅显式生效）；
    - `windowsHide:true`；stdout/stderr 管道（不 inherit）；
    - 交接时序、关闭 setup 后再启动 server 的顺序不变（SERVER-001）。
  - 依据：P1 launcher.ts:681-700；ADR-013；cli-lifecycle.md §2.3/§3.4/§5.1。
  - 验收：P1 断言 legacy spawn 参数（历史）；P3 Go 断言 subcommand argv/env；P5 生命周期用例（SIGTERM/退出码/端口释放）按 GO-005/GO-008。
- **REQ-LAUNCH-SERVER-003** 输出转发与就绪检测
  - **P1 legacy（历史证据）**：创建 `<HOME>/logs/server.log` 写流；server 的 stdout **和** stderr 数据块 → 同时写入文件与 `process.stdout`（原样字节）；数据块文本匹配 `/ready: open/` → `set('server','ok','Running')`（可多次触发，幂等）。
  - **P4 Go（ADR-013）**：
    1. 同样 tee 到 server.log 与 launcher stdout（原样字节，**不得**加前缀/改行）；
    2. server 就绪行必须包含 **`ready: open <url>`**（至少给出 `http://127.0.0.1:<port>`，可附局域网 URL；建议行首 HH:MM:SS）；launcher 仍以 `/ready: open/` 检测并置 server=ok；
    3. **P5 权威就绪判定** = 进程存活 + `GET /api/meta` 200（REQ-UIAPI-001；body 含 bounds/mapMPerGameM/laneM），超时 30s（慢机 60s）；**不新增 `/health`**（ADR-002）；
    4. ready 前的 panic/启动失败 → 进程退出 1、不打印 ready；launcher 按 SERVER-004 传播。
  - 依据：P1 launcher.ts:683,701-707；ADR-013；cli-lifecycle.md §2.3/§3.5.2。
  - 验收：P1 断言 ready: open 前后数据与 Running 状态（历史）；P3/P5 断言 ready 行格式 + /api/meta 到达顺序与失败路径（TBD-LAUNCH-SERVER-003a..e）。
- **REQ-LAUNCH-SERVER-004** server 退出传播
  - 行为：server 子进程 `exit` → `log('Co-Driver server stopped (exit <code>)')` 后 `process.exit(code ?? 0)`（code 为 null 时退出码 0，例如被信号终止）。launcher 不做重启。
  - 依据：launcher.ts:708-711。
  - 验收：P1 `runs the five steps...`（分别 emit exit 3 与 exit null → process.exit(3)、process.exit(0) 调用记录）；P3 TBD-LAUNCH-SERVER-004a..c。
- **REQ-LAUNCH-SERVER-005** 无就绪超时
  - 行为：server 若迟迟不打印 `ready: open`，launcher 无限等待（无超时、无看门狗）；setup 页已关闭，用户只能从日志/进程状态判断。
  - 依据：launcher.ts:701-713。
  - 验收：无 P1 直接测试（负向契约）；P3 TBD-LAUNCH-SERVER-005。

## 11. 数据契约与文件布局（规范性）

### 11.1 HOME 布局（REQ-LAUNCH-HOME-001）

~~~
<HOME>/                                   userDataDir()（CODRIVER_HOME 可覆盖）
├── launcher.json                         玩家手选的游戏目录（GAME-001/SETUP-003）
├── plugin-paths.txt                      已安装插件副本清单，卸载器据此删除（PLUGIN-007）
├── map/
│   ├── parser/                           parser 输出 + usa-graph.json 副本（server 读取）
│   ├── gen/                              graph/map 输出；最终 usa-map.geojson
│   ├── sprites/                          spritesheet 输出
│   ├── progress.json                     断点续建记录（MAP-009）
│   └── stamp.json                        构建标记（MAP-010）
├── voice/
│   ├── en_US-amy-medium.onnx             Piper 语音模型（VOICE-002）
│   └── en_US-amy-medium.onnx.json        Piper 模型配置
└── logs/
    ├── launcher.log                      本轮启动日志（覆盖写；HOME-002）
    ├── map-parse.log / map-graph.log / map-map.log / map-icons.log   工具输出（MAP-007）
    └── server.log                        server 子进程输出（SERVER-003）
~~~

### 11.2 文件 schema

- `launcher.json`（SETUP-003 写入，GAME-001 读取；无缩进、无尾随换行）：
~~~json
{"gameDir":"/path/to/American Truck Simulator"}
~~~
- `map/stamp.json`（MAP-010；无缩进）：
~~~json
{"fingerprint":"0123456789abcdef","builder":"1.0.4"}
~~~
- `map/progress.json`（MAP-009；无缩进；phases 为已完成阶段名的前缀，顺序 = 阶段顺序）：
~~~json
{"fingerprint":"0123456789abcdef","phases":["parse","graph"]}
~~~
- `plugin-paths.txt`（PLUGIN-007；每行一个绝对路径；分隔符 = platform.pluginListNewline()；末尾总有一个换行）：
~~~
/Applications/American Truck Simulator.app/Contents/MacOS/plugins/ats_codriver.dylib
~~~
- 日志文件：UTF-8 纯文本，行以 `\\n` 结尾；无时间戳（除 launcher.log 行首时间）。

### 11.3 setup 状态 JSON（GET /setup/status body）

- 初始（启动后、任何步骤执行前）：
~~~json
{
  "version": "1.0.4",
  "steps": [
    { "id": "game", "label": "Find American Truck Simulator", "state": "wait", "detail": "" },
    { "id": "plugin", "label": "Install the game plugin", "state": "wait", "detail": "" },
    { "id": "map", "label": "Build the map from your game", "state": "wait", "detail": "" },
    { "id": "voice", "label": "Download the voice (Amy)", "state": "wait", "detail": "" },
    { "id": "server", "label": "Start Co-Driver", "state": "wait", "detail": "" }
  ],
  "error": "",
  "done": false,
  "needGameDir": false
}
~~~
- 步骤对象在运行中可能出现 `"progress": <0..1 的数>`（仅当 set 时传了数字）；`state/ detail` 始终存在且为字符串。
- 地图失败时根对象额外出现 `"reportUrl": "https://github.com/.../issues/new?title=...&body=..."` 且 `error` 为原因字符串；重试后二者变为 `null`（字段存在、值为 null）。
- 交接后该 endpoint 不再存在（server 接管端口）。

### 11.4 子进程 CLI/环境契约（跨域引用）

**P1 legacy（历史证据）**

| 子进程 | 调用参数 | 环境 | 输出/日志 | 需求归属 |
|---|---|---|---|---|
| parser | `--max-old-space-size=12288 <PROGRAM_DIR>/tools/parser.mjs -i <gameDir> -o <HOME>/map/parser` | 继承 + `CODRIVER_NATIVE_DIR=<PROGRAM_DIR>/native`、`FORCE_COLOR=0`、`NO_COLOR=1` | stdout/stderr → map-parse.log；0=成功 | REQ-PARSER |
| generator graph | `... generator.mjs graph -m usa -i <parser> -o <gen>` | 同上 | map-graph.log；产物 usa-graph.json | REQ-GEN |
| generator map | `... generator.mjs map -m usa -i <parser> -o <gen> --type geojson` | 同上 | map-map.log；产物 ats.geojson | REQ-GEN |
| generator spritesheet | `... generator.mjs spritesheet -m usa -i <parser> -o <sprites>` | 同上 | map-icons.log | REQ-GEN |
| server | `--max-old-space-size=12288 <PROGRAM_DIR>/server.mjs` | 继承 + 7 变量（下表） | stdout/stderr → server.log + launcher stdout；`ready: open` | REQ-UIAPI/TEL/MAP |

**P4 Go（ADR-013）**：单二进制 + 子命令；**无 Node runtime、无 `--max-old-space-size`、无 `*.mjs`**。launcher 调用：

| 阶段 | P4 Go argv（示意） | 环境/输出 | 需求归属 |
|---|---|---|---|
| parser | `ats-co-driver tools parser -i <gameDir> -o <HOME>/map/parser` | 继承 env（CODRIVER_NATIVE_DIR 可接受但 Go 忽略；NO_COLOR/FORCE_COLOR 控制颜色）；stdout/stderr → map-parse.log；exit 0=成功 | REQ-PARSER |
| generator graph | `ats-co-driver tools generator graph -m usa -i <parserDir> -o <genDir>` | map-graph.log；输出 usa-graph.json | REQ-GEN |
| generator map | `... generator map -m usa -i <parserDir> -o <genDir> --type geojson` | map-map.log；输出 ats.geojson | REQ-GEN |
| generator spritesheet | `... generator spritesheet -m usa -i <parserDir> -o <spritesDir>` | map-icons.log | REQ-GEN |
| server | `ats-co-driver server --home ... --port ... --web-dir ... --maplibre-dir ... --game-docs ...`（GO-005） | server.log + launcher stdout；`ready: open <url>` | REQ-UIAPI/TEL/MAP |

- 进度契约保持：工具 stdout 进度行必须含 `NN%`（launcher 以 `/(\d{1,3})%/` 解析；REQ-MAP-008 不变）。
- **tools CLI parity**：参数/输出/退出码与 REQ-PARSER/REQ-GEN 一致；generator 12 子命令在 P4 全量实现（ADR-013；禁止静默 not-implemented）。
- **有意差异**：调用前缀由 `node tools/parser.mjs` 变为 `ats-co-driver tools parser`（P5 计划 §19.3 #9；属打包/进程形态，不改变 tools 行为契约）。

server 环境变量（launcher 显式注入，覆盖同名继承值；P4 Go 保持 7 个 P1 变量语义，GO-004）：

| 变量 | 值 |
|---|---|
| `CODRIVER_PROGRAM_DIR` | 程序/二进制所在目录（P1=<install>/app；Go=二进制目录） |
| `CODRIVER_HOME` | `<HOME>` |
| `CODRIVER_WEB_DIR` | web 资产目录（P4 默认内嵌，可覆盖） |
| `CODRIVER_MAPLIBRE_DIR` | maplibre 资产目录（P4 默认内嵌，可覆盖） |
| `CODRIVER_PIPER_EXE` | `piperExePath(PROGRAM_DIR)`（REQ-PLAT-PIPER-EXE-001） |
| `CODRIVER_GAME_DOCS` | gameDocs（GAME-004） |
| `CODRIVER_PORT` | `String(PORT)` |

P4 新增（仅测试/开发显式使用）：`CODRIVER_TEST_MODE`、`CODRIVER_PLUGIN_WS`、`CODRIVER_LOG_LEVEL`、`CODRIVER_DATA_DIR`（见 §12、§19 GO-004）。

### 11.5 报告 URL

`https://github.com/maxvel-coder/ats-co-driver/issues/new?title=<title>&body=<report>`（两者均 `encodeURIComponent`），title/body 格式见 ERR-005/006。

## 12. 环境变量契约（launcher 读取；跨域权威表）

> 本表为 launcher/server/tools 的**环境变量权威**（P4 增补见 §19 GO-004）；REQ-PLAT §15 的"本域读取"表引用本表。优先级：**命令行标志 > CODRIVER_* 环境变量 > 默认值**；launcher 向 server 显式注入的 7 个 P1 变量覆盖同名继承值。测试/开发变量仅显式使用时生效，默认用户路径不变（ADR-002/013）。

| 变量 | 读者 | 语义 | 默认 | 状态/条件 |
|---|---|---|---|---|
| `CODRIVER_HOME` | launcher/server/tools | 用户数据根 | 平台默认（REQ-PLAT DIR-001） | P1 原样 |
| `CODRIVER_PORT` | launcher/server | setup/server 端口；非 0 数字 | 8080 | P1 原样；`--port 0` 仅 TEST_MODE（测试） |
| `CODRIVER_PROGRAM_DIR` | launcher/server/tools | 程序目录 | 二进制所在目录 | P1 原样（P1=import.meta.dirname） |
| `CODRIVER_WEB_DIR` | server/launcher | web 资产目录 | 内嵌（P1=PROGRAM_DIR/web） | P1 原样 |
| `CODRIVER_MAPLIBRE_DIR` | server | maplibre 目录 | 内嵌 | P1 原样 |
| `CODRIVER_GAME_DOCS` | launcher/server | 游戏用户目录 | 平台默认 | P1 原样 |
| `CODRIVER_PIPER_EXE` | launcher/server | Piper 可执行 | PROGRAM_DIR/piper/piper[.exe] | P1 原样 |
| `CODRIVER_NATIVE_DIR` | tools parser | 原生 addon 目录 | 无 | P1 原样；**P4 Go 接受并忽略**（无 native addon） |
| `CODRIVER_NO_BROWSER` | launcher/platform | 非空→不打开浏览器 | 未设置 | P1 原样 |
| `CODRIVER_NO_PLUGIN` | launcher | 非空→跳过插件安装/controls | 未设置 | P1 原样 |
| `CODRIVER_PLUGIN_WS` | server | 插件 WS URL 覆盖（默认 `ws://127.0.0.1:25555/ws`） | 默认 25555 | **P4 新增（测试注入，GO-004）**；非 loopback 需 `CODRIVER_TEST_MODE=1` |
| `CODRIVER_TEST_MODE` | launcher/server/tools | 解锁测试专用覆盖（`--port 0`、非 loopback plugin-ws 等） | 未设置 | **P4 新增（仅测试）**；未设置时测试覆盖项拒绝并退出 1 |
| `CODRIVER_DATA_DIR` | server | 覆盖 `HOME/data`（settings/favourites/job-windows） | HOME/data | **P4 新增（测试/隔离）** |
| `CODRIVER_LOG_LEVEL` | 全部 | debug/info/warn/error | info | **P4 新增（NFR-OBS-003；GO-010）** |
| `CODRIVER_RESOURCES_DIR` | tools generator | 地图参考数据目录 | 内嵌 | **P4 新增（开发/P5 覆盖）** |
| `CODRIVER_HEADLESS` | launcher | 等价 `--headless` | 未设置 | **P4 新增（可选）** |
| `LOCALAPPDATA` / `USERPROFILE` / `HOME` | platform | 平台目录解析（见 REQ-PLAT §15） | OS 默认 | 只读引用 |

## 13. CLI / 进程 / stdout 契约

### 13.1 P1 legacy（历史证据；§0.1-§18 口径）

- **REQ-LAUNCH-CLI-001**（legacy）无命令行参数：启动器不接受参数（所有行为由环境变量/文件决定）；未知参数被忽略。
- **REQ-LAUNCH-CLI-002**（legacy）stdout：仅两类内容——启动横幅（原文见 FLOW-004）与 `log()` 行（HOME-002）；server 子进程 stdout/stderr 也会被原样转发（SERVER-003）。stderr 不主动写。
- **REQ-LAUNCH-CLI-003**（legacy）进程退出码：正常路径由 server 子进程退出码决定（SERVER-004）；启动早期异常路径无显式退出码（通常 0，取决于句柄）；端口占用且无其他句柄时也是 0（ERR-008）。
- **REQ-LAUNCH-CLI-004**（legacy）单实例：无锁文件/互斥量；仅靠 `/api/connect` 探测（FLOW-005）。两个启动器几乎同时启动时可同时通过探测并争抢端口（CLEANUP-LAUNCH-008）。
- 以上 4 条在 **P4 Go 由 §19 GO-002/003/007/008 取代**（有意差异，P5 按修复后验收）；P1 测试仅作历史与兼容基线证据。

### 13.2 P4 Go CLI / 进程契约（ADR-013；详见 §19）

| 命令 | 用途 | 默认/可见性 | 契约依据 |
|---|---|---|---|
| `ats-co-driver`（无参数） | launcher 首启流程 | 用户默认（快捷方式/.app 无参启动） | GO-001/GO-002；行为与 REQ-LAUNCH 流程一致 |
| `ats-co-driver launcher` | 显式 launcher | 脚本/测试 | GO-002 |
| `ats-co-driver server` | 独立 server（launcher 子进程；P5 harness） | 用户不可见 | GO-005/GO-006 |
| `ats-co-driver tools parser` | 地图解析 | 内部工具 | REQ-PARSER |
| `ats-co-driver tools generator <cmd>` | 地图生成（12 子命令全量） | 内部工具 | REQ-GEN；ADR-013 |
| `ats-co-driver version` / `--version` | 版本（单源） | 用户排障 | GO-011 |
| `ats-co-driver --help` / `help` | 用法 + 开发标志 | 用户/CI | GO-002；退出 0 |

开发/测试标志（仅显式使用生效，默认用户路径不变）：`--headless`、`--no-browser`、`--no-plugin`、`--home`、`--data-dir`、`--port`、`--game-docs`、`--program-dir`、`--web-dir`、`--maplibre-dir`、`--resources-dir`、`--piper-exe`、`--log-level`（环境等价见 §12）。`--port 0` 仅在 `CODRIVER_TEST_MODE=1` 下允许；launcher 在 `--port 0` 时向 stdout 输出实际端口（建议 `setup: http://127.0.0.1:<port>/`）。

**退出码契约（GO-008；跨域统一）**

| 场景 | 码 |
|---|---|
| 成功（正常结束/help/version/dryRun） | 0 |
| 参数/校验/输入/处理/外部命令失败、server 端口占用/地图加载失败 | 1 |
| generator focus city 不存在 | 2（唯一业务码） |
| launcher 正常（server 退出后） | = server 子进程退出码（null→0） |
| launcher 被 SIGTERM/SIGINT 优雅关闭 | 0（P1 无处理，有意差异） |
| launcher 收到第二个信号/超时强杀 | 130（Unix）/1（Windows） |
| 已运行探测命中（单实例活锁） | 0（打开 /connect 后返回） |
| panic（recover 边界） | 1 + 日志（不打印 ready） |

**进程/信号（GO-008）**：launcher SIGINT/SIGTERM → 停 server 子进程（SIGTERM→5s→Kill）→ 关闭 setup → 退出 0；Windows Job Object 防孤儿。server SIGTERM/SIGINT → graceful（HTTP/WS/插件连接关闭、端口释放）≤5s 退出 0，超时退出 1。无参默认行为、横幅、日志格式保持 SERVER/CLI legacy 契约。

**stdout/日志**：launcher 横幅原文 + `HH:MM:SS log` 行；server 就绪行必须含 `ready: open`；工具进度行必须含 `NN%`；日志级别由 `CODRIVER_LOG_LEVEL` 控制（GO-010）。

## 14. 平台差异汇总（launcher 域）

| 行为 | macOS | Windows | Linux（P1 legacy 实际） | P4 Go 目标/范围（ADR-001/013） |
|---|---|---|---|---|
| 插件目标文件/目录 | `.app/Contents/MacOS/plugins/*.dylib` | `bin/win_x64/plugins/*.dll` | 走非 mac 分支（dylib + win 目录，不可用） | P4/P5 保真 macOS+Windows；Linux 属 P6（REQ-PLAT §19 RANGE-*） |
| 安装后处理 | xattr 去隔离 + codesign ad-hoc | 无 | 无 | 同 P1（mac/win） |
| 安装成功文案 | "If macOS asks ... choose Allow" | "advanced SDK features ... choose OK" | Windows 文案 | 同 P1；Linux P6 定（不得静默 Windows 文案） |
| 权限失败文案/兜底 | macOS 权限提示 | PowerShell UAC 提权重试 → 手动复制提示 | Windows 文案（UAC 不可用） | 同 P1；UAC 命令参数化（CLEANUP-010 修复，P5 差异 #8） |
| `plugin-paths` 换行 | LF | CRLF | LF | 同 P1 |
| 打开浏览器/文件夹 | open | cmd start / explorer | 走 Windows 分支（不可用） | 同 P1；Linux P6（xdg-open 等，Q-PLAT-01） |
| PC 语音引擎 | Piper + say/afplay | Piper + System.Speech(PowerShell) | 走 Windows 分支（powershell 不可用） | 同 P1；Linux P6 |
| 原生语音标签 | `macOS voice` | `Windows voice` | `Windows voice`（不一致，CLEANUP-012） | P4 Go 必须按真实平台返回（修复 CLEANUP-012：Linux→明确标签/未支持）；P5 差异登记 |
| 报告平台标签 | macOS | Windows | macOS（isWindows 为假；缺陷） | P4 Go 修复：按平台返回 macOS/Windows/Linux-unsupported（P5 差异） |

- P4/P5 平台保真范围 = **macOS + Windows**（ADR-001）；Linux 构建可选但**不纳入 P4/P5 平台保真验收**，P6 必达（REQ-PLAT §19）。
- Linux 的 launcher 行为：P4 Go 不得静默复用 Windows 分支；平台服务选择必须显式（未支持 → 明确错误/降级 + 日志），测试覆盖见 REQ-PLAT RANGE-002。

## 15. 错误矩阵（launcher 域速查）

| 失败点 | 处理 | 用户可见 |
|---|---|---|
| setup 页读取失败/端口占用 | main catch：status.error + ERROR 日志；不退出 | 无页面或页面显示错误（若页面已在监听） |
| findGameDir 抛错 | main catch（同上） | 页面错误文本 |
| 游戏未找到 | needGameDir + 页面手选输入框 | 可继续 |
| 插件复制失败 | 分类 → warn/fail 文案；继续流程 | 插件步骤 warn/fail |
| controls 修补失败 | 仅日志 | 插件步骤保持原状态 |
| 地图构建失败 | explainFailure 分类 + 页面错误块 + "Try again" 重试（可无限次） | 错误原因 + GitHub 报告链接 |
| 语音下载失败 | warn 文案；继续 | 语音步骤 warn |
| server 启动/运行失败 | server 退出 → 启动器以该退出码退出 | 窗口关闭（日志 server.log） |
| 未捕获异常 | 仅记录，不退出 | 页面下次轮询显示 error |

> **P4 Go 退出语义（ADR-013）**：P1 的"端口占用/未捕获异常→通常 0/仅记录"不适用于 Go 生命周期；Go 的退出码/信号按 §13.2 退出码表与 GO-008（SIGTERM 优雅 0、第二信号 130/1、panic 1）。P5 按 §19.3 有意差异验收。

## 16. 未决问题（需 lead/用户/P2 评审决策）

| # | 问题 | 现状/结论 | 状态 |
|---|---|---|---|
| Q-LAUNCH-01 | setup 非法 JSON 无处理（挂起 + unhandledRejection） | **已关闭**：ADR-003 采纳修正语义（400 invalid-json/500/413/64KiB）；SETUP-003 双栏改写；P5 按修复后验收 | ✅ 已关闭 |
| Q-LAUNCH-02 | `status.done` 恒 false（页面未使用） | 保留 P1 语义（ADR-013：默认行为保持）；P2 可后续定义完成语义 | ⏳ 待决策（低优先） |
| Q-LAUNCH-03 | `progress.json.phases` 不校验可致永久失败-重试循环 | **已裁决**：ADR-013 批准修复（CLEANUP-003）；Go 校验/降级全量重建；P5 差异 #5 | ✅ 已关闭 |
| Q-LAUNCH-04 | 断点续建不校验中间产物 | **已裁决**：ADR-013 批准修复（CLEANUP-005）；每阶段前校验阶段输入产物，缺失重跑该阶段 | ✅ 已关闭 |
| Q-LAUNCH-05 | 固定 1800ms 交接等待 | **保持 P1 值**（ADR-013 批准保持契约）；事件驱动改造需 REQ 变更/P5 后续 | ✅ 已裁决（保持） |
| Q-LAUNCH-06 | `alreadyRunning` 任何 2xx 即认定本产品 | **已裁决**：ADR-013 增强：/api/connect 响应形状校验（urls/plugin/version）；P5 差异 #3 | ✅ 已关闭 |
| Q-LAUNCH-07 | 无单实例锁 | **已裁决**：ADR-013 新增 HOME/launcher.lock + 端口绑定；P5 差异 #3 | ✅ 已关闭 |
| Q-LAUNCH-08 | Windows UAC 命令字符串拼接注入风险 | **已裁决**：ADR-013 批准参数化/转义（CLEANUP-010）；P5 差异 #8 | ✅ 已关闭 |
| Q-LAUNCH-09 | 语音文件仅存在性校验 | 保持 P1（ADR-013 默认行为保持）；后续可加大小/解析校验（需登记） | ⏳ 待决策 |
| Q-LAUNCH-10 | `builder` 不参与就绪判定 | 保持 P1；应用升级是否重建地图待评审 | ⏳ 待决策 |
| Q-LAUNCH-11 | 报告 URL 过长 | 保持 P1；P5 观察 GitHub 打开失败再定 | ⏳ 待决策 |
| Q-LAUNCH-12 | controls 修改无 UI 恢复路径 | 保持 P1；建议 P6 设置页/卸载恢复 | ⏳ 待决策 |
| Q-LAUNCH-13 | Linux 全流程支持 | **已裁决**：ADR-001/013——P4/P5 保真仅 macOS+Windows；Linux P6 必达（REQ-PLAT §19） | ✅ 已关闭（P6 跟踪） |
| Q-LAUNCH-14 | Go CLI/开发标志是否改变默认行为 | **已裁决**：ADR-013——默认无参行为不变；新增标志仅显式生效；P5 差异 #1/#9 | ✅ 已关闭 |
| Q-LAUNCH-15 | 是否新增 `/health` 就绪端点 | **已裁决**：不新增（ADR-013/002）；就绪 = `ready: open` + `/api/meta 200` | ✅ 已关闭 |

## 17. 产品缺陷/风险 → REQ-CLEANUP / BUG 候选

| 候选 ID | 类型 | 描述 | 依据 |
|---|---|---|---|
| BUG-LAUNCH-001 | 已确认缺陷 | `POST /setup/game-dir` 收到非法 JSON 时 async handler 抛错且无 catch：请求挂起、产生 unhandledRejection；本机任意进程可触发 | launcher.ts:637-650 |
| CLEANUP-LAUNCH-002 | 死字段 | `status.done` 始终 false，从未置真 | launcher.ts:93-99 |
| CLEANUP-LAUNCH-003 | 健壮性 | `progress.json.phases` 未校验；非数组/异常值会导致 buildMap 抛错 → 无限重试同一失败（需人工删文件） | launcher.ts:458-467,516 |
| CLEANUP-LAUNCH-004 | 并发 | 全局单槽回调 `gameDirPicked`/`retryRequested`：重复 POST 静默覆盖/丢失；无超时/确认 | launcher.ts:678-679,749-751,783-785 |
| CLEANUP-LAUNCH-005 | 一致性 | 续建仅信 progress；不校验已完阶段产物，缺失时后阶段失败而非重跑该阶段 | launcher.ts:516-519 |
| CLEANUP-LAUNCH-006 | 时间耦合 | 固定 1800ms 交接等待 + 页面 800ms 轮询；慢机器/页面未加载时依赖时序 | launcher.ts:794 |
| CLEANUP-LAUNCH-007 | 误判 | alreadyRunning 仅看 HTTP ok；8080 被其他服务占用 → 误开 `/connect` | launcher.ts:715-724 |
| CLEANUP-LAUNCH-008 | 并发 | 无单实例锁；两个启动器可同时通过探测并争抢端口，后到者展示 EADDRINUSE 错误页 | launcher.ts:732-737 |
| CLEANUP-LAUNCH-009 | 清理 | 下载崩溃遗留 `.part`；启动时不清理 | launcher.ts:564,587-590 |
| CLEANUP-LAUNCH-010 | 安全/健壮性 | Windows UAC 命令用字符串拼接路径（未转义 `"`、`&`、`'` 等），特殊路径会失败/注入 | launcher.ts:262-272 |
| CLEANUP-LAUNCH-011 | 双源版本 | `VERSION='1.0.4'` 与打包脚本/installer.iss 版本号双源（已知缺陷） | launcher.ts:36；build/installer.iss |
| CLEANUP-LAUNCH-012 | 文案 bug | 错误报告平台标签 = `isWindows ? 'Windows' : 'macOS'`，Linux 显示 macOS；与 nativeVoiceLabel 不一致 | launcher.ts:416 |
| CLEANUP-LAUNCH-013 | 数据保真 | controls 修补保留原表达式空白，可能产生双空格（P5 逐字节要求） | launcher.ts:198 |
| CLEANUP-LAUNCH-014 | 生命周期 | 无 SIGINT/SIGTERM 处理；关闭窗口时 setup/server 子进程清理依赖 OS，可能遗留 node 进程 | launcher.ts 全文 |
| CLEANUP-LAUNCH-015 | 可观测性 | `launcher.log` 每次启动覆盖（flags 'w'），无轮转/历史 | launcher.ts:57-59 |
| CLEANUP-LAUNCH-016 | 崩溃风险 | runNode 的 `createWriteStream` 未注册 error 处理器：日志盘满/不可写时流 error 无人处理（可能 uncaughtException），且 runNode promise 不 resolve → 地图流程永久挂起 | launcher.ts:337-357 |
| CLEANUP-LAUNCH-017 | 信息暴露 | `/setup/status` 向任何本机进程暴露游戏路径/错误详情（仅绑定 127.0.0.1） | launcher.ts:630-636 |
| CLEANUP-LAUNCH-018 | 完整性 | 语音仅存在性就绪判定；半下载/损坏文件不会被重下 | launcher.ts:594-598 |
| CLEANUP-LAUNCH-019 | 升级语义 | ready 判定不含 `builder`：应用升级但游戏文件未变 → 不重建地图（工具输出格式变化风险） | launcher.ts:449-453 |
| CLEANUP-LAUNCH-020 | 用户数据 | enableButtonsInProfiles 直接改写玩家 profile（仅一次备份），无 UI 恢复路径 | launcher.ts:174-210,761-771 |
| CLEANUP-LAUNCH-021 | 边界 | 非 `SiiNunit` 开头的 controls 文件被静默跳过（可能漏修补），无提示 | launcher.ts:187 |
| CLEANUP-LAUNCH-022 | 文案 | 报告链接 body 可能超长（GitHub URL 限制）导致打开失败 | launcher.ts:410-437 |
| CLEANUP-LAUNCH-023 | 时序 | 地图失败后 `status.error` 在重试时置 null 再重新失败：页面在极短时间内可能闪烁 | launcher.ts:781-787 |

### 17.1 ADR-013 / ADR-003 裁决状态（2026-12-03）

> 下表为 §17 候选清单在 P2 修订时的采纳状态；未列出者保持"待 lead 分配"。

| 候选 | 决策 | 影响/验证 |
|---|---|---|
| BUG-LAUNCH-001 | ADR-003：setup 修正语义正式化（400/500/413/64KiB） | SETUP-003 双栏；P5 差异 #4；P3 Go 必须新增非法 JSON/超限/内部错误测试 |
| CLEANUP-LAUNCH-003 | ADR-013 采纳：progress.json 校验/降级重建 | GO-005；P5 差异 #5 |
| CLEANUP-LAUNCH-005 | ADR-013 采纳：阶段产物存在性校验 | GO-005；P5 差异 #5 |
| CLEANUP-LAUNCH-006 | 不修（1800ms 保持；Q-LAUNCH-05 已裁决保持） | P5 按 P1 时序对照 |
| CLEANUP-LAUNCH-007/008 | ADR-013 采纳：单实例锁 + /api/connect 形状校验 | GO-007；P5 差异 #3 |
| CLEANUP-LAUNCH-010 | ADR-013 采纳：UAC 命令参数化 | GO-005；P5 差异 #8 |
| CLEANUP-LAUNCH-011 | ADR-013 采纳：版本单一源（构建注入） | GO-011；P5 差异 #6 |
| CLEANUP-LAUNCH-014 | ADR-013 采纳：SIGTERM/SIGINT 优雅退出 + Windows Job Object | GO-008；P5 差异 #2 |
| CLEANUP-LAUNCH-016（日志流 error handler） | 保持 P1 行为（Go 写文件错误须记录并继续；不阻断流程） | P3 Go 单测；P5 写失败注入 |
| CLEANUP-LAUNCH-019（builder 就绪） | 保持 P1（Q-LAUNCH-10 待决策） | P5 观察 |
| 其余 CLEANUP-LAUNCH-002/004/009/012/013/015/017/018/020/021/022/023 | 保持现状（内部健壮性/文案/可观测性），P5 按 P1 行为对照；后续 P2/P6 另评 | 无阻塞 |

## 18. 追踪说明

- 每条 REQ 的 P1 验收测试与源码锚点见 **TRACEABILITY-LAUNCH.md**（含 P3 计划 Go 测试 ID `TBD-LAUNCH-*`）。
- P1-WP6 共有 8 个测试文件 / 138 个用例：platform 域 4 文件 / 108 例，launcher 域 4 文件 / 30 例。本文件覆盖 launcher 域 30 例 + platform 中与 launcher 行为交叉的部分（插件安装/controls/语音/打开外部程序）。
- **v0.2 增补**：§19 的 12 条 REQ-LAUNCH-GO-*（ADR-013 Go 契约）与 P1 legacy 74 条分开追踪；P1 legacy 映射见 TRACEABILITY-LAUNCH §1/§2，GO 映射见同文件 §2.2。
- 与相邻域的边界：
  - setup 页面（setup.html 脚本）属静态资产：本文件只约束其与服务端的交互契约；其 DOM/CSS 归 REQ-WEB。
  - `/api/connect`、`/connect` 页面由 server 提供：契约归 REQ-UIAPI；launcher 只做"2xx 即可"探测。
  - parser/generator 子进程参数是 launcher 的契约（MAP-006/007），工具内部行为归 REQ-PARSER / REQ-GEN。

---

## 19. Go 产品形态与 CLI/生命周期补充需求（ADR-013，v0.2 新增）

> 本节是 **P4 Go 目标契约**，与 §0.1–§18（P1 legacy）冲突时以本节为准；默认无参用户路径保持 P1 行为（ADR-013）。每条 GO REQ 的 P1 证据为"无直接映射/仅兼容基线"，P5 按本节与 §19.3 有意差异验收。REQ 计数：P1 legacy 74 条 + GO 12 条 = **86 条**（TRACEABILITY-LAUNCH.md 同步）。

### 19.1 产品形态（GO-001）

- **REQ-LAUNCH-GO-001** 单二进制与资产绑定
  - 行为：产品为**单二进制** `ats-co-driver`（+ 子命令），**无 Node runtime**、无 `--max-old-space-size`、无 `server.mjs`/`tools/*.mjs` 文件。web 静态资产、maplibre、generator resources 通过 `go:embed` 内嵌；Piper 与游戏插件保持外置。资产可用 `CODRIVER_WEB_DIR/CODRIVER_MAPLIBRE_DIR/CODRIVER_RESOURCES_DIR` 或对应 CLI 标志覆盖（供 P5 修复/未修复资产对照）。
  - 依据：ADR-013；cli-lifecycle.md §1.1/§2.2；ADR-010（web 资产原样提供）。
  - 验收：P5 生命周期/静态资产用例（默认内嵌 vs 覆盖目录 sha256 对照）；P3 不实现（形态属 P4）。
- **REQ-LAUNCH-GO-012** 启动入口兼容（launcher 视角）
  - 行为：用户启动入口（.app/快捷方式/launcher.sh/双击）仍以**无参数**启动 launcher 默认子命令；横幅/日志路径/窗口行为保持 P1（§0.1、HOME-002、CLI-002）。安装包/Info.plist/安装器布局归 REQ-BUILD（ADR-013），launcher 不感知。
  - 依据：ADR-013；cli-lifecycle.md §1.3/§5.4。
  - 验收：P5 启动入口用例（无参→横幅+setup 页）；安装器回归归 REQ-BUILD。

### 19.2 CLI / 进程契约（GO-002..GO-011）

- **REQ-LAUNCH-GO-002** 子命令与参数矩阵
  - 行为：`ats-co-driver`（无参）= launcher；显式子命令 = `launcher`、`server`、`tools parser`、`tools generator <cmd>`（12 子命令全量）、`version`、`help`；`--help/--version` 任意层级退出 0；未知子命令 → 用法写 stderr + 退出 1；launcher 下未知选项**忽略**（保持 P1 兼容），tools 下行为与 Node yargs 默认（未启用 strict）一致。
  - 依据：ADR-013；cli-lifecycle.md §2.1/§2.4。
  - 验收：P3 CLI 黑盒（argv/退出码/help 文本）；P5 启动契约用例（TBD-LAUNCH-GO-002a..e）。
- **REQ-LAUNCH-GO-003** 开发/测试标志
  - 行为：`--headless`、`--no-browser`、`--no-plugin`、`--home`、`--data-dir`、`--port`、`--game-docs`、`--program-dir`、`--web-dir`、`--maplibre-dir`、`--resources-dir`、`--piper-exe`、`--log-level`（server 另 `--plugin-ws`）。语义见 §13.2；**仅显式使用生效**，默认路径逐行为保持 P1。`--port 0` 仅 `CODRIVER_TEST_MODE=1` 允许，launcher 在 stdout 输出实际端口（建议 `setup: http://127.0.0.1:<port>/`）；server `--port 0` 在 ready 行输出实际端口。
  - 依据：ADR-013；cli-lifecycle.md §2.2/§3.5.3/§4.2。
  - 验收：P5 harness 启动契约（--port 0/--plugin-ws/--home/--web-dir）；P5 差异 #1。
- **REQ-LAUNCH-GO-004** 环境变量权威与优先级
  - 行为：§12 为跨域权威表；优先级 **CLI 标志 > CODRIVER_* 环境变量 > 默认值**；launcher 向 server 显式注入 7 个 P1 变量（覆盖继承值）；新增测试变量（`CODRIVER_TEST_MODE/PLUGIN_WS/DATA_DIR/LOG_LEVEL/RESOURCES_DIR/HEADLESS`）仅显式生效；`CODRIVER_NATIVE_DIR` 被 Go 接受但忽略（无 native addon）；非 loopback `CODRIVER_PLUGIN_WS` 未开 TEST_MODE → 启动失败退出 1。
  - 依据：ADR-013；cli-lifecycle.md §2.5/§4.3；P1 需求评审 P1-015/019。
  - 验收：P3 环境矩阵单测；P5 启动/隔离用例（TBD-LAUNCH-GO-004a..f）。
- **REQ-LAUNCH-GO-005** 子进程与交接
  - 行为：launcher 以**同一二进制** `server` 子命令启动 server（flags/env 见 SERVER-002 P4 栏），无 Node 内存参数；setup 关闭顺序/1800ms 保持 SERVER-001；stdout/stderr 管道 tee 到 server.log 与 launcher stdout；server 退出码按 SERVER-004 传播；地图工具改用 `tools parser`/`tools generator` 子命令（§11.4），进度行含 NN%；日志文件写失败（CLEANUP-016）须记录并继续，不阻断流程。
  - 依据：ADR-013；cli-lifecycle.md §2.3/§3.4/§5.1/§5.3。
  - 验收：P3 spawn argv/env 单测；P5 交接/退出码/日志 tee 用例。
- **REQ-LAUNCH-GO-006** 就绪契约
  - 行为：server 在 HTTP listen + 地图/图数据加载成功后向 stdout 打印一行含 **`ready: open <url>`**（至少 loopback URL，可附局域网 URL）；同时 `GET /api/meta` 200 为 P5 权威就绪判定；**不新增 `/health`**；ready 前失败 → 退出 1、不打印 ready；launcher 以 `/ready: open/` 检测并置 server=ok。P5 轮询 `/api/meta` 超时 30s（慢机 60s）。
  - 依据：ADR-013；cli-lifecycle.md §2.3/§3.5.2；REQ-UIAPI-001。
  - 验收：P5 生命周期用例（ready 行 + /api/meta 顺序）；P3 启动日志单测。
- **REQ-LAUNCH-GO-007** 单实例与已运行探测（有意差异）
  - 行为：launcher 在 `<HOME>/launcher.lock` 写 PID/port/version/启动时间；启动时校验 PID 存活且 `/api/connect` 响应形状匹配（JSON 含 `urls[]`/plugin 等）；活锁 → 打开 `/connect` 并退出 0；stale → 覆盖；`/api/connect` 校验替代裸 2xx（修复 CLEANUP-007）；锁+端口绑定使双启动竞争确定性（修复 CLEANUP-008）。端口被非本产品占用 → 按未运行继续，setup 页显示占用错误（P1 行为）。
  - 依据：ADR-013；cli-lifecycle.md §2.8；§19.3 #3。
  - 验收：P5 双启动/误判/端口占用用例；P3 锁文件单测（TBD-LAUNCH-GO-007a..e）。
- **REQ-LAUNCH-GO-008** 信号、生命周期与退出码
  - 行为：SIGINT/SIGTERM → launcher 停 server 子进程（SIGTERM→5s→Kill）、关闭 setup、退出 0（Windows Job Object 防孤儿）；server SIGTERM/SIGINT → graceful（HTTP/WS/插件连接/定时器停止、端口释放）≤5s 退出 0，超时 1；第二个信号立即退出 130（Unix）/1（Windows）；panic 在边界 recover → 日志 + 退出 1（不打印 ready）。退出码表见 §13.2（0/1/2/130；launcher=server 码 null→0；已运行 exit 0）。**P1 无信号处理为有意差异（§19.3 #2）。**
  - 依据：ADR-013；cli-lifecycle.md §2.6/§2.7；P1 需求评审 P1-018。
  - 验收：P5 生命周期用例（SIGTERM→0/端口释放/无孤儿）；P3 退出码单测（TBD-LAUNCH-GO-008a..g）。
- **REQ-LAUNCH-GO-009** 平台范围（launcher/server 视角）
  - 行为：P4/P5 保真范围 = **macOS + Windows**（ADR-001）；Linux 属 P6 必达，P4 Go 可构建 Linux 但**不作平台保真验收**；Linux 上不得静默复用 Windows 分支（平台服务选择显式，未支持 → 明确错误/降级 + 日志；REQ-PLAT RANGE-001/002）；P5 报告登记 Linux 为 pending-P6。
  - 依据：ADR-001/013；P1 需求评审 P2-029。
  - 验收：P6 CI（Linux launcher/server 冒烟）；P5 仅记录状态。
- **REQ-LAUNCH-GO-010** 日志级别与输出流
  - 行为：`CODRIVER_LOG_LEVEL`（debug/info/warn/error，默认 info）过滤 launcher/server/tools 日志；用户可见格式保持 P1（launcher 横幅/HH:MM:SS 行、server ready 行、tools 进度 NN%）；错误/警告写 stderr，普通日志 stdout（NFR-OBS-003；与 P1 全 stdout 的流向差异须在 P5 差异表登记 #10）。
  - 依据：ADR-013；cli-lifecycle.md §2.9；REQ-NFR-OBS-003。
  - 验收：P3 日志级别单测；P5 输出流对照（TBD-LAUNCH-GO-010a..c）。
- **REQ-LAUNCH-GO-011** 版本单一源
  - 行为：`version`/`--version`、setup status.version、报告 URL 前缀版本、安装器/Info.plist 使用**同一构建注入版本源**（`-ldflags`）；不得保留多处手写常量（修复 CLEANUP-011/双源）。
  - 依据：ADR-013；cli-lifecycle.md §7.4/§19.3 #6。
  - 验收：P5 版本一致性用例（二进制/页面/报告）；P3 构建注入单测（TBD-LAUNCH-GO-011a..c）。

### 19.3 P5 有意差异清单（ADR-013/003；P5 按修复后验收）

| # | 差异 | 原因 | P5 验证 |
|---|---|---|---|
| 1 | 新增开发/测试 CLI 标志与 CODRIVER_* 变量（默认无参行为不变） | P5/P3 可注入性 | P5 launcher/server 启动契约 |
| 2 | SIGINT/SIGTERM 优雅退出、Windows Job Object 子进程监督 | P1 无信号处理（孤儿/端口残留） | P5 生命周期（SIGTERM→0、端口释放、无孤儿） |
| 3 | 单实例锁 + /api/connect 响应形状校验 | 修复 CLEANUP-LAUNCH-007/008 | P5 双启动/误判/端口占用 |
| 4 | setup game-dir 非法 JSON → 400（含 500/413/64KiB） | 修复 BUG-LAUNCH-001（ADR-003） | P5 setup 错误矩阵（P1 挂起为缺陷基线证据） |
| 5 | progress.json 校验/阶段产物检查 | 修复 CLEANUP-LAUNCH-003/005 | P5（或 P3）地图续建/损坏 progress |
| 6 | 版本单一源（构建注入） | 修复 CLEANUP-LAUNCH-011 | P5 版本一致性 |
| 7 | 二进制/安装布局（无 node.exe；embed 资产） | Go 化必然 | P5 打包/启动；线上契约不变 |
| 8 | Windows UAC 命令参数化（避免字符串拼接） | 修复 CLEANUP-LAUNCH-010 | P5 插件安装失败/UAC argv 用例 |
| 9 | tools 调用前缀变化（`tools parser` vs `parser.mjs`） | 单二进制形态 | P5 tools CLI parity（参数/输出/退出码） |
| 10 | 日志流向（error/warn→stderr）与 `CODRIVER_LOG_LEVEL` | NFR-OBS-003；P1 全 stdout | P5 输出流对照（可登记为可接受差异） |

### 19.4 边界与待决策

- 安装器/Info.plist/防火墙/签名归 **REQ-BUILD**（P0-004 owner）；本文件只约束 launcher 可观察启动入口（GO-012）。
- generator 12 子命令全量实现（ADR-013 方案 A）；**禁止静默 not-implemented**（差异登记方可）。
- 日志流向（#10）与 `status.done`（Q-LAUNCH-02）为低风险待决项；P5 先在差异表登记，P6 再定。
- P5 harness 契约（TBD-P5-01/02）由 ADR-013 关闭：启动命令/--port 0/--plugin-ws/ready=/api/meta/SIGTERM 5s exit 0。
- Linux：P4/P5 不保真，P6 必达；实现不得静默 Windows 回退（REQ-PLAT §19 RANGE-001/002）。

### 19.5 追踪

- 本节 12 条 GO REQ 的 P1 证据 = 无直接映射（仅默认行为的兼容基线）；P3/P4/P5 验收列见 TRACEABILITY-LAUNCH.md §2.2。
- P1 legacy 74 条保持原编号与证据不变（§3–§17）。
