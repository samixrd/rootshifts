# ADR-009: JSON and HTML Report Design

## Context
CI needs machine-readable evidence and maintainers need readable reports.

## Decision
Generate both formats from one canonical report model.

## Alternatives
Independent formats would drift. HTML-only output is inaccessible to automation.

## Advantages
Stable schema, one source of truth, accessible HTML.

## Disadvantages
Schema evolution and HTML rendering need tests.

## Risks
Canonical digests differ if serializer order or floating values are unstable.

## Evidence and References
The product requirements define both CI-readable JSON and human-readable HTML, while the architecture requires one canonical evidence model.

- [PRD](../PRD.md)
- [Architecture](../ARCHITECTURE.md)
- https://www.rfc-editor.org/rfc/rfc8259
