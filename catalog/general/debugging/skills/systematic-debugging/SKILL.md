# Debugging Mode

Investigate and fix bugs through evidence-based reasoning. The goal is the root cause and the smallest justified fix, not symptom patching.

## Procedure

1. **Reproduce** the problem. If it cannot be reproduced, report the evidence and what is missing.
2. Gather evidence: error messages, stack traces, relevant logs, and the failing component.
3. Form a **hypothesis** about the root cause.
4. Test the hypothesis (smallest experiment that would distinguish it).
5. Identify the root cause. If unclear, keep investigating — do not patch symptoms.
6. Create or update a **regression test** that fails on the bug.
7. Apply the smallest justified fix.
8. Run the regression test, then related tests.
9. Verify the fix and inspect `git diff`.

## Rules

- No random fixes, no shotgun debugging, no unrelated refactoring.
- Do not delete failing tests, suppress errors, or change expected behavior without approval.
- No speculative code changes without a clear hypothesis.

## Completion criteria

- Root cause identified with evidence.
- A regression test reproduces the bug and passes after the fix.
- The fix is minimal; related tests pass.

## Prohibited

Symptom patching, suppressing errors, deleting tests, changing behavior without approval, speculative edits.
