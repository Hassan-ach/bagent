# Lifecycle management

After the first install, projects evolve: catalog versions change, teammates clone repos, someone edits a managed file. **Lifecycle** commands compare **desired config**, **lockfile**, and **catalog** without re-running full init.

`internal/lifecycle.Manager` owns planning and diagnostics; the CLI still uses the same `Installer.Apply` to execute plans.

## Commands map

```mermaid
flowchart LR
  UPDATE[bagent update] --> UP[UpdatePlan]
  SYNC[bagent sync] --> SP[SyncPlan]
  DOCTOR[bagent doctor] --> DR[Doctor]
  UP --> APPLY[installer.Apply]
  SP --> APPLY
```

| Command | Plan source | Typical use |
|---------|-------------|-------------|
| `update` | Catalog version vs lock | Pull newer skill versions |
| `sync` | Config vs lock vs disk | Fresh clone, manual config edit |
| `doctor` | Read-only checks | CI gate, before release |

## Update plan

`UpdatePlan(ctx, ids)`:

- Loads `.agents/config.yaml` and lockfile
- If `ids` empty → all selected resources
- For each ID: compare locked version to current catalog manifest
- Emits `add` (not in lock), `keep`, `upgrade`, or `downgrade`
- An explicitly requested ID that is not installed is an error, not a silent no-op

If a configured ID is missing from the catalog, the plan stops with that catalog error; `doctor` reports it as `missing-resource` instead.

## Sync plan

`SyncPlan(ctx)` reconciles **desired** `config.resources` with **lockfile keys**:

| Situation | Action |
|-----------|--------|
| In config, not in lock | `add` |
| In lock, not in config | `remove` |
| Version mismatch | `upgrade` (the catalog version is installed even when it is older) |
| Match | `keep` |

Use after:

- Git clone without lockfile updates
- Hand-editing `config.yaml` to add/remove IDs
- Restoring config from backup

Then run with `--yes` to apply.

When `.agents/bagent.lock.json` is missing or empty, `sync` rebuilds it from
`.agents/manifest.json` (the ownership record): content-identical files are
adopted, and edited files still follow the conflict policy.

## Doctor

`Doctor(ctx, harnesses)` returns structured issues:

| Kind | Meaning |
|------|---------|
| `missing-resource` | ID in config but absent from catalog |
| `missing-file` | Locked path missing on disk |
| `modified-file` | SHA-256 differs from lock |
| `missing-adapter` | Harness in config but not registered in binary |
| `missing-lockfile` | `.agents/bagent.lock.json` is missing or empty; `bagent sync` rebuilds it |
| `invalid-version` | Reserved for version parsing problems |

Harness list comes from project config; compared to adapters compiled into `bootstrap.Adapters()`.

```mermaid
flowchart TD
  D[doctor] --> CFG[read config.yaml]
  D --> LOCK[read lockfile]
  CFG --> MR{resource in catalog?}
  LOCK --> HF{hash file on disk}
  HF -->|mismatch| MOD[modified-file issue]
  HF -->|missing| MIS[missing-file issue]
```

Doctor does **not** auto-repair; use `sync` or `update` after fixing catalog paths or reverting edits. A missing lockfile is the exception in practice: `sync` (or a re-`init`) rebuilds it from `manifest.json`.

## Export / import

**Export** snapshots project state for sharing or backup (config + metadata) and requires an initialized workspace.

**Import** brings third-party resources into the shared catalog via `internal/importer` (`bagent fetch --to project` is the way to put resources in a project tree) — use it when absorbing external skills rather than re-seeding entire trees.

## CI recommendations

```bash
bagent doctor --dir . --json
bagent validate --catalog /path/to/catalog
```

Fail the job on non-empty doctor issues for teams that treat `.agents` as managed.

## Related reading

- [Installation pipeline](installation.md)
- [CLI & UX](cli.md)