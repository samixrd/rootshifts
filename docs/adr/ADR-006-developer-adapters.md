# ADR-006: Developer-Defined Migration Adapters

## Context
No arbitrary migration can be inferred safely from source and state differences.

## Decision
Require explicitly selected, pinned, developer-authored migration adapters.

## Alternatives
Automatic schema inference is ambiguous and unsafe. LLM-generated migrations are nondeterministic and violate the determinism principle.

## Advantages
Application ownership, auditability, replayability, and explicit evidence.

## Disadvantages
Requires maintainer effort and a stable adapter protocol.

## Risks
Adapters may be malicious or have bugs. Isolation and input/output validation are required.

## Evidence and References
Gno object/realm semantics and interrealm boundaries create application-specific migration constraints. The adapter is user-defined; ROOTSHIFT does not infer a transformation.

- https://docs.gno.land/resources/gno-interrealm-v2/
- [Migration specification](../MIGRATION_SPEC.md)
