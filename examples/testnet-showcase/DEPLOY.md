# Deploying the Specimen to Onyx Testnet (owner-gated)

**Status: DEPLOYED (2026-12-10).**

- Realm: `gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen`
- URL: https://onyx.testnets.gno.land/r/g1wca8u975g3cdc4cm6hnfxty2xhuj2zq898fxjm/rootshift/migrationspecimen
- Tx hash: `Loer5QLrSnsWJ69th9Eqq9oBeEH64ILOO/yw9OMprdE=` (base64 as reported by gnokey; hex `0x2e87abe502eb4a7b1627af6d87d12aabda017841fae082ce3bfcb0f4e329add1`)
- Block height: 1754720 · gas used 6041705 · fee charged 10000000 ugnot (the specified gas-fee cap)
- Observed storage after deployment: 10385 bytes, deposit 1038500 ugnot
- Post-deploy ROOTSHIFT `inspect`/`check`/`verify`: WARN exit 0 (RPC_OBSERVED; snapshot PARTIAL 12 nodes)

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

## Required owner action (completed for the initial deployment)

The owner provided a dedicated testnet-only key for this deployment; it
was used only in a temporary WSL keybase (outside the repository) and
shredded afterward. Any future redeployment requires the owner to
re-supply key access through their own secure channel — never commit,
log, or transmit key material. CLA status was checked against current
Gno docs before broadcast (CLA currently off on every network per
docs.gno.land); no legal agreement was signed by the agent.

## Limitations

- Testnet packages cannot be undeployed; a redeploy at the same private
  path resets state (there is no state to lose here — init seeds it).
- Live runtime ≠ rehearsal baseline (see above); inspection is supported,
  rehearsal remains pinned-local.
