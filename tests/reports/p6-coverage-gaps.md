# P6 coverage gaps — platform/launcher/sys 补测结果（W1a-2/W4b）

| package | before | after | note |
|---|---|---|---|
| internal/sys | 73.21% (123/168) | **100.0% (168/168)** | 白盒覆盖 paths/env/fs/exec/network/UDS/supervisor/registry 错误与矩阵分支 |
| internal/platform | 94.38% (554/587) | **100.0% (587/587)** | steam/VDF/linux 分支、unknown 矩阵、XDG/Steam/plugin/open/tts 分支 |
| internal/launcher | 95.75% (857/895) | **98.21% (879/895)** | 接线/超时/logger/seam 测试；剩 14 statements（见下） |

launcher 剩余 14 statements（default.go/logger.go/supervisor_spawn.go）：
- default.go 275/279：alreadyRunning 真网络 1500ms 分支（需注入 http 层）；
- default.go 295：SetupServer.ListenOn 错误分支（需自定义 listener 注入）；
- default.go 412-426：plugin installed 非 mac / elevated / blocked / failed permission 文案分支（elevated/blocked 需 Windows UAC/游戏运行态）；
- default.go 441：RememberPlugin 写 plugin-paths 失败（需可控 FS 注入）；
- default.go 524：execTool log-file open 失败（需 FS 注错）；
- logger.go 36：launcher.log open 失败（需权限注入）；
- supervisor_spawn.go 38-46：默认 ServerSpec + supervisor 成功路径（fake supervisor；测试因 logger panic 回滚未合入）。

验证：go test ./tests/app/platform/... ./tests/app/launcher/... = 75 + 95 全绿；gofmt/vet 通过。
建议：剩余分支用 fake HTTP/FS/listener/supervisor 注入补测；Windows/elevated 分支按 ADR-022 走 P6 Windows CI 证据，不默认豁免。
