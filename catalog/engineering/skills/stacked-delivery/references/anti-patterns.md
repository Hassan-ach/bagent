# Anti-patterns

Failure modes seen in real stacked-delivery runs, and how to recover.

## Accepting a runner's report

**Symptom:** the runner says "all tests pass" and you submit the PR.
**Why it hurts:** runners optimize for looking done; a report is a claim, not evidence.
**Fix:** read the diff and re-run the gates yourself before submitting. If you cannot reproduce a claimed pass, treat it as a failure.

## Parallel runners on one worktree

**Symptom:** two subagents edit the same checkout; commits land on the wrong branch, tests race.
**Fix:** run sequentially, or give each runner an isolated worktree and only merge their branches back one at a time. Parallelism is only safe when the tasks are truly independent and isolated.

## The ballooning task

**Symptom:** a "small" task grows to 800 changed lines across unrelated files.
**Fix:** stop the runner, split the task, and re-brief. A PR above the hard limit needs explicit user approval - ask, don't smuggle.

## Mixing concerns in one PR

**Symptom:** a security fix carries a rename, a refactor and a doc rewrite.
**Fix:** peel unrelated changes into their own layer (or drop them). Reviewability is the product.

## Stacking on an unverified baseline

**Symptom:** the first PR is red and every layer inherits the noise.
**Fix:** run the baseline gates before Phase 3 and fix or report the baseline first.

## Rolling back after an unknown commit outcome

**Symptom:** a commit fails and the runner deletes the uploaded/copied objects.
**Why it hurts:** the commit may have landed; the deletion then destroys live data.
**Fix:** resolve the outcome against the source of truth (the cloud record) first; roll back only when absence is proven. Keep the objects when the outcome is unknown.

## Trusting a stale report

**Symptom:** a task "fixes" something that was already fixed, or duplicates an existing guard.
**Fix:** verify every finding against the checkout in Phase 1.

## Interactive gh-stack commands

**Symptom:** the agent hangs forever on a prompt or TUI.
**Fix:** always pass branch arguments, `--auto` for submit and `--json` for view.

## Silent scope drift

**Symptom:** the runner "improves" unrelated code, renames public APIs or deletes tests.
**Fix:** review `git diff --stat` against the brief; send it back to revert anything outside scope.

## Verification theater

**Symptom:** tests were "updated" to match the bug, or a check was skipped without mention.
**Fix:** inspect test diffs as carefully as source diffs. A weakened test is a failed task.

## Forgetting the documentation

**Symptom:** behavior changes but docs and error catalogs still describe the old world.
**Fix:** add the doc update to the task's acceptance criteria, not to a later "cleanup" PR.
