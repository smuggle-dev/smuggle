#!/bin/sh
# smuggle CLI installer.
#   curl -fsSL https://raw.githubusercontent.com/smuggle-dev/smuggle/main/scripts/install.sh | sh
#
# Detects OS/arch, downloads the matching release archive from GitHub, verifies
# the checksum, and installs `smuggle` to a bin dir on your PATH. Override with:
#   SMUGGLE_VERSION=v0.2.0   pin a version (default: latest)
#   SMUGGLE_INSTALL_DIR=...  install location (default: /usr/local/bin, else ~/.local/bin)
set -eu

REPO="smuggle-dev/smuggle"
BIN="smuggle"

err() { echo "install: $*" >&2; exit 1; }
have() { command -v "$1" >/dev/null 2>&1; }

# --- detect platform -------------------------------------------------------
os="$(uname -s)"
case "$os" in
  Linux)  os="linux" ;;
  Darwin) os="darwin" ;;
  *)      err "unsupported OS: $os (Windows: use the .zip from GitHub Releases)" ;;
esac

arch="$(uname -m)"
case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  arm64|aarch64) arch="arm64" ;;
  *) err "unsupported architecture: $arch" ;;
esac

# --- resolve version -------------------------------------------------------
version="${SMUGGLE_VERSION:-}"
if [ -z "$version" ]; then
  version="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" \
    | grep -o '"tag_name": *"[^"]*"' | head -1 | cut -d'"' -f4)"
  [ -n "$version" ] || err "could not determine latest version; set SMUGGLE_VERSION"
fi
num="${version#v}" # strip leading v for archive names

# --- choose install dir ----------------------------------------------------
dir="${SMUGGLE_INSTALL_DIR:-}"
if [ -z "$dir" ]; then
  if [ -w /usr/local/bin ] 2>/dev/null; then dir="/usr/local/bin"; else dir="$HOME/.local/bin"; fi
fi
mkdir -p "$dir"

# --- download + verify + install ------------------------------------------
archive="${BIN}_${num}_${os}_${arch}.tar.gz"
base="https://github.com/$REPO/releases/download/$version"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "Downloading $BIN $version ($os/$arch)..."
curl -fsSL "$base/$archive" -o "$tmp/$archive" || err "download failed: $base/$archive"

if curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt" 2>/dev/null; then
  ( cd "$tmp" && grep " $archive\$" checksums.txt | { have sha256sum && sha256sum -c - || shasum -a 256 -c -; } ) \
    >/dev/null 2>&1 || err "checksum verification failed"
  echo "Checksum verified."
fi

tar -xzf "$tmp/$archive" -C "$tmp"
install -m 0755 "$tmp/$BIN" "$dir/$BIN"
echo "Installed $BIN to $dir/$BIN"

case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "NOTE: $dir is not on your PATH. Add it:  export PATH=\"$dir:\$PATH\"" ;;
esac
echo "Run: $BIN --version"
