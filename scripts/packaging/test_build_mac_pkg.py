"""Tests for build_mac_pkg.py: a synthetic Mach-O goes in, a .pkg comes out, and we read the package back by hand.
Run: python -m unittest scripts/packaging/test_build_mac_pkg.py   (no Mac needed; the Mac proof is release-candidate.yml)."""
import gzip
import hashlib
import re
import struct
import sys
import tempfile
import unittest
import zlib
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import build_mac_pkg as b  # noqa: E402

REPO = HERE.parents[1]


def macho(version, minos=(10, 13), build_version=False, cpu=0x01000007):
    if build_version:
        cmd = struct.pack("<IIIIII", 0x32, 24, 1, (minos[0] << 16) | (minos[1] << 8), 0, 0)
    else:
        cmd = struct.pack("<IIII", 0x24, 16, (minos[0] << 16) | (minos[1] << 8), 0)
    head = struct.pack("<IiiIIIII", 0xFEEDFACF, cpu, 3, 2, 1, len(cmd), 0, 0)
    return head + cmd + f"padding v{version} padding".encode()


def read_xar(data):
    magic, hsize, ver, clen, ulen, alg = struct.unpack(">4sHHQQI", data[:28])
    assert magic == b"xar!" and alg == 1
    toc = zlib.decompress(data[hsize:hsize + clen]).decode()
    heap = data[hsize + clen:]
    assert heap[:20] == hashlib.sha1(data[hsize:hsize + clen]).digest()
    files = {}
    for m in re.finditer(r"<file id=.*?</file>", toc):
        e = m.group(0)
        name = re.search(r"<name>(.*?)</name>", e).group(1)
        off, length, size = (int(re.search(rf"<{t}>(\d+)</{t}>", e).group(1)) for t in ("offset", "length", "size"))
        raw = zlib.decompress(heap[off:off + length])
        assert len(raw) == size
        assert re.search(r'extracted-checksum style="sha1">(\w+)<', e).group(1) == hashlib.sha1(raw).hexdigest()
        files[name] = raw
    return files


def read_cpio(data):
    data, out, pos = gzip.decompress(data), {}, 0
    while True:
        assert data[pos:pos + 6] == b"070707"
        mode = int(data[pos + 18:pos + 24], 8)
        nlen = int(data[pos + 59:pos + 65], 8)
        size = int(data[pos + 65:pos + 76], 8)
        name = data[pos + 76:pos + 76 + nlen - 1].decode()
        pos += 76 + nlen
        if name == "TRAILER!!!":
            return out
        out[name] = (mode, data[pos:pos + size])
        pos += size


def read_bom(data):
    assert data[:8] == b"BOMStore"
    nblocks, ioff, ilen, voff, vlen = struct.unpack(">IIIII", data[12:32])
    count = struct.unpack(">I", data[ioff:ioff + 4])[0]
    assert count == nblocks + 1   # the table also holds the null block 0
    table = [struct.unpack(">II", data[ioff + 4 + 8 * i:ioff + 12 + 8 * i]) for i in range(count)]
    blk = lambda i: data[table[i][0]:table[i][0] + table[i][1]]  # noqa: E731
    nvars = struct.unpack(">I", data[voff:voff + 4])[0]
    pos, names = voff + 4, {}
    for _ in range(nvars):
        idx, ln = struct.unpack(">IB", data[pos:pos + 5])
        names[data[pos + 5:pos + 5 + ln].decode()] = idx
        pos += 5 + ln
    assert set(names) == {"BomInfo", "Paths", "HLIndex", "VIndex", "Size64"}
    tree = blk(names["Paths"])
    assert tree[:4] == b"tree"
    leaf = blk(struct.unpack(">I", tree[8:12])[0])
    isleaf, n = struct.unpack(">HH", leaf[:4])
    assert isleaf == 1
    ids, paths = {}, {}
    for i in range(n):
        pidx, fidx = struct.unpack(">II", leaf[12 + 8 * i:20 + 8 * i])
        ident, info = struct.unpack(">II", blk(pidx))
        f = blk(fidx)
        ids[ident] = (struct.unpack(">I", f[:4])[0], f[4:-1].decode())
        t = blk(info)[0]
        paths[ident] = t
    full = {}
    for ident, (parent, name) in ids.items():
        parts, cur = [], ident
        while cur:
            parts.append(ids[cur][1])
            cur = ids[cur][0]
        full["/".join(reversed(parts))] = paths[ident]
    return full


class PackageTest(unittest.TestCase):
    def build(self, binary):
        d = Path(tempfile.mkdtemp())
        (d / "bin").write_bytes(binary)
        return b.build(REPO, d / "bin", "9.9.9", d / "out")

    def test_builds_and_reads_back(self):
        pkg = self.build(macho("9.9.9"))
        self.assertEqual(pkg.name, "gorilla-opencode-9.9.9-mac-10.13-x86_64.pkg")
        files = read_xar(pkg.read_bytes())
        self.assertEqual(set(files), {"PackageInfo", "Bom", "Payload", "Scripts"})
        payload = read_cpio(files["Payload"])
        for want in ("./usr/local/bin/gorilla-opencode", "./usr/local/bin/gorilla-opencode-uninstall",
                     "./Applications/Gorilla OpenCode.app/Contents/Info.plist",
                     "./Applications/Gorilla OpenCode.app/Contents/Resources/gorilla.icns"):
            self.assertIn(want, payload)
        self.assertEqual(payload["./usr/local/bin/gorilla-opencode"][0] & 0o777, 0o755)
        self.assertNotIn(b"@VERSION@", payload["./Applications/Gorilla OpenCode.app/Contents/Info.plist"][1])
        self.assertIn(b"9.9.9", payload["./usr/local/bin/gorilla-opencode-uninstall"][1])
        scripts = read_cpio(files["Scripts"])
        self.assertEqual(scripts["./postinstall"][0] & 0o777, 0o755)
        self.assertNotIn(b"\r", scripts["./postinstall"][1])
        self.assertIn(b'identifier="' + b.IDENT.encode(), files["PackageInfo"])
        bom = read_bom(files["Bom"])
        self.assertEqual(bom["."], 2)
        self.assertEqual(bom["./usr/local/bin/gorilla-opencode"], 1)
        self.assertEqual(bom["./Applications/Gorilla OpenCode.app/Contents/MacOS"], 2)
        self.assertEqual(len(bom), len(payload) - 0)

    def test_same_inputs_same_bytes(self):
        a, c = self.build(macho("9.9.9")), self.build(macho("9.9.9"))
        self.assertEqual(a.read_bytes(), c.read_bytes())

    def test_refuses_a_binary_that_needs_a_newer_mac(self):
        with self.assertRaisesRegex(b.Refused, "10.14"):
            self.build(macho("9.9.9", minos=(10, 14)))
        with self.assertRaisesRegex(b.Refused, "11.0"):
            self.build(macho("9.9.9", minos=(11, 0), build_version=True))

    def test_accepts_build_version_command_at_the_limit(self):
        self.build(macho("9.9.9", minos=(10, 13), build_version=True))

    def test_refuses_wrong_version_wrong_cpu_or_not_macho(self):
        with self.assertRaisesRegex(b.Refused, "does not carry"):
            self.build(macho("1.2.3"))
        with self.assertRaisesRegex(b.Refused, "x86_64"):
            self.build(macho("9.9.9", cpu=0x0100000C))
        with self.assertRaisesRegex(b.Refused, "Mach-O"):
            self.build(b"MZ" + b"\0" * 100)

    def test_uninstaller_keeps_the_data_folder(self):
        text = (REPO / "packaging/macos/uninstall-gorilla-opencode").read_text()
        self.assertIn("NEVER touches your data", text)
        self.assertNotRegex(text, r"rm -rf [^\n]*(\.local/share|Library/Application Support|\.config)")


if __name__ == "__main__":
    unittest.main()
