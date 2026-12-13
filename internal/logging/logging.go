// The default level is warn so CI runs stay quiet; --debug raises it to
// debug. Output goes to stderr so it never corrupts piped stdout.
package logging

import (
	"context"
	"io"
	"log/slog"
)

type Level = slog.Level

const (
	LevelDebug = slog.LevelDebug
	LevelInfo  = slog.LevelInfo
	LevelWarn  = slog.LevelWarn
	LevelError = slog.LevelError
)

type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)

	With(args ...any) Logger
}

type logger struct {
	*slog.Logger
}

var _ Logger = (*logger)(nil)

type ctxKey int

const loggerCtxKey ctxKey = iota

func New(w io.Writer, level Level) Logger {
	if w == nil {
		w = discard{}
	}
	opts := &slog.HandlerOptions{Level: level}
	h := slog.NewJSONHandler(w, opts)
	return &logger{slog.New(h)}
}

func NewText(w io.Writer, level Level) Logger {
	if w == nil {
		w = discard{}
	}
	opts := &slog.HandlerOptions{Level: level}
	h := slog.NewTextHandler(w, opts)
	return &logger{slog.New(h)}
}

func (l *logger) Debug(msg string, args ...any) {
	l.Logger.Debug(msg, args...)
}

func (l *logger) Info(msg string, args ...any) {
	l.Logger.Info(msg, args...)
}

func (l *logger) Warn(msg string, args ...any) {
	l.Logger.Warn(msg, args...)
}

func (l *logger) Error(msg string, args ...any) {
	l.Logger.Error(msg, args...)
}

func (l *logger) With(args ...any) Logger {
	return &logger{l.Logger.With(args...)}
}

func FromContext(ctx context.Context) Logger {
	if l, ok := ctx.Value(loggerCtxKey).(Logger); ok {
		return l
	}
	return Noop
}

func WithContext(ctx context.Context, l Logger) context.Context {
	return context.WithValue(ctx, loggerCtxKey, l)
}

var Noop Logger = noopLogger{}

type noopLogger struct{}

func (noopLogger) Debug(string, ...any) {}
func (noopLogger) Info(string, ...any)  {}
func (noopLogger) Warn(string, ...any)  {}
func (noopLogger) Error(string, ...any) {}
func (noopLogger) With(...any) Logger   { return Noop }

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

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

func Op(op string) any { return slog.String(AttrOp, op) }

func Resource(id string) any { return slog.String(AttrResource, id) }

func Harness(name string) any { return slog.String(AttrHarness, name) }

func Path(p string) any { return slog.String(AttrPath, p) }

func Attr(key string, value any) any { return slog.Any(key, value) }
