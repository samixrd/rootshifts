# ADR-005: Object Graph Traversal

## Context
Gno state uses object IDs and lazy references. Traversal is bounded and may encounter cycles or export limits.

## Decision
Implement deduplicating breadth/depth traversal with node/edge/byte/depth budgets and explicit omission accounting.

`complete` means the queried root graph was traversed within the stated scope; it does not prove that the selected historical height is correct or enumerate unreachable objects. Track height binding independently. The tested Onyx module routes returned no proof metadata.

## Alternatives
Naive recursive DFS risks cycles and stack/memory exhaustion. qeval-only traversal cannot discover all persisted references. Blindly treating reached-object sets as complete is unsafe.

## Advantages
Bounded, testable, and cycle-aware.

## Disadvantages
Some graphs remain partial by design.

## Risks
qobject/export semantics, unreachable objects, and cross-realm references need live validation.

## Evidence and References
https://docs.gno.land/builders/query-state-api and source export guards in Gno.
