# Production Engineering Standards

## Go

- Explicit errors and contextual wrapping.
- Strong types and small interfaces.
- Dependency injection for RPC, process, clock, and filesystem boundaries.
- Context-aware RPC calls and cancellation.
- Bounded concurrency, depth, breadth, node count, byte count, and memory.
- Structured logging.
- Deterministic tests and race detection.

## Security

- No private-key storage or secret logging.
- No signing credential in engine inputs.
- Explicit transaction authorization; rehearsal only by default.
- Safe defaults and strict input validation.
- Dependency pinning and secret scanning.
- Threat-model-driven negative tests.

## Frontend

- Typed API contracts.
- Accessible controls and semantic output.
- Explicit loading, error, empty, stale, sample, and live states.
- No fake production data.

## Evidence

All pass, fail, and review findings require a rule or invariant ID and supporting evidence. Unknown and unavailable information is never converted to pass.
