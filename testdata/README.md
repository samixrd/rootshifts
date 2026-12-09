# Test Data

Test fixtures in this directory are specifications or placeholders, not fabricated live chain data.

Required Phase 1/2 fixture families:

- Amino primitive and container values.
- Malformed/truncated Amino payloads.
- qpkg, qobject, and qtype JSON samples.
- Complete, cyclic, shared, and incomplete object graphs.
- RPC success/error/rate-limit/size-limit responses.
- Migration pass, state-loss, invariant-failure, timeout, and adapter-failure cases.
- Report and snapshot golden schemas.

Live Onyx fixtures must include the exact queried height, endpoint, response digest, and capture date. They must not be represented as unit fixtures.
