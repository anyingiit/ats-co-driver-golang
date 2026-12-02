package ipc

import (
	"bufio"
	"encoding/binary"
	"errors"
	"net"
)

const (
	Magic         = 0x41434431
	Version       = 1
	TypeTelemetry = 1
	TypeEvent     = 2
	TypePress     = 3
	TypeLog       = 4
	TypeHello     = 5
	TypeDash      = 6
	maxPayload    = 1 << 20
)

type Conn struct {
	c net.Conn
	r *bufio.Reader
}

func (c *Conn) ReadFrame() (byte, []byte, error) {
	hdr := make([]byte, 26)
	if _, err := readFull(c.r, hdr); err != nil {
		return 0, nil, err
	}
	if binary.BigEndian.Uint32(hdr[0:4]) != Magic {
		return 0, nil, errors.New("bad magic")
	}
	if hdr[4] != Version {
		return 0, nil, errors.New("bad version")
	}
	n := binary.BigEndian.Uint32(hdr[22:26])
	if n > maxPayload {
		return 0, nil, errors.New("oversized frame")
	}
	b := make([]byte, n)
	if _, err := readFull(c.r, b); err != nil {
		return 0, nil, err
	}
	return hdr[5], b, nil
}

func (c *Conn) WriteFrame(typ byte, payload []byte) error {
	hdr := make([]byte, 26)
	binary.BigEndian.PutUint32(hdr[0:4], Magic)
	hdr[4] = Version
	hdr[5] = typ
	binary.BigEndian.PutUint32(hdr[22:26], uint32(len(payload)))
	if _, err := c.c.Write(hdr); err != nil {
		return err
	}
	_, err := c.c.Write(payload)
	return err
}
func (c *Conn) Close() error { return c.c.Close() }

func readFull(r *bufio.Reader, b []byte) (int, error) {
	got := 0
	for got < len(b) {
		n, err := r.Read(b[got:])
		got += n
		if err != nil {
			return got, err
		}
	}
	return got, nil
}

func newConn(c net.Conn) *Conn { return &Conn{c: c, r: bufio.NewReader(c)} }
