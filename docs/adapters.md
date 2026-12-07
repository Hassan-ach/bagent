# Harness adapters

Adapters translate **canonical** resources into files a specific coding agent runtime reads. They implement `domain.Adapter`; the installer calls them during every successful `Apply`.

## Rendering model

```mermaid
flowchart TB
  subgraph canonical [Canonical in .agents/]
    S[skills/...]
    A[agents/...]
    AU[automations/...]
  end

  subgraph render [renderAdapters]
    MD[agentsmd → AGENTS.md]
    H1[cursor / claude / ...]
    AUTO[automation.Render]
  end

  subgraph out [Project root]
    AG[AGENTS.md]
    MCP[MCP configs]
    HK[hook configs]
    OC[opencode.json]
  end

  canonical --> MD --> AG
  canonical --> H1
  canonical --> AUTO --> MCP
  AUTO --> HK
  H1 --> OC
```

**One-way rule:** adapters read `domain.Resource`; they never modify catalog files or canonical copies under `.agents/`.

## Built-in adapters

Registered in `internal/bootstrap/adapters.go`:

| Name | Primary outputs | Batch? |
|------|-----------------|--------|
| `agentsmd` | `AGENTS.md` routing index | Yes (`RenderAll`) |
| `opencode` | `opencode.json`, hook docs | Per resource |
| `claude` | `.mcp.json`, `.claude/settings.json` | Per resource |
| `cursor` | `.cursor/mcp.json`, `.cursor/hooks.json` | Per resource |
| `gemini` | `.gemini/settings.json` (merged) | Per resource |
| `codex` | `.codex/config.toml`, `.codex/hooks.json` | Per resource |

### Special name: `generic`

Not a separate Go type. In the installer, harness `generic`:

1. Runs **agentsmd** batch render (like `agentsmd` harness).
2. Runs **automation.Render** with harness key `generic`, emitting MCP/hook shapes for multiple clients (`.mcp.json`, `.cursor/mcp.json`, `.gemini/settings.json`, Claude/Cursor/Gemini hook files).

Use when you want maximum portability without picking one vendor.

### Default harnesses on init

If none specified, CLI defaults to `opencode`. When generating AGENTS.md, `agentsmd` is appended to the harness list unless `generic` or `agentsmd` is already present (`ensureHarnessDefaults`).

## Automations pipeline

Package `internal/automation`:

1. **Parse** canonical JSON/TS from automation resource files.
2. Build.harness-neutral **`Bundle`** (MCP servers, hooks, plugins).
3. **Render** to harness-specific paths and formats.

```mermaid
stateDiagram-v2
  [*] --> CanonicalFiles
  CanonicalFiles --> Bundle: Parse
  Bundle --> Claude: Render(claude)
  Bundle --> Cursor: Render(cursor)
  Bundle --> Generic: Render(generic)
  Claude --> [*]
  Cursor --> [*]
  Generic --> [*]
```

MCP transports: `stdio`, `http`, `sse`. Codex uses TOML sections `[mcp_servers.*]`; OpenCode uses `opencode.json` `mcp` block.

## JSON deep merge

When several automations contribute to the same JSON file, the installer merges objects recursively so one `settings.json` can hold both `mcpServers` and `hooks` without clobbering.

## Capabilities & strict mode

Each adapter reports `Capabilities.Types` and optional `Features`. If `RenderConfig.Strict` is true and a resource type is unsupported, render returns `ErrUnsupportedFeature`. Non-strict mode skips unsupported types.

Manifest `compatibility.harnesses[]` documents expected fidelity (`native` / `degraded` / `unsupported`) for authors and docs — adapters enforce behavior at render time.

## AGENTS.md content shape

`agentsmd` groups installed resources by `manifest.category`, lists type, id, description, and relative path under `.agents/`. A managed banner comment marks the file as tool-owned.

## OpenCode hooks note

OpenCode hook execution often requires a **plugin** runtime; bagent may install hook definitions under `.opencode/hooks/` with README guidance rather than assuming in-process hooks.

## Adding a new adapter

1. Create `internal/adapters/<name>/adapter.go` implementing `Name`, `Capabilities`, `Render`.
2. Register in `bootstrap.Adapters()`.
3. Extend `automation.Render` switch if MCP/hook formats differ.
4. Add e2e coverage under `tests/e2e` with a minimal project fixture.

## Related reading

- [Philosophy](philosophy.md) — canonical-first
- [Installation pipeline](installation.md) — when render runs
- [Architecture](architecture.md)