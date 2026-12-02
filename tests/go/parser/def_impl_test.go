package parser

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/logger"
)

func mustRichParse(t *testing.T, f *defFixture, app def.Application, log *logger.Logger) *def.Result {
	t.Helper()
	result, err := def.Parse(f.entries(), def.Options{Application: app, Logger: log})
	if err != nil {
		t.Fatalf("def.Parse: %v", err)
	}
	return result
}

func defLogger() *logger.Logger { return logger.New(logger.Debug) }

func hasLogLine(log *logger.Logger, substr string) bool {
	for _, line := range log.Lines {
		if strings.Contains(line, substr) {
			return true
		}
	}
	return false
}

func approxEqual(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("value %v, want %v", got, want)
	}
}

func renderDefJSON(t *testing.T, value any) string {
	t.Helper()
	b, err := jsonx.NewEncoderNoHTML().MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("render JSON: %v", err)
	}
	if strings.HasSuffix(string(b), "\n") {
		t.Fatalf("JSON output must not have a trailing newline")
	}
	return string(b)
}

// TestDefRichATSTree is the T7 "parses a rich ATS def tree" end-to-end case
// (REQ-PARSER-DEF-001..032).
func TestDefRichATSTree(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)

	// required dirs were present; no fatal error above.
	if len(result.Cities.Keys()) != 4 {
		t.Fatalf("cities = %v", result.Cities.Keys())
	}
	if got := strings.Join(result.Cities.Keys(), ","); got != "austin,beta,escaped,phoenix" {
		t.Fatalf("city order = %s", got)
	}
	austin, _ := result.Cities.Get("austin")
	if austin.Name != "Austin" || austin.NameLocalized != "@@austin@@" || austin.CountryToken != "texas" || austin.Population != 1000 || austin.DLCGuard != 0 {
		t.Fatalf("austin = %+v", austin)
	}
	beta, _ := result.Cities.Get("beta")
	if beta.Name != "Beta\"Town" || beta.Population != 0 {
		t.Fatalf("beta = %+v", beta)
	}
	escaped, _ := result.Cities.Get("escaped")
	if escaped.Name != "caf\u00e9" {
		t.Fatalf("escaped name = %q", escaped.Name)
	}
	phoenix, _ := result.Cities.Get("phoenix")
	if phoenix.DLCGuard != 2 {
		t.Fatalf("phoenix guard = %d", phoenix.DLCGuard)
	}

	// countries + speed limits (DEF-007/008).
	if got := strings.Join(result.Countries.Keys(), ","); got != "california,nevada" {
		t.Fatalf("country order = %s", got)
	}
	california, _ := result.Countries.Get("california")
	if california.Name != "California" || california.Code != "CA" || california.ID != 1 {
		t.Fatalf("california = %+v", california)
	}
	approxEqual(t, california.X, -100000)
	approxEqual(t, california.Y, 4000)
	approxEqual(t, california.FuelPrice, 2.5)
	approxEqual(t, california.TimeZone, -420)
	if len(california.SecondaryTimeZones) != 1 {
		t.Fatalf("secondary zones = %+v", california.SecondaryTimeZones)
	}
	zone := california.SecondaryTimeZones[0]
	wantExtent := [4]float64{-71000, 5969.92, -69400, 6700}
	if zone.Extent != wantExtent || zone.TimeZone != -360 {
		t.Fatalf("zone = %+v", zone)
	}
	calLimits := california.TruckSpeedLimits
	if got := strings.Join(calLimits.Keys(), ","); got != "localRoad,dividedRoad,freeway" {
		t.Fatalf("limit order = %s", got)
	}
	freeway, _ := calLimits.Get("freeway")
	if freeway.Limit != 55 || freeway.MaxLimit != 55 || freeway.UrbanLimit != 55 {
		t.Fatalf("freeway limit = %+v", freeway)
	}
	nevada, _ := result.Countries.Get("nevada")
	if len(nevada.SecondaryTimeZones) != 0 {
		t.Fatalf("nevada zones = %+v", nevada.SecondaryTimeZones)
	}
	nevadaFreeway, _ := nevada.TruckSpeedLimits.Get("freeway")
	// max_limit was padded: index 2 reuses value index 1.
	if nevadaFreeway.MaxLimit != 70 {
		t.Fatalf("nevada padded maxLimit = %v", nevadaFreeway.MaxLimit)
	}
	if !hasLogLine(log, "speed limit array length mismatch") {
		t.Fatalf("missing padding warning: %v", log.Lines)
	}

	// companies (DEF-009/010).
	if got := strings.Join(result.Companies.Keys(), ","); got != "foo,bar,az_co,pt_trk_1,kw_trk_2,ws_trk_3" {
		t.Fatalf("company order = %s", got)
	}
	foo, _ := result.Companies.Get("foo")
	if foo.Name != "Foo Inc" || strings.Join(foo.CityTokens, ",") != "modesto,fresno" ||
		strings.Join(foo.CargoInTokens, ",") != "cargo.alu_ingot" ||
		strings.Join(foo.CargoOutTokens, ",") != "cargo.alu_profile" {
		t.Fatalf("foo = %+v", foo)
	}
	if az, _ := result.Companies.Get("az_co"); az.DLCGuard != 2 {
		t.Fatalf("az_co guard = %d", az.DLCGuard)
	}
	wantNames := map[string]string{"pt_trk_1": "Peterbilt", "kw_trk_2": "Kenworth", "ws_trk_3": "Western Star"}
	for token, want := range wantNames {
		company, ok := result.Companies.Get(token)
		if !ok || company.Name != want || company.DLCGuard != 0 {
			t.Fatalf("company %s = %+v ok=%v", token, company, ok)
		}
	}
	if !hasLogLine(log, "unknown_co has no company info") {
		t.Fatalf("missing unknown company warning: %v", log.Lines)
	}

	// cargoes (DEF-011).
	if got := strings.Join(result.Cargoes.Keys(), ","); got != "bottles,sand" {
		t.Fatalf("cargo order = %s", got)
	}
	bottles, _ := result.Cargoes.Get("bottles")
	if bottles.Name != "cn bottles" || bottles.NameLocalized != "@@cn_bottles@@" || bottles.Fragility != 0.9 ||
		bottles.Volume != 3.9 || bottles.Mass != 715.3 || bottles.UnitRewardPerKm != 0.635 ||
		bottles.UnitLoadTime != 0 || !bottles.Overweight || bottles.Valuable ||
		strings.Join(bottles.BodyTypes, ",") != "dryvan,refrigerated" ||
		strings.Join(bottles.Group, ",") != "containers" {
		t.Fatalf("bottles = %+v", bottles)
	}
	sand, _ := result.Cargoes.Get("sand")
	if sand.Name != "sand" || sand.UnitLoadTime != 7 || !sand.Valuable || sand.DLCGuard != 0 {
		t.Fatalf("sand = %+v", sand)
	}
	if !hasLogLine(log, "unknown dlc guard for dlc_unknown") {
		t.Fatalf("missing unknown dlc warning: %v", log.Lines)
	}

	// ferries (DEF-012).
	if got := strings.Join(result.Ferries.Keys(), ","); got != "portland" {
		t.Fatalf("ferry order = %s", got)
	}
	ferry, _ := result.Ferries.Get("portland")
	if ferry.Name != "Portland" || ferry.NameLocalized != "@@portland@@" || len(ferry.Connections) != 3 {
		t.Fatalf("portland = %+v", ferry)
	}
	var connTokens []string
	for _, c := range ferry.Connections {
		connTokens = append(connTokens, c.Token)
	}
	if strings.Join(connTokens, ",") != "seattle,tacoma,victoria" {
		t.Fatalf("connection order = %v", connTokens)
	}
	seattle := ferry.Connections[0]
	if seattle.Price != 120 || seattle.Time != 90 || seattle.Distance != 300 || seattle.DLCGuard != 2 || len(seattle.IntermediatePoints) != 2 {
		t.Fatalf("seattle = %+v", seattle)
	}
	approxEqual(t, seattle.IntermediatePoints[0].X, 1)
	approxEqual(t, seattle.IntermediatePoints[0].Y, 2)
	approxEqual(t, seattle.IntermediatePoints[0].Rotation, 0)
	approxEqual(t, seattle.IntermediatePoints[1].Rotation, math.Pi/2)
	tacoma := ferry.Connections[1]
	if tacoma.DLCGuard != 20 || len(tacoma.IntermediatePoints) != 0 {
		t.Fatalf("tacoma = %+v", tacoma)
	}
	victoria := ferry.Connections[2]
	if victoria.DLCGuard != 0 || len(victoria.IntermediatePoints) != 1 {
		t.Fatalf("victoria = %+v", victoria)
	}
	if !hasLogLine(log, "position/directions mismatch") {
		t.Fatalf("missing mismatch warning: %v", log.Lines)
	}
}

// TestDefPrefabDescriptions covers DEF-013/014 and the PPD v25 conversion
// (REQ-PARSER-BIN-003..016).
func TestDefPrefabDescriptions(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)
	if got := strings.Join(result.Prefabs.Keys(), ","); got != "p1,p2,p4,p6" {
		t.Fatalf("prefab order = %s", got)
	}
	p1, _ := result.Prefabs.Get("p1")
	if p1.Path != "prefab/p1.ppd" || len(p1.Nodes) != 2 || !p1.HasPolygon() {
		t.Fatalf("p1 = %+v", p1)
	}
	if got := strings.Join(intsToStr(p1.Nodes[0].InputLanes), ","); got != "1,2,0" {
		t.Fatalf("p1 input lanes = %s", got)
	}
	if len(p1.Nodes[0].OutputLanes) != 0 {
		t.Fatalf("p1 output lanes = %v", p1.Nodes[0].OutputLanes)
	}
	approxEqual(t, p1.Nodes[0].Rotation, math.Atan2(2, 1))
	if len(p1.MapPoints) != 5 {
		t.Fatalf("p1 mapPoints = %+v", p1.MapPoints)
	}
	polygon := p1.MapPoints[0]
	if polygon.Type != "polygon" || polygon.Color != 1 || !polygon.RoadOver {
		t.Fatalf("polygon = %+v", polygon)
	}
	if len(polygon.Neighbors) != 1 || polygon.Neighbors[0] != 1 {
		t.Fatalf("polygon neighbors = %v", polygon.Neighbors)
	}
	if autoPoint := p1.MapPoints[1]; autoPoint.LanesLeft != "auto" || autoPoint.LanesRight != "auto" {
		t.Fatalf("auto point = %+v", autoPoint)
	}
	if roadPoint := p1.MapPoints[2]; roadPoint.LanesLeft != 3.0 || roadPoint.LanesRight != 3.0 || roadPoint.Offset != 2 || !roadPoint.NavFlags.IsStart {
		t.Fatalf("road point = %+v", roadPoint)
	}
	if unknownSize := p1.MapPoints[3]; unknownSize.LanesLeft != 0.0 || unknownSize.LanesRight != 1.0 {
		t.Fatalf("unknown size point = %+v", unknownSize)
	}
	if green := p1.MapPoints[4]; green.Type != "polygon" || green.Color != 3 || green.RoadOver {
		t.Fatalf("green polygon = %+v", green)
	}
	if len(p1.NavCurves) != 1 {
		t.Fatalf("p1 navCurves = %+v", p1.NavCurves)
	}
	curve := p1.NavCurves[0]
	if curve.NavNodeIndex != 7 || curve.SemaphoreID == nil || *curve.SemaphoreID != 5 ||
		curve.TrafficRule == nil || *curve.TrafficRule != "speed" ||
		strings.Join(intsToStr(curve.NextLines), ",") != "1,2" ||
		strings.Join(intsToStr(curve.PrevLines), ",") != "3" {
		t.Fatalf("curve = %+v", curve)
	}
	approxEqual(t, curve.Start.X, 1)
	approxEqual(t, curve.Start.Y, 3)
	approxEqual(t, curve.Start.Z, 2)
	if len(p1.NavNodes) != 2 || p1.NavNodes[0].Type != "physical" || p1.NavNodes[1].Type != "ai" {
		t.Fatalf("p1 navNodes = %+v", p1.NavNodes)
	}
	if len(p1.NavNodes[0].Connections) != 1 ||
		strings.Join(intsToStr(p1.NavNodes[0].Connections[0].CurveIndices), ",") != "1,2" {
		t.Fatalf("nav connection = %+v", p1.NavNodes[0].Connections)
	}
	if len(p1.Signs) != 1 || p1.Signs[0].Model != "model_a" || p1.Signs[0].Part != "part_a" {
		t.Fatalf("p1 signs = %+v", p1.Signs)
	}
	if len(p1.Semaphores) != 1 || p1.Semaphores[0].Type != 2 || p1.Semaphores[0].Profile != "profile_a" || p1.Semaphores[0].Cycle != 30 {
		t.Fatalf("p1 semaphores = %+v", p1.Semaphores)
	}
	if len(p1.SpawnPoints) != 1 || p1.SpawnPoints[0].Type != 1 {
		t.Fatalf("p1 spawns = %+v", p1.SpawnPoints)
	}
	if len(p1.TriggerPoints) != 1 || p1.TriggerPoints[0].Action != "trigger_a" {
		t.Fatalf("p1 triggers = %+v", p1.TriggerPoints)
	}
	p2, _ := result.Prefabs.Get("p2")
	if p2.HasPolygon() {
		t.Fatalf("p2 must not have a polygon: %+v", p2.MapPoints)
	}
	p4, _ := result.Prefabs.Get("p4")
	if len(p4.MapPoints) != 2 || p4.MapPoints[0].Type != "polygon" || p4.MapPoints[0].Color != 2 {
		t.Fatalf("p4 trimmed mapPoints = %+v", p4.MapPoints)
	}
	if !hasLogLine(log, "could not find prefab file for p3") {
		t.Fatalf("missing p3 warning: %v", log.Lines)
	}
	if !hasLogLine(log, "could not find pmg file prefab/p4.pmg for p4") {
		t.Fatalf("missing p4 pmg warning: %v", log.Lines)
	}
}

// TestDefModelsSignsRoadLooks covers DEF-015/016/017.
func TestDefModelsSignsRoadLooks(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)
	if got := strings.Join(result.Models.Keys(), ","); got != "v1,v3,v8" {
		t.Fatalf("model order = %s", got)
	}
	v1, _ := result.Models.Get("v1")
	if v1.Path != "model/building/v1.pmd" {
		t.Fatalf("v1 path = %s", v1.Path)
	}
	approxEqual(t, v1.Center[0], 0.5)
	approxEqual(t, v1.Center[1], -1.5)
	approxEqual(t, v1.Start[0], -4)
	approxEqual(t, v1.Start[1], -12)
	approxEqual(t, v1.End[0], 4)
	approxEqual(t, v1.End[1], 6)
	approxEqual(t, v1.Height, 7)
	if got := strings.Join(result.Vegetation.Tokens(), ","); got != "v4,v5" {
		t.Fatalf("vegetation = %s", got)
	}
	if !hasLogLine(log, "could not find pmg file model/building/v2.pmg for v2") {
		t.Fatalf("missing v2 warning: %v", log.Lines)
	}

	if got := strings.Join(result.Signs.Keys(), ","); got != "110,stopper" {
		t.Fatalf("sign order = %s", got)
	}
	sign110, _ := result.Signs.Get("110")
	if sign110.Name != "us adopt highway-ca" || sign110.Category != "editable area" || !sign110.Editable {
		t.Fatalf("sign 110 = %+v", sign110)
	}
	stopper, _ := result.Signs.Get("stopper")
	if stopper.Name != "us stop 04" || stopper.Category != "" || stopper.Editable {
		t.Fatalf("sign stopper = %+v", stopper)
	}

	if got := strings.Join(result.RoadLooks.Keys(), ","); got != "r1,r2,r3,r4" {
		t.Fatalf("road look order = %s", got)
	}
	r1, _ := result.RoadLooks.Get("r1")
	if strings.Join(r1.LanesLeft, ",") != "lane.a,lane.b" || strings.Join(r1.LanesRight, ",") != "lane.c,lane.d" ||
		r1.Offset != nil || r1.LaneOffset == nil || *r1.LaneOffset != 1.5 ||
		r1.ShoulderSpaceLeft == nil || *r1.ShoulderSpaceLeft != 1 ||
		r1.ShoulderSpaceRight == nil || *r1.ShoulderSpaceRight != 2 {
		t.Fatalf("r1 = %+v", r1)
	}
	r2, _ := result.RoadLooks.Get("r2")
	if r2.Offset == nil || *r2.Offset != 2.5 || r2.LaneOffset != nil {
		t.Fatalf("r2 = %+v", r2)
	}
	r3, _ := result.RoadLooks.Get("r3")
	if len(r3.LanesLeft) != 0 || len(r3.LanesRight) != 0 || r3.Offset != nil || r3.LaneOffset != nil {
		t.Fatalf("r3 = %+v", r3)
	}
	r4, _ := result.RoadLooks.Get("r4")
	if r4.Offset == nil || *r4.Offset != 0 || r4.LaneOffset != nil {
		t.Fatalf("r4 = %+v", r4)
	}
}

func intsToStr(values []int) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, itoa(v))
	}
	return out
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var digits []byte
	for v > 0 {
		digits = append([]byte{byte('0' + v%10)}, digits...)
		v /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}

// TestDefAchievements covers DEF-018..027 (all achievement unions).
func TestDefAchievements(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)
	wantOrder := "visit_a,visit_b,log_a,log_b,del1,each1,each2,trig1,trig2,dc1,dp1,ferry_all,ferry_train,city_del,limit1,st_all_routes,limit2"
	if got := strings.Join(result.Achievements.Keys(), ","); got != wantOrder {
		t.Fatalf("achievement order =\n got %s\nwant %s", got, wantOrder)
	}
	visitA := achievementOf(t, result, "visit_a")
	if visitA.Type != "visitCityData" || strings.Join(visitA.Cities, ",") != "austin,beta" || visitA.HasCountryName {
		t.Fatalf("visit_a = %+v", visitA)
	}
	visitB := achievementOf(t, result, "visit_b")
	if visitB.Type != "visitCityData" || !visitB.HasCountryName || visitB.CountryName != "texas" || len(visitB.Cities) != 0 {
		t.Fatalf("visit_b = %+v", visitB)
	}
	logA := achievementOf(t, result, "log_a")
	if logA.Type != "deliveryLogData" || len(logA.Locations) != 3 ||
		logA.Locations[0].Type != "city" || logA.Locations[0].City != "austin" ||
		logA.Locations[1].City != "beta" ||
		logA.Locations[2].Type != "company" || logA.Locations[2].Company != "foo" || logA.Locations[2].City != "modesto" ||
		strings.Join(logA.Cargos, ",") != "bottles" {
		t.Fatalf("log_a = %+v", logA)
	}
	logB := achievementOf(t, result, "log_b")
	if logB.Type != "deliveryLogData" || len(logB.Locations) != 0 || len(logB.Cargos) != 0 {
		t.Fatalf("log_b = %+v", logB)
	}
	del1 := achievementOf(t, result, "del1")
	if del1.Delivery == nil || del1.Delivery.Type != "company" || len(del1.Delivery.Companies) != 2 {
		t.Fatalf("del1 = %+v", del1.Delivery)
	}
	if c := del1.Delivery.Companies[0]; c.Company != "foo" || c.LocationType != "city" || c.LocationToken != "modesto" {
		t.Fatalf("del1 company[0] = %+v", c)
	}
	if c := del1.Delivery.Companies[1]; c.Company != "bar" || c.LocationType != "country" || c.LocationToken != "texas" {
		t.Fatalf("del1 company[1] = %+v", c)
	}
	each1 := achievementOf(t, result, "each1")
	if each1.Type != "eachCompanyData" || each1.Role != "target" || len(each1.Companies) != 1 || each1.Companies[0].Company != "foo" || each1.Companies[0].City != "modesto" {
		t.Fatalf("each1 = %+v", each1)
	}
	each2 := achievementOf(t, result, "each2")
	if each2.Role != "source" || each2.Companies[0].Company != "bar" || each2.Companies[0].City != "fresno" {
		t.Fatalf("each2 = %+v", each2)
	}
	trig1 := achievementOf(t, result, "trig1")
	if trig1.Type != "triggerData" || trig1.Param != "param1" || trig1.Count != 5 {
		t.Fatalf("trig1 = %+v", trig1)
	}
	trig2 := achievementOf(t, result, "trig2")
	if trig2.Count != 1 {
		t.Fatalf("trig2 default count = %v", trig2.Count)
	}
	dc1 := achievementOf(t, result, "dc1")
	if dc1.Type != "deliverCargoData" || dc1.Role != "target" || dc1.Companies[0].Company != "foo" {
		t.Fatalf("dc1 = %+v", dc1)
	}
	dp1 := achievementOf(t, result, "dp1")
	if dp1.Type != "eachDeliveryPoint" || strings.Join(dp1.Sources, ",") != "s1" || strings.Join(dp1.Targets, ",") != "t1" {
		t.Fatalf("dp1 = %+v", dp1)
	}
	ferryAll := achievementOf(t, result, "ferry_all")
	if ferryAll.Type != "ferryData" || ferryAll.FerryType != "all" || ferryAll.EndpointA != "ep_a" || ferryAll.EndpointB != "ep_b" {
		t.Fatalf("ferry_all = %+v", ferryAll)
	}
	ferryTrain := achievementOf(t, result, "ferry_train")
	if ferryTrain.FerryType != "train" {
		t.Fatalf("ferry_train = %+v", ferryTrain)
	}
	cityDel := achievementOf(t, result, "city_del")
	if cityDel.Delivery == nil || cityDel.Delivery.Type != "city" || len(cityDel.Delivery.Cities) != 1 || cityDel.Delivery.Cities[0].CityToken != "city_a" {
		t.Fatalf("city_del = %+v", cityDel)
	}
	stRoutes := achievementOf(t, result, "st_all_routes")
	if stRoutes.Delivery == nil || stRoutes.Delivery.Type != "specialTransport" {
		t.Fatalf("st_all_routes = %+v", stRoutes)
	}
	limit1 := achievementOf(t, result, "limit1")
	if limit1.Type != "limitData" || limit1.AchievementName != "limit1" {
		t.Fatalf("limit1 = %+v", limit1)
	}
	if !hasLogLine(log, "ignoring delivery achievement (no matching companies) del2") {
		t.Fatalf("missing del2 warning: %v", log.Lines)
	}
	if !hasLogLine(log, "ignoring delivery achievement (already exists) visit_a") {
		t.Fatalf("missing already-exists warning: %v", log.Lines)
	}
	if !hasLogLine(log, "ignoring delivery achievement (no matching cities) no_city") {
		t.Fatalf("missing no-city warning: %v", log.Lines)
	}
}

func achievementOf(t *testing.T, result *def.Result, token string) *def.Achievement {
	t.Helper()
	value, ok := result.Achievements.Get(token)
	if !ok {
		t.Fatalf("achievement %s missing", token)
	}
	return value
}

// TestDefRoutes covers DEF-028 (both the oversize and skip branches).
func TestDefRoutes(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)
	if got := strings.Join(result.Routes.Keys(), ","); got != "r1,r2" {
		t.Fatalf("route order = %s", got)
	}
	r1, _ := result.Routes.Get("r1")
	if r1.FromCity != "austin" || r1.ToCity != "beta" || strings.Join(r1.CargoTokens, ",") != "tank,house" {
		t.Fatalf("r1 = %+v", r1)
	}
	r2, _ := result.Routes.Get("r2")
	if len(r2.CargoTokens) != 1 || r2.CargoTokens[0] != "other" {
		t.Fatalf("r2 = %+v", r2)
	}
	rendered := renderDefJSON(t, result.DefData()["routes"])
	if !strings.Contains(rendered, "\"escortFrontTags\"") {
		t.Fatalf("route raw property not kept: %s", rendered)
	}
	if strings.Index(rendered, "\"escortFrontTags\"") > strings.Index(rendered, "\"cargoTokens\"") {
		t.Fatalf("route raw/cargo token order wrong: %s", rendered)
	}

	// Without an oversize offer file the parser logs the skip and yields none.
	minimal := minimalDefFixture()
	minimal.file("def/route.sii", "SiiNunit\n{\nroute_data : route_data.r1\n{\n\tfrom_city: a\n\tto_city: b\n}\n}\n")
	log = defLogger()
	result = mustRichParse(t, minimal, def.ATS, log)
	if result.Routes.Len() != 0 {
		t.Fatalf("routes without oversize = %v", result.Routes.Keys())
	}
	if !hasLogLine(log, "skipping parsing of special transport routes") {
		t.Fatalf("missing skip log: %v", log.Lines)
	}
}

// TestDefMileageTargets covers DEF-029.
func TestDefMileageTargets(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ATS, log)
	if got := strings.Join(result.MileageTargets.Keys(), ","); got != "m1,m2,m4" {
		t.Fatalf("mileage order = %s", got)
	}
	m1, _ := result.MileageTargets.Get("m1")
	if m1.EditorName != "M One" || m1.DefaultName != "One" || len(m1.NameVariants) != 0 || m1.DistanceOffset != 0 {
		t.Fatalf("m1 = %+v", m1)
	}
	if m1.X == nil || m1.Y == nil || *m1.X != -84924.21 || *m1.Y != 6727.66 {
		t.Fatalf("m1 position = %v,%v", m1.X, m1.Y)
	}
	if m1.SearchRadius != nil {
		t.Fatalf("m1 negative searchRadius must be omitted: %v", *m1.SearchRadius)
	}
	m2, _ := result.MileageTargets.Get("m2")
	if m2.NodeUID == nil || *m2.NodeUID != 0x24a4ef1c35480000 || m2.X != nil || m2.Y != nil {
		t.Fatalf("m2 = %+v", m2)
	}
	if strings.Join(m2.NameVariants, ",") != "Two North" || m2.SearchRadius == nil || *m2.SearchRadius != 100 {
		t.Fatalf("m2 variants/radius = %+v", m2)
	}
	m4, _ := result.MileageTargets.Get("m4")
	if m4.NodeUID == nil || *m4.NodeUID != 1234 {
		t.Fatalf("m4 = %+v", m4)
	}
	if !hasLogLine(log, "skipping mileage target (no position, nor uid) m3") {
		t.Fatalf("missing m3 debug: %v", log.Lines)
	}
}

// TestDefViewpoints covers the photo album viewpoint map (DEF-030).
func TestDefViewpoints(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, defLogger())
	if result.Viewpoints.Len() != 3 {
		t.Fatalf("viewpoints = %v", result.Viewpoints.UIDs())
	}
	want := map[uint64]string{
		0x57AFB0841BAC0000: "@@austin@@",
		0x57AFB0841BAC0001: "@@beta@@",
		0x57AFB0841BAC0002: "@@landmark_land@@",
	}
	for uid, name := range want {
		got, ok := result.Viewpoints.Get(uid)
		if !ok || got != name {
			t.Fatalf("viewpoint %x = %q ok=%v", uid, got, ok)
		}
	}
}

// TestDefOutputJSON covers DEF-030/OUT-002 JSON rendering with ordered keys.
func TestDefOutputJSON(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	data := result.DefData()
	if len(data) != 10 {
		t.Fatalf("DefData keys = %v", orderedJSONKeys(result))
	}
	for _, key := range def.DefDataKeys {
		if _, ok := data[key]; !ok {
			t.Fatalf("missing DefData key %s", key)
		}
		rendered := renderDefJSON(t, data[key])
		var decoded []any
		if err := json.Unmarshal([]byte(rendered), &decoded); err != nil {
			t.Fatalf("%s JSON decode: %v", key, err)
		}
	}
	countries := renderDefJSON(t, data["countries"])
	if !strings.Contains(countries, "\"token\": \"california\"") || !strings.Contains(countries, "\"truckSpeedLimits\"") {
		t.Fatalf("countries JSON = %s", countries)
	}
	cargoJSON := renderDefJSON(t, data["cargoes"])
	order := []string{"\"token\": \"bottles\"", "\"name\": \"cn bottles\"", "\"fragility\"", "\"overweight\": true",
		"\"group\"", "\"volume\"", "\"mass\"", "\"unitRewardPerKm\"", "\"bodyTypes\"", "\"nameLocalized\"",
		"\"unitLoadTime\"", "\"dlcGuard\""}
	last := -1
	for _, fragment := range order {
		idx := strings.Index(cargoJSON, fragment)
		if idx < 0 {
			t.Fatalf("cargo JSON missing %s: %s", fragment, cargoJSON)
		}
		if idx < last {
			t.Fatalf("cargo JSON key order broken at %s: %s", fragment, cargoJSON)
		}
		last = idx
	}
	bottlesSegment := cargoJSON[strings.Index(cargoJSON, "\"token\": \"bottles\""):strings.Index(cargoJSON, "\"token\": \"sand\"")]
	if strings.Contains(bottlesSegment, "\"valuable\"") {
		t.Fatalf("bottles valuable must be omitted: %s", bottlesSegment)
	}
	if !strings.Contains(cargoJSON, "\"valuable\": true") {
		t.Fatalf("sand valuable must be present: %s", cargoJSON)
	}
	achievements := renderDefJSON(t, data["achievements"])
	if !strings.Contains(achievements, "\"type\": \"specialTransport\"") {
		t.Fatalf("achievements JSON = %s", achievements)
	}
	prefabs := renderDefJSON(t, data["prefabDescriptions"])
	prefabOrder := []string{"\"token\"", "\"path\"", "\"nodes\"", "\"spawnPoints\"", "\"mapPoints\"", "\"triggerPoints\"", "\"navCurves\"", "\"navNodes\"", "\"signs\"", "\"semaphores\""}
	last = -1
	for _, fragment := range prefabOrder {
		idx := strings.Index(prefabs, fragment)
		if idx < 0 || idx < last {
			t.Fatalf("prefab JSON key order broken at %s: %s", fragment, prefabs)
		}
		last = idx
	}
	// MapData def parts render too (cities/companies/cargoes/ferries).
	for name, rendered := range map[string]string{
		"cities":    renderDefJSON(t, result.CitiesJSON()),
		"companies": renderDefJSON(t, result.CompaniesJSON()),
		"cargoes":   renderDefJSON(t, result.CargoesJSON()),
		"ferries":   renderDefJSON(t, result.FerriesJSON()),
	} {
		if !strings.HasPrefix(rendered, "[") || !strings.HasSuffix(rendered, "]") {
			t.Fatalf("%s JSON = %s", name, rendered)
		}
	}
}

// TestDefLogging covers DEF-031 (text is not a contract, but lines must exist).
func TestDefLogging(t *testing.T) {
	log := defLogger()
	mustRichParse(t, richDefFixture(), def.ATS, log)
	for _, want := range []string{
		"parsing ats def, prefab .ppd, and model .pmg files...",
		"parsed 4 cities",
		"parsed 2 states/countries",
		"parsed 6 companies",
		"parsed 2 cargoes",
		"parsed 1 ferry/train terminals",
		"parsed 4 prefab defs",
		"parsed 4 road looks",
		"parsed 2 editable sign defs",
		"parsed 3 building models",
		"parsed 2 vegetation models",
		"parsed 3 mileage targets",
		"parsed 3 viewpoints and photo trophies",
		"parsed 17 achievements",
		"parsed 2 special transport routes",
	} {
		if !hasLogLine(log, want) {
			t.Fatalf("missing log line %q in %v", want, log.Lines)
		}
	}
}

// TestDefApplicationDifferences covers DEF-032.
func TestDefApplicationDifferences(t *testing.T) {
	log := defLogger()
	result := mustRichParse(t, richDefFixture(), def.ETS2, log)
	phoenix, _ := result.Cities.Get("phoenix")
	if phoenix.DLCGuard != 0 {
		t.Fatalf("ETS2 phoenix guard = %d", phoenix.DLCGuard)
	}
	if !hasLogLine(log, "unknown dlc guard for dlc_arizona") {
		t.Fatalf("missing ETS2 guard warning: %v", log.Lines)
	}
	ferry, _ := result.Ferries.Get("portland")
	if ferry.Connections[0].DLCGuard != 2 {
		t.Fatalf("ferry connection guard must prefer the ATS table: %+v", ferry.Connections[0])
	}
	if !hasLogLine(log, "parsing eut2 def, prefab .ppd, and model .pmg files...") {
		t.Fatalf("missing ETS2 log line: %v", log.Lines)
	}
}

func minimalDefFixture() *defFixture {
	f := newDefFixture().required()
	f.dir("def", []string{"route.sii"}, nil)
	f.dir("def/sign", []string{"mileage_targets.sii"}, nil)
	f.file("def/sign/mileage_targets.sii", "SiiNunit\n{\n}\n")
	return f
}

func replaceFile(f *defFixture, path, content string) {
	f.contents[path] = []byte(content)
}

func removeFile(f *defFixture, path string) {
	delete(f.contents, path)
}

func expectDefError(t *testing.T, f *defFixture, app def.Application, substr string) {
	t.Helper()
	_, err := def.Parse(f.entries(), def.Options{Application: app, Logger: defLogger()})
	if err == nil {
		t.Fatalf("expected def.Parse error containing %q", substr)
	}
	if substr != "" && !strings.Contains(err.Error(), substr) {
		t.Fatalf("error %q does not contain %q", err.Error(), substr)
	}
}

// TestDefErrors covers the DEF fatal/skip branches (REQ-PARSER-DEF-004/005/006/
// 007/008/009/011/012/014/015/016/017/019..029).
func TestDefErrors(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*defFixture)
		want   string
	}{
		{"missingAllDirs", func(f *defFixture) { delete(f.listings, "def") }, "missing required def directory"},
		{"missingCompanyDir", func(f *defFixture) { delete(f.listings, "def/company") }, "missing required def directory"},
		{"missingWorldDir", func(f *defFixture) { delete(f.listings, "def/world") }, "missing required def directory"},
		{"missingPhotoAlbumDir", func(f *defFixture) { delete(f.listings, "def/photo_album") }, "missing required def directory"},
		{"missingIncludeRoot", func(f *defFixture) { removeFile(f, "def/city.sii") }, "def/city.sii"},
		{"unparseableIncludeRoot", func(f *defFixture) { replaceFile(f, "def/city.sii", "this is not sii") }, ""},
		{"nonIncludeObject", func(f *defFixture) {
			replaceFile(f, "def/city.sii", "SiiNunit\n{\ncity_data : .city.a\n{\nname: \"a\"\n}\n}\n")
		}, "Non-@include directive"},
		{"missingIncludeTarget", func(f *defFixture) { removeFile(f, "def/city/austin.sui") }, "def/city/austin.sui"},
		{"cityMultiEntry", func(f *defFixture) {
			replaceFile(f, "def/city/austin.sui", "city_data : city.a\n{\ncity_name: \"A\"\ncity_name_localized: \"@@a@@\"\ncountry: texas\n}\ncity_data : city.b\n{\ncity_name: \"B\"\ncity_name_localized: \"@@b@@\"\ncountry: texas\n}\n")
		}, "expected exactly one entry"},
		{"cityMissingName", func(f *defFixture) {
			replaceFile(f, "def/city/austin.sui", "city_data : city.a\n{\ncity_name_localized: \"@@a@@\"\ncountry: texas\n}\n")
		}, "missing cityName"},
		{"cityMissingLocalized", func(f *defFixture) {
			replaceFile(f, "def/city/austin.sui", "city_data : city.a\n{\ncity_name: \"A\"\ncountry: texas\n}\n")
		}, "missing cityNameLocalized"},
		{"cityMissingCountry", func(f *defFixture) {
			replaceFile(f, "def/city/austin.sui", "city_data : city.a\n{\ncity_name: \"A\"\ncity_name_localized: \"@@a@@\"\n}\n")
		}, "missing country"},
		{"countryMultiEntry", func(f *defFixture) {
			replaceFile(f, "def/country/california.sui", "country_data : country.data.a\n{\nname: \"A\"\nname_localized: \"@@a@@\"\ncountry_code: \"AA\"\ncountry_id: 1\npos: (0, 0, 0)\nfuel_price: 1\ntime_zone: 0\ntime_zone_name: \"@@tz@@\"\n}\ncountry_data : country.data.b\n{\nname: \"B\"\nname_localized: \"@@b@@\"\ncountry_code: \"BB\"\ncountry_id: 2\npos: (0, 0, 0)\nfuel_price: 1\ntime_zone: 0\ntime_zone_name: \"@@tz@@\"\n}\n")
		}, "expected exactly one entry"},
		{"countryMissingName", func(f *defFixture) {
			replaceFile(f, "def/country/california.sui", "country_data : country.data.california\n{\nname_localized: \"@@a@@\"\ncountry_code: \"CA\"\ncountry_id: 1\npos: (0, 0, 0)\nfuel_price: 1\ntime_zone: 0\ntime_zone_name: \"@@tz@@\"\n}\n")
		}, "missing required property name"},
		{"countryInvalidPos", func(f *defFixture) {
			replaceFile(f, "def/country/california.sui", "country_data : country.data.california\n{\nname: \"C\"\nname_localized: \"@@a@@\"\ncountry_code: \"CA\"\ncountry_id: 1\npos: (0, 0)\nfuel_price: 1\ntime_zone: 0\ntime_zone_name: \"@@tz@@\"\n}\n")
		}, "invalid pos"},
		{"countryInvalidSecondaryArea", func(f *defFixture) {
			replaceFile(f, "def/country/california.sui", "country_data : country.data.california\n{\nname: \"C\"\nname_localized: \"@@a@@\"\ncountry_code: \"CA\"\ncountry_id: 1\npos: (0, 0, 0)\nfuel_price: 1\ntime_zone: 0\ntime_zone_name: \"@@tz@@\"\nsecondary_time_zone_area[]: (1, 2)\n}\n")
		}, "invalid secondary time zone area"},
		{"missingSpeedLimitsFile", func(f *defFixture) { removeFile(f, "def/country/california/speed_limits.sii") }, "speed_limits.sii"},
		{"speedLimitsMissingRoot", func(f *defFixture) {
			replaceFile(f, "def/country/california/speed_limits.sii", "SiiNunit\n{\n}\n")
		}, "missing countrySpeedLimit"},
		{"speedLimitsMissingTruck", func(f *defFixture) {
			replaceFile(f, "def/country/california/speed_limits.sii", "SiiNunit\n{\ncountry_speed_limit : .speed_limit.car\n{\n}\n}\n")
		}, "missing truck limits"},
		{"speedLimitsInvalidClass", func(f *defFixture) {
			replaceFile(f, "def/country/california/speed_limits.sii", "SiiNunit\n{\ncountry_speed_limit : .speed_limit.truck\n{\nlane_speed_class[]: bogus_road\nlimit[]: 1\n}\n}\n")
		}, "invalid lane speed class"},
		{"companyMissingPermanent", func(f *defFixture) {
			replaceFile(f, "def/company/foo.sui", "SiiNunit\n{\n}\n")
		}, "missing companyPermanent"},
		{"companyMissingName", func(f *defFixture) {
			replaceFile(f, "def/company/foo.sui", "company_permanent: company.permanent.foo\n{\n}\n")
		}, "missing required property name"},
		{"companyEditorMissingDef", func(f *defFixture) {
			replaceFile(f, "def/company/foo/editor/modesto.sii", "SiiNunit\n{\n}\n")
		}, "missing companyDef"},
		{"companyEditorMissingCity", func(f *defFixture) {
			replaceFile(f, "def/company/foo/editor/modesto.sii", "SiiNunit\n{\ncompany_def : .modesto { prefab: x }\n}\n")
		}, "missing required property city"},
		{"companyInMissingDef", func(f *defFixture) {
			replaceFile(f, "def/company/foo/in/alu_ingot.sii", "SiiNunit\n{\n}\n")
		}, "missing cargoDef"},
		{"cargoMissingData", func(f *defFixture) {
			replaceFile(f, "def/cargo/bottles.sui", "SiiNunit\n{\n}\n")
		}, "missing cargoData"},
		{"cargoMissingName", func(f *defFixture) {
			replaceFile(f, "def/cargo/bottles.sui", "cargo_data: cargo.bottles\n{\nvolume: 1\nmass: 2\nunit_reward_per_km: 3\nbody_types[]: dryvan\n}\n")
		}, "missing required property name"},
		{"cargoMissingVolume", func(f *defFixture) {
			replaceFile(f, "def/cargo/bottles.sui", "cargo_data: cargo.bottles\n{\nname: \"b\"\nmass: 2\nunit_reward_per_km: 3\nbody_types[]: dryvan\n}\n")
		}, "missing volume"},
		{"cargoMissingMass", func(f *defFixture) {
			replaceFile(f, "def/cargo/bottles.sui", "cargo_data: cargo.bottles\n{\nname: \"b\"\nvolume: 1\nunit_reward_per_km: 3\nbody_types[]: dryvan\n}\n")
		}, "missing mass"},
		{"cargoMissingReward", func(f *defFixture) {
			replaceFile(f, "def/cargo/bottles.sui", "cargo_data: cargo.bottles\n{\nname: \"b\"\nvolume: 1\nmass: 2\nbody_types[]: dryvan\n}\n")
		}, "missing unitRewardPerKm"},
		{"cargoMissingBodyTypes", func(f *defFixture) {
			replaceFile(f, "def/cargo/bottles.sui", "cargo_data: cargo.bottles\n{\nname: \"b\"\nvolume: 1\nmass: 2\nunit_reward_per_km: 3\n}\n")
		}, "missing bodyTypes"},
		{"ferryMissingConnectionDir", func(f *defFixture) { delete(f.listings, "def/ferry/connection") }, "def/ferry/connection"},
		{"connectionMissingPrice", func(f *defFixture) {
			replaceFile(f, "def/ferry/connection/conn.nodlc.sii", "SiiNunit\n{\nferry_connection : conn.portland.x\n{\n}\n}\n")
		}, "missing required property price"},
		{"connectionInvalidPosition", func(f *defFixture) {
			replaceFile(f, "def/ferry/connection/conn.nodlc.sii", "SiiNunit\n{\nferry_connection : conn.portland.x\n{\nprice: 1\ntime: 1\ndistance: 1\nconnection_positions[]: (1, 2)\nconnection_directions[]: (1, 0, 0)\n}\n}\n")
		}, "invalid connection position"},
		{"prefabBadVersion", func(f *defFixture) {
			f.fileBytes("prefab/p1.ppd", buildPPD(ppdSpec{version: 24}))
		}, "unknown .ppd file version"},
		{"prefabNullPointer", func(f *defFixture) {
			raw := buildPPD(ppdSpec{})
			// claims one node but leaves its pointer NULL
			raw[4] = 1
			f.fileBytes("prefab/p1.ppd", raw)
		}, "null ppd array pointer"},
		{"prefabOutOfRange", func(f *defFixture) {
			raw := buildPPD(ppdSpec{})
			raw[4] = 1
			raw[4+11*4] = 0xf0
			f.fileBytes("prefab/p1.ppd", raw)
		}, "out of range"},
		{"prefabTooShort", func(f *defFixture) { f.fileBytes("prefab/p1.ppd", []byte{1, 2}) }, "ppd too short"},
		{"pmgBadVersion", func(f *defFixture) {
			f.fileBytes("model/building/v1.pmg", buildPMG(20, "gmP", [3]float32{}, [3]float32{}, [3]float32{}))
		}, "unknown .pmg file version"},
		{"pmgBadMagic", func(f *defFixture) {
			f.fileBytes("model/building/v1.pmg", buildPMG(21, "bad", [3]float32{}, [3]float32{}, [3]float32{}))
		}, "unexpected pmg signature"},
		{"pmgTooShort", func(f *defFixture) { f.fileBytes("model/building/v1.pmg", []byte{21}) }, "pmg too short"},
		{"prefabMissingDesc", func(f *defFixture) {
			replaceFile(f, "def/world/sign.sii", "SiiNunit\n{\nsign_model : sign.x\n{\ncategory: \"c\"\n}\n}\n")
		}, "missing required property modelDesc"},
		{"roadLookMissingName", func(f *defFixture) {
			replaceFile(f, "def/world/road_look.sii", "SiiNunit\n{\nroad_look : road.x\n{\n}\n}\n")
		}, "missing required property name"},
		{"achievementsInvalid", func(f *defFixture) { replaceFile(f, "def/achievements.sii", "bad") }, ""},
		{"achievementXorBoth", func(f *defFixture) {
			replaceFile(f, "def/achievements.sii", "SiiNunit\n{\nachievement_each_company_data : .achievement.x\n{\nsources[]: a.b\ntargets[]: c.d\nachievement_name: x\n}\n}\n")
		}, "exactly one of sources/targets"},
		{"achievementXorNeither", func(f *defFixture) {
			replaceFile(f, "def/achievements.sii", "SiiNunit\n{\nachievement_each_company_data : .achievement.x\n{\nachievement_name: x\n}\n}\n")
		}, "exactly one of sources/targets"},
		{"achievementCompanyBothLocations", func(f *defFixture) {
			replaceFile(f, "def/achievements.sii", "SiiNunit\n{\nachievement_delivery : .achievement.x\n{\ncondition: .x.condition\nachievement_name: x\n}\nachievement_delivery_company : .x.c1.c2\n{\nrole: target\ncompany_name: c\ncity_name: city\ncountry_name: country\n}\n}\n")
		}, "both city and country"},
		{"achievementConditionInvalid", func(f *defFixture) {
			replaceFile(f, "def/achievements.sii", "SiiNunit\n{\nachievement_delivery : .achievement.x\n{\ncondition: nodot\nachievement_name: x\n}\nachievement_delivery_company : .x.c1.c2\n{\nrole: target\ncompany_name: c\ncity_name: city\n}\n}\n")
		}, "invalid achievement condition"},
		{"achievementFerryMissingEndpoint", func(f *defFixture) {
			replaceFile(f, "def/achievements.sii", "SiiNunit\n{\nachievement_ferry_data : .achievement.x\n{\nachievement_name: x\n}\n}\n")
		}, "assertion failed: undefined"},
		{"achievementCityMissingName", func(f *defFixture) {
			replaceFile(f, "def/achievements.sii", "SiiNunit\n{\nachievement_delivery_point_city : .achievement.x\n{\ncondition: .x.condition\nachievement_name: x\n}\nachievement_delivery_point_city : .x.k1\n{\nrole: source\n}\nachievement_delivery : .achievement.x\n{\ncondition: .x.condition\nachievement_name: x\n}\n}\n")
		}, "assertion failed: undefined"},
		{"oversizeInvalid", func(f *defFixture) { replaceFile(f, "def/oversize_offer_data.sii", "bad") }, ""},
		{"routeMissingFile", func(f *defFixture) { removeFile(f, "def/route.sii") }, "def/route.sii"},
		{"photoAlbumInvalid", func(f *defFixture) { replaceFile(f, "def/photo_album/cities.sui", "bad") }, ""},
		{"worldInvalidSII", func(f *defFixture) { replaceFile(f, "def/world/sign.sii", "bad") }, ""},
		{"mileageMissingEditorName", func(f *defFixture) {
			replaceFile(f, "def/sign/mileage_targets.sii", "SiiNunit\n{\nmileage_target : mileage.m1\n{\ndefault_name: \"d\"\ndistance_offset: 0\n}\n}\n")
		}, "missing required property editorName"},
		{"mileageMissingDistanceOffset", func(f *defFixture) {
			replaceFile(f, "def/sign/mileage_targets.sii", "SiiNunit\n{\nmileage_target : mileage.m1\n{\neditor_name: \"e\"\ndefault_name: \"d\"\n}\n}\n")
		}, "missing required property distanceOffset"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			f := richDefFixture()
			c.mutate(f)
			expectDefError(t, f, def.ATS, c.want)
		})
	}
}

func TestDefNilEntries(t *testing.T) {
	if _, err := def.Parse(nil, def.Options{}); err == nil {
		t.Fatal("nil entries must fail")
	}
}

func TestDefDefaultApplicationAndNilLogger(t *testing.T) {
	// Empty application defaults to ATS; nil logger exercises the no-op helpers.
	result, err := def.Parse(richDefFixture().entries(), def.Options{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	phoenix, _ := result.Cities.Get("phoenix")
	if phoenix.DLCGuard != 2 {
		t.Fatalf("default application guard = %d", phoenix.DLCGuard)
	}
}
