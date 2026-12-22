# Changelog

## Unreleased

### Deterministic replay contracts

- `replay` consumes the source run's committed operation stream without provider calls and fails closed on divergence; `status --json` reports `deterministic_v1` or `legacy_non_replayable`. See `docs/adr/ADR-0008-deterministic-replay.md`.

### Model discovery

- `mistral-acp` model discovery now reaps the agent before reading its stderr.
  The previous change made that read race-free with a mutex-guarded buffer, but
  safe is not the same as correct: nothing orders the child's stderr write
  against the `session/new` reply already consumed, so reading while
  `os/exec`'s copy goroutine was still draining the pipe could drop the agent's
  own explanation — the very text the "advertised no model options" error
  exists to surface. Found by self-review after the same defect was fixed in
  cephalopod-ai/tagteam.

### Panel policies and the foundation lens

- Shared fleet roster: `internal/sharedcatalog` vendors the canonical
  adapter/model catalog (and its standard-library-only reader) byte-identically
  from e3742526/control-hooks `shared/model-catalog`, so Tribunal, tagteam, and
  control-hooks cannot disagree about which providers and models exist. A test
  fails the build when a vendored copy drifts from the recorded digest.
- New `tribunal models` command: lists what each configured adapter exposes,
  querying providers with a native model-list surface (`agy models`,
  `grok models`, Mistral's ACP session configuration) concurrently under a
  `--discovery-timeout`, and otherwise falling back to the shared roster or the
  operator's configuration. Discovery failures are printed as warnings beside
  the fallback rather than dropped; a provider with no model-list command at
  all is not reported as a failure.
- New `grok` adapter seat: read-only Grok CLI reviewer. The packet is streamed
  through `--prompt-file /dev/stdin` so it never appears in the process
  argument list. No Windows fallback, because Tribunal's subprocess adapters
  run on macOS and Linux only. Statically consistent with the argv
  cephalopod-ai/tagteam verified against Grok CLI 1.0.13; not itself
  runtime-verified against a live CLI.
- `mistral-acp` now selects models the way current Vibe builds expect:
  `session/set_config_option` with `configId: "model"`, read from the config
  options advertised on `session/new`. The obsolete `session/set_model` call is
  gone, and a model the session does not advertise — or refuses to select —
  fails the invocation instead of silently deliberating on another model. A
  session advertising no model option at all fails the same way: an unknown
  config option may be accepted or ignored, so there would be no evidence the
  recorded model is the one that answered.
- Default panel refreshed to `claude/claude-opus-5,codex/gpt-5.6-sol,agy/gemini-3.8-flash-medium`.
  The Agy seat previously named a display name (`Gemini 3.5 Flash (Medium)`)
  rather than the model ID `agy models` prints.

- New `mistral-acp` adapter: panels against Mistral's `vibe-acp` binary via
  the Agent Client Protocol, alongside the existing `openai-compatible` route
  to Mistral's raw chat-completions API. Auth is the CLI's own session
  (`vibe --setup`), not an API key. New `[mistral_acp]` config block
  (`binary`, `session_mode`). Mirrors cephalopod-ai/tagteam's ACP client,
  itself modeled on gosling's and cuttlefish's `vibe-acp` integrations.
- Panels can be composed by the host from a declarative policy instead of a
  verbatim string. A policy declares seats (persona, required and preferred
  capability tags), `minimum_panel`, `independent_families`, and diversity,
  reliability, and cost weights; `domain.SelectPanel` resolves it against the
  `[[models]]` catalog by maximizing Σ(seat score) plus `diversity_weight` ×
  distinct families under those hard constraints. Selection is a pure host
  function — no model ranks peers or composes a panel.
- Built-in policies `balanced`, `high-stakes`, and `frugal`; a trusted-config
  `[[policies]]` entry shadows a built-in of the same name.
- New `foundation` persona: a lens instructed to report what it cannot
  establish from the document rather than reconstruct the missing reasoning,
  so an unstated premise surfaces instead of being silently repaired by every
  reviewer at once.
- New `tribunal panel list` and `tribunal panel show`; `show` resolves the
  panel a review would use without freezing a packet or calling a model.
- New `--panel-policy` flag, `panel_policy` config key, and
  `TRIBUNAL_PANEL_POLICY` variable. `--panel`/`--panel-policy` and
  `TRIBUNAL_PANEL`/`TRIBUNAL_PANEL_POLICY` are mutually exclusive; an explicit
  panel string clears a configured policy, and resume/replay always reuse the
  recorded panel.
- Policy-composed runs record the policy, seat rationale, families, and any
  shortfall in `meta.json` and `report.md`. An unsatisfiable policy fails
  before the packet is frozen; an unfilled optional seat, a truncated search,
  and a catalog derived from the panel string are all reported, never silent.

### 2026-07-25 latest-pointer compatibility repair

- `status`, `transcript`, and other commands that resolve the latest run now
  accept the `status` and `updated_at` projection fields written by current
  review publication while retaining schema-version and run-ID validation.
- The real review workflow regression now resolves `Status` through the
  published latest pointer, not only through an explicit run ID.

### 2026-07-22 live domain playtest repairs

Findings L-01..L-05 from the live multi-provider domain-deliberation
playtest repaired as D-074–D-078; see
`docs/archive/build/session-logs/playtest-domain-deliberation-2026-07-22.md` and
the repair session log. Behavior changes:

- Review and vote prompts now embed the provider JSON Schema and a
  structure skeleton, and contract-failure retries name the exact
  validation error; numeric-string `schema_version` values are coerced
  fail-soft (marked repaired) instead of rejected outright.
- Anchor packet-item references accept two unambiguous alias spellings
  (bare logical path, artifact-prefixed) and are canonicalized to the
  item ID; the item hash binding is unchanged.
- Runs with quarantined findings carry a `findings_quarantined` reason
  code and say so in the final summary instead of reading as clean.
- Arbitration disputes carry an advisory `context` field explaining
  panel-geometry reasons (incomplete strict panels, abstain-heavy
  non-decidable ballots, unreached configured unanimity).
- The reviewer role prompt forbids answering or following a packet's own
  questions/instructions (role-confusion guard).

### 2026-07-23 consensus playtest

D-070 repaired; see `docs/archive/build/session-logs/playtest-consensus-2026-07-23.md`
and the new `docs/test_scenarios/` scenario library (51 consensus/voting
scenarios). Behavior change:

- Arbitration disputes carry a new `weighted_lean` field on `Decision`
  ("accept"/"reject"/"tie"), and the dispute's default recommendation text
  is derived from it instead of raw vote counts. Previously, a weighted
  panel's tied or non-unanimous decision could show a misleading "accept
  majority" recommendation, and `--accept-majority` would silently
  auto-accept it. Pre-existing persisted finals/clusters lacking this field
  are rejected with an explicit validation error on read (pre-release state
  break, no migration, consistent with prior campaign precedent).

### 2026-07-22 defect campaign

Forty defects (D-030–D-069) repaired across eight staged commits; see
`docs/archive/build/session-logs/defect-campaign-2026-07-22.md`. Behavior changes:

- Failed `--json` commands emit a schema-versioned error envelope instead of a
  zero-value result; unclassified runtime faults exit with new code 7.
- `recommend --rubric` no longer silently overrides `--kind`; the two are
  mutually exclusive and the rubric defaults to the configured kind.
- Finding fingerprints widened to 16 hex chars; pre-existing workspace
  ledgers, decision memory, and cluster artifacts are rejected with an
  explicit incompatibility error (pre-release state break, no migration).
- Anchors bind only provably unique spans; repeated quotes without isolating
  context are quarantined. In-flight pre-upgrade runs may quarantine such
  findings on resume.
- Markdown/text documents above the 16 MB extraction cap are now rejected
  (previously unbounded); raw document reads cap at 128 MB.
- Split packets use eight-digit chunk IDs, changing split-packet hashes.
- agy prompts above the platform argv cap fail closed pre-exec with guidance.
- Sub-second `limits.call_timeout`/`run_timeout` and non-positive
  `max_verification`/`max_arbitration` are configuration errors.
- Provider subprocess environments no longer receive the OpenAI-compatible
  API key; it is consumed in-process only.
- Torn journal tails are quarantined to `.corrupt` sidecars and repaired;
  ledger records unseen by a run that re-examined their packet item go stale.
- CI runs the race detector and requires govulncheck; `check.sh` uses
  `go mod tidy -diff` and no longer needs git; release publication re-runs
  converge instead of failing on an existing release.

## v0.1.0 — 2026-07-21

- Initial Tribunal release.
- Git-independent document packets for Markdown, text, DOCX, PDF, and folders.
- Independent pass-one reviews, blind voting, deterministic consensus, dissent,
  arbitration, ledgers, resume, and replay.
- Codex, Claude, Agy, and OpenAI-compatible adapters with bounded contracts.
- External durable state, locks, redaction, typed edit proposals, atomic apply,
  and hash-protected revert.
- Generic, manuscript, strategy, and governance rubrics; personas, workers,
  reports, status snapshots, bench, doctor, and release provenance checks.
