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

```text
Developer machine / CI runner
  → rootshift CLI (cmd/rootshift: thin orchestration, no second engine)
  → Configuration validation        (internal/config: schema + semantics)
  → Read-only chain RPC client      (internal/chain: status + ABCI queries)
  → Bounded snapshot collection     (internal/snapshot: qpkg/qobject/qtype BFS)
  → Deterministic analyzer          (internal/analyzer: RS-* rules + policy)
  → Isolated migration rehearsal    (internal/rehearsal: loopback gnodev)
  → Invariant evaluation            (internal/invariants: exact-integer checks)
  → Evidence report + manifest      (internal/report: canonical JSON/Markdown)
  → Policy decision + exit code     (0 ALLOW/WARN · 1 error · 2 BLOCK · 3 INCOMPLETE)
```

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
