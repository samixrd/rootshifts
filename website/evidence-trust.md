# Evidence & Trust Model

## Evidence classes

| Class | Meaning | ROOTSHIFT produces it when |
|---|---|---|
| `APP_HASH_VERIFIED` | ABCI proof verified against a trusted app-hash root | Only with an independent proof verifier — **never from VM module queries** on `v1.8.0-rc.1` (they return `Proof: null`) |
| `RPC_OBSERVED` | Read from a node's RPC | Live `inspect`/`check`/`verify` observations |
| `LOCAL_REPLAY_VERIFIED` | Executed on a local node you control | Rehearsal captures and invariant findings |
| `UNVERIFIED` | Could not be established | Missing/failed queries, absent proofs, incomplete snapshots |

RPC observations without proofs are **not** cryptographic verification.
`UNVERIFIED` is a first-class outcome: it can force `INCOMPLETE` and can
never silently become `PASS`.

## Canonical reports

`report.json` is the machine-readable canonical bundle (Stage 2 schema):
config hash, snapshot coverage + canonical snapshot hash, observations,
findings, policy outcome, evidence classifications, omissions/limitations,
artifact refs, and a `canonical_hash` over the deterministic subset
(volatile timestamps/paths excluded). `report.md` renders the same content
for humans — green summaries are suppressed when blocking/incomplete
conditions exist. `manifest.json` lists artifact SHA-256 checksums without
self-referential hashing; `SHA256SUMS.txt` covers the whole directory.

Representative finding (abbreviated):

```json
{ "rule_id": "INV-pending-count", "severity": "CRITICAL", "status": "FAIL",
  "expected": "4", "observed": "3", "evidence_class": "LOCAL_REPLAY_VERIFIED",
  "explanation": "count mismatch: expected 4, got 3" }
```

## Completeness honesty

Graph (runtime objects), semantic app-state (your export), and
storage/deposit observations are reported as **separate** diffs — never
merged into one universal snapshot. `COMPLETE` means bounded traversal
finished cleanly within declared budgets; an incomplete snapshot cannot
support a full-preservation claim, and omissions are always listed.

## Provenance & limits

Reports record tool version, config hash, snapshot hash, runtime version,
heights/binding, and (for rehearsals) RPC address + timeline. Machine paths
and timestamps are provenance, excluded from canonical hashes. A successful
rehearsal is *local* evidence — it never claims live production
verification.
