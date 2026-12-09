# Phase 1: Gno Technical Validation

## Recommendation

**PHASE 1 NOT COMPLETE — BLOCKERS REMAIN.** This report's earlier account-only
historical-height observation is not the mandatory realm-state comparison.
The strict transaction-linked realm probe did not observe a change between
H-1 and H; it exited 2 and preserved the failure evidence. The pinned
toolchain, read-only endpoint captures, fixture-specific local Gno transition,
and pinned-source redeployment experiment remain valid only within their
documented scopes. No product engine, production deployment, or
transaction-broadcast code was added.

The authoritative criteria and their exact current status are in the
[Phase 1 completion matrix](PHASE_1_COMPLETION_MATRIX.md); the concise
[completion report](PHASE_1_COMPLETION_REPORT.md) summarizes the blockers.
This current verdict supersedes any earlier `PASS` recorded for account-only
historical binding or any historical “READY FOR FINAL REVIEW” merge verdict.

This report distinguishes live observations, documentation/source findings,
executed local fixtures, and unexecuted tests. A successful HTTP status alone
is not treated as an application-query success.

The original rehearsal details below refer to the preserved Phase 1
single-item run. The dated Phase 1B update in
[`PHASE_1_PR_REVIEW.md`](PHASE_1_PR_REVIEW.md) supersedes its ordering and
clean-checkout conclusions with the later exact-head reproduction.

## 1. Capability Matrix

| Capability | Result | Evidence |
|---|---|---|
| Toolchain installation | **PASS (Codespaces)** | Go `1.26.5` and Gno `v1.8.0-rc.1` installed and verified in Ubuntu 24.04.3 `x86_64`; Windows still has no Gno binaries and WSL2 distro commands time out. See [REMOTE_DEVELOPMENT.md](REMOTE_DEVELOPMENT.md) for Codespace, paths, hashes, and command results. |
| Onyx status | **PASS** | Read-only `/status` returned chain `onyx-1`, node `v1.0.0-rc.0`, build `v1.8.0-rc.1`, and a live block height. |
| `vm/qpkg_json` | **PASS** | Live Onyx response captured and JSON-parsed in [`onyx-readonly.json`](../validation/evidence/onyx-readonly.json). |
| `vm/qobject_json` | **PASS** | Live Onyx response captured and JSON-parsed; a missing-object negative case returned `/vm.ObjectNotFoundError`. |
| `vm/qtype_json` | **PASS** | Live Onyx type-definition response captured and JSON-parsed. |
| `vm/qstorage` | **PASS (query only)** | Realm-specific text response captured; identical same-height repeat returned the same values. Historical interpretation is not established by this endpoint. |
| `vm/qeval_json` | **PASS (query only)** | Live read-only expression returned typed Amino JSON; the fixture harness checks captured qeval numeric type and base64 shape but does not decode application numeric values. |
| Amino fixture harness | **PASS (structural)** | Captured live qpkg/qobject/qtype/qeval payloads are checked for observed Gno discriminators, required fields, and base64 shape; unknown/malformed cases fail. This is not a general Amino decoder. |
| Historical account-query height binding | **PASS (narrow)** | The preserved H-1/H account sequence and balance changed in accordance with the transaction at H. This does not satisfy the realm-state criterion. |
| Historical realm-state delta | **BLOCKED (pinned limitation)** | Strict probe H=`1552505` observed the H-created Brinewar `GameJSON(10)` state already at H-1; the payloads were identical and VM query responses reported height `0` with null proofs. Direct `.store/base/key` and `.store/main/key` object probes did not provide a changing realm payload with proofs at both heights. |
| Export-limit behavior | **PASS (pinned source tests)** | `TestQueryEval_SizeGuard` and `TestQueryOutputCap_Streaming` passed against exact Gno source commit `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`. |
| Proof behavior | **PASS (bounded direct-store; realm blocked)** | Pinned multistore proof tests passed. A direct `.store/main/key` `gasPrice` proof at height 1568092 verified against the matching block app hash and rejected a tampered value. Onyx VM paths returned null proofs, and realm object payloads were not accessible through a verifiable historical route. |
| Complete object traversal / snapshot completeness | **UNVERIFIED** | No exhaustive reachable/unreachable object traversal or proof verification was implemented; query output is not represented as a complete snapshot. |
| Original Phase 1 `gnodev` rehearsal | **HISTORICAL (fixture only)** | The preserved one-item run at [`20261201T192031Z/`](../validation/evidence/rehearsal/20261201T192031Z/) is not evidence of multi-item ordering or clean final-head reproduction. |
| Phase 1B multi-item `gnodev` rehearsal | **PASS (fixture only)** | The dated Phase 1B record in [`PHASE_1_PR_REVIEW.md`](PHASE_1_PR_REVIEW.md) and [`validation/evidence/phase1b/20261201T204454Z/`](../validation/evidence/phase1b/20261201T204454Z/) records valid, reordered, and corrupted three-item targets through actual Gno `ImportState` replay and independent target queries. |
| Migration invariant detection | **PASS (fixture only)** | The valid target passes six invariants; the reordered target fails only `pending_order_preserved`; the corrupted target fails only `pending_identity_and_value`. No automatic rollback is claimed. |
| Private-realm redeployment risk investigation | **PASS (risk reproduced on pinned release)** | Exact-tag source inspection and an isolated same-path redeployment test confirmed package state reset without a storage-deposit refund; see Section 8 and raw logs. |
| Onyx private-realm redeployment | **BLOCKED** | No state-changing or redeployment request was made to Onyx, as required by the safety restrictions. |

`BLOCKED` means the requested network-side test is intentionally not performed
under the safety restrictions; it does not claim a Gno binary or local
scenario was run and failed. Fixture-only results remain separately scoped.
Historical binding passes narrowly for the account query, but historical
realm-state deltas, complete traversal, and general migration guarantees are
not established.

## 2. Repository and Validation Artifacts

Added the read-only RPC validation harness, local rehearsal fixture, captured
evidence, and this report; no production engine or deployment code was added:

| Path | Purpose | Status |
|---|---|---|
| [`validation/rpc/onyx-probe.ps1`](../validation/rpc/onyx-probe.ps1) | Bounded read-only status/ABCI query harness; captures complete HTTP responses and decode metadata. | Executed; exit 0. |
| [`validation/historical/onyx-history-probe.ps1`](../validation/historical/onyx-history-probe.ps1) | Read-only block, transaction, sender-account, realm-state, and H-1/H capture. Uses a timestamped output path and collision-safe writes. Exit 2 means the strict realm-state gate was not demonstrated; exit 1 denotes request/execution failure. | Latest strict capture exited 2 because the H-1 realm payload already contained the H-created state. |
| [`validation/evidence/onyx-readonly.json`](../validation/evidence/onyx-readonly.json) | Raw status and response evidence for the five successful paths, same-height `qstorage` repeat, malformed base64, and missing object. | Captured; JSON parsed. |
| [`validation/evidence/onyx-historical.json`](../validation/evidence/onyx-historical.json) | Raw block, block-results, transaction, and H-1/H query evidence for the candidate realm. | Captured; JSON parsed; historical result `UNVERIFIED`. |
| [`validation/rehearsal/`](../validation/rehearsal/) | Fixed v0/v1 fixture, deterministic adapter, invariant checker, and loopback-only harness. | Targeted Go tests and local Codespace rehearsal passed; limitations documented. |
| [`validation/evidence/rehearsal/2026-12-01.json`](../validation/evidence/rehearsal/2026-12-01.json) | Run metadata and summarized local source/target query results and invariant outcomes. | Captured from pinned `gnodev staging`; query height 0, not historical evidence. |
| [`validation/evidence/rehearsal/20261201T183853Z/`](../validation/evidence/rehearsal/20261201T183853Z/) | Raw query responses and valid/invalid invariant reports from the same run. | Preserved; no transient debug logs included. |
| [`validation/evidence/rehearsal/2026-12-01-finalization.json`](../validation/evidence/rehearsal/2026-12-01-finalization.json) | Summary of the final three-stage pinned local rehearsal. | Captured; command exit 0; independent source/target queries and all expected invariant outcomes recorded. |
| [`validation/evidence/rehearsal/20261201T192031Z/`](../validation/evidence/rehearsal/20261201T192031Z/) | Raw source, valid, deliberately invalid, and corrected target queries/reports plus local startup logs. | Preserved; valid and corrected pass, invalid fails only `pending_identity_and_value`. The run record names Codespace HEAD `377290082932d98f12cdddcca4a621ae0dddb63a`; it does not hash the uncommitted runner sources used at that time. |
| [`validation/evidence/phase1b/20261201T204454Z/`](../validation/evidence/phase1b/20261201T204454Z/) | Phase 1B baseline and final-head reproduction outputs, source/toolchain checksums, and outcome summary. | The dated Phase 1B addendum in [`PHASE_1_PR_REVIEW.md`](PHASE_1_PR_REVIEW.md) identifies the exact run commit and limitations. |
| [`validation/evidence/phase1-finalization/onyx-readonly-20261201T190423Z.json`](../validation/evidence/phase1-finalization/onyx-readonly-20261201T190423Z.json) | New read-only Onyx RPC probe at reported tip `1555136`. | Exit 0; five successful query paths plus malformed input and missing-object cases recorded. |
| [`validation/evidence/phase1-finalization/historical-20261201T190453Z/`](../validation/evidence/phase1-finalization/historical-20261201T190453Z/) | Supplemental account-state and `vm/qpkg_json` comparisons at H-1/H. | Account sequence/balance changed at the candidate transaction; full package export was unchanged. |
| [`validation/evidence/phase1-finalization/historical-final-20261201T192245Z/`](../validation/evidence/phase1-finalization/historical-final-20261201T192245Z/) | Final transaction-bound historical-height probe. | Recorded exit 0 under the earlier gate; raw values show the sender's 20200ugnot balance delta equals the 20000ugnot gas fee plus 200ugnot storage fee. Realm history output unchanged; all response heights 0 and proofs null. |
| [`validation/evidence/phase1-finalization/onyx-readonly-20261202T074936898Z.json`](../validation/evidence/phase1-finalization/onyx-readonly-20261202T074936898Z.json) | Latest read-only Onyx status and qpkg/qobject/qtype/qstorage/qeval behavior capture. | Exit 0; SHA-256 `57781F02956AF17B4126276D5597DCED525FE57E3A65DCC0CB783FD9773F992D`. |
| [`validation/evidence/phase1-finalization/historical-20261202T074917573Z.json`](../validation/evidence/phase1-finalization/historical-20261202T074917573Z.json) | Strict H-1/H realm-state observation for transaction `11E7AFE8ADCB0D7BA687E6C9F86C1EE9CA9015B2961B69A9FC77ADA716750129`. | Probe exit 2, as required for the failed realm-state invariant; SHA-256 `03E3A28CCD9D5EB8CE9E699F2E9B38A28E90A7E18344A23B9D3B6E16D83A3388`. |
| `docs/PHASE_1_VALIDATION.md` | Phase 1 findings, evidence index, limits, and exit decision. | Complete. |

The [evidence index](../validation/evidence/README.md) lists the original and
finalization captures. Evidence is observational, not a cryptographic proof
or a complete state snapshot. The Onyx JSON preserves full raw responses,
including potentially large Amino payloads; rehearsal evidence preserves
exact local query-response lines and parsed invariant reports.

## 3. Host and Gno Toolchain

### Host verification

| Command | Result |
|---|---|
| `go version` | `go version go1.26.5 windows/amd64` |
| `go env GOMOD GOTOOLCHAIN` | `D:\ROOTSHIFT\go.mod`; `auto` |
| `git --version` | `git version 2.54.0.windows.1` |
| `node --version` | `v24.15.0` |
| `npm --version` | `12.0.2` |
| `gnokey version` | Not found; exit 1. |
| `gno version` | Not found; exit 1. |
| `gnodev version` | Not found; exit 1. |
| `gnodev --help` | Not found; exit 1. |

The host Go installation meets the official source-build minimum of Go 1.25+, but that does not prove compatibility of an uninstalled local toolchain.

### GitHub Codespaces verification

The available Codespace `rootshift-phase1-recovery-pinned-45577576r5xfqq4g`
was verified on 2026-12-02. It is Ubuntu 24.04.3 LTS (`x86_64`), using
`.devcontainer/devcontainer.json`, and was available on machine
`basicLinux32gb`. Its checkout is `rootshift/phase1-recovery` at
`377290082932d98f12cdddcca4a621ae0dddb63a`. This is the explicitly requested
recovery branch; it is not a mismatch with `main`. The pull request targets
`main`.

`scripts/verify-environment.sh` exited **0** and reported Go
`go1.26.5 linux/amd64`, `gno version: v1.8.0-rc.1`, and
`gnokey version: v1.8.0-rc.1`; all pinned Gno hashes passed. `gno` and
`gnokey` are at `/home/vscode/.local/bin/`; `gnodev` is at the same directory.
The Go executable is `/home/vscode/.local/opt/go1.26.5/bin/go`. Direct
`gno version` and `gnokey version` exited **0**; `gno --help` and
`gnokey --help` printed usage and exited **1**; `gnodev --help` exited **0**.
The installed Go binary SHA-256 was
`8da5fd321795754b994c64e3eb8a5a14ff47bd285559a7e876f3c79abafc67f9`.

The installed binaries and verifier output establish that the toolchain is
present and integrity-checked. The retained
`/workspaces/.codespaces/.persistedshare/creation.log` was inspected through
Codespace SSH. It records the post-create `bash scripts/bootstrap-gno.sh`
command, successful Go archive and Gno executable checksum checks, tool
installation, the post-start `bash scripts/verify-environment.sh` command,
and final devcontainer process exit code **0**. `gh codespace logs` itself
still exited **1** with `Permission denied (publickey,password)`; the retained
creation log provided the lifecycle evidence instead. A direct invocation
without `bash` exited **126** because the verifier is not executable; the
configured and documented `bash scripts/verify-environment.sh` invocation
exited **0**.

The verification was repeated without installing anything:
`bash scripts/verify-environment.sh` exited **0**; `go version` and
`go env GOROOT GOPATH GOPROXY` exited **0**; `gno version`, `gnokey version`,
and `gnodev --help` exited **0**. SHA-256 values matched the pinned release:

| Executable | Path | SHA-256 |
|---|---|---|
| Go | `/home/vscode/.local/opt/go1.26.5/bin/go` | `8da5fd321795754b994c64e3eb8a5a14ff47bd285559a7e876f3c79abafc67f9` |
| `gno` | `/home/vscode/.local/bin/gno` | `3bd1ba8771eee682d3cb82b079c5bc464345efbfcbf85cbd0d3e8b0e10659c4c` |
| `gnokey` | `/home/vscode/.local/bin/gnokey` | `cd66b953213e3f7a1c8d62282769aa94bddc6cceb98ddf35c87e3d5e398b57b2` |
| `gnodev` | `/home/vscode/.local/bin/gnodev` | `9c84301475adf5aaf6b58b5c45ea1a3b0b879e2dd39d9dbb4b88dcb076916b09` |

`go version` reported `go1.26.5 linux/amd64`; `gno` and `gnokey` reported
`v1.8.0-rc.1`. GitHub reports `samixrd` as billable owner, with a 30-minute
idle timeout and 30-day retention; the CLI did not expose a cost estimate or
remaining quota. Review account billing/usage before continued Codespace use.

### Docker-first recovery attempt

The four Docker commands were run independently from PowerShell through `cmd.exe`. Each exited **1** with `'docker' is not recognized as an internal or external command`:

| Command | Result |
|---|---|
| `docker version` | CLI not found; no version or daemon response. |
| `docker info` | CLI not found; daemon details unavailable. |
| `docker context ls` | CLI not found; no context/backend can be listed. |
| `docker ps` | CLI not found; daemon/container access unavailable. |

`Get-Command docker` also returned not found, and the checked standard Docker Desktop executable locations do not exist. Therefore this host cannot establish whether a Docker daemon is running, which backend it would use, whether it can run Linux containers, or whether the Windows ROOTSHIFT workspace can be mounted. The running `vmcompute` service alone does not establish any of those capabilities.

The requested `Get-Service vmcompute,LxssManager -ErrorAction SilentlyContinue` check returned `vmcompute` as `Running` with `Manual` start type; it returned no `LxssManager` entry. Bounded `wsl --status` and `wsl --list --verbose` probes each timed out after 10 seconds. Only the specific hung WSL CLI processes were stopped; no service, WSL distribution, Windows feature, or system configuration was changed.

No image was pulled, inspected, or run, and no Docker wrapper was created. The supplied immutable image references remain **unverified and unused**:

- gnodev: `ghcr.io/gnolang/gno/gnodev@sha256:6951d0688a60e55f46c9dcab8210bb813d1b42140acd7000009b409c331ecc27`
- gnokey: `ghcr.io/gnolang/gno/gnokey@sha256:58ee190a85c94f72824a033cb9356eca95ccccedc71e46fc302657a5a620598a`
- gno: `ghcr.io/gnolang/gno/gno@sha256:e14eadb1af019f49a8b66c39ded3d7cf4a8c1a786f6c62b42083f547208b1724`

The [official `v1.8.0-rc.1` release](https://github.com/gnolang/gno/releases/tag/v1.8.0-rc.1) remains the compatibility target. Since Docker is absent, image metadata, entrypoints, architecture, tool versions, restricted workspace mounts, loopback binding, and unsafe-endpoint controls could not be verified. No containerized local test was attempted.

The Windows Docker/WSL limitation remains unchanged. The verified Codespace
provides a managed Linux environment; no Docker or WSL repair was attempted.

### WSL and selected release

The Windows host has WSL 2.7.11.0 / kernel 6.1.33.2-2, with Ubuntu-22.04 and Ubuntu-24.04 registered as WSL2 distributions. Noninteractive distro startup, including a root `/bin/echo`, timed out. No WSL shutdown/restart, Windows feature change, elevation, or distro modification was attempted.

Onyx reported build `v1.8.0-rc.1`. The Onyx upgrade ledger identified tag `v1.8.0-rc.1`, commit [`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`](https://github.com/gnolang/gno/commit/fc79041f4cd1a7b3ed4b316dc5ac14162eb78730), as the deployed release. This is the compatibility target; the toolchain was subsequently verified in Codespaces, not on the Windows host.

The official [Gno installation guide](https://docs.gno.land/builders/install) documents prebuilt Linux/macOS tools pinned with `--version <tag>`, and source installation requiring Go 1.25+, Git, and Make. After WSL or another supported Linux host is operational, use the pinned release rather than `latest`:

```sh
curl -fsSL https://raw.githubusercontent.com/gnolang/gno/master/misc/install.sh | sh -s -- --version v1.8.0-rc.1
gno version
gnokey version
gnodev --help
```

Or build the selected source tag:

```sh
git clone --branch v1.8.0-rc.1 --depth 1 https://github.com/gnolang/gno.git
cd gno
make install
```

The install was not attempted because the available WSL distributions would not start. Installing another host binary or enabling Windows features without a working supported environment would not resolve the compatibility question.

## 4. Onyx Read-Only Query Results

The final [`onyx-probe.ps1`](../validation/rpc/onyx-probe.ps1) capture was taken at `2026-12-01T16:58:51.5841344Z`: status HTTP 200, chain ID `onyx-1`, node version `v1.0.0-rc.0`, build `v1.8.0-rc.1`, latest height `1553045`, latest block time `2026-12-01T16:58:42.333161392Z`. These are time-specific observations, not current guarantees.

A separate read-only finalization probe at `2026-12-01T19:04:29.3293164Z`
reported Onyx chain `onyx-1`, build `v1.8.0-rc.1`, not catching up, and
reported tip `1555136`. It exited **0** after its expected successful query
paths and negative cases; successful ABCI query responses continued to report
height `0` and null proof. Its raw capture and SHA-256 are indexed below. No
write RPC, transaction, signing, or wallet operation was made.

All five successful calls used JSON-RPC `abci_query` over HTTPS with `prove: true`. They returned HTTP 200, no top-level JSON-RPC error, no `ResponseBase.Error`, `ResponseBase.Height: "0"`, and `Proof: null`. The VM response shape had no numeric ABCI `Code` field. `ResponseBase.Data` was base64-decoded; JSON paths were parsed as JSON. This confirms those requests and response payloads, not historical height selection or cryptographic proof.

| Path | UTF-8 data | Base64 request data | Requested height | Result / decoding |
|---|---|---|---:|---|
| `vm/qpkg_json` | `gno.land/r/gnoland/wugnot` | `Z25vLmxhbmQvci9nbm9sYW5kL3d1Z25vdA==` | `1553045` | HTTP 200; no RPC/app error; response height 0, proof null; JSON decoded as `names` and `values`. |
| `vm/qobject_json` | `0a4270b76e39219aa1edf989b9f5930b4dd5fe25:18` | `MGE0MjcwYjc2ZTM5MjE5YWExZWRmOTg5YjlmNTkzMGI0ZGQ1ZmUyNToxOA==` | `1553045` | HTTP 200; no RPC/app error; response height 0, proof null; JSON decoded as an object/heap item with metadata. |
| `vm/qtype_json` | `gno.land/p/nt/grc20/v0.Token` | `Z25vLmxhbmQvcC9udC9ncmMyMC92MC5Ub2tlbg==` | `1553045` | HTTP 200; no RPC/app error; response height 0, proof null; JSON decoded as a declared type with struct fields. |
| `vm/qstorage` | `gno.land/r/gnoland/wugnot` | `Z25vLmxhbmQvci9nbm9sYW5kL3d1Z25vdA==` | `1553045` | HTTP 200; no RPC/app error; response height 0, proof null; UTF-8 text `storage: 100010, deposit: 10001000`. |
| `vm/qstorage` (repeat) | `gno.land/r/gnoland/wugnot` | `Z25vLmxhbmQvci9nbm9sYW5kL3d1Z25vdA==` | `1553045` | HTTP 200; no RPC/app error; response height 0, proof null; same decoded UTF-8 text as first call. |
| `vm/qeval_json` | `gno.land/r/gnoland/wugnot.TotalSupply()` | `Z25vLmxhbmQvci9nbm9sYW5kL3d1Z25vdC5Ub3RhbFN1cHBseSgp` | `1553045` | HTTP 200; no RPC/app error; response height 0, proof null; typed JSON result parsed (`T` primitive ID `1024`, `N` present). |

The [documented Gno query-state API](https://docs.gno.land/builders/query-state-api) and [JSON-RPC endpoint reference](https://docs.gno.land/resources/rpc-endpoints) define these request families and Amino-shaped results. Full raw HTTP bodies, response `Data` bytes, JSON-RPC errors, application errors, and decode status are retained in [`onyx-readonly.json`](../validation/evidence/onyx-readonly.json). The final capture also repeated `qstorage` at the same requested height; both returned byte-for-byte identical decoded text.

### Negative queries

| Test | Exact request data | Requested height | HTTP / JSON-RPC / ABCI | Returned height / proof | Decode |
|---|---|---:|---|---|---|
| Malformed base64 to `vm/qpkg_json` | Literal `%%%not-base64%%%` (sent without base64 encoding) | `1553045` | HTTP 200; JSON-RPC `-32602 Invalid params`, illegal base64; no ABCI response | Not present | Not attempted; request rejected before ABCI. |
| Missing object to `vm/qobject_json` | UTF-8 `0000000000000000000000000000000000000000:1`; base64 `MDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDox` | `1553045` | HTTP 200; no JSON-RPC error; application error `/vm.ObjectNotFoundError` | `0`; null | No response data to decode. |

These results demonstrate why HTTP 200 must not be treated as application success.

## 5. Historical State Selection — Critical Gate

### Final read-only recheck

The finalization probe at
[`validation/evidence/phase1-finalization/historical-final-20261201T192245Z/onyx-historical.json`](../validation/evidence/phase1-finalization/historical-final-20261201T192245Z/onyx-historical.json)
requested H-1=`1552829` and H=`1552830` and returned **PASS** for historical
height binding on the Onyx ABCI query path. The independently observed state
was the signer account for the exact transaction in block H:

| Observation | H-1 (`1552829`) | H (`1552830`) |
|---|---:|---:|
| Account sequence | `52` | `53` |
| Account balance | `2345300ugnot` | `2325100ugnot` |
| ABCI response height | `0` | `0` |
| ABCI proof | `null` | `null` |

The transaction response matches the candidate hash, H, index `0`, and no
application error. Its raw transaction bytes contain signer
`g1p9c6e9w7xz0wuy3vq96wrcamqys3eujskyjm9j`; the block contains exactly one
transaction. The transaction's `Answer` event matches `id=10`, `cell=78`,
`hit=false`; its `StorageDepositEvent` reports `bytes_delta=2` and
`fee_delta=200ugnot`. The sender's sequence advanced by exactly one and its
balance fell by `20200ugnot`, matching the transaction's `20000ugnot` gas fee
plus the `200ugnot` storage fee. Those raw values agree in the preserved
capture. The probe's exit-0 gate has since been tightened to require that
fee/delta equality; the preserved capture predates that gate change. This
transaction-linked difference at H-1/H is evidence beyond the request
parameter alone.

The realm-specific observations did **not** change for this candidate:
`HistoryJSON(10)` returned byte-identical full payloads at H-1/H (both latest
entries `n=34`, `result="Miss"`); `qstorage` returned
`storage: 439409, deposit: 43940900` at both heights; and a separate
`vm/qpkg_json` capture returned byte-identical 112047-character payloads
(SHA-256 `c2d8368d63cf65e4631a20b7be6c870c357ddfe6f500d003a7a458f3bd80a4d3`).
The selected object `0ccf8008f52cc1819e9bee8575637af31735e028:1217`, which
was present in the original capture, returned `/vm.ObjectNotFoundError` at
both heights in the final recheck. Thus the height-binding gate passes
narrowly, but this candidate does not prove a changing realm-level snapshot
or reliable historical object traversal; those remain unverified.

Every custom VM and auth query in the final probe still returned
`ResponseQuery.Height: 0` and `Proof: null`. The pinned source explains the
metadata: [`ABCIQuery`](https://github.com/gnolang/gno/blob/fc79041f4cd1a7b3ed4b316dc5ac14162eb78730/tm2/pkg/bft/rpc/core/abci.go)
forwards `height` and `prove` into `RequestQuery`; [`handleQueryCustom`](https://github.com/gnolang/gno/blob/fc79041f4cd1a7b3ed4b316dc5ac14162eb78730/tm2/pkg/sdk/baseapp.go)
selects `MultiImmutableCacheWrapWithVersion(req.Height)` before dispatching;
and the [`vm/qeval_json` handler](https://github.com/gnolang/gno/blob/fc79041f4cd1a7b3ed4b316dc5ac14162eb78730/gno.land/pkg/sdk/vm/handler.go)
sets response data without setting the response height or proof fields. The
zero/null metadata therefore does not, by itself, mean the requested state
version was ignored. The transaction-linked account transition is the
experiment-level evidence that the node honored H-1/H for this query.

The original historical capture and supplemental package/account captures
remain separately preserved at
[`validation/evidence/onyx-historical.json`](../validation/evidence/onyx-historical.json),
[`validation/evidence/phase1-finalization/historical-20261201T190453Z/`](../validation/evidence/phase1-finalization/historical-20261201T190453Z/),
and the final probe directory above. The original capture's `qobject_json`
result differs from the later recapture; do not overwrite or silently reconcile
that evidence. The latest missing-object response is recorded as an
availability limitation, not a successful object read.

The first finalization attempt at `19:12:43Z` exited **1 before issuing its
ABCI requests** because PowerShell parameter binding rejected the intentionally
empty data value for the standard `auth/accounts` path. The probe now explicitly
allows an empty string for that query parameter, and the final read-only run
completed with exit **0**. This was a local harness defect, not an Onyx RPC
failure; the diagnostic is retained in
[`historical-final-20261201T191235Z/`](../validation/evidence/phase1-finalization/historical-final-20261201T191235Z/).

The candidate was an existing public Onyx realm, not a ROOTSHIFT transaction:

| Field | Observation |
|---|---|
| Realm | `gno.land/r/g1h4uze80ughjth8g3pv9dqmempg9j29zzktvql4/brinewar/v8` |
| Block height H | `1552830` |
| Block time | `2026-12-01T16:45:42.444605299Z` |
| Block identity | `BhPlV0kNm5owcOrT1YJwLIuevVfvvHs+cDeIejSCfnw=` |
| Existing transaction hash (base64) | `UlveDXgbmas8AJawQskAmGAAqWHiwGmrqbOIqJXG3BI=` |
| Existing transaction hash (hex) | `525BDE0D781B99AB3C0096B042C900986000A961E2C069ABA9B388A895C6DC12` |
| Transaction query | HTTP 200, height `1552830`, index `0`; transaction response had no application error and included events. |
| State-change event | `Answer`, `id=10`, `cell=78`, `hit=false`, package path above. |
| Storage event | `/tm.StorageDepositEvent`, `bytes_delta=2`, `fee_delta=200ugnot`, package path above. |

The historical probe requested `vm/qeval_json` for `.../brinewar/v8.HistoryJSON(10)`, `vm/qstorage` for the realm path, and `vm/qobject_json` for object `0ccf8008f52cc1819e9bee8575637af31735e028:1217` at H-1 and H. Exact request data and base64, raw HTTP response, JSON-RPC error, application error, response data, requested/returned height, proof, and decode status are saved in [`onyx-historical.json`](../validation/evidence/onyx-historical.json).

At the original saved capture (`2026-12-01T16:58:52.1911581Z`, reported tip `1553045`):

- `HistoryJSON(10)` at both requested heights had the same latest entry: `n=21`, `index=63`, `result="Miss"`, `source="Model"`.
- `qstorage` at both requested heights returned `storage: 409918, deposit: 40991800`.
- Both returned response height `0`, proof `null`; the selected `qobject_json` object also decoded identically at H-1 and H.

The original capture did **not** produce a verified before/after pair and
correctly remained **UNVERIFIED** on its own. The later transaction-linked
account observation above resolves the narrow ABCI height-binding gate, but
the unchanged realm values in this original capture are not evidence of a
realm-state transition. No proof claim is made.

| Probe | Exact request data (UTF-8; base64) | Requested height | HTTP / JSON-RPC / ABCI | Returned height / proof | Response and decoding |
|---|---|---:|---|---|---|
| `history-before` (`vm/qeval_json`) | `gno.land/r/g1h4uze80ughjth8g3pv9dqmempg9j29zzktvql4/brinewar/v8.HistoryJSON(10)`; `Z25vLmxhbmQvci9nMWg0dXplODB1Z2hqdGg4ZzNwdjlkcW1lbXBnOWoyOXp6a3R2cWw0L2JyaW5ld2FyL3Y4Lkhpc3RvcnlKU09OKDEwKQ==` | `1552829` | HTTP 200; no RPC or app error | `0`; null | JSON decoded; latest entry `n=21`, `index=63`, `Miss`. |
| `history-at` (`vm/qeval_json`) | Same expression and base64 as `history-before` | `1552830` | HTTP 200; no RPC or app error | `0`; null | JSON decoded; same latest entry `n=21`, `index=63`, `Miss`. |
| `storage-before` (`vm/qstorage`) | Realm path above; `Z25vLmxhbmQvci9nMWg0dXplODB1Z2hqdGg4ZzNwdjlkcW1lbXBnOWoyOXp6a3R2cWw0L2JyaW5ld2FyL3Y4` | `1552829` | HTTP 200; no RPC or app error | `0`; null | UTF-8 decoded: `storage: 409918, deposit: 40991800`. |
| `storage-at` (`vm/qstorage`) | Same realm path and base64 as `storage-before` | `1552830` | HTTP 200; no RPC or app error | `0`; null | Same UTF-8 result as `storage-before`. |
| `object-before` (`vm/qobject_json`) | `0ccf8008f52cc1819e9bee8575637af31735e028:1217`; `MGNjZjgwMDhmNTJjYzE4MTllOWJlZTg1NzU2MzdhZjMxNzM1ZTAyODoxMjE3` | `1552829` | HTTP 200; no RPC or app error | `0`; null | JSON decoded as a struct value. |
| `object-at` (`vm/qobject_json`) | Same object ID and base64 as `object-before` | `1552830` | HTTP 200; no RPC or app error | `0`; null | Decoded object response matches `object-before`. |

The evidence JSON contains each full `ResponseBase.Data` value and raw HTTP response; the table summarizes potentially large responses without claiming that the decoded graph is complete.

## 6. Storage Semantics

Observed output format is plain UTF-8 text: `storage: <integer>, deposit: <integer>`. The query is realm-specific: the path argument selects the realm, and an invalid realm path returns an application error rather than an account balance. Two identical requests at the same reported height returned the same value.

The interpretation is corroborated by the official [storage-deposit documentation](https://docs.gno.land/resources/storage-deposit), the pinned Gno source, and the block event above:

- `storage` is the realm's accounted storage quantity, interpreted in bytes by the storage accounting model.
- `deposit` is the amount associated with that realm's storage, expressed in ugnot in the observed result.
- Official docs describe storage deposits as locked GNOT, assessed/refunded with storage changes; the default documented price is `100ugnot` per byte. Both the original `409918 / 40991800` and final `439409 / 43940900` observations have a 100:1 ratio, and the transaction event reported +2 bytes / +200ugnot.
- This is not the realm owner's wallet/bank balance, a transfer amount, or gas. Gas fees are separate and are not refunded with storage.
- On networks where `ugnot` is restricted, the official docs state refunds may go to the storage fee collector. `qstorage` alone does not establish which account receives a refund.

Historical `qstorage` remained unchanged across H-1/H and returned response
height zero, so that endpoint's values alone do not demonstrate a historical
transition. The final recapture returned
`storage: 439409, deposit: 43940900` at both heights; the original capture's
`409918 / 40991800` values remain in its preserved evidence. Historical
selection is instead demonstrated narrowly by the transaction-linked
`auth/accounts` sequence/balance change above. Same-height repeatability was
observed for the sample; broad stability is not claimed.

References: [Gno storage deposits](https://docs.gno.land/resources/storage-deposit), [pinned `keeper.go`](https://github.com/gnolang/gno/blob/v1.8.0-rc.1/gno.land/pkg/sdk/vm/keeper.go), and [pinned Onyx release commit](https://github.com/gnolang/gno/commit/fc79041f4cd1a7b3ed4b316dc5ac14162eb78730).

## 7. Local Rehearsal and Snapshot Examples

The pinned Codespace ran three separate `gnodev staging` target nodes, with
RPC bound to `127.0.0.1:26657`, the web server disabled, and unsafe API
disabled. The source `Snapshot()` result was queried independently through
`gnokey query vm/qeval_json`. Go parsed that observation, transformed the
fixture fields, and wrote an unsigned `-txs-file` call. Gno executed
`ImportState` during local genesis replay; a separate `gnokey query` then read
the target `Snapshot()`, and Go compared the observed values.

An earlier scratch attempt failed because the fixture transfer omitted both
`gnomod.toml` manifests. Gno therefore generated `gno.land/r/dev/...` package
paths while the harness queried the intended `gno.land/r/test/...` paths.
Adding the source and target manifests fixed the mismatch; the final run below
used the pinned paths and passed. The scratch failure logs remain in the
Codespace temporary area and are not acceptance evidence.

The original Phase 1 raw evidence is in
[`validation/evidence/rehearsal/20261201T192031Z/`](../validation/evidence/rehearsal/20261201T192031Z/).
That one-item run exited **0** and recorded:

- The valid baseline migration passed all five checks.
- The deliberately broken migration wrote pending value `12` instead of
  `11`; the independent target query observed `12`, and verification failed
  only `pending_identity_and_value`. This expected failure was part of the
  successful harness run.
- A corrected migration was replayed in a fresh node and passed all five
  checks again.
- The five exact semantics are: target schema version is `1`; participant
  identities/balances match as a set with unique source IDs; the fixture's
  single pending item identity/value matches; source `counter` equals target
  `sequence`; source `treasury` equals target `reserve`. With one pending item,
  this does not demonstrate ordering across multiple items.
- Local source and target queries report height `0`, appropriate to genesis
  replay. This is not historical-height or proof evidence.

The one-item result above is historical. Phase 1B's three-item
`ImportState`/independent-query scenarios, exact source hashes, and clean
final-head validation are recorded separately in the dated Phase 1B audit
addendum and evidence directory; they do not upgrade this fixture into a
generic migration engine.

The prior disposable counter scratch run is preserved in the existing
Codespace under `/tmp/rootshift-counter-genesis.jsonl`,
`/tmp/rootshift-gnodev-tx-replay.log`, and
`/tmp/rootshift-gnodev-tx-status.json`. It replayed an unsigned local
`Increment` genesis transaction and reached local height `2`, but no
independent counter query output was retained; it is not counted as a
standalone state-verification pass. The current v0-to-v1 evidence independently
observes source counter `4` and target sequence `4` and passes
`counter_preserved`.

The fixture uses different source and target package paths. It does not test
same-path redeployment, arbitrary Gno object traversal, inaccessible objects,
or general migration safety. The local validator generated by `gnodev` is
disposable; no wallet key was loaded, no default mnemonic was logged, and no
transaction was signed or broadcast. This is a fixed fixture, not a generic
snapshotter or production engine.

## 8. Private Realm Redeployment Behavior

**Pinned-release result — source finding plus disposable local VM reproduction:**

- `v1.8.0-rc.1` resolves to Gno commit `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`. At that commit, `AddPackage` passes an existing realm record into `RunMemPackageOverRealm` and then processes storage diffs; the machine creates a new package value while attaching the prior realm record. The pinned implementation does not release the prior package's owned object graph before replacement ([pinned keeper.go](https://github.com/gnolang/gno/blob/fc79041f4cd1a7b3ed4b316dc5ac14162eb78730/gno.land/pkg/sdk/vm/keeper.go#L1301-L1312), [pinned machine.go](https://github.com/gnolang/gno/blob/fc79041f4cd1a7b3ed4b316dc5ac14162eb78730/gnovm/pkg/gnolang/machine.go#L450-L467)).
- The compatible pinned tests selected by `go test ./gno.land/pkg/sdk/vm -run 'Redeploy' -count=1 -v` passed (exit 0). They verify redeployment authorization, replay, object-clock continuity, and realm-record/escrow consistency; they do not assert release of the prior state. The captured output is [`pinned-redeploy-existing-tests-20261201.log`](../validation/evidence/phase1-finalization/pinned-redeploy-existing-tests-20261201.log). A prior attempt to run test code from PR #6249 against the pinned release was not valid evidence and is not counted here.
- An independent temporary regression probe was run against the exact pinned source in the disposable Codespace VM, with no network endpoint or signer. It wrote 40 values, confirmed `Count() == "40"`, and observed storage/deposit/escrow at `9515` bytes / `951500ugnot`. A `Free()` control reduced the ledger by `5709` bytes and refunded `570900ugnot`. Re-adding the values and redeploying the same private path reset `Count()` to `"0"` but increased recorded storage from `9515` to `13331` bytes (+`3816`), while deposit and escrow each increased from `951500` to `1333100ugnot` (+`381600`). The test asserts the resulting state reset, non-decreasing storage/deposit, and equality of realm deposit with escrow. It does not enumerate every orphaned object ID; the object-graph interpretation is supported separately by the source.
- The probe runner and fixture are [`run.sh`](../validation/redeployment/run.sh) and [`pinned_redeploy_probe_test.go.template`](../validation/redeployment/pinned_redeploy_probe_test.go.template). Reproduce in the pinned Linux checkout with `PATH` containing the verified Go/Gno tools and `GNO_ROOT` set to the exact source checkout: `GNO_ROOT=/path/to/gno-v1.8.0-rc.1 bash validation/redeployment/run.sh`. The script rejects any other Gno commit, refuses to overwrite a temporary test or evidence file, captures the command output, and removes only its temporary test file.
- Upstream issue [#6248](https://github.com/gnolang/gno/issues/6248) describes the state/deposit loss. The proposed fix in [PR #6249](https://github.com/gnolang/gno/pull/6249), head `fa91249981c5d5c1f0471765ba08c537f75d7a73`, calls `ReleaseRedeployedObjects` before constructing the replacement package; the new realm method traces and deletes objects owned by the prior private realm so the deletions contribute to storage accounting. Its added tests check refund and repeated-redeploy behavior. This is a proposed upstream change, not part of the pinned release tested above.
- The source and local experiment establish behavior for this exact Gno source and fixture only. Whether an Onyx node behaves identically under its deployed binary and parameters remains **BLOCKED**. No Onyx redeployment, transaction, signing, or write request was made. The upstream issue's network observations are not ROOTSHIFT-verified evidence.

The probe output, including its initial compile-only diagnostic run, is indexed in [`validation/evidence/README.md`](../validation/evidence/README.md). The successful pinned test log is `validation/evidence/phase1-finalization/redeployment-20261201T195045Z.log`.

## 9. Architecture Consistency and ADR Review

No evidence invalidated a locked architecture decision, and no competing design decision was found. The existing docs already require untrusted RPC handling, separate requested/returned height fields, explicit snapshot completeness, developer-authored migration, no signing secrets in the engine, loopback-only rehearsal, and no claim that JSON snapshots are proofs.

| Topic | Validation finding | Consistency |
|---|---|---|
| RPC abstraction | VM responses expose a nested application-error field (null on successful queries); malformed base64 returned a JSON-RPC error despite HTTP 200. Preserve transport, JSON-RPC, app-error, requested-height, raw response-height, and proof separately. | Matches ADR-003 and `ARCHITECTURE.md`. |
| Historical queries | A transaction-linked account sequence/balance change at H-1/H verified requested-height binding; the selected realm payload remained unchanged and query metadata stayed height 0/proof null. | Matches ADR-003/004/005; generic height binding is verified, but a changing realm snapshot and proof remain unverified. |
| Snapshot completeness | JSON/Amino output did not demonstrate unreachable-object enumeration or point-in-time binding. | Matches ADR-004/005; no complete snapshot or proof claim. |
| Amino traversal | qpkg/qobject/qtype structures were JSON-parsed, but a production decoder or exhaustive traversal was not implemented. | Matches ADR-005; no completeness claim. |
| Storage deposits | `qstorage` is a realm storage/deposit observation, not a bank query; storage fee and gas are distinct. | Matches ADR-003/architecture/migration spec. |
| Migration adapters | A fixed developer-authored fixture adapter executed; arbitrary app state transformations still cannot be inferred. | Matches ADR-006/007 and `MIGRATION_SPEC.md`. |
| Rehearsal | Pinned `gnodev staging` ran loopback-only with unsafe API disabled; fixture results are not production or generic migration evidence. | Matches ADR-008; additive clarification recommended below. |
| GitHub Actions | No workflow or deploy action was implemented or run in Phase 1. | ADR-010 remains unchanged; no signing/deploy behavior added. |
| Gno registry | Not deployed or tested; remains deferred. | Matches ADR-011; no on-chain correctness claim. |
| Secrets/signing | No key, mnemonic, signer, or production wallet used. | Matches ADR-012; signing remains outside the engine. |

**Suggested additive ADR note, not a decision change:** record in ADR-008 that the official guide documents `gnodev staging` as having no unsafe API, while default `gnodev local` includes unsafe reset/reload endpoints. Require the selected pinned release's listener and mode flags to be verified before running rehearsal. ADR-003 can record generic Onyx historical-height binding as observed for the transaction-linked account query, while requiring a known realm-state transition before claiming realm snapshot history. No architecture file or ADR was amended in this validation.

## 10. Evidence Integrity and Reproduction

SHA-256 hashes of the checked-in harness and captured evidence:

| File | SHA-256 |
|---|---|
| `validation/rpc/onyx-probe.ps1` | `6e345d1a55c6dfd88b40ea69aded9926838bd7b4523b3ca1cfddf4812d04e7f3` |
| `validation/historical/onyx-history-probe.ps1` | `783e8d4965a68f6844d8682e5a502b7e124998ab099af4544a49c5d35d1bd42e` |
| `validation/evidence/onyx-readonly.json` | `39d84c6f0ba5d85cd106c57b4a367a92afa258ed969e2dc152eec5cd362e31e4` |
| `validation/evidence/onyx-historical.json` | `870203730456c801d538e8747a7e8f97e71df16146fa91150ef05b365faff43a` |
| `validation/evidence/rehearsal/2026-12-01.json` | `0b4e6bc26012df2f35292abecb8cff74e44d152feeab6928a2448ce0aca28513` |
| `validation/evidence/rehearsal/20261201T183853Z/source-query.txt` | `12bf9fa71469f3d2de279b508471288c5ef2de4391f264680849d156d3b9df11` |
| `validation/evidence/rehearsal/20261201T183853Z/valid-target-query.txt` | `f809ec8be1c110ed139c1ba20a38021da404b32cbf5f1db18589c0b63d7c7c80` |
| `validation/evidence/rehearsal/20261201T183853Z/invalid-target-query.txt` | `a1e86789af17c025ad9eb7baff92f0efcaa94cfd39c92bc719cbe38b09ecb419` |
| `validation/evidence/rehearsal/20261201T183853Z/valid-verification.json` | `366f01e31f5eb64a781740ba4625a04db23ee46de37f8609091e223c569b29e2` |
| `validation/evidence/rehearsal/20261201T183853Z/invalid-verification.json` | `4a88fc5156bcfba0f1a8c820456129f09a02f8065f436bc811e4caee9d72ad8f` |
| `validation/evidence/rehearsal/2026-12-01-finalization.json` | `5f58ee79bf899f3ddfab3bcf0b7eec4ddc3c3e1b867746112b5ad3ef4e9ab047` |
| `validation/evidence/rehearsal/20261201T192031Z/source-query.txt` | `12bf9fa71469f3d2de279b508471288c5ef2de4391f264680849d156d3b9df11` |
| `validation/evidence/rehearsal/20261201T192031Z/valid-verification.json` | `366f01e31f5eb64a781740ba4625a04db23ee46de37f8609091e223c569b29e2` |
| `validation/evidence/rehearsal/20261201T192031Z/invalid-verification.json` | `4a88fc5156bcfba0f1a8c820456129f09a02f8065f436bc811e4caee9d72ad8f` |
| `validation/evidence/rehearsal/20261201T192031Z/corrected-verification.json` | `366f01e31f5eb64a781740ba4625a04db23ee46de37f8609091e223c569b29e2` |
| `validation/evidence/phase1-finalization/historical-final-20261201T192245Z/onyx-historical.json` | `826be9eec47e1dd3b322a07e654f59cc142bd3e39ae27f4aa4f3f51d5f9e17db` |
| `validation/evidence/phase1-finalization/onyx-readonly-20261201T190423Z.json` | `b2e0d161fbdabf15c934767c546a9c0ddbcb3b19fc1ba4c5156e696af33e5683` |
| `validation/evidence/phase1-finalization/historical-20261201T190453Z/account-sequence-history.json` | `a91687fe75b4a4ced7dbe66d7abe6418e4f0d359869a8919e675b6bc196d538d` |
| `validation/evidence/phase1-finalization/historical-20261201T190453Z/realm-package-history.json` | `b7aa65e012026a6203fb1cbe7a7d21c1ecf4d5ab5cbce705562b1415614d895e` |
| `validation/redeployment/run.sh` | `21f771638c9921fa643156896c8305087a4471238cf184c3a649b4766479ae3f` |
| `validation/redeployment/pinned_redeploy_probe_test.go.template` | `ffc9dfa5b5d323501418aa1192a99aac68dfdf51c9af8b0b077b8af93ab0fd42` |
| `validation/evidence/phase1-finalization/redeployment-20261201T195045Z.log` | `8c308a2859eab131faec0003b0b13566ddcbf9edaf479b4b92a23493e63d4141` |
| `validation/evidence/phase1-finalization/redeployment-20261201T195010Z.log` | `0320289381e75a619c02f402ec56db95b51994ae06f5124cc1ec06ef22bd9e8a` |
| `validation/evidence/phase1-finalization/pinned-redeploy-existing-tests-20261201.log` | `ab49e9ba08576d64d2164ccb7802cbfc717398f9aaa1fbc5d63f63aefd44b9b6` |

Run from the repository root in PowerShell:

```powershell
docker version
docker info
docker context ls
docker ps
Get-Service vmcompute,LxssManager -ErrorAction SilentlyContinue
go version
go env GOMOD GOTOOLCHAIN
git --version
node --version
npm --version
gnokey version
gno version
gnodev --help
wsl --status
wsl --list --verbose
powershell -NoProfile -File .\validation\rpc\onyx-probe.ps1
powershell -NoProfile -File .\validation\historical\onyx-history-probe.ps1
Get-FileHash .\validation\evidence\onyx-readonly.json -Algorithm SHA256
Get-FileHash .\validation\evidence\onyx-historical.json -Algorithm SHA256
```

The installed-host commands return their actual environment-specific result; in this audit the Gno executable checks exited 1, and WSL distro commands timed out. The RPC probe exits 0 when its expected success and negative-query outcomes are observed; otherwise it writes evidence and exits 1. The historical probe exits **0** only when the exact block/transaction/event matches, the sender account changes at H-1/H, and its balance delta equals the transaction gas fee plus the storage-deposit event fee; it exits **2** when evidence is collected but that gate is not demonstrated, and **1** on request/execution errors. The historical probe now defaults to a timestamped `validation/evidence/phase1-finalization/` path and refuses to overwrite a capture. Both scripts use bounded HTTP timeouts, make read-only requests only, and use no credentials.

Previously recorded regression checks report that Windows `go test ./...` and
`go vet ./...` exited 0. This review found that a clean Windows clone with
`core.autocrlf=true` checked out the new Go sources as CRLF, causing `gofmt -d`
to report formatting diffs. The `.gitattributes` file now pins validation Go
sources to LF; after normalization, `gofmt -d` exits 0. Previously recorded
Linux Codespace checks (`go test ./...`, `go vet ./...`, `gofmt -d`,
`bash -n validation/rehearsal/run.sh`, and the environment verifier) are
historical results, not a clean-checkout run performed by this review. The
preserved three-stage rehearsal log reports exit 0, including the expected
invariant failure for the deliberately corrupted target. The review reran Go
tests, vet, format, shell syntax, JSON parsing, and published evidence hashes;
the exact commands and current-run results are in
[`PHASE_1_PR_REVIEW.md`](./PHASE_1_PR_REVIEW.md). Earlier Phase 0 test results
from before the fixture existed are not counted as success or failure for
this regression run.

The finalization record identifies the local rehearsal's repository HEAD as
`377290082932d98f12cdddcca4a621ae0dddb63a`, before the validation runner
files were committed in the current PR head. The Codespace was later recorded
as fast-forwarded to the PR head, but no clean-checkout rehearsal on
`32ec9843ac11a8d0986f1cf945365cbb59d9f7cd` or hashes of the runner files at
the time of the capture are retained. The captured rehearsal output is
preserved, but a fresh run against the exact PR head remains a merge condition.

## 11. Remaining Blockers and Phase 2 Prerequisites

1. Historical height binding is **PASS** for the preserved transaction-linked account query only. The strict realm-state gate is now **FAIL** for the captured candidate: the H-created Brinewar value was already present at H-1. Do not treat generic account history or a `Height: 0` response as proof of realm snapshot history.
2. Complete Gno object traversal, inaccessible/unreachable object accounting, and cryptographic proof verification remain **UNVERIFIED**. Any future snapshot must preserve an explicit incomplete status until these are handled.
3. The pinned `v1.8.0-rc.1` local VM reproduced private-realm state reset without deposit release. Whether the Onyx deployment has identical runtime behavior is **BLOCKED** and was not tested with a write.
4. The local migration adapter covers one fixed schema and fixture. Broader state shapes, error recovery, and arbitrary application migrations remain unverified; extend only under separate authorization and keep adapters developer-defined.
5. Continue keeping `qstorage`, storage-price parameters, restricted-denom refund behavior, gas, and account balance as separate evidence fields.
6. Phase 2 is not authorized by this validation. Any later work must preserve independent completeness and historical-height statuses and must never report incomplete traversal as a successful complete snapshot.

**Stop point:** Phase 1 recovery only. The fixed local migration rehearsal and pinned-release private-realm redeployment reproduction passed within their stated scopes. The mandatory realm-specific historical comparison failed; complete traversal, cryptographic proof verification, and general migration guarantees remain unverified. No Phase 2 or production engine work was started.

## Current completion follow-up — 2026-12-02

The later completion audit preserves the mandatory historical realm-state
result as **FAIL**. At H-1, the selected Brinewar value already contained
`created_block=1552505`; the strict probe exited 2 rather than treating the
account-only balance/sequence delta as a pass. The pinned source explains the
tested limitation: realm state is mounted on the unversioned `dbadapter`
store, whose `LoadVersion` is a no-op.

The updated fixture rehearsal and redeployment probes were rerun on the
existing pinned Linux Codespace, using Gno source commit
`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`. The valid three-item Gno import
passed all six invariants; reordered and corrupted imports failed only their
intended checks. The revised redeployment test passed its state reset,
record/escrow, and refund arithmetic assertions. Evidence is indexed in
[`validation/evidence/README.md`](../validation/evidence/README.md), including
[`rehearsal/20261202T080844Z/`](../validation/evidence/rehearsal/20261202T080844Z),
the timestamped redeployment log, and pinned test output.

These are current-working-tree results, not yet a clean-checkout run of the
exact final candidate commit. The final source/hash provenance gate remains
open. The authoritative requirement status and verdict are in
[`PHASE_1_COMPLETION_MATRIX.md`](./PHASE_1_COMPLETION_MATRIX.md) and
[`PHASE_1_COMPLETION_REPORT.md`](./PHASE_1_COMPLETION_REPORT.md). Phase 1 is
not complete; no Phase 2 or production migration work is authorized.
