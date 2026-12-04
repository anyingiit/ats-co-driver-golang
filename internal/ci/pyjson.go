package ci

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// This file reproduces CPython json module encoding (json.dumps with
// indent=2, ensure_ascii=True) and decoding, so the Go port of the Python
// gate scripts produces byte-identical report files and prints.

// pyField is one insertion-ordered object member.
type pyField struct {
	key string
	val any
}

// PyObj is an insertion-ordered JSON object mirroring a Python dict.
type PyObj struct{ fields []pyField }

// NewObj returns an empty ordered object.
func NewObj() *PyObj { return &PyObj{} }

// Set appends one member (Python dict insertion order).
func (o *PyObj) Set(k string, v any) *PyObj {
	o.fields = append(o.fields, pyField{k, v})
	return o
}

// Get returns a member value.
func (o *PyObj) Get(k string) (any, bool) {
	for i := range o.fields {
		if o.fields[i].key == k {
			return o.fields[i].val, true
		}
	}
	return nil, false
}

// Has reports whether the key exists.
func (o *PyObj) Has(k string) bool { _, ok := o.Get(k); return ok }

// Len returns the member count.
func (o *PyObj) Len() int { return len(o.fields) }

// Keys returns the member names in insertion order.
func (o *PyObj) Keys() []string {
	ks := make([]string, 0, len(o.fields))
	for i := range o.fields {
		ks = append(ks, o.fields[i].key)
	}
	return ks
}

// Obj builds an ordered object from alternating key/value arguments.
func Obj(kv ...any) *PyObj {
	o := NewObj()
	for i := 0; i+1 < len(kv); i += 2 {
		o.Set(kv[i].(string), kv[i+1])
	}
	return o
}

// MarshalPyJSON encodes v like Python json.dumps(v, indent=indent);
// a negative indent selects the compact separators form.
func MarshalPyJSON(v any, indent int) []byte {
	var b strings.Builder
	writePyJSON(&b, v, indent, 0)
	return []byte(b.String())
}

func writePyJSON(b *strings.Builder, v any, indent, depth int) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case int:
		b.WriteString(strconv.Itoa(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case float64:
		b.WriteString(pyFloatRepr(x))
	case string:
		writePyString(b, x)
	case *PyObj:
		writePyObj(b, x, indent, depth)
	case []any:
		writePyArr(b, x, indent, depth)
	case []string:
		vals := make([]any, len(x))
		for i := range x {
			vals[i] = x[i]
		}
		writePyArr(b, vals, indent, depth)
	}
}

func writePyObj(b *strings.Builder, o *PyObj, indent, depth int) {
	if len(o.fields) == 0 {
		b.WriteString("{}")
		return
	}
	b.WriteByte(0x7b)
	for i := range o.fields {
		if i > 0 {
			b.WriteByte(0x2c)
			if indent < 0 {
				b.WriteByte(0x20)
			}
		}
		if indent >= 0 {
			b.WriteByte(0x0a)
			writePyIndent(b, indent*(depth+1))
		}
		writePyString(b, o.fields[i].key)
		b.WriteString(": ")
		writePyJSON(b, o.fields[i].val, indent, depth+1)
	}
	if indent >= 0 {
		b.WriteByte(0x0a)
		writePyIndent(b, indent*depth)
	}
	b.WriteByte(0x7d)
}

func writePyArr(b *strings.Builder, a []any, indent, depth int) {
	if len(a) == 0 {
		b.WriteString("[]")
		return
	}
	b.WriteByte(0x5b)
	for i := range a {
		if i > 0 {
			b.WriteByte(0x2c)
			if indent < 0 {
				b.WriteByte(0x20)
			}
		}
		if indent >= 0 {
			b.WriteByte(0x0a)
			writePyIndent(b, indent*(depth+1))
		}
		writePyJSON(b, a[i], indent, depth+1)
	}
	if indent >= 0 {
		b.WriteByte(0x0a)
		writePyIndent(b, indent*depth)
	}
	b.WriteByte(0x5d)
}

func writePyIndent(b *strings.Builder, n int) {
	for i := 0; i < n; i++ {
		b.WriteByte(0x20)
	}
}

// writePyString emits a Python ensure_ascii string literal.
func writePyString(b *strings.Builder, s string) {
	b.WriteByte(0x22)
	for _, r := range s {
		switch r {
		case 0x22:
			b.WriteString("\\\"")
		case 0x5c:
			b.WriteString("\\\\")
		case 0x0a:
			b.WriteString("\\n")
		case 0x0d:
			b.WriteString("\\r")
		case 0x09:
			b.WriteString("\\t")
		case 0x08:
			b.WriteString("\\b")
		case 0x0c:
			b.WriteString("\\f")
		default:
			if r >= 0x20 && r <= 0x7e {
				b.WriteRune(r)
			} else {
				writePyUnicodeEscape(b, r)
			}
		}
	}
	b.WriteByte(0x22)
}

func writePyUnicodeEscape(b *strings.Builder, r rune) {
	if r <= 0xffff {
		fmt.Fprintf(b, "\\u%04x", r)
		return
	}
	v := r - 0x10000
	fmt.Fprintf(b, "\\u%04x\\u%04x", 0xd800+(v>>10), 0xdc00+(v&0x3ff))
}

// pyFloatRepr renders a float exactly like CPython repr(float).
func pyFloatRepr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}
	sign := ""
	if math.Signbit(f) {
		sign = "-"
		f = -f
	}
	if f == 0 {
		return sign + "0.0"
	}
	mant, expText, _ := strings.Cut(strconv.FormatFloat(f, 0x65, -1, 64), "e")
	exp, _ := strconv.Atoi(expText)
	digits := strings.Replace(mant, ".", "", 1)
	decpt := exp + 1
	if decpt <= -4 || decpt > 16 {
		es := "+"
		ev := decpt - 1
		if ev < 0 {
			es = "-"
			ev = -ev
		}
		frac := ""
		if len(digits) > 1 {
			frac = "." + digits[1:]
		}
		return sign + digits[:1] + frac + "e" + es + fmt.Sprintf("%02d", ev)
	}
	var out string
	if decpt <= 0 {
		out = "0." + strings.Repeat("0", -decpt) + digits
	} else if decpt >= len(digits) {
		out = digits + strings.Repeat("0", decpt-len(digits)) + ".0"
	} else {
		out = digits[:decpt] + "." + digits[decpt:]
	}
	return sign + out
}

// pyRound reproduces Python round(x, places).
func pyRound(f float64, places int) float64 {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(f, 0x66, places, 64), 64)
	return r
}

// pyBool renders a Python bool literal.
func pyBool(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

// ---- decoding ----

// pyParser is a small recursive-descent JSON parser that keeps object member
// order (Python dict semantics) and distinguishes ints from floats.
type pyParser struct {
	data []byte
	i    int
}

// PyLoad parses JSON like Python json.load.
func PyLoad(data []byte) (any, error) {
	p := &pyParser{data: data}
	p.skipSpace()
	v, err := p.value()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.i != len(p.data) {
		return nil, fmt.Errorf("extra data at offset %d", p.i)
	}
	return v, nil
}

func (p *pyParser) skipSpace() {
	for p.i < len(p.data) {
		switch p.data[p.i] {
		case 0x20, 0x09, 0x0a, 0x0d:
			p.i++
		default:
			return
		}
	}
}

func (p *pyParser) value() (any, error) {
	if p.i >= len(p.data) {
		return nil, fmt.Errorf("unexpected end of JSON input")
	}
	c := p.data[p.i]
	switch {
	case c == 0x7b:
		return p.object()
	case c == 0x5b:
		return p.array()
	case c == 0x22:
		return p.str()
	case c == 0x74:
		return p.literal("true", true)
	case c == 0x66:
		return p.literal("false", false)
	case c == 0x6e:
		return p.literal("null", nil)
	case c == 0x2d || (c >= 0x30 && c <= 0x39):
		return p.number()
	}
	return nil, fmt.Errorf("unexpected character %q at offset %d", c, p.i)
}

func (p *pyParser) literal(word string, v any) (any, error) {
	if !strings.HasPrefix(string(p.data[p.i:]), word) {
		return nil, fmt.Errorf("invalid literal at offset %d", p.i)
	}
	p.i += len(word)
	return v, nil
}

func (p *pyParser) object() (any, error) {
	p.i++
	o := NewObj()
	p.skipSpace()
	if p.i < len(p.data) && p.data[p.i] == 0x7d {
		p.i++
		return o, nil
	}
	for {
		p.skipSpace()
		if p.i >= len(p.data) || p.data[p.i] != 0x22 {
			return nil, fmt.Errorf("expected object key at offset %d", p.i)
		}
		k, err := p.str()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.i >= len(p.data) || p.data[p.i] != 0x3a {
			return nil, fmt.Errorf("expected colon at offset %d", p.i)
		}
		p.i++
		p.skipSpace()
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		o.Set(k.(string), v)
		p.skipSpace()
		if p.i >= len(p.data) {
			return nil, fmt.Errorf("unexpected end of JSON input")
		}
		if p.data[p.i] == 0x2c {
			p.i++
			continue
		}
		if p.data[p.i] == 0x7d {
			p.i++
			return o, nil
		}
		return nil, fmt.Errorf("expected comma or brace at offset %d", p.i)
	}
}

func (p *pyParser) array() (any, error) {
	p.i++
	arr := []any{}
	p.skipSpace()
	if p.i < len(p.data) && p.data[p.i] == 0x5d {
		p.i++
		return arr, nil
	}
	for {
		p.skipSpace()
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		arr = append(arr, v)
		p.skipSpace()
		if p.i >= len(p.data) {
			return nil, fmt.Errorf("unexpected end of JSON input")
		}
		if p.data[p.i] == 0x2c {
			p.i++
			continue
		}
		if p.data[p.i] == 0x5d {
			p.i++
			return arr, nil
		}
		return nil, fmt.Errorf("expected comma or bracket at offset %d", p.i)
	}
}

func (p *pyParser) str() (any, error) {
	p.i++
	var b strings.Builder
	for {
		if p.i >= len(p.data) {
			return nil, fmt.Errorf("unterminated string")
		}
		c := p.data[p.i]
		p.i++
		if c == 0x22 {
			return b.String(), nil
		}
		if c != 0x5c {
			b.WriteByte(c)
			continue
		}
		if p.i >= len(p.data) {
			return nil, fmt.Errorf("unterminated string")
		}
		e := p.data[p.i]
		p.i++
		switch e {
		case 0x22, 0x5c, 0x2f:
			b.WriteByte(e)
		case 0x62:
			b.WriteByte(0x08)
		case 0x66:
			b.WriteByte(0x0c)
		case 0x6e:
			b.WriteByte(0x0a)
		case 0x72:
			b.WriteByte(0x0d)
		case 0x74:
			b.WriteByte(0x09)
		case 0x75:
			r, err := p.hex4()
			if err != nil {
				return nil, err
			}
			b.WriteRune(r)
		default:
			return nil, fmt.Errorf("invalid escape %q", e)
		}
	}
}

func (p *pyParser) hex4() (rune, error) {
	if p.i+4 > len(p.data) {
		return 0, fmt.Errorf("truncated unicode escape")
	}
	n, err := strconv.ParseUint(string(p.data[p.i:p.i+4]), 16, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid unicode escape")
	}
	p.i += 4
	r := rune(n)
	if r < 0xd800 || r > 0xdbff {
		return r, nil
	}
	if p.i+6 > len(p.data) || p.data[p.i] != 0x5c || p.data[p.i+1] != 0x75 {
		return r, nil
	}
	n2, err := strconv.ParseUint(string(p.data[p.i+2:p.i+6]), 16, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid unicode escape")
	}
	p.i += 6
	return 0x10000 + ((r - 0xd800) << 10) + (rune(n2) - 0xdc00), nil
}

func (p *pyParser) number() (any, error) {
	start := p.i
	if p.i < len(p.data) && p.data[p.i] == 0x2d {
		p.i++
	}
	for p.i < len(p.data) && p.data[p.i] >= 0x30 && p.data[p.i] <= 0x39 {
		p.i++
	}
	isFloat := false
	if p.i < len(p.data) && p.data[p.i] == 0x2e {
		isFloat = true
		p.i++
		for p.i < len(p.data) && p.data[p.i] >= 0x30 && p.data[p.i] <= 0x39 {
			p.i++
		}
	}
	if p.i < len(p.data) && (p.data[p.i] == 0x65 || p.data[p.i] == 0x45) {
		isFloat = true
		p.i++
		if p.i < len(p.data) && (p.data[p.i] == 0x2b || p.data[p.i] == 0x2d) {
			p.i++
		}
		for p.i < len(p.data) && p.data[p.i] >= 0x30 && p.data[p.i] <= 0x39 {
			p.i++
		}
	}
	text := string(p.data[start:p.i])
	if !isFloat {
		if v, err := strconv.ParseInt(text, 10, 64); err == nil {
			return v, nil
		}
	}
	f, _ := strconv.ParseFloat(text, 64)
	return f, nil
}

// ---- generic accessors ----

func asObj(v any) *PyObj {
	o, _ := v.(*PyObj)
	return o
}

func asSlice(v any) []any {
	s, _ := v.([]any)
	return s
}

func asStr(v any) string {
	s, _ := v.(string)
	return s
}

func asInt(v any) int {
	switch n := v.(type) {
	case int64:
		return int(n)
	case float64:
		return int(n)
	case int:
		return n
	}
	return 0
}

func asFloat(v any) float64 {
	switch n := v.(type) {
	case int64:
		return float64(n)
	case float64:
		return n
	case int:
		return float64(n)
	}
	return 0
}

func asBool(v any) bool {
	b, _ := v.(bool)
	return b
}

func getO(v any, k string) (any, bool) {
	o := asObj(v)
	if o == nil {
		return nil, false
	}
	return o.Get(k)
}

func getStr(v any, k string) string {
	x, _ := getO(v, k)
	return asStr(x)
}

func getInt(v any, k string) int {
	x, _ := getO(v, k)
	return asInt(x)
}

func getSlice(v any, k string) []any {
	x, _ := getO(v, k)
	return asSlice(x)
}
