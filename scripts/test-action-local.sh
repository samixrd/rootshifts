#!/usr/bin/env bash
# Local test mode for the composite GitHub Action installer + CLI exit-code
# contract. Runs without GitHub: exercises checksum verification, unsupported
# platform rejection, and gate exit codes (0 valid / 2 defect / 1 config /
# 3 incomplete) against the pinned local Gno toolchain.
set -u
cd "$(dirname "$0")/.."
export RUNNER_TEMP="${RUNNER_TEMP:-/tmp}"
WORK="$RUNNER_TEMP/rootshift-test"
mkdir -p "$WORK"
FAILURES=0
note() { echo "[action-test] $*"; }
expect() { # expect <name> <want> <got>
  if [ "$2" = "$3" ]; then note "PASS $1 (exit=$3)"; else note "FAIL $1 want=$2 got=$3"; FAILURES=$((FAILURES+1)); fi
}

export PATH="$HOME/.local/bin:$HOME/.local/opt/go1.26.5/bin:$PATH"
command -v go >/dev/null || { note "go toolchain missing"; exit 1; }
go build -o "$WORK/rootshift" ./cmd/rootshift || exit 1
BIN="$WORK/rootshift"
SHA="$(sha256sum "$BIN" | awk '{print $1}')"
note "built $BIN sha256=$SHA"

GHOUT="$WORK/github-output.txt"; : > "$GHOUT"
# 1) correct checksum installs
INPUT_BINARY_PATH="$BIN" INPUT_BINARY_SHA256="$SHA" GITHUB_OUTPUT="$GHOUT" \
  bash action/scripts/install-rootshift.sh >"$WORK/install-ok.log" 2>&1
expect "install correct checksum" 0 $?
# 2) wrong checksum blocks
INPUT_BINARY_PATH="$BIN" INPUT_BINARY_SHA256="0000000000000000000000000000000000000000000000000000000000000000" \
  bash action/scripts/install-rootshift.sh >"$WORK/install-bad.log" 2>&1
CODE=$?; [ "$CODE" != "0" ]; expect "install wrong checksum rejected" 0 $?
# 3) unsupported arch fails clearly
ACTION_ARCH_OVERRIDE="sparc" INPUT_BINARY_PATH="$BIN" \
  bash action/scripts/install-rootshift.sh >"$WORK/install-arch.log" 2>&1
CODE=$?; [ "$CODE" != "0" ]; expect "unsupported arch rejected" 0 $?
grep -q "unsupported architecture" "$WORK/install-arch.log" && note "PASS arch message" || { note "FAIL arch message"; FAILURES=$((FAILURES+1)); }

# Pinned Gno toolchain for gate/rehearse phases (Linux; skip gate asserts elsewhere).
if [ "$(uname -s)" = "Linux" ]; then
  if [ -z "${GNOROOT:-}" ]; then
    bash action/scripts/install-gno.sh >"$WORK/install-gno.log" 2>&1 || { cat "$WORK/install-gno.log"; exit 1; }
    # install-gno.sh wrote outputs to GITHUB_OUTPUT only in Actions; re-derive:
    export GNOROOT="$RUNNER_TEMP/gno-toolchain/src"
    export GNODEV_BIN="$RUNNER_TEMP/gno-toolchain/bin/gnodev"
    export GNOKEY_BIN="$RUNNER_TEMP/gno-toolchain/bin/gnokey"
  fi
  export ROOTSHIFT_GNO_ROOT="${GNOROOT}"

  "$BIN" gate --config examples/rehearsal/rootshift.yaml --output "$WORK/gate-valid" >"$WORK/gate-valid.log" 2>&1
  expect "gate valid exit" 0 $?

  python3 - "$WORK" <<'PY'
import pathlib, sys
work = pathlib.Path(sys.argv[1])
p = pathlib.Path("examples/rehearsal/rootshift.yaml").read_text()
p = p.replace("examples/rehearsal/vault-v2", "testdata/rehearsal/defects/lost")
(work / "defect.yaml").write_text(p)
PY
  "$BIN" gate --config "$WORK/defect.yaml" --output "$WORK/gate-defect" >"$WORK/gate-defect.log" 2>&1
  expect "gate defect exit" 2 $?

  "$BIN" gate --config /nonexistent/rootshift.yaml --output "$WORK/gate-none" >"$WORK/gate-none.log" 2>&1
  expect "gate missing config exit" 1 $?

  # Incomplete: no rehearsal section + unreachable live RPC.
  cat > "$WORK/incomplete.yaml" <<'YAML'
schema_version: "1.0"
network:
  chain_id: dev
  rpc: http://127.0.0.1:1
realm:
  package_path: gno.land/r/rootshift/vaultv2
snapshot:
  timeout_seconds: 5
  require_complete: false
YAML
  "$BIN" gate --config "$WORK/incomplete.yaml" --output "$WORK/gate-incomplete" >"$WORK/gate-incomplete.log" 2>&1
  expect "gate incomplete exit" 3 $?
else
  note "SKIP gate E2E (rehearsal requires Linux runner or explicit Gno inputs)"
fi

if [ "$FAILURES" != "0" ]; then note "FAILURES=$FAILURES"; exit 1; fi
note "ALL ACTION TESTS PASS"
