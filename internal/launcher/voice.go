package launcher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// Voice asset coordinates (REQ-LAUNCH-VOICE).
const (
	VoiceName    = "en_US-amy-medium"
	VoiceBaseURL = "https://huggingface.co/rhasspy/piper-voices/resolve/main/en/en_US/amy/medium/"
)

// voiceBaseURL is a test seam; production uses VoiceBaseURL.
var voiceBaseURL = VoiceBaseURL

// Downloader downloads files atomically through a .part file.
type Downloader struct {
	Client     *http.Client
	OnProgress func(fraction float64)
}

// downloadCreatePart is a test seam for part-file write/close errors.
var downloadCreatePart = func(path string) (io.WriteCloser, error) { return os.Create(path) }

// Download fetches url into to (REQ-LAUNCH-VOICE-003).
func (d Downloader) Download(ctx context.Context, url, to string) error {
	client := d.Client
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 || res.Body == nil {
		return fmt.Errorf("download failed: HTTP %d", res.StatusCode)
	}
	total := res.ContentLength
	part := to + ".part"
	out, err := downloadCreatePart(part)
	if err != nil {
		return err
	}
	failed := false
	var got int64
	buf := make([]byte, 32*1024)
	for {
		n, rerr := res.Body.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				failed = true
				err = werr
				break
			}
			got += int64(n)
			if total > 0 && d.OnProgress != nil {
				d.OnProgress(float64(got) / float64(total))
			}
		}
		if rerr != nil {
			if !errors.Is(rerr, io.EOF) {
				failed = true
				err = rerr
			}
			break
		}
	}
	if cerr := out.Close(); cerr != nil && !failed {
		failed = true
		err = cerr
	}
	if failed {
		_ = os.Remove(part)
		return err
	}
	if err := os.Rename(part, to); err != nil {
		_ = os.Remove(part)
		return err
	}
	return nil
}

// EnsureVoice downloads the model+config when missing and returns step state/detail.
func EnsureVoice(ctx context.Context, voiceDir string, dl Downloader) (string, string) {
	onnx := filepath.Join(voiceDir, VoiceName+".onnx")
	jsonPath := onnx + ".json"
	if fileExists(onnx) && fileExists(jsonPath) {
		return "ok", "Amy is ready"
	}
	if err := os.MkdirAll(voiceDir, 0o755); err != nil {
		return "warn", fallbackMessage(err)
	}
	if err := dl.Download(ctx, voiceBaseURL+VoiceName+".onnx.json", jsonPath); err != nil {
		return "warn", fallbackMessage(err)
	}
	if err := dl.Download(ctx, voiceBaseURL+VoiceName+".onnx", onnx); err != nil {
		return "warn", fallbackMessage(err)
	}
	return "ok", "Amy is ready"
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func fallbackMessage(err error) string {
	return "Couldn't download (" + err.Error() + "), the system voice is used for now"
}
