# TRACEABILITY-PLUG — REQ-PLUG ↔ 测试 ↔ 源码 追踪矩阵

| 项目 | 值 |
|---|---|
| 状态 | 草案（P2 提前调研，2026-12-03，plugin agent）；**task-85 评审修订**：P1-019/020/021/018/017 状态见 §7 |
| 对应需求 | `docs/refactor/04-requirements/REQ-PLUG.md`（54 条功能 REQ + 8 条 CLEANUP/BUG 候选 = 62 条） |
| 规则 | 每条 REQ 至少 1 个测试映射；P1-WP9 的每条 harness 断言都能映射到 REQ；P3 起的 Go 测试名回填本表（TBD-PLUG-xxx 为计划 ID，P3 固化） |
| 测试证据 | `src/plugin/test/harness.cpp`（默认 134 项 + 独立进程模式 10/10/9 项）+ `src/plugin/test/coverage.sh`（llvm-cov：codriver.cpp 行 100%、函数 100%，见 `reports/wp-9-plugin.md`） |
| 假设修正 | 任务卡“HTTP /input 协议”：插件实际无该端点，press/hold 为 WS 文本帧（见 REQ-PLUG §0.3、CLEANUP-08） |

## 0. 口径与编号

- 主运行编号（main#N）来自 coverage 构建的默认 harness 运行（共 135 项断言：134 默认 + 1 项 destructor 覆盖 workaround；与 WP9 报告一致）。
- 独立进程模式：`ATS_HARNESS_MODE=home-fallback`（10 项）、`home-unset`（10 项）、`spawn-failure`（9 项）。
- COVR = `src/plugin/test/coverage.sh --min-lines 100`；行/函数覆盖数字来自 WP9 §1（498/498 行、62/62 函数；Windows 64 行在 POSIX 构建预处理掉）。
- HARN 断言文本中的动态数值（帧率毫秒数、日志字节数等）在表中按原样收录，复跑时允许数值变化。

## 1. P1-WP9 harness 断言 → REQ 映射

### 1.1 主运行（默认契约运行，135 项）

| # | 断言（HARN 输出文本） | 映射 REQ |
|---|---|---|
| 1 | dlopen succeeded | REQ-PLUG-001, REQ-PLUG-070 |
| 2 | exports present: scs_telemetry_init/shutdown, scs_input_init/shutdown | REQ-PLUG-001, REQ-PLUG-070 |
| 3 | fd-limit cap installed for the socket() failure test | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-002, REQ-PLUG-020, REQ-PLUG-052 |
| 4 | telemetry init returns ok when socket() fails (start_server gives up) | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-002, REQ-PLUG-020, REQ-PLUG-052 |
| 5 | plugin.log records the socket() failure | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-002, REQ-PLUG-020, REQ-PLUG-052 |
| 6 | the failed init still registered 43 channels | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-002, REQ-PLUG-020, REQ-PLUG-052 |
| 7 | scs_telemetry_init(9.9) returns SCS_RESULT_unsupported | REQ-PLUG-001 |
| 8 | scs_input_init(9.9) returns SCS_RESULT_unsupported | REQ-PLUG-001 |
| 9 | scs_telemetry_init(1.01) returns SCS_RESULT_ok | REQ-PLUG-002, REQ-PLUG-020, REQ-PLUG-052 |
| 10 | telemetry: game log callback got the 'telemetry ready' message | REQ-PLUG-002, REQ-PLUG-020, REQ-PLUG-052 |
| 11 | telemetry: registered 43 channels (expected 43) | REQ-PLUG-002, REQ-PLUG-020, REQ-PLUG-052 |
| 12 | telemetry: registered 4 events (expected 4) | REQ-PLUG-020, REQ-PLUG-002 |
| 13 | telemetry: world_placement/speed/fuel/game_time/navigation/job channels registered | REQ-PLUG-020, REQ-PLUG-002 |
| 14 | telemetry: channel value types + FLAG_no_value registrations correct | REQ-PLUG-020, REQ-PLUG-002 |
| 15 | telemetry: paused/started/configuration/gameplay events registered | REQ-PLUG-020, REQ-PLUG-002 |
| 16 | telemetry: fed 18/18 representative channel values | REQ-PLUG-021 |
| 17 | GET /state returns HTTP 200 JSON | REQ-PLUG-027, REQ-PLUG-036, REQ-PLUG-052 |
| 18 | GET /state: application/json + correct Content-Length (587 bytes) | REQ-PLUG-027, REQ-PLUG-036, REQ-PLUG-052 |
| 19 | state.game == "ats 1.8" (game_id + SDK game version) | REQ-PLUG-027, REQ-PLUG-036, REQ-PLUG-052 |
| 20 | state.paused is true before any started event | REQ-PLUG-027, REQ-PLUG-028, REQ-PLUG-023, REQ-PLUG-022, REQ-PLUG-021 |
| 21 | state.ch speed == 22.5 | REQ-PLUG-027, REQ-PLUG-028, REQ-PLUG-023, REQ-PLUG-022, REQ-PLUG-021 |
| 22 | state.ch fuel == 0.5 | REQ-PLUG-027, REQ-PLUG-028, REQ-PLUG-023, REQ-PLUG-022, REQ-PLUG-021 |
| 23 | state.ch game.time == 987654 | REQ-PLUG-027, REQ-PLUG-028, REQ-PLUG-023, REQ-PLUG-022, REQ-PLUG-021 |
| 24 | state.ch world_placement position+rotation rendered as JSON | REQ-PLUG-027, REQ-PLUG-028, REQ-PLUG-023, REQ-PLUG-022, REQ-PLUG-021 |
| 25 | state.ch parking_brake == true | REQ-PLUG-027, REQ-PLUG-028, REQ-PLUG-023, REQ-PLUG-022, REQ-PLUG-021 |
| 26 | GET /state after started event returns HTTP 200 | REQ-PLUG-027, REQ-PLUG-023, REQ-PLUG-024 |
| 27 | state.paused flips to false on the started event | REQ-PLUG-027, REQ-PLUG-023, REQ-PLUG-024 |
| 28 | state.cfg.truck rendered from the configuration event | REQ-PLUG-027, REQ-PLUG-023, REQ-PLUG-024 |
| 29 | state.cfg.job rendered from the configuration event | REQ-PLUG-027, REQ-PLUG-023, REQ-PLUG-024 |
| 30 | state.events contains the gameplay event | REQ-PLUG-027, REQ-PLUG-023, REQ-PLUG-024 |
| 31 | state.events gameplay attributes serialized (revenue/cargo.damage) | REQ-PLUG-027, REQ-PLUG-023, REQ-PLUG-024 |
| 32 | WS: early handshake before large configurations | REQ-PLUG-030, REQ-PLUG-031, REQ-PLUG-032 |
| 33 | WebSocket state frame below 64 KiB uses the 16-bit length header (880 bytes) | REQ-PLUG-030, REQ-PLUG-031, REQ-PLUG-032 |
| 34 | telemetry: channel callback delivered with a NULL value (unavailable) | REQ-PLUG-021, REQ-PLUG-028 |
| 35 | state.ch drops a channel marked unavailable | REQ-PLUG-021, REQ-PLUG-028 |
| 36 | state.cfg renders every scs_value_t type + JSON escaping | REQ-PLUG-022, REQ-PLUG-025 |
| 37 | indexed configuration attribute (index > 0) is skipped | REQ-PLUG-022, REQ-PLUG-025 |
| 38 | duplicate configuration id replaces the stored JSON (70924 byte state) | REQ-PLUG-024, REQ-PLUG-032 |
| 39 | gameplay event history capped at 20 then reset (state.events holds 2) | REQ-PLUG-026 |
| 40 | GET / serves <CODRIVER_HOME>/web/index.html (41 bytes) | REQ-PLUG-037 |
| 41 | GET / has text/html content type | REQ-PLUG-037 |
| 42 | GET /../secret rejected with HTTP 403 (path traversal guarded) | REQ-PLUG-037 |
| 43 | GET /missing.js returns HTTP 404 | REQ-PLUG-037 |
| 44 | GET mime types: 8/8 extensions map correctly | REQ-PLUG-038, REQ-PLUG-039, REQ-PLUG-037 |
| 45 | GET with a query string strips the query in serve_file | REQ-PLUG-038, REQ-PLUG-039, REQ-PLUG-037 |
| 46 | GET /big.txt streams a multi-chunk file (20000 bytes) | REQ-PLUG-036, REQ-PLUG-037, REQ-PLUG-039 |
| 47 | GET /ws without WebSocket headers falls back to static serving (404) | REQ-PLUG-036, REQ-PLUG-037, REQ-PLUG-039 |
| 48 | GET /state with a query string is served | REQ-PLUG-036, REQ-PLUG-037, REQ-PLUG-039 |
| 49 | WebSocket /ws handshake accepted (RFC 6455 accept key verified) | REQ-PLUG-030, REQ-PLUG-031, REQ-PLUG-060 |
| 50 | WebSocket: received 5 text frames with JSON state | REQ-PLUG-030, REQ-PLUG-031, REQ-PLUG-060 |
| 51 | WebSocket first frame is live state JSON (speed 22.5) | REQ-PLUG-030, REQ-PLUG-031, REQ-PLUG-060 |
| 52 | WebSocket state frame uses the 64-bit length header (70925 bytes) | REQ-PLUG-030, REQ-PLUG-031, REQ-PLUG-060 |
| 53 | WebSocket frame carries configuration + gameplay events | REQ-PLUG-030, REQ-PLUG-031, REQ-PLUG-060 |
| 54 | WebSocket push rate ~60 Hz (5 frames in 80.1 ms) | REQ-PLUG-030, REQ-PLUG-031, REQ-PLUG-060 |
| 55 | plugin survives abrupt WS client reset (no SIGPIPE process kill) | REQ-PLUG-030, REQ-PLUG-031, REQ-PLUG-060 |
| 56 | WS: reconnected for frame-variant checks | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 57 | WS: ping frame accepted | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 58 | WS: state stream continues after a ping frame | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 59 | WS: binary frame accepted | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 60 | WS: state stream continues after a binary frame | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 61 | WS: 16-bit-length frame accepted | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 62 | WS: state stream continues after a 16-bit-length frame | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 63 | WS: press without a quoted value is ignored | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 64 | WS: state stream continues after a malformed press | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 65 | WS: close frame sent | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 66 | server survives a WebSocket close frame | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 67 | WS: reconnected for the 64-bit incoming frame check | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 68 | WS: sent a 64-bit-length frame header | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 69 | server survives a 64-bit-length incoming frame | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 70 | WS: reconnected for the oversized frame check | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 71 | WS: sent a 5000-byte frame header | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 72 | server survives an oversized incoming frame | REQ-PLUG-033, REQ-PLUG-031, REQ-PLUG-032 |
| 73 | partial-request test: connected | REQ-PLUG-039 |
| 74 | partial HTTP request (EOF mid-header) handled | REQ-PLUG-039 |
| 75 | fd-limit cap installed and a connection queued for the accept() EMFILE test | REQ-PLUG-008, REQ-PLUG-009, REQ-PLUG-010 |
| 76 | server keeps serving after an accept() EMFILE | REQ-PLUG-008, REQ-PLUG-009, REQ-PLUG-010 |
| 77 | scs_input_init(1.00) returns SCS_RESULT_ok | REQ-PLUG-004, REQ-PLUG-040, REQ-PLUG-041 |
| 78 | input: register_device called | REQ-PLUG-004, REQ-PLUG-040, REQ-PLUG-041 |
| 79 | input: device type is semantical | REQ-PLUG-004, REQ-PLUG-040, REQ-PLUG-041 |
| 80 | input: device name "ats_codriver" uses [a-z0-9_] only | REQ-PLUG-004, REQ-PLUG-040, REQ-PLUG-041 |
| 81 | input: display name "ATS Co Driver" uses allowed characters (no '-') | REQ-PLUG-004, REQ-PLUG-040, REQ-PLUG-041 |
| 82 | input: 53 mixes registered (expected 53) | REQ-PLUG-004, REQ-PLUG-040, REQ-PLUG-041 |
| 83 | input: every mix name/display_name valid, unique, bool-typed | REQ-PLUG-004, REQ-PLUG-040, REQ-PLUG-041 |
| 84 | input: semantical mixes include light/activate/radioup | REQ-PLUG-004, REQ-PLUG-040, REQ-PLUG-041 |
| 85 | input: WebSocket reconnected for press commands | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 86 | input: sent {"press":"bogus"} (unknown mix) | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 87 | input: stream still alive after unknown mix | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 88 | input: unknown mix produces no input event | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 89 | input: sent {"press":"light","hold":200} over WS | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 90 | input: press event delivered within 1.5 s | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 91 | input: pressed mix is 'light' (index 5, value true) | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 92 | input: no spurious events while light is held | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 93 | input: release (value false) delivered after hold | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 94 | input: hold lasted ~200 ms (202 ms between press and release) | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 95 | input: no repeated events after release | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 96 | WS: reconnected for hold-policy checks | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 97 | WS: press without hold uses the default hold | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 98 | WS: state stream continues after a default-hold press | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 99 | WS: press with an over-long hold accepted | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 100 | WS: state stream continues after an over-long hold press | REQ-PLUG-034, REQ-PLUG-035, REQ-PLUG-042 |
| 101 | scs_input_shutdown completed without crash | REQ-PLUG-003, REQ-PLUG-008 |
| 102 | port 25555 released after scs_telemetry_shutdown | REQ-PLUG-003, REQ-PLUG-008 |
| 103 | re-init (SDK reload cycle): scs_telemetry_init(1.00) returns SCS_RESULT_ok | REQ-PLUG-003, REQ-PLUG-002, REQ-PLUG-008 |
| 104 | re-init: /state served again on the same port with retained telemetry | REQ-PLUG-003, REQ-PLUG-002, REQ-PLUG-008 |
| 105 | re-init: channels registered again (86 total) | REQ-PLUG-003, REQ-PLUG-002, REQ-PLUG-008 |
| 106 | repeated telemetry init while the server runs returns ok (start_server no-op) | REQ-PLUG-003, REQ-PLUG-002, REQ-PLUG-008 |
| 107 | repeated init re-registers channels (129 total) | REQ-PLUG-003, REQ-PLUG-002, REQ-PLUG-008 |
| 108 | re-init: port released after the second shutdown | REQ-PLUG-003, REQ-PLUG-002, REQ-PLUG-008 |
| 109 | bind-failure test: harness occupies port 25555 | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-020, REQ-PLUG-052 |
| 110 | telemetry init still returns ok when the port bind fails | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-020, REQ-PLUG-052 |
| 111 | unavailable channel skipped (42 of 43 channels registered) | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-020, REQ-PLUG-052 |
| 112 | plugin.log records the bind failure | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-020, REQ-PLUG-052 |
| 113 | plugin.log records the unavailable channel | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-020, REQ-PLUG-052 |
| 114 | scs_telemetry_shutdown after a failed bind does not crash | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-020, REQ-PLUG-052 |
| 115 | port 25555 is free again after the bind-failure cycle | REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-020, REQ-PLUG-052 |
| 116 | re-init: scs_input_init returns SCS_RESULT_ok after shutdown | REQ-PLUG-004, REQ-PLUG-040 |
| 117 | re-init: input device registered again | REQ-PLUG-004, REQ-PLUG-040 |
| 118 | re-init: scs_input_shutdown completed without crash | REQ-PLUG-004, REQ-PLUG-040 |
| 119 | scs_input_init maps a register_device failure to SCS_RESULT_generic_error | REQ-PLUG-004, REQ-PLUG-043 |
| 120 | failed input init did not register a device | REQ-PLUG-004, REQ-PLUG-043 |
| 121 | destructor body executed through its measured symbol offset (coverage workaround) | REQ-PLUG-005, REQ-PLUG-006 |
| 122 | dlclose succeeded (POSIX destructor runs) | REQ-PLUG-005, REQ-PLUG-006 |
| 123 | plugin.log written at <CODRIVER_HOME>/logs/plugin.log (75328 bytes) | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 124 | plugin.log: load line | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 125 | plugin.log: telemetry init line with game id/version | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 126 | plugin.log: truck configuration event logged | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 127 | plugin.log: gameplay event logged | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 128 | plugin.log: 1 Hz state snapshot lines | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 129 | plugin.log: input device registration succeeded | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 130 | plugin.log: press command logged | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 131 | plugin.log: unknown mix ignored safely | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 132 | plugin.log: missing hold defaults to 120 ms | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 133 | plugin.log: over-long hold clamped to 6000 ms | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 134 | plugin.log: telemetry shutdown line | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |
| 135 | plugin.log: unloaded line (POSIX destructor ran) | REQ-PLUG-050, REQ-PLUG-051, REQ-PLUG-052, REQ-PLUG-024, REQ-PLUG-026, REQ-PLUG-034, REQ-PLUG-042, REQ-PLUG-005 |

### 1.2 home-fallback 模式（10 项）

| # | 断言 | 映射 REQ |
|---|---|---|
| 1 | created <root>/web/index.html | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 2 | dlopen succeeded | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 3 | exports present: scs_telemetry_init/shutdown | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 4 | scs_telemetry_init(1.01) returns SCS_RESULT_ok | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 5 | GET /state served from the $HOME-based root | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 6 | GET / serves index.html from the $HOME-based root | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 7 | port 25555 released after shutdown | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 8 | dlclose succeeded (POSIX destructor runs) | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 9 | plugin.log created under the $HOME-based root (203 bytes) | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 10 | plugin.log has load/shutdown/unload lines | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |

### 1.3 home-unset 模式（10 项）

| # | 断言 | 映射 REQ |
|---|---|---|
| 1 | created <root>/web/index.html | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 2 | dlopen succeeded | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 3 | exports present: scs_telemetry_init/shutdown | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 4 | scs_telemetry_init(1.01) returns SCS_RESULT_ok | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 5 | GET /state served from the relative root | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 6 | GET / serves index.html from the relative root | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 7 | port 25555 released after shutdown | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 8 | dlclose succeeded (POSIX destructor runs) | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 9 | plugin.log created under the relative root (203 bytes) | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |
| 10 | plugin.log has load/shutdown/unload lines | REQ-PLUG-051, REQ-PLUG-006, REQ-PLUG-050, REQ-PLUG-005 |

### 1.4 spawn-failure 模式（9 项）

| # | 断言 | 映射 REQ |
|---|---|---|
| 1 | dlopen succeeded | REQ-PLUG-009, REQ-PLUG-010, REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-061 |
| 2 | exports present: scs_telemetry_init/shutdown | REQ-PLUG-009, REQ-PLUG-010, REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-061 |
| 3 | scs_telemetry_init(1.01) returns SCS_RESULT_ok | REQ-PLUG-009, REQ-PLUG-010, REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-061 |
| 4 | per-process thread limit reached (9212 parked threads) | REQ-PLUG-009, REQ-PLUG-010, REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-061 |
| 5 | connected while the thread limit is exhausted | REQ-PLUG-009, REQ-PLUG-010, REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-061 |
| 6 | server still serves after a failed client-thread spawn | REQ-PLUG-009, REQ-PLUG-010, REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-061 |
| 7 | port 25555 released after shutdown | REQ-PLUG-009, REQ-PLUG-010, REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-061 |
| 8 | dlclose succeeded | REQ-PLUG-009, REQ-PLUG-010, REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-061 |
| 9 | plugin.log written (262 bytes) | REQ-PLUG-009, REQ-PLUG-010, REQ-PLUG-007, REQ-PLUG-008, REQ-PLUG-061 |

## 2. REQ → 源码 → 测试 → 覆盖率 矩阵

> “P1 测试映射”列：main#N / mode / COVR / WP6 / WP7 / WP8 表示已有测试来源；⚠ 表示 P1 无直接断言（见 §3 缺口）。P3 列是计划 Go 测试 ID（P3 阶段固化为实际测试名）。

| REQ | 源码依据 | P1 测试映射 | 覆盖率 | P3 计划测试 | 状态 |
|---|---|---|---|---|---|
| REQ-PLUG-001 | PLUG:57-61,830,858 | main#1-2,7-8；COVR | ✅ | TBD-PLUG-001a/b | ✅ |
| REQ-PLUG-002 | PLUG:828-848 | main#3-16,103-107；COVR | ✅ | TBD-PLUG-002a/c | ✅ |
| REQ-PLUG-003 | PLUG:782-794,850-854 | main#101-108；COVR | ✅ | TBD-PLUG-003a/b | ✅ |
| REQ-PLUG-004 | PLUG:856-873 | main#77-84,116-120；COVR | ✅ | TBD-PLUG-004a/b | ✅ |
| REQ-PLUG-005 | PLUG:875-889 | main#121-122,135；COVR（destructor workaround） | ✅ | TBD-PLUG-005a | ✅ |
| REQ-PLUG-006 | PLUG:798-826,207-214 | main#103,121-135；mode home-* | ✅ | TBD-PLUG-006a/b | ✅ |
| REQ-PLUG-007 | PLUG:758-780,841-846 | main#3-6,109-115；mode spawn-failure#4-6 | ✅ | TBD-PLUG-007a/b | ✅ |
| REQ-PLUG-008 | PLUG:758-794,714-743 | main#101-108,109-115,76 | ✅ | TBD-PLUG-008a/b | ✅ |
| REQ-PLUG-009 | PLUG:157-203,675-743 | mode spawn-failure#4-8；main#101-108 | ✅ | TBD-PLUG-009a/b | ✅ |
| REQ-PLUG-010 | PLUG:525-548,675-712,782-794 | main#49-66,101-108 | ✅ | TBD-PLUG-010a/b | ✅ |
| REQ-PLUG-020 | PLUG:274-320,841-844 | main#11-16,111-113；COVR | ✅ | TBD-PLUG-020a/b | ✅ |
| REQ-PLUG-021 | PLUG:365-372 | main#16,34-35；COVR | ✅ | TBD-PLUG-021a/b | ✅ |
| REQ-PLUG-022 | PLUG:260-270,330-348 | main#22,24,36；COVR | ✅ | TBD-PLUG-022a | ✅ |
| REQ-PLUG-023 | PLUG:327,374-381 | main#9-10,20,26-27 | ✅ | TBD-PLUG-023a | ✅ |
| REQ-PLUG-024 | PLUG:322-324,374-392,416-418 | main#28-29,36-38,126；COVR | ✅ | TBD-PLUG-024a/b | ✅ |
| REQ-PLUG-025 | PLUG:350-363 | main#36-37；COVR | ✅ | TBD-PLUG-025a | ✅ |
| REQ-PLUG-026 | PLUG:325-327,393-402 | main#30-31,39,127 | ✅ | TBD-PLUG-026a | ✅ |
| REQ-PLUG-027 | PLUG:405-420 | main#17-33,36-38,49-53 | ✅ | TBD-PLUG-027a | ✅ |
| REQ-PLUG-028 | PLUG:405-420,745-756 | main#20-25,28-29,39,124-135 | ✅ | TBD-PLUG-028a | ✅ |
| REQ-PLUG-029 | PLUG:160-203,207,365-420 | main#34-39,121-135；COVR | ✅ | TBD-PLUG-029a | ✅ |
| REQ-PLUG-030 | PLUG:475-516,681-690 | main#47,49,52,56-72；COVR | ✅ | TBD-PLUG-030a | ✅ |
| REQ-PLUG-031 | PLUG:590-598,691-700 | main#50-55 | ✅ | TBD-PLUG-031a | ✅ |
| REQ-PLUG-032 | PLUG:590-598 | main#33,52；COVR | ✅ | TBD-PLUG-032a | ✅ |
| REQ-PLUG-033 | PLUG:642-673 | main#57-72 | ✅ | TBD-PLUG-033a/b | ✅ |
| REQ-PLUG-034 | PLUG:443-454,662-670 | main#63-64,85-100,130-133；COVR | ✅ | TBD-PLUG-034a/b | ✅ |
| REQ-PLUG-035 | PLUG:456-473 | main#88,89-95,96-100；COVR | ✅ | TBD-PLUG-035a | ✅ |
| REQ-PLUG-036 | PLUG:701-704 | main#17-25,36-38,48 | ✅ | TBD-PLUG-036a | ✅ |
| REQ-PLUG-037 | PLUG:614-640 | main#40-47；COVR | ✅ | TBD-PLUG-037a | ✅ |
| REQ-PLUG-038 | PLUG:600-612,236-243 | main#44；COVR | ✅ | TBD-PLUG-038a | ✅ |
| REQ-PLUG-039 | PLUG:675-712,681-683,701 | main#45,47,48,73-74；COVR | ✅ | TBD-PLUG-039a | ✅ |
| REQ-PLUG-040 | PLUG:856-871 | main#77-84,119-120；COVR | ✅ | TBD-PLUG-040a | ✅ |
| REQ-PLUG-041 | PLUG:424-434,861-862 | main#82-84 | ✅ | TBD-PLUG-041a | ✅ |
| REQ-PLUG-042 | PLUG:435-441,443-473 | main#89-100,130-133 | ✅ | TBD-PLUG-042a | ✅ |
| REQ-PLUG-043 | PLUG:456-473,856-873 | main#116-120；COVR | ✅ | TBD-PLUG-043a | ✅ |
| REQ-PLUG-050 | PLUG:212-225 | main#123-135；mode home-*；MACREP | ✅ | TBD-PLUG-050a | ✅ |
| REQ-PLUG-051 | PLUG:798-826 | main#123；mode home-fallback/home-unset | ✅ | TBD-PLUG-051a/b | ✅ |
| REQ-PLUG-052 | PLUG:825,835,777,763,774,778-779,843,379,390,401,450,453,691,699,754,852,869,873,878,887 | main#112-113,124-135 | ✅ | TBD-PLUG-052a | ✅ |
| REQ-PLUG-053 | PLUG:207-214 | main 无（region 缺口）；COVR | ⚠ | TBD-PLUG-053a | ⚠ |
| REQ-PLUG-060 | PLUG:120-132,550-577 | main#55；COVR | ✅ | TBD-PLUG-060a | ✅ |
| REQ-PLUG-061 | PLUG 全文 | HARN 全部 135 项 + 3 模式 | ✅ | TBD-PLUG-061a | ✅ |
| REQ-PLUG-062 | PLUG _WIN32 区间；WP9 §5.1 | P1 无法执行（WP9 豁免） | ⚠ P6 | TBD-PLUG-062a | ⚠ |
| REQ-PLUG-063 | PLUG:120-132 注释；WP9 §5.2 | 无（P6） | ⚠ P6 | TBD-PLUG-063a | ⚠ |
| REQ-PLUG-070 | Makefile；BUILD:9,83；MACREP | WP9 构建（COVR）；main#1 | ✅ | TBD-PLUG-070a | ✅ |
| REQ-PLUG-071 | Makefile；PLAT:171-190；MACREP | MACREP；WP6 测试 | ✅ | TBD-PLUG-071a | ✅ |
| REQ-PLUG-072 | LAUN:47,215-298；PLAT:150-195 | WP6 launcher-plugin 测试 | ✅（WP6） | TBD-PLUG-072a | ✅ |
| REQ-PLUG-073 | LAUN:234-298；PLAT:176-190 | WP6 部分；P2 补 hash 变更用例 | ⚠ | TBD-PLUG-073a | ⚠ |
| REQ-PLUG-074 | LAUN:215-226；PLAT:192-195；uninstall/installer | WP6 测试；WP10 shell smoke | ✅（WP6/WP10） | TBD-PLUG-074a | ✅ |
| REQ-PLUG-080 | SRV:66,608-665,1849-1893,2295-2345,2741-2815 | 插件侧 main#49-55,85-100；SRV 侧 WP7 | ✅ | TBD-PLUG-080a | ✅ |
| REQ-PLUG-081 | LAUN:106-210；PLAT:221-236 | WP6 launcher 测试 | ✅（WP6） | TBD-PLUG-081a | ✅ |
| REQ-PLUG-082 | WEB:849-897；SRV:2741-2815 | WEB WP8；插件 main#85-100 | ✅ | TBD-PLUG-082a | ✅ |
| REQ-PLUG-090 | PLUG:772；MACREP | MACREP 观测；无直接断言 | ⚠ | TBD-PLUG-090a | ⚠ |
| REQ-PLUG-091 | PLUG:681-690,772 | main#49,85-100（间接） | ✅ | TBD-PLUG-091a | ✅ |
| REQ-PLUG-092 | PLUG:614-640 | main#40-47 | ✅ | TBD-PLUG-092a | ✅ |
| REQ-PLUG-093 | PLUG:518-598,642-756 | main#52,54,76；mode spawn-failure | ✅ | TBD-PLUG-093a | ✅ |
| REQ-PLUG-CLEANUP-01 | PLUG:846；WP9 §6.1 | main#109-114（证据） | ⚠ 待决策 | TBD-PLUG-CL01 | ⚠ |
| REQ-PLUG-CLEANUP-02 | PLUG:736-741；WP9 §6.2 | mode spawn-failure#6（证据） | ⚠ 待决策 | TBD-PLUG-CL02 | ⚠ |
| REQ-PLUG-CLEANUP-03 | PLUG:322-327,405-420；WP9 §6.3 | main#38,52（证据） | ⚠ 待决策 | TBD-PLUG-CL03 | ⚠ |
| REQ-PLUG-CLEANUP-04 | PLUG:642-673；WP9 §6.4 | main#57-72 | ⚠ 待决策 | TBD-PLUG-CL04 | ⚠ |
| REQ-PLUG-CLEANUP-05 | PLUG:616-626；WP9 §6.5 | 无 | ⚠ 待决策 | TBD-PLUG-CL05 | ⚠ |
| REQ-PLUG-CLEANUP-06 | PLUG:525-548；WP9 §6.6 | main#101-108（间接） | ⚠ 待决策 | TBD-PLUG-CL06 | ⚠ |
| REQ-PLUG-CLEANUP-07 | PLUG:120-132；WP9 §6.7 | 无（P6） | ⚠ 待决策 | TBD-PLUG-CL07 | ⚠ |
| REQ-PLUG-CLEANUP-08 | 任务卡/PLUG 协议；WP9 §0.3 | 无 | ⚠ 文档修正 | TBD-PLUG-CL08 | ⚠ |

## 3. 覆盖缺口清单

### 3.1 REQ 无 P1 直接断言（P2/P3/P6 处理）

| REQ | 缺口 | 处理 |
|---|---|---|
| REQ-PLUG-053 | 日志文件不可写导致的 no-op 分支无法在共享环境稳定模拟（需要 root 不可写/磁盘满） | COVR 行覆盖已包含该行；P3 用可注入的“日志打开失败”替身测试（Go 版可注入 fs 错误） |
| REQ-PLUG-062 | 64 个 Windows 物理行在 macOS 无法编译/执行 | P6 CI Windows：Windows 版 harness + llvm-cov，或 clang-cl 交叉测量；WP9 §5.1 已登记行号区间 |
| REQ-PLUG-063 | Linux 构建/SIGPIPE 行为未验证 | P6 CI Linux；修复 CLEANUP-07 后补 RST 回归 |
| REQ-PLUG-090 | “绑定 127.0.0.1”无进程内断言（只能外部观测） | P6 建议 CI 用 lsof/netstat 检查；真实游戏 MACREP 已观测 |
| REQ-PLUG-073 | 安装后 hash 变更 → 覆盖 + 重新签名路径在 P1 WP6 未完整覆盖 | P2 补 launcher 单测（hash 不同 + codesign 调用断言） |
| CLEANUP-05/07/08 | 当前无测试（风险/文档候选，非现行契约） | 决策后再补 |

### 3.2 覆盖口径外的部分（属其它域）

| 内容 | 归属 | 说明 |
|---|---|---|
| SRV 连接/解析插件消息、重连、press 转发 | REQ-TEL / REQ-UIAPI（P1-WP7） | 本域只保证插件侧线上格式 |
| WEB press/action 与界面 | REQ-WEB（P1-WP8） | 插件侧只有 WS press 帧 |
| launcher 安装/controls 修补/权限提示文案 | REQ-LAUNCH / REQ-PLAT（P1-WP6） | 本域登记契约与依赖（REQ-PLUG-072/074/081） |
| 游戏内真实行为（mix 语义、配置事件序列、真实 /state） | REQ-PLUG Q1/Q12、P5 回归 | 需要真实游戏采样（MACREP 已有一次观测） |

### 3.3 llvm-cov 残余 region/branch（非行覆盖门禁项）

WP9 记录：行 100%、函数 100%，Regions 95.33%（29 未覆盖）、Branches 84.20%（61 未覆盖）。残余均为防御性路径（EINTR 重试、config 表满、固定长度 base64 padding、客户端中途断开、启动期 spawn 失败等），逐条列在 WP9 §5.3。P2/P6 若要求 branches 100%，可扩展 spawn-failure 模式并在 CI 建立 branch 门禁。

## 4. WP9 发现的缺陷/风险 → REQ 映射

| WP9 编号 | 现象 | REQ 候选 | 建议去向 |
|---|---|---|---|
| 缺陷 1 | server 启动失败仍报 telemetry ready | REQ-PLUG-CLEANUP-01（BUG 候选） | P2 决策；建议 P5 修 |
| 缺陷 2 | client 线程 spawn 失败无日志 | REQ-PLUG-CLEANUP-02 | P2 决策；建议 P5 修 |
| 风险 3 | config 属性/帧大小无上限 | REQ-PLUG-CLEANUP-03 | P2 决策上限 |
| 风险 4 | WS 宽松解析/4 KiB 上限 | REQ-PLUG-CLEANUP-04 | P2 决策契约 |
| 风险 5 | 静态 URL 250 字符截断 | REQ-PLUG-CLEANUP-05 | P6 可选修 |
| 风险 6 | 客户端注册表 64 上限 | REQ-PLUG-CLEANUP-06 | P4 Go 版设计规避 |
| 风险 7 | Linux SIGPIPE 缺失 | REQ-PLUG-CLEANUP-07 | P6 必修（若支持 Linux） |
| 文档 | “HTTP /input”假设错误 | REQ-PLUG-CLEANUP-08 | P2 接口文档修正 |

## 5. 未决问题

见 `REQ-PLUG.md §7` Q1–Q12（语义确认、ready 修复、大小上限、WS 收敛、端口、Windows 构建链、安装时机、game 字符串、事件时间、Linux 范围、符号链接、真实配置采样）。本表不重复。

## 6. 维护规则

1. P1 侧：任何 harness 断言增删改都必须同步更新 §1 表格与 §2 映射（WP9 的 coverage.sh 输出可作回归）。
2. P2 评审：对 §3 缺口与 §5 未决问题逐项给结论；结论写入 REQ 正文（不是本表）。
3. P3：按 §2 的 P3 计划 ID 建立 Go 测试，测试名包含 REQ ID；完成后把实际测试名替换 TBD 并打勾。
4. P4/P5：行为对照/回归证据（真实游戏插件日志、/state 抓包、RST/SIGPIPE 场景）回填本表“覆盖率/状态”列。
5. 本表与 `REQ-PLUG.md` 必须同批更新；任何一方单独变更视为不一致。

## 7. P2 评审修订状态（task-85，2026-12-03）

| 评审 ID | 严重度 | 裁定 | REQ-PLUG 处理 | 跨域/剩余 |
|---|---|---|---|---|
| P1-019 端口测试例外 | P1 | 产品固定 127.0.0.1:25555；CODRIVER_PLUGIN_WS（+CODRIVER_TEST_MODE=1）只注入 server 连接的插件目标，不改变插件监听 | §0.5/§1.1、REQ-PLUG-008/090 已补；Q5 关闭 | NFR 测试例外登记（NFR owner） |
| P1-020 events schema 权威 | P1 | 权威=REQ-PLUG §2.3 + REQ-PLUG-026（id/time/attr 开放对象） | §0.5/§2.2 权威声明+attr 表、§2.3 events 行已补 | UIAPI/TEL 改引用（UIAPI/TEL owner） |
| P1-021 ready 行契约 | P1 | 插件 game.log ready 是诊断（CLEANUP-01），非 server ready；server ready 权威=REQ-LAUNCH/ADR-013 | §0.5/§2.9.2、REQ-PLUG-002 已补边界 | LAUNCH/UIAPI 定义唯一 stdout 契约（LAUNCH owner） |
| P1-018 错误码/Go error | P1 | SDK 返回码=ABI return；P4 Go 返回 error、入口映射；CLI 退出码=ADR-013/REQ-BUILD | §2.11.1 新增映射表；REQ-PLUG-007/008 引用 | LAUNCH/PARSER/GEN/BUILD 汇总退出码表（lead 定） |
| P1-017 settings 双写 | P1 | settings 权威=REQ-UIAPI §2.2；插件不读写 settings | §0.5 声明 | WEB/UIAPI 删重复表（WEB/UIAPI owner） |

**仍待跨域**：NFR 测试例外、UIAPI/TEL events 引用、LAUNCH/UIAPI ready 行统一、退出码权威表进需求。
