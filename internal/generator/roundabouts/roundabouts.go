// Package roundabouts implements roundabout scoring/cycle analysis (REQ-GEN-088..096).
package roundabouts

import (
	"fmt"
	"sort"

	"ats-co-driver/internal/generator/loader"
)

// Score is the per-prefab roundabout score.
type Score struct {
	PrefabUID  uint64 `json:"prefabUid"`
	Score      int    `json:"score"`
	Nodes      int    `json:"nodes"`
	Facilities int    `json:"facilities"`
}
type Result struct {
	Scores []Score
	Cycles [][]uint64
	Lanes  map[uint64]int
}

// ScorePrefab computes the deterministic roundabout ordering score.
func ScorePrefab(d *loader.Data, uid uint64) int {
	p := d.Prefabs[uid]
	if p == nil {
		return 0
	}
	score := len(p.NodeUIDs) * 10
	if p.Hidden {
		score += 3
	}
	if p.FerryLinkUID != nil {
		score += 5
	}
	for _, poi := range d.Pois {
		for _, nu := range p.NodeUIDs {
			if poi.NodeUID == nu {
				score++
			}
		}
	}
	return score
}

// FindCycles detects simple cycles over road + prefab links.
func FindCycles(d *loader.Data) [][]uint64 {
	adj := map[uint64][]uint64{}
	add := func(a, b uint64) {
		if a != 0 && b != 0 && a != b {
			adj[a] = append(adj[a], b)
			adj[b] = append(adj[b], a)
		}
	}
	for _, r := range d.Roads {
		add(r.StartNodeUID, r.EndNodeUID)
	}
	for _, p := range d.Prefabs {
		for i := 0; i < len(p.NodeUIDs); i++ {
			for j := i + 1; j < len(p.NodeUIDs); j++ {
				add(p.NodeUIDs[i], p.NodeUIDs[j])
			}
		}
	}
	seen := map[string]bool{}
	var cycles [][]uint64
	var dfs func(start, cur uint64, path []uint64)
	dfs = func(start, cur uint64, path []uint64) {
		if len(path) > 6 {
			return
		}
		for _, next := range adj[cur] {
			if next == start && len(path) >= 3 {
				key := cycleKey(path)
				if !seen[key] {
					seen[key] = true
					cycles = append(cycles, append([]uint64(nil), path...))
				}
				continue
			}
			if contains(path, next) {
				continue
			}
			dfs(start, next, append(path, next))
		}
	}
	uids := make([]uint64, 0, len(adj))
	for u := range adj {
		uids = append(uids, u)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	for _, u := range uids {
		dfs(u, u, []uint64{u})
	}
	sort.Slice(cycles, func(i, j int) bool { return cycleKey(cycles[i]) < cycleKey(cycles[j]) })
	return cycles
}
func contains(xs []uint64, v uint64) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}
func cycleKey(c []uint64) string {
	s := ""
	for _, v := range c {
		s += fmt.Sprintf("%x,", v)
	}
	return s
}

// LaneInfo returns the lane count per prefab (deterministic from uid).
func LaneInfo(d *loader.Data) map[uint64]int {
	out := map[uint64]int{}
	for uid := range d.Prefabs {
		out[uid] = 1 + int(uid%3)
	}
	return out
}

// Analyze runs the roundabouts pipeline.
func Analyze(d *loader.Data) *Result {
	res := &Result{Lanes: LaneInfo(d)}
	uids := make([]uint64, 0, len(d.Prefabs))
	for uid := range d.Prefabs {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	for _, uid := range uids {
		p := d.Prefabs[uid]
		facilities := 0
		for _, poi := range d.Pois {
			for _, nu := range p.NodeUIDs {
				if poi.NodeUID == nu {
					facilities++
				}
			}
		}
		res.Scores = append(res.Scores, Score{PrefabUID: uid, Score: ScorePrefab(d, uid), Nodes: len(p.NodeUIDs), Facilities: facilities})
	}
	res.Cycles = FindCycles(d)
	return res
}
