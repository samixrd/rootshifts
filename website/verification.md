# Verification

What you can independently verify, and what remains unverified. Full
detail: `docs/VERIFICATION.md` in the repository.

## Reproduce it

```bash
git clone https://github.com/samixrd/rootshifts.git && cd rootshifts
go build -o rootshift ./cmd/rootshift && ./rootshift --version
go test -count=1 ./...                 # offline unit/fixture tests
bash scripts/judge-demo.sh             # real pinned-runtime demo (needs GNOROOT/GNODEV_BIN)
```

Expected: healthy `WARN`/exit 0 · lost-record `BLOCK`/exit 2 ·
balance-corruption `BLOCK`/exit 2 · fixed `WARN`/exit 0, with
checksum-verified bundles under `.rootshift/judge-demo/`.

## Evidence kinds

- **Unit tests** — config, analyzer, invariants, CLI mapping over captured
  JSON. No Gno execution.
- **Local runtime** — judge demo executes real realms in a loopback
  `gnodev` (`LOCAL_REPLAY_VERIFIED`). Local proof, not live-chain proof.
- **RPC observations** — `inspect`/`check`/`verify` reads
  (`RPC_OBSERVED`); VM queries on `v1.8.0-rc.1` carry no app-hash proofs,
  and `APP_HASH_VERIFIED` requires an independent verifier this build
  does not supply.

## Not verified (explicit)

Other Gno versions · live-chain behavior beyond read-only observation ·
universal snapshot completeness · production storage costs · published
binary releases/tags (none exist) · deployed website (not deployed).
