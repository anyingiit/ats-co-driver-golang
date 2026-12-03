# 05 — 接口定义（P2 产物）

> 状态：**骨架**（P2 未启动）。

## 目标

把产品的 **100% 功能**抽象成语言中立的接口（先用 TypeScript 声明表达），作为：
1. P2 当前语言（TS）重实现的依据；
2. P3/P4 Go 实现的依据（Go 接口与 TS 接口一一对应，`INTERFACE-MAP.md` 追踪）；
3. P5/P7 行为对照的检查表。

## 组织方式（拟）

```
05-interfaces/
├── platform.ts        // 平台差异接口：文件系统/进程/浏览器/语音
├── launcher.ts        // 启动流程接口
├── server.ts          // 服务端模块接口（telemetry/map/routing/suggest/voice/dashboard）
├── protocol.ts        // HTTP/WS/插件协议类型
├── domain.ts          // 路由/导航/停止点/建议等领域类型
├── parser.ts          // 打图 parser 接口
├── generator.ts       // 打图 generator 接口
├── plugin.ts          // 插件遥测/输入接口
└── INTERFACE-MAP.md   // 接口 ↔ REQ ↔ Go 接口 ↔ 实现文件
```

## 规则

- 接口按"可替换实现"粒度设计：每个可观测功能面一个接口；函数签名含单位/坐标系/错误模型。
- 接口不得泄漏 Node/浏览器特定类型（用中立类型：字节数组、字符串、数字、结构体）。
- 每个接口方法标注其 REQ 与 P1 测试证据。
- Go 侧同名接口必须能由该定义机械翻译（P4 评审检查）。
