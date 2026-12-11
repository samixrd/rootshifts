---
layout: home

hero:
  name: ROOTSHIFT
  text: Gno Release & Migration Safety
  tagline: Rehearse Gno realm upgrades, verify state invariants, and block unsafe releases before deployment — with canonical, checksummed evidence.
  actions:
    - theme: brand
      text: Run the Judge Demo
      link: /judge-guide
    - theme: alt
      text: Quick Start
      link: /quick-start
    - theme: alt
      text: CLI Reference
      link: /cli-reference

features:
  - title: Inspect realm state
    details: Bounded, read-only snapshot of RPC-visible state plus storage observations — with explicit coverage limits, never silent gaps.
  - title: Detect release risks
    details: Deterministic preflight analyzer for coverage, height binding, proofs, runtime compatibility, redeploy risk, and storage budgets.
  - title: Rehearse migrations locally
    details: Your Gno-native migration entrypoint executes in a disposable loopback-only node against seeded state from your source realm.
  - title: Verify invariants, gate releases
    details: Exact-arithmetic conservation, counts, uniqueness, references, ordering, bounds, and storage budgets decide ALLOW / WARN / BLOCK / INCOMPLETE.
---

Build from source and check the embedded commit:

```bash
git clone https://github.com/samixrd/rootshifts.git && cd rootshifts
go build -o rootshift ./cmd/rootshift && ./rootshift --version
```

## The Gno-specific problem

A realm upgrade is a state migration. On the pinned runtime
(`v1.8.0-rc.1`), redeploying at an existing path re-runs `init()` and can
reset state while deposits behave non-obviously; cross-version migrations
move records between schemas where one dropped entry corrupts funds or
queues. Unit tests don't check *all state survived, in order, within
storage budget*. ROOTSHIFT does — by executing the real migration locally
and comparing before/after independently. See [Core Concepts](/concepts).

## One real demo (60 seconds to first verdict)

```bash
bash scripts/judge-demo.sh
# Demo 1 — healthy migration      → WARN  (exit 0, 16/16 invariants pass)
# Demo 2 — dropped withdrawal     → BLOCK (exit 2, INV-pending-count FAIL)
# Demo 3 — balance corruption     → BLOCK (exit 2, INV-balance-conservation FAIL)
# Demo 4 — fixed migration        → WARN  (exit 0)
```

No wallet, signing, production data, or public-chain writes — ever.
Supported runtime: **Gno `v1.8.0-rc.1`** only (see
[Compatibility](/compatibility)). **Prerelease `v0.0.0-rc.1` published** — download verified assets or build from
source or use a checksum-verified binary supplied through a maintainer-authorized channel ([Installation](/installation)).
