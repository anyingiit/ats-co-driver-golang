package dashboard

// P6-W1b-5 shared white-box fixtures for the added coverage tests (task-206).

import (
	"encoding/json"
	"testing"
	"time"

	"ats-co-driver/internal/nav"
	"ats-co-driver/internal/protocol"
	"ats-co-driver/internal/sys"
)

// fakeLAN drives the P6 sys.LANNetwork port in tests.
type fakeLAN struct {
	addrs []sys.InterfaceIPv4
	err   error
}

func (f fakeLAN) LocalIPv4s() ([]sys.InterfaceIPv4, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.addrs, nil
}

// w1b5World builds a tiny deterministic world: a 1 -> 2 -> 3 graph with one
// service stop per node, two cities and one company row.
func w1b5World() *world {
	w := emptyWorld()
	w.graph = nav.GraphData{
		1: {Forward: []nav.Neighbor{{NodeUID: 2, Distance: 100, Duration: 10, Direction: nav.Forward}}},
		2: {Forward: []nav.Neighbor{{NodeUID: 3, Distance: 100, Duration: 10, Direction: nav.Forward}},
			Backward: []nav.Neighbor{{NodeUID: 1, Distance: 100, Duration: 10, Direction: nav.Backward}}},
		3: {Backward: []nav.Neighbor{{NodeUID: 2, Distance: 100, Duration: 10, Direction: nav.Backward}}},
	}
	w.lut = nav.NodeLUT{
		1: {X: 0, Y: 0},
		2: {X: 100, Y: 0},
		3: {X: 200, Y: 0},
	}
	w.usableNodes = map[uint64]bool{1: true, 2: true, 3: true}
	w.stops = []Stop{
		{NodeUID: 1, Facilities: []string{"service_ico"}, X: 0, Y: 0},
		{NodeUID: 2, Facilities: []string{"gas_ico", "parking_ico"}, X: 100, Y: 0, Description: "Fuel + rest"},
		{NodeUID: 3, Facilities: []string{"parking_ico", "service_ico"}, X: 200, Y: 0},
	}
	w.searchCity["city_a"] = &searchCity{Token: "city_a", Name: "Alpha", State: "usa", X: 0, Y: 0}
	w.searchCity["city_b"] = &searchCity{Token: "city_b", Name: "Beta", State: "usa", X: 100, Y: 0}
	w.countries["usa"] = &countryInfo{Token: "usa", TimeZone: -420, TimeZoneName: "Pacific"}
	w.companyName["co_a"] = "Company A"
	w.companyRows = []companyRow{{Token: "co_a", CityToken: "city_a", NodeUID: 1, X: 0, Y: 0}}
	w.cities = []City{{Name: "Alpha", LngLat: [2]float64{1, 2}}}
	return w
}

// w1b5Server returns a dashboard Server whose world/legacy state use the small
// fixture world above (no file system/parser fixture needed).
func w1b5Server(t *testing.T) (*Server, *legacyState) {
	t.Helper()
	s := New(Config{Version: "w1b5", Home: t.TempDir()})
	s.world = w1b5World()
	s.legacy.world = s.world
	s.legacy.settings = protocol.DefaultSettings()
	return s, s.legacy
}

// w1b5Frame parses one plugin frame fixture.
func w1b5Frame(t *testing.T, raw string) protocol.Frame {
	t.Helper()
	f, err := protocol.ParseFrame([]byte(raw))
	if err != nil {
		t.Fatalf("frame: %v", err)
	}
	return f
}

// w1b5SetFrame installs a parsed frame on the legacy state.
func w1b5SetFrame(t *testing.T, l *legacyState, raw string) {
	t.Helper()
	l.frame = w1b5Frame(t, raw)
	l.hasFrame = true
}

// w1b5FrameAt is a frame with a placement at graph node XZ (x, z) and the given
// extra raw JSON merged into ch/cfg via a full frame literal.
func w1b5FrameAt(t *testing.T, x, z float64, extra string) string {
	t.Helper()
	base := `{"game":"ats","paused":false,"ch":{"truck.world.placement":{"pos":[` + jsonNum(x) + `,0,` + jsonNum(z) + `],"rot":[0,0,0]},"truck.speed":0,"game.time":1000}`
	if extra == "" {
		return base
	}
	// extra is injected as additional channels/cfg through a decode/encode step.
	var m map[string]any
	_ = json.Unmarshal([]byte(base), &m)
	var add map[string]any
	if err := json.Unmarshal([]byte(extra), &add); err != nil {
		t.Fatalf("extra frame: %v", err)
	}
	for k, v := range add {
		m[k] = v
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func jsonNum(v float64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func w1b5RecordingClock(now time.Time) Clock { return fixedClock{now: now} }

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

var _ = sys.New
