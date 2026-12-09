# ROOTSHIFT Phase 2 Stage 3 — Migration Rehearsal, State Invariants & Controlled Gno Execution

Stage 3 turns the Phase 1 rehearsal idea into a generalized, deterministic
engine: ROOTSHIFT prepares an isolated local Gno environment, deploys a source
realm, seeds realistic state, captures the baseline, deploys the target,
executes a developer-declared **Gno-native migration entrypoint inside the
pinned Gno runtime**, independently captures the resulting state, evaluates
developer-defined invariants with exact arithmetic, measures real
storage/deposit deltas, and emits a canonical Stage 2 evidence report with a
release-safety decision (`ALLOW` / `WARN` / `BLOCK` / `INCOMPLETE`).

Nothing in Stage 3 signs with a production key, reads a wallet, broadcasts to
Onyx or any external network, or executes an arbitrary host shell command as
migration logic. All rehearsal RPC servers bind to `127.0.0.1` only.

## 1. Verified execution basis (pinned Gno `v1.8.0-rc.1`)

All commands were verified against the exact pinned release
(commit `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`) using
`scripts/bootstrap-gno.sh` binaries and a source checkout of that commit:

- `gnodev staging` flags used: `-home`, `-root`, `-add-account <addr>=<amount>ugnot`,
  `-txs-file`, `-no-examples`, `-no-web`, `-no-watch`, `-unsafe-api=false`,
  `-node-rpc-listener 127.0.0.1:<port>`, plus a positional package directory.
  Staging starts an empty node in ~3s and refuses nothing about loopback binds;
  ROOTSHIFT additionally pre-flights port collisions and verifies readiness.
- `gnokey maketx addpkg` / `gnokey maketx call` flags used: `-home`,
  `-insecure-password-stdin`, `-remote 127.0.0.1:<port>`, `-chainid dev`,
  `-gas-wanted`, `-gas-fee`, `-pkgpath`, `-pkgdir` (addpkg), `-func`, `-args`
  (repeatable), `-send` (call). `gnokey add` creates the throwaway key with
  `-nobackup` so no mnemonic is printed or persisted.
- `-add-account` amounts are coin expressions (`100000000000ugnot`); a bare
  integer is rejected by the pinned binary (verified experimentally).
- `vm/qeval_json`, `vm/qstorage`, `vm/qpkg_json` semantics are exactly the
  Stage 1/2 behaviours (response heights are `0` for VM queries; proofs are
  `null`). Stage 3 evidence from the local node is therefore classified
  `LOCAL_REPLAY_VERIFIED`, never `APP_HASH_VERIFIED`.

## 2. Migration execution model (`internal/config`, `internal/rehearsal`)

`rootshift.yaml` gains a versioned `rehearsal` section (JSON Schema in
`internal/config/rootshift.schema.json`):

| Field | Meaning |
|---|---|
| `rehearsal.upgrade_mode` | `new_path_migrate` or `same_path_redeploy` (semantics differ, see below) |
| `rehearsal.source.{package_path,source_dir,query_func,seed_calls}` | Source realm, on-disk Gno package, read-only state-export function, and Gno-native seed `MsgCall`s (func + typed string args + optional send) |
| `rehearsal.target.{package_path,source_dir,query_func}` | Target realm/package and its independent verification query |
| `rehearsal.migration.{entrypoint,args,send,adapter}` | The declared Gno-native migration entrypoint, typed arguments, optional send, and the execution adapter |
| `rehearsal.runtime.{gnodev_bin,gnokey_bin,gno_root,rpc_host,timeout_seconds,max_workdir_bytes,cleanup_on_exit}` | Bounded local runtime; `rpc_host` must be loopback |
| `rehearsal.storage_budget.{max_storage_delta_bytes,max_deposit_delta_ugnot,expected_refund_ugnot}` | Optional storage/deposit delta budgets (synthesizes a `storage_delta` invariant if none is declared) |
| `invariants[]` | Developer-defined invariants (Section 4) |

Semantic validation rejects: shell/custom-command adapters (allowlist:
`gnodev-staging`, `gnokey`, `gno-native-call`), non-loopback rehearsal RPC
hosts, wallet/key-directory paths (`.gnokey`, `.gnolang`, `wallet`), secret
fields (via the Stage 1 forbidden-key scan + strict unknown-field decoding),
invalid Gno identifiers for query/entrypoint/seed functions, oversized
argument lists, unbounded timeouts (>600s), and conflicting source/target
paths for the declared upgrade mode.

### Upgrade modes — deliberately distinct

- **`new_path_migrate`**: source and target live at *different* package paths
  (e.g. `gno.land/r/rootshift/vaultv1` → `.../vaultv2`). This is the Phase 1
  proven pattern and the mode the example uses.
- **`same_path_redeploy`**: target package path equals the source path. On the
  pinned runtime, redeploying a package at an existing path resets realm
  state for private realms (Phase 1 local evidence); the declared migration
  entrypoint must therefore repopulate state. The `gnokey` backend performs a
  real `MsgAddPackage` redeploy on one node; the `gnodev-staging` backend
  overlays the target files onto the source path in a fresh genesis workspace
  **after** baseline capture and replays the migration as a genesis tx. The
  staging variant is a genesis-replay reconstruction of the redeploy, not an
  in-place live redeploy — results are labelled accordingly in the timeline.

### Adapters (`internal/rehearsal.RuntimeBackend`)

1. **`gnodev-staging` (default)** — two-node genesis replay, proven in Phase 1:
   Node A eager-loads the source package and replays seed `MsgCall`s from an
   unsigned `-txs-file`; ROOTSHIFT captures source state, stops Node A, then
   Node B eager-loads the target package and replays the migration
   `MsgCall`. No signing key exists: txs are unsigned genesis transactions
   executed only by the local node with the well-known public Phase 1 fixture
   caller. The migration logic (e.g. `ImportState`) runs **inside** the Gno
   VM; ROOTSHIFT only marshals the declared typed arguments.
2. **`gnokey` / `gno-native-call`** — single-node flow: a throwaway gnokey key
   is created in an isolated home (`gnokey add -nobackup`), the account is
   premine-funded by `-add-account`, and source deploy, seed calls, target
   deploy, and the migration call are real local `MsgAddPackage`/`MsgCall`
   broadcasts **to 127.0.0.1 only**.

Unsupported (honest limitations): arbitrary shell migration commands,
host-side transformation pipelines as the migration mechanism, production
wallet/signing flows, external-chain execution, in-place state-preserving
same-path upgrades (the pinned runtime resets state on redeploy — by design
the migration entrypoint repopulates it), and any migration pattern whose
effect cannot be observed through the declared query functions.

## 3. Rehearsal lifecycle & process safety (`internal/rehearsal`)

`Run(ctx, cfg, opts)` executes, with a per-step timeline
(`provision_workspace → prepare_key → start_source_node → deploy_source →
seed_call_* → capture_before → (stop_source_node) → deploy_target →
execute_migration → capture_after → stop_node → invariants → report →
cleanup`):

- one isolated temp workspace per run (throwaway gnokey home, gnowork tree,
  copied packages); size-checked against `max_workdir_bytes`;
- loopback-only port allocation with collision preflight; readiness polling
  via the Stage 1 read-only chain client; fail-fast on early process exit
  with a bounded (1 MiB) log tail; refusal if a log ever contains mnemonic
  material;
- bounded subprocess execution (explicit arg slices, no shell), per-call
  timeouts, context cancellation honoured at every step;
- teardown: graceful SIGTERM (Unix) / terminate (Windows), escalating to a
  kill after 10s; listener-gone verification by dial; workspace removal only
  after evidence is captured (`cleanup_on_exit`), guarded to
  `rootshift-rehearsal-*` temp directories;
- failure handling: startup failure, readiness timeout, deploy/migration
  failure, panic, query failure, interruption and cleanup failure all record
  a timeline failure + `REH-EXEC-001` finding and force `BLOCK`/`INCOMPLETE`
  — never `ALLOW`. There is no fallback to any unsafe operation.

Independent capture (`capturePhase`) collects three *separate* evidence
classes per side and never merges them: (a) Stage 1 object-graph snapshot,
(b) developer-declared semantic app-state export via `vm/qeval_json`
(`ROADMAP`-style `Snapshot()` functions), (c) `vm/qstorage` storage/deposit
observation. Graph snapshots that are `PARTIAL`/`FAILED` are preserved with
their omissions; they cannot silently support a preservation claim.

## 4. Invariant engine (`internal/invariants`)

Deterministic evaluation over `{before, after}` PhaseStates with exact
`big.Int` arithmetic (floats are rejected, never coerced; values beyond
int64 conserve exactly). Every `Result` carries id, kind, status
(`PASS`/`FAIL`/`UNVERIFIED`/`NOT_APPLICABLE`), severity, source/target
observations, expected/actual, evidence refs, limitations, explanation and a
remediation hint. Missing evidence → `UNVERIFIED`, never a passing zero.
A failed critical invariant stays failed regardless of other passes.

| Kind | Config fields | Semantics |
|---|---|---|
| `equality` | `source_path`/`expected`, `target_path` | Target value canonically equals source (or configured expected) value |
| `conservation` | `source_path`, `target_path` | Exact sum over source equals exact sum over target (supports `$.a[*].balance` wildcards, arrays, scalars) |
| `count` | `source_path`/`expected`, `target_path` | Record counts equal (arrays/objects) |
| `unique_key` | `target_path`, `key_field` | All extracted keys non-empty and unique |
| `reference_integrity` | `target_path`, `key_field`, `ref_target_path`, `entity_key_field` | Every referencing key resolves to an existing entity key |
| `ordered_sequence` | `source_path`, `target_path`, `key_field` | Key sequences identical in length and order |
| `numeric_bounds` | `target_path`, `min`, `max` | Every target numeric value inside inclusive exact-integer bounds |
| `storage_delta` (`storage_delta_max`) | `max_storage_delta_bytes`, `max_deposit_delta_ugnot`, `expect_refund` | Independent before/after qstorage deltas (overflow-checked `target − source`) within budgets; missing observation → `UNVERIFIED`; refunds judged on deposit, never inferred from bytes |
| `snapshot_comparison` (`custom`) | `source_path`, `target_path` | Canonical equality of developer-exported semantic subtrees, with graph-completeness limitations attached |

Selectors use a strict JSON-path subset (`$.a.b`, `$.a[*].b`, `$.a[2]`) over
`json.Number`-preserving decodes, so large integers survive intact.

State comparison (`CompareStates`) reports graph diffs (added/removed/
changed/unchanged/unresolved objects, unsupported values, omissions),
app-state top-level diffs, and storage diffs as separate, labelled sections.

## 5. Storage/deposit measurement

Before and after observations come from independent `vm/qstorage` queries
against the *local rehearsal node* (source path before, target path after),
reusing Stage 2 `internal/analyzer.ObserveStorage`. Deltas are computed with
overflow-checked int64 subtraction and classified `positive`/`zero`/
`negative`/`unavailable`. Live Onyx values are never mixed into rehearsal
evidence; local observations are labelled `LOCAL_REPLAY_VERIFIED`.

## 6. Canonical reporting integration

After capture, ROOTSHIFT runs the Stage 2 analyzer on the target snapshot +
local observations, converts invariant results to analyzer findings
(`INV-<id>`, evidence `LOCAL_REPLAY_VERIFIED`; unverified invariants keep
`UNVERIFIED` evidence), appends execution failures as `REH-EXEC-001`, and
re-evaluates policy. Guardrails: any interrupted run or unverified required
invariant forbids `ALLOW` (downgraded to `INCOMPLETE`); a failed `block`
invariant maps to a `CRITICAL` failure → `BLOCK`. The canonical Stage 2
report (SHA-256 manifest via `report.BuildManifest`) is written by
`WriteEvidenceBundle` together with `before.json`, `after.json`,
`invariants.json` and `timeline.json`. A successful rehearsal is **local**
evidence only — it never claims live production verification.

## 7. Example: vault v1 → v2 (`examples/rehearsal/`)

`vault-v1` is an escrow vault (3 accounts after seeding, 4 ordered pending
withdrawals, treasury + fee config, monotonic counter). `vault-v2` renames
the schema and materializes migrated state in its `ImportState` migration
entrypoint. `examples/rehearsal/rootshift.yaml` declares 16 invariants
(equality, two conservations, two counts, two unique-key, reference
integrity, ordered sequence, numeric bounds, two snapshot comparisons,
storage budget, schema version).

Defect fixtures in `testdata/rehearsal/defects/` mutate only the target
`ImportState` logic (data path identical): `lost` (drops a record),
`corrupt` (+777 to a balance), `reorder` (swaps queue head), `duplicate`
(repeats an account ID), `bloat` (60 000-char persisted note),
`panic` (panics mid-migration). Integration tests assert the specific
invariant `FAIL` + `BLOCK` for each, and safe non-`ALLOW` failure for panic.

Measured on the pinned runtime (staging backend, valid migration):
source `storage=10316, deposit=1016600ugnot` → target `storage=10973,
deposit=1082300ugnot`, i.e. **delta = +657 bytes / +65 700 ugnot**, well
inside the example budgets (20 000 bytes / 5 000 000 ugnot). The `bloat`
defect (60 000-char persisted note) exceeds the byte budget and blocks.

Run (Linux/WSL with the pinned toolchain):

```bash
export ROOTSHIFT_GNO_ROOT=$HOME/gno-src   # gno v1.8.0-rc.1 checkout @ fc79041…
export GNODEV_BIN=$HOME/.local/bin/gnodev GNOKEY_BIN=$HOME/.local/bin/gnokey
go test -count=1 -run Integration ./internal/rehearsal/ -timeout 15m -v
```

Offline unit tests (`go test ./...`) skip integration scenarios automatically
when no pinned toolchain is configured.

## 8. Security boundaries

Loopback-only binds (configured, allocated, and dial-verified); throwaway
local keys/homes only; wallet paths and secret config keys rejected;
unsigned genesis txs contain no signature material; gnokey password is the
documented throwaway local constant fed via stdin (never a production
secret); no `exec` of shell strings anywhere (arg-slice `exec` only);
bounded time, workspace size, args, and logs; deterministic cleanup with
listener-gone checks. Migration failure never falls back to another
mechanism.

## 9. Limitations

- Same-path staging replay reconstructs redeploy+import across two genesis
  nodes; only the gnokey backend performs a literal in-place
  `MsgAddPackage` redeploy on one node.
- Semantic invariants depend on the realm's declared export query; arbitrary
  Gno object graphs cannot auto-reveal business semantics (graph evidence is
  reported separately and honestly).
- VM query responses carry no app-hash proofs on this runtime, so local
  evidence tops out at `LOCAL_REPLAY_VERIFIED` / `RPC_OBSERVED`.
- One rehearsal run uses fresh isolated nodes; concurrent runs are safe
  (port-isolated) but each is sequential internally by design.
