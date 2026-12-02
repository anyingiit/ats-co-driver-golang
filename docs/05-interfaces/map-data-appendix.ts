/**
 * 05-interfaces/map-data-appendix.ts — P4-M0 数据表附录（D-PG-08 / ADR-019）
 *
 * 目的
 * ----
 * 把 P1 原实现中"只存在于代码里的数据表"提取为语言中立 TS 常量，供 P4 clean-room Go 实现
 * 逐值复制（不得从原 src 读取）。本文件只含数据（数组/Record/字面量），不含业务逻辑；
 * 唯一函数 verifyAppendixData() 用于自检数量/交叉不变量（可被 P4 Go 常量测试对照）。
 *
 * 权威
 * ----
 * - 需求：REQ-PARSER-DEF-003/008、REQ-GEN-030/034/068/080/097、REQ-MAP §2.2 DLC guard 表；
 *   ADR-019（D-PG-01..12 批准，D-PG-08 = P4-M0 硬前置）。
 * - 接口：map-data.ts（DlcGuardValue/ItemType/LaneSpeedClass）；generator.ts（DlcGuardCatalog 视图）；
 *   parser.ts（hashfs/sector/ppd/pmg/dds 版本契约）。
 * - 提取来源（只读，文件:行见各节注释；sha256 见 SOURCE_SHA256）与提取日期见文件头。
 *
 * 提取时间：2026-12-02T20:58:49.578Z；数据版本：P1 原实现（ATS 1.61 时代数据）+ 真实 .scs 基线环境。
 * 校验：`cd src && npx tsc --noEmit --strict --target ES2022 --module ESNext --moduleResolution bundler --skipLibCheck ../docs/refactor/05-interfaces/map-data-appendix.ts`
 * 自检：`cd src && node --import tsx -e "import('../docs/refactor/05-interfaces/map-data-appendix.ts').then(m => console.log(JSON.stringify(m.verifyAppendixData(), null, 2)))"`
 */

// ============================================================================
// 0. 类型别名（与 map-data.ts 对齐）
// ============================================================================

/** ATS DLC 枚举名（P1 `enum AtsDlc` 顺序；0-based）。 */
export type AtsDlcName =
  | "Arizona"
  | "Arkansas"
  | "Colorado"
  | "Idaho"
  | "Illinois"
  | "Iowa"
  | "Kansas"
  | "Louisiana"
  | "Missouri"
  | "Montana"
  | "Nebraska"
  | "Nevada"
  | "NewMexico"
  | "Oklahoma"
  | "Oregon"
  | "SouthDakota"
  | "Texas"
  | "Utah"
  | "Washington"
  | "Wyoming";

/** ETS2 DLC 枚举名（P1 `enum Ets2Dlc` 顺序；0-based；enum 未导出，按源码顺序重建）。 */
export type Ets2DlcName =
  | "GoingEast"
  | "Scandinavia"
  | "ViveLaFrance"
  | "Italia"
  | "BeyondTheBalticSea"
  | "RoadToTheBlackSea"
  | "Iberia"
  | "WestBalkans"
  | "HeartOfRussia"
  | "Krone"
  | "Feldbinder"
  | "Greece"
  | "NordicHorizons";

/** ATS country_id（def/country/*.sui）。 */
export type AtsCountryName =
  | "California"
  | "Nevada"
  | "Arizona"
  | "Colorado"
  | "Idaho"
  | "Illinois"
  | "Kansas"
  | "Nebraska"
  | "Arkansas"
  | "Iowa"
  | "Lousiana"
  | "Missouri"
  | "Montana"
  | "NewMexico"
  | "Oklahoma"
  | "Oregon"
  | "Texas"
  | "Utah"
  | "Washington"
  | "Wyoming";

/** DLC guard 编号（ATS 0..69 / ETS2 0..25；0=base map）。 */
export type DlcGuard = number;

/** LaneSpeedClass（map-data.ts / REQ-GEN-034 共用）。 */
export type LaneSpeedClass =
  | 'localRoad' | 'dividedRoad' | 'expressway' | 'motorway' | 'freeway' | 'slowRoad';

// ============================================================================
// 1. ATS DLC / guard 表（来源：src/packages/libs/map/constants.ts 第 4 行起）
//    消费方：generator geo-json/map.ts、graph.ts、dlc-guards.ts（REQ-GEN-030/054/068/080；REQ-MAP §2.2）
// ============================================================================

/** ATS DLC 枚举顺序（index=numeric id；SouthDakota 在枚举中但不可选，见 ATS_SELECTABLE_DLCS）。 */
export const ATS_DLC_ENUM_ORDER: readonly AtsDlcName[] = [
  "Arizona", "Arkansas", "Colorado", "Idaho", "Illinois", "Iowa", "Kansas", "Louisiana", "Missouri", "Montana", "Nebraska", "Nevada", "NewMexico", "Oklahoma", "Oregon", "SouthDakota", "Texas", "Utah", "Washington", "Wyoming",
];

/** ATS DLC 显示名（P1 AtsDlcInfo；仅 selectable 条目）。 */
export const ATS_DLC_INFO: Readonly<Partial<Record<AtsDlcName, string>>> = {
  "Arizona": "Arizona",
  "Arkansas": "Arkansas",
  "Colorado": "Colorado",
  "Idaho": "Idaho",
  "Illinois": "Illinois",
  "Iowa": "Iowa",
  "Kansas": "Kansas",
  "Louisiana": "Louisiana",
  "Missouri": "Missouri",
  "Montana": "Montana",
  "Nebraska": "Nebraska",
  "Nevada": "Nevada",
  "NewMexico": "New Mexico",
  "Oklahoma": "Oklahoma",
  "Oregon": "Oregon",
  "Texas": "Texas",
  "Utah": "Utah",
  "Washington": "Washington",
  "Wyoming": "Wyoming",
};

/** ATS 可选 DLC（P1 AtsSelectableDlcs；排除 SouthDakota，共 19）。 */
export const ATS_SELECTABLE_DLCS: readonly AtsDlcName[] = [
  "Nevada", "Arizona", "NewMexico", "Oregon", "Washington", "Utah", "Idaho", "Colorado", "Wyoming", "Montana", "Texas", "Oklahoma", "Kansas", "Nebraska", "Arkansas", "Missouri", "Iowa", "Louisiana", "Illinois",
];

/** ATS guard → 所需 DLC 集合（空数组 = base map / 未知新 DLC，恒可用；共 70）。 */
export const ATS_DLC_GUARDS: Readonly<Record<number, readonly AtsDlcName[]>> = {
  0: [],
  1: ["Nevada"],
  2: ["Arizona"],
  3: ["NewMexico"],
  4: ["Oregon"],
  5: ["Washington"],
  6: ["Washington", "Oregon"],
  7: ["Utah"],
  8: ["Utah", "NewMexico"],
  9: ["Idaho"],
  10: ["Idaho", "Oregon"],
  11: ["Idaho", "Utah"],
  12: ["Idaho", "Washington"],
  13: ["Colorado"],
  14: ["Colorado", "NewMexico"],
  15: ["Colorado", "Utah"],
  16: ["Wyoming"],
  17: ["Wyoming", "Colorado"],
  18: ["Wyoming", "Idaho"],
  19: ["Wyoming", "Utah"],
  20: ["Texas"],
  21: ["Texas", "NewMexico"],
  22: ["Montana"],
  23: ["Montana", "Idaho"],
  24: ["Montana", "Wyoming"],
  25: ["Oklahoma"],
  26: ["Oklahoma", "Colorado"],
  27: ["Oklahoma", "NewMexico"],
  28: ["Oklahoma", "Texas"],
  29: ["Kansas"],
  30: ["Kansas", "Colorado"],
  31: ["Kansas", "Oklahoma"],
  32: ["Nebraska"],
  33: ["Nebraska", "Colorado"],
  34: ["Nebraska", "Kansas"],
  35: ["Nebraska", "Wyoming"],
  36: ["Arkansas"],
  37: ["Arkansas", "Oklahoma"],
  38: ["Arkansas", "Texas"],
  39: ["Missouri"],
  40: ["Missouri", "Arkansas"],
  41: ["Missouri", "Kansas"],
  42: ["Missouri", "Nebraska"],
  43: ["Missouri", "Oklahoma"],
  44: ["Iowa"],
  45: ["Iowa", "Missouri"],
  46: ["Iowa", "Nebraska"],
  47: ["Louisiana"],
  48: ["Louisiana", "Arkansas"],
  49: ["Louisiana", "Texas"],
  50: ["Illinois"],
  51: ["Illinois", "Iowa"],
  52: ["Illinois", "Missouri"],
  53: ["SouthDakota"],
  54: ["SouthDakota", "Iowa"],
  55: ["SouthDakota", "Montana"],
  56: ["SouthDakota", "Nebraska"],
  57: ["SouthDakota", "Wyoming"],
  58: [],
  59: [],
  60: [],
  61: [],
  62: [],
  63: [],
  64: [],
  65: [],
  66: [],
  67: [],
  68: [],
  69: [],
};

/** ATS country_id 数值（def/country/*.sui 的 country_id）。 */
export const ATS_COUNTRY_IDS: Readonly<Record<AtsCountryName, number>> = {
  "California": 1,
  "Nevada": 2,
  "Arizona": 3,
  "Colorado": 7,
  "Idaho": 13,
  "Illinois": 14,
  "Kansas": 17,
  "Nebraska": 18,
  "Arkansas": 19,
  "Iowa": 21,
  "Lousiana": 22,
  "Missouri": 26,
  "Montana": 27,
  "NewMexico": 31,
  "Oklahoma": 36,
  "Oregon": 37,
  "Texas": 43,
  "Utah": 44,
  "Washington": 47,
  "Wyoming": 50,
};

/** ATS country_id → DLC guard（California=0/base；其余必须是 singleton guard，见 verify）。 */
export const ATS_COUNTRY_ID_TO_DLC_GUARD: Readonly<Record<AtsCountryName, DlcGuard>> = {
  "California": 0,
  "Nevada": 1,
  "Arizona": 2,
  "Colorado": 13,
  "Idaho": 9,
  "Illinois": 50,
  "Kansas": 29,
  "Nebraska": 32,
  "Arkansas": 36,
  "Iowa": 44,
  "Lousiana": 47,
  "Missouri": 39,
  "Montana": 22,
  "NewMexico": 3,
  "Oklahoma": 25,
  "Oregon": 4,
  "Texas": 20,
  "Utah": 7,
  "Washington": 5,
  "Wyoming": 16,
};

/** ATS .scs 文件名 → DLC guard（base_map.scs + 19 DLC，共 20）。 */
export const ATS_SCS_SOURCE_TO_DLC_GUARD: Readonly<Record<string, DlcGuard>> = {
  "base_map.scs": 0,
  "dlc_nevada.scs": 1,
  "dlc_arizona.scs": 2,
  "dlc_co.scs": 13,
  "dlc_id.scs": 9,
  "dlc_nm.scs": 3,
  "dlc_or.scs": 4,
  "dlc_tx.scs": 20,
  "dlc_ut.scs": 7,
  "dlc_wa.scs": 5,
  "dlc_ks.scs": 29,
  "dlc_mt.scs": 22,
  "dlc_ok.scs": 25,
  "dlc_wy.scs": 16,
  "dlc_ne.scs": 32,
  "dlc_ar.scs": 36,
  "dlc_mo.scs": 39,
  "dlc_ia.scs": 44,
  "dlc_la.scs": 47,
  "dlc_il.scs": 50,
};

// ============================================================================
// 2. ETS2 DLC / guard 表（来源：同文件第 248 / 302 行）
//    消费方：generator（map dlc guard 赋值/ferry）；REQ-GEN-030/068、REQ-MAP §2.2
// ============================================================================

/** ETS2 DLC 枚举顺序（P1 未导出 enum；按源码成员顺序重建，0-based）。 */
export const ETS2_DLC_ENUM_ORDER: readonly Ets2DlcName[] = [
  "GoingEast", "Scandinavia", "ViveLaFrance", "Italia", "BeyondTheBalticSea", "RoadToTheBlackSea", "Iberia", "WestBalkans", "HeartOfRussia", "Krone", "Feldbinder", "Greece", "NordicHorizons",
];

/** ETS2 DLC 显示名（P1 Ets2DlcInfo）。 */
export const ETS2_DLC_INFO: Readonly<Partial<Record<Ets2DlcName, string>>> = {
  "GoingEast": "Going East!",
  "Scandinavia": "Scandinavia",
  "ViveLaFrance": "Vive la France!",
  "Italia": "Italia",
  "BeyondTheBalticSea": "Beyond the Baltic Sea",
  "RoadToTheBlackSea": "Road to the Black Sea",
  "Iberia": "Iberia",
  "WestBalkans": "West Balkans",
  "Krone": "Krone Trailer Pack",
  "Feldbinder": "Feldbinder Trailer Pack",
  "Greece": "Greece",
  "NordicHorizons": "Nordic Horizons",
};

/** ETS2 可选 DLC（排除 HeartOfRussia，共 12）。 */
export const ETS2_SELECTABLE_DLCS: readonly Ets2DlcName[] = [
  "GoingEast", "Scandinavia", "ViveLaFrance", "Italia", "BeyondTheBalticSea", "RoadToTheBlackSea", "Iberia", "WestBalkans", "Greece", "NordicHorizons", "Krone", "Feldbinder",
];

/** ETS2 guard → DLC 集合（0=base；含不可选的 HeartOfRussia guard 13/14；共 26）。 */
export const ETS2_DLC_GUARDS: Readonly<Record<number, readonly Ets2DlcName[]>> = {
  0: [],
  1: ["GoingEast"],
  2: ["Scandinavia"],
  3: ["ViveLaFrance"],
  4: ["Italia"],
  5: ["Italia", "ViveLaFrance"],
  6: ["BeyondTheBalticSea"],
  7: ["BeyondTheBalticSea", "GoingEast"],
  8: ["BeyondTheBalticSea", "Scandinavia"],
  9: ["RoadToTheBlackSea"],
  10: ["RoadToTheBlackSea", "GoingEast"],
  11: ["Iberia"],
  12: ["Iberia", "ViveLaFrance"],
  13: ["HeartOfRussia"],
  14: ["HeartOfRussia", "BeyondTheBalticSea"],
  15: ["Krone"],
  16: ["WestBalkans"],
  17: ["WestBalkans", "GoingEast"],
  18: ["WestBalkans", "BeyondTheBalticSea"],
  19: ["Feldbinder"],
  20: ["Greece"],
  21: ["Greece", "GoingEast"],
  22: ["Greece", "WestBalkans"],
  23: ["NordicHorizons"],
  24: ["NordicHorizons", "BeyondTheBalticSea"],
  25: ["NordicHorizons", "Scandinavia"],
};

/** ETS2 .scs 文件名 → DLC guard（base + DLC + cargo + 2 别名，共 15）。 */
export const ETS2_SCS_SOURCE_TO_DLC_GUARD: Readonly<Record<string, DlcGuard>> = {
  "base_map.scs": 0,
  "dlc_east.scs": 1,
  "dlc_north.scs": 2,
  "dlc_fr.scs": 3,
  "dlc_it.scs": 4,
  "dlc_balt.scs": 6,
  "dlc_balkan_e.scs": 9,
  "dlc_iberia.scs": 11,
  "dlc_balkan_w.scs": 16,
  "dlc_greece.scs": 20,
  "dlc_polar.scs": 23,
  "dlc_feldbinder.scs": 19,
  "dlc_krone.scs": 15,
  "dlc_grece.scs": 20,
  "dlc_polar_circle.scs": 23,
};

// ============================================================================
// 3. LaneSpeedClass 判定与 graph duration 常量（来源：libs/map/roads.ts:36；graph.ts:1203/1604）
//    消费方：graph 邻接 duration（REQ-GEN-034）；注意：静态默认限速表不存在，限速来自 parser Country.truckSpeedLimits
// ============================================================================

/** Lane 分类规则（顺序敏感：先命中先返回；lane 字符串包含任一 substring 即归该类）。 */
export const LANE_SPEED_CLASS_RULES: readonly {
  readonly speedClass: LaneSpeedClass;
  readonly anyLaneIncludes: readonly string[];
  readonly fallback?: true;
}[] = [
  { speedClass: "freeway", anyLaneIncludes: ["freeway"] },
  { speedClass: "motorway", anyLaneIncludes: ["motorway"] },
  { speedClass: "expressway", anyLaneIncludes: ["expressway"] },
  { speedClass: "dividedRoad", anyLaneIncludes: ["divided"] },
  { speedClass: "slowRoad", anyLaneIncludes: ["slow_road"] },
  { speedClass: "localRoad", anyLaneIncludes: [], fallback: true },
];

/** graph duration 常量与限速回退链（无静态限速表；限速来自 def speed_limits.sii/Country.truckSpeedLimits）。 */
export const GRAPH_DURATION_CONSTANTS = {
  fallbackSpeedMph: 30,
  ets2KmhToMph: 0.6213712,
  mphToMps: 0.44704,
  fallbackCountryId: 1,
  speedFallbackChain: ['truckSpeedLimits[speedClass].limit', 'truckSpeedLimits.localRoad.limit', '30'],
} as const;

// ============================================================================
// 4. Company 分支后缀（来源：libs/map/labels.ts:40 getBranchSuffix）
//    消费方：generator geo-json/search.ts disambiguateCompanies（REQ-GEN-084）
// ============================================================================

/** 已知分支后缀（companyToken → suffix；大小写/空格见值）。 */
export const COMPANY_BRANCH_SUFFIX: Readonly<Record<string, string>> = {
  "asu_car_exp": "export facility",
  "asu_car_pln": "factory",
  "avs_met_scr": "scrapyard",
  "avs_met_sml": "smelter",
  "bit_rd_grg": "garage",
  "bit_rd_svc": "depot",
  "bit_rd_wrk": "roadworks",
  "bn_farm": "farm",
  "bn_live_auc": "livestock auction",
  "cal_car_exp": "export facility",
  "cal_car_pln": "factory",
  "ch_wd_hrv": "logging site",
  "ch_wd_saw": "sawmill",
  "cm_brx_pln": "borax plant",
  "cm_min_plnt": "cement plant",
  "cm_min_qry": "quarry",
  "cm_min_qryp": "potash plant",
  "cm_min_str": "storage",
  "cm_min_svc": "warehouse",
  "dg_wd_hrv": "logging site",
  "dg_wd_saw": "sawmill",
  "dg_wd_saw1": "sawmill",
  "fb_farm_mkt": "market",
  "fb_farm_pln": "feed mill",
  "flv_food_pln": "factory",
  "flv_food_str": "storage",
  "frd_epw_sit": "substation",
  "frd_epw_svc": "public utility",
  "gal_oil_gst": "underground tank",
  "gal_oil_ref": "refinery",
  "gal_oil_sit": "oil drilling site",
  "gal_oil_str": "oil storage",
  "gal_oil_str1": "storage",
  "gal_oil_svc": "service facility",
  "gal_oil_well": "oil well",
  "gld_frm": "farm",
  "gld_frm_grg": "garage",
  "gm_chs_plnt": "dairy plant",
  "gm_food_plnt": "food plant",
  "gm_food_str": "grain elevator",
  "gp_farm": "farm",
  "gp_live_auc": "livestock auction",
  "jns_rail_str": "depot",
  "jns_rail_wrk": "work site",
  "kw_trk_dlr": "dealership",
  "kw_trk_pln": "factory",
  "mon_farm": "vineyard",
  "mon_food_pln": "winery",
  "nls_rd_grg": "garage",
  "nls_rd_svc": "depot",
  "nls_rd_wrk": "roadworks",
  "nmq_min_pln1": "talc plant",
  "nmq_min_plnt": "cement plant",
  "nmq_min_qry": "quarry",
  "nmq_min_qrya": "soda ash mine",
  "nmq_min_qrys": "salt mine",
  "nmq_min_str": "storage",
  "nmq_min_svc": "warehouse",
  "pns_con_grg": "garage",
  "pns_con_sit": "construction",
  "pns_con_sit1": "basement construction",
  "pns_con_sit2": "house construction",
  "pns_con_sit3": "warehouse construction",
  "pns_con_whs": "warehouse",
  "sc_frm": "farm",
  "sc_frm_grg": "garage",
  "st_met_whs": "warehouse",
  "st_met_wrk": "workshop",
  "tay_con_grg": "garage",
  "tay_con_sit": "construction",
  "tay_con_sit1": "basement construction",
  "tay_con_sit2": "house construction",
  "tay_con_sit3": "warehouse construction",
  "tay_con_whs": "warehouse",
  "vm_car_exp": "export facility",
  "vm_car_pln": "factory",
  "vor_oil_gst": "underground tank",
  "vor_oil_ref": "refinery",
  "vor_oil_sit": "oil drilling site",
  "vor_oil_str": "transshipment terminal",
  "vor_oil_str1": "storage",
  "vp_epw_pln": "plant",
  "vp_epw_sit": "construction site",
};

/** 已知无后缀/未实现的 ETS2 company token（getBranchSuffix 返回 undefined）。 */
export const COMPANY_BRANCH_UNSUFFIXED: readonly string[] = [
  "feldbinder", "feldbinder_t", "sanbuilders", "sanbuild_hms", "sanbuild_win", "itcc_scrap", "itcc", "quarry", "steinbr_str", "villco", "villco_mkt", "krone", "krone_t", "crnodrvo_log", "crnodrvo", "cnp", "cnp_well", "eviksi", "eviksi_a", "onnelik", "onnelik_a", "agrominta_a", "agrominta", "batisse_hs", "batisse_wind", "konstnr_br", "konstnr_wind",
];

// ============================================================================
// 5. Dealer 品牌显示名（来源：libs/map/labels.ts:4 toDealerLabel）
//    消费方：generator geo-json/map.ts POI dealer / search.ts（REQ-GEN-070/083）
// ============================================================================

/** 显式映射（含连字符品牌名）。 */
export const DEALER_LABEL_EXPLICIT: Readonly<Record<string, string>> = {
};

/** 大写输出（dealer.toUpperCase()）。 */
export const DEALER_LABEL_UPPERCASE: readonly string[] = ["mb", "westernstar", "daf", "man"];
/** 首字母大写输出（dealer.charAt(0).toUpperCase()+slice(1)）。 */
export const DEALER_LABEL_CAPITALIZE: readonly string[] = ["freightliner", "international", "iveco", "kenworth", "mack", "peterbilt", "renault", "scania", "volvo"];
/** 未知 dealer 行为：抛出错误（P1 `unknown dealer: <dealer>`）。 */
export const DEALER_UNKNOWN_BEHAVIOR = 'error' as const;

// ============================================================================
// 6. extra-labels 默认 metadata（来源：generator/commands/extra-labels.ts:17）
//    消费方：generator extra-labels（REQ-GEN-021/081/082）
// ============================================================================

/** 默认 metadata 文件名（resourcesDir 下）。 */
export const EXTRA_LABELS_META_DEFAULT_FILES: readonly string[] = ["usa-labels-meta.json"];
/** P1 仓库/产物中是否存在默认 metadata 文件（提取时 = false，见 APPENDIX-DATA §6 缺口）。 */
export const EXTRA_LABELS_META_AVAILABLE_IN_REPO = false as const;
/** 无 metadata 时的行为：仅 warn，不生成默认 labels（extra-labels 仍可 --meta/--json/--all）。 */
export const EXTRA_LABELS_META_MISSING_BEHAVIOR = {
  warn: true,
  generatesDefaultLabels: false,
  overrideAllowedVia: ['--meta', '--no-meta', '--json'],
} as const;

// ============================================================================
// 7. Ferry 特殊常量（来源：libs/map/linestring.ts:84；generator/geo-json/map.ts:1051；populated-places.ts:18）
//    消费方：generator map ferry 线/名称/country（REQ-GEN-068/069）
// ============================================================================

/** ferry 名称国家后缀分隔符（en dash，两侧空格）。 */
export const FERRY_NAME_SEPARATOR = " – " as const;
/** 名称排序用"左上角"伪坐标（Number.MIN_SAFE_INTEGER 的二元组）。 */
export const FERRY_SORT_UPPER_LEFT = { x: Number.MIN_SAFE_INTEGER, y: Number.MIN_SAFE_INTEGER } as const;
/** UK 投影 workaround：跳过该 spline 控制点（Plymouth 附近）。 */
export const FERRY_TROUBLESOME_POINT = { x: -60546.875, y: -5859.375 } as const;
/** Travemünde 港口特判：token / 名称 / 首控制点旋转（-π/4）。 */
export const FERRY_TRAVEMUNDE = {
  token: "travemunde_p",
  name: "Travemünde",
  startRotation: -Math.PI / 4,
} as const;
/** ETS2 国家 code → ISO 3166-1 alpha-2（ferry 名称/国家显示；18 条）。 */
export const ETS2_ISO_A2: Readonly<Record<string, string>> = {
  "A": "AT",
  "B": "BE",
  "BIH": "BA",
  "EST": "EE",
  "F": "FR",
  "D": "DE",
  "H": "HU",
  "I": "IT",
  "RKS": "XK",
  "L": "LU",
  "NMK": "MK",
  "MNE": "ME",
  "N": "NO",
  "P": "PT",
  "SRB": "RS",
  "SLO": "SI",
  "E": "ES",
  "S": "SE",
};
/** ferry 中间点缺省（无 intermediatePoints 时直线）与 default speed 说明见 REQ-GEN-069；默认限速用于 graph ferry 边。 */
export const FERRY_GRAPH_DEFAULT_SPEED_MPH = 30 as const;

// ============================================================================
// 8. 支持版本矩阵（来源：parser sector/ppd/pmg/dds、scs-archive；REQ-PARSER-SCS/BIN/SEC）
//    消费方：parser Go 实现的版本 gate（README/REQ 对应条目）
// ============================================================================

/** 支持/可识别的二进制格式版本（未知版本行为按 P1：warn+continue 或 error-fatal）。 */
export const SUPPORTED_FORMAT_VERSIONS = {
  hashfs: { version: 2, hashMethod: 'CITY', magic: 'SCS#', unknownBehavior: 'archive-ignored-with-warning' },
  sectorBase: { version: 907, unknownBehavior: 'warn-and-continue' },
  prefabPpd: { version: 25, unknownBehavior: 'error-fatal' },
  modelPmg: { version: 21, unknownBehavior: 'error-fatal' },
  dds: { headerSize: 124, scsImageFormats: [78, 91, 88], unknownBehavior: 'error-fatal' },
  hashfsCompression: { supported: [0, 1, 3], unsupported: [2, 4] },
} as const;

/** SCS 图片格式值（hashfs IMG metadata imageFormat）→ 含义。 */
export const SCS_IMAGE_FORMATS: Readonly<Record<number, string>> = {
  78: 'BC3_UNORM_SRGB (DXT5)',
  91: 'B8G8R8A8_UNORM_SRGB',
  88: 'B8G8R8X8_UNORM',
};

/** sector item layout 版本键（P1 `SimpleItemStruct` + Compound；每个 ItemType 一个布局）。 */
export const SECTOR_ITEM_LAYOUTS: readonly string[] = [
  "Terrain", "Building", "Road", "Prefab", "Model", "Company", "Service", "CutPlane", "Mover", "NoWeather", "City", "Hinge", "MapOverlay", "Ferry", "Garage", "CameraPoint", "Trigger", "FuelPump", "Sign", "BusStop", "TrafficRule", "BezierPatch", "TrajectoryItem", "MapArea", "FarModel", "Curve", "CameraPath", "Cutscene", "Hookup", "VisibilityArea", "Gate", "Compound",
];

/** sector sign override attribute 版本（1..6；只有 5 = uint64 string 被用作 textItems）。 */
export const SECTOR_SIGN_ATTRIBUTE_VERSIONS: readonly number[] = [1, 2, 3, 4, 5, 6];
/** 被用作 text 的 attr 版本（其余版本解析后忽略）。 */
export const SECTOR_SIGN_TEXT_ATTRIBUTE_VERSION = 5 as const;

// ============================================================================
// 9. Sprite .mat 白名单（来源：parser/game-files/map-files-parser.ts:339 parseIconMatFiles）
//    消费方：parser icons 管线（REQ-PARSER-BIN-022..025）；generator spritesheet 输入（REQ-GEN-019/097）
// ============================================================================

/** material/ui/map/*.mat 白名单（不扫其他 .mat；共 16）。 */
export const SPRITE_MAT_WHITELIST: readonly string[] = [
  "viewpoint", "photo_sight_captured", "parking_ico", "gas_ico", "service_ico", "weigh_station_ico", "dealer_ico", "garage_large_ico", "recruitment_ico", "city_names_ico", "companies_ico", "road_numbers_ico", "map0", "map1", "map2", "map3",
];

/** .mat 扫描目录与 key 规则（P1 顺序：road → company → map whitelist）。 */
export const SPRITE_MAT_SCAN_DIRS = [
  { dir: 'material/ui/map/road', filenameFilter: (f: string) => f.startsWith('road_') && f.endsWith('.mat'), keyRule: 'strip ^road_ and .mat' },
  { dir: 'material/ui/company/small', filenameFilter: (f: string) => f.endsWith('.mat'), keyRule: 'strip .mat' },
  { dir: 'material/ui/map', filenameFilter: (f: string) => SPRITE_MAT_WHITELIST.includes(f.replace(/\.mat$/, '')) || SPRITE_MAT_WHITELIST.includes(f.split('/').pop()?.replace(/\.mat$/, '') ?? ''), keyRule: 'strip .mat; map0..3 → <map>-mapN' },
] as const;

/** map 边界拼图键（map0..3 四象限 → 2×2 stitched）。 */
export const SPRITE_MAP_TILE_KEYS: readonly string[] = ['map0', 'map1', 'map2', 'map3'];
/** 拼接后的输出键后缀（`<map>-map4k`）。 */
export const SPRITE_MAP4K_SUFFIX = '-map4k' as const;

// ============================================================================
// 10. 来源哈希（provenance；提取时的源文件 sha256，P4 评审可复核）
// ============================================================================

export const SOURCE_SHA256: Readonly<Record<string, string>> = {
  "constants": "66baffa4161d1c2c52035a07c815ca5a4f2692b8d5a3a2bd504eee38c1fbc5e3",
  "labels": "5c64f46c408aca6a240e7fb4e5b03e0ce55df449334fc1f6e784e673c71f4876",
  "roads": "d6031e83c3909aab13946e40ccd3c9aa903e4115bcaaab9d5d7dff8912da8d20",
  "graph": "99d8dccf0bcbf329bca0d4b43fcb194dd69377ad34c53cbfd02326994f53c96d",
  "linestring": "fe99a85cb7b466ed160d23fe57f6ee6ec8e8feb1aa23e4aac48004f5d3507e6f",
  "genMap": "c733c69eb49de7be89a8789dc6c7926bbb16a09cf53621cdeaabd3bb09e9a0e6",
  "populated": "c8eaa6bc848ba041395ff63e2384c5f3f4072cd518279dff1b11ffde00fa989e",
  "mapFiles": "d33c5e12729060ddfa1fd8d4896eff74d229d8ed3f207bb7dce70dc265034516",
  "extraLabels": "032b6562736dc9670ef881c4a4c12a0b0f95aa6e3db940593c0fafc179fcaca3",
  "sector": "c0eeadd8f3ed440b318549e6339c7a37c4b7303e856990f0e4ac836f0e8e7521",
  "ppd": "6dda5b017595ce3f0da634908d813a440494e0a13326f345d3f759904a7f304c",
  "pmg": "ee5295ed5f5d3242222e637d905c83fd1e9d2cd3842c98ea77e7edb2df891582",
  "dds": "7928a13466a4b17bdcb9e7f641bbd15798d48ec1f5c382106649d2b413a55705",
};

// ============================================================================
// 11. 自检（P4-M0 门禁；Go 侧常量测试逐项对照）
// ============================================================================

export interface AppendixCounts {
  readonly atsGuards: number;
  readonly atsScsSources: number;
  readonly ets2Guards: number;
  readonly ets2ScsSources: number;
  readonly atsCountries: number;
  readonly atsSelectableDlcs: number;
  readonly ets2SelectableDlcs: number;
  readonly companyBranchSuffixes: number;
  readonly companyBranchUnsuffixed: number;
  readonly dealerBrands: number;
  readonly laneSpeedClassRules: number;
  readonly spriteMatWhitelist: number;
  readonly ets2IsoA2: number;
  readonly sectorItemLayouts: number;
}

export const APPENDIX_COUNTS: AppendixCounts = {
  atsGuards: Object.keys(ATS_DLC_GUARDS).length,
  atsScsSources: Object.keys(ATS_SCS_SOURCE_TO_DLC_GUARD).length,
  ets2Guards: Object.keys(ETS2_DLC_GUARDS).length,
  ets2ScsSources: Object.keys(ETS2_SCS_SOURCE_TO_DLC_GUARD).length,
  atsCountries: Object.keys(ATS_COUNTRY_ID_TO_DLC_GUARD).length,
  atsSelectableDlcs: ATS_SELECTABLE_DLCS.length,
  ets2SelectableDlcs: ETS2_SELECTABLE_DLCS.length,
  companyBranchSuffixes: Object.keys(COMPANY_BRANCH_SUFFIX).length,
  companyBranchUnsuffixed: COMPANY_BRANCH_UNSUFFIXED.length,
  dealerBrands: Object.keys(DEALER_LABEL_EXPLICIT).length + DEALER_LABEL_UPPERCASE.length + DEALER_LABEL_CAPITALIZE.length,
  laneSpeedClassRules: LANE_SPEED_CLASS_RULES.length,
  spriteMatWhitelist: SPRITE_MAT_WHITELIST.length,
  ets2IsoA2: Object.keys(ETS2_ISO_A2).length,
  sectorItemLayouts: SECTOR_ITEM_LAYOUTS.length,
};

/** 自检：数量 + 交叉不变量；返回 errors（空数组 = PASS）。 */
export function verifyAppendixData(): { ok: boolean; errors: string[]; counts: AppendixCounts } {
  const errors: string[] = [];
  const check = (cond: boolean, msg: string) => { if (!cond) errors.push(msg); };
  const atsGuardKeys = Object.keys(ATS_DLC_GUARDS).map(Number).sort((a, b) => a - b);
  check(atsGuardKeys.length === 70, 'ATS guards must be 70, got ' + atsGuardKeys.length);
  check(atsGuardKeys.every((k, i) => k === i), 'ATS guard keys must be contiguous 0..69');
  check(Object.keys(ATS_SCS_SOURCE_TO_DLC_GUARD).length === 20, 'ATS scs mapping must be 20');
  check(Object.keys(ETS2_DLC_GUARDS).length === 26, 'ETS2 guards must be 26');
  check(Object.keys(ETS2_SCS_SOURCE_TO_DLC_GUARD).length === 15, 'ETS2 scs mapping must be 15');
  check(Object.keys(ATS_COUNTRY_ID_TO_DLC_GUARD).length === 20, 'ATS country mapping must be 20');
  check(ATS_SELECTABLE_DLCS.length === 19, 'ATS selectable DLCs must be 19');
  check(ETS2_SELECTABLE_DLCS.length === 12, 'ETS2 selectable DLCs must be 12');
  const atsEnumSet = new Set(ATS_DLC_ENUM_ORDER);
  const etsEnumSet = new Set(ETS2_DLC_ENUM_ORDER);
  for (const [g, dlcs] of Object.entries(ATS_DLC_GUARDS)) {
    for (const d of dlcs) check(atsEnumSet.has(d), 'ATS guard ' + g + ' unknown DLC ' + d);
  }
  for (const [g, dlcs] of Object.entries(ETS2_DLC_GUARDS)) {
    for (const d of dlcs) check(etsEnumSet.has(d), 'ETS2 guard ' + g + ' unknown DLC ' + d);
  }
  for (const [scs, guard] of Object.entries(ATS_SCS_SOURCE_TO_DLC_GUARD)) {
    check(atsGuardKeys.includes(guard), 'ATS scs ' + scs + ' guard ' + guard + ' missing');
  }
  for (const [scs, guard] of Object.entries(ETS2_SCS_SOURCE_TO_DLC_GUARD)) {
    check(Object.prototype.hasOwnProperty.call(ETS2_DLC_GUARDS, guard), 'ETS2 scs ' + scs + ' guard ' + guard + ' missing');
  }
  for (const [country, guard] of Object.entries(ATS_COUNTRY_ID_TO_DLC_GUARD)) {
    check(atsGuardKeys.includes(guard), 'ATS country ' + country + ' guard ' + guard + ' missing');
    if (guard !== 0) check((ATS_DLC_GUARDS[guard] ?? []).length === 1, 'ATS country ' + country + ' guard ' + guard + ' must be singleton');
  }
  check(Object.keys(ATS_COUNTRY_IDS).length === 20, 'ATS country ids must be 20');
  check(Object.keys(ATS_COUNTRY_IDS).every(n => Object.prototype.hasOwnProperty.call(ATS_COUNTRY_ID_TO_DLC_GUARD, n)), 'country ids/guards key mismatch');
  check(ATS_DLC_GUARDS[0].length === 0, 'ATS guard 0 must be empty');
  check(ETS2_DLC_GUARDS[0].length === 0, 'ETS2 guard 0 must be empty');
  const atsEmpty = Object.entries(ATS_DLC_GUARDS).filter(([, v]) => v.length === 0).map(([k]) => Number(k)).sort((a, b) => a - b);
  check(atsEmpty.join(',') === '0,58,59,60,61,62,63,64,65,66,67,68,69', 'ATS empty guards must be 0 and 58..69 (unknown-new-DLC policy)');
  const etsEmpty = Object.entries(ETS2_DLC_GUARDS).filter(([, v]) => v.length === 0).map(([k]) => Number(k));
  check(etsEmpty.length === 1 && etsEmpty[0] === 0, 'ETS2 empty guards must be only 0');
  check(ATS_SELECTABLE_DLCS.every(d => atsEnumSet.has(d)), 'ATS selectable DLC must be in enum order');
  check(ETS2_SELECTABLE_DLCS.every(d => etsEnumSet.has(d)), 'ETS2 selectable DLC must be in enum order');
  check(atsEnumSet.size === 20 && etsEnumSet.size === 13, 'DLC enum sizes must be ATS 20 / ETS2 13');
  check(COMPANY_BRANCH_UNSUFFIXED.every(t => !Object.prototype.hasOwnProperty.call(COMPANY_BRANCH_SUFFIX, t)), 'branch suffix/unsuffixed overlap');
  check(Object.values(COMPANY_BRANCH_SUFFIX).every(s => s.length > 0), 'branch suffix must be non-empty');
  const dealerAll = [...Object.keys(DEALER_LABEL_EXPLICIT), ...DEALER_LABEL_UPPERCASE, ...DEALER_LABEL_CAPITALIZE];
  check(dealerAll.length === 13 && new Set(dealerAll).size === 13, 'dealer brands must be 13 unique');
  check(LANE_SPEED_CLASS_RULES.length === 6 && LANE_SPEED_CLASS_RULES[5].fallback === true, 'lane speed rules must be 6 with last fallback');
  check(EXTRA_LABELS_META_DEFAULT_FILES.length === 1, 'extra labels default meta must be 1');
  check(Object.keys(ETS2_ISO_A2).length === 18, 'ETS2 iso map must be 18');
  check(FERRY_TROUBLESOME_POINT.x === -60546.875 && FERRY_TROUBLESOME_POINT.y === -5859.375, 'ferry troublesome point mismatch');
  check(FERRY_TRAVEMUNDE.token === 'travemunde_p' && FERRY_TRAVEMUNDE.name === 'Travemünde', 'ferry travemunde mismatch');
  check(SUPPORTED_FORMAT_VERSIONS.hashfs.version === 2, 'hashfs version must be 2');
  check(SUPPORTED_FORMAT_VERSIONS.sectorBase.version === 907, 'sector version must be 907');
  check(SUPPORTED_FORMAT_VERSIONS.prefabPpd.version === 25, 'ppd version must be 25');
  check(SUPPORTED_FORMAT_VERSIONS.modelPmg.version === 21, 'pmg version must be 21');
  check(SUPPORTED_FORMAT_VERSIONS.dds.scsImageFormats.length === 3, 'scs image formats must be 3');
  check(SECTOR_ITEM_LAYOUTS.length === 32, 'sector item layouts must be 32');
  check(SECTOR_SIGN_ATTRIBUTE_VERSIONS.join(',') === '1,2,3,4,5,6', 'sign attr versions must be 1..6');
  check(SPRITE_MAT_WHITELIST.length === 16 && new Set(SPRITE_MAT_WHITELIST).size === 16, 'sprite mat whitelist must be 16 unique');
  check(SPRITE_MAP_TILE_KEYS.join(',') === 'map0,map1,map2,map3', 'map tile keys mismatch');
  return { ok: errors.length === 0, errors, counts: APPENDIX_COUNTS };
}

/** 自检结果常量（import 即可取；测试可断言 ok===true）。 */
export const APPENDIX_VERIFY_RESULT = verifyAppendixData();

