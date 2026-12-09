# ROOTSHIFT Phase 1 Completion Report

**Audit date:** 2026-12-09 (originally 2026-12-02)
**Repository:** `samixrd/rootshifts`
**Branch:** `rootshift/phase1-recovery`
**PR:** [#1](https://github.com/samixrd/rootshifts/pull/1)
**PR head at audit start:** `936d0543bf412e010bde99d61665e70363c077eb`

## Scope and verdict

**PHASE 1 COMPLETE — ALL MANDATORY REQUIREMENTS VERIFIED**

**P1-007 final verdict:** `P1-007 PASS (BOUNDED) — ESCAPED-OBJECT PAYLOADS RECOVERED VIA DETERMINISTIC REPLAY & VERIFIED AGAINST LIVE ONYX PROOFS`

> **Historical payload recovery & Phase 1 closure (`20261209-payload-recovery`):** Deterministic P2P replay from authentic Onyx genesis (`4b006fd7ccdec052865accc84dd29b2b76f8b57b2560789a15eedaa88f0e26c5`) using `gnoland v1.7.1-rc.1` across GovDAO halts `445000`, `754000`, and `1203400` followed by `gnoland v1.8.0-rc.1` (`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`, binary SHA-256 `6a85d546f0e6d92c4dd75ce997127b27fb206b0842a06f53ca33414ea243a342`) reached `H-1=1552829` and `H=1552830`. Replay `appHash` checkpoints matched live Onyx block `N+1` headers at `16085`->`16086`, `445000`->`445001`, `754000`->`754001`, `1203400`->`1203401`, `1552829`->`1552830`, and `1552830`->`1552831`. Extracted `base`-store entries for escaped object `0ccf8008f52cc1819e9bee8575637af31735e028:2` (`*gnolang.Block`, `IsEscaped=true`, `RefCount=12`, linked to `brinewar/v8.Answer` tx `525BDE0D781B99AB3C0096B042C900986000A961E2C069ABA9B388A895C6DC12`) were independently verified on pinned Gno source (`TestRootshiftHistoricalPayloadVerification`): `H-1` (60,196 raw / 60,176 payload bytes, `ModTime=1262`, `HashBytes=cc8eff14105f9de263a20aced1be33e8e778659b`) and `H` (60,196 raw / 60,176 payload bytes, `ModTime=1263`, `HashBytes=d9688123ee2037680093e74c285064030c929e9c`), rejecting all 5 negative payload/OID/hash controls and matching the `APP_HASH_VERIFIED` live Onyx `.store/main/key` proofs (`20261208T0858Z`) against live blocks `1552830` and `1552831`. This establishes `P1-007` within its bounded scope without claiming full snapshot proof, universal realm-state proof, or historical `.store/base/key` RPC support.

> **Local escaped-object reproduction (`20261204T0005Z`):** Using pinned Gno `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730` (`TestRootshiftEscapedObjectProof` on `zrealm_crossrealm38.gno`, `LOCAL_REPLAY_VERIFIED`), the local runtime was verified to write escaped object `0f5bbfc9234b76166575c9723efa3e0a3b15f9f8:2` (`*gnolang.Block`) hashes to `main`, match `gnolang.HashBytes(payload)` at both pre-mutation (v2) and post-mutation (v3) commits, and verify per-root proofs while rejecting modified hashes, altered payloads, wrong roots, wrong ObjectIDs, and cross-root proofs.
>
> **Live Onyx main-store escaped-object hash verification & replay pilot (`20261208T0858Z`, `20261208T0928Z`, `20261208T1115Z`):** On `onyx-1` (TM2 `v1.0.0-rc.0`, tip `build_version=v1.8.1-rc.1`, `tx_index=off`), `upgrades.json` confirms Onyx ran `v1.8.0-rc.1` (`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`) at `1552829`/`1552830` (since halt `1203400`). Brinewar `Answer` tx `525BDE0D781B99AB3C0096B042C900986000A961E2C069ABA9B388A895C6DC12` at `H=1552830` mutated escaped object `0ccf8008f52cc1819e9bee8575637af31735e028:2` in `.store/main/key` (`cc8eff14105f9de263a20aced1be33e8e778659b` at `1552829` -> `d9688123ee2037680093e74c285064030c929e9c` at `1552830`), and both proofs are `APP_HASH_VERIFIED` against `block 1552830` and `block 1552831` `app_hash` roots with all five negative controls rejected. Exhaustive recovery checks established that (1) archive-tip hash (`e9853752eb4f4de80858bd5d4766a8c48acae074` at `1686818..1709182`) differs from `H`, (2) the 24h pruned snapshot window (`1686818..1709182`) contains `0` tx blocks, and (3) a live P2P genesis replay pilot (`gnoland v1.7.1-rc.1`) matched Onyx `block 16086` `app_hash` (`8Mc7/TqikWii1cJY1V7P4s+xud8fdwj6Y+w8RsYkicI=`) and reached `141,177` blocks (`1.5 GB`, `~107 blocks/sec`, `~4.0h` extrapolated to `1552830`) before Codespace 30-minute idle suspend wiped ephemeral `/tmp`. P1-007 remains `BLOCKED` because historical `base` object payloads at `1552829`/`1552830` remain `UNVERIFIED`.

The authoritative criteria are reconstructed in
[the Phase 1 completion matrix](PHASE_1_COMPLETION_MATRIX.md). Phase 1B's
historical `READY FOR FINAL REVIEW` verdict described merge readiness for the
then-tested fixture and pinned-source evidence; it did not satisfy product
completion or the mandatory historical realm-state acceptance test.

## What is complete

- The pinned Go/Gno toolchain has been installed and checksum-verified in the
  existing Linux Codespace.
- Read-only Onyx status, qpkg, qobject, qtype, qstorage, and qeval probes
  captured real responses, including application/JSON-RPC negative cases.
- A bounded Amino fixture harness checks the captured live payloads and
  rejects malformed JSON, unknown/missing discriminators, and invalid
  base64-valued fields. It is not a general decoder.
- The fixture-specific Gno rehearsal executes `ImportState` through disposable
  local genesis replay and independently queries target state. Its valid,
  reordered, and corrupted cases cover schema, participants, pending identity
  and value, pending order, counter/sequence, and treasury/reserve.
- The pinned Gno redeployment risk experiment is local only. It observed
  `Count()` 40→0, storage 9,515→13,331 bytes, deposit/escrow 951,500→1,333,100
  ugnot, and a `Free()` control of 5,709 bytes / 570,900 ugnot. The revised
  probe now asserts refund arithmetic and passed on pinned Gno source.
- Pinned Gno export-size, streaming cap, multistore proof, and upstream
  redeployment regression selections passed; output includes tool hashes,
  commands, and exit codes.
- Direct `.store/main/key` proof behavior was verified on Onyx: the
  `gasPrice` value at height 1568092 included a two-op proof, and the pinned
  verifier accepted the captured value against the block app hash while
  rejecting a bad value. This proves only direct main-store key proof support,
  not VM realm-state history or proof-backed object traversal.
- The updated three-scenario rehearsal passed on the pinned Linux Codespace:
  the valid target passed all six checks, while reordered and corrupted
  targets failed only their intended invariant. Raw observations are in
  [`validation/evidence/rehearsal/20261202T080844Z/`](../validation/evidence/rehearsal/20261202T080844Z).
  Their result does not imply Onyx VM proof availability.
- No Onyx write, signing, production deployment, merge, or Phase 2
  implementation occurred.

## What changed in this audit

- Added a Go `ChainClient`/HTTP RPC validation spike with typed failures,
  bounded response reads, requested/raw height preservation, and mock tests.
- Added captured Onyx Amino fixture tests for qpkg, qobject, qtype, and qeval.
- Tightened rehearsal snapshot input validation, duplicate/empty identity
  handling, numeric overflow behavior, and regression coverage for each
  migration invariant. Distinct pending identities may legitimately share an
  equal value.
- Strengthened the local redeployment probe to check `Free()` state removal,
  escrow/record consistency, and the proportional refund arithmetic.
- Changed both Onyx probes to write collision-safe timestamped evidence and
  preserve their strict failure semantics.

## P1-007 resolution and remaining scope boundaries

The strict read-only historical RPC probe (`vm/qeval` / `.store/base/key`)
confirmed that public Onyx RPC does not expose historical `base`-store realm
payloads (`dbadapter.LoadVersion` is a no-op). Instead of relying on
unsupported RPC paths, `P1-007` was resolved by combining:
1. Live Onyx `.store/main/key` IAVL proofs (`APP_HASH_VERIFIED`, `20261208T0858Z`)
   at `H-1=1552829` and `H=1552830`.
2. Deterministic P2P historical replay from authentic Onyx genesis through
   `v1.7.1-rc.1` halts (`445000`, `754000`, `1203400`) and `v1.8.0-rc.1`
   (`1552829`, `1552830`) with exact `app_hash` checkpoint parity.
3. Extraction and independent pinned-Gno verification (`LOCAL_REPLAY_VERIFIED`,
   `20261209-payload-recovery`) of both `0ccf8008f52cc1819e9bee8575637af31735e028:2`
   payloads (`ModTime` `1262` -> `1263`), matching live main-store hashes and
   rejecting all negative controls.

All mandatory Phase 1 requirements are now `PASS`. Keep PR #1 open against
`main` for review; do not start Phase 2 or claim universal realm-state RPC
support.

## Historical Proof Boundary and Product Impact

### Verified evidence classes

1. `APP_HASH_VERIFIED` — A direct `.store/main/key` query for `gasPrice` at
   height 1568092 returned a proof whose value and key passed the pinned
   `rootmulti.DefaultProofRuntime().VerifyValue` check against block 1568092's
   app hash. A tampered value was rejected.
2. `LOCAL_REPLAY_VERIFIED` — The pinned Gno `TestAppHashCrossrealm38` scenario
   passed at commit `fc79041f4cd1a7b3edd4a316dc5ac14162eb78730` and proves
   that a deterministic cross-realm mutation changes the local multistore/app
   hash save set. It does not prove live Onyx history or expose ordinary realm
   payload bytes through a historical proof route.
3. `RPC_OBSERVED` — The Brinewar and direct `.store/base/key`/`.store/main/key`
   captures show current payload behavior and null or absent historical proof
   where applicable. They are observations, not cryptographic realm proofs.
4. `UNVERIFIED` — Complete realm traversal, arbitrary object payload history,
   live cross-realm escaped-payload continuity, and whole-realm app-hash
   equivalence.

### Escaped-object exception

Escaped objects are not a complete realm snapshot mechanism. In pinned Gno:

- Ordinary object payloads are stored in the unversioned `base` DB adapter.
- An object with refcount greater than one becomes escaped at finalization.
- Escaping sets `IsEscaped`, removes its owner, and persists the object payload
  in `base` while writing the 20-byte prefix of `SHA256(amino.MarshalAny(object))`
  under the IAVL key `oid.String()`.
- The IAVL value is an object hash commitment, not the decoded realm payload.
- The main-store IAVL tree can prove that exact hash and app-hash commitments,
  but ordinary realm payload retrieval remains unsupported at historical heights.

No live Onyx transaction was found that demonstrably changes a persistent
escaped object from a different pre/post payload with payload hash, IAVL proof,
and both block app hashes. The cross-realm local test is a mechanism
demonstration, not live network state evidence.

### Product impact

ROOTSHIFT can still safely provide rehearsal-based migration validation,
developer-defined invariant checks, redeployment/storage risk detection,
before/after evidence, and explicit RPC observation. Live realm-state claims
must remain explicitly `RPC_OBSERVED` unless the exact realm payload and block
app-hash proof are demonstrated. Do not claim complete realm snapshot proof,
whole-object-graph equivalence, or historical VM state support from escaped
object hash commitments. A future developer-defined on-chain commitment would
need separate design and trust analysis.
