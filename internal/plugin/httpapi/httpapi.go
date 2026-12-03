package httpapi

import (
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ats-co-driver/internal/plugin/metrics"
	"ats-co-driver/internal/plugin/state"
)

type Server struct {
	addr  string
	store *state.Store
	m     *metrics.Metrics
	home  string
	press func([]byte)
	mu    sync.Mutex
	ws    map[net.Conn]bool
	logMu sync.Mutex
}

func New(addr string, st *state.Store, m *metrics.Metrics, home string, press func([]byte)) *Server {
	s := &Server{addr: addr, store: st, m: m, home: home, press: press, ws: map[net.Conn]bool{}}
	st.Subscribe(func(b []byte) { s.broadcast(b) })
	return s
}

func (s *Server) Run(ctx context.Context) {
	mux := http.NewServeMux()
	mux.HandleFunc("/state", s.handleState)
	mux.HandleFunc("/stats", s.handleStats)
	mux.HandleFunc("/ws", s.handleWS)
	mux.HandleFunc("/", s.handleStatic)
	srv := &http.Server{Addr: s.addr, Handler: mux}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		srv.Shutdown(c)
	}()
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintln(os.Stderr, "http:", err)
	}
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	raw, _ := s.store.Snapshot()
	w.Header().Set("Content-Type", "application/json")
	if raw == nil {
		w.Write([]byte("{}"))
		return
	}
	w.Write(raw)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	raw, seq := s.store.Snapshot()
	out, _ := json.Marshal(map[string]any{
		"received": s.m.Received.Load(), "samples": s.m.Samples.Load(), "sessions": s.m.Sessions.Load(),
		"panics": s.m.Panics.Load(), "malformed": s.m.Malformed.Load(), "oversized": s.m.Oversized.Load(),
		"presses": s.m.Presses.Load(), "configs": s.m.Configs.Load(), "events": s.m.Events.Load(), "seq": seq, "payload_bytes": len(raw),
	})
	w.Header().Set("Content-Type", "application/json")
	w.Write(out)
}

func (s *Server) broadcast(b []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.ws {
		if err := writeText(c, b); err != nil {
			c.Close()
			delete(s.ws, c)
		}
	}
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Sec-WebSocket-Key")
	h := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	acc := base64.StdEncoding.EncodeToString(h[:])
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "no hijack", 500)
		return
	}
	c, brw, err := hj.Hijack()
	if err != nil {
		return
	}
	crlf := string([]byte{13, 10})
	brw.WriteString("HTTP/1.1 101 Switching Protocols" + crlf + "Upgrade: websocket" + crlf + "Connection: Upgrade" + crlf + "Sec-WebSocket-Accept: " + acc + crlf + crlf)
	brw.Flush()
	s.mu.Lock()
	s.ws[c] = true
	_ = writeText(c, []byte(`{"type":"hello","settings":{},"route":null,"suggestion":null}`))
	s.mu.Unlock()
	go s.readWS(c)
}

func (s *Server) readWS(c net.Conn) {
	defer func() { s.mu.Lock(); delete(s.ws, c); s.mu.Unlock(); c.Close() }()
	buf := make([]byte, 4096)
	for {
		c.SetReadDeadline(time.Now().Add(60 * time.Second))
		n, err := c.Read(buf)
		if err != nil {
			return
		}
		payload, ok := decodeFrame(buf[:n])
		if !ok {
			continue
		}
		var m map[string]any
		if json.Unmarshal(payload, &m) != nil {
			continue
		}
		if press, ok := m["press"].(string); ok {
			s.m.Presses.Add(1)
			hold := 200
			if v, ok := m["hold"].(float64); ok {
				hold = int(v)
			}
			msg, _ := json.Marshal(map[string]any{"mix": mixIndex(press), "hold": hold})
			if s.press != nil {
				s.press(msg)
			}
		}
	}
}

func writeText(c net.Conn, b []byte) error {
	hdr := []byte{0x81}
	l := len(b)
	if l < 126 {
		hdr = append(hdr, byte(l))
	} else if l < 65536 {
		hdr = append(hdr, 126, byte(l>>8), byte(l))
	} else {
		return fmt.Errorf("frame too large")
	}
	_, err := c.Write(append(hdr, b...))
	return err
}

func decodeFrame(b []byte) ([]byte, bool) {
	if len(b) < 2 {
		return nil, false
	}
	op := b[0] & 0x0f
	if op != 1 {
		return nil, false
	}
	mask := b[1]&0x80 != 0
	l := int(b[1] & 0x7f)
	off := 2
	if l == 126 {
		if len(b) < 4 {
			return nil, false
		}
		l = int(b[2])<<8 | int(b[3])
		off = 4
	} else if l == 127 {
		return nil, false
	}
	var key []byte
	if mask {
		if len(b) < off+4 {
			return nil, false
		}
		key = b[off : off+4]
		off += 4
	}
	if len(b) < off+l {
		return nil, false
	}
	out := make([]byte, l)
	copy(out, b[off:off+l])
	if mask {
		for i := range out {
			out[i] ^= key[i%4]
		}
	}
	return out, true
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	upath := r.URL.Path
	if strings.Contains(r.RequestURI, "..") || strings.Contains(upath, "..") {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if upath == "/" {
		upath = "/index.html"
	}
	root := s.home
	if root == "" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	p := filepath.Join(root, "web", filepath.Clean(upath))
	b, err := os.ReadFile(p)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	sum := sha1.Sum(b)
	etag := fmt.Sprintf("%q", hex.EncodeToString(sum[:]))
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", mime(p))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", cacheControl(p))
	w.Write(b)
}

func cacheControl(p string) string {
	if strings.HasSuffix(strings.ToLower(p), ".html") {
		return "no-cache"
	}
	return "public, max-age=3600"
}

func mime(p string) string {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js":
		return "application/javascript"
	case ".css":
		return "text/css"
	case ".json", ".webmanifest":
		return "application/json"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".geojson":
		return "application/json"
	default:
		return "application/octet-stream"
	}
}

var mixes = []string{"engine", "engineelect", "ignitionon", "ignitionoff", "ignitionstrt", "light", "lighton", "lightoff", "lightpark", "hblight", "lblinker", "rblinker", "flasher4way", "wipers", "wipersback", "wipers0", "wipers1", "wipers2", "wipers3", "wipers4", "cruiectrl", "cruiectrlinc", "cruiectrldec", "cruiectrlres", "parkingbrake", "handbrake", "horn", "airhorn", "beacon", "cabinlight", "parking_cams", "infotainment", "navmap", "cam1", "cam2", "cam3", "cam4", "cam5", "cam6", "camcycle", "radiotoggle", "radionext", "radioprev", "screenshot", "lwinopen", "lwinclose", "rwinopen", "rwinclose", "quickpark", "showmirrors", "activate", "radioup", "radiodown"}

func mixIndex(name string) int {
	for i, m := range mixes {
		if m == name {
			return i
		}
	}
	return -1
}
