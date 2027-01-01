# CLI & user experience

The CLI is built with **Cobra** (`internal/cli`). Command handlers stay thin: load `*app.App` from context, call domain services, format output.

## Global flags

| Flag | Default | Purpose |
|------|---------|---------|
| `--dir` | `.` | Project root |
| `--catalog` | resolved, see below | Catalog directory |
| `--config` | user config path | `config.yaml` location |
| `--profiles-dir` | `<catalog>/profiles` | Profile YAML directory |
| `--json` | off | Machine-readable output where supported |
| `--debug` | off | Structured debug logs on stderr |

The catalog is the first of these that applies:

1. `--catalog`
2. `BAGENT_CATALOG`, then the catalog in the user config (`config set-catalog`)
3. `<dir>/catalog`, if the folder exists
4. the shared catalog, `$XDG_DATA_HOME/bagent/catalog` or `~/.local/share/bagent/catalog`
   (`%LOCALAPPDATA%\bagent\catalog` on Windows), where the install scripts put it

`fetch`, `import` and `seed` create the shared catalog if nothing else applies.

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
    skill
```

### Mutating commands (preview by default)

`init`, `add`, `remove`, `update`, `sync`:

1. Build or load `ProjectConfig`
2. `resolver.Resolve` or lifecycle plan
3. `installer.Preview`
4. Unless `--yes`: TUI or prompt — write / preview / cancel
5. `installer.Apply`

`update`, `sync`, and `add`/`remove` with explicit IDs reuse the plan preview but
not the TUI three-way prompt: their final confirmation is `--yes`, or the
non-interactive `Preview only. Re-run with --yes to apply.` message. The TUI
prompt appears after a picker selection.

### Read-only

`list` (without the `--search` picker), `doctor`, `browse` (without install pick), `validate`, `config show`, `profile show`.

## Dashboard

`bagent` without a command opens a full-screen dashboard when stdin and stdout are
terminals. Pipes, `TERM=dumb`, `--json` and `--no-tui` print the help, and the help
never needs a catalog. The user guide (screens, keys, legend) is in the
[root README](../README.md#the-dashboard).

![Catalog screen: search results on the left, the selected resource and its destination in each harness on the right](images/dashboard-catalog.svg)

```mermaid
flowchart LR
  APP[app.App] -->|dashboardData| DATA[tui.Data]
  DATA --> D[tui.Dashboard]
  KEY[key] -->|HandleKey| D
  D -->|View| FRAME[frame]
  D -->|Result| APPLY[applyDashboard]
  APPLY --> INS[installer.Apply]
```

- `tui.Dashboard` is pure state: keys in, frames out. It has no filesystem access
  and never writes; it returns a `Result`.
- `internal/cli/dashboard.go` fills `tui.Data` and applies the result after the
  terminal is restored, through the same code as `add` and `sync`, then offers to
  reopen the dashboard with fresh data.
- Support levels come from each adapter's `Layout()`, so a new adapter appears in
  the dashboard without extra work. Per-resource `compatibility` declarations are
  not shown.
- Colours are xterm-256 indexes. `NO_COLOR` switches to ASCII glyphs.
- Compose, Catalog and Plan stay closed until a harness is chosen (`needsHarness`).
- `internal/tui/motion.go` animates finished frames, so rendering and key handling
  know nothing about it. A key always takes effect at once. `NO_COLOR` and
  `BAGENT_NO_MOTION` turn it off.

## Interactive pickers

`internal/tui` also provides the pickers used by individual commands when stdin/stdout are a TTY:

| UI | Used in |
|----|---------|
| Multi-select checklist | `init` facets, baseline and harness picker; `fetch` type/finding/category pickers; `profile` picker |
| Single select | Final write/preview/cancel; `fetch` destination and ambiguous-type picker; `remove` confirmation; `profile` action menu |
| Live search list | `search`, `browse --search`, `add`, `remove`, `list --search` |

Controls: ↑/↓ move, space toggle (multi-select only), type filter, enter confirm, esc cancel; page up/down, home/end and backspace navigate the filter, and ctrl-c aborts. In `init` and `fetch`, ← returns to the previous step with its choices kept and → goes on to the next one; → never writes files.

Fallback: numbered prompts via `internal/setup.Prompt` only run with `--interactive`. With `--no-tui` or a non-TTY, commands either use flags or print a table (`init` errors when nothing is selected).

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
| `--full` | Also include the selected profiles' `full_resources` extras (requires `--profile`) |
| `--resource` | Explicit ID |
| `--exclude` | Remove ID from expanded set |
| `--harness` | Repeatable harness names; re-running `init` merges them with the configured list (unknown names are rejected) |
| `--no-baseline` | Skip baseline.yaml |
| `--facets` | Override `<catalog>/facets.yaml` |
| `--baseline` | Override `<catalog>/baseline.yaml` |
| `--no-agents-md` | Drop every instructions entrypoint (`AGENTS.md`, `CLAUDE.md`, …) from the selected harnesses |
| `--no-detect` | Skip project detection recommendations |
| `--yes` | Skip final confirmation |
| `--interactive` | Force prompts with piped stdin |

## `config` subcommands

Independent of catalog resolution (`isConfigCommand` skips `PersistentPreRunE` app wiring):

- `config show` — effective path, catalog source, and `install.agents_only`; honors `--json`
- `config set-catalog <source>` — persist the default catalog source:
  - `/path/to/catalog` (or `~/catalog`) — local directory (must already exist); relative paths are stored absolute, `~` paths keep `~`
  - `github:owner/repo[@ref]` — GitHub coordinates
  - `git:https://host/repo.git[@ref]` — generic git URL
- `config set-agents-only <true|false>` — project installs render only `.agents/` + `AGENTS.md`

Only `local` catalog sources are resolved today. `github:` and `git:` sources are
validated and stored, but commands fail with a "not supported yet" error until a
remote resolver lands; the CLI prints that note when saving them.

`install.agents_only` applies to every project apply (`init`, `add`, `remove`,
`update`, `sync`, and `fetch --to project`): the canonical `.agents/` tree plus
`AGENTS.md` are written, and harness projections (`.opencode/`, `.claude/`, …)
are skipped.

Environment: `BAGENT_CONFIG`, `BAGENT_CATALOG`.

## `skill install`

Copies catalog skills into the global agent skills directory, `~/.agents/skills`
by default (the OpenCode-compatible location), so every project can load them
without a project install:

```bash
bagent skill install                    # installs bagent-cli
bagent skill install stacked-delivery    # any catalog skill ID
bagent skill install --dest /opt/skills --force
```

The destination is `<dest>/<id>/` with the skill's declared files kept in their
relative layout (`SKILL.md`, `references/`, `assets/`, …). Existing files with
different content are refused unless `--force` is passed; identical files are
left untouched, so re-running is idempotent. `--json` reports `id`, `dest`,
`files`, and `changed` per skill. The command reads the same resolved catalog as
every other command, and the global directory is independent of `--dir`.

The install scripts offer to run this for `bagent-cli`. Claude Code reads another folder:
`bagent skill install --dest ~/.claude/skills`.

## `import` and `export`

- `bagent import <path>...` reads third-party Markdown into the catalog.
  `--type skill|agent|command` selects the parser (default `skill`), and
  `--category` sets the target category (default `general`). Each input becomes
  `<catalog>/<category>/<type-plural>/<id>/` with `manifest.yaml` and the
  imported file. Re-importing the same ID at the same category/type path
  replaces the existing resource (stale files from the previous version are
  removed) and says `replaced`; the same ID under another path is an error.
- `bagent export <dest>` copies project state into `<dest>`: `config.yaml`,
  `manifest.json`, and `bagent.lock.json` when present. Missing state files are
  skipped. It requires an initialized workspace (`.agents/config.yaml`).

## `profile`

Profiles are YAML bundles under `<catalog>/profiles` (override with `--profiles-dir`):

- `profile list` — table, or an interactive picker in a TTY (`--search` filters or seeds it, `--no-tui` forces the table)
- `profile show <id>` — name, description, and resource IDs; `--full` lists the `full_resources` extras
- `profile compose <id>...` — resolve `extends` into one deduplicated ID list; `--full` appends each composed profile's `full_resources`

## `fetch` (remote resources)

`bagent fetch <url>` clones a repository into a temporary directory, scans it, and lets you pick what to import.

Supported links: GitHub/GitLab repository, tree and blob URLs, `git@host:owner/repo.git`, `ssh://`, and `file://` for local testing.

Flow:

1. Shallow clone (`--ref` pins a branch, tag or commit). Clones are cached under `<tmp>/bagent/repos` (cleared on reboot) and reused on later runs; `--refresh` re-fetches.
2. Scan for `manifest.yaml` resources plus conventional `skills/`, `agents/`, `commands/`, `rules/`, `hooks/`, `plugins/`, `mcp-configs/`, `workflows/` and `scripts/` trees (also under `.claude/`, `.cursor/`, `.opencode/`, and the other harness config directories).
3. Type narrowing (interactive): every detected type is preselected, so Enter keeps the full scan.
4. Checkbox selector: choose what to import. Ambiguous findings (for example loose `scripts/`) ask for their type first.
5. Destination selector: Project, Catalog, Preview only, or Cancel.

Project destination keeps the chosen resources in the project tree (`.agents/<plural>/<id>/` with `manifest.yaml` and `source.yaml`, layered over the configured catalog for that project only) and installs them into `.agents/` and the configured harness outputs, regenerating `AGENTS.md`. `--type` limits the import to one or more resource types; an ambiguous finding (for example a loose script) asks for its type interactively. It never creates a `<project>/catalog` directory and requires an initialized workspace (`.agents/config.yaml`). Set `bagent config set-agents-only true` to render only `.agents/` + `AGENTS.md` and skip harness projections. Catalog destination adds them to the shared catalog after you pick an existing category or create a new one.

Flags: `--ref`, `--refresh`, `--to catalog|project` (non-interactive default), `--category` (non-interactive catalog category, default `general`), `--type` (repeatable or comma-separated: `skill`, `agent`, `command`, `rule`, `workflow`, `automation`; singular or plural), `--yes` (apply without prompting, selects everything, keeping detected types for ambiguous findings), `--no-tui` (numbered prompts). `--json` lists findings without applying unless `--yes` is passed.

## Search behavior

`browse --search`, `search`, `list --search`, `add`, and the TUI pickers all use
the same token matcher (`internal/search`): every whitespace-separated query
token must occur, case-insensitively, in at least one searchable field. Catalog
search (`FSCatalog.Search`) ranks matches by field weight (exact ID > name >
description > tags > category); browse and list filter without ranking. See
[Catalog](catalog.md#search--browse).

## JSON output

`--json` is a global flag, but only these commands emit JSON today:

| Command | Output |
|---------|--------|
| `config show` | Effective config path, catalog source and resolution, `agents_only` |
| `list` | Installed rows (`id`, `version`, `type`, `category`, `direct`) |
| `browse` | Catalog rows (id, name, version, type, category, description, tags) |
| `search` | Ranked matches with `score`; a filter-only search (`--type`/`--category`/`--tag`) lists matches with score `0` |
| `fetch` | Findings only, unless `--yes` applies them; then the import report |
| `doctor` | Array of issues (`kind`, `id`, `path`, `message`); exit status stays non-zero when issues exist |
| `skill install` | Installed skill rows (`id`, `dest`, `files`, `changed`) |

Other commands ignore `--json` and print their normal text output.

## Binaries

`bgt` is a link to `bagent` (a copy on Windows). `cmd/bagent` and `cmd/bgt` build the same
program through `cli.Main`; error messages use the name it was started with.

## Related reading

- [Catalog](catalog.md)
- [Installation pipeline](installation.md)
- [Lifecycle](lifecycle.md)