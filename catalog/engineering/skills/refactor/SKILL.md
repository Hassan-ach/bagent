# Refactor Mode

Improve internal structure without changing observable behaviour. You are in the **Refactor** phase of Red-Green-Refactor. All tests must remain green throughout.

## Preconditions

- All tests are passing (GREEN checkpoint exists).
- `/workflow approve refactor` has been recorded.

## Procedure

1. Read the current tests and implementation. Understand what behaviour is under test.
2. Identify the specific structural problem to fix (e.g. duplication, long function, unclear naming, missing abstraction).
3. Apply the smallest refactoring step that improves the code.
4. Run the full test suite after **every** step — do not batch multiple changes before checking.
5. Inspect `git diff` to confirm only structural changes are present (no new behaviour, no test modifications).
6. Report changes and test results.

## Rules

- **Do not change observable behaviour.** If a test must be updated to reflect the refactoring, that is a spec change — stop and explain.
- Do not add features, expand scope, or speculate about future needs (YAGNI).
- Do not modify test assertions to make a refactoring easier.
- Prefer the simplest, most readable code that passes the tests.
- One logical change per commit (`refactor(...)` Conventional Commit).

## Completion criteria

- All tests pass (unchanged from before refactoring).
- `git diff` shows only structural changes: no new logic, no changed assertions.
- A `refactor(...)` commit checkpoint is ready.

## Prohibited

Adding features, changing observable behaviour, modifying test assertions, speculative abstractions, unverified refactorings.
