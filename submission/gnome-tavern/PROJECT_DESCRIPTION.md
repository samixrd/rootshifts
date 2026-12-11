# ROOTSHIFT — Gnome Tavern Submission Description

## One-line summary

ROOTSHIFT rehearses Gno realm upgrades locally, verifies migration
invariants against independently captured before/after state, and blocks
unsafe releases before deployment — with checksummed evidence.

## The problem

Gno realms are persistent state plus code. Upgrading means state must
survive a code change, and on the pinned runtime redeployment can reset
state, migrations can drop or duplicate records, reordered queues corrupt
workflows, and storage deposits spike silently. Unit tests exercise
functions; they do not prove that *all* pre-upgrade state survived *this*
migration intact, in order, within budget.

## The solution

A Go CLI (`init`/`inspect`/`check`/`rehearse`/`gate`/`verify`) plus a
composite GitHub Action:

- **Inspect** — bounded, read-only snapshot traversal with explicit
  coverage/omission reporting (never claimed as universal completeness).
- **Analyze** — deterministic preflight rules (coverage, height binding,
  proof availability, runtime compatibility, redeploy risk, storage).
- **Rehearse** — the developer's Gno-native migration entrypoint executes
  in a disposable loopback-only local Gno VM against seeded state;
  before/after semantic state and storage/deposit are captured
  independently.
- **Verify invariants** — conservation (exact integer arithmetic), counts,
  unique IDs, reference integrity, ordering, bounds, snapshot equality,
  storage-delta budgets.
- **Gate** — one evidence-backed decision (`ALLOW`/`WARN`/`BLOCK`/
  `INCOMPLETE`) with stable CI exit codes and SHA-256-sealed reports.

## Gno component

`examples/testnet-showcase/` contains a synthetic migration specimen
(v1 source realm with deterministic init-seeded accounts/pending
withdrawals; v2 rehearsal target with a one-time `ImportState`). It is a
demonstration fixture for the tool — not a token, wallet, or financial
product. Local rehearsal of the specimen is fully verified
(`LOCAL_REPLAY_VERIFIED`); live Onyx inspection with the CLI is verified
against a real realm (`RPC_OBSERVED`). Testnet deployment of the specimen itself is complete:
https://onyx.testnets.gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen
(tx `Loer5QLrSnsWJ69th9Eqq9oBeEH64ILOO/yw9OMprdE=`, height 1754720) — see `examples/testnet-showcase/DEPLOY.md`.

## Links

- Repository: https://github.com/samixrd/rootshifts
- Documentation site: https://samixrd.github.io/rootshifts/
- Release: https://github.com/samixrd/rootshifts/releases/tag/v0.0.0-rc.1 (prerelease)
- Demo video: `demo.mp4` in this directory (2:23, rendered from captured
  live terminal sessions — outputs unedited). Public video URL pending
  owner upload.

## Honest limitations

Verified runtime is Gno `v1.8.0-rc.1` for rehearsal; live Onyx currently
reports `v1.8.1-rc.1` (inspection tested, rehearsal not claimed there).
VM queries carry no app-hash proofs. No adoption/user claims are made.
