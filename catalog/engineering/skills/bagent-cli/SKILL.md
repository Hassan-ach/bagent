# bagent-cli

Install, find, load, update, and remove coding-agent capabilities with the **bagent** CLI (alias `bgt`). Trigger on: "bagent", "bgt", "personal catalog", "agent catalog", "load a skill from GitHub", "remove a skill", "sync my agents", "doctor my project".

bagent defines capabilities once in a **catalog** (`catalog/<category>/<type>/<id>/` with `manifest.yaml`) and installs them per project: canonical copies under `.agents/`, harness-native files (`.opencode/`, `.claude/`, `.cursor/`, …), and `AGENTS.md` for Claude Code, Cursor, OpenCode, Codex, and Gemini.

## Install

```bash
# Linux, macOS
curl -fsSL https://raw.githubusercontent.com/Hassan-ach/bagent/main/install.sh | sh
# Windows, in PowerShell
irm https://raw.githubusercontent.com/Hassan-ach/bagent/main/install.ps1 | iex
```

In a terminal the installer asks whether to install the catalog and this skill. From an agent or CI, answer with options: `curl -fsSL <url> | sh -s -- --yes` installs both, `--no-catalog` and `--no-skill` leave one out. It writes the config file that points at the catalog. Running it again updates and keeps what the user added.

From source (needs Go 1.23+):

```bash
git clone https://github.com/Hassan-ach/bagent
cd bagent
make install        # bagent and bgt in ~/.local/bin
bagent config set-catalog "$PWD/catalog"
bagent --version
```

## Configure the catalog

The installer puts the catalog in `~/.local/share/bagent/catalog` (`%LOCALAPPDATA%\bagent\catalog` on Windows). To use another one, for example a personal fork where you control versions:

```bash
git clone https://github.com/Hassan-ach/bagent ~/my-bagent-catalog
bagent config set-catalog ~/my-bagent-catalog/catalog

bagent config show   # --json for machine-readable output
```

`bagent config show` prints the config file path, which `BAGENT_CONFIG` overrides. Resolution: `--catalog` → `BAGENT_CATALOG` → config → `<project>/catalog` if it exists → the shared catalog above. The project tree (`.agents/`, including resources fetched with `fetch --to project`) is then layered on top and wins on duplicate IDs for `Get`/`List` (`Search` keeps the best-scoring copy). Only local paths are resolved today (`github:`/`git:` stored but not yet resolved).

## Dashboard

`bagent` without a command opens a full-screen dashboard for people (choose harnesses, compose, search the catalog, review the plan, create profiles). Agents should use the commands below: without a terminal, `bagent` prints the help.

## Set up an existing project

If the project already exists, read the code first to figure out what bagent setup it needs, then ask clarifying questions before running `init`.

**1. Read the project** — inspect the language, build system, test setup, and any existing agent config:

```bash
# language / build
ls *.go go.mod  Cargo.toml  pom.xml  build.gradle  package.json  requirements.txt  setup.py
# tests
ls tests/  test/  __tests__  *.test.*  *_test.go
# existing agent config
ls .agents/  AGENTS.md  .claude/  .cursor/  .opencode/  .mcp.json  .gemini/
# catalog if vendored
ls catalog/
```

Detect from what you find:
- Language → `--language` (go, rust, java, typescript, python, ...)
- Test style → `--strategy` (tdd, security-first, ...)
- Where agents run → `--harness` (opencode, cursor, claude, codex, gemini, or `agentsmd` for the AGENTS.md entrypoint; repeat for several clients; re-running `init` merges them with the configured list)
- Existing `.agents/` or vendor catalog → point `--catalog` at it or merge it in

**2. Ask clarifying questions** — confirm with the user before applying:

- What language is the project, and which files prove it?
- Which test strategy do you want (`--strategy tdd`, `security-first`, ...), or none?
- Which harness do agents run in (`--harness opencode`, `cursor`, `claude`, `codex`, `gemini`)? Repeat `--harness` for several; each adapter writes only its own files. `agentsmd` (the AGENTS.md routing index) is appended automatically unless you pass `--no-agents-md`.
- Which profile do you want (`--profile go-backend`, `pstack`, ...)? Run `bagent profile list` first and pick one, or skip for a custom set.
- Base skills: which resource IDs should always be installed (e.g. `code-review`, `common-testing`, `error-handling`)? Pass them as `--resource <id>`.
- Any skills to exclude (`--exclude <id>`)?
- Skip baseline (`--no-baseline`)? Skip every instructions entrypoint such as AGENTS.md/CLAUDE.md (`--no-agents-md`)? Skip detection (`--no-detect`)?
- Create a personal catalog fork first, or use the shipped catalog?

**3. Initialize** — run `init` with the confirmed choices, preview first (no `--yes`) unless the user confirms:

```bash
cd ~/my-project
bagent init --language go --strategy tdd --harness opencode --profile go-backend --resource code-review --yes
bagent init --language rust --strategy security-first --harness cursor --no-baseline --yes
```

Then review `.agents/config.yaml`, `.agents/bagent.lock.json`, and `AGENTS.md`, and run `bagent doctor --json` to verify nothing is missing.

## Find skills

```bash
bagent search <query>              # ranked fuzzy match
bagent browse                      # category-grouped listing
bagent browse --search <query>     # filtered live picker
bagent search --type skill         # filter by type
bagent search --category devops    # filter by category
bagent search --tag testing        # filter by tag
bagent list                        # installed resources in current project
bagent list --json
```

Public ecosystem (separate from bagent's catalog): `npx skills find <query>`, `npx skills add <package>` — see `@find-skills`.

## Load from a GitHub repo (bagent fetch)

```bash
bagent fetch https://github.com/owner/repo
bagent fetch https://github.com/owner/repo/tree/main/skills --ref main
bagent fetch git@github.com:owner/repo.git
```

Non-interactive:
- `--ref <branch|tag|commit>`  pin a revision
- `--refresh`  re-fetch (clear cache)
- `--to catalog|project`  destination (default catalog)
- `--type <type>`  only import these types (repeatable/comma-separated; skill, agent, command, rule, workflow, automation; singular or plural)
- `--category <name>`  catalog category (default general)
- `--yes`  apply without prompting (selects all, keeping the detected type for ambiguous findings)
- `--no-tui`  numbered prompts

Interactive fetch narrows by type first (all detected types are preselected), then picks findings. A finding whose type is only a heuristic guess (for example a loose `scripts/` file) asks you to confirm its type. Catalog destination adds to the shared catalog (pick/create a category); project destination keeps `manifest.yaml` + `source.yaml` beside the installed copies in `.agents/<plural>/<id>` and re-renders the harness outputs (requires an initialized workspace). Imported resources record provenance in `source.yaml`.

## Install into a project

```bash
cd ~/my-project
bagent init --language go --strategy tdd --harness opencode --yes
bagent init --profile go-backend --harness cursor --yes
bagent init --resource golang-patterns --harness opencode --yes

# Add a single skill (+ dependencies resolved automatically)
bagent add deployment-patterns
bagent add code-review --yes
bagent add --search review   # picker filtered by "review"

bagent list                  # table: id, version, type, category, direct
bagent list --json
```

Mutating commands (`init`, `add`, `remove`, `update`, `sync`) preview by default; pass `--yes` to apply. With explicit IDs, `add`/`remove` print the preview instead of the TUI prompt. `list` (without the `--search` picker) and `doctor` are read-only. Use `--interactive` to force numbered prompts when stdin is not a TTY.

## Install a skill globally (~/.agents/skills)

Copy catalog skills to the global agent skills directory so every project can
load them (OpenCode reads `~/.agents/skills`):

```bash
bagent skill install                      # installs bagent-cli
bagent skill install stacked-delivery      # any catalog skill ID
bagent skill install --dest /opt/skills    # override the destination
bagent skill install --force              # overwrite files whose content differs
bagent skill install --dest ~/.claude/skills   # where Claude Code looks
```

Re-running is idempotent; identical files are skipped. `--json` reports `id`,
`dest`, `files`, and `changed` per skill.

## Keep current

```bash
bagent update                # preview version changes vs lockfile
bagent update <id>           # specific resource
bagent update --yes          # apply upgrades

bagent sync                  # reconcile config vs lockfile vs disk
bagent sync --yes            # apply adds/removes/version mismatches
```

## Check health

```bash
bagent doctor             # read-only diagnostic
bagent doctor --json      # structured issues
bagent doctor --dir .     # specify project root
```

Issues: `missing-resource`, `missing-file`, `modified-file`, `missing-adapter`, `missing-lockfile`, `invalid-version`. Doctor does not auto-repair — run `sync` or `update` after fixing paths/reverting edits. CI gate: `bagent doctor --dir . --json` (fail on non-empty).

## Remove

```bash
bagent remove <id>
bagent remove <id> --yes      # apply without confirmation
bagent remove --search review # picker filtered by "review"
```

Removal is blocked when a still-installed resource lists the ID in `dependencies`. Remove the dependent and the dependency in the same command (check runs against what remains after the batch).

## Profiles

```bash
bagent profile list               # table, or picker with --search
bagent profile show go-backend    # name, description, resource IDs
bagent profile compose a b        # resolve extends into one deduplicated ID list
bagent init --profile pstack --full --harness opencode --yes   # --full includes full_resources extras
```

## Import / export

```bash
bagent import <path>...   # third-party Markdown into catalog (--type skill|agent|command, --category; same ID+path is replaced)
bagent export <dest>      # snapshot: config.yaml, manifest.json, lockfile (requires .agents/config.yaml)
```

## Quick reference

```bash
curl -fsSL https://raw.githubusercontent.com/Hassan-ach/bagent/main/install.sh | sh -s -- --yes
bagent config show

cd ~/my-project
bagent init --language go --strategy tdd --harness opencode --yes
bagent search deployment
bagent fetch https://github.com/owner/some-skills --to catalog --yes
bagent add deployment-patterns --yes
bagent list
bagent update --yes
bagent doctor --json
bagent remove deployment-patterns --yes
```

## Global flags (most commands)

`--dir <project>` (default `.`), `--catalog <dir>`, `--config <path>`, `--json`, `--profiles-dir <dir>`, `--debug`, `-v/--version`.
