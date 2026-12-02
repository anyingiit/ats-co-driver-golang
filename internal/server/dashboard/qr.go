package dashboard

import "errors"

// QR encoding parameters for the dashboard /api/qr.svg endpoint (byte mode,
// error correction level L, versions 1-2; larger payloads are rejected).
type qrParams struct {
	size          int
	dataCodewords int
	eccCodewords  int
	alignment     []int
}

var qrVersions = []qrParams{
	{size: 21, dataCodewords: 19, eccCodewords: 7},
	{size: 25, dataCodewords: 34, eccCodewords: 10, alignment: []int{6, 18}},
}

var qrExp [512]byte
var qrLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		qrExp[i] = byte(x)
		qrLog[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		qrExp[i] = qrExp[i-255]
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return qrExp[int(qrLog[a])+int(qrLog[b])]
}

func rsEncode(data []byte, eccLen int) []byte {
	gen := []byte{1}
	for i := 0; i < eccLen; i++ {
		next := make([]byte, len(gen)+1)
		root := qrExp[i]
		for j := range gen {
			next[j] ^= gen[j]
			next[j+1] ^= gfMul(gen[j], root)
		}
		gen = next
	}
	res := make([]byte, eccLen)
	for _, d := range data {
		factor := d ^ res[0]
		copy(res, res[1:])
		res[eccLen-1] = 0
		for i := 0; i < eccLen; i++ {
			res[i] ^= gfMul(gen[eccLen-i], factor)
		}
	}
	return res
}

// QRMatrix encodes payload bytes into a QR module matrix (true = dark).
func QRMatrix(payload []byte) ([][]bool, error) {
	version := -1
	for i, p := range qrVersions {
		if len(payload) <= p.dataCodewords-2 { // 2 header bytes (mode+length)
			version = i
			break
		}
	}
	if version < 0 {
		return nil, errors.New("qr: payload too large")
	}
	p := qrVersions[version]
	bits := []bool{}
	add := func(v uint, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, (v>>uint(i))&1 == 1)
		}
	}
	add(4, 4)
	add(uint(len(payload)), 8)
	for _, b := range payload {
		add(uint(b), 8)
	}
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	codewords := make([]byte, len(bits)/8)
	for i := range codewords {
		for j := 0; j < 8; j++ {
			if bits[i*8+j] {
				codewords[i] |= 1 << uint(7-j)
			}
		}
	}
	for len(codewords) < p.dataCodewords {
		codewords = append(codewords, 0xEC)
		if len(codewords) < p.dataCodewords {
			codewords = append(codewords, 0x11)
		}
	}
	codewords = codewords[:p.dataCodewords]
	all := append(append([]byte{}, codewords...), rsEncode(codewords, p.eccCodewords)...)
	m := newMatrix(p.size)
	drawFunctionPatterns(m, p)
	placeCodewords(m, all, p.size)
	mask0(m, p)
	placeFormat(m, p.size)
	return m, nil
}

func newMatrix(n int) [][]bool {
	m := make([][]bool, n)
	for i := range m {
		m[i] = make([]bool, n)
	}
	return m
}

func drawFunctionPatterns(m [][]bool, p qrParams) {
	n := p.size
	finder := func(r, c int) {
		for dr := -1; dr <= 7; dr++ {
			for dc := -1; dc <= 7; dc++ {
				rr, cc := r+dr, c+dc
				if rr < 0 || rr >= n || cc < 0 || cc >= n {
					continue
				}
				on := (dr >= 0 && dr <= 6 && (dc == 0 || dc == 6)) ||
					(dc >= 0 && dc <= 6 && (dr == 0 || dr == 6)) ||
					(dr >= 2 && dr <= 4 && dc >= 2 && dc <= 4)
				m[rr][cc] = on
			}
		}
	}
	finder(0, 0)
	finder(0, n-7)
	finder(n-7, 0)
	for i := 8; i < n-8; i++ {
		m[6][i] = i%2 == 0
		m[i][6] = i%2 == 0
	}
	for _, r := range p.alignment {
		for _, c := range p.alignment {
			if (r == 6 && c == 6) || (r == 6 && c == n-7) || (r == n-7 && c == 6) {
				continue
			}
			for dr := -2; dr <= 2; dr++ {
				for dc := -2; dc <= 2; dc++ {
					on := dr == -2 || dr == 2 || dc == -2 || dc == 2 || (dr == 0 && dc == 0)
					m[r+dr][c+dc] = on
				}
			}
		}
	}
	m[n-8][8] = true // dark module
}

func isFunction(m [][]bool, p qrParams, r, c int) bool {
	n := p.size
	if r < 9 && c < 9 {
		return true
	}
	if r < 9 && c >= n-8 {
		return true
	}
	if r >= n-8 && c < 9 {
		return true
	}
	if r == 6 || c == 6 {
		return true
	}
	for _, ar := range p.alignment {
		for _, ac := range p.alignment {
			if r >= ar-2 && r <= ar+2 && c >= ac-2 && c <= ac+2 {
				return true
			}
		}
	}
	return false
}

func placeCodewords(m [][]bool, data []byte, n int) {
	p := qrParams{size: n}
	for _, v := range qrVersions {
		if v.size == n {
			p = v
		}
	}
	i := 0
	up := true
	for col := n - 1; col > 0; col -= 2 {
		if col == 6 {
			col--
		}
		for k := 0; k < n; k++ {
			row := k
			if up {
				row = n - 1 - k
			}
			for j := 0; j < 2; j++ {
				c := col - j
				if isFunction(m, p, row, c) {
					continue
				}
				var bit bool
				if i/8 < len(data) {
					bit = data[i/8]>>uint(7-i%8)&1 == 1
				}
				m[row][c] = bit
				i++
			}
		}
		up = !up
	}
}

func mask0(m [][]bool, p qrParams) {
	n := len(m)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if isFunction(m, p, r, c) {
				continue
			}
			if (r+c)%2 == 0 {
				m[r][c] = !m[r][c]
			}
		}
	}
}

func placeFormat(m [][]bool, n int) {
	format := uint(8) // ECC L (01) << 3 | mask 0
	rem := format << 10
	for i := 14; i >= 10; i-- {
		if rem&(1<<uint(i)) != 0 {
			rem ^= 0x537 << uint(i-10)
		}
	}
	bits := (format << 10) | rem
	bits ^= 0x5412
	get := func(i int) bool { return bits>>uint(i)&1 == 1 }
	for i := 0; i <= 5; i++ {
		m[8][i] = get(i)
	}
	m[8][7] = get(6)
	m[8][8] = get(7)
	m[7][8] = get(8)
	for i := 9; i <= 14; i++ {
		m[14-i][8] = get(i)
	}
	for i := 0; i <= 7; i++ {
		m[n-1-i][8] = get(i)
	}
	for i := 8; i <= 14; i++ {
		m[8][n-15+i] = get(i)
	}
	m[n-8][8] = true
}

// QRSVG renders a QR matrix as an SVG string with a 4-module quiet zone.
func QRSVG(m [][]bool) string {
	n := len(m)
	scale := 8
	quiet := 4
	total := (n + quiet*2) * scale
	out := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"")
	out = appendInt(out, total)
	out = append(out, "\" height=\""...)
	out = appendInt(out, total)
	out = append(out, "\" viewBox=\"0 0 "...)
	out = appendInt(out, total)
	out = append(out, " 0 0 "...)
	out = append(out, "\"><rect width=\"100%\" height=\"100%\" fill=\"#fff\"/>"...)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if m[r][c] {
				out = append(out, "<rect x=\""...)
				out = appendInt(out, (c+quiet)*scale)
				out = append(out, "\" y=\""...)
				out = appendInt(out, (r+quiet)*scale)
				out = append(out, "\" width=\""...)
				out = appendInt(out, scale)
				out = append(out, "\" height=\""...)
				out = appendInt(out, scale)
				out = append(out, "\"/>"...)
			}
		}
	}
	out = append(out, "</svg>"...)
	return string(out)
}

func appendInt(b []byte, v int) []byte { return append(b, []byte(itoa(v))...) }
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	buf := [12]byte{}
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
