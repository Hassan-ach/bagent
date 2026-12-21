# Subagent brief template

Fill every section. A runner with a fresh context knows only this brief.

---

You are the implementation engineer for task <TASK-ID> of <PROJECT> at <REPO-PATH>. The branch `<BRANCH>` is checked out; work only on this branch.

MANDATORY first steps:
1. Read `<REPO>/AGENTS.md` (or the project's equivalent engineering contract).
2. Read and follow these skills/domain docs:
   - <path to each relevant skill or doc>

TASK <TASK-ID>: <TITLE>

<One paragraph: the problem and why it matters. Quote the finding from the report if there is one.>

Required:
- <Specific, testable requirement 1>
- <Specific, testable requirement 2>
- <Boundaries: what NOT to change>

Tests:
- <The behavior to pin, the failures to cover, where the tests live>

Constraints:
- No comments in code unless the project says otherwise.
- No new dependencies without justification.
- Keep the diff focused: target ≤200 changed lines, never exceed 500.
- Stay within the scope above; do not refactor unrelated code.

Verification (must run and report):
- `<exact lint command>`
- `<exact test command>`
- `<exact format check>`

Git:
- Commit logically with conventional messages.
- Do NOT create or switch branches, do NOT push, do NOT open PRs.

Final report: changed files, commits, exact commands with pass/fail, and any remaining risks or deviations.

---

## Why each section matters

- **Repo path and branch**: the runner shares the worktree; ambiguity causes branch mistakes.
- **Mandatory reads**: the rules are not repeated in the brief; the runner must load them itself.
- **Boundaries**: the most common failure is scope creep, not a wrong fix.
- **Verification commands**: copy them from the project's CI, never invent them.
- **Git restrictions**: the orchestrator owns the stack.
