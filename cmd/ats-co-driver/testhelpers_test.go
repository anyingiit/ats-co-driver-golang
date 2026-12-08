package main

import (
	"bytes"
	"io"
	"os"
	"sync"
	"testing"
)

type readCloser struct{ io.Reader }

func (readCloser) Close() error { return nil }

type fakeProc struct {
	mu           sync.Mutex
	out          io.ReadCloser
	startErr     error
	waitErr      error
	sigErr       error
	waitCh       chan struct{}
	ignoreSignal bool
	killed       bool
}

func (f *fakeProc) StdoutPipe() (io.ReadCloser, error) { return f.out, nil }
func (f *fakeProc) Start() error                       { return f.startErr }
func (f *fakeProc) Wait() error {
	f.mu.Lock()
	ch := f.waitCh
	f.mu.Unlock()
	if ch != nil {
		<-ch
	}
	return f.waitErr
}
func (f *fakeProc) Signal(os.Signal) error {
	f.mu.Lock()
	if f.waitCh != nil && !f.ignoreSignal {
		close(f.waitCh)
		f.waitCh = nil
	}
	f.mu.Unlock()
	return f.sigErr
}
func (f *fakeProc) Kill() error {
	f.mu.Lock()
	f.killed = true
	if f.waitCh != nil {
		close(f.waitCh)
		f.waitCh = nil
	}
	f.mu.Unlock()
	return nil
}

func withVars(t *testing.T) (cleanup func()) {
	t.Helper()
	oldOut, oldErr := stdoutW, stderrW
	oldReady, oldExitTimeout := serverReadyTimeout, serverExitTimeout
	oldProc := newServerProcess
	oldExec := osExecutable
	oldListen := listenTCP
	oldGetenv := getenv
	var out, errb bytes.Buffer
	stdoutW, stderrW = &out, &errb
	cleanup = func() {
		stdoutW, stderrW = oldOut, oldErr
		serverReadyTimeout, serverExitTimeout = oldReady, oldExitTimeout
		newServerProcess = oldProc
		osExecutable = oldExec
		listenTCP = oldListen
		getenv = oldGetenv
	}
	return cleanup
}
