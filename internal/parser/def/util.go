package def

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"

	"ats-co-driver/internal/parser/logger"
)

// json accessors over the def-local SII value tree.

func asObject(v any) *jsonObject {
	if o, ok := v.(*jsonObject); ok {
		return o
	}
	return nil
}

func asArray(v any) []any {
	if a, ok := v.([]any); ok {
		return a
	}
	return nil
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func asOptionalString(v any) (string, bool) {
	if s, ok := v.(string); ok {
		return s, true
	}
	return "", false
}

func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case uint64:
		return float64(n), true
	}
	return 0, false
}

func asOptionalFloat(v any) (float64, bool) { return asFloat(v) }

func asOptionalUint64(v any) (uint64, bool) {
	switch n := v.(type) {
	case uint64:
		return n, true
	case float64:
		if n < 0 || n != math.Trunc(n) {
			return 0, false
		}
		return uint64(n), true
	}
	return 0, false
}

// asFloatList reads an array of numbers (SII number arrays / number tuples).
func asFloatList(v any) []float64 {
	arr := asArray(v)
	out := make([]float64, 0, len(arr))
	for _, item := range arr {
		f, ok := asFloat(item)
		if !ok {
			continue
		}
		out = append(out, f)
	}
	return out
}

func asFloatTuple(v any) ([3]float64, bool) {
	arr := asArray(v)
	if len(arr) != 3 {
		return [3]float64{}, false
	}
	var out [3]float64
	for i := 0; i < 3; i++ {
		f, ok := asFloat(arr[i])
		if !ok {
			return [3]float64{}, false
		}
		out[i] = f
	}
	return out, true
}

func asStringList(v any) []string {
	arr := asArray(v)
	if arr == nil {
		if s, ok := v.(string); ok {
			return []string{s}
		}
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// singleEntry returns the only entry of a pattern record (REQ-PARSER-DEF-005).
func singleEntry(obj *jsonObject) (string, *jsonObject, error) {
	if obj == nil || obj.Len() != 1 {
		n := 0
		if obj != nil {
			n = obj.Len()
		}
		return "", nil, fmt.Errorf("expected exactly one entry, got %d", n)
	}
	key := obj.Keys()[0]
	value := asObject(obj.values[key])
	if value == nil {
		return "", nil, fmt.Errorf("entry %q is not an object", key)
	}
	return key, value, nil
}

// tokenPart returns the nth dot-separated segment of an SII reference key.
func tokenPart(key string, n int) (string, error) {
	parts := strings.Split(key, ".")
	if len(parts) <= n || parts[n] == "" {
		return "", fmt.Errorf("invalid token reference %q", key)
	}
	return parts[n], nil
}

// jsRound implements ECMAScript Math.round semantics (ties toward +Inf).
func jsRound(v float64) float64 { return math.Floor(v + 0.5) }

// jsToFixed2 rounds to 2 decimals like Number((x).toFixed(2)) for finite
// values used by mileage targets.
func round2(v float64) float64 { return jsRound(v*100) / 100 }

var laneSpeedClassPattern = regexp.MustCompile("_([a-z0-9])")

var validLaneSpeedClasses = map[string]bool{
	"localRoad": true, "dividedRoad": true, "freeway": true,
	"expressway": true, "motorway": true, "slowRoad": true,
}

// toLaneSpeedClass maps a snake_case SII lane class to its camelCase key.
func toLaneSpeedClass(name string) (string, error) {
	out := laneSpeedClassPattern.ReplaceAllStringFunc(name, func(match string) string {
		return strings.ToUpper(match[1:])
	})
	if !validLaneSpeedClasses[out] {
		return "", fmt.Errorf("invalid lane speed class %q", name)
	}
	return out, nil
}

func warnf(log *logger.Logger, format string, args ...any) {
	if log != nil {
		log.Log(logger.Warn, format, args...)
	}
}

func infof(log *logger.Logger, format string, args ...any) {
	if log != nil {
		log.Log(logger.Info, format, args...)
	}
}

func debugf(log *logger.Logger, format string, args ...any) {
	if log != nil {
		log.Log(logger.Debug, format, args...)
	}
}

func errorf(log *logger.Logger, format string, args ...any) {
	if log != nil {
		log.Log(logger.Error, format, args...)
	}
}

// sortedKeys returns map keys sorted (used where the contract is token order).
func sortedKeys[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// rootGet returns obj[key] or nil when absent.
func rootGet(obj *jsonObject, key string) any {
	if obj == nil {
		return nil
	}
	v, _ := obj.Get(key)
	return v
}

// firstKey returns the first insertion-ordered key of obj.
func firstKey(obj *jsonObject) (string, bool) {
	if obj == nil || obj.Len() == 0 {
		return "", false
	}
	return obj.Keys()[0], true
}

// requiredString reads a required string property.
func requiredString(obj *jsonObject, key string) (string, error) {
	value, ok := obj.Get(key)
	if !ok {
		return "", fmt.Errorf("missing required property %s", key)
	}
	s, ok := asOptionalString(value)
	if !ok {
		return "", fmt.Errorf("property %s must be a string", key)
	}
	return s, nil
}

// requiredFloat reads a required number property.
func requiredFloat(obj *jsonObject, key string) (float64, error) {
	value, ok := obj.Get(key)
	if !ok {
		return 0, fmt.Errorf("missing required property %s", key)
	}
	f, ok := asFloat(value)
	if !ok {
		return 0, fmt.Errorf("property %s must be a number", key)
	}
	return f, nil
}
