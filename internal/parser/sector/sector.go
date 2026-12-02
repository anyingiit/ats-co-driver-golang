// Package sector implements the SCS sector (.base/.aux) parser.
// W3d slice: header/nodes/Compound + consumed variants Road/Prefab/Model/
// Company/City/MapOverlay/Ferry/Trajectory. Internal readers panic on malformed
// input; ParseSector recovers and returns an error (no panics escape).
package sector

import (
	"encoding/binary"
	"fmt"
	"math"
)

const versionExpected = 907

var warnVersions = map[uint32]bool{}

type Node struct {
	UID               uint64
	X, Y, Z           float64
	Rotation          float64
	RotationQuat      [4]float32
	ForwardItemUID    uint64
	BackwardItemUID   uint64
	ForwardCountryID  uint32
	BackwardCountryID uint32
}

type Result struct {
	Items []map[string]any
	Nodes []Node
}

type readError struct{ msg string }

func (e readError) Error() string { return e.msg }

type reader struct {
	b   []byte
	pos int
}

func (r *reader) need(n int) {
	if n < 0 || r.pos+n > len(r.b) {
		panic(readError{fmt.Sprintf("sector truncated at %d (need %d)", r.pos, n)})
	}
}
func (r *reader) u8() uint8 { r.need(1); v := r.b[r.pos]; r.pos++; return v }
func (r *reader) u16() uint16 {
	r.need(2)
	v := binary.LittleEndian.Uint16(r.b[r.pos:])
	r.pos += 2
	return v
}
func (r *reader) u32() uint32 {
	r.need(4)
	v := binary.LittleEndian.Uint32(r.b[r.pos:])
	r.pos += 4
	return v
}
func (r *reader) u64() uint64 {
	r.need(8)
	v := binary.LittleEndian.Uint64(r.b[r.pos:])
	r.pos += 8
	return v
}
func (r *reader) i32() int32     { return int32(r.u32()) }
func (r *reader) f32() float32   { return math.Float32frombits(r.u32()) }
func (r *reader) f3() [3]float32 { return [3]float32{r.f32(), r.f32(), r.f32()} }
func (r *reader) skip(n int)     { r.need(n); r.pos += n }
func (r *reader) count() int {
	v := r.u32()
	if v > 1<<20 {
		panic(readError{fmt.Sprintf("sector count too large: %d", v)})
	}
	return int(v)
}

const tokenAlphabet = "\x000123456789abcdefghijklmnopqrstuvwxyz_"

func token64(v uint64) string {
	if v == 0 {
		return ""
	}
	var out []byte
	for v > 0 {
		out = append(out, tokenAlphabet[v%38])
		v /= 38
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}
func (r *reader) token() string { return token64(r.u64()) }

type hdr struct {
	UID   uint64
	Pos   [3]float32
	Flags uint32
}

func (r *reader) header() hdr {
	h := hdr{UID: r.u64(), Pos: r.f3()}
	r.f3() // posR
	r.f3() // rot
	r.skip(4)
	h.Flags = r.u32()
	r.u8()
	return h
}

func baseItem(h hdr, typ int) map[string]any {
	return map[string]any{"uid": h.UID, "type": typ, "x": float64(h.Pos[0]), "y": float64(h.Pos[2])}
}

func ParseSector(b []byte, ignore map[uint64]bool) (res *Result, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = p.(readError)
			res = nil
		}
	}()
	r := &reader{b: b}
	version := r.u32()
	if version != versionExpected {
		warnVersions[version] = true
	}
	r.u64() // gameId
	r.skip(4)
	res = &Result{Items: []map[string]any{}, Nodes: []Node{}}
	items := r.count()
	var compounds []compoundItem
	for i := 0; i < items; i++ {
		tag := int(r.u32())
		h := r.header()
		item, comp := parseVariant(r, tag, h)
		if item != nil {
			res.Items = append(res.Items, item)
		}
		if comp != nil {
			compounds = append(compounds, *comp)
		}
	}
	nodeCount := r.count()
	nodes := make([]Node, 0, nodeCount)
	for i := 0; i < nodeCount; i++ {
		nodes = append(nodes, parseNode(r))
	}
	visible := r.count()
	r.skip(visible * 8)
	if r.pos != len(r.b) {
		panic(readError{fmt.Sprintf("not enough bytes read; expected / actual %d %d", len(r.b), r.pos)})
	}
	for _, n := range nodes {
		if ignore != nil && ignore[n.UID] {
			continue
		}
		res.Nodes = append(res.Nodes, n)
	}
	for _, c := range compounds {
		for _, child := range c.children {
			if child != nil {
				res.Items = append(res.Items, child)
			}
		}
		if c.pushNodes {
			res.Nodes = append(res.Nodes, c.nodes...)
		}
	}
	return res, nil
}

type compoundItem struct {
	children  []map[string]any
	nodes     []Node
	pushNodes bool
}

func parseNode(r *reader) Node {
	n := Node{UID: r.u64()}
	pos := [3]int32{r.i32(), r.i32(), r.i32()}
	quat := [4]float32{r.f32(), r.f32(), r.f32(), r.f32()}
	n.BackwardItemUID = r.u64()
	n.ForwardItemUID = r.u64()
	flags := r.u32()
	n.X = float64(pos[0]) / 256
	n.Y = float64(pos[2]) / 256
	n.Z = float64(pos[1]) / 256
	n.Rotation = normalizeRadians(math.Atan2(float64(-quat[2]), float64(quat[0]))*2 - math.Pi/2)
	n.RotationQuat = quat
	n.ForwardCountryID = (flags & 0x0000ff00) >> 8
	n.BackwardCountryID = (flags & 0x00ff0000) >> 16
	return n
}

func normalizeRadians(v float64) float64 {
	for v <= -math.Pi {
		v += 2 * math.Pi
	}
	for v > math.Pi {
		v -= 2 * math.Pi
	}
	return v
}

func parseVariant(r *reader, typ int, h hdr) (map[string]any, *compoundItem) {
	switch typ {
	case 3:
		return parseRoad(r, h), nil
	case 4:
		return parsePrefab(r, h), nil
	case 5:
		return parseModel(r, h), nil
	case 6:
		return parseCompany(r, h), nil
	case 12:
		return parseCity(r, h), nil
	case 18:
		return parseMapOverlay(r, h), nil
	case 19:
		return parseFerry(r, h), nil
	case 41:
		return parseTrajectory(r, h), nil
	case 40:
		return nil, parseCompound(r, h)
	default:
		panic(readError{fmt.Sprintf("unsupported sector item type %d", typ)})
	}
}

func parseRoad(r *reader, h hdr) map[string]any {
	r.skip(1 + 1 + 2)
	roadLook := r.token()
	for i := 0; i < 4; i++ { // lane/template variants
		r.token()
	}
	for i := 0; i < 4; i++ { // edges
		r.token()
	}
	r.token()
	r.f32() // right profile
	r.token()
	r.f32()                  // left profile
	r.token()                // right template look
	r.token()                // left template look
	r.token()                // material
	for i := 0; i < 3; i++ { // railings
		r.token()
		r.u16()
		r.token()
		r.u16()
	}
	r.skip(8) // heights
	start := r.u64()
	end := r.u64()
	length := r.f32()
	item := baseItem(h, 3)
	item["dlcGuard"] = int((h.Flags >> 8) & 0xff)
	item["secret"] = h.Flags&0x00010000 != 0
	item["hidden"] = h.Flags&0x02000000 != 0
	item["roadLookToken"] = roadLook
	item["startNodeUid"] = start
	item["endNodeUid"] = end
	item["length"] = float64(length)
	return item
}

func parsePrefab(r *reader, h hdr) map[string]any {
	model := r.token()
	r.token()
	n := r.count()
	for i := 0; i < n; i++ {
		r.token()
	}
	nodeN := r.count()
	nodeUids := make([]uint64, nodeN)
	for i := range nodeUids {
		nodeUids[i] = r.u64()
	}
	connN := r.count()
	for i := 0; i < connN; i++ {
		r.u64()
	}
	ferryLink := r.u64()
	origin := r.u16()
	for i := 0; i < nodeN; i++ {
		r.token()
		r.f32()
	}
	r.token()
	item := baseItem(h, 4)
	item["dlcGuard"] = int((h.Flags >> 8) & 0xff)
	item["token"] = model
	item["hidden"] = h.Flags&0x00020000 != 0
	item["secret"] = h.Flags&0x00000020 != 0
	item["tunnel"] = h.Flags&0x00000001 != 0
	item["nodeUids"] = nodeUids
	item["originNodeIndex"] = int(origin)
	if ferryLink != 0 {
		item["ferryLinkUid"] = ferryLink
	}
	return item
}

func parseModel(r *reader, h hdr) map[string]any {
	token := r.token()
	r.token()
	r.token()
	n := r.count()
	for i := 0; i < n; i++ {
		r.token()
	}
	nodeUID := r.u64()
	scale := r.f3()
	r.token()
	r.skip(8)
	item := baseItem(h, 5)
	item["token"] = token
	item["nodeUid"] = nodeUID
	item["scale"] = map[string]any{"x": float64(scale[1]), "y": float64(scale[0]), "z": float64(scale[2])}
	return item
}

func parseCompany(r *reader, h hdr) map[string]any {
	city := r.token()
	prefab := r.u64()
	overlay := r.token()
	node := r.u64()
	n := r.count()
	for i := 0; i < n; i++ {
		r.skip(12)
	}
	item := baseItem(h, 6)
	item["token"] = overlay
	item["cityToken"] = city
	item["prefabUid"] = prefab
	item["nodeUid"] = node
	return item
}

func parseCity(r *reader, h hdr) map[string]any {
	token := r.token()
	w := r.f32()
	hh := r.f32()
	node := r.u64()
	item := baseItem(h, 12)
	item["token"] = token
	item["hidden"] = h.Flags&0x01 != 0
	item["width"] = float64(w)
	item["height"] = float64(hh)
	item["nodeUid"] = node
	return item
}

func parseMapOverlay(r *reader, h hdr) map[string]any {
	name := r.token()
	node := r.u64()
	item := baseItem(h, 18)
	item["dlcGuard"] = int((h.Flags >> 8) & 0xff)
	item["secret"] = h.Flags&0x00010000 != 0
	item["overlayType"] = int(h.Flags & 0x0f)
	item["token"] = name
	item["nodeUid"] = node
	return item
}

func parseFerry(r *reader, h hdr) map[string]any {
	port := r.token()
	prefab := r.u64()
	node := r.u64()
	r.skip(12)
	item := baseItem(h, 19)
	item["token"] = port
	item["train"] = h.Flags&0x01 != 0
	item["prefabUid"] = prefab
	item["nodeUid"] = node
	return item
}

func parseTrajectory(r *reader, h hdr) map[string]any {
	n := r.count()
	nodeUids := make([]uint64, n)
	for i := range nodeUids {
		nodeUids[i] = r.u64()
	}
	r.skip(8)
	rules := r.count()
	for i := 0; i < rules; i++ {
		r.skip(4)
		r.token()
		r.skip(4)
		r.skip(12)
	}
	cp := r.count()
	hasOffer := false
	for i := 0; i < cp; i++ {
		route := r.token()
		cpToken := r.token()
		if route == "offer_point" || cpToken == "offer_point" {
			hasOffer = true
		}
	}
	tags := r.count()
	for i := 0; i < tags; i++ {
		r.token()
	}
	if !hasOffer {
		return nil
	}
	item := baseItem(h, 41)
	item["nodeUids"] = nodeUids
	return item
}

func parseCompound(r *reader, h hdr) *compoundItem {
	r.u64()
	childCount := r.count()
	c := &compoundItem{}
	for i := 0; i < childCount; i++ {
		tag := int(r.u32())
		ch := r.header()
		item, _ := parseVariant(r, tag, ch)
		if item != nil {
			c.children = append(c.children, item)
			c.pushNodes = true
		}
	}
	nodeCount := r.count()
	for i := 0; i < nodeCount; i++ {
		c.nodes = append(c.nodes, parseNode(r))
	}
	return c
}

// Parse is the top-level compatibility API (item count).
func Parse(b []byte) (n int, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = p.(readError)
			n = 0
		}
	}()
	r := &reader{b: b}
	if r.u32() != versionExpected {
		return 0, fmt.Errorf("unsupported sector version")
	}
	if len(b) == 4 {
		return 0, nil
	}
	return r.count(), nil
}
