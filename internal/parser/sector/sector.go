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
	for {
		c := tokenAlphabet[v%38]
		if c != 0 {
			out = append(out, c)
		}
		v /= 38
		if v == 0 {
			break
		}
	}
	return string(out)
}
func (r *reader) token() string { return token64(r.u64()) }
func (r *reader) u64String() string {
	n := r.u64()
	if n > uint64(len(r.b)-r.pos) {
		panic(readError{fmt.Sprintf("uint64String length %d out of range", n)})
	}
	s := string(r.b[r.pos : r.pos+int(n)])
	r.pos += int(n)
	return s
}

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
			err = p.(error)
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
	case 1:
		return parseTerrain(r, h), nil
	case 2:
		return parseBuilding(r, h), nil
	case 42:
		return parseMapArea(r, h), nil
	case 34:
		return parseTrigger(r, h), nil
	case 36:
		return parseSign(r, h), nil
	case 46:
		return parseCutscene(r, h), nil
	case 44:
		return parseCurve(r, h), nil
	case 7:
		r.u64()
		r.u64()
		skipCountU64(r)
		return nil, nil
	case 8:
		skipCountU64(r)
		return nil, nil
	case 9:
		skipTags(r)
		r.token()
		r.token()
		r.token()
		r.f32()
		r.f32()
		r.f32()
		r.u32()
		skipF32Count(r)
		skipCountU64(r)
		return nil, nil
	case 11:
		r.skip(4 + 4 + 4 + 16)
		r.u64()
		return nil, nil
	case 13:
		r.token()
		r.token()
		r.u64()
		r.f32()
		r.f32()
		return nil, nil
	case 21:
		return nil, nil
	case 22:
		r.token()
		r.u32()
		r.u64()
		r.u64()
		skipCountU64(r)
		return nil, nil
	case 23:
		skipTags(r)
		r.u64()
		return nil, nil
	case 35:
		r.u64()
		r.u64()
		skipCountU64(r)
		return nil, nil
	case 37:
		r.token()
		r.u64()
		r.u64()
		return nil, nil
	case 38:
		skipTags(r)
		skipCountU64(r)
		r.token()
		r.f32()
		return nil, nil
	case 39:
		skipBezier(r)
		return nil, nil
	case 43:
		skipFarModel(r)
		return nil, nil
	case 45:
		skipCameraPath(r)
		return nil, nil
	case 47:
		r.u64String()
		r.u64()
		return nil, nil
	case 48:
		r.u64()
		r.f32()
		r.f32()
		skipCountU64(r)
		return nil, nil
	case 49:
		r.token()
		skipCountU64(r)
		for i := 0; i < 2; i++ {
			r.u64String()
			r.i32()
		}
		return nil, nil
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
		// Legacy toCompound only surfaces Model/Building/Curve child items
		// (REQ SEC-025); other child types are decoded to advance but dropped.
		if item != nil && (tag == 5 || tag == 2 || tag == 44) {
			c.children = append(c.children, item)
			c.pushNodes = true
		}
	}
	nodeCount := r.count()
	var nodes []Node
	for i := 0; i < nodeCount; i++ {
		nodes = append(nodes, parseNode(r))
	}
	if c.pushNodes {
		c.nodes = nodes
	}
	return c
}

func skipCountU64(r *reader) {
	n := r.count()
	for i := 0; i < n; i++ {
		r.u64()
	}
}
func skipF32Count(r *reader) {
	n := r.count()
	for i := 0; i < n; i++ {
		r.f32()
	}
}
func skipTags(r *reader) {
	n := r.count()
	for i := 0; i < n; i++ {
		r.token()
	}
}
func parseMapArea(r *reader, h hdr) map[string]any {
	n := r.count()
	nodeUids := make([]uint64, n)
	for i := range nodeUids {
		nodeUids[i] = r.u64()
	}
	color := r.u32()
	if color > 8 {
		panic(readError{fmt.Sprintf("unknown MapAreaColor: %d", color)})
	}
	item := baseItem(h, 42)
	item["dlcGuard"] = int((h.Flags >> 8) & 0xff)
	item["drawOver"] = h.Flags&0x01 != 0
	item["secret"] = h.Flags&0x10000010 != 0
	item["nodeUids"] = nodeUids
	item["color"] = int(color)
	return item
}
func parseBuilding(r *reader, h hdr) map[string]any {
	scheme := r.token()
	r.token()
	start := r.u64()
	end := r.u64()
	r.f32()
	r.u32()
	r.f32()
	n := r.count()
	for i := 0; i < n; i++ {
		r.f32()
	}
	if scheme != "scheme20" {
		return nil
	}
	item := baseItem(h, 2)
	item["scheme"] = scheme
	item["startNodeUid"] = start
	item["endNodeUid"] = end
	return item
}
func parseCurve(r *reader, h hdr) map[string]any {
	start := r.u64()
	end := r.u64()
	r.u64()
	r.u64()
	r.f32()
	mask := r.u32()
	count := popcount(mask)
	if count < 1 {
		panic(readError{"assertion failed: curve has no subcurves"})
	}
	type sub struct {
		model string
		look  string
		build int
	}
	subs := make([]sub, 0, count)
	has := false
	for i := 0; i < count; i++ {
		var sc sub
		sc.model = r.token()
		r.u32()
		r.u32()
		r.f32()
		r.f32()
		r.f32()
		r.token()
		r.u32()
		r.f32()
		r.token()
		r.token()
		r.token()
		sc.look = r.token()
		hb := r.count()
		for j := 0; j < hb; j++ {
			r.f32()
		}
		sc.build = hb
		r.f32()
		r.f32()
		r.f32()
		r.f32()
		r.f32()
		if sc.model == "0i03a" || sc.model == "0i03b" {
			has = true
		}
		subs = append(subs, sc)
	}
	if !has {
		return nil
	}
	item := baseItem(h, 44)
	item["startNodeUid"] = start
	item["endNodeUid"] = end
	out := make([]map[string]any, 0, len(subs))
	for _, sc := range subs {
		out = append(out, map[string]any{"model": sc.model, "look": sc.look, "numBuildings": sc.build})
	}
	item["subcurves"] = out
	return item
}
func popcount(v uint32) int {
	n := 0
	for ; v != 0; v &= v - 1 {
		n++
	}
	return n
}
func parseTrigger(r *reader, h hdr) map[string]any {
	skipTags(r)
	n := r.count()
	nodeUids := make([]uint64, n)
	for i := range nodeUids {
		nodeUids[i] = r.u64()
	}
	act := r.count()
	actions := map[string][]uint32{}
	order := []string{}
	for i := 0; i < act; i++ {
		action := r.token()
		has := int(r.i32())
		var params []uint32
		if has > 0 {
			params = make([]uint32, 0, has)
			for j := 0; j < has; j++ {
				params = append(params, r.u32())
			}
		}
		if has >= 0 {
			pc := r.count()
			for j := 0; j < pc; j++ {
				r.u64String()
			}
			tc := r.count()
			for j := 0; j < tc; j++ {
				r.u64()
			}
			r.f32()
			r.u32()
		}
		if _, ok := actions[action]; !ok {
			order = append(order, action)
		}
		actions[action] = params
	}
	if n == 1 {
		r.f32()
	}
	item := baseItem(h, 34)
	item["dlcGuard"] = int((h.Flags >> 8) & 0xff)
	item["secret"] = h.Flags&0x00040000 != 0
	outActions := make([]any, 0, len(order))
	for _, a := range order {
		outActions = append(outActions, []any{a, actions[a]})
	}
	item["actions"] = outActions
	item["nodeUids"] = nodeUids
	return item
}
func parseSign(r *reader, h hdr) map[string]any {
	token := r.token()
	node := r.u64()
	r.token()
	r.token()
	boards := int(r.u8())
	for i := 0; i < boards; i++ {
		r.token()
		r.token()
		r.token()
	}
	template := r.u64String()
	var text []string
	if template != "" {
		b := r.count()
		for i := 0; i < b; i++ {
			r.token()
			flags := r.u8()
			if flags&1 != 0 {
				r.u8()
				r.u8()
			}
			if flags&2 != 0 {
				r.token()
			}
		}
		items := r.count()
		for i := 0; i < items; i++ {
			r.u32()
			r.token()
			attrs := r.count()
			for j := 0; j < attrs; j++ {
				ver := r.u16()
				r.u32()
				switch ver {
				case 1:
					r.u8()
				case 2:
					r.u32()
				case 3:
					r.u32()
				case 4:
					r.f32()
				case 5:
					text = append(text, r.u64String())
				case 6:
					r.u64()
				default:
					panic(readError{fmt.Sprintf("unknown sign attribute version %d", ver)})
				}
			}
		}
	}
	if len(text) == 0 {
		return nil
	}
	item := baseItem(h, 36)
	item["token"] = token
	item["nodeUid"] = node
	item["textItems"] = text
	return item
}
func parseCutscene(r *reader, h hdr) map[string]any {
	skipTags(r)
	node := r.u64()
	n := r.count()
	var stringsOut []string
	for i := 0; i < n; i++ {
		pc := r.count()
		for j := 0; j < pc; j++ {
			r.u32()
		}
		sc := r.count()
		for j := 0; j < sc; j++ {
			stringsOut = append(stringsOut, r.u64String())
		}
		tc := r.count()
		for j := 0; j < tc; j++ {
			r.u64()
		}
		r.f32()
		r.u32()
	}
	item := baseItem(h, 46)
	item["dlcGuard"] = int((h.Flags >> 8) & 0xff)
	item["secret"] = h.Flags&0x10000000 != 0
	item["flags"] = int(h.Flags)
	item["nodeUid"] = node
	item["actionStringParams"] = stringsOut
	return item
}
func skipVegSpheres(r *reader) {
	n := r.count()
	for i := 0; i < n; i++ {
		r.f3()
		r.f32()
		r.u32()
	}
}
func skipQuadInfo(r *reader) {
	m := int(r.u16())
	for i := 0; i < m; i++ {
		r.token()
		r.u16()
	}
	c := int(r.u16())
	for i := 0; i < c; i++ {
		r.u32()
	}
	r.u16()
	r.u16()
	st := r.count()
	for i := 0; i < st; i++ {
		r.u32()
	}
	of := r.count()
	for i := 0; i < of; i++ {
		r.u16()
		r.u16()
		r.f3()
	}
	nf := r.count()
	for i := 0; i < nf; i++ {
		r.u16()
		r.u16()
		r.f3()
	}
}
func parseTerrain(r *reader, h hdr) map[string]any {
	start := r.u64()
	end := r.u64()
	r.f3()
	r.f3()
	length := r.f32()
	r.f32()
	r.u32()
	for i := 0; i < 3; i++ {
		r.token()
		r.u16()
	}
	for k := 0; k < 2; k++ {
		r.u16()
		r.token()
		r.f32()
		r.token()
		r.f32()
		for v := 0; v < 3; v++ {
			r.token()
			r.u16()
			r.u8()
			r.u8()
			r.u16()
			r.u16()
		}
		r.u16()
		r.u16()
	}
	skipVegSpheres(r)
	skipQuadInfo(r)
	skipQuadInfo(r)
	r.token()
	r.token()
	r.token()
	r.token()
	item := baseItem(h, 1)
	item["startNodeUid"] = start
	item["endNodeUid"] = end
	item["length"] = float64(length)
	return item
}
func skipBezier(r *reader) {
	for i := 0; i < 16; i++ {
		r.f3()
	}
	r.u16()
	r.u16()
	r.u64()
	r.u32()
	for i := 0; i < 3; i++ {
		r.token()
		r.u16()
		r.u8()
	}
	skipVegSpheres(r)
	skipQuadInfo(r)
}
func skipFarModel(r *reader) {
	r.f32()
	r.f32()
	n := r.count()
	for i := 0; i < n; i++ {
		r.token()
		r.f3()
	}
	skipCountU64(r)
	skipCountU64(r)
}
func skipCameraPath(r *reader) {
	skipTags(r)
	skipCountU64(r)
	skipCountU64(r)
	skipCountU64(r)
	n := r.count()
	for i := 0; i < n; i++ {
		r.i32()
		r.i32()
		r.f32()
		r.f32()
		r.f3()
		r.f3()
	}
	r.f32()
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
