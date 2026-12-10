# ROOTSHIFT

### Gno Release & Migration Safety

**Rehearse Gno realm upgrades, verify state invariants, and block unsafe releases before deployment.**

[Quick Start](#quick-start) · [Local Demo](#reproduce-the-demo) · [Verification](docs/VERIFICATION.md) ·
[CLI Reference](docs/CLI_REFERENCE.md) · [GitHub Action](docs/GITHUB_ACTION.md) ·
[Architecture](#architecture) · [Security](#security) ·
[Documentation](website/README.md)

> Status: public source repository with prerelease
> [`v0.0.0-rc.1`](https://github.com/samixrd/rootshifts/releases/tag/v0.0.0-rc.1)
> (not stable). Build from source or download verified release assets.
> Verified against the pinned
> Gno runtime `v1.8.0-rc.1`. See [Verification](docs/VERIFICATION.md) for
> exactly what has been tested and what has not.

## The problem: Gno upgrades are stateful — and state is easy to lose

A Gno realm is persistent on-chain state plus code. Upgrading it means the
*state* must survive a code change, and on Gno that is genuinely hazardous:

- **Package redeployment can reset state.** On the pinned runtime
  (`v1.8.0-rc.1`), redeploying a package at an existing path re-runs its
  `init()` and resets realm state (Phase 1 demonstrated this locally for
  private realms), while the storage deposit already paid is not simply
  refunded. A "trivial redeploy" can silently wipe balances and queues.
- **Cross-version migrations move data between schemas.** Renamed fields,
  new layouts, new package paths (`.../vault/v1` → `.../vault/v2`) — every
  record must be carried across by migration code, and a single dropped,
  duplicated, reordered, or mis-valued entry corrupts user funds or queues.
- **Storage is metered.** Persistent objects carry storage deposits.
  Migrations can spike storage (and cost) in ways unit tests never measure.
- **Ordinary unit tests don't prove migration safety.** They test functions
  in isolation — not "did *all* pre-upgrade state survive *this* migration,
  in order, with totals conserved, within storage budget?" That requires
  executing the real migration against real seeded state and comparing
  before/after independently. (Runtime-specific observations above are
  qualified to `v1.8.0-rc.1` Phase 1 evidence; ROOTSHIFT re-derives them
  locally for your realm instead of assuming.)

ROOTSHIFT exists to answer, with evidence: *"If I ship this upgrade, will my
users' state still be there — intact, in order, and affordable?"*

## What ROOTSHIFT does

1. **Inspect** — bounded, read-only snapshot of a realm's RPC-visible object
   graph plus storage/deposit observations, with explicit coverage limits
   (what was omitted, unresolved, or unsupported).
2. **Detect release risks** — deterministic preflight analyzer: snapshot
   coverage, height binding, proof availability, runtime compatibility,
   same-path redeploy risk, storage baselines vs budgets.
3. **Rehearse migrations locally** — deploys your source realm in a
   disposable loopback-only Gno node, seeds realistic state, deploys the
   target, executes your declared Gno-native migration entrypoint **inside
   the real Gno VM**, then independently captures source and target state.
4. **Verify invariants and gate releases** — developer-declared invariants
   (balance conservation with exact arithmetic, record counts, unique IDs,
   reference integrity, queue ordering, numeric bounds, snapshot equality,
   storage-delta budgets) decide `ALLOW` / `WARN` / `BLOCK` / `INCOMPLETE`,
   emitted as a canonical, checksummed evidence bundle — locally or in CI.

```text
Developer ─▶ rootshift CLI ─▶ inspect / check ─▶ analyzer ──────────────┐
                │            └▶ rehearse (local gnodev, loopback) ─▶ invariants ─┤
                │            └▶ verify (read-only, post-deploy) ────────┤
                └▶ gate ────────────────────────────────────────────────▼
                                       Evidence report + manifest ─▶ Release decision ─▶ CI exit code
```

The CLI is a thin orchestrator over one Go engine
(`internal/config|chain|snapshot|analyzer|invariants|rehearsal|report`);
the GitHub Action installs the same binary and runs the same commands.
There is no second migration engine anywhere.

## Quick Start

**Prerequisites:** Go matching `go.mod` (1.26.x). For rehearsal/`gate`
phases: pinned `gnodev`/`gnokey` + a Gno `v1.8.0-rc.1` source checkout
(checksum-verified bootstrap in the demo script / [Installation](docs/INSTALLATION.md)).

```bash
git clone https://github.com/samixrd/rootshifts.git && cd rootshifts
go build -o rootshift ./cmd/rootshift
./rootshift --version          # source builds report the exact git commit

mkdir my-realm && cp your-gnomod.toml my-realm/ && cd my-realm
../rootshift init              # derives realm from gnomod.toml → rootshift.yaml
# edit rootshift.yaml (network, snapshot budgets, invariants, rehearsal)

../rootshift inspect           # read-only snapshot evidence
../rootshift check             # deterministic preflight + report
../rootshift gate              # full pipeline → one decision
# …deploy…
../rootshift verify --expected .rootshift/gate/report.json
```

Release binaries (`v0.0.0-rc.1` prerelease) install from GitHub Releases with
SHA-256 verification — see [docs/INSTALLATION.md](docs/INSTALLATION.md)
for Linux/macOS/Windows checksum instructions.

## Reproduce the demo

One command runs the real product against the real pinned runtime —
healthy migration, two defective migrations, and the fixed migration,
asserting exit codes and verifying bundle checksums:

```bash
bash scripts/judge-demo.sh          # Linux/macOS (needs GNOROOT/GNODEV_BIN, see below)
.\scripts\judge-demo.ps1            # Windows PowerShell (delegates to WSL2)
```

Prerequisites (once): `bash scripts/bootstrap-gno.sh` (checksum-verified
pinned binaries) and
`git clone --depth 1 --branch v1.8.0-rc.1 https://github.com/gnolang/gno.git ~/gno-src`,
then `export GNOROOT=$HOME/gno-src GNODEV_BIN=$HOME/.local/bin/gnodev GNOKEY_BIN=$HOME/.local/bin/gnokey`.

Expected:

```text
Demo 1 — healthy migration      → ROOTSHIFT GATE: WARN   (exit 0, all 16 invariants pass)
Demo 2 — dropped withdrawal     → ROOTSHIFT GATE: BLOCK  (exit 2, INV-pending-count FAIL: expected 4, got 3)
Demo 3 — balance corruption     → ROOTSHIFT GATE: BLOCK  (exit 2, INV-balance-conservation FAIL)
Demo 4 — fixed migration        → ROOTSHIFT GATE: WARN   (exit 0)
```

Evidence lands in `.rootshift/judge-demo/{healthy,defect-lost,defect-corrupt,fixed}/`
(`report.json`, `report.md`, invariants, timeline, `SHA256SUMS.txt` — open
`report.md` first). Exit codes everywhere: `0` ALLOW/WARN · `1`
config/runtime/transport error · `2` BLOCK · `3` INCOMPLETE.

## Configuration (minimal real example)

```yaml
schema_version: "1.0"
network: { chain_id: dev, rpc: http://127.0.0.1:26657, gno_version: v1.8.0-rc.1 }
realm:   { package_path: gno.land/r/rootshift/vaultv2, upgrade_mode: new_path_migrate }
snapshot: { max_nodes: 5000, max_depth: 16, timeout_seconds: 60, require_complete: false }
invariants:
  - { id: balances-conserved, kind: conservation, severity: block,
      source_path: "$.accounts[*].balance", target_path: "$.participants[*].balance" }
  - { id: pending-count, kind: count, severity: block,
      source_path: "$.pending", target_path: "$.withdrawals" }
rehearsal:
  upgrade_mode: new_path_migrate
  source:  { package_path: gno.land/r/rootshift/vaultv1, source_dir: examples/rehearsal/vault-v1, query_func: Snapshot }
  target:  { package_path: gno.land/r/rootshift/vaultv2, source_dir: examples/rehearsal/vault-v2, query_func: Snapshot }
  migration:
    adapter: gnodev-staging
    entrypoint: ImportState
    args:
      - "alice=100000,bob=250000,carol=75000"
      - "w-001=alice=5000;w-002=bob=12000;w-003=alice=3000;w-004=carol=9000"
      - "g1treasuryvault0000000000000000000000001"
      - "250"
      - "5"
  runtime: { rpc_host: "127.0.0.1", timeout_seconds: 180, cleanup_on_exit: true }
```

Full schema: [website Configuration Reference](website/configuration.md) ·
[examples/rehearsal/rootshift.yaml](examples/rehearsal/rootshift.yaml).

## Understanding evidence

Every finding carries an evidence class — the difference matters:

- **`APP_HASH_VERIFIED`** — cryptographically verified against an app hash.
  *Not produced by VM module queries on this runtime* (they return no
  proofs); ROOTSHIFT never fakes it.
- **`RPC_OBSERVED`** — read from a node's RPC (live inspection).
- **`LOCAL_REPLAY_VERIFIED`** — produced by executing on your local node
  (rehearsal): real execution, local trust boundary.
- **`UNVERIFIED`** — could not be established. Never treated as PASS.

A `COMPLETE` snapshot means *every discovered, supported reference was
traversed within budget* — not universal realm-state completeness.
Incomplete evidence yields `INCOMPLETE`/`BLOCK`, never `ALLOW`.

## GitHub Action

```yaml
- uses: samixrd/rootshifts/action@v0.0.0-rc.1   # pinned prerelease tag
  with:
    version: v0.0.0-rc.1
    command: gate
    config-path: rootshift.yaml
```

Until a release is published, provision the binary from source (or via the
Action's local `binary-path` test mode) — see
[docs/GITHUB_ACTION.md](docs/GITHUB_ACTION.md). The Action verifies checksums
before executing, installs the pinned Gno toolchain for rehearsals, uploads
evidence artifacts, and fails the job with the CLI's exact exit code
(defective migration ⇒ job failure, exit `2`).

## Limitations (explicit)

- Verified runtime: **Gno `v1.8.0-rc.1` only**; other versions unverified.
- VM queries carry no app-hash proofs ⇒ live evidence caps at `RPC_OBSERVED`.
- Semantic invariants need your realm's declared export (`Snapshot()`-style);
  raw object graphs are reported honestly but can't guess business meaning.
- Same-path redeploy rehearsal: staging backend reconstructs via genesis
  replay; gnokey backend performs the literal redeploy (state resets, your
  migration entrypoint repopulates — by design on this runtime).
- Rehearsal is local evidence, never live-production proof.

## Security

No production signing, broadcasting, wallet/mnemonic handling, or shell
migration commands — anywhere. `inspect`/`check`/`verify` are read-only;
`rehearse` binds `127.0.0.1` only with throwaway local keys; configs reject
secret fields and wallet paths; evidence bundles are secret-scanned and
checksummed. Details: [Security](docs/CLI_REFERENCE.md) ·
[website/security](website/security.md).

## Documentation & contribution

- Developer website (local build): [website/README.md](website/README.md) ·
  Architecture diagram: [website/architecture.md](website/architecture.md) ·
  Testnet specimen: [website/testnet-specimen.md](website/testnet-specimen.md)
- CLI: [docs/CLI_REFERENCE.md](docs/CLI_REFERENCE.md) ·
  Installation: [docs/INSTALLATION.md](docs/INSTALLATION.md) ·
  Demo walkthrough: [docs/END_TO_END_DEMO.md](docs/END_TO_END_DEMO.md)
- Bugs and questions: open a GitHub issue in this repository with the
  command you ran, `--version` output, and the relevant `report.md`
  (redact secrets/local paths). Historical validation material under
  `validation/` is preserved for provenance; the product itself is the Go
  CLI under `cmd/` + `internal/`.

No adoption or certification claims are made — judge the evidence bundles.

## License

Apache License 2.0 (`SPDX: Apache-2.0`) — see [LICENSE](LICENSE).
ROOTSHIFT's own code and documentation are under Apache-2.0; third-party
dependencies keep their own licenses (Go: `gopkg.in/yaml.v3`, MIT/Apache-2.0
dual-licensed module dependency, not vendored; website build tooling:
VitePress/npm packages under their respective MIT/BSD/ISC terms, not
vendored into the source export). The license implies **no** independent
security audit and no compatibility beyond the verified
`v1.8.0-rc.1` baseline.
