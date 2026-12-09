# Invariants Reference

Every invariant evaluates independent before/after captures deterministically
(exact `big.Int` arithmetic; floats rejected, never coerced). Statuses:
`PASS` · `FAIL` · `UNVERIFIED` (missing evidence — never a passing zero) ·
`NOT_APPLICABLE`. Each result carries id, kind, severity, source/target
observations, expected/actual, evidence refs, limitations, explanation,
remediation. A failed `block` invariant always blocks.

Selectors: `$.a.b`, `$.a[*].b`, `$.a[2]` over number-preserving JSON.

| Kind | Inputs | Pass condition | Example |
|---|---|---|---|
| `equality` | `source_path` xor `expected`, `target_path` | target canonically equals source/expected | `$.treasury` → `$.reserve` |
| `conservation` | `source_path`, `target_path` | exact sums equal | `$.accounts[*].balance` Σ=425000 → `$.participants[*].balance` |
| `count` | `source_path`/`expected`, `target_path` | lengths equal | `$.pending` (4) → `$.withdrawals` (4) |
| `unique_key` | `target_path`, `key_field` | keys non-empty, unique | participants `id` |
| `reference_integrity` | `target_path`, `key_field`, `ref_target_path`, `entity_key_field` | every referencing key resolves | withdrawals.`account` ⊆ participants.`id` |
| `ordered_sequence` | `source_path`, `target_path`, `key_field` | same keys, same order | pending ids `w-001,w-002,…` preserved |
| `numeric_bounds` | `target_path`, `min`/`max` | all values in inclusive bounds | balances ≥ 0 |
| `storage_delta` | `max_storage_delta_bytes`, `max_deposit_delta_ugnot`, `expect_refund` | independent qstorage deltas within budget; missing ⇒ UNVERIFIED | +657B/+65700ugnot ≤ budget |
| `snapshot_comparison` | `source_path`, `target_path` | exported subtrees canonically equal | `$.accounts` ≡ `$.participants` |

Failure example (real output shape):

```json
{
  "id": "pending-count", "kind": "count", "status": "FAIL", "severity": "block",
  "expected": "4", "actual": "3",
  "explanation": "count mismatch: expected 4, got 3",
  "remediation": "Check migration loop for dropped or duplicated records."
}
```

Storage notes: deltas are overflow-checked `target − source` from
independent observations, classified positive/zero/negative/unavailable.
Refunds are judged on deposit observations, never inferred from bytes.
