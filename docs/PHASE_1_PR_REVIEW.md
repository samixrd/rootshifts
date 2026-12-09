# ROOTSHIFT Phase 1 PR #1 Merge-Readiness Audit

- Audit date: 2026-12-02
- Audited PR input: [PR #1](https://github.com/samixrd/rootshifts/pull/1)
- Branch: `rootshift/phase1-recovery`
- Audited head: `32ec9843ac11a8d0986f1cf945365cbb59d9f7cd`
- Base: `main` at `e91f464024dafd919867bfa1e289698768c346c5`

> Sections 1–14 below preserve the original audit as performed against the
> initial input head. They are historical findings, not the current verdict.
> The dated Phase 1B addendum at the end records the subsequent corrections,
> clean Linux reproduction, and current merge-readiness conclusion.

## Initial audit verdict: NOT READY

The fixed local Gno transition, pinned-release redeployment observations, and
transaction-linked historical account values are plausible and supported by
preserved outputs within their narrow scopes. However, the local VM runs are
not tied by hashes to the committed runner sources, this audit could not
reproduce the Gno runners from a clean checkout, and the Gno fixture contains
only one pending item. The current fixture therefore does not demonstrate
multi-item ordering preservation. Do not merge until the conditions at the end
of this report are met.

## 1. Repository and PR state

- The working directory was `D:\ROOTSHIFT`; repository root was
  `D:\ROOTSHIFT`; remote `origin` was
  `https://github.com/samixrd/rootshifts.git`.
- The initial worktree was clean on `rootshift/phase1-recovery` and matched
  `origin/rootshift/phase1-recovery` at
  `32ec9843ac11a8d0986f1cf945365cbb59d9f7cd`.
- PR #1 is open, targets `main`, and names that same head. GitHub reported
  `MERGEABLE` / `CLEAN`, with no review decision and no status checks reported.
- The submitted diff contained 45 changed files (26,476 insertions and 108
  deletions), including 32 evidence files.
- Audit corrections were committed as
  `3ceb46d062d019439e683284306c1dea462da491` and pushed to the same PR branch;
  PR #1 remains open and was not merged.
- The audit used no force-push, reset, merge, or destructive operation.

## 2. Changed areas reviewed

Reviewed the complete diff and all changed areas:

- [`.devcontainer/devcontainer.json`](../.devcontainer/devcontainer.json) and
  [`.gitattributes`](../.gitattributes).
- Supporting [`bootstrap-gno.sh`](../scripts/bootstrap-gno.sh) and
  [`verify-environment.sh`](../scripts/verify-environment.sh), because the
  pinned runners depend on them.
- [`PHASE_1_VALIDATION.md`](./PHASE_1_VALIDATION.md),
  [`REMOTE_DEVELOPMENT.md`](./REMOTE_DEVELOPMENT.md), and
  [`validation/evidence/README.md`](../validation/evidence/README.md).
- The rehearsal runner, Go adapter and tests, source/target Gno fixtures, and
  rehearsal documentation under [`validation/rehearsal/`](../validation/rehearsal).
- The pinned redeployment runner and test template under
  [`validation/redeployment/`](../validation/redeployment).
- [`onyx-history-probe.ps1`](../validation/historical/onyx-history-probe.ps1).
- Every added evidence file under [`validation/evidence/`](../validation/evidence),
  including historical
  captures, local Gno queries/logs/reports, redeployment logs, and the
  earlier failed diagnostic.

No product migration engine or unrelated feature was found in the diff.

## 3. Rehearsal audit

The checked-in harness is a real, fixture-specific Gno state transition. It
queries the source Gno `Snapshot()` through `gnokey`, uses Go to transform
that observed fixture into an unsigned genesis-replay call, executes the
target Gno `ImportState` during disposable `gnodev staging` genesis replay,
and queries the target Gno `Snapshot()` independently before comparing
invariants. It is not a JSON-to-JSON-only test. The captured valid, deliberately
corrupted, and corrected target queries and reports in
[`rehearsal/20261201T192031Z/`](../validation/evidence/rehearsal/20261201T192031Z)
correspond to local height-zero executions; the summary is
[`2026-12-01-finalization.json`](../validation/evidence/rehearsal/2026-12-01-finalization.json).
The corruption changes the pending value from 11 to 12; the target query
observes 12 and the verifier fails the named pending invariant. This detects a
bad target; it does not demonstrate rollback.

The adapter checks target schema version 1, participant identities/balances,
pending identity/value, source counter versus target sequence, and source
treasury versus target reserve. Participant comparison is set-based. The
fixture has exactly one pending item, so although the checker compares slices
in order, the Gno execution cannot demonstrate ordering across multiple
items. An offline unit test was added to verify that the checker rejects a
reordered two-item target; it does not replace a multi-item Gno execution.

The evidence metadata records rehearsal HEAD
`377290082932d98f12cdddcca4a621ae0dddb63a`. The runner files were uncommitted
at that HEAD and entered the PR in the later commit. The captured evidence has
no runner-source hashes or clean-worktree record. The raw output is preserved,
but the audit cannot prove that the exact committed runner sources produced
it.

**Result:** Prior evidence supports the described one-item local transition
and corruption detection. Multi-item order preservation and exact
clean-checkout reproduction remain unverified. Do not generalize this fixture
to arbitrary realms, production snapshots, or complete object-graph
preservation.

## 4. Redeployment-risk audit

The [redeployment runner](../validation/redeployment/run.sh) and
[test template](../validation/redeployment/pinned_redeploy_probe_test.go.template)
refuse any Gno checkout other than
`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730` (`v1.8.0-rc.1`), writes the probe
to a temporary test path only if that path does not exist, captures output,
and removes only that temporary test file. The successful log reports this
same Gno commit. It distinguishes the compatible existing upstream tests from
the custom probe; the existing tests do not assert cleanup of old package
objects. The proposed upstream fix is not part of this pinned baseline.

The preserved custom-probe log
[`redeployment-20261201T195045Z.log`](../validation/evidence/phase1-finalization/redeployment-20261201T195045Z.log)
reports:

| Observation | Before same-path redeploy | After redeploy |
|---|---:|---:|
| `Count()` | 40 | 0 |
| Storage | 9,515 bytes | 13,331 bytes (+3,816) |
| Deposit / escrow | 951,500 ugnot | 1,333,100 ugnot (+381,600) |

The `Free()` control reports a 5,709-byte storage reduction and 570,900 ugnot
escrow refund. The test independently reads `Count()`, the realm storage
record, and the escrow bank balance; it requires storage and escrow not to
decrease on redeploy and verifies record deposit equals escrow. The figures
support the exact fixture result, not every realm's storage behavior or actual
Onyx runtime behavior.

**Result:** The prior pinned-revision reproduction is internally consistent.
This audit could not rerun it because the Windows environment has no
`GNO_ROOT`, and no Linux Codespace was running. The successful log does not
record the ROOTSHIFT runner/template hashes or the ROOTSHIFT checkout commit.
Require a clean rerun against the final PR head before treating it as
merge-ready evidence.

## 5. Historical-query evidence audit

The final preserved capture
[`onyx-historical.json`](../validation/evidence/phase1-finalization/historical-final-20261201T192245Z/onyx-historical.json)
requests account state at H-1=`1552829` and
H=`1552830`. For the account embedded in the transaction:

- Sequence: 52 to 53.
- Balance: 2,345,300 to 2,325,100 ugnot; decrease 20,200 ugnot.
- The exact transaction hash is
  `525BDE0D781B99AB3C0096B042C900986000A961E2C069ABA9B388A895C6DC12`,
  at H, index 0, in a one-transaction block. The raw transaction contains the
  selected sender address.
- The transaction's gas fee is 20,000 ugnot; its storage-deposit event reports
  +2 bytes and 200 ugnot. The measured 20,200-ugnot balance delta equals those
  two amounts.

This supports only a narrow, transaction-linked account-query height-binding
observation. All these custom query responses still report height 0 and
`proof: null`; no cryptographic proof is available. The final realm
`HistoryJSON` and package payload are unchanged between H-1 and H, and the
selected object is missing at both heights in the final recapture. These do
not verify a changing historical realm state, complete object traversal, or
complete realm equivalence.

The original [historical probe](../validation/historical/onyx-history-probe.ps1)'s
exit-0 gate required any sender-balance change, but did not require that the
delta equal transaction gas plus storage fees. The script has been tightened
to parse and assert that accounting relationship. The preserved capture
predates this correction; its raw values were checked offline and agree, but
the updated script has not been run against Onyx. No new Onyx interaction was
performed for this audit.

## 6. Clean-checkout reproducibility

A fresh clone of the pushed audit commit
`3ceb46d062d019439e683284306c1dea462da491` was confirmed clean. Go tests,
vet, formatting, shell syntax, evidence parsing/hashes, the PowerShell parser,
the offline fee arithmetic, and the credential scan passed there. The
Gno-dependent prerequisites failed explicitly on this Windows host; these
results are blocked, not passes.

The Gno-dependent checks did **not** pass from a clean checkout in this
environment:

- `bash scripts/verify-environment.sh` exited 1 because Git Bash reports
  `MINGW64_NT-10.0-26300`; the verifier intentionally supports Linux only.
- `bash validation/rehearsal/run.sh` exited 1 with
  `Set GNO_ROOT to a complete Gno v1.8.0-rc.1 source checkout.`
- `bash validation/redeployment/run.sh` exited 1 with
  `Set GNO_ROOT to the exact Gno v1.8.0-rc.1 source checkout.`
- `GNO_ROOT` is unset; `gno`, `gnokey`, and `gnodev` are absent on the host.
  The available Codespaces were both shut down. They were not restarted, and
  no new Codespace was created.

The [rehearsal instructions](../validation/rehearsal/README.md) identify the
pinned Gno source commit and clone instructions, but this audit did not
establish the full clean Linux bootstrap and runner sequence on the final PR
head. These results are blocked, not passes.

## 7. Evidence integrity

- All 17 checked-in evidence JSON files parsed successfully.
- All six hashes embedded in the final rehearsal summary matched their files.
- All 24 repository-file hashes in the Phase 1 validation hash table matched.
  Four additional hashes refer to installed binaries in the historical
  Codespace and cannot be rechecked on this host.
- The recorded timestamps, expected corrupt-run failure, earlier failed
  historical diagnostic, and later successful historical capture are
  separately identified. No raw evidence was changed.
- Original Phase 0 and original Onyx evidence in the base branch remain
  untouched by this audit.

The evidence is observational and mostly unsigned/hash-indexed, not a
cryptographic attestation of the VM runs or a proof of historical state.

## 8. Security and repository hygiene

- No private-key, mnemonic/seed, GitHub-token, or credential-assignment
  patterns were found in the changed files.
- No production credentials, wallet operations, signing, transaction
  broadcast, Onyx writes, or realm deployment were performed.
- The rehearsal binds to loopback, disables the web server and unsafe API,
  refuses an occupied RPC port and an existing evidence directory, and uses
  unsigned genesis replay only. The redeployment probe uses an isolated VM
  test environment.
- Toolchain versions and binary checksums are pinned. The Codespaces SSH
  feature is explicitly configured with gateway forwarding disabled; no
  additional forwarded ports are configured.
- The initial Windows clean clone checked out validation Go files as CRLF
  under `core.autocrlf=true`, and `gofmt -d` reported diffs. `.gitattributes`
  now pins those Go files to LF; after normalization, `gofmt -d` passed.

## 9. Material findings

| Severity | Finding | Status |
|---|---|---|
| High | Local Gno run records pre-runner-commit HEAD `3772900…`; no runner hashes or clean-worktree record bind the captured run to the committed scripts. | Unresolved; clean rerun on final PR head required. |
| High | The audit environment cannot run the Linux/Gno runners; required environment verification and both Gno runners fail explicitly due unsupported host / missing `GNO_ROOT`. | Unresolved; reproduce on clean pinned Linux environment before merge. |
| Medium | The executed Gno fixture has one pending item, so order preservation across multiple items is not demonstrated. | Documentation corrected and checker has an offline two-item reorder test; multi-item Gno execution is required before merge. |
| Medium | Historical probe's previous success gate did not require fee/delta equality. | Script corrected; raw captured values agree, but the updated script has not been run live. |
| Low | Windows autocrlf caused Go formatting checks to fail on a clean clone. | `.gitattributes` now pins validation Go source to LF; normalized formatting check passes. |
| None | Secrets, destructive operations, or unsafe network writes found in the reviewed diff. | No finding. |

## 10. Exact commands and results

Commands were run from PowerShell unless noted. The final clean clone path was
`%TEMP%\rootshift-pr1-final-aab1acd237aa4563bd6105b047cd1f32\rootshift`.

| Command / check | Result |
|---|---|
| `git status --short --branch` (initial) | Exit 0; clean branch `rootshift/phase1-recovery`, tracking origin. |
| `git remote -v` | Exit 0; fetch and push both `https://github.com/samixrd/rootshifts.git`. |
| `gh pr view 1 --repo samixrd/rootshifts --json number,state,baseRefName,headRefName,headRefOid,baseRefOid,mergeable,reviewDecision,statusCheckRollup` | Exit 0; open PR, base `main`, head `32ec9843…`, mergeable; no checks/review decision. |
| `git diff --stat e91f464…32ec984…` and `git diff --check e91f464…32ec984…` | Exit 0; 45 files, 26,476 insertions, 108 deletions; no whitespace errors. |
| `git clone --quiet --branch rootshift/phase1-recovery --single-branch https://github.com/samixrd/rootshifts.git <temp>\rootshift` | Exit 0; clean clone at `3ceb46d062d019439e683284306c1dea462da491`; Go files checked out LF with `core.autocrlf=true`. |
| `go test -count=1 ./...` (fresh clone at `3ceb46d…`) | Exit 0; `ok github.com/samixrd/rootshifts/validation/rehearsal`. |
| `go vet ./...` (fresh clone at `3ceb46d…`) | Exit 0. |
| `gofmt -d validation\rehearsal\adapter.go validation\rehearsal\adapter_test.go` (fresh clone) | Exit 0. |
| `bash -n validation\rehearsal\run.sh`; `bash -n validation\redeployment\run.sh` (Git Bash) | Both exit 0. |
| PowerShell parser on `validation\historical\onyx-history-probe.ps1` (fresh clone) | Exit 0. |
| Offline evaluation of captured transaction fee + storage fee against account delta (fresh clone) | Passed: 20,000 + 200 = 20,200 ugnot. No RPC request was made. |
| Parse all `validation\evidence\**\*.json` (fresh clone) | 17 files; zero parse errors. |
| Verify rehearsal-summary SHA-256 entries (fresh clone) | Six entries; zero mismatches. |
| Verify published Phase 1 evidence-file SHA-256 entries (fresh clone) | 24 repository files; zero mismatches; four Codespace binary hashes not locally available. |
| Changed-file credential-pattern scan from base `e91f464…` to HEAD (fresh clone) | Exit 0; no matches. |
| `git show --check --oneline HEAD` (fresh clone) | Exit 0. |
| `bash scripts/verify-environment.sh` | Exit 1; `unsupported operating system: MINGW64_NT-10.0-26300; use Linux`. |
| `bash validation\rehearsal\run.sh` | Exit 1; missing complete Gno source checkout in `GNO_ROOT`. |
| `bash validation\redeployment\run.sh` | Exit 1; missing exact Gno source checkout in `GNO_ROOT`. |
| `gh codespace list --repo samixrd/rootshifts --json name,state,repository,lastUsedAt,machineName` | Exit 0; two matching Codespaces, both `Shutdown`; neither was started. |

Previously captured Linux/Codespace runs are cited as preserved evidence, not
as commands reproduced by this audit. The Phase 1 claims and evidence index are
in [`PHASE_1_VALIDATION.md`](./PHASE_1_VALIDATION.md) and
[`validation/evidence/README.md`](../validation/evidence/README.md).

## 11. Corrections made

- Tightened the historical probe's success condition to require the sender
  balance change to equal the raw transaction gas fee plus the storage-deposit
  event fee; added those observed amounts to future evidence output.
- Added a Go unit test that rejects a reordered two-item pending target.
- Corrected documentation so the one-item Gno run does not claim
  multi-item-order evidence; documented the provenance gap and the pre-fix
  historical capture.
- Pinned validation Go source line endings to LF and normalized formatting.
- Preserved all captured evidence files unchanged.

## 12. Remaining limitations and blockers

- The committed Gno runner code and test template have not been independently
  executed from a clean checkout at the final PR head in this audit.
- Multi-item ordering has not been exercised through Gno `ImportState`.
- The corrected historical probe has not been run against the network; only
  the old captured raw data was used for offline accounting verification.
- No realm-specific historical transition, complete object traversal,
  complete source/target equivalence, or cryptographic proof is demonstrated.
- Onyx runtime redeployment and production migration safety remain unverified.

## 13. Conditions before merging PR #1

1. On a clean checkout of the final PR head, run and retain the Linux pinned
   environment verifier, Go tests/vet/format checks, and both Gno runners.
   Record the exact ROOTSHIFT HEAD, clean worktree status, Gno source commit,
   and hashes for the runner sources and templates in the run metadata.
2. Extend the Gno fixture to at least two distinct pending items, then run
   `ImportState` and demonstrate that a reversed target fails the order
   invariant. The offline checker test alone does not satisfy this condition.
3. Rerun the redeployment probe from the clean final-head checkout against
   Gno commit `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`; retain separate
   output for upstream tests and the custom probe.
4. Run final `go test ./...`, `go vet ./...`, `gofmt -d`, Bash syntax,
   evidence JSON/hash, secret scan, and `git diff --check` checks after those
   corrections. Do not use any result from a failed prerequisite as a pass.

No Phase 2 work is authorized or recommended in this audit.

## 14. Recommended next Phase 1 investigation

Use a known, transaction-linked public realm state change to test whether an
independently queried realm value differs at H-1 and H, while recording query
height metadata, proof availability, and object-query behavior separately.
This is the most important unresolved evidence question for ROOTSHIFT's
state-survival promise; it does not authorize writes or production migration.

## Phase 1B addendum — 2026-12-02

### Verdict: READY FOR FINAL REVIEW

The Phase 1B implementation commit was tested from a clean checkout of the
exact then-current PR head. The evidence set binds that run to the ROOTSHIFT
commit, the pinned Gno source commit, the toolchain binaries, and the runner,
adapter, fixture, import, test, and template sources. The original clean-checkout,
multi-item-ordering, and final-head redeployment blockers are resolved for the
fixture and pinned source described below. This verdict does not imply
production migration safety or actual Onyx runtime validation.

### Revisions and PR state

- Initial audit input: `32ec9843ac11a8d0986f1cf945365cbb59d9f7cd`.
- Audit correction commit: `3ceb46d062d019439e683284306c1dea462da491`.
- Later branch head reported after that audit: `bb1a045f5dbfce1291759284b04eea9de3ddd037`.
- Phase 1B starting PR head: `bb1a045f5dbfce1291759284b04eea9de3ddd037`.
- Phase 1B implementation and clean Linux validation commit:
  `c27ed15734f4f681b61073f41134d1bf162fbf3e`.
- Evidence-checksum correction and clean-check validation commit:
  `426fe694d14f7f0d48a0c1cb61638baa00357f13`.
- Base: `main` at `e91f464024dafd919867bfa1e289698768c346c5`.
- PR #1 was verified OPEN, targeting `main`; no merge, force-push, or
  `main`-branch change was performed.

The commit history confirms the initial input and correction sequence
(`32ec984`, `3ceb46d`, `bb1a045`, then `c27ed15`). Phase 1B code changes are
limited to the fixture-specific rehearsal, its tests and documentation, and
the Phase 1 validation description. Narrow evidence-file attributes preserve
the raw verifier output and exact line endings of the generated metadata.
No production migration engine or unrelated feature was added.

### Areas reviewed and corrections made

Reviewed the three-item source and target Gno fixtures, rehearsal adapter,
unit tests, end-to-end runner, redeployment runner and template, environment
verifier, Phase 1 documentation, historical probe, and all baseline and
Phase 1B evidence. The Phase 1B changes:

- Extend the fixture to three distinct pending items (`invoice-1`/11,
  `invoice-2`/19, `invoice-3`/23) in deterministic order.
- Run valid, deliberately reordered, and identity/value-corrupted targets
  through the same actual Gno `ImportState` replay and independent target
  `Snapshot()` query.
- Separate order validation as `pending_order_preserved`, with expected and
  observed sequences in the failure report.
- Preserve the original evidence unchanged and label the old one-item run as
  historical baseline.
- Preserve the exact verifier output, including emitted trailing spaces, and
  retain CRLF bytes in three generated metadata files with narrowly scoped
  Git attributes; the evidence remains checksum-verified.

### Rehearsal result

The run used the actual local execution chain: source Gno observation,
fixture-specific Go adapter transformation, unsigned disposable genesis
replay, target Gno `ImportState`, and independent target query. The runner
exited 0 and verified six invariants: schema version, participant identity
and balance, pending identity and value, pending order, counter, and treasury.

| Case | Expected | Observed |
|---|---|---|
| Valid ordered target | PASS | PASS; order `invoice-1, invoice-2, invoice-3`; all six invariants passed. |
| Reordered target | Reject at `pending_order_preserved` | Rejected only at that invariant; expected `invoice-1, invoice-2, invoice-3`, observed `invoice-2, invoice-1, invoice-3`. Identity/value and other invariants passed. |
| Corrupted target | Reject at `pending_identity_and_value` | Rejected only at that invariant after import/query; `invoice-1` value changed from 11 to 12. Order and other invariants passed. |

Both negative targets imported successfully; neither expected failure was an
import, runner, or environment error. This proves ordering and corruption
detection only for this fixture. It does not prove arbitrary realm
compatibility, complete object-graph traversal, arbitrary referenced-object
preservation, or complete source/target equivalence.

### Pinned redeployment result

The baseline and Phase 1B custom probe ran against Gno source commit
`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730` (`v1.8.0-rc.1`), with separately
captured existing upstream tests and custom-probe output.

| Observation | Before same-path redeploy | After same-path redeploy |
|---|---:|---:|
| `Count()` | 40 | 0 |
| Storage | 9,515 bytes | 13,331 bytes |
| Deposit / escrow | 951,500 ugnot | 1,333,100 ugnot |

The `Free()` control reduced storage by 5,709 bytes and refunded 570,900
ugnot. The custom test independently measured the count, storage record,
deposit, and escrow. The upstream test selection passed separately and is not
presented as reproducing the custom observation.

This is one pinned-source private-realm fixture, not evidence for every realm,
every redeployment scenario, or actual Onyx runtime behavior. No live Onyx
redeployment was attempted.

### Historical-query scope

No new Onyx query was made. Preserved evidence supports only the narrow
transaction-linked account observation: sequence 52 to 53; balance 2,345,300
to 2,325,100 ugnot; delta 20,200 ugnot, matching the 20,000-ugnot transaction
fee plus 200-ugnot storage-deposit event. Realm-specific historical state
verification remains unproven: custom VM/auth responses report height 0 and
no proof; unchanged realm history/package payloads do not establish full
realm-state preservation. Complete object traversal and cryptographic proof
availability are not demonstrated.

### Clean-checkout and evidence-integrity results

Validation ran in the reused `rootshift-phase1-recovery-pinned-45577576r5xfqq4g`
Codespace (`basicLinux32gb`), in a clean detached Linux checkout of the
Phase 1B implementation commit. The environment was Ubuntu 24.04.3 LTS,
`linux/amd64`, Go `1.26.5`, and Gno `v1.8.0-rc.1` from the exact source commit
above. `scripts/verify-environment.sh` passed. Binary hashes and all required
source hashes are recorded in
[`validation/evidence/phase1b/20261201T204454Z/`](../validation/evidence/phase1b/20261201T204454Z).

The full command and exit-code record is
[`commands-and-exit-codes.txt`](../validation/evidence/phase1b/20261201T204454Z/final-head/commands-and-exit-codes.txt).
Results:

| Check | Result |
|---|---|
| `bash scripts/verify-environment.sh` | PASS, exit 0. |
| `go test -count=1 ./...` | PASS, exit 0. |
| `go vet ./...` | PASS, exit 0. |
| `gofmt -d validation/rehearsal/adapter.go validation/rehearsal/adapter_test.go` | PASS, exit 0, no output. |
| Bash syntax for rehearsal runner, redeployment runner, and environment verifier | PASS, all exit 0. |
| PowerShell parser for `validation/historical/onyx-history-probe.ps1` | PASS, zero parser errors. |
| Three-scenario Gno rehearsal | PASS, runner exit 0; expected negative cases failed only their named invariants. |
| Pinned upstream redeployment test selection | PASS, exit 0. |
| Pinned custom redeployment probe | PASS, exit 0. |
| JSON parsing | PASS, all eight Phase 1B JSON files parsed. |
| Source checksum verification | PASS, all 11 entries matched the exact commit's Git blob bytes and the clean Linux checkout. |
| Evidence checksum verification | PASS, all 61 listed evidence files matched; the manifest excludes itself. The original baseline toolchain bytes are preserved in base64 alongside a whitespace-clean rendering. |
| Credential-pattern scan | PASS, no matches in the PR diff or Phase 1B evidence. |
| `git show --check --oneline HEAD`; `git diff --check` | PASS, exit 0. |

Evidence and complete logs are in
[`validation/evidence/phase1b/20261201T204454Z/`](../validation/evidence/phase1b/20261201T204454Z).
The machine-readable summary binds the run to ROOTSHIFT commit
`c27ed15734f4f681b61073f41134d1bf162fbf3e`, the pinned Gno commit, Go/Gno
versions, four binary SHA-256 values, and hashes for the runner, adapter,
tests, fixtures, import implementation, and redeployment template. Baseline
outputs are separate from final-head outputs. Original Phase 0 and Onyx
captures were not modified.

The first post-publication clean checkout found three evidence-manifest
mismatches: Windows-authored `environment.json`, `summary.json`, and the
command record had CRLF bytes before commit, while Git normalized their
committed contents to LF. The manifest was corrected to the exact committed
bytes and revalidated from the subsequent clean checkout. No Gno query,
verification report, or raw execution log was changed to conceal a result.

### Current material findings

| Severity | Finding | Status |
|---|---|---|
| Low | Three locally authored metadata files were line-ending-normalized when committed, so the first post-publication clean checkout found manifest mismatches. | Resolved in `426fe694d14f7f0d48a0c1cb61638baa00357f13`; the manifest now matches the committed bytes and all 61 entries pass in the clean Linux checkout. |
| None | No unresolved Phase 1B engineering or evidence-integrity blocker remains for final review. | No finding. |

### Security, remaining limitations, and merge conditions

No credentials or secret patterns were found. No wallet operation, signing,
transaction broadcast, Onyx write, production deployment, or live redeployment
was performed. The rehearsal is local and fixture-specific; production
migration safety, arbitrary realm migration, complete historical realm-state
verification, complete object traversal, and proof availability remain
unverified.

No outstanding Phase 1B technical blocker was found for final review. Before
merging PR #1, confirm the pushed PR branch still points to the exact
clean-checkout-tested commit, that the PR remains open against `main`, and
that the linked evidence directory remains present and checksum-valid. Do not
interpret this verdict as permission to begin Phase 2 or as a production
readiness claim.

## Phase 1 completion follow-up — 2026-12-02

The Phase 1B `READY FOR FINAL REVIEW` assessment above was a merge-readiness
snapshot, not a Phase 1 completion verdict. The authoritative scope and current
acceptance states are recorded in
[`PHASE_1_COMPLETION_MATRIX.md`](./PHASE_1_COMPLETION_MATRIX.md); the result is
**PHASE 1 NOT COMPLETE — BLOCKERS REMAIN**.

Since the Phase 1B validation, the strict read-only realm-state probe was
re-run for transaction H=`1552505`. The selected Brinewar value already
reported `created_block=1552505` at H-1, and its H-1/H payloads matched.
That probe exited 2, as required for a failed mandatory realm-state
comparison. The pinned Gno source mounts the VM base store on an unversioned
`dbadapter`; its `LoadVersion` is a no-op. No account-only historical delta is
counted as a pass.

Current working-tree source was independently run on the existing pinned Linux
Codespace and exact Gno source commit
`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`:

- The valid three-item Gno import/replay passed all six invariants.
- The reordered target failed only `pending_order_preserved`; the corrupted
  target failed only `pending_identity_and_value`. Both were independently
  queried after Gno replay.
- The revised private-realm redeployment probe passed with `Count()` 40→0,
  storage 9,515→13,331 bytes, deposit/escrow 951,500→1,333,100 ugnot, and a
  `Free()` control refund of 570,900 ugnot for 5,709 bytes. Its new refund and
  record/escrow assertions passed.
- Pinned size-guard, streaming-output-cap, multistore-proof, and existing
  upstream redeployment test selections passed. These do not prove Onyx VM
  proof availability or general redeployment behavior.

The run outputs and independent observations are indexed in
[`validation/evidence/README.md`](../validation/evidence/README.md). These
results are from the current working tree, not yet from a clean checkout of
the exact final candidate commit. The final candidate still requires a clean
pinned-Linux run, source/evidence manifests, and matching pushed PR head. Even
if those gates pass, the mandatory historical realm-state requirement remains
failed; do not merge on a Phase 1-completion claim or start Phase 2.

---

## P1-007 Local Escaped-Object Proof Addendum (2026-12-04)

- **Pinned Gno commit:** `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`
- **Evidence:** [`validation/evidence/phase1-historical-realm/20261204T0005Z/`](../validation/evidence/phase1-historical-realm/20261204T0005Z)
- **Validation runner:** [`validation/historical/run-escaped-proof.sh`](../validation/historical/run-escaped-proof.sh) (verifies `SHA256SUMS.txt`, clones a disposable detached checkout of `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730` from `GNO_ROOT`, injects the archived test temporarily, runs `TestRootshiftEscapedObjectProof`, cleans up even on failure, and verifies `GNO_ROOT` remains clean).
- **Result:** `TestRootshiftEscapedObjectProof` passed locally (and was independently re-verified on clean Linux in the pinned Codespace against `5088e5f54d1ae9d1e3710425b045f3a092820318` alongside `go test -count=1 ./...`, `go vet ./...`, `gofmt`, `git diff --check`, `bash -n`, `jq` JSON validation, and `SHA256SUMS.txt`), verifying (A) escaped object `0f5bbfc9234b76166575c9723efa3e0a3b15f9f8:2` (`*gnolang.Block`) hash writes to `main`, (B) deterministic Amino payload `HashBytes` equality at v2 (`5f9d7dc0254d74b5b172f519ccacb951869342be`) and v3 (`ddd9eea71de893d91d1fdb015a058ea69928d98d`), and (C) per-root proof verification with all negative cases and cross-root mismatches rejected.
- **Scope boundary:** Escaped-object payload/hash/proof correspondence is locally verified only (`LOCAL_REPLAY_VERIFIED`); live Onyx historical realm-payload verification remains `UNVERIFIED`.
- **Live Onyx main-store escaped-object probe & replay pilot (`20261208T0858Z`, `20261208T0928Z`, `20261208T1115Z`):** [`validation/evidence/phase1-historical-realm/20261208T0858Z/`](../validation/evidence/phase1-historical-realm/20261208T0858Z), [`20261208T0928Z/`](../validation/evidence/phase1-historical-realm/20261208T0928Z), and [`20261208T1115Z/`](../validation/evidence/phase1-historical-realm/20261208T1115Z) establish `APP_HASH_VERIFIED` main-store hash proofs for `0ccf8008f52cc1819e9bee8575637af31735e028:2` at `H-1=1552829` (`cc8eff14105f9de263a20aced1be33e8e778659b`) and `H=1552830` (`d9688123ee2037680093e74c285064030c929e9c`) linked to `Answer` tx `525BDE0D781B99AB3C0096B042C900986000A961E2C069ABA9B388A895C6DC12`, confirm `onyx-1` ran `v1.8.0-rc.1` (`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`) at `1552829`/`1552830`, rule out archive-tip equivalence (`e9853752eb4f4de80858bd5d4766a8c48acae074` at `1686818..1709182`) and 24h snapshot replay (`0` tx blocks in `1686818..1709182`), and record a P2P genesis replay pilot (`141,177` blocks, `1.5 GB`, `block 16086` `app_hash` verified) interrupted by Codespace 30m idle suspend; historical `base` object payloads remain `UNVERIFIED`.
- **P1-007 status:** Remains `BLOCKED` for live Onyx historical realm-payload verification.

---

## P1-007 Payload Recovery & Phase 1 Closure Addendum (2026-12-09)

- **Evidence:** [`validation/evidence/phase1-historical-realm/20261209-payload-recovery/`](../validation/evidence/phase1-historical-realm/20261209-payload-recovery) (with `SHA256SUMS.txt`, `summary.json`, `independent-verification.txt`, `live-checkpoints.json`, replay/halt logs, and extracted `.raw.bin`/`.payload.bin`/`.meta.json` artifacts) and [`validation/historical/run-payload-verification.sh`](../validation/historical/run-payload-verification.sh).
- **Replay provenance & checkpoints:** Deterministic P2P replay from authentic Onyx genesis (`onyx-1`, `genesis_sha256=4b006fd7ccdec052865accc84dd29b2b76f8b57b2560789a15eedaa88f0e26c5`) using `gnoland v1.7.1-rc.1` across GovDAO halts `445000`, `754000`, and `1203400`, then `gnoland v1.8.0-rc.1` (`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`, SHA-256 `6a85d546f0e6d92c4dd75ce997127b27fb206b0842a06f53ca33414ea243a342`) to `H-1=1552829` and `H=1552830`. Replay `appHash` checkpoints match live Onyx block `N+1` `header.app_hash` at `16085`->`16086`, `445000`->`445001`, `754000`->`754001`, `1203400`->`1203401`, `1552829`->`1552830` (`cd239df0e0caf6fdafa46ec6ea98bbeb8dd020013166a9d4d97f1a4f9d34e343`), and `1552830`->`1552831` (`9806753ca97284ed66c9ceef8a51e05b3a54c94b7eaad8ce77b95f42890153c7`).
- **Independent payload verification:** `TestRootshiftHistoricalPayloadVerification` on pinned Gno `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730` verified both raw `base`-store entries for escaped object `0ccf8008f52cc1819e9bee8575637af31735e028:2` (`*gnolang.Block`, `IsEscaped=true`, `RefCount=12`): `H-1` (60,196 raw / 60,176 payload bytes, `ModTime=1262`, `HashBytes=cc8eff14105f9de263a20aced1be33e8e778659b`) and `H` (60,196 raw / 60,176 payload bytes, `ModTime=1263`, `HashBytes=d9688123ee2037680093e74c285064030c929e9c`), matching the `APP_HASH_VERIFIED` live Onyx `.store/main/key` proofs (`20261208T0858Z`) and rejecting all 5 negative payload/OID/hash controls.
- **Verdict:** `P1-007` is `PASS` within its bounded scope (escaped object `0ccf8008f52cc1819e9bee8575637af31735e028:2` across `1552829`->`1552830`; no claim of full snapshot proof, universal realm-state proof, or historical `.store/base/key` RPC support). All mandatory Phase 1 requirements (`P1-001`–`P1-012`, `P1-E01`–`P1-E06`) are now `PASS` (**PHASE 1 COMPLETE**). PR #1 remains open against `main` for review.
