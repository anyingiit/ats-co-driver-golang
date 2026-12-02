package nav

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseUIDHex(s string) (NodeUid, error) {
	if len(s) < 1 || len(s) > 16 {
		return 0, fmt.Errorf("uid must be 1..16 lowercase hex digits: %q", s)
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return 0, fmt.Errorf("uid must be lowercase hex: %q", s)
		}
	}
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return 0, err
	}
	return NodeUid(v), nil
}

func CreateRouteKey(start, end NodeUid, direction Direction, mode Mode, mapKind MapKind) (string, error) {
	if !direction.Valid() {
		return "", fmt.Errorf("bad direction %q", direction)
	}
	if !mode.Valid() {
		return "", fmt.Errorf("bad mode %q", mode)
	}
	if !mapKind.Valid() {
		return "", fmt.Errorf("bad map %q", mapKind)
	}
	return start.Hex() + "-" + end.Hex() + "-" + string(direction) + "-" + string(mode) + "-" + string(mapKind), nil
}

func ParseRouteKey(key string) (RouteKey, error) {
	parts := strings.Split(key, "-")
	if len(parts) != 5 {
		return RouteKey{}, fmt.Errorf("route key must have 5 segments: %q", key)
	}
	start, err := ParseUIDHex(parts[0])
	if err != nil {
		return RouteKey{}, err
	}
	end, err := ParseUIDHex(parts[1])
	if err != nil {
		return RouteKey{}, err
	}
	direction, mode, mapKind := Direction(parts[2]), Mode(parts[3]), MapKind(parts[4])
	if !direction.Valid() {
		return RouteKey{}, fmt.Errorf("bad direction %q", direction)
	}
	if !mode.Valid() {
		return RouteKey{}, fmt.Errorf("bad mode %q", mode)
	}
	if !mapKind.Valid() {
		return RouteKey{}, fmt.Errorf("bad map %q", mapKind)
	}
	return RouteKey{Start: start, End: end, Direction: direction, Mode: mode, Map: mapKind}, nil
}

func AssertValidRouteKey(key string) (RouteKey, error) { return ParseRouteKey(key) }
