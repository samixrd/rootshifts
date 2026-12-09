# ADR-011: Gno Release Attestation Registry

## Context
Teams may want a public record of a run digest.

## Decision
Defer implementation until Gno registry feasibility and replay/threat requirements are validated. If implemented, store digests and provenance, not correctness guarantees.

## Alternatives
External registry is simpler but weaker Gno-native integration. On-chain snapshot storage is costly and privacy-risky.

## Advantages
Portable verification and optional Gno-native publication.

## Disadvantages
Transaction costs, replay, chain availability, and on-chain privacy.

## Risks
A registry entry could be mistaken for proof.

## Evidence and References
The Gno package/realm model supports on-chain application code, but does not make an application-level release digest a proof of state or correctness. Registry feasibility is explicitly deferred to Phase 6.

- https://docs.gno.land/resources/gno-interrealm-v2/
- https://docs.gno.land/resources/gnoland-networks/
- [Threat model](../THREAT_MODEL.md)
