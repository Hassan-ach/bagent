# Report Template

Produce this structure exactly. Omit a section only when the argument explicitly
narrowed the review, and then say which sections were dropped and why.

---

```markdown
# Project Review — <project name>

**Target**: `<path>`
**Revision**: `<git sha or none>`
**Reviewed**: `<YYYY-MM-DD>`
**Depth**: `quick | standard | deep` · **Checks**: `enabled | disabled`
**Reviewers**: `<n>` scoped agents across `<m>` scopes
**Verdict**: `HEALTHY | NEEDS WORK | AT RISK | CRITICAL`

---

## 1. Executive Summary

<3–6 sentences: what this project is, how it is built, and what state it is in.
Name the single most important thing the reader must act on.>

**Top three actions**

1. <action — why now — expected outcome>
2. <action — why now — expected outcome>
3. <action — why now — expected outcome>

**Coverage**

- Scopes reviewed: <n>/<n>
- Source files read: <n> of <n> in scope (<pct>%)
- Dimensions covered: <list>
- Dimensions not covered: <list or "none">
- Raw findings → unique → confirmed → disputed → refuted:
  <n> → <n> → <n> → <n> → <n>

---

## 2. Overall Project Health

| Dimension | Rating | Rationale |
|---|---|---|
| Architecture and boundaries | <A–F> | <one line> |
| Correctness and defects | <A–F> | <one line> |
| Security | <A–F> | <one line> |
| Performance and scalability | <A–F> | <one line> |
| Reliability and error handling | <A–F> | <one line> |
| Testing | <A–F> | <one line> |
| Documentation | <A–F> | <one line> |
| Maintainability | <A–F> | <one line> |
| Dependencies and supply chain | <A–F> | <one line> |

**Overall**: <A–F> — <two sentences on what the rating reflects and what would
move it up.>

Rating anchors: **A** strong with minor nits · **B** sound with specific gaps ·
**C** workable but fragile in named areas · **D** significant systemic weakness ·
**F** unsafe to operate or extend without intervention.

---

## 3. Architecture Review

**Actual structure** — <what exists, derived from manifests and imports, not from
what the docs claim>

```
<compact tree or module/scope map>
```

**Boundaries and dependency direction** — <which boundaries hold, which leak>

**Patterns in use** — <patterns observed, and whether they are applied consistently>

**Strengths** — <what is genuinely well designed>

**Architectural risks**

- `<path:line>` — <risk> — <impact> — <recommendation>

**Drift and documentation mismatch** — <where the described architecture and the
real one diverge>

---

## 4. Findings by Severity

Counts: **CRITICAL** <n> · **HIGH** <n> · **MEDIUM** <n> · **LOW** <n>

### CRITICAL

#### C-01 <title>

- **Location**: `<path>:<line>`
- **Evidence class**: `Verified | Likely`
- **Dimensions**: <tags>
- **Explanation**: <what the code does and why it is wrong>
- **Evidence**: <quoted snippet + trace from input to consequence>
- **Impact**: <what breaks, for whom, under what conditions>
- **Reachability**: <how it is triggered, or the precondition that would make it
  reachable>
- **Recommendation**: <specific, minimal fix>
- **Verification**: <what was re-checked and what could refute it>

<Repeat per finding. If none: "No CRITICAL findings." State the evidence basis for
that conclusion.>

### HIGH

<same block format>

### MEDIUM

<same block format; may be more compact — location, explanation, impact,
recommendation, confidence>

### LOW

<compact table: ID, location, issue, recommendation>

---

## 5. Findings by Component

| Component / scope | Files | Critical | High | Medium | Low | Reviewer |
|---|---|---|---|---|---|---|
| <name> | <n> | <n> | <n> | <n> | <n> | <agent> |

### <Component name>

- **Purpose**: <one line>
- **Health**: <one line>
- **Key findings**: <IDs with one-line summaries>
- **Notable strengths**: <one line>

<Repeat per component. Keep this section navigational: no new findings that are
absent from section 4.>

---

## 6. Cross-Component and Integration Issues

<Findings that no single-scope reviewer could own. Each entry uses the standard
finding block. Cover at minimum:>

- **Contracts**: shared types, request/response shapes, event schemas, generated
  clients.
- **Duplication and divergence**: the same concern implemented differently in two
  places.
- **Coupling and cycles**: imports that cross intended boundaries.
- **Configuration drift**: env vars, defaults, and feature flags inconsistent
  across deployables.
- **Failure propagation**: retries, timeouts, and error formats across boundaries.
- **Deployment ordering**: migrations, schema changes, and rollout sequencing.
- **Shared security posture**: auth and validation applied inconsistently.
- **Integration test coverage**: seams that nothing tests.

If none: "No cross-component issues found." plus the checks performed.

---

## 7. Security and Performance Concerns

### Security posture

- **Trust boundaries**: <where they are, and whether they are enforced>
- **Authentication and authorization**: <coverage and gaps>
- **Input handling**: <validation and encoding at boundaries>
- **Secrets and configuration**: <handling, without reproducing values>
- **Dependency risk**: <pinned, abandoned, known-vulnerable ranges>
- **Findings**: <IDs>

### Performance and scalability

- **Hot paths**: <where load concentrates>
- **Data access**: <query patterns, indexes, N+1>
- **Resource limits**: <pools, queues, timeouts, payload caps>
- **Observed or inferred bottlenecks**: <with basis>
- **Findings**: <IDs>

---

## 8. Testing and Documentation Gaps

### Testing

- **Existing suites**: <what exists, what they assert>
- **Critical untested paths**: <list with locations>
- **Quality issues**: <flakiness, isolation, mock drift, assertions that cannot
  fail>
- **Recommended additions**: <highest-value tests first>
- **Checks run**: `<command>` — `<result>`

### Documentation

- **Accurate and useful**: <what>
- **Stale or contradicted by code**: <where>
- **Missing**: <setup, operations, API contracts, decisions, security, migrations>
- **Recommended updates**: <specific documents>

---

## 9. Recommendations

Ordered by expected value, not by category. Each recommendation names the problem
it removes.

1. **<recommendation>** — resolves <finding IDs> — effort <S/M/L> — risk of
   change <low/medium/high>.
2. ...

---

## 10. Prioritized Action Plan

| Priority | Action | Findings | Effort | Risk if deferred |
|---|---|---|---|---|
| **P0 — now** | <action> | <IDs> | <S/M/L> | <concrete consequence> |
| **P1 — this cycle** | <action> | <IDs> | <S/M/L> | <consequence> |
| **P2 — next cycle** | <action> | <IDs> | <S/M/L> | <consequence> |
| **P3 — backlog** | <action> | <IDs> | <S/M/L> | <consequence> |

**Suggested sequencing** — <what must land first because later work depends on it>

**Explicitly not recommended** — <changes that look attractive but would add risk,
with the reason>

---

## 11. Appendices

### A. Risks to validate

Unverified suspicions, each with the evidence that would settle it.

| Risk | Location | Why suspected | How to settle |
|---|---|---|---|

### B. Disputed items

| Item | Position A | Position B | Evidence that would settle it |
|---|---|---|---|

### C. Refuted findings

| Finding | Why it was refuted |
|---|---|

### D. Skill gaps

| Capability needed | Why no existing skill covered it | Suggested reusable skill |
|---|---|---|

### E. Review methodology and limits

- Decomposition used and why.
- Reviewer assignments and skills loaded.
- Sampling strategy for any scope not read in full.
- Commands executed.
- Contract check: tracked tree `<unchanged | changed>`; if changed, list paths.
- Known limitations of this review.
```

---

## Style Rules

- Lead with the verdict. Do not bury it under methodology.
- One finding, one root cause. Split when a fix would differ.
- No finding without a location and evidence.
- No severity inflation. A report with three real HIGH findings beats one with
  twenty invented ones.
- Name strengths. A report without them reads as advocacy, not assessment.
- Keep estimates honest: label them as estimates and state the basis.
- Never reproduce secret values, personal data, or credentials.
- Do not include a fix as a patch. Recommend, locate, and explain; implementation
  is a separate, user-approved pass.
