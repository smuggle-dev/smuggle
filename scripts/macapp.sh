#!/usr/bin/env bash
# Assemble a macOS Smuggle.app bundle around the smuggle-tray binary.
#
#   macapp.sh <tray-binary> <version> <output.app> [goos]
#
# The tray is an LSUIElement agent: menu-bar only, no Dock icon, Spotlight-
# launchable. If [goos] is given and is not "darwin", this is a no-op (so it can
# be wired as a goreleaser build hook that runs for every target).
set -euo pipefail

BIN="${1:?usage: macapp.sh <tray-binary> <version> <output.app> [goos]}"
VERSION="${2:-dev}"
APP="${3:?missing output .app path}"
GOOS="${4:-darwin}"

if [ "$GOOS" != "darwin" ]; then
  exit 0
fi

VERSION="${VERSION#v}"                       # drop a leading v
# CFBundleVersion wants something dotted-numeric; take the leading x.y.z.
SHORT="$(printf '%s' "$VERSION" | grep -oE '^[0-9]+(\.[0-9]+){0,2}' || true)"
[ -n "$SHORT" ] || SHORT="0.0.0"

HERE="$(cd "$(dirname "$0")" && pwd)"

rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp "$BIN" "$APP/Contents/MacOS/smuggle-tray"
chmod +x "$APP/Contents/MacOS/smuggle-tray"
printf 'APPL????' > "$APP/Contents/PkgInfo"

# Icon: render the brand square, downsample into an iconset, compile to .icns.
if command -v sips >/dev/null 2>&1 && command -v iconutil >/dev/null 2>&1; then
  TMP="$(mktemp -d)"
  go run "$HERE/genicon/main.go" "$TMP/icon.png"
  ISET="$TMP/Smuggle.iconset"; mkdir -p "$ISET"
  for s in 16 32 128 256 512; do
    sips -z "$s" "$s" "$TMP/icon.png" --out "$ISET/icon_${s}x${s}.png" >/dev/null
    d=$((s * 2))
    sips -z "$d" "$d" "$TMP/icon.png" --out "$ISET/icon_${s}x${s}@2x.png" >/dev/null
  done
  iconutil -c icns "$ISET" -o "$APP/Contents/Resources/Smuggle.icns"
  rm -rf "$TMP"
fi

cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key>
  <string>Smuggle</string>
  <key>CFBundleDisplayName</key>
  <string>Smuggle</string>
  <key>CFBundleIdentifier</key>
  <string>dev.smuggle.tray</string>
  <key>CFBundleExecutable</key>
  <string>smuggle-tray</string>
  <key>CFBundleIconFile</key>
  <string>Smuggle</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleShortVersionString</key>
  <string>${SHORT}</string>
  <key>CFBundleVersion</key>
  <string>${VERSION}</string>
  <key>LSMinimumSystemVersion</key>
  <string>10.13</string>
  <key>LSUIElement</key>
  <true/>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
PLIST

echo "built $APP (version $VERSION)"
