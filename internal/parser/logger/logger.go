package logger

import "fmt"

// Level follows the parser's consola-compatible ordering.
type Level int

const (
	Debug Level = iota
	Info
	Warn
	Error
)

// Logger is the injection point for parser logging (REQ-PARSER-LOG-001).
type Logger struct {
	Level Level
	Lines []string
}

// New returns a logger at the requested minimum level.
func New(level Level) *Logger { return &Logger{Level: level} }

// Log records a message when its level is enabled.
func (l *Logger) Log(level Level, format string, args ...any) {
	if level < l.Level {
		return
	}
	l.Lines = append(l.Lines, fmt.Sprintf(format, args...))
}
