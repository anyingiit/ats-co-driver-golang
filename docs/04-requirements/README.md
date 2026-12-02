# 04 — 需求文档（P2 产物，P3/P4 的唯一实现依据）

> 状态：**骨架**（P1 未完成，P2 未正式启动）。每个产品行为都必须在此有 REQ 条目，且可追踪到测试。
> 规则：本目录文档达到"100% 详细"是 P2 门禁；P3 阶段的 clean-room 实现只能依据本目录 + `05-interfaces/` + 测试，不得查看原代码。

## 编写规范

1. **REQ ID**：`REQ-<域>-<编号>`，域划分见下表；一经分配不复用。
2. 每条 REQ 必须包含：
   - 行为描述（输入/输出/状态变化，含单位、坐标系、时区、取整/精度）
   - 触发条件与前置状态；错误/边界/降级行为
   - 平台差异（Windows/macOS/Linux）与默认值
   - 可验证验收（测试文件/用例名；P3 起为 Go 测试名）
   - 依据（原实现文件:行、session-172 证据、协议样本等）
3. 数据契约单列（HTTP/WS/文件/CLI schema），从原实现抽取，禁止概括性描述。
4. 每条 REQ 必须有 **至少一个** 测试覆盖；反向要求：P1 的每个测试都能映射到 REQ（覆盖矩阵 `TRACEABILITY.md`）。
5. 禁止"实现细节"泄漏过多到需求中：需求描述**外部可观察行为**；内部算法约束（如路网最短路算法、LCC 投影公式）单独放"算法规格"章节并给出公式与黄金样本。

## 域划分

| 域 | 前缀 | 覆盖 | 主要依据 |
|---|---|---|---|
| 启动器 | REQ-LAUNCH | 找游戏、装插件、controls 修补、打图流程、语音下载、setup 页面、启动 server | apps/codriver/launcher.ts、platform.ts |
| 平台 | REQ-PLAT | 用户目录、游戏目录发现、插件安装后处理、进程检测、开浏览器、PC 语音 | platform.ts |
| 服务端-遥测 | REQ-TEL | 插件连接/重连、43 channel 语义、帧率、状态快照、断线降级 | server.ts、codriver.cpp |
| 服务端-地图/瓦片 | REQ-MAP | GeoJSON→VT 瓦片、DLC 守卫、mapdata、/tiles、缓存 | server.ts、libs/map、generator |
| 服务端-路由导航 | REQ-NAV | 起终点解析、stops 排序、路线规划、进度、off-route、junction view、语音时机、ETA/时区/交付窗口/休息计划 | server.ts、apis/navigation、libs/map |
| 服务端-建议 | REQ-SUG | 加油/休息/修理建议、阈值、接受/忽略、Enter 上车点 | server.ts |
| 服务端-仪表盘协议 | REQ-UIAPI | 全部 HTTP API、WS 消息、settings/favourites/job-windows 持久化 | server.ts、web/app.js |
| Web UI | REQ-WEB | 地图渲染、相机、marker、40+ widget、主题、布局、搜索、连接页、设置 | web/app.js、widgets.js |
| 插件 | REQ-PLUG | SCS SDK 4 入口、channel/event/config 列表、input mix 53、HTTP/WS、日志、Win/POSIX | codriver.cpp、harness |
| 打图-parser | REQ-PARSER | .scs 读取、SII 文本/二进制、cityhash/gdeflate、输出 JSON schema、CLI | clis/parser |
| 打图-generator | REQ-GEN | graph/map/spritesheet/roundabouts/extra-labels 等子命令、输出格式、DLC guards、资源 | clis/generator |
| 构建/打包 | REQ-BUILD | Windows/macOS 产物布局、版本号单源、签名、安装/卸载、CI 矩阵 | build/* |
| 回归缺陷 | REQ-BUG | session-172 两个缺陷修复（见 03-known-defects.md） | evidence/ |
| 非功能 | REQ-NFR | 性能（启动/规划/瓦片/帧率）、内存、跨平台、可观测性、安全（仅本机/局域网） | 全项目 |

## 交付清单（P2 结束）

- [ ] `requirements/*.md` 全域完成，REQ 总数与测试映射 100%
- [ ] `05-interfaces/`：TypeScript 接口定义（100% 功能抽象）+ 接口索引 + 与 REQ 映射
- [ ] `TRACEABILITY.md`：REQ ↔ P1 测试 ↔ 接口 三方矩阵，无悬空项
- [ ] 当前语言（TS）重实现：在 `src2/`（新目录）按接口实现，通过 P1 全部测试（P2 门禁）
- [ ] 评审记录：与原实现逐模块对照，确认无遗漏行为
