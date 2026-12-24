#!/usr/bin/env bash
# Installs the Linux candidate ($FIELDKIT_INSTALLER: .deb, .rpm or Arch .pkg.tar.zst) for real in a clean container and
# checks each item of the installer checklist on disk. Writes {id: true} to $FIELDKIT_CHECKS; an item not proven
# is left out and the release is refused. Used by release-candidate.yml and installers-proof.yml.
# Usage: verify-candidate-install.sh debian-x86_64|rpm-x86_64|arch-x86_64   (run from the repository root)
set -u
target="${1:?target}"
installer="${FIELDKIT_INSTALLER:?FIELDKIT_INSTALLER}"
out="${FIELDKIT_CHECKS:-/dev/null}"
want_version="${FIELDKIT_VERSION:-}"
declare -A ok
pass() { ok[$1]=1; echo "PASS $1"; }
fail() { echo "FAIL $1 : $2"; }
check() { local id="$1" why="$2"; shift 2; if "$@"; then pass "$id"; else fail "$id" "$why"; fi; }

app=gorilla-opencode
desktop=/usr/share/applications/$app.desktop
hicolor=/usr/share/icons/hicolor

# An older copy that would be found first: the installer has to move it aside (check no_shadow_copy).
mkdir -p /usr/local/bin && printf '#!/bin/sh\necho old\n' > /usr/local/bin/$app && chmod 755 /usr/local/bin/$app

case "$target" in
  debian-x86_64)
    apt-get update -qq && apt-get install -y -qq desktop-file-utils python3 >/dev/null
    apt-get install -y "$installer" >/dev/null || { echo "install failed"; exit 1; } ;;
  rpm-x86_64)
    dnf install -y desktop-file-utils python3 >/dev/null
    dnf install -y "$installer" >/dev/null || { echo "install failed"; exit 1; } ;;
  arch-x86_64)
    pacman -S --noconfirm --needed desktop-file-utils python >/dev/null
    pacman -U --noconfirm "$installer" >/dev/null || { echo "install failed"; exit 1; } ;;
  *) echo "unknown target $target"; exit 1 ;;
esac

if [[ -n "$want_version" ]]; then
  got="$($app --version 2>&1)"
  [[ "$got" == "v$want_version" || "$got" == "$want_version" ]] || { echo "installed program reported '$got', wanted v$want_version"; exit 1; }
fi

check usr_bin "no executable /usr/bin/$app" test -x /usr/bin/$app
check desktop_file "$desktop missing or desktop-file-validate fails" bash -c "test -f $desktop && desktop-file-validate $desktop"

icons_ok() {
  local s
  for s in 16 32 48 64 128 256; do
    [[ -s $hicolor/${s}x${s}/apps/$app.png ]] || { echo "  missing $hicolor/${s}x${s}/apps/$app.png"; return 1; }
    # a real PNG of that size, not an empty or mislabelled file
    python3 - "$hicolor/${s}x${s}/apps/$app.png" "$s" <<'PY' || { echo "  $s px icon is not a ${s}x${s} PNG"; return 1; }
import struct, sys
d = open(sys.argv[1], "rb").read(24)
w, h = struct.unpack(">II", d[16:24])
sys.exit(0 if d[:8] == b"\x89PNG\r\n\x1a\n" and w == h == int(sys.argv[2]) else 1)
PY
  done
  [[ -s $hicolor/scalable/apps/$app.svg ]] || { echo "  missing scalable svg"; return 1; }
}
check icons "icons are not in hicolor at 16,32,48,64,128,256 and scalable" icons_ok

field() { grep -m1 "^$1=" "$desktop" | cut -d= -f2-; }
terminal_entry() {
  [[ "$(field Terminal)" == false ]] || { echo "  Terminal is '$(field Terminal)', want false"; return 1; }
  local wm cls
  wm="$(field StartupWMClass)"
  [[ "$wm" == org.gorilla.OpenCode ]] || { echo "  StartupWMClass is '$wm'"; return 1; }
  # the class the program gives its terminal window (launch) must be the one the desktop entry claims
  cls="$(sed -n 's/^const windowAppID = "\(.*\)"/\1/p' cmd/launch_window_linux.go)"
  [[ "$cls" == "$wm" ]] || { echo "  launch class '$cls' != StartupWMClass '$wm'"; return 1; }
  [[ "$(field Exec)" == "$app launch" ]]
}
check terminal_entry "the .desktop is not Terminal=false + StartupWMClass=org.gorilla.OpenCode equal to the launch class" terminal_entry

menus() {
  local icon
  icon="$(field Icon)"
  [[ -n "$(field Name)" && "$(field Categories)" == *Development* && "$icon" == "$app" ]] || return 1
  ! grep -qE '^(NoDisplay|Hidden)=true' "$desktop" || return 1
  command -v "$(field Exec | cut -d' ' -f1)" >/dev/null && [[ -s $hicolor/128x128/apps/$icon.png ]]
}
check menus "the entry cannot show in menus (name, category, icon or exec is wrong)" menus

no_shadow_copy() {
  # the program found first on PATH, and the menu entry's Exec, are the one just installed; no second copy on PATH
  local all first
  # merged /usr (Debian, Arch): /bin and /sbin link to /usr/bin, so compare real files, not path names
  all="$(type -ap $app | while read -r p; do readlink -f "$p"; done | awk '!seen[$0]++')"
  first="$(printf '%s\n' "$all" | head -n1)"
  [[ "$(readlink -f "$first")" == /usr/bin/$app ]] || { echo "  first on PATH: '$first'"; return 1; }
  [[ "$(printf '%s\n' "$all" | grep -c .)" == 1 ]] || { echo "  copies on PATH: $all"; return 1; }
  [[ "$(readlink -f "$(command -v "$(field Exec | cut -d' ' -f1)")")" == /usr/bin/$app ]]
}
check no_shadow_copy "another gorilla-opencode is found first on PATH or in the menu entry" no_shadow_copy

case "$target" in
  debian-x86_64) apt-get remove -y -qq $app >/dev/null ;;
  rpm-x86_64)    dnf remove -y $app >/dev/null ;;
  arch-x86_64)   pacman -R --noconfirm $app >/dev/null ;;
esac
remove_clean() {
  ! command -v $app >/dev/null && [[ ! -e $desktop ]] && ! find $hicolor -name "$app.*" 2>/dev/null | grep -q .
}
check remove_clean "files are left after the package is removed" remove_clean

json="{"; sep=""
for id in "${!ok[@]}"; do json+="$sep\"$id\": true"; sep=", "; done
echo "$json}" > "$out"
