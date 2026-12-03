package apptest

import (
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// TestAppRegistrySelftest is the G1 infrastructure self-test required by
// phase-3-app-tests.md §6.2 (>=15 assertions, PASS). It validates only the
// skeleton registries/helpers; product behavior is not involved.
func TestAppRegistrySelftest(t *testing.T) {
	// 1-3: channel matrix.
	if len(Channels43) != 43 {
		t.Fatalf("channels: got %d want 43", len(Channels43))
	}
	seen := map[string]bool{}
	for _, c := range Channels43 {
		if seen[c] {
			t.Fatalf("duplicate channel %q", c)
		}
		seen[c] = true
	}
	if !seen["truck.world.placement"] || !seen["game.time"] || !seen["local.scale"] {
		t.Fatalf("channel matrix missing required ingest channels")
	}

	// 4-6: WS contract.
	if len(WSServerMessageTypes) != 11 {
		t.Fatalf("ws server types: got %d want 11", len(WSServerMessageTypes))
	}
	if len(WSClientMessageTypes) != 3 {
		t.Fatalf("ws client types: got %d want 3", len(WSClientMessageTypes))
	}
	for _, want := range []string{"hello", "state", "pos", "route", "suggestion", "say", "arrived", "notice", "mapdata", "settings", "refuel"} {
		found := false
		for _, got := range WSServerMessageTypes {
			if got == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("ws server type %q missing", want)
		}
	}

	// 7-9: HTTP contract.
	if len(HTTPEndpoints) != 22 {
		t.Fatalf("http endpoints: got %d want 22 (REQ-UIAPI-001..022)", len(HTTPEndpoints))
	}
	if len(HTTPStaticEndpoints) != 4 {
		t.Fatalf("static endpoints: got %d want 4 (REQ-UIAPI-023..026)", len(HTTPStaticEndpoints))
	}
	if len(HTTPSemanticsREQs) != 4 {
		t.Fatalf("http semantics REQs: got %d want 4", len(HTTPSemanticsREQs))
	}

	// 10-12: suggest registries.
	if len(SuggestionModes) != 3 {
		t.Fatalf("suggestion modes: got %d want 3", len(SuggestionModes))
	}
	if len(NeedsKinds) < 4 {
		t.Fatalf("needs kinds: got %d want >=4", len(NeedsKinds))
	}
	if len(RefuelStates) < 5 {
		t.Fatalf("refuel states: got %d want >=5", len(RefuelStates))
	}

	// 13-15: layers/timeouts.
	if len(Layers) != 3 || Layers[0] != "L0" || Layers[2] != "L2" {
		t.Fatalf("layers: %v", Layers)
	}
	if StateIntervalMS != 100 || PluginReconnectMS != 2000 || NeedsCheckMS != 5000 {
		t.Fatalf("core timeouts changed: state=%d reconnect=%d needs=%d", StateIntervalMS, PluginReconnectMS, NeedsCheckMS)
	}
	if ArrivedConfirmMS != 8000 || SuggestionDismissMS != 15*60*1000 || QuietAfterStopMS != 30*60*1000 {
		t.Fatalf("suggestion timeouts changed")
	}

	// 16-18: golden registry.
	if len(ServerGoldenRefs) < 12 {
		t.Fatalf("golden refs: got %d want >=12", len(ServerGoldenRefs))
	}
	for i := 1; i <= 9; i++ {
		if _, ok := ServerGoldenByID(fmt.Sprintf("G-%02d", i)); !ok {
			t.Fatalf("golden G-%02d missing", i)
		}
	}
	for _, ref := range ServerGoldenRefs {
		if ref.Status == "sealed-reuse" {
			ResolveServerGolden(t, ref.ID)
		}
	}

	// 19-21: env/port/clock helpers.
	e := NewServerEnv(t)
	if e.Port <= 0 || e.Home == "" {
		t.Fatalf("env not initialized: %+v", e)
	}
	if !strings.Contains(strings.Join(e.Args(), " "), "server") {
		t.Fatalf("server args: %v", e.Args())
	}
	port := SSFreePort(t)
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatalf("free port not usable: %v", err)
	}
	_ = l.Close()
	c := NewServerServerFakeClock()
	start := c.Now()
	c.Advance(100 * time.Millisecond)
	if c.Now().Sub(start) != 100*time.Millisecond {
		t.Fatalf("fake clock advance failed")
	}

	// 22-24: fake plugin + TBD/JSON helpers.
	p := NewServerServerFakePlugin(t)
	if !strings.HasPrefix(p.URL(), "ws://127.0.0.1:") || !strings.HasSuffix(p.URL(), "/ws") {
		t.Fatalf("fake plugin URL: %s", p.URL())
	}
	p.RecordFrame("{\"type\":\"state\"}")
	if len(p.Frames) != 1 {
		t.Fatalf("fake plugin frames: %v", p.Frames)
	}
	tbd := ServerTBDID("REQ-TEL-001", "a")
	if tbd != "TBD-TEL-001a" || !validServerTBD(tbd) {
		t.Fatalf("ServerTBDID: %s", tbd)
	}
	if !ServerEqualJSON(map[string]int{"a": 1}, map[string]int{"a": 1}) {
		t.Fatalf("ServerEqualJSON false negative")
	}
	if ServerEqualJSON(map[string]int{"a": 1}, map[string]int{"a": 2}) {
		t.Fatalf("ServerEqualJSON false positive")
	}
}
