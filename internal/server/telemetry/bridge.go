package telemetry

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sync"
	"time"

	"ats-co-driver/internal/sys"
)

// BridgeMetrics are the plugin bridge counters (REQ-TEL-001/007; NFR-003).
type BridgeMetrics struct {
	Reconnects int64
	Frames     int64
	Presses    int64
	Errors     int64
}

// Bridge is the plugin WebSocket client: it connects to CODRIVER_PLUGIN_WS,
// forwards telemetry frames to the ingest handler, reconnects after failures
// and sends press/hold input frames back to the plugin.
type Bridge struct {
	url       string
	reconnect time.Duration
	mu        sync.Mutex
	conn      bridgeConn
	dialer    sys.TCPDialer
	onFrame   func([]byte)
	onState   func(bool)
	closed    chan struct{}
	closeOnce sync.Once
	metrics   BridgeMetrics
}

// bridgeConn is the WebSocket transport. net.Conn satisfies it in production;
// the interface keeps the business package free of the net import (P6-W1c).
type bridgeConn interface {
	io.Reader
	io.Writer
	io.Closer
}

// NewBridge returns a bridge for a ws:// URL (e.g. ws://127.0.0.1:25555/ws).
// The default TCP dialer is the internal/sys host port (ADR-026).
func NewBridge(rawURL string) *Bridge {
	b := &Bridge{url: rawURL, reconnect: 2 * time.Second, dialer: sys.New(), closed: make(chan struct{})}
	if u, err := url.Parse(rawURL); err == nil && u.Host != "" {
		b.url = rawURL
	}
	return b
}

// SetFrameHandler installs the telemetry frame callback.
func (b *Bridge) SetFrameHandler(f func([]byte)) {
	b.mu.Lock()
	b.onFrame = f
	b.mu.Unlock()
}

// SetStateHandler installs a plugin-connectivity callback (REQ-UIAPI state.connected).
func (b *Bridge) SetStateHandler(f func(bool)) {
	b.mu.Lock()
	b.onState = f
	b.mu.Unlock()
}

// SetReconnect overrides the reconnect delay (tests).
func (b *Bridge) SetReconnect(d time.Duration) { b.reconnect = d }

// SetNetwork injects the P6 TCP dial capability (internal/sys port; tests use
// fakes). It replaces the pre-W1c SetDialer seam.
func (b *Bridge) SetNetwork(d sys.TCPDialer) {
	b.mu.Lock()
	b.dialer = d
	b.mu.Unlock()
}

// Metrics returns a snapshot of the counters.
func (b *Bridge) Metrics() BridgeMetrics {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.metrics
}

// Run connects and serves until ctx is cancelled; it reconnects on errors.
func (b *Bridge) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-b.closed:
			return
		default:
		}
		err := b.serveOnce(ctx)
		if err == nil {
			return
		}
		b.mu.Lock()
		b.metrics.Errors++
		b.mu.Unlock()
		select {
		case <-time.After(b.reconnect):
		case <-ctx.Done():
			return
		case <-b.closed:
			return
		}
	}
}

func (b *Bridge) serveOnce(ctx context.Context) error {
	u, err := url.Parse(b.url)
	if err != nil {
		return err
	}
	host := u.Host
	path := u.Path
	if path == "" {
		path = "/ws"
	}
	b.mu.Lock()
	dialer := b.dialer
	b.mu.Unlock()
	if dialer == nil {
		dialer = sys.New()
	}
	// Legacy behavior (P5 frozen): the transport dial used a fixed 5 s timeout
	// and did not honor context cancellation; the reconnect loop checks ctx
	// once the handshake has completed.
	conn, err := dialer.DialTCP(context.WithoutCancel(ctx), host)
	if err != nil {
		return err
	}
	b.mu.Lock()
	b.conn = conn
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		if b.conn == conn {
			b.conn = nil
		}
		b.mu.Unlock()
		_ = conn.Close()
	}()
	br, err := clientHandshake(conn, host, path)
	if err != nil {
		return err
	}
	b.mu.Lock()
	b.metrics.Reconnects++
	state := b.onState
	b.mu.Unlock()
	if state != nil {
		state(true)
	}
	defer func() {
		if state != nil {
			state(false)
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-b.closed:
			return nil
		default:
		}
		opcode, payload, err := readWSFrame(br, conn)
		if err != nil {
			return err
		}
		switch opcode {
		case 0x1:
			b.mu.Lock()
			b.metrics.Frames++
			handler := b.onFrame
			b.mu.Unlock()
			if handler != nil {
				handler(payload)
			}
		case 0x8:
			return errors.New("plugin closed websocket")
		case 0x9:
			_ = writeWSFrame(conn, 0xA, payload)
		}
	}
}

// SendPress forwards {"type":"press","key":...,"hold":...} to the plugin.
func (b *Bridge) SendPress(key string, holdMS int) error {
	if holdMS < 0 {
		holdMS = 0
	}
	if holdMS > 6000 {
		holdMS = 6000
	}
	payload := []byte(fmt.Sprintf(`{"type":"press","key":%q,"hold":%d}`, key, holdMS))
	b.mu.Lock()
	conn := b.conn
	b.mu.Unlock()
	if conn == nil {
		return errors.New("plugin bridge: not connected")
	}
	if err := writeWSFrame(conn, 0x1, payload); err != nil {
		return err
	}
	b.mu.Lock()
	b.metrics.Presses++
	b.mu.Unlock()
	return nil
}

// Close stops Run and closes the connection.
func (b *Bridge) Close() {
	b.closeOnce.Do(func() { close(b.closed) })
	b.mu.Lock()
	if b.conn != nil {
		_ = b.conn.Close()
	}
	b.mu.Unlock()
}

// randRead is a test seam for the WebSocket nonce/mask randomness; the
// production default is crypto/rand.Read.
var randRead = rand.Read

func clientHandshake(conn bridgeConn, host, path string) (*bufio.Reader, error) {
	keyBytes := make([]byte, 16)
	if _, err := randRead(keyBytes); err != nil {
		return nil, err
	}
	key := base64.StdEncoding.EncodeToString(keyBytes)
	req := "GET " + path + " HTTP/1.1\r\nHost: " + host + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: " + key + "\r\nSec-WebSocket-Version: 13\r\n\r\n"
	if _, err := io.WriteString(conn, req); err != nil {
		return nil, err
	}
	br := bufio.NewReader(conn)
	line, err := br.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if len(line) < 12 || line[:12] != "HTTP/1.1 101" {
		return nil, fmt.Errorf("plugin bridge: handshake failed: %q", line)
	}
	for {
		l, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if l == "\r\n" {
			break
		}
	}
	return br, nil
}

func writeWSFrame(w io.Writer, opcode byte, payload []byte) error {
	header := []byte{0x80 | opcode}
	n := len(payload)
	mask := make([]byte, 4)
	if _, err := randRead(mask); err != nil {
		return err
	}
	switch {
	case n < 126:
		header = append(header, 0x80|byte(n))
	case n < 65536:
		header = append(header, 0x80|126, byte(n>>8), byte(n))
	default:
		header = append(header, 0x80|127)
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(n))
		header = append(header, b[:]...)
	}
	masked := make([]byte, n)
	for i := range payload {
		masked[i] = payload[i] ^ mask[i%4]
	}
	if _, err := w.Write(append(header, mask...)); err != nil {
		return err
	}
	_, err := w.Write(masked)
	return err
}

func readWSFrame(br *bufio.Reader, conn bridgeConn) (byte, []byte, error) {
	var h [2]byte
	if _, err := io.ReadFull(br, h[:]); err != nil {
		return 0, nil, err
	}
	opcode := h[0] & 0x0F
	masked := h[1]&0x80 != 0
	n := int(h[1] & 0x7F)
	switch n {
	case 126:
		var b [2]byte
		if _, err := io.ReadFull(br, b[:]); err != nil {
			return 0, nil, err
		}
		n = int(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err := io.ReadFull(br, b[:]); err != nil {
			return 0, nil, err
		}
		n = int(binary.BigEndian.Uint64(b[:]))
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(br, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(br, payload); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	_ = conn
	return opcode, payload, nil
}

var _ = sha1.Sum
