<p align="center">
  <a href="assets/bagent-intro.mp4"><img src="assets/bagent-intro.webp" alt="Intro to bagent: one catalog of 864 resources, five harnesses, the dashboard and the installer" width="820"></a><br>
  <a href="assets/bagent-intro.mp4">Watch it with sound</a> (42 seconds)
</p>

<p align="center">
  <img src="docs/images/dashboard-home.svg" alt="The bagent dashboard: a white B sends out five mauve beams that spell the name, above the main menu" width="820">
</p>

# bagent

**Universal Agent Toolkit** — define coding-agent capabilities once in a catalog, pick what each project needs, and render them for Claude Code, Cursor, OpenCode, Codex, or Gemini.

| | |
|---|---|
| **CLI** | `bagent` (alias `bgt`) |
| **Language** | Go 1.23+ |
| **Canonical install root** | `<project>/.agents/` |
| **Entrypoint for agents** | `<project>/AGENTS.md` |
| **Full documentation** | [`docs/`](docs/README.md) — architecture, data model, adapters, Mermaid diagrams |

## Install

On Linux and macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/Hassan-ach/bagent/main/install.sh | sh
```

This checks the binary's SHA-256 and installs `bagent` and `bgt` to `~/.local/bin`. In a
terminal it then asks about two optional parts:

- the **resource catalog**, in `~/.local/share/bagent/catalog`. The installer also writes
  the config file that points bagent at it, unless you already chose a catalog.
- the **`bagent-cli` skill**, in `~/.agents/skills/bagent-cli`. It teaches your coding
  agents to use bagent themselves.

It needs no `sudo` and does not edit your shell profile. Run it again to update: resources
and profiles you added to the catalog are kept, and so is a skill you edited.

| Option | Effect |
|---|---|
| `--version 0.1.0` | install a given release instead of the latest |
| `--dir <path>`, `--data-dir <path>` | choose where the binaries and the catalog go |
| `--no-catalog` | do not install the catalog |
| `--skill`, `--no-skill` | install the `bagent-cli` skill, or not, without asking |
| `--yes` | install the catalog and the skill without asking |
| `--uninstall` | remove the binaries, keep the catalog, the skill and your settings |

Without a terminal, for example in CI, the catalog is installed and the skill is not.
Pass options after `sh -s --`, for example `curl -fsSL <url> | sh -s -- --version 0.1.0`.

> Release 0.1.0 has neither the dashboard nor the `bagent-cli` skill. Until the next
> release, build from source to get them.

On Windows, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/Hassan-ach/bagent/main/install.ps1 | iex
```

It asks the same questions and does the same checks, installs to `%LOCALAPPDATA%\Programs\bagent` with the catalog in
`%LOCALAPPDATA%\bagent`, and adds bagent to your user PATH. It needs no administrator
rights. The options are `-Version`, `-Dir`, `-DataDir`, `-NoCatalog`, `-Skill`,
`-NoSkill`, `-Yes`, `-NoPath` and `-Uninstall`:

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/Hassan-ach/bagent/main/install.ps1))) -Version 0.1.0
```

From source:

```bash
git clone https://github.com/Hassan-ach/bagent
cd bagent
make build          # produces bin/bagent and the bgt link
make install        # installs bagent and bgt to ~/.local/bin
# or: ./scripts/install.sh, which also builds from this checkout
```

Optional: put `bin/` on your `PATH`, or call `./bin/bagent` directly.

After a source install, point bagent at your catalog once (stored in user
config; the install scripts do this for you), and install the skill if you want it:

```bash
bagent config set-catalog /path/to/bagent/catalog
bagent skill install
```

From any project directory:

```bash
cd ~/my-project
bagent          # open the dashboard
bagent init     # or go straight to the step-by-step setup
```

## The dashboard

Run `bagent` without a command in a terminal. It shows what each harness will
really receive, before anything is written.

![Harness screen: one card per harness, with what it accepts, degrades or skips](docs/images/dashboard-harness.svg)

![Compose screen: 45 resources projected to five harnesses, with gaps where Codex and Cursor have no form for agents and commands](docs/images/dashboard-compose.svg)

Each cell is one resource. The white lane is the canonical set in `.agents/`; each
coloured lane is a harness.

| Colour | `NO_COLOR` | Meaning |
|---|---|---|
| solid | `#` | rendered natively |
| shaded | `~` | rendered in a degraded form |
| dot | `.` | the harness has no form for this type, so it is skipped |
| highlighted | `@` | the resource under the cursor |

| Screen | What it does |
|---|---|
| **1 Harness** | Choose the harnesses first. The ones installed on your computer are listed; the last row shows the others and how to get them. Nothing is chosen for you, and Compose, Catalog and Plan open once you pick one. |
| **2 Compose** | Choose languages, strategies and the baseline. On first run, detected languages are preselected. |
| **3 Catalog** | Search every resource, see its description and where each harness would put it, and mark it for install. |
| **4 Plan** | Review the resolved changes, dependencies included, then press enter to write them. |
| **5 Doctor** | List managed files that are missing or edited, then run `sync`. |
| **6 Profiles** | Create a profile: choose the profiles it builds on, add resources from the catalog, name it. |

| Key | Action |
|---|---|
| `up`, `down` | move; on Home, point at a screen |
| `left` | go back to the previous step |
| `right` | go on to the next step (Harness, Compose, Plan, and inside Profiles); never writes |
| `enter` | open the selected screen or the next step; write from Plan, Doctor and the last step of Profiles |
| `esc` | same as `left`, but clears the search first in Catalog |
| `tab` | point at another screen from anywhere, then `enter` to open it or `esc` to stay |
| `1` to `6` | point at a screen directly, except where you type text |
| `space` | toggle a choice in Harness and Compose |
| `n`, `p` | next or previous resource in Compose |
| `x`, `u` | drop the highlighted resource, undo |
| `page up`, `page down` | scroll faster |
| `q`, `ctrl-c` | quit without writing (`q` is a search letter in Catalog) |

`tab` and digits only point at a screen; `enter` opens it. After a write or a sync,
the result is shown and `enter` brings you back to the dashboard.

Short transitions show where you are going and what changed. They never delay a key.
Set `BAGENT_NO_MOTION=1` to turn them off; `NO_COLOR` turns them off too.

### Create a profile

![Profiles screen: profiles on the left, the selected profile and its resources on the right](docs/images/dashboard-profiles.svg)

1. Open **6 Profiles**. Choose *New profile*, or open an existing one to use it as the base.
2. Tick the profiles to build on with `space`. This is optional, and you can pick several.
3. Search the catalog and press `enter` on each resource to add. `=` marks what a base
   already brings.
4. Type a name and an optional description, then press `enter` to create it.

The file goes to `<catalog>/profiles/<id>.yaml` (or `--profiles-dir`), not to your
project, and never replaces an existing profile. Bases are stored as `extends`, so
later changes to a base reach your profile too. Install it with
`bagent init --profile <id>`.

In an existing project the dashboard only adds: `[=]` marks what is already
applied. Use `bagent remove` to take resources out. Conflicts follow
`conflict_policy` in `.agents/config.yaml`, exactly as in the other commands.

Pipes, `TERM=dumb`, `--json` and `--no-tui` print the help instead, so scripts are
unaffected. The dashboard needs at least 60 x 18 cells and honours
[`NO_COLOR`](https://no-color.org).

## What you need to know

**Catalog** — A directory tree of reusable resources (skills, agents, commands, rules, workflows, automations). Each resource has a `manifest.yaml` and content files. This repo ships a large seeded `catalog/`.

**Project state** — After `init` (or `add` / `remove` / `sync`), bagent writes:

- **Desired state** — `.agents/config.yaml` (languages, strategies, harnesses, selected resource IDs)
- **Canonical copies** — `.agents/skills/`, `.agents/agents/`, etc. (harness-neutral Markdown and shared files)
- **Lockfile** — `.agents/bagent.lock.json` (exact versions and SHA-256 per managed file)
- **Harness-specific files** — e.g. `.cursor/`, `.opencode/opencode.json`, `.mcp.json`, produced by adapters (one-way render from canonical resources)

**Harness** — The tool your coding agent runs in (`cursor`, `claude`, `opencode`, `codex`, `gemini`). Only **automations** (MCP servers, hooks, plugins) are harness-specific; skills, agents, commands, rules, and workflows are plain Markdown usable anywhere. Details: [`docs/automations.md`](docs/automations.md).

**Baseline & facets** — `catalog/baseline.yaml` lists resources added by facet-based or interactive `init` unless you skip them (`--no-baseline` or uncheck in the UI); an explicit `--resource`/`--profile` selection is installed exactly as given. `catalog/facets.yaml` maps language and strategy names to catalog IDs for the init picker.

## Configuration

**User config** (catalog default):

| Source | Location |
|---|---|
| Env | `BAGENT_CONFIG` → path to YAML |
| Default | `~/.config/bagent/config.yaml` (Linux) |

Commands: `bagent config show`, `bagent config set-catalog <path|github:owner/repo[@ref]|git:url[@ref]>`, `bagent config set-agents-only <true|false>`. Only local paths are resolved today.

**Catalog resolution** (first match wins):

1. `--catalog <dir>`
2. `BAGENT_CATALOG` or user config `catalog.path`
3. `<project>/catalog`, if the folder exists
4. `~/.local/share/bagent/catalog`, the shared catalog the install scripts create

The project tree (`.agents/`, where `fetch --to project` keeps manifests beside installed copies) is layered on top of the resolved catalog, so its resources win on duplicate IDs for `Get`/`List` (`Search` keeps the best-scoring copy). A legacy `.agents/fetched/` catalog is still read.

**Global flags** (most commands): `--dir` (project root, default `.`), `--catalog`, `--config`, `--json`, `--profiles-dir`, `--debug`.

**Preview vs apply** — `init`, `add`, `remove`, `update`, and `sync` show a plan first. Pass `--yes` to write without the final confirmation. `doctor` and `list` (without the `--search` picker) are read-only.

## Quick start: `init`

**Interactive (default in a TTY)** — Choose harnesses, pick languages and strategies, review baseline resources, then preview or write. Up and down move, left and right change step without losing your choices, space toggles, typing filters, Enter confirms, Esc cancels.

**Flags** — Non-interactive examples:

```bash
bagent init --language go --strategy tdd --harness opencode --yes

bagent init --profile go-backend --harness cursor --yes

bagent init --profile pstack --full --harness opencode --yes  # profile plus its extras

bagent init --resource golang-patterns --harness opencode --yes

bagent init --language go --exclude security-review --yes

bagent init --interactive --yes   # numbered prompts instead of the TUI
bagent init --no-agents-md --language go --yes  # drop all instructions entrypoints
bagent init --no-detect --language go --yes     # skip project detection recommendations
```

Each harness writes only its own files: select several harnesses (`--harness claude --harness cursor`) when you want several clients configured, and every adapter owns its directory and config document.

## Day-to-day commands

| Command | What it does |
|---|---|
| `bagent` (no command) | Open the [dashboard](#the-dashboard) |
| `init` | First-time setup: facets + baseline → install |
| `browse` | List catalog by category; live picker in a TTY (`--search`) |
| `search` | Fuzzy find resources; empty query opens live search → install pick |
| `add` / `remove` | Change installed set; picker without ID in a TTY; removal is blocked only when a still-installed resource depends on it (remove dependent and dependency together to drop both) |
| `list` | Installed resources; `--search` can open picker to remove |
| `update` | Apply newer catalog versions to the lockfile |
| `sync` | Reconcile disk with config after clone or manual edits |
| `doctor` | Missing resources, changed managed files, missing adapters |
| `profile list\|show\|compose` | Bundles under `profiles/` (create one from the dashboard); add `--full` on `init`/`compose` for a profile's extras |
| `import` / `export` | Bring in third-party resources or dump project state |
| `fetch` | Clone a repo and pick resources to import into the catalog or project |
| `seed` | Bulk-import external config trees into the catalog (maintainers) |
| `validate` | Check one manifest, or the whole catalog and its profiles |
| `skill install [id...]` | Copy catalog skills into the global `~/.agents/skills` dir (defaults to `bagent-cli`) |

## Output layout (typical project)

```text
AGENTS.md                      # Routing table for agents (from agentsmd adapter)
.agents/
  config.yaml                  # Desired resources, harnesses, facets
  bagent.lock.json             # Pinned versions + hashes
  manifest.json                # Per-resource install metadata (files, checksum, direct/local)
  skills/ ... agents/ ...      # Canonical resource trees
.cursor/  .claude/  .opencode/  ...      # Harness outputs (depend on --harness)
```

## How it works (short)

`init` / `add` / `sync` build an **install plan** (dependencies + versions), optionally preview it, then **apply**: copy canonical files into `.agents/`, run **harness adapters**, refresh the lockfile. Details, layer diagrams, and adapter behavior live in [`docs/`](docs/README.md).

## Safety defaults

- Managed files are tracked in `.agents/manifest.json` and `.agents/bagent.lock.json`.
- Default policy is **fail** on conflicts with user-edited or unknown files.
- Writes use temp file + rename.
- Adapters never modify catalog sources.

## Contributing

See [`docs/development.md`](docs/development.md) for `make test`, `make e2e`, and extension notes.

[![M8ven Score](https://m8ven.ai/badge/mcp/hassan-ach-bagent-gguxse?v=5e1bcbb624a02bff568f8405fb12c692)](https://m8ven.ai/mcp/hassan-ach-bagent-gguxse?s=readme)
