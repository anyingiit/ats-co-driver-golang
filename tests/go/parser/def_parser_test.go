// Package parser contains the P4-W3d DEF pipeline tests (REQ-PARSER-DEF-001..032).
//
// REQ: REQ-PARSER-DEF-001..032
// IFACE: docs/05-interfaces/parser.ts, docs/05-interfaces/INTERFACE-MAP-PARSER.md
// GOLDEN: PG-12
//
// The P3 red skeletons are replaced by real assertions over the synthetic rich
// ATS/ETS2 def fixture (defFixture, def_impl_test.go); the sealed PG-12 mini-map
// def outputs are covered by the mapdata/assembly tests.
package parser

import (
	"strings"
	"testing"

	"ats-co-driver/internal/parser/def"
)

// REQ: REQ-PARSER-DEF-001
func TestParserDEF_001(t *testing.T) {
	for _, missing := range def.RequiredDirs {
		f := richDefFixture()
		delete(f.listings, missing)
		expectDefError(t, f, def.ATS, "missing required def directory")
	}
	log := defLogger()
	mustRichParse(t, richDefFixture(), def.ATS, log)
	if !hasLogLine(log, "parsing ats def, prefab .ppd, and model .pmg files...") {
		t.Fatalf("missing entry log: %v", log.Lines)
	}
}

// REQ: REQ-PARSER-DEF-002
func TestParserDEF_002(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	if got := strings.Join(result.Cities.Keys(), ","); got != "austin,beta,escaped,phoenix" {
		t.Fatalf("def main loop filter = %s", got)
	}
	// readme.txt / city.nosuffix / citynosuffix.sii / seasonal files are skipped.
	if result.Cities.Has("city.nosuffix") {
		t.Fatal("city.nosuffix must be skipped")
	}
}

// REQ: REQ-PARSER-DEF-003
func TestParserDEF_003(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)
	phoenix, _ := result.Cities.Get("phoenix")
	if phoenix.DLCGuard != 2 {
		t.Fatalf("dlc_arizona guard = %d", phoenix.DLCGuard)
	}
	sand, _ := result.Cargoes.Get("sand")
	if sand.DLCGuard != 0 {
		t.Fatalf("unknown dlc guard = %d", sand.DLCGuard)
	}
	if !hasLogLine(log, "unknown dlc guard for dlc_unknown") {
		t.Fatalf("missing unknown dlc warning: %v", log.Lines)
	}
}

// REQ: REQ-PARSER-DEF-004
func TestParserDEF_004(t *testing.T) {
	f := richDefFixture()
	removeFile(f, "def/city.sii")
	expectDefError(t, f, def.ATS, "def/city.sii")
	f = richDefFixture()
	replaceFile(f, "def/city.sii", "not sii")
	expectDefError(t, f, def.ATS, "")
	f = richDefFixture()
	replaceFile(f, "def/city.sii", "SiiNunit\n{\ncity_data : .city.a\n{\n}\n}\n")
	expectDefError(t, f, def.ATS, "Non-@include directive")
}

// REQ: REQ-PARSER-DEF-005
func TestParserDEF_005(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	for _, collection := range []string{"cities", "countries", "companies", "cargoes", "ferries"} {
		if len(tokensOf(result, collection)) == 0 {
			t.Fatalf("include dispatch produced no %s", collection)
		}
	}
}

// REQ: REQ-PARSER-DEF-006
func TestParserDEF_006(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	austin, _ := result.Cities.Get("austin")
	if austin.Name != "Austin" || austin.CountryToken != "texas" || austin.Population != 1000 || austin.DLCGuard != 0 {
		t.Fatalf("austin = %+v", austin)
	}
	beta, _ := result.Cities.Get("beta")
	if beta.Population != 0 {
		t.Fatalf("beta population default = %v", beta.Population)
	}
	f := richDefFixture()
	replaceFile(f, "def/city/austin.sui", "city_data : city.a\n{\ncity_name: \"A\"\ncity_name_localized: \"@@a@@\"\ncountry: texas\n}\ncity_data : city.b\n{\ncity_name: \"B\"\ncity_name_localized: \"@@b@@\"\ncountry: texas\n}\n")
	expectDefError(t, f, def.ATS, "expected exactly one entry")
}

// REQ: REQ-PARSER-DEF-007
func TestParserDEF_007(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	california, _ := result.Countries.Get("california")
	if california.ID != 1 || california.Code != "CA" || california.X != -100000 || california.Y != 4000 {
		t.Fatalf("california = %+v", california)
	}
	if len(california.SecondaryTimeZones) != 1 {
		t.Fatalf("california zones = %+v", california.SecondaryTimeZones)
	}
	if california.SecondaryTimeZones[0].Extent != [4]float64{-71000, 5969.92, -69400, 6700} {
		t.Fatalf("zone extent = %+v", california.SecondaryTimeZones[0].Extent)
	}
	nevada, _ := result.Countries.Get("nevada")
	if len(nevada.SecondaryTimeZones) != 0 {
		t.Fatalf("nevada zones = %+v", nevada.SecondaryTimeZones)
	}
}

// REQ: REQ-PARSER-DEF-008
func TestParserDEF_008(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)
	california, _ := result.Countries.Get("california")
	entry, _ := california.TruckSpeedLimits.Get("localRoad")
	if entry.Limit != 55 || entry.MaxLimit != 55 || entry.UrbanLimit != 30 {
		t.Fatalf("california localRoad = %+v", entry)
	}
	nevada, _ := result.Countries.Get("nevada")
	padded, _ := nevada.TruckSpeedLimits.Get("freeway")
	if padded.MaxLimit != 70 {
		t.Fatalf("nevada padded maxLimit = %v", padded.MaxLimit)
	}
	if !hasLogLine(log, "speed limit array length mismatch") {
		t.Fatalf("missing padding warning: %v", log.Lines)
	}
}

// REQ: REQ-PARSER-DEF-009
func TestParserDEF_009(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	foo, _ := result.Companies.Get("foo")
	if foo.Name != "Foo Inc" ||
		strings.Join(foo.CityTokens, ",") != "modesto,fresno" ||
		strings.Join(foo.CargoInTokens, ",") != "cargo.alu_ingot" ||
		strings.Join(foo.CargoOutTokens, ",") != "cargo.alu_profile" {
		t.Fatalf("foo = %+v", foo)
	}
	bar, _ := result.Companies.Get("bar")
	if len(bar.CityTokens) != 0 || len(bar.CargoInTokens) != 0 || len(bar.CargoOutTokens) != 0 {
		t.Fatalf("bar = %+v", bar)
	}
}

// REQ: REQ-PARSER-DEF-010
func TestParserDEF_010(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)
	wantNames := map[string]string{"pt_trk_1": "Peterbilt", "kw_trk_2": "Kenworth", "ws_trk_3": "Western Star"}
	for token, want := range wantNames {
		company, ok := result.Companies.Get(token)
		if !ok || company.Name != want {
			t.Fatalf("company %s = %+v ok=%v", token, company, ok)
		}
	}
	if result.Companies.Has("unknown_co") {
		t.Fatal("unknown_co must be skipped")
	}
	if !hasLogLine(log, "unknown_co has no company info") {
		t.Fatalf("missing company warning: %v", log.Lines)
	}
}

// REQ: REQ-PARSER-DEF-011
func TestParserDEF_011(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	bottles, _ := result.Cargoes.Get("bottles")
	if bottles.Name != "cn bottles" || bottles.NameLocalized != "@@cn_bottles@@" || bottles.Fragility != 0.9 ||
		!bottles.Overweight || bottles.UnitLoadTime != 0 {
		t.Fatalf("bottles = %+v", bottles)
	}
	sand, _ := result.Cargoes.Get("sand")
	if sand.Name != "sand" || sand.UnitLoadTime != 7 || !sand.Valuable {
		t.Fatalf("sand = %+v", sand)
	}
}

// REQ: REQ-PARSER-DEF-012
func TestParserDEF_012(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	ferry, _ := result.Ferries.Get("portland")
	if len(ferry.Connections) != 3 {
		t.Fatalf("connections = %+v", ferry.Connections)
	}
	if ferry.Connections[0].Token != "seattle" || ferry.Connections[0].DLCGuard != 2 ||
		len(ferry.Connections[0].IntermediatePoints) != 2 {
		t.Fatalf("seattle connection = %+v", ferry.Connections[0])
	}
	if ferry.Connections[1].Token != "tacoma" || ferry.Connections[1].DLCGuard != 20 {
		t.Fatalf("tacoma connection = %+v", ferry.Connections[1])
	}
}

// REQ: REQ-PARSER-DEF-013
func TestParserDEF_013(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	if result.Prefabs.Len() == 0 || result.Models.Len() == 0 || result.Signs.Len() == 0 || result.RoadLooks.Len() == 0 {
		t.Fatalf("world loop collections: prefabs=%d models=%d signs=%d roadLooks=%d",
			result.Prefabs.Len(), result.Models.Len(), result.Signs.Len(), result.RoadLooks.Len())
	}
}

// REQ: REQ-PARSER-DEF-014
func TestParserDEF_014(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	if got := strings.Join(result.Prefabs.Keys(), ","); got != "p1,p2,p4,p6" {
		t.Fatalf("prefab tokens = %s", got)
	}
	p1, _ := result.Prefabs.Get("p1")
	if !p1.HasPolygon() || p1.Path != "prefab/p1.ppd" {
		t.Fatalf("p1 = %+v", p1)
	}
	if p2, _ := result.Prefabs.Get("p2"); p2.HasPolygon() {
		t.Fatal("p2 must not have a polygon")
	}
}

// REQ: REQ-PARSER-DEF-015
func TestParserDEF_015(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	if got := strings.Join(result.Models.Keys(), ","); got != "v1,v3,v8" {
		t.Fatalf("model tokens = %s", got)
	}
	if got := strings.Join(result.Vegetation.Tokens(), ","); got != "v4,v5" {
		t.Fatalf("vegetation = %s", got)
	}
	v1, _ := result.Models.Get("v1")
	if v1.Height != 7 {
		t.Fatalf("v1 height = %v", v1.Height)
	}
}

// REQ: REQ-PARSER-DEF-016
func TestParserDEF_016(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	sign, _ := result.Signs.Get("110")
	if sign.Name != "us adopt highway-ca" || sign.Category != "editable area" || !sign.Editable {
		t.Fatalf("sign 110 = %+v", sign)
	}
}

// REQ: REQ-PARSER-DEF-017
func TestParserDEF_017(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	r1, _ := result.RoadLooks.Get("r1")
	if r1.LaneOffset == nil || *r1.LaneOffset != 1.5 || r1.Offset != nil {
		t.Fatalf("r1 = %+v", r1)
	}
	r2, _ := result.RoadLooks.Get("r2")
	if r2.Offset == nil || *r2.Offset != 2.5 {
		t.Fatalf("r2 = %+v", r2)
	}
	r4, _ := result.RoadLooks.Get("r4")
	if r4.Offset == nil || r4.LaneOffset != nil {
		t.Fatalf("r4 = %+v", r4)
	}
}

// REQ: REQ-PARSER-DEF-018
func TestParserDEF_018(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	// achievements.dlc_arizona.sii is merged into the same map (DEF-018).
	if _, ok := result.Achievements.Get("limit2"); !ok {
		t.Fatal("second achievements file was not merged")
	}
}

// REQ: REQ-PARSER-DEF-019
func TestParserDEF_019(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	visitA := achievementOf(t, result, "visit_a")
	if visitA.Type != "visitCityData" || strings.Join(visitA.Cities, ",") != "austin,beta" {
		t.Fatalf("visit_a = %+v", visitA)
	}
	visitB := achievementOf(t, result, "visit_b")
	if !visitB.HasCountryName || visitB.CountryName != "texas" || len(visitB.Cities) != 0 {
		t.Fatalf("visit_b = %+v", visitB)
	}
}

// REQ: REQ-PARSER-DEF-020
func TestParserDEF_020(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	logA := achievementOf(t, result, "log_a")
	if len(logA.Locations) != 3 || logA.Locations[2].Company != "foo" || logA.Locations[2].City != "modesto" {
		t.Fatalf("log_a = %+v", logA.Locations)
	}
	logB := achievementOf(t, result, "log_b")
	if len(logB.Locations) != 0 || len(logB.Cargos) != 0 {
		t.Fatalf("log_b = %+v", logB)
	}
}

// REQ: REQ-PARSER-DEF-021
func TestParserDEF_021(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	del1 := achievementOf(t, result, "del1")
	if del1.Delivery == nil || len(del1.Delivery.Companies) != 2 {
		t.Fatalf("del1 = %+v", del1.Delivery)
	}
	if del1.Delivery.Companies[0].LocationType != "city" || del1.Delivery.Companies[1].LocationType != "country" {
		t.Fatalf("del1 company locations = %+v", del1.Delivery.Companies)
	}
}

// REQ: REQ-PARSER-DEF-022
func TestParserDEF_022(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	if each1 := achievementOf(t, result, "each1"); each1.Role != "target" {
		t.Fatalf("each1 = %+v", each1)
	}
	if each2 := achievementOf(t, result, "each2"); each2.Role != "source" {
		t.Fatalf("each2 = %+v", each2)
	}
}

// REQ: REQ-PARSER-DEF-023
func TestParserDEF_023(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	if trig := achievementOf(t, result, "trig1"); trig.Param != "param1" || trig.Count != 5 {
		t.Fatalf("trig1 = %+v", trig)
	}
	if dc := achievementOf(t, result, "dc1"); dc.Role != "target" || dc.Companies[0].Company != "foo" {
		t.Fatalf("dc1 = %+v", dc)
	}
	if dp := achievementOf(t, result, "dp1"); len(dp.Sources) != 1 || len(dp.Targets) != 1 {
		t.Fatalf("dp1 = %+v", dp)
	}
}

// REQ: REQ-PARSER-DEF-024
func TestParserDEF_024(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)
	st := achievementOf(t, result, "st_all_routes")
	if st.Delivery == nil || st.Delivery.Type != "specialTransport" {
		t.Fatalf("st_all_routes = %+v", st)
	}
	if !hasLogLine(log, "ignoring delivery achievement (already exists) visit_a") {
		t.Fatalf("missing ordering warning: %v", log.Lines)
	}
}

// REQ: REQ-PARSER-DEF-025
func TestParserDEF_025(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	all := achievementOf(t, result, "ferry_all")
	if all.FerryType != "all" || all.EndpointA != "ep_a" || all.EndpointB != "ep_b" {
		t.Fatalf("ferry_all = %+v", all)
	}
	train := achievementOf(t, result, "ferry_train")
	if train.FerryType != "train" {
		t.Fatalf("ferry_train = %+v", train)
	}
}

// REQ: REQ-PARSER-DEF-026
func TestParserDEF_026(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	delivery := achievementOf(t, result, "city_del")
	if delivery.Delivery == nil || delivery.Delivery.Type != "city" ||
		len(delivery.Delivery.Cities) != 1 || delivery.Delivery.Cities[0].CityToken != "city_a" {
		t.Fatalf("city_del = %+v", delivery)
	}
	if visit := achievementOf(t, result, "visit_a"); visit.Type != "visitCityData" {
		t.Fatalf("existing achievement must not be overwritten: %+v", visit)
	}
}

// REQ: REQ-PARSER-DEF-027
func TestParserDEF_027(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	limit := achievementOf(t, result, "limit1")
	if limit.Type != "limitData" || limit.AchievementName != "limit1" {
		t.Fatalf("limit1 = %+v", limit)
	}
}

// REQ: REQ-PARSER-DEF-028
func TestParserDEF_028(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	r1, _ := result.Routes.Get("r1")
	if strings.Join(r1.CargoTokens, ",") != "tank,house" {
		t.Fatalf("r1 = %+v", r1)
	}
	minimal := minimalDefFixture()
	log := defLogger()
	result = mustRichParse(t, minimal, def.ATS, log)
	if result.Routes.Len() != 0 || !hasLogLine(log, "skipping parsing of special transport routes") {
		t.Fatalf("routes skip branch: %v %v", result.Routes.Keys(), log.Lines)
	}
}

// REQ: REQ-PARSER-DEF-029
func TestParserDEF_029(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	m1, _ := result.MileageTargets.Get("m1")
	if m1.X == nil || *m1.X != -84924.21 || m1.SearchRadius != nil {
		t.Fatalf("m1 = %+v", m1)
	}
	m2, _ := result.MileageTargets.Get("m2")
	if m2.NodeUID == nil || *m2.NodeUID != 0x24a4ef1c35480000 || m2.SearchRadius == nil {
		t.Fatalf("m2 = %+v", m2)
	}
}

// REQ: REQ-PARSER-DEF-030
func TestParserDEF_030(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	if result.Achievements.Len() == 0 || result.Routes.Len() == 0 || result.Cities.Len() == 0 ||
		result.Countries.Len() == 0 || result.Companies.Len() == 0 || result.Cargoes.Len() == 0 ||
		result.Prefabs.Len() == 0 || result.Models.Len() == 0 || result.RoadLooks.Len() == 0 ||
		result.Signs.Len() == 0 || result.MileageTargets.Len() == 0 || result.Viewpoints.Len() == 0 {
		t.Fatalf("incomplete result: %+v", result)
	}
	if len(result.DefData()) != 10 {
		t.Fatalf("DefData keys = %v", orderedJSONKeys(result))
	}
}

// REQ: REQ-PARSER-DEF-031
func TestParserDEF_031(t *testing.T) {
	log := defLogger()
	mustRichParse(t, richDefFixture(), def.ATS, log)
	if !hasLogLine(log, "parsed 4 cities") || !hasLogLine(log, "parsed 17 achievements") {
		t.Fatalf("missing summary log lines: %v", log.Lines)
	}
}

// REQ: REQ-PARSER-DEF-032
func TestParserDEF_032(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ETS2, log)
	phoenix, _ := result.Cities.Get("phoenix")
	if phoenix.DLCGuard != 0 {
		t.Fatalf("ETS2 guard table not used: %d", phoenix.DLCGuard)
	}
	ferry, _ := result.Ferries.Get("portland")
	if ferry.Connections[0].DLCGuard != 2 {
		t.Fatalf("ferry connection must prefer ATS table: %+v", ferry.Connections[0])
	}
	if !hasLogLine(log, "parsing eut2") {
		t.Fatalf("missing ETS2 log: %v", log.Lines)
	}
}
