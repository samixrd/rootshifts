#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
test_source="$repo_root/validation/redeployment/pinned_redeploy_probe_test.go.template"
gno_root="${GNO_ROOT:-}"
expected_commit="fc79041f4cd1a7b3ed4b316dc5ac14162eb78730"

if [[ -z "$gno_root" || ! -d "$gno_root/gno.land/pkg/sdk/vm" ]]; then
  printf 'Set GNO_ROOT to the exact Gno v1.8.0-rc.1 source checkout.\n' >&2
  exit 1
fi

actual_commit="$(git -C "$gno_root" rev-parse HEAD)"
if [[ "$actual_commit" != "$expected_commit" ]]; then
  printf 'Unexpected Gno source commit: %s (expected %s)\n' "$actual_commit" "$expected_commit" >&2
  exit 1
fi

test_file="$gno_root/gno.land/pkg/sdk/vm/keeper_rootshift_redeploy_probe_test.go"
if [[ -e "$test_file" ]]; then
  printf 'Refusing to overwrite existing test file: %s\n' "$test_file" >&2
  exit 1
fi

evidence_root="${EVIDENCE_DIR:-$repo_root/validation/evidence/phase1-finalization}"
run_id="$(date -u +%Y%m%dT%H%M%SZ)"
evidence_file="$evidence_root/redeployment-$run_id.log"
mkdir -p "$evidence_root"
if [[ -e "$evidence_file" ]]; then
  printf 'Refusing to overwrite existing evidence: %s\n' "$evidence_file" >&2
  exit 1
fi

cp "$test_source" "$test_file"
cleanup() {
  rm -f -- "$test_file"
}
trap cleanup EXIT

{
  printf 'GNO_COMMIT=%s\n' "$actual_commit"
  printf 'GO_VERSION=%s\n' "$(go version)"
  printf 'COMMAND=go test ./gno.land/pkg/sdk/vm -run ^TestRootshiftPinnedPrivateRedeployProbe$ -count=1 -v\n'
  (
    cd "$gno_root"
    go test ./gno.land/pkg/sdk/vm \
      -run '^TestRootshiftPinnedPrivateRedeployProbe$' \
      -count=1 \
      -v
  )
} 2>&1 | tee "$evidence_file"
