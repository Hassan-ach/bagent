# Harness adapters

Adapters are the single authority for **where a harness discovers each resource type** and **how bagent writes it there**. They implement `domain.Adapter` plus `domain.LayoutAdapter`; the installer never special-cases adapter names.

## Rendering model

```mermaid
flowchart TB
  subgraph canonical [Canonical store .agents/]
    S[skills/...]
    A[agents/...]
    AU[automations/...]
  end

  subgraph render [renderAdapters]
    L[adapter.Layout]
    MD[adapter.Render / RenderAll]
    AUTO[adapter.RenderAutomation]
  end

  subgraph out [Project root]
    AG[AGENTS.md]
    OC[.opencode/opencode.json]
    MCP[MCP configs]
    HK[hook docs / plugins]
  end

  canonical --> L
  L --> MD
  L --> AUTO
  MD --> AG
  MD --> OC
  AUTO --> MCP
  AUTO --> HK
```

**One-way rule:** adapters read `domain.Resource`; they never modify catalog files or canonical copies under `.agents/`.

`.agents/` remains bagent's canonical store (payloads, `config.yaml`, `manifest.json`, `bagent.lock.json`). It is not a harness projection, so it is written by the installer, not by an adapter. Every *harness* write goes through an adapter.

## Discovery layout

`domain.Layout` records, per harness:

| Field | Meaning |
|-------|---------|
| `Harness` | adapter name used by the shared automation renderer |
| `ConfigFile` | primary config document, e.g. `.opencode/opencode.json` |
| `Instructions` | instruction entrypoints the harness reads, e.g. `AGENTS.md` |
| `Subsumes` | harnesses this adapter fully replaces (`generic` → `agentsmd`) |
| `Placements` | one `domain.Placement` per resource type |

Each placement declares a `Form` (`dir`, `file`, `config`, `instructions`, `unsupported`), the project-relative `Dir`, the primary `File` or `Ext`, a `ConfigKey`, a `Strategy` (`native` / `degraded` / `unsupported`), and an optional note. When a harness changes its discovery rules, only its adapter's layout changes.

The installer renders a resource through an adapter only when `layout.Supports(type)`. For `type: automation` it uses `adapter.RenderAutomation` when the adapter implements `domain.AutomationAdapter`, and otherwise the shared `automation.Render` keyed by `layout.Harness`.

### OpenCode V2 layout

Encoded in `internal/adapters/opencode` from `opencode-discovery.md`:

| Type | Placement | Notes |
|------|-----------|-------|
| skill | `.opencode/skills/<id>/SKILL.md` (`dir`) | OpenCode also reads `.agents/skills` and `.claude/skills` for compatibility |
| agent | `.opencode/agents/<id>.md` (`file`) | frontmatter `description`, `mode`, `permissions` |
| command | `.opencode/commands/<id>.md` (`file`) | `$ARGUMENTS` template |
| rule | `.opencode/opencode.json` → `instructions` (`config`) | V2 has no `.rules/` discovery |
| workflow | `.opencode/degraded/<id>.md` (`file`, degraded) | no native representation |
| automation | `.opencode/opencode.json` → `mcp.servers` / `plugins` (`config`) | hooks become a README note |

## Built-in adapters

Registered in `internal/bootstrap/adapters.go`:

| Name | Primary outputs | Batch? |
|------|-----------------|--------|
| `agentsmd` | `AGENTS.md` routing index | Yes (`RenderAll`) |
| `generic` | `AGENTS.md` + portable MCP/hook shapes | Yes |
| `opencode` | `.opencode/{skills,agents,commands,degraded}/`, `.opencode/opencode.json` | Yes |
| `claude` | `.claude/{skills,agents,commands}/`, `CLAUDE.md`, `.mcp.json`, `.claude/settings.json` | Per resource |
| `cursor` | `.cursor/rules/*.mdc`, `.cursor/skills/`, `.cursor/mcp.json`, `.cursor/hooks.json` | Per resource |
| `gemini` | `GEMINI.md`, `.gemini/settings.json` (merged) | Per resource |
| `codex` | `AGENTS.md` sections, `.codex/config.toml`, `.codex/hooks.json` | Per resource |

### `generic`

A real adapter (`internal/adapters/generic`) that delegates markdown rendering to `agentsmd` and declares `Subsumes: ["agentsmd"]`. Its automation placement uses the portable `generic` shapes: MCP written to `.mcp.json`, `.cursor/mcp.json`, and `.gemini/settings.json`, plus the majority hook dialects. Use it for maximum portability without picking one vendor.

### Default harnesses on init

If none specified, the CLI defaults to `opencode`. When generating AGENTS.md, the instructions entrypoint adapter is appended unless one is already selected (`ensureHarnessDefaults`). Entrypoints are discovered from adapter layouts (`FormInstructions`), not hardcoded names. Selecting both `generic` and `agentsmd` keeps only `generic` via `Layout.Subsumes`. Re-running `init` merges requested harnesses with the configured list; `--no-agents-md` removes every instructions entrypoint.

## Automations pipeline

Markdown adapters do not handle MCP or hooks. For `type: automation`:

1. If the adapter implements `domain.AutomationAdapter`, it renders the automation itself (OpenCode merges `mcp.servers` and `plugins` into its config).
2. Otherwise the installer calls `automation.Render(r, layout.Harness)` (see [Automations](automations.md)).

Summary: parse JSON into a neutral `Bundle`, then emit harness-native MCP/hook files (and OpenCode plugins for `.ts`/`.js`). MCP transports: `stdio`, `http`, `sse`.

## JSON deep merge

When several adapter outputs contribute to the same JSON file, the installer merges objects recursively so one config can hold both `mcp` and `plugins` without clobbering. Arrays keep their order and are only emitted by one contributor per key.

## Capabilities & strict mode

Each adapter reports `Capabilities.Types` and optional `Features`. If `RenderConfig.Strict` is true and a resource type is unsupported, render returns `ErrUnsupportedFeature`. Non-strict mode skips unsupported types.

Manifest `compatibility.harnesses[]` documents expected fidelity (`native` / `degraded` / `unsupported`) for authors and docs — adapters enforce behavior at render time, and installing on a harness the resource declares `unsupported` prints a note in the install result.

## AGENTS.md content shape

`agentsmd` groups installed resources by `manifest.category`, lists type, id, description, and relative path under `.agents/`. A managed banner comment marks the file as tool-owned.

## Adding a new adapter

1. Create `internal/adapters/<name>/adapter.go` implementing `Name`, `Capabilities`, `Render`, and `Layout` (see the harness's discovery documentation).
2. Implement `RenderAll` if the harness needs one document for many resources, and `RenderAutomation` if it owns its config document.
3. Register in `bootstrap.Adapters()`.
4. Add unit tests asserting exact output paths, then e2e coverage under `tests/e2e` with a minimal project fixture.

## Related reading

- [Automations (MCP, hooks, scripts)](automations.md) — user-facing detail
- [Philosophy](philosophy.md) — canonical-first
- [Installation pipeline](installation.md) — when render runs
- [Architecture](architecture.md)
