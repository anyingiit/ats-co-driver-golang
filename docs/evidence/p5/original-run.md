# P5-B0 原实现可运行性记录

| 项目 | 值 |
|---|---|
| 任务 | P5-B0 / task-173 |
| 状态 | **原 TS 源码（node24 + tsx）与 dist 基线均启动成功**；Firefox 启动受 macOS sandbox 限制（见 §4） |
| 依据 | p5-ui-regression-plan §3.2（L2 启动）/§9.3；p5-platform-launcher-regression-plan §2.1（E1/E2） |

## 1. 原实现（TS 源码）启动

命令（临时 HOME + 真实 map 只读 symlink，随机端口）：

<pre>
cd ~/Workspace/ats-co-driver/src/packages/apps/codriver
export PATH=$HOME/.local/node24/bin:$PATH
CODRIVER_HOME=$TMP/home CODRIVER_PORT=$PORT CODRIVER_GAME_DOCS=$TMP/game_docs \
  CODRIVER_NO_BROWSER=1 node /Users/user_laptop/Workspace/ats-co-driver/src/node_modules/tsx/dist/cli.mjs server.ts
</pre>

结果（2026-12-03）：

- node24：**v24.23.0**；tsx：**4.20.6**；tsx CLI 路径 src/node_modules/tsx/dist/cli.mjs。
- 临时 HOME 内 map/parser、map/gen、map/sprites 指向真实 /Users/user_laptop/Library/Application Support/ATS Co-Driver/map（只读）；game_docs 为空 game.log.txt。
- ready：**4.14 s** 输出 ATS Co-Driver ready: open http://192.168.3.3:54203 on your phone/tablet。
- GET /api/meta：**200，3.05 ms**，body 含 bounds/mapMPerGameM=19.75531804889954/laneM=4.5。
- RSS：**57,600 KiB（约 56 MiB）**（启动后 /api/meta 时刻）。
- 无 native addon 错误（server 路径不需要 parser native；仍记录 addon hash 于 env-lock）。

## 2. dist 基线（供 T2/T3/T4）

- zip：dist/ATS-Co-Driver-1.0.4-macOS.zip（56,609,176 B，sha256 8318229e045c7976…）。
- 解压：/tmp/p5-dist/ATS Co-Driver 1.0.4/（**865 files / 178,780,499 B**；含 ATS Co-Driver.app、Uninstall command、README）。
- **含内置 Node runtime**：Contents/Resources/node/node = **v24.23.0**（Mach-O arm64）；app 内 Resources/app/server.mjs、launcher.mjs、tools/{parser,generator}.mjs、web/、maplibre/、piper/（piper + 4 dylibs + espeak-ng-data）、plugin/ats_codriver.dylib、native/{cityhash,gdeflate}.node。
- 快速可运行验证（内置 node + app server，临时 HOME + 真实 map）：
  - Contents/Resources/node/node Contents/Resources/app/server.mjs → ready **4.07 s**，/api/meta **200（3.0 ms）**，RSS **1,082,320 KiB（≈1.03 GiB）**。
  - 环境：CODRIVER_HOME/tmp、CODRIVER_GAME_DOCS/tmp、CODRIVER_PROGRAM_DIR/CODRIVER_WEB_DIR/CODRIVER_MAPLIBRE_DIR 指向 app 内路径。
- 基线可执行性：app bundle 内 server/launcher 可执行；dist 自身由 T2/T3/T4 直接复用（/tmp 为临时解压，若被清理按 §2 zip 重新解压）。

## 3. 资产 hash / 位置

见 docs/refactor/evidence/p5/env-lock.json（schema p5-env-lock/v1）。摘要：

| 资产 | 位置/值 |
|---|---|
| 真实 map | ~/Library/Application Support/ATS Co-Driver/map：parser 699 files/282,004,980 B；gen 2 files/71,208,778 B；sprites 4 files/2,635,006 B |
| map key hash | parser/usa-graph.json sha256 6619a992fc34b226…；gen/usa-map.geojson sha256 faecd5da4e50e7eb… |
| piper | dist app/piper（360 files/40,668,450 B）；piper sha256 9faced31caaea693…；libonnxruntime/libpiper_phonemize/libespeak-ng hash 见 env-lock |
| plugin dylib | dist app/plugin/ats_codriver.dylib sha256 c332d677769987f8…；**已安装用户目录内未找到同名 live dylib**（plugin-paths.txt 存在，T2 再核对安装状态） |
| 语音资产 | ~/Library/Application Support/ATS Co-Driver/voice/en_US-amy-medium.onnx 63,221,984 B sha256 cf9ccdec59f05ade…；同名 .json 6,289 B |
| golden | clean-room assets/golden/MANIFEST.json sha256 8ef76464c3628b08…（27,325 B）；主仓库 evidence/golden 由 W9 资产链维护 |
| native addons | trucksim-telemetry scsSDKTelemetry.node、parser cityhash.node/gdeflate.node（hash 见 env-lock） |

## 4. 阻塞/限制

1. **Firefox 启动失败**：Playwright Firefox 141.0 已下载（firefox-1490），firefox.launch() 超时，日志 sandbox_extension_issue_file_to_process failed ...；尝试 MOZ_DISABLE_CONTENT_SANDBOX/MOZ_DISABLE_SANDBOX 仍失败。Chromium 140.0.7339.16 about:blank 自检 PASS；P5 以 Chromium 为必过，Firefox 需 T1/runner 处理或登记为不可用（DOM-only 用例回退 Chromium/标记 skip）。
2. **WebKit 未安装**（plan 为尽力项；未下载/未自检）。
3. **npm prepare 噪音**：npm install --save-dev --package-lock-only 触发 husky prepare 失败（非致命）；@playwright/test 1.55.0 已安装并 pin 到 package.json/lock；lock 重写移除了 5 个旧依赖条目（terser/source-map-support 等），提交前请 review（本任务仅改 package.json/lock）。
4. plugin live 安装缺失（见 §3），T2 需确认真实插件路径；piper 仅 dist 内，用户 HOME 无替换；真实 map/voice 存在。
