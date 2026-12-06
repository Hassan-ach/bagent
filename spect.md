# Universal Agent Toolkit (UAT)

-----
NOTE: the project name is bagent
it will be writen in golang
-----

## Project Specification and Implementation Plan

## 1. Vision

Build a centralized, modular ecosystem for coding-agent configurations.

The system provides:
- A centralized repository of reusable skills, subagents, commands, rules, and workflows.
- A category-based organization system.
- A CLI to explore, select, install, update, and remove capabilities.
- A project configuration mechanism that assembles selected capabilities into a local `.agents/` directory.
- Compatibility with major coding harnesses through native configuration adapters.
- Dependency management and versioning for reusable components.

The objective is to avoid maintaining separate collections of coding-agent configurations for every project and every harness.

**Core principle: Define once, select per project, reuse everywhere.**

---

## 2. Main Architecture

The system consists of three major components:

1. **Central Catalog:** The source of truth for all reusable agent resources.
2. **CLI:** The interface for discovering and managing resources.
3. **Project Runtime:** The installed configuration inside each project.

### High-level architecture

```text
                 Universal Agent Toolkit
                           |
              +------------+------------+
              |                         |
         Central Catalog            CLI
              |                         |
       +------+------+           +------+------+
       |      |      |           |      |      |
     Skills Agents Commands    Browse  Select  Manage
       |      |      |           |      |      |
       +------+------+           +------+------+
              |                         |
              +------------+------------+
                           |
                    Project Generator
                           |
                     Target Project
                           |
                       .agents/
                           |
             +-------------+-------------+
             |             |             |
           Skills        Agents       Commands
             |             |             |
             +-------------+-------------+
                           |
                  Harness Adapters
                           |
          Claude / OpenCode / Codex / Cursor
                  Gemini / Copilot / ...
```

---

## 3. Central Catalog Structure

The catalog should be organized by category rather than by coding harness.

```text
universal-agent-toolkit/
│
├── catalog/
│   │
│   ├── languages/
│   │   ├── rust/
│   │   │   ├── skills/
│   │   │   ├── agents/
│   │   │   ├── commands/
│   │   │   └── rules/
│   │   │
│   │   ├── java/
│   │   ├── go/
│   │   ├── typescript/
│   │   ├── python/
│   │   ├── cpp/
│   │   └── ...
│   │
│   ├── engineering/
│   │   ├── architecture/
│   │   ├── clean-code/
│   │   ├── design-patterns/
│   │   ├── refactoring/
│   │   └── performance/
│   │
│   ├── testing/
│   │   ├── unit-testing/
│   │   ├── integration-testing/
│   │   ├── e2e-testing/
│   │   ├── tdd/
│   │   └── test-automation/
│   │
│   ├── code-review/
│   │   ├── general/
│   │   ├── security/
│   │   ├── performance/
│   │   ├── architecture/
│   │   └── language-specific/
│   │
│   ├── planning/
│   │   ├── requirements/
│   │   ├── specification/
│   │   ├── technical-design/
│   │   ├── task-breakdown/
│   │   └── estimation/
│   │
│   ├── project-management/
│   │   ├── agile/
│   │   ├── scrum/
│   │   ├── project-tracking/
│   │   ├── documentation/
│   │   └── reporting/
│   │
│   ├── devops/
│   │   ├── docker/
│   │   ├── kubernetes/
│   │   ├── terraform/
│   │   ├── ci-cd/
│   │   └── observability/
│   │
│   ├── databases/
│   │   ├── postgresql/
│   │   ├── mysql/
│   │   ├── redis/
│   │   └── mongodb/
│   │
│   ├── security/
│   │   ├── secure-coding/
│   │   ├── threat-modeling/
│   │   ├── dependency-audit/
│   │   └── vulnerability-analysis/
│   │
│   ├── ai-llm/
│   │   ├── llm-integration/
│   │   ├── rag/
│   │   ├── agents/
│   │   └── evaluation/
│   │
│   └── general/
│       ├── git/
│       ├── documentation/
│       ├── debugging/
│       └── research/
│
├── schemas/
├── templates/
├── adapters/
├── profiles/
├── cli/
├── tests/
└── docs/
```

Each category can contain any combination of skills, agents, commands, and rules.

A category should not be forced to contain all resource types.

---

## 4. Resource Types

The catalog should support five primary resource types.

### 4.1 Skills

Reusable knowledge and procedures that coding agents can load when needed.

Examples:
- Rust async programming.
- Java Spring Boot development.
- PostgreSQL query optimization.
- Test-driven development.
- Secure code review.
- Technical specification writing.

Skills should contain:
- Description.
- Instructions.
- Usage conditions.
- Required dependencies.
- References and examples.
- Optional scripts or supporting resources.

### 4.2 Agents

Specialized subagents with clearly defined responsibilities.

Examples:

**Programming**
- Rust Developer.
- Java Backend Developer.
- Go Developer.
- Database Engineer.

**Engineering**
- Software Architect.
- Performance Engineer.
- Security Engineer.

**Project Management**
- Technical Project Manager.
- Requirements Analyst.
- Technical Writer.

**Quality**
- Code Reviewer.
- Test Engineer.
- Security Auditor.

Agents should define:
- Name and description.
- Role and responsibilities.
- Instructions.
- Expected inputs and outputs.
- Available tools or permission requirements.
- Skills they depend on.
- Model configuration where supported.

### 4.3 Commands

Reusable actions exposed through a harness's command mechanism.

Examples:
- `/plan`: Create an implementation plan.
- `/review`: Review current changes.
- `/test`: Run and analyze tests.
- `/refactor`: Plan and execute a refactoring.
- `/audit`: Perform a security audit.
- `/document`: Generate technical documentation.

Commands should define:
- Command name.
- Description.
- Arguments.
- Execution instructions.
- Expected output.
- Required skills or agents.

### 4.4 Rules

Persistent engineering constraints.

Examples:
- Follow TDD.
- Never introduce unsafe Rust without justification.
- Use dependency injection.
- Maintain Clean Architecture boundaries.
- Require integration tests for database changes.
- Follow project naming conventions.

### 4.5 Workflows

Multi-step processes that coordinate skills, agents, and commands.

Examples:
- Specification → Design → Implementation → Review.
- Bug investigation → Root cause analysis → Fix → Regression testing.
- Feature implementation → Tests → Documentation → Final review.

Workflows should describe execution order, dependencies, checkpoints, and expected deliverables.

---

## 5. Resource Metadata and Manifest

Every resource should have a standardized manifest.

Example:

```yaml
id: rust-async-development
name: Rust Async Development
version: 1.0.0

type: skill
category: languages/rust

description: >
  Guidelines for developing asynchronous Rust applications.

tags:
  - rust
  - async
  - tokio

dependencies:
  - rust-error-handling

compatibility:
  harnesses:
    - opencode
    - claude
    - codex
    - cursor

files:
  - SKILL.md
  - references/
  - examples/

requirements:
  languages:
    - rust

```

The manifest should support:
- Unique identifiers.
- Semantic versioning.
- Resource dependencies.
- Compatibility declarations.
- Tags and categories.
- File definitions.
- Optional platform and tool requirements.
- Deprecation metadata.

Use a JSON Schema or equivalent validation mechanism to validate manifests.

---

## 6. CLI Design

The CLI is the main user interface.

A possible name is `uat`.

### 6.1 Main commands

```bash
uat init
uat browse
uat search
uat add
uat remove
uat list
uat update
uat sync
uat doctor
uat profile
uat export
uat validate
```

### 6.2 Initialize a project

```bash
uat init
```

Interactive configuration:

1. Detect the project directory.
2. Detect programming languages.
3. Detect frameworks and infrastructure.
4. Ask which engineering capabilities are required.
5. Ask which harnesses are used.
6. Display recommended resources.
7. Let the user select resources.
8. Resolve dependencies.
9. Preview installation.
10. Generate the project configuration.

Example selection:

```text
Project: unifs

Languages:
  [x] Rust
  [ ] Go
  [ ] Java
  [ ] TypeScript

Engineering:
  [x] Software Architecture
  [x] Clean Code
  [x] Refactoring

Testing:
  [x] TDD
  [x] Unit Testing
  [x] Integration Testing

Code Review:
  [x] General Review
  [x] Security Review
  [ ] Performance Review

Planning:
  [x] Specification
  [x] Technical Design
  [x] Task Breakdown

DevOps:
  [x] Docker
  [ ] Kubernetes
  [ ] Terraform

Harnesses:
  [x] OpenCode
  [x] Claude Code
  [ ] Cursor
  [ ] Codex

Selected: 14 resources
Dependencies: 3 additional resources

[Preview] [Install]
```

### 6.3 Browse resources

```bash
uat browse
```

Browse by category, type, language, or tags.

### 6.4 Search

```bash
uat search "rust async"
uat search "code review"
uat search "spring boot"
```

Search should support fuzzy matching and filtering by resource type.

### 6.5 Add resources

```bash
uat add rust-async-development
uat add security-review
uat add tdd
```

The CLI should resolve dependencies automatically.

### 6.6 Remove resources

```bash
uat remove rust-async-development
```

Before removal, check whether other installed resources depend on the resource.

### 6.7 List installed resources

```bash
uat list
uat list --type skill
uat list --category languages/rust
```

### 6.8 Update

```bash
uat update
uat update rust-async-development
```

Show version differences before applying changes.

### 6.9 Diagnose configuration

```bash
uat doctor
```

Check:
- Missing resources.
- Invalid manifests.
- Broken dependencies.
- Missing harness adapters.
- Configuration inconsistencies.
- Modified managed files.

---

## 7. Generated Project Structure

The CLI should generate the following structure:

```text
target-project/
│
├── .agents/
│   ├── manifest.json
│   ├── config.yaml
│   │
│   ├── skills/
│   │   ├── rust-async-development/
│   │   ├── rust-error-handling/
│   │   └── tdd/
│   │
│   ├── agents/
│   │   ├── rust-developer.md
│   │   ├── software-architect.md
│   │   ├── code-reviewer.md
│   │   └── test-engineer.md
│   │
│   ├── commands/
│   │   ├── plan.md
│   │   ├── review.md
│   │   └── test.md
│   │
│   ├── rules/
│   │   ├── architecture.md
│   │   ├── rust.md
│   │   └── testing.md
│   │
│   └── workflows/
│       ├── feature-development.md
│       └── bug-fixing.md
│
├── AGENTS.md
└── ...
```

The manifest records exactly what was installed, its version, and its origin.

The CLI must distinguish managed files from user-owned files. Updating or removing resources must never silently overwrite user modifications.

---

## 8. Harness Compatibility Layer

The system should maintain a canonical internal resource format and generate harness-specific representations.

For example:

```text
Canonical Agent
      |
      +---- Claude Agent Adapter
      |
      +---- OpenCode Agent Adapter
      |
      +---- Codex Instructions Adapter
      |
      +---- Cursor Rules Adapter
      |
      +---- Gemini Adapter
```

Each adapter is responsible for:
- Translating resource metadata.
- Generating native file structures.
- Mapping agent capabilities.
- Mapping command formats.
- Handling unsupported features.
- Preserving the original canonical resource.

Do not assume all harnesses support the same capabilities.

Use capability declarations rather than pretending every feature can be translated identically.

---

## 9. Profiles

Profiles are predefined resource collections for common project types.

Examples:

### Rust Backend

- Rust development.
- Async Rust.
- Error handling.
- TDD.
- PostgreSQL.
- Architecture.
- Code review.
- Security review.
- Documentation.

### Java Spring Boot

- Java development.
- Spring Boot.
- Spring Security.
- JPA/Hibernate.
- Clean Architecture.
- TDD.
- Integration testing.
- Code review.

### Distributed Systems

- Distributed architecture.
- Messaging.
- RabbitMQ/Kafka.
- Database transactions.
- Idempotency.
- Distributed locking.
- Observability.
- Failure analysis.

### Full Stack

- TypeScript.
- Backend framework.
- Frontend framework.
- API design.
- Database development.
- Testing.
- Security.

Profiles should be composable. Users can combine multiple profiles and override individual selections.

---

## 10. Advanced Features

### Dependency Resolution

A resource can depend on another resource.

The CLI should:
- Resolve transitive dependencies.
- Detect circular dependencies.
- Detect version conflicts.
- Display the installation plan.
- Allow optional dependencies.

### Project Detection

Automatically inspect project files:

- Cargo.toml → Rust.
- go.mod → Go.
- pom.xml / build.gradle → Java.
- package.json → JavaScript/TypeScript.
- pyproject.toml → Python.
- Dockerfile → Docker.
- docker-compose.yml → Docker Compose.
- Terraform files → Terraform.

Detection should produce recommendations, not install resources without user approval.

### Resource Validation

Provide automated validation for:
- Manifest structure.
- Required files.
- Resource naming.
- Internal links.
- Dependency declarations.
- Harness compatibility.
- Duplicate identifiers.

### Resource Testing

Create a test framework to verify:
- Resources are structurally valid.
- Dependencies resolve.
- Adapters produce valid output.
- Generated instructions preserve required metadata.
- Example projects can consume installed resources.

### Import and Export

Allow users to:
- Import existing skills and agents.
- Convert compatible third-party formats.
- Export project configurations.
- Share profiles.
- Create private custom resources.

### Resource Lockfile

Generate a lockfile containing:
- Installed resource identifiers.
- Exact versions.
- Content hashes.
- Source repository.
- Dependency tree.

This ensures reproducible configurations across machines and team members.

### Custom Catalogs

Support multiple catalog sources:
- Official catalog.
- Personal catalog.
- Organization catalog.
- Git repositories.

Users should be able to register additional catalogs.

---

## 11. CLI Technology

Recommended implementation: Rust.

Suggested stack:

- CLI framework: clap.
- Interactive terminal UI: ratatui, with dialoguer as a simpler alternative.
- Serialization: serde.
- Manifest format: YAML or TOML.
- Validation: JSON Schema.
- Filesystem operations: std::fs and walkdir.
- Hashing: BLAKE3.
- Error handling: anyhow + thiserror.
- Logging: tracing.
- Testing: cargo test.

Keep the core library independent of the terminal interface.

Suggested crate organization:

```text
crates/
├── uat-cli/
├── uat-core/
├── uat-catalog/
├── uat-resolver/
├── uat-installer/
├── uat-adapters/
├── uat-manifest/
└── uat-validation/
```

---

## 12. Implementation Roadmap

### Phase 1: Foundation

- Define the canonical resource format.
- Define the manifest schema.
- Create catalog directory conventions.
- Implement resource validation.
- Add a small initial catalog.

Deliverable: A valid, structured resource repository.

### Phase 2: Core CLI

- Implement project initialization.
- Implement catalog browsing and searching.
- Implement resource selection.
- Implement dependency resolution.
- Implement installation and removal.
- Implement project manifest generation.

Deliverable: A working CLI that installs resources into `.agents/`.

### Phase 3: Harness Compatibility

- Implement AGENTS.md support.
- Implement OpenCode adapter.
- Implement Claude Code adapter.
- Implement Codex adapter.
- Implement Cursor adapter.
- Add remaining harnesses incrementally.

Deliverable: Native configuration generation for supported harnesses.

### Phase 4: Profiles and Detection

- Add language detection.
- Add framework detection.
- Add predefined profiles.
- Support combining profiles.
- Add recommendations.

Deliverable: Faster project setup.

### Phase 5: Lifecycle Management

- Implement updates.
- Implement lockfiles.
- Implement synchronization.
- Implement conflict detection.
- Implement custom catalogs.

Deliverable: Reproducible and maintainable project configurations.

### Phase 6: Ecosystem

- Import third-party skills.
- Add resource publishing.
- Add community catalogs.
- Add resource testing.
- Add documentation and examples.

Deliverable: A reusable ecosystem for coding-agent configurations.

---

## 13. Design Principles

1. Single source of truth.
2. Modular resources.
3. Harness-independent canonical format.
4. Native compatibility through adapters.
5. Explicit dependency management.
6. Reproducible installations.
7. Safe updates and removals.
8. No silent overwrites.
9. Local-first operation.
10. Extensible catalog architecture.
11. Minimal dependencies between the CLI and resource definitions.
12. Human-readable configuration files.

---

## 14. MVP Scope

Do not implement the entire ecosystem initially.

The first usable version should support:

- One central catalog.
- Skills, agents, commands, and rules.
- Category-based organization.
- YAML manifests.
- CLI browsing and searching.
- Interactive project initialization.
- Manual resource selection.
- Dependency resolution.
- Installation into `.agents/`.
- Project manifest.
- Basic update and remove commands.
- Root AGENTS.md generation.

Start with Rust, Go, Java, general engineering, testing, planning, and code review resources.

Implement one harness adapter first, then validate the adapter architecture before adding more.

**MVP success criterion:** Given an existing project, a user can run `uat init`, select the required capabilities, and obtain a validated, reproducible `.agents/` configuration without manually copying files.
