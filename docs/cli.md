# CLI & user experience

The CLI is built with **Cobra** (`internal/cli`). Command handlers stay thin: load `*app.App` from context, call domain services, format output.

## Global flags

| Flag | Default | Purpose |
|------|---------|---------|
| `--dir` | `.` | Project root |
| `--catalog` | resolved | Catalog directory |
| `--config` | user config path | `config.yaml` location |
| `--profiles-dir` | `<catalog>/profiles` | Profile YAML directory |
| `--json` | off | Machine-readable output where supported |

Catalog resolution order is documented in the root README.

## Command overview

```mermaid
mindmap
  root((bagent))
    init
    browse
    search
    add
    remove
    list
    update
    sync
    doctor
    profile
    import
    fetch
    export
    seed
    validate
    config
```

### Mutating commands (preview by default)

`init`, `add`, `remove`, `update`, `sync`:

1. Build or load `ProjectConfig`
2. `resolver.Resolve` or lifecycle plan
3. `installer.Preview`
4. Unless `--yes`: TUI or prompt — write / preview / cancel
5. `installer.Apply`

### Read-only

`list`, `doctor`, `browse` (without install pick), `validate`, `config show`, `profile show`.

## Interactive TUI

`internal/tui` provides terminal UI when stdin/stdout are a TTY:

| UI | Used in |
|----|---------|
| Multi-select checklist | `init` facets, baseline |
| Single select | Final write/preview/cancel |
| Live search list | `search`, `browse --search`, `add`, `list --search` |

Controls: ↑/↓ move, space toggle, type filter, enter confirm, esc cancel.

Fallback when `--no-tui` or non-TTY: numbered prompts via `internal/setup` (`PromptMulti`, baseline search/toggle).

## `init` flow

```mermaid
flowchart TD
  START[init] --> TTY{TTY?}
  TTY -->|yes, not --no-tui| TUI[TUI selectors]
  TTY -->|no| FLAGS[flags / prompts]
  TUI --> SEL[setup.Selection]
  FLAGS --> SEL
  SEL --> EXP[expand facets + baseline]
  EXP --> RES[resolver.Resolve]
  RES --> CONF[confirm apply]
  CONF --> APPLY[installer.Apply]
```

Notable flags:

| Flag | Effect |
|------|--------|
| `--language` / `--strategy` | Repeatable facet selection |
| `--profile` | Load profile resource IDs |
| `--resource` | Explicit ID |
| `--exclude` | Remove ID from expanded set |
| `--harness` | Repeatable harness names |
| `--no-baseline` | Skip baseline.yaml |
| `--no-agents-md` | Skip agentsmd harness |
| `--yes` | Skip final confirmation |
| `--interactive` | Force prompts with piped stdin |

## `config` subcommands

Independent of catalog resolution (`isConfigCommand` skips `PersistentPreRunE` app wiring):

- `config show` — effective path and catalog source
- `config set-catalog <path>` — persist local catalog default
- `config set-agents-only <true|false>` — render only `.agents/` + `AGENTS.md` on project installs

Environment: `BAGENT_CONFIG`, `BAGENT_CATALOG`.

## `fetch` (remote resources)

`bagent fetch <url>` clones a repository into a temporary directory, scans it, and lets you pick what to import.

Supported links: GitHub/GitLab repository, tree and blob URLs, `git@host:owner/repo.git`, `ssh://`, and `file://` for local testing.

Flow:

1. Shallow clone (`--ref` pins a branch, tag or commit). Clones are cached under `<tmp>/bagent/repos` (cleared on reboot) and reused on later runs; `--refresh` re-fetches.
2. Scan for `manifest.yaml` resources plus conventional `skills/`, `agents/`, `commands/`, `rules/`, `hooks/`, `plugins/`, `mcp-configs/`, `workflows/` and `scripts/` trees (also under `.claude/`, `.cursor/`, `.opencode/`, and the other harness config directories).
3. Checkbox selector: choose what to import.
4. Destination selector: Project, Catalog, Preview only, or Cancel.

Project destination installs the chosen resources directly into `.agents/` (and the configured harness outputs, regenerating `AGENTS.md`); it never creates a project catalog and requires an initialized workspace (`.agents/config.yaml`). Set `bagent config set-agents-only true` to render only `.agents/` + `AGENTS.md` and skip harness projections. Catalog destination adds them to the shared catalog after you pick an existing category or create a new one.

Flags: `--ref`, `--refresh`, `--to catalog|project` (non-interactive default), `--category` (non-interactive catalog category, default `general`), `--yes` (apply without prompting, selects everything), `--no-tui` (numbered prompts). `--json` lists findings without applying unless `--yes` is passed.

## JSON output

`--json` on supported commands emits structured maps (doctor issues, config show, list rows, etc.) for scripting.

## Binaries

`cmd/bagent` and `cmd/bgt` are identical except name; both call `cli.Run` with `bootstrap.Adapters()`.

## Related reading

- [Catalog](catalog.md)
- [Installation pipeline](installation.md)
- [Lifecycle](lifecycle.md)