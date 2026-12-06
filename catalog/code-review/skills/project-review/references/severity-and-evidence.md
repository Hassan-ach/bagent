# Severity, Evidence, and Verification

Shared rubric for the orchestrator and every reviewer. Consistency here is what
makes the final report trustworthy.

## 1. Evidence Classes

| Class | Definition | Allowed use |
|---|---|---|
| **Verified** | The behavior is traced in code end to end, or reproduced by a command whose output is recorded, or contradicted by an existing test. | May be reported and counted in severity totals. |
| **Likely** | Strong static signal with at most one unconfirmed link (for example, a guard may exist in middleware that was not traced). | May be reported at its stated severity, with the missing link named. |
| **Unverified** | Hypothesis, convention-based concern, or a pattern that usually indicates a problem. | Only in the "risks to validate" appendix. Never listed as a confirmed finding. |

Any finding without a quoted location is Unverified by definition.

## 2. Severity Rubric

Severity measures impact × reachability. It does not measure repair effort, style
preference, or how interesting the finding is.

### CRITICAL

- Exploitable vulnerability reachable from an untrusted boundary: auth bypass,
  injection, SSRF with credentials, deserialization of untrusted data, tenant
  isolation break.
- Committed secret or credential with real blast radius.
- Data loss, corruption, or irreversible migration risk on a normal path.
- Guaranteed outage or total feature failure on the primary path.
- Silent financial or quota error affecting users or billing.

### HIGH

- Real defect on a common path: wrong result, crash, race, deadlock, or
  unbounded resource growth under normal load.
- Missing authorization or validation on a sensitive route that is not directly
  exploitable without another precondition.
- Swallowed failure that produces incorrect persistent state.
- Breaking API or schema change without compatibility handling.
- Security weakness requiring an unusual but plausible precondition.

### MEDIUM

- Performance problem that appears at realistic scale: N+1 queries, missing index
  on a growing table, unbounded payload, blocking call on a hot path.
- Architectural inconsistency that raises future defect risk.
- Weak or misleading tests on an important path.
- Error handling that degrades diagnosability without losing data.
- Deprecated API or pattern with a supported replacement.
- Documentation that would cause a competent engineer to make a wrong move.

### LOW

- Naming, structure, or readability that slows maintenance.
- Minor documentation drift with no operational consequence.
- Small duplication, dead code, or consistency nit.
- Optional hardening with no identified attack path.

### Modifiers

- **Upgrade one level** when the code sits on an auth, payment, migration, or
  data-deletion path, or when the project has no test coverage there.
- **Downgrade one level** when a compensating control is verified: schema
  constraint, upstream validation, feature flag off by default, sandboxed runtime.
- **Never** upgrade for effort, "best practice", or aesthetic preferences.
- A finding that is real but unreachable in the current deployment is at most
  MEDIUM; state the condition that would make it reachable.

## 3. Finding Quality Bar

A finding is admissible only when it has all of:

1. **Location** — `path:line` or a tight range.
2. **Evidence** — the decisive snippet and the chain from input to consequence.
3. **Impact** — what breaks, for whom, under what conditions.
4. **Reachability** — how an attacker, user, or load actually gets there.
5. **Recommendation** — specific and minimal, not "improve this".
6. **Confidence** — one of the three evidence classes.

Reject findings that are:

- Preferences dressed as defects ("should use a different library").
- Framework defaults restated as bugs without evidence the default is wrong.
- Missing-feature requests unrelated to correctness or risk.
- Style issues already enforced by a formatter or linter the project uses.
- Claims about generated or vendored code the project does not own.
- Secret-looking strings that are obviously test fixtures — verify before
  reporting, and never reproduce a real secret value.

## 4. Secret Handling

When a credential, token, or key appears to be real:

- Report the file and line, the credential type, and whether it is in git history.
- Never print the value, not even partially, not even hashed.
- Recommend revocation and rotation first, removal from history second.
- Do not test the credential against any service.

## 5. Deduplication

Fingerprint each finding:

```
fingerprint = normalized_path + ":" + line + "|" + root_cause_key + "|" + rule
```

- `normalized_path` — project-relative, forward slashes, no line ranges.
- `root_cause_key` — short slug such as `missing-authz`, `n+1-query`,
  `swallowed-error`, `unbounded-read`.
- `rule` — the specific pattern or invariant violated.

Merge duplicates into one record:

- Keep the highest **verified** severity; never sum severities.
- Keep the strongest evidence and the clearest reproduction.
- List every affected location, grouping ranges.
- Attribute contributing reviewers in the appendix, not in the finding body.

Do not merge findings that share a symptom but have different root causes. Two
missing authorization checks in two handlers are one class of defect but two
actionable locations; report the class once with both locations.

## 6. Conflict Resolution

When reviewers disagree, apply this evidence hierarchy:

1. Reproduced command output.
2. Direct code trace including all callers.
3. Configuration, schema, or type-level enforcement.
4. Framework or language documentation and conventions.
5. Reviewer judgment.

Rules:

- Re-read the disputed code yourself before deciding.
- A guard anywhere on the real path defeats the finding; a guard on a different
  path does not.
- If the dispute cannot be settled with available evidence, keep the item,
  label it `disputed`, state both positions, and name the evidence that would
  settle it. Do not silently pick a side.
- Never average severities to resolve a dispute.

## 7. Adversarial Verification

Apply to every CRITICAL and HIGH finding; in `deep` mode, to MEDIUM as well.

```
Step 1  Re-read the cited lines plus the surrounding function.
Step 2  Trace the path that reaches them: route, job, CLI, event, UI action.
Step 3  Look for guards elsewhere: middleware, decorators, validation schemas,
        database constraints, feature flags, callers that sanitize.
Step 4  Attempt refutation: construct the strongest argument that this is safe.
Step 5  Decide: confirm, downgrade, or drop. Record the reason.
```

For high-stakes findings, dispatch a verifier subagent with a brief that says:
"Your job is to refute this finding. Read the cited code and its callers. If it
holds, say so and state the weakest link in the evidence."

Each verification outcome is recorded so the report can state, for example,
"12 raw findings → 7 unique → 5 confirmed → 2 refuted".

## 8. Coverage Accounting

The report must state:

- Scopes reviewed and reviewer assigned to each.
- Files read versus files in scope.
- Any sampling strategy used and why.
- Dimensions that ran, and dimensions that did not.
- Checks executed, with exact commands and results.
- Findings verified, disputed, refuted, and unverified.

A review with 60% coverage can be useful. A review that hides its 60% coverage is
not.
