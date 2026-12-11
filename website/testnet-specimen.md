# Testnet Migration Specimen

A minimal synthetic Gno realm that demonstrates ROOTSHIFT end-to-end:
inspect it live, then rehearse its exact v1→v2 migration locally.

## Why this realm exists

ROOTSHIFT's claims are about *migration safety on real Gno state*, so the
demo needs a real deployable realm — not a mock. The specimen under
`examples/testnet-showcase/` in the repository is that realm: deterministic
init-seeded accounts (alice/bob/carol), four ordered pending withdrawals,
treasury/fee config. Balances are ordinary realm integers — **no tokens,
no real funds, no user data**.

## Roles

| Piece | Role | Where it runs |
|---|---|---|
| `v1/` (`migrationspecimen`) | Source realm; read-only `Snapshot()`/`Render()`, no public mutators | **Testnet candidate** (deployment pending owner key — see below) |
| `v2/` (`migrationspecimenv2`) | Migration target with one-time-guarded `ImportState` | **Local rehearsal only** (never implied as testnet-executed) |
| `v2-defect-lost/` | Defective variant dropping the last withdrawal | Local rehearsal only |

## Live status (honest)

- **Deployed 2026-12-10** at `gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen` —
  https://onyx.testnets.gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen (tx `Loer5QLrSnsWJ69th9Eqq9oBeEH64ILOO/yw9OMprdE=`, height 1754720).
  ROOTSHIFT `inspect`/`check`/`verify` against it return WARN with
  `RPC_OBSERVED` evidence (storage 10385 B / 1038500 ugnot observed 2026-12-10).
- **Live inspection path is verified:** ROOTSHIFT `inspect`/`check`
  against a real Onyx realm (`gno.land/r/gnoland/wugnot`, 2026-12-09)
  returned `WARN` with `RPC_OBSERVED` evidence (snapshot PARTIAL — 38
  nodes, 8 omissions, 12 unsupported types; storage 233523 B /
  23352300 ugnot; runtime rule matched declared `v1.8.1-rc.1`).
- **Runtime split (explicit):** live Onyx reports build `v1.8.1-rc.1`;
  ROOTSHIFT *rehearsal* remains verified only on the pinned
  `v1.8.0-rc.1` toolchain. Inspection compatibility ≠ rehearsal baseline.

## Try it locally (no deployment needed)

```bash
bash scripts/judge-demo.sh
# healthy specimen/vault migration → WARN exit 0
# lost-record defect              → BLOCK exit 2 (INV-pending-count)
```

Specimen-specific config: `examples/testnet-showcase/rootshift.yaml`
(local rehearsal) and `rootshift.testnet.yaml` (live read-only; replace
the placeholder deployer address after deployment).
