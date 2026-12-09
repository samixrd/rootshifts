# Quick Start

Fastest path from clean checkout to a real gate verdict (source build;
toolchain notes in [Installation](/installation)).

```bash
git clone https://github.com/samixrd/rootshifts.git && cd rootshifts
go build -o rootshift ./cmd/rootshift
./rootshift --version

# 1) Your project: init from your gnomod.toml (or --realm), then edit rootshift.yaml
mkdir ../my-realm && cp your-gnomod.toml ../my-realm/ && cd ../my-realm
../rootshift init

# 2) Per-command workflow
../rootshift inspect     # read-only snapshot evidence → .rootshift/inspect
../rootshift check       # preflight risks + canonical report → .rootshift/check
../rootshift gate        # full pipeline → .rootshift/gate (one decision)
../rootshift verify --expected .rootshift/gate/report.json   # after deploy (read-only)
```

Or run the bundled vault demo end-to-end (healthy + defects + fixed):

```bash
bash scripts/judge-demo.sh        # Linux/macOS
# Windows PowerShell: .\scripts\judge-demo.ps1   (delegates to WSL2)
```

Expected headlines:

```text
healthy:  ROOTSHIFT GATE: WARN   (exit 0 — 16/16 invariants pass)
defect:   ROOTSHIFT GATE: BLOCK  (exit 2 — INV-pending-count FAIL)
```

## Reading the output

Open `report.md` in the output dir first. Every finding shows severity,
status, expected vs observed, evidence class, and remediation. The headline
decision is printed last, with the exit code documented in
[Getting Started](/getting-started#decisions-and-exit-codes).

## Next steps

- [Migration Tutorial](/migration-tutorial) — understand each invariant.
- [Configuration](/configuration) — every field, valid/invalid examples.
- [GitHub Actions](/github-actions) — the same gate in CI.
