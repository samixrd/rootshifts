# ADR-001: Go as the Core Language

## Context
ROOTSHIFT is a Go/Gno ecosystem tool and needs deterministic CLI, RPC, Amino, snapshot, and analysis logic.

## Decision
Use Go for the core CLI, adapters, snapshot engine, migration orchestration, and report model.

## Alternatives
- TypeScript/Node CLI: weaker alignment with Gno Go tooling.
- Rust: stronger safety but higher ecosystem mismatch and slower initial implementation.
- Python: fast prototyping but weaker distribution, typing, and race/integration tooling.

## Advantages
Gno ecosystem alignment, strong tooling, first-party Gno client candidates, single-binary distribution, interfaces, and race testing.

## Disadvantages
Generics/reflection and dependency graphs require care. Amino compatibility still depends on Gno tooling.

## Risks
An upstream Go SDK shape may change or use APIs unsupported on current network versions.

## Evidence and References
Official Gno docs identify `gnoclient` for Go and gnodev/gnokey toolchain integration; Gno source is Go. References: https://docs.gno.land/builders/query-state-api and https://github.com/gnolang/gno.
