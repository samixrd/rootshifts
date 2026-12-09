# Security

## Guarantees (enforced in code, not just documented)

- **No production writes, ever.** No signing, broadcasting, deployment, or
  wallet/mnemonic/private-key handling exists in the codebase. Config
  rejects secret fields (`mnemonic`, `private_key`, …) and wallet-directory
  paths.
- **Read-only live commands.** `inspect`, `check`, `verify` only perform
  read-only RPC queries via the Stage 1 client (no tx construction methods).
- **Loopback-only rehearsal.** gnodev binds `127.0.0.1` (configured,
  allocated, and dial-verified); non-loopback hosts are rejected at config
  validation. Throwaway local keys live in isolated temp homes;
  `-nobackup` ensures no mnemonic is printed or persisted.
- **No shell migration adapters.** Migration adapters are an allowlist
  (`gnodev-staging`, `gnokey`, `gno-native-call`); subprocesses run via
  arg-slices, never shell strings. Migration logic is your Gno entrypoint.
- **Bounded everything.** Timeouts, workspace size, snapshot budgets,
  argument sizes, log caps (1 MiB), RPC response limits. Processes are
  owned, terminated gracefully then killed, and listeners verified gone.
- **Secret-scanned evidence.** Bundle writers refuse to write artifacts
  containing secret-like patterns; reports never include keys, mnemonics,
  env secrets, or credentials.

## Trust boundaries

| Boundary | Trust level |
|---|---|
| Live RPC observations | `RPC_OBSERVED` — node honesty assumed, no proof |
| Local rehearsal | `LOCAL_REPLAY_VERIFIED` — your machine, your node |
| App-hash proofs | `APP_HASH_VERIFIED` only with independent verifier (absent on VM queries) |
| GitHub Action downloads | HTTPS + SHA-256 verification; mutable `latest` refused |

## Resource & process safety

Per-run isolated temp workspaces (guarded deletion), port-collision
preflight, readiness timeouts with fail-fast on early exit, context
cancellation honored at every step, and mandatory cleanup verification
(no orphan processes/listeners tolerated in tests).

## Honest limitations

Rehearsal evidence is local — it does not prove live-chain behavior beyond
what the pinned runtime semantics imply. Snapshot `COMPLETE` is bounded
traversal, not cryptographic completeness. See
[Evidence & Trust Model](/evidence-trust).
