# Installing ROOTSHIFT

ROOTSHIFT is licensed under the **Apache License 2.0** (`Apache-2.0`; see
`LICENSE` in the repository root). Third-party dependencies retain their
own licenses (Go: `gopkg.in/yaml.v3`, MIT/Apache-2.0; website tooling:
VitePress/npm packages under their respective terms) — see
`website/license.md` in the website source.

ROOTSHIFT supports the pinned Gno runtime **`v1.8.0-rc.1`**
(commit `fc79041f4cd1a7b3ed4b316dc5ac14162eb78730`). Other Gno versions are
not verified; rehearsal behavior (flags, genesis tx format, VM query shapes)
is pinned to this release.

## Option 1 — Release binary (recommended)

Download the archive for your platform from the
[GitHub Releases page](https://github.com/samixrd/rootshifts/releases) plus
`checksums.txt`, verify, and install:

Linux/macOS:

```bash
VERSION=v0.0.0-rc.1                      # pin an explicit tag, never "latest"
ARCHIVE=rootshifts_linux_amd64.tar.gz # or _linux_arm64 / _darwin_arm64 / _darwin_amd64
curl -fsSLO "https://github.com/samixrd/rootshifts/releases/download/${VERSION}/${ARCHIVE}"
curl -fsSLO "https://github.com/samixrd/rootshifts/releases/download/${VERSION}/checksums.txt"
grep " ${ARCHIVE}$" checksums.txt | sha256sum -c -   # macOS: shasum -a 256 -c needs "  name" format: use grep | shasum -a 256 -c -
tar -xzf "${ARCHIVE}"
sudo install -m 0755 rootshift /usr/local/bin/rootshift
rootshift --version
```

Windows (PowerShell):

```powershell
$VERSION = "v0.0.0-rc.1"
$ARCHIVE = "rootshifts_windows_amd64.tar.gz"
Invoke-WebRequest "https://github.com/samixrd/rootshifts/releases/download/$VERSION/$ARCHIVE" -OutFile $ARCHIVE
Invoke-WebRequest "https://github.com/samixrd/rootshifts/releases/download/$VERSION/checksums.txt" -OutFile checksums.txt
$expected = (Select-String " $ARCHIVE" checksums.txt).Line.Split()[0]
$actual = (Get-FileHash $ARCHIVE -Algorithm SHA256).Hash.ToLower()
if ($actual -ne $expected) { throw "checksum mismatch" }
tar -xzf $ARCHIVE
.\rootshift.exe --version
```

Always verify the checksum before executing. The GitHub Action performs this
verification automatically (see [GITHUB_ACTION.md](GITHUB_ACTION.md)).

## Option 2 — Build from source

Requires Go matching `go.mod` (currently Go 1.26):

```bash
git clone https://github.com/samixrd/rootshifts.git
cd rootshifts
go build -o rootshift ./cmd/rootshift
./rootshift --version
```

## Pinned Gno toolchain (required only for `rehearse`/`gate` rehearsal phases)

`inspect`/`check`/`verify` need only network access to a chain RPC.
`rehearse` and the rehearsal phase of `gate` additionally need local
`gnodev` + `gnokey` from the pinned release and a Gno source checkout at the
pinned commit (as `rehearsal.runtime.gno_root` / `$GNOROOT`):

```bash
# from this repository (Linux amd64/arm64):
bash scripts/bootstrap-gno.sh          # verified Go + gno/gnodev/gnokey into ~/.local/bin
git clone --depth 1 --branch v1.8.0-rc.1 https://github.com/gnolang/gno.git ~/gno-src
export GNOROOT="$HOME/gno-src" GNODEV_BIN="$HOME/.local/bin/gnodev" GNOKEY_BIN="$HOME/.local/bin/gnokey"
```

No wallet, mnemonic, or production key is ever read by ROOTSHIFT.

## Upgrading

Download the new pinned release archive, verify its checksum the same way,
and replace the binary. Configuration schema version is `1.0`; older configs
within the same major schema remain valid. Re-run `rootshift gate` after
upgrading — decisions are always recomputed from fresh evidence.

## Troubleshooting

- **`gnodev binary not found`** — set `rehearsal.runtime.gnodev_bin` in
  `rootshift.yaml` or `$GNODEV_BIN` (see toolchain section above).
- **Exit 3 (INCOMPLETE)** — required evidence was unavailable (e.g. RPC
  unreachable with no rehearsal configured). Check `network.rpc` and the
  phase ledger in `gate.json` / findings in `report.json`.
- **Exit 2 (BLOCK)** — read the blocking findings (`INV-*` / `RS-*`) in
  `report.md`; each carries expected vs observed values and a remediation.
- **Checksum mismatch** — do not execute the binary; re-download from the
  release page and verify again.
