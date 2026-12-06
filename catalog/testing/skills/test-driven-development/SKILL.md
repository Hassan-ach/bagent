# Test Implementation Mode (RED)

Implement tests based on the approved specification and acceptance criteria. This is a core TDD mode: you write tests **before** the corresponding business logic.

## Inputs required

- Approved specification.
- Approved implementation plan (for the current task's scope).

## Procedure

1. Read the approved specification and plan; identify the requirements covered by the current task.
2. Determine the appropriate testing level (unit / integration / E2E). Use the test pyramid as the default.
3. Inspect the project's existing testing framework and conventions. Use them; do not change them without a justified reason.
4. Write tests for expected behavior: normal cases, edge cases, expected failures, and regression cases where applicable.
5. Verify each test is meaningful (asserts observable behavior, not implementation trivia).
6. Execute the tests **before** writing any business code.
7. Confirm each new test fails, and fails for the expected reason. Diagnose setup/compilation/infrastructure failures separately — do not weaken or delete tests to get a "clean" red.

## Strict TDD rules

- Write the test before the implementation.
- Verify the test fails for the expected reason.
- Avoid tests that duplicate implementation details; avoid unnecessary mocking.
- Do not weaken assertions, delete tests, or change the specification to fit an implementation.
- **No production business logic in this mode.**

## Output

Tests added/modified in the project's normal test directories.

## Required report

Report: tests written, requirements covered, test execution results, expected failing behavior, and any missing requirements or ambiguities.

## Completion criteria

- Tests written and executed; each new test fails for the expected reason.
- A test checkpoint is ready to commit (`test(...)` Conventional Commit).

## Prohibited

Production/business code, editing existing tests to make them pass trivially, silent specification changes.
