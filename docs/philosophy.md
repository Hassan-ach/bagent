# Philosophy & design goals

bagent solves a recurring problem: **coding-agent configuration fragments** (skills, rules, MCP servers, hooks) live in different shapes for Claude Code, Cursor, OpenCode, Codex, and Gemini. Copy-pasting them per project is brittle; upgrading one harness breaks another.

The response is not “one JSON file to rule them all.” Harnesses differ in real ways. The response is **canonical resources + one-way adapters**.

## Design goals

### 1. Canonical first

Every capability is stored once in a **harness-neutral** form under the catalog and, per project, under `.agents/`. Adapters **render** harness-specific files; they never edit catalog sources.

```mermaid
flowchart LR
  C[Canonical resource] --> A1[Cursor files]
  C --> A2[OpenCode files]
  C --> A3[Claude files]
  C --> AG[AGENTS.md index]
```

Markdown skills, agents, commands, rules, and workflows are already portable. **Automations** (MCP, hooks, plugins) are normalized into an internal `Bundle`, then emitted per harness.

### 2. Explicit over silent

- Unsupported harness features are declared in manifest `compatibility`, not dropped quietly.
- In **strict** render mode, adapters error instead of skipping (no CLI flag enables strict mode today; installs are lenient).
- Default **conflict policy** is `fail`: modified managed files block installs.

### 3. Reproducibility

`.agents/config.yaml` is **desired state**. `.agents/bagent.lock.json` pins **exact versions and SHA-256** for every managed path. After clone, `bagent sync` reconciles disk with config + catalog.

### 4. Separation of concerns

| Layer | Responsibility | Must not know about |
|-------|----------------|---------------------|
| `internal/domain` | Types, invariants | Filesystem, harnesses |
| `internal/catalog` | Load & search resources | How installs write projects |
| `internal/resolver` | Dependencies & plans | Adapters |
| `internal/installer` | Apply plans, hash tracking | CLI prompts |
| `internal/adapters/*` | Harness output | Catalog mutation |
| `internal/cli` | UX, flags, orchestration | Business rules inside domain |

### 5. AGENTS.md as router, not dump

The **agentsmd** adapter generates `AGENTS.md` as a **routing table**: categories, links into `.agents/`, and short descriptions. Bodies stay in canonical paths so agents load only what they need. This keeps the entrypoint small and stable as the catalog grows.

### 6. Progressive disclosure in UX

`init` starts with the harness choice, then languages and strategies (facets), then baseline review, then preview vs write. Power users use flags (`--language`, `--profile`, `--yes`). CI uses non-interactive paths without forking the same logic.

## Non-goals (current scope)

- **Remote catalogs** — `config.CatalogSource` reserves `local` / `github` / `git` kinds; only `local` paths are resolved today. Remote resources can be imported explicitly with `bagent fetch` (see [Catalog](catalog.md)).
- **Bidirectional sync** — Harness-native edits are not imported back into canonical resources automatically (use `import` / `seed` deliberately).
- **Runtime execution** — bagent installs configuration; it does not run agents or MCP servers.

## Mental model for users

Think of three buckets:

1. **Catalog** — your library (this repo’s `catalog/` or your fork).
2. **Selection** — what this repo needs (`config.yaml` + lockfile).
3. **Projection** — what each harness reads (`.cursor/`, `.opencode/opencode.json`, etc.).

Changing the catalog updates the library; `bagent update` moves projects forward; `bagent doctor` tells you if reality drifted.

## Related reading

- [Architecture overview](architecture.md)
- [Data model](data-model.md)
- [Harness adapters](adapters.md)