# P5 UI evidence (scaffolding only)

状态：**P5-prep-3 脚手架占位**（task-166；未执行 Playwright/未安装浏览器/未生成基线）。

## 目录约定（p5-ui-regression-plan §10）

<pre>
docs/refactor/evidence/p5/ui/
  README.md                     # 本文件
  schema/run.schema.json        # 每用例 result.json schema（plan §10.1）
  device-matrix.json            # 视口/DPR 矩阵（plan §4.1）
  baselines/<os>/<browser>/<viewport>/<case>.png   # 截图基线（P5 首次执行后生成；当前仅目录）
  fixtures/                     # 夹具（P5 S2 生成；当前占位）
  runs/<runId>/<case>/{result.json,*.png,*.zip,*.jsonl}  # P5 执行证据
</pre>
runId = YYYYMMDD-HHmmss-<target>-<os>-<browser>（plan §10.2）；summary.json 每 run 汇总。

## 规则

- 基线只在人工审核后更新（UPDATE_SNAPSHOTS=1 仅 P5 owner/lead 本地执行；CI 不写基线）。
- 截图稳定性：mask 地图 canvas/随机 id/时钟；禁用动画；跨 OS 不比较；maxDiffPixelRatio=0.001。
- 证据体积：trace 仅失败/关键 BUG 用例；大文件（mini map）不入库，脚本可重建。
- 安全：不提交用户 PII；只读真实 map（@realmap nightly）；不联网。

## 脚手架入口

- src/scripts/p5/ui/playwright.config.ts：projects（chromium desktop/phone/tablet、firefox）、SwiftShader flags、trace/screenshot 目录。
- src/scripts/p5/ui/browser-harness.mjs：Go server + 假插件 WS + page diagnostics/performance。
- src/scripts/p5/ui/dom-contract.mjs：REQ-WEB §2.1 DOM id/顺序断言（优先复用 phase-3-web-tests dom-ids；缺省用内嵌有序清单）。
- src/scripts/p5/ui/visual-baseline.mjs：设备矩阵/基线命名/mask/阈值。
- src/scripts/p5/ui/specs/bug1-jitter.spec.ts、bug2-bearing.spec.ts：BUG-1/2 规格（默认 skip，P5_T1 设置 P5_UI_HARNESS_READY=1 后执行）。

## 依赖

Playwright（@playwright/test + 浏览器）尚未安装到本仓库；P5-T1 按 p5-ui 目录 package.json 锁定版本安装。本占位不修改 node_modules/package.json。
