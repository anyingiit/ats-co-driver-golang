package dashboard

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// Hub is the dashboard WebSocket hub (REQ-UIAPI §2.7/§2.8).
type Hub struct {
	mu      sync.Mutex
	clients map[*wsClient]struct{}
	hello   func() map[string]any
	onMsg   func(map[string]any)
}

// wsConn is the hijacked WebSocket transport. net.Conn satisfies it in
// production; the interface keeps the business package free of the net import
// (P6-W1c) and lets tests inject stream fakes.
type wsConn interface {
	io.Reader
	io.Writer
	io.Closer
}

type wsClient struct {
	conn wsConn
	mu   sync.Mutex
}

// NewHub creates a hub; hello builds the initial hello message and onMsg
// receives decoded client messages.
func NewHub(hello func() map[string]any, onMsg func(map[string]any)) *Hub {
	return &Hub{clients: map[*wsClient]struct{}{}, hello: hello, onMsg: onMsg}
}

// ClientCount returns the number of connected clients.
func (h *Hub) ClientCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

// Broadcast sends one message to all clients, dropping slow/broken clients.
func (h *Hub) Broadcast(m map[string]any) {
	data, err := json.Marshal(m)
	if err != nil {
		return
	}
	h.mu.Lock()
	clients := make([]*wsClient, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.Unlock()
	for _, c := range clients {
		if err := c.writeText(data); err != nil {
			h.remove(c)
		}
	}
}

// HandleClientMessage dispatches one decoded client message (test seam).
func (h *Hub) HandleClientMessage(m map[string]any) { h.onMsg(m) }

// ServeHTTP upgrades a dashboard WebSocket connection.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || !headerContains(r.Header, "Connection", "upgrade") || !headerContains(r.Header, "Upgrade", "websocket") {
		http.Error(w, "bad websocket handshake", http.StatusBadRequest)
		return
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		http.Error(w, "missing Sec-WebSocket-Key", http.StatusBadRequest)
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "websocket unsupported", http.StatusInternalServerError)
		return
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return
	}
	accept := base64.StdEncoding.EncodeToString(sha1Sum(key + wsGUID))
	_, _ = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n\r\n")
	_ = rw.Flush()
	c := &wsClient{conn: conn}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	if h.hello != nil {
		if data, err := json.Marshal(h.hello()); err == nil {
			_ = c.writeText(data)
		}
	}
	go func() {
		defer func() {
			h.remove(c)
			_ = conn.Close()
		}()
		h.readLoop(c, rw.Reader)
	}()
}

func (h *Hub) remove(c *wsClient) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

func (h *Hub) readLoop(c *wsClient, br *bufio.Reader) {
	for {
		opcode, payload, err := readFrame(br)
		if err != nil {
			return
		}
		switch opcode {
		case 0x1: // text
			var m map[string]any
			if json.Unmarshal(payload, &m) == nil && h.onMsg != nil {
				h.onMsg(m)
			}
		case 0x8: // close
			_ = c.writeClose()
			return
		case 0x9: // ping
			_ = c.writeFrame(0xA, payload)
		}
	}
}

func (c *wsClient) writeText(data []byte) error { return c.writeFrame(0x1, data) }

func (c *wsClient) writeClose() error { return c.writeFrame(0x8, []byte{0x03, 0xE8}) }

func (c *wsClient) writeFrame(opcode byte, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	header := []byte{0x80 | opcode}
	n := len(payload)
	switch {
	case n < 126:
		header = append(header, byte(n))
	case n < 65536:
		header = append(header, 126, byte(n>>8), byte(n))
	default:
		header = append(header, 127)
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(n))
		header = append(header, b[:]...)
	}
	if _, err := c.conn.Write(header); err != nil {
		return err
	}
	_, err := c.conn.Write(payload)
	return err
}

func readFrame(br *bufio.Reader) (byte, []byte, error) {
	h := make([]byte, 2)
	if _, err := io.ReadFull(br, h); err != nil {
		return 0, nil, err
	}
	opcode := h[0] & 0x0F
	masked := h[1]&0x80 != 0
	n := int(h[1] & 0x7F)
	if n == 126 {
		var b [2]byte
		if _, err := io.ReadFull(br, b[:]); err != nil {
			return 0, nil, err
		}
		n = int(binary.BigEndian.Uint16(b[:]))
	} else if n == 127 {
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
	return opcode, payload, nil
}

func sha1Sum(s string) []byte {
	sum := sha1.Sum([]byte(s))
	return sum[:]
}

func headerContains(h http.Header, name, substr string) bool {
	for _, v := range h.Values(name) {
		if containsFold(v, substr) {
			return true
		}
	}
	return false
}

func containsFold(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if equalFold(haystack[i:i+len(needle)], needle) {
			return true
		}
	}
	return false
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

var errHubClosed = errors.New("hub closed")
