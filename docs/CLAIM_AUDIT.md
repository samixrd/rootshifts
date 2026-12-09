# Claim Audit Matrix

Independent audit of public claims against source + reproducible tests
(2026-12-09, branch `docs/claim-truth-audit`, starting commit `01841cc`).
Statuses: **V** verified · **VS** verified-with-scope · **PV** partially
verified · **U** unverified · **F/S** false/stale · **N/A** not applicable.

| ID | Public claim | Location | Status | Evidence | Action taken |
|---|---|---|---|---|---|
| C01 | Six CLI commands work as documented | README, website/cli-reference | V | `cmd/rootshift` help + tests; demo runs | — |
| C02 | Exit codes 0/1/2/3 per contract | README, cli-reference, help | V | `decisionExit` + unit tests + demo exits (0/2) + action tests (0/1/2/3) | — |
| C03 | Healthy demo: WARN, 16/16 invariants, +657B/+65700ugnot | README, judge-guide, demo script | V | Judge demo executed from clean clones (multiple) | — |
| C04 | Lost-record → pending-count FAIL/BLOCK/2 | README, tutorial | V | Demo 2 executed; report inspected | — |
| C05 | Corruption → conservation FAIL/BLOCK/2 | README, tutorial | V | Demo 3 executed | — |
| C06 | Fixed migration returns WARN/0 | README, tutorial | V | Demo 4 executed | — |
| C07 | 9 invariant kinds incl. exact big-int conservation | README, invariants.md | V | Evaluator + unit tests incl. >int64 case | — |
| C08 | Missing evidence ⇒ UNVERIFIED, never PASS | docs, website | V | Evaluator/config tests; gate INCOMPLETE paths | — |
| C09 | Snapshot COMPLETE = bounded discovered+budgeted traversal only | README, concepts, evidence | VS | `internal/snapshot/engine.go` completeness conditions | kept scoped wording |
| C10 | VM queries have no proofs; live cap = RPC_OBSERVED | everywhere | VS | rules.go RS-PROOF; pinned-runtime behavior | kept |
| C11 | APP_HASH_VERIFIED only via independent verifier | evidence-trust | V | Single assignment site `rules.go` proof-verified branch | — |
| C12 | Rehearsal executes Gno-native entrypoint in real VM, loopback, cleanup | rehearsal.md, README | V (per backend) | Integration tests both backends; process manager loopback checks; orphan checks | backend differences kept explicit |
| C13 | Same-path redeploy resets state (private realms, pinned runtime) | README problem, concepts | VS | Phase 1 evidence + RS-REDEPLOY rule scoping | kept qualified wording |
| C14 | Storage delta measured locally, not predicted | invariants, rehearsal | V | qstorage observations; delta arithmetic tests; demo values | kept |
| C15 | No signing/broadcast/wallet/shell-migration paths | security.md, README | V | Chain client GET-only; 2 fixed-arg exec sites; config rejects secrets/shell adapters (tests) | wording already scoped to reviewed paths |
| C16 | Action verifies checksums, pins version, propagates exits, uploads artifacts | github-actions.md | V | `action/scripts/*` + local tests + live CI runs (success) | — |
| C17 | Apache-2.0 license; third-party boundaries | LICENSE, license.md | V | Canonical text hash `cfc7749b…`; yaml.v3 dual MIT/Apache; npm inventory | — |
| C18 | "Status … on branch rootshift/judge-readiness" | README:13 | **F/S** | branch is private-era & stale | **Removed**; replaced with public status |
| C19 | pilot/ links (DISTRIBUTION, ISSUE_TEMPLATE, PILOT_GUIDE) | README:16,214,216; website ×3 | **F/S** | `pilot/` absent from public tree (404 links) | **Removed**; replaced with issues guidance |
| C20 | `cd rootshift` after cloning rootshifts | README:83 + 4 more | **F/S** | Default clone dir is `rootshifts` | **Fixed** (5 sites) |
| C21 | README config example is runnable | README config block | **PV→V** | args were elided (`"alice=100000,…"`) | **Fixed**: real args + validator regression test |
| C22 | `.\scripts\judge-demo.ps1` command | README:110 | V | Executed on Windows (delegates to WSL, PASS) | — (suspicion unfounded) |
| C23 | Platform support linux/windows arm64/darwin | compatibility.md | VS | linux/windows runtime-tested; arm64/darwin compile-only (stated) | kept scoped |
| C24 | "canonical hash reproducible" (demo docs) | END_TO_END_DEMO | **PV** | Hash binds observed heights; demo prints NOTE on variance | **Narrowed** wording |
| C25 | Private branch/PR references in historical docs | docs/PHASE_1_* etc. | N/A | Historical record, accurate as provenance | kept (history, not product claims) |
| C26 | Tool-version strings mention internal stage names | cmd/internal constants | N/A | Provenance labels only, no capability claim | kept |
| C27 | Marketing vocabulary scan | whole tree | V | Only hit: `mu.Unlock()` false positive | — |
| C28 | Binary release/tags exist | README/docs | **F/S if implied** | `gh release list` empty; no tags | Status text now explicit: none published |
| C29 | Website deployed at a URL | website/footer | U | No deployment performed; no URL claimed | kept unstated; no homepageUrl set |
| C30 | Other Gno versions supported | compat | U | Only v1.8.0-rc.1 verified | explicitly unverified everywhere |

Tally (recounted programmatically from the 30 table rows, 2026-12-09):
V=16 · VS=4 · PV=2 (both corrected) · F/S=4 (all corrected) · U=2
(explicitly disclaimed) · N/A=2 — total 30 classified claims. The two N/A
rows group 24 historical-reference grep hits (19 branch-name + 5 PR
references in historical documents and provenance strings); those hits are
not independent product claims and are not counted individually above.
(An earlier summary overcounted VERIFIED as 18; corrected here.)
