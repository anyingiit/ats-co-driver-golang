package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	appserver "ats-co-driver/internal/app/server"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
	"ats-co-driver/internal/server/routing"
)

func TestNavExecutor_ADR023FullTotals(t *testing.T) {
	forward := func(uid uint64, dist, dur float64) *mapdata.Neighbor {
		return &mapdata.Neighbor{NodeUID: uid, Distance: dist, Duration: dur, Direction: "forward"}
	}
	graphData := &mapdata.GraphData{}
	graphData.Nodes = []mapdata.GraphNode{
		{UID: 1, Neighbors: mapdata.Neighbors{Forward: []*mapdata.Neighbor{forward(2, 10, 1)}}},
		{UID: 2, Neighbors: mapdata.Neighbors{Forward: []*mapdata.Neighbor{forward(3, 20, 2)}}},
		{UID: 3},
	}
	md := &mapdata.MappedData{Nodes: map[uint64]*mapdata.Node{
		1: {UID: 1, X: 0, Y: 0}, 2: {UID: 2, X: 10, Y: 0}, 3: {UID: 3, X: 30, Y: 0},
	}}
	ng := routing.NavGraphFrom(graphData, md)
	exec := routing.NewNavExecutor(ng, nav.Fastest)
	res, err := exec(context.Background(), routing.Request{Kind: "route", Stops: []routing.Stop{
		{ID: "01", Name: "A"}, {ID: "02", Name: "B"}, {ID: "03", Name: "C"},
	}})
	if err != nil {
		t.Fatalf("executor: %v", err)
	}
	dist, _ := res.Detail["distance"].(float64)
	dur, _ := res.Detail["duration"].(float64)
	legs, _ := res.Detail["legs"].(int)
	if dist != 30 || dur != 3 || legs != 2 {
		t.Fatalf("ADR-023 totals distance=%v duration=%v legs=%v detail=%v", dist, dur, legs, res.Detail)
	}
	if _, err := exec(context.Background(), routing.Request{Stops: []routing.Stop{{ID: "01"}}}); err == nil {
		t.Fatal("single-stop route accepted")
	}
	if _, err := exec(context.Background(), routing.Request{Stops: []routing.Stop{{ID: "zz"}, {ID: "01"}}}); err == nil {
		t.Fatal("invalid uid accepted")
	}
}

func TestNavExecutor_LoadsMiniMap(t *testing.T) {
	ng, err := routing.LoadNavGraph(
		"../../../assets/golden/fixtures/mini-map/parser",
		"../../../assets/golden/fixtures/mini-map/gen",
	)
	if err != nil {
		t.Fatalf("load nav graph: %v", err)
	}
	exec := routing.NewNavExecutor(ng, nav.Shortest)
	res, err := exec(context.Background(), routing.Request{Kind: "route", Stops: []routing.Stop{
		{ID: "01", Name: "Alpha"}, {ID: "05", Name: "Fuel"},
	}})
	if err != nil {
		t.Fatalf("mini-map route: %v", err)
	}
	dist, _ := res.Detail["distance"].(float64)
	if dist <= 0 {
		t.Fatalf("mini-map route distance=%v detail=%v", dist, res.Detail)
	}
}

func TestRuntimeUsesNavRouting(t *testing.T) {
	var ready strings.Builder
	rt := appserver.New(appserver.Config{
		Version: "test", Home: t.TempDir(), Port: 0, PluginWS: "",
		StateInterval: 10 * time.Millisecond, ReadyWriter: &ready,
		ParserDir: "../../../assets/golden/fixtures/mini-map/parser",
		GraphDir:  "../../../assets/golden/fixtures/mini-map/gen",
	})
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer rt.Shutdown(context.Background())
	body := strings.NewReader(`{"kind":"route","stops":[{"id":"01","name":"A"},{"id":"05","name":"B"}]}`)
	resp, err := http.Post("http://"+rt.Addr()+"/api/route", "application/json", body)
	if err != nil {
		t.Fatalf("POST route: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("route status=%d", resp.StatusCode)
	}
	var res routing.Result
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	dist, _ := res.Detail["distance"].(float64)
	if dist <= 0 {
		t.Fatalf("nav route detail=%v", res.Detail)
	}
}
