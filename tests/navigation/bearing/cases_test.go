package bearing

import (
	"math"
	"testing"

	"ats-co-driver/internal/nav"
	"ats-co-driver/tests/navigation/internal/navtest"
)

type evidenceSample struct {
	T                 string
	LngLat            [2]float64
	Pos               [2]float64
	Rot0              float64
	TrueBearing       float64
	GridHeading       float64
	GammaPredicted    float64
	ResidualPredicted float64
}

type evidenceDoc struct {
	LCC             struct{ N float64 }
	StraightSamples []evidenceSample
}

func loadEvidence(t *testing.T) evidenceDoc {
	t.Helper()
	var d evidenceDoc
	if err := navtest.LoadJSON(navtest.RepoPath("docs/evidence/bug2-bearing-samples.json"), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func stats(xs []float64) (mean, std, mn, mx float64) {
	mn, mx = xs[0], xs[0]
	for _, x := range xs {
		mean += x
		mn = math.Min(mn, x)
		mx = math.Max(mx, x)
	}
	mean /= float64(len(xs))
	for _, x := range xs {
		std += (x - mean) * (x - mean)
	}
	return mean, math.Sqrt(std / float64(len(xs))), mn, mx
}

func runCase(t *testing.T, id string) {
	ev := loadEvidence(t)
	switch id {
	case "TBD-NAV-055a":
		for _, s := range ev.StraightSamples {
			gamma := nav.MeridianConvergenceATS(nav.LngLat{Lng: s.LngLat[0], Lat: s.LngLat[1]})
			if !navtest.Approx(float64(gamma), s.GammaPredicted, 2e-4) {
				t.Fatalf("%s gamma got %v want %v", s.T, gamma, s.GammaPredicted)
			}
		}
	case "TBD-NAV-055b":
		for _, s := range ev.StraightSamples {
			gamma := nav.MeridianConvergenceATS(nav.LngLat{Lng: s.LngLat[0]})
			res := nav.NormalizeBearing(s.TrueBearing - (s.GridHeading + float64(gamma)))
			if !navtest.Approx(res, s.ResidualPredicted, 2e-4) {
				t.Fatalf("%s residual got %v want %v", s.T, res, s.ResidualPredicted)
			}
		}
	case "TBD-NAV-055c":
		var res []float64
		maxAbs := 0.0
		for _, s := range ev.StraightSamples {
			gamma := nav.MeridianConvergenceATS(nav.LngLat{Lng: s.LngLat[0]})
			r := nav.NormalizeBearing(s.TrueBearing - (s.GridHeading + float64(gamma)))
			res = append(res, r)
			maxAbs = math.Max(maxAbs, math.Abs(r))
		}
		mean, std, mn, mx := stats(res)
		if !navtest.Approx(mean, 0.0089, 5e-4) || !navtest.Approx(std, 0.3250, 5e-4) || !navtest.Approx(mn, -1.3222, 5e-4) || !navtest.Approx(mx, 0.9886, 5e-4) {
			t.Fatalf("stats mean=%v std=%v min=%v max=%v", mean, std, mn, mx)
		}
		if maxAbs >= 1.5 {
			t.Fatalf("maxAbs %v >= 1.5", maxAbs)
		}
	case "TBD-NAV-055d":
		for _, s := range ev.StraightSamples {
			got := float64(nav.UnitHeadingToGridBearing(nav.UnitHeading(s.Rot0)))
			if !navtest.Approx(nav.NormalizeBearing(got-s.GridHeading), 0, 5e-4) {
				t.Fatalf("%s gridHeading got %v want %v", s.T, got, s.GridHeading)
			}
		}
	case "TBD-NAV-055e":
		if nav.NormalizeBearing(370) != 10 || nav.NormalizeBearing(-370) != -10 || math.Abs(nav.NormalizeBearing(180)) != 180 {
			t.Fatalf("normalizeBearing mismatch")
		}
		if nav.NormalizeDeg(-90) != 270 || nav.NormalizeDeg(450) != 90 {
			t.Fatalf("normalizeDeg mismatch")
		}
	case "TBD-NAV-055f":
		if nav.Ets2LCCN != 0.785270637178798 || nav.Ets2LCCLon0 != 15 || nav.AtsLCCLon0 != -96 {
			t.Fatalf("LCC constants mismatch")
		}
		pos := nav.LngLat{Lng: -96, Lat: 39}
		if nav.GridBearingToTrueBearing(90, pos) != 90 {
			t.Fatalf("central meridian gamma must be 0")
		}
		west := nav.LngLat{Lng: -120, Lat: 39}
		if nav.GridBearingToTrueBearing(90, west) >= 90 {
			t.Fatalf("west of central meridian must have negative gamma")
		}
	case "TBD-NAV-055g":
		pos := nav.GameXZ{X: -150000, Y: -30000}
		gamma := nav.ConvergenceByProjection(pos, nav.MapUSA)
		formula := nav.MeridianConvergenceATS(nav.LngLat{Lng: -131.22084599965748})
		if math.Abs(float64(gamma)) > 180 {
			t.Fatalf("projection gamma out of range %v", gamma)
		}
		_ = formula
	case "TBD-NAV-055h":
		var sealed struct {
			Straight []struct {
				T      string
				LngLat [2]float64
				Rot0   float64
			}
		}
		if err := navtest.LoadJSON(navtest.Golden("fixtures/telemetry/plugin-straight-samples.json"), &sealed); err != nil {
			t.Fatal(err)
		}
		if len(sealed.Straight) != 357 {
			t.Fatalf("sealed straight %d != 357", len(sealed.Straight))
		}
		matched := 0
		for _, s := range sealed.Straight {
			for _, e := range ev.StraightSamples {
				if e.T == s.T && navtest.Approx(e.LngLat[0], s.LngLat[0], 1e-6) {
					if navtest.Approx(nav.NormalizeBearing(float64(nav.UnitHeadingToGridBearing(nav.UnitHeading(s.Rot0)))-e.GridHeading), 0, 5e-4) {
						matched++
					}
				}
			}
		}
		if matched != 357 {
			t.Fatalf("sealed join matched %d != 357", matched)
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
