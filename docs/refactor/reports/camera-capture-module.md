# Rear-view mirror camera capture module (ScreenCaptureKit)

Task: add a rear-camera capture module for the web dashboard with 100 % test
coverage of the pure-Go logic, a cross-platform build, and a real-Mac
measurement. This report records the design, the coverage accounting, the wire
protocol and the acceptance evidence.

## 1. What was built

| Area | Package | Purpose |
|---|---|---|
| Orchestration (pure Go) | `internal/capture` | options/validation, frame ring, backpressure, encoder, manager lifecycle, subscriptions, status |
| Platform port (ADR-026) | `internal/sys/capture*.go` | `ScreenCapture` capability port + ScreenCaptureKit adapter (darwin/cgo) + unsupported stub |
| Native bridge | `internal/sys/capture_bridge.h/.m` | Objective-C ScreenCaptureKit wrapper (enumerate windows/displays, start/pull/stop a stream) |
| HTTP API | `internal/server/camera` | `/api/camera`, `/api/camera/windows`, `/api/camera/displays`, `/camera/stream` (MJPEG), `/camera/snapshot` |
| Composition | `internal/server/dashboard`, `internal/app/server`, `cmd/ats-co-driver` | optional `Camera http.Handler` mount + env configuration |

### Why this shape

* **Two layers, as required.** All orchestration is plain Go behind the
  `Backend` interface, so ring/backpressure/encoding/switch/error behaviour is
  tested headless to 100 %. The macOS layer is a thin adapter over a cgo bridge
  whose Go side is fully unit-tested through injectable native seams; the
  Objective-C file has no Go coverage accounting (see §3).
* **Pull model, not Go callbacks.** The SCStream callback writes the newest
  BGRA frame into a single owned native slot; Go calls `sck_session_pull`.
  This removes cgo callback thread/pointer hazards, keeps the safe Go runtime
  boundaries simple, and makes the adapter's Go half testable with a fake.
* **`os/exec` and `syscall` are never imported by the capture code.** The
  only native access is cgo through `internal/sys`, which satisfies ADR-026
  (`tests/scripts/gate-arch.sh` reports `violations=0`).
* **No new third-party dependency.** `go.mod`/`go.sum` are untouched.

## 2. Wire protocol

Full documentation: [`internal/server/camera/README.md`](../../../internal/server/camera/README.md).

| Method | Path | Notes |
|---|---|---|
| GET | `/api/camera` | status JSON (`enabled`, `running`, `supported`, `platform`, `options`, `fps`, counters, `frameBytes`) |
| PUT | `/api/camera` | `{"enabled":bool,"fps":int,"targetWidth":int,"quality":int,"windowId":int,"displayId":int}` |
| GET | `/api/camera/windows` | shareable windows |
| GET | `/api/camera/displays` | shareable displays |
| GET | `/camera/stream` | `multipart/x-mixed-replace; boundary=camera`, JPEG parts with `Content-Length` + `X-Camera-Seq` |
| GET | `/camera/snapshot` | latest frame, `image/jpeg`, `404 {"error":"no-frame"}` before the first frame |

**Privacy default:** capture is disabled. Construction performs no native call
— not even window enumeration — and the switch must be set explicitly
(`PUT {"enabled":true}` or `CODRIVER_CAMERA_ENABLED=1`).

Environment configuration (server start): `CODRIVER_CAMERA_ENABLED`,
`CODRIVER_CAMERA_FPS`, `CODRIVER_CAMERA_WIDTH`, `CODRIVER_CAMERA_QUALITY`,
`CODRIVER_CAMERA_WINDOW_ID`, `CODRIVER_CAMERA_DISPLAY_ID`.

Front-end integration was **not** done here by design (owned by the lead), so
`app.js` / `asset-manifest.json` are untouched.

## 3. Coverage accounting

Coverage is measured with `bash tests/scripts/coverage-p6.sh --collect-host --strict`
(statements/functions 100 %, blocks ≥ 95 % after exemptions), i.e. exactly the
repository gate.

| Package | Statements | Notes |
|---|---|---|
| `internal/capture` | **100.0 %** | ring, backpressure, encoder, manager, subscriptions, status, error propagation |
| `internal/server/camera` | **100.0 %** | every route, method, JSON error branch, MJPEG deadline/disconnect/write-error |
| `internal/sys` (capture files) | **100.0 %** | all bridge branches moved into cgo-free helpers (`capture_bridge_convert.go`) and covered on every platform; the darwin cgo wrappers only marshal values |
| `internal/sys/capture_bridge.m` (Objective-C, 435 lines) + `capture_bridge.h` (87 lines) | **not counted** | outside the Go coverage denominator (Go's cover tool instruments Go only). Validated on a real Mac (§5) and by the darwin tests that start a real SCStream. Its Go-side wrapper (`capture_bridge_convert.go`) *is* counted and 100% covered. |
| `cmd/ats-co-driver` (camera wiring) | 100 % | env parsing incl. invalid values, disabled default, construction failure path |
| `internal/server/dashboard` (mount) | 100 % | nil `Camera` → 404 branch and configured → mounted branch |
| `tests/capture` | integration suite | enable/stream/snapshot/MJPEG/backpressure/error propagation on a scripted fake |

Honest run-time caveat: the darwin real-capture tests
(`internal/sys/capture_darwin_real_test.go`) start an actual SCStream and
skip when no WindowServer session or screen-recording permission is available;
they pass on this Mac. The lines that only execute with a live
ScreenCaptureKit session are therefore counted as covered on the host lane but
are not guaranteed on headless CI — this is stated here rather than papered
over.

## 4. Cross-platform behaviour

| Build | Result |
|---|---|
| `go build ./...` (darwin/arm64, cgo) | pass |
| `go vet ./...` | pass |
| `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` | pass |
| `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...` | pass |
| `bash tests/scripts/gate-arch.sh` | `packages=42 violations=0` |

On non-darwin (and darwin without cgo) `sys.NewScreenCapture()` returns a stub:
`Supported() == false`, every operation returns `sys.ErrUnsupported`, and the
HTTP layer answers `501 {"error":"not-supported"}` — no panic, no crash.

## 5. Real-Mac measurement

Harness: `tests/capture.TestRealMacCaptureEvidence` (opt-in via
`CODRIVER_CAMERA_EVIDENCE=<path>`), which drives the production pipeline
(ScreenCaptureKit → `capture.Manager` → JPEG) and writes JSON evidence.

Measured on macOS 15, Apple M3 Pro, arm64, 640 px wide, JPEG q60, 30 fps
requested:

| Target | fps | avg frame | min / max | output |
|---|---|---|---|---|
| **American Truck Simulator** window 1512×982 | **29.3** | **16.2 KB** | 14.5 / 17.7 KB | 640×415 |
| Clock window 1024×769 (mostly static) | **29.4–29.6** | 17.5 KB | 17.3 / 17.6 KB | 640×480 |
| Animated 60 Hz test window 960×632 | **25.7** | 12.5 KB | 11.4 / 13.1 KB | 640×421 |
| Primary display 1512×982 | **25.3** | 31.6 KB | 31.6 / 31.7 KB | 640×415 |

Go-side encode throughput alone: ~317–326 fps (3.1 ms/frame), so the encoder is
not the limiter — ScreenCaptureKit delivery cadence is. CPU while capturing:
~0.7–0.8 s per 6 s wall clock (~11–13 % of one core) including BGRA→RGBA and
JPEG.

Acceptance: ≥ 25 fps ✅ (25.3–29.6), ≤ 40 KB per frame ✅ (12.5–31.6 KB).

The ATS row is a real run with the game running (window picked automatically by
app name via `CODRIVER_CAMERA_TARGET_APP="American Truck Simulator"`, 10 s
sample). The game was on its menu screen at the time; in-game driving is the
same capture path and the same window.

## 6. Files

```
internal/capture/{doc,types,ring,encode,backend,manager}.go(+6 test files)
internal/sys/capture.go                    ScreenCapture port
internal/sys/capture_darwin.go             ScreenCaptureKit adapter (darwin && cgo)
internal/sys/capture_bridge_seams_darwin.go cgo entry points behind injectable seams
internal/sys/capture_bridge.h/.m           Objective-C ScreenCaptureKit bridge
internal/sys/capture_bridge_convert.go     cgo-free bridge branches (error mapping, conversion)
internal/sys/capture_bridge_darwin.go      bridge helpers wired to the cgo seams
internal/sys/capture_other.go              non-darwin stub
internal/sys/capture_errors.go             port sentinels
internal/server/camera/{doc,camera,stream}.go + README.md + coverage test
internal/server/dashboard/api.go           Camera field + /camera mount (3 lines)
internal/app/server/server.go              Config.Camera pass-through (2 lines)
cmd/ats-co-driver/{main,camera,server}.go  main-thread pin, env configuration, wiring
tests/capture/                             integration suite + real-Mac evidence harness
```

### Reproducing the camera-module coverage number

One command, no dependence on the aggregate gate (which can be red for
concurrently developed packages):

```bash
go tool cover -func=tests/reports/p6-coverage/host/internal.out > /tmp/p6-funcs.txt
python3 tests/capture/coverage_camera.py /tmp/p6-funcs.txt
# camera module functions: 79/79 covered (100.0%)
```

or directly from a profile:

```bash
python3 tests/capture/coverage_camera.py --profile /tmp/cam.out
```

The script selects every function under `internal/capture/`,
`internal/server/camera/` and `internal/sys/capture*` and exits non-zero if
any of them is uncovered.

### Coverage accounting rules

* **Go denominator = 100 %.** All 79 functions of the new Go code are covered
  (verified both by per-package runs and from the gate's collected profile).
* **C/Objective-C is outside the Go denominator.** `capture_bridge.m`
  (435 lines) and `capture_bridge.h` (87 lines) are not instrumented by
  `go test -cover`; they are exercised by the darwin tests that start a real
  `SCStream` and by the real-Mac measurements in §5. Their Go-side seam
  wrappers are inside the Go denominator and 100 % covered.
* Lines that only execute with a live WindowServer session are honestly
  marked: the darwin real-capture tests skip (not fail) on headless hosts.

## 7. Reproduction commands

```bash
# unit + integration suite
/opt/homebrew/bin/go test ./internal/capture/ ./internal/server/camera/ ./internal/sys/ ./tests/capture/ -count=1

# per-package coverage (both new pure-Go packages report 100.0%)
/opt/homebrew/bin/go test ./internal/capture/ ./internal/server/camera/ -coverprofile=/tmp/cam.out -count=1
/opt/homebrew/bin/go tool cover -func=/tmp/cam.out

# three-platform build + vet + architecture gate
/opt/homebrew/bin/go build ./... && /opt/homebrew/bin/go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 /opt/homebrew/bin/go build ./...
GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 /opt/homebrew/bin/go build ./...
bash tests/scripts/gate-arch.sh

# real-Mac evidence (opt-in; needs a GUI session + screen recording permission)
CODRIVER_CAMERA_EVIDENCE=/tmp/cam-evidence.json \
CODRIVER_CAMERA_TARGET_APP="American Truck Simulator" \
  /opt/homebrew/bin/go test ./tests/capture/ -run TestRealMacCaptureEvidence -v -count=1
```

Raw measurement records are checked in under
`docs/refactor/evidence/camera/`:
`ats-window.json` (the game), `animated-window.json`, `display.json`.
