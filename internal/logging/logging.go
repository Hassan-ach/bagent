// Package logging provides structured logging for bagent.
//
// It wraps log/slog with a small interface so the rest of the codebase can
// log without importing slog directly, and so tests can substitute a fake.
// The default level is warn so CI runs stay quiet; --debug raises it to
// debug. Output goes to stderr so it never corrupts piped stdout.
package logging

import (
	"context"
	"io"
	"log/slog"
)

// Level mirrors slog.Level for configuration purposes.
type Level = slog.Level

const (
	LevelDebug = slog.LevelDebug
	LevelInfo  = slog.LevelInfo
	LevelWarn  = slog.LevelWarn
	LevelError = slog.LevelError
)

// Logger is the bagent logging interface.
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	// With returns a logger with the given attributes permanently attached.
	With(args ...any) Logger
}

type logger struct {
	*slog.Logger
}

// Compile-time interface check.
var _ Logger = (*logger)(nil)

// ctxKey is the type for context keys stored in logger context values.
type ctxKey int

const loggerCtxKey ctxKey = iota

// New creates a Logger that writes to w at the given level.
// A nil w defaults to os.Stderr.
func New(w io.Writer, level Level) Logger {
	if w == nil {
		w = discard{}
	}
	opts := &slog.HandlerOptions{Level: level}
	h := slog.NewJSONHandler(w, opts)
	return &logger{slog.New(h)}
}

// NewText creates a Logger that writes human-readable text to w at level.
func NewText(w io.Writer, level Level) Logger {
	if w == nil {
		w = discard{}
	}
	opts := &slog.HandlerOptions{Level: level}
	h := slog.NewTextHandler(w, opts)
	return &logger{slog.New(h)}
}

// Debug logs a debug message.
func (l *logger) Debug(msg string, args ...any) {
	l.Logger.Debug(msg, args...)
}

// Info logs an info message.
func (l *logger) Info(msg string, args ...any) {
	l.Logger.Info(msg, args...)
}

// Warn logs a warning message.
func (l *logger) Warn(msg string, args ...any) {
	l.Logger.Warn(msg, args...)
}

// Error logs an error message.
func (l *logger) Error(msg string, args ...any) {
	l.Logger.Error(msg, args...)
}

// With returns a logger with the given attributes permanently attached.
func (l *logger) With(args ...any) Logger {
	return &logger{l.Logger.With(args...)}
}

// FromContext returns the Logger stored in ctx, or a no-op logger if none.
func FromContext(ctx context.Context) Logger {
	if l, ok := ctx.Value(loggerCtxKey).(Logger); ok {
		return l
	}
	return Noop
}

// WithContext returns ctx with l attached.
func WithContext(ctx context.Context, l Logger) context.Context {
	return context.WithValue(ctx, loggerCtxKey, l)
}

// Noop is a Logger that discards all output.
var Noop Logger = noopLogger{}

type noopLogger struct{}

func (noopLogger) Debug(string, ...any)               {}
func (noopLogger) Info(string, ...any)                {}
func (noopLogger) Warn(string, ...any)                {}
func (noopLogger) Error(string, ...any)               {}
func (noopLogger) With(...any) Logger                 { return Noop }

// discard is an io.Writer that discards all writes.
type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

// Common log attribute keys for consistent structured output.
const (
	AttrOp       = "op"
	AttrResource = "resource"
	AttrHarness  = "harness"
	AttrPath     = "path"
	AttrCatalog  = "catalog"
	AttrVersion  = "version"
	AttrCount    = "count"
	AttrDuration = "duration_ms"
	AttrErr      = "err"
)

// Op returns an attribute naming the current operation.
func Op(op string) any { return slog.String(AttrOp, op) }

// Resource returns an attribute naming a resource id.
func Resource(id string) any { return slog.String(AttrResource, id) }

// Harness returns an attribute naming a harness.
func Harness(name string) any { return slog.String(AttrHarness, name) }

// Path returns an attribute naming a file path.
func Path(p string) any { return slog.String(AttrPath, p) }

// Attr returns a generic log attribute with the given key and value.
func Attr(key string, value any) any { return slog.Any(key, value) }
