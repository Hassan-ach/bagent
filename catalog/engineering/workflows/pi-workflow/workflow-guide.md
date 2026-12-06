# Pi Coding Workflow — User Guide

A disciplined, TDD-first, Git-tracked development workflow for Pi, implemented with native Pi mechanisms (skills, prompt templates, and one TypeScript extension). No external packages required.

## Installation locations

| Artifact | Location |
|---|---|
| Global instructions | `~/.pi/agent/AGENTS.md` |
| Workflow skills | `~/.pi/agent/skills/<name>/SKILL.md` |
| Prompt templates | `~/.pi/agent/prompts/*.md` |
| Extension | `~/.pi/agent/extensions/workflow/` (`index.ts`, `git-safety.ts`, `subagent.ts`, `agents.ts`) |
| Subagent definitions | `~/.pi/agent/agents/*.md` |
| This guide | `~/.pi/agent/WORKFLOW-GUIDE.md` |

All locations are auto-discovered by Pi. No `settings.json` changes were required.

## Skill registry

| Skill | Purpose | Modes |
|---|---|---|
| `specification` | Idea → testable spec (`specs/`) | specification |
| `design` | Architecture + ADRs (`docs/`) | design |
| `planning` | Spec → task plan (`plans/`) | planning |
| `test-driven-development` | Write failing tests (RED) | test |
| `implementation` | Minimal code to pass (GREEN) | implementation |
| `refactor` | Improve structure, tests stay green (REFACTOR) | refactor |
| `systematic-debugging` | Evidence-based root cause | debug |
| `code-review` | Read-only review + approve refactor | review |
| `verification` | Independent completion check | verify |
| `git-workflow` | Safe commits/checkpoints | git |

## Existing-skill integration report

| Skill | Decision |
|---|---|
| `find-skills` | **Integrated** — used by the workflow for skill discovery (with mandatory approval before install). |
| `gh-stack` | **Available on demand** — for stacked branches/PRs; not mandatory, requires `gh` + extension installed. |
| `humanize-writing` | **Available on demand** — for PR descriptions/docs voice; never changes technical meaning. |
| `reverse-engineer-anything` | **Available on demand** — for unfamiliar codebases in specification/design/debugging. |
| `caveman` | **Not integrated** by default (user-invoked token compression only). |
| Scrapfly skills (×13) | **Not integrated** — only for projects that explicitly need scraping/browser automation. |
| `touying-author`, `typst-author` | **Not integrated** — only for Typst/Touying projects. |

## Commands

| Command | Effect |
|---|---|
| `/workflow` | Show workflow overview and modes |
| `/mode <name>` | Activate a mode (`specification`, `design`, `planning`, `test`, `implementation`, `refactor`, `debug`, `review`, `verify`, `git`) and load its skill |
| `/workflow status` | Show mode, feature, approvals checklist, task, TDD phase, checkpoint, git state |
| `/workflow feature <name>` | Set the current feature |
| `/workflow approve spec\|design\|plan\|refactor` | Record explicit approval (user-only) |
| `/workflow checkpoint` | Record current git HEAD + dirty state |
| `/workflow reset` | Clear workflow state. Confirms in interactive mode; in print/JSON mode it resets immediately. Does not touch project files or Git |
| `/pr`, `/documentation`, `/commit`, `/review` | Prompt templates |

The agent can also call the `workflow_state` tool to record `currentTask`, `tddPhase` (`red` / `green` / `refactor`), `lastVerification`, and `checkpoint`. It **cannot** set approvals or change the active mode; those require your `/workflow approve` and `/mode` commands.

While a mode is active, the footer shows `⚙ <mode> · <feature>`, and each user turn is preceded by a short, non-displayed reminder message stating the active mode, feature, current task, and TDD phase. Entering `test` or `implementation` without a recorded plan approval prints a soft warning; it does not block.

## How to start a feature

1. `/mode specification` → clarify requirements one at a time → spec written to `specs/<feature>.md`.
2. Review the spec; approve with `/workflow approve spec`.
3. (Optional) `/mode design` → architecture in `docs/`; approve with `/workflow approve design`.
4. `/mode planning` → plan in `plans/<feature>.md`; approve with `/workflow approve plan`.
5. `/mode test` → write failing tests (RED); commit test checkpoint.
6. `/mode implementation` → make tests pass (GREEN); commit.
7. `/mode review` → read-only review; approve refactoring with `/workflow approve refactor`.
8. (Optional) `/mode refactor` → improve structure without changing behaviour; run tests after every step; commit `refactor(...)`.
9. `/mode verify` → independent verification.
10. `/documentation` and `/pr` as needed.

## Approval gates

The extension confirms in interactive mode and **blocks by default** in print/JSON mode (fail-closed).

Destructive Git operations (exact set): `reset --hard`, `clean`, `push --force` / `--force-with-lease`, `push --delete`, `commit --amend`, `branch -D` (or `--delete --force`), `checkout --`, `restore .` / `restore --…`, `stash drop`, `stash clear`, and `rebase` (except `--continue` / `--abort`).

Dangerous commands: `rm -rf` / `rm -r` / `rm -f` / `--recursive`, `sudo`, `chmod` / `chown … 777`, `mkfs`, and `dd … of=/dev/…`.

Sensitive paths (writes blocked): `.env` and `.env.*`, `*.pem`, `*.key`, `*.p12`, `*.pfx`, `id_rsa`, `id_ed25519`, `id_dsa`, `auth.json`, `.netrc`, `.npmrc`, `.git-credentials`, any path containing `credentials` or `secret`, and anything under `.ssh/`, `.aws/`, or `.gnupg/`. The `credentials` / `secret` checks are substring matches, so an innocuous name such as `secretary-notes.md` is also blocked — rename the file or use another path.

Read-only modes enforce path restrictions: specification writes only `specs/`, design only `docs/`, planning only `plans/`, review and verify write nothing. The check is textual against the project root, so a crafted path containing `..` (for example `specs/../src/x.ts`) can bypass it. Treat modes as guardrails, not a security sandbox. Use `/mode` to leave a mode (the override).

Specification/design/plan approval is user-only: the agent cannot self-approve. Mode and approvals live in the current session's active branch — `/new` starts fresh, while `/resume`, `/reload`, and `/tree` restore them.

## TDD cycle

test (write failing test → confirm it fails for the right reason) → implementation (minimum code to pass) → review/approve refactor → refactor (improve structure, tests stay green) → verify. The `workflow_state` tool records `red`/`green`/`refactor` phases.

## Per-project status file

Every time the workflow state changes (mode switch, approval, feature name, checkpoint, task update), the extension writes `.pi/workflow-status.md` to the **project root**. This file survives session boundaries and can be read without opening Pi:

```bash
cat .pi/workflow-status.md
```

The file looks like:

```markdown
# Workflow Status

## Current State

| Field        | Value          |
|--------------|----------------|
| Mode         | implementation |
| Feature      | auth-flow      |
| TDD phase    | green          |
| Current task | TASK-03        |
| Checkpoint   | feat/auth@a1b2 |

## Approvals

- [✓] spec
- [ ] design
- [✓] plan
- [ ] refactor
```

The file is re-written on `/resume` and `/reload` as well, so it always reflects the current session. It is safe to commit or `.gitignore` depending on your team's preference — add `.pi/workflow-status.md` to `.gitignore` if you don't want it tracked.

## Git checkpoints

Commit at meaningful passing checkpoints with Conventional Commits (`test(...)`, `feat(...)`, `refactor(...)`, `docs(...)`, `fix(...)`). The workflow never auto-pushes, auto-merges, or auto-commits. Recovery: inspect `git diff`, find the last valid checkpoint, and prefer targeted corrections; never auto-reset.

## Subagents

The `subagent` tool delegates work to a specialized agent in an isolated `pi` subprocess. Provide exactly one mode per call:

| Mode | Parameters |
|---|---|
| single | `agent` + `task` |
| parallel | `tasks: [{ agent, task, cwd? }, …]` — max 8 tasks, 4 concurrent |
| chain | `chain: [{ agent, task, cwd? }, …]` — sequential; `{previous}` in a task is replaced with the prior agent's output |

Other parameters: `agentScope` (`"user"` default, reads `~/.pi/agent/agents/`; `"project"` reads the nearest `.pi/agents/`; `"both"` merges, project overriding), `confirmProjectAgents` (default `true`; prompts before running repo-controlled project agents), and `cwd` (single mode).

Available agents and their tools:

| Agent | Tools | Purpose |
|---|---|---|
| `specification` | read, grep, find, ls | Spec drafting and completeness review |
| `architecture` | read, grep, find, ls, bash | Architecture options and ADR drafts |
| `planning` | read, grep, find, ls | Task breakdown |
| `test-engineering` | read, grep, find, ls, bash | Test scenarios and test-quality review |
| `implementation` | read, bash, edit, write, grep, find, ls | Implement one approved task |
| `debugging` | read, bash, edit, write, grep, find, ls | Root-cause investigation and minimal fix |
| `code-review` | read, grep, find, ls, bash | Read-only review |
| `documentation` | read, grep, find, ls, edit, write | Docs updated from real code |
| `verification` | read, bash, grep, find, ls | Independent verification report |

Only `implementation`, `debugging`, and `documentation` can write files. The main agent remains the orchestrator, reviews subagent output, and owns approvals and Git checkpoints; subagents never commit, push, merge, or reset. Use parallel mode only for independent work (reviews, analysis); assign non-overlapping scopes for anything write-capable.

## Troubleshooting

- After editing skills/prompts/extension, run `/reload` in an active session.
- If the extension fails to load, start `pi` and read the startup diagnostics, or run `pi -p "hi" --no-session` and inspect stderr.
- If a mode blocks a write you want, switch modes (`/mode implementation`) or reset state (`/workflow reset`).
- Mode and approvals appear lost after `/new`: they are stored per session branch. Use `/resume` to return to that session, or re-approve with `/workflow approve`.
- A write to a file whose name merely contains `secret` or `credentials` is blocked; rename it or choose another path.
- The extension's Git safety is always on, independent of mode.

## Disable or remove

- Temporarily: run `pi --no-extensions` or use `pi config` to disable the extension.
- Permanently, delete the workflow resources:

```bash
rm -rf ~/.pi/agent/extensions/workflow \
       ~/.pi/agent/skills/{specification,design,planning,test-driven-development,implementation,systematic-debugging,code-review,verification,git-workflow} \
       ~/.pi/agent/prompts/{pr,documentation,commit,review}.md \
       ~/.pi/agent/agents
rm -f ~/.pi/agent/AGENTS.md ~/.pi/agent/WORKFLOW-GUIDE.md
```

Review the paths before running the command; it deletes only files created by this installation.

## Restore the backup

The pre-install backup from this installation is `~/.pi/agent-backup-20261110-210745/` (contains the original `settings.json` and `MANIFEST.txt`). It holds no credentials by design. Restore with:

```bash
cp ~/.pi/agent-backup-20261110-210745/settings.json ~/.pi/agent/settings.json
```
