# Changelog

All notable changes to bagent are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `bagent` without a command opens a full-screen dashboard in a terminal
  (Harness, Compose, Catalog, Plan, Doctor, Profiles). It shows which resources each harness
  receives, degrades or skips before anything is written. Pipes, `TERM=dumb`,
  `--json` and `--no-tui` keep printing the help.
- The Profiles screen creates a profile from catalog resources, optionally on top
  of other profiles through `extends`.
- `install.sh` installs a release on Linux and macOS: checksum check, catalog setup,
  updates that keep your own catalog files, and `--uninstall`. Releases now include a
  catalog archive.
- `website/`: a presentation site, as a separate package with no dependencies,
  published by a GitHub Pages workflow once Pages is on.
- The website plays the intro video, with sound.
- Both install scripts ask whether to install the catalog and the `bagent-cli` skill, and
  write the config file that points at the catalog. `--skill`, `--no-skill`,
  `--no-catalog` and `--yes` answer in advance.
- `install.ps1` installs a release on Windows, with the same checks and updates as
  `install.sh`, and adds bagent to the user PATH.
- QA catalog: 50 testing skills from petrkindlmann/qa-skills (MIT), the `qa-engineer`
  profile (19 skills, all 50 with `--full`) and the `qa` strategy.
- `bagent skill install [id...]` copies catalog skills into the global agent
  skills directory (`~/.agents/skills` by default; `bagent-cli` when no ID is
  given), with `--dest`, `--force` and `--json`.
- Catalog entries for the `bagent-cli` and `stacked-delivery` skills.
- `stacked-delivery` is now part of the default baseline, so facet-based and
  interactive `init` include it in every project.

### Changed

- Without a configured catalog and without `<dir>/catalog`, bagent uses the shared
  `~/.local/share/bagent/catalog`. `fetch`, `import` and `seed` used to create
  `<dir>/catalog` in that case.
- `init` asks for the harnesses first. In `init` and `fetch`, the left arrow
  returns to the previous step with its choices kept, and the right arrow goes on.
- The dashboard lists the harnesses installed on the computer. The others are one
  row away, with the way to get them. `init` lists the installed ones first and
  preselects one of them instead of always OpenCode.
- `bgt` is a link to `bagent` instead of a second binary, and builds drop
  debug data and inlining. From source, an install takes a third of the space it did.
- The catalog loads in parallel, about twice as fast.

### Fixed

- `bagent fetch` removed lines that looked like AI model names, which broke code
  such as `{ id: 'o1' }`. Imported text is now kept as it is.
- `install.sh` replaced a catalog the user had configured. It now leaves it alone and
  says how to switch.
- Pickers typed the words "left" and "right" into the filter when those arrows
  were pressed.

## [0.1.0] - 2026-12-13

First public release.

### Added

- `bagent` CLI (alias `bgt`) for installing, finding, loading, updating and
  removing coding-agent capabilities.
- A seeded catalog of 811 resources (skills, agents, commands, rules,
  workflows, automations) plus baseline and facet definitions.
- Adapter-driven harness output for OpenCode V2, Claude Code, Cursor, Codex and
  Gemini, with `AGENTS.md` as the agent entrypoint.
- Project lifecycle commands: `init`, `add`, `remove`, `update`, `sync`,
  `doctor`, `list`, `browse`, `search`, `profile`, `import`, `export`, `fetch`,
  `seed` and `validate`.
- Typed project fetch: `--type` filtering, interactive type narrowing,
  ambiguous-type confirmation, and a flat `.agents/<plural>/<id>` destination
  with `manifest.yaml` and `source.yaml` beside the installed copies.
- Interactive TUI (multi-select, filtering, single-choice) and numbered
  prompts for non-TTY or `--interactive` use.
- Project detection, language/strategy facets, profiles and an always-on
  baseline.
- `scripts/install.sh` and `make install` / `make uninstall`.
- Prebuilt release binaries with a tag-triggered GitHub release workflow.

### Changed

- Each harness owns its own layout, files and automation output; harnesses are
  never subsumed by another adapter.
- `.opencode/opencode.json` carries instructions, MCP servers and plugins, and
  OpenCode agent frontmatter uses stable bagent IDs.
- Re-running `init --harness` merges with the configured harness list instead
  of replacing it.
- The documentation was audited against the code and 42 claims were corrected.

### Fixed

- `init --no-agents-md` no longer re-renders instructions entrypoints when the
  harness list ends up empty.
- `sync` reports a `downgrade` when the catalog version is older.
- `update` skips configured resources removed from the catalog (doctor reports
  them) while an explicitly requested missing ID still errors.
- The interactive baseline prompt honors `--no-baseline`.
- Automation resources that mix MCP servers and hooks render every payload.
- `fetch --to project` replaces a resource re-fetched from the same origin
  instead of duplicating it.

### Removed

- The `generic` harness adapter and the harness subsumption machinery.
- Duplicate and empty catalog commands; Java TDD skills merged
  (816 → 811 resources).

[0.1.0]: https://github.com/Hassan-ach/bagent/releases/tag/v0.1.0
