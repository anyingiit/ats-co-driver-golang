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
	ppdVersion          = 25
	ppdHeaderSize       = 4 + 11*4 + 12*4
	ppdNodeSize         = 104
	ppdNavCurveSize     = 132
	ppdSignSize         = 52
	ppdSemaphoreSize    = 84
	ppdSpawnSize        = 36
	ppdMapPointSize     = 48
	ppdTriggerSize      = 48
	ppdIntersectionSize = 16
	ppdNavNodeSize      = 188
)

func u8At(b []byte, off int) uint8 { return b[off] }

func u16At(b []byte, off int) uint16 { return binary.LittleEndian.Uint16(b[off:]) }

func u32At(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off:]) }

func i32At(b []byte, off int) int32 { return int32(u32At(b, off)) }

func u64At(b []byte, off int) uint64 { return binary.LittleEndian.Uint64(b[off:]) }

func f32At(b []byte, off int) float64 {
	return float64(math.Float32frombits(u32At(b, off)))
}

func float3At(b []byte, off int) [3]float64 {
	return [3]float64{f32At(b, off), f32At(b, off+4), f32At(b, off+8)}
}

func float4At(b []byte, off int) [4]float64 {
	return [4]float64{f32At(b, off), f32At(b, off+4), f32At(b, off+8), f32At(b, off+12)}
}

func tokenAt(b []byte, off int) string { return decodeToken64(u64At(b, off)) }

// decodeToken64 decodes a binary token64 using the base-38 alphabet
// NUL + 0-9a-z_ (REQ-PARSER 附录 B; restructure-helpers token64).
func decodeToken64(n uint64) string {
	alphabet := []byte("\x000123456789abcdefghijklmnopqrstuvwxyz_")
	var out []byte
	for {
		c := alphabet[n%38]
		if c != 0 {
			out = append(out, c)
		}
		n /= 38
		if n == 0 {
			break
		}
	}
	return string(out)
}

// ppdArray validates one variable-length PPD array and returns its slice.
func ppdArray(b []byte, ptr, count, elemSize int) ([]byte, error) {
	if count == 0 {
		return nil, nil
	}
	if ptr == 0 {
		return nil, fmt.Errorf("null ppd array pointer for %d elements", count)
	}
	if ptr < 0 || ptr+count*elemSize > len(b) {
		return nil, fmt.Errorf("ppd array out of range: offset %d count %d", ptr, count)
	}
	return b[ptr : ptr+count*elemSize], nil
}

type ppdCounts struct {
	nodes, navCurves, signs, semaphores, spawnPoints uint32
	terrainPoints, terrainVariants, mapPoints        uint32
	triggerPoints, intersections, navNodes           uint32
}

type ppdPointers struct {
	nodes, navCurves, signs, semaphores, spawnPoints  uint32
	terrainPositions, terrainNormals, terrainVariants uint32
	mapPoints, triggerPoints, intersections, navNodes uint32
}

func readPPDCounts(b []byte) ppdCounts {
	return ppdCounts{
		nodes:           u32At(b, 4),
		navCurves:       u32At(b, 8),
		signs:           u32At(b, 12),
		semaphores:      u32At(b, 16),
		spawnPoints:     u32At(b, 20),
		terrainPoints:   u32At(b, 24),
		terrainVariants: u32At(b, 28),
		mapPoints:       u32At(b, 32),
		triggerPoints:   u32At(b, 36),
		intersections:   u32At(b, 40),
		navNodes:        u32At(b, 44),
	}
}

func readPPDPointers(b []byte) ppdPointers {
	base := 4 + 11*4
	return ppdPointers{
		nodes:            u32At(b, base),
		navCurves:        u32At(b, base+4),
		signs:            u32At(b, base+8),
		semaphores:       u32At(b, base+12),
		spawnPoints:      u32At(b, base+16),
		terrainPositions: u32At(b, base+20),
		terrainNormals:   u32At(b, base+24),
		terrainVariants:  u32At(b, base+28),
		mapPoints:        u32At(b, base+32),
		triggerPoints:    u32At(b, base+36),
		intersections:    u32At(b, base+40),
		navNodes:         u32At(b, base+44),
	}
}

// ParsePPD parses a v25 prefab description buffer (REQ-PARSER-BIN-003..016).
func ParsePPD(b []byte) (*PrefabDescription, error) {
	if len(b) < 4 {
		return nil, fmt.Errorf("ppd too short")
	}
	if version := u32At(b, 0); version != ppdVersion {
		return nil, fmt.Errorf("unknown .ppd file version %d", version)
	}
	if len(b) < ppdHeaderSize {
		return nil, fmt.Errorf("ppd header out of range")
	}
	counts := readPPDCounts(b)
	pointers := readPPDPointers(b)
	desc := &PrefabDescription{}
	var err error
	if desc.Nodes, err = parsePPDNodes(b, int(pointers.nodes), int(counts.nodes)); err != nil {
		return nil, err
	}
	if desc.NavCurves, err = parsePPDNavCurves(b, int(pointers.navCurves), int(counts.navCurves)); err != nil {
		return nil, err
	}
	if desc.Signs, err = parsePPDSigns(b, int(pointers.signs), int(counts.signs)); err != nil {
		return nil, err
	}
	if desc.Semaphores, err = parsePPDSemaphores(b, int(pointers.semaphores), int(counts.semaphores)); err != nil {
		return nil, err
	}
	if desc.SpawnPoints, err = parsePPDSpawnPoints(b, int(pointers.spawnPoints), int(counts.spawnPoints)); err != nil {
		return nil, err
	}
	if desc.TriggerPoints, err = parsePPDTriggerPoints(b, int(pointers.triggerPoints), int(counts.triggerPoints)); err != nil {
		return nil, err
	}
	if desc.NavNodes, err = parsePPDNavNodes(b, int(pointers.navNodes), int(counts.navNodes)); err != nil {
		return nil, err
	}
	if desc.MapPoints, err = parsePPDMapPoints(b, int(pointers.mapPoints), int(counts.mapPoints), len(desc.Nodes)); err != nil {
		return nil, err
	}
	return desc, nil
}

func parsePPDNodes(b []byte, ptr, count int) ([]PrefabNode, error) {
	arr, err := ppdArray(b, ptr, count, ppdNodeSize)
	if err != nil {
		return nil, err
	}
	out := make([]PrefabNode, 0, count)
	for i := 0; i < count; i++ {
		off := i * ppdNodeSize
		pos := float3At(arr, off+16)
		rot := float3At(arr, off+28)
		node := PrefabNode{
			X: pos[0], Y: pos[2], Z: pos[1],
			Rotation:    fdlibmAtan2(rot[2], rot[0]),
			RotationDir: rot,
		}
		for lane := 0; lane < 8; lane++ {
			if v := i32At(arr, off+40+lane*4); v != -1 {
				node.InputLanes = append(node.InputLanes, int(v))
			}
		}
		for lane := 0; lane < 8; lane++ {
			if v := i32At(arr, off+72+lane*4); v != -1 {
				node.OutputLanes = append(node.OutputLanes, int(v))
			}
		}
		out = append(out, node)
	}
	return out, nil
}

func normalizeRadians(a float64) float64 {
	twoPi := 2 * math.Pi
	a = math.Mod(math.Mod(a, twoPi)+twoPi, twoPi)
	if a > math.Pi {
		a -= twoPi
	}
	return a
}

func parsePPDNavCurves(b []byte, ptr, count int) ([]NavCurve, error) {
	arr, err := ppdArray(b, ptr, count, ppdNavCurveSize)
	if err != nil {
		return nil, err
	}
	out := make([]NavCurve, 0, count)
	for i := 0; i < count; i++ {
		off := i * ppdNavCurveSize
		startPos := float3At(arr, off+16)
		endPos := float3At(arr, off+28)
		startRot := float4At(arr, off+40)
		endRot := float4At(arr, off+56)
		countNext := int(u32At(arr, off+108))
		countPrev := int(u32At(arr, off+112))
		semaphoreID := i32At(arr, off+116)
		trafficRule := tokenAt(arr, off+120)
		curve := NavCurve{
			NavNodeIndex: float64(u32At(arr, off+128)),
			Start:        xyzRotation(startPos, startRot),
			End:          xyzRotation(endPos, endRot),
		}
		for j := 0; j < countNext && j < 4; j++ {
			curve.NextLines = append(curve.NextLines, int(i32At(arr, off+76+j*4)))
		}
		for j := 0; j < countPrev && j < 4; j++ {
			curve.PrevLines = append(curve.PrevLines, int(i32At(arr, off+92+j*4)))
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
		Rotation:     normalizeRadians(fdlibmAtan2(-quat[2], quat[0])*2 - math.Pi/2),
		RotationQuat: quat,
	}
}

func parsePPDSigns(b []byte, ptr, count int) ([]SignNode, error) {
	arr, err := ppdArray(b, ptr, count, ppdSignSize)
	if err != nil {
		return nil, err
	}
	out := make([]SignNode, 0, count)
	for i := 0; i < count; i++ {
		off := i * ppdSignSize
		pos := float3At(arr, off+8)
		rot := float4At(arr, off+20)
		out = append(out, SignNode{
			X: pos[0], Y: pos[2], Z: pos[1],
			Rotation:     normalizeRadians(fdlibmAtan2(-rot[2], rot[0])*2 - math.Pi/2),
			RotationQuat: rot,
			Model:        tokenAt(arr, off+36),
			Part:         tokenAt(arr, off+44),
		})
	}
	return out, nil
}

func parsePPDSemaphores(b []byte, ptr, count int) ([]SemaphoreNode, error) {
	arr, err := ppdArray(b, ptr, count, ppdSemaphoreSize)
	if err != nil {
		return nil, err
	}
	out := make([]SemaphoreNode, 0, count)
	for i := 0; i < count; i++ {
		off := i * ppdSemaphoreSize
		pos := float3At(arr, off)
		rot := float4At(arr, off+12)
		out = append(out, SemaphoreNode{
			X: pos[0], Y: pos[2], Z: pos[1],
			Rotation:     normalizeRadians(fdlibmAtan2(-rot[2], rot[0])*2 - math.Pi/2),
			RotationQuat: rot,
			Type:         float64(u32At(arr, off+28)),
			Intervals:    float4At(arr, off+36),
			Cycle:        f32At(arr, off+52),
			Profile:      tokenAt(arr, off+56),
		})
	}
	return out, nil
}

func parsePPDSpawnPoints(b []byte, ptr, count int) ([]SpawnPoint, error) {
	arr, err := ppdArray(b, ptr, count, ppdSpawnSize)
	if err != nil {
		return nil, err
	}
	out := make([]SpawnPoint, 0, count)
	for i := 0; i < count; i++ {
		off := i * ppdSpawnSize
		pos := float3At(arr, off)
		out = append(out, SpawnPoint{Type: float64(u32At(arr, off+28)), X: pos[0], Y: pos[2]})
	}
	return out, nil
}

func parsePPDTriggerPoints(b []byte, ptr, count int) ([]TriggerPoint, error) {
	arr, err := ppdArray(b, ptr, count, ppdTriggerSize)
	if err != nil {
		return nil, err
	}
	out := make([]TriggerPoint, 0, count)
	for i := 0; i < count; i++ {
		off := i * ppdTriggerSize
		pos := float3At(arr, off+28)
		out = append(out, TriggerPoint{X: pos[0], Y: pos[2], Action: tokenAt(arr, off+4)})
	}
	return out, nil
}

func parsePPDNavNodes(b []byte, ptr, count int) ([]PrefabNavNode, error) {
	arr, err := ppdArray(b, ptr, count, ppdNavNodeSize)
	if err != nil {
		return nil, err
	}
	out := make([]PrefabNavNode, 0, count)
	for i := 0; i < count; i++ {
		off := i * ppdNavNodeSize
		typ := u8At(arr, off)
		node := PrefabNavNode{
			Type:     "physical",
			EndIndex: float64(u16At(arr, off+1)),
		}
		if typ == 1 {
			node.Type = "ai"
		}
		connCount := int(u8At(arr, off+3))
		for c := 0; c < connCount && c < 8; c++ {
			connOff := off + 4 + c*23
			conn := NavConnection{TargetNavNodeIndex: float64(u16At(arr, connOff))}
			curveCount := int(u8At(arr, connOff+6))
			for k := 0; k < curveCount && k < 8; k++ {
				conn.CurveIndices = append(conn.CurveIndices, int(u16At(arr, connOff+7+k*2)))
			}
			node.Connections = append(node.Connections, conn)
		}
		out = append(out, node)
	}
	return out, nil
}

// roadSizeEntry is one entry of the REQ-PARSER-BIN-012 road size table.
type roadSizeEntry struct {
	lanesLeft  any
	lanesRight any
}

var ppdRoadSizes = map[uint8]roadSizeEntry{
	0: {0.0, 1.0}, 1: {1.0, 1.0}, 2: {2.0, 2.0}, 3: {3.0, 3.0}, 4: {4.0, 4.0},
	5: {2.0, 2.0}, 6: {3.0, 3.0}, 7: {4.0, 4.0}, 8: {0.0, 3.0}, 14: {"auto", "auto"},
}

var ppdRoadOffsets = map[uint8]float64{0: 0, 1: 1, 2: 2, 3: 5, 4: 10, 5: 15, 6: 20, 7: 25}

func parsePPDMapPoints(b []byte, ptr, count, nodeCount int) ([]MapPoint, error) {
	arr, err := ppdArray(b, ptr, count, ppdMapPointSize)
	if err != nil {
		return nil, err
	}
	skipBaseRoads := count > nodeCount+1
	seenDummy := false
	out := make([]MapPoint, 0, count)
	for i := 0; i < count; i++ {
		off := i * ppdMapPointSize
		sizeAndOffset := u8At(arr, off+1)
		paint := u8At(arr, off+2)
		navNodeBits := u8At(arr, off+4)
		control := u8At(arr, off+5)
		pos := float3At(arr, off+8)
		neighbors := make([]int, 0, 6)
		for k := 0; k < 6; k++ {
			neighbors = append(neighbors, int(i32At(arr, off+20+k*4)))
		}
		if neighborCount := int(u32At(arr, off+44)); neighborCount < len(neighbors) {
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
		entry, ok := ppdRoadSizes[sizeAndOffset&0x0f]
		if !ok {
			entry = roadSizeEntry{0.0, 1.0}
		}
		offset, ok := ppdRoadOffsets[(sizeAndOffset&0xf0)>>4]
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
	center := float3At(b, 32)
	start := float3At(b, 48)
	end := float3At(b, 60)
	return &ModelDescription{
		Center: [2]float64{center[0], center[2]},
		Start:  [2]float64{start[0], start[2]},
		End:    [2]float64{end[0], end[2]},
		Height: end[1] - start[1],
	}, nil
}
