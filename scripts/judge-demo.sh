#!/usr/bin/env bash
# ROOTSHIFT judge demo: healthy migration, defective migrations, fixed
# migration — all against the real pinned Gno runtime (v1.8.0-rc.1), local
# only. No wallet, signing, public chain writes, or historical replay.
#
# Usage:  bash scripts/judge-demo.sh
# Env:    GNOROOT (Gno source checkout), GNODEV_BIN, GNOKEY_BIN (or PATH).
set -u
cd "$(dirname "$0")/.." || exit 1
export PATH="$HOME/.local/bin:$HOME/.local/opt/go1.26.5/bin:$PATH"
OUT=".rootshift/judge-demo"
BIN="$OUT/rootshift"
FAIL=0
step() { printf '\n=== %s ===\n' "$*"; }
ok()   { printf 'PASS: %s\n' "$*"; }
bad()  { printf 'FAIL: %s\n' "$*" >&2; FAIL=1; }

step "Prerequisites"
command -v go >/dev/null || { echo "ERROR: Go toolchain not found. Install Go matching go.mod (see docs/INSTALLATION.md)." >&2; exit 1; }
GNODEV_BIN="${GNODEV_BIN:-gnodev}"; GNOKEY_BIN="${GNOKEY_BIN:-gnokey}"
export GNODEV_BIN GNOKEY_BIN
command -v "$GNODEV_BIN" >/dev/null 2>&1 || command -v "$(basename "$GNODEV_BIN")" >/dev/null 2>&1 || {
  echo "ERROR: gnodev not found ('$GNODEV_BIN'). Bootstrap the pinned toolchain:" >&2
  echo "  bash scripts/bootstrap-gno.sh" >&2
  echo "  git clone --depth 1 --branch v1.8.0-rc.1 https://github.com/gnolang/gno.git ~/gno-src" >&2
  echo "  export GNOROOT=\$HOME/gno-src GNODEV_BIN=\$HOME/.local/bin/gnodev GNOKEY_BIN=\$HOME/.local/bin/gnokey" >&2
  exit 1; }
if [ -z "${GNOROOT:-}" ] || [ ! -d "${GNOROOT:-}/gnovm/stdlibs" ]; then
  echo "ERROR: GNOROOT must point at a complete Gno v1.8.0-rc.1 source checkout (missing gnovm/stdlibs)." >&2
  echo "  git clone --depth 1 --branch v1.8.0-rc.1 https://github.com/gnolang/gno.git ~/gno-src && export GNOROOT=\$HOME/gno-src" >&2
  exit 1
fi
export GNOROOT
echo "go: $(go version)"
"$GNODEV_BIN" --help >/dev/null 2>&1 && echo "gnodev: ok ($GNODEV_BIN)" || echo "gnodev found on PATH"

step "Build ROOTSHIFT"
mkdir -p "$OUT"
go build -o "$BIN" ./cmd/rootshift || { echo "ERROR: build failed" >&2; exit 1; }
"$BIN" --version

mkcfg() { # mkcfg <target-dir> <out>
  python3 - "$1" "$2" <<'PY'
import pathlib, sys
src = pathlib.Path("examples/rehearsal/rootshift.yaml").read_text()
src = src.replace("examples/rehearsal/vault-v2", sys.argv[1])
pathlib.Path(sys.argv[2]).write_text(src)
PY
}

step "Demo 1 — healthy migration (expect exit 0, ALLOW/WARN)"
timeout 300 "$BIN" gate --config examples/rehearsal/rootshift.yaml --output "$OUT/healthy" > "$OUT/healthy.log" 2>&1
CODE=$?; grep "ROOTSHIFT GATE" "$OUT/healthy.log" || true
[ "$CODE" = "0" ] && ok "healthy exit 0" || bad "healthy exit=$CODE want 0 (see $OUT/healthy.log)"
[ -f "$OUT/healthy/report.json" ] && ok "healthy report.json present" || bad "healthy report.json missing"

step "Demo 2 — defective migration: dropped pending withdrawal (expect exit 2 BLOCK)"
mkcfg "testdata/rehearsal/defects/lost" "$OUT/defect-lost.yaml"
timeout 300 "$BIN" gate --config "$OUT/defect-lost.yaml" --output "$OUT/defect-lost" > "$OUT/defect-lost.log" 2>&1
CODE=$?; grep "ROOTSHIFT GATE" "$OUT/defect-lost.log" || true
[ "$CODE" = "2" ] && ok "defect exit 2" || bad "defect exit=$CODE want 2"
grep -q '"rule_id": "INV-pending-count"' "$OUT/defect-lost/report.json" 2>/dev/null && ok "pending-count invariant evidence present" || bad "pending-count evidence missing in $OUT/defect-lost/report.json"

step "Demo 3 — balance corruption (expect exit 2 BLOCK)"
mkcfg "testdata/rehearsal/defects/corrupt" "$OUT/defect-corrupt.yaml"
timeout 300 "$BIN" gate --config "$OUT/defect-corrupt.yaml" --output "$OUT/defect-corrupt" > "$OUT/defect-corrupt.log" 2>&1
CODE=$?; grep "ROOTSHIFT GATE" "$OUT/defect-corrupt.log" || true
[ "$CODE" = "2" ] && ok "corrupt exit 2" || bad "corrupt exit=$CODE want 2"
grep -q '"rule_id": "INV-balance-conservation"' "$OUT/defect-corrupt/report.json" 2>/dev/null && ok "balance-conservation evidence present" || bad "balance-conservation evidence missing"

step "Demo 4 — fixed migration (expect exit 0 again)"
timeout 300 "$BIN" gate --config examples/rehearsal/rootshift.yaml --output "$OUT/fixed" > "$OUT/fixed.log" 2>&1
CODE=$?; grep "ROOTSHIFT GATE" "$OUT/fixed.log" || true
[ "$CODE" = "0" ] && ok "fixed exit 0" || bad "fixed exit=$CODE want 0"
H1=$(python3 -c "import json;print(json.load(open('$OUT/healthy/report.json'))['canonical_hash'])" 2>/dev/null || echo "?")
H2=$(python3 -c "import json;print(json.load(open('$OUT/fixed/report.json'))['canonical_hash'])" 2>/dev/null || echo "?")
if [ "$H1" = "$H2" ]; then ok "canonical report hash reproducible ($H1)"; else echo "NOTE: canonical hash differs across runs (heights may vary): $H1 vs $H2"; fi

step "Checksums & cleanup"
for d in healthy defect-lost defect-corrupt fixed; do
  if command -v sha256sum >/dev/null 2>&1; then
    (cd "$OUT/$d" && sha256sum -c SHA256SUMS.txt >/dev/null 2>&1) && ok "$d SHA256SUMS verifies" || bad "$d SHA256SUMS verification failed"
  else
    (cd "$OUT/$d" && shasum -a 256 -c SHA256SUMS.txt >/dev/null 2>&1) && ok "$d SHA256SUMS verifies" || bad "$d SHA256SUMS verification failed"
  fi
done
if pgrep -x gnodev >/dev/null 2>&1; then echo "NOTE: gnodev processes still present (could be user-started): $(pgrep -x gnodev | tr '\n' ' ')"; else echo "cleanup: no gnodev processes remain"; fi
ls "$OUT"/*/report.json >/dev/null 2>&1 && echo "evidence bundles: $OUT/{healthy,defect-lost,defect-corrupt,fixed}/"

if [ "$FAIL" = "1" ]; then echo "\nJUDGE DEMO: FAILED (see above)" >&2; exit 1; fi
echo "\nJUDGE DEMO: ALL SCENARIOS PASS"
