# Technical Highlights

- **Real VM execution, not simulation:** migration entrypoints run inside
  the pinned Gno VM (`v1.8.0-rc.1`) in disposable loopback nodes; before/
  after state is captured independently (graph + semantic export + qstorage).
- **Exact arithmetic:** conservation uses `big.Int` end-to-end (verified
  beyond int64); floats are rejected, never coerced.
- **Evidence honesty:** `APP_HASH_VERIFIED > RPC_OBSERVED /
  LOCAL_REPLAY_VERIFIED > UNVERIFIED`; VM queries on the pinned runtime
  provide no proofs and ROOTSHIFT says so in every report.
- **Bounded inspection:** snapshot traversal with explicit budgets and
  omission accounting; `COMPLETE` means clean *within scope*, never
  universal completeness.
- **Deterministic gates:** pure analyzer rules (`RS-*`), policy→decision
  mapping, stable exit codes (0/1/2/3) shared by CLI and CI.
- **Safety by construction:** GET-only chain client (no signing/broadcast
  code paths), secret-rejecting config, loopback-only processes,
  secret-scanned checksummed evidence bundles.
- **Live-verified inspection:** `inspect`/`check` executed against real
  Onyx realms (e.g. `gno.land/r/gnoland/wugnot`, build `v1.8.1-rc.1`)
  returning honest PARTIAL/WARN with real storage observations.
- **Specimen:** deterministic synthetic realm (init-seeded, no public
  mutators, one-time migration guard) with healthy/defect/fixed variants
  exercised through the full invariant suite.
