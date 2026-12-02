package launcher

import (
	"context"
	"errors"
	"time"
)

// HandoffTiming is the fixed setup->server handoff delay (REQ-LAUNCH-SERVER-001).
const HandoffTiming = 1800 * time.Millisecond

// HandoffDeps drives the setup->server handoff (REQ-LAUNCH-SERVER-001..005).
type HandoffDeps struct {
	Sleep       func(ctx context.Context, d time.Duration) error
	CloseSetup  func()
	SpawnServer func(ctx context.Context) (ready <-chan string, exit <-chan int, err error)
	OnReady     func(line string)
	Timeout     time.Duration
}

// Handoff waits, closes setup, starts the server, waits for its ready line and
// returns the server exit code (null -> 0).
func Handoff(ctx context.Context, d HandoffDeps) (int, error) {
	if d.Sleep == nil {
		d.Sleep = func(ctx context.Context, dur time.Duration) error {
			t := time.NewTimer(dur)
			defer t.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C:
				return nil
			}
		}
	}
	if d.Timeout == 0 {
		d.Timeout = 60 * time.Second
	}
	if err := d.Sleep(ctx, HandoffTiming); err != nil {
		return 1, err
	}
	if d.CloseSetup != nil {
		d.CloseSetup()
	}
	if d.SpawnServer == nil {
		return 1, errors.New("no server spawner")
	}
	ready, exit, err := d.SpawnServer(ctx)
	if err != nil {
		return 1, err
	}
	timer := time.NewTimer(d.Timeout)
	defer timer.Stop()
	readyReceived := false
	for !readyReceived {
		select {
		case line, ok := <-ready:
			if ok && d.OnReady != nil {
				d.OnReady(line)
			}
			readyReceived = true
			ready = nil
		case code := <-exit:
			if !readyReceived {
				return code, nil
			}
		case <-timer.C:
			return 1, errors.New("server did not become ready")
		case <-ctx.Done():
			return 1, ctx.Err()
		}
	}
	for {
		select {
		case code := <-exit:
			return code, nil
		case <-timer.C:
			return 1, errors.New("server did not exit")
		case <-ctx.Done():
			return 1, ctx.Err()
		}
	}
}
