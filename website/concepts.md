# Core Concepts

## Realm inspection & bounded object graph

`inspect` traverses a realm over read-only RPC (`vm/qpkg_json` roots →
`vm/qobject_json` objects → `vm/qtype_json` types) within configured
budgets (nodes, edges, depth, bytes, timeout). Completeness is strict:

- **COMPLETE** — every discovered supported reference traversed within
  scope/budgets, zero omissions/unresolved/unsupported/failures. This does
  *not* prove universal realm-state completeness.
- **PARTIAL** — budget hit, unsupported type, or unresolved reference.
- **FAILED** — root discovery failed.

Height handling is explicit: requested vs response height and binding class
(`latest` / `matched` / `mismatch` / `response_height_zero`) are preserved.
On `v1.8.0-rc.1`, VM queries return height `0` and no proofs — ROOTSHIFT
labels that honestly instead of implying historical verification.

## Preflight analyzer

Deterministic rules (`RS-CONFIG-001` … `RS-STORAGE-001`) over typed
evidence only — no hidden I/O, no LLM judgment: config consistency,
snapshot coverage, height binding, proof availability, runtime
compatibility, same-path redeploy risk (bounded to Phase 1's confirmed
private-realm conditions), and storage baseline vs budgets. Policy maps
findings to `ALLOW`/`WARN`/`BLOCK`/`INCOMPLETE`; unverified never becomes
pass, and required-proof/height/runtime policies can force `INCOMPLETE`.

## Migration rehearsal

Your config declares source realm, seed calls, target realm, and a
**Gno-native migration entrypoint with typed args**. ROOTSHIFT runs it in a
disposable loopback-only local node (two backends: `gnodev-staging`
genesis replay, `gnokey` single-node) and captures three *separate*
evidence classes per side: object graph, your declared semantic export
(e.g. `Snapshot()`), and `qstorage` storage/deposit observations.

Upgrade modes differ deliberately:

- `new_path_migrate` — state moves `v1` path → `v2` path (the demo).
- `same_path_redeploy` — same path; on this runtime redeploy resets state,
  so the migration entrypoint must repopulate it.

## Invariants

Developer-defined checks over independent before/after captures with exact
integer arithmetic — see [Invariants](/invariants). A failed `block`
invariant always blocks; missing evidence is `UNVERIFIED`, never a
passing zero.

## Evidence classifications

`APP_HASH_VERIFIED` · `RPC_OBSERVED` · `LOCAL_REPLAY_VERIFIED` ·
`UNVERIFIED` — full treatment in [Evidence & Trust Model](/evidence-trust).
