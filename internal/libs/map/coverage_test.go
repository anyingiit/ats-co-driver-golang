package libsmap

import (
	"math"
	"testing"

	"ats-co-driver/internal/mapdata"
)

// TestInternalLibsMapCoverage_WhiteBox reaches package-internal branches that
// no exported call path can exercise: the (currently empty) branchNoSuffix
// table, the short-vector angle guard and the edgeCost default arm.
func TestInternalLibsMapCoverage_WhiteBox(t *testing.T) {
	// branchNoSuffix is an intentionally empty table today; seed it to exercise
	// the explicit no-suffix branch without changing production behaviour.
	branchNoSuffix["cov_no_suffix"] = struct{}{}
	defer delete(branchNoSuffix, "cov_no_suffix")
	if suffix, ok := GetBranchSuffix("cov_no_suffix"); ok || suffix != "" {
		t.Fatalf("no-suffix token = %q,%v want empty,false", suffix, ok)
	}
	if suffix, ok := GetBranchSuffix("not_a_known_token"); ok || suffix != "" {
		t.Fatalf("unknown token = %q,%v want empty,false", suffix, ok)
	}
	if suffix, ok := GetBranchSuffix("asu_car_exp"); !ok || suffix != "export facility" {
		t.Fatalf("known suffix token = %q,%v", suffix, ok)
	}

	if got := angleBetweenVectors(nil, [][2]float64{{0, 0}, {1, 1}}); got != 0 {
		t.Fatalf("angleBetweenVectors(empty first) = %v want 0", got)
	}
	if got := angleBetweenVectors([][2]float64{{0, 0}}, [][2]float64{{0, 0}, {1, 0}}); got != 0 {
		t.Fatalf("angleBetweenVectors(short first) = %v want 0", got)
	}
	if got := angleBetweenVectors([][2]float64{{0, 0}, {1, 0}}, nil); got != 0 {
		t.Fatalf("angleBetweenVectors(empty last) = %v want 0", got)
	}

	if got := edgeCost(Mode("bogus"), &mapdata.Neighbor{Distance: 1, Duration: 2}); !math.IsInf(got, 1) {
		t.Fatalf("edgeCost(bogus) = %v want +Inf", got)
	}
}
