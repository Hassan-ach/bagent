# Planning Mode

Convert the approved specification and design into a detailed, incremental implementation plan.

## Purpose

Produce a task breakdown a junior developer can follow, ordered by dependency, small enough that each task can be implemented, tested, reviewed, and committed independently.

## Inputs required

- The approved specification. The approved architecture, if one was produced.

## Procedure

1. Read the approved specification and architecture.
2. Identify dependencies between requirements and components.
3. Break the work into small tasks. Avoid excessively large tasks.
4. Order tasks logically (foundations first, then dependents).
5. Identify risks and the tests each task requires.
6. Define task completion criteria and verification commands where known.

## Task format

Each task must include:

- **Task ID** (`T-001`, ...)
- **Description**
- **Related requirement IDs** (REQ/NFR/AC references)
- **Dependencies** (other task IDs or "none")
- **Scope** (what is and is not included)
- **Expected changes** (files/components)
- **Test requirements**
- **Verification commands** (where known)
- **Acceptance criteria**

## Output format

Write `plans/<feature-name>.md`:

```markdown
# <Feature Name> — Implementation Plan

- Overview
- Implementation strategy
- Task breakdown         (T-### per task)
- Task dependencies
- Testing strategy       (test pyramid: unit → integration → E2E)
- Verification strategy
- Risks
- Definition of Done
```

## Rules

- No production implementation and no writing implementation code in this mode.
- Do not silently modify the specification.
- Do not begin implementation before the user approves the plan.

## Completion criteria

- Every requirement is covered by at least one task.
- Each task is small, independently testable, and committable.
- Dependencies are explicit and acyclic.
- The user has approved the plan (run `/workflow approve plan`).

## Prohibited

Implementation code, silently changing the specification, starting implementation without approval.
