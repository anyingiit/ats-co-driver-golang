package base

import (
	. "ats-co-driver/internal/libs/base"
	"reflect"
	"testing"
)

// REQ: REQ-LIB-023
// IFACE: docs/05-interfaces/libs.ts#rotateRight
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Array_RotateRight(t *testing.T) {
	in := []int{1, 2, 3, 4}
	cases := []struct {
		name string
		n    int
		want []int
	}{
		{"spec-example", 1, []int{4, 1, 2, 3}},
		{"positive-values", 2, []int{3, 4, 1, 2}},
		{"negative-values", 3, []int{2, 3, 4, 1}},
		{"zero", 0, []int{1, 2, 3, 4}},
		{"empty-input", 0, []int{1, 2, 3, 4}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RotateRight(in, tc.n)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("rotateRight(%d): got %v want %v", tc.n, got, tc.want)
			}
		})
	}
	mustPanicContains(t, "count", func() { RotateRight(in, -1) })
	mustPanicContains(t, "count", func() { RotateRight(in, 4) })
}

// REQ: REQ-LIB-024
// IFACE: docs/05-interfaces/libs.ts#rotateFromIndex
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Array_RotateFromIndex(t *testing.T) {
	in := []int{1, 2, 3, 4}
	cases := []struct {
		name string
		i    int
		want []int
	}{
		{"spec-example", 1, []int{2, 3, 4, 1}},
		{"positive-values", 2, []int{3, 4, 1, 2}},
		{"negative-values", -1, []int{4, 1, 2, 3}},
		{"zero", 0, []int{1, 2, 3, 4}},
		{"empty-input", 7, []int{4, 1, 2, 3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RotateFromIndex(in, tc.i)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("rotateFromIndex(%d): got %v want %v", tc.i, got, tc.want)
			}
		})
	}
	if got := RotateFromIndex([]int{}, 3); len(got) != 0 {
		t.Fatalf("empty rotateFromIndex: %v", got)
	}
}

// REQ: REQ-LIB-025, REQ-LIB-026
// IFACE: docs/05-interfaces/libs.ts#putIfAbsent, docs/05-interfaces/libs.ts#mapValues
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Map_PutIfAbsentMapValues(t *testing.T) {
	m := map[string]int{}
	if v := PutIfAbsent(m, "a", 1); v != 1 || m["a"] != 1 {
		t.Fatalf("putIfAbsent absent: v=%d m=%v", v, m)
	}
	if v := PutIfAbsent(m, "a", 2); v != 1 || m["a"] != 1 {
		t.Fatalf("putIfAbsent existing must keep value: v=%d m=%v", v, m)
	}
	om := NewOrderedMap[string, int]()
	om.Set("z", 1)
	om.Set("a", 2)
	om.Set("m", 3)
	keys := om.Keys()
	if len(keys) != 3 || keys[0] != "z" || keys[1] != "a" || keys[2] != "m" {
		t.Fatalf("insertion order lost: %v", keys)
	}
	doubled := MapValues(om, func(v int) int { return v * 2 })
	if got := doubled.Values(); !reflect.DeepEqual(got, []int{2, 4, 6}) {
		t.Fatalf("mapValues order/values: %v", got)
	}
	if doubled.Keys()[0] != "z" {
		t.Fatalf("mapValues key order lost: %v", doubled.Keys())
	}
}

// REQ: REQ-LIB-027
// IFACE: docs/05-interfaces/libs.ts#areSetsEqual
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Set_AreSetsEqual(t *testing.T) {
	cases := []struct {
		name string
		a, b Set[int]
		want bool
	}{
		{"spec-example", NewSet(1, 2), NewSet(2, 1), true},
		{"positive-values", NewSet(1, 2, 3), NewSet(1, 2), false},
		{"negative-values", NewSet(1), NewSet(2), false},
		{"zero", NewSet[int](), NewSet[int](), true},
		{"empty-input", Set[int]{}, Set[int]{}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := AreSetsEqual(tc.a, tc.b); got != tc.want {
				t.Fatalf("areSetsEqual: got %v want %v", got, tc.want)
			}
		})
	}
}

// REQ: REQ-LIB-028
// IFACE: docs/05-interfaces/libs.ts#rotateRight
// TBD: TBD-LIB-011
func TestGoTestLibs_Base_Array_ReferenceAndOrderSemantics(t *testing.T) {
	in := []int{1, 2, 3}
	rot := RotateRight(in, 1)
	if rot[0] != 3 {
		t.Fatalf("rotateRight result: %v", rot)
	}
	rot[0] = 99
	if in[0] != 1 {
		t.Fatalf("rotateRight must return a new slice; input mutated: %v", in)
	}
	mustPanicContains(t, "count", func() { RotateRight([]int{}, 0) })
	om := NewOrderedMap[string, int]()
	om.Set("a", 1)
	_ = MapValues(om, func(v int) int { return v + 100 })
	if v, _ := om.Get("a"); v != 1 {
		t.Fatalf("source ordered map mutated: %d", v)
	}
}
