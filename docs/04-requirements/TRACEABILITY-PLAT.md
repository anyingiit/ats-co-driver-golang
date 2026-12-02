# TRACEABILITY-PLAT — REQ-PLAT ↔ P1-WP6 测试 ↔ 源码 追踪矩阵

| 项目 | 值 |
|---|---|
| 状态 | **v0.2 修订（2026-12-03，task-87）**：回写 ADR-001（平台范围/P6 Linux）与 ADR-013（Go/env/生命周期）及 P2 评审 P1-015/016/019/029 |
| 对应需求 | `docs/refactor/04-requirements/REQ-PLAT.md`（**72 条 REQ** = P1 legacy 70 + RANGE 2） |
| 依据基准 | P1 legacy 行为快照：分支 `golang-rebuild`，HEAD `65ff95f`；平台行为于 macOS arm64 实机 + win32（platform mock）双跑采集；Go/平台范围依据 ADR-001/013 |
| 规则 | P1 legacy 每条 REQ ≥1 测试映射（§1/§2）；P4/P5 平台范围见 §2.3；P3 起的 Go 测试名回填（`TBD-PLAT-*` 为计划 ID，P3 固化） |
| 配套 | `REQ-PLAT.md`、`TRACEABILITY-LAUNCH.md`（launcher 域） |

## 1. P1-WP6 platform 测试文件 → REQ 映射（反向）

> 文件路径相对 `src/packages/apps/codriver/tests/`；用例数 = 该 describe 组的 it 数；合计 108 例（4 文件）。所有用例均在 darwin 实机运行；win32 文件通过 `Object.defineProperty(process,'platform')` + `vi.resetModules()` 加载 win32 版模块，child_process/steam-locate 为 mock（外部边界）。

### 1.1 `platform/platform-darwin.test.ts`（30 例）

| describe 组 | 用例数 | 覆盖 REQ |
|---|---|---|
| platform flags (darwin) | 1 | REQ-PLAT-FLAG-001, REQ-PLAT-FLAG-002 |
| user folders (darwin) | 5 | REQ-PLAT-DIR-001, DIR-002, DIR-003, DIR-004 |
| isAtsDir (darwin) | 2 | REQ-PLAT-GAME-001 |
| findGameDir (darwin) | 6 | REQ-PLAT-GAME-004, GAME-005, GAME-006；日志注入约定（REQ-PLAT §0.4，无独立 REQ） |
| game plugin paths (darwin) | 5 | REQ-PLAT-PLUG-001, PLUG-002, PLUG-003, PLUG-004, PLUG-005 |
| gameRunning (darwin) | 2 | REQ-PLAT-PROC-001 |
| controlsFiles (darwin) | 2 | REQ-PLAT-CTRL-001 |
| opening things (darwin) | 5 | REQ-PLAT-OPEN-001, OPEN-002, OPEN-003 |
| piperExePath (darwin) | 2 | REQ-PLAT-PIPER-EXE-001 |

### 1.2 `platform/platform-win32.test.ts`（30 例）

| describe 组 | 用例数 | 覆盖 REQ |
|---|---|---|
| platform flags (win32) | 1 | REQ-PLAT-FLAG-001, FLAG-002 |
| user folders (win32) | 8 | REQ-PLAT-DIR-001, DIR-002, DIR-003 |
| isAtsDir (win32) | 3 | REQ-PLAT-GAME-001 |
| steamGameDirGuesses (win32) | 1 | REQ-PLAT-GAME-003 |
| findGameDir (win32) | 4 | REQ-PLAT-GAME-004, GAME-005, GAME-006 |
| game plugin paths (win32) | 2 | REQ-PLAT-PLUG-001, PLUG-002, PLUG-003, PLUG-005；PLUG-004（Windows 直接返回） |
| gameRunning (win32) | 3 | REQ-PLAT-PROC-001 |
| controlsFiles (win32) | 1 | REQ-PLAT-CTRL-001 |
| opening things (win32) | 5 | REQ-PLAT-OPEN-001, OPEN-002, OPEN-003 |
| piperExePath (win32) | 2 | REQ-PLAT-PIPER-EXE-001 |

### 1.3 `platform/tts-mac.test.ts`（35 例）

| describe 组 | 用例数 | 覆盖 REQ |
|---|---|---|
| createPcTts: voice list (macOS) | 6 | REQ-PLAT-VOICE-002, VOICE-003, VOICE-008; REQ-PLAT-MAC-001, MAC-002; REQ-PLAT-PIPE-002; REQ-PLAT-PIPER-EXE-002; LOG-001（默认 noop） |
| createPcTts: Piper speech (macOS) | 15 | REQ-PLAT-PIPE-001, PIPE-002, PIPE-003, PIPE-004, PIPE-005, PIPE-006, PIPE-007, PIPE-008, PIPE-009, PIPE-010, PIPE-011, PIPE-012; REQ-PLAT-VOICE-005, VOICE-006 |
| createPcTts: macOS say fallback | 8 | REQ-PLAT-MAC-003, MAC-004, MAC-005, MAC-006; REQ-PLAT-VOICE-006, VOICE-007 |
| createPcTts: afplay player (macOS) | 4 | REQ-PLAT-MAC-007 |
| createPcTts: remaining macOS branches | 2 | REQ-PLAT-VOICE-004（选择算法首模型分支）、REQ-PLAT-MAC-007（player error 分支） |

### 1.4 `platform/tts-win.test.ts`（13 例）

| describe 组 | 用例数 | 覆盖 REQ |
|---|---|---|
| createPcTts: Windows voice engine | 13 | REQ-PLAT-WIN-001, WIN-002, WIN-003（TS 侧协议）, WIN-004, WIN-005, WIN-006, WIN-007, WIN-008; REQ-PLAT-VOICE-002, VOICE-003, VOICE-004, VOICE-006; REQ-PLAT-PIPE-004, PIPE-009, PIPE-010 |

**合计**：4 文件 / 108 用例；每例至少映射 1 条 REQ。

## 2. REQ → 源码依据 → P1 测试 → P3 计划（正向）

> 状态列：✅ = 有 P1 直接测试映射；⚠ = 无直接 P1 测试（需 P3 补齐，见 §3）。P3 列为计划 Go 测试 ID（P3 固化为实际测试名）。

| REQ | 标题 | 源码依据 | P1 测试映射 | P3 计划 | 状态 |
|---|---|---|---|---|---|
| REQ-PLAT-FLAG-001 | 平台标志 | platform.ts:26-27。 | `platform-darwin.test.ts › platform flags › reports macOS`、`platform-win32.test.ts › platform flags › reports Windows` | TBD-PLAT-FLAG-001 | ✅ |
| REQ-PLAT-FLAG-002 | 原生语音标签 | platform.ts:29-30。 | 两个 platform flags 用例 | TBD-PLAT-FLAG-002 | ✅ |
| REQ-PLAT-DIR-001 | `userDataDir()`：HOME 解析优先级 | platform.ts:36-50。 | `platform-darwin.test.ts › userDataDir prefers CODRIVER_HOME / falls back to Application Support`、`platform-win32.test.ts › userDataDir uses LOCALAPPDATA / falls back to the home folder when LOCALAPPDATA is unset` | TBD-PLAT-DIR-001 | ✅ |
| REQ-PLAT-DIR-002 | `documentsDir()`：Windows 真实"文档"目录 | platform.ts:52-75。 | `platform-win32.test.ts › documentsDir asks the registry and expands environment variables / replaces unknown variables with an empty string / falls back when the registry line is missing / falls back when reg fails`、`platform-darwin.test.ts › documentsDir is ~/Documents` | TBD-PLAT-DIR-002 | ✅ |
| REQ-PLAT-DIR-003 | `defaultGameDocs()`：游戏用户目录默认值 | platform.ts:77-87。 | darwin/win32 的 `defaultGameDocs` 用例 | TBD-PLAT-DIR-003 | ✅ |
| REQ-PLAT-DIR-004 | 目录分隔与路径语义 | platform.ts:18-19 及全文件路径构造；P1 测试以 `path.join` 断言。 | 全部目录用例（隐含） | TBD-PLAT-DIR-004 | ✅ |
| REQ-PLAT-GAME-001 | `isAtsDir(d?)`：目录判定 | platform.ts:91-105。 | `platform-darwin.test.ts › isAtsDir rejects missing and incomplete folders / accepts a full macOS game folder`、`platform-win32.test.ts › isAtsDir accepts a folder with base_map.scs and bin/win_x64 / rejects a folder without bin/win_x64 / rejects undefined` | TBD-PLAT-GAME-001 | ✅ |
| REQ-PLAT-GAME-002 | `steamGameDirGuesses()`：已知 Steam 安装位置（macOS） | platform.ts:107-120。 | `platform-darwin.test.ts › steamGameDirGuesses is the macOS Steam library folder` | TBD-PLAT-GAME-002 | ✅ |
| REQ-PLAT-GAME-003 | `steamGameDirGuesses()`：已知 Steam 安装位置（Windows） | platform.ts:121-124。 | `platform-win32.test.ts › steamGameDirGuesses lists the two default Steam locations` | TBD-PLAT-GAME-003 | ✅ |
| REQ-PLAT-GAME-004 | `findGameDir(savedDir?, log?)`：发现顺序与返回值 | platform.ts:127-146。 | `findGameDir` 共 10 个用例（darwin 6 / win32 4）：saved 命中、Steam 命中、Steam 未安装、Steam 抛 Error/非 Error 日志、mac 猜测命中、win 猜测命中、全失败 null、默认 noop 日志、`isInstalled=true` 但 `installDir` 无效 | TBD-PLAT-GAME-004 | ✅ |
| REQ-PLAT-GAME-005 | Steam 查询契约（`steam-locate`） | platform.ts:32,137-143；P1 以 `vi.mock('steam-locate')` 验证。 | `findGameDir (darwin)/(win32)` 组 | TBD-PLAT-GAME-005 | ✅ |
| REQ-PLAT-GAME-006 | 保存目录语义 | platform.ts:136；launcher.ts:108-114,741。 | `findGameDir returns the saved folder when valid`、`findGameDir returns a valid saved folder（win32）` | TBD-PLAT-GAME-006 | ✅ |
| REQ-PLAT-GAME-007 | Steam 库发现规格（第三方依赖 steam-locate 1.0.6 的等价行为；Go 版必须自实现） | src/node_modules/steam-locate/dist/{steam-path,steam-libraries,steam-apps,steam-locate-api,errors}.js（MIT，依赖版本 1.0.6）；平台调用点 platform.ts:138-143。 | `findGameDir` 组以 `vi.mock('steam-locate')` 覆盖**接口契约**（isInstalled/installDir 组合、抛错降级）；Steam 解析算法本身无 P1 测试（第三方依赖不在 coverage scope，mock 是正确边界）→ P3 TBD-PLAT-GAME-007a..g 必须新增（Go 版对 A/B/C 三段单测：注册表解析、VDF 解析、ACF 解析、manifest 缺失、目录不存在、Linux 候选顺序、steam.exe 校验）。 | TBD-PLAT-GAME-007 | ✅ |
| REQ-PLAT-PLUG-001 | `pluginArtifactName()` | platform.ts:150-152。 | darwin `uses the .app bundle plugins folder and dylib name`、win32 `uses bin/win_x64/plugins and the dll name` | TBD-PLAT-PLUG-001 | ✅ |
| REQ-PLAT-PLUG-002 | `pluginInstallDir(gameDir)` | platform.ts:154-165。 | 同上两条 | TBD-PLAT-PLUG-002 | ✅ |
| REQ-PLAT-PLUG-003 | `pluginInstallPath(gameDir)` | platform.ts:167-169。 | 同上 | TBD-PLAT-PLUG-003 | ✅ |
| REQ-PLAT-PLUG-004 | `finalizePluginInstall(dst, log?)`：macOS 隔离属性与临时签名 | platform.ts:171-190。 | darwin 4 例（成功/无 quarantine/签名失败 Error/签名失败非 Error+默认 noop）、win32 `finalizePluginInstall does nothing on Windows` | TBD-PLAT-PLUG-004 | ✅ |
| REQ-PLAT-PLUG-005 | `pluginListNewline()` | platform.ts:192-195。 | 插件路径用例中的换行断言（darwin LF / win32 CRLF） | TBD-PLAT-PLUG-005 | ✅ |
| REQ-PLAT-PLUG-006 | 安装目录创建语义（由 launcher 执行、本层只提供路径） | platform.ts:154-169（只返回路径）；launcher.ts:239。 | 插件安装用例（REQ-LAUNCH 侧） | TBD-PLAT-PLUG-006 | ✅ |
| REQ-PLAT-PROC-001 | `gameRunning()` | platform.ts:197-214。 | darwin 2 例、win32 3 例（命中/未命中/命令失败） | TBD-PLAT-PROC-001 | ✅ |
| REQ-PLAT-CTRL-001 | `controlsFiles(gameDocs)`：扫描规则 | platform.ts:216-237。 | darwin `finds controls.sii and controls_osx.sii in local and Steam profiles`、`returns an empty list when the game docs folder has no profile folders`、win32 `only patches controls.sii` | TBD-PLAT-CTRL-001 | ✅ |
| REQ-PLAT-CTRL-002 | 修补前置与返回 | launcher.ts:174-183,207-210。 | `launcher-plugin.test.ts › keeps an up-to-date plugin and warns that the game is running`（skipped 分支）、`warns when the plugin file is busy because the game is running`（空文件列表提前返回） | TBD-PLAT-CTRL-002 | ✅ |
| REQ-PLAT-CTRL-003 | 文件格式门槛 | launcher.ts:186-187。 | `launcher-plugin.test.ts › copies the plugin and enables the dashboard buttons in every profile`（notSii 文件未变） | TBD-PLAT-CTRL-003 | ✅ |
| REQ-PLAT-CTRL-004 | 需要修补的行与替换算法 | launcher.ts:189-200。 | `copies the plugin and enables...` 覆盖 plain / 已有 semantical / 非白名单 / 空 expr 四种 | TBD-PLAT-CTRL-004 | ✅ |
| REQ-PLAT-CTRL-005 | 53 个 mix 白名单（精确集合，顺序无关） | launcher.ts:115-173（数组；P1 实测长度 53）；与 REQ-PLUG 的 input mix 集合一致（交叉校验项）。 | 修补用例对 53 集合的抽样（engine/lighton/wipers/cruiectrl 命中，custom 不命中） | TBD-PLAT-CTRL-005 | ✅ |
| REQ-PLAT-CTRL-006 | 备份与写回 | launcher.ts:201-208。 | `copies the plugin and enables...`（备份创建 + 既有备份不覆盖 + n=0 文件不变） | TBD-PLAT-CTRL-006 | ✅ |
| REQ-PLAT-CTRL-007 | 错误语义 | launcher.ts:761-771。 | `launcher-plugin.test.ts › logs a broken controls check instead of failing the start` | TBD-PLAT-CTRL-007 | ✅ |
| REQ-PLAT-OPEN-001 | `openBrowser(url)` | platform.ts:239-257。 | darwin 3 例（open 调用参数+unref / 环境变量禁用 / spawn 抛错吞掉）、win32 3 例（cmd start 参数 / 环境变量禁用 / 抛错吞掉） | TBD-PLAT-OPEN-001 | ✅ |
| REQ-PLAT-OPEN-002 | `openFolder(dir)` | platform.ts:259-270。 | darwin 2 例、win32 2 例 | TBD-PLAT-OPEN-002 | ✅ |
| REQ-PLAT-OPEN-003 | 启动语义汇总 | platform.ts:239-270；launcher.ts:733-738,657。 | 上述用例（隐含） | TBD-PLAT-OPEN-003 | ✅ |
| REQ-PLAT-PIPER-EXE-001 | `piperExePath(programDir)` | platform.ts:272-278。 | darwin/win32 各 2 例（env 覆盖 / 默认名） | TBD-PLAT-PIPER-EXE-001 | ✅ |
| REQ-PLAT-PIPER-EXE-002 | 语音资源位置 | platform.ts:770-773。 | TTS 用例以 `os.tmpdir` spy 断言 outDir 创建 | TBD-PLAT-PIPER-EXE-002 | ✅ |
| REQ-PLAT-VOICE-001 | `VoicePrefs` 设置契约 | platform.ts:280-287（接口），及 createMacTts/createWindowsTts 的消费点。 | 所有 TTS speak 用例（rate/volume/voice 组合） | TBD-PLAT-VOICE-001 | ✅ |
| REQ-PLAT-VOICE-002 | `PcTts` 接口 | platform.ts:289-296。 | tts-mac/tts-win 全部用例 | TBD-PLAT-VOICE-002 | ✅ |
| REQ-PLAT-VOICE-003 | `listVoices()` 顺序与内容 | platform.ts:316-327,549-552,753。 | `tts-mac › lists Piper models first, then the parsed system voices`、`tts-win › spawns PowerShell and lists the installed system voices after the Piper voices`、无可用源时列表只含另一来源的用例 | TBD-PLAT-VOICE-003 | ✅ |
| REQ-PLAT-VOICE-004 | 语音选择算法（两平台一致） | platform.ts:537-547（win）、742-751（mac）。 | 覆盖 Piper 命中/未知 Piper 名回退首个模型/系统语音/空字符串四类（tts-mac 与 tts-win） | TBD-PLAT-VOICE-004 | ✅ |
| REQ-PLAT-VOICE-005 | `rate` → Piper `length_scale` 映射 | platform.ts:298-300,395-399,455。 | `tts-mac › spawns piper...`（rate 0 → `'1'`）、`reuses the piper process while model and rate stay the same`（rate 10 → `'0.6'`，rate 5 → 0.8）、`handles wavs with extra chunks...`（rate 5 → 0.8） | TBD-PLAT-VOICE-005 | ✅ |
| REQ-PLAT-VOICE-006 | `volume` 映射（平台差异） | platform.ts:419-430（piper）、651-655（mac afplay）、554-565（win JSON）。 | `clamps out-of-range volumes and wav samples`（200→1.5×、−20→0×）、`leaves the wav untouched at 100 % volume`、`uses the selected system voice, clamps volume and retries a missing voice`（150→1.00、−20→0.00） | TBD-PLAT-VOICE-006 | ✅ |
| REQ-PLAT-VOICE-007 | `rate` → 系统语音语速映射 | platform.ts:633-635（mac）、485-486（PowerShell 脚本）。 | `uses the selected system voice, clamps volume and retries a missing voice`（rate −10 → `'10'` 位置参数）、`reports an empty say stderr...`（rate 5 → 235 隐含） | TBD-PLAT-VOICE-007 | ✅ |
| REQ-PLAT-VOICE-008 | `refreshVoices()` 语义 | platform.ts:698-711,552-553,519。 | `tts-mac › refreshVoices picks up voices installed later`、`tts-win › refreshVoices asks PowerShell again` | TBD-PLAT-VOICE-008 | ✅ |
| REQ-PLAT-PIPE-001 | 引擎构造 | platform.ts:302-315。 | TTS 用例（outDir 创建、首次 speak 才 spawn piper） | TBD-PLAT-PIPE-001 | ✅ |
| REQ-PLAT-PIPE-002 | `models()` | platform.ts:316-327。 | `has no Piper models when the piper executable is missing`、`has no Piper models when the voice folder cannot be read`、`tts-win › has no Piper voices when the executable is missing` | TBD-PLAT-PIPE-002 | ✅ |
| REQ-PLAT-PIPE-003 | 进程复用与替换 | platform.ts:328-389。 | `reuses the piper process while model and rate stay the same`、`replaces a piper process that has already exited` | TBD-PLAT-PIPE-003 | ✅ |
| REQ-PLAT-PIPE-004 | spawn 契约 | platform.ts:343-359。 | `spawns piper, plays the wav through afplay and scales the volume`（完整参数与选项断言）、`reuses...`（--length_scale 值） | TBD-PLAT-PIPE-004 | ✅ |
| REQ-PLAT-PIPE-005 | stdout 行协议 | platform.ts:367-376。 | `parses wav paths split across stdout chunks`、`drops a wav path that arrives with no waiting caller`、`drops a wav when piper resolves with an empty path` | TBD-PLAT-PIPE-005 | ✅ |
| REQ-PLAT-PIPE-006 | 合成请求（synth） | platform.ts:390-400。 | `spawns piper...`（空白折叠断言 `'hello there\\n'`）、`works when piper has no stdin and no stdout streams` | TBD-PLAT-PIPE-006 | ✅ |
| REQ-PLAT-PIPE-007 | 进程失败/退出时的等待者清空 | platform.ts:377-386。 | `survives piper stdin errors and process failures`、`ignores an error from a piper process that was already replaced` | TBD-PLAT-PIPE-007 | ✅ |
| REQ-PLAT-PIPE-008 | wav 解析（wavPrepare） | platform.ts:401-419。 | `handles wavs with extra chunks and with no data chunk`（含 LIST 额外块、无 data 块）、其余音量用例（标准 wav） | TBD-PLAT-PIPE-008 | ✅ |
| REQ-PLAT-PIPE-009 | 音量缩放（原地写回） | platform.ts:419-430。 | `scales the volume`（50 → 样本减半）、`clamps out-of-range volumes and wav samples`（200 → 1.5× 且 ±32768 截断；−20 → 0）、`leaves the wav untouched at 100 % volume` | TBD-PLAT-PIPE-009 | ✅ |
| REQ-PLAT-PIPE-010 | 播放队列与定时器 | platform.ts:431-445。 | `queues a second wav while one is playing and plays it later`（1s wav 后 1.3s 推进）、`handles wavs with extra chunks and with no data chunk`（0ms 队列） | TBD-PLAT-PIPE-010 | ✅ |
| REQ-PLAT-PIPE-011 | speak 的 gen/urgent 语义 | platform.ts:447-465。 | `urgent speech clears the queue and cuts in`、`drops a superseded non-urgent message when an urgent one arrives first`、`drops a wav when piper resolves with an empty path`、`queues a second wav...` | TBD-PLAT-PIPE-011 | ✅ |
| REQ-PLAT-PIPE-012 | 无阻塞/无错误传播 | platform.ts:447-465（无 catch，但错误在 promise 链内不会回到调用方）。 | 失败注入用例（进程 error/exit、坏 wav 无 data、播放 spawn 失败） | TBD-PLAT-PIPE-012 | ✅ |
| REQ-PLAT-WIN-001 | 引擎构造与常驻进程 | platform.ts:493-541。 | `spawns PowerShell and lists...`（创建即 spawn + 首条命令断言）、`speaks with a selected Piper model and plays the wav through PowerShell` | TBD-PLAT-WIN-001 | ✅ |
| REQ-PLAT-WIN-002 | PowerShell spawn 契约 | platform.ts:501-507。 | `spawns PowerShell...`（完整参数/选项） | TBD-PLAT-WIN-002 | ✅ |
| REQ-PLAT-WIN-003 | 常驻脚本协议（PC_TTS_SCRIPT，逐行 JSON） | platform.ts:468-491。 | 以 FakeChild 验证 TS 侧发送的 JSON 行（voices/play/文本），PowerShell 脚本本身在 mac 上不可执行（P6/CI 覆盖，见 §18 的 CLEANUP-PLAT-002） | TBD-PLAT-WIN-003 | ✅ |
| REQ-PLAT-WIN-004 | 语音列表解析 | platform.ts:508-511。 | `spawns PowerShell and lists...`（正常 split + 空白块忽略） | TBD-PLAT-WIN-004 | ✅ |
| REQ-PLAT-WIN-005 | 进程生命周期 | platform.ts:499-528,536。 | `reuses one PowerShell process for several messages`、`logs a PowerShell failure, drops the process and starts a fresh one`、`restarts PowerShell after it exits`、`swallows a PowerShell that cannot be spawned any more`、`works with a PowerShell process that has no stdin/stdout` | TBD-PLAT-WIN-005 | ✅ |
| REQ-PLAT-WIN-006 | speak 分派与 JSON 字段 | platform.ts:554-565。 | `speaks with a system voice through PowerShell`、`sends an urgent system-voice message marked urgent`、`falls back to the default voice (no explicit voice) when the choice is empty`（无 voice 键）、`uses the first Piper voice...`（Piper 分派） | TBD-PLAT-WIN-006 | ✅ |
| REQ-PLAT-WIN-007 | listVoices / refreshVoices | platform.ts:548-553。 | `refreshVoices asks PowerShell again`、`spawns PowerShell and lists...` | TBD-PLAT-WIN-007 | ✅ |
| REQ-PLAT-WIN-008 | 播放 Piper wav | platform.ts:529-535。 | `speaks with a selected Piper model and plays the wav through PowerShell` | TBD-PLAT-WIN-008 | ✅ |
| REQ-PLAT-MAC-001 | 语音列表初始化与刷新 | platform.ts:698-711。 | `lists Piper models first...`、`refreshVoices picks up voices installed later`、`logs a failed say -v ?...`、`logs non-Error say failures through the default noop log` | TBD-PLAT-MAC-001 | ✅ |
| REQ-PLAT-MAC-002 | `parseSayVoices(out)` 解析算法 | platform.ts:569-587。 | `lists Piper models first, then the parsed system voices`（注释剥离、长名、重复去重、无法匹配行忽略、空行） | TBD-PLAT-MAC-002 | ✅ |
| REQ-PLAT-MAC-003 | `say` 合成与重试 | platform.ts:629-657。 | `speaks with say and plays the recorded aiff through afplay`、`uses the selected system voice, clamps volume and retries a missing voice`（含 -v 与重试参数）、`reports an empty say stderr as "say failed"`、`truncates a long say error to 200 characters` | TBD-PLAT-MAC-003 | ✅ |
| REQ-PLAT-MAC-004 | 子进程执行助手 `run(cmd, args)` | platform.ts:601-627。 | `handles a say process that cannot start or errors`（spawn 抛错）、`handles a say process that emits error and one that exits with null` | TBD-PLAT-MAC-004 | ✅ |
| REQ-PLAT-MAC-005 | 串行队列 `pump` | platform.ts:659-670。 | `an urgent message kills the say process and skips the stale playback`（并发入队）、`uses the selected system voice...`（队列处理完） | TBD-PLAT-MAC-005 | ✅ |
| REQ-PLAT-MAC-006 | urgent 抢占 | platform.ts:672-684。 | `an urgent message kills the say process and skips the stale playback`、`tolerates a say process that is already gone when interrupted` | TBD-PLAT-MAC-006 | ✅ |
| REQ-PLAT-MAC-007 | afplay 播放器 | platform.ts:714-739。 | `stops the previous afplay when a new file starts`、`tolerates an afplay process that already finished`、`clears the player on afplay exit and error`、`ignores an afplay spawn failure`、`clears the current afplay player when it errors` | TBD-PLAT-MAC-007 | ✅ |
| REQ-PLAT-MAC-008 | macOS 语音选择 | platform.ts:741-760。 | `picks the first Piper voice for "best available"`、`uses the selected system voice...`、`speaks with say...` | TBD-PLAT-MAC-008 | ✅ |
| REQ-PLAT-FACTORY-001 | `createPcTts({programDir, home, log?})` | platform.ts:763-777。 | tts-mac/tts-win 的构造用例（outDir 创建、say/PowerShell 创建即调用）、默认 noop 日志用例 | TBD-PLAT-FACTORY-001 | ✅ |
| REQ-PLAT-FACTORY-002 | 生命周期与清理 | platform.ts:302-466,593-687,763-777。 | 定时器/清理用例（`handles wavs...`、`drops a wav...` 隐含） | TBD-PLAT-FACTORY-002 | ✅ |

## 2.3 REQ-PLAT-RANGE（ADR-001 平台范围，v0.2 新增）

> 2 条新增平台范围 REQ（详见 REQ-PLAT §19）。P1 无直接映射（Linux 属 P6）；P4 Go 必须显式未支持策略（不得静默 Windows 回退）；P5 不纳入 Linux 通过判定。

| REQ | 标题/契约要点 | P1 证据 | P3/P4 验收 | P5/P6 |
|---|---|---|---|---|
| REQ-PLAT-RANGE-001 | 平台支持矩阵：P4/P5 保真 macOS+Windows；Linux P6 必达；显式平台枚举，禁止隐式回退 | 无（Linux 缺陷历史 CLEANUP-PLAT-001） | P4 平台选择单测；P6 CI | P5 记录 pending-P6；P6 验收 |
| REQ-PLAT-RANGE-002 | Linux 显式未支持策略：不执行 Windows 命令/文案，不静默成功；可降级能力 warn；三值平台分支测试 | 无 | P3 Go 单测（darwin/win32/linux 分支、错误消息、降级） | P6 Linux CI；P5 不计通过 |

## 3. 覆盖统计与缺口

- **REQ 总数**：**72** = P1 legacy 70 + **RANGE 2（ADR-001，§2.3）**。
- **P1 legacy 部分**：有 P1 测试映射 **70/70**（其中 REQ-PLAT-GAME-007 仅接口契约级映射：P1 用 `vi.mock('steam-locate')` 验证 isInstalled/installDir 组合与降级，Steam 库解析算法本身无 P1 测试 → P3 必补 TBD-PLAT-GAME-007a..g 共 7 组）。
- **RANGE 部分**：2 条无 P1 映射（P1 不存在 Linux 平台语义）；P3/P4 平台选择单测 + P6 CI 验收（§2.3）。
- **严格无映射**：0（P1 legacy）；RANGE 另计 2。
- **测试总数**：108 例（platform-darwin 30、platform-win32 30、tts-mac 35、tts-win 13），全部映射。
- **平台分支说明（v0.2）**：
  - darwin 分支在实机执行；win32 分支通过 mock `process.platform` 加载 win32 模块实例执行。
  - **P1 legacy 的 Linux 行为**：没有独立分支（错误地落入非 darwin/非 windows 路径并调用 Windows 命令；CLEANUP-PLAT-001）——仅历史缺陷证据。
  - **P4 Go 目标**：P4/P5 保真 macOS+Windows（ADR-001）；Linux 属 **P6 必达**；P4 Go 必须显式未支持策略（REQ-PLAT-RANGE-001/002），不得静默回退 Windows 分支；P5 报告记录 Linux=pending-P6。
  - Windows 专属外部命令（reg/tasklist/powershell）P1 为 mock；真实命令行为需 P6 Windows CI 验证。
- **测试质量注意点（lead 复验用）**：
  - 所有文件系统副作用在 `os.tmpdir()` 夹具内并以 `cleanupTmp()` 清理；无真实用户目录写入、无网络、无真实游戏/语音进程。
  - 语音引擎用 FakeChild 回放 stdout/stderr/exit（外部边界 mock）；WAV 用真实构造 RIFF 字节验证音量缩放。
  - 用 `vi.useFakeTimers({toFake:['setTimeout','clearTimeout']})` 驱动播放队列与 15s 清理定时器，避免真实等待/挂起。
- **P1 未覆盖但属本域的隐含行为**（无独立 REQ，按相邻 REQ 验证）：Piper 子进程退出码/信号语义、say/afplay 输出内容（不解析）、Windows PowerShell 脚本真实执行（P6 CI）。

## 4. 维护说明（P3 起）

1. 每条 REQ 的 `TBD-PLAT-*` 在 P3 固化为实际 Go 测试名（如 `TestPlatform_UserDataDir_CODRIVER_HOME`），并替换本表 P3 列。
2. 新增/修改 REQ 时必须同步本表；P1 测试如改名，回填本表与 `REQ-PLAT.md` 的"验收"字段。
3. 红色优先：P3 要求"空实现上按预期失败"，本表可作为 Go 测试清单基线（69 组 ≈ 200+ 条 Go 断言）。
4. **RANGE REQ（§2.3）**：P1 无映射，P3/P4 以平台枚举单测覆盖，P6 CI 做 Linux 行为验收；P5 报告不得把 Linux 计入通过。
5. 修改 REQ-PLAT §19（平台范围）时必须同步本表 §2.3/§3 与 REQ-LAUNCH §19.4（平台边界引用）。