# Catalog

The catalog is a directory tree of **canonical resources**. bagent loads it at startup (for most commands) by walking every `manifest.yaml` under the catalog root.

## Directory layout

Resources are grouped by **category** (language, engineering, contexts, etc.), then by type:

```text
catalog/
  baseline.yaml          # default resource IDs for every init
  facets.yaml            # language/strategy → resource ID lists
  profiles/              # optional profile YAML (or use --profiles-dir)
  <category>/
    .../
      skills/<id>/
        manifest.yaml
        SKILL.md
      agents/<id>/
      commands/<id>/
      rules/<id>/
      workflows/<id>/
      automations/<id>/
```

Discovery rule (`internal/catalog/fs.go`): any file named `manifest.yaml` defines one resource in its parent directory. IDs must be **globally unique** across the catalog.

**Automations** (`type: automation`) hold MCP JSON, hook manifests, and plugin/script assets. They are not part of the default `baseline.yaml` set; install IDs such as `mcp-servers`, `hooks`, and `plugins` with `bagent add` and the right `--harness`. See [Automations (MCP, hooks, scripts)](automations.md).

```mermaid
flowchart TD
  ROOT[catalog root] --> W[WalkDir]
  W --> M{manifest.yaml?}
  M -->|yes| LR[manifest.LoadResource]
  LR --> MAP[resources map by id]
  M -->|no| W
```

## Facets (`facets.yaml`)

Facets drive the **init** language/strategy picker (`internal/setup`).

```yaml
languages:
  go: [golang-patterns, golang-testing, ...]
  rust: [rust-patterns, ...]
strategies:
  tdd: [...]
  security-first: [...]
```

Selecting a facet name expands to a set of catalog IDs. Multiple facets union their lists (deduped). Facets do not replace the baseline unless you opt out.

## Baseline (`baseline.yaml`)

Lists resources that **init includes by default** (engineering hygiene, common rules, core agents). Users can:

- Uncheck entries in interactive baseline review
- Pass `init --no-baseline`
- Edit `baseline.yaml` in your catalog fork

If the file is missing, baseline is empty (not an error).

## Search & browse

There is one matching rule across the CLI and TUI: `internal/search.Match`
requires every whitespace-separated query token to occur, case-insensitively,
in at least one searched field. `FSCatalog.Search` uses that rule for filtering
and then ranks the survivors by field weight:

| Match | Score |
|-------|-------|
| exact ID (case-insensitive) | +1.0 |
| name | +0.6 |
| description | +0.4 |
| first matching tag | +0.3 |
| category | +0.2 |
| tokens spread across fields | 0.1 |

An empty query returns every resource with score `0.5`. `browse` and `list`
reuse the same matcher without ranking. CLI commands:

- `browse` — category-grouped listing; TTY live picker with `--search`
- `search` — ranked find; empty query opens the incremental search UI

Filtering: `--type`, `--category`, and `--tag` on `search`; `browse` supports
`--type` and `--category`.

## Validation

`bagent validate`:

- Single resource directory — manifest + files integrity
- Whole catalog — duplicate IDs, schema rules, broken references

JSON Schemas under [`schemas/`](../schemas/) are the contract for manifests, project config, and lockfile.

## Remote sources (`bagent fetch`)

`fetch` clones a repository and imports the resources you pick:

```bash
bagent fetch https://github.com/owner/repo
bagent fetch https://github.com/owner/repo/tree/main/skills --ref main
bagent fetch git@github.com:owner/repo.git
bagent fetch https://github.com/owner/repo --yes --to catalog
```

The repository is shallow-cloned into `<tmp>/bagent/repos` (reused on later runs, cleared on reboot; `--refresh` re-fetches) and scanned for `manifest.yaml` resources and conventional agent trees (`skills/`, `agents/`, `commands/`, `rules/`, `hooks/`, `plugins/`, `mcp-configs/`, `workflows/`, `scripts/`, including harness directories such as `.claude/`). Root `AGENTS.md` files are not imported because they are project-specific entrypoints. A checkbox selector picks the findings; a second selector chooses where they are persisted:

- **Project** — installed directly into `<project>/.agents/` plus the harness outputs; `AGENTS.md` is regenerated. No project catalog is created, and the workspace must already be initialized. `bagent config set-agents-only true` limits the install to `.agents/` + `AGENTS.md`.
- **Catalog** — the resolved shared catalog. You pick an existing category or create a new one first.
- **Preview only** / **Cancel**.

Imported resources record provenance in `source.yaml` (`catalog`, `path`, `url`, `revision`).

```mermaid
flowchart LR
  URL[GitHub / GitLab / git link] --> CL[shallow clone to /tmp]
  CL --> SC[scan findings]
  SC --> SEL[checkbox selector]
  SEL --> DEST{destination}
  DEST -->|project| PC[(.agents + harness outputs)]
  DEST -->|catalog| CAT[(shared catalog)]
```

## Seeding (`bagent seed`)

Maintainers bulk-import external agent config trees into the catalog (`internal/catalog/bulk`). Behavior:

- Classifies files into resource types and categories
- Strips model-specific instruction lines so the catalog stays model-agnostic
- Records provenance in `catalog/.bulk-manifest.json` so re-runs only overwrite files the importer created
- Renames on ID collision (e.g. suffix `-command`)

```mermaid
flowchart LR
  SRC[External config tree] --> BULK[bulk importer]
  BULK --> CAT[catalog/.../manifest.yaml]
  BULK --> MAN[.bulk-manifest.json]
```

Example:

```bash
bagent seed --source opencode=/path/to/opencode --only skills --yes
```

Omit `--yes` for a dry-run plan.

## Profiles

YAML files (default `catalog/profiles/*.yaml`) define named bundles:

```yaml
id: go-backend
name: Go backend
resources: [golang-patterns, ...]
full_resources: [extra-id, ...] # optional, only selected with --full
extends: [other-profile-id]    # optional composition
```

`profile compose` resolves `extends` into a flat ID list before install.
`full_resources` holds only extras: entries already in `resources` must not be
repeated there. Without `--full` a profile composes just `resources`; with
`--full` (on `init` or `profile compose`) each selected profile also
contributes its `full_resources`.

Framework profiles vendor a whole third-party agent framework as ordinary
catalog resources: skills, agents and commands land in the normal category
trees (for example `engineering/skills/`), and the profile is the only place
that reconstructs the framework. The shipped ones are `pstack`,
`mattpocock-skills` and `addyosmani-agent-skills`. Upstream Markdown
frontmatter moves into each resource's `manifest.yaml`, and provenance
(repository URL, revision) is kept in `source.yaml`. Harness-specific assets
such as MCP configs and hook scripts are stored as `automation` resources, so
bagent can render their native shape for the harness you select.

## Checksums

`Catalog.Checksum(ctx, id)` exposes content checksums used in lockfiles and upgrade detection. Origin checksums are computed when resources are loaded from disk.

## Related reading

- [Data model](data-model.md)
- [CLI & UX](cli.md) — `browse`, `search`, `seed`
- [Development](development.md)