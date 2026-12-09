# ADR-003: Gno RPC Client Abstraction

## Context
Gno exposes JSON-RPC and ABCI application paths; responses include nested application errors and transport metadata.

## Decision
Use a small `ChainClient` interface with explicit Status and ABCIQuery operations. Transport implementation is injected.

Preserve the caller's requested height separately from the raw response height. `vm/` module responses may report `Height: "0"` even for a nonzero requested height; the adapter must not infer the effective state height from that field. Check `ResponseBase.Error`, not only HTTP or JSON-RPC status. The tested module paths return no proof even when `prove=true`; proof support must be represented per path rather than promised by the generic interface.

## Alternatives
Calling endpoints directly throughout the engine would duplicate error and height handling. Replacing Gno with a generic chain SDK could hide Gno-specific semantics.

## Advantages
Testability, typed errors, endpoint isolation, and bounded mocks.

## Disadvantages
One interface cannot represent every future Gno endpoint without review.

## Risks
Network additions or response shape changes require source compatibility checks.

## Evidence and References
https://docs.gno.land/resources/rpc-endpoints and https://docs.gno.land/builders/query-state-api.
