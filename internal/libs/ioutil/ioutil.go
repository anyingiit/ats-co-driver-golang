// Package ioutil implements the low-level file-source and logging contracts
// (REQ-LIB-036..045, 073).
package ioutil

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"time"
)

// FileSource is a read-only source of named text files (dir or zip).
type FileSource interface {
	Has(name string) bool
	ReadUTF8(name string) (string, error)
	Describe() string
}

type dirSource struct{ dir string }

func FromDir(dir string) FileSource { return &dirSource{dir: dir} }

func (s *dirSource) Has(name string) bool {
	_, err := os.Stat(filepath.Join(s.dir, filepath.FromSlash(name)))
	return err == nil
}

func (s *dirSource) ReadUTF8(name string) (string, error) {
	b, err := os.ReadFile(filepath.Join(s.dir, filepath.FromSlash(name)))
	if err != nil {
		return "", fmt.Errorf("read %s: %w", name, err)
	}
	return string(b), nil
}

func (s *dirSource) Describe() string { return s.dir }

type zipSource struct {
	zipPath string
	entries map[string]*zip.File
}

func FromZip(zipPath string) (FileSource, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	s := &zipSource{zipPath: zipPath, entries: map[string]*zip.File{}}
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		s.entries[path.Base(path.Clean(f.Name))] = f
	}
	return s, nil
}

func (s *zipSource) Has(name string) bool { _, ok := s.entries[name]; return ok }

func (s *zipSource) ReadUTF8(name string) (string, error) {
	f, ok := s.entries[name]
	if !ok {
		return "", fmt.Errorf("zip %s has no entry named %s", s.zipPath, name)
	}
	rc, err := f.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *zipSource) Describe() string { return s.zipPath }

// WriterSource is a file source backed by an in-memory name -> body map (tests).
type WriterSource map[string]string

func (w WriterSource) Has(name string) bool { _, ok := w[name]; return ok }
func (w WriterSource) ReadUTF8(name string) (string, error) {
	s, ok := w[name]
	if !ok {
		return "", fmt.Errorf("writer source has no entry %s", name)
	}
	return s, nil
}
func (w WriterSource) Describe() string { return "writer-source" }

// LogLevel mirrors P1 consola numeric levels.
type LogLevel int

const (
	LevelError LogLevel = 0
	LevelWarn  LogLevel = 1
	LevelInfo  LogLevel = 3
	LevelDebug LogLevel = 4
)

// Logger is the minimal logging surface used by libs (REQ-LIB-036..040).
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	Log(args ...any)
}

// LineLogger writes timestamped lines to an io.Writer (stdout by default).
type LineLogger struct {
	Out   io.Writer
	Level LogLevel
	Now   func() time.Time
}

func NewLineLogger(out io.Writer) *LineLogger {
	return &LineLogger{Out: out, Level: LevelInfo, Now: time.Now}
}

func (l *LineLogger) Debug(msg string, args ...any) { l.log(LevelDebug, "debug", msg, args...) }
func (l *LineLogger) Info(msg string, args ...any)  { l.log(LevelInfo, "info", msg, args...) }
func (l *LineLogger) Warn(msg string, args ...any)  { l.log(LevelWarn, "warn", msg, args...) }
func (l *LineLogger) Error(msg string, args ...any) { l.log(LevelError, "error", msg, args...) }
func (l *LineLogger) Log(args ...any)               { fmt.Fprintln(l.Out, args...) }

func (l *LineLogger) log(level LogLevel, prefix, msg string, args ...any) {
	if level > l.Level {
		return
	}
	ts := l.Now().Format("15:04:05")
	fmt.Fprintf(l.Out, "[%s] %s %s%s\n", ts, prefix, msg, formatArgs(args))
}

func formatArgs(args []any) string {
	if len(args) == 0 {
		return ""
	}
	out := ""
	for _, a := range args {
		if u, ok := a.(uint64); ok {
			out += fmt.Sprintf(" 0x%x", u)
			continue
		}
		out += fmt.Sprintf(" %v", a)
	}
	return out
}
