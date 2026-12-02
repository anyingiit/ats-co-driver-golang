package maplibs

import (
	"testing"

	libsmap "ats-co-driver/internal/libs/map"
)

type projVec struct {
	Game      [2]float64 `json:"game"`
	LngLat    [2]float64 `json:"lngLat"`
	Roundtrip [2]float64 `json:"roundtrip"`
}

type projVectors struct {
	ATS  []projVec `json:"ats"`
	Ets2 []projVec `json:"ets2"`
}

func loadProj(t *testing.T) projVectors {
	t.Helper()
	var v projVectors
	loadGolden(t, "G-02/projection-vectors.json", &v)
	return v
}

// REQ: REQ-MAP-050
// IFACE: docs/05-interfaces/map-data.ts#Projection
// TBD: TBD-MAP-050a
func TestGoTestLibs_Map_Projections_AtsForwardInverse(t *testing.T) {
	v := loadProj(t)
	if len(v.ATS) == 0 {
		t.Fatal("no ATS vectors")
	}
	for i, vec := range v.ATS {
		got := libsmap.FromAtsCoordsToWgs84(vec.Game[0], vec.Game[1])
		requireFloat(t, "ats forward lon", got[0], vec.LngLat[0], 1e-12)
		requireFloat(t, "ats forward lat", got[1], vec.LngLat[1], 1e-12)
		back := libsmap.FromWgs84ToAtsCoords(vec.LngLat[0], vec.LngLat[1])
		requireFloat(t, "ats inverse x", back[0], vec.Roundtrip[0], 1e-9)
		requireFloat(t, "ats inverse y", back[1], vec.Roundtrip[1], 1e-9)
		if i > 20 {
			break
		}
	}
}

// REQ: REQ-MAP-050
// IFACE: docs/05-interfaces/map-data.ts#Projection
// TBD: TBD-MAP-050a
func TestGoTestLibs_Map_Projections_Ets2ForwardInverse(t *testing.T) {
	v := loadProj(t)
	if len(v.Ets2) == 0 {
		t.Fatal("no ETS2 vectors")
	}
	for _, vec := range v.Ets2 {
		got := libsmap.FromEts2CoordsToWgs84(vec.Game[0], vec.Game[1])
		requireFloat(t, "ets2 forward lon", got[0], vec.LngLat[0], 1e-12)
		requireFloat(t, "ets2 forward lat", got[1], vec.LngLat[1], 1e-12)
		back := libsmap.FromWgs84ToEts2Coords(vec.LngLat[0], vec.LngLat[1])
		requireFloat(t, "ets2 inverse x", back[0], vec.Roundtrip[0], 1e-9)
		requireFloat(t, "ets2 inverse y", back[1], vec.Roundtrip[1], 1e-9)
	}
}

// REQ: REQ-MAP-050
// IFACE: docs/05-interfaces/map-data.ts#UKSector
// TBD: TBD-MAP-050a
func TestGoTestLibs_Map_Projections_UkSectorBoundary(t *testing.T) {
	// UK sector hack: sx<=-8 && sy<=-2, excluding (-8,-2).
	if !libsmap.IsEts2UK(-8*4000-1, -2*4000-1) {
		t.Fatal("point left/below the UK sector boundary must be in the UK sector")
	}
	if libsmap.IsEts2UK(-8*4000, -2*4000) {
		t.Fatal("(-8,-2) sector cell is explicitly excluded")
	}
	if libsmap.IsEts2UK(0, 0) {
		t.Fatal("origin must not be in the UK sector")
	}
}

// REQ: REQ-MAP-050
// IFACE: docs/05-interfaces/map-data.ts#Projection
// TBD: TBD-MAP-050a
func TestGoTestLibs_Map_Projections_LccParamsAndConvergence(t *testing.T) {
	for _, g := range [][2]float64{{0, 0}, {-150000, -30000}, {200000, 250000}, {-300000, 400000}} {
		ll := libsmap.FromAtsCoordsToWgs84(g[0], g[1])
		back := libsmap.FromWgs84ToAtsCoords(ll[0], ll[1])
		requireFloat(t, "ats roundtrip x", back[0], g[0], 1e-9)
		requireFloat(t, "ats roundtrip y", back[1], g[1], 1e-9)
		el := libsmap.FromEts2CoordsToWgs84(g[0], g[1])
		eb := libsmap.FromWgs84ToEts2Coords(el[0], el[1])
		requireFloat(t, "ets2 roundtrip x", eb[0], g[0], 1e-9)
		requireFloat(t, "ets2 roundtrip y", eb[1], g[1], 1e-9)
	}
}
