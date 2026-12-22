#!/usr/bin/env python3
# Version: 1.0.0 · updated 26-10-25
"""Build the .deb and .rpm on a machine without dpkg-deb or rpmbuild (Windows), with nfpm.

WHY (2026-10-25)
    v0.1.152 was released from a Windows laptop. scripts/build-deb.sh and build-rpm.sh need
    dpkg-deb, rpmbuild and a Linux binary they can run; and on Windows the exec bit of a staged
    file is not kept, so running those scripts there would make packages with wrong modes. The
    owner asked for the same packages as the Linux machine. This lays out the SAME files as
    build-deb.sh (paths, modes, control fields, postinst/postrm), with every mode written down,
    and packs them with nfpm (Go, no system tools). The .rpm holds the same files as the .deb,
    as build-rpm.sh makes it.

KEEP IN STEP
    The file list mirrors scripts/build-deb.sh. --compare <a .deb built on Linux> checks the
    layout against a real one: every path in it must be here too (the version-named release
    notes excepted), and the modes must match.

USAGE
    python scripts/build-packages-nfpm.py <version> <linux-binary> <out-dir> [--compare old.deb]
"""
import argparse
import fnmatch
import io
import os
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DOC = "/usr/share/doc/gorilla-opencode"

DOCS = ["docs/CONTROL-AND-COST.md", "docs/COMMANDS.md", "docs/SESSIONS-AND-STORAGE.md", "docs/CODE-REVIEW.md",
        "docs/FOOTPRINT.md", "docs/SATELLITE.md", "docs/SHELL-SAFETY.md", "docs/SECURITY-AUDIT-2026-08-18.md",
        "docs/OSINT-RESEARCH.md", "docs/OSINT-DOCTRINE.md", "docs/OSINT-SOURCE-CATALOG.md",
        "docs/FIND-TOOL-METRICS.md"]

POSTINST = """#!/bin/sh
set -e
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -f -t /usr/share/icons/hicolor || true
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database /usr/share/applications || true
"""
PFIND = """#!/bin/sh
exec python3 /usr/share/gorilla-opencode/pfind.py "$@"
"""
DESCRIPTION = """Terminal AI coding agent (revived original OpenCode)
The original MIT-licensed Go OpenCode by Kujtim Hoxha, revived and
kept working with 2026 AI providers: NVIDIA NIM, Google Gemini 3,
local models via Ollama, and the originally supported providers.
No telemetry, no accounts; bring your own API keys.

Dual-track documentation (plain-language and developer) is installed
under /usr/share/doc/gorilla-opencode."""


def layout(binary: Path, gen: Path) -> list:
    """[(src, dst, mode)] - the files build-deb.sh installs, in its order."""
    f = [(binary, "/usr/bin/gorilla-opencode", 0o755)]
    for s in (16, 32, 48, 64, 128, 256, 512, 1024):   # every installer checklist size (16-256) plus the large ones
        f.append((ROOT / f"internal/assets/icons/gorilla-opencode-{s}.png",
                  f"/usr/share/icons/hicolor/{s}x{s}/apps/gorilla-opencode.png", 0o644))
    f.append((ROOT / "internal/assets/icons/gorilla-opencode.svg",
              "/usr/share/icons/hicolor/scalable/apps/gorilla-opencode.svg", 0o644))
    f.append((ROOT / "packaging/gorilla-opencode.desktop", "/usr/share/applications/gorilla-opencode.desktop", 0o644))
    f.append((ROOT / "packaging/setup-searxng.sh", "/usr/share/gorilla-opencode/setup-searxng.sh", 0o755))
    f.append((ROOT / "internal/llm/tools/pfind.py", "/usr/share/gorilla-opencode/pfind.py", 0o644))
    wrap = gen / "pfind"
    wrap.write_bytes(PFIND.encode())
    f.append((wrap, "/usr/bin/pfind", 0o755))
    f.append((ROOT / "README.md", f"{DOC}/README.md", 0o644))
    f.append((ROOT / "Changelogs/DOCUMENTATION.dual-track.md", f"{DOC}/DOCUMENTATION.dual-track.md", 0o644))
    f.append((ROOT / "PHILOSOPHY.md", f"{DOC}/PHILOSOPHY.md", 0o644))
    f.append((ROOT / "LICENSE", f"{DOC}/copyright", 0o644))
    for d in DOCS:
        f.append((ROOT / d, f"{DOC}/{Path(d).name}", 0o644))
    # Case-sensitive, as bash globs on Linux: Windows' glob would also take
    # LAYMAN-RELEASE-NOTES-v0.1.34.md, which the Linux .deb never carried.
    names = sorted(os.listdir(ROOT / "Changelogs"))
    for pattern in ("CHANGELOG*.md", "*release-notes*.md"):
        for n in names:
            if fnmatch.fnmatchcase(n, pattern):
                f.append((ROOT / "Changelogs" / n, f"{DOC}/{n}", 0o644))
    if (ROOT / "docs/SETTINGS.md").is_file():
        f.append((ROOT / "docs/SETTINGS.md", f"{DOC}/SETTINGS.md", 0o644))
    missing = [str(s) for s, _, _ in f if not Path(s).is_file()]
    if missing:
        sys.exit("missing source file(s): " + ", ".join(missing))
    return f


def maintainer() -> str:
    """The Maintainer line of scripts/build-deb.sh: one source, and no second copy of it here."""
    m = re.search(r"^Maintainer: (.+)$", (ROOT / "scripts/build-deb.sh").read_text(encoding="utf-8"), re.M)
    if not m:
        sys.exit("no Maintainer: line in scripts/build-deb.sh")
    return m.group(1).strip()


def nfpm_yaml(version: str, files: list, gen: Path, release: str = "") -> str:
    """release "" for the .deb (Version: 0.1.152, as dpkg-deb wrote it), "1" for the .rpm (Release: 1)."""
    (gen / "postinst").write_bytes(POSTINST.encode())
    # owner rule 2026-12-17: a new install is never hidden by an old copy (install/upgrade only: deb "configure", rpm 1 or 2)
    snippet = (ROOT / "packaging/no-shadow.sh").read_text(encoding="utf-8")
    call = f"case \"$1\" in configure|1|2) gorilla_no_shadow '{version}' /usr/bin/gorilla-opencode ;; esac\n"
    (gen / "postinstall").write_bytes((POSTINST + snippet + call).encode())
    q = lambda p: str(p).replace("\\", "/")
    lines = [
        "name: gorilla-opencode", "arch: amd64", "platform: linux", f'version: "{version}"'] + (
        [f'release: "{release}"'] if release else []) + [
        "section: devel", "priority: optional", f'maintainer: "{maintainer()}"',
        "homepage: https://github.com/gorillanobakaa-dot/Gorilla.Opencode", "license: MIT",
        "description: |"] + ["  " + l if l else "  ." for l in DESCRIPTION.splitlines()] + [
        "depends: [lynx, python3, ripgrep, 'xclip | xsel | wl-clipboard', 'xterm | foot | kitty | alacritty']",
        "overrides:", "  rpm:", "    depends: [python3, lynx, ripgrep, xterm]", "    recommends: [xclip]",
        # xz, as dpkg-deb and rpmbuild compress by default: gzip made the .deb 27 MB instead of ~20 MB,
        # a cost in download time on the slow links this program is built for.
        "deb:", "  compression: xz", "rpm:", "  compression: xz",
        "scripts:", f'  postinstall: "{q(gen / "postinstall")}"', f'  postremove: "{q(gen / "postinst")}"',
        "contents:"]
    for src, dst, mode in files:
        lines += [f'  - src: "{q(src)}"', f'    dst: "{dst}"', "    file_info:", f"      mode: 0{mode:o}",
                  "      owner: root", "      group: root"]
    return "\n".join(lines) + "\n"


def ar_members(raw: bytes) -> list:
    """[(name, header bytes, body)] of an ar archive."""
    assert raw[:8] == b"!<arch>\n", "not an ar archive"
    out, pos = [], 8
    while pos < len(raw):
        head = raw[pos:pos + 60]
        size = int(head[48:58].strip())
        out.append((head[:16].strip().decode(), head, raw[pos + 60:pos + 60 + size]))
        pos += 60 + size + (size & 1)
    return out


# xz -9e for the .deb's data. Owner's decision, 2026-10-25, from the v0.1.152 measurement of the same tar:
# nfpm's own xz 25.3 MB, -6 (dpkg-deb's default) 22.2 MB, -9e 17.6 MB. The cost is paid by the builder
# (slower compression) and by the installing machine (~65 MB of memory to unpack instead of ~9 MB);
# the 4.6 MB is paid by every person downloading over a slow or metered link. build-deb.sh asks
# dpkg-deb for the same (-Zxz -z9 -Sextreme).
XZ_PRESET = 9 | __import__("lzma").PRESET_EXTREME
XZ_NAME = "xz -9e"


def _xz_fit(raw: bytes) -> bytes:
    """xz -9e with the smallest power-of-two dictionary that holds the content (what xz itself does for a small
    input; Python's preset 9 always asks for 64 MiB, which fieldkit xzcheck rejects for control.tar.xz)."""
    import lzma
    dict_size = 1 << 12
    while dict_size < min(len(raw), 64 << 20):
        dict_size <<= 1
    return lzma.compress(raw, format=lzma.FORMAT_XZ, check=lzma.CHECK_CRC64,
                         filters=[{"id": lzma.FILTER_LZMA2, "preset": XZ_PRESET, "dict_size": dict_size}])


def fit_control(deb: Path) -> None:
    """control.tar.xz again with a dictionary that fits its content; data.tar.xz is left as it is. For a .deb made
    by dpkg-deb (scripts/build-deb.sh): -z9 -Sextreme gives every member a 64 MiB dictionary, the 1 KiB control
    archive too, and dpkg-deb has no option for one member (fieldkit xzcheck refused it, 2026-11-10)."""
    import lzma
    parts = []
    for name, head, body in ar_members(deb.read_bytes()):
        if name == "control.tar.xz":
            body = _xz_fit(lzma.decompress(body))
            head = head[:48] + f"{len(body):<10}".encode() + head[58:]
        parts.append(head + body + (b"\n" if len(body) & 1 else b""))
    deb.write_bytes(b"!<arch>\n" + b"".join(parts))


def recompress_deb(deb: Path) -> None:
    """data.tar.xz and control.tar.xz again at XZ_PRESET, each with a dictionary that fits its content."""
    import lzma
    parts = []
    for name, head, body in ar_members(deb.read_bytes()):
        if name in ("data.tar.xz", "control.tar.xz"):
            body = _xz_fit(lzma.decompress(body))
            head = head[:48] + f"{len(body):<10}".encode() + head[58:]
        parts.append(head + body + (b"\n" if len(body) & 1 else b""))
    deb.write_bytes(b"!<arch>\n" + b"".join(parts))


def deb_members(deb: Path) -> dict:
    """{path: mode} of the data tarball inside a .deb (ar archive), files and links only."""
    raw = deb.read_bytes()
    assert raw[:8] == b"!<arch>\n", f"{deb}: not an ar archive"
    pos = 8
    while pos < len(raw):
        name, size = raw[pos:pos + 16].strip().decode(), int(raw[pos + 48:pos + 58].strip())
        body = raw[pos + 60:pos + 60 + size]
        pos += 60 + size + (size & 1)
        if name.startswith("data.tar"):
            mode = "r:xz" if name.endswith(".xz") else "r:gz" if name.endswith(".gz") else \
                   "r:zst" if name.endswith(".zst") else "r"
            if mode == "r:zst":
                import zstandard  # only for a zstd-compressed .deb
                body = zstandard.ZstdDecompressor().decompress(body, max_output_size=1 << 30)
                mode = "r"
            with tarfile.open(fileobj=io.BytesIO(body), mode=mode) as t:
                return {"/" + m.name.lstrip("./"): m.mode & 0o7777 for m in t.getmembers() if m.isfile() or m.issym()}
    raise SystemExit(f"{deb}: no data.tar member")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("version")
    ap.add_argument("binary")
    ap.add_argument("out")
    ap.add_argument("--compare", help="a .deb built on Linux by scripts/build-deb.sh")
    a = ap.parse_args()
    version, binary, out = a.version.lstrip("v"), Path(a.binary).resolve(), Path(a.out).resolve()
    if f"v{version}".encode() not in binary.read_bytes():
        sys.exit(f"{binary} does not carry the stamp v{version}")
    nfpm = shutil.which("nfpm") or sys.exit("nfpm not found (go install github.com/goreleaser/nfpm/v2/cmd/nfpm)")
    out.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        gen = Path(tmp)
        files = layout(binary, gen)
        targets = {"deb": out / f"gorilla-opencode_{version}_amd64.deb",
                   "rpm": out / f"gorilla-opencode-{version}-1.x86_64.rpm"}
        for packager, target in targets.items():
            cfg = gen / f"nfpm-{packager}.yaml"
            cfg.write_text(nfpm_yaml(version, files, gen, "" if packager == "deb" else "1"), encoding="utf-8")
            r = subprocess.run([nfpm, "package", "-f", str(cfg), "-p", packager, "-t", str(target)],
                               capture_output=True, text=True)
            if r.returncode != 0 or not target.is_file():
                sys.exit(f"nfpm {packager} failed:\n{r.stdout}\n{r.stderr}")
            if packager == "deb":
                recompress_deb(target)
    want = {dst: mode for _, dst, mode in files}
    # The release's own notes must be in the package: twice (v0.1.39, v0.1.111) a glob silently
    # dropped exactly these while the older notes kept the folder looking full.
    # A build between releases is stamped git-describe style (0.1.172-98-gfbd256a9); its notes are those of the
    # release it follows (v0.1.172), the newest ones written.
    base = re.sub(r"-\d+-g[0-9a-f]+$", "", version)
    own = [f"{DOC}/v{base}-release-notes.layman.md", f"{DOC}/v{base}-release-notes.developer.md"]
    if [p for p in own if p not in want]:
        sys.exit(f"this release's notes are not in the package: {[p for p in own if p not in want]}")
    got = deb_members(targets["deb"])
    if got != want:
        sys.exit(f"the .deb does not hold the planned files: missing {sorted(set(want) - set(got))}, "
                 f"extra {sorted(set(got) - set(want))}, modes {[(k, oct(got[k])) for k in want if k in got and got[k] != want[k]]}")
    import lzma
    data = next(b for n, _, b in ar_members(targets["deb"].read_bytes()) if n.startswith("data.tar"))
    # Measured against the smallest xz can make, written out here, not against XZ_PRESET: a check that
    # reads the setting it checks passes whatever the setting is.
    best = len(lzma.compress(lzma.decompress(data), preset=9 | lzma.PRESET_EXTREME))
    if len(data) > best * 1.01:
        sys.exit(f"the .deb's data is {len(data):,} bytes where {XZ_NAME} makes {best:,}: a heavier download")
    print(f"deb: {targets['deb'].name}  {len(got)} files, modes as planned, data {len(data):,} bytes ({XZ_NAME})")
    print(f"rpm: {targets['rpm'].name}  ({targets['rpm'].stat().st_size:,} bytes)")
    if a.compare:
        old = deb_members(Path(a.compare))
        # Everything the older package had must be here (release notes accumulate, so its notes
        # too); only this release's own notes may be new.
        notes = re.compile(r"/v[0-9.]+-release-notes")
        only_old = sorted(set(old) - set(got))
        only_new = sorted(p for p in set(got) - set(old) if not notes.search(p))
        modes = sorted((p, oct(old[p]), oct(got[p])) for p in set(old) & set(got) if old[p] != got[p])
        if only_old or modes:
            sys.exit(f"differs from {Path(a.compare).name}: missing here {only_old}; mode differences {modes}")
        print(f"same layout as {Path(a.compare).name}: {len(set(old) & set(got))} paths in common, same modes"
              + (f"; new here: {only_new}" if only_new else ""))
    return 0


if __name__ == "__main__":
    sys.exit(main())
