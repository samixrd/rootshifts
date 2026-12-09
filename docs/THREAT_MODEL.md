# Threat Model

## Assets

- Snapshot completeness and evidence.
- Migration adapters and invariants.
- Release reports.
- Signing credentials and account authorization.
- CI gate decisions.
- Optional registry attestations.

## Trust Boundaries

1. Repository source/config/adapters are developer-controlled.
2. RPC nodes are untrusted.
3. Gno VM data and Amino responses are untrusted inputs.
4. gnodev and adapters execute locally.
5. Signing is outside the application engine.
6. Reports may be stored or displayed by untrusted systems.
7. Registry state is externally visible.

## Threats and Mitigations

### Malicious or Misleading RPC Responses

Validate chain ID and response height, inspect application errors, support independent verification where practical, preserve proof metadata, and mark stale or inconsistent results.

### Partial or Corrupt Snapshots

Use schema validation, response budgets, omission accounting, and sticky complete/partial/failed status. Never promote partial traversal to complete.

### Incorrect Object Traversal

Deduplicate visited IDs, preserve cycles as edges, resolve RefTypes, enforce depth/breadth/node/byte limits, and test unreachable, escaped, cyclic, and inaccessible objects.

### Malicious Migration Adapters

Require explicit selection and digest; isolate execution; enforce resource/network policies; do not let adapters claim pass status. Invariant evidence belongs to the engine.

### Unauthorized Signing

No signing API or private key input exists in core packages. Rehearsal does not broadcast to production. Any future production operation requires explicit external authorization.

### Private-Key Exposure

No mnemonic/key fields in config. Use external signer processes, redacted logs, restricted temp artifacts, and secret-scanning CI.

### Report Tampering

Use canonical JSON, content digests, provenance metadata, optional external signatures, and digest validation in CI.

### Replay and Misleading Attestations

Attestations include chain ID, height, package/source/adapter digests, timestamp or nonce, and verifier status. A record never claims proof of correctness or complete snapshot traversal.

### Denial of Service

Apply deadlines, response caps, node/edge/depth/byte budgets, bounded concurrency, cancellation, and memory limits.

### Incomplete Migration Verification

Report adapter coverage, omitted state, untested functions, limitations, and unknowns. Hard-stop for required invariants. Never claim semantic equivalence.
