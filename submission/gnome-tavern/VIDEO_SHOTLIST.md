# Video Shotlist

| # | Time | Shot | On-screen content | Notes |
|---|---|---|---|---|
| 1 | 0:00 | Terminal, repo root | `ls examples/testnet-showcase` + v1 Snapshot output | State the problem in narration |
| 2 | 0:20 | Browser (deployed realm Render) or local gnodev web | Realm Render page | If testnet deployment pending: stay in terminal, say so |
| 3 | 0:45 | Terminal | `rootshift inspect` + `check` live output | Point at PARTIAL/coverage + RPC_OBSERVED lines |
| 4 | 1:10 | Terminal | Healthy `gate` run (WARN, exit 0) | Scroll report.md invariants |
| 5 | 1:30 | Terminal | Defect `gate` run (BLOCK, INV-pending-count) | Pause on expected 4 vs got 3 |
| 6 | 1:55 | Terminal | Fixed rerun + `sha256sum -c SHA256SUMS.txt` | Show checksums OK |
| 7 | 2:25 | Browser | GitHub Actions run + artifact download | Green/red runs side by side if available |

Rules: real terminal output only; no fake data overlays; blur nothing
except (none needed — no secrets exist in demo envs); keep each command's
exit line visible.
