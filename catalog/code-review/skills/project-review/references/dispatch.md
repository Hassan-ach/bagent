# Dispatch: Selecting Reviewers and Writing Briefs

This reference is loaded by the orchestrator during Phase 2 and Phase 3 of the
`project-review` skill. It answers two questions: *who reviews what*, and *what
exactly does each reviewer receive*.

## 1. Roster Discovery

Never hardcode agent IDs. Enumerate the live configuration:

```bash
node "<SKILL_DIR>/scripts/review-catalog.mjs" agents --readonly --dispatchable
node "<SKILL_DIR>/scripts/review-catalog.mjs" skills --match "<keywords>"
```

`agents --readonly --dispatchable` prints only agents that forbid edits and can
actually be launched as a child session. Agents that can write are unusable for
this workflow — not because they are bad, but because the review contract
forbids mutation. Primary-only agents cannot be launched by the `subagent` tool
even when they are read-only.

If the script cannot run, derive the roster from the project and global agent
directories plus `opencode.json`, and exclude any agent whose definition allows
`edit`.

## 2. Marker-to-Agent Map

Detect markers during Discovery, then choose from the roster. The table lists
preferred specialists; if one is missing or not read-only, use the fallback.

| Detected marker | Preferred read-only agent | Fallback |
|---|---|---|
| TypeScript / JavaScript application or library | `typescript-reviewer` | `code-reviewer` |
| React / Next.js / JSX | `react-reviewer` | `typescript-reviewer`, `code-reviewer` |
| Vue / Nuxt / Pinia | `vue-reviewer` | `typescript-reviewer`, `code-reviewer` |
| Python service, library, CLI | `python-reviewer` | `code-reviewer` |
| Django / DRF | `django-reviewer` | `python-reviewer` |
| FastAPI | `fastapi-reviewer` | `python-reviewer` |
| Go module or service | `go-reviewer` | `code-reviewer` |
| Rust crate or workspace | `rust-reviewer` | `code-reviewer` |
| Java / Spring Boot | `java-reviewer` | `code-reviewer` |
| Kotlin / Android / KMP | `kotlin-reviewer` | `code-reviewer` |
| Swift / iOS / macOS | `swift-reviewer` | `code-reviewer` |
| C# / .NET | `csharp-reviewer` | `code-reviewer` |
| C / C++ | `cpp-reviewer` | `code-reviewer` |
| PHP / Laravel | `php-reviewer` | `code-reviewer` |
| Ruby / Rails | `ruby-reviewer` | `code-reviewer` |
| Flutter / Dart | `flutter-reviewer` | `code-reviewer` |
| Godot / GDScript | `gdscript-reviewer` | `code-reviewer` |
| F# | `fsharp-reviewer` | `code-reviewer` |
| HarmonyOS / ArkTS | `harmonyos-app-resolver` | `code-reviewer` |
| Bengali text processing | `bengali-reviewer` | `code-reviewer` |
| SQL, schemas, migrations, ORM | `database-reviewer` **only if read-only** | `code-reviewer` + `postgres-patterns` / `mysql-patterns` |
| Performance-critical path | `performance-optimizer` **only if read-only** | `code-reviewer` + `react-performance` / `latency-critical-systems` |
| RAG, retrieval, embeddings, vector search | `rag-pipeline-reviewer` | `code-reviewer` |
| ML training, serving, feature pipelines | `mle-reviewer` | `code-reviewer` |
| Error handling, swallowed errors, fallbacks | `silent-failure-hunter` | `code-reviewer` |
| Test suite quality and coverage | `pr-test-analyzer` | `code-reviewer` + `tdd-workflow` |
| Type design and invariants | `type-design-analyzer` | `code-reviewer` |
| Comments and docstring accuracy | `comment-analyzer` | `code-reviewer` |
| Accessibility of web or native UI | `a11y-architect` **only if read-only** | `code-reviewer` + `accessibility` / `frontend-a11y` |
| Clinical, PHI, or CDSS code | `healthcare-reviewer` | `code-reviewer` |
| Architecture and boundaries | `architect` or `code-architect` | `code-explorer`, `project-reviewer` |
| Execution-path tracing | `code-explorer` | `project-reviewer` |
| Router/switch configuration | `network-config-reviewer` | `project-reviewer` |
| SEO and metadata for public web | `seo-specialist` | `code-reviewer` + `seo` |
| Documentation review | `code-reviewer` + docs skill, or `project-reviewer` | — |
| Nothing fits, or the scope is pure search | `explore` | `project-reviewer` with an explicit specialization brief |

Notes:

- "Only if read-only" means: trust the catalog output, not this table. The table
  names the ideal specialist; permissions decide.
- One agent per scope. Do not double-book a scope across two agents for coverage
  theater; allocate dimensions instead.
- The orchestrator may load a skill itself for the architecture and
  cross-component pass without spawning an agent.

## 3. Marker-to-Skill Map

Give each reviewer the smallest set of skills that changes its judgment — usually
one to three. Confirm IDs exist before dispatch.

| Marker / concern | Candidate skills |
|---|---|
| Language idioms | `typescript-patterns`, `python-patterns`, `golang-patterns`, `rust-patterns`, `kotlin-patterns`, `java-coding-standards`, `dotnet-patterns`, `cpp-coding-standards`, `swiftui-patterns`, `dart-flutter-patterns`, `perl-patterns` |
| Backend architecture | `backend-patterns`, `hexagonal-architecture`, `api-design`, `nestjs-patterns`, `springboot-patterns`, `django-patterns`, `fastapi-patterns`, `rails-patterns`, `laravel-patterns`, `quarkus-patterns` |
| Frontend | `react-patterns`, `react-performance`, `vue-patterns`, `nextjs-turbopack`, `frontend-patterns`, `frontend-a11y`, `accessibility`, `vite-patterns` |
| Data | `postgres-patterns`, `mysql-patterns`, `redis-patterns`, `prisma-patterns`, `database-migrations`, `clickhouse-io` |
| Async and jobs | `django-celery`, `error-handling`, `continuous-agent-loop` (for agent loops) |
| Security | `security-review`, `web-perimeter-owasp-2025-audit`, `agent-security-hardening`, `llm-trading-agent-security`, `defi-amm-security`, `healthcare-phi-compliance` |
| Reliability | `silent-failure-hunter` agent, `error-handling`, `deployment-patterns`, `latency-critical-systems` |
| Performance | `react-performance`, `performance-optimizer` agent, `benchmark`, `data-throughput-accelerator` |
| Testing | `test-collaboration`, `tdd-workflow`, `python-testing`, `golang-testing`, `rust-testing`, `kotlin-testing`, `react-testing`, `e2e-testing`, `pr-test-analyzer` agent |
| Infra and delivery | `kubernetes-patterns`, `terraform-patterns`, `docker-patterns`, `deployment-patterns`, `canary-watch` |
| ML / RAG | `mle-workflow`, `pytorch-patterns`, `rag-pipeline-reviewer` agent, `ml-adoption-playbook` |
| Docs and governance | `living-docs-governance`, `docs-governance`, `architecture-decision-records`, `code-tour` |
| Contracts | `contract-first`, `api-design`, `mcp-server-patterns` |
| Accessibility | `accessibility`, `frontend-a11y`, `a11y-architect` agent |
| i18n | `i18n-sync`, `bengali-nlp`, `yoruba-localization-testing` |
| Domain-specific | `healthcare-emr-patterns`, `healthcare-cdss-patterns`, `recsys-pipeline-architect`, `api-connector-builder` |

If a needed capability has no skill, say so in the brief and ask the reviewer to
apply general engineering judgment, then record the gap in the report's
"skill gaps" appendix. Reviewers must not create skills mid-review.

## 4. Dimension Checklists

Include only the assigned dimensions in each brief. These are prompts for
judgment, not boxes to tick mechanically.

**Correctness** — error paths, boundary conditions, null/empty handling, off-by-one,
integer and float precision, timezone and locale, concurrency and ordering, retry
duplication, partial failure, resource cleanup, state that can diverge.

**Architecture and design** — actual boundaries versus intended ones, dependency
direction, cycles, layer leakage, abstraction fit, duplication of concerns,
coupling to frameworks, testability, extension points, consistency of patterns.

**Security** — trust boundaries, input validation, authn/authz on every entry
point, object-level authorization, injection (SQL/command/template/path), SSRF,
deserialization, file upload, secret handling, crypto usage, session and token
lifetime, CORS/CSRF, rate limiting, logging of sensitive data, dependency risk,
unsafe defaults, tenant isolation.

**Performance and scalability** — algorithmic complexity, N+1 queries, missing
indexes, unbounded reads, payload size, caching correctness, memory growth,
blocking work on hot paths, connection pool sizing, fan-out amplification, cold
start, backpressure.

**Reliability and error handling** — error propagation, swallowed exceptions,
silent fallbacks, timeouts, retries with jitter and idempotency, circuit breaking,
graceful degradation, health checks, startup validation, shutdown behavior,
queue poison messages, consistency under failure.

**Testing** — what the tests actually assert, coverage of failure and boundary
paths, flakiness, test isolation, fixture realism, mock drift from real contracts,
integration and E2E coverage of critical flows, missing regression tests for
known bugs.

**Documentation** — accuracy against code, setup reproducibility, API and contract
docs, operational runbooks, architecture decisions, stale examples, undocumented
environment requirements, missing security and migration guidance.

**Language and framework idioms** — idiomatic error handling, type usage, resource
management, framework conventions, deprecated APIs, anti-patterns the ecosystem
warns about, version-appropriate features.

**Data** — schema design, keys and indexes, constraints, migration safety and
reversibility, backfill strategy, retention, consistency guarantees, transaction
boundaries, data classification.

**API and contracts** — request/response compatibility, versioning, pagination,
error format, idempotency, enum and nullable evolution, breaking changes, schema
validation, generated client drift.

**UI and accessibility** — semantic structure, labels, focus order, keyboard
paths, contrast, target size, announcements, reduced motion, responsive breakage,
loading and error states.

**Dependencies and supply chain** — pinned versions, abandoned packages, duplicate
runtimes, known-vulnerable ranges, unnecessary surface, lockfile integrity,
post-install scripts, license risk.

**Infra and delivery** — environment parity, secret injection, rollback path,
health probes, resource limits, migration ordering during deploy, CI coverage of
the real pipeline, blast radius.

## 5. Reviewer Brief Template

Copy, fill, and send. Keep it under roughly 60 lines; the reviewer needs
constraints and scope, not a second copy of this skill.

```markdown
You are a scoped reviewer in a read-only whole-project review. Return evidence,
not fixes.

## Target
- Project root: <ABS_ROOT>
- Your scope: <SCOPE_NAME>
- Paths you own: <PATH_LIST>
- Out of scope for findings: every other path. You may read callers, imported
  modules, and configuration outside your paths to understand integration; report
  concerns found there as integration notes, not findings.
- Project type / stack: <ONE_LINE>
- Why this scope exists: <ROLE_AND_RISK>

## Read-Only Contract (hard)
- Do not modify any file. No edit/write/patch, no formatters, no codegen, no
  package installs, no migrations, no git write commands.
- Do not run commands that write into the project. Read, grep, glob, and inspect
  git history freely.
- Do not ask the user questions. If blocked, state the blocker in your report.
- Network is unavailable; rely on the repository and your loaded skills.

## Evidence Rules
- Every finding cites `path:line` (or `path:start-end`) and quotes the decisive
  snippet.
- Label each finding: Verified (traced in code or reproduced), Likely (strong
  static signal, one unconfirmed link), Unverified (hypothesis).
- No speculative bugs. If you cannot support it, put it under "risks to validate".
- Severity reflects impact and reachability, not fix effort.

## Dimensions to review
<SELECT 1-4 DIMENSIONS AND PASTE THEIR CHECKLISTS FROM SECTION 4>

For each dimension also answer: what is done well here? A report with no
strengths is a failed report.

## Skills to load
<SKILL_ID_1> — <why>
<SKILL_ID_2> — <why>
Load them before forming conclusions. Do not load unrelated skills.

## Method
1. Read the manifests, entry points, and tests for your paths before broad reading.
2. Trace the main request/data path end to end.
3. Inspect the highest-risk code first: auth, money, data mutation, concurrency,
   external I/O, public API.
4. Check what the tests prove, not what filenames suggest.
5. Compare implementation against the framework and language conventions.
6. Stop when the scope is covered; do not read every line of low-risk utility code.

## Output (exact structure)
### Scope summary
<3-6 sentences: what this code does, how it is structured, overall quality>

### Commands run
- `<command>` — <result / why skipped>

### Coverage
- Files read: <count> / <scope total>
- Not reviewed and why: <list or "none">

### Findings
For each, in severity order:

- **[<SEVERITY>] <short title>**
  - Location: `<path>:<line>`
  - Dimensions: <dimension tags>
  - Confidence: Verified | Likely | Unverified
  - Evidence: <quoted snippet plus the reasoning chain>
  - Impact: <what breaks, for whom, under what conditions>
  - Recommendation: <specific, minimal, actionable>
  - Cross-component: yes | no

### Strengths
- <what is notably good>

### Integration notes
- <suspected issue outside your scope, with the file that led you there>

### Risks to validate
- <unverifiable suspicion and what evidence would settle it>

### Skill gaps
- <capability you needed that no available skill covered>

Do not exceed 12 findings unless the scope is genuinely severe; prefer the most
consequential issues over exhaustive nitpicking.
```

## 6. Dispatch Mechanics

- Issuing all `subagent` calls in one message launches them in parallel. They run
  in the background; the orchestrator receives a report per child as each goes
  idle.
- Confirm each child actually started. A reviewer whose pinned model or provider
  is unavailable fails to launch; relaunch that scope on a read-only fallback
  (the language reviewer, `code-reviewer`, `explore`, or `project-reviewer`) and
  note the substitution in the coverage appendix. Never leave a scope silently
  uncovered.
- Give every child a unique scope name and disjoint owned paths. Overlap wastes
  tokens and produces duplicate findings.
- Pass absolute paths. Children start with fresh context and do not inherit your
  discovery.
- Tell children which skills to load by exact ID. They can also read
  `<SKILL_DIR>/references/severity-and-evidence.md` for the severity rubric; pass
  the absolute path.
- Do not tell a child to "review the whole repo" unless the repo is genuinely
  small. That is how coverage becomes shallow.
- Keep a dispatch table so aggregation can attribute every finding.

## 7. Fallback Reviewer

When no read-only specialist fits, launch `project-reviewer` as the child with a
brief whose header reads:

```
Specialization: <e.g., Go service correctness and concurrency>
Load these skills: golang-patterns, error-handling
Ignore build/test tooling; another reviewer covers delivery.
```

The fallback is a full agent, not a lesser one. It carries the same read-only
contract by permission and by instruction.
