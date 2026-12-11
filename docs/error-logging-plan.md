# Error Messaging & Logging Plan

## Current state

| Area | Today | Gap |
|------|-------|-----|
| Logging | None (`log`/`slog` unused) | No structured logs, no levels, no context |
| Error types | 9 sentinel errors in `domain/errors.go` | No error codes, categories, retryability |
| Error messages | `fmt.Errorf` with `%w`, implementation-focused | Not user-friendly, not actionable |
| CLI error output | Cobra prints `err.Error()` to stderr | No consistent format, no JSON error mode, no exit codes |
| Operation tracing | None | Cannot tell what bagent was doing when it failed |

## Goals

1. **Structured logging** via `log/slog` with levels (debug/info/warn/error), configurable output, and operation context.
2. **Structured errors** with codes, categories, user-facing messages, technical details, and retryability.
3. **Actionable error messages** — every error tells the user what happened and what to do.
4. **Consistent CLI error output** — human-readable by default, JSON with `--json`, exit codes by category.
5. **Test coverage** — unit tests for logging, error types, and CLI error output.

## Design

### `internal/logging` package

A thin wrapper around `log/slog`:

```go
type Logger interface {
    Debug(msg string, args ...any)
    Info(msg string, args ...any)
    Warn(msg string, args ...any)
    Error(msg string, args ...any)
    With(args ...any) Logger
}

func New(w io.Writer, level Level) Logger
func FromContext(ctx context.Context) Logger
```

- Default level: `warn` (CI-friendly); `debug` with `--debug` flag
- Output: stderr by default (keeps stdout clean for piped output)
- Context keys: `op` (operation), `resource`, `harness`, `path`

### `internal/domain/errors.go` — structured error types

Add alongside sentinel errors:

```go
type Category string
const (
    CatValidation Category = "validation"
    CatNotFound   Category = "not_found"
    CatConflict   Category = "conflict"
    CatConfig     Category = "config"
    CatIO         Category = "io"
    CatCatalog    Category = "catalog"
    CatAdapter    Category = "adapter"
    CatSystem     Category = "system"
)

type Error struct {
    Code      string      // e.g. "catalog.resource_not_found"
    Category  Category
    Message   string      // user-facing: what happened + what to do
    Detail    string      // technical detail for debug logs
    Err       error       // wrapped cause
    Retryable bool
    Context   map[string]any // resource id, path, harness, etc.
}

func (e *Error) Error() string
func (e *Error) Unwrap() error
func (e *Error) Is(target error) bool
```

Sentinel errors remain for `errors.Is` checks but are produced by structured errors.

### CLI error handling

- All command errors flow through a single `formatError` in `root.go`
- Human format: `bagent: <category>: <message>` (+ detail with `--debug`)
- JSON format: `{"error": {"code": ..., "category": ..., "message": ..., "detail": ...}}`
- Exit codes: 1 generic, 2 usage/validation, 3 not-found, 4 conflict, 5 system
- `--debug` flag on root command enables debug logging

### Operation logging

Log at key boundaries:

| Operation | Level | What to log |
|-----------|-------|-------------|
| CLI start | debug | command, args (redacted), dir |
| Catalog load | info | path, resource count |
| Resolve | debug | ids, dependency count |
| Install/remove | info | action, id, version |
| Adapter render | debug | harness, adapter, resource count |
| Conflict | warn | path, policy, resolution |
| Doctor issues | warn | kind, id, path |
| Command complete | info | duration, success/failure |

## Implementation order (small commits)

1. **Commit 1** — Add `internal/logging` package + wire into `app.App`
2. **Commit 2** — Add structured `domain.Error` type + helpers
3. **Commit 3** — Convert sentinel error producers to structured errors (catalog, installer, lifecycle, config, adapters)
4. **Commit 4** — CLI root error formatting + `--debug` flag + exit codes
5. **Commit 5** — Operation logging in CLI commands (init, add, remove, sync, update, doctor, validate)
6. **Commit 6** — Unit tests for logging, error types, CLI error output

Each commit must keep `go build`, `go vet`, `go test ./...`, and `make e2e` green.

## Acceptance criteria

- `go build ./...` passes
- `go vet ./...` clean
- `go test ./...` passes (80%+ coverage)
- `make e2e` — 152 passed / 0 failed
- Every user-facing error includes what happened and what to do
- `--debug` produces structured debug logs on stderr
- `--json` errors produce parseable JSON
- No `fmt.Errorf` without a category/code in production code paths