# ROOTSHIFT GitHub Action

Composite action in `action/` — the same code path as the local CLI, with
checksum-verified binary installation and exact exit-code propagation.

## Usage

```yaml
- uses: samixrd/rootshifts/action@v0.0.0-rc.1
  with:
    version: v0.0.0-rc.1          # pinned release tag (never "latest")
    command: gate            # gate | check | rehearse | inspect | verify
    config-path: rootshift.yaml
    output-dir: .rootshift/gate
    upload-artifact: "true"
    artifact-name: rootshift-evidence
```

Outputs: `decision` (ALLOW/WARN/BLOCK/INCOMPLETE), `exit-code` (exact CLI
code), `binary`. The job fails with the propagated code: `2` for BLOCK,
`3` for INCOMPLETE, `1` for config/runtime errors — so a defective migration
fails CI visibly while its evidence artifact is still uploaded.

## How it works

1. Validates `command` against the allowlist.
2. Installs the binary:
   - **Release mode** (`version`): downloads
     `rootshift_<os>_<arch>.tar.gz` + `checksums.txt` from the pinned GitHub
     release, verifies SHA-256 against `checksums.txt`, and refuses to run
     on mismatch. Mutable `latest` is rejected.
   - **Local test mode** (`binary-path`): copies a prebuilt binary (e.g.
     built from source in the same job); when `binary-sha256` is supplied it
     is verified and a mismatch blocks execution.
3. For `rehearse`, or `gate` when the config contains a `rehearsal:` section:
   installs the checksum-verified pinned Gno `v1.8.0-rc.1` toolchain
   (gnodev/gnokey/linux + source at the pinned commit) — or uses explicit
   `gno-root`/`gnodev-path`/`gnokey-path` inputs. Linux runners only for
   auto-install; other platforms must supply inputs.
4. Runs the CLI, captures `exit_code` + `decision` (from `report.json`),
   uploads the output directory (optional), then exits with the CLI code.

Supported binary platforms: `linux/amd64`, `linux/arm64`, `darwin/amd64`,
`darwin/arm64`, `windows/amd64`. Unsupported OS/arch combinations fail with a
clear error before anything executes.

## Local testing of the Action itself

`scripts/test-action-local.sh` exercises installer checksum accept/reject,
unsupported-arch rejection, and CLI exit codes (valid `0`, defect `2`,
missing config `1`, incomplete `3`) without GitHub. In CI,
`.github/workflows/action-fixture.yml` runs that script and a composite
`uses: ./action` smoke run. No live Onyx access is required for ordinary CI:
rehearsal uses local pinned fixtures only.

## Security notes

- TLS is never disabled; downloads are HTTPS with retries and timeouts.
- No environment/secret dumping; the action never prints `env`.
- Evidence artifacts are the CLI's secret-scanned bundles only.
- Ordinary branch pushes never publish releases; binaries come only from
  explicit version tags via GoReleaser drafts (see
  `.github/workflows/release.yml`).
