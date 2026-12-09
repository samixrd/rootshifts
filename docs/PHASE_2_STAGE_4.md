# ROOTSHIFT Phase 2 Stage 4 — Production CLI, GitHub Action & Release Packaging

Stage 4 turns the Stage 1–3 engines into one installable developer product:
the `rootshift` CLI (`cmd/rootshift/`), a checksum-verified composite GitHub
Action (`action/`), and a GoReleaser release pipeline (`.goreleaser.yaml`,
`.github/workflows/release.yml`, tag-triggered only). The CLI adds **no**
second engine: every command orchestrates `internal/config`, `internal/chain`,
`internal/snapshot`, `internal/analyzer`, `internal/report`,
`internal/invariants`, and `internal/rehearsal`.

## Command inventory

| Command | Behavior | Writes |
|---|---|---|
| `init` | Derives realm from `--realm` or `gnomod.toml`, writes validated `rootshift.yaml`, refuses overwrite without `--force`, never writes secrets | local config only |
| `inspect` | Read-only bounded snapshot + chain/runtime metadata → `snapshot.json`, `metadata.json` | evidence dir |
| `check` | Snapshot + Stage 2 analyzer + policy → canonical report bundle | evidence dir |
| `rehearse` | Stage 3 controlled local rehearsal (disposable loopback Gno only) | evidence dir |
| `gate` | Full pipeline: config → runtime preflight → live inspect (recorded) → rehearsal (mandatory when configured; subsumes invariant + analyzer merge) or inspect+check fallback → one decision, `gate.json` phase ledger | evidence dir |
| `verify` | Post-deployment read-only re-observation; optional `--expected <report.json>` comparison (package, runtime, snapshot hash, prior decision) | evidence dir |

Default output root is `.rootshift/<command>/` (git-ignored). Bundles contain
`report.json`, `report.md`, `manifest.json`, `snapshot.json`,
`observations.json`, `storage.json`, rehearsal `before/after/invariants/
timeline.json` where applicable, `verify.json`/`gate.json`, and
`SHA256SUMS.txt`. Every payload is secret-scanned before writing; canonical
report hashes exclude volatile metadata (timestamps, machine paths).

## Exit-code contract (stable across commands)

- `0` — `ALLOW` or nonblocking `WARN` (always displayed distinctly)
- `1` — config / runtime / transport / internal error (e.g. missing binary preflight, config load failure)
- `2` — `BLOCK` (policy or failed mandatory invariant, including execution failures recorded as `REH-EXEC-001`)
- `3` — `INCOMPLETE` (mandatory evidence unavailable)

A successful report write never overrides a failed decision. Flags:
`--config`, `--output`, `--format json|text`, `--quiet`, `--timeout`,
`--version`, `--help`.

## GitHub Action

`action/` is a composite action (`uses: samixrd/rootshifts/action@vX`) with
inputs `version`, `binary-path`/`binary-sha256` (local test mode),
`command`, `config-path`, `output-dir`, `upload-artifact`, `artifact-name`,
and explicit Gno toolchain inputs (auto-installed checksum-verified on Linux
when a rehearsal phase is configured). It validates the command allowlist,
refuses the mutable `latest` tag, downloads the pinned release archive,
verifies it against `checksums.txt` before execution, runs the CLI, uploads
evidence, exposes `decision`/`exit-code` outputs, and fails the job with the
exact CLI exit code. See [GITHUB_ACTION.md](GITHUB_ACTION.md).

## Release packaging

GoReleaser (`.goreleaser.yaml`) builds `linux/amd64`, `linux/arm64`,
`darwin/amd64`, `darwin/arm64`, `windows/amd64` tar archives +
`checksums.txt` (SHA-256), triggered **only** by `v*.*.*` tags with a draft
release. No release was published during Stage 4 development; packaging was
validated locally/in CI configuration. See [INSTALLATION.md](INSTALLATION.md).

## Verification performed

- CLI unit tests (help/version/exit mapping, init generation + overwrite
  refusal, secret scan, fake-RPC check/inspect/gate paths, verify comparison).
- Real pinned-runtime E2E: valid gate `WARN` exit 0; defective (`lost`)
  gate `BLOCK` exit 2 with failed-invariant evidence; missing config exit 1;
  incomplete gate exit 3 (`scripts/test-action-local.sh`).
- Action installer tests: correct checksum installs, wrong checksum blocks,
  unsupported arch rejected with a clear message.
- Full offline suite, `-race`, `vet`, `gofmt`, shell syntax, clean Linux
  checkout at the exact pushed HEAD.

## Honest limitations

- `gate`'s live-inspect phase is best-effort when a rehearsal is configured
  (recorded in `gate.json`); the rehearsal is the mandatory local evidence.
  Without a rehearsal section, live unavailability correctly yields
  `INCOMPLETE`.
- `verify` cannot claim app-hash proof on `v1.8.0-rc.1` VM queries
  (`RPC_OBSERVED` at best); expected-report comparison blocks on
  package/runtime/storage drift (snapshot-hash-only differences, which bind
  volatile height fields, are non-blocking notes — corrected after pilot
  dogfooding found the false BLOCK).
- Rehearsal phases in the Action require a Linux runner or explicit pinned
  Gno inputs; macOS/Windows runners can run `inspect`/`check`/`verify`.
