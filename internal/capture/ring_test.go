package capture

import (
	"testing"
	"time"
)

func TestRingCapacityFloor(t *testing.T) {
	r := newRing(0)
	if len(r.buf) != 1 {
		t.Fatalf("capacity = %d want 1", len(r.buf))
	}
	r = newRing(-5)
	if len(r.buf) != 1 {
		t.Fatalf("capacity = %d want 1", len(r.buf))
	}
}

func TestRingPushLatestSnapshot(t *testing.T) {
	r := newRing(3)
	for i := 1; i <= 3; i++ {
		if dropped := r.push(Frame{Seq: uint64(i)}); dropped != 0 {
			t.Fatalf("push %d dropped %d", i, dropped)
		}
	}
	if r.count() != 3 {
		t.Fatalf("count = %d", r.count())
	}
	if f, ok := r.latest(); !ok || f.Seq != 3 {
		t.Fatalf("latest = %+v %v", f, ok)
	}
	snap := r.snapshot()
	if len(snap) != 3 || snap[0].Seq != 1 || snap[2].Seq != 3 {
		t.Fatalf("snapshot = %+v", snap)
	}
	if r.dropped() != 0 {
		t.Fatalf("dropped = %d", r.dropped())
	}
}

func TestRingOverflowDropsOldest(t *testing.T) {
	r := newRing(2)
	r.push(Frame{Seq: 1})
	r.push(Frame{Seq: 2})
	if dropped := r.push(Frame{Seq: 3}); dropped != 1 {
		t.Fatalf("overflow dropped = %d want 1", dropped)
	}
	if dropped := r.push(Frame{Seq: 4}); dropped != 1 {
		t.Fatalf("overflow dropped = %d want 1", dropped)
	}
	snap := r.snapshot()
	if len(snap) != 2 || snap[0].Seq != 3 || snap[1].Seq != 4 {
		t.Fatalf("snapshot = %+v", snap)
	}
	if r.dropped() != 2 {
		t.Fatalf("dropped = %d want 2", r.dropped())
	}
	if f, _ := r.latest(); f.Seq != 4 {
		t.Fatalf("latest = %+v", f)
	}
}

func TestRingEmpty(t *testing.T) {
	r := newRing(2)
	if _, ok := r.latest(); ok {
		t.Fatal("empty latest must report false")
	}
	if got := r.snapshot(); len(got) != 0 {
		t.Fatalf("snapshot = %+v", got)
	}
	if got := r.count(); got != 0 {
		t.Fatalf("count = %d", got)
	}
	if got := r.dropped(); got != 0 {
		t.Fatalf("dropped = %d", got)
	}
}

func TestRingPushCopiesFields(t *testing.T) {
	r := newRing(2)
	at := time.Unix(1700000000, 0)
	r.push(Frame{Seq: 9, JPEG: []byte("x"), Width: 640, Height: 360, At: at})
	f, _ := r.latest()
	if f.Width != 640 || f.Height != 360 || !f.At.Equal(at) || string(f.JPEG) != "x" {
		t.Fatalf("frame = %+v", f)
	}
}
