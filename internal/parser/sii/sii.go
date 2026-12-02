// Package sii implements the text SII lexer/parser, 3nk decryption and the
// SII-to-JSON conversion (REQ-PARSER-SII/JSON; P4-W3).
package sii

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokIdent
	tokString
	tokNumber
	tokHexFloat
	tokSymbol
	tokInclude
)

type token struct {
	kind tokenKind
	text string
	line int
}

func lex(data []byte) ([]token, error) {
	s := string(data)
	var out []token
	line := 1
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '#':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '"':
			start := i
			i++
			for i < len(s) {
				if s[i] == '\\' {
					i += 2
					continue
				}
				if i < len(s) && s[i] == '"' {
					i++
					break
				}
				if i < len(s) && s[i] == '\n' {
					line++
				}
				i++
			}
			if i > len(s) || s[i-1] != '"' {
				return nil, fmt.Errorf("unterminated string at line %d", line)
			}
			out = append(out, token{tokString, s[start:i], line})
		case c == '&':
			start := i
			i++
			for i < len(s) && isHex(s[i]) {
				i++
			}
			if i-start != 9 {
				return nil, fmt.Errorf("invalid binary float token %q at line %d", s[start:i], line)
			}
			out = append(out, token{tokHexFloat, s[start:i], line})
		case c == '@':
			start := i
			for i < len(s) && !isSpace(s[i]) {
				i++
			}
			out = append(out, token{tokInclude, s[start:i], line})
		case c == '-' || c == '+' || (c >= '0' && c <= '9'):
			start := i
			i++
			for i < len(s) && (s[i] == '.' || s[i] == 'e' || s[i] == 'E' || s[i] == '+' || s[i] == '-' || (s[i] >= '0' && s[i] <= '9')) {
				if (s[i] == '+' || s[i] == '-') && s[i-1] != 'e' && s[i-1] != 'E' {
					break
				}
				i++
			}
			out = append(out, token{tokNumber, s[start:i], line})
		case c == '{' || c == '}' || c == '[' || c == ']' || c == ':' || c == '(' || c == ')' || c == ',':
			out = append(out, token{tokSymbol, string(c), line})
			i++
		default:
			start := i
			for i < len(s) && !isSpace(s[i]) && !strings.ContainsRune("{}[]:(),", rune(s[i])) && s[i] != '"' {
				i++
			}
			if i == start {
				return nil, fmt.Errorf("unexpected character %q at line %d", s[i], line)
			}
			out = append(out, token{tokIdent, s[start:i], line})
		}
	}
	out = append(out, token{tokEOF, "", line})
	return out, nil
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }
func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// Decrypt3nk decrypts a 3nK-encrypted SII payload (REQ-PARSER-SII-002).
func Decrypt3nk(b []byte) ([]byte, error) {
	if len(b) < 6 {
		return nil, fmt.Errorf("3nk payload too short: %d", len(b))
	}
	if string(b[:3]) != "3nK" {
		return b, nil
	}
	key := b[5]
	out := make([]byte, len(b)-6)
	copy(out, b[6:])
	for i := range out {
		out[i] = (((key << 2) ^ (key ^ 0xFF)) << 3) ^ key ^ out[i]
		key++
	}
	return out, nil
}

// ParseText parses SII text (already decrypted) into the P1-compatible JSON map.
func ParseText(data []byte) (map[string]any, error) {
	if len(data) >= 3 && string(data[:3]) == "3nK" {
		dec, err := Decrypt3nk(data)
		if err != nil {
			return nil, err
		}
		data = dec
	}
	toks, err := lex(data)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	if err := p.expectIdent("SiiNunit"); err != nil {
		return nil, err
	}
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	root := map[string]any{}
	for !p.is("}") && !p.isEOF() {
		if p.peek().kind == tokInclude {
			p.next()
			if p.peek().kind == tokString {
				p.next()
			}
			continue
		}
		name, err := p.ident()
		if err != nil {
			return nil, err
		}
		if err := p.expect(":"); err != nil {
			return nil, err
		}
		typ, err := p.ident()
		if err != nil {
			return nil, err
		}
		if err := p.expect("{"); err != nil {
			return nil, err
		}
		obj, err := p.properties("}")
		if err != nil {
			return nil, err
		}
		if err := p.expect("}"); err != nil {
			return nil, err
		}
		root[camel(name)] = map[string]any{typ: obj}
	}
	if err := p.expect("}"); err != nil {
		return nil, err
	}
	return root, nil
}

type parser struct {
	toks []token
	pos  int
}

func (p *parser) next() token { t := p.toks[p.pos]; p.pos++; return t }
func (p *parser) peek() token { return p.toks[p.pos] }
func (p *parser) isEOF() bool { return p.peek().kind == tokEOF }
func (p *parser) is(sym string) bool {
	t := p.peek()
	return t.kind == tokSymbol && t.text == sym
}
func (p *parser) expect(sym string) error {
	if !p.is(sym) {
		return fmt.Errorf("expected %q at line %d, got %q", sym, p.peek().line, p.peek().text)
	}
	p.next()
	return nil
}
func (p *parser) expectIdent(want string) error {
	t := p.peek()
	if t.kind != tokIdent || t.text != want {
		return fmt.Errorf("expected %q at line %d, got %q", want, t.line, t.text)
	}
	p.next()
	return nil
}
func (p *parser) ident() (string, error) {
	t := p.next()
	if t.kind != tokIdent && t.kind != tokSymbol {
		return "", fmt.Errorf("expected identifier at line %d, got %q", t.line, t.text)
	}
	return t.text, nil
}

func (p *parser) properties(end string) (map[string]any, error) {
	obj := map[string]any{}
	arrays := map[string][]any{}
	for !p.is(end) && !p.isEOF() {
		key, err := p.ident()
		if err != nil {
			return nil, err
		}
		idx := -1
		if p.is("[") {
			p.next()
			n, err := p.number()
			if err != nil {
				return nil, err
			}
			idx = int(n)
			if err := p.expect("]"); err != nil {
				return nil, err
			}
		}
		if err := p.expect(":"); err != nil {
			return nil, err
		}
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		if idx >= 0 {
			for len(arrays[key]) <= idx {
				arrays[key] = append(arrays[key], nil)
			}
			arrays[key][idx] = v
		} else {
			obj[key] = v
		}
	}
	for k, arr := range arrays {
		clean := make([]any, len(arr))
		copy(clean, arr)
		obj[k] = clean
	}
	return obj, nil
}

func (p *parser) number() (float64, error) {
	t := p.next()
	if t.kind != tokNumber {
		return 0, fmt.Errorf("expected number at line %d, got %q", t.line, t.text)
	}
	return strconv.ParseFloat(t.text, 64)
}

func (p *parser) value() (any, error) {
	t := p.peek()
	switch t.kind {
	case tokNumber:
		p.next()
		return strconv.ParseFloat(t.text, 64)
	case tokString:
		p.next()
		return unquote(t.text)
	case tokHexFloat:
		p.next()
		v, err := strconv.ParseUint(t.text[1:], 16, 32)
		if err != nil {
			return nil, fmt.Errorf("bad binary float %q", t.text)
		}
		bits := uint32(v)
		if bits == 0x7f7fffff {
			return nil, nil
		}
		return float64(math.Float32frombits(bits)), nil
	case tokIdent:
		p.next()
		return t.text, nil
	case tokSymbol:
		if t.text == "{" {
			p.next()
			obj, err := p.properties("}")
			if err != nil {
				return nil, err
			}
			if err := p.expect("}"); err != nil {
				return nil, err
			}
			return obj, nil
		}
		if t.text == "(" {
			// tuples are represented as arrays of scalar values
			p.next()
			var arr []any
			for !p.is(")") && !p.isEOF() {
				if p.is(",") {
					p.next()
					continue
				}
				v, err := p.value()
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			return arr, p.expect(")")
		}
	}
	return nil, fmt.Errorf("unexpected token %q at line %d", t.text, t.line)
}

func unquote(s string) (string, error) {
	if len(s) < 2 {
		return "", fmt.Errorf("bad string %q", s)
	}
	body := s[1 : len(s)-1]
	body = strings.ReplaceAll(body, "\\\"", "\"")
	var b strings.Builder
	for i := 0; i < len(body); i++ {
		if body[i] == '\\' && i+3 < len(body) && body[i+1] == 'x' {
			v, err := strconv.ParseUint(body[i+2:i+4], 16, 8)
			if err == nil {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(body[i])
	}
	return b.String(), nil
}

func camel(s string) string {
	if !strings.Contains(s, "_") {
		return s
	}
	parts := strings.Split(s, "_")
	out := parts[0]
	for _, p := range parts[1:] {
		if p == "" {
			continue
		}
		out += strings.ToUpper(p[:1]) + p[1:]
	}
	return out
}
