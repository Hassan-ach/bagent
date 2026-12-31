# bagent documentation

This directory is the detailed reference for **bagent** (Universal Agent Toolkit). The root [README](../README.md) is the short on-ramp; here you get architecture, data model, and implementation concepts with diagrams.

## Start here

| Doc | What you get |
|-----|----------------|
| [Philosophy & design goals](philosophy.md) | Why the tool exists, principles, tradeoffs |
| [Architecture overview](architecture.md) | Layers, composition root, package map |
| [Data model](data-model.md) | Resources, manifests, project config, lockfile |
| [Catalog](catalog.md) | Layout, facets, baseline, search, validation |
| [Installation pipeline](installation.md) | Resolver, installer, conflicts, hashing |
| [Lifecycle](lifecycle.md) | `update`, `sync`, `doctor`, removal rules |
| [Harness adapters](adapters.md) | Rendering and native adapters |
| [Automations (MCP, hooks, scripts)](automations.md) | MCP servers, hooks, plugins, limits, `add` examples |
| [CLI & UX](cli.md) | Commands, TUI, flags, config |
| [Development](development.md) | Build, test, seed, releases and installer, extending the tool |
| [Website](../website/README.md) | The presentation site, a separate package |

## Diagram index

Most pages include Mermaid diagrams. Quick map of the end-to-end flow:

```mermaid
flowchart TB
  subgraph inputs [Inputs]
    CAT[Catalog tree]
    USER[User / flags / TUI]
    PROF[Profiles & facets]
  end

  subgraph core [Core — harness-agnostic]
    RES[Resolver]
    INS[Installer]
    LF[Lifecycle]
  end

  subgraph outputs [Project outputs]
    CANON[".agents/ canonical"]
    HAR[Harness config files]
    AG[AGENTS.md]
  end

  CAT --> RES
  USER --> RES
  PROF --> USER
  RES --> INS
  INS --> CANON
  INS --> HAR
  INS --> AG
  LF --> RES
  LF --> INS
```

## Audience

- **Project users** — [CLI & UX](cli.md), [Catalog](catalog.md) (facets/baseline), [Automations](automations.md) (MCP/hooks), [Philosophy](philosophy.md) (mental model).
- **Contributors** — [Architecture](architecture.md), [Installation](installation.md), [Adapters](adapters.md), [Development](development.md).
- **Catalog authors** — [Data model](data-model.md), [Catalog](catalog.md), schemas in [`../schemas/`](../schemas/).