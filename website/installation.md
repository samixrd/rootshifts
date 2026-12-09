# Installation

ROOTSHIFT verifies against **Gno `v1.8.0-rc.1` only** (commit
`fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`). No public release is published
yet: judges build from source; pilot participants may instead receive a
checksum-verified binary through an explicitly authorized channel
(see the repo's `pilot/DISTRIBUTION.md`).

## Prerequisites

- Go matching `go.mod` (1.26.x) for source builds.
- For `rehearse`/`gate` rehearsal phases: pinned `gnodev`/`gnokey` +
  a Gno source checkout at the pinned commit (below).
- `inspect`/`check`/`verify` need only reach the configured RPC endpoint.

## Source build (all platforms)

```bash
git clone https://github.com/samixrd/rootshifts.git
cd rootshift
go build -o rootshift ./cmd/rootshift
./rootshift --version
# rootshift version dev (commit <full git sha>, built <vcs time>)
# supported Gno runtime: v1.8.0-rc.1 (commit fc79041f…)
```

Source builds embed the exact git commit via Go build info — no flags needed.

## Release binaries (when published)

Linux/macOS — download archive + `checksums.txt`, verify, install:

```bash
VERSION=vX.Y.Z   # pin an explicit tag; never "latest"
ARCHIVE=rootshift_linux_amd64.tar.gz   # or _linux_arm64 / _darwin_arm64 / _darwin_amd64
curl -fsSLO https://github.com/samixrd/rootshifts/releases/download/$VERSION/$ARCHIVE
curl -fsSLO https://github.com/samixrd/rootshifts/releases/download/$VERSION/checksums.txt
grep " $ARCHIVE" checksums.txt | sha256sum -c -     # macOS: shasum -a 256 -c
tar -xzf $ARCHIVE
```

Windows PowerShell:

```powershell
$VERSION = "vX.Y.Z"; $ARCHIVE = "rootshift_windows_amd64.tar.gz"
Invoke-WebRequest "https://github.com/samixrd/rootshifts/releases/download/$VERSION/$ARCHIVE" -OutFile $ARCHIVE
Invoke-WebRequest "https://github.com/samixrd/rootshifts/releases/download/$VERSION/checksums.txt" -OutFile checksums.txt
$expected = (Select-String " $ARCHIVE" checksums.txt).Line.Split()[0]
if ((Get-FileHash $ARCHIVE -Algorithm SHA256).Hash.ToLower() -ne $expected) { throw "checksum mismatch" }
tar -xzf $ARCHIVE
.\rootshift.exe --version
```

## Pinned Gno toolchain (rehearsal only)

```bash
bash scripts/bootstrap-gno.sh   # Linux: checksum-verified Go + gno/gnodev/gnokey → ~/.local/bin
git clone --depth 1 --branch v1.8.0-rc.1 https://github.com/gnolang/gno.git ~/gno-src
export GNOROOT=$HOME/gno-src
export GNODEV_BIN=$HOME/.local/bin/gnodev
export GNOKEY_BIN=$HOME/.local/bin/gnokey
```

`rootshift gate`/`rehearse` preflight-checks these and fails with exit `1`
and a named remedy if they're missing — never mid-run. No wallet or key of
yours is read; rehearsals use throwaway local keys in temp dirs.

## Upgrading

Replace the binary with the new pinned release (verify its checksum the
same way), re-run `rootshift gate`. Config schema `1.0` is stable across
Phase 2; decisions are always recomputed from fresh evidence.
