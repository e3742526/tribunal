# Contributing

The module keeps Go 1.25.13 as its language minimum. For builds and checks,
use the Go 1.26.12 toolchain selected by `go.mod` or a newer patched release.
Confirm the selected version with `go version` before running the checks.

Inspect `AGENTS.md`, `docs/ARCHITECTURE.md`,
the relevant ADRs, nearby implementation, and tests before changing behavior.

```bash
scripts/check.sh
go test -race ./...
```

Keep dependencies inward, schemas explicitly versioned, review operations
read-only, and state outside document workspaces. Adapter changes require argv
or HTTP golden tests. Persistence and edit changes require failure-path tests.
Pull requests should state the behavior change, exact validation run, evidence
gaps, and residual risks.
