# Migration Specification

## Scope

This defines developer-controlled migration rehearsal. It does not define automatic migration.

## Pipeline

```text
CAPTURED -> PREPARED -> REHEARSED -> INVARIANTS_CHECKED -> REPORT_READY
           \-> FAILED
           \-> BLOCKED
```

## Source Capture

1. Resolve package path, network, chain ID, and requested height.
2. Capture package variables with `vm/qpkg_json`.
3. Traverse referenced objects/types within budgets.
4. Capture storage only after live interface compatibility is verified.
5. Record source digest and every omission.

Capture status is `complete`, `partial`, or `failed`. Partial capture cannot become complete.

Traversal completeness and point-in-time height verification are separate dimensions. The `vm/` ABCI module routes tested on Onyx returned response `Height: "0"` despite a nonzero requested height. Until a historical read has been verified against known state changes, the capture must mark its height binding `unverified`; it must not claim an exact historical snapshot.

## Target Preparation

The target is an immutable source directory or digest. Validate `gnomod.toml`, package path, Gno version, dependencies, and replace directives. No target operation broadcasts.

## Snapshot Format

The following is a schema illustration, not captured network data:

```json
{
  "schema_version": "1.0",
  "network": "<network-name>",
  "chain_id": "<chain-id>",
  "requested_height": "<requested-height>",
  "response_height": "<raw-response-height-or-null>",
  "height_binding": "unverified",
  "captured_at": "<RFC3339 timestamp>",
  "package_paths": ["<realm-package-path>"],
  "source": {"kind": "rpc", "endpoint": "<endpoint-label>", "digest": "sha256:<hex-digest>"},
  "objects": [],
  "types": [],
  "traversal": {"status": "<complete|partial|failed>", "visited": 0, "omissions": []},
  "storage": {"status": "<verified|not_verified|failed>", "observations": []},
  "limitations": []
}
```

Preserve Amino discriminators. Never infer omitted fields.

## Application-Defined Adapters

An adapter is a pinned executable subprocess that transforms rehearsal state. The MVP does not support in-process adapters. It has stable ID, version, source/target packages, parameter schema, and SHA-256 identity. The runner must isolate the subprocess, apply CPU/memory/time limits, redact output, and deny network access by default.

Adapter output may contain typed state operations and evidence. It cannot report an invariant pass or snapshot completeness.

## Batch Migration

Steps are ordered: seed, deploy target, adapter, invariant checkpoint, or stop. A step runs only if required predecessors pass or explicit review permits it.

## Invariants

Each invariant has stable ID, source/target mapping, predicate implementation or expression, severity, evidence extraction, timeout, and limitations.

Supported MVP predicate classes are equality, conservation, count, key uniqueness, reference integrity, and custom typed predicate.

## Source/Target Comparison

The engine may compare explicitly mapped fields, adapter-produced values, invariant predicates, package metadata, and confirmed storage observations. It cannot infer arbitrary semantic field renames or equivalence.

## Failure Handling

- Stop on adapter failure.
- Mark invariant failure and collect explicitly independent evidence.
- Block omitted required state.
- Mark timeout/resource exhaustion blocked or failed by policy.
- Require explicit target ambiguity resolution.

## Recovery and Rollback

gnodev state is throwaway. Rehearsal can replay pinned checkpoints. ROOTSHIFT cannot roll back production. Storage and redeployment side effects require application-defined recovery.

## Verification Report

Include run metadata, source capture status, target digest, adapter identity, checkpoints, invariants, omissions, resource usage, and gate status. Exclude secrets.

## Determination Boundary

ROOTSHIFT can determine whether traversal completed, selected predicates passed, and a local pinned rehearsal ran.

It cannot determine arbitrary application semantics, unobserved state, off-chain behavior, historical node correctness without independent verification, or production success.
