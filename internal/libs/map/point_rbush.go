package libsmap

import (
	"fmt"

	"ats-co-driver/internal/libs/rtree"
)

// Point is the minimal {x, y} element contract (REQ-MAP-015/026).
type Point struct{ X, Y float64 }

// PointRBush is the point spatial index with rbush-knn-compatible query semantics.
type PointRBush[T any] struct {
	idx *rtree.Index[T]
}

// NewPointRBush builds an index over items using pos to project each item.
func NewPointRBush[T any](items []T, pos func(T) (float64, float64)) *PointRBush[T] {
	return &PointRBush[T]{idx: rtree.New(items, pos)}
}

// FindAll returns up to maxResults items within radius of (x, y), optionally
// filtered by predicate, ordered by distance (rbush-knn semantics).
func (b *PointRBush[T]) FindAll(x, y, radius float64, maxResults int, predicate func(T) bool) ([]T, error) {
	if !(radius > 0) {
		return nil, fmt.Errorf("radius must be > 0")
	}
	if !(maxResults > 0) {
		return nil, fmt.Errorf("maxResults must be > 0")
	}
	return b.idx.FindAll(x, y, rtree.Options[T]{Radius: radius, MaxResults: maxResults, Predicate: predicate}), nil
}

// FindClosest returns the closest item within radius (if radius > 0), honoring predicate.
func (b *PointRBush[T]) FindClosest(x, y, radius float64, predicate func(T) bool) (T, bool) {
	if radius > 0 {
		got := b.idx.FindAll(x, y, rtree.Options[T]{Radius: radius, MaxResults: 1, Predicate: predicate})
		if len(got) == 0 {
			var zero T
			return zero, false
		}
		return got[0], true
	}
	return b.idx.FindClosest(x, y, predicate)
}

// NewPointIndex converts points to a PointRBush.
func NewPointIndex(points []Point) *PointRBush[Point] {
	return NewPointRBush(points, func(p Point) (float64, float64) { return p.X, p.Y })
}
