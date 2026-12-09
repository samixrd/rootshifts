# Engine Architecture

ROOTSHIFT is a Go CLI binary. The documentation website you are reading
does **not** host or run the engine — it is static documentation only.

## Where the engine runs

| Context | Where | Chain interaction |
|---|---|---|
| Local developer execution | Installed `rootshift` binary on your machine | `inspect`/`check`/`verify`: read-only RPC to your configured endpoint. `rehearse`/`gate`: disposable **local** Gno node on `127.0.0.1` only |
| CI execution | GitHub Actions runner (composite Action installs the binary) | Identical commands; exit code fails/passes the job; evidence uploaded as artifact |
| Chain interaction | Configured RPC endpoint (`network.rpc`) | HTTP GET `/status`, `/abci_query` only — no signing, no broadcasting, ever |

## Execution flow

```mermaid
flowchart LR
  subgraph DEV["Developer machine"]
    DEVCLI["rootshift CLI<br/>cmd/rootshift"]
  end
  subgraph CI["GitHub Actions runner"]
    ACT["Composite Action<br/>action/action.yml"]
    CICLI["rootshift CLI<br/>(same binary)"]
  end
  subgraph ENG["ROOTSHIFT engine (internal/)"]
    CFG["Config validation<br/>config"]
    CHAIN["Read-only RPC client<br/>chain"]
    AMINO["Amino decoding<br/>amino"]
    SNAP["Bounded snapshot<br/>snapshot"]
    ANA["Deterministic analyzer<br/>analyzer: RS-* + policy"]
    REH["Migration rehearsal<br/>rehearsal"]
    INV["Invariant evaluation<br/>invariants"]
    REP["Report + decision<br/>report + exit code"]
  end
  subgraph EXT["External / local dependencies"]
    RPC["Configured Gno RPC endpoint<br/>read-only queries"]
    TOOL["Pinned Gno tooling<br/>gnodev / gnokey + GNOROOT"]
    LOCAL["Disposable local rehearsal node<br/>127.0.0.1 only"]
    OUT["Evidence output<br/>.rootshift/ + SHA256SUMS"]
  end

  DEVCLI --> CFG
  ACT --> CICLI
  CICLI --> CFG
  CFG --> CHAIN
  CHAIN -->|ABCI responses| AMINO
  AMINO --> SNAP
  SNAP --> ANA
  ANA --> REP
  CFG -.->|rehearse / gate only| REH
  REH --> INV
  INV --> ANA
  REH --> REP
  CHAIN -.->|inspect / check / verify| RPC
  REH -.->|local execution| LOCAL
  TOOL -.->|pinned v1.8.0-rc.1| REH
  REP --> OUT
  REP -->|exit code 0/1/2/3| ACT
```

Where ROOTSHIFT runs: the same Go binary, either on your machine or on a
CI runner via the composite Action — the Action only installs/verifies the
binary, invokes the CLI, uploads artifacts, and propagates the exit code.
Local and CI execution differ only in environment, never in engine logic.

Why two separate paths: remote inspection is read-only observation of a
configured endpoint (`RPC_OBSERVED`, no proofs on this runtime), while
rehearsal is local execution of your migration in a disposable loopback
node (`LOCAL_REPLAY_VERIFIED`). Conflating them would over-claim — a
passing rehearsal never proves live deployment. Reports and evidence are
generated locally by the CLI in every case (canonical JSON/Markdown +
manifest + `SHA256SUMS.txt` under `.rootshift/`); the website hosts none
of this — it is documentation only.

## Per-command dependencies

| Command | Needs network RPC? | Needs local Gno toolchain? | Writes |
|---|---|---|---|
| `init` | no | no | `rootshift.yaml` |
| `inspect` | yes (read-only) | no | evidence dir |
| `check` | yes (read-only) | no | evidence dir |
| `rehearse` | no (loopback only) | **yes**: `gnodev` (+`gnokey` for the gnokey adapter) + `GNOROOT` source checkout, pinned `v1.8.0-rc.1` | temp workspace + evidence dir |
| `gate` | live inspect attempted & recorded | yes when a `rehearsal:` section is configured | evidence dir |
| `verify` | yes (read-only) | no | evidence dir |

Toolchain requirements are preflight-checked: missing binaries/root are a
clean exit `1` with the remedy named, before any run starts.

## Trust boundaries

- Live reads are `RPC_OBSERVED`; VM queries on the pinned runtime return
  no app-hash proofs, so nothing is promoted to `APP_HASH_VERIFIED`.
- Rehearsal evidence is `LOCAL_REPLAY_VERIFIED` — real execution on a
  node you control locally.
- Missing evidence is `UNVERIFIED` and can force `INCOMPLETE`; it never
  becomes a pass. See [Evidence & Trust Model](/evidence-trust) and
  [Security](/security).
