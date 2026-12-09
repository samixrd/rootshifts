# CLI Reference

Global flags (per command): `--config` (default `rootshift.yaml`),
`--output` (default `.rootshift/<command>`), `--format text|json`,
`--quiet`, `--timeout <seconds>`, `--version`, `--help`.
Exit codes: `0` ALLOW/WARN · `1` error · `2` BLOCK · `3` INCOMPLETE.

## `rootshift init`

```bash
rootshift init [--realm gno.land/r/ns/pkg] [--chain-id dev] [--rpc URL]
               [--output rootshift.yaml] [--dir DIR] [--force] [--quiet]
```

Derives the realm from `--realm` or `gnomod.toml`'s `module` line, writes a
config validated by the config engine, refuses overwrite without `--force`,
never writes secrets. Exit `1` on refusal/validation failure.

## `rootshift inspect` (read-only)

```bash
rootshift inspect --config rootshift.yaml --output .rootshift/inspect
```

Status + bounded snapshot → `snapshot.json`, `metadata.json` (chain,
runtime, requested/response height, binding, proof flag, completeness,
evidence classes). Root-query failure preserves a FAILED snapshot, exit `1`.

## `rootshift check` (read-only evidence)

```bash
rootshift check --config rootshift.yaml --output .rootshift/check
```

Snapshot + analyzer + policy → canonical `report.json`/`report.md`/
`manifest.json` bundle (+ snapshot/observations/storage views,
`SHA256SUMS.txt`). Exit follows the decision.

## `rootshift rehearse` (local-disposable only)

```bash
rootshift rehearse --config rootshift.yaml --output .rootshift/rehearsal
```

Requires a `rehearsal:` section + pinned toolchain preflight (missing
`GNOROOT`/binaries = exit `1` with remedy, before any run). Writes Stage 3
evidence (before/after, invariants, timeline, storage). Exit follows the
rehearsal decision.

## `rootshift gate`

```bash
rootshift gate --config rootshift.yaml --output .rootshift/gate
```

Config → runtime preflight → live inspect (recorded phase) → rehearsal +
invariants + policy when configured (live phase best-effort then), else
inspect+check with live evidence mandatory → one decision, `gate.json`
ledger, canonical bundle. Critical invariant ⇒ `BLOCK` (2); missing
mandatory evidence ⇒ `INCOMPLETE` (3).

## `rootshift verify` (post-deployment, read-only)

```bash
rootshift verify --config rootshift.yaml --expected .rootshift/gate/report.json --output .rootshift/verify
```

Re-observes the live target and compares package/runtime/storage/prior
decision vs the expected report (blocking drift ⇒ `BLOCK`); snapshot-hash
differs alone are notes (hash binds volatile heights). Never upgrades
evidence beyond `RPC_OBSERVED`; never signs or broadcasts.
