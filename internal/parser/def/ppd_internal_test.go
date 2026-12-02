package def

import (
	"encoding/binary"
	"math"
	"testing"
)

func token64Of(s string) uint64 {
	alphabet := []byte("\x000123456789abcdefghijklmnopqrstuvwxyz_")
	var n uint64
	for i := len(s) - 1; i >= 0; i-- {
		idx := 0
		for j, c := range alphabet {
			if c == s[i] {
				idx = j
				break
			}
		}
		n = n*38 + uint64(idx)
	}
	return n
}

func TestDecodeToken64(t *testing.T) {
	cases := []string{"", "_", "hello", "5ccrrzolp0", "az_re_3q002"}
	for _, want := range cases {
		if got := decodeToken64(token64Of(want)); got != want {
			t.Fatalf("decodeToken64(token64Of(%q)) = %q", want, got)
		}
	}
	if decodeToken64(0) != "" {
		t.Fatal("zero token must decode to empty string")
	}
	if decodeToken64(37) != "_" {
		t.Fatal("37 must decode to underscore")
	}
}

func TestPPDArrayBounds(t *testing.T) {
	if arr, err := ppdArray(nil, 0, 0, 4); err != nil || arr != nil {
		t.Fatalf("empty array: %v %v", arr, err)
	}
	if _, err := ppdArray(make([]byte, 8), 0, 1, 4); err == nil {
		t.Fatal("NULL pointer must fail")
	}
	if _, err := ppdArray(make([]byte, 8), 4, 2, 4); err == nil {
		t.Fatal("out of range pointer must fail")
	}
	if arr, err := ppdArray(make([]byte, 16), 8, 2, 4); err != nil || len(arr) != 8 {
		t.Fatalf("valid array: %d %v", len(arr), err)
	}
}

func TestPPDHeaderErrors(t *testing.T) {
	if _, err := ParsePPD([]byte{1, 2}); err == nil {
		t.Fatal("short ppd must fail")
	}
	bad := make([]byte, 96)
	binary.LittleEndian.PutUint32(bad, 24)
	if _, err := ParsePPD(bad); err == nil {
		t.Fatal("bad version must fail")
	}
	binary.LittleEndian.PutUint32(bad, 25)
	if _, err := ParsePPD(bad[:95]); err == nil {
		t.Fatal("short header must fail")
	}
	if desc, err := ParsePPD(bad); err != nil || len(desc.Nodes) != 0 {
		t.Fatalf("empty ppd: %v %v", desc, err)
	}
}

// ppdArrayCases maps parsed array kind to (counts index, pointers index).
var ppdArrayCases = []struct{ counts, ptrs int }{
	{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}, {8, 9}, {10, 11}, {7, 8},
}

func TestPPDArrayErrors(t *testing.T) {
	base := func() []byte {
		b := make([]byte, 96)
		binary.LittleEndian.PutUint32(b, 25)
		return b
	}
	for _, c := range ppdArrayCases {
		b := base()
		binary.LittleEndian.PutUint32(b[4+c.counts*4:], 1)
		binary.LittleEndian.PutUint32(b[4+11*4+c.ptrs*4:], 0)
		if _, err := ParsePPD(b); err == nil {
			t.Fatalf("array counts=%d NULL pointer must fail", c.counts)
		}
		b = base()
		binary.LittleEndian.PutUint32(b[4+c.counts*4:], 1)
		binary.LittleEndian.PutUint32(b[4+11*4+c.ptrs*4:], 0xff)
		if _, err := ParsePPD(b); err == nil {
			t.Fatalf("array counts=%d out of range must fail", c.counts)
		}
	}
}

func TestPPDNavCurveBranches(t *testing.T) {
	desc, err := ParsePPD(buildInternalPPD(internalPPDSpec{
		curve: &internalCurve{
			semaphoreID: -1,
			trafficRule: "",
			nextLines:   [4]int32{1, 2, 3, 4},
			countNext:   9,
			prevLines:   [4]int32{5, 6, 7, 8},
			countPrev:   2,
		},
	}))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(desc.NavCurves) != 1 {
		t.Fatalf("curves = %+v", desc.NavCurves)
	}
	curve := desc.NavCurves[0]
	if curve.SemaphoreID != nil || curve.TrafficRule != nil {
		t.Fatalf("optional fields = %+v", curve)
	}
	if len(curve.NextLines) != 4 || len(curve.PrevLines) != 2 {
		t.Fatalf("line truncation = %+v", curve)
	}
}

func TestPPDNavNodeBranches(t *testing.T) {
	connections := make([]internalConn, 0, 9)
	for i := 0; i < 9; i++ {
		connections = append(connections, internalConn{target: uint16(i), curves: []uint16{1, 2, 3, 4, 5, 6, 7, 8, 9}})
	}
	desc, err := ParsePPD(buildInternalPPD(internalPPDSpec{
		navNode: &internalNavNode{typ: 2, connections: connections},
	}))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	node := desc.NavNodes[0]
	if node.Type != "physical" {
		t.Fatalf("unknown nav node type = %q", node.Type)
	}
	if len(node.Connections) != 8 {
		t.Fatalf("connection truncation = %d", len(node.Connections))
	}
	if len(node.Connections[0].CurveIndices) != 8 {
		t.Fatalf("curve truncation = %d", len(node.Connections[0].CurveIndices))
	}
}

func TestPPDMapPointBranches(t *testing.T) {
	desc, err := ParsePPD(buildInternalPPD(internalPPDSpec{
		mapPoints: []internalMapPoint{
			{sizeAndOffset: 0x83},
			{polygon: true},
		},
	}))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(desc.MapPoints) != 2 {
		t.Fatalf("map points = %+v", desc.MapPoints)
	}
	if desc.MapPoints[0].Offset != 0 || desc.MapPoints[0].LanesLeft != 3.0 {
		t.Fatalf("unknown offset point = %+v", desc.MapPoints[0])
	}
	// A polygon after the trimmed dummy base road trips the assertion.
	if _, err := ParsePPD(buildInternalPPD(internalPPDSpec{
		mapPoints: []internalMapPoint{
			{control: 0x02},
			{polygon: true},
			{},
		},
	})); err == nil {
		t.Fatal("polygon after dummy must fail")
	}
}

func TestPPDEmptyArraysAndPMG(t *testing.T) {
	desc, err := ParsePPD(buildInternalPPD(internalPPDSpec{}))
	if err != nil {
		t.Fatalf("empty parse: %v", err)
	}
	if desc == nil {
		t.Fatal("nil prefab description")
	}
	pmg := make([]byte, 72)
	pmg[0] = 21
	copy(pmg[1:4], "gmP")
	for i, f := range []float32{1, 2, 3, 10, 20, 30, 11, 21, 31} {
		binary.LittleEndian.PutUint32(pmg[32+i*4:], math.Float32bits(f))
	}
	model, err := ParsePMG(pmg)
	if err != nil {
		t.Fatalf("pmg: %v", err)
	}
	if model.Center != [2]float64{1, 3} {
		t.Fatalf("pmg center = %+v", model.Center)
	}
}

type internalPPDSpec struct {
	nodes     int
	curve     *internalCurve
	navNode   *internalNavNode
	mapPoints []internalMapPoint
}

type internalCurve struct {
	semaphoreID int32
	trafficRule string
	nextLines   [4]int32
	countNext   uint32
	prevLines   [4]int32
	countPrev   uint32
}

type internalConn struct {
	target uint16
	curves []uint16
}

type internalNavNode struct {
	typ         uint8
	connections []internalConn
}

type internalMapPoint struct {
	polygon       bool
	sizeAndOffset uint8
	control       uint8
}

func buildInternalPPD(spec internalPPDSpec) []byte {
	const headerSize = 96
	b := make([]byte, headerSize)
	binary.LittleEndian.PutUint32(b, 25)
	counts := [11]uint32{}
	ptrs := [12]uint32{}
	appendZero := func(size int) int {
		off := len(b)
		b = append(b, make([]byte, size)...)
		return off
	}
	if spec.nodes > 0 {
		counts[0] = uint32(spec.nodes)
		ptrs[0] = uint32(appendZero(spec.nodes * 104))
	}
	if spec.curve != nil {
		counts[1] = 1
		off := appendZero(132)
		ptrs[1] = uint32(off)
		binary.LittleEndian.PutUint32(b[off+76:], uint32(spec.curve.nextLines[0]))
		binary.LittleEndian.PutUint32(b[off+80:], uint32(spec.curve.nextLines[1]))
		binary.LittleEndian.PutUint32(b[off+84:], uint32(spec.curve.nextLines[2]))
		binary.LittleEndian.PutUint32(b[off+88:], uint32(spec.curve.nextLines[3]))
		binary.LittleEndian.PutUint32(b[off+92:], uint32(spec.curve.prevLines[0]))
		binary.LittleEndian.PutUint32(b[off+96:], uint32(spec.curve.prevLines[1]))
		binary.LittleEndian.PutUint32(b[off+108:], spec.curve.countNext)
		binary.LittleEndian.PutUint32(b[off+112:], spec.curve.countPrev)
		binary.LittleEndian.PutUint32(b[off+116:], uint32(spec.curve.semaphoreID))
		binary.LittleEndian.PutUint64(b[off+120:], token64Of(spec.curve.trafficRule))
	}
	if spec.navNode != nil {
		counts[10] = 1
		off := appendZero(188)
		ptrs[11] = uint32(off)
		b[off] = spec.navNode.typ
		b[off+3] = byte(len(spec.navNode.connections))
		for i, c := range spec.navNode.connections {
			if i >= 8 {
				break
			}
			base := off + 4 + i*23
			binary.LittleEndian.PutUint16(b[base:], c.target)
			b[base+6] = byte(len(c.curves))
			for k, v := range c.curves {
				if k >= 8 {
					break
				}
				binary.LittleEndian.PutUint16(b[base+7+k*2:], v)
			}
		}
	}
	if len(spec.mapPoints) > 0 {
		counts[7] = uint32(len(spec.mapPoints))
		off := appendZero(len(spec.mapPoints) * 48)
		ptrs[8] = uint32(off)
		for i, p := range spec.mapPoints {
			base := off + i*48
			if p.polygon {
				b[base+1] = 13
			} else {
				b[base+1] = p.sizeAndOffset
			}
			b[base+5] = p.control
		}
	}
	for i, v := range counts {
		binary.LittleEndian.PutUint32(b[4+i*4:], v)
	}
	for i, v := range ptrs {
		binary.LittleEndian.PutUint32(b[4+11*4+i*4:], v)
	}
	return b
}
