package routing

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
)

// NavGraph is the route graph + node lookup injected into the nav executor.
type NavGraph struct {
	Graph        nav.GraphData
	LUT          nav.NodeLUT
	Enabled      map[int]bool
	ServiceAreas map[uint64]mapdata.ServiceArea
}

// LoadNavGraph reads usa-graph.json from graphDir and usa-nodes.json from
// parserDir, converting mapdata types to nav types (W2 integration).
func LoadNavGraph(parserDir, graphDir string) (NavGraph, error) {
	if graphDir == "" {
		graphDir = parserDir
	}
	raw, err := os.ReadFile(filepath.Join(graphDir, "usa-graph.json"))
	if err != nil {
		return NavGraph{}, fmt.Errorf("read graph file: %w", err)
	}
	gd, err := mapdata.ReadGraphDataJSON(string(raw))
	if err != nil {
		return NavGraph{}, fmt.Errorf("parse graph: %w", err)
	}
	md, err := mapdata.ReadMapData(ioutil.FromDir(parserDir), "usa", mapdata.Options{Keys: []string{"nodes"}})
	if err != nil {
		return NavGraph{}, fmt.Errorf("read nodes: %w", err)
	}
	return NavGraphFrom(gd, md), nil
}

// NavGraphFrom converts mapdata graph/nodes into nav types.
func NavGraphFrom(gd *mapdata.GraphData, md *mapdata.MappedData) NavGraph {
	graph := nav.GraphData{}
	lut := nav.NodeLUT{}
	for _, n := range gd.Nodes {
		graph[nav.NodeUid(n.UID)] = nav.Neighbors{
			Forward:  convertNeighbors(n.Neighbors.Forward),
			Backward: convertNeighbors(n.Neighbors.Backward),
		}
	}
	if md != nil {
		for uid, n := range md.Nodes {
			lut[nav.NodeUid(uid)] = nav.XZ{X: n.X, Y: n.Y}
		}
	}
	areas := map[uint64]mapdata.ServiceArea{}
	if gd != nil {
		for _, sa := range gd.ServiceAreas {
			areas[sa.UID] = sa.Area
		}
	}
	return NavGraph{Graph: graph, LUT: lut, Enabled: map[int]bool{0: true}, ServiceAreas: areas}
}

func convertNeighbors(in []*mapdata.Neighbor) []nav.Neighbor {
	out := make([]nav.Neighbor, 0, len(in))
	for _, n := range in {
		if n == nil {
			continue
		}
		dir := nav.Forward
		if n.Direction == "backward" {
			dir = nav.Backward
		}
		out = append(out, nav.Neighbor{
			NodeUID: nav.NodeUid(n.NodeUID), Distance: n.Distance, Duration: n.Duration,
			Direction: dir, DlcGuard: n.DlcGuard, IsOneLaneRoad: n.IsOneLaneRoad, IsFerry: n.IsFerry,
		})
	}
	return out
}

// NewNavExecutor returns an Executor backed by the real W2 nav implementation.
// RawRoute totals follow ADR-023: distance/duration are full-route sums over
// every edge (game unit / real second), not the P1 last-edge-truncated value.
func NewNavExecutor(ng NavGraph, mode nav.Mode) Executor {
	if mode == "" {
		mode = nav.Fastest
	}
	return func(ctx context.Context, req Request) (Result, error) {
		if len(req.Stops) < 2 {
			return Result{}, errors.New("routing: at least two stops are required")
		}
		var distance, duration float64
		steps, points, legs := 0, 0, 0
		for i := 1; i < len(req.Stops); i++ {
			start, err := nav.ParseUIDHex(req.Stops[i-1].ID)
			if err != nil {
				return Result{}, fmt.Errorf("routing: bad stop uid %q: %w", req.Stops[i-1].ID, err)
			}
			end, err := nav.ParseUIDHex(req.Stops[i].ID)
			if err != nil {
				return Result{}, fmt.Errorf("routing: bad stop uid %q: %w", req.Stops[i].ID, err)
			}
			key, err := nav.CreateRouteKey(start, end, nav.Forward, mode, nav.MapUSA)
			if err != nil {
				return Result{}, err
			}
			br, _, err := nav.GenerateRoutes(key, ng.Graph, ng.LUT, ng.Enabled)
			if err != nil {
				return Result{}, fmt.Errorf("routing: leg %d: %w", i, err)
			}
			distance += br.Distance
			duration += br.Duration
			steps += len(br.Steps)
			points += len(br.Points)
			legs++
		}
		return Result{
			Kind: req.Kind, Stops: req.Stops, Final: req.Final,
			Detail: map[string]any{
				"distance": distance, "duration": duration,
				"steps": steps, "points": points, "legs": legs, "mode": string(mode),
			},
		}, nil
	}
}
