#!/usr/bin/env bash
#
# scripts/install.sh — build and install bagent (and the bgt alias) to ~/.local/bin
#
# Usage:
#   ./scripts/install.sh                 # installs to $HOME/.local/bin
#   INSTALL_DIR=/usr/local/bin ./scripts/install.sh
#
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"

echo "==> Building bagent"
make -C "$REPO_ROOT" build

echo "==> Installing bagent and bgt to $INSTALL_DIR"
mkdir -p "$INSTALL_DIR"
install -m 0755 "$REPO_ROOT/bin/bagent" "$INSTALL_DIR/bagent"
install -m 0755 "$REPO_ROOT/bin/bgt"   "$INSTALL_DIR/bgt"

echo "==> Installed bagent and bgt to $INSTALL_DIR"

if ! command -v bagent >/dev/null 2>&1 || ! command -v bgt >/dev/null 2>&1; then
    echo
    echo "Note: $INSTALL_DIR is not on your PATH. Add this to your shell profile:"
    echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
    echo "Then run:  bagent --version"
fi
