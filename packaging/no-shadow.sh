# gorilla_no_shadow VERSION KEEP -- owner rule 2026-12-17: a new install is never hidden by an old copy.
# POSIX sh. Sourced by the deb/rpm/Arch postinst and the Mac installer; tested by internal/shadow/noshadow_sh_test.go.
# Moves older copies of gorilla-opencode (on PATH, in per-user places) and their duplicate menu entries aside as
# <name>.replaced-by-VERSION. Never deletes. Says each move on stdout and in the install log.
# KEEP (and an optional third argument, e.g. the new .app) is what was just installed (never touched). GORILLA_HOMES / GORILLA_EXTRA_DIRS override the search (tests).
gorilla_no_shadow() {
  gns_ver="$1"; gns_keep="$2"; gns_keep2="${3-}"
  gns_log="${GORILLA_INSTALL_LOG:-/var/log/gorilla-opencode-install.log}"
  gns_move() {
    [ -e "$1" ] || [ -L "$1" ] || return 0
    # the same file under another name is the new install: /bin is /usr/bin on Debian, Fedora and Arch
    [ "$1" = "$gns_keep" ] || [ "$1" -ef "$gns_keep" ] && return 0
    [ -n "$gns_keep2" ] && { [ "$1" = "$gns_keep2" ] || [ "$1" -ef "$gns_keep2" ]; } && return 0
    gns_to="$1.replaced-by-$gns_ver"
    if mv "$1" "$gns_to" 2>/dev/null; then
      gns_msg="gorilla-opencode: moved older copy aside: $1 -> $gns_to"
      echo "$gns_msg"
      echo "$gns_msg" >> "$gns_log" 2>/dev/null || true
    fi
  }
  # ls fails when one of these is missing (/Users on Linux); a package script stops at the first failure
  gns_homes="${GORILLA_HOMES-$(ls -d /home/* /Users/* /root 2>/dev/null || true)}"
  for gns_h in $gns_homes; do
    gns_move "$gns_h/.local/bin/gorilla-opencode"
    gns_move "$gns_h/.gorilla-opencode/bin/gorilla-opencode"
    gns_move "$gns_h/.local/share/applications/gorilla-opencode.desktop"
    gns_move "$gns_h/Applications/Gorilla OpenCode.app"
    gns_move "$gns_h/Desktop/Gorilla OpenCode"
  done
  # a duplicate of the app in /Applications while the new one is elsewhere
  gns_move "/Applications/Gorilla OpenCode.app"
  # apt starts this with a PATH that leaves out /usr/local/bin, so it is named here
  gns_old_ifs="$IFS"; IFS=:
  for gns_d in $PATH ${GORILLA_EXTRA_DIRS-/usr/local/bin}; do
    [ -n "$gns_d" ] && gns_move "$gns_d/gorilla-opencode"
  done
  IFS="$gns_old_ifs"
}
