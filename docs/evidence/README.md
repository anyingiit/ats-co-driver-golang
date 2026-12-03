# Evidence — 真实遥测证据（P5 回归 / REQ-BUG-2 验收输入）

## bug2-bearing-samples.json

来源：用户本机游戏会话的插件日志 `~/Library/Application Support/ATS Co-Driver/logs/plugin.log`（1 Hz `snap` 帧，4892 条含 `truck.world.placement`）。**仅含用户自己的游戏遥测，不含任何游戏资产**。

用途：
1. 证明 session-172 的 REQ-BUG-2 根因：游戏 heading 是 LCC **格网北**方位，web 直接当 MapLibre 真北方位使用，缺子午线收敛角 γ。
2. P5 回归的黄金输入：同一组 `pos/rot` 帧，要求 Go 服务端下发的修正后 bearing 与 `trueBearing` 一致（直线样本残差 < 1.5°，见统计）。

字段：
- `pos`：游戏 ATS 坐标 [X, Z]；`rot0`：插件 JSON 的 `rot[0]`（SCS euler heading，0..1 圈）
- `gridHeading`：现有 web 公式 `((1 - rot0) * 360) % 360`
- `trueBearing`：相邻两帧 WGS84 位置的真实运动方位（@turf/bearing）
- `gammaMeasured`：该点"格网北方向"的真实方位（数值求收敛角）
- `gammaPredicted`：`n * (lng + 96)`，n = 0.6304776973154274（LCC 33°/45°，中央经线 −96°，来自 `src/packages/libs/map/projections.ts`）
- `deltaRaw` = trueBearing − gridHeading；`residualPredicted` = trueBearing − gridHeading − γ_predicted

关键统计（复现：`cd src && npx tsx scripts/extract-bug2-evidence.mts`）：

| 样本 | n | deltaRaw (mean±std) | residualPredicted (mean±std) |
|---|---|---|---|
| allSamples（含转弯） | 692 | −15.0479° ± 2.2808° | −0.0578° ± 2.1714° |
| straightSamples（直行） | 357 | **−14.9939° ± 0.6848°** | **0.0089° ± 0.3250°** |

结论：`true_bearing = grid_heading + n*(lng+96)` 把系统偏差从 −15° 降到 0.01°（直行样本 std 0.325°，为道路横向偏移/采样噪声）。γ_predicted 与数值法实测 γ 的相关系数 ≈ 1.000044。

## 其他证据（session-172 已有，未入库）

- 视频逐帧量测：t=700（81 mph, pitch 60）路线相对箭头 −25.9°，预测 −27.4°；竖屏低速 −20.9°，预测 −21.3°
- 箭头抖动复现（MapLibre 5.18.0）：容器高 791 → translateY ∈ [569,570] 239 帧翻转 113 次；`subpixelPositioning:true` → 恒 569.5，0 次翻转
