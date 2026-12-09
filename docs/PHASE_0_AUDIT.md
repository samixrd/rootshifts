# ROOTSHIFT Phase 0 Final Audit

**Audit date:** 2026-12-01  
**Recommendation:** **PASS — Phase 0 approval gate only. Do not begin Phase 1 without planning the listed validation work.**

This audit is a read-only assessment except for corrections to Phase 0 documentation, `.gitignore`, and directory markers. No ROOTSHIFT product feature, transaction, deployment, or registry contract was implemented or run.

## 1. Repository Inventory

The workspace began without an existing ROOTSHIFT spike: no prior Go implementation, scripts, fixtures, package metadata, or product README were present. The current repository is initialized with Git but has no commits; all project files are currently untracked.

| File | Purpose | Completion status |
|---|---|---|
| `.gitignore` | Ignores generated build, coverage, test, log, and environment files. | Complete |
| `README.md` | Phase status, document index, and verified development checks. | Complete; test commands explicitly describe the no-package result |
| `go.mod` | Module `github.com/rootshift/rootshift`, language directive Go 1.26. | Validated; no implementation packages yet |
| `docs/PRD.md` | Problem, users, use cases, MVP, scope boundaries, metrics, and adoption risks. | Complete |
| `docs/ARCHITECTURE.md` | Mermaid system diagram, responsibilities, RPC and data boundaries, migration/rehearsal, reports, observability. | Complete; historical response-height caveat added |
| `docs/THREAT_MODEL.md` | Assets, trust boundaries, threats, and mitigations. | Complete |
| `docs/MIGRATION_SPEC.md` | Capture, snapshot, adapters, batches, invariants, comparison, failure, rollback limits, determination boundaries. | Complete; illustrative values and height binding clarified |
| `docs/TEST_STRATEGY.md` | Unit, fixture, RPC, gnodev, migration, live, adversarial, regression, and CI tests. | Complete as a plan; no product test suite exists |
| `docs/ROADMAP.md` | Output-gated Phases 0–8 and acceptance criteria. | Complete; Phase 1 has a height-selection test gate |
| `docs/INTERFACE_SPEC.md` | Draft ChainClient, Snapshotter, Rule, and adapter data contracts. | Complete as a draft; no implementation protocol claimed |
| `docs/PRODUCTION_STANDARDS.md` | Go, security, frontend, and evidence requirements. | Complete |
| `docs/PHASE_0_AUDIT.md` | This final audit and approval decision. | Complete |
| `docs/adr/ADR-001-go-core.md` | Go core-language decision. | Complete; required sections and references present |
| `docs/adr/ADR-002-cli-first.md` | CLI-first product sequencing decision. | Complete; required sections and references present |
| `docs/adr/ADR-003-rpc-abstraction.md` | Gno-specific client interface and response handling. | Complete; response height/proof limits recorded |
| `docs/adr/ADR-004-snapshot-format.md` | Versioned JSON snapshot decision; no proof claim. | Complete |
| `docs/adr/ADR-005-object-traversal.md` | Bounded, deduplicating object graph traversal. | Complete; traversal and height verification separated |
| `docs/adr/ADR-006-developer-adapters.md` | Developer-authored, pinned migration adapters. | Complete; no automatic migration |
| `docs/adr/ADR-007-invariant-model.md` | Deterministic application invariant model. | Complete |
| `docs/adr/ADR-008-local-rehearsal.md` | Throwaway gnodev rehearsal decision and safety constraints. | Complete; exact pinned-release flags remain to validate |
| `docs/adr/ADR-009-report-design.md` | One canonical report model for JSON and HTML. | Complete |
| `docs/adr/ADR-010-github-actions.md` | Pinned, least-privilege CI wrapper decision. | Complete |
| `docs/adr/ADR-011-attestation-registry.md` | Deferred optional Gno registry decision. | Complete; no correctness claim |
| `docs/adr/ADR-012-security-signing.md` | External signer and no private-key-in-engine boundary. | Complete |
| `internal/config/rootshift.schema.json` | Draft JSON Schema for network, realm, traversal limits, migration, and invariants. | JSON Schema meta-validation and example validation passed |
| `examples/rootshift.example.yaml` | Clearly labeled illustrative configuration; does not claim that its realm exists. | YAML parsed and schema-validated |
| `testdata/README.md` | Fixture requirements; explicitly says no fabricated live fixture data. | Complete |
| `action/.gitkeep` | Keeps the future Action directory in version control. | Intentional empty structure marker |
| `cmd/rootshift/.gitkeep` | Keeps the future CLI command directory in version control. | Intentional empty structure marker |
| `gno/p/.gitkeep` | Keeps the future Gno pure-package directory in version control. | Intentional empty structure marker |
| `gno/r/.gitkeep` | Keeps the future Gno realm-package directory in version control. | Intentional empty structure marker |
| `internal/amino/.gitkeep` | Keeps the future Amino package directory in version control. | Intentional empty structure marker |
| `internal/analyzer/.gitkeep` | Keeps the future analyzer directory in version control. | Intentional empty structure marker |
| `internal/chain/.gitkeep` | Keeps the future RPC adapter directory in version control. | Intentional empty structure marker |
| `internal/invariants/.gitkeep` | Keeps the future invariant package directory in version control. | Intentional empty structure marker |
| `internal/migration/.gitkeep` | Keeps the future migration package directory in version control. | Intentional empty structure marker |
| `internal/rehearsal/.gitkeep` | Keeps the future rehearsal package directory in version control. | Intentional empty structure marker |
| `internal/report/.gitkeep` | Keeps the future report package directory in version control. | Intentional empty structure marker |
| `internal/snapshot/.gitkeep` | Keeps the future snapshot package directory in version control. | Intentional empty structure marker |
| `web/.gitkeep` | Keeps the future web console directory in version control. | Intentional empty structure marker |

There are **13 zero-byte files**, all intentional `.gitkeep` markers. No accidental empty documentation, schema, or source files were found. There is no Go implementation, test, script, contract, frontend, or Action code. Empty directories are now preserved when the tree is committed.

## 2. Documentation Completeness

- All six required primary documents physically exist.
- All 12 ADR files exist and contain Context, Decision, Alternatives, Advantages, Disadvantages, Risks, and Evidence and References sections.
- README, configuration schema, interface draft, example configuration, and test-data specification exist.
- Internal Markdown links resolve to files or directories.
- All external Markdown URLs were fetched successfully (HTTP 200): Gno RPC/state-query/gnodev/install/interrealm/network docs, Gno source, gnokey docs, GitHub Actions security guidance, and RFC 8259.
- The architecture Mermaid block is a syntactically conventional `flowchart LR`; node labels and edges were manually checked. A Mermaid renderer/parser was not installed, so rendered-layout validation remains a non-blocking limitation.
- JSON Schema Draft 2020-12 meta-validation passed with `jsonschema 4.26.0`. The YAML example parsed with PyYAML and validated against the schema, including the nullable `realm.height`.
- Gno and shell command examples were reviewed. `go test`/`go vet` are not presented as passing in an empty Go tree.

## 3. Toolchain Verification

| Command | Result |
|---|---|
| `git --version` | `git version 2.54.0.windows.1` |
| `node --version` | `v24.15.0` |
| `npm --version` | `12.0.2` |
| `gnokey version` | Not installed; executable lookup failed |
| `gnodev version` | Not installed; executable lookup failed |
| `gno version` | Not installed; executable lookup failed |

### Official Gno Installation Guidance

The official [Gno installation guide](https://docs.gno.land/builders/install) documents:

- Prebuilt tool downloads for Linux/macOS, optionally pinned with the install script's `--version <tag>`.
- Source installation requiring **Go 1.25 or newer**, Git, and Make, using `make install`; individual targets include `make install.gno`, `make install.gnokey`, and `make install.gnodev`.
- Verifying `gno version`, `gnokey version`, and `gnodev --help`; `gnodev version` is not the documented verification command.

The current host is Windows. The official prebuilt shell installer is documented for Linux/macOS, not native Windows; use a supported Linux environment such as WSL2, or a supported Linux/macOS host, and follow the official guide. The installed Go 1.26.5 meets the documented source-build minimum. The Onyx node reported build `v1.8.0-rc.1` during this audit; that is the remote node version, **not** a claim that local Gno tools are installed or compatible.

Official commands for a supported Unix-like environment:

```sh
# Prebuilt tools (pin <tag> after choosing a compatible release)
curl -fsSL https://raw.githubusercontent.com/gnolang/gno/master/misc/install.sh | sh -s -- --version <tag>

# Or build from source (Go 1.25+, Git, Make required)
git clone https://github.com/gnolang/gno.git
cd gno
make install

# Verify
gno version
gnokey version
gnodev --help
```

## 4. Go Command Outputs and Exit Codes

Each required command was run independently from `D:\ROOTSHIFT`. Stdout and stderr are shown separately.

### `go version`

```text
stdout:
go version go1.26.5 windows/amd64
stderr: <empty>
exit code: 0
```

### `go env GOMOD GOTOOLCHAIN`

```text
stdout:
D:\ROOTSHIFT\go.mod
auto
stderr: <empty>
exit code: 0
```

### `go list ./...`

```text
stdout: <empty>
stderr:
go: warning: "./..." matched no packages
exit code: 0
```

### `go test ./...`

```text
stdout: <empty>
stderr:
go: warning: "./..." matched no packages
no packages to test
exit code: 1
```

### `go vet ./...`

```text
stdout: <empty>
stderr:
go: warning: "./..." matched no packages
no packages to vet
exit code: 1
```

**Cause:** the Phase 0 tree deliberately contains no Go source packages. `go.mod` is not defective: `GOMOD` resolves to the repository module, `go list -m` returned `github.com/rootshift/rootshift` with exit 0, `go mod verify` returned `all modules verified` with exit 0, and `go mod edit -json` parsed the module. The `go test` and `go vet` exit codes are nonzero and are **not test/vet successes**; their no-package condition is expected until implementation starts.

## 5. Onyx Connectivity and Read-Only State Queries

No transaction was broadcast.

### Status

Read-only `GET https://rpc.onyx.testnets.gno.land:443/status` returned HTTP 200:

- Chain ID: `onyx-1`
- Build version: `v1.8.0-rc.1`
- Node version: `v1.0.0-rc.0`
- Latest height: `1552588`
- Latest block time: `2026-12-01T16:31:05.357337024Z`
- `catching_up`: `false`

### Query Method and Response Semantics

Queries used JSON-RPC `abci_query` over HTTPS with `path`, base64-encoded UTF-8 `data`, requested `height`, and `prove: true`. All listed requests received HTTP 200 and a top-level JSON-RPC result. For the successful `vm/` module queries, `ResponseBase.Error` was `null`, `ResponseBase.Data` was decoded as below, but the response contained **`Height: "0"` and `Proof: null`**. There is no numeric `ResponseBase.Code` field in these returned module response objects; the application error is represented by `ResponseBase.Error`.

| ABCI path | `data` and base64 encoding | Requested height | HTTP / ABCI result | Response height / proof | Decode |
|---|---|---:|---|---|---|
| `vm/qpkg_json` | `gno.land/r/gnoland/wugnot` / `Z25vLmxhbmQvci9nbm9sYW5kL3d1Z25vdA==` | `1552538` | 200; no app error | `0`; null | Base64 UTF-8 decoded and JSON parsed; package names/values included RefValues |
| `vm/qobject_json` | `0a4270b76e39219aa1edf989b9f5930b4dd5fe25:18` / `MGE0MjcwYjc2ZTM5MjE5YWExZWRmOTg5YjlmNTkzMGI0ZGQ1ZmUyNToxOA==` | `1552544` | 200; no app error | `0`; null | Base64 UTF-8 decoded and JSON parsed; returned HeapItemValue/ObjectInfo and a referenced Token value |
| `vm/qtype_json` | `gno.land/p/nt/grc20/v0.Token` / `Z25vLmxhbmQvcC9udC9ncmMyMC92MC5Ub2tlbg==` | `1552544` | 200; no app error | `0`; null | Base64 UTF-8 decoded and JSON parsed; declared type/struct fields returned |
| `vm/qstorage` | `gno.land/r/gnoland/wugnot` / `Z25vLmxhbmQvci9nbm9sYW5kL3d1Z25vdA==` | `1552538`, `1552544` | 200; no app error | `0`; null | UTF-8 text: `storage: 100010, deposit: 10001000` |
| `vm/qeval_json` | `gno.land/r/gnoland/wugnot.TotalSupply()` / `Z25vLmxhbmQvci9nbm9sYW5kL3d1Z25vdC5Ub3RhbFN1cHBseSgp` | `1552588` | 200; no app error | `0`; null | Base64 UTF-8 decoded and JSON parsed; returned a typed numeric result |

The qpkg response at requested height `1552539` and at `1552544` decoded to identical package JSON, with `Height: "0"` in both responses. This confirms request acceptance, **not** historical state selection: the observed value did not change across those heights. Module response height and proof metadata therefore cannot currently certify which historical state was read.

### Negative/Exploratory Query Responses

These read-only probes failed at the application/query layer; they are not reported as successful state reads:

| Path / input | HTTP / response | Meaning |
|---|---|---|
| `vm/qpkg_json`, `gno.land/r/demo/counter` (base64 `Z25vLmxhbmQvci9kZW1vL2NvdW50ZXI=`) | HTTP 200; `ResponseBase.Error` discriminator `/vm.InvalidPkgPathError`; response height `0`, proof null | That package path was absent on the current Onyx node |
| `vm/qstorage`, same demo path | HTTP 200; `/vm.InvalidPkgPathError`; response height `0`, proof null | Realm was not found |
| `vm/qtype_json`, `gno.land/p/demo/avl.Node` | HTTP 200; `/vm.InvalidExprError`; response height `0`, proof null | Type was not found on the current node |
| `vm/qobject_json`, `0000000000000000000000000000000000000000:1` | HTTP 200; `/vm.ObjectNotFoundError`; response height `0`, proof null | Deliberately invalid object ID was not found |
| Initial URI-form probe with quoted, non-base64 `data` | HTTP 200; top-level JSON-RPC error `-32602`, invalid base64; no ABCI response | Request encoding was invalid; subsequent probes used valid base64 JSON-RPC parameters |

### Verified Versus Unverified Gno Capabilities

**Verified by live read-only Onyx probes:** current status/chain ID/version/height; successful `vm/qpkg_json`, `vm/qobject_json`, `vm/qtype_json`, `vm/qstorage`, and `vm/qeval_json`; base64-encoded ABCI query data; Amino JSON response decoding; lazy object/type references; qstorage text result. These successful `vm/` module replies did not include proofs or a usable nonzero response height.

**Verified by official docs, not by this live audit:** JSON-RPC/ABCI query parameters and error nesting; supported structured query paths; `gnodev` local/genesis/replay/export features; Go client availability; storage-deposit concepts; Gno interrealm semantics; private-package re-upload behavior.

**Not verified:** that requested historical heights select the expected state; proof behavior on a specific `.store/` key; qstorage raw format/units across versions; rate-limit thresholds; recursive visibility of unreachable/inaccessible objects; current public/private `MsgAddPackage` behavior and private-redeployment behavior on Onyx; gnokey transaction simulation behavior; actual gnodev rehearsal; local Gno tool version compatibility. These are Phase 1 validation dependencies.

The official reference pages reviewed include [Gno project configuration](https://docs.gno.land/resources/configuring-gno-projects), [storage deposits](https://docs.gno.land/resources/storage-deposit), and [gnokey interaction](https://docs.gno.land/users/interact-with-gnokey), in addition to the RPC, query-state, networks, gnodev, installation, and interrealm references linked above and in the ADRs.

## 6. Architecture Consistency Audit

The ADRs, PRD, architecture, and migration spec are consistent after these clarifications:

- **RPC abstraction:** a small Gno-specific `ChainClient`; check `ResponseBase.Error`; retain requested and raw response heights separately.
- **Historical queries:** the VM module response's `Height: "0"` is not evidence that the requested height was honored. Phase 1 must compare a known changing realm value at two requested heights.
- **Snapshot completeness:** graph traversal completeness and point-in-time height binding are independent. A snapshot cannot claim an exact historical point if height binding is unverified.
- **Amino/object traversal:** qpkg provides roots; qobject exposes object content; qtype resolves declared type metadata. Bounded traversal cannot claim to enumerate unreachable objects or guarantee full graph coverage.
- **Proofs:** tested vm module responses have `Proof: null`. `.store/` proof availability is a separate API behavior. No document describes a JSON snapshot as a cryptographic proof.
- **Storage/deployment:** qstorage is a realm storage/deposit observation, not an account bank-balance query. It does not expose a traversal proof. Gno project docs describe a private package re-upload as fully overwriting the old version, while the storage-deposit docs and issue [#6248](https://github.com/gnolang/gno/issues/6248) describe a state/deposit failure mode. Treat this as a version-specific behavior requiring a safe reproduction, not a guarantee of state continuity or deposit release. It was not reproduced in this audit.
- **Migration:** developer-defined, pinned subprocess adapter only for MVP; no in-process adapter and no automatic arbitrary migration. Adapter output cannot self-assert invariant success.
- **Rehearsal:** gnodev is throwaway/local only, loopback-bound, no production keys, unsafe API disabled, and pinned-release flags must be confirmed before execution.
- **Reports:** JSON and HTML are renderings of one report model; findings require evidence and limitations.
- **GitHub Actions:** pinned immutable action revisions, least privilege, no signing/deploy behavior, no secrets for untrusted PRs, sanitized artifacts.
- **Registry:** deferred optional Phase 6; digest/provenance record only, no correctness or state proof claim.
- **Secrets:** signing and private keys remain outside ROOTSHIFT; no production broadcast path is specified.

No unresolved critical architecture contradiction remains. The remaining items are explicitly scoped technical validation questions, not competing design decisions.

## 7. Remaining Blockers and Risks

1. **Historical state selection is not yet demonstrated.** The current response exposes `Height: "0"`; a known state transition must be queried at both sides of its block height before a snapshot can claim point-in-time binding.
2. **No Gno toolchain is installed.** gnodev replay/export and local migration behavior have not run.
3. **No live storage deposit settlement or private re-deployment test was run.** Issue #6248 is a known concern; any state-changing test needs a throwaway funded account and explicit approval.
4. **Graph completeness is inherently bounded.** Unreachable, inaccessible, or export-limited objects cannot be treated as captured.
5. **Current Onyx query responses returned no proof and response height zero.** Do not infer proof or exact historical semantics.
6. **Mermaid rendering was not exercised.** The diagram syntax was manually inspected; no Mermaid CLI/parser was available.
7. **No Go packages exist.** `go test`/`go vet` return the expected no-package failures, rather than a passing test result.

## 8. Phase 1 Prerequisites and Measurable Plan

Do not begin implementation until the team has selected a pinned Gno tool version compatible with the target network and installed `gnokey`, `gno`, and `gnodev` in a supported environment.

1. **Toolchain:** record tool versions and source/release tag; verify `gnokey version`, `gno version`, and `gnodev --help`.
2. **Read-only RPC:** capture actual status, block metadata, ABCI response fields, HTTP/JSON-RPC/application errors, and response-size behavior.
3. **Historical behavior:** identify a realm value changed at known block `H`; query at `H-1` and `H`; require the observed values to differ as expected. Record requested height, response height, block identity, and proof separately. Until this passes, snapshots remain `height_binding: unverified`.
4. **State endpoints:** retain fixtures for successful qpkg/qobject/qtype/qstorage/qeval JSON responses, including an explicit missing-object/type case; verify data/type decoding and query caps.
5. **Deposits:** reconcile qstorage observations with documentation/source and clearly distinguish realm deposit from wallet balance. Do not submit a redeployment transaction unless separately approved.
6. **Deployment and simulation:** verify documented public/private `MsgAddPackage` semantics and gnokey simulation on the selected release. Do not broadcast an add-package or redeploy transaction as part of this verification.
7. **Local rehearsal:** start a pinned, throwaway gnodev process with loopback-only RPC and unsafe endpoints disabled; verify state seed/replay/export. Never use a production validator key.
8. **Phase 1 exit:** publish a versioned capability matrix with pass/fail/unverified values, reproducible requests, fixture digests, and no fabricated data. Unsupported behavior stays a blocker, not a successful fallback.

**Human approval required:** any test that broadcasts a state-changing Onyx transaction, including private redeployment. The Phase 1 plan above is otherwise read-only and local.

## 9. Reproduction Commands

Run each command independently from the repository root:

```powershell
go version
go env GOMOD GOTOOLCHAIN
go list ./...
go test ./...
go vet ./...
go list -m
go mod verify
git --version
node --version
npm --version
gnokey version
gnodev --help
gno version
```

These Gno commands are expected to fail until the tools are installed. The requested `gnodev version` executable lookup was also checked and found absent; the official guide recommends `gnodev --help` to verify that executable.

Read-only Onyx status:

```powershell
Invoke-WebRequest -Uri 'https://rpc.onyx.testnets.gno.land:443/status' -UseBasicParsing
```

For state queries, POST JSON-RPC `abci_query` to `https://rpc.onyx.testnets.gno.land:443/` with each table's path/data, base64-encoded UTF-8 data, requested height, and `prove: true`. Inspect both top-level JSON-RPC error and `result.response.ResponseBase.Error`; decode `ResponseBase.Data` only when non-null. No transaction endpoint is used.

Schema/example validation (requires Python, PyYAML, and `jsonschema`):

```powershell
python -c "import json,yaml; from jsonschema import Draft202012Validator,FormatChecker; s=json.load(open('internal/config/rootshift.schema.json')); Draft202012Validator.check_schema(s); Draft202012Validator(s,format_checker=FormatChecker()).validate(yaml.safe_load(open('examples/rootshift.example.yaml'))); print('PASS')"
```

Documentation links were checked against this tree and fetched URLs; Go test/vet outputs above document the exact expected empty-module result. No repository product tests or Onyx transaction tests are claimed.
