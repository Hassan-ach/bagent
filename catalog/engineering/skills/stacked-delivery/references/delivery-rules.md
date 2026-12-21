# Delivery rules

The binding contract for the orchestrator and every runner. The project's own rules override it where they are stricter.

## Ownership

- The orchestrator plans, delegates, reviews, validates and submits. It does not implement the task.
- One runner owns exactly one task on one branch. It never touches another branch, another task's files, or the git host.
- The human approves the plan, reviews the PRs and merges. Do not merge a stack unless explicitly asked.

## Shape of the work

- **One task = one branch = one PR.** The stack is linear; each PR's diff is only its own layer.
- **Size policy:** target ≤200 changed lines per PR. 201-500 requires justification in the PR body and a decomposition review. More than 500 is prohibited without explicit user approval.
- Count additions and deletions; do not hide size behind generated files or formatting noise.
- **Minimal change surface:** every changed line must have a reason. No unrelated refactors, no speculative abstractions, no drive-by cleanups.
- Prefer extending existing patterns over inventing new ones. If a new pattern is needed, say why in the PR.

## Git

- Conventional commits: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`, `ci` (`<type>(<scope>): <description>`).
- Commits represent understandable steps, not one blob per feature. Do not squash meaningful history.
- No unrelated changes in a commit, no generated artifacts unless the project requires them.
- Runners may `git add` and `git commit` on their branch. They must never create/switch branches, push, rebase the stack, or open/merge PRs - that belongs to the orchestrator.
- Never rewrite shared history or force-push without authorization.

## Code

- No comments by default - inline, block, doc, or explanatory. Code must be self-documenting through naming and structure. A comment is allowed only when truly important (a non-obvious invariant, a safety justification), and the project's own rule wins.
- Handle every error explicitly: no silent swallowing, no `unwrap`/panic in production paths, user-friendly messages at the UI edge, detailed context in logs.
- Validate at system boundaries; never trust external data.
- Prefer immutable data: return new values instead of mutating shared ones.
- Keep functions small and files cohesive; organize by feature, not by type.
- Security is part of correctness: no secrets in code or logs, parameterized queries, sanitized output, authorization checked at the boundary.

## Testing

- Tests are part of the task, not a follow-up. Cover the success path, the failure paths and the regression that motivated the change.
- Test behavior, not implementation details. No brittle assertions on internal call counts unless the call is the contract.
- Never weaken or delete a test to make an implementation pass. If a test is wrong, fix it in a separate, explained commit.
- Red first when practical: prove the new test fails on the old code, then fix.

## Proof and reporting

- Never claim a command passed unless you ran it. Report exact commands and results.
- Report skipped checks, known limitations and residual risks honestly - a hidden failure is worse than a reported one.
- Update the docs when behavior, APIs, config or user-visible strings change.

## Review

Review every diff before submitting: correctness, security, data integrity, error handling, architecture boundaries, performance, test quality, scope. Do not approve because it compiles.

## Sizing a task

A task is well-sized when a reviewer can understand it from its PR body alone: one concern, one layer, tests included. Split when a task mixes concerns; merge micro-tasks that are meaningless alone. A test-only PR that would be red on its own belongs in the layer with the fix it covers, not as a separate PR.
