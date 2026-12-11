# ROOTSHIFT Migration Specimen

A minimal, synthetic, versioned Gno realm used to demonstrate ROOTSHIFT
against a genuine Gno package. It is a developer-tooling demo fixture —
**not** a financial product: balances are ordinary realm integers with no
token value, and no real user data exists here.

## Layout

| Dir | Role |
|---|---|
| `v1/` | Source realm (`package migrationspecimen`). State seeded deterministically by `init()` only: 12 accounts (`user-01`…`user-12`), 24 ordered pending withdrawals (`w-001`…`w-024`), treasury string, fee_bps=250, counter=25. Exposes only read-only `Snapshot()` + `Render(path)` (markdown table) — no public mutators, so deployed state cannot be altered by callers. Note: the instance currently deployed on Onyx testnet predates this enrichment and holds the original small dataset (3 accounts / 4 pending); the enriched dataset is what local rehearsal migrates. |
| `v2/` | Target realm (`package migrationspecimenv2`) for **local rehearsal only**. One-time-guarded `ImportState` migration entrypoint materializes v2 schema (`participants`, `withdrawals`, `reserve`, `sequence`). |
| `v2-defect-lost/` | Defective v2 variant: its import drops the last withdrawal. Used to show ROOTSHIFT blocking (`INV-pending-count` FAIL → BLOCK, exit 2). |

Local rehearsal paths are `gno.land/r/rootshift/migrationspecimen` (v1) and
`gno.land/r/rootshift/migrationspecimenv2` (v2). For testnet deployment the
v1 `gnomod.toml` module line must be changed to the deployer's
address-based path — see `DEPLOY.md`.

## Local demo (pinned runtime v1.8.0-rc.1)

```bash
# Gno-level checks (inside each package dir)
(cd v1 && gno fmt . && gno lint . && gno test .)
(cd v2 && gno fmt . && gno lint . && gno test .)

# ROOTSHIFT rehearsal (from repo root, toolchain env set)
rootshift gate --config examples/testnet-showcase/rootshift.yaml --output .rootshift/specimen
# → WARN, exit 0 (16/16 invariants pass)

python3 -c "import pathlib; p=pathlib.Path('examples/testnet-showcase/rootshift.yaml').read_text().replace('examples/testnet-showcase/v2','examples/testnet-showcase/v2-defect-lost'); pathlib.Path('/tmp/spec-defect.yaml').write_text(p)"
rootshift gate --config /tmp/spec-defect.yaml --output .rootshift/specimen-defect
# → BLOCK, exit 2 (INV-pending-count FAIL: expected 4, got 3)
```

Evidence from rehearsal is `LOCAL_REPLAY_VERIFIED`. It does not prove
anything about a live chain.

## Live testnet inspection

`rootshift.testnet.yaml` targets the deployed specimen on Onyx
(`gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen`, https://onyx.testnets.gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen) read-only. Live observations are `RPC_OBSERVED`; note
the live runtime reports `build_version v1.8.1-rc.1`, newer than
ROOTSHIFT's verified rehearsal baseline `v1.8.0-rc.1` (kept explicit in
the config on purpose). Deployment record: see `DEPLOY.md`.
