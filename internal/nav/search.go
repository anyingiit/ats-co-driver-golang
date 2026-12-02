package nav

import (
	"sort"
	"strings"
)

type SearchRequest struct {
	Input string
	Limit int
	Kind  string
}

func CreateSearchRequest(input string, limit int) (SearchRequest, error) {
	input = strings.TrimSpace(input)
	if len(input) < 1 {
		return SearchRequest{}, errString("empty search input")
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return SearchRequest{Input: input, Limit: limit}, nil
}

type errString string

func (e errString) Error() string { return string(e) }

type SearchResult struct {
	Kind     string
	Name     string
	Detail   string
	LngLat   LngLat
	Distance float64
	Score    float64
}

type SearchData struct {
	Cities     []CityItem
	Companies  []CompanyItem
	Pois       []PoiItem
	Favourites []CityItem
}

func (d SearchData) All() []SearchResult {
	var out []SearchResult
	for _, c := range d.Cities {
		out = append(out, SearchResult{Kind: "city", Name: c.Name, LngLat: LngLat{Lng: c.X, Lat: c.Y}})
	}
	for _, c := range d.Companies {
		out = append(out, SearchResult{Kind: "company", Name: c.Name, LngLat: LngLat{Lng: c.X, Lat: c.Y}})
	}
	for _, c := range d.Favourites {
		out = append(out, SearchResult{Kind: "favourite", Name: c.Name, LngLat: LngLat{Lng: c.X, Lat: c.Y}})
	}
	for _, p := range d.Pois {
		out = append(out, SearchResult{Kind: "poi", Name: p.Icon, LngLat: LngLat{Lng: p.X, Lat: p.Y}})
	}
	return out
}

func Search(data SearchData, req SearchRequest) []SearchResult {
	needle := strings.ToLower(req.Input)
	var out []SearchResult
	for _, r := range data.All() {
		if strings.Contains(strings.ToLower(r.Name), needle) || strings.Contains(strings.ToLower(r.Detail), needle) {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	if req.Limit > 0 && len(out) > req.Limit {
		out = out[:req.Limit]
	}
	return out
}

func SearchPoi(data SearchData, icon string) []SearchResult {
	var out []SearchResult
	for _, p := range data.Pois {
		if p.Icon == icon {
			out = append(out, SearchResult{Kind: "poi", Name: p.Icon, LngLat: LngLat{Lng: p.X, Lat: p.Y}})
		}
	}
	return out
}

func SynthesizeSearchResult(name, kind string, lat, lng float64) SearchResult {
	return SearchResult{Kind: kind, Name: name, LngLat: LngLat{Lng: lng, Lat: lat}}
}

func BaseProperties(result SearchResult, truck LngLat) SearchResult {
	if result.LngLat == (LngLat{}) {
		return result
	}
	result.Distance = DistanceMeters(truck, result.LngLat)
	return result
}

type SearchSortable struct {
	Result SearchResult
}

func SearchRankingCompare(a, b SearchResult) int {
	if a.Distance < b.Distance {
		return -1
	}
	if a.Distance > b.Distance {
		return 1
	}
	return strings.Compare(a.Name, b.Name)
}

func SortSearchResults(results []SearchResult) {
	sort.SliceStable(results, func(i, j int) bool { return SearchRankingCompare(results[i], results[j]) < 0 })
}

func SearchResultCount(results []SearchResult) int { return len(results) }
