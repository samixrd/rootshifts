# Demo Script (2–3 minutes, real output only)

Prerequisites on the recording machine: ROOTSHIFT built from the repo,
pinned Gno toolchain env (`GNOROOT`, `GNODEV_BIN`, `GNOKEY_BIN`), network
access to Onyx RPC for the live-inspection segment.

## 0:00–0:20 — Problem

- Show realm v1 `Snapshot()` state (accounts, pending queue).
- Narration: upgrades move persistent state; a dropped record is a lost
  withdrawal. Unit tests don't check whole-state survival.

## 0:20–0:45 — The Gno component

- Open the specimen realm page (after owner deployment) or, until then,
  the local `gnodev` Render output for `examples/testnet-showcase/v1`.
- Show deterministic seeded state: 3 accounts, 4 pending withdrawals.
- Be explicit: synthetic demo data, no tokens/funds.

## 0:45–1:10 — Live inspection (read-only)

```bash
rootshift inspect --config examples/testnet-showcase/rootshift.testnet.yaml
rootshift check   --config examples/testnet-showcase/rootshift.testnet.yaml
```

- Show `RPC_OBSERVED` findings, PARTIAL coverage honesty, storage values.
- If specimen deployment is still pending, inspect
  `gno.land/r/gnoland/wugnot` (verified live) and say so plainly.

## 1:10–1:55 — Local rehearsal: healthy, then defective

```bash
bash scripts/judge-demo.sh        # or the two gate commands below
rootshift gate --config examples/testnet-showcase/rootshift.yaml --output .rootshift/specimen
# WARN exit 0 — all invariants pass
rootshift gate --config /tmp/spec-defect.yaml --output .rootshift/specimen-defect
# BLOCK exit 2 — INV-pending-count FAIL expected 4 got 3
```

- Open `report.md`: failed invariant, expected vs observed, remediation.

## 1:55–2:25 — Fixed + evidence

- Re-run healthy gate; show `SHA256SUMS.txt` verification and the
  storage delta (+657 B / +65700 ugnot on the vault fixture lineage).
- State evidence classes plainly: rehearsal = `LOCAL_REPLAY_VERIFIED`;
  live reads = `RPC_OBSERVED`; nothing here is app-hash proof.

## 2:25–2:45 — CI gate

- Show the GitHub Actions run for the demo repo/branch: green on healthy,
  red (exit 2) on defect, evidence artifact attached.
- Close: same binary, same decision, locally and in CI.

Recording notes: terminal font ≥16px, `TERM` clean, no wallet windows,
no secrets on screen. Record the actual terminal — no edited outputs.
