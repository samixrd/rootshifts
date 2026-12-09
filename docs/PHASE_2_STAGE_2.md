# ROOTSHIFT Phase 2 Stage 2

> Stage 3 update: the analyzer/report engines below are reused by the rehearsal engine in [Phase 2 Stage 3](PHASE_2_STAGE_3.md) (invariant findings merge into the same canonical report/policy model).

## Implemented Packages

1. **`internal/analyzer`** ([analyzer.go](file:///d:/ROOTSHIFT/internal/analyzer/analyzer.go), [rules.go](file:///d:/ROOTSHIFT/internal/analyzer/rules.go), [policy.go](file:///d:/ROOTSHIFT/internal/analyzer/policy.go), [qstorage.go](file:///d:/ROOTSHIFT/internal/analyzer/qstorage.go), [types.go](file:///d:/ROOTSHIFT/internal/analyzer/types.go))
   - Pure, deterministic preflight rule engine consuming `config.Config`, `snapshot.Snapshot`, and explicitly collected `Observations`.
   - Read-only `vm/qstorage` baseline observer (`ObserveStorage`, `ParseQStoragePayload`).
   - Deterministic release policy evaluator (`EvaluatePolicy`).

2. **`internal/report`** ([report.go](file:///d:/ROOTSHIFT/internal/report/report.go), [markdown.go](file:///d:/ROOTSHIFT/internal/report/markdown.go), [manifest.go](file:///d:/ROOTSHIFT/internal/report/manifest.go), [types.go](file:///d:/ROOTSHIFT/internal/report/types.go))
   - Canonical JSON evidence report (`Build`, `Validate`, `MarshalCanonicalJSON`, `ComputeCanonicalHash`).
   - Human-readable Markdown renderer (`RenderMarkdown`).
   - Artifact SHA-256 manifest builder (`BuildManifest`, `WriteBundle`) with no self-referential checksums.

## Implemented Preflight Rules

| Rule ID | Version | Title | Behavior Summary |
|---|---|---|---|
| `RS-CONFIG-001` | `1.0` | Configuration and Policy Consistency | Validates `Config.Validate()` and warns on permissive policy overrides. |
| `RS-SNAPSHOT-001` | `1.0` | Snapshot Coverage | Evaluates `COMPLETE` (within declared scope), `PARTIAL` (`FAIL` or `UNVERIFIED` per policy), and `FAILED` (`CRITICAL` `FAIL`). |
| `RS-HEIGHT-001` | `1.0` | Height Binding | Distinguishes `matched`, `response_height_zero` (`UNVERIFIED`), `mismatch`, and `latest` (`RPC_OBSERVED`). |
| `RS-PROOF-001` | `1.0` | Proof Availability and Verification | Keeps absent or unverified proofs `UNVERIFIED`; promotes to `APP_HASH_VERIFIED` only when an independent `ProofVerifier` succeeds. |
| `RS-RUNTIME-001` | `1.0` | Runtime Compatibility | Compares `network.gno_version` against observed Gno `build_version` (never TM2 `node_info.version`). |
| `RS-REDEPLOY-001` | `1.0` | Existing-Path Redeployment Risk | Bounds Phase 1 private-realm `same_path_redeploy` risk to confirmed conditions; reports `UNVERIFIED` when privacy/path-existence is missing. |
| `RS-STORAGE-001` | `1.0` | Storage and Deposit Baseline | Parses `vm/qstorage` (`storage: <int64>, deposit: <int64>[ugnot]`), compares against configured budgets, and marks height-unbound observations `UNVERIFIED`. |

## Status, Severity, and Policy Contract

- **Severity:** `INFO`, `WARN`, `ERROR`, `CRITICAL`.
- **Evaluation Status:** `PASS`, `FAIL`, `UNVERIFIED`, `NOT_APPLICABLE`.
- **Policy Decision:** `ALLOW`, `WARN`, `BLOCK`, `INCOMPLETE`.
  - `BLOCK`: One or more rules returned `FAIL` matching `fail_on_severity` (or any `CRITICAL` `FAIL` without a justified `RS-REDEPLOY-001` override).
  - `INCOMPLETE`: No blocking failure occurred, but required evidence (`require_height_binding`, `require_runtime_match`, `require_proof_for_selected_checks`, or `require_complete`) is `UNVERIFIED`.
  - `WARN`: No `BLOCK` or `INCOMPLETE` condition, but one or more `WARN`/`UNVERIFIED` findings or active overrides exist.
  - `ALLOW`: All applicable rules `PASS` with no warnings or unverified findings.

### Outcome Examples
- **`ALLOW`**: `new_path_migrate`, `COMPLETE` snapshot, `matched` height, `ProofVerifier` verified, `gno_version` matches `build_version`, `qstorage` within budget and height-matched.
- **`WARN`**: Latest-state query (`height: 0`) without `require_height_binding`, or `same_path_redeploy` with `allow_explicit_redeploy_override: true` and recorded `redeploy_override_justification` (original `FAIL` finding preserved).
- **`BLOCK`**: `FAILED` snapshot, `storage_bytes > storage_budget_bytes`, invalid Merkle proof, or confirmed private-realm `same_path_redeploy` without override.
- **`INCOMPLETE`**: `require_height_binding: true` when RPC returns `Height: 0`, or `require_proof_for_selected_checks` when VM routes return `Proof: null`.

## `vm/qstorage` Observation Limits & Report Determinism

- `vm/qstorage` measures the **current observed baseline** only. It does **not** predict Stage 3 migration storage delta and does **not** establish historical storage state.
- `Report.ComputeCanonicalHash()` hashes `MarshalCanonicalJSON()`, which excludes `GeneratedAtUTC` and `CanonicalHash` itself, ensuring identical inputs produce byte-identical canonical JSON and SHA-256 digests.
- `BuildManifest` hashes explicit artifacts (`report.json`, `report.md`, optional `snapshot.json`) without self-referential manifest hashing.

## Known Limitations

- Stage 3 invariant evaluation (`internal/invariants`), rehearsal orchestration (`internal/rehearsal`), migration execution (`internal/migration`), and the user-facing CLI (`cmd/rootshift`) are not implemented in Stage 2.
- VM module queries on Gno `v1.8.0-rc.1` return `Height: 0` and `Proof: null`; unless an external `ProofVerifier` is supplied, `RS-PROOF-001` remains `UNVERIFIED`.
