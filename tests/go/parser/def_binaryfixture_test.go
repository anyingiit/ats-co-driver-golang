package parser

import (
	"encoding/binary"
	"math"
)

// Synthetic PPD/PMG builders for the DEF prefab/model tests (REQ-BIN-003..016).

const ppdTestVersion = 25

type ppdNodeSpec struct {
	pos, rot      [3]float32
	input, output [8]int32
}

type ppdCurveSpec struct {
	startPos, endPos [3]float32
	startRot, endRot [4]float32
	nextLines        [4]int32
	prevLines        [4]int32
	countNext        uint32
	countPrev        uint32
	semaphoreID      int32
	trafficRule      string
	navNodeIndex     uint32
}

type ppdSignSpec struct {
	name, model, part string
	pos               [3]float32
	rot               [4]float32
}

type ppdSemaphoreSpec struct {
	pos       [3]float32
	rot       [4]float32
	typ       uint32
	intervals [4]float32
	cycle     float32
	profile   string
}

type ppdSpawnSpec struct {
	pos [3]float32
	typ uint32
}

type ppdMapPointSpec struct {
	pos           [3]float32
	neighbors     [6]int32
	neighborCount uint32
	sizeAndOffset uint8
	paint         uint8
	navNodeBits   uint8
	control       uint8
}

type ppdTriggerSpec struct {
	action string
	pos    [3]float32
}

type ppdNavNodeConnSpec struct {
	target uint16
	curves []uint16
}

type ppdNavNodeSpec struct {
	typ         uint8
	index       uint16
	connections []ppdNavNodeConnSpec
}

type ppdSpec struct {
	version    uint32
	nodes      []ppdNodeSpec
	curves     []ppdCurveSpec
	signs      []ppdSignSpec
	semaphores []ppdSemaphoreSpec
	spawns     []ppdSpawnSpec
	mapPoints  []ppdMapPointSpec
	triggers   []ppdTriggerSpec
	navNodes   []ppdNavNodeSpec
}

func f32b(v float32) uint32 { return math.Float32bits(v) }

func putF32(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:], f32b(v)) }

func putF64AsF32(b []byte, off int, v float64) { putF32(b, off, float32(v)) }

// ppdTokenAlphabet is the base-38 token alphabet (NUL + 0-9a-z_).
var ppdTokenAlphabet = []byte("\x000123456789abcdefghijklmnopqrstuvwxyz_")

// encodeToken64 is the inverse of def's token64 decoder.
func encodeToken64(s string) uint64 {
	var n uint64
	for i := len(s) - 1; i >= 0; i-- {
		idx := 0
		for j, c := range ppdTokenAlphabet {
			if c == s[i] {
				idx = j
				break
			}
		}
		n = n*38 + uint64(idx)
	}
	return n
}

func appendBytes(buf *[]byte, data []byte) int {
	off := len(*buf)
	*buf = append(*buf, data...)
	return off
}

func align4(buf *[]byte) {
	for len(*buf)%4 != 0 {
		*buf = append(*buf, 0)
	}
}

// buildPPD renders a v25 prefab buffer following REQ-PARSER-BIN-004 layout.
func buildPPD(spec ppdSpec) []byte {
	if spec.version == 0 {
		spec.version = ppdTestVersion
	}
	const headerSize = 4 + 11*4 + 12*4
	buf := make([]byte, headerSize)
	binary.LittleEndian.PutUint32(buf[0:], spec.version)

	ptrs := [12]uint32{}
	counts := [11]uint32{
		uint32(len(spec.nodes)), uint32(len(spec.curves)), uint32(len(spec.signs)),
		uint32(len(spec.semaphores)), uint32(len(spec.spawns)), 0, 0,
		uint32(len(spec.mapPoints)), uint32(len(spec.triggers)), 0, uint32(len(spec.navNodes)),
	}
	// nodes
	if len(spec.nodes) > 0 {
		align4(&buf)
		ptrs[0] = uint32(len(buf))
		for _, n := range spec.nodes {
			node := make([]byte, 104)
			putF32(node, 16, n.pos[0])
			putF32(node, 20, n.pos[1])
			putF32(node, 24, n.pos[2])
			putF32(node, 28, n.rot[0])
			putF32(node, 32, n.rot[1])
			putF32(node, 36, n.rot[2])
			for i, v := range n.input {
				binary.LittleEndian.PutUint32(node[40+i*4:], uint32(v))
			}
			for i, v := range n.output {
				binary.LittleEndian.PutUint32(node[72+i*4:], uint32(v))
			}
			buf = append(buf, node...)
		}
	}
	// nav curves
	if len(spec.curves) > 0 {
		align4(&buf)
		ptrs[1] = uint32(len(buf))
		for _, c := range spec.curves {
			curve := make([]byte, 132)
			putF32(curve, 16, c.startPos[0])
			putF32(curve, 20, c.startPos[1])
			putF32(curve, 24, c.startPos[2])
			putF32(curve, 28, c.endPos[0])
			putF32(curve, 32, c.endPos[1])
			putF32(curve, 36, c.endPos[2])
			for i, v := range c.startRot {
				putF32(curve, 40+i*4, v)
			}
			for i, v := range c.endRot {
				putF32(curve, 56+i*4, v)
			}
			for i, v := range c.nextLines {
				binary.LittleEndian.PutUint32(curve[76+i*4:], uint32(v))
			}
			for i, v := range c.prevLines {
				binary.LittleEndian.PutUint32(curve[92+i*4:], uint32(v))
			}
			binary.LittleEndian.PutUint32(curve[108:], c.countNext)
			binary.LittleEndian.PutUint32(curve[112:], c.countPrev)
			binary.LittleEndian.PutUint32(curve[116:], uint32(c.semaphoreID))
			binary.LittleEndian.PutUint64(curve[120:], encodeToken64(c.trafficRule))
			binary.LittleEndian.PutUint32(curve[128:], c.navNodeIndex)
			buf = append(buf, curve...)
		}
	}
	// signs
	if len(spec.signs) > 0 {
		align4(&buf)
		ptrs[2] = uint32(len(buf))
		for _, s := range spec.signs {
			sign := make([]byte, 52)
			binary.LittleEndian.PutUint64(sign[0:], encodeToken64(s.name))
			putF32(sign, 8, s.pos[0])
			putF32(sign, 12, s.pos[1])
			putF32(sign, 16, s.pos[2])
			for i, v := range s.rot {
				putF32(sign, 20+i*4, v)
			}
			binary.LittleEndian.PutUint64(sign[36:], encodeToken64(s.model))
			binary.LittleEndian.PutUint64(sign[44:], encodeToken64(s.part))
			buf = append(buf, sign...)
		}
	}
	// semaphores
	if len(spec.semaphores) > 0 {
		align4(&buf)
		ptrs[3] = uint32(len(buf))
		for _, s := range spec.semaphores {
			sem := make([]byte, 84)
			putF32(sem, 0, s.pos[0])
			putF32(sem, 4, s.pos[1])
			putF32(sem, 8, s.pos[2])
			for i, v := range s.rot {
				putF32(sem, 12+i*4, v)
			}
			binary.LittleEndian.PutUint32(sem[28:], s.typ)
			binary.LittleEndian.PutUint32(sem[32:], 0)
			for i, v := range s.intervals {
				putF32(sem, 36+i*4, v)
			}
			putF32(sem, 52, s.cycle)
			binary.LittleEndian.PutUint64(sem[56:], encodeToken64(s.profile))
			buf = append(buf, sem...)
		}
	}
	// spawn points
	if len(spec.spawns) > 0 {
		align4(&buf)
		ptrs[4] = uint32(len(buf))
		for _, s := range spec.spawns {
			spawn := make([]byte, 36)
			putF32(spawn, 0, s.pos[0])
			putF32(spawn, 4, s.pos[1])
			putF32(spawn, 8, s.pos[2])
			binary.LittleEndian.PutUint32(spawn[28:], s.typ)
			buf = append(buf, spawn...)
		}
	}
	// map points
	if len(spec.mapPoints) > 0 {
		align4(&buf)
		ptrs[8] = uint32(len(buf))
		for _, m := range spec.mapPoints {
			mp := make([]byte, 48)
			mp[1] = m.sizeAndOffset
			mp[2] = m.paint
			mp[4] = m.navNodeBits
			mp[5] = m.control
			putF32(mp, 8, m.pos[0])
			putF32(mp, 12, m.pos[1])
			putF32(mp, 16, m.pos[2])
			for i, v := range m.neighbors {
				binary.LittleEndian.PutUint32(mp[20+i*4:], uint32(v))
			}
			binary.LittleEndian.PutUint32(mp[44:], m.neighborCount)
			buf = append(buf, mp...)
		}
	}
	// trigger points
	if len(spec.triggers) > 0 {
		align4(&buf)
		ptrs[9] = uint32(len(buf))
		for _, t := range spec.triggers {
			tr := make([]byte, 48)
			binary.LittleEndian.PutUint64(tr[4:], encodeToken64(t.action))
			putF32(tr, 28, t.pos[0])
			putF32(tr, 32, t.pos[1])
			putF32(tr, 36, t.pos[2])
			buf = append(buf, tr...)
		}
	}
	// nav nodes
	if len(spec.navNodes) > 0 {
		align4(&buf)
		ptrs[11] = uint32(len(buf))
		for _, n := range spec.navNodes {
			nn := make([]byte, 188)
			nn[0] = n.typ
			binary.LittleEndian.PutUint16(nn[1:], n.index)
			nn[3] = byte(len(n.connections))
			for ci, c := range n.connections {
				if ci >= 8 {
					break
				}
				off := 4 + ci*23
				binary.LittleEndian.PutUint16(nn[off:], c.target)
				nn[off+6] = byte(len(c.curves))
				for k, v := range c.curves {
					if k >= 8 {
						break
					}
					binary.LittleEndian.PutUint16(nn[off+7+k*2:], v)
				}
			}
			buf = append(buf, nn...)
		}
	}
	// fill counts/pointers
	for i, v := range counts {
		binary.LittleEndian.PutUint32(buf[4+i*4:], v)
	}
	for i, v := range ptrs {
		binary.LittleEndian.PutUint32(buf[4+11*4+i*4:], v)
	}
	return buf
}

// buildPMG renders a 72-byte v21 PMG header (REQ-PARSER-BIN-001/002).
func buildPMG(version byte, magic string, center, start, end [3]float32) []byte {
	b := make([]byte, 72)
	b[0] = version
	copy(b[1:4], magic)
	for i := 0; i < 3; i++ {
		putF32(b, 32+i*4, center[i])
		putF32(b, 48+i*4, start[i])
		putF32(b, 60+i*4, end[i])
	}
	return b
}
