package dashboard

// Legacy world data (P5-T4b-4 parity): the map-generated GeoJSON supplies city
// labels and bounds, the parser data supplies search cities/companies, the graph
// service areas supply fuel/rest/service stops and the countries file supplies
// time zones. All of it mirrors src/packages/apps/codriver/server.ts.

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
)

// City is one /api/cities row (legacy field order: name, rank, capital, lngLat).
type City struct {
	Name    string     `json:"name"`
	Rank    float64    `json:"rank"`
	Capital float64    `json:"capital"`
	LngLat  [2]float64 `json:"lngLat"`
	// Token/Country are internal helpers (legacy tsMapData city identity), not wire fields.
	Token   string `json:"-"`
	Country string `json:"-"`
}

// Company is one searchable company (wire search rows are built on the fly).
type Company struct {
	Token string `json:"-"`
	Name  string `json:"-"`
}

// searchCity is the legacy search/tz city view (tsMapData.cities).
type searchCity struct {
	Token  string
	Name   string
	State  string
	X, Y   float64
	CityID string
}

type secondaryTZ struct {
	Extent   [4]float64
	TimeZone float64
}

type countryInfo struct {
	Token        string
	Code         string
	Name         string
	TimeZone     float64
	TimeZoneName string
	Secondary    []secondaryTZ
}

// Stop is one graph service area (legacy allStops row).
// companyRow is one company map instance used by /api/search.
type companyRow struct {
	Token     string
	CityToken string
	NodeUID   uint64
	X, Y      float64
}

type Stop struct {
	NodeUID     uint64
	Facilities  []string
	X, Y        float64
	Description string
}

// world is the immutable map-derived data shared by the dashboard handlers.
type world struct {
	cities      []City
	bounds      [4]float64
	hasBounds   bool
	searchCity  map[string]*searchCity
	cityOrder   []*searchCity
	companyRows []companyRow
	companies   []*mapdata.Company
	companyName map[string]string // company token -> display name (companyDefs)
	countries   map[string]*countryInfo
	stops       []Stop
	usableNodes map[uint64]bool
	graph       nav.GraphData
	lut         nav.NodeLUT
	enabled     map[int]bool
	// mapData is the loaded parser world. It supplies the prefab descriptions
	// and prefab items that traffic-light awareness and the junction panel need
	// (REQ-NAV-022/023); nil keeps both features off.
	mapData *mapdata.MappedData
	// roundaboutTokens is the generated roundabouts file's prefab-token set
	// (<map>-roundabouts.json), the same source P1 uses to decide that a prefab
	// is a roundabout. nil means no roundabout data.
	roundaboutTokens map[string]bool
}

func emptyWorld() *world {
	return &world{
		searchCity:  map[string]*searchCity{},
		companyName: map[string]string{},
		countries:   map[string]*countryInfo{},
		graph:       nav.GraphData{},
		lut:         nav.NodeLUT{},
		usableNodes: map[uint64]bool{},
		enabled:     map[int]bool{0: true},
	}
}

// buildWorld assembles the legacy world view from the runtime configuration.
func buildWorld(cfg Config) *world {
	w := emptyWorld()
	if cfg.NavGraph != nil {
		w.graph = cfg.NavGraph.Graph
		w.lut = cfg.NavGraph.LUT
		for uid, neighbors := range w.graph {
			if len(neighbors.Forward)+len(neighbors.Backward) > 0 {
				w.usableNodes[uint64(uid)] = true
			}
		}
		if len(cfg.NavGraph.Enabled) > 0 {
			w.enabled = cfg.NavGraph.Enabled
		}
		for uid, area := range cfg.NavGraph.ServiceAreas {
			p, ok := w.lut[nav.NodeUid(uid)]
			if !ok {
				continue
			}
			w.stops = append(w.stops, Stop{
				NodeUID: uid, Facilities: area.Facilities, X: p.X, Y: p.Y,
				Description: area.Description,
			})
		}
	}
	w.mapData = cfg.MapData
	if cfg.ParserDir != "" {
		if rb, err := mapdata.ReadRoundaboutsData(ioutil.FromDir(cfg.ParserDir), "usa"); err == nil {
			w.roundaboutTokens = nav.RouteTokens(rb.PrefabTokens)
		}
	}
	if cfg.MapData != nil {
		for token, c := range cfg.MapData.Cities {
			w.searchCity[token] = &searchCity{Token: token, Name: c.Name, State: c.CountryToken, X: c.X, Y: c.Y}
		}
		for _, c := range cfg.MapData.Companies {
			w.companies = append(w.companies, c)
		}
	}
	// Graph stops are unordered in the map before Go; sort by node uid so the
	// candidate order (ties in bestStop) is deterministic, matching file order.
	sort.Slice(w.stops, func(i, j int) bool { return w.stops[i].NodeUID < w.stops[j].NodeUID })

	if cfg.ParserDir != "" {
		loadCompanyDefs(w, filepath.Join(cfg.ParserDir, "usa-companyDefs.json"))
		loadCountries(w, filepath.Join(cfg.ParserDir, "usa-countries.json"))
		loadCompanyRows(w, filepath.Join(cfg.ParserDir, "usa-companies.json"))
		loadCityRows(w, filepath.Join(cfg.ParserDir, "usa-cities.json"))
	}
	geoJSON := cfg.GeoJSONPath
	if geoJSON == "" && cfg.Home != "" {
		geoJSON = filepath.Join(cfg.Home, "map", "gen", "usa-map.geojson")
	}
	if geoJSON != "" {
		loadCityLabels(w, geoJSON)
	}
	if len(w.cities) == 0 && cfg.MapData != nil {
		keys := make([]string, 0, len(cfg.MapData.Cities))
		for token := range cfg.MapData.Cities {
			keys = append(keys, token)
		}
		sort.Strings(keys)
		for _, token := range keys {
			c := cfg.MapData.Cities[token]
			ll := toLngLat(c.X, c.Y)
			w.cities = append(w.cities, City{Name: c.Name, Rank: 0, Capital: 0, LngLat: ll, Token: token, Country: c.CountryToken})
		}
	}
	if len(w.cities) == 0 && cfg.ParserDir != "" {
		loadRawCities(w, filepath.Join(cfg.ParserDir, "usa-cities.json"))
	}
	if len(w.companies) == 0 && cfg.ParserDir != "" {
		loadRawCompanies(w, filepath.Join(cfg.ParserDir, "usa-companies.json"))
	}
	return w
}

// loadCityRows keeps the usa-cities.json file order for /api/search (legacy
// iterates the tsMapData cities map in insertion order).
func loadCityRows(w *world, path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	var raw []struct {
		Token        string  `json:"token"`
		Name         string  `json:"name"`
		CountryToken string  `json:"countryToken"`
		X            float64 `json:"x"`
		Y            float64 `json:"y"`
	}
	if err := json.NewDecoder(bufio.NewReaderSize(f, 1<<20)).Decode(&raw); err != nil {
		return
	}
	for _, c := range raw {
		sc := &searchCity{Token: c.Token, Name: c.Name, State: c.CountryToken, X: c.X, Y: c.Y}
		w.cityOrder = append(w.cityOrder, sc)
		if _, ok := w.searchCity[c.Token]; !ok {
			w.searchCity[c.Token] = sc
		}
	}
}

// loadCompanyRows keeps usa-companies.json order and the city token (search detail).
func loadCompanyRows(w *world, path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	var raw []struct {
		Token     string  `json:"token"`
		CityToken string  `json:"cityToken"`
		NodeUID   string  `json:"nodeUid"`
		X         float64 `json:"x"`
		Y         float64 `json:"y"`
	}
	if err := json.NewDecoder(bufio.NewReaderSize(f, 1<<20)).Decode(&raw); err != nil {
		return
	}
	for _, c := range raw {
		uid, _ := strconv.ParseUint(strings.TrimPrefix(c.NodeUID, "0x"), 16, 64)
		w.companyRows = append(w.companyRows, companyRow{Token: c.Token, CityToken: c.CityToken, NodeUID: uid, X: c.X, Y: c.Y})
	}
}

// loadRawCities is the partial-map fallback: usa-cities.json without the
// generated GeoJSON (no rank/capital, cities sorted by token).
func loadRawCities(w *world, path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	var raw []struct {
		Token        string  `json:"token"`
		Name         string  `json:"name"`
		CountryToken string  `json:"countryToken"`
		X            float64 `json:"x"`
		Y            float64 `json:"y"`
	}
	if err := json.NewDecoder(bufio.NewReaderSize(f, 1<<20)).Decode(&raw); err != nil {
		return
	}
	sort.Slice(raw, func(i, j int) bool { return raw[i].Token < raw[j].Token })
	for _, c := range raw {
		w.cities = append(w.cities, City{Name: c.Name, LngLat: toLngLat(c.X, c.Y), Token: c.Token, Country: c.CountryToken})
		if _, ok := w.searchCity[c.Token]; !ok {
			w.searchCity[c.Token] = &searchCity{Token: c.Token, Name: c.Name, State: c.CountryToken, X: c.X, Y: c.Y}
		}
	}
}

func loadRawCompanies(w *world, path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	var raw []struct {
		Token string  `json:"token"`
		X     float64 `json:"x"`
		Y     float64 `json:"y"`
	}
	if err := json.NewDecoder(bufio.NewReaderSize(f, 1<<20)).Decode(&raw); err != nil {
		return
	}
	for _, c := range raw {
		w.companies = append(w.companies, &mapdata.Company{Token: c.Token, X: c.X, Y: c.Y})
	}
}

func loadCompanyDefs(w *world, path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	var defs []struct {
		Token string `json:"token"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(bufio.NewReaderSize(f, 1<<20)).Decode(&defs); err != nil {
		return
	}
	for _, d := range defs {
		w.companyName[d.Token] = d.Name
	}
}

func loadCountries(w *world, path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	var raw []struct {
		Token             string  `json:"token"`
		Code              string  `json:"code"`
		Name              string  `json:"name"`
		TimeZone          float64 `json:"timeZone"`
		TimeZoneName      string  `json:"timeZoneName"`
		SecondaryTimeZone []struct {
			Extent   [4]float64 `json:"extent"`
			TimeZone float64    `json:"timeZone"`
		} `json:"secondaryTimeZones"`
	}
	if err := json.NewDecoder(bufio.NewReaderSize(f, 1<<20)).Decode(&raw); err != nil {
		return
	}
	for _, c := range raw {
		info := &countryInfo{Token: c.Token, Code: c.Code, Name: c.Name, TimeZone: c.TimeZone, TimeZoneName: c.TimeZoneName}
		for _, s := range c.SecondaryTimeZone {
			info.Secondary = append(info.Secondary, secondaryTZ{Extent: s.Extent, TimeZone: s.TimeZone})
		}
		w.countries[c.Token] = info
	}
}

// loadCityLabels streams the generated FeatureCollection and keeps the city
// features in file order (legacy cityLabels order) to derive /api/cities and
// the /api/meta bounds.
func loadCityLabels(w *world, path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	dec := json.NewDecoder(bufio.NewReaderSize(f, 1<<20))
	for {
		tok, err := dec.Token()
		if err != nil {
			return
		}
		if delim, ok := tok.(json.Delim); !ok || delim != '[' {
			continue
		}
		// Features array: stream feature objects.
		for dec.More() {
			var feat struct {
				Properties struct {
					Type      string   `json:"type"`
					Name      string   `json:"name"`
					ScaleRank *float64 `json:"scaleRank"`
					Capital   float64  `json:"capital"`
					DlcGuard  float64  `json:"dlcGuard"`
				} `json:"properties"`
				Geometry struct {
					Type        string          `json:"type"`
					Coordinates json.RawMessage `json:"coordinates"`
				} `json:"geometry"`
			}
			if err := dec.Decode(&feat); err != nil {
				return
			}
			if feat.Properties.Type != "city" || feat.Geometry.Type != "Point" {
				continue
			}
			var coords [2]float64
			if err := json.Unmarshal(feat.Geometry.Coordinates, &coords); err != nil {
				continue
			}
			rank := 5.0
			if feat.Properties.ScaleRank != nil {
				rank = *feat.Properties.ScaleRank
			}
			c := City{
				Name:    feat.Properties.Name,
				Rank:    rank,
				Capital: feat.Properties.Capital,
				LngLat:  coords,
			}
			w.cities = append(w.cities, c)
			if !w.hasBounds {
				w.bounds = [4]float64{c.LngLat[0], c.LngLat[1], c.LngLat[0], c.LngLat[1]}
				w.hasBounds = true
				continue
			}
			if c.LngLat[0] < w.bounds[0] {
				w.bounds[0] = c.LngLat[0]
			}
			if c.LngLat[1] < w.bounds[1] {
				w.bounds[1] = c.LngLat[1]
			}
			if c.LngLat[0] > w.bounds[2] {
				w.bounds[2] = c.LngLat[0]
			}
			if c.LngLat[1] > w.bounds[3] {
				w.bounds[3] = c.LngLat[1]
			}
		}
		// consume closing "]" then stop (features is the first top-level array)
		_, _ = dec.Token()
		return
	}
}

// cityName resolves a city display name by token (legacy cities.get(...).name).
func (w *world) cityName(token string) string {
	if c, ok := w.searchCity[token]; ok {
		return c.Name
	}
	return ""
}

// companyNameFor returns the display name for a company token.
func (w *world) companyNameFor(token string) string {
	if n, ok := w.companyName[token]; ok {
		return n
	}
	return token
}

// stopName renders a service-area name in the legacy format.
func (w *world) stopName(s Stop, kind string) string {
	has := func(f string) bool {
		for _, x := range s.Facilities {
			if x == f {
				return true
			}
		}
		return false
	}
	base := ""
	switch {
	case kind == "service" || (has("service_ico") && !has("gas_ico") && !has("parking_ico")):
		base = "Service station"
	case has("gas_ico") && has("parking_ico"):
		base = "Fuel + rest stop"
	case has("gas_ico"):
		base = "Fuel station"
	default:
		base = "Rest area"
	}
	if s.Description != "" {
		base += " (" + s.Description + ")"
	}
	return base
}

// tzAt mirrors the legacy state-of-nearest-city time zone lookup.
func (w *world) tzAt(x, y float64) (offset float64, abbr string) {
	best := &searchCity{}
	bestD := -1.0
	for _, c := range w.searchCity {
		d := (c.X-x)*(c.X-x) + (c.Y-y)*(c.Y-y)
		if bestD < 0 || d < bestD {
			bestD = d
			best = c
		}
	}
	const baseTZMin = -420.0
	offset = baseTZMin
	if best.Token == "" {
		return offset, abbrFor(offset, "")
	}
	country := w.countries[best.State]
	if country != nil {
		offset = country.TimeZone
		for _, s := range country.Secondary {
			if x >= s.Extent[0] && x <= s.Extent[2] && y >= s.Extent[1] && y <= s.Extent[3] {
				offset = s.TimeZone
			}
		}
	}
	name := ""
	if country != nil {
		name = country.TimeZoneName
	}
	return offset, abbrFor(offset, name)
}

func abbrFor(tz float64, countryName string) string {
	lower := strings.ToLower(countryName)
	if (strings.Contains(lower, "mst") || strings.Contains(lower, "mdt")) && tz == -360 {
		return "MT"
	}
	switch tz {
	case -480, -420:
		return "PT"
	case -360:
		return "MT"
	case -300:
		return "CT"
	case -240:
		return "ET"
	}
	if tz == 0 {
		return "UTC0"
	}
	return "UTC" + formatSigned(tz/60)
}

func formatSigned(v float64) string {
	if v >= 0 {
		return "+" + formatNumber(v)
	}
	return formatNumber(v)
}

func formatNumber(v float64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
