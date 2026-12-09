# Configuration Reference

`rootshift.yaml` (schema `1.0`, JSON-Schema + semantic validation, strict
unknown-field rejection, secret fields forbidden). Canonical example:
`examples/rehearsal/rootshift.yaml` in the repo.

## Sections

| Section | Purpose | Key fields |
|---|---|---|
| `network` | chain + read-only RPC | `chain_id`, `rpc` (http/https), `gno_version` |
| `realm` | target realm | `package_path` (`gno.land/r/…`), `height`, `upgrade_mode` |
| `snapshot` | traversal budgets | `max_nodes/edges/depth/bytes`, `timeout_seconds`, `concurrency`, `require_complete` |
| `policy` | release gating | `fail_on_severity`, `require_height_binding`, `require_runtime_match`, `require_proof_for_selected_checks`, storage/deposit budgets, redeploy override (+ justification) |
| `invariants[]` | migration checks | `id`, `kind`, `severity`, paths/selectors (see [Invariants](/invariants)) |
| `rehearsal` | local migration rehearsal | below |

## Rehearsal section

```yaml
rehearsal:
  upgrade_mode: new_path_migrate        # or same_path_redeploy
  source:
    package_path: gno.land/r/rootshift/vaultv1
    source_dir: examples/rehearsal/vault-v1   # directory with .gno + gnomod.toml
    query_func: Snapshot                      # your read-only JSON export
    seed_calls:                               # Gno-native MsgCalls after deploy
      - { func: SeedAccount, args: ["carol", "75000"] }
  target:
    package_path: gno.land/r/rootshift/vaultv2
    source_dir: examples/rehearsal/vault-v2
    query_func: Snapshot
  migration:                                  # executed inside the local Gno VM
    adapter: gnodev-staging                   # gnodev-staging | gnokey | gno-native-call
    entrypoint: ImportState
    args: ["alice=100000,bob=250000,carol=75000", "w-001=alice=5000;…"]
  runtime:
    rpc_host: "127.0.0.1"                     # loopback ONLY (enforced)
    timeout_seconds: 180                      # bounded (≤600)
    cleanup_on_exit: true
  storage_budget: { max_storage_delta_bytes: 20000, max_deposit_delta_ugnot: 5000000 }
```

Validation rejects: shell/custom-command adapters (allowlist only),
non-loopback rehearsal hosts, wallet/key-directory paths, secret keys,
invalid Gno identifiers, oversized args, unbounded timeouts, and
source/target path conflicts for the declared mode.

## Invariant selector mini-language

JSON-path subset over exact-number-preserving decodes: `$.a.b`,
`$.accounts[*].balance`, `$.queue[2]`. Floats are rejected in numeric
checks — never coerced.

## Invalid example (rejected deterministically)

```yaml
rehearsal:
  migration: { adapter: "shell: rm -rf /", entrypoint: ImportState }
# → unsupported migration adapter … arbitrary shell/command adapters are forbidden
```
