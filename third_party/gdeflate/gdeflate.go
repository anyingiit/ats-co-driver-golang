// Vendored GDeflate (DEFLATE64 variant) decoder (Apache-2.0 spec; MIT libdeflate reference semantics).
// Clean-room Go port for ATS Co-Driver; see NOTICE/LICENSE.
package gdeflate

import (
	"encoding/binary"
	"fmt"
	"os"
)

const gdNumStreams = 32

type copyReq struct{ length, dst int }

type bitReader struct {
	buf    [gdNumStreams]uint64
	left   [gdNumStreams]int
	idx    int
	in     []byte
	pos    int
	copies [gdNumStreams]*copyReq
}

func newBitReader(in []byte) *bitReader { return &bitReader{in: in} }

func gdFail(s *bitReader, code, outPos int) ([]byte, int) {
	if os.Getenv("GD_DEBUG") != "" {
		pending := 0
		for _, c := range s.copies {
			if c != nil {
				pending++
			}
		}
		fmt.Fprintf(os.Stderr, "gdfail code=%d pos=%d idx=%d left=%d outPos=%d pendingCopies=%d\n", code, s.pos, s.idx, s.left[s.idx], outPos, pending)
	}
	return nil, code
}

func (s *bitReader) ensure(n int) bool {
	if s.left[s.idx] >= n {
		return true
	}
	if s.pos+4 > len(s.in) {
		return false
	}
	w := binary.LittleEndian.Uint32(s.in[s.pos:])
	s.buf[s.idx] |= uint64(w) << uint(s.left[s.idx])
	s.left[s.idx] += 32
	s.pos += 4
	return s.left[s.idx] >= n
}
func (s *bitReader) bits(n int) (uint32, bool) {
	if !s.ensure(n) {
		return 0, false
	}
	return uint32(s.buf[s.idx] & ((uint64(1) << uint(n)) - 1)), true
}
func (s *bitReader) remove(n int) { s.buf[s.idx] >>= uint(n); s.left[s.idx] -= n }
func (s *bitReader) pop(n int) (uint32, bool) {
	v, ok := s.bits(n)
	if !ok {
		return 0, false
	}
	s.remove(n)
	return v, true
}
func (s *bitReader) advance() bool {
	if !s.ensure(gdNumStreams) {
		return false
	}
	s.idx = (s.idx + 1) % gdNumStreams
	return true
}

type huff struct{ codes []map[int]int }

func buildHuff(lens []int) (*huff, bool) {
	count := make([]int, 16)
	for _, l := range lens {
		if l < 0 || l > 15 {
			return nil, false
		}
		count[l]++
	}
	count[0] = 0
	left := 1
	for l := 1; l <= 15; l++ {
		left = left*2 - count[l]
		if left < 0 {
			return nil, false
		}
	}
	next := make([]int, 16)
	code := 0
	for l := 1; l <= 15; l++ {
		code = (code + count[l-1]) << 1
		next[l] = code
	}
	h := &huff{codes: make([]map[int]int, 16)}
	for i := range h.codes {
		h.codes[i] = map[int]int{}
	}
	for sym, l := range lens {
		if l == 0 {
			continue
		}
		if next[l] >= 1<<uint(l) {
			return nil, false
		}
		h.codes[l][next[l]] = sym
		next[l]++
	}
	return h, true
}

func (h *huff) decode(s *bitReader) (int, bool) {
	code := 0
	for l := 1; l <= 15; l++ {
		if s.left[s.idx] < 1 {
			// Should not happen on valid streams (ADVANCE keeps >=32 bits); treat as bad data.
			return 0, false
		}
		bit, _ := s.pop(1)
		code = (code << 1) | int(bit)
		if sym, ok := h.codes[l][code]; ok {
			return sym, true
		}
	}
	return 0, false
}

var (
	lengthBase  = [31]int{3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 3, 3, 3}
	extraLen    = [31]int{0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 16, 16, 16}
	offsetBase  = [32]int{1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577, 32769, 49153}
	extraOff    = [32]int{0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14}
	precodePerm = [19]int{16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15}
)

func staticCodes() (lit, off *huff, ok bool) {
	lens := make([]int, 288+32)
	for i := 0; i < 144; i++ {
		lens[i] = 8
	}
	for i := 144; i < 256; i++ {
		lens[i] = 9
	}
	for i := 256; i < 280; i++ {
		lens[i] = 7
	}
	for i := 280; i < 288; i++ {
		lens[i] = 8
	}
	for i := 288; i < 288+32; i++ {
		lens[i] = 5
	}
	lit, ok = buildHuff(lens[:288])
	if !ok {
		return nil, nil, false
	}
	off, ok = buildHuff(lens[288:])
	return lit, off, ok
}

// gdeflateDecompressPage decodes one GDEFLATE page into exactly outSize bytes.
// Return codes follow libdeflate: 0 success, 1 bad data, 2 short output, 3 insufficient space.
func DecompressPage(in []byte, outSize int) ([]byte, int) {
	s := newBitReader(in)
	outPos := 0
	for n := 0; n < gdNumStreams; n++ {
		if !s.advance() {
			return gdFail(s, 1, outPos)
		}
	}
	out := make([]byte, outSize)
	for {
		s.idx = 0
		if !s.ensure(gdNumStreams) {
			return gdFail(s, 1, outPos)
		}
		bfinal, ok := s.pop(1)
		if !ok {
			return gdFail(s, 1, outPos)
		}
		btype, ok := s.pop(2)
		if !ok {
			return gdFail(s, 1, outPos)
		}
		// C template: ENSURE_BITS(LOW_WATERMARK_BITS) right after BFINAL/BTYPE.
		if !s.ensure(gdNumStreams) {
			return gdFail(s, 1, outPos)
		}
		if os.Getenv("GD_TRACE") != "" {
			fmt.Fprintf(os.Stderr, "blockstart bfinal=%d btype=%d idx=%d left=%d pos=%d\n", bfinal, btype, s.idx, s.left[s.idx], s.pos)
		}
		var litH, offH *huff
		if btype == 2 { // dynamic
			if !s.ensure(gdNumStreams) {
				return gdFail(s, 1, outPos)
			}
			numLit, _ := s.pop(5)
			numOff, _ := s.pop(5)
			numExpl, _ := s.pop(4)
			nl := int(numLit) + 257
			no := int(numOff) + 1
			ne := int(numExpl) + 4
			if nl > 288 || no > 32 {
				return gdFail(s, 1, outPos)
			}
			preLens := make([]int, 19)
			if !s.ensure(gdNumStreams) {
				return gdFail(s, 1, outPos)
			}
			for i := 0; i < ne; i++ {
				v, ok := s.pop(3)
				if !ok {
					return gdFail(s, 1, outPos)
				}
				preLens[precodePerm[i]] = int(v)
				if !s.advance() {
					return gdFail(s, 1, outPos)
				}
			}
			if os.Getenv("GD_TRACE") != "" {
				fmt.Fprintf(os.Stderr, "header numLit=%d numOff=%d numExpl=%d preLens=%v\n", nl, no, ne, preLens)
			}
			preH, ok := buildHuff(preLens)
			if !ok {
				return gdFail(s, 1, outPos)
			}
			s.idx = 0
			lens := make([]int, nl+no+138)
			i := 0
			for i < nl+no {
				sym, ok := preH.decode(s)
				if !ok {
					return gdFail(s, 1, outPos)
				}
				if sym < 16 {
					lens[i] = sym
					i++
					if !s.advance() {
						return gdFail(s, 1, outPos)
					}
					continue
				}
				var rep, val int
				switch sym {
				case 16:
					if i == 0 {
						return gdFail(s, 1, outPos)
					}
					val = lens[i-1]
					v, ok := s.pop(2)
					if !ok {
						return gdFail(s, 1, outPos)
					}
					rep = 3 + int(v)
				case 17:
					v, ok := s.pop(3)
					if !ok {
						return gdFail(s, 1, outPos)
					}
					rep = 3 + int(v)
				case 18:
					v, ok := s.pop(7)
					if !ok {
						return gdFail(s, 1, outPos)
					}
					rep = 11 + int(v)
				default:
					return gdFail(s, 1, outPos)
				}
				if i+rep > len(lens) {
					return gdFail(s, 1, outPos)
				}
				for k := 0; k < rep; k++ {
					lens[i+k] = val
				}
				i += rep
				if !s.advance() {
					return gdFail(s, 1, outPos)
				}
			}
			if os.Getenv("GD_TRACE") != "" {
				nz := func(xs []int) []string {
					var out []string
					for i, l := range xs {
						if l != 0 {
							out = append(out, fmt.Sprintf("%d:%d", i, l))
						}
					}
					return out
				}
				fmt.Fprintf(os.Stderr, "litLens=%v offLens=%v\n", nz(lens[:nl]), nz(lens[nl:nl+no]))
			}
			litH, ok = buildHuff(lens[:nl])
			if !ok {
				return gdFail(s, 1, outPos)
			}
			offH, ok = buildHuff(lens[nl : nl+no])
			if !ok {
				return gdFail(s, 1, outPos)
			}
			s.idx = 0
		} else if btype == 1 {
			var ok bool
			litH, offH, ok = staticCodes()
			if !ok {
				return gdFail(s, 1, outPos)
			}
			s.idx = 0
		} else if btype == 0 { // uncompressed
			n, ok := s.pop(16)
			if !ok {
				return gdFail(s, 1, outPos)
			}
			length := int(n)
			if outPos+length > outSize {
				return gdFail(s, 3, outPos)
			}
			for k := 0; k < length; k++ {
				b, ok := s.pop(8)
				if !ok {
					return gdFail(s, 1, outPos)
				}
				out[outPos] = byte(b)
				outPos++
				if !s.advance() {
					return gdFail(s, 1, outPos)
				}
			}
			goto blockDone
		} else {
			return gdFail(s, 1, outPos)
		}

		for {
			if s.copies[s.idx] == nil {
				sym, ok := litH.decode(s)
				if os.Getenv("GD_TRACE") != "" && outPos < 400 {
					fmt.Fprintf(os.Stderr, "sym outPos=%d idx=%d ok=%v sym=%d left=%d pos=%d\n", outPos, s.idx, ok, sym, s.left[s.idx], s.pos)
				}
				if !ok {
					return gdFail(s, 1, outPos)
				}
				if sym < 256 {
					if outPos >= outSize {
						return gdFail(s, 3, outPos)
					}
					out[outPos] = byte(sym)
					outPos++
					if !s.advance() {
						return gdFail(s, 1, outPos)
					}
					continue
				}
				if sym == 256 {
					break
				}
				lb := sym - 257
				if lb < 0 || lb >= 31 {
					if os.Getenv("GD_TRACE") != "" {
						fmt.Fprintf(os.Stderr, "invalid length sym=%d outPos=%d idx=%d left=%d pos=%d\n", sym, outPos, s.idx, s.left[s.idx], s.pos)
					}
					return gdFail(s, 1, outPos)
				}
				ev, ok := s.pop(extraLen[lb])
				if !ok {
					return gdFail(s, 1, outPos)
				}
				length := lengthBase[lb] + int(ev)
				if length <= 0 || outPos+length > outSize {
					return gdFail(s, 3, outPos)
				}
				s.copies[s.idx] = &copyReq{length: length, dst: outPos}
				outPos += length
				if !s.advance() {
					return gdFail(s, 1, outPos)
				}
				continue
			}
			req := s.copies[s.idx]
			sym, ok := offH.decode(s)
			if os.Getenv("GD_DEBUG") != "" {
				fmt.Fprintf(os.Stderr, "copy: outPos=%d idx=%d dst=%d len=%d offSym=%d ok=%v\n", outPos, s.idx, req.dst, req.length, sym, ok)
			}
			if !ok {
				return gdFail(s, 1, outPos)
			}
			if sym < 0 || sym >= 32 {
				return gdFail(s, 1, outPos)
			}
			ev, ok := s.pop(extraOff[sym])
			if !ok {
				return gdFail(s, 1, outPos)
			}
			offset := offsetBase[sym] + int(ev)
			if offset <= 0 || offset > outPos {
				return gdFail(s, 1, outPos)
			}
			if req.dst < 0 || req.dst+req.length > outSize || req.dst-offset < 0 {
				return gdFail(s, 1, outPos)
			}
			for k := 0; k < req.length; k++ {
				out[req.dst+k] = out[req.dst-offset+k]
			}
			s.copies[s.idx] = nil
			if !s.advance() {
				return gdFail(s, 1, outPos)
			}
		}

	blockDone:
		for n := 0; n < gdNumStreams; n++ {
			if req := s.copies[s.idx]; req != nil {
				sym, ok := offH.decode(s)
				if os.Getenv("GD_TRACE") != "" {
					fmt.Fprintf(os.Stderr, "blockDone copy: n=%d idx=%d dst=%d len=%d offSym=%d ok=%v left=%d pos=%d outPos=%d\n", n, s.idx, req.dst, req.length, sym, ok, s.left[s.idx], s.pos, outPos)
				}
				if !ok {
					return gdFail(s, 1, outPos)
				}
				if sym < 0 || sym >= 30 {
					return gdFail(s, 1, outPos)
				}
				ev, ok := s.pop(extraOff[sym])
				if !ok {
					return gdFail(s, 1, outPos)
				}
				offset := offsetBase[sym] + int(ev)
				if os.Getenv("GD_TRACE") != "" {
					fmt.Fprintf(os.Stderr, "blockDone offset: sym=%d extra=%d off=%d outPos=%d dst=%d\n", sym, ev, offset, outPos, req.dst)
				}
				if offset <= 0 || offset > outPos {
					return gdFail(s, 1, outPos)
				}
				if req.dst+req.length > outSize || req.dst-offset < 0 {
					return gdFail(s, 1, outPos)
				}
				for k := 0; k < req.length; k++ {
					out[req.dst+k] = out[req.dst-offset+k]
				}
				s.copies[s.idx] = nil
			}
			if !s.advance() {
				return gdFail(s, 1, outPos)
			}
		}
		if bfinal == 1 {
			break
		}
	}
	if outPos != outSize {
		return gdFail(s, 2, outPos)
	}
	return out, 0
}

func DecompressTileStream(stream []byte, uncompressedSize int) ([]byte, error) {
	if len(stream) < 12 {
		return nil, fmt.Errorf("gdeflate stream too short")
	}
	numTiles := int(binary.LittleEndian.Uint16(stream[2:4]))
	if numTiles <= 0 {
		return nil, fmt.Errorf("gdeflate stream has no tiles")
	}
	offsetsLen := 4 * (numTiles - 1)
	if 12+offsetsLen > len(stream) {
		return nil, fmt.Errorf("gdeflate tile offsets out of range")
	}
	data := stream[12+offsetsLen:]
	out := make([]byte, 0, numTiles*65536)
	remaining := uncompressedSize
	for i := 0; i < numTiles; i++ {
		start := 0
		if i > 0 {
			start = int(binary.LittleEndian.Uint32(stream[12+4*(i-1):]))
		}
		end := len(data)
		if i < numTiles-1 {
			end = int(binary.LittleEndian.Uint32(stream[12+4*i:]))
		}
		if start < 0 || end < start || end > len(data) {
			return nil, fmt.Errorf("gdeflate tile %d out of range (%d..%d of %d)", i, start, end, len(data))
		}
		pageData := make([]byte, end-start+4)
		copy(pageData, data[start:end])
		// Small resources (e.g. 128x32 TOBJ icons) have a single page smaller
		// than the 64 KiB GDEFLATE page size; decompress it to the exact size.
		pageSize := 65536
		if remaining < pageSize {
			pageSize = remaining
		}
		page, code := DecompressPage(pageData, pageSize)
		if code != 0 {
			return nil, fmt.Errorf("gdeflate error: %d", code)
		}
		out = append(out, page...)
		remaining -= len(page)
		if remaining <= 0 {
			break
		}
	}
	if len(out) < uncompressedSize {
		return nil, fmt.Errorf("gdeflate short output: %d < %d", len(out), uncompressedSize)
	}
	return out[:uncompressedSize], nil
}
