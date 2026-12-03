package io

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/base"
	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/mapdata"
)

// REQ: REQ-LIB-074
// IFACE: docs/05-interfaces/libs.ts#io index
// TBD: TBD-LIB-026
func TestGoTestLibs_IO_Index_PublicSurface(t *testing.T) {
	// Public contract: FileSource + fromDir/fromZip, readers, writers and codecs.
	var _ func(string) ioutil.FileSource = ioutil.FromDir
	var _ func(string) (ioutil.FileSource, error) = ioutil.FromZip
	var _ func(ioutil.FileSource, string, mapdata.Options) (*mapdata.MappedData, error) = mapdata.ReadMapData
	var _ func(ioutil.FileSource, string) (*mapdata.GraphData, error) = mapdata.ReadGraphData
	var _ func(ioutil.FileSource, string) (*mapdata.RoundaboutsData, error) = mapdata.ReadRoundaboutsData
	var _ func(string, any) error = mapdata.WriteArrayFile
	var _ func(string, *mapdata.GraphData) error = mapdata.WriteGraphFile
	var _ func(string, []string, []mapdata.RoundaboutDesc) error = mapdata.WriteRoundaboutsFile
	var _ func(string, []any) error = mapdata.WriteGeojsonFile
	var _ func(uint64) string = jsonx.UIDToHex
	var _ func(string) (uint64, error) = jsonx.UIDFromHex
	var _ func(error, base.LibErrorCode) bool
	if jsonx.UIDToHex(255) != "ff" {
		t.Fatalf("UIDToHex(255) != ff")
	}
}

// REQ: REQ-LIB-079
// IFACE: docs/05-interfaces/libs.ts#REQ-LIB-079
// TBD: TBD-LIB-026
func TestGoTestLibs_IO_Trace_RequirementInvariants(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	repo := filepath.Join(filepath.Dir(file), "..", "..", "..")
	reqDoc, err := os.ReadFile(filepath.Join(repo, "docs", "04-requirements", "REQ-LIB.md"))
	if err != nil {
		t.Fatalf("read REQ-LIB.md: %v", err)
	}
	reqCount := 0
	for _, line := range strings.Split(string(reqDoc), "\n") {
		if strings.HasPrefix(line, "### REQ-LIB-") {
			reqCount++
		}
	}
	if reqCount != 79 {
		t.Fatalf("REQ-LIB entries = %d, want 79", reqCount)
	}
	traceDoc, err := os.ReadFile(filepath.Join(repo, "docs", "04-requirements", "TRACEABILITY-LIB.md"))
	if err != nil {
		t.Fatalf("read TRACEABILITY-LIB.md: %v", err)
	}
	traceCount := 0
	for _, line := range strings.Split(string(traceDoc), "\n") {
		if strings.HasPrefix(line, "| REQ-LIB-") {
			traceCount++
		}
	}
	if traceCount < 79 {
		t.Fatalf("TRACEABILITY-LIB rows = %d, want >= 79", traceCount)
	}
}
