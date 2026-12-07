# bagent

**Universal Agent Toolkit** — define coding-agent capabilities once, select them per project, and render them for any harness.

- Primary command: `bagent`
- Short alias: `bgt` (same binary behavior)
- Language: Go
- Canonical output: `<project>/.agents/`
- Catalog: category-organized canonical resources with YAML manifests

## Quick start

```bash
make build

# one-time: point bagent at your catalog (stored in user config)
./bin/bagent config set-catalog ~/bagent/catalog

# then from any project
cd ./my-project
bagent init
```

`bagent` reads config from `$BAGENT_CONFIG` or the user config dir
(`~/.config/bagent/config.yaml` on Linux). Catalog precedence is:
`--catalog` flag > `BAGENT_CATALOG` / configured default > `<dir>/catalog`.

In a terminal `init` opens an interactive selector: arrow keys scroll, space
checks/unchecks, typing filters the list, enter confirms and esc cancels.

```
Languages you are working with
12 selected of 12

↑/↓ move · space toggle · enter confirm · esc cancel
> [x] go
  [x] rust
  ...

Strategies you follow
...
Baseline: uncheck anything you do not want
...
Harnesses to render
...

What do you want to do?
> [•] Write the files
  [•] Preview only (nothing written)
  [•] Cancel
```

AGENTS.md is always generated as the entrypoint unless `--no-agents-md` is
passed; `--no-tui` falls back to the typed prompt, and `--yes` skips the final
write/preview question.

Then it resolves dependencies, shows the plan, and (with confirmation) installs
everything. The general baseline (git, commit, review, security, PR/GitHub,
verification plus always-on engineering rules, planning and debugging agents)
is included by default from `catalog/baseline.yaml`; the language/strategy
mapping lives in `catalog/facets.yaml`. Both are plain YAML you can edit.

The typed fallback (`--no-tui`, or piped input with `--interactive`) keeps the
same capabilities: numbered multi-select, baseline review by search and toggle,
`all` to clear the search, empty line to finish.

The result is a stable per-project setup:

```
AGENTS.md                 entrypoint: routing table, not a content dump
.agents/skills/...        every selected capability, canonical
.agents/agents/...
.agents/config.yaml       languages, strategies, resources, harnesses
.agents/bagent.lock.json  exact versions + SHA-256 per file
.opencode/...             native config for the chosen harness
```

Non-interactive equivalents:

```bash
./bin/bagent --dir ./my-project --catalog ~/bagent/catalog init \
  --language go --strategy tdd --harness opencode --yes
./bin/bagent --dir ./my-project --catalog ~/bagent/catalog init \
  --language go --exclude security-review --exclude common-performance --yes
./bin/bagent --dir ./my-project --catalog ~/bagent/catalog init \
  --profile go-backend --harness opencode --yes
./bin/bagent --dir ./my-project --catalog ~/bagent/catalog init \
  --resource golang-patterns --harness generic --yes
./bin/bagent list --dir ./my-project
./bin/bagent doctor --dir ./my-project
```

`--harness generic` writes AGENTS.md plus the formats understood by most
harnesses (`.mcp.json`, Cursor and Gemini MCP files, Claude/Cursor/Gemini hook
files).

Use `--catalog <dir>` to point at a catalog other than `<project>/catalog`.
`init` prints a plan and writes nothing unless `--yes` is passed; `add`, `remove`,
`update`, and `sync` follow the same preview-then-apply rule.

## Commands

| Command | Purpose |
|---|---|
| `init` | Pick languages/strategies (interactive or flags), add the baseline, install |
| `browse` | List catalog resources, grouped by category (`--search`, `--type`, `--category`); `--search` (or `--search <query>`) in a terminal opens the live picker and installs the pick |
| `search` | Fuzzy search with type/category/tag filters; run with no query in a terminal for a live search bar that installs the pick |
| `add` / `remove` | Install or remove resources; with no ID in a terminal opens the live picker (`--search` seeds it). Explicit IDs keep preview/`--yes` behavior; dependents block removal |
| `list` | Show installed resources and versions (`--search`, `--type`, `--category`); `--search` in a terminal opens the live picker and can remove the pick |
| `update` | Preview and apply catalog version changes |
| `sync` | Reconcile desired config with the lockfile after clone |
| `doctor` | Report missing resources, missing/modified managed files, missing adapters |
| `profile list\|show\|compose` | Inspect and combine predefined profiles (`list --search` in a terminal opens the picker to show or install a profile) |
| `import` / `export` | Import third-party resources; export project state |
| `seed` | Bulk-import whole config trees into the catalog, classified by category |
| `validate` | Validate one manifest or the whole catalog |

## Layout

```text
cmd/bagent, cmd/bgt      two thin mains sharing cli.Run
internal/domain          pure canonical model (no I/O, no harness knowledge)
internal/{manifest,validation,semver,hash,fsx}
internal/catalog         filesystem, in-memory and composite catalogs
internal/catalog/bulk    bulk importer that classifies and copies whole config trees
internal/catalog/seed    curated starter importer
internal/resolver        transitive dependencies, cycles, version conflicts
internal/installer       atomic writes, hash tracking, conflict policy
internal/adapters/*      agentsmd, opencode, claude, codex, cursor, gemini
internal/{detect,profile,lifecycle,importer,app,cli,bootstrap}
catalog/                 canonical resources, one directory each
profiles/                predefined composable profiles
schemas/                 JSON Schemas for manifests, config and lockfile
```

Resource types: `skill`, `agent`, `command`, `rule`, `workflow`, `automation`
(MCP server definitions, hooks and plugin runtime code).

Only automations declare harness compatibility. Skills, agents, commands, rules
and workflows are plain Markdown and are readable by any harness.

## Harness-specific automations

Automations are stored once, canonically, as their original JSON/TS files. On
install they are reformatted for the chosen harness:

| Harness | MCP servers | Hooks |
|---|---|---|
| `generic` | `.mcp.json`, `.cursor/mcp.json`, `.gemini/settings.json` | Claude, Cursor and Gemini hook files |
| `claude` | `.mcp.json` (`type` set for remote) | `.claude/settings.json` |
| `cursor` | `.cursor/mcp.json` | `.cursor/hooks.json` |
| `gemini` | `.gemini/settings.json` | `.gemini/settings.json` |
| `codex` | `.codex/config.toml` (`[mcp_servers.*]`) | `.codex/hooks.json` |
| `opencode` | `opencode.json` (`mcp`) | `.opencode/hooks/README.md` (hooks need a plugin) |

`generic` writes the `mcpServers` shape understood by most clients (Claude Code,
Cursor, VS Code, Copilot, Kiro) into every common location. JSON outputs are
deep-merged, so one `settings.json` can hold both `mcpServers` and `hooks`.

Model-specific instructions are stripped on import: lines pinned to a model are
removed so the catalog never requires a model you may not have.

A canonical resource is `catalog/<category>/<sub>/<type>s/<id>/` containing
`manifest.yaml`, its harness-free body, and optional supporting files. Bulk-import
provenance is tracked in `catalog/.bulk-manifest.json`.

## Safety

- Every managed file is SHA-256 hashed in `.agents/manifest.json` and
  `.agents/bagent.lock.json`.
- Writing over a modified or unmanaged file fails closed. `conflict_policy` in
  `config.yaml` can opt into `skip`, `backup`, or `force` explicitly.
- Writes are staged through a temporary file and renamed atomically.
- Adapters render one-way from canonical resources; they never edit canonical files.
- Capabilities are declared per harness. Unsupported features fail in strict mode
  and degrade explicitly otherwise.

## Seed sources

The catalog was bulk-imported from the local configuration trees:

- `/home/bagi/.config/opencode/` (ECC install: 331 skills, 73 agents, 109 commands, 2 rules)
- `/home/bagi/.pi/agent/` (user-authored: 10 skills, 9 agents, 4 commands, 1 rule, 1 workflow)
- `/home/bagi/.agents/` (cross-harness community skills: 7)

Credentials, runtime state, lockfiles and dependency directories are excluded.
Each import is tracked in `catalog/.bulk-manifest.json`, so re-running only
overwrites files it wrote itself. Regenerate a source with:

```bash
bagent seed --source opencode=/home/bagi/.config/opencode --yes
bagent seed --source pi=/home/bagi/.pi/agent --yes
bagent seed --source agents=/home/bagi/.agents --yes
```

Use `--only skills|agents|commands|rules|workflows` for smaller batches and
drop `--yes` for a dry run. IDs are globally unique: a collision is renamed with
a type suffix (for example `tdd-workflow-command`) and reported.

## Testing

```bash
make test     # go test -race ./...
make cover    # fail below 80% total coverage
make lint     # gofmt + go vet + retired-name guard
make e2e      # build both binaries and exercise them against the seeded catalog
make alias-check
```

## Roadmap status

All six roadmap phases are implemented: foundation, core CLI, harness adapters,
profiles and detection, lifecycle management, and ecosystem import/export +
resource validation. The MVP success criterion (run `init`, select capabilities,
get a reproducible `.agents/` configuration) is covered by `tests/e2e`.
