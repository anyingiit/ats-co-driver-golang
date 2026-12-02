//go:build windows

package ipc

import (
	"net"
	"strings"

	winio "github.com/Microsoft/go-winio"
)

type Listener struct{ l net.Listener }

// Listen accepts pipe:C:path or tcp:host:port (test-mode loopback fallback).
// A bare address maps to the default named pipe. Unix sockets are not
// available on Windows.
func Listen(addr string) (*Listener, error) {
	var l net.Listener
	var err error
	switch {
	case strings.HasPrefix(addr, "pipe:"):
		l, err = winio.ListenPipe(strings.TrimPrefix(addr, "pipe:"), nil)
	case strings.HasPrefix(addr, "tcp:"):
		l, err = net.Listen("tcp", strings.TrimPrefix(addr, "tcp:"))
	default:
		l, err = winio.ListenPipe("ats-codriver-plugin", nil)
	}
	if err != nil {
		return nil, err
	}
	return &Listener{l: l}, nil
}

func (l *Listener) Accept() (*Conn, error) {
	c, err := l.l.Accept()
	if err != nil {
		return nil, err
	}
	return newConn(c), nil
}
func (l *Listener) Close() error { return l.l.Close() }
