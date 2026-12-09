# ADR-002: CLI-First Versus Dashboard-First

## Context
Snapshot, migration rehearsal, and CI gating need automation and deterministic local execution.

## Decision
Build a CLI first. A web console is a later read-only presentation layer over typed report contracts.

## Alternatives
Dashboard-first would delay automation and require a backend before core evidence model exists.

## Advantages
CI-friendly, scriptable, testable, and useful to maintainers without hosting infrastructure.

## Disadvantages
No visual onboarding in MVP; report usability depends on JSON/HTML quality.

## Risks
HTML output may become a second interpretation if it diverges from the canonical JSON model.

## Evidence and References
The requested MVP includes a CLI and GitHub Actions integration before a supporting console.
