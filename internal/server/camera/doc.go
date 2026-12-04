// Package camera serves the rear-view mirror camera endpoints (HTTP extension
// of REQ-UIAPI): state/switch/window enumeration plus a low-latency frame
// stream for the web dashboard.
//
// Wire protocol (also documented in docs/refactor/06-go-design/camera.md):
//
//	GET  /api/camera            camera status (JSON)
//	PUT  /api/camera            {"enabled":bool,"fps":int,"targetWidth":int,"quality":int,"windowId":int,"displayId":int}
//	GET  /api/camera/windows    shareable windows (JSON)
//	GET  /api/camera/displays   shareable displays (JSON)
//	GET  /camera/stream         MJPEG multipart stream (multipart/x-mixed-replace; boundary=camera)
//	GET  /camera/snapshot       latest frame as image/jpeg (404 until the first frame)
//
// Privacy: capture is off by default; nothing captures until PUT /api/camera
// enables it explicitly.
//
// The full wire protocol (status fields, MJPEG part format, error codes,
// environment configuration and measured performance) is documented in
// internal/server/camera/README.md.
package camera
