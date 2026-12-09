# ROOTSHIFT Phase 2 Stage 1

## Implemented Packages

1. **`internal/config`** ([config.go](file:///d:/ROOTSHIFT/internal/config/config.go), [schema.go](file:///d:/ROOTSHIFT/internal/config/schema.go), [rootshift.schema.json](file:///d:/ROOTSHIFT/internal/config/rootshift.schema.json))
   - Versioned `rootshift.yaml` parsing (`schema_version: "1.0"`).
   - Embedded JSON Schema validation + semantic validation (network URLs, realm package paths, int64 heights, traversal bounds, duplicate invariant IDs, policy consistency, forbidden secret keys).
   - Deterministic defaults, `Validate()`, `CanonicalJSON()`, and `Hash()` (`sha256:<hex>`).
   - Policy schema also supports Stage 2 gating fields (`require_height_binding`, `require_proof_for_selected_checks`, `require_runtime_match`, `storage_budget_bytes`, `deposit_budget_ugnot`, `allow_explicit_redeploy_override`, `redeploy_override_justification`).

2. **`internal/chain`** ([client.go](file:///d:/ROOTSHIFT/internal/chain/client.go))
   - Mockable `ChainClient` interface (`Status`, `ABCIQuery`) and read-only `HTTPClient`.
   - Typed errors: `TransportError`, `HTTPStatusError`, `ProtocolError`, `ResponseTooLargeError`, `JSONRPCError`, `ApplicationError`.
   - Bounded retries on transient transport errors and HTTP 429/502/503/504.
   - Explicit preservation of `RequestedHeight`, `ResponseHeight`, `HeightBinding()`, `Proof`, `RawResponse`, and `EvidenceClass`.

3. **`internal/amino`** ([decode.go](file:///d:/ROOTSHIFT/internal/amino/decode.go), [types.go](file:///d:/ROOTSHIFT/internal/amino/types.go), [objectid.go](file:///d:/ROOTSHIFT/internal/amino/objectid.go), [refs.go](file:///d:/ROOTSHIFT/internal/amino/refs.go), [errors.go](file:///d:/ROOTSHIFT/internal/amino/errors.go))
   - Strict decoders for `vm/qpkg_json`, `vm/qobject_json`, `vm/qtype_json`, and standalone `TypedValue`.
   - Explicit `@type` discriminator dispatch, `ObjectID` parsing/validation, base64 validation (`N`, `ArrayValue.Data`), trailing JSON rejection, and bounded recursion (`DefaultMaxDepth = 64`).
   - `DecodeOptions.PreserveUnknownTypes` for explicit `UnsupportedType` accounting during snapshot traversal without silent omission.

4. **`internal/snapshot`** ([engine.go](file:///d:/ROOTSHIFT/internal/snapshot/engine.go), [types.go](file:///d:/ROOTSHIFT/internal/snapshot/types.go), [adapter.go](file:///d:/ROOTSHIFT/internal/snapshot/adapter.go))
   - `Snapshotter` interface and `Engine` implementing deterministic level-order traversal over `vm/qpkg_json`, `vm/qobject_json`, and `vm/qtype_json`.
   - Cycle detection, `ObjectID` deduplication, bounded concurrency, and enforcement of `MaxNodes`, `MaxEdges`, `MaxDepth`, `MaxBytes`, and `Timeout`.
   - Explicit `Omissions`, `Unresolved`, `UnsupportedTypes`, `QueryFailures`, `Completeness` (`COMPLETE` / `PARTIAL` / `FAILED`), `MarshalCanonicalJSON()`, and `CanonicalHash`.
   - Stage 1 `StateAdapter` contract for future optional developer-supplied exporters.

> Stage 3 update: `vm/qeval_json` developer state exports and the rehearsal engine are implemented in [Phase 2 Stage 3](PHASE_2_STAGE_3.md); the Stage 1 snapshot/config/chain primitives below are reused unchanged.

## Known Limitations

- `vm/qeval` and `vm/qstorage` are not part of the Stage 1 object-graph traversal.
- Built-in `.uverse.*` type IDs are recognized as universe types and not queried via `vm/qtype_json`.
- No CLI command, preflight rule evaluation, invariant checker, or migration execution is implemented in Stage 1.
- Live Onyx RPC VM queries return `ResponseHeight = 0` and `Proof = null`; snapshots are `RPC_OBSERVED`, not `APP_HASH_VERIFIED`.
