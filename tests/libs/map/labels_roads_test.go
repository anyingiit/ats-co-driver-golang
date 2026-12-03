package maplibs

import (
	"testing"

	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
)

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map-data.ts#DealerLabel
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_Labels_DealerLabel(t *testing.T) {
	cases := map[string]string{
		"model/dealer/truck_dealer/truck_dealer_mb.ppd":          "Mercedes-Benz",
		"model/dealer/truck_dealer/truck_dealer_westernstar.ppd": "Western Star",
		"model/dealer/truck_dealer/truck_dealer_daf.ppd":         "DAF",
		"model/dealer/truck_dealer/freightliner/truck.ppd":       "Freightliner",
	}
	for path, want := range cases {
		got, err := libsmap.ToDealerLabel(path)
		if err != nil || got != want {
			t.Fatalf("toDealerLabel(%q) = %q,%v want %q", path, got, err, want)
		}
	}
	if _, err := libsmap.ToDealerLabel("model/panorama/x.ppd"); err == nil {
		t.Fatal("non-dealer path must error")
	}
	if _, err := libsmap.ToDealerLabel("model/truck_dealer/truck_dealer_tesla.ppd"); err == nil {
		t.Fatal("unknown dealer must error")
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map-data.ts#BranchSuffix
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_Labels_BranchSuffix(t *testing.T) {
	if got, ok := libsmap.GetBranchSuffix("asu_car_exp"); !ok || got != "export facility" {
		t.Fatalf("branch suffix = %q,%v want export facility", got, ok)
	}
	if _, ok := libsmap.GetBranchSuffix("no_such_company"); ok {
		t.Fatal("unknown company token must not have a suffix")
	}
}

func laneLook(left, right []string) *mapdata.RoadLook {
	return &mapdata.RoadLook{Token: "test", LanesLeft: left, LanesRight: right}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map-data.ts#RoadType
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_Roads_GetRoadType(t *testing.T) {
	cases := []struct {
		look *mapdata.RoadLook
		want libsmap.RoadType
	}{
		{laneLook(nil, nil), libsmap.RoadTypeLocal},
		{laneLook([]string{"freeway"}, nil), libsmap.RoadTypeFreeway},
		{laneLook([]string{"motorway", "left"}, nil), libsmap.RoadTypeFreeway},
		{laneLook([]string{"divided"}, []string{"right"}), libsmap.RoadTypeDivided},
		{laneLook([]string{"expressway"}, nil), libsmap.RoadTypeDivided},
		{laneLook([]string{"slow_road"}, nil), libsmap.RoadTypeLocal},
		{laneLook([]string{"tram"}, nil), libsmap.RoadTypeTram},
		{laneLook([]string{"train"}, nil), libsmap.RoadTypeTrain},
		{laneLook([]string{"rail"}, nil), libsmap.RoadTypeUnknown},
	}
	for _, tc := range cases {
		if got := libsmap.GetRoadType(tc.look); got != tc.want {
			t.Fatalf("getRoadType(%v) = %q want %q", tc.look, got, tc.want)
		}
	}
}

// REQ: REQ-MAP-047
// IFACE: docs/05-interfaces/map-data.ts#LaneSpeedClass
// TBD: TBD-MAP-047
func TestGoTestLibs_Map_Roads_LaneSpeedClass(t *testing.T) {
	cases := []struct {
		look *mapdata.RoadLook
		want libsmap.LaneSpeedClass
	}{
		{laneLook([]string{"freeway"}, nil), libsmap.LaneSpeedClassFreeway},
		{laneLook([]string{"motorway"}, nil), libsmap.LaneSpeedClassMotorway},
		{laneLook([]string{"expressway"}, nil), libsmap.LaneSpeedClassExpressway},
		{laneLook([]string{"divided"}, nil), libsmap.LaneSpeedClassDividedRoad},
		{laneLook([]string{"slow_road"}, nil), libsmap.LaneSpeedClassSlowRoad},
		{laneLook([]string{"local"}, nil), libsmap.LaneSpeedClassLocalRoad},
	}
	for _, tc := range cases {
		if got := libsmap.GetLaneSpeedClass(tc.look); got != tc.want {
			t.Fatalf("getLaneSpeedClass(%v) = %q want %q", tc.look, got, tc.want)
		}
	}
}
