# Tribunal

Tribunal is a Git-independent CLI for independent, evidence-aware review of documents. It freezes a deterministic packet, asks a panel for independent findings, persists every first-pass result before sharing anonymous findings, collects blind votes, computes consensus, and records dissent and arbitration.

Tribunal never edits during `review`. Editing is a separate, explicit operation: models may propose typed replacement hunks, but the host validates accepted finding IDs, source hashes, canonical paths, UTF-8 boundaries, and scope before an atomic write. Run state lives outside the reviewed documents.

Current version: `v0.1.0`.

## Install

Requirements are Go 1.25.13 or newer and at least two configured review adapters. PDF review additionally requires Poppler's `pdftotext`.

From a checkout:

```bash
go build -o ./bin/tribunal .
export PATH="$PWD/bin:$PATH"
tribunal doctor
```

After a release is published, `go install github.com/e3742526/tribunal@v0.1.0`
installs the same command.

Provider CLIs are detected from `PATH`:

- `codex` for Codex models;
- `claude` for Claude models;
- `agy` for Gemini models;
- `grok` for xAI Grok models;
- `openai-compatible` for an HTTP endpoint configured by the user (any
  OpenAI-`/chat/completions`-shaped API, including Mistral's own API and
  local gateways such as Ollama);
- `mistral-acp` for Mistral's `vibe-acp` binary via the Agent Client Protocol.

`tribunal models` lists what each configured adapter exposes. Providers with a
native model-list surface (`agy models`, `grok models`, and Mistral's ACP
session configuration) are queried concurrently and labelled `source=cli` or
`source=acp`; the rest fall back to the shared fleet roster (`source=maintained`)
or to what you configured (`source=config`). A discovery failure is printed as
a warning next to the fallback, so an unreachable provider never renders as a
provider with no models. A listed model is a maintained label, not proof that
the logged-in account can reach it.

## Quickstart

Review one Markdown, text, DOCX, or PDF document:

```bash
tribunal review proposal.md
```

Review a folder. Supported documents are walked lexically; hidden paths are skipped:

```bash
tribunal review ./policy-packet --kind governance --split
```

`--split` creates smaller immutable anchor chunks for citation and edit
custody. Review and vote phases still deliver the complete packet in one model
call, so splitting does not make an oversized packet fit a panel context
window. Reduce the packet or select a larger-context panel when preflight
reports context overflow.

Use a different built-in rubric:

```bash
tribunal recommend manuscript.md --rubric manuscript
```

Inspect the latest run:

```bash
tribunal status manuscript.md
tribunal transcript manuscript.md
tribunal findings list manuscript.md
```

Machine-readable output is available on every command:

```bash
tribunal review proposal.md --json
```

## Panel grammar

The exact grammar is `adapter/model[@persona]`, comma-separated. Model names may contain slashes, colons, spaces, or parentheses.

```bash
tribunal review proposal.md \
  --panel 'claude/claude-opus-5,codex/gpt-5.6-sol,agy/gemini-3.8-flash-medium'
```

Name the model ID the provider itself reports — `agy models` prints `gemini-3.8-flash-medium`, not its display name — and use `tribunal models` when in doubt.

The default panel uses those three adapter families with weight `1.0` and the `plain` persona. A panel must retain a majority quorum with at least two valid reviewers. Missing or malformed reviewers are reported as degraded; they are never silently replaced.

If a provider returns a self-reported error envelope, Tribunal classifies that
panel member as an adapter invocation failure rather than attempting to parse
the error text as review JSON. The bounded raw payload and diagnostic are kept
under that member's `calls/<reviewer>/<phase>/failed-raw-*.json` and
`invocation-error-*.txt` artifacts for diagnosis; they never enter consensus.

## Panel policies

A panel can also be composed by the host from a declarative policy instead of
a verbatim string. A policy declares seats — a bounded persona, required and
preferred capability tags — plus `minimum_panel`, `independent_families`, and
diversity, reliability, and cost weights. The host resolves it against the
`[[models]]` catalog in trusted configuration, maximizing Σ(seat score) plus
`diversity_weight` × distinct families under those constraints.

```bash
tribunal panel list
tribunal panel show ./proposal.md --panel-policy balanced
tribunal review ./proposal.md --panel-policy high-stakes
```

Selection is a pure host function. No model ranks its peers or composes a
panel, and `quality`, `reliability`, and `cost` are operator-declared priors
that Tribunal never supplies for a vendor model — without a catalog,
candidates are derived from the configured panel with uniform priors and the
derivation is disclosed on every resolved panel.

Model-family diversity is the point rather than a tiebreaker: three reviewers
from one family are three correlated samples, so a policy that asks for three
independent families fails loudly instead of quietly seating the same family
twice. `--panel` and `--panel-policy` are mutually exclusive; a resume or
replay always reuses its recorded panel, so a catalog edit cannot repanel a
frozen packet.

The built-in `foundation` persona exists for the same reason. A capable
reviewer silently repairs a gappy argument as it reads and reports nothing;
three that do so agree, which reads as consensus but is a shared blind spot.
The foundation lens is instructed not to reconstruct, so an unstated premise
surfaces as a finding the other seats must then defend or concede.

## Arbitration

On a terminal, `tribunal arbitrate` prompts for each pending dispute. In automation, supply a schema-versioned file:

```json
{
  "schema_version": 1,
  "run_id": "01J...",
  "rulings": [
    {
      "id": "A-1234abcd",
      "outcome": "accepted",
      "reason": "The cited policy controls this case.",
      "operator": "eric"
    }
  ]
}
```

```bash
tribunal arbitrate proposal.md --decisions decisions.json
tribunal arbitrate proposal.md --accept-majority --except A-1234abcd --operator eric
```

Rulings are appended to decision memory using the exact document item and finding fingerprint. A prior ruling can inform a later default, but does not silently decide a new dispute.

## Editing and revert

Generate and validate an edit proposal without changing a document:

```bash
tribunal edit proposal.md
```

Apply a validated proposal:

```bash
tribunal edit proposal.md --proposal edit-proposal.json --apply
```

Only plaintext and Markdown items are editable. Local scope is limited to 256 bytes around accepted anchors; section scope is limited to the containing Markdown section; document scope requires `--confirm-document-scope`. Backups and edit records stay in the external run directory.

```bash
tribunal revert proposal.md
```

Revert first verifies the live document still matches Tribunal's edited hash. It refuses to overwrite subsequent user changes.

## Configuration

Trusted user configuration is `~/.config/tribunal/config.toml`. Workspace `.tribunal.toml` is ignored unless `--trust-workspace-config` is explicit. Workspace `.env` files are always ignored.

```toml
schema_version = 1
panel = "claude/claude-opus-5,codex/gpt-5.6-sol,agy/gemini-3.8-flash-medium"
# panel_policy = "balanced"   # compose the panel from [[models]] instead
kind = "generic"

[limits]
passes = 2
max_findings = 25
max_output_bytes = 1048576
call_timeout = "15m"
run_timeout = "60m"
token_budget = 500000
max_verification = 10
max_arbitration = 10
max_context_tokens = 131072
reserved_output_tokens = 16384

[openai_compatible]
base_url = "http://127.0.0.1:11434/v1"
model = "gemma4:latest"
api_key_env = ""

[workers]
allowed_domains = ["api.crossref.org", "pubmed.ncbi.nlm.nih.gov", "export.arxiv.org"]
```

`[openai_compatible]` holds one configured endpoint at a time. To panel
against Mistral's own chat-completions API instead of a local gateway:

```toml
[openai_compatible]
base_url = "https://api.mistral.ai/v1"
model = "mistral-large-latest"
api_key_env = "MISTRAL_API_KEY"
```

```bash
tribunal review proposal.md \
  --panel 'claude/claude-opus-5,codex/gpt-5.6-sol,openai-compatible/mistral-large-latest'
```

`mistral-acp` panels against Mistral's `vibe-acp` binary — the ACP-over-stdio
entrypoint shipped by the `mistral-vibe` package — via the [Agent Client
Protocol](https://agentclientprotocol.com) instead of the raw API. Every
Tribunal role is already a bounded, single-turn, read-only invocation (one
prompt in, one text response out — see "Panel grammar" above), which is
exactly what one ACP turn is (`initialize` → `session/new` → `session/prompt`,
then tear down); there is no persistent multi-turn session to reconcile with
Tribunal's own per-phase call model. Auth is the CLI's own session
(`vibe --setup`), not an API key:

```bash
uv tool install mistral-vibe
vibe --setup
```

```toml
[mistral_acp]
# binary = "vibe-acp"    # default; override to pin an absolute path
# session_mode = "plan"  # default; Vibe's most restrictive, read-only mode
```

```bash
tribunal review proposal.md \
  --panel 'claude/claude-opus-5,codex/gpt-5.6-sol,mistral-acp/mistral-large-latest'
```

This adapter mirrors the fleet's other ACP integrations — cephalopod-ai/tagteam's
`internal/tagteam/adapters_mistral_acp.go`, itself modeled on gosling's Rust
`vibe_acp` provider and cuttlefish's TypeScript `VibeAcpEngine` — rather than
inventing new wire behavior, so a `vibe-acp` protocol fix made in one repo is
easy to carry over to the others.

Current Vibe builds advertise model choices as a session configuration option
on `session/new`, so selection goes through `session/set_config_option` with
`configId: "model"`; the obsolete `session/set_model` method is no longer used.
A model the session does not advertise, or one it refuses to select, fails the
call — a panel records which model reviewed a document, so deliberating on a
silently substituted model would corrupt that record.

### Grok

`grok` seats a Grok CLI reviewer. Every Tribunal role is read-only from the
model's side, so the invocation always requests Grok's read-only permission
mode and read-only toolset, and Tribunal's planning, subagent, and memory
features stay off because Tribunal owns the deliberation contract:

```bash
tribunal review proposal.md \
  --panel 'claude/claude-opus-5,codex/gpt-5.6-sol,grok/grok-4.6'
```

The packet is streamed through `--prompt-file /dev/stdin`, so it is never
visible in the process argument list. There is no Windows fallback: Tribunal's
subprocess adapters run on macOS and Linux only, and releases ship for those
two platforms.

The argv mirrors the read-only shape tagteam verified against Grok CLI 1.0.13
(`internal/tagteam/adapters_part02.go`). It is statically consistent with that
verified surface; the Tribunal seat itself has not been runtime-verified
against a live Grok CLI, so treat it as unproven until you have run it.

Recognized environment variables use only the `TRIBUNAL_` prefix: `TRIBUNAL_STATE_ROOT`, `TRIBUNAL_PANEL`, `TRIBUNAL_PANEL_POLICY`, `TRIBUNAL_PASSES`, `TRIBUNAL_MAX_OUTPUT_BYTES`, `TRIBUNAL_MAX_WALL_TIME`, and `TRIBUNAL_TOKEN_BUDGET`. `TRIBUNAL_PANEL` and `TRIBUNAL_PANEL_POLICY` are mutually exclusive.

Precedence is flags, shell environment, explicitly trusted workspace config, user config, then built-in defaults.

## State and privacy

Default state root:

```text
~/.local/state/tribunal/<workspace-id>/
├── active.json
├── latest.json
├── aliases.json
├── findings.json
├── decisions.jsonl
└── runs/<ulid>/
    ├── packet.json
    ├── packet-manifest.json
    ├── redacted-snapshot/
    ├── meta.json
    ├── calls/<reviewer>/<phase>/
    ├── worker-findings.json
    ├── clusters.json
    ├── votes.json
    ├── arbitration.json
    ├── report.md
    ├── report.html
    ├── events.jsonl
    ├── state.json
    └── final.json
```

The state root must be outside the document tree. Selected symlinks, special files, path-boundary changes, stale edit hashes, and unknown schema versions fail closed. Redaction is length-preserving so anchors and edit offsets remain stable. Use `--fail-on-secret` to reject instead.

Tribunal does not read or migrate state from any predecessor product.

## Commands

```text
review, recommend
arbitrate, edit, revert, resume, replay, explain
findings list, findings defer, decisions export
status, transcript, tui
persona list, persona new, persona lint
panel list, panel show
bench, doctor, models, adopt
version, verify-install
```

`resume` restarts an incomplete run from its already frozen packet. `replay` creates a new ULID while preserving the recorded packet hash and panel. `adopt` creates external identity metadata without writing into the folder.

## Exit codes

| Code | Meaning |
|---:|---|
| 0 | Clean review or accepted recommendations below major severity |
| 1 | Accepted major or blocker finding |
| 2 | Arbitration pending |
| 3 | Degraded panel |
| 4 | Invalid arguments or schema input |
| 5 | Preflight or persistence failure |
| 6 | Aborted run or refused unsafe mutation |

## Development

```bash
scripts/check.sh
go test -race ./...
```

Architecture, contracts, ADRs, requirements, and test evidence are indexed in [docs/INDEX.md](docs/INDEX.md). Security reports should use GitHub private vulnerability reporting.

## Shared Go release

This repository vendors `internal/sharedcatalog` and `internal/acpwire` from
`e3742526/control-hooks`. Edit the canonical sources there. Local
`go test ./internal/sharedcatalog ./internal/acpwire` checks the pinned
files offline. Compare against a trusted control-hooks checkout to find
missed updates. Run these commands from that checkout.

```sh
python3 -m tools.sync_shared_catalog --check-consumer ../tribunal
# After reviewing the change and checking for local edits
python3 -m tools.sync_shared_catalog --vendor ../tribunal
```

The optional weekly workflow uses a trusted `CONTROL_HOOKS_REF`. The
producer's `shared/README.md` describes access, check-only mode and optional
update PRs. Each application still controls its own processes and permissions.
