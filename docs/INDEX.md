# Documentation index

- [Intent](INTENT.md): mission, users, invariants, non-goals.
- [Specification](SPEC.md): deduplicated v3.1 normative contract.
- [Architecture](ARCHITECTURE.md): package and execution boundaries.
- [Configuration](configuration.md): trusted sources and defaults.
- [I/O contract](io-contract.md): schemas, artifacts, and exit behavior.
- [User manual](USER_MANUAL.md): command workflows and recovery.
- [Developer manual](DEVELOPER_MANUAL.md): extension and validation rules.
- [Troubleshooting](TROUBLESHOOTING.md): provider, packet, state, and edit errors.
- [Test ledger](TEST_LEDGER.md): runtime evidence and explicit gaps.
- [Release security](RELEASE_SECURITY.md): archive and provenance verification.
- [ADRs](adr/): clean break, state, decision core, adapters, editing, workers,
  and extraction.
- [Proposals](proposals/): not-yet-implemented plans, e.g. the multi-agent
  research-team fork proposal.
- Living ledgers: [defects](build/defect-ledger.md), [plan changes](build/plan-changes.md)
  and [risk register](build/risk-register.md).

## Finding and updating records

- Consult [SPEC.md](SPEC.md) and [TEST_LEDGER.md](TEST_LEDGER.md). Cite the affected contract and distinguish fixture results from live provider checks.
- For historical evidence, start with [the archive ledger](archive/LEDGER.md). Look up a named entry only for provenance. Exclude archived material from routine searches.
- Before archiving, link unresolved items and closure criteria to the source path and revision. In handoffs, list changed paths, check results, skips and remaining risks.

## Historical records

- [Archive ledger](archive/LEDGER.md): v0.1.0 gate records, session logs and the
  2026-07-21 audit. Not current guidance; open an entry only for provenance.
