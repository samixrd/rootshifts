# Verification Guide

What an independent evaluator can verify about ROOTSHIFT, with exact
commands. Everything below was executed by the maintainers from a clean
clone; timings/environment are in the claim-audit commit history
(`docs/CLAIM_AUDIT.md` summarizes the audit).

## Prerequisites

- Go matching `go.mod` (1.26.x) — builds and unit tests.
- For runtime demo: pinned Gno `v1.8.0-rc.1` binaries + source checkout:
  `bash scripts/bootstrap-gno.sh`, clone gno at the pinned commit, export
  `GNOROOT`, `GNODEV_BIN`, `GNOKEY_BIN` (see Installation).
- Node.js (for the website build only).

## Commands

```bash
git clone https://github.com/samixrd/rootshifts.git && cd rootshifts
go build -o rootshift ./cmd/rootshift && ./rootshift --version
go vet ./... && go test -count=1 ./...          # unit + fixture tests (offline; Gno integration tests skip without env)
go test -race -count=1 ./cmd/... ./internal/... # race scope: CLI + engine packages
bash scripts/judge-demo.sh                      # full local demo (needs toolchain env above)
```

## Demo cases (judge demo script asserts these)

| Case | Config target | Expected | Exit | Evidence |
|---|---|---|---|---|
| Healthy | `examples/rehearsal/vault-v2` | `WARN`, 16/16 invariants pass | 0 | `.rootshift/judge-demo/healthy/` |
| Lost record | `testdata/rehearsal/defects/lost` | `BLOCK`, `INV-pending-count` FAIL (4→3) | 2 | `.rootshift/judge-demo/defect-lost/` |
| Balance corruption | `testdata/rehearsal/defects/corrupt` | `BLOCK`, `INV-balance-conservation` FAIL | 2 | `.rootshift/judge-demo/defect-corrupt/` |
| Fixed | healthy config again | `WARN` | 0 | `.rootshift/judge-demo/fixed/` |

Verify checksums: `(cd .rootshift/judge-demo/healthy && sha256sum -c SHA256SUMS.txt)`.

Exit codes: `0` ALLOW/WARN · `1` config/runtime/transport/internal error ·
`2` BLOCK · `3` INCOMPLETE (required evidence unavailable).

## What kind of evidence is what

- **Unit tests** (`go test` without Gno env): config validation, analyzer
  rules over synthetic snapshots, invariant evaluator over captured JSON,
  CLI exit mapping, secret-scan bundle guards. They do **not** execute Gno.
- **Local runtime execution** (judge demo / integration tests with env):
  real `gnodev` processes on loopback executing real Gno realms —
  evidence class `LOCAL_REPLAY_VERIFIED`. This proves the migration ran
  *locally*; it is not live-chain proof.
- **RPC observations** (`inspect`/`check`/`verify` against an endpoint):
  `RPC_OBSERVED`. On `v1.8.0-rc.1`, VM queries return no proofs, so
  `APP_HASH_VERIFIED` is only reachable with an independent proof
  verifier, which this build does not supply.
- **Historical captures** under `validation/` in the private development
  history are **not** in this repository; three unit tests that used one
  captured payload skip cleanly when it is absent.

## Policy statuses

`ALLOW` (all mandatory checks passed on captured evidence) · `WARN`
(proceed; findings listed — never silently merged into ALLOW) · `BLOCK`
(policy or mandatory invariant failed) · `INCOMPLETE` (mandatory evidence
unavailable). `UNVERIFIED` findings never become PASS.

## Claims that remain unverified (do not rely on them)

- Compatibility with any Gno version other than `v1.8.0-rc.1`.
- Live-chain behavior beyond read-only observations (no live test is
  required to reproduce the demo, and none is claimed).
- Universal realm-state completeness (snapshots are bounded to discovered,
  supported references within budgets).
- Production storage/deposit costs (rehearsal measures *local* deltas;
  budgets are yours to set).
- Binary releases/tags (none published; source builds only).
- Documentation website deployment (source present; not deployed).

## Supported baseline

Gno `v1.8.0-rc.1` @ `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730` ·
Go per `go.mod` · platforms in `website/compatibility.md`.
