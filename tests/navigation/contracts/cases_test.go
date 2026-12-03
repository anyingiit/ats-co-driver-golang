package contracts

import (
	"encoding/json"
	"strings"
	"testing"

	"ats-co-driver/internal/nav"
)

func runCase(t *testing.T, id string) {
	switch id {
	case "TBD-NAV-054a":
		b, err := (nav.StateMessage{Type: "state", Connected: true, LngLat: nav.LngLat{Lng: -96, Lat: 39}}).JSON()
		if err != nil || !strings.Contains(string(b), "\"type\":\"state\"") {
			t.Fatalf("state marshal %s err=%v", b, err)
		}
	case "TBD-NAV-054b":
		b, err := (nav.PosMessage{Type: "pos", LngLat: nav.LngLat{Lng: -96, Lat: 39}, Bearing: 12.5}).JSON()
		if err != nil || !strings.Contains(string(b), "\"b\":12.5") {
			t.Fatalf("pos marshal %s err=%v", b, err)
		}
	case "TBD-NAV-054c":
		b, err := (nav.RouteMessage{Type: "route", Distance: 300, Duration: 10, Steps: []nav.RouteStep{{Direction: nav.Arrive}}}).JSON()
		if err != nil || !strings.Contains(string(b), "\"distance\":300") {
			t.Fatalf("route marshal %s err=%v", b, err)
		}
	case "TBD-NAV-054d":
		b, _ := (nav.SayMessage{Type: "say", Text: "hello"}).JSON()
		if !strings.Contains(string(b), "\"text\":\"hello\"") {
			t.Fatalf("say marshal %s", b)
		}
		typ, err := nav.DecodeServerMessage(b)
		if err != nil || typ != "say" {
			t.Fatalf("decode %q err=%v", typ, err)
		}
	case "TBD-NAV-054e":
		b, _ := json.Marshal(nav.ArrivedMessage{Type: "arrived", Name: "Alpha"})
		typ, err := nav.DecodeServerMessage(b)
		if err != nil || typ != "arrived" || !strings.Contains(string(b), "Alpha") {
			t.Fatalf("arrived %s type=%q err=%v", b, typ, err)
		}
	case "TBD-NAV-054f":
		b, _ := json.Marshal(nav.MapDataMessage{Type: "mapdata"})
		if typ, _ := nav.DecodeServerMessage(b); typ != "mapdata" {
			t.Fatalf("mapdata type %q", typ)
		}
		if _, err := nav.DecodeServerMessage([]byte("not-json")); err == nil {
			t.Fatalf("invalid json must error")
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
