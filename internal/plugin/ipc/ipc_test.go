package ipc

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestConnReadWriteRoundTrip(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	ca := newConn(a)
	go func() { _ = ca.WriteFrame(TypeTelemetry, []byte("hello")) }()
	typ, payload, err := newConn(b).ReadFrame()
	if err != nil || typ != TypeTelemetry || string(payload) != "hello" {
		t.Fatalf("read: %v %v %s", typ, err, payload)
	}
}

func TestReadFrameErrors(t *testing.T) {
	badMagic := make([]byte, 26)
	badVer := make([]byte, 26)
	binary.BigEndian.PutUint32(badVer[0:4], Magic)
	badVer[4] = 2
	big := make([]byte, 26)
	binary.BigEndian.PutUint32(big[0:4], Magic)
	big[4] = Version
	binary.BigEndian.PutUint32(big[22:26], maxPayload+1)
	for _, data := range [][]byte{badMagic, badVer, big} {
		a, b := net.Pipe()
		go func(d []byte) { _ = b.SetWriteDeadline(time.Now().Add(100 * time.Millisecond)); _, _ = b.Write(d) }(data)
		if _, _, err := newConn(a).ReadFrame(); err == nil {
			t.Fatal("expected error")
		}
		a.Close()
		b.Close()
	}
}

func TestListenUnixAndTCP(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ipc.sock")
	l, err := Listen("unix:" + path)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	go func() {
		c, err := net.Dial("unix", path)
		if err == nil {
			c.Close()
		}
	}()
	conn, err := l.Accept()
	if err != nil {
		t.Fatalf("accept unix: %v", err)
	}
	conn.Close()
	_ = l.Close()
	l2, err := Listen("tcp:127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen tcp: %v", err)
	}
	go func() {
		c, err := net.Dial("tcp", l2.l.Addr().String())
		if err == nil {
			c.Close()
		}
	}()
	conn2, err := l2.Accept()
	if err != nil {
		t.Fatalf("accept tcp: %v", err)
	}
	conn2.Close()
	_ = l2.Close()
}

func TestListenError(t *testing.T) {
	if _, err := Listen("unix:" + os.TempDir() + "/no/such/dir/ipc.sock"); err == nil {
		t.Fatal("expected error")
	}
}

func TestWriteFrameError(t *testing.T) {
	a, b := net.Pipe()
	b.Close()
	if err := newConn(a).WriteFrame(TypeLog, []byte("x")); err == nil {
		t.Fatal("expected write error")
	}
	a.Close()
}

var _ = bytes.Compare

func TestReadFrameShortInputs(t *testing.T) {
	// EOF before header
	a, b := net.Pipe()
	b.Close()
	if _, _, err := newConn(a).ReadFrame(); err == nil {
		t.Fatal("expected header EOF")
	}
	a.Close()
	// header present but payload truncated
	a2, b2 := net.Pipe()
	defer a2.Close()
	defer b2.Close()
	hdr := make([]byte, 26)
	binary.BigEndian.PutUint32(hdr[0:4], Magic)
	hdr[4] = Version
	binary.BigEndian.PutUint32(hdr[22:26], 10)
	_ = b2.SetWriteDeadline(time.Now().Add(100 * time.Millisecond))
	go func() { _, _ = b2.Write(append(hdr, []byte("xy")...)); b2.Close() }()
	if _, _, err := newConn(a2).ReadFrame(); err == nil {
		t.Fatal("expected payload EOF")
	}
	// readFull partial
	r := bufio.NewReader(bytes.NewReader([]byte("x")))
	if n, err := readFull(r, make([]byte, 2)); n != 1 || err == nil {
		t.Fatalf("readFull %d %v", n, err)
	}
}

func TestAcceptAfterClose(t *testing.T) {
	l, err := Listen("unix:" + filepath.Join(t.TempDir(), "x.sock"))
	if err != nil {
		t.Fatal(err)
	}
	_ = l.Close()
	if _, err := l.Accept(); err == nil {
		t.Fatal("expected accept error")
	}
	if _, err := Listen("tcp:bad-addr"); err == nil {
		t.Fatal("expected tcp listen error")
	}
}
