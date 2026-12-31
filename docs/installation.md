# Installation pipeline

This page is about installing **resources into a project**. To install bagent itself, see the
[README](../README.md#install).

Installing or changing resources is always **plan → confirm → apply**. The same path serves `init`, `add`, `remove`, `update`, and `sync`.

## End-to-end flow

```mermaid
sequenceDiagram
  participant CLI
  participant RES as resolver
  participant CAT as catalog
  participant INS as installer
  participant ADP as adapters

  CLI->>CAT: Get resources for selected IDs
  CLI->>RES: Resolve(ids, installed, catalog)
  RES->>CAT: transitive Get + semver checks
  RES-->>CLI: InstallPlan
  CLI->>INS: Preview(plan) optional
  CLI->>INS: Apply(plan, ProjectConfig)
  loop each action
    INS->>INS: install / remove canonical files
  end
  INS->>ADP: renderAdapters
  ADP-->>INS: managed OutputFiles
  INS->>INS: write harness files, update lock
```

## Resolver

`internal/resolver.Resolve`:

1. DFS visit each requested ID.
2. On revisiting with state `visiting` → `ErrCycle`.
3. For each dependency: load manifest, check semver constraint, recurse **dependencies before dependents**.
4. Emit `PlanAction` by comparing catalog version to installed entry.

Transitive IDs accumulate **reasons** (`direct:foo`, `transitive:parent:child`).

## Installer apply phases

`Installer.Apply` (`internal/installer/installer.go`):

### 1. Execute plan actions

- **add / upgrade / downgrade** — copy each file in `manifest.files` to `.agents/<plural>/<id>/...`
- **remove** — delete managed paths (respect conflict policy)
- **keep** — verify managed files: missing files are repaired from the catalog, modified files follow the conflict policy (`fail` aborts, `skip` leaves the file and preserves its old lockfile hash, `backup`/`force` reinstall it)

Each write goes through `checkWrite` against known hashes from the lockfile.

### 2. Render adapters

`renderAdapters` builds the full installed resource list, then for each configured harness name it reads that adapter's `Layout`:

| Layout decision | Adapter behavior |
|-----------------|------------------|
| `layout.Supports(type)` | Resource is eligible for this harness |
| Batch adapter | `RenderAll` for every eligible non-automation resource |
| Per-resource adapter | `Render` for each eligible non-automation resource |
| `automation` type | `adapter.RenderAutomation` when implemented, else `automation.Render(resource, layout.Harness)` |

There are no name-based special cases: `agentsmd` is just the adapter whose layout places every markdown type in `AGENTS.md`, and every other adapter owns its own directories and config document. Multiple resources may target the same output path (e.g. MCP merge). The installer **deep-merges JSON** via `mergeContent` before one write.

### 3. Persist state

- Update `.agents/config.yaml` (`syncConfig` aligns resources with installed map)
- Write `.agents/manifest.json` (installed index)
- Rebuild `.agents/bagent.lock.json` with fresh file hashes; skipped files, and files no longer on disk, keep their previous hash

## Atomic I/O

`internal/fsx.WriteFile` writes to a temp file in the target directory, then renames — reduces torn writes on crash.

## Direct vs transitive metadata

When syncing config, the installer marks which selections are still **direct** user choices vs pulled in only as dependencies. This feeds `list` and safe removal.

## Removal guard

`Resolver.CanRemove` walks **dependents** in project config. If a resource that stays installed lists the ID in `dependencies`, `remove` fails and names it. Removing the dependent and the dependency in the same command is allowed: the check runs against the project that remains after the batch.

```mermaid
flowchart TD
  R[remove X] --> C{dependents in config?}
  C -->|yes| E[error: list dependents]
  C -->|no| P[plan ActionRemove]
  P --> A[Apply]
```

## Preview

`Installer.Preview` formats actions for humans; no disk changes. CLI prints preview when user chooses “Preview only” or omits `--yes`.

## Init-specific selection

Before resolve, `init` uses `setup` to combine:

1. Facet expansion (languages/strategies)
2. Baseline IDs (unless disabled) — only when facets or the interactive flow are used; an explicit `--resource`/`--profile` selection is exact
3. Explicit `--resource`, `--profile`, `--exclude` flags

Then `ensureHarnessDefaults` sets the default harness (`opencode` if empty), merges any previously configured harnesses, and appends `agentsmd` when generating `AGENTS.md` (`normalizeProjectConfig` does the same for the `add` flow).

## Related reading

- [Lifecycle](lifecycle.md) — update/sync/doctor
- [Harness adapters](adapters.md)
- [Data model](data-model.md)