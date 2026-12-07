# Code Deletion Log

## [2026-12-07] Refactor Session — dead code cleanup

Tooling: `deadcode -test ./...`, `golangci-lint run --enable=unused ./...`,
`go vet`, `gofmt`, `go test -race ./...`.

### Unused Functions Removed
- `internal/config/config.go` — `Load()`.
  Reason: zero references; callers use `LoadPath(Path())` directly
  (`internal/cli/root.go`, `internal/cli/config_cmd.go`).
- `internal/tui/terminal.go` — `IsTerminal()`.
  Reason: zero references; callers use `golang.org/x/term` directly.

### Unused Types Removed
- `internal/catalog/seed/seed.go` — `sourceFile` struct (companion provenance
  type). Reason: declared but never referenced (flagged by `unused` linter).
  Distinct from `sourceFiles()` in `internal/catalog/bulk/bulk.go`.

### Duplicates Reviewed (not merged)
- `splitFrontmatter` exists in `internal/catalog/seed/seed.go` (2 returns, no
  error) and `internal/importer/importer.go` (3 returns, with error). Different
  signatures/semantics across package boundaries — merging would introduce
  coupling for no behavioral gain. Left as-is.

### Out of Scope (not touched)
- `errcheck` and `staticcheck` findings reported by golangci-lint (unchecked
  `Close`/`Sscanf`/`Fprintf`, De Morgan simplifications, bool comparison) are
  stylistic, not dead code. Excluded to keep this change a pure deletion pass.

### Impact
- Files changed: 3
- Functions removed: 2
- Types removed: 1
- Lines removed: 18
- Dependencies removed: 0 (all direct deps `spf13/cobra`, `golang.org/x/term`,
  `gopkg.in/yaml.v3` are in use)

### Testing
- `go build ./...` — PASS
- `go vet ./...` — PASS
- `gofmt -l .` — clean
- `go test ./...` — all packages pass except `internal/cli`, whose 4
  `TestInit*` tests fail **identically on the pre-change baseline** (environment-
  dependent: seed catalog references `alpha`/home resources absent in this
  sandbox). Verified by stashing changes: failure set and failing packages are
  byte-for-byte identical before and after. No regression introduced.
- `deadcode -test ./...` — clean (no unreachable funcs) after removal.
- `golangci-lint run --enable=unused ./...` — clean after removal.
