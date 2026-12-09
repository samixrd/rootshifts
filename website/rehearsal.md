# Migration Rehearsal

Rehearsal executes your declared Gno-native migration entrypoint against
real seeded state in a disposable local Gno node — never on a live chain.

## Isolation guarantees

- Binds **loopback only** (`127.0.0.1`, allocated per run, collision
  preflighted, listener-gone verified at teardown).
- One isolated temp workspace per run (throwaway keys/homes, copied
  packages); size-bounded (`runtime.max_workdir_bytes`), time-bounded
  (`runtime.timeout_seconds` ≤ 600), log-bounded (1 MiB).
- Cleanup is mandatory and recorded (`cleanup_ok` in evidence); failures
  force a non-ALLOW verdict. No orphan processes in tests.
- No wallet, mnemonic, production key, signing, or broadcast capability
  exists in this path (throwaway local keys only, in temp dirs).

## Backends (`migration.adapter`)

| Adapter | Shape | Notes |
|---|---|---|
| `gnodev-staging` (default) | Two local nodes: source (+seed genesis txs) → capture → stop; target (+migration genesis tx) → capture → stop | Phase 1-proven pattern; unsigned genesis txs, no keys at all. Same-path mode overlays target files after baseline capture (genesis-replay reconstruction) |
| `gnokey` / `gno-native-call` | One node: real local `addpkg`/`call` broadcasts via a throwaway gnokey key | Literal single-node deploy → seed → capture → deploy target → migrate → capture; same-path uses real redeploy semantics |

Shell/custom-command adapters are rejected by config validation (allowlist).

## Upgrade modes

- `new_path_migrate`: source and target at different package paths.
- `same_path_redeploy`: same path. On `v1.8.0-rc.1`, redeploy resets state
  (private realms, Phase 1 evidence) — your migration entrypoint must
  repopulate it. The two modes are validated as distinct; mixing their
  path rules is a config error.

## What gets captured (independently, per side)

1. **Object graph** — bounded Stage 1 snapshot (coverage-labeled).
2. **Semantic app state** — your declared export function (e.g.
   `Snapshot()`) via `vm/qeval_json`.
3. **Storage/deposit** — `vm/qstorage` bytes + deposit, before and after;
   deltas are overflow-checked and budget-checked.

Invariants then compare these captures — see [Invariants](/invariants).
