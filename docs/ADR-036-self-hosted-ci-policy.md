# ADR-036 自托管 CI 的贡献者边界与作弊风险控制

- 背景/用户裁决（2026-12-04）：自托管 runner 可以保留，但必须满足两点：
  1. **只有自己的代码更改才能走这条渠道**，不能为其他贡献者负担；
  2. CI 仍在必要时跑 macOS CI，同时**准许贡献者使用 GitHub 免费 CI 或自己的 CI，任选其一通过即可**；执行前必须检查第三方贡献者作弊风险。

## 现状核查（2026-12-04 实测）

| 项 | 实测结果 |
|---|---|
| 仓库协作者 | 只有 `anyingiit`（1 人） |
| 提交作者 | 176 个提交来自 `anyingiit`，其余 `*@local` 全部是本机自动化 agent 的本地身份 |
| Actions secrets | **无** |
| 默认 workflow token 权限 | `read`（不能写仓库） |
| 自托管 runner 作用域 | **仓库级**（不是组织级），仅本仓库可见 |
| 自托管 workflow 的触发 | `host-baseline.yml`、`realdata.yml` 都**没有** `pull_request` 触发 |
| fork PR 审批策略 | `first_time_contributors`（首次贡献者需手动批准）→ 已改为 `all_external_contributors` |
| 分支保护 | 已启用：1 人 review + **CODEOWNERS 强制** + 必需状态检查 |

## 作弊风险评估

**风险点：pwn request（最严重）**
如果自托管 workflow 有 `pull_request` 触发，外部 PR 可以直接在维护者的 Mac 上执行任意代码（读 `~/.ssh`、`~/.aws`、浏览器 cookie、游戏账号）。

**当前是否可被利用：不可。** 因为：
1. 两个 self-hosted workflow 都没有 `pull_request` 触发器；
2. 即使有人改了 workflow 文件加触发器，PR 只有在**被合并到 master 后**才会按新定义执行，而合并需要 CODEOWNERS 审批 + 分支保护。

**已加的纵深防御（三道）**：

1. **workflow 内运行时安检**（`host-baseline.yml` / `realdata.yml` 的第一步）：
   在 self-hosted 上拒绝 `pull_request` / `pull_request_target` 事件、拒绝非 `anyingiit/ats-co-driver-golang` 仓库、拒绝非 `refs/heads/master` 引用。即使 workflow 定义被偷偷改成有 PR 触发，这一层也会让 job 立即失败。
2. **fork PR 审批策略 = `all_external_contributors`**：任何来自 fork 的 PR 都要维护者批准后才跑 CI。
3. **CODEOWNERS + 分支保护**：`.github/`、`tests/scripts/`、`tests/coverage-exemptions.json`、`plugin-shim/`、`tests/plugin/` 的改动必须由 `@anyingiit` 审批。这直接封堵了「贡献者偷偷把门禁改松」的作弊路径。

## 贡献者路径（三条任选其一即可）

用户要求：准许贡献者用 GitHub 免费 CI 或自己的 CI，任选其一通过即可。

| 路径 | 怎么做 | 谁负担成本 |
|---|---|---|
| **A. GitHub 免费托管 CI**（推荐） | `contributor-ci.yml` 自动在 PR 上跑（ubuntu + windows + macos 全托管，不碰自托管） | GitHub 免费额度 |
| **B. 自己的 CI** | 本地跑 `go build ./... && go vet ./... && go test ./... -count=1`（与 CI 同一套命令），在 PR 描述里贴结果 | 贡献者自己 |
| **C. 维护者自托管 macOS** | 仅 `@anyingiit` 自己的提交 / 已合并到 master 的代码 | 维护者自己的机器 |

> **平台分工（2026-12-08 修正）**：`go build` / `go vet` 在三个托管平台都跑；行为测试与
> 依赖 `fakehost` 的插件测试只在 Unix 主机跑（`fakehost-build` 明确拒绝 Windows：
> `internal/ci/shim.go` 的 "unsupported host windows"），Windows 产品面由 `ci.yml` 的
> `windows-package` 交叉构建覆盖。100 % 覆盖率门禁在托管 macOS 上执行：部分平台分支
> 只在 macOS 可达，Linux 实测 99.76 %，而 `host-baseline` 已证明托管 macOS 无需安装
> 游戏即可达到 100 %。

### 关键设计：门禁不依赖「谁跑的」
所有门禁脚本都是**仓库内的 Go/脚本**，任何人（contributor-ci 的托管 runner、贡献者本机、维护者 Mac）跑都得到同样的判定。
CI 只是「谁来执行」不同，**判定逻辑只有一份**，因此「贡献者用自己 CI 通过」不等于「降低了标准」。

## 成本边界

- 自托管 runner 只服务 `@anyingiit` 的提交与 master 分支验证（用户要求 1）；
- 外部贡献者的 PR 走 `contributor-ci.yml`（全托管 runner），**永远不占用自托管机器**；
- `host-baseline.yml` 的 push 触发只对本仓库 master 生效，fork 的 push 不会触发（GitHub 语义天然隔离）。

## 后果

- 维护者保留「macOS 真机 + 真实游戏数据」这两条必须自托管的车道（ADR-033/034）；
- 外部贡献者不会因为等不到自托管资源而卡住，也不会给维护者带来机器负担；
- 作弊面被 CODEOWNERS + 分支保护 + 运行时安检三层封住。
