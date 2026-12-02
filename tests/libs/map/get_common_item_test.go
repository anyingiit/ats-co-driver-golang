package maplibs

import (
	"testing"

	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
)

func commonData() *mapdata.MappedData {
	return &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			1: {UID: 1, ForwardItemUID: 0x10, BackwardItemUID: 0xbb},
			2: {UID: 2, ForwardItemUID: 0x10},
			3: {UID: 3, ForwardItemUID: 0xaa},
			4: {UID: 4, ForwardItemUID: 0xaa},
			5: {UID: 5, ForwardItemUID: 0xbb},
		},
		Roads:              map[uint64]*mapdata.Road{0x10: {UID: 0x10}},
		Prefabs:            map[uint64]*mapdata.Prefab{0xaa: {UID: 0xaa, Token: "rb"}},
		Companies:          map[uint64]*mapdata.Company{0xaa: {UID: 0xcc, PrefabUID: 0xaa}},
		PrefabDescriptions: map[string]*mapdata.PrefabDescription{"rb": {Token: "rb"}},
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map-data.ts#GetCommonItem
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_CommonItem_Dispatch(t *testing.T) {
	data := commonData()
	item, err := libsmap.GetCommonItem(1, 2, data, libsmap.CommonItemLookups{})
	if err != nil {
		t.Fatalf("common item 1->2: %v", err)
	}
	if road, ok := item.(*mapdata.Road); !ok || road.UID != 0x10 {
		t.Fatalf("1->2 common item = %T %+v, want road 0x10", item, item)
	}
	item, err = libsmap.GetCommonItem(3, 4, data, libsmap.CommonItemLookups{})
	if err != nil {
		t.Fatalf("common item 3->4: %v", err)
	}
	if prefab, ok := item.(*mapdata.Prefab); !ok || prefab.UID != 0xaa {
		t.Fatalf("3->4 common item = %T %+v, want prefab 0xaa", item, item)
	}
	if _, err := libsmap.GetCommonItem(1, 99, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("unknown node must error")
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map-data.ts#GetCommonItem
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_CommonItem_Fallbacks(t *testing.T) {
	data := commonData()
	// U-turn (same node) with shared prefab.
	item, err := libsmap.GetCommonItem(3, 3, data, libsmap.CommonItemLookups{})
	if err != nil {
		t.Fatalf("U-turn: %v", err)
	}
	if _, ok := item.(*mapdata.Prefab); !ok {
		t.Fatalf("U-turn must return the shared prefab, got %T", item)
	}
	// Ferry fallback: node 5 has ferry item uid 0xbb that both nodes don't share.
	data.Nodes[6] = &mapdata.Node{UID: 6, ForwardItemUID: 0xcc}
	ferry := &mapdata.Ferry{Token: "ferry_a", UID: 0xcc}
	item, err = libsmap.GetCommonItem(5, 6, data, libsmap.CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{0xcc: ferry}})
	if err != nil {
		t.Fatalf("ferry: %v", err)
	}
	if f, ok := item.(*mapdata.Ferry); !ok || f.UID != 0xcc {
		t.Fatalf("ferry fallback = %T %+v", item, item)
	}
	// Company fallback: nodes share no item but company maps to prefab.
	data.Nodes[7] = &mapdata.Node{UID: 7, ForwardItemUID: 0x101}
	data.Nodes[8] = &mapdata.Node{UID: 8, ForwardItemUID: 0x102}
	comp := &mapdata.Company{UID: 0xcc, PrefabUID: 0xaa}
	data.Companies[0x101] = comp
	item, err = libsmap.GetCommonItem(7, 8, data, libsmap.CommonItemLookups{CompaniesByPrefab: map[uint64]*mapdata.Company{0x102: comp}})
	if err != nil {
		t.Fatalf("company fallback: %v", err)
	}
	if c, ok := item.(*mapdata.Company); !ok || c.UID != 0xcc {
		t.Fatalf("company fallback = %T %+v", item, item)
	}
}
