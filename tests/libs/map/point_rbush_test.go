package maplibs

import (
	"testing"

	libsmap "ats-co-driver/internal/libs/map"
)

type testPoint struct {
	ID   string
	X, Y float64
}

func testPoints() []testPoint {
	return []testPoint{
		{"a", 0, 0}, {"b", 10, 0}, {"c", 0, 10}, {"d", 5, 5}, {"e", 100, 100},
	}
}

// REQ: REQ-MAP-026
// IFACE: docs/05-interfaces/map-data.ts#PointSpatialIndex
// TBD: TBD-MAP-026a
func TestGoTestLibs_Map_PointRBush_FindClosest(t *testing.T) {
	idx := libsmap.NewPointRBush(testPoints(), func(p testPoint) (float64, float64) { return p.X, p.Y })
	got, ok := idx.FindClosest(9, 1, 0, nil)
	if !ok || got.ID != "b" {
		t.Fatalf("findClosest = %+v,%v want b", got, ok)
	}
	got, ok = idx.FindClosest(9, 1, 0, func(p testPoint) bool { return p.ID != "b" })
	if !ok || got.ID != "d" {
		t.Fatalf("findClosest with predicate = %+v,%v want d", got, ok)
	}
	if _, ok := idx.FindClosest(1000, 1000, 1, nil); ok {
		t.Fatal("radius-bounded findClosest should return none")
	}
}

// REQ: REQ-MAP-026
// IFACE: docs/05-interfaces/map-data.ts#PointSpatialIndex
// TBD: TBD-MAP-026a
func TestGoTestLibs_Map_PointRBush_FindAllRadiusMaxPredicate(t *testing.T) {
	idx := libsmap.NewPointRBush(testPoints(), func(p testPoint) (float64, float64) { return p.X, p.Y })
	got, err := idx.FindAll(0, 0, 20, 10, nil)
	if err != nil || len(got) != 4 || got[0].ID != "a" {
		t.Fatalf("findAll radius=20 = %+v,%v want 4 items starting at a", got, err)
	}
	got, err = idx.FindAll(0, 0, 20, 2, nil)
	if err != nil || len(got) != 2 {
		t.Fatalf("maxResults=2 -> %d items", len(got))
	}
	got, err = idx.FindAll(0, 0, 20, 10, func(p testPoint) bool { return p.X > 0 })
	if err != nil || len(got) != 2 || got[0].ID != "d" || got[1].ID != "b" {
		t.Fatalf("predicate filter = %+v", got)
	}
	if _, err := idx.FindAll(0, 0, 0, 10, nil); err == nil {
		t.Fatal("radius<=0 must error")
	}
	if _, err := idx.FindAll(0, 0, 10, 0, nil); err == nil {
		t.Fatal("maxResults<=0 must error")
	}
}

// REQ: REQ-MAP-026
// IFACE: docs/05-interfaces/map-data.ts#PointSpatialIndex
// TBD: TBD-MAP-026a
func TestGoTestLibs_Map_PointRBush_DeterministicOrder(t *testing.T) {
	pts := []testPoint{{"first", 10, 0}, {"second", 10, 0}, {"third", 10, 0}}
	idx := libsmap.NewPointRBush(pts, func(p testPoint) (float64, float64) { return p.X, p.Y })
	want := []string{"first", "second", "third"}
	for run := 0; run < 3; run++ {
		got, err := idx.FindAll(0, 0, 20, 3, nil)
		if err != nil {
			t.Fatalf("findAll: %v", err)
		}
		for i := range want {
			if got[i].ID != want[i] {
				t.Fatalf("run %d order = %v, want %v (stable distance ties)", run, got, want)
			}
		}
	}
}
