//go:build !windows

package ipc

import (
	"net"
	"os"
	"strings"
)

type Listener struct{ l net.Listener }

func Listen(addr string) (*Listener, error) {
	var l net.Listener
	var err error
	if strings.HasPrefix(addr, "tcp:") {
		l, err = net.Listen("tcp", strings.TrimPrefix(addr, "tcp:"))
	} else {
		path := strings.TrimPrefix(addr, "unix:")
		os.Remove(path)
		l, err = net.Listen("unix", path)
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
