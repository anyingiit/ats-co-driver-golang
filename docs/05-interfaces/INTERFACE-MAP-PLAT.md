# INTERFACE-MAP-PLAT — 平台域接口 ↔ REQ ↔ P1 ↔ P3 映射（task-108 @req 补齐后）

| 项目 | 值 |
|---|---|
| 状态 | P2 接口草案 → **P2-gate（task-61）protocol re-export / C4 补全 + task-108 RANGE @req** 后 |
| 对应接口 | `docs/refactor/05-interfaces/platform.ts` — **79 个顶层声明 / 1219 行**（58 interface + 15 type + 4 const + 2 function，另有 1 条 protocol 单位别名 re-export），`tsc --noEmit --strict` 通过（gate C1） |
| 对应需求 | `docs/refactor/04-requirements/REQ-PLAT.md`（72 条 REQ = 70 legacy + §19 RANGE-001/002；**interface-gate C4 = 69/69 = 100%**） |
| P1 证据 | `src/packages/apps/codriver/tests/platform/`（4 文件 / 108 用例），逐 REQ 映射见 `TRACEABILITY-PLAT.md` §2 |
| 生成方式 | 脚本解析 platform.ts 的 JSDoc `@req` + REQ-PLAT.md 的 REQ 块 + TRACEABILITY-PLAT.md §2 行，机器生成（§7 可复跑） |
| 规则 | 每个 REQ ≥1 个接口声明；每个导出声明/方法有 `@req`；方法有 `@pure 或 @stateful`；数值有 `@units`；P3 计划 ID 沿用 `TBD-PLAT-*`；跨文件类型只 re-export 权威（protocol/libs） |
| 配套 | `platform.ts`、`REQ-PLAT.md`、`TRACEABILITY-PLAT.md`、`INTERFACE-MAP-LAUNCH.md`、`INTERFACE-MAP-PROTOCOL.md` |

## 0. 阅读指南与规范化摘要

### 0.1 结构

§1 覆盖摘要 → §2 接口声明清单（79 个）→ §3 REQ↔接口↔P1↔P3 全量矩阵（72 行）→ §4 结论与缺口 → §5 平台差异/Q-PLAT → §6 Go 翻译约定 → §7 维护方式 → **§8 P2-gate 记录（protocol re-export / C4/C5/C2 前后 + task-108 RANGE）**。

### 0.2 命名与权威决定（P2-W2n + P2-gate）

| 决定 | 旧/本地声明 | 权威来源 | 说明 |
|---|---|---|---|
| 单位别名 Fraction/Percent | 本地 `export type Fraction/Percent = number` | **protocol.ts re-export** | 平台 TTS 音量/速率与 wire settings 同单位；消除 platform+protocol 同名（IF-IDX-15/24）；依赖方向 platform → libs + **protocol** |
| FileSystemPort | 本地能力接口 | platform.ts 权威 | map/generator/plugin 应 import（跨域残留，见 §8.5） |
| ProcessRunner / Clock | 本地能力接口 | platform.ts 权威 | build/web/generator 的消费方待迁移（跨域残留） |
| 毫秒/比例单位 | Millis（历史） | libs `Milliseconds`；protocol `Fraction/Percent` | 美式拼写统一 |

### 0.3 平台差异表达

平台差异不写入调用方 `if(isMac)`：`PlatformServices` 组合按平台注入实现，`PlatformCapabilities` 逐能力声明可用性；Linux/未知平台用 `PlatformKind` + `UnsupportedPlatformPolicy` 显式标注（@pending Q-PLAT-01）。

### 0.4 P1 证据口径

P1 平台测试在 darwin 实机 + win32（process.platform mock + resetModules）双跑；Windows 专属外部命令以 mock 验证接口契约。**P1 列直接引用 `TRACEABILITY-PLAT.md§2`**（单一事实来源）。

## 1. 覆盖摘要

> REQ-PLAT 72 条：**interface-gate C4 = 69/69 = 100%**（gate 按 canonical REQ id 展开；映射表 70 行与 §3 一致）；C5 方法/数值标注 0 缺口。

| REQ 组 | REQ 数 | 已映射 | 承载声明数 |
|---|---|---|---|
| REQ-PLAT-FLAG | 2 | 2 | 11 |
| REQ-PLAT-DIR | 4 | 4 | 7 |
| REQ-PLAT-GAME | 7 | 7 | 16 |
| REQ-PLAT-PLUG | 6 | 6 | 4 |
| REQ-PLAT-PROC | 1 | 1 | 3 |
| REQ-PLAT-CTRL | 7 | 7 | 7 |
| REQ-PLAT-OPEN | 3 | 3 | 3 |
| REQ-PLAT-PIPER-EXE | 2 | 2 | 1 |
| REQ-PLAT-VOICE | 8 | 8 | 7 |
| REQ-PLAT-PIPE | 12 | 12 | 9 |
| REQ-PLAT-WIN | 8 | 8 | 7 |
| REQ-PLAT-MAC | 8 | 8 | 7 |
| REQ-PLAT-FACTORY | 2 | 2 | 3 |
| REQ-PLAT-RANGE | 2 | 2 | 2 |

## 2. 接口声明清单（79 个）

| # | 声明 | 类型 | 源码行 | Go 名 | 覆盖 REQ | 跨域 REQ 引用 |
|---|---|---|---|---|---|---|
| 1 | Log | type | 82 | Logger | REQ-PLAT-GAME-004 | — |
| 2 | EpochMilliseconds | type | 85 | EpochMilliseconds | REQ-PLAT-PIPE-010 | — |
| 3 | Path | type | 98 | Path | REQ-PLAT-DIR-004 | — |
| 4 | Env | interface | 101 | Env | REQ-PLAT-DIR-001 | — |
| 5 | PlatformKind | type | 107 | PlatformKind | REQ-PLAT-FLAG-001 | — |
| 6 | PlatformInfo | interface | 110 | PlatformInfo | REQ-PLAT-FLAG-001、REQ-PLAT-FLAG-002 | 1 条 |
| 7 | ATS_STEAM_APP_ID | const | 123 | ATSSteamAppID | REQ-PLAT-GAME-004、REQ-PLAT-GAME-005 | — |
| 8 | PlatformErrorCode | type | 126 | PlatformErrorCode | REQ-PLAT-FLAG-001、REQ-PLAT-GAME-007、REQ-PLAT-MAC-007 | 2 条 |
| 9 | PlatformError | interface | 147 | PlatformError | REQ-PLAT-FLAG-001 | — |
| 10 | FileSystemPort | interface | 159 | FileSystemPort | REQ-PLAT-DIR-004 | — |
| 11 | FileStat | interface | 187 | FileStat | REQ-PLAT-DIR-004 | — |
| 12 | FileWriter | interface | 200 | FileWriter | REQ-PLAT-DIR-004 | — |
| 13 | ProcessResult | interface | 214 | ProcessResult | REQ-PLAT-GAME-004 | — |
| 14 | ProcessSpec | interface | 222 | ProcessSpec | REQ-PLAT-GAME-004 | — |
| 15 | SpawnSpec | interface | 238 | SpawnSpec | REQ-PLAT-GAME-004 | — |
| 16 | ByteHandler | type | 251 | ByteHandler | REQ-PLAT-PIPE-005 | — |
| 17 | ChildHandle | interface | 254 | ChildHandle | REQ-PLAT-PIPE-003 | — |
| 18 | ProcessRunner | interface | 278 | ProcessRunner | REQ-PLAT-GAME-004 | — |
| 19 | AudioPlayer | interface | 286 | AudioPlayer | REQ-PLAT-MAC-007 | — |
| 20 | Clock | interface | 294 | Clock | REQ-PLAT-PIPE-010 | — |
| 21 | Host | interface | 304 | Host | REQ-PLAT-FLAG-001、REQ-PLAT-DIR-001、REQ-PLAT-DIR-002、REQ-PLAT-DIR-003、REQ-PLAT-DIR-004 | — |
| 22 | PlatformPaths | interface | 322 | PlatformPaths | REQ-PLAT-DIR-001、REQ-PLAT-DIR-002、REQ-PLAT-DIR-003、REQ-PLAT-DIR-004 | 2 条 |
| 23 | UserDataLayout | interface | 366 | UserDataLayout | — | 1 条 |
| 24 | MapBuildPhaseLabel | type | 389 | MapBuildPhaseLabel | REQ-PLAT-GAME-001、REQ-PLAT-GAME-002、REQ-PLAT-GAME-003、REQ-PLAT-GAME-004、REQ-PLAT-GAME-005、REQ-PLAT-GAME-006、REQ-PLAT-GAME-007 | 1 条 |
| 25 | GameLocator | interface | 405 | GameLocator | REQ-PLAT-GAME-004、REQ-PLAT-GAME-005、REQ-PLAT-GAME-006、REQ-PLAT-GAME-001、REQ-PLAT-GAME-002、REQ-PLAT-GAME-003 | 1 条 |
| 26 | SteamLocator | interface | 458 | SteamLocator | REQ-PLAT-GAME-007、REQ-PLAT-GAME-005 | — |
| 27 | SteamInstall | interface | 468 | SteamInstall | REQ-PLAT-GAME-007 | — |
| 28 | SteamAppInfo | interface | 474 | SteamAppInfo | REQ-PLAT-GAME-007 | — |
| 29 | SteamLocateErrorCode | type | 489 | SteamLocateErrorCode | REQ-PLAT-GAME-007 | — |
| 30 | SteamLocateError | interface | 492 | SteamLocateError | REQ-PLAT-GAME-007 | — |
| 31 | SteamLocateConfig | interface | 504 | SteamLocateConfig | REQ-PLAT-GAME-007 | — |
| 32 | SteamRegistryQuery | interface | 526 | SteamRegistryQuery | REQ-PLAT-GAME-007、REQ-PLAT-PROC-001 | — |
| 33 | GameProcessProbe | interface | 544 | GameProcessProbe | REQ-PLAT-PROC-001、REQ-PLAT-PLUG-001、REQ-PLAT-PLUG-002、REQ-PLAT-PLUG-003、REQ-PLAT-PLUG-004、REQ-PLAT-PLUG-005、REQ-PLAT-PLUG-006 | — |
| 34 | PluginLayout | interface | 560 | PluginLayout | REQ-PLAT-PLUG-001、REQ-PLAT-PLUG-002、REQ-PLAT-PLUG-003、REQ-PLAT-PLUG-005、REQ-PLAT-PLUG-006 | — |
| 35 | PluginInspection | interface | 572 | PluginInspection | — | 1 条 |
| 36 | PluginInstallStatus | type | 580 | PluginInstallStatus | — | 5 条 |
| 37 | PluginMessageKey | type | 583 | PluginMessageKey | — | 3 条 |
| 38 | PluginInstallRequest | interface | 594 | PluginInstallRequest | — | 1 条 |
| 39 | PluginInstallOutcome | interface | 601 | PluginInstallOutcome | — | 5 条 |
| 40 | PluginInstaller | interface | 623 | PluginInstaller | REQ-PLAT-PLUG-004、REQ-PLAT-PLUG-006 | 5 条 |
| 41 | PluginRegistry | interface | 640 | PluginRegistry | — | 1 条 |
| 42 | PluginUninstallReport | interface | 648 | PluginUninstallReport | — | 1 条 |
| 43 | PluginUninstaller | interface | 658 | PluginUninstaller | — | 1 条 |
| 44 | PluginMixName | type | 673 | PluginMixName | REQ-PLAT-CTRL-005 | — |
| 45 | PLUGIN_MIX_NAMES | const | 729 | PluginMixNames | REQ-PLAT-CTRL-005 | — |
| 46 | isPluginMixName | function | 732 | IsPluginMixName | REQ-PLAT-CTRL-004、REQ-PLAT-CTRL-005 | — |
| 47 | ControlsPatchReport | interface | 735 | ControlsPatchReport | REQ-PLAT-CTRL-002 | — |
| 48 | ControlsPatcher | interface | 760 | ControlsPatcher | REQ-PLAT-CTRL-001、REQ-PLAT-CTRL-002、REQ-PLAT-CTRL-003、REQ-PLAT-CTRL-004、REQ-PLAT-CTRL-005、REQ-PLAT-CTRL-006、REQ-PLAT-CTRL-007 | — |
| 49 | CONTROLS_BACKUP_SUFFIX | const | 768 | CONTROLS_BACKUP_SUFFIX | REQ-PLAT-CTRL-006 | — |
| 50 | SII_TEXT_HEADER | const | 770 | SiiTextHeader | REQ-PLAT-CTRL-003 | — |
| 51 | ShellOpenConfig | interface | 777 | ShellOpenConfig | REQ-PLAT-OPEN-001 | — |
| 52 | ShellOpener | interface | 788 | ShellOpener | REQ-PLAT-OPEN-001、REQ-PLAT-OPEN-002、REQ-PLAT-OPEN-003 | — |
| 53 | VoicePrefs | interface | 803 | VoicePrefs | REQ-PLAT-VOICE-001 | — |
| 54 | SpeakRequest | interface | 813 | SpeakRequest | REQ-PLAT-VOICE-002 | — |
| 55 | PcVoice | interface | 828 | PcVoice | REQ-PLAT-PIPE-012、REQ-PLAT-VOICE-002、REQ-PLAT-VOICE-003、REQ-PLAT-VOICE-008 | — |
| 56 | VoiceSelection | type | 838 | VoiceSelection | REQ-PLAT-VOICE-004 | — |
| 57 | VoiceSelector | interface | 851 | VoiceSelector | REQ-PLAT-VOICE-004 | — |
| 58 | VoiceParamMapper | interface | 860 | VoiceParamMapper | REQ-PLAT-VOICE-005、REQ-PLAT-VOICE-006、REQ-PLAT-VOICE-007 | — |
| 59 | PiperPaths | interface | 921 | PiperPaths | REQ-PLAT-PIPER-EXE-001、REQ-PLAT-PIPER-EXE-002 | — |
| 60 | PiperEngineConfig | interface | 931 | PiperEngineConfig | REQ-PLAT-PIPE-001 | — |
| 61 | PiperEngine | interface | 962 | PiperEngine | REQ-PLAT-PIPE-001、REQ-PLAT-PIPE-002、REQ-PLAT-PIPE-003、REQ-PLAT-PIPE-004、REQ-PLAT-PIPE-005、REQ-PLAT-PIPE-006、REQ-PLAT-PIPE-007、REQ-PLAT-PIPE-008、REQ-PLAT-PIPE-009、REQ-PLAT-PIPE-010、REQ-PLAT-PIPE-011、REQ-PLAT-PIPE-012 | — |
| 62 | PiperProtocol | interface | 977 | PiperProtocol | REQ-PLAT-PIPE-004、REQ-PLAT-PIPE-005、REQ-PLAT-PIPE-006、REQ-PLAT-PIPE-008 | — |
| 63 | PiperTiming | interface | 987 | PiperTiming | REQ-PLAT-PIPE-010 | — |
| 64 | PlatformVoiceKind | type | 999 | PlatformVoiceKind | REQ-PLAT-FLAG-002、REQ-PLAT-WIN-001、REQ-PLAT-MAC-001 | — |
| 65 | SystemVoiceEngine | interface | 1002 | SystemVoiceEngine | REQ-PLAT-WIN-001、REQ-PLAT-WIN-006、REQ-PLAT-MAC-001、REQ-PLAT-MAC-008、REQ-PLAT-WIN-004、REQ-PLAT-MAC-002、REQ-PLAT-VOICE-008、REQ-PLAT-MAC-003、REQ-PLAT-MAC-004、REQ-PLAT-MAC-005、REQ-PLAT-MAC-006 | — |
| 66 | SayVoiceListParser | interface | 1012 | SayVoiceListParser | REQ-PLAT-MAC-002 | — |
| 67 | WindowsVoiceProtocol | interface | 1029 | WindowsVoiceProtocol | REQ-PLAT-WIN-003 | — |
| 68 | WindowsVoiceCommand | type | 1037 | WindowsVoiceCommand | REQ-PLAT-WIN-003、REQ-PLAT-WIN-006、REQ-PLAT-WIN-008 | — |
| 69 | WindowsVoiceHost | interface | 1054 | WindowsVoiceHost | REQ-PLAT-WIN-001、REQ-PLAT-WIN-002、REQ-PLAT-WIN-005、REQ-PLAT-WIN-007 | — |
| 70 | MacSystemVoice | interface | 1062 | MacSystemVoice | REQ-PLAT-MAC-001、REQ-PLAT-MAC-002、REQ-PLAT-MAC-003、REQ-PLAT-MAC-004、REQ-PLAT-MAC-005、REQ-PLAT-MAC-006、REQ-PLAT-MAC-007、REQ-PLAT-MAC-008 | — |
| 71 | WindowsSystemVoice | interface | 1087 | WindowsSystemVoice | REQ-PLAT-WIN-001、REQ-PLAT-WIN-002、REQ-PLAT-WIN-003、REQ-PLAT-WIN-004、REQ-PLAT-WIN-005、REQ-PLAT-WIN-006、REQ-PLAT-WIN-007、REQ-PLAT-WIN-008 | — |
| 72 | PcVoiceFactoryOptions | interface | 1097 | PcVoiceFactoryOptions | REQ-PLAT-FACTORY-001 | — |
| 73 | PcVoiceFactory | interface | 1115 | PcVoiceFactory | REQ-PLAT-FACTORY-001、REQ-PLAT-FACTORY-002 | — |
| 74 | PlatformCapabilities | interface | 1131 | PlatformCapabilities | REQ-PLAT-FLAG-001、REQ-PLAT-FLAG-002、REQ-PLAT-OPEN-001、REQ-PLAT-PROC-001、REQ-PLAT-PLUG-001、REQ-PLAT-RANGE-001、REQ-PLAT-PLUG-004、REQ-PLAT-PLUG-005、REQ-PLAT-WIN-001、REQ-PLAT-MAC-001 | — |
| 75 | PlatformServices | interface | 1152 | PlatformServices | REQ-PLAT-FLAG-001 | — |
| 76 | UnsupportedPlatformPolicy | type | 1169 | UnsupportedPlatformPolicy | REQ-PLAT-FLAG-001、REQ-PLAT-RANGE-002 | — |
| 77 | PlatformConfig | interface | 1176 | PlatformConfig | REQ-PLAT-FLAG-001 | 1 条 |
| 78 | PlatformFactory | interface | 1190 | PlatformFactory | REQ-PLAT-FLAG-001 | — |
| 79 | createPlatformServices | function | 1196 | NewPlatformServices | REQ-PLAT-FACTORY-001 | — |

## 3. REQ ↔ 接口 ↔ P1 ↔ P3 全量矩阵（72 条）

| REQ | 接口声明（Go 名） | P1-WP6 测试映射 | P3 计划 | 状态 |
|---|---|---|---|---|
| REQ-PLAT-FLAG-001 | PlatformKind(Go:PlatformKind)；PlatformInfo(Go:PlatformInfo)；PlatformErrorCode(Go:PlatformErrorCode)；PlatformError(Go:PlatformError)；Host(Go:Host)；PlatformCapabilities(Go:PlatformCapabilities)；PlatformServices(Go:PlatformServices)；UnsupportedPlatformPolicy(Go:UnsupportedPlatformPolicy)；PlatformConfig(Go:PlatformConfig)；PlatformFactory(Go:PlatformFactory) | `platform-darwin.test.ts › platform flags › reports macOS`、`platform-win32.test.ts › platform flags › reports Windows` | TBD-PLAT-FLAG-001 | ✅ |
| REQ-PLAT-FLAG-002 | PlatformInfo(Go:PlatformInfo)；PlatformVoiceKind(Go:PlatformVoiceKind)；PlatformCapabilities(Go:PlatformCapabilities) | 两个 platform flags 用例 | TBD-PLAT-FLAG-002 | ✅ |
| REQ-PLAT-DIR-001 | Env(Go:Env)；Host(Go:Host)；PlatformPaths(Go:PlatformPaths) | `platform-darwin.test.ts › userDataDir prefers CODRIVER_HOME / falls back to Application Support`、`platform-win32.test.ts › userDataDir uses LOCALAPPDATA / falls back to the home folder when LOCALAPPDATA is unset` | TBD-PLAT-DIR-001 | ✅ |
| REQ-PLAT-DIR-002 | Host(Go:Host)；PlatformPaths(Go:PlatformPaths) | `platform-win32.test.ts › documentsDir asks the registry and expands environment variables / replaces unknown variables with an empty string / falls back when the registry line is missing / falls back when reg fails`、`platform-darwin.test.ts › documentsDir is ~/Documents` | TBD-PLAT-DIR-002 | ✅ |
| REQ-PLAT-DIR-003 | Host(Go:Host)；PlatformPaths(Go:PlatformPaths) | darwin/win32 的 `defaultGameDocs` 用例 | TBD-PLAT-DIR-003 | ✅ |
| REQ-PLAT-DIR-004 | Path(Go:Path)；FileSystemPort(Go:FileSystemPort)；FileStat(Go:FileStat)；FileWriter(Go:FileWriter)；Host(Go:Host)；PlatformPaths(Go:PlatformPaths) | 全部目录用例（隐含） | TBD-PLAT-DIR-004 | ✅ |
| REQ-PLAT-GAME-001 | MapBuildPhaseLabel(Go:MapBuildPhaseLabel)；GameLocator(Go:GameLocator) | `platform-darwin.test.ts › isAtsDir rejects missing and incomplete folders / accepts a full macOS game folder`、`platform-win32.test.ts › isAtsDir accepts a folder with base_map.scs and bin/win_x64 / rejects a folder without bin/win_x64 / rejects undefined` | TBD-PLAT-GAME-001 | ✅ |
| REQ-PLAT-GAME-002 | MapBuildPhaseLabel(Go:MapBuildPhaseLabel)；GameLocator(Go:GameLocator) | `platform-darwin.test.ts › steamGameDirGuesses is the macOS Steam library folder` | TBD-PLAT-GAME-002 | ✅ |
| REQ-PLAT-GAME-003 | MapBuildPhaseLabel(Go:MapBuildPhaseLabel)；GameLocator(Go:GameLocator) | `platform-win32.test.ts › steamGameDirGuesses lists the two default Steam locations` | TBD-PLAT-GAME-003 | ✅ |
| REQ-PLAT-GAME-004 | Log(Go:Logger)；ATS_STEAM_APP_ID(Go:ATSSteamAppID)；ProcessResult(Go:ProcessResult)；ProcessSpec(Go:ProcessSpec)；SpawnSpec(Go:SpawnSpec)；ProcessRunner(Go:ProcessRunner)；MapBuildPhaseLabel(Go:MapBuildPhaseLabel)；GameLocator(Go:GameLocator) | `findGameDir` 共 10 个用例（darwin 6 / win32 4）：saved 命中、Steam 命中、Steam 未安装、Steam 抛 Error/非 Error 日志、mac 猜测命中、win 猜测命中、全失败 null、默认 noop 日志、`isInstalled=true` 但 `installDir` 无效 | TBD-PLAT-GAME-004 | ✅ |
| REQ-PLAT-GAME-005 | ATS_STEAM_APP_ID(Go:ATSSteamAppID)；MapBuildPhaseLabel(Go:MapBuildPhaseLabel)；GameLocator(Go:GameLocator)；SteamLocator(Go:SteamLocator) | `findGameDir (darwin)/(win32)` 组 | TBD-PLAT-GAME-005 | ✅ |
| REQ-PLAT-GAME-006 | MapBuildPhaseLabel(Go:MapBuildPhaseLabel)；GameLocator(Go:GameLocator) | `findGameDir returns the saved folder when valid`、`findGameDir returns a valid saved folder（win32）` | TBD-PLAT-GAME-006 | ✅ |
| REQ-PLAT-GAME-007 | PlatformErrorCode(Go:PlatformErrorCode)；MapBuildPhaseLabel(Go:MapBuildPhaseLabel)；SteamLocator(Go:SteamLocator)；SteamInstall(Go:SteamInstall)；SteamAppInfo(Go:SteamAppInfo)；SteamLocateErrorCode(Go:SteamLocateErrorCode)；SteamLocateError(Go:SteamLocateError)；SteamLocateConfig(Go:SteamLocateConfig)；SteamRegistryQuery(Go:SteamRegistryQuery) | `findGameDir` 组以 `vi.mock('steam-locate')` 覆盖**接口契约**（isInstalled/installDir 组合、抛错降级）；Steam 解析算法本身无 P1 测试（第三方依赖不在 coverage scope，mock 是正确边界）→ P3 TBD-PLAT-GAME-007a..g 必须新增（Go 版对 A/B/C 三段单测：注册表解析、VDF 解析、ACF 解析、manifest 缺失、目录不存在、Linux 候选顺序、steam.exe 校验）。 | TBD-PLAT-GAME-007 | ✅ |
| REQ-PLAT-PLUG-001 | GameProcessProbe(Go:GameProcessProbe)；PluginLayout(Go:PluginLayout)；PlatformCapabilities(Go:PlatformCapabilities) | darwin `uses the .app bundle plugins folder and dylib name`、win32 `uses bin/win_x64/plugins and the dll name` | TBD-PLAT-PLUG-001 | ✅ |
| REQ-PLAT-PLUG-002 | GameProcessProbe(Go:GameProcessProbe)；PluginLayout(Go:PluginLayout) | 同上两条 | TBD-PLAT-PLUG-002 | ✅ |
| REQ-PLAT-PLUG-003 | GameProcessProbe(Go:GameProcessProbe)；PluginLayout(Go:PluginLayout) | 同上 | TBD-PLAT-PLUG-003 | ✅ |
| REQ-PLAT-PLUG-004 | GameProcessProbe(Go:GameProcessProbe)；PluginInstaller(Go:PluginInstaller)；PlatformCapabilities(Go:PlatformCapabilities) | darwin 4 例（成功/无 quarantine/签名失败 Error/签名失败非 Error+默认 noop）、win32 `finalizePluginInstall does nothing on Windows` | TBD-PLAT-PLUG-004 | ✅ |
| REQ-PLAT-PLUG-005 | GameProcessProbe(Go:GameProcessProbe)；PluginLayout(Go:PluginLayout)；PlatformCapabilities(Go:PlatformCapabilities) | 插件路径用例中的换行断言（darwin LF / win32 CRLF） | TBD-PLAT-PLUG-005 | ✅ |
| REQ-PLAT-PLUG-006 | GameProcessProbe(Go:GameProcessProbe)；PluginLayout(Go:PluginLayout)；PluginInstaller(Go:PluginInstaller) | 插件安装用例（REQ-LAUNCH 侧） | TBD-PLAT-PLUG-006 | ✅ |
| REQ-PLAT-PROC-001 | SteamRegistryQuery(Go:SteamRegistryQuery)；GameProcessProbe(Go:GameProcessProbe)；PlatformCapabilities(Go:PlatformCapabilities) | darwin 2 例、win32 3 例（命中/未命中/命令失败） | TBD-PLAT-PROC-001 | ✅ |
| REQ-PLAT-CTRL-001 | ControlsPatcher(Go:ControlsPatcher) | darwin `finds controls.sii and controls_osx.sii in local and Steam profiles`、`returns an empty list when the game docs folder has no profile folders`、win32 `only patches controls.sii` | TBD-PLAT-CTRL-001 | ✅ |
| REQ-PLAT-CTRL-002 | ControlsPatchReport(Go:ControlsPatchReport)；ControlsPatcher(Go:ControlsPatcher) | `launcher-plugin.test.ts › keeps an up-to-date plugin and warns that the game is running`（skipped 分支）、`warns when the plugin file is busy because the game is running`（空文件列表提前返回） | TBD-PLAT-CTRL-002 | ✅ |
| REQ-PLAT-CTRL-003 | ControlsPatcher(Go:ControlsPatcher)；SII_TEXT_HEADER(Go:SiiTextHeader) | `launcher-plugin.test.ts › copies the plugin and enables the dashboard buttons in every profile`（notSii 文件未变） | TBD-PLAT-CTRL-003 | ✅ |
| REQ-PLAT-CTRL-004 | isPluginMixName(Go:IsPluginMixName)；ControlsPatcher(Go:ControlsPatcher) | `copies the plugin and enables...` 覆盖 plain / 已有 semantical / 非白名单 / 空 expr 四种 | TBD-PLAT-CTRL-004 | ✅ |
| REQ-PLAT-CTRL-005 | PluginMixName(Go:PluginMixName)；PLUGIN_MIX_NAMES(Go:PluginMixNames)；isPluginMixName(Go:IsPluginMixName)；ControlsPatcher(Go:ControlsPatcher) | 修补用例对 53 集合的抽样（engine/lighton/wipers/cruiectrl 命中，custom 不命中） | TBD-PLAT-CTRL-005 | ✅ |
| REQ-PLAT-CTRL-006 | ControlsPatcher(Go:ControlsPatcher)；CONTROLS_BACKUP_SUFFIX(Go:CONTROLS_BACKUP_SUFFIX) | `copies the plugin and enables...`（备份创建 + 既有备份不覆盖 + n=0 文件不变） | TBD-PLAT-CTRL-006 | ✅ |
| REQ-PLAT-CTRL-007 | ControlsPatcher(Go:ControlsPatcher) | `launcher-plugin.test.ts › logs a broken controls check instead of failing the start` | TBD-PLAT-CTRL-007 | ✅ |
| REQ-PLAT-OPEN-001 | ShellOpenConfig(Go:ShellOpenConfig)；ShellOpener(Go:ShellOpener)；PlatformCapabilities(Go:PlatformCapabilities) | darwin 3 例（open 调用参数+unref / 环境变量禁用 / spawn 抛错吞掉）、win32 3 例（cmd start 参数 / 环境变量禁用 / 抛错吞掉） | TBD-PLAT-OPEN-001 | ✅ |
| REQ-PLAT-OPEN-002 | ShellOpener(Go:ShellOpener) | darwin 2 例、win32 2 例 | TBD-PLAT-OPEN-002 | ✅ |
| REQ-PLAT-OPEN-003 | ShellOpener(Go:ShellOpener) | 上述用例（隐含） | TBD-PLAT-OPEN-003 | ✅ |
| REQ-PLAT-PIPER-EXE-001 | PiperPaths(Go:PiperPaths) | darwin/win32 各 2 例（env 覆盖 / 默认名） | TBD-PLAT-PIPER-EXE-001 | ✅ |
| REQ-PLAT-PIPER-EXE-002 | PiperPaths(Go:PiperPaths) | TTS 用例以 `os.tmpdir` spy 断言 outDir 创建 | TBD-PLAT-PIPER-EXE-002 | ✅ |
| REQ-PLAT-VOICE-001 | VoicePrefs(Go:VoicePrefs) | 所有 TTS speak 用例（rate/volume/voice 组合） | TBD-PLAT-VOICE-001 | ✅ |
| REQ-PLAT-VOICE-002 | SpeakRequest(Go:SpeakRequest)；PcVoice(Go:PcVoice) | tts-mac/tts-win 全部用例 | TBD-PLAT-VOICE-002 | ✅ |
| REQ-PLAT-VOICE-003 | PcVoice(Go:PcVoice) | `tts-mac › lists Piper models first, then the parsed system voices`、`tts-win › spawns PowerShell and lists the installed system voices after the Piper voices`、无可用源时列表只含另一来源的用例 | TBD-PLAT-VOICE-003 | ✅ |
| REQ-PLAT-VOICE-004 | VoiceSelection(Go:VoiceSelection)；VoiceSelector(Go:VoiceSelector) | 覆盖 Piper 命中/未知 Piper 名回退首个模型/系统语音/空字符串四类（tts-mac 与 tts-win） | TBD-PLAT-VOICE-004 | ✅ |
| REQ-PLAT-VOICE-005 | VoiceParamMapper(Go:VoiceParamMapper) | `tts-mac › spawns piper...`（rate 0 → `'1'`）、`reuses the piper process while model and rate stay the same`（rate 10 → `'0.6'`，rate 5 → 0.8）、`handles wavs with extra chunks...`（rate 5 → 0.8） | TBD-PLAT-VOICE-005 | ✅ |
| REQ-PLAT-VOICE-006 | VoiceParamMapper(Go:VoiceParamMapper) | `clamps out-of-range volumes and wav samples`（200→1.5×、−20→0×）、`leaves the wav untouched at 100 % volume`、`uses the selected system voice, clamps volume and retries a missing voice`（150→1.00、−20→0.00） | TBD-PLAT-VOICE-006 | ✅ |
| REQ-PLAT-VOICE-007 | VoiceParamMapper(Go:VoiceParamMapper) | `uses the selected system voice, clamps volume and retries a missing voice`（rate −10 → `'10'` 位置参数）、`reports an empty say stderr...`（rate 5 → 235 隐含） | TBD-PLAT-VOICE-007 | ✅ |
| REQ-PLAT-VOICE-008 | PcVoice(Go:PcVoice)；SystemVoiceEngine(Go:SystemVoiceEngine) | `tts-mac › refreshVoices picks up voices installed later`、`tts-win › refreshVoices asks PowerShell again` | TBD-PLAT-VOICE-008 | ✅ |
| REQ-PLAT-PIPE-001 | PiperEngineConfig(Go:PiperEngineConfig)；PiperEngine(Go:PiperEngine) | TTS 用例（outDir 创建、首次 speak 才 spawn piper） | TBD-PLAT-PIPE-001 | ✅ |
| REQ-PLAT-PIPE-002 | PiperEngine(Go:PiperEngine) | `has no Piper models when the piper executable is missing`、`has no Piper models when the voice folder cannot be read`、`tts-win › has no Piper voices when the executable is missing` | TBD-PLAT-PIPE-002 | ✅ |
| REQ-PLAT-PIPE-003 | ChildHandle(Go:ChildHandle)；PiperEngine(Go:PiperEngine) | `reuses the piper process while model and rate stay the same`、`replaces a piper process that has already exited` | TBD-PLAT-PIPE-003 | ✅ |
| REQ-PLAT-PIPE-004 | PiperEngine(Go:PiperEngine)；PiperProtocol(Go:PiperProtocol) | `spawns piper, plays the wav through afplay and scales the volume`（完整参数与选项断言）、`reuses...`（--length_scale 值） | TBD-PLAT-PIPE-004 | ✅ |
| REQ-PLAT-PIPE-005 | ByteHandler(Go:ByteHandler)；PiperEngine(Go:PiperEngine)；PiperProtocol(Go:PiperProtocol) | `parses wav paths split across stdout chunks`、`drops a wav path that arrives with no waiting caller`、`drops a wav when piper resolves with an empty path` | TBD-PLAT-PIPE-005 | ✅ |
| REQ-PLAT-PIPE-006 | PiperEngine(Go:PiperEngine)；PiperProtocol(Go:PiperProtocol) | `spawns piper...`（空白折叠断言 `'hello there\\n'`）、`works when piper has no stdin and no stdout streams` | TBD-PLAT-PIPE-006 | ✅ |
| REQ-PLAT-PIPE-007 | PiperEngine(Go:PiperEngine) | `survives piper stdin errors and process failures`、`ignores an error from a piper process that was already replaced` | TBD-PLAT-PIPE-007 | ✅ |
| REQ-PLAT-PIPE-008 | PiperEngine(Go:PiperEngine)；PiperProtocol(Go:PiperProtocol) | `handles wavs with extra chunks and with no data chunk`（含 LIST 额外块、无 data 块）、其余音量用例（标准 wav） | TBD-PLAT-PIPE-008 | ✅ |
| REQ-PLAT-PIPE-009 | PiperEngine(Go:PiperEngine) | `scales the volume`（50 → 样本减半）、`clamps out-of-range volumes and wav samples`（200 → 1.5× 且 ±32768 截断；−20 → 0）、`leaves the wav untouched at 100 % volume` | TBD-PLAT-PIPE-009 | ✅ |
| REQ-PLAT-PIPE-010 | EpochMilliseconds(Go:EpochMilliseconds)；Clock(Go:Clock)；PiperEngine(Go:PiperEngine)；PiperTiming(Go:PiperTiming) | `queues a second wav while one is playing and plays it later`（1s wav 后 1.3s 推进）、`handles wavs with extra chunks and with no data chunk`（0ms 队列） | TBD-PLAT-PIPE-010 | ✅ |
| REQ-PLAT-PIPE-011 | PiperEngine(Go:PiperEngine) | `urgent speech clears the queue and cuts in`、`drops a superseded non-urgent message when an urgent one arrives first`、`drops a wav when piper resolves with an empty path`、`queues a second wav...` | TBD-PLAT-PIPE-011 | ✅ |
| REQ-PLAT-PIPE-012 | PcVoice(Go:PcVoice)；PiperEngine(Go:PiperEngine) | 失败注入用例（进程 error/exit、坏 wav 无 data、播放 spawn 失败） | TBD-PLAT-PIPE-012 | ✅ |
| REQ-PLAT-WIN-001 | PlatformVoiceKind(Go:PlatformVoiceKind)；SystemVoiceEngine(Go:SystemVoiceEngine)；WindowsVoiceHost(Go:WindowsVoiceHost)；WindowsSystemVoice(Go:WindowsSystemVoice)；PlatformCapabilities(Go:PlatformCapabilities) | `spawns PowerShell and lists...`（创建即 spawn + 首条命令断言）、`speaks with a selected Piper model and plays the wav through PowerShell` | TBD-PLAT-WIN-001 | ✅ |
| REQ-PLAT-WIN-002 | WindowsVoiceHost(Go:WindowsVoiceHost)；WindowsSystemVoice(Go:WindowsSystemVoice) | `spawns PowerShell...`（完整参数/选项） | TBD-PLAT-WIN-002 | ✅ |
| REQ-PLAT-WIN-003 | WindowsVoiceProtocol(Go:WindowsVoiceProtocol)；WindowsVoiceCommand(Go:WindowsVoiceCommand)；WindowsSystemVoice(Go:WindowsSystemVoice) | 以 FakeChild 验证 TS 侧发送的 JSON 行（voices/play/文本），PowerShell 脚本本身在 mac 上不可执行（P6/CI 覆盖，见 §18 的 CLEANUP-PLAT-002） | TBD-PLAT-WIN-003 | ✅ |
| REQ-PLAT-WIN-004 | SystemVoiceEngine(Go:SystemVoiceEngine)；WindowsSystemVoice(Go:WindowsSystemVoice) | `spawns PowerShell and lists...`（正常 split + 空白块忽略） | TBD-PLAT-WIN-004 | ✅ |
| REQ-PLAT-WIN-005 | WindowsVoiceHost(Go:WindowsVoiceHost)；WindowsSystemVoice(Go:WindowsSystemVoice) | `reuses one PowerShell process for several messages`、`logs a PowerShell failure, drops the process and starts a fresh one`、`restarts PowerShell after it exits`、`swallows a PowerShell that cannot be spawned any more`、`works with a PowerShell process that has no stdin/stdout` | TBD-PLAT-WIN-005 | ✅ |
| REQ-PLAT-WIN-006 | SystemVoiceEngine(Go:SystemVoiceEngine)；WindowsVoiceCommand(Go:WindowsVoiceCommand)；WindowsSystemVoice(Go:WindowsSystemVoice) | `speaks with a system voice through PowerShell`、`sends an urgent system-voice message marked urgent`、`falls back to the default voice (no explicit voice) when the choice is empty`（无 voice 键）、`uses the first Piper voice...`（Piper 分派） | TBD-PLAT-WIN-006 | ✅ |
| REQ-PLAT-WIN-007 | WindowsVoiceHost(Go:WindowsVoiceHost)；WindowsSystemVoice(Go:WindowsSystemVoice) | `refreshVoices asks PowerShell again`、`spawns PowerShell and lists...` | TBD-PLAT-WIN-007 | ✅ |
| REQ-PLAT-WIN-008 | WindowsVoiceCommand(Go:WindowsVoiceCommand)；WindowsSystemVoice(Go:WindowsSystemVoice) | `speaks with a selected Piper model and plays the wav through PowerShell` | TBD-PLAT-WIN-008 | ✅ |
| REQ-PLAT-MAC-001 | PlatformVoiceKind(Go:PlatformVoiceKind)；SystemVoiceEngine(Go:SystemVoiceEngine)；MacSystemVoice(Go:MacSystemVoice)；PlatformCapabilities(Go:PlatformCapabilities) | `lists Piper models first...`、`refreshVoices picks up voices installed later`、`logs a failed say -v ?...`、`logs non-Error say failures through the default noop log` | TBD-PLAT-MAC-001 | ✅ |
| REQ-PLAT-MAC-002 | SystemVoiceEngine(Go:SystemVoiceEngine)；SayVoiceListParser(Go:SayVoiceListParser)；MacSystemVoice(Go:MacSystemVoice) | `lists Piper models first, then the parsed system voices`（注释剥离、长名、重复去重、无法匹配行忽略、空行） | TBD-PLAT-MAC-002 | ✅ |
| REQ-PLAT-MAC-003 | SystemVoiceEngine(Go:SystemVoiceEngine)；MacSystemVoice(Go:MacSystemVoice) | `speaks with say and plays the recorded aiff through afplay`、`uses the selected system voice, clamps volume and retries a missing voice`（含 -v 与重试参数）、`reports an empty say stderr as "say failed"`、`truncates a long say error to 200 characters` | TBD-PLAT-MAC-003 | ✅ |
| REQ-PLAT-MAC-004 | SystemVoiceEngine(Go:SystemVoiceEngine)；MacSystemVoice(Go:MacSystemVoice) | `handles a say process that cannot start or errors`（spawn 抛错）、`handles a say process that emits error and one that exits with null` | TBD-PLAT-MAC-004 | ✅ |
| REQ-PLAT-MAC-005 | SystemVoiceEngine(Go:SystemVoiceEngine)；MacSystemVoice(Go:MacSystemVoice) | `an urgent message kills the say process and skips the stale playback`（并发入队）、`uses the selected system voice...`（队列处理完） | TBD-PLAT-MAC-005 | ✅ |
| REQ-PLAT-MAC-006 | SystemVoiceEngine(Go:SystemVoiceEngine)；MacSystemVoice(Go:MacSystemVoice) | `an urgent message kills the say process and skips the stale playback`、`tolerates a say process that is already gone when interrupted` | TBD-PLAT-MAC-006 | ✅ |
| REQ-PLAT-MAC-007 | PlatformErrorCode(Go:PlatformErrorCode)；AudioPlayer(Go:AudioPlayer)；MacSystemVoice(Go:MacSystemVoice) | `stops the previous afplay when a new file starts`、`tolerates an afplay process that already finished`、`clears the player on afplay exit and error`、`ignores an afplay spawn failure`、`clears the current afplay player when it errors` | TBD-PLAT-MAC-007 | ✅ |
| REQ-PLAT-MAC-008 | SystemVoiceEngine(Go:SystemVoiceEngine)；MacSystemVoice(Go:MacSystemVoice) | `picks the first Piper voice for "best available"`、`uses the selected system voice...`、`speaks with say...` | TBD-PLAT-MAC-008 | ✅ |
| REQ-PLAT-FACTORY-001 | PcVoiceFactoryOptions(Go:PcVoiceFactoryOptions)；PcVoiceFactory(Go:PcVoiceFactory)；createPlatformServices(Go:NewPlatformServices) | tts-mac/tts-win 的构造用例（outDir 创建、say/PowerShell 创建即调用）、默认 noop 日志用例 | TBD-PLAT-FACTORY-001 | ✅ |
| REQ-PLAT-FACTORY-002 | PcVoiceFactory(Go:PcVoiceFactory) | 定时器/清理用例（`handles wavs...`、`drops a wav...` 隐含） | TBD-PLAT-FACTORY-002 | ✅ |
| REQ-PLAT-RANGE-001 | PlatformCapabilities(Go:PlatformCapabilities) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-PLAT-RANGE-001 | ✅ |
| REQ-PLAT-RANGE-002 | UnsupportedPlatformPolicy(Go:UnsupportedPlatformPolicy) | —（Go/P6 形态，见 TRACEABILITY 新增节） | TBD-PLAT-RANGE-002 | ✅ |

## 4. 结论与已知缺口

- REQ-PLAT gate C4 **100%**（69/69）；C5 **0 缺口**（92/92 方法纯度、15/15 数值 @units、@coords N/A）；C1 tsc PASS。
- 无 P1 直接测试的 REQ（接口已定义，P3 必补）：
  | REQ | 内容 | 接口承载 | 说明 |
  |---|---|---|---|
  | REQ-PLAT-GAME-007 | Steam 库发现 A/B/C 三段算法 | `SteamLocator` 等 | P1 只测 mock 接口契约；算法属第三方依赖（steam-locate），P3 必补 `TBD-PLAT-GAME-007a..g` |
  | REQ-PLAT-WIN-003（脚本部分） | PowerShell 常驻脚本本体 | `WindowsVoiceProtocol`/`WindowsVoiceHost` | P1 验证 TS 侧 JSON 行；脚本执行需 P6 Windows CI |

## 5. 平台差异与待定决策（Q-PLAT）

| 决策点 | 接口表达 | 现状/待定 |
|---|---|---|
| Linux 产品语义 | `PlatformKind/PlatformCapabilities/UnsupportedPlatformPolicy` | @pending Q-PLAT-01；Go 默认 `reject`，P5 可切 legacy fallback |
| 错误模型 | `PlatformErrorCode`（9 种）+ `PlatformError` | Go：每码一哨兵 error + errors.Is |
| Steam 找游戏 | `SteamLocator`（Arc A/B/C/D） | 规格见 JSDoc 与 REQ-PLAT-GAME-007 |
| 插件后处理 | `PluginCapabilities.pluginFinalize` | macOS quarantine+codesign（best-effort）；其他 none |
| 系统语音 | `PlatformVoiceKind` | Windows 常驻 PowerShell；macOS say/afplay 串行队列 |
| 音量/语速 | `VoiceParamMapper` | 精确公式/关键值在 JSDoc；Windows volume 原值不 clamp（Q-PLAT-05） |
| **单位别名依赖** | `export type { Fraction, Percent } from './protocol'` | 新增（P2-gate）：平台 TTS 与 wire settings 同单位；platform→protocol 边，protocol 不反向 import |

## 6. Go 机械翻译约定（P4 评审清单）

1. **命名**：接口/类型名 → Go 同名 PascalCase（§2 “Go 名”列为权威）。
2. **能力接口**：`FileSystemPort/ProcessRunner/Clock/AudioPlayer` 由平台实现包提供；`PlatformFactory.Create` 选择。
3. **单位类型**：`Fraction`/`Percent` 权威为 protocol 包（Go: protocol 包内 float64 别名）；platform 包 import 该别名，不重复声明。
4. **可空/字节**：`Nullable`/`Bytes`/`Milliseconds` 来自 libs。
5. **错误**：`PlatformErrorCode` → 哨兵 error + errors.Is；`PlatformError` → error struct。
6. **判别联合**：`PluginInstallStatus/VoiceSelection/WindowsVoiceCommand` → struct+Kind 枚举。
7. **回调/流**：`ByteHandler/FileWriter/ChildHandle/ByteStream` → Go 接口/channel 适配；@async/@stateful 为语义依据。
8. **坐标**：本域 N/A。

## 7. 维护方式

1. §1/§2/§3 由脚本从 platform.ts 的 `@req` + REQ-PLAT.md + TRACEABILITY-PLAT.md §2 生成；任何 REQ 未映射即报 ⚠。
2. 改 REQ/接口：先补/改 `@req/@pure 或 @stateful/@units`（**多 REQ 需写成多个 `@req` token**，gate C4 只识别单个 token），再重跑生成脚本与 `interface-gate --only=C4,C5`。
3. 跨文件类型只可 re-export 权威（protocol/libs）；新增同名声明会被 gate C2 拦截。
4. P3 起把 `TBD-PLAT-*` 换成实际 Go 测试名；P4 按 §6 核对。

## 8. P2-gate 记录（task-61 + task-108，2026-12-03）

### 8.1 C4 / C5 / C2 前后数字（platform 域）

| 检查 | 前 | 后 | 说明 |
|---|---|---|---|
| C4 @req | **64.2%（43/67）** missing 24 | **100%（69/69）** missing 0 | 24 个缺失全部来自 `@req` 多 ID token（以 `、` 连接，gate C4 tokenizer 只识别单 token）；已拆成独立 `@req` token 并补 REQ 引用 |
| C5 annotations | 0 缺口（92/92 purity、15/15 units、coords N/A） | **0 缺口**（同） | 保持；protocol re-export 未移除任何带 @units 的成员 |
| C2 duplicates（platform 参与） | 5 个名字：Fraction、Percent（+protocol）、Clock（+build/web）、FileSystemPort（+generator/plugin）、ProcessRunner（+generator） | **3 个名字**（仅跨域消费方）：Clock、FileSystemPort、ProcessRunner | platform+protocol 同名 **2→0** |
| C1 tsc --strict（14 文件） | PASS | **PASS** | protocol import 后无循环/类型错误 |

### 8.2 protocol re-export（platform.ts）

| 旧本地声明 | 新来源 | 影响 |
|---|---|---|
| `export type Fraction = number` | `export type { Fraction } from './protocol'`（并 import 作为本地约束） | 消除与 protocol 的同名不同权威；TTS/设置同单位 |
| `export type Percent = number` | `export type { Percent } from './protocol'` | 同上 |

依赖方向：**platform → libs + protocol**；protocol 只允许 import libs（不反向 import platform）。声明数 81→79（-2 本地别名），接口功能面不变。

### 8.3 校验命令

~~~bash
cd src
node scripts/interface-gate.mjs --report-only                 # C1 PASS；本域 C4 100%、C5 0 缺口
node scripts/interface-gate.mjs --json --report-only --only=C2,C4,C5
node_modules/.bin/tsc --noEmit --strict --skipLibCheck --target ES2022 \
  --module ESNext --moduleResolution bundler \
  ../docs/refactor/05-interfaces/platform.ts ../docs/refactor/05-interfaces/launcher.ts
~~~

### 8.4 结论

platform 域已满足 P2 接口门禁中属本域的部分：C4 100%、C5 0 缺口、C1 PASS，且与 protocol 的重复权威清零。C2 剩余 3 个名字均为**其他文件仍未迁移**的消费方（build/web/generator/plugin），非 platform 声明问题。

### 8.5 跨域残留（交接）

| 名字 | 文件 | 建议动作 |
|---|---|---|
| Clock | build.ts、web.ts | import platform.Clock 或改名 BuildClock/WebClock |
| FileSystemPort | generator.ts、plugin.ts（+ map.ts 的 FileStore） | import platform.FileSystemPort |
| ProcessRunner | generator.ts | import platform.ProcessRunner |

### 8.6 task-108 @req 补齐（REQ v0.2 新增 RANGE-001/002）

- **C4 前后**：前 required 69 / referenced 80 / missing 2（REQ-PLAT-RANGE-001/002，97.1%）→ 后 **69/69 = 100%**、missing 0。
- **标签落点**：RANGE-001 → PlatformCapabilities（平台能力矩阵/支持范围）；RANGE-002 → UnsupportedPlatformPolicy（Linux 显式未支持策略，禁止静默 Windows 回退）；文件头更新为 72 条 REQ 并附 C4 记录。
- **校验**：gate C1（tsc --strict，14 个接口文件）PASS；矩阵 72 行全部映射（0 未覆盖）；C5 保持 0 缺口。
- **追踪**：RANGE 无 P1 直接证据（P1 无 Linux 平台语义）；P3/P6 验收计划见 TRACEABILITY-PLAT §2.3。
