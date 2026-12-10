# Compatibility

## Gno runtime

| Gno version | Status |
|---|---|
| `v1.8.0-rc.1` @ `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730` | ✅ **Verified rehearsal baseline** — all dogfood, demo, and integration results in this doc set |
| Live Onyx inspection (`build_version v1.8.1-rc.1`, observed 2026-12-09) | ⚠️ **Inspection tested live** (`inspect`/`check` against `gno.land/r/gnoland/wugnot`: WARN, PARTIAL snapshot, RPC_OBSERVED) — rehearsal on that runtime is **not** verified and is not claimed |
| Any other version | ❓ Untested — do not assume flags/query shapes/genesis formats carry over |

Runtime-version mismatches against `network.gno_version` surface as
findings (`RS-RUNTIME-001`), never silent passes.

## Platforms (verification performed)

| Environment | Build | CLI commands | Real rehearsal | CI Action |
|---|---|---|---|---|
| Windows 11 + PowerShell | ✅ `go build` | ✅ version/init/errors; gate INCOMPLETE path ✅ | via WSL2 toolchain (`judge-demo.ps1` delegates) | Linux/macOS runners recommended |
| Clean Linux (WSL2 Ubuntu, fresh checkout) | ✅ | ✅ all commands | ✅ staging + gnokey backends | ✅ fixture tests |
| GitHub Actions (ubuntu) | ✅ | ✅ | ✅ pinned toolchain auto-install | ✅ `action-fixture` workflow |
| macOS (arm64 binary) | ✅ cross-compile verified | binary published via GoReleaser config | needs explicit Gno inputs in Action | ✅ binary target |

## Known runtime behaviors (pinned version, qualified)

- VM queries (`vm/qpkg_json` etc.) return height `0`, `Proof: null`.
- Same-path redeploy of a private realm resets state (Phase 1 verified);
  deposits are not simply refunded.
- `-add-account` amounts are coin expressions (`…ugnot`); genesis `MsgCall`
  sends must be empty (not `0ugnot`).

When in doubt, run the [Judge Guide](/judge-guide) on your exact toolchain
and compare `report.md` findings.
