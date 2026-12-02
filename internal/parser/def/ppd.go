package def

import (
	"encoding/binary"
	"fmt"
	"math"
)

// PPD v25 prefab binary parser (REQ-PARSER-BIN-003..016) and PMG header parser
// (REQ-PARSER-BIN-001/002). These live with the def pipeline because the def
// parser needs prefab polygon detection and model bounding boxes; the layouts
// are taken verbatim from the REQ/BIN tables.

const (
	ppdVersion      = 25
	ppdHeaderSize   = 4 + 11*4 + 12*4
	ppdNodeSize     = 104
	ppdNavCurveSize = 132
	ppdSignSize     = 52
	ppdSemaphoreSize = 84
	ppdSpawnSize    = 36
	ppdVariantSize  = 8
	ppdMapPointSize = 48
	ppdTriggerSize  = 48
	ppdIntersectionSize = 16
	ppdNavNodeSize  = 188
)

type ppdReader struct {
	b []byte
}

func (r *ppdReader) need(off, size int) error {
	if off < 0 || size < 0 || off+size > len(r.b) {
		return fmt.Errorf("ppd read out of range: offset %d size %d (len %d)", off, size, len(r.b))
	}
	return nil
}

func (r *ppdReader) u8(off int) (uint8, error) {
	if err := r.need(off, 1); err != nil {
		return 0, err
	}
	return r.b[off], nil
}

func (r *ppdReader) u16(off int) (uint16, error) {
	if err := r.need(off, 2); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(r.b[off:]), nil
}

func (r *ppdReader) u32(off int) (uint32, error) {
	if err := r.need(off, 4); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(r.b[off:]), nil
}

func (r *ppdReader) i32(off int) (int32, error) {
	v, err := r.u32(off)
	return int32(v), err
}

func (r *ppdReader) u64(off int) (uint64, error) {
	if err := r.need(off, 8); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(r.b[off:]), nil
}

func (r *ppdReader) f32(off int) (float64, error) {
	v, err := r.u32(off)
	if err != nil {
		return 0, err
	}
	return float64(math.Float32frombits(v)), nil
}

func (r *ppdReader) float3(off int) ([3]float64, error) {
	var out [3]float64
	for i := 0; i < 3; i++ {
		f, err := r.f32(off + 4*i)
		if err != nil {
			return out, err
		}
		out[i] = f
	}
	return out, nil
}

func (r *ppdReader) float4(off int) ([4]float64, error) {
	var out [4]float64
	for i := 0; i < 4; i++ {
		f, err := r.f32(off + 4*i)
		if err != nil {
			return out, err
		}
		out[i] = f
	}
	return out, nil
}

func (r *ppdReader) token(off int) (string, error) {
	v, err := r.u64(off)
	if err != nil {
		return "", err
	}
	return decodeToken64(v), nil
}

// decodeToken64 decodes a binary token64 using the base-38 alphabet
// NUL + 0-9a-z_ (REQ-PARSER 附录 B; restructure-helpers token64).
func decodeToken64(n uint64) string {
	alphabet := []byte("\x000123456789abcdefghijklmnopqrstuvwxyz_")
	var buf [11]byte
	pos := len(buf)
	for {
		pos--
		buf[pos] = alphabet[n%38]
		n /= 38
		if n == 0 {
			break
		}
	}
	out := make([]byte, 0, len(buf)-pos)
	for _, c := range buf[pos:] {
		if c != 0 {
			out = append(out, c)
		}
	}
	return string(out)
}

type ppdCounts struct {
	nodes, navCurves, signs, semaphores, spawnPoints  uint32
	terrainPoints, terrainVariants, mapPoints         uint32
	triggerPoints, intersections, navNodes            uint32
}

type ppdPointers struct {
	nodes, navCurves, signs, semaphores, spawnPoints uint32
	terrainPositions, terrainNormals, terrainVariants uint32
	mapPoints, triggerPoints, intersections, navNodes uint32
}

func (r *ppdReader) counts(off int) (ppdCounts, error) {
	var c ppdCounts
	fields := []*uint32{&c.nodes, &c.navCurves, &c.signs, &c.semaphores, &c.spawnPoints,
		&c.terrainPoints, &c.terrainVariants, &c.mapPoints, &c.triggerPoints, &c.intersections, &c.navNodes}
	for i, dst := range fields {
		v, err := r.u32(off + 4*i)
		if err != nil {
			return c, err
		}
		*dst = v
	}
	return c, nil
}

func (r *ppdReader) pointers(off int) (ppdPointers, error) {
	var p ppdPointers
	fields := []*uint32{&p.nodes, &p.navCurves, &p.signs, &p.semaphores, &p.spawnPoints,
		&p.terrainPositions, &p.terrainNormals, &p.terrainVariants, &p.mapPoints,
		&p.triggerPoints, &p.intersections, &p.navNodes}
	for i, dst := range fields {
		v, err := r.u32(off + 4*i)
		if err != nil {
			return p, err
		}
		*dst = v
	}
	return p, nil
}

// ParsePPD parses a v25 prefab description buffer (REQ-PARSER-BIN-003..016).
func ParsePPD(b []byte) (*PrefabDescription, error) {
	r := &ppdReader{b: b}
	if err := r.need(0, 4); err != nil {
		return nil, fmt.Errorf("ppd too short")
	}
	version, err := r.u32(0)
	if err != nil {
		return nil, err
	}
	if version != ppdVersion {
		return nil, fmt.Errorf("unknown .ppd file version %d", version)
	}
	if err := r.need(0, ppdHeaderSize); err != nil {
		return nil, err
	}
	counts, err := r.counts(4)
	if err != nil {
		return nil, err
	}
	pointers, err := r.pointers(4 + 11*4)
	if err != nil {
		return nil, err
	}
	desc := &PrefabDescription{}
	if desc.Nodes, err = parsePPDNodes(r, int(pointers.nodes), int(counts.nodes)); err != nil {
		return nil, err
	}
	if desc.NavCurves, err = parsePPDNavCurves(r, int(pointers.navCurves), int(counts.navCurves)); err != nil {
		return nil, err
	}
	if desc.Signs, err = parsePPDSigns(r, int(pointers.signs), int(counts.signs)); err != nil {
		return nil, err
	}
	if desc.Semaphores, err = parsePPDSemaphores(r, int(pointers.semaphores), int(counts.semaphores)); err != nil {
		return nil, err
	}
	if desc.SpawnPoints, err = parsePPDSpawnPoints(r, int(pointers.spawnPoints), int(counts.spawnPoints)); err != nil {
		return nil, err
	}
	if desc.TriggerPoints, err = parsePPDTriggerPoints(r, int(pointers.triggerPoints), int(counts.triggerPoints)); err != nil {
		return nil, err
	}
	if desc.NavNodes, err = parsePPDNavNodes(r, int(pointers.navNodes), int(counts.navNodes)); err != nil {
		return nil, err
	}
	if desc.MapPoints, err = parsePPDMapPoints(r, int(pointers.mapPoints), int(counts.mapPoints), len(desc.Nodes)); err != nil {
		return nil, err
	}
	return desc, nil
}

func arrayStart(ptr, count int, elemSize int, b []byte) (int, error) {
	if count == 0 {
		return 0, nil
	}
	if ptr == 0 {
		return 0, fmt.Errorf("null ppd array pointer for %d elements", count)
	}
	if ptr < 0 || ptr+count*elemSize > len(b) {
		return 0, fmt.Errorf("ppd array out of range: offset %d count %d", ptr, count)
	}
	return ptr, nil
}

func parsePPDNodes(r *ppdReader, ptr, count int) ([]PrefabNode, error) {
	start, err := arrayStart(ptr, count, ppdNodeSize, r.b)
	if err != nil {
		return nil, err
	}
	out := make([]PrefabNode, 0, count)
	for i := 0; i < count; i++ {
		off := start + i*ppdNodeSize
		pos, err := r.float3(off + 16)
		if err != nil {
			return nil, err
		}
		rot, err := r.float3(off + 28)
		if err != nil {
			return nil, err
		}
		node := PrefabNode{
			X: pos[0], Y: pos[2], Z: pos[1],
			Rotation:    math.Atan2(rot[2], rot[0]),
			RotationDir: rot,
		}
		for lane := 0; lane < 8; lane++ {
			v, err := r.i32(off + 40 + lane*4)
			if err != nil {
				return nil, err
			}
			if v != -1 {
				node.InputLanes = append(node.InputLanes, int(v))
			}
		}
		for lane := 0; lane < 8; lane++ {
			v, err := r.i32(off + 72 + lane*4)
			if err != nil {
				return nil, err
			}
			if v != -1 {
				node.OutputLanes = append(node.OutputLanes, int(v))
			}
		}
		out = append(out, node)
	}
	return out, nil
}

func normalizeRadians(a float64) float64 {
	twoPi := 2 * math.Pi
	a = math.Mod(a, twoPi)
	if a <= -math.Pi {
		a += twoPi
	}
	if a > math.Pi {
		a -= twoPi
	}
	return a
}

func parsePPDNavCurves(r *ppdReader, ptr, count int) ([]NavCurve, error) {
	start, err := arrayStart(ptr, count, ppdNavCurveSize, r.b)
	if err != nil {
		return nil, err
	}
	out := make([]NavCurve, 0, count)
	for i := 0; i < count; i++ {
		off := start + i*ppdNavCurveSize
		startPos, err := r.float3(off + 16)
		if err != nil {
			return nil, err
		}
		endPos, err := r.float3(off + 28)
		if err != nil {
			return nil, err
		}
		startRot, err := r.float4(off + 40)
		if err != nil {
			return nil, err
		}
		endRot, err := r.float4(off + 56)
		if err != nil {
			return nil, err
		}
		countNext, err := r.u32(off + 100)
		if err != nil {
			return nil, err
		}
		countPrev, err := r.u32(off + 104)
		if err != nil {
			return nil, err
		}
		semaphoreID, err := r.i32(off + 108)
		if err != nil {
			return nil, err
		}
		trafficRule, err := r.token(off + 112)
		if err != nil {
			return nil, err
		}
		navNodeIndex, err := r.u32(off + 120)
		if err != nil {
			return nil, err
		}
		curve := NavCurve{
			NavNodeIndex: float64(navNodeIndex),
			Start:        xyzRotation(startPos, startRot),
			End:          xyzRotation(endPos, endRot),
		}
		for j := 0; j < int(countNext) && j < 4; j++ {
			v, err := r.i32(off + 72 + j*4)
			if err != nil {
				return nil, err
			}
			curve.NextLines = append(curve.NextLines, int(v))
		}
		for j := 0; j < int(countPrev) && j < 4; j++ {
			v, err := r.i32(off + 88 + j*4)
			if err != nil {
				return nil, err
			}
			curve.PrevLines = append(curve.PrevLines, int(v))
		}
		if semaphoreID != -1 {
			v := float64(semaphoreID)
			curve.SemaphoreID = &v
		}
		if trafficRule != "" {
			rule := trafficRule
			curve.TrafficRule = &rule
		}
		out = append(out, curve)
	}
	return out, nil
}

func xyzRotation(pos [3]float64, quat [4]float64) XYZRotation {
	return XYZRotation{
		X: pos[0], Y: pos[2], Z: pos[1],
		Rotation:     normalizeRadians(math.Atan2(-quat[1], quat[0])*2 - math.Pi/2),
		RotationQuat: quat,
	}
}

func parsePPDSigns(r *ppdReader, ptr, count int) ([]SignNode, error) {
	start, err := arrayStart(ptr, count, ppdSignSize, r.b)
	if err != nil {
		return nil, err
	}
	out := make([]SignNode, 0, count)
	for i := 0; i < count; i++ {
		off := start + i*ppdSignSize
		name, err := r.token(off)
		if err != nil {
			return nil, err
		}
		pos, err := r.float3(off + 8)
		if err != nil {
			return nil, err
		}
		rot, err := r.float4(off + 20)
		if err != nil {
			return nil, err
		}
		model, err := r.token(off + 36)
		if err != nil {
			return nil, err
		}
		part, err := r.token(off + 44)
		if err != nil {
			return nil, err
		}
		_ = name
		out = append(out, SignNode{
			X: pos[0], Y: pos[2], Z: pos[1],
			Rotation: normalizeRadians(math.Atan2(-rot[1], rot[0])*2 - math.Pi/2),
			RotationQuat: rot, Model: model, Part: part,
		})
	}
	return out, nil
}

func parsePPDSemaphores(r *ppdReader, ptr, count int) ([]SemaphoreNode, error) {
	start, err := arrayStart(ptr, count, ppdSemaphoreSize, r.b)
	if err != nil {
		return nil, err
	}
	out := make([]SemaphoreNode, 0, count)
	for i := 0; i < count; i++ {
		off := start + i*ppdSemaphoreSize
		pos, err := r.float3(off)
		if err != nil {
			return nil, err
		}
		rot, err := r.float4(off + 12)
		if err != nil {
			return nil, err
		}
		typ, err := r.u32(off + 28)
		if err != nil {
			return nil, err
		}
		intervals, err := r.float4(off + 36)
		if err != nil {
			return nil, err
		}
		cycle, err := r.f32(off + 52)
		if err != nil {
			return nil, err
		}
		profile, err := r.token(off + 56)
		if err != nil {
			return nil, err
		}
		out = append(out, SemaphoreNode{
			X: pos[0], Y: pos[2], Z: pos[1],
			Rotation: normalizeRadians(math.Atan2(-rot[1], rot[0])*2 - math.Pi/2),
			RotationQuat: rot, Type: float64(typ), Intervals: intervals, Cycle: cycle, Profile: profile,
		})
	}
	return out, nil
}

func parsePPDSpawnPoints(r *ppdReader, ptr, count int) ([]SpawnPoint, error) {
	start, err := arrayStart(ptr, count, ppdSpawnSize, r.b)
	if err != nil {
		return nil, err
	}
	out := make([]SpawnPoint, 0, count)
	for i := 0; i < count; i++ {
		off := start + i*ppdSpawnSize
		pos, err := r.float3(off)
		if err != nil {
			return nil, err
		}
		typ, err := r.u32(off + 28)
		if err != nil {
			return nil, err
		}
		out = append(out, SpawnPoint{Type: float64(typ), X: pos[0], Y: pos[2]})
	}
	return out, nil
}

func parsePPDTriggerPoints(r *ppdReader, ptr, count int) ([]TriggerPoint, error) {
	start, err := arrayStart(ptr, count, ppdTriggerSize, r.b)
	if err != nil {
		return nil, err
	}
	out := make([]TriggerPoint, 0, count)
	for i := 0; i < count; i++ {
		off := start + i*ppdTriggerSize
		action, err := r.token(off + 4)
		if err != nil {
			return nil, err
		}
		pos, err := r.float3(off + 28)
		if err != nil {
			return nil, err
		}
		out = append(out, TriggerPoint{X: pos[0], Y: pos[2], Action: action})
	}
	return out, nil
}

func parsePPDNavNodes(r *ppdReader, ptr, count int) ([]PrefabNavNode, error) {
	start, err := arrayStart(ptr, count, ppdNavNodeSize, r.b)
	if err != nil {
		return nil, err
	}
	out := make([]PrefabNavNode, 0, count)
	for i := 0; i < count; i++ {
		off := start + i*ppdNavNodeSize
		typ, err := r.u8(off)
		if err != nil {
			return nil, err
		}
		index, err := r.u16(off + 1)
		if err != nil {
			return nil, err
		}
		connCount, err := r.u8(off + 3)
		if err != nil {
			return nil, err
		}
		typeName := "physical"
		if typ == 1 {
			typeName = "ai"
		}
		node := PrefabNavNode{Type: typeName, EndIndex: float64(index)}
		for c := 0; c < int(connCount) && c < 8; c++ {
			connOff := off + 4 + c*23
			target, err := r.u16(connOff)
			if err != nil {
				return nil, err
			}
			curveCount, err := r.u8(connOff + 6)
			if err != nil {
				return nil, err
			}
			conn := NavConnection{TargetNavNodeIndex: float64(target)}
			for k := 0; k < int(curveCount) && k < 8; k++ {
				curve, err := r.u16(connOff + 7 + k*2)
				if err != nil {
					return nil, err
				}
				conn.CurveIndices = append(conn.CurveIndices, int(curve))
			}
			node.Connections = append(node.Connections, conn)
		}
		out = append(out, node)
	}
	return out, nil
}

// road size and offset tables (REQ-PARSER-BIN-012).
type roadSizeEntry struct {
	lanesLeft  any
	lanesRight any
}

var ppdRoadSizes = map[uint8]roadSizeEntry{
	0: {0.0, 1.0}, 1: {1.0, 1.0}, 2: {2.0, 2.0}, 3: {3.0, 3.0}, 4: {4.0, 4.0},
	5: {2.0, 2.0}, 6: {3.0, 3.0}, 7: {4.0, 4.0}, 8: {0.0, 3.0}, 14: {"auto", "auto"},
}

var ppdRoadOffsets = map[uint8]float64{0: 0, 1: 1, 2: 2, 3: 5, 4: 10, 5: 15, 6: 20, 7: 25}

func parsePPDMapPoints(r *ppdReader, ptr, count, nodeCount int) ([]MapPoint, error) {
	start, err := arrayStart(ptr, count, ppdMapPointSize, r.b)
	if err != nil {
		return nil, err
	}
	skipBaseRoads := count > nodeCount+1
	seenDummy := false
	out := make([]MapPoint, 0, count)
	for i := 0; i < count; i++ {
		off := start + i*ppdMapPointSize
		sizeAndOffset, err := r.u8(off + 1)
		if err != nil {
			return nil, err
		}
		paint, err := r.u8(off + 2)
		if err != nil {
			return nil, err
		}
		navNodeBits, err := r.u8(off + 4)
		if err != nil {
			return nil, err
		}
		control, err := r.u8(off + 5)
		if err != nil {
			return nil, err
		}
		pos, err := r.float3(off + 8)
		if err != nil {
			return nil, err
		}
		var neighbors []int
		for k := 0; k < 6; k++ {
			v, err := r.i32(off + 20 + k*4)
			if err != nil {
				return nil, err
			}
			neighbors = append(neighbors, int(v))
		}
		neighborCount, err := r.u32(off + 44)
		if err != nil {
			return nil, err
		}
		if int(neighborCount) < len(neighbors) {
			neighbors = neighbors[:neighborCount]
		}
		point := MapPoint{X: pos[0], Y: pos[2], Z: pos[1], Neighbors: neighbors}
		if sizeAndOffset&0x0f == 13 {
			if seenDummy {
				return nil, fmt.Errorf("ppd polygon map point after dummy base road")
			}
			point.Type = "polygon"
			color := 0.0
			switch {
			case paint&0x02 != 0:
				color = 1
			case paint&0x04 != 0:
				color = 2
			case paint&0x08 != 0:
				color = 3
			}
			point.Color = color
			point.RoadOver = paint&0x01 != 0
			out = append(out, point)
			continue
		}
		navFlags := NavFlags{
			IsStart: control&0x01 != 0,
			IsBase:  control&0x02 != 0,
			IsExit:  control&0x04 != 0,
		}
		if skipBaseRoads && navFlags.IsBase {
			seenDummy = true
			continue
		}
		if seenDummy {
			return nil, fmt.Errorf("ppd road map point after dummy base road")
		}
		roadSize := sizeAndOffset & 0x0f
		entry, ok := ppdRoadSizes[roadSize]
		if !ok {
			entry = roadSizeEntry{0.0, 1.0}
		}
		offsetNibble := (sizeAndOffset & 0xf0) >> 4
		offset, ok := ppdRoadOffsets[offsetNibble]
		if !ok {
			offset = 0
		}
		point.Type = "road"
		point.NavFlags = navFlags
		point.NavNode = NavNodes{
			Node0: navNodeBits&0x01 != 0, Node1: navNodeBits&0x02 != 0, Node2: navNodeBits&0x04 != 0,
			Node3: navNodeBits&0x08 != 0, Node4: navNodeBits&0x10 != 0, Node5: navNodeBits&0x20 != 0,
			Node6: navNodeBits&0x40 != 0, NodeCustom: navNodeBits&0x80 != 0,
		}
		point.LanesLeft = entry.lanesLeft
		point.LanesRight = entry.lanesRight
		point.Offset = offset
		out = append(out, point)
	}
	return out, nil
}

// ParsePMG extracts the ModelDescription bounding box from a 72-byte PMG
// header (REQ-PARSER-BIN-001/002).
func ParsePMG(b []byte) (*ModelDescription, error) {
	if len(b) < 72 {
		return nil, fmt.Errorf("pmg too short: %d", len(b))
	}
	if b[0] != 21 {
		return nil, fmt.Errorf("unknown .pmg file version %d", b[0])
	}
	if string(b[1:4]) != "gmP" {
		return nil, fmt.Errorf("unexpected pmg signature %q", string(b[1:4]))
	}
	f32 := func(off int) float64 {
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(b[off:])))
	}
	center := [3]float64{f32(32), f32(36), f32(40)}
	start := [3]float64{f32(48), f32(52), f32(56)}
	end := [3]float64{f32(60), f32(64), f32(68)}
	return &ModelDescription{
		Center: [2]float64{center[0], center[2]},
		Start:  [2]float64{start[0], start[2]},
		End:    [2]float64{end[0], end[2]},
		Height: end[1] - start[1],
	}, nil
}
