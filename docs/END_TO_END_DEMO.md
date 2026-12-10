# End-to-End Demo — Vault v1 → v2 Migration Gate

Fully reproducible with the real pinned Gno runtime (`v1.8.0-rc.1`); no
mocks or fabricated outputs. The realm is the escrow vault in
`examples/rehearsal/` (v1 source with seeded accounts/pending withdrawals,
v2 target whose `ImportState` migration entrypoint materializes migrated
state in-realm). Configuration: `examples/rehearsal/rootshift.yaml`
(16 invariants: equality, conservation ×2, count ×2, unique-key ×2,
reference integrity, ordered sequence, numeric bounds, snapshot comparison
×2, schema version, storage budget).

Prerequisites: ROOTSHIFT binary + pinned `gnodev`/`gnokey` and a Gno source
checkout (see [INSTALLATION.md](INSTALLATION.md)). Run from the repo root.

## 1. Valid migration

```bash
rootshift gate --config examples/rehearsal/rootshift.yaml --output .rootshift/gate
# ROOTSHIFT GATE: WARN ... Result: proceed with warnings (WARN, exit 0)
echo $?   # 0
```

All 16 invariants pass; measured storage delta is **+657 bytes /
+65 700 ugnot** (source 10316 → target 10973 bytes), inside budget.
`WARN` (not `ALLOW`) comes from honest nonblocking findings: VM queries
carry no app-hash proofs and the object graph has unsupported types — see
`report.md`. Evidence: `.rootshift/gate/{report.json,report.md,manifest.json,
before.json,after.json,invariants.json,timeline.json,storage.json,
observations.json,snapshot.json,gate.json,SHA256SUMS.txt}`.

## 2. Defective migration (dropped pending withdrawal)

Point the config at the `lost` defect fixture (its `ImportState` drops the
last pending record) and re-run:

```bash
python3 - <<'PY'
import pathlib
p = pathlib.Path("examples/rehearsal/rootshift.yaml").read_text().replace(
    "examples/rehearsal/vault-v2", "testdata/rehearsal/defects/lost")
pathlib.Path("/tmp/rootshift-defect.yaml").write_text(p)
PY
rootshift gate --config /tmp/rootshift-defect.yaml --output .rootshift/gate-defect
echo $?   # 2 → BLOCK
```

ROOTSHIFT catches it deterministically: `INV-pending-count` FAIL
(expected 4, got 3), plus conservation/ordering/snapshot failures — each
with source/target observations in `report.json`. Exit code `2`.

## 3. Fixed migration

Re-run step 1 unchanged: decision returns to `WARN`, exit `0`. Timestamps
and machine paths are excluded from the canonical report hash, but the
hash also binds observed block heights, so it can differ between runs
(the demo script prints a NOTE when this happens); `SHA256SUMS.txt`
always covers the exact artifact bytes of each run.

## 4. Same workflow in GitHub Actions

```yaml
- uses: samixrd/rootshifts/action@v0.0.0-rc.1
  with:
    version: v0.0.0-rc.1
    command: gate
    config-path: examples/rehearsal/rootshift.yaml
    output-dir: .rootshift/gate
```

The Action installs the checksum-verified binary + pinned Gno toolchain,
runs the identical gate, uploads the evidence bundle, and fails the job
with exit code `2` on the defective config (outputs `decision=BLOCK`,
`exit-code=2`). The repository's own `action-fixture` workflow exercises
exactly this path.
