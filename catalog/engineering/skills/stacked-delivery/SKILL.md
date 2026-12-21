---
name: stacked-delivery
description: Deliver a large engineering task as a chain of small, independently reviewable stacked PRs. Use whenever the user hands over a big multi-file job - an audit or hardening report, a migration, a refactor, a feature spanning many modules - or asks for reviewable/stacked/incremental PRs, even if they never say "stack". Orchestrates subagents to implement one task per PR, validates and reviews every deliverable, and publishes the stack with gh-stack.
---

# Stacked Delivery

Turn one large ask into an ordered stack of PR-sized tasks, executed by subagents, gated by you (the orchestrator), and published bottom-up with `gh-stack`.

## Why this shape

A single giant PR hides bugs, mixes concerns and exhausts reviewers. A stack of small PRs keeps every change reviewable in isolation, preserves an understandable history, and lets each layer be verified before the next builds on it. The cost is coordination - which is exactly what this skill manages.

Treat the work as a factory: the task document is the input, the stack is the output, and each runner is a disposable worker whose only memory of earlier runs is the repository and the brief you give it.

## Roles

- **Orchestrator (you)**: recon, plan, decompose, brief runners, review diffs, re-run gates, submit PRs. You never implement the task yourself.
- **Runner (subagent)**: implements exactly one task on one branch. Fresh context: it knows only what you put in the brief.
- **Human**: approves the plan, reviews the PRs, merges the stack bottom-up. Re-enter with them only at those points.

## The contract

Read [references/delivery-rules.md](references/delivery-rules.md) before starting and treat it as binding for you and every runner. The project's own rules (`AGENTS.md`, `CLAUDE.md`, contributing docs) override it where they are stricter.

## Workflow

### Phase 0 - Recon

1. Read the task document in full, then the repository's own rules.
2. Check the git state: current branch, clean tree, remotes, trunk branch.
3. Run the project's baseline gates (build, lint, tests). If the baseline is red, stop and report - every later "green" would be meaningless.
4. Detect the toolchain: Makefile targets, CI workflow steps, package manifests. Use the project's own commands; never invent them.

### Phase 1 - Verify before trusting

Audit reports, specs and tickets drift from the checkout. Re-check each claimed finding against the code and drop the ones already fixed (say so in your plan). A task built on a stale claim wastes a whole PR.

### Phase 2 - Plan and decompose

- One cohesive concern per task. A task should produce a diff a reviewer can hold in their head.
- Order by dependency, then by risk: foundations first, protocol/API changes before their consumers, risky changes after the stack is proven.
- Map the tasks to the stack table: `branch | scope | depends on | expected size`.
- Present the table to the user before executing when the task is large or the scope is ambiguous. For an explicit "just do it" mandate, proceed but keep the table in your running record.

### Phase 3 - Set up the stack

Create the stack on the trunk branch, one branch per task, in table order:

```bash
gh stack init <first-branch>
gh stack add <next-branch>
```

See [references/gh-stack.md](references/gh-stack.md) for the non-interactive command set. Never run an interactive gh-stack command - it hangs an agent.

### Phase 4 - The per-task loop

For each task, in stack order:

1. **Brief the runner.** Use [assets/subagent-brief.md](assets/subagent-brief.md). Include the contract, the skills/domain docs relevant to this task, the exact scope, acceptance criteria, validation commands, the size limit, and the git rules. A runner that has to guess is a runner that will drift.
2. **Validate independently.** When it reports back, do not trust the report: read the diff, check scope, and re-run the gates yourself. A subagent's claim is a hypothesis, not evidence.
3. **Review.** Look for correctness, scope creep, security, error paths, and missing tests. Send concrete findings back to the same runner session and have it fix them on the same branch.
4. **Commit hygiene.** Ensure the branch has meaningful conventional commits and nothing unrelated.
5. **Submit.** `gh stack submit --auto --open`, then rewrite the PR title and body from [assets/pr-body.md](assets/pr-body.md) - auto-generated titles are not reviewable. Keep the PR bodies as untracked artifacts (or outside the branch) so they never appear in a layer's diff.
6. **Record and continue.** Note the PR number and any residual risk; add the next branch.

Run runners **sequentially** when they share one working tree. Parallel runners only make sense in isolated worktrees, and even then only for tasks with no ordering dependency.

### Phase 5 - Final verification

On the top of the stack (which contains every change):

- Full test suite, lint, format check, dependency/architecture rules.
- Re-read the complete stack diff for cross-task interactions.
- Confirm every task in the plan is either implemented or explicitly reported as dropped.
- Report: the stack table with PR numbers, the verification evidence, and per-PR risks.

## Adapting to the project

The skill is language-agnostic. Infer the gates from the repository: `cargo clippy`/`nextest` in Rust, `eslint`/`tsc`/`vitest` in TypeScript, `ruff`/`pytest` in Python, `go vet`/`go test` in Go, and whatever the CI workflow actually runs. When in doubt, run what CI runs.

## When not to use

- A single-file fix, a question, or exploratory research: just do it.
- Work whose tasks cannot be separated (one atomic change): one PR, explain why.
- A stack that would cross 500 changed lines without approval: split or ask first.
