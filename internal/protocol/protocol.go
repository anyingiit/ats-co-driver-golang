// Package protocol defines the dashboard wire contract and plugin telemetry
// frame model shared by the server implementation and its tests.
// P4-W6 implementation: JSON codecs + state/settings types (REQ-UIAPI/TEL).
package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strconv"
)

// TelemetryChannels are the 43 plugin channels consumed/passed through by the
// server (REQ-PLUG/REQ-TEL).
var TelemetryChannels = []string{
	"game.time", "local.scale", "rest.stop",
	"truck.world.placement", "truck.speed", "truck.engine.rpm", "truck.engine.gear",
	"truck.engine.enabled", "truck.electric.enabled", "truck.displayed.gear",
	"truck.fuel.amount", "truck.fuel.consumption.average", "truck.fuel.range", "truck.fuel.warning",
	"truck.odometer", "truck.wear.cabin", "truck.wear.chassis", "truck.wear.engine",
	"truck.wear.transmission", "truck.wear.wheels", "truck.damage",
	"truck.navigation.distance", "truck.navigation.time", "truck.navigation.speed.limit",
	"truck.cruise_control", "truck.brake.parking", "truck.hazard.warning",
	"truck.lblinker", "truck.rblinker", "truck.light.beam.high", "truck.light.beam.low",
	"truck.light.brake", "truck.light.parking", "truck.light.reverse", "truck.light.beacon",
	"truck.wipers", "truck.battery.voltage", "truck.oil.temperature", "truck.water.temperature",
	"truck.effective.throttle", "truck.effective.brake", "truck.effective.steering",
	"job.cargo.damage",
}

// ServerMessageTypes are the 11 payload-bearing server->client WebSocket
// message types (REQ-UIAPI §2.7); unknown types are ignored by clients (12th
// contract).
var ServerMessageTypes = []string{
	"hello", "state", "pos", "refuel", "route", "suggestion", "settings",
	"arrived", "notice", "mapdata", "say",
}

// ClientMessageTypes are the 3 client->server families (REQ-UIAPI §2.8).
var ClientMessageTypes = []string{"press", "action:engine", "action:refuel"}

// Frame is one plugin telemetry frame. Unknown/missing fields are tolerated:
// the server trusts the plugin contract and stores raw channel values.
type Frame struct {
	Game   string                     `json:"game"`
	Paused bool                       `json:"paused"`
	Ch     map[string]json.RawMessage `json:"ch"`
	Cfg    map[string]json.RawMessage `json:"cfg"`
	Events []json.RawMessage          `json:"events"`
	Ping   float64                    `json:"ping,omitempty"`
}

// ParseFrame decodes one plugin frame; a malformed frame is an error and is
// ignored by the ingest pipeline (REQ-TEL-003/070).
func ParseFrame(data []byte) (Frame, error) {
	var f Frame
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&f); err != nil {
		return Frame{}, err
	}
	if f.Ch == nil {
		f.Ch = map[string]json.RawMessage{}
	}
	if f.Cfg == nil {
		f.Cfg = map[string]json.RawMessage{}
	}
	return f, nil
}

// Channel returns a raw channel value; raw values are either numbers/strings or
// an object with a "value" member (SCS plugin convention).
func (f Frame) Channel(name string) (json.RawMessage, bool) {
	v, ok := f.Ch[name]
	return v, ok
}

// Number decodes a numeric channel value (number or {value:number}).
func (f Frame) Number(name string) (float64, bool) {
	raw, ok := f.Channel(name)
	if !ok {
		return 0, false
	}
	if n, ok := rawNumber(raw); ok {
		return n, true
	}
	var obj struct {
		Value *float64 `json:"value"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && obj.Value != nil {
		return *obj.Value, true
	}
	return 0, false
}

func rawNumber(raw json.RawMessage) (float64, bool) {
	var n float64
	if err := json.Unmarshal(raw, &n); err == nil {
		return n, true
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if v, err2 := strconv.ParseFloat(s, 64); err2 == nil {
			return v, true
		}
	}
	return 0, false
}

// Placement decodes the truck.world.placement channel.
type Placement struct {
	Pos [3]float64 `json:"pos"`
	Rot [3]float64 `json:"rot"`
}

// Placement returns the truck placement when present.
func (f Frame) Placement() (Placement, bool) {
	raw, ok := f.Channel("truck.world.placement")
	if !ok {
		return Placement{}, false
	}
	var p Placement
	if err := json.Unmarshal(raw, &p); err != nil {
		return Placement{}, false
	}
	return p, true
}

// Position is the dashboard pos payload.
type Position struct {
	Type   string     `json:"type"`
	LngLat [2]float64 `json:"lngLat"`
	H      float64    `json:"h"`
	B      float64    `json:"b"`
	V      float64    `json:"v,omitempty"`
}

// Damage is the derived damage view.
type Damage struct {
	Engine       float64 `json:"engine"`
	Transmission float64 `json:"transmission"`
	Cabin        float64 `json:"cabin"`
	Chassis      float64 `json:"chassis"`
	Wheels       float64 `json:"wheels"`
	Cargo        float64 `json:"cargo"`
}

// JobInfo is the derived job view.
type JobInfo struct {
	Cargo       string  `json:"cargo,omitempty"`
	CargoDamage float64 `json:"cargoDamage"`
	Income      float64 `json:"income,omitempty"`
}

// DashboardState is the WS state snapshot payload (REQ-UIAPI §2.4).
type DashboardState struct {
	Type       string          `json:"type"`
	Game       string          `json:"game,omitempty"`
	Paused     *bool           `json:"paused,omitempty"`
	Ch         json.RawMessage `json:"ch,omitempty"`
	Truck      *TruckState     `json:"truck,omitempty"`
	Fuel       *FuelState      `json:"fuel,omitempty"`
	Damage     *Damage         `json:"damage,omitempty"`
	Job        *JobInfo        `json:"job,omitempty"`
	Clock      map[string]any  `json:"clock,omitempty"`
	Nav        map[string]any  `json:"nav,omitempty"`
	PosBearing *float64        `json:"posBearing,omitempty"`
	Settings   map[string]any  `json:"settings,omitempty"`
}

// TruckState is the truck sub-object of the state snapshot.
type TruckState struct {
	SpeedMPS   float64 `json:"speedMps"`
	EngineOn   bool    `json:"engineOn"`
	ElectricOn bool    `json:"electricOn"`
	Odometer   float64 `json:"odometer,omitempty"`
}

// FuelState is the fuel sub-object.
type FuelState struct {
	Amount float64 `json:"amount"`
	Range  float64 `json:"rangeM,omitempty"`
	Pct    float64 `json:"pct"`
}

// DefaultSettings returns the dashboard default settings tree
// (REQ-UIAPI §2.2, subset implemented by P4-W6).
func DefaultSettings() map[string]any {
	return map[string]any{
		"mapDlc":    []any{},
		"routeMode": "fastest",
		"suggestions": map[string]any{
			"mode":         "ask",
			"fuel":         map[string]any{"enabled": true, "threshold": 0.25, "prefer": "cheapest"},
			"damage":       map[string]any{"enabled": true, "threshold": 0.05},
			"rest":         map[string]any{"enabled": true, "threshold": 0.25, "prefer": "any"},
			"actionPrompt": map[string]any{"enabled": true},
		},
		"voice": map[string]any{
			"output": "device",
			"volume": 1.0,
			"rate":   1.0,
			"events": map[string]any{"suggestions": true, "arrived": true, "guidance": true},
		},
		"units":    map[string]any{"distance": "metric", "temperature": "celsius"},
		"controls": map[string]any{"engine": true, "refuel": true},
	}
}

// MergeDeep merges override into a copy of base: objects recursively merge,
// arrays/scalars/null replace, unknown keys are preserved (REQ-UIAPI-006).
func MergeDeep(base, override map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range override {
		if ov, ok := v.(map[string]any); ok {
			if bv, ok2 := out[k].(map[string]any); ok2 {
				out[k] = MergeDeep(bv, ov)
				continue
			}
		}
		out[k] = v
	}
	return out
}

// ErrorEnvelope is the common JSON error body ({error: string}).
type ErrorEnvelope struct {
	Error string `json:"error"`
}

// Message builds a typed WS message map.
func Message(typ string, payload map[string]any) map[string]any {
	m := map[string]any{"type": typ}
	for k, v := range payload {
		m[k] = v
	}
	return m
}

// Hello builds the hello message (settings + optional route/suggestion).
func Hello(settings map[string]any, route, suggestion any) map[string]any {
	return map[string]any{"type": "hello", "settings": settings, "route": route, "suggestion": suggestion}
}

// StateMessage wraps a state snapshot.
// marshalState is a test seam for the nil-map fallback branch.
var marshalState = json.Marshal

func StateMessage(st DashboardState) map[string]any {
	st.Type = "state"
	b, _ := marshalState(st)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	if m == nil {
		m = map[string]any{"type": "state"}
	}
	return m
}

// SortedKeys returns deterministic keys of a raw map (debug/tests).
func SortedKeys(m map[string]json.RawMessage) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Clamp returns v clamped to [lo, hi].
func Clamp(v, lo, hi float64) float64 {
	return math.Min(math.Max(v, lo), hi)
}

// ErrNotImplemented is returned by stubbed P4-W6 dependency seams.
var ErrNotImplemented = errors.New("not implemented")
