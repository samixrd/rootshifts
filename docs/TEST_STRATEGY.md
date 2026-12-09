# Test Strategy

## Principles

Tests are deterministic, fixture-backed, adversarial, and independent of live network availability. Live tests are opt-in and report real endpoint behavior.

## Go Unit Tests

- Typed error and wrapping behavior.
- Height, URL, package path, adapter, and report schema validation.
- Context cancellation and deadlines.
- Canonical report serialization and stable digests.
- Race detection and bounded concurrency.

## Amino Fixtures

Maintain base64/numeric fixtures for primitives, structs, slices, maps, pointers, RefValues, RefTypes, and declared types. Include malformed, truncated, unknown discriminator, integer overflow, and duplicate ID fixtures.

## State Traversal Tests

Cover complete graphs, cycles, shared references, lazy values, inaccessible values, export depth/size limits, unreachable objects, unknown object IDs, and depth/breadth/byte budgets.

An omission must produce `partial` or `failed`, never `complete`.

## RPC Mock Tests

Mock HTTP status, JSON-RPC errors, application errors, missing data, stale heights, proof metadata, 403/404/500, rate limits, partial batches, malformed Amino, and size-limited responses.

## gnodev Integration Tests

Opt-in tests verify package startup, transaction replay, genesis import/export, hot reload, and source/target version compatibility. No test uses production keys or claims network deployment.

## Migration and Invariant Tests

Use fixtures that include successful migration, state loss, wrong field mapping, count mismatch, reference corruption, adapter timeout, adapter nonzero exit, and omitted source state.

## Onyx Network Tests

Phase 1/2 tests may query public Onyx status and read-only endpoints. Capture actual response values and limits. Do not broadcast. Do not claim redeployment behavior without an explicitly executed test.

## Negative and Adversarial Tests

- Very deep/wide graphs.
- Cyclic references.
- Base64 invalid data.
- Unknown Amino type.
- Numeric overflow.
- Conflicting response heights.
- Malicious package names.
- Adapter path traversal.
- Secret-like strings in logs and reports.
- Replay-equivalent attestations.
- Repository symlinks or oversized fixtures.

## Regression Tests

Fixture failures block merges. Snapshot and report golden files change only through an intentional schema review. Gno compatibility fixtures pin a tested Gno commit until live compatibility is reverified.

## CI Quality Gates

- `go test -race ./...` and `go vet ./...` once at least one Go package exists; no-package exit codes are not test success.
- format check.
- fixture integrity check.
- documentation/link check.
- secret and private-key pattern scan.
- bounded coverage reporting; coverage is an indicator, not a substitute for behavioral gates.
