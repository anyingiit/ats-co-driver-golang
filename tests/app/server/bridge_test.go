package server_test

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"ats-co-driver/internal/server/telemetry"
)

type fakePluginServer struct {
	ln      net.Listener
	mu      sync.Mutex
	frames  [][]byte
	conns   int
	closed  chan struct{}
	release chan struct{}
}

func newFakePluginServer(t *testing.T) *fakePluginServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakePluginServer{ln: ln, closed: make(chan struct{}), release: make(chan struct{}, 8)}
	go f.acceptLoop()
	return f
}

func (f *fakePluginServer) acceptLoop() {
	for {
		conn, err := f.ln.Accept()
		if err != nil {
			return
		}
		f.mu.Lock()
		f.conns++
		f.mu.Unlock()
		go f.handle(conn)
	}
}

func (f *fakePluginServer) handle(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		if line == "\r\n" {
			break
		}
	}
	_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n")
	// send one telemetry frame
	payload := []byte(`{"game":"ats","paused":false,"ch":{"truck.speed":7.5}}`)
	_ = writeServerFrame(conn, 0x1, payload)
	// read client press frames until close
	for {
		op, data, err := readClientFrame(br)
		if err != nil {
			return
		}
		if op == 0x1 {
			f.mu.Lock()
			f.frames = append(f.frames, append([]byte{}, data...))
			f.mu.Unlock()
		}
	}
}

func (f *fakePluginServer) PressFrames() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]byte, len(f.frames))
	copy(out, f.frames)
	return out
}

func (f *fakePluginServer) Close() { f.ln.Close() }

func writeServerFrame(w io.Writer, opcode byte, payload []byte) error {
	header := []byte{0x80 | opcode}
	n := len(payload)
	if n < 126 {
		header = append(header, byte(n))
	} else {
		header = append(header, 126, byte(n>>8), byte(n))
	}
	if _, err := w.Write(header); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

func readClientFrame(br *bufio.Reader) (byte, []byte, error) {
	var h [2]byte
	if _, err := io.ReadFull(br, h[:]); err != nil {
		return 0, nil, err
	}
	op := h[0] & 0x0F
	n := int(h[1] & 0x7F)
	if n == 126 {
		var b [2]byte
		if _, err := io.ReadFull(br, b[:]); err != nil {
			return 0, nil, err
		}
		n = int(binary.BigEndian.Uint16(b[:]))
	}
	mask := make([]byte, 4)
	if _, err := io.ReadFull(br, mask); err != nil {
		return 0, nil, err
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(br, payload); err != nil {
		return 0, nil, err
	}
	for i := range payload {
		payload[i] ^= mask[i%4]
	}
	return op, payload, nil
}

func TestPluginBridge_ForwardsFramesAndPress(t *testing.T) {
	f := newFakePluginServer(t)
	defer f.Close()
	url := "ws://" + f.ln.Addr().String() + "/ws"
	b := telemetry.NewBridge(url)
	b.SetReconnect(20 * time.Millisecond)
	frames := make(chan []byte, 4)
	b.SetFrameHandler(func(p []byte) { frames <- append([]byte{}, p...) })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	select {
	case raw := <-frames:
		var f struct {
			Game string `json:"game"`
		}
		if err := json.Unmarshal(raw, &f); err != nil || f.Game != "ats" {
			t.Fatalf("frame handler raw=%s err=%v", raw, err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no telemetry frame forwarded")
	}
	if err := b.SendPress("enter", 99999); err != nil {
		t.Fatalf("send press: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(f.PressFrames()) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	presses := f.PressFrames()
	if len(presses) == 0 {
		t.Fatal("press was not forwarded")
	}
	s := string(presses[0])
	if !strings.Contains(s, "\"type\":\"press\"") || !strings.Contains(s, "\"hold\":6000") {
		t.Fatalf("press payload=%s (hold must be clamped to 6000)", s)
	}
	metrics := b.Metrics()
	if metrics.Frames == 0 || metrics.Presses == 0 {
		t.Fatalf("metrics=%+v", metrics)
	}
	b.Close()
}
