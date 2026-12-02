# REQ-PLAT — 平台差异层（platform.ts）需求规格

> 状态：**P2 修订版 v0.2（2026-12-03）** — 回写 ADR-001（平台支持矩阵/P6 Linux）、ADR-013（Go 成品/环境变量/生命周期）与 P2 需求评审 P1-015/016/019/029（env 总表、单实例、Linux 范围）。
> 作者：WP6 app-platform agent（P1 覆盖率 2/2 文件 100%，已由 lead 独立复验；P1 任务 card-7）。
> 适用范围：P3 clean-room Go 测试与 P4 Go 实现、P5 回归的"平台差异层"域：`src/packages/apps/codriver/platform.ts` 的全部导出函数，以及 launcher 通过它使用的平台能力。
> 依据基准：分支 **golang-rebuild**，HEAD `65ff95f`（2026-12-03）。所有"依据"的 `文件:行` 指该提交时刻源码；平台行为以 **macOS arm64 实测 + win32 mock 双跑** 得到（P1 测试同时跑 darwin/win32 两个模块实例）。
> 配套：**TRACEABILITY-PLAT.md**（REQ ↔ P1-WP6 测试 ↔ 源码 ↔ P3 Go 测试计划）；未决问题见 §17；缺陷/风险候选见 §18。**REQ 总数：70。**
> 相关域：REQ-LAUNCH（launcher 调用本层）、REQ-UIAPI（server 端语音/设置消费方）、REQ-WEB（设置页语音列表）。

---

## 0. 总体约定（所有 REQ 隐含遵守）

### 0.1 范围

本域只包含 **平台差异层**：用户目录、游戏目录发现、插件安装后处理、游戏进程检测、controls 文件发现与修补、打开浏览器/文件夹、PC 语音（Piper + 系统语音）。不包含：

- launcher 的启动流程/状态机/打图/下载（REQ-LAUNCH）；
- server 的 `/api/voices`、`/api/say` 等 HTTP 消费契约（REQ-UIAPI）；
- 插件 C++ 侧（REQ-PLUG）；
- web 设置页如何展示与选择语音（REQ-WEB）。

### 0.2 术语

| 术语 | 含义 |
|---|---|
| 平台 | 运行时 `process.platform`。本层只区分 **darwin（macOS）** 与 **非 darwin（等同 Windows 行为）**；Linux 目前落入非 darwin 分支（见 §18 的 CLEANUP-PLAT-001） |
| HOME（用户数据目录） | launcher 传给 server 的 `CODRIVER_HOME`；默认 macOS `~/Library/Application Support/ATS Co-Driver`、Windows `%LOCALAPPDATA%/ATS Co-Driver` |
| 游戏目录 | ATS 安装目录，判定标志为包含 `base_map.scs` 且具备原生可执行布局（macOS .app / Windows `bin/win_x64`） |
| game docs | 游戏自己的用户目录（`game.log.txt`、profiles、controls 文件所在）；与 HOME 不同 |
| ATS app id | Steam 应用号 `270880`（ATS） |
| Piper | 打包随应用分发的本地神经网络语音合成器；每个 model 是一个 `.onnx` 文件 |
| PcTts | 本层对外暴露的统一 PC 语音接口：`listVoices()` / `refreshVoices()` / `speak(text, urgent, prefs)` |
| 系统语音 | Windows 的 System.Speech 语音、macOS 的 `say` 语音；作为 Piper 不可用时的降级 |

### 0.3 平台检测与模块加载

- **REQ-PLAT-FLAG-001** 平台标志
  - 行为：模块加载时计算两个常量：`isMac = (process.platform === 'darwin')`、`isWindows = (process.platform === 'win32')`；导出且不可变。所有平台分支都只读这两个常量（同一进程内不会改变）。
  - 平台差异：Linux（`process.platform === 'linux'`）→ `isMac=false`、`isWindows=false`，即走"Windows 分支"。
  - 依据：platform.ts:26-27。
  - 验收：P1 `platform-darwin.test.ts › platform flags › reports macOS`、`platform-win32.test.ts › platform flags › reports Windows`；P3 TBD-PLAT-FLAG-001。
- **REQ-PLAT-FLAG-002** 原生语音标签
  - 行为：`nativeVoiceLabel()` 返回供 UI/日志使用的系统语音名称：macOS 返回固定字符串 `macOS voice`，非 macOS 返回 `Windows voice`（Linux 也返回 `Windows voice`）。
  - 依据：platform.ts:29-30。
  - 验收：P1 两个 platform flags 用例；P3 TBD-PLAT-FLAG-002。

### 0.4 日志注入约定

- 本层所有可失败的可选日志参数类型为 `Log = (...a: unknown[]) => void`，默认值为 **noop**（`() => undefined`）。调用方（launcher）总是传入自己的日志函数；默认 noop 时必须不产生任何副作用、不抛错。
- 依据：platform.ts:21-24。
- 验收：P1 `tts-mac.test.ts › logs non-Error say failures through the default noop log`、`platform-darwin.test.ts › runs silently (noop default log) when nothing is found`、`finalizePluginInstall logs a non-Error codesign failure through the default log`；P3 TBD-PLAT-LOG-001（并入各 REQ 的异常分支验证）。

### 0.5 平台范围（ADR-001 / ADR-013；v0.2 回写）

| 阶段 | 保真范围 | 说明 |
|---|---|---|
| **P4 Go 实现** | macOS（darwin）+ Windows（win32） | 平台差异层必须具备等价能力；Linux 可编译但不作平台保真验收 |
| **P5 回归** | macOS + Windows runner | Windows 真机/CI 为阻塞项（P5 平台/启动器回归计划）；Linux 不纳入 P5 门禁 |
| **P6** | **Linux 必达**（ADR-001） | 需补齐文档/浏览器/进程检测/插件 .so/语音等平台语义（Q-PLAT-01），P6 CI 验收 |
| **P4/P5 的 Linux 处理** | 显式未支持策略 | **不得静默复用 Windows 分支**：平台服务选择必须显式（darwin/windows/linux-unsupported）；未支持能力返回明确错误/降级并记录日志（RANGE-001/002）；P5 报告登记为 pending-P6 |

- P1 legacy 的 Linux 行为（全部落入非 darwin 分支、产生 Windows 命令/文案）仅是历史缺陷证据（CLEANUP-PLAT-001），**不是** P4 Go 目标；P4 修复该点属有意差异（P5 差异清单由 REQ-LAUNCH §19.3 #7 与本节共同登记）。
- 平台支持矩阵的权威是本节 + ADR-001；REQ-LAUNCH §14（launcher 视角）与 REQ-BUILD（产物）引用本节。



## 1. REQ-PLAT-DIR — 用户目录解析

所有目录函数都是 **纯计算 + 必要时读注册表/环境变量**，不创建目录、不校验存在性（创建由 launcher 负责）。

- **REQ-PLAT-DIR-001** `userDataDir()`：HOME 解析优先级
  - 行为（按顺序）：
    1. 若环境变量 `CODRIVER_HOME` 非空 → 原样返回该字符串（不做 `~` 展开、不转绝对路径、不 trim）。
    2. 否则若 `isMac` → `path.join(os.homedir(), 'Library', 'Application Support', 'ATS Co-Driver')`。
    3. 否则 → `path.join(LOCALAPPDATA ?? path.join(os.homedir(), 'AppData', 'Local'), 'ATS Co-Driver')`；环境变量 `LOCALAPPDATA` 为空字符串时按"未设置"处理（空字符串为 falsy）。
  - 触发：launcher 模块加载时调用一次，结果固定为该进程的 HOME。
  - 平台差异：见规则；Linux 走规则 3（读取 `LOCALAPPDATA`，通常未设置 → `<home>/AppData/Local/ATS Co-Driver`）。
  - 依据：platform.ts:36-50。
  - 验收：P1 `platform-darwin.test.ts › userDataDir prefers CODRIVER_HOME / falls back to Application Support`、`platform-win32.test.ts › userDataDir uses LOCALAPPDATA / falls back to the home folder when LOCALAPPDATA is unset`；P3 TBD-PLAT-DIR-001a..c。
- **REQ-PLAT-DIR-002** `documentsDir()`：Windows 真实"文档"目录
  - 行为：
    - 非 Windows → `path.join(os.homedir(), 'Documents')`（不查注册表）。
    - Windows → 同步执行 `execFileSync('reg', ['query', 'HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders', '/v', 'Personal'], {encoding:'utf8'})`；用正则取 `Personal\s+REG_\w+\s+(.+)` 的第 1 组，`trim()` 后把 `%VAR%` 形式的环境变量替换为 `process.env[VAR] ?? ''`（未知变量替换为空串）。匹配失败或 `reg` 抛错 → 回退 `<home>/Documents`。
  - 单位/格式：返回平台路径字符串；不做存在性校验。
  - 平台差异：仅 Windows 读注册表；OneDrive 重定向因此生效。
  - 依据：platform.ts:52-75。
  - 验收：P1 `platform-win32.test.ts › documentsDir asks the registry and expands environment variables / replaces unknown variables with an empty string / falls back when the registry line is missing / falls back when reg fails`、`platform-darwin.test.ts › documentsDir is ~/Documents`；P3 TBD-PLAT-DIR-002a..e。
- **REQ-PLAT-DIR-003** `defaultGameDocs()`：游戏用户目录默认值
  - 行为：macOS → `path.join(os.homedir(), 'Library', 'Application Support', 'American Truck Simulator')`；非 macOS → `path.join(documentsDir(), 'American Truck Simulator')`。
  - 触发：launcher 在未设置 `CODRIVER_GAME_DOCS` 时调用（REQ-LAUNCH-GAME-004）。
  - 依据：platform.ts:77-87。
  - 验收：P1 darwin/win32 的 `defaultGameDocs` 用例；P3 TBD-PLAT-DIR-003a..b。
- **REQ-PLAT-DIR-004** 目录分隔与路径语义
  - 行为：本层一律使用 `node:path` 拼接（宿主平台分隔符）；不规范化/不解析符号链接；不做 `~` 展开（与 parser CLI 不同）。输入中已存在的多余分隔符不处理。
  - 依据：platform.ts:18-19 及全文件路径构造；P1 测试以 `path.join` 断言。
  - 验收：P1 全部目录用例（隐含）；P3 TBD-PLAT-DIR-004（跨平台路径断言）。

## 2. REQ-PLAT-GAME — 游戏目录发现

- **REQ-PLAT-GAME-001** `isAtsDir(d?)`：目录判定
  - 行为：
    1. `d` 为空/undefined 或 `<d>/base_map.scs` 不存在 → `false`；
    2. 若 `isMac` → 还要求 `<d>/American Truck Simulator.app/Contents/MacOS/amtrucks` 存在；
    3. 否则（Windows/Linux）→ 还要求 `<d>/bin/win_x64` 存在（目录或文件均可，`existsSync` 语义）。
  - 说明：只做存在性检查，不判断可执行/版本。
  - 依据：platform.ts:91-105。
  - 验收：P1 `platform-darwin.test.ts › isAtsDir rejects missing and incomplete folders / accepts a full macOS game folder`、`platform-win32.test.ts › isAtsDir accepts a folder with base_map.scs and bin/win_x64 / rejects a folder without bin/win_x64 / rejects undefined`；P3 TBD-PLAT-GAME-001a..e。
- **REQ-PLAT-GAME-002** `steamGameDirGuesses()`：已知 Steam 安装位置（macOS）
  - 行为：macOS 返回单元素数组 `[path.join(os.homedir(), 'Library', 'Application Support', 'Steam', 'steamapps', 'common', 'American Truck Simulator')]`；元素每次调用重新计算（受 `os.homedir()` 当前值影响）。
  - 依据：platform.ts:107-120。
  - 验收：P1 `platform-darwin.test.ts › steamGameDirGuesses is the macOS Steam library folder`；P3 TBD-PLAT-GAME-002a。
- **REQ-PLAT-GAME-003** `steamGameDirGuesses()`：已知 Steam 安装位置（Windows）
  - 行为：非 macOS 返回固定两项（字符串字面量，反斜杠分隔，不依赖 `path`）：
    1. `C:\Program Files (x86)\Steam\steamapps\common\American Truck Simulator`
    2. `C:\Program Files\Steam\steamapps\common\American Truck Simulator`
  - 平台差异：Linux 同样返回这两个 Windows 路径（历史行为，见 CLEANUP-PLAT-001）。
  - 依据：platform.ts:121-124。
  - 验收：P1 `platform-win32.test.ts › steamGameDirGuesses lists the two default Steam locations`；P3 TBD-PLAT-GAME-003a。
- **REQ-PLAT-GAME-004** `findGameDir(savedDir?, log?)`：发现顺序与返回值
  - 行为（顺序固定，短路返回）：
    1. 若 `isAtsDir(savedDir)` → 返回 `savedDir`（原样，不规范化）。
    2. 动态 `import('steam-locate')` 并调用 `findSteamAppSync('270880')`；若返回对象 `isInstalled === true` 且 `isAtsDir(app.installDir)` → 返回 `app.installDir`（原样）。
    3. 遍历 `steamGameDirGuesses()`，返回第一个 `isAtsDir(guess)` 为真的猜测路径。
    4. 都不满足 → 返回 `null`（由 setup 页让玩家手选，REQ-LAUNCH-GAME-003）。
  - 错误/降级：第 2 步的 `steam-locate` 动态导入或调用抛错 → 调用 `log('steam lookup:', e instanceof Error ? e.message : e)` 后继续第 3 步（不致命）；`isInstalled` 非 true 或 `installDir` 无效 → 静默继续第 3 步。
  - 异步：返回 `Promise<string | null>`；除第 2 步动态导入外无 I/O。
  - 依据：platform.ts:127-146。
  - 验收：P1 `findGameDir` 共 10 个用例（darwin 6 / win32 4）：saved 命中、Steam 命中、Steam 未安装、Steam 抛 Error/非 Error 日志、mac 猜测命中、win 猜测命中、全失败 null、默认 noop 日志、`isInstalled=true` 但 `installDir` 无效；P3 TBD-PLAT-GAME-004a..h。
- **REQ-PLAT-GAME-005** Steam 查询契约（`steam-locate`）
  - 行为：调用形如 `findSteamAppSync(ATS_APP_ID)`，返回对象至少含 `{ isInstalled: boolean, installDir?: string }`；本层不校验 `installDir` 是否字符串（非字符串则 `isAtsDir` 视作无效）。
  - 失败模式：模块缺失/解析错误/内部异常 → 进入日志降级（见 GAME-004）。
  - 依据：platform.ts:32,137-143；P1 以 `vi.mock('steam-locate')` 验证。
  - 验收：P1 `findGameDir (darwin)/(win32)` 组；P3 TBD-PLAT-GAME-005。
- **REQ-PLAT-GAME-006** 保存目录语义
  - 行为：`savedDir` 来自 launcher 的 `launcher.json.gameDir`（REQ-LAUNCH-GAME-001）；本层不校验保存值类型，非字符串/空值按 `isAtsDir` 规则返回 false 后继续发现流程。
  - 依据：platform.ts:136；launcher.ts:108-114,741。
  - 验收：P1 `findGameDir returns the saved folder when valid`、`findGameDir returns a valid saved folder（win32）`；P3 TBD-PLAT-GAME-006。
- **REQ-PLAT-GAME-007** Steam 库发现规格（第三方依赖 steam-locate 1.0.6 的等价行为；Go 版必须自实现）
  - 背景：`findGameDir` 的 Steam 分支调用 `steam-locate` 的 `findSteamAppSync(270880)`。该依赖是 MIT 第三方 npm 包（不在产品源码可达范围，但 Go 成品没有 Node/npm，必须重写等价逻辑）。本条记录其输入输出与算法行为，作为 P3/P4 的 clean-room 规格。
  - **Arc A：Steam 安装根目录** `findSteamPathSync()`
    - Windows：先同步执行 `reg query "HKCU\Software\Valve\Steam" /v SteamPath 2>nul || reg query "HKLM\Software\Valve\Steam" /v InstallPath 2>nul`（`windowsHide:true, timeout:5000, encoding:'utf8'`）；正则 `(?:SteamPath|InstallPath)\s+REG_SZ\s+(.+)` 取路径，trim + normalize 后要求目录存在且其下 `steam.exe` 存在 → 使用；否则依次尝试 `C:\Program Files (x86)\Steam`、`C:\Program Files\Steam`、`<LOCALAPPDATA>/Steam`、`<APPDATA>/Steam`（各自要求 `steam.exe` 存在）；全失败 → 抛 `SteamNotFoundError`。
    - macOS：仅检查 `<home>/Library/Application Support/Steam` 是否存在；不存在 → 抛 `SteamNotFoundError`。
    - Linux：按顺序检查（首个存在即用）：`~/.var/app/com.valvesoftware.Steam/.local/share/Steam`、`~/.var/app/com.valvesoftware.Steam/.steam/steam`、`~/.var/app/com.valvesoftware.Steam/.steam/root`、`~/.local/share/Steam`、`~/.steam/steam`、`~/.steam/root`、`~/.steam/debian-installation`、`<SNAP_USER_DATA 或 ~/snap>/steam/common/.local/share/Steam`、`.../steam/common/.steam/steam`、`.../steam/common/.steam/root`（去重）；全失败 → 抛 `SteamNotFoundError`。
  - **Arc B：库目录列表** `getLibraryFoldersSync(steamPath)`
    1. `<steamPath>/steamapps` 存在 → 加入（normalize）。
    2. 若 `<steamPath>/steamapps/libraryfolders.vdf` 存在：读 UTF-8；全局正则 `/"path"\s*"([^"]+)"/g`；每个捕获路径还原转义反斜杠后 `path.join(<path>, 'steamapps')` 再 normalize；存在且未加入 → 追加。
    3. 任何读取/解析异常 → 仅返回已收集列表（不抛错）。
  - **Arc C：应用 manifest** `findSteamAppInLibrariesSync(appId, libraryFolders)`
    - 遍历库目录（顺序即 Arc B 顺序），找第一个存在的 `<lib>/appmanifest_<appId>.acf`：
      - 读 UTF-8，正则取 `"name"\s*"([^"]+)"`、`"installdir"\s*"([^"]+)"`、`"SizeOnDisk"\s*"([^"]+)"`、`"LastUpdated"\s*"([^"]+)"`；
      - `installDir = installdir ? path.join(<lib>, 'common', installdir) : undefined`；
      - `isInstalled = installDir ? existsSync(installDir) : false`；
      - 返回 `{ appId:'270880', name?, installDir: isInstalled ? installDir : undefined, sizeOnDisk?: number, isInstalled, lastUpdated?: Date(epoch 秒) }`；
    - 所有库都没有该 manifest → 抛 `SteamAppNotFoundError`（此时 `findGameDir` 的 catch 触发 `steam lookup: ...` 日志并继续猜测路径）。
  - **Arc D：聚合入口** `findSteamAppSync(appId)`：A → B → C；A 抛 `SteamNotFoundError` 原样抛出；其他异常包装为 `SteamAppNotFoundError`。
  - 本层只消费 `{ isInstalled, installDir }`；`name/sizeOnDisk/lastUpdated` 不使用。
  - 平台差异：Arc A 三分支；Arc B/C 共用。
  - 依据：src/node_modules/steam-locate/dist/{steam-path,steam-libraries,steam-apps,steam-locate-api,errors}.js（MIT，依赖版本 1.0.6）；平台调用点 platform.ts:138-143。
  - 验收：P1 `findGameDir` 组以 `vi.mock('steam-locate')` 覆盖**接口契约**（isInstalled/installDir 组合、抛错降级）；Steam 解析算法本身无 P1 测试（第三方依赖不在 coverage scope，mock 是正确边界）→ P3 TBD-PLAT-GAME-007a..g 必须新增（Go 版对 A/B/C 三段单测：注册表解析、VDF 解析、ACF 解析、manifest 缺失、目录不存在、Linux 候选顺序、steam.exe 校验）。

## 3. REQ-PLAT-PLUG — 插件安装路径与 macOS 后处理

- **REQ-PLAT-PLUG-001** `pluginArtifactName()`
  - 行为：`isWindows` → `ats_codriver.dll`；否则 → `ats_codriver.dylib`（macOS 与 Linux 都是 dylib）。
  - 依据：platform.ts:150-152。
  - 验收：P1 darwin `uses the .app bundle plugins folder and dylib name`、win32 `uses bin/win_x64/plugins and the dll name`；P3 TBD-PLAT-PLUG-001a..b。
- **REQ-PLAT-PLUG-002** `pluginInstallDir(gameDir)`
  - 行为：macOS → `path.join(gameDir, 'American Truck Simulator.app', 'Contents', 'MacOS', 'plugins')`；否则 → `path.join(gameDir, 'bin', 'win_x64', 'plugins')`。
  - 依据：platform.ts:154-165。
  - 验收：P1 同上两条；P3 TBD-PLAT-PLUG-002a..b。
- **REQ-PLAT-PLUG-003** `pluginInstallPath(gameDir)`
  - 行为：`path.join(pluginInstallDir(gameDir), pluginArtifactName())`，即安装后目标文件完整路径。
  - 依据：platform.ts:167-169。
  - 验收：P1 同上；P3 TBD-PLAT-PLUG-003。
- **REQ-PLAT-PLUG-004** `finalizePluginInstall(dst, log?)`：macOS 隔离属性与临时签名
  - 行为：
    - 非 macOS → 立即返回，不执行任何命令（Windows 无需处理）。
    - macOS → 依次同步执行（`execFileSync`，`{stdio:'pipe'}`）：
      1. `xattr -d com.apple.quarantine <dst>`；抛错（属性不存在等）→ **静默忽略**。
      2. `codesign -f -s - <dst>`（ad-hoc 签名）；抛错 → `log('codesign failed:', e instanceof Error ? e.message : e)`，不抛出。
  - 错误语义：本函数 **永不抛错**（best-effort）；失败只影响游戏是否加载插件。
  - 依据：platform.ts:171-190。
  - 验收：P1 darwin 4 例（成功/无 quarantine/签名失败 Error/签名失败非 Error+默认 noop）、win32 `finalizePluginInstall does nothing on Windows`；P3 TBD-PLAT-PLUG-004a..e。
- **REQ-PLAT-PLUG-005** `pluginListNewline()`
  - 行为：Windows → 两字符 CR LF（JS 字面量 `'\r\n'`）；否则 → 单字符 LF（`'\n'`）。供 launcher 写 `plugin-paths.txt`（REQ-LAUNCH-PLUGIN-005）。
  - 依据：platform.ts:192-195。
  - 验收：P1 插件路径用例中的换行断言（darwin LF / win32 CRLF）；P3 TBD-PLAT-PLUG-005a..b。
- **REQ-PLAT-PLUG-006** 安装目录创建语义（由 launcher 执行、本层只提供路径）
  - 行为：本层不创建目录；launcher 在写入插件前调用 `fs.mkdirSync(pluginInstallDir, {recursive:true})`（REQ-LAUNCH-PLUGIN-002）。
  - 依据：platform.ts:154-169（只返回路径）；launcher.ts:239。
  - 验收：P1 插件安装用例（REQ-LAUNCH 侧）；P3 TBD-PLAT-PLUG-006（路径契约）。

## 4. REQ-PLAT-PROC — 游戏运行检测

- **REQ-PLAT-PROC-001** `gameRunning()`
  - 行为：判断 ATS 进程是否运行（用于"游戏运行时不要改写 profile/controls 文件、插件被占用时给提示"）：
    - macOS：同步执行 `pgrep -x amtrucks`（`{stdio:'pipe'}`）；退出码 0 → `true`；任何抛错（未找到进程=退出码 1）→ `false`。
    - 非 macOS：同步执行 `tasklist /FI "IMAGENAME eq amtrucks.exe" /NH`（`{encoding:'utf8'}`）；输出匹配 `/amtrucks\.exe/i` → `true`，否则 `false`；任何抛错 → `false`。
  - 错误语义：吞掉所有错误，绝不抛出；不区分"命令不存在"和"未运行"。
  - 平台差异：Linux 走 Windows 分支（调用 `tasklist`，通常失败 → false）。
  - 依据：platform.ts:197-214。
  - 验收：P1 darwin 2 例、win32 3 例（命中/未命中/命令失败）；P3 TBD-PLAT-PROC-001a..e。

## 5. REQ-PLAT-CTRL — controls 文件发现与 dashboard 按钮修补

### 5.1 发现

- **REQ-PLAT-CTRL-001** `controlsFiles(gameDocs)`：扫描规则
  - 行为：在两类目录中查找 controls 文件：
    - 目录集合与顺序：`['profiles','steam_profiles']`（依次）。
    - 文件名集合：macOS `['controls.sii','controls_osx.sii']`（每目录内先 controls.sii 后 controls_osx.sii）；非 macOS 仅 `['controls.sii']`。
    - 对每个目录：`fs.readdirSync(<gameDocs>/<dir>)` 的**每个条目**（不筛选文件类型/隐藏项）作为 profile 子目录名；再对每个文件名检查 `existsSync(<gameDocs>/<dir>/<entry>/<name>)`，存在则按发现顺序加入结果数组。
    - 目录不存在或读取失败 → `catch` 忽略该目录（不抛错、不记录日志）。
  - 返回：拼接路径数组（顺序 = 目录顺序 × readdir 返回顺序 × 文件名顺序）；不排序、不去重。
  - 依据：platform.ts:216-237。
  - 验收：P1 darwin `finds controls.sii and controls_osx.sii in local and Steam profiles`、`returns an empty list when the game docs folder has no profile folders`、win32 `only patches controls.sii`；P3 TBD-PLAT-CTRL-001a..d。

### 5.2 修补（源码位于 launcher.ts，归属本域行为）

> 注：算法实现于 `launcher.ts:174-210`（`enableButtonsInProfiles`），本 REQ 记录其**外部可观察行为**；调用点见 REQ-LAUNCH-PLUGIN-008。

- **REQ-PLAT-CTRL-002** 修补前置与返回
  - 行为：给定 `gameDocs`：
    1. `files = controlsFiles(gameDocs)`；若为空 → 返回 `{fixed:0, profiles:0, skipped:''}`（不调用 `gameRunning()`）。
    2. 若 `gameRunning()` 为真 → 返回 `{fixed:0, profiles:files.length, skipped:'game running'}`，**不改任何文件**（游戏退出时会重写 profile，必须避免冲突）。
    3. 否则逐个文件修补，返回 `{fixed:<总替换数>, profiles:<实际被改写文件数>, skipped:''}`。
  - 依据：launcher.ts:174-183,207-210。
  - 验收：P1 `launcher-plugin.test.ts › keeps an up-to-date plugin and warns that the game is running`（skipped 分支）、`warns when the plugin file is busy because the game is running`（空文件列表提前返回）；P3 TBD-PLAT-CTRL-002a..c。
- **REQ-PLAT-CTRL-003** 文件格式门槛
  - 行为：读取文件为 UTF-8 文本；若文本不以 `SiiNunit` 开头（`text.startsWith('SiiNunit')`）→ 跳过该文件（不备份、不写回）。用于避免改动非纯文本保存格式。
  - 依据：launcher.ts:186-187。
  - 验收：P1 `launcher-plugin.test.ts › copies the plugin and enables the dashboard buttons in every profile`（notSii 文件未变）；P3 TBD-PLAT-CTRL-003。
- **REQ-PLAT-CTRL-004** 需要修补的行与替换算法
  - 行为：对文本执行全局正则替换（SII 属性行：双引号 + mix + 空格 + 名字 + 空格 + 反引号 + 表达式 + 反引号 + 双引号）：
~~~
/("mix ([w.]+) `)([^`]*)(`")/g
~~~
    - 捕获组：1 = `"mix <name> ``（前缀：双引号、mix、名字、空格、一个反引号），2 = `<name>`（`[w.]+`），3 = `<expr>`（两个反引号之间不含反引号的文本），4 = ``"`（一个反引号 + 双引号后缀）。
    - 若 `name` 不在 53 个 mix 白名单内 → 保持原样。
    - 若 `expr` 已包含子串 `semantical.<name>?` → 保持原样（已修补过）。
    - 否则替换为：前缀 +（若 `expr.trim()` 非空则 `expr + ' | '`，否则空）+ `'semantical.' + name + '?0'` + 后缀。
      - `expr` 去空白后为空 → 直接写 `semantical.<name>?0`（不留 `|`）。
      - `expr` 非空 → 保留原表达式 + `' | '` + 语义绑定；**原表达式的首尾空白保留在输出中**。
  - 计数：每次替换 `n++`。
  - 依据：launcher.ts:189-200。
  - 验收：P1 `copies the plugin and enables...` 覆盖 plain / 已有 semantical / 非白名单 / 空 expr 四种；P3 TBD-PLAT-CTRL-004a..d。
- **REQ-PLAT-CTRL-005** 53 个 mix 白名单（精确集合，顺序无关）
  - 行为：仅以下 53 个名字参与修补（其余 mix 名一律不动）：
    `engine, engineelect, ignitionon, ignitionoff, ignitionstrt, light, lighton, lightoff, lightpark, hblight, lblinker, rblinker, flasher4way, wipers, wipersback, wipers0, wipers1, wipers2, wipers3, wipers4, cruiectrl, cruiectrlinc, cruiectrldec, cruiectrlres, parkingbrake, handbrake, horn, airhorn, beacon, cabinlight, parking_cams, infotainment, navmap, cam1, cam2, cam3, cam4, cam5, cam6, camcycle, radiotoggle, radionext, radioprev, screenshot, lwinopen, lwinclose, rwinopen, rwinclose, quickpark, showmirrors, activate, radioup, radiodown`
  - 依据：launcher.ts:115-173（数组；P1 实测长度 53）；与 REQ-PLUG 的 input mix 集合一致（交叉校验项）。
  - 验收：P1 修补用例对 53 集合的抽样（engine/lighton/wipers/cruiectrl 命中，custom 不命中）；P3 TBD-PLAT-CTRL-005（全量逐一断言）。
- **REQ-PLAT-CTRL-006** 备份与写回
  - 行为：当某文件替换数 `n > 0` 时：
    1. 备份路径 = `<file> + '.codriver-backup'`；仅当备份**不存在**时执行 `fs.copyFileSync(file, bak)`（玩家原始文件只保留一次，后续修补不覆盖备份）。
    2. `fs.writeFileSync(file, 替换后的全文)`。
    3. `fixed += n`、`profiles += 1`。
    4. 记录日志 `controls: enabled <n> dashboard buttons in <file>`（经 launcher 的 log，含时间戳前缀）。
    - `n === 0` → 不备份、不写、不计数。
  - 依据：launcher.ts:201-208。
  - 验收：P1 `copies the plugin and enables...`（备份创建 + 既有备份不覆盖 + n=0 文件不变）；P3 TBD-PLAT-CTRL-006a..d。
- **REQ-PLAT-CTRL-007** 错误语义
  - 行为：单文件读取/写入/备份抛错会向上抛出（本函数不 catch）；launcher 在主流程中用 `try/catch` 包裹并记日志 `controls check failed: <e>`（REQ-LAUNCH-PLUGIN-009）。
  - 依据：launcher.ts:761-771。
  - 验收：P1 `launcher-plugin.test.ts › logs a broken controls check instead of failing the start`；P3 TBD-PLAT-CTRL-007。

## 6. REQ-PLAT-OPEN — 打开浏览器与文件夹

- **REQ-PLAT-OPEN-001** `openBrowser(url)`
  - 行为：
    1. 若环境变量 `CODRIVER_NO_BROWSER` 为真值（非空字符串）→ 立即返回，不启动任何进程（测试/无头环境用）。
    2. macOS → `spawn('open', [url], {stdio:'ignore', detached:true}).unref()`。
    3. 非 macOS → `spawn('cmd.exe', ['/c', 'start', '', url], {windowsHide:true, detached:true, stdio:'ignore'}).unref()`（注意第 3 个参数是空标题字符串，第 4 个才是 URL）。
  - 错误语义：`spawn` 同步抛错 → 吞掉（不记录、不抛出）；返回 `void`，不等待进程结束、不检查退出码。
  - 副作用：进程 detached + unref → 启动器退出后浏览器进程存活；stdio 全 ignore。
  - 平台差异：Linux 走 Windows 分支（启动 `cmd.exe`，通常失败但被吞掉 → 无浏览器；见 CLEANUP-PLAT-001）。
  - 依据：platform.ts:239-257。
  - 验收：P1 darwin 3 例（open 调用参数+unref / 环境变量禁用 / spawn 抛错吞掉）、win32 3 例（cmd start 参数 / 环境变量禁用 / 抛错吞掉）；P3 TBD-PLAT-OPEN-001a..f。
- **REQ-PLAT-OPEN-002** `openFolder(dir)`
  - 行为：macOS → `spawn('open', [dir], {stdio:'ignore', detached:true}).unref()`；非 macOS → `spawn('explorer.exe', [dir], {detached:true, stdio:'ignore'}).unref()`。
  - 错误语义：同 OPEN-001；**没有**环境变量开关（`CODRIVER_NO_BROWSER` 不影响 openFolder）。
  - 依据：platform.ts:259-270。
  - 验收：P1 darwin 2 例、win32 2 例；P3 TBD-PLAT-OPEN-002a..d。
- **REQ-PLAT-OPEN-003** 启动语义汇总
  - 行为：两个函数都 **同步返回**、不等待子进程；不重试；不验证目录存在。调用方（launcher）即使失败也继续流程。
  - 依据：platform.ts:239-270；launcher.ts:733-738,657。
  - 验收：P1 上述用例（隐含）；P3 TBD-PLAT-OPEN-003。

## 7. REQ-PLAT-PIPER-EXE — Piper 可执行文件与语音资源位置

- **REQ-PLAT-PIPER-EXE-001** `piperExePath(programDir)`
  - 行为：若环境变量 `CODRIVER_PIPER_EXE` 非空 → 原样返回（可为相对路径，不校验存在/可执行）；否则返回 `path.join(programDir, 'piper', isMac ? 'piper' : 'piper.exe')`。
  - 说明：是否真正存在由 Piper 引擎的 `models()` 判断（不存在 → 无 Piper 语音，走系统语音降级）。
  - 依据：platform.ts:272-278。
  - 验收：P1 darwin/win32 各 2 例（env 覆盖 / 默认名）；P3 TBD-PLAT-PIPER-EXE-001a..d。
- **REQ-PLAT-PIPER-EXE-002** 语音资源位置
  - 行为：Piper 语音模型目录 = `path.join(home, 'voice')`（由 createPcTts 传入的 home = HOME）；临时输出目录 = `path.join(os.tmpdir(), 'ats-codriver-voice')`（每次 createPcTts 调用创建、固定名字、跨进程共享）。系统语音不占用这些目录。
  - 依据：platform.ts:770-773。
  - 验收：P1 TTS 用例以 `os.tmpdir` spy 断言 outDir 创建；P3 TBD-PLAT-PIPER-EXE-002。

## 8. REQ-PLAT-VOICE — 语音接口、语音选择与参数映射

- **REQ-PLAT-VOICE-001** `VoicePrefs` 设置契约
  - 行为：`{ pcVoice: string; rate: number; volume: number }`：
    - `pcVoice`：空字符串 `''` = "最佳可用"（首选第一个 Piper 模型，无则系统默认）；以精确前缀 `Piper: `（含一个空格）开头的字符串 = 指定 Piper 模型名（前缀后为 `.onnx` 去扩展名的 model 名）；其他非空字符串 = 系统语音名。
    - `rate`：整数语义，范围 −10..+10（0 = 正常；+10 ≈ 语速 1.7×；mac system say 下映射为 10..310 wpm）。本层不做范围校验。
    - `volume`：0..100 百分比（0 = 静音，100 = 原始）。本层各自 clamp（见 VOICE-006）。
  - 依据：platform.ts:280-287（接口），及 createMacTts/createWindowsTts 的消费点。
  - 验收：P1 所有 TTS speak 用例（rate/volume/voice 组合）；P3 TBD-PLAT-VOICE-001a..d。
- **REQ-PLAT-VOICE-002** `PcTts` 接口
  - 行为：对象含三个方法：
    - `listVoices(): string[]` — 返回当前可选语音列表（见 VOICE-003），每次调用重新计算 Piper 部分与当前系统语音快照。
    - `refreshVoices(): void` — 重新读取系统语音列表；同步（macOS）或异步发命令（Windows），无返回值/无完成通知。
    - `speak(text: string, urgent: boolean, prefs: VoicePrefs): void` — 异步播放，不等待、不抛错；`urgent=true` 表示"立即打断当前语音"（导航转向指令优先）。
  - 依据：platform.ts:289-296。
  - 验收：P1 tts-mac/tts-win 全部用例；P3 TBD-PLAT-VOICE-002a..c。
- **REQ-PLAT-VOICE-003** `listVoices()` 顺序与内容
  - 行为：返回数组 = `['Piper: ' + model, ...]`（顺序 = `fs.readdirSync(voiceDir)` 中 `.onnx` 文件顺序，名称去掉 `.onnx`）**在前**，系统语音列表 **在后**：
    - macOS：`say -v ?` 解析出的语音名（去重、保持出现顺序）。
    - Windows：最近一次 PowerShell 输出的语音名（`'|'` 分隔后的非空项，保持输出顺序）。
  - 说明：不排序、不跨来源去重（同名 Piper/系统语音各出现一次，前置 `Piper: ` 可区分）。
  - 依据：platform.ts:316-327,549-552,753。
  - 验收：P1 `tts-mac › lists Piper models first, then the parsed system voices`、`tts-win › spawns PowerShell and lists the installed system voices after the Piper voices`、无可用源时列表只含另一来源的用例；P3 TBD-PLAT-VOICE-003a..d。
- **REQ-PLAT-VOICE-004** 语音选择算法（两平台一致）
  - 行为：`choice(pcVoice)`：
    1. 若 `pcVoice.startsWith('Piper: ')` 且 `models().includes(pcVoice.slice(7))` → 选 Piper 模型 `pcVoice.slice(7)`（精确匹配，区分大小写）。
    2. 否则若 `pcVoice !== ''` 且不以 `'Piper: '` 开头 → 选系统语音 `pcVoice`（不校验该语音是否在列表中，交给 say/PowerShell 处理）。
    3. 否则（`''` 或未知 `Piper: ` 名）→ 若存在 Piper 模型则选 **第一个**；否则 `{}`（无语音：Windows 发送无 `voice` 字段的默认语音请求；macOS 用 `say` 默认语音）。
  - 边界：`'Piper:'`（无空格）、`'piper: x'`（小写）、`' Piper: x'` 都按系统语音名（第 2 条）。
  - 依据：platform.ts:537-547（win）、742-751（mac）。
  - 验收：P1 覆盖 Piper 命中/未知 Piper 名回退首个模型/系统语音/空字符串四类（tts-mac 与 tts-win）；P3 TBD-PLAT-VOICE-004a..e。
- **REQ-PLAT-VOICE-005** `rate` → Piper `length_scale` 映射
  - 行为：`piperLengthScale(rate) = Math.round((1 - rate * 0.04) * 100) / 100`，即保留 2 位小数；作为字符串传给 piper `--length_scale`。关键值：rate −10 → 1.4、−5 → 1.2、0 → 1、5 → 0.8、10 → 0.6。
  - 语义：length_scale 越小语速越快（0.6 ≈ 比正常快 1.67×）。
  - 依据：platform.ts:298-300,395-399,455。
  - 验收：P1 `tts-mac › spawns piper...`（rate 0 → `'1'`）、`reuses the piper process while model and rate stay the same`（rate 10 → `'0.6'`，rate 5 → 0.8）、`handles wavs with extra chunks...`（rate 5 → 0.8）；P3 TBD-PLAT-VOICE-005a..e（全关键值）。
- **REQ-PLAT-VOICE-006** `volume` 映射（平台差异）
  - 行为：
    - Piper（两平台）：wav 采样缩放系数 `k = max(0, min(1.5, volume / 100))` → 0..150%；`k === 1` 时不改写文件；否则原地缩放并写回（PIPE-010）。
    - macOS 系统语音：`afplay -v <v>`，`v = (max(0, min(100, volume)) / 100).toFixed(2)`（两字符串小数位，如 `'1.00'`、`'0.00'`、`'0.50'`）。
    - Windows 系统语音：JSON 中 `volume` 原值传 PowerShell（脚本内 `[int]$m.volume`）；**TS 侧不 clamp**（>100 或 <0 的行为由 System.Speech 决定，通常被其自身截断）。
  - 依据：platform.ts:419-430（piper）、651-655（mac afplay）、554-565（win JSON）。
  - 验收：P1 `clamps out-of-range volumes and wav samples`（200→1.5×、−20→0×）、`leaves the wav untouched at 100 % volume`、`uses the selected system voice, clamps volume and retries a missing voice`（150→1.00、−20→0.00）；P3 TBD-PLAT-VOICE-006a..f。
- **REQ-PLAT-VOICE-007** `rate` → 系统语音语速映射
  - 行为：
    - macOS：`rateWpm = Math.round(160 + rate * 15)`，作为 `say -r <rateWpm>`（rate −10 → 10、0 → 160、10 → 310 wpm）。
    - Windows：`rate` 原值放进 JSON，PowerShell 设置 `$s.Rate = [int]$m.rate`（System.Speech 的 −10..10 语义，0 正常）。
  - 依据：platform.ts:633-635（mac）、485-486（PowerShell 脚本）。
  - 验收：P1 `uses the selected system voice, clamps volume and retries a missing voice`（rate −10 → `'10'` 位置参数）、`reports an empty say stderr...`（rate 5 → 235 隐含）；P3 TBD-PLAT-VOICE-007a..d。
- **REQ-PLAT-VOICE-008** `refreshVoices()` 语义
  - 行为：macOS → 同步重新执行 `say -v ?` 并替换列表（见 MAC-001/002）；Windows → 向常驻 PowerShell 写 `{cmd:'voices'}`，列表在后续 stdout 数据到达时更新（异步、无完成通知）。
  - 依据：platform.ts:698-711,552-553,519。
  - 验收：P1 `tts-mac › refreshVoices picks up voices installed later`、`tts-win › refreshVoices asks PowerShell again`；P3 TBD-PLAT-VOICE-008a..b。

## 9. REQ-PLAT-PIPE — Piper 引擎（两平台共用）

> 该引擎是 createMacTts / createWindowsTts 内部共用实现（未导出）；外部可观察行为 = 进程、文件、播放副作用。

- **REQ-PLAT-PIPE-001** 引擎构造
  - 行为：`createPiperEngine({exe, voiceDir, outDir, play, log})`：启动时 `fs.mkdirSync(outDir, {recursive:true})`（已存在不报错）；不启动 piper 进程（懒启动，首次 speak 时）。
  - 依据：platform.ts:302-315。
  - 验收：P1 TTS 用例（outDir 创建、首次 speak 才 spawn piper）；P3 TBD-PLAT-PIPE-001。
- **REQ-PLAT-PIPE-002** `models()`
  - 行为：若 `fs.existsSync(exe)` 为假 → `[]`；否则 `fs.readdirSync(voiceDir)`，取 `f.endsWith('.onnx')` 的项，名字去掉末尾 `.onnx`；任何异常（目录不存在/不可读）→ `[]`。不排序、不缓存（每次调用重新读目录）。
  - 依据：platform.ts:316-327。
  - 验收：P1 `has no Piper models when the piper executable is missing`、`has no Piper models when the voice folder cannot be read`、`tts-win › has no Piper voices when the executable is missing`；P3 TBD-PLAT-PIPE-002a..d。
- **REQ-PLAT-PIPE-003** 进程复用与替换
  - 行为：需要 Piper 合成时：
    1. 若当前进程存在、`model` 相同、`lengthScale` 相同且 `proc.exitCode == null` → 复用（不 spawn）。
    2. 否则若存在旧进程 → `proc.kill()`（不等待退出、不检查结果）。
    3. spawn 新进程并记录为当前进程。
  - 说明：模型或语速变化 → 新进程；进程已退出（exitCode 非 null）→ 新进程。
  - 依据：platform.ts:328-389。
  - 验收：P1 `reuses the piper process while model and rate stay the same`、`replaces a piper process that has already exited`；P3 TBD-PLAT-PIPE-003a..c。
- **REQ-PLAT-PIPE-004** spawn 契约
  - 行为：`spawn(exe, ['--model', path.join(voiceDir, model + '.onnx'), '--output_dir', outDir, '--length_scale', String(lengthScale), '--quiet'], {stdio:['pipe','pipe','ignore'], windowsHide:true, cwd:path.dirname(exe)})`；stderr 丢弃；stdin/stdout 管道。
  - 依据：platform.ts:343-359。
  - 验收：P1 `spawns piper, plays the wav through afplay and scales the volume`（完整参数与选项断言）、`reuses...`（--length_scale 值）；P3 TBD-PLAT-PIPE-004a..b。
- **REQ-PLAT-PIPE-005** stdout 行协议
  - 行为：把 stdout 数据块按 UTF-8 解码追加到缓冲区；对缓冲区中每个 `'\\n'`：取该行 `trim()`，若以 `.wav` 结尾 → 用该路径 resolve **最早等待中的**合成请求（FIFO），否则忽略该行；未以换行结束的残段保留到下一个数据块。若某行到达时没有等待者 → 静默丢弃。
  - 依据：platform.ts:367-376。
  - 验收：P1 `parses wav paths split across stdout chunks`、`drops a wav path that arrives with no waiting caller`、`drops a wav when piper resolves with an empty path`；P3 TBD-PLAT-PIPE-005a..d。
- **REQ-PLAT-PIPE-006** 合成请求（synth）
  - 行为：向 piper stdin 写入 `text.replace(/\\s+/g, ' ') + '\\n'`（所有空白折叠为单个空格，保留文本内容）；请求 promise 在对应 wav 路径到达时 resolve。stdin 不可用（未打开/已关闭）→ 不写入，请求保持 pending 直到进程 error/exit 处理（PIPE-007），无超时。
  - 依据：platform.ts:390-400。
  - 验收：P1 `spawns piper...`（空白折叠断言 `'hello there\\n'`）、`works when piper has no stdin and no stdout streams`；P3 TBD-PLAT-PIPE-006a..c。
- **REQ-PLAT-PIPE-007** 进程失败/退出时的等待者清空
  - 行为：进程 `error` 或 `exit` 时：对当前挂起的全部合成请求以空字符串 `''` resolve（= 丢弃，speak 侧见 PIPE-012），并清空等待队列；若该进程仍是"当前进程"则置空（下次 speak 重新 spawn）。`error` 事件额外记录 `log('piper:', e.message)`；`stdin` 的 `error` 事件被忽略。
  - 依据：platform.ts:377-386。
  - 验收：P1 `survives piper stdin errors and process failures`、`ignores an error from a piper process that was already replaced`；P3 TBD-PLAT-PIPE-007a..c。
- **REQ-PLAT-PIPE-008** wav 解析（wavPrepare）
  - 行为：`fs.readFileSync(file)` 整个文件后按 RIFF 块遍历：
    - 从 offset 12 开始；当 `off + 8 <= buf.length`：读 4 字节 ASCII `id`、offset+4 处 uint32LE `len`；
    - `id === 'fmt '` → `byteRate = buf.readUInt32LE(off + 16)`（块内 +16，绝对 = off+16）；
    - `id === 'data'` → `dataAt = off + 8`、`dataLen = min(len, buf.length - dataAt)`（声明长度大于实际时截断），break；
    - 其他块 → `off += 8 + len` 继续。
    - 未找到 data 块（`dataAt < 0`）→ 时长返回 0，文件不改写，仍触发播放回调。
  - 依据：platform.ts:401-419。
  - 验收：P1 `handles wavs with extra chunks and with no data chunk`（含 LIST 额外块、无 data 块）、其余音量用例（标准 wav）；P3 TBD-PLAT-PIPE-008a..c。
- **REQ-PLAT-PIPE-009** 音量缩放（原地写回）
  - 行为：`k = max(0, min(1.5, volumePct / 100))`；`k !== 1` 时对 data 区间每个 16-bit 小端样本（步长 2 字节，起点 dataAt，终点 dataAt+dataLen）执行 `writeInt16LE(clamp(round(sample * k), -32768, 32767), i)` 并 `fs.writeFileSync(file, buf)`；`k === 1` 时不写文件。返回时长（毫秒）`(dataLen / byteRate) * 1000`（浮点）。
  - 依据：platform.ts:419-430。
  - 验收：P1 `scales the volume`（50 → 样本减半）、`clamps out-of-range volumes and wav samples`（200 → 1.5× 且 ±32768 截断；−20 → 0）、`leaves the wav untouched at 100 % volume`；P3 TBD-PLAT-PIPE-009a..e。
- **REQ-PLAT-PIPE-010** 播放队列与定时器
  - 行为：`playWav(file, volume)`：
    1. `ms = wavPrepare(file, volume)` → 调用 `play(file)`（平台播放回调，见 MAC-007 / WIN-009）。
    2. `playingUntil = Date.now() + ms`。
    3. 清除上一个队列推进定时器；设置定时器 `ms + 250` ms 后：从 `playQueue` 头部取一个文件 → 若存在则用 **同一 volume** 递归 `playWav`；队列空则什么都不做。
    4. 设置定时器 `ms + 15000` ms 后 `fs.rm(file, {force:true})`（错误忽略）。
  - 依据：platform.ts:431-445。
  - 验收：P1 `queues a second wav while one is playing and plays it later`（1s wav 后 1.3s 推进）、`handles wavs with extra chunks and with no data chunk`（0ms 队列）；P3 TBD-PLAT-PIPE-010a..c。
- **REQ-PLAT-PIPE-011** speak 的 gen/urgent 语义
  - 行为：`g = urgent ? ++gen : gen`（urgent 使全局代号 +1）；合成完成（promise resolve）后：
    1. 路径为空 → 丢弃（进程失败/被取消）。
    2. `g !== gen` → 丢弃（在其合成期间有更新的 urgent 消息 → 旧的被取代）。
    3. `urgent` → 清空 `playQueue`，立即 `playWav`。
    4. 非 urgent 且 `Date.now() < playingUntil` → 追加到队列尾（FIFO）。
    5. 否则立即播放。
  - 依据：platform.ts:447-465。
  - 验收：P1 `urgent speech clears the queue and cuts in`、`drops a superseded non-urgent message when an urgent one arrives first`、`drops a wav when piper resolves with an empty path`、`queues a second wav...`；P3 TBD-PLAT-PIPE-011a..e。
- **REQ-PLAT-PIPE-012** 无阻塞/无错误传播
  - 行为：`speak` 返回 `void`；所有失败（piper 崩溃、wav 读取失败抛错发生在 promise then 内 → 该次播放丢失）不向调用方传播；不会抛出同步异常。
  - 依据：platform.ts:447-465（无 catch，但错误在 promise 链内不会回到调用方）。
  - 验收：P1 失败注入用例（进程 error/exit、坏 wav 无 data、播放 spawn 失败）；P3 TBD-PLAT-PIPE-012。

## 10. REQ-PLAT-WIN — Windows 系统语音（PowerShell / System.Speech）

- **REQ-PLAT-WIN-001** 引擎构造与常驻进程
  - 行为：`createWindowsTts({piperExe, voiceDir, outDir, log})` 创建时：
    1. 创建 Piper 引擎，`play` 回调 = `pcSend({cmd:'play', file})`；
    2. **立即**调用 `pcTtsProc()` 启动 PowerShell 并发送 `{cmd:'voices'}`（目的是尽快拿到系统语音列表）。
  - 依据：platform.ts:493-541。
  - 验收：P1 `spawns PowerShell and lists...`（创建即 spawn + 首条命令断言）、`speaks with a selected Piper model and plays the wav through PowerShell`；P3 TBD-PLAT-WIN-001a..b。
- **REQ-PLAT-WIN-002** PowerShell spawn 契约
  - 行为：`spawn('powershell.exe', ['-NoProfile', '-NonInteractive', '-Command', PC_TTS_SCRIPT], {stdio:['pipe','pipe','ignore'], windowsHide:true})`；stderr 丢弃；stdout 用于语音列表；stdin 写 JSON 行。
  - 依据：platform.ts:501-507。
  - 验收：P1 `spawns PowerShell...`（完整参数/选项）；P3 TBD-PLAT-WIN-002。
- **REQ-PLAT-WIN-003** 常驻脚本协议（PC_TTS_SCRIPT，逐行 JSON）
  - 行为：脚本逐行读取 stdin，每行 `ConvertFrom-Json` 后按 `cmd` 分派；单行异常被脚本内 `try/catch` 吞掉，不退出循环。命令：
    | 输入 JSON | 行为 | 输出（stdout） |
    |---|---|---|
    | `{"cmd":"voices"}` | 枚举已安装语音 | 语音名用竖线字符连接成一行（无语音则空行/无输出） |
    | `{"cmd":"play","file":"<path>"}` | 取消 System.Speech 朗读 + SoundPlayer 停止 → 设置 SoundLocation=file → Load → Play（播放 Piper 生成的 wav） | 无 |
    | `{"cmd":"stop"}` | 取消朗读 + 停止播放 | 无 |
    | `{text, urgent?, rate?, volume?, voice?}` | 可选 `SelectVoice(voice)`（失败忽略）→ `Rate=[int]rate`、`Volume=[int]volume` → `urgent` 时取消当前朗读与播放 → `SpeakAsync(text)` | 无 |
  - 脚本正文（规范化，行长按原实现）：
~~~
Add-Type -AssemblyName System.Speech
$s = New-Object System.Speech.Synthesis.SpeechSynthesizer
$sp = New-Object System.Media.SoundPlayer
[Console]::InputEncoding = [Text.Encoding]::UTF8
while (($line = [Console]::In.ReadLine()) -ne $null) {
  try {
    $m = $line | ConvertFrom-Json
    if ($m.cmd -eq 'voices') { ($s.GetInstalledVoices() | ForEach-Object { $_.VoiceInfo.Name }) -join '|' | Write-Output; continue }
    if ($m.cmd -eq 'play') { $s.SpeakAsyncCancelAll(); $sp.Stop(); $sp.SoundLocation = [string]$m.file; $sp.Load(); $sp.Play(); continue }
    if ($m.cmd -eq 'stop') { $s.SpeakAsyncCancelAll(); $sp.Stop(); continue }
    if ($m.voice) { try { $s.SelectVoice($m.voice) } catch {} }
    $s.Rate = [int]$m.rate; $s.Volume = [int]$m.volume
    if ($m.urgent) { $s.SpeakAsyncCancelAll(); $sp.Stop() }
    [void]$s.SpeakAsync([string]$m.text)
  } catch {}
}
~~~
  - 说明：PowerShell 进程是单例、长生命周期；`urgent` 语义 = 取消当前朗读与 SoundPlayer 播放；普通消息排队在 System.Speech 内部（`SpeakAsync` 异步队列）。
  - 依据：platform.ts:468-491。
  - 验收：P1 以 FakeChild 验证 TS 侧发送的 JSON 行（voices/play/文本），PowerShell 脚本本身在 mac 上不可执行（P6/CI 覆盖，见 §18 的 CLEANUP-PLAT-002）；P3 TBD-PLAT-WIN-003（Go 版需以解析器/进程桩验证同一协议）。
- **REQ-PLAT-WIN-004** 语音列表解析
  - 行为：任意 stdout 数据块 → `d.toString('utf8').trim()`；结果非空 → `windowsVoices = 结果.split('|').filter(Boolean)`（**整块替换**先前列表）；为空（仅空白）→ 忽略。无行缓冲/无跨块拼接。
  - 已知限制：若语音列表很大被拆成多个 stdout 块，第二块只含部分名字会把列表截断（见 CLEANUP-PLAT-003）。
  - 依据：platform.ts:508-511。
  - 验收：P1 `spawns PowerShell and lists...`（正常 split + 空白块忽略）；P3 TBD-PLAT-WIN-004a..c。
- **REQ-PLAT-WIN-005** 进程生命周期
  - 行为：
    - 复用：`pcTts && pcTts.exitCode == null` → 复用。
    - `error` 事件 → `log('powershell voice:', e.message)`，清空引用；`exit` → 清空引用。
    - 发送命令 `pcSend(m)`：`pcTtsProc()`（必要时新 spawn）后写 `JSON.stringify(m) + '\\n'`；整个发送过程包在 `try/catch` 中，任何异常（spawn 同步抛错、stdin 写失败）被吞掉。
    - 特殊：创建时第一次 `pcTtsProc()` **不在** try/catch 内 → spawn 同步抛错会从 createPcTts 传播（见 CLEANUP-PLAT-011）。
  - 依据：platform.ts:499-528,536。
  - 验收：P1 `reuses one PowerShell process for several messages`、`logs a PowerShell failure, drops the process and starts a fresh one`、`restarts PowerShell after it exits`、`swallows a PowerShell that cannot be spawned any more`、`works with a PowerShell process that has no stdin/stdout`；P3 TBD-PLAT-WIN-005a..e。
- **REQ-PLAT-WIN-006** speak 分派与 JSON 字段
  - 行为：`speak(text, urgent, prefs)`：按 VOICE-004 选择；
    - 选中 Piper → 交给 Piper 引擎（PIPE-011），参数 `model, rate, volume`；
    - 否则发送 `{text, urgent, rate, volume, voice}`；`voice` 为 undefined（无系统语音名）时 JSON.stringify **省略该键**。
  - 依据：platform.ts:554-565。
  - 验收：P1 `speaks with a system voice through PowerShell`、`sends an urgent system-voice message marked urgent`、`falls back to the default voice (no explicit voice) when the choice is empty`（无 voice 键）、`uses the first Piper voice...`（Piper 分派）；P3 TBD-PLAT-WIN-006a..d。
- **REQ-PLAT-WIN-007** listVoices / refreshVoices
  - 行为：`listVoices()` = `piper.models().map(m => 'Piper: ' + m)` 后接 `windowsVoices`；`refreshVoices()` = `pcSend({cmd:'voices'})`。
  - 依据：platform.ts:548-553。
  - 验收：P1 `refreshVoices asks PowerShell again`、`spawns PowerShell and lists...`；P3 TBD-PLAT-WIN-007a..b。
- **REQ-PLAT-WIN-008** 播放 Piper wav
  - 行为：Piper 引擎的 `play` 回调 → `pcSend({cmd:'play', file})`（音量已由 Piper 引擎写入 wav，见 PIPE-009）；urgent 时 PowerShell 侧先取消当前朗读/播放再播放新 wav。
  - 依据：platform.ts:529-535。
  - 验收：P1 `speaks with a selected Piper model and plays the wav through PowerShell`；P3 TBD-PLAT-WIN-008。

## 11. REQ-PLAT-MAC — macOS 系统语音（say + afplay）

- **REQ-PLAT-MAC-001** 语音列表初始化与刷新
  - 行为：创建 Mac TTS 时**同步**执行 `execFileSync('say', ['-v', '?'], {encoding:'utf8', maxBuffer:4*1024*1024, stdio:['ignore','pipe','ignore']})`，解析 stdout 得系统语音名列表（MAC-002）；`refreshVoices()` 重复同一过程并整体替换列表。任何异常（say 不存在/超时/输出过大）→ `log('voice list:', e instanceof Error ? e.message : e)`，保留上一次成功的列表（首次失败则为空）。
  - 说明：创建时同步执行（注释称约 30ms），保证第一次 `/api/voices` 就返回完整列表。
  - 依据：platform.ts:698-711。
  - 验收：P1 `lists Piper models first...`、`refreshVoices picks up voices installed later`、`logs a failed say -v ?...`、`logs non-Error say failures through the default noop log`；P3 TBD-PLAT-MAC-001a..d。
- **REQ-PLAT-MAC-002** `parseSayVoices(out)` 解析算法
  - 行为：
    1. 按 `/\\r?\\n/` 分行；
    2. 每行先去掉注释：`line.replace(/\\s*#.*$/, '')`（第一个 `#` 及其后全部内容，含其前空白）；
    3. 用正则 `/^(.*?)\\s+([a-z]{2,3}[_-][A-Za-z]{2,4})\\s*$/` 匹配：组 1 = 语音名（非贪婪，允许空格/括号，如 `Grandma (English (US))`），组 2 = locale（2–3 个小写字母 + `_` 或 `-` + 2–4 个字母）；
    4. 组 1 `trim()` 后非空且未出现过 → 追加（**按名字去重，保留首次出现顺序**）；不匹配的行忽略。
  - 输入样例（`say -v ?` 输出风格）：
~~~
Samantha            en_US    # Hello! My name is Samantha.
Grandma (English (US)) en_US # Hi, I am Grandma.
this line has no locale
~~~
  - 依据：platform.ts:569-587。
  - 验收：P1 `lists Piper models first, then the parsed system voices`（注释剥离、长名、重复去重、无法匹配行忽略、空行）；P3 TBD-PLAT-MAC-002a..f。
- **REQ-PLAT-MAC-003** `say` 合成与重试
  - 行为：`utter(text, prefs, myGen)`：
    1. 输出文件 = `path.join(outDir, 'say-' + process.pid + '-' + seq++ + '.aiff')`（进程内单调递增序号，每次合成新文件）。
    2. `rate = Math.round(160 + prefs.rate * 15)`（wpm）。
    3. `voice = prefs.pcVoice && !prefs.pcVoice.startsWith('Piper: ') ? prefs.pcVoice : ''`。
    4. 执行 `say [-v <voice>] -r <rate> -o <file> -- <text>`（有 voice 才有 `-v <voice>`；`--` 固定存在，防止 text 以 `-` 开头被当作参数）。
    5. 若退出码非 0 且 voice 非空：`log('voice:', stderr.trim().slice(0, 200) || 'say failed')`，然后用 **不带 -v** 的同一命令重试一次（选中的系统语音可能已被删除）。
    6. 仅当 `myGen === gen`（未被更新的 urgent 取代）且最终退出码为 0 → 执行 `afplay -v <音量> <file>`（MAC-007 播放器；音量见 VOICE-006）。
    7. 无论结果都 `fs.rm(file, {force:true}, () => undefined)`（异步删除，错误忽略）。
  - 依据：platform.ts:629-657。
  - 验收：P1 `speaks with say and plays the recorded aiff through afplay`、`uses the selected system voice, clamps volume and retries a missing voice`（含 -v 与重试参数）、`reports an empty say stderr as "say failed"`、`truncates a long say error to 200 characters`；P3 TBD-PLAT-MAC-003a..g。
- **REQ-PLAT-MAC-004** 子进程执行助手 `run(cmd, args)`
  - 行为：`spawn(cmd, args, {stdio:['ignore','ignore','pipe']})`；返回 `Promise<{code:number, stderr:string}>`：
    - `stderr` 数据块按 `String(d)` 累加；
    - `exit` → `code = code ?? -1`；
    - `error` 事件 → `code = -1, stderr += String(error)`；
    - `spawn` **同步抛错** → 直接 resolve `{code:-1, stderr:String(e)}`；
    - 记录当前子进程指针（用于 urgent kill），子进程结束时清空（仅当仍指向它）。
  - 依据：platform.ts:601-627。
  - 验收：P1 `handles a say process that cannot start or errors`（spawn 抛错）、`handles a say process that emits error and one that exits with null`；P3 TBD-PLAT-MAC-004a..d。
- **REQ-PLAT-MAC-005** 串行队列 `pump`
  - 行为：队列元素 `{text, prefs}`；`speak` 入队后调用 `pump()`：若已 busy 立即返回；busy 期间按 FIFO 逐条 `await utter(...)`，队列空后清除 busy。播放严格串行（一次只有一个 say/afplay）。
  - 依据：platform.ts:659-670。
  - 验收：P1 `an urgent message kills the say process and skips the stale playback`（并发入队）、`uses the selected system voice...`（队列处理完）；P3 TBD-PLAT-MAC-005a..b。
- **REQ-PLAT-MAC-006** urgent 抢占
  - 行为：`speak(text, urgent, prefs)` 中若 `urgent`：`gen++`、清空队列、`current?.kill('SIGKILL')`（当前 say 子进程；kill 抛错忽略）；然后入队并 pump。被抢占的旧 utterance 在 MAC-003 第 6 步因 `myGen !== gen` 不播放。
  - 依据：platform.ts:672-684。
  - 验收：P1 `an urgent message kills the say process and skips the stale playback`、`tolerates a say process that is already gone when interrupted`；P3 TBD-PLAT-MAC-006a..c。
- **REQ-PLAT-MAC-007** afplay 播放器
  - 行为：Piper 引擎的 `play` 回调：
    1. 若已有播放进程 → `player.kill('SIGKILL')`（抛错忽略）；
    2. `spawn('afplay', [file], {stdio:'ignore'})`；记录为当前播放进程；
    3. 进程 `exit` 或 `error` → 若仍指向它则置空；
    4. `spawn` 抛错 → 忽略（无音频但不崩溃）。
  - 说明：一次只播一个 wav；新 wav（urgent 或队列推进）会打断当前播放（与 Windows SoundPlayer Stop 语义对齐）。
  - 依据：platform.ts:714-739。
  - 验收：P1 `stops the previous afplay when a new file starts`、`tolerates an afplay process that already finished`、`clears the player on afplay exit and error`、`ignores an afplay spawn failure`、`clears the current afplay player when it errors`；P3 TBD-PLAT-MAC-007a..e。
- **REQ-PLAT-MAC-008** macOS 语音选择
  - 行为：同 VOICE-004，但"系统语音"返回键名为 `native`：选中后调用 `sayQueue.speak(text, urgent, {...prefs, pcVoice: c.native ?? ''})`（即把实际语音名作为 pcVoice 传给 MAC-003）。
  - 依据：platform.ts:741-760。
  - 验收：P1 `picks the first Piper voice for "best available"`、`uses the selected system voice...`、`speaks with say...`；P3 TBD-PLAT-MAC-008a..c。

## 12. REQ-PLAT-FACTORY — 统一创建入口

- **REQ-PLAT-FACTORY-001** `createPcTts({programDir, home, log?})`
  - 行为：`log = opts.log ?? noop`；`exe = piperExePath(programDir)`；`voiceDir = path.join(home, 'voice')`；`outDir = path.join(os.tmpdir(), 'ats-codriver-voice')`；`fs.mkdirSync(outDir, {recursive:true})`；`isMac ? createMacTts(...) : createWindowsTts(...)`；返回 `PcTts`。
  - 副作用时机：macOS 创建时同步执行一次 `say -v ?`（MAC-001）；Windows 创建时立即 spawn PowerShell（WIN-001）。
  - 依据：platform.ts:763-777。
  - 验收：P1 tts-mac/tts-win 的构造用例（outDir 创建、say/PowerShell 创建即调用）、默认 noop 日志用例；P3 TBD-PLAT-FACTORY-001a..c。
- **REQ-PLAT-FACTORY-002** 生命周期与清理
  - 行为：无显式 `dispose/close` API；piper/PowerShell/say 子进程随宿主进程退出由 OS 回收；临时 wav 由 PIPE-010 的 15s 定时器删除，say aiff 在每次合成后删除。调用方（server）负责进程级生命周期。
  - 依据：platform.ts:302-466,593-687,763-777。
  - 验收：P1 定时器/清理用例（`handles wavs...`、`drops a wav...` 隐含）；P3 TBD-PLAT-FACTORY-002。

## 13. 常量与默认值汇总（规范性）

| 常量 | 值 | 依据 |
|---|---|---|
| ATS Steam app id | `270880` | platform.ts:32 |
| 插件产物名 | macOS/Linux `ats_codriver.dylib`；Windows `ats_codriver.dll` | platform.ts:150-152 |
| 插件 Windows 安装目录 | `<gameDir>/bin/win_x64/plugins` | platform.ts:164 |
| 插件 macOS 安装目录 | `<gameDir>/American Truck Simulator.app/Contents/MacOS/plugins` | platform.ts:157-163 |
| macOS quarantine 命令 | `xattr -d com.apple.quarantine <dst>` | platform.ts:179 |
| macOS 签名命令 | `codesign -f -s - <dst>` | platform.ts:186 |
| Windows 进程名 | `amtrucks.exe` | platform.ts:206-208 |
| macOS 进程名 | `amtrucks`（pgrep -x） | platform.ts:203 |
| controls 目录 | `profiles`、`steam_profiles` | platform.ts:224 |
| controls 文件名 | macOS `controls.sii`、`controls_osx.sii`；其他 `controls.sii` | platform.ts:222 |
| controls 备份后缀 | `.codriver-backup` | launcher.ts:202 |
| mix 白名单大小 | 53 | launcher.ts:115-173 |
| HOME 子目录 | `map/`、`logs/`、`voice/`、`launcher.json`、`plugin-paths.txt` | launcher.ts:42-46,215 |
| Piper 临时目录 | `<os.tmpdir()>/ats-codriver-voice` | platform.ts:772 |
| Piper 模型扩展名 | `.onnx`（列表时去扩展名） | platform.ts:321-323 |
| Piper length_scale | `round((1 - rate*0.04)*100)/100` | platform.ts:299-300 |
| Piper 播放队列推进延迟 | 时长 + 250 ms | platform.ts:443 |
| Piper wav 清理延迟 | 时长 + 15000 ms | platform.ts:444 |
| 音量缩放上限 | 1.5（150%） | platform.ts:420 |
| 16-bit 样本范围 | −32768..32767 | platform.ts:424 |
| say 输出文件 | `say-<pid>-<seq>.aiff` | platform.ts:630-633 |
| say 语速 | `round(160 + rate*15)` wpm | platform.ts:634 |
| say 语音列表 maxBuffer | 4 MiB | platform.ts:703 |
| say 错误日志截断 | 200 字符 | platform.ts:649 |
| afplay 音量格式 | 两位小数（`toFixed(2)`） | platform.ts:654 |
| PowerShell 参数 | `-NoProfile -NonInteractive -Command` | platform.ts:504 |
| Windows 语音列表分隔符 | 竖线字符（U+007C） | platform.ts:510 / 脚本 |
| 原生语音标签 | `macOS voice` / `Windows voice` | platform.ts:29-30 |
| 环境变量覆盖 | `CODRIVER_HOME` / `CODRIVER_NO_BROWSER` / `CODRIVER_PIPER_EXE` | platform.ts:38,243,276 |

## 14. 错误与降级矩阵

| 场景 | 触发 | 可观察行为 | 日志 |
|---|---|---|---|
| steam-locate 不可用 | 动态 import/调用抛错 | 继续猜测路径；最终可能 null | `steam lookup: <msg>` |
| reg 查询失败（Windows） | 命令不存在/无权限 | documentsDir 回退 `~/Documents` | 无 |
| pgrep/tasklist 失败 | 进程不存在/命令缺失 | `gameRunning() → false` | 无 |
| xattr 失败 | 无 quarantine 属性 | 继续签名 | 无 |
| codesign 失败 | 权限/签名问题 | 插件已复制但不签名；函数不抛 | `codesign failed: <msg>` |
| say 列表失败 | say 缺失/输出异常 | 系统语音列表为空（Piper 仍可用） | `voice list: <msg>` |
| say 合成失败 | 语音名失效/其他 | 若指定了语音 → 去 voice 重试一次；仍失败则该条语音静默丢弃 | `voice: <stderr 前 200 字符 或 "say failed">` |
| afplay 启动失败 | 播放器缺失 | 静默（无音频） | 无 |
| Piper 可执行缺失 | exe 不存在 | 无 Piper 模型 → 全部走系统语音 | 无 |
| Piper 模型目录不可读 | readdir 抛错 | 无 Piper 模型 | 无 |
| Piper 进程崩溃/退出 | error/exit 事件 | 挂起请求以空路径丢弃（消息不播） | `piper: <msg>`（仅 error） |
| Piper stdout 无等待者 | 迟到路径 | 静默丢弃 | 无 |
| wav 无 data 块 | 非法/特殊 wav | 时长 0，仍调用播放 | 无 |
| PowerShell 启动失败（后续） | spawn 同步抛错 | pcSend 吞掉，无系统语音 | 无 |
| PowerShell 进程失败 | error 事件 | 清空进程引用，下次重新启动 | `powershell voice: <msg>` |
| 浏览器/文件夹启动失败 | spawn 抛错 | 静默（URL 也写在日志里） | 无 |
| 环境变量禁用浏览器 | `CODRIVER_NO_BROWSER` | openBrowser 不动作 | 无 |

## 15. 环境变量契约（本域读取 + 跨域权威引用）

### 15.1 本域读取的变量（platform 层）

| 变量 | 读取方 | 语义 | 空值行为 | P1/P4 |
|---|---|---|---|---|
| `CODRIVER_HOME` | userDataDir | 覆盖 HOME；原样使用 | 视为未设置 | P1 原样 / P4 同 |
| `CODRIVER_NO_BROWSER` | openBrowser | 任意非空字符串禁用打开浏览器 | 视为允许 | P1 原样 / P4 同 |
| `CODRIVER_PIPER_EXE` | piperExePath | 覆盖 bundled piper 路径 | 视为未设置 | P1 原样 / P4 同 |
| `CODRIVER_NATIVE_DIR` | （P1 parser native；P4 无 native addon） | P1 原生 addon 目录 | 视为未设置 | P1；**P4 接受并忽略** |
| `LOCALAPPDATA`（Windows） | userDataDir | Windows 本地应用数据根 | 回退 `~/AppData/Local` | P1/P4 同 |
| `USERPROFILE` 等（Windows） | documentsDir | 注册表值中的 `%VAR%` 展开 | 展开为空串 | P1/P4 同 |
| `HOME`（POSIX） | os.homedir 间接 | 用户主目录 | 由 OS 决定 | P1/P4 同 |
| `XDG_DATA_HOME` / `XDG_DOCUMENTS_DIR`（Linux） | P6 计划 | Linux 平台目录策略（待 Q-PLAT-01 定稿） | 未实现（P6） | P6 |

### 15.2 跨域/全局环境变量

- **权威表**：launcher/server/tools 的完整环境变量表（含 `CODRIVER_PORT/PROGRAM_DIR/WEB_DIR/MAPLIBRE_DIR/GAME_DOCS/NO_PLUGIN/PLUGIN_WS/TEST_MODE/DATA_DIR/LOG_LEVEL/RESOURCES_DIR/HEADLESS`）见 **REQ-LAUNCH §12（跨域权威表）与 §19 GO-004**；本节只列平台层直接读取项，不重复定义语义。
- 优先级：**CLI 标志 > CODRIVER_* 环境变量 > 默认值**（GO-004）；新增测试变量仅显式生效，默认用户路径不变。
- 平台相关新增变量：`CODRIVER_TEST_MODE`（测试覆盖门槛，影响非 loopback plugin-ws/--port 0，属 launcher/server 域）、`CODRIVER_LOG_LEVEL`（全组件，含平台日志注入）、`CODRIVER_RESOURCES_DIR`（tools）。

## 16. 跨域数据契约（供接口文档/Go 侧引用）

- **VoicePrefs 设置形状**（server settings 的 `voice` 子对象；消费方 REQ-UIAPI/REQ-WEB）：
~~~json
{ "pcVoice": "", "rate": 0, "volume": 100 }
~~~
- **PcTts 接口签名**（TS，语言中立映射见 05-interfaces）：
~~~ts
interface PcTts {
  listVoices(): string[];
  refreshVoices(): void;
  speak(text: string, urgent: boolean, prefs: VoicePrefs): void;
}
~~~
- **Piper stdout 行协议**：每行一个合成完成的 `.wav` 绝对路径（可能夹杂其他输出行，仅 `.wav` 结尾行被消费）。
- **PowerShell JSON 行协议**：见 WIN-003 表格（stdin 逐行 JSON；stdout 仅 `voices` 命令有输出）。
- **say 列表行协议**：见 MAC-002（`-v ?` 输出格式）。
- **临时文件**：Piper wav 在 `<tmp>/ats-codriver-voice`（由 piper 生成，本层只读/缩放/删除）；say aiff 在 outDir，名字 `say-<pid>-<seq>.aiff`。
- **退出码语义**：本层不向外暴露子进程退出码（内部用于决策）；无 CLI 退出码。

## 17. 未决问题（需 lead/用户/P2 评审决策）

| # | 问题 | 现状 | 建议 |
|---|---|---|---|
| Q-PLAT-01 | Linux 平台的正式语义（浏览器/文件夹/文档/进程检测/Steam 猜测/插件扩展名） | **已裁决（ADR-001/013）**：P4/P5 保真仅 macOS+Windows；Linux 属 P6 必达；P4 Go 必须显式未支持策略（不得静默 Windows 回退，RANGE-001/002） | P6 补 Linux 实现与 CI 验收；P5 记录 pending-P6 |
| Q-PLAT-02 | Windows PowerShell 语音列表跨块截断是否必须修复 | 已知缺陷（CLEANUP-PLAT-003） | Go 版按行缓冲修复，并在行为对照中登记差异；或保持 bug-for-bug |
| Q-PLAT-03 | `say -v ?` 在新 macOS/本地化环境的格式稳定性 | 正则假设 locale 列紧邻行尾 | 增加黄金样本与容错；P6 多平台验证 |
| Q-PLAT-04 | 系统语音名去重语义（同名不同 locale） | 按名字去重，保留首个 | 维持现状并写入需求（Go 同） |
| Q-PLAT-05 | Windows `volume > 100` 的期望语义 | TS 不 clamp，System.Speech 可能截断 | 评审定是否 clamp 到 0..100 |
| Q-PLAT-06 | piper 合成无超时（进程卡死 → 请求永久挂起） | 无超时 | Go 版加超时；先登记为风险（CLEANUP-PLAT-004） |
| Q-PLAT-07 | 多实例共享 `<tmp>/ats-codriver-voice` 的并发风险 | 固定目录、无锁 | 评审是否需要每进程唯一子目录 |
| Q-PLAT-08 | macOS codesign 失败是否应让安装失败 | 当前 best-effort | 评审是否改为显式告警/失败 |
| Q-PLAT-09 | controls 修补后表达式的空白是否必须逐字节复现 | 保留原样（可能出现双空格） | P5 回归默认逐字节一致；如修，登记差异 |

## 18. 产品缺陷/风险 → REQ-CLEANUP / BUG 候选（待 lead 分配正式域）

| 候选 ID | 类型 | 描述 | 依据 |
|---|---|---|---|
| CLEANUP-PLAT-001 | 平台缺口 | Linux 无专用分支：openBrowser/openFolder 用 cmd/explorer；documentsDir 用 ~/Documents；gameRunning 调 tasklist；steam 猜测为 Windows 路径；plugin 产物为 .dylib | platform.ts:29-30,54,104,121-124,151,164,207,249,266 |
| CLEANUP-PLAT-002 | 外部依赖 | Windows 依赖 reg/tasklist/powershell/cmd/explorer；受系统语言、PowerShell 执行策略、UAC 影响 | platform.ts:56-75,207,262,504 |
| CLEANUP-PLAT-003 | 已知缺陷 | PowerShell 语音列表按 stdout 数据块整体替换，跨块会截断列表 | platform.ts:508-511 |
| CLEANUP-PLAT-004 | 健壮性 | Piper 合成无超时；进程卡死时等待者永久 pending（内存/无声） | platform.ts:390-400 |
| CLEANUP-PLAT-005 | 生命周期 | Piper/PowerShell/say 子进程无 dispose，仅靠宿主退出回收 | platform.ts:328-389,499-521,593-687 |
| CLEANUP-PLAT-006 | 健壮性 | wavPrepare 无文件大小/RIFF 边界校验，损坏文件异常在 promise 内被吞（消息丢失） | platform.ts:401-430 |
| CLEANUP-PLAT-007 | 并发 | 固定临时目录 + piper 生成文件名不受控；多实例可能互删 wav（15s rm） | platform.ts:772,444 |
| CLEANUP-PLAT-008 | 清理 | say aiff 仅在合成流程结束时删除；进程中途退出遗留临时文件 | platform.ts:656 |
| CLEANUP-PLAT-009 | 一致性 | 系统语音列表为快照；只有 refreshVoices 更新（调用方决定时机） | platform.ts:698-711,552 |
| CLEANUP-PLAT-010 | 解析脆弱 | say 列表解析依赖固定列格式与 locale 正则 | platform.ts:576-586 |
| CLEANUP-PLAT-011 | 崩溃风险 | Windows 创建时首次 PowerShell spawn 不在 try/catch 内（同步抛错 → createPcTts 抛错） | platform.ts:499-507,536 |
| CLEANUP-PLAT-012 | 设计 | codesign/xattr 失败 silent/best-effort，插件可能装好但游戏不加载 | platform.ts:171-190 |
| CLEANUP-PLAT-013 | 数据保真 | controls 修补保留表达式首尾空白，可能产生 expr 与 semantical 之间的双空格；P5 需逐字节一致 | launcher.ts:198 |
| CLEANUP-PLAT-014 | 依赖 | `steam-locate` 为 npm 依赖（Steam libraryfolders 解析），Go 版需自研等价实现 | platform.ts:138 |
| CLEANUP-PLAT-015 | 可测性 | 平台常量在模块加载时固化，运行时不可切换（测试需 resetModules + 伪造 platform） | platform.ts:26-27 |

> **ADR-001/013 裁决（v0.2）**：§18 的 Linux 缺口（CLEANUP-PLAT-001）不作为 P4/P5 阻断项；P4 Go 必须按 §19 RANGE-001/002 显式未支持（禁止静默 Windows 回退），Linux 完整实现与验收归 P6。其余 §18 候选保持待 lead 分配。

## 19. 平台范围补充需求（ADR-001 回写，v0.2 新增）

> 本节把 ADR-001 的平台支持矩阵与 P2 评审 P1-015/016/029 的 Linux 范围写入需求；P1 legacy 的 Linux 缺陷（CLEANUP-PLAT-001）仅作历史证据。REQ 计数：P1 legacy 70 条 + RANGE 2 条 = **72 条**（TRACEABILITY-PLAT.md 同步）。

- **REQ-PLAT-RANGE-001** 平台支持矩阵与保真范围
  - 行为：平台支持分三档——P4/P5 **保真**：macOS（darwin）+ Windows（win32）；**P6 必达**：Linux；其它平台（freebsd 等）不承诺。P4 Go 构建可包含 linux/amd64、linux/arm64 产物，但平台能力在 P6 前标记未支持，不得宣称保真通过。平台差异实现必须由显式平台枚举选择（darwin/windows/linux-unsupported），不得依赖"非 darwin 即 Windows"的隐式回退（P1 legacy 缺陷）。
  - 依据：ADR-001；ADR-013；Q-PLAT-01；CLEANUP-PLAT-001。
  - 验收：P6 CI 平台矩阵（Linux 专项）；P4/P5 仅 macOS+Windows（P5 平台/启动器回归计划 §2.1 E3 为 Windows 阻塞项）；P5 报告记录 Linux=pending-P6。
- **REQ-PLAT-RANGE-002** Linux 显式未支持策略（P6 前）
  - 行为：P4 Go 在任何未支持平台（含 Linux P6 前）必须：① 平台服务层显式返回"unsupported"错误/降级（带平台名与能力名，写入日志），**不得**执行 Windows 命令（cmd/explorer/tasklist/reg/PowerShell）或返回 Windows 专属文案/标签；② 不静默成功（如 plugin 扩展名猜错、打开浏览器假成功）；③ 对可降级能力（如打开浏览器失败）保持流程继续并记录 warn；④ 提供单元测试注入平台枚举，覆盖 darwin/win32/linux 三值分支。
  - 附：P6 前 Linux 的 userDataDir/documentsDir/openBrowser/openFolder/gameRunning/steamGameDirGuesses/pluginArtifactName 属未实现（返回 unsupported 或显式标注 Q-PLAT-01），不得回退 Windows 路径；P6 按 XDG/Steam Linux 路径等补齐（见 §15.1）。
  - 依据：ADR-001；Q-PLAT-01；CLEANUP-PLAT-001；P2 评审 P2-029。
  - 验收：P3 Go 单测（平台选择/错误消息/降级/linux 分支显式失败）；P6 Linux CI 行为验收；P5 报告不得把 Linux 计入通过。


---

## 20. 追踪说明

- 本文档每条 REQ 的 P1 验收测试与源码锚点见 **TRACEABILITY-PLAT.md**；该文件同时给出 P3 计划 Go 测试 ID（`TBD-PLAT-*`）。
- 本域无独立 CLI/HTTP 输入输出；文件/进程/协议契约见 §13、§16。
- 与 REQ-LAUNCH 的边界：launcher 负责"何时调用、结果如何呈现与降级"；本域负责"平台动作本身的行为与错误语义"。controls 修补算法归属本域（REQ-PLAT-CTRL-002..007），launcher 仅调用并追加页面文案（REQ-LAUNCH-PLUGIN-008/009）。
