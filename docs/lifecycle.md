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

Does not automatically drop resources removed from the catalog; `doctor` reports `missing-resource` instead.

## Sync plan

`SyncPlan(ctx)` reconciles **desired** `config.resources` with **lockfile keys**:

| Situation | Action |
|-----------|--------|
| In config, not in lock | `add` |
| In lock, not in config | `remove` |
| Version mismatch | `upgrade` (or downgrade if catalog older) |
| Match | `keep` |

Use after:

- Git clone without lockfile updates
- Hand-editing `config.yaml` to add/remove IDs
- Restoring config from backup

Then run with `--yes` to apply.

## Doctor

`Doctor(ctx, harnesses)` returns structured issues:

| Kind | Meaning |
|------|---------|
| `missing-resource` | ID in config but absent from catalog |
| `missing-file` | Locked path missing on disk |
| `modified-file` | SHA-256 differs from lock |
| `missing-adapter` | Harness in config but not registered in binary |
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

Doctor does **not** auto-repair; use `sync` or `update` after fixing catalog paths or reverting edits.

## Export / import

**Export** snapshots project state for sharing or backup (config + metadata).

**Import** brings third-party resources into the catalog or project via `internal/importer` — use when absorbing external skills rather than re-seeding entire trees.

## CI recommendations

```bash
bagent doctor --dir . --json
bagent validate --catalog /path/to/catalog
```

Fail the job on non-empty doctor issues for teams that treat `.agents` as managed.

## Related reading

- [Installation pipeline](installation.md)
- [CLI & UX](cli.md)