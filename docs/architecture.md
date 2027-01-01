# Architecture overview

bagent is a Go CLI built as a **composition root** (`internal/app`) that wires a filesystem catalog, resolver, installer, lifecycle manager, and a registry of harness adapters.

## System context

```mermaid
C4Context
  title bagent in a developer workflow
  Person(dev, Developer)
  System(bagent, bagent CLI)
  System_Ext(harness, Coding agent harness)
  SystemDb(catalog, Catalog directory)
  SystemDb(project, Project .agents + harness files)

  Rel(dev, bagent, init, add, sync)
  Rel(bagent, catalog, reads manifests)
  Rel(bagent, project, writes canonical + rendered)
  Rel(harness, project, reads AGENTS.md, MCP, hooks)
  Rel(dev, harness, codes)
```

## Layered structure

```mermaid
flowchart TB
  subgraph binaries [Binaries]
    B1[cmd/bagent]
    B2[cmd/bgt]
  end

  subgraph cli [CLI]
    Cobra[internal/cli]
    TUI[internal/tui]
    Setup[internal/setup]
  end

  subgraph app [Application]
    App[internal/app.App]
    Reg[Adapter registry]
  end

  subgraph domain [Domain — pure]
    D[internal/domain]
  end

  subgraph infra [Infrastructure]
    Cat[internal/catalog]
    Res[internal/resolver]
    Ins[internal/installer]
    Life[internal/lifecycle]
    Man[internal/manifest]
    Adp[internal/adapters/*]
    Auto[internal/automation]
  end

  B1 --> Cobra
  B2 --> Cobra
  Cobra --> App
  Cobra --> TUI
  Cobra --> Setup
  App --> Reg
  App --> Cat
  App --> Res
  App --> Ins
  App --> Life
  Ins --> Adp
  Ins --> Auto
  Cat --> Man
  Ins --> Man
  Life --> Man
  Res --> D
  Cat --> D
  Ins --> D
  Adp --> D
```

**Rule:** `internal/domain` has no I/O and no imports from adapters or CLI. That keeps install logic testable and adapters swappable.

## Composition root: `app.App`

`app.New(root, catalogDir, adapters...)` constructs:

| Field | Type | Role |
|-------|------|------|
| `Catalog` | `domain.Catalog` | Usually `catalog.FSCatalog` |
| `Resolver` | `domain.Resolver` | Dependency expansion |
| `Installer` | `*installer.Installer` | Writes `.agents/` + rendered files |
| `Lifecycle` | `*lifecycle.Manager` | Update/sync/doctor plans |
| `Registry` | `*adapters.Registry` | Name → `domain.Adapter` (shared with the installer) |
| `Harnesses` | `[]string` | Active harness names for render pass |

`SetHarnesses` propagates to the installer before `Apply`.

## CLI bootstrap

Every command (except `config`) runs `PersistentPreRunE`:

1. Resolve project `--dir` (default `.`).
2. Load user config (`config.LoadPath`).
3. Resolve catalog: flag → env/config → `<dir>/catalog` if it exists → the shared catalog (`config.DefaultCatalogDir`).
4. Layer the project's own catalog (`<dir>/.agents`, where `fetch --to project` keeps manifests beside installed copies) over it when present; a legacy `.agents/fetched` tree is still read.
5. `app.NewWithCatalog(dir, layeredCatalog, adapters...)` (the adapters are injected by the binary, normally `bootstrap.Adapters()`).

Built-in adapters (fixed order in `internal/bootstrap/adapters.go`): `agentsmd`, `opencode`, `claude`, `codex`, `cursor`, `gemini`.

```mermaid
sequenceDiagram
  participant User
  participant CLI as cli
  participant CFG as config
  participant APP as app.App
  participant CAT as catalog.FS

  User->>CLI: bagent add foo
  CLI->>CFG: LoadPath
  CLI->>CAT: NewFS(catalogDir)
  CLI->>APP: NewWithCatalog(root, catalog, adapters)
  CLI->>APP: command RunE
```

## Package reference

| Package | Responsibility |
|---------|----------------|
| `internal/domain` | Resources, manifests, plans, interfaces (`Catalog`, `Resolver`, `Installer`, `Adapter`) |
| `internal/manifest` | Load/save `manifest.yaml`, project config, lockfile, installed index |
| `internal/validation` | Manifest and catalog validation rules |
| `internal/semver` | Version constraints on dependencies |
| `internal/hash` | SHA-256 for managed files |
| `internal/fsx` | Atomic writes, safe remove |
| `internal/catalog` | Walk catalog tree; token-matched search scoring; `Multi` overlays catalogs |
| `internal/catalog/bulk` | `seed`: classify and copy external trees |
| `internal/discovery` | Shared walk rules: skipped dirs, harness roots, conventional trees |
| `internal/meta` | Shared frontmatter parsing and ID/display-name normalization |
| `internal/resolver` | DFS with cycle detection; `CanRemove` dependents |
| `internal/installer` | Plan apply, adapter render pass, lock refresh |
| `internal/lifecycle` | `UpdatePlan`, `SyncPlan`, `Doctor` |
| `internal/automation` | Parse automation resources → `Bundle` → harness files |
| `internal/adapters` | Adapter registry plus per-harness rendering (including shared `agentsmd`) |
| `internal/fetch` | Clone/scan remote repositories, orchestrate fetch, import findings |
| `internal/setup` | Facets, baseline, interactive selection |
| `internal/profile` | Load/compose YAML profiles |
| `internal/tui` | Dashboard and pickers; pure state and rendering, no project I/O |
| `internal/search` | Shared token matching for CLI/TUI |
| `internal/config` | User-level default catalog path and install settings |
| `internal/importer` | `import` command plumbing |
| `internal/detect` | Project detection helpers |
| `tests/e2e` | Black-box CLI tests |

`bagent fetch --to project` imports into the project tree
(`.agents/<plural>/<id>`, carrying `manifest.yaml` and `source.yaml`) and layers it over the resolved catalog with
`catalog.Multi` (project resources win on duplicate IDs). The same layer is
applied on later invocations, so `list`, `sync`, `update` and `doctor` keep
resolving fetched resources instead of treating them as missing. Installed
entries from this path are marked `local` in `.agents/manifest.json`, and
removing one deletes its local manifests.

## Extension points

1. **New harness** — Implement `domain.Adapter` (and optionally `BatchAdapter`), register in `bootstrap.Adapters()`, teach `internal/automation` render if MCP/hooks differ. Add its program to `internal/detect/tools.go` so the dashboard can tell whether it is installed.
2. **New catalog source** — Implement `domain.Catalog` or extend `config` resolution for remote kinds.
3. **New resource type** — Extend `domain.ResourceType`, validation schema, installer paths (`Type.Plural()`), and relevant adapters.

## Related reading

- [Data model](data-model.md)
- [Installation pipeline](installation.md)
- [Development](development.md)