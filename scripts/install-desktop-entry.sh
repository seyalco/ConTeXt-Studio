#!/usr/bin/env bash
# Add ConTeXt Studio to the desktop application list (freedesktop.org).
#
# Installs, per user and without touching anything system-wide:
#   ~/.local/bin/context-studio
#   ~/.local/share/applications/context-studio.desktop
#   ~/.local/share/icons/hicolor/<size>/apps/context-studio.png (+ scalable svg)
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_HOME="${XDG_BIN_HOME:-$HOME/.local/bin}"
DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
APP_DIR="$DATA_HOME/applications"
ICON_ROOT="$DATA_HOME/icons/hicolor"
DESKTOP="$APP_DIR/context-studio.desktop"
LEGACY_DESKTOP="$APP_DIR/context-lab.desktop"
SIZES=(16 32 48 64 128 256 512)

uninstall() {
  rm -f "$DESKTOP" "$LEGACY_DESKTOP"
  rm -f "$ICON_ROOT/scalable/apps/context-studio.svg" "$ICON_ROOT/scalable/apps/context-lab.svg"
  for size in "${SIZES[@]}"; do
    rm -f "$ICON_ROOT/${size}x${size}/apps/context-studio.png" "$ICON_ROOT/${size}x${size}/apps/context-lab.png"
  done
  if [[ -x "$BIN_HOME/context-studio" ]] && cmp -s "$BIN_HOME/context-studio" "$ROOT/bin/context-studio" 2>/dev/null; then
    rm -f "$BIN_HOME/context-studio"
  fi
  command -v update-desktop-database >/dev/null && update-desktop-database "$APP_DIR" 2>/dev/null || true
  command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -f -t "$ICON_ROOT" 2>/dev/null || true
  echo "Removed the ConTeXt Studio application entry."
}

if [[ "${1:-}" == "--uninstall" ]]; then
  uninstall
  exit 0
fi

source_bin=""
if [[ -x "$ROOT/bin/context-studio" ]]; then
  source_bin="$ROOT/bin/context-studio"
elif command -v context-studio >/dev/null; then
  source_bin="$(command -v context-studio)"
else
  cat >&2 <<'MSG'
No ConTeXt Studio executable found. Build one first:

    make build

Then re-run this script.
MSG
  exit 1
fi

mkdir -p "$BIN_HOME"
if [[ "$source_bin" != "$BIN_HOME/context-studio" ]]; then
  tmp_bin="$BIN_HOME/.context-studio.tmp.$$"
  cp "$source_bin" "$tmp_bin"
  chmod 0755 "$tmp_bin"
  mv -f "$tmp_bin" "$BIN_HOME/context-studio"
else
  chmod 0755 "$BIN_HOME/context-studio"
fi

# Clean old ConTeXt Lab launcher and legacy icons if upgrading
rm -f "$LEGACY_DESKTOP"
rm -f "$ICON_ROOT/scalable/apps/context-lab.svg"
for size in "${SIZES[@]}"; do
  rm -f "$ICON_ROOT/${size}x${size}/apps/context-lab.png"
done

mkdir -p "$ICON_ROOT/scalable/apps"
cp "$ROOT/packaging/icons/context-studio.svg" "$ICON_ROOT/scalable/apps/context-studio.svg"
for size in "${SIZES[@]}"; do
  mkdir -p "$ICON_ROOT/${size}x${size}/apps"
  cp "$ROOT/packaging/icons/context-studio-${size}.png" \
     "$ICON_ROOT/${size}x${size}/apps/context-studio.png"
done

mkdir -p "$APP_DIR"
sed \
  -e "s|^Exec=context-studio|Exec=$BIN_HOME/context-studio|" \
  -e "s|^Icon=context-studio|Icon=$ICON_ROOT/256x256/apps/context-studio.png|" \
  "$ROOT/packaging/context-studio.desktop" > "$DESKTOP"
chmod 0644 "$DESKTOP"

if command -v desktop-file-validate >/dev/null; then
  desktop-file-validate "$DESKTOP"
fi

touch "$ICON_ROOT"
command -v update-desktop-database >/dev/null && update-desktop-database "$APP_DIR" 2>/dev/null || true
command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -f -t "$ICON_ROOT" 2>/dev/null || true
if command -v kbuildsycoca6 >/dev/null; then
  kbuildsycoca6 --noincremental >/dev/null 2>&1 || true
elif command -v kbuildsycoca5 >/dev/null; then
  kbuildsycoca5 --noincremental >/dev/null 2>&1 || true
fi

echo "ConTeXt Studio added to your applications:"
echo "  entry : $DESKTOP"
echo "  icon  : $ICON_ROOT/256x256/apps/context-studio.png"
echo "  binary: $BIN_HOME/context-studio"
echo
echo "Clicking the icon starts the server on http://127.0.0.1:3321 and opens your browser."
