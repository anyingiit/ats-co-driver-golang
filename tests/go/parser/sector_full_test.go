package parser

// W3d sector parser tests: synthetic builders for header/nodes/Compound and the
// consumed variants (Road/Prefab/Model/Company/City/MapOverlay/Ferry/
// Trajectory), plus malformed-input coverage.

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"ats-co-driver/internal/parser/sector"
)

func secU8(b *bytes.Buffer, v uint8)    { b.WriteByte(v) }
func secU16(b *bytes.Buffer, v uint16)  { _ = binary.Write(b, binary.LittleEndian, v) }
func secU32(b *bytes.Buffer, v uint32)  { _ = binary.Write(b, binary.LittleEndian, v) }
func secU64(b *bytes.Buffer, v uint64)  { _ = binary.Write(b, binary.LittleEndian, v) }
func secF32(b *bytes.Buffer, v float32) { secU32(b, math.Float32bits(v)) }
func secF3(b *bytes.Buffer, v [3]float32) {
	for _, x := range v {
		secF32(b, x)
	}
}

func secHeader(b *bytes.Buffer, uid uint64, pos [3]float32, flags uint32) {
	secU64(b, uid)
	secF3(b, pos)
	secF3(b, [3]float32{})
	secF3(b, [3]float32{})
	secU32(b, 0)
	secU32(b, flags)
	secU8(b, 0)
}

const secAlphabet = "\x000123456789abcdefghijklmnopqrstuvwxyz_"

func secToken(s string) uint64 {
	var v uint64
	for i := len(s) - 1; i >= 0; i-- {
		idx := 0
		for j := 0; j < len(secAlphabet); j++ {
			if secAlphabet[j] == s[i] {
				idx = j
				break
			}
		}
		v = v*38 + uint64(idx)
	}
	return v
}
func secTokenW(b *bytes.Buffer, s string) { secU64(b, secToken(s)) }

func secNode(uid uint64, flags uint32) []byte {
	var b bytes.Buffer
	secU64(&b, uid)
	for _, v := range []int32{256, 512, 768} {
		secU32(&b, uint32(v))
	}
	for i := 0; i < 4; i++ {
		secF32(&b, 0)
	}
	secU64(&b, 1)
	secU64(&b, 2)
	secU32(&b, flags)
	return b.Bytes()
}

func secBody(tag int, flags uint32, body []byte, children ...[]byte) []byte {
	var b bytes.Buffer
	secU32(&b, uint32(tag))
	secHeader(&b, 1000+uint64(tag), [3]float32{2, 0, 3}, flags)
	b.Write(body)
	for _, c := range children {
		b.Write(c)
	}
	return b.Bytes()
}

func secSector(items [][]byte, nodes [][]byte, visible []uint64) []byte {
	var b bytes.Buffer
	secU32(&b, 907)
	secU64(&b, 0)
	secU32(&b, 0)
	secU32(&b, uint32(len(items)))
	for _, item := range items {
		b.Write(item)
	}
	secU32(&b, uint32(len(nodes)))
	for _, n := range nodes {
		b.Write(n)
	}
	secU32(&b, uint32(len(visible)))
	for _, v := range visible {
		secU64(&b, v)
	}
	return b.Bytes()
}

func roadBody() []byte {
	var b bytes.Buffer
	secU8(&b, 1)
	secU8(&b, 7)
	secU16(&b, 2)
	secTokenW(&b, "look")
	for i := 0; i < 4; i++ { // lane/template variants
		secTokenW(&b, "")
	}
	for i := 0; i < 4; i++ { // edges
		secTokenW(&b, "")
	}
	secTokenW(&b, "rightProfile")
	secF32(&b, 1)
	secTokenW(&b, "leftProfile")
	secF32(&b, 1)
	secTokenW(&b, "rightTemplateLook")
	secTokenW(&b, "leftTemplateLook")
	secTokenW(&b, "material")
	for i := 0; i < 3; i++ {
		secTokenW(&b, "")
		secU16(&b, 0)
		secTokenW(&b, "")
		secU16(&b, 0)
	}
	secU32(&b, 0) // right height
	secU32(&b, 0) // left height
	secU64(&b, 11)
	secU64(&b, 12)
	secF32(&b, 9.5)
	return b.Bytes()
}
func secI16(b *bytes.Buffer, v int16) { secU16(b, uint16(v)) }

func prefabBody() []byte {
	var b bytes.Buffer
	secTokenW(&b, "model")
	secTokenW(&b, "variant")
	secU32(&b, 1) // parts
	secTokenW(&b, "part")
	secU32(&b, 1)
	secU64(&b, 5) // node uid
	secU32(&b, 1) // connected
	secU64(&b, 99)
	secU64(&b, 42)
	secU16(&b, 1)
	secTokenW(&b, "terrain")
	secF32(&b, 1.5)
	secTokenW(&b, "sem")
	return b.Bytes()
}

func modelBody() []byte {
	var b bytes.Buffer
	secTokenW(&b, "0i03a")
	secTokenW(&b, "look")
	secTokenW(&b, "var")
	secU32(&b, 1)
	secTokenW(&b, "add")
	secU64(&b, 77)
	secF3(&b, [3]float32{1, 2, 3})
	secTokenW(&b, "mat")
	secU32(&b, 0)
	secF32(&b, 0)
	return b.Bytes()
}

func companyBody() []byte {
	var b bytes.Buffer
	secTokenW(&b, "city")
	secU64(&b, 9)
	secTokenW(&b, "overlay")
	secU64(&b, 10)
	secU32(&b, 1)
	secU64(&b, 11)
	secU32(&b, 0)
	return b.Bytes()
}

func cityBody() []byte {
	var b bytes.Buffer
	secTokenW(&b, "city")
	secF32(&b, 100)
	secF32(&b, 200)
	secU64(&b, 12)
	return b.Bytes()
}
func overlayBody() []byte {
	var b bytes.Buffer
	secTokenW(&b, "name")
	secU64(&b, 13)
	return b.Bytes()
}
func ferryBody() []byte {
	var b bytes.Buffer
	secTokenW(&b, "port")
	secU64(&b, 14)
	secU64(&b, 15)
	secF3(&b, [3]float32{0, 0, 0})
	return b.Bytes()
}
func trajectoryBody(hasOffer bool) []byte {
	var b bytes.Buffer
	secU32(&b, 1)
	secU64(&b, 16)
	secU64(&b, 0) // flags2
	secU32(&b, 1) // rules
	secU32(&b, 0)
	secTokenW(&b, "rule")
	secU32(&b, 0)
	secF3(&b, [3]float32{})
	secU32(&b, 1) // checkpoints
	if hasOffer {
		secTokenW(&b, "offer_point")
	} else {
		secTokenW(&b, "route")
	}
	secTokenW(&b, "checkpoint")
	secU32(&b, 1) // tags
	secTokenW(&b, "tag")
	return b.Bytes()
}
func compoundBody() []byte {
	var b bytes.Buffer
	secU64(&b, 0) // nodeUid
	secU32(&b, 1) // child items
	b.Write(secBody(5, 0, modelBody()))
	secU32(&b, 1) // child nodes
	b.Write(secNode(77, 0))
	return b.Bytes()
}

func TestSectorP4RotationAndVisible(t *testing.T) {
	nodePos := secNode(1, 0)
	// Node layout: uid(8) + pos(12) => quat starts at 20 (q0@20, q2@28).
	copy(nodePos[20:24], []byte{0, 0, 200, 194}) // q0=-100
	copy(nodePos[28:32], []byte{0, 0, 128, 191}) // q2=-1
	neg := secNode(2, 0)
	copy(neg[28:32], []byte{0, 0, 128, 63}) // q2=1
	src := secSector(nil, [][]byte{nodePos, neg}, []uint64{1, 2, 3})
	res, err := sector.ParseSector(src, map[uint64]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Nodes) != 2 {
		t.Fatalf("nodes %d", len(res.Nodes))
	}
	t.Logf("rotations %v %v", res.Nodes[0].Rotation, res.Nodes[1].Rotation)
	if res.Nodes[0].Rotation < -3.14159 || res.Nodes[0].Rotation > 3.14159 {
		t.Fatalf("rotation not normalized: %v", res.Nodes[0].Rotation)
	}
	if res.Nodes[1].Rotation < -3.14159 || res.Nodes[1].Rotation > 3.14159 {
		t.Fatalf("rotation not normalized: %v", res.Nodes[1].Rotation)
	}
}

func TestSectorP4Variants(t *testing.T) {
	items := [][]byte{
		secBody(3, 0x00010000|7<<8, roadBody()),
		secBody(4, 0x00020000|0x20|0x01|7<<8, prefabBody()),
		secBody(5, 0, modelBody()),
		secBody(6, 0, companyBody()),
		secBody(12, 0x01, cityBody()),
		secBody(18, 0x04|0x10000|7<<8, overlayBody()),
		secBody(19, 0x01, ferryBody()),
		secBody(41, 0, trajectoryBody(true)),
		secBody(41, 0, trajectoryBody(false)),
		secBody(40, 0, compoundBody()),
	}
	nodes := [][]byte{secNode(1, 0x00010200), secNode(1, 0x00020300), secNode(2, 0)}
	src := secSector(items, nodes, []uint64{99})
	for idx, item := range items {
		if _, err := sector.ParseSector(secSector([][]byte{item}, nil, nil), nil); err != nil {
			t.Fatalf("item %d: %v", idx, err)
		}
	}
	res, err := sector.ParseSector(src, map[uint64]bool{2: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 9 { // trajectory without offer_point is dropped
		for _, it := range res.Items {
			t.Logf("type=%v token=%v", it["type"], it["token"])
		}
		t.Fatalf("items %d", len(res.Items))
	}
	if len(res.Nodes) != 3 { // node 1 duplicates are not deduped inside one sector; node 2 ignored
		t.Fatalf("nodes %d", len(res.Nodes))
	}
	n := res.Nodes[0]
	if n.X != 1 || n.Y != 3 || n.Z != 2 || n.ForwardCountryID != 2 || n.BackwardCountryID != 1 {
		t.Fatalf("node conversion %+v", n)
	}
	byType := map[int]map[string]any{}
	for _, it := range res.Items {
		byType[it["type"].(int)] = it
	}
	if byType[3]["roadLookToken"] != "look" || byType[3]["startNodeUid"] != uint64(11) {
		t.Fatalf("road %+v", byType[3])
	}
	if byType[4]["token"] != "model" || byType[4]["ferryLinkUid"] != uint64(42) || byType[4]["originNodeIndex"] != 1 {
		t.Fatalf("prefab %+v", byType[4])
	}
	if byType[5]["token"] != "0i03a" {
		t.Fatalf("model %+v", byType[5])
	}
	if byType[6]["cityToken"] != "city" || byType[6]["token"] != "overlay" {
		t.Fatalf("company %+v", byType[6])
	}
	if byType[12]["hidden"] != true || byType[12]["width"].(float64) != 100 {
		t.Fatalf("city %+v", byType[12])
	}
	if byType[18]["overlayType"].(int) != 4 || byType[18]["secret"] != true {
		t.Fatalf("overlay %+v", byType[18])
	}
	if byType[19]["train"] != true {
		t.Fatalf("ferry %+v", byType[19])
	}
}

func TestSectorP4ErrorsAndCompat(t *testing.T) {
	valid := secSector([][]byte{secBody(3, 0, roadBody())}, nil, nil)
	if _, err := sector.ParseSector(valid[:len(valid)-1], nil); err == nil {
		t.Fatal("truncated sector must fail")
	}
	trailing := append(append([]byte{}, valid...), 0)
	if _, err := sector.ParseSector(trailing, nil); err == nil {
		t.Fatal("trailing bytes must fail")
	}
	unknown := secSector([][]byte{secBody(99, 0, nil)}, nil, nil)
	if _, err := sector.ParseSector(unknown, nil); err == nil || !strings.Contains(err.Error(), "unsupported sector item type") {
		t.Fatalf("unknown item type: %v", err)
	}
	var huge bytes.Buffer
	secU32(&huge, 907)
	secU64(&huge, 0)
	secU32(&huge, 0)
	secU32(&huge, 1<<21)
	if _, err := sector.ParseSector(huge.Bytes(), nil); err == nil {
		t.Fatal("huge count must fail")
	}
	// unknown version still parses with same layout.
	uv := secSector(nil, nil, nil)
	binary.LittleEndian.PutUint32(uv, 908)
	if _, err := sector.ParseSector(uv, nil); err != nil {
		t.Fatal(err)
	}
	// top-level compatibility API
	if n, err := sector.Parse(secSector(nil, nil, nil)); err != nil || n != 0 {
		t.Fatalf("Parse empty: %d %v", n, err)
	}
	if _, err := sector.Parse([]byte{1, 0, 0, 0}); err == nil {
		t.Fatal("bad version must fail")
	}
	if n, err := sector.Parse([]byte{0x8b, 0x03, 0, 0}); err != nil || n != 0 {
		t.Fatalf("4-byte sector: %d %v", n, err)
	}
	if _, err := sector.Parse([]byte{0x8b}); err == nil {
		t.Fatal("short sector must fail")
	}
	// token64 roundtrip for a nonzero token through the road parser.
	item := secBody(3, 0, roadBody())
	res, err := sector.ParseSector(secSector([][]byte{item}, nil, nil), nil)
	if err != nil || len(res.Items) != 1 {
		t.Fatalf("road parse: %v", err)
	}
}
