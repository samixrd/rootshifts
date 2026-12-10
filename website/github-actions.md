# GitHub Actions

Composite action in `action/` — same binary, same commands, checksum-verified
install, exact exit-code propagation.

## Usage (with a published release)

```yaml
- uses: samixrd/rootshifts/action@v0.0.0-rc.1
  with:
    version: v0.0.0-rc.1            # pinned tag; "latest" is refused
    command: gate              # gate/check/rehearse/inspect/verify
    config-path: rootshift.yaml
    output-dir: .rootshift/gate
    upload-artifact: "true"
    artifact-name: rootshift-evidence
```

Outputs: `decision`, `exit-code`, `binary`. The job fails with the CLI's
exact code (defective migration ⇒ exit `2`), after uploading evidence.

## Usage before any release (source-build provisioning)

Build the binary in an earlier step and pass it via local test mode:

```yaml
- run: go build -o "$RUNNER_TEMP/rootshift" ./cmd/rootshift
- uses: ./action   # or samixrd/rootshifts/action@<commit> once accessible
  with:
    binary-path: ${{ runner.temp }}/rootshift
    binary-sha256: ${{ steps.hash.outputs.sha }}  # recommended; mismatch blocks
    command: gate
```

## How it works

1. Validates the command allowlist; rejects unsupported OS/arch clearly.
2. Release mode: downloads the pinned archive + `checksums.txt`, verifies
   SHA-256, refuses unverified execution. Local mode copies `binary-path`
   (verified if `binary-sha256` given).
3. Rehearsal phases (`rehearse`, or `gate` with a `rehearsal:` section):
   installs the checksum-verified pinned Gno `v1.8.0-rc.1` toolchain on
   Linux, or uses explicit `gno-root`/`gnodev-path`/`gnokey-path` inputs.
4. Runs the CLI, captures `decision` from `report.json`, uploads artifacts,
   propagates the exit code. No env/secret dumping; TLS never disabled.

Supported binary platforms: linux/amd64, linux/arm64, darwin/amd64,
darwin/arm64, windows/amd64. Rehearsal auto-install is Linux-only.

The repository's own `action-fixture` workflow exercises this path
(installer checksum/arch rejection + a real gate run), and
`scripts/test-action-local.sh` reproduces it locally.
