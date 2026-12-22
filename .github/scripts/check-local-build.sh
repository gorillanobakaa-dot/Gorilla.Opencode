#!/usr/bin/env bash
# Usage: check-local-build.sh VERSION DIR
# DIR holds the files downloaded from the draft release. Windows and Linux files are required; the macOS zip and pkg
# are optional (the build Mac may be offline). Checks the sha256 of every file that exists, removes the sums file and
# writes MACOS-NOT-BUILT.txt when a macOS file is absent.
set -euo pipefail
VERSION=$1; DIR=$2
cd "$DIR"
req=("gorilla-opencode-$VERSION-windows-x86_64-setup.exe" "gorilla-opencode_${VERSION}_amd64.deb"
     "gorilla-opencode-$VERSION-1.x86_64.rpm" "gorilla-opencode-linux-x86_64.tar.gz" "LOCAL-BUILD-SHA256SUMS.txt")
opt=("gorilla-opencode-$VERSION-mac-10.13-x86_64.zip" "gorilla-opencode-$VERSION-mac-10.13-x86_64.pkg")
for f in "${req[@]}"; do [ -f "$f" ] || { echo "missing required file: $f" >&2; exit 1; }; done
for f in "${req[@]:0:4}"; do grep -q -E "[ *]${f//./\\.}$" LOCAL-BUILD-SHA256SUMS.txt || { echo "no sha256 line for $f" >&2; exit 1; }; done
missing=0
for f in "${opt[@]}"; do [ -f "$f" ] || missing=1; done
sha256sum -c --ignore-missing LOCAL-BUILD-SHA256SUMS.txt
rm LOCAL-BUILD-SHA256SUMS.txt
if [ "$missing" = 1 ]; then
  echo "macOS: not built this release, the build Mac was offline" | tee MACOS-NOT-BUILT.txt
fi
ls -l
