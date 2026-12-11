# Demo Video Script — 60 seconds (teleprompter)

Read the **bold lines** aloud. Everything in `[brackets]` is a screen
direction — do not read it. Run every command live on screen; cut
between shots in your editor. Total target: **55–65 seconds**.

---

**[0:00 · SHOW: gnoweb specimen page, full screen]**

"Every Gno realm upgrade risks its users' state. One dropped record in a
migration — one lost withdrawal. ROOTSHIFT catches that *before* deploy."

**[0:08 · SHOW: terminal, type exactly:]**

```bash
gnokey query vm/qeval_json -remote https://rpc.onyx.testnets.gno.land:443 \
  -data "gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen.Snapshot()"
```

**[PAUSE 2s on output — the real seeded JSON: 3 accounts, 4 pending.]**

"This realm is live on Onyx testnet. This is its actual state — fetched
read-only, no keys, no signing."

**[0:20 · SHOW: terminal, type exactly:]**

```bash
rootshift inspect --config examples/testnet-showcase/rootshift.testnet.yaml
```

**[PAUSE 2s — PARTIAL snapshot line + WARN check verdict.]**

"ROOTSHIFT inspects it as-is: bounded snapshot, storage and deposit
measured, evidence class RPC_OBSERVED. No proof is claimed, because the
runtime provides none — and it says so."

**[0:32 · SHOW: terminal, type exactly:]**

```bash
rootshift gate --config examples/testnet-showcase/rootshift.yaml
```

**[PAUSE on `ROOTSHIFT GATE: WARN` + exit line. Let it finish (~10s), cut filler.]**

"Now the rehearsal. Version one deploys locally, thirty state records —
twelve accounts, twenty-four pending withdrawals. Version two migrates
it inside the real Gno VM. Sixteen invariants: balances conserved,
nothing dropped, order kept. WARN, exit zero."

**[0:47 · SHOW: terminal, type exactly:]**

```bash
rootshift gate --config /tmp/spec-defect.yaml
```

**[PAUSE 2s on `INV-pending-count` FAIL → BLOCK. Zoom mentally: expected 24, got 23.]**

"Same migration, one defect: the import drops the last withdrawal.
Expected twenty-four pending records, found twenty-three. BLOCK — exit
two. That release does not ship."

**[0:57 · SHOW: repo page + `scripts/judge-demo.sh` command typed, don't run]**

"One binary. Locally and in CI. github.com/samixrd/rootshifts — try the
judge demo."

**[END · freeze on repo page 2s]**

---

## Recording checklist (for the editor — Claude or you)

- Resolution 1280×720+, terminal font ≥16px, dark terminal background.
- Record each command in a **fresh shell**; if a command is slow, cut
  the wait — never edit the output text itself.
- Captions: burn from `CAPTIONS.srt` (60 s version) or YouTube auto-sync
  to narration audio.
- No wallet windows, no keys, no secrets on screen at any point.
- Export: MP4, H.264, faststart; upload unlisted; paste URL into
  `PROJECT_DESCRIPTION.md`.
