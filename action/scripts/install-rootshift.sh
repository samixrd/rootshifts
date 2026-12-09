#!/usr/bin/env bash
# Installs the ROOTSHIFT binary for the composite GitHub Action.
# Inputs (environment):
#   INPUT_VERSION       release tag like v1.2.3 (never "latest"); ignored when INPUT_BINARY_PATH set
#   INPUT_BINARY_PATH   local binary for test mode (copied, never executed before optional checksum)
#   INPUT_BINARY_SHA256 expected sha256 of the local binary (required in release mode via checksums.txt)
#   ACTION_OS_OVERRIDE / ACTION_ARCH_OVERRIDE  test hooks to simulate unsupported platforms
# Output: writes binary path to $GITHUB_OUTPUT as `binary` when available.
set -euo pipefail

fail() { echo "::error::$*" >&2; exit 1; }

OS_RAW="${ACTION_OS_OVERRIDE:-$(uname -s)}"
ARCH_RAW="${ACTION_ARCH_OVERRIDE:-$(uname -m)}"
case "$OS_RAW" in
  Linux) OS="linux" ;;
  Darwin) OS="darwin" ;;
  CYGWIN*|MSYS*|MINGW*|Windows*) OS="windows" ;;
  *) fail "unsupported operating system: $OS_RAW (supported: linux, darwin, windows)" ;;
esac
case "$ARCH_RAW" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) fail "unsupported architecture: $ARCH_RAW (supported: amd64, arm64)" ;;
esac
if [ "$OS" = "windows" ] && [ "$ARCH" != "amd64" ]; then
  fail "unsupported platform: windows/$ARCH (windows is published for amd64 only)"
fi

EXT=""
[ "$OS" = "windows" ] && EXT=".exe"
DEST="$RUNNER_TEMP/rootshift${EXT}"
mkdir -p "$RUNNER_TEMP"

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | awk '{print $1}';
  else shasum -a 256 "$1" | awk '{print $1}'; fi
}

if [ -n "${INPUT_BINARY_PATH:-}" ]; then
  # Local test mode: supplied binary (e.g. built from source in CI).
  [ -f "$INPUT_BINARY_PATH" ] || fail "binary-path not found: $INPUT_BINARY_PATH"
  cp "$INPUT_BINARY_PATH" "$DEST"
  chmod +x "$DEST" || true
  if [ -n "${INPUT_BINARY_SHA256:-}" ]; then
    ACTUAL="$(sha256_of "$DEST")"
    [ "$ACTUAL" = "$INPUT_BINARY_SHA256" ] || fail "binary-path SHA-256 mismatch (expected $INPUT_BINARY_SHA256, got $ACTUAL); refusing to execute"
    echo "Verified local binary SHA-256: $ACTUAL"
  else
    echo "::warning::binary-path supplied without binary-sha256; skipping checksum verification (local test mode only)"
  fi
else
  VERSION="${INPUT_VERSION:-}"
  [ -n "$VERSION" ] || fail "version input is required when binary-path is not supplied"
  [ "$VERSION" != "latest" ] || fail "refusing mutable 'latest' release; pin an explicit version tag (e.g. v1.2.3)"
  case "$VERSION" in
    v[0-9]*.[0-9]*.[0-9]*) : ;;
    *) fail "version must look like vMAJOR.MINOR.PATCH, got: $VERSION" ;;
  esac
  ARCHIVE="rootshift_${OS}_${ARCH}.tar.gz"
  BASE="https://github.com/samixrd/rootshifts/releases/download/${VERSION}"
  echo "Downloading ${ARCHIVE} (${VERSION})"
  curl --fail --location --silent --show-error --retry 2 --connect-timeout 15 --max-time 300 \
    --output "$RUNNER_TEMP/$ARCHIVE" "$BASE/$ARCHIVE"
  curl --fail --location --silent --show-error --retry 2 --connect-timeout 15 --max-time 120 \
    --output "$RUNNER_TEMP/checksums.txt" "$BASE/checksums.txt"
  EXPECTED="$(awk -v f="$ARCHIVE" '$2==f {print $1}' "$RUNNER_TEMP/checksums.txt")"
  [ -n "$EXPECTED" ] || fail "no checksum entry for $ARCHIVE in checksums.txt; refusing to execute unverified binary"
  ACTUAL="$(sha256_of "$RUNNER_TEMP/$ARCHIVE")"
  [ "$ACTUAL" = "$EXPECTED" ] || fail "SHA-256 mismatch for $ARCHIVE (expected $EXPECTED, got $ACTUAL); refusing to execute"
  echo "Verified $ARCHIVE SHA-256: $ACTUAL"
  tar -xzf "$RUNNER_TEMP/$ARCHIVE" -C "$RUNNER_TEMP"
  FOUND="$(find "$RUNNER_TEMP" -maxdepth 2 -name "rootshift${EXT}" -type f | head -1)"
  [ -n "$FOUND" ] || fail "binary rootshift${EXT} not found inside $ARCHIVE"
  [ "$FOUND" = "$DEST" ] || mv "$FOUND" "$DEST"
  chmod +x "$DEST" || true
fi

# Smoke: version must run before any user config is trusted.
"$DEST" --version >/dev/null || fail "installed rootshift binary failed --version smoke check"
echo "rootshift ready: $("$DEST" --version | head -1)"

if [ -n "${GITHUB_OUTPUT:-}" ]; then
  echo "binary=$DEST" >> "$GITHUB_OUTPUT"
fi
