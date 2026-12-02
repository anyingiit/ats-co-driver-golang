package routekey

import (
	"math"
	"strings"
	"testing"

	"ats-co-driver/internal/nav"
	"ats-co-driver/tests/navigation/internal/navtest"
)

type uidVec struct {
	Label string
	Hex   string
	Dec   string
}

func runCase(t *testing.T, id string) {
	switch id {
	case "TBD-NAV-001a":
		var d struct{ Vectors []uidVec }
		if err := navtest.LoadJSON(navtest.Golden("G-01/uid-vectors.json"), &d); err != nil {
			t.Fatal(err)
		}
		for _, v := range d.Vectors {
			hex := strings.TrimPrefix(v.Hex, "0x")
			uid, err := nav.ParseUIDHex(hex)
			if err != nil {
				t.Fatalf("%s: %v", v.Label, err)
			}
			if uid.Hex() != hex {
				t.Fatalf("%s: hex %q != %q", v.Label, uid.Hex(), hex)
			}
			if got, want := uint64(uid), parseDec(t, v.Dec); got != want {
				t.Fatalf("%s: dec %d != %d", v.Label, got, want)
			}
		}
		for _, bad := range []string{"", "0x12", "ABCDEF", "gg", "1234567890abcdef0"} {
			if _, err := nav.ParseUIDHex(bad); err == nil {
				t.Fatalf("invalid uid accepted: %q", bad)
			}
		}
	case "TBD-NAV-001b":
		var d struct{ Cases []struct{ Key string } }
		if err := navtest.LoadJSON(navtest.Golden("G-03/routing-vectors.json"), &d); err != nil {
			t.Fatal(err)
		}
		for _, c := range d.Cases {
			k, err := nav.ParseRouteKey(c.Key)
			if err != nil {
				t.Fatalf("parse %q: %v", c.Key, err)
			}
			got, err := nav.CreateRouteKey(k.Start, k.End, k.Direction, k.Mode, k.Map)
			if err != nil || got != c.Key {
				t.Fatalf("roundtrip %q -> %q (%v)", c.Key, got, err)
			}
		}
		sample := "47d43adc3e0b0002-47d43914eb8b0002-forward-fastest-usa"
		start, _ := nav.ParseUIDHex("47d43adc3e0b0002")
		end, _ := nav.ParseUIDHex("47d43914eb8b0002")
		got, err := nav.CreateRouteKey(start, end, nav.Forward, nav.Fastest, nav.MapUSA)
		if err != nil || got != sample {
			t.Fatalf("REQ-NAV-001 sample got %q err %v", got, err)
		}
		for _, bad := range []string{"", "1-2-forward-fastest", "1-2-forward-fastest-usa-extra", "zz-2-forward-fastest-usa", "1-2-up-fastest-usa", "1-2-forward-turbo-usa", "1-2-forward-fastest-mars", "AA-2-forward-fastest-usa"} {
			if _, err := nav.ParseRouteKey(bad); err == nil {
				t.Fatalf("invalid route key accepted: %q", bad)
			}
		}
	case "TBD-NAV-001c":
		u := nav.NodeUid(math.MaxUint64)
		key, err := nav.CreateRouteKey(u, 1, nav.Backward, nav.SmallRoads, nav.MapEurope)
		if err != nil || key != "ffffffffffffffff-1-backward-smallRoads-europe" {
			t.Fatalf("max uid key got %q err %v", key, err)
		}
		k, err := nav.ParseRouteKey(key)
		if err != nil || k.Start != u || k.Direction != nav.Backward || k.Mode != nav.SmallRoads || k.Map != nav.MapEurope {
			t.Fatalf("max uid parse: %+v err %v", k, err)
		}
		var d struct {
			Graph [][]any
		}
		if err := navtest.LoadJSON(navtest.Golden("G-05/graph-small.json"), &d); err != nil {
			t.Fatal(err)
		}
		for _, pair := range d.Graph {
			uid := pair[0].(string)
			node, err := nav.ParseUIDHex(uid)
			if err != nil {
				t.Fatalf("graph uid %q: %v", uid, err)
			}
			if node.Hex() != uid {
				t.Fatalf("graph uid roundtrip %q != %q", node.Hex(), uid)
			}
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}

func parseDec(t *testing.T, s string) uint64 {
	t.Helper()
	var v uint64
	for _, c := range s {
		v = v*10 + uint64(c-'0')
	}
	return v
}
