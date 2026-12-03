package parser

import (
	"math"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/logger"
)

func encrypt3nk(plain []byte, key byte) []byte {
	out := make([]byte, 6+len(plain))
	copy(out, "3nK")
	out[5] = key
	k := key
	for i, b := range plain {
		out[6+i] = b ^ ((((k << 2) ^ (k ^ 0xFF)) << 3) ^ k)
		k++
	}
	return out
}

func parseRichOK(t *testing.T, mutate func(*defFixture)) *def.Result {
	t.Helper()
	f := richDefFixture()
	mutate(f)
	result, err := def.Parse(f.entries(), def.Options{Application: def.ATS, Logger: logger.New(logger.Debug)})
	if err != nil {
		t.Fatalf("def.Parse: %v", err)
	}
	return result
}

func parseRichErr(t *testing.T, mutate func(*defFixture)) error {
	t.Helper()
	f := richDefFixture()
	mutate(f)
	_, err := def.Parse(f.entries(), def.Options{Application: def.ATS, Logger: logger.New(logger.Warn)})
	if err == nil {
		t.Fatal("expected def.Parse error")
	}
	return err
}

func TestDefEmptyIncludeTargets(t *testing.T) {
	result := parseRichOK(t, func(f *defFixture) {
		f.file("def/city/empty.sui", "SiiNunit { }")
		f.dir("def/city", []string{"austin.sui", "beta.sui", "escaped.sui", "phoenix.sui", "empty.sui"}, nil)
		f.file("def/city.sii", "SiiNunit { @include \"city/empty.sui\" @include \"city/austin.sui\" @include \"city/beta.sui\" @include \"/def/city/escaped.sui\" }")
		f.file("def/country/empty.sui", "SiiNunit { }")
		f.dir("def/country", []string{"california.sui", "nevada.sui", "empty.sui"}, []string{"california", "nevada"})
		f.file("def/country.sii", "SiiNunit { @include \"country/empty.sui\" @include \"country/california.sui\" @include \"country/nevada.sui\" }")
	})
	if result.Cities.Len() != 4 || result.Countries.Len() != 2 {
		t.Fatalf("empty include targets changed counts: cities=%d countries=%d", result.Cities.Len(), result.Countries.Len())
	}
}

func TestDefWorldNilRoots(t *testing.T) {
	result := parseRichOK(t, func(f *defFixture) {
		for _, name := range []string{"prefab.sii", "model.sii", "sign.sii", "road_look.sii", "model.dlc_arizona.sii"} {
			f.file("def/world/"+name, "SiiNunit { }")
		}
	})
	if result.Prefabs.Len() != 0 || result.Models.Len() != 0 || result.Signs.Len() != 0 || result.RoadLooks.Len() != 0 {
		t.Fatalf("empty world roots produced records")
	}
}

func TestDefModelSkipBranches(t *testing.T) {
	parseRichOK(t, func(f *defFixture) {
		f.file("def/world/model.sii", "SiiNunit {\n"+
			"model_def : model.a { vegetation_model: \"\" model_desc: \"\" }\n"+
			"model_def : model.b { model_desc: nil }\n"+
			"model_def : model.c { model_desc: \"/model/props/prop.pmd\" }\n"+
			"model_def : model.d { model_desc: \"/model/building/missing.pmd\" }\n"+
			"model_def : model.e { model_desc: \"/model/panorama/city/building_v3.pmd\" }\n"+
			"}\n")
	})
}

func TestDefSpeedLimitBranches(t *testing.T) {
	result := parseRichOK(t, func(f *defFixture) {
		f.file("def/country/california/speed_limits.sii", "SiiNunit { country_speed_limit : .speed_limit.truck { lane_speed_class[]: local_road } }")
		f.file("def/country/california.sui", "country_data : country.data.california {\n"+
			"country_id: 1 name: California name_localized: \"@@california@@\" country_code: CA\n"+
			"pos: (-100000, 0, 4000) fuel_price: 2.5 time_zone: -420 time_zone_name: \"@@tz@@"+"\"\n"+
			"secondary_time_zone_area[]: (-71000, -69400, 5969.92, 6700)\n}\n")
	})
	california, _ := result.Countries.Get("california")
	entry, _ := california.TruckSpeedLimits.Get("localRoad")
	if entry.Limit != 0 || entry.MaxLimit != 0 || entry.UrbanLimit != 0 {
		t.Fatalf("padded speed limit = %+v", entry)
	}
	if len(california.SecondaryTimeZones) != 1 || california.SecondaryTimeZones[0].TimeZone != 0 {
		t.Fatalf("short secondary time zone = %+v", california.SecondaryTimeZones)
	}
}

func TestDefCargoRawBranches(t *testing.T) {
	result := parseRichOK(t, func(f *defFixture) {
		f.file("def/cargo/bottles.sui", "cargo_data: cargo.bottles {\n"+
			"name: \"@@cn_bottles@@\" volume: 9007199254740993 mass: 715.3 unit_reward_per_km: 0.635\n"+
			"body_types[]: dryvan nested : .n { a: 1 }\n}\n")
	})
	bottles, _ := result.Cargoes.Get("bottles")
	if bottles.Volume != 9007199254740992 {
		t.Fatalf("big volume = %v", bottles.Volume)
	}
	rendered := jsonx.MarshalJSONString(result.CargoesJSON())
	if !strings.Contains(rendered, "\"nested\": {") {
		t.Fatalf("nested raw cargo property missing: %s", rendered)
	}
}

func TestDefRoadLookRawBranches(t *testing.T) {
	result := parseRichOK(t, func(f *defFixture) {
		f.file("def/world/road_look.sii", "SiiNunit {\n"+
			"road_look : road.r5 { name: r5 lanes_left: single_lane lane_offsets_left[]: () }\n}\n")
	})
	r5, _ := result.RoadLooks.Get("r5")
	if strings.Join(r5.LanesLeft, ",") != "single_lane" || r5.LaneOffset != nil {
		t.Fatalf("scalar lanes road look = %+v", r5)
	}
}

func TestDefMileageExtraBranches(t *testing.T) {
	result := parseRichOK(t, func(f *defFixture) {
		f.file("def/sign/mileage_targets.sii", "SiiNunit {\n"+
			"mileage_target : mileage.fractional { editor_name: e default_name: d distance_offset: 0 node_uid: 1.5 }\n}\n")
	})
	if result.MileageTargets.Len() != 0 {
		t.Fatalf("fractional nodeUid target = %v", result.MileageTargets.Keys())
	}
	// Offers whose route does not match any route entry are ignored.
	result = parseRichOK(t, func(f *defFixture) {
		f.file("def/oversize_offer_data.sii", "SiiNunit {\n"+
			"oversize_offer_data : spec_offer.extra { route: route_data.r3 cargo: cargo.x }\n}\n")
	})
	if got := strings.Join(result.Routes.Keys(), ","); got != "r1,r2" {
		t.Fatalf("routes = %s", got)
	}
	// No routeData root at all.
	result = parseRichOK(t, func(f *defFixture) {
		f.file("def/route.sii", "SiiNunit { }")
	})
	if result.Routes.Len() != 0 {
		t.Fatalf("routes without routeData = %v", result.Routes.Keys())
	}
}

func TestDefPhotoAlbumSkipBranches(t *testing.T) {
	result := parseRichOK(t, func(f *defFixture) {
		f.dir("def/photo_album", []string{"cities.sui", "photo_album.sii", "landmarks.sui", "readme.txt", "extra.sui"}, nil)
		f.file("def/photo_album/extra.sui", "photo_album_item : album.cities.noname\n{\nobjects_uid[]: 0x1\n}\n"+
			"photo_album_item : album.cities.baduid\n{\nname: \"@@x@@\"\nobjects_uid[]: not_a_number\n}\n")
	})
	if result.Viewpoints.Len() != 3 {
		t.Fatalf("viewpoints = %v", result.Viewpoints.UIDs())
	}
}

func TestDef3nkEncryptedCity(t *testing.T) {
	plain := []byte("city_data : city.encrypted\n{\ncity_name: \"E\"\ncity_name_localized: \"@@e@@\"\ncountry: texas\n}\n")
	encrypted := encrypt3nk(plain, 9)
	result := parseRichOK(t, func(f *defFixture) {
		f.fileBytes("def/city/austin.sui", encrypted)
	})
	if _, ok := result.Cities.Get("encrypted"); !ok {
		t.Fatalf("encrypted city missing: %v", result.Cities.Keys())
	}
}

func TestDefSIIPayloadBranches(t *testing.T) {
	success := []string{
		"SiiNunit { unit_a : .x { a: 1 } unit_a : .x { b: 2 } }",
		"SiiNunit { unit_a : .x { n : .y { a: 1 } n : .y { b: 2 } } }",
		"SiiNunit { unit_a : .x { n : \"t\" { a: 1 } } }",
		"SiiNunit { @include nope }",
		"SiiNunit { u : .x { n1: 1e3 n2: 1. n3: 0xzz n4: -x n5: 9007199254740993 n6: 99999999999999999999999 n7: 1e n8: 0x10 n9: &40200000 } }",
		"SiiNunit { u : .x { s: \"a\\qb\" } }",
		"SiiNunit { u : .x { s: \"\xff\" } }",
		"SiiNunit { }",
	}
	for _, payload := range success {
		payload := payload
		if _, err := def.Parse(func() def.Entries {
			f := richDefFixture()
			f.file("def/world/sign.sii", payload)
			return f.entries()
		}(), def.Options{Application: def.ATS}); err != nil {
			t.Fatalf("payload %q must parse: %v", payload, err)
		}
	}
	failures := []string{
		"SiiNunit { u : .x { s: \"unterminated } }",
		"SiiNunit { @nope }",
		"SiiNunit { 12 : .x { } }",
		"SiiNunit { u : .x { 12 : 1 } }",
		"SiiNunit { u : .x { k: (1, :) } }",
	}
	for _, payload := range failures {
		payload := payload
		f := richDefFixture()
		f.file("def/world/sign.sii", payload)
		if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS}); err == nil {
			t.Fatalf("payload %q must fail", payload)
		}
	}
}

func TestDefPPDHeaderAndPolygonBranches(t *testing.T) {
	// Header too short but version is valid.
	short := make([]byte, 80)
	setUint32LE(short, 0, 25)
	if err := parseRichErr(t, func(f *defFixture) { f.fileBytes("prefab/p1.ppd", short) }); err == nil {
		t.Fatal("short ppd header must fail")
	}
	// Polygon after the trimmed dummy base road.
	raw := buildPPD(ppdSpec{mapPoints: []ppdMapPointSpec{
		{pos: [3]float32{1, 0, 1}, sizeAndOffset: 1, control: 0x02},
		{pos: [3]float32{2, 0, 2}, sizeAndOffset: 13},
		{pos: [3]float32{3, 0, 3}, sizeAndOffset: 1},
	}})
	if err := parseRichErr(t, func(f *defFixture) { f.fileBytes("prefab/p1.ppd", raw) }); err == nil {
		t.Fatal("polygon after dummy must fail")
	}
}

func TestDefRouteFallbackJSON(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	route := new(def.Route)
	route.Token = "manual"
	route.FromCity = "a"
	route.ToCity = "b"
	result.Routes.Set("manual", route)
	rendered := jsonx.MarshalJSONString(result.RoutesJSON())
	if !strings.Contains(rendered, "\"fromCity\": \"a\"") || !strings.Contains(rendered, "\"manual\"") {
		t.Fatalf("route fallback JSON = %s", rendered)
	}
}

func TestDefZeroValueCollections(t *testing.T) {
	var ordered def.Ordered[int]
	ordered.Set("a", 1)
	if v, ok := ordered.Get("a"); !ok || v != 1 {
		t.Fatalf("zero Ordered = %v %v", v, ok)
	}
	set := def.NewTokenSet()
	set.Add("a")
	set.Add("a")
	if set.Len() != 1 {
		t.Fatalf("TokenSet duplicate add = %d", set.Len())
	}
}

func TestDefAchievementNameMissingBranches(t *testing.T) {
	cases := []string{
		"SiiNunit { achievement_each_company_data : .achievement.a { targets[]: x } }",
		"SiiNunit { achievement_trigger_data : .achievement.a { trigger_param: p } }",
		"SiiNunit { achievement_ferry_data : .achievement.a { endpoint_a: a endpoint_b: b } }",
		"SiiNunit { achievement_limit_data : .achievement.a { } }",
	}
	for _, payload := range cases {
		payload := payload
		f := richDefFixture()
		f.file("def/achievements.sii", payload)
		if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS}); err == nil {
			t.Fatalf("payload %q must fail", payload)
		}
	}
}

func TestDefConverterExtraBranches(t *testing.T) {
	errorCases := []struct {
		name   string
		mutate func(*defFixture)
	}{
		{"countryTokenPart", func(f *defFixture) {
			f.file("def/country/california.sui", "country_data : country.data { name: n }")
		}},
		{"countryMissingLocalized", func(f *defFixture) {
			f.file("def/country/california.sui", "country_data : country.data.x { name: n country_code: C country_id: 1 pos: (0,0,0) fuel_price: 1 time_zone: 1 time_zone_name: t }")
		}},
		{"countryMissingCode", func(f *defFixture) {
			f.file("def/country/california.sui", "country_data : country.data.x { name: n name_localized: l country_id: 1 pos: (0,0,0) fuel_price: 1 time_zone: 1 time_zone_name: t }")
		}},
		{"countryMissingTZName", func(f *defFixture) {
			f.file("def/country/california.sui", "country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 pos: (0,0,0) fuel_price: 1 time_zone: 1 }")
		}},
		{"countryIDType", func(f *defFixture) {
			f.file("def/country/california.sui", "country_data : country.data.x { name: n name_localized: l country_code: C country_id: x pos: (0,0,0) fuel_price: 1 time_zone: 1 time_zone_name: t }")
		}},
		{"cityNameType", func(f *defFixture) {
			f.file("def/city/austin.sui", "city_data : city.x { city_name: 5 city_name_localized: l country: c }")
		}},
		{"companyMissingFile", func(f *defFixture) { removeFile(f, "def/company/foo.sui") }},
		{"companyBadToken", func(f *defFixture) {
			f.file("def/company/foo.sui", "company_permanent : company { name: n }")
		}},
		{"companyOutRead", func(f *defFixture) { f.dir("def/company/foo/out", []string{"missing.sii"}, nil) }},
		{"ferryMissingFile", func(f *defFixture) { removeFile(f, "def/ferry/portland.sui") }},
		{"ferryBadToken", func(f *defFixture) {
			f.file("def/ferry/portland.sui", "ferry_data : ferry { ferry_name: n }")
		}},
		{"connectionMissingTime", func(f *defFixture) {
			f.file("def/ferry/connection/conn.nodlc.sii", "SiiNunit { ferry_connection : conn.portland.x { price: 1 distance: 1 } }")
		}},
		{"connectionMissingDistance", func(f *defFixture) {
			f.file("def/ferry/connection/conn.nodlc.sii", "SiiNunit { ferry_connection : conn.portland.x { price: 1 time: 1 } }")
		}},
		{"mileageMissingEditor", func(f *defFixture) {
			f.file("def/sign/mileage_targets.sii", "SiiNunit { mileage_target : mileage.x { default_name: d distance_offset: 0 } }")
		}},
		{"mileageMissingDefault", func(f *defFixture) {
			f.file("def/sign/mileage_targets.sii", "SiiNunit { mileage_target : mileage.x { editor_name: e distance_offset: 0 } }")
		}},
		{"routeMissingToCity", func(f *defFixture) {
			f.file("def/route.sii", "SiiNunit { route_data : route_data.r1 { from_city: a } }")
		}},
		{"modelBadToken", func(f *defFixture) {
			f.file("def/world/model.sii", "SiiNunit { model_def : model { } }")
		}},
		{"signBadToken", func(f *defFixture) {
			f.file("def/world/sign.sii", "SiiNunit { sign_model : sign { model_desc: /x.pmd } }")
		}},
		{"roadLookBadToken", func(f *defFixture) {
			f.file("def/world/road_look.sii", "SiiNunit { road_look : road { name: n } }")
		}},
		{"prefabMissingDesc", func(f *defFixture) {
			f.file("def/world/prefab.sii", "SiiNunit { prefab_model : prefab.x { name: n } }")
		}},
		{"signMissingDesc", func(f *defFixture) {
			f.file("def/world/sign.sii", "SiiNunit { sign_model : sign.x { category: c } }")
		}},
		{"roadLookMissingName", func(f *defFixture) {
			f.file("def/world/road_look.sii", "SiiNunit { road_look : road.x { } }")
		}},
	}
	for _, c := range errorCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			f := richDefFixture()
			c.mutate(f)
			if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS, Logger: logger.New(logger.Warn)}); err == nil {
				t.Fatalf("%s must fail", c.name)
			}
		})
	}
}

func TestDefLastExternalBranches(t *testing.T) {
	// ferry file without a ferryData root is skipped.
	if result := parseRichOK(t, func(f *defFixture) {
		f.file("def/ferry/portland.sui", "SiiNunit { }")
	}); result.Ferries.Len() != 0 {
		t.Fatalf("empty ferry data = %v", result.Ferries.Keys())
	}
	// ferry record without ferry_name fails.
	parseRichErr(t, func(f *defFixture) {
		f.file("def/ferry/portland.sui", "ferry_data : ferry.portland { }")
	})
	// ferry connection key with fewer than three segments is skipped.
	if result := parseRichOK(t, func(f *defFixture) {
		f.file("def/ferry/connection/conn.short.sii", "SiiNunit { ferry_connection : conn.bad { price: 1 time: 1 distance: 1 } }")
		f.dir("def/ferry/connection", []string{
			"conn.dlc_arizona.sii", "conn.dlc_grece.sii", "conn.dlc_unknown.sii",
			"conn.nodlc.sii", "conn.mismatch.sii", "conn.empty.sii", "conn.short.sii",
		}, nil)
	}); result.Ferries.Len() != 1 {
		t.Fatalf("short connection key changed ferry count")
	}
	// mileage target with an invalid reference token fails.
	parseRichErr(t, func(f *defFixture) {
		f.file("def/sign/mileage_targets.sii", "SiiNunit { mileage_target : mileage { editor_name: e default_name: d distance_offset: 0 } }")
	})
	// Oversize file without an oversizeOfferData root stops route parsing.
	if result := parseRichOK(t, func(f *defFixture) {
		f.file("def/oversize_offer_data.sii", "SiiNunit { }")
	}); result.Routes.Len() != 0 {
		t.Fatalf("routes without offers root = %v", result.Routes.Keys())
	}
	// route entry without fromCity fails.
	parseRichErr(t, func(f *defFixture) {
		f.file("def/route.sii", "SiiNunit { route_data : route_data.r1 { to_city: b } }")
	})
	// route key with a single dot-separated segment fails.
	parseRichErr(t, func(f *defFixture) {
		f.file("def/route.sii", "SiiNunit { route_data : route_data { from_city: a to_city: b } }")
	})
	// A truncated 3nk payload must fail to decrypt.
	parseRichErr(t, func(f *defFixture) {
		f.fileBytes("def/city/austin.sui", []byte("3nK"))
	})
	// Non-numeric speed limit values are skipped by the float list reader.
	if result := parseRichOK(t, func(f *defFixture) {
		f.file("def/country/california/speed_limits.sii", "SiiNunit { country_speed_limit : .speed_limit.truck { lane_speed_class[]: local_road limit[]: x } }")
	}); len(result.Countries.Keys()) != 2 {
		t.Fatalf("string speed limit values changed countries")
	}
	// A required string property with the wrong type fails.
	parseRichErr(t, func(f *defFixture) {
		f.file("def/world/prefab.sii", "SiiNunit { prefab_model : prefab.x { prefab_desc: 5 } }")
	})
}

// TestDefMathV8Rotations drives the V8-compatible fdlibm atan/atan2 kernel
// through synthetic PPD records so every branch of the rotation helper is
// exercised from the public def pipeline (REQ-PARSER-DEF-014 parity work).
func TestDefMathV8Rotations(t *testing.T) {
	type quat struct{ q0, q2 float32 }
	quats := []quat{
		{float32(math.NaN()), 0}, // atan2 NaN
		{0, float32(math.NaN())}, // atan2 NaN (y)
		{float32(math.Inf(1)), float32(math.Inf(-1))},
		{float32(math.Inf(1)), float32(math.Inf(1))},
		{float32(math.Inf(-1)), float32(math.Inf(-1))},
		{float32(math.Inf(-1)), float32(math.Inf(1))},
		{float32(math.Inf(1)), -1},
		{float32(math.Inf(1)), 1},
		{float32(math.Inf(-1)), -1},
		{float32(math.Inf(-1)), 1},
		{1, float32(math.Inf(-1))},
		{1, float32(math.Inf(1))},
		{0, -1},
		{0, 1},
		{1, float32(math.Copysign(0, -1))},
		{-1, float32(math.Copysign(0, -1))},
		{-1, 0},
		{1, 0},
		{1e-38, -1},
		{-1e-38, -1},
		{-1, 1e-38},
		{-1, -1e-38},
		{1, -1e-9},                         // atan tiny
		{1, -1e38},                         // atan huge positive
		{1, 1e38},                          // atan huge negative
		{1, 0.2},                           // atan reduction id < 0
		{1, -0.6},                          // atan reduction id 0
		{1, -0.8},                          // atan reduction id 1
		{1, -1.2},                          // atan reduction id 2
		{1, -2.5},                          // atan reduction id 3
		{1, -1}, {1, 1}, {-1, -1}, {-1, 1}, // atan2 quadrants
		{-1.5, -0.9},               // default path, ratio < 1
		{2, float32(math.Inf(-1))}, // y = +Inf with finite x
		{2, float32(math.Inf(1))},  // y = -Inf with finite x
		{2, 0.5},                   // atan2 quadrant (x>0, y<0) on the default path
	}
	curves := make([]ppdCurveSpec, 0, len(quats))
	for _, q := range quats {
		curves = append(curves, ppdCurveSpec{
			startRot: [4]float32{q.q0, 0, q.q2, 0},
			endRot:   [4]float32{1, 0, 0, 0},
		})
	}
	f := newDefFixture().required()
	f.dir("def", nil, nil)
	f.dir("def/world", []string{"prefab.sii"}, nil)
	f.dir("def/sign", []string{"mileage_targets.sii"}, nil)
	f.file("def/sign/mileage_targets.sii", "SiiNunit { }")
	f.file("def/world/prefab.sii", "SiiNunit {\nprefab_model : prefab.math {\nprefab_desc: \"/prefab/math.ppd\"\n}\n}\n")
	f.fileBytes("prefab/math.ppd", buildPPD(ppdSpec{curves: curves}))
	result, err := def.Parse(f.entries(), def.Options{Application: def.ATS})
	if err != nil {
		t.Fatalf("def.Parse: %v", err)
	}
	prefab, ok := result.Prefabs.Get("math")
	if !ok {
		t.Fatalf("math prefab missing: %v", result.Prefabs.Keys())
	}
	if len(prefab.NavCurves) != len(curves) {
		t.Fatalf("nav curves = %d, want %d", len(prefab.NavCurves), len(curves))
	}
}
