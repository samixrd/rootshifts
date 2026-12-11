# Video Narration (read verbatim, ~350 words / ~2.5 min)

"When you upgrade a Gno realm, the code changes — but your users' state
has to survive. On Gno, redeployment can reset state, and a migration that
drops a single pending withdrawal is a silent loss. Unit tests don't check
that. ROOTSHIFT does.

This is the migration specimen: a synthetic realm whose local rehearsal
dataset holds twelve accounts and twenty-four ordered pending
withdrawals, seeded deterministically — the deployed testnet instance
holds the original smaller seed. It has no tokens and no real funds —
it exists to be migrated safely, or measurably not.

First, live inspection. ROOTSHIFT reads this realm over RPC — read-only.
It reports exactly what it could observe: a bounded snapshot, what was
omitted, storage and deposit values, and an evidence class of
RPC_OBSERVED. No proofs are claimed, because VM queries on this runtime
don't provide them.

Now the local rehearsal. ROOTSHIFT deploys version one in a disposable
local node, captures its state, deploys version two, and runs the actual
Gno migration entrypoint inside the real virtual machine. Then it captures
version two independently and checks sixteen invariants: balances
conserved exactly, every pending record present, IDs unique, references
intact, queue order preserved, storage within budget. This run passes —
WARN, exit zero — with the warnings spelled out, not hidden.

Now the same migration with one defect: the import drops the last pending
withdrawal. Same command, same engine: BLOCK, exit two. The report names
the failed invariant — expected twenty-four pending records, found
twenty-three — with the observed values attached. That is a release you
must not ship.

Fix the import, re-run: WARN again, evidence checksummed. The identical
binary runs in GitHub Actions and fails the job on BLOCK.

ROOTSHIFT is a developer tool with a demonstration realm — not a
dApp. Local rehearsal is local evidence; live inspection is observation.
Neither is dressed up as cryptographic proof. That's the point: decisions
you can audit."
