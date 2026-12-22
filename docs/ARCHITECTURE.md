# Tribunal Architecture

## Dependency direction

```mermaid
flowchart LR
  CLI[CLI / TUI] --> APP[application use cases]
  APP --> DOMAIN[pure domain]
  APP --> DOCS[document adapter]
  APP --> MODELS[model and worker adapters]
  APP --> STORE[durable storage adapter]
  DOCS --> DOMAIN
  MODELS --> DOMAIN
  MODELS --> CATALOG[sharedcatalog]
  MODELS --> WIRE[acpwire]
  STORE --> DOMAIN
```

The domain imports only Go standard-library value types. Interfaces parse raw
input, application code owns orchestration and barriers, and adapters translate
filesystem/network/process details.

## Review sequence

```mermaid
sequenceDiagram
  participant U as User
  participant A as App
  participant S as Storage
  participant P as Panel
  U->>A: review artifact
  A->>S: freeze packet + INIT/PACKET_BUILT
  par independent pass 1
    A->>P: fenced identical packet
    P-->>S: raw + parsed review + delivery
  end
  Note over A,S: durability barrier
  A->>A: anchors + cluster + blind vote packets
  A->>P: anonymous findings
  P-->>S: votes
  A->>A: quorum + consensus + dissent
  A->>S: ledger + report + terminal artifacts
  A-->>U: recommendations or arbitration
```

Before `PACKET_BUILT`, the application persists the immutable versioned
execution snapshot. Every provider boundary is journaled `prepared` then
`in_flight` before invocation and `committed` or `in_doubt` afterward. Replay
consumes this stream in exact sequence/type/request-hash/revision order; see
[ADR-0008](adr/ADR-0008-deterministic-replay.md).

## Module contracts

| Module | Responsibility | Must not own | Allowed dependencies | Public surface |
|---|---|---|---|---|
| `domain` | Typed rules and immutable values | filesystem, network, commands, UI | stdlib | findings, panels, panel selection, consensus, lifecycle |
| `app` | Use-case orchestration and barriers | raw CLI parsing, vendor argv | domain + ports | Service methods |
| `documents` | canonical packets/extraction/anchors/redaction | voting, model invocation | domain | Builder, Resolver |
| `storage` | external durable state, locks, snapshots, ledgers | review policy, UI | domain | Store |
| `adapters` | model/worker process and HTTP translation, plus provider model discovery | consensus, persistence policy | domain + document packet values, sharedcatalog, acpwire | Registry, Adapter, ModelDiscoverer |
| `sharedcatalog` | Embedded model roster and Agy/Grok list parsing | process policy | stdlib | MaintainedModelsFor, ParseAgyModelList, ParseGrokModelList |
| `acpwire` | ACP stream framing and Vibe decoding | permissions, process launch, model acceptance | stdlib | New, Call, Serve, ModelConfig, MessageChunkText |
| `config` | trusted layered configuration | execution | domain | Load, BuiltinRubric, ResolvePersona, ResolvePanelPolicy, PanelCatalog |
| `cli` | parse/delegate/render | domain rules, persistence | app/config | NewRootCommand |
| `tui` | read-only snapshot rendering | launch/edit logic | app snapshot port | RenderSnapshot |

## Extension seams

- New reviewer: implement the adapter port and add golden argv/request tests.
- New document format: implement an extractor returning typed text plus source
  hash and provenance; packet policy remains unchanged.
- New rubric/persona: provide schema-versioned data and pass lint/hash checks.
- New panel policy: declare seats, quorum, independence, and weights as
  schema-versioned data. Panel composition stays a pure `domain.SelectPanel`
  call over an operator-declared catalog; no model may rank peers or compose a
  panel, and the configured context budget is applied host-side afterwards.
- New worker: implement the typed evidence task port and obey network policy.
- New report: consume the final domain projection; never parse raw model output.

## Machine-evaluable governance

`.architecture/intent.json` owns the node and allowed-dependency map;
`invariants.json` binds accepted SPEC/ADR rules to owners and executable evidence;
`exceptions.json` contains only approved, expiring deviations; and `baseline.json`
accounts for every invariant and records the normalized health score. The standard
repository gate runs `scripts/check-architecture.sh`; missing nodes, forbidden Go
dependency edges, unknown fields, expired exceptions, unaccepted violations, or an
incorrect baseline score fail closed.
