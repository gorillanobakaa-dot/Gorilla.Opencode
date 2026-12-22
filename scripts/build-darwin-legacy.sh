#!/usr/bin/env bash
# Build Gorilla OpenCode for Intel Macs on macOS 10.13 High Sierra (and 10.14+).
# Usage: VERSION=0.1.147 scripts/build-darwin-legacy.sh [output-path]
#   TAGS=toolbox  carry the helpers in internal/toolbox/bin/darwin-amd64.
#   MIRROR=1  fetch golang.org/x, google.golang.org, cloud.google.com,
#             go.uber.org, gopkg.in deps from their GitHub mirrors (for sandboxes that
#             block proxy.golang.org / golang.org). Never touches the repo's go.mod/go.sum.
# Idempotent: rebuilds the patched GOROOT copy every run; safe to re-run after failure.
set -euo pipefail
REPO="$(cd "$(dirname "$0")/.." && pwd)"
cd "$REPO"
OUT="${1:-$REPO/dist/gorilla-opencode-mac-10.13}"
WORK="${TMPDIR:-/tmp}/gorilla-darwin-legacy"
GR="$WORK/goroot"
export GOTOOLCHAIN=local   # a toolchain switch would bypass the patched GOROOT

SRC_GOROOT="$(go env GOROOT)"
case "$(go env GOVERSION)" in go1.24.*|go1.26.*) ;; *) echo "warn: patch written against go1.24.x and go1.26.x, have $(go env GOVERSION); anchors are checked" >&2 ;; esac

# -L follows symlinks: Debian's GOROOT (/usr/lib/go-1.24) holds relative links
# (src, api, lib, misc -> ../../share/go-1.24/...) that no longer resolve once
# copied under $WORK (2026-10-23). BSD cp takes the last of -P/-L, so -aL works there too.
rm -rf "$GR" && mkdir -p "$WORK" && cp -aL "$SRC_GOROOT" "$GR" && chmod -R u+w "$GR/src/crypto/x509" "$GR/src/cmd/link/internal/ld"
M="$GR/src/crypto/x509/internal/macos"
python3 -I - "$M/security.go" "$M/security.s" "$GR/src/crypto/x509/root_darwin.go" "$GR/src/cmd/link/internal/ld/macho.go" <<'PY'
import sys
g, s, rd, mo = sys.argv[1:5]
# UTF-8 and LF on every platform (2026-10-19): without encoding=, Python on
# Windows reads Go's sources as cp1252 and the "·" in the .s anchor below
# never matches; without newline='', it would write CRLF into the toolchain.
def read(p):
    with open(p, encoding="utf-8", newline="") as f:
        return f.read()
def write(p, text):
    with open(p, "w", encoding="utf-8", newline="") as f:
        f.write(text)
t = read(g)
a = '//go:cgo_import_dynamic x509_SecTrustEvaluateWithError SecTrustEvaluateWithError'
assert a in t, "anchor missing in security.go (Go stdlib changed; update patch)"
assert 'func SecTrustEvaluate(trustObj CFRef) (CFRef, error)' in t, "SecTrustEvaluate helper missing"
start = t.index(a)
endm = 'func x509_SecTrustEvaluateWithError_trampoline()\n'
end = t.index(endm, start) + len(endm)
new = '''// Patched for macOS 10.13: SecTrustEvaluateWithError needs 10.14+.
func SecTrustEvaluateWithError(trustObj CFRef) (int, error) {
	res, err := SecTrustEvaluate(trustObj)
	if err != nil {
		return int(err.(OSStatus).status), err
	}
	if r := uint32(res); r == 1 || r == 4 { // kSecTrustResultProceed, kSecTrustResultUnspecified
		return 0, nil
	}
	return ErrSecNotTrusted, errors.New("x509: certificate not trusted by macOS (SecTrustResultType " + strconv.Itoa(int(uint32(res))) + ")")
}
'''
write(g, t[:start] + new + t[end:])
a2 = 'TEXT ·x509_SecTrustEvaluateWithError_trampoline(SB),NOSPLIT,$0-0\n\tJMP x509_SecTrustEvaluateWithError(SB)\n'
u = read(s); assert a2 in u, "anchor missing in security.s"
u = u.replace(a2, '')
# go1.26 (macOS 12+): SecTrustCopyCertificateChain -> SecTrustGetCertificateCount/AtIndex (10.13).
t = read(g)
if 'x509_SecTrustCopyCertificateChain' in t:
    a3 = '//go:cgo_import_dynamic x509_SecTrustCopyCertificateChain'
    e3 = 'func x509_SecTrustCopyCertificateChain_trampoline()\n'
    i3 = t.index(a3); j3 = t.index(e3, i3) + len(e3)
    D = '"/System/Library/Frameworks/Security.framework/Versions/A/Security"'
    new3 = ('//go:cgo_import_dynamic x509_SecTrustGetCertificateCount SecTrustGetCertificateCount ' + D + '\n'
      '//go:cgo_import_dynamic x509_SecTrustGetCertificateAtIndex SecTrustGetCertificateAtIndex ' + D + '\n\n'
      '// Patched for macOS 10.13: SecTrustCopyCertificateChain needs 12+.\n'
      'func SecTrustGetCertificateCount(trustObj CFRef) int {\n'
      '\treturn int(syscall(abi.FuncPCABI0(x509_SecTrustGetCertificateCount_trampoline), uintptr(trustObj), 0, 0, 0, 0, 0))\n}\n'
      'func x509_SecTrustGetCertificateCount_trampoline()\n\n'
      'func SecTrustGetCertificateAtIndex(trustObj CFRef, i int) CFRef {\n'
      '\treturn CFRef(syscall(abi.FuncPCABI0(x509_SecTrustGetCertificateAtIndex_trampoline), uintptr(trustObj), uintptr(i), 0, 0, 0, 0))\n}\n'
      'func x509_SecTrustGetCertificateAtIndex_trampoline()\n')
    write(g, t[:i3] + new3 + t[j3:])
    a4 = 'TEXT ·x509_SecTrustCopyCertificateChain_trampoline(SB),NOSPLIT,$0-0\n\tJMP x509_SecTrustCopyCertificateChain(SB)\n'
    assert a4 in u, "anchor missing in security.s (CopyCertificateChain)"
    u = u.replace(a4, 'TEXT ·x509_SecTrustGetCertificateCount_trampoline(SB),NOSPLIT,$0-0\n\tJMP x509_SecTrustGetCertificateCount(SB)\n'
      'TEXT ·x509_SecTrustGetCertificateAtIndex_trampoline(SB),NOSPLIT,$0-0\n\tJMP x509_SecTrustGetCertificateAtIndex(SB)\n')
    r = read(rd)
    i = r.index('\tchainRef, err := macos.SecTrustCopyCertificateChain(trustObj)'); j = r.index('\tif len(chain[0]) == 0 {')
    r = r[:i] + ('\tfor i := 0; i < macos.SecTrustGetCertificateCount(trustObj); i++ {\n'
      '\t\tcert, err := exportCertificate(macos.SecTrustGetCertificateAtIndex(trustObj, i))\n'
      '\t\tif err != nil {\n\t\t\treturn nil, err\n\t\t}\n\t\tchain[0] = append(chain[0], cert)\n\t}\n') + r[j:]
    write(rd, r)
    # the linker writes minimum OS 12.0 into LC_BUILD_VERSION; the Air runs 10.13
    m = read(mo); b = 'version = 12<<16 | 0<<8 | 0<<0 // 12.0.0'
    assert b in m, "anchor missing in macho.go (min OS)"
    write(mo, m.replace(b, 'version = 10<<16 | 13<<8 | 0<<0 // 10.13.0 (patched)'))
write(s, u)
PY
# go1.26: the linker is a prebuilt tool; rebuild it from the patched source
if grep -q '(patched)' "$GR/src/cmd/link/internal/ld/macho.go"; then
  GOROOT="$GR" "$GR/bin/go" build -o "$(GOROOT="$GR" "$GR/bin/go" env GOTOOLDIR)/link$(go env GOEXE)" cmd/link
fi

BUILD_ARGS=()
if [ "${MIRROR:-0}" = 1 ]; then
  cp "$REPO/go.mod" "$WORK/b.mod" && cp "$REPO/go.sum" "$WORK/b.sum"
  REPL=$(python3 -I - "$REPO/go.mod" <<'PY'
import re, sys
m = [('golang.org/x/','github.com/golang/'),('google.golang.org/grpc','github.com/grpc/grpc-go'),
 ('google.golang.org/protobuf','github.com/protocolbuffers/protobuf-go'),('google.golang.org/genai','github.com/googleapis/go-genai'),
 ('google.golang.org/genproto','github.com/googleapis/go-genproto'),('cloud.google.com/go','github.com/googleapis/google-cloud-go'),
 ('go.uber.org/multierr','github.com/uber-go/multierr'),
 ('gopkg.in/yaml.v3','github.com/go-yaml/yaml/v3')]
for p, v in re.findall(r'^\s*(\S+)\s+(v\S+)', open(sys.argv[1]).read(), re.M):
    for k, r in m:
        if p.startswith(k): print(f'-replace={p}={r}{p[len(k):]}@{v}'); break
PY
)
  # shellcheck disable=SC2086
  go mod edit -modfile="$WORK/b.mod" $REPL
  export GOPROXY=direct GOSUMDB=off GOFLAGS=-mod=mod
  BUILD_ARGS=(-modfile="$WORK/b.mod")
fi

mkdir -p "$(dirname "$OUT")"
GOROOT="$GR" CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 \
  "$GR/bin/go" build "${BUILD_ARGS[@]}" ${TAGS:+-tags "$TAGS"} -trimpath -ldflags="-s -w -X github.com/opencode-ai/opencode/internal/version.Version=v${VERSION:?set VERSION, e.g. VERSION=0.1.147}" -o "$OUT" .

# Verify (2026-12-17, P54): every symbol the binary imports must be in scripts/macos1013-symbols.txt (symbols
# proven to exist on the real macOS 10.13.6 MacBook Air with dlsym, from Security, CoreFoundation and libSystem),
# and the minimum OS in the load command must be 10.13 or lower. The old check looked for one symbol only and
# passed a go1.26 binary that died with "Symbol not found: _SecTrustCopyCertificateChain" on the Air.
# Names are read from the Mach-O symbol table (undefined external entries), not by grepping the file: the binary
# embeds the project's LESSONS, which quote missing symbols. Refresh the list after a new Go or dependency:
#   ssh macair python - < a script that calls getattr(ctypes.CDLL(lib), name) for each import (see the PR for P54).
# internal/version/darwin_build_check_test.go runs this block on fake binaries.
python3 -I - "$OUT" "$REPO/scripts/macos1013-symbols.txt" <<'PY'
import struct, sys
d = open(sys.argv[1], 'rb').read()
allowed = {l.strip() for l in open(sys.argv[2], encoding='utf-8') if l.strip() and not l.startswith('#')}
if len(d) < 32 or struct.unpack_from('<I', d, 0)[0] != 0xfeedfacf: sys.exit("FAIL: not a 64-bit Mach-O file")
n = struct.unpack_from('<I', d, 16)[0]; o = 32; sym = None; minos = []
for _ in range(n):
    c, sz = struct.unpack_from('<II', d, o)
    if c == 0x80000034: sys.exit("FAIL: LC_DYLD_CHAINED_FIXUPS present (needs macOS 12)")
    if c == 0x2: sym = struct.unpack_from('<IIII', d, o + 8)
    if c == 0x32: minos.append(struct.unpack_from('<I', d, o + 12)[0])   # LC_BUILD_VERSION minos
    if c == 0x24: minos.append(struct.unpack_from('<I', d, o + 8)[0])    # LC_VERSION_MIN_MACOSX
    o += sz
if not minos: sys.exit("FAIL: no minimum-OS load command (LC_BUILD_VERSION or LC_VERSION_MIN_MACOSX)")
for v in minos:
    if v > (10 << 16 | 13 << 8): sys.exit("FAIL: minimum OS is %d.%d.%d, above 10.13 (the Air runs 10.13)" % (v >> 16, v >> 8 & 255, v & 255))
if sym is None: sys.exit("FAIL: no symbol table")
symoff, nsyms, stroff, _ = sym
imports = set()
for i in range(nsyms):
    sn, t = struct.unpack_from('<IB', d, symoff + 16 * i)
    if t & 0xe == 0 and t & 1:   # N_UNDF | N_EXT
        imports.add(d[stroff + sn:d.index(b'\0', stroff + sn)].decode('latin-1'))
if '_SecTrustEvaluate' not in imports: sys.exit("FAIL: no _SecTrustEvaluate among the imports: the import names were not found")
bad = sorted(imports - allowed)
if bad: sys.exit("FAIL: imports not in macos1013-symbols.txt (missing on macOS 10.13?): " + " ".join(bad))
PY
echo "OK: $OUT"
