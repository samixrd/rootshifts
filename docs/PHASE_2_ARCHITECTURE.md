# ROOTSHIFT Phase 2 Architecture

## Scope and Target Baseline

Phase 2 builds ROOTSHIFT's production Go core on top of the verified Phase 1 findings for Gno `v1.8.0-rc.1` (commit `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`).

Phase 2 is structured in stages:
- **Stage 1 (Implemented):** Configuration engine (`internal/config`), read-only ABCI/RPC client (`internal/chain`), strict Amino JSON decoder (`internal/amino`), and bounded snapshot engine (`internal/snapshot`).
- **Stage 2 (Implemented):** Deterministic preflight risk analyzer & `vm/qstorage` baseline observer (`internal/analyzer`), and canonical JSON/Markdown evidence report & manifest engine (`internal/report`).
- **Stage 3 (Implemented):** Generalized invariant engine (`internal/invariants`: equality, conservation, count, unique-key, reference integrity, ordered sequence, numeric bounds, storage delta, snapshot comparison; exact `big.Int` arithmetic) and controlled local rehearsal orchestration (`internal/rehearsal`: isolated loopback-only `gnodev staging` / throwaway-`gnokey` backends, Gno-native migration entrypoints, independent before/after graph + app-state + qstorage capture, canonical Stage 2 report integration). See [Phase 2 Stage 3](PHASE_2_STAGE_3.md).
- **Stage 4 (Implemented):** Production CLI (`cmd/rootshift`: `init`, `inspect`, `check`, `rehearse`, `gate`, `verify`) over the existing engines; composite GitHub Action (`action/`) with checksum-verified installs; GoReleaser packaging + tag-triggered release workflow. See [Phase 2 Stage 4](PHASE_2_STAGE_4.md).

## Core Architectural Corrections

### 1. Snapshot Coverage Semantics

ROOTSHIFT inspects RPC-visible realm state via:
1. `vm/qpkg_json` for package root bindings.
2. `vm/qobject_json` for persisted object references (`ObjectID`).
3. `vm/qtype_json` for type definitions (`TypeID`).
4. Bounded breadth-first traversal of discovered `RefValue` and `RefType` references.

Traversal completeness is classified strictly:
- **`COMPLETE`**: Every discovered package root and supported reference was traversed within the declared scope and budgets (`MaxNodes`, `MaxEdges`, `MaxDepth`, `MaxBytes`, `Timeout`), with zero omissions, unresolved references, unsupported types, or query failures. **`COMPLETE` does not claim cryptographic completeness of arbitrary realm state or enumerate unreachable objects.**
- **`PARTIAL`**: Root discovery succeeded, but traversal hit a budget limit, timed out, encountered an unsupported `@type` discriminator, or failed to resolve one or more child objects/types. `PARTIAL` is never promoted to `COMPLETE`.
- **`FAILED`**: Node `/status` or root `vm/qpkg_json` discovery/decoding failed.

### 2. Height Binding and Proof Semantics

Gno VM queries (`vm/qpkg_json`, `vm/qobject_json`, `vm/qtype_json`) on the pinned baseline return `ResponseQuery.Height = 0` and `Proof = null` even when a non-zero `height` is requested. `internal/chain` and `internal/snapshot` preserve:
- `RequestedHeight` vs. `ResponseHeight` (`HasResponseHeight`, `HeightBinding`: `latest`, `matched`, `response_height_zero`, `mismatch`).
- `ProofAvailable` (`HasProof()`).
- `EvidenceClass` (`RPC_OBSERVED` vs. `UNVERIFIED`, never falsely promoted to `APP_HASH_VERIFIED`).

### 3. Optional Developer-Defined State Adapters

`internal/snapshot/adapter.go` defines the `StateAdapter` interface for future application-level state export adapters. Generic RPC inspection does not depend on `StateAdapter`, and Stage 1 does not assume realms expose custom snapshot functions or perform automatic VM-state restoration.

### 4. Security Boundaries

- **Read-Only Chain Boundary:** `internal/chain` has no signing, mnemonic/key management, transaction construction, or broadcast methods.
- **Configuration Secret Guard:** `internal/config` rejects secret/key material (`mnemonic`, `private_key`, `priv_key`, `seed_phrase`, `secret_key`) in configuration parameters.
- **No Arbitrary Subprocess Execution:** Stage 1 does not execute `migrate_cmd` or `custom_cmd` subprocesses. Arbitrary executable adapters remain deferred until a defensible OS/container sandbox and explicit opt-in model exist.
- **Bounded Resources:** HTTP response sizes (`DefaultMaxResponseBytes = 16 MiB`), request timeouts, Amino recursion depth (`DefaultMaxDepth = 64`), and snapshot traversal budgets are strictly enforced.
