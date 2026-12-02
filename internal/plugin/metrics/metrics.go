package metrics

import "sync/atomic"

type Metrics struct {
	Sessions, Received, Samples, Panics, Logs, Malformed, Oversized, Presses atomic.Uint64
}
