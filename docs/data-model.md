# Data model

All cross-cutting types live in `internal/domain`. They describe **what** gets installed, not **how** the CLI asks for it.

## Resource types

| Type | Typical content | Harness-specific? |
|------|-----------------|-------------------|
| `skill` | `SKILL.md` + assets | No |
| `agent` | Agent definition markdown | No |
| `command` | Slash/command markdown | No |
| `rule` | Rule markdown | No |
| `workflow` | Workflow markdown / script | No |
| `automation` | MCP JSON, hook TS/JSON, plugins | Yes (rendered) — see [Automations](automations.md) |

```mermaid
classDiagram
  class Resource {
    Manifest Manifest
    Content Content
    Origin Origin
  }
  class Manifest {
    id name version type category
    dependencies compatibility files
  }
  class Content {
    body string
    files map
  }
  class Origin {
    catalog path
    url revision
    checksum
  }
  Resource --> Manifest
  Resource --> Content
  Resource --> Origin
```

## Manifest highlights

Every catalog entry includes `manifest.yaml` (see [`schemas/resource.schema.json`](../schemas/resource.schema.json)).

**Dependencies** — ordered edges to other resource IDs, optional semver constraint, `optional` flag for soft deps.

**Compatibility** — per harness:

- `name` — e.g. `cursor`, `opencode`
- `strategy` — `native` | `degraded` | `unsupported`
- `features` — e.g. `hooks`, `tools`, `model` (used for documentation and strict checks)

**Files** — list of paths bundled with the resource; installer copies each to:

```text
.agents/<type_plural>/<id>/<file>
```

Example: skill `golang-patterns` → `.agents/skills/golang-patterns/SKILL.md`.

## Project configuration

Stored at `.agents/config.yaml` ([`schemas/project-config.schema.json`](../schemas/project-config.schema.json)).

```yaml
version: 1
project: my-app
languages: [go]
strategies: [tdd]
harnesses: [opencode, agentsmd]
resources:
  - id: golang-patterns
    direct: true
    constraint: ""
    dependencies: [other-id]  # populated from resolver
conflict_policy: fail   # fail | skip | backup | force
```

`SelectedResource.direct` distinguishes user-chosen IDs from transitive dependencies (important for `remove` and display).

## Lockfile

`.agents/bagent.lock.json` ([`schemas/lockfile.schema.json`](../schemas/lockfile.schema.json)) records:

- Per resource: version, content checksum, catalog path, dependency list
- Per file: project-relative path + SHA-256

```mermaid
erDiagram
  PROJECT_CONFIG ||--o{ SELECTED_RESOURCE : lists
  LOCKFILE ||--o{ LOCKED_RESOURCE : pins
  LOCKED_RESOURCE ||--o{ LOCKED_FILE : hashes
  SELECTED_RESOURCE }o--|| CATALOG_RESOURCE : references
```

**Installed index** — `.agents/manifest.json` (installed entries with file lists) complements the lockfile for fast installer loads, and is the ownership record used to rebuild a missing lockfile.

## Install plan actions

`domain.InstallPlan` is a list of `PlanAction` values:

| Kind | Meaning |
|------|---------|
| `add` | New resource |
| `upgrade` / `downgrade` | Version change |
| `keep` | Already satisfied |
| `remove` | Drop from project |

`Reasons` map explains why each ID entered the plan (direct, transitive, sync skew, etc.).

## Conflict policy

When a managed path exists and content or hash differs:

| Policy | Behavior |
|--------|----------|
| `fail` (default) | Abort with `ErrManagedFileModified` (or `ErrUnmanagedCollision` for untracked paths) |
| `skip` | Leave file; record conflict in result and keep its previous lockfile hash (untracked paths stay on disk but leave the managed index) |
| `backup` | Rename the file to `<path>.bak` then overwrite (untracked paths still abort unless `force`) |
| `force` | Overwrite |

An invalid policy value is rejected when the installer applies a plan.

The policy is read from `conflict_policy` in `.agents/config.yaml`; there is no
CLI flag to override it per command.

## Adapter interfaces

```mermaid
classDiagram
  class Adapter {
    Name() string
    Capabilities() Capabilities
    Render(ctx, Resource, RenderConfig) []OutputFile
  }
  class BatchAdapter {
    RenderAll(ctx, []Resource, RenderConfig) []OutputFile
  }
  BatchAdapter --|> Adapter
```

`OutputFile.Managed` — when true, path participates in hash tracking and conflict checks.

## Errors (selected)

| Error | Typical cause |
|-------|----------------|
| `ErrNotFound` | Unknown resource or adapter |
| `ErrCycle` | Circular `depends_on` |
| `ErrVersionConflict` | Constraint not satisfied |
| `ErrManagedFileModified` | Local edit blocks install |
| `ErrUnsupportedFeature` | Strict adapter render |

## Related reading

- [Catalog](catalog.md)
- [Installation pipeline](installation.md)