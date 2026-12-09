# Judge Guide

Reproduce the complete ROOTSHIFT demonstration from a clean checkout —
no wallet, signing, production data, or external services. Everything runs
against the pinned Gno runtime (`v1.8.0-rc.1`) locally.

## 0. What you need

- Go (matching `go.mod`, 1.26.x)
- Pinned Gno binaries + source checkout (one-time, checksum-verified):

```bash
bash scripts/bootstrap-gno.sh   # Linux; Windows: run inside WSL2
git clone --depth 1 --branch v1.8.0-rc.1 https://github.com/gnolang/gno.git ~/gno-src
export GNOROOT=$HOME/gno-src GNODEV_BIN=$HOME/.local/bin/gnodev GNOKEY_BIN=$HOME/.local/bin/gnokey
```

## 1. Build & smoke (30 seconds)

```bash
git clone https://github.com/samixrd/rootshifts.git && cd rootshifts   # then confirm commit: git rev-parse HEAD
go build -o rootshift ./cmd/rootshift
./rootshift --version                  # must show your commit + Gno v1.8.0-rc.1
./rootshift --help
```

## 2. The demo (one command)

```bash
bash scripts/judge-demo.sh            # Linux/macOS/WSL2
# Windows PowerShell:  .\scripts\judge-demo.ps1   (builds natively, delegates demo to WSL2)
```

Expected, in order:

| # | Scenario | Expected |
|---|---|---|
| 1 | Healthy vault migration | `WARN`, exit `0`, 16/16 invariants pass, storage +657B/+65700ugnot |
| 2 | Dropped pending withdrawal | `BLOCK`, exit `2`, `INV-pending-count` FAIL (4→3) |
| 3 | Balance corruption | `BLOCK`, exit `2`, `INV-balance-conservation` FAIL |
| 4 | Fixed migration | `WARN`, exit `0` |

The script also verifies every bundle's `SHA256SUMS.txt` and reports
process cleanup. Any failed assertion exits non-zero with the failing
scenario named.

## 3. Inspect the evidence yourself

```bash
cat .rootshift/judge-demo/healthy/report.md
python3 -c "import json; d=json.load(open('.rootshift/judge-demo/defect-lost/report.json')); print([f for f in d['findings'] if f['status']=='FAIL'])"
(cd .rootshift/judge-demo/healthy && sha256sum -c SHA256SUMS.txt)
```

## 4. Your own realm (optional)

```bash
mkdir my-realm && cp your-gnomod.toml my-realm/ && cd my-realm
../rootshift init && $EDITOR rootshift.yaml   # network, invariants, rehearsal section
../rootshift inspect && ../rootshift check && ../rootshift gate
```

## 5. Distribution notes

This repository is private and no release is published: judges either use
their granted source access (exact commit above) or an explicitly
authorized, checksum-verified binary
(maintainers record source commit, SHA-256, and build provenance for any
such transfer). The website itself
builds offline after `npm ci` — see `website/README.md`. **Nothing here
requires contacting the maintainers.**
