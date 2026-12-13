# Automations: MCP, hooks, and scripts

Skills, agents, commands, rules, and workflows are **Markdown** — any harness can read them from `.agents/`. **MCP servers, lifecycle hooks, and plugin runtimes** are stored differently in every client. bagent handles them as resources of type **`automation`**, via `internal/automation` (parse → neutral `Bundle` → per-harness render).

This page answers: what works today, what gets written where, and what you must still configure yourself.

## Markdown vs automation

```mermaid
flowchart TB
  subgraph portable [Portable — no harness render]
    M[skill / agent / command / rule / workflow]
    M --> DOT[.agents/skills/ ... etc.]
    M --> IDX[AGENTS.md index]
  end

  subgraph harness [Harness-specific — automation render]
    A[type: automation]
    A --> CANON[.agents/automations/id/ — full file tree]
    A --> RENDER[automation.Render]
    RENDER --> MCP[MCP config files]
    RENDER --> HK[hook config files]
    RENDER --> PLG[.opencode/plugins/ — TS/JS only]
  end
```

| Kind | Resource type | Install copies canonical files | Extra harness files |
|------|---------------|--------------------------------|---------------------|
| Skill, agent, command, rule, workflow | not `automation` | `.agents/<type>s/<id>/` | Each selected harness projects to its native paths (`.opencode/`, `.claude/`, …); `AGENTS.md` via `agentsmd` |
| MCP server definitions | `automation` | yes | `.mcp.json`, `.cursor/mcp.json`, `.opencode/opencode.json`, … |
| Hook manifests | `automation` | yes (including helper scripts) | `.claude/settings.json`, `.cursor/hooks.json`, … |
| OpenCode plugins | `automation` | yes | `.opencode/plugins/**` for `.ts` / `.js` |

Install order (see [Installation pipeline](installation.md)): canonical copy first, then the adapter pass handles every installed `automation` for each selected harness whose layout supports it. An adapter that implements `domain.AutomationAdapter` renders the automation itself (OpenCode merges `mcp.servers` and `plugins` into `.opencode/opencode.json`); otherwise the installer calls `automation.Render(resource, layout.Harness)`.

## Not included in the default baseline

`catalog/baseline.yaml` lists everyday skills, agents, and rules. It does **not** include bundled automations such as:

| Catalog ID | Purpose |
|------------|---------|
| `mcp-servers` | Large MCP bundle (`catalog/mcp/automations/mcp-servers/`) |
| `hooks` | Hook JSON + helper scripts (`catalog/automation/hooks/automations/hooks/`) |
| `plugins` | OpenCode plugin sources (`catalog/automation/plugins/automations/plugins/`) |

Add them explicitly when you want them:

```bash
bagent init --harness cursor --yes     # choose the runtime first
bagent add mcp-servers --yes

bagent init --harness opencode --yes
bagent add hooks plugins --yes
```

`add` has no `--harness` flag: the harness list comes from the project config (`init --harness`). Markdown capabilities and MCP/hooks are independent.

## MCP servers

### How parsing works

For each `.json` file in the automation resource, `automation.Parse` looks for (a bundle has a single kind: if one resource mixes these keys, the last kind parsed wins and the other payload is dropped, so keep MCP and hooks in separate resources):

- `mcpServers`
- `servers`
- `mcp`

Entries become neutral `Server` values: command/args/env (stdio) or `url` (HTTP/SSE). Non-JSON files are kept in `Bundle.Extra` (see scripts below).

### Where they land

| Harness | Output path | Shape |
|---------|-------------|--------|
| `claude` | `.mcp.json` | `mcpServers` + remote `type` |
| `cursor` | `.cursor/mcp.json` | `mcpServers` |
| `gemini` | `.gemini/settings.json` | `mcpServers` (merged with hooks if both exist) |
| `codex` | `.codex/config.toml` | `[mcp_servers.NAME]` |
| `opencode` | `.opencode/opencode.json` | `mcp.servers` with `type: local` (`command` array) / `type: remote` (`url`) |

```mermaid
flowchart LR
  JSON[mcp-servers.json] --> PARSE[Parse → Bundle MCP]
  PARSE --> C[claude .mcp.json]
  PARSE --> U[cursor .cursor/mcp.json]
  PARSE --> O[.opencode/opencode.json]
```

Multiple automation resources can contribute to the same JSON file; the installer **deep-merges** objects before write.

### What you must still do

- Replace placeholder env vars (`YOUR_*_HERE`) and fix **absolute paths** in the seeded catalog (e.g. local-only MCP binaries).
- Fields that never enter the neutral `Server` model are **not** preserved across render — prefer simple stdio/URL definitions or extend `internal/automation` for exotic schemas.

## Hooks

### How parsing works

Hook JSON uses a top-level `hooks` object. Supported patterns include:

- **Claude / Codex style:** `{ "Event": [ { "matcher": "...", "hooks": [ { "command", "timeout" } ] } ] }`
- **Cursor style:** `{ "command", "matcher" }` inside event groups

Parsed hooks become `Bundle` entries with `event`, `matcher`, and `command` strings. Only JSON files participate in hook parsing; other files are stored as canonical assets.

### Where they land

| Harness | Output | Notes |
|---------|--------|--------|
| `claude` | `.claude/settings.json` | `hooks` key, Claude layout |
| `cursor` | `.cursor/hooks.json` | `version` + `hooks`; events mapped via `cursorEvents` |
| `gemini` | `.gemini/settings.json` | `hooks`; events mapped via `geminiEvents`; timeout → ms |
| `codex` | `.codex/hooks.json` | Claude-like hook groups |
| `opencode` | `.opencode/hooks/README.md` only | OpenCode runs hooks through **plugins**, not static hook JSON |

```mermaid
flowchart TD
  H[hooks.json] --> P[Parse hooks]
  P --> E{harness}
  E -->|claude| CS[.claude/settings.json]
  E -->|cursor| CH[.cursor/hooks.json]
  E -->|opencode| RD[README — use plugins]
```

### Event name mapping

Claude-style event names (`PreToolUse`, `Stop`, …) are translated for Cursor and Gemini where equivalents exist. **Unknown events are passed through unchanged** — they may be ignored by that harness.

Implementation: `cursorEvents` and `geminiEvents` in `internal/automation/automation.go`.

### Critical limitation: hook commands are opaque

Rendering **does not rewrite** `command` strings. Whatever is in the catalog JSON is copied into the harness config.

Implications:

1. Helper scripts (e.g. `hermes/*.py`) are installed to  
   `.agents/automations/hooks/hermes/...`  
   but hook JSON must invoke them with a **path that works from the project root** (or your shell). bagent will not automatically point hooks at `.agents/`.
2. The seeded `hooks` resource imports **ECC / Claude plugin** layouts (`node scripts/hooks/...`, plugin root resolution). Those commands assume directories that **do not exist** in a minimal bagent-only project unless you align paths or simplify hooks.
3. For new projects, prefer **short commands** that call scripts under `.agents/automations/<id>/`, or maintain a thin wrapper in your repo.

## Custom scripts and plugins

Every path in `manifest.files` is copied by the installer to:

```text
.agents/automations/<id>/<relative-path>
```

`automation.Render` additionally emits harness-specific outputs based on file kind (`renderPlugin` when the bundle is not classified as MCP or hook-only):

| File type | Harness | Extra output |
|-----------|---------|----------------|
| `.ts`, `.js` | `opencode` | `.opencode/plugins/<same-relative-path>` plus a `plugins` entry in `.opencode/opencode.json` |
| `.md` | any | stays under `.agents/automations/<id>/` (documentation) |
| `.py`, shell, other | any | canonical tree only — **no** automatic placement in `.cursor/` etc. |

If the harness is known but has no native representation for this automation kind, render may add:

```text
.agents/automations/<id>/README.md
```

explaining that the automation is preserved in the catalog but not projected for that harness.

```mermaid
flowchart TB
  MF[manifest.files] --> INS[installer → .agents/automations/id/]
  MF --> REN[renderPlugin]
  REN -->|opencode + TS/JS| OP[.opencode/plugins/]
  REN -->|other harnesses| NOTE[README stub optional]
```

**OpenCode:** use `bagent add plugins --harness opencode` when you need the TypeScript plugin runtime; pair with hook-related docs in `.opencode/hooks/README.md` for the `hooks` automation.

## Authoring a new automation resource

1. Create `catalog/.../automations/<id>/` with `manifest.yaml` (`type: automation`).
2. List every file in `manifest.files` (JSON for MCP/hooks, plus scripts/assets).
3. Declare `compatibility.harnesses` with realistic `strategy` (`native` / `degraded` / `unsupported`).
4. Validate: `bagent validate --catalog <dir>`.
5. Install in a test project: `bagent add <id> --harness <name> --yes`, then `bagent doctor`.

Minimal MCP example (single file):

```json
{
  "mcpServers": {
    "my-tool": {
      "command": "npx",
      "args": ["-y", "my-mcp-package"],
      "description": "Example stdio MCP"
    }
  }
}
```

Hook commands should reference paths valid **after** install, for example:

```json
{
  "hooks": {
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": ".agents/automations/my-hooks/scripts/check.sh"
          }
        ]
      }
    ]
  }
}
```

(Adjust executable bit and shebang on your OS.)

## Capability matrix (summary)

| Capability | Supported? | Notes |
|------------|------------|--------|
| Custom stdio / URL MCP | Yes | `add mcp-servers` or your own automation |
| MCP env and args | Yes | Normalized; merge across resources |
| Hooks for Claude / Cursor / Gemini / Codex | Yes | JSON → native configs |
| Hooks for OpenCode | Via plugins | `plugins` automation + `opencode` harness; not `hooks.json` alone |
| Python/shell hook scripts | Stored, manual wiring | Canonical under `.agents/`; fix `command` paths |
| ECC-style plugin bootstrap hooks | Fragile after import | Often need path/plugin customization |
| Exotic per-harness MCP fields | Partial | May be lost in parse/render |
| Skills replacing MCP/hooks | No | Different resource type and code path |

## Implementation reference

| Piece | Location |
|-------|----------|
| Parse / render | `internal/automation/automation.go` |
| Called from installer | `internal/installer/installer.go` → `renderAdapters` |
| Tests | `internal/automation/automation_test.go` |
| Seeded examples | `catalog/mcp/.../mcp-servers`, `catalog/automation/hooks/...`, `catalog/automation/plugins/...` |

For adapter wiring, see [Harness adapters](adapters.md).

## Related reading

- [Data model](data-model.md) — `automation` type and manifests
- [Harness adapters](adapters.md) — render pass and JSON merge
- [Catalog](catalog.md) — directory layout
- [CLI & UX](cli.md) — `add`, `--harness`