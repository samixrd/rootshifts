# ADR-004: State Snapshot Format

## Context
A snapshot must preserve evidence and distinguish complete, partial, and failed traversal.

## Decision
Use normalized, versioned JSON containing source/network/height metadata, Amino-preserving objects/types, traversal omissions, storage observations, and limitations. Specify deterministic serialization before content digests are used; a digest is not a proof of state correctness or completeness.

## Alternatives
Raw RPC dumps lose normalization and completeness semantics. Cryptographic Merkle/PoI snapshot format is unsupported and therefore rejected for MVP.

## Advantages
Stable machine consumption, evidence-rich reports, and no false proof claim.

## Disadvantages
JSON may be large and is not a cryptographic proof.

## Risks
Amino/schema evolution can invalidate old snapshots; normalize with strict versioning.

## Evidence and References
Official docs define structured Amino state APIs, while the RPC docs distinguish proof-capable store paths from module paths. Neither establishes a cryptographic proof for a ROOTSHIFT JSON snapshot.

- https://docs.gno.land/builders/query-state-api
- https://docs.gno.land/resources/rpc-endpoints
