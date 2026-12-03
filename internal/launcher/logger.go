package launcher

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Logger writes P1-compatible launcher log lines (REQ-LAUNCH-HOME-002):
// `HH:MM:SS <args joined by spaces>`, duplicated to stdout and to
// <HOME>/logs/launcher.log (truncated once per start).
type Logger struct {
	mu   sync.Mutex
	out  io.Writer
	file *os.File
	now  func() time.Time
}

// NewLogger creates <HOME>, its map/logs/voice subdirectories and truncates
// launcher.log, mirroring the legacy module-load side effects.
func NewLogger(home string, out io.Writer) (*Logger, error) {
	if out == nil {
		out = io.Discard
	}
	for _, dir := range []string{home, filepath.Join(home, "map"), filepath.Join(home, "logs"), filepath.Join(home, "voice")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	f, err := os.OpenFile(filepath.Join(home, "logs", "launcher.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &Logger{out: out, file: f, now: time.Now}, nil
}

// Log writes one line to stdout and launcher.log.
func (l *Logger) Log(args ...any) {
	if l == nil {
		return
	}
	line := l.now().UTC().Format("15:04:05") + " " + joinLogArgs(args)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.out != nil {
		fmt.Fprintln(l.out, line)
	}
	if l.file != nil {
		_, _ = fmt.Fprintln(l.file, line)
	}
}

// Logf is the platform-style `log(msg, args...)` adapter.
func (l *Logger) Logf(msg string, args ...any) {
	if l == nil {
		return
	}
	l.Log(append([]any{msg}, args...)...)
}

// Close closes launcher.log.
func (l *Logger) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}

func joinLogArgs(args []any) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = fmt.Sprint(a)
	}
	return strings.Join(parts, " ")
}
