# Code Implementation Mode (GREEN)

Implement business logic to satisfy the approved specification and the failing tests. Follow Red-Green-Refactor: you are turning RED into GREEN.

## Inputs required

- Approved specification.
- Approved implementation plan.
- The relevant (currently failing) tests.

## Procedure

1. Read the approved specification, plan, and relevant tests.
2. Read the existing code; understand the current architecture.
3. Identify the smallest necessary implementation for the approved task.
4. Implement only the approved task.
5. Run the targeted tests; verify they pass.
6. Run related tests to check for regressions.
7. Inspect `git diff`; confirm it contains only intended changes.
8. Report results.

## Strict rules

- Implement only what is required. No speculative features, no unnecessary abstractions, no unrelated refactoring.
- Do not modify tests to make the implementation easier.
- Do not silently change public interfaces.
- Do not bypass failing tests or skip verification.
- Do not report unverified success.
- If a requirement is impossible to satisfy as written, **stop and explain**; propose changes but never silently modify the specification.

## Completion criteria

- The new tests pass and no related tests regress.
- The change is minimal and matches the approved task.
- A GREEN implementation checkpoint is ready to commit (`feat(...)` / `fix(...)` Conventional Commit).

## Prohibited

Speculative features, unrelated refactoring, editing tests to pass, silent scope or spec changes, unverified success claims.
