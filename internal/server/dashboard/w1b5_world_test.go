package dashboard

// P6-W1b-5 white-box coverage tests for world.go loaders/helpers (added tests
// only; existing cases untouched — task-206).

import (
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
	"ats-co-driver/internal/server/routing"
)

func writeFixture(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestW1b5BuildWorldNavGraphBranches(t *testing.T) {
	// Service area whose node has no LUT entry is skipped (continue arm).
	w := buildWorld(Config{NavGraph: &routing.NavGraph{
		Graph: nav.GraphData{
			1: {Forward: []nav.Neighbor{{NodeUID: 2, Distance: 10, Duration: 1}}},
			2: {},
		},
		LUT:     nav.NodeLUT{1: nav.XZ{X: 1, Y: 2}, 2: nav.XZ{X: 3, Y: 4}},
		Enabled: map[int]bool{0: true},
		ServiceAreas: map[uint64]mapdata.ServiceArea{
			2: {Facilities: []string{"gas_ico"}},
			1: {Facilities: []string{"parking_ico"}, Description: "d"},
			9: {Facilities: []string{"gas_ico"}}, // no LUT entry -> skipped
		},
	}})
	if len(w.stops) != 2 || w.stops[0].NodeUID != 1 || w.stops[1].NodeUID != 2 {
		t.Fatalf("stops = %+v (sort arm)", w.stops)
	}
	if !w.usableNodes[1] || w.usableNodes[2] {
		t.Fatalf("usable = %v", w.usableNodes)
	}
	// MapData fallback for cities when no GeoJSON/parser dir is present.
	w = buildWorld(Config{MapData: &mapdata.MappedData{
		Cities: map[string]*mapdata.City{
			"a": {Name: "Alpha", CountryToken: "usa", X: 1, Y: 2},
			"b": {Name: "Beta", CountryToken: "usa", X: 3, Y: 4},
		},
		Companies: map[uint64]*mapdata.Company{7: {Token: "co"}},
	}})
	if len(w.cities) != 2 || w.cities[0].Name != "Alpha" || len(w.companies) != 1 {
		t.Fatalf("world fallback cities=%v companies=%v", w.cities, w.companies)
	}
}

func TestW1b5LoadersDecodeErrors(t *testing.T) {
	dir := t.TempDir()
	bad := writeFixture(t, dir, "bad.json", "{not-json")
	w := emptyWorld()
	loadCityRows(w, bad)
	loadCompanyRows(w, bad)
	loadRawCities(w, bad)
	loadRawCompanies(w, bad)
	loadCompanyDefs(w, bad)
	loadCountries(w, bad)
	loadCityLabels(w, bad)
	if len(w.cityOrder) != 0 || len(w.companyRows) != 0 || len(w.cities) != 0 {
		t.Fatalf("bad files populated world")
	}
	// Missing files are silent no-ops.
	missing := filepath.Join(dir, "missing.json")
	loadCityRows(w, missing)
	loadCompanyRows(w, missing)
	loadRawCities(w, missing)
	loadRawCompanies(w, missing)
	loadCompanyDefs(w, missing)
	loadCountries(w, missing)
	loadCityLabels(w, missing)
}

func TestW1b5LoadersPopulate(t *testing.T) {
	dir := t.TempDir()
	w := emptyWorld()
	loadCityRows(w, writeFixture(t, dir, "usa-cities.json",
		`[{"token":"c1","name":"City One","countryToken":"usa","x":10,"y":20},{"token":"c2","name":"City Two","countryToken":"usa","x":-10,"y":-20}]`))
	if len(w.cityOrder) != 2 || w.searchCity["c1"] == nil {
		t.Fatalf("cities = %+v %v", w.cityOrder, w.searchCity)
	}
	loadCompanyRows(w, writeFixture(t, dir, "usa-companies.json",
		`[{"token":"co","cityToken":"c1","nodeUid":"0x10","x":1,"y":2}]`))
	if len(w.companyRows) != 1 || w.companyRows[0].NodeUID != 16 {
		t.Fatalf("companyRows = %+v", w.companyRows)
	}
	loadCompanyDefs(w, writeFixture(t, dir, "usa-companyDefs.json",
		`[{"token":"co","name":"Company One"}]`))
	if w.companyName["co"] != "Company One" {
		t.Fatalf("companyName = %v", w.companyName)
	}
	loadCountries(w, writeFixture(t, dir, "usa-countries.json",
		`[{"token":"usa","code":"US","name":"USA","timeZone":-420,"timeZoneName":"Pacific","secondaryTimeZones":[{"extent":[-100,-10,-90,10],"timeZone":-360}]}]`))
	country := w.countries["usa"]
	if country == nil || len(country.Secondary) != 1 || country.Secondary[0].TimeZone != -360 {
		t.Fatalf("country = %+v", country)
	}
	// Raw fallbacks: searchCity already present stays untouched.
	w.searchCity["c1"] = &searchCity{Token: "c1", Name: "Keep"}
	loadRawCities(w, writeFixture(t, dir, "usa-cities.json",
		`[{"token":"c1","name":"Override","countryToken":"usa","x":1,"y":1},{"token":"c3","name":"City Three","countryToken":"usa","x":5,"y":6}]`))
	if w.searchCity["c1"].Name != "Keep" || w.searchCity["c3"] == nil {
		t.Fatalf("raw cities merge = %v", w.searchCity)
	}
	if len(w.cities) != 2 {
		t.Fatalf("raw cities = %+v", w.cities)
	}
	loadRawCompanies(w, writeFixture(t, dir, "usa-companies.json",
		`[{"token":"rawco","x":3,"y":4}]`))
	if len(w.companies) != 1 || w.companies[0].Token != "rawco" {
		t.Fatalf("raw companies = %+v", w.companies)
	}
}

func TestW1b5LoadCityLabelsStreaming(t *testing.T) {
	dir := t.TempDir()
	geo := writeFixture(t, dir, "map.geojson",
		`[{"properties":{"type":"city","name":"A","scaleRank":2,"capital":1},"geometry":{"type":"Point","coordinates":[10,20]}},`+
			`{"properties":{"type":"city","name":"B"},"geometry":{"type":"Point","coordinates":[-30,-40]}},`+
			`{"properties":{"type":"city","name":"C"},"geometry":{"type":"Point","coordinates":[50,60]}},`+
			`{"properties":{"type":"road","name":"skip"},"geometry":{"type":"LineString","coordinates":[]}},`+
			`{"properties":{"type":"city","name":"badcoord"},"geometry":{"type":"Point","coordinates":"oops"}}]`)
	w := emptyWorld()
	loadCityLabels(w, geo)
	if len(w.cities) != 3 || !w.hasBounds {
		t.Fatalf("cities=%+v bounds=%v", w.cities, w.bounds)
	}
	if w.cities[0].Rank != 2 || w.cities[1].Rank != 5 {
		t.Fatalf("ranks = %v %v", w.cities[0].Rank, w.cities[1].Rank)
	}
	// Bounds expanded both ways (min lng/lat, max lng/lat).
	want := [4]float64{-30, -40, 50, 60}
	if w.bounds != want {
		t.Fatalf("bounds = %v want %v", w.bounds, want)
	}
	// Token-level failure: truncated JSON returns from the token stream.
	w = emptyWorld()
	loadCityLabels(w, writeFixture(t, dir, "trunc.geojson", "{"))
	if len(w.cities) != 0 {
		t.Fatalf("truncated cities = %+v", w.cities)
	}
	// Decode-level failure inside the feature array.
	loadCityLabels(w, writeFixture(t, dir, "badfeat.geojson", `[{"properties":{"type":"city"`))
}

func TestW1b5WorldHelpers(t *testing.T) {
	w := emptyWorld()
	if got := w.cityName("nope"); got != "" {
		t.Fatalf("cityName = %q", got)
	}
	w.searchCity["c1"] = &searchCity{Token: "c1", Name: "City One", State: "usa"}
	if got := w.cityName("c1"); got != "City One" {
		t.Fatalf("cityName = %q", got)
	}
	if got := w.companyNameFor("nope"); got != "nope" {
		t.Fatalf("companyNameFor fallback = %q", got)
	}
	w.companyName["co"] = "Company One"
	if got := w.companyNameFor("co"); got != "Company One" {
		t.Fatalf("companyNameFor = %q", got)
	}
	// stopName variants: explicit service kind, service-only, fuel+rest, fuel, rest.
	cases := []struct {
		stop Stop
		kind string
		want string
	}{
		{Stop{Facilities: []string{"gas_ico"}, Description: "d"}, "service", "Service station (d)"},
		{Stop{Facilities: []string{"service_ico"}}, "", "Service station"},
		{Stop{Facilities: []string{"gas_ico", "parking_ico"}}, "", "Fuel + rest stop"},
		{Stop{Facilities: []string{"gas_ico"}}, "", "Fuel station"},
		{Stop{}, "", "Rest area"},
	}
	for _, tc := range cases {
		if got := w.stopName(tc.stop, tc.kind); got != tc.want {
			t.Fatalf("stopName(%v,%q) = %q want %q", tc.stop.Facilities, tc.kind, got, tc.want)
		}
	}
}

func TestW1b5TimezoneHelpers(t *testing.T) {
	// Empty world: no nearest city -> base offset with UTC label.
	w := emptyWorld()
	if off, abbr := w.tzAt(0, 0); off != -420 || abbr != "PT" {
		t.Fatalf("empty tzAt = %v %q", off, abbr)
	}
	// City without country entry -> default offset.
	w.searchCity["c1"] = &searchCity{Token: "c1", Name: "One", State: "xx", X: 0, Y: 0}
	if off, _ := w.tzAt(0, 0); off != -420 {
		t.Fatalf("unknown country offset = %v", off)
	}
	// Country timezone + secondary zone hit + name-derived MT label.
	w.countries["usa"] = &countryInfo{
		Token: "usa", TimeZone: -420, TimeZoneName: "MST",
		Secondary: []secondaryTZ{{Extent: [4]float64{-1, -1, 1, 1}, TimeZone: -360}},
	}
	w.searchCity["c1"].State = "usa"
	if off, abbr := w.tzAt(0, 0); off != -360 || abbr != "MT" {
		t.Fatalf("secondary tz = %v %q", off, abbr)
	}
	if off, abbr := w.tzAt(100, 100); off != -420 || abbr != "PT" {
		t.Fatalf("primary tz = %v %q", off, abbr)
	}
	// abbrFor covers all legacy zones and the UTC fallbacks.
	cases := []struct {
		tz   float64
		name string
		want string
	}{
		{-480, "", "PT"}, {-420, "", "PT"}, {-360, "", "MT"}, {-300, "", "CT"}, {-240, "", "ET"},
		{0, "", "UTC0"}, {120, "", "UTC+2"}, {-90, "", "UTC-1.5"},
	}
	for _, tc := range cases {
		if got := abbrFor(tc.tz, tc.name); got != tc.want {
			t.Fatalf("abbrFor(%v,%q) = %q want %q", tc.tz, tc.name, got, tc.want)
		}
	}
}
