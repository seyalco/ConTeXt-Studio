#!/usr/bin/env bash
# ConTeXt Studio one-line installer for Linux.
#
# Installs the latest ConTeXt Studio release binary (or builds from local source
# if run inside a git checkout), registers the desktop entry on graphical Linux,
# and optionally runs `context-studio setup --install-lmtx --yes` so everything
# is ready out of the box.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/seyalco/ConTeXt-Studio/main/scripts/install.sh | bash
#   ./scripts/install.sh --with-lmtx
set -euo pipefail

REPO="seyalco/ConTeXt-Studio"
BIN_DIR="${XDG_BIN_HOME:-$HOME/.local/bin}"
WITH_LMTX="${CONTEXT_STUDIO_INSTALL_LMTX:-1}"

for arg in "$@"; do
  case "$arg" in
    --no-lmtx) WITH_LMTX=0 ;;
    --with-lmtx) WITH_LMTX=1 ;;
  esac
done

uname_s="$(uname -s)"
uname_m="$(uname -m)"

if [[ "$uname_s" != "Linux" ]]; then
  cat <<'EOF'
ConTeXt Studio runs natively on Linux and via Docker / Podman Compose on macOS & Windows.

To start ConTeXt Studio on macOS or Windows:
  curl -fsSLO https://raw.githubusercontent.com/seyalco/ConTeXt-Studio/main/compose.yaml
  docker compose up -d
  # Open http://127.0.0.1:3321
EOF
  exit 0
fi

case "$uname_m" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *)
    echo "Unsupported Linux architecture: $uname_m" >&2
    exit 1
    ;;
esac

mkdir -p "$BIN_DIR"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-.}")" 2>/dev/null && pwd || pwd)"
CHECKOUT_ROOT="$(cd "$SCRIPT_DIR/.." 2>/dev/null && pwd || true)"

if [[ -f "$CHECKOUT_ROOT/go.mod" && -d "$CHECKOUT_ROOT/cmd/context-studio" ]] && command -v go >/dev/null 2>&1 && command -v npm >/dev/null 2>&1; then
  echo "==> Building ConTeXt Studio from local checkout ($CHECKOUT_ROOT)..."
  (
    cd "$CHECKOUT_ROOT"
    npm --prefix web ci
    npm --prefix web run build
    mkdir -p bin
    go build -trimpath -ldflags="-s -w" -o bin/context-studio ./cmd/context-studio
    ./scripts/install-desktop-entry.sh
  )
else
  echo "==> Downloading latest ConTeXt Studio release for linux/${ARCH}..."
  TMP="$(mktemp -d)"
  trap 'rm -rf "$TMP"' EXIT
  TAG="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n1)"
  if [[ -z "$TAG" ]]; then
    echo "Could not determine latest release tag from GitHub. Clone the repository and run 'make install-desktop'." >&2
    exit 1
  fi
  ARCHIVE="context-studio-${TAG}-linux-${ARCH}.tar.gz"
  URL="https://github.com/${REPO}/releases/download/${TAG}/${ARCHIVE}"
  curl -fsSL "$URL" -o "$TMP/$ARCHIVE"
  tar -xzf "$TMP/$ARCHIVE" -C "$TMP"
  install -m 0755 "$TMP/context-studio-${TAG}-linux-${ARCH}/context-studio" "$BIN_DIR/context-studio"
fi

echo "==> Running ConTeXt Studio setup..."
if [[ "$WITH_LMTX" == "1" ]]; then
  "$BIN_DIR/context-studio" setup --install-lmtx --yes || true
else
  "$BIN_DIR/context-studio" setup --yes || true
fi

cat <<EOF

ConTeXt Studio is installed!
  Executable : $BIN_DIR/context-studio
  Launch now : $BIN_DIR/context-studio --open
  Web URL    : http://127.0.0.1:3321
EOF
