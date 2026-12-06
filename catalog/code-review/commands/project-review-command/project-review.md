# Project Review

Run a comprehensive, read-only review of an entire project. Adapts decomposition
and reviewer selection to whatever the project actually is: single library,
application, monorepo, service fleet, infrastructure repo, or mixed stack.

**Input**: $ARGUMENTS

---

## Step 1 — Confirm the read-only runtime

This workflow must run under the `project-reviewer` agent. Check the tools
available to you: if `edit`, `write`, or `patch` is present, you are **not**
running as the read-only reviewer. Stop immediately, do not read the project, and
tell the user to do one of:

- run `/project-review` from the TUI, where the command selects
  `project-reviewer`, or
- run `opencode run --agent project-reviewer "/project-review <args>"` from a
  shell.

Do not continue a project review from a writable agent, even if the request looks
simple. The read-only guarantee is the product.

## Step 2 — Load the procedure

Load the `project-review` skill. It is the canonical workflow; do not improvise a
different phase order. Then resolve its base directory so you can pass reference
paths and the catalog script to child reviewers.

## Step 3 — Parse the input

| Argument | Meaning | Default |
|---|---|---|
| `[path]` | Project root or subdirectory to review | current directory |
| `--focus <dims>` | Comma list: `security,performance,testing,docs,architecture,data,api,ui,dependencies` | all dimensions |
| `--depth quick\|standard\|deep` | Review intensity and sampling aggressiveness | `standard` |
| `--max-agents N` | Hard ceiling on concurrent reviewers | `6` |
| `--no-checks` | Skip the project's lint/typecheck/test/build commands | checks enabled |
| `--checks` | Force checks (already the default) | — |
| `--save` | Write the report to `project-review-<YYYY-MM-DD>.md` in the project root | print to chat |
| `--exclude <glob>` | Paths to exclude, repeatable | vendored/generated defaults |

Reject unknown flags instead of guessing. If `[path]` does not exist or is not a
directory, stop with an error.

`quick` means one or two reviewers, inventory plus hotspot review, and a short
report. `standard` is the full procedure at balanced cost. `deep` allows the full
agent budget, splits large scopes, and requires adversarial verification of every
MEDIUM finding as well as CRITICAL/HIGH.

If the target is a huge repository (roughly more than 5,000 tracked source files),
state the scope and cost up front, then proceed with risk-based scoping rather
than silently sampling.

## Step 4 — Execute the workflow

Follow the skill phases:

0. Preflight — target, git baseline, agent/skill catalog, read-only confirmation.
1. Discovery — stack, scopes, entry points, tests, docs, config, risks.
2. Plan — scopes and dimensions to reviewers, within the agent budget.
3. Dispatch — all reviewers in one turn, each with a closed brief.
4. Verify and aggregate — deduplicate, resolve conflicts, verify CRITICAL/HIGH,
   run the cross-component pass.
5. Report — the template structure, with the contract-violation check completed.

## Step 5 — Report

Print the full report in chat. Lead with the verdict and the top three actions.
State coverage honestly: what was reviewed, what was sampled, what was not
reviewed, which reviewers or checks failed.

With `--save`, write the report file only after the contract check confirms the
tracked tree is unchanged apart from that new file.

Never modify source code, configuration, documentation, or existing project files.
Do not claim the project is healthy if any dimension did not run.
