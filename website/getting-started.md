# Getting Started

ROOTSHIFT is a release-safety gate for Gno.land realms. This page is the
complete first-run workflow; every command shown is the actual CLI.

## The workflow in five steps

```bash
rootshift init        # generate rootshift.yaml (realm from gnomod.toml or --realm)
# edit rootshift.yaml: network, snapshot budgets, invariants, rehearsal section
rootshift inspect     # read-only bounded snapshot + coverage metadata
rootshift check       # deterministic preflight risks + canonical report
rootshift gate        # inspect + check + local migration rehearsal → one decision
# ...deploy your realm...
rootshift verify --expected .rootshift/gate/report.json   # read-only post-deploy check
```

| Command | Live-chain writes? | Local writes |
|---|---|---|
| `inspect` | never (read-only RPC) | evidence dir only |
| `check` | never | evidence dir only |
| `rehearse` | never (disposable loopback node) | temp workspace + evidence dir |
| `gate` | never | evidence dir (+ rehearsal temp) |
| `verify` | never | evidence dir only |

## Decisions and exit codes

| Decision | Exit | Meaning |
|---|---|---|
| `ALLOW` | 0 | all mandatory checks passed on captured evidence |
| `WARN` | 0 | proceed, read the findings (WARN ≠ ALLOW, always labeled) |
| `BLOCK` | 2 | policy or mandatory invariant failed — do not release |
| `INCOMPLETE` | 3 | required evidence unavailable — not a pass |
| (error) | 1 | config / runtime / transport / internal error |

## Where to next

- [Installation](/installation) — source build, release binaries, pinned Gno toolchain.
- [Quick Start](/quick-start) — fastest path to a first gate verdict.
- [Judge Guide](/judge-guide) — reproduce everything from a clean checkout.
- [Migration Tutorial](/migration-tutorial) — the vault v1→v2 walkthrough.
