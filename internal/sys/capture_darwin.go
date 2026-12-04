//go:build darwin && cgo

package sys

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -Wno-deprecated-declarations -Wno-unused-parameter
#cgo LDFLAGS: -framework Foundation -framework AppKit -framework ScreenCaptureKit -framework CoreMedia -framework CoreGraphics -framework CoreVideo
#include "capture_bridge.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"sync"
	"time"
)

// nativeBridge is the cgo-free surface used by the adapter; tests replace it
// wholesale to cover every branch headless. Production binds the cgo wrappers
// declared in capture_bridge_seams_darwin.go.
type nativeBridge struct {
	initPlatform func() int
	listWindows  func() ([]CaptureWindow, error)
	listDisplays func() ([]CaptureDisplay, error)
	start        func(cfg CaptureStreamConfig) (nativeSession, error)
	pull         func(sess nativeSession, timeoutMS int) (CaptureFrame, int, error)
	stop         func(sess nativeSession) error
}

// defaultNativeBridge binds the bridge seams to the real ScreenCaptureKit
// implementation in capture_bridge.m. All branches live in the pure-Go helpers
// (captureBridgeWindows/Displays/Pull) so they are covered on every platform.
func defaultNativeBridge() *nativeBridge {
	return &nativeBridge{
		initPlatform: cgoInitPlatform,
		listWindows:  captureBridgeWindows,
		listDisplays: captureBridgeDisplays,
		start:        captureBridgeStart,
		pull:         captureBridgePull,
		stop:         captureBridgeStop,
	}
}

// newDarwinScreenCapture builds the ScreenCaptureKit port around a native
// bridge (tests inject a fake; production passes defaultNativeBridge()).
func newDarwinScreenCapture(native *nativeBridge) ScreenCapture {
	return &screenCapture{native: native}
}

// NewScreenCapture returns the ScreenCaptureKit capture port.
func NewScreenCapture() ScreenCapture { return newDarwinScreenCapture(defaultNativeBridge()) }

type screenCapture struct {
	mu       sync.Mutex
	stream   CaptureStream
	session  nativeSession
	stopCh   chan struct{}
	doneCh   chan struct{}
	initOnce sync.Once
	initErr  error
	native   *nativeBridge
	// pollGap throttles the poll loop while the source produces no frames.
	pollGap time.Duration
}

func (s *screenCapture) Platform() string { return "screencapturekit" }
func (s *screenCapture) Supported() bool  { return true }

// Init brings up NSApplication on the calling (main) thread.
func (s *screenCapture) Init() error {
	s.initOnce.Do(func() {
		if s.native.initPlatform() != 0 {
			s.initErr = fmt.Errorf("%w: must run on the main thread", ErrPlatformInit)
		}
	})
	return s.initErr
}

func (s *screenCapture) Windows() ([]CaptureWindow, error)   { return s.native.listWindows() }
func (s *screenCapture) Displays() ([]CaptureDisplay, error) { return s.native.listDisplays() }

// StartCapture starts the native stream and a puller goroutine that forwards
// frames into the CaptureStream.
func (s *screenCapture) StartCapture(cfg CaptureStreamConfig, stream CaptureStream) error {
	if stream == nil {
		return fmt.Errorf("%w: nil stream", ErrInvalidArgument)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopCh != nil {
		return fmt.Errorf("%w: capture already running", ErrCaptureFailed)
	}
	session, err := s.native.start(cfg)
	if err != nil {
		return err
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	gap := s.pollGap
	if gap <= 0 {
		gap = 2 * time.Millisecond
	}
	s.stream = stream
	s.session = session
	s.stopCh = stopCh
	s.doneCh = doneCh
	go s.pullLoop(session, stream, stopCh, doneCh, gap)
	return nil
}

// pullLoop drains native frames into the stream until StopCapture closes stop.
func (s *screenCapture) pullLoop(session nativeSession, stream CaptureStream, stop <-chan struct{}, done chan<- struct{}, gap time.Duration) {
	defer close(done)
	for {
		select {
		case <-stop:
			return
		default:
		}
		frame, status, err := s.native.pull(session, 200)
		if err != nil {
			stream.OnCaptureError(err)
			return
		}
		switch status {
		case 1:
			stream.OnCaptureFrame(frame)
		case 0:
			time.Sleep(gap)
		}
	}
}

func (s *screenCapture) StopCapture() error {
	s.mu.Lock()
	if s.stopCh == nil {
		s.mu.Unlock()
		return nil
	}
	session := s.session
	stopCh, doneCh := s.stopCh, s.doneCh
	s.session = nil
	s.stream = nil
	s.stopCh = nil
	s.doneCh = nil
	s.mu.Unlock()

	close(stopCh)
	<-doneCh
	return s.native.stop(session)
}
