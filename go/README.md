# Go 工程骨架与开发约定（P4-W0）

本文件是 P4 的包布局/依赖方向/测试约定定稿（ADR-022 D-P4-01）。注意：
Go module 根在**仓库根目录**（go.mod + cmd/ + internal/），本目录 go/README.md
是 W0 交付的约定文档占位（ADR-022 早期写作 go/README 的路径），不包含代码。

## 1. 包布局（ADR-022 定稿）

    cmd/ats-co-driver/          单二进制入口（子命令分派/--help/--version/panic recover）
    internal/version/           版本单一源（ldflags 注入）
    internal/logging/           slog 日志（HH:MM:SS / level）
    internal/cli/               子命令注册/flags/退出码
    internal/assets/            go:embed 静态资产 + manifest 校验
    internal/protocol/          插件/dashboard 线格式类型与 codec
    internal/libs/base/         assert/precon/错误模型/UID codec
    internal/libs/geom/         几何/折线/样条
    internal/libs/proj/         ATS/ETS2 LCC 正逆投影（ADR-017）
    internal/libs/rtree/        静态 R-tree + kNN（PointRBush 等价）
    internal/libs/jsonx/        bigint hex/ECMA 数字/确定性 JSON（ADR-008）
    internal/libs/ioutil/       FileSource/原子写/日志 writer
    internal/mapdata/           25 MapData + 10 DefData schema/loader/reviver
    internal/nav/               路线/进度/ETA/guidance/rest/trip（REQ-NAV）
    internal/parser/            hashfs/SII/BIN/PMG/PPD/DDS/sector/输出（REQ-PARSER）
    internal/generator/         GeoJSON/graph/roundabouts/spritesheet/12 命令（REQ-GEN）
    internal/platform/          路径/游戏发现/插件安装/进程/浏览器/TTS/GUI（REQ-PLAT）
    internal/launcher/          setup HTTP/5 步流程/地图构建/语音/交接/单实例（REQ-LAUNCH）
    internal/app/server/        server 组合根：config/startup/runtime/wiring/metrics
    internal/server/telemetry/  插件 ingest/43 channel/派生/10Hz state/pos（REQ-TEL）
    internal/server/routing/    路线编排/ADR-007 串行队列/进度/ETA/rest（REQ-NAV/UIAPI）
    internal/server/suggest/    needs/bestStop/建议生命周期/action prompts（REQ-SUG）
    internal/server/voice/      TTS director/短语/时机/sink
    internal/server/dashboard/  HTTP API/静态/瓦片/WS hub（REQ-UIAPI）
    internal/server/controls/   engine/refuel 状态机 + press/hold
    internal/server/persistence/ settings/favourites/job-windows 原子持久化
    internal/server/tiles/      geojson-vt/vt-pbf 等价/MVT/cache/ETag
    internal/plugin/            B2：C++ ABI shim + Go sidecar + IPC
    internal/build/             构建/打包/许可/manifest/可复现性（REQ-BUILD）
    third_party/                ADR-019 批准端口（cityhash/gdeflate）vendored + NOTICE
    tests/                      P3 测试（唯一验收面；P4 只把 RED 标记换成断言）

## 2. 依赖方向（无环）

    cmd -> cli -> {launcher, app/server, build}
    launcher/app-server -> {nav, parser, generator, mapdata, libs/*, platform, protocol, assets}
    server/* -> {nav, mapdata, tiles, protocol, libs/*, platform}
    libs/* -> 无业务依赖
    parser 与 generator 互不 import（generator 读 parser 写出的 JSON 文件）
    平台差异只用 build tags（windows/*_unix）与 platform.Kind

## 3. 命名与代码约定

- package 名短小写；internal/ 下不可被 clean-room 外部 import。
- 导出符号按 05-interfaces/server.ts 等接口文档一一对应；接口标识符可规范化（ADR-002），但字段/协议名不可改。
- 错误：sentinel + %w 包装；退出码按 cli-lifecycle（0 成功/2 用法/其他见 ADR-008）。
- 日志：slog；时间格式 HH:MM:SS；不允许在库代码里 os.Exit/panic（cmd 层 recover 除外）。
- 构建：GOFLAGS=-mod=readonly；go.mod/go.sum 只经 lead 批准变更；第三方依赖必须进 tests/scripts/deps-allowlist.txt（ADR-022 D-P4-04）。
- P4-W0 骨架：仅包声明/doc 注释/main 分发；不得添加业务逻辑；P3 测试保持 RED。

## 4. 测试与门禁

- P3 测试是规格（phase-4-plan D-P4-02）：P4 只能把 Require*Impl/marker 换成真实断言，可加 case/helper；禁止删/弱化 case/跳过。
- 常用命令（仓库根）：
      bash tests/scripts/cl-verify.sh                 # G1 静态：gofmt/vet/build/测试编译
      bash tests/scripts/cl-wp.sh W6 --expect-red     # 单 WP 红基线检查（P3/W0 阶段）
      bash tests/scripts/cl-wp.sh W6                  # 单 WP 测试（P4 后应绿）
      bash tests/scripts/gate-p4.sh --report-only     # W0 报告模式（G1-G8 占位）
      bash tests/scripts/gate-p4.sh --strict          # P4 完成门禁（后续 WP 填充）
- 覆盖率（P4 后）：internal/** + cmd 100% statements/lines/functions；block/branch >=95% + 豁免清单（D-P4-05）。
- 门禁脚本清单：cl-verify.sh / cl-wp.sh / gate-p4.sh（W0 交付骨架）；后续 W9 增补 gate-coverage / gate-fixtures / gate-handoff。

## 5. WP 与包/测试对应（phase-4-plan §1.1）

| WP | 内容 | 实现包 | 测试目录 |
|---|---|---|---|
| W1 | libs base/io/map/mapdata/jsonx/proj/rtree | internal/libs/*, internal/mapdata | tests/libs/... |
| W2 | navigation | internal/nav | tests/navigation/... |
| W3 | parser | internal/parser | tests/go/parser/... |
| W4 | generator | internal/generator | tests/go/generator/... |
| W5 | platform+launcher | internal/platform, internal/launcher | tests/app/platform, tests/app/launcher |
| W6 | server TEL/UIAPI/SUG | internal/app/server, internal/server/*, internal/protocol | tests/app/server, tests/app/suggest |
| W7 | plugin B2 | internal/plugin | tests/plugin/... |
| W8 | web/HTTP/WS wiring | internal/server/dashboard, internal/protocol, internal/assets | tests/web/... |
| W9 | build/CI + integration | internal/build, internal/cli, internal/assets, cmd | tests/build/... + 全量 |

## 6. 依赖 allowlist

- 标准库隐式允许。
- ADR-019 批准端口（cityhash/gdeflate）以 vendored 源码 + NOTICE 放 third_party/，不产生 go.mod require。
- 其他第三方库：先 lead/ADR 批准 -> 写入 tests/scripts/deps-allowlist.txt -> cl-verify 校验 go.mod 不出现未批准 module。
