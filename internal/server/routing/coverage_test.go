package routing

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
)

func TestSubmitCanceledBeforeQueue(t *testing.T) {
	// A manager without a worker and a full queue makes the enqueue select pick
	// the canceled-context branch deterministically.
	m := &Manager{exec: func(ctx context.Context, req Request) (Result, error) { return Result{}, nil }, queue: make(chan item, 1)}
	defer m.Close()
	m.queue <- item{ctx: context.Background(), req: Request{}, done: make(chan result, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Submit(ctx, Request{Kind: "route"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("submit on canceled ctx err = %v", err)
	}
}

func TestSubmitCanceledWhileWaiting(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	m := New(func(ctx context.Context, req Request) (Result, error) {
		close(started)
		<-release
		return Result{Kind: req.Kind}, nil
	})
	defer m.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		_, err := m.Submit(ctx, Request{Kind: "route"})
		errCh <- err
	}()
	<-started
	cancel()
	// The executor is still blocked, so the submit can only observe ctx.Done.
	err := <-errCh
	close(release)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("submit on ctx canceled in flight err = %v", err)
	}
}

func TestRouteAndStatsAndClose(t *testing.T) {
	m := New(func(ctx context.Context, req Request) (Result, error) {
		return Result{Kind: req.Kind, Final: req.Final}, nil
	})
	if got := m.Route(); got.Kind != "" {
		t.Fatalf("initial route = %+v", got)
	}
	if _, err := m.Submit(context.Background(), Request{Kind: "route", Final: "x"}); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if got := m.Route(); got.Kind != "route" || got.Final != "x" {
		t.Fatalf("route = %+v", got)
	}
	if maxActive, processed := m.Stats(); maxActive != 1 || processed != 1 {
		t.Fatalf("stats = %d/%d", maxActive, processed)
	}
	m.Close()
	m.Close() // second close is a no-op
	if _, err := m.Submit(context.Background(), Request{}); !errors.Is(err, ErrQueueClosed) {
		t.Fatalf("submit after close err = %v", err)
	}
}

func TestLoadNavGraphErrors(t *testing.T) {
	if _, err := LoadNavGraph(t.TempDir(), ""); err == nil {
		t.Fatal("missing graph file accepted")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "usa-graph.json"), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadNavGraph(dir, ""); err == nil {
		t.Fatal("invalid graph JSON accepted")
	}
	if err := os.WriteFile(filepath.Join(dir, "usa-graph.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadNavGraph(dir, ""); err == nil {
		t.Fatal("missing nodes accepted")
	}
}

func TestConvertNeighborsSkipsNil(t *testing.T) {
	in := []*mapdata.Neighbor{nil, {NodeUID: 7, Distance: 3, Duration: 2, Direction: "backward", DlcGuard: 1, IsOneLaneRoad: true, IsFerry: true}}
	out := convertNeighbors(in)
	if len(out) != 1 {
		t.Fatalf("neighbors = %+v", out)
	}
	if out[0].Direction != nav.Backward || out[0].NodeUID != nav.NodeUid(7) {
		t.Fatalf("neighbor = %+v", out[0])
	}
}

func TestNewNavExecutorErrors(t *testing.T) {
	exec := NewNavExecutor(NavGraph{}, "")
	if _, err := exec(context.Background(), Request{}); err == nil {
		t.Fatal("single stop accepted")
	}
	if _, err := exec(context.Background(), Request{Stops: []Stop{{ID: "zz"}, {ID: "1"}}}); err == nil {
		t.Fatal("bad start uid accepted")
	}
	if _, err := exec(context.Background(), Request{Stops: []Stop{{ID: "1"}, {ID: "zz"}}}); err == nil {
		t.Fatal("bad end uid accepted")
	}
	if _, err := exec(context.Background(), Request{Stops: []Stop{{ID: "1"}, {ID: "2"}}}); err == nil {
		t.Fatal("empty graph route accepted")
	}
	bogus := NewNavExecutor(NavGraph{}, nav.Mode("bogus"))
	if _, err := bogus(context.Background(), Request{Stops: []Stop{{ID: "1"}, {ID: "2"}}}); err == nil {
		t.Fatal("invalid mode accepted")
	}
}
