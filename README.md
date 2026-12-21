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

Prebuilt binaries (Linux, macOS, Windows) are attached to each
[release](https://github.com/Hassan-ach/bagent/releases).

From source:

```bash
git clone https://github.com/Hassan-ach/bagent
cd bagent
make build          # produces bin/bagent and bin/bgt
make install        # installs bagent and bgt to ~/.local/bin
# or: ./scripts/install.sh
```

Optional: put `bin/` on your `PATH`, or call `./bin/bagent` directly.

Point bagent at your catalog once (stored in user config):

```bash
bagent config set-catalog /path/to/bagent/catalog
```

From any project directory:

```bash
cd ~/my-project
bagent init
```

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
3. `<project>/catalog` (implicit default; may be absent)

The project tree (`.agents/`, where `fetch --to project` keeps manifests beside installed copies) is layered on top of the resolved catalog, so its resources win on duplicate IDs for `Get`/`List` (`Search` keeps the best-scoring copy). A legacy `.agents/fetched/` catalog is still read.

**Global flags** (most commands): `--dir` (project root, default `.`), `--catalog`, `--config`, `--json`, `--profiles-dir`, `--debug`.

**Preview vs apply** — `init`, `add`, `remove`, `update`, and `sync` show a plan first. Pass `--yes` to write without the final confirmation. `doctor` and `list` (without the `--search` picker) are read-only.

## Quick start: `init`

**Interactive (default in a TTY)** — Pick languages and strategies, review baseline resources, choose harnesses, then preview or write. Arrow keys, space to toggle, type to filter, Enter to confirm, Esc to cancel.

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
| `init` | First-time setup: facets + baseline → install |
| `browse` | List catalog by category; live picker in a TTY (`--search`) |
| `search` | Fuzzy find resources; empty query opens live search → install pick |
| `add` / `remove` | Change installed set; picker without ID in a TTY; removal is blocked only when a still-installed resource depends on it (remove dependent and dependency together to drop both) |
| `list` | Installed resources; `--search` can open picker to remove |
| `update` | Apply newer catalog versions to the lockfile |
| `sync` | Reconcile disk with config after clone or manual edits |
| `doctor` | Missing resources, changed managed files, missing adapters |
| `profile list\|show\|compose` | Predefined bundles under `profiles/`; add `--full` on `init`/`compose` for a profile's extras |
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
