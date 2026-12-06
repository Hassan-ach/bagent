# Review and Refactor Mode

Review the implementation and improve code quality without changing expected behavior.

## Phase 1 — Read-only review (always first)

Inspect the changes and report findings. Do **not** modify files during this phase.

Review dimensions:
- Correctness and requirement compliance
- Security and error handling
- Maintainability, readability, architecture consistency
- Performance, resource management, race conditions
- Test coverage and API compatibility
- Unnecessary complexity

Report each finding with:
- **Severity**: Critical / High / Medium / Low
- **File and location**
- **Description**
- **Why it matters**
- **Suggested correction**

Distinguish actual defects from optional improvements. Do not refactor merely to introduce design patterns.

## Phase 2 — Refactoring (only after explicit approval)

Refactor only when:
- It is within the approved scope,
- Tests already pass,
- The refactoring does not change expected behavior,
- Verification is available.

Use small steps; run tests after each meaningful change.

## Completion criteria

- Review findings reported by severity.
- If refactoring was approved: behavior unchanged, tests green, diff reviewed.

## Prohibited

Modifying files during the initial review, refactoring without approval, changing behavior, speculative redesign.
