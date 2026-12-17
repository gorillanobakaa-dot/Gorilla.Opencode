#!/bin/bash
# Builds the macOS installer: gorilla-opencode-VERSION-mac-10.13-x86_64.pkg (macOS 10.13 and later, Intel).
# Run on a Mac (pkgbuild and productbuild ship with macOS). Usage:
#   packaging/macos/build-pkg.sh VERSION PATH/TO/darwin-amd64-binary OUTDIR
# What the .pkg installs, like any normal Mac app:
#   /Applications/Gorilla OpenCode.app   the app with the gorilla icon: Launchpad, Spotlight, Finder, Dock when open
#   /usr/local/bin/gorilla-opencode      the program, for Terminal
# Its postinstall script puts the app in the Dock and on the Desktop of the person installing, and moves any older
# copy that would hide the new one (~/.local/bin, ~/Applications) aside, never deleting it.
set -euo pipefail
VERSION="${1:?VERSION}"; BIN="${2:?binary}"; OUT="${3:?outdir}"
HERE="$(cd "$(dirname "$0")" && pwd)"
WORK="$(mktemp -d)"; trap 'rm -rf "$WORK"' EXIT
ROOT="$WORK/root"; APP="$ROOT/Applications/Gorilla OpenCode.app/Contents"
mkdir -p "$APP/MacOS" "$APP/Resources" "$ROOT/usr/local/bin" "$WORK/scripts" "$OUT"
sed "s/@VERSION@/$VERSION/g" "$HERE/Info.plist" > "$APP/Info.plist"
cp "$HERE/gorilla-opencode-launch" "$APP/MacOS/"
cp "$HERE/gorilla.icns" "$APP/Resources/"
cp "$HERE/Gorilla OpenCode.command" "$APP/Resources/"
cp "$BIN" "$ROOT/usr/local/bin/gorilla-opencode"
chmod 755 "$APP/MacOS/gorilla-opencode-launch" "$APP/Resources/Gorilla OpenCode.command" "$ROOT/usr/local/bin/gorilla-opencode"
sed "s/@VERSION@/$VERSION/g" "$HERE/postinstall" > "$WORK/scripts/postinstall"
chmod 755 "$WORK/scripts/postinstall"
pkgbuild --root "$ROOT" --scripts "$WORK/scripts" --identifier io.github.gorillanobakaa-dot.gorilla-opencode \
  --version "$VERSION" --install-location / "$WORK/component.pkg"
productbuild --package "$WORK/component.pkg" "$OUT/gorilla-opencode-$VERSION-mac-10.13-x86_64.pkg"
ls -l "$OUT/gorilla-opencode-$VERSION-mac-10.13-x86_64.pkg"
