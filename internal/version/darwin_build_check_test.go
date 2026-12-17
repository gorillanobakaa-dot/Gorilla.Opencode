package version

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// darwinCheck extracts the Python check that scripts/build-darwin-legacy.sh runs
// on the Mac binary (the block after "# Verify"), so it can be run here on fake
// binaries. 2026-12-17: the check reads the Mach-O symbol table and the minimum-OS
// load command and compares every import with scripts/macos1013-symbols.txt.
func darwinCheck(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("../../scripts/build-darwin-legacy.sh")
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	verify := strings.Index(text, "# Verify")
	if verify < 0 {
		t.Fatal("no '# Verify' block in the script")
	}
	open := "<<'PY'\n"
	start := strings.Index(text[verify:], open)
	if start < 0 {
		t.Fatal("no Python check after '# Verify'")
	}
	start += verify + len(open)
	end := strings.Index(text[start:], "\nPY\n")
	if end < 0 {
		t.Fatal("end of the Python check not found")
	}
	return text[start : start+end+1]
}

// fakeMachO builds a 64-bit Mach-O with an LC_BUILD_VERSION (minos) and an
// LC_SYMTAB whose undefined external symbols are imports, plus extra load
// command numbers. text is junk payload (the binary embeds lessons that quote
// missing symbols, which must not count as imports).
func fakeMachO(minos uint32, imports []string, text []byte, extra ...uint32) []byte {
	le := binary.LittleEndian
	var cmds []byte
	bv := make([]byte, 24)
	le.PutUint32(bv[0:], 0x32)
	le.PutUint32(bv[4:], 24)
	le.PutUint32(bv[8:], 1) // platform macOS
	le.PutUint32(bv[12:], minos)
	cmds = append(cmds, bv...)
	symtab := make([]byte, 24)
	le.PutUint32(symtab[0:], 0x2)
	le.PutUint32(symtab[4:], 24)
	cmds = append(cmds, symtab...)
	for _, c := range extra {
		b := make([]byte, 8)
		le.PutUint32(b[0:], c)
		le.PutUint32(b[4:], 8)
		cmds = append(cmds, b...)
	}
	h := make([]byte, 32)
	le.PutUint32(h[0:], 0xfeedfacf)
	le.PutUint32(h[16:], uint32(2+len(extra)))
	le.PutUint32(h[20:], uint32(len(cmds)))
	out := append(h, cmds...)
	out = append(out, text...)
	strtab := []byte{0}
	var syms []byte
	for _, name := range imports {
		e := make([]byte, 16)
		le.PutUint32(e[0:], uint32(len(strtab)))
		e[4] = 0x01 // N_UNDF | N_EXT
		syms = append(syms, e...)
		strtab = append(strtab, append([]byte(name), 0)...)
	}
	symoff := uint32(len(out))
	out = append(out, syms...)
	stroff := uint32(len(out))
	out = append(out, strtab...)
	so := 32 + 24 // LC_SYMTAB follows LC_BUILD_VERSION
	le.PutUint32(out[so+8:], symoff)
	le.PutUint32(out[so+12:], uint32(len(imports)))
	le.PutUint32(out[so+16:], stroff)
	le.PutUint32(out[so+20:], uint32(len(strtab)))
	return out
}

func TestDarwinBuildImportCheck(t *testing.T) {
	py := ""
	for _, name := range []string{"python3", "python"} {
		if p, err := exec.LookPath(name); err == nil {
			py = p
			break
		}
	}
	if py == "" {
		t.Skip("no python on PATH")
	}
	check := darwinCheck(t)
	dir := t.TempDir()
	allowed := filepath.Join(dir, "symbols.txt")
	if err := os.WriteFile(allowed, []byte("# test list\n_SecTrustEvaluate\n_SecTrustCreateWithCertificates\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	v1013 := uint32(10<<16 | 13<<8)
	v12 := uint32(12 << 16)
	lesson := []byte("dyld: Symbol not found: _SecTrustCopyCertificateChain\x00")
	good := []string{"_SecTrustEvaluate", "_SecTrustCreateWithCertificates"}
	cases := []struct {
		name string
		bin  []byte
		fail string // "" means the check must pass
	}{
		{"lesson text in the payload, good imports", fakeMachO(v1013, good, lesson), ""},
		{"a macOS 12 import", fakeMachO(v1013, append(good, "_SecTrustCopyCertificateChain"), nil), "_SecTrustCopyCertificateChain"},
		{"minimum OS above 10.13", fakeMachO(v12, good, nil), "above 10.13"},
		{"no import names found", fakeMachO(v1013, []string{"_other"}, nil), "import names were not found"},
		{"chained fixups", fakeMachO(v1013, good, nil, 0x80000034), "LC_DYLD_CHAINED_FIXUPS"},
		{"not a Mach-O file", []byte("#!/bin/sh\n" + strings.Repeat("x", 40)), "not a 64-bit Mach-O"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "gorilla-opencode-mac")
			if err := os.WriteFile(bin, c.bin, 0o644); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, py, "-I", "-", bin, allowed)
			cmd.Stdin = strings.NewReader(check)
			out, err := cmd.CombinedOutput()
			if c.fail == "" {
				if err != nil {
					t.Fatalf("a good binary failed: %v\n%s", err, out)
				}
				return
			}
			if err == nil || !bytes.Contains(out, []byte(c.fail)) {
				t.Fatalf("want a failure naming %q, got %v\n%s", c.fail, err, out)
			}
		})
	}
}
