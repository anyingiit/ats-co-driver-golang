//go:build windows

package sys

import "net"

// ListenUnix is not available on Windows; W2 replaces this with a named-pipe
// implementation and keeps the same IPC contract.
func (s *System) ListenUnix(string) (net.Listener, error) { return nil, ErrUnsupported }

// DialUnix is not available on Windows (see ListenUnix).
func (s *System) DialUnix(string) (net.Conn, error) { return nil, ErrUnsupported }
