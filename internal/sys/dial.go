package sys

import (
	"context"
	"net"
	"time"
)

// TCPDialer is the raw TCP dial capability port used by the plugin WebSocket
// bridge (P6 W1c, ADR-026). The legacy client dialed with a 5 s timeout.
type TCPDialer interface {
	DialTCP(ctx context.Context, addr string) (net.Conn, error)
}

// DialTCP dials a TCP endpoint with the legacy 5 s connect timeout.
func (s *System) DialTCP(ctx context.Context, addr string) (net.Conn, error) {
	return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", addr)
}
