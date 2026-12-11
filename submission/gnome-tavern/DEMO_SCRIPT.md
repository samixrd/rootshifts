# Demo Script — 60 seconds (record this, edit with Claude/your editor)

Narration text: `VIDEO_NARRATION.md` (teleprompter format).
Captions: `CAPTIONS.srt`. Shots: `VIDEO_SHOTLIST.md`.

## One-minute flow

| Time | Screen | Command / action | Say |
|---|---|---|---|
| 0:00 | gnoweb specimen page | open https://onyx.testnets.gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen | Problem hook |
| 0:08 | terminal | `gnokey query vm/qeval_json -remote https://rpc.onyx.testnets.gno.land:443 -data "gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen.Snapshot()"` | "actual state, read-only" |
| 0:20 | terminal | `rootshift inspect --config examples/testnet-showcase/rootshift.testnet.yaml` | RPC_OBSERVED, bounded, no proof claimed |
| 0:32 | terminal | `rootshift gate --config examples/testnet-showcase/rootshift.yaml` | rehearsal healthy → WARN/0 |
| 0:47 | terminal | `rootshift gate --config /tmp/spec-defect.yaml` | defect → BLOCK/2, expected 24 got 23 |
| 0:57 | repo page | show github.com/samixrd/rootshifts | close line |

`/tmp/spec-defect.yaml` = specimen config with target swapped to
`examples/testnet-showcase/v2-defect-lost` (one-line sed, shown on
screen if time allows, else prepared before recording — say so honestly
if prepared).

## How a developer uses ROOTSHIFT (show this flow, don't just describe it)

1. Download the prerelease binary (checksum-verify) or `go build`.
2. `rootshift init` in your realm project (derives from `gnomod.toml`).
3. Edit `rootshift.yaml`: your RPC, budgets, invariants, rehearsal section
   (source/target paths + your migration entrypoint + `Snapshot()` export).
4. `rootshift gate` locally → read `report.md`.
5. Add the GitHub Action (`uses: samixrd/rootshifts/action@v0.0.0-rc.1`)
   so the same gate blocks bad releases in CI.
6. After deploying, `rootshift verify --expected .rootshift/gate/report.json`.

Prerequisite friction is real and shown honestly: rehearsal needs the
pinned Gno toolchain (`scripts/bootstrap-gno.sh` + `GNOROOT`); the demo
script checks and names the remedy instead of failing obscurely.
