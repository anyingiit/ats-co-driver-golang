package routing

import (
	"encoding/json"
	"testing"

	"ats-co-driver/internal/nav"
	"ats-co-driver/tests/navigation/internal/navtest"
)

func uid(s string) nav.NodeUid {
	u, err := nav.ParseUIDHex(s)
	if err != nil {
		panic(err)
	}
	return u
}

func loadGraph(t *testing.T) (nav.GraphData, nav.NodeLUT) {
	t.Helper()
	b := mustRead(t, navtest.Golden("G-03/routing-vectors.json"))
	g, lut, err := nav.LoadGraph(b)
	if err != nil {
		t.Fatal(err)
	}
	return g, lut
}

func mustRead(t *testing.T, p string) []byte {
	t.Helper()
	b, err := navtest.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func runCase(t *testing.T, id string) {
	g, lut := loadGraph(t)
	enabled := map[int]bool{0: true, 99: true}
	switch id {
	case "TBD-NAV-002a":
		r := nav.FindRouteFromKey("1001-1004-forward-fastest-usa", g, lut, enabled)
		if !r.Success || r.Distance != 300 || r.Duration != 10 || r.Score != 10 {
			t.Fatalf("fastest %+v", r)
		}
		if r.Route[0].NodeUID != uid("1001") || r.Route[len(r.Route)-1].NodeUID != uid("1004") {
			t.Fatalf("route endpoints %+v", r.Route)
		}
	case "TBD-NAV-002b":
		r := nav.FindRouteFromKey("1001-1004-forward-shortest-usa", g, lut, enabled)
		if !r.Success || r.Distance != 200 || r.Duration != 20 || r.Score != 200 {
			t.Fatalf("shortest %+v", r)
		}
	case "TBD-NAV-002c":
		r := nav.FindRouteFromKey("1001-1004-forward-smallRoads-usa", g, lut, enabled)
		if !r.Success || r.Score != 1100 || r.Route[1].NodeUID != uid("1002") {
			t.Fatalf("smallRoads %+v", r)
		}
	case "TBD-NAV-002d":
		if r := nav.FindRouteFromKey("1001-1004-backward-fastest-usa", g, lut, map[int]bool{0: true}); r.Success {
			t.Fatalf("backward route should fail: %+v", r)
		}
		if r := nav.FindRouteFromKey("1001-1005-backward-fastest-usa", g, lut, map[int]bool{0: true}); r.Success {
			t.Fatalf("guard-filtered route should fail")
		}
		if r := nav.FindRouteFromKey("1001-1005-backward-fastest-usa", g, lut, enabled); !r.Success || r.Distance != 42 || r.Duration != 1 {
			t.Fatalf("guard-allowed route %+v", r)
		}
	case "TBD-NAV-003", "TBD-NAV-003a":
		if r := nav.FindRouteFromKey("bad-key", g, lut, enabled); r.Success {
			t.Fatalf("bad key must fail")
		}
		if r := nav.FindRouteFromKey("bad-key", g, lut, enabled); r.Success {
			t.Fatalf("bad key must fail")
		}
	case "TBD-NAV-003b":
		if r := nav.FindRouteFromKey("1001-1006-forward-fastest-usa", g, lut, enabled); r.Success || r.NumIters < 1 {
			t.Fatalf("unreachable route %+v", r)
		}
	case "TBD-NAV-003c":
		r1 := nav.FindRouteFromKey("1001-1004-forward-fastest-usa", g, lut, enabled)
		r2 := nav.FindRouteFromKey("1001-1004-forward-fastest-usa", g, lut, enabled)
		if !r1.Success || !r2.Success || r1.Distance != r2.Distance || r1.Duration != r2.Duration {
			t.Fatalf("repeat route must be deterministic")
		}
		// G-03 v1.1 golden: every case carries full-edge totals + per-case context/graph variant.
		var golden struct {
			GraphVariants map[string]json.RawMessage `json:"graphVariants"`
			Cases         []struct {
				Label            string
				Key              string
				Success          bool
				Score            float64
				Distance         float64
				Duration         float64
				DistanceEdgesSum float64
				DurationEdgesSum float64
				Context          struct {
					EnabledDlcGuards []int `json:"enabledDlcGuards"`
					Graph            string
				} `json:"context"`
			} `json:"cases"`
		}
		if err := navtest.LoadJSON(navtest.Golden("G-03/routing-vectors.json"), &golden); err != nil {
			t.Fatal(err)
		}
		if len(golden.Cases) == 0 || len(golden.GraphVariants) == 0 {
			t.Fatalf("G-03 v1.1 must provide cases + graphVariants")
		}
		for _, c := range golden.Cases {
			if c.Success && (c.Distance != c.DistanceEdgesSum || c.Duration != c.DurationEdgesSum) {
				t.Fatalf("%s: v1.1 totals are not full-edge sums (%v/%v vs %v/%v)", c.Label, c.Distance, c.Duration, c.DistanceEdgesSum, c.DurationEdgesSum)
			}
			en := map[int]bool{}
			for _, gd := range c.Context.EnabledDlcGuards {
				en[gd] = true
			}
			for _, gd := range c.Context.EnabledDlcGuards {
				en[gd] = true
			}
			variant, ok := golden.GraphVariants[c.Context.Graph]
			if !ok {
				t.Fatalf("%s: unknown graph variant %q", c.Label, c.Context.Graph)
			}
			vg, vlut, err := nav.LoadGraph(variant)
			if err != nil {
				t.Fatalf("%s: load variant: %v", c.Label, err)
			}
			r := nav.FindRouteFromKey(c.Key, vg, vlut, en)
			if r.Success != c.Success {
				t.Fatalf("%s: success %v want %v", c.Label, r.Success, c.Success)
			}
			if c.Success && (r.Distance != c.Distance || r.Duration != c.Duration || r.Score != c.Score) {
				t.Fatalf("%s: got %v/%v/%v want %v/%v/%v", c.Label, r.Distance, r.Duration, r.Score, c.Distance, c.Duration, c.Score)
			}
		}
		t.Logf("G-03 v1.1: %d cases asserted across %d graph variants", len(golden.Cases), len(golden.GraphVariants))
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
