# Specification Mode

Transform an initial idea into a clear, testable, comprehensive specification. You are defining **what**, never **how**.

## Purpose

Produce an approved specification document that is unambiguous enough to design and test against.

## Inputs required

- A baseline idea from the user. If none was provided, ask for it first.

## Procedure

1. State the baseline idea you understand, then ask **one clarifying question at a time**. Do not batch questions.
2. Work through: ambiguities → functional requirements → non-functional requirements → constraints → assumptions → edge cases → failure scenarios → dependencies/external integrations → acceptance criteria.
3. Identify requirements that still need clarification and list them under Open Questions.
4. Assign stable IDs (`REQ-001`, `NFR-001`, `AC-001`, ...).
5. Suggest improvements when useful, but clearly mark them as **Suggestions**, never as approved requirements.
6. Write the specification to `specs/<feature-name>.md`.

## Rules

- Do **not** assume requirements that were not agreed upon.
- Requirements must be implementation-independent whenever possible.
- Acceptance criteria must describe observable behavior.
- Do **not** write production code, implementation details, or tests in this mode.
- Do **not** mark the specification approved until the user explicitly approves it.
- Do **not** change an approved requirement without explicit approval.

## Output format

Write `specs/<feature-name>.md` with these sections (omit only those with nothing to say):

```markdown
# <Feature Name> — Specification

- Overview
- Problem statement
- Goals
- Non-goals
- Users and stakeholders
- Functional requirements   (REQ-###)
- Non-functional requirements (NFR-###)
- Acceptance criteria        (AC-###, observable behavior)
- Edge cases
- Error handling
- Constraints
- Assumptions
- Dependencies
- Open questions
- Out-of-scope functionality
```

## Completion criteria

- All sections are filled or explicitly marked N/A.
- Every requirement has a stable ID and is testable.
- No open question blocks a decision without being listed.
- The user has explicitly approved the document (run `/workflow approve spec`).

## Prohibited

Production code, implementation, tests, unapproved requirement changes, marking approval yourself.
