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
./bin/bagent browse --dir ./my-project
./bin/bagent search "go testing" --dir ./my-project
./bin/bagent init --dir ./my-project --resource golang-patterns --resource tdd-workflow \
  --harness opencode --yes
./bin/bagent list --dir ./my-project
./bin/bagent doctor --dir ./my-project
```

Use `--catalog <dir>` to point at a catalog other than `<project>/catalog`.
`init` prints a plan and writes nothing unless `--yes` is passed; `add`, `remove`,
`update`, and `sync` follow the same preview-then-apply rule.

## Commands

| Command | Purpose |
|---|---|
| `init` | Detect the project, compose profiles, resolve dependencies, install |
| `browse` | List catalog resources, grouped by category |
| `search` | Fuzzy search with type/category/tag filters |
| `add` / `remove` | Install or remove resources; dependents block removal |
| `list` | Show installed resources and versions |
| `update` | Preview and apply catalog version changes |
| `sync` | Reconcile desired config with the lockfile after clone |
| `doctor` | Report missing resources, missing/modified managed files, missing adapters |
| `profile list\|show\|compose` | Inspect and combine predefined profiles |
| `import` / `export` | Import third-party resources; export project state |
| `validate` | Validate one manifest or the whole catalog |

## Layout

```text
cmd/bagent, cmd/bgt      two thin mains sharing cli.Run
internal/domain          pure canonical model (no I/O, no harness knowledge)
internal/{manifest,validation,semver,hash,fsx}
internal/catalog         filesystem, in-memory and composite catalogs
internal/catalog/seed    curated importer from existing configs
internal/resolver        transitive dependencies, cycles, version conflicts
internal/installer       atomic writes, hash tracking, conflict policy
internal/adapters/*      agentsmd, opencode, claude, codex, cursor, gemini
internal/{detect,profile,lifecycle,importer,app,cli,bootstrap}
catalog/                 canonical resources, one directory each
profiles/                predefined composable profiles
schemas/                 JSON Schemas for manifests, config and lockfile
```

A canonical resource is `catalog/<category>/<sub>/<type>s/<id>/` containing
`manifest.yaml`, its harness-free body, and optional supporting files. `source.yaml`
records provenance when the resource was seeded from an existing config.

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

The initial curated catalog was generated from:

- `/home/bagi/.config/opencode/` (ECC install: skills, agents, commands, rules)
- `/home/bagi/.agents/` (cross-harness community skills)
- `/home/bagi/.pi/agent/` (user-authored workflow configuration)
- `/home/bagi/Downloads/ECC/rules/` (canonical rules)

Credentials, runtime state, lockfiles and dependency directories were excluded.
Regenerate with `BAGENT_SEED_LIVE=1 go test ./internal/catalog/seed -run TestRegenerateLiveCatalog -v`.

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
