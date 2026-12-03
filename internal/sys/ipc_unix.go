//go:build !windows

package sys

import "net"

// ListenUnix listens on a Unix domain socket.
func (s *System) ListenUnix(path string) (net.Listener, error) {
	_ = s.Remove(path)
	return net.Listen("unix", path)
}

// DialUnix connects to a Unix domain socket.
func (s *System) DialUnix(path string) (net.Conn, error) { return net.Dial("unix", path) }
