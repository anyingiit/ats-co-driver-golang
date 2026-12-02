package metrics

import "sync/atomic"

type Metrics struct {
	Sessions, Received, Samples, Panics, Logs, Malformed, Oversized, Presses, Configs, Events atomic.Uint64
}
