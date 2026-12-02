package protocol

import (
	"encoding/json"
	"testing"
)

func TestProtocolCoverageBranches(t *testing.T) {
	// ParseFrame with no ch/cfg gets empty maps.
	f, err := ParseFrame([]byte("{}"))
	if err != nil || f.Ch == nil || f.Cfg == nil {
		t.Fatalf("parse empty: %+v %v", f, err)
	}
	// Number: missing channel, string number, object value, unusable raw.
	nf := Frame{Ch: map[string]json.RawMessage{
		"missing": nil,
		"str":     json.RawMessage("\"3.25\""),
		"obj":     json.RawMessage("{\"value\":2.5}"),
		"bad":     json.RawMessage("{\"x\":1}"),
	}}
	if _, ok := nf.Number("nope"); ok {
		t.Fatal("missing channel")
	}
	if v, ok := nf.Number("str"); !ok || v != 3.25 {
		t.Fatalf("string number: %v %v", v, ok)
	}
	if v, ok := nf.Number("obj"); !ok || v != 2.5 {
		t.Fatalf("object number: %v %v", v, ok)
	}
	if _, ok := nf.Number("bad"); ok {
		t.Fatal("bad number accepted")
	}
	// Placement: absent, malformed, valid.
	if _, ok := (Frame{}).Placement(); ok {
		t.Fatal("missing placement")
	}
	badPlacement := Frame{Ch: map[string]json.RawMessage{"truck.world.placement": json.RawMessage("not-json")}}
	if _, ok := badPlacement.Placement(); ok {
		t.Fatal("malformed placement")
	}
	goodPlacement := Frame{Ch: map[string]json.RawMessage{"truck.world.placement": json.RawMessage("{\"pos\":[1,2,3],\"rot\":[0,0,0]}")}}
	if p, ok := goodPlacement.Placement(); !ok || p.Pos[0] != 1 {
		t.Fatalf("placement: %+v %v", p, ok)
	}
	// StateMessage nil-map fallback via seam.
	old := marshalState
	marshalState = func(any) ([]byte, error) { return []byte("null"), nil }
	defer func() { marshalState = old }()
	msg := StateMessage(DashboardState{})
	if msg["type"] != "state" {
		t.Fatalf("state fallback: %+v", msg)
	}
}
