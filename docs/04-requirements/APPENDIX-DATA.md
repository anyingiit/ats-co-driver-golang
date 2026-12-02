# APPENDIX-DATA — P4-M0 数据表附录（clean-room 必需）

| 项目 | 值 |
|---|---|
| 状态 | **P4-M0 交付（D-PG-08 / ADR-019；提取自 P1 原实现，只读）** |
| 编写 | 2026-12-03，generator agent（task-91） |
| 目的 | 把 P1 原实现中只存在于代码里的 9 类数据表/常量提取为**机器可读 + 人可读**附录，供 P4 clean-room Go 实现逐值复制；消除“P4 只能猜表”的阻塞 |
| 配套文件 | `05-interfaces/map-data-appendix.ts`（TS 常量 + `verifyAppendixData()` 自检；TS 与本文同源生成） |
| 权威需求 | REQ-PARSER-DEF-003/008、REQ-PARSER-BIN-022、REQ-GEN-030/034/068/080/097、REQ-MAP §2.2（DLC guard 表）；ADR-019（D-PG-08 硬前置） |
| 提取日期 | 2026-12-02T20:58:49.578Z（源文件 sha256 见 §12） |
| 消费方 | P4 Go 常量包（建议 `internal/mapdata/appendix.go` 或 `internal/parser/...` 数据文件）；P3 测试自检；P5 黄金对照 |
| 写作用域 | 本文件 + `05-interfaces/map-data-appendix.ts`（脚本不入库） |

## 1. 提取与自检方法

1. **只读提取**：`constants.ts` 采用 Node `tsx` 动态 import 取运行时值（避免手抄误差），`labels.ts`/`resources` 采用源码正则解析（switch 分组/数组），版本矩阵按源码常量与其分支行为提取；所有来源文件/行号见各节。
2. **同源生成**：`map-data-appendix.ts` 与本文的表格由同一份提取 JSON 生成（脚本位于 `/tmp`，不提交仓库；P4 增减数据须同时更新 TS 与本文）。
3. **自检**：TS 文件内 `verifyAppendixData()` 校验数量与交叉不变量；命令与结果：

```bash
cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext \
  --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/map-data-appendix.ts
# → 0 error

cd src && node --import tsx -e \
  "import('../docs/refactor/05-interfaces/map-data-appendix.ts').then(m => console.log(JSON.stringify((m.default??m).verifyAppendixData(), null, 2)))"
# → { ok: true, errors: [], counts: { ... } }
```

| 自检项（数量/不变量） | 期望 | 实测 |
|---|---|---|
| ATS guard 数（0..69 连续） | 70 | **70** |
| ATS scsSource→guard 映射 | 20 | **20** |
| ATS country_id→guard 映射 | 20 | **20** |
| ATS 可选 DLC（排除 SouthDakota） | 19 | **19** |
| ATS 空 guard（base + 未知新 DLC 策略） | [0]∪[58..69] | **0,58..69** |
| ETS2 guard 数（0..25） | 26 | **26** |
| ETS2 scsSource→guard 映射 | 15 | **15** |
| ETS2 可选 DLC（排除 HeartOfRussia） | 12 | **12** |
| ETS2 空 guard | [0] | **0** |
| company 分支后缀 / 无后缀 token | 83 / 27（case 110，无遗漏） | **83 / 27 / unaccounted=0** |
| dealer 品牌（显式+大写+首字母） | 13 | **13** |
| LaneSpeedClass 判定规则（末项 fallback） | 6 | **6** |
| sprite .mat 白名单 | 16 | **16** |
| ETS2 ISO_A2 映射 | 18 | **18** |
| sector item layout 键 | 32 | **32** |
| sign attribute 版本 | 1..6 | **1..6** |
| 支持格式版本 | hashfs v2 / sector 907 / ppd 25 / pmg 21 / DDS 78,91,88 | **全部一致** |

**结论：`verifyAppendixData()` → ok=true，errors=[]；所有表与 P1 实现逐值一致（提取方式见上）。**

## 2. ATS DLC / guard 表（REQ-GEN-030/054/080、REQ-MAP §2.2）

**来源**：`src/packages/libs/map/constants.ts:4`（enum）、`:100`（guard 表）、`:177`（country→guard）、`:211`（scs→guard）
**用途**：地图元素 DLC guard 赋值（parser def）、generator DLC 过滤/ferry guard、achievements guard 计算。
**消费方**：`generator.ts` DlcGuardCatalogView / `parser.ts` DlcGuardResolver / REQ-PARSER-DEF-003、REQ-GEN-030/054/080。
**样例**：guard `6` → `[Washington, Oregon]`；`dlc_tx.scs` → guard `20`；country `Colorado` → id `7`、guard `13`。

### 2.1 ATS DLC 枚举与显示名（0-based；共 20，其中可选 19）

| id | DLC 枚举名 | 显示名 | 可选 |
|---|---|---|---|
| 0 | `Arizona` | `Arizona` | ✅ |
| 1 | `Arkansas` | `Arkansas` | ✅ |
| 2 | `Colorado` | `Colorado` | ✅ |
| 3 | `Idaho` | `Idaho` | ✅ |
| 4 | `Illinois` | `Illinois` | ✅ |
| 5 | `Iowa` | `Iowa` | ✅ |
| 6 | `Kansas` | `Kansas` | ✅ |
| 7 | `Louisiana` | `Louisiana` | ✅ |
| 8 | `Missouri` | `Missouri` | ✅ |
| 9 | `Montana` | `Montana` | ✅ |
| 10 | `Nebraska` | `Nebraska` | ✅ |
| 11 | `Nevada` | `Nevada` | ✅ |
| 12 | `NewMexico` | `New Mexico` | ✅ |
| 13 | `Oklahoma` | `Oklahoma` | ✅ |
| 14 | `Oregon` | `Oregon` | ✅ |
| 15 | `SouthDakota` | — | ❌ |
| 16 | `Texas` | `Texas` | ✅ |
| 17 | `Utah` | `Utah` | ✅ |
| 18 | `Washington` | `Washington` | ✅ |
| 19 | `Wyoming` | `Wyoming` | ✅ |

### 2.2 ATS guard → 所需 DLC 集合（70 条；空数组 = 恒可用）

| guard | DLC 集合 | # |
|---|---|---|
| 0 | （空：base map / 未知新 DLC） | 0 |
| 1 | `Nevada` | 1 |
| 2 | `Arizona` | 1 |
| 3 | `NewMexico` | 1 |
| 4 | `Oregon` | 1 |
| 5 | `Washington` | 1 |
| 6 | `Washington`, `Oregon` | 2 |
| 7 | `Utah` | 1 |
| 8 | `Utah`, `NewMexico` | 2 |
| 9 | `Idaho` | 1 |
| 10 | `Idaho`, `Oregon` | 2 |
| 11 | `Idaho`, `Utah` | 2 |
| 12 | `Idaho`, `Washington` | 2 |
| 13 | `Colorado` | 1 |
| 14 | `Colorado`, `NewMexico` | 2 |
| 15 | `Colorado`, `Utah` | 2 |
| 16 | `Wyoming` | 1 |
| 17 | `Wyoming`, `Colorado` | 2 |
| 18 | `Wyoming`, `Idaho` | 2 |
| 19 | `Wyoming`, `Utah` | 2 |
| 20 | `Texas` | 1 |
| 21 | `Texas`, `NewMexico` | 2 |
| 22 | `Montana` | 1 |
| 23 | `Montana`, `Idaho` | 2 |
| 24 | `Montana`, `Wyoming` | 2 |
| 25 | `Oklahoma` | 1 |
| 26 | `Oklahoma`, `Colorado` | 2 |
| 27 | `Oklahoma`, `NewMexico` | 2 |
| 28 | `Oklahoma`, `Texas` | 2 |
| 29 | `Kansas` | 1 |
| 30 | `Kansas`, `Colorado` | 2 |
| 31 | `Kansas`, `Oklahoma` | 2 |
| 32 | `Nebraska` | 1 |
| 33 | `Nebraska`, `Colorado` | 2 |
| 34 | `Nebraska`, `Kansas` | 2 |
| 35 | `Nebraska`, `Wyoming` | 2 |
| 36 | `Arkansas` | 1 |
| 37 | `Arkansas`, `Oklahoma` | 2 |
| 38 | `Arkansas`, `Texas` | 2 |
| 39 | `Missouri` | 1 |
| 40 | `Missouri`, `Arkansas` | 2 |
| 41 | `Missouri`, `Kansas` | 2 |
| 42 | `Missouri`, `Nebraska` | 2 |
| 43 | `Missouri`, `Oklahoma` | 2 |
| 44 | `Iowa` | 1 |
| 45 | `Iowa`, `Missouri` | 2 |
| 46 | `Iowa`, `Nebraska` | 2 |
| 47 | `Louisiana` | 1 |
| 48 | `Louisiana`, `Arkansas` | 2 |
| 49 | `Louisiana`, `Texas` | 2 |
| 50 | `Illinois` | 1 |
| 51 | `Illinois`, `Iowa` | 2 |
| 52 | `Illinois`, `Missouri` | 2 |
| 53 | `SouthDakota` | 1 |
| 54 | `SouthDakota`, `Iowa` | 2 |
| 55 | `SouthDakota`, `Montana` | 2 |
| 56 | `SouthDakota`, `Nebraska` | 2 |
| 57 | `SouthDakota`, `Wyoming` | 2 |
| 58 | （空：base map / 未知新 DLC） | 0 |
| 59 | （空：base map / 未知新 DLC） | 0 |
| 60 | （空：base map / 未知新 DLC） | 0 |
| 61 | （空：base map / 未知新 DLC） | 0 |
| 62 | （空：base map / 未知新 DLC） | 0 |
| 63 | （空：base map / 未知新 DLC） | 0 |
| 64 | （空：base map / 未知新 DLC） | 0 |
| 65 | （空：base map / 未知新 DLC） | 0 |
| 66 | （空：base map / 未知新 DLC） | 0 |
| 67 | （空：base map / 未知新 DLC） | 0 |
| 68 | （空：base map / 未知新 DLC） | 0 |
| 69 | （空：base map / 未知新 DLC） | 0 |

> 说明：58..69 为 ATS 1.61 新增但 P1 不认识的新 DLC guard，P1 按空集合处理（恒可用）——P4 必须保持同语义，游戏更新后需重新提取。

### 2.3 ATS .scs 文件名 → guard（20 条）

| .scs | guard |
|---|---|
| `base_map.scs` | 0 |
| `dlc_nevada.scs` | 1 |
| `dlc_arizona.scs` | 2 |
| `dlc_co.scs` | 13 |
| `dlc_id.scs` | 9 |
| `dlc_nm.scs` | 3 |
| `dlc_or.scs` | 4 |
| `dlc_tx.scs` | 20 |
| `dlc_ut.scs` | 7 |
| `dlc_wa.scs` | 5 |
| `dlc_ks.scs` | 29 |
| `dlc_mt.scs` | 22 |
| `dlc_ok.scs` | 25 |
| `dlc_wy.scs` | 16 |
| `dlc_ne.scs` | 32 |
| `dlc_ar.scs` | 36 |
| `dlc_mo.scs` | 39 |
| `dlc_ia.scs` | 44 |
| `dlc_la.scs` | 47 |
| `dlc_il.scs` | 50 |

### 2.4 ATS country_id ↔ guard（20 条）

| country 枚举名 | country_id | guard |
|---|---|---|
| `Arizona` | 3 | 2 |
| `Arkansas` | 19 | 36 |
| `California` | 1 | 0 |
| `Colorado` | 7 | 13 |
| `Idaho` | 13 | 9 |
| `Illinois` | 14 | 50 |
| `Iowa` | 21 | 44 |
| `Kansas` | 17 | 29 |
| `Lousiana` | 22 | 47 |
| `Missouri` | 26 | 39 |
| `Montana` | 27 | 22 |
| `Nebraska` | 18 | 32 |
| `Nevada` | 2 | 1 |
| `NewMexico` | 31 | 3 |
| `Oklahoma` | 36 | 25 |
| `Oregon` | 37 | 4 |
| `Texas` | 43 | 20 |
| `Utah` | 44 | 7 |
| `Washington` | 47 | 5 |
| `Wyoming` | 50 | 16 |

> 不变量：California=guard 0（空集合特例）；其余 country 的 guard 必须是 singleton 集合（P1 有 assert）；P4 自检同规则。

## 3. ETS2 DLC / guard 表（REQ-GEN-030/068、REQ-MAP §2.2）

**来源**：`constants.ts:248`（enum 未导出，按源码成员顺序重建）、`:302`（guards）、`:331`（scs）。
**用途**：ETS2 地图元素 guard、ferry guard 求交（`ferryToFeature`）、DLC 过滤。
**样例**：guard `5` → `[Italia, ViveLaFrance]`；`dlc_east.scs` → guard `1`；`HeartOfRussia` 在 enum 中但不可选（guard 13/14 保留）。

### 3.1 ETS2 DLC 枚举与显示名（共 13，可选 12；HeartOfRussia 不可选）

| id | DLC 枚举名 | 显示名 | 可选 |
|---|---|---|---|
| 0 | `GoingEast` | `Going East!` | ✅ |
| 1 | `Scandinavia` | `Scandinavia` | ✅ |
| 2 | `ViveLaFrance` | `Vive la France!` | ✅ |
| 3 | `Italia` | `Italia` | ✅ |
| 4 | `BeyondTheBalticSea` | `Beyond the Baltic Sea` | ✅ |
| 5 | `RoadToTheBlackSea` | `Road to the Black Sea` | ✅ |
| 6 | `Iberia` | `Iberia` | ✅ |
| 7 | `WestBalkans` | `West Balkans` | ✅ |
| 8 | `HeartOfRussia` | — | ❌ |
| 9 | `Krone` | `Krone Trailer Pack` | ✅ |
| 10 | `Feldbinder` | `Feldbinder Trailer Pack` | ✅ |
| 11 | `Greece` | `Greece` | ✅ |
| 12 | `NordicHorizons` | `Nordic Horizons` | ✅ |

### 3.2 ETS2 guard → DLC 集合（26 条）

| guard | DLC 集合 | # |
|---|---|---|
| 0 | （空：base map） | 0 |
| 1 | `GoingEast` | 1 |
| 2 | `Scandinavia` | 1 |
| 3 | `ViveLaFrance` | 1 |
| 4 | `Italia` | 1 |
| 5 | `Italia`, `ViveLaFrance` | 2 |
| 6 | `BeyondTheBalticSea` | 1 |
| 7 | `BeyondTheBalticSea`, `GoingEast` | 2 |
| 8 | `BeyondTheBalticSea`, `Scandinavia` | 2 |
| 9 | `RoadToTheBlackSea` | 1 |
| 10 | `RoadToTheBlackSea`, `GoingEast` | 2 |
| 11 | `Iberia` | 1 |
| 12 | `Iberia`, `ViveLaFrance` | 2 |
| 13 | `HeartOfRussia` | 1 |
| 14 | `HeartOfRussia`, `BeyondTheBalticSea` | 2 |
| 15 | `Krone` | 1 |
| 16 | `WestBalkans` | 1 |
| 17 | `WestBalkans`, `GoingEast` | 2 |
| 18 | `WestBalkans`, `BeyondTheBalticSea` | 2 |
| 19 | `Feldbinder` | 1 |
| 20 | `Greece` | 1 |
| 21 | `Greece`, `GoingEast` | 2 |
| 22 | `Greece`, `WestBalkans` | 2 |
| 23 | `NordicHorizons` | 1 |
| 24 | `NordicHorizons`, `BeyondTheBalticSea` | 2 |
| 25 | `NordicHorizons`, `Scandinavia` | 2 |

### 3.3 ETS2 .scs → guard（15 条；含 cargo DLC 与 2 个别名）

| .scs | guard | 备注 |
|---|---|---|
| `base_map.scs` | 0 | base |
| `dlc_east.scs` | 1 |  |
| `dlc_north.scs` | 2 |  |
| `dlc_fr.scs` | 3 |  |
| `dlc_it.scs` | 4 |  |
| `dlc_balt.scs` | 6 |  |
| `dlc_balkan_e.scs` | 9 |  |
| `dlc_iberia.scs` | 11 |  |
| `dlc_balkan_w.scs` | 16 |  |
| `dlc_greece.scs` | 20 |  |
| `dlc_polar.scs` | 23 |  |
| `dlc_feldbinder.scs` | 19 | cargo DLC |
| `dlc_krone.scs` | 15 | cargo DLC |
| `dlc_grece.scs` | 20 | alias |
| `dlc_polar_circle.scs` | 23 | alias |

## 4. LaneSpeedClass 判定与 graph duration（REQ-GEN-034）

**来源**：`libs/map/roads.ts:36`（getLaneSpeedClass）、`graph.ts:1203`（限速回退）、`graph.ts:1604`（duration 公式）。
**消费方**：`generator.ts` GraphBuilder/NeighborResolver（REQ-GEN-034）。
**用途**：图边 duration 计算；**注意：P1 没有静态默认限速表**——限速来自 parser 输出的 `Country.truckSpeedLimits`（def speed_limits.sii）。
**样例**：lane `freeway` 命中第 1 条→`freeway`；lane `slow_road` 命中第 5 条→`slowRoad`；无匹配→`localRoad`。

### 4.1 Lane 分类规则（顺序敏感；命中先返回）

| 顺序 | LaneSpeedClass | 匹配规则（任一 lane 字符串包含） |
|---|---|---|
| 1 | `freeway` | `freeway` |
| 2 | `motorway` | `motorway` |
| 3 | `expressway` | `expressway` |
| 4 | `dividedRoad` | `divided` |
| 5 | `slowRoad` | `slow_road` |
| 6 | `localRoad`（fallback） | 无匹配时默认 |

### 4.2 graph duration 常量/回退链

| 常量/规则 | 值 |
|---|---|
| 缺省限速 | `30 mph` |
| ETS2 速度换算 | `×0.6213712`（km/h→mph；P1 TODO 未按 ETS2 逐国实现） |
| mph→m/s | `×0.44704` |
| duration 公式 | `duration = distance(game unit) / (speedMph × 0.44704)`（P1 `calculateDurationSeconds`，无额外取整） |
| 限速回退链 | ① `Country.truckSpeedLimits[speedClass].limit` ② `Country.truckSpeedLimits.localRoad.limit` ③ `30` |
| country 回退 | `countriesById.get(...) ?? countriesById.get(1)`（California/Austria） |

## 5. Company 分支后缀表（REQ-GEN-084）

**来源**：`libs/map/labels.ts:40`（`getBranchSuffix` switch；83 个有后缀 token + 27 个已知无后缀 token；case 共 110，无遗漏）。
**消费方**：`generator.ts` SearchGeoJsonConverter.disambiguateCompanies（REQ-GEN-084）。
**用途**：`search` 命令同名公司去重（`<label> (<suffix>)`）；未知 token 返回 undefined。
**样例**：`bn_farm` → `farm`，label 变为 `X (farm)`；`feldbinder` → `undefined`（已知无后缀）。

### 5.1 companyToken → suffix（83 条）

| companyToken | suffix |
|---|---|
| `asu_car_exp` | `export facility` |
| `asu_car_pln` | `factory` |
| `avs_met_scr` | `scrapyard` |
| `avs_met_sml` | `smelter` |
| `bit_rd_grg` | `garage` |
| `bit_rd_svc` | `depot` |
| `bit_rd_wrk` | `roadworks` |
| `bn_farm` | `farm` |
| `bn_live_auc` | `livestock auction` |
| `cal_car_exp` | `export facility` |
| `cal_car_pln` | `factory` |
| `ch_wd_hrv` | `logging site` |
| `ch_wd_saw` | `sawmill` |
| `cm_brx_pln` | `borax plant` |
| `cm_min_plnt` | `cement plant` |
| `cm_min_qry` | `quarry` |
| `cm_min_qryp` | `potash plant` |
| `cm_min_str` | `storage` |
| `cm_min_svc` | `warehouse` |
| `dg_wd_hrv` | `logging site` |
| `dg_wd_saw` | `sawmill` |
| `dg_wd_saw1` | `sawmill` |
| `fb_farm_mkt` | `market` |
| `fb_farm_pln` | `feed mill` |
| `flv_food_pln` | `factory` |
| `flv_food_str` | `storage` |
| `frd_epw_sit` | `substation` |
| `frd_epw_svc` | `public utility` |
| `gal_oil_gst` | `underground tank` |
| `gal_oil_ref` | `refinery` |
| `gal_oil_sit` | `oil drilling site` |
| `gal_oil_str` | `oil storage` |
| `gal_oil_str1` | `storage` |
| `gal_oil_svc` | `service facility` |
| `gal_oil_well` | `oil well` |
| `gld_frm` | `farm` |
| `gld_frm_grg` | `garage` |
| `gm_chs_plnt` | `dairy plant` |
| `gm_food_plnt` | `food plant` |
| `gm_food_str` | `grain elevator` |
| `gp_farm` | `farm` |
| `gp_live_auc` | `livestock auction` |
| `jns_rail_str` | `depot` |
| `jns_rail_wrk` | `work site` |
| `kw_trk_dlr` | `dealership` |
| `kw_trk_pln` | `factory` |
| `mon_farm` | `vineyard` |
| `mon_food_pln` | `winery` |
| `nls_rd_grg` | `garage` |
| `nls_rd_svc` | `depot` |
| `nls_rd_wrk` | `roadworks` |
| `nmq_min_pln1` | `talc plant` |
| `nmq_min_plnt` | `cement plant` |
| `nmq_min_qry` | `quarry` |
| `nmq_min_qrya` | `soda ash mine` |
| `nmq_min_qrys` | `salt mine` |
| `nmq_min_str` | `storage` |
| `nmq_min_svc` | `warehouse` |
| `pns_con_grg` | `garage` |
| `pns_con_sit` | `construction` |
| `pns_con_sit1` | `basement construction` |
| `pns_con_sit2` | `house construction` |
| `pns_con_sit3` | `warehouse construction` |
| `pns_con_whs` | `warehouse` |
| `sc_frm` | `farm` |
| `sc_frm_grg` | `garage` |
| `st_met_whs` | `warehouse` |
| `st_met_wrk` | `workshop` |
| `tay_con_grg` | `garage` |
| `tay_con_sit` | `construction` |
| `tay_con_sit1` | `basement construction` |
| `tay_con_sit2` | `house construction` |
| `tay_con_sit3` | `warehouse construction` |
| `tay_con_whs` | `warehouse` |
| `vm_car_exp` | `export facility` |
| `vm_car_pln` | `factory` |
| `vor_oil_gst` | `underground tank` |
| `vor_oil_ref` | `refinery` |
| `vor_oil_sit` | `oil drilling site` |
| `vor_oil_str` | `transshipment terminal` |
| `vor_oil_str1` | `storage` |
| `vp_epw_pln` | `plant` |
| `vp_epw_sit` | `construction site` |

### 5.2 已知无后缀（返回 undefined）的 company token（27 条，P1 TODO ETS2）

- `agrominta`
- `agrominta_a`
- `batisse_hs`
- `batisse_wind`
- `cnp`
- `cnp_well`
- `crnodrvo`
- `crnodrvo_log`
- `eviksi`
- `eviksi_a`
- `feldbinder`
- `feldbinder_t`
- `itcc`
- `itcc_scrap`
- `konstnr_br`
- `konstnr_wind`
- `krone`
- `krone_t`
- `onnelik`
- `onnelik_a`
- `quarry`
- `sanbuild_hms`
- `sanbuild_win`
- `sanbuilders`
- `steinbr_str`
- `villco`
- `villco_mkt`

> P1 行为：未知 token 同样返回 undefined（不抛错）；`search` 去重时无后缀分支保持原 label。

## 6. Dealer 品牌显示名（REQ-GEN-070/083）

**来源**：`libs/map/labels.ts:4`（`toDealerLabel`；prefabPath 必须包含 `/truck_dealer/`，否则 Preconditions 抛错；正则 `/\/truck_dealer\/(?:truck_dealer_([^.]+).ppd$|([^/]+)\/)/`）。
**消费方**：`generator.ts` PoiFeatureProperties / SearchFeatureProperties（REQ-GEN-070/083）。
**用途**：POI dealer 的 `label`/`poiName`。
**样例**：`truck_dealer_mb.ppd` → `Mercedes-Benz`；`truck_dealer_daf.ppd` → `DAF`；`truck_dealer_kenworth.ppd` → `Kenworth`。

| dealer token | 显示规则 | 结果 |
|---|---|---|
| `mb` | `toUpperCase()` | `MB` |
| `westernstar` | `toUpperCase()` | `WESTERNSTAR` |
| `daf` | `toUpperCase()` | `DAF` |
| `man` | `toUpperCase()` | `MAN` |
| `freightliner` | 首字母大写 | `Freightliner` |
| `international` | 首字母大写 | `International` |
| `iveco` | 首字母大写 | `Iveco` |
| `kenworth` | 首字母大写 | `Kenworth` |
| `mack` | 首字母大写 | `Mack` |
| `peterbilt` | 首字母大写 | `Peterbilt` |
| `renault` | 首字母大写 | `Renault` |
| `scania` | 首字母大写 | `Scania` |
| `volvo` | 首字母大写 | `Volvo` |

> 未知 dealer token → `Error('unknown dealer: <token>')`（P4 保持 fatal；P5 用同数据应无未知）。

## 7. extra-labels 默认 metadata（REQ-GEN-021/081/082）

**来源**：`clis/generator/commands/extra-labels.ts:17`（`const metaDefaults = [...]`；资源目录 `resourcesDir`）。
**消费方**：`generator.ts` ExtraLabelsEngine（REQ-GEN-021/081/082）。
**用途**：默认 label metadata 的查找/缺失行为。
**样例**：未传 `--meta` 且文件缺失 → warn，labels 仅来自可用 metadata（默认表缺失时通常为空）。

| 项 | 值 |
|---|---|
| 默认 metadata 文件名 | `usa-labels-meta.json` |
| 仓库/产物中是否存在 | **不存在**（P1 仓库与 parser/generator 产物均无此文件） |
| 缺省行为（未给 --meta、非 --no-meta、非 --json） | 在 resourcesDir 下查找存在的默认文件；全部存在→debug 日志；部分缺失→warn `Argument "meta" not given and ... missing in resources`；**不会生成默认 labels** |
| 可用覆盖/模式 | `--meta <paths>`、`--no-meta`、`--json`（JSON 模式默认不使用 metadata） |

> **剩余缺口**：默认 metadata 数据本身不在仓库（产品也未分发），本附录只能给出文件名与行为；P4 可逐行为复刻（warn/无默认 labels），但无法生成产品等价默认 labels。需要产品/数据决策（见 §11-1）。

## 8. Ferry 名称/特殊点/服务表（REQ-GEN-068/069）

**来源**：`libs/map/linestring.ts:84`（ferry 线）、`generator/geo-json/map.ts:1051`（ferry feature）、`populated-places.ts:18`（ISO_A2）。
**消费方**：`generator.ts` FerryFeatureProperties / linestring ferryLineString（REQ-GEN-068/069）。
**用途**：ferry/train feature 的名称、几何、DLC guard、排序。
**样例**：Travemünde 首控制点 rotation=`-π/4`；`travemunde_p` 的线跳过 Plymouth troublesome 点；ETS2 名称 `Calais, FR`。

| 常量/规则 | 值 |
|---|---|
| 名称分隔符（en dash + 两侧空格） | ` – ` |
| 名称排序伪"左上角" | `{ x: Number.MIN_SAFE_INTEGER, y: Number.MIN_SAFE_INTEGER }` |
| Travemünde 特判 | token=`travemunde_p`、name=`Travemünde`、首控制点 rotation=`-π/4`（替代 atan2，让线避开陆地） |
| UK/Plymouth workaround 跳过点 | `{ x: -60546.875, y: -5859.375 }`（spline 前一点等于该点时跳过该段） |
| 无 intermediatePoints | 直线（start→end） |
| 有 intermediatePoints | controlPoints=[start(≈rotation), ...intermediatePoints, conn(≈rotation)] → `toSplinePoints`（Hermite）逐段，跳过 troublesome 点 |
| ETS2 国家/名称 | `country = cities[ferry.token]?.countryToken ?? countriesFallback.get(ferry.name)`；名称 = `<name>, <ISO_A2>`（isoA2 映射）；USA 无国家后缀 |
| 名称排序 | 按 country 位置到左上角伪点距离（无 country → Infinity）；同距稳定性依赖数组顺序 |
| DLC guard | ferry.dlcGuard===conn.dlcGuard → 用它；否则遍历 guard 表找包住两者 DLC 集合的 guard（`ferryToFeature`） |
| 默认速度（graph ferry 边） | 30 mph（`createNeighbor` 假设 30mph） |

### 8.1 ETS2 country code → ISO_A2（18 条）

| ETS2 code | ISO_A2 |
|---|---|
| `A` | `AT` |
| `B` | `BE` |
| `BIH` | `BA` |
| `EST` | `EE` |
| `F` | `FR` |
| `D` | `DE` |
| `H` | `HU` |
| `I` | `IT` |
| `RKS` | `XK` |
| `L` | `LU` |
| `NMK` | `MK` |
| `MNE` | `ME` |
| `N` | `NO` |
| `P` | `PT` |
| `SRB` | `RS` |
| `SLO` | `SI` |
| `E` | `ES` |
| `S` | `SE` |

> 注意：ferry 的实际 token/名称/连接/中间点来自游戏 def 数据（动态），不在本附录；本表只覆盖 P1 代码内的特殊规则。

## 9. 支持版本矩阵（REQ-PARSER-SCS/BIN/SEC）

**来源**：`scs-archive.ts`（hashfs/压缩/图片格式）、`sector-parser.ts:609`、`prefab-ppd-parser.ts:285`、`model-pmg-parser.ts:25`、`dds-parser.ts`。
**消费方**：`parser.ts` ScsArchiveReader/HashfsInspector/sector/ppd/pmg/DDS（REQ-PARSER-SCS/BIN/SEC）。
**用途**：parser Go 实现的版本 gate 与未知版本行为（保持 P1 parity）。
**样例**：`.ppd` 读 u32 version=25 否则 fatal；`.base` version=907 否则 warn+继续；sector sign attr version 5 → `textItems`。

| 格式 | 支持版本 | 未知版本行为 |
|---|---|---|
| hashfs（.scs） | magic `SCS#` + version 2 + hashMethod `CITY` | 归档被忽略并 warn（不终止） |
| .base sector | 907 | warn 后继续解析（可能出现错误/不准确） |
| .ppd | 25 | error 后抛出（fatal） |
| .pmg | 21 | error 后抛出（fatal） |
| DDS/TOBJ 图片格式 | SCS imageFormat 78(BC3/DXT5)、91(BGRA sRGB)、88(BGRX) | error 后抛出（fatal） |
| DDS 头 | 124 字节；fourCC=0（未压缩 BGRA）/`DXT5` | 非法 Header → error（fatal） |
| hashfs 压缩 | 0 NONE / 1 ZLIB / 3 GDEFLATE | 2 ZLIB_HEADERLESS / 4 ZSTD → `unsupported compression type`（fatal） |

### 9.1 sector item layout 键（32 个 ItemType；每类型一个布局，Compound 额外含 childItems）

- `Terrain`
- `Building`
- `Road`
- `Prefab`
- `Model`
- `Company`
- `Service`
- `CutPlane`
- `Mover`
- `NoWeather`
- `City`
- `Hinge`
- `MapOverlay`
- `Ferry`
- `Garage`
- `CameraPoint`
- `Trigger`
- `FuelPump`
- `Sign`
- `BusStop`
- `TrafficRule`
- `BezierPatch`
- `TrajectoryItem`
- `MapArea`
- `FarModel`
- `Curve`
- `CameraPath`
- `Cutscene`
- `Hookup`
- `VisibilityArea`
- `Gate`
- `Compound`

### 9.2 sector sign override attribute 版本（1..6；仅版本 5 作为 textItems）

| version | 值类型 | 是否被用作 sign text |
|---|---|---|
| 1 | int8 | — |
| 2 | int32 | — |
| 3 | uint32 | — |
| 4 | float32 | — |
| 5 | uint64 string | ✅ |
| 6 | uint64 | — |

## 10. Sprite .mat 白名单（REQ-PARSER-BIN-022..025、REQ-GEN-019/097）

**来源**：`clis/parser/game-files/map-files-parser.ts:339`（`parseIconMatFiles`）。
**消费方**：`parser.ts` icons 管线（REQ-PARSER-BIN-022..025）、`generator.ts` SpriteSheetPacker（REQ-GEN-019/097）。
**用途**：parser icons 扫描范围；generator spritesheet 输入。
**样例**：`material/ui/map/gas_ico.mat` → key `gas_ico`；`material/ui/map/road/road_us_1.mat` → key `us_1`；`map0..3` → `<map>-map4k`。

### 10.1 扫描目录与 key 规则（顺序固定）

| 顺序 | 目录 | 文件过滤 | key 规则 |
|---|---|---|---|
| 1 | `material/ui/map/road` | `road_*.mat` | 去 `^road_` 与 `.mat` |
| 2 | `material/ui/company/small` | `*.mat` | 去 `.mat`（company token） |
| 3 | `material/ui/map` | 白名单（下方 16 个）`<name>.mat` | 去 `.mat`；`map0..3` → `<map>-mapN` |

### 10.2 material/ui/map 白名单（16 个）

- `viewpoint`
- `photo_sight_captured`
- `parking_ico`
- `gas_ico`
- `service_ico`
- `weigh_station_ico`
- `dealer_ico`
- `garage_large_ico`
- `recruitment_ico`
- `city_names_ico`
- `companies_ico`
- `road_numbers_ico`
- `map0`
- `map1`
- `map2`
- `map3`

### 10.3 map 边界拼图

- `map0..map3` 四象限（宽高必须相等）→ 拼接 `stiched`（顺序：0↖ 2↗ / 1↙ 3↘）→ 输出键 `<map>-map4k`（P1 若已存在同名 key → Error）。

## 11. 剩余缺口与后续动作

| # | 缺口 | 影响 | P4 处理 | 需要动作 |
|---|---|---|---|---|
| 1 | `usa-labels-meta.json` 不存在（仓库/产物均无） | extra-labels 默认 metadata/labels 无法复现；P1 行为=warn 且无默认 labels | 可复刻 warn/无默认行为；默认 labels 与 P1 同样为空 | 产品/数据决策：是否提供该文件；否则 P5 将 extra-labels 默认输出差异登记为“数据缺失”（P2/P4 lead） |
| 2 | 无静态 LaneSpeedClass 限速表 | 限速来自游戏 def（`Country.truckSpeedLimits`，由 parser 解析） | P4 parser 实现 REQ-PARSER-DEF-008（speed_limits.sii）即可；本附录只给分类/回退 | 无需新增附录；P4-PARSER 任务覆盖 |
| 3 | ferry 实际 route/名称/中间点 | 游戏动态数据 | P1 从 def/ferry 解析；本附录只给特殊规则 | P4 parser def 管线覆盖（REQ-PARSER-DEF-012） |
| 4 | DLC 表随游戏更新增长 | 新 DLC 需新 guard/映射（ATS 58..69 当前为空策略） | P4 保持空集合=恒可用；游戏更新后重跑提取脚本更新两文件 | P4/P6 维护任务：游戏版本升级时重新提取 |
| 5 | company 分支后缀表不完整（ETS2 TODO 27 token） | search 去重对这些公司不加后缀（P1 行为） | 保持 undefined 行为 | 若要完整需数据来源扩展（超出 P1 parity） |
| 6 | 版本矩阵仅当前支持版本 | 游戏大版本更新（如 sector 907→新版本）需新增解析 | 保持 P1 warn/error 行为；新版本按 REQ 增补 | P6 游戏兼容任务 |
| 7 | sector item layout 每类型单布局 | 若 1.62+ 改字段需更新布局 | 保持当前矩阵；未知字段解析失败→warn/error | P6 |
| 8 | DDS 仅 78/91/88 | 新图片格式会 fatal | P1 parity | P6 |
| 9 | 未纳入本附录（超出 D-PG-08）：icon .mat 实际文件/图标 PNG 目录、DLC 本地化名称、country/city 名称、achievements 文件清单、ferry 连接数据 | — | 由游戏数据/def 解析覆盖 | — |

## 12. 来源哈希（sha256，提取时）

| 源文件 | sha256 |
|---|---|
| `src/packages/libs/map/constants.ts` | `66baffa4161d1c2c52035a07c815ca5a4f2692b8d5a3a2bd504eee38c1fbc5e3` |
| `src/packages/libs/map/labels.ts` | `5c64f46c408aca6a240e7fb4e5b03e0ce55df449334fc1f6e784e673c71f4876` |
| `src/packages/libs/map/roads.ts` | `d6031e83c3909aab13946e40ccd3c9aa903e4115bcaaab9d5d7dff8912da8d20` |
| `src/packages/clis/generator/graph/graph.ts` | `99d8dccf0bcbf329bca0d4b43fcb194dd69377ad34c53cbfd02326994f53c96d` |
| `src/packages/libs/map/linestring.ts` | `fe99a85cb7b466ed160d23fe57f6ee6ec8e8feb1aa23e4aac48004f5d3507e6f` |
| `src/packages/clis/generator/geo-json/map.ts` | `c733c69eb49de7be89a8789dc6c7926bbb16a09cf53621cdeaabd3bb09e9a0e6` |
| `src/packages/clis/generator/geo-json/populated-places.ts` | `c8eaa6bc848ba041395ff63e2384c5f3f4072cd518279dff1b11ffde00fa989e` |
| `src/packages/clis/parser/game-files/map-files-parser.ts` | `d33c5e12729060ddfa1fd8d4896eff74d229d8ed3f207bb7dce70dc265034516` |
| `src/packages/clis/generator/commands/extra-labels.ts` | `032b6562736dc9670ef881c4a4c12a0b0f95aa6e3db940593c0fafc179fcaca3` |
| `src/packages/clis/parser/game-files/sector-parser.ts` | `c0eeadd8f3ed440b318549e6339c7a37c4b7303e856990f0e4ac836f0e8e7521` |
| `src/packages/clis/parser/game-files/prefab-ppd-parser.ts` | `6dda5b017595ce3f0da634908d813a440494e0a13326f345d3f759904a7f304c` |
| `src/packages/clis/parser/game-files/model-pmg-parser.ts` | `ee5295ed5f5d3242222e637d905c83fd1e9d2cd3842c98ea77e7edb2df891582` |
| `src/packages/clis/parser/game-files/dds-parser.ts` | `7928a13466a4b17bdcb9e7f641bbd15798d48ec1f5c382106649d2b413a55705` |

> 复核：对主仓库同一提交的这些文件重算 sha256 应一致；游戏更新/代码变更后需重新提取并更新本表与 TS。

## 13. TS 常量索引（`05-interfaces/map-data-appendix.ts`）

| 导出 | 对应本文 | 数量 |
|---|---|---|
| `ATS_DLC_ENUM_ORDER` / `ATS_DLC_INFO` / `ATS_SELECTABLE_DLCS` | §2.1 | 20 / 19 / 19 |
| `ATS_DLC_GUARDS` | §2.2 | 70 |
| `ATS_SCS_SOURCE_TO_DLC_GUARD` | §2.3 | 20 |
| `ATS_COUNTRY_IDS` / `ATS_COUNTRY_ID_TO_DLC_GUARD` | §2.4 | 20 / 20 |
| `ETS2_DLC_ENUM_ORDER` / `ETS2_DLC_INFO` / `ETS2_SELECTABLE_DLCS` | §3.1 | 13 / 12 / 12 |
| `ETS2_DLC_GUARDS` / `ETS2_SCS_SOURCE_TO_DLC_GUARD` | §3.2/3.3 | 26 / 15 |
| `LANE_SPEED_CLASS_RULES` / `GRAPH_DURATION_CONSTANTS` | §4 | 6 / 常量 |
| `COMPANY_BRANCH_SUFFIX` / `COMPANY_BRANCH_UNSUFFIXED` | §5 | 83 / 27 |
| `DEALER_LABEL_*` / `DEALER_UNKNOWN_BEHAVIOR` | §6 | 13 |
| `EXTRA_LABELS_META_*` | §7 | 1 / 常量 |
| `FERRY_*` / `ETS2_ISO_A2` | §8 | 常量 / 18 |
| `SUPPORTED_FORMAT_VERSIONS` / `SCS_IMAGE_FORMATS` / `SECTOR_ITEM_LAYOUTS` / `SECTOR_SIGN_ATTRIBUTE_VERSIONS` | §9 | 常量 / 3 / 32 / 6 |
| `SPRITE_MAT_WHITELIST` / `SPRITE_MAT_SCAN_DIRS` / `SPRITE_MAP_TILE_KEYS` / `SPRITE_MAP4K_SUFFIX` | §10 | 16 / 3 / 4 / 常量 |
| `SOURCE_SHA256` | §12 | 13 |
| `verifyAppendixData()` / `APPENDIX_COUNTS` / `APPENDIX_VERIFY_RESULT` | §1 | 自检 |

## 14. 维护规则

1. 数据只读提取：任何修改必须基于“游戏/P1 实现实际变化”重新提取，不得手改数值；脚本（临时）与提取日期记入本文件。
2. TS 与本文必须同源同步；`verifyAppendixData()` 必须保持 ok=true（P4-M0 门禁）。
3. P4 将常量复制进 Go（建议 `internal/mapdata/appendix.go`）时，应把 `verifyAppendixData()` 的检查翻成 Go 测试（数量/交叉不变量），并在 P5 用同一数据验证行为差异。
4. 游戏版本升级（新 DLC/sector 版本）后：重跑提取 → 更新本文件 §2/§3/§9/§12 → 更新 TS → 自检 → 通知 P4/P6。

