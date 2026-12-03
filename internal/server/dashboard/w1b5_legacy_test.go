package dashboard

// P6-W1b-5 white-box coverage tests for legacy.go part 1: telemetry helpers,
// snapshot presence rules and job state (added tests only; task-206).

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/protocol"
)

const w1b5BasicFrame = `{"game":"ats","paused":false,"ch":{"truck.world.placement":{"pos":[0,0,0],"rot":[0.1,0,0]},"truck.speed":0,"game.time":1000,"truck.fuel.amount":50,"truck.wear.engine":0.1,"truck.wear.transmission":0.2,"job.cargo.damage":0.05,"local.scale":20,"truck.navigation.time":600,"truck.navigation.distance":5000,"rest.stop":30},"cfg":{"truck":{"fuel.capacity":100,"fuelCapacity":100},"job":{"destination.city.id":"city_a","destination.company.id":"co_a","delivery.time":2000,"cargo":"Cargo","income":100,"planned_distance.km":10,"source.company":"Src Co","source.city":"Src City"}}}`

func w1b5StateWithFrame(t *testing.T) (*Server, *legacyState) {
	t.Helper()
	s, l := w1b5Server(t)
	w1b5SetFrame(t, l, w1b5BasicFrame)
	l.connected = true
	l.game, l.paused = ptrString("ats"), ptrBool(false)
	return s, l
}

func ptrString(v string) *string { return &v }
func ptrBool(v bool) *bool       { return &v }

func TestW1b5LegacyTelemetryHelpers(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	if v, ok := l.channelNumber("truck.speed"); !ok || v != 0 {
		t.Fatalf("channelNumber = %v %v", v, ok)
	}
	if _, ok := l.channelNumber("nope"); ok {
		t.Fatal("channelNumber missing accepted")
	}
	if raw, ok := l.channelRaw("truck.speed"); !ok || string(raw) != "0" {
		t.Fatalf("channelRaw = %q %v", raw, ok)
	}
	if _, ok := l.channelRaw("nope"); ok {
		t.Fatal("channelRaw missing accepted")
	}
	if pct, ok := l.fuelPctLocked().(float64); !ok || pct != 50 {
		t.Fatalf("fuelPct = %v", l.fuelPctLocked())
	}
	// No capacity / no amount -> nil.
	l.frame.Cfg["truck"] = json.RawMessage(`{"fuelCapacity":0}`)
	if l.fuelPctLocked() != nil {
		t.Fatal("zero capacity fuelPct non-nil")
	}
	l.frame.Cfg["truck"] = json.RawMessage("{bad")
	if l.fuelPctLocked() != nil {
		t.Fatal("bad capacity fuelPct non-nil")
	}
	delete(l.frame.Cfg, "truck")
	delete(l.frame.Ch, "truck.fuel.amount")
	if l.fuelPctLocked() != nil {
		t.Fatal("missing fuel non-nil")
	}
	// No frame at all.
	l.hasFrame = false
	if l.fuelPctLocked() != nil || l.damageLocked() != nil || l.clockTzLocked() != nil {
		t.Fatal("no-frame telemetry non-nil")
	}
	l.hasFrame = true
	delete(l.frame.Ch, "truck.world.placement")
	if l.clockTzLocked() != nil {
		t.Fatal("no-placement clockTz non-nil")
	}
	l.world = nil
	if l.clockTzLocked() != nil {
		t.Fatal("nil-world clockTz non-nil")
	}
}

func TestW1b5DamageAndEvents(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	damage, ok := l.damageLocked().(map[string]any)
	if !ok {
		t.Fatalf("damage = %v", l.damageLocked())
	}
	parts := damage["parts"].(map[string]any)
	if parts["engine"] != 10.0 || parts["transmission"] != 20.0 {
		t.Fatalf("damage parts = %v", parts)
	}
	if damage["worst"] != "transmission" || damage["max"] != 20.0 {
		t.Fatalf("damage worst = %v %v", damage["worst"], damage["max"])
	}
	for _, ch := range []string{"truck.wear.engine", "truck.wear.transmission"} {
		delete(l.frame.Ch, ch)
	}
	if l.damageLocked() != nil {
		t.Fatal("empty damage non-nil")
	}
	// events: nil and >5 truncation.
	l.hasFrame = false
	if len(l.eventsLocked()) != 0 {
		t.Fatal("no-frame events")
	}
	l.hasFrame = true
	l.frame.Events = nil
	if len(l.eventsLocked()) != 0 {
		t.Fatal("nil events")
	}
	var evs []json.RawMessage
	for i := 0; i < 7; i++ {
		evs = append(evs, json.RawMessage(`{"n":1}`))
	}
	l.frame.Events = evs
	if got := l.eventsLocked(); len(got) != 5 {
		t.Fatalf("events truncation = %d", len(got))
	}
}

func TestW1b5SnapshotPresence(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	snap := l.snapshot()
	if snap["game"] != "ats" || snap["paused"] != false {
		t.Fatalf("snapshot game/paused = %v %v", snap["game"], snap["paused"])
	}
	if snap["job"] == nil || snap["truck"] == nil || snap["lngLat"] == nil {
		t.Fatalf("snapshot presence: %v", snap)
	}
	if _, ok := snap["posBearing"].(float64); !ok {
		t.Fatalf("posBearing = %v", snap["posBearing"])
	}
	// Nil Ch still yields an empty object.
	l.frame.Ch = nil
	if got, ok := l.snapshot()["ch"].(map[string]json.RawMessage); !ok || got == nil {
		t.Fatalf("nil ch snapshot = %v", l.snapshot()["ch"])
	}
	// Invalid truck cfg falls back to an empty object; missing truck too.
	l.frame.Cfg["truck"] = json.RawMessage("{bad")
	if got, ok := l.snapshot()["truck"].(map[string]any); !ok || len(got) != 0 {
		t.Fatalf("bad truck = %v", l.snapshot()["truck"])
	}
	delete(l.frame.Cfg, "truck")
	if got, ok := l.snapshot()["truck"].(map[string]any); !ok || len(got) != 0 {
		t.Fatalf("missing truck = %v", l.snapshot()["truck"])
	}
	// No frame: all legacy presences are explicit nulls/empty containers.
	l.hasFrame = false
	empty := l.snapshot()
	for _, key := range []string{"job", "plan", "here", "nav", "jobProgress", "timing", "restPlan", "lngLat", "fuelPct", "damage", "clockTz"} {
		if empty[key] != nil {
			t.Fatalf("no-frame snapshot %s = %v", key, empty[key])
		}
	}
	if ev, ok := empty["events"].([]any); !ok || len(ev) != 0 {
		t.Fatalf("no-frame events = %v", empty["events"])
	}
	// Game/paused pointers unset are omitted.
	l2 := &legacyState{}
	if _, ok := l2.snapshot()["game"]; ok {
		t.Fatal("game present without pointer")
	}
	if _, ok := l2.snapshot()["paused"]; ok {
		t.Fatal("paused present without pointer")
	}
}

func TestW1b5JobInfoAndChange(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	info := l.jobInfoLocked()
	if info == nil || info["cargo"] != "Cargo" || info["to"] != "Company A, Alpha" {
		t.Fatalf("job info = %v", info)
	}
	if info["cargoDamage"] != 5.0 || info["plannedKm"] != 10.0 {
		t.Fatalf("job numbers = %v", info)
	}
	if info["market"] != "" || info["special"] != nil {
		t.Fatalf("job extras = %v %v", info["market"], info["special"])
	}
	// car_job wins over job and cargo falls back to cargo.id.
	l.frame.Cfg["car_job"] = json.RawMessage(`{"destination.city.id":"city_b","cargo.id":"Cargo ID","delivery.time":3000}`)
	info = l.jobInfoLocked()
	if info == nil || info["cargo"] != "Cargo ID" || info["cityId"] != "city_b" {
		t.Fatalf("car_job info = %v", info)
	}
	// Missing world: ids used verbatim, cargo damage nil when channel missing.
	l.world = nil
	delete(l.frame.Ch, "job.cargo.damage")
	info = l.jobInfoLocked()
	if info == nil || info["to"] == "" || info["cargoDamage"] != nil {
		t.Fatalf("world-less info = %v", info)
	}
	// No job cfg at all.
	delete(l.frame.Cfg, "car_job")
	delete(l.frame.Cfg, "job")
	if l.jobInfoLocked() != nil {
		t.Fatal("empty job info non-nil")
	}
	// No frame.
	l.hasFrame = false
	if l.jobInfoLocked() != nil {
		t.Fatal("no-frame job info non-nil")
	}
}

func TestW1b5OnJobChange(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	l.mu.Lock()
	defer l.mu.Unlock()
	// First call builds the job destination from the matching company row.
	if changed := l.onJobChangeLocked(); !changed || l.jobDest == nil {
		t.Fatalf("job change = %v dest=%v", changed, l.jobDest)
	}
	if l.jobDest.Name != "Company A, Alpha" || l.jobDest.NodeUID != 1 {
		t.Fatalf("job dest = %+v", l.jobDest)
	}
	// Same key again -> no change.
	if changed := l.onJobChangeLocked(); changed {
		t.Fatal("same job reported changed")
	}
	// Unknown company/city -> dest cleared but still a change.
	l.frame.Cfg["job"] = json.RawMessage(`{"destination.city.id":"nope","destination.company.id":"nope","delivery.time":1}`)
	if changed := l.onJobChangeLocked(); !changed || l.jobDest != nil {
		t.Fatalf("unknown job change = %v dest=%v", changed, l.jobDest)
	}
	// No job -> dest cleared; lastJobKey reset path.
	l.lastJobKey = "stale"
	delete(l.frame.Cfg, "job")
	if changed := l.onJobChangeLocked(); !changed || l.jobDest != nil || l.lastJobKey != "" {
		t.Fatalf("job removal = %v dest=%v key=%q", changed, l.jobDest, l.lastJobKey)
	}
	// jobKey of a job without company/city is empty.
	if key := l.jobKeyLocked(); key != "" {
		t.Fatalf("empty job key = %q", key)
	}
}

func TestW1b5TruckAndPosMessage(t *testing.T) {
	s, l := w1b5StateWithFrame(t)
	l.mu.Lock()
	if ll, ok := l.truckLngLatLocked(); !ok || ll == ([2]float64{}) {
		t.Fatalf("truck lngLat = %v %v", ll, ok)
	}
	l.mu.Unlock()
	// No ws clients -> no pos message.
	if msg := l.posMessageLocked(); msg != nil {
		t.Fatalf("pos without clients = %v", msg)
	}
	// A fake connected client enables the pos broadcast once per position key.
	s.Hub.clients[&wsClient{conn: &memConn{}}] = struct{}{}
	first := l.posMessageLocked()
	if first == nil || first["type"] != "pos" {
		t.Fatalf("first pos = %v", first)
	}
	if second := l.posMessageLocked(); second != nil {
		t.Fatalf("duplicate pos = %v", second)
	}
	// No placement / no frame -> nil.
	delete(l.frame.Ch, "truck.world.placement")
	if l.posMessageLocked() != nil {
		t.Fatal("pos without placement")
	}
	l.hasFrame = false
	if l.posMessageLocked() != nil {
		t.Fatal("pos without frame")
	}
}

func TestW1b5RouteModeAndTimezone(t *testing.T) {
	_, l := w1b5StateWithFrame(t)
	l.settings["routeMode"] = "shortest"
	if got := l.routeModeLocked(); got != "shortest" {
		t.Fatalf("routeMode shortest = %v", got)
	}
	l.settings["routeMode"] = "smallRoads"
	if got := l.routeModeLocked(); got != "smallRoads" {
		t.Fatalf("routeMode smallRoads = %v", got)
	}
	l.settings["routeMode"] = "other"
	if got := l.routeModeLocked(); got != "fastest" {
		t.Fatalf("routeMode default = %v", got)
	}
	// clockTz uses the world lookup.
	if got := l.clockTzLocked().(map[string]any); got["abbr"] != "PT" {
		t.Fatalf("clockTz = %v", got)
	}
	// Calendar helpers.
	if got := fmtMin(125); got != "2 h 5 min" {
		t.Fatalf("fmtMin = %q", got)
	}
	if got := fmtMin(5.4); got != "5 min" {
		t.Fatalf("fmtMin short = %q", got)
	}
	if maxInt(2, 5) != 5 || minInt(2, 5) != 2 {
		t.Fatal("maxInt/minInt")
	}
	_ = l.stopNameMap(Stop{Facilities: []string{"gas_ico"}})
	if got := l.realWaitTextLocked(1); !strings.Contains(got, "s real time") {
		t.Fatalf("realWait short = %q", got)
	}
	if got := l.realWaitTextLocked(100); !strings.Contains(got, "min real time") {
		t.Fatalf("realWait long = %q", got)
	}
	l.frame.Ch["local.scale"] = json.RawMessage("10")
	if got := l.realWaitTextLocked(1); !strings.Contains(got, "≈ 6 s") {
		t.Fatalf("realWait scaled = %q", got)
	}
}

func TestW1b5HelperValues(t *testing.T) {
	if mapVal(nil) == nil || len(mapVal("x")) != 0 {
		t.Fatal("mapVal")
	}
	if numVal(3) != 3 || numVal(json.Number("1.5")) != 1.5 || numVal("x") != 0 {
		t.Fatal("numVal")
	}
	if boolVal("x") || !boolVal(true) {
		t.Fatal("boolVal")
	}
	if strVal(1) != "" {
		t.Fatal("strVal")
	}
	if got := trimFloat(1.5); got != "1.5" {
		t.Fatalf("trimFloat = %q", got)
	}
	_ = time.Second
	_ = math.Pi
	_ = protocol.Frame{}
}
