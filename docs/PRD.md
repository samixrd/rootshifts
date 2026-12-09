# Product Requirements Document

## Problem

Gno realms combine source code with persistent object graphs. Redeployment can change application behavior and leave state, storage, or migration behavior that generic explorers do not assess. ROOTSHIFT provides bounded evidence about deployment, state, and application-specific invariants.

## Target Users

- Gno smart contract developers
- Stateful realm maintainers
- Gno application teams
- Developers managing migrations and persistent objects

## User Stories

1. As a maintainer, I can capture a snapshot at a specific height and know whether traversal was complete.
2. As a maintainer, I can compare source and proposed package metadata before release.
3. As an application owner, I can define invariants and receive pass, fail, or review evidence.
4. As a CI operator, I can enforce deterministic preflight gates.
5. As a migration owner, I can rehearse a developer-defined adapter locally.
6. As an auditor, I can inspect evidence explaining every report result.

## Core Use Cases

- State inspection and bounded snapshot capture.
- Deployment preflight analysis.
- Migration rehearsal through gnodev.
- JSON and HTML release reports.
- GitHub Actions gating.
- Optional Gno attestation registry integration.

## MVP Scope

- Go CLI for snapshot, preflight, rehearsal, invariant, and report operations.
- Gno ABCI/RPC adapter.
- Amino and object traversal with explicit completeness.
- Deterministic rules and evidence.
- Developer-authored migration adapter interface.
- gnodev rehearsal.
- JSON and HTML reports.
- GitHub Action wrapper.
- Typed web console contract.
- Attestation registry implementation (deferred to Phase 6, after technical validation).

## Out of Scope

- Automatic arbitrary migration.
- Automatic production deployment.
- Key management or private-key storage.
- AI-generated risk conclusions.
- Generic chain analytics.
- Cryptographic proof claims for JSON snapshots without independent proof verification.
- Guarantees of semantic equivalence or off-chain correctness.

## Success Metrics

- Every snapshot exposes complete, partial, or failed status.
- Every finding includes rule/invariant ID and evidence.
- Unit and RPC mock suites do not depend on live network access.
- Injected migration loss is detected.
- CI blocks configured hard failures.
- No private key material enters engine inputs or reports.

## Real-World Value

ROOTSHIFT converts Gno-specific redeployment, object-graph, storage-deposit, and migration risks into repeatable release evidence.

## Adoption Risks

- RPC/export limits may prevent complete snapshots.
- Redeployment behavior is version/network-dependent, including issue #6248.
- Developers may resist explicit adapter and invariant authoring.
- Public nodes may disable code-execution queries or enforce limits.
- UI or attestation wording could be mistaken for correctness guarantees.
