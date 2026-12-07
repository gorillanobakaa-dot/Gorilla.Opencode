"""One call for many files, one hidden console, and no finding lost (batch.py). Run: python tests/test_batch.py"""
import os
import subprocess
import sys
import tempfile
import threading
import time

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
sys.path.insert(0, ROOT)
import batch  # noqa: E402
import code_review as cr  # noqa: E402

FILES = 300

# Stands for an analyser that takes several files: one gcc-style line for each bad file, a crash on a broken one.
FAKE = """
import sys
found = 0
for path in sys.argv[1:]:
    if path.startswith("-"):
        continue
    text = open(path).read()
    if "crash" in text:
        raise RuntimeError("broken analyser")
    if "bad" in text:
        found = 1
        print(f"{path}:1:1: E101 bad line")
sys.exit(found)
"""

# A parent with no console that starts many console programs.
DRIVER = """
import sys
sys.path.insert(0, sys.argv[1])
import batch, code_review as cr
if sys.argv[3] == "ours":
    batch.ensure_console()
root, count = sys.argv[2], int(sys.argv[4])
jobs = [cr.Job(tool_id="vulture", target_path=root, argv=[sys.executable, "-c", "import time; time.sleep(0.3)"],
               log_path=root + "/log%d.txt" % n, cwd=root) for n in range(count)]
results = cr.execute_jobs(jobs, 4, 60)
sys.exit(0 if len(results) == count and not any(r.returncode for r in results) else 1)
"""


def check(label, got, want):
    ok = got == want
    print(f"  {'ok  ' if ok else 'FAIL'} {label}" + ("" if ok else f": got {got!r}, want {want!r}"))
    return ok


def jobs_for(tool, prefix, paths, root):
    results = os.path.join(root, "results-" + tool)
    os.makedirs(results, exist_ok=True)
    return [cr.make_job(cr.TOOLS_BY_ID[tool], p, prefix + [p], results, root) for p in paths]


def findings(results):
    return sorted((os.path.basename(r.job.target_path), f.line, f.rule_id, f.message)
                  for r in results for f in r.findings)


def alone(jobs):
    results = [cr.run_job(j, 60) for j in jobs]
    for r in results:
        r.findings = cr.parse_job_findings(r)
    return results


def counted(jobs):
    real, started = cr.subprocess.run, []

    def counting(*args, **kw):
        started.append(1)
        return real(*args, **kw)

    cr.subprocess.run = counting
    try:
        return cr.execute_jobs(jobs, 4, 60), len(started)
    finally:
        cr.subprocess.run = real


def write(root, name, text):
    path = os.path.join(root, name)
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)
    return path


def grouped(root):
    fake = write(root, "fake.py", FAKE)
    paths = [write(root, f"f{n:03}.c", "int main(void) { bad\n" if n % 50 == 0 else "int x;\n") for n in range(FILES)]
    good = True

    heur = [sys.executable, os.path.join(ROOT, "heuristics.py"), "brace-parity"]
    one = alone(jobs_for("brace-parity", heur, paths, root))
    many, started = counted(jobs_for("brace-parity", heur, paths, root))
    print(f"  brace-parity, {FILES} files: {len(one)} processes before, {started} now")
    good &= check("heuristics: same findings as one file at a time", findings(many), findings(one))
    good &= check("heuristics: there are findings to compare", bool(findings(one)), True)
    good &= check("heuristics: processes do not grow with the files", started <= 2, True)

    many, started = counted(jobs_for("flake8", [sys.executable, fake], paths, root))
    print(f"  line tool, {FILES} files: {FILES} processes before, {started} now")
    good &= check("line tool: one result per file", len(many), FILES)
    good &= check("line tool: the six bad files", len(findings(many)), 6)
    good &= check("line tool: processes do not grow with the files", started <= 2, True)
    good &= check("line tool: a clean file exits 0", sorted({r.returncode for r in many if not r.findings}), [0])

    some = [paths[0], write(root, "broken.c", "crash\n"), paths[50]]
    many, started = counted(jobs_for("flake8", [sys.executable, fake], some, root))
    good &= check("a broken file hides nothing", [row[0] for row in findings(many)], ["f000.c", "f050.c"])
    good &= check("a broken file: each was then run alone", started, 4)
    good &= check("a broken file stays an error", [r.returncode != 0 and not r.findings for r in many
                                                  if r.job.target_path.endswith("broken.c")], [True])

    groups = batch.plan(jobs_for("flake8", [sys.executable, fake], paths, root), limit=2000)
    good &= check("a long list is split", len(groups) > 1 and sum(map(len, groups)) == FILES, True)
    good &= check("each command fits", max(len(subprocess.list2cmdline(g[0].argv[:-1] + [j.argv[-1] for j in g]))
                                           for g in groups) <= 2000, True)

    report = (">> Issue: [B101:assert_used] Use of assert\n   Severity: Low   Confidence: High\n"
              "   Location: ./a.py:3:0\n3\tassert x\n\n----\nFiles skipped (1):\n\t./c.py (syntax error)\n")
    parts = batch.split("bandit", 1, report, ["a.py", "b.py", "c.py"], root)
    good &= check("bandit: the issue goes to its file, the skipped file runs alone",
                  (sorted(parts[0]), parts[1]), ([0], {2}))
    drive = {"parse_gcc_style": r"C:\w\a.py:3:1: E101 bad", "parse_pylint": r"C:\w\a.py:3: [E0602] bad",
             "parse_cpplint": r"C:\w\a.c:3:  bad  [build/include] [4]"}
    for parser, line in drive.items():
        got = getattr(cr.fnd, parser)(line, {})
        good &= check(f"{parser}: a path with a drive letter is read", [f.line for f in got], [3])
    good &= check("a line nobody owns: run alone", batch.split("shellcheck", 1, "oops\n", ["a.sh"], root), None)
    return good


def consoles():
    """Process ids of console hosts, and visible console windows."""
    import ctypes
    from ctypes import wintypes
    kernel, user = ctypes.windll.kernel32, ctypes.windll.user32

    class Entry(ctypes.Structure):
        _fields_ = [("size", wintypes.DWORD), ("usage", wintypes.DWORD), ("pid", wintypes.DWORD),
                    ("heap", ctypes.c_size_t), ("module", wintypes.DWORD), ("threads", wintypes.DWORD),
                    ("parent", wintypes.DWORD), ("priority", wintypes.LONG), ("flags", wintypes.DWORD),
                    ("exe", wintypes.WCHAR * 260)]

    kernel.CreateToolhelp32Snapshot.restype = wintypes.HANDLE
    snap = wintypes.HANDLE(kernel.CreateToolhelp32Snapshot(2, 0))
    entry, hosts = Entry(), set()
    entry.size = ctypes.sizeof(entry)
    more = kernel.Process32FirstW(snap, ctypes.byref(entry))
    while more:
        if entry.exe.lower() in ("conhost.exe", "openconsole.exe"):
            hosts.add(entry.pid)
        more = kernel.Process32NextW(snap, ctypes.byref(entry))
    kernel.CloseHandle(snap)
    windows = set()

    @ctypes.WINFUNCTYPE(wintypes.BOOL, wintypes.HWND, wintypes.LPARAM)
    def each(window, _):
        name = ctypes.create_unicode_buffer(64)
        user.GetClassNameW(window, name, 64)
        if name.value in ("ConsoleWindowClass", "CASCADIA_HOSTING_WINDOW_CLASS") and user.IsWindowVisible(window):
            windows.add(window)
        return True

    user.EnumWindows(each, 0)
    return hosts, windows


def watched(root, mode, count):
    """(exit code, most new console hosts at one moment, new visible windows, seconds)."""
    hosts0, windows0 = consoles()
    seen, peak, done = set(), [0], threading.Event()

    def sample():
        while not done.is_set():
            hosts, windows = consoles()
            peak[0] = max(peak[0], len(hosts - hosts0))
            seen.update(windows - windows0)
            time.sleep(0.02)

    watcher = threading.Thread(target=sample)
    watcher.start()
    t0 = time.time()
    try:
        rc = subprocess.run([sys.executable, "-c", DRIVER, ROOT, root, mode, str(count)], timeout=600,
                            creationflags=subprocess.DETACHED_PROCESS, stdin=subprocess.DEVNULL,
                            stdout=subprocess.DEVNULL, check=False).returncode
    finally:
        done.set()
        watcher.join()
    return rc, peak[0], len(seen), time.time() - t0


def windows_consoles(root):
    good = True
    rc, peak, shown, secs = watched(root, "old", 8)
    print(f"  control, no console of our own: 8 processes, {peak} console hosts at the peak, {shown} windows")
    good &= check("control: the counter sees a console per child", peak >= 4 or shown >= 4, True)
    rc, peak, shown, secs = watched(root, "ours", FILES)
    print(f"  one console: {FILES} processes, {peak} console hosts at the peak, {shown} windows, {secs:.0f} s")
    good &= check("the run finished", rc, 0)
    good &= check("no visible window", shown, 0)
    good &= check("at most 3 new console hosts", peak <= 3, True)
    return good


def main() -> int:
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as root:
        good = grouped(root)
        if sys.platform == "win32":
            good &= windows_consoles(root)
    print("batch: " + ("ok" if good else "FAILED"))
    return 0 if good else 1


if __name__ == "__main__":
    sys.exit(main())
