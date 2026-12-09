# ADR-007: Invariant Testing Model

## Context
Release safety requires application-specific predicates, not only structural state checks.

## Decision
Use declarative predicates plus custom typed predicates; every result includes evidence and coverage.

## Alternatives
Generic diff-only checks miss semantics. AI interpretation is nondeterministic and cannot provide reliable proof.

## Advantages
Deterministic, auditable, composable with migration checkpoints.

## Disadvantages
Initial predicate language may be limited.

## Risks
A passing selected invariant set can be misread as complete correctness.

## Evidence and References
The migration specification requires application-owned predicates and explicit coverage; the threat model documents the risk of treating a selected passing subset as complete correctness.

- [Migration specification](../MIGRATION_SPEC.md)
- [Threat model](../THREAT_MODEL.md)
- https://docs.gno.land/builders/query-state-api
