# Remote Development Environment

ROOTSHIFT's managed Linux development environment targets GitHub Codespaces.
It is a toolchain setup only: opening the container does not start `gnodev`,
query Onyx, create a wallet, sign a transaction, or broadcast anything.

## Pinned environment

| Component | Pin | Verification source |
|---|---|---|
| Base image | `mcr.microsoft.com/devcontainers/base:ubuntu-24.04@sha256:d94c97dd9cacf183d0a6fd12a8e87b526e9e928307674ae9c94139139c0c6eae` | MCR OCI manifest; Linux amd64 and arm64 manifests were present |
| Go | `1.26.5` | Official Go download metadata at <https://go.dev/dl/?mode=json&include=all>; the bootstrap checks the platform-specific archive SHA-256 before extraction |
| Gno tools | `v1.8.0-rc.1` | [Official Gno release](https://github.com/gnolang/gno/releases/tag/v1.8.0-rc.1), commit `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`, and its [CHECKSUMS.txt](https://github.com/gnolang/gno/releases/download/v1.8.0-rc.1/CHECKSUMS.txt) |

The Gno release checksum values embedded in `scripts/bootstrap-gno.sh` and
`scripts/verify-environment.sh` are:

| Tool | Linux amd64 SHA-256 | Linux arm64 SHA-256 |
|---|---|---|
| `gno` | `3bd1ba8771eee682d3cb82b079c5bc464345efbfcbf85cbd0d3e8b0e10659c4c` | `6b26a0888dddbcea1219c4430f5a62645e887c51205f48c265f91cc0f895995a` |
| `gnokey` | `cd66b953213e3f7a1c8d62282769aa94bddc6cceb98ddf35c87e3d5e398b57b2` | `f2f0c77f291fffdd601834edc2ea6ec895f1813e9ab5b1c64690172e81f26af9` |
| `gnodev` | `9c84301475adf5aaf6b58b5c45ea1a3b0b879e2dd39d9dbb4b88dcb076916b09` | `f20b216c1ce7bddb00600a2915cea61742a049ddd657fa9d6bbacac4a081333f` |

The Go archive SHA-256 values come from the official Go download metadata:

| Go archive | SHA-256 |
|---|---|
| `go1.26.5.linux-amd64.tar.gz` | `5c2c3b16caefa1d968a94c1daca04a7ca301a496d9b086e17ad77bb81393f053` |
| `go1.26.5.linux-arm64.tar.gz` | `fe4789e92b1f33358680864bbe8704289e7bb5fc207d80623c308935bd696d49` |

The pinned base image contains the Linux shell and basic utilities. Go and the
three Gno executables are downloaded by the bootstrap script into
`~/.local/opt` and `~/.local/bin`; an existing unexpected binary is never
silently replaced. The scripts use HTTPS, bounded download timeouts, and
checksum checks before installing any downloaded executable. For Go, the
bootstrap also records the binary hash derived from the verified archive;
verification checks that hash before executing Go.

## Use in Codespaces

1. Push or otherwise make this repository available to GitHub Codespaces.
2. Create a Codespace from the repository. The `.devcontainer/devcontainer.json`
   selects the pinned image and runs `scripts/bootstrap-gno.sh` after creation.
3. On subsequent starts, `scripts/verify-environment.sh` checks the pinned
   versions and checksums.
4. To repeat the checks manually:

   ```sh
   bash scripts/verify-environment.sh
   go version
   gno version
   gnokey version
   gnodev --help
   ```

The bootstrap can be rerun safely:

```sh
bash scripts/bootstrap-gno.sh
```

It fails rather than replacing an unexpected tool already installed at its
target path. The `gnodev --help` invocation is informational; no local node is
started. No forwarded ports are configured.

## Security and network boundaries

- The container has no configured Onyx RPC endpoint and performs no Onyx
  requests. Keep Phase 1 local rehearsal separate from Onyx.
- No wallet, private key, mnemonic, signing credential, or GitHub token is
  requested, stored, or passed by these scripts.
- `gnokey` is only checked with its `version` command. The setup does not invoke
  transaction or signing commands.
- `gnodev` is only checked with `--help`; it is not started automatically.
- No privileged container capabilities, Docker socket mount, host system
  changes, or extra port forwarding are configured.
- The image digest pins the base image contents. Go and Gno binaries are pinned
  independently by exact version and SHA-256.

## Verification status and manual steps

A Codespace was created for `samixrd/rootshifts` and verified on 2026-12-02:

| Property | Observed value |
|---|---|
| Codespace | `rootshift-phase1-recovery-pinned-45577576r5xfqq4g` |
| State / machine | Available during validation; stopped after delivery (not deleted) / `basicLinux32gb` |
| Checkout | `rootshift/phase1-recovery`, initially at `377290082932d98f12cdddcca4a621ae0dddb63a`; fast-forwarded to the final PR head before shutdown |
| Devcontainer | `.devcontainer/devcontainer.json`; Ubuntu 24.04.3 LTS, Linux `x86_64` |
| Go | `go1.26.5 linux/amd64`, `/home/vscode/.local/opt/go1.26.5/bin/go` |
| Gno tools | `v1.8.0-rc.1` at `/home/vscode/.local/bin/{gno,gnokey,gnodev}` |
| Lifecycle commands | `postCreateCommand` ran `bash scripts/bootstrap-gno.sh`; `postStartCommand` ran `bash scripts/verify-environment.sh` |
| Verification script | `bash scripts/verify-environment.sh`; exit 0 |
| Billing metadata | Billable owner `samixrd`; idle timeout 30 minutes; retention 30 days |

The final rehearsal capture records repository HEAD
`377290082932d98f12cdddcca4a621ae0dddb63a`, before the validation runner
files were committed in the later PR head. Although this Codespace was
subsequently recorded as fast-forwarded, the capture does not include runner
source hashes or a clean-worktree record. Treat the captured run as preserved
historical evidence, not as a clean-checkout run bound to the exact PR head.

`go env` returned `GOROOT=/home/vscode/.local/opt/go1.26.5`,
`GOPATH=/home/vscode/go`, and `GOPROXY=https://proxy.golang.org,direct`.
The verifier confirmed the pinned Gno executable SHA-256 values listed above.
The installed Go executable hash was
`8da5fd321795754b994c64e3eb8a5a14ff47bd285559a7e876f3c79abafc67f9`; its
verified archive hash is the official amd64 value in the table above. Direct
`gno version` and `gnokey version` both exited 0. `gno --help` and
`gnokey --help` printed usage and exited 1; `gnodev --help` exited 0.

The retained Codespaces creation log at
`/workspaces/.codespaces/.persistedshare/creation.log` confirms that the
post-create bootstrap verified the Go archive and all three Gno tool hashes,
installed Go `1.26.5` and Gno `v1.8.0-rc.1`, and ran the environment verifier.
It then records the post-start verifier and a final devcontainer process exit
code of `0`. This is direct lifecycle evidence, not an inference from the
installed binaries. `gh codespace logs` itself still exits **1** with
`Permission denied (publickey,password)`; the retained log was inspected
through an authenticated Codespace SSH command. Noninteractive SSH does not
inherit the devcontainer PATH or workspace directory; set the documented
paths and change to `/workspaces/rootshift` before running tools over SSH.

The Codespace checkout on `rootshift/phase1-recovery` is the requested branch,
not a mismatch with `main`. It was not switched; the corresponding PR will
target `main`.

The CLI exposed the Codespace billable owner and idle/retention settings, but
not a cost estimate or remaining quota. Check GitHub Codespaces billing and
usage before continued use; no billing confirmation prompt was recorded here.

The final local v0/v1 rehearsal, including independent target queries and a
deliberately failing invariant case, is recorded in
[`validation/evidence/rehearsal/2026-12-01-finalization.json`](../validation/evidence/rehearsal/2026-12-01-finalization.json)
and its raw evidence directory. It remains fixture-specific and does not
establish complete state traversal. A separate disposable VM test against the
exact `v1.8.0-rc.1` source reproduced same-path private-realm state reset
without deposit refund; its output and limitations are indexed in
[`validation/evidence/README.md`](../validation/evidence/README.md). This
source-specific result does not establish deployed Onyx behavior.
Historical Onyx height binding was separately verified narrowly through a
transaction-linked read-only account query; it was not established by this
Codespace setup. See the [Phase 1 validation report](./PHASE_1_VALIDATION.md)
for exact evidence, limits, and gate status. No result is a cryptographic
proof or general guarantee of historical realm-state support.
