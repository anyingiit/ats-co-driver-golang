package dashboard

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// cameraStub is a stand-in for the rear-camera handler mounted by the
// composition root (internal/server/camera.Handler satisfies http.Handler).
type cameraStub struct {
	hits   int
	status int
}

func (c *cameraStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.hits++
	status := c.status
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	_, _ = w.Write([]byte("camera:" + r.URL.Path))
}

func newCameraTestServer(t *testing.T, camera http.Handler) *httptest.Server {
	t.Helper()
	s := New(Config{Home: t.TempDir(), Camera: camera})
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	return srv
}

func TestCameraRoutesNotFoundWhenNil(t *testing.T) {
	srv := newCameraTestServer(t, nil)
	for _, path := range []string{"/api/camera", "/api/camera/windows", "/api/camera/displays", "/camera/stream", "/camera/snapshot"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("get %s: %v", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s status = %d want 404 when the camera is not composed", path, resp.StatusCode)
		}
	}
}

func TestCameraRoutesMountedWhenConfigured(t *testing.T) {
	stub := &cameraStub{status: http.StatusTeapot}
	srv := newCameraTestServer(t, stub)
	for _, path := range []string{"/api/camera", "/api/camera/windows", "/api/camera/displays", "/camera/stream", "/camera/snapshot"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("get %s: %v", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusTeapot {
			t.Fatalf("%s status = %d want the camera handler's status", path, resp.StatusCode)
		}
	}
	if stub.hits != 5 {
		t.Fatalf("camera hits = %d want 5", stub.hits)
	}
}

func TestCameraMountDoesNotShadowDashboard(t *testing.T) {
	srv := newCameraTestServer(t, &cameraStub{})
	// Existing dashboard endpoints keep working with the camera mounted.
	resp, err := http.Get(srv.URL + "/api/meta")
	if err != nil {
		t.Fatalf("get meta: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/api/meta status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" && ct != "application/json; charset=utf-8" {
		t.Fatalf("/api/meta content type = %q", ct)
	}
}
