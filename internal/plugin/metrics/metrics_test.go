package metrics

import "testing"

func TestMetrics(t *testing.T) {
	m := &Metrics{}
	m.Sessions.Add(1)
	m.Received.Add(2)
	m.Samples.Add(3)
	m.Panics.Add(4)
	m.Logs.Add(5)
	m.Malformed.Add(6)
	m.Oversized.Add(7)
	m.Presses.Add(8)
	m.Configs.Add(9)
	m.Events.Add(10)
	if m.Sessions.Load() != 1 || m.Events.Load() != 10 {
		t.Fatal("counters")
	}
}
