# Provenance

This repository is the public source release of ROOTSHIFT, prepared from a
sanitized source export of the project's private development repository.

- Original private source baseline commit:
  `029d531e29f2fb3031173556ac7dc16cff38b922`
- Public export preparation date: 2026-12-09
- License: Apache License 2.0 (`LICENSE`, SPDX `Apache-2.0`)
- Verified compatibility baseline: Gno `v1.8.0-rc.1`
  (commit `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`)

Notes:

- This repository starts with a fresh Git history. It does not contain the
  private development history, branches, or internal validation captures.
- The Go module path is `github.com/samixrd/rootshifts` (renamed from the
  private development path for public distribution; no functional change).
- Release binaries are not committed to this repository; they are produced
  from tagged commits via `.goreleaser.yaml` when a release is published.
- Verification performed on this exact tree before publication: `go vet`,
  full `go test ./...`, cross-platform builds via GoReleaser configuration,
  the local judge demo (`scripts/judge-demo.sh`) against the pinned Gno
  runtime, secret scanning, and the VitePress documentation build.
