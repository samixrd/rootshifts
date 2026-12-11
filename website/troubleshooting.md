# Troubleshooting

## Go setup failures
- `go build` fails on version: install the Go version in `go.mod` (1.26.x).
  `go version` must run before anything else; source builds embed the git
  commit automatically (`--version` shows it).

## Gno binary mismatch / missing toolchain
- `Gno source root not configured…` (exit 1): set `rehearsal.runtime.gno_root`
  or `$GNOROOT` to a complete `v1.8.0-rc.1` checkout (contains
  `gnovm/stdlibs`). This is a clean preflight error, distinct from `BLOCK`.
- `gnodev binary … not found`: install pinned binaries
  (`bash scripts/bootstrap-gno.sh` on Linux) and/or set
  `rehearsal.runtime.gnodev_bin` / `$GNODEV_BIN` (+ `gnokey` analogue).
- Wrong Gno version: findings show `RS-RUNTIME-001` — align
  `network.gno_version` with the actual `v1.8.0-rc.1` build.

## gnodev startup failures / port conflicts
- ROOTSHIFT preflights the loopback port and fails fast with the node log
  tail if gnodev exits early or the port is taken. Free the port or re-run
  (a fresh port is allocated per run). Stale processes from other tools on
  `127.0.0.1:26657` are the usual cause — the rehearsal is the only thing
  that should bind its allocated port.

## Config errors (exit 1)
Messages name the field, e.g. shell adapters, non-loopback `rpc_host`,
wallet paths, invalid upgrade-mode path conflicts, secret keys. Fix the
named field; the shipped example
(`examples/rehearsal/rootshift.yaml`) is a valid reference.

## RPC failures / INCOMPLETE (exit 3)
- `inspect`/`check`/`verify` against an unreachable endpoint: check
  `network.rpc`, then read `report.md` — transport failures never become
  passes. `INCOMPLETE` means mandatory evidence was unavailable.
- Height-binding `UNVERIFIED` is expected on `v1.8.0-rc.1` VM queries
  (height `0`, no proofs) — see [Evidence](/evidence-trust).

## Invariant failures (BLOCK, exit 2)
Read the named invariant in `report.json`/`invariants.json`: expected vs
observed + remediation. Common causes: dropped records (`count`),
rounding/truncation (`conservation`), unstable iteration (`ordered_sequence`),
colliding IDs (`unique_key`), missing parents (`reference_integrity`),
oversized persistence (`storage_delta` budget).

## Cleanup issues
Rehearsal cleanup is verified (process stop + listener-gone + workspace
removal) and recorded as `cleanup_ok` in evidence. If a run was killed
externally (SIGKILL), remove leftover `/tmp/rootshift-rehearsal-*` dirs
manually. Report genuine orphaned `gnodev` processes as bugs with the
timeline attached.

## `gofmt -l` flags every file (Windows checkouts)

On Windows, Git may check files out with CRLF line endings
(`core.autocrlf=true`), which makes `gofmt -l` list all files even though
the committed blobs are LF-clean. Verify against the blobs instead:
`git show HEAD:<path> | gofmt -d` should be empty, or clone inside
WSL2/Linux where checkout is LF. This is a local checkout artifact, not
a formatting defect in the repository.

## Live RPC slow or timing out

Testnet endpoints can be congested: `/status` may answer while
`abci_query` times out, and load-balanced nodes may momentarily disagree
on height. ROOTSHIFT surfaces this honestly (UNVERIFIED/BLOCK/INCOMPLETE,
never a fabricated PASS). Retry after a few minutes; for reproducible
results prefer the local judge demo (`scripts/judge-demo.sh`), which
needs no network. A timeout is evidence about the *endpoint's current
health*, not about your realm.

## GitHub Action installation errors
- Checksum mismatch / unsupported platform errors abort before execution
  (by design — never bypass). Confirm the pinned `version`, platform
  support ([/compatibility](/compatibility)), and that release assets +
  `checksums.txt` match. For rehearsal phases on non-Linux runners, supply
  explicit `gno-root`/`gnodev-path`/`gnokey-path` inputs.
