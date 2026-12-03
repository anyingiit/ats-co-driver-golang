package def

import (
	"strings"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
)

func rootOf(t *testing.T, text string) *jsonObject {
	t.Helper()
	root, _, err := parseSIIText([]byte(text))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	return root
}

func TestSIIDuplicateUnitMerging(t *testing.T) {
	root := rootOf(t, "SiiNunit {\nunit_a : .type_a { x: 1 }\nunit_a : .type_a { y: 2 }\n}\n")
	unit := asObject(rootGet(root, "unitA"))
	props := asObject(rootGet(unit, ".type_a"))
	if v, _ := asFloat(rootGet(props, "x")); v != 1 {
		t.Fatalf("merged x = %v", rootGet(props, "x"))
	}
	if v, _ := asFloat(rootGet(props, "y")); v != 2 {
		t.Fatalf("merged y = %v", rootGet(props, "y"))
	}
	// Scalar then indexed array: the array wins but keeps the scalar position.
	root = rootOf(t, "SiiNunit {\nunit_a : .type_a { v: 9\nv[]: 1\nv[]: 2\nw[]: 3\nw: 4\n}\n}\n")
	props = asObject(rootGet(asObject(rootGet(root, "unitA")), ".type_a"))
	if arr := asArray(rootGet(props, "v")); len(arr) != 2 {
		t.Fatalf("scalar then array = %v", arr)
	}
	if scalar, ok := props.Get("w"); ok {
		if arr, isArr := scalar.([]any); isArr && len(arr) != 1 {
			t.Fatalf("array then scalar = %v", scalar)
		}
	}
}

func TestSIIIncludeAndEncryption(t *testing.T) {
	// Non-string include path is recorded as an empty include (defensive path).
	root, includes, err := parseSIIText([]byte("SiiNunit { @include nope }"))
	if err != nil || root.Len() != 0 || len(includes) != 1 || includes[0] != "" {
		t.Fatalf("include without string: root=%v includes=%v err=%v", root.Keys(), includes, err)
	}
	// 3nk payload decryption path.
	plain := []byte("SiiNunit { unit_a : .x { name: \"v\" } }")
	key := byte(7)
	enc := make([]byte, 6+len(plain))
	copy(enc, "3nK")
	enc[5] = key
	k := key
	for i, b := range plain {
		enc[6+i] = b ^ ((((k << 2) ^ (k ^ 0xFF)) << 3) ^ k)
		k++
	}
	if _, _, err := parseSIIText(enc); err != nil {
		t.Fatalf("3nk parse: %v", err)
	}
	if _, _, err := parseSIIText([]byte("3nK")); err == nil {
		t.Fatal("truncated 3nk must fail")
	}
}

func TestSIINestedAndUnquoteBranches(t *testing.T) {
	root := rootOf(t, "SiiNunit {\nunit_a : .x {\nouter : .inner {\nouter : .inner { deep: 1 }\n}\n}\n}\n")
	outer := asObject(rootGet(asObject(rootGet(asObject(rootGet(root, "unitA")), ".x")), "outer"))
	inner := asObject(rootGet(outer, ".inner"))
	if inner == nil {
		t.Fatalf("nested merge = %v", outer.Keys())
	}
	// Unknown escapes stay, invalid UTF-8 bytes become U+FFFD.
	if got := unquoteSII("\"a\\q\""); got != "a\\q" {
		t.Fatalf("unknown escape = %q", got)
	}
	if got := unquoteSII("\"\xff\""); !strings.Contains(got, "\uFFFD") {
		t.Fatalf("invalid utf8 = %q", got)
	}
	if got := camelCase("a_B_trailing_"); got != "a_BTrailing_" {
		t.Fatalf("camelCase = %q", got)
	}
}

func TestSIINumberBranches(t *testing.T) {
	cases := []string{"1.", "1e", "1e+", "-", "+", "01", ".5"}
	for _, c := range cases {
		if isNumberLiteral(c) {
			t.Fatalf("isNumberLiteral(%q) = true", c)
		}
	}
	if !isNumberLiteral("1e+3") || !isNumberLiteral("1.5e-3") || !isNumberLiteral("-12") {
		t.Fatal("valid number literals rejected")
	}
	if _, err := lexSII("&402000000"); err == nil {
		t.Fatal("overlong binary float must fail")
	}
}

func TestAchievementErrorBranches(t *testing.T) {
	p := newInternalPipeline(newMemEntries())
	badRoots := map[string]string{
		"visit":        "achievement_visit_city_data : .achievement.a { cities[]: x }",
		"deliveryLog":  "achievement_delivery_log_data : .achievement.a { cargos[]: x }",
		"delivery":     "achievement_delivery : .achievement.a { } achievement_delivery_company : .a.b { company_name: c city_name: c }",
		"eachCompany":  "achievement_each_company_data : .achievement.a { targets[]: x }",
		"trigger":      "achievement_trigger_data : .achievement.a { target: 1 }",
		"deliverCargo": "achievement_deliver_cargo_data : .achievement.a { targets[]: x }",
		"eachPoint":    "achievement_each_delivery_point : .achievement.a { sources[]: x }",
		"ferry":        "achievement_ferry_data : .achievement.a { endpoint_a: a }",
		"limit":        "achievement_limit_data : .achievement.a { }",
		"cityPoint":    "achievement_delivery : .achievement.a { } achievement_delivery_point_city : .achievement.a { city_name: x }",
	}
	converters := []func(*jsonObject) error{
		p.processVisitCityData, p.processDeliveryLogData, p.processDeliveryCompanies,
		p.processEachCompanyData, p.processTriggerData, p.processDeliverCargoData,
		p.processEachDeliveryPoint, p.processFerryData, p.processLimitData,
		p.processDeliveryPointCities,
	}
	names := []string{"visit", "deliveryLog", "delivery", "eachCompany", "trigger", "deliverCargo", "eachPoint", "ferry", "limit", "cityPoint"}
	for i, converter := range converters {
		if err := converter(rootOf(t, "SiiNunit { "+badRoots[names[i]]+" }")); err == nil {
			t.Fatalf("converter %s accepted invalid record", names[i])
		}
	}
	// Special transport: delivery map exists but the record is not an object.
	if err := p.processSpecialTransport(rootOf(t, "SiiNunit { achievement_delivery : .achievement.st_all_route { } }")); err == nil {
		t.Fatal("special transport without name must fail")
	}
	// deliveryPointCity: delivery record without condition.
	if err := p.processDeliveryPointCities(rootOf(t, "SiiNunit { achievement_delivery : .achievement.a { } achievement_delivery_point_city : .achievement.a { city_name: x } }")); err == nil {
		t.Fatal("deliveryPointCity missing condition must fail")
	}
	// Invalid condition keys.
	badCondition := "SiiNunit { achievement_delivery : .achievement.a { condition: nodot } achievement_delivery_company : .a.b { company_name: c } }"
	if err := p.processDeliveryCompanies(rootOf(t, badCondition)); err == nil {
		t.Fatal("invalid condition must fail")
	}
	if err := p.processAchievementsFile(rootOf(t, "SiiNunit { achievement_limit_data : .achievement.a { } }")); err == nil {
		t.Fatal("processAchievementsFile must propagate errors")
	}
	// Missing required company name in a delivery company record.
	root := rootOf(t, "SiiNunit { achievement_delivery : .achievement.a { condition: .a.c } achievement_delivery_company : .a.b { city_name: c } }")
	if err := p.processDeliveryCompanies(root); err == nil {
		t.Fatal("delivery company without name must fail")
	}
}

func TestCityCountryErrorBranches(t *testing.T) {
	p := newInternalPipeline(newMemEntries())
	entries := newMemEntries().add("def/city.sui", "SiiNunit {}")
	p.entries = entries
	entries.files["def/city.sui"] = []byte("x") // invalid SII
	if err := p.parseCityFile("def/city.sui", 0); err == nil {
		t.Fatal("invalid city SII must fail")
	}
	p.entries = newMemEntries().add("def/city.sui", "SiiNunit { city_data : .bad { city_name: x } }")
	if err := p.parseCityFile("def/city.sui", 0); err == nil {
		t.Fatal("bad city token must fail")
	}
	countryCases := []string{
		"country_data : country.data.x { }",
		"country_data : .x { }",
		"country_data : country.data.x { name: n }",
		"country_data : country.data.x { name: n name_localized: l }",
		"country_data : country.data.x { name: n name_localized: l country_code: C }",
		"country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 }",
		"country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 pos: (0, 0, 0) }",
		"country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 pos: (0, 0, 0) fuel_price: 1 }",
		"country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 pos: (0, 0, 0) fuel_price: 1 time_zone: 1 }",
		"country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 pos: (0, 0, 0) fuel_price: 1 time_zone: 1 time_zone_name: t }",
	}
	for i, c := range countryCases {
		entries := newMemEntries().add("def/country/x.sui", "SiiNunit { "+c+" }").add("def/country/x/speed_limits.sii", "SiiNunit {}")
		p := newInternalPipeline(entries)
		if err := p.parseCountryFile("def/country/x.sui"); err == nil {
			t.Fatalf("country case %d must fail", i)
		}
	}
	// Secondary time zone area without a matching time zone value.
	entries = newMemEntries().
		add("def/country/x.sui", "SiiNunit { country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 pos: (0, 0, 0) fuel_price: 1 time_zone: 1 time_zone_name: t secondary_time_zone_area[]: (1, 2, 3, 4) } }").
		add("def/country/x/speed_limits.sii", "SiiNunit { country_speed_limit : .speed_limit.truck { lane_speed_class[]: local_road } }")
	p = newInternalPipeline(entries)
	if err := p.parseCountryFile("def/country/x.sui"); err != nil {
		t.Fatalf("country without secondary tz values: %v", err)
	}
	// Speed limits with empty value arrays exercise the padding helper.
	entries = newMemEntries().
		add("def/country/x.sui", "SiiNunit { country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 pos: (0, 0, 0) fuel_price: 1 time_zone: 1 time_zone_name: t } }").
		add("def/country/x/speed_limits.sii", "SiiNunit { country_speed_limit : .speed_limit.truck { lane_speed_class[]: local_road } }")
	p = newInternalPipeline(entries)
	if err := p.parseCountryFile("def/country/x.sui"); err != nil {
		t.Fatalf("speed limits empty arrays: %v", err)
	}
	country, _ := p.result.Countries.Get("x")
	entry, _ := country.TruckSpeedLimits.Get("localRoad")
	if entry.Limit != 0 || entry.MaxLimit != 0 || entry.UrbanLimit != 0 {
		t.Fatalf("padded entry = %+v", entry)
	}
}

func TestCompanyCargoErrorBranches(t *testing.T) {
	p := newInternalPipeline(newMemEntries())
	if err := p.parseCompanyFile("def/company/missing.sui", 0); err == nil {
		t.Fatal("missing company file must fail")
	}
	entries := newMemEntries().add("def/company/x.sui", "SiiNunit { company_permanent : company.bad { name: n } }")
	p = newInternalPipeline(entries)
	if err := p.parseCompanyFile("def/company/x.sui", 0); err == nil {
		t.Fatal("bad company token must fail")
	}
	entries = newMemEntries().
		add("def/company/x.sui", "SiiNunit { company_permanent : company.permanent.x { name: n } }").
		addDir("def/company/x/editor", []string{"missing.sii"}, nil)
	p = newInternalPipeline(entries)
	if err := p.parseCompanyFile("def/company/x.sui", 0); err == nil {
		t.Fatal("missing editor file must fail")
	}
	entries = newMemEntries().
		add("def/company/x.sui", "SiiNunit { company_permanent : company.permanent.x { name: n } }").
		addDir("def/company/x/out", []string{"missing.sii"}, nil)
	p = newInternalPipeline(entries)
	if err := p.parseCompanyFile("def/company/x.sui", 0); err == nil {
		t.Fatal("missing cargo-out file must fail")
	}
	// Unknown company subdirectory listing failure.
	p = newInternalPipeline(newMemEntries())
	if err := p.completeCompanyDirs(); err == nil {
		t.Fatal("completeCompanyDirs must propagate listing errors")
	}
	// Cargo token errors.
	entries = newMemEntries().add("def/cargo.sui", "SiiNunit { cargo_data : .bad { name: n } }")
	p = newInternalPipeline(entries)
	if err := p.parseCargoFile("def/cargo.sui", 0); err == nil {
		t.Fatal("bad cargo token must fail")
	}
}

func TestFerryErrorBranches(t *testing.T) {
	entries := newMemEntries().
		add("def/ferry.sui", "SiiNunit { ferry_data : .bad { ferry_name: n } }").
		addDir("def/ferry/connection", []string{"a.sii"}, nil)
	p := newInternalPipeline(entries)
	if err := p.parseFerryFile("def/ferry.sui", 0); err == nil {
		t.Fatal("bad ferry token must fail")
	}
	// Connection with too few key segments is skipped; nil ferryConnection skipped.
	entries = newMemEntries().
		add("def/ferry.sui", "SiiNunit { ferry_data : ferry.a { ferry_name: n } }").
		addDir("def/ferry/connection", []string{"a.sii", "b.sii", "c.sii"}, nil).
		add("def/ferry/connection/a.sii", "SiiNunit { ferry_connection : conn.bad { } }").
		add("def/ferry/connection/b.sii", "SiiNunit { }").
		add("def/ferry/connection/c.sii", "SiiNunit { ferry_connection : conn.a.b { time: 1 distance: 1 } }")
	p = newInternalPipeline(entries)
	if err := p.parseFerryFile("def/ferry.sui", 0); err == nil {
		t.Fatal("connection without price must fail")
	}
	entries = newMemEntries().
		add("def/ferry.sui", "SiiNunit { ferry_data : ferry.a { ferry_name: n } }").
		addDir("def/ferry/connection", []string{"c.sii"}, nil).
		add("def/ferry/connection/c.sii", "SiiNunit { ferry_connection : conn.a.b { price: 1 distance: 1 } }")
	p = newInternalPipeline(entries)
	if err := p.parseFerryFile("def/ferry.sui", 0); err == nil {
		t.Fatal("connection without time must fail")
	}
	entries = newMemEntries().
		add("def/ferry.sui", "SiiNunit { ferry_data : ferry.a { ferry_name: n } }").
		addDir("def/ferry/connection", []string{"c.sii"}, nil).
		add("def/ferry/connection/c.sii", "SiiNunit { ferry_connection : conn.a.b { price: 1 time: 1 } }")
	p = newInternalPipeline(entries)
	if err := p.parseFerryFile("def/ferry.sui", 0); err == nil {
		t.Fatal("connection without distance must fail")
	}
}

func TestWorldErrorBranches(t *testing.T) {
	p := newInternalPipeline(newMemEntries())
	roots := []*jsonObject{
		rootOf(t, "SiiNunit { prefab_model : prefab { name: n } }"),
		rootOf(t, "SiiNunit { prefab_model : prefab.x { name: n } }"),
		rootOf(t, "SiiNunit { model_def : model { } }"),
		rootOf(t, "SiiNunit { sign_model : sign { model_desc: /x.pmd } }"),
		rootOf(t, "SiiNunit { road_look : road { name: n } }"),
	}
	if err := p.processPrefabJson(roots[0]); err == nil {
		t.Fatal("bad prefab token must fail")
	}
	if err := p.processPrefabJson(roots[1]); err == nil {
		t.Fatal("prefab without prefabDesc must fail")
	}
	if err := p.processModelJson(roots[2]); err == nil {
		t.Fatal("bad model token must fail")
	}
	if err := p.processSignJson(roots[3]); err == nil {
		t.Fatal("bad sign token must fail")
	}
	if err := p.processRoadLookJson(roots[4]); err == nil {
		t.Fatal("bad road look token must fail")
	}
	if pairs := asNumberPairs([]any{[]any{}, 1.0}); len(pairs) != 0 {
		t.Fatalf("asNumberPairs = %v", pairs)
	}
}

func TestMileageRouteErrorBranches(t *testing.T) {
	entries := newMemEntries().add("def/sign/mileage_targets.sii", "SiiNunit {}")
	p := newInternalPipeline(entries)
	if err := p.parseMileageTargets(); err != nil {
		t.Fatalf("mileage without root: %v", err)
	}
	entries = newMemEntries().add("def/sign/mileage_targets.sii", "SiiNunit { mileage_target : mileage { editor_name: e default_name: d distance_offset: 0 } }")
	p = newInternalPipeline(entries)
	if err := p.parseMileageTargets(); err == nil {
		t.Fatal("bad mileage token must fail")
	}
	entries = newMemEntries().add("def/sign/mileage_targets.sii", "SiiNunit { mileage_target : mileage.x { editor_name: e distance_offset: 0 } }")
	p = newInternalPipeline(entries)
	if err := p.parseMileageTargets(); err == nil {
		t.Fatal("mileage without default name must fail")
	}
	// nodeUid with a non-integer value falls into the debug-skip branch.
	entries = newMemEntries().add("def/sign/mileage_targets.sii", "SiiNunit { mileage_target : mileage.x { editor_name: e default_name: d distance_offset: 0 node_uid: 1.5 } }")
	p = newInternalPipeline(entries)
	if err := p.parseMileageTargets(); err != nil {
		t.Fatalf("mileage nodeUid fallback: %v", err)
	}
	if p.result.MileageTargets.Len() != 0 {
		t.Fatal("fractional nodeUid must be skipped")
	}
	// Routes: missing route root and bad route token.
	entries = newMemEntries().
		add("def/oversize_offer_data.sii", "SiiNunit { oversize_offer_data : spec_offer.a { route: route_data.a cargo: cargo.x } }").
		add("def/route.sii", "SiiNunit {}")
	p = newInternalPipeline(entries)
	p.files = []string{"oversize_offer_data.sii", "route.sii"}
	if err := p.parseRoutes(); err != nil {
		t.Fatalf("routes without routeData: %v", err)
	}
	entries = newMemEntries().
		add("def/oversize_offer_data.sii", "SiiNunit { oversize_offer_data : spec_offer.a { route: route_data.a cargo: cargo.x } }").
		add("def/route.sii", "SiiNunit { route_data : route_data { from_city: a to_city: b } }")
	p = newInternalPipeline(entries)
	p.files = []string{"oversize_offer_data.sii", "route.sii"}
	if err := p.parseRoutes(); err == nil {
		t.Fatal("bad route token must fail")
	}
	entries = newMemEntries().
		add("def/oversize_offer_data.sii", "SiiNunit { oversize_offer_data : spec_offer.a { route: route_data.a cargo: cargo.x } }").
		add("def/route.sii", "SiiNunit { route_data : route_data.a { to_city: b } }")
	p = newInternalPipeline(entries)
	p.files = []string{"oversize_offer_data.sii", "route.sii"}
	if err := p.parseRoutes(); err == nil {
		t.Fatal("route without fromCity must fail")
	}
}

func TestJSONBranchCoverage(t *testing.T) {
	// Cargo raw overrides: name/overweight/valuable/fragility/unitLoadTime present.
	cargo := &Cargo{
		Token: "x", Name: "clean", NameLocalized: "@@x@@", Fragility: 0.5,
		Overweight: false, Valuable: true, UnitLoadTime: 2, DLCGuard: 1,
		Raw: jsonx.KVList{
			{Key: "name", Value: "raw"},
			{Key: "overweight", Value: "false"},
			{Key: "valuable", Value: "true"},
			{Key: "fragility", Value: 0.2},
			{Key: "unitLoadTime", Value: 9},
		},
	}
	rendered := jsonx.MarshalJSONString(cargo.jsonValue())
	if strings.Contains(rendered, "overweight") {
		t.Fatalf("false overweight must be omitted: %s", rendered)
	}
	if !strings.Contains(rendered, "\"valuable\": true") {
		t.Fatalf("valuable missing: %s", rendered)
	}
	if !strings.Contains(rendered, "\"fragility\": 0.5") || !strings.Contains(rendered, "\"unitLoadTime\": 2") {
		t.Fatalf("cargo overrides: %s", rendered)
	}
	// Route without a raw property list uses the typed fallback fields.
	result := newResult()
	result.Routes.Set("r", &Route{Token: "r", FromCity: "a", ToCity: "b", CargoTokens: []string{"c"}})
	routes := result.RoutesJSON()
	if len(routes) != 1 {
		t.Fatalf("routes = %v", routes)
	}
	routeJSON := jsonx.MarshalJSONString(routes[0])
	if !strings.Contains(routeJSON, "\"fromCity\": \"a\"") || !strings.Contains(routeJSON, "\"cargoTokens\"") {
		t.Fatalf("route fallback JSON = %s", routeJSON)
	}
	// Unknown achievement type renders token+type only.
	achievement := &Achievement{Token: "a", Type: "unknown"}
	if got := jsonx.MarshalJSONString(achievement.jsonValue()); !strings.Contains(got, "\"type\": \"unknown\"") {
		t.Fatalf("unknown achievement = %s", got)
	}
}

func TestOrderedZeroValueAndUint(t *testing.T) {
	var ordered Ordered[int]
	ordered.Set("a", 1)
	if v, ok := ordered.Get("a"); !ok || v != 1 {
		t.Fatalf("zero Ordered Get = %v %v", v, ok)
	}
	if _, ok := asOptionalUint64(uint64(7)); !ok {
		t.Fatal("uint64 conversion failed")
	}
	if _, ok := asOptionalUint64("x"); ok {
		t.Fatal("string conversion must fail")
	}
}
