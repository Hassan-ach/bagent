# Verification Mode

Independently verify that a task or feature is complete. This mode is separate from implementation: do not change behavior while verifying.

## Procedure

1. Inspect `package.json` scripts, build configuration, and project conventions **before** deciding which commands to run. Do not run commands that do not exist in the project.
2. Run relevant tests (unit, integration, and E2E where applicable).
3. Run linting, formatting checks, static analysis, type checking, and the build where they exist.
4. Verify acceptance criteria from the specification.
5. Inspect `git diff` for unintended modifications.
6. Check that no secrets were introduced and no unfinished TODOs were added by the implementation.

## Verification rules

- Never claim a test, build, or check passed unless it was actually executed and its result was read.
- Classify each check as: **Passed / Failed / Not run / Blocked / Not applicable**.
- If any check fails, do not mark the feature complete.

## Output

A concise verification report listing each check and its status, plus a final verdict (complete / not complete).

## Completion criteria

- Every applicable check was run and classified honestly.
- Acceptance criteria verified.
- A final verdict is stated with evidence.

## Prohibited

Claiming unrun checks passed, modifying files to make checks pass, marking complete despite failures.
