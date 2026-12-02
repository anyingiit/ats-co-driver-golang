// Package base implements the REQ-LIB base primitives (geometry, collections,
// assertion/error model, timing). Clean-room implementation from clean-room
// requirements/interfaces only (no P1 source).
package base

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
)

// ---- 0.1 unit aliases (ADR-017) ----
type (
	PhysicalMeters = float64
	GameMeters     = float64
	MapMeters      = float64
	GameMiles      = float64
	GameMinutes    = float64
	RealSeconds    = float64
	Milliseconds   = float64
	Degrees        = float64
	Radians        = float64
	UnitHeading    = float64
	BearingDegrees = float64
	SpeedMPS       = float64
)

// JsonValue is the language-neutral JSON value union.
type JsonValue = any

// Nullable distinguishes an explicit null from an absent value (pointer).
type Nullable[T any] = *T

// Position is [x, y] (JSON array form).
type Position [2]float64

// Extent is [minX, minY, maxX, maxY].
type Extent [4]float64

func NewPos(x, y float64) Position { return Position{x, y} }

func (p Position) X() float64 { return p[0] }
func (p Position) Y() float64 { return p[1] }

// ---- geom (REQ-LIB-009..022) ----

func Translate(p, d Position) Position { return Position{p[0] + d[0], p[1] + d[1]} }

func Add(ps ...Position) Position {
	r := Position{0, 0}
	for _, p := range ps {
		r = Translate(r, p)
	}
	return r
}

func Subtract(a, b Position) Position { return Position{a[0] - b[0], a[1] - b[1]} }

func Scale(p Position, s float64, o Position) Position {
	return Position{(p[0]-o[0])*s + o[0], (p[1]-o[1])*s + o[1]}
}

func NonUniformScale(p Position, s Position, o Position) Position {
	return Position{(p[0]-o[0])*s[0] + o[0], (p[1]-o[1])*s[1] + o[1]}
}

func Rotate(p Position, theta float64, o Position) Position {
	sint := math.Sin(theta)
	cost := math.Cos(theta)
	px, py := p[0]-o[0], p[1]-o[1]
	return Position{cost*px - sint*py + o[0], sint*px + cost*py + o[1]}
}

func Distance(a, b Position) float64 {
	dx := b[0] - a[0]
	dy := b[1] - a[1]
	return math.Sqrt(dx*dx + dy*dy)
}

func Magnitude(p Position) float64 { return Distance(p, Position{0, 0}) }

func MidPoint(a, b Position) Position { return Position{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2} }

func Dot(a, b Position) float64 { return a[0]*b[0] + a[1]*b[1] }

func Center(e Extent) Position { return MidPoint(Position{e[0], e[1]}, Position{e[2], e[3]}) }

func Centroid(items []Position) Position {
	var cx, cy float64
	for _, p := range items {
		cx += p[0]
		cy += p[1]
	}
	return Position{cx / float64(len(items)), cy / float64(len(items))}
}

func AngleBetweenPoints(a, b Position) float64 {
	return NormalizeRadians(math.Acos(Dot(a, b) / (Magnitude(a) * Magnitude(b))))
}

func AngleBetweenVectors(a, b [2]Position) float64 {
	an := Subtract(a[1], a[0])
	bn := Subtract(b[1], b[0])
	rotA := math.Atan2(an[1], an[0])
	rotated := Rotate(bn, -rotA, Position{0, 0})
	return NormalizeRadians(math.Atan2(rotated[1], rotated[0]))
}

type SplinePoint struct {
	Position Position
	Rotation float64
}

func ToSplinePoints(start, end SplinePoint, steps int) []Position {
	if steps == 0 {
		steps = int(math.Min(8, math.Floor(math.Abs(math.Tan(start.Rotation-end.Rotation))*20)+1))
	}
	if steps <= 0 {
		panic(PreconditionFailedMessage("steps must be > 0"))
	}
	dist := Distance(start.Position, end.Position)
	p0, p1 := start.Position, end.Position
	m0 := Scale(Position{math.Cos(start.Rotation), math.Sin(start.Rotation)}, dist, Position{})
	m1 := Scale(Position{math.Cos(end.Rotation), math.Sin(end.Rotation)}, dist, Position{})
	out := make([]Position, 0, steps+1)
	for i := 0; i <= steps; i++ {
		tt := float64(i) / float64(steps)
		t2 := math.Pow(tt, 2)
		t3 := math.Pow(tt, 3)
		h00 := 2*t3 - 3*t2 + 1
		h10 := t3 - 2*t2 + tt
		h01 := -2*t3 + 3*t2
		h11 := t3 - t2
		out = append(out, Position{
			h00*p0[0] + h10*m0[0] + h01*p1[0] + h11*m1[0],
			h00*p0[1] + h10*m0[1] + h01*p1[1] + h11*m1[1],
		})
	}
	return out
}

func GetExtent(items []Position) Extent {
	if len(items) == 0 {
		panic(PreconditionFailedMessage("items must be non-empty"))
	}
	e := Extent{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range items {
		e[0] = math.Min(e[0], p[0])
		e[1] = math.Min(e[1], p[1])
		e[2] = math.Max(e[2], p[0])
		e[3] = math.Max(e[3], p[1])
	}
	return e
}

func Contains(e Extent, p Position) bool {
	return e[0] <= p[0] && p[0] <= e[2] && e[1] <= p[1] && p[1] <= e[3]
}

func Grow(e Extent, delta float64) Extent {
	if delta < 0 {
		panic(PreconditionFailedMessage("delta must be >= 0"))
	}
	return Extent{e[0] - delta, e[1] - delta, e[2] + delta, e[3] + delta}
}

func NormalizeRadians(theta float64) float64 {
	twoPi := math.Pi * 2
	normalized := math.Mod(theta, twoPi)
	normalized = math.Mod(normalized+twoPi, twoPi)
	if normalized <= math.Pi {
		return normalized
	}
	return normalized - twoPi
}

func ToRadians(deg Degrees) Radians { return NormalizeRadians(float64(deg) * math.Pi / 180) }

func ToDegrees(rad Radians) Degrees { return NormalizeRadians(float64(rad)) * 180 / math.Pi }

// ---- collections (REQ-LIB-023..028) ----

func RotateRight[T any](arr []T, count int) []T {
	if count < 0 || count >= len(arr) {
		panic(PreconditionFailedMessage("count must be within [0, len(arr))"))
	}
	out := make([]T, 0, len(arr))
	if count == 0 {
		return append(out, arr...)
	}
	out = append(out, arr[len(arr)-count:]...)
	return append(out, arr[:len(arr)-count]...)
}

func RotateFromIndex[T any](arr []T, index int) []T {
	length := len(arr)
	if length == 0 {
		return arr
	}
	i := ((index % length) + length) % length
	out := make([]T, 0, length)
	out = append(out, arr[i:]...)
	return append(out, arr[:i]...)
}

func PutIfAbsent[K comparable, V any](m map[K]V, key K, def V) V {
	if v, ok := m[key]; ok {
		return v
	}
	m[key] = def
	return def
}

// OrderedMap preserves insertion order (JS Map semantics, required for output).
type OrderedMap[K comparable, V any] struct {
	keys   []K
	values map[K]V
}

func NewOrderedMap[K comparable, V any]() *OrderedMap[K, V] {
	return &OrderedMap[K, V]{values: map[K]V{}}
}

func (m *OrderedMap[K, V]) Set(k K, v V) {
	if m.values == nil {
		m.values = map[K]V{}
	}
	if _, ok := m.values[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.values[k] = v
}

func (m *OrderedMap[K, V]) Get(k K) (V, bool) {
	v, ok := m.values[k]
	return v, ok
}

func (m *OrderedMap[K, V]) Has(k K) bool {
	_, ok := m.values[k]
	return ok
}

func (m *OrderedMap[K, V]) Len() int { return len(m.keys) }

func (m *OrderedMap[K, V]) Keys() []K { return append([]K(nil), m.keys...) }

func (m *OrderedMap[K, V]) Values() []V {
	out := make([]V, 0, len(m.keys))
	for _, k := range m.keys {
		out = append(out, m.values[k])
	}
	return out
}

func (m *OrderedMap[K, V]) Delete(k K) {
	if _, ok := m.values[k]; !ok {
		return
	}
	delete(m.values, k)
	for i, key := range m.keys {
		if key == k {
			m.keys = append(m.keys[:i], m.keys[i+1:]...)
			break
		}
	}
}

func MapValues[K comparable, V, U any](m *OrderedMap[K, V], f func(V) U) *OrderedMap[K, U] {
	out := NewOrderedMap[K, U]()
	for _, k := range m.keys {
		out.Set(k, f(m.values[k]))
	}
	return out
}

// Set is a JS-like set.
type Set[T comparable] map[T]struct{}

func NewSet[T comparable](items ...T) Set[T] {
	s := Set[T]{}
	for _, it := range items {
		s[it] = struct{}{}
	}
	return s
}

func (s Set[T]) Add(v T)      { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }
func (s Set[T]) Len() int     { return len(s) }

func AreSetsEqual[T comparable](a, b Set[T]) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			return false
		}
	}
	return true
}

// ---- error model (REQ-LIB-029..035/078) ----

type LibErrorCode string

const (
	CodeAssertionFailed    LibErrorCode = "assertion-failed"
	CodePreconditionFailed LibErrorCode = "precondition-failed"
	CodeUnreachable        LibErrorCode = "unreachable"
	CodeInvalidJSON        LibErrorCode = "invalid-json"
	CodeMissingFile        LibErrorCode = "missing-file"
	CodeMissingZipEntry    LibErrorCode = "missing-zip-entry"
	CodeIOError            LibErrorCode = "io-error"
	CodeUnknownFocusCity   LibErrorCode = "unknown-focus-city"
	CodeUnsupportedKey     LibErrorCode = "unsupported-key"
)

type LibError struct {
	Code    LibErrorCode
	Message string
}

func (e *LibError) Error() string { return e.Message }

func (e *LibError) Unwrap() error { return nil }

var (
	ErrMissingFile      = &LibError{Code: CodeMissingFile, Message: "missing file"}
	ErrUnknownFocusCity = &LibError{Code: CodeUnknownFocusCity, Message: "unknown focus city"}
)

// ExitCode maps a library error to the CLI exit code (REQ-LIB-035).
func ExitCode(err error) int {
	var le *LibError
	if errors.As(err, &le) && le.Code == CodeUnknownFocusCity {
		return 2
	}
	if err == nil {
		return 0
	}
	return 1
}

var ERROR_MESSAGES = struct {
	AssertFailed       func(msg string, hasMsg bool) string
	PreconditionFailed func(msg string, hasMsg bool) string
	Unreachable        func(value any) string
	MissingZipEntry    func(zipPath, name string) string
	EmptyMessage       func() string
}{
	AssertFailed: func(msg string, hasMsg bool) string {
		if !hasMsg {
			return "assertion failed: undefined"
		}
		return "assertion failed: " + msg
	},
	PreconditionFailed: func(msg string, hasMsg bool) string {
		if !hasMsg {
			return ""
		}
		return msg
	},
	Unreachable: func(value any) string {
		b, err := json.Marshal(value)
		if err != nil {
			return "unreachable value <marshal-error>"
		}
		return "unreachable value " + string(b)
	},
	MissingZipEntry: func(zipPath, name string) string {
		return "zip " + zipPath + " has no entry named " + name
	},
	EmptyMessage: func() string { return "" },
}

func Assert(condition bool, msg ...string) {
	if condition {
		return
	}
	panic(&LibError{Code: CodeAssertionFailed, Message: ERROR_MESSAGES.AssertFailed(firstOrEmpty(msg), len(msg) > 0)})
}

func AssertExists[T any](x *T, msg ...string) T {
	if x == nil {
		panic(&LibError{Code: CodeAssertionFailed, Message: firstOrEmpty(msg)})
	}
	return *x
}

func CheckArgument(condition bool, msg ...string) {
	if condition {
		return
	}
	panic(&LibError{Code: CodePreconditionFailed, Message: ERROR_MESSAGES.PreconditionFailed(firstOrEmpty(msg), len(msg) > 0)})
}

func CheckState(condition bool, msg ...string) {
	CheckArgument(condition, msg...)
}

func CheckExists[T any](x *T, msg ...string) T { return AssertExists(x, msg...) }

func Unreachable(value any) {
	panic(&LibError{Code: CodeUnreachable, Message: ERROR_MESSAGES.Unreachable(value)})
}

func AssertFailedMessage(msg string, hasMsg bool) string {
	return ERROR_MESSAGES.AssertFailed(msg, hasMsg)
}

func PreconditionFailedMessage(msg string) string { return msg }

func firstOrEmpty(msg []string) string {
	if len(msg) > 0 {
		return msg[0]
	}
	return ""
}

// ---- timing (REQ-LIB-076) ----

// Delay resolves after ms milliseconds (async even for 0, like setTimeout).
func Delay(ms Milliseconds) <-chan struct{} {
	ch := make(chan struct{}, 1)
	go func() {
		time.Sleep(time.Duration(ms) * time.Millisecond)
		ch <- struct{}{}
	}()
	return ch
}

// Throttle invokes callback at most once per delay window. The second return
// value reports whether the callback ran for this call.
func Throttle[U any](callback func() U, delayMs Milliseconds) func() (U, bool) {
	var last time.Time
	var zero U
	return func() (U, bool) {
		now := time.Now()
		if !last.IsZero() && now.Sub(last) < time.Duration(delayMs)*time.Millisecond {
			return zero, false
		}
		last = now
		return callback(), true
	}
}

// FormatOrdinal implements the English ordinal rules (1st/2nd/3rd/11th/21st).
func FormatOrdinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}
