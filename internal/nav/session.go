package nav

import (
	"fmt"
	"math"
	"sort"
)

type Stop struct {
	Kind   string
	Name   string
	LngLat LngLat
	Index  int
}

type RouteProgress struct {
	Remaining           float64
	ToNext              float64
	NextIndex           int
	Progress            float64
	OffRoute            bool
	RemainingGameMeters float64
}

func ComputeProgress(line []LngLat, truck LngLat) RouteProgress {
	if len(line) < 2 {
		return RouteProgress{OffRoute: true}
	}
	idx, off := CalculateLocation(line, truck)
	var remaining, toNext float64
	for i := 1; i < len(line); i++ {
		remaining += DistanceMeters(line[i-1], line[i])
	}
	for i := idx + 1; i < len(line); i++ {
		toNext += DistanceMeters(line[i-1], line[i])
	}
	progress := 0.0
	if remaining > 0 {
		progress = 1 - (toNext+DistanceMeters(truck, line[idx]))/remaining
	}
	return RouteProgress{Remaining: remaining, ToNext: toNext, NextIndex: idx + 1, Progress: math.Max(0, math.Min(1, progress)), OffRoute: off > OFF_ROUTE_M}
}

type StopOrdering struct{}

func OrderStops(stops []Stop, line []LngLat) []Stop {
	out := append([]Stop{}, stops...)
	sort.SliceStable(out, func(i, j int) bool {
		idxI, _ := CalculateLocation(line, out[i].LngLat)
		idxJ, _ := CalculateLocation(line, out[j].LngLat)
		if idxI != idxJ {
			return idxI < idxJ
		}
		return out[i].Name < out[j].Name
	})
	return out
}

type TripPlan struct {
	Stops    []Stop
	DriveMin float64
	WaitMin  float64
	StopMin  float64
	TotalMin float64
}

func PlanTrip(stops []Stop, driveMin, waitMin, stopMin float64) TripPlan {
	return TripPlan{Stops: append([]Stop{}, stops...), DriveMin: driveMin, WaitMin: waitMin, StopMin: stopMin, TotalMin: driveMin + waitMin + stopMin}
}

func CalibrateEta(current, navTimeGameSeconds, ours float64) float64 {
	if navTimeGameSeconds <= 0 || ours <= 0 {
		return current
	}
	ratio := (navTimeGameSeconds / 60) / ours
	if ratio < 0.4 || ratio > 2.5 {
		return current
	}
	return 0.9 + 0.1*ratio
}

type TimeZoneInfo struct {
	Shift int
	Abbr  string
}

func ResolveLocalShift(offsetMinutes float64) TimeZoneInfo {
	shift := 0
	if offsetMinutes > 0 {
		shift = int(offsetMinutes/60 + 0.5)
	}
	return TimeZoneInfo{Shift: shift, Abbr: fmt.Sprintf("UTC%+d", shift)}
}

func LocalShiftFromGameMinutes(gameMinutes float64) TimeZoneInfo {
	// game clock is ~20x real time; local shift is whole hours relative to base TZ.
	return ResolveLocalShift(gameMinutes * 60 / MAP_SCALE)
}

type DeliveryTiming struct {
	Now    float64
	Due    float64
	DueIn  float64
	Status string
}

func ComputeDeliveryTiming(now, due float64) DeliveryTiming {
	dueIn := due - now
	status := "on-time"
	if dueIn < 0 {
		status = "late"
	} else if dueIn < 30 {
		status = "soon"
	}
	return DeliveryTiming{Now: now, Due: due, DueIn: dueIn, Status: status}
}

type RestSettings struct {
	Enabled      bool
	ThresholdMin float64
	Prefer       string
	PlanOnRoute  bool
}

type RestPlan struct {
	Type   string
	Name   string
	EtaMin float64
	Detail string
	Reason string
	LngLat LngLat
}

func ComputeRestPlan(remainingMin float64, settings RestSettings) (RestPlan, bool) {
	if !settings.Enabled {
		return RestPlan{}, false
	}
	threshold := settings.ThresholdMin
	if threshold == 0 {
		threshold = 120
	}
	if remainingMin >= threshold {
		return RestPlan{Type: "spare", Detail: "enough driving time", Reason: "threshold"}, true
	}
	return RestPlan{Type: "required", Name: "Rest stop", EtaMin: remainingMin, Detail: "rest required", Reason: "threshold"}, true
}

func FormatMinutes(m float64) string {
	if m < 1 {
		return "<1 min"
	}
	return fmt.Sprintf("%d min", int(m+0.5))
}

func RealWaitText(gameMin float64) string {
	if gameMin <= 0 {
		return ""
	}
	return fmt.Sprintf("wait %s", FormatMinutes(gameMin))
}

func TripProgress(total, left float64) float64 {
	if total <= 0 {
		return 1
	}
	v := 1 - left/total
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func JobProgress(plannedM, leftM float64) float64 { return TripProgress(plannedM, leftM) }

func IsOffRoute(offRouteSinceMillis int64) bool { return offRouteSinceMillis > 0 }

type ActiveRoute struct {
	Key    RouteKey
	Points []LngLat
	Steps  []RouteStep
}

type NavigationSession struct {
	Active              *ActiveRoute
	OffRouteSinceMillis int64
}

func NewNavigationSession() *NavigationSession { return &NavigationSession{} }

func (s *NavigationSession) SetRoute(key RouteKey, points []LngLat, steps []RouteStep) {
	s.Active = &ActiveRoute{Key: key, Points: points, Steps: steps}
	s.OffRouteSinceMillis = 0
}

func (s *NavigationSession) ClearRoute() { s.Active = nil; s.OffRouteSinceMillis = 0 }

func (s *NavigationSession) HasRoute() bool { return s.Active != nil && len(s.Active.Steps) > 0 }

func (s *NavigationSession) HandleTelemetry(truck LngLat) RouteProgress {
	if s.Active == nil {
		return RouteProgress{OffRoute: true}
	}
	p := ComputeProgress(s.Active.Points, truck)
	if p.OffRoute {
		s.OffRouteSinceMillis += 1000
	} else {
		s.OffRouteSinceMillis = 0
	}
	return p
}
