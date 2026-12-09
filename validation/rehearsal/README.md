# Local migration rehearsal fixture

This fixture demonstrates a deliberately narrow application migration; it is
not a generic Gno snapshotter, proof verifier, or production migration engine.
The source `v0` Gno realm initializes fixture state. `gnokey query vm/qeval_json`
reads its `Snapshot()` result independently. A deterministic Go adapter parses
that response and generates an unsigned genesis-replay call; Go itself does
not mutate Gno realm state.

`gnodev staging` executes the target realm's Gno `ImportState` call from
`-txs-file` during local genesis replay. The harness then independently queries
the target `Snapshot()` and compares the observed values with the source in Go.
This is a real local Gno VM state transition, but not a signed, broadcast, or
post-start transaction. The target receives state in a separate package path,
so this does not test same-path redeployment.

The source fixture contains three pending items in the deterministic order
`invoice-1`, `invoice-2`, `invoice-3`, with distinct values 11, 19, and 23.
The harness runs three separate disposable target replays:

1. The valid target must pass schema, participant identity/balance, pending
   identity/value, pending order, counter/sequence, and treasury/reserve
   invariants.
2. The reordered target swaps the first two items before generating the
   `ImportState` call. After Gno imports it and the target is independently
   queried, identity/value must pass and `pending_order_preserved` must fail;
   the report includes expected and observed ID sequences.
3. The corrupted target increments the first pending value. Gno imports it and
   the independent query must show the changed target; only
   `pending_identity_and_value` is expected to fail.

Each negative result is an expected verifier failure, not an import failure.
This tests invariant detection, not automatic rollback; each throwaway node is
discarded.

## Run in the pinned Linux Codespace

1. Verify the toolchain:

   ```sh
   bash scripts/verify-environment.sh
   ```

2. Obtain the exact Gno source used by the pinned tools, if it is not already
   available:

   ```sh
   git clone --depth 1 --branch v1.8.0-rc.1 \
     https://github.com/gnolang/gno.git /tmp/rootshift-gno-v1.8.0-rc1
   ```

3. Run the offline adapter tests and local-node rehearsal:

   ```sh
   go test ./validation/rehearsal -count=1 -v
   GNO_ROOT=/tmp/rootshift-gno-v1.8.0-rc1 bash validation/rehearsal/run.sh
   ```

The script requires the source checkout commit
`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`. It binds the RPC node only to
`127.0.0.1:26657`, disables the web server and unsafe API, skips examples, and
does not configure any remote RPC. It passes an empty keybase home and
adds only the public `devtest` address explicitly. The transaction has a
separate public test caller, which pinned `gnodev` auto-premines from the
genesis transaction; no keybase or private key is loaded. The script stops if
a startup log contains a mnemonic. Transaction files have empty signatures
and are replayed only as local genesis transactions; the harness never signs
or broadcasts them.

gnodev creates its own disposable local validator identity as part of running
a node. This is not a wallet identity and is not supplied to the adapter. The
node process and temporary workspace are stopped/removed by the harness.

Each run refuses to reuse an existing UTC-named evidence directory and writes
local query responses, startup logs, and separate valid, reordered, and
corrupted invariant reports under `validation/evidence/rehearsal/` by default.
These are local VM observations at genesis height, not historical-height
evidence or cryptographic proofs.
