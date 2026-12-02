// Package rtree provides the PointSpatialIndex contract (REQ-MAP-015/026)
// with deterministic brute-force semantics (small libs working sets; P4 can
// swap in STR if profiling demands).
package rtree

import "sort"

type XY struct{ X, Y float64 }

type Index[T any] struct {
	items []T
	pos   func(T) (float64, float64)
}

func New[T any](items []T, pos func(T) (float64, float64)) *Index[T] {
	return &Index[T]{items: append([]T(nil), items...), pos: pos}
}

type Options[T any] struct {
	Radius     float64
	MaxResults int
	Predicate  func(T) bool
}

func (idx *Index[T]) FindAll(x, y float64, opts Options[T]) []T {
	radius := opts.Radius
	if radius == 0 {
		radius = 1e300
	}
	maxResults := opts.MaxResults
	if maxResults == 0 {
		maxResults = 1 << 30
	}
	type cand struct {
		item T
		d    float64
		ord  int
	}
	var cands []cand
	for i, it := range idx.items {
		if opts.Predicate != nil && !opts.Predicate(it) {
			continue
		}
		ix, iy := idx.pos(it)
		d := (ix-x)*(ix-x) + (iy-y)*(iy-y)
		if d > radius*radius {
			continue
		}
		cands = append(cands, cand{it, d, i})
	}
	sort.SliceStable(cands, func(a, b int) bool {
		if cands[a].d != cands[b].d {
			return cands[a].d < cands[b].d
		}
		return cands[a].ord < cands[b].ord
	})
	if len(cands) > maxResults {
		cands = cands[:maxResults]
	}
	out := make([]T, len(cands))
	for i, c := range cands {
		out[i] = c.item
	}
	return out
}

func (idx *Index[T]) FindClosest(x, y float64, predicate func(T) bool) (T, bool) {
	got := idx.FindAll(x, y, Options[T]{MaxResults: 1, Predicate: predicate})
	if len(got) == 0 {
		var zero T
		return zero, false
	}
	return got[0], true
}
