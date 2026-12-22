#!/usr/bin/env bash
# Proves both shapes: with and without the macOS files; and that a missing Windows file fails.
set -euo pipefail
S=$(cd "$(dirname "$0")" && pwd)/check-local-build.sh
V=9.9.9; T=$(mktemp -d)
names=("gorilla-opencode-$V-windows-x86_64-setup.exe" "gorilla-opencode_${V}_amd64.deb" "gorilla-opencode-$V-1.x86_64.rpm" "gorilla-opencode-linux-x86_64.tar.gz")
mac=("gorilla-opencode-$V-mac-10.13-x86_64.zip" "gorilla-opencode-$V-mac-10.13-x86_64.pkg")
mk() { d=$1; shift; mkdir -p "$d"; for n in "$@"; do echo "$n" >"$d/$n"; done; (cd "$d"; sha256sum "$@" >LOCAL-BUILD-SHA256SUMS.txt); }
mk "$T/a" "${names[@]}" "${mac[@]}"; bash "$S" $V "$T/a" >/dev/null
[ ! -f "$T/a/MACOS-NOT-BUILT.txt" ] || { echo "FAIL: note written with mac"; exit 1; }
mk "$T/b" "${names[@]}"; bash "$S" $V "$T/b" >/dev/null
grep -q "build Mac was offline" "$T/b/MACOS-NOT-BUILT.txt" || { echo "FAIL: no note"; exit 1; }
mk "$T/c" "${names[@]:1}"; ! bash "$S" $V "$T/c" >/dev/null 2>&1 || { echo "FAIL: missing exe passed"; exit 1; }
echo "PASS: check-local-build both shapes"
