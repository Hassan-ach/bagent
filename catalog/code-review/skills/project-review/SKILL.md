# Project Review

A general-purpose, read-only review system. It makes no assumption that a project
is a monorepo, a service fleet, or a single application. It discovers the real
structure, spends review effort where risk concentrates, and reports only what it
can support with evidence.

## When to Use

- "Review this entire project / repo / codebase."
- Taking over or inheriting an unfamiliar repository.
- Periodic architecture, quality, security, and maintainability audit.
- Pre-acquisition, pre-sale, or pre-migration technical due diligence.
- Before a major refactor, split, or rewrite, to establish the baseline.
- Preparing for a release when no prior whole-project baseline exists.

## When Not to Use

- Reviewing uncommitted changes or a pull request: use `/code-review`,
  `/review-pr`, or `/orch-review`.
- A single concern already covered by a focused skill: `/security`,
  `security-review`, `production-audit`, `verification-loop`.
- A brand-new empty scaffold with no meaningful code: say so and stop.
- A request to fix, refactor, or modernize: this workflow never writes.

## Non-Negotiables

1. **Read-only.** No edits, formatters, codegen, installs, migrations, or git
   writes. Only the optional `--save` report file may be created.
2. **Evidence over intuition.** Every finding cites a file and line, or a command
   and its output. Distinguish verified from suspected.
3. **Adaptive decomposition.** Scopes come from the project, not from a template.
4. **Bounded cost.** Use the fewest reviewers that cover the project. Respect the
   agent budget.
5. **Honest coverage.** A dimension that did not run is reported as missing, not
   assumed healthy.
6. **No duplicate effort.** Disjoint scopes by default; integration notes allowed.

## Arguments

| Argument | Meaning | Default |
|---|---|---|
| `path` | Root or subdirectory to review | cwd |
| `--focus <dims>` | Subset of dimensions | all |
| `--depth quick\|standard\|deep` | Intensity | `standard` |
| `--max-agents N` | Reviewer ceiling | `6` |
| `--no-checks` | Skip lint/typecheck/test/build | checks enabled |
| `--checks` | Force checks (already the default) | — |
| `--save` | Write report file | print only |
| `--exclude <glob>` | Exclude paths, repeatable | vendor/generated |

## Invocation

- **TUI:** `/project-review [args]` — the command selects the read-only
  `project-reviewer` agent.
- **CLI:** `opencode run --agent project-reviewer "/project-review [args]"`.
  The agent flag is required: CLI command expansion does not apply a markdown
  command's `agent` frontmatter, and a writable agent must never run this review.
- **From another agent:** load this skill and act as the orchestrator only if
  that agent is read-only; otherwise dispatch `project-reviewer` as a single
  read-only subagent and note that fan-out was not possible at this depth (a
  child cannot launch reviewers).

If the running agent has `edit`, `write`, or `patch` available, stop before
reading the project: the read-only guarantee is part of the result.

## Phase 0 — Preflight

Do this before reading code.

1. Resolve the target root. Confirm it is a directory. Change nothing.
2. Confirm the runtime is read-only. If a write tool is available, stop and report
   the invocation error described above.
3. Establish the mutation baseline:

   ```bash
   git -C "<root>" rev-parse --show-toplevel
   git -C "<root>" rev-parse HEAD
   git -C "<root>" status --porcelain
   ```

   If it is not a git repository, record a file-list fingerprint instead:

   ```bash
   git -C "<root>" ls-files 2>/dev/null || find "<root>" -type f -not -path '*/node_modules/*' | sort | sha256sum
   ```

4. Enumerate the review roster, filtered to read-only and dispatchable agents:

   ```bash
   node "<SKILL_DIR>/scripts/review-catalog.mjs" agents --readonly --dispatchable
   ```

   Columns are `id`, `mode`, `edit`, `readonly`, `dispatchable`, `description`.
   Only `dispatchable: yes` agents can be launched by the `subagent` tool; a
   primary-only agent cannot. Use `--json` when you need to filter
   programmatically. If no specialist is read-only, the fallback is
   `project-reviewer` itself; the built-in `explore` agent is a generic
   read-only fallback for search-heavy scopes.
5. Enumerate candidate skills by keyword, never by dumping all 300+:

   ```bash
   node "<SKILL_DIR>/scripts/review-catalog.mjs" skills --match "python|pytest|typing"
   ```

6. Note the mode: checks enabled or `--no-checks`. If checks are enabled, confirm
   the project has real scripts to run and that the working tree is clean enough
   that check output is attributable to the current state.
7. Announce the plan in one short block: target, detected scale, intended reviewer
   count, checks on/off, and any exclusions.

## Phase 1 — Discovery

One compact pass. Do not read source files in bulk yet.

### 1.1 Inventory

Use `git ls-files` when available; it respects ignore rules and is fast. Capture:

- Top-level layout (two levels, excluding `node_modules`, `vendor`, `dist`,
  `build`, `.git`, `target`, `.venv`, `__pycache__`, `.next`, `out`, `coverage`).
- Language mix by extension and line count.
- Total tracked files, source files, and test files.
- Largest source files and directories.

```bash
git ls-files | wc -l
git ls-files | sed 's/.*\.//' | sort | uniq -c | sort -rn | head -20
git ls-files | xargs -r wc -l 2>/dev/null | sort -rn | head -30
```

### 1.2 Stack and boundaries

Detect, by file existence:

- **Manifests:** `package.json`, `pyproject.toml`, `requirements*.txt`, `go.mod`,
  `Cargo.toml`, `pom.xml`, `build.gradle*`, `Gemfile`, `composer.json`,
  `*.csproj`, `*.sln`, `Package.swift`, `pubspec.yaml`, `mix.exs`, `dune-project`,
  `CMakeLists.txt`, `Makefile`, `flake.nix`, `rebar.config`.
- **Workspaces and packages:** `pnpm-workspace.yaml`, `package.json#workspaces`,
  `lerna.json`, `nx.json`, `turbo.json`, `rush.json`, `go.work`, Cargo
  `[workspace]`, Gradle `settings.gradle*`, Maven modules, `pkg/`, `packages/`,
  `apps/`, `services/`, `cmd/`, `internal/`, `src/`.
- **Frameworks and runtimes:** `next.config.*`, `vite.config.*`, `angular.json`,
  `nuxt.config.*`, `svelte.config.*`, Django `manage.py`/`settings.py`, FastAPI
  `main.py` with `FastAPI(`, Flask app factory, Rails `config/application.rb`,
  Spring `@SpringBootApplication`, Laravel `artisan`, Phoenix `mix.exs`,
  Flutter `pubspec.yaml`, .NET `Program.cs`, Godot `project.godot`.
- **Delivery and infra:** `Dockerfile*`, `docker-compose*`, `*.tf`, `helm/`,
  `k8s/`, `kustomization*`, `serverless.yml`, `.github/workflows/`, `Jenkinsfile`,
  `.gitlab-ci.yml`, `Procfile`, `fly.toml`, `vercel.json`, `netlify.toml`.
- **Data:** migrations, `schema.prisma`, `*.sql`, ORM models, `alembic.ini`,
  Flyway/Liquibase dirs, Redis/RabbitMQ/Kafka clients, S3/GCS clients.
- **Docs and governance:** `README*`, `CONTRIBUTING*`, `AGENTS.md`, `CLAUDE.md`,
  `docs/`, `adr/`, `ARCHITECTURE*`, `SECURITY*`, `CHANGELOG*`, `openapi*`,
  `swagger*`, `*.proto`, `*.graphql`.
- **Quality gates:** lint/format/test config, coverage config, CI steps,
  pre-commit hooks, lockfiles, `.env.example`.

Read the manifests and top-level docs — not the source tree.

### 1.3 Risk markers

Locate, without judging yet:

- Authentication, authorization, session, token, crypto, and secret handling.
- Payments, billing, financial calculation, quotas.
- Migrations, schema changes, destructive deletes, data imports.
- Concurrency: threads, workers, queues, consumers, cron, schedulers, locks.
- External I/O: HTTP clients, retries, timeouts, webhooks, third-party SDKs.
- Parsers, deserializers, file uploads, template rendering, shell execution.
- Public API surface: routes, RPC, GraphQL, CLI, SDK exports, events.
- High-churn files (`git log --since="1 year ago" --name-only`) and files with
  many authors — churn concentrates defects.

### 1.4 Decomposition

Choose the decomposition that matches reality, in this priority order:

1. **Workspace packages / services** — one scope per deployable or publishable
   unit, grouped when small.
2. **Applications and shared libraries** — app scopes plus one shared scope.
3. **Layered modules** — API/transport, domain, persistence, UI, jobs, infra.
4. **Feature slices** — when the codebase is organized by feature, not layer.
5. **Risk slices** — for small or flat repos, group by risk: auth/data path,
   I/O and integrations, core logic, tooling and docs.

Never create a scope with no files. Never split a cohesive module merely to reach
an agent count. Mark each scope with: paths, languages, role, risk level, and
estimated size (files, LOC).

### 1.5 Discovery output

A compact inventory (target roughly 40–80 lines):

```
Target: <path>
VCS: <git sha / none>  Scale: <files> files, <source LOC> LOC, <languages>
Type: <library | app | monorepo | service fleet | infra | mixed>
Stack: <languages, frameworks, data stores, transports>
Quality gates: <lint, typecheck, tests, build, CI>
Docs: <README, docs/, ADRs, specs>
Scopes:
  S1 <name> — <paths> — <languages> — <risk> — <size>
  ...
Cross-cutting: <shared libs, config, CI, infra, docs>
Top risks to probe: <short list>
```

## Phase 2 — Plan

Build the review plan before dispatching.

### 2.1 Reviewer budget

| Project scale | Reviewers |
|---|---|
| ≤ 50 source files or ≤ 5k LOC | 1 |
| Single app, ≤ 300 source files | 2–3 |
| Multi-package or multi-service | 1 per major scope, grouped to stay within budget |
| Monorepo with > 8 scopes | Group low-risk scopes; cover high-risk scopes individually |
| Infra- or docs-dominant repo | 1 code/docs reviewer + 1 infra/config reviewer |

`--max-agents` is a hard ceiling, not a target. `quick` uses at most 2.

### 2.2 Assignment rules

For each scope choose a **primary lens** and at most three secondary lenses:

- Primary: correctness, maintainability, and framework idioms for that scope.
- Secondary: security, performance, reliability, testing, accessibility, data,
  API contract, documentation — only where the scope makes them material.

Dimension coverage across the plan must include every focus dimension. Assign
each dimension to at least one reviewer, and prefer the scope where it is most
concentrated.

### 2.3 Agent and skill selection

For each scope, pick the best read-only agent from the roster, then the 1–3
skills that sharpen it. See `references/dispatch.md` for the marker-to-agent and
marker-to-skill mapping, and the brief template.

If the ideal specialist is not read-only, do not use it. Either pick another
read-only agent or fall back to `project-reviewer` with an explicit brief naming
the specialization and the skills to load.

### 2.4 Scope sizing

Target ≤ 30–40 source files or ≤ 4k LOC per reviewer. Above that:

- Split along directory or package boundaries, or
- Keep the scope but give an explicit priority order: entry points, request/data
  paths, auth and money paths, high-churn files, shared utilities, then the rest.
- State the sampling strategy in the final report's coverage section.

### 2.5 Plan output

A short table: scope, reviewer agent, skills, dimensions, paths, priority. Do not
paste the full briefs into the plan.

## Phase 3 — Dispatch

Launch all reviewers in a single turn so they run concurrently. Children cannot
spawn further subagents, so each brief must be self-contained.

Every brief must include:

1. **Role and target** — project root, scope paths, scope role.
2. **Read-only contract** — no edits, installs, formatters, codegen, migrations,
   git writes, or questions. No network. Integration notes are allowed; fixes are
   not.
3. **Evidence rules** — cite `path:line`; quote the relevant snippet; label each
   finding `Verified`, `Likely`, or `Unverified`; no speculative bugs.
4. **Dimension checklist** — only the assigned dimensions, with the specific
   questions to answer.
5. **Skills to load** — exact skill IDs, with a one-line reason each.
6. **Boundaries** — what is out of scope, permission to read callers or imported
   modules for context, and how to report a suspected cross-scope issue
   (integration note, not a finding).
7. **Output schema** — the findings block plus a short scope summary and the
   commands that were run.
8. **Budget** — read only what the task needs; stop at breadth over depth once the
   scope is covered.

Full template and mapping: `references/dispatch.md`.

## Phase 4 — Verify and aggregate

Children return evidence, not verdicts.

### 4.1 Normalize

Convert every finding to the canonical record: id, scope, severity, confidence,
title, location, evidence, impact, recommendation, dimensions, cross_component.

### 4.2 Deduplicate

Fingerprint on normalized `path:line` + root cause + rule. Merge duplicates,
keeping the strongest evidence and the clearest reproduction. One merged finding
lists every affected location.

### 4.3 Resolve conflicts

When reviewers disagree, prefer evidence in this order: reproducible command
output > direct code trace > configuration inference > convention. If the dispute
survives, keep both positions, label the item `disputed`, and explain what would
settle it.

### 4.4 Verify

For every CRITICAL and HIGH finding:

1. Re-read the cited lines and enough surrounding context to confirm the claim.
2. Trace the path that makes it reachable; check for guards elsewhere
   (middleware, validation, feature flags, schema constraints, tests that prove
   different behavior).
3. Attempt to refute it. If refuted, downgrade or drop it with a note.
4. Only then confirm severity.

Use a separate verifier subagent for high-stakes findings when budget allows,
instructed to refute rather than agree. `deep` mode also verifies MEDIUM findings.

### 4.5 Cross-component pass

Run this as the orchestrator, optionally with an architecture lens loaded:

- Contracts between scopes: request/response shapes, event schemas, shared types.
- Duplicated abstractions and divergent implementations of the same concern.
- Coupling and cycles: who imports whom, and whether boundaries are real.
- Configuration and environment drift across deployables.
- Observability, error propagation, and retry semantics across boundaries.
- Consistency of auth, validation, logging, and error formats.
- Migration and rollout order: does this deploy safely as a unit?
- Documentation and test coverage of integration seams.

Cross-component findings are often the most valuable and are never produced by
any single scoped reviewer. Budget time for this pass.

### 4.6 Contract check

Re-run the preflight baseline. If the tracked tree changed, report exactly what
changed and treat the report as untrusted.

## Phase 5 — Report

Use `references/report-template.md` exactly. In short:

1. Executive summary: verdict, health score, top three actions, coverage.
2. Overall project health: per-dimension ratings with one-line rationale.
3. Architecture review: actual structure, boundaries, strengths, risks.
4. Findings by severity: CRITICAL, HIGH, MEDIUM, LOW.
5. Findings by component or service.
6. Cross-component and integration issues.
7. Security and performance concerns.
8. Testing and documentation gaps.
9. Recommendations and improvements.
10. Prioritized action plan: P0–P3 with effort, risk, and owner hint.
11. Appendices: unverified risks, disputed items, skill gaps, coverage and
    methodology, commands run.

Every finding: location, explanation, impact, evidence, confidence, recommended
solution. Severity reflects impact and reachability, not repair effort.

## Failure Modes

| Situation | Response |
|---|---|
| Not a git repo | Fingerprint files instead; skip churn and diff-based checks; note the limitation |
| No read-only specialist for a stack | Fall back to `project-reviewer` with the specialization in the brief |
| Reviewer fails to launch or times out | Relaunch the scope on a read-only fallback; if it still fails, report the missing scope and dimension and lower confidence |
| Checks fail to run (missing deps) | Record the exact error; do not install dependencies |
| Checks mutate tracked files | Stop the check, report a contract violation, lower confidence |
| Huge repository | State scale, use risk-based scoping, and record what was sampled |
| Generated/vendored code dominates | Exclude by default and say so; review only if it is the deliverable |
| Secret-looking value found | Report location and type only; never reproduce the value; recommend rotation |
| User asks for fixes mid-review | Finish the read-only report, then offer a separate implementation pass |

## Anti-Patterns

- Dispatching one reviewer per directory to look thorough.
- Reporting style nits as HIGH to appear rigorous.
- Claiming coverage that did not happen.
- Letting a reviewer's confident prose substitute for verification.
- Treating absent tests as proof of broken behavior, or present tests as proof of
  correctness.
- Rewriting the architecture in the report instead of assessing it.
- Duplicating the same finding under five components.
