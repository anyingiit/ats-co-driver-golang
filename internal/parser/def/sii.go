package def

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"ats-co-driver/internal/parser/sii"
)

// jsonObject is an insertion-ordered JSON object produced by the def-local SII
// conversion. Property order is part of the output contract for cargo rewards
// and prefab descriptions, so plain Go maps are not sufficient.
type jsonObject struct {
	keys   []string
	values map[string]any
}

func newJSONObject() *jsonObject { return &jsonObject{values: map[string]any{}} }

func (o *jsonObject) Set(key string, value any) {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

func (o *jsonObject) Get(key string) (any, bool) {
	v, ok := o.values[key]
	return v, ok
}

func (o *jsonObject) Keys() []string { return append([]string(nil), o.keys...) }

func (o *jsonObject) Len() int { return len(o.keys) }

// mergeJSONObjects merges src into dst, keeping dst positions for existing keys
// (REQ-PARSER-JSON-002 object merge).
func mergeJSONObjects(dst, src *jsonObject) {
	for _, k := range src.keys {
		dst.Set(k, src.values[k])
	}
}

type siiTokenKind int

const (
	tokEOF siiTokenKind = iota
	tokIdent
	tokString
	tokNumber
	tokHex
	tokBinaryFloat
	tokInclude
	tokSymbol
)

type siiToken struct {
	kind siiTokenKind
	text string
	line int
}

func isSIISpace(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }

func isSIIStructural(c byte) bool {
	return c == '{' || c == '}' || c == '[' || c == ']' || c == ':' || c == '(' || c == ')' || c == ',' || c == '"'
}

func isHexByte(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// lexSII tokenises SII text per REQ-PARSER-SII-004 (comments, escapes, include
// directives, numeric/binary-float/hex literals and structural symbols).
func lexSII(text string) ([]siiToken, error) {
	var out []siiToken
	line := 1
	i := 0
	for i < len(text) {
		c := text[i]
		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '/' && i+1 < len(text) && text[i+1] == '/':
			for i < len(text) && text[i] != '\n' {
				i++
			}
		case c == '#':
			for i < len(text) && text[i] != '\n' {
				i++
			}
		case c == '"':
			start := i
			startLine := line
			i++
			terminated := false
			for i < len(text) {
				if text[i] == '\\' {
					i += 2
					continue
				}
				if text[i] == '"' {
					i++
					terminated = true
					break
				}
				if text[i] == '\n' {
					line++
				}
				i++
			}
			if !terminated {
				return nil, fmt.Errorf("unterminated string at line %d", startLine)
			}
			out = append(out, siiToken{kind: tokString, text: text[start:i], line: startLine})
		case c == '@':
			if strings.HasPrefix(text[i:], "@include") {
				out = append(out, siiToken{kind: tokInclude, text: "@include", line: line})
				i += len("@include")
			} else {
				return nil, fmt.Errorf("unexpected '@' at line %d", line)
			}
		case c == '&':
			start := i
			i++
			for i < len(text) && isHexByte(text[i]) {
				i++
			}
			if i-start != 9 {
				return nil, fmt.Errorf("invalid binary float token %q at line %d", text[start:i], line)
			}
			out = append(out, siiToken{kind: tokBinaryFloat, text: text[start:i], line: line})
		case isSIIStructural(c):
			if c == '"' {
				// handled above
				return nil, fmt.Errorf("unexpected quote at line %d", line)
			}
			out = append(out, siiToken{kind: tokSymbol, text: string(c), line: line})
			i++
		default:
			start := i
			for i < len(text) && !isSIISpace(text[i]) && !isSIIStructural(text[i]) && text[i] != '&' && text[i] != '@' {
				i++
			}
			if i == start {
				return nil, fmt.Errorf("cannot lex input at line %d", line)
			}
			tok := text[start:i]
			kind := tokIdent
			switch {
			case isHexLiteral(tok):
				kind = tokHex
			case isNumberLiteral(tok):
				kind = tokNumber
			}
			out = append(out, siiToken{kind: kind, text: tok, line: line})
		}
	}
	out = append(out, siiToken{kind: tokEOF, line: line})
	return out, nil
}

func isHexLiteral(s string) bool {
	if len(s) < 3 || s[0] != '0' || s[1] != 'x' {
		return false
	}
	for i := 2; i < len(s); i++ {
		if !isHexByte(s[i]) {
			return false
		}
	}
	return true
}

func isNumberLiteral(s string) bool {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	startInt := i
	if i < len(s) && s[i] == '0' {
		i++
	} else if i < len(s) && s[i] >= '1' && s[i] <= '9' {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	} else {
		return false
	}
	if i == startInt {
		return false
	}
	if i < len(s) && s[i] == '.' {
		i++
		frac := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == frac {
			return false
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		exp := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == exp {
			return false
		}
	}
	return i == len(s)
}

// parseSIIText parses SII text into the P1-compatible JSON value tree while
// collecting every @include path in source order (REQ-PARSER-SII/JOSN,
// REQ-PARSER-DEF-004).
func parseSIIText(data []byte) (*jsonObject, []string, error) {
	if len(data) >= 3 && string(data[:3]) == "3nK" {
		dec, err := sii.Decrypt3nk(data)
		if err != nil {
			return nil, nil, err
		}
		data = dec
	}
	toks, err := lexSII(string(data))
	if err != nil {
		return nil, nil, err
	}
	p := &siiParser{toks: toks}
	root := newJSONObject()
	if p.peek().kind == tokIdent && p.peek().text == "SiiNunit" {
		p.next()
		if err := p.expectSymbol("{"); err != nil {
			return nil, nil, err
		}
		if err := p.parseUnits(root, true); err != nil {
			return nil, nil, err
		}
		if err := p.expectSymbol("}"); err != nil {
			return nil, nil, err
		}
	} else if err := p.parseUnits(root, false); err != nil {
		return nil, nil, err
	}
	if p.peek().kind != tokEOF {
		return nil, nil, fmt.Errorf("unexpected token %q at line %d", p.peek().text, p.peek().line)
	}
	return root, p.includes, nil
}

type siiParser struct {
	toks     []siiToken
	pos      int
	includes []string
}

func (p *siiParser) peek() siiToken { return p.toks[p.pos] }

func (p *siiParser) next() siiToken {
	t := p.toks[p.pos]
	if t.kind != tokEOF {
		p.pos++
	}
	return t
}

func (p *siiParser) expectSymbol(s string) error {
	t := p.peek()
	if t.kind != tokSymbol || t.text != s {
		return fmt.Errorf("expected %q at line %d, got %q", s, t.line, t.text)
	}
	p.next()
	return nil
}

func (p *siiParser) parseUnits(root *jsonObject, wrapped bool) error {
	for {
		t := p.peek()
		if t.kind == tokInclude {
			p.collectInclude()
			continue
		}
		if wrapped && t.kind == tokSymbol && t.text == "}" {
			return nil
		}
		if t.kind == tokEOF {
			if wrapped {
				return fmt.Errorf("unexpected end of input, expected '}'")
			}
			return nil
		}
		if err := p.parseUnit(root); err != nil {
			return err
		}
	}
}

func (p *siiParser) collectInclude() {
	p.next()
	pathTok := p.next()
	if pathTok.kind != tokString {
		// keep the parser usable but the include cannot be resolved
		p.includes = append(p.includes, "")
		return
	}
	p.includes = append(p.includes, unquoteSII(pathTok.text))
}

func (p *siiParser) parseUnit(root *jsonObject) error {
	first := p.next()
	if first.kind != tokIdent {
		return fmt.Errorf("expected object name at line %d, got %q", first.line, first.text)
	}
	if err := p.expectSymbol(":"); err != nil {
		return err
	}
	second := p.next()
	var secondKey string
	switch second.kind {
	case tokIdent:
		secondKey = second.text
	case tokString:
		secondKey = unquoteSII(second.text)
	default:
		return fmt.Errorf("expected object type at line %d, got %q", second.line, second.text)
	}
	if err := p.expectSymbol("{"); err != nil {
		return err
	}
	props, err := p.parseBody()
	if err != nil {
		return err
	}
	p.visitObject(root, first.text, secondKey, props)
	return nil
}

func (p *siiParser) expectSymbolClose() error { return p.expectSymbol("}") }

// parseBody parses an object body: direct properties (with optional array
// indexes), nested objects and @include directives (REQ-PARSER-SII-006/008).
func (p *siiParser) parseBody() (*jsonObject, error) {
	obj := newJSONObject()
	arrays := map[string][]any{}
	var arrayOrder []string
	// reserveArrayPosition records the first indexed occurrence so the JSON key
	// keeps its source position while elements keep appending (REQ-PARSER-SII-008).
	reserveArrayPosition := func(key string) {
		if _, ok := arrays[key]; !ok {
			arrayOrder = append(arrayOrder, key)
			obj.Set(key, []any{})
		}
	}
	for {
		t := p.peek()
		if t.kind == tokInclude {
			p.collectInclude()
			continue
		}
		if t.kind == tokSymbol && t.text == "}" {
			break
		}
		if t.kind == tokEOF {
			return nil, fmt.Errorf("unexpected end of input inside object")
		}
		keyTok := p.next()
		if keyTok.kind != tokIdent {
			return nil, fmt.Errorf("expected property name at line %d, got %q", keyTok.line, keyTok.text)
		}
		key := camelCase(keyTok.text)
		indexed := false
		if p.peek().kind == tokSymbol && p.peek().text == "[" {
			indexed = true
			p.next()
			if p.peek().kind == tokNumber {
				p.next()
			}
			if err := p.expectSymbol("]"); err != nil {
				return nil, err
			}
		}
		if err := p.expectSymbol(":"); err != nil {
			return nil, err
		}
		// Nested object header: <Property> ':' (<Property>|String) '{'.
		next := p.peek()
		if next.kind == tokIdent || next.kind == tokString {
			after := p.toks[p.pos+1]
			if after.kind == tokSymbol && after.text == "{" {
				p.next()
				p.next() // '{'
				props, err := p.parseBody()
				if err != nil {
					return nil, err
				}
				secondKey := next.text
				if next.kind == tokString {
					secondKey = unquoteSII(next.text)
				}
				p.visitObject(obj, key, secondKey, props)
				continue
			}
		}
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		if indexed {
			reserveArrayPosition(key)
			arrays[key] = append(arrays[key], value)
		} else {
			obj.Set(key, value)
		}
	}
	if err := p.expectSymbolClose(); err != nil {
		return nil, err
	}
	for _, key := range arrayOrder {
		obj.Set(key, arrays[key])
	}
	return obj, nil
}

func (p *siiParser) visitObject(parent *jsonObject, first, second string, props *jsonObject) {
	rootKey := camelCase(first)
	if existing, ok := parent.Get(rootKey); ok {
		if target, ok := existing.(*jsonObject); ok {
			if prev, ok := target.Get(second); ok {
				if prevObj, ok := prev.(*jsonObject); ok {
					mergeJSONObjects(prevObj, props)
					return
				}
			}
			target.Set(second, props)
			return
		}
	}
	target := newJSONObject()
	target.Set(second, props)
	parent.Set(rootKey, target)
}

func (p *siiParser) parseValue() (any, error) {
	t := p.next()
	switch t.kind {
	case tokIdent:
		if t.text == "nil" {
			return nil, nil
		}
		return t.text, nil
	case tokString:
		return unquoteSII(t.text), nil
	case tokNumber:
		return parseSIINumber(t.text)
	case tokHex:
		return parseSIIHex(t.text)
	case tokBinaryFloat:
		return parseSIIBinaryFloat(t.text)
	case tokSymbol:
		switch t.text {
		case "{":
			// numberAuxTuple: '{' number (',' number)* '}'
			var out []any
			for {
				if p.peek().kind == tokSymbol && p.peek().text == "}" {
					p.next()
					break
				}
				if p.peek().kind == tokSymbol && p.peek().text == "," {
					p.next()
					continue
				}
				if p.peek().kind == tokEOF {
					return nil, fmt.Errorf("unexpected end of input inside tuple")
				}
				v, err := p.parseValue()
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			}
			return out, nil
		case "(":
			var out []any
			for {
				if p.peek().kind == tokSymbol && p.peek().text == ")" {
					p.next()
					break
				}
				if p.peek().kind == tokSymbol && p.peek().text == "," {
					p.next()
					continue
				}
				if p.peek().kind == tokEOF {
					return nil, fmt.Errorf("unexpected end of input inside tuple")
				}
				v, err := p.parseValue()
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			}
			return out, nil
		}
	}
	return nil, fmt.Errorf("unexpected property value %q at line %d", t.text, t.line)
}

func parseSIINumber(text string) (any, error) {
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil, fmt.Errorf("could not parse number: %s", text)
	}
	if isUnsignedIntegerText(text) && f > maxSafeInteger {
		u, err := strconv.ParseUint(text, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("integer literal out of range: %s", text)
		}
		return u, nil
	}
	return f, nil
}

func isUnsignedIntegerText(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseSIIHex(text string) (any, error) {
	u, err := strconv.ParseUint(text[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("could not parse hex literal: %s", text)
	}
	if u <= uint64(maxSafeInteger) {
		return float64(u), nil
	}
	return u, nil
}

func parseSIIBinaryFloat(text string) (any, error) {
	u, err := strconv.ParseUint(text[1:], 16, 32)
	if err != nil {
		return nil, fmt.Errorf("could not parse binary float: %s", text)
	}
	if u == 0x7f7fffff {
		return nil, nil
	}
	return float64(math.Float32frombits(uint32(u))), nil
}

const maxSafeInteger = 1<<53 - 1

// unquoteSII removes the surrounding quotes and applies the P1 escape rules
// (\" and \xNN byte runs decoded as UTF-8; other backslashes preserved).
func unquoteSII(s string) string {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return s
	}
	body := s[1 : len(s)-1]
	var out []byte
	for i := 0; i < len(body); i++ {
		if body[i] == '\\' && i+1 < len(body) {
			if body[i+1] == '"' {
				out = append(out, '"')
				i++
				continue
			}
			if body[i+1] == 'x' && i+3 < len(body) && isHexByte(body[i+2]) && isHexByte(body[i+3]) {
				v, err := strconv.ParseUint(body[i+2:i+4], 16, 8)
				if err == nil {
					out = append(out, byte(v))
					i += 3
					continue
				}
			}
			out = append(out, '\\')
			continue
		}
		out = append(out, body[i])
	}
	if !utf8.Valid(out) {
		return strings.ToValidUTF8(string(out), "\uFFFD")
	}
	return string(out)
}

// camelCase implements the SII root/property snake_to_camel conversion
// (REQ-PARSER-JSON-001): /(_[a-z0-9])/g replaced by the uppercase character.
func camelCase(s string) string {
	if !strings.ContainsRune(s, '_') {
		return s
	}
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '_' && i+1 < len(s) {
			next := s[i+1]
			if (next >= 'a' && next <= 'z') || (next >= '0' && next <= '9') {
				if next >= 'a' && next <= 'z' {
					out = append(out, next-'a'+'A')
				} else {
					out = append(out, next)
				}
				i++
				continue
			}
		}
		out = append(out, c)
	}
	return string(out)
}
