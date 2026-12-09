#!/usr/bin/env bash
# Installs the pinned Gno v1.8.0-rc.1 toolchain (gnodev/gnokey release
# binaries + shallow source checkout at the pinned commit) for rehearsal
# phases. Linux only; other platforms must supply explicit gno inputs.
set -euo pipefail

fail() { echo "::error::$*" >&2; exit 1; }
[ "$(uname -s)" = "Linux" ] || fail "rehearsal phase requires a Linux runner, or explicit gno-root/gnodev-path/gnokey-path inputs"
case "$(uname -m)" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) fail "unsupported architecture for pinned Gno toolchain: $(uname -m)" ;;
esac

GNO_VERSION="v1.8.0-rc.1"
PINNED_COMMIT="fc79041f4cd1a7b3ed4b316dc5ac14162eb78730"
if [ "$ARCH" = "amd64" ]; then
  GNOKEY_SHA256="cd66b953213e3f7a1c8d62282769aa94bddc6cceb98ddf35c87e3d5e398b57b2"
  GNODEV_SHA256="9c84301475adf5aaf6b58b5c45ea1a3b0b879e2dd39d9dbb4b88dcb076916b09"
else
  GNOKEY_SHA256="f2f0c77f291fffdd601834edc2ea6ec895f1813e9ab5b1c64690172e81f26af9"
  GNODEV_SHA256="f20b216c1ce7bddb00600a2915cea61742a049ddd657fa9d6bbacac4a081333f"
fi

DEST="${GNO_TOOLCHAIN_DIR:-$RUNNER_TEMP/gno-toolchain}"
mkdir -p "$DEST/bin"
BASE="https://github.com/gnolang/gno/releases/download/${GNO_VERSION}"
for tool in gnokey gnodev; do
  curl --fail --location --silent --show-error --retry 2 --connect-timeout 15 --max-time 300 \
    --output "$DEST/bin/$tool" "$BASE/${tool}_linux_${ARCH}"
  chmod +x "$DEST/bin/$tool"
done
printf '%s  %s\n' "$GNOKEY_SHA256" "$DEST/bin/gnokey" | sha256sum --check --status || fail "gnokey SHA-256 verification failed"
printf '%s  %s\n' "$GNODEV_SHA256" "$DEST/bin/gnodev" | sha256sum --check --status || fail "gnodev SHA-256 verification failed"
echo "Verified pinned Gno ${GNO_VERSION} binaries (linux/${ARCH})"

SRC="$DEST/src"
if [ ! -d "$SRC/.git" ]; then
  git clone --quiet --depth 1 --branch "$GNO_VERSION" https://github.com/gnolang/gno.git "$SRC"
fi
ACTUAL_COMMIT="$(git -C "$SRC" rev-parse HEAD)"
[ "$ACTUAL_COMMIT" = "$PINNED_COMMIT" ] || fail "Gno source HEAD $ACTUAL_COMMIT != pinned $PINNED_COMMIT"
echo "Verified Gno source at pinned commit $PINNED_COMMIT"

if [ -n "${GITHUB_OUTPUT:-}" ]; then
  echo "gno_root=$SRC" >> "$GITHUB_OUTPUT"
  echo "gnodev_path=$DEST/bin/gnodev" >> "$GITHUB_OUTPUT"
  echo "gnokey_path=$DEST/bin/gnokey" >> "$GITHUB_OUTPUT"
fi
