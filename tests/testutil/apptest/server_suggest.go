// Package apptest — provisional P3 server/suggest test infrastructure (task-115).
//
// This file is added by the server/suggest WP as a NEW file in a shared package
// (phase-3-app-tests.md §4); the W0 apptest owner may supersede it. It provides
// only skeleton-level components: golden registry, protocol constants extracted
// from the clean-room docs, fake clock, env/port helpers, and RequireImpl
// markers used to produce the P3 red baseline. It must compile and self-test
// without any P4 product code.
package apptest

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Layer values from phase-3-app-tests.md §2.1.
var Layers = []string{"L0", "L1", "L2"}

// Protocol constants extracted from the clean-room documents.
const (
	DashboardWSPath = "/ws"
	PluginWSPath    = "/ws"
	PluginPort      = 25555
	DefaultHTTPPort = 8080
)

// Timeouts from REQ-UIAPI §0.4 / REQ-SUG (milliseconds).
const (
	StateIntervalMS      = 100
	PluginReconnectMS    = 2000
	NeedsCheckMS         = 5000
	OffRouteConfirmMS    = 4000
	OffRouteCooldownMS   = 15000
	ArrivedConfirmMS     = 8000
	SuggestionDismissMS  = 15 * 60 * 1000
	QuietAfterStopMS     = 30 * 60 * 1000
	RefuelMaxMS          = 240000
	PressHoldClampMS     = 6000
	VoiceRateLimitMS     = 5000
	ServerReadyTimeoutMS = 30000
)

// Channels43 is the 43-channel ingest matrix (REQ-PLUG §1.3 / REQ-TEL §2.2),
// extracted from the sealed G-09 plugin state sample.
var Channels43 = []string{
	"game.time", "job.cargo.damage", "local.scale", "rest.stop",
	"truck.battery.voltage", "truck.brake.parking", "truck.cruise_control",
	"truck.dashboard.backlight", "truck.displayed.gear", "truck.effective.brake",
	"truck.effective.steering", "truck.effective.throttle", "truck.electric.enabled",
	"truck.engine.enabled", "truck.engine.gear", "truck.engine.rpm",
	"truck.fuel.amount", "truck.fuel.consumption.average", "truck.fuel.range",
	"truck.fuel.warning", "truck.hazard.warning", "truck.lblinker",
	"truck.light.beacon", "truck.light.beam.high", "truck.light.beam.low",
	"truck.light.brake", "truck.light.parking", "truck.light.reverse",
	"truck.navigation.distance", "truck.navigation.speed.limit",
	"truck.navigation.time", "truck.odometer", "truck.oil.temperature",
	"truck.rblinker", "truck.speed", "truck.water.temperature",
	"truck.wear.cabin", "truck.wear.chassis", "truck.wear.engine",
	"truck.wear.transmission", "truck.wear.wheels", "truck.wipers",
	"truck.world.placement",
}

// WSServerMessageTypes are the 11 server->client payload types from
// REQ-UIAPI §2.7 (plus unknown-type ignore = 12 contracts).
var WSServerMessageTypes = []string{
	"hello", "state", "pos", "refuel", "route", "suggestion",
	"settings", "arrived", "notice", "mapdata", "say",
}

// WSClientMessageTypes are the 3 client->server message families
// (REQ-UIAPI §2.8): press, action:engine, action:refuel.
var WSClientMessageTypes = []string{"press", "action:engine", "action:refuel"}

// HTTPEndpoints are the 22 HTTP API endpoints (REQ-UIAPI-001..022).
// The web client exposes 21 of them (19 client + 2 contract additions).
var HTTPEndpoints = []string{
	"GET /api/meta", "GET /api/connect", "GET /api/qr.svg", "GET /api/cities",
	"GET /api/settings", "PUT /api/settings", "GET /api/mapdlc", "GET /api/voices",
	"POST /api/voice/test", "GET /api/favourites", "POST /api/favourites",
	"DELETE /api/favourites/:id", "GET /api/search", "PUT /api/job/earliest",
	"GET /api/route", "POST /api/route", "DELETE /api/route",
	"DELETE /api/route/stop/:id", "POST /api/route/job",
	"POST /api/suggestion/accept", "POST /api/suggestion/dismiss", "POST /api/suggest",
}

// HTTPStaticEndpoints are the 4 static/tile endpoints (REQ-UIAPI-023..026).
var HTTPStaticEndpoints = []string{
	"GET /tiles/:z/:x/:y.pbf", "GET /sprites*", "GET /maplibre/*", "static web assets",
}

// HTTPSemanticsREQs are the cross-cutting HTTP contract requirements
// (REQ-UIAPI-027..030).
var HTTPSemanticsREQs = []string{"REQ-UIAPI-027", "REQ-UIAPI-028", "REQ-UIAPI-029", "REQ-UIAPI-030"}

// SuggestionModes from REQ-SUG-001.
var SuggestionModes = []string{"off", "ask", "auto"}

// NeedsKinds are the needs evaluated by checkNeeds (REQ-SUG-002..005).
var NeedsKinds = []string{"fuel", "damage", "rest", "restPlan", "none"}

// RefuelStates are the refuel-loop observable states (REQ-SUG action section).
var RefuelStates = []string{"idle", "starting", "filling", "stopping", "done", "aborted"}

// ServerGoldenRef declares a sealed or pending golden referenced by app tests.
type ServerGoldenRef struct {
	ID      string
	Purpose string
	Status  string // sealed-reuse or pending-golden
	Files   []string
}

// ServerGoldenRefs is the app-domain golden registry. Sealed entries must exist
// under the clean-room repository root; pending entries are declared but not
// required (phase-3-app-tests.md §5).
var ServerGoldenRefs = []ServerGoldenRef{
	{"G-01", "UID/number/C-printf encoding vectors", "sealed-reuse", []string{"assets/golden/G-01"}},
	{"G-02", "ATS/ETS2 LCC projection vectors", "sealed-reuse", []string{"assets/golden/G-02"}},
	{"G-03", "A* routing vectors (synthetic graph)", "sealed-reuse", []string{"assets/golden/G-03"}},
	{"G-04", "prefab transforms + linestring cases", "sealed-reuse", []string{"assets/golden/G-04"}},
	{"G-05", "graph/GeoJSON bytes + vector tiles", "sealed-reuse", []string{"assets/golden/G-05"}},
	{"G-06", "spritesheet coordinates + PNG", "sealed-reuse", []string{"assets/golden/G-06"}},
	{"G-07", "hashfs/cityhash/gdeflate vectors", "sealed-reuse", []string{"assets/golden/G-07"}},
	{"G-08", "SII/DDS/PPD/PMG samples", "sealed-reuse", []string{"assets/golden/G-08"}},
	{"G-09", "plugin state/WS/log samples", "sealed-reuse", []string{"assets/golden/G-09"}},
	{"fixtures/mini-map", "sealed mini synthetic map (parser JSON + graph + geojson)", "sealed-reuse", []string{"assets/golden/fixtures/mini-map"}},
	{"fixtures/telemetry", "sealed real telemetry samples (692 frames / 357 straight)", "sealed-reuse", []string{"assets/golden/fixtures/telemetry"}},
	{"BUG2-EVIDENCE", "REQ-BUG-2 bearing evidence (692 samples)", "sealed-reuse", []string{"docs/evidence/bug2-bearing-samples.json"}},
}

// ServerGoldenByID looks up a golden ID.
func ServerGoldenByID(id string) (ServerGoldenRef, bool) {
	for _, ref := range ServerGoldenRefs {
		if ref.ID == id {
			return ref, true
		}
	}
	return ServerGoldenRef{}, false
}

// ServerRepoRoot returns the clean-room repository root (go.mod directory).
func ServerRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("clean-room root not found at %s: %v", root, err)
	}
	return root
}

// ResolveServerGolden validates a golden reference against the registry and the
// sealed file tree. Returns the repository-relative paths of the reference.
func ResolveServerGolden(t *testing.T, id string) []string {
	t.Helper()
	ref, ok := ServerGoldenByID(id)
	if !ok {
		t.Fatalf("P3-RED-GOLDEN-UNDECLARED: %s is not declared in apptest.ServerGoldenRefs", id)
	}
	if ref.Status != "sealed-reuse" {
		t.Logf("golden %s is %s (not required to exist)", id, ref.Status)
		return ref.Files
	}
	root := ServerRepoRoot(t)
	for _, p := range ref.Files {
		if _, err := os.Stat(filepath.Join(root, p)); err != nil {
			t.Fatalf("P3-RED-GOLDEN-MISSING: %s -> %s: %v", id, p, err)
		}
	}
	return ref.Files
}

// ServerTBDID returns the deterministic P3 plan TBD id for a REQ id and suffix
// (a placeholder to be reconciled with TRACEABILITY-* in the trace phase).
func ServerTBDID(reqID, suffix string) string {
	body := strings.TrimPrefix(reqID, "REQ-")
	return "TBD-" + body + suffix
}

// ServerTBDInterfaceID returns the deterministic interface TBD id for a REQ id.
func ServerTBDInterfaceID(reqID string) string {
	return "TBD-IF-" + strings.TrimPrefix(reqID, "REQ-")
}

func validServerTBD(id string) bool {
	if !strings.HasPrefix(id, "TBD-") {
		return false
	}
	parts := strings.Split(id, "-")
	return len(parts) >= 3
}

// RequireServerImpl marks a P3 server test as red because P4 implementation is
// pending (phase-3-app-tests.md §2.6 / §6.2). The marker is stable so the red
// baseline can classify failures.
func RequireServerImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (server/suggest implementation pending; P4 will replace this marker with real assertions; spec: docs/refactor/phase-3-app-tests.md)", id)
}

// RequireSUGImpl is the suggest-domain variant of RequireServerImpl.
func RequireSUGImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (suggest implementation pending; P4 will replace this marker with real assertions; spec: docs/refactor/phase-3-app-tests.md)", id)
}

func runSkeleton(t *testing.T, require func(*testing.T, string), reqID, layer string, goldenIDs, cases []string) {
	t.Helper()
	if _, ok := ServerGoldenByID("G-01"); !ok {
		t.Fatalf("P3-RED-INFRA: apptest golden registry not initialized")
	}
	layerOK := false
	for _, l := range Layers {
		if l == layer {
			layerOK = true
		}
	}
	if !layerOK {
		t.Fatalf("P3-TEST-DEFECT: %s has unknown layer %q (want one of %v)", reqID, layer, Layers)
	}
	for _, gid := range goldenIDs {
		ResolveServerGolden(t, gid)
	}
	for _, name := range cases {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Helper()
			require(t, reqID+"#"+name)
		})
	}
}

// RunServerSkeleton implements one P3 red server skeleton function: validates
// the layer/golden references, then fails every declared case independently.
func RunServerSkeleton(t *testing.T, reqID, tbdID, tbdIF, layer string, goldenIDs, cases []string) {
	t.Helper()
	if !validServerTBD(tbdID) || !validServerTBD(tbdIF) {
		t.Fatalf("P3-TEST-DEFECT: %s has malformed TBD ids %q/%q", reqID, tbdID, tbdIF)
	}
	runSkeleton(t, RequireServerImpl, reqID, layer, goldenIDs, cases)
}

// RunSUGSkeleton is the suggest-domain variant of RunServerSkeleton.
func RunSUGSkeleton(t *testing.T, reqID, tbdID, tbdIF, layer string, goldenIDs, cases []string) {
	t.Helper()
	if !validServerTBD(tbdID) || !validServerTBD(tbdIF) {
		t.Fatalf("P3-TEST-DEFECT: %s has malformed TBD ids %q/%q", reqID, tbdID, tbdIF)
	}
	runSkeleton(t, RequireSUGImpl, reqID, layer, goldenIDs, cases)
}

// SSFreePort returns a currently free loopback TCP port (listen :0 then close).
func SSFreePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("free port: %v", err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if err := l.Close(); err != nil {
		t.Fatalf("free port close: %v", err)
	}
	return port
}

// ServerEnv is the per-test isolated environment skeleton (phase-3-app-tests.md §4).
type ServerEnv struct {
	Home      string
	DataDir   string
	GameDocs  string
	WebDir    string
	Port      int
	PluginURL string
}

// NewServerEnv creates a temp-dir based isolated environment skeleton.
func NewServerEnv(t *testing.T) *ServerEnv {
	t.Helper()
	home := t.TempDir()
	return &ServerEnv{
		Home:      home,
		DataDir:   filepath.Join(home, "data"),
		GameDocs:  filepath.Join(home, "docs"),
		WebDir:    filepath.Join(home, "web"),
		Port:      SSFreePort(t),
		PluginURL: fmt.Sprintf("ws://127.0.0.1:%d/ws", PluginPort),
	}
}

// Args returns the CLI flags skeleton for a server process.
func (e *ServerEnv) Args() []string {
	return []string{"server", "--home", e.Home, "--port", fmt.Sprint(e.Port)}
}

// ServerFakeClock is a deterministic clock/ticker skeleton for 10 Hz and timeout tests.
type ServerFakeClock struct {
	NowTime time.Time
}

// NewServerServerFakeClock returns a ServerFakeClock at a fixed UTC instant.
func NewServerServerFakeClock() *ServerFakeClock {
	return &ServerFakeClock{NowTime: time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)}
}

// Now returns the fake current time.
func (c *ServerFakeClock) Now() time.Time { return c.NowTime }

// Advance moves the fake clock forward.
func (c *ServerFakeClock) Advance(d time.Duration) { c.NowTime = c.NowTime.Add(d) }

// ServerFakePlugin is a placeholder for the scriptable fake plugin WS server (§4).
type ServerFakePlugin struct {
	Port   int
	URLStr string
	Frames []string
	Press  []map[string]any
}

// NewServerServerFakePlugin returns a fake-plugin skeleton bound to a free port. It does
// not open a socket in P3 skeleton mode; P4/W0 owner replaces Start with a
// real WS server.
func NewServerServerFakePlugin(t *testing.T) *ServerFakePlugin {
	t.Helper()
	port := SSFreePort(t)
	return &ServerFakePlugin{Port: port, URLStr: fmt.Sprintf("ws://127.0.0.1:%d/ws", port)}
}

// URL returns the fake plugin WS URL.
func (p *ServerFakePlugin) URL() string { return p.URLStr }

// RecordFrame appends a raw JSON frame for scripted replay.
func (p *ServerFakePlugin) RecordFrame(raw string) { p.Frames = append(p.Frames, raw) }

// ServerEqualJSON compares two JSON-encodable values structurally.
func ServerEqualJSON(a, b any) bool {
	ab, err := json.Marshal(a)
	if err != nil {
		return false
	}
	bb, err := json.Marshal(b)
	if err != nil {
		return false
	}
	var av, bv any
	if json.Unmarshal(ab, &av) != nil || json.Unmarshal(bb, &bv) != nil {
		return false
	}
	return reflect.DeepEqual(av, bv)
}
