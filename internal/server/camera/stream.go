package camera

import (
	"net/http"
	"strconv"
	"time"

	"ats-co-driver/internal/capture"
)

// streamBoundary is the MJPEG multipart boundary.
const streamBoundary = "camera"

// handleStream serves multipart/x-mixed-replace MJPEG frames.
//
// Protocol: each part is "--camera\r\nContent-Type: image/jpeg\r\n
// Content-Length: N\r\nX-Camera-Seq: S\r\n\r\n<JPEG>\r\n". Frames are
// forwarded as they are captured (~30 fps at the default settings); a slow
// client simply drops older frames (the manager subscription buffers 2).
// When no frame arrives before FrameTimeout the stream ends so the client can
// reconnect instead of hanging forever.
func (h *Handler) handleStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed", nil)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "stream-unsupported", nil)
		return
	}
	sub := h.manager.Subscribe(2)
	defer sub.Close()

	w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary="+streamBoundary)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	var deadline <-chan time.Time
	timer := time.NewTimer(h.frameMax)
	defer timer.Stop()
	deadline = timer.C

	var lifetime <-chan time.Time
	if h.timeout > 0 {
		lt := time.NewTimer(h.timeout)
		defer lt.Stop()
		lifetime = lt.C
	}
	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-lifetime:
			return
		case <-deadline:
			return
		case frame, open := <-sub.C():
			if !open {
				return
			}
			// Go 1.23+ timer channels are synchronous, so Stop+Reset needs no
			// drain: either the timer fired (and the deadline case is taken
			// next iteration) or it is stopped and re-armed here.
			timer.Stop()
			timer.Reset(h.frameMax)
			deadline = timer.C
			if err := writeFrame(w, frame); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// writeFrame writes one multipart part.
func writeFrame(w http.ResponseWriter, frame capture.Frame) error {
	buf := make([]byte, 0, len(frame.JPEG)+96)
	buf = append(buf, "--"+streamBoundary+"\r\n"...)
	buf = append(buf, "Content-Type: image/jpeg\r\n"...)
	buf = append(buf, "Content-Length: "...)
	buf = strconv.AppendInt(buf, int64(len(frame.JPEG)), 10)
	buf = append(buf, "\r\n"...)
	buf = append(buf, "X-Camera-Seq: "...)
	buf = strconv.AppendUint(buf, frame.Seq, 10)
	buf = append(buf, "\r\n\r\n"...)
	buf = append(buf, frame.JPEG...)
	buf = append(buf, "\r\n"...)
	_, err := w.Write(buf)
	return err
}
