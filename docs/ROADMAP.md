# Roadmap

## Phase 0 - Architecture and Engineering Foundation

**Deliverables:** PRD, architecture, threat model, migration spec, ADRs, test strategy, repository structure, interface drafts.

**Dependencies:** None.

**Acceptance:** No implementation engine exists; all major decisions have ADRs; known Gno limitations are recorded; Phase 1 acceptance is measurable.

**Testing:** Documentation/link checks, JSON Schema and YAML example validation, `go list -m`, and `go mod verify`. This phase intentionally has no Go packages, so `go test ./...` and `go vet ./...` are expected to exit nonzero with “no packages”; activate those gates after the first package is added.

**Exit:** Architecture reviewed; no unresolved conflicting decisions.

## Phase 1 - Onyx Technical Validation

**Deliverables:** RPC interface spike behind interfaces, read-only qpkg/qobject/qtype/qstorage probes, Amino fixture harness, toolchain setup, live endpoint behavior matrix.

**Dependencies:** Phase 0; installed Gno tooling; public network access.

**Acceptance:**
- Read-only status and historical-height requests execute and return recorded real metadata.
- A state query at a known changed value is compared at two heights, with requested height and raw response height recorded separately.
- qpkg/qobject/qtype payloads are decoded for at least one live Onyx realm.
- qstorage support is confirmed or recorded unsupported.
- Export-limit and proof behavior are tested.
- Redeployment behavior is tested only with a funded throwaway account and explicit approval.

**Testing:** RPC mock suite, live opt-in suite, Amino fixtures.

**Exit:** Unsupported interfaces and assumptions are closed or added to blocker list.

## Phase 2 - Snapshot Engine

**Deliverables:** bounded traversal, snapshot schema, source metadata, completeness, storage observations.

**Dependencies:** Phase 1.

**Acceptance:** complete/partial/failed test matrix passes; cycle/shared-reference behavior is correct; snapshots are reproducible; no partial snapshot reports complete.

**Testing:** unit fixtures, adversarial traversal, RPC mocks.

**Exit:** snapshot engine independently validates against fixture corpus.

## Phase 3 - Preflight Analysis Engine

**Deliverables:** deterministic rule engine and evidence model.

**Dependencies:** Phase 2.

**Acceptance:** known redeployment/storage risks produce findings; all findings explain evidence and limitations; rule ordering/determinism is stable.

**Testing:** unit and snapshot fixture suites.

**Exit:** rule catalog reviewed and gated by explicit severities.

## Phase 4 - Migration and Invariant Engine

**Deliverables:** adapter manifest, batches, invariant runner, local rehearsal.

**Dependencies:** Phase 2; confirmed gnodev tooling.

**Acceptance:** known migration loss fixture fails; successful fixture passes; adapter timeout/failure is safe; invariant coverage is explicit.

**Testing:** gnodev integration, migration fixtures, adversarial adapters.

**Exit:** no automatic migration or semantic inference exists.

## Phase 5 - CLI and GitHub Actions

**Deliverables:** CLI commands, JSON/HTML reports, action wrapper.

**Dependencies:** Phases 2-4.

**Acceptance:** CLI exit codes enforce configured gates; reports include evidence; action has no production deploy/signing behavior.

**Testing:** command snapshots, report accessibility checks, action integration fixtures.

**Exit:** CI can reliably block and report results.

## Phase 6 - Gno Attestation Registry

**Deliverables:** minimal Gno package, attestation ABI, registry adapter.

**Dependencies:** live Gno compatibility and registry threat review.

**Acceptance:** anti-replay fields, digest verification, and read/write tests pass; no correctness proof claim.

**Testing:** gnodev and opt-in testnet integration.

**Exit:** registry behavior and replay mitigations verified.

## Phase 7 - Web Console

**Deliverables:** typed API contract, report/snapshot viewer.

**Dependencies:** report model and CLI.

**Acceptance:** loading/error/empty states; accessible UI; sample/live labels; typed responses.

**Testing:** component and contract tests.

**Exit:** no fake production data or silent API failures.

## Phase 8 - Security and Production Hardening

**Deliverables:** isolation, secret scanning, dependency pinning, resource caps, release process.

**Dependencies:** all prior phases.

**Acceptance:** threat-model review passes; race and adversarial suites pass; signing remains external; production checklist passes.

**Testing:** full integration suite, security review, soak tests.

**Exit:** operational owner accepts residual risks.
