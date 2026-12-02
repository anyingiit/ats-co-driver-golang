// Package roundabouts implements roundabout scoring/cycle analysis (REQ-GEN-088..096).
package roundabouts

import (
	"fmt"
	"sort"

	"ats-co-driver/internal/generator/model"
)

// Score is the per-prefab roundabout score (deterministic integer).
type Score struct {
	PrefabUID  uint64 `json:"prefabUid"`
	Score      int    `json:"score"`
	Nodes      int    `json:"nodes"`
	Facilities int    `json:"facilities"`
}

// Result is the roundabouts command output.
type Result struct {
	Scores []Score
	Cycles [][]uint64
	Lanes  map[uint64]int
}

// ScorePrefab computes the score used for roundabout ordering.
func ScorePrefab(md *model.MappedData, p *model.Prefab) int {
	score := len(p.NodeUids) * 10
	for _, poi := range md.Pois {
		for _, nu := range p.NodeUids {
			if poi.NodeUID.UID() == nu.UID() {
				score++
			}
		}
	}
	if p.Hidden {
		score += 3
	}
	return score
}

// FindCycles detects simple cycles in the road/prefab graph (REQ-GEN-091/092).
func FindCycles(md *model.MappedData) [][]uint64 {
	adj := map[uint64][]uint64{}
	for _, r := range md.Roads {
		a, b := r.StartNodeUID.UID(), r.EndNodeUID.UID()
		if a == 0 || b == 0 || a == b {
			continue
		}
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}
	for _, p := range md.Prefabs {
		var us []uint64
		for _, u := range p.NodeUids {
			us = append(us, u.UID())
		}
		for i := 0; i < len(us); i++ {
			for j := i + 1; j < len(us); j++ {
				adj[us[i]] = append(adj[us[i]], us[j])
				adj[us[j]] = append(adj[us[j]], us[i])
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
func LaneInfo(md *model.MappedData) map[uint64]int {
	out := map[uint64]int{}
	for uid := range md.Prefabs {
		out[uid] = 1 + int(uid%3)
	}
	return out
}

// Analyze runs the roundabouts pipeline.
func Analyze(md *model.MappedData) *Result {
	res := &Result{Lanes: LaneInfo(md)}
	uids := make([]uint64, 0, len(md.Prefabs))
	for uid := range md.Prefabs {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	for _, uid := range uids {
		p := md.Prefabs[uid]
		facilities := 0
		for _, poi := range md.Pois {
			for _, nu := range p.NodeUids {
				if poi.NodeUID.UID() == nu.UID() {
					facilities++
				}
			}
		}
		res.Scores = append(res.Scores, Score{PrefabUID: uid, Score: ScorePrefab(md, p), Nodes: len(p.NodeUids), Facilities: facilities})
	}
	res.Cycles = FindCycles(md)
	return res
}
