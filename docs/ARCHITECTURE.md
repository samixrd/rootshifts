# Architecture

## High-Level Architecture

```mermaid
flowchart LR
  User[Developer or CI] --> CLI[Go CLI]
  CLI --> Config[Config and Policy]
  CLI --> Chain[RPC Adapter]
  Chain --> RPC[Gno ABCI and JSON-RPC]
  Chain --> Amino[Amino Decoder]
  CLI --> Snapshot[Snapshot Engine]
  CLI --> Analyzer[Preflight Analyzer]
  CLI --> Migration[Migration Engine]
  Migration --> Rehearsal[gnodev Rehearsal]
  Snapshot --> Store[Local Snapshot Store]
  Analyzer --> Report[Report Generator]
  Migration --> Report
  Report --> JSON[JSON Report]
  Report --> HTML[HTML Report]
  Report --> WebAPI[Typed Web API Contract]
  WebAPI --> Console[Supporting Web Console]
  CLI --> Registry[Attestation Adapter]
  Registry --> Gno[Optional Gno Registry]
```

## Trust Boundaries

RPC responses are untrusted. Local source, adapters, and configuration are application-controlled. gnodev and adapters execute locally; signing credentials remain outside the engine. Reports are evidence bundles, not certificates.

## Component Responsibilities

| Component | Responsibility |
|---|---|
| `internal/config` | Configuration, policy, deterministic defaults |
| `internal/chain` | RPC transport and ABCI query encoding |
| `internal/amino` | Amino decoding and type-safe value/ID handling |
| `internal/snapshot` | Traversal, budgets, completeness, normalized snapshots |
| `internal/analyzer` | Deterministic release-risk rules |
| `internal/migration` | Adapter contracts, batches, comparisons |
| `internal/rehearsal` | gnodev lifecycle and replay |
| `internal/invariants` | Predicate registration and evidence |
| `internal/report` | Canonical report, JSON and HTML |

## Go Module Boundaries

- `cmd/rootshift`: command parsing and exit policy.
- `internal/*`: implementation logic.
- `validation/rpc`: Phase 1 `ChainClient` HTTP spike and deterministic RPC mock tests.
- `validation/amino`: fixture tests against captured live Gno payloads; not a production decoder.
- `gno/p` and `gno/r`: future Gno contracts only.
- `web`: typed API consumer/UI.
- `action`: GitHub Action wrapper metadata.

The Phase 1 code under `validation/` is an experiment and test harness. It is
not wired into a product CLI, snapshot engine, or general migration engine.

## Gno Integration

Confirmed or documented:

- ABCI `abci_query` with path, data, height, and prove.
- `vm/qpkg_json`, `vm/qobject_json`, `vm/qtype_json`, and `vm/qeval_json`.
- Amino JSON discriminators, base64 bytes, and quoted 64-bit integers.
- `vm/qstorage` returns realm storage/deposit observations; this is not a bank-balance query.
- `gnodev` genesis loading, transaction replay, hot reload, and state export controls.

The read-only Onyx audit verified qpkg, qobject, qtype, and qstorage requests. The module query response had `ResponseBase.Error` absent, `Height: "0"`, and `Proof: null`, including when `prove=true` and a nonzero height was requested. Preserve both the requested height and raw response height; never treat module response height zero as confirmation that the requested historical state was selected. Exact historical state selection still requires a Phase 1 test against known state changes at known heights.

The strict Phase 1 historical realm probe did not pass: at the transaction's
H-1 height, the selected Brinewar value already contained its H-created state.
The pinned node source mounts VM realm state on the unversioned `dbadapter`
base store, whose `LoadVersion` is a no-op. The account-level historical
transition is not evidence of realm-level history. See the
[completion matrix](PHASE_1_COMPLETION_MATRIX.md) and
[completion report](PHASE_1_COMPLETION_REPORT.md).

The `.store/` ABCI query family can return proof operations; the tested `vm/` module paths did not. A JSON/Amino snapshot is not a cryptographic proof. GNOT account balance and a realm's locked storage deposit are distinct quantities and must not be conflated.

Private package re-upload is documented as not releasing the old storage deposit. Gno issue #6248 describes a private-redeployment state/deposit defect. ROOTSHIFT must treat this as a version/network-specific risk; no redeployment transaction was run during this audit.

## RPC Adapter Design

```go
type ChainClient interface {
    Status(ctx context.Context) (Status, error)
    ABCIQuery(ctx context.Context, request ABCIRequest) (ABCIResponse, error)
}
```

The adapter validates inputs, inspects `ResponseBase.Error`, handles HTTP 200 query failures, preserves height/proof metadata, applies deadlines and response limits, and returns typed transport, RPC, application, export-limit, and decoding errors.

## Snapshot Data Flow

1. Resolve network and height.
2. Query package variables.
3. Decode RefValues.
4. Enqueue object/type references.
5. Traverse within depth, breadth, node, byte, and concurrency budgets.
6. Record cycles and omissions.
7. Set complete, partial, or failed.

## CLI Architecture

Planned commands: `snapshot`, `preflight`, `rehearsal`, `invariant`, `report`, and `attest`. Command packages should only own arguments, output, and exit codes.

## Migration Execution

Source capture is read-only. Target code is prepared locally. gnodev is a throwaway rehearsal target. The rehearsal runner must use a throwaway chain, loopback-bound RPC, no production key, and no unsafe API; the supported startup mode/flags must be confirmed against the pinned gnodev release. Migration adapters are explicitly selected and run as isolated subprocesses with resource limits and a deny-by-default network policy. In-process adapters are not MVP-supported. The engine does not broadcast production transactions.

## Report Generation

Every finding includes rule/invariant ID, status, evidence, affected package/object/height, severity, gate behavior, and limitations.

## Web Console

The web console consumes typed report/snapshot contracts. Sample and live data must be explicitly labeled.

## Registry

The optional registry stores attestation metadata/digests, not proof of snapshot completeness or correctness.

## Error Handling and Observability

Use typed errors, contextual wrapping, structured logs, context cancellation, bounded concurrency and memory, and secret-safe redaction. Metrics cover RPC latency, response size, omissions, and rehearsal duration.
