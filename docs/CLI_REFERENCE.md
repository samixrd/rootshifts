# ROOTSHIFT CLI Reference

Binary: `rootshift` (Go, stdlib flag parsing; no plugin/config-file magic
beyond `rootshift.yaml`). Supported Gno runtime: `v1.8.0-rc.1`.

## Global behavior

- Exit codes: `0` ALLOW/WARN · `1` config/runtime/transport/internal error ·
  `2` BLOCK · `3` INCOMPLETE. WARN is always displayed distinctly from ALLOW.
- Common flags: `--config <path>` (default `rootshift.yaml`),
  `--output <dir>` (default `.rootshift/<command>`),
  `--format text|json`, `--quiet`, `--timeout <seconds>`,
  `--version`, `--help`.
- No command performs production writes, signing, broadcasting, or wallet
  access. `inspect`/`check`/`verify` are read-only; `rehearse` and the
  rehearsal phase of `gate` write only inside disposable local temp
  environments (loopback `127.0.0.1` only) plus the evidence output dir.
- Evidence bundles are secret-scanned before writing and include
  `SHA256SUMS.txt`. Canonical report hashes exclude volatile timestamps and
  machine-specific paths.

## `rootshift init`

```
rootshift init [--realm gno.land/r/acme/vault] [--chain-id dev]
               [--rpc http://127.0.0.1:26657] [--output rootshift.yaml]
               [--dir <project>] [--force]
```

Derives the realm from `--realm` or the `module` line of `gnomod.toml` in
`--dir` (default cwd), validates the generated YAML through the config
engine, and refuses to overwrite an existing file without `--force`.
Never writes secrets.

## `rootshift inspect` (read-only)

```
rootshift inspect --config rootshift.yaml --output .rootshift/inspect
```

Loads/validates config, reads node status, runs bounded snapshot traversal
for `realm.package_path` at the configured height (0 = latest), and writes
`snapshot.json` + `metadata.json` (chain/runtime, requested vs response
height, height binding, proof availability, completeness, evidence classes).
Exit `1` if the snapshot root query fails (FAILED snapshot still preserved).

## `rootshift check` (read-only evidence)

```
rootshift check --config rootshift.yaml --output .rootshift/check
```

Snapshot + Stage 2 analyzer (status, `vm/qstorage`, policy) → canonical
`report.json`/`report.md`/`manifest.json` bundle. Incomplete evidence is
never PASS: decisions map to the exit contract above.

## `rootshift rehearse` (local-disposable only)

```
rootshift rehearse --config rootshift.yaml --output .rootshift/rehearsal
```

Requires a `rehearsal:` section and the pinned local Gno toolchain
(`rehearsal.runtime.*` or `$GNODEV_BIN`/`$GNOKEY_BIN`/`$GNOROOT`; missing
toolchain is exit `1` before any run). Executes the declared Gno-native
migration in an isolated local node, independently captures before/after
graph + app state + qstorage, evaluates invariants, measures storage/deposit
deltas, and writes the Stage 3 evidence bundle.

## `rootshift gate` (primary pipeline)

```
rootshift gate --config rootshift.yaml --output .rootshift/gate
```

Phases (recorded in `gate.json`): config validation → runtime preflight →
live inspect (recorded) → rehearsal + invariants + policy (when a rehearsal
section exists; the live phase is best-effort then) — otherwise
inspect+check with live evidence mandatory —> one coherent decision.
Failed critical invariant ⇒ `BLOCK` (2); missing mandatory evidence ⇒
`INCOMPLETE` (3); genuine safe/local-verified results ⇒ `ALLOW`/`WARN` (0)
with all findings preserved in the canonical report.

## `rootshift verify` (post-deployment, read-only)

```
rootshift verify --config rootshift.yaml \
  --expected .rootshift/gate/report.json --output .rootshift/verify
```

Re-connects to the configured live target, re-runs supported read-only
checks, and compares package/runtime/storage/prior-decision against the
expected report when given (blocking mismatch ⇒ BLOCK). A snapshot-hash
difference alone is a non-blocking note: the hash binds volatile height
fields, so identical semantic state at a different height hashes
differently. Proof claims are never upgraded beyond `RPC_OBSERVED` on
VM module queries. Never signs or broadcasts.
