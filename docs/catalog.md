# Catalog

The catalog is a directory tree of **canonical resources**. bagent loads it at startup (for most commands) by walking every `manifest.yaml` under the catalog root.

## Directory layout

Resources are grouped by **category** (language, engineering, contexts, etc.), then by type:

```text
catalog/
  baseline.yaml          # default resource IDs for facet-based and interactive init
  facets.yaml            # language/strategy → resource ID lists
  profiles/              # optional profile YAML (or use --profiles-dir)
  licenses/              # vendored framework licenses (see licenses/README.md)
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

Discovery rule (`internal/catalog/fs.go`): any file named `manifest.yaml` defines one resource in its parent directory. IDs must be **globally unique** across the catalog; loading rejects empty and duplicate IDs. `bagent validate` enforces the ID pattern `^[a-z0-9][a-z0-9-]*$` (lowercase letters, digits and hyphens; must start with a letter or digit, see `internal/validation`).

**Automations** (`type: automation`) hold MCP JSON, hook manifests, and plugin/script assets. They are not part of the default `baseline.yaml` set; choose the harness with `init --harness` (or the project config), then install IDs such as `mcp-servers`, `hooks`, and `plugins` with `bagent add`. See [Automations (MCP, hooks, scripts)](automations.md).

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

Lists resources that **facet-based and interactive init include by default** (engineering hygiene, common rules, core agents). An explicit `--resource`/`--profile` selection is exact and does not add the baseline; combine it with `--language`/`--strategy` (or the interactive flow) to get both. Users can:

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
- `search` — ranked find; an empty query opens the incremental search UI in a
  terminal, and with `--type`/`--category`/`--tag` it prints a plain listing
  (score `0` in JSON)

Filtering: `--type`, `--category`, and `--tag` on `search`; `browse` supports
`--type` and `--category`; `list` supports `--type` and `--category` for
installed resources (an invalid `--type` is an error).

## Validation

`bagent validate`:

- Single resource directory — manifest + files integrity
- Whole catalog — duplicate IDs, ID pattern, broken references, dependency
  cycles (the error names the cycle), and every profile and its referenced IDs

The checks are hand-written in `internal/validation`; nothing at runtime loads the JSON Schemas under [`schemas/`](../schemas/). Those files are the documented contract for manifests, project config, and lockfile, not an enforced one.

## Remote sources (`bagent fetch`)

`fetch` clones a repository and imports the resources you pick:

```bash
bagent fetch https://github.com/owner/repo
bagent fetch https://github.com/owner/repo/tree/main/skills --ref main
bagent fetch git@github.com:owner/repo.git
bagent fetch https://github.com/owner/repo --yes --to catalog
```

The repository is shallow-cloned into `<tmp>/bagent/repos` (reused on later runs, cleared on reboot; `--refresh` re-fetches) and scanned for `manifest.yaml` resources and conventional agent trees (`skills/`, `agents/`, `commands/`, `rules/`, `hooks/`, `plugins/`, `mcp-configs/`, `workflows/`, `scripts/`, including harness directories such as `.claude/`). Root `AGENTS.md` files are not imported because they are project-specific entrypoints. A checkbox selector picks the findings; a second selector chooses where they are persisted:

- **Project** — kept in the project tree (`<project>/.agents/<plural>/<id>/`, with `manifest.yaml` and `source.yaml`, layered over the configured catalog for that project only) and installed into `<project>/.agents/` plus the harness outputs; `AGENTS.md` is regenerated and the entries are marked `local` in `manifest.json`. No `<project>/catalog` directory is created, and the workspace must already be initialized. `bagent config set-agents-only true` limits the install to `.agents/` + `AGENTS.md`.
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
- Strips model-specific instruction lines so the catalog stays model-agnostic (`bagent fetch` keeps the text as it is)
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

YAML files (default `catalog/profiles/*.yaml`) define named bundles. Write them by hand or
with the **Profiles** screen of the [dashboard](../README.md#create-a-profile):

```yaml
id: go-backend
name: Go backend
description: Idiomatic Go services with testing and review discipline.
resources: [golang-patterns, ...]
full_resources: [extra-id, ...] # optional extras, only selected with --full
extends: [other-profile-id]    # optional composition
```

Profiles are keyed by their `id` field, not by file name. Loading rejects
duplicate ids, unknown fields, and entries repeated within one list or across
`resources`/`full_resources`.

`profile compose` resolves `extends` into one deduplicated ID list; `init
--profile` installs that list. `full_resources` holds only extras: entries
already in `resources` must not be repeated there. Without `--full` a profile
composes just `resources`; with `--full` (on `init` or `profile compose`)
every composed profile, including ones reached through `extends`, also
contributes its `full_resources`. `bagent validate` checks every profile and
that the resources it references exist in the catalog.

Framework profiles reconstruct a third-party agent framework from ordinary
catalog resources: skills, agents, commands and rules land in the normal
category trees (for example `engineering/skills/` and
`engineering/rules/`), and the profile is the only place that groups them
into a framework. The shipped ones are `pstack`, `mattpocock-skills`,
`addyosmani-agent-skills` and `qa-engineer`; each default set carries the upstream license
notice as a rule, and `catalog/licenses/` keeps the license copies with a
source index. Plugin manifests are not imported. Upstream Markdown
frontmatter moves into each resource's `manifest.yaml`, and provenance
(repository URL, revision) is kept in `source.yaml`. Runtime assets such as
MCP configs and hook scripts are stored as `automation` resources, so bagent
can render their native shape for the harness you select. A `--full` set can
therefore include executable automations (hook scripts, MCP endpoints) as well
as passive content; review the plan preview before applying.

### QA engineers

`qa-engineer` brings 19 testing skills from
[petrkindlmann/qa-skills](https://github.com/petrkindlmann/qa-skills) (MIT): test strategy and
planning, bug reports, Playwright, API, accessibility, performance, CI and release checks.
`--full` installs all 50, adding Cypress, mobile, security, contract and visual testing.

```bash
bagent init --profile qa-engineer
bagent init --profile qa-engineer --full
bagent init --language typescript --strategy qa   # six core QA skills beside your stack
```

They live in `catalog/qa/` and keep their upstream names, because they refer to each other by
name. Codex has no skills directory in bagent, so it receives the full text in `AGENTS.md`:
about 380 KB for this profile. Prefer `--strategy qa` or a small profile of your own there.

## Checksums

`Catalog.Checksum(ctx, id)` exposes content checksums used in lockfiles and upgrade detection. Origin checksums are computed when resources are loaded from disk.

## Related reading

- [Data model](data-model.md)
- [CLI & UX](cli.md) — `browse`, `search`, `seed`
- [Development](development.md)