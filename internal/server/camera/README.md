# Rear-view mirror camera API (`internal/server/camera`)

HTTP/WS endpoints that push the game's rear-view camera to the web dashboard.
Frames come from the ScreenCaptureKit capture module (`internal/capture` +
`internal/sys`), which streams the game window (or a display) at ~30 fps,
scaled to 640 px wide and JPEG-encoded at quality 60.

> **Privacy default: capture is OFF.** Nothing is captured, and the native
> ScreenCaptureKit API is not even called, until a client sends
> `PUT /api/camera {"enabled": true}`. The switch is part of user settings and
> survives restarts only when the user re-enables it
> (`CODRIVER_CAMERA_ENABLED=1`).

## Endpoints

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/camera` | camera status (JSON) |
| `PUT` | `/api/camera` | enable/disable capture and change parameters |
| `GET` | `/api/camera/windows` | shareable windows the user can pick |
| `GET` | `/api/camera/displays` | shareable displays |
| `GET` | `/camera/stream` | MJPEG live stream |
| `GET` | `/camera/snapshot` | latest frame as `image/jpeg` |

The routes are mounted by the composition root (`internal/app/server` →
`internal/server/dashboard.Config.Camera`). When the camera is not composed,
all of these paths return `404`.

## `GET /api/camera`

```json
{
  "enabled": true,
  "running": true,
  "supported": true,
  "platform": "screencapturekit",
  "platformOk": true,
  "options": {"fps": 30, "targetWidth": 640, "quality": 60, "windowId": 4242, "displayId": 0},
  "fps": 29.6,
  "captured": 1776,
  "encoded": 1776,
  "encodeErrors": 0,
  "dropped": 0,
  "frameBytes": 17531,
  "frameWidth": 640,
  "frameHeight": 480,
  "startedAt": "2026-12-04T08:00:00Z",
  "lastFrameAt": "2026-12-04T08:01:00Z",
  "error": ""
}
```

* `enabled` — the user's persisted switch.
* `running` — the native stream is actually active.
* `supported` / `platformOk` — the host can capture (false on Windows/Linux and
  on macOS builds without the ScreenCaptureKit bridge).
* `fps` — measured encode rate over the last 60 frames.
* `dropped` — frames overwritten by backpressure (slow consumers/decoders).

## `PUT /api/camera`

Every field is optional; omitted fields keep their current value.

```json
{"enabled": true, "fps": 30, "targetWidth": 640, "quality": 60, "windowId": 4242}
```

* `fps` 1..60 (default 30), `targetWidth` 64..4096 (default 640),
  `quality` 1..100 (default 60).
* `windowId` and `displayId` are mutually exclusive; setting one clears the
  other. Use `GET /api/camera/windows` to discover ids.
* Changing parameters while running restarts the native stream.
* Response is the same body as `GET /api/camera`.

Error responses: `{"error": "<code>", "message": "...", "status": {...}}`
with HTTP `400` (invalid options/JSON), `501` (platform not supported),
`410` (manager closed) or `500` (native start failure).

## `GET /camera/stream` (MJPEG)

`Content-Type: multipart/x-mixed-replace; boundary=camera`, `Cache-Control:
no-store`. Each part is:

```
--camera\r\n
Content-Type: image/jpeg\r\n
Content-Length: <n>\r\n
X-Camera-Seq: <seq>\r\n
\r\n
<JPEG bytes>\r\n
```

* Frame rate follows the capture rate (~30 fps by default).
* `X-Camera-Seq` is monotonically increasing; gaps mean frames were dropped
  for that client (backpressure), which is expected and harmless for a mirror.
* A slow client never blocks capture: its buffer holds 2 frames and the oldest
  is overwritten.
* If no frame arrives within `FrameTimeout` (5 s default) or `StreamTimeout`
  elapses, the stream ends so the client reconnects instead of hanging.
* Works directly as an `<img src="/camera/stream">` — no JavaScript needed.

## `GET /camera/snapshot`

Returns the latest JPEG with `X-Camera-Seq` and `Content-Length`. Returns
`404 {"error":"no-frame"}` before the first frame is captured.

## Configuration (environment, read at server start)

| Variable | Meaning |
|---|---|
| `CODRIVER_CAMERA_ENABLED` | `1`/`true` starts capture immediately (default off) |
| `CODRIVER_CAMERA_FPS` | capture frame rate (default 30) |
| `CODRIVER_CAMERA_WIDTH` | output width in px (default 640) |
| `CODRIVER_CAMERA_QUALITY` | JPEG quality (default 60) |
| `CODRIVER_CAMERA_WINDOW_ID` | window to capture |
| `CODRIVER_CAMERA_DISPLAY_ID` | display to capture when no window is set |

## Measured numbers (macOS 15, M3 Pro)

| Target | fps | avg JPEG | size |
|---|---|---|---|
| American Truck Simulator window 1512×982 | 29.3 | 16.2 KB | 640×415 |
| Clock window 1024×769 | 29.4–29.6 | 17.5 KB | 640×480 |
| Animated 60 Hz window 960×632 | 25.7 | 12.5 KB | 640×421 |
| Primary display 1512×982 | 25.3 | 31.6 KB | 640×415 |

Go-side encode cost is ~3.1 ms/frame (~320 fps standalone), i.e. it is not the
bottleneck; ScreenCaptureKit delivery cadence is.
