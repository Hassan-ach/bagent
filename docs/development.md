# Development

Guide for building, testing, and extending bagent locally.

## Prerequisites

- Go **1.23+**
- Make (optional convenience)

## Build

```bash
make build    # bin/bagent, and bin/bgt as a link to it
```

The build drops debug data and inlining (`-s -w`, `-gcflags all=-l`, no cgo), like the
releases. For a debugger, use `make build LDFLAGS= GCFLAGS="all=-N -l"`.

Direct:

```bash
go build -o bin/bagent ./cmd/bagent
go build -o bin/bgt ./cmd/bgt
```

`make alias-check` verifies both names report the same `--version`.

## Install

```bash
make install        # installs bagent and bgt to $(HOME)/.local/bin
make uninstall      # removes them from $(HOME)/.local/bin
```

Override the destination:

```bash
make install INSTALL_DIR=/usr/local/bin
# or
INSTALL_DIR=/usr/local/bin ./scripts/install.sh
```

## Test matrix

| Target | Command | Notes |
|--------|---------|-------|
| Unit + integration | `make test` | `go test -race ./...` |
| Coverage gate | `make cover` | Fails below **80%** total |
| Lint | `make lint` | gofmt, go vet, retired CLI name guard |
| E2E | `make e2e` | Builds binaries, runs `tests/e2e` against seeded catalog |

```mermaid
flowchart LR
  PR[Change] --> L[make lint]
  L --> T[make test]
  T --> C[make cover]
  C --> E[make e2e]
```

## Project layout (source)

```text
cmd/bagent/          main
cmd/bgt/             alias main
internal/            libraries (see architecture.md)
catalog/             large seeded resource tree
schemas/             JSON Schema
tests/e2e/           CLI black-box tests
install.sh           release installer for Linux and macOS
install.ps1          release installer for Windows
scripts/install.sh   build and install from a checkout
website/             presentation site, a separate package (see website/README.md)
```

Profiles live in `catalog/profiles/` by default; `--profiles-dir` points at another directory.

## Releases and the installer

Pushing a `v*` tag builds the binaries, a `bagent_<version>_catalog.tar.gz` archive and
`checksums.txt`. `install.sh` reads `checksums.txt` to find the version and refuses any
archive that does not match. Releases without a catalog archive (0.1.0) fall back to the
tagged sources, which have no checksum.

On update, files shipped by the previous release (listed in `catalog.files`) are replaced
and everything else in the catalog is kept. The old catalog stays in `catalog.previous`.
`tests/e2e/shell/test_install.sh` covers this offline with a fake release.

Both scripts ask about the catalog and the `bagent-cli` skill only when neither an option
nor an earlier install settles it. The checksum of the installed skill is kept in
`skill.sha256`, so an update replaces it only if the user did not edit it. The tests answer
the questions through `BAGENT_TTY` (a file) and `BAGENT_ANSWERS` (Windows).

`install.ps1` does the same on Windows. Keep it ASCII and compatible with PowerShell 5.1.
`tests/e2e/windows/test_install.ps1` runs in CI on both PowerShell 5.1 and 7.

## Website

`website/` is separate from the Go code. `.github/workflows/pages.yml` checks it on pull
requests and publishes it from `main` once GitHub Pages is on; see
[website/README.md](../website/README.md#publish-on-github-pages).

## Working on the catalog

- Edit or add `manifest.yaml` + files under `catalog/`
- Run `bagent validate` on the tree
- Prefer small focused resources; declare `dependencies` explicitly
- For bulk imports from an existing agent config, use `bagent seed` (see [Catalog](catalog.md))

## Working on adapters

See [Harness adapters](adapters.md). After code changes:

1. Add or extend e2e test in `tests/e2e`
2. Run `make e2e` with harness flag coverage if possible

## Working on CLI

Commands split across `internal/cli/` by area: `root.go`, `cmd_init.go`, `cmd_catalog.go`, `cmd_installed.go`, `cmd_lifecycle.go`, `cmd_fetch.go` (+ `cmd_fetch_output.go`, `cmd_fetch_ui.go`), `cmd_import.go`, `cmd_profile.go`, `cmd_seed.go`, `cmd_validate.go`, `cmd_doctor.go`, `cmd_config.go`, `apply.go`, `picker.go`, `dashboard.go`. Shared install confirmation lives in `apply.go` (`confirmApply`, `normalizeProjectConfig`); the `cmd_fetch*.go` files wire flags and presentation around `fetch.RunCLI`, plus the project-catalog install and category selection.

Shared parsing rules live in `internal/meta` (frontmatter, ID normalization) and shared tree-walking rules in `internal/discovery` (skipped directories, harness config roots, conventional layouts).

## Debugging tips

- `bagent init --yes` with a temp `--dir` for quick iteration
- `bagent doctor --json` after manual file edits
- Resolver cycles: error includes offending ID
- Use `BAGENT_CONFIG` pointing at a test config file in `/tmp`

## Commit conventions

Follow existing history: short imperative subject (`docs:`, `refactor(cli):`, `chore:`). No special tooling required.

## Release

Versions are annotated tags on `main` (`vMAJOR.MINOR.PATCH`). `internal/cli.Version`
holds the development default; release builds inject the tag through
`-ldflags "-X github.com/Hassan-ach/bagent/internal/cli.Version=<version>"`.

1. Update `CHANGELOG.md` and merge the release prep to `main`.
2. Tag and push:

   ```bash
   git tag -a v0.1.0 -m "bagent v0.1.0"
   git push origin v0.1.0
   ```

3. `.github/workflows/release.yml` builds one archive per system for Linux, macOS
   and Windows (`bgt` is a link inside, a copy on Windows), publishes `checksums.txt`, and creates the GitHub release
   with generated notes.


## Related reading

- [Architecture overview](architecture.md)
- [Installation pipeline](installation.md)