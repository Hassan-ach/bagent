package logging

import (
	"bytes"
	"context"
	"testing"
)

func TestLoggerLevels(t *testing.T) {
	var buf bytes.Buffer
	l := NewText(&buf, LevelDebug)

	l.Debug("debug message", Op("test_op"))
	l.Info("info message")
	l.Warn("warn message")
	l.Error("error message")

	out := buf.String()
	if !contains(out, "debug message") {
		t.Fatalf("expected debug message in output, got: %s", out)
	}
	if !contains(out, "info message") {
		t.Fatalf("expected info message in output, got: %s", out)
	}
	if !contains(out, "warn message") {
		t.Fatalf("expected warn message in output, got: %s", out)
	}
	if !contains(out, "error message") {
		t.Fatalf("expected error message in output, got: %s", out)
	}
	if !contains(out, "test_op") {
		t.Fatalf("expected op attribute in output, got: %s", out)
	}
}

func TestLoggerWarnLevelFiltersDebug(t *testing.T) {
	var buf bytes.Buffer
	l := NewText(&buf, LevelWarn)

	l.Debug("debug message")
	l.Info("info message")
	l.Warn("warn message")
	l.Error("error message")

	out := buf.String()
	if contains(out, "debug message") {
		t.Fatalf("debug should be filtered at warn level, got: %s", out)
	}
	if contains(out, "info message") {
		t.Fatalf("info should be filtered at warn level, got: %s", out)
	}
	if !contains(out, "warn message") {
		t.Fatalf("expected warn message in output, got: %s", out)
	}
	if !contains(out, "error message") {
		t.Fatalf("expected error message in output, got: %s", out)
	}
}

func TestLoggerWith(t *testing.T) {
	var buf bytes.Buffer
	l := NewText(&buf, LevelDebug).With(Op("parent_op"), Resource("res-1"))

	l.Info("child message")

	out := buf.String()
	if !contains(out, "parent_op") {
		t.Fatalf("expected parent op in output, got: %s", out)
	}
	if !contains(out, "res-1") {
		t.Fatalf("expected resource in output, got: %s", out)
	}
	if !contains(out, "child message") {
		t.Fatalf("expected child message in output, got: %s", out)
	}
}

func TestNoopLogger(t *testing.T) {
	// Should not panic or write anything.
	Noop.Debug("debug")
	Noop.Info("info")
	Noop.Warn("warn")
	Noop.Error("error")
	child := Noop.With(Op("test"))
	child.Info("child")
}

func TestFromContext(t *testing.T) {
	ctx := context.Background()
	if l := FromContext(ctx); l != Noop {
		t.Fatalf("expected Noop logger from empty context, got %v", l)
	}

	var buf bytes.Buffer
	l := NewText(&buf, LevelDebug)
	ctx = WithContext(ctx, l)
	if got := FromContext(ctx); got != l {
		t.Fatalf("expected same logger from context")
	}
}

func TestAttr(t *testing.T) {
	attr := Attr("key", "value")
	if attr == nil {
		t.Fatal("Attr should not return nil")
	}
}

func TestNewJSONLogger(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, LevelDebug)
	l.Info("json message", Harness("opencode"), Path("AGENTS.md"))
	out := buf.String()
	if !contains(out, "json message") || !contains(out, `"harness":"opencode"`) || !contains(out, `"path":"AGENTS.md"`) {
		t.Fatalf("unexpected JSON log output: %s", out)
	}
}

func TestNewNilWriterDiscards(t *testing.T) {
	// A nil writer must not panic; output is discarded.
	l := New(nil, LevelDebug)
	l.Info("discarded")
}

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
