#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
script_dir="$repo_root/validation/rehearsal"
cd "$repo_root"
gno_root="${GNO_ROOT:-}"
expected_commit="fc79041f4cd1a7b3ed4b316dc5ac14162eb78730"
caller="g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5"
port="127.0.0.1:26657"

if [[ -z "$gno_root" || ! -d "$gno_root/examples" || ! -d "$gno_root/gnovm/stdlibs" ]]; then
  printf 'Set GNO_ROOT to a complete Gno v1.8.0-rc.1 source checkout.\n' >&2
  exit 1
fi

actual_commit="$(git -C "$gno_root" rev-parse HEAD)"
if [[ "$actual_commit" != "$expected_commit" ]]; then
  printf 'Unexpected Gno source commit: %s (expected %s)\n' "$actual_commit" "$expected_commit" >&2
  exit 1
fi
export GNOROOT="$gno_root"

for command in gnodev gnokey go curl git; do
  if ! command -v "$command" >/dev/null 2>&1; then
    printf 'Required command not found: %s\n' "$command" >&2
    exit 1
  fi
done

if curl --silent --fail "http://$port/status" >/dev/null 2>&1; then
  printf 'Refusing to use an already active local RPC listener at %s.\n' "$port" >&2
  exit 1
fi

work="$(mktemp -d "${TMPDIR:-/tmp}/rootshift-rehearsal.XXXXXX")"
case "$work" in
  "${TMPDIR:-/tmp}"/rootshift-rehearsal.*) ;;
  *)
    printf 'Unexpected temporary directory: %s\n' "$work" >&2
    exit 1
    ;;
esac
node_pid=""

cleanup() {
  if [[ -n "$node_pid" ]] && kill -0 "$node_pid" 2>/dev/null; then
    kill -TERM "$node_pid" 2>/dev/null || true
    for _ in $(seq 1 20); do
      kill -0 "$node_pid" 2>/dev/null || break
      sleep 1
    done
    if kill -0 "$node_pid" 2>/dev/null; then
      kill -KILL "$node_pid" 2>/dev/null || true
    fi
    wait "$node_pid" 2>/dev/null || true
  fi
  if [[ "$work" == "${TMPDIR:-/tmp}"/rootshift-rehearsal.* ]]; then
    rm -rf -- "$work"
  fi
}
trap cleanup EXIT

workspace="$work/workspace"
mkdir -p \
  "$workspace/gno.land/r/test/rootshiftphase1v0" \
  "$workspace/gno.land/r/test/rootshiftphase1v1"
cp "$gno_root/examples/gnowork.toml" "$workspace/gnowork.toml"
cp "$script_dir/source/"* "$workspace/gno.land/r/test/rootshiftphase1v0/"
cp "$script_dir/target/"* "$workspace/gno.land/r/test/rootshiftphase1v1/"

evidence_root="${EVIDENCE_DIR:-$repo_root/validation/evidence/rehearsal}"
run_id="$(date -u +%Y%m%dT%H%M%SZ)"
evidence_dir="$evidence_root/$run_id"
mkdir -p "$evidence_root"
if ! mkdir "$evidence_dir"; then
  printf 'Evidence directory already exists; refusing to overwrite: %s\n' "$evidence_dir" >&2
  exit 1
fi

start_node() {
  local label="$1"
  local package_dir="$2"
  local txs_file="$3"
  local log_file="$work/$label.log"

  if [[ -n "$txs_file" ]]; then
    (
      cd "$workspace"
      gnodev staging \
        -home '' \
        -add-account "$caller" \
        -root "$gno_root" \
        -txs-file "$txs_file" \
        -no-examples -no-web -no-watch -unsafe-api=false -v \
        -node-rpc-listener "$port" \
        "$package_dir"
    ) >"$log_file" 2>&1 &
  else
    (
      cd "$workspace"
      gnodev staging \
        -home '' \
        -add-account "$caller" \
        -root "$gno_root" \
        -no-examples -no-web -no-watch -unsafe-api=false -v \
        -node-rpc-listener "$port" \
        "$package_dir"
    ) >"$log_file" 2>&1 &
  fi
  node_pid=$!

  for _ in $(seq 1 60); do
    if curl --silent --fail "http://$port/status" >"$work/$label-status.json"; then
      if grep -q '"mnemonic"' "$log_file"; then
        printf 'Refusing to continue: gnodev logged a default mnemonic.\n' >&2
        return 1
      fi
      cp "$log_file" "$evidence_dir/$label-gnodev.log"
      printf 'GNODEV_%s=READY pid=%s mnemonic_log=absent\n' "$label" "$node_pid"
      return 0
    fi
    if ! kill -0 "$node_pid" 2>/dev/null; then
      printf 'gnodev %s exited before RPC readiness:\n' "$label" >&2
      tail -60 "$log_file" >&2
      return 1
    fi
    sleep 1
  done

  printf 'gnodev %s did not become ready within 60 seconds:\n' "$label" >&2
  tail -60 "$log_file" >&2
  return 1
}

stop_node() {
  if [[ -n "$node_pid" ]]; then
    kill -TERM "$node_pid"
    for _ in $(seq 1 20); do
      kill -0 "$node_pid" 2>/dev/null || break
      sleep 1
    done
    if kill -0 "$node_pid" 2>/dev/null; then
      printf 'gnodev did not stop after SIGTERM (pid %s).\n' "$node_pid" >&2
      return 1
    fi
    wait "$node_pid" 2>/dev/null || true
    printf 'GNODEV_STOPPED pid=%s\n' "$node_pid"
    node_pid=""
  fi
}

query_snapshot() {
  local package_path="$1"
  local output_file="$2"
  if ! gnokey query vm/qeval_json \
    -remote "$port" \
    -data "$package_path.Snapshot()" >"$output_file" 2>&1; then
    cat "$output_file" >&2
    return 1
  fi
}

source_dir="$workspace/gno.land/r/test/rootshiftphase1v0"
target_dir="$workspace/gno.land/r/test/rootshiftphase1v1"
source_query="$evidence_dir/source-query.txt"
valid_query="$evidence_dir/valid-target-query.txt"
reordered_query="$evidence_dir/reordered-target-query.txt"
corrupted_query="$evidence_dir/corrupted-target-query.txt"
valid_report="$evidence_dir/valid-verification.json"
reordered_report="$evidence_dir/reordered-verification.json"
corrupted_report="$evidence_dir/corrupted-verification.json"
valid_run_log="$evidence_dir/valid-rehearsal.log"
reordered_run_log="$evidence_dir/reordered-rehearsal.log"
corrupted_run_log="$evidence_dir/corrupted-rehearsal.log"
valid_txs="$work/valid-target.jsonl"
reordered_txs="$work/reordered-target.jsonl"
corrupted_txs="$work/corrupted-target.jsonl"

start_node source "$source_dir" ""
query_snapshot "gno.land/r/test/rootshiftphase1v0" "$source_query"
stop_node

{
  go run "$script_dir/adapter.go" migrate "$source_query" "$valid_txs"
  if ! grep -Fq '"signature":""' "$valid_txs"; then
    printf 'Generated transaction is not unsigned; stopping.\n' >&2
    exit 1
  fi
  start_node target-valid "$target_dir" "$valid_txs"
  query_snapshot "gno.land/r/test/rootshiftphase1v1" "$valid_query"
  go run "$script_dir/adapter.go" verify "$source_query" "$valid_query" >"$valid_report"
  cat "$valid_report"
  stop_node
  printf 'VALID_MIGRATION=PASS all_invariants=true\n'
} 2>&1 | tee "$valid_run_log"

{
  go run "$script_dir/adapter.go" migrate --reorder-pending "$source_query" "$reordered_txs"
  if ! grep -Fq '"signature":""' "$reordered_txs"; then
    printf 'Generated transaction is not unsigned; stopping.\n' >&2
    exit 1
  fi
  start_node target-reordered "$target_dir" "$reordered_txs"
  query_snapshot "gno.land/r/test/rootshiftphase1v1" "$reordered_query"
  if go run "$script_dir/adapter.go" verify "$source_query" "$reordered_query" >"$reordered_report"; then
    printf 'The deliberately reordered migration unexpectedly passed.\n' >&2
    exit 1
  fi
  if ! grep -Fq '"status": "FAIL"' "$reordered_report" ||
    ! grep -A1 -Fq '"name": "pending_order_preserved"' "$reordered_report" ||
    ! grep -A1 -Fq '"passed": false' "$reordered_report" ||
    ! grep -A1 -Fq '"name": "pending_identity_and_value"' "$reordered_report" ||
    ! grep -A1 -Fq '"passed": true' "$reordered_report" ||
    ! grep -Fq '"expected": "invoice-1, invoice-2, invoice-3"' "$reordered_report" ||
    ! grep -Fq '"observed": "invoice-2, invoice-1, invoice-3"' "$reordered_report"; then
    printf 'The reordered migration failed for an unexpected reason:\n' >&2
    cat "$reordered_report" >&2
    exit 1
  fi
  printf 'REORDERED_MIGRATION=REJECTED pending_order_preserved=false\n'
  cat "$reordered_report"
  stop_node
} 2>&1 | tee "$reordered_run_log"

{
  go run "$script_dir/adapter.go" migrate --corrupt-pending "$source_query" "$corrupted_txs"
  if ! grep -Fq '"signature":""' "$corrupted_txs"; then
    printf 'Generated transaction is not unsigned; stopping.\n' >&2
    exit 1
  fi
  start_node target-corrupted "$target_dir" "$corrupted_txs"
  query_snapshot "gno.land/r/test/rootshiftphase1v1" "$corrupted_query"
  if go run "$script_dir/adapter.go" verify "$source_query" "$corrupted_query" >"$corrupted_report"; then
    printf 'The deliberately corrupted migration unexpectedly passed.\n' >&2
    exit 1
  fi
  if ! grep -Fq '"status": "FAIL"' "$corrupted_report" ||
    ! grep -A1 -Fq '"name": "pending_identity_and_value"' "$corrupted_report" ||
    ! grep -A1 -Fq '"passed": false' "$corrupted_report" ||
    ! grep -A1 -Fq '"name": "pending_order_preserved"' "$corrupted_report" ||
    ! grep -A1 -Fq '"passed": true' "$corrupted_report"; then
    printf 'The corrupted migration failed for an unexpected reason:\n' >&2
    cat "$corrupted_report" >&2
    exit 1
  fi
  printf 'CORRUPTED_MIGRATION=REJECTED pending_identity_and_value=false\n'
  cat "$corrupted_report"
  stop_node
} 2>&1 | tee "$corrupted_run_log"

printf 'EVIDENCE_DIR=%s\n' "$evidence_dir"
printf 'LOCAL_ONLY=true RPC_LISTENER=%s WEB_DISABLED=true UNSAFE_API=false\n' "$port"
printf 'TRANSACTIONS=unsigned genesis replay only; no signing or broadcasting\n'
