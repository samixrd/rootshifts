# Deploying the Specimen to Onyx Testnet (owner-gated)

**Status: NOT YET DEPLOYED.** Deployment requires a dedicated testnet-only
key controlled by the repository owner, sufficient faucet balance, and a
final CLA/network check at broadcast time. No key material exists in this
environment (`gnokey list` shows no pre-existing testnet key), so the
signing/broadcast step is intentionally pending the owner — see
“Required owner action” below. Everything else (compile, lint, tests,
local rehearsal, cost estimation) is complete and reproducible.

## Prerequisites (owner)

1. Dedicated **testnet-only** gnokey key (never a mainnet/production key):
   `gnokey add <name> -remote https://rpc.onyx.testnets.gno.land:443`
2. Fund it from the official faucet: https://faucet.gno.land (select Onyx).
3. Confirm deployer address `g1…` from `gnokey list`.
4. CLA check: official Gno docs state contributors must sign the CLA
   before deploying and that it is “currently off on every network” —
   **verify current status at deploy time**; do not sign on anyone's behalf
   without explicit owner approval.

## Prepare the package

1. In `v1/gnomod.toml`, replace the module line with the address-based path:

   ```toml
   module = "gno.land/r/<DEPLOYER_ADDRESS>/rootshift/migrationspecimen"
   ```

   The package name (`migrationspecimen`) already matches the final path
   segment — no source changes needed.
2. Re-run `(cd v1 && gno fmt . && gno lint . && gno test .)`.
3. Update `rootshift.testnet.yaml`: replace the placeholder address in
   `realm.package_path` with the same path.

## Estimate cost (before broadcasting)

Simulate first — do not broadcast blind:

```bash
gnokey maketx addpkg -dry-run …   # or use the simulate flag supported by your gnokey version
```

Record the simulated storage deposit + gas fee and set an explicit
`-max-deposit` (the local rehearsal measured ~13.4 KB persisted state for
v2; v1 is comparable — treat simulation output, not this note, as the
authoritative estimate). Abort if the deposit cap cannot be bounded or
balance is insufficient.

## Deploy (testnet only)

```bash
gnokey maketx addpkg -remote https://rpc.onyx.testnets.gno.land:443 \
  -chainid onyx-1 -pkgpath gno.land/r/<DEPLOYER_ADDRESS>/rootshift/migrationspecimen \
  -pkgdir examples/testnet-showcase/v1 -gas-fee <estimate>ugnot -max-deposit <cap>ugnot \
  <key-name>
gnokey sign -tx-path <txfile> … && gnokey broadcast -remote https://rpc.onyx.testnets.gno.land:443 <txfile>
```

(Exact flags per `gnokey maketx addpkg --help` of the installed pinned
toolchain at deploy time.)

## Post-deploy verification

1. Record tx hash + block height from the broadcast result.
2. Open `https://onyx.testnets.gno.land/r/<DEPLOYER_ADDRESS>/rootshift/migrationspecimen`
   and confirm `Render("")` output.
3. Inspect with ROOTSHIFT (read-only):

   ```bash
   rootshift inspect --config examples/testnet-showcase/rootshift.testnet.yaml --output .rootshift/specimen-live
   rootshift check   --config examples/testnet-showcase/rootshift.testnet.yaml --output .rootshift/specimen-live-check
   ```

   Expect `RPC_OBSERVED` evidence; note live `build_version` may differ
   from ROOTSHIFT's verified rehearsal baseline (`v1.8.0-rc.1`) and the
   runtime rule reports that honestly.
4. Fill the deployed path/URL/tx/hash/height into this file and the
   website Testnet Specimen page, then commit as a docs-only change.

## Required owner action (single blocker)

Provide/confirm a **dedicated testnet-only key** (name or address +
funded balance) and approve the deployment transaction + any CLA step.
Do not share mnemonics or passwords. Once provided, deployment is a
~5-minute mechanical step; all code and checks are ready.

## Limitations

- Testnet packages cannot be undeployed; a redeploy at the same private
  path resets state (there is no state to lose here — init seeds it).
- Live runtime ≠ rehearsal baseline (see above); inspection is supported,
  rehearsal remains pinned-local.
