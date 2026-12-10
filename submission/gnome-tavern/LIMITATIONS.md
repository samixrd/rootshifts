# Limitations (submission-accurate)

- **Runtime:** rehearsal verified only on Gno `v1.8.0-rc.1`. Live Onyx
  currently reports `v1.8.1-rc.1`: inspection tested live; rehearsal on
  that runtime is **not** claimed.
- **Proofs:** VM module queries return no app-hash proofs →
  `APP_HASH_VERIFIED` requires an external verifier (not shipped).
- **Snapshots:** bounded to discovered, supported references; `PARTIAL`
  is common on real realms and is reported, not hidden.
- **Semantics:** invariants evaluate your declared export function;
  ROOTSHIFT does not infer arbitrary business logic from object graphs.
- **Same-path redeploy:** staging backend reconstructs via genesis replay;
  gnokey backend performs the literal redeploy (pinned-runtime reset
  semantics apply).
- **Specimen deployment:** pending owner-controlled testnet key +
  faucet funds + same-day CLA/network check
  (`examples/testnet-showcase/DEPLOY.md`). Not yet deployed; no tx exists
  to cite.
- **Releases:** no binary release/tag published at submission time unless
  the linked prerelease below exists; website deployed only if the
  linked Pages URL resolves.
- **Video:** script/shotlist/narration/captions prepared; the recording
  itself is the owner's final step (no fabricated video).
