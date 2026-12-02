// Package jsonx implements the JSON/number/UID encoding contract (REQ-LIB-003/006/
// 007/008/070/071, ADR-008 Q-LIBS-03/08, REQ-LIB-073).
package jsonx

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

var UIDHexPattern = regexp.MustCompile("^[0-9a-f]+$")

// UIDToHex renders a uint64 uid as canonical lowercase hex (no 0x, no leading zero).
func UIDToHex(uid uint64) string { return strconv.FormatUint(uid, 16) }

// UIDFromHex parses canonical lowercase hex; strict per REQ-LIB-004.
func UIDFromHex(s string) (uint64, error) {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X")
	if !UIDHexPattern.MatchString(s) {
		return 0, &HexError{Input: s}
	}
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return 0, &HexError{Input: s}
	}
	return v, nil
}

type HexError struct{ Input string }

func (e *HexError) Error() string {
	return "assertion failed: undefined (uid must be lowercase hex, got " + strconv.Quote(e.Input) + ")"
}

// ToFixed emulates ECMA-262 Number.prototype.toFixed exactly.
func ToFixed(x float64, digits int) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	if math.IsInf(x, 1) {
		return "Infinity"
	}
	if math.IsInf(x, -1) {
		return "-Infinity"
	}
	if digits < 0 || digits > 100 {
		panic("toFixed: digits out of range")
	}
	if math.Abs(x) >= 1e21 {
		return NumberToString(x)
	}
	r := new(big.Rat).SetFloat64(x)
	r.Mul(r, new(big.Rat).SetInt(pow10(digits)))
	num, den := r.Num(), r.Denom()
	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	twice := new(big.Int).Mul(new(big.Int).Abs(rem), big.NewInt(2))
	if twice.Cmp(den) >= 0 { // ties away from zero
		if num.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	neg := q.Sign() < 0
	ds := new(big.Int).Abs(q).String()
	if digits == 0 {
		if neg {
			return "-" + ds
		}
		return ds
	}
	for len(ds) <= digits {
		ds = "0" + ds
	}
	out := ds[:len(ds)-digits] + "." + ds[len(ds)-digits:]
	if neg {
		out = "-" + out
	}
	return out
}

func pow10(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// NumberToString implements ECMA-262 Number::toString for float64.
func NumberToString(x float64) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	if math.IsInf(x, 1) {
		return "Infinity"
	}
	if math.IsInf(x, -1) {
		return "-Infinity"
	}
	if x == 0 {
		return "0"
	}
	neg := math.Signbit(x)
	if neg {
		x = -x
	}
	sci := strconv.FormatFloat(x, 'e', -1, 64)
	parts := strings.Split(sci, "e")
	mant := strings.ReplaceAll(parts[0], ".", "")
	exp, _ := strconv.Atoi(parts[1])
	n := len(mant)
	k := exp + 1
	var out string
	switch {
	case k >= 1 && k <= 21 && n <= k:
		out = mant + strings.Repeat("0", k-n)
	case k >= 1 && k <= 21 && n > k:
		out = mant[:k] + "." + mant[k:]
	case k <= 0 && k > -6:
		out = "0." + strings.Repeat("0", -k) + mant
	case k > 21:
		out = expString(mant, k-1, true)
	default:
		out = expString(mant, k-1, false)
	}
	if neg {
		out = "-" + out
	}
	return out
}

func expString(mant string, exp int, plus bool) string {
	body := mant[:1]
	if rest := mant[1:]; rest != "" {
		body += "." + rest
	}
	if plus {
		return fmt.Sprintf("%se+%d", body, exp)
	}
	return fmt.Sprintf("%se%d", body, exp)
}

// KV is an ordered JSON object entry.
type KV struct {
	Key   string
	Value any
}

// KVList is an ordered JSON object.
type KVList []KV

// MarshalJSONString renders JSON.stringify(value, null, 2) semantics:
// ECMA numbers, no HTML escaping, insertion order, -0 -> 0, NaN/Inf -> null.
func MarshalJSONString(v any) string { return marshalJSON(v, 0) }

func marshalJSON(v any, indent int) string {
	pad := strings.Repeat(" ", indent)
	inner := strings.Repeat(" ", indent+2)
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return "null"
		}
		return NumberToString(x)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case string:
		return QuoteJSON(x)
	case []any:
		if len(x) == 0 {
			return "[]"
		}
		items := make([]string, len(x))
		for i, it := range x {
			items[i] = inner + marshalJSON(it, indent+2)
		}
		return "[\n" + strings.Join(items, ",\n") + "\n" + pad + "]"
	case KVList:
		if len(x) == 0 {
			return "{}"
		}
		items := make([]string, len(x))
		for i, e := range x {
			items[i] = inner + QuoteJSON(e.Key) + ": " + marshalJSON(e.Value, indent+2)
		}
		return "{\n" + strings.Join(items, ",\n") + "\n" + pad + "}"
	default:
		b, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		return string(b)
	}
}

// QuoteJSON escapes a string like JSON.stringify (no HTML escaping).
func QuoteJSON(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString("\\\"")
		case '\\':
			b.WriteString("\\\\")
		case '\b':
			b.WriteString("\\b")
		case '\f':
			b.WriteString("\\f")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		default:
			if r < 0x20 {
				b.WriteString(fmt.Sprintf("\\u%04x", r))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// DecodeAny parses a JSON document into the generic value tree (float64 numbers).
func DecodeAny(text string) (any, error) {
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		return nil, err
	}
	return v, nil
}

// JSONWriter renders JSON with HTML escaping disabled (SetEscapeHTML(false)).
type JSONWriter struct{}

func NewEncoderNoHTML() *JSONWriter { return &JSONWriter{} }

// MarshalIndent renders v with two-space indentation and no HTML escaping, and
// without a trailing newline (P1 JSON.stringify(x, null, 2) contract).
func (JSONWriter) MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	// Use the ordered/ECMA renderer so KVList and JS number semantics are kept
	// (P1 JSON.stringify(x, null, 2); REQ-LIB-066/067).
	return []byte(marshalJSON(v, 0)), nil
}

func marshalCompact(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return "null"
		}
		return NumberToString(x)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case string:
		return QuoteJSON(x)
	case []any:
		parts := make([]string, len(x))
		for i, it := range x {
			parts[i] = marshalCompact(it)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case KVList:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = QuoteJSON(e.Key) + ":" + marshalCompact(e.Value)
		}
		return "{" + strings.Join(parts, ",") + "}"
	default:
		b, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		return string(b)
	}
}

// MarshalCompact renders v with no indentation and no HTML escaping.
func (JSONWriter) MarshalCompact(v any) ([]byte, error) {
	return []byte(marshalCompact(v)), nil
}

// MarshalCompact is a package-level compact encoder.
func MarshalCompact(v any) string {
	b, err := (JSONWriter{}).MarshalCompact(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}
