# Migration Tutorial: Vault v1 → v2

The bundled example (`examples/rehearsal/`) is an escrow vault. This page
walks it end-to-end with the real pinned runtime.

## Old state (v1)

`vault-v1` (`gno.land/r/rootshift/vaultv1`) holds accounts, an ordered
pending-withdrawal queue, treasury + fee config, and a counter. `init()`
seeds two accounts/two withdrawals; rehearsal seed calls add the rest:

```text
accounts: alice=100000, bob=250000, (+seed) carol=75000        (total 425000)
pending:  w-001 alice 5000 · w-002 bob 12000
          (+seed) w-003 alice 3000 · w-004 carol 9000          (queue order matters)
treasury: g1treasuryvault… · fee_bps: 250 · counter: 5
```

Its `Snapshot()` export (JSON) is the independent before-state ROOTSHIFT
compares against.

## Intended new state (v2)

`vault-v2` renames the schema (`accounts→participants`,
`pending→withdrawals`, `treasury→reserve`, `counter→sequence`,
`schema_version: 2`). Its Gno-native entrypoint materializes migrated
state inside the VM:

```go
// vault-v2/state.gno (abridged)
func ImportState(_ realm, accountsCSV string, pendingCSV string,
                 newTreasury string, newFeeBps int64, newCounter int64) {
    participants = parseAccounts(accountsCSV)   // "alice=100000,bob=250000,carol=75000"
    withdrawals  = parsePending(pendingCSV)     // "w-001=alice=5000;w-002=bob=12000;…"
    reserve = newTreasury; feeBps = newFeeBps; sequence = newCounter
}
```

ROOTSHIFT marshals the declared typed args into a local `MsgCall`; all
migration logic executes in Gno. 16 invariants guard the move (treasury/
fee/counter equality, balance + pending-amount conservation, counts,
unique IDs, reference integrity, queue order, bounds, snapshot equality,
storage budget).

## Successful rehearsal

```bash
bash scripts/judge-demo.sh   # or: rootshift gate --config examples/rehearsal/rootshift.yaml
# ROOTSHIFT GATE: WARN  (exit 0) — all invariants PASS
# storage: 10316 → 10973 bytes (delta +657), deposit +65700 ugnot
```

`WARN`, not `ALLOW`, is honest: VM queries carry no app-hash proofs and the
graph has unsupported types — see `report.md` findings.

## Deliberate defect → blocked

The `lost` fixture's `ImportState` drops the last withdrawal. Same command,
different target:

```bash
python3 -c "import pathlib; p=pathlib.Path('examples/rehearsal/rootshift.yaml').read_text().replace('examples/rehearsal/vault-v2','testdata/rehearsal/defects/lost'); pathlib.Path('/tmp/defect.yaml').write_text(p)"
rootshift gate --config /tmp/defect.yaml --output .rootshift/gate-defect
# ROOTSHIFT GATE: BLOCK (exit 2)
# INV-pending-count (CRITICAL): count mismatch: expected 4, got 3
```

The report names the failed invariant with expected vs observed values —
precisely the release you must not ship. (The `corrupt` fixture instead
breaks `INV-balance-conservation`.)

## Fixed migration

Point the config back at the correct `vault-v2` (Demo 4 in the judge
script) → `WARN`, exit 0, fresh checksummed bundle. Bundle checksums verify
with `sha256sum -c SHA256SUMS.txt` inside each output directory.
