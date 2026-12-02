package search

import (
	"encoding/json"
	"testing"

	"ats-co-driver/internal/nav"
	"ats-co-driver/tests/navigation/internal/navtest"
)

func loadData(t *testing.T) nav.SearchData {
	t.Helper()
	nd, err := nav.LoadNavigationData(navtest.Golden("fixtures/mini-map"))
	if err != nil {
		t.Fatal(err)
	}
	d := nav.SearchData{Cities: nd.Cities, Pois: nd.Pois}
	var companies []nav.CompanyItem
	if b, err := navtest.ReadFile(navtest.Golden("fixtures/mini-map/parser/usa-companies.json")); err == nil {
		_ = json.Unmarshal(b, &companies)
	}
	d.Companies = companies
	d.Favourites = append([]nav.CityItem{}, nd.Cities...)
	return d
}

func runCase(t *testing.T, id string) {
	d := loadData(t)
	switch id {
	case "TBD-NAV-026a":
		req, err := nav.CreateSearchRequest("Alpha", 0)
		if err != nil || req.Input != "Alpha" || req.Limit != 20 {
			t.Fatalf("request %+v err=%v", req, err)
		}
	case "TBD-NAV-026b":
		req, _ := nav.CreateSearchRequest("  Beta  ", 5)
		if req.Input != "Beta" || req.Limit != 5 {
			t.Fatalf("trim request %+v", req)
		}
	case "TBD-NAV-026c":
		req, _ := nav.CreateSearchRequest("x", 500)
		if req.Limit != 100 {
			t.Fatalf("limit clamp %d", req.Limit)
		}
	case "TBD-NAV-026d":
		if _, err := nav.CreateSearchRequest("   ", 0); err == nil {
			t.Fatalf("empty search must error")
		}
	case "TBD-NAV-026e":
		if _, err := nav.CreateSearchRequest("", 1); err == nil {
			t.Fatalf("empty search must error")
		}
	case "TBD-NAV-027a":
		results := nav.Search(d, nav.SearchRequest{Input: "Alpha", Limit: 10})
		if len(results) == 0 || results[0].Kind != "city" {
			t.Fatalf("city search %+v", results)
		}
	case "TBD-NAV-027b":
		results := nav.Search(d, nav.SearchRequest{Input: "beta", Limit: 10})
		if len(results) == 0 {
			t.Fatalf("case-insensitive search empty")
		}
	case "TBD-NAV-027c":
		results := nav.Search(d, nav.SearchRequest{Input: "Alpha", Limit: 1})
		if len(results) > 1 {
			t.Fatalf("limit ignored %d", len(results))
		}
	case "TBD-NAV-027d":
		results := nav.Search(d, nav.SearchRequest{Input: "zzz", Limit: 10})
		if len(results) != 0 {
			t.Fatalf("unexpected results %+v", results)
		}
	case "TBD-NAV-027e":
		results := nav.Search(d, nav.SearchRequest{Input: "gas_ico", Limit: 10})
		if len(results) == 0 || results[0].Kind != "poi" {
			t.Fatalf("poi search %+v", results)
		}
	case "TBD-NAV-027f":
		results := nav.Search(d, nav.SearchRequest{Input: "Alpha", Limit: 10})
		if results[0].Name != "Alpha" {
			t.Fatalf("alphabetical first %+v", results)
		}
	case "TBD-NAV-027g":
		all := d.All()
		if len(all) != len(d.Cities)+len(d.Companies)+len(d.Pois)+len(d.Favourites) {
			t.Fatalf("all count %d", len(all))
		}
	case "TBD-NAV-027h":
		if results := nav.Search(d, nav.SearchRequest{Input: "parking", Limit: 10}); len(results) == 0 {
			t.Fatalf("parking search empty")
		}
	case "TBD-NAV-027i":
		if results := nav.Search(d, nav.SearchRequest{Input: "ALPHA", Limit: 10}); len(results) == 0 {
			t.Fatalf("uppercase search empty")
		}
	case "TBD-NAV-027j":
		if results := nav.Search(d, nav.SearchRequest{Input: "Alpha", Limit: 10}); len(results) == 0 || results[0].LngLat.Lng == 0 {
			t.Fatalf("result coordinates missing %+v", results)
		}
	case "TBD-NAV-028a":
		if results := nav.SearchPoi(d, "gas_ico"); len(results) == 0 {
			t.Fatalf("gas poi empty")
		}
	case "TBD-NAV-028b":
		if results := nav.SearchPoi(d, "parking_ico"); len(results) == 0 {
			t.Fatalf("parking poi empty")
		}
	case "TBD-NAV-028c":
		if results := nav.SearchPoi(d, "unknown"); len(results) != 0 {
			t.Fatalf("unknown poi results %d", len(results))
		}
	case "TBD-NAV-028d":
		r := nav.SynthesizeSearchResult("Alpha", "city", 39, -96)
		if r.Name != "Alpha" || r.Kind != "city" || r.LngLat.Lng != -96 {
			t.Fatalf("synthesize %+v", r)
		}
	case "TBD-NAV-028e":
		r := nav.SynthesizeSearchResult("Beta", "company", 40, -95)
		if r.LngLat.Lat != 40 {
			t.Fatalf("synth lat %+v", r)
		}
	case "TBD-NAV-028f":
		results := nav.SearchPoi(d, "gas_ico")
		if nav.SearchResultCount(results) != len(results) {
			t.Fatalf("count mismatch")
		}
	case "TBD-NAV-028g":
		if nav.SearchResultCount(nil) != 0 {
			t.Fatalf("nil count")
		}
	case "TBD-NAV-028h":
		results := append(nav.SearchPoi(d, "gas_ico"), nav.SearchPoi(d, "parking_ico")...)
		if len(results) == 0 {
			t.Fatalf("combined empty")
		}
	case "TBD-NAV-028i":
		results := nav.Search(d, nav.SearchRequest{Input: "Alpha", Limit: 10})
		base := nav.BaseProperties(results[0], nav.LngLat{Lng: -96, Lat: 39})
		if base.Distance < 0 {
			t.Fatalf("base distance %v", base.Distance)
		}
	case "TBD-NAV-028j":
		if r := nav.BaseProperties(nav.SearchResult{}, nav.LngLat{}); r.Distance != 0 {
			t.Fatalf("zero coords must keep zero distance")
		}
	case "TBD-NAV-028k":
		if r := nav.BaseProperties(nav.SynthesizeSearchResult("x", "poi", 39, -96), nav.LngLat{Lng: -96, Lat: 39}); r.Distance != 0 {
			t.Fatalf("same point distance must be 0")
		}
	case "TBD-NAV-029a", "TBD-NAV-029b":
		if r := nav.BaseProperties(nav.SynthesizeSearchResult("x", "poi", 40, -95), nav.LngLat{Lng: -96, Lat: 39}); r.Distance <= 0 {
			t.Fatalf("distance must be positive")
		}
	case "TBD-NAV-029c":
		a := nav.SynthesizeSearchResult("a", "city", 39, -96)
		b := nav.SynthesizeSearchResult("b", "city", 40, -95)
		if nav.SearchRankingCompare(nav.BaseProperties(a, nav.LngLat{Lng: -96, Lat: 39}), nav.BaseProperties(b, nav.LngLat{Lng: -96, Lat: 39})) >= 0 {
			t.Fatalf("ranking compare failed")
		}
	case "TBD-NAV-029d":
		a := nav.BaseProperties(nav.SynthesizeSearchResult("a", "poi", 40, -95), nav.LngLat{Lng: -96, Lat: 39})
		b := nav.BaseProperties(nav.SynthesizeSearchResult("b", "poi", 39, -96), nav.LngLat{Lng: -96, Lat: 39})
		results := []nav.SearchResult{a, b}
		nav.SortSearchResults(results)
		if results[0].Name != "b" {
			t.Fatalf("sort order %+v", results)
		}
	case "TBD-NAV-029e":
		if nav.SearchRankingCompare(nav.SearchResult{Name: "a"}, nav.SearchResult{Name: "b"}) >= 0 {
			t.Fatalf("name tie-break failed")
		}
	case "TBD-NAV-030a":
		results := []nav.SearchResult{{Name: "a", Distance: 10}, {Name: "b", Distance: 5}}
		nav.SortSearchResults(results)
		if results[0].Name != "b" {
			t.Fatalf("sort results %+v", results)
		}
	case "TBD-NAV-030b":
		results := []nav.SearchResult{{Name: "b", Distance: 5}, {Name: "a", Distance: 5}}
		nav.SortSearchResults(results)
		if results[0].Name != "a" {
			t.Fatalf("tie sort %+v", results)
		}
	case "TBD-NAV-030c":
		results := []nav.SearchResult{}
		nav.SortSearchResults(results)
		if len(results) != 0 {
			t.Fatalf("empty sort")
		}
	case "TBD-NAV-030d":
		if nav.SearchResultCount([]nav.SearchResult{{}, {}}) != 2 {
			t.Fatalf("count mismatch")
		}
	case "TBD-NAV-030e":
		if nav.SearchRankingCompare(nav.SearchResult{Name: "a"}, nav.SearchResult{Name: "a"}) != 0 {
			t.Fatalf("equal compare")
		}
	case "TBD-NAV-030f":
		if nav.SearchRankingCompare(nav.SearchResult{Name: "a", Distance: 10}, nav.SearchResult{Name: "a", Distance: 5}) <= 0 {
			t.Fatalf("distance compare")
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
