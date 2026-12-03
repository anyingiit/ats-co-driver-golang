package libsmap

import "ats-co-driver/internal/mapdata"

// RoadType is the road classification derived from lane strings (REQ-MAP-006).
type RoadType string

const (
	RoadTypeFreeway    RoadType = "freeway"
	RoadTypeDivided    RoadType = "divided"
	RoadTypeLocal      RoadType = "local"
	RoadTypeTrain      RoadType = "train"
	RoadTypeTram       RoadType = "tram"
	RoadTypeNoVehicles RoadType = "no_vehicles"
	RoadTypeUnknown    RoadType = "unknown"
)

// LaneSpeedClass is the lane speed classification (REQ-MAP-047).
type LaneSpeedClass string

const (
	LaneSpeedClassLocalRoad   LaneSpeedClass = "localRoad"
	LaneSpeedClassDividedRoad LaneSpeedClass = "dividedRoad"
	LaneSpeedClassFreeway     LaneSpeedClass = "freeway"
	LaneSpeedClassExpressway  LaneSpeedClass = "expressway"
	LaneSpeedClassMotorway    LaneSpeedClass = "motorway"
	LaneSpeedClassSlowRoad    LaneSpeedClass = "slowRoad"
)

func allLanes(look *mapdata.RoadLook) []string {
	out := make([]string, 0, len(look.LanesLeft)+len(look.LanesRight))
	out = append(out, look.LanesLeft...)
	out = append(out, look.LanesRight...)
	return out
}

// GetRoadType derives the road type from a road look's lane strings.
func GetRoadType(look *mapdata.RoadLook) RoadType {
	lanes := allLanes(look)
	if len(lanes) == 0 {
		return RoadTypeLocal
	}
	has := func(sub string) bool {
		for _, l := range lanes {
			if containsStr(l, sub) {
				return true
			}
		}
		return false
	}
	switch {
	case has("freeway") || has("motorway"):
		return RoadTypeFreeway
	case has("divided") || has("expressway"):
		return RoadTypeDivided
	case has("local") || has("no_vehicles") || has("side_road") || has("slow_road"):
		return RoadTypeLocal
	case has("tram"):
		return RoadTypeTram
	case has("train"):
		return RoadTypeTrain
	default:
		return RoadTypeUnknown
	}
}

// GetLaneSpeedClass derives the lane speed class from a road look's lane strings.
func GetLaneSpeedClass(look *mapdata.RoadLook) LaneSpeedClass {
	lanes := allLanes(look)
	has := func(sub string) bool {
		for _, l := range lanes {
			if containsStr(l, sub) {
				return true
			}
		}
		return false
	}
	switch {
	case has("freeway"):
		return LaneSpeedClassFreeway
	case has("motorway"):
		return LaneSpeedClassMotorway
	case has("expressway"):
		return LaneSpeedClassExpressway
	case has("divided"):
		return LaneSpeedClassDividedRoad
	case has("slow_road"):
		return LaneSpeedClassSlowRoad
	default:
		return LaneSpeedClassLocalRoad
	}
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
