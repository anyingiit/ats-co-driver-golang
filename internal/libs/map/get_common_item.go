package libsmap

import (
	"fmt"

	"ats-co-driver/internal/mapdata"
)

// Lookups are the derived indices used by GetCommonItem.
type CommonItemLookups struct {
	FerriesByUID      map[uint64]*mapdata.Ferry
	CompaniesByPrefab map[uint64]*mapdata.Company
}

func itemUIDs(n *mapdata.Node) []uint64 {
	out := make([]uint64, 0, 2)
	if n.ForwardItemUID != 0 {
		out = append(out, n.ForwardItemUID)
	}
	if n.BackwardItemUID != 0 {
		out = append(out, n.BackwardItemUID)
	}
	return out
}

func containsUID(list []uint64, uid uint64) bool {
	for _, u := range list {
		if u == uid {
			return true
		}
	}
	return false
}

// GetCommonItem returns the common road/prefab/company/ferry item between two
// adjacent graph nodes (REQ-MAP-006; port of getCommonItem).
func GetCommonItem(aNodeUID, bNodeUID uint64, data *mapdata.MappedData, lookups CommonItemLookups) (any, error) {
	a := data.Nodes[aNodeUID]
	b := data.Nodes[bNodeUID]
	if a == nil || b == nil {
		return nil, fmt.Errorf("unknown node(s): %x -> %x", aNodeUID, bNodeUID)
	}
	aItemUIDs := itemUIDs(a)
	bItemUIDs := itemUIDs(b)
	var shared uint64
	found := false
	for _, au := range aItemUIDs {
		if containsUID(bItemUIDs, au) {
			shared = au
			found = true
			break
		}
	}
	if aNodeUID == bNodeUID {
		// U-turn: the common item must be a prefab.
		if !found {
			return nil, fmt.Errorf("A and B nodes can only be equal if common item is a prefab")
		}
		prefab := data.Prefabs[shared]
		if prefab == nil {
			return nil, fmt.Errorf("unknown prefab uid %x", shared)
		}
		if _, ok := data.PrefabDescriptions[prefab.Token]; !ok {
			return nil, fmt.Errorf("unknown prefab token %s", prefab.Token)
		}
		return prefab, nil
	}
	if !found {
		for _, bu := range bItemUIDs {
			if f, ok := lookups.FerriesByUID[bu]; ok {
				if f != nil {
					return f, nil
				}
				return nil, fmt.Errorf("a ferry prefab / route does not exist between nodes %x and %x", aNodeUID, bNodeUID)
			}
		}
		for _, au := range aItemUIDs {
			if f, ok := lookups.FerriesByUID[au]; ok {
				if f != nil {
					return f, nil
				}
				return nil, fmt.Errorf("a ferry prefab does not exist between nodes %x and %x", aNodeUID, bNodeUID)
			}
		}
		companies := make([]*mapdata.Company, 0, 4)
		for _, u := range append(append([]uint64{}, aItemUIDs...), bItemUIDs...) {
			if comp, ok := lookups.CompaniesByPrefab[u]; ok && comp != nil {
				companies = append(companies, comp)
				continue
			}
			if comp := data.Companies[u]; comp != nil {
				companies = append(companies, comp)
			}
		}
		if len(companies) == 0 {
			return nil, fmt.Errorf("a common item does not exist between nodes %x and %x", aNodeUID, bNodeUID)
		}
		return companies[0], nil
	}
	if r := data.Roads[shared]; r != nil {
		return r, nil
	}
	if p := data.Prefabs[shared]; p != nil {
		return p, nil
	}
	if comp := data.Companies[shared]; comp != nil {
		return comp, nil
	}
	return nil, fmt.Errorf("unknown common item for uid %x", shared)
}
