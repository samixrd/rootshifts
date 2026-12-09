#!/usr/bin/env bash
set -euo pipefail

readonly GO_VERSION="1.26.5"
readonly GNO_VERSION="v1.8.0-rc.1"
readonly GO_ROOT="${HOME}/.local/opt/go${GO_VERSION}"
readonly GNO_INSTALL_DIR="${HOME}/.local/bin"
export PATH="${GO_ROOT}/bin:${GNO_INSTALL_DIR}:${PATH}"

log() {
  printf '[rootshift-environment] %s\n' "$*"
}

die() {
  printf '[rootshift-environment] ERROR: %s\n' "$*" >&2
  exit 1
}

[[ "$(uname -s)" == "Linux" ]] ||
  die "unsupported operating system: $(uname -s); use Linux"

for command_name in sha256sum cut; do
  command -v "$command_name" >/dev/null 2>&1 ||
    die "required command not found: ${command_name}"
done

case "$(uname -m)" in
  x86_64|amd64)
    GO_ARCH="amd64"
    GO_SHA256="5c2c3b16caefa1d968a94c1daca04a7ca301a496d9b086e17ad77bb81393f053"
    GNO_SHA256="3bd1ba8771eee682d3cb82b079c5bc464345efbfcbf85cbd0d3e8b0e10659c4c"
    GNOKEY_SHA256="cd66b953213e3f7a1c8d62282769aa94bddc6cceb98ddf35c87e3d5e398b57b2"
    GNODEV_SHA256="9c84301475adf5aaf6b58b5c45ea1a3b0b879e2dd39d9dbb4b88dcb076916b09"
    ;;
  aarch64|arm64)
    GO_ARCH="arm64"
    GO_SHA256="fe4789e92b1f33358680864bbe8704289e7bb5fc207d80623c308935bd696d49"
    GNO_SHA256="6b26a0888dddbcea1219c4430f5a62645e887c51205f48c265f91cc0f895995a"
    GNOKEY_SHA256="f2f0c77f291fffdd601834edc2ea6ec895f1813e9ab5b1c64690172e81f26af9"
    GNODEV_SHA256="f20b216c1ce7bddb00600a2915cea61742a049ddd657fa9d6bbacac4a081333f"
    ;;
  *)
    die "unsupported architecture: $(uname -m); use Linux amd64 or arm64"
    ;;
esac

verify_go_installation() {
  local marker="${GO_ROOT}/.rootshift-go-integrity"
  [[ -x "${GO_ROOT}/bin/go" ]] ||
    die "missing pinned Go executable; run scripts/bootstrap-gno.sh"
  [[ -f "$marker" && ! -L "$marker" ]] ||
    die "missing Go integrity record; refusing to execute unverified Go"

  local archive_record
  local binary_record
  local extra_record
  {
    IFS= read -r archive_record || die "invalid Go integrity record"
    IFS= read -r binary_record || die "invalid Go integrity record"
    if IFS= read -r extra_record; then
      die "unexpected data in Go integrity record"
    fi
  } < "$marker"
  [[ "$archive_record" == "archive-sha256=${GO_SHA256}" ]] ||
    die "Go integrity record does not match the pinned archive checksum"
  [[ "$binary_record" == go-binary-sha256=* ]] ||
    die "invalid Go binary hash in integrity record"

  local expected_binary_sha256="${binary_record#go-binary-sha256=}"
  [[ "$expected_binary_sha256" =~ ^[0-9a-f]{64}$ ]] ||
    die "invalid Go binary hash in integrity record"
  local actual_binary_sha256
  actual_binary_sha256="$(sha256sum -- "${GO_ROOT}/bin/go" | cut -d ' ' -f 1)"
  [[ "$actual_binary_sha256" == "$expected_binary_sha256" ]] ||
    die "Go executable does not match its verified archive integrity record"

  local go_output
  go_output="$("${GO_ROOT}/bin/go" version)" ||
    die "verified Go executable failed to report its version"
  [[ "$go_output" == "go version go${GO_VERSION} "* ]] ||
    die "expected Go ${GO_VERSION}, got: ${go_output}"
  log "$go_output"
}

verify_go_installation

for command_name in gno gnokey gnodev; do
  command -v "$command_name" >/dev/null 2>&1 ||
    die "required command not found: ${command_name}; run scripts/bootstrap-gno.sh"
done

verify_binary() {
  local tool="$1"
  local expected="$2"
  local path="${GNO_INSTALL_DIR}/${tool}"
  [[ -x "$path" ]] || die "missing executable: ${path}; run scripts/bootstrap-gno.sh"
  local actual
  actual="$(sha256sum -- "$path" | cut -d ' ' -f 1)"
  [[ "$actual" == "$expected" ]] ||
    die "${tool} does not match the pinned ${GNO_VERSION} release checksum"
  log "${tool}: pinned release checksum verified"
}

verify_binary "gno" "$GNO_SHA256"
verify_binary "gnokey" "$GNOKEY_SHA256"
verify_binary "gnodev" "$GNODEV_SHA256"

log "gno version:"
gno version
log "gnokey version:"
gnokey version
gnodev --help >/dev/null
log "gnodev --help: OK"
log "Environment verified. No RPC endpoint, wallet, signing key, or transaction was used."
