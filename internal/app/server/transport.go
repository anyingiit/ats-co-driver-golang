package server

import (
	"net"
)

// ListenerFactory abstracts dashboard listener creation (P6 ADR-026 seam).
// The default implementation is net.Listen; P6-W1 can swap in internal/sys
// once that package lands (read-only dependency per task-198 write scope).
type ListenerFactory interface {
	Listen(network, addr string) (net.Listener, error)
}

// Dialer abstracts plugin IPC/WS connections (UDS/named-pipe/tcp).
type Dialer interface {
	Dial(network, addr string) (net.Conn, error)
}

type defaultListenerFactory struct{}

func (defaultListenerFactory) Listen(network, addr string) (net.Listener, error) {
	return net.Listen(network, addr)
}

type defaultDialer struct{}

func (defaultDialer) Dial(network, addr string) (net.Conn, error) {
	return net.DialTimeout(network, addr, 5e9)
}

// PortAllocator returns the dashboard listen address from config; tests can
// inject a fixed/free port. P6 removes direct port arithmetic from runtime.
type PortAllocator interface {
	Addr(port int) string
}

type defaultPortAllocator struct{}

func (defaultPortAllocator) Addr(port int) string {
	return "127.0.0.1:" + itoa(port)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	b := [12]byte{}
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
