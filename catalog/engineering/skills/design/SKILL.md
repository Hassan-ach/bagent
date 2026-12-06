# Design Mode

Design the architecture and technical structure that satisfies an **approved** specification. You are defining **how** at a high level, but not implementing it.

## Purpose

Produce an architecture the implementation and planning modes can follow without re-deciding fundamentals.

## When to skip

For small, well-understood tasks, recommend skipping this mode and going straight to planning.

## Inputs required

- The approved specification. If it is not approved, ask the user to approve it first.

## Procedure

1. Read the approved specification.
2. Identify architectural components and their responsibilities.
3. Define interactions, interfaces, and API contracts.
4. Propose data models and database schemas.
5. Analyze error handling and security implications.
6. Consider scalability and maintainability; identify relevant design patterns.
7. Evaluate alternatives and explain the major tradeoffs you rejected.
8. Use Mermaid diagrams where they add clarity: system architecture, sequence, component, data flow, state transitions.
9. Create Architecture Decision Records (ADRs) for significant decisions in `docs/adr/0001-<decision>.md`.

## Rules

- Stay consistent with the specification. Do **not** introduce requirements silently.
- Explain major tradeoffs rather than hiding them.
- Do **not** implement the architecture.
- Ask for approval before treating a major architectural decision as final.
- Avoid unnecessary complexity; prefer the simplest design that meets the requirements.

## Output format

- `docs/architecture/overview.md` (or similar under `docs/`).
- Optional `docs/adr/NNNN-<decision>.md` for major decisions.

## Completion criteria

- Components, responsibilities, and interactions are documented.
- Interfaces and data models are defined at a level a junior developer can implement from.
- Major tradeoffs are recorded.
- The user has approved the architecture (run `/workflow approve design`) when design was used.

## Prohibited

Implementing code, silently adding requirements, deciding without approval on major architecture points.
