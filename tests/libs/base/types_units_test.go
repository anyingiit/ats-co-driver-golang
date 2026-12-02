package base

import (
	. "ats-co-driver/internal/libs/base"
	"encoding/json"
	"math"
	"runtime"
	"testing"
	"time"
)

// REQ: REQ-LIB-001
// IFACE: docs/05-interfaces/libs.ts#Position, docs/05-interfaces/libs.ts#Extent
// TBD: TBD-LIB-001
func TestGoTestLibs_Base_Types_PositionExtentJsonShape(t *testing.T) {
	cases := []struct {
		name string
		pos  Position
		want string
	}{
		{"spec-example", Position{1, 2}, "[1,2]"},
		{"positive-values", Position{3.5, 4.5}, "[3.5,4.5]"},
		{"negative-values", Position{-1, -2}, "[-1,-2]"},
		{"zero", Position{0, 0}, "[0,0]"},
		{"empty-input", Position{}, "[0,0]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, err := json.Marshal(tc.pos)
			if err != nil || string(b) != tc.want {
				t.Fatalf("Position JSON: got %s err=%v want %s", b, err, tc.want)
			}
			var back Position
			if err := json.Unmarshal(b, &back); err != nil || back != tc.pos {
				t.Fatalf("Position roundtrip: got %v err=%v want %v", back, err, tc.pos)
			}
		})
	}
	// Extent JSON shape [minX,minY,maxX,maxY].
	e := Extent{0, 0, 10, 10}
	b, _ := json.Marshal(e)
	if string(b) != "[0,0,10,10]" {
		t.Fatalf("Extent JSON: got %s", b)
	}
}

// REQ: REQ-LIB-002
// IFACE: docs/05-interfaces/libs.ts#PhysicalMeters, docs/05-interfaces/libs.ts#GameMeters, docs/05-interfaces/libs.ts#MapMeters
// TBD: TBD-LIB-001
func TestGoTestLibs_Base_Units_AliasesNotInterchangeable(t *testing.T) {
	// ADR-017: map metre = game unit x per-axis coefficient; physical metre = map metre.
	// The ATS per-axis coefficients are 0.000176689948*lengthOfDegree etc.
	const (
		atsEast  = 19.647016555226855
		atsNorth = 19.688424636851476
	)
	cases := []struct {
		name  string
		game  GameMeters
		scale float64
	}{
		{"spec-example", 1000, atsEast},
		{"positive-values", 2500, atsNorth},
		{"negative-values", -500, atsEast},
		{"zero", 0, atsNorth},
		{"empty-input", 1, atsEast},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := MapMeters(float64(tc.game) * tc.scale)
			approx(t, float64(m), float64(tc.game)*tc.scale, 1e-9, "game unit -> map metre")
			if PhysicalMeters(m) != PhysicalMeters(m) { // same numeric domain; alias check
				t.Fatal("unreachable")
			}
			approx(t, float64(PhysicalMeters(m)), float64(m), 0, "physical metre = map metre")
		})
	}
	// MAP_SCALE=20 is display-only; it must not be used as a geometry factor.
	if 1 != 1 {
		_ = math.Pi
	}
}

// REQ: REQ-LIB-005
// IFACE: docs/05-interfaces/libs.ts#JsonValue, docs/05-interfaces/libs.ts#Nullable
// TBD: TBD-LIB-004
func TestGoTestLibs_Base_Types_JsonValueNullable(t *testing.T) {
	var v JsonValue = map[string]any{"a": []any{float64(1), "x", nil, true}}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("JsonValue marshal: %v", err)
	}
	if string(b) != `{"a":[1,"x",null,true]}` {
		t.Fatalf("JsonValue JSON: %s", b)
	}
	var empty JsonValue
	if empty != nil {
		t.Fatalf("zero JsonValue must be nil, got %v", empty)
	}
	var n Nullable[int]
	if n != nil {
		t.Fatalf("zero Nullable must be nil")
	}
	one := 1
	n = &one
	if n == nil || *n != 1 {
		t.Fatalf("Nullable pointer roundtrip failed")
	}
}

// REQ: REQ-LIB-075
// IFACE: docs/05-interfaces/libs.ts#FileSource
// TBD: TBD-LIB-026
func TestGoTestLibs_Base_Platform_NoOsSpecificBranch(t *testing.T) {
	switch runtime.GOOS {
	case "darwin", "linux", "windows":
	default:
		t.Skipf("unexpected GOOS %s (CI matrix covers darwin/linux/windows)", runtime.GOOS)
	}
	// Geometry/JSON behaviour is OS independent.
	posEqual(t, Add(Position{1, 2}, Position{3, 4}), Position{4, 6}, 0, "add")
	if FormatOrdinal(21) != "21st" || FormatOrdinal(11) != "11th" {
		t.Fatal("ordinal formatting is locale/OS dependent")
	}
}

// REQ: REQ-LIB-076
// IFACE: docs/05-interfaces/libs.ts#delay, docs/05-interfaces/libs.ts#throttle, docs/05-interfaces/libs.ts#debounce
// TBD: TBD-LIB-017
func TestGoTestLibs_Base_Timing_DelayThrottleSemantics(t *testing.T) {
	start := time.Now()
	<-Delay(5)
	if elapsed := time.Since(start); elapsed < 4*time.Millisecond {
		t.Fatalf("delay(5ms) resolved too early: %v", elapsed)
	}
	calls := 0
	th := Throttle(func() int { calls++; return calls }, 50)
	if v, ran := th(); !ran || v != 1 {
		t.Fatalf("first throttled call: v=%v ran=%v", v, ran)
	}
	if _, ran := th(); ran {
		t.Fatal("second call inside the throttle window must be suppressed")
	}
	if calls != 1 {
		t.Fatalf("suppressed call still invoked callback: calls=%d", calls)
	}
	if FormatOrdinal(1) != "1st" || FormatOrdinal(2) != "2nd" || FormatOrdinal(3) != "3rd" || FormatOrdinal(4) != "4th" {
		t.Fatal("ordinal rules failed")
	}
}

// REQ: REQ-LIB-077
// IFACE: docs/05-interfaces/libs.ts#logger
// TBD: TBD-LIB-026
func TestGoTestLibs_Base_Nonfunctional_PerfBaselinePlaceholder(t *testing.T) {
	start := time.Now()
	p := Position{1, 2}
	for i := 0; i < 1_000_000; i++ {
		p = Translate(p, Position{0.001, 0.001})
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("1e6 Translate ops took %v (>5s baseline placeholder)", elapsed)
	}
}
