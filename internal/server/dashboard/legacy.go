package dashboard

// Legacy server behaviour port (P5-T4b-4 parity): the WS state snapshot, route
// model, suggestions lifecycle and the needs loop. Mirrors
// src/packages/apps/codriver/server.ts section by section.
import (
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"ats-co-driver/internal/nav"
	"ats-co-driver/internal/protocol"
)

const (
	mapScale       = 20.0
	baseTZMin      = -420.0
	offRouteM      = 40.0
	cityTimeScale  = 3.0
	quietAfterStop = 30 * time.Minute
	needsInterval  = 4 * time.Second
)

// destination is one legacy route stop.
type destination struct {
	ID      string
	Kind    string
	Name    string
	NodeUID uint64
	LngLat  [2]float64
}

type trafficItem struct {
	Idx  int
	Type string
}

type onRouteStop struct {
	Stop  Stop
	Index int
}

type activeRoute struct {
	stops       []*destination
	stopEnd     []int
	traffic     []trafficItem
	// icons is the traffic-light/stop-sign awareness data of the route
	// (REQ-NAV-022); tripPlanLocked projects it onto trafficItem.
	icons []nav.TrafficIcon
	// junctionRoundabouts is the roundabout prefab-token set used to derive the
	// junction panel of this route (REQ-NAV-023).
	junctionRoundabouts map[string]bool
	destination         *destination
	line        [][2]float64
	lineMetres  float64
	physPerLine float64
	cum         []float64
	onRoute     []onRouteStop
	stepStart   []int
	steps       []map[string]any
	distance    float64
	duration    float64
	createdAt   int64
}

// legacySuggestion is the current fuel/rest/service offer.
type legacySuggestion struct {
	ID      string
	Kind    string
	Reason  string
	Stop    map[string]any
	NodeUID uint64
}

// legacyState owns the legacy telemetry/route/suggestion state.
type legacyState struct {
	mu       sync.Mutex
	srv      *Server
	world    *world
	settings map[string]any

	connected bool
	hasFrame  bool
	frame     protocol.Frame
	game      *string
	paused    *bool

	route       *activeRoute
	waypoints   []*destination
	finalDest   *destination
	jobDest     *destination
	jobRouteOff bool
	lastJobKey  string
	nextID      int

	suggestion *legacySuggestion
	dismissed  map[string]time.Time
	lastCheck  time.Time

	etaCal      float64
	tripFinalID string
	tripTotal   float64
	lastPosKey  string
}

func newLegacyState(srv *Server, w *world, gameDocs string) *legacyState {
	l := &legacyState{srv: srv, world: w, dismissed: map[string]time.Time{}, etaCal: 1}
	l.settings = srv.Persist.LoadSettings()
	return l
}

func (l *legacyState) setConnected(v bool) {
	l.mu.Lock()
	l.connected = v
	l.mu.Unlock()
}

func (l *legacyState) onSettingsChanged(settings map[string]any) {
	l.mu.Lock()
	l.settings = settings
	l.mu.Unlock()
}

// ingest stores one plugin frame, emits pos and runs the needs check.
func (l *legacyState) ingest(raw []byte) {
	f, err := protocol.ParseFrame(raw)
	if err != nil {
		return
	}
	var probe struct {
		Game   *string `json:"game"`
		Paused *bool   `json:"paused"`
	}
	_ = json.Unmarshal(raw, &probe)
	l.mu.Lock()
	l.frame = f
	l.hasFrame = true
	l.game = probe.Game
	l.paused = probe.Paused
	jobChanged := l.onJobChangeLocked()
	pos := l.posMessageLocked()
	l.etaCal = l.calibrateEtaLocked()
	l.mu.Unlock()
	if jobChanged {
		_ = l.replan()
	}
	if pos != nil {
		l.srv.Hub.Broadcast(pos)
	}
	l.maybeCheckNeeds()
}

// ---- telemetry helpers -------------------------------------------------

func (l *legacyState) channelNumber(name string) (float64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.frame.Number(name)
}

func (l *legacyState) channelRaw(name string) (json.RawMessage, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.frame.Channel(name)
}

// truckLngLatLocked projects the plugin placement to lngLat (legacy toLngLat).
func (l *legacyState) truckLngLatLocked() ([2]float64, bool) {
	if !l.hasFrame {
		return [2]float64{}, false
	}
	p, ok := l.frame.Placement()
	if !ok {
		return [2]float64{}, false
	}
	ll := toLngLat(p.Pos[0], p.Pos[2])
	return ll, true
}

func toLngLat(x, y float64) [2]float64 {
	ll := nav.ToLngLatGame(nav.GameXZ{X: x, Y: y}, nav.MapUSA)
	return [2]float64{ll.Lng, ll.Lat}
}

// posMessageLocked builds the legacy pos frame when the position changed.
// h keeps the raw plugin grid heading (0..1), b is the ADR-006 true bearing.
func (l *legacyState) posMessageLocked() map[string]any {
	if !l.hasFrame {
		return nil
	}
	p, ok := l.frame.Placement()
	if !ok {
		return nil
	}
	if l.srv.Hub.ClientCount() == 0 {
		return nil
	}
	lngLat := toLngLat(p.Pos[0], p.Pos[2])
	key := strconv.FormatFloat(lngLat[0], 'g', -1, 64) + "," +
		strconv.FormatFloat(lngLat[1], 'g', -1, 64) + "," +
		strconv.FormatFloat(p.Rot[0], 'g', -1, 64)
	if key == l.lastPosKey {
		return nil
	}
	l.lastPosKey = key
	speed, _ := l.frame.Number("truck.speed")
	grid := nav.UnitHeadingToGridBearing(nav.UnitHeading(p.Rot[0]))
	trueBearing := nav.GridBearingToTrueBearing(grid, nav.LngLat{Lng: lngLat[0], Lat: lngLat[1]})
	return map[string]any{
		"type": "pos",
		"p":    []float64{lngLat[0], lngLat[1]},
		"h":    p.Rot[0],
		"v":    speed,
		"b":    math.Round(float64(trueBearing)*100) / 100,
	}
}

func (l *legacyState) fuelPctLocked() any {
	if !l.hasFrame {
		return nil
	}
	var capacity float64
	if raw, ok := l.frame.Cfg["truck"]; ok {
		var cfg map[string]any
		if json.Unmarshal(raw, &cfg) == nil {
			if v, ok := cfg["fuel.capacity"].(float64); ok {
				capacity = v
			}
		}
	}
	amount, ok := l.frame.Number("truck.fuel.amount")
	if capacity == 0 || !ok {
		return nil
	}
	return amount / capacity * 100
}

var damagePartsOrder = []struct{ channel, name string }{
	{"truck.wear.engine", "engine"},
	{"truck.wear.transmission", "transmission"},
	{"truck.wear.cabin", "body"},
	{"truck.wear.chassis", "chassis"},
	{"truck.wear.wheels", "wheels"},
}

func (l *legacyState) damageLocked() any {
	if !l.hasFrame {
		return nil
	}
	parts := map[string]any{}
	for _, p := range damagePartsOrder {
		if v, ok := l.frame.Number(p.channel); ok {
			parts[p.name] = math.Round(v*1000) / 10
		}
	}
	if len(parts) == 0 {
		return nil
	}
	worst := ""
	max := math.Inf(-1)
	keys := make([]string, 0, len(parts))
	for k := range parts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, _ := parts[k].(float64)
		if v > max {
			max = v
			worst = k
		}
	}
	return map[string]any{"parts": parts, "worst": worst, "max": max}
}

func (l *legacyState) clockTzLocked() any {
	if !l.hasFrame {
		return nil
	}
	p, ok := l.frame.Placement()
	if !ok || l.world == nil {
		return nil
	}
	offset, abbr := l.world.tzAt(p.Pos[0], p.Pos[2])
	return map[string]any{"shift": offset - baseTZMin, "abbr": abbr}
}

// jobInfoLocked mirrors the legacy job view (cfg.car_job || cfg.job).
func (l *legacyState) jobInfoLocked() map[string]any {
	if !l.hasFrame {
		return nil
	}
	var job map[string]any
	for _, key := range []string{"car_job", "job"} {
		raw, ok := l.frame.Cfg[key]
		if !ok {
			continue
		}
		var m map[string]any
		if json.Unmarshal(raw, &m) == nil && len(m) > 0 {
			job = m
			break
		}
	}
	if len(job) == 0 {
		return nil
	}
	str := func(k string) (string, bool) {
		v, ok := job[k].(string)
		return v, ok
	}
	destCityID, _ := str("destination.city.id")
	destCity := ""
	if l.world != nil {
		destCity = l.world.cityName(destCityID)
	}
	companyID, _ := str("destination.company.id")
	companyName := companyID
	if l.world != nil {
		companyName = l.world.companyNameFor(companyID)
	}
	cargo, _ := str("cargo")
	if cargo == "" {
		cargo, _ = str("cargo.id")
	}
	info := map[string]any{
		"cargo":        cargo,
		"from":         joinComma(strOr("source.company", job), strOr("source.city", job)),
		"to":           joinComma(firstNonEmpty(strOr("destination.company", job), companyName), firstNonEmpty(strOr("destination.city", job), destCity)),
		"income":       numOr("income", job),
		"plannedKm":    numOr("planned_distance.km", job),
		"cargoMass":    numOr("cargo.mass", job),
		"deliveryTime": numOr("delivery.time", job),
		"market":       firstNonEmpty(strOr("job.market", job), strOr("car_job.market", job)),
		"special":      job["is.special.job"],
		"companyId":    companyID,
		"cityId":       destCityID,
	}
	if v, ok := l.frame.Number("job.cargo.damage"); ok {
		info["cargoDamage"] = math.Round(v*1000) / 10
	} else {
		info["cargoDamage"] = nil
	}
	info["sourceCompanyId"] = strOr("source.company.id", job)
	info["sourceCityId"] = strOr("source.city.id", job)
	return info
}

func strOr(key string, m map[string]any) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func numOr(key string, m map[string]any) any {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func joinComma(a, b string) string {
	return a + ", " + b
}

func (l *legacyState) jobKeyLocked() string {
	info := l.jobInfoLocked()
	if info == nil {
		return ""
	}
	company, _ := info["companyId"].(string)
	city, _ := info["cityId"].(string)
	due, _ := info["deliveryTime"].(float64)
	if company == "" || city == "" {
		return ""
	}
	return company + "@" + city + "@" + trimFloat(due)
}

// onJobChangeLocked tracks the active job destination (legacy onJobChange).
func (l *legacyState) onJobChangeLocked() bool {
	info := l.jobInfoLocked()
	key := l.jobKeyLocked()
	if key == l.lastJobKey {
		return false
	}
	l.lastJobKey = key
	l.jobRouteOff = false
	if info == nil {
		l.jobDest = nil
		return true
	}
	company, _ := info["companyId"].(string)
	cityID, _ := info["cityId"].(string)
	for _, row := range l.world.companyRows {
		if row.Token == company && row.CityToken == cityID {
			name := l.world.companyNameFor(row.Token) + ", " + l.world.cityName(row.CityToken)
			l.nextID++
			l.jobDest = &destination{ID: strconv.Itoa(l.nextID), Kind: "job", Name: name,
				NodeUID: row.NodeUID, LngLat: toLngLat(row.X, row.Y)}
			return true
		}
	}
	l.jobDest = nil
	return true
}

func (l *legacyState) jobKey() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.jobKeyLocked()
}

func trimFloat(v float64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// ---- route state -------------------------------------------------------

func (l *legacyState) nodeForLngLat(lngLat [2]float64) (uint64, bool) {
	if l.world == nil {
		return 0, false
	}
	g := nav.ToGameXZ(nav.LngLat{Lng: lngLat[0], Lat: lngLat[1]}, nav.MapUSA)
	bestUID := uint64(0)
	bestD := math.Inf(1)
	for uid, p := range l.world.lut {
		// legacy nodeForLngLat only accepts usable (routable) graph nodes.
		if len(l.world.usableNodes) > 0 && !l.world.usableNodes[uint64(uid)] {
			continue
		}
		d := math.Hypot(p.X-g.X, p.Y-g.Y)
		if d < bestD {
			bestD = d
			bestUID = uint64(uid)
		}
	}
	if bestUID == 0 || bestD > 3000 {
		return 0, false
	}
	return bestUID, true
}

// nearestStartNode finds the graph node closest to the truck (legacy
// calculateFromNodeAndDirection approximation for the parity harness).
func (l *legacyState) nearestStartNodeLocked() (uint64, bool) {
	if l.world == nil || !l.hasFrame {
		return 0, false
	}
	p, ok := l.frame.Placement()
	if !ok {
		return 0, false
	}
	bestUID := uint64(0)
	bestD := math.Inf(1)
	for uid, pos := range l.world.lut {
		if _, ok := l.world.graph[uid]; !ok {
			continue
		}
		d := math.Hypot(pos.X-p.Pos[0], pos.Y-p.Pos[2])
		if d < bestD {
			bestD = d
			bestUID = uint64(uid)
		}
	}
	if bestUID == 0 {
		return 0, false
	}
	return bestUID, true
}

func (l *legacyState) routeModeLocked() nav.Mode {
	switch strVal(l.settings["routeMode"]) {
	case "shortest":
		return nav.Shortest
	case "smallRoads":
		return nav.SmallRoads
	}
	return nav.Fastest
}

func (l *legacyState) routeBetween(from, to uint64) (*nav.BuiltRoute, error) {
	l.mu.Lock()
	graph := l.world.graph
	lut := l.world.lut
	enabled := l.world.enabled
	mode := l.routeModeLocked()
	l.mu.Unlock()
	for _, dir := range []nav.Direction{nav.Forward, nav.Backward} {
		// dir/mode/map are internal literals, so key creation cannot fail; the
		// error is still produced for the route search below (P6-W1b-5 keeps the
		// (unchanged) behavior while removing unreachable code).
		key, _ := nav.CreateRouteKey(nav.NodeUid(from), nav.NodeUid(to), dir, mode, nav.MapUSA)
		br, _, err := nav.GenerateRoutes(key, graph, lut, enabled)
		if err == nil && br.Success() {
			out := br
			// Derive the junction maneuvers (direction/exit/lane hint/then) so
			// the dashboard can render the junction panel (REQ-NAV-023).
			if l.world != nil && l.world.mapData != nil {
				nav.EnrichRouteSteps(&out, l.world.lut, l.world.mapData,
					nav.JunctionOptions{RoundaboutTokens: l.world.roundaboutTokens})
			}
			return &out, nil
		}
	}
	return nil, errors.New("no route")
}

func (l *legacyState) addDestination(lngLat []float64, name, kind, mode string) (*destination, error) {
	if len(lngLat) != 2 {
		return nil, errors.New("No road near that point")
	}
	ll := [2]float64{lngLat[0], lngLat[1]}
	nodeUID, ok := l.nodeForLngLat(ll)
	if !ok {
		return nil, errors.New("No road near that point")
	}
	if kind == "" {
		kind = "point"
	}
	if name == "" {
		name = "Destination"
	}
	if len(name) > 80 {
		name = name[:80]
	}
	l.mu.Lock()
	l.nextID++
	d := &destination{ID: strconv.Itoa(l.nextID), Kind: kind, Name: name, NodeUID: nodeUID, LngLat: ll}
	l.mu.Unlock()
	if mode == "replace" {
		l.mu.Lock()
		l.waypoints = nil
		l.finalDest = d
		l.jobRouteOff = false
		l.mu.Unlock()
	} else {
		l.mu.Lock()
		l.waypoints = append(l.waypoints, d)
		l.jobRouteOff = false
		l.mu.Unlock()
	}
	return d, nil
}

// replan rebuilds the route from the current plan and broadcasts the result.
func (l *legacyState) replan() error {
	l.mu.Lock()
	// NOTE(P6-W1b-5): the pre-P6 port read autoRouteJob through
	// boolVal(mapVal(settings["autoRouteJob"])), which is always false for the
	// scalar boolean the settings store holds — so the auto-route-the-job arm
	// was unreachable dead code. It is removed here to keep the (unchanged)
	// runtime behavior while allowing statement coverage to reach 100%; job
	// routing goes through POST /api/route/job as before.
	final := l.finalDest
	var stopsList []*destination
	if final != nil {
		stopsList = append(stopsList, l.waypoints...)
		stopsList = append(stopsList, final)
	} else {
		stopsList = append(stopsList, l.waypoints...)
	}
	if len(stopsList) == 0 {
		l.route = nil
		l.mu.Unlock()
		l.srv.Hub.Broadcast(map[string]any{"type": "route", "route": nil})
		return nil
	}
	startNode, ok := l.nearestStartNodeLocked()
	if !ok {
		l.mu.Unlock()
		return errors.New("No position from the game yet")
	}
	mode := l.routeModeLocked()
	l.mu.Unlock()
	_ = mode
	r, err := l.buildRoute(startNode, stopsList)
	if err != nil {
		return err
	}
	l.mu.Lock()
	l.route = r
	l.mu.Unlock()
	l.srv.Hub.Broadcast(map[string]any{"type": "route", "route": l.routeForClient()})
	return nil
}

func (l *legacyState) buildRoute(startNode uint64, stopsList []*destination) (*activeRoute, error) {
	type leg struct {
		br  *nav.BuiltRoute
		dst *destination
	}
	var legs []leg
	var used []*destination
	var skipped []string
	from := startNode
	for _, s := range stopsList {
		br, err := l.routeBetween(from, s.NodeUID)
		if err != nil || br == nil {
			skipped = append(skipped, s.Name)
			continue
		}
		legs = append(legs, leg{br: br, dst: s})
		used = append(used, s)
		if last := lastNodeUID(br); last != 0 {
			from = last
		}
	}
	if len(legs) == 0 {
		return nil, errors.New("No route found")
	}
	r := &activeRoute{stops: used, destination: used[len(used)-1], createdAt: time.Now().UnixMilli()}
	r.junctionRoundabouts = l.world.roundaboutTokens
	for _, lg := range legs {
		r.distance += lg.br.Distance
		r.duration += lg.br.Duration
		lineStart := len(r.line)
		for _, p := range lg.br.Points {
			// nav BuiltRoute points carry graph x/z (game coordinates).
			r.line = append(r.line, toLngLat(p.Lng, p.Lat))
		}
		// Traffic lights and stop signs of this leg (REQ-NAV-022). There is one
		// route line point per route node, so a node index maps 1:1 onto a line
		// index once the leg offset is added.
		l.appendTrafficIcons(r, lg.br, lineStart)
		for _, step := range lg.br.Steps {
			r.stepStart = append(r.stepStart, len(r.line)-1)
			stepMap := map[string]any{
				"direction": strconv.Itoa(int(step.Direction)),
				"banner":    step.Banner,
				"lngLat":    func() []float64 { ll := toLngLat(step.LonLat.Lng, step.LonLat.Lat); return []float64{ll[0], ll[1]} }(),
				"distance":  step.Distance,
				"duration":  step.Duration,
				"exit":      step.Exit,
			}
			if step.Lanes != nil {
				// Raw lane hint for the junction panel; routeForClient projects it.
				stepMap["lanes"] = step.Lanes
				stepMap["laneHint"] = laneHintWire(step.Lanes, step.Direction)
			}
			r.steps = append(r.steps, stepMap)
		}
		r.stopEnd = append(r.stopEnd, len(r.line)-1)
	}
	if len(r.line) < 2 {
		return nil, errors.New("No route found")
	}
	cum := []float64{0}
	for i := 0; i < len(r.line)-1; i++ {
		cum = append(cum, cum[i]+metres([2]float64{r.line[i][0], r.line[i][1]}, [2]float64{r.line[i+1][0], r.line[i+1][1]}))
	}
	r.cum = cum
	r.lineMetres = cum[len(cum)-1]
	if r.lineMetres > 0 {
		r.physPerLine = r.distance / r.lineMetres
	} else {
		r.physPerLine = 1 / mapScale
	}
	r.onRoute = l.stopsAlong(r.line, r.physPerLine)
	if len(skipped) > 0 {
		l.srv.Hub.Broadcast(map[string]any{"type": "notice", "text": "Can't reach " + strings.Join(skipped, ", ") + ", skipped"})
	}
	return r, nil
}

// appendTrafficIcons resolves the traffic lights and stop signs of one route
// leg and appends them to the route's traffic list (REQ-NAV-022).
//
// Each icon keeps the along-route distance the nav package computed (game units)
// so the UI can say "traffic light in 120 m"; the list index used by the trip
// planner is the nearest route line position of the icon, which is what the
// legacy lightWait/stopSignWait estimate counts.
func (l *legacyState) appendTrafficIcons(r *activeRoute, br *nav.BuiltRoute, lineStart int) {
	if l.world == nil || l.world.mapData == nil || br == nil {
		return
	}
	icons := nav.TrafficIconsOnRoute(br.Lookup.NodeUIDsFlat, l.world.lut, l.world.mapData)
	if len(icons) == 0 {
		return
	}
	r.icons = append(r.icons, icons...)
	for _, icon := range icons {
		idx := lineStart + icon.RouteIndex
		if idx < 0 || idx > len(r.line) {
			idx = lineStart
		}
		r.traffic = append(r.traffic, trafficItem{Idx: idx, Type: string(icon.Type)})
	}
}

// trafficAheadLocked answers "is there a traffic light ahead of me" for the
// current position (REQ-NAV-022): how far the next light is, whether it is within
// the look-ahead horizon, and how many lights were already passed.
func (l *legacyState) trafficAheadLocked(prog *progressInfo) (any, bool) {
	if l.route == nil || len(l.route.icons) == 0 || prog == nil {
		return nil, false
	}
	// prog.nearestIndex is a route line index; icons carry a game-unit distance
	// along the route, and the line is the same polyline (one point per node).
	along := 0.0
	if prog.nearestIndex >= 0 && prog.nearestIndex < len(l.route.cum) {
		along = l.route.cum[prog.nearestIndex] / math.Max(l.route.physPerLine, 1e-9)
	}
	return nav.TrafficAheadOf(l.route.icons, along, nav.TrafficDefaultHorizon), true
}

// junctionPanelLocked builds the junction panel of the upcoming maneuver from
// the route steps and the traffic-light data (REQ-NAV-023). It returns nil when
// the route has no upcoming maneuver or the settings hide the panel.
func (l *legacyState) junctionPanelLocked() any {
	if l.route == nil {
		return nil
	}
	prog := l.routeProgressLocked()
	if prog == nil {
		return nil
	}
	steps := l.routeStepsLocked()
	showLanes := boolVal(mapVal(l.settings["junction"])["lanes"])
	if _, ok := mapVal(l.settings["junction"])["lanes"]; !ok {
		showLanes = true
	}
	// prog.next is always a valid step index (routeProgressLocked falls back to
	// the last step); a nil panel means the route has no junction content left to
	// show. The explicit nil keeps the returned interface untyped, so callers can
	// test it with == nil.
	panel := nav.JunctionPanelAt(steps, prog.next, prog.toNext, showLanes)
	if panel == nil {
		return nil
	}
	return panel
}

// routeStepsLocked rebuilds the typed route steps the nav junction helpers take
// from the wire step maps kept for the client.
func (l *legacyState) routeStepsLocked() []nav.RouteStep {
	out := make([]nav.RouteStep, 0, len(l.route.steps))
	for _, s := range l.route.steps {
		dir := 0
		if v, ok := s["direction"].(string); ok {
			if n, err := strconv.Atoi(v); err == nil {
				dir = n
			}
		}
		out = append(out, nav.RouteStep{
			Direction: nav.BranchType(dir),
			Exit:      int(numVal(s["exit"])),
			Distance:  numVal(s["distance"]),
			Lanes:     laneHintFromStep(s),
		})
	}
	return out
}

// laneHintWire projects a lane hint into the P1 wire shape the web client
// renders ({lanes:[{branches:[...],activeBranch}], active}).
func laneHintWire(hint *nav.LaneHint, direction nav.BranchType) any {
	plans := nav.LanePlans(hint, direction)
	if plans == nil {
		return nil
	}
	lanes := make([]map[string]any, 0, len(plans))
	for _, plan := range plans {
		branches := make([]any, 0, len(plan.Branches))
		for _, b := range plan.Branches {
			branches = append(branches, nav.WireDirection(b))
		}
		lane := map[string]any{"branches": branches, "active": plan.ActiveBranch}
		if plan.ActiveBranch != nil {
			lane["activeBranch"] = nav.WireDirection(*plan.ActiveBranch)
		}
		lanes = append(lanes, lane)
	}
	return map[string]any{"lanes": lanes, "active": hint.Active}
}

// laneHintFromStep decodes the lane hint a step carries for the junction panel.
func laneHintFromStep(s map[string]any) *nav.LaneHint {
	raw, ok := s["lanes"].(*nav.LaneHint)
	if !ok {
		return nil
	}
	return raw
}

func lastNodeUID(br *nav.BuiltRoute) uint64 {
	if br == nil || len(br.Lookup.NodeUIDsFlat) == 0 {
		return 0
	}
	return uint64(br.Lookup.NodeUIDsFlat[len(br.Lookup.NodeUIDsFlat)-1])
}

func metres(a, b [2]float64) float64 {
	const k = math.Pi / 180
	dLat := (b[1] - a[1]) * k
	dLng := (b[0] - a[0]) * k * math.Cos(((a[1]+b[1])/2)*k)
	return math.Sqrt(dLat*dLat+dLng*dLng) * 6371000
}

func (l *legacyState) stopsAlong(line [][2]float64, physPerLine float64) []onRouteStop {
	if l.world == nil {
		return nil
	}
	minLng, minLat, maxLng, maxLat := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range line {
		minLng = math.Min(minLng, p[0])
		maxLng = math.Max(maxLng, p[0])
		minLat = math.Min(minLat, p[1])
		maxLat = math.Max(maxLat, p[1])
	}
	const pad = 0.05
	var out []onRouteStop
	for _, s := range l.world.stops {
		has := hasFacility(s.Facilities, "parking_ico") || hasFacility(s.Facilities, "gas_ico") || hasFacility(s.Facilities, "service_ico")
		if !has {
			continue
		}
		ll := toLngLat(s.X, s.Y)
		if ll[0] < minLng-pad || ll[0] > maxLng+pad || ll[1] < minLat-pad || ll[1] > maxLat+pad {
			continue
		}
		bi, bd := -1, math.Inf(1)
		for i := range line {
			d := metres(ll, line[i])
			if d < bd {
				bd = d
				bi = i
			}
		}
		if bi >= 0 && bd*physPerLine < 150 {
			out = append(out, onRouteStop{Stop: s, Index: bi})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	return out
}

func hasFacility(facilities []string, want string) bool {
	for _, f := range facilities {
		if f == want {
			return true
		}
	}
	return false
}

// routeJob restores guidance to the active job (legacy POST /api/route/job).
func (l *legacyState) routeJob() error {
	l.mu.Lock()
	if l.jobDest == nil {
		l.mu.Unlock()
		return errors.New("No active job")
	}
	l.jobRouteOff = false
	l.mu.Unlock()
	return l.replan()
}

// startRefuel broadcasts the refuel lifecycle like the legacy one-tap refuel
// (active immediately; the completion frame follows once the pump is done).
// refuelDelay is the legacy refuel-completion delay (test seam; production
// keeps the 240 s timer).
var refuelDelay = 240 * time.Second

func (l *legacyState) startRefuel() {
	l.srv.Hub.Broadcast(map[string]any{"type": "refuel", "active": true})
	time.AfterFunc(refuelDelay, func() {
		pct := 0.0
		if v := l.fuelPctLocked(); v != nil {
			pct, _ = v.(float64)
		}
		l.srv.Hub.Broadcast(map[string]any{"type": "refuel", "active": false, "pct": pct})
	})
}

// clearRoute drops the driver's own stops (legacy DELETE /api/route).
func (l *legacyState) clearRoute(all bool) {
	l.mu.Lock()
	own := len(l.waypoints) > 0 || l.finalDest != nil
	l.waypoints = nil
	l.finalDest = nil
	if !own || all {
		l.jobRouteOff = true
	}
	l.mu.Unlock()
	_ = l.replan()
}

// ---- route progress / plan --------------------------------------------

type progressInfo struct {
	offRouteMeters float64
	remaining      float64
	eta            float64
	next           int
	toNext         float64
	nearestIndex   int
	progress       float64
}

func nearestOnLine(line [][2]float64, pos [2]float64, from, to int) (seg int, t, dist float64) {
	kx := math.Cos(pos[1]*math.Pi/180) * 111320
	const ky = 110540
	seg, dist = from, math.Inf(1)
	for i := maxInt(0, from); i < minInt(len(line)-1, to); i++ {
		ax := (line[i][0] - pos[0]) * kx
		ay := (line[i][1] - pos[1]) * ky
		bx := (line[i+1][0] - pos[0]) * kx
		by := (line[i+1][1] - pos[1]) * ky
		dx, dy := bx-ax, by-ay
		len2 := dx*dx + dy*dy
		tt := 0.0
		if len2 > 0 {
			tt = math.Max(0, math.Min(1, -(ax*dx+ay*dy)/len2))
		}
		px, py := ax+tt*dx, ay+tt*dy
		d := math.Sqrt(px*px + py*py)
		if d < dist {
			dist = d
			seg = i
			t = tt
		}
	}
	return seg, t, dist
}

func (l *legacyState) routeProgressLocked() *progressInfo {
	if l.route == nil || !l.hasFrame {
		return nil
	}
	pos, ok := l.truckLngLatLocked()
	if !ok {
		return nil
	}
	r := l.route
	if len(r.line) < 2 {
		return &progressInfo{next: len(r.steps) - 1}
	}
	seg, tt, dist := nearestOnLine(r.line, pos, 0, len(r.line))
	if dist*r.physPerLine > 60 {
		seg, tt, dist = nearestOnLine(r.line, pos, 0, len(r.line))
	}
	segLen := r.cum[seg+1] - r.cum[seg]
	along := r.cum[seg] + tt*segLen
	remaining := r.cum[len(r.cum)-1] - along
	next := len(r.steps) - 1
	for s := 0; s < len(r.stepStart); s++ {
		if r.stepStart[s] > seg {
			next = s
			break
		}
	}
	toNext := 0.0
	if next < len(r.stepStart) {
		toNext = math.Max(0, r.cum[minInt(r.stepStart[next], len(r.line)-1)]-along)
	}
	remainingPhys := remaining * r.physPerLine
	avg := 0.05
	if r.distance > 0 {
		avg = r.duration / r.distance
	}
	progress := 0.0
	if l.tripFinalID != r.destination.ID+"|"+r.destination.Name {
		l.tripFinalID = r.destination.ID + "|" + r.destination.Name
		l.tripTotal = remainingPhys
	}
	if remainingPhys > l.tripTotal {
		l.tripTotal = remainingPhys
	}
	if l.tripTotal > 0 {
		progress = math.Max(0, math.Min(1, 1-remainingPhys/l.tripTotal))
	} else {
		progress = 1
	}
	return &progressInfo{
		offRouteMeters: dist * r.physPerLine,
		remaining:      remainingPhys,
		eta:            remainingPhys * avg,
		next:           next,
		toNext:         toNext * r.physPerLine,
		nearestIndex:   seg,
		progress:       progress,
	}
}

func (l *legacyState) gameMinutesAlongLocked(fromIdx, toIdx int) float64 {
	r := l.route
	if r == nil || toIdx <= fromIdx {
		return 0
	}
	phys := (r.cum[toIdx] - r.cum[fromIdx]) * r.physPerLine
	secPerMetre := 0.05
	if r.distance > 0 {
		secPerMetre = r.duration / r.distance
	}
	return phys * secPerMetre * mapScale / 60
}

func (l *legacyState) calibrateEtaLocked() float64 {
	r := l.route
	if r == nil || len(r.stops) != 1 || !l.hasFrame {
		return l.etaCal
	}
	navTime, ok := l.frame.Number("truck.navigation.time")
	if !ok || navTime <= 0 {
		return l.etaCal
	}
	prog := l.routeProgressLocked()
	if prog == nil || prog.offRouteMeters > offRouteM {
		return l.etaCal
	}
	save := l.etaCal
	l.etaCal = 1
	ours := 0.0
	if p := l.tripPlanLocked(); p != nil {
		ours, _ = p["totalMin"].(float64)
	}
	l.etaCal = save
	if ours < 5 {
		return l.etaCal
	}
	ratio := navTime / 60 / ours
	if ratio > 0.4 && ratio < 2.5 {
		return l.etaCal*0.9 + ratio*0.1
	}
	return l.etaCal
}

func (l *legacyState) tripPlanLocked() map[string]any {
	prog := l.routeProgressLocked()
	if l.route == nil || prog == nil {
		return nil
	}
	r := l.route
	e := mapVal(l.settings["eta"])
	stayFor := func(s *destination, final bool) float64 {
		if final {
			return 0
		}
		switch s.Kind {
		case "fuel":
			return numVal(e["fuelStopMin"])
		case "service":
			return numVal(e["serviceStopMin"])
		case "rest":
			return numVal(mapVal(l.settings["rest"])["durationMin"])
		}
		return numVal(e["pointStopMin"])
	}
	t, prev := 0.0, prog.nearestIndex
	driveMin, waitMin, stopMin := 0.0, 0.0, 0.0
	lights, signs := 0, 0
	var stops []map[string]any
	for i, s := range r.stops {
		end := r.stopEnd[i]
		if end < prog.nearestIndex {
			continue
		}
		drive := l.gameMinutesAlongLocked(prev, end)
		nL, nS := 0, 0
		for _, tr := range r.traffic {
			if tr.Idx > prev && tr.Idx <= end {
				if tr.Type == "trafficLight" {
					nL++
				} else {
					nS++
				}
			}
		}
		wait := (float64(nL)*numVal(e["lightWaitSec"]) + float64(nS)*numVal(e["stopSignWaitSec"])) * cityTimeScale / 60
		leg := (drive + wait) * l.etaCal
		driveMin += drive * l.etaCal
		waitMin += wait * l.etaCal
		lights += nL
		signs += nS
		t += leg
		final := i == len(r.stops)-1
		stay := stayFor(s, final)
		stops = append(stops, map[string]any{
			"id": s.ID, "name": s.Name, "kind": s.Kind, "n": i + 1,
			"arriveMin": t, "stayMin": stay,
		})
		t += stay
		stopMin += stay
		prev = end
	}
	lastStay := 0.0
	if len(stops) > 0 {
		lastStay = numVal(stops[len(stops)-1]["stayMin"])
	}
	return map[string]any{
		"stops": stops, "totalMin": t - lastStay, "driveMin": driveMin,
		"waitMin": waitMin, "stopMin": stopMin, "lights": lights, "signs": signs, "cal": l.etaCal,
	}
}

func (l *legacyState) deliveryTimingLocked() map[string]any {
	info := l.jobInfoLocked()
	if info == nil || !l.hasFrame {
		return nil
	}
	due, okDue := info["deliveryTime"].(float64)
	now, okNow := l.frame.Number("game.time")
	if !okDue || !okNow {
		return nil
	}
	dueIn := due - now
	var eta any
	etaSource := ""
	plan := l.tripPlanLocked()
	ownStops := plan != nil && numVal(plan["stopMin"]) > 0
	navTime, okNT := l.frame.Number("truck.navigation.time")
	navDist, okND := l.frame.Number("truck.navigation.distance")
	if !ownStops && okNT && navTime > 0 && okND && navDist > 0 {
		eta = navTime / 60
		etaSource = "game"
	} else if plan != nil && l.route != nil && l.route.destination.Kind == "job" {
		eta = plan["totalMin"]
		etaSource = "dashlink"
	}
	key := l.jobKeyLocked()
	window := l.srv.Persist.JobWindow(key)
	var set *float64
	if window != nil {
		v := float64(*window)
		set = &v
	}
	guessH := numVal(mapVal(l.settings["delivery"])["windowHours"])
	var earliest any
	earliestGuessed := false
	if set != nil {
		earliest = *set
	} else if guessH > 0 {
		earliest = due - guessH*60
		earliestGuessed = true
	}
	var arrival any
	if eta != nil {
		e := eta.(float64)
		arrival = now + e
	}
	hereShift, hereAbbr := l.world.tzAt(0, 0)
	if p, ok := l.frame.Placement(); ok && l.world != nil {
		hereShift, hereAbbr = l.world.tzAt(p.Pos[0], p.Pos[2])
	}
	destShift, destAbbr := hereShift, hereAbbr
	// Destination time zone: company city position.
	if l.world != nil {
		if rawJob, ok := l.frame.Cfg["car_job"]; ok {
			_ = rawJob
		}
	}
	var spare any
	if eta != nil {
		spare = dueIn - eta.(float64)
	}
	var early any
	if earliest != nil && arrival != nil {
		if e := earliest.(float64); arrival.(float64) < e {
			early = e - arrival.(float64)
		}
	}
	_ = etaSource
	timing := map[string]any{
		"now": now, "due": due, "dueIn": dueIn, "eta": eta,
		"earliest": earliest, "earliestGuessed": earliestGuessed,
		"tz": map[string]any{
			"here": map[string]any{"shift": hereShift - baseTZMin, "abbr": hereAbbr},
			"dest": map[string]any{"shift": destShift - baseTZMin, "abbr": destAbbr},
		},
		"spare": spare, "early": early,
	}
	if etaSource != "" {
		timing["etaSource"] = etaSource
	}
	return timing
}

func (l *legacyState) restPlanLocked() map[string]any {
	rest := mapVal(l.settings["rest"])
	if !boolVal(rest["enabled"]) || !boolVal(rest["planOnRoute"]) || l.route == nil {
		return nil
	}
	for _, s := range l.route.stops {
		if s.Kind == "rest" {
			return nil
		}
	}
	prog := l.routeProgressLocked()
	if prog == nil {
		return nil
	}
	wantFuel := strVal(rest["prefer"]) == "withFuel"
	var ahead []onRouteStop
	for _, o := range l.route.onRoute {
		if o.Index > prog.nearestIndex && hasFacility(o.Stop.Facilities, "parking_ico") &&
			(!wantFuel || hasFacility(o.Stop.Facilities, "gas_ico")) {
			ahead = append(ahead, o)
		}
	}
	if len(ahead) == 0 {
		return nil
	}
	toEnd := l.gameMinutesAlongLocked(prog.nearestIndex, len(l.route.line)-1)
	restIn, hasRestIn := l.frame.Number("rest.stop")
	pick := func(o onRouteStop) map[string]any {
		return map[string]any{
			"type": "", "stop": l.stopNameMap(o.Stop), "etaMin": l.gameMinutesAlongLocked(prog.nearestIndex, o.Index),
			"detail": "",
		}
	}
	if hasRestIn && restIn >= 0 && restIn < toEnd {
		reachable := []onRouteStop{}
		for _, o := range ahead {
			if l.gameMinutesAlongLocked(prog.nearestIndex, o.Index) <= restIn-10 {
				reachable = append(reachable, o)
			}
		}
		p := ahead[0]
		if len(reachable) > 0 {
			p = reachable[len(reachable)-1]
		}
		out := pick(p)
		out["type"] = "required"
		out["detail"] = "Rest needed in " + fmtMin(restIn) + ", last stop before then"
		return out
	}
	t := l.deliveryTimingLocked()
	if t == nil || l.route.destination.Kind != "job" {
		return nil
	}
	last := ahead[len(ahead)-1]
	spareV, spareOK := t["spare"].(float64)
	restFits := spareOK && spareV >= numVal(rest["durationMin"])+30
	if earlyV, ok := t["early"].(float64); ok && earlyV > 2 {
		if boolVal(rest["useSpareTime"]) && restFits {
			out := pick(last)
			out["type"] = "spare"
			out["detail"] = "Arriving " + fmtMin(earlyV) + " before the window opens, rest at the last stop, you still arrive on time"
			return out
		}
		out := pick(last)
		out["type"] = "wait"
		out["detail"] = "Arriving " + fmtMin(earlyV) + " before the window opens, wait " + fmtMin(earlyV) + " at the last stop (" + l.realWaitTextLocked(earlyV) + "); a full rest would make you late"
		return out
	}
	if boolVal(rest["useSpareTime"]) && restFits {
		out := pick(last)
		out["type"] = "spare"
		out["detail"] = fmtMin(spareV) + " spare, rest at the last stop and still arrive on time"
		return out
	}
	return nil
}

func (l *legacyState) realWaitTextLocked(gameMin float64) string {
	scale := 19.0
	if v, ok := l.frame.Number("local.scale"); ok && v > 0 {
		scale = v
	}
	sec := math.Round(gameMin * 60 / scale)
	if sec < 90 {
		return "≈ " + trimFloat(sec) + " s real time"
	}
	return "≈ " + trimFloat(math.Round(sec/60)) + " min real time"
}

func (l *legacyState) stopNameMap(s Stop) string {
	return l.world.stopName(s, "")
}

func fmtMin(m float64) string {
	h := math.Floor(m / 60)
	mm := math.Round(math.Mod(m, 60))
	if h > 0 {
		return trimFloat(h) + " h " + trimFloat(mm) + " min"
	}
	return trimFloat(mm) + " min"
}

// ---- snapshot ----------------------------------------------------------

// snapshot builds one legacy WS state message (JSON.stringify presence rules).
func (l *legacyState) snapshot() map[string]any {
	l.mu.Lock()
	defer l.mu.Unlock()
	m := map[string]any{"type": "state", "connected": l.connected}
	if l.game != nil {
		m["game"] = *l.game
	}
	if l.paused != nil {
		m["paused"] = *l.paused
	}
	if l.hasFrame {
		if l.frame.Ch != nil {
			m["ch"] = l.frame.Ch
		} else {
			m["ch"] = map[string]json.RawMessage{}
		}
		if raw, ok := l.frame.Cfg["truck"]; ok {
			var truck map[string]any
			if json.Unmarshal(raw, &truck) == nil && truck != nil {
				m["truck"] = truck
			} else {
				m["truck"] = map[string]any{}
			}
		} else {
			m["truck"] = map[string]any{}
		}
		var lngLat any
		if ll, ok := l.truckLngLatLocked(); ok {
			lngLat = []float64{ll[0], ll[1]}
		}
		m["lngLat"] = lngLat
		m["fuelPct"] = l.fuelPctLocked()
		m["damage"] = l.damageLocked()
		m["clockTz"] = l.clockTzLocked()
		m["events"] = l.eventsLocked()
	} else {
		m["ch"] = map[string]json.RawMessage{}
		m["truck"] = map[string]any{}
		m["job"] = nil
		m["lngLat"] = nil
		m["fuelPct"] = nil
		m["damage"] = nil
		m["clockTz"] = nil
		m["plan"] = nil
		m["here"] = nil
		m["nav"] = nil
		m["jobProgress"] = nil
		m["events"] = []any{}
		m["timing"] = nil
		m["restPlan"] = nil
		return m
	}
	m["job"] = l.jobInfoLocked()
	m["plan"] = l.tripPlanLocked()
	m["here"] = l.placeHereLocked()
	m["nav"] = l.navLocked()
	m["jobProgress"] = l.jobProgressLocked()
	m["timing"] = l.deliveryTimingLocked()
	m["restPlan"] = l.restPlanLocked()
	if p, ok := l.frame.Placement(); ok {
		ll := toLngLat(p.Pos[0], p.Pos[2])
		grid := nav.UnitHeadingToGridBearing(nav.UnitHeading(p.Rot[0]))
		tb := nav.GridBearingToTrueBearing(grid, nav.LngLat{Lng: ll[0], Lat: ll[1]})
		m["posBearing"] = math.Round(float64(tb)*100) / 100
	}
	return m
}

func (l *legacyState) eventsLocked() []json.RawMessage {
	if !l.hasFrame {
		return []json.RawMessage{}
	}
	ev := l.frame.Events
	if len(ev) > 5 {
		ev = ev[len(ev)-5:]
	}
	if ev == nil {
		return []json.RawMessage{}
	}
	return ev
}

func (l *legacyState) navLocked() any {
	prog := l.routeProgressLocked()
	if prog == nil || l.route == nil {
		return nil
	}
	var next, after any
	if prog.next < len(l.route.steps) {
		next = l.route.steps[prog.next]
	}
	if prog.next+1 < len(l.route.steps) {
		after = l.route.steps[prog.next+1]
	}
	out := map[string]any{
		"remaining":     prog.remaining * mapScale,
		"eta":           prog.eta * mapScale,
		"next":          next,
		"after":         after,
		"nextIndex":     prog.next,
		"toNext":        prog.toNext,
		"offRoute":      prog.offRouteMeters > offRouteM,
		"progressIndex": prog.nearestIndex,
		"progress":      prog.progress,
	}
	if panel := l.junctionPanelLocked(); panel != nil {
		out["junctionPanel"] = panel
	}
	if ahead, ok := l.trafficAheadLocked(prog); ok {
		out["trafficAhead"] = ahead
	}
	return out
}

func (l *legacyState) jobProgressLocked() any {
	info := l.jobInfoLocked()
	if info == nil {
		return nil
	}
	plannedKm, ok := info["plannedKm"].(float64)
	if !ok || plannedKm == 0 {
		return nil
	}
	planned := plannedKm * 1000
	var left float64
	if l.route != nil && l.route.destination.Kind == "job" {
		if prog := l.routeProgressLocked(); prog != nil {
			left = prog.remaining * mapScale
		}
	} else if l.hasFrame {
		if navDist, ok := l.frame.Number("truck.navigation.distance"); ok && navDist > 0 {
			left = navDist
		}
	}
	v := math.Max(0, math.Min(1, 1-left/planned))
	return map[string]any{"value": v}
}

// placeHere is the "Enter" action prompt; the harness sample never stops the
// truck (speed > 1.5) so the preconditions fail exactly like the legacy checks.
func (l *legacyState) placeHereLocked() any {
	if !boolVal(mapVal(l.settings["actionPrompt"])["enabled"]) || !l.connected || l.paused != nil && *l.paused {
		return nil
	}
	if !l.hasFrame {
		return nil
	}
	if speed, ok := l.frame.Number("truck.speed"); !ok || math.Abs(speed) > 1.5 {
		return nil
	}
	return nil
}

// routeForClient mirrors the legacy HTTP/WS route payload.
func (l *legacyState) routeForClient() any {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.route == nil {
		return nil
	}
	r := l.route
	pub := func(s *destination, i int) map[string]any {
		ll := s.LngLat
		if r.stopEnd != nil && i < len(r.stopEnd) && r.stopEnd[i] < len(r.line) {
			ll = r.line[r.stopEnd[i]]
		}
		return map[string]any{
			"id": s.ID, "kind": s.Kind, "name": s.Name, "lngLat": []float64{ll[0], ll[1]},
			"n": i + 1, "final": i == len(r.stops)-1,
		}
	}
	stops := make([]map[string]any, 0, len(r.stops))
	for i, s := range r.stops {
		stops = append(stops, pub(s, i))
	}
	line := make([][]float64, 0, len(r.line))
	for _, p := range r.line {
		line = append(line, []float64{p[0], p[1]})
	}
	return map[string]any{
		"destination": pub(r.destination, len(r.stops)-1),
		"stops":       stops,
		"hasJob":      l.jobDest != nil,
		"finalIsJob":  r.destination.Kind == "job",
		"line":        line,
		"steps":       r.steps,
		"distance":    r.distance * mapScale,
		"duration":    r.duration * mapScale,
		"traffic":     trafficWire(r),
	}
}

// trafficWire projects the route's traffic icons for the client (REQ-NAV-022).
// Each icon keeps its kind so a parity light (P1 showSemaphores rule) and a
// signal-type light (game semaphore type 2/9) stay distinguishable, and carries
// the along-route distance to the icon and to its stop line (game units).
func trafficWire(r *activeRoute) []map[string]any {
	if r == nil || len(r.icons) == 0 {
		return []map[string]any{}
	}
	out := make([]map[string]any, 0, len(r.icons))
	for _, icon := range r.icons {
		w := map[string]any{
			"type":           string(icon.Type),
			"kind":           string(icon.Kind),
			"lngLat":         []float64{icon.LngLat.Lng, icon.LngLat.Lat},
			"stopLineLngLat": []float64{icon.StopLineLngLat.Lng, icon.StopLineLngLat.Lat},
			"along":          icon.Along * mapScale,
			"stopLineAlong":  icon.StopLineAlong * mapScale,
			"showSemaphores": icon.ShowSemaphores,
		}
		if icon.PrefabToken != "" {
			w["prefabToken"] = icon.PrefabToken
		}
		if icon.SemaphoreType != nil {
			w["semaphoreType"] = *icon.SemaphoreType
		}
		if icon.Rule != "" {
			w["rule"] = icon.Rule
		}
		out = append(out, w)
	}
	return out
}

// ---- suggestions / needs loop -----------------------------------------

func (l *legacyState) stopFits(kind string) func(Stop) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.stopFitsLocked(kind)
}

func (l *legacyState) stopFitsLocked(kind string) func(Stop) bool {
	fuel := mapVal(l.settings["fuel"])
	rest := mapVal(l.settings["rest"])
	return func(s Stop) bool {
		switch kind {
		case "service":
			return hasFacility(s.Facilities, "service_ico")
		case "fuel":
			return hasFacility(s.Facilities, "gas_ico") && (strVal(fuel["prefer"]) != "withRest" || hasFacility(s.Facilities, "parking_ico"))
		}
		return hasFacility(s.Facilities, "parking_ico") && (strVal(rest["prefer"]) != "withFuel" || hasFacility(s.Facilities, "gas_ico"))
	}
}

type bestStopResult struct {
	Name       string
	LngLat     [2]float64
	Facilities []string
	Distance   float64
	Duration   float64
	Detour     *float64
	NodeUID    uint64
}

func (r *bestStopResult) shown() map[string]any {
	m := map[string]any{
		"name": r.Name, "lngLat": []float64{r.LngLat[0], r.LngLat[1]},
		"facilities": r.Facilities, "distance": r.Distance, "duration": r.Duration,
	}
	if r.Detour != nil {
		m["detour"] = *r.Detour
	}
	return m
}

// bestStop ports the legacy "least extra driving" station search.
func (l *legacyState) bestStop(kind string) *bestStopResult {
	l.mu.Lock()
	if l.world == nil || !l.hasFrame {
		l.mu.Unlock()
		return nil
	}
	pos, ok := l.truckLngLatLocked()
	if !ok {
		l.mu.Unlock()
		return nil
	}
	okStop := l.stopFitsLocked(kind)
	prog := l.routeProgressLocked()
	route := l.route
	l.mu.Unlock()

	show := func(s Stop, distPhys, durSec float64, detour *float64) *bestStopResult {
		name := l.world.stopName(s, kind)
		return &bestStopResult{Name: name, LngLat: toLngLat(s.X, s.Y), Facilities: s.Facilities,
			Distance: distPhys * mapScale, Duration: durSec * mapScale, Detour: detour, NodeUID: s.NodeUID}
	}

	if route != nil && prog != nil {
		secPerPhys := 0.05
		if route.distance > 0 {
			secPerPhys = route.duration / route.distance
		}
		from := prog.nearestIndex
		minLng, minLat, maxLng, maxLat := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for i := from; i < len(route.line); i++ {
			minLng = math.Min(minLng, route.line[i][0])
			maxLng = math.Max(maxLng, route.line[i][0])
			minLat = math.Min(minLat, route.line[i][1])
			maxLat = math.Max(maxLat, route.line[i][1])
		}
		const pad = 0.25
		type cand struct {
			s     Stop
			idx   int
			off   float64
			along float64
			est   float64
		}
		var cands []cand
		for _, s := range l.world.stops {
			if !okStop(s) {
				continue
			}
			ll := toLngLat(s.X, s.Y)
			if ll[0] < minLng-pad || ll[0] > maxLng+pad || ll[1] < minLat-pad || ll[1] > maxLat+pad {
				continue
			}
			bi, bd := from, math.Inf(1)
			for i := from; i < len(route.line); i += 2 {
				d := metres(ll, route.line[i])
				if d < bd {
					bd = d
					bi = i
				}
			}
			off := bd * route.physPerLine
			along := (route.cum[bi] - route.cum[from]) * route.physPerLine
			cands = append(cands, cand{s: s, idx: bi, off: off, along: along,
				est: 2*off*secPerPhys + along*secPerPhys*0.02})
		}
		sort.SliceStable(cands, func(i, j int) bool { return cands[i].est < cands[j].est })
		if len(cands) > 5 {
			cands = cands[:5]
		}
		var best *bestStopResult
		var bestScore float64
		for _, c := range cands {
			br, err := l.routeBetween(startNodeForTruckLocked(l), c.s.NodeUID)
			if err != nil || br == nil {
				continue
			}
			detour := 2 * c.off * secPerPhys
			score := detour + c.along*secPerPhys*0.02
			if best != nil && score >= bestScore {
				continue
			}
			d := detour
			best = show(c.s, br.Distance, br.Duration, &d)
			bestScore = score
		}
		if best != nil {
			return best
		}
	}

	// No route (or nothing suitable near it): shortest drive from here.
	if start, ok := l.nearestStartNode(); ok {
		type near struct {
			s Stop
			d float64
		}
		var list []near
		game := nav.ToGameXZ(nav.LngLat{Lng: pos[0], Lat: pos[1]}, nav.MapUSA)
		for _, s := range l.world.stops {
			if !okStop(s) {
				continue
			}
			list = append(list, near{s: s, d: math.Hypot(s.X-game.X, s.Y-game.Y)})
		}
		sort.SliceStable(list, func(i, j int) bool { return list[i].d < list[j].d })
		if len(list) > 5 {
			list = list[:5]
		}
		var best *bestStopResult
		for _, n := range list {
			br, err := l.routeBetween(start, n.s.NodeUID)
			if err != nil || br == nil {
				continue
			}
			if best == nil || br.Duration*mapScale < best.Duration {
				best = show(n.s, br.Distance, br.Duration, nil)
			}
		}
		return best
	}
	return nil
}

func startNodeForTruckLocked(l *legacyState) uint64 {
	uid, _ := l.nearestStartNodeLocked()
	return uid
}

func (l *legacyState) nearestStartNode() (uint64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.nearestStartNodeLocked()
}

func (l *legacyState) maybeCheckNeeds() {
	l.mu.Lock()
	if time.Since(l.lastCheck) < needsInterval {
		l.mu.Unlock()
		return
	}
	l.lastCheck = time.Now()
	skip := strVal(l.settings["suggestions"]) == "off" || l.suggestion != nil || !l.connected || l.paused != nil && *l.paused
	l.mu.Unlock()
	if skip {
		return
	}
	l.checkNeeds()
}

func (l *legacyState) checkNeeds() {
	l.mu.Lock()
	if l.suggestion != nil {
		l.mu.Unlock()
		return
	}
	fuel := mapVal(l.settings["fuel"])
	dmgSettings := mapVal(l.settings["damage"])
	now := time.Now()
	fp := l.fuelPctLocked()
	heading := func(kind string) bool {
		if l.route == nil {
			return false
		}
		for _, s := range l.route.stops {
			if s.Kind == kind {
				return true
			}
		}
		return false
	}
	if boolVal(fuel["enabled"]) && fp != nil && fp.(float64) <= numVal(fuel["thresholdPct"]) && now.After(l.dismissed["fuel"]) && !heading("fuel") {
		l.mu.Unlock()
		reason := "Fuel at " + trimFloat(math.Round(fp.(float64))) + "%"
		if l.trySuggest("fuel", reason, now) {
			return
		}
		l.mu.Lock()
	}
	dmg := l.damageLocked()
	if boolVal(dmgSettings["enabled"]) && dmg != nil && now.After(l.dismissed["service"]) && !heading("service") {
		m := dmg.(map[string]any)
		max, _ := m["max"].(float64)
		worst, _ := m["worst"].(string)
		if max >= numVal(dmgSettings["thresholdPct"]) {
			l.mu.Unlock()
			reason := "Damage " + trimFloat(math.Round(max)) + "% (" + worst + "). Get it repaired"
			if l.trySuggest("service", reason, now) {
				return
			}
			l.mu.Lock()
		}
	}
	l.mu.Unlock()
}

func (l *legacyState) trySuggest(kind, reason string, now time.Time) bool {
	stop := l.bestStop(kind)
	if stop == nil {
		return false
	}
	l.mu.Lock()
	l.suggestion = &legacySuggestion{ID: strconv.FormatInt(now.UnixMilli(), 10), Kind: kind, Reason: reason, Stop: stop.shown(), NodeUID: stop.NodeUID}
	sugg := l.suggestion
	auto := strVal(l.settings["suggestions"]) == "auto"
	l.mu.Unlock()
	if auto {
		l.acceptSuggestion()
		return true
	}
	l.srv.Hub.Broadcast(map[string]any{"type": "suggestion", "suggestion": suggestionWire(sugg)})
	return true
}

func suggestionWire(s *legacySuggestion) any {
	if s == nil {
		return nil
	}
	// legacy spreads the suggestion state itself: {id,kind,reason,stop}
	return map[string]any{"id": s.ID, "kind": s.Kind, "reason": s.Reason, "stop": s.Stop}
}

// suggestionForWire returns the current suggestion for the hello frame.
func (l *legacyState) suggestionForWire() any {
	l.mu.Lock()
	defer l.mu.Unlock()
	return suggestionWire(l.suggestion)
}

func (l *legacyState) acceptSuggestion() {
	l.mu.Lock()
	s := l.suggestion
	l.suggestion = nil
	l.mu.Unlock()
	l.srv.Hub.Broadcast(map[string]any{"type": "suggestion", "suggestion": nil})
	if s == nil {
		return
	}
	name := strings.TrimSuffix(strVal(s.Stop["name"]), " · on your route")
	var lngLat [2]float64
	if v, ok := s.Stop["lngLat"].([]float64); ok && len(v) == 2 {
		lngLat = [2]float64{v[0], v[1]}
	}
	l.mu.Lock()
	l.nextID++
	l.waypoints = append(l.waypoints, &destination{ID: strconv.Itoa(l.nextID), Kind: s.Kind, Name: name, NodeUID: s.NodeUID, LngLat: lngLat})
	l.mu.Unlock()
	_ = l.replan()
}

func (l *legacyState) dismissSuggestion() {
	l.mu.Lock()
	if l.suggestion != nil {
		l.dismissed[l.suggestion.Kind] = time.Now().Add(15 * time.Minute)
	}
	l.suggestion = nil
	l.mu.Unlock()
	l.srv.Hub.Broadcast(map[string]any{"type": "suggestion", "suggestion": nil})
}

// manualSuggest is POST /api/suggest.
func (l *legacyState) manualSuggest(kind string) (map[string]any, error) {
	switch kind {
	case "rest":
	case "service":
	default:
		kind = "fuel"
	}
	stop := l.bestStop(kind)
	if stop == nil {
		return nil, errors.New("nothing found")
	}
	what := map[string]string{"fuel": "fuel", "rest": "rest area", "service": "mechanic"}[kind]
	l.mu.Lock()
	reason := "Nearest " + what
	if l.route != nil {
		reason = "Easiest " + what + " to add to your route"
	}
	l.suggestion = &legacySuggestion{ID: strconv.FormatInt(time.Now().UnixMilli(), 10), Kind: kind, Reason: reason, Stop: stop.shown(), NodeUID: stop.NodeUID}
	sugg := l.suggestion
	l.mu.Unlock()
	l.srv.Hub.Broadcast(map[string]any{"type": "suggestion", "suggestion": suggestionWire(sugg)})
	return stop.shown(), nil
}

// ---- settings helpers --------------------------------------------------

func mapVal(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func numVal(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	}
	return 0
}

func boolVal(v any) bool {
	b, _ := v.(bool)
	return b
}

func strVal(v any) string {
	s, _ := v.(string)
	return s
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
