# OpenCode V2 — Discovery and File Loading Reference

Comprehensive reference for how OpenCode V2 discovers, loads, merges, and reads
configuration files, agents, commands, skills, instructions, policies, plugins,
providers, MCP servers, references, and other project-specific resources.

> **Version:** OpenCode V2  
> **Source of truth:** <https://opencode.ai/docs/>  
> **Config schema:** <https://opencode.ai/config.json>

---

## 1. Configuration Discovery — `opencode.json(c)`

OpenCode configuration uses **JSON or JSONC** (JSON with comments). It is
discovered by walking **from the current directory up to the filesystem root**.
At each directory level, OpenCode looks for:

1. A direct config file: `<dir>/opencode.json` or `<dir>/opencode.jsonc`
2. A nested config file: `<dir>/.opencode/opencode.json` or
   `<dir>/.opencode/opencode.jsonc`

### Merge order

Configuration is merged in **lowest-to-highest precedence**:

1. System directory (`/etc/opencode/opencode.json`, macOS `/Library/...`,
   Windows `%ProgramData%\opencode\opencode.json`)
2. Global config (`~/.config/opencode/opencode.json(c)`)
3. Direct `opencode.json(c)` files, farthest directory → closest directory
4. `.opencode/opencode.json(c)` files, farthest directory → closest directory
5. Managed configuration (macOS MDM, Windows registry Group Policy) — **highest**

Key rule: **every `.opencode/` config overrides every direct config**, and both
override global config. Non-conflicting settings are preserved; conflicting
scalar values are replaced by the higher-precedence source.

### Discovery example

Starting OpenCode from `/home/user/projects/acme/packages/web`:

```
/etc/opencode/opencode.json
~/.config/opencode/opencode.json

/home/user/projects/acme/
├── opencode.json          ← direct config (repo root)
└── packages/
    └── web/
        ├── opencode.json  ← direct config (closer)
        └── src/
```

Applied precedence (low → high):

1. `~/.config/opencode/opencode.json`
2. `/home/user/projects/acme/opencode.json`
3. `/home/user/projects/acme/packages/web/opencode.json`
4. System `/etc/opencode/opencode.json` (overrides all user/project settings)

### Where each config file can live

| Scope | File locations |
|-------|---------------|
| System (all users) | `/etc/opencode/opencode.json(c)` (Linux), `/Library/Application Support/opencode/` (macOS), `%ProgramData%\opencode\opencode.json(c)` (Windows) |
| Global (per user) | `~/.config/opencode/opencode.json(c)` |
| Project (direct) | `<project>/opencode.json(c)` |
| Project (nested) | `<project>/.opencode/opencode.json(c)` |

### Environment variables affecting config loading

| Variable | Effect |
|----------|--------|
| `OPENCODE_DISABLE_PROJECT_CONFIG=1` | Skips project `AGENTS.md` discovery; relative `instructions` entries resolve against the global config directory. Global `AGENTS.md` is still loaded. |
| `OPENCODE_DISABLE_CLAUDE_CODE=1` | Skips every `CLAUDE.md` and also skips `.claude` skills. |
| `OPENCODE_DISABLE_CLAUDE_CODE_PROMPT=1` | Skips every `CLAUDE.md` only (`.claude` skills still load). |

### Config reload

Config changes apply **live without a restart**. OpenCode watches config files
and reloads agents, commands, skills, MCP servers, and plugins on save. Run
`/reload` to force a full reload.

### Variable substitution

Inside any config JSON string, OpenCode supports:

- `{env:VARIABLE_NAME}` — substituted from environment variables. If unset,
  replaced with empty string.
- `{file:path/to/file}` — substituted with file contents. Path is relative to
  the config file directory, or absolute, or `~/` for home. Missing file →
  empty string.

Useful for keeping API keys and secrets out of config files.

---

## 2. Agents Discovery

Agents combine a system prompt, model preference, permissions, and display
details into a named assistant profile.

### File-based agents (Markdown)

**Locations:**

- Global: `~/.config/opencode/agents/<name>.md`
- Project: `.opencode/agents/<name>.md`

**Discovery:**
- Project `.opencode/agents/` directories are discovered from the current
  directory up to the filesystem root.
- Nested paths become part of the agent ID:
  `.opencode/agents/team/reviewer.md` → agent ID `team/reviewer`
- A frontmatter `name` field overrides the path-derived ID.
- The Markdown body becomes the agent's `system` prompt.
- YAML frontmatter accepts: `description`, `mode`, `model`, `permissions`,
  `steps`, `hidden`, `color`, `disabled`, `request`, and `name`.

### JSON-based agents

Defined under the `agents` key in any `opencode.json(c)`:

```jsonc
{
  "agents": {
    "reviewer": {
      "description": "Reviews current changes",
      "mode": "subagent",
      "system": "Report findings in severity order.",
      "permissions": [
        { "action": "edit", "resource": "*", "effect": "deny" }
      ]
    }
  }
}
```

### Built-in agents

| Agent ID | Mode | Purpose |
|----------|------|---------|
| `build` | `primary` | Default coding agent |
| `plan` | `primary` | Explores and plans without editing normal project files |
| `general` | `subagent` | Research and multi-step work |
| `explore` | `subagent` | Searches and reads code or web sources |

Hidden agents (`compaction`, `title`, `summary`) perform maintenance and cannot
be selected directly. V2 has no built-in `scout` agent.

### Selection

Set `default_agent` in config. The selected default must exist, be visible, and
support primary use; otherwise OpenCode falls back to `build`, then the first
visible primary-capable agent. Changing `default_agent` does not replace the
agent stored on an existing session.

### Modes

- `primary` — runs as the main agent for a session (default for new custom agents)
- `subagent` — runs only in a child session via the `subagent` tool
- `all` — runs either as primary or subagent

### Merging

Agent definitions merge in configuration order. Later scalar values replace
earlier values; request maps merge by key; permission rules append. Global
`permissions` apply before agent-specific rules, so later agent rules can
refine them.

### Overriding built-ins

Override a built-in by using the same ID in config:

```jsonc
{ "agents": { "build": { "permissions": [...] } } }
```

---

## 3. Commands Discovery

Commands are reusable slash commands defined as prompt templates.

### File-based commands (Markdown)

**Locations:**

- Global: `~/.config/opencode/commands/<name>.md`
- Project: `.opencode/commands/<name>.md`

**Discovery:**
- Only `.md` files are discovered.
- Nested paths become command names with `/` separators:
  `.opencode/commands/team/review.md` → invoked as `/team/review`
- The legacy singular directory `command/` is also discovered, but `commands/`
  is preferred for new files.
- YAML frontmatter (`description`, `agent`, `model`, `subagent`, `subtask`)
  provides metadata; the trimmed Markdown body is the prompt template.
- Template placeholders: `$ARGUMENTS` (full argument string), `$1`, `$2`, …`
  (positional arguments). Missing positions become empty strings.
- Shell blocks: `` !`command` `` — output inserted before the prompt is
  submitted. Runs with the configured shell in the active project location.

### JSON-based commands

Defined under the `commands` key in `opencode.json(c)`. Each command requires a
`template`:

```jsonc
{
  "commands": {
    "review": {
      "description": "Review code for correctness",
      "template": "Review $ARGUMENTS. Report bugs first."
    }
  }
}
```

### Fields

| Field | Required | Behavior |
|-------|----------|----------|
| `template` | JSON only | Prompt template (Markdown gets this from file body) |
| `description` | No | Text shown in command lists and discovery |
| `agent` | No | Agent selected when the command runs |
| `model` | No | Model override (`provider/model` or `provider/model#variant`) |
| `subagent` | No | `true` runs in background child session; `false` forces current session |
| `subtask` | No | Deprecated alias for `subagent` |

### Precedence

Markdown and JSON commands share one registry. Later sources replace earlier
commands with the same name. Global → project → nearer project sources override
farther ones. A custom definition can replace an earlier built-in command.
OpenCode reloads command files automatically on save.

### Execution

Commands expand arguments and shell blocks before submitting a durable user
prompt. They run in the current session by default. Model selection:

1. Command `model` overrides everything.
2. Otherwise, the selected command agent's configured model overrides the
   session model.
3. Otherwise, the current session model remains active.

`subagent: true` runs in a background child session; the parent stays available.

---

## 4. Skills Discovery

Skills give agents reusable instructions for a specific task. Advertised to the
model when relevant; loaded on demand via the `skill` tool.

### Discovery locations (in precedence order, low → high)

| # | Scope | Sources |
|---|-------|---------|
| 1 | Built-in skills | OpenCode's built-in skill set |
| 2 | Global compatibility | `~/.claude/skills`, then `~/.agents/skills` |
| 3 | Project compatibility | `.claude/skills`, `.agents/skills` (farthest ancestor → current dir) |
| 4 | Global | `~/.config/opencode/skills` |
| 5 | Project | `.opencode/skills` (farthest ancestor → current dir) |
| 6 | Explicit config | `skills` array entries in config, in config priority and array order |

### File forms

Each source can contain either form:

```
skills/
├── review.md                          → flat skill, ID: review
└── git-release/
    └── SKILL.md                       → directory skill, ID: git-release
```

- Markdown files at the source root (`skills/review.md`) → ID is the filename
  without `.md`.
- Files named exactly `SKILL.md` nested in grouping directories → ID is the
  directory name containing it.
- A directory containing `SKILL.md` is one skill; OpenCode does not search
  inside it for more skills.
- Hidden files/directories and `node_modules` are skipped.
- Search stops six directories below the source root.

### Extra sources via config

```jsonc
{
  "skills": [
    "./team-skills",
    "~/shared/opencode-skills",
    "/opt/company-skills",
    "https://example.com/opencode/skills/"
  ]
}
```

| Value | Resolution |
|-------|------------|
| Relative path | From the active OpenCode working directory |
| `~/` path | From the current user's home directory |
| Absolute path | Used as written |
| `http://` / `https://` URL | Loaded as an HTTP catalog |

`skills` arrays are **combined** rather than replaced.

### HTTP catalogs

A catalog is a base URL with an `index.json`:

```json
{
  "skills": [
    {
      "name": "git-release",
      "version": "3",
      "files": ["git-release.md", "references/release-policy.md"]
    }
  ]
}
```

Files are downloaded from `<base-url>/git-release/<file>`. Paths must be safe,
relative, and same-origin. Each entry must include `SKILL.md` or `<name>.md`.
Increment `version` when files change so OpenCode refreshes its cache.

### Frontmatter

```markdown
---
name: Git Release
description: Prepare a repository release
metadata:
  opencode/autoinvoke: false
---
```

| Field | Behavior |
|-------|----------|
| `name` | Display name; defaults to path-derived ID |
| `description` | Summary used to show the skill to the model. Skills without one are not advertised. |
| `metadata.opencode/autoinvoke: false` | Omits the skill from the model's available list (still loadable by ID) |
| `disable-model-invoke: true` | Same effect as `opencode/autoinvoke: false` |

When both are set, `opencode/autoinvoke` wins. Frontmatter `name` is only a
display label — IDs are exact and case-sensitive.

### IDs

| File | ID |
|------|----|
| `<source>/git-release.md` | `git-release` |
| `<source>/git-release/SKILL.md` | `git-release` |
| `<source>/teams/release/SKILL.md` | `release` |

### Loading

At each model step, OpenCode lists permitted skills that have a description and
do not set `opencode/autoinvoke: false`. The model loads a skill by calling the
`skill` tool with its exact ID. OpenCode:

1. Selects the current definition for that ID.
2. Checks the selected agent's `skill` permission.
3. Adds the Markdown body (without frontmatter) to the conversation.
4. Provides the skill's base directory and a sample of up to ten supporting
   file paths.

Supporting file contents are **not** loaded automatically; the agent reads them
when the skill directs. Flat Markdown skills do not receive a neighboring file
list.

### Permissions

Use the `skill` action with the skill ID as resource:

```jsonc
{
  "permissions": [
    { "action": "skill", "resource": "*", "effect": "allow" },
    { "action": "skill", "resource": "internal-*", "effect": "deny" },
    { "action": "skill", "resource": "experimental-*", "effect": "ask" }
  ]
}
```

- `allow` — advertises and loads without approval
- `ask` — advertises and asks before loading
- `deny` — hides from the model and rejects loading

Rules under `agents.<id>.permissions` run after every top-level rule. MCP
skills appear as `<server>:<skill>` (e.g. `team:deploy`).

---

## 5. Instructions Discovery

Instructions give OpenCode persistent project guidance (build commands,
architecture notes, code conventions, verification requirements).

### `AGENTS.md` discovery

**Locations:**
- Global: `~/.config/opencode/AGENTS.md`
- Project: `AGENTS.md` in the workspace directory and every parent toward the
  home directory (stops at project root for workspaces outside home)

**Loading order:**
```
~/.config/opencode/AGENTS.md
packages/web/AGENTS.md     ← nearest-first within project
packages/AGENTS.md
AGENTS.md                  ← project root
```

Global file is loaded first, then every project `AGENTS.md` from current
workspace toward root. They are combined (not overridden). Nested `AGENTS.md`
files discovered later are added to session history in discovery order.

### `CLAUDE.md` fallback

In any directory without an `AGENTS.md`, OpenCode reads `CLAUDE.md` instead.
Without a global `~/.config/opencode/AGENTS.md`, it reads
`~/.claude/CLAUDE.md`. A directory's `AGENTS.md` always wins over its
`CLAUDE.md` (a symlink between the two loads once).

### Nested discovery

Instruction files below the workspace are discovered as the agent explores.
Reading a file or listing a directory loads any `AGENTS.md` files between that
target and the workspace. Nested files are loaded nearest-first and
deduplicated while their instruction entry remains in model-visible history.

Edits to a nested file are not detected automatically after it loads — start a
new session when updated text must apply immediately.

### Configured instructions

Use the `instructions` array in `opencode.json(c)` to add files, glob patterns,
or HTTP(S) URLs alongside discovered `AGENTS.md` files:

```jsonc
{
  "instructions": [
    "CONTRIBUTING.md",
    "docs/guidelines/*.md",
    "~/rules/opencode.md",
    "https://example.com/instructions.md"
  ]
}
```

Configured instructions load **after** `AGENTS.md` files, in listed order.
Entries from every config document are combined.

| Entry | Resolution |
|-------|------------|
| Relative path or glob | Searched in each directory from workspace up to project root |
| `~/` path | Resolved from home directory |
| Absolute path | Used as written; filename may be a glob |
| `http://` / `https://` | Fetched when config loads (5-second timeout) |

Local files update like `AGENTS.md` when they change. Missing files are skipped.

### Ordering in a session

1. Agent or provider system prompt
2. Code Mode tool guidance (when enabled)
3. MCP server, reference, and skill guidance
4. Global and project `AGENTS.md` files, then configured instructions
5. Built-in date and environment context
6. Session-specific instruction entries (via API)

---

## 6. Policies Discovery

Policies decide whether OpenCode may perform an action on a named resource.
Binary allow/deny; never prompt; only tighten what permissions/providers allow.

### Location

Authored under `policies` in any `opencode.json(c)`. Also delivered by a
connected OpenCode Console workspace.

Earlier releases read `experimental.policies`; that key still works and merges
into `policies`.

### Precedence (reversed from settings)

Ordinary settings let the nearest configuration win. **Policies reverse that:**
statements from broader configuration are evaluated later, so they override
narrower ones.

| Authority | Source |
|-----------|--------|
| 1 (highest) | MDM / Group Policy (macOS managed preferences, Windows registry) |
| 2 | System `opencode.json(c)` (`/etc/opencode`, etc.) |
| 3 | Connected OpenCode Console workspace |
| 4 | Global `~/.config/opencode/opencode.json(c)` |
| 5 | Direct `opencode.json(c)`; outer directories beat inner ones |
| 6 (lowest) | `.opencode/opencode.json(c)`; outer directories beat inner ones |

A repository cannot re-enable a provider denied globally. Within one file,
statements keep their written order; last matching statement wins.

### Actions

| Action | Resource |
|--------|----------|
| `provider.use` | Provider ID (`anthropic`, `openai`, `opencode`, custom) |
| `tool.use` | `<action>:<value>` (e.g. `shell:git push *`) |
| `integration.connect` | Integration ID |
| `integration.use` | `<integration>#<account>` |
| `mcp.use` | MCP server name |
| `skill.use` | Skill ID |
| `plugin.use` | Package name or absolute path |
| `websearch.use` | Provider ID |
| `experimental.server.pair` | `*` |

### Console policies

A Console workspace compiles its Providers and Tools policies into regular
`policies` statements, merged like a config file ranking below managed
preferences and system file but above global/project. An organization `deny`
cannot be lifted by a repository or user `allow`.

---

## 7. Permissions Discovery

Permissions are per-agent tool rules (`allow`, `deny`, `ask`) that operate on
matching resources.

### Locations

- Global: `permissions` array in `~/.config/opencode/opencode.json(c)`
- Project: `permissions` array in project `opencode.json(c)`
- Agent-specific: `agents.<id>.permissions` in config or agent Markdown frontmatter

### Order

Global `permissions` apply before agent-specific rules. The last matching rule
wins. Put broad rules before exceptions. Rules under
`agents.<id>.permissions` run after every top-level rule, including managed
ones.

### Common actions

| Action | Covers |
|--------|--------|
| `shell` | Shell commands |
| `edit` | Edit, write, patch tools |
| `subagent` | Child agents |
| `read`, `glob`, `grep` | Local discovery tools |
| `webfetch`, `websearch` | Web tools |
| `skill` | Skill loading |

For `read`, `edit`, `external_directory` resources, `~` and `$HOME` are
expanded. Shell resources remain raw command text.

---

## 8. MCP Servers Discovery

### Location

Configured under `mcp.servers` in any `opencode.json(c)`:

```jsonc
{
  "mcp": {
    "servers": {
      "playwright": {
        "type": "local",
        "command": ["bunx", "@playwright/mcp"]
      }
    }
  }
}
```

Remote servers use OAuth by default. If `mcp list` shows a server needs auth,
the user runs `/mcps`, selects it, and signs in. Do not run `opencode mcp auth`
through the shell (interactive auth link can be hidden).

For header-based auth, use `{env:MCP_API_KEY}` instead of inline secrets.

### Additional sources

MCP servers can also come from:
- A connected OpenCode Console workspace (delivered as integration config)
- Environment variables / saved accounts

### Precedence

Global `mcp.timeout` values apply to servers defined in config files; each
server's `timeout` overrides them.

---

## 9. Providers Discovery

Providers are configured under `providers` in `opencode.json(c)`:

```jsonc
{
  "providers": {
    "openai": {
      "settings": { "apiKey": "{env:OPENAI_API_KEY}" },
      "models": {
        "gpt-6.1-sol-custom": {
          "modelID": "gpt-6.1-sol",
          "name": "GPT-6.1 Sol Custom"
        }
      }
    }
  }
}
```

Providers can also come from:
- Catalog data
- Environment variables (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, etc.)
- Saved accounts
- Built-in plugins
- A connected OpenCode Console workspace

Provider `settings.transport: "websocket"` selects WebSocket transport.

Model configuration supports `provider/model` or `provider/model#variant`
format, and expanded JSON form with `providerID`, `model`, `variant`.

---

## 10. Plugins Discovery

Plugins load from packages or local plugin directories:

```jsonc
{
  "plugins": [
    "opencode-example-plugin",
    { "package": "./plugins/local", "options": { "enabled": true } }
  ]
}
```

Plugins cover hooks, transforms, tools, plugin context, and package entrypoints.
CLI plugins extend the TUI; RPC enables custom methods and events.

The Console plugin and policy plugin cannot be disabled from `plugins`.

---

## 11. References Discovery

References make local directories or Git repositories available as named
supporting context:

```jsonc
{
  "references": {
    "docs": {
      "path": "../product-docs",
      "description": "Product behavior and terminology"
    },
    "effect": {
      "repository": "Effect-TS/effect",
      "branch": "main"
    }
  }
}
```

See the references guide for shorthand, visibility, and path resolution.

---

## 12. Other Config-Driven Discovery

| Setting | Location | Purpose |
|---------|----------|---------|
| `model` | `opencode.json(c)` | Default model in `provider/model` format |
| `default_agent` | `opencode.json(c)` | Primary agent when none selected |
| `shell` | `opencode.json(c)` | Shell used by terminal and shell tools |
| `watcher.ignore` | `opencode.json(c)` | Files/dirs that should not trigger filesystem updates |
| `snapshots` | `opencode.json(c)` | Enable/disable filesystem snapshots for undo/revert |
| `formatter` | `opencode.json(c)` | Format files after write/edit/patch |
| `media.image` | `opencode.json(c)` | Image resize/reject limits for `read` tool |
| `tool_output` | `opencode.json(c)` | Max lines/bytes retained from tool results |
| `websearch.provider` | `opencode.json(c)` | Web search provider selection |
| `compaction` | `opencode.json(c)` | Automatic context compaction settings |
| `warming` | `opencode.json(c)` | Keep model sessions warm |
| `worktree.directory` | `opencode.json(c)` | Parent directory for new local worktrees |
| `experimental` | `opencode.json(c)` | Todo, subagent_depth, image_generate, location_idle_timeout, deprecated policies |
| `update` | `opencode.json(c)` (global only) | `disable`, `notify`, or `auto` |
| `username` | `opencode.json(c)` | Username (accepted but not displayed) |

### `watcher`

```jsonc
{ "watcher": { "ignore": ["dist/**", "coverage/**"] } }
```

### `snapshots`

```jsonc
{ "snapshots": false }
```

### `formatter`

```jsonc
{ "formatter": true }
```

### `media`

```jsonc
{
  "media": {
    "image": {
      "auto_resize": true,
      "max_width": 2000,
      "max_height": 2000,
      "max_base64_bytes": 5242880
    }
  }
}
```

### `tool_output`

```jsonc
{ "tool_output": { "max_lines": 2000, "max_bytes": 51200 } }
```

### `compaction`

```jsonc
{
  "compaction": {
    "auto": true,
    "keep": { "tokens": 15000 },
    "buffer": "15%"
  }
}
```

### `warming`

```jsonc
{
  "warming": {
    "prompt": "Do not perform any work. Reply with exactly: OK",
    "interval": "auto",
    "duration": "30 minutes"
  }
}
```

---

## 13. System-Wide and Managed Configuration

### System directory (all users)

| Platform | Directory |
|----------|-----------|
| Linux | `/etc/opencode/` |
| macOS | `/Library/Application Support/opencode/` |
| Windows | `%ProgramData%\opencode\` |

Besides `opencode.json(c)`, the system directory loads `agents/`,
`commands/`, `skills/`, and `plugins/` for every user on the machine:

```
/etc/opencode/
├── opencode.json
├── agents/review.md
├── commands/release.md
└── skills/deploy/SKILL.md
```

### Managed preferences (macOS)

OpenCode reads managed preferences deployed by MDM tools for the
`ai.opencode.managed` domain:

```
/Library/Managed Preferences/<user>/ai.opencode.managed.plist
/Library/Managed Preferences/ai.opencode.managed.plist
```

### Managed preferences (Windows)

OpenCode reads the `Config` string value of the
`HKLM\SOFTWARE\Policies\opencode` registry key (Intune/Group Policy,
administrators only):

```cmd
reg add HKLM\SOFTWARE\Policies\opencode /v Config /t REG_SZ /d "{\"share\":\"disabled\"}" /f
```

Managed settings have the **highest precedence** — users and projects cannot
override values they set. Managed preferences and the registry key override
the system directory. Settings alone cannot stop users from adding providers,
MCP servers, agents, or plugins; use policies in managed configuration to
enforce restrictions.

---

## 14. What OpenCode Does NOT Auto-Discover

| Directory/File | Discovered? | Notes |
|----------------|-------------|-------|
| `.agents/` (bare) | **No** | Only `.agents/skills/` is read (as a skills compatibility location) |
| `.claude/` (bare) | **No** | Only `.claude/skills/` is read (as a skills compatibility location) |
| `.rules/` | **No** | No `rules` directory discovery exists in V2 |
| `CLAUDE.md` | **Yes** | Fallback when no `AGENTS.md` in a directory |
| `AGENTS.md` | **Yes** | Global and project-wide instruction discovery |
| `.opencode/agents/` | **Yes** | File-based agents |
| `.opencode/commands/` | **No** → **Yes** | File-based commands (note: `.opencode/commands/`, not `.opencode/command/` preferred) |
| `.opencode/skills/` | **Yes** | File-based skills |
| `.opencode/opencode.json(c)` | **Yes** | Project config (nested form) |
| `opencode.json(c)` (direct) | **Yes** | Project config (direct form) |

Rule-like behavior is handled through `policies` (binary allow/deny) and
`permissions` (per-agent allow/deny/ask) in `opencode.json(c)`, plus
`instructions`/`AGENTS.md` for guidance — not through a `.rules/` directory.

---

## 15. Full Discovery Precedence Summary

### For settings (nearest wins)

```
System /etc/opencode
  ↑
Global ~/.config/opencode
  ↑
Project direct opencode.json(c) (farthest → closest)
  ↑
Project .opencode/opencode.json(c) (farthest → closest)  ← highest user/project
  ↑
Managed (MDM / registry)  ← absolute highest
```

### For policies (broadest wins — reversed)

```
Managed (MDM / registry)  ← highest
  ↑
System /etc/opencode
  ↑
Connected OpenCode Console workspace
  ↑
Global ~/.config/opencode
  ↑
Project direct opencode.json(c) (outer → inner)
  ↑
Project .opencode/opencode.json(c) (outer → inner)  ← lowest
```

### For agents/commands/skills (later source replaces earlier ID)

```
Built-in
  ↓
Global compatibility (.claude/skills, .agents/skills)
  ↓
Project compatibility (.claude/skills, .agents/skills, farthest → closest)
  ↓
Global ~/.config/opencode/<type>/
  ↓
Project .opencode/<type>/ (farthest → closest)
  ↓
Explicit config entries (skills array, agents/commands maps)
```

---

## 16. Live Reload and Caching

- Config file changes are watched and reloaded automatically (agents,
  commands, skills, MCP servers, plugins).
- `AGENTS.md` edits during a session are detected before the next model
  request; an instruction update is injected.
- Nested `AGENTS.md` edits are **not** detected after loading — start a new
  session for immediate effect.
- HTTP skill catalogs are cached; increment `version` in `index.json` to
  refresh.
- Run `/reload` to force a full reload of all configuration.

---

*End of reference. Save this file as `opencode-discovery.md` in your project
or notes directory.*
