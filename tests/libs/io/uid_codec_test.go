package io

import (
	"strconv"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
)

type uidVectors struct {
	Vectors []struct {
		Label     string `json:"label"`
		Hex       string `json:"hex"`
		Dec       string `json:"dec"`
		JSONNum   any    `json:"jsonNumber"`
		Roundtrip string `json:"roundtrip"`
	} `json:"vectors"`
	Invalid []struct {
		Input string `json:"input"`
		Valid bool   `json:"valid"`
	} `json:"invalid"`
}

func loadUIDVectors(t *testing.T) uidVectors {
	t.Helper()
	var v uidVectors
	loadGolden(t, "G-01/uid-vectors.json", &v)
	return v
}

// REQ: REQ-LIB-003
// IFACE: docs/05-interfaces/libs.ts#NodeUid
// TBD: TBD-LIB-002
func TestGoTestLibs_IO_UID_HexPatternRoundtrip(t *testing.T) {
	v := loadUIDVectors(t)
	if len(v.Vectors) == 0 {
		t.Fatalf("no uid vectors")
	}
	for _, vec := range v.Vectors {
		dec, err := strconv.ParseUint(vec.Dec, 10, 64)
		if err != nil {
			t.Fatalf("%s: bad dec %q: %v", vec.Label, vec.Dec, err)
		}
		canonical := strings.TrimPrefix(vec.Hex, "0x")
		if got := jsonx.UIDToHex(dec); got != canonical {
			t.Fatalf("%s: UIDToHex(%d) = %q, want %q", vec.Label, dec, got, canonical)
		}
		if got := strconv.FormatUint(dec, 10); got != vec.Roundtrip {
			t.Fatalf("%s: decimal roundtrip = %q, want %q", vec.Label, got, vec.Roundtrip)
		}
		back, err := jsonx.UIDFromHex(vec.Hex)
		if err != nil {
			t.Fatalf("%s: UIDFromHex(%q): %v", vec.Label, vec.Hex, err)
		}
		if back != dec {
			t.Fatalf("%s: hex parse = %d, want %d", vec.Label, back, dec)
		}
	}
}

// REQ: REQ-LIB-004
// IFACE: docs/05-interfaces/libs.ts#uidFromHex
// TBD: TBD-LIB-003
func TestGoTestLibs_IO_UID_ReviverNestedFields(t *testing.T) {
	src := FromDirFixture(t)
	data, err := ReadMapDataAll(src, []string{"nodes", "roads"})
	if err != nil {
		t.Fatalf("read map data: %v", err)
	}
	node := data.Nodes[0x01]
	if node == nil {
		t.Fatalf("node 01 should decode from hex uid")
	}
	if node.ForwardItemUID != 0x02 || node.BackwardItemUID != 0x03 {
		t.Fatalf("nested *Uid fields must decode: %+v", node)
	}
	if data.Roads[0x10].StartNodeUID != 0x01 || data.Roads[0x10].EndNodeUID != 0x05 {
		t.Fatalf("road start/end node uids must decode")
	}
}

// REQ: REQ-LIB-055
// IFACE: docs/05-interfaces/libs.ts#uidFromHex
// TBD: TBD-LIB-003
func TestGoTestLibs_IO_UID_InvalidValuesError(t *testing.T) {
	v := loadUIDVectors(t)
	if len(v.Invalid) == 0 {
		t.Fatalf("no invalid uid vectors")
	}
	for _, inv := range v.Invalid {
		_, err := jsonx.UIDFromHex(inv.Input)
		if inv.Valid && err != nil {
			t.Fatalf("input %q should be valid, got %v", inv.Input, err)
		}
		if !inv.Valid && err == nil {
			t.Fatalf("input %q should be rejected", inv.Input)
		}
	}
}

// REQ: REQ-LIB-070
// IFACE: docs/05-interfaces/libs.ts#uidToHex
// TBD: TBD-LIB-002
func TestGoTestLibs_IO_UID_WriteBigintHex(t *testing.T) {
	doc := map[string]any{"uid": jsonx.UIDToHex(0xabcdef)}
	text := jsonx.MarshalJSONString(doc)
	if !strings.Contains(text, "\"abcdef\"") {
		t.Fatalf("bigint hex must be written as a lowercase hex string, got %q", text)
	}
	if strings.Contains(text, "0x") {
		t.Fatalf("canonical JSON hex has no 0x prefix: %q", text)
	}
}
