#!/usr/bin/env python3
"""Build the macOS installer (.pkg) on Windows or Linux, with the Python standard library only.

WHY
    Owner 2026-12-18: no release may need a physical device. pkgbuild and productbuild exist only on a Mac, so this
    writes the same flat package itself: a xar archive holding PackageInfo, Bom, Payload (gzip cpio) and Scripts.
    GitHub's macOS machine installs it for real (release-candidate.yml, target macos-x86_64).

USAGE
    python build_mac_pkg.py REPO MAC_BINARY VERSION OUTDIR
    -> OUTDIR/gorilla-opencode-VERSION-mac-10.13-x86_64.pkg

WHAT THE .pkg PLACES
    /Applications/Gorilla OpenCode.app                    the app (icon, launcher)
    /usr/local/bin/gorilla-opencode                       the program, for Terminal
    /usr/local/bin/gorilla-opencode-uninstall             the uninstaller (removes exactly the above, keeps your data)

CHECKED BY THE BUILD (not by a Mac): the binary is Mach-O x86_64, carries v<VERSION>, and its minimum macOS
(LC_VERSION_MIN_MACOSX or LC_BUILD_VERSION minos) is 10.13 or lower.
"""
import gzip
import hashlib
import io
import struct
import sys
import time
import zlib
from pathlib import Path
from xml.sax.saxutils import escape

IDENT = "io.github.gorillanobakaa-dot.gorilla-opencode"
MAX_MINOS = (10, 13)
EPOCH = 1_700_000_000  # fixed times: the same inputs give the same bytes


class Refused(Exception):
    pass


# ---------------------------------------------------------------- the binary

def macho_minos(data):
    """(cputype_ok, minos tuple or None) of a thin x86_64 Mach-O."""
    if len(data) < 32 or struct.unpack("<I", data[:4])[0] != 0xFEEDFACF:
        raise Refused("not a thin 64-bit Mach-O file")
    cpu, _sub, _ftype, ncmds = struct.unpack("<iiII", data[4:20])
    if cpu != 0x01000007:
        raise Refused("not an x86_64 binary")
    off, minos = 32, None
    for _ in range(ncmds):
        cmd, size = struct.unpack("<II", data[off:off + 8])
        if cmd == 0x24:  # LC_VERSION_MIN_MACOSX
            v = struct.unpack("<I", data[off + 8:off + 12])[0]
            minos = (v >> 16, (v >> 8) & 255)
        elif cmd == 0x32:  # LC_BUILD_VERSION: platform, minos
            plat, v = struct.unpack("<II", data[off + 8:off + 16])
            if plat == 1:
                minos = (v >> 16, (v >> 8) & 255)
        off += size
    return minos


def check_binary(path, version):
    data = Path(path).read_bytes()
    minos = macho_minos(data)
    if minos is None:
        raise Refused("the binary names no minimum macOS version")
    if minos > MAX_MINOS:
        raise Refused(f"the binary needs macOS {minos[0]}.{minos[1]} or later; the limit is 10.13")
    if f"v{version}".encode() not in data:
        raise Refused(f"the binary does not carry v{version}")
    return minos


# ---------------------------------------------------------------- the tree

class Node:
    def __init__(self, path, kind, mode, data=b"", link=""):
        self.path, self.kind, self.mode, self.data, self.link = path, kind, mode, data, link


def tree(repo, binary, version):
    mac = Path(repo) / "packaging" / "macos"
    app = "Applications/Gorilla OpenCode.app/Contents"
    info = (mac / "Info.plist").read_bytes().replace(b"@VERSION@", version.encode())

    def f(rel, data, mode=0o755):
        return Node(rel, "file", mode, lf(data))

    def d(rel, mode=0o755):
        return Node(rel, "dir", mode)

    return [
        d("Applications", 0o775), d("Applications/Gorilla OpenCode.app"), d(app), d(app + "/MacOS"),
        f(app + "/MacOS/gorilla-opencode-launch", (mac / "gorilla-opencode-launch").read_bytes()),
        f(app + "/Info.plist", info, 0o644), d(app + "/Resources"),
        Node(app + "/Resources/Gorilla OpenCode.command", "file", 0o755,
             lf((mac / "Gorilla OpenCode.command").read_bytes())),
        Node(app + "/Resources/gorilla.icns", "file", 0o644, (mac / "gorilla.icns").read_bytes()),
        d("usr"), d("usr/local"), d("usr/local/bin"),
        Node("usr/local/bin/gorilla-opencode", "file", 0o755, Path(binary).read_bytes()),
        f("usr/local/bin/gorilla-opencode-uninstall",
          (mac / "uninstall-gorilla-opencode").read_bytes().replace(b"@VERSION@", version.encode())),
    ]


def lf(data):
    return data.replace(b"\r\n", b"\n")


# ---------------------------------------------------------------- cpio (odc), gzip

def cpio(entries):
    """entries: (name, mode_with_type_bits, data). Names start with ./ ; odc format, uid/gid 0."""
    out, ino = io.BytesIO(), 0
    for name, mode, data in entries + [("TRAILER!!!", 0, b"")]:
        ino += 1
        nm = name.encode() + b"\0"
        nlink = 2 if (mode & 0o170000) == 0o040000 else 1
        size = 0 if (mode & 0o170000) == 0o040000 else len(data)
        out.write(b"070707" + b"%06o%06o%06o%06o%06o%06o%06o%011o%06o%011o"
                  % (0, ino, mode, 0, 0, nlink, 0, EPOCH, len(nm), size))
        out.write(nm + (data if size else b""))
    return out.getvalue()


def gz(data):
    buf = io.BytesIO()
    with gzip.GzipFile(fileobj=buf, mode="wb", mtime=0, compresslevel=9) as z:
        z.write(data)
    return buf.getvalue()


def type_bits(n):
    return {"dir": 0o040000, "file": 0o100000, "link": 0o120000}[n.kind] | n.mode


# ---------------------------------------------------------------- Bom (bill of materials)

def posix_cksum(data):
    """The CRC `cksum` prints (what the Bom stores for a file)."""
    table = []
    for i in range(256):
        c = i << 24
        for _ in range(8):
            c = ((c << 1) ^ 0x04C11DB7) & 0xFFFFFFFF if c & 0x80000000 else (c << 1) & 0xFFFFFFFF
        table.append(c)
    crc = 0
    for b in data:
        crc = ((crc << 8) & 0xFFFFFFFF) ^ table[((crc >> 24) ^ b) & 255]
    n = len(data)
    while n:
        crc = ((crc << 8) & 0xFFFFFFFF) ^ table[((crc >> 24) ^ n) & 255]
        n >>= 8
    return ~crc & 0xFFFFFFFF


def bom(nodes):
    """The BOMStore file, like mkbom writes it: BomInfo, Paths, HLIndex, VIndex, Size64."""
    blocks = [b""]  # block 0 is unused

    def add(b):
        blocks.append(b)
        return len(blocks) - 1

    def empty_tree():
        paths = add(struct.pack(">HHII", 1, 0, 0, 0))
        return add(b"tree" + struct.pack(">IIIIB", 1, paths, 4096, 0, 0))

    # entries: id 1 is the root "."; then every node, parents first
    ids = {"": 1}
    rows = [(1, 0, ".", "dir", 0o755, 0, 0, b"", "")]
    for n in nodes:
        parent, _, name = n.path.rpartition("/")
        ids[n.path] = len(rows) + 1
        mode = n.mode
        size = len(n.data) if n.kind == "file" else 0
        rows.append((ids[n.path], ids[parent], name, n.kind, mode, size, 0, n.data, n.link))
    infos = []
    for (i, parent, name, kind, mode, size, _x, data, link) in rows:
        t = {"file": 1, "dir": 2, "link": 3}[kind]
        crc = posix_cksum(data) if kind == "file" else (posix_cksum(link.encode()) if kind == "link" else 0)
        ln = len(link) + 1 if kind == "link" else 0
        # BOMPathInfo2: ... unknown1 u8, checksum/devType u32, linkNameLength u32, linkName
        info = struct.pack(">BBHHIIIIB", t, 1, 3, mode | {"dir": 0o040000, "file": 0o100000, "link": 0o120000}[kind],
                           0, 0, EPOCH, size, 1) + struct.pack(">II", crc, ln) + (link.encode() + b"\0" if ln else b"")
        pi = add(info)
        pidx = add(struct.pack(">II", i, pi))
        file_block = add(struct.pack(">I", parent) + name.encode() + b"\0")
        infos.append((pidx, file_block))
    leaf = add(struct.pack(">HHII", 1, len(infos), 0, 0) + b"".join(struct.pack(">II", a, b) for a, b in infos))
    paths_tree = add(b"tree" + struct.pack(">IIIIB", 1, leaf, 4096, len(infos), 0))
    bominfo = add(struct.pack(">III", 1, len(infos), 0))
    hl = empty_tree()
    vtree = empty_tree()
    vindex = add(struct.pack(">IIIB", 1, vtree, 0, 0))
    size64 = empty_tree()
    variables = [("BomInfo", bominfo), ("Paths", paths_tree), ("HLIndex", hl), ("VIndex", vindex), ("Size64", size64)]

    body, table = io.BytesIO(), [(0, 0)]
    base = 512
    body.write(b"\0" * (base - 32))
    for b in blocks[1:]:
        table.append((32 + body.tell(), len(b)))
        body.write(b)
    index_off = 32 + body.tell()
    index = struct.pack(">I", len(blocks)) + b"".join(struct.pack(">II", a, l) for a, l in table)
    index += struct.pack(">I", 0)   # the free list: no free blocks (the reader walks past the table into it)
    vars_off = index_off + len(index)
    vb = struct.pack(">I", len(variables))
    for name, idx in variables:
        vb += struct.pack(">IB", idx, len(name)) + name.encode()
    head = b"BOMStore" + struct.pack(">IIIIII", 1, len(blocks) - 1, index_off, len(index), vars_off, len(vb))
    return head + body.getvalue() + index + vb


# ---------------------------------------------------------------- xar (the flat package container)

def xar(files):
    """files: [(name, bytes)]. Each is stored zlib-compressed; the TOC is signed with SHA-1."""
    heap, entries, off = io.BytesIO(), [], 20  # the TOC checksum takes the first 20 heap bytes
    for i, (name, data) in enumerate(files, 1):
        packed = data   # stored as is, like pkgbuild does: Payload and Scripts are already gzip
        heap.write(packed)
        entries.append(
            f'<file id="{i}"><name>{escape(name)}</name><type>file</type><mode>0644</mode><uid>0</uid><gid>0</gid>'
            f'<data><offset>{off}</offset><length>{len(packed)}</length><size>{len(data)}</size>'
            f'<encoding style="application/octet-stream"/>'
            f'<archived-checksum style="sha1">{hashlib.sha1(packed).hexdigest()}</archived-checksum>'
            f'<extracted-checksum style="sha1">{hashlib.sha1(data).hexdigest()}</extracted-checksum></data></file>')
        off += len(packed)
    toc = ('<?xml version="1.0" encoding="UTF-8"?>\n<xar><toc><creation-time>2023-11-14T22:13:20</creation-time>'
           '<checksum style="sha1"><offset>0</offset><size>20</size></checksum>' + "".join(entries) + "</toc></xar>")
    ctoc = zlib.compress(toc.encode(), 9)
    head = struct.pack(">4sHHQQI", b"xar!", 28, 1, len(ctoc), len(toc.encode()), 1)
    return head + ctoc + hashlib.sha1(ctoc).digest() + heap.getvalue()


# ---------------------------------------------------------------- the package

def build(repo, binary, version, outdir):
    repo, mac = Path(repo), Path(repo) / "packaging" / "macos"
    minos = check_binary(binary, version)
    nodes = tree(repo, binary, version)
    entries = [(".", 0o040755, b"")] + [("./" + n.path, type_bits(n), n.data) for n in nodes]
    payload = gz(cpio(entries))
    scripts = gz(cpio([(".", 0o040755, b""),
                       ("./postinstall", 0o100755, lf((mac / "postinstall").read_bytes()).replace(b"@VERSION@", version.encode()))]))
    nfiles = sum(1 for n in nodes if n.kind != "dir") + len([n for n in nodes if n.kind == "dir"]) + 1
    kbytes = sum(len(n.data) for n in nodes) // 1024 + 1
    pkginfo = (f'<?xml version="1.0" encoding="utf-8"?>\n<pkg-info overwrite-permissions="true" relocatable="false" '
               f'identifier="{IDENT}" postinstall-action="none" version="{version}" format-version="2" '
               f'generator-version="gorilla-build_mac_pkg" install-location="/" auth="root">'
               f'<payload numberOfFiles="{nfiles}" installKBytes="{kbytes}"/><scripts>'
               f'<postinstall file="./postinstall"/></scripts></pkg-info>\n')
    pkg = xar([("PackageInfo", pkginfo.encode()), ("Bom", bom(nodes)), ("Payload", payload), ("Scripts", scripts)])
    out = Path(outdir)
    out.mkdir(parents=True, exist_ok=True)
    target = out / f"gorilla-opencode-{version}-mac-10.13-x86_64.pkg"
    target.write_bytes(pkg)
    print(f"binary: Mach-O x86_64, minimum macOS {minos[0]}.{minos[1]}, carries v{version}")
    print(f"OK: {target} ({len(pkg)} bytes)")
    return target


def main(argv):
    if len(argv) != 5:
        print(__doc__)
        return 2
    try:
        build(*argv[1:])
    except Refused as exc:
        print(f"REFUSED: {exc}", file=sys.stderr)
        return 3
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
