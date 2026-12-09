#!/usr/bin/env bash
set -euo pipefail

readonly GO_VERSION="1.26.5"
readonly GNO_VERSION="v1.8.0-rc.1"
readonly GO_RELEASE_URL="https://go.dev/dl"
readonly GNO_RELEASE_URL="https://github.com/gnolang/gno/releases/download/${GNO_VERSION}"

log() {
  printf '[rootshift-bootstrap] %s\n' "$*"
}

die() {
  printf '[rootshift-bootstrap] ERROR: %s\n' "$*" >&2
  exit 1
}

[[ "$(uname -s)" == "Linux" ]] ||
  die "unsupported operating system: $(uname -s); use Linux"

for command_name in bash curl sha256sum tar install mktemp cut mkdir ln mv rm basename; do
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

readonly GO_ROOT="${HOME}/.local/opt/go${GO_VERSION}"
readonly GNO_INSTALL_DIR="${HOME}/.local/bin"

mkdir -p "${HOME}/.local/opt" "$GNO_INSTALL_DIR"
readonly TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/rootshift-bootstrap.XXXXXX")"
GO_STAGE=""
declare -a INSTALL_STAGES=()

cleanup() {
  rm -rf -- "$TMP_DIR"
  if [[ -n "$GO_STAGE" && -d "$GO_STAGE" ]]; then
    rm -rf -- "$GO_STAGE"
  fi
  for stage in "${INSTALL_STAGES[@]}"; do
    if [[ -n "$stage" && -f "$stage" ]]; then
      rm -f -- "$stage"
    fi
  done
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

download() {
  local url="$1"
  local destination="$2"
  curl --fail --location --silent --show-error \
    --retry 2 --retry-delay 1 --connect-timeout 15 --max-time 180 \
    "$url" --output "$destination"
}

verify_sha256() {
  local expected="$1"
  local file="$2"
  printf '%s  %s\n' "$expected" "$file" | sha256sum --check --status ||
    die "SHA-256 verification failed for $(basename "$file")"
  log "SHA-256 verified: $(basename "$file")"
}

verify_go_installation() {
  local marker="${GO_ROOT}/.rootshift-go-integrity"
  [[ -x "${GO_ROOT}/bin/go" ]] ||
    die "missing pinned Go executable under ${GO_ROOT}"
  [[ -f "$marker" && ! -L "$marker" ]] ||
    die "missing Go integrity record under ${GO_ROOT}; refusing to execute unverified Go"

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

  local existing_version
  existing_version="$("${GO_ROOT}/bin/go" version)" ||
    die "verified Go executable failed to report its version"
  [[ "$existing_version" == "go version go${GO_VERSION} "* ]] ||
    die "expected Go ${GO_VERSION}, got: ${existing_version}"
}

install_go() {
  if [[ -e "$GO_ROOT" || -L "$GO_ROOT" ]]; then
    verify_go_installation
    return
  fi

  local archive="${TMP_DIR}/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"
  download "${GO_RELEASE_URL}/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz" "$archive"
  verify_sha256 "$GO_SHA256" "$archive"

  GO_STAGE="$(mktemp -d "${HOME}/.local/opt/.go${GO_VERSION}.XXXXXX")"
  mkdir "${GO_STAGE}/extract"
  tar -xzf "$archive" -C "${GO_STAGE}/extract" --strip-components=1
  [[ -x "${GO_STAGE}/extract/bin/go" ]] ||
    die "Go archive did not contain the expected executable"
  local binary_sha256
  binary_sha256="$(sha256sum -- "${GO_STAGE}/extract/bin/go" | cut -d ' ' -f 1)"
  {
    printf 'archive-sha256=%s\n' "$GO_SHA256"
    printf 'go-binary-sha256=%s\n' "$binary_sha256"
  } > "${GO_STAGE}/extract/.rootshift-go-integrity"
  mv "${GO_STAGE}/extract" "$GO_ROOT" ||
    die "failed to install the verified Go toolchain at ${GO_ROOT}"
  verify_go_installation
  log "Installed verified Go ${GO_VERSION} under ${GO_ROOT}"
}

install_gno_tool() {
  local tool="$1"
  local expected_sha256="$2"
  local asset="${tool}_linux_${GO_ARCH}"
  local archive="${TMP_DIR}/${asset}"
  local destination="${GNO_INSTALL_DIR}/${tool}"

  download "${GNO_RELEASE_URL}/${asset}" "$archive"
  verify_sha256 "$expected_sha256" "$archive"

  if [[ -e "$destination" || -L "$destination" ]]; then
    local existing_sha256
    existing_sha256="$(sha256sum -- "$destination" | cut -d ' ' -f 1)"
    [[ "$existing_sha256" == "$expected_sha256" ]] ||
      die "refusing to overwrite non-matching existing tool: ${destination}"
    log "Already installed and verified: ${destination}"
    return
  fi

  local staged_binary
  staged_binary="$(mktemp "${GNO_INSTALL_DIR}/.${tool}.XXXXXX")"
  INSTALL_STAGES+=("$staged_binary")
  install -m 0755 "$archive" "$staged_binary" ||
    die "failed to stage verified ${tool} binary"
  if ! ln -- "$staged_binary" "$destination"; then
    die "could not install ${tool} without replacing an existing target: ${destination}"
  fi
  rm -f -- "$staged_binary"
  log "Installed verified ${tool} ${GNO_VERSION}"
}

install_go
install_gno_tool "gno" "$GNO_SHA256"
install_gno_tool "gnokey" "$GNOKEY_SHA256"
install_gno_tool "gnodev" "$GNODEV_SHA256"

export PATH="${GO_ROOT}/bin:${GNO_INSTALL_DIR}:${PATH}"
bash "$(dirname "$0")/verify-environment.sh"
