package io

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/mapdata"
)

type jsnumVectors struct {
	ToFixed []struct {
		Value    string `json:"value"`
		Digits   int    `json:"digits"`
		Expected string `json:"expected"`
	} `json:"toFixed"`
	ToString []struct {
		Value    string `json:"value"`
		Expected string `json:"expected"`
	} `json:"toString"`
	Special []struct {
		Value    string `json:"value"`
		ToFixed2 string `json:"toFixed2"`
	} `json:"special"`
}

func loadJSNum(t *testing.T) jsnumVectors {
	t.Helper()
	var v jsnumVectors
	loadGolden(t, "G-01/jsnum-vectors.json", &v)
	return v
}

// REQ: REQ-LIB-008
// IFACE: docs/05-interfaces/libs.ts#JsonValue
// TBD: TBD-LIB-006
func TestGoTestLibs_IO_Format_JsonNumberFormat(t *testing.T) {
	v := loadJSNum(t)
	if len(v.ToString) == 0 {
		t.Fatalf("no toString vectors")
	}
	for _, vec := range v.ToString {
		x, err := strconv.ParseFloat(vec.Value, 64)
		if err != nil {
			t.Fatalf("bad value %q: %v", vec.Value, err)
		}
		if got := jsonx.NumberToString(x); got != vec.Expected {
			t.Fatalf("NumberToString(%s) = %q, want %q", vec.Value, got, vec.Expected)
		}
	}
}

// REQ: REQ-LIB-071
// IFACE: docs/05-interfaces/libs.ts#TO_FIXED_2_GOLDEN
// TBD: TBD-LIB-024
func TestGoTestLibs_IO_Format_ToFixedGolden(t *testing.T) {
	v := loadJSNum(t)
	if len(v.ToFixed) != 100 {
		t.Fatalf("toFixed vector count = %d, want 100", len(v.ToFixed))
	}
	for _, vec := range v.ToFixed {
		x, err := strconv.ParseFloat(vec.Value, 64)
		if err != nil {
			t.Fatalf("bad value %q: %v", vec.Value, err)
		}
		if got := jsonx.ToFixed(x, vec.Digits); got != vec.Expected {
			t.Fatalf("ToFixed(%s,%d) = %q, want %q", vec.Value, vec.Digits, got, vec.Expected)
		}
	}
	for _, sp := range v.Special {
		if sp.Value == "NaN" {
			if got := jsonx.ToFixed(math.NaN(), 2); got != sp.ToFixed2 {
				t.Fatalf("ToFixed(NaN,2) = %q, want %q", got, sp.ToFixed2)
			}
		}
	}
}

// REQ: REQ-LIB-067
// IFACE: docs/05-interfaces/libs.ts#writeGraphFile
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_Format_TwoDecimalPreserve(t *testing.T) {
	g := &mapdata.GraphData{Nodes: []mapdata.GraphNode{
		{UID: 1, Neighbors: mapdata.Neighbors{Forward: []*mapdata.Neighbor{
			{NodeUID: 2, Distance: 1.23456, Duration: 10.835023632882404, Direction: "forward", DlcGuard: 0},
			{NodeUID: 3, Distance: 12.5, Duration: 2, Direction: "forward", DlcGuard: 0},
		}}},
	}}
	path := writeTempFile(t, "graph.json", nil)
	if err := mapdata.WriteGraphFile(path, g); err != nil {
		t.Fatalf("write graph: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.Contains(text, "\"distance\": 1.23") {
		t.Fatalf("distance must be rounded to 2dp (toFixed), got %s", text)
	}
	if !strings.Contains(text, "\"distance\": 12.5") {
		t.Fatalf("distance 12.5 must stay 12.5, got %s", text)
	}
	if !strings.Contains(text, "\"duration\": 10.835023632882404") {
		t.Fatalf("duration must NOT be rounded, got %s", text)
	}
}
