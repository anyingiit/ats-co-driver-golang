package server_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ats-co-driver/internal/server/dashboard"
)

func TestQRMatrix_RealEncoder(t *testing.T) {
	m, err := dashboard.QRMatrix([]byte("http://192.168.1.2:8080/"))
	if err != nil {
		t.Fatalf("QRMatrix: %v", err)
	}
	if len(m) != 25 {
		t.Fatalf("matrix size=%d want 25 (version 2)", len(m))
	}
	// finder pattern at top-left: corners and center dark, ring white.
	for _, p := range [][2]int{{0, 0}, {0, 6}, {6, 0}, {3, 3}} {
		if !m[p[0]][p[1]] {
			t.Fatalf("finder dark module missing at %v", p)
		}
	}
	if m[1][1] || m[5][5] {
		t.Fatalf("finder white ring wrong")
	}
	// timing pattern alternates.
	for i := 8; i < 17; i++ {
		if m[6][i] != (i%2 == 0) {
			t.Fatalf("timing row wrong at col %d", i)
		}
	}
	m2, _ := dashboard.QRMatrix([]byte("http://192.168.1.2:8080/"))
	if len(m2) != len(m) {
		t.Fatalf("deterministic size mismatch")
	}
	if _, err := dashboard.QRMatrix(make([]byte, 100)); err == nil {
		t.Fatalf("oversized payload accepted")
	}
	svg := dashboard.QRSVG(m)
	if !strings.Contains(svg, "<svg") || strings.Count(svg, "<rect") < 100 {
		t.Fatalf("svg too small: %d rects", strings.Count(svg, "<rect"))
	}
}

func TestQRHTTP_Endpoint(t *testing.T) {
	srv := dashboard.New(dashboard.Config{Version: "test", Home: t.TempDir()})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/qr.svg?u=http://192.168.1.2:8080")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("qr endpoint err=%v status=%v", err, resp)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "<svg") {
		t.Fatalf("expected svg body")
	}
	var b struct {
		Error string `json:"error"`
	}
	resp2, err := http.Get(ts.URL + "/api/qr.svg?u=not-a-url")
	if err != nil {
		t.Fatalf("invalid target request err=%v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != 400 {
		t.Fatalf("invalid target status=%d", resp2.StatusCode)
	}
	_ = json.NewDecoder(resp2.Body).Decode(&b)
	if b.Error == "" {
		t.Fatalf("missing error envelope")
	}
}
