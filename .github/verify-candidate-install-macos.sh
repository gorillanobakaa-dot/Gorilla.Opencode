#!/bin/bash
# Installs the Mac candidate ($FIELDKIT_INSTALLER, the .pkg) for real on a GitHub macOS runner, checks each item of the
# installer checklist on disk, runs the uninstaller and checks the removal. Writes {id: true} to $FIELDKIT_CHECKS; an
# item not proven is left out and the release is refused. Used by release-candidate.yml (target macos-x86_64).
# Honest limit: GitHub has no macOS 10.13 machine. This runs on a newer macOS (the runner's); that the program
# starts on 10.13 itself is shown by the build, which refuses a binary whose minimum macOS (Mach-O minos) is above 10.13.
set -u
installer="${FIELDKIT_INSTALLER:?FIELDKIT_INSTALLER}"
out="${FIELDKIT_CHECKS:-/dev/null}"
want_version="${FIELDKIT_VERSION:-}"
declare -A ok
pass() { ok[$1]=1; echo "PASS $1"; }
fail() { echo "FAIL $1 : $2"; }
check() { local id="$1" why="$2"; shift 2; if "$@"; then pass "$id"; else fail "$id" "$why"; fi; }

APP="/Applications/Gorilla OpenCode.app"
BIN=/usr/local/bin/gorilla-opencode
UNINST=/usr/local/bin/gorilla-opencode-uninstall
IDENT=io.github.gorillanobakaa-dot.gorilla-opencode
USER_NAME="$(stat -f %Su /dev/console)"
HOME_DIR="$(dscl . -read "/Users/$USER_NAME" NFSHomeDirectory | awk '{print $2}')"
echo "runner: $(sw_vers -productName) $(sw_vers -productVersion) $(uname -m); console user $USER_NAME ($HOME_DIR)"
echo "NOTE: macOS 10.13 cannot run on GitHub runners; this proof runs on the runner's macOS. 10.13 support is the build's minos check."

# A data folder the uninstall must leave alone.
mkdir -p "$HOME_DIR/.gorilla-opencode" && echo keep > "$HOME_DIR/.gorilla-opencode/uninstall-canary"

diagnose() {   # what the Mac itself makes of the package, short, the most telling lines LAST (the log view keeps the tail)
  echo "== diagnostics =="
  d="$(mktemp -d)/expanded"
  pkgutil --expand "$installer" "$d" 2>&1 | tail -3
  echo "-- crash reports"
  for r in $(ls -t /Library/Logs/DiagnosticReports/*.ips 2>/dev/null | head -2); do
    echo "$r"; grep -oE '"(procName|exception|termination|path)" *: *[^,]{0,120}' "$r" | head -5
  done
  echo "-- payload files"; pkgutil --payload-files "$installer" 2>&1 | head -8
  echo "-- lsbom"; lsbom -p MUGsf "$d/Bom" 2>&1 | head -8
  echo "-- install.log"; sudo grep -iE "installer|PackageKit|gorilla|error|fail" /var/log/install.log 2>&1 | tail -12 | cut -c1-200
}
sudo installer -pkg "$installer" -target / -verbose || { echo "install failed"; diagnose; exit 1; }
sudo grep "gorilla-opencode:" /var/log/install.log | tail -10 || true

if [[ -n "$want_version" ]]; then
  got="$($BIN --version 2>&1)"
  [[ "$got" == "v$want_version" || "$got" == "$want_version" ]] || { echo "installed program reported '$got', wanted v$want_version"; exit 1; }
  echo "--version: $got"
fi

app_bundle() {
  [[ -s "$APP/Contents/Resources/gorilla.icns" && -x "$APP/Contents/MacOS/gorilla-opencode-launch" ]] || return 1
  plutil -lint "$APP/Contents/Info.plist" >/dev/null || return 1
  [[ "$(/usr/libexec/PlistBuddy -c 'Print :CFBundleIconFile' "$APP/Contents/Info.plist")" == gorilla* ]]
}
check app_bundle "no valid Gorilla OpenCode.app with its .icns in /Applications" app_bundle

launchpad() {
  local lsr=/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister
  [[ "$(/usr/libexec/PlistBuddy -c 'Print :CFBundlePackageType' "$APP/Contents/Info.plist")" == APPL ]] || return 1
  [[ -n "$(/usr/libexec/PlistBuddy -c 'Print :CFBundleName' "$APP/Contents/Info.plist")" ]] || return 1
  "$lsr" -f "$APP" 2>/dev/null; "$lsr" -dump 2>/dev/null | grep -q "/Applications/Gorilla OpenCode.app"
}
check launchpad_spotlight "the app is not registered with Launch Services (Launchpad, Spotlight)" launchpad

check desktop_icon "no Desktop icon pointing at the app" bash -c "[ \"\$(readlink '$HOME_DIR/Desktop/Gorilla OpenCode')\" = '$APP' ]"
check on_path "gorilla-opencode is not on PATH" bash -c "PATH=/usr/bin:/bin:/usr/local/bin command -v gorilla-opencode >/dev/null && gorilla-opencode --version >/dev/null"
check dock "the app is not in the Dock list" bash -c "sudo -u '$USER_NAME' defaults read com.apple.dock persistent-apps | grep -q 'Gorilla%20OpenCode.app'"

sudo "$UNINST" --yes || echo "uninstaller exit $?"
removed() {
  [[ ! -e "$APP" && ! -e "$BIN" && ! -e "$UNINST" && ! -e "$HOME_DIR/Desktop/Gorilla OpenCode" ]] || return 1
  ! pkgutil --pkg-info "$IDENT" >/dev/null 2>&1 || return 1
  ! sudo -u "$USER_NAME" defaults read com.apple.dock persistent-apps | grep -q 'Gorilla%20OpenCode.app' || return 1
  [[ "$(cat "$HOME_DIR/.gorilla-opencode/uninstall-canary" 2>/dev/null)" == keep ]]   # the data folder stays
}
check uninstall_clean "files, the Desktop icon, the Dock entry or the receipt are left after the uninstall, or the data folder was touched" removed

json="{"; sep=""
for id in "${!ok[@]}"; do json+="$sep\"$id\": true"; sep=", "; done
echo "$json}" > "$out"
