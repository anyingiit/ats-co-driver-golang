# P6 coverage gaps — platform/launcher/sys 补测结果（最终）

| package | before | after |
|---|---|---|
| internal/sys | 73.21% (123/168) | 100.0% (168/168) |
| internal/platform（含 steam.go） | 94.38% (554/587) | 100.0% (587/587) |
| internal/launcher | 95.75% (857/895) | 100.0% (897/897) |

- launcher union：internal white-box + tests/app/... block max，897/897 statements；无剩余 Windows 专属豁免（blocked 文案通过 busy 分类真实执行）。
- tests/app/platform 75 + launcher 95 全绿；gofmt/vet PASS；无弱化测试。
- production 变更：DefaultConfig.Supervisor 改为 sys.Supervisor 接口 + ServerSupervisor 实现 Start/Stop 委托，行为不变。
