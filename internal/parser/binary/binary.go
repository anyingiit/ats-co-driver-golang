package binary

import (
	"encoding/binary"
	"fmt"
	"math"
)

// ModelDescription is the PMG header projection (REQ-PARSER-BIN-002).
type ModelDescription struct {
	Center [3]float32
	Start  [3]float32
	End    [3]float32
	Height float64
}

// ParsePMG parses the 72-byte PMG header (REQ-PARSER-BIN-001).
func ParsePMG(b []byte) (*ModelDescription, error) {
	if len(b) < 72 {
		return nil, fmt.Errorf("pmg too short: %d", len(b))
	}
	if string(b[0:3]) != "gmP" {
		return nil, fmt.Errorf("bad pmg magic")
	}
	version := b[0]
	if version != 21 {
		return nil, fmt.Errorf("unsupported pmg version %d", version)
	}
	f := func(off int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(b[off:])) }
	m := &ModelDescription{}
	for i := 0; i < 3; i++ {
		m.Center[i] = f(28 + i*4)
		m.Start[i] = f(40 + i*4)
		m.End[i] = f(52 + i*4)
	}
	m.Height = float64(m.End[1] - m.Start[1])
	return m, nil
}

// DDSHeader is the parsed DDS header (REQ-PARSER-BIN-018).
type DDSHeader struct {
	Width, Height int
	MipCount      int
	FourCC        string
}

// ParseDDSHeader parses the 124-byte DDS header.
func ParseDDSHeader(b []byte) (*DDSHeader, error) {
	if len(b) < 128 || string(b[:4]) != "DDS " {
		return nil, fmt.Errorf("invalid dds")
	}
	h := &DDSHeader{
		Height:   int(binary.LittleEndian.Uint32(b[12:])),
		Width:    int(binary.LittleEndian.Uint32(b[16:])),
		MipCount: int(binary.LittleEndian.Uint32(b[28:])),
		FourCC:   string(b[84:88]),
	}
	if h.Width <= 0 || h.Height <= 0 {
		return nil, fmt.Errorf("invalid dds dimensions")
	}
	return h, nil
}

// ParsePPD validates the PPD version word for the synthetic byte samples
// (REQ-PARSER-BIN-003; full v25 section parsing lands in P4 follow-up).
func ParsePPD(b []byte) (uint32, error) {
	if len(b) < 4 {
		return 0, fmt.Errorf("ppd too short")
	}
	v := binary.LittleEndian.Uint32(b)
	if v != 25 {
		return v, fmt.Errorf("unsupported ppd version %d", v)
	}
	return v, nil
}
