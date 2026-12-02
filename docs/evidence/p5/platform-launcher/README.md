# P5 platform-launcher evidence (scaffolding only)

状态：**P5-prep-2 脚手架占位**（task-164；未执行任何 P5 回归）。

## 目录约定（按 p5-platform-launcher-regression-plan §9）

<pre>
evidence/p5/platform-launcher/
  README.md                    # 本文件
  schema/                      # 固定 JSON schema（脚手架阶段）
  fixtures/                    # 夹具生成后放这里（SHA256SUMS；P5 执行时生成，当前占位）
  cases/&lt;case&gt;/                # 每个用例：
    input.json                 # 输入（env/PATH/fixture/命令）
    baseline/{fs-manifest.jsonl,argv.jsonl,http.jsonl,audio.jsonl,logs.txt,exit.json}
    go/{同上}
    diff.json                  # tape-diff.mjs 输出
    verdict.json               # 判定
  real-data/{before-manifest,after-manifest,smoke.json}
</pre>

当前只提供 schema 与目录占位；P5 执行 S2/S3 时由
src/scripts/p5/platform/fixtures.mjs 生成夹具、由各录制器生成 tape。

## 生成工具

| 工具 | 输出 |
|---|---|
| src/scripts/p5/platform/shim-gen.mjs | PATH shim 目录 + shim.jsonl 记录（argv/cwd/env/exit） |
| src/scripts/p5/platform/fixtures.mjs | 临时 HOME/假 PATH/随机端口 + steam/game/voice/plugin/download 夹具 + manifest |
| src/scripts/p5/platform/fs-manifest.mjs | fs-manifest.jsonl（path/type/mode/size/sha256/jsonCanonicalHash） |
| src/scripts/p5/platform/tape-diff.mjs | 两份 tape 的 diff.json |
| src/scripts/p5/platform/process-trace.mjs | launcher/server 交接时序 trace.jsonl |

## Schema

- schema/shim-record.schema.json：shim JSONL 单行。
- schema/fs-manifest.schema.json：文件树条目。
- schema/process-trace.schema.json：进程时序事件。
- schema/tape-diff.schema.json：tape diff 报告。
- schema/verdict.schema.json：P5 判定（与 plan §9.2 对齐）。
- schema/fixtures.schema.json：夹具清单。

## 说明

- 本目录不存放真实游戏/用户数据；P5 执行时从只读真实路径复制到临时 HOME。
- 大 tape/wav 证据按 plan R18 使用 zstd/外置 + SHA256SUMS；当前占位不生成大文件。
- Windows 原生命令语义（reg/tasklist/System.Speech/UAC）需 E3 runner；macOS shim 只验证命令构造/argv/字符串层。
