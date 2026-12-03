package io

import (
	"testing"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
)

// REQ: REQ-LIB-060
// IFACE: docs/05-interfaces/libs.ts#readMapData
// TBD: TBD-LIB-020
func TestGoTestLibs_IO_Trim_NodesReference(t *testing.T) {
	src := ioutil.FromDir(fixtureDir(t))
	data, err := mapdata.ReadMapData(src, "usa", mapdata.Options{Keys: []string{"nodes", "roads"}})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(data.Nodes) != 3 {
		t.Fatalf("nodes after reference trimming = %d, want 3 (01,05,04)", len(data.Nodes))
	}
	for _, uid := range []uint64{0x01, 0x05, 0x04} {
		if data.Nodes[uid] == nil {
			t.Fatalf("referenced node %x must be preserved", uid)
		}
	}
	if data.Nodes[0x03] != nil {
		t.Fatalf("node 03 is only referenced by hidden road 11 and must be trimmed")
	}
}

// REQ: REQ-LIB-061
// IFACE: docs/05-interfaces/libs.ts#readMapData
// TBD: TBD-LIB-020
func TestGoTestLibs_IO_Trim_CompanyPrefabConsistency(t *testing.T) {
	src := ioutil.FromDir(fixtureDir(t))
	data, err := mapdata.ReadMapData(src, "usa", mapdata.Options{Keys: []string{"companies", "prefabs", "nodes"}})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(data.Companies) != 1 || data.Companies[0xaa] == nil {
		t.Fatalf("company ab references missing prefab bc and must be dropped; got %d companies", len(data.Companies))
	}
	if data.Companies[0xab] != nil {
		t.Fatalf("dangling company ab must be pruned")
	}
}
